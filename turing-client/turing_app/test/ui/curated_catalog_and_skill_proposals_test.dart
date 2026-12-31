import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/attention/attention_queue.dart';
import 'package:turing_flutter_app/features/attention/needs_you_page.dart';
import 'package:turing_flutter_app/features/workspace/automations_page.dart';
import 'package:turing_flutter_app/features/workspace/skills_page.dart';
import 'package:turing_flutter_app/features/workspace/workspace_pages.dart';
import 'package:turing_flutter_app/generated/turing/v1/attention.pb.dart'
    as attentionpb;
import 'package:turing_flutter_app/generated/turing/v1/skills.pb.dart'
    as skillpb;
import 'package:turing_flutter_app/l10n/app_localizations_delegates.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/attention.dart';
import 'package:turing_flutter_app/models/grpc_mappers.dart';
import 'package:turing_flutter_app/models/mcp_server.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_deletion.dart';
import 'package:turing_flutter_app/models/skill.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/networking/api_client.dart';

import '../support/no_automations_api.dart';
import '../support/no_external_agents_api.dart';
import '../support/no_integrations_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_telemetry_api.dart';

void main() {
  testWidgets(
    'SkillsPage curated catalog stages through SKL-002 quarantine and reviews SKL-004 improvement with side-by-side diff and rollback',
    (tester) async {
      final api = _Wave4FakeApi();
      await tester.pumpWidget(
        MaterialApp(
          theme: ThemeData.dark(),
          home: Scaffold(body: SkillsPage(apiClient: api)),
        ),
      );
      await tester.pumpAndSettle();

      // Pending SKL-004 improvement proposal appears in proposals section.
      expect(find.byKey(const Key('skills-proposals-section')), findsOneWidget);
      expect(find.textContaining('writing/tone · Improvement · capabilities changed'), findsOneWidget);

      await tester.tap(find.byKey(const ValueKey('skill-proposal-review-sklprop_imp1')));
      await tester.pumpAndSettle();

      expect(find.textContaining('Capabilities changed — re-grant required'), findsOneWidget);
      expect(find.textContaining('Regression examples (1)'), findsOneWidget);
      // Reference file changes and per-file diffs are visible before acceptance (Issue 3).
      expect(find.text('+ references/rubric.md'), findsOneWidget);
      expect(find.text('references/rubric.md diff'), findsOneWidget);

      // Toggle side-by-side diff view.
      await tester.ensureVisible(
        find.byKey(const ValueKey('proposal-diff-toggle-sklprop_imp1')),
      );
      await tester.tap(
        find.byKey(const ValueKey('proposal-diff-toggle-sklprop_imp1')),
      );
      await tester.pumpAndSettle();
      expect(find.text('Current installed'), findsOneWidget);
      expect(find.text('Proposed revision'), findsOneWidget);

      // Accept installs disabled and surfaces one-click rollback.
      await tester.ensureVisible(
        find.byKey(const ValueKey('proposal-accept-sklprop_imp1')),
      );
      await tester.tap(
        find.byKey(const ValueKey('proposal-accept-sklprop_imp1')),
      );
      await tester.pumpAndSettle();
      expect(api.acceptedProposalId, 'sklprop_imp1');

      await tester.tap(find.byKey(const ValueKey('skill-proposal-rollback-sklprop_imp1')));
      await tester.pumpAndSettle();
      expect(api.rolledBackProposalId, 'sklprop_imp1');

      // CON-REG-001 curated skill catalog shows warnings, origin, and stages strictly into quarantine dialog.
      expect(find.byKey(const Key('curated-skill-catalog-section')), findsOneWidget);
      expect(find.byKey(const Key('curated-catalog-warnings-banner')), findsOneWidget);
      expect(find.textContaining('Local manifest'), findsOneWidget);
      await tester.ensureVisible(
        find.byKey(const ValueKey('curated-skill-stage-skill:turing-curated/engineering/pr-review')),
      );
      await tester.tap(
        find.byKey(const ValueKey('curated-skill-stage-skill:turing-curated/engineering/pr-review')),
      );
      await tester.pumpAndSettle();

      expect(api.stagedCuratedSkillId, 'skill:turing-curated/engineering/pr-review');
      expect(find.text('Install (disabled)'), findsOneWidget);
    },
  );

  testWidgets('McpsPage curated MCP catalog imports disabled with pinned SHA-256', (
    tester,
  ) async {
    final api = _Wave4FakeApi();
    await tester.pumpWidget(
      MaterialApp(
        theme: ThemeData.dark(),
        localizationsDelegates: appLocalizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: Scaffold(body: McpsPage(apiClient: api)),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('curated-mcp-catalog-section')), findsOneWidget);
    expect(find.textContaining('GitHub Remote MCP (github-remote)'), findsOneWidget);

    await tester.ensureVisible(
      find.byKey(const ValueKey('curated-mcp-import-mcp:official/github-remote')),
    );
    await tester.tap(
      find.byKey(const ValueKey('curated-mcp-import-mcp:official/github-remote')),
    );
    await tester.pumpAndSettle();

    expect(api.importedCuratedMcpId, 'mcp:official/github-remote');
    expect(api.importedCuratedMcpSha, _kMcpSha);
  });

  testWidgets('NeedsYouPage surfaces pending SKL-003 skill candidate and reviews lazily', (
    tester,
  ) async {
    final api = _Wave4FakeApi();
    final queue = AttentionQueue(api: api);
    addTearDown(queue.dispose);
    await tester.pumpWidget(
      MaterialApp(
        theme: ThemeData.dark(),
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

    expect(find.text('Skill improvement proposal'), findsOneWidget);
    expect(find.text('writing/tone'), findsOneWidget);
    // Lazy read: getSkillProposal is NOT called before expanding Review.
    expect(api.getProposalCalls, 0);

    await tester.tap(find.text('Review'));
    await tester.pumpAndSettle();
    expect(api.getProposalCalls, 1);
    expect(find.text('Accept (install disabled)'), findsOneWidget);

    await tester.ensureVisible(
      find.byKey(const ValueKey('proposal-accept-sklprop_imp1')),
    );
    await tester.tap(find.byKey(const ValueKey('proposal-accept-sklprop_imp1')));
    await tester.pump(const Duration(seconds: 2));
    await tester.pumpAndSettle();
    expect(api.acceptedProposalId, 'sklprop_imp1');
    expect(find.text('Nothing needs you right now.'), findsOneWidget);
  });

  testWidgets('NeedsYouPage Reject / Discard calls rejectSkillProposal', (
    tester,
  ) async {
    final api = _Wave4FakeApi();
    final queue = AttentionQueue(api: api);
    addTearDown(queue.dispose);
    await tester.pumpWidget(
      MaterialApp(
        theme: ThemeData.dark(),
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

    await tester.tap(find.text('Discard'));
    await tester.pump(const Duration(seconds: 2));
    await tester.pumpAndSettle();
    expect(api.rejectedProposalId, 'sklprop_imp1');
    expect(find.text('Nothing needs you right now.'), findsOneWidget);
  });

  testWidgets('AutomationsPage allowlist picker excludes skills.* proposal tools', (
    tester,
  ) async {
    final api = _Wave4FakeApi();
    await tester.pumpWidget(
      MaterialApp(
        theme: ThemeData.dark(),
        home: Scaffold(
          body: AutomationsPage(apiClient: api, onOpenSession: (_) {}),
        ),
      ),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.text('New automation'));
    await tester.pumpAndSettle();

    expect(find.textContaining('system.time'), findsOneWidget);
    expect(find.textContaining('skills.propose_candidate'), findsNothing);
    expect(find.textContaining('skills.propose_improvement'), findsNothing);
    expect(find.textContaining('skills.get_revision'), findsNothing);
  });

  test('GrpcMappers map CuratedSkillCatalog, SkillProposal, and skillProposal AttentionRow', () {
    final catSnap = GrpcMappers.curatedSkillCatalogSnapshotToModel(
      skillpb.ListCuratedSkillCatalogResponse(
        catalogVersion: '2026.12.1',
        refreshPolicy: 'manual_local_only',
        warnings: ['Refused tampered local entry'],
        entries: [
          skillpb.CuratedSkillCatalogEntry(
            entryId: 'skill:turing-curated/writing/brief',
            namespace: 'turing-curated',
            skillId: 'writing/brief',
            name: 'Brief',
            version: '1.0.0',
            bundleSha256: _kSkillSha,
            sourceOrigin: 'local_manifest',
          ),
        ],
      ),
    );
    expect(catSnap.entries.single.sourceOrigin, 'local_manifest');
    expect(catSnap.warnings, ['Refused tampered local entry']);

    final prop = GrpcMappers.skillProposalToModel(
      skillpb.SkillProposal(
        proposalId: 'sklprop_1',
        kind: skillpb.SkillProposalKind.SKILL_PROPOSAL_KIND_IMPROVEMENT,
        status: skillpb.SkillProposalStatus.SKILL_PROPOSAL_STATUS_PENDING,
        skillId: 'writing/brief',
        importId: 'sklimp_12345678',
        bundleHash: _kPropSha,
        baseRevisionSha256: _kSkillSha,
        capabilityChanged: true,
        addedRequires: ['files.read'],
      ),
    );
    expect(prop.kind, SkillProposalKind.improvement);
    expect(prop.status, SkillProposalStatus.pending);
    expect(prop.capabilityChanged, isTrue);

    final row = GrpcMappers.attentionRowToModel(
      attentionpb.AttentionRow(
        stage: attentionpb.AttentionStage.ATTENTION_STAGE_PERSON_PROPOSAL,
        kind: attentionpb.AttentionSourceKind.ATTENTION_SOURCE_KIND_SKILL_PROPOSAL,
        skillProposalId: 'sklprop_1',
        skillId: 'writing/brief',
        skillImportId: 'sklimp_12345678',
        skillProposalKind: 'improvement',
      ),
    );
    expect(row.stage, AttentionStage.proposal);
    expect(row.kind, AttentionSourceKind.skillProposal);
    expect(row.key, 'skill_proposal:sklprop_1');
  });
}

const _kMcpSha =
    'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa';
const _kSkillSha =
    'bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb';
const _kPropSha =
    'cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc';

class _Wave4FakeApi extends TuringApi
    with
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoIntegrationsApi,
        NoSessionLifecycleApi,
        NoTelemetryApi {
  String? stagedCuratedSkillId;
  String? importedCuratedMcpId;
  String? importedCuratedMcpSha;
  String? acceptedProposalId;
  String? rejectedProposalId;
  String? rolledBackProposalId;
  int getProposalCalls = 0;

  bool _mcpImported = false;
  SkillProposalStatus _proposalStatus = SkillProposalStatus.pending;
  String _rollbackId = '';

  SkillProposal get _currentProposal => SkillProposal(
    proposalId: 'sklprop_imp1',
    kind: SkillProposalKind.improvement,
    status: _proposalStatus,
    skillId: 'writing/tone',
    importId: 'sklimp_imp12345',
    bundleHash: _kPropSha,
    baseRevisionSha256: _kSkillSha,
    sourceSessionId: 'sess_1',
    sourceSessionTitle: 'Polish writing style',
    rationale: 'Use active verbs consistently.',
    evidenceSummary: 'Observed passive phrasing across 3 drafts.',
    regressionExamples: const [
      SkillRegressionExample(
        input: 'Summarize launch',
        expectedBehavior: 'Lead with owner and action verb',
        observedIssue: 'Used passive voice',
      ),
    ],
    capabilityChanged: true,
    addedRequires: const ['files.update'],
    rollbackId: _rollbackId,
    staged: const StagedSkillImport(
      importId: 'sklimp_imp12345',
      skillId: 'writing/tone',
      bundleHash: _kPropSha,
      sourceUrl: '',
      license: 'MIT',
      origin: 'improvement_proposal',
      stagedAt: '2026-12-31T00:00:00Z',
      idempotentNoChange: false,
      preview: Skill(
        skillId: 'writing/tone',
        name: 'Tone',
        description: 'Active tone',
        body: 'Write active prose.',
        category: 'writing',
        version: '2.0.0',
        author: '',
        license: 'MIT',
        requires: ['files.read', 'files.update'],
        grantedCapabilities: [],
        missingCapabilities: ['files.read', 'files.update'],
        enabled: false,
        parseError: '',
        folderPath: '/skills/writing/tone',
      ),
      findings: [],
      diff: SkillImportDiff(
        isNewSkill: false,
        existingBundleHash: _kSkillSha,
        stagedBundleHash: _kPropSha,
        skillMdDiff: '--- a/SKILL.md\n+++ b/SKILL.md\n-Old.\n+Write active prose.\n',
        addedFiles: ['references/rubric.md'],
        addedRequires: ['files.update'],
        fileDiffs: [
          SkillFileDiff(
            path: 'references/rubric.md',
            diff: '--- /dev/null\n+++ b/references/rubric.md\n+# Rubric\n',
          ),
        ],
      ),
    ),
    baseSkillMd: '---\nname: Tone\n---\nOld.\n',
    proposedSkillMd: '---\nname: Tone\n---\nWrite active prose.\n',
  );

  @override
  Future<List<Skill>> listSkills() async => const [];

  @override
  Future<Skill> setSkillEnabled({
    required String skillId,
    required bool enabled,
  }) => throw UnimplementedError();

  @override
  Future<Skill> setSkillCapabilityGrant({
    required String skillId,
    required String capability,
    required bool granted,
  }) => throw UnimplementedError();

  @override
  Future<StagedSkillImportsSnapshot> listStagedSkillImports() async =>
      const StagedSkillImportsSnapshot();

  @override
  Future<CuratedSkillCatalogSnapshot> listCuratedSkillCatalog({
    String query = '',
    String category = '',
  }) async => const CuratedSkillCatalogSnapshot(
    catalogVersion: '2026.12.1',
    refreshPolicy: 'manual_local_only',
    warnings: ['Refused tampered local entry'],
    entries: [
      CuratedSkillCatalogEntry(
        entryId: 'skill:turing-curated/engineering/pr-review',
        namespace: 'turing-curated',
        skillId: 'engineering/pr-review',
        name: 'PR Review Checklist',
        description: 'Structured review checklist.',
        category: 'engineering',
        version: '1.0.0',
        bundleSha256: _kSkillSha,
        sourceUrl: 'https://github.com/mcasillas17/TuringAgent',
        license: 'MIT',
        author: 'TuringAgent Curated',
        compatibility: 'TuringAgent SKL-001',
        requires: ['files.read'],
        trustNote: 'Registry listing is not trust.',
        sourceOrigin: 'local_manifest',
      ),
    ],
  );

  @override
  Future<StagedSkillImport> stageCuratedSkill({
    required String entryId,
    required String expectedBundleSha256,
  }) async {
    stagedCuratedSkillId = entryId;
    return const StagedSkillImport(
      importId: 'sklimp_curated1',
      skillId: 'engineering/pr-review',
      bundleHash: _kSkillSha,
      sourceUrl: 'https://github.com/mcasillas17/TuringAgent',
      license: 'MIT',
      origin: 'curated_registry',
      stagedAt: '2026-12-31T00:00:00Z',
      idempotentNoChange: false,
      preview: Skill(
        skillId: 'engineering/pr-review',
        name: 'PR Review Checklist',
        description: 'Structured review checklist.',
        body: 'Review carefully.',
        category: 'engineering',
        version: '1.0.0',
        author: 'TuringAgent Curated',
        license: 'MIT',
        requires: ['files.read'],
        grantedCapabilities: [],
        missingCapabilities: ['files.read'],
        enabled: false,
        parseError: '',
        folderPath: '/skills/engineering/pr-review',
      ),
      findings: [],
      diff: SkillImportDiff(
        isNewSkill: true,
        existingBundleHash: '',
        stagedBundleHash: _kSkillSha,
        skillMdDiff: '+Review carefully.',
        addedRequires: ['files.read'],
      ),
    );
  }

  @override
  Future<List<SkillProposal>> listSkillProposals({
    SkillProposalStatus? status,
    String skillId = '',
  }) async => [_currentProposal];

  @override
  Future<SkillProposal> getSkillProposal({required String proposalId}) async {
    getProposalCalls++;
    return _currentProposal;
  }

  @override
  Future<AcceptSkillProposalResult> acceptSkillProposal({
    required String proposalId,
    required String expectedBundleHash,
  }) async {
    acceptedProposalId = proposalId;
    _proposalStatus = SkillProposalStatus.installed;
    _rollbackId = 'sklrb_12345678';
    return AcceptSkillProposalResult(
      proposal: _currentProposal,
      skill: _currentProposal.staged!.preview,
      rollbackId: _rollbackId,
      requiresCapabilityRegrant: true,
    );
  }

  @override
  Future<SkillProposal> rejectSkillProposal({required String proposalId}) async {
    rejectedProposalId = proposalId;
    _proposalStatus = SkillProposalStatus.discarded;
    return _currentProposal;
  }

  @override
  Future<RollbackSkillProposalResult> rollbackSkillProposal({
    required String proposalId,
    String expectedCurrentBundleHash = '',
  }) async {
    rolledBackProposalId = proposalId;
    _proposalStatus = SkillProposalStatus.rolledBack;
    return RollbackSkillProposalResult(
      proposal: _currentProposal,
      skill: _currentProposal.staged!.preview,
      removed: false,
    );
  }

  @override
  Future<McpRegistrySnapshot> listMcpServers() async =>
      McpRegistrySnapshot(servers: const [], unsupported: const []);

  @override
  Future<CuratedMcpCatalogSnapshot> listCuratedMcpCatalog({
    String query = '',
    String namespace = '',
  }) async => CuratedMcpCatalogSnapshot(
    catalogVersion: '2026.12.1',
    refreshPolicy: 'manual_local_only',
    entries: [
      CuratedMcpCatalogEntry(
        entryId: 'mcp:official/github-remote',
        namespace: 'official',
        name: 'github-remote',
        displayName: 'GitHub Remote MCP',
        description: 'Official GitHub remote MCP server.',
        category: 'code',
        version: '1.0.0',
        sha256: _kMcpSha,
        sourceUrl: 'https://github.com/github/github-mcp-server',
        license: 'MIT',
        tier: McpServerTier.remoteUrl,
        endpointUrl: 'https://api.githubcopilot.com/mcp/',
        authHint: 'Configure token after registration.',
        alreadyRegistered: _mcpImported,
      ),
    ],
  );

  @override
  Future<McpServer> importCuratedMcpServer({
    required String entryId,
    required String expectedSha256,
    String overrideName = '',
    String overrideUrl = '',
  }) async {
    importedCuratedMcpId = entryId;
    importedCuratedMcpSha = expectedSha256;
    _mcpImported = true;
    return McpServer(
      serverId: 'mcp_1',
      name: 'github-remote',
      transport: 'streamable_http',
      url: 'https://api.githubcopilot.com/mcp/',
      tier: McpServerTier.remoteUrl,
      enabled: false,
      liveness: McpServerLiveness.unknown,
      statusMessage: '',
      sandboxConfined: false,
      tools: const [],
    );
  }

  @override
  Future<AttentionPage> listAttention({String? cursor, int limit = 100}) async {
    if (_proposalStatus != SkillProposalStatus.pending) {
      return const AttentionPage(rows: []);
    }
    return AttentionPage(
      rows: [
        AttentionRow(
          stage: AttentionStage.proposal,
          kind: AttentionSourceKind.skillProposal,
          since: DateTime.utc(2026, 12, 31),
          sessionId: 'sess_1',
          sessionTitle: 'Polish writing style',
          cause: 'capability_changed',
          skillProposalId: 'sklprop_imp1',
          skillId: 'writing/tone',
          skillImportId: 'sklimp_imp12345',
          skillProposalKind: 'improvement',
        ),
      ],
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
  Future<List<ToolDescriptor>> listTools() async => const [
    ToolDescriptor(
      serverName: 'system',
      toolName: 'system.time',
      policy: ToolPolicy.safe,
      enabled: true,
    ),
    ToolDescriptor(
      serverName: 'skills',
      toolName: 'skills.propose_candidate',
      policy: ToolPolicy.approvalRequired,
      enabled: true,
    ),
    ToolDescriptor(
      serverName: 'skills',
      toolName: 'skills.propose_improvement',
      policy: ToolPolicy.approvalRequired,
      enabled: true,
    ),
    ToolDescriptor(
      serverName: 'skills',
      toolName: 'skills.get_revision',
      policy: ToolPolicy.safe,
      enabled: true,
    ),
  ];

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
