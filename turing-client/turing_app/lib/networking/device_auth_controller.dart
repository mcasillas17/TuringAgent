import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:grpc/grpc.dart' as grpc;

import '../models/device.dart';
import 'api_client.dart';
import 'auth_storage.dart';
import 'ed25519.dart';
import 'grpc_client.dart';
import 'tls_config.dart';

/// Current authentication health of a paired mobile/remote device.
enum DeviceAuthStatus {
  /// Using a local desktop API key (not a paired Ed25519 device).
  notPaired,

  /// Paired device token is active.
  active,

  /// Rotating the short-lived bearer token via Ed25519 refresh challenge.
  refreshing,

  /// Hub could not be reached to verify or refresh the paired token.
  offline,

  /// A non-network error (such as local secure storage failure) interrupted
  /// credential refresh.
  error,

  /// Hub rejected the paired device credential or refresh challenge
  /// (`UNAUTHENTICATED`): the device was revoked or its key is no longer valid.
  revoked,
}

/// Result of attempting a paired-device token refresh.
final class DeviceRefreshOutcome {
  const DeviceRefreshOutcome._({
    required this.status,
    this.accessToken,
    this.identity,
    this.message,
  });

  const DeviceRefreshOutcome.notPaired()
    : this._(status: DeviceAuthStatus.notPaired);

  const DeviceRefreshOutcome.stillValid({PairedDeviceIdentity? identity})
    : this._(status: DeviceAuthStatus.active, identity: identity);

  const DeviceRefreshOutcome.refreshed({
    required String accessToken,
    required PairedDeviceIdentity identity,
  }) : this._(
         status: DeviceAuthStatus.active,
         accessToken: accessToken,
         identity: identity,
       );

  const DeviceRefreshOutcome.offline({String? message})
    : this._(status: DeviceAuthStatus.offline, message: message);

  const DeviceRefreshOutcome.failed({String? message})
    : this._(status: DeviceAuthStatus.error, message: message);

  const DeviceRefreshOutcome.revoked({String? message})
    : this._(status: DeviceAuthStatus.revoked, message: message);

  final DeviceAuthStatus status;
  final String? accessToken;
  final PairedDeviceIdentity? identity;
  final String? message;

  bool get didRefresh => accessToken != null;
}

typedef PairingApiFactory =
    FutureOr<TuringApi> Function({
      required String baseUrl,
      TuringTlsConfig? tlsConfig,
    });

/// Coordinates SEC-001 device pairing, short-lived bearer token rotation, and
/// explicit revocation detection on top of [DeviceService] and
/// [ClientAuthStorage].
final class DeviceAuthController {
  DeviceAuthController._();

  /// Refresh proactively when fewer than two minutes remain on a short-lived
  /// device token (default server TTL is 15 minutes).
  static const Duration defaultRefreshLeadTime = Duration(minutes: 2);

  /// Generates a fresh Ed25519 device keypair, proves possession to
  /// `DeviceService.CompletePairing`, and persists the hub URL, short-lived
  /// access token, optional TLS trust config, and local device identity.
  static Future<PairedDeviceCredential> pairThisDevice({
    required String backendUrl,
    required String challengeId,
    required String pairingCode,
    required List<int> challengeNonce,
    required String displayName,
    required ClientAuthStorage authStorage,
    TuringTlsConfig? tlsConfig,
    PairingApiFactory? apiFactory,
    Ed25519KeyPair Function()? generateKeyPair,
  }) async {
    final uri = TuringTlsConfig.validatePairingBackendUrl(backendUrl);
    final trimmedChallengeId = challengeId.trim();
    final trimmedPairingCode = pairingCode.trim();
    final trimmedDisplayName = displayName.trim();

    if (trimmedChallengeId.isEmpty) {
      throw const FormatException('Challenge ID is required.');
    }
    if (trimmedPairingCode.isEmpty) {
      throw const FormatException('Pairing code is required.');
    }
    if (challengeNonce.length != 32) {
      throw const FormatException('Challenge nonce must be 32 bytes.');
    }

    final validatedTls = tlsConfig == null || tlsConfig.isEmpty
        ? null
        : TuringTlsConfig.parseAndValidate(
            trustedCaPem: tlsConfig.trustedCaPem,
            certificateFingerprintSha256:
                tlsConfig.certificateFingerprintSha256,
          );

    final keyPair = (generateKeyPair ?? Ed25519.generateKeyPair)();
    final transcript = Ed25519.devicePairingSignPayload(
      challengeId: trimmedChallengeId,
      nonce: challengeNonce,
      publicKey: keyPair.publicKey,
    );
    final signature = Ed25519.sign(seed: keyPair.seed, message: transcript);

    final canonicalUrl = uri.toString();
    final api = apiFactory != null
        ? await apiFactory(baseUrl: canonicalUrl, tlsConfig: validatedTls)
        : TuringGrpcApi(
            baseUrl: canonicalUrl,
            apiKey: '',
            tlsConfig: validatedTls,
          );
    try {
      final credential = await api.completePairing(
        challengeId: trimmedChallengeId,
        pairingCode: trimmedPairingCode,
        displayName: trimmedDisplayName,
        publicKey: keyPair.publicKey,
        signature: signature,
      );

      final identity = PairedDeviceIdentity(
        deviceId: credential.device.deviceId,
        displayName: credential.device.displayName,
        privateKeySeedBase64: base64Encode(keyPair.seed),
        publicKeyBase64: base64Encode(keyPair.publicKey),
        publicKeyFingerprint: credential.device.publicKeyFingerprint.isNotEmpty
            ? credential.device.publicKeyFingerprint
            : keyPair.fingerprintHex,
        scopes: credential.device.scopes,
        tokenId: credential.tokenId,
        tokenExpiresAt: credential.tokenExpiresAt.toUtc(),
        backendUrl: canonicalUrl,
      );

      if (authStorage is TlsTrustStorage) {
        await (authStorage as TlsTrustStorage).saveTlsConfig(validatedTls);
      }
      if (authStorage is PairedDeviceStorage) {
        await (authStorage as PairedDeviceStorage).savePairedDevice(identity);
      }
      await authStorage.save(
        backendUrl: canonicalUrl,
        apiKey: credential.accessToken,
      );
      return credential;
    } finally {
      if (api is ClosableTuringApi) {
        await api.close();
      }
    }
  }

  /// Checks whether this device's short-lived bearer token is expired or near
  /// expiry and rotates it using the stored Ed25519 private key.
  ///
  /// Classifies `UNAUTHENTICATED` failures explicitly as
  /// [DeviceAuthStatus.revoked] and transport failures as
  /// [DeviceAuthStatus.offline] without erasing the stored key until the user
  /// starts re-pairing.
  static Future<DeviceRefreshOutcome> refreshIfNeeded({
    required ClientAuthStorage authStorage,
    required TuringApi apiClient,
    required String backendUrl,
    bool force = false,
    Duration leadTime = defaultRefreshLeadTime,
    DateTime Function()? clock,
  }) async {
    if (authStorage is! PairedDeviceStorage) {
      return const DeviceRefreshOutcome.notPaired();
    }
    final pairedStorage = authStorage as PairedDeviceStorage;
    final PairedDeviceIdentity? identity;
    try {
      identity = await pairedStorage.readPairedDevice();
    } catch (error) {
      return DeviceRefreshOutcome.failed(
        message: 'Could not read stored device credentials: $error',
      );
    }
    if (identity == null) {
      return const DeviceRefreshOutcome.notPaired();
    }
    final normalizedTargetUrl = _normalizeUrl(backendUrl);
    if (identity.backendUrl != null &&
        identity.backendUrl!.isNotEmpty &&
        _normalizeUrl(identity.backendUrl!) != normalizedTargetUrl) {
      return const DeviceRefreshOutcome.notPaired();
    }

    final now = (clock?.call() ?? DateTime.now()).toUtc();
    final expiresAt = identity.tokenExpiresAt;
    if (!force && expiresAt != null && now.add(leadTime).isBefore(expiresAt)) {
      return DeviceRefreshOutcome.stillValid(identity: identity);
    }

    try {
      final challenge = await apiClient.requestTokenRefreshChallenge(
        deviceId: identity.deviceId,
      );
      final transcript = Ed25519.deviceRefreshSignPayload(
        deviceId: identity.deviceId,
        challengeId: challenge.challengeId,
        nonce: challenge.challengeNonce,
        publicKey: identity.publicKey,
      );
      final signature = Ed25519.sign(
        seed: identity.privateKeySeed,
        message: transcript,
      );
      final refreshed = await apiClient.refreshDeviceToken(
        deviceId: identity.deviceId,
        challengeId: challenge.challengeId,
        signature: signature,
        revokePreviousTokens: true,
      );

      // Re-check local storage before writing so an in-flight refresh can
      // never resurrect a device the owner unpaired or replaced mid-flight.
      final current = await pairedStorage.readPairedDevice();
      if (current == null ||
          current.deviceId != identity.deviceId ||
          current.publicKeyFingerprint != identity.publicKeyFingerprint) {
        return current == null
            ? const DeviceRefreshOutcome.notPaired()
            : DeviceRefreshOutcome.stillValid(identity: current);
      }

      final updated = current.withRefreshedToken(
        tokenId: refreshed.tokenId,
        tokenExpiresAt: refreshed.tokenExpiresAt,
        scopes: refreshed.scopes.isNotEmpty ? refreshed.scopes : null,
      );
      await pairedStorage.savePairedDevice(updated);
      await authStorage.save(
        backendUrl: backendUrl,
        apiKey: refreshed.accessToken,
      );
      return DeviceRefreshOutcome.refreshed(
        accessToken: refreshed.accessToken,
        identity: updated,
      );
    } catch (error) {
      if (isAuthFailure(error)) {
        return const DeviceRefreshOutcome.revoked(
          message:
              'This device was revoked or its credential is no longer valid.',
        );
      }
      if (isTransientOfflineError(error)) {
        return DeviceRefreshOutcome.offline(
          message: _offlineDescription(error),
        );
      }
      return DeviceRefreshOutcome.failed(
        message: 'Could not refresh device credentials: $error',
      );
    }
  }

  static String _normalizeUrl(String raw) =>
      raw.trim().replaceFirst(RegExp(r'/+$'), '');

  /// Removes this device's stored paired keypair and bearer token while keeping
  /// the saved backend URL so the user can re-pair immediately.
  static Future<void> clearLocalPairing(ClientAuthStorage authStorage) async {
    final currentUrl = await authStorage.readBackendUrl() ?? '';
    if (authStorage is PairedDeviceStorage) {
      await (authStorage as PairedDeviceStorage).clearPairedDevice();
    }
    await authStorage.save(backendUrl: currentUrl, apiKey: '');
  }

  /// True when [error] represents a gRPC `UNAUTHENTICATED` rejection (expired
  /// token or revoked device).
  static bool isAuthFailure(Object error) {
    if (error is grpc.GrpcError) {
      return error.code == grpc.StatusCode.unauthenticated;
    }
    if (error is TuringApiException) {
      return error.code == 'unauthenticated';
    }
    return false;
  }

  /// True when [error] represents an offline/unreachable hub rather than a
  /// credential refusal.
  static bool isTransientOfflineError(Object error) {
    if (error is SocketException || error is TimeoutException) return true;
    if (error is grpc.GrpcError) {
      return error.code == grpc.StatusCode.unavailable ||
          error.code == grpc.StatusCode.deadlineExceeded ||
          error.code == grpc.StatusCode.unknown;
    }
    if (error is TuringApiException) {
      return error.code == 'unavailable' || error.code == 'deadline_exceeded';
    }
    return false;
  }

  static String _offlineDescription(Object error) {
    if (error is TuringApiException && error.message.isNotEmpty) {
      return error.message;
    }
    if (error is grpc.GrpcError &&
        error.message != null &&
        error.message!.isNotEmpty) {
      return error.message!;
    }
    return 'Could not reach the Turing hub.';
  }
}
