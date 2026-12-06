import 'dart:math' as math;

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/app.dart';
import 'package:turing_flutter_app/constants/app_colors.dart';
import 'package:turing_flutter_app/features/chat/markdown_style.dart';
import 'package:turing_flutter_app/features/workspace/workspace_pages.dart';
import 'package:turing_flutter_app/logic/theme_logic.dart';
import 'package:turing_flutter_app/networking/auth_storage.dart';
import 'package:turing_flutter_app/ui/widgets/spiderverse_backdrop.dart';
import 'package:turing_flutter_app/ui/widgets/turing_mark.dart';

double _linearChannel(double channel) => channel <= 0.03928
    ? channel / 12.92
    : math.pow((channel + 0.055) / 1.055, 2.4).toDouble();

double _relativeLuminance(Color color) {
  final r = _linearChannel(color.r);
  final g = _linearChannel(color.g);
  final b = _linearChannel(color.b);
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

double _contrastRatio(Color foreground, Color background) {
  final l1 = _relativeLuminance(foreground);
  final l2 = _relativeLuminance(background);
  final lighter = math.max(l1, l2);
  final darker = math.min(l1, l2);
  return (lighter + 0.05) / (darker + 0.05);
}

void main() {
  group('AppPalette WCAG AA contrast', () {
    for (final (name, palette) in [
      ('dark', const AppPalette.dark()),
      ('light', const AppPalette.light()),
    ]) {
      test('$name palette text, action, and semantic tokens meet 4.5:1', () {
        final pairs = <(String, Color, Color)>[
          ('text on background', palette.text, palette.background),
          ('text on surface', palette.text, palette.surface),
          ('text on raised', palette.text, palette.raised),
          ('textMuted on background', palette.textMuted, palette.background),
          ('textMuted on surface', palette.textMuted, palette.surface),
          ('textMuted on raised', palette.textMuted, palette.raised),
          ('brand on background', palette.brand, palette.background),
          ('brand on surface', palette.brand, palette.surface),
          ('brand on raised', palette.brand, palette.raised),
          ('onBrand on brandFill', palette.onBrand, palette.brandFill),
          ('cyan on background', palette.cyan, palette.background),
          ('cyan on surface', palette.cyan, palette.surface),
          ('cyan on raised', palette.cyan, palette.raised),
          (
            'cyan on 13% tint chip',
            palette.cyan,
            Color.alphaBlend(
              palette.cyan.withValues(alpha: 0.13),
              palette.surface,
            ),
          ),
          ('success on surface', palette.success, palette.surface),
          ('success on raised', palette.success, palette.raised),
          (
            'success on 13% tint chip',
            palette.success,
            Color.alphaBlend(
              palette.success.withValues(alpha: 0.13),
              palette.surface,
            ),
          ),
          ('warning on surface', palette.warning, palette.surface),
          ('warning on raised', palette.warning, palette.raised),
          (
            'warning on 13% tint chip',
            palette.warning,
            Color.alphaBlend(
              palette.warning.withValues(alpha: 0.13),
              palette.surface,
            ),
          ),
          ('danger on surface', palette.danger, palette.surface),
          ('danger on raised', palette.danger, palette.raised),
          (
            'danger on 13% tint chip',
            palette.danger,
            Color.alphaBlend(
              palette.danger.withValues(alpha: 0.13),
              palette.surface,
            ),
          ),
          (
            'onErrorContainer on errorContainer',
            palette.onErrorContainer,
            palette.errorContainer,
          ),
        ];

        for (final (label, fg, bg) in pairs) {
          final ratio = _contrastRatio(fg, bg);
          expect(
            ratio,
            greaterThanOrEqualTo(4.5),
            reason:
                '$name $label contrast was ${ratio.toStringAsFixed(2)}:1, '
                'below WCAG AA 4.5:1',
          );
        }
      });
    }

    test('resolveSemantic maps AppColors tokens per brightness', () {
      const dark = AppPalette.dark();
      const light = AppPalette.light();
      const custom = Color(0xFF123456);

      expect(dark.resolveSemantic(AppColors.brand), AppColors.brand);
      expect(dark.resolveSemantic(AppColors.success), AppColors.success);
      expect(dark.resolveSemantic(AppColors.warning), AppColors.warning);
      expect(dark.resolveSemantic(AppColors.danger), AppColors.danger);
      expect(dark.resolveSemantic(custom), custom);

      expect(light.resolveSemantic(AppColors.brand), AppColors.lightBrand);
      expect(light.resolveSemantic(AppColors.running), AppColors.lightCyan);
      expect(light.resolveSemantic(AppColors.cyan), AppColors.lightCyan);
      expect(light.resolveSemantic(AppColors.success), AppColors.lightSuccess);
      expect(light.resolveSemantic(AppColors.warning), AppColors.lightWarning);
      expect(light.resolveSemantic(AppColors.danger), AppColors.lightDanger);
      expect(light.resolveSemantic(custom), custom);
    });
  });

  group('markdownStyleSheetFromTheme', () {
    for (final brightness in [Brightness.dark, Brightness.light]) {
      test('blockquote and links are high-contrast in $brightness mode', () {
        final palette = brightness == Brightness.dark
            ? const AppPalette.dark()
            : const AppPalette.light();
        final theme = ThemeData(
          brightness: brightness,
          textTheme: TextTheme(
            bodyMedium: TextStyle(fontSize: 14, color: palette.text),
          ),
        );

        final sheet = markdownStyleSheetFromTheme(theme);
        final quoteBox = sheet.blockquoteDecoration as BoxDecoration;
        final hrBox = sheet.horizontalRuleDecoration as BoxDecoration;

        expect(quoteBox.color, isNot(Colors.blue.shade100));
        expect(
          _contrastRatio(sheet.blockquote!.color!, quoteBox.color!),
          greaterThanOrEqualTo(4.5),
        );
        expect(sheet.a!.color, palette.cyan);
        expect((hrBox.border as Border).top.width, 1.0);
      });
    }
  });

  group('Spider-Verse x Turing visual primitives', () {
    testWidgets('TuringMark, ChromaticHairline, and SpiderVerseBackdrop paint cleanly', (
      tester,
    ) async {
      for (final theme in [ThemeData.dark(), ThemeData.light()]) {
        await tester.pumpWidget(
          MaterialApp(
            theme: theme,
            home: const Scaffold(
              body: Column(
                children: [
                  ChromaticHairline(),
                  Expanded(
                    child: SpiderVerseBackdrop(
                      child: Center(child: TuringMark(size: 48)),
                    ),
                  ),
                ],
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.byType(ChromaticHairline), findsOneWidget);
        expect(find.byType(SpiderVerseBackdrop), findsOneWidget);
        expect(find.byType(TuringMark), findsOneWidget);
        expect(tester.takeException(), isNull);
      }
    });
  });

  group('TuringApp theme states and WorkspaceNotice light resolution', () {
    testWidgets('disabled Switch and Checkbox resolve distinct colors', (
      tester,
    ) async {
      final originalMode = ThemeLogic().mode.value;
      addTearDown(() => ThemeLogic().mode.value = originalMode);

      for (final mode in [ThemeMode.dark, ThemeMode.light]) {
        ThemeLogic().mode.value = mode;
        await tester.pumpWidget(
          const TuringApp(authStorage: _EmptyAuthStorage()),
        );
        await tester.pumpAndSettle();

        final theme = Theme.of(
          tester.element(find.text('Project Turing Settings')),
        );
        final switchTheme = theme.switchTheme;
        final checkboxTheme = theme.checkboxTheme;

        expect(
          switchTheme.trackColor!.resolve({
            WidgetState.selected,
            WidgetState.disabled,
          }),
          isNot(switchTheme.trackColor!.resolve({WidgetState.selected})),
        );
        expect(
          switchTheme.thumbColor!.resolve({
            WidgetState.selected,
            WidgetState.disabled,
          }),
          isNot(switchTheme.thumbColor!.resolve({WidgetState.selected})),
        );
        expect(
          checkboxTheme.fillColor!.resolve({
            WidgetState.selected,
            WidgetState.disabled,
          }),
          isNot(checkboxTheme.fillColor!.resolve({WidgetState.selected})),
        );
        expect(
          _contrastRatio(theme.colorScheme.onError, theme.colorScheme.error),
          greaterThanOrEqualTo(4.5),
        );
      }
    });

    testWidgets('WorkspaceNotice resolves light-mode WCAG AA semantic icons', (
      tester,
    ) async {
      await tester.pumpWidget(
        MaterialApp(
          theme: ThemeData.light(),
          home: const Scaffold(
            body: Column(
              children: [
                WorkspaceNotice(
                  icon: Icons.warning_amber_outlined,
                  title: 'Warn',
                  body: 'Warning detail',
                  tone: AppColors.warning,
                ),
                WorkspaceNotice(
                  icon: Icons.error_outline,
                  title: 'Err',
                  body: 'Error detail',
                  tone: AppColors.danger,
                ),
                WorkspaceNotice(
                  icon: Icons.check_circle_outline,
                  title: 'Ok',
                  body: 'Success detail',
                  tone: AppColors.success,
                ),
              ],
            ),
          ),
        ),
      );

      const light = AppPalette.light();
      expect(
        tester.widget<Icon>(find.byIcon(Icons.warning_amber_outlined)).color,
        light.warning,
      );
      expect(
        tester.widget<Icon>(find.byIcon(Icons.error_outline)).color,
        light.danger,
      );
      expect(
        tester.widget<Icon>(find.byIcon(Icons.check_circle_outline)).color,
        light.success,
      );
    });
  });
}

class _EmptyAuthStorage implements ClientAuthStorage {
  const _EmptyAuthStorage();

  @override
  Future<String?> readApiKey() async => null;

  @override
  Future<String?> readBackendUrl() async => null;

  @override
  Future<String?> readModelProvider() async => null;

  @override
  Future<void> save({
    required String backendUrl,
    required String apiKey,
  }) async {}

  @override
  Future<void> saveModelProvider(String provider) async {}
}
