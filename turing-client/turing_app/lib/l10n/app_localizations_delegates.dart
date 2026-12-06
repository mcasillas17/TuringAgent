import 'package:flutter_localizations/flutter_localizations.dart'
    as legacy_l10n;
import 'package:material_ui/material_ui.dart';

import 'generated/app_localizations.dart';

/// Every localizations delegate the app's [MaterialApp] installs.
///
/// The app's widgets come from material_ui, whose widgets read material_ui's
/// [GlobalMaterialLocalizations], so those delegates are listed here.
///
/// flutter_markdown still builds its selectable text and context menu from the
/// framework's deprecated `package:flutter/material.dart` library, which throws
/// without the legacy SDK delegates (Material on Android/Linux/Windows,
/// Cupertino on macOS/iOS). Flutter 3.50.2 updated gen-l10n
/// (https://github.com/flutter/flutter/issues/196475) to emit
/// material_ui/cupertino_ui delegates in [AppLocalizations.localizationsDelegates]
/// instead of the legacy SDK ones, so we include the legacy delegates
/// explicitly here until flutter_markdown is replaced. Localizations loads one
/// delegate per type, so duplicates on Flutter 3.50.0–3.50.1 are ignored.
///
/// Widget tests may keep [AppLocalizations.localizationsDelegates]: the app is
/// English-only, and material_ui's [MaterialApp] adds English defaults itself.
const List<LocalizationsDelegate<dynamic>> appLocalizationsDelegates =
    <LocalizationsDelegate<dynamic>>[
      ...AppLocalizations.localizationsDelegates,
      ...GlobalMaterialLocalizations.delegates,
      // ignore: deprecated_member_use
      legacy_l10n.GlobalMaterialLocalizations.delegate,
      // ignore: deprecated_member_use
      legacy_l10n.GlobalCupertinoLocalizations.delegate,
    ];
