import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/workspace/team_section.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/agent_profile.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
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
    'shows read-only TEAM_ROOT notice cleanly and disables saving in inspect mode',
    (tester) async {
      final api = _TeamEditorApi(writable: false);
      await tester.pumpWidget(
        MaterialApp(
          theme: ThemeData.dark(),
          home: Scaffold(
            body: SingleChildScrollView(child: TeamSection(apiClient: api)),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.byKey(const Key('team-readonly-notice')), findsOneWidget);
      expect(find.byKey(const Key('team-new-profile-button')), findsNothing);
      expect(find.text('Default updated'), findsOneWidget);

      await tester.tap(find.byKey(const ValueKey('team-profile-edit-research')));
      await tester.pumpAndSettle();

      expect(find.textContaining('Inspect team/research/AGENT.md'), findsOneWidget);
      final saveBtn = tester.widget<FilledButton>(
        find.byKey(const Key('profile-editor-save-button')),
      );
      expect(saveBtn.onPressed, isNull);
    },
  );

  testWidgets(
    'writable TEAM_ROOT previews authority invalidation warning and saves profile',
    (tester) async {
      final api = _TeamEditorApi(writable: true);
      await tester.pumpWidget(
        MaterialApp(
          theme: ThemeData.dark(),
          home: Scaffold(
            body: SingleChildScrollView(child: TeamSection(apiClient: api)),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.byKey(const Key('team-new-profile-button')), findsOneWidget);

      await tester.tap(find.byKey(const ValueKey('team-profile-edit-research')));
      await tester.pumpAndSettle();

      // Load updated default & preview diff triggers authority-changed warning.
      await tester.tap(find.text('Load updated default & preview diff'));
      await tester.pumpAndSettle();

      expect(find.textContaining('Authority fields changed'), findsOneWidget);
      expect(find.text('Diff preview'), findsOneWidget);

      await tester.tap(find.byKey(const Key('profile-editor-save-button')));
      await tester.pumpAndSettle();

      expect(api.savedProfileId, 'research');
    },
  );

  testWidgets(
    'creating a profile with an existing ID switches to edit mode after Reload latest (Issue 12)',
    (tester) async {
      final api = _TeamEditorApi(writable: true)..forceStaleSave = true;
      await tester.pumpWidget(
        MaterialApp(
          theme: ThemeData.dark(),
          home: Scaffold(
            body: SingleChildScrollView(child: TeamSection(apiClient: api)),
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('team-new-profile-button')));
      await tester.pumpAndSettle();

      await tester.enterText(
        find.byKey(const Key('profile-editor-id-field')),
        'research',
      );
      await tester.tap(find.byKey(const Key('profile-editor-save-button')));
      await tester.pumpAndSettle();

      expect(api.lastSaveCreateNew, isTrue);
      expect(find.text('Reload latest'), findsOneWidget);

      api.forceStaleSave = false;
      await tester.tap(find.text('Reload latest'));
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('profile-editor-save-button')));
      await tester.pumpAndSettle();

      expect(api.lastSaveCreateNew, isFalse);
    },
  );
}

class _TeamEditorApi extends TuringApi
    with
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoIntegrationsApi,
        NoSessionLifecycleApi,
        NoSkillsApi,
        NoTelemetryApi {
  _TeamEditorApi({required this.writable});

  final bool writable;
  String? savedProfileId;
  bool forceStaleSave = false;
  bool? lastSaveCreateNew;

  AgentProfile get _research => const AgentProfile(
    profileId: 'research',
    name: 'Research',
    emoji: '🔬',
    description: 'Researches topics.',
    version: '1',
    model: '',
    resolvedModel: 'qwen2.5:7b',
    tools: ['files.*'],
    skills: [],
    memory: AgentProfileMemoryAccess.read,
    requires: [],
    maxToolCalls: 12,
    revision: 'rev-old',
    enabled: true,
    grantedRevision: 'rev-old',
    state: AgentProfileState.active,
    resolvedTools: ['files/files.read'],
    unavailableReasons: [],
    excludedTools: [],
    parseError: '',
    contentHash: 'hash-old',
    defaultStatus: AgentProfileDefaultStatus.unchangedOldDefault,
  );

  @override
  Future<List<AgentProfile>> listAgentProfiles() async => [_research];

  @override
  Future<AgentProfileLibrarySnapshot> listAgentProfileLibrary() async =>
      AgentProfileLibrarySnapshot(
        profiles: [_research],
        teamRootWritable: writable,
      );

  @override
  Future<AgentProfileDocument> getAgentProfileDocument({
    required String profileId,
  }) async {
    return AgentProfileDocument(
      profile: _research,
      rawContent: '---\nname: Research\ndescription: Old\ntools: [files.*]\n---\nOld\n',
      contentHash: 'hash-old',
      writable: writable,
      defaultStatus: AgentProfileDefaultStatus.unchangedOldDefault,
      shippedDefaultContent:
          '---\nname: Research\ndescription: New\ntools: [files.*, web.*]\n---\nNew\n',
    );
  }

  @override
  Future<PreviewAgentProfileEditResult> previewAgentProfileEdit({
    required String profileId,
    required String rawContent,
    required String expectedContentHash,
  }) async {
    return PreviewAgentProfileEditResult(
      preview: _research,
      diff: '--- a/AGENT.md\n+++ b/AGENT.md\n@@ -1,1 +1,1 @@\n-tools: [files.*]\n+tools: [files.*, web.*]\n',
      authorityChanged: true,
      stale: false,
      currentContentHash: 'hash-old',
      writable: writable,
    );
  }

  @override
  Future<SaveAgentProfileDocumentResult> saveAgentProfileDocument({
    required String profileId,
    required String rawContent,
    required String expectedContentHash,
    bool createNew = false,
  }) async {
    lastSaveCreateNew = createNew;
    savedProfileId = profileId;
    return SaveAgentProfileDocumentResult(
      document: AgentProfileDocument(
        profile: _research,
        rawContent: rawContent,
        contentHash: 'hash-new',
        writable: writable,
        defaultStatus: AgentProfileDefaultStatus.current,
      ),
      stale: forceStaleSave,
      changed: !forceStaleSave,
      authorityChanged: !forceStaleSave,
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
