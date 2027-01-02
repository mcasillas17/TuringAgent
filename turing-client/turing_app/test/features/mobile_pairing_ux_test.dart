import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/app.dart';
import 'package:turing_flutter_app/features/settings/device_pairing_sheet.dart';
import 'package:turing_flutter_app/features/settings/devices_section.dart';
import 'package:turing_flutter_app/features/settings/settings_screen.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/device.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/model_provider.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_deletion.dart';
import 'package:turing_flutter_app/models/session_page.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/auth_storage.dart';
import 'package:turing_flutter_app/networking/device_auth_controller.dart';
import 'package:turing_flutter_app/networking/ed25519.dart';
import 'package:turing_flutter_app/networking/event_source.dart';
import 'package:turing_flutter_app/networking/tls_config.dart';
import 'package:turing_flutter_app/ui/shell/responsive_shell.dart';

import '../support/no_automations_api.dart';
import '../support/no_external_agents_api.dart';
import '../support/no_integrations_api.dart';
import '../support/no_mcp_registry_api.dart';
import '../support/no_memory_api.dart';
import '../support/no_remote_egress_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_team_api.dart';
import '../support/no_telemetry_api.dart';

class _MobileSecureStorage
    implements
        ClientAuthStorage,
        ThemePreferenceStorage,
        TlsTrustStorage,
        PairedDeviceStorage {
  String? backendUrl;
  String? apiKey;
  String? modelProvider = localModelProvider;
  String? localEngineId;
  String? themeMode;
  TuringTlsConfig? tlsConfig;
  PairedDeviceIdentity? pairedDevice;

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
  Future<String?> readThemeMode() async => themeMode;

  @override
  Future<void> saveThemeMode(String mode) async {
    themeMode = mode;
  }

  @override
  Future<TuringTlsConfig?> readTlsConfig() async => tlsConfig;

  @override
  Future<void> saveTlsConfig(TuringTlsConfig? config) async {
    tlsConfig = config;
  }

  @override
  Future<PairedDeviceIdentity?> readPairedDevice() async => pairedDevice;

  @override
  Future<void> savePairedDevice(PairedDeviceIdentity identity) async {
    pairedDevice = PairedDeviceIdentity.tryParseJson(
      jsonEncode(identity.toJson()),
    );
  }

  @override
  Future<void> clearPairedDevice() async {
    pairedDevice = null;
  }
}

class _PairingTestApi extends TuringApi
    with
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoIntegrationsApi,
        NoMcpRegistryApi,
        NoMemoryApi,
        NoRemoteEgressApi,
        NoSessionLifecycleApi,
        NoSkillsApi,
        NoTeamApi,
        NoTelemetryApi {
  String? completedChallengeId;
  String? completedPairingCode;
  String? completedDisplayName;
  Uint8List? completedPublicKey;
  Uint8List? completedSignature;

  @override
  Future<DevicePairingChallenge> createPairingChallenge({
    String displayName = '',
    List<DeviceScope> scopes = DeviceScope.defaults,
    int ttlSeconds = 300,
  }) async {
    return DevicePairingChallenge(
      challengeId: 'dch_bundle_1',
      pairingCode: 'tpc_bundle_secret',
      challengeNonce: Uint8List.fromList(List.filled(32, 0x19)),
      displayName: displayName,
      scopes: scopes,
      expiresAt: DateTime.utc(2026, 12, 31, 15, 0),
    );
  }

  @override
  Future<List<PairedDevice>> listDevices({bool includeRevoked = true}) async =>
      const [];

  @override
  Future<PairedDeviceCredential> completePairing({
    required String challengeId,
    required String pairingCode,
    String displayName = '',
    required Uint8List publicKey,
    required Uint8List signature,
  }) async {
    completedChallengeId = challengeId;
    completedPairingCode = pairingCode;
    completedDisplayName = displayName;
    completedPublicKey = Uint8List.fromList(publicKey);
    completedSignature = Uint8List.fromList(signature);
    return PairedDeviceCredential(
      device: PairedDevice(
        deviceId: 'dev_mobile_01',
        displayName: displayName.isEmpty ? 'Phone' : displayName,
        publicKeyFingerprint: Ed25519.publicKeyFingerprintHex(publicKey),
        scopes: DeviceScope.defaults,
        status: DeviceStatus.active,
        createdAt: DateTime.utc(2026, 12, 31, 12, 0),
      ),
      accessToken: 'tdt_paired_mobile_token',
      tokenExpiresAt: DateTime.now().toUtc().add(const Duration(minutes: 15)),
      tokenId: 'tok_mobile_1',
    );
  }

  @override
  Future<SessionPage> listSessionPage({
    int limit = 50,
    String? cursor,
    SessionListFilter filter = SessionListFilter.active,
  }) async => const SessionPage(sessions: []);

  @override
  Future<Map<String, dynamic>> createSession({String? title}) async => {
    'sessionId': 'sess_1',
    'createdAt': '2026-12-31T12:00:00.000Z',
  };

  @override
  Future<Session> getSession({required String sessionId}) async => Session(
    sessionId: sessionId,
    title: 'Mobile chat',
    updatedAt: DateTime.utc(2026, 12, 31, 12, 0),
  );

  @override
  Future<List<Message>> listMessages({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async => const [];

  @override
  Future<List<SearchHit>> searchMessages({
    required String query,
    int limit = 50,
  }) async => const [];

  @override
  Future<TuringEventPage> listEvents({
    required String sessionId,
    int? after,
    int limit = 500,
  }) async => const TuringEventPage(events: [], latestSequence: 0);

  @override
  Future<Map<String, dynamic>> sendMessage({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    String? idempotencyKey,
  }) async => {'runId': 'run_1'};

  @override
  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  }) async => {'approvalId': approvalId, 'status': 'denied'};

  @override
  Future<List<ToolDescriptor>> listTools() async => const [];

  @override
  Future<List<Session>> listSessions({int limit = 50, String? after}) async =>
      const [];

  @override
  Future<SessionDeletionReceipt> deleteSession({
    required String sessionId,
  }) async => const SessionDeletionReceipt.completed();

  @override
  Future<List<AgentDescriptor>> listAgents() async => const [];
}

class _NoopEventSource implements TuringEventSource {
  @override
  Stream<TuringEvent> connect({required String sessionId, int? lastSequence}) =>
      const Stream<TuringEvent>.empty();

  @override
  void close() {}
}

void main() {
  for (final size in const [Size(360, 780), Size(390, 844), Size(740, 360)]) {
    testWidgets(
      'first-launch mobile pairing via pasted bundle transitions into shell cleanly at '
      '${size.width.toInt()}x${size.height.toInt()}',
      (tester) async {
        tester.view.physicalSize = size;
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);

        final storage = _MobileSecureStorage();
        final api = _PairingTestApi();
        final nonce = Uint8List.fromList(List.generate(32, (i) => i + 5));
        final pin = 'ab' * 32;
        final bundle = DevicePairingBundle(
          backendUrl: 'https://hub.example:3000',
          challengeId: 'dch_phone_42',
          pairingCode: 'tpc_one_time_42',
          challengeNonce: nonce,
          displayName: 'Pixel 9',
          tlsFingerprintSha256: pin,
        );

        await tester.pumpWidget(
          TuringApp(
            authStorage: storage,
            apiFactory: ({required baseUrl, required apiKey}) => api,
            eventSourceFactory: ({required baseUrl, required apiKey}) =>
                _NoopEventSource(),
          ),
        );
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);
        expect(find.byKey(const Key('settings-pair-this-device')), findsOneWidget);

        await tester.tap(find.byKey(const Key('settings-pair-this-device')));
        await tester.pumpAndSettle();
        expect(find.byType(DevicePairingDialog), findsOneWidget);
        expect(tester.takeException(), isNull);

        await tester.ensureVisible(find.byKey(const Key('pair-bundle-input')));
        await tester.enterText(
          find.byKey(const Key('pair-bundle-input')),
          bundle.toJsonString(),
        );
        await tester.ensureVisible(find.byKey(const Key('pair-apply-bundle')));
        await tester.tap(find.byKey(const Key('pair-apply-bundle')));
        await tester.pumpAndSettle();
        expect(find.textContaining('Pairing bundle loaded'), findsOneWidget);

        await tester.tap(find.byKey(const Key('pair-submit')));
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);

        // Verified Ed25519 signature over SEC-001 transcript was sent.
        expect(api.completedChallengeId, 'dch_phone_42');
        expect(api.completedPairingCode, 'tpc_one_time_42');
        expect(api.completedDisplayName, 'Pixel 9');
        expect(
          Ed25519.verify(
            publicKey: api.completedPublicKey!,
            message: Ed25519.devicePairingSignPayload(
              challengeId: 'dch_phone_42',
              nonce: nonce,
              publicKey: api.completedPublicKey!,
            ),
            signature: api.completedSignature!,
          ),
          isTrue,
        );

        // Credentials, TLS fingerprint pin, and Ed25519 identity persisted.
        expect(storage.backendUrl, 'https://hub.example:3000');
        expect(storage.apiKey, 'tdt_paired_mobile_token');
        expect(storage.tlsConfig?.certificateFingerprintSha256, pin);
        expect(storage.pairedDevice?.deviceId, 'dev_mobile_01');

        // App transitioned straight from onboarding to ResponsiveShell.
        expect(find.byType(ResponsiveShell), findsOneWidget);
      },
    );
  }

  testWidgets(
    'mobile pairing rejects cleartext http:// non-loopback hub URL before RPC',
    (tester) async {
      final storage = _MobileSecureStorage();
      final api = _PairingTestApi();
      final nonce = base64Url.encode(List.filled(32, 0x11)).replaceAll('=', '');

      await tester.pumpWidget(
        MaterialApp(
          home: SettingsScreen(
            authStorage: storage,
            pairingApiFactory: ({required baseUrl, tlsConfig}) => api,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('settings-pair-this-device')));
      await tester.pumpAndSettle();

      await tester.ensureVisible(
        find.byKey(const Key('pair-manual-expansion')),
      );
      await tester.tap(find.byKey(const Key('pair-manual-expansion')));
      await tester.pumpAndSettle();

      await tester.ensureVisible(find.byKey(const Key('pair-hub-url')));
      await tester.enterText(
        find.byKey(const Key('pair-hub-url')),
        'http://192.168.1.99:3000',
      );
      await tester.ensureVisible(find.byKey(const Key('pair-device-name')));
      await tester.enterText(
        find.byKey(const Key('pair-device-name')),
        'Phone',
      );
      await tester.ensureVisible(find.byKey(const Key('pair-challenge-id')));
      await tester.enterText(
        find.byKey(const Key('pair-challenge-id')),
        'dch_1',
      );
      await tester.ensureVisible(find.byKey(const Key('pair-pairing-code')));
      await tester.enterText(
        find.byKey(const Key('pair-pairing-code')),
        'tpc_1',
      );
      await tester.ensureVisible(find.byKey(const Key('pair-challenge-nonce')));
      await tester.enterText(
        find.byKey(const Key('pair-challenge-nonce')),
        nonce,
      );
      await tester.tap(find.byKey(const Key('pair-submit')));
      await tester.pumpAndSettle();

      expect(
        find.textContaining('Non-loopback hub URLs must use https://'),
        findsOneWidget,
      );
      expect(api.completedChallengeId, isNull);
    },
  );

  testWidgets(
    'SettingsScreen shows paired device revocation state and supports Unpair & TLS save',
    (tester) async {
      tester.view.physicalSize = const Size(390, 844);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);

      final kp = Ed25519.generateKeyPair();
      final storage = _MobileSecureStorage()
        ..backendUrl = 'https://hub.example:3000'
        ..apiKey = 'tdt_old'
        ..pairedDevice = PairedDeviceIdentity(
          deviceId: 'dev_revoked',
          displayName: 'iPhone 16',
          privateKeySeedBase64: base64Encode(kp.seed),
          publicKeyBase64: base64Encode(kp.publicKey),
          publicKeyFingerprint: kp.fingerprintHex,
          scopes: DeviceScope.defaults,
          tokenId: 'tok_old',
        );

      await tester.pumpWidget(
        MaterialApp(
          home: SettingsScreen(
            authStorage: storage,
            initialBackendUrl: 'https://hub.example:3000',
            initialApiKey: 'tdt_old',
            deviceAuthStatus: DeviceAuthStatus.revoked,
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);

      expect(find.text('This paired device'), findsOneWidget);
      expect(find.textContaining('This device was revoked'), findsOneWidget);
      expect(find.byKey(const Key('settings-pair-again')), findsOneWidget);

      // Expand TLS section, save a valid SHA-256 pin, verify persistence.
      await tester.ensureVisible(
        find.byKey(const Key('settings-tls-expansion')),
      );
      await tester.tap(find.byKey(const Key('settings-tls-expansion')));
      await tester.pumpAndSettle();
      final pin = 'cd' * 32;
      await tester.enterText(
        find.byKey(const Key('settings-tls-fingerprint')),
        'sha256:$pin',
      );
      await tester.ensureVisible(find.text('Save'));
      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();
      expect(storage.tlsConfig?.certificateFingerprintSha256, pin);

      // Unpair clears local key and token.
      await tester.ensureVisible(
        find.byKey(const Key('settings-unpair-device')),
      );
      await tester.tap(find.byKey(const Key('settings-unpair-device')));
      await tester.pumpAndSettle();
      expect(storage.pairedDevice, isNull);
      expect(storage.apiKey, isEmpty);
    },
  );

  testWidgets('DevicesSection copies a parseable JSON pairing bundle', (
    tester,
  ) async {
    String? copiedText;
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(SystemChannels.platform, (call) async {
          if (call.method == 'Clipboard.setData') {
            copiedText = (call.arguments as Map)['text'] as String?;
          }
          return null;
        });
    addTearDown(() {
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(SystemChannels.platform, null);
    });

    final api = _PairingTestApi();
    final pin = 'ef' * 32;

    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: SingleChildScrollView(
            child: DevicesSection(
              apiClient: api,
              backendUrl: 'https://hub.example:3000',
              tlsConfig: TuringTlsConfig(certificateFingerprintSha256: pin),
            ),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.text('Pair device'));
    await tester.pumpAndSettle();
    await tester.enterText(find.byType(TextField), 'iPhone');
    await tester.tap(find.text('Create challenge'));
    await tester.pumpAndSettle();

    await tester.ensureVisible(find.byKey(const Key('copy-pairing-bundle')));
    await tester.tap(find.byKey(const Key('copy-pairing-bundle')));
    await tester.pumpAndSettle();

    expect(copiedText, isNotNull);
    final parsed = DevicePairingBundle.parseJsonString(copiedText!);
    expect(parsed.backendUrl, 'https://hub.example:3000');
    expect(parsed.challengeId, 'dch_bundle_1');
    expect(parsed.pairingCode, 'tpc_bundle_secret');
    expect(parsed.tlsFingerprintSha256, pin);
    expect(parsed.displayName, 'iPhone');
  });

  testWidgets(
    'DevicesSection omits localhost URL from bundle and Apply bundle preserves typed remote URL',
    (tester) async {
      String? copiedText;
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(SystemChannels.platform, (call) async {
            if (call.method == 'Clipboard.setData') {
              copiedText = (call.arguments as Map)['text'] as String?;
            }
            return null;
          });
      addTearDown(() {
        TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
            .setMockMethodCallHandler(SystemChannels.platform, null);
      });

      final api = _PairingTestApi();
      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(
            body: SingleChildScrollView(
              child: DevicesSection(
                apiClient: api,
                backendUrl: 'http://localhost:3000',
              ),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.text('Pair device'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Create challenge'));
      await tester.pumpAndSettle();

      expect(
        find.textContaining('Loopback URL omitted from bundle'),
        findsOneWidget,
      );
      await tester.ensureVisible(find.byKey(const Key('copy-pairing-bundle')));
      await tester.tap(find.byKey(const Key('copy-pairing-bundle')));
      await tester.pumpAndSettle();

      final parsed = DevicePairingBundle.parseJsonString(copiedText!);
      expect(parsed.backendUrl, isNull);

      await tester.tap(find.text('Done'));
      await tester.pumpAndSettle();

      // Even if a bundle explicitly contains http://localhost:3000, Apply
      // bundle must never clobber an already-typed reachable remote URL.
      final storage = _MobileSecureStorage();
      await tester.pumpWidget(const SizedBox.shrink());
      await tester.pumpWidget(
        MaterialApp(
          home: SettingsScreen(
            authStorage: storage,
            pairingApiFactory: ({required baseUrl, tlsConfig}) => api,
          ),
        ),
      );
      await tester.pumpAndSettle();
      await tester.ensureVisible(
        find.byKey(const Key('settings-pair-this-device')),
      );
      await tester.tap(find.byKey(const Key('settings-pair-this-device')));
      await tester.pumpAndSettle();

      await tester.ensureVisible(
        find.byKey(const Key('pair-manual-expansion')),
      );
      await tester.tap(find.byKey(const Key('pair-manual-expansion')));
      await tester.pumpAndSettle();

      await tester.ensureVisible(find.byKey(const Key('pair-hub-url')));
      await tester.enterText(
        find.byKey(const Key('pair-hub-url')),
        'https://my-hub.tail.ts.net:3000',
      );
      final loopbackBundle = DevicePairingBundle(
        backendUrl: 'http://localhost:3000',
        challengeId: 'dch_lb',
        pairingCode: 'tpc_lb',
        challengeNonce: Uint8List.fromList(List.filled(32, 0x22)),
      );
      await tester.ensureVisible(find.byKey(const Key('pair-bundle-input')));
      await tester.enterText(
        find.byKey(const Key('pair-bundle-input')),
        loopbackBundle.toJsonString(),
      );
      await tester.ensureVisible(find.byKey(const Key('pair-apply-bundle')));
      await tester.tap(find.byKey(const Key('pair-apply-bundle')));
      await tester.pumpAndSettle();

      await tester.ensureVisible(find.byKey(const Key('pair-hub-url')));
      final urlField = tester.widget<TextField>(
        find.byKey(const Key('pair-hub-url')),
      );
      expect(urlField.controller?.text, 'https://my-hub.tail.ts.net:3000');
    },
  );

  testWidgets(
    'SettingsScreen rejects non-loopback http:// and clears paired identity on manual key edit',
    (tester) async {
      final kp = Ed25519.generateKeyPair();
      final storage = _MobileSecureStorage()
        ..backendUrl = 'https://hub.example:3000'
        ..apiKey = 'tdt_paired'
        ..pairedDevice = PairedDeviceIdentity(
          deviceId: 'dev_1',
          displayName: 'Phone',
          privateKeySeedBase64: base64Encode(kp.seed),
          publicKeyBase64: base64Encode(kp.publicKey),
          publicKeyFingerprint: kp.fingerprintHex,
          scopes: DeviceScope.defaults,
          tokenId: 'tok_1',
          backendUrl: 'https://hub.example:3000',
        );
      var probeCalled = false;

      await tester.pumpWidget(
        MaterialApp(
          home: SettingsScreen(
            authStorage: storage,
            initialBackendUrl: 'https://hub.example:3000',
            initialApiKey: 'tdt_paired',
            testConnection: ({required backendUrl, required apiKey}) async {
              probeCalled = true;
              return const BackendHealth(ok: true);
            },
          ),
        ),
      );
      await tester.pumpAndSettle();

      final urlFinder = find.ancestor(
        of: find.text('Backend URL'),
        matching: find.byType(TextField),
      );
      final keyFinder = find.ancestor(
        of: find.text('API key'),
        matching: find.byType(TextField),
      );

      // Non-loopback http:// is rejected on Test connection and Save.
      await tester.enterText(urlFinder, 'http://192.168.1.50:3000');
      await tester.tap(find.byKey(const Key('settings-test-connection')));
      await tester.pumpAndSettle();
      expect(probeCalled, isFalse);
      expect(
        find.textContaining('Non-loopback hub URLs must use https://'),
        findsOneWidget,
      );

      // Scheme-less URL is also rejected on Save.
      await tester.enterText(urlFinder, 'hub.example:3000');
      await tester.ensureVisible(find.text('Save'));
      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();
      expect(storage.backendUrl, 'https://hub.example:3000');

      // Saving a manual loopback desktop key clears the old paired identity.
      await tester.enterText(urlFinder, 'http://localhost:3000');
      await tester.enterText(keyFinder, 'manual_desktop_key');
      await tester.ensureVisible(find.text('Save'));
      await tester.tap(find.text('Save'));
      await tester.pumpAndSettle();
      expect(storage.backendUrl, 'http://localhost:3000');
      expect(storage.apiKey, 'manual_desktop_key');
      expect(storage.pairedDevice, isNull);
    },
  );
}
