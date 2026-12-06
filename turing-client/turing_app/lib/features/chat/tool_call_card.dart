import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';

/// Lifecycle status of a model-driven tool call, mirrored from the
/// `tool.call.*` stream events emitted by the agent runtime.
enum ToolCallStatus { running, completed, failed, denied }

/// Presentational card that renders a single tool call's status inline in the
/// chat. Display-only: it takes plain values and holds no gRPC state (mirrors
/// [ApprovalCard], which keeps its interactive callbacks in the parent screen).
class ToolCallCard extends StatelessWidget {
  const ToolCallCard({
    super.key,
    required this.toolName,
    required this.status,
    this.serverName,
    this.error,
  });

  final String toolName;
  final ToolCallStatus status;
  final String? serverName;
  final String? error;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final palette = AppColors.of(context);
    final statusColor = _statusColor(palette);
    final hasServer = serverName != null && serverName!.isNotEmpty;
    final hasError =
        (status == ToolCallStatus.failed || status == ToolCallStatus.denied) &&
        (error?.isNotEmpty ?? false);
    final qualifiedName = hasServer ? '$serverName / $toolName' : toolName;
    final semanticsLabel =
        'Tool call $qualifiedName: $_statusLabel'
        '${hasError ? '. Error: $error' : ''}';

    return Semantics(
      container: true,
      // The card is relabelled in place when the call resolves (running ->
      // completed/failed/denied) with no structural list change, which screen
      // readers do not announce on their own. Marking it live means a user who
      // has already moved focus past the card still hears the outcome.
      liveRegion: true,
      label: semanticsLabel,
      child: ExcludeSemantics(
        child: Align(
          alignment: Alignment.centerLeft,
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 640),
            child: Card(
              color: palette.surface,
              margin: const EdgeInsets.symmetric(vertical: 4),
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(10),
                side: BorderSide(
                  color: hasError
                      ? palette.danger.withValues(alpha: 0.45)
                      : status == ToolCallStatus.running
                      ? palette.cyan.withValues(alpha: 0.45)
                      : palette.border,
                  width: 1.25,
                ),
              ),
              child: Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: 14,
                  vertical: 10,
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        _leading(palette),
                        const SizedBox(width: 10),
                        Flexible(
                          child: Text(
                            toolName,
                            style: theme.textTheme.bodyMedium?.copyWith(
                              fontFamily: 'Menlo',
                              fontFamilyFallback: const ['monospace'],
                              fontSize: 13,
                              fontWeight: FontWeight.w500,
                              color: palette.text,
                            ),
                          ),
                        ),
                        const SizedBox(width: 8),
                        Container(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 8,
                            vertical: 2,
                          ),
                          decoration: BoxDecoration(
                            color: statusColor.withValues(alpha: 0.13),
                            borderRadius: BorderRadius.circular(20),
                          ),
                          child: Text(
                            _statusLabel,
                            style: theme.textTheme.labelSmall?.copyWith(
                              color: statusColor,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                        ),
                      ],
                    ),
                    if (hasServer)
                      Padding(
                        padding: const EdgeInsets.only(left: 28, top: 3),
                        child: Text(
                          serverName!,
                          style: theme.textTheme.bodySmall?.copyWith(
                            color: palette.textMuted,
                          ),
                        ),
                      ),
                    if (hasError)
                      Padding(
                        padding: const EdgeInsets.only(left: 28, top: 4),
                        child: Text(
                          error!,
                          style: theme.textTheme.bodySmall?.copyWith(
                            color: palette.danger,
                          ),
                        ),
                      ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }

  String get _statusLabel {
    switch (status) {
      case ToolCallStatus.running:
        return 'Running';
      case ToolCallStatus.completed:
        return 'Completed';
      case ToolCallStatus.failed:
        return 'Failed';
      case ToolCallStatus.denied:
        return 'Denied';
    }
  }

  Color _statusColor(AppPalette palette) {
    switch (status) {
      case ToolCallStatus.running:
        return palette.cyan;
      case ToolCallStatus.completed:
        return palette.success;
      case ToolCallStatus.failed:
      case ToolCallStatus.denied:
        return palette.danger;
    }
  }

  Widget _leading(AppPalette palette) {
    switch (status) {
      case ToolCallStatus.running:
        return SizedBox(
          width: 18,
          height: 18,
          child: CircularProgressIndicator(
            strokeWidth: 2,
            color: palette.cyan,
          ),
        );
      case ToolCallStatus.completed:
        return Icon(
          Icons.check_circle_outline,
          size: 18,
          color: palette.success,
        );
      case ToolCallStatus.failed:
        return Icon(Icons.error_outline, size: 18, color: palette.danger);
      case ToolCallStatus.denied:
        return Icon(Icons.block, size: 18, color: palette.danger);
    }
  }
}
