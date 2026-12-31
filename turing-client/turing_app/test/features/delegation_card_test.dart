import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/chat/delegation_card.dart';
import 'package:turing_flutter_app/models/delegation.dart';

Delegation _remoteDelegation({
  String state = 'waiting_consent',
  List<String> egressTools = const [],
  bool egressRequired = true,
  String model = 'claude-sonnet-4-5',
  String summary = '🏛️ Architect is waiting for your consent',
}) => Delegation(
  delegationId: 'dlg_remote',
  parentRunId: 'run_parent',
  childSessionId: 'sess_child',
  childRunId: 'run_child',
  displayName: 'Architect',
  emoji: '🏛️',
  task: 'Review the API design',
  state: state,
  summary: summary,
  egressTools: egressTools,
  egressConsent: state == 'waiting_consent' ? 'pending' : 'granted',
  egressRequired: egressRequired,
  externalAgentId: 'agent_1',
  externalAgentName: 'Claude',
  externalAgentEndpointHost: 'api.anthropic.com',
  model: model,
);

Future<void> _pumpCard(
  WidgetTester tester,
  DelegationCard card, {
  Size size = const Size(800, 600),
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(body: SingleChildScrollView(child: card)),
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  testWidgets(
    'remote-model waiting_consent with no tools discloses host and omits empty tools line',
    (tester) async {
      var allowed = 0;
      var declined = 0;
      await _pumpCard(
        tester,
        DelegationCard(
          delegation: _remoteDelegation(),
          onAllowEgress: () => allowed++,
          onDeclineEgress: () => declined++,
        ),
      );

      expect(
        find.text('Remote · Claude (api.anthropic.com) · claude-sonnet-4-5'),
        findsOneWidget,
      );
      expect(
        find.text(
          'Wants to send this task to Claude (api.anthropic.com) · '
          'claude-sonnet-4-5',
        ),
        findsOneWidget,
      );
      expect(
        find.textContaining('Wants to use:'),
        findsNothing,
        reason: 'must never render an empty "Wants to use: " line',
      );
      expect(find.text('Allow…'), findsOneWidget);
      expect(find.text('Decline (stops the task)'), findsOneWidget);
      expect(find.text('Run without'), findsNothing);

      await tester.tap(find.text('Allow…'));
      await tester.tap(find.text('Decline (stops the task)'));
      expect(allowed, 1);
      expect(declined, 1);
    },
  );

  testWidgets(
    'remote-model waiting_consent with egress tools lists both remote model and tools',
    (tester) async {
      await _pumpCard(
        tester,
        DelegationCard(
          delegation: _remoteDelegation(
            egressTools: const ['integrations/github.get_issue'],
          ),
          onAllowEgress: () {},
          onDeclineEgress: () {},
        ),
      );

      expect(
        find.text(
          'Wants to send this task to Claude (api.anthropic.com) · '
          'claude-sonnet-4-5',
        ),
        findsOneWidget,
      );
      expect(
        find.text('Wants to use: integrations/github.get_issue'),
        findsOneWidget,
      );
      expect(find.text('Decline (stops the task)'), findsOneWidget);
    },
  );

  testWidgets(
    'remote-model delegation keeps its subtle remote badge after consent',
    (tester) async {
      await _pumpCard(
        tester,
        DelegationCard(
          delegation: _remoteDelegation(
            state: 'running',
            summary: '🏛️ Architect is working',
          ),
          onViewWork: () {},
        ),
      );

      expect(
        find.text('Remote · Claude (api.anthropic.com) · claude-sonnet-4-5'),
        findsOneWidget,
      );
      expect(find.textContaining('Wants to send'), findsNothing);
      expect(find.text('Allow…'), findsNothing);
    },
  );

  testWidgets(
    'local-model waiting_consent with optional tools offers Run without and no remote badge',
    (tester) async {
      await _pumpCard(
        tester,
        DelegationCard(
          delegation: const Delegation(
            delegationId: 'dlg_local',
            parentRunId: 'run_parent',
            displayName: 'Research',
            emoji: '🔬',
            task: 'Check open issues',
            state: 'waiting_consent',
            summary: '🔬 Research is waiting for your consent',
            egressTools: ['integrations/github.list_issues'],
            egressConsent: 'pending',
            egressRequired: false,
          ),
          onAllowEgress: () {},
          onDeclineEgress: () {},
        ),
      );

      expect(find.textContaining('Remote ·'), findsNothing);
      expect(find.textContaining('Wants to send'), findsNothing);
      expect(
        find.text('Wants to use: integrations/github.list_issues'),
        findsOneWidget,
      );
      expect(find.text('Allow…'), findsOneWidget);
      expect(find.text('Run without'), findsOneWidget);
      expect(find.text('Decline (stops the task)'), findsNothing);
    },
  );

  testWidgets('deciding disables Allow and Decline buttons', (tester) async {
    await _pumpCard(
      tester,
      DelegationCard(
        delegation: _remoteDelegation(),
        onAllowEgress: () {},
        onDeclineEgress: () {},
        deciding: true,
      ),
    );

    final allow = tester.widget<TextButton>(
      find.widgetWithText(TextButton, 'Allow…'),
    );
    final decline = tester.widget<TextButton>(
      find.widgetWithText(TextButton, 'Decline (stops the task)'),
    );
    expect(allow.onPressed, isNull);
    expect(decline.onPressed, isNull);
  });

  testWidgets('remote-model card fits a 320px phone without overflow', (
    tester,
  ) async {
    await _pumpCard(
      tester,
      DelegationCard(
        delegation: _remoteDelegation(
          egressTools: const ['integrations/github.get_issue'],
          model: 'claude-sonnet-4-5-20260901-very-long-model-identifier',
        ),
        onAllowEgress: () {},
        onDeclineEgress: () {},
        onCancel: () {},
        onViewWork: () {},
      ),
      size: const Size(320, 640),
    );

    expect(tester.takeException(), isNull);
  });

  testWidgets(
    'AGT-003 planning, scope, handoff files, returned artifacts, and Audit action render cleanly',
    (tester) async {
      var auditOpened = 0;
      await _pumpCard(
        tester,
        DelegationCard(
          delegation: const Delegation(
            delegationId: 'dlg_handoff',
            parentRunId: 'run_parent',
            childSessionId: 'sess_child',
            childRunId: 'run_child',
            displayName: 'Research',
            emoji: '🔬',
            task: 'Review draft',
            state: 'completed',
            summary: '🔬 Research completed',
            selectedTools: ['files/files.read', 'system/system.time'],
            handoffFiles: ['notes/draft.md'],
            handoffState: 'ready',
            returnArtifacts: ['delegations/dlg_handoff/summary.md'],
            traceId: 'trace_1',
            stepSummary: 'Handed back with 1 artifact',
            toolCallCount: 1,
          ),
          onViewWork: () {},
          onInspectAudit: () => auditOpened++,
        ),
        size: const Size(320, 640),
      );

      expect(find.text('Step: Handed back with 1 artifact'), findsOneWidget);
      expect(find.text('Tool calls: 1'), findsOneWidget);
      expect(
        find.text('Scope: files/files.read, system/system.time'),
        findsOneWidget,
      );
      expect(
        find.text('Handoff (ready): notes/draft.md'),
        findsOneWidget,
      );
      expect(
        find.text('Returned artifacts: delegations/dlg_handoff/summary.md'),
        findsOneWidget,
      );
      await tester.tap(find.text('Audit'));
      expect(auditOpened, 1);
      expect(tester.takeException(), isNull);
    },
  );
}
