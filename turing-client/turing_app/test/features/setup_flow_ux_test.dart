import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/foundation.dart'
    show TargetPlatform, debugDefaultTargetPlatformOverride;
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/app.dart';
import 'package:turing_flutter_app/features/settings/device_pairing_sheet.dart';
import 'package:turing_flutter_app/features/settings/private_relay_section.dart';
import 'package:turing_flutter_app/features/setup/setup_flow_screen.dart';
import 'package:turing_flutter_app/features/setup/setup_relay_screen.dart';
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
        NoTelemetryApi {
  String? pairedDisplayName;
  String? pairedChallengeId;

  @override
  Future<PairedDeviceCredential> completePairing({
    required String challengeId,
    required String pairingCode,
    String displayName = '',
    required Uint8List publicKey,
    required Uint8List signature,
  }) async {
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
