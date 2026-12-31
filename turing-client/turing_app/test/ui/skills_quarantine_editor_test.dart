import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/workspace/skills_page.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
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
    'imports skill through quarantine review with findings and diff, installing disabled',
    (tester) async {
      final api = _QuarantineSkillsApi();
      await tester.pumpWidget(
        MaterialApp(
          theme: ThemeData.dark(),
          home: Scaffold(body: SkillsPage(apiClient: api)),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('skills-import-button')));
      await tester.pumpAndSettle();

      await tester.enterText(
        find.byKey(const Key('skill-import-id-field')),
        'docs/pdf-helper',
      );
      await tester.tap(find.byKey(const Key('skill-import-stage-button')));
      await tester.pumpAndSettle();

      // Review step shows findings, file list, reference diff, and SKILL.md diff before install.
      expect(find.textContaining('Scanner findings (1)'), findsOneWidget);
      expect(find.textContaining('untrusted metadata'), findsOneWidget);
      expect(find.text('~ references/guide.md'), findsOneWidget);
      expect(find.text('references/guide.md diff'), findsOneWidget);
      expect(find.text('Install (disabled)'), findsOneWidget);

      await tester.tap(find.byKey(const Key('skill-import-install-button')));
      await tester.pumpAndSettle();

      expect(api.installedImportId, 'sklimp_12345678');
      expect(find.text('docs/pdf-helper'), findsOneWidget);
      expect(find.text('Disabled'), findsOneWidget);
    },
  );

  testWidgets(
    'creating a skill with an existing ID switches to edit mode after Reload latest (Issue 12)',
    (tester) async {
      final api = _QuarantineSkillsApi()..forceStaleSave = true;
      await tester.pumpWidget(
        MaterialApp(
          theme: ThemeData.dark(),
          home: Scaffold(body: SkillsPage(apiClient: api)),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('skills-new-button')));
      await tester.pumpAndSettle();

      await tester.enterText(
        find.byKey(const Key('skill-editor-id-field')),
        'writing/existing',
      );
      await tester.tap(find.byKey(const Key('skill-editor-save-button')));
      await tester.pumpAndSettle();

      expect(api.lastSaveCreateNew, isTrue);
      expect(find.text('Reload latest'), findsOneWidget);

      // Reload latest switches out of createNew mode so the next save updates cleanly.
      api.forceStaleSave = false;
      await tester.tap(find.text('Reload latest'));
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('skill-editor-save-button')));
      await tester.pumpAndSettle();

      expect(api.lastSaveCreateNew, isFalse);
    },
  );

  testWidgets('skill editor previews diff and handles stale CAS conflict', (
    tester,
  ) async {
    final api = _QuarantineSkillsApi()
      ..skills.add(
        const Skill(
          skillId: 'writing/tone',
          name: 'Tone',
          description: 'Concise prose',
          body: 'Be concise.',
          category: 'writing',
          version: '1.0',
          author: '',
          license: 'MIT',
          requires: [],
          grantedCapabilities: [],
          missingCapabilities: [],
          enabled: false,
          parseError: '',
          folderPath: '/skills/writing/tone',
          contentHash: 'hash-v1',
        ),
      );
    await tester.pumpWidget(
      MaterialApp(
        theme: ThemeData.dark(),
        home: Scaffold(body: SkillsPage(apiClient: api)),
      ),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.byKey(const ValueKey('skill-edit-writing/tone')));
    await tester.pumpAndSettle();

    await tester.tap(find.byKey(const Key('skill-editor-preview-button')));
    await tester.pumpAndSettle();
    expect(find.text('Diff preview'), findsOneWidget);

    api.forceStaleSave = true;
    await tester.tap(find.byKey(const Key('skill-editor-save-button')));
    await tester.pumpAndSettle();
    expect(find.textContaining('changed on disk'), findsOneWidget);
    expect(find.text('Reload latest'), findsOneWidget);
  });
}

class _QuarantineSkillsApi extends TuringApi
    with
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoIntegrationsApi,
        NoSessionLifecycleApi,
        NoTelemetryApi {
  final List<Skill> skills = [];
  String? installedImportId;
  bool forceStaleSave = false;
  bool? lastSaveCreateNew;

  @override
  Future<List<Skill>> listSkills() async => List.unmodifiable(skills);

  @override
  Future<SkillLibrarySnapshot> listSkillLibrary() async => SkillLibrarySnapshot(
    skills: List.unmodifiable(skills),
    skillsRootWritable: true,
  );

  @override
  Future<StagedSkillImportsSnapshot> listStagedSkillImports() async =>
      const StagedSkillImportsSnapshot();

  @override
  Future<StagedSkillImport> stageSkillImport({
    required String skillId,
    required List<SkillBundleFile> files,
    String sourceUrl = '',
    String expectedExistingBundleHash = '',
  }) async {
    return StagedSkillImport(
      importId: 'sklimp_12345678',
      skillId: skillId,
      bundleHash: 'abcdef0123456789',
      sourceUrl: sourceUrl,
      license: 'MIT',
      origin: 'import',
      stagedAt: '2026-12-31T00:00:00Z',
      idempotentNoChange: false,
      preview: Skill(
        skillId: skillId,
        name: 'PDF Helper',
        description: 'Extracts text',
        body: 'Read carefully.',
        category: 'docs',
        version: '1.0',
        author: '',
        license: 'MIT',
        requires: const [],
        grantedCapabilities: const [],
        missingCapabilities: const [],
        enabled: false,
        parseError: '',
        folderPath: '/skills/$skillId',
      ),
      findings: const [
        SkillImportFinding(
          severity: SkillImportFindingSeverity.warning,
          code: 'untrusted_allowed_tools',
          path: 'SKILL.md',
          message: 'allowed-tools treated as untrusted metadata.',
        ),
      ],
      diff: const SkillImportDiff(
        isNewSkill: true,
        existingBundleHash: '',
        stagedBundleHash: 'abcdef0123456789',
        skillMdDiff:
            '--- /dev/null\n+++ b/SKILL.md\n@@ -0,0 +1,2 @@\n+name: PDF Helper\n',
        modifiedFiles: ['references/guide.md'],
        fileDiffs: [
          SkillFileDiff(
            path: 'references/guide.md',
            diff:
                '--- a/references/guide.md\n+++ b/references/guide.md\n@@ -1,1 +1,2 @@\n Rule 1\n+Rule 2\n',
          ),
        ],
      ),
    );
  }

  @override
  Future<InstallStagedSkillResult> installStagedSkill({
    required String importId,
    required String expectedBundleHash,
  }) async {
    installedImportId = importId;
    const installed = Skill(
      skillId: 'docs/pdf-helper',
      name: 'PDF Helper',
      description: 'Extracts text',
      body: 'Read carefully.',
      category: 'docs',
      version: '1.0',
      author: '',
      license: 'MIT',
      requires: [],
      grantedCapabilities: [],
      missingCapabilities: [],
      enabled: false,
      parseError: '',
      folderPath: '/skills/docs/pdf-helper',
    );
    skills.add(installed);
    return const InstallStagedSkillResult(
      skill: installed,
      rollbackId: 'sklrb_12345678',
      idempotentNoChange: false,
    );
  }

  @override
  Future<SkillDocument> getSkillDocument({required String skillId}) async {
    final skill = skills.firstWhere((s) => s.skillId == skillId);
    return SkillDocument(
      skill: skill,
      rawContent: '---\nname: Tone\ndescription: Concise prose\n---\nBe concise.\n',
      contentHash: 'hash-v1',
      writable: true,
    );
  }

  @override
  Future<PreviewSkillEditResult> previewSkillEdit({
    required String skillId,
    required String rawContent,
    required String expectedContentHash,
  }) async {
    return PreviewSkillEditResult(
      preview: skills.first,
      findings: const [],
      diff: const SkillImportDiff(
        isNewSkill: false,
        existingBundleHash: 'h1',
        stagedBundleHash: 'h2',
        skillMdDiff: '--- a/SKILL.md\n+++ b/SKILL.md\n@@ -1,1 +1,1 @@\n-old\n+new\n',
      ),
      stale: false,
      currentContentHash: 'hash-v1',
      writable: true,
    );
  }

  @override
  Future<SaveSkillDocumentResult> saveSkillDocument({
    required String skillId,
    required String rawContent,
    required String expectedContentHash,
    bool createNew = false,
  }) async {
    lastSaveCreateNew = createNew;
    return SaveSkillDocumentResult(
      document: SkillDocument(
        skill: skills.isNotEmpty ? skills.first : null,
        rawContent: '---\nname: Tone\ndescription: Newer\n---\nDisk newer.\n',
        contentHash: 'hash-v2',
        writable: true,
      ),
      stale: forceStaleSave,
      changed: !forceStaleSave,
    );
  }

  @override
  Future<Skill> setSkillEnabled({
    required String skillId,
    required bool enabled,
  }) async => skills.first;

  @override
  Future<Skill> setSkillCapabilityGrant({
    required String skillId,
    required String capability,
    required bool granted,
  }) async => skills.first;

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
