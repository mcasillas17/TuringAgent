import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../l10n/generated/app_localizations.dart';
import '../../models/remote_operation.dart';

/// Reopenable card for one deferred remote MCP operation (MCPP-006), reusing
/// [DelegationCard]'s visual language while keeping remote-task states and
/// cooperative cancellation receipts honest and distinct.
class RemoteOperationCard extends StatelessWidget {
  const RemoteOperationCard({
    super.key,
    required this.operation,
    this.onCancel,
    this.cancelling = false,
    this.elicitation,
    this.waitingForUrl = false,
  });

  final RemoteOperation operation;

  /// Null once the operation cannot be cancelled (already terminal, already
  /// requesting cancellation, or its conversation is deleting).
  final VoidCallback? onCancel;
  final bool cancelling;

  /// Embedded [ElicitationFormCard] rendered directly on this card while
  /// [operation] is in `waiting_input` state (MCPP-007).
  final Widget? elicitation;

  /// True when the pending elicitation embedded on this card is a URL-mode
  /// external browser step.
  final bool waitingForUrl;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final palette = AppColors.of(context);
    final stateColor = _stateColor(operation, palette);
    final needsAttentionBorder =
        operation.state == 'waiting_input' ||
        operation.state == 'cancel_requested' ||
        operation.state == 'unknown_outcome' ||
        (operation.state == 'completed' && operation.resultIsError);

    return Card(
      color: palette.surface,
      margin: const EdgeInsets.symmetric(vertical: 6),
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(12),
        side: BorderSide(
          color: needsAttentionBorder
              ? palette.warning.withValues(alpha: 0.45)
              : palette.border,
        ),
      ),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 8),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Padding(
                  padding: const EdgeInsets.only(top: 1),
                  child: Icon(
                    _stateIcon(operation, waitingForUrl: waitingForUrl),
                    size: 18,
                    color: stateColor,
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    operation.toolLabel.isEmpty
                        ? 'Remote MCP operation'
                        : operation.toolLabel,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: theme.textTheme.titleSmall?.copyWith(
                      color: palette.text,
                    ),
                  ),
                ),
                const SizedBox(width: 8),
                _StatusBadge(
                  label: _stateBadgeLabel(
                    context,
                    operation,
                    waitingForUrl: waitingForUrl,
                  ),
                  color: stateColor,
                ),
              ],
            ),
            const SizedBox(height: 4),
            Semantics(
              liveRegion: true,
              child: Text(
                operation.summary.isEmpty
                    ? _stateBadgeLabel(
                        context,
                        operation,
                        waitingForUrl: waitingForUrl,
                      )
                    : operation.summary,
                style: theme.textTheme.bodySmall?.copyWith(
                  color: palette.textMuted,
                ),
              ),
            ),
            if (operation.endpointHost.isNotEmpty) ...[
              const SizedBox(height: 6),
              _DestinationBadge(
                host: operation.endpointHost,
                palette: palette,
              ),
            ],
            if (operation.statusMessage.isNotEmpty) ...[
              const SizedBox(height: 6),
              Text(
                'Remote status: ${operation.statusMessage}',
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: theme.textTheme.bodySmall?.copyWith(
                  color: palette.textMuted,
                ),
              ),
            ],
            if (operation.hasCancelReceipt) ...[
              const SizedBox(height: 8),
              _CancelReceiptBox(operation: operation, palette: palette),
            ],
            if (elicitation != null) ...[
              const SizedBox(height: 10),
              elicitation!,
            ],
            if (onCancel != null) ...[
              const SizedBox(height: 4),
              Wrap(
                spacing: 4,
                children: [
                  TextButton(
                    onPressed: cancelling ? null : onCancel,
                    child: Text(cancelling ? 'Cancelling…' : 'Cancel'),
                  ),
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }

  static String _stateBadgeLabel(
    BuildContext context,
    RemoteOperation operation, {
    bool waitingForUrl = false,
  }) => switch (operation.state) {
    'pending' => 'Pending',
    'working' => 'Working',
    'waiting_input' when waitingForUrl =>
      Localizations.of<AppLocalizations>(
        context,
        AppLocalizations,
      )?.elicitationRemoteOpWaitingUrlBadge ??
      'Waiting for browser step',
    'waiting_input' =>
      Localizations.of<AppLocalizations>(
        context,
        AppLocalizations,
      )?.elicitationRemoteOpWaitingBadge ??
      'Waiting for input',
    'cancel_requested' => 'Cancel requested',
        'completed' =>
          operation.resultIsError ? 'Completed (tool error)' : 'Completed',
        'failed' => 'Failed',
        'cancelled' => 'Cancelled',
        'unknown_outcome' => 'Unknown outcome',
        _ => operation.state,
      };

  static IconData _stateIcon(
    RemoteOperation operation, {
    bool waitingForUrl = false,
  }) =>
      switch (operation.state) {
        'pending' => Icons.schedule,
        'working' => Icons.autorenew,
        'waiting_input' when waitingForUrl => Icons.open_in_new,
        'waiting_input' => Icons.edit_note_outlined,
        'cancel_requested' => Icons.cancel_schedule_send_outlined,
        'completed' =>
          operation.resultIsError
              ? Icons.report_problem_outlined
              : Icons.check_circle_outline,
        'failed' => Icons.error_outline,
        'cancelled' => Icons.block,
        'unknown_outcome' => Icons.help_outline,
        _ => Icons.help_outline,
      };

  static Color _stateColor(RemoteOperation operation, AppPalette palette) =>
      switch (operation.state) {
        'pending' => palette.textMuted,
        'working' => palette.cyan,
        'waiting_input' => palette.warning,
        'cancel_requested' => palette.warning,
        'completed' =>
          operation.resultIsError ? palette.warning : palette.success,
        'failed' => palette.danger,
        'cancelled' => palette.textMuted,
        'unknown_outcome' => palette.warning,
        _ => palette.textMuted,
      };
}

class _StatusBadge extends StatelessWidget {
  const _StatusBadge({required this.label, required this.color});

  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(12),
      ),
      child: Text(
        label,
        style: TextStyle(
          fontSize: 11,
          fontWeight: FontWeight.w600,
          color: color,
        ),
      ),
    );
  }
}

class _DestinationBadge extends StatelessWidget {
  const _DestinationBadge({required this.host, required this.palette});

  final String host;
  final AppPalette palette;

  @override
  Widget build(BuildContext context) {
    final color = palette.cyan;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.12),
        borderRadius: BorderRadius.circular(16),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(Icons.cloud_outlined, size: 13, color: color),
          const SizedBox(width: 5),
          Flexible(
            child: Text(
              'Remote MCP · $host',
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: TextStyle(
                fontSize: 11.5,
                fontWeight: FontWeight.w600,
                color: color,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _CancelReceiptBox extends StatelessWidget {
  const _CancelReceiptBox({required this.operation, required this.palette});

  final RemoteOperation operation;
  final AppPalette palette;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final (label, color) = switch (operation.cancelState) {
      'confirmed' => ('Cancellation confirmed', palette.textMuted),
      'acknowledged' => ('Cancellation acknowledged', palette.warning),
      'requested' => ('Cancellation requested', palette.warning),
      'revoked' => ('Cancellation not sent (revoked)', palette.warning),
      'uncertain' => ('Cancellation unconfirmed', palette.warning),
      _ => ('Cancellation receipt', palette.textMuted),
    };
    final detail = operation.cancelReceiptSummary.isNotEmpty
        ? operation.cancelReceiptSummary
        : label;
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.10),
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: color.withValues(alpha: 0.35)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            label,
            style: theme.textTheme.labelSmall?.copyWith(
              color: color,
              fontWeight: FontWeight.w600,
            ),
          ),
          if (detail != label) ...[
            const SizedBox(height: 2),
            Text(
              detail,
              style: theme.textTheme.bodySmall?.copyWith(color: palette.text),
            ),
          ],
        ],
      ),
    );
  }
}

/// Under an answer Turing wrote from joined deferred remote MCP operations.
class RemoteOperationContinuationChip extends StatelessWidget {
  const RemoteOperationContinuationChip({
    super.key,
    required this.operations,
    required this.onPressed,
  });

  final List<RemoteOperation> operations;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    return Align(
      alignment: Alignment.centerLeft,
      child: Padding(
        padding: const EdgeInsets.only(bottom: 10),
        child: ActionChip(
          avatar: const Icon(Icons.cloud_done_outlined, size: 16),
          label: Text(
            'from ${operations.map((op) => op.toolLabel).join(', ')}',
          ),
          onPressed: onPressed,
        ),
      ),
    );
  }
}
