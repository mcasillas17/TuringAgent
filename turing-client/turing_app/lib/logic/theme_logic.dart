import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../networking/auth_storage.dart';

class ThemeLogic {
  // Singleton pattern: Ensure we only have ONE theme manager in the app
  static final ThemeLogic _instance = ThemeLogic._internal();
  factory ThemeLogic() => _instance;
  ThemeLogic._internal();

  /// Beyond Void Dark is the primary target for long desktop sessions.
  final ValueNotifier<ThemeMode> mode = ValueNotifier(ThemeMode.dark);

  ThemePreferenceStorage? _storage;
  int _attachGeneration = 0;
  int _mutationGeneration = 0;

  /// Loads any previously persisted theme preference and binds [storage] so
  /// subsequent toggles persist across restarts. A toggle or newer attach that
  /// lands while the read is in flight wins over the stale read result.
  Future<void> attachStorage(ClientAuthStorage storage) async {
    final attachGen = ++_attachGeneration;
    if (storage is! ThemePreferenceStorage) {
      _storage = null;
      return;
    }
    final pref = storage as ThemePreferenceStorage;
    _storage = pref;
    final mutGen = _mutationGeneration;
    try {
      final saved = await pref.readThemeMode();
      if (attachGen != _attachGeneration || mutGen != _mutationGeneration) {
        return;
      }
      if (saved == 'light') {
        mode.value = ThemeMode.light;
      } else if (saved == 'dark') {
        mode.value = ThemeMode.dark;
      }
    } on Exception {
      // Fall back to current in-memory mode if local keychain is unavailable.
    }
  }

  void setThemeMode(ThemeMode next) {
    _mutationGeneration++;
    mode.value = next;
    final storage = _storage;
    if (storage != null) {
      final encoded = next == ThemeMode.light ? 'light' : 'dark';
      unawaited(storage.saveThemeMode(encoded).catchError((Object _) {}));
    }
  }

  void toggleTheme(bool isDark) {
    setThemeMode(isDark ? ThemeMode.dark : ThemeMode.light);
  }

  bool get isDark => mode.value == ThemeMode.dark;
}
