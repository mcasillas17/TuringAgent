import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/backend_health.dart';

/// Human-friendly label for a fixed component ID (or dynamic watch poller).
String componentHealthDisplayName(String id) {
  switch (id) {
    case 'database':
      return 'Database';
    case 'worker':
      return 'Runtime worker';
    case 'local_engine':
      return 'Local engine';
    case 'mcp_files':
      return 'Files MCP server';
    case 'mcp_system':
      return 'System MCP server';
    case 'scheduler':
      return 'Automation scheduler';
    case 'maintenance':
      return 'Maintenance loop';
    case 'blind_relay':
      return 'Private Relay';
    default:
      if (id.startsWith('watch:')) {
        return 'Watch · ${id.substring('watch:'.length)}';
      }
      return id;
  }
}

/// Short label for overall backend readiness.
String readinessStatusLabel(BackendReadinessStatus status) {
  return switch (status) {
    BackendReadinessStatus.ready => 'Ready',
    BackendReadinessStatus.starting => 'Starting',
    BackendReadinessStatus.degraded => 'Degraded',
    BackendReadinessStatus.unhealthy => 'Unhealthy',
    BackendReadinessStatus.unspecified => 'Connected',
  };
}

/// Short label for a component's state.
String componentStateLabel(ComponentHealthState state) {
  return switch (state) {
    ComponentHealthState.ready => 'Ready',
    ComponentHealthState.starting => 'Starting',
    ComponentHealthState.paused => 'Paused',
    ComponentHealthState.degraded => 'Degraded',
    ComponentHealthState.error => 'Error',
    ComponentHealthState.unspecified => 'Unknown',
  };
}

/// Actionable remediation label separating restart-recoverable issues from
/// issues an operator must resolve.
String remediationLabel(HealthRemediation remediation) {
  return switch (remediation) {
    HealthRemediation.restartMayFix => 'Restart may fix',
    HealthRemediation.needsPerson => 'Action required',
    HealthRemediation.none || HealthRemediation.unspecified => '',
  };
}

/// Renders structured per-component health and explicit remediation in Beyond
/// Void / Earth-1610 workbench styling.
class ReadinessPanel extends StatelessWidget {
  const ReadinessPanel({
    super.key,
    required this.health,
    this.onRefresh,
    this.refreshing = false,
  });

  final BackendHealth health;
  final VoidCallback? onRefresh;
  final bool refreshing;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final overallTone = _readinessTone(health.readiness, health.ok, palette);
    return Container(
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border, width: 1.25),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Wrap(
            spacing: 10,
            runSpacing: 8,
            crossAxisAlignment: WrapCrossAlignment.center,
            alignment: WrapAlignment.spaceBetween,
            children: [
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Icon(
                    Icons.monitor_heart_outlined,
                    size: 16,
                    color: palette.cyan,
                  ),
                  const SizedBox(width: 8),
                  Text(
                    'System readiness',
                    style: TextStyle(
                      fontSize: 14,
                      fontWeight: FontWeight.w600,
                      color: palette.text,
                    ),
                  ),
                ],
              ),
              Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  _StatusBadge(
                    label: readinessStatusLabel(health.readiness),
                    tone: overallTone,
                    icon: _readinessIcon(health.readiness, health.ok),
                  ),
                  if (onRefresh != null) ...[
                    const SizedBox(width: 6),
                    IconButton(
                      key: const Key('readiness-refresh'),
                      tooltip: 'Refresh readiness',
                      onPressed: refreshing ? null : onRefresh,
                      icon: refreshing
                          ? SizedBox.square(
                              dimension: 16,
                              child: CircularProgressIndicator(
                                strokeWidth: 2,
                                color: palette.cyan,
                              ),
                            )
                          : Icon(
                              Icons.refresh,
                              size: 18,
                              color: palette.textMuted,
                            ),
                    ),
                  ],
                ],
              ),
            ],
          ),
          if (health.components.isNotEmpty) ...[
            const SizedBox(height: 12),
            for (var i = 0; i < health.components.length; i++) ...[
              if (i > 0) const SizedBox(height: 8),
              _ComponentRow(component: health.components[i], palette: palette),
            ],
          ],
        ],
      ),
    );
  }

  Color _readinessTone(
    BackendReadinessStatus status,
    bool ok,
    AppPalette palette,
  ) {
    return switch (status) {
      BackendReadinessStatus.ready => palette.success,
      BackendReadinessStatus.starting => palette.cyan,
      BackendReadinessStatus.degraded => palette.warning,
      BackendReadinessStatus.unhealthy => palette.danger,
      BackendReadinessStatus.unspecified =>
        ok ? palette.success : palette.danger,
    };
  }

  IconData _readinessIcon(BackendReadinessStatus status, bool ok) {
    return switch (status) {
      BackendReadinessStatus.ready => Icons.check_circle_outline,
      BackendReadinessStatus.starting => Icons.hourglass_top_outlined,
      BackendReadinessStatus.degraded => Icons.warning_amber_outlined,
      BackendReadinessStatus.unhealthy => Icons.error_outline,
      BackendReadinessStatus.unspecified =>
        ok ? Icons.check_circle_outline : Icons.error_outline,
    };
  }
}

class _ComponentRow extends StatelessWidget {
  const _ComponentRow({required this.component, required this.palette});

  final ComponentHealth component;
  final AppPalette palette;

  @override
  Widget build(BuildContext context) {
    final tone = switch (component.state) {
      ComponentHealthState.ready => palette.success,
      ComponentHealthState.starting => palette.cyan,
      ComponentHealthState.paused => palette.violet,
      ComponentHealthState.degraded => palette.warning,
      ComponentHealthState.error => palette.danger,
      ComponentHealthState.unspecified => palette.textMuted,
    };
    final icon = switch (component.state) {
      ComponentHealthState.ready => Icons.check_circle_outline,
      ComponentHealthState.starting => Icons.hourglass_top_outlined,
      ComponentHealthState.paused => Icons.pause_circle_outline,
      ComponentHealthState.degraded => Icons.warning_amber_outlined,
      ComponentHealthState.error => Icons.error_outline,
      ComponentHealthState.unspecified => Icons.help_outline,
    };
    final remedy = remediationLabel(component.remediation);
    final showDetails =
        component.state != ComponentHealthState.ready &&
        component.summary.isNotEmpty;

    final isDegradedOrError =
        component.state == ComponentHealthState.error ||
        component.state == ComponentHealthState.degraded;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      decoration: BoxDecoration(
        color: isDegradedOrError
            ? Color.alphaBlend(
                tone.withValues(alpha: palette.isDark ? 0.14 : 0.09),
                palette.raised,
              )
            : palette.raised,
        borderRadius: BorderRadius.circular(9),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: 8,
            runSpacing: 6,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(
                componentHealthDisplayName(component.id),
                style: TextStyle(
                  fontSize: 13,
                  fontWeight: FontWeight.w600,
                  color: palette.text,
                ),
              ),
              _StatusBadge(
                label: componentStateLabel(component.state),
                tone: tone,
                icon: icon,
              ),
              if (remedy.isNotEmpty)
                _StatusBadge(
                  label: remedy,
                  tone:
                      component.remediation == HealthRemediation.needsPerson
                      ? palette.danger
                      : palette.warning,
                  icon:
                      component.remediation == HealthRemediation.needsPerson
                      ? Icons.build_outlined
                      : Icons.restart_alt_outlined,
                ),
            ],
          ),
          if (showDetails) ...[
            const SizedBox(height: 6),
            Text(
              component.summary,
              style: TextStyle(
                fontSize: 12,
                height: 1.4,
                color: palette.textMuted,
              ),
            ),
          ],
        ],
      ),
    );
  }
}

class _StatusBadge extends StatelessWidget {
  const _StatusBadge({
    required this.label,
    required this.tone,
    required this.icon,
  });

  final String label;
  final Color tone;
  final IconData icon;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final fill = Color.alphaBlend(
      tone.withValues(alpha: palette.isDark ? 0.12 : 0.08),
      palette.surface,
    );
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
      decoration: BoxDecoration(
        color: fill,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: tone.withValues(alpha: 0.35)),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(icon, size: 12.5, color: tone),
          const SizedBox(width: 4),
          Flexible(
            child: Text(
              label,
              style: TextStyle(
                fontSize: 11.5,
                fontWeight: FontWeight.w600,
                color: tone,
              ),
            ),
          ),
        ],
      ),
    );
  }
}
