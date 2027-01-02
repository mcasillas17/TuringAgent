import 'dart:async';

import 'package:flutter/foundation.dart'
    show TargetPlatform, defaultTargetPlatform, kIsWeb;
import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';

import '../networking/auth_storage.dart';

class ThemeLogic {
  // Singleton pattern: Ensure we only have ONE theme manager in the app
  static final ThemeLogic _instance = ThemeLogic._internal();
  factory ThemeLogic() => _instance;
  ThemeLogic._internal();

  /// Platform channel used on Android 12+ (API 31+) to mirror the in-app theme
  /// into `UiModeManager.setApplicationNightMode` so cold-launch splash screens
  /// match explicit Dark/Light selections.
  static const String systemThemeChannelName = 'dev.turingagent.app/theme';
  static const String setApplicationNightModeMethod = 'setApplicationNightMode';
  static const MethodChannel _systemThemeChannel = MethodChannel(
    systemThemeChannelName,
  );

  /// Beyond Void Dark is the primary target for long desktop sessions.
  final ValueNotifier<ThemeMode> mode = ValueNotifier(ThemeMode.dark);

  ThemePreferenceStorage? _storage;
  int _attachGeneration = 0;
  int _mutationGeneration = 0;

  static String _encodePlatformMode(ThemeMode mode) => switch (mode) {
    ThemeMode.light => 'light',
    ThemeMode.dark => 'dark',
    ThemeMode.system => 'system',
  };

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
      return;
    }
    if (attachGen != _attachGeneration || mutGen != _mutationGeneration) {
      return;
    }
    await _syncPlatformTheme(mode.value);
  }

  void setThemeMode(ThemeMode next) {
    final mutGen = ++_mutationGeneration;
    mode.value = next;
    if (mutGen != _mutationGeneration) {
      return;
    }
    final storage = _storage;
    if (storage != null) {
      final encoded = next == ThemeMode.light ? 'light' : 'dark';
      unawaited(storage.saveThemeMode(encoded).catchError((Object _) {}));
    }
    unawaited(_syncPlatformTheme(next));
  }

  void toggleTheme(bool isDark) {
    setThemeMode(isDark ? ThemeMode.dark : ThemeMode.light);
  }

  bool get isDark => mode.value == ThemeMode.dark;

  Future<void> _syncPlatformTheme(ThemeMode next) async {
    if (kIsWeb || defaultTargetPlatform != TargetPlatform.android) {
      return;
    }
    try {
      await _systemThemeChannel.invokeMethod<bool>(
        setApplicationNightModeMethod,
        <String, Object?>{'mode': _encodePlatformMode(next)},
      );
    } on MissingPluginException {
      // Safe no-op when no native Android handler is registered.
    } on PlatformException {
      // Keep in-app theme switching resilient if the platform call fails.
    }
  }
}
