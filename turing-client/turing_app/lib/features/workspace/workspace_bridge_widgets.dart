import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../l10n/generated/app_localizations.dart';

const TextStyle workspaceMonoStyle = TextStyle(
  fontFamily: 'Menlo',
  fontFamilyFallback: ['monospace'],
  fontSize: 12,
);

const List<FontFeature> workspaceTabularFigures = [
  FontFeature.tabularFigures(),
];

String formatWorkspaceUtc(AppLocalizations l10n, DateTime timestamp) {
  final utc = timestamp.toUtc();
  final date =
      '${utc.year.toString().padLeft(4, '0')}-'
      '${utc.month.toString().padLeft(2, '0')}-'
      '${utc.day.toString().padLeft(2, '0')}';
  final time =
      '${utc.hour.toString().padLeft(2, '0')}:'
      '${utc.minute.toString().padLeft(2, '0')}:'
      '${utc.second.toString().padLeft(2, '0')}';
  return l10n.auditTimestampUtc(date, time);
}

class WorkspaceTagChip extends StatelessWidget {
  const WorkspaceTagChip({
    super.key,
    required this.label,
    required this.color,
    this.monospace = false,
  });

  final String label;
  final Color color;
  final bool monospace;

  @override
  Widget build(BuildContext context) {
    final resolved = AppColors.of(context).resolveSemantic(color);
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 4),
      decoration: BoxDecoration(
        color: resolved.withValues(alpha: 0.13),
        borderRadius: BorderRadius.circular(20),
      ),
      child: Text(
        label,
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
        style: TextStyle(
          fontSize: 11.5,
          fontWeight: FontWeight.w600,
          fontFamily: monospace ? 'Menlo' : null,
          fontFamilyFallback: monospace ? const ['monospace'] : null,
          color: resolved,
        ),
      ),
    );
  }
}
