import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';

/// Color-coded monospace unified diff viewer styled with Beyond Void /
/// Earth-1610 semantic tokens (`+` emerald, `-` crimson, `@@` rift cyan).
class UnifiedDiffView extends StatelessWidget {
  const UnifiedDiffView({
    super.key,
    required this.diff,
    this.emptyLabel = 'No changes.',
    this.maxHeight = 240,
  });

  final String diff;
  final String emptyLabel;
  final double maxHeight;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    if (diff.trim().isEmpty) {
      return Container(
        width: double.infinity,
        padding: const EdgeInsets.all(12),
        decoration: BoxDecoration(
          color: palette.raised,
          borderRadius: BorderRadius.circular(10),
          border: Border.all(color: palette.border),
        ),
        child: Text(
          emptyLabel,
          style: TextStyle(fontSize: 12.5, color: palette.textMuted),
        ),
      );
    }

    final lines = diff.split('\n');
    return Container(
      width: double.infinity,
      constraints: BoxConstraints(maxHeight: maxHeight),
      decoration: BoxDecoration(
        color: palette.background,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: palette.border),
      ),
      child: SingleChildScrollView(
        padding: const EdgeInsets.all(10),
        child: SelectionArea(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final line in lines)
                _DiffLine(line: line, palette: palette),
            ],
          ),
        ),
      ),
    );
  }
}

class _DiffLine extends StatelessWidget {
  const _DiffLine({required this.line, required this.palette});

  final String line;
  final AppPalette palette;

  @override
  Widget build(BuildContext context) {
    Color textColor = palette.textMuted;
    Color? bgColor;
    if (line.startsWith('+++') || line.startsWith('---')) {
      textColor = palette.violet;
    } else if (line.startsWith('@@')) {
      textColor = palette.cyan;
      bgColor = palette.cyan.withValues(alpha: 0.08);
    } else if (line.startsWith('+')) {
      textColor = palette.success;
      bgColor = palette.success.withValues(alpha: 0.10);
    } else if (line.startsWith('-')) {
      textColor = palette.danger;
      bgColor = palette.danger.withValues(alpha: 0.10);
    } else {
      textColor = palette.text;
    }
    return Container(
      color: bgColor,
      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1),
      child: Text(
        line.isEmpty ? ' ' : line,
        style: TextStyle(
          fontSize: 12,
          height: 1.45,
          fontFamily: 'Menlo',
          fontFamilyFallback: const ['monospace'],
          color: textColor,
        ),
      ),
    );
  }
}
