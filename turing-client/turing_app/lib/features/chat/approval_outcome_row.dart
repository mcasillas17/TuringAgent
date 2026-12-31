import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/message.dart';

/// Compact, non-interactive timeline indicator recording the outcome of a
/// resolved tool approval in its chronological position (EVT-001).
class ApprovalOutcomeRow extends StatelessWidget {
  const ApprovalOutcomeRow({
    super.key,
    required this.toolName,
    required this.status,
  });

  final String toolName;
  final TranscriptApprovalStatus status;

  String get _label {
    switch (status) {
      case TranscriptApprovalStatus.approved:
      case TranscriptApprovalStatus.consumed:
        return 'Approval granted: $toolName';
      case TranscriptApprovalStatus.denied:
        return 'Approval denied: $toolName';
      case TranscriptApprovalStatus.expired:
        return 'Approval expired: $toolName';
      case TranscriptApprovalStatus.pending:
      case TranscriptApprovalStatus.unknown:
        return 'Approval recorded: $toolName';
    }
  }

  IconData get _icon {
    switch (status) {
      case TranscriptApprovalStatus.approved:
      case TranscriptApprovalStatus.consumed:
        return Icons.verified_user_outlined;
      case TranscriptApprovalStatus.denied:
        return Icons.gpp_bad_outlined;
      case TranscriptApprovalStatus.expired:
        return Icons.schedule_outlined;
      case TranscriptApprovalStatus.pending:
      case TranscriptApprovalStatus.unknown:
        return Icons.shield_outlined;
    }
  }

  Color _color(AppPalette palette) {
    switch (status) {
      case TranscriptApprovalStatus.approved:
      case TranscriptApprovalStatus.consumed:
        return palette.success;
      case TranscriptApprovalStatus.denied:
        return palette.danger;
      case TranscriptApprovalStatus.expired:
        return palette.warning;
      case TranscriptApprovalStatus.pending:
      case TranscriptApprovalStatus.unknown:
        return palette.textMuted;
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final accent = _color(palette);
    final text = _label;
    return Semantics(
      container: true,
      liveRegion: true,
      label: text,
      child: ExcludeSemantics(
        child: Align(
          alignment: Alignment.centerLeft,
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 640),
            child: Padding(
              padding: const EdgeInsets.symmetric(vertical: 4, horizontal: 4),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Icon(_icon, size: 15, color: accent),
                  const SizedBox(width: 6),
                  Flexible(
                    child: Text(
                      text,
                      style: Theme.of(context).textTheme.bodySmall?.copyWith(
                        color: accent,
                        fontWeight: FontWeight.w500,
                      ),
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}
