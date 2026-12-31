import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:turing_flutter_app/features/settings/settings_screen.dart';
import 'package:turing_flutter_app/logic/theme_logic.dart';
import 'package:turing_flutter_app/models/device.dart';
import 'package:turing_flutter_app/models/model_provider.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/auth_storage.dart';

class _AuthStorage implements ClientAuthStorage {
  @override
  Future<String?> readModelProvider() async => localModelProvider;

  @override
  Future<void> saveModelProvider(String provider) async {}

  @override
  Future<String?> readApiKey() async => 'key';

  @override
  Future<String?> readBackendUrl() async => 'http://localhost:3000';

  @override
  Future<void> save({
    required String backendUrl,
    required String apiKey,
  }) async {}
}

void main() {
  testWidgets('settings names the engine and model serving the local route', (
    tester,
  ) async {
    await tester.pumpWidget(
      MaterialApp(
        home: SettingsScreen(
          authStorage: _AuthStorage(),
          loadLocalEngine: () async =>
              const LocalEngine(label: 'ds4', model: 'deepseek-chat'),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('Local · ds4'), findsOneWidget);
    expect(
      find.textContaining('runs on this machine: ds4 serving deepseek-chat'),
      findsOneWidget,
    );
  });

  testWidgets('without a backend to ask, settings says only Local', (
    tester,
  ) async {
    await tester.pumpWidget(
      MaterialApp(home: SettingsScreen(authStorage: _AuthStorage())),
    );
    await tester.pumpAndSettle();

    expect(find.text('Local'), findsOneWidget);
    expect(find.textContaining('serving'), findsNothing);
  });

  testWidgets('a failed read leaves settings usable and says only Local', (
    tester,
  ) async {
    await tester.pumpWidget(
      MaterialApp(
        home: SettingsScreen(
          authStorage: _AuthStorage(),
          loadLocalEngine: () async => throw Exception('offline'),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('Local'), findsOneWidget);
    expect(find.text('Save'), findsOneWidget);
  });

  testWidgets('a longest engine label fits a phone-width settings screen', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(360, 800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final label = 'W' * 64;
    var saved = '';
    await tester.pumpWidget(
      MaterialApp(
        home: SettingsScreen(
          authStorage: _RecordingAuthStorage((provider) => saved = provider),
          loadLocalEngine: () async =>
              LocalEngine(label: label, model: 'deepseek-chat'),
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);

    await tester.tap(find.byType(DropdownButton<String>));
    await tester.pumpAndSettle();
    await tester.tap(find.text('OpenAI-compatible').last);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Save'));
    await tester.pumpAndSettle();
    expect(tester.takeException(), isNull);
    expect(saved, 'openai_compatible');
  });

  testWidgets('API key field toggles visibility on demand', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        home: SettingsScreen(
          authStorage: _AuthStorage(),
          initialApiKey: 'secret-token',
        ),
      ),
    );
    await tester.pumpAndSettle();

    TextField apiKeyField() => tester.widget<TextField>(
      find.ancestor(of: find.text('API key'), matching: find.byType(TextField)),
    );

    expect(apiKeyField().obscureText, isTrue);

    await tester.tap(find.byTooltip('Show API key'));
    await tester.pump();
    expect(apiKeyField().obscureText, isFalse);

    await tester.tap(find.byTooltip('Hide API key'));
    await tester.pump();
    expect(apiKeyField().obscureText, isTrue);
  });

  testWidgets('Test connection shows backend version on success and errors cleanly', (
    tester,
  ) async {
    var shouldFail = false;
    await tester.pumpWidget(
      MaterialApp(
        home: SettingsScreen(
          authStorage: _AuthStorage(),
          initialBackendUrl: 'http://localhost:3000',
          initialApiKey: 'valid-key',
          testConnection: ({required backendUrl, required apiKey}) async {
            if (shouldFail) {
              throw const TuringApiException(
                code: 'unavailable',
                message: 'backend offline',
              );
            }
            return const BackendHealth(
              ok: true,
              version: '1.0.0-go',
              schemaVersion: '0033',
            );
          },
        ),
      ),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.byKey(const Key('settings-test-connection')));
    await tester.pumpAndSettle();
    expect(find.text('Connected · 1.0.0-go · schema 0033'), findsOneWidget);

    shouldFail = true;
    await tester.tap(find.byKey(const Key('settings-test-connection')));
    await tester.pumpAndSettle();
    expect(find.text('Connection failed: backend offline'), findsOneWidget);
  });

  testWidgets(
    'editing URL or API key clears stale health badge and ignores in-flight result',
    (tester) async {
      final probeGate = Completer<BackendHealth>();
      var callCount = 0;
      await tester.pumpWidget(
        MaterialApp(
          home: SettingsScreen(
            authStorage: _AuthStorage(),
            initialBackendUrl: 'http://localhost:3000',
            initialApiKey: 'valid-key',
            testConnection: ({required backendUrl, required apiKey}) {
              callCount++;
              if (callCount == 1) {
                return Future.value(
                  const BackendHealth(ok: true, version: '1.0.0-go'),
                );
              }
              return probeGate.future;
            },
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('settings-test-connection')));
      await tester.pumpAndSettle();
      expect(find.text('Connected · 1.0.0-go'), findsOneWidget);

      // Moving focus/selection without changing text must keep the badge.
      await tester.tap(
        find.ancestor(
          of: find.text('Backend URL'),
          matching: find.byType(TextField),
        ),
      );
      await tester.pump();
      expect(find.text('Connected · 1.0.0-go'), findsOneWidget);

      // Editing URL clears the stale Connected badge immediately.
      await tester.enterText(
        find.ancestor(
          of: find.text('Backend URL'),
          matching: find.byType(TextField),
        ),
        'http://localhost:3999',
      );
      await tester.pump();
      expect(find.text('Connected · 1.0.0-go'), findsNothing);

      // Start a second probe and edit API key before it resolves: the late
      // completion must be ignored.
      await tester.tap(find.byKey(const Key('settings-test-connection')));
      await tester.pump();
      await tester.enterText(
        find.ancestor(
          of: find.text('API key'),
          matching: find.byType(TextField),
        ),
        'newer-key',
      );
      await tester.pump();
      probeGate.complete(const BackendHealth(ok: true, version: 'stale-v1'));
      await tester.pumpAndSettle();
      expect(find.textContaining('stale-v1'), findsNothing);

      // Empty key reports validation without calling probe.
      await tester.enterText(
        find.ancestor(
          of: find.text('API key'),
          matching: find.byType(TextField),
        ),
        '',
      );
      await tester.pump();
      await tester.tap(find.byKey(const Key('settings-test-connection')));
      await tester.pumpAndSettle();
      expect(
        find.text('Enter both a backend URL and API key first.'),
        findsOneWidget,
      );
      expect(callCount, 2);
    },
  );

  testWidgets('Appearance toggle switches ThemeLogic between Dark and Light', (
    tester,
  ) async {
    final originalMode = ThemeLogic().mode.value;
    addTearDown(() => ThemeLogic().mode.value = originalMode);
    ThemeLogic().mode.value = ThemeMode.dark;

    await tester.pumpWidget(
      MaterialApp(home: SettingsScreen(authStorage: _AuthStorage())),
    );
    await tester.pumpAndSettle();

    await tester.ensureVisible(find.byKey(const Key('settings-theme-light')));
    await tester.tap(find.byKey(const Key('settings-theme-light')));
    await tester.pumpAndSettle();
    expect(ThemeLogic().mode.value, ThemeMode.light);

    await tester.tap(find.byKey(const Key('settings-theme-dark')));
    await tester.pumpAndSettle();
    expect(ThemeLogic().mode.value, ThemeMode.dark);
  });

  testWidgets(
    'Test connection displays structured component readiness and remediation',
    (tester) async {
      await tester.pumpWidget(
        MaterialApp(
          home: SettingsScreen(
            authStorage: _AuthStorage(),
            initialBackendUrl: 'http://localhost:3000',
            initialApiKey: 'valid-key',
            testConnection: ({required backendUrl, required apiKey}) async {
              return const BackendHealth(
                ok: false,
                version: '1.0.0-go',
                schemaVersion: '0045',
                readiness: BackendReadinessStatus.unhealthy,
                components: [
                  ComponentHealth(
                    id: 'database',
                    required: true,
                    state: ComponentHealthState.ready,
                    remediation: HealthRemediation.none,
                    reasonCode: 'ok',
                    summary: 'Component is ready.',
                  ),
                  ComponentHealth(
                    id: 'worker',
                    required: true,
                    state: ComponentHealthState.degraded,
                    remediation: HealthRemediation.restartMayFix,
                    reasonCode: 'no_connected_worker',
                    summary: 'No runtime worker is currently connected.',
                  ),
                  ComponentHealth(
                    id: 'local_engine',
                    required: true,
                    state: ComponentHealthState.error,
                    remediation: HealthRemediation.needsPerson,
                    reasonCode: 'auth_failed',
                    summary:
                        'Authentication with the provider or source failed.',
                  ),
                  ComponentHealth(
                    id: 'scheduler',
                    required: false,
                    state: ComponentHealthState.paused,
                    remediation: HealthRemediation.none,
                    reasonCode: 'owner_quiet',
                    summary: 'Paused while the owner quiet switch is on.',
                  ),
                ],
              );
            },
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('settings-test-connection')));
      await tester.pumpAndSettle();

      expect(find.text('System readiness'), findsOneWidget);
      expect(find.text('Unhealthy'), findsOneWidget);
      expect(find.text('Runtime worker'), findsOneWidget);
      expect(find.text('Restart may fix'), findsOneWidget);
      expect(find.text('Local engine'), findsOneWidget);
      expect(find.text('Action required'), findsOneWidget);
      expect(find.text('Automation scheduler'), findsOneWidget);
      expect(find.text('Paused'), findsOneWidget);
      expect(tester.takeException(), isNull);
    },
  );

  testWidgets(
    'refreshing readiness replaces stale probed health and shows error when unreachable',
    (tester) async {
      final api = _HealthSettingsFakeApi();
      await tester.pumpWidget(
        MaterialApp(
          home: SettingsScreen(
            authStorage: _AuthStorage(),
            initialBackendUrl: 'http://localhost:3000',
            initialApiKey: 'valid-key',
            apiClient: api,
            testConnection: ({required backendUrl, required apiKey}) async {
              return const BackendHealth(
                ok: true,
                readiness: BackendReadinessStatus.ready,
                components: [
                  ComponentHealth(
                    id: 'database',
                    required: true,
                    state: ComponentHealthState.ready,
                    remediation: HealthRemediation.none,
                    reasonCode: 'ok',
                    summary: 'Component is ready.',
                  ),
                ],
              );
            },
          ),
        ),
      );
      await tester.pumpAndSettle();

      // Run Test connection (probed result shows Ready).
      await tester.tap(find.byKey(const Key('settings-test-connection')));
      await tester.pumpAndSettle();
      expect(find.text('Ready'), findsWidgets);

      // Now backend becomes degraded on live refresh: tapping Refresh must
      // clear the stale probed Ready and display the new Degraded state.
      api.health = const BackendHealth(
        ok: false,
        readiness: BackendReadinessStatus.degraded,
        components: [
          ComponentHealth(
            id: 'worker',
            required: true,
            state: ComponentHealthState.degraded,
            remediation: HealthRemediation.restartMayFix,
            reasonCode: 'no_connected_worker',
            summary: 'No runtime worker is currently connected.',
          ),
        ],
      );
      await tester.tap(find.byKey(const Key('readiness-refresh')));
      await tester.pumpAndSettle();
      expect(find.text('Degraded'), findsWidgets);
      expect(find.text('Restart may fix'), findsOneWidget);

      // Backend goes offline: tapping Refresh must clear stale readiness and
      // display an explicit error notice with Retry.
      api.shouldThrow = true;
      await tester.tap(find.byKey(const Key('readiness-refresh')));
      await tester.pumpAndSettle();
      expect(find.text('System readiness'), findsNothing);
      expect(
        find.text('Could not reach the backend to read readiness.'),
        findsOneWidget,
      );
      expect(find.byKey(const Key('readiness-retry')), findsOneWidget);
    },
  );
}

class _HealthSettingsFakeApi extends TuringApi implements BackendHealthApi {
  BackendHealth health = const BackendHealth(
    ok: true,
    readiness: BackendReadinessStatus.ready,
    components: [
      ComponentHealth(
        id: 'database',
        required: true,
        state: ComponentHealthState.ready,
        remediation: HealthRemediation.none,
        reasonCode: 'ok',
        summary: 'Component is ready.',
      ),
    ],
  );
  bool shouldThrow = false;

  @override
  Future<BackendHealth> checkHealth() async {
    if (shouldThrow) {
      throw const TuringApiException(
        code: 'unavailable',
        message: 'backend offline',
      );
    }
    return health;
  }

  @override
  Future<List<PairedDevice>> listDevices({bool includeRevoked = true}) async =>
      const [];

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError('${invocation.memberName} is not used here');
}

class _RecordingAuthStorage extends _AuthStorage {
  _RecordingAuthStorage(this.onSave);

  final void Function(String provider) onSave;

  @override
  Future<void> saveModelProvider(String provider) async => onSave(provider);
}
