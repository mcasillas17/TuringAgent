import 'dart:async';
import 'dart:io';
import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/app.dart';
import 'package:turing_flutter_app/constants/app_colors.dart';
import 'package:turing_flutter_app/features/approvals/approval_card.dart';
import 'package:turing_flutter_app/features/chat/chat_screen.dart';
import 'package:turing_flutter_app/features/chat/markdown_style.dart';
import 'package:turing_flutter_app/features/setup/setup_flow_screen.dart';
import 'package:turing_flutter_app/features/workspace/team_section.dart';
import 'package:turing_flutter_app/features/workspace/workspace_pages.dart';
import 'package:turing_flutter_app/l10n/app_localizations_delegates.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/logic/theme_logic.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/agent_profile.dart';
import 'package:turing_flutter_app/models/approval.dart';
import 'package:turing_flutter_app/models/delegation.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/model_provider.dart';
import 'package:turing_flutter_app/models/remote_egress.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_deletion.dart';
import 'package:turing_flutter_app/models/session_page.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/auth_storage.dart';
import 'package:turing_flutter_app/networking/event_source.dart';
import 'package:turing_flutter_app/networking/grpc_client.dart';
import 'package:turing_flutter_app/ui/widgets/spiderverse_backdrop.dart';
import 'package:turing_flutter_app/ui/widgets/turing_mark.dart';

import '../support/no_automations_api.dart';
import '../support/no_external_agents_api.dart';
import '../support/no_integrations_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_telemetry_api.dart';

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
          ('violet on background', palette.violet, palette.background),
          ('violet on surface', palette.violet, palette.surface),
          ('violet on raised', palette.violet, palette.raised),
          (
            'violet on 13% tint chip',
            palette.violet,
            Color.alphaBlend(
              palette.violet.withValues(alpha: 0.13),
              palette.surface,
            ),
          ),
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
      expect(dark.resolveSemantic(AppColors.violet), AppColors.violet);
      expect(dark.resolveSemantic(AppColors.success), AppColors.success);
      expect(dark.resolveSemantic(AppColors.warning), AppColors.warning);
      expect(dark.resolveSemantic(AppColors.danger), AppColors.danger);
      expect(dark.resolveSemantic(custom), custom);

      expect(light.resolveSemantic(AppColors.brand), AppColors.lightBrand);
      expect(light.resolveSemantic(AppColors.violet), AppColors.lightViolet);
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
        expect(quoteBox.border, isA<Border>());
        final quoteBorder = quoteBox.border! as Border;
        expect(quoteBorder.isUniform, isTrue);
        expect(
          _contrastRatio(sheet.blockquote!.color!, quoteBox.color!),
          greaterThanOrEqualTo(4.5),
        );
        expect(sheet.a!.color, palette.cyan);
        expect((hrBox.border as Border).top.width, 1.0);
      });
    }

    test('opaque user bubble fill meets WCAG AA in dark and light modes', () {
      for (final palette in const [AppPalette.dark(), AppPalette.light()]) {
        final fill = palette.userBubbleFill;
        expect(fill.a, 1.0);
        expect(_contrastRatio(palette.text, fill), greaterThanOrEqualTo(4.5));
      }
    });

    test(
      'ApprovalCard diff styling treats ---/+++ inside hunks as diff lines',
      () {
        const palette = AppPalette.dark();
        const base = TextStyle(color: AppColors.darkText);
        const diff =
            '--- a/query.sql\n'
            '+++ b/query.sql\n'
            '@@ -1,2 +1,2 @@\n'
            '--- old sql comment\n'
            '+++ new banner\n'
            ' SELECT 1;';
        final span = ApprovalCard.styledDiffSpan(diff, base, palette);
        final children = span.children!.cast<TextSpan>();

        expect(span.toPlainText(), diff);
        expect(children[0].style?.color, palette.textMuted);
        expect(children[1].style?.color, palette.textMuted);
        expect(children[2].style?.color, palette.cyan);
        expect(children[3].style?.color, palette.danger);
        expect(children[4].style?.color, palette.success);
        expect(children[5].style?.color, base.color);
      },
    );
  });

  group('Spider-Verse x Turing visual primitives', () {
    testWidgets(
      'TuringMark, ChromaticHairline, and SpiderVerseBackdrop paint cleanly',
      (tester) async {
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
      },
    );

    testWidgets(
      'TuringMark Sovereign Shutter paints pixels across dark, light, single-ink, and non-square bounds',
      (tester) async {
        Future<ByteData> renderPainter(
          CustomPainter painter,
          int width,
          int height,
        ) async {
          final recorder = ui.PictureRecorder();
          final canvas = Canvas(recorder);
          painter.paint(canvas, Size(width.toDouble(), height.toDouble()));
          final picture = recorder.endRecording();
          final image = await picture.toImage(width, height);
          final data = await image.toByteData(
            format: ui.ImageByteFormat.rawRgba,
          );
          image.dispose();
          picture.dispose();
          return data!;
        }

        Color pixelAt(ByteData data, int width, int x, int y) {
          final i = (y * width + x) * 4;
          return Color.fromARGB(
            data.getUint8(i + 3),
            data.getUint8(i),
            data.getUint8(i + 1),
            data.getUint8(i + 2),
          );
        }

        Future<CustomPainter> pumpAndGetPainter(
          ThemeData theme,
          TuringMark mark,
        ) async {
          await tester.pumpWidget(
            MaterialApp(
              theme: theme,
              home: Scaffold(body: Center(child: mark)),
            ),
          );
          await tester.pumpAndSettle();
          expect(tester.takeException(), isNull);
          return tester
              .widget<CustomPaint>(
                find.descendant(
                  of: find.byType(TuringMark),
                  matching: find.byType(CustomPaint),
                ),
              )
              .painter!;
        }

        // Zero-size safety guard.
        final zeroPainter = await pumpAndGetPainter(
          ThemeData.dark(),
          const TuringMark(size: 0),
        );
        final recorder = ui.PictureRecorder();
        zeroPainter.paint(Canvas(recorder), Size.zero);
        recorder.endRecording().dispose();

        final darkPainter = await pumpAndGetPainter(
          ThemeData.dark(),
          const TuringMark(size: 128),
        );
        final lightPainter = await pumpAndGetPainter(
          ThemeData.light(),
          const TuringMark(size: 128),
        );
        final monoPainter = await pumpAndGetPainter(
          ThemeData.dark(),
          const TuringMark(size: 128, color: Color(0xFF00E5FF)),
        );
        final monoLightPainter = await pumpAndGetPainter(
          ThemeData.light(),
          const TuringMark(size: 128, color: Color(0xFF00E5FF)),
        );

        // Repaint contract: theme changes repaint color mode, not fixed single-ink mode.
        expect(lightPainter.shouldRepaint(darkPainter), isTrue);
        expect(darkPainter.shouldRepaint(darkPainter), isFalse);
        expect(monoPainter.shouldRepaint(darkPainter), isTrue);
        expect(monoLightPainter.shouldRepaint(monoPainter), isFalse);

        // Real rendered pixel assertions (ensures paint() is non-empty and exact).
        await tester.runAsync(() async {
          final darkBytes = await renderPainter(darkPainter, 128, 128);
          final lightBytes = await renderPainter(lightPainter, 128, 128);
          final monoBytes = await renderPainter(monoPainter, 128, 128);

          // Center of the even-odd carved T cutout (64, 62) stays transparent in all modes.
          expect(pixelAt(darkBytes, 128, 64, 62).a, closeTo(0.0, 0.01));
          expect(pixelAt(lightBytes, 128, 64, 62).a, closeTo(0.0, 0.01));
          expect(pixelAt(monoBytes, 128, 64, 62).a, closeTo(0.0, 0.01));

          // Outside top-left corner stays transparent.
          expect(pixelAt(darkBytes, 128, 2, 2).a, closeTo(0.0, 0.01));

          // Emerald core above T bar (64, 46): luminous green-cyan in dark, deeper green in light.
          final darkCore = pixelAt(darkBytes, 128, 64, 46);
          final lightCore = pixelAt(lightBytes, 128, 64, 46);
          expect(darkCore.a, closeTo(1.0, 0.01));
          expect(darkCore.g, greaterThan(darkCore.r));
          expect(lightCore.a, closeTo(1.0, 0.01));
          expect(lightCore.g, greaterThan(lightCore.r));
          expect(darkCore, isNot(equals(lightCore)));

          // Amber consent sill at bottom (64, 115): warm gold/amber in both themes.
          final darkSill = pixelAt(darkBytes, 128, 64, 115);
          final lightSill = pixelAt(lightBytes, 128, 64, 115);
          expect(darkSill.a, closeTo(1.0, 0.01));
          expect(darkSill.r, greaterThan(darkSill.b));
          expect(lightSill.a, closeTo(1.0, 0.01));
          expect(lightSill.r, greaterThan(lightSill.b));

          // Port crimson-magenta blade (22, 58) & starboard cyan blade (104, 72).
          final darkPort = pixelAt(darkBytes, 128, 22, 58);
          final darkStarboard = pixelAt(darkBytes, 128, 104, 72);
          expect(darkPort.r, greaterThan(darkPort.g));
          expect(darkStarboard.b, greaterThan(darkStarboard.r));

          // Single-ink mode paints only the requested cyan ink.
          final monoCore = pixelAt(monoBytes, 128, 64, 46);
          expect(monoCore, equals(const Color(0xFF00E5FF)));

          // Non-square centering (200x100): horizontally centered 100x100 mark -> x=10 empty, x=100 painted.
          final wideBytes = await renderPainter(darkPainter, 200, 100);
          expect(pixelAt(wideBytes, 200, 10, 50).a, closeTo(0.0, 0.01));
          expect(pixelAt(wideBytes, 200, 100, 36).a, closeTo(1.0, 0.01));
          expect(pixelAt(wideBytes, 200, 100, 48).a, closeTo(0.0, 0.01));
        });
      },
    );

    test(
      'shipped Sovereign Shutter icon assets preserve platform invariants',
      () {
        // Canonical vector sources exist.
        for (final name in [
          'sovereign_shutter_dark.svg',
          'sovereign_shutter_light.svg',
          'sovereign_shutter_mono.svg',
          'app_icon.png',
        ]) {
          expect(
            File('assets/icon/$name').existsSync(),
            isTrue,
            reason: 'Expected assets/icon/$name to exist',
          );
        }

        List<File> visiblePngs(Directory dir) =>
            dir.listSync().whereType<File>().where((f) {
              final name = f.uri.pathSegments.last;
              return !name.startsWith('.') && name.endsWith('.png');
            }).toList();

        // Every iOS PNG must be opaque RGB (PNG IHDR color type 2, no alpha channel).
        final iosPngs = visiblePngs(
          Directory('ios/Runner/Assets.xcassets/AppIcon.appiconset'),
        );
        expect(iosPngs.length, equals(21));
        for (final png in iosPngs) {
          final bytes = png.readAsBytesSync();
          expect(bytes.length, greaterThan(30));
          // PNG signature (8) + IHDR length (4) + 'IHDR' (4) + width (4) + height (4) + bitDepth (1) + colorType (1)
          expect(
            bytes[25],
            equals(2),
            reason: 'iOS icon ${png.path} must be opaque RGB (color type 2)',
          );
        }

        // Every macOS PNG must carry an alpha channel (PNG IHDR color type 6) for the HIG squircle.
        final macPngs = visiblePngs(
          Directory('macos/Runner/Assets.xcassets/AppIcon.appiconset'),
        );
        expect(macPngs.length, equals(7));
        for (final png in macPngs) {
          final bytes = png.readAsBytesSync();
          expect(
            bytes[25],
            equals(6),
            reason: 'macOS icon ${png.path} must be RGBA (color type 6)',
          );
        }

        // Windows ICO header must carry 4 icon layers (16, 32, 48, 256).
        final icoBytes = File('windows/runner/resources/app_icon.ico')
            .readAsBytesSync();
        expect(icoBytes.length, greaterThan(22));
        final imageCount = icoBytes[4] | (icoBytes[5] << 8);
        expect(imageCount, equals(4));

        // Android 8+ adaptive icons prevent launchers from boxing the legacy
        // square icon inside a white plate; verify XML definitions and all 5
        // density RGBA foreground + Android 13+ monochrome layers.
        for (final resPath in [
          'android/app/src/main/res/drawable-v26/ic_launcher_background.xml',
          'android/app/src/main/res/mipmap-anydpi-v26/launcher_icon.xml',
          'android/app/src/main/res/mipmap-anydpi-v26/ic_launcher.xml',
        ]) {
          expect(
            File(resPath).existsSync(),
            isTrue,
            reason: 'Expected Android adaptive icon resource $resPath to exist',
          );
        }
        for (final bucket in [
          'mipmap-mdpi',
          'mipmap-hdpi',
          'mipmap-xhdpi',
          'mipmap-xxhdpi',
          'mipmap-xxxhdpi',
        ]) {
          for (final layer in [
            'launcher_icon_foreground.png',
            'launcher_icon_monochrome.png',
          ]) {
            final file = File('android/app/src/main/res/$bucket/$layer');
            expect(file.existsSync(), isTrue, reason: 'Missing ${file.path}');
            final bytes = file.readAsBytesSync();
            expect(
              bytes[25],
              equals(6),
              reason: '${file.path} must be transparent RGBA (color type 6)',
            );
          }
        }
      },
    );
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
          tester.element(find.byType(SetupFlowScreen)),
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

    test('ThemeLogic hydrates and persists theme mode via storage', () async {
      final originalMode = ThemeLogic().mode.value;
      addTearDown(() async {
        await ThemeLogic().attachStorage(const _EmptyAuthStorage());
        ThemeLogic().mode.value = originalMode;
      });

      final storage = _MemoryThemeStorage(savedTheme: 'light');
      await ThemeLogic().attachStorage(storage);
      expect(ThemeLogic().mode.value, ThemeMode.light);

      ThemeLogic().setThemeMode(ThemeMode.dark);
      expect(ThemeLogic().mode.value, ThemeMode.dark);
      expect(storage.savedTheme, 'dark');
    });

    test(
      'ThemeLogic.attachStorage does not overwrite a user toggle during read',
      () async {
        final originalMode = ThemeLogic().mode.value;
        addTearDown(() async {
          await ThemeLogic().attachStorage(const _EmptyAuthStorage());
          ThemeLogic().mode.value = originalMode;
        });

        ThemeLogic().mode.value = ThemeMode.dark;
        final slowRead = Completer<String?>();
        final storage = _SlowThemeStorage(slowRead.future);
        final attachFuture = ThemeLogic().attachStorage(storage);

        // Owner toggles while storage read is still in flight.
        ThemeLogic().setThemeMode(ThemeMode.light);
        expect(ThemeLogic().mode.value, ThemeMode.light);

        // Stale read completes with 'dark' and must NOT overwrite 'light'.
        slowRead.complete('dark');
        await attachFuture;
        expect(ThemeLogic().mode.value, ThemeMode.light);
        expect(storage.savedTheme, 'light');
      },
    );

    test(
      'ThemeLogic.attachStorage ignores an earlier attach after a newer one',
      () async {
        final originalMode = ThemeLogic().mode.value;
        addTearDown(() async {
          await ThemeLogic().attachStorage(const _EmptyAuthStorage());
          ThemeLogic().mode.value = originalMode;
        });

        ThemeLogic().mode.value = ThemeMode.dark;
        final olderRead = Completer<String?>();
        final newerRead = Completer<String?>();
        final olderFuture = ThemeLogic().attachStorage(
          _SlowThemeStorage(olderRead.future),
        );
        final newerFuture = ThemeLogic().attachStorage(
          _SlowThemeStorage(newerRead.future),
        );

        newerRead.complete('light');
        await newerFuture;
        expect(ThemeLogic().mode.value, ThemeMode.light);

        olderRead.complete('dark');
        await olderFuture;
        expect(ThemeLogic().mode.value, ThemeMode.light);
      },
    );
  });

  group('ChatScreen daily-driver UX upgrades', () {
    testWidgets(
      'clicking a starter prompt fills the composer without sending',
      (tester) async {
        final api = _ChatUxApi();
        final events = StreamController<TuringEvent>(sync: true);
        addTearDown(events.close);

        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: ChatScreen(
              sessionId: 'sess_1',
              apiClient: api,
              eventSource: _ChatUxEventSource(events.stream),
            ),
          ),
        );
        await tester.pumpAndSettle();

        await tester.tap(find.text('List sandbox files'));
        await tester.pump();

        final field = tester.widget<TextField>(find.byType(TextField));
        expect(field.controller!.text, 'List sandbox files');
        expect(api.sentContents, isEmpty);

        // A second chip tap must not overwrite an existing draft.
        await tester.tap(find.text('Check memory vault'));
        await tester.pump();
        expect(field.controller!.text, 'List sandbox files');
      },
    );

    testWidgets('assistant copy button copies reply text to Clipboard', (
      tester,
    ) async {
      String? copiedText;
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(SystemChannels.platform, (call) async {
            if (call.method == 'Clipboard.setData') {
              copiedText = (call.arguments as Map)['text'] as String?;
            }
            return null;
          });
      addTearDown(
        () => TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
            .setMockMethodCallHandler(SystemChannels.platform, null),
      );

      final api = _ChatUxApi()
        ..pages[null] = [
          Message(
            messageId: 'm1',
            role: 'assistant',
            content: 'Ready to copy this answer.',
            sequence: 1,
            createdAt: DateTime.utc(2026, 12, 1),
          ),
        ];
      final events = StreamController<TuringEvent>(sync: true);
      addTearDown(events.close);

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: ChatScreen(
            sessionId: 'sess_1',
            apiClient: api,
            eventSource: _ChatUxEventSource(events.stream),
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const ValueKey('assistant-copy-button')));
      await tester.pump();
      expect(copiedText, 'Ready to copy this answer.');
      expect(find.byIcon(Icons.check_rounded), findsOneWidget);

      await tester.pump(const Duration(milliseconds: 1600));
      expect(find.byIcon(Icons.content_copy_outlined), findsOneWidget);
    });

    testWidgets('Shift+Enter keeps draft open while plain Enter sends', (
      tester,
    ) async {
      final api = _ChatUxApi();
      final events = StreamController<TuringEvent>(sync: true);
      addTearDown(events.close);

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: ChatScreen(
            sessionId: 'sess_1',
            apiClient: api,
            eventSource: _ChatUxEventSource(events.stream),
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), 'First line');
      await tester.sendKeyDownEvent(LogicalKeyboardKey.shiftLeft);
      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.sendKeyUpEvent(LogicalKeyboardKey.shiftLeft);
      await tester.pump();
      expect(api.sentContents, isEmpty);

      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pump();
      expect(api.sentContents, ['First line']);
    });

    testWidgets('Enter ignores active IME composition and swallows repeats', (
      tester,
    ) async {
      final api = _ChatUxApi();
      final events = StreamController<TuringEvent>(sync: true);
      addTearDown(events.close);

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: ChatScreen(
            sessionId: 'sess_1',
            apiClient: api,
            eventSource: _ChatUxEventSource(events.stream),
          ),
        ),
      );
      await tester.pumpAndSettle();

      final field = tester.widget<TextField>(find.byType(TextField));
      await tester.tap(find.byType(TextField));
      await tester.pump();
      field.controller!.value = const TextEditingValue(
        text: 'nihon',
        selection: TextSelection.collapsed(offset: 5),
        composing: TextRange(start: 0, end: 5),
      );
      await tester.pump();

      await tester.sendKeyEvent(LogicalKeyboardKey.enter);
      await tester.pump();
      expect(
        api.sentContents,
        isEmpty,
        reason: 'Enter must not submit while IME composition is active',
      );

      // Clear composing and simulate held Enter repeat: only one send.
      field.controller!.value = const TextEditingValue(
        text: 'Ready',
        selection: TextSelection.collapsed(offset: 5),
      );
      await tester.pump();
      await tester.sendKeyDownEvent(LogicalKeyboardKey.enter);
      await tester.sendKeyRepeatEvent(LogicalKeyboardKey.enter);
      await tester.sendKeyUpEvent(LogicalKeyboardKey.enter);
      await tester.pump();
      expect(api.sentContents, ['Ready']);
    });

    testWidgets(
      'scrolling to the top of a full page reveals Load earlier messages and anchors uneven rows',
      (tester) async {
        final recent = List<Message>.generate(
          50,
          (i) => Message(
            messageId: 'm_${50 + i}',
            role: i.isEven ? 'user' : 'assistant',
            content: 'Recent message ${50 + i}',
            sequence: 50 + i,
            createdAt: DateTime.utc(2026, 12, 1, 0, i),
          ),
        );
        final older = List<Message>.generate(
          12,
          (i) => Message(
            messageId: 'm_${i + 1}',
            role: i.isEven ? 'user' : 'assistant',
            // Mix short single-line prompts with tall multi-paragraph replies.
            content: i.isEven
                ? 'Earlier prompt ${i + 1}'
                : List.filled(
                    6,
                    'Detailed multi-line earlier assistant reply ${i + 1} with extra context.',
                  ).join('\n\n'),
            sequence: i + 1,
            createdAt: DateTime.utc(2026, 11, 30, 0, i),
          ),
        );
        final api = _ChatUxApi()
          ..pages[null] = recent
          ..pages['m_50'] = older;
        final events = StreamController<TuringEvent>(sync: true);
        addTearDown(events.close);

        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: ChatScreen(
              sessionId: 'sess_1',
              apiClient: api,
              eventSource: _ChatUxEventSource(events.stream),
            ),
          ),
        );
        await tester.pumpAndSettle();

        // Scroll to the top of the loaded page where m_50 sits right under the header.
        final list = tester.widget<ListView>(find.byType(ListView));
        list.controller!.jumpTo(0);
        await tester.pump();

        expect(find.byKey(const Key('chat-load-earlier')), findsOneWidget);
        expect(find.text('Recent message 50'), findsOneWidget);
        await tester.tap(find.byKey(const Key('chat-load-earlier')));
        await tester.pumpAndSettle();

        expect(api.beforeCursors, ['m_50']);
        // The previously top-most message (m_50) remains anchored in view at
        // the top of the viewport despite uneven older row heights.
        expect(find.text('Recent message 50'), findsOneWidget);
        final anchorTop = tester.getTopLeft(find.text('Recent message 50')).dy;
        expect(anchorTop, lessThan(120));
        expect(find.byKey(const Key('chat-load-earlier')), findsNothing);
        list.controller!.jumpTo(0);
        await tester.pump();
        expect(find.text('Earlier prompt 1'), findsOneWidget);
      },
    );

    testWidgets(
      'loading an earlier page with matching text never adopts an unconfirmed send',
      (tester) async {
        final recent = List<Message>.generate(
          50,
          (i) => Message(
            messageId: 'm_${50 + i}',
            role: i.isEven ? 'user' : 'assistant',
            content: 'Recent message ${50 + i}',
            sequence: 50 + i,
            createdAt: DateTime.utc(2026, 12, 1, 0, i),
          ),
        );
        final older = [
          Message(
            messageId: 'm_old_continue',
            role: 'user',
            content: 'continue',
            sequence: 1,
            createdAt: DateTime.utc(2026, 11, 30),
          ),
        ];
        final api = _ChatUxApi()
          ..pages[null] = recent
          ..pages['m_50'] = older
          ..sendError = const TuringApiException(
            code: 'unavailable',
            message: 'dropped',
          );
        final events = StreamController<TuringEvent>(sync: true);
        addTearDown(events.close);

        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: ChatScreen(
              sessionId: 'sess_1',
              apiClient: api,
              eventSource: _ChatUxEventSource(events.stream),
            ),
          ),
        );
        await tester.pumpAndSettle();

        // Attempt a send that fails ambiguously; its draft & warning remain.
        await tester.enterText(find.byType(TextField), 'continue');
        await tester.tap(find.byIcon(Icons.send));
        await tester.pumpAndSettle();
        expect(find.text('Message send unconfirmed'), findsOneWidget);

        // Scroll up and load an older page that also contains "continue".
        final list = tester.widget<ListView>(find.byType(ListView));
        list.controller!.jumpTo(0);
        await tester.pump();
        await tester.tap(find.byKey(const Key('chat-load-earlier')));
        await tester.pumpAndSettle();

        // Jump back to the bottom: the unconfirmed send must NOT have been
        // adopted by the historical "continue" row.
        list.controller!.jumpTo(list.controller!.position.maxScrollExtent);
        await tester.pumpAndSettle();
        expect(find.text('Message send unconfirmed'), findsOneWidget);
      },
    );

    testWidgets(
      'Load earlier reports errors, hides on empty page, and skips anchor if reader scrolled away',
      (tester) async {
        final recent = List<Message>.generate(
          50,
          (i) => Message(
            messageId: 'm_${50 + i}',
            role: i.isEven ? 'user' : 'assistant',
            content: 'Recent message ${50 + i}',
            sequence: 50 + i,
            createdAt: DateTime.utc(2026, 12, 1, 0, i),
          ),
        );
        final olderGate = Completer<List<Message>>();
        final api = _ChatUxApi()
          ..pages[null] = recent
          ..beforeError = const TuringApiException(
            code: 'unavailable',
            message: 'offline',
          );
        final events = StreamController<TuringEvent>(sync: true);
        addTearDown(events.close);

        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: ChatScreen(
              sessionId: 'sess_1',
              apiClient: api,
              eventSource: _ChatUxEventSource(events.stream),
            ),
          ),
        );
        await tester.pumpAndSettle();

        final list = tester.widget<ListView>(find.byType(ListView));
        list.controller!.jumpTo(0);
        await tester.pump();

        // 1. Failure shows snackbar and keeps control actionable.
        await tester.tap(find.byKey(const Key('chat-load-earlier')));
        await tester.pumpAndSettle();
        expect(find.text('Could not load earlier messages.'), findsOneWidget);
        expect(find.byKey(const Key('chat-load-earlier')), findsOneWidget);

        // 2. Reader scrolls away while load is in flight (past 48px, still near
        // the top): must not step forward or snap to m_50 when older rows land.
        api.beforeError = null;
        api.pendingBefore = olderGate;
        await tester.tap(find.byKey(const Key('chat-load-earlier')));
        await tester.pump();
        list.controller!.jumpTo(200);
        await tester.pump();

        olderGate.complete(
          List<Message>.generate(
            10,
            (i) => Message(
              messageId: 'm_${10 + i}',
              role: i.isEven ? 'user' : 'assistant',
              content:
                  'Earlier turn ${10 + i} with enough content to push m_50 well past 200px',
              sequence: 10 + i,
              createdAt: DateTime.utc(2026, 11, 30, 0, i),
            ),
          ),
        );
        await tester.pumpAndSettle();
        expect(list.controller!.position.pixels, closeTo(200, 1));

        // 3. Empty page hides the Load earlier control cleanly.
        final api2 = _ChatUxApi()
          ..pages[null] = recent
          ..pages['m_50'] = const [];
        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: ChatScreen(
              key: const ValueKey('sess_2'),
              sessionId: 'sess_2',
              apiClient: api2,
              eventSource: _ChatUxEventSource(events.stream),
            ),
          ),
        );
        await tester.pumpAndSettle();
        final list2 = tester.widget<ListView>(find.byType(ListView));
        list2.controller!.jumpTo(0);
        await tester.pump();
        await tester.tap(find.byKey(const Key('chat-load-earlier')));
        await tester.pumpAndSettle();
        expect(find.byKey(const Key('chat-load-earlier')), findsNothing);
      },
    );

    testWidgets(
      'ApprovalCard fires onDetailsLoaded once on initial load, not on Retry preview',
      (tester) async {
        var loadedCount = 0;
        var calls = 0;
        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            theme: ThemeData.dark(),
            home: Scaffold(
              body: ApprovalCard(
                approvalId: 'appr_1',
                toolName: 'files.update',
                loadDetails: (refresh) async {
                  calls++;
                  return ApprovalDetails(
                    approvalId: 'appr_1',
                    sessionId: 'sess_1',
                    runId: 'run_1',
                    toolCallId: 'call_1',
                    toolName: 'files.update',
                    serverName: 'files',
                    argsHash: 'sha256:a',
                    previewHash: 'sha256:b',
                    expiresAt: DateTime.now().add(const Duration(minutes: 5)),
                    status: 'pending',
                    previewState: ApprovalPreviewState.ready,
                    argumentsJson: '{}',
                    canApprove: true,
                    canDeny: true,
                  );
                },
                onDetailsLoaded: () => loadedCount++,
                onApprove: (_) {},
                onDeny: () {},
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();
        expect(calls, 1);
        expect(loadedCount, 1);

        await tester.tap(find.text('Retry preview'));
        await tester.pumpAndSettle();
        expect(calls, 2);
        expect(
          loadedCount,
          1,
          reason: 'Retry preview must not re-fire onDetailsLoaded',
        );
      },
    );

    testWidgets(
      'inline delegated ApprovalCard never yanks a reader scrolled away from the bottom',
      (tester) async {
        final messages = <Message>[
          Message(
            messageId: 'm_0',
            role: 'user',
            content: 'Ask Dev to patch config',
            sequence: 1,
            createdAt: DateTime.utc(2026, 12, 1, 0, 0),
          ),
          Message(
            messageId: 'm_1',
            runId: 'run_parent',
            role: 'assistant',
            content: 'Delegating to Dev.',
            sequence: 2,
            createdAt: DateTime.utc(2026, 12, 1, 0, 1),
          ),
          ...List<Message>.generate(
            40,
            (i) => Message(
              messageId: 'm_follow_$i',
              role: i.isEven ? 'user' : 'assistant',
              content:
                  'Follow-up discussion turn $i keeping the conversation busy while Dev waits',
              sequence: 3 + i,
              createdAt: DateTime.utc(2026, 12, 1, 0, 2 + i),
            ),
          ),
        ];
        final approvalGate = Completer<ApprovalDetails>();
        final api = _ChatUxApi()
          ..pages[null] = messages
          ..delegations = const [
            Delegation(
              delegationId: 'del_1',
              parentRunId: 'run_parent',
              childSessionId: 'sess_child',
              childRunId: 'run_child',
              displayName: 'Dev',
              emoji: '🛠',
              task: 'Patch config.yaml',
              state: 'waiting_approval',
              approvalId: 'appr_child',
            ),
          ]
          ..approvalDetails['appr_child'] = approvalGate.future;
        final events = StreamController<TuringEvent>(sync: true);
        addTearDown(events.close);

        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: ChatScreen(
              sessionId: 'sess_1',
              apiClient: api,
              eventSource: _ChatUxEventSource(events.stream),
            ),
          ),
        );
        await tester.pumpAndSettle();

        // Scroll to the top where the inline delegated approval card lives.
        final list = tester.widget<ListView>(find.byType(ListView));
        list.controller!.jumpTo(0);
        await tester.pump();
        expect(list.controller!.position.pixels, 0);

        // Complete the inline approval's details load; verify the inline card
        // actually rendered and did not yank the reader back to the bottom.
        approvalGate.complete(
          ApprovalDetails(
            approvalId: 'appr_child',
            sessionId: 'sess_child',
            runId: 'run_child',
            toolCallId: 'call_child',
            toolName: 'files.update',
            serverName: 'files',
            argsHash: 'sha256:a',
            previewHash: 'sha256:b',
            expiresAt: DateTime.now().add(const Duration(minutes: 5)),
            status: 'pending',
            previewState: ApprovalPreviewState.ready,
            argumentsJson: '{}',
            canApprove: true,
            canDeny: true,
          ),
        );
        await tester.pumpAndSettle();

        expect(find.byType(ApprovalCard), findsOneWidget);
        expect(find.textContaining('files.update'), findsOneWidget);
        expect(find.text('Approve'), findsOneWidget);
        expect(
          list.controller!.position.pixels,
          lessThan(40),
          reason: 'loading an inline delegated ApprovalCard must not yank reader to bottom',
        );
      },
    );

    testWidgets(
      'composer refocuses after send on current route and remote preflight error, but never steals focus from a pushed route',
      (tester) async {
        final sendGate = Completer<Map<String, dynamic>>();
        final api = _ChatUxApi()..pendingSend = sendGate;
        final events = StreamController<TuringEvent>(sync: true);
        addTearDown(events.close);

        late NavigatorState nav;
        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: Builder(
              builder: (context) {
                nav = Navigator.of(context);
                return ChatScreen(
                  sessionId: 'sess_1',
                  apiClient: api,
                  eventSource: _ChatUxEventSource(events.stream),
                );
              },
            ),
          ),
        );
        await tester.pumpAndSettle();

        // 1. Pushed route on top while send resolves: composer must NOT steal focus.
        await tester.enterText(find.byType(TextField), 'first');
        await tester.tap(find.byIcon(Icons.send));
        await tester.pump();

        final modalFocus = FocusNode();
        addTearDown(modalFocus.dispose);
        unawaited(
          nav.push(
            MaterialPageRoute<void>(
              builder: (_) => Scaffold(
                body: TextField(focusNode: modalFocus, autofocus: true),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();
        expect(modalFocus.hasFocus, isTrue);

        sendGate.complete({'runId': 'run_1'});
        await tester.pumpAndSettle();
        expect(modalFocus.hasFocus, isTrue);

        // 2. Pop back and hold the send open so the composer actually disables
        // and drops focus, then verify completing the send restores focus.
        nav.pop();
        await tester.pumpAndSettle();
        final secondSendGate = Completer<Map<String, dynamic>>();
        api.pendingSend = secondSendGate;
        await tester.enterText(find.byType(TextField), 'second');
        await tester.tap(find.byIcon(Icons.send));
        await tester.pump();
        final composer = tester.widget<TextField>(find.byType(TextField));
        expect(
          composer.focusNode!.hasFocus,
          isFalse,
          reason: 'composer loses focus while disabled during in-flight send',
        );
        secondSendGate.complete({'runId': 'run_2'});
        await tester.pumpAndSettle();
        expect(composer.focusNode!.hasFocus, isTrue);

        // 3. Remote preflight failure disables while pending, then restores focus.
        final remoteEvents = StreamController<TuringEvent>(sync: true);
        addTearDown(remoteEvents.close);
        final remotePreflightGate = Completer<RemoteEgressDisclosure?>();
        final remoteApi = _ChatUxApi()
          ..pendingRemoteEgress = remotePreflightGate;
        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: ChatScreen(
              key: const ValueKey('sess_remote'),
              sessionId: 'sess_remote',
              modelProvider: 'openai',
              apiClient: remoteApi,
              eventSource: _ChatUxEventSource(remoteEvents.stream),
            ),
          ),
        );
        await tester.pumpAndSettle();
        await tester.enterText(find.byType(TextField), 'hello remote');
        await tester.tap(find.byIcon(Icons.send));
        await tester.pump();
        final remoteComposer = tester.widget<TextField>(find.byType(TextField));
        expect(remoteComposer.focusNode!.hasFocus, isFalse);

        remotePreflightGate.completeError(
          const TuringApiException(code: 'unavailable', message: 'egress down'),
        );
        await tester.pump();
        await tester.pump();
        expect(find.text('Could not prepare remote send'), findsOneWidget);
        expect(remoteComposer.focusNode!.hasFocus, isTrue);
      },
    );

    testWidgets(
      'TuringApp attaches theme storage and closes probed clients in _probeBackendHealth',
      (tester) async {
        final storage = _MemoryThemeStorage(savedTheme: 'light');
        final createdClients = <_HealthClosableApi>[];
        addTearDown(() async {
          ThemeLogic().mode.value = ThemeMode.dark;
          await ThemeLogic().attachStorage(const _EmptyAuthStorage());
        });

        await tester.pumpWidget(
          TuringApp(
            authStorage: storage,
            apiFactory: ({required baseUrl, required apiKey}) {
              final client = _HealthClosableApi(
                health: const BackendHealth(
                  ok: true,
                  version: '1.2.3',
                  schemaVersion: '0040',
                ),
              );
              createdClients.add(client);
              return client;
            },
          ),
        );
        await tester.pumpAndSettle();

        // Boot loaded persisted light mode via attachStorage.
        expect(ThemeLogic().mode.value, ThemeMode.light);

        // Enter direct connection setup and verify health probe closes client.
        await tester.tap(find.byKey(const Key('setup-open-direct')));
        await tester.pumpAndSettle();
        await tester.enterText(
          find.ancestor(
            of: find.text('Backend URL'),
            matching: find.byType(TextField),
          ),
          'http://127.0.0.1:3000',
        );
        await tester.enterText(
          find.ancestor(
            of: find.text('API key'),
            matching: find.byType(TextField),
          ),
          'secret-key',
        );
        await tester.tap(find.byKey(const Key('settings-test-connection')));
        await tester.pumpAndSettle();
        expect(createdClients, hasLength(1));
        expect(createdClients.single.closed, isTrue);
        expect(find.textContaining('Connected'), findsOneWidget);

        // Unsupported client (no BackendHealthApi) surfaces clean error and still closes.
        final unsupportedClients = <_UnsupportedClosableApi>[];
        await tester.pumpWidget(
          TuringApp(
            key: const ValueKey('unsupported-app'),
            authStorage: storage,
            apiFactory: ({required baseUrl, required apiKey}) {
              final client = _UnsupportedClosableApi();
              unsupportedClients.add(client);
              return client;
            },
          ),
        );
        await tester.pumpAndSettle();
        await tester.tap(find.byKey(const Key('setup-open-direct')));
        await tester.pumpAndSettle();
        await tester.enterText(
          find.ancestor(
            of: find.text('Backend URL'),
            matching: find.byType(TextField),
          ),
          'http://127.0.0.1:3000',
        );
        await tester.enterText(
          find.ancestor(
            of: find.text('API key'),
            matching: find.byType(TextField),
          ),
          'secret-key',
        );
        await tester.tap(find.byKey(const Key('settings-test-connection')));
        await tester.pumpAndSettle();
        expect(unsupportedClients, hasLength(1));
        expect(unsupportedClients.single.closed, isTrue);
        expect(
          find.textContaining('This client cannot check backend health'),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'TeamSection and AgentProfileGrantSheet state truthful experimental flag copy',
      (tester) async {
        const profile = AgentProfile(
          profileId: 'dev',
          name: 'Dev',
          emoji: '🛠',
          description: 'Writes code',
          version: '1',
          model: '',
          resolvedModel: 'qwen2.5:7b',
          tools: ['files.*'],
          skills: [],
          memory: AgentProfileMemoryAccess.none,
          requires: [],
          maxToolCalls: 8,
          revision: 'abcdef1234567890',
          enabled: false,
          grantedRevision: '',
          state: AgentProfileState.disabled,
          resolvedTools: ['files.read'],
          unavailableReasons: [],
          excludedTools: [],
          parseError: '',
        );
        final api = _ChatUxApi()..profiles = const [profile];

        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            theme: ThemeData.dark(),
            home: Scaffold(
              body: SingleChildScrollView(child: TeamSection(apiClient: api)),
            ),
          ),
        );
        await tester.pumpAndSettle();
        expect(
          find.textContaining('TURING_AGENT_TEAM_ENABLED=true'),
          findsOneWidget,
        );

        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            theme: ThemeData.dark(),
            home: const Scaffold(
              body: SingleChildScrollView(
                child: AgentProfileGrantSheet(profile: profile),
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();
        expect(
          find.textContaining('TURING_AGENT_TEAM_ENABLED=true'),
          findsOneWidget,
        );
      },
    );
  });
}

class _ChatUxEventSource implements TuringEventSource {
  _ChatUxEventSource(this._stream);
  final Stream<TuringEvent> _stream;

  @override
  Stream<TuringEvent> connect({required String sessionId, int? lastSequence}) =>
      _stream;

  @override
  void close() {}
}

class _ChatUxApi extends TuringApi
    with
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoIntegrationsApi,
        NoSkillsApi,
        NoTelemetryApi
    implements RemoteEgressApi {
  final Map<String?, List<Message>> pages = {};
  final List<String?> beforeCursors = [];
  final List<String> sentContents = [];
  List<Delegation> delegations = const [];
  List<AgentProfile> profiles = const [];
  final Map<String, Future<ApprovalDetails>> approvalDetails = {};
  Completer<List<Message>>? pendingBefore;
  Completer<Map<String, dynamic>>? pendingSend;
  Completer<RemoteEgressDisclosure?>? pendingRemoteEgress;
  Exception? beforeError;
  Exception? sendError;
  Exception? remoteEgressError;

  @override
  Future<List<Message>> listMessages({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async {
    if (before != null) {
      beforeCursors.add(before);
      if (beforeError != null) throw beforeError!;
      if (pendingBefore != null) return pendingBefore!.future;
    }
    return pages[before] ?? const [];
  }

  @override
  Future<List<Delegation>> listDelegations({
    required String parentSessionId,
  }) async => delegations;

  @override
  Future<List<AgentProfile>> listAgentProfiles() async => profiles;

  @override
  Future<ApprovalDetails> getApprovalDetails(
    String approvalId, {
    bool refreshPreview = false,
  }) {
    final future = approvalDetails[approvalId];
    if (future != null) return future;
    return super.getApprovalDetails(approvalId, refreshPreview: refreshPreview);
  }

  @override
  Future<RemoteEgressDisclosure?> prepareRemoteEgress({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
  }) async {
    if (pendingRemoteEgress != null) return pendingRemoteEgress!.future;
    if (remoteEgressError != null) throw remoteEgressError!;
    return null;
  }

  @override
  Future<TuringEventPage> listEvents({
    required String sessionId,
    int? after,
    int limit = 500,
  }) async => const TuringEventPage(events: [], latestSequence: 0);

  @override
  Future<Map<String, dynamic>> sendMessage({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    String? idempotencyKey,
    RemoteEgressConsent? remoteEgressConsent,
  }) async {
    if (sendError != null) throw sendError!;
    sentContents.add(content);
    if (pendingSend != null) return pendingSend!.future;
    return {'runId': 'run_1'};
  }

  @override
  Future<Map<String, dynamic>> createSession({String? title}) async => {};

  @override
  Future<SessionPage> listSessionPage({
    int limit = 50,
    String? cursor,
    SessionListFilter filter = SessionListFilter.active,
  }) async => const SessionPage(sessions: []);

  @override
  Future<Session> getSession({required String sessionId}) async => Session(
    sessionId: sessionId,
    title: 'Chat',
    updatedAt: DateTime.utc(2026),
  );

  @override
  Future<Session> renameSession({
    required String sessionId,
    required String title,
  }) async => throw UnimplementedError();

  @override
  Future<Session> archiveSession({required String sessionId}) async =>
      throw UnimplementedError();

  @override
  Future<Session> restoreSession({required String sessionId}) async =>
      throw UnimplementedError();

  @override
  Future<SessionDeletionReceipt> deleteSession({
    required String sessionId,
  }) async => throw UnimplementedError();

  @override
  Future<List<SearchHit>> searchMessages({
    required String query,
    int limit = 50,
  }) async => const [];

  @override
  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  }) async => {};

  @override
  Future<List<ToolDescriptor>> listTools() async => const [];

  @override
  Future<List<AgentDescriptor>> listAgents() async => const [];
}

class _HealthClosableApi extends _ChatUxApi
    implements ClosableTuringApi, BackendHealthApi {
  _HealthClosableApi({required this.health});

  final BackendHealth health;
  bool closed = false;

  @override
  Future<BackendHealth> checkHealth() async => health;

  @override
  Future<void> close() async {
    closed = true;
  }
}

class _UnsupportedClosableApi extends _ChatUxApi implements ClosableTuringApi {
  bool closed = false;

  @override
  Future<void> close() async {
    closed = true;
  }
}

class _MemoryThemeStorage extends _EmptyAuthStorage
    implements ThemePreferenceStorage {
  _MemoryThemeStorage({this.savedTheme});

  String? savedTheme;

  @override
  Future<String?> readThemeMode() async => savedTheme;

  @override
  Future<void> saveThemeMode(String mode) async {
    savedTheme = mode;
  }
}

class _SlowThemeStorage extends _EmptyAuthStorage
    implements ThemePreferenceStorage {
  _SlowThemeStorage(this._readFuture);

  final Future<String?> _readFuture;
  String? savedTheme;

  @override
  Future<String?> readThemeMode() => _readFuture;

  @override
  Future<void> saveThemeMode(String mode) async {
    savedTheme = mode;
  }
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

  @override
  Future<String?> readLocalEngineId() async => null;

  @override
  Future<void> saveLocalEngineId(String? engineId) async {}
}
