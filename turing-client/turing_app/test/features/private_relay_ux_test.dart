import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/app.dart';
import 'package:turing_flutter_app/features/settings/private_relay_section.dart';
import 'package:turing_flutter_app/features/settings/settings_screen.dart';
import 'package:turing_flutter_app/l10n/app_localizations_delegates.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/blind_relay.dart';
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
import 'package:turing_flutter_app/networking/event_source.dart';
import 'package:turing_flutter_app/networking/tls_config.dart';
import 'package:turing_flutter_app/ui/shell/responsive_shell.dart';

import '../support/no_audit_api.dart';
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

class _RelayTestStorage implements ClientAuthStorage, BlindRelayStorage {
  String? backendUrl = 'https://hub.private.example';
  String? apiKey = 'tdt_paired_token';
  String? modelProvider = localModelProvider;
  String? localEngineId;
  BlindRelayConfig? relayConfig;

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
  Future<BlindRelayConfig?> readBlindRelayConfig() async => relayConfig;

  @override
  Future<void> saveBlindRelayConfig(BlindRelayConfig? config) async {
    relayConfig = config;
  }
}

class _MinimalShellApi extends TuringApi
    with
        NoAuditApi,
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
  @override
  Future<Map<String, dynamic>> createSession({String? title}) async => {
    'sessionId': 's1',
    'title': title ?? '',
  };

  @override
  Future<List<Session>> listSessions({int limit = 50, String? after}) async =>
      const [];

  @override
  Future<SessionPage> listSessionPage({
    int limit = 50,
    String? cursor,
    SessionListFilter filter = SessionListFilter.active,
  }) async => const SessionPage(sessions: []);

  @override
  Future<Session> getSession({required String sessionId}) async => Session(
    sessionId: sessionId,
    title: 'Test',
    updatedAt: DateTime.utc(2026, 12, 31),
  );

  @override
  Future<SessionDeletionReceipt> deleteSession({
    required String sessionId,
  }) async => SessionDeletionReceipt(
    sessionId: sessionId,
    state: SessionDeletionState.completed,
    retryable: false,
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
  group('PrivateRelaySection settings UX', () {
    testWidgets(
      'imports public hub bundle, refuses private hub bundle, generates keys, copies public peer JSON, enforces https, and saves/clears',
      (tester) async {
        tester.view.physicalSize = const Size(1000, 1200);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.resetPhysicalSize);
        addTearDown(tester.view.resetDevicePixelRatio);

        final storage = _RelayTestStorage();
        final hub = BlindRelayCrypto.generateIdentity('hub-home');
        var configChangedCount = 0;

        String? clipboardText;
        TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
            .setMockMethodCallHandler(SystemChannels.platform, (call) async {
              if (call.method == 'Clipboard.setData') {
                final args = call.arguments as Map<dynamic, dynamic>;
                clipboardText = args['text'] as String?;
              }
              return null;
            });
        addTearDown(() {
          TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
              .setMockMethodCallHandler(SystemChannels.platform, null);
        });

        await tester.pumpWidget(
          MaterialApp(
            theme: ThemeData.dark(),
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: Scaffold(
              body: SingleChildScrollView(
                child: PrivateRelaySection(
                  storage: storage,
                  isPairedDevice: true,
                  onConfigChanged: () => configChangedCount++,
                ),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.byKey(const Key('settings-private-relay-card')), findsOneWidget);
        expect(find.text('Not configured'), findsOneWidget);

        // 1. Pasting a hub bundle carrying private keys is refused fail-closed.
        await tester.enterText(
          find.byKey(const Key('relay-hub-bundle-field')),
          jsonEncode(hub.toIdentityFileJson(includePrivate: true)),
        );
        await tester.tap(find.byKey(const Key('relay-import-hub-bundle')));
        await tester.pumpAndSettle();
        expect(
          find.textContaining('must not contain private keys'),
          findsOneWidget,
        );

        // 2. Pasting a public-only hub bundle populates Hub ID and keys.
        await tester.enterText(
          find.byKey(const Key('relay-hub-bundle-field')),
          jsonEncode(hub.toIdentityFileJson(includePrivate: false)),
        );
        await tester.tap(find.byKey(const Key('relay-import-hub-bundle')));
        await tester.pumpAndSettle();
        expect(find.byKey(const Key('relay-validation-error')), findsNothing);

        // 3. Generate local Ed25519 + X25519 keys & copy public-only peers.json entry.
        await tester.enterText(
          find.byKey(const Key('relay-peer-id-field')),
          'phone-test-1',
        );
        await tester.ensureVisible(find.byKey(const Key('relay-generate-keys')));
        await tester.tap(find.byKey(const Key('relay-generate-keys')));
        await tester.pumpAndSettle();
        expect(find.byKey(const Key('relay-peer-fingerprint')), findsOneWidget);

        await tester.ensureVisible(find.byKey(const Key('relay-copy-peer-json')));
        await tester.tap(find.byKey(const Key('relay-copy-peer-json')));
        await tester.pumpAndSettle();
        expect(clipboardText, isNotNull);
        expect(clipboardText, contains('"id": "phone-test-1"'));
        expect(clipboardText, contains('"grpc"'));
        expect(clipboardText, isNot(contains('ed25519_private')));
        expect(clipboardText, isNot(contains('x25519_private')));
        ScaffoldMessenger.of(
          tester.element(find.byKey(const Key('settings-private-relay-card'))),
        ).clearSnackBars();
        await tester.pumpAndSettle();

        // 4. Non-HTTPS relay URL is rejected fail-closed.
        await tester.ensureVisible(find.byKey(const Key('relay-url-field')));
        await tester.enterText(
          find.byKey(const Key('relay-url-field')),
          'http://relay.public.example',
        );
        await tester.ensureVisible(
          find.byKey(const Key('relay-enabled-switch')),
        );
        await tester.tap(find.byKey(const Key('relay-enabled-switch')));
        await tester.pumpAndSettle();
        await tester.ensureVisible(find.byKey(const Key('relay-save-button')));
        await tester.tap(find.byKey(const Key('relay-save-button')));
        await tester.pumpAndSettle();
        expect(find.textContaining('must use https://'), findsOneWidget);
        expect(storage.relayConfig, isNull);

        // 5. Valid HTTPS relay URL saves cleanly into BlindRelayStorage.
        await tester.enterText(
          find.byKey(const Key('relay-url-field')),
          'https://relay.private.example',
        );
        await tester.ensureVisible(find.byKey(const Key('relay-save-button')));
        await tester.tap(find.byKey(const Key('relay-save-button')));
        await tester.pumpAndSettle();
        expect(storage.relayConfig, isNotNull);
        expect(storage.relayConfig!.enabled, isTrue);
        expect(storage.relayConfig!.relayUrl, 'https://relay.private.example');
        expect(storage.relayConfig!.hubId, 'hub-home');
        expect(storage.relayConfig!.peerId, 'phone-test-1');
        expect(configChangedCount, 1);

        // 6. Clearing removes config from secure storage.
        await tester.ensureVisible(find.byKey(const Key('relay-clear-button')));
        await tester.tap(find.byKey(const Key('relay-clear-button')));
        await tester.pumpAndSettle();
        expect(storage.relayConfig, isNull);
        expect(configChangedCount, 2);
      },
    );

    testWidgets('shows outage and revoked status alerts inside Settings', (
      tester,
    ) async {
      final storage = _RelayTestStorage();
      final hub = BlindRelayCrypto.generateIdentity('hub-home');
      final peer = BlindRelayCrypto.generateIdentity('phone-1');
      storage.relayConfig = BlindRelayConfig.parseAndValidate(
        enabled: true,
        relayUrl: 'https://relay.private.example',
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
        MaterialApp(
          theme: ThemeData.dark(),
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: Scaffold(
            body: SingleChildScrollView(
              child: PrivateRelaySection(
                storage: storage,
                isPairedDevice: true,
                status: const BlindRelayStatus(
                  state: BlindRelayConnectionState.outage,
                  consecutiveFailures: 3,
                  lastErrorCode: 'service_unavailable',
                ),
              ),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Outage'), findsOneWidget);
      expect(find.byKey(const Key('relay-status-alert')), findsOneWidget);
      expect(find.textContaining('service_unavailable'), findsOneWidget);
    });

    testWidgets(
      'preserves and updates Relay TLS fingerprint pin, maxPayloadBytes, and envelopeTtlSeconds on save',
      (tester) async {
        tester.view.physicalSize = const Size(1000, 1400);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.resetPhysicalSize);
        addTearDown(tester.view.resetDevicePixelRatio);

        final storage = _RelayTestStorage();
        final hub = BlindRelayCrypto.generateIdentity('hub-home');
        final peer = BlindRelayCrypto.generateIdentity('phone-tls');
        final initialPin = '11' * 32;
        storage.relayConfig = BlindRelayConfig.parseAndValidate(
          enabled: true,
          relayUrl: 'https://relay.private.example',
          hubId: hub.id,
          hubEd25519PublicBase64: base64Encode(hub.signPub),
          hubX25519PublicBase64: base64Encode(hub.boxPub),
          peerId: peer.id,
          peerEd25519SeedBase64: base64Encode(peer.signSeed),
          peerEd25519PublicBase64: base64Encode(peer.signPub),
          peerX25519PrivateBase64: base64Encode(peer.boxPriv),
          peerX25519PublicBase64: base64Encode(peer.boxPub),
          maxPayloadBytes: 131072,
          envelopeTtlSeconds: 120,
          tlsConfig: TuringTlsConfig(certificateFingerprintSha256: initialPin),
        );

        await tester.pumpWidget(
          MaterialApp(
            theme: ThemeData.dark(),
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: Scaffold(
              body: SingleChildScrollView(
                child: PrivateRelaySection(
                  storage: storage,
                  isPairedDevice: true,
                ),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        // Re-saving without opening advanced preserves TLS pin, payload cap, and TTL!
        await tester.ensureVisible(find.byKey(const Key('relay-save-button')));
        await tester.tap(find.byKey(const Key('relay-save-button')));
        await tester.pumpAndSettle();
        expect(storage.relayConfig!.maxPayloadBytes, 131072);
        expect(storage.relayConfig!.envelopeTtlSeconds, 120);
        expect(
          storage.relayConfig!.tlsConfig?.certificateFingerprintSha256,
          initialPin,
        );

        // Expand advanced section and update values -> saved cleanly.
        ScaffoldMessenger.of(
          tester.element(find.byKey(const Key('settings-private-relay-card'))),
        ).clearSnackBars();
        await tester.pumpAndSettle();
        await tester.ensureVisible(
          find.byKey(const Key('relay-advanced-expansion')),
        );
        await tester.tap(find.byKey(const Key('relay-advanced-expansion')));
        await tester.pumpAndSettle();
        final newPin = '22' * 32;
        await tester.enterText(
          find.byKey(const Key('relay-tls-fingerprint-field')),
          newPin,
        );
        await tester.enterText(
          find.byKey(const Key('relay-max-payload-field')),
          '262144',
        );
        await tester.enterText(
          find.byKey(const Key('relay-ttl-field')),
          '90',
        );
        await tester.ensureVisible(find.byKey(const Key('relay-save-button')));
        await tester.tap(find.byKey(const Key('relay-save-button')));
        await tester.pumpAndSettle();
        expect(storage.relayConfig!.maxPayloadBytes, 262144);
        expect(storage.relayConfig!.envelopeTtlSeconds, 90);
        expect(
          storage.relayConfig!.tlsConfig?.certificateFingerprintSha256,
          newPin,
        );
      },
    );
  });

  group('ResponsiveShell private relay outage & revocation banners', () {
    testWidgets(
      'surfaces degraded, outage, and revoked banners with Retry and Relay settings actions',
      (tester) async {
        tester.view.physicalSize = const Size(1280, 840);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.resetPhysicalSize);
        addTearDown(tester.view.resetDevicePixelRatio);

        final storage = _RelayTestStorage();
        final relayStatus = ValueNotifier<BlindRelayStatus>(
          const BlindRelayStatus(state: BlindRelayConnectionState.connected),
        );
        addTearDown(relayStatus.dispose);
        var retryCalls = 0;

        await tester.pumpWidget(
          MaterialApp(
            theme: ThemeData.dark(),
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: ResponsiveShell(
              apiClient: _MinimalShellApi(),
              eventSourceFactory: () => _NoopEventSource(),
              authStorage: storage,
              blindRelayStatus: relayStatus,
              onRetryBlindRelay: () async => retryCalls++,
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.byKey(const Key('shell-relay-status-banner')), findsNothing);

        // Transition to outage -> visible banner with Retry + Relay settings.
        relayStatus.value = const BlindRelayStatus(
          state: BlindRelayConnectionState.outage,
          consecutiveFailures: 3,
          lastErrorCode: 'transport_error',
        );
        await tester.pumpAndSettle();
        expect(find.byKey(const Key('shell-relay-status-banner')), findsOneWidget);
        expect(find.textContaining('Private relay unreachable (outage)'), findsOneWidget);
        expect(find.textContaining('transport_error'), findsOneWidget);

        await tester.tap(find.byKey(const Key('shell-relay-retry')));
        await tester.pumpAndSettle();
        expect(retryCalls, 1);

        // Transition to revoked -> hides Retry, shows revoked warning + Relay settings.
        relayStatus.value = const BlindRelayStatus(
          state: BlindRelayConnectionState.revoked,
          consecutiveFailures: 1,
          lastErrorCode: 'actor_revoked',
        );
        await tester.pumpAndSettle();
        expect(find.byKey(const Key('shell-relay-retry')), findsNothing);
        expect(find.textContaining('revoked or expired'), findsOneWidget);

        await tester.tap(find.byKey(const Key('shell-relay-settings')));
        await tester.pumpAndSettle();
        expect(find.byType(SettingsScreen), findsOneWidget);
        expect(find.byKey(const Key('settings-private-relay-card')), findsOneWidget);
      },
    );

    testWidgets(
      'TuringApp wires BlindRelayClient from BlindRelayStorage, surfaces relay status banner on 503, and disposes cleanly',
      (tester) async {
        final prevOverrides = HttpOverrides.current;
        HttpOverrides.global = null;
        addTearDown(() => HttpOverrides.global = prevOverrides);

        tester.view.physicalSize = const Size(1280, 840);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.resetPhysicalSize);
        addTearDown(tester.view.resetDevicePixelRatio);

        final relayServer = await HttpServer.bind(
          InternetAddress.loopbackIPv4,
          0,
        );
        addTearDown(() => relayServer.close(force: true));
        var relayHits = 0;
        relayServer.listen((req) async {
          relayHits++;
          await req.drain<void>();
          req.response.statusCode = HttpStatus.serviceUnavailable;
          req.response.headers.contentType = ContentType.json;
          req.response.write(
            jsonEncode({'error': 'relay_down', 'message': 'outage'}),
          );
          await req.response.close();
        });

        final hub = BlindRelayCrypto.generateIdentity('hub-home');
        final peer = BlindRelayCrypto.generateIdentity('phone-app-wire');
        final storage = _RelayTestStorage()
          ..relayConfig = BlindRelayConfig.parseAndValidate(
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
          );

        await tester.runAsync(() async {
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
          // Allow async config load, isolate crypto, and loopback 503 round-trip to render the banner.
          for (var i = 0; i < 60; i++) {
            await Future<void>.delayed(const Duration(milliseconds: 50));
            await tester.pump();
            if (find
                .byKey(const Key('shell-relay-status-banner'))
                .evaluate()
                .isNotEmpty) {
              break;
            }
          }
        });

        expect(relayHits, greaterThan(0));
        expect(find.byKey(const Key('shell-relay-status-banner')), findsOneWidget);

        // Dispose TuringApp cleanly (must not leak timers or uncaught completer errors).
        await tester.pumpWidget(const SizedBox.shrink());
        await tester.pump();
      },
    );
  });
}
