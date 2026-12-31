import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/attention/attention_queue.dart';
import 'package:turing_flutter_app/features/attention/needs_you_page.dart';
import 'package:turing_flutter_app/features/workspace/watches_section.dart';
import 'package:turing_flutter_app/l10n/app_localizations_delegates.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/approval.dart';
import 'package:turing_flutter_app/models/attention.dart';
import 'package:turing_flutter_app/models/automation.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_deletion.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/models/watch.dart';
import 'package:turing_flutter_app/networking/api_client.dart';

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

class _FakeWatchApi extends TuringApi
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
  _FakeWatchApi({
    this.attentionRows = const [],
    this.proposal,
    this.watches = const [],
    this.threads = const [],
    this.quietActive = false,
  });

  List<AttentionRow> attentionRows;
  WatchProposal? proposal;
  List<GitHubWatch> watches;
  List<WatchThread> threads;
  bool quietActive;

  int getProposalCalls = 0;
  int acceptProposalCalls = 0;
  String? lastAcceptedRevision;
  String? lastAcceptedAutomation;
  int dismissProposalCalls = 0;
  int resumeWatchCalls = 0;
  int rewatchThreadCalls = 0;
  int detachSessionCalls = 0;
  bool? lastEnabledToggle;

  @override
  Future<List<Session>> listSessions({int limit = 50, String? after}) async =>
      const [];

  @override
  Future<Map<String, dynamic>> createSession({String? title}) =>
      throw UnimplementedError();

  @override
  Future<Session> getSession({required String sessionId}) async =>
      Session(sessionId: sessionId, title: null, updatedAt: DateTime.utc(2026));

  @override
  Future<SessionDeletionReceipt> deleteSession({required String sessionId}) =>
      throw UnimplementedError();

  @override
  Future<List<Message>> listMessages({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async => const [];

  @override
  Future<TuringEventPage> listEvents({
    required String sessionId,
    int? after,
    int limit = 500,
  }) async => const TuringEventPage(events: [], latestSequence: 0);

  @override
  Future<List<SearchHit>> searchMessages({
    required String query,
    int limit = 50,
  }) async => const [];

  @override
  Future<Map<String, dynamic>> sendMessage({
    required String sessionId,
    required String content,
    String modelProvider = 'ollama',
    String? idempotencyKey,
  }) => throw UnimplementedError();

  @override
  Future<ApprovalDetails> getApprovalDetails(
    String approvalId, {
    bool refreshPreview = false,
  }) => throw UnimplementedError();

  @override
  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  }) => throw UnimplementedError();

  @override
  Future<List<ToolDescriptor>> listTools() async => const [];

  @override
  Future<List<AgentDescriptor>> listAgents() async => const [];

  @override
  Future<AttentionPage> listAttention({String? cursor, int limit = 100}) async {
    return AttentionPage(rows: attentionRows);
  }

  @override
  Future<WatchProposal> getWatchProposal({required String threadId}) async {
    getProposalCalls++;
    return proposal!;
  }

  @override
  Future<WatchProposalAcceptResult> acceptWatchProposal({
    required String threadId,
    required String excerptRevision,
    String automationId = '',
  }) async {
    acceptProposalCalls++;
    lastAcceptedRevision = excerptRevision;
    lastAcceptedAutomation = automationId;
    attentionRows = attentionRows
        .where((r) => r.watchThreadId != threadId)
        .toList();
    return const WatchProposalAcceptResult(
      sessionId: 'sess_watch_thread_1',
      runId: 'run_watch_1',
      jobId: 'job_watch_1',
    );
  }

  @override
  Future<void> dismissWatchProposal({required String threadId}) async {
    dismissProposalCalls++;
    attentionRows = attentionRows
        .where((r) => r.watchThreadId != threadId)
        .toList();
  }

  @override
  Future<GitHubWatch> resumeWatch({required String watchId}) async {
    resumeWatchCalls++;
    attentionRows = attentionRows.where((r) => r.watchId != watchId).toList();
    return watches.first;
  }

  @override
  Future<WatchListSnapshot> listWatches() async {
    return WatchListSnapshot(
      watches: watches,
      autoModeAvailable: false,
      quietActive: quietActive,
    );
  }

  @override
  Future<GitHubWatch> setWatchEnabled({
    required String watchId,
    required bool enabled,
  }) async {
    lastEnabledToggle = enabled;
    return watches.first;
  }

  @override
  Future<List<WatchThread>> listWatchThreads({required String watchId}) async {
    return threads;
  }

  @override
  Future<WatchThread> rewatchThread({required String threadId}) async {
    rewatchThreadCalls++;
    threads = threads
        .map(
          (t) => t.threadId == threadId
              ? WatchThread(
                  threadId: t.threadId,
                  watchId: t.watchId,
                  repoId: t.repoId,
                  repository: t.repository,
                  issueNumber: t.issueNumber,
                  sessionId: t.sessionId,
                  proposalStatus: t.proposalStatus,
                  dismissGeneration: t.dismissGeneration,
                )
              : t,
        )
        .toList();
    return threads.first;
  }

  @override
  Future<void> detachWatchThreadSession({required String sessionId}) async {
    detachSessionCalls++;
    threads = threads
        .map(
          (t) => t.sessionId == sessionId
              ? WatchThread(
                  threadId: t.threadId,
                  watchId: t.watchId,
                  repoId: t.repoId,
                  repository: t.repository,
                  issueNumber: t.issueNumber,
                  proposalStatus: t.proposalStatus,
                  dismissedAt: t.dismissedAt,
                  dismissGeneration: t.dismissGeneration,
                )
              : t,
        )
        .toList();
  }
}

Widget _wrap(Widget child) => MaterialApp(
  localizationsDelegates: appLocalizationsDelegates,
  home: Scaffold(body: SingleChildScrollView(child: child)),
);

void main() {
  testWidgets(
    'NeedsYouPage renders suspended watch with Resume (no Dismiss) and lazy-expands proposal for Confirm or Dismiss',
    (tester) async {
      final watch = GitHubWatch(
        watchId: 'watch_1',
        name: 'Turing Repo',
        connectionId: 'conn_1',
        enabled: true,
        mode: WatchMode.observe,
        effectiveMode: WatchMode.observe,
        actorScope: WatchActorScope.listed,
        eventKinds: const ['issue', 'comment'],
        repositories: const [
          WatchRepository(repoId: 777, displayName: 'octo/turing'),
        ],
        listedActors: const [WatchActor(userId: 1, login: 'alice')],
        pollIntervalSeconds: 300,
        maxAdmittedPerHour: 60,
        status: WatchStatus.suspended,
        suspended: true,
        suspendedCause: 'http_401',
      );
      final api = _FakeWatchApi(
        watches: [watch],
        attentionRows: [
          AttentionRow(
            stage: AttentionStage.blocked,
            kind: AttentionSourceKind.watch,
            since: DateTime.utc(2026, 12, 31, 10, 0),
            watchId: 'watch_1',
            watchName: 'Turing Repo',
            cause: 'http_401',
          ),
          AttentionRow(
            stage: AttentionStage.proposal,
            kind: AttentionSourceKind.proposal,
            since: DateTime.utc(2026, 12, 31, 11, 0),
            watchId: 'watch_1',
            watchName: 'Turing Repo',
            watchThreadId: 'wthr_42',
            repository: 'octo/turing',
            issueNumber: 42,
            eventKind: 'issue',
          ),
        ],
        proposal: const WatchProposal(
          threadId: 'wthr_42',
          watchId: 'watch_1',
          watchName: 'Turing Repo',
          repoId: 777,
          repository: 'octo/turing',
          issueNumber: 42,
          eventId: 'wevt_1',
          eventKind: 'issue',
          authorLogin: 'alice',
          excerpt: 'Please investigate the crash on startup.',
          excerptRevision: 'sha256-rev-1',
          matches: [
            WatchProposalMatch(
              automationId: 'auto_triage',
              automationName: 'Triage Rule',
              allowedTools: [
                AutomationTool(serverName: 'files', toolName: 'files.read'),
              ],
              startable: true,
            ),
          ],
        ),
      );
      final queue = AttentionQueue(api: api);
      String? openedSession;
      addTearDown(queue.dispose);

      await tester.pumpWidget(
        _wrap(
          NeedsYouPage(
            queue: queue,
            apiClient: api,
            onOpenSession: (id) => openedSession = id,
            onOpenAutomations: () {},
            onRetryDeletion: (_) async {},
          ),
        ),
      );
      await tester.pumpAndSettle();

      // Opening Needs-you MUST NOT eagerly fetch proposal details!
      expect(api.getProposalCalls, 0);
      expect(find.text('Watch suspended'), findsOneWidget);
      expect(find.text('Turing Repo'), findsOneWidget);
      expect(find.text('Resume'), findsOneWidget);
      expect(find.text('Watch proposal'), findsOneWidget);
      expect(find.text('octo/turing#42'), findsOneWidget);

      // Expand proposal -> fetches preview lazily once, shows plain-text excerpt.
      await tester.tap(find.text('Review'));
      await tester.pumpAndSettle();
      expect(api.getProposalCalls, 1);
      expect(
        find.text('Please investigate the crash on startup.'),
        findsOneWidget,
      );

      // Confirm Start sends exact excerptRevision and opens returned thread session.
      final confirmBtn = find.byKey(const ValueKey('proposal-confirm-start'));
      await tester.ensureVisible(confirmBtn);
      await tester.tap(confirmBtn);
      await tester.pumpAndSettle();
      expect(api.acceptProposalCalls, 1);
      expect(api.lastAcceptedRevision, 'sha256-rev-1');
      expect(api.lastAcceptedAutomation, 'auto_triage');
      expect(openedSession, 'sess_watch_thread_1');

      // Resume suspended watch calls resumeWatch.
      final resumeBtn = find.text('Resume');
      await tester.ensureVisible(resumeBtn);
      await tester.tap(resumeBtn);
      await tester.pumpAndSettle();
      expect(api.resumeWatchCalls, 1);
    },
  );

  testWidgets(
    'WatchesSection displays watches, quiet banner, toggle, and rewatch dismissed thread',
    (tester) async {
      final watch = GitHubWatch(
        watchId: 'watch_2',
        name: 'Docs Watch',
        connectionId: 'conn_1',
        enabled: true,
        mode: WatchMode.observe,
        effectiveMode: WatchMode.observe,
        actorScope: WatchActorScope.listed,
        eventKinds: const ['issue'],
        repositories: const [
          WatchRepository(repoId: 888, displayName: 'octo/docs'),
        ],
        listedActors: const [WatchActor(userId: 2, login: 'bob')],
        pollIntervalSeconds: 300,
        maxAdmittedPerHour: 60,
        status: WatchStatus.paused,
        quietHeld: true,
      );
      final api = _FakeWatchApi(
        watches: [watch],
        quietActive: true,
        threads: [
          WatchThread(
            threadId: 'wthr_dismissed',
            watchId: 'watch_2',
            repoId: 888,
            repository: 'octo/docs',
            issueNumber: 9,
            sessionId: 'sess_thread_9',
            proposalStatus: 'dismissed',
            dismissedAt: DateTime.utc(2026, 12, 30),
            dismissGeneration: 1,
          ),
        ],
      );

      await tester.pumpWidget(_wrap(WatchesSection(apiClient: api)));
      await tester.pumpAndSettle();

      expect(find.text('GitHub watches'), findsOneWidget);
      expect(find.text('Docs Watch'), findsOneWidget);
      expect(find.text('octo/docs (last seen)'), findsOneWidget);
      expect(find.text('Quiet'), findsOneWidget);

      // Open Threads dialog, click "Watch this thread again", and detach via
      // "Treat as normal conversation" confirmation dialog.
      await tester.tap(find.text('Threads'));
      await tester.pumpAndSettle();
      expect(find.text('octo/docs#9'), findsOneWidget);
      await tester.tap(find.text('Watch this thread again'));
      await tester.pumpAndSettle();
      expect(api.rewatchThreadCalls, 1);

      await tester.tap(find.text('Treat as normal conversation'));
      await tester.pumpAndSettle();
      expect(find.text('Treat as normal conversation?'), findsOneWidget);
      await tester.tap(
        find.widgetWithText(FilledButton, 'Treat as normal conversation'),
      );
      await tester.pumpAndSettle();
      expect(api.detachSessionCalls, 1);
    },
  );
}
