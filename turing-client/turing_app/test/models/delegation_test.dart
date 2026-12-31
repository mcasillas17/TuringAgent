import 'package:flutter_test/flutter_test.dart';
import 'package:turing_flutter_app/generated/turing/v1/team.pb.dart' as teampb;
import 'package:turing_flutter_app/models/delegation.dart';
import 'package:turing_flutter_app/models/grpc_mappers.dart';

Map<String, dynamic> _payload(Map<String, dynamic> overrides) => {
  'delegationId': 'dlg_1',
  'parentRunId': 'run_parent',
  'childRunId': 'run_child',
  'childSessionId': 'sess_child',
  'profileId': 'research',
  'displayName': 'Research',
  'emoji': '🔬',
  ...overrides,
};

void main() {
  test(
    'a delegation maps from the read API with everything its card shows',
    () {
      final delegation = GrpcMappers.delegationToModel(
        teampb.Delegation(
          delegationId: 'dlg_1',
          parentSessionId: 'sess_parent',
          parentRunId: 'run_parent',
          childSessionId: 'sess_child',
          childRunId: 'run_child',
          profileId: 'research',
          displayName: 'Research',
          emoji: '🔬',
          task: 'Gather the notes',
          state: 'waiting_approval',
          approvalId: 'appr_1',
          continuationRunId: 'run_continuation',
          summary: '🔬 Research is waiting for your approval',
          egressTools: ['integrations/github.get_issue'],
          egressConsent: 'pending',
          egressRequired: true,
        ),
      );
      expect(delegation.egressTools, ['integrations/github.get_issue']);
      expect(delegation.egressConsent, 'pending');
      expect(delegation.egressRequired, isTrue);

      expect(delegation.delegationId, 'dlg_1');
      expect(delegation.parentRunId, 'run_parent');
      expect(delegation.childSessionId, 'sess_child');
      expect(delegation.childRunId, 'run_child');
      expect(delegation.specialist, '🔬 Research');
      expect(delegation.task, 'Gather the notes');
      expect(delegation.state, 'waiting_approval');
      expect(delegation.approvalId, 'appr_1');
      expect(delegation.continuationRunId, 'run_continuation');
      expect(delegation.summary, '🔬 Research is waiting for your approval');
      expect(delegation.isTerminal, isFalse);
    },
  );

  test('a started event makes a card, and later events replace its state', () {
    final started = Delegation.fromEvent(
      null,
      _payload({
        'state': 'queued',
        'summary': 'Asked 🔬 Research',
        'task': 'Gather the notes',
      }),
    )!;
    expect(started.state, 'queued');
    expect(started.task, 'Gather the notes');
    expect(started.specialist, '🔬 Research');

    final waiting = Delegation.fromEvent(
      started,
      _payload({
        'state': 'waiting_approval',
        'approvalId': 'appr_1',
        'summary': '🔬 Research is waiting for your approval',
      }),
    )!;
    expect(waiting.state, 'waiting_approval');
    expect(waiting.approvalId, 'appr_1');
    // An update names no task; the card keeps the one it was given.
    expect(waiting.task, 'Gather the notes');

    final approved = Delegation.fromEvent(
      waiting,
      _payload({'state': 'waiting_approval', 'summary': 'still waiting'}),
    )!;
    expect(approved.approvalId, isEmpty);

    final finished = Delegation.fromEvent(
      approved,
      _payload({
        'state': 'completed',
        'summary': '🔬 Research completed',
        'continuationRunId': 'run_continuation',
      }),
    )!;
    expect(finished.isTerminal, isTrue);
    expect(finished.continuationRunId, 'run_continuation');
    expect(finished.summary, '🔬 Research completed');
  });

  test('an event about a different or unnamed delegation changes nothing', () {
    final card = Delegation.fromEvent(null, _payload({'state': 'running'}))!;
    expect(
      Delegation.fromEvent(card, _payload({'delegationId': 'dlg_2'})),
      same(card),
    );
    expect(Delegation.fromEvent(null, {'state': 'running'}), isNull);
    expect(
      Delegation.fromEvent(null, _payload({'parentRunId': ''})),
      isNull,
      reason: 'a card that cannot be placed under its turn is not made',
    );
  });

  test('a task waiting for consent says which tools it waits on', () {
    final waiting = Delegation.fromEvent(
      null,
      _payload({
        'state': 'waiting_consent',
        'egressTools': ['integrations/github.get_issue'],
        'egressConsent': 'pending',
        'egressRequired': true,
      }),
    )!;
    expect(waiting.waitingForConsent, isTrue);
    expect(waiting.egressTools, ['integrations/github.get_issue']);
    expect(waiting.egressRequired, isTrue);
    expect(waiting.isTerminal, isFalse);

    final granted = Delegation.fromEvent(
      waiting,
      _payload({'state': 'queued', 'egressConsent': 'granted'}),
    )!;
    expect(granted.waitingForConsent, isFalse);
    expect(granted.egressConsent, 'granted');
    // An update that leaves the tools out keeps the ones the task asked for.
    expect(granted.egressTools, ['integrations/github.get_issue']);
    expect(granted.egressRequired, isTrue);
  });

  test('only completed, failed and cancelled are terminal', () {
    for (final state in ['queued', 'running', 'waiting_approval']) {
      expect(
        Delegation.fromEvent(null, _payload({'state': state}))!.isTerminal,
        isFalse,
      );
    }
    for (final state in ['completed', 'failed', 'cancelled']) {
      expect(
        Delegation.fromEvent(null, _payload({'state': state}))!.isTerminal,
        isTrue,
      );
    }
  });

  test('remote-model delegation maps from proto and preserves event fields', () {
    final fromProto = GrpcMappers.delegationToModel(
      teampb.Delegation(
        delegationId: 'dlg_remote',
        parentRunId: 'run_parent',
        childSessionId: 'sess_child',
        childRunId: 'run_child',
        displayName: 'Architect',
        emoji: '🏛️',
        task: 'Review the design',
        state: 'waiting_consent',
        egressConsent: 'pending',
        egressRequired: true,
        externalAgentId: 'agent_1',
        externalAgentName: 'Claude',
        externalAgentEndpointHost: 'api.anthropic.com',
        model: 'claude-sonnet-4-5',
      ),
    );
    expect(fromProto.usesExternalAgent, isTrue);
    expect(fromProto.externalAgentId, 'agent_1');
    expect(fromProto.externalAgentName, 'Claude');
    expect(fromProto.externalAgentEndpointHost, 'api.anthropic.com');
    expect(fromProto.model, 'claude-sonnet-4-5');

    final started = Delegation.fromEvent(
      null,
      _payload({
        'state': 'waiting_consent',
        'egressConsent': 'pending',
        'egressRequired': true,
        'externalAgentId': 'agent_1',
        'externalAgentName': 'Claude',
        'externalAgentEndpointHost': 'api.anthropic.com',
        'model': 'claude-sonnet-4-5',
      }),
    )!;
    expect(started.usesExternalAgent, isTrue);
    expect(started.externalAgentName, 'Claude');
    expect(started.externalAgentEndpointHost, 'api.anthropic.com');
    expect(started.model, 'claude-sonnet-4-5');

    // Subsequent updates omitting remote-model metadata keep what started set.
    final updated = Delegation.fromEvent(
      started,
      _payload({'state': 'running', 'egressConsent': 'granted'}),
    )!;
    expect(updated.usesExternalAgent, isTrue);
    expect(updated.externalAgentId, 'agent_1');
    expect(updated.externalAgentName, 'Claude');
    expect(updated.externalAgentEndpointHost, 'api.anthropic.com');
    expect(updated.model, 'claude-sonnet-4-5');
  });

  test('AGT-003 planning, scope, handoff artifacts, and traceId round-trip from proto and events', () {
    final fromProto = GrpcMappers.delegationToModel(
      teampb.Delegation(
        delegationId: 'dlg_agt003',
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
        returnArtifacts: ['delegations/dlg_agt003/summary.md'],
        traceId: 'trace_agt003',
        stepSummary: 'Handed back with 1 artifact',
        toolCallCount: 2,
      ),
    );
    expect(fromProto.selectedTools, ['files/files.read', 'system/system.time']);
    expect(fromProto.handoffFiles, ['notes/draft.md']);
    expect(fromProto.handoffState, 'ready');
    expect(fromProto.returnArtifacts, ['delegations/dlg_agt003/summary.md']);
    expect(fromProto.traceId, 'trace_agt003');
    expect(fromProto.stepSummary, 'Handed back with 1 artifact');
    expect(fromProto.toolCallCount, 2);
    expect(fromProto.auditCorrelationId, 'run_parent');

    final started = Delegation.fromEvent(
      null,
      _payload({
        'state': 'queued',
        'task': 'Review draft',
        'selectedTools': ['files/files.read'],
        'handoffFiles': ['notes/draft.md'],
        'handoffState': 'pending',
        'traceId': 'trace_agt003',
        'stepSummary': 'Preparing 1 handoff file',
        'toolCallCount': 0,
      }),
    )!;
    expect(started.handoffState, 'pending');
    expect(started.handoffFiles, ['notes/draft.md']);
    expect(started.selectedTools, ['files/files.read']);
    expect(started.traceId, 'trace_agt003');
    expect(started.stepSummary, 'Preparing 1 handoff file');

    final finished = Delegation.fromEvent(
      started,
      _payload({
        'state': 'completed',
        'handoffState': 'ready',
        'returnArtifacts': ['delegations/dlg_1/summary.md'],
        'stepSummary': 'Handed back with 1 artifact',
        'toolCallCount': 2,
        'continuationRunId': 'run_cont',
      }),
    )!;
    expect(finished.handoffFiles, ['notes/draft.md']);
    expect(finished.handoffState, 'ready');
    expect(finished.returnArtifacts, ['delegations/dlg_1/summary.md']);
    expect(finished.stepSummary, 'Handed back with 1 artifact');
    expect(finished.toolCallCount, 2);
    expect(finished.traceId, 'trace_agt003');
  });
}
