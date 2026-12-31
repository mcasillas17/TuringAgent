import 'dart:typed_data';

import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:grpc/grpc.dart' as grpc;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';
import 'package:turing_flutter_app/generated/turing/v1/devices.pbgrpc.dart'
    as devicegrpc;
import 'package:turing_flutter_app/models/device.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/grpc_client.dart';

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
}

class _FakeDeviceService extends devicegrpc.DeviceServiceBase {
  _FakeDeviceService({this.failure});

  final int? failure;
  final listed = <devicegrpc.ListDevicesRequest>[];
  final created = <devicegrpc.CreatePairingChallengeRequest>[];
  final revoked = <devicegrpc.RevokeDeviceRequest>[];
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
  ) => throw UnimplementedError();

  @override
  Future<devicegrpc.RequestTokenRefreshChallengeResponse>
  requestTokenRefreshChallenge(
    grpc.ServiceCall call,
    devicegrpc.RequestTokenRefreshChallengeRequest request,
  ) => throw UnimplementedError();

  @override
  Future<devicegrpc.RefreshDeviceTokenResponse> refreshDeviceToken(
    grpc.ServiceCall call,
    devicegrpc.RefreshDeviceTokenRequest request,
  ) => throw UnimplementedError();
}
