import 'package:material_ui/material_ui.dart';

import 'generated/app_localizations.dart';

/// Every localizations delegate the app's [MaterialApp] installs.
///
/// The app's widgets — and `flutter_markdown_plus` 2.x selectable text and
/// context menus — come from `material_ui` and `cupertino_ui`, so
/// [GlobalMaterialLocalizations.delegates] (which includes `material_ui`'s
/// Material, `cupertino_ui`'s Cupertino, and Widgets delegates) is listed
/// explicitly alongside [AppLocalizations.localizationsDelegates].
///
/// Localizations loads one delegate per type, so any overlap once Flutter's
/// `gen-l10n` emits `material_ui`/`cupertino_ui` delegates directly
/// (https://github.com/flutter/flutter/issues/196475) is ignored cleanly.
///
/// Widget tests may keep [AppLocalizations.localizationsDelegates]: the app is
/// English-only, and material_ui's [MaterialApp] adds English defaults itself.
const List<LocalizationsDelegate<dynamic>> appLocalizationsDelegates =
    <LocalizationsDelegate<dynamic>>[
      ...AppLocalizations.localizationsDelegates,
      ...GlobalMaterialLocalizations.delegates,
    ];
