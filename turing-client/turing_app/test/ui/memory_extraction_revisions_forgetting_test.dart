import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/chat/chat_screen.dart';
import 'package:turing_flutter_app/features/workspace/memory_page.dart';
import 'package:turing_flutter_app/l10n/app_localizations_delegates.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/external_agent.dart';
import 'package:turing_flutter_app/models/memory.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/event_source.dart';

Widget _wrap(Widget child) => MaterialApp(
  localizationsDelegates: appLocalizationsDelegates,
  supportedLocales: AppLocalizations.supportedLocales,
  home: Scaffold(body: child),
);

class _FakeApi extends TuringApi {
  _FakeApi({required this.memoryState, List<Message>? messages})
    : messages = List.of(messages ?? const []);

  MemoryState memoryState;
  List<Message> messages;

  bool? lastAutoExtract;
  String? lastPromotedCandidateId;
  String? lastPromotedHash;
  String? lastPromotedEditedContent;
  String? lastSupersededNoteId;
  String? lastSupersededHash;
  String? lastSupersededContent;
  String? lastSupersededReason;
  String? lastRevertedNoteId;
  String? lastRevertedTargetRevisionId;
  String? lastDeletedNoteId;
  String? lastDeletedNoteHash;
  String? lastDeletedMessageSessionId;
  String? lastDeletedMessageId;
  List<String> deleteMessageRemovedIds = const [];

  MemoryNoteRevisionsPage revisionsPage = MemoryNoteRevisionsPage(
    currentRevisionId: 'memrev-2',
    revisions: [
      MemoryNoteRevision(
        revisionId: 'memrev-2',
        noteId: 'note-1',
        revisionNumber: 2,
        action: MemoryNoteRevisionAction.superseded,
        actorType: 'client',
        preimageHash: 'sha256:v1',
        postimageHash: 'sha256:v2',
        content: 'User prefers Neovim.',
        reason: 'Switched editors',
      ),
      MemoryNoteRevision(
        revisionId: 'memrev-1',
        noteId: 'note-1',
        revisionNumber: 1,
        action: MemoryNoteRevisionAction.promoted,
        actorType: 'client',
        preimageHash: '',
        postimageHash: 'sha256:v1',
        content: 'User prefers VS Code.',
        reason: 'Promoted from candidate',
      ),
    ],
  );

  @override
  Future<MemoryState> listMemoryState() async => memoryState;

  @override
  Future<List<MemorySensitivityOverride>> listMemorySensitivityOverrides({
    MemorySensitivityTargetKind targetKind =
        MemorySensitivityTargetKind.unspecified,
    String targetId = '',
    MemorySensitivityDestinationKind destinationKind =
        MemorySensitivityDestinationKind.unspecified,
    String destination = '',
  }) async => const [];

  @override
  Future<MemorySettings> setMemoryAutoExtractEnabled({
    required bool enabled,
  }) async {
    lastAutoExtract = enabled;
    memoryState = MemoryState(
      settings: MemorySettings(
        enabled: memoryState.settings.enabled,
        autoExtractEnabled: enabled,
        vaultRoot: memoryState.settings.vaultRoot,
        vaultWritable: memoryState.settings.vaultWritable,
        unavailableReason: memoryState.settings.unavailableReason,
        tierToggles: memoryState.settings.tierToggles,
      ),
      persona: memoryState.persona,
      profile: memoryState.profile,
      tiers: memoryState.tiers,
      notes: memoryState.notes,
      candidates: memoryState.candidates,
    );
    return memoryState.settings;
  }

  @override
  Future<MemoryCandidate> promoteMemoryCandidate({
    required String candidateId,
    required String expectedCandidateHash,
    String editedContent = '',
  }) async {
    lastPromotedCandidateId = candidateId;
    lastPromotedHash = expectedCandidateHash;
    lastPromotedEditedContent = editedContent;
    final promoted = memoryState.candidates.firstWhere(
      (c) => c.candidateId == candidateId,
    );
    memoryState = MemoryState(
      settings: memoryState.settings,
      persona: memoryState.persona,
      profile: memoryState.profile,
      tiers: memoryState.tiers,
      notes: memoryState.notes,
      candidates: memoryState.candidates
          .where((c) => c.candidateId != candidateId)
          .toList(),
    );
    return promoted;
  }

  @override
  Future<MemoryNoteRevisionsPage> listMemoryNoteRevisions({
    required String noteId,
    int limit = 50,
  }) async => revisionsPage;

  @override
  Future<MemoryNoteMutationResult> supersedeMemoryNote({
    required String noteId,
    required String expectedContentHash,
    required String newContent,
    String reason = '',
    String candidateId = '',
    String expectedCandidateHash = '',
    String supersedesNoteId = '',
  }) async {
    lastSupersededNoteId = noteId;
    lastSupersededHash = expectedContentHash;
    lastSupersededContent = newContent;
    lastSupersededReason = reason;
    final updated = MemoryNote(
      noteId: noteId,
      path: 'beliefs/editor.md',
      title: 'Editor',
      content: newContent,
      contentHash: 'sha256:v3',
      status: MemoryNoteStatus.managed,
      tier: MemoryTier.belief,
      sensitivity: MemorySensitivity.localOnly,
      unavailableReason: MemoryUnavailableReason.none,
      currentRevisionId: 'memrev-3',
      revisionCount: 3,
    );
    memoryState = MemoryState(
      settings: memoryState.settings,
      persona: memoryState.persona,
      profile: memoryState.profile,
      tiers: memoryState.tiers,
      notes: [updated],
      candidates: memoryState.candidates,
    );
    return MemoryNoteMutationResult(
      note: updated,
      revision: revisionsPage.revisions.first,
    );
  }

  @override
  Future<MemoryNoteMutationResult> revertMemoryNoteRevision({
    required String noteId,
    required String targetRevisionId,
    required String expectedContentHash,
    String reason = '',
  }) async {
    lastRevertedNoteId = noteId;
    lastRevertedTargetRevisionId = targetRevisionId;
    final updated = MemoryNote(
      noteId: noteId,
      path: 'beliefs/editor.md',
      title: 'Editor',
      content: 'User prefers VS Code.',
      contentHash: 'sha256:v1',
      status: MemoryNoteStatus.managed,
      tier: MemoryTier.belief,
      sensitivity: MemorySensitivity.localOnly,
      unavailableReason: MemoryUnavailableReason.none,
      currentRevisionId: 'memrev-3',
      revisionCount: 3,
    );
    memoryState = MemoryState(
      settings: memoryState.settings,
      persona: memoryState.persona,
      profile: memoryState.profile,
      tiers: memoryState.tiers,
      notes: [updated],
      candidates: memoryState.candidates,
    );
    return MemoryNoteMutationResult(
      note: updated,
      revision: revisionsPage.revisions.last,
    );
  }

  @override
  Future<bool> deleteMemoryNote({
    required String noteId,
    required String expectedContentHash,
  }) async {
    lastDeletedNoteId = noteId;
    lastDeletedNoteHash = expectedContentHash;
    memoryState = MemoryState(
      settings: memoryState.settings,
      persona: memoryState.persona,
      profile: memoryState.profile,
      tiers: memoryState.tiers,
      notes: memoryState.notes.where((n) => n.noteId != noteId).toList(),
      candidates: memoryState.candidates,
    );
    return true;
  }

  @override
  Future<MessageDeletionResult> deleteMessage({
    required String sessionId,
    required String messageId,
  }) async {
    lastDeletedMessageSessionId = sessionId;
    lastDeletedMessageId = messageId;
    final removed = deleteMessageRemovedIds.isEmpty
        ? [messageId]
        : deleteMessageRemovedIds;
    messages.removeWhere((m) => removed.contains(m.messageId));
    return MessageDeletionResult(
      sessionId: sessionId,
      messageId: messageId,
      deletedMessageIds: removed,
      deletedCandidateCount: 1,
      withdrawnNoteCount: 0,
    );
  }

  @override
  Future<List<Message>> listMessages({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async => List.of(messages);

  @override
  Future<TuringEventPage> listEvents({
    required String sessionId,
    int? after,
    int limit = 500,
  }) async => const TuringEventPage(events: [], latestSequence: 0);

  @override
  Future<ExternalAgent?> getSessionAgent({required String sessionId}) async =>
      null;

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError('${invocation.memberName} not implemented');
}

class _IdleEventSource implements TuringEventSource {
  final _controller = StreamController<TuringEvent>.broadcast();

  @override
  Stream<TuringEvent> connect({
    required String sessionId,
    int? lastSequence,
  }) => _controller.stream;

  @override
  Future<void> close() => _controller.close();
}

MemoryState _sampleMemoryState() => MemoryState(
  settings: const MemorySettings(
    enabled: true,
    autoExtractEnabled: false,
    vaultRoot: '/Users/alice/memory',
    vaultWritable: true,
    unavailableReason: MemoryUnavailableReason.none,
    tierToggles: MemoryTierToggles(
      personaEnabled: true,
      profileEnabled: true,
      beliefEnabled: true,
      personaSensitivity: MemorySensitivity.remoteOk,
      profileSensitivity: MemorySensitivity.remoteOk,
    ),
  ),
  persona: const MemoryDocument(
    content: 'Be concise.',
    contentHash: 'sha256:persona',
    status: MemoryNoteStatus.unmanaged,
    unavailableReason: MemoryUnavailableReason.none,
    sensitivity: MemorySensitivity.remoteOk,
  ),
  profile: const MemoryDocument(
    content: 'Alice lives in SF.',
    contentHash: 'sha256:profile',
    status: MemoryNoteStatus.managed,
    unavailableReason: MemoryUnavailableReason.none,
    sensitivity: MemorySensitivity.remoteOk,
  ),
  tiers: const [
    MemoryTierState(
      tier: MemoryTier.belief,
      enabled: true,
      noteCount: 1,
      pendingCandidateCount: 1,
      unavailableReason: MemoryUnavailableReason.none,
    ),
  ],
  candidates: [
    MemoryCandidate(
      candidateId: 'cand-1',
      kind: MemoryCandidateKind.belief,
      inboxPath: 'inbox/01-pref.md',
      content: 'User prefers Rust.',
      contentHash: 'sha256:cand-1',
      state: MemoryCandidateState.pending,
      managed: true,
      origin: MemoryCandidateOrigin.autoExtract,
      sensitivity: MemorySensitivity.localOnly,
      unavailableReason: MemoryUnavailableReason.none,
    ),
  ],
  notes: [
    MemoryNote(
      noteId: 'note-1',
      path: 'beliefs/editor.md',
      title: 'Editor',
      content: '---\nid: "note-1"\n---\n\nUser prefers Neovim.\n',
      contentHash: 'sha256:v2',
      status: MemoryNoteStatus.managed,
      tier: MemoryTier.belief,
      sensitivity: MemorySensitivity.localOnly,
      unavailableReason: MemoryUnavailableReason.none,
      currentRevisionId: 'memrev-2',
      revisionCount: 2,
    ),
  ],
);

void main() {
  testWidgets(
    'MemoryPage toggles auto-extract, edits candidate inline before promote, supersedes, reverts, and deletes beliefs',
    (tester) async {
      tester.view.physicalSize = const Size(1280, 1200);
      tester.view.devicePixelRatio = 1.0;
      addTearDown(tester.view.resetPhysicalSize);

      final api = _FakeApi(memoryState: _sampleMemoryState());
      await tester.pumpWidget(_wrap(MemoryPage(apiClient: api)));
      await tester.pumpAndSettle();

      // 1. Toggle opt-in local post-run extraction (MEM-009).
      final autoToggle = find.byKey(const Key('memory-auto-extract-toggle'));
      await tester.ensureVisible(autoToggle);
      await tester.tap(autoToggle);
      await tester.pumpAndSettle();
      expect(api.lastAutoExtract, isTrue);

      // 2. Auto-extracted candidate badge + inline edit-before-promote.
      expect(find.text('Auto-extracted locally'), findsOneWidget);
      final editBtn = find.byKey(
        const Key('memory-candidate-edit-toggle-cand-1'),
      );
      await tester.ensureVisible(editBtn);
      await tester.tap(editBtn);
      await tester.pumpAndSettle();

      final editField = find.byKey(
        const Key('memory-candidate-edit-field-cand-1'),
      );
      expect(editField, findsOneWidget);
      await tester.enterText(editField, 'User prefers Rust for CLI tools.');
      await tester.pumpAndSettle();

      final promoteBtn = find.text('Promote');
      await tester.ensureVisible(promoteBtn);
      await tester.tap(promoteBtn);
      await tester.pumpAndSettle();
      expect(api.lastPromotedCandidateId, 'cand-1');
      expect(api.lastPromotedHash, 'sha256:cand-1');
      expect(api.lastPromotedEditedContent, 'User prefers Rust for CLI tools.');

      // 3. Supersede belief (MEM-010).
      final supersedeBtn = find.byKey(const Key('memory-note-supersede-note-1'));
      await tester.ensureVisible(supersedeBtn);
      await tester.tap(supersedeBtn);
      await tester.pumpAndSettle();

      await tester.enterText(
        find.byKey(const Key('memory-supersede-content-field')),
        'User prefers Helix.',
      );
      await tester.enterText(
        find.byKey(const Key('memory-supersede-reason-field')),
        'Tried Helix',
      );
      await tester.pumpAndSettle();
      await tester.tap(find.byKey(const Key('memory-supersede-confirm')));
      await tester.pumpAndSettle();

      expect(api.lastSupersededNoteId, 'note-1');
      expect(api.lastSupersededHash, 'sha256:v2');
      expect(api.lastSupersededContent, 'User prefers Helix.');
      expect(api.lastSupersededReason, 'Tried Helix');

      // 4. View revision history & revert to revision 1 (MEM-010).
      final revsBtn = find.byKey(const Key('memory-note-revisions-note-1'));
      await tester.ensureVisible(revsBtn);
      await tester.tap(revsBtn);
      await tester.pumpAndSettle();
      expect(find.text('Revision history'), findsOneWidget);

      await tester.tap(find.byKey(const Key('memory-revision-revert-memrev-1')));
      await tester.pumpAndSettle();
      expect(api.lastRevertedNoteId, 'note-1');
      expect(api.lastRevertedTargetRevisionId, 'memrev-1');

      // 5. Delete belief with confirmation dialog (MEM-011).
      final delBtn = find.byKey(const Key('memory-note-delete-note-1'));
      await tester.ensureVisible(delBtn);
      await tester.tap(delBtn);
      await tester.pumpAndSettle();
      expect(find.text('Delete belief?'), findsOneWidget);

      await tester.tap(find.byKey(const Key('memory-note-delete-confirm')));
      await tester.pumpAndSettle();
      expect(api.lastDeletedNoteId, 'note-1');
      expect(api.lastDeletedNoteHash, 'sha256:v1');
      expect(find.text('No accepted beliefs yet.'), findsOneWidget);
    },
  );

  testWidgets('ChatScreen deletes a single message with confirmation (MEM-011)', (
    tester,
  ) async {
    tester.view.physicalSize = const Size(1200, 900);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.resetPhysicalSize);

    final api = _FakeApi(
      memoryState: _sampleMemoryState(),
      messages: [
        Message(
          messageId: 'msg-user-1',
          role: 'user',
          content: 'Delete this turn please.',
          contentType: 'text',
          sequence: 1,
          createdAt: DateTime.utc(2026, 12, 1),
        ),
        Message(
          messageId: 'msg-asst-1',
          role: 'assistant',
          content: 'Sure thing.',
          contentType: 'text',
          sequence: 2,
          createdAt: DateTime.utc(2026, 12, 1, 0, 0, 1),
        ),
      ],
    )..deleteMessageRemovedIds = const ['msg-user-1', 'msg-asst-1'];

    await tester.pumpWidget(
      _wrap(
        ChatScreen(
          sessionId: 'sess-1',
          apiClient: api,
          eventSource: _IdleEventSource(),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('Delete this turn please.'), findsOneWidget);
    expect(find.text('Sure thing.'), findsOneWidget);

    await tester.tap(find.byKey(const Key('chat-delete-message-msg-user-1')));
    await tester.pumpAndSettle();
    expect(find.text('Delete message?'), findsOneWidget);

    await tester.tap(find.byKey(const Key('chat-delete-message-confirm')));
    await tester.pumpAndSettle();

    expect(api.lastDeletedMessageSessionId, 'sess-1');
    expect(api.lastDeletedMessageId, 'msg-user-1');
    expect(find.text('Delete this turn please.'), findsNothing);
    expect(find.text('Sure thing.'), findsNothing);
  });
}
