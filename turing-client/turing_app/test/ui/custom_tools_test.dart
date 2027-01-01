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
import '../support/no_xtool_api.dart';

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

    testWidgets(
      'runs pre-approval sandbox tests, renders hash-bound pass badge, and rolls back to prior revision',
      (tester) async {
        const hash2 =
            '2222222222222222222222222222222222222222222222222222222222222222';
        final api = _FakeXToolsApi(
          runtimeEnabled: true,
          sandboxMode: 'container',
          networkIsolated: true,
          candidates: [
            const ToolCandidate(
              candidateId: 'xtc_2',
              name: 'csv_sum',
              displayName: 'CSV Sum',
              description: 'Sums numeric column',
              runtime: XToolRuntime.python3,
              inputSchemaJson: '{"type":"object","properties":{}}',
              sourceCode: 'print("v2")\n',
              sourceSha256: hash2,
              declaredEnv: [],
              timeoutMs: 4000,
              maxOutputBytes: 4096,
              scanFindings: [],
              status: XToolCandidateStatus.approved,
              enabled: true,
              approvedSourceSha256: hash2,
              origin: XToolCandidateOrigin.user,
              revisionCount: 2,
            ),
          ],
          revisionsByCandidate: {
            'xtc_2': const [
              XToolRevision(
                revisionId: 'xtr_2',
                candidateId: 'xtc_2',
                revisionNumber: 2,
                sourceSha256: hash2,
                manifestJson: '{}',
                displayName: 'CSV Sum',
                description: 'Version 2',
                runtime: XToolRuntime.python3,
                inputSchemaJson: '{"type":"object","properties":{}}',
                sourceCode: 'print("v2")\n',
                declaredEnv: [],
                timeoutMs: 4000,
                maxOutputBytes: 4096,
                scanFindings: [],
                action: 'approved',
                actorType: 'client',
              ),
              XToolRevision(
                revisionId: 'xtr_1',
                candidateId: 'xtc_2',
                revisionNumber: 1,
                sourceSha256: hash1,
                manifestJson: '{}',
                displayName: 'CSV Sum',
                description: 'Version 1',
                runtime: XToolRuntime.python3,
                inputSchemaJson: '{"type":"object","properties":{}}',
                sourceCode: 'print("v1")\n',
                declaredEnv: [],
                timeoutMs: 4000,
                maxOutputBytes: 4096,
                scanFindings: [],
                action: 'approved',
                actorType: 'client',
              ),
            ],
          },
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

        expect(
          find.textContaining('container backend, network isolated'),
          findsOneWidget,
        );
        expect(find.text('Revisions (2)'), findsOneWidget);

        // Open sandbox test dialog and run a smoke fixture.
        await tester.tap(find.byKey(const Key('xtoolTestButton_xtc_2')));
        await tester.pumpAndSettle();
        expect(find.byKey(const Key('xtoolTestDialog')), findsOneWidget);

        await tester.tap(find.byKey(const Key('xtoolTestRunButton')));
        await tester.pumpAndSettle();
        expect(api.testedCalls.length, 1);
        expect(api.testedCalls.single.candidateId, 'xtc_2');
        expect(api.testedCalls.single.sha256, hash2);
        expect(find.byKey(const Key('xtoolTestDialogResult')), findsOneWidget);

        await tester.tap(find.byKey(const Key('xtoolTestCloseButton')));
        await tester.pumpAndSettle();
        // Hash-bound pass badge & redacted output preview render on the card.
        expect(find.byKey(const Key('xtoolTestSummary_xtc_2')), findsOneWidget);
        expect(find.text('Tests passed (1/1)'), findsOneWidget);
        expect(find.textContaining('[smoke] PASS: v2'), findsOneWidget);

        // Open Revisions dialog and roll back to Revision #1 with CAS hash.
        await tester.tap(find.byKey(const Key('xtoolRevisionsButton_xtc_2')));
        await tester.pumpAndSettle();
        expect(find.byKey(const Key('xtoolRevisionsDialog')), findsOneWidget);
        expect(find.text('Revision #2'), findsOneWidget);
        expect(find.text('Revision #1'), findsOneWidget);

        await tester.tap(find.byKey(const Key('xtoolRollbackButton_xtr_1')));
        await tester.pumpAndSettle();
        await tester.tap(find.byKey(const Key('xtoolConfirmRollbackButton')));
        await tester.pumpAndSettle();

        expect(api.rollbackCalls, [
          (
            candidateId: 'xtc_2',
            targetRevisionId: 'xtr_1',
            expectedCurrentSha256: hash2,
          ),
        ]);
        // Rolled back to v1 hash, disabled, test summary cleared, 3 revisions total.
        expect(find.textContaining('SHA-256: $hash1'), findsOneWidget);
        expect(find.byKey(const Key('xtoolTestSummary_xtc_2')), findsNothing);
        expect(find.text('Revisions (3)'), findsOneWidget);

        // Re-open Revisions dialog after rollback -> ONLY Revision #3 carries the single 'Current' badge.
        await tester.tap(find.byKey(const Key('xtoolRevisionsButton_xtc_2')));
        await tester.pumpAndSettle();
        expect(find.text('Current'), findsOneWidget);
      },
    );

    testWidgets(
      'enforces subprocess warning & checkbox, failed test badge, validation/RPC errors, and disabled button when runtime off',
      (tester) async {
        // 1. Runtime disabled -> Run sandbox tests button is disabled.
        final disabledApi = _FakeXToolsApi(
          runtimeEnabled: false,
          candidates: [
            const ToolCandidate(
              candidateId: 'xtc_off',
              name: 'off_tool',
              displayName: 'Off Tool',
              description: 'Disabled runtime check',
              runtime: XToolRuntime.posixSh,
              inputSchemaJson: '{"type":"object","properties":{}}',
              sourceCode: 'echo hi\n',
              sourceSha256: hash1,
              declaredEnv: [],
              timeoutMs: 3000,
              maxOutputBytes: 2048,
              scanFindings: [],
              status: XToolCandidateStatus.pendingReview,
              enabled: false,
              approvedSourceSha256: '',
              origin: XToolCandidateOrigin.user,
            ),
          ],
        );
        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            home: Scaffold(
              body: SingleChildScrollView(
                child: CustomToolsSection(apiClient: disabledApi),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();
        final disabledBtn = tester.widget<ButtonStyleButton>(
          find.byKey(const Key('xtoolTestButton_xtc_off')),
        );
        expect(disabledBtn.onPressed, isNull);

        // 2. Subprocess mode requires warning checkbox, validates exit code, shows failed badge & rollback error.
        final failingApi = _FakeXToolsApi(
          runtimeEnabled: true,
          sandboxMode: 'subprocess',
          networkIsolated: false,
          testShouldPass: false,
          rollbackError: const TuringApiException(
            code: 'failed_precondition',
            message: 'source_sha256 does not match',
          ),
          candidates: [
            const ToolCandidate(
              candidateId: 'xtc_sub',
              name: 'sub_tool',
              displayName: 'Subprocess Tool',
              description: 'Subprocess warning & failure test',
              runtime: XToolRuntime.posixSh,
              inputSchemaJson: '{"type":"object","properties":{}}',
              sourceCode: 'exit 1\n',
              sourceSha256: hash1,
              declaredEnv: [],
              timeoutMs: 3000,
              maxOutputBytes: 2048,
              scanFindings: [],
              status: XToolCandidateStatus.pendingReview,
              enabled: false,
              approvedSourceSha256: '',
              origin: XToolCandidateOrigin.user,
              revisionCount: 1,
            ),
          ],
          revisionsByCandidate: {
            'xtc_sub': const [
              XToolRevision(
                revisionId: 'xtr_old',
                candidateId: 'xtc_sub',
                revisionNumber: 1,
                sourceSha256:
                    '9999999999999999999999999999999999999999999999999999999999999999',
                manifestJson: '{}',
                displayName: 'Subprocess Tool',
                description: 'Old rev',
                runtime: XToolRuntime.posixSh,
                inputSchemaJson: '{"type":"object","properties":{}}',
                sourceCode: 'echo old\n',
                declaredEnv: [],
                timeoutMs: 3000,
                maxOutputBytes: 2048,
                scanFindings: [],
                action: 'approved',
                actorType: 'client',
              ),
            ],
          },
        );
        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            home: Scaffold(
              body: SingleChildScrollView(
                child: CustomToolsSection(apiClient: failingApi),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        await tester.tap(find.byKey(const Key('xtoolTestButton_xtc_sub')));
        await tester.pumpAndSettle();
        expect(
          find.byKey(const Key('xtoolSubprocessWarningBanner')),
          findsOneWidget,
        );
        // Run button is disabled until checkbox is ticked.
        expect(
          tester
              .widget<FilledButton>(find.byKey(const Key('xtoolTestRunButton')))
              .onPressed,
          isNull,
        );
        await tester.tap(find.byKey(const Key('xtoolSubprocessAckCheckbox')));
        await tester.pumpAndSettle();
        // Invalid exit code validation blocks RPC.
        await tester.enterText(
          find.byKey(const Key('xtoolTestExpectedExitField')),
          '999',
        );
        await tester.tap(find.byKey(const Key('xtoolTestRunButton')));
        await tester.pumpAndSettle();
        expect(
          find.textContaining('between 0 and 255'),
          findsOneWidget,
        );
        expect(failingApi.testedCalls, isEmpty);

        // Fix exit code and run -> failing summary persists and renders red badge.
        await tester.enterText(
          find.byKey(const Key('xtoolTestExpectedExitField')),
          '0',
        );
        await tester.tap(find.byKey(const Key('xtoolTestRunButton')));
        await tester.pumpAndSettle();
        expect(failingApi.testedCalls.single.allowSubprocess, isTrue);
        await tester.tap(find.byKey(const Key('xtoolTestCloseButton')));
        await tester.pumpAndSettle();
        expect(find.text('Tests failed (1/1)'), findsOneWidget);

        // Rollback CAS error surfaces inside Revisions dialog without crashing.
        final revisionsBtn = find.byKey(
          const Key('xtoolRevisionsButton_xtc_sub'),
        );
        await tester.ensureVisible(revisionsBtn);
        await tester.pumpAndSettle();
        await tester.tap(revisionsBtn);
        await tester.pumpAndSettle();
        await tester.tap(find.byKey(const Key('xtoolRollbackButton_xtr_old')));
        await tester.pumpAndSettle();
        await tester.tap(find.byKey(const Key('xtoolConfirmRollbackButton')));
        await tester.pumpAndSettle();
        expect(
          find.textContaining('source_sha256 does not match'),
          findsOneWidget,
        );
      },
    );

    test('NoXToolApi returns empty reads and throws xtools_unsupported on mutations', () async {
      final api = _NoXToolDefaultApi();
      final catalog = await api.listToolCandidates();
      expect(catalog.candidates, isEmpty);
      expect(catalog.runtimeEnabled, isFalse);
      expect(await api.listXToolRevisions(candidateId: 'xtc_1'), isEmpty);
      expect(
        () => api.testXToolCandidate(candidateId: 'xtc_1', sourceSha256: hash1),
        throwsA(
          isA<TuringApiException>().having(
            (e) => e.code,
            'code',
            'xtools_unsupported',
          ),
        ),
      );
      expect(
        () => api.rollbackXToolCandidate(
          candidateId: 'xtc_1',
          targetRevisionId: 'xtr_1',
          expectedCurrentSourceSha256: hash1,
        ),
        throwsA(
          isA<TuringApiException>().having(
            (e) => e.code,
            'code',
            'xtools_unsupported',
          ),
        ),
      );
    });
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

    testWidgets('discloses isolated container sandbox when networkDisabled', (
      tester,
    ) async {
      final details = ApprovalDetails(
        approvalId: 'appr_xt_container',
        sessionId: 'sess_1',
        runId: 'run_1',
        toolCallId: 'tc_3',
        toolName: 'xtools.csv_sum',
        serverName: 'xtools',
        argsHash: 'sha256:args',
        previewHash: 'sha256:preview',
        expiresAt: DateTime.now().add(const Duration(minutes: 5)),
        status: 'pending',
        previewState: ApprovalPreviewState.ready,
        argumentsJson: '{}',
        canApprove: true,
        canDeny: true,
        xtoolPreview: const XToolExecutionPreview(
          candidateId: 'xtc_2',
          toolName: 'xtools.csv_sum',
          runtime: 'python3',
          sourceSha256: hash1,
          declaredInputsJson: '{}',
          timeoutMs: 4000,
          maxOutputBytes: 4096,
          declaredEnv: [],
          networkDisabled: true,
          ephemeralWorkspace: true,
          sandboxMode: 'container',
        ),
      );
      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          home: Scaffold(
            body: ApprovalCard(
              approvalId: 'appr_xt_container',
              toolName: 'xtools.csv_sum',
              loadDetails: (_) async => details,
              onApprove: (_) {},
              onDeny: () {},
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('No network'), findsOneWidget);
      expect(
        find.text('Isolated container · read-only root · no network'),
        findsOneWidget,
      );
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

class _NoXToolDefaultApi extends _UnsupportedXToolsApi with NoXToolApi {}

class _FakeXToolsApi extends _UnsupportedXToolsApi {
  _FakeXToolsApi({
    required this.runtimeEnabled,
    this.sandboxMode = 'subprocess',
    this.networkIsolated = false,
    this.testShouldPass = true,
    this.rollbackError,
    List<ToolCandidate>? candidates,
    Map<String, List<XToolRevision>>? revisionsByCandidate,
  }) : candidates = List.of(candidates ?? const []),
       revisionsByCandidate = {
         for (final e in (revisionsByCandidate ?? const {}).entries)
           e.key: List.of(e.value),
       };

  final bool runtimeEnabled;
  final String sandboxMode;
  final bool networkIsolated;
  final bool testShouldPass;
  final Object? rollbackError;
  final List<ToolCandidate> candidates;
  final Map<String, List<XToolRevision>> revisionsByCandidate;
  final List<({String candidateId, String sha256})> approvedCalls = [];
  final List<({String candidateId, bool enabled, String sha256})> enabledCalls =
      [];
  final List<String> deletedIds = [];
  final List<
    ({
      String candidateId,
      String sha256,
      int caseCount,
      bool allowSubprocess,
    })
  >
  testedCalls = [];
  final List<
    ({
      String candidateId,
      String targetRevisionId,
      String expectedCurrentSha256,
    })
  >
  rollbackCalls = [];

  @override
  Future<ToolCandidatesCatalog> listToolCandidates() async =>
      ToolCandidatesCatalog(
        candidates: List.of(candidates),
        runtimeEnabled: runtimeEnabled,
        maxTimeoutMs: 10000,
        maxOutputBytes: 16384,
        sandboxMode: sandboxMode,
        networkIsolated: networkIsolated,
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
  Future<XToolTestRunResult> testXToolCandidate({
    required String candidateId,
    required String sourceSha256,
    List<XToolTestCaseInput> testCases = const [],
    bool allowUnisolatedSubprocess = false,
  }) async {
    testedCalls.add((
      candidateId: candidateId,
      sha256: sourceSha256,
      caseCount: testCases.length,
      allowSubprocess: allowUnisolatedSubprocess,
    ));
    final idx = candidates.indexWhere((c) => c.candidateId == candidateId);
    final old = candidates[idx];
    final total = testCases.isEmpty ? 1 : testCases.length;
    final summary = XToolTestSummary(
      sourceSha256: old.sourceSha256,
      passed: testShouldPass,
      passedCount: testShouldPass ? total : 0,
      failedCount: testShouldPass ? 0 : total,
      exitCode: testShouldPass ? 0 : 1,
      durationMs: 18,
      outputPreview: testShouldPass
          ? '[smoke] PASS: v2'
          : '[smoke] FAIL (exit code 1 != expected 0)',
      sandboxMode: sandboxMode,
      networkIsolated: networkIsolated,
      testedAt: DateTime.utc(2027, 1, 1),
    );
    final updated = ToolCandidate(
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
      enabled: old.enabled,
      approvedSourceSha256: old.approvedSourceSha256,
      origin: old.origin,
      sourceDiff: old.sourceDiff,
      lastTestSummary: summary,
      revisionCount: old.revisionCount,
    );
    candidates[idx] = updated;
    return XToolTestRunResult(
      candidate: updated,
      summary: summary,
      results: [
        XToolTestCaseResult(
          name: 'smoke',
          passed: testShouldPass,
          outcome: testShouldPass ? 'succeeded' : 'nonzero_exit',
          exitCode: testShouldPass ? 0 : 1,
          durationMs: 18,
          stdoutPreview: testShouldPass ? 'v2' : '',
          failureReason: testShouldPass ? '' : 'exit code 1 != expected 0',
        ),
      ],
    );
  }

  @override
  Future<List<XToolRevision>> listXToolRevisions({
    required String candidateId,
  }) async => List.of(revisionsByCandidate[candidateId] ?? const []);

  @override
  Future<XToolRollbackResult> rollbackXToolCandidate({
    required String candidateId,
    required String targetRevisionId,
    required String expectedCurrentSourceSha256,
  }) async {
    if (rollbackError != null) {
      throw rollbackError!;
    }
    rollbackCalls.add((
      candidateId: candidateId,
      targetRevisionId: targetRevisionId,
      expectedCurrentSha256: expectedCurrentSourceSha256,
    ));
    final idx = candidates.indexWhere((c) => c.candidateId == candidateId);
    final old = candidates[idx];
    final revs = revisionsByCandidate[candidateId] ?? <XToolRevision>[];
    final target = revs.firstWhere((r) => r.revisionId == targetRevisionId);
    final applied = XToolRevision(
      revisionId: 'xtr_${revs.length + 1}',
      candidateId: candidateId,
      revisionNumber: revs.length + 1,
      sourceSha256: target.sourceSha256,
      manifestJson: target.manifestJson,
      displayName: target.displayName,
      description: target.description,
      runtime: target.runtime,
      inputSchemaJson: target.inputSchemaJson,
      sourceCode: target.sourceCode,
      declaredEnv: target.declaredEnv,
      timeoutMs: target.timeoutMs,
      maxOutputBytes: target.maxOutputBytes,
      scanFindings: target.scanFindings,
      action: 'rolled_back',
      actorType: 'client',
      rolledBackFromRevisionId: targetRevisionId,
    );
    revs.insert(0, applied);
    revisionsByCandidate[candidateId] = revs;
    final restored = ToolCandidate(
      candidateId: old.candidateId,
      name: old.name,
      displayName: target.displayName,
      description: target.description,
      runtime: target.runtime,
      inputSchemaJson: target.inputSchemaJson,
      sourceCode: target.sourceCode,
      sourceSha256: target.sourceSha256,
      declaredEnv: target.declaredEnv,
      timeoutMs: target.timeoutMs,
      maxOutputBytes: target.maxOutputBytes,
      scanFindings: target.scanFindings,
      status: XToolCandidateStatus.approved,
      enabled: false,
      approvedSourceSha256: target.sourceSha256,
      origin: old.origin,
      previousSourceCode: old.sourceCode,
      previousSourceSha256: old.sourceSha256,
      revisionCount: revs.length,
    );
    candidates[idx] = restored;
    return XToolRollbackResult(candidate: restored, appliedRevision: applied);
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
