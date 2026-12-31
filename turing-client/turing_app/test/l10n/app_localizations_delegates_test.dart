import 'package:flutter/gestures.dart';
import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/l10n/app_localizations_delegates.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';

Widget _host(
  Widget home, {
  List<LocalizationsDelegate<dynamic>> delegates = appLocalizationsDelegates,
}) => MaterialApp(
  localizationsDelegates: delegates,
  supportedLocales: AppLocalizations.supportedLocales,
  home: Scaffold(body: home),
);

/// Delegates containing only material_ui / cupertino_ui (no legacy SDK
/// delegates), verifying flutter_markdown_plus stays compatible once gen-l10n
/// stops emitting legacy delegates.
const List<LocalizationsDelegate<dynamic>> _materialUiOnlyDelegates =
    <LocalizationsDelegate<dynamic>>[
      AppLocalizations.delegate,
      ...GlobalMaterialLocalizations.delegates,
    ];

void main() {
  testWidgets('material_ui widgets get material_ui global localizations', (
    tester,
  ) async {
    late MaterialLocalizations localizations;
    AppLocalizations? appLocalizations;
    await tester.pumpWidget(
      _host(
        Builder(
          builder: (context) {
            localizations = MaterialLocalizations.of(context);
            appLocalizations = AppLocalizations.of(context);
            return const SizedBox.shrink();
          },
        ),
      ),
    );

    // Without material_ui's delegates, MaterialApp falls back to its
    // English-only defaults.
    expect(localizations, isA<GlobalMaterialLocalizations>());
    expect(appLocalizations, isNotNull);
  });

  testWidgets(
    'selectable markdown opens its context menu using material_ui delegates',
    (tester) async {
      await tester.pumpWidget(
        _host(
          const MarkdownBody(data: 'Found three notes.', selectable: true),
          delegates: _materialUiOnlyDelegates,
        ),
      );

      final gesture = await tester.startGesture(
        tester.getCenter(find.byType(EditableText)),
        kind: PointerDeviceKind.mouse,
        buttons: kSecondaryMouseButton,
      );
      await gesture.up();
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
      expect(find.text('Select all'), findsOneWidget);
    },
  );

  testWidgets(
    'selectable markdown opens its Cupertino context menu on macOS using cupertino_ui delegates',
    (tester) async {
      await tester.pumpWidget(
        _host(
          const MarkdownBody(data: 'Found three notes.', selectable: true),
          delegates: _materialUiOnlyDelegates,
        ),
      );

      final gesture = await tester.startGesture(
        tester.getCenter(find.byType(EditableText)),
        kind: PointerDeviceKind.mouse,
        buttons: kSecondaryMouseButton,
      );
      await gesture.up();
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
      expect(find.text('Copy'), findsOneWidget);
    },
    variant: TargetPlatformVariant.only(TargetPlatform.macOS),
  );

  test('includes material_ui delegates without adding legacy SDK delegates', () {
    final explicitDelegates = appLocalizationsDelegates
        .skip(AppLocalizations.localizationsDelegates.length)
        .toList();
    expect(explicitDelegates, equals(GlobalMaterialLocalizations.delegates));
  });
}
