import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:ui' show DisplayFeature, DisplayFeatureState, DisplayFeatureType;

import 'package:flutter/foundation.dart'
    show TargetPlatform, debugDefaultTargetPlatformOverride;
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/app.dart';
import 'package:turing_flutter_app/features/settings/device_pairing_sheet.dart';
import 'package:turing_flutter_app/features/settings/private_relay_section.dart';
import 'package:turing_flutter_app/features/setup/setup_connection_screen.dart';
import 'package:turing_flutter_app/features/setup/setup_flow_screen.dart';
import 'package:turing_flutter_app/features/setup/setup_foldable_posture.dart';
import 'package:turing_flutter_app/features/setup/setup_relay_screen.dart';
import 'package:turing_flutter_app/features/setup/setup_widgets.dart';
import 'package:turing_flutter_app/l10n/app_localizations_delegates.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/blind_relay.dart';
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
import 'package:turing_flutter_app/networking/blind_relay_client.dart';
import 'package:turing_flutter_app/networking/blind_relay_crypto.dart';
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

class _FullSetupStorage
    implements
        ClientAuthStorage,
        ThemePreferenceStorage,
        TlsTrustStorage,
        PairedDeviceStorage,
        BlindRelayStorage {
  String? backendUrl;
  String? apiKey;
  String? modelProvider = localModelProvider;
  String? localEngineId;
  String? themeMode;
  TuringTlsConfig? tlsConfig;
  PairedDeviceIdentity? pairedDevice;
  BlindRelayConfig? blindRelay;
  Duration relayReadDelay = Duration.zero;
  bool failRelayRead = false;
  Completer<void>? saveGate;
  bool failSave = false;

  @override
  Future<void> save({
    required String backendUrl,
    required String apiKey,
  }) async {
    if (saveGate != null) {
      await saveGate!.future;
    }
    if (failSave) {
      throw StateError('disk full');
    }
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
    pairedDevice = identity;
  }

  @override
  Future<void> clearPairedDevice() async {
    pairedDevice = null;
  }

  @override
  Future<BlindRelayConfig?> readBlindRelayConfig() async {
    if (relayReadDelay > Duration.zero) {
      await Future<void>.delayed(relayReadDelay);
    }
    if (failRelayRead) {
      throw StateError('secure storage locked');
    }
    return blindRelay;
  }

  @override
  Future<void> saveBlindRelayConfig(BlindRelayConfig? config) async {
    blindRelay = config;
  }
}

class _SetupFakeApi extends TuringApi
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
        NoTelemetryApi
    implements BackendHealthApi {
  String? pairedDisplayName;
  String? pairedChallengeId;
  Completer<void>? pairingGate;
  Object? pairingError;
  BackendHealth healthResponse = const BackendHealth(
    ok: true,
    version: '1.2.3',
    schemaVersion: '0067',
  );

  @override
  Future<BackendHealth> checkHealth() async => healthResponse;

  @override
  Future<PairedDeviceCredential> completePairing({
    required String challengeId,
    required String pairingCode,
    String displayName = '',
    required Uint8List publicKey,
    required Uint8List signature,
  }) async {
    if (pairingGate != null) {
      await pairingGate!.future;
    }
    if (pairingError != null) {
      throw pairingError!;
    }
    pairedChallengeId = challengeId;
    pairedDisplayName = displayName;
    return PairedDeviceCredential(
      device: PairedDevice(
        deviceId: 'dev_setup_1',
        displayName: displayName,
        publicKeyFingerprint: Ed25519.publicKeyFingerprintHex(publicKey),
        scopes: DeviceScope.defaults,
        status: DeviceStatus.active,
        createdAt: DateTime.utc(2027, 1, 1),
      ),
      accessToken: 'tdt_setup_token',
      tokenExpiresAt: DateTime.now().toUtc().add(const Duration(minutes: 15)),
      tokenId: 'tok_setup_1',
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
    'sessionId': 's1',
  };

  @override
  Future<Session> getSession({required String sessionId}) async => Session(
    sessionId: sessionId,
    title: 'Chat',
    updatedAt: DateTime.utc(2027, 1, 1),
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
  }) async => const {'runId': 'r1'};

  @override
  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  }) async => const {};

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
      const Stream.empty();

  @override
  void close() {}
}

void main() {
  testWidgets(
    'Android Pixel setup prioritizes Pair this device, omits localhost default, and meets 48dp targets at font_scale 1.3',
    (tester) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.android;
      tester.view.physicalSize = const Size(412, 915);
      tester.view.devicePixelRatio = 1;
      tester.platformDispatcher.textScaleFactorTestValue = 1.3;
      addTearDown(() {
        debugDefaultTargetPlatformOverride = null;
        tester.view.reset();
        tester.platformDispatcher.clearTextScaleFactorTestValue();
      });

      final storage = _FullSetupStorage();
      await tester.pumpWidget(
        TuringApp(
          authStorage: storage,
          apiFactory: ({required baseUrl, required apiKey}) => _SetupFakeApi(),
          eventSourceFactory: ({required baseUrl, required apiKey}) =>
              _NoopEventSource(),
        ),
      );
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);

      expect(find.byType(SetupFlowScreen), findsOneWidget);
      expect(find.text('Connect to your Turing hub'), findsOneWidget);
      // Desktop CLI instructions and model provider cards must not clutter
      // unconfigured mobile onboarding.
      expect(find.textContaining('./turing connect'), findsNothing);
      expect(find.text('Model providers'), findsNothing);

      final pairBtnRect = tester.getRect(
        find.byKey(const Key('settings-pair-this-device')),
      );
      expect(pairBtnRect.height, greaterThanOrEqualTo(48));

      // Open Direct connection: URL must start empty on Android (never localhost).
      await tester.tap(find.byKey(const Key('setup-open-direct')));
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      final urlField = tester.widget<TextField>(
        find.byKey(const Key('setup-direct-url')),
      );
      expect(urlField.controller?.text, isEmpty);
      expect(
        tester.getRect(find.byKey(const Key('setup-direct-connect'))).height,
        greaterThanOrEqualTo(48),
      );
    },
  );

  testWidgets(
    'Desktop wide setup opens two-column workbench defaulting to Direct connection with localhost',
    (tester) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.macOS;
      tester.view.physicalSize = const Size(1280, 840);
      tester.view.devicePixelRatio = 1;
      addTearDown(() {
        debugDefaultTargetPlatformOverride = null;
        tester.view.reset();
      });

      final storage = _FullSetupStorage();
      await tester.pumpWidget(
        TuringApp(
          authStorage: storage,
          apiFactory: ({required baseUrl, required apiKey}) => _SetupFakeApi(),
          eventSourceFactory: ({required baseUrl, required apiKey}) =>
              _NoopEventSource(),
        ),
      );
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);

      final urlField = tester.widget<TextField>(
        find.byKey(const Key('setup-direct-url')),
      );
      expect(urlField.controller?.text, 'http://localhost:3000');
      expect(find.textContaining('./turing connect'), findsOneWidget);
    },
  );

  testWidgets(
    'smart clipboard paste auto-fills pairing bundle, rejects loopback URL on Android, and hands off Private Relay bundles',
    (tester) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.android;
      tester.view.physicalSize = const Size(390, 844);
      tester.view.devicePixelRatio = 1;
      addTearDown(() {
        debugDefaultTargetPlatformOverride = null;
        tester.view.reset();
      });

      String? clipboardContent = '';
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(SystemChannels.platform, (call) async {
            if (call.method == 'Clipboard.getData') {
              return <String, dynamic>{'text': clipboardContent};
            }
            if (call.method == 'Clipboard.setData') {
              clipboardContent = (call.arguments as Map)['text'] as String?;
            }
            return null;
          });
      addTearDown(() {
        TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
            .setMockMethodCallHandler(SystemChannels.platform, null);
      });

      final storage = _FullSetupStorage();
      final api = _SetupFakeApi();

      await tester.pumpWidget(
        TuringApp(
          authStorage: storage,
          apiFactory: ({required baseUrl, required apiKey}) => api,
          eventSourceFactory: ({required baseUrl, required apiKey}) =>
              _NoopEventSource(),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('settings-pair-this-device')));
      await tester.pumpAndSettle();
      expect(find.byType(DevicePairingDialog), findsOneWidget);

      // 1. Empty clipboard shows clear inline guidance.
      await tester.tap(find.byKey(const Key('pair-paste-clipboard')));
      await tester.pumpAndSettle();
      expect(find.textContaining('Clipboard is empty'), findsOneWidget);

      // 2. Pasting a Private Relay hub bundle offers 1-tap handoff to Private Relay wizard.
      final hub = BlindRelayCrypto.generateIdentity('hub-home');
      clipboardContent = jsonEncode(
        hub.toIdentityFileJson(includePrivate: false),
      );
      await tester.tap(find.byKey(const Key('pair-paste-clipboard')));
      await tester.pumpAndSettle();
      expect(
        find.textContaining('Private Relay hub bundle'),
        findsOneWidget,
      );
      await tester.tap(find.byKey(const Key('pair-handoff-relay')));
      await tester.pumpAndSettle();
      expect(find.byType(SetupRelayScreen), findsOneWidget);
      expect(find.text('Hub ready · hub-home'), findsOneWidget);

      // Navigate back to Welcome and reopen Pair this device.
      await tester.tap(find.byTooltip('Back'));
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('settings-pair-this-device')));
      await tester.pumpAndSettle();

      // 3. Bundle carrying http://localhost:3000 on Android must NEVER populate
      // Hub URL even when empty; user gets prompted inline for HTTPS URL, and
      // empty display name falls back to platform default ("Android device").
      final nonce = Uint8List.fromList(List.filled(32, 0x33));
      final loopbackBundle = DevicePairingBundle(
        backendUrl: 'http://localhost:3000',
        challengeId: 'dch_smart_1',
        pairingCode: 'tpc_smart_1',
        challengeNonce: nonce,
      );
      clipboardContent = loopbackBundle.toJsonString();
      await tester.tap(find.byKey(const Key('pair-paste-clipboard')));
      await tester.pumpAndSettle();

      final dedicatedUrlField = tester.widget<TextField>(
        find.byKey(const Key('pair-hub-url')),
      );
      expect(dedicatedUrlField.controller?.text, isEmpty);

      await tester.enterText(
        find.byKey(const Key('pair-hub-url')),
        'https://my-hub.ts.net:3000',
      );
      await tester.tap(find.byKey(const Key('pair-submit')));
      await tester.pumpAndSettle();

      expect(api.pairedChallengeId, 'dch_smart_1');
      expect(api.pairedDisplayName, 'Android device');
      expect(storage.backendUrl, 'https://my-hub.ts.net:3000');
      expect(find.byType(ResponsiveShell), findsOneWidget);
    },
  );

  testWidgets(
    '3-step Private Relay wizard saves config and immediately routes pairing over relay without stale cache race',
    (tester) async {
      final prevOverrides = HttpOverrides.current;
      HttpOverrides.global = null;
      addTearDown(() => HttpOverrides.global = prevOverrides);

      debugDefaultTargetPlatformOverride = TargetPlatform.android;
      tester.view.physicalSize = const Size(390, 844);
      tester.view.devicePixelRatio = 1;
      addTearDown(() {
        debugDefaultTargetPlatformOverride = null;
        tester.view.reset();
      });

      var relayRequestCount = 0;
      String? seenAuthorizationHeader;
      final relayServer = await HttpServer.bind(
        InternetAddress.loopbackIPv4,
        0,
      );
      addTearDown(() => relayServer.close(force: true));
      relayServer.listen((req) async {
        relayRequestCount++;
        seenAuthorizationHeader = req.headers.value('authorization');
        await req.drain<void>();
        req.response.statusCode = HttpStatus.serviceUnavailable;
        req.response.headers.contentType = ContentType.json;
        req.response.write(jsonEncode({'error': 'relay_test_intercepted'}));
        await req.response.close();
      });

      final hub = BlindRelayCrypto.generateIdentity('hub-home');
      final storage = _FullSetupStorage()
        ..relayReadDelay = const Duration(milliseconds: 25);

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: SetupRelayScreen(
            storage: storage,
            authStorage: storage,
            allowInsecureLoopback: true,
            pairingApiFactory: ({required baseUrl, tlsConfig}) async {
              final relay = await storage.readBlindRelayConfig();
              expect(relay, isNotNull);
              expect(relay!.enabled, isTrue);
              final client = BlindRelayClient.fromConfig(
                relay,
                allowInsecureLoopback: true,
                pollInterval: const Duration(milliseconds: 20),
                httpTimeout: const Duration(seconds: 2),
              );
              try {
                await client.probeRelay();
              } finally {
                await client.close();
              }
              return _SetupFakeApi();
            },
          ),
        ),
      );
      await tester.pump(const Duration(milliseconds: 50));
      await tester.pumpAndSettle();

      // Step 1: Enter relay URL + import public hub bundle (refuse private).
      await tester.enterText(
        find.byKey(const Key('relay-url-field')),
        'http://127.0.0.1:${relayServer.port}',
      );
      await tester.enterText(
        find.byKey(const Key('relay-hub-bundle-field')),
        jsonEncode(hub.toIdentityFileJson(includePrivate: true)),
      );
      await tester.ensureVisible(
        find.byKey(const Key('relay-import-hub-bundle')),
      );
      await tester.tap(find.byKey(const Key('relay-import-hub-bundle')));
      await tester.pumpAndSettle();
      expect(
        find.textContaining('must not contain private keys'),
        findsOneWidget,
      );

      await tester.enterText(
        find.byKey(const Key('relay-hub-bundle-field')),
        jsonEncode(hub.toIdentityFileJson(includePrivate: false)),
      );
      await tester.tap(find.byKey(const Key('relay-import-hub-bundle')));
      await tester.pumpAndSettle();
      expect(find.text('Hub ready · hub-home'), findsOneWidget);

      await tester.tap(find.byKey(const Key('relay-step1-continue')));
      await tester.pumpAndSettle();

      // Step 2: Keys auto-generated on entry; save & advance to Step 3.
      expect(find.text('Step 2 of 3'), findsOneWidget);
      expect(find.byKey(const Key('relay-peer-fingerprint')), findsOneWidget);
      await tester.tap(find.byKey(const Key('relay-save-continue')));
      await tester.pumpAndSettle();

      // Step 3: Pair immediately over the freshly saved relay.
      expect(find.text('Step 3 of 3'), findsOneWidget);
      expect(
        find.textContaining('Pairing over Private Relay · hub-home'),
        findsOneWidget,
      );
      final bundle = DevicePairingBundle(
        backendUrl: 'https://hub.private.example',
        challengeId: 'dch_relay_1',
        pairingCode: 'tpc_relay_1',
        challengeNonce: Uint8List.fromList(List.filled(32, 0x44)),
        displayName: 'Pixel 9',
      );
      await tester.enterText(
        find.byKey(const Key('pair-bundle-input')),
        bundle.toJsonString(),
      );
      await tester.ensureVisible(find.byKey(const Key('pair-apply-bundle')));
      await tester.tap(find.byKey(const Key('pair-apply-bundle')));
      await tester.pumpAndSettle();

      // Clear fake-async delay for the real-async HTTP probe leg so
      // `tester.runAsync` exercises live BlindRelayClient HTTP transport.
      storage.relayReadDelay = Duration.zero;
      await tester.runAsync(() async {
        await tester.tap(find.byKey(const Key('pair-submit')));
        for (var i = 0; i < 60; i++) {
          await Future<void>.delayed(const Duration(milliseconds: 30));
          await tester.pump();
          if (storage.apiKey != null) break;
        }
      });

      expect(storage.blindRelay?.enabled, isTrue);
      expect(storage.apiKey, 'tdt_setup_token');
      expect(seenAuthorizationHeader, isNull);
      expect(relayRequestCount, greaterThan(0));
    },
  );

  testWidgets(
    'pairing fails closed if BlindRelayStorage read fails instead of silently using direct transport',
    (tester) async {
      final storage = _FullSetupStorage()..failRelayRead = true;
      await tester.pumpWidget(TuringApp(authStorage: storage));
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('settings-pair-this-device')));
      await tester.pumpAndSettle();

      final bundle = DevicePairingBundle(
        backendUrl: 'https://hub.example:3000',
        challengeId: 'dch_failclosed',
        pairingCode: 'tpc_failclosed',
        challengeNonce: Uint8List.fromList(List.filled(32, 0x77)),
      );
      await tester.enterText(
        find.byKey(const Key('pair-bundle-input')),
        bundle.toJsonString(),
      );
      await tester.tap(find.byKey(const Key('pair-apply-bundle')));
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('pair-submit')));
      await tester.pumpAndSettle();

      expect(
        find.textContaining('Could not read saved Private Relay configuration'),
        findsOneWidget,
      );
      expect(storage.apiKey, isNull);
    },
  );

  testWidgets(
    'direct connection honors disableAnimations and compact PrivateRelaySection opens guided wizard',
    (tester) async {
      tester.view.physicalSize = const Size(390, 844);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);

      final storage = _FullSetupStorage();
      await tester.pumpWidget(
        MediaQuery(
          data: const MediaQueryData(
            size: Size(390, 844),
            disableAnimations: true,
          ),
          child: TuringApp(
            authStorage: storage,
            apiFactory: ({required baseUrl, required apiKey}) =>
                _SetupFakeApi(),
            eventSourceFactory: ({required baseUrl, required apiKey}) =>
                _NoopEventSource(),
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('setup-open-direct')));
      await tester.pumpAndSettle();
      await tester.enterText(
        find.byKey(const Key('setup-direct-url')),
        'https://hub.example:3000',
      );
      await tester.enterText(
        find.byKey(const Key('setup-direct-api-key')),
        'direct-secret',
      );
      await tester.tap(find.byKey(const Key('setup-direct-connect')));
      await tester.pumpAndSettle();
      expect(storage.backendUrl, 'https://hub.example:3000');
      expect(storage.apiKey, 'direct-secret');
      expect(find.byType(ResponsiveShell), findsOneWidget);

      // Verify compact PrivateRelaySection shows summary card + wizard button.
      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: Scaffold(
            body: SingleChildScrollView(
              child: PrivateRelaySection(storage: storage),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('relay-open-wizard')), findsOneWidget);
      await tester.tap(find.byKey(const Key('relay-open-wizard')));
      await tester.pumpAndSettle();
      expect(find.byType(SetupRelayScreen), findsOneWidget);
      // Verify step progress bar anchors at the left edge rather than centering.
      final progressFill = tester.getRect(
        find.byKey(const Key('setup-step-progress-fill')),
      );
      expect(progressFill.left, lessThanOrEqualTo(1.0));
    },
  );

  testWidgets(
    'TuringApp._buildPairingApi reads post-launch BlindRelayStorage fresh without stale cache race',
    (tester) async {
      final prevOverrides = HttpOverrides.current;
      HttpOverrides.global = null;
      addTearDown(() => HttpOverrides.global = prevOverrides);

      debugDefaultTargetPlatformOverride = TargetPlatform.android;
      tester.view.physicalSize = const Size(390, 844);
      tester.view.devicePixelRatio = 1;
      addTearDown(() {
        debugDefaultTargetPlatformOverride = null;
        tester.view.reset();
      });

      var relayHitCount = 0;
      String? seenAuthHeader;
      final relayServer = await HttpServer.bind(
        InternetAddress.loopbackIPv4,
        0,
      );
      addTearDown(() => relayServer.close(force: true));
      relayServer.listen((req) async {
        relayHitCount++;
        seenAuthHeader = req.headers.value('authorization');
        await req.drain<void>();
        req.response.statusCode = HttpStatus.serviceUnavailable;
        req.response.headers.contentType = ContentType.json;
        req.response.write(jsonEncode({'error': 'relay_reached'}));
        await req.response.close();
      });

      // Boot TuringApp with NO apiFactory override and NO initial relay config.
      final storage = _FullSetupStorage();
      await tester.pumpWidget(
        TuringApp(
          authStorage: storage,
          blindRelayClientFactory: (cfg) => BlindRelayClient.fromConfig(
            cfg,
            allowInsecureLoopback: true,
            pollInterval: const Duration(milliseconds: 20),
            httpTimeout: const Duration(seconds: 2),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.byType(SetupFlowScreen), findsOneWidget);

      // Save an enabled relay config AFTER TuringApp booted (no reload!).
      final hub = BlindRelayCrypto.generateIdentity('hub-home');
      final peer = BlindRelayCrypto.generateIdentity('phone-race');
      await storage.saveBlindRelayConfig(
        BlindRelayConfig.parseAndValidate(
          enabled: true,
          relayUrl: 'http://127.0.0.1:${relayServer.port}',
          hubId: hub.id,
          hubEd25519PublicBase64: base64Encode(hub.signPub),
          hubX25519PublicBase64: base64Encode(hub.boxPub),
          peerId: peer.id,
          peerEd25519SeedBase64: base64Encode(peer.signSeed),
          peerEd25519PublicBase64: base64Encode(peer.signPub),
          peerX25519PrivateBase64: base64Encode(peer.boxPriv),
          peerX25519PublicBase64: base64Encode(peer.boxPub),
          allowInsecureLoopback: true,
        ),
      );

      // Immediately open Pair this device and submit -> production
      // TuringApp._buildPairingApi MUST read committed storage and hit relay.
      await tester.tap(find.byKey(const Key('settings-pair-this-device')));
      await tester.pumpAndSettle();
      final bundle = DevicePairingBundle(
        backendUrl: 'https://hub.private.example',
        challengeId: 'dch_live_relay',
        pairingCode: 'tpc_live_relay',
        challengeNonce: Uint8List.fromList(List.filled(32, 0x66)),
        displayName: 'Pixel 7',
      );
      await tester.enterText(
        find.byKey(const Key('pair-bundle-input')),
        bundle.toJsonString(),
      );
      await tester.ensureVisible(find.byKey(const Key('pair-apply-bundle')));
      await tester.tap(find.byKey(const Key('pair-apply-bundle')));
      await tester.pumpAndSettle();

      await tester.runAsync(() async {
        await tester.tap(find.byKey(const Key('pair-submit')));
        for (var i = 0; i < 60; i++) {
          await Future<void>.delayed(const Duration(milliseconds: 30));
          await tester.pump();
          if (relayHitCount > 0) break;
        }
      });

      expect(relayHitCount, greaterThan(0));
      expect(seenAuthHeader, isNull);
      await tester.pumpWidget(const SizedBox.shrink());
    },
  );

  testWidgets(
    'wide setup hydrates saved URL & TLS pin without erasing pin, and direct connect disables abandoned relay',
    (tester) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.macOS;
      tester.view.physicalSize = const Size(1280, 840);
      tester.view.devicePixelRatio = 1;
      addTearDown(() {
        debugDefaultTargetPlatformOverride = null;
        tester.view.reset();
      });

      final pin = 'ab' * 32;
      final hub = BlindRelayCrypto.generateIdentity('hub-abandoned');
      final peer = BlindRelayCrypto.generateIdentity('peer-abandoned');
      final storage = _FullSetupStorage()
        ..backendUrl = 'https://saved-hub.example:3000'
        ..tlsConfig = TuringTlsConfig(certificateFingerprintSha256: pin)
        ..blindRelay = BlindRelayConfig.parseAndValidate(
          enabled: true,
          relayUrl: 'https://relay.abandoned.example',
          hubId: hub.id,
          hubEd25519PublicBase64: base64Encode(hub.signPub),
          hubX25519PublicBase64: base64Encode(hub.boxPub),
          peerId: peer.id,
          peerEd25519SeedBase64: base64Encode(peer.signSeed),
          peerEd25519PublicBase64: base64Encode(peer.signPub),
          peerX25519PrivateBase64: base64Encode(peer.boxPriv),
          peerX25519PublicBase64: base64Encode(peer.boxPub),
        );

      await tester.pumpWidget(
        TuringApp(
          authStorage: storage,
          apiFactory: ({required baseUrl, required apiKey}) => _SetupFakeApi(),
          eventSourceFactory: ({required baseUrl, required apiKey}) =>
              _NoopEventSource(),
        ),
      );
      await tester.pumpAndSettle();

      // Hydrated URL and TLS pin are preserved.
      final urlField = tester.widget<TextField>(
        find.byKey(const Key('setup-direct-url')),
      );
      expect(urlField.controller?.text, 'https://saved-hub.example:3000');

      await tester.enterText(
        find.byKey(const Key('setup-direct-api-key')),
        'direct-key-1',
      );
      await tester.tap(find.byKey(const Key('setup-direct-connect')));
      await tester.pumpAndSettle();

      // Saved TLS pin was NOT erased, and abandoned enabled relay was disabled
      // (while preserving its keys/URL) so direct auth is not hijacked.
      expect(storage.tlsConfig?.certificateFingerprintSha256, pin);
      expect(storage.blindRelay, isNotNull);
      expect(storage.blindRelay!.enabled, isFalse);
      expect(storage.blindRelay!.hubId, 'hub-abandoned');
      expect(find.byType(ResponsiveShell), findsOneWidget);
    },
  );

  testWidgets(
    'dedicated Hub URL field stays visible after typing and failed unavailable submit',
    (tester) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.android;
      tester.view.physicalSize = const Size(390, 844);
      tester.view.devicePixelRatio = 1;
      addTearDown(() {
        debugDefaultTargetPlatformOverride = null;
        tester.view.reset();
      });

      final storage = _FullSetupStorage();
      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: DevicePairingDialog(
            authStorage: storage,
            presentation: DevicePairingPresentation.fullScreen,
            apiFactory: ({required baseUrl, tlsConfig}) =>
                _UnavailablePairingApi(),
          ),
        ),
      );
      await tester.pumpAndSettle();

      final bundle = DevicePairingBundle(
        backendUrl: 'http://localhost:3000',
        challengeId: 'dch_keep_url',
        pairingCode: 'tpc_keep_url',
        challengeNonce: Uint8List.fromList(List.filled(32, 0x55)),
      );
      await tester.enterText(
        find.byKey(const Key('pair-bundle-input')),
        bundle.toJsonString(),
      );
      await tester.tap(find.byKey(const Key('pair-apply-bundle')));
      await tester.pumpAndSettle();

      expect(find.byKey(const Key('pair-hub-url')), findsOneWidget);
      await tester.enterText(
        find.byKey(const Key('pair-hub-url')),
        'https://typo-hub.example:3000',
      );
      await tester.pump();
      // Summary updates live and Hub URL field does NOT disappear.
      expect(find.text('typo-hub.example:3000'), findsOneWidget);
      expect(find.byKey(const Key('pair-hub-url')), findsOneWidget);

      await tester.tap(find.byKey(const Key('pair-submit')));
      await tester.pumpAndSettle();
      expect(find.textContaining('Could not reach the hub'), findsOneWidget);
      expect(find.byKey(const Key('pair-hub-url')), findsOneWidget);
    },
  );

  group('SetupFoldablePosture', () {
    test(
      'distinguishes separating hinge/fold postures, ignores cutouts, and falls back when a pane is too small',
      () {
        // Physical vertical hinge is separating even when flat.
        final flatHinge = SetupFoldablePosture.resolve(
          displayFeatures: const [
            DisplayFeature(
              bounds: Rect.fromLTWH(340, 0, 20, 840),
              type: DisplayFeatureType.hinge,
              state: DisplayFeatureState.postureFlat,
            ),
          ],
          viewportSize: const Size(900, 840),
        );
        expect(flatHinge.kind, SetupPostureKind.book);
        expect(flatHinge.firstPaneExtent, 340);
        expect(flatHinge.seamExtent, 20);
        expect(flatHinge.secondPaneExtent, 540);

        // Zero-width vertical fold separates in half-opened book posture only.
        final halfOpenFold = SetupFoldablePosture.resolve(
          displayFeatures: const [
            DisplayFeature(
              bounds: Rect.fromLTWH(420, 0, 0, 900),
              type: DisplayFeatureType.fold,
              state: DisplayFeatureState.postureHalfOpened,
            ),
          ],
          viewportSize: const Size(840, 900),
        );
        expect(halfOpenFold.kind, SetupPostureKind.book);
        expect(halfOpenFold.firstPaneExtent, 420);
        expect(halfOpenFold.seamExtent, 0);
        expect(halfOpenFold.secondPaneExtent, 420);

        final flatFold = SetupFoldablePosture.resolve(
          displayFeatures: const [
            DisplayFeature(
              bounds: Rect.fromLTWH(420, 0, 0, 900),
              type: DisplayFeatureType.fold,
              state: DisplayFeatureState.postureFlat,
            ),
          ],
          viewportSize: const Size(840, 900),
        );
        expect(flatFold.kind, SetupPostureKind.continuous);

        // Horizontal half-opened fold resolves to tabletop; a physically short
        // bottom pane (< 200dp) falls back to continuous.
        final tabletop = SetupFoldablePosture.resolve(
          displayFeatures: const [
            DisplayFeature(
              bounds: Rect.fromLTWH(0, 380, 840, 0),
              type: DisplayFeatureType.fold,
              state: DisplayFeatureState.postureHalfOpened,
            ),
          ],
          viewportSize: const Size(840, 800),
        );
        expect(tabletop.kind, SetupPostureKind.tabletop);
        expect(tabletop.firstPaneExtent, 380);
        expect(tabletop.seamExtent, 0);
        expect(tabletop.secondPaneExtent, 420);

        final tooShortBottomPane = SetupFoldablePosture.resolve(
          displayFeatures: const [
            DisplayFeature(
              bounds: Rect.fromLTWH(0, 380, 840, 0),
              type: DisplayFeatureType.fold,
              state: DisplayFeatureState.postureHalfOpened,
            ),
          ],
          viewportSize: const Size(840, 520),
        );
        expect(tooShortBottomPane.kind, SetupPostureKind.continuous);

        // Camera cutouts never trigger split postures.
        final cutoutOnly = SetupFoldablePosture.resolve(
          displayFeatures: const [
            DisplayFeature(
              bounds: Rect.fromLTWH(410, 0, 20, 840),
              type: DisplayFeatureType.cutout,
              state: DisplayFeatureState.unknown,
            ),
          ],
          viewportSize: const Size(840, 840),
        );
        expect(cutoutOnly.kind, SetupPostureKind.continuous);
      },
    );
  });

  testWidgets(
    'vertical foldable hinge and half-opened fold separate setup panes strictly without straddling the seam',
    (tester) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.android;
      // Pixel Fold-style dual-pane at 2x DPR (logical 864x900) with 24dp hinge
      // at logical x = [420, 444] (FlutterView.displayFeatures bounds are in
      // logical pixels), plus font_scale 1.3.
      tester.view.devicePixelRatio = 2.0;
      tester.view.physicalSize = const Size(1728, 1800);
      tester.view.displayFeatures = const [
        DisplayFeature(
          bounds: Rect.fromLTWH(420, 0, 24, 900),
          type: DisplayFeatureType.hinge,
          state: DisplayFeatureState.postureHalfOpened,
        ),
      ];
      tester.platformDispatcher.textScaleFactorTestValue = 1.3;
      addTearDown(() {
        debugDefaultTargetPlatformOverride = null;
        tester.view.reset();
        tester.platformDispatcher.clearTextScaleFactorTestValue();
      });

      final storage = _FullSetupStorage();
      await tester.pumpWidget(
        TuringApp(
          authStorage: storage,
          apiFactory: ({required baseUrl, required apiKey}) => _SetupFakeApi(),
          eventSourceFactory: ({required baseUrl, required apiKey}) =>
              _NoopEventSource(),
        ),
      );
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);

      final primaryRect = tester.getRect(
        find.byKey(const Key('setup-posture-primary-pane')),
      );
      final gapRect = tester.getRect(
        find.byKey(const Key('setup-posture-hinge-gap')),
      );
      final secondaryRect = tester.getRect(
        find.byKey(const Key('setup-posture-secondary-pane')),
      );
      expect(primaryRect.right, lessThanOrEqualTo(420.0));
      expect(gapRect.left, 420.0);
      expect(gapRect.right, 444.0);
      expect(secondaryRect.left, greaterThanOrEqualTo(444.0));

      // Verify controls inside each pane respect the hinge and 48dp minimum.
      final railDirect = tester.getRect(
        find.byKey(const Key('setup-rail-direct')),
      );
      final railPair = tester.getRect(
        find.byKey(const Key('settings-pair-this-device')),
      );
      final themeBtn = tester.getRect(
        find.byKey(const Key('setup-theme-toggle')),
      );
      final pasteBtn = tester.getRect(
        find.byKey(const Key('pair-paste-clipboard')),
      );
      final pairSubmit = tester.getRect(find.byKey(const Key('pair-submit')));

      expect(railDirect.right, lessThanOrEqualTo(420.0));
      expect(railPair.right, lessThanOrEqualTo(420.0));
      expect(themeBtn.right, lessThanOrEqualTo(420.0));
      expect(railDirect.height, greaterThanOrEqualTo(48.0));
      expect(railPair.height, greaterThanOrEqualTo(48.0));
      expect(themeBtn.height, greaterThanOrEqualTo(48.0));

      expect(pasteBtn.left, greaterThanOrEqualTo(444.0));
      expect(pairSubmit.left, greaterThanOrEqualTo(444.0));
      expect(pasteBtn.height, greaterThanOrEqualTo(48.0));
      expect(pairSubmit.height, greaterThanOrEqualTo(48.0));

      // Also verify a sub-840dp dual-screen width (logical 768x900) with a
      // zero-width half-opened vertical fold still separates around x = 384,
      // while flipping that fold to flat returns to continuous layout.
      tester.view.devicePixelRatio = 1.0;
      tester.view.physicalSize = const Size(768, 900);
      tester.view.displayFeatures = const [
        DisplayFeature(
          bounds: Rect.fromLTWH(384, 0, 0, 900),
          type: DisplayFeatureType.fold,
          state: DisplayFeatureState.postureHalfOpened,
        ),
      ];
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(
        tester
            .getRect(find.byKey(const Key('setup-posture-primary-pane')))
            .right,
        lessThanOrEqualTo(384.0),
      );
      expect(
        tester
            .getRect(find.byKey(const Key('setup-posture-secondary-pane')))
            .left,
        greaterThanOrEqualTo(384.0),
      );

      // Unfolded flat on a wide flexible screen returns to continuous wide
      // workbench (no artificial hinge-gap split).
      tester.view.physicalSize = const Size(920, 840);
      tester.view.displayFeatures = const [
        DisplayFeature(
          bounds: Rect.fromLTWH(460, 0, 0, 840),
          type: DisplayFeatureType.fold,
          state: DisplayFeatureState.postureFlat,
        ),
      ];
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(find.byKey(const Key('setup-posture-hinge-gap')), findsNothing);
      expect(find.byKey(const Key('setup-rail-direct')), findsOneWidget);
    },
  );

  testWidgets(
    'horizontal tabletop fold places brand/selector above the fold and active form below without straddling',
    (tester) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.android;
      tester.view.devicePixelRatio = 1.0;
      tester.view.physicalSize = const Size(840, 820);
      tester.view.displayFeatures = const [
        DisplayFeature(
          bounds: Rect.fromLTWH(0, 390, 840, 16),
          type: DisplayFeatureType.hinge,
          state: DisplayFeatureState.postureHalfOpened,
        ),
      ];
      addTearDown(() {
        debugDefaultTargetPlatformOverride = null;
        tester.view.reset();
      });

      final storage = _FullSetupStorage();
      await tester.pumpWidget(
        TuringApp(
          authStorage: storage,
          apiFactory: ({required baseUrl, required apiKey}) => _SetupFakeApi(),
          eventSourceFactory: ({required baseUrl, required apiKey}) =>
              _NoopEventSource(),
        ),
      );
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);

      final topRect = tester.getRect(
        find.byKey(const Key('setup-posture-primary-pane')),
      );
      final gapRect = tester.getRect(
        find.byKey(const Key('setup-posture-hinge-gap')),
      );
      final bottomRect = tester.getRect(
        find.byKey(const Key('setup-posture-secondary-pane')),
      );
      expect(topRect.bottom, lessThanOrEqualTo(390.0));
      expect(gapRect.top, 390.0);
      expect(gapRect.bottom, 406.0);
      expect(bottomRect.top, greaterThanOrEqualTo(406.0));

      final directOption = tester.getRect(
        find.byKey(const Key('setup-rail-direct')),
      );
      expect(directOption.bottom, lessThanOrEqualTo(390.0));
      expect(directOption.height, greaterThanOrEqualTo(48.0));

      // Switch to Direct path in top pane; form renders cleanly in bottom pane.
      await tester.tap(find.byKey(const Key('setup-rail-direct')));
      await tester.pumpAndSettle();
      final urlRect = tester.getRect(find.byKey(const Key('setup-direct-url')));
      expect(urlRect.top, greaterThanOrEqualTo(406.0));

      await tester.enterText(
        find.byKey(const Key('setup-direct-url')),
        'https://tabletop-hub.ts.net:3000',
      );
      await tester.enterText(
        find.byKey(const Key('setup-direct-api-key')),
        'tabletop-key',
      );
      await tester.ensureVisible(find.byKey(const Key('setup-direct-connect')));
      await tester.tap(find.byKey(const Key('setup-direct-connect')));
      await tester.pumpAndSettle();

      expect(storage.backendUrl, 'https://tabletop-hub.ts.net:3000');
      expect(storage.apiKey, 'tabletop-key');
      expect(find.byType(ResponsiveShell), findsOneWidget);
    },
  );

  testWidgets(
    'SetupConfirmationView avoids straddling a vertical physical hinge',
    (tester) async {
      tester.view.devicePixelRatio = 1.0;
      tester.view.physicalSize = const Size(864, 900);
      tester.view.displayFeatures = const [
        DisplayFeature(
          bounds: Rect.fromLTWH(420, 0, 24, 900),
          type: DisplayFeatureType.hinge,
          state: DisplayFeatureState.postureHalfOpened,
        ),
      ];
      addTearDown(tester.view.reset);

      var finished = false;
      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: SetupConfirmationView(
            title: 'Connected to Turing',
            subtitle: 'hub.ts.net:3000',
            onFinished: () => finished = true,
          ),
        ),
      );
      await tester.pump(const Duration(milliseconds: 100));

      final contentRect = tester.getRect(
        find.byKey(const Key('setup-confirmation-content')),
      );
      const hingeRect = Rect.fromLTWH(420, 0, 24, 900);
      expect(contentRect.overlaps(hingeRect), isFalse);
      expect(contentRect.left, greaterThanOrEqualTo(444.0));

      await tester.pumpAndSettle();
      expect(finished, isTrue);
    },
  );

  testWidgets(
    'Direct setup draft (URL, API key, TLS fields, active path) survives compact <-> wide & book transitions',
    (tester) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.android;
      tester.view.devicePixelRatio = 1.0;
      tester.view.physicalSize = const Size(412, 915);
      addTearDown(() {
        debugDefaultTargetPlatformOverride = null;
        tester.view.reset();
      });

      final pin = 'ab' * 32;
      final storage = _FullSetupStorage();
      await tester.pumpWidget(
        TuringApp(
          authStorage: storage,
          apiFactory: ({required baseUrl, required apiKey}) => _SetupFakeApi(),
          eventSourceFactory: ({required baseUrl, required apiKey}) =>
              _NoopEventSource(),
        ),
      );
      await tester.pumpAndSettle();

      // Open compact Direct connection route and fill all fields including TLS.
      await tester.tap(find.byKey(const Key('setup-open-direct')));
      await tester.pumpAndSettle();
      expect(find.byType(SetupConnectionScreen), findsOneWidget);

      await tester.enterText(
        find.byKey(const Key('setup-direct-url')),
        'https://fold-direct.ts.net:3000',
      );
      await tester.enterText(
        find.byKey(const Key('setup-direct-api-key')),
        'fold-secret-1',
      );
      await tester.ensureVisible(
        find.byKey(const Key('settings-tls-expansion')),
      );
      await tester.tap(find.byKey(const Key('settings-tls-expansion')));
      await tester.pumpAndSettle();
      await tester.enterText(
        find.byKey(const Key('settings-tls-fingerprint')),
        'sha256:$pin',
      );
      await tester.enterText(
        find.byKey(const Key('settings-tls-ca-pem')),
        '-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----',
      );
      await tester.pump();

      // Unfold directly into book posture while the compact route is open:
      // compact modal hands off cleanly to inline book workbench on Direct path.
      tester.view.physicalSize = const Size(864, 900);
      tester.view.displayFeatures = const [
        DisplayFeature(
          bounds: Rect.fromLTWH(420, 0, 24, 900),
          type: DisplayFeatureType.hinge,
          state: DisplayFeatureState.postureHalfOpened,
        ),
      ];
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);

      expect(find.byType(SetupConnectionScreen), findsNothing);
      expect(find.byKey(const Key('setup-posture-hinge-gap')), findsOneWidget);
      expect(
        tester
            .widget<TextField>(find.byKey(const Key('setup-direct-url')))
            .controller
            ?.text,
        'https://fold-direct.ts.net:3000',
      );
      expect(
        tester
            .widget<TextField>(find.byKey(const Key('setup-direct-api-key')))
            .controller
            ?.text,
        'fold-secret-1',
      );
      expect(
        tester
            .widget<TextField>(
              find.byKey(const Key('settings-tls-fingerprint')),
            )
            .controller
            ?.text,
        'sha256:$pin',
      );
      expect(
        tester
            .widget<TextField>(find.byKey(const Key('settings-tls-ca-pem')))
            .controller
            ?.text,
        '-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----',
      );

      // Fold back to compact (< 840dp), reopen Direct, edit API key, go back,
      // and unfold to wide continuous (>= 840dp): draft stays intact throughout.
      tester.view.physicalSize = const Size(412, 915);
      tester.view.displayFeatures = const [];
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('setup-open-direct')), findsOneWidget);

      await tester.tap(find.byKey(const Key('setup-open-direct')));
      await tester.pumpAndSettle();
      expect(
        tester
            .widget<TextField>(find.byKey(const Key('setup-direct-url')))
            .controller
            ?.text,
        'https://fold-direct.ts.net:3000',
      );
      await tester.enterText(
        find.byKey(const Key('setup-direct-api-key')),
        'fold-secret-2',
      );
      await tester.tap(find.byTooltip('Back'));
      await tester.pumpAndSettle();

      tester.view.physicalSize = const Size(960, 840);
      await tester.pumpAndSettle();
      expect(
        tester
            .widget<TextField>(find.byKey(const Key('setup-direct-url')))
            .controller
            ?.text,
        'https://fold-direct.ts.net:3000',
      );
      expect(
        tester
            .widget<TextField>(find.byKey(const Key('setup-direct-api-key')))
            .controller
            ?.text,
        'fold-secret-2',
      );
      expect(
        tester
            .widget<TextField>(
              find.byKey(const Key('settings-tls-fingerprint')),
            )
            .controller
            ?.text,
        'sha256:$pin',
      );
    },
  );

  testWidgets(
    'Pairing draft, bundle state, cleared desktop URL, and active Relay path survive wide <-> compact <-> tabletop transitions',
    (tester) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.macOS;
      tester.view.devicePixelRatio = 1.0;
      tester.view.physicalSize = const Size(960, 840);
      addTearDown(() {
        debugDefaultTargetPlatformOverride = null;
        tester.view.reset();
      });

      final storage = _FullSetupStorage();
      final api = _SetupFakeApi();
      await tester.pumpWidget(
        TuringApp(
          authStorage: storage,
          apiFactory: ({required baseUrl, required apiKey}) => api,
          eventSourceFactory: ({required baseUrl, required apiKey}) =>
              _NoopEventSource(),
        ),
      );
      await tester.pumpAndSettle();

      // 1. Intentionally clear the desktop localhost default; resizing across
      // 840dp must NOT refill http://localhost:3000.
      await tester.enterText(find.byKey(const Key('setup-direct-url')), '');
      await tester.pump();
      tester.view.physicalSize = const Size(600, 840);
      await tester.pumpAndSettle();
      tester.view.physicalSize = const Size(960, 840);
      await tester.pumpAndSettle();
      expect(
        tester
            .widget<TextField>(find.byKey(const Key('setup-direct-url')))
            .controller
            ?.text,
        isEmpty,
      );

      // 2. Active Private Relay path selection survives wide -> compact -> wide.
      await tester.tap(find.byKey(const Key('setup-open-relay')));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('setup-launch-relay')), findsOneWidget);
      tester.view.physicalSize = const Size(600, 840);
      await tester.pumpAndSettle();
      tester.view.physicalSize = const Size(960, 840);
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('setup-launch-relay')), findsOneWidget);

      // 3. Switch to Pair path, apply bundle + custom device name + TLS pin,
      // shrink to compact, reopen Pair, then unfold into tabletop posture.
      await tester.tap(find.byKey(const Key('settings-pair-this-device')));
      await tester.pumpAndSettle();

      final nonce = Uint8List.fromList(List.filled(32, 0x22));
      final pin = 'cd' * 32;
      final bundle = DevicePairingBundle(
        backendUrl: 'https://pair-fold.ts.net:3000',
        challengeId: 'dch_fold_preserve',
        pairingCode: 'tpc_fold_preserve',
        challengeNonce: nonce,
        tlsFingerprintSha256: pin,
      );
      await tester.enterText(
        find.byKey(const Key('pair-bundle-input')),
        bundle.toJsonString(),
      );
      await tester.ensureVisible(find.byKey(const Key('pair-apply-bundle')));
      await tester.tap(find.byKey(const Key('pair-apply-bundle')));
      await tester.pumpAndSettle();
      await tester.enterText(
        find.byKey(const Key('pair-device-name')),
        'Fold Studio',
      );
      await tester.ensureVisible(
        find.byKey(const Key('pair-manual-expansion')),
      );
      await tester.tap(find.byKey(const Key('pair-manual-expansion')));
      await tester.pumpAndSettle();

      // Shrink to compact (< 840dp) and open full-screen pairing route.
      tester.view.physicalSize = const Size(412, 915);
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('settings-pair-this-device')));
      await tester.pumpAndSettle();

      expect(find.textContaining('Pairing bundle loaded'), findsOneWidget);
      expect(
        tester
            .widget<TextField>(find.byKey(const Key('pair-device-name')))
            .controller
            ?.text,
        'Fold Studio',
      );
      expect(
        tester
            .widget<TextField>(find.byKey(const Key('pair-challenge-id')))
            .controller
            ?.text,
        'dch_fold_preserve',
      );
      expect(
        tester
            .widget<TextField>(find.byKey(const Key('pair-tls-fingerprint')))
            .controller
            ?.text,
        pin,
      );

      // Unfold directly into tabletop posture: hands off cleanly and submits.
      tester.view.physicalSize = const Size(840, 820);
      tester.view.displayFeatures = const [
        DisplayFeature(
          bounds: Rect.fromLTWH(0, 380, 840, 0),
          type: DisplayFeatureType.fold,
          state: DisplayFeatureState.postureHalfOpened,
        ),
      ];
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('setup-posture-hinge-gap')), findsOneWidget);
      expect(find.textContaining('Pairing bundle loaded'), findsOneWidget);
      expect(
        tester
            .widget<TextField>(find.byKey(const Key('pair-device-name')))
            .controller
            ?.text,
        'Fold Studio',
      );

      await tester.ensureVisible(find.byKey(const Key('pair-submit')));
      await tester.tap(find.byKey(const Key('pair-submit')));
      await tester.pumpAndSettle();

      expect(api.pairedChallengeId, 'dch_fold_preserve');
      expect(api.pairedDisplayName, 'Fold Studio');
      expect(storage.backendUrl, 'https://pair-fold.ts.net:3000');
      expect(storage.tlsConfig?.certificateFingerprintSha256, pin);
      expect(find.byType(ResponsiveShell), findsOneWidget);
    },
  );

  testWidgets(
    'unfolding while a compact Direct submission is in flight keeps the route alive until save finishes',
    (tester) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.android;
      tester.view.devicePixelRatio = 1.0;
      tester.view.physicalSize = const Size(412, 915);
      addTearDown(() {
        debugDefaultTargetPlatformOverride = null;
        tester.view.reset();
      });

      final gate = Completer<void>();
      final storage = _FullSetupStorage()..saveGate = gate;
      await tester.pumpWidget(
        TuringApp(
          authStorage: storage,
          apiFactory: ({required baseUrl, required apiKey}) => _SetupFakeApi(),
          eventSourceFactory: ({required baseUrl, required apiKey}) =>
              _NoopEventSource(),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('setup-open-direct')));
      await tester.pumpAndSettle();
      await tester.enterText(
        find.byKey(const Key('setup-direct-url')),
        'https://inflight.ts.net:3000',
      );
      await tester.enterText(
        find.byKey(const Key('setup-direct-api-key')),
        'inflight-key',
      );
      await tester.tap(find.byKey(const Key('setup-direct-connect')));
      await tester.pump();

      // Unfold mid-save: busy compact route must NOT be prematurely popped.
      tester.view.physicalSize = const Size(960, 840);
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 50));
      expect(find.byType(SetupConnectionScreen), findsOneWidget);

      gate.complete();
      await tester.pumpAndSettle();

      expect(storage.backendUrl, 'https://inflight.ts.net:3000');
      expect(storage.apiKey, 'inflight-key');
      expect(find.byType(ResponsiveShell), findsOneWidget);
    },
  );

  for (final width in const [412.0, 840.0]) {
    testWidgets(
      'opening the soft keyboard in tabletop posture keeps setup-direct-url mounted, focused, and typing at width ${width.toInt()}',
      (tester) async {
        debugDefaultTargetPlatformOverride = TargetPlatform.android;
        tester.view.devicePixelRatio = 1.0;
        tester.view.physicalSize = Size(width, 880);
        tester.view.displayFeatures = [
          DisplayFeature(
            bounds: Rect.fromLTWH(0, 440, width, 0),
            type: DisplayFeatureType.fold,
            state: DisplayFeatureState.postureHalfOpened,
          ),
        ];
        addTearDown(() {
          debugDefaultTargetPlatformOverride = null;
          tester.view.reset();
        });

        final storage = _FullSetupStorage();
        await tester.pumpWidget(
          TuringApp(
            authStorage: storage,
            apiFactory: ({required baseUrl, required apiKey}) =>
                _SetupFakeApi(),
            eventSourceFactory: ({required baseUrl, required apiKey}) =>
                _NoopEventSource(),
          ),
        );
        await tester.pumpAndSettle();

        await tester.tap(find.byKey(const Key('setup-rail-direct')));
        await tester.pumpAndSettle();
        await tester.tap(find.byKey(const Key('setup-direct-url')));
        await tester.pumpAndSettle();

        final editableBefore = tester.widget<EditableText>(
          find.descendant(
            of: find.byKey(const Key('setup-direct-url')),
            matching: find.byType(EditableText),
          ),
        );
        expect(editableBefore.focusNode.hasFocus, isTrue);

        // Simulate a 300dp Android soft keyboard leaving only 140dp below y=440.
        tester.view.viewInsets = const FakeViewPadding(bottom: 300);
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);

        // Field stays mounted, keeps focus, and continues accepting input.
        expect(find.byKey(const Key('setup-direct-url')), findsOneWidget);
        final editableDuringIme = tester.widget<EditableText>(
          find.descendant(
            of: find.byKey(const Key('setup-direct-url')),
            matching: find.byType(EditableText),
          ),
        );
        expect(editableDuringIme.focusNode.hasFocus, isTrue);

        await tester.enterText(
          find.byKey(const Key('setup-direct-url')),
          'https://ime-tabletop.ts.net:3000',
        );
        await tester.pump();
        expect(
          tester
              .widget<TextField>(find.byKey(const Key('setup-direct-url')))
              .controller
              ?.text,
          'https://ime-tabletop.ts.net:3000',
        );

        // Dismissing the keyboard restores exact tabletop separation.
        tester.view.viewInsets = FakeViewPadding.zero;
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);
        expect(
          tester
              .getRect(find.byKey(const Key('setup-posture-primary-pane')))
              .bottom,
          lessThanOrEqualTo(440.0),
        );
        expect(
          tester
              .getRect(find.byKey(const Key('setup-posture-secondary-pane')))
              .top,
          greaterThanOrEqualTo(440.0),
        );
      },
    );
  }

  testWidgets(
    'folding wide -> compact during an in-flight Direct submit still completes setup and surfaces failure errors',
    (tester) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.macOS;
      tester.view.devicePixelRatio = 1.0;
      tester.view.physicalSize = const Size(960, 840);
      addTearDown(() {
        debugDefaultTargetPlatformOverride = null;
        tester.view.reset();
      });

      // Part 1: In-flight Direct submit fails after folding to compact ->
      // error remains visible, then user navigates back to compact welcome.
      final failGate = Completer<void>();
      final storage = _FullSetupStorage()
        ..saveGate = failGate
        ..failSave = true;
      await tester.pumpWidget(
        TuringApp(
          authStorage: storage,
          apiFactory: ({required baseUrl, required apiKey}) => _SetupFakeApi(),
          eventSourceFactory: ({required baseUrl, required apiKey}) =>
              _NoopEventSource(),
        ),
      );
      await tester.pumpAndSettle();

      await tester.enterText(
        find.byKey(const Key('setup-direct-url')),
        'https://wide-fold.ts.net:3000',
      );
      await tester.enterText(
        find.byKey(const Key('setup-direct-api-key')),
        'wide-fold-key',
      );
      await tester.tap(find.byKey(const Key('setup-direct-connect')));
      await tester.pump();

      // Fold from wide (960) to compact (412) mid-save. System back while
      // busy must keep the retained form mounted.
      tester.view.physicalSize = const Size(412, 915);
      await tester.pump();
      expect(tester.takeException(), isNull);
      expect(find.byKey(const Key('setup-direct-connect')), findsOneWidget);
      await tester.binding.handlePopRoute();
      await tester.pump();
      expect(find.byKey(const Key('setup-direct-connect')), findsOneWidget);

      failGate.complete();
      await tester.pumpAndSettle();
      expect(
        find.textContaining('Could not save connection settings'),
        findsOneWidget,
      );

      // Once idle, system back returns to compact welcome (not exiting the app)
      // and reopening Direct retains the entered draft.
      await tester.binding.handlePopRoute();
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('setup-open-direct')), findsOneWidget);
      await tester.tap(find.byKey(const Key('setup-open-direct')));
      await tester.pumpAndSettle();
      expect(
        tester
            .widget<TextField>(find.byKey(const Key('setup-direct-url')))
            .controller
            ?.text,
        'https://wide-fold.ts.net:3000',
      );
      await tester.tap(find.byTooltip('Back'));
      await tester.pumpAndSettle();

      // Part 2: Unfold back to wide, retry with a succeeding gated save, fold
      // to compact mid-save, and verify setup finishes into ResponsiveShell.
      tester.view.physicalSize = const Size(960, 840);
      await tester.pumpAndSettle();
      final okGate = Completer<void>();
      storage
        ..failSave = false
        ..saveGate = okGate;
      await tester.tap(find.byKey(const Key('setup-direct-connect')));
      await tester.pump();

      tester.view.physicalSize = const Size(412, 915);
      await tester.pump();
      okGate.complete();
      await tester.pumpAndSettle();

      expect(storage.backendUrl, 'https://wide-fold.ts.net:3000');
      expect(storage.apiKey, 'wide-fold-key');
      expect(find.byType(ResponsiveShell), findsOneWidget);
    },
  );

  testWidgets(
    'in-flight Pair submit survives wide -> book -> compact posture changes and completes setup',
    (tester) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.android;
      tester.view.devicePixelRatio = 1.0;
      tester.view.physicalSize = const Size(960, 840);
      addTearDown(() {
        debugDefaultTargetPlatformOverride = null;
        tester.view.reset();
      });

      final pairGate = Completer<void>();
      final api = _SetupFakeApi()..pairingGate = pairGate;
      final storage = _FullSetupStorage();
      await tester.pumpWidget(
        TuringApp(
          authStorage: storage,
          apiFactory: ({required baseUrl, required apiKey}) => api,
          eventSourceFactory: ({required baseUrl, required apiKey}) =>
              _NoopEventSource(),
        ),
      );
      await tester.pumpAndSettle();

      final bundle = DevicePairingBundle(
        backendUrl: 'https://pair-inflight.ts.net:3000',
        challengeId: 'dch_inflight_pair',
        pairingCode: 'tpc_inflight_pair',
        challengeNonce: Uint8List.fromList(List.filled(32, 0x41)),
        displayName: 'Pixel Fold',
      );
      await tester.enterText(
        find.byKey(const Key('pair-bundle-input')),
        bundle.toJsonString(),
      );
      await tester.ensureVisible(find.byKey(const Key('pair-apply-bundle')));
      await tester.tap(find.byKey(const Key('pair-apply-bundle')));
      await tester.pumpAndSettle();
      await tester.ensureVisible(find.byKey(const Key('pair-submit')));
      await tester.tap(find.byKey(const Key('pair-submit')));
      await tester.pump();

      // Transition wide -> book -> compact while pairing RPC is still in flight.
      tester.view.physicalSize = const Size(864, 900);
      tester.view.displayFeatures = const [
        DisplayFeature(
          bounds: Rect.fromLTWH(420, 0, 24, 900),
          type: DisplayFeatureType.hinge,
          state: DisplayFeatureState.postureHalfOpened,
        ),
      ];
      await tester.pump();
      tester.view.physicalSize = const Size(412, 915);
      tester.view.displayFeatures = const [];
      await tester.pump();
      expect(tester.takeException(), isNull);

      pairGate.complete();
      await tester.pumpAndSettle();

      expect(api.pairedChallengeId, 'dch_inflight_pair');
      expect(storage.apiKey, 'tdt_setup_token');
      expect(find.byType(ResponsiveShell), findsOneWidget);
    },
  );

  testWidgets(
    'failed compact Direct and Pair submits hand off to wide workbench after unfolding with error intact',
    (tester) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.android;
      tester.view.devicePixelRatio = 1.0;
      tester.view.physicalSize = const Size(412, 915);
      addTearDown(() {
        debugDefaultTargetPlatformOverride = null;
        tester.view.reset();
      });

      final directGate = Completer<void>();
      final pairGate = Completer<void>();
      final storage = _FullSetupStorage()
        ..saveGate = directGate
        ..failSave = true;
      final api = _SetupFakeApi()
        ..pairingGate = pairGate
        ..pairingError = const TuringApiException(
          code: 'unauthenticated',
          message: 'expired challenge',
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

      // 1. Direct compact submit fails after unfolding -> hands off with error.
      await tester.tap(find.byKey(const Key('setup-open-direct')));
      await tester.pumpAndSettle();
      await tester.enterText(
        find.byKey(const Key('setup-direct-url')),
        'https://fail-handoff.ts.net:3000',
      );
      await tester.enterText(
        find.byKey(const Key('setup-direct-api-key')),
        'bad-key',
      );
      await tester.tap(find.byKey(const Key('setup-direct-connect')));
      await tester.pump();

      tester.view.physicalSize = const Size(960, 840);
      await tester.pump();
      expect(find.byType(SetupConnectionScreen), findsOneWidget);

      directGate.complete();
      await tester.pumpAndSettle();
      expect(find.byType(SetupConnectionScreen), findsNothing);
      expect(
        find.textContaining('Could not save connection settings'),
        findsOneWidget,
      );

      // 2. Fold back to compact, trigger failing Pair submit, unfold mid-RPC
      // -> hands off to wide workbench with pairing error intact.
      tester.view.physicalSize = const Size(412, 915);
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('settings-pair-this-device')));
      await tester.pumpAndSettle();
      final bundle = DevicePairingBundle(
        backendUrl: 'https://pair-fail.ts.net:3000',
        challengeId: 'dch_fail_handoff',
        pairingCode: 'tpc_fail_handoff',
        challengeNonce: Uint8List.fromList(List.filled(32, 0x42)),
      );
      await tester.enterText(
        find.byKey(const Key('pair-bundle-input')),
        bundle.toJsonString(),
      );
      await tester.tap(find.byKey(const Key('pair-apply-bundle')));
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('pair-submit')));
      await tester.pump();

      tester.view.physicalSize = const Size(960, 840);
      await tester.pump();
      expect(
        tester.widget<DevicePairingDialog>(find.byType(DevicePairingDialog)).presentation,
        DevicePairingPresentation.fullScreen,
      );

      pairGate.complete();
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('setup-rail-direct')), findsOneWidget);
      expect(
        find.textContaining('Pairing verification failed'),
        findsOneWidget,
      );
    },
  );

  testWidgets(
    'saved URL and TLS pin hydration never clobbers user edits, never reopens collapsed TLS, and never throws during build',
    (tester) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.android;
      tester.view.devicePixelRatio = 1.0;
      tester.view.physicalSize = const Size(412, 915);
      addTearDown(() {
        debugDefaultTargetPlatformOverride = null;
        tester.view.reset();
      });

      final savedPin = 'ef' * 32;
      final editedPin = '12' * 32;
      final storage = _FullSetupStorage()
        ..backendUrl = 'https://saved.example:3000'
        ..tlsConfig = TuringTlsConfig(certificateFingerprintSha256: savedPin);

      await tester.pumpWidget(
        TuringApp(
          authStorage: storage,
          apiFactory: ({required baseUrl, required apiKey}) => _SetupFakeApi(),
          eventSourceFactory: ({required baseUrl, required apiKey}) =>
              _NoopEventSource(),
        ),
      );
      await tester.pumpAndSettle();

      // Open compact Direct route: hydrated saved URL & expanded TLS pin.
      await tester.tap(find.byKey(const Key('setup-open-direct')));
      await tester.pumpAndSettle();
      expect(
        tester
            .widget<TextField>(find.byKey(const Key('setup-direct-url')))
            .controller
            ?.text,
        'https://saved.example:3000',
      );
      expect(
        tester
            .widget<TextField>(
              find.byKey(const Key('settings-tls-fingerprint')),
            )
            .controller
            ?.text,
        savedPin,
      );

      // Edit URL & TLS pin, then explicitly collapse the TLS disclosure tile.
      await tester.enterText(
        find.byKey(const Key('setup-direct-url')),
        'https://user-edited.example:3000',
      );
      await tester.enterText(
        find.byKey(const Key('settings-tls-fingerprint')),
        'sha256:$editedPin',
      );
      await tester.tap(find.byKey(const Key('settings-tls-expansion')));
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('settings-tls-fingerprint')), findsNothing);

      // Trigger MediaQuery rebuilds (viewInsets + compact resize) while compact
      // route is open: must NOT throw setState-during-build or reopen TLS.
      tester.view.viewInsets = const FakeViewPadding(bottom: 260);
      await tester.pumpAndSettle();
      tester.view.physicalSize = const Size(430, 915);
      await tester.pumpAndSettle();
      tester.view.viewInsets = FakeViewPadding.zero;
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(find.byKey(const Key('settings-tls-fingerprint')), findsNothing);

      // Unfold to wide: edited URL wins and TLS stays collapsed; expanding it
      // reveals the edited pin (not the saved pin).
      tester.view.physicalSize = const Size(960, 840);
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(
        tester
            .widget<TextField>(find.byKey(const Key('setup-direct-url')))
            .controller
            ?.text,
        'https://user-edited.example:3000',
      );
      expect(find.byKey(const Key('settings-tls-fingerprint')), findsNothing);
      await tester.tap(find.byKey(const Key('settings-tls-expansion')));
      await tester.pumpAndSettle();
      expect(
        tester
            .widget<TextField>(
              find.byKey(const Key('settings-tls-fingerprint')),
            )
            .controller
            ?.text,
        'sha256:$editedPin',
      );

      // Also verify Pair draft respects collapsed TLS & user edits across
      // compact -> MediaQuery changes -> wide.
      tester.view.physicalSize = const Size(412, 915);
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('settings-pair-this-device')));
      await tester.pumpAndSettle();
      expect(
        tester
            .widget<TextField>(find.byKey(const Key('pair-tls-fingerprint')))
            .controller
            ?.text,
        savedPin,
      );
      await tester.enterText(
        find.byKey(const Key('pair-tls-fingerprint')),
        'sha256:$editedPin',
      );
      await tester.tap(find.byKey(const Key('pair-tls-expansion')));
      await tester.pumpAndSettle();
      tester.view.viewInsets = const FakeViewPadding(bottom: 240);
      await tester.pumpAndSettle();
      tester.view.viewInsets = FakeViewPadding.zero;
      tester.view.physicalSize = const Size(960, 840);
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(find.byKey(const Key('pair-tls-fingerprint')), findsNothing);
      await tester.tap(find.byKey(const Key('pair-tls-expansion')));
      await tester.pumpAndSettle();
      expect(
        tester
            .widget<TextField>(find.byKey(const Key('pair-tls-fingerprint')))
            .controller
            ?.text,
        'sha256:$editedPin',
      );
    },
  );

  testWidgets(
    'Direct health check result and validation error survive wide -> compact -> wide resize',
    (tester) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.macOS;
      tester.view.devicePixelRatio = 1.0;
      tester.view.physicalSize = const Size(960, 840);
      addTearDown(() {
        debugDefaultTargetPlatformOverride = null;
        tester.view.reset();
      });

      final storage = _FullSetupStorage();
      await tester.pumpWidget(
        TuringApp(
          authStorage: storage,
          apiFactory: ({required baseUrl, required apiKey}) => _SetupFakeApi(),
          eventSourceFactory: ({required baseUrl, required apiKey}) =>
              _NoopEventSource(),
        ),
      );
      await tester.pumpAndSettle();

      // Trigger validation error on empty API key, resize across 840dp.
      await tester.tap(find.byKey(const Key('setup-direct-connect')));
      await tester.pumpAndSettle();
      expect(
        find.textContaining('Enter both a hub URL and an API key'),
        findsOneWidget,
      );
      tester.view.physicalSize = const Size(600, 840);
      await tester.pumpAndSettle();
      tester.view.physicalSize = const Size(960, 840);
      await tester.pumpAndSettle();
      expect(
        find.textContaining('Enter both a hub URL and an API key'),
        findsOneWidget,
      );

      // Enter key, run Test connection, resize across 840dp -> green badge stays.
      await tester.enterText(
        find.byKey(const Key('setup-direct-api-key')),
        'health-key',
      );
      await tester.tap(find.byKey(const Key('settings-test-connection')));
      await tester.pumpAndSettle();
      expect(find.textContaining('Connected · 1.2.3'), findsOneWidget);

      tester.view.physicalSize = const Size(600, 840);
      await tester.pumpAndSettle();
      tester.view.physicalSize = const Size(960, 840);
      await tester.pumpAndSettle();
      expect(find.textContaining('Connected · 1.2.3'), findsOneWidget);
    },
  );

  testWidgets(
    'Private Relay wizard avoids straddling vertical book hinge and horizontal tabletop fold with IME',
    (tester) async {
      debugDefaultTargetPlatformOverride = TargetPlatform.android;
      tester.view.devicePixelRatio = 1.0;
      tester.view.physicalSize = const Size(864, 900);
      tester.view.displayFeatures = const [
        DisplayFeature(
          bounds: Rect.fromLTWH(420, 0, 24, 900),
          type: DisplayFeatureType.hinge,
          state: DisplayFeatureState.postureHalfOpened,
        ),
      ];
      addTearDown(() {
        debugDefaultTargetPlatformOverride = null;
        tester.view.reset();
      });

      final storage = _FullSetupStorage();
      await tester.pumpWidget(
        TuringApp(
          authStorage: storage,
          apiFactory: ({required baseUrl, required apiKey}) => _SetupFakeApi(),
          eventSourceFactory: ({required baseUrl, required apiKey}) =>
              _NoopEventSource(),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('setup-open-relay')));
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('setup-launch-relay')));
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(find.byType(SetupRelayScreen), findsOneWidget);

      const hingeRect = Rect.fromLTWH(420, 0, 24, 900);
      final urlRect = tester.getRect(find.byKey(const Key('relay-url-field')));
      final continueRect = tester.getRect(
        find.byKey(const Key('relay-step1-continue')),
      );
      expect(urlRect.overlaps(hingeRect), isFalse);
      expect(urlRect.left, greaterThanOrEqualTo(444.0));
      expect(continueRect.overlaps(hingeRect), isFalse);
      expect(continueRect.left, greaterThanOrEqualTo(444.0));

      // Rotate wizard into tabletop posture and open soft keyboard: focus and
      // entered text stay alive without straddling or overflowing.
      await tester.enterText(
        find.byKey(const Key('relay-url-field')),
        'https://relay.fold.example',
      );
      tester.view.physicalSize = const Size(840, 820);
      tester.view.displayFeatures = const [
        DisplayFeature(
          bounds: Rect.fromLTWH(0, 390, 840, 16),
          type: DisplayFeatureType.hinge,
          state: DisplayFeatureState.postureHalfOpened,
        ),
      ];
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(
        tester.getRect(find.byKey(const Key('relay-url-field'))).top,
        greaterThanOrEqualTo(406.0),
      );

      await tester.tap(find.byKey(const Key('relay-url-field')));
      tester.view.viewInsets = const FakeViewPadding(bottom: 300);
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(
        tester
            .widget<TextField>(find.byKey(const Key('relay-url-field')))
            .controller
            ?.text,
        'https://relay.fold.example',
      );
    },
  );

  testWidgets(
    'SetupConfirmationView tabletop placement and RTL book posture keep panes strictly off the seam',
    (tester) async {
      // 1. Tabletop confirmation stays strictly above horizontal fold.
      tester.view.devicePixelRatio = 1.0;
      tester.view.physicalSize = const Size(840, 820);
      tester.view.displayFeatures = const [
        DisplayFeature(
          bounds: Rect.fromLTWH(0, 390, 840, 16),
          type: DisplayFeatureType.hinge,
          state: DisplayFeatureState.postureHalfOpened,
        ),
      ];
      addTearDown(tester.view.reset);

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: SetupConfirmationView(
            title: 'Paired as Pixel Fold',
            subtitle: 'hub.ts.net:3000',
            onFinished: () {},
          ),
        ),
      );
      await tester.pump(const Duration(milliseconds: 100));
      final confirmRect = tester.getRect(
        find.byKey(const Key('setup-confirmation-content')),
      );
      expect(
        confirmRect.overlaps(const Rect.fromLTWH(0, 390, 840, 16)),
        isFalse,
      );
      expect(confirmRect.bottom, lessThanOrEqualTo(390.0));
      await tester.pumpAndSettle();

      // 2. RTL book posture places primary rail pane on the right and active
      // form pane on the left without crossing hinge [420, 444].
      tester.view.physicalSize = const Size(864, 900);
      tester.view.displayFeatures = const [
        DisplayFeature(
          bounds: Rect.fromLTWH(420, 0, 24, 900),
          type: DisplayFeatureType.hinge,
          state: DisplayFeatureState.postureHalfOpened,
        ),
      ];
      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: Directionality(
            textDirection: TextDirection.rtl,
            child: SetupFlowScreen(
              authStorage: _FullSetupStorage(),
              onSetupCompleted: () {},
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(
        tester
            .getRect(find.byKey(const Key('setup-posture-secondary-pane')))
            .right,
        lessThanOrEqualTo(420.0),
      );
      expect(
        tester
            .getRect(find.byKey(const Key('setup-posture-primary-pane')))
            .left,
        greaterThanOrEqualTo(444.0),
      );
    },
  );
}

class _UnavailablePairingApi extends _SetupFakeApi {
  @override
  Future<PairedDeviceCredential> completePairing({
    required String challengeId,
    required String pairingCode,
    String displayName = '',
    required Uint8List publicKey,
    required Uint8List signature,
  }) async {
    throw const TuringApiException(
      code: 'unavailable',
      message: 'connection refused',
    );
  }
}
