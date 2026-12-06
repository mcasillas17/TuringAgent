import 'package:flutter_markdown/flutter_markdown.dart';
import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';

/// The style sheet flutter_markdown's `MarkdownStyleSheet.fromTheme` builds,
/// built from material_ui's [ThemeData] and [AppPalette] instead.
///
/// flutter_markdown still reads the theme through the framework's deprecated
/// `package:flutter/material.dart`, which cannot see the material_ui theme
/// this app installs. On its own it therefore styles markdown from the
/// default light theme, which in dark mode is dark text on a dark surface.
/// Every [MarkdownBody] passes this sheet (or one merged onto it), so the app's
/// theme decides the text and block styles in both dark and light appearances.
/// What flutter_markdown draws with its own legacy widgets still follows the
/// light default: the scrollbar of a code block and, on Linux and Windows, the
/// selection context menu. Remove this once the markdown package moves to
/// material_ui.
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
    blockquotePadding: const EdgeInsets.fromLTRB(12, 8, 12, 8),
    blockquoteDecoration: BoxDecoration(
      color: palette.surface,
      border: Border(
        left: BorderSide(color: palette.brand.withValues(alpha: 0.75), width: 3),
      ),
      borderRadius: const BorderRadius.only(
        topRight: Radius.circular(6),
        bottomRight: Radius.circular(6),
      ),
    ),
    codeblockPadding: const EdgeInsets.all(12.0),
    codeblockDecoration: BoxDecoration(
      color: palette.raised,
      borderRadius: BorderRadius.circular(8.0),
      border: Border.all(color: palette.border),
    ),
    horizontalRuleDecoration: BoxDecoration(
      border: Border(top: BorderSide(width: 1.0, color: palette.border)),
    ),
  );
}
