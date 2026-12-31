import 'package:flutter_test/flutter_test.dart';
import 'package:turing_flutter_app/models/remote_operation.dart';

void main() {
  test('fromEvent constructs and advances operation state', () {
    final started = RemoteOperation.fromEvent(null, {
      'operationId': 'mcpop_1',
      'parentRunId': 'run_parent',
      'serverId': 'srv_1',
      'serverName': 'buildpeer',
      'toolName': 'buildpeer.compile',
      'endpointHost': 'build.example.com',
      'state': 'pending',
      'cancelState': 'none',
      'summary': 'buildpeer/buildpeer.compile started asynchronously',
    });
    expect(started, isNotNull);
    expect(started!.operationId, 'mcpop_1');
    expect(started.toolLabel, 'buildpeer/buildpeer.compile');
    expect(started.canCancel, isTrue);
    expect(started.isTerminal, isFalse);

    final working = RemoteOperation.fromEvent(started, {
      'operationId': 'mcpop_1',
      'parentRunId': 'run_parent',
      'state': 'working',
      'statusMessage': 'linking binaries',
      'summary': 'buildpeer/buildpeer.compile is running remotely',
    });
    expect(working!.state, 'working');
    expect(working.statusMessage, 'linking binaries');
    expect(working.endpointHost, 'build.example.com');

    final completed = RemoteOperation.fromEvent(working, {
      'operationId': 'mcpop_1',
      'parentRunId': 'run_parent',
      'state': 'completed',
      'resultIsError': true,
      'joined': true,
      'continuationRunId': 'run_cont',
      'summary': 'buildpeer/buildpeer.compile completed with a tool error',
    });
    expect(completed!.isTerminal, isTrue);
    expect(completed.canCancel, isFalse);
    expect(completed.resultIsError, isTrue);
    expect(completed.continuationRunId, 'run_cont');
  });

  test('out-of-order stale events never regress cancel_requested or terminal state', () {
    const cancelRequested = RemoteOperation(
      operationId: 'mcpop_1',
      parentRunId: 'run_parent',
      serverName: 'buildpeer',
      toolName: 'compile',
      state: 'cancel_requested',
      cancelState: 'acknowledged',
      cancelReceiptSummary: 'Remote server acknowledged cancellation.',
    );

    // Late working event arriving out of order must not regress cancel_requested.
    final afterStaleWorking = RemoteOperation.fromEvent(cancelRequested, {
      'operationId': 'mcpop_1',
      'parentRunId': 'run_parent',
      'state': 'working',
      'cancelState': 'none',
    });
    expect(afterStaleWorking!.state, 'cancel_requested');
    expect(afterStaleWorking.cancelState, 'acknowledged');

    const completed = RemoteOperation(
      operationId: 'mcpop_1',
      parentRunId: 'run_parent',
      serverName: 'buildpeer',
      toolName: 'compile',
      state: 'completed',
      summary: 'buildpeer/compile completed',
    );
    final afterLateWorking = RemoteOperation.fromEvent(completed, {
      'operationId': 'mcpop_1',
      'parentRunId': 'run_parent',
      'state': 'working',
      'summary': 'stale working summary',
    });
    expect(afterLateWorking!.state, 'completed');
    expect(afterLateWorking.summary, 'buildpeer/compile completed');

    // Late join continuationRunId on a terminal op IS absorbed cleanly.
    final afterFinished = RemoteOperation.fromEvent(completed, {
      'operationId': 'mcpop_1',
      'parentRunId': 'run_parent',
      'state': 'completed',
      'joined': true,
      'continuationRunId': 'run_cont_2',
    });
    expect(afterFinished!.joined, isTrue);
    expect(afterFinished.continuationRunId, 'run_cont_2');
  });
}
