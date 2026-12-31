import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/workspace/agents_page.dart';
import 'package:turing_flutter_app/features/workspace/inbound_a2a_section.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/inbound_a2a.dart';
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
import '../support/no_remote_egress_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_team_api.dart';
import '../support/no_telemetry_api.dart';

void main() {
  group('InboundA2aSection', () {
    testWidgets(
      'lists active and revoked peers with scopes, tools, skills, limits, and local Agent Card path',
      (tester) async {
        String? copiedClipboard;
        tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
          SystemChannels.platform,
          (call) async {
            if (call.method == 'Clipboard.setData') {
              copiedClipboard = (call.arguments as Map)['text'] as String?;
            }
            return null;
          },
        );
        addTearDown(
          () => tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
            SystemChannels.platform,
            null,
          ),
        );

        final api = _InboundA2aApi(
          peers: [
            InboundA2aPeer(
              peerId: 'a2a_1',
              name: 'Planner Peer',
              tokenHint: '••••••••7777',
              scopes: const [
                InboundA2aScope.cardRead,
                InboundA2aScope.tasksSubmit,
              ],
              allowedSessionIds: const ['sess_alpha'],
              allowedTools: const ['files/files.read', 'memory/memory.search'],
              allowedSkills: const ['dev/review'],
              maxRequestsPerMinute: 45,
              maxResponseBytes: 8192,
              status: InboundA2aPeerStatus.active,
              lastUsedAt: DateTime.utc(2026, 12, 30, 14, 15, 0),
            ),
            InboundA2aPeer(
              peerId: 'a2a_2',
              name: 'Retired Peer',
              tokenHint: '••••••••0000',
              scopes: const [],
              status: InboundA2aPeerStatus.revoked,
              revokedAt: DateTime.utc(2026, 12, 29, 9, 0, 0),
            ),
          ],
        );

        await _pumpSection(tester, api);

        expect(find.text('Inbound A2A v1.0 peers'), findsOneWidget);
        expect(find.text('/.well-known/agent-card.json'), findsOneWidget);
        await _tapVisible(tester, find.byKey(const Key('inboundA2aCopyCardPath')));
        expect(copiedClipboard, '/.well-known/agent-card.json');
        expect(find.text('Agent Card path copied to clipboard.'), findsOneWidget);

        expect(find.text('Planner Peer'), findsOneWidget);
        expect(find.text('Token: ••••••••7777'), findsOneWidget);
        expect(find.text('45 req/min'), findsOneWidget);
        expect(find.text('Max 8,192 B'), findsOneWidget);
        expect(find.text('Read Agent Card'), findsOneWidget);
        expect(find.text('Submit tasks'), findsOneWidget);
        expect(find.text('Allowed sessions: sess_alpha'), findsOneWidget);
        expect(
          find.text('Allowed tools: files/files.read, memory/memory.search'),
          findsOneWidget,
        );
        expect(find.text('Allowed skills: dev/review'), findsOneWidget);
        expect(find.text('Last used 2026-12-30 14:15:00 UTC'), findsOneWidget);

        expect(find.text('Retired Peer'), findsOneWidget);
        expect(find.text('No scopes granted'), findsOneWidget);
        expect(find.text('Revoked 2026-12-29 09:00:00 UTC'), findsOneWidget);
        expect(find.byKey(const Key('inboundA2aEditPolicy-a2a_2')), findsNothing);
        expect(
          find.byKey(const Key('inboundA2aRotateToken-a2a_2')),
          findsNothing,
        );
        expect(find.byKey(const Key('inboundA2aRevokePeer-a2a_2')), findsNothing);
        expect(
          find.byKey(const Key('inboundA2aDeletePeer-a2a_2')),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'shows empty state, surfaces load errors with retry, and hides cleanly when unsupported on AgentsPage',
      (tester) async {
        final api = _InboundA2aApi();
        await _pumpSection(tester, api);
        expect(find.text('No inbound A2A peers'), findsOneWidget);

        api.listError = const TuringApiException(
          code: 'unavailable',
          message: 'a2a store offline',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundA2aRefreshButton')),
        );
        expect(find.text('Could not load inbound A2A peers'), findsOneWidget);
        expect(find.text('a2a store offline'), findsOneWidget);

        api
          ..listError = null
          ..peers.add(
            InboundA2aPeer(
              peerId: 'a2a_retry',
              name: 'Recovered Peer',
              status: InboundA2aPeerStatus.active,
            ),
          );
        await _tapVisible(tester, find.text('Try again'));
        expect(find.text('Recovered Peer'), findsOneWidget);

        await _pumpOnAgentsPage(tester, _UnsupportedInboundA2aApi());
        expect(find.text('Inbound A2A v1.0 peers'), findsNothing);
        expect(find.text('Could not load inbound A2A peers'), findsNothing);
      },
    );

    testWidgets(
      'creates peer with validation, shows one-time token immediately before reload, and never re-shows it',
      (tester) async {
        String? copiedClipboard;
        tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
          SystemChannels.platform,
          (call) async {
            if (call.method == 'Clipboard.setData') {
              copiedClipboard = (call.arguments as Map)['text'] as String?;
            }
            return null;
          },
        );
        addTearDown(
          () => tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
            SystemChannels.platform,
            null,
          ),
        );

        final api = _InboundA2aApi()..nextCreatedToken = 'ta2a_once_secret_abc';
        await _pumpSection(tester, api);

        await _tapVisible(
          tester,
          find.byKey(const Key('inboundA2aAddPeerButton')),
        );

        // Zero scopes selected by default.
        for (final scope in InboundA2aScope.selectable) {
          final tile = tester.widget<CheckboxListTile>(
            find.byKey(Key('inboundA2aCreateScope-${scope.wireName}')),
          );
          expect(tile.value, isFalse);
        }

        // Empty name refused client-side.
        await _tapVisible(tester, find.byKey(const Key('inboundA2aCreateSubmit')));
        expect(find.text('Enter a peer name.'), findsOneWidget);
        expect(api.createCalls, isEmpty);

        // Forbidden recursive/remote server in allowed_tools refused.
        await tester.enterText(
          find.byKey(const Key('inboundA2aCreateName')),
          'Code Review Bot',
        );
        await tester.enterText(
          find.byKey(const Key('inboundA2aCreateAllowedTools')),
          'a2a/recursive',
        );
        await _tapVisible(tester, find.byKey(const Key('inboundA2aCreateSubmit')));
        expect(
          find.text('Server "a2a" cannot be allowlisted for inbound clients.'),
          findsOneWidget,
        );

        // Traversal skill path refused.
        await tester.enterText(
          find.byKey(const Key('inboundA2aCreateAllowedTools')),
          'files/files.read',
        );
        await tester.enterText(
          find.byKey(const Key('inboundA2aCreateAllowedSkills')),
          '../secrets',
        );
        await _tapVisible(tester, find.byKey(const Key('inboundA2aCreateSubmit')));
        expect(
          find.textContaining('without leading slash'),
          findsOneWidget,
        );

        // Out-of-range rate limit refused.
        await tester.enterText(
          find.byKey(const Key('inboundA2aCreateAllowedSkills')),
          'dev/review',
        );
        await tester.enterText(
          find.byKey(const Key('inboundA2aCreateRateLimit')),
          '999',
        );
        await _tapVisible(tester, find.byKey(const Key('inboundA2aCreateSubmit')));
        expect(
          find.textContaining('between 1 and 600'),
          findsOneWidget,
        );

        // Valid input + gated reload verifies immediate one-time token display.
        final reloadGate = Completer<List<InboundA2aPeer>>();
        api.listGate = reloadGate;

        await _tapVisible(
          tester,
          find.byKey(const Key('inboundA2aCreateScope-card:read')),
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundA2aCreateScope-tasks:submit')),
        );
        await tester.enterText(
          find.byKey(const Key('inboundA2aCreateAllowedSessions')),
          'sess_1, sess_2',
        );
        await tester.enterText(
          find.byKey(const Key('inboundA2aCreateRateLimit')),
          '60',
        );
        await tester.enterText(
          find.byKey(const Key('inboundA2aCreateMaxResponseBytes')),
          '8192',
        );
        await _tapVisible(tester, find.byKey(const Key('inboundA2aCreateSubmit')));

        expect(api.createCalls, hasLength(1));
        final createdCall = api.createCalls.single;
        expect(createdCall.name, 'Code Review Bot');
        expect(createdCall.scopes, [
          InboundA2aScope.cardRead,
          InboundA2aScope.tasksSubmit,
        ]);
        expect(createdCall.allowedSessionIds, ['sess_1', 'sess_2']);
        expect(createdCall.allowedTools, ['files/files.read']);
        expect(createdCall.allowedSkills, ['dev/review']);
        expect(createdCall.maxRequestsPerMinute, 60);
        expect(createdCall.maxResponseBytes, 8192);

        expect(find.text('ta2a_once_secret_abc'), findsOneWidget);
        await tester.tap(find.byKey(const Key('inboundA2aCopyTokenButton')));
        await tester.pumpAndSettle();
        expect(copiedClipboard, 'ta2a_once_secret_abc');

        reloadGate.complete(List.of(api.peers));
        await tester.tap(find.byKey(const Key('inboundA2aOneTimeTokenDone')));
        await tester.pumpAndSettle();
        expect(find.text('ta2a_once_secret_abc'), findsNothing);
        expect(find.text('Code Review Bot'), findsOneWidget);
      },
    );

    testWidgets(
      'updates policy (with unknown-scope warning), rotates token, revokes, deletes, and handles errors',
      (tester) async {
        final api = _InboundA2aApi(
          peers: [
            InboundA2aPeer(
              peerId: 'a2a_1',
              name: 'Ops Peer',
              tokenHint: '••••••••1111',
              scopes: const [InboundA2aScope.cardRead, InboundA2aScope.unknown],
              allowedSessionIds: const ['sess_1'],
              allowedSkills: const ['writing/my notes', 'dev/code, review'],
              maxRequestsPerMinute: 30,
              maxResponseBytes: 4096,
              status: InboundA2aPeerStatus.active,
            ),
          ],
        )..nextRotatedToken = 'ta2a_rotated_secret_999';

        await _pumpSection(tester, api);

        // Edit policy shows unknown-scope warning and preserves skill IDs with
        // interior spaces and commas intact when changing only rate limit.
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundA2aEditPolicy-a2a_1')),
        );
        expect(
          find.byKey(const Key('inboundA2aEditUnknownScopesNotice')),
          findsOneWidget,
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundA2aEditScope-tasks:read')),
        );
        await tester.enterText(
          find.byKey(const Key('inboundA2aEditRateLimit')),
          '120',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundA2aEditPolicySubmit')),
        );
        expect(api.updatePolicyCalls, hasLength(1));
        expect(api.updatePolicyCalls.single.scopes, [
          InboundA2aScope.cardRead,
          InboundA2aScope.tasksRead,
        ]);
        expect(api.updatePolicyCalls.single.allowedSkills, [
          'writing/my notes',
          'dev/code, review',
        ]);
        expect(api.updatePolicyCalls.single.maxRequestsPerMinute, 120);

        // Rotate error stays inside dialog; succeeding rotation shows one-time
        // token then drops it on dismissal.
        api.rotateError = const TuringApiException(
          code: 'unavailable',
          message: 'rotate unavailable',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundA2aRotateToken-a2a_1')),
        );
        await tester.tap(find.byKey(const Key('inboundA2aConfirmRotate')));
        await tester.pumpAndSettle();
        expect(find.text('rotate unavailable'), findsOneWidget);
        api.rotateError = null;
        await tester.tap(find.byKey(const Key('inboundA2aConfirmRotate')));
        await tester.pumpAndSettle();
        expect(find.text('ta2a_rotated_secret_999'), findsOneWidget);
        await tester.tap(find.byKey(const Key('inboundA2aOneTimeTokenDone')));
        await tester.pumpAndSettle();
        expect(find.text('ta2a_rotated_secret_999'), findsNothing);

        // Policy edit error and create error stay in dialogs.
        api.updatePolicyError = const TuringApiException(
          code: 'failed_precondition',
          message: 'policy rejected',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundA2aEditPolicy-a2a_1')),
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundA2aEditPolicySubmit')),
        );
        expect(find.text('policy rejected'), findsOneWidget);
        await tester.tap(find.text('Cancel'));
        await tester.pumpAndSettle();
        api.updatePolicyError = null;

        api.createError = const TuringApiException(
          code: 'invalid_argument',
          message: 'duplicate peer name',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundA2aAddPeerButton')),
        );
        await tester.enterText(
          find.byKey(const Key('inboundA2aCreateName')),
          'Ops Peer',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundA2aCreateSubmit')),
        );
        expect(find.text('duplicate peer name'), findsOneWidget);
        await tester.tap(find.text('Cancel'));
        await tester.pumpAndSettle();
        api.createError = null;

        // Revoke error surfaces SnackBar without locking controls.
        api.revokeError = const TuringApiException(
          code: 'unavailable',
          message: 'revoke failed',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundA2aRevokePeer-a2a_1')),
        );
        await tester.tap(find.byKey(const Key('inboundA2aConfirmRevoke')));
        await tester.pumpAndSettle();
        expect(find.textContaining('revoke failed'), findsOneWidget);

        // Revoke succeeds; delete error shows SnackBar; retry delete succeeds.
        api.revokeError = null;
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundA2aRevokePeer-a2a_1')),
        );
        await tester.tap(find.byKey(const Key('inboundA2aConfirmRevoke')));
        await tester.pumpAndSettle();
        expect(api.revokedPeerIds, ['a2a_1']);

        api.deleteError = const TuringApiException(
          code: 'unavailable',
          message: 'delete failed',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundA2aDeletePeer-a2a_1')),
        );
        await tester.tap(find.byKey(const Key('inboundA2aConfirmDelete')));
        await tester.pumpAndSettle();
        expect(find.textContaining('delete failed'), findsOneWidget);

        api.deleteError = null;
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundA2aDeletePeer-a2a_1')),
        );
        await tester.tap(find.byKey(const Key('inboundA2aConfirmDelete')));
        await tester.pumpAndSettle();
        expect(api.deletedPeerIds, ['a2a_1']);
        expect(find.text('No inbound A2A peers'), findsOneWidget);
      },
    );

    for (final brightness in [Brightness.dark, Brightness.light]) {
      testWidgets('fits narrow 320px viewport cleanly (list + dialog) in $brightness mode', (
        tester,
      ) async {
        final api = _InboundA2aApi(
          peers: [
            InboundA2aPeer(
              peerId: 'a2a_long',
              name: 'Very Long External Agent2Agent Peer Credential Name',
              tokenHint: '••••••••abcd',
              scopes: InboundA2aScope.selectable,
              allowedSessionIds: const ['sess_long_identifier_1234567890'],
              allowedTools: const ['files/files.read', 'memory/memory.search'],
              allowedSkills: const ['engineering/code-review'],
              maxRequestsPerMinute: 120,
              maxResponseBytes: 16384,
              status: InboundA2aPeerStatus.active,
            ),
          ],
        );

        await _pumpSection(
          tester,
          api,
          size: const Size(320, 800),
          brightness: brightness,
        );
        expect(tester.takeException(), isNull);

        await _tapVisible(
          tester,
          find.byKey(const Key('inboundA2aAddPeerButton')),
        );
        expect(find.byKey(const Key('inboundA2aCreateSubmit')), findsOneWidget);
        expect(tester.takeException(), isNull);
        await tester.tap(find.text('Cancel'));
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);
      });
    }
  });
}

Future<void> _tapVisible(WidgetTester tester, Finder finder) async {
  await tester.ensureVisible(finder);
  await tester.pumpAndSettle();
  await tester.tap(finder);
  await tester.pumpAndSettle();
}

Future<void> _pumpSection(
  WidgetTester tester,
  TuringApi api, {
  Size size = const Size(900, 900),
  Brightness brightness = Brightness.dark,
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(
    MaterialApp(
      theme: brightness == Brightness.dark
          ? ThemeData.dark()
          : ThemeData.light(),
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: Scaffold(
        body: SingleChildScrollView(
          padding: const EdgeInsets.all(16),
          child: InboundA2aSection(apiClient: api),
        ),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

Future<void> _pumpOnAgentsPage(WidgetTester tester, TuringApi api) async {
  tester.view.physicalSize = const Size(1000, 900);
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

class _CreatePeerCall {
  const _CreatePeerCall({
    required this.name,
    required this.scopes,
    required this.allowedSessionIds,
    required this.allowedTools,
    required this.allowedSkills,
    required this.maxRequestsPerMinute,
    required this.maxResponseBytes,
  });

  final String name;
  final List<InboundA2aScope> scopes;
  final List<String> allowedSessionIds;
  final List<String> allowedTools;
  final List<String> allowedSkills;
  final int maxRequestsPerMinute;
  final int maxResponseBytes;
}

class _UpdatePeerPolicyCall {
  const _UpdatePeerPolicyCall({
    required this.peerId,
    required this.scopes,
    required this.allowedSessionIds,
    required this.allowedTools,
    required this.allowedSkills,
    required this.maxRequestsPerMinute,
    required this.maxResponseBytes,
  });

  final String peerId;
  final List<InboundA2aScope> scopes;
  final List<String> allowedSessionIds;
  final List<String> allowedTools;
  final List<String> allowedSkills;
  final int maxRequestsPerMinute;
  final int maxResponseBytes;
}

class _UnsupportedInboundA2aApi extends TuringApi
    with
        NoA2aApi,
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoIntegrationsApi,
        NoRemoteEgressApi,
        NoSessionLifecycleApi,
        NoSkillsApi,
        NoTeamApi,
        NoTelemetryApi {
  @override
  Future<List<Session>> listSessions({int limit = 50, String? after}) async =>
      const [];
  @override
  Future<List<AgentDescriptor>> listAgents() async => const [
    AgentDescriptor(id: 'general_assistant', displayName: 'Turing'),
  ];
  @override
  Future<List<ToolDescriptor>> listTools() async => const [];
  @override
  Future<Map<String, dynamic>> createSession({String? title}) async => {};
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
  }) async => {};
  @override
  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  }) async => {};
  @override
  Future<SessionDeletionReceipt> deleteSession({
    required String sessionId,
  }) async => const SessionDeletionReceipt.completed();
  @override
  Future<Session> getSession({required String sessionId}) async =>
      throw UnimplementedError();
}

class _InboundA2aApi extends _UnsupportedInboundA2aApi {
  _InboundA2aApi({List<InboundA2aPeer>? peers})
    : peers = List.of(peers ?? const []);

  final List<InboundA2aPeer> peers;
  Object? listError;
  Object? createError;
  Object? updatePolicyError;
  Object? rotateError;
  Object? revokeError;
  Object? deleteError;
  Completer<List<InboundA2aPeer>>? listGate;
  String nextCreatedToken = 'ta2a_default_created';
  String nextRotatedToken = 'ta2a_default_rotated';
  final List<_CreatePeerCall> createCalls = [];
  final List<_UpdatePeerPolicyCall> updatePolicyCalls = [];
  final List<String> revokedPeerIds = [];
  final List<String> deletedPeerIds = [];

  @override
  Future<List<InboundA2aPeer>> listInboundA2aPeers() async {
    if (listError != null) throw listError!;
    final gate = listGate;
    if (gate != null) {
      listGate = null;
      return gate.future;
    }
    return List.of(peers);
  }

  @override
  Future<InboundA2aPeerSecret> createInboundA2aPeer({
    required String name,
    List<InboundA2aScope> scopes = const [],
    List<String> allowedSessionIds = const [],
    List<String> allowedTools = const [],
    List<String> allowedSkills = const [],
    int maxRequestsPerMinute = 0,
    int maxResponseBytes = 0,
  }) async {
    if (createError != null) throw createError!;
    createCalls.add(
      _CreatePeerCall(
        name: name,
        scopes: List.of(scopes),
        allowedSessionIds: List.of(allowedSessionIds),
        allowedTools: List.of(allowedTools),
        allowedSkills: List.of(allowedSkills),
        maxRequestsPerMinute: maxRequestsPerMinute,
        maxResponseBytes: maxResponseBytes,
      ),
    );
    final peer = InboundA2aPeer(
      peerId: 'a2a_${peers.length + 1}',
      name: name,
      tokenHint: '••••••••new1',
      scopes: scopes,
      allowedSessionIds: allowedSessionIds,
      allowedTools: allowedTools,
      allowedSkills: allowedSkills,
      maxRequestsPerMinute: maxRequestsPerMinute > 0
          ? maxRequestsPerMinute
          : 30,
      maxResponseBytes: maxResponseBytes > 0 ? maxResponseBytes : 4096,
      status: InboundA2aPeerStatus.active,
    );
    peers.add(peer);
    return InboundA2aPeerSecret(peer: peer, bearerToken: nextCreatedToken);
  }

  @override
  Future<InboundA2aPeer> updateInboundA2aPeerPolicy({
    required String peerId,
    required List<InboundA2aScope> scopes,
    List<String> allowedSessionIds = const [],
    List<String> allowedTools = const [],
    List<String> allowedSkills = const [],
    int maxRequestsPerMinute = 0,
    int maxResponseBytes = 0,
  }) async {
    if (updatePolicyError != null) throw updatePolicyError!;
    updatePolicyCalls.add(
      _UpdatePeerPolicyCall(
        peerId: peerId,
        scopes: List.of(scopes),
        allowedSessionIds: List.of(allowedSessionIds),
        allowedTools: List.of(allowedTools),
        allowedSkills: List.of(allowedSkills),
        maxRequestsPerMinute: maxRequestsPerMinute,
        maxResponseBytes: maxResponseBytes,
      ),
    );
    final idx = peers.indexWhere((p) => p.peerId == peerId);
    final existing = peers[idx];
    final updated = InboundA2aPeer(
      peerId: existing.peerId,
      name: existing.name,
      tokenHint: existing.tokenHint,
      scopes: scopes,
      allowedSessionIds: allowedSessionIds,
      allowedTools: allowedTools,
      allowedSkills: allowedSkills,
      maxRequestsPerMinute: maxRequestsPerMinute > 0
          ? maxRequestsPerMinute
          : existing.maxRequestsPerMinute,
      maxResponseBytes: maxResponseBytes > 0
          ? maxResponseBytes
          : existing.maxResponseBytes,
      status: existing.status,
    );
    peers[idx] = updated;
    return updated;
  }

  @override
  Future<InboundA2aPeerSecret> rotateInboundA2aPeerToken({
    required String peerId,
  }) async {
    if (rotateError != null) throw rotateError!;
    final idx = peers.indexWhere((p) => p.peerId == peerId);
    final existing = peers[idx];
    final updated = InboundA2aPeer(
      peerId: existing.peerId,
      name: existing.name,
      tokenHint: '••••••••rot2',
      scopes: existing.scopes,
      allowedSessionIds: existing.allowedSessionIds,
      allowedTools: existing.allowedTools,
      allowedSkills: existing.allowedSkills,
      maxRequestsPerMinute: existing.maxRequestsPerMinute,
      maxResponseBytes: existing.maxResponseBytes,
      status: existing.status,
    );
    peers[idx] = updated;
    return InboundA2aPeerSecret(peer: updated, bearerToken: nextRotatedToken);
  }

  @override
  Future<InboundA2aPeer> revokeInboundA2aPeer({required String peerId}) async {
    if (revokeError != null) throw revokeError!;
    revokedPeerIds.add(peerId);
    final idx = peers.indexWhere((p) => p.peerId == peerId);
    final existing = peers[idx];
    final updated = InboundA2aPeer(
      peerId: existing.peerId,
      name: existing.name,
      tokenHint: existing.tokenHint,
      scopes: existing.scopes,
      status: InboundA2aPeerStatus.revoked,
      revokedAt: DateTime.utc(2026, 12, 31, 0, 0, 0),
    );
    peers[idx] = updated;
    return updated;
  }

  @override
  Future<void> deleteInboundA2aPeer({required String peerId}) async {
    if (deleteError != null) throw deleteError!;
    deletedPeerIds.add(peerId);
    peers.removeWhere((p) => p.peerId == peerId);
  }
}
