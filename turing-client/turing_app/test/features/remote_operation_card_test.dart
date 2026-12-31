import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/chat/remote_operation_card.dart';
import 'package:turing_flutter_app/models/remote_operation.dart';

Widget _wrap(Widget child) => MaterialApp(home: Scaffold(body: child));

void main() {
  testWidgets('renders all remote operation lifecycle states distinctly', (
    tester,
  ) async {
    final cases = <(RemoteOperation, String, bool)>[
      (
        const RemoteOperation(
          operationId: 'op_pending',
          parentRunId: 'run_1',
          serverName: 'vendor',
          toolName: 'build',
          endpointHost: 'vendor.example',
          state: 'pending',
          summary: 'vendor/build started asynchronously',
        ),
        'Pending',
        true,
      ),
      (
        const RemoteOperation(
          operationId: 'op_working',
          parentRunId: 'run_1',
          serverName: 'vendor',
          toolName: 'build',
          endpointHost: 'vendor.example',
          state: 'working',
          statusMessage: 'compiling step 2',
          summary: 'vendor/build is running remotely',
        ),
        'Working',
        true,
      ),
      (
        const RemoteOperation(
          operationId: 'op_cxl_req',
          parentRunId: 'run_1',
          serverName: 'vendor',
          toolName: 'build',
          state: 'cancel_requested',
          cancelState: 'acknowledged',
          cancelReceiptSummary:
              'Remote server acknowledged cancellation; awaiting confirmation.',
          summary: 'vendor/build cancellation requested',
        ),
        'Cancel requested',
        false,
      ),
      (
        const RemoteOperation(
          operationId: 'op_done',
          parentRunId: 'run_1',
          serverName: 'vendor',
          toolName: 'build',
          state: 'completed',
          summary: 'vendor/build completed',
        ),
        'Completed',
        false,
      ),
      (
        const RemoteOperation(
          operationId: 'op_done_err',
          parentRunId: 'run_1',
          serverName: 'vendor',
          toolName: 'build',
          state: 'completed',
          resultIsError: true,
          summary: 'vendor/build completed with a tool error',
        ),
        'Completed (tool error)',
        false,
      ),
      (
        const RemoteOperation(
          operationId: 'op_failed',
          parentRunId: 'run_1',
          serverName: 'vendor',
          toolName: 'build',
          state: 'failed',
          errorCode: 'unsupported_input_required',
          summary: 'vendor/build requested interactive input, which is not supported',
        ),
        'Failed',
        false,
      ),
      (
        const RemoteOperation(
          operationId: 'op_cancelled',
          parentRunId: 'run_1',
          serverName: 'vendor',
          toolName: 'build',
          state: 'cancelled',
          cancelState: 'confirmed',
          cancelReceiptSummary: 'Remote server confirmed the operation was cancelled.',
          summary: 'vendor/build was cancelled',
        ),
        'Cancelled',
        false,
      ),
      (
        const RemoteOperation(
          operationId: 'op_unknown',
          parentRunId: 'run_1',
          serverName: 'vendor',
          toolName: 'build',
          state: 'unknown_outcome',
          cancelState: 'uncertain',
          cancelReceiptSummary:
              'Cancellation was acknowledged, but the remote task later completed; remote effect may have occurred.',
          summary: 'vendor/build cancellation raced with remote completion',
        ),
        'Unknown outcome',
        false,
      ),
    ];

    for (final (op, wantBadge, wantCancelVisible) in cases) {
      var cancelled = false;
      await tester.pumpWidget(
        _wrap(
          RemoteOperationCard(
            operation: op,
            onCancel: op.canCancel ? () => cancelled = true : null,
          ),
        ),
      );
      expect(find.text('vendor/build'), findsOneWidget);
      expect(find.text(wantBadge), findsOneWidget);
      expect(find.text(op.summary), findsOneWidget);
      if (op.endpointHost.isNotEmpty) {
        expect(find.text('Remote MCP · ${op.endpointHost}'), findsOneWidget);
      }
      if (op.statusMessage.isNotEmpty) {
        expect(find.text('Remote status: ${op.statusMessage}'), findsOneWidget);
      }
      if (op.cancelReceiptSummary.isNotEmpty) {
        expect(find.text(op.cancelReceiptSummary), findsOneWidget);
      }
      if (wantCancelVisible) {
        expect(find.text('Cancel'), findsOneWidget);
        await tester.tap(find.text('Cancel'));
        expect(cancelled, isTrue);
      } else {
        expect(find.text('Cancel'), findsNothing);
      }
    }
  });
}
