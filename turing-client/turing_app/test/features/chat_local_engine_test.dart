import 'dart:async';

import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/chat/chat_screen.dart';
import 'package:turing_flutter_app/l10n/app_localizations_delegates.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/memory.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/model_provider.dart';
import 'package:turing_flutter_app/models/remote_egress.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_deletion.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/auth_storage.dart';
import 'package:turing_flutter_app/networking/event_source.dart';

import '../support/no_automations_api.dart';
import '../support/no_external_agents_api.dart';
import '../support/no_integrations_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_team_api.dart';
import '../support/no_telemetry_api.dart';

void main() {
  testWidgets(
    'ChatScreen forwards localEngineId to prepareRemoteEgress and sendMessage',
    (tester) async {
      final api = _LocalEngineChatApi();
      final events = _FakeEventSource();
      addTearDown(events.close);

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: Scaffold(
            body: ChatScreen(
              sessionId: 'sess-1',
              apiClient: api,
              eventSource: events,
              embedded: true,
              modelProvider: localModelProvider,
              localEngineId: localEngineIdDs4,
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), 'Run on DS4');
      await tester.pump();
      await tester.tap(find.byIcon(Icons.send));
      await tester.pumpAndSettle();

      expect(api.preparedLocalEngines, [localEngineIdDs4]);
      expect(api.sentLocalEngines, [localEngineIdDs4]);
    },
  );

  testWidgets(
    'retry after late localEngineId arrival preserves original idempotencyKey and null engine',
    (tester) async {
      final api = _LocalEngineChatApi()..failNextSend = true;
      final events = _FakeEventSource();
      addTearDown(events.close);

      Future<void> pumpWithEngine(String? engineId) => tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: Scaffold(
            body: ChatScreen(
              sessionId: 'sess-1',
              apiClient: api,
              eventSource: events,
              embedded: true,
              modelProvider: localModelProvider,
              localEngineId: engineId,
            ),
          ),
        ),
      );

      // First send happens before routing finishes loading (localEngineId == null).
      await pumpWithEngine(null);
      await tester.pumpAndSettle();

      await tester.enterText(find.byType(TextField), 'Idempotent message');
      await tester.pump();
      await tester.tap(find.byIcon(Icons.send));
      await tester.pumpAndSettle();

      expect(api.sentIdempotencyKeys, hasLength(1));
      expect(api.sentLocalEngines, [null]);
      final firstKey = api.sentIdempotencyKeys.single;

      // Routing now finishes loading and updates ChatScreen.localEngineId to ds4.
      api.failNextSend = false;
      await pumpWithEngine(localEngineIdDs4);
      await tester.pumpAndSettle();

      // Retrying the restored text must reuse the original idempotency key and
      // original null localEngineId so the backend deduplicates the retry.
      await tester.tap(find.byIcon(Icons.send));
      await tester.pumpAndSettle();

      expect(api.sentIdempotencyKeys, [firstKey, firstKey]);
      expect(api.sentLocalEngines, [null, null]);
    },
  );

  test(
    'AuthStorage trims localEngineId on save and deletes key on null or blank',
    () async {
      TestWidgetsFlutterBinding.ensureInitialized();
      FlutterSecureStorage.setMockInitialValues({});
      const storage = AuthStorage();

      expect(await storage.readLocalEngineId(), isNull);

      await storage.saveLocalEngineId('  ds4  ');
      expect(await storage.readLocalEngineId(), localEngineIdDs4);

      await storage.saveLocalEngineId('   ');
      expect(await storage.readLocalEngineId(), isNull);

      await storage.saveLocalEngineId(localEngineIdOllama);
      expect(await storage.readLocalEngineId(), localEngineIdOllama);

      await storage.saveLocalEngineId(null);
      expect(await storage.readLocalEngineId(), isNull);
    },
  );
}

class _FakeEventSource implements TuringEventSource {
  final _controller = StreamController<TuringEvent>.broadcast();

  @override
  Stream<TuringEvent> connect({required String sessionId, int? lastSequence}) {
    return _controller.stream;
  }

  @override
  void close() {
    if (!_controller.isClosed) {
      unawaited(_controller.close());
    }
  }
}

class _LocalEngineChatApi extends TuringApi
    with
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoIntegrationsApi,
        NoSessionLifecycleApi,
        NoSkillsApi,
        NoTeamApi,
        NoTelemetryApi {
  final List<String?> preparedLocalEngines = [];
  final List<String?> sentLocalEngines = [];
  final List<String?> sentIdempotencyKeys = [];
  bool failNextSend = false;

  @override
  Future<RemoteEgressDisclosure?> prepareRemoteEgress({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
  }) async {
    preparedLocalEngines.add(null);
    return null;
  }

  @override
  Future<RemoteEgressDisclosure?> prepareRemoteEgressWithAttachments({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
    MemoryControl? memoryControl,
    List<String> attachmentIds = const [],
    String? localEngineId,
  }) async {
    preparedLocalEngines.add(localEngineId);
    return null;
  }

  @override
  Future<Map<String, dynamic>> sendMessage({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    String? idempotencyKey,
  }) async {
    sentLocalEngines.add(null);
    sentIdempotencyKeys.add(idempotencyKey);
    if (failNextSend) {
      throw const TuringApiException(
        code: 'unavailable',
        message: 'temporary drop',
      );
    }
    return {'runId': 'run_1', 'status': 'queued'};
  }

  @override
  Future<Map<String, dynamic>> sendMessageWithAttachments({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
    RemoteEgressConsent? consent,
    MemoryControl? memoryControl,
    List<String> attachmentIds = const [],
    String? localEngineId,
  }) async {
    sentLocalEngines.add(localEngineId);
    sentIdempotencyKeys.add(idempotencyKey);
    if (failNextSend) {
      throw const TuringApiException(
        code: 'unavailable',
        message: 'temporary drop',
      );
    }
    return {'runId': 'run_1', 'status': 'queued'};
  }

  @override
  Future<List<Session>> listSessions({int limit = 50, String? after}) async =>
      const [];

  @override
  Future<Session> getSession({required String sessionId}) async => Session(
    sessionId: sessionId,
    title: 'Test',
    updatedAt: DateTime.utc(2026),
  );

  @override
  Future<List<AgentDescriptor>> listAgents() async => const [];

  @override
  Future<List<ToolDescriptor>> listTools() async => const [];

  @override
  Future<Map<String, dynamic>> createSession({String? title}) async => {
    'sessionId': 'sess-1',
    'createdAt': '2026-01-01T00:00:00Z',
  };

  @override
  Future<SessionDeletionReceipt> deleteSession({
    required String sessionId,
  }) async => SessionDeletionReceipt(
    sessionId: sessionId,
    state: SessionDeletionState.completed,
    retryable: false,
    lifecycleVersion: 1,
  );

  @override
  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  }) async => const {};

  @override
  Future<TuringEventPage> listEvents({
    required String sessionId,
    int? after,
    int limit = 500,
  }) async => const TuringEventPage(events: [], latestSequence: 0);

  @override
  Future<List<Message>> listMessages({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async => const [];

  @override
  Future<List<SearchHit>> searchMessages({
    required String query,
    int limit = 50,
  }) async => const [];
}
