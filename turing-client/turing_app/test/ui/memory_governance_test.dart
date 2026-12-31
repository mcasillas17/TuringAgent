import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/chat/chat_screen.dart';
import 'package:turing_flutter_app/features/chat/remote_egress_dialog.dart';
import 'package:turing_flutter_app/features/workspace/memory_page.dart';
import 'package:turing_flutter_app/features/workspace/session_agent_bar.dart';
import 'package:turing_flutter_app/l10n/app_localizations_delegates.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/external_agent.dart';
import 'package:turing_flutter_app/models/memory.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/model_provider.dart';
import 'package:turing_flutter_app/models/remote_egress.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/event_source.dart';

class _GovernanceFakeApi extends TuringApi {
  _GovernanceFakeApi();

  bool masterEnabled = true;
  bool personaEnabled = true;
  bool profileEnabled = true;
  bool beliefEnabled = true;
  MemorySensitivity personaSensitivity = MemorySensitivity.remoteOk;
  MemorySensitivity profileSensitivity = MemorySensitivity.remoteOk;
  MemorySensitivity noteSensitivity = MemorySensitivity.localOnly;

  SessionMemorySettings sessionMemory = const SessionMemorySettings(
    sessionId: 'sess-1',
    control: MemoryControl(),
  );

  final List<(MemoryTier, bool)> tierToggleCalls = [];
  final List<(MemoryTier, MemorySensitivity)> tierSensitivityCalls = [];
  final List<(String, MemorySensitivity)> noteSensitivityCalls = [];
  final List<MemoryControl> sessionMemorySaves = [];
  final List<MemoryControl?> sentMemoryControls = [];
  bool failNextSessionMemoryLoad = false;
  bool failNextSend = false;
  final List<MemorySensitivityOverride> overrides = [
    const MemorySensitivityOverride(
      overrideId: 'ovr-1',
      targetKind: MemorySensitivityTargetKind.persona,
      targetId: 'persona.md',
      destinationKind: MemorySensitivityDestinationKind.remoteModel,
      destination: 'api.openai.com',
      allowed: true,
    ),
  ];
  final List<String> deletedOverrideIds = [];

  @override
  Future<MemoryState> listMemoryState() async => MemoryState(
    settings: MemorySettings(
      enabled: masterEnabled,
      vaultRoot: '/Users/example/memory',
      vaultWritable: true,
      unavailableReason: masterEnabled
          ? MemoryUnavailableReason.none
          : MemoryUnavailableReason.disabled,
    ),
    persona: MemoryDocument(
      content: 'Speak plainly.',
      contentHash: 'sha256:p',
      status: MemoryNoteStatus.unmanaged,
      unavailableReason: masterEnabled && personaEnabled
          ? MemoryUnavailableReason.none
          : MemoryUnavailableReason.disabled,
      sensitivity: personaSensitivity,
    ),
    profile: MemoryDocument(
      content: 'Keeps bees.',
      contentHash: 'sha256:pr',
      status: MemoryNoteStatus.managed,
      unavailableReason: masterEnabled && profileEnabled
          ? MemoryUnavailableReason.none
          : MemoryUnavailableReason.disabled,
      sensitivity: profileSensitivity,
    ),
    tiers: [
      MemoryTierState(
        tier: MemoryTier.persona,
        enabled: masterEnabled && personaEnabled,
        noteCount: 1,
        unavailableReason: masterEnabled && personaEnabled
            ? MemoryUnavailableReason.none
            : MemoryUnavailableReason.disabled,
      ),
      MemoryTierState(
        tier: MemoryTier.profile,
        enabled: masterEnabled && profileEnabled,
        noteCount: 1,
        unavailableReason: masterEnabled && profileEnabled
            ? MemoryUnavailableReason.none
            : MemoryUnavailableReason.disabled,
      ),
      MemoryTierState(
        tier: MemoryTier.belief,
        enabled: masterEnabled && beliefEnabled,
        noteCount: 1,
        pendingCandidateCount: 1,
        unavailableReason: masterEnabled && beliefEnabled
            ? MemoryUnavailableReason.none
            : MemoryUnavailableReason.disabled,
      ),
    ],
    notes: [
      MemoryNote(
        noteId: 'note-1',
        path: 'beliefs/editor.md',
        title: 'Editor',
        content: 'Prefers Neovim.',
        contentHash: 'sha256:n1',
        status: MemoryNoteStatus.managed,
        tier: MemoryTier.belief,
        unavailableReason: MemoryUnavailableReason.none,
        sensitivity: noteSensitivity,
        provenance: const [
          MemoryProvenance(
            kind: MemoryProvenanceKind.promotedFromCandidate,
            sourceSessionId: 'sess-parent',
            sourceSessionTitle: 'Quarterly roadmap (🔬 Research)',
            evidenceCount: 1,
          ),
        ],
      ),
    ],
    candidates: [
      MemoryCandidate(
        candidateId: 'cand-1',
        kind: MemoryCandidateKind.belief,
        inboxPath: 'inbox/01-editor.md',
        content: 'Prefers Neovim.',
        contentHash: 'sha256:c1',
        state: MemoryCandidateState.pending,
        managed: true,
        unavailableReason: MemoryUnavailableReason.none,
        sensitivity: MemorySensitivity.localOnly,
        provenance: const [
          MemoryProvenance(
            kind: MemoryProvenanceKind.promotedFromCandidate,
            sourceSessionId: 'sess-parent',
            sourceSessionTitle: 'Quarterly roadmap (🔬 Research)',
            evidenceCount: 1,
          ),
        ],
      ),
    ],
  );

  @override
  Future<MemorySettings> setMemoryEnabled({required bool enabled}) async {
    masterEnabled = enabled;
    return MemorySettings(enabled: enabled);
  }

  @override
  Future<MemorySettings> setMemoryTierEnabled({
    required MemoryTier tier,
    required bool enabled,
  }) async {
    tierToggleCalls.add((tier, enabled));
    switch (tier) {
      case MemoryTier.persona:
        personaEnabled = enabled;
      case MemoryTier.profile:
        profileEnabled = enabled;
      case MemoryTier.belief:
        beliefEnabled = enabled;
      case MemoryTier.unspecified:
      case MemoryTier.note:
        masterEnabled = enabled;
    }
    return MemorySettings(enabled: masterEnabled);
  }

  @override
  Future<MemorySettings> setMemoryTierSensitivity({
    required MemoryTier tier,
    required MemorySensitivity sensitivity,
  }) async {
    tierSensitivityCalls.add((tier, sensitivity));
    if (tier == MemoryTier.persona) personaSensitivity = sensitivity;
    if (tier == MemoryTier.profile) profileSensitivity = sensitivity;
    return MemorySettings(enabled: masterEnabled);
  }

  @override
  Future<MemoryNote> setMemoryNoteSensitivity({
    required String noteId,
    required MemorySensitivity sensitivity,
  }) async {
    noteSensitivityCalls.add((noteId, sensitivity));
    noteSensitivity = sensitivity;
    return MemoryNote(
      noteId: noteId,
      path: 'beliefs/editor.md',
      title: 'Editor',
      content: 'Prefers Neovim.',
      contentHash: 'sha256:n1',
      status: MemoryNoteStatus.managed,
      tier: MemoryTier.belief,
      sensitivity: sensitivity,
      unavailableReason: MemoryUnavailableReason.none,
    );
  }

  @override
  Future<ExternalAgent?> getSessionAgent({required String sessionId}) async =>
      null;

  @override
  Future<SessionMemorySettings> getSessionMemorySettings({
    required String sessionId,
  }) async {
    if (failNextSessionMemoryLoad) {
      failNextSessionMemoryLoad = false;
      throw const TuringApiException(
        code: 'unavailable',
        message: 'backend unavailable',
      );
    }
    return sessionMemory;
  }

  @override
  Future<List<MemorySensitivityOverride>> listMemorySensitivityOverrides({
    MemorySensitivityTargetKind targetKind =
        MemorySensitivityTargetKind.unspecified,
    String targetId = '',
    MemorySensitivityDestinationKind destinationKind =
        MemorySensitivityDestinationKind.unspecified,
    String destination = '',
  }) async => List<MemorySensitivityOverride>.of(overrides);

  @override
  Future<MemorySensitivityOverride> setMemorySensitivityOverride({
    required MemorySensitivityTargetKind targetKind,
    required String targetId,
    required MemorySensitivityDestinationKind destinationKind,
    required String destination,
    required bool allowed,
  }) async {
    final created = MemorySensitivityOverride(
      overrideId: 'ovr-${overrides.length + 1}',
      targetKind: targetKind,
      targetId: targetId.isEmpty ? 'persona.md' : targetId,
      destinationKind: destinationKind,
      destination: destination,
      allowed: allowed,
    );
    overrides.add(created);
    return created;
  }

  @override
  Future<bool> deleteMemorySensitivityOverride({
    required String overrideId,
  }) async {
    deletedOverrideIds.add(overrideId);
    overrides.removeWhere((row) => row.overrideId == overrideId);
    return true;
  }

  @override
  Future<SessionMemorySettings> setSessionMemorySettings({
    required String sessionId,
    required MemoryControl control,
  }) async {
    sessionMemorySaves.add(control);
    sessionMemory = SessionMemorySettings(
      sessionId: sessionId,
      control: control,
    );
    return sessionMemory;
  }

  @override
  Future<List<Message>> listMessages({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async => const [];

  @override
  Future<TuringEventPage> listEvents({
    required String sessionId,
    int? after,
    int limit = 500,
  }) async => const TuringEventPage(events: [], latestSequence: 0);

  @override
  Future<RemoteEgressDisclosure?> prepareRemoteEgressWithMemoryControl({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
    MemoryControl? memoryControl,
  }) async => null;

  @override
  Future<Map<String, dynamic>> sendMessage({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    String? idempotencyKey,
  }) async {
    sentMemoryControls.add(null);
    return {'runId': 'run-1'};
  }

  @override
  Future<Map<String, dynamic>> sendMessageWithMemoryControl({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
    RemoteEgressConsent? consent,
    MemoryControl? memoryControl,
  }) async {
    if (failNextSend) {
      failNextSend = false;
      throw const TuringApiException(code: 'unavailable', message: 'send failed');
    }
    sentMemoryControls.add(memoryControl);
    return {'runId': 'run-2'};
  }

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError('${invocation.memberName} not implemented');
}

class _NoopEventSource implements TuringEventSource {
  final _controller = StreamController<TuringEvent>.broadcast();

  @override
  Stream<TuringEvent> connect({
    required String sessionId,
    int? lastSequence,
  }) => _controller.stream;

  @override
  Future<void> close() => _controller.close();
}

Widget _app(Widget child) => MaterialApp(
  localizationsDelegates: appLocalizationsDelegates,
  supportedLocales: AppLocalizations.supportedLocales,
  home: Scaffold(body: child),
);

void main() {
  testWidgets(
    'MemoryPage renders specialist provenance title, per-tier toggles, and sensitivity selectors',
    (tester) async {
      final api = _GovernanceFakeApi();
      await tester.pumpWidget(_app(MemoryPage(apiClient: api)));
      await tester.pumpAndSettle();

      // Specialist provenance title is rendered instead of an opaque child ID.
      expect(
        find.textContaining('Quarterly roadmap (🔬 Research) · sess-parent'),
        findsWidgets,
      );

      // Toggle belief tier off via per-tier Switch.
      final beliefSwitch = find.byKey(const Key('memory-tier-belief-toggle'));
      await tester.ensureVisible(beliefSwitch);
      await tester.tap(beliefSwitch);
      await tester.pumpAndSettle();
      expect(api.tierToggleCalls, contains((MemoryTier.belief, false)));

      // Change note sensitivity from Local only to Remote OK.
      final noteDropdown = find.byKey(
        const Key('memory-note-sensitivity-note-1'),
      );
      await tester.ensureVisible(noteDropdown);
      await tester.tap(noteDropdown);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Remote OK').last);
      await tester.pumpAndSettle();
      expect(
        api.noteSensitivityCalls,
        contains(('note-1', MemorySensitivity.remoteOk)),
      );
    },
  );

  testWidgets('SessionAgentBar opens and saves per-session memory controls', (
    tester,
  ) async {
    final api = _GovernanceFakeApi();
    await tester.pumpWidget(
      _app(SessionAgentBar(apiClient: api, sessionId: 'sess-1')),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.byKey(const Key('session-memory-controls-button')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('session-memory-recall-toggle')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('session-memory-save-button')));
    await tester.pumpAndSettle();

    expect(api.sessionMemorySaves, hasLength(1));
    expect(api.sessionMemorySaves.single.recallEnabled, isFalse);
  });

  testWidgets('ChatScreen per-turn memory toggle sends MemoryControl(enabled: false)', (
    tester,
  ) async {
    final api = _GovernanceFakeApi();
    final events = _NoopEventSource();

    await tester.pumpWidget(
      _app(
        ChatScreen(
          apiClient: api,
          eventSource: events,
          sessionId: 'sess-1',
          embedded: true,
        ),
      ),
    );
    await tester.pump();
    await tester.pump();

    await tester.tap(find.byKey(const Key('chat-turn-memory-toggle')));
    await tester.pump();
    await tester.enterText(find.byType(TextField), 'Private turn');
    await tester.pump();
    await tester.tap(find.byType(IconButton));
    await tester.pump();
    await tester.pump();

    expect(api.sentMemoryControls, [const MemoryControl(enabled: false)]);

    await tester.pumpWidget(const SizedBox.shrink());
    unawaited(events.close());
  });

  testWidgets('RemoteEgressDialog shows disclosed memory sensitivity', (
    tester,
  ) async {
    await tester.pumpWidget(
      _app(
        Builder(
          builder: (context) => ElevatedButton(
            onPressed: () => showRemoteEgressDialog(
              context,
              RemoteEgressDisclosure(
                challenge: 'c',
                provider: 'openai_compatible',
                model: 'gpt-4o',
                endpoint: 'https://api.openai.com/v1',
                endpointHost: 'api.openai.com',
                dataCategories: const [
                  EgressDataCategory.currentMessage,
                  EgressDataCategory.memoryProfile,
                ],
                memoryProfileMayBeSent: true,
                memoryNotes: const [
                  MemoryEgressDisclosure(
                    noteId: 'persona.md',
                    title: 'Persona',
                    vaultPath: 'persona.md',
                    tier: MemoryEgressTier.persona,
                    bodyMayBeSent: true,
                    sensitivity: MemorySensitivity.remoteOk,
                  ),
                ],
                expiresAt: DateTime.utc(2027, 1, 1),
              ),
            ),
            child: const Text('Open'),
          ),
        ),
      ),
    );
    await tester.tap(find.text('Open'));
    await tester.pumpAndSettle();
    expect(find.textContaining('Sensitivity: Remote OK'), findsOneWidget);
  });

  testWidgets(
    'SessionMemorySheet disables Save on load error and restores defaults when master is re-enabled',
    (tester) async {
      final api = _GovernanceFakeApi()
        ..failNextSessionMemoryLoad = true
        ..sessionMemory = const SessionMemorySettings(
          sessionId: 'sess-1',
          control: MemoryControl(enabled: false),
        );

      await tester.pumpWidget(
        _app(SessionAgentBar(apiClient: api, sessionId: 'sess-1')),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('session-memory-controls-button')));
      await tester.pumpAndSettle();

      // On load failure, switches are hidden, Save is disabled, Retry is shown.
      expect(
        find.byKey(const Key('session-memory-enabled-toggle')),
        findsNothing,
      );
      final saveDisabled = tester.widget<FilledButton>(
        find.byKey(const Key('session-memory-save-button')),
      );
      expect(saveDisabled.onPressed, isNull);

      // Retry loads the previously saved enabled=false state.
      await tester.tap(find.byKey(const Key('session-memory-retry-button')));
      await tester.pumpAndSettle();
      expect(
        find.byKey(const Key('session-memory-enabled-toggle')),
        findsOneWidget,
      );

      // Re-enabling the master toggle must save default (unset) channels, NOT
      // four false overrides!
      await tester.tap(find.byKey(const Key('session-memory-enabled-toggle')));
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('session-memory-save-button')));
      await tester.pumpAndSettle();

      expect(api.sessionMemorySaves, [const MemoryControl()]);
    },
  );

  testWidgets('MemoryPage lists, adds, and revokes sensitivity overrides', (
    tester,
  ) async {
    final api = _GovernanceFakeApi();
    await tester.pumpWidget(_app(MemoryPage(apiClient: api)));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('memory-overrides-card')), findsOneWidget);
    expect(
      find.text('Persona → Remote model (api.openai.com)'),
      findsOneWidget,
    );

    // Add a new override.
    final destField = find.byKey(const Key('memory-override-destination'));
    await tester.ensureVisible(destField);
    await tester.enterText(destField, 'api.anthropic.com');
    final addButton = find.byKey(const Key('memory-override-add-button'));
    await tester.ensureVisible(addButton);
    await tester.tap(addButton);
    await tester.pumpAndSettle();
    expect(
      find.text('Persona → Remote model (api.anthropic.com)'),
      findsOneWidget,
    );

    // Revoke the initial override.
    final revokeBtn = find.byKey(const Key('memory-override-revoke-ovr-1'));
    await tester.ensureVisible(revokeBtn);
    await tester.tap(revokeBtn);
    await tester.pumpAndSettle();
    expect(api.deletedOverrideIds, contains('ovr-1'));
  });

  testWidgets(
    'ChatScreen per-turn memory toggle persists on failed send and resets after success',
    (tester) async {
      final api = _GovernanceFakeApi()..failNextSend = true;
      final events = _NoopEventSource();

      await tester.pumpWidget(
        _app(
          ChatScreen(
            apiClient: api,
            eventSource: events,
            sessionId: 'sess-1',
            embedded: true,
          ),
        ),
      );
      await tester.pump();
      await tester.pump();

      await tester.tap(find.byKey(const Key('chat-turn-memory-toggle')));
      await tester.pump();
      await tester.enterText(find.byType(TextField), 'Retry private turn');
      await tester.pump();
      await tester.tap(find.byType(IconButton));
      await tester.pump();
      await tester.pump();

      // Failed send leaves the toggle off ("No memory") so retrying keeps it.
      expect(find.text('No memory'), findsOneWidget);

      await tester.tap(find.byType(IconButton));
      await tester.pump();
      await tester.pump();

      expect(api.sentMemoryControls, [const MemoryControl(enabled: false)]);
      // Successful send resets the per-turn toggle back to default ("Memory").
      expect(find.text('Memory'), findsOneWidget);

      await tester.pumpWidget(const SizedBox.shrink());
      unawaited(events.close());
    },
  );
}
