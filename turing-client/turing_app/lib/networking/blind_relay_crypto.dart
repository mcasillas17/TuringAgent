import 'dart:convert';
import 'dart:math';
import 'dart:typed_data';

import 'package:crypto/crypto.dart';

import 'ed25519.dart';

/// Cryptographic and wire-protocol failure from the MOB-002 blind-relay layer.
class BlindRelayCryptoException implements Exception {
  const BlindRelayCryptoException(this.code, this.message);

  final String code;
  final String message;

  @override
  String toString() => 'BlindRelayCryptoException($code): $message';
}

/// Pure-Dart RFC 7748 X25519 key agreement matching Go's `crypto/ecdh.X25519()`.
final class X25519KeyPair {
  const X25519KeyPair({required this.privateKey, required this.publicKey});

  final Uint8List privateKey;
  final Uint8List publicKey;
}

final class X25519 {
  X25519._();

  static const int keyLength = 32;

  static final BigInt _p = (BigInt.one << 255) - BigInt.from(19);
  static final BigInt _pMinus2 = _p - BigInt.two;
  static final BigInt _a24 = BigInt.from(121665);
  static final Uint8List _basePoint = Uint8List(32)..[0] = 9;

  /// Generates a fresh 32-byte X25519 keypair using [Random.secure].
  static X25519KeyPair generateKeyPair([Random? random]) {
    final rng = random ?? Random.secure();
    final priv = Uint8List.fromList(
      List<int>.generate(keyLength, (_) => rng.nextInt(256)),
    );
    return fromPrivateKey(priv);
  }

  /// Derives the public key from a 32-byte X25519 private key.
  ///
  /// Preserves the raw 32-byte private key bytes (matching Go's
  /// `ecdh.X25519().NewPrivateKey`) and clamps during scalar multiplication per
  /// RFC 7748 §5.
  static X25519KeyPair fromPrivateKey(Uint8List privateKey) {
    if (privateKey.length != keyLength) {
      throw const BlindRelayCryptoException(
        'invalid_identity',
        'X25519 private key must be 32 bytes.',
      );
    }
    final privCopy = Uint8List.fromList(privateKey);
    final pub = _scalarMult(privCopy, _basePoint);
    return X25519KeyPair(privateKey: privCopy, publicKey: pub);
  }

  /// Computes the 32-byte X25519 shared secret and fails closed if the result
  /// is the all-zero low-order point (RFC 7748 §6.1 / Go `crypto/ecdh`).
  static Uint8List sharedSecret({
    required Uint8List privateKey,
    required Uint8List peerPublicKey,
  }) {
    if (privateKey.length != keyLength || peerPublicKey.length != keyLength) {
      throw const BlindRelayCryptoException(
        'decrypt_failed',
        'X25519 keys must be 32 bytes.',
      );
    }
    final secret = _scalarMult(privateKey, peerPublicKey);
    var nonZero = 0;
    for (final b in secret) {
      nonZero |= b;
    }
    if (nonZero == 0) {
      throw const BlindRelayCryptoException(
        'decrypt_failed',
        'X25519 key agreement yielded a low-order all-zero shared secret.',
      );
    }
    return secret;
  }

  static Uint8List _scalarMult(Uint8List scalarBytes, Uint8List uBytes) {
    final kBytes = Uint8List.fromList(scalarBytes);
    kBytes[0] &= 248;
    kBytes[31] &= 127;
    kBytes[31] |= 64;
    final k = _decodeLittleEndian(kBytes);

    final uCopy = Uint8List.fromList(uBytes);
    uCopy[31] &= 127;
    final x1 = _decodeLittleEndian(uCopy) % _p;

    var x2 = BigInt.one;
    var z2 = BigInt.zero;
    var x3 = x1;
    var z3 = BigInt.one;
    var swap = 0;

    for (var t = 254; t >= 0; t--) {
      final kt = ((k >> t) & BigInt.one).toInt();
      swap ^= kt;
      if (swap == 1) {
        final tx = x2;
        x2 = x3;
        x3 = tx;
        final tz = z2;
        z2 = z3;
        z3 = tz;
      }
      swap = kt;

      final a = (x2 + z2) % _p;
      final aa = (a * a) % _p;
      final b = (x2 - z2) % _p;
      final bb = (b * b) % _p;
      final e = (aa - bb) % _p;
      final c = (x3 + z3) % _p;
      final d = (x3 - z3) % _p;
      final da = (d * a) % _p;
      final cb = (c * b) % _p;

      final sum = (da + cb) % _p;
      final diff = (da - cb) % _p;
      x3 = (sum * sum) % _p;
      z3 = (x1 * ((diff * diff) % _p)) % _p;
      x2 = (aa * bb) % _p;
      z2 = (e * ((aa + (_a24 * e) % _p) % _p)) % _p;
    }

    if (swap == 1) {
      final tx = x2;
      x2 = x3;
      x3 = tx;
      final tz = z2;
      z2 = z3;
      z3 = tz;
    }

    final result = (x2 * z2.modPow(_pMinus2, _p)) % _p;
    return _encodeLittleEndian32(result);
  }

  static BigInt _decodeLittleEndian(Uint8List bytes) {
    var acc = BigInt.zero;
    for (var i = bytes.length - 1; i >= 0; i--) {
      acc = (acc << 8) | BigInt.from(bytes[i]);
    }
    return acc;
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
}

/// Pure-Dart RFC 5869 HKDF-SHA256 matching Go's `crypto/hkdf.Key(sha256.New, ...)`.
final class HkdfSha256 {
  HkdfSha256._();

  static const int _hashLen = 32;

  static Uint8List deriveKey({
    required List<int> ikm,
    required List<int> salt,
    required List<int> info,
    required int length,
  }) {
    if (length <= 0 || length > 255 * _hashLen) {
      throw ArgumentError.value(length, 'length', 'Invalid HKDF output length');
    }
    final effectiveSalt = salt.isEmpty ? Uint8List(_hashLen) : salt;
    final prk = Hmac(sha256, effectiveSalt).convert(ikm).bytes;

    final out = Uint8List(length);
    var previous = const <int>[];
    var offset = 0;
    var counter = 1;
    while (offset < length) {
      final hmac = Hmac(sha256, prk);
      final block = hmac.convert(<int>[...previous, ...info, counter]).bytes;
      final copyLen = min(_hashLen, length - offset);
      out.setRange(offset, offset + copyLen, block);
      previous = block;
      offset += copyLen;
      counter++;
    }
    return out;
  }
}

/// Pure-Dart NIST SP 800-38D AES-256-GCM AEAD (96-bit nonce, 128-bit tag)
/// matching Go's `crypto/aes` + `cipher.NewGCM`.
final class Aes256Gcm {
  Aes256Gcm._();

  static const int keyLength = 32;
  static const int nonceLength = 12;
  static const int tagLength = 16;

  static const List<int> _sbox = <int>[
    0x63, 0x7c, 0x77, 0x7b, 0xf2, 0x6b, 0x6f, 0xc5, 0x30, 0x01, 0x67, 0x2b, 0xfe, 0xd7, 0xab, 0x76,
    0xca, 0x82, 0xc9, 0x7d, 0xfa, 0x59, 0x47, 0xf0, 0xad, 0xd4, 0xa2, 0xaf, 0x9c, 0xa4, 0x72, 0xc0,
    0xb7, 0xfd, 0x93, 0x26, 0x36, 0x3f, 0xf7, 0xcc, 0x34, 0xa5, 0xe5, 0xf1, 0x71, 0xd8, 0x31, 0x15,
    0x04, 0xc7, 0x23, 0xc3, 0x18, 0x96, 0x05, 0x9a, 0x07, 0x12, 0x80, 0xe2, 0xeb, 0x27, 0xb2, 0x75,
    0x09, 0x83, 0x2c, 0x1a, 0x1b, 0x6e, 0x5a, 0xa0, 0x52, 0x3b, 0xd6, 0xb3, 0x29, 0xe3, 0x2f, 0x84,
    0x53, 0xd1, 0x00, 0xed, 0x20, 0xfc, 0xb1, 0x5b, 0x6a, 0xcb, 0xbe, 0x39, 0x4a, 0x4c, 0x58, 0xcf,
    0xd0, 0xef, 0xaa, 0xfb, 0x43, 0x4d, 0x33, 0x85, 0x45, 0xf9, 0x02, 0x7f, 0x50, 0x3c, 0x9f, 0xa8,
    0x51, 0xa3, 0x40, 0x8f, 0x92, 0x9d, 0x38, 0xf5, 0xbc, 0xb6, 0xda, 0x21, 0x10, 0xff, 0xf3, 0xd2,
    0xcd, 0x0c, 0x13, 0xec, 0x5f, 0x97, 0x44, 0x17, 0xc4, 0xa7, 0x7e, 0x3d, 0x64, 0x5d, 0x19, 0x73,
    0x60, 0x81, 0x4f, 0xdc, 0x22, 0x2a, 0x90, 0x88, 0x46, 0xee, 0xb8, 0x14, 0xde, 0x5e, 0x0b, 0xdb,
    0xe0, 0x32, 0x3a, 0x0a, 0x49, 0x06, 0x24, 0x5c, 0xc2, 0xd3, 0xac, 0x62, 0x91, 0x95, 0xe4, 0x79,
    0xe7, 0xc8, 0x37, 0x6d, 0x8d, 0xd5, 0x4e, 0xa9, 0x6c, 0x56, 0xf4, 0xea, 0x65, 0x7a, 0xae, 0x08,
    0xba, 0x78, 0x25, 0x2e, 0x1c, 0xa6, 0xb4, 0xc6, 0xe8, 0xdd, 0x74, 0x1f, 0x4b, 0xbd, 0x8b, 0x8a,
    0x70, 0x3e, 0xb5, 0x66, 0x48, 0x03, 0xf6, 0x0e, 0x61, 0x35, 0x57, 0xb9, 0x86, 0xc1, 0x1d, 0x9e,
    0xe1, 0xf8, 0x98, 0x11, 0x69, 0xd9, 0x8e, 0x94, 0x9b, 0x1e, 0x87, 0xe9, 0xce, 0x55, 0x28, 0xdf,
    0x8c, 0xa1, 0x89, 0x0d, 0xbf, 0xe6, 0x42, 0x68, 0x41, 0x99, 0x2d, 0x0f, 0xb0, 0x54, 0xbb, 0x16,
  ];

  static const List<int> _rcon = <int>[
    0x00, 0x01, 0x02, 0x04, 0x08, 0x10, 0x20, 0x40,
  ];

  /// Seals [plaintext] under [key] (32 bytes), [nonce] (12 bytes), and [aad],
  /// returning `ciphertext || tag` (length `plaintext.length + 16`).
  static Uint8List seal({
    required Uint8List key,
    required Uint8List nonce,
    required List<int> plaintext,
    required List<int> aad,
  }) {
    _validateKeyNonce(key, nonce);
    final roundKeys = _expandKey256(key);
    final h = Uint8List(16);
    _aesEncryptBlock(roundKeys, Uint8List(16), h);

    final j0 = Uint8List(16);
    j0.setRange(0, 12, nonce);
    j0[15] = 1;

    final sTagMask = Uint8List(16);
    _aesEncryptBlock(roundKeys, j0, sTagMask);

    final ctr = Uint8List.fromList(j0);
    _inc32(ctr);

    final out = Uint8List(plaintext.length + tagLength);
    final ctView = Uint8List.sublistView(out, 0, plaintext.length);
    _gctr(roundKeys, ctr, plaintext, ctView);

    final ghash = _ghash(h, aad, ctView);
    for (var i = 0; i < tagLength; i++) {
      out[plaintext.length + i] = ghash[i] ^ sTagMask[i];
    }
    return out;
  }

  /// Verifies the 16-byte GCM tag and decrypts `ciphertext || tag`.
  /// Throws [BlindRelayCryptoException] (`decrypt_failed`) on any tag mismatch.
  static Uint8List open({
    required Uint8List key,
    required Uint8List nonce,
    required List<int> ciphertextWithTag,
    required List<int> aad,
  }) {
    _validateKeyNonce(key, nonce);
    if (ciphertextWithTag.length < tagLength) {
      throw const BlindRelayCryptoException(
        'decrypt_failed',
        'Ciphertext shorter than AES-256-GCM authentication tag.',
      );
    }
    final ctLen = ciphertextWithTag.length - tagLength;
    final ct = ciphertextWithTag is Uint8List
        ? Uint8List.sublistView(ciphertextWithTag, 0, ctLen)
        : Uint8List.fromList(ciphertextWithTag.sublist(0, ctLen));

    final roundKeys = _expandKey256(key);
    final h = Uint8List(16);
    _aesEncryptBlock(roundKeys, Uint8List(16), h);

    final j0 = Uint8List(16);
    j0.setRange(0, 12, nonce);
    j0[15] = 1;

    final sTagMask = Uint8List(16);
    _aesEncryptBlock(roundKeys, j0, sTagMask);

    final ghash = _ghash(h, aad, ct);
    var diff = 0;
    for (var i = 0; i < tagLength; i++) {
      diff |= (ghash[i] ^ sTagMask[i]) ^ ciphertextWithTag[ctLen + i];
    }
    if (diff != 0) {
      throw const BlindRelayCryptoException(
        'decrypt_failed',
        'AES-256-GCM authentication tag mismatch.',
      );
    }

    final ctr = Uint8List.fromList(j0);
    _inc32(ctr);
    final plaintext = Uint8List(ctLen);
    _gctr(roundKeys, ctr, ct, plaintext);
    return plaintext;
  }

  static void _validateKeyNonce(Uint8List key, Uint8List nonce) {
    if (key.length != keyLength) {
      throw ArgumentError.value(key.length, 'key', 'AES-256 key must be 32 bytes');
    }
    if (nonce.length != nonceLength) {
      throw ArgumentError.value(nonce.length, 'nonce', 'GCM nonce must be 12 bytes');
    }
  }

  static Uint32List _expandKey256(Uint8List key) {
    final w = Uint32List(60);
    for (var i = 0; i < 8; i++) {
      final o = i * 4;
      w[i] = (key[o] << 24) | (key[o + 1] << 16) | (key[o + 2] << 8) | key[o + 3];
    }
    for (var i = 8; i < 60; i++) {
      var temp = w[i - 1];
      if (i % 8 == 0) {
        temp = _subWord(_rotWord(temp)) ^ (_rcon[i ~/ 8] << 24);
      } else if (i % 8 == 4) {
        temp = _subWord(temp);
      }
      w[i] = (w[i - 8] ^ temp) & 0xffffffff;
    }
    return w;
  }

  static int _rotWord(int w) => ((w << 8) | (w >>> 24)) & 0xffffffff;

  static int _subWord(int w) {
    return (_sbox[(w >>> 24) & 0xff] << 24) |
        (_sbox[(w >>> 16) & 0xff] << 16) |
        (_sbox[(w >>> 8) & 0xff] << 8) |
        _sbox[w & 0xff];
  }

  static int _xtime(int a) {
    final shifted = (a << 1) & 0xff;
    return (a & 0x80) != 0 ? (shifted ^ 0x1b) : shifted;
  }

  static void _aesEncryptBlock(
    Uint32List roundKeys,
    Uint8List input,
    Uint8List output,
  ) {
    final s = Uint8List.fromList(input);
    _addRoundKey(s, roundKeys, 0);

    for (var round = 1; round <= 13; round++) {
      _subBytes(s);
      _shiftRows(s);
      _mixColumns(s);
      _addRoundKey(s, roundKeys, round);
    }

    _subBytes(s);
    _shiftRows(s);
    _addRoundKey(s, roundKeys, 14);
    output.setRange(0, 16, s);
  }

  static void _addRoundKey(Uint8List s, Uint32List rk, int round) {
    final base = round * 4;
    for (var c = 0; c < 4; c++) {
      final word = rk[base + c];
      final o = c * 4;
      s[o] ^= (word >>> 24) & 0xff;
      s[o + 1] ^= (word >>> 16) & 0xff;
      s[o + 2] ^= (word >>> 8) & 0xff;
      s[o + 3] ^= word & 0xff;
    }
  }

  static void _subBytes(Uint8List s) {
    for (var i = 0; i < 16; i++) {
      s[i] = _sbox[s[i]];
    }
  }

  static void _shiftRows(Uint8List s) {
    // Row 1: shift left 1
    var t = s[1];
    s[1] = s[5];
    s[5] = s[9];
    s[9] = s[13];
    s[13] = t;
    // Row 2: shift left 2
    t = s[2];
    s[2] = s[10];
    s[10] = t;
    t = s[6];
    s[6] = s[14];
    s[14] = t;
    // Row 3: shift left 3 (right 1)
    t = s[15];
    s[15] = s[11];
    s[11] = s[7];
    s[7] = s[3];
    s[3] = t;
  }

  static void _mixColumns(Uint8List s) {
    for (var c = 0; c < 4; c++) {
      final o = c * 4;
      final a0 = s[o];
      final a1 = s[o + 1];
      final a2 = s[o + 2];
      final a3 = s[o + 3];
      final t = a0 ^ a1 ^ a2 ^ a3;
      s[o] = a0 ^ t ^ _xtime(a0 ^ a1);
      s[o + 1] = a1 ^ t ^ _xtime(a1 ^ a2);
      s[o + 2] = a2 ^ t ^ _xtime(a2 ^ a3);
      s[o + 3] = a3 ^ t ^ _xtime(a3 ^ a0);
    }
  }

  static void _inc32(Uint8List counterBlock) {
    var val =
        (counterBlock[12] << 24) |
        (counterBlock[13] << 16) |
        (counterBlock[14] << 8) |
        counterBlock[15];
    val = (val + 1) & 0xffffffff;
    counterBlock[12] = (val >>> 24) & 0xff;
    counterBlock[13] = (val >>> 16) & 0xff;
    counterBlock[14] = (val >>> 8) & 0xff;
    counterBlock[15] = val & 0xff;
  }

  static void _gctr(
    Uint32List roundKeys,
    Uint8List counter,
    List<int> input,
    Uint8List output,
  ) {
    final keystream = Uint8List(16);
    var offset = 0;
    while (offset < input.length) {
      _aesEncryptBlock(roundKeys, counter, keystream);
      _inc32(counter);
      final chunk = min(16, input.length - offset);
      for (var i = 0; i < chunk; i++) {
        output[offset + i] = (input[offset + i] & 0xff) ^ keystream[i];
      }
      offset += chunk;
    }
  }

  static Uint8List _ghash(Uint8List h, List<int> aad, List<int> ct) {
    final y = Uint8List(16);
    final h0 = (h[0] << 24) | (h[1] << 16) | (h[2] << 8) | h[3];
    final h1 = (h[4] << 24) | (h[5] << 16) | (h[6] << 8) | h[7];
    final h2 = (h[8] << 24) | (h[9] << 16) | (h[10] << 8) | h[11];
    final h3 = (h[12] << 24) | (h[13] << 16) | (h[14] << 8) | h[15];

    void absorb(List<int> data) {
      var offset = 0;
      while (offset < data.length) {
        final chunk = min(16, data.length - offset);
        for (var i = 0; i < chunk; i++) {
          y[i] ^= data[offset + i] & 0xff;
        }
        _gfMulInPlace(y, h0, h1, h2, h3);
        offset += chunk;
      }
    }

    absorb(aad);
    absorb(ct);

    final lenBlock = Uint8List(16);
    _writeUint64BE(lenBlock, 0, aad.length * 8);
    _writeUint64BE(lenBlock, 8, ct.length * 8);
    for (var i = 0; i < 16; i++) {
      y[i] ^= lenBlock[i];
    }
    _gfMulInPlace(y, h0, h1, h2, h3);
    return y;
  }

  static void _gfMulInPlace(Uint8List x, int h0, int h1, int h2, int h3) {
    var z0 = 0;
    var z1 = 0;
    var z2 = 0;
    var z3 = 0;
    var v0 = h0;
    var v1 = h1;
    var v2 = h2;
    var v3 = h3;

    for (var byteIdx = 0; byteIdx < 16; byteIdx++) {
      final b = x[byteIdx];
      for (var bit = 7; bit >= 0; bit--) {
        if (((b >> bit) & 1) != 0) {
          z0 ^= v0;
          z1 ^= v1;
          z2 ^= v2;
          z3 ^= v3;
        }
        final lsb = v3 & 1;
        v3 = ((v3 >>> 1) | ((v2 & 1) << 31)) & 0xffffffff;
        v2 = ((v2 >>> 1) | ((v1 & 1) << 31)) & 0xffffffff;
        v1 = ((v1 >>> 1) | ((v0 & 1) << 31)) & 0xffffffff;
        v0 = (v0 >>> 1) & 0xffffffff;
        if (lsb != 0) {
          v0 = (v0 ^ 0xe1000000) & 0xffffffff;
        }
      }
    }

    x[0] = (z0 >>> 24) & 0xff;
    x[1] = (z0 >>> 16) & 0xff;
    x[2] = (z0 >>> 8) & 0xff;
    x[3] = z0 & 0xff;
    x[4] = (z1 >>> 24) & 0xff;
    x[5] = (z1 >>> 16) & 0xff;
    x[6] = (z1 >>> 8) & 0xff;
    x[7] = z1 & 0xff;
    x[8] = (z2 >>> 24) & 0xff;
    x[9] = (z2 >>> 16) & 0xff;
    x[10] = (z2 >>> 8) & 0xff;
    x[11] = z2 & 0xff;
    x[12] = (z3 >>> 24) & 0xff;
    x[13] = (z3 >>> 16) & 0xff;
    x[14] = (z3 >>> 8) & 0xff;
    x[15] = z3 & 0xff;
  }

  static void _writeUint64BE(Uint8List dst, int offset, int value) {
    var v = value;
    for (var i = 7; i >= 0; i--) {
      dst[offset + i] = v & 0xff;
      v = v ~/ 256;
    }
  }
}

/// Shareable public-only blind-relay identity (`id`, Ed25519 pub, X25519 pub).
final class BlindRelayPublicIdentity {
  const BlindRelayPublicIdentity({
    required this.id,
    required this.signPub,
    required this.boxPub,
  });

  final String id;
  final Uint8List signPub;
  final Uint8List boxPub;

  /// Short 16-char lowercase hex SHA-256 prefix matching Go's
  /// `blindrelay.PublicKeyFingerprint`.
  String get keyFingerprint => BlindRelayCrypto.publicKeyFingerprint(signPub);

  void validate() {
    BlindRelayCrypto.validateActorId(id);
    if (signPub.length != Ed25519.publicKeyLength ||
        boxPub.length != X25519.keyLength) {
      throw const BlindRelayCryptoException(
        'invalid_identity',
        'Public identity must carry 32-byte Ed25519 and X25519 public keys.',
      );
    }
  }
}

/// Full local endpoint identity (Ed25519 signing + static X25519 box keys).
/// Private keys never leave the device and are never sent to the relay.
final class BlindRelayIdentity {
  const BlindRelayIdentity({
    required this.id,
    required this.signSeed,
    required this.signPub,
    required this.boxPriv,
    required this.boxPub,
  });

  final String id;
  final Uint8List signSeed;
  final Uint8List signPub;
  final Uint8List boxPriv;
  final Uint8List boxPub;

  BlindRelayPublicIdentity get publicIdentity => BlindRelayPublicIdentity(
    id: id,
    signPub: Uint8List.fromList(signPub),
    boxPub: Uint8List.fromList(boxPub),
  );

  String get keyFingerprint => BlindRelayCrypto.publicKeyFingerprint(signPub);

  void validate() {
    BlindRelayCrypto.validateActorId(id);
    if (signSeed.length != Ed25519.seedLength ||
        signPub.length != Ed25519.publicKeyLength ||
        boxPriv.length != X25519.keyLength ||
        boxPub.length != X25519.keyLength) {
      throw const BlindRelayCryptoException(
        'invalid_identity',
        'Blind relay identity keys have invalid lengths.',
      );
    }
  }

  /// Exports a JSON object compatible with Go's `blindrelay.IdentityFile`.
  /// When [includePrivate] is false, private key fields are omitted so the
  /// output can be pasted safely into the home hub's `peers.json`.
  Map<String, Object?> toIdentityFileJson({
    bool includePrivate = false,
    List<String>? allowedTargets,
  }) {
    validate();
    final map = <String, Object?>{
      'id': id,
      'ed25519_public': base64Encode(signPub),
      'x25519_public': base64Encode(boxPub),
      'key_fingerprint': keyFingerprint,
      if (allowedTargets != null && allowedTargets.isNotEmpty)
        'allowed_targets': allowedTargets,
    };
    if (includePrivate) {
      // Go's crypto/ed25519 PrivateKey is 64 bytes: seed || publicKey.
      final edPriv64 = Uint8List(64)
        ..setRange(0, 32, signSeed)
        ..setRange(32, 64, signPub);
      map['ed25519_private'] = base64Encode(edPriv64);
      map['x25519_private'] = base64Encode(boxPriv);
    }
    return map;
  }

  /// Pretty-printed public-only JSON peer entry compatible with the home hub's
  /// `TURING_BLIND_RELAY_PEERS_FILE` (`allowed_targets: ["grpc"]`). Private
  /// keys are never included.
  String exportPeerConfigJson() {
    const encoder = JsonEncoder.withIndent('  ');
    return encoder.convert(
      toIdentityFileJson(
        includePrivate: false,
        allowedTargets: const ['grpc'],
      ),
    );
  }
}

/// Wire representation of one opaque E2E-encrypted blind-relay envelope
/// matching Go's `blindrelay.Envelope` JSON schema byte-for-byte.
final class BlindRelayEnvelope {
  const BlindRelayEnvelope({
    required this.version,
    required this.id,
    required this.senderId,
    required this.recipientId,
    required this.createdAtUnix,
    required this.expiresAtUnix,
    required this.ephemeralX25519Pub,
    required this.salt,
    required this.nonce,
    required this.ciphertext,
    required this.signature,
  });

  final int version;
  final String id;
  final String senderId;
  final String recipientId;
  final int createdAtUnix;
  final int expiresAtUnix;
  final Uint8List ephemeralX25519Pub;
  final Uint8List salt;
  final Uint8List nonce;
  final Uint8List ciphertext;
  final Uint8List signature;

  Map<String, Object?> toJson() => {
    'version': version,
    'id': id,
    'sender_id': senderId,
    'recipient_id': recipientId,
    'created_at_unix': createdAtUnix,
    'expires_at_unix': expiresAtUnix,
    'ephemeral_x25519_pub': base64Encode(ephemeralX25519Pub),
    'salt': base64Encode(salt),
    'nonce': base64Encode(nonce),
    'ciphertext': base64Encode(ciphertext),
    'signature': base64Encode(signature),
  };

  static BlindRelayEnvelope fromJson(Map<String, dynamic> json) {
    final version = json['version'];
    final id = json['id'];
    final senderId = json['sender_id'];
    final recipientId = json['recipient_id'];
    final createdAt = json['created_at_unix'];
    final expiresAt = json['expires_at_unix'];
    final ephem = json['ephemeral_x25519_pub'];
    final salt = json['salt'];
    final nonce = json['nonce'];
    final ct = json['ciphertext'];
    final sig = json['signature'];
    if (version is! int ||
        id is! String ||
        senderId is! String ||
        recipientId is! String ||
        createdAt is! int ||
        expiresAt is! int ||
        ephem is! String ||
        salt is! String ||
        nonce is! String ||
        ct is! String ||
        sig is! String) {
      throw const BlindRelayCryptoException(
        'invalid_envelope',
        'Malformed blind relay envelope JSON.',
      );
    }
    try {
      return BlindRelayEnvelope(
        version: version,
        id: id,
        senderId: senderId,
        recipientId: recipientId,
        createdAtUnix: createdAt,
        expiresAtUnix: expiresAt,
        ephemeralX25519Pub: Uint8List.fromList(base64Decode(ephem)),
        salt: Uint8List.fromList(base64Decode(salt)),
        nonce: Uint8List.fromList(base64Decode(nonce)),
        ciphertext: Uint8List.fromList(base64Decode(ct)),
        signature: Uint8List.fromList(base64Decode(sig)),
      );
    } on FormatException {
      throw const BlindRelayCryptoException(
        'invalid_envelope',
        'Invalid base64 encoding inside blind relay envelope.',
      );
    }
  }
}

/// Core MOB-002 blind-relay cryptographic operations matching
/// `turing-backend/internal/blindrelay` byte-for-byte.
final class BlindRelayCrypto {
  BlindRelayCrypto._();

  static const int envelopeVersion = 1;
  static const String envelopeSigDomain = 'turing.blind-relay.envelope.v1';
  static const String envelopeAeadDomain = 'turing.blind-relay.aead.v1';
  static const String httpAuthDomain = 'turing.blind-relay.http.v1';

  static const String headerActor = 'X-Turing-Relay-Actor';
  static const String headerTimestamp = 'X-Turing-Relay-Timestamp';
  static const String headerNonce = 'X-Turing-Relay-Nonce';
  static const String headerSignature = 'X-Turing-Relay-Signature';

  static const int saltBytes = 16;
  static const int nonceBytes = 12;
  static const int aeadKeyBytes = 32;
  static const int envelopeIdRandomBytes = 16;
  static const int authNonceRandomBytes = 16;
  static const int maxActorIdBytes = 128;
  static const int maxEnvelopeIdBytes = 128;

  static const int defaultMaxPayloadBytes = 64 * 1024;
  static const int minTunnelPayloadBytes = 16 * 1024;
  static const int hardMaxPayloadBytes = 256 * 1024;
  static const Duration defaultEnvelopeTtl = Duration(seconds: 60);
  static const Duration maxEnvelopeTtl = Duration(minutes: 5);

  /// Generates a fresh Ed25519 + X25519 blind-relay identity.
  static BlindRelayIdentity generateIdentity(String id, [Random? random]) {
    validateActorId(id);
    final rng = random ?? Random.secure();
    final ed = Ed25519.generateKeyPair(rng);
    final x = X25519.generateKeyPair(rng);
    return BlindRelayIdentity(
      id: id,
      signSeed: ed.seed,
      signPub: ed.publicKey,
      boxPriv: x.privateKey,
      boxPub: x.publicKey,
    );
  }

  /// First 8 bytes of SHA-256(ed25519_public) as 16 lowercase hex characters,
  /// matching Go's `blindrelay.PublicKeyFingerprint`.
  static String publicKeyFingerprint(List<int> ed25519PublicKey) {
    final digest = sha256.convert(ed25519PublicKey).bytes;
    return _hexEncode(digest.sublist(0, 8));
  }

  static void validateActorId(String id) {
    if (id.isEmpty || id.length > maxActorIdBytes) {
      throw const BlindRelayCryptoException(
        'invalid_identity',
        'Actor ID must be 1..128 ASCII characters.',
      );
    }
    for (var i = 0; i < id.length; i++) {
      final c = id.codeUnitAt(i);
      final ok =
          (c >= 0x61 && c <= 0x7a) ||
          (c >= 0x41 && c <= 0x5a) ||
          (c >= 0x30 && c <= 0x39) ||
          c == 0x2d || // -
          c == 0x5f || // _
          c == 0x2e; // .
      if (!ok) {
        throw const BlindRelayCryptoException(
          'invalid_identity',
          'Actor ID contains forbidden characters.',
        );
      }
    }
  }

  static void validateEnvelopeId(String id) {
    if (id.isEmpty || id.length > maxEnvelopeIdBytes) {
      throw const BlindRelayCryptoException(
        'invalid_envelope',
        'Envelope ID must be 1..128 ASCII characters.',
      );
    }
    for (var i = 0; i < id.length; i++) {
      final c = id.codeUnitAt(i);
      final ok =
          (c >= 0x61 && c <= 0x7a) ||
          (c >= 0x41 && c <= 0x5a) ||
          (c >= 0x30 && c <= 0x39) ||
          c == 0x2d ||
          c == 0x5f;
      if (!ok) {
        throw const BlindRelayCryptoException(
          'invalid_envelope',
          'Envelope ID contains forbidden characters.',
        );
      }
    }
  }

  /// Parses a public-only JSON bundle produced by `turing-relay export-pub`.
  /// Refuses fail-closed if private key material is present so a hub's private
  /// identity can never be pasted into a client by mistake.
  static BlindRelayPublicIdentity parsePublicIdentityJson(String raw) {
    final dynamic decoded;
    try {
      decoded = jsonDecode(raw.trim());
    } catch (_) {
      throw const BlindRelayCryptoException(
        'invalid_identity',
        'Hub public bundle must be valid JSON.',
      );
    }
    if (decoded is! Map<String, dynamic>) {
      throw const BlindRelayCryptoException(
        'invalid_identity',
        'Hub public bundle must be a JSON object.',
      );
    }
    const allowedKeys = {
      'id',
      'ed25519_public',
      'ed25519_private',
      'x25519_public',
      'x25519_private',
      'key_fingerprint',
    };
    for (final key in decoded.keys) {
      if (!allowedKeys.contains(key)) {
        throw BlindRelayCryptoException(
          'invalid_identity',
          'Unknown field "$key" in public identity bundle.',
        );
      }
    }
    final edPriv = (decoded['ed25519_private'] as String?)?.trim() ?? '';
    final xPriv = (decoded['x25519_private'] as String?)?.trim() ?? '';
    if (edPriv.isNotEmpty || xPriv.isNotEmpty) {
      throw const BlindRelayCryptoException(
        'invalid_identity',
        'Public identity bundle must not contain private keys '
            '(export with `turing-relay export-pub`).',
      );
    }
    final id = (decoded['id'] as String?)?.trim() ?? '';
    validateActorId(id);
    final signPub = parseBase64Key(
      (decoded['ed25519_public'] as String?) ?? '',
      expectedLength: Ed25519.publicKeyLength,
      label: 'Ed25519 public key',
    );
    final boxPub = parseBase64Key(
      (decoded['x25519_public'] as String?) ?? '',
      expectedLength: X25519.keyLength,
      label: 'X25519 public key',
    );
    final fp = (decoded['key_fingerprint'] as String?)?.trim() ?? '';
    if (fp.isNotEmpty && fp != publicKeyFingerprint(signPub)) {
      throw const BlindRelayCryptoException(
        'invalid_identity',
        'key_fingerprint does not match Ed25519 public key.',
      );
    }
    return BlindRelayPublicIdentity(id: id, signPub: signPub, boxPub: boxPub);
  }

  /// Parses a private identity JSON bundle produced by `turing-relay keygen`.
  static BlindRelayIdentity parseIdentityJson(String raw) {
    final dynamic decoded;
    try {
      decoded = jsonDecode(raw.trim());
    } catch (_) {
      throw const BlindRelayCryptoException(
        'invalid_identity',
        'Identity bundle must be valid JSON.',
      );
    }
    if (decoded is! Map<String, dynamic>) {
      throw const BlindRelayCryptoException(
        'invalid_identity',
        'Identity bundle must be a JSON object.',
      );
    }
    final id = (decoded['id'] as String?)?.trim() ?? '';
    validateActorId(id);
    final signPub = parseBase64Key(
      (decoded['ed25519_public'] as String?) ?? '',
      expectedLength: Ed25519.publicKeyLength,
      label: 'Ed25519 public key',
    );
    final signPriv64 = parseBase64Key(
      (decoded['ed25519_private'] as String?) ?? '',
      expectedLength: 64,
      label: 'Ed25519 private key',
    );
    final seed = Uint8List.fromList(signPriv64.sublist(0, 32));
    final derivedEd = Ed25519.fromSeed(seed);
    if (!_constantTimeEquals(derivedEd.publicKey, signPub) ||
        !_constantTimeEquals(signPriv64.sublist(32, 64), signPub)) {
      throw const BlindRelayCryptoException(
        'invalid_identity',
        'Ed25519 public/private key mismatch.',
      );
    }
    final boxPriv = parseBase64Key(
      (decoded['x25519_private'] as String?) ?? '',
      expectedLength: X25519.keyLength,
      label: 'X25519 private key',
    );
    final boxPub = parseBase64Key(
      (decoded['x25519_public'] as String?) ?? '',
      expectedLength: X25519.keyLength,
      label: 'X25519 public key',
    );
    final derivedBox = X25519.fromPrivateKey(boxPriv);
    if (!_constantTimeEquals(derivedBox.publicKey, boxPub)) {
      throw const BlindRelayCryptoException(
        'invalid_identity',
        'X25519 public/private key mismatch.',
      );
    }
    return BlindRelayIdentity(
      id: id,
      signSeed: seed,
      signPub: signPub,
      boxPriv: boxPriv,
      boxPub: boxPub,
    );
  }

  static Uint8List parseBase64Key(
    String raw, {
    required int expectedLength,
    required String label,
  }) {
    final trimmed = raw.trim();
    if (trimmed.isEmpty) {
      throw BlindRelayCryptoException(
        'invalid_identity',
        '$label is required.',
      );
    }
    try {
      final decoded = base64Decode(trimmed);
      if (decoded.length != expectedLength) {
        throw BlindRelayCryptoException(
          'invalid_identity',
          'Expected base64 $expectedLength-byte $label.',
        );
      }
      return Uint8List.fromList(decoded);
    } on FormatException {
      throw BlindRelayCryptoException(
        'invalid_identity',
        'Expected base64 $expectedLength-byte $label.',
      );
    }
  }

  /// Seals [plaintext] end-to-end from [sender] to [recipient] matching Go's
  /// `blindrelay.SealEnvelope`.
  ///
  /// Optional deterministic overrides ([envelopeId], [ephemeralPrivateKey],
  /// [salt], [nonce]) exist strictly for cross-language test vector verification.
  static BlindRelayEnvelope sealEnvelope({
    required BlindRelayIdentity sender,
    required BlindRelayPublicIdentity recipient,
    required List<int> plaintext,
    Duration ttl = defaultEnvelopeTtl,
    DateTime? now,
    Random? random,
    String? envelopeId,
    Uint8List? ephemeralPrivateKey,
    Uint8List? salt,
    Uint8List? nonce,
  }) {
    sender.validate();
    recipient.validate();
    if (sender.id == recipient.id) {
      throw const BlindRelayCryptoException(
        'invalid_envelope',
        'Sender and recipient must differ.',
      );
    }
    final effectiveTtl = ttl <= Duration.zero ? defaultEnvelopeTtl : ttl;
    final utcNow = (now ?? DateTime.now()).toUtc();
    final rng = random ?? Random.secure();

    final envId =
        envelopeId ?? 'env_${_hexEncode(_randomBytes(envelopeIdRandomBytes, rng))}';
    validateEnvelopeId(envId);

    final ephem = ephemeralPrivateKey != null
        ? X25519.fromPrivateKey(ephemeralPrivateKey)
        : X25519.generateKeyPair(rng);
    final shared = X25519.sharedSecret(
      privateKey: ephem.privateKey,
      peerPublicKey: recipient.boxPub,
    );
    final actualSalt = salt != null
        ? Uint8List.fromList(salt)
        : _randomBytes(saltBytes, rng);
    final actualNonce = nonce != null
        ? Uint8List.fromList(nonce)
        : _randomBytes(nonceBytes, rng);
    if (actualSalt.length != saltBytes || actualNonce.length != nonceBytes) {
      throw const BlindRelayCryptoException(
        'invalid_envelope',
        'Invalid salt or nonce length.',
      );
    }

    final createdUnix = utcNow.millisecondsSinceEpoch ~/ 1000;
    var expiresUnix =
        utcNow.add(effectiveTtl).millisecondsSinceEpoch ~/ 1000;
    if (expiresUnix <= createdUnix) {
      expiresUnix = createdUnix + 1;
    }

    final aeadKey = _deriveAeadKey(
      sharedSecret: shared,
      salt: actualSalt,
      senderId: sender.id,
      recipientId: recipient.id,
      envelopeId: envId,
    );
    final aad = _envelopeAad(
      version: envelopeVersion,
      id: envId,
      senderId: sender.id,
      recipientId: recipient.id,
      createdAtUnix: createdUnix,
      expiresAtUnix: expiresUnix,
      ephemeralX25519Pub: ephem.publicKey,
      salt: actualSalt,
      nonce: actualNonce,
    );
    final ciphertext = Aes256Gcm.seal(
      key: aeadKey,
      nonce: actualNonce,
      plaintext: plaintext,
      aad: aad,
    );
    _zeroBytes(shared);
    _zeroBytes(aeadKey);

    final transcript = _envelopeSignatureTranscript(
      version: envelopeVersion,
      id: envId,
      senderId: sender.id,
      recipientId: recipient.id,
      createdAtUnix: createdUnix,
      expiresAtUnix: expiresUnix,
      ephemeralX25519Pub: ephem.publicKey,
      salt: actualSalt,
      nonce: actualNonce,
      ciphertext: ciphertext,
    );
    final signature = Ed25519.sign(seed: sender.signSeed, message: transcript);

    return BlindRelayEnvelope(
      version: envelopeVersion,
      id: envId,
      senderId: sender.id,
      recipientId: recipient.id,
      createdAtUnix: createdUnix,
      expiresAtUnix: expiresUnix,
      ephemeralX25519Pub: ephem.publicKey,
      salt: actualSalt,
      nonce: actualNonce,
      ciphertext: ciphertext,
      signature: signature,
    );
  }

  /// Verifies the structural bounds and Ed25519 signature of [envelope]
  /// without decrypting its ciphertext.
  static void verifyEnvelopeSignature({
    required BlindRelayEnvelope envelope,
    required List<int> senderSignPub,
  }) {
    _validateEnvelopeStructure(envelope);
    if (senderSignPub.length != Ed25519.publicKeyLength) {
      throw const BlindRelayCryptoException(
        'invalid_identity',
        'Expected 32-byte Ed25519 public key.',
      );
    }
    final transcript = _envelopeSignatureTranscript(
      version: envelope.version,
      id: envelope.id,
      senderId: envelope.senderId,
      recipientId: envelope.recipientId,
      createdAtUnix: envelope.createdAtUnix,
      expiresAtUnix: envelope.expiresAtUnix,
      ephemeralX25519Pub: envelope.ephemeralX25519Pub,
      salt: envelope.salt,
      nonce: envelope.nonce,
      ciphertext: envelope.ciphertext,
    );
    if (!Ed25519.verify(
      publicKey: senderSignPub,
      message: transcript,
      signature: envelope.signature,
    )) {
      throw const BlindRelayCryptoException(
        'invalid_signature',
        'Blind relay envelope signature verification failed.',
      );
    }
  }

  /// Verifies [envelope] sender/recipient bindings, local expiry, and Ed25519
  /// signature, then decrypts its AES-256-GCM payload using [recipient]'s
  /// static X25519 private key. Matches Go's `blindrelay.OpenEnvelope`.
  static Uint8List openEnvelope({
    required BlindRelayIdentity recipient,
    required BlindRelayPublicIdentity expectedSender,
    required BlindRelayEnvelope envelope,
    DateTime? now,
  }) {
    recipient.validate();
    expectedSender.validate();
    _validateEnvelopeStructure(envelope);
    if (envelope.recipientId != recipient.id) {
      throw const BlindRelayCryptoException(
        'recipient_mismatch',
        'Blind relay envelope recipient does not match.',
      );
    }
    if (envelope.senderId != expectedSender.id) {
      throw const BlindRelayCryptoException(
        'sender_mismatch',
        'Blind relay envelope sender does not match.',
      );
    }
    final nowUnix = (now ?? DateTime.now()).toUtc().millisecondsSinceEpoch ~/ 1000;
    if (nowUnix > envelope.expiresAtUnix) {
      throw const BlindRelayCryptoException(
        'envelope_expired',
        'Blind relay envelope has expired.',
      );
    }
    verifyEnvelopeSignature(
      envelope: envelope,
      senderSignPub: expectedSender.signPub,
    );

    final shared = X25519.sharedSecret(
      privateKey: recipient.boxPriv,
      peerPublicKey: envelope.ephemeralX25519Pub,
    );
    final aeadKey = _deriveAeadKey(
      sharedSecret: shared,
      salt: envelope.salt,
      senderId: envelope.senderId,
      recipientId: envelope.recipientId,
      envelopeId: envelope.id,
    );
    try {
      final aad = _envelopeAad(
        version: envelope.version,
        id: envelope.id,
        senderId: envelope.senderId,
        recipientId: envelope.recipientId,
        createdAtUnix: envelope.createdAtUnix,
        expiresAtUnix: envelope.expiresAtUnix,
        ephemeralX25519Pub: envelope.ephemeralX25519Pub,
        salt: envelope.salt,
        nonce: envelope.nonce,
      );
      return Aes256Gcm.open(
        key: aeadKey,
        nonce: envelope.nonce,
        ciphertextWithTag: envelope.ciphertext,
        aad: aad,
      );
    } finally {
      _zeroBytes(shared);
      _zeroBytes(aeadKey);
    }
  }

  /// Produces the four Ed25519 HTTP authentication headers matching Go's
  /// `blindrelay.SignHTTPRequest`.
  static Map<String, String> signHttpRequest({
    required String method,
    required String pathAndQuery,
    required BlindRelayIdentity identity,
    List<int> body = const [],
    DateTime? now,
    Random? random,
    String? nonceOverride,
  }) {
    identity.validate();
    final utcNow = (now ?? DateTime.now()).toUtc();
    final rng = random ?? Random.secure();
    final nonce =
        nonceOverride ?? _hexEncode(_randomBytes(authNonceRandomBytes, rng));
    final ts = (utcNow.millisecondsSinceEpoch ~/ 1000).toString();
    final transcript = httpAuthTranscript(
      method: method,
      pathAndQuery: pathAndQuery,
      actor: identity.id,
      timestamp: ts,
      nonce: nonce,
      body: body,
    );
    final sig = Ed25519.sign(seed: identity.signSeed, message: transcript);
    return {
      headerActor: identity.id,
      headerTimestamp: ts,
      headerNonce: nonce,
      headerSignature: base64Encode(sig),
    };
  }

  static Uint8List httpAuthTranscript({
    required String method,
    required String pathAndQuery,
    required String actor,
    required String timestamp,
    required String nonce,
    required List<int> body,
  }) {
    final bodySum = sha256.convert(body).bytes;
    final text =
        '$httpAuthDomain\n'
        '${method.toUpperCase()}\n'
        '$pathAndQuery\n'
        '$actor\n'
        '$timestamp\n'
        '$nonce\n'
        '${_hexEncode(bodySum)}';
    return Uint8List.fromList(utf8.encode(text));
  }

  static void _validateEnvelopeStructure(BlindRelayEnvelope env) {
    if (env.version != envelopeVersion) {
      throw BlindRelayCryptoException(
        'invalid_envelope',
        'Unsupported envelope version ${env.version}.',
      );
    }
    validateEnvelopeId(env.id);
    validateActorId(env.senderId);
    validateActorId(env.recipientId);
    if (env.senderId == env.recipientId) {
      throw const BlindRelayCryptoException(
        'invalid_envelope',
        'Sender and recipient must differ.',
      );
    }
    if (env.createdAtUnix <= 0 || env.expiresAtUnix <= env.createdAtUnix) {
      throw const BlindRelayCryptoException(
        'invalid_envelope',
        'Invalid envelope timestamps.',
      );
    }
    if (env.ephemeralX25519Pub.length != X25519.keyLength) {
      throw const BlindRelayCryptoException(
        'invalid_envelope',
        'Invalid ephemeral X25519 public key length.',
      );
    }
    if (env.salt.length != saltBytes) {
      throw const BlindRelayCryptoException(
        'invalid_envelope',
        'Invalid salt length.',
      );
    }
    if (env.nonce.length != nonceBytes) {
      throw const BlindRelayCryptoException(
        'invalid_envelope',
        'Invalid nonce length.',
      );
    }
    if (env.ciphertext.length < Aes256Gcm.tagLength) {
      throw const BlindRelayCryptoException(
        'invalid_envelope',
        'Ciphertext shorter than AEAD tag.',
      );
    }
    if (env.signature.length != Ed25519.signatureLength) {
      throw const BlindRelayCryptoException(
        'invalid_envelope',
        'Invalid Ed25519 signature length.',
      );
    }
  }

  static Uint8List _deriveAeadKey({
    required Uint8List sharedSecret,
    required Uint8List salt,
    required String senderId,
    required String recipientId,
    required String envelopeId,
  }) {
    final info = utf8.encode(
      '$envelopeAeadDomain\x00$senderId\x00$recipientId\x00$envelopeId',
    );
    return HkdfSha256.deriveKey(
      ikm: sharedSecret,
      salt: salt,
      info: info,
      length: aeadKeyBytes,
    );
  }

  static Uint8List _envelopeAad({
    required int version,
    required String id,
    required String senderId,
    required String recipientId,
    required int createdAtUnix,
    required int expiresAtUnix,
    required Uint8List ephemeralX25519Pub,
    required Uint8List salt,
    required Uint8List nonce,
  }) {
    final text =
        '$envelopeAeadDomain\n'
        '$version\n'
        '$id\n'
        '$senderId\n'
        '$recipientId\n'
        '$createdAtUnix\n'
        '$expiresAtUnix\n'
        '${_hexEncode(ephemeralX25519Pub)}\n'
        '${_hexEncode(salt)}\n'
        '${_hexEncode(nonce)}';
    return Uint8List.fromList(utf8.encode(text));
  }

  static Uint8List _envelopeSignatureTranscript({
    required int version,
    required String id,
    required String senderId,
    required String recipientId,
    required int createdAtUnix,
    required int expiresAtUnix,
    required Uint8List ephemeralX25519Pub,
    required Uint8List salt,
    required Uint8List nonce,
    required Uint8List ciphertext,
  }) {
    final ctDigest = sha256.convert(ciphertext).bytes;
    final text =
        '$envelopeSigDomain\n'
        '$version\n'
        '$id\n'
        '$senderId\n'
        '$recipientId\n'
        '$createdAtUnix\n'
        '$expiresAtUnix\n'
        '${_hexEncode(ephemeralX25519Pub)}\n'
        '${_hexEncode(salt)}\n'
        '${_hexEncode(nonce)}\n'
        '${_hexEncode(ctDigest)}';
    return Uint8List.fromList(utf8.encode(text));
  }

  static Uint8List _randomBytes(int length, Random rng) =>
      Uint8List.fromList(List<int>.generate(length, (_) => rng.nextInt(256)));

  static String _hexEncode(List<int> bytes) {
    final buf = StringBuffer();
    for (final b in bytes) {
      buf.write((b & 0xff).toRadixString(16).padLeft(2, '0'));
    }
    return buf.toString();
  }

  static bool _constantTimeEquals(List<int> a, List<int> b) {
    if (a.length != b.length) return false;
    var diff = 0;
    for (var i = 0; i < a.length; i++) {
      diff |= a[i] ^ b[i];
    }
    return diff == 0;
  }

  static void _zeroBytes(Uint8List buf) {
    for (var i = 0; i < buf.length; i++) {
      buf[i] = 0;
    }
  }
}

/// Inner versioned tunnel framing for unary public gRPC calls over the blind
/// relay, matching `turing-backend/internal/blindrelay/tunnel.go`.
final class BlindRelayTunnel {
  BlindRelayTunnel._();

  static const int version = 1;
  static const String kindRequest = 'request';
  static const String kindResponse = 'response';
  static const String targetGrpc = 'grpc';

  static const int _aeadTagBytes = 16;
  static const int _overheadBytes = 4096;
  static const int _maxRequestIdBytes = 128;
  static const int _maxGrpcMessageBytes = 1024;
  static const int _maxErrorCodeBytes = 64;

  static const Set<String> allowedGrpcHeaders = {
    'Authorization',
    'X-Request-Id',
    'User-Agent',
  };

  static int maxPlaintextBytes(int maxRelayPayloadBytes) {
    var cap = maxRelayPayloadBytes <= 0
        ? BlindRelayCrypto.defaultMaxPayloadBytes
        : maxRelayPayloadBytes;
    if (cap > BlindRelayCrypto.hardMaxPayloadBytes) {
      cap = BlindRelayCrypto.hardMaxPayloadBytes;
    }
    return cap <= _aeadTagBytes ? 0 : cap - _aeadTagBytes;
  }

  static int maxBodyBytes(int maxRelayPayloadBytes) {
    final pt = maxPlaintextBytes(maxRelayPayloadBytes);
    if (pt <= _overheadBytes) return 0;
    return ((pt - _overheadBytes) * 3) ~/ 4;
  }

  static String generateRequestId([Random? random]) {
    final rng = random ?? Random.secure();
    final bytes = List<int>.generate(16, (_) => rng.nextInt(256));
    final hex = bytes
        .map((b) => (b & 0xff).toRadixString(16).padLeft(2, '0'))
        .join();
    return 'req_$hex';
  }

  static void validateGrpcMethod(String fullMethod) {
    if (!fullMethod.startsWith('/turing.v1.')) {
      throw BlindRelayCryptoException(
        'route_not_allowed',
        'gRPC method must use the /turing.v1.* prefix: $fullMethod',
      );
    }
    final rest = fullMethod.substring('/turing.v1.'.length);
    final slash = rest.indexOf('/');
    if (slash <= 0 || slash == rest.length - 1) {
      throw BlindRelayCryptoException(
        'route_not_allowed',
        'Invalid gRPC method path: $fullMethod',
      );
    }
    final svc = rest.substring(0, slash);
    final method = rest.substring(slash + 1);
    final ident = RegExp(r'^[A-Za-z][A-Za-z0-9_]{0,63}$');
    if (!ident.hasMatch(svc) || !ident.hasMatch(method)) {
      throw BlindRelayCryptoException(
        'route_not_allowed',
        'Invalid gRPC method path: $fullMethod',
      );
    }
  }

  static Map<String, List<String>> filterGrpcHeaders(
    Map<String, String> metadata,
  ) {
    final out = <String, List<String>>{};
    for (final entry in metadata.entries) {
      final canonical = _canonicalGrpcHeader(entry.key);
      if (canonical == null) continue;
      final value = entry.value;
      if (value.isEmpty || value.length > 4096 || _hasControlChars(value)) {
        continue;
      }
      out[canonical] = [value];
    }
    return out;
  }

  static String? _canonicalGrpcHeader(String raw) {
    switch (raw.trim().toLowerCase()) {
      case 'authorization':
        return 'Authorization';
      case 'x-request-id':
        return 'X-Request-Id';
      case 'user-agent':
        return 'User-Agent';
      default:
        return null;
    }
  }

  /// Encodes one unary gRPC request into a `TunnelEnvelope` UTF-8 JSON byte
  /// slice validated against [maxRelayPayloadBytes].
  static Uint8List encodeGrpcRequest({
    required String requestId,
    required String fullMethod,
    required List<int> body,
    Map<String, String> metadata = const {},
    int maxRelayPayloadBytes = BlindRelayCrypto.defaultMaxPayloadBytes,
  }) {
    _validateRequestId(requestId);
    validateGrpcMethod(fullMethod);
    final maxBody = maxBodyBytes(maxRelayPayloadBytes);
    if (body.length > maxBody) {
      throw const BlindRelayCryptoException(
        'payload_too_large',
        'Request exceeds blind relay payload budget.',
      );
    }
    final filteredHeaders = filterGrpcHeaders(metadata);
    final reqMap = <String, Object?>{
      'request_id': requestId,
      'target': targetGrpc,
      'method': fullMethod,
      if (filteredHeaders.isNotEmpty) 'headers': filteredHeaders,
      if (body.isNotEmpty) 'body': base64Encode(body),
    };
    final envelope = <String, Object?>{
      'version': version,
      'kind': kindRequest,
      'request': reqMap,
    };
    final encoded = Uint8List.fromList(utf8.encode(jsonEncode(envelope)));
    if (encoded.length > maxPlaintextBytes(maxRelayPayloadBytes)) {
      throw const BlindRelayCryptoException(
        'payload_too_large',
        'Encoded tunnel request exceeds blind relay payload budget.',
      );
    }
    return encoded;
  }

  /// Strictly decodes and validates one decrypted unary gRPC `TunnelResponse`.
  static BlindRelayGrpcTunnelResponse decodeGrpcResponse(
    List<int> plaintext, {
    int maxRelayPayloadBytes = BlindRelayCrypto.defaultMaxPayloadBytes,
  }) {
    if (plaintext.isEmpty ||
        plaintext.length > maxPlaintextBytes(maxRelayPayloadBytes)) {
      throw const BlindRelayCryptoException(
        'payload_too_large',
        'Tunnel response exceeds blind relay payload budget.',
      );
    }
    final dynamic decoded;
    try {
      decoded = jsonDecode(utf8.decode(plaintext));
    } catch (_) {
      throw const BlindRelayCryptoException(
        'invalid_tunnel_message',
        'Malformed tunnel response JSON.',
      );
    }
    if (decoded is! Map<String, dynamic>) {
      throw const BlindRelayCryptoException(
        'invalid_tunnel_message',
        'Tunnel response must be a JSON object.',
      );
    }
    if (decoded['version'] != version || decoded['kind'] != kindResponse) {
      throw const BlindRelayCryptoException(
        'invalid_tunnel_message',
        'Unexpected tunnel envelope version or kind.',
      );
    }
    if (decoded['request'] != null || decoded['response'] is! Map<String, dynamic>) {
      throw const BlindRelayCryptoException(
        'invalid_tunnel_message',
        'Response tunnel envelope must carry only response.',
      );
    }
    final resp = decoded['response'] as Map<String, dynamic>;
    final requestId = resp['request_id'];
    final target = resp['target'];
    if (requestId is! String || target != targetGrpc) {
      throw const BlindRelayCryptoException(
        'invalid_tunnel_message',
        'Invalid response request_id or target.',
      );
    }
    _validateRequestId(requestId);

    final grpcCodeRaw = resp['grpc_code'] ?? 0;
    if (grpcCodeRaw is! int || grpcCodeRaw < 0) {
      throw const BlindRelayCryptoException(
        'invalid_tunnel_message',
        'Invalid grpc_code in tunnel response.',
      );
    }
    final grpcMessage = (resp['grpc_message'] as String?) ?? '';
    final errorCode = (resp['error_code'] as String?) ?? '';
    if (grpcMessage.length > _maxGrpcMessageBytes ||
        _hasControlChars(grpcMessage) ||
        errorCode.length > _maxErrorCodeBytes ||
        _hasControlChars(errorCode)) {
      throw const BlindRelayCryptoException(
        'invalid_tunnel_message',
        'Invalid error metadata in tunnel response.',
      );
    }
    Uint8List bodyBytes = Uint8List(0);
    final rawBody = resp['body'];
    if (rawBody != null) {
      if (rawBody is! String) {
        throw const BlindRelayCryptoException(
          'invalid_tunnel_message',
          'Invalid body field in tunnel response.',
        );
      }
      try {
        bodyBytes = Uint8List.fromList(base64Decode(rawBody));
      } on FormatException {
        throw const BlindRelayCryptoException(
          'invalid_tunnel_message',
          'Invalid base64 body in tunnel response.',
        );
      }
    }
    if (bodyBytes.length > maxBodyBytes(maxRelayPayloadBytes)) {
      throw const BlindRelayCryptoException(
        'payload_too_large',
        'Tunnel response body exceeds payload budget.',
      );
    }
    return BlindRelayGrpcTunnelResponse(
      requestId: requestId,
      grpcCode: grpcCodeRaw,
      grpcMessage: grpcMessage,
      errorCode: errorCode,
      body: bodyBytes,
    );
  }

  /// Best-effort extraction of `response.request_id` from a decrypted tunnel
  /// payload whose full validation failed (for example, `payload_too_large`),
  /// so waiting callers fail immediately instead of hanging until timeout.
  static String? extractPartialResponseRequestId(List<int> plaintext) {
    try {
      final decoded = jsonDecode(utf8.decode(plaintext));
      if (decoded is! Map<String, dynamic>) return null;
      final resp = decoded['response'];
      if (resp is! Map<String, dynamic>) return null;
      final reqId = resp['request_id'];
      if (reqId is! String) return null;
      _validateRequestId(reqId);
      return reqId;
    } catch (_) {
      return null;
    }
  }

  static void _validateRequestId(String id) {
    if (id.isEmpty ||
        id.length > _maxRequestIdBytes ||
        !RegExp(r'^[A-Za-z0-9_-]+$').hasMatch(id)) {
      throw const BlindRelayCryptoException(
        'invalid_tunnel_message',
        'Invalid tunnel request_id.',
      );
    }
  }

  static bool _hasControlChars(String s) {
    for (final rune in s.runes) {
      if (rune == 0 || rune < 0x20 || rune == 0x7f) return true;
    }
    return false;
  }
}

final class BlindRelayGrpcTunnelResponse {
  const BlindRelayGrpcTunnelResponse({
    required this.requestId,
    required this.grpcCode,
    required this.grpcMessage,
    required this.errorCode,
    required this.body,
  });

  final String requestId;
  final int grpcCode;
  final String grpcMessage;
  final String errorCode;
  final Uint8List body;
}
