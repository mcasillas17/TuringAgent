import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/delegation.dart';

/// One task Turing delegated, under the turn that asked for it: who is doing
/// what, the orchestrator's one-line summary, and — while the task waits on
/// the user — the approval it is waiting on.
class DelegationCard extends StatelessWidget {
  const DelegationCard({
    super.key,
    required this.delegation,
    this.onCancel,
    this.onViewWork,
    this.cancelling = false,
    this.approval,
    this.onAllowEgress,
    this.onDeclineEgress,
    this.deciding = false,
  });

  final Delegation delegation;

  /// Null once the task cannot be cancelled: it finished, or its
  /// conversation is gone.
  final VoidCallback? onCancel;
  final VoidCallback? onViewWork;
  final bool cancelling;

  /// The existing approval card for the approval this task waits on.
  final Widget? approval;

  /// While the task waits for consent to tools that leave the machine:
  /// review and allow them, or decline them. [deciding] holds both while a
  /// decision is open.
  final VoidCallback? onAllowEgress;
  final VoidCallback? onDeclineEgress;
  final bool deciding;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final palette = AppColors.of(context);
    final stateColor = _stateColor(delegation.state, palette);
    final needsDecision =
        delegation.state == 'waiting_approval' ||
        delegation.state == 'waiting_consent';
    final title = delegation.task.isEmpty
        ? delegation.specialist
        : '${delegation.specialist} · working on: ${delegation.task}';
    return Card(
      color: palette.surface,
      margin: const EdgeInsets.symmetric(vertical: 6),
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(12),
        side: BorderSide(
          color: needsDecision
              ? palette.warning.withValues(alpha: 0.45)
              : palette.border,
        ),
      ),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 14, 6),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Padding(
                  padding: const EdgeInsets.only(top: 1),
                  child: Icon(
                    _stateIcon(delegation.state),
                    size: 18,
                    color: stateColor,
                  ),
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    title,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: theme.textTheme.titleSmall?.copyWith(
                      color: palette.text,
                    ),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 4),
            Semantics(
              liveRegion: true,
              child: Text(
                delegation.summary.isEmpty
                    ? delegation.state
                    : delegation.summary,
                style: theme.textTheme.bodySmall?.copyWith(
                  color: palette.textMuted,
                ),
              ),
            ),
            ?approval,
            if (delegation.waitingForConsent) ...[
              const SizedBox(height: 6),
              Text(
                'Wants to use: ${delegation.egressTools.join(', ')}',
                style: theme.textTheme.bodySmall?.copyWith(color: palette.text),
              ),
            ],
            Wrap(
              spacing: 4,
              children: [
                if (delegation.waitingForConsent && onAllowEgress != null)
                  TextButton(
                    style: TextButton.styleFrom(
                      backgroundColor: palette.brand.withValues(alpha: 0.12),
                      foregroundColor: palette.brand,
                    ),
                    onPressed: deciding ? null : onAllowEgress,
                    child: const Text('Allow…'),
                  ),
                if (delegation.waitingForConsent && onDeclineEgress != null)
                  TextButton(
                    onPressed: deciding ? null : onDeclineEgress,
                    child: Text(
                      delegation.egressRequired
                          ? 'Decline (stops the task)'
                          : 'Run without',
                    ),
                  ),
                if (onCancel != null)
                  TextButton(
                    onPressed: cancelling ? null : onCancel,
                    child: const Text('Cancel'),
                  ),
                if (onViewWork != null)
                  TextButton(
                    onPressed: onViewWork,
                    child: const Text('View work'),
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }

  static IconData _stateIcon(String state) => switch (state) {
    'queued' => Icons.schedule,
    'running' => Icons.autorenew,
    'waiting_approval' => Icons.pending_actions,
    'waiting_consent' => Icons.cloud_upload_outlined,
    'completed' => Icons.check_circle_outline,
    'failed' => Icons.error_outline,
    'cancelled' => Icons.block,
    _ => Icons.help_outline,
  };

  static Color _stateColor(String state, AppPalette palette) => switch (state) {
    'running' => palette.cyan,
    'waiting_approval' || 'waiting_consent' => palette.warning,
    'completed' => palette.success,
    'failed' => palette.danger,
    _ => palette.textMuted,
  };
}

/// Under an answer Turing wrote from its team's results: who helped. Tapping
/// it shows their cards.
class ContinuationChip extends StatelessWidget {
  const ContinuationChip({
    super.key,
    required this.delegations,
    required this.onPressed,
  });

  final List<Delegation> delegations;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    return Align(
      alignment: Alignment.centerLeft,
      child: Padding(
        padding: const EdgeInsets.only(bottom: 10),
        child: ActionChip(
          avatar: const Icon(Icons.groups_outlined, size: 16),
          label: Text(
            'with ${delegations.map((delegation) => delegation.specialist).join(', ')}',
          ),
          onPressed: onPressed,
        ),
      ),
    );
  }
}
