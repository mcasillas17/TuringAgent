import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/workspace/a2a_peers_section.dart';
import 'package:turing_flutter_app/features/workspace/agents_page.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/a2a_peer.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_deletion.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/networking/api_client.dart';

import '../support/no_a2a_api.dart';
import '../support/no_automations_api.dart';
import '../support/no_external_agents_api.dart';
import '../support/no_integrations_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_team_api.dart';
import '../support/no_telemetry_api.dart';

void main() {
  group('A2A peers section', () {
    testWidgets('lists peers with metadata, liveness, skills, and auth hints', (
      tester,
    ) async {
      final api = _A2aApi(
        peers: [
          _peer(
            peerId: 'a2a_1',
            name: 'weather-bot',
            displayName: 'Weather Bot',
            endpointHost: 'weather.example',
            interfaceUrl: 'https://weather.example/a2a/v1',
            protocolVersion: '1.0',
            description: 'Forecasts and weather alerts',
            skills: const [
              A2aPeerSkill(
                id: 'forecast',
                name: 'Forecast',
                description: '7-day forecast',
              ),
              A2aPeerSkill(id: 'alerts', name: 'Alerts'),
            ],
            authScheme: A2aAuthScheme.bearer,
            credentialHint: '••••4321',
            enabled: true,
            liveness: A2aPeerLiveness.up,
          ),
          _peer(
            peerId: 'a2a_2',
            name: 'docs-peer',
            displayName: 'Docs Peer',
            endpointHost: 'docs.example',
            interfaceUrl: 'https://docs.example/a2a',
            authScheme: A2aAuthScheme.apiKey,
            authHeader: 'X-Docs-Key',
            credentialHint: '••••abcd',
            enabled: false,
            liveness: A2aPeerLiveness.down,
            statusMessage: 'Agent Card fetch timed out',
          ),
          _peer(
            peerId: 'a2a_3',
            name: 'public-bot',
            displayName: '',
            authScheme: A2aAuthScheme.none,
            liveness: A2aPeerLiveness.unknown,
          ),
        ],
      );
      await _pumpSection(tester, api);

      expect(find.text('A2A peers'), findsOneWidget);
      expect(find.textContaining('treated as untrusted data'), findsOneWidget);
      expect(find.text('Weather Bot'), findsOneWidget);
      expect(find.text('a2a.weather-bot'), findsOneWidget);
      expect(find.text('A2A v1.0'), findsWidgets);
      expect(find.text('Up'), findsOneWidget);
      expect(find.text('Forecasts and weather alerts'), findsOneWidget);
      expect(find.text('Forecast'), findsOneWidget);
      expect(find.text('Alerts'), findsOneWidget);
      expect(find.text('Auth: Bearer token · ••••4321'), findsOneWidget);

      expect(find.text('Docs Peer'), findsOneWidget);
      expect(find.text('Down'), findsOneWidget);
      expect(find.text('Agent Card fetch timed out'), findsOneWidget);
      expect(
        find.text('Auth: API key (X-Docs-Key) · ••••abcd'),
        findsOneWidget,
      );

      expect(find.text('public-bot'), findsOneWidget);
      expect(find.text('Unknown'), findsOneWidget);
      expect(find.text('Auth: None'), findsOneWidget);
    });

    testWidgets('shows empty state when no peers are registered', (
      tester,
    ) async {
      await _pumpSection(tester, _A2aApi());

      expect(find.text('No A2A peers registered'), findsOneWidget);
      expect(find.text('Add A2A peer'), findsOneWidget);
    });

    testWidgets('hides cleanly when backend reports a2a_unsupported', (
      tester,
    ) async {
      final api = _UnsupportedA2aApi();
      await _pumpOnAgentsPage(tester, api);

      expect(find.text('A2A peers'), findsNothing);
      expect(find.text('Could not load A2A peers'), findsNothing);
      expect(find.text('General Assistant'), findsOneWidget);
    });

    testWidgets('surfaces load errors with retry without hiding agents', (
      tester,
    ) async {
      final api = _A2aApi()
        ..listError = const TuringApiException(
          code: 'unavailable',
          message: 'database busy',
        );
      await _pumpOnAgentsPage(tester, api);

      expect(find.text('Could not load A2A peers'), findsOneWidget);
      expect(find.text('database busy'), findsOneWidget);
      expect(find.text('General Assistant'), findsOneWidget);

      api.listError = null;
      api.peers.add(_peer(peerId: 'a2a_1', name: 'weather-bot'));
      await _tapVisible(tester, find.text('Try again'));
      expect(find.text('Could not load A2A peers'), findsNothing);
      expect(find.text('Weather Bot'), findsOneWidget);
    });

    testWidgets('validates registration fields and requires consent checkbox', (
      tester,
    ) async {
      final api = _A2aApi();
      await _pumpSection(tester, api);

      await _tapVisible(tester, find.text('Add A2A peer'));

      FilledButton submitButton() => tester.widget<FilledButton>(
        find.byKey(const Key('a2aRegisterSubmit')),
      );
      expect(
        submitButton().onPressed,
        isNull,
        reason: 'Register stays disabled until consent is checked',
      );

      await tester.tap(find.byKey(const Key('a2aRegisterConsent')));
      await tester.pumpAndSettle();
      expect(submitButton().onPressed, isNotNull);

      // Invalid slug is refused before any RPC.
      await tester.enterText(find.byKey(const Key('a2aRegisterName')), '1bad');
      await tester.enterText(
        find.byKey(const Key('a2aRegisterBaseUrl')),
        'https://peer.example',
      );
      await tester.tap(find.byKey(const Key('a2aRegisterSubmit')));
      await tester.pumpAndSettle();
      expect(find.textContaining('must start with a letter'), findsOneWidget);
      expect(api.registered, isEmpty);

      // Non-HTTPS URL is refused before any RPC.
      await tester.enterText(
        find.byKey(const Key('a2aRegisterName')),
        'good-peer',
      );
      await tester.enterText(
        find.byKey(const Key('a2aRegisterBaseUrl')),
        'http://peer.example',
      );
      await tester.tap(find.byKey(const Key('a2aRegisterSubmit')));
      await tester.pumpAndSettle();
      expect(
        find.text('Base URL must be an absolute HTTPS URL.'),
        findsOneWidget,
      );
      expect(api.registered, isEmpty);

      // Valid None registration succeeds and refreshes the list.
      await tester.enterText(
        find.byKey(const Key('a2aRegisterBaseUrl')),
        'https://peer.example',
      );
      await tester.tap(find.byKey(const Key('a2aRegisterSubmit')));
      await tester.pumpAndSettle();

      expect(api.registered, hasLength(1));
      expect(api.registered.single.name, 'good-peer');
      expect(api.registered.single.baseUrl, 'https://peer.example');
      expect(api.registered.single.authScheme, A2aAuthScheme.none);
      expect(api.registered.single.consentAcknowledged, isTrue);
      expect(find.text('good-peer'), findsOneWidget);
    });

    testWidgets(
      'registers API key peer with custom header and clears write-only secret on failure',
      (tester) async {
        final api = _A2aApi()
          ..registerError = const TuringApiException(
            code: 'unavailable',
            message: 'peer unreachable',
          );
        await _pumpSection(tester, api);
        await _tapVisible(tester, find.text('Add A2A peer'));

        await tester.enterText(
          find.byKey(const Key('a2aRegisterName')),
          'docs-peer',
        );
        await tester.enterText(
          find.byKey(const Key('a2aRegisterBaseUrl')),
          'https://docs.example',
        );
        await tester.tap(find.byKey(const Key('a2aRegisterAuthScheme')));
        await tester.pumpAndSettle();
        await tester.tap(find.text('API key').last);
        await tester.pumpAndSettle();

        await tester.tap(find.byKey(const Key('a2aRegisterConsent')));
        await tester.pumpAndSettle();

        // Missing API key rejected locally.
        await tester.tap(find.byKey(const Key('a2aRegisterSubmit')));
        await tester.pumpAndSettle();
        expect(find.text('Enter an API key.'), findsOneWidget);

        await tester.enterText(
          find.byKey(const Key('a2aRegisterAuthHeader')),
          'X-Docs-Key',
        );
        await tester.enterText(
          find.byKey(const Key('a2aRegisterCredential')),
          'secret-key-1',
        );
        await tester.tap(find.byKey(const Key('a2aRegisterSubmit')));
        await tester.pumpAndSettle();

        expect(find.text('peer unreachable'), findsOneWidget);
        // Secret field was cleared after the failed attempt.
        final credField = tester.widget<TextField>(
          find.byKey(const Key('a2aRegisterCredential')),
        );
        expect(credField.controller?.text, isEmpty);

        // Retry succeeds.
        api.registerError = null;
        await tester.enterText(
          find.byKey(const Key('a2aRegisterCredential')),
          'secret-key-2',
        );
        await tester.tap(find.byKey(const Key('a2aRegisterSubmit')));
        await tester.pumpAndSettle();

        expect(api.registered.single.authScheme, A2aAuthScheme.apiKey);
        expect(api.registered.single.authHeader, 'X-Docs-Key');
        expect(api.registered.single.credential, 'secret-key-2');
      },
    );

    testWidgets(
      'unconfigured credential storage warns and blocks authenticated registration while allowing None',
      (tester) async {
        final api = _A2aApi(
          credentialStorageConfigured: false,
          storageUnconfiguredReason:
              'Set TURING_INTEGRATION_KEY to store peer secrets.',
        );
        await _pumpSection(tester, api);

        expect(
          find.text('Credential storage is not configured'),
          findsOneWidget,
        );
        expect(
          find.text('Set TURING_INTEGRATION_KEY to store peer secrets.'),
          findsOneWidget,
        );

        await _tapVisible(tester, find.text('Add A2A peer'));
        await tester.tap(find.byKey(const Key('a2aRegisterConsent')));
        await tester.pumpAndSettle();

        // None auth is allowed even without credential storage.
        expect(
          tester
              .widget<FilledButton>(find.byKey(const Key('a2aRegisterSubmit')))
              .onPressed,
          isNotNull,
        );

        // Selecting Bearer disables the credential field and Register button.
        await tester.tap(find.byKey(const Key('a2aRegisterAuthScheme')));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Bearer token').last);
        await tester.pumpAndSettle();

        expect(
          tester
              .widget<TextField>(find.byKey(const Key('a2aRegisterCredential')))
              .enabled,
          isFalse,
        );
        expect(
          tester
              .widget<FilledButton>(find.byKey(const Key('a2aRegisterSubmit')))
              .onPressed,
          isNull,
        );
        expect(
          find.text('Set TURING_INTEGRATION_KEY to store peer secrets.'),
          findsWidgets,
        );
      },
    );

    testWidgets('toggles peer enablement and labels the switch semantically', (
      tester,
    ) async {
      final semantics = tester.ensureSemantics();
      final api = _A2aApi(
        peers: [_peer(peerId: 'a2a_1', name: 'weather-bot', enabled: false)],
      );
      await _pumpSection(tester, api);

      final toggle = find.descendant(
        of: find.byKey(const ValueKey('a2a-peer-a2a_1')),
        matching: find.byType(Switch),
      );
      expect(
        tester.getSemantics(toggle),
        matchesSemantics(
          label: 'Enable Weather Bot',
          hasToggledState: true,
          isToggled: false,
          hasEnabledState: true,
          isEnabled: true,
          isFocusable: true,
          hasTapAction: true,
          hasFocusAction: true,
        ),
      );

      await tester.tap(toggle);
      await tester.pumpAndSettle();

      expect(api.enabledCalls, [('a2a_1', true)]);
      expect(tester.widget<Switch>(toggle).value, isTrue);
      semantics.dispose();
    });

    testWidgets('refreshes a peer Agent Card and updates the card in place', (
      tester,
    ) async {
      final api = _A2aApi(
        peers: [
          _peer(
            peerId: 'a2a_1',
            name: 'weather-bot',
            liveness: A2aPeerLiveness.down,
            description: 'Old description',
          ),
        ],
      );
      api.refreshedPeer = _peer(
        peerId: 'a2a_1',
        name: 'weather-bot',
        liveness: A2aPeerLiveness.up,
        description: 'Freshly fetched description',
      );
      await _pumpSection(tester, api);

      expect(find.text('Down'), findsOneWidget);
      await _tapVisible(tester, find.text('Refresh card'));

      expect(api.refreshed, ['a2a_1']);
      expect(find.text('Up'), findsOneWidget);
      expect(find.text('Freshly fetched description'), findsOneWidget);
    });

    testWidgets(
      'rotates credential to bearer token and can also switch back to None',
      (tester) async {
        final api = _A2aApi(
          peers: [
            _peer(
              peerId: 'a2a_1',
              name: 'weather-bot',
              authScheme: A2aAuthScheme.bearer,
              credentialHint: '••••old1',
            ),
          ],
        );
        await _pumpSection(tester, api);

        await _tapVisible(tester, find.text('Rotate credential'));
        expect(
          find.text('Rotate credential for "Weather Bot"'),
          findsOneWidget,
        );

        await tester.enterText(
          find.byKey(const Key('a2aRotateCredential')),
          'new-bearer-secret',
        );
        await tester.tap(find.byKey(const Key('a2aRotateSubmit')));
        await tester.pumpAndSettle();

        expect(api.rotated, hasLength(1));
        expect(api.rotated.single.peerId, 'a2a_1');
        expect(api.rotated.single.authScheme, A2aAuthScheme.bearer);
        expect(api.rotated.single.credential, 'new-bearer-secret');
        expect(find.text('Auth: Bearer token · ••••new0'), findsOneWidget);

        // Rotate again to None clears credential.
        await _tapVisible(tester, find.text('Rotate credential'));
        await tester.tap(find.byKey(const Key('a2aRotateAuthScheme')));
        await tester.pumpAndSettle();
        await tester.tap(find.text('None').last);
        await tester.pumpAndSettle();
        expect(
          find.textContaining('removes any credential currently stored'),
          findsOneWidget,
        );
        await tester.tap(find.byKey(const Key('a2aRotateSubmit')));
        await tester.pumpAndSettle();

        expect(api.rotated.last.authScheme, A2aAuthScheme.none);
        expect(api.rotated.last.credential, isEmpty);
        expect(find.text('Auth: None'), findsOneWidget);
      },
    );

    testWidgets('shows warning when stored credential is unreadable', (
      tester,
    ) async {
      final api = _A2aApi(
        peers: [
          _peer(
            peerId: 'a2a_1',
            name: 'weather-bot',
            authScheme: A2aAuthScheme.bearer,
            credentialHint: '••••old1',
            credentialUnreadable: true,
          ),
        ],
      );
      await _pumpSection(tester, api);

      expect(
        find.textContaining('Stored credential cannot be read'),
        findsOneWidget,
      );
      expect(find.textContaining('••••old1'), findsNothing);
    });

    testWidgets('removing a peer asks for confirmation first', (tester) async {
      final api = _A2aApi(
        peers: [_peer(peerId: 'a2a_1', name: 'weather-bot')],
      );
      await _pumpSection(tester, api);

      await _tapVisible(tester, find.text('Remove'));
      expect(find.text('Remove "Weather Bot"?'), findsOneWidget);

      await tester.tap(find.text('Cancel'));
      await tester.pumpAndSettle();
      expect(api.deleted, isEmpty);
      expect(find.text('Weather Bot'), findsOneWidget);

      await _tapVisible(tester, find.text('Remove'));
      await tester.tap(find.widgetWithText(TextButton, 'Remove').last);
      await tester.pumpAndSettle();

      expect(api.deleted, ['a2a_1']);
      expect(find.text('No A2A peers registered'), findsOneWidget);
    });

    testWidgets('NoA2aApi returns empty catalog and keeps throwing mutations', (
      tester,
    ) async {
      final api = _NoA2aTestApi();
      final catalog = await api.listA2aPeers();
      expect(catalog.peers, isEmpty);
      expect(catalog.credentialStorageConfigured, isTrue);

      await expectLater(
        () => api.registerA2aPeer(
          name: 'bot',
          baseUrl: 'https://bot.example',
          consentAcknowledged: true,
        ),
        throwsA(
          isA<TuringApiException>().having(
            (e) => e.code,
            'code',
            'a2a_unsupported',
          ),
        ),
      );
    });
  });

  group('A2A surfaces fit a phone', () {
    for (final size in const [Size(320, 640), Size(360, 640), Size(568, 320)]) {
      testWidgets('section fits at ${size.width}x${size.height}', (
        tester,
      ) async {
        final api = _A2aApi(
          credentialStorageConfigured: false,
          peers: [
            _peer(
              peerId: 'a2a_1',
              name: 'long-a2a-peer-name',
              displayName:
                  'A deliberately very long A2A peer display name for phones',
              interfaceUrl:
                  'https://very-long-subdomain.example.com/a2a/v1/interface',
              endpointHost: 'very-long-subdomain.example.com',
              skills: const [
                A2aPeerSkill(id: 's1', name: 'Document Summarization'),
                A2aPeerSkill(id: 's2', name: 'Code Review'),
              ],
              authScheme: A2aAuthScheme.apiKey,
              authHeader: 'X-Very-Long-Auth-Header',
              credentialUnreadable: true,
            ),
          ],
        );
        await _pumpSection(tester, api, size: size);
        expect(tester.takeException(), isNull);
      });

      testWidgets('registration dialog fits at ${size.width}x${size.height}', (
        tester,
      ) async {
        await _pumpSection(tester, _A2aApi(), size: size);
        await _tapVisible(tester, find.text('Add A2A peer'));
        expect(tester.takeException(), isNull);
      });
    }
  });
}

A2aPeer _peer({
  required String peerId,
  required String name,
  String displayName = 'Weather Bot',
  String baseUrl = 'https://weather.example',
  String interfaceUrl = 'https://weather.example/a2a',
  String endpointHost = 'weather.example',
  String description = '',
  String protocolVersion = '1.0',
  List<A2aPeerSkill> skills = const [],
  A2aAuthScheme authScheme = A2aAuthScheme.none,
  String authHeader = '',
  String credentialHint = '',
  bool credentialUnreadable = false,
  bool enabled = false,
  A2aPeerLiveness liveness = A2aPeerLiveness.unknown,
  String statusMessage = '',
}) => A2aPeer(
  peerId: peerId,
  name: name,
  displayName: displayName,
  baseUrl: baseUrl,
  interfaceUrl: interfaceUrl,
  endpointHost: endpointHost,
  description: description,
  protocolVersion: protocolVersion,
  skills: skills,
  authScheme: authScheme,
  authHeader: authHeader,
  credentialHint: credentialHint,
  credentialUnreadable: credentialUnreadable,
  enabled: enabled,
  liveness: liveness,
  statusMessage: statusMessage,
  toolName: 'a2a.$name',
);

Future<void> _tapVisible(WidgetTester tester, Finder target) async {
  await tester.ensureVisible(target);
  await tester.pumpAndSettle();
  await tester.tap(target);
  await tester.pumpAndSettle();
}

Future<void> _pumpSection(
  WidgetTester tester,
  TuringApi api, {
  Size size = const Size(1000, 900),
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(
        body: SingleChildScrollView(
          padding: const EdgeInsets.all(20),
          child: A2aPeersSection(apiClient: api),
        ),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

Future<void> _pumpOnAgentsPage(
  WidgetTester tester,
  TuringApi api, {
  Size size = const Size(1200, 900),
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(
    MaterialApp(
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: Scaffold(body: AgentsPage(apiClient: api)),
    ),
  );
  await tester.pumpAndSettle();
}

class _RegisterCall {
  const _RegisterCall({
    required this.name,
    required this.baseUrl,
    required this.authScheme,
    required this.authHeader,
    required this.credential,
    required this.consentAcknowledged,
  });

  final String name;
  final String baseUrl;
  final A2aAuthScheme authScheme;
  final String authHeader;
  final String credential;
  final bool consentAcknowledged;
}

class _RotateCall {
  const _RotateCall({
    required this.peerId,
    required this.authScheme,
    required this.authHeader,
    required this.credential,
  });

  final String peerId;
  final A2aAuthScheme authScheme;
  final String authHeader;
  final String credential;
}

class _BaseTestApi extends TuringApi
    with
        NoSkillsApi,
        NoIntegrationsApi,
        NoSessionLifecycleApi,
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoTeamApi,
        NoTelemetryApi {
  @override
  Future<List<AgentDescriptor>> listAgents() async => const [
    AgentDescriptor(
      id: 'AGENT_ID_GENERAL_ASSISTANT',
      displayName: 'General Assistant',
    ),
  ];

  @override
  Future<List<ToolDescriptor>> listTools() async => const [];

  @override
  Future<Map<String, dynamic>> createSession({String? title}) async => {
    'sessionId': 'sess_1',
  };

  @override
  Future<List<Session>> listSessions({int limit = 50, String? after}) async =>
      const [];

  @override
  Future<Session> getSession({required String sessionId}) async => Session(
    sessionId: sessionId,
    title: null,
    updatedAt: DateTime.utc(2026, 5, 10),
  );

  @override
  Future<SessionDeletionReceipt> deleteSession({
    required String sessionId,
  }) async => const SessionDeletionReceipt.completed();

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
    String modelProvider = 'ollama',
    String? idempotencyKey,
  }) async => {'runId': 'run_1'};

  @override
  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  }) async => {'approvalId': approvalId, 'status': 'denied'};
}

class _UnsupportedA2aApi extends _BaseTestApi {}

class _NoA2aTestApi extends _BaseTestApi with NoA2aApi {}

class _A2aApi extends _BaseTestApi {
  _A2aApi({
    List<A2aPeer> peers = const [],
    this.credentialStorageConfigured = true,
    this.storageUnconfiguredReason = '',
  }) : peers = [...peers];

  final List<A2aPeer> peers;
  bool credentialStorageConfigured;
  String storageUnconfiguredReason;
  Object? listError;
  Object? registerError;
  A2aPeer? refreshedPeer;

  final List<_RegisterCall> registered = [];
  final List<(String, bool)> enabledCalls = [];
  final List<String> refreshed = [];
  final List<_RotateCall> rotated = [];
  final List<String> deleted = [];
  int _nextId = 10;

  @override
  Future<A2aPeersCatalog> listA2aPeers() async {
    final error = listError;
    if (error != null) throw error;
    return A2aPeersCatalog(
      peers: List.unmodifiable(peers),
      credentialStorageConfigured: credentialStorageConfigured,
      storageUnconfiguredReason: storageUnconfiguredReason,
    );
  }

  @override
  Future<A2aPeer> registerA2aPeer({
    required String name,
    required String baseUrl,
    A2aAuthScheme authScheme = A2aAuthScheme.none,
    String authHeader = '',
    String credential = '',
    required bool consentAcknowledged,
  }) async {
    final error = registerError;
    if (error != null) throw error;
    registered.add(
      _RegisterCall(
        name: name,
        baseUrl: baseUrl,
        authScheme: authScheme,
        authHeader: authHeader,
        credential: credential,
        consentAcknowledged: consentAcknowledged,
      ),
    );
    final host = Uri.tryParse(baseUrl)?.host ?? baseUrl;
    final peer = A2aPeer(
      peerId: 'a2a_${_nextId++}',
      name: name,
      displayName: name,
      baseUrl: baseUrl,
      interfaceUrl: baseUrl,
      endpointHost: host,
      protocolVersion: '1.0',
      authScheme: authScheme,
      authHeader: authHeader,
      credentialHint: credential.isEmpty ? '' : '••••new0',
      enabled: false,
      liveness: A2aPeerLiveness.up,
      toolName: 'a2a.$name',
    );
    peers.add(peer);
    return peer;
  }

  @override
  Future<A2aPeer> setA2aPeerEnabled({
    required String peerId,
    required bool enabled,
  }) async {
    enabledCalls.add((peerId, enabled));
    final index = peers.indexWhere((p) => p.peerId == peerId);
    final current = peers[index];
    final updated = _copyPeer(current, enabled: enabled);
    peers[index] = updated;
    return updated;
  }

  @override
  Future<A2aPeer> refreshA2aPeerCard({required String peerId}) async {
    refreshed.add(peerId);
    final index = peers.indexWhere((p) => p.peerId == peerId);
    final updated = refreshedPeer ?? peers[index];
    peers[index] = updated;
    return updated;
  }

  @override
  Future<A2aPeer> rotateA2aPeerCredential({
    required String peerId,
    required A2aAuthScheme authScheme,
    String authHeader = '',
    String credential = '',
  }) async {
    rotated.add(
      _RotateCall(
        peerId: peerId,
        authScheme: authScheme,
        authHeader: authHeader,
        credential: credential,
      ),
    );
    final index = peers.indexWhere((p) => p.peerId == peerId);
    final current = peers[index];
    final updated = _copyPeer(
      current,
      authScheme: authScheme,
      authHeader: authHeader,
      credentialHint: authScheme == A2aAuthScheme.none ? '' : '••••new0',
      credentialUnreadable: false,
    );
    peers[index] = updated;
    return updated;
  }

  @override
  Future<void> deleteA2aPeer({required String peerId}) async {
    deleted.add(peerId);
    peers.removeWhere((p) => p.peerId == peerId);
  }

  static A2aPeer _copyPeer(
    A2aPeer p, {
    bool? enabled,
    A2aAuthScheme? authScheme,
    String? authHeader,
    String? credentialHint,
    bool? credentialUnreadable,
  }) => A2aPeer(
    peerId: p.peerId,
    name: p.name,
    displayName: p.displayName,
    baseUrl: p.baseUrl,
    interfaceUrl: p.interfaceUrl,
    endpointHost: p.endpointHost,
    description: p.description,
    version: p.version,
    protocolVersion: p.protocolVersion,
    cardSha256: p.cardSha256,
    skills: p.skills,
    authScheme: authScheme ?? p.authScheme,
    authHeader: authHeader ?? p.authHeader,
    credentialHint: credentialHint ?? p.credentialHint,
    credentialUnreadable: credentialUnreadable ?? p.credentialUnreadable,
    enabled: enabled ?? p.enabled,
    liveness: p.liveness,
    statusMessage: p.statusMessage,
    toolName: p.toolName,
    toolPolicy: p.toolPolicy,
    lastCheckedAt: p.lastCheckedAt,
    createdAt: p.createdAt,
    updatedAt: p.updatedAt,
  );
}
