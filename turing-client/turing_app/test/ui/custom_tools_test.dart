import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/approvals/approval_card.dart';
import 'package:turing_flutter_app/features/attention/attention_queue.dart';
import 'package:turing_flutter_app/features/attention/needs_you_page.dart';
import 'package:turing_flutter_app/features/workspace/custom_tools_section.dart';
import 'package:turing_flutter_app/l10n/app_localizations_delegates.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/approval.dart';
import 'package:turing_flutter_app/models/attention.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_deletion.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/models/xtool.dart';
import 'package:turing_flutter_app/networking/api_client.dart';

import '../support/no_automations_api.dart';
import '../support/no_external_agents_api.dart';
import '../support/no_integrations_api.dart';
import '../support/no_mcp_registry_api.dart';
import '../support/no_memory_api.dart';
import '../support/no_remote_egress_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_telemetry_api.dart';

void main() {
  const hash1 =
      '1111111111111111111111111111111111111111111111111111111111111111';

  group('CustomToolsSection', () {
    testWidgets('hides cleanly when backend reports xtools_unsupported', (
      tester,
    ) async {
      final api = _UnsupportedXToolsApi();
      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          home: Scaffold(body: CustomToolsSection(apiClient: api)),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('customToolsSection')), findsNothing);
    });

    testWidgets(
      'displays hash, scan findings, diff, and drives approve + enable + delete',
      (tester) async {
        final api = _FakeXToolsApi(
          runtimeEnabled: true,
          candidates: [
            const ToolCandidate(
              candidateId: 'xtc_1',
              name: 'json_fmt',
              displayName: 'JSON Formatter',
              description: 'Pretty-prints JSON from stdin',
              runtime: XToolRuntime.posixSh,
              inputSchemaJson: '{"type":"object","properties":{}}',
              sourceCode: 'cat "\$TURING_XTOOL_INPUT_FILE"\n',
              sourceSha256: hash1,
              declaredEnv: ['FORMAT_MODE=compact'],
              timeoutMs: 5000,
              maxOutputBytes: 4096,
              scanFindings: [
                XToolScanFinding(
                  severity: XToolScanSeverity.warning,
                  code: 'network_invocation',
                  line: 2,
                  message: 'Attempts outbound network tooling.',
                ),
              ],
              status: XToolCandidateStatus.pendingReview,
              enabled: false,
              approvedSourceSha256: '',
              origin: XToolCandidateOrigin.model,
              previousSourceCode: 'echo old\n',
              previousSourceSha256:
                  '0000000000000000000000000000000000000000000000000000000000000000',
              sourceDiff: '--- before\n+++ after\n@@ -1,1 +1,1 @@\n-echo old\n+cat "\$TURING_XTOOL_INPUT_FILE"\n',
            ),
          ],
        );

        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            home: Scaffold(
              body: SingleChildScrollView(
                child: CustomToolsSection(apiClient: api),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.text('Custom Executable Tools'), findsOneWidget);
        expect(find.text('JSON Formatter'), findsOneWidget);
        expect(find.text('xtools.json_fmt'), findsOneWidget);
        expect(find.textContaining('SHA-256: $hash1'), findsOneWidget);
        expect(
          find.textContaining('Static scan diagnostics (1)'),
          findsOneWidget,
        );
        // Enable switch is hidden until approved.
        expect(find.byKey(const Key('xtoolEnableSwitch_xtc_1')), findsNothing);

        // Approve exact SHA-256 revision.
        await tester.tap(find.byKey(const Key('xtoolApproveButton_xtc_1')));
        await tester.pumpAndSettle();
        expect(api.approvedCalls, [(candidateId: 'xtc_1', sha256: hash1)]);
        // Still disabled after approval; Switch is now visible.
        expect(find.byKey(const Key('xtoolEnableSwitch_xtc_1')), findsOneWidget);

        // Explicitly enable using exact SHA-256.
        await tester.tap(find.byKey(const Key('xtoolEnableSwitch_xtc_1')));
        await tester.pumpAndSettle();
        expect(api.enabledCalls, [
          (candidateId: 'xtc_1', enabled: true, sha256: hash1),
        ]);

        // Delete with confirmation.
        await tester.tap(find.byKey(const Key('xtoolDeleteButton_xtc_1')));
        await tester.pumpAndSettle();
        await tester.tap(find.byKey(const Key('xtoolConfirmDeleteButton')));
        await tester.pumpAndSettle();
        expect(api.deletedIds, ['xtc_1']);
        expect(
          find.text('No custom tool candidates staged yet.'),
          findsOneWidget,
        );
      },
    );
  });

  group('ApprovalCard XToolExecutionPreview', () {
    testWidgets('renders source hash, sandbox bounds, and declared inputs', (
      tester,
    ) async {
      ApprovalDetails? approvedDetails;
      final details = ApprovalDetails(
        approvalId: 'appr_xt',
        sessionId: 'sess_1',
        runId: 'run_1',
        toolCallId: 'tc_1',
        toolName: 'xtools.json_fmt',
        serverName: 'xtools',
        argsHash: 'sha256:args',
        previewHash: 'sha256:preview',
        expiresAt: DateTime.now().add(const Duration(minutes: 5)),
        status: 'pending',
        previewState: ApprovalPreviewState.ready,
        argumentsJson: '{"msg":"hi"}',
        canApprove: true,
        canDeny: true,
        xtoolPreview: const XToolExecutionPreview(
          candidateId: 'xtc_1',
          toolName: 'xtools.json_fmt',
          runtime: 'posix_sh',
          sourceSha256: hash1,
          declaredInputsJson: '{"msg":"hi"}',
          timeoutMs: 3000,
          maxOutputBytes: 2048,
          declaredEnv: ['FORMAT_MODE=compact'],
          networkDisabled: false,
          ephemeralWorkspace: true,
        ),
      );

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          home: Scaffold(
            body: ApprovalCard(
              approvalId: 'appr_xt',
              toolName: 'xtools.json_fmt',
              loadDetails: (_) async => details,
              onApprove: (d) => approvedDetails = d,
              onDeny: () {},
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.byKey(const Key('xtoolApprovalPreview')), findsOneWidget);
      expect(find.text('Runtime: posix_sh'), findsOneWidget);
      expect(find.text('Timeout: 3000 ms'), findsOneWidget);
      expect(find.text('Output cap: 2048 B'), findsOneWidget);
      expect(find.text('Shared container network'), findsOneWidget);
      expect(
        find.text('Same-UID subprocess · ephemeral 0700 workspace'),
        findsOneWidget,
      );
      expect(find.text('Source SHA-256: $hash1'), findsOneWidget);
      expect(find.text('{"msg":"hi"}'), findsOneWidget);

      await tester.tap(find.text('Approve'));
      await tester.pump();
      expect(approvedDetails?.approvalId, 'appr_xt');

      // ApprovalDetails blocks approval when xtoolPreview is absent on an xtools call.
      final missingPreview = ApprovalDetails(
        approvalId: 'appr_xt_bad',
        sessionId: 'sess_1',
        runId: 'run_1',
        toolCallId: 'tc_2',
        toolName: 'xtools.json_fmt',
        serverName: 'xtools',
        argsHash: 'sha256:args',
        previewHash: 'sha256:preview',
        expiresAt: DateTime.now().add(const Duration(minutes: 5)),
        status: 'pending',
        previewState: ApprovalPreviewState.unsupported,
        argumentsJson: '{}',
        canApprove: true,
        canDeny: true,
      );
      expect(missingPreview.canApproveAt(DateTime.now()), isFalse);
    });
  });

  group('NeedsYouPage tool candidate review', () {
    testWidgets('expands pending candidate and approves exact SHA-256', (
      tester,
    ) async {
      final api = _FakeXToolsApi(
        runtimeEnabled: true,
        candidates: const [
          ToolCandidate(
            candidateId: 'xtc_9',
            name: 'line_count',
            displayName: 'Line Counter',
            description: 'Counts lines safely',
            runtime: XToolRuntime.posixSh,
            inputSchemaJson: '{"type":"object","properties":{}}',
            sourceCode: 'wc -l\n',
            sourceSha256: hash1,
            declaredEnv: [],
            timeoutMs: 4000,
            maxOutputBytes: 2048,
            scanFindings: [],
            status: XToolCandidateStatus.pendingReview,
            enabled: false,
            approvedSourceSha256: '',
            origin: XToolCandidateOrigin.model,
            sourceDiff: '--- before\n+++ after\n@@ -0,0 +1,1 @@\n+wc -l\n',
          ),
        ],
      );
      final queue = AttentionQueue(api: api);
      addTearDown(queue.dispose);

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          home: Scaffold(
            body: NeedsYouPage(
              queue: queue,
              apiClient: api,
              onOpenSession: (_) {},
              onOpenAutomations: () {},
              onRetryDeletion: (_) async {},
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Custom tool candidate'), findsOneWidget);
      expect(find.text('Line Counter'), findsOneWidget);
      await tester.tap(find.text('Review'));
      await tester.pumpAndSettle();

      expect(
        find.byKey(const Key('needsYouToolCandidateReview_xtc_9')),
        findsOneWidget,
      );
      expect(find.text('Input JSON Schema'), findsOneWidget);
      expect(find.text('Declared env: scrubbed (empty)'), findsOneWidget);
      final approveFinder = find.byKey(
        const Key('needsYouApproveToolCandidate_xtc_9'),
      );
      await tester.ensureVisible(approveFinder);
      await tester.pumpAndSettle();
      await tester.tap(approveFinder);
      await tester.pumpAndSettle();
      expect(api.approvedCalls, [(candidateId: 'xtc_9', sha256: hash1)]);
    });
  });
}

class _UnsupportedXToolsApi extends TuringApi
    with
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoIntegrationsApi,
        NoMcpRegistryApi,
        NoMemoryApi,
        NoRemoteEgressApi,
        NoSessionLifecycleApi,
        NoSkillsApi,
        NoTelemetryApi {
  @override
  Future<List<Session>> listSessions({int limit = 50, String? after}) async =>
      const [];
  @override
  Future<List<AgentDescriptor>> listAgents() async => const [];
  @override
  Future<List<ToolDescriptor>> listTools() async => const [];
  @override
  Future<Map<String, dynamic>> createSession({String? title}) async => {};
  @override
  Future<Session> getSession({required String sessionId}) async => Session(
    sessionId: sessionId,
    title: 'Test',
    updatedAt: DateTime.utc(2026, 12, 31),
  );
  @override
  Future<SessionDeletionReceipt> deleteSession({
    required String sessionId,
  }) async => throw UnimplementedError();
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
}

class _FakeXToolsApi extends _UnsupportedXToolsApi {
  _FakeXToolsApi({
    required this.runtimeEnabled,
    List<ToolCandidate>? candidates,
  }) : candidates = List.of(candidates ?? const []);

  final bool runtimeEnabled;
  final List<ToolCandidate> candidates;
  final List<({String candidateId, String sha256})> approvedCalls = [];
  final List<({String candidateId, bool enabled, String sha256})> enabledCalls =
      [];
  final List<String> deletedIds = [];

  @override
  Future<ToolCandidatesCatalog> listToolCandidates() async =>
      ToolCandidatesCatalog(
        candidates: List.of(candidates),
        runtimeEnabled: runtimeEnabled,
        maxTimeoutMs: 10000,
        maxOutputBytes: 16384,
      );

  @override
  Future<ToolCandidate> getToolCandidate({required String candidateId}) async =>
      candidates.firstWhere((c) => c.candidateId == candidateId);

  @override
  Future<ToolCandidate> approveToolCandidate({
    required String candidateId,
    required String sourceSha256,
  }) async {
    approvedCalls.add((candidateId: candidateId, sha256: sourceSha256));
    final idx = candidates.indexWhere((c) => c.candidateId == candidateId);
    final old = candidates[idx];
    final next = ToolCandidate(
      candidateId: old.candidateId,
      name: old.name,
      displayName: old.displayName,
      description: old.description,
      runtime: old.runtime,
      inputSchemaJson: old.inputSchemaJson,
      sourceCode: old.sourceCode,
      sourceSha256: old.sourceSha256,
      declaredEnv: old.declaredEnv,
      timeoutMs: old.timeoutMs,
      maxOutputBytes: old.maxOutputBytes,
      scanFindings: old.scanFindings,
      status: XToolCandidateStatus.approved,
      enabled: false,
      approvedSourceSha256: old.sourceSha256,
      origin: old.origin,
      sourceDiff: old.sourceDiff,
    );
    candidates[idx] = next;
    return next;
  }

  @override
  Future<ToolCandidate> setToolCandidateEnabled({
    required String candidateId,
    required bool enabled,
    String sourceSha256 = '',
  }) async {
    enabledCalls.add((
      candidateId: candidateId,
      enabled: enabled,
      sha256: sourceSha256,
    ));
    final idx = candidates.indexWhere((c) => c.candidateId == candidateId);
    final old = candidates[idx];
    final next = ToolCandidate(
      candidateId: old.candidateId,
      name: old.name,
      displayName: old.displayName,
      description: old.description,
      runtime: old.runtime,
      inputSchemaJson: old.inputSchemaJson,
      sourceCode: old.sourceCode,
      sourceSha256: old.sourceSha256,
      declaredEnv: old.declaredEnv,
      timeoutMs: old.timeoutMs,
      maxOutputBytes: old.maxOutputBytes,
      scanFindings: old.scanFindings,
      status: old.status,
      enabled: enabled,
      approvedSourceSha256: old.approvedSourceSha256,
      origin: old.origin,
      sourceDiff: old.sourceDiff,
    );
    candidates[idx] = next;
    return next;
  }

  @override
  Future<void> deleteToolCandidate({required String candidateId}) async {
    deletedIds.add(candidateId);
    candidates.removeWhere((c) => c.candidateId == candidateId);
  }

  @override
  Future<AttentionPage> listAttention({String? cursor, int limit = 100}) async {
    return AttentionPage(
      rows: [
        for (final c in candidates)
          if (c.status == XToolCandidateStatus.pendingReview)
            AttentionRow(
              stage: AttentionStage.proposal,
              kind: AttentionSourceKind.toolCandidate,
              since: DateTime.utc(2026, 12, 31, 10, 0, 0),
              toolCandidateId: c.candidateId,
              toolCandidateName: c.displayName,
              toolCandidateSha256: c.sourceSha256,
              toolCandidateRuntime: c.runtimeLabel,
              toolName: c.toolName,
            ),
      ],
    );
  }
}
