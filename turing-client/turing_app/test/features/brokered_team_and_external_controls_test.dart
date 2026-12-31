import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/chat/delegation_card.dart';
import 'package:turing_flutter_app/features/chat/delegation_transcript_screen.dart';
import 'package:turing_flutter_app/features/chat/remote_egress_dialog.dart';
import 'package:turing_flutter_app/features/workspace/session_agent_bar.dart';
import 'package:turing_flutter_app/generated/turing/v1/common.pb.dart'
    as commonpb;
import 'package:turing_flutter_app/generated/turing/v1/team.pb.dart' as teampb;
import 'package:turing_flutter_app/l10n/app_localizations_delegates.dart';
import 'package:turing_flutter_app/models/delegation.dart';
import 'package:turing_flutter_app/models/external_agent.dart';
import 'package:turing_flutter_app/models/grpc_mappers.dart';
import 'package:turing_flutter_app/models/memory.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/remote_egress.dart';
import 'package:turing_flutter_app/networking/api_client.dart';

class _TestApi extends Fake implements TuringApi {
  _TestApi({this.agent, this.messages = const []});

  ExternalAgent? agent;
  final List<Message> messages;
  SessionMemorySettings sessionMemory = const SessionMemorySettings(
    sessionId: 'sess-ext',
    control: MemoryControl(),
  );
  final List<MemoryControl> savedControls = [];

  @override
  Future<ExternalAgent?> getSessionAgent({required String sessionId}) async =>
      agent;

  @override
  Future<SessionMemorySettings> getSessionMemorySettings({
    required String sessionId,
  }) async => sessionMemory;

  @override
  Future<SessionMemorySettings> setSessionMemorySettings({
    required String sessionId,
    required MemoryControl control,
  }) async {
    savedControls.add(control);
    sessionMemory = SessionMemorySettings(
      sessionId: sessionId,
      control: control,
    );
    return sessionMemory;
  }

  @override
  Future<List<Message>> listMessages({
    required String sessionId,
    int limit = 200,
    String? before,
  }) async => messages;
}

void main() {
  test('Delegation proto mapper and fromEvent round-trip brokered provenance', () {
    final proto = teampb.Delegation()
      ..delegationId = 'dlg_peer'
      ..parentRunId = 'run_dev'
      ..rootRunId = 'run_root'
      ..childSessionId = 'sess_helper'
      ..childRunId = 'run_helper'
      ..activeRunId = 'run_helper_cont'
      ..displayName = 'Helper'
      ..emoji = '🧭'
      ..askedByDelegationId = 'dlg_dev'
      ..askedByProfileId = 'dev'
      ..askedByDisplayName = 'Dev'
      ..askedByEmoji = '💻'
      ..depth = 2
      ..task = 'Verify timezone'
      ..state = 'running'
      ..summary = '🧭 Helper is working';

    final mapped = GrpcMappers.delegationToModel(proto);
    expect(mapped.isBrokered, isTrue);
    expect(mapped.askedByDelegationId, 'dlg_dev');
    expect(mapped.askedBySpecialist, '💻 Dev');
    expect(mapped.turnRunId, 'run_root');
    expect(mapped.cancelRunId, 'run_helper_cont');
    expect(mapped.depth, 2);
    expect(mapped.matchesRunId('run_helper'), isTrue);
    expect(mapped.matchesRunId('run_helper_cont'), isTrue);
    expect(mapped.matchesRunId('other'), isFalse);

    final fromEv = Delegation.fromEvent(null, {
      'delegationId': 'dlg_peer',
      'parentRunId': 'run_dev',
      'rootRunId': 'run_root',
      'childRunId': 'run_helper',
      'activeRunId': 'run_helper',
      'displayName': 'Helper',
      'emoji': '🧭',
      'askedByDelegationId': 'dlg_dev',
      'askedByProfileId': 'dev',
      'askedByDisplayName': 'Dev',
      'askedByEmoji': '💻',
      'depth': 2,
      'state': 'queued',
    });
    expect(fromEv, isNotNull);
    expect(fromEv!.isBrokered, isTrue);
    expect(fromEv.askedBySpecialist, '💻 Dev');
    expect(fromEv.turnRunId, 'run_root');
    expect(fromEv.depth, 2);
  });

  test('MemoryControl proto mapper round-trips external opt-in flags', () {
    const control = MemoryControl(
      externalRecallEnabled: true,
      externalDelegationEnabled: true,
    );
    final proto = GrpcMappers.memoryControlToProto(control);
    expect(proto, isA<commonpb.MemoryControl>());
    expect(proto!.hasExternalRecallEnabled(), isTrue);
    expect(proto.externalRecallEnabled, isTrue);
    expect(proto.hasExternalDelegationEnabled(), isTrue);
    expect(proto.externalDelegationEnabled, isTrue);

    final roundTrip = GrpcMappers.memoryControlToModel(proto);
    expect(roundTrip, equals(control));
  });

  testWidgets('DelegationCard renders who-asked-whom provenance for brokered requests', (
    tester,
  ) async {
    const brokered = Delegation(
      delegationId: 'dlg_2',
      parentRunId: 'run_dev',
      rootRunId: 'run_turing',
      childSessionId: 'sess_helper',
      childRunId: 'run_helper',
      displayName: 'Helper',
      emoji: '🧭',
      askedByDelegationId: 'dlg_1',
      askedByProfileId: 'dev',
      askedByDisplayName: 'Dev',
      askedByEmoji: '💻',
      depth: 2,
      task: 'Check RFC3339 format',
      state: 'running',
      summary: '🧭 Helper is working',
    );
    await tester.pumpWidget(
      const MaterialApp(
        home: Scaffold(body: DelegationCard(delegation: brokered)),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('Asked by 💻 Dev'), findsOneWidget);
    expect(
      find.text('🧭 Helper · working on: Check RFC3339 format'),
      findsOneWidget,
    );
  });

  testWidgets('DelegationTranscriptScreen shows brokered provenance and peer results', (
    tester,
  ) async {
    final api = _TestApi(
      messages: [
        Message(
          messageId: 'm1',
          role: 'system',
          content: 'Results of the 1 peer request(s) you asked.',
          contentType: 'delegation_results',
          sequence: 1,
          createdAt: DateTime.utc(2026, 12, 31),
        ),
        Message(
          messageId: 'm2',
          role: 'assistant',
          content: 'Final synthesized peer output.',
          sequence: 2,
          createdAt: DateTime.utc(2026, 12, 31),
        ),
      ],
    );
    const brokered = Delegation(
      delegationId: 'dlg_2',
      parentRunId: 'run_dev',
      rootRunId: 'run_turing',
      childSessionId: 'sess_helper',
      childRunId: 'run_helper',
      displayName: 'Helper',
      emoji: '🧭',
      askedByDelegationId: 'dlg_1',
      askedByDisplayName: 'Dev',
      askedByEmoji: '💻',
      depth: 2,
      task: 'Check format',
      state: 'completed',
      summary: '🧭 Helper completed',
    );
    await tester.pumpWidget(
      MaterialApp(
        home: DelegationTranscriptScreen(delegation: brokered, apiClient: api),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('Asked by 💻 Dev'), findsOneWidget);
    expect(find.text('Peer specialist results'), findsOneWidget);
    expect(find.text('Final synthesized peer output.'), findsOneWidget);
  });

  testWidgets(
    'SessionAgentBar memory sheet shows default-OFF external opt-ins on ExternalAgent chats and persists toggles',
    (tester) async {
      final api = _TestApi(
        agent: const ExternalAgent(
          agentId: 'ext_1',
          displayName: 'Claude Sonnet',
          provider: ExternalAgentProvider.anthropic,
          baseUrl: 'https://api.anthropic.com/v1',
          model: 'claude-sonnet-4-5',
          credentialRef: 'ANTHROPIC_KEY',
          credentialAvailable: true,
        ),
      );
      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(
            body: SessionAgentBar(apiClient: api, sessionId: 'sess-ext'),
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('session-memory-controls-button')));
      await tester.pumpAndSettle();

      final recallToggle = find.byKey(
        const Key('session-external-recall-toggle'),
      );
      final delegationToggle = find.byKey(
        const Key('session-external-delegation-toggle'),
      );
      expect(recallToggle, findsOneWidget);
      expect(delegationToggle, findsOneWidget);
      expect(tester.widget<SwitchListTile>(recallToggle).value, isFalse);
      expect(tester.widget<SwitchListTile>(delegationToggle).value, isFalse);

      await tester.ensureVisible(recallToggle);
      await tester.tap(recallToggle);
      await tester.ensureVisible(delegationToggle);
      await tester.tap(delegationToggle);
      await tester.pumpAndSettle();
      final saveButton = find.byKey(const Key('session-memory-save-button'));
      await tester.ensureVisible(saveButton);
      await tester.tap(saveButton);
      await tester.pumpAndSettle();

      expect(api.savedControls, hasLength(1));
      expect(api.savedControls.single.externalRecallEnabled, isTrue);
      expect(api.savedControls.single.externalDelegationEnabled, isTrue);
    },
  );

  testWidgets(
    'RemoteEgressDialog discloses local specialist delegation and belief sensitivity override',
    (tester) async {
      final disclosure = RemoteEgressDisclosure(
        challenge: 'chal',
        provider: 'openai_compatible',
        model: 'claude-sonnet-4-5',
        endpoint: 'https://api.anthropic.com/v1',
        endpointHost: 'api.anthropic.com',
        dataCategories: const [
          EgressDataCategory.currentMessage,
          EgressDataCategory.conversationHistory,
          EgressDataCategory.crossSessionRecall,
          EgressDataCategory.memoryProfile,
        ],
        selectedTools: const ['memory/memory.search', 'team/team.delegate'],
        memoryProfileMayBeSent: true,
        memoryNotes: const [
          MemoryEgressDisclosure(
            noteId: 'beliefs',
            title:
                'Accepted memory reachable by the memory tools (includes local_only override)',
            vaultPath: 'beliefs',
            tier: MemoryEgressTier.belief,
            bodyMayBeSent: true,
            sensitivity: MemorySensitivity.localOnly,
          ),
        ],
        expiresAt: DateTime.utc(2027, 1, 1),
      );

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          home: Builder(
            builder: (context) => Scaffold(
              body: ElevatedButton(
                onPressed: () => showRemoteEgressDialog(context, disclosure),
                child: const Text('Open'),
              ),
            ),
          ),
        ),
      );
      await tester.tap(find.text('Open'));
      await tester.pumpAndSettle();

      expect(find.text('Local specialist delegation'), findsOneWidget);
      expect(find.textContaining('team/team.delegate'), findsOneWidget);
      expect(find.textContaining('Local only'), findsOneWidget);
    },
  );
}
