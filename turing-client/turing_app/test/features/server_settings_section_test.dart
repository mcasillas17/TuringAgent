import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/settings/server_settings_section.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
import 'package:turing_flutter_app/models/server_settings.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_deletion.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/networking/api_client.dart';

import '../support/no_automations_api.dart';
import '../support/no_external_agents_api.dart';
import '../support/no_integrations_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_telemetry_api.dart';

void main() {
  testWidgets(
    'saves approvals group with CAS revision and preserves draft on stale conflict',
    (tester) async {
      final api = _SettingsApi();
      await tester.pumpWidget(
        MaterialApp(
          theme: ThemeData.dark(),
          home: Scaffold(
            body: SingleChildScrollView(
              child: ServerSettingsSection(apiClient: api),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Server settings'), findsOneWidget);
      expect(find.text('rev 0'), findsWidgets);
      expect(
        find.textContaining('Host-owned settings'),
        findsOneWidget,
      );

      // Edit approval timeout and save.
      await tester.enterText(
        find.byKey(const Key('server-settings-approval-timeout')),
        '90000',
      );
      await tester.tap(find.byKey(const Key('server-settings-save-approvals')));
      await tester.pumpAndSettle();

      expect(api.lastGroup, ServerSettingsGroup.approvals);
      expect(api.lastExpectedRevision, 0);
      expect(find.text('rev 1'), findsOneWidget);
      expect(find.text('Saved and applied live.'), findsOneWidget);

      // Simulate stale conflict on next save: draft must be preserved untouched.
      api.forceStale = true;
      await tester.enterText(
        find.byKey(const Key('server-settings-approval-timeout')),
        '120000',
      );
      await tester.tap(find.byKey(const Key('server-settings-save-approvals')));
      await tester.pumpAndSettle();

      expect(find.textContaining('Your draft was preserved.'), findsOneWidget);
      final field = tester.widget<TextField>(
        find.byKey(const Key('server-settings-approval-timeout')),
      );
      expect(field.controller?.text, '120000');

      // Issue 2: Save stays disabled while a conflict is active so pressing
      // Save again can never overwrite the unseen newer value.
      final saveApprovalsBtn = tester.widget<FilledButton>(
        find.byKey(const Key('server-settings-save-approvals')),
      );
      expect(saveApprovalsBtn.onPressed, isNull);

      // Clicking "Reload server values" explicitly adopts server state.
      await tester.tap(find.text('Reload server values'));
      await tester.pumpAndSettle();
      expect(field.controller?.text, '77000');
      expect(find.text('rev 2'), findsOneWidget);
    },
  );

  testWidgets(
    'saving one group does not silently advance another untouched group draft revision (F22)',
    (tester) async {
      final api = _SettingsApi()..bumpDelegationOnApprovalsSave = true;
      await tester.pumpWidget(
        MaterialApp(
          theme: ThemeData.dark(),
          home: Scaffold(
            body: SingleChildScrollView(
              child: ServerSettingsSection(apiClient: api),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      // Save approvals; server returns snapshot where delegation moved to rev 5.
      await tester.enterText(
        find.byKey(const Key('server-settings-approval-timeout')),
        '50000',
      );
      await tester.tap(find.byKey(const Key('server-settings-save-approvals')));
      await tester.pumpAndSettle();

      // Saving delegation MUST still send base revision 0 (the revision its
      // draft was composed against), never silently adopting rev 5!
      await tester.tap(
        find.byKey(const Key('server-settings-save-delegation')),
      );
      await tester.pumpAndSettle();

      expect(api.lastGroup, ServerSettingsGroup.delegation);
      expect(api.lastExpectedRevision, 0);
    },
  );
}

class _SettingsApi extends TuringApi
    with
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoIntegrationsApi,
        NoSessionLifecycleApi,
        NoSkillsApi,
        NoTelemetryApi {
  ServerSettingsSnapshot snapshot = const ServerSettingsSnapshot(
    delegation: DelegationServerSettings(
      agentTeamEnabled: false,
      maxDelegationsPerRun: 3,
      delegationResultMaxBytes: 8192,
      revision: 0,
    ),
    approvals: ApprovalsServerSettings(approvalTimeoutMs: 65000, revision: 0),
    streaming: StreamingServerSettings(
      deltaFlushIntervalMs: 50,
      deltaFlushMaxBytes: 4096,
      revision: 0,
    ),
    queue: QueueServerSettings(
      queueMaxWaitMs: 43200000,
      queueNoWorkerTimeoutMs: 900000,
      queueTimeoutPolicy: 'fail',
      jobMaxAttempts: 3,
      revision: 0,
    ),
    hostOwnedCategories: ['Secrets and API keys (.env)'],
    jobReaperEnabled: true,
  );

  ServerSettingsGroup? lastGroup;
  int? lastExpectedRevision;
  bool forceStale = false;
  bool bumpDelegationOnApprovalsSave = false;

  @override
  Future<ServerSettingsSnapshot> getServerSettings() async => snapshot;

  @override
  Future<ServerSettingsUpdateResult> updateServerSettingsGroup({
    required ServerSettingsGroup group,
    required int expectedRevision,
    Map<String, int> dependencyRevisions = const {},
    DelegationServerSettings? delegation,
    ApprovalsServerSettings? approvals,
    StreamingServerSettings? streaming,
    QueueServerSettings? queue,
    RetentionServerSettings? retention,
  }) async {
    lastGroup = group;
    lastExpectedRevision = expectedRevision;
    if (forceStale) {
      snapshot = ServerSettingsSnapshot(
        delegation: snapshot.delegation,
        approvals: const ApprovalsServerSettings(
          approvalTimeoutMs: 77000,
          revision: 2,
        ),
        streaming: snapshot.streaming,
        queue: snapshot.queue,
        retention: snapshot.retention,
        retentionSummary: snapshot.retentionSummary,
        hostOwnedCategories: snapshot.hostOwnedCategories,
        jobReaperEnabled: snapshot.jobReaperEnabled,
      );
      return ServerSettingsUpdateResult(
        snapshot: snapshot,
        stale: true,
        changed: false,
        appliedLive: false,
        applyMessage: 'Settings changed elsewhere.',
      );
    }
    if (group == ServerSettingsGroup.retention && retention != null) {
      snapshot = ServerSettingsSnapshot(
        delegation: snapshot.delegation,
        approvals: snapshot.approvals,
        streaming: snapshot.streaming,
        queue: snapshot.queue,
        retention: RetentionServerSettings(
          eventsDays: retention.eventsDays,
          auditDays: retention.auditDays,
          toolResultsDays: retention.toolResultsDays,
          rejectedCandidatesDays: retention.rejectedCandidatesDays,
          channelEnvelopesDays: retention.channelEnvelopesDays,
          trashDays: retention.trashDays,
          batchLimit: retention.batchLimit,
          revision: expectedRevision + 1,
        ),
        retentionSummary: snapshot.retentionSummary,
        hostOwnedCategories: snapshot.hostOwnedCategories,
        jobReaperEnabled: snapshot.jobReaperEnabled,
      );
    }
    if (group == ServerSettingsGroup.approvals && approvals != null) {
      snapshot = ServerSettingsSnapshot(
        delegation: bumpDelegationOnApprovalsSave
            ? const DelegationServerSettings(
                agentTeamEnabled: true,
                maxDelegationsPerRun: 3,
                delegationResultMaxBytes: 8192,
                revision: 5,
              )
            : snapshot.delegation,
        approvals: ApprovalsServerSettings(
          approvalTimeoutMs: approvals.approvalTimeoutMs,
          revision: expectedRevision + 1,
        ),
        streaming: snapshot.streaming,
        queue: snapshot.queue,
        hostOwnedCategories: snapshot.hostOwnedCategories,
        jobReaperEnabled: snapshot.jobReaperEnabled,
      );
    }
    return ServerSettingsUpdateResult(
      snapshot: snapshot,
      stale: false,
      changed: true,
      appliedLive: true,
      applyMessage: 'Saved and applied live.',
    );
  }

  @override
  Future<Map<String, dynamic>> createSession({String? title}) async => {};

  @override
  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  }) async => {};

  @override
  Future<List<AgentDescriptor>> listAgents() async => const [];

  @override
  Future<TuringEventPage> listEvents({
    required String sessionId,
    int? after,
    int limit = 500,
  }) async => const TuringEventPage(events: [], latestSequence: 0);

  @override
  Future<List<Message>> listMessages({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async => const [];

  @override
  Future<List<ToolDescriptor>> listTools() async => const [];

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
  }) async => {};

  @override
  Future<SessionDeletionReceipt> deleteSession({
    required String sessionId,
  }) async => SessionDeletionReceipt(
    sessionId: sessionId,
    state: SessionDeletionState.completed,
    retryable: false,
  );

  @override
  Future<List<Session>> listSessions({int limit = 50, String? after}) async =>
      const [];

  @override
  Future<Session> getSession({required String sessionId}) async =>
      Session(sessionId: sessionId, title: '', updatedAt: DateTime(2026));
}
