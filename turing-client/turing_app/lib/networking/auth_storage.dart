import 'dart:convert';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import '../models/blind_relay.dart';
import '../models/device.dart';
import 'tls_config.dart';

abstract class ClientAuthStorage {
  Future<void> save({required String backendUrl, required String apiKey});

  Future<String?> readBackendUrl();

  Future<String?> readApiKey();

  /// Which model provider to send with. A preference, not a per-conversation
  /// decision — it lived above the composer on every chat, which put a setting
  /// you change once in the way of the thing you do constantly.
  Future<String?> readModelProvider();

  Future<void> saveModelProvider(String provider);

  /// Optional preferred local engine ID (such as `'ds4'`, `'ollama'`, or
  /// `'openai'`) when using the local provider, or `null` to inherit the
  /// host's default local engine.
  Future<String?> readLocalEngineId() async => null;

  Future<void> saveLocalEngineId(String? engineId) async {}
}

/// Opt-in persistence for the owner's dark/light theme preference so existing
/// [ClientAuthStorage] test fakes remain unaffected.
abstract interface class ThemePreferenceStorage {
  Future<String?> readThemeMode();

  Future<void> saveThemeMode(String mode);
}

/// Opt-in persistence for custom server TLS CA PEM / leaf SHA-256 fingerprint
/// pinning so existing [ClientAuthStorage] test fakes remain unaffected.
abstract interface class TlsTrustStorage {
  Future<TuringTlsConfig?> readTlsConfig();

  Future<void> saveTlsConfig(TuringTlsConfig? config);
}

/// Opt-in persistence for this device's paired SEC-001 Ed25519 identity and
/// token expiry metadata so existing [ClientAuthStorage] test fakes remain
/// unaffected.
abstract interface class PairedDeviceStorage {
  Future<PairedDeviceIdentity?> readPairedDevice();

  Future<void> savePairedDevice(PairedDeviceIdentity identity);

  Future<void> clearPairedDevice();
}

/// Opt-in persistence for MOB-002 private blind-relay client configuration
/// (relay HTTPS URL, pinned hub public keys, and this device's local Ed25519 +
/// X25519 keypairs) so existing [ClientAuthStorage] test fakes remain
/// unaffected.
abstract interface class BlindRelayStorage {
  Future<BlindRelayConfig?> readBlindRelayConfig();

  Future<void> saveBlindRelayConfig(BlindRelayConfig? config);
}

class AuthStorage
    implements
        ClientAuthStorage,
        ThemePreferenceStorage,
        TlsTrustStorage,
        PairedDeviceStorage,
        BlindRelayStorage {
  const AuthStorage([this._storage = _defaultStorage]);

  /// macOS defaults to the data-protection keychain, which only works for an
  /// app signed with a keychain-access-group entitlement. A locally built
  /// (adhoc-signed) app has no such entitlement, so every write fails at the OS
  /// layer and the Future never completes — the Settings screen sits on
  /// "Saving..." forever with no error. The legacy file-based keychain works
  /// without a signing identity, which is what a local-first desktop app needs.
  ///
  /// iOS keeps credentials strictly on-device (`first_unlock_this_device`,
  /// `synchronizable: false`) so paired Ed25519 keys never sync to iCloud.
  static const _defaultStorage = FlutterSecureStorage(
    mOptions: MacOsOptions(usesDataProtectionKeychain: false),
    iOptions: IOSOptions(
      accessibility: KeychainAccessibility.first_unlock_this_device,
      synchronizable: false,
    ),
    aOptions: AndroidOptions(),
  );

  final FlutterSecureStorage _storage;
  static const _backendUrlKey = 'turing_backend_url';
  static const _apiKeyKey = 'turing_api_key';
  static const _modelProviderKey = 'turing_model_provider';
  static const _localEngineIdKey = 'turing_local_engine_id';
  static const _themeModeKey = 'turing_theme_mode';
  static const _tlsCaPemKey = 'turing_tls_ca_pem';
  static const _tlsCertFingerprintKey = 'turing_tls_cert_fingerprint';
  static const _pairedDeviceKey = 'turing_paired_device_identity';
  static const _blindRelayConfigKey = 'turing_blind_relay_config';

  @override
  Future<void> save({
    required String backendUrl,
    required String apiKey,
  }) async {
    await _storage.write(key: _backendUrlKey, value: backendUrl.trim());
    await _storage.write(key: _apiKeyKey, value: apiKey.trim());
  }

  @override
  Future<String?> readModelProvider() => _storage.read(key: _modelProviderKey);

  @override
  Future<void> saveModelProvider(String provider) =>
      _storage.write(key: _modelProviderKey, value: provider.trim());

  @override
  Future<String?> readLocalEngineId() async {
    final raw = await _storage.read(key: _localEngineIdKey);
    if (raw == null || raw.trim().isEmpty) return null;
    return raw.trim();
  }

  @override
  Future<void> saveLocalEngineId(String? engineId) async {
    final trimmed = engineId?.trim() ?? '';
    if (trimmed.isEmpty) {
      await _storage.delete(key: _localEngineIdKey);
      return;
    }
    await _storage.write(key: _localEngineIdKey, value: trimmed);
  }

  @override
  Future<String?> readThemeMode() => _storage.read(key: _themeModeKey);

  @override
  Future<void> saveThemeMode(String mode) =>
      _storage.write(key: _themeModeKey, value: mode.trim());

  @override
  Future<TuringTlsConfig?> readTlsConfig() async {
    final caPem = await _storage.read(key: _tlsCaPemKey);
    final fingerprint = await _storage.read(key: _tlsCertFingerprintKey);
    final hasCa = caPem != null && caPem.trim().isNotEmpty;
    final hasPin = fingerprint != null && fingerprint.trim().isNotEmpty;
    if (!hasCa && !hasPin) return null;
    return TuringTlsConfig(
      trustedCaPem: hasCa ? caPem.trim() : null,
      certificateFingerprintSha256: hasPin ? fingerprint.trim() : null,
    );
  }

  @override
  Future<void> saveTlsConfig(TuringTlsConfig? config) async {
    if (config == null || config.isEmpty) {
      await _storage.delete(key: _tlsCaPemKey);
      await _storage.delete(key: _tlsCertFingerprintKey);
      return;
    }
    if (config.hasCustomCa) {
      await _storage.write(key: _tlsCaPemKey, value: config.trustedCaPem!.trim());
    } else {
      await _storage.delete(key: _tlsCaPemKey);
    }
    if (config.hasFingerprintPin) {
      await _storage.write(
        key: _tlsCertFingerprintKey,
        value: config.certificateFingerprintSha256!.trim(),
      );
    } else {
      await _storage.delete(key: _tlsCertFingerprintKey);
    }
  }

  @override
  Future<PairedDeviceIdentity?> readPairedDevice() async {
    final raw = await _storage.read(key: _pairedDeviceKey);
    if (raw == null || raw.isEmpty) return null;
    return PairedDeviceIdentity.tryParseJson(raw);
  }

  @override
  Future<void> savePairedDevice(PairedDeviceIdentity identity) async {
    await _storage.write(
      key: _pairedDeviceKey,
      value: jsonEncode(identity.toJson()),
    );
  }

  @override
  Future<void> clearPairedDevice() async {
    await _storage.delete(key: _pairedDeviceKey);
  }

  @override
  Future<BlindRelayConfig?> readBlindRelayConfig() async {
    final raw = await _storage.read(key: _blindRelayConfigKey);
    if (raw == null || raw.isEmpty) return null;
    return BlindRelayConfig.tryParseJson(raw);
  }

  @override
  Future<void> saveBlindRelayConfig(BlindRelayConfig? config) async {
    if (config == null) {
      await _storage.delete(key: _blindRelayConfigKey);
      return;
    }
    await _storage.write(
      key: _blindRelayConfigKey,
      value: jsonEncode(config.toJson()),
    );
  }

  @override
  Future<String?> readBackendUrl() => _storage.read(key: _backendUrlKey);

  @override
  Future<String?> readApiKey() => _storage.read(key: _apiKeyKey);
}
