import 'dart:async';

import 'package:flutter/foundation.dart'
    show TargetPlatform, debugDefaultTargetPlatformOverride;
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/app.dart';
import 'package:turing_flutter_app/features/settings/settings_screen.dart';
import 'package:turing_flutter_app/logic/theme_logic.dart';
import 'package:turing_flutter_app/networking/auth_storage.dart';

const _themeChannel = MethodChannel(ThemeLogic.systemThemeChannelName);

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  Future<void> resetThemeLogic(ThemeMode originalMode) async {
    debugDefaultTargetPlatformOverride = null;
    TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
        .setMockMethodCallHandler(_themeChannel, null);
    await ThemeLogic().attachStorage(const _NonThemeAuthStorage());
    ThemeLogic().mode.value = originalMode;
  }

  group('ThemeLogic Android 12+ splash night-mode sync', () {
    test('setThemeMode and toggleTheme mirror theme choices over the Android channel', () async {
      final originalMode = ThemeLogic().mode.value;
      final calls = <MethodCall>[];
      debugDefaultTargetPlatformOverride = TargetPlatform.android;
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(_themeChannel, (call) async {
            calls.add(call);
            return true;
          });
      addTearDown(() => resetThemeLogic(originalMode));

      final storage = _MemoryThemeStorage();
      await ThemeLogic().attachStorage(storage);
      calls.clear();

      ThemeLogic().setThemeMode(ThemeMode.light);
      expect(storage.savedTheme, 'light');
      ThemeLogic().setThemeMode(ThemeMode.dark);
      expect(storage.savedTheme, 'dark');
      ThemeLogic().setThemeMode(ThemeMode.system);
      ThemeLogic().toggleTheme(false);
      expect(storage.savedTheme, 'light');
      ThemeLogic().toggleTheme(true);
      expect(storage.savedTheme, 'dark');
      await Future<void>.delayed(Duration.zero);

      expect(
        calls,
        equals([
          isMethodCall(
            ThemeLogic.setApplicationNightModeMethod,
            arguments: {'mode': 'light'},
          ),
          isMethodCall(
            ThemeLogic.setApplicationNightModeMethod,
            arguments: {'mode': 'dark'},
          ),
          isMethodCall(
            ThemeLogic.setApplicationNightModeMethod,
            arguments: {'mode': 'system'},
          ),
          isMethodCall(
            ThemeLogic.setApplicationNightModeMethod,
            arguments: {'mode': 'light'},
          ),
          isMethodCall(
            ThemeLogic.setApplicationNightModeMethod,
            arguments: {'mode': 'dark'},
          ),
        ]),
      );
    });

    test('attachStorage syncs persisted light, persisted dark, default dark, and unrecognized values on Android', () async {
      final originalMode = ThemeLogic().mode.value;
      final syncedModes = <String?>[];
      debugDefaultTargetPlatformOverride = TargetPlatform.android;
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(_themeChannel, (call) async {
            expect(call.method, ThemeLogic.setApplicationNightModeMethod);
            syncedModes.add((call.arguments as Map<dynamic, dynamic>)['mode'] as String?);
            return true;
          });
      addTearDown(() => resetThemeLogic(originalMode));

      ThemeLogic().mode.value = ThemeMode.dark;
      await ThemeLogic().attachStorage(_MemoryThemeStorage(savedTheme: 'light'));
      expect(ThemeLogic().mode.value, ThemeMode.light);

      // Unrecognized stored value preserves the current in-memory mode and
      // still syncs that active mode to Android.
      await ThemeLogic().attachStorage(_MemoryThemeStorage(savedTheme: 'sepia'));
      expect(ThemeLogic().mode.value, ThemeMode.light);

      await ThemeLogic().attachStorage(_MemoryThemeStorage(savedTheme: 'dark'));
      expect(ThemeLogic().mode.value, ThemeMode.dark);

      // Fresh install (null stored value) still syncs Turing's active Beyond
      // Void Dark default so a Light-mode Android OS does not flash a white
      // splash on subsequent cold launches.
      await ThemeLogic().attachStorage(_MemoryThemeStorage(savedTheme: null));
      expect(ThemeLogic().mode.value, ThemeMode.dark);

      expect(syncedModes, equals(['light', 'light', 'dark', 'dark']));
    });

    test('stale or failed attachStorage does not emit a stale Android sync', () async {
      final originalMode = ThemeLogic().mode.value;
      final syncedModes = <String?>[];
      debugDefaultTargetPlatformOverride = TargetPlatform.android;
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(_themeChannel, (call) async {
            syncedModes.add((call.arguments as Map<dynamic, dynamic>)['mode'] as String?);
            return true;
          });
      addTearDown(() => resetThemeLogic(originalMode));

      ThemeLogic().mode.value = ThemeMode.dark;

      // 1. User toggle wins over an in-flight storage read.
      final slowRead = Completer<String?>();
      final attachFuture = ThemeLogic().attachStorage(_SlowThemeStorage(slowRead.future));
      ThemeLogic().setThemeMode(ThemeMode.light);
      slowRead.complete('dark');
      await attachFuture;
      await Future<void>.delayed(Duration.zero);
      expect(ThemeLogic().mode.value, ThemeMode.light);
      expect(syncedModes, equals(['light']));

      syncedModes.clear();

      // 2. Older attachStorage does not overwrite or re-sync after newer attach.
      final olderRead = Completer<String?>();
      final newerRead = Completer<String?>();
      final olderFuture = ThemeLogic().attachStorage(_SlowThemeStorage(olderRead.future));
      final newerFuture = ThemeLogic().attachStorage(_SlowThemeStorage(newerRead.future));
      newerRead.complete('dark');
      await newerFuture;
      olderRead.complete('light');
      await olderFuture;
      expect(ThemeLogic().mode.value, ThemeMode.dark);
      expect(syncedModes, equals(['dark']));

      syncedModes.clear();

      // 3. Keychain read exception preserves in-memory mode without clobbering OS.
      await ThemeLogic().attachStorage(const _ThrowingThemeStorage());
      expect(ThemeLogic().mode.value, ThemeMode.dark);
      expect(syncedModes, isEmpty);

      // 4. Storage without ThemePreferenceStorage does not sync.
      await ThemeLogic().attachStorage(const _NonThemeAuthStorage());
      expect(syncedModes, isEmpty);
    });

    test('re-entrant listener mutation wins over outer attachStorage and setThemeMode sync', () async {
      final originalMode = ThemeLogic().mode.value;
      final syncedModes = <String?>[];
      debugDefaultTargetPlatformOverride = TargetPlatform.android;
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(_themeChannel, (call) async {
            syncedModes.add(
              (call.arguments as Map<dynamic, dynamic>)['mode'] as String?,
            );
            return true;
          });

      late VoidCallback listener;
      var interceptNextLight = false;
      listener = () {
        if (interceptNextLight && ThemeLogic().mode.value == ThemeMode.light) {
          interceptNextLight = false;
          ThemeLogic().setThemeMode(ThemeMode.dark);
        }
      };
      ThemeLogic().mode.addListener(listener);
      addTearDown(() async {
        ThemeLogic().mode.removeListener(listener);
        await resetThemeLogic(originalMode);
      });

      ThemeLogic().mode.value = ThemeMode.dark;
      interceptNextLight = true;
      final storage = _MemoryThemeStorage(savedTheme: 'light');
      await ThemeLogic().attachStorage(storage);
      await Future<void>.delayed(Duration.zero);

      expect(ThemeLogic().mode.value, ThemeMode.dark);
      expect(storage.savedTheme, 'dark');
      expect(syncedModes, equals(['dark']));

      syncedModes.clear();
      interceptNextLight = true;
      ThemeLogic().setThemeMode(ThemeMode.light);
      await Future<void>.delayed(Duration.zero);

      expect(ThemeLogic().mode.value, ThemeMode.dark);
      expect(storage.savedTheme, 'dark');
      expect(syncedModes, equals(['dark']));
    });

    test('degrades safely when the platform channel returns false, is missing, or throws PlatformException', () async {
      final originalMode = ThemeLogic().mode.value;
      debugDefaultTargetPlatformOverride = TargetPlatform.android;
      addTearDown(() => resetThemeLogic(originalMode));

      final storage = _MemoryThemeStorage(savedTheme: 'light');

      // Case 1: Native handler returns false (Android < 12 no-op).
      var falseCalls = 0;
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(_themeChannel, (call) async {
            falseCalls++;
            return false;
          });
      await ThemeLogic().attachStorage(storage);
      expect(ThemeLogic().mode.value, ThemeMode.light);
      ThemeLogic().setThemeMode(ThemeMode.dark);
      await Future<void>.delayed(Duration.zero);
      expect(falseCalls, 2);
      expect(ThemeLogic().mode.value, ThemeMode.dark);
      expect(storage.savedTheme, 'dark');

      // Case 2: No native handler registered (MissingPluginException).
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(_themeChannel, null);
      await ThemeLogic().attachStorage(_MemoryThemeStorage(savedTheme: 'light'));
      expect(ThemeLogic().mode.value, ThemeMode.light);
      ThemeLogic().setThemeMode(ThemeMode.dark);
      await Future<void>.delayed(Duration.zero);
      expect(ThemeLogic().mode.value, ThemeMode.dark);

      // Case 3: Native handler throws PlatformException.
      var platformErrorCalls = 0;
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(_themeChannel, (call) async {
            platformErrorCalls++;
            throw PlatformException(
              code: 'SET_NIGHT_MODE_FAILED',
              message: 'simulated OEM failure',
            );
          });
      await ThemeLogic().attachStorage(_MemoryThemeStorage(savedTheme: 'light'));
      expect(ThemeLogic().mode.value, ThemeMode.light);
      ThemeLogic().setThemeMode(ThemeMode.dark);
      await Future<void>.delayed(Duration.zero);
      expect(platformErrorCalls, 2);
      expect(ThemeLogic().mode.value, ThemeMode.dark);
    });

    for (final platform in const [
      TargetPlatform.iOS,
      TargetPlatform.macOS,
      TargetPlatform.linux,
      TargetPlatform.windows,
    ]) {
      test('is a strict no-op on non-Android platform ($platform)', () async {
        final originalMode = ThemeLogic().mode.value;
        var invoked = false;
        debugDefaultTargetPlatformOverride = platform;
        TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
            .setMockMethodCallHandler(_themeChannel, (call) async {
              invoked = true;
              return true;
            });
        addTearDown(() => resetThemeLogic(originalMode));

        await ThemeLogic().attachStorage(_MemoryThemeStorage(savedTheme: 'light'));
        ThemeLogic().setThemeMode(ThemeMode.dark);
        ThemeLogic().toggleTheme(false);
        await Future<void>.delayed(Duration.zero);

        expect(invoked, isFalse);
        expect(ThemeLogic().mode.value, ThemeMode.light);
      });
    }

    testWidgets(
      'TuringApp boot hydration and SettingsScreen toggle sync Android splash night mode',
      (tester) async {
        final originalMode = ThemeLogic().mode.value;
        final syncedModes = <String?>[];
        debugDefaultTargetPlatformOverride = TargetPlatform.android;
        tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
          _themeChannel,
          (call) async {
            if (call.method == 'setApplicationNightMode') {
              syncedModes.add(
                (call.arguments as Map<dynamic, dynamic>)['mode'] as String?,
              );
            }
            return true;
          },
        );
        addTearDown(() => resetThemeLogic(originalMode));

        final storage = _MemoryThemeStorage(savedTheme: 'light');
        await tester.pumpWidget(TuringApp(authStorage: storage));
        await tester.pumpAndSettle();

        expect(ThemeLogic().mode.value, ThemeMode.light);
        expect(syncedModes, equals(['light']));

        syncedModes.clear();

        await tester.pumpWidget(
          MaterialApp(home: SettingsScreen(authStorage: storage)),
        );
        await tester.pumpAndSettle();

        await tester.ensureVisible(find.byKey(const Key('settings-theme-dark')));
        await tester.tap(find.byKey(const Key('settings-theme-dark')));
        await tester.pumpAndSettle();

        await tester.tap(find.byKey(const Key('settings-theme-light')));
        await tester.pumpAndSettle();

        expect(syncedModes, equals(['dark', 'light']));
      },
    );
  });
}

class _NonThemeAuthStorage implements ClientAuthStorage {
  const _NonThemeAuthStorage();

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
    String? modelProvider,
  }) async {}

  @override
  Future<void> saveModelProvider(String provider) async {}

  @override
  Future<String?> readLocalEngineId() async => null;

  @override
  Future<void> saveLocalEngineId(String? engineId) async {}
}

class _MemoryThemeStorage extends _NonThemeAuthStorage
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

class _SlowThemeStorage extends _NonThemeAuthStorage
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

class _ThrowingThemeStorage extends _NonThemeAuthStorage
    implements ThemePreferenceStorage {
  const _ThrowingThemeStorage();

  @override
  Future<String?> readThemeMode() async {
    throw Exception('keychain unavailable');
  }

  @override
  Future<void> saveThemeMode(String mode) async {}
}
