import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';

/// Builds a [MarkdownStyleSheet] from material_ui's [ThemeData] and
/// [AppPalette], applying TuringAgent's Chromatic Ink Workbench token styling
/// (cyan links, Menlo raised code wells, flat ultraviolet-bordered blockquotes,
/// and border-keyed tables/rules) consistently across both dark and light
/// appearances.
MarkdownStyleSheet markdownStyleSheetFromTheme(ThemeData theme) {
  final palette = theme.brightness == Brightness.dark
      ? const AppPalette.dark()
      : const AppPalette.light();
  final body = theme.textTheme.bodyMedium!;
  final fontSize = body.fontSize ?? 14;
  return MarkdownStyleSheet(
    a: TextStyle(
      color: palette.cyan,
      decoration: TextDecoration.underline,
      decorationColor: palette.cyan.withValues(alpha: 0.55),
    ),
    p: body,
    pPadding: EdgeInsets.zero,
    code: body.copyWith(
      backgroundColor: palette.raised,
      fontFamily: 'Menlo',
      fontFamilyFallback: const ['monospace'],
      fontSize: fontSize * 0.88,
    ),
    h1: theme.textTheme.headlineSmall,
    h1Padding: EdgeInsets.zero,
    h2: theme.textTheme.titleLarge,
    h2Padding: EdgeInsets.zero,
    h3: theme.textTheme.titleMedium,
    h3Padding: EdgeInsets.zero,
    h4: theme.textTheme.bodyLarge,
    h4Padding: EdgeInsets.zero,
    h5: theme.textTheme.bodyLarge,
    h5Padding: EdgeInsets.zero,
    h6: theme.textTheme.bodyLarge,
    h6Padding: EdgeInsets.zero,
    em: const TextStyle(fontStyle: FontStyle.italic),
    strong: const TextStyle(fontWeight: FontWeight.w600),
    del: const TextStyle(decoration: TextDecoration.lineThrough),
    blockquote: body,
    img: body,
    checkbox: body.copyWith(color: palette.brand),
    blockSpacing: 10.0,
    listIndent: 24.0,
    listBullet: body,
    listBulletPadding: const EdgeInsets.only(right: 4),
    tableHead: body.copyWith(fontWeight: FontWeight.w600),
    tableBody: body,
    tableHeadAlign: TextAlign.left,
    tablePadding: const EdgeInsets.only(bottom: 6.0),
    tableBorder: TableBorder.all(color: palette.border),
    tableColumnWidth: const FlexColumnWidth(),
    tableCellsPadding: const EdgeInsets.symmetric(horizontal: 10, vertical: 7),
    tableCellsDecoration: const BoxDecoration(),
    blockquotePadding: const EdgeInsets.fromLTRB(14, 10, 14, 10),
    blockquoteDecoration: BoxDecoration(
      color: palette.raised,
      border: Border.all(
        color: palette.violet.withValues(alpha: palette.isDark ? 0.42 : 0.32),
        width: 1.25,
      ),
      borderRadius: BorderRadius.circular(8),
    ),
    codeblockPadding: const EdgeInsets.all(14.0),
    codeblockDecoration: BoxDecoration(
      color: palette.raised,
      borderRadius: BorderRadius.circular(8.0),
      border: Border.all(color: palette.border, width: 1.25),
    ),
    horizontalRuleDecoration: BoxDecoration(
      border: Border(top: BorderSide(width: 1.0, color: palette.border)),
    ),
  );
}
