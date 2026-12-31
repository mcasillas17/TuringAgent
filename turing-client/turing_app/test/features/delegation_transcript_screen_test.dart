import 'package:material_ui/material_ui.dart';
import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:turing_flutter_app/constants/app_colors.dart';
import 'package:turing_flutter_app/features/chat/delegation_card.dart';
import 'package:turing_flutter_app/features/chat/delegation_transcript_screen.dart';
import 'package:turing_flutter_app/models/delegation.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/networking/api_client.dart';

const _task = Delegation(
  delegationId: 'dlg_1',
  parentRunId: 'run_parent',
  childSessionId: 'sess_child',
  childRunId: 'run_child',
  displayName: 'Research',
  emoji: '🔬',
  task: 'Gather the notes',
  state: 'running',
  summary: '🔬 Research is working',
);

void main() {
  testWidgets('a transcript that failed to load says so and can be retried', (
    tester,
  ) async {
    final api = _TranscriptApi()..fail = true;
    await tester.pumpWidget(
      MaterialApp(
        home: DelegationTranscriptScreen(delegation: _task, apiClient: api),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.textContaining('could not be loaded'), findsOneWidget);

    api
      ..fail = false
      ..messages = [
        Message(
          messageId: 'msg_result',
          runId: 'run_child',
          role: 'assistant',
          content: 'Found three notes.',
          sequence: 2,
          createdAt: DateTime.utc(2026, 10, 1),
        ),
      ];
    await tester.tap(find.byTooltip('Refresh'));
    await tester.pumpAndSettle();

    expect(api.requested, ['sess_child', 'sess_child']);
    expect(find.text('Found three notes.'), findsOneWidget);
    expect(find.textContaining('could not be loaded'), findsNothing);
  });

  testWidgets('a task still working has nothing to show yet', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        home: DelegationTranscriptScreen(
          delegation: _task,
          apiClient: _TranscriptApi(),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('Nothing to show yet.'), findsOneWidget);
  });

  testWidgets('a transcript draws its markdown in the theme text color', (
    tester,
  ) async {
    // Every markdown element in the specialist transcript must follow the
    // active material_ui theme's text color in both dark and light modes.
    final api = _TranscriptApi()
      ..messages = [
        Message(
          messageId: 'msg_result',
          runId: 'run_child',
          role: 'assistant',
          content:
              '# Notes\n\nFound three notes.\n\n#### Detail\n\n'
              '> quoted\n\n- listed\n\n| name |\n|---|\n| cell |\n',
          sequence: 2,
          createdAt: DateTime.utc(2026, 10, 1),
        ),
      ];
    Widget host(Brightness brightness) => MaterialApp(
      theme: ThemeData(brightness: brightness),
      home: DelegationTranscriptScreen(delegation: _task, apiClient: api),
    );

    for (final brightness in [Brightness.dark, Brightness.light]) {
      await tester.pumpWidget(host(brightness));
      await tester.pumpAndSettle();

      final theme = Theme.of(tester.element(find.byType(MarkdownBody)));
      final texts = tester.widgetList<EditableText>(
        find.descendant(
          of: find.byType(MarkdownBody),
          matching: find.byType(EditableText),
        ),
      );
      expect(
        texts.map((text) => text.controller.text),
        containsAll(['Notes', 'Detail', 'quoted', 'listed', 'cell']),
      );
      for (final text in texts) {
        expect(
          text.style.color,
          theme.textTheme.bodyMedium!.color,
          reason: '${text.controller.text} in $brightness',
        );
      }
    }
  });

  testWidgets('a card for a task with no recorded task names only who', (
    tester,
  ) async {
    await tester.pumpWidget(
      const MaterialApp(
        home: Scaffold(
          body: DelegationCard(
            delegation: Delegation(
              delegationId: 'dlg_1',
              parentRunId: 'run_parent',
              displayName: 'Research',
              emoji: '🔬',
              state: 'queued',
            ),
          ),
        ),
      ),
    );

    expect(find.text('🔬 Research'), findsOneWidget);
    expect(find.textContaining('working on'), findsNothing);
    expect(find.text('queued'), findsOneWidget);
    expect(find.text('Cancel'), findsNothing);
    expect(find.text('View work'), findsNothing);
  });

  testWidgets('waiting_consent uses cloud upload icon and semantic warning', (
    tester,
  ) async {
    await tester.pumpWidget(
      MaterialApp(
        theme: ThemeData.dark(),
        home: const Scaffold(
          body: DelegationCard(
            delegation: Delegation(
              delegationId: 'dlg_consent',
              parentRunId: 'run_parent',
              displayName: 'Inbox',
              emoji: '📨',
              state: 'waiting_consent',
              egressTools: ['github.list_issues'],
            ),
          ),
        ),
      ),
    );

    final icon = tester.widget<Icon>(find.byIcon(Icons.cloud_upload_outlined));
    expect(icon.color, const AppPalette.dark().warning);
    expect(find.byIcon(Icons.help_outline), findsNothing);
  });

  testWidgets(
    'AGT-003 transcript header surfaces plan, scope, handoff artifacts, correlation IDs, brief, and Audit button',
    (tester) async {
      var auditOpened = 0;
      final api = _TranscriptApi()
        ..messages = [
          Message(
            messageId: 'msg_brief',
            runId: 'run_child',
            role: 'user',
            contentType: 'delegation_brief',
            content:
                'BEGIN TURING_RETRIEVED_DELEGATION_BRIEF_abc123\n'
                'Task:\nReview draft\n\nContext:\nCheck 2024 figures.\n'
                'END TURING_RETRIEVED_DELEGATION_BRIEF_abc123',
            sequence: 1,
            createdAt: DateTime.utc(2026, 10, 1),
          ),
          Message(
            messageId: 'msg_out',
            runId: 'run_child',
            role: 'assistant',
            content: 'Reviewed and wrote summary.',
            sequence: 2,
            createdAt: DateTime.utc(2026, 10, 1),
          ),
        ];
      await tester.pumpWidget(
        MaterialApp(
          home: DelegationTranscriptScreen(
            delegation: const Delegation(
              delegationId: 'dlg_agt',
              parentRunId: 'run_parent_99',
              childSessionId: 'sess_child',
              childRunId: 'run_child_99',
              displayName: 'Research',
              emoji: '🔬',
              task: 'Review draft',
              state: 'completed',
              summary: '🔬 Research completed',
              selectedTools: ['files/files.read'],
              handoffFiles: ['notes/draft.md'],
              handoffState: 'ready',
              returnArtifacts: ['delegations/dlg_agt/summary.md'],
              traceId: 'trace_agt_99',
              stepSummary: 'Handed back with 1 artifact',
              toolCallCount: 1,
            ),
            apiClient: api,
            onInspectAudit: () => auditOpened++,
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Handed back with 1 artifact'), findsOneWidget);
      expect(find.text('1'), findsOneWidget);
      expect(find.text('files/files.read'), findsOneWidget);
      expect(find.text('notes/draft.md'), findsOneWidget);
      expect(find.text('delegations/dlg_agt/summary.md'), findsOneWidget);
      expect(find.text('run_parent_99'), findsOneWidget);
      expect(find.text('run_child_99'), findsOneWidget);
      expect(find.text('trace_agt_99'), findsOneWidget);
      expect(find.text('Delegation brief'), findsOneWidget);
      expect(find.text('Reviewed and wrote summary.'), findsOneWidget);

      // Expanding the brief strips raw security framing delimiters.
      await tester.tap(find.text('Delegation brief'));
      await tester.pumpAndSettle();
      expect(find.textContaining('Check 2024 figures.'), findsOneWidget);
      expect(find.textContaining('BEGIN TURING_RETRIEVED'), findsNothing);

      // Refresh re-fetches getDelegation to update stepSummary & toolCallCount.
      api.refreshedDelegation = const Delegation(
        delegationId: 'dlg_agt',
        parentRunId: 'run_parent_99',
        childSessionId: 'sess_child',
        childRunId: 'run_child_99',
        displayName: 'Research',
        emoji: '🔬',
        task: 'Review draft',
        state: 'completed',
        summary: '🔬 Research completed',
        stepSummary: 'Handed back with 2 artifacts',
        toolCallCount: 4,
      );
      await tester.tap(find.byTooltip('Refresh'));
      await tester.pumpAndSettle();
      expect(find.text('Handed back with 2 artifacts'), findsOneWidget);
      expect(find.text('4'), findsOneWidget);

      await tester.tap(find.text('Audit'));
      expect(auditOpened, 1);
    },
  );
}

class _TranscriptApi extends Fake implements TuringApi {
  bool fail = false;
  List<Message> messages = const [];
  Delegation? refreshedDelegation;
  final requested = <String>[];

  @override
  Future<Delegation> getDelegation({required String delegationId}) async {
    if (refreshedDelegation != null) {
      return refreshedDelegation!;
    }
    throw const TuringApiException(
      code: 'team_unsupported',
      message: 'not configured',
    );
  }

  @override
  Future<List<Message>> listMessages({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async {
    requested.add(sessionId);
    if (fail) {
      throw const TuringApiException(code: 'unavailable', message: 'down');
    }
    return messages;
  }
}
