import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:grpc/grpc.dart' as grpc;
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/app.dart';
import 'package:turing_flutter_app/features/chat/chat_screen.dart';
import 'package:turing_flutter_app/features/settings/device_pairing_sheet.dart';
import 'package:turing_flutter_app/features/workspace/memory_page.dart';
import 'package:turing_flutter_app/l10n/app_localizations_delegates.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/approval.dart';
import 'package:turing_flutter_app/models/attention.dart';
import 'package:turing_flutter_app/models/device.dart';
import 'package:turing_flutter_app/models/memory.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/model_provider.dart';
import 'package:turing_flutter_app/models/run_cancellation.dart';
import 'package:turing_flutter_app/models/run_lifecycle.dart';
import 'package:turing_flutter_app/models/run_state.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_deletion.dart';
import 'package:turing_flutter_app/models/session_page.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/auth_storage.dart';
import 'package:turing_flutter_app/networking/device_auth_controller.dart';
import 'package:turing_flutter_app/networking/ed25519.dart';
import 'package:turing_flutter_app/networking/event_source.dart';
import 'package:turing_flutter_app/networking/tls_config.dart';
import 'package:turing_flutter_app/ui/shell/responsive_shell.dart';

import '../support/approval_details.dart';
import '../support/no_automations_api.dart';
import '../support/no_external_agents_api.dart';
import '../support/no_integrations_api.dart';
import '../support/no_mcp_registry_api.dart';
import '../support/no_remote_egress_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_team_api.dart';
import '../support/no_telemetry_api.dart';

class _MobileStorage
    implements
        ClientAuthStorage,
        ThemePreferenceStorage,
        TlsTrustStorage,
        PairedDeviceStorage {
  _MobileStorage({
    this.apiKey = 'tdt_initial',
    this.pairedDevice,
  }) : backendUrl = 'https://hub.example:3000';

  String? backendUrl;
  String? apiKey;
  String? modelProvider = localModelProvider;
  String? localEngineId;
  String? themeMode;
  TuringTlsConfig? tlsConfig;
  PairedDeviceIdentity? pairedDevice;

  @override
  Future<void> save({
    required String backendUrl,
    required String apiKey,
  }) async {
    this.backendUrl = backendUrl;
    this.apiKey = apiKey;
  }

  @override
  Future<String?> readBackendUrl() async => backendUrl;

  @override
  Future<String?> readApiKey() async => apiKey;

  @override
  Future<String?> readModelProvider() async => modelProvider;

  @override
  Future<void> saveModelProvider(String provider) async {
    modelProvider = provider;
  }

  @override
  Future<String?> readLocalEngineId() async => localEngineId;

  @override
  Future<void> saveLocalEngineId(String? engineId) async {
    localEngineId = engineId;
  }

  @override
  Future<String?> readThemeMode() async => themeMode;

  @override
  Future<void> saveThemeMode(String mode) async {
    themeMode = mode;
  }

  @override
  Future<TuringTlsConfig?> readTlsConfig() async => tlsConfig;

  @override
  Future<void> saveTlsConfig(TuringTlsConfig? config) async {
    tlsConfig = config;
  }

  @override
  Future<PairedDeviceIdentity?> readPairedDevice() async => pairedDevice;

  @override
  Future<void> savePairedDevice(PairedDeviceIdentity identity) async {
    pairedDevice = PairedDeviceIdentity.tryParseJson(
      jsonEncode(identity.toJson()),
    );
  }

  @override
  Future<void> clearPairedDevice() async {
    pairedDevice = null;
  }
}

class _ControllableEventSource
    implements TuringEventSource, TuringSessionUpdateSource {
  final List<StreamController<TuringEvent>> sessionControllers = [];
  final List<int?> connectSequences = [];
  final List<StreamController<TuringEvent>> updateControllers = [];
  bool closed = false;

  @override
  Stream<TuringEvent> connect({required String sessionId, int? lastSequence}) {
    if (closed) {
      throw StateError('Channel shutting down.');
    }
    connectSequences.add(lastSequence);
    final controller = StreamController<TuringEvent>();
    sessionControllers.add(controller);
    return controller.stream;
  }

  @override
  Stream<TuringEvent> connectSessionUpdates() {
    if (closed) {
      throw StateError('Channel shutting down.');
    }
    final controller = StreamController<TuringEvent>();
    updateControllers.add(controller);
    return controller.stream;
  }

  @override
  void close() {
    closed = true;
    for (final c in sessionControllers) {
      if (!c.isClosed) unawaited(c.close());
    }
    for (final c in updateControllers) {
      if (!c.isClosed) unawaited(c.close());
    }
  }
}

class _MobileParityApi extends TuringApi
    with
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoIntegrationsApi,
        NoMcpRegistryApi,
        NoRemoteEgressApi,
        NoSessionLifecycleApi,
        NoSkillsApi,
        NoTeamApi,
        NoTelemetryApi {
  bool offline = false;
  bool revokeRefresh = false;
  int refreshCount = 0;
  int attentionReads = 0;
  int sessionListCalls = 0;
  int messagePageCalls = 0;
  int cancelCalls = 0;
  int approveCalls = 0;
  int promoteCalls = 0;

  List<Session> sessions = [
    Session(
      sessionId: 'sess_mob',
      title: 'Mobile thread',
      updatedAt: DateTime.utc(2026, 12, 31, 12, 0),
    ),
  ];
  List<Message> messages = [
    Message(
      messageId: 'm_u1',
      role: 'user',
      content: 'Check status',
      sequence: 1,
      createdAt: DateTime.utc(2026, 12, 31, 12, 0),
      runId: 'run_1',
    ),
    Message(
      messageId: 'm_a1',
      role: 'assistant',
      content: 'Everything is healthy.',
      sequence: 2,
      createdAt: DateTime.utc(2026, 12, 31, 12, 0, 5),
      runId: 'run_1',
    ),
  ];
  int latestEventSeq = 2;

  List<MemoryCandidate> candidates = [
    MemoryCandidate(
      candidateId: 'cand_1',
      kind: MemoryCandidateKind.belief,
      inboxPath: 'inbox/01-mobile.md',
      content: 'Keep mobile summaries concise.',
      contentHash: 'sha256:cand1',
      state: MemoryCandidateState.pending,
      managed: true,
    ),
  ];
  List<MemoryNote> notes = [
    MemoryNote(
      noteId: 'bel_1',
      tier: MemoryTier.belief,
      path: 'beliefs/timezone.md',
      title: 'Primary timezone',
      content: 'Owner works in Pacific time.',
      contentHash: 'sha256:bel1',
      status: MemoryNoteStatus.managed,
    ),
  ];

  @override
  Future<SessionPage> listSessionPage({
    int limit = 50,
    String? cursor,
    SessionListFilter filter = SessionListFilter.active,
  }) async {
    sessionListCalls++;
    if (offline) {
      throw const TuringApiException(code: 'unavailable', message: 'offline');
    }
    return SessionPage(sessions: List.of(sessions));
  }

  @override
  Future<AttentionPage> listAttention({
    String? cursor,
    int limit = 100,
  }) async {
    attentionReads++;
    if (offline) {
      throw const TuringApiException(code: 'unavailable', message: 'offline');
    }
    return const AttentionPage(rows: []);
  }

  @override
  Future<List<Message>> listMessages({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async {
    if (offline) {
      throw const TuringApiException(code: 'unavailable', message: 'offline');
    }
    return List.of(messages);
  }

  @override
  Future<MessagePage> listMessagePage({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async {
    messagePageCalls++;
    if (offline) {
      throw const TuringApiException(code: 'unavailable', message: 'offline');
    }
    return MessagePage(
      messages: List.of(messages),
      latestEventSequence: latestEventSeq,
    );
  }

  @override
  Future<TuringEventPage> listEvents({
    required String sessionId,
    int? after,
    int limit = 500,
  }) async {
    if (offline) {
      throw const TuringApiException(code: 'unavailable', message: 'offline');
    }
    return TuringEventPage(events: const [], latestSequence: latestEventSeq);
  }

  @override
  Future<Map<String, dynamic>> sendMessage({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    String? idempotencyKey,
  }) async {
    return {
      'runId': 'run_live',
      'userMessageId': 'm_u_live',
      'assistantMessageId': 'm_a_live',
    };
  }

  @override
  Future<List<Session>> listSessions({int limit = 50, String? after}) async =>
      List.of(sessions);

  @override
  Future<SessionDeletionReceipt> deleteSession({
    required String sessionId,
  }) async => const SessionDeletionReceipt.completed();

  @override
  Future<RunCancellationStatus> getRunCancellation({
    required String sessionId,
    required String runId,
  }) async {
    return RunCancellationStatus(
      available: true,
      runState: RunState(
        runId: runId,
        userMessageId: 'm_u_live',
        assistantMessageId: 'm_a_live',
        lifecycle: RunLifecycle.running,
        outcomeReason: RunOutcomeReason.none,
        stateVersion: 1,
        stateUpdatedAt: DateTime.utc(2026, 12, 31, 12, 2, 1),
        finishedAt: null,
        hasDisplayableContent: true,
      ),
      progress: CancellationProgress.notCancelled,
    );
  }

  @override
  Future<CancelRunReceipt> cancelRun({
    required String sessionId,
    required String runId,
    required String idempotencyKey,
  }) async {
    cancelCalls++;
    return CancelRunReceipt(
      result: CancelRunResult.accepted,
      runState: RunState(
        runId: runId,
        userMessageId: 'm_u_live',
        assistantMessageId: 'm_a_live',
        lifecycle: RunLifecycle.cancelled,
        outcomeReason: RunOutcomeReason.userCancelled,
        stateVersion: 2,
        stateUpdatedAt: DateTime.utc(2026, 12, 31, 12, 2, 5),
        finishedAt: DateTime.utc(2026, 12, 31, 12, 2, 5),
        hasDisplayableContent: true,
      ),
      progress: CancellationProgress.stopping,
    );
  }

  @override
  Future<ApprovalDetails> getApprovalDetails(
    String approvalId, {
    bool refreshPreview = false,
  }) async => approvalDetails(
    approvalId: approvalId,
    toolName: 'files.update',
    sessionId: 'sess_mob',
    runId: 'run_live',
  );

  @override
  Future<Map<String, dynamic>> approveReviewedApproval(
    ApprovalDetails details, {
    String? comment,
  }) async {
    approveCalls++;
    return {'approvalId': details.approvalId, 'status': 'approved'};
  }

  @override
  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  }) async => {'approvalId': approvalId, 'status': 'denied'};

  @override
  Future<DeviceTokenRefreshChallenge> requestTokenRefreshChallenge({
    required String deviceId,
  }) async {
    if (revokeRefresh) {
      throw const TuringApiException(
        code: 'unauthenticated',
        message: 'device authentication failed',
      );
    }
    if (offline) {
      throw const TuringApiException(code: 'unavailable', message: 'offline');
    }
    return DeviceTokenRefreshChallenge(
      challengeId: 'rch_mob_${refreshCount + 1}',
      challengeNonce: Uint8List.fromList(List.filled(32, 0x55)),
      expiresAt: DateTime.now().toUtc().add(const Duration(seconds: 60)),
    );
  }

  @override
  Future<RefreshedDeviceToken> refreshDeviceToken({
    required String deviceId,
    required String challengeId,
    required Uint8List signature,
    bool revokePreviousTokens = true,
  }) async {
    if (revokeRefresh) {
      throw const TuringApiException(
        code: 'unauthenticated',
        message: 'device authentication failed',
      );
    }
    refreshCount++;
    return RefreshedDeviceToken(
      accessToken: 'tdt_rotated_$refreshCount',
      tokenExpiresAt: DateTime.now().toUtc().add(const Duration(minutes: 15)),
      tokenId: 'tok_rot_$refreshCount',
      scopes: DeviceScope.defaults,
    );
  }

  @override
  Future<MemoryState> listMemoryState() async {
    return MemoryState(
      settings: const MemorySettings(
        enabled: true,
        vaultRoot: '/memory',
        vaultWritable: true,
        unavailableReason: MemoryUnavailableReason.none,
      ),
      persona: const MemoryDocument(
        content: '# Persona\n\nBe concise.\n',
        contentHash: 'sha256:persona',
        status: MemoryNoteStatus.unmanaged,
        unavailableReason: MemoryUnavailableReason.none,
      ),
      profile: const MemoryDocument(
        content: '# Profile\n\nMobile user.\n',
        contentHash: 'sha256:profile',
        status: MemoryNoteStatus.managed,
        unavailableReason: MemoryUnavailableReason.none,
      ),
      tiers: const [
        MemoryTierState(tier: MemoryTier.persona, enabled: true, noteCount: 1),
        MemoryTierState(tier: MemoryTier.profile, enabled: true, noteCount: 1),
        MemoryTierState(tier: MemoryTier.belief, enabled: true, noteCount: 1),
      ],
      notes: List.of(notes),
      candidates: List.of(candidates),
    );
  }

  @override
  Future<MemoryCandidate> promoteMemoryCandidate({
    required String candidateId,
    required String expectedCandidateHash,
    String editedContent = '',
  }) async {
    promoteCalls++;
    final cand = candidates.firstWhere((c) => c.candidateId == candidateId);
    candidates = candidates
        .where((c) => c.candidateId != candidateId)
        .toList();
    return MemoryCandidate(
      candidateId: cand.candidateId,
      kind: cand.kind,
      inboxPath: cand.inboxPath,
      content: editedContent.isEmpty ? cand.content : editedContent,
      contentHash: cand.contentHash,
      state: MemoryCandidateState.promoted,
      managed: true,
    );
  }

  @override
  Future<Map<String, dynamic>> createSession({String? title}) async => {
    'sessionId': 'sess_new',
    'createdAt': '2026-12-31T12:00:00.000Z',
  };

  @override
  Future<Session> getSession({required String sessionId}) async =>
      sessions.first;

  @override
  Future<List<SearchHit>> searchMessages({
    required String query,
    int limit = 50,
  }) async => const [];

  @override
  Future<List<ToolDescriptor>> listTools() async => const [];

  @override
  Future<List<AgentDescriptor>> listAgents() async => const [];
}

void main() {
  testWidgets(
    'AppLifecycleState.resumed survives offline and cleanly resyncs chat without duplicating messages',
    (tester) async {
      tester.view.physicalSize = const Size(390, 844);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);

      final api = _MobileParityApi();
      final source = _ControllableEventSource();
      var beforeReconnectCalls = 0;

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: ChatScreen(
            sessionId: 'sess_mob',
            apiClient: api,
            eventSource: source,
            onBeforeReconnect: () async {
              beforeReconnectCalls++;
            },
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Everything is healthy.'), findsOneWidget);
      expect(source.connectSequences, [0]);

      // Deliver a live event at sequence 2 so `_lastSeenEventSequence` genuinely
      // reflects delivered events (never advancing ahead of undelivered replay).
      source.sessionControllers.first.add(
        TuringEvent(
          eventId: 'ev_2',
          traceId: 'tr_2',
          runId: 'run_1',
          type: 'agent.run.completed',
          sessionId: 'sess_mob',
          sequence: 2,
          createdAt: DateTime.utc(2026, 12, 31, 12, 0, 5),
          payload: const {'runId': 'run_1'},
        ),
      );
      await tester.pump();

      // Simulate stream dropping while phone goes to background & offline.
      api.offline = true;
      await source.sessionControllers.first.close();
      await tester.pumpAndSettle();

      expect(
        find.text(
          'Connection to the session lost. Reopen the session to continue.',
        ),
        findsAtLeastNWidgets(1),
      );
      expect(find.byKey(const Key('chat-reconnect-button')), findsOneWidget);

      // Resuming while still offline must not crash or blank messages.
      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);
      expect(beforeReconnectCalls, 1);
      expect(api.messagePageCalls, 2);
      expect(find.text('Everything is healthy.'), findsOneWidget);
      expect(find.byKey(const Key('chat-reconnect-button')), findsOneWidget);

      // Hub comes back online with a reply persisted while backgrounded.
      api.offline = false;
      api.messages = [
        ...api.messages,
        Message(
          messageId: 'm_a2',
          role: 'assistant',
          content: 'Finished while you were away.',
          sequence: 3,
          createdAt: DateTime.utc(2026, 12, 31, 12, 1),
          runId: 'run_2',
        ),
      ];
      api.latestEventSeq = 5;

      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);

      // Transcript resynced cleanly with zero duplicated messages and stream
      // resumed from last seen sequence rather than replaying from 0.
      expect(api.messagePageCalls, 3);
      expect(source.connectSequences, [0, 2]);
      expect(find.byKey(const Key('chat-reconnect-button')), findsNothing);
      expect(find.text('Everything is healthy.'), findsOneWidget);
      expect(find.text('Finished while you were away.'), findsOneWidget);

      await tester.pumpWidget(const SizedBox.shrink());
    },
  );

  testWidgets(
    'paired device refreshes expiring token on resume and surfaces explicit revocation recovery',
    (tester) async {
      tester.view.physicalSize = const Size(360, 780);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);

      final kp = Ed25519.generateKeyPair();
      final storage = _MobileStorage(
        apiKey: 'tdt_expiring',
        pairedDevice: PairedDeviceIdentity(
          deviceId: 'dev_phone_1',
          displayName: 'Pixel 9',
          privateKeySeedBase64: base64Encode(kp.seed),
          publicKeyBase64: base64Encode(kp.publicKey),
          publicKeyFingerprint: kp.fingerprintHex,
          scopes: DeviceScope.defaults,
          tokenId: 'tok_1',
          // Already within 2-minute refresh lead window -> triggers rotation.
          tokenExpiresAt: DateTime.now().toUtc().add(
            const Duration(seconds: 30),
          ),
        ),
      );
      final api = _MobileParityApi();
      final sources = <_ControllableEventSource>[];

      await tester.pumpWidget(
        TuringApp(
          authStorage: storage,
          apiFactory: ({required baseUrl, required apiKey}) => api,
          eventSourceFactory: ({required baseUrl, required apiKey}) {
            final src = _ControllableEventSource();
            sources.add(src);
            return src;
          },
        ),
      );
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);

      // Proactive Ed25519 refresh rotated the short-lived bearer token.
      expect(api.refreshCount, 1);
      expect(storage.apiKey, 'tdt_rotated_1');

      // Now revoke the device server-side and emit UNAUTHENTICATED on the
      // session update stream (exactly what orchestrator TrackStream sends).
      api.revokeRefresh = true;
      sources.last.updateControllers.last.addError(
        const grpc.GrpcError.unauthenticated(
          'device credential is no longer valid',
        ),
      );
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);

      // Explicit revocation banner with single primary Pair again CTA appears.
      expect(find.byKey(const Key('shell-device-revoked-banner')), findsOneWidget);
      expect(find.byKey(const Key('shell-pair-again-button')), findsOneWidget);

      // Resuming after revocation must NEVER clear the revoked banner via the
      // local token expiry clock.
      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('shell-device-revoked-banner')), findsOneWidget);

      await tester.tap(find.byKey(const Key('shell-pair-again-button')));
      await tester.pumpAndSettle();
      expect(find.byType(DevicePairingDialog), findsOneWidget);
      expect(tester.takeException(), isNull);

      await tester.tap(find.byTooltip('Close'));
      await tester.pumpAndSettle();
      await tester.pumpWidget(const SizedBox.shrink());
    },
  );

  testWidgets(
    'auth banners never unmount open chat or reuse closed event sources',
    (tester) async {
      tester.view.physicalSize = const Size(390, 844);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);

      final api = _MobileParityApi();
      final authStatus = ValueNotifier<DeviceAuthStatus>(
        DeviceAuthStatus.active,
      );
      addTearDown(authStatus.dispose);
      final chatSource = _ControllableEventSource();

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: ResponsiveShell(
            apiClient: api,
            deviceAuthStatus: authStatus,
            eventSourceFactory: () => chatSource,
          ),
        ),
      );
      await tester.pumpAndSettle();

      // Open drawer on compact viewport and select the conversation.
      await tester.tap(find.byTooltip('Open navigation menu'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Mobile thread'));
      await tester.pumpAndSettle();

      // Type a draft message in the open chat.
      await tester.enterText(find.byType(TextField), 'unsent mobile draft');
      await tester.pump();
      expect(chatSource.closed, isFalse);

      // Flip through refreshing, offline, active, and revoked banners.
      for (final next in const [
        DeviceAuthStatus.refreshing,
        DeviceAuthStatus.offline,
        DeviceAuthStatus.active,
        DeviceAuthStatus.revoked,
      ]) {
        authStatus.value = next;
        await tester.pump();
        expect(tester.takeException(), isNull);
        expect(chatSource.closed, isFalse);
        expect(find.text('unsent mobile draft'), findsOneWidget);
      }
      expect(find.byKey(const Key('shell-device-revoked-banner')), findsOneWidget);

      await tester.pumpWidget(const SizedBox.shrink());
    },
  );

  testWidgets(
    'token rotation on resume preserves active conversation and composer draft',
    (tester) async {
      tester.view.physicalSize = const Size(390, 844);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);

      final kp = Ed25519.generateKeyPair();
      final storage = _MobileStorage(
        apiKey: 'tdt_initial',
        pairedDevice: PairedDeviceIdentity(
          deviceId: 'dev_phone_rot',
          displayName: 'Pixel 9',
          privateKeySeedBase64: base64Encode(kp.seed),
          publicKeyBase64: base64Encode(kp.publicKey),
          publicKeyFingerprint: kp.fingerprintHex,
          scopes: DeviceScope.defaults,
          tokenId: 'tok_init',
          backendUrl: 'https://hub.example:3000',
          // Valid for now; will be expired before resume triggers rotation.
          tokenExpiresAt: DateTime.now().toUtc().add(
            const Duration(minutes: 10),
          ),
        ),
      );
      final api = _MobileParityApi();
      final sources = <_ControllableEventSource>[];

      await tester.pumpWidget(
        TuringApp(
          authStorage: storage,
          apiFactory: ({required baseUrl, required apiKey}) => api,
          eventSourceFactory: ({required baseUrl, required apiKey}) {
            final src = _ControllableEventSource();
            sources.add(src);
            return src;
          },
        ),
      );
      await tester.pumpAndSettle();
      expect(api.refreshCount, 0);

      // Open the conversation and type a draft.
      await tester.tap(find.byTooltip('Open navigation menu'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Mobile thread'));
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextField), 'keep my draft');
      await tester.pump();

      final sessionsBefore = api.sessionListCalls;
      // Expire the stored token while backgrounded, then send real resume.
      storage.pairedDevice = storage.pairedDevice!.withRefreshedToken(
        tokenId: 'tok_init',
        tokenExpiresAt: DateTime.now().toUtc().subtract(
          const Duration(seconds: 5),
        ),
      );
      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
      await tester.pumpAndSettle();
      expect(tester.takeException(), isNull);

      // Token rotated seamlessly, session list resynced, AND active chat +
      // draft survived intact without unmounting ResponsiveShell!
      expect(api.refreshCount, 1);
      expect(storage.apiKey, 'tdt_rotated_1');
      expect(api.sessionListCalls, greaterThan(sessionsBefore));
      expect(find.byType(ChatScreen), findsOneWidget);
      expect(find.text('keep my draft'), findsOneWidget);

      await tester.pumpWidget(const SizedBox.shrink());
    },
  );

  testWidgets(
    'dropping initial stream before replay finishes still recovers pending approval on reconnect',
    (tester) async {
      tester.view.physicalSize = const Size(390, 844);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);

      final api = _MobileParityApi()..latestEventSeq = 10;
      final source = _ControllableEventSource();

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: ChatScreen(
            sessionId: 'sess_mob',
            apiClient: api,
            eventSource: source,
          ),
        ),
      );
      await tester.pumpAndSettle();

      // Stream drops BEFORE any event (including approval at seq 8) arrived.
      await source.sessionControllers.first.close();
      await tester.pumpAndSettle();

      // Reconnect must resume from 0 (not 10!) so undelivered approval replays.
      await tester.tap(find.byKey(const Key('chat-reconnect-button')));
      await tester.pumpAndSettle();
      expect(source.connectSequences, [0, 0]);

      source.sessionControllers.last.add(
        TuringEvent(
          eventId: 'ev_8',
          traceId: 'tr_8',
          runId: 'run_live',
          type: 'approval.requested',
          sessionId: 'sess_mob',
          sequence: 8,
          createdAt: DateTime.utc(2026, 12, 31, 12, 2),
          payload: const {
            'approvalId': 'appr_missed_1',
            'runId': 'run_live',
            'toolName': 'files.update',
          },
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Approve'), findsOneWidget);

      await tester.pumpWidget(const SizedBox.shrink());
    },
  );

  testWidgets(
    'offline proactive refresh retries with backoff and Retry stays offline while hub is down',
    (tester) async {
      tester.view.physicalSize = const Size(390, 844);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);

      final kp = Ed25519.generateKeyPair();
      final storage = _MobileStorage(
        apiKey: 'tdt_expiring',
        pairedDevice: PairedDeviceIdentity(
          deviceId: 'dev_retry',
          displayName: 'Pixel 9',
          privateKeySeedBase64: base64Encode(kp.seed),
          publicKeyBase64: base64Encode(kp.publicKey),
          publicKeyFingerprint: kp.fingerprintHex,
          scopes: DeviceScope.defaults,
          tokenId: 'tok_1',
          backendUrl: 'https://hub.example:3000',
          tokenExpiresAt: DateTime.now().toUtc().add(
            const Duration(seconds: 30),
          ),
        ),
      );
      final api = _MobileParityApi()..offline = true;

      await tester.pumpWidget(
        TuringApp(
          authStorage: storage,
          apiFactory: ({required baseUrl, required apiKey}) => api,
          eventSourceFactory: ({required baseUrl, required apiKey}) =>
              _ControllableEventSource(),
        ),
      );
      await tester.pump();
      await tester.pump();

      // Offline banner is visible after initial proactive refresh fails.
      expect(find.byKey(const Key('shell-device-offline-banner')), findsOneWidget);

      // Tapping Retry while still offline must keep the offline banner up.
      await tester.tap(find.byKey(const Key('shell-retry-connection')));
      await tester.pump();
      await tester.pump();
      expect(find.byKey(const Key('shell-device-offline-banner')), findsOneWidget);

      // Hub recovers -> scheduled backoff timer rotates token automatically.
      api.offline = false;
      await tester.pump(const Duration(seconds: 5));
      await tester.pump();
      expect(api.refreshCount, 1);
      expect(storage.apiKey, 'tdt_rotated_1');
      expect(find.byKey(const Key('shell-device-offline-banner')), findsNothing);

      await tester.pumpWidget(const SizedBox.shrink());
    },
  );

  testWidgets(
    'resuming while chat stream looks healthy still resyncs missed messages cleanly',
    (tester) async {
      tester.view.physicalSize = const Size(390, 844);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);

      final api = _MobileParityApi();
      final source = _ControllableEventSource();

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: ChatScreen(
            sessionId: 'sess_mob',
            apiClient: api,
            eventSource: source,
          ),
        ),
      );
      await tester.pumpAndSettle();

      // Stream stays open (no onDone), but a message committed while paused.
      api.messages = [
        ...api.messages,
        Message(
          messageId: 'm_a3',
          role: 'assistant',
          content: 'Synced while stream stayed open.',
          sequence: 3,
          createdAt: DateTime.utc(2026, 12, 31, 12, 3),
          runId: 'run_3',
        ),
      ];

      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.inactive);
      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.resumed);
      await tester.pumpAndSettle();

      expect(find.text('Everything is healthy.'), findsOneWidget);
      expect(find.text('Synced while stream stayed open.'), findsOneWidget);

      await tester.pumpWidget(const SizedBox.shrink());
    },
  );

  for (final size in const [Size(360, 780), Size(390, 844), Size(740, 360)]) {
    testWidgets(
      'compact viewport ${size.width.toInt()}x${size.height.toInt()} handles chat, cancel, approval, and memory review with zero overflow',
      (tester) async {
        tester.view.physicalSize = size;
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);

        final api = _MobileParityApi();
        final source = _ControllableEventSource();

        // 1) Chat send + live replay + Stop cancel + Approval review.
        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: ChatScreen(
              sessionId: 'sess_mob',
              apiClient: api,
              eventSource: source,
            ),
          ),
        );
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);

        await tester.enterText(
          find.byType(TextField),
          'Run my mobile task',
        );
        await tester.pump();
        await tester.tap(find.byIcon(Icons.send));
        await tester.pumpAndSettle();

        source.sessionControllers.first.add(
          TuringEvent(
            eventId: 'ev_3',
            traceId: 'tr_3',
            runId: 'run_live',
            type: 'message.delta',
            sessionId: 'sess_mob',
            sequence: 3,
            createdAt: DateTime.utc(2026, 12, 31, 12, 2, 0),
            payload: const {
              'runId': 'run_live',
              'messageId': 'm_a_live',
              'delta': 'Working on your mobile request…',
            },
          ),
        );
        source.sessionControllers.first.add(
          TuringEvent(
            eventId: 'ev_4',
            traceId: 'tr_4',
            runId: 'run_live',
            type: 'run.started',
            sessionId: 'sess_mob',
            sequence: 4,
            createdAt: DateTime.utc(2026, 12, 31, 12, 2, 1),
            runState: RunState(
              runId: 'run_live',
              userMessageId: 'm_u_live',
              assistantMessageId: 'm_a_live',
              lifecycle: RunLifecycle.running,
              outcomeReason: RunOutcomeReason.none,
              stateVersion: 1,
              stateUpdatedAt: DateTime.utc(2026, 12, 31, 12, 2, 1),
              finishedAt: null,
              hasDisplayableContent: true,
            ),
            payload: const {'runId': 'run_live'},
          ),
        );
        source.sessionControllers.first.add(
          TuringEvent(
            eventId: 'ev_5',
            traceId: 'tr_5',
            runId: 'run_live',
            type: 'approval.requested',
            sessionId: 'sess_mob',
            sequence: 5,
            createdAt: DateTime.utc(2026, 12, 31, 12, 2, 2),
            payload: const {
              'approvalId': 'appr_mob_1',
              'runId': 'run_live',
              'toolName': 'files.update',
            },
          ),
        );
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);
        expect(
          find.textContaining('Working on your mobile request'),
          findsOneWidget,
        );

        // Approval card rendered and approves cleanly on compact viewport.
        final approveButton = find.text('Approve');
        expect(approveButton, findsOneWidget);
        await tester.ensureVisible(approveButton);
        await tester.tap(approveButton);
        await tester.pumpAndSettle();
        expect(api.approveCalls, 1);
        expect(tester.takeException(), isNull);

        // Once the approval resolves, Stop remains visible and cancels the run.
        source.sessionControllers.first.add(
          TuringEvent(
            eventId: 'ev_6',
            traceId: 'tr_6',
            runId: 'run_live',
            type: 'approval.consumed',
            sessionId: 'sess_mob',
            sequence: 6,
            createdAt: DateTime.utc(2026, 12, 31, 12, 2, 3),
            payload: const {'approvalId': 'appr_mob_1', 'runId': 'run_live'},
          ),
        );
        await tester.pumpAndSettle();

        final stopButton = find.text('Stop');
        expect(stopButton, findsOneWidget);
        await tester.ensureVisible(stopButton);
        await tester.tap(stopButton);
        await tester.pumpAndSettle();
        expect(api.cancelCalls, 1);
        expect(tester.takeException(), isNull);

        // 2) Memory review page on the same compact viewport.
        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: Scaffold(body: MemoryPage(apiClient: api)),
          ),
        );
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);
        expect(
          find.textContaining('Keep mobile summaries concise.'),
          findsOneWidget,
        );
        expect(find.textContaining('Primary timezone'), findsOneWidget);

        await tester.pumpWidget(const SizedBox.shrink());
      },
    );
  }
}
