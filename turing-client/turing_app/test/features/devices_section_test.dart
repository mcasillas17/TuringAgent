import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/settings/devices_section.dart';
import 'package:turing_flutter_app/features/settings/settings_screen.dart';
import 'package:turing_flutter_app/models/device.dart';
import 'package:turing_flutter_app/models/model_provider.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/auth_storage.dart';

import '../support/no_automations_api.dart';
import '../support/no_external_agents_api.dart';
import '../support/no_integrations_api.dart';
import '../support/no_mcp_registry_api.dart';
import '../support/no_memory_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_team_api.dart';
import '../support/no_telemetry_api.dart';

class _FakeAuthStorage implements ClientAuthStorage {
  @override
  Future<String?> readApiKey() async => 'key';

  @override
  Future<String?> readBackendUrl() async => 'https://turing.local:3000';

  @override
  Future<String?> readModelProvider() async => localModelProvider;

  @override
  Future<void> save({
    required String backendUrl,
    required String apiKey,
  }) async {}

  @override
  Future<void> saveModelProvider(String provider) async {}

  @override
  Future<String?> readLocalEngineId() async => null;

  @override
  Future<void> saveLocalEngineId(String? engineId) async {}
}

class _FakeDevicesApi extends TuringApi
    with
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoIntegrationsApi,
        NoMcpRegistryApi,
        NoMemoryApi,
        NoSessionLifecycleApi,
        NoSkillsApi,
        NoTeamApi,
        NoTelemetryApi {
  _FakeDevicesApi({List<PairedDevice>? initialDevices})
    : devices = List.of(initialDevices ?? const []);

  final List<PairedDevice> devices;
  bool failListOnce = false;
  String? lastCreatedName;
  List<DeviceScope>? lastCreatedScopes;
  int? lastCreatedTtl;
  String? lastRevokedId;
  String? lastRevokedReason;

  @override
  Future<List<PairedDevice>> listDevices({bool includeRevoked = true}) async {
    if (failListOnce) {
      failListOnce = false;
      throw const TuringApiException(
        code: 'unavailable',
        message: 'backend unreachable',
      );
    }
    if (includeRevoked) return List.of(devices);
    return devices.where((d) => d.isActive).toList(growable: false);
  }

  @override
  Future<DevicePairingChallenge> createPairingChallenge({
    String displayName = '',
    List<DeviceScope> scopes = DeviceScope.defaults,
    int ttlSeconds = 300,
  }) async {
    lastCreatedName = displayName;
    lastCreatedScopes = List.of(scopes);
    lastCreatedTtl = ttlSeconds;
    return DevicePairingChallenge(
      challengeId: 'dch_01TEST',
      pairingCode: 'tpc_one_time_code_xyz',
      challengeNonce: Uint8List.fromList(List.filled(32, 0x2a)),
      displayName: displayName,
      scopes: scopes,
      expiresAt: DateTime.utc(2026, 12, 31, 15, 5),
    );
  }

  @override
  Future<PairedDevice> revokeDevice({
    required String deviceId,
    String reason = '',
  }) async {
    lastRevokedId = deviceId;
    lastRevokedReason = reason;
    final idx = devices.indexWhere((d) => d.deviceId == deviceId);
    final old = devices[idx];
    final updated = PairedDevice(
      deviceId: old.deviceId,
      displayName: old.displayName,
      publicKeyFingerprint: old.publicKeyFingerprint,
      scopes: old.scopes,
      status: DeviceStatus.revoked,
      createdAt: old.createdAt,
      lastSeenAt: old.lastSeenAt,
      revokedAt: DateTime.utc(2026, 12, 31, 16, 0),
      revokedReason: reason,
    );
    devices[idx] = updated;
    return updated;
  }

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

void main() {
  PairedDevice sampleActive() => PairedDevice(
    deviceId: 'dev_active',
    displayName: 'Remote MacBook',
    publicKeyFingerprint: '0123456789abcdef' * 4,
    scopes: const [DeviceScope.read, DeviceScope.chat],
    status: DeviceStatus.active,
    createdAt: DateTime.utc(2026, 12, 30, 10, 0),
    lastSeenAt: DateTime.utc(2026, 12, 31, 14, 30),
  );

  PairedDevice sampleRevoked() => PairedDevice(
    deviceId: 'dev_old',
    displayName: 'Old Tablet',
    publicKeyFingerprint: 'fedcba9876543210' * 4,
    scopes: const [DeviceScope.read],
    status: DeviceStatus.revoked,
    createdAt: DateTime.utc(2026, 12, 20, 9, 0),
    revokedAt: DateTime.utc(2026, 12, 25, 11, 15),
    revokedReason: 'sold hardware',
  );

  testWidgets('lists active and revoked devices with status and last seen', (
    tester,
  ) async {
    final api = _FakeDevicesApi(
      initialDevices: [sampleActive(), sampleRevoked()],
    );

    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: SingleChildScrollView(child: DevicesSection(apiClient: api)),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('Remote MacBook'), findsOneWidget);
    expect(find.text('Active'), findsOneWidget);
    expect(find.textContaining('Last seen 2026-12-31 14:30 UTC'), findsOneWidget);
    expect(find.text('Old Tablet'), findsOneWidget);
    expect(find.text('Revoked'), findsOneWidget);
    expect(find.textContaining('sold hardware'), findsOneWidget);

    // Toggle "Show revoked devices" off hides revoked rows.
    await tester.tap(find.byType(Switch));
    await tester.pumpAndSettle();
    expect(find.text('Remote MacBook'), findsOneWidget);
    expect(find.text('Old Tablet'), findsNothing);
  });

  testWidgets('creates a pairing challenge and displays one-time credentials', (
    tester,
  ) async {
    final api = _FakeDevicesApi();

    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: SingleChildScrollView(child: DevicesSection(apiClient: api)),
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.textContaining('No paired devices yet'), findsOneWidget);

    await tester.tap(find.text('Pair device'));
    await tester.pumpAndSettle();

    await tester.enterText(find.byType(TextField), 'Studio iPad');
    await tester.tap(find.text('Create challenge'));
    await tester.pumpAndSettle();

    expect(api.lastCreatedName, 'Studio iPad');
    expect(api.lastCreatedScopes, DeviceScope.defaults);
    expect(api.lastCreatedTtl, 300);

    expect(find.text('Pairing challenge ready'), findsOneWidget);
    expect(find.text('dch_01TEST'), findsOneWidget);
    expect(find.text('tpc_one_time_code_xyz'), findsOneWidget);

    await tester.tap(find.text('Done'));
    await tester.pumpAndSettle();
    expect(find.text('Pairing challenge ready'), findsNothing);
  });

  testWidgets('revokes an active device after confirmation with reason', (
    tester,
  ) async {
    final api = _FakeDevicesApi(initialDevices: [sampleActive()]);

    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: SingleChildScrollView(child: DevicesSection(apiClient: api)),
        ),
      ),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.text('Revoke'));
    await tester.pumpAndSettle();

    expect(find.text('Revoke "Remote MacBook"?'), findsOneWidget);
    await tester.enterText(find.byType(TextField), 'lost in transit');
    await tester.tap(find.widgetWithText(FilledButton, 'Revoke'));
    await tester.pumpAndSettle();

    expect(api.lastRevokedId, 'dev_active');
    expect(api.lastRevokedReason, 'lost in transit');
    expect(find.text('Revoked'), findsOneWidget);
    expect(find.textContaining('lost in transit'), findsOneWidget);
  });

  testWidgets('retries cleanly after a load error and mounts inside SettingsScreen', (
    tester,
  ) async {
    final api = _FakeDevicesApi(initialDevices: [sampleActive()])
      ..failListOnce = true;

    await tester.pumpWidget(
      MaterialApp(
        home: SettingsScreen(authStorage: _FakeAuthStorage(), apiClient: api),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('Paired devices'), findsOneWidget);
    expect(find.textContaining('Could not load paired devices'), findsOneWidget);

    await tester.ensureVisible(find.text('Retry'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Retry'));
    await tester.pumpAndSettle();
    expect(find.text('Remote MacBook'), findsOneWidget);
  });

  testWidgets('clamps multibyte device names to the 128-byte UTF-8 server bound', (
    tester,
  ) async {
    final api = _FakeDevicesApi();

    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: SingleChildScrollView(child: DevicesSection(apiClient: api)),
        ),
      ),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.text('Pair device'));
    await tester.pumpAndSettle();

    // 40 x 4-byte emoji = 160 UTF-8 bytes; formatter must clamp cleanly to <= 128 bytes (32 emoji).
    await tester.enterText(find.byType(TextField), '🔒' * 40);
    await tester.tap(find.text('Create challenge'));
    await tester.pumpAndSettle();

    expect(api.lastCreatedName, isNotNull);
    expect(utf8.encode(api.lastCreatedName!).length, lessThanOrEqualTo(128));
    expect(api.lastCreatedName, '🔒' * 32);
  });
}
