import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/approvals/approval_card.dart';
import 'package:turing_flutter_app/features/chat/approval_outcome_row.dart';
import 'package:turing_flutter_app/features/chat/chat_screen.dart';
import 'package:turing_flutter_app/features/chat/run_cancelled_card.dart';
import 'package:turing_flutter_app/features/chat/run_failure_card.dart';
import 'package:turing_flutter_app/features/chat/run_notice_card.dart';
import 'package:turing_flutter_app/features/chat/tool_call_card.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/memory.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/model_provider.dart';
import 'package:turing_flutter_app/models/run_lifecycle.dart';
import 'package:turing_flutter_app/models/run_state.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_deletion.dart';
import 'package:turing_flutter_app/models/session_page.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/event_source.dart';

import '../support/no_a2a_api.dart';
import '../support/no_audit_api.dart';
import '../support/no_automations_api.dart';
import '../support/no_external_agents_api.dart';
import '../support/no_inbound_mcp_api.dart';
import '../support/no_integrations_api.dart';
import '../support/no_mcp_registry_api.dart';
import '../support/no_memory_api.dart';
import '../support/no_remote_egress_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_team_api.dart';
import '../support/no_telemetry_api.dart';
import '../support/no_webhook_api.dart';

final _ts = DateTime.utc(2026, 12, 31, 12, 0, 0);

RunState _state({
  required String runId,
  required String userMessageId,
  required String assistantMessageId,
  required RunLifecycle lifecycle,
  RunOutcomeReason reason = RunOutcomeReason.none,
  int version = 2,
  bool hasContent = false,
}) => RunState(
  runId: runId,
  userMessageId: userMessageId,
  assistantMessageId: assistantMessageId,
  lifecycle: lifecycle,
  outcomeReason: reason,
  stateVersion: version,
  stateUpdatedAt: _ts,
  finishedAt:
      (lifecycle == RunLifecycle.completed ||
          lifecycle == RunLifecycle.failed ||
          lifecycle == RunLifecycle.cancelled)
      ? _ts
      : null,
  hasDisplayableContent: hasContent,
);

TuringEvent _evt({
  required int sequence,
  required String type,
  String? runId,
  Map<String, dynamic> payload = const {},
  RunState? runState,
}) => TuringEvent(
  eventId: 'evt_$sequence',
  sessionId: 'sess_1',
  runId: runId,
  traceId: 'trace_1',
  sequence: sequence,
  type: type,
  createdAt: _ts,
  payload: payload,
  runState: runState,
);

class _InterleavingApi extends TuringApi
    with
        NoA2aApi,
        NoAuditApi,
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoInboundMcpApi,
        NoIntegrationsApi,
        NoMcpRegistryApi,
        NoMemoryApi,
        NoRemoteEgressApi,
        NoSessionLifecycleApi,
        NoSkillsApi,
        NoTeamApi,
        NoTelemetryApi,
        NoWebhookApi {
  MessagePage newestPage = const MessagePage(messages: []);
  final Map<String, MessagePage> pagesBefore = {};
  List<TuringEvent> persistedEvents = const [];
  int latestEventSequence = 0;
  final List<String?> requestedBeforeIds = [];

  @override
  Future<MessagePage> listMessagePage({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async {
    requestedBeforeIds.add(before);
    if (before != null) {
      return pagesBefore[before] ?? const MessagePage(messages: []);
    }
    return newestPage;
  }

  @override
  Future<List<Message>> listMessages({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async =>
      (await listMessagePage(
        sessionId: sessionId,
        limit: limit,
        before: before,
      )).messages;

  @override
  Future<TuringEventPage> listEvents({
    required String sessionId,
    int? after,
    int limit = 500,
  }) async => TuringEventPage(
    events: persistedEvents,
    latestSequence: latestEventSequence,
  );

  @override
  Future<Map<String, dynamic>> createSession({String? title}) async => {};

  @override
  Future<SessionPage> listSessionPage({
    int limit = 50,
    String? cursor,
    SessionListFilter filter = SessionListFilter.active,
  }) async => const SessionPage(sessions: []);

  @override
  Future<List<Session>> listSessions({int limit = 50, String? after}) async =>
      const [];

  @override
  Future<Session> getSession({required String sessionId}) async => Session(
    sessionId: sessionId,
    title: 'Test',
    updatedAt: _ts,
    status: SessionStatus.active,
  );

  @override
  Future<SessionDeletionReceipt> deleteSession({
    required String sessionId,
  }) async => throw UnimplementedError();

  @override
  Future<MessageDeletionResult> deleteMessage({
    required String sessionId,
    required String messageId,
  }) async => MessageDeletionResult(
    sessionId: sessionId,
    messageId: messageId,
    deletedMessageIds: [messageId],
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
  }) async => {'runId': 'run_send'};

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

class _FakeStreamSource implements TuringEventSource {
  _FakeStreamSource(this.stream);

  final Stream<TuringEvent> stream;

  @override
  Stream<TuringEvent> connect({required String sessionId, int? lastSequence}) =>
      stream;

  @override
  void close() {}
}

Widget _wrap(Widget child) => MaterialApp(
  localizationsDelegates: AppLocalizations.localizationsDelegates,
  supportedLocales: AppLocalizations.supportedLocales,
  home: child,
);

/// Extracts visible markers in top-to-bottom layout order so live and reopened
/// timelines can be compared deterministically.
List<String> _visibleOrder(WidgetTester tester, List<String> markers) {
  final positioned = <({String label, double dy})>[];
  for (final marker in markers) {
    final finder = find.text(marker);
    expect(
      finder,
      findsOneWidget,
      reason: 'expected marker "$marker" to appear exactly once',
    );
    positioned.add((label: marker, dy: tester.getTopLeft(finder).dy));
  }
  positioned.sort((a, b) => a.dy.compareTo(b.dy));
  return positioned.map((entry) => entry.label).toList(growable: false);
}

void main() {
  testWidgets(
    'multi-tool approval and mid-stream crash fixture reopens to exact live order without duplicates',
    (tester) async {
      // Generous viewport height so every item in the two-turn transcript is
      // laid out simultaneously for strict top-to-bottom coordinate checks.
      tester.view.physicalSize = const Size(1280, 2400);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);

      final turn1Done = _state(
        runId: 'run_1',
        userMessageId: 'msg_u1',
        assistantMessageId: 'msg_a1',
        lifecycle: RunLifecycle.completed,
        version: 4,
        hasContent: true,
      );
      final turn2Failed = _state(
        runId: 'run_2',
        userMessageId: 'msg_u2',
        assistantMessageId: 'msg_a2',
        lifecycle: RunLifecycle.failed,
        reason: RunOutcomeReason.recoveryInterrupted,
        version: 4,
        hasContent: false,
      );

      final liveEvents = <TuringEvent>[
        // Turn 1: pre-tool text -> tool 1 -> mid text -> tool 2 + approval -> notice -> final text
        _evt(
          sequence: 4,
          type: 'message.delta',
          runId: 'run_1',
          payload: {'messageId': 'msg_a1', 'delta': 'Checking the time.'},
        ),
        _evt(
          sequence: 5,
          type: 'tool.call.started',
          runId: 'run_1',
          payload: {
            'toolCallId': 'call_1',
            'toolName': 'system.time',
            'serverName': 'system',
          },
        ),
        _evt(
          sequence: 6,
          type: 'tool.call.completed',
          runId: 'run_1',
          payload: {
            'toolCallId': 'call_1',
            'toolName': 'system.time',
            'serverName': 'system',
          },
        ),
        _evt(
          sequence: 7,
          type: 'message.delta',
          runId: 'run_1',
          payload: {'messageId': 'msg_a1', 'delta': 'Updating note.txt now.'},
        ),
        _evt(
          sequence: 8,
          type: 'tool.call.started',
          runId: 'run_1',
          payload: {
            'toolCallId': 'call_2',
            'toolName': 'files.update',
            'serverName': 'files',
          },
        ),
        _evt(
          sequence: 9,
          type: 'approval.requested',
          runId: 'run_1',
          payload: {
            'approvalId': 'appr_1',
            'toolCallId': 'call_2',
            'toolName': 'files.update',
          },
        ),
        _evt(
          sequence: 10,
          type: 'approval.approved',
          runId: 'run_1',
          payload: {
            'approvalId': 'appr_1',
            'toolCallId': 'call_2',
            'toolName': 'files.update',
          },
        ),
        _evt(
          sequence: 11,
          type: 'approval.consumed',
          runId: 'run_1',
          payload: {
            'approvalId': 'appr_1',
            'toolCallId': 'call_2',
            'toolName': 'files.update',
          },
        ),
        _evt(
          sequence: 12,
          type: 'tool.call.completed',
          runId: 'run_1',
          payload: {
            'toolCallId': 'call_2',
            'toolName': 'files.update',
            'serverName': 'files',
          },
        ),
        _evt(
          sequence: 13,
          type: 'agent.run.step',
          runId: 'run_1',
          payload: {'note': 'Model reached output budget.'},
        ),
        _evt(
          sequence: 14,
          type: 'message.delta',
          runId: 'run_1',
          payload: {'messageId': 'msg_a1', 'delta': 'All done with note.'},
        ),
        _evt(
          sequence: 15,
          type: 'agent.run.completed',
          runId: 'run_1',
          runState: turn1Done,
        ),
        // Turn 2: partial text -> completed tool -> partial text -> crashed tool -> notice -> failed
        _evt(
          sequence: 19,
          type: 'message.delta',
          runId: 'run_2',
          payload: {'messageId': 'msg_a2', 'delta': 'Scanning workspace...'},
        ),
        _evt(
          sequence: 20,
          type: 'tool.call.started',
          runId: 'run_2',
          payload: {
            'toolCallId': 'call_3',
            'toolName': 'files.list',
            'serverName': 'files',
          },
        ),
        _evt(
          sequence: 21,
          type: 'tool.call.completed',
          runId: 'run_2',
          payload: {
            'toolCallId': 'call_3',
            'toolName': 'files.list',
            'serverName': 'files',
          },
        ),
        _evt(
          sequence: 22,
          type: 'message.delta',
          runId: 'run_2',
          payload: {'messageId': 'msg_a2', 'delta': 'Found 3 files, reading...'},
        ),
        _evt(
          sequence: 23,
          type: 'tool.call.started',
          runId: 'run_2',
          payload: {
            'toolCallId': 'call_4',
            'toolName': 'files.read',
            'serverName': 'files',
          },
        ),
        _evt(
          sequence: 24,
          type: 'agent.run.step',
          runId: 'run_2',
          payload: {
            'category': 'recovery_exhausted',
            'attempt': 3,
            'maxAttempts': 3,
            'stateVersion': 3,
          },
        ),
        _evt(
          sequence: 25,
          type: 'tool.call.failed',
          runId: 'run_2',
          payload: {
            'toolCallId': 'call_4',
            'toolName': 'files.read',
            'serverName': 'files',
            'category': 'tool_failure',
          },
        ),
        _evt(
          sequence: 26,
          type: 'agent.run.failed',
          runId: 'run_2',
          runState: turn2Failed,
        ),
      ];

      final expectedMarkers = <String>[
        'Check time and update note.txt',
        'Checking the time.',
        'system.time',
        'Updating note.txt now.',
        'files.update',
        'Approval granted: files.update',
        'Model reached output budget.',
        'All done with note.',
        'Scan workspace and summarize',
        'Scanning workspace...',
        'files.list',
        'Found 3 files, reading...',
        'files.read',
      ];

      // --- Phase 1: Live streaming ---
      final liveStream = StreamController<TuringEvent>(sync: true);
      final liveApi = _InterleavingApi()
        ..newestPage = MessagePage(
          latestEventSequence: 0,
          messages: [
            Message(
              messageId: 'msg_u1',
              role: 'user',
              content: 'Check time and update note.txt',
              sequence: 1,
              eventSequence: 2,
              createdAt: _ts,
            ),
            Message(
              messageId: 'msg_a1',
              runId: 'run_1',
              role: 'assistant',
              content: '',
              sequence: 2,
              eventSequence: 2,
              createdAt: _ts,
              runState: _state(
                runId: 'run_1',
                userMessageId: 'msg_u1',
                assistantMessageId: 'msg_a1',
                lifecycle: RunLifecycle.running,
                version: 2,
              ),
            ),
            Message(
              messageId: 'msg_u2',
              role: 'user',
              content: 'Scan workspace and summarize',
              sequence: 3,
              eventSequence: 17,
              createdAt: _ts,
            ),
            Message(
              messageId: 'msg_a2',
              runId: 'run_2',
              role: 'assistant',
              content: '',
              sequence: 4,
              eventSequence: 17,
              createdAt: _ts,
              runState: _state(
                runId: 'run_2',
                userMessageId: 'msg_u2',
                assistantMessageId: 'msg_a2',
                lifecycle: RunLifecycle.running,
                version: 2,
              ),
            ),
          ],
        );

      await tester.pumpWidget(
        _wrap(
          ChatScreen(
            sessionId: 'sess_1',
            apiClient: liveApi,
            eventSource: _FakeStreamSource(liveStream.stream),
          ),
        ),
      );
      await tester.pump();
      for (final event in liveEvents) {
        liveStream.add(event);
        await tester.pump();
      }

      final liveOrder = _visibleOrder(tester, expectedMarkers);
      expect(liveOrder, expectedMarkers);
      expect(find.byType(ToolCallCard), findsNWidgets(4));
      expect(find.byType(ApprovalOutcomeRow), findsOneWidget);
      expect(find.byType(ApprovalCard), findsNothing);
      expect(find.byType(RunNoticeCard), findsNWidgets(2));
      expect(find.byType(RunFailureCard), findsOneWidget);
      final liveFailureY = tester.getTopLeft(find.byType(RunFailureCard)).dy;
      final liveLastNoticeY = tester
          .getTopLeft(find.byType(RunNoticeCard).last)
          .dy;
      expect(liveFailureY, greaterThan(liveLastNoticeY));

      await tester.pumpWidget(const SizedBox.shrink());
      unawaited(liveStream.close());

      // --- Phase 2: Reopen from durable projection + full event replay ---
      final reopenStream = StreamController<TuringEvent>(sync: true);
      final reopenApi = _InterleavingApi()
        ..persistedEvents = liveEvents
        ..latestEventSequence = 26
        ..newestPage = MessagePage(
          latestEventSequence: 26,
          messages: [
            Message(
              messageId: 'msg_u1',
              role: 'user',
              content: 'Check time and update note.txt',
              sequence: 1,
              eventSequence: 2,
              createdAt: _ts,
            ),
            Message(
              messageId: 'msg_a1',
              runId: 'run_1',
              role: 'assistant',
              content:
                  'Checking the time.Updating note.txt now.All done with note.',
              sequence: 2,
              eventSequence: 2,
              createdAt: _ts,
              runState: turn1Done,
              transcriptItems: const [
                TranscriptItem(
                  kind: TranscriptItemKind.text,
                  eventSequence: 4,
                  text: 'Checking the time.',
                ),
                TranscriptItem(
                  kind: TranscriptItemKind.toolCall,
                  eventSequence: 5,
                  lastEventSequence: 6,
                  toolCallId: 'call_1',
                  toolName: 'system.time',
                  serverName: 'system',
                  toolStatus: TranscriptToolStatus.completed,
                ),
                TranscriptItem(
                  kind: TranscriptItemKind.text,
                  eventSequence: 7,
                  text: 'Updating note.txt now.',
                ),
                TranscriptItem(
                  kind: TranscriptItemKind.toolCall,
                  eventSequence: 8,
                  lastEventSequence: 12,
                  toolCallId: 'call_2',
                  toolName: 'files.update',
                  serverName: 'files',
                  toolStatus: TranscriptToolStatus.completed,
                ),
                TranscriptItem(
                  kind: TranscriptItemKind.approval,
                  eventSequence: 9,
                  lastEventSequence: 11,
                  approvalId: 'appr_1',
                  approvalToolCallId: 'call_2',
                  approvalToolName: 'files.update',
                  approvalStatus: TranscriptApprovalStatus.consumed,
                ),
                TranscriptItem(
                  kind: TranscriptItemKind.runNotice,
                  eventSequence: 13,
                  noticeNote: 'Model reached output budget.',
                ),
                TranscriptItem(
                  kind: TranscriptItemKind.text,
                  eventSequence: 14,
                  text: 'All done with note.',
                ),
              ],
            ),
            Message(
              messageId: 'msg_u2',
              role: 'user',
              content: 'Scan workspace and summarize',
              sequence: 3,
              eventSequence: 17,
              createdAt: _ts,
            ),
            Message(
              messageId: 'msg_a2',
              runId: 'run_2',
              role: 'assistant',
              content: '',
              sequence: 4,
              eventSequence: 17,
              createdAt: _ts,
              runState: turn2Failed,
              transcriptItems: const [
                TranscriptItem(
                  kind: TranscriptItemKind.text,
                  eventSequence: 19,
                  text: 'Scanning workspace...',
                ),
                TranscriptItem(
                  kind: TranscriptItemKind.toolCall,
                  eventSequence: 20,
                  lastEventSequence: 21,
                  toolCallId: 'call_3',
                  toolName: 'files.list',
                  serverName: 'files',
                  toolStatus: TranscriptToolStatus.completed,
                ),
                TranscriptItem(
                  kind: TranscriptItemKind.text,
                  eventSequence: 22,
                  text: 'Found 3 files, reading...',
                ),
                TranscriptItem(
                  kind: TranscriptItemKind.toolCall,
                  eventSequence: 23,
                  lastEventSequence: 25,
                  toolCallId: 'call_4',
                  toolName: 'files.read',
                  serverName: 'files',
                  toolStatus: TranscriptToolStatus.failed,
                  toolCategory: 'tool_failure',
                ),
                TranscriptItem(
                  kind: TranscriptItemKind.runNotice,
                  eventSequence: 24,
                  noticeCategory: 'recovery_exhausted',
                  noticeAttempt: 3,
                  noticeMaxAttempts: 3,
                  noticeStateVersion: 3,
                ),
              ],
            ),
          ],
        );

      await tester.pumpWidget(
        _wrap(
          ChatScreen(
            sessionId: 'sess_1',
            apiClient: reopenApi,
            eventSource: _FakeStreamSource(reopenStream.stream),
          ),
        ),
      );
      await tester.pump();

      // Replay the full persisted log from sequence 1..26.
      for (final event in liveEvents) {
        reopenStream.add(event);
        await tester.pump();
      }

      final reopenedOrder = _visibleOrder(tester, expectedMarkers);
      expect(
        reopenedOrder,
        liveOrder,
        reason: 'reopened timeline must match live visible order exactly',
      );
      expect(find.byType(ToolCallCard), findsNWidgets(4));
      expect(find.byType(ApprovalOutcomeRow), findsOneWidget);
      expect(find.byType(ApprovalCard), findsNothing);
      expect(find.byType(RunNoticeCard), findsNWidgets(2));
      expect(find.byType(RunFailureCard), findsOneWidget);
      expect(
        tester.getTopLeft(find.byType(RunFailureCard)).dy,
        greaterThan(tester.getTopLeft(find.byType(RunNoticeCard).last).dy),
      );

      await tester.pumpWidget(const SizedBox.shrink());
      unawaited(reopenStream.close());
    },
  );

  testWidgets(
    'approval-pause reopen deduplicates replay and updates reconstructed tool card in place on live resolution',
    (tester) async {
      final stream = StreamController<TuringEvent>(sync: true);
      final waiting = _state(
        runId: 'run_wait',
        userMessageId: 'msg_u1',
        assistantMessageId: 'msg_a1',
        lifecycle: RunLifecycle.waitingApproval,
        version: 3,
      );
      final api = _InterleavingApi()
        ..latestEventSequence = 6
        ..newestPage = MessagePage(
          latestEventSequence: 6,
          messages: [
            Message(
              messageId: 'msg_u1',
              role: 'user',
              content: 'Write report',
              sequence: 1,
              eventSequence: 2,
              createdAt: _ts,
            ),
            Message(
              messageId: 'msg_a1',
              runId: 'run_wait',
              role: 'assistant',
              content: '',
              sequence: 2,
              eventSequence: 2,
              createdAt: _ts,
              runState: waiting,
              transcriptItems: const [
                TranscriptItem(
                  kind: TranscriptItemKind.text,
                  eventSequence: 4,
                  text: 'Preparing write.',
                ),
                TranscriptItem(
                  kind: TranscriptItemKind.toolCall,
                  eventSequence: 5,
                  toolCallId: 'call_write',
                  toolName: 'files.update',
                  serverName: 'files',
                  toolStatus: TranscriptToolStatus.running,
                ),
                TranscriptItem(
                  kind: TranscriptItemKind.approval,
                  eventSequence: 6,
                  approvalId: 'appr_wait',
                  approvalToolCallId: 'call_write',
                  approvalToolName: 'files.update',
                  approvalStatus: TranscriptApprovalStatus.pending,
                ),
              ],
            ),
          ],
        );

      await tester.pumpWidget(
        _wrap(
          ChatScreen(
            sessionId: 'sess_1',
            apiClient: api,
            eventSource: _FakeStreamSource(stream.stream),
          ),
        ),
      );
      await tester.pump();

      // Replayed events <= 6 must not duplicate text, tool card, or approval.
      for (final replayed in [
        _evt(
          sequence: 4,
          type: 'message.delta',
          runId: 'run_wait',
          payload: {'messageId': 'msg_a1', 'delta': 'Preparing write.'},
        ),
        _evt(
          sequence: 5,
          type: 'tool.call.started',
          runId: 'run_wait',
          payload: {
            'toolCallId': 'call_write',
            'toolName': 'files.update',
            'serverName': 'files',
          },
        ),
        _evt(
          sequence: 6,
          type: 'approval.requested',
          runId: 'run_wait',
          runState: waiting,
          payload: {
            'approvalId': 'appr_wait',
            'toolCallId': 'call_write',
            'toolName': 'files.update',
          },
        ),
      ]) {
        stream.add(replayed);
        await tester.pump();
      }

      expect(find.text('Preparing write.'), findsOneWidget);
      expect(find.byType(ToolCallCard), findsOneWidget);
      expect(find.byType(ApprovalCard), findsOneWidget);

      // Live resolution > 6 updates the reconstructed tool card in place and
      // opens a fresh post-tool text segment below the approval outcome.
      stream.add(
        _evt(
          sequence: 7,
          type: 'approval.approved',
          runId: 'run_wait',
          payload: {'approvalId': 'appr_wait', 'toolName': 'files.update'},
        ),
      );
      await tester.pump();
      stream.add(
        _evt(
          sequence: 8,
          type: 'approval.consumed',
          runId: 'run_wait',
          payload: {'approvalId': 'appr_wait', 'toolName': 'files.update'},
        ),
      );
      await tester.pump();
      stream.add(
        _evt(
          sequence: 9,
          type: 'tool.call.completed',
          runId: 'run_wait',
          payload: {
            'toolCallId': 'call_write',
            'toolName': 'files.update',
            'serverName': 'files',
          },
        ),
      );
      await tester.pump();
      stream.add(
        _evt(
          sequence: 10,
          type: 'message.delta',
          runId: 'run_wait',
          payload: {'messageId': 'msg_a1', 'delta': 'Report saved.'},
        ),
      );
      await tester.pump();

      expect(find.byType(ApprovalCard), findsNothing);
      expect(find.byType(ToolCallCard), findsOneWidget);
      expect(find.byIcon(Icons.check_circle_outline), findsOneWidget);
      expect(find.byType(ApprovalOutcomeRow), findsOneWidget);
      expect(
        _visibleOrder(tester, [
          'Write report',
          'Preparing write.',
          'files.update',
          'Approval granted: files.update',
          'Report saved.',
        ]),
        [
          'Write report',
          'Preparing write.',
          'files.update',
          'Approval granted: files.update',
          'Report saved.',
        ],
      );

      await tester.pumpWidget(const SizedBox.shrink());
      unawaited(stream.close());
    },
  );

  testWidgets('cancelled mid-stream run preserves partial text and tool cards on reopen', (
    tester,
  ) async {
    final stream = StreamController<TuringEvent>(sync: true);
    final cancelled = _state(
      runId: 'run_cxl',
      userMessageId: 'msg_u1',
      assistantMessageId: 'msg_a1',
      lifecycle: RunLifecycle.cancelled,
      reason: RunOutcomeReason.userCancelled,
      version: 3,
      hasContent: false,
    );
    final api = _InterleavingApi()
      ..latestEventSequence = 6
      ..newestPage = MessagePage(
        latestEventSequence: 6,
        messages: [
          Message(
            messageId: 'msg_u1',
            role: 'user',
            content: 'Analyze logs',
            sequence: 1,
            eventSequence: 2,
            createdAt: _ts,
          ),
          Message(
            messageId: 'msg_a1',
            runId: 'run_cxl',
            role: 'assistant',
            content: '',
            sequence: 2,
            eventSequence: 2,
            createdAt: _ts,
            runState: cancelled,
            transcriptItems: const [
              TranscriptItem(
                kind: TranscriptItemKind.text,
                eventSequence: 4,
                text: 'Halfway through logs...',
              ),
              TranscriptItem(
                kind: TranscriptItemKind.toolCall,
                eventSequence: 5,
                lastEventSequence: 6,
                toolCallId: 'call_logs',
                toolName: 'files.read',
                serverName: 'files',
                toolStatus: TranscriptToolStatus.completed,
              ),
            ],
          ),
        ],
      );

    await tester.pumpWidget(
      _wrap(
        ChatScreen(
          sessionId: 'sess_1',
          apiClient: api,
          eventSource: _FakeStreamSource(stream.stream),
        ),
      ),
    );
    await tester.pump();

    expect(find.text('Halfway through logs...'), findsOneWidget);
    expect(find.byType(ToolCallCard), findsOneWidget);
    expect(find.byType(RunCancelledCard), findsOneWidget);
    expect(
      tester.getTopLeft(find.byType(RunCancelledCard)).dy,
      greaterThan(tester.getTopLeft(find.byType(ToolCallCard)).dy),
    );

    await tester.pumpWidget(const SizedBox.shrink());
    unawaited(stream.close());
  });

  testWidgets(
    'Load earlier messages reconstructs older interleaved turns without suppressing live traffic',
    (tester) async {
      final stream = StreamController<TuringEvent>(sync: true);

      // Build a full 50-message newest page (25 turns) so Load earlier
      // messages is enabled, with the final turn still streaming live.
      final newestMessages = <Message>[];
      for (var i = 0; i < 24; i++) {
        final seq = 51 + i * 2;
        newestMessages.add(
          Message(
            messageId: 'msg_u_$seq',
            role: 'user',
            content: 'recent question $i',
            sequence: seq,
            eventSequence: 100 + i * 2,
            createdAt: _ts,
          ),
        );
        newestMessages.add(
          Message(
            messageId: 'msg_a_${seq + 1}',
            runId: 'run_recent_$i',
            role: 'assistant',
            content: 'recent answer $i',
            sequence: seq + 1,
            eventSequence: 100 + i * 2,
            createdAt: _ts,
            runState: _state(
              runId: 'run_recent_$i',
              userMessageId: 'msg_u_$seq',
              assistantMessageId: 'msg_a_${seq + 1}',
              lifecycle: RunLifecycle.completed,
              hasContent: true,
            ),
          ),
        );
      }
      newestMessages.addAll([
        Message(
          messageId: 'msg_u_live',
          role: 'user',
          content: 'live question',
          sequence: 99,
          eventSequence: 199,
          createdAt: _ts,
        ),
        Message(
          messageId: 'msg_a_live',
          runId: 'run_live',
          role: 'assistant',
          content: '',
          sequence: 100,
          eventSequence: 199,
          createdAt: _ts,
          runState: _state(
            runId: 'run_live',
            userMessageId: 'msg_u_live',
            assistantMessageId: 'msg_a_live',
            lifecycle: RunLifecycle.running,
          ),
        ),
      ]);

      final olderPage = MessagePage(
        // Deliberately higher than 200 to prove loading an older page never
        // advances the global snapshot watermark past active live events.
        latestEventSequence: 250,
        messages: [
          Message(
            messageId: 'msg_u_old',
            role: 'user',
            content: 'older interleaved question',
            sequence: 1,
            eventSequence: 2,
            createdAt: _ts,
          ),
          Message(
            messageId: 'msg_a_old',
            runId: 'run_old',
            role: 'assistant',
            content: 'old pre old post',
            sequence: 2,
            eventSequence: 2,
            createdAt: _ts,
            runState: _state(
              runId: 'run_old',
              userMessageId: 'msg_u_old',
              assistantMessageId: 'msg_a_old',
              lifecycle: RunLifecycle.completed,
              hasContent: true,
            ),
            transcriptItems: const [
              TranscriptItem(
                kind: TranscriptItemKind.text,
                eventSequence: 4,
                text: 'older pre-tool text',
              ),
              TranscriptItem(
                kind: TranscriptItemKind.toolCall,
                eventSequence: 5,
                lastEventSequence: 6,
                toolCallId: 'call_old_time',
                toolName: 'system.time',
                serverName: 'system',
                toolStatus: TranscriptToolStatus.completed,
              ),
              TranscriptItem(
                kind: TranscriptItemKind.text,
                eventSequence: 7,
                text: 'older post-tool text',
              ),
            ],
          ),
        ],
      );

      final api = _InterleavingApi()
        ..latestEventSequence = 200
        ..newestPage = MessagePage(
          latestEventSequence: 200,
          messages: newestMessages,
        )
        ..pagesBefore['msg_u_51'] = olderPage;

      await tester.pumpWidget(
        _wrap(
          ChatScreen(
            sessionId: 'sess_1',
            apiClient: api,
            eventSource: _FakeStreamSource(stream.stream),
          ),
        ),
      );
      await tester.pump();
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 300));

      // Scroll to the top to reveal Load earlier messages.
      final listFinder = find.byType(ListView);
      final scrollable = tester.widget<ListView>(listFinder).controller!;
      scrollable.jumpTo(0);
      await tester.pump();

      expect(find.byKey(const Key('chat-load-earlier')), findsOneWidget);
      await tester.tap(find.byKey(const Key('chat-load-earlier')));
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 50));

      expect(api.requestedBeforeIds, contains('msg_u_51'));

      // Scroll to top of the prepended older turn and verify its interleaved order.
      scrollable.jumpTo(0);
      await tester.pump();
      expect(
        _visibleOrder(tester, [
          'older interleaved question',
          'older pre-tool text',
          'system.time',
          'older post-tool text',
        ]),
        [
          'older interleaved question',
          'older pre-tool text',
          'system.time',
          'older post-tool text',
        ],
      );

      // A live delta at sequence 201 (< olderPage.latestEventSequence 250)
      // for the active bottom run must still arrive and render.
      stream.add(
        _evt(
          sequence: 201,
          type: 'message.delta',
          runId: 'run_live',
          payload: {'messageId': 'msg_a_live', 'delta': 'fresh live delta'},
        ),
      );
      await tester.pump();
      await tester.pump(const Duration(milliseconds: 300));
      scrollable.jumpTo(scrollable.position.maxScrollExtent);
      await tester.pump();
      expect(find.text('fresh live delta'), findsOneWidget);

      await tester.pumpWidget(const SizedBox.shrink());
      unawaited(stream.close());
    },
  );

  testWidgets(
    'coalesced resync preserves segmented transcript items instead of flattening across tool cards',
    (tester) async {
      final stream = StreamController<TuringEvent>(sync: true);
      final api = _InterleavingApi()
        ..latestEventSequence = 0
        ..newestPage = MessagePage(
          latestEventSequence: 2,
          messages: [
            Message(
              messageId: 'msg_u1',
              role: 'user',
              content: 'check',
              sequence: 1,
              eventSequence: 2,
              createdAt: _ts,
            ),
            Message(
              messageId: 'msg_a1',
              runId: 'run_1',
              role: 'assistant',
              content: '',
              sequence: 2,
              eventSequence: 2,
              createdAt: _ts,
              runState: _state(
                runId: 'run_1',
                userMessageId: 'msg_u1',
                assistantMessageId: 'msg_a1',
                lifecycle: RunLifecycle.running,
                version: 2,
              ),
            ),
          ],
        );

      await tester.pumpWidget(
        _wrap(
          ChatScreen(
            sessionId: 'sess_1',
            apiClient: api,
            eventSource: _FakeStreamSource(stream.stream),
          ),
        ),
      );
      await tester.pump();

      // Stream turn 1 live.
      stream.add(
        _evt(
          sequence: 3,
          type: 'message.delta',
          runId: 'run_1',
          payload: {'messageId': 'msg_a1', 'delta': 'Before tool.'},
        ),
      );
      await tester.pump();
      stream.add(
        _evt(
          sequence: 4,
          type: 'tool.call.started',
          runId: 'run_1',
          payload: {'toolCallId': 'call_1', 'toolName': 'system.time'},
        ),
      );
      await tester.pump();
      stream.add(
        _evt(
          sequence: 5,
          type: 'tool.call.completed',
          runId: 'run_1',
          payload: {'toolCallId': 'call_1', 'toolName': 'system.time'},
        ),
      );
      await tester.pump();
      stream.add(
        _evt(
          sequence: 6,
          type: 'message.delta',
          runId: 'run_1',
          payload: {'messageId': 'msg_a1', 'delta': 'After tool.'},
        ),
      );
      await tester.pump();

      // Prepare resync response with durable transcriptItems and trigger
      // coalesced resync via an unloaded RunState event.
      api.newestPage = MessagePage(
        latestEventSequence: 7,
        messages: [
          Message(
            messageId: 'msg_u1',
            role: 'user',
            content: 'check',
            sequence: 1,
            eventSequence: 2,
            createdAt: _ts,
          ),
          Message(
            messageId: 'msg_a1',
            runId: 'run_1',
            role: 'assistant',
            content: 'Before tool.After tool.',
            sequence: 2,
            eventSequence: 2,
            createdAt: _ts,
            runState: _state(
              runId: 'run_1',
              userMessageId: 'msg_u1',
              assistantMessageId: 'msg_a1',
              lifecycle: RunLifecycle.completed,
              version: 3,
              hasContent: true,
            ),
            transcriptItems: const [
              TranscriptItem(
                kind: TranscriptItemKind.text,
                eventSequence: 3,
                text: 'Before tool.',
              ),
              TranscriptItem(
                kind: TranscriptItemKind.toolCall,
                eventSequence: 4,
                lastEventSequence: 5,
                toolCallId: 'call_1',
                toolName: 'system.time',
                toolStatus: TranscriptToolStatus.completed,
              ),
              TranscriptItem(
                kind: TranscriptItemKind.text,
                eventSequence: 6,
                text: 'After tool.',
              ),
            ],
          ),
        ],
      );
      stream.add(
        _evt(
          sequence: 8,
          type: 'agent.run.queued',
          runId: 'run_unloaded',
          runState: _state(
            runId: 'run_unloaded',
            userMessageId: 'msg_u2',
            assistantMessageId: 'msg_a2',
            lifecycle: RunLifecycle.queued,
            version: 1,
          ),
        ),
      );
      await tester.pump();
      await tester.pump();

      expect(find.byType(ToolCallCard), findsOneWidget);
      expect(
        _visibleOrder(tester, ['check', 'Before tool.', 'system.time', 'After tool.']),
        ['check', 'Before tool.', 'system.time', 'After tool.'],
      );

      await tester.pumpWidget(const SizedBox.shrink());
      unawaited(stream.close());
    },
  );

  testWidgets(
    'resync of a turn starting with a leading egress notice and tool card never duplicates them',
    (tester) async {
      final stream = StreamController<TuringEvent>(sync: true);
      final turnState = _state(
        runId: 'run_cloud',
        userMessageId: 'msg_u1',
        assistantMessageId: 'msg_a1',
        lifecycle: RunLifecycle.completed,
        version: 3,
        hasContent: true,
      );
      final cloudPage = MessagePage(
        latestEventSequence: 8,
        messages: [
          Message(
            messageId: 'msg_u1',
            role: 'user',
            content: 'cloud ask',
            sequence: 1,
            eventSequence: 2,
            createdAt: _ts,
          ),
          Message(
            messageId: 'msg_a1',
            runId: 'run_cloud',
            role: 'assistant',
            content: 'Cloud reply.',
            sequence: 2,
            eventSequence: 2,
            createdAt: _ts,
            runState: turnState,
            transcriptItems: const [
              TranscriptItem(
                kind: TranscriptItemKind.runNotice,
                eventSequence: 3,
                noticeNote: 'Sending to OpenAI',
              ),
              TranscriptItem(
                kind: TranscriptItemKind.toolCall,
                eventSequence: 4,
                lastEventSequence: 5,
                toolCallId: 'call_lead',
                toolName: 'system.time',
                serverName: 'system',
                toolStatus: TranscriptToolStatus.completed,
              ),
              TranscriptItem(
                kind: TranscriptItemKind.text,
                eventSequence: 6,
                text: 'Cloud reply.',
              ),
            ],
          ),
        ],
      );
      final api = _InterleavingApi()
        ..latestEventSequence = 8
        ..newestPage = cloudPage;

      await tester.pumpWidget(
        _wrap(
          ChatScreen(
            sessionId: 'sess_1',
            apiClient: api,
            eventSource: _FakeStreamSource(stream.stream),
          ),
        ),
      );
      await tester.pump();

      // Trigger two successive resyncs via unloaded runs; leading notice and
      // leading tool card must stay singletons in exact order.
      for (var n = 1; n <= 2; n++) {
        stream.add(
          _evt(
            sequence: 8 + n,
            type: 'agent.run.queued',
            runId: 'run_unloaded_$n',
            runState: _state(
              runId: 'run_unloaded_$n',
              userMessageId: 'msg_u_${n + 1}',
              assistantMessageId: 'msg_a_${n + 1}',
              lifecycle: RunLifecycle.queued,
              version: 1,
            ),
          ),
        );
        await tester.pump();
        await tester.pump();
      }

      expect(find.byType(RunNoticeCard), findsOneWidget);
      expect(find.byType(ToolCallCard), findsOneWidget);
      expect(
        _visibleOrder(tester, [
          'cloud ask',
          'Sending to OpenAI',
          'system.time',
          'Cloud reply.',
        ]),
        ['cloud ask', 'Sending to OpenAI', 'system.time', 'Cloud reply.'],
      );

      await tester.pumpWidget(const SizedBox.shrink());
      unawaited(stream.close());
    },
  );

  testWidgets(
    'first-time resync row replaces already-streamed live egress notice and running tool card without duplicates',
    (tester) async {
      final stream = StreamController<TuringEvent>(sync: true);
      final resyncGate = Completer<MessagePage>();
      var callCount = 0;
      final api = _GatedInterleavingApi(
        onListPage: (before) {
          callCount++;
          if (callCount == 1) {
            return Future.value(const MessagePage(messages: []));
          }
          return resyncGate.future;
        },
      );

      await tester.pumpWidget(
        _wrap(
          ChatScreen(
            sessionId: 'sess_1',
            apiClient: api,
            eventSource: _FakeStreamSource(stream.stream),
          ),
        ),
      );
      await tester.pump();

      // Queued event for a brand-new cloud run starts an in-flight resync.
      stream.add(
        _evt(
          sequence: 2,
          type: 'agent.run.queued',
          runId: 'run_new',
          runState: _state(
            runId: 'run_new',
            userMessageId: 'msg_u1',
            assistantMessageId: 'msg_a1',
            lifecycle: RunLifecycle.queued,
            version: 1,
          ),
        ),
      );
      await tester.pump();

      // While resync is still in flight, the egress notice and tool.call.started
      // arrive live on the stream.
      stream.add(
        _evt(
          sequence: 3,
          type: 'agent.run.step',
          runId: 'run_new',
          payload: {'note': 'Sending to OpenAI'},
        ),
      );
      stream.add(
        _evt(
          sequence: 4,
          type: 'tool.call.started',
          runId: 'run_new',
          payload: {
            'toolCallId': 'call_cloud',
            'toolName': 'system.time',
            'serverName': 'system',
          },
        ),
      );
      await tester.pump();
      expect(find.byType(RunNoticeCard), findsOneWidget);
      expect(find.byType(ToolCallCard), findsOneWidget);

      // Resync resolves with the same notice + running tool card in transcriptItems.
      resyncGate.complete(
        MessagePage(
          latestEventSequence: 4,
          messages: [
            Message(
              messageId: 'msg_u1',
              role: 'user',
              content: 'remote ask',
              sequence: 1,
              eventSequence: 2,
              createdAt: _ts,
            ),
            Message(
              messageId: 'msg_a1',
              runId: 'run_new',
              role: 'assistant',
              content: '',
              sequence: 2,
              eventSequence: 2,
              createdAt: _ts,
              runState: _state(
                runId: 'run_new',
                userMessageId: 'msg_u1',
                assistantMessageId: 'msg_a1',
                lifecycle: RunLifecycle.running,
                version: 2,
              ),
              transcriptItems: const [
                TranscriptItem(
                  kind: TranscriptItemKind.runNotice,
                  eventSequence: 3,
                  noticeNote: 'Sending to OpenAI',
                ),
                TranscriptItem(
                  kind: TranscriptItemKind.toolCall,
                  eventSequence: 4,
                  toolCallId: 'call_cloud',
                  toolName: 'system.time',
                  serverName: 'system',
                  toolStatus: TranscriptToolStatus.running,
                ),
              ],
            ),
          ],
        ),
      );
      await tester.pump();
      await tester.pump();

      expect(find.byType(RunNoticeCard), findsOneWidget);
      expect(find.byType(ToolCallCard), findsOneWidget);

      // Live completion must update that single card in place (no orphan spinner).
      stream.add(
        _evt(
          sequence: 5,
          type: 'tool.call.completed',
          runId: 'run_new',
          payload: {
            'toolCallId': 'call_cloud',
            'toolName': 'system.time',
            'serverName': 'system',
          },
        ),
      );
      await tester.pump();
      expect(find.byType(ToolCallCard), findsOneWidget);
      expect(find.byIcon(Icons.check_circle_outline), findsOneWidget);
      expect(find.byType(CircularProgressIndicator), findsNothing);

      await tester.pumpWidget(const SizedBox.shrink());
      unawaited(stream.close());
    },
  );

  testWidgets(
    'stale resync snapshot never overwrites newer live tool cards or deltas',
    (tester) async {
      final stream = StreamController<TuringEvent>(sync: true);
      final api = _InterleavingApi()
        ..latestEventSequence = 2
        ..newestPage = MessagePage(
          latestEventSequence: 2,
          messages: [
            Message(
              messageId: 'msg_u1',
              role: 'user',
              content: 'go',
              sequence: 1,
              eventSequence: 2,
              createdAt: _ts,
            ),
            Message(
              messageId: 'msg_a1',
              runId: 'run_1',
              role: 'assistant',
              content: '',
              sequence: 2,
              eventSequence: 2,
              createdAt: _ts,
              runState: _state(
                runId: 'run_1',
                userMessageId: 'msg_u1',
                assistantMessageId: 'msg_a1',
                lifecycle: RunLifecycle.running,
                version: 2,
              ),
            ),
          ],
        );

      await tester.pumpWidget(
        _wrap(
          ChatScreen(
            sessionId: 'sess_1',
            apiClient: api,
            eventSource: _FakeStreamSource(stream.stream),
          ),
        ),
      );
      await tester.pump();

      stream.add(
        _evt(
          sequence: 3,
          type: 'message.delta',
          runId: 'run_1',
          payload: {'messageId': 'msg_a1', 'delta': 'Step 1.'},
        ),
      );
      stream.add(
        _evt(
          sequence: 4,
          type: 'tool.call.started',
          runId: 'run_1',
          payload: {'toolCallId': 'call_1', 'toolName': 'system.time'},
        ),
      );
      stream.add(
        _evt(
          sequence: 5,
          type: 'message.delta',
          runId: 'run_1',
          payload: {'messageId': 'msg_a1', 'delta': 'Newer live step.'},
        ),
      );
      await tester.pump();

      // Return a STALE resync snapshot (watermark 3 < liveSeq 5).
      api.newestPage = MessagePage(
        latestEventSequence: 3,
        messages: [
          Message(
            messageId: 'msg_u1',
            role: 'user',
            content: 'go',
            sequence: 1,
            eventSequence: 2,
            createdAt: _ts,
          ),
          Message(
            messageId: 'msg_a1',
            runId: 'run_1',
            role: 'assistant',
            content: '',
            sequence: 2,
            eventSequence: 2,
            createdAt: _ts,
            runState: _state(
              runId: 'run_1',
              userMessageId: 'msg_u1',
              assistantMessageId: 'msg_a1',
              lifecycle: RunLifecycle.running,
              version: 2,
            ),
            transcriptItems: const [
              TranscriptItem(
                kind: TranscriptItemKind.text,
                eventSequence: 3,
                text: 'Step 1.',
              ),
            ],
          ),
        ],
      );
      stream.add(
        _evt(
          sequence: 6,
          type: 'agent.run.queued',
          runId: 'run_other',
          runState: _state(
            runId: 'run_other',
            userMessageId: 'msg_u2',
            assistantMessageId: 'msg_a2',
            lifecycle: RunLifecycle.queued,
            version: 1,
          ),
        ),
      );
      await tester.pump();
      await tester.pump();

      expect(find.text('Step 1.'), findsOneWidget);
      expect(find.byType(ToolCallCard), findsOneWidget);
      expect(find.text('Newer live step.'), findsOneWidget);

      await tester.pumpWidget(const SizedBox.shrink());
      unawaited(stream.close());
    },
  );

  testWidgets(
    'denied and expired approvals render distinct ApprovalOutcomeRow labels and DeleteMessage removes interleaved artifacts',
    (tester) async {
      final stream = StreamController<TuringEvent>(sync: true);
      final failed = _state(
        runId: 'run_del',
        userMessageId: 'msg_u1',
        assistantMessageId: 'msg_a1',
        lifecycle: RunLifecycle.failed,
        reason: RunOutcomeReason.policyDenied,
        version: 3,
        hasContent: false,
      );
      final api = _InterleavingApi()
        ..latestEventSequence = 10
        ..newestPage = MessagePage(
          latestEventSequence: 10,
          messages: [
            Message(
              messageId: 'msg_u1',
              role: 'user',
              content: 'modify files',
              sequence: 1,
              eventSequence: 2,
              createdAt: _ts,
            ),
            Message(
              messageId: 'msg_a1',
              runId: 'run_del',
              role: 'assistant',
              content: '',
              sequence: 2,
              eventSequence: 2,
              createdAt: _ts,
              runState: failed,
              transcriptItems: const [
                TranscriptItem(
                  kind: TranscriptItemKind.text,
                  eventSequence: 3,
                  text: 'Attempting edits.',
                ),
                TranscriptItem(
                  kind: TranscriptItemKind.toolCall,
                  eventSequence: 4,
                  lastEventSequence: 6,
                  toolCallId: 'call_deny',
                  toolName: 'files.delete',
                  serverName: 'files',
                  toolStatus: TranscriptToolStatus.denied,
                  toolCategory: 'policy_denied',
                ),
                TranscriptItem(
                  kind: TranscriptItemKind.approval,
                  eventSequence: 5,
                  lastEventSequence: 6,
                  approvalId: 'appr_deny',
                  approvalToolCallId: 'call_deny',
                  approvalToolName: 'files.delete',
                  approvalStatus: TranscriptApprovalStatus.denied,
                ),
                TranscriptItem(
                  kind: TranscriptItemKind.approval,
                  eventSequence: 7,
                  lastEventSequence: 8,
                  approvalId: 'appr_exp',
                  approvalToolCallId: 'call_exp',
                  approvalToolName: 'files.update',
                  approvalStatus: TranscriptApprovalStatus.expired,
                ),
                TranscriptItem(
                  kind: TranscriptItemKind.runNotice,
                  eventSequence: 9,
                  noticeNote: 'Policy blocked edit.',
                ),
              ],
            ),
          ],
        );

      await tester.pumpWidget(
        _wrap(
          ChatScreen(
            sessionId: 'sess_1',
            apiClient: api,
            eventSource: _FakeStreamSource(stream.stream),
          ),
        ),
      );
      await tester.pump();

      expect(find.text('Approval denied: files.delete'), findsOneWidget);
      expect(find.text('Approval expired: files.update'), findsOneWidget);
      expect(find.byType(ToolCallCard), findsOneWidget);
      expect(find.byType(RunNoticeCard), findsOneWidget);
      expect(find.byType(RunFailureCard), findsOneWidget);

      // Delete the turn via the assistant message delete action and verify
      // every associated interleaved entry is removed cleanly.
      final deleteButtons = find.byIcon(Icons.delete_outline);
      expect(deleteButtons, findsAtLeastNWidgets(1));
      await tester.tap(deleteButtons.last);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Delete'));
      await tester.pumpAndSettle();

      expect(find.text('Attempting edits.'), findsNothing);
      expect(find.byType(ToolCallCard), findsNothing);
      expect(find.byType(ApprovalOutcomeRow), findsNothing);
      expect(find.byType(RunNoticeCard), findsNothing);
      expect(find.byType(RunFailureCard), findsNothing);

      await tester.pumpWidget(const SizedBox.shrink());
      unawaited(stream.close());
    },
  );
}

class _GatedInterleavingApi extends _InterleavingApi {
  _GatedInterleavingApi({required this.onListPage});

  final Future<MessagePage> Function(String? before) onListPage;

  @override
  Future<MessagePage> listMessagePage({
    required String sessionId,
    int limit = 50,
    String? before,
  }) => onListPage(before);
}
