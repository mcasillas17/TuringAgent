import 'dart:convert';
import 'dart:typed_data';

import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:grpc/grpc.dart' as grpc;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';
import 'package:turing_flutter_app/generated/turing/v1/devices.pbgrpc.dart'
    as devicegrpc;
import 'package:turing_flutter_app/models/device.dart';
import 'package:turing_flutter_app/models/model_provider.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/auth_storage.dart';
import 'package:turing_flutter_app/networking/device_auth_controller.dart';
import 'package:turing_flutter_app/networking/ed25519.dart';
import 'package:turing_flutter_app/networking/grpc_client.dart';
import 'package:turing_flutter_app/networking/tls_config.dart';

void main() {
  Future<TuringGrpcApi> connect(grpc.Service service) async {
    final server = grpc.Server.create(services: [service]);
    await server.serve(address: '127.0.0.1', port: 0);
    final channel = grpc.ClientChannel(
      '127.0.0.1',
      port: server.port!,
      options: const grpc.ChannelOptions(
        credentials: grpc.ChannelCredentials.insecure(),
      ),
    );
    addTearDown(() async {
      await channel.shutdown();
      await server.shutdown();
    });
    return TuringGrpcApi(
      baseUrl: 'http://127.0.0.1:${server.port}',
      apiKey: 'client-key',
      channel: channel,
    );
  }

  test('listDevices sends includeRevoked, auth header, and maps fields', () async {
    final service = _FakeDeviceService();
    final api = await connect(service);

    final devices = await api.listDevices(includeRevoked: true);

    expect(service.listed.single.includeRevoked, isTrue);
    expect(service.metadata['authorization'], 'Bearer client-key');
    expect(service.deadline, isNotNull);
    expect(devices, hasLength(1));
    final device = devices.single;
    expect(device.deviceId, 'dev_1');
    expect(device.displayName, 'MacBook Air');
    expect(device.status, DeviceStatus.active);
    expect(device.scopes, [DeviceScope.read, DeviceScope.chat]);
    expect(device.lastSeenAt, isNotNull);
  });

  test('createPairingChallenge maps request scopes, TTL, and challenge payload', () async {
    final service = _FakeDeviceService();
    final api = await connect(service);

    final challenge = await api.createPairingChallenge(
      displayName: 'iPad Pro',
      scopes: const [DeviceScope.read, DeviceScope.approvals],
      ttlSeconds: 180,
    );

    final req = service.created.single;
    expect(req.displayName, 'iPad Pro');
    expect(req.ttlSeconds, 180);
    expect(req.scopes, [
      devicegrpc.DeviceScope.DEVICE_SCOPE_READ,
      devicegrpc.DeviceScope.DEVICE_SCOPE_APPROVALS,
    ]);
    expect(challenge.challengeId, 'dch_1');
    expect(challenge.pairingCode, 'tpc_one_time_secret');
    expect(challenge.challengeNonce, Uint8List.fromList(List.filled(32, 7)));
    expect(challenge.challengeNonceBase64Url, isNotEmpty);
  });

  test('revokeDevice forwards deviceId and reason and maps revoked status', () async {
    final service = _FakeDeviceService();
    final api = await connect(service);

    final revoked = await api.revokeDevice(
      deviceId: 'dev_1',
      reason: 'lost laptop',
    );

    expect(service.revoked.single.deviceId, 'dev_1');
    expect(service.revoked.single.reason, 'lost laptop');
    expect(revoked.status, DeviceStatus.revoked);
    expect(revoked.revokedReason, 'lost laptop');
    expect(revoked.revokedAt, isNotNull);
  });

  test('gRPC failures map to TuringApiException status codes', () async {
    final cases = {
      grpc.StatusCode.unauthenticated: 'unauthenticated',
      grpc.StatusCode.alreadyExists: 'already_exists',
      grpc.StatusCode.permissionDenied: 'permission_denied',
      grpc.StatusCode.notFound: 'not_found',
      grpc.StatusCode.unimplemented: 'unimplemented',
      grpc.StatusCode.unavailable: 'unavailable',
      grpc.StatusCode.internal: 'devices_error',
    };
    for (final entry in cases.entries) {
      final api = await connect(_FakeDeviceService(failure: entry.key));
      await expectLater(
        api.listDevices(),
        throwsA(
          isA<TuringApiException>().having(
            (error) => error.code,
            'code',
            entry.value,
          ),
        ),
      );
    }
  });

  test('completePairing and refreshDeviceToken verify Ed25519 signatures over gRPC', () async {
    final service = _FakeDeviceService();
    final api = await connect(service);
    final storage = _MemoryDeviceStorage();
    final nonce = Uint8List.fromList(List.filled(32, 0x33));

    final credential = await DeviceAuthController.pairThisDevice(
      backendUrl: 'http://127.0.0.1:3000',
      challengeId: 'dch_pair_1',
      pairingCode: 'tpc_secret_1',
      challengeNonce: nonce,
      displayName: 'My Phone',
      authStorage: storage,
      apiFactory: ({required baseUrl, tlsConfig}) => api,
    );

    expect(credential.device.deviceId, 'dev_paired');
    expect(credential.accessToken, 'tdt_initial_token');
    expect(storage.apiKey, 'tdt_initial_token');
    expect(storage.pairedDevice, isNotNull);
    expect(storage.pairedDevice!.deviceId, 'dev_paired');
    expect(service.completedPairing.single.challengeId, 'dch_pair_1');
    expect(
      Ed25519.verify(
        publicKey: service.completedPairing.single.publicKey,
        message: Ed25519.devicePairingSignPayload(
          challengeId: 'dch_pair_1',
          nonce: nonce,
          publicKey: service.completedPairing.single.publicKey,
        ),
        signature: service.completedPairing.single.signature,
      ),
      isTrue,
    );

    // Token is still valid before lead time -> no network refresh needed.
    final validOutcome = await DeviceAuthController.refreshIfNeeded(
      authStorage: storage,
      apiClient: api,
      backendUrl: 'http://127.0.0.1:3000',
      clock: () => credential.tokenExpiresAt.subtract(const Duration(minutes: 5)),
    );
    expect(validOutcome.status, DeviceAuthStatus.active);
    expect(validOutcome.didRefresh, isFalse);

    // Near expiry -> requests refresh challenge, signs, rotates token, saves.
    final rotated = await DeviceAuthController.refreshIfNeeded(
      authStorage: storage,
      apiClient: api,
      backendUrl: 'http://127.0.0.1:3000',
      clock: () => credential.tokenExpiresAt.subtract(const Duration(seconds: 30)),
    );
    expect(rotated.status, DeviceAuthStatus.active);
    expect(rotated.didRefresh, isTrue);
    expect(rotated.accessToken, 'tdt_rotated_token');
    expect(storage.apiKey, 'tdt_rotated_token');
    expect(
      Ed25519.verify(
        publicKey: storage.pairedDevice!.publicKey,
        message: Ed25519.deviceRefreshSignPayload(
          deviceId: 'dev_paired',
          challengeId: 'rch_1',
          nonce: List.filled(32, 0x44),
          publicKey: storage.pairedDevice!.publicKey,
        ),
        signature: service.refreshedTokens.single.signature,
      ),
      isTrue,
    );

    // Revoked device returns DeviceAuthStatus.revoked on unauthenticated refresh.
    service.refreshFailure = grpc.StatusCode.unauthenticated;
    final revokedOutcome = await DeviceAuthController.refreshIfNeeded(
      authStorage: storage,
      apiClient: api,
      backendUrl: 'http://127.0.0.1:3000',
      force: true,
    );
    expect(revokedOutcome.status, DeviceAuthStatus.revoked);

    // Offline hub returns DeviceAuthStatus.offline without erasing identity.
    service.refreshFailure = grpc.StatusCode.unavailable;
    final offlineOutcome = await DeviceAuthController.refreshIfNeeded(
      authStorage: storage,
      apiClient: api,
      backendUrl: 'http://127.0.0.1:3000',
      force: true,
    );
    expect(offlineOutcome.status, DeviceAuthStatus.offline);
    expect(storage.pairedDevice, isNotNull);

    // Clear pairing wipes local key and token while retaining backend URL.
    await DeviceAuthController.clearLocalPairing(storage);
    expect(storage.pairedDevice, isNull);
    expect(storage.apiKey, isEmpty);
    expect(storage.backendUrl, 'http://127.0.0.1:3000');
  });

  test('in-flight refresh never resurrects a device unpaired mid-flight', () async {
    final service = _FakeDeviceService();
    final api = await connect(service);
    final storage = _MemoryDeviceStorage();
    final nonce = Uint8List.fromList(List.filled(32, 0x33));

    await DeviceAuthController.pairThisDevice(
      backendUrl: 'http://127.0.0.1:3000',
      challengeId: 'dch_race',
      pairingCode: 'tpc_race',
      challengeNonce: nonce,
      displayName: 'Phone',
      authStorage: storage,
      apiFactory: ({required baseUrl, tlsConfig}) => api,
    );

    // Clear local pairing right before the refresh RPC finishes.
    service.onRefresh = () async {
      await DeviceAuthController.clearLocalPairing(storage);
    };

    final outcome = await DeviceAuthController.refreshIfNeeded(
      authStorage: storage,
      apiClient: api,
      backendUrl: 'http://127.0.0.1:3000',
      force: true,
    );
    expect(outcome.status, DeviceAuthStatus.notPaired);
    expect(outcome.didRefresh, isFalse);
    expect(storage.pairedDevice, isNull);
    expect(storage.apiKey, isEmpty);
  });

  test('refreshIfNeeded distinguishes hub mismatch and non-network storage errors', () async {
    final service = _FakeDeviceService();
    final api = await connect(service);
    final storage = _MemoryDeviceStorage();
    final nonce = Uint8List.fromList(List.filled(32, 0x33));

    await DeviceAuthController.pairThisDevice(
      backendUrl: 'https://hub-a.example:3000',
      challengeId: 'dch_hub_a',
      pairingCode: 'tpc_hub_a',
      challengeNonce: nonce,
      displayName: 'Phone',
      authStorage: storage,
      apiFactory: ({required baseUrl, tlsConfig}) => api,
    );

    // Different hub URL returns notPaired without sending hub-a's device ID.
    final mismatched = await DeviceAuthController.refreshIfNeeded(
      authStorage: storage,
      apiClient: api,
      backendUrl: 'https://hub-b.example:3000',
      force: true,
    );
    expect(mismatched.status, DeviceAuthStatus.notPaired);
    expect(service.refreshedTokens, isEmpty);

    // Local storage error is reported as DeviceAuthStatus.error, not offline.
    storage.failReads = true;
    final storageFailure = await DeviceAuthController.refreshIfNeeded(
      authStorage: storage,
      apiClient: api,
      backendUrl: 'https://hub-a.example:3000',
      force: true,
    );
    expect(storageFailure.status, DeviceAuthStatus.error);
  });
}

class _MemoryDeviceStorage
    implements ClientAuthStorage, TlsTrustStorage, PairedDeviceStorage {
  String? backendUrl;
  String? apiKey;
  String? modelProvider = localModelProvider;
  String? localEngineId;
  TuringTlsConfig? tlsConfig;
  PairedDeviceIdentity? pairedDevice;
  bool failReads = false;

  @override
  Future<void> save({
    required String backendUrl,
    required String apiKey,
  }) async {
    this.backendUrl = backendUrl;
    this.apiKey = apiKey;
  }

  @override
  Future<String?> readBackendUrl() async => backendUrl;

  @override
  Future<String?> readApiKey() async => apiKey;

  @override
  Future<String?> readModelProvider() async => modelProvider;

  @override
  Future<void> saveModelProvider(String provider) async {
    modelProvider = provider;
  }

  @override
  Future<String?> readLocalEngineId() async => localEngineId;

  @override
  Future<void> saveLocalEngineId(String? engineId) async {
    localEngineId = engineId;
  }

  @override
  Future<TuringTlsConfig?> readTlsConfig() async => tlsConfig;

  @override
  Future<void> saveTlsConfig(TuringTlsConfig? config) async {
    tlsConfig = config;
  }

  @override
  Future<PairedDeviceIdentity?> readPairedDevice() async {
    if (failReads) throw StateError('keychain locked');
    return pairedDevice;
  }

  @override
  Future<void> savePairedDevice(PairedDeviceIdentity identity) async {
    final roundTripped = PairedDeviceIdentity.tryParseJson(
      jsonEncode(identity.toJson()),
    );
    pairedDevice = roundTripped;
  }

  @override
  Future<void> clearPairedDevice() async {
    pairedDevice = null;
  }
}

class _FakeDeviceService extends devicegrpc.DeviceServiceBase {
  _FakeDeviceService({this.failure});

  final int? failure;
  int? refreshFailure;
  Future<void> Function()? onRefresh;
  final listed = <devicegrpc.ListDevicesRequest>[];
  final created = <devicegrpc.CreatePairingChallengeRequest>[];
  final revoked = <devicegrpc.RevokeDeviceRequest>[];
  final completedPairing = <devicegrpc.CompletePairingRequest>[];
  final refreshedTokens = <devicegrpc.RefreshDeviceTokenRequest>[];
  Map<String, String> metadata = const {};
  DateTime? deadline;

  @override
  Future<devicegrpc.ListDevicesResponse> listDevices(
    grpc.ServiceCall call,
    devicegrpc.ListDevicesRequest request,
  ) async {
    listed.add(request);
    metadata = Map.of(call.clientMetadata ?? const {});
    deadline = call.deadline;
    if (failure != null) throw grpc.GrpcError.custom(failure!, 'denied');
    return devicegrpc.ListDevicesResponse(
      devices: [
        devicegrpc.DeviceRecord(
          deviceId: 'dev_1',
          displayName: 'MacBook Air',
          publicKeyFingerprint: 'a' * 64,
          scopes: [
            devicegrpc.DeviceScope.DEVICE_SCOPE_READ,
            devicegrpc.DeviceScope.DEVICE_SCOPE_CHAT,
          ],
          status: devicegrpc.DeviceStatus.DEVICE_STATUS_ACTIVE,
          createdAt: Timestamp(seconds: Int64(1798700000)),
          lastSeenAt: Timestamp(seconds: Int64(1798703600)),
        ),
      ],
    );
  }

  @override
  Future<devicegrpc.CreatePairingChallengeResponse> createPairingChallenge(
    grpc.ServiceCall call,
    devicegrpc.CreatePairingChallengeRequest request,
  ) async {
    created.add(request);
    if (failure != null) throw grpc.GrpcError.custom(failure!, 'denied');
    return devicegrpc.CreatePairingChallengeResponse(
      challengeId: 'dch_1',
      pairingCode: 'tpc_one_time_secret',
      challengeNonce: List.filled(32, 7),
      displayName: request.displayName,
      scopes: request.scopes,
      expiresAt: Timestamp(seconds: Int64(1798704000)),
    );
  }

  @override
  Future<devicegrpc.RevokeDeviceResponse> revokeDevice(
    grpc.ServiceCall call,
    devicegrpc.RevokeDeviceRequest request,
  ) async {
    revoked.add(request);
    if (failure != null) throw grpc.GrpcError.custom(failure!, 'denied');
    return devicegrpc.RevokeDeviceResponse(
      device: devicegrpc.DeviceRecord(
        deviceId: request.deviceId,
        displayName: 'MacBook Air',
        publicKeyFingerprint: 'a' * 64,
        scopes: [devicegrpc.DeviceScope.DEVICE_SCOPE_READ],
        status: devicegrpc.DeviceStatus.DEVICE_STATUS_REVOKED,
        createdAt: Timestamp(seconds: Int64(1798700000)),
        revokedAt: Timestamp(seconds: Int64(1798704100)),
        revokedReason: request.reason,
      ),
    );
  }

  @override
  Future<devicegrpc.CompletePairingResponse> completePairing(
    grpc.ServiceCall call,
    devicegrpc.CompletePairingRequest request,
  ) async {
    completedPairing.add(request);
    if (failure != null) throw grpc.GrpcError.custom(failure!, 'denied');
    return devicegrpc.CompletePairingResponse(
      device: devicegrpc.DeviceRecord(
        deviceId: 'dev_paired',
        displayName: request.displayName,
        publicKeyFingerprint: Ed25519.publicKeyFingerprintHex(
          request.publicKey,
        ),
        publicKey: request.publicKey,
        scopes: [
          devicegrpc.DeviceScope.DEVICE_SCOPE_READ,
          devicegrpc.DeviceScope.DEVICE_SCOPE_CHAT,
          devicegrpc.DeviceScope.DEVICE_SCOPE_APPROVALS,
        ],
        status: devicegrpc.DeviceStatus.DEVICE_STATUS_ACTIVE,
        createdAt: Timestamp(seconds: Int64(1798700000)),
      ),
      accessToken: 'tdt_initial_token',
      tokenExpiresAt: Timestamp(seconds: Int64(1798700900)),
      tokenId: 'tok_1',
    );
  }

  @override
  Future<devicegrpc.RequestTokenRefreshChallengeResponse>
  requestTokenRefreshChallenge(
    grpc.ServiceCall call,
    devicegrpc.RequestTokenRefreshChallengeRequest request,
  ) async {
    final code = refreshFailure ?? failure;
    if (code != null) throw grpc.GrpcError.custom(code, 'denied');
    return devicegrpc.RequestTokenRefreshChallengeResponse(
      challengeId: 'rch_1',
      challengeNonce: List.filled(32, 0x44),
      expiresAt: Timestamp(seconds: Int64(1798701000)),
    );
  }

  @override
  Future<devicegrpc.RefreshDeviceTokenResponse> refreshDeviceToken(
    grpc.ServiceCall call,
    devicegrpc.RefreshDeviceTokenRequest request,
  ) async {
    refreshedTokens.add(request);
    await onRefresh?.call();
    final code = refreshFailure ?? failure;
    if (code != null) throw grpc.GrpcError.custom(code, 'denied');
    return devicegrpc.RefreshDeviceTokenResponse(
      accessToken: 'tdt_rotated_token',
      tokenExpiresAt: Timestamp(seconds: Int64(1798701800)),
      tokenId: 'tok_2',
      scopes: [
        devicegrpc.DeviceScope.DEVICE_SCOPE_READ,
        devicegrpc.DeviceScope.DEVICE_SCOPE_CHAT,
        devicegrpc.DeviceScope.DEVICE_SCOPE_APPROVALS,
      ],
    );
  }
}
