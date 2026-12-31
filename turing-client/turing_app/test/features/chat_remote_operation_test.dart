import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/chat/chat_screen.dart';
import 'package:turing_flutter_app/features/chat/remote_egress_dialog.dart';
import 'package:turing_flutter_app/features/chat/remote_operation_card.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/model_provider.dart';
import 'package:turing_flutter_app/models/remote_egress.dart';
import 'package:turing_flutter_app/models/remote_operation.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_deletion.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/event_source.dart';

import '../support/no_automations_api.dart';
import '../support/no_external_agents_api.dart';
import '../support/no_integrations_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_telemetry_api.dart';

Message _msg(
  String id,
  String role,
  String content, {
  String? runId,
  String contentType = 'text',
  required int sequence,
}) => Message(
  messageId: id,
  runId: runId,
  role: role,
  content: content,
  contentType: contentType,
  sequence: sequence,
  createdAt: DateTime.utc(2026, 12, 31, 12, 0, sequence),
);

final _initialTurn = [
  _msg('m_u1', 'user', 'Run the remote build', sequence: 1),
  _msg(
    'm_a1',
    'assistant',
    'Started the remote build asynchronously.',
    runId: 'run_parent',
    sequence: 2,
  ),
];

void main() {
  testWidgets(
    'reopens remote operation card, applies live events, ignores out-of-order stale events, and shows continuation results',
    (tester) async {
      final api = _RemoteOpsApi()
        ..history = List.of(_initialTurn)
        ..operations = [
          const RemoteOperation(
            operationId: 'mcpop_1',
            sessionId: 'sess_1',
            parentRunId: 'run_parent',
            serverId: 'srv_1',
            serverName: 'buildpeer',
            toolName: 'buildpeer.compile',
            endpointHost: 'build.example.com',
            state: 'working',
            summary: 'buildpeer/buildpeer.compile is running remotely',
            statusMessage: 'compiling crate 3/5',
          ),
        ]
        ..latestEventSequence = 10;

      final events = StreamController<TuringEvent>(sync: true);
      await _pump(tester, api, events);

      // Reopened card renders immediately beneath the parent turn's answer.
      expect(find.byType(RemoteOperationCard), findsOneWidget);
      expect(find.text('buildpeer/buildpeer.compile'), findsOneWidget);
      expect(find.text('Working'), findsOneWidget);
      expect(find.text('Remote MCP · build.example.com'), findsOneWidget);
      expect(find.text('Remote status: compiling crate 3/5'), findsOneWidget);

      // Replayed older event at sequence <= watermark is ignored (does not regress to pending).
      events.add(
        TuringEvent(
          eventId: 'ev_old',
          sessionId: 'sess_1',
          runId: 'run_parent',
          traceId: 'trace_1',
          sequence: 5,
          type: 'mcp.operation.started',
          createdAt: DateTime.utc(2026, 12, 31, 12, 0, 5),
          payload: const {
            'operationId': 'mcpop_1',
            'parentRunId': 'run_parent',
            'state': 'pending',
            'summary': 'stale replay',
          },
        ),
      );
      await tester.pump();
      expect(find.text('Working'), findsOneWidget);
      expect(find.text('stale replay'), findsNothing);

      // Live terminal event arrives and server now has join + continuation messages.
      api.history = [
        ..._initialTurn,
        _msg(
          'm_join',
          'system',
          'Results of the 1 remote MCP operation(s) Turing started, in the order they were requested.\n\n## Remote MCP buildpeer/buildpeer.compile (operation mcpop_1): completed\n{"ok":true}',
          contentType: 'delegation_results',
          sequence: 3,
        ),
        _msg(
          'm_cont',
          'assistant',
          'The remote build finished cleanly.',
          runId: 'run_cont',
          sequence: 4,
        ),
      ];
      events.add(
        TuringEvent(
          eventId: 'ev_fin',
          sessionId: 'sess_1',
          runId: 'run_parent',
          traceId: 'trace_1',
          sequence: 12,
          type: 'mcp.operation.finished',
          createdAt: DateTime.utc(2026, 12, 31, 12, 1, 0),
          payload: const {
            'operationId': 'mcpop_1',
            'parentRunId': 'run_parent',
            'serverName': 'buildpeer',
            'toolName': 'buildpeer.compile',
            'state': 'completed',
            'joined': true,
            'continuationRunId': 'run_cont',
            'summary': 'buildpeer/buildpeer.compile completed',
          },
        ),
      );
      await tester.pumpAndSettle();

      // Out-of-order stale working event after completion MUST NOT regress card!
      events.add(
        TuringEvent(
          eventId: 'ev_stale',
          sessionId: 'sess_1',
          runId: 'run_parent',
          traceId: 'trace_1',
          sequence: 13,
          type: 'mcp.operation.updated',
          createdAt: DateTime.utc(2026, 12, 31, 12, 1, 1),
          payload: const {
            'operationId': 'mcpop_1',
            'parentRunId': 'run_parent',
            'state': 'working',
            'summary': 'out of order working',
          },
        ),
      );
      await tester.pump();

      expect(find.text('Completed'), findsOneWidget);
      expect(find.text('out of order working'), findsNothing);
      expect(find.text('Results from remote operations'), findsOneWidget);
      expect(find.text('The remote build finished cleanly.'), findsOneWidget);
      expect(find.byType(RemoteOperationContinuationChip), findsOneWidget);

      await _close(tester, events);
    },
  );

  testWidgets('Cancel button invokes CancelRemoteOperation and renders explicit receipt', (
    tester,
  ) async {
    final api = _RemoteOpsApi()
      ..history = List.of(_initialTurn)
      ..operations = [
        const RemoteOperation(
          operationId: 'mcpop_2',
          sessionId: 'sess_1',
          parentRunId: 'run_parent',
          serverName: 'buildpeer',
          toolName: 'buildpeer.deploy',
          endpointHost: 'build.example.com',
          state: 'working',
          summary: 'buildpeer/buildpeer.deploy is running remotely',
        ),
      ]
      ..cancelResponse = const CancelRemoteOperationReceipt(
        operation: RemoteOperation(
          operationId: 'mcpop_2',
          sessionId: 'sess_1',
          parentRunId: 'run_parent',
          serverName: 'buildpeer',
          toolName: 'buildpeer.deploy',
          endpointHost: 'build.example.com',
          state: 'cancel_requested',
          cancelState: 'acknowledged',
          cancelReceiptSummary:
              'Remote server acknowledged cancellation; awaiting terminal confirmation (remote work may still complete).',
          summary: 'buildpeer/buildpeer.deploy cancellation requested',
        ),
        receiptSummary:
            'Remote server acknowledged cancellation; awaiting terminal confirmation (remote work may still complete).',
      );

    final events = StreamController<TuringEvent>(sync: true);
    await _pump(tester, api, events);

    expect(find.text('Cancel'), findsOneWidget);
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();

    expect(api.cancelledOperationIds, ['mcpop_2']);
    expect(find.text('Cancel requested'), findsOneWidget);
    expect(find.text('Cancellation acknowledged'), findsOneWidget);
    expect(
      find.text(
        'Remote server acknowledged cancellation; awaiting terminal confirmation (remote work may still complete).',
      ),
      findsAtLeastNWidgets(1),
    );
    expect(find.text('Cancel'), findsNothing);

    await _close(tester, events);
  });

  testWidgets('RemoteEgressDialog discloses deferred MCP polling when enabled', (
    tester,
  ) async {
    await tester.pumpWidget(
      MaterialApp(
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: Builder(
          builder: (context) => Scaffold(
            body: ElevatedButton(
              onPressed: () {
                showRemoteEgressDialog(
                  context,
                  RemoteEgressDisclosure(
                    challenge: 'ch_1',
                    provider: localModelProvider,
                    model: 'qwen2.5:7b',
                    endpoint: '',
                    endpointHost: 'vendor.example',
                    dataCategories: const [
                      EgressDataCategory.toolArguments,
                      EgressDataCategory.toolResults,
                    ],
                    expiresAt: DateTime.utc(2027, 1, 1),
                    remoteMcpServers: const [
                      RemoteMcpDestination(
                        serverName: 'vendor',
                        endpoint: 'https://vendor.example/mcp',
                        endpointHost: 'vendor.example',
                      ),
                    ],
                    selectedTools: const ['vendor/vendor.job'],
                    remoteMcpDeferredPolling: true,
                  ),
                );
              },
              child: const Text('Open'),
            ),
          ),
        ),
      ),
    );
    await tester.tap(find.text('Open'));
    await tester.pumpAndSettle();
    expect(find.textContaining('tasks/get'), findsOneWidget);
    expect(find.textContaining('tasks/cancel'), findsOneWidget);
  });

  testWidgets('failed CancelRemoteOperation shows error notice and re-enables Cancel', (
    tester,
  ) async {
    final api = _RemoteOpsApi()
      ..history = List.of(_initialTurn)
      ..operations = [
        const RemoteOperation(
          operationId: 'mcpop_err',
          sessionId: 'sess_1',
          parentRunId: 'run_parent',
          serverName: 'buildpeer',
          toolName: 'buildpeer.deploy',
          state: 'working',
          summary: 'buildpeer/buildpeer.deploy is running remotely',
        ),
      ]
      ..failCancel = true;

    final events = StreamController<TuringEvent>(sync: true);
    await _pump(tester, api, events);

    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();

    expect(
      find.textContaining('Could not cancel buildpeer/buildpeer.deploy'),
      findsOneWidget,
    );
    expect(find.text('Cancel'), findsOneWidget);
    await _close(tester, events);
  });

  testWidgets('rebuilds cards from replayed events when listRemoteOperations fails and shows mixed heading', (
    tester,
  ) async {
    final api = _RemoteOpsApi()
      ..history = [
        ..._initialTurn,
        _msg(
          'm_mixed',
          'system',
          'Results of the 1 delegated task(s) and 1 remote MCP operation(s), in the order they were requested.\n\n## Research: completed\nok',
          contentType: 'delegation_results',
          sequence: 3,
        ),
      ]
      ..failListOperations = true
      ..latestEventSequence = 10;

    final events = StreamController<TuringEvent>(sync: true);
    await _pump(tester, api, events);

    // Replayed event at sequence <= watermark is applied because startup read failed.
    events.add(
      TuringEvent(
        eventId: 'ev_replay_revoked',
        sessionId: 'sess_1',
        runId: 'run_parent',
        traceId: 'trace_1',
        sequence: 8,
        type: 'mcp.operation.updated',
        createdAt: DateTime.utc(2026, 12, 31, 12, 0, 8),
        payload: const {
          'operationId': 'mcpop_rev',
          'parentRunId': 'run_parent',
          'serverName': 'buildpeer',
          'toolName': 'buildpeer.compile',
          'state': 'unknown_outcome',
          'cancelState': 'revoked',
          'cancelReceiptSummary': 'Credentials rotated; remote cancel not sent.',
          'summary': 'buildpeer/buildpeer.compile polling stopped',
        },
      ),
    );
    await tester.pump();

    expect(find.text('Unknown outcome'), findsOneWidget);
    expect(find.text('Cancellation not sent (revoked)'), findsOneWidget);
    expect(find.text('Results from the team & remote operations'), findsOneWidget);
    await _close(tester, events);
  });
}

Future<void> _pump(
  WidgetTester tester,
  _RemoteOpsApi api,
  StreamController<TuringEvent> events,
) async {
  await tester.pumpWidget(
    MaterialApp(
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: ChatScreen(
        sessionId: 'sess_1',
        apiClient: api,
        eventSource: _FakeEventSource(events.stream),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

Future<void> _close(
  WidgetTester tester,
  StreamController<TuringEvent> events,
) async {
  await tester.pumpWidget(const SizedBox.shrink());
  unawaited(events.close());
}

class _FakeEventSource implements TuringEventSource {
  _FakeEventSource(this._stream);
  final Stream<TuringEvent> _stream;

  @override
  Stream<TuringEvent> connect({required String sessionId, int? lastSequence}) =>
      _stream;

  @override
  void close() {}
}

class _RemoteOpsApi extends TuringApi
    with
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoIntegrationsApi,
        NoSessionLifecycleApi,
        NoSkillsApi,
        NoTelemetryApi {
  List<Message> history = const [];
  List<RemoteOperation> operations = const [];
  int latestEventSequence = 0;
  CancelRemoteOperationReceipt? cancelResponse;
  bool failCancel = false;
  bool failListOperations = false;
  final List<String> cancelledOperationIds = [];

  @override
  Future<List<RemoteOperation>> listRemoteOperations({
    required String sessionId,
  }) async {
    if (failListOperations) {
      throw const TuringApiException(
        code: 'mcp_operations_unsupported',
        message: 'unavailable',
      );
    }
    return List.of(operations);
  }

  @override
  Future<CancelRemoteOperationReceipt> cancelRemoteOperation({
    required String operationId,
  }) async {
    cancelledOperationIds.add(operationId);
    if (failCancel) {
      throw const TuringApiException(code: 'unavailable', message: 'offline');
    }
    return cancelResponse!;
  }

  @override
  Future<List<Message>> listMessages({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async => List.of(history);

  @override
  Future<TuringEventPage> listEvents({
    required String sessionId,
    int? after,
    int limit = 500,
  }) async => TuringEventPage(
    events: const [],
    latestSequence: latestEventSequence,
  );

  @override
  Future<List<Session>> listSessions({
    String? after,
    int limit = 50,
  }) async => const [];

  @override
  Future<Map<String, dynamic>> createSession({String? title}) async => {};

  @override
  Future<Session> getSession({required String sessionId}) async => Session(
    sessionId: sessionId,
    title: 'Test',
    updatedAt: DateTime.utc(2026),
  );

  @override
  Future<SessionDeletionReceipt> deleteSession({
    required String sessionId,
  }) async => SessionDeletionReceipt(
    sessionId: sessionId,
    state: SessionDeletionState.completed,
    lifecycleVersion: 1,
    retryable: false,
  );

  @override
  Future<List<SearchHit>> searchMessages({
    required String query,
    int limit = 50,
  }) async => const [];

  @override
  Future<Map<String, dynamic>> sendMessage({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    String? idempotencyKey,
  }) async => {};

  @override
  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  }) async => {};

  @override
  Future<List<ToolDescriptor>> listTools() async => const [];

  @override
  Future<List<AgentDescriptor>> listAgents() async => const [];
}
