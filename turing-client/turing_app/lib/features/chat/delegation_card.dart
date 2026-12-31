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
    this.onInspectAudit,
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

  /// Opens the AUD-001 audit viewer filtered to this delegation's correlation
  /// ID when available.
  final VoidCallback? onInspectAudit;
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
    final indent = delegation.isBrokered
        ? ((delegation.depth > 1 ? delegation.depth - 1 : 1).clamp(1, 3)) * 16.0
        : 0.0;
    return Card(
      color: palette.surface,
      margin: EdgeInsets.fromLTRB(indent, 6, 0, 6),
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
            if (delegation.isBrokered) ...[
              Padding(
                padding: const EdgeInsets.only(bottom: 4),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Icon(
                      Icons.subdirectory_arrow_right,
                      size: 14,
                      color: palette.textMuted,
                    ),
                    const SizedBox(width: 4),
                    Flexible(
                      child: Text(
                        'Asked by ${delegation.askedBySpecialist}',
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: theme.textTheme.labelSmall?.copyWith(
                          color: palette.textMuted,
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ],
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
            if (delegation.stepSummary.isNotEmpty) ...[
              const SizedBox(height: 6),
              _HandoffMetadataRow(
                icon: Icons.alt_route,
                label: 'Step',
                value: delegation.stepSummary,
                palette: palette,
              ),
            ],
            if (delegation.toolCallCount > 0 &&
                !delegation.stepSummary.contains('tool call')) ...[
              const SizedBox(height: 4),
              _HandoffMetadataRow(
                icon: Icons.handyman_outlined,
                label: 'Tool calls',
                value: '${delegation.toolCallCount}',
                palette: palette,
              ),
            ],
            if (delegation.selectedTools.isNotEmpty) ...[
              const SizedBox(height: 4),
              _HandoffMetadataRow(
                icon: Icons.build_outlined,
                label: 'Scope',
                value: delegation.selectedTools.join(', '),
                palette: palette,
              ),
            ],
            if (delegation.handoffFiles.isNotEmpty) ...[
              const SizedBox(height: 4),
              _HandoffMetadataRow(
                icon: Icons.drive_file_move_outlined,
                label: delegation.handoffState.isEmpty
                    ? 'Handoff files'
                    : 'Handoff (${delegation.handoffState})',
                value: delegation.handoffFiles.join(', '),
                palette: palette,
              ),
            ],
            if (delegation.returnArtifacts.isNotEmpty) ...[
              const SizedBox(height: 4),
              _HandoffMetadataRow(
                icon: Icons.inventory_2_outlined,
                label: 'Returned artifacts',
                value: delegation.returnArtifacts.join(', '),
                palette: palette,
              ),
            ],
            if (delegation.usesExternalAgent) ...[
              const SizedBox(height: 6),
              _RemoteModelBadge(
                label: _remoteDestination(delegation),
                palette: palette,
              ),
            ],
            ?approval,
            if (delegation.waitingForConsent &&
                delegation.usesExternalAgent) ...[
              const SizedBox(height: 6),
              Text(
                'Wants to send this task to ${_remoteDestination(delegation)}',
                style: theme.textTheme.bodySmall?.copyWith(color: palette.text),
              ),
            ],
            if (delegation.waitingForConsent &&
                delegation.egressTools.isNotEmpty) ...[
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
                if (onInspectAudit != null &&
                    delegation.auditCorrelationId.isNotEmpty)
                  TextButton(
                    onPressed: onInspectAudit,
                    child: const Text('Audit'),
                  ),
              ],
            ),
          ],
        ),
      ),
    );
  }

  static String _remoteDestination(Delegation delegation) {
    final name = delegation.externalAgentName.isNotEmpty
        ? delegation.externalAgentName
        : delegation.externalAgentId;
    final host = delegation.externalAgentEndpointHost.isEmpty
        ? ''
        : ' (${delegation.externalAgentEndpointHost})';
    final model = delegation.model.isEmpty ? '' : ' · ${delegation.model}';
    return '$name$host$model';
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

class _HandoffMetadataRow extends StatelessWidget {
  const _HandoffMetadataRow({
    required this.icon,
    required this.label,
    required this.value,
    required this.palette,
  });

  final IconData icon;
  final String label;
  final String value;
  final AppPalette palette;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Padding(
          padding: const EdgeInsets.only(top: 2),
          child: Icon(icon, size: 13, color: palette.textMuted),
        ),
        const SizedBox(width: 6),
        Expanded(
          child: Text(
            '$label: $value',
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
            style: theme.textTheme.bodySmall?.copyWith(
              color: palette.textMuted,
              fontSize: 12,
            ),
          ),
        ),
      ],
    );
  }
}

class _RemoteModelBadge extends StatelessWidget {
  const _RemoteModelBadge({required this.label, required this.palette});

  final String label;
  final AppPalette palette;

  @override
  Widget build(BuildContext context) {
    final color = palette.warning;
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
              'Remote · $label',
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
    final palette = AppColors.of(context);
    return Align(
      alignment: Alignment.centerLeft,
      child: Padding(
        padding: const EdgeInsets.only(bottom: 10),
        child: ActionChip(
          avatar: Icon(Icons.groups_outlined, size: 16, color: palette.violet),
          backgroundColor: palette.violet.withValues(
            alpha: palette.isDark ? 0.14 : 0.09,
          ),
          side: BorderSide(
            color: palette.violet.withValues(
              alpha: palette.isDark ? 0.40 : 0.30,
            ),
          ),
          label: Text(
            'with ${delegations.map((delegation) => delegation.specialist).join(', ')}',
            style: TextStyle(color: palette.text, fontWeight: FontWeight.w500),
          ),
          onPressed: onPressed,
        ),
      ),
    );
  }
}
