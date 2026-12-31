import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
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
  testWidgets('empty library points to the real editor folder and import actions', (tester) async {
    await _pumpSkills(tester, _SkillApi());

    expect(find.text('No skill files found'), findsOneWidget);
    expect(find.textContaining('turing-backend/skills'), findsWidgets);
    expect(find.text('Import skill'), findsOneWidget);
    expect(find.text('New skill'), findsOneWidget);
  });

  testWidgets('browser shows path metadata body and parse errors', (
    tester,
  ) async {
    final api = _SkillApi()
      ..skills.addAll([
        _skill(body: 'Be brief.', version: '2.1', author: 'Ada'),
        _skill(
          id: 'writing/broken',
          name: 'Broken',
          description: '',
          parseError: 'frontmatter description is required',
        ),
      ]);
    await _pumpSkills(tester, api);

    expect(find.text('writing/tone'), findsOneWidget);
    expect(find.text('Be brief.'), findsOneWidget);
    expect(find.textContaining('Version 2.1'), findsOneWidget);
    expect(find.textContaining('Ada'), findsOneWidget);
    expect(find.textContaining('description is required'), findsOneWidget);
  });

  testWidgets('enabling does not grant a declared capability', (tester) async {
    final api = _SkillApi()
      ..skills.add(
        _skill(
          requires: const ['files.update'],
          missing: const ['files.update'],
        ),
      );
    await _pumpSkills(tester, api);

    await tester.tap(find.byType(Switch));
    await tester.pumpAndSettle();

    expect(api.enableCalls, [('writing/tone', true)]);
    expect(api.grantCalls, isEmpty);
    expect(
      find.textContaining('Withheld until every capability'),
      findsOneWidget,
    );
  });

  testWidgets('capability consent uses its own mutation', (tester) async {
    final api = _SkillApi()
      ..skills.add(
        _skill(
          enabled: true,
          requires: const ['files.update'],
          missing: const ['files.update'],
        ),
      );
    await _pumpSkills(tester, api);

    await tester.tap(find.byType(Checkbox));
    await tester.pumpAndSettle();

    expect(api.grantCalls, [('writing/tone', 'files.update', true)]);
    expect(find.text('Ready to load'), findsOneWidget);
  });

  testWidgets('backend failure is not reported as an empty folder', (
    tester,
  ) async {
    final api = _SkillApi()..listError = StateError('offline');
    await _pumpSkills(tester, api);

    expect(find.text('Could not reach the backend'), findsOneWidget);
    expect(find.text('No skill files found'), findsNothing);
    expect(find.text('Try again'), findsOneWidget);
  });

  testWidgets(
    'shows compatibility metadata, untrusted allowed-tools, and inert executable warnings',
    (tester) async {
      final api = _SkillApi()
        ..skills.add(
          _skill(
            id: 'docs/pdf-processing',
            name: 'pdf-processing',
            description: 'Extracts text and tables from PDFs.',
            body: 'Use references before editing.',
            version: '1.0',
            author: 'example-org',
            license: 'Apache-2.0',
            compatibility: 'Designed for Claude Code and TuringAgent',
            metadata: const {'domain': 'documents', 'tier': 'portable'},
            allowedTools: const ['Bash(git:*)', 'Read'],
            unsupportedContent: const [
              SkillUnsupportedContent(
                path: 'scripts/extract.py',
                reason:
                    'script in scripts/ directory (inert; Turing never executes skill scripts)',
              ),
            ],
          ),
        );
      await _pumpSkills(tester, api, brightness: Brightness.dark);

      expect(
        find.textContaining('Compatibility: Designed for Claude Code'),
        findsOneWidget,
      );
      expect(find.text('domain: documents'), findsOneWidget);
      expect(find.text('tier: portable'), findsOneWidget);
      expect(
        find.text('Requested tools (untrusted — not honored)'),
        findsOneWidget,
      );
      expect(find.text('Bash(git:*)'), findsOneWidget);
      expect(find.text('Read'), findsOneWidget);
      expect(find.byType(Checkbox), findsNothing);
      expect(
        find.text('Unsupported executable content (inert)'),
        findsOneWidget,
      );
      expect(find.textContaining('scripts/extract.py'), findsOneWidget);

      // Tapping an allowed-tools chip must never grant a capability or enable the skill.
      await tester.tap(find.text('Bash(git:*)'));
      await tester.pumpAndSettle();
      expect(api.grantCalls, isEmpty);
      expect(api.enableCalls, isEmpty);
    },
  );

  testWidgets('browser does not overflow compact landscape layouts', (
    tester,
  ) async {
    final api = _SkillApi()
      ..skills.addAll([
        for (var index = 0; index < 8; index++)
          _skill(
            id: 'category/skill-$index',
            name: 'Skill $index',
            body: 'A body that remains readable in compact layouts.',
            compatibility: 'Requires git and jq on host',
            metadata: const {'domain': 'ops', 'tier': 'portable'},
            allowedTools: const ['Bash(git:*)', 'Read', 'Grep'],
            unsupportedContent: const [
              SkillUnsupportedContent(
                path: 'scripts/check.sh',
                reason: 'script in scripts/ directory (inert)',
              ),
            ],
            requires: const ['files.read', 'files.update'],
            missing: const ['files.read', 'files.update'],
          ),
      ]);
    await _pumpSkills(tester, api, size: const Size(740, 360));

    expect(tester.takeException(), isNull);
  });
}

Skill _skill({
  String id = 'writing/tone',
  String name = 'Tone',
  String description = 'Keeps prose direct',
  String body = '',
  String version = '',
  String author = '',
  String license = '',
  bool enabled = false,
  List<String> requires = const [],
  List<String> granted = const [],
  List<String> missing = const [],
  String parseError = '',
  String compatibility = '',
  Map<String, String> metadata = const {},
  List<String> allowedTools = const [],
  List<SkillUnsupportedContent> unsupportedContent = const [],
}) => Skill(
  skillId: id,
  name: name,
  description: description,
  body: body,
  category: id.split('/').first,
  version: version,
  author: author,
  license: license,
  requires: requires,
  grantedCapabilities: granted,
  missingCapabilities: missing,
  enabled: enabled,
  parseError: parseError,
  folderPath: '/skills/$id',
  compatibility: compatibility,
  metadata: metadata,
  allowedTools: allowedTools,
  unsupportedContent: unsupportedContent,
);

Future<void> _pumpSkills(
  WidgetTester tester,
  _SkillApi api, {
  Size size = const Size(1200, 900),
  Brightness brightness = Brightness.light,
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(
    MaterialApp(
      theme: ThemeData(brightness: brightness),
      home: Scaffold(body: SkillsPage(apiClient: api)),
    ),
  );
  await tester.pumpAndSettle();
}

class _SkillApi extends TuringApi
    with
        NoExternalAgentsApi,
        NoIntegrationsApi,
        NoSessionLifecycleApi,
        NoAutomationsApi,
        NoTelemetryApi {
  final List<Skill> skills = [];
  final List<(String, bool)> enableCalls = [];
  final List<(String, String, bool)> grantCalls = [];
  Object? listError;

  @override
  Future<List<Skill>> listSkills() async {
    if (listError case final error?) throw error;
    return List.unmodifiable(skills);
  }

  @override
  Future<Skill> setSkillEnabled({
    required String skillId,
    required bool enabled,
  }) async {
    enableCalls.add((skillId, enabled));
    return _replace(skillId, (skill) => skill.copyWith(enabled: enabled));
  }

  @override
  Future<Skill> setSkillCapabilityGrant({
    required String skillId,
    required String capability,
    required bool granted,
  }) async {
    grantCalls.add((skillId, capability, granted));
    return _replace(skillId, (skill) {
      final grants = {...skill.grantedCapabilities};
      final missing = {...skill.missingCapabilities};
      if (granted) {
        grants.add(capability);
        missing.remove(capability);
      } else {
        grants.remove(capability);
        missing.add(capability);
      }
      return skill.copyWith(
        grantedCapabilities: grants.toList()..sort(),
        missingCapabilities: missing.toList()..sort(),
      );
    });
  }

  Skill _replace(String id, Skill Function(Skill) update) {
    final index = skills.indexWhere((skill) => skill.skillId == id);
    skills[index] = update(skills[index]);
    return skills[index];
  }

  @override
  Future<Map<String, dynamic>> createSession({String? title}) async => const {};

  @override
  Future<List<Session>> listSessions({int limit = 50, String? after}) async =>
      const [];

  @override
  Future<Session> getSession({required String sessionId}) async =>
      throw UnimplementedError();

  @override
  Future<SessionDeletionReceipt> deleteSession({
    required String sessionId,
  }) async => const SessionDeletionReceipt.completed();

  @override
  Future<List<SessionDeletionReceipt>> listSessionDeletionReceipts() async =>
      const [];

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
  }) async => const {};

  @override
  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  }) async => const {};

  @override
  Future<List<ToolDescriptor>> listTools() async => const [];

  @override
  Future<List<AgentDescriptor>> listAgents() async => const [];
}
