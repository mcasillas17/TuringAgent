import 'dart:convert';
import 'dart:math';
import 'dart:typed_data';

import 'package:crypto/crypto.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import '../models/database_security.dart';
import 'api_client.dart';

/// Exception thrown when the host OS keystore is temporarily unreachable
/// (e.g., locked macOS Keychain / Secret Service prompt dismissed).
class HostKeystoreUnavailableException implements Exception {
  const HostKeystoreUnavailableException(this.message);
  final String message;

  @override
  String toString() => message;
}

/// Pair of freshly generated DEK bytes and its KEK-sealed wrapper envelope.
/// Callers MUST zero [dek] immediately after delivering it to the orchestrator.
class GeneratedWrappedKey {
  GeneratedWrappedKey({required this.dek, required this.envelope});
  final Uint8List dek;
  final WrappedKeyEnvelope envelope;
}

/// Platform keystore boundary for TUR-022. Every KEK wrap/unwrap happens on
/// the host; the KEK never leaves host keystore custody.
abstract class HostKeystore {
  KeyCustodyClass get custodyClass;
  ExternalWrapperState get externalWrapperState;

  /// Generates a 32-byte DEK from host CSPRNG and wraps it under the host KEK.
  Future<GeneratedWrappedKey> generateAndWrapDek();

  /// Unwraps a KEK-sealed envelope into a transient 32-byte DEK buffer.
  Future<Uint8List> unwrapDek(WrappedKeyEnvelope envelope);

  /// Rewraps an existing DEK envelope under a fresh host KEK without touching
  /// the database (TUR-022 gate G9).
  Future<WrappedKeyEnvelope> rewrapDek(WrappedKeyEnvelope existing);

  /// Permanently destroys the named KEK in the host keystore (retirement step 5).
  Future<void> destroyKek(String kekId);
}

/// Minimal key-value abstraction over OS secure storage so unit tests can
/// exercise [SecureStorageHostKeystore]'s full authenticated wrap/unwrap/rotate
/// path without touching the real Keychain.
abstract class SecureKeyValueStore {
  Future<String?> read(String key);
  Future<void> write(String key, String value);
  Future<void> delete(String key);
}

class FlutterSecureKeyValueStore implements SecureKeyValueStore {
  FlutterSecureKeyValueStore({FlutterSecureStorage? storage})
    : _storage = storage ?? const FlutterSecureStorage();

  final FlutterSecureStorage _storage;

  @override
  Future<String?> read(String key) async {
    try {
      return await _storage.read(key: key);
    } catch (err) {
      throw HostKeystoreUnavailableException(
        'Could not read host keystore entry: $err',
      );
    }
  }

  @override
  Future<void> write(String key, String value) async {
    try {
      await _storage.write(key: key, value: value);
    } catch (err) {
      throw HostKeystoreUnavailableException(
        'Could not write host keystore entry: $err',
      );
    }
  }

  @override
  Future<void> delete(String key) async {
    try {
      await _storage.delete(key: key);
    } catch (err) {
      throw HostKeystoreUnavailableException(
        'Could not delete host keystore entry: $err',
      );
    }
  }
}

/// Host keystore backed by OS secure storage (macOS Keychain, Linux Secret
/// Service, Windows Credential Manager via `flutter_secure_storage`).
///
/// Honest custody classification (TUR-022): OS password keyrings may allow
/// export, cloud sync, or backup, so this implementation ALWAYS classifies as
/// [KeyCustodyClass.encryptionOnly] with [ExternalWrapperState.unknown]. That
/// provides real at-rest SQLCipher encryption while keeping cryptographic
/// database retirement fail-closed until a non-exportable hardware-bound
/// Secure Enclave / TPM custody implementation is installed.
class SecureStorageHostKeystore implements HostKeystore {
  SecureStorageHostKeystore({SecureKeyValueStore? store, Random? random})
    : _store = store ?? FlutterSecureKeyValueStore(),
      _random = random ?? Random.secure();

  static const _algorithm = 'keystore-ctr-hmac-sha256-v1';
  static const _storageKeyPrefix = 'turing.db.kek.';
  static const _dekFingerprintDomain = 'turing.db.dek.fingerprint.v1:';
  static const _encDomain = 'turing.dbkey.enc.v1:';
  static const _macDomain = 'turing.dbkey.mac.v1:';
  static const _wrapDomain = 'turing.dbkey.wrap.v1:';

  final SecureKeyValueStore _store;
  final Random _random;

  @override
  KeyCustodyClass get custodyClass => KeyCustodyClass.encryptionOnly;

  @override
  ExternalWrapperState get externalWrapperState => ExternalWrapperState.unknown;

  @override
  Future<GeneratedWrappedKey> generateAndWrapDek() async {
    final dek = _randomBytes(32);
    final kekId = _newKekId();
    final kek = _randomBytes(32);
    try {
      await _store.write('$_storageKeyPrefix$kekId', base64Encode(kek));
      final now = DateTime.now().toUtc().toIso8601String();
      final envelope = _wrapWithKek(
        dek: dek,
        kek: kek,
        kekId: kekId,
        createdAt: now,
      );
      return GeneratedWrappedKey(dek: dek, envelope: envelope);
    } catch (err) {
      dek.fillRange(0, dek.length, 0);
      rethrow;
    } finally {
      kek.fillRange(0, kek.length, 0);
    }
  }

  @override
  Future<Uint8List> unwrapDek(WrappedKeyEnvelope envelope) async {
    if (envelope.algorithm != _algorithm) {
      throw HostKeystoreUnavailableException(
        'Unsupported key wrapper algorithm: ${envelope.algorithm}',
      );
    }
    final rawKekB64 = await _store.read('$_storageKeyPrefix${envelope.kekId}');
    if (rawKekB64 == null || rawKekB64.isEmpty) {
      throw const HostKeystoreUnavailableException(
        'Database wrapping key is missing from host secure storage.',
      );
    }
    final kek = Uint8List.fromList(base64Decode(rawKekB64));
    try {
      return _unwrapWithKek(envelope: envelope, kek: kek);
    } finally {
      kek.fillRange(0, kek.length, 0);
    }
  }

  @override
  Future<WrappedKeyEnvelope> rewrapDek(WrappedKeyEnvelope existing) async {
    final dek = await unwrapDek(existing);
    final newKekId = _newKekId();
    final newKek = _randomBytes(32);
    try {
      await _store.write('$_storageKeyPrefix$newKekId', base64Encode(newKek));
      final now = DateTime.now().toUtc().toIso8601String();
      return _wrapWithKek(
        dek: dek,
        kek: newKek,
        kekId: newKekId,
        createdAt: existing.createdAt,
        rotatedAt: now,
      );
    } finally {
      dek.fillRange(0, dek.length, 0);
      newKek.fillRange(0, newKek.length, 0);
    }
  }

  @override
  Future<void> destroyKek(String kekId) async {
    await _store.delete('$_storageKeyPrefix$kekId');
  }

  WrappedKeyEnvelope _wrapWithKek({
    required Uint8List dek,
    required Uint8List kek,
    required String kekId,
    required String createdAt,
    String rotatedAt = '',
  }) {
    final fp = computeDekFingerprint(dek);
    final nonce = _randomBytes(16);
    final encKey = Hmac(
      sha256,
      kek,
    ).convert([...utf8.encode(_encDomain), ...nonce]).bytes;
    final macKey = Hmac(
      sha256,
      kek,
    ).convert([...utf8.encode(_macDomain), ...nonce]).bytes;
    final ciphertext = Uint8List(32);
    for (var i = 0; i < 32; i++) {
      ciphertext[i] = dek[i] ^ encKey[i];
    }
    final mac = Hmac(sha256, macKey).convert([
      ...utf8.encode(_wrapDomain),
      ...utf8.encode(kekId),
      0,
      ...utf8.encode(fp),
      0,
      ...nonce,
      ...ciphertext,
    ]).bytes;
    final packed = Uint8List(16 + 32 + 32)
      ..setRange(0, 16, nonce)
      ..setRange(16, 48, ciphertext)
      ..setRange(48, 80, mac);
    return WrappedKeyEnvelope(
      kekId: kekId,
      custodyClass: custodyClass,
      externalWrapperState: externalWrapperState,
      algorithm: _algorithm,
      wrappedDekB64: base64Encode(packed),
      dekFingerprint: fp,
      createdAt: createdAt,
      rotatedAt: rotatedAt,
    );
  }

  Uint8List _unwrapWithKek({
    required WrappedKeyEnvelope envelope,
    required Uint8List kek,
  }) {
    final packed = base64Decode(envelope.wrappedDekB64);
    if (packed.length != 80) {
      throw const HostKeystoreUnavailableException(
        'Wrapped database key payload is malformed.',
      );
    }
    final nonce = packed.sublist(0, 16);
    final ciphertext = packed.sublist(16, 48);
    final gotMac = packed.sublist(48, 80);
    final encKey = Hmac(
      sha256,
      kek,
    ).convert([...utf8.encode(_encDomain), ...nonce]).bytes;
    final macKey = Hmac(
      sha256,
      kek,
    ).convert([...utf8.encode(_macDomain), ...nonce]).bytes;
    final wantMac = Hmac(sha256, macKey).convert([
      ...utf8.encode(_wrapDomain),
      ...utf8.encode(envelope.kekId),
      0,
      ...utf8.encode(envelope.dekFingerprint),
      0,
      ...nonce,
      ...ciphertext,
    ]).bytes;
    if (!_constantTimeEquals(gotMac, wantMac)) {
      throw const HostKeystoreUnavailableException(
        'Wrapped database key failed authentication check.',
      );
    }
    final dek = Uint8List(32);
    for (var i = 0; i < 32; i++) {
      dek[i] = ciphertext[i] ^ encKey[i];
    }
    if (computeDekFingerprint(dek) != envelope.dekFingerprint) {
      dek.fillRange(0, dek.length, 0);
      throw const HostKeystoreUnavailableException(
        'Unwrapped database key fingerprint mismatch.',
      );
    }
    return dek;
  }

  /// Computes the exact 8-char hex fingerprint matching Go's
  /// `dbkey.Key.Fingerprint()` (`SHA256("turing.db.dek.fingerprint.v1:" || dek)[:4]`).
  static String computeDekFingerprint(List<int> dek) {
    final digest = sha256.convert([
      ...utf8.encode(_dekFingerprintDomain),
      ...dek,
    ]);
    final buf = StringBuffer();
    for (var i = 0; i < 4; i++) {
      buf.write(digest.bytes[i].toRadixString(16).padLeft(2, '0'));
    }
    return buf.toString();
  }

  Uint8List _randomBytes(int length) {
    final out = Uint8List(length);
    for (var i = 0; i < length; i++) {
      out[i] = _random.nextInt(256);
    }
    return out;
  }

  String _newKekId() {
    final bytes = _randomBytes(12);
    final hex = bytes
        .map((b) => b.toRadixString(16).padLeft(2, '0'))
        .join();
    return 'kek_$hex';
  }

  static bool _constantTimeEquals(List<int> a, List<int> b) {
    if (a.length != b.length) return false;
    var diff = 0;
    for (var i = 0; i < a.length; i++) {
      diff |= a[i] ^ b[i];
    }
    return diff == 0;
  }
}

/// Default fail-closed host keystore classification used on platforms without
/// a proven hardware-bound non-exportable custody implementation.
class UnclassifiedHostKeystore implements HostKeystore {
  const UnclassifiedHostKeystore();

  @override
  KeyCustodyClass get custodyClass => KeyCustodyClass.encryptionOnly;

  @override
  ExternalWrapperState get externalWrapperState => ExternalWrapperState.unknown;

  @override
  Future<GeneratedWrappedKey> generateAndWrapDek() {
    throw const HostKeystoreUnavailableException(
      'Host keystore is unavailable on this platform.',
    );
  }

  @override
  Future<Uint8List> unwrapDek(WrappedKeyEnvelope envelope) {
    throw const HostKeystoreUnavailableException(
      'Host keystore is unavailable on this platform.',
    );
  }

  @override
  Future<WrappedKeyEnvelope> rewrapDek(WrappedKeyEnvelope existing) {
    throw const HostKeystoreUnavailableException(
      'Host keystore is unavailable on this platform.',
    );
  }

  @override
  Future<void> destroyKek(String kekId) {
    throw const HostKeystoreUnavailableException(
      'Host keystore is unavailable on this platform.',
    );
  }
}

/// Desktop unlock agent for TUR-022 (§Containerized key delivery & gate G11).
///
/// The client is a transient key holder: plaintext DEK bytes live in memory
/// strictly between unwrap and Unlock/StartEncryptionMigration returning, are
/// overwritten with zeros in a `finally` block, are never persisted, and are
/// never logged.
class DatabaseUnlockAgent {
  DatabaseUnlockAgent({
    required this.api,
    required this.keystore,
    this.onBufferZeroed,
  });

  final TuringApi api;
  final HostKeystore keystore;

  /// Optional test hook invoked immediately after a transient DEK buffer has
  /// been zeroed in `finally` (TUR-022 gate G11).
  final void Function(Uint8List zeroedBuffer)? onBufferZeroed;

  int _inFlightOperations = 0;

  /// True only when no unlock or wrap operation is in flight and zero DEK
  /// bytes remain held by this agent.
  bool get isQuiesced => _inFlightOperations == 0;

  /// Fetches the primary wrapper over authenticated loopback gRPC, unwraps it
  /// in host keystore custody, delivers the DEK once via `UnlockDatabase`, and
  /// immediately zeroes the transient DEK buffer.
  Future<DatabaseSecurityStatus> unlock() async {
    _inFlightOperations++;
    Uint8List? dek;
    try {
      final envelope = await api.fetchDatabaseKeyWrapper();
      if (envelope == null) {
        throw const TuringApiException(
          code: 'key_loss',
          message: 'No managed database key wrapper is present.',
        );
      }
      dek = await keystore.unwrapDek(envelope);
      return await api.unlockDatabase(dek: dek);
    } finally {
      _zeroBuffer(dek);
      _inFlightOperations--;
    }
  }

  /// Initial encryption ceremony: generates DEK from host CSPRNG, wraps it via
  /// host keystore, and passes the wrapper directly into staged encryption
  /// migration so the server's swap-intent commits `turing.db.dek` atomically
  /// ONLY if migration succeeds (never overwriting an existing wrapper on
  /// failure/cancel, finding #7). Zeroes the DEK buffer immediately afterwards.
  Future<DatabaseSecurityStatus> enableEncryption() async {
    _inFlightOperations++;
    Uint8List? dek;
    try {
      final generated = await keystore.generateAndWrapDek();
      dek = generated.dek;
      return await api.startEncryptionMigration(
        direction: EncryptionMigrationDirection.encrypt,
        newDek: dek,
        newWrapper: generated.envelope,
      );
    } finally {
      _zeroBuffer(dek);
      _inFlightOperations--;
    }
  }

  /// KEK rotation: fetch -> unwrap -> rewrap under new KEK -> stage `.next` ->
  /// commit without touching `turing.db` (TUR-022 gate G9).
  Future<void> rotateKek() async {
    _inFlightOperations++;
    try {
      final existing = await api.fetchDatabaseKeyWrapper();
      if (existing == null) {
        throw const TuringApiException(
          code: 'key_loss',
          message: 'No managed database key wrapper is present.',
        );
      }
      final rotated = await keystore.rewrapDek(existing);
      await api.storeDatabaseKeyWrapper(
        envelope: rotated,
        stagingRotation: true,
        commitRotation: false,
      );
      await api.storeDatabaseKeyWrapper(commitRotation: true);
    } finally {
      _inFlightOperations--;
    }
  }

  /// Executes the two-phase retirement ceremony (finding #5):
  /// 1. Phase 1 (`prepareOnly: true`): server verifies eligibility and
  ///    predecessor sweep, fences into RETIRING, quiesces handlers/loops,
  ///    closes SQLite, and zeroes the orchestrator DEK. If anything is
  ///    refused, the host KEK is NEVER touched!
  /// 2. Only after Phase 1 succeeds, destroys the host KEK.
  /// 3. Phase 2 (`prepareOnly: false`): server destroys managed wrappers and
  ///    writes the durable retirement receipt.
  Future<RetireDatabaseResult> retireDatabase({
    bool removeEncryptedFiles = false,
  }) async {
    if (!isQuiesced) {
      throw const TuringApiException(
        code: 'client_not_quiesced',
        message: 'Cannot retire while an unlock or key operation is in flight.',
      );
    }
    final existing = await api.fetchDatabaseKeyWrapper();
    if (existing == null) {
      throw const TuringApiException(
        code: 'key_loss',
        message: 'No managed database key wrapper is present.',
      );
    }
    await api.retireDatabase(
      confirmed: true,
      clientKeyHolderQuiesced: isQuiesced,
      kekDestroyedInKeystore: false,
      removeEncryptedFiles: removeEncryptedFiles,
      prepareOnly: true,
    );
    await keystore.destroyKek(existing.kekId);
    return api.retireDatabase(
      confirmed: true,
      clientKeyHolderQuiesced: isQuiesced,
      kekDestroyedInKeystore: true,
      removeEncryptedFiles: removeEncryptedFiles,
      prepareOnly: false,
    );
  }

  void _zeroBuffer(Uint8List? buffer) {
    if (buffer == null) return;
    buffer.fillRange(0, buffer.length, 0);
    onBufferZeroed?.call(buffer);
  }
}
