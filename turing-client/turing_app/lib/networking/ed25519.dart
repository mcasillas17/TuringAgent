import 'dart:convert';
import 'dart:math';
import 'dart:typed_data';

import 'package:crypto/crypto.dart';

/// Pure-Dart RFC 8032 Ed25519 implementation for SEC-001 paired-device
/// authentication (`CompletePairing` and `RefreshDeviceToken`).
///
/// Matches Go's `crypto/ed25519` byte-for-byte without requiring platform FFI
/// plugins, so unit tests and desktop/mobile builds share one deterministic
/// implementation.
final class Ed25519KeyPair {
  const Ed25519KeyPair({required this.seed, required this.publicKey});

  /// 32-byte private key seed (RFC 8032 §5.1.5). Keep only in secure storage.
  final Uint8List seed;

  /// 32-byte encoded Edwards25519 public key.
  final Uint8List publicKey;

  /// Lowercase 64-char hex SHA-256 digest of [publicKey], matching
  /// `repository.DevicePublicKeyFingerprint` on the Go orchestrator.
  String get fingerprintHex => Ed25519.publicKeyFingerprintHex(publicKey);
}

final class Ed25519 {
  Ed25519._();

  static const int seedLength = 32;
  static const int publicKeyLength = 32;
  static const int signatureLength = 64;

  static const String pairingTranscriptDomain = 'turing.device.pair.v1';
  static const String refreshTranscriptDomain = 'turing.device.refresh.v1';

  // Prime p = 2^255 - 19.
  static final BigInt _p = (BigInt.one << 255) - BigInt.from(19);

  // Subgroup order L = 2^252 + 27742317777372353535851937790883648493.
  static final BigInt _l =
      (BigInt.one << 252) +
      BigInt.parse('27742317777372353535851937790883648493');

  // Curve constant d = -121665 * 121666^-1 mod p.
  static final BigInt _d =
      ((-BigInt.from(121665)) * BigInt.from(121666).modInverse(_p)) % _p;

  static final BigInt _twoD = (BigInt.two * _d) % _p;

  // sqrt(-1) = 2^((p - 1) / 4) mod p.
  static final BigInt _sqrtMinusOne = BigInt.two.modPow(
    (_p - BigInt.one) >> 2,
    _p,
  );

  // (p - 5) / 8 for RFC 8032 §5.1.3 point decompression.
  static final BigInt _pMinus5Div8 = (_p - BigInt.from(5)) >> 3;

  static final _ExtPoint _neutral = _ExtPoint(
    BigInt.zero,
    BigInt.one,
    BigInt.one,
    BigInt.zero,
  );

  // RFC 8032 §5.1 base point B.
  static final _ExtPoint _basePoint = _makeBasePoint();

  static _ExtPoint _makeBasePoint() {
    final bx = BigInt.parse(
      '15112221349535400772501151409588531511454012693041857206046113283949847762202',
    );
    final by = BigInt.parse(
      '46316835694926478169428394003475163141307993866256225615783033603165251855960',
    );
    return _ExtPoint(bx, by, BigInt.one, (bx * by) % _p);
  }

  /// Generates a fresh Ed25519 keypair using [Random.secure].
  static Ed25519KeyPair generateKeyPair([Random? random]) {
    final rng = random ?? Random.secure();
    final seed = Uint8List.fromList(
      List<int>.generate(seedLength, (_) => rng.nextInt(256)),
    );
    return fromSeed(seed);
  }

  /// Derives the Ed25519 keypair from a 32-byte private [seed].
  static Ed25519KeyPair fromSeed(Uint8List seed) {
    if (seed.length != seedLength) {
      throw ArgumentError.value(
        seed.length,
        'seed',
        'Ed25519 seed must be exactly $seedLength bytes',
      );
    }
    final seedCopy = Uint8List.fromList(seed);
    final digest = sha512.convert(seedCopy).bytes;
    final scalar = _clampScalar(digest.sublist(0, 32));
    final publicKey = _encodePoint(_scalarMult(_basePoint, scalar));
    return Ed25519KeyPair(seed: seedCopy, publicKey: publicKey);
  }

  /// Produces a 64-byte RFC 8032 Ed25519 signature over [message] using the
  /// 32-byte private [seed].
  static Uint8List sign({
    required Uint8List seed,
    required List<int> message,
  }) {
    if (seed.length != seedLength) {
      throw ArgumentError.value(
        seed.length,
        'seed',
        'Ed25519 seed must be exactly $seedLength bytes',
      );
    }
    final digest = sha512.convert(seed).bytes;
    final a = _clampScalar(digest.sublist(0, 32));
    final prefix = digest.sublist(32, 64);
    final publicKey = _encodePoint(_scalarMult(_basePoint, a));

    final rDigest = sha512.convert(<int>[...prefix, ...message]).bytes;
    final r = _decodeLittleEndian(rDigest) % _l;
    final encodedR = _encodePoint(_scalarMult(_basePoint, r));

    final kDigest = sha512
        .convert(<int>[...encodedR, ...publicKey, ...message])
        .bytes;
    final k = _decodeLittleEndian(kDigest) % _l;

    final s = (r + k * a) % _l;
    final encodedS = _encodeLittleEndian32(s);

    final sig = Uint8List(signatureLength);
    sig.setRange(0, 32, encodedR);
    sig.setRange(32, 64, encodedS);
    return sig;
  }

  /// Verifies a 64-byte Ed25519 [signature] over [message] against [publicKey].
  static bool verify({
    required List<int> publicKey,
    required List<int> message,
    required List<int> signature,
  }) {
    if (publicKey.length != publicKeyLength ||
        signature.length != signatureLength) {
      return false;
    }
    final pointA = _decodePoint(publicKey);
    final pointR = _decodePoint(signature.sublist(0, 32));
    if (pointA == null || pointR == null) return false;

    final s = _decodeLittleEndian(signature.sublist(32, 64));
    if (s >= _l) return false;

    final kDigest = sha512
        .convert(<int>[...signature.sublist(0, 32), ...publicKey, ...message])
        .bytes;
    final k = _decodeLittleEndian(kDigest) % _l;

    // Cofactored verification: [8][S]B == [8]R + [8][k]A (RFC 8032 §5.1.7).
    final lhs = _scalarMult(_scalarMult(_basePoint, s), BigInt.from(8));
    final rhs = _scalarMult(
      _pointAdd(pointR, _scalarMult(pointA, k)),
      BigInt.from(8),
    );
    return _pointsEqual(lhs, rhs);
  }

  /// Lowercase hex SHA-256 digest of a raw 32-byte Ed25519 public key.
  static String publicKeyFingerprintHex(List<int> publicKey) {
    return sha256.convert(publicKey).toString();
  }

  /// Domain-separated transcript signed during `DeviceService.CompletePairing`.
  /// Must match `repository.DevicePairingSignPayload` in orchestrator-go.
  static Uint8List devicePairingSignPayload({
    required String challengeId,
    required List<int> nonce,
    required List<int> publicKey,
  }) {
    final text =
        '$pairingTranscriptDomain\n'
        '$challengeId\n'
        '${_hexEncode(nonce)}\n'
        '${_hexEncode(publicKey)}';
    return Uint8List.fromList(utf8.encode(text));
  }

  /// Domain-separated transcript signed during
  /// `DeviceService.RefreshDeviceToken`. Must match
  /// `repository.DeviceRefreshSignPayload` in orchestrator-go.
  static Uint8List deviceRefreshSignPayload({
    required String deviceId,
    required String challengeId,
    required List<int> nonce,
    required List<int> publicKey,
  }) {
    final text =
        '$refreshTranscriptDomain\n'
        '$deviceId\n'
        '$challengeId\n'
        '${_hexEncode(nonce)}\n'
        '${_hexEncode(publicKey)}';
    return Uint8List.fromList(utf8.encode(text));
  }

  static BigInt _clampScalar(List<int> raw32) {
    final clamped = Uint8List.fromList(raw32);
    clamped[0] &= 248;
    clamped[31] &= 127;
    clamped[31] |= 64;
    return _decodeLittleEndian(clamped);
  }

  static BigInt _decodeLittleEndian(List<int> bytes) {
    var result = BigInt.zero;
    for (var i = bytes.length - 1; i >= 0; i--) {
      result = (result << 8) | BigInt.from(bytes[i] & 0xff);
    }
    return result;
  }

  static Uint8List _encodeLittleEndian32(BigInt value) {
    final out = Uint8List(32);
    var v = value;
    for (var i = 0; i < 32; i++) {
      out[i] = (v & BigInt.from(0xff)).toInt();
      v >>= 8;
    }
    return out;
  }

  static String _hexEncode(List<int> bytes) {
    final buf = StringBuffer();
    for (final b in bytes) {
      buf.write((b & 0xff).toRadixString(16).padLeft(2, '0'));
    }
    return buf.toString();
  }

  static _ExtPoint _pointAdd(_ExtPoint p1, _ExtPoint p2) {
    final a = ((p1.y - p1.x) * (p2.y - p2.x)) % _p;
    final b = ((p1.y + p1.x) * (p2.y + p2.x)) % _p;
    final c = (p1.t * _twoD * p2.t) % _p;
    final d = (p1.z * BigInt.two * p2.z) % _p;
    final e = (b - a) % _p;
    final f = (d - c) % _p;
    final g = (d + c) % _p;
    final h = (b + a) % _p;
    return _ExtPoint(
      (e * f) % _p,
      (g * h) % _p,
      (f * g) % _p,
      (e * h) % _p,
    );
  }

  static _ExtPoint _scalarMult(_ExtPoint point, BigInt scalar) {
    var acc = _neutral;
    var addend = point;
    var k = scalar;
    while (k > BigInt.zero) {
      if (k.isOdd) {
        acc = _pointAdd(acc, addend);
      }
      addend = _pointAdd(addend, addend);
      k >>= 1;
    }
    return acc;
  }

  static Uint8List _encodePoint(_ExtPoint point) {
    final zInv = point.z.modInverse(_p);
    final x = (point.x * zInv) % _p;
    final y = (point.y * zInv) % _p;
    final out = _encodeLittleEndian32(y);
    if (x.isOdd) {
      out[31] |= 0x80;
    }
    return out;
  }

  static _ExtPoint? _decodePoint(List<int> bytes) {
    if (bytes.length != 32) return null;
    final copy = Uint8List.fromList(bytes);
    final xSign = (copy[31] >> 7) & 1;
    copy[31] &= 0x7f;
    final y = _decodeLittleEndian(copy);
    if (y >= _p) return null;

    final y2 = (y * y) % _p;
    final u = (y2 - BigInt.one) % _p;
    final v = (_d * y2 + BigInt.one) % _p;
    final v3 = (v * v * v) % _p;
    final v7 = (v3 * v3 * v) % _p;
    var x = ((u * v3) % _p) * ((u * v7) % _p).modPow(_pMinus5Div8, _p) % _p;

    final vx2 = (v * x * x) % _p;
    if ((vx2 - u) % _p != BigInt.zero) {
      if ((vx2 + u) % _p == BigInt.zero) {
        x = (x * _sqrtMinusOne) % _p;
      } else {
        return null;
      }
    }
    if (x == BigInt.zero && xSign == 1) return null;
    if (x.isOdd != (xSign == 1)) {
      x = (_p - x) % _p;
    }
    return _ExtPoint(x, y, BigInt.one, (x * y) % _p);
  }

  static bool _pointsEqual(_ExtPoint a, _ExtPoint b) {
    final xEq = ((a.x * b.z) - (b.x * a.z)) % _p == BigInt.zero;
    final yEq = ((a.y * b.z) - (b.y * a.z)) % _p == BigInt.zero;
    return xEq && yEq;
  }
}

final class _ExtPoint {
  const _ExtPoint(this.x, this.y, this.z, this.t);

  final BigInt x;
  final BigInt y;
  final BigInt z;
  final BigInt t;
}
