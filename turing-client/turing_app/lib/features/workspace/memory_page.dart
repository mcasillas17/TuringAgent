import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../l10n/generated/app_localizations.dart';
import '../../l10n/memory_localizations.dart';
import '../../models/memory.dart';
import '../../networking/api_client.dart';
import 'learning_journey_model.dart';
import 'learning_journey_screen.dart';
import 'workspace_pages.dart';

/// The vault, as a page.
///
/// It is a thin client in the strict sense: it calls MemoryService, renders
/// exactly what comes back, and re-reads after every write. No promotion rule,
/// no confinement check and no compare-and-set decision lives here — those are
/// the server's, and a second copy of them in the UI would be a second opinion
/// nobody asked for. What this page owns is honesty: every reason the vault
/// could not be read is on screen, and no button is offered for an action the
/// server would refuse.
class MemoryPage extends StatefulWidget {
  const MemoryPage({super.key, required this.apiClient});

  final TuringApi apiClient;

  @override
  State<MemoryPage> createState() => _MemoryPageState();
}

/// The one rule that turns a proposal into a document.
///
/// `ApplyMemoryProfile.content` is the whole resulting profile, so the page has
/// to compose one — and the composition has to be something the user can look
/// at and predict: their profile as it stands, then the proposal, separated by
/// a blank line. Nothing is dropped and nothing is reordered, because the
/// alternative to a rule they can see is a merge they have to trust.
///
/// It is only the starting point. The result is editable, and Apply sends what
/// the editor holds.
@visibleForTesting
String composeProfileResult(String profile, String proposal) {
  final existing = profile.trimRight();
  final addition = proposal.trim();
  if (addition.isEmpty) return profile;
  if (existing.isEmpty) return '$addition\n';
  return '$existing\n\n$addition\n';
}

/// One profile proposal's resulting document as this build resolved it: the
/// editor holding the words, and the two compare-and-set tokens its apply will
/// name.
///
/// They are handed out as one value so a caller cannot read a token from a
/// build where the editor had not been re-seeded yet. Displayed and sent are
/// the same numbers by construction, not by call order.
@immutable
class _ProfileResultBinding {
  const _ProfileResultBinding({
    required this.controller,
    required this.profileHash,
    required this.candidateHash,
  });

  final TextEditingController controller;

  /// The profile version these words were composed over, and so the document an
  /// apply of them is an edit of.
  final String profileHash;

  /// The proposal these words were composed from, and so the claim an apply of
  /// them is an acceptance of.
  final String candidateHash;
}

/// Everything the page holds for one profile proposal's result: the editor, the
/// words it was seeded with, and the two tokens those words were composed
/// against.
///
/// The seed is how an untouched result is told from an edited one. An editor
/// still holding its seed is one the user has not typed into, and may be
/// re-composed when the profile or the proposal moves underneath it; one that
/// has drifted holds their words and is left alone.
///
/// The two tokens travel with the text, not with the page. A result the user
/// has edited keeps their words when the profile moves underneath it — and it
/// has to keep these with them, because those words describe a document that is
/// no longer there. Sending them with the *newer* profile's token would tell
/// the server "this is an edit of what you have now", and it would be accepted:
/// whatever the other writer put in profile.md would be gone, silently. The
/// proposal's token is kept for the same reason: a proposal is a file the user
/// can rewrite in Obsidian between composing a result and applying it, and
/// sending these words against the newer one would say "I read this and I
/// accept it" about a claim nobody has read. Sent with the pair they were
/// actually composed against, the server refuses and the user is told to look
/// again.
class _ProfileResult {
  _ProfileResult({
    required this.controller,
    required this.seed,
    required this.profileHash,
    required this.candidateHash,
  });

  final TextEditingController controller;
  String seed;
  String profileHash;
  String candidateHash;
}

class _BeliefDraft {
  _BeliefDraft({required this.controller, required this.candidateHash});

  final TextEditingController controller;
  final String candidateHash;
}

class _SupersedeDialogResult {
  const _SupersedeDialogResult({
    required this.content,
    required this.reason,
    required this.supersedesNoteId,
  });

  final String content;
  final String reason;
  final String supersedesNoteId;
}

class _SupersedeNoteDialog extends StatefulWidget {
  const _SupersedeNoteDialog({
    required this.initialContent,
    required this.otherActive,
    required this.l10n,
  });

  final String initialContent;
  final List<MemoryNote> otherActive;
  final AppLocalizations l10n;

  @override
  State<_SupersedeNoteDialog> createState() => _SupersedeNoteDialogState();
}

class _SupersedeNoteDialogState extends State<_SupersedeNoteDialog> {
  late final TextEditingController _contentController;
  final TextEditingController _reasonController = TextEditingController();
  String _selectedSupersedes = '';

  @override
  void initState() {
    super.initState();
    _contentController = TextEditingController(text: widget.initialContent);
  }

  @override
  void dispose() {
    _contentController.dispose();
    _reasonController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l10n = widget.l10n;
    return AlertDialog(
      title: Text(l10n.memorySupersedeDialogTitle),
      content: SizedBox(
        width: 480,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TextField(
                key: const Key('memory-supersede-content-field'),
                controller: _contentController,
                maxLines: 6,
                minLines: 3,
                decoration: InputDecoration(
                  labelText: l10n.memorySupersedeContentLabel,
                  border: const OutlineInputBorder(),
                ),
              ),
              const SizedBox(height: 12),
              TextField(
                key: const Key('memory-supersede-reason-field'),
                controller: _reasonController,
                decoration: InputDecoration(
                  labelText: l10n.memorySupersedeReasonLabel,
                  border: const OutlineInputBorder(),
                ),
              ),
              if (widget.otherActive.isNotEmpty) ...[
                const SizedBox(height: 12),
                DropdownButtonFormField<String>(
                  key: const Key('memory-supersede-other-picker'),
                  initialValue: _selectedSupersedes,
                  isExpanded: true,
                  decoration: InputDecoration(
                    labelText: l10n.memorySupersedeOtherLabel,
                    border: const OutlineInputBorder(),
                  ),
                  items: [
                    DropdownMenuItem<String>(
                      value: '',
                      child: Text(l10n.memorySupersedeNoneOption),
                    ),
                    for (final other in widget.otherActive)
                      DropdownMenuItem<String>(
                        value: other.noteId,
                        child: Text(
                          other.title.isEmpty ? other.path : other.title,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                  ],
                  onChanged: (value) =>
                      setState(() => _selectedSupersedes = value ?? ''),
                ),
              ],
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: Text(l10n.memoryCancelEditAction),
        ),
        ValueListenableBuilder<TextEditingValue>(
          valueListenable: _contentController,
          builder: (context, value, _) => FilledButton(
            key: const Key('memory-supersede-confirm'),
            onPressed: value.text.trim().isEmpty
                ? null
                : () => Navigator.of(context).pop(
                    _SupersedeDialogResult(
                      content: _contentController.text,
                      reason: _reasonController.text.trim(),
                      supersedesNoteId: _selectedSupersedes,
                    ),
                  ),
            child: Text(l10n.memoryNoteSupersedeAction),
          ),
        ),
      ],
    );
  }
}

/// Strips optional YAML frontmatter from a belief note's raw file text so the
/// supersede editor starts with clean belief prose.
String _beliefBodyProse(String raw) {
  final normalized = raw.replaceAll('\r\n', '\n');
  if (!normalized.startsWith('---\n')) return raw.trim();
  final endFence = normalized.indexOf('\n---\n', 4);
  if (endFence < 0) {
    if (normalized.endsWith('\n---')) return '';
    return raw.trim();
  }
  return normalized.substring(endFence + 5).trim();
}

class _MemoryPageState extends State<MemoryPage> {
  late Future<MemoryState> _state;

  /// The last state this page actually rendered, held so a re-read in flight
  /// replaces content with content rather than with a spinner that unmounts
  /// the editors. Never consulted on the first load — there is nothing typed
  /// yet to protect — and never a substitute for an error notice.
  MemoryState? _lastRendered;
  final TextEditingController _persona = TextEditingController();
  final TextEditingController _profile = TextEditingController();

  /// One resulting-profile editor per profile_edit proposal, kept on the page
  /// rather than inside the card so a re-read does not throw away what the user
  /// has typed into it.
  ///
  /// One map, not four parallel ones: the words, the seed they were composed
  /// as, and the two tokens they were composed against are one fact about one
  /// proposal, and forgetting a proposal has to forget all of it. Kept apart,
  /// a result could be dropped while the numbers it was composed against stayed
  /// behind to be handed to whatever arrives under the same id next.
  final Map<String, _ProfileResult> _profileResults = {};
  final Map<String, _BeliefDraft> _beliefDrafts = {};

  /// The hashes the editors were loaded at. Sent back as the compare-and-set
  /// token, so a save always answers "I am editing *this* version" rather than
  /// "whatever is there now".
  String _personaHash = '';
  String _profileHash = '';

  /// The server's text as each editor last adopted it. An editor whose content
  /// has drifted from this holds words the user typed and has not saved.
  String _personaAdopted = '';
  String _profileAdopted = '';
  bool _busy = false;
  String _settingsError = '';
  String _personaError = '';
  String _profileError = '';
  String _inboxError = '';
  String _beliefsError = '';
  String _overridesError = '';
  List<MemorySensitivityOverride>? _overrides;
  List<MemoryTrace>? _traces;
  String _tracesNextCursor = '';
  String _tracesError = '';
  bool _tracesLoading = false;
  MemoryTraceEventKind _traceFilterKind = MemoryTraceEventKind.unspecified;

  /// Said after an apply whose write landed and whose proposal could not be
  /// removed. It is not an error — the user's profile holds what they accepted
  /// — and it is not nothing either: the proposal is still listed below and no
  /// button on it will work, so the page has to say why.
  String _inboxNotice = '';

  bool get _personaDirty => _persona.text != _personaAdopted;
  bool get _profileDirty => _profile.text != _profileAdopted;

  @override
  void initState() {
    super.initState();
    _state = _load(adoptPersona: true, adoptProfile: true);
  }

  @override
  void dispose() {
    _persona.dispose();
    _profile.dispose();
    for (final result in _profileResults.values) {
      result.controller.dispose();
    }
    for (final draft in _beliefDrafts.values) {
      draft.controller.dispose();
    }
    super.dispose();
  }

  /// The editor for one profile proposal's resulting document and the token
  /// that travels with it, resolved together in one call.
  ///
  /// Together is the point. The words and the token are one fact: the editor is
  /// re-seeded here when the profile moves underneath an untouched result, and
  /// the token is re-aimed in the same step. Reading the token separately —
  /// before this ran, as the card used to — names the version the *previous*
  /// build composed against while the apply carries this one, which is the one
  /// thing a compare-and-set line on screen exists to rule out.
  _ProfileResultBinding _profileResultFor(
    MemoryCandidate candidate,
    String profile,
    String profileHash,
  ) {
    final seed = composeProfileResult(profile, candidate.content);
    final result = _profileResults.putIfAbsent(
      candidate.candidateId,
      () => _ProfileResult(
        controller: TextEditingController(text: seed),
        seed: seed,
        profileHash: profileHash,
        candidateHash: candidate.contentHash,
      ),
    );
    if (result.controller.text == result.seed) {
      // Untouched, so it follows the vault. Re-seeded means re-composed: these
      // words are the profile as it reads now plus the proposal as it reads
      // now, so they are an edit of the one and an acceptance of the other, and
      // they carry both of those tokens.
      if (result.controller.text != seed) result.controller.text = seed;
      result.seed = seed;
      result.profileHash = profileHash;
      result.candidateHash = candidate.contentHash;
    }
    return _ProfileResultBinding(
      controller: result.controller,
      // Never whichever read happened most recently: an edited result keeps the
      // pair it was composed from, so the apply is refused honestly rather than
      // silently rewriting a document nobody read or accepting a claim nobody
      // read.
      profileHash: result.profileHash,
      candidateHash: result.candidateHash,
    );
  }

  /// Forgets the results of proposals this page is no longer composing for: the
  /// ones that left the listing, and the ones the server has decided. Those
  /// results describe a file that is gone, and keeping one alive would hand it
  /// to whatever arrives under the same id next.
  ///
  /// Only a frame that actually rendered the listing may call this. A loading
  /// frame has no proposals in it and is not evidence that any of them left.
  void _retainProfileResults(Iterable<String> liveCandidateIds) {
    final live = liveCandidateIds.toSet();
    for (final candidateId in _profileResults.keys.toList()) {
      if (live.contains(candidateId)) continue;
      _profileResults.remove(candidateId)?.controller.dispose();
    }
    for (final candidateId in _beliefDrafts.keys.toList()) {
      if (live.contains(candidateId)) continue;
      _beliefDrafts.remove(candidateId)?.controller.dispose();
    }
  }

  void _startEditingBeliefCandidate(MemoryCandidate candidate) {
    setState(() {
      _beliefDrafts.putIfAbsent(
        candidate.candidateId,
        () => _BeliefDraft(
          controller: TextEditingController(text: candidate.content),
          candidateHash: candidate.contentHash,
        ),
      );
    });
  }

  void _cancelEditingBeliefCandidate(MemoryCandidate candidate) {
    setState(() {
      _beliefDrafts.remove(candidate.candidateId)?.controller.dispose();
    });
  }

  Future<void> _showSupersedeDialog(
    MemoryNote note,
    List<MemoryNote> allNotes,
  ) async {
    final l10n = AppLocalizations.of(context);
    final otherActive = allNotes
        .where(
          (other) =>
              other.noteId.isNotEmpty &&
              other.noteId != note.noteId &&
              other.isIndexable,
        )
        .toList();
    final result = await showDialog<_SupersedeDialogResult>(
      context: context,
      builder: (_) => _SupersedeNoteDialog(
        initialContent: _beliefBodyProse(note.content),
        otherActive: otherActive,
        l10n: l10n,
      ),
    );
    if (result == null || !mounted) return;
    await _mutate(
      () => widget.apiClient.supersedeMemoryNote(
        noteId: note.noteId,
        expectedContentHash: note.contentHash,
        newContent: result.content,
        reason: result.reason,
        supersedesNoteId: result.supersedesNoteId,
      ),
      (message) => _beliefsError = message,
    );
  }

  Future<void> _showRevisionsDialog(MemoryNote note) async {
    final l10n = AppLocalizations.of(context);
    final palette = AppColors.of(context);
    MemoryNoteRevisionsPage page;
    try {
      page = await widget.apiClient.listMemoryNoteRevisions(
        noteId: note.noteId,
      );
    } catch (error) {
      if (!mounted) return;
      setState(() => _beliefsError = _describe(error));
      return;
    }
    if (!mounted) return;
    final revertTarget = await showDialog<MemoryNoteRevision>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(l10n.memoryRevisionsDialogTitle),
        content: SizedBox(
          width: 540,
          child: page.revisions.isEmpty
              ? Text(l10n.memoryRevisionsEmpty)
              : SingleChildScrollView(
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      for (final rev in page.revisions)
                        Container(
                          margin: const EdgeInsets.only(bottom: 10),
                          padding: const EdgeInsets.all(10),
                          decoration: BoxDecoration(
                            border: Border.all(color: palette.border),
                            borderRadius: BorderRadius.circular(8),
                          ),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Row(
                                children: [
                                  Expanded(
                                    child: Text(
                                      l10n.memoryRevisionHeading(
                                        rev.revisionNumber,
                                        localizedMemoryRevisionActionCopy(
                                          l10n,
                                          rev.action,
                                        ),
                                      ),
                                      style: TextStyle(
                                        fontWeight: FontWeight.w700,
                                        color: palette.text,
                                      ),
                                    ),
                                  ),
                                  if (rev.revisionId == page.currentRevisionId)
                                    Text(
                                      l10n.memoryRevisionCurrentBadge,
                                      style: TextStyle(
                                        fontSize: 12,
                                        fontWeight: FontWeight.w600,
                                        color: palette.brand,
                                      ),
                                    ),
                                ],
                              ),
                              if (rev.reason.isNotEmpty) ...[
                                const SizedBox(height: 4),
                                Text(
                                  rev.reason,
                                  style: TextStyle(
                                    fontSize: 12.5,
                                    color: palette.textMuted,
                                  ),
                                ),
                              ],
                              if (rev.createdAt case final createdAt?) ...[
                                const SizedBox(height: 2),
                                Text(
                                  l10n.memoryLastChanged(
                                    createdAt.toLocal(),
                                    createdAt.toLocal(),
                                  ),
                                  style: TextStyle(
                                    fontSize: 11.5,
                                    color: palette.textMuted,
                                  ),
                                ),
                              ],
                              const SizedBox(height: 6),
                              SelectableText(
                                _beliefBodyProse(rev.content),
                                style: TextStyle(
                                  fontSize: 13,
                                  color: palette.text,
                                ),
                              ),
                              if (rev.revisionId != page.currentRevisionId ||
                                  note.isSuperseded) ...[
                                const SizedBox(height: 8),
                                OutlinedButton(
                                  key: Key(
                                    'memory-revision-revert-${rev.revisionId}',
                                  ),
                                  onPressed: () =>
                                      Navigator.of(dialogContext).pop(rev),
                                  child: Text(l10n.memoryRevisionRevertAction),
                                ),
                              ],
                            ],
                          ),
                        ),
                    ],
                  ),
                ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(),
            child: Text(l10n.memoryCancelEditAction),
          ),
        ],
      ),
    );
    if (revertTarget == null || !mounted) return;
    await _mutate(
      () => widget.apiClient.revertMemoryNoteRevision(
        noteId: note.noteId,
        targetRevisionId: revertTarget.revisionId,
        expectedContentHash: note.contentHash,
      ),
      (message) => _beliefsError = message,
    );
  }

  Future<void> _confirmDeleteNote(MemoryNote note) async {
    final l10n = AppLocalizations.of(context);
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(l10n.memoryDeleteNoteDialogTitle),
        content: Text(l10n.memoryDeleteNoteDialogBody),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: Text(l10n.memoryCancelEditAction),
          ),
          FilledButton(
            key: const Key('memory-note-delete-confirm'),
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: Text(l10n.memoryConfirmDeleteAction),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    await _mutate(
      () => widget.apiClient.deleteMemoryNote(
        noteId: note.noteId,
        expectedContentHash: note.contentHash,
      ),
      (message) => _beliefsError = message,
    );
  }

  /// Re-reads the page, and adopts the server's text into the editors the
  /// caller has the standing to overwrite.
  ///
  /// Everything on this page re-reads after a write, because a promotion moves
  /// a file and an apply rewrites a document and the page cannot truthfully
  /// patch its own copy. But a re-read is not permission to throw away words
  /// the user typed and has not saved: unless this particular action was about
  /// this particular document, a dirty editor keeps its text — and keeps the
  /// hash it composed that text against, so the save that follows still asks
  /// "is it still the version I read?" and is refused honestly if it is not.
  Future<MemoryState> _load({
    bool adoptPersona = false,
    bool adoptProfile = false,
  }) async {
    final state = await widget.apiClient.listMemoryState();
    // A read is not instantaneous, and the user may have left the page while
    // it was in flight. Everything below writes into text controllers this
    // State owns and has already disposed, which is a use-after-dispose the
    // framework normally swallows — the FutureBuilder that asked for this read
    // is gone too, so the error it throws has nowhere to be reported.
    if (!mounted) return state;
    if (adoptPersona || !_personaDirty) {
      _persona.text = state.persona.content;
      _personaAdopted = state.persona.content;
      _personaHash = state.persona.contentHash;
    }
    if (adoptProfile || !_profileDirty) {
      _profile.text = state.profile.content;
      _profileAdopted = state.profile.content;
      _profileHash = state.profile.contentHash;
    }
    try {
      final overrides = await widget.apiClient.listMemorySensitivityOverrides();
      if (mounted) {
        _overrides = overrides;
        _overridesError = '';
      }
    } on TuringApiException catch (error) {
      if (mounted) {
        if (error.code == 'memory_unsupported') {
          _overrides = null;
        } else {
          _overrides ??= const [];
          _overridesError = error.message;
        }
      }
    } catch (error) {
      if (mounted) {
        _overrides ??= const [];
        _overridesError = '$error';
      }
    }
    try {
      final tracesPage = await widget.apiClient.listMemoryTraces(
        eventKind: _traceFilterKind,
        limit: 25,
      );
      if (mounted) {
        _traces = tracesPage.traces;
        _tracesNextCursor = tracesPage.nextCursor;
        _tracesError = '';
      }
    } on TuringApiException catch (error) {
      if (mounted) {
        if (error.code == 'memory_unsupported') {
          _traces = null;
          _tracesNextCursor = '';
        } else {
          _traces ??= const [];
          _tracesError = error.message;
        }
      }
    } catch (error) {
      if (mounted) {
        _traces ??= const [];
        _tracesError = '$error';
      }
    }
    return state;
  }

  Future<void> _fetchTraces({
    required MemoryTraceEventKind filterKind,
    bool append = false,
  }) async {
    if (_tracesLoading) return;
    final cursor = append ? _tracesNextCursor : '';
    setState(() {
      _tracesLoading = true;
      _tracesError = '';
    });
    try {
      final page = await widget.apiClient.listMemoryTraces(
        eventKind: filterKind,
        limit: 25,
        cursor: cursor,
      );
      if (!mounted) return;
      setState(() {
        _tracesLoading = false;
        _traceFilterKind = filterKind;
        _traces = append
            ? [...(_traces ?? const []), ...page.traces]
            : page.traces;
        _tracesNextCursor = page.nextCursor;
      });
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _tracesLoading = false;
        _tracesError = _describe(error);
      });
    }
  }

  Future<void> _showWhyNoteUsedDialog(MemoryNote note) async {
    final l10n = AppLocalizations.of(context);
    final palette = AppColors.of(context);
    MemoryTracesPage page;
    try {
      page = await widget.apiClient.listMemoryTraces(
        noteId: note.noteId,
        limit: 50,
      );
    } catch (error) {
      if (!mounted) return;
      setState(() => _beliefsError = _describe(error));
      return;
    }
    if (!mounted) return;
    await showDialog<void>(
      context: context,
      builder: (dialogContext) => _WhyUsedDialog(
        note: note,
        initialPage: page,
        apiClient: widget.apiClient,
        l10n: l10n,
        palette: palette,
      ),
    );
  }

  void _reload({bool adoptPersona = false, bool adoptProfile = false}) {
    setState(() {
      _state = _load(adoptPersona: adoptPersona, adoptProfile: adoptProfile);
    });
  }

  /// Runs one write, then re-reads the whole page.
  ///
  /// The re-read is not a refresh detail. A promotion moves a file, an apply
  /// rewrites a document, and a rejection deletes one — the page cannot
  /// truthfully patch its own copy afterwards, so it asks again.
  Future<void> _mutate(
    Future<void> Function() request,
    void Function(String message) onError, {
    bool adoptPersona = false,
    bool adoptProfile = false,
  }) async {
    if (_busy) return;
    setState(() {
      _busy = true;
      onError('');
      // Cleared before the request, not after it: a notice about the last
      // apply has nothing to say about this decision, and the apply below sets
      // it again from what the server just answered.
      _inboxNotice = '';
    });
    try {
      await request();
      if (!mounted) return;
      setState(() {
        _busy = false;
        _state = _load(adoptPersona: adoptPersona, adoptProfile: adoptProfile);
      });
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        onError(_describe(error));
      });
    }
  }

  /// Saves one authored document without losing the keystrokes that landed
  /// while it was in flight.
  ///
  /// A save is not instantaneous, and the editor stays live throughout: the
  /// user can — and does — keep typing between pressing Save and the server
  /// answering. The text that was sent is captured here, and on success the
  /// editor adopts it *as its baseline* rather than as its content. If nothing
  /// was typed meanwhile, the two are the same and the editor is clean; if
  /// something was, the newer words stay on screen and stay dirty.
  ///
  /// The compare-and-set token moves with the baseline, and only when the
  /// baseline this save started from is still the one in effect. Those newer
  /// words were typed on top of the document that was just written, so the next
  /// save has to name the hash the server just returned — naming the older one
  /// would have the server refuse an edit that is genuinely based on what is
  /// now on disk. A re-read landing in the same window replaces the baseline
  /// with something newer, and then this save's receipt is stale and is
  /// dropped.
  Future<void> _saveDocument({
    required TextEditingController controller,
    required Future<MemoryDocument> Function(String content, String hash)
    request,
    required void Function(String message) onError,
    required String Function() readAdopted,
    required void Function(String adopted, String hash) writeAdopted,
    required String hash,
  }) async {
    if (_busy) return;
    final submitted = controller.text;
    final submittedAgainst = readAdopted();
    setState(() {
      _busy = true;
      onError('');
    });
    try {
      final saved = await request(submitted, hash);
      if (!mounted) return;
      setState(() {
        _busy = false;
        if (readAdopted() == submittedAgainst) {
          writeAdopted(submitted, saved.contentHash);
        }
        _state = _load();
      });
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        onError(_describe(error));
      });
    }
  }

  static String _describe(Object error) {
    if (error is TuringApiException) return error.message;
    return '$error';
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    return WorkspacePage(
      title: l10n.memoryPageTitle,
      subtitle: l10n.memoryPageSubtitle,
      child: FutureBuilder<MemoryState>(
        future: _state,
        builder: (context, snapshot) {
          if (snapshot.hasError) {
            return WorkspaceNotice(
              icon: Icons.error_outline,
              title: l10n.memoryBackendUnreachable,
              body: _describe(snapshot.error!),
              onRetry: () => _reload(adoptPersona: true, adoptProfile: true),
              tone: AppColors.danger,
            );
          }
          // Every write re-reads the page, and the read is a fresh future —
          // but tearing the page down to a spinner for it would unmount the
          // editors, and the user can be mid-word in one. The last rendered
          // state stays up while a re-read is in flight; the spinner is only
          // for the first load, which has nothing to hold on screen.
          //
          // The held frame shows content the vault may already disagree with,
          // so it is legible but not decidable: _busy clears in the same
          // setState that starts the re-read, and it is the in-flight read
          // computed here that keeps every button disabled until the page is
          // current again. The editors stay live throughout — typing is the
          // one thing this window exists to protect.
          final MemoryState? state = snapshot.data ?? _lastRendered;
          if (state == null) {
            return const WorkspaceLoading();
          }
          _lastRendered = state;
          final reloading = snapshot.connectionState != ConnectionState.done;
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Align(
                alignment: Alignment.centerLeft,
                child: OutlinedButton.icon(
                  key: const Key('memory-open-learning-journey'),
                  onPressed: () => openLearningJourneyScreen(
                    context,
                    apiClient: widget.apiClient,
                    initialFilter: LearningJourneyFilter.all,
                  ),
                  icon: const Icon(Icons.timeline_outlined, size: 16),
                  label: const Text('Learning & provenance'),
                ),
              ),
              const SizedBox(height: 12),
              _MemoryBody(
            state: state,
            l10n: l10n,
            persona: _persona,
            profile: _profile,
            personaHash: _personaHash,
            profileHash: _profileHash,
            busy: _busy || reloading,
            settingsError: _settingsError,
            personaError: _personaError,
            profileError: _profileError,
            inboxError: _inboxError,
            inboxNotice: _inboxNotice,
            beliefsError: _beliefsError,
            overrides: _overrides,
            overridesError: _overridesError,
            traces: _traces,
            tracesNextCursor: _tracesNextCursor,
            tracesError: _tracesError,
            tracesLoading: _tracesLoading,
            traceFilterKind: _traceFilterKind,
            onFilterTraces: (kind) => _fetchTraces(filterKind: kind),
            onRefreshTraces: () => _fetchTraces(filterKind: _traceFilterKind),
            onLoadMoreTraces: () =>
                _fetchTraces(filterKind: _traceFilterKind, append: true),
            onWhyNoteUsed: _showWhyNoteUsedDialog,
            onToggle: (enabled) => _mutate(
              () => widget.apiClient.setMemoryEnabled(enabled: enabled),
              (message) => _settingsError = message,
            ),
            onToggleAutoExtract: (enabled) => _mutate(
              () =>
                  widget.apiClient.setMemoryAutoExtractEnabled(enabled: enabled),
              (message) => _settingsError = message,
            ),
            onToggleTier: (tier, enabled) => _mutate(
              () => widget.apiClient.setMemoryTierEnabled(
                tier: tier,
                enabled: enabled,
              ),
              (message) => _settingsError = message,
            ),
            onChangeTierSensitivity: (tier, sensitivity) => _mutate(
              () => widget.apiClient.setMemoryTierSensitivity(
                tier: tier,
                sensitivity: sensitivity,
              ),
              (message) => _settingsError = message,
            ),
            onChangeNoteSensitivity: (note, sensitivity) => _mutate(
              () => widget.apiClient.setMemoryNoteSensitivity(
                noteId: note.noteId,
                sensitivity: sensitivity,
              ),
              (message) => _settingsError = message,
            ),
            onSetSensitivityOverride:
                (targetKind, targetId, destinationKind, destination, allowed) =>
                    _mutate(
                      () => widget.apiClient.setMemorySensitivityOverride(
                        targetKind: targetKind,
                        targetId: targetId,
                        destinationKind: destinationKind,
                        destination: destination,
                        allowed: allowed,
                      ),
                      (message) => _overridesError = message,
                    ),
            onDeleteSensitivityOverride: (overrideId) => _mutate(
              () => widget.apiClient.deleteMemorySensitivityOverride(
                overrideId: overrideId,
              ),
              (message) => _overridesError = message,
            ),
            onSavePersona: () => _saveDocument(
              controller: _persona,
              hash: _personaHash,
              request: (content, hash) => widget.apiClient.saveMemoryPersona(
                content: content,
                expectedContentHash: hash,
              ),
              onError: (message) => _personaError = message,
              readAdopted: () => _personaAdopted,
              writeAdopted: (adopted, savedHash) {
                _personaAdopted = adopted;
                _personaHash = savedHash;
              },
            ),
            onSaveProfile: () => _saveDocument(
              controller: _profile,
              hash: _profileHash,
              request: (content, hash) => widget.apiClient.saveMemoryProfile(
                content: content,
                expectedContentHash: hash,
              ),
              onError: (message) => _profileError = message,
              readAdopted: () => _profileAdopted,
              writeAdopted: (adopted, savedHash) {
                _profileAdopted = adopted;
                _profileHash = savedHash;
              },
            ),
            onRereadPersona: () => _reload(adoptPersona: true),
            onRereadProfile: () => _reload(adoptProfile: true),
            onPromote: (candidate, editedContent, expectedHash) => _mutate(
              () => widget.apiClient.promoteMemoryCandidate(
                candidateId: candidate.candidateId,
                // The listing serves the proposal as the vault holds it, so
                // this is the hash of exactly the words on screen — and the
                // only compare-and-set a decision has.
                expectedCandidateHash: expectedHash,
                editedContent: editedContent,
              ),
              (message) => _inboxError = message,
            ),
            beliefDraftFor: (candidate) => _beliefDrafts[candidate.candidateId],
            onStartEditBeliefCandidate: _startEditingBeliefCandidate,
            onCancelEditBeliefCandidate: _cancelEditingBeliefCandidate,
            onSupersedeNote: (note) => _showSupersedeDialog(note, state.notes),
            onViewNoteRevisions: _showRevisionsDialog,
            onDeleteNote: _confirmDeleteNote,
            onReject: (candidate) => _mutate(
              () => widget.apiClient.rejectMemoryCandidate(
                candidateId: candidate.candidateId,
                // Empty for a proposal the page could not show whole. A hash
                // names bytes the user read, and a claim about bytes nobody
                // read is one the server refuses — which would leave them with
                // a proposal about themselves they cannot get rid of.
                expectedCandidateHash: candidate.rejectionHash,
              ),
              (message) => _inboxError = message,
            ),
            onApply: (candidate, result, profileHash, candidateHash) => _mutate(
              () async {
                final applied = await widget.apiClient.applyMemoryProfile(
                  candidateId: candidate.candidateId,
                  // The whole resulting document the user reviewed, never the
                  // proposal: the server writes exactly these bytes over
                  // profile.md.
                  content: result,
                  // Compare-and-set against the profile document, not the
                  // proposal: the question an apply asks is whether profile.md
                  // still says what the user was shown beside it. The token
                  // travels from the card that displayed it, so the request and
                  // the sentence under the button cannot name different numbers.
                  expectedContentHash: profileHash,
                  // And the second one, against the proposal this result was
                  // composed from — which is not necessarily the one listed now.
                  expectedCandidateHash: candidateHash,
                );
                _inboxNotice = applied.cleanupPending
                    ? l10n.memoryProfileAppliedCleanupPending
                    : '';
              },
              (message) => _inboxError = message,
            ),
            profileResultFor: (candidate) => _profileResultFor(
              candidate,
              state.profile.content,
              state.profile.contentHash,
            ),
            onCandidatesBuilt: _retainProfileResults,
              ),
            ],
          );
        },
      ),
    );
  }
}

class _MemoryBody extends StatelessWidget {
  const _MemoryBody({
    required this.state,
    required this.l10n,
    required this.persona,
    required this.profile,
    required this.personaHash,
    required this.profileHash,
    required this.busy,
    required this.settingsError,
    required this.personaError,
    required this.profileError,
    required this.inboxError,
    required this.inboxNotice,
    required this.beliefsError,
    required this.overrides,
    required this.overridesError,
    required this.traces,
    required this.tracesNextCursor,
    required this.tracesError,
    required this.tracesLoading,
    required this.traceFilterKind,
    required this.onFilterTraces,
    required this.onRefreshTraces,
    required this.onLoadMoreTraces,
    required this.onWhyNoteUsed,
    required this.onToggle,
    required this.onToggleAutoExtract,
    required this.onToggleTier,
    required this.onChangeTierSensitivity,
    required this.onChangeNoteSensitivity,
    required this.onSetSensitivityOverride,
    required this.onDeleteSensitivityOverride,
    required this.onSavePersona,
    required this.onSaveProfile,
    required this.onRereadPersona,
    required this.onRereadProfile,
    required this.onPromote,
    required this.beliefDraftFor,
    required this.onStartEditBeliefCandidate,
    required this.onCancelEditBeliefCandidate,
    required this.onSupersedeNote,
    required this.onViewNoteRevisions,
    required this.onDeleteNote,
    required this.onReject,
    required this.onApply,
    required this.profileResultFor,
    required this.onCandidatesBuilt,
  });

  final MemoryState state;
  final AppLocalizations l10n;
  final TextEditingController persona;
  final TextEditingController profile;

  /// The compare-and-set tokens the editors were loaded at, which is what a
  /// save will name. They are not `state.persona.contentHash` and
  /// `state.profile.contentHash` the moment an editor holds unsaved words: a
  /// re-read leaves a dirty editor its text and its token, so the newest hash
  /// on the page describes a document the user is not editing.
  final String personaHash;
  final String profileHash;
  final bool busy;
  final String settingsError;
  final String personaError;
  final String profileError;
  final String inboxError;
  final String inboxNotice;
  final String beliefsError;
  final List<MemorySensitivityOverride>? overrides;
  final String overridesError;
  final List<MemoryTrace>? traces;
  final String tracesNextCursor;
  final String tracesError;
  final bool tracesLoading;
  final MemoryTraceEventKind traceFilterKind;
  final ValueChanged<MemoryTraceEventKind> onFilterTraces;
  final VoidCallback onRefreshTraces;
  final VoidCallback onLoadMoreTraces;
  final ValueChanged<MemoryNote> onWhyNoteUsed;
  final ValueChanged<bool> onToggle;
  final ValueChanged<bool> onToggleAutoExtract;
  final void Function(MemoryTier tier, bool enabled) onToggleTier;
  final void Function(MemoryTier tier, MemorySensitivity sensitivity)
  onChangeTierSensitivity;
  final void Function(MemoryNote note, MemorySensitivity sensitivity)
  onChangeNoteSensitivity;
  final void Function(
    MemorySensitivityTargetKind targetKind,
    String targetId,
    MemorySensitivityDestinationKind destinationKind,
    String destination,
    bool allowed,
  )
  onSetSensitivityOverride;
  final ValueChanged<String> onDeleteSensitivityOverride;
  final VoidCallback onSavePersona;
  final VoidCallback onSaveProfile;
  final VoidCallback onRereadPersona;
  final VoidCallback onRereadProfile;
  final void Function(
    MemoryCandidate candidate,
    String editedContent,
    String expectedCandidateHash,
  )
  onPromote;
  final _BeliefDraft? Function(MemoryCandidate candidate) beliefDraftFor;
  final ValueChanged<MemoryCandidate> onStartEditBeliefCandidate;
  final ValueChanged<MemoryCandidate> onCancelEditBeliefCandidate;
  final ValueChanged<MemoryNote> onSupersedeNote;
  final ValueChanged<MemoryNote> onViewNoteRevisions;
  final ValueChanged<MemoryNote> onDeleteNote;
  final ValueChanged<MemoryCandidate> onReject;

  /// The apply carries the reviewed resulting document, which is the whole of
  /// what profile.md will say — not the proposal, which is a fragment of it —
  /// and the two tokens the card displayed beside it.
  final void Function(
    MemoryCandidate candidate,
    String result,
    String profileHash,
    String candidateHash,
  )
  onApply;

  /// The editor holding that document and the token its apply will name,
  /// resolved together. The editor is owned by the page so it survives the
  /// re-read every write triggers, and the token comes back from the same call
  /// so the card cannot display one the request will not send.
  final _ProfileResultBinding Function(MemoryCandidate candidate)
  profileResultFor;

  /// Told which proposals are still the page's to compose for, so it can
  /// forget the results of the ones that are not. Every listed proposal the
  /// server has not decided is on that list, including the ones this frame can
  /// offer no button for: an editor is kept for a row, not for a button.
  final ValueChanged<List<String>> onCandidatesBuilt;

  /// The server's own row for a tier, if it sent one. A build that has not
  /// heard about a tier renders no row for it rather than an invented one.
  MemoryTierState? _tierFor(MemoryTier tier) {
    for (final row in state.tiers) {
      if (row.tier == tier) return row;
    }
    return null;
  }

  /// Whether this proposal needs a resulting-profile editor: a decidable
  /// profile edit and nothing else. A proposal the page will not offer a
  /// decision on gets no editor, because there is no apply to compose for.
  ///
  /// Every proposal this answers yes for is one [_retainsProfileResult] also
  /// answers yes for — an applicable proposal is a pending one — and it has to
  /// stay that way: an editor created in a frame that then forgets it would be
  /// disposed as it was drawn.
  static bool _needsProfileResult(MemoryCandidate candidate) =>
      candidate.decision == MemoryCandidateDecision.applyToProfile;

  /// Whether a result already composed for this proposal is still that
  /// proposal's to hold.
  ///
  /// The question is about the row, not about what this build can offer for it
  /// this frame. A vault that stopped being readable, bytes that stopped
  /// parsing, memory switched off — each of those takes the Apply button away,
  /// and none of them is a decision about the proposal. The words the user
  /// typed are still their answer to it, and forgetting them because no button
  /// can be drawn this frame loses them to a condition that clears on the next
  /// read: the page would compose a fresh result over whatever the profile and
  /// the proposal say afterwards, and the apply would carry those newer tokens
  /// — an edit of a document nobody read, and an acceptance of a claim nobody
  /// read.
  ///
  /// An apply the server has claimed is retained for the same reason: the claim
  /// is handed back to pending when the write turns out to change nothing, so
  /// it is not the end of the row either. What is the end of it is a decision —
  /// promoted, rejected, withdrawn — and a row that leaves the listing
  /// altogether, which is the other half of the same answer. The switch is
  /// exhaustive with no `default` so a state added tomorrow has to be sorted
  /// deliberately rather than silently ending somebody's draft.
  static bool _retainsProfileResult(MemoryCandidate candidate) {
    switch (candidate.state) {
      case MemoryCandidateState.pending:
      case MemoryCandidateState.profileApplying:
      // A state this build cannot name is not a decision it has been told
      // about. Keeping the words costs a text controller; guessing that an
      // unknown answer means "decided" costs the user what they wrote.
      case MemoryCandidateState.unspecified:
        return true;
      case MemoryCandidateState.promoted:
      case MemoryCandidateState.rejected:
      case MemoryCandidateState.withdrawn:
        return false;
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final beliefTier = state.tiers
        .where((tier) => tier.tier == MemoryTier.belief)
        .toList();
    onCandidatesBuilt([
      for (final candidate in state.candidates)
        if (_retainsProfileResult(candidate)) candidate.candidateId,
    ]);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _SettingsCard(
          settings: state.settings,
          l10n: l10n,
          palette: palette,
          busy: busy,
          error: settingsError,
          onToggle: onToggle,
        ),
        const SizedBox(height: 12),
        _DocumentCard(
          key: const Key('memory-persona-card'),
          heading: l10n.memoryPersonaHeading,
          description: l10n.memoryPersonaDescription,
          document: state.persona,
          editingHash: personaHash,
          vaultWritable: state.settings.vaultWritable,
          masterEnabled: state.settings.enabled,
          tierToggleKey: const Key('memory-tier-persona-toggle'),
          sensitivityKey: const Key('memory-persona-sensitivity'),
          controller: persona,
          editorKey: const Key('memory-persona-editor'),
          saveKey: const Key('memory-persona-save'),
          rereadKey: const Key('memory-persona-reread'),
          l10n: l10n,
          palette: palette,
          busy: busy,
          error: personaError,
          tier: _tierFor(MemoryTier.persona),
          onToggleTier: (enabled) => onToggleTier(MemoryTier.persona, enabled),
          onChangeSensitivity: (sensitivity) =>
              onChangeTierSensitivity(MemoryTier.persona, sensitivity),
          onSave: onSavePersona,
          onReread: onRereadPersona,
        ),
        const SizedBox(height: 12),
        _DocumentCard(
          key: const Key('memory-profile-card'),
          heading: l10n.memoryProfileHeading,
          description: l10n.memoryProfileDescription,
          document: state.profile,
          editingHash: profileHash,
          vaultWritable: state.settings.vaultWritable,
          masterEnabled: state.settings.enabled,
          tierToggleKey: const Key('memory-tier-profile-toggle'),
          sensitivityKey: const Key('memory-profile-sensitivity'),
          controller: profile,
          editorKey: const Key('memory-profile-editor'),
          saveKey: const Key('memory-profile-save'),
          rereadKey: const Key('memory-profile-reread'),
          l10n: l10n,
          palette: palette,
          busy: busy,
          error: profileError,
          tier: _tierFor(MemoryTier.profile),
          onToggleTier: (enabled) => onToggleTier(MemoryTier.profile, enabled),
          onChangeSensitivity: (sensitivity) =>
              onChangeTierSensitivity(MemoryTier.profile, sensitivity),
          onSave: onSaveProfile,
          onReread: onRereadProfile,
        ),
        const SizedBox(height: 22),
        _SectionHeading(text: l10n.memoryInboxHeading, palette: palette),
        const SizedBox(height: 8),
        _Card(
          palette: palette,
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      l10n.memoryAutoExtractTitle,
                      style: TextStyle(
                        fontSize: 13.5,
                        fontWeight: FontWeight.w600,
                        color: palette.text,
                      ),
                    ),
                    const SizedBox(height: 2),
                    Text(
                      l10n.memoryAutoExtractDetail,
                      style: TextStyle(
                        fontSize: 12.5,
                        height: 1.45,
                        color: palette.textMuted,
                      ),
                    ),
                  ],
                ),
              ),
              const SizedBox(width: 12),
              Switch(
                key: const Key('memory-auto-extract-toggle'),
                value: state.settings.autoExtractEnabled,
                onChanged: busy || !state.settings.enabled
                    ? null
                    : onToggleAutoExtract,
              ),
            ],
          ),
        ),
        if (inboxError.isNotEmpty) ...[
          const SizedBox(height: 8),
          _ErrorLine(message: inboxError),
        ],
        if (inboxNotice.isNotEmpty) ...[
          const SizedBox(height: 8),
          _StatusLine(text: inboxNotice, tone: AppColors.warning),
        ],
        const SizedBox(height: 10),
        if (state.candidates.isEmpty)
          Text(
            l10n.memoryInboxEmpty,
            style: TextStyle(fontSize: 13, color: palette.textMuted),
          )
        else
          for (final candidate in state.candidates)
            Padding(
              padding: const EdgeInsets.only(bottom: 12),
              child: _CandidateCard(
                candidate: candidate,
                profileResult: _needsProfileResult(candidate)
                    ? profileResultFor(candidate)
                    : null,
                beliefDraft:
                    candidate.decision ==
                        MemoryCandidateDecision.promoteToBeliefs
                    ? beliefDraftFor(candidate)
                    : null,
                l10n: l10n,
                palette: palette,
                busy: busy,
                onPromote: (editedContent, expectedHash) =>
                    onPromote(candidate, editedContent, expectedHash),
                onStartEditBelief: () => onStartEditBeliefCandidate(candidate),
                onCancelEditBelief: () =>
                    onCancelEditBeliefCandidate(candidate),
                onReject: () => onReject(candidate),
                onApply: onApply,
              ),
            ),
        const SizedBox(height: 22),
        Row(
          children: [
            Expanded(
              child: _SectionHeading(
                text: l10n.memoryBeliefsHeading,
                palette: palette,
              ),
            ),
            if (beliefTier.isNotEmpty)
              Switch(
                key: const Key('memory-tier-belief-toggle'),
                value: beliefTier.first.enabled,
                onChanged: busy || !state.settings.enabled
                    ? null
                    : (enabled) => onToggleTier(MemoryTier.belief, enabled),
              ),
          ],
        ),
        if (beliefsError.isNotEmpty) ...[
          const SizedBox(height: 8),
          _ErrorLine(message: beliefsError),
        ],
        if (beliefTier.isNotEmpty) ...[
          const SizedBox(height: 8),
          _TierStatus(tier: beliefTier.first, l10n: l10n, palette: palette),
        ],
        const SizedBox(height: 10),
        if (state.notes.isEmpty)
          Text(
            l10n.memoryBeliefsEmpty,
            style: TextStyle(fontSize: 13, color: palette.textMuted),
          )
        else
          for (final note in state.notes)
            Padding(
              padding: const EdgeInsets.only(bottom: 12),
              child: _NoteCard(
                note: note,
                l10n: l10n,
                palette: palette,
                busy: busy,
                onChangeSensitivity: (sensitivity) =>
                    onChangeNoteSensitivity(note, sensitivity),
                onSupersede: () => onSupersedeNote(note),
                onViewRevisions: () => onViewNoteRevisions(note),
                onWhyUsed: traces != null ? () => onWhyNoteUsed(note) : null,
                onDelete: () => onDeleteNote(note),
              ),
            ),
        if (overrides case final currentOverrides?) ...[
          const SizedBox(height: 22),
          _SectionHeading(
            text: l10n.memoryOverridesHeading,
            palette: palette,
          ),
          const SizedBox(height: 10),
          _OverridesCard(
            key: const Key('memory-overrides-card'),
            overrides: currentOverrides,
            notes: state.notes,
            l10n: l10n,
            palette: palette,
            busy: busy,
            error: overridesError,
            onAdd: onSetSensitivityOverride,
            onDelete: onDeleteSensitivityOverride,
          ),
        ],
        if (traces case final currentTraces?) ...[
          const SizedBox(height: 22),
          _SectionHeading(
            text: l10n.memoryActivityHeading,
            palette: palette,
          ),
          const SizedBox(height: 10),
          _MemoryTracesCard(
            key: const Key('memory-activity-card'),
            traces: currentTraces,
            nextCursor: tracesNextCursor,
            filterKind: traceFilterKind,
            loading: tracesLoading,
            busy: busy,
            error: tracesError,
            l10n: l10n,
            palette: palette,
            onChangeFilter: onFilterTraces,
            onRefresh: onRefreshTraces,
            onLoadMore: onLoadMoreTraces,
          ),
        ],
      ],
    );
  }
}

class _SettingsCard extends StatelessWidget {
  const _SettingsCard({
    required this.settings,
    required this.l10n,
    required this.palette,
    required this.busy,
    required this.error,
    required this.onToggle,
  });

  final MemorySettings settings;
  final AppLocalizations l10n;
  final AppPalette palette;
  final bool busy;
  final String error;
  final ValueChanged<bool> onToggle;

  @override
  Widget build(BuildContext context) {
    return _Card(
      palette: palette,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: Text(
                  settings.enabled
                      ? l10n.memoryEnabledTitle
                      : l10n.memoryDisabledTitle,
                  style: TextStyle(
                    fontSize: 15,
                    fontWeight: FontWeight.w700,
                    color: palette.text,
                  ),
                ),
              ),
              const SizedBox(width: 12),
              Switch(
                key: const Key('memory-enabled-toggle'),
                value: settings.enabled,
                onChanged: busy ? null : onToggle,
              ),
            ],
          ),
          const SizedBox(height: 8),
          Text(
            settings.enabled
                ? l10n.memoryEnabledDetail
                : l10n.memoryDisabledDetail,
            style: TextStyle(
              fontSize: 13,
              height: 1.5,
              color: palette.textMuted,
            ),
          ),
          // Shown only when the server names a folder, and labelled with the
          // machine it is on. The server sends the host directory here — the
          // one the vault is bound from — because the path it opens the vault
          // at may exist only inside a container. An unlabelled string invites
          // somebody to paste a container path into their own terminal, and a
          // label with nothing under it invites them to look for a folder
          // nobody named.
          if (settings.vaultRoot.isNotEmpty) ...[
            const SizedBox(height: 8),
            Text(
              l10n.memoryVaultLocation,
              style: TextStyle(fontSize: 12, color: palette.textMuted),
            ),
            SelectableText(
              settings.vaultRoot,
              style: TextStyle(fontSize: 12, color: palette.textMuted),
            ),
          ],
          const SizedBox(height: 8),
          // Why the vault is or is not usable, in the vault's own words. A
          // parse error alone left the "it is there but unreadable" case
          // rendering as an ordinary, healthy vault.
          _StatusLine(
            text: localizedMemoryUnavailableCopy(
              l10n,
              settings.unavailableReason,
            ),
            tone: _reasonTone(settings.unavailableReason),
          ),
          if (settings.parseError.isNotEmpty) ...[
            const SizedBox(height: 10),
            _ErrorLine(message: settings.parseError),
          ],
          if (error.isNotEmpty) ...[
            const SizedBox(height: 10),
            _ErrorLine(message: error),
          ],
        ],
      ),
    );
  }
}

/// One pinned document with its editor.
///
/// The content is rendered and edited as plain text in every state. Memory is
/// untrusted input — a model wrote some of what ends up beside it — so nothing
/// here interprets Markdown or HTML: what the file says is what the user sees.
class _DocumentCard extends StatelessWidget {
  const _DocumentCard({
    super.key,
    required this.heading,
    required this.description,
    required this.document,
    required this.editingHash,
    required this.vaultWritable,
    required this.masterEnabled,
    required this.tierToggleKey,
    required this.sensitivityKey,
    required this.controller,
    required this.editorKey,
    required this.saveKey,
    required this.rereadKey,
    required this.l10n,
    required this.palette,
    required this.busy,
    required this.error,
    required this.tier,
    required this.onToggleTier,
    required this.onChangeSensitivity,
    required this.onSave,
    required this.onReread,
  });

  final String heading;
  final String description;
  final MemoryDocument document;
  final String editingHash;
  final bool vaultWritable;
  final bool masterEnabled;
  final Key tierToggleKey;
  final Key sensitivityKey;
  final TextEditingController controller;
  final Key editorKey;
  final Key saveKey;
  final Key rereadKey;
  final AppLocalizations l10n;
  final AppPalette palette;
  final bool busy;
  final String error;
  final MemoryTierState? tier;
  final ValueChanged<bool> onToggleTier;
  final ValueChanged<MemorySensitivity> onChangeSensitivity;
  final VoidCallback onSave;
  final VoidCallback onReread;

  /// Whether this page may offer to write [document] right now.
  ///
  /// [MemoryDocument.isWritable] answers for the file alone, and a VAULT_MISSING
  /// document is writable by that reckoning — it is the ordinary shape of "the
  /// vault is open and this file has not been created yet". But the same
  /// reason is what a document reports when there is no vault open at all, and
  /// offering to create a file with nowhere to land would be a save the server
  /// can only refuse. [vaultWritable] is the one signal that tells those
  /// apart — the server's own answer about the vault it opened, never the
  /// display-only path, which is legitimately empty while the vault writes
  /// fine — so it gates VAULT_MISSING specifically without touching what
  /// [MemoryDocument.isWritable] means for every other reason.
  bool get _canSave =>
      document.isWritable &&
      (vaultWritable ||
          document.unavailableReason != MemoryUnavailableReason.vaultMissing);

  @override
  Widget build(BuildContext context) {
    return _Card(
      palette: palette,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  heading,
                  style: TextStyle(
                    fontSize: 15,
                    fontWeight: FontWeight.w700,
                    color: palette.text,
                  ),
                ),
              ),
              if (tier case final row?)
                Switch(
                  key: tierToggleKey,
                  value: row.enabled,
                  onChanged: busy || !masterEnabled ? null : onToggleTier,
                ),
            ],
          ),
          const SizedBox(height: 6),
          Text(
            description,
            style: TextStyle(
              fontSize: 13,
              height: 1.5,
              color: palette.textMuted,
            ),
          ),
          if (document.sensitivity != MemorySensitivity.unspecified) ...[
            const SizedBox(height: 8),
            _SensitivityPicker(
              pickerKey: sensitivityKey,
              value: document.sensitivity,
              busy: busy,
              l10n: l10n,
              palette: palette,
              onChanged: onChangeSensitivity,
            ),
          ],
          const SizedBox(height: 10),
          _StatusLine(
            text: localizedMemoryUnavailableCopy(
              l10n,
              document.unavailableReason,
            ),
            tone: _reasonTone(document.unavailableReason),
          ),
          _StatusLine(
            text: localizedMemoryNoteStatusCopy(l10n, document.status),
            tone: palette.textMuted,
          ),
          if (document.parseError.isNotEmpty) ...[
            const SizedBox(height: 8),
            _ErrorLine(message: document.parseError),
          ],
          if (tier case final row?) _TierCounts(row: row, palette: palette),
          if (document.updatedAt case final updated?) ...[
            const SizedBox(height: 6),
            Text(
              l10n.memoryLastChanged(updated.toLocal(), updated.toLocal()),
              style: TextStyle(fontSize: 12, color: palette.textMuted),
            ),
          ],
          if (editingHash.isNotEmpty) ...[
            const SizedBox(height: 4),
            // The version this editor is holding. It is what a save is
            // compare-and-set against, so it is the one number that explains a
            // refusal — and it is a document hash, never the egress snapshot
            // fingerprint, which is a binding token and stays off screen.
            SelectableText(
              l10n.memoryEditingVersion(editingHash),
              style: TextStyle(fontSize: 12, color: palette.textMuted),
            ),
          ],
          if (document.pinnedTruncated) ...[
            const SizedBox(height: 6),
            // The editor is over the whole file; a run is not. Saying so here
            // is the only place a user can learn that the model is reading
            // less than they wrote — the runtime's own notice goes into the
            // pin, where it belongs, and never into their text.
            _StatusLine(
              text: l10n.memoryPinnedTruncated(document.pinnedBytes),
              tone: AppColors.warning,
            ),
          ],
          const SizedBox(height: 12),
          TextField(
            key: editorKey,
            controller: controller,
            maxLines: 8,
            minLines: 4,
            style: TextStyle(fontSize: 13, height: 1.45, color: palette.text),
            decoration: const InputDecoration(border: OutlineInputBorder()),
          ),
          if (error.isNotEmpty) ...[
            const SizedBox(height: 10),
            _ErrorLine(message: error),
          ],
          if (!document.isWritable) ...[
            const SizedBox(height: 8),
            _StatusLine(
              text: l10n.memorySaveUnavailable,
              tone: AppColors.warning,
            ),
          ] else if (!_canSave) ...[
            const SizedBox(height: 8),
            _StatusLine(
              text: l10n.memorySaveNeedsVault,
              tone: AppColors.warning,
            ),
          ],
          const SizedBox(height: 10),
          Wrap(
            spacing: 8,
            runSpacing: 4,
            children: [
              // Empty is a save like any other: clearing persona.md is how a
              // user takes back words they already gave a model. What is
              // refused here is a save the server would refuse anyway, because
              // the document could not be read in the first place.
              FilledButton(
                key: saveKey,
                onPressed: busy || !_canSave ? null : onSave,
                child: Text(l10n.memorySaveAction),
              ),
              // Re-reading is always the user's move, never automatic. After a
              // compare-and-set refusal in particular, silently reloading would
              // throw away what they just typed to make room for the words that
              // caused the refusal.
              TextButton(
                key: rereadKey,
                onPressed: busy ? null : onReread,
                child: Text(l10n.memoryRereadAction),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _CandidateCard extends StatelessWidget {
  const _CandidateCard({
    required this.candidate,
    required this.profileResult,
    required this.beliefDraft,
    required this.l10n,
    required this.palette,
    required this.busy,
    required this.onPromote,
    required this.onStartEditBelief,
    required this.onCancelEditBelief,
    required this.onReject,
    required this.onApply,
  });

  final MemoryCandidate candidate;

  /// The resulting-profile editor and the token its apply will name, for a
  /// profile edit this page may apply, and null for every other proposal. The
  /// editor is owned by the page: a re-read rebuilds this card, and an editor
  /// rebuilt with it would lose what the user typed. The token arrives with it
  /// so the line under the button and the request name one number.
  final _ProfileResultBinding? profileResult;
  final _BeliefDraft? beliefDraft;
  final AppLocalizations l10n;
  final AppPalette palette;
  final bool busy;
  final void Function(String editedContent, String expectedCandidateHash)
  onPromote;
  final VoidCallback onStartEditBelief;
  final VoidCallback onCancelEditBelief;
  final VoidCallback onReject;
  final void Function(
    MemoryCandidate candidate,
    String result,
    String profileHash,
    String candidateHash,
  )
  onApply;

  @override
  Widget build(BuildContext context) {
    final decision = candidate.decision;
    final result = profileResult;
    return _Card(
      palette: palette,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            localizedMemoryCandidateKindCopy(l10n, candidate.kind),
            style: TextStyle(
              fontSize: 14,
              fontWeight: FontWeight.w700,
              color: palette.text,
            ),
          ),
          const SizedBox(height: 4),
          SelectableText(
            candidate.inboxPath,
            style: TextStyle(fontSize: 12, color: palette.textMuted),
          ),
          const SizedBox(height: 10),
          if (candidate.content.isNotEmpty)
            // The whole proposal, never a preview: a decision about text the
            // user was not shown is not a decision. Selectable plain text, so
            // nothing in it is interpreted as markup.
            SelectableText(
              candidate.content,
              style: TextStyle(
                fontSize: 13.5,
                height: 1.5,
                color: palette.text,
              ),
            ),
          if (!candidate.contentIsWhole) ...[
            const SizedBox(height: 8),
            // Two different sentences, because they are two different facts. A
            // proposal still waiting on the user is one they can throw away,
            // and saying only "there is nothing here to accept" beside a lone
            // Reject button reads as a dead end rather than as the one action
            // left. A decided one is neither.
            _ErrorLine(
              message: decision == MemoryCandidateDecision.rejectOnly
                  ? l10n.memoryProposalDiscardOnly
                  : l10n.memoryProposalUnreadable,
            ),
          ],
          if (candidate.parseError.isNotEmpty) ...[
            const SizedBox(height: 8),
            _ErrorLine(message: candidate.parseError),
          ],
          if (candidate.unavailableReason != MemoryUnavailableReason.none) ...[
            const SizedBox(height: 8),
            _StatusLine(
              text: localizedMemoryUnavailableCopy(
                l10n,
                candidate.unavailableReason,
              ),
              tone: _reasonTone(candidate.unavailableReason),
            ),
          ],
          // The one card here with no action on it at all: nothing to show,
          // nothing to accept, and — where the server cannot open the file —
          // nothing to throw away either, because a removal has to prove which
          // entry is going and proving that needs a file something can open.
          // Saying only "this could not be read from the vault" beside no
          // buttons is a dead end; this is the way out of it, and one the user
          // can take without Turing.
          //
          // The sentence is conditional because this reason is: it also covers
          // a walk that could not finish and a read that failed for its own
          // reasons, and only some of those are a file nothing can open. What
          // is true of all of them is the instruction.
          if (candidate.managed &&
              candidate.state == MemoryCandidateState.pending &&
              candidate.unavailableReason ==
                  MemoryUnavailableReason.vaultUnreadable) ...[
            const SizedBox(height: 8),
            _StatusLine(
              text: l10n.memoryProposalUnopenable,
              tone: palette.textMuted,
            ),
          ],
          const SizedBox(height: 10),
          if (candidate.managed) ...[
            _StatusLine(
              text: localizedMemoryCandidateStateCopy(l10n, candidate.state),
              tone: candidate.state == MemoryCandidateState.pending
                  ? palette.textMuted
                  : AppColors.warning,
            ),
            if (candidate.origin == MemoryCandidateOrigin.autoExtract)
              _StatusLine(
                text: localizedMemoryCandidateOriginCopy(
                  l10n,
                  candidate.origin,
                ),
                tone: palette.textMuted,
              ),
          ] else ...[
            // A file with no row behind it. Turing will not move it and every
            // decision RPC refuses it, so a Promote button here would be an
            // action the server refuses — but which file it is matters: one the
            // user dropped in is theirs, and one Turing wrote and lost the
            // record of is a model's claim about them. Calling the second the
            // first would be a lie about who said it.
            _StatusLine(
              text: candidate.untracked
                  ? l10n.memoryUntrackedInboxTitle
                  : l10n.memoryUnmanagedDraftTitle,
              tone: AppColors.warning,
            ),
            const SizedBox(height: 4),
            Text(
              candidate.untracked
                  ? l10n.memoryUntrackedInboxDetail
                  : l10n.memoryUnmanagedDraftDetail,
              style: TextStyle(
                fontSize: 12.5,
                height: 1.45,
                color: palette.textMuted,
              ),
            ),
          ],
          for (final provenance in candidate.provenance)
            _ProvenanceLine(
              provenance: provenance,
              l10n: l10n,
              palette: palette,
            ),
          // A managed, pending proposal this build cannot classify. No button
          // is offered, because the page cannot know which RPC the server
          // would accept — and the reason is said out loud, because a card
          // with prose and no actions reads as a proposal with nothing to
          // decide rather than as one this client is too old to decide.
          //
          // Only where the reason line above had nothing to say. A card that
          // already reports the vault could not be read must not also claim
          // the proposal is in a shape this build does not understand: the
          // shape is fine, the vault is gone, and only one of those sentences
          // is true.
          if (decision == MemoryCandidateDecision.unsupported &&
              candidate.reasonIsSilent) ...[
            const SizedBox(height: 10),
            _ErrorLine(message: l10n.memoryProposalUndecidable),
          ],
          if (decision == MemoryCandidateDecision.applyToProfile &&
              result != null) ...[
            const SizedBox(height: 14),
            Text(
              l10n.memoryProfileResultHeading,
              style: TextStyle(
                fontSize: 13,
                fontWeight: FontWeight.w700,
                color: palette.text,
              ),
            ),
            const SizedBox(height: 4),
            Text(
              l10n.memoryProfileResultDescription,
              style: TextStyle(
                fontSize: 12.5,
                height: 1.45,
                color: palette.textMuted,
              ),
            ),
            const SizedBox(height: 8),
            // Plain text in and plain text out. The proposal above it was
            // written by a model, and nothing on this page interprets it as
            // markup — least of all the field whose contents become the user's
            // own document.
            //
            // Closed while the page is busy, and that is not cosmetic. An
            // authored document may keep taking keystrokes mid-save because it
            // is still on screen afterwards to hold them; this editor is not.
            // A successful apply decides the proposal, the card goes, and
            // words typed into it after the button was pressed are neither
            // sent nor kept anywhere the user could find them. A field that
            // cannot keep what it takes must not take it — and it says so,
            // rather than swallowing them silently.
            TextField(
              key: Key('memory-profile-result-${candidate.candidateId}'),
              controller: result.controller,
              enabled: !busy,
              maxLines: 8,
              minLines: 4,
              keyboardType: TextInputType.multiline,
              style: const TextStyle(fontSize: 13, height: 1.5),
              decoration: const InputDecoration(
                border: OutlineInputBorder(),
                isDense: true,
              ),
            ),
            // The hint and the button both follow the editor rather than the
            // last rebuild, and they do it by listening rather than by holding
            // state: the page may reseed this controller mid-build when the
            // profile underneath it moves, and a setState in that window is a
            // build-time crash.
            ValueListenableBuilder<TextEditingValue>(
              valueListenable: result.controller,
              builder: (context, value, _) {
                if (value.text.trim().isNotEmpty) {
                  return const SizedBox.shrink();
                }
                return Padding(
                  padding: const EdgeInsets.only(top: 6),
                  child: _ErrorLine(message: l10n.memoryProfileResultEmpty),
                );
              },
            ),
            const SizedBox(height: 6),
            Text(
              l10n.memoryExpectedProfileHash(
                result.profileHash.isEmpty
                    ? l10n.memoryNoProfileYet
                    : result.profileHash,
              ),
              style: TextStyle(fontSize: 12, color: palette.textMuted),
            ),
            Text(
              l10n.memoryExpectedProposalHash(result.candidateHash),
              style: TextStyle(fontSize: 12, color: palette.textMuted),
            ),
          ],
          if (decision == MemoryCandidateDecision.promoteToBeliefs &&
              beliefDraft != null) ...[
            const SizedBox(height: 12),
            TextField(
              key: Key('memory-candidate-edit-field-${candidate.candidateId}'),
              controller: beliefDraft!.controller,
              enabled: !busy,
              maxLines: 6,
              minLines: 3,
              keyboardType: TextInputType.multiline,
              style: const TextStyle(fontSize: 13, height: 1.5),
              decoration: const InputDecoration(
                border: OutlineInputBorder(),
                isDense: true,
              ),
            ),
            ValueListenableBuilder<TextEditingValue>(
              valueListenable: beliefDraft!.controller,
              builder: (context, value, _) {
                if (value.text.trim().isNotEmpty) {
                  return const SizedBox.shrink();
                }
                return Padding(
                  padding: const EdgeInsets.only(top: 6),
                  child: _ErrorLine(message: l10n.memoryEditedProposalEmpty),
                );
              },
            ),
            const SizedBox(height: 6),
            Text(
              l10n.memoryExpectedProposalHash(beliefDraft!.candidateHash),
              style: TextStyle(fontSize: 12, color: palette.textMuted),
            ),
          ],
          if (decision == MemoryCandidateDecision.applyToProfile ||
              decision == MemoryCandidateDecision.promoteToBeliefs ||
              decision == MemoryCandidateDecision.rejectOnly) ...[
            const SizedBox(height: 12),
            Wrap(
              spacing: 8,
              runSpacing: 4,
              children: [
                // Nothing to accept on a proposal the page could not show
                // whole: an acceptance is about text the user read, and this is
                // text nobody read. The rejection below stays, because a claim
                // about them that they can neither accept nor throw away is
                // worse than either.
                if (decision == MemoryCandidateDecision.applyToProfile)
                  if (result == null)
                    // Unreachable in this build — a decidable profile edit is
                    // always given an editor — and rendered disabled rather
                    // than omitted so a future caller that forgets one gets a
                    // dead button instead of an apply with no document.
                    FilledButton(
                      onPressed: null,
                      child: Text(l10n.memoryApplyAction),
                    )
                  else
                    ValueListenableBuilder<TextEditingValue>(
                      valueListenable: result.controller,
                      builder: (context, value, _) => FilledButton(
                        // Nothing to apply is not an apply. An empty document
                        // would replace everything the user has written about
                        // themselves with nothing.
                        onPressed: busy || value.text.trim().isEmpty
                            ? null
                            : () => onApply(
                                candidate,
                                result.controller.text,
                                // The tokens this card displayed, handed
                                // straight to the request: one build resolved
                                // the words and both numbers together, so the
                                // sentence and the send cannot disagree.
                                result.profileHash,
                                result.candidateHash,
                              ),
                        child: Text(l10n.memoryApplyAction),
                      ),
                    )
                else if (decision ==
                    MemoryCandidateDecision.promoteToBeliefs) ...[
                  if (beliefDraft case final draft?) ...[
                    ValueListenableBuilder<TextEditingValue>(
                      valueListenable: draft.controller,
                      builder: (context, value, _) => FilledButton(
                        onPressed: busy || value.text.trim().isEmpty
                            ? null
                            : () => onPromote(
                                draft.controller.text,
                                draft.candidateHash,
                              ),
                        child: Text(l10n.memoryPromoteAction),
                      ),
                    ),
                    OutlinedButton(
                      key: Key(
                        'memory-candidate-edit-cancel-${candidate.candidateId}',
                      ),
                      onPressed: busy ? null : onCancelEditBelief,
                      child: Text(l10n.memoryCancelEditAction),
                    ),
                  ] else ...[
                    FilledButton(
                      onPressed: busy
                          ? null
                          : () => onPromote('', candidate.contentHash),
                      child: Text(l10n.memoryPromoteAction),
                    ),
                    OutlinedButton(
                      key: Key(
                        'memory-candidate-edit-toggle-${candidate.candidateId}',
                      ),
                      onPressed: busy ? null : onStartEditBelief,
                      child: Text(l10n.memoryEditBeforePromoteAction),
                    ),
                  ],
                ],
                TextButton(
                  onPressed: busy ? null : onReject,
                  child: Text(l10n.memoryRejectAction),
                ),
              ],
            ),
          ],
        ],
      ),
    );
  }
}

class _NoteCard extends StatelessWidget {
  const _NoteCard({
    required this.note,
    required this.l10n,
    required this.palette,
    required this.busy,
    required this.onChangeSensitivity,
    required this.onSupersede,
    required this.onViewRevisions,
    required this.onWhyUsed,
    required this.onDelete,
  });

  final MemoryNote note;
  final AppLocalizations l10n;
  final AppPalette palette;
  final bool busy;
  final ValueChanged<MemorySensitivity> onChangeSensitivity;
  final VoidCallback onSupersede;
  final VoidCallback onViewRevisions;
  final VoidCallback? onWhyUsed;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) {
    final canEditSensitivity =
        note.noteId.isNotEmpty &&
        note.isIndexable &&
        note.sensitivity != MemorySensitivity.unspecified;
    final canManageNote =
        note.noteId.isNotEmpty &&
        note.unavailableReason == MemoryUnavailableReason.none;
    final canSupersede =
        canManageNote &&
        !note.isSuperseded &&
        (note.status == MemoryNoteStatus.managed ||
            note.status == MemoryNoteStatus.unmanaged);
    return _Card(
      palette: palette,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            note.title.isEmpty ? note.path : note.title,
            style: TextStyle(
              fontSize: 14,
              fontWeight: FontWeight.w700,
              color: palette.text,
            ),
          ),
          const SizedBox(height: 4),
          SelectableText(
            note.path,
            style: TextStyle(fontSize: 12, color: palette.textMuted),
          ),
          if (note.content.isNotEmpty) ...[
            const SizedBox(height: 10),
            SelectableText(
              note.content,
              style: TextStyle(
                fontSize: 13.5,
                height: 1.5,
                color: palette.text,
              ),
            ),
          ],
          const SizedBox(height: 10),
          _StatusLine(
            text: localizedMemoryNoteStatusCopy(l10n, note.status),
            tone: palette.textMuted,
          ),
          if (canEditSensitivity) ...[
            const SizedBox(height: 6),
            _SensitivityPicker(
              pickerKey: Key('memory-note-sensitivity-${note.noteId}'),
              value: note.sensitivity,
              busy: busy,
              l10n: l10n,
              palette: palette,
              onChanged: onChangeSensitivity,
            ),
          ] else if (note.sensitivity != MemorySensitivity.unspecified)
            _StatusLine(
              text:
                  '${l10n.memorySensitivityLabel}: ${localizedMemorySensitivityCopy(l10n, note.sensitivity)}',
              tone: palette.textMuted,
            ),
          if (note.updatedAt case final updated?)
            _StatusLine(
              text: l10n.memoryLastChanged(
                updated.toLocal(),
                updated.toLocal(),
              ),
              tone: palette.textMuted,
            ),
          if (note.parseError.isNotEmpty) ...[
            const SizedBox(height: 8),
            _ErrorLine(message: note.parseError),
          ],
          if (note.unavailableReason != MemoryUnavailableReason.none)
            // Everything except the server saying nothing is wrong, including
            // its saying nothing at all. An unanswered read rendered as a blank
            // line is one the user reads as a healthy note, and a reason this
            // build has never heard of arrives here as exactly that silence —
            // so it gets the "the server did not say" sentence rather than
            // none.
            _StatusLine(
              text: localizedMemoryUnavailableCopy(
                l10n,
                note.unavailableReason,
              ),
              tone: _reasonTone(note.unavailableReason),
            ),
          if (!note.isIndexable) ...[
            const SizedBox(height: 6),
            _StatusLine(
              text: l10n.memoryNoteUnsearchable,
              tone: AppColors.warning,
            ),
          ],
          // An empty provenance list is a fact, not an absence of one. Left
          // to render nothing it reads as a belief whose sourcing simply was
          // not mentioned, which is exactly the impression a claim resting on
          // nothing must not give.
          if (note.provenance.isEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 6),
              child: _StatusLine(
                text: note.status == MemoryNoteStatus.withdrawn
                    ? l10n.memoryNoteWithdrawnEvidence
                    : l10n.memoryNoteNoEvidence,
                tone: AppColors.warning,
              ),
            ),
          for (final provenance in note.provenance)
            _ProvenanceLine(
              provenance: provenance,
              l10n: l10n,
              palette: palette,
            ),
          if (note.isSuperseded) ...[
            const SizedBox(height: 6),
            _StatusLine(
              text: note.supersededByNoteId.isNotEmpty
                  ? l10n.memoryNoteSupersededBy(note.supersededByNoteId)
                  : l10n.memoryNoteSuperseded,
              tone: AppColors.warning,
            ),
          ],
          if (note.revisionCount > 0) ...[
            const SizedBox(height: 4),
            _StatusLine(
              text: l10n.memoryNoteRevisionCount(note.revisionCount),
              tone: palette.textMuted,
            ),
          ],
          if (canManageNote) ...[
            const SizedBox(height: 10),
            Wrap(
              spacing: 8,
              runSpacing: 4,
              children: [
                if (canSupersede)
                  OutlinedButton(
                    key: Key('memory-note-supersede-${note.noteId}'),
                    onPressed: busy ? null : onSupersede,
                    child: Text(l10n.memoryNoteSupersedeAction),
                  ),
                OutlinedButton(
                  key: Key('memory-note-revisions-${note.noteId}'),
                  onPressed: busy ? null : onViewRevisions,
                  child: Text(l10n.memoryNoteRevisionsAction),
                ),
                if (onWhyUsed != null)
                  OutlinedButton(
                    key: Key('memory-note-why-used-${note.noteId}'),
                    onPressed: busy ? null : onWhyUsed,
                    child: Text(l10n.memoryNoteWhyUsedAction),
                  ),
                TextButton(
                  key: Key('memory-note-delete-${note.noteId}'),
                  onPressed: busy ? null : onDelete,
                  child: Text(l10n.memoryNoteDeleteAction),
                ),
              ],
            ),
          ],
        ],
      ),
    );
  }
}

/// Where a claim came from, and whether it still stands.
///
/// A withdrawn source and an unevidenced note are stated in words rather than
/// left to an absent line: the whole difference between a belief the user
/// accepted and a claim nothing supports lives here.
class _ProvenanceLine extends StatelessWidget {
  const _ProvenanceLine({
    required this.provenance,
    required this.l10n,
    required this.palette,
  });

  final MemoryProvenance provenance;
  final AppLocalizations l10n;
  final AppPalette palette;

  @override
  Widget build(BuildContext context) {
    final source = switch ((
      provenance.sourceSessionTitle.isNotEmpty,
      provenance.sourceSessionId.isNotEmpty,
    )) {
      (true, true) =>
        '${provenance.sourceSessionTitle} · ${provenance.sourceSessionId}',
      (true, false) => provenance.sourceSessionTitle,
      (false, true) => provenance.sourceSessionId,
      (false, false) => '',
    };
    return Padding(
      padding: const EdgeInsets.only(top: 6),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (source.isNotEmpty)
            SelectableText(
              l10n.memoryProvenanceFrom(source),
              style: TextStyle(fontSize: 12, color: palette.textMuted),
            ),
          if (provenance.withdrawn)
            _StatusLine(
              text: l10n.memoryNoteWithdrawnEvidence,
              tone: AppColors.warning,
            ),
          if (provenance.evidenceCount > 0)
            _StatusLine(
              text: l10n.memoryEvidenceCount(provenance.evidenceCount),
              tone: palette.textMuted,
            )
          else
            _StatusLine(
              text: l10n.memoryNoteNoEvidence,
              tone: AppColors.warning,
            ),
        ],
      ),
    );
  }
}

class _SensitivityPicker extends StatelessWidget {
  const _SensitivityPicker({
    required this.pickerKey,
    required this.value,
    required this.busy,
    required this.l10n,
    required this.palette,
    required this.onChanged,
  });

  final Key pickerKey;
  final MemorySensitivity value;
  final bool busy;
  final AppLocalizations l10n;
  final AppPalette palette;
  final ValueChanged<MemorySensitivity> onChanged;

  static const _choices = <MemorySensitivity>[
    MemorySensitivity.localOnly,
    MemorySensitivity.remoteOk,
    MemorySensitivity.agentShareable,
  ];

  @override
  Widget build(BuildContext context) {
    final selected = _choices.contains(value)
        ? value
        : MemorySensitivity.localOnly;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          '${l10n.memorySensitivityLabel}:',
          style: TextStyle(fontSize: 12.5, color: palette.textMuted),
        ),
        const SizedBox(width: 8),
        DropdownButton<MemorySensitivity>(
          key: pickerKey,
          value: selected,
          isDense: true,
          onChanged: busy
              ? null
              : (next) {
                  if (next != null && next != selected) {
                    onChanged(next);
                  }
                },
          items: [
            for (final choice in _choices)
              DropdownMenuItem<MemorySensitivity>(
                value: choice,
                child: Text(
                  localizedMemorySensitivityCopy(l10n, choice),
                  style: TextStyle(fontSize: 12.5, color: palette.text),
                ),
              ),
          ],
        ),
      ],
    );
  }
}

class _OverridesCard extends StatefulWidget {
  const _OverridesCard({
    super.key,
    required this.overrides,
    required this.notes,
    required this.l10n,
    required this.palette,
    required this.busy,
    required this.error,
    required this.onAdd,
    required this.onDelete,
  });

  final List<MemorySensitivityOverride> overrides;
  final List<MemoryNote> notes;
  final AppLocalizations l10n;
  final AppPalette palette;
  final bool busy;
  final String error;
  final void Function(
    MemorySensitivityTargetKind targetKind,
    String targetId,
    MemorySensitivityDestinationKind destinationKind,
    String destination,
    bool allowed,
  )
  onAdd;
  final ValueChanged<String> onDelete;

  @override
  State<_OverridesCard> createState() => _OverridesCardState();
}

class _OverridesCardState extends State<_OverridesCard> {
  MemorySensitivityTargetKind _targetKind = MemorySensitivityTargetKind.persona;
  MemorySensitivityDestinationKind _destinationKind =
      MemorySensitivityDestinationKind.remoteModel;
  bool _allowed = true;
  final TextEditingController _targetId = TextEditingController();
  final TextEditingController _destination = TextEditingController();

  @override
  void dispose() {
    _targetId.dispose();
    _destination.dispose();
    super.dispose();
  }

  String _targetLabel(MemorySensitivityOverride row) {
    final l10n = widget.l10n;
    return switch (row.targetKind) {
      MemorySensitivityTargetKind.persona => l10n.memoryOverrideTargetPersona,
      MemorySensitivityTargetKind.profile => l10n.memoryOverrideTargetProfile,
      MemorySensitivityTargetKind.note =>
        l10n.memoryOverrideTargetBeliefWithId(row.targetId),
      MemorySensitivityTargetKind.unspecified => row.targetId,
    };
  }

  String _destinationKindLabel(MemorySensitivityDestinationKind kind) {
    final l10n = widget.l10n;
    return switch (kind) {
      MemorySensitivityDestinationKind.remoteModel =>
        l10n.memoryOverrideDestRemoteModel,
      MemorySensitivityDestinationKind.channel =>
        l10n.memoryOverrideDestChannel,
      MemorySensitivityDestinationKind.mcpExport =>
        l10n.memoryOverrideDestMcpExport,
      MemorySensitivityDestinationKind.a2a => l10n.memoryOverrideDestA2A,
      MemorySensitivityDestinationKind.unspecified =>
        l10n.memoryOverrideDestUnknown,
    };
  }

  void _submit() {
    final destination = _destination.text.trim();
    final targetId = _targetKind == MemorySensitivityTargetKind.note
        ? _targetId.text.trim()
        : '';
    if (destination.isEmpty) return;
    if (_targetKind == MemorySensitivityTargetKind.note && targetId.isEmpty) {
      return;
    }
    widget.onAdd(_targetKind, targetId, _destinationKind, destination, _allowed);
  }

  @override
  Widget build(BuildContext context) {
    final l10n = widget.l10n;
    final palette = widget.palette;
    final indexedNotes = [
      for (final note in widget.notes)
        if (note.noteId.isNotEmpty) note,
    ];
    return _Card(
      palette: palette,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            l10n.memoryOverridesDescription,
            style: TextStyle(fontSize: 12.5, color: palette.textMuted),
          ),
          if (widget.error.isNotEmpty) ...[
            const SizedBox(height: 8),
            _ErrorLine(message: widget.error),
          ],
          const SizedBox(height: 12),
          if (widget.overrides.isEmpty)
            Text(
              l10n.memoryOverridesEmpty,
              style: TextStyle(fontSize: 12.5, color: palette.textMuted),
            )
          else
            for (final row in widget.overrides)
              Padding(
                padding: const EdgeInsets.only(bottom: 8),
                child: Row(
                  children: [
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            l10n.memoryOverrideRowSummary(
                              _targetLabel(row),
                              _destinationKindLabel(row.destinationKind),
                              row.destination,
                            ),
                            style: TextStyle(
                              fontSize: 13,
                              fontWeight: FontWeight.w600,
                              color: palette.text,
                            ),
                          ),
                          Text(
                            row.allowed
                                ? l10n.memoryOverrideAllowed
                                : l10n.memoryOverrideBlocked,
                            style: TextStyle(
                              fontSize: 12,
                              color: row.allowed
                                  ? AppColors.warning
                                  : palette.danger,
                            ),
                          ),
                        ],
                      ),
                    ),
                    TextButton(
                      key: Key('memory-override-revoke-${row.overrideId}'),
                      onPressed: widget.busy
                          ? null
                          : () => widget.onDelete(row.overrideId),
                      child: Text(l10n.memoryOverrideRevoke),
                    ),
                  ],
                ),
              ),
          const SizedBox(height: 12),
          Wrap(
            spacing: 10,
            runSpacing: 10,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              DropdownButton<MemorySensitivityTargetKind>(
                key: const Key('memory-override-target-kind'),
                value: _targetKind,
                isDense: true,
                onChanged: widget.busy
                    ? null
                    : (next) {
                        if (next == null) return;
                        setState(() {
                          _targetKind = next;
                          if (next == MemorySensitivityTargetKind.note &&
                              _targetId.text.isEmpty &&
                              indexedNotes.isNotEmpty) {
                            _targetId.text = indexedNotes.first.noteId;
                          }
                        });
                      },
                items: [
                  DropdownMenuItem(
                    value: MemorySensitivityTargetKind.persona,
                    child: Text(l10n.memoryOverrideTargetPersona),
                  ),
                  DropdownMenuItem(
                    value: MemorySensitivityTargetKind.profile,
                    child: Text(l10n.memoryOverrideTargetProfile),
                  ),
                  DropdownMenuItem(
                    value: MemorySensitivityTargetKind.note,
                    child: Text(l10n.memoryOverrideTargetBelief),
                  ),
                ],
              ),
              if (_targetKind == MemorySensitivityTargetKind.note)
                SizedBox(
                  width: 180,
                  child: TextField(
                    key: const Key('memory-override-target-id'),
                    controller: _targetId,
                    enabled: !widget.busy,
                    decoration: InputDecoration(
                      isDense: true,
                      labelText: l10n.memoryOverrideNoteIdLabel,
                    ),
                  ),
                ),
              DropdownButton<MemorySensitivityDestinationKind>(
                key: const Key('memory-override-destination-kind'),
                value: _destinationKind,
                isDense: true,
                onChanged: widget.busy
                    ? null
                    : (next) {
                        if (next != null) {
                          setState(() => _destinationKind = next);
                        }
                      },
                items: [
                  DropdownMenuItem(
                    value: MemorySensitivityDestinationKind.remoteModel,
                    child: Text(l10n.memoryOverrideDestRemoteModel),
                  ),
                  DropdownMenuItem(
                    value: MemorySensitivityDestinationKind.channel,
                    child: Text(l10n.memoryOverrideDestChannel),
                  ),
                  DropdownMenuItem(
                    value: MemorySensitivityDestinationKind.mcpExport,
                    child: Text(l10n.memoryOverrideDestMcpExport),
                  ),
                  DropdownMenuItem(
                    value: MemorySensitivityDestinationKind.a2a,
                    child: Text(l10n.memoryOverrideDestA2A),
                  ),
                ],
              ),
              SizedBox(
                width: 210,
                child: TextField(
                  key: const Key('memory-override-destination'),
                  controller: _destination,
                  enabled: !widget.busy,
                  decoration: InputDecoration(
                    isDense: true,
                    labelText: l10n.memoryOverrideDestinationLabel,
                  ),
                ),
              ),
              DropdownButton<bool>(
                key: const Key('memory-override-allowed'),
                value: _allowed,
                isDense: true,
                onChanged: widget.busy
                    ? null
                    : (next) {
                        if (next != null) {
                          setState(() => _allowed = next);
                        }
                      },
                items: [
                  DropdownMenuItem(
                    value: true,
                    child: Text(l10n.memoryOverrideAllowAction),
                  ),
                  DropdownMenuItem(
                    value: false,
                    child: Text(l10n.memoryOverrideBlockAction),
                  ),
                ],
              ),
              FilledButton(
                key: const Key('memory-override-add-button'),
                onPressed: widget.busy ? null : _submit,
                child: Text(l10n.memoryOverrideSaveAction),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _TierStatus extends StatelessWidget {
  const _TierStatus({
    required this.tier,
    required this.l10n,
    required this.palette,
  });

  final MemoryTierState tier;
  final AppLocalizations l10n;
  final AppPalette palette;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        _StatusLine(
          text: localizedMemoryUnavailableCopy(l10n, tier.unavailableReason),
          tone: _reasonTone(tier.unavailableReason),
        ),
        if (tier.parseError.isNotEmpty) ...[
          const SizedBox(height: 6),
          _ErrorLine(message: tier.parseError),
        ],
        _TierCounts(row: tier, palette: palette),
      ],
    );
  }
}

/// How much a tier holds, and how much is waiting on the user.
///
/// The server counts both; showing them is the difference between "the inbox
/// looks empty" and "the inbox is empty". The counts are the tier's own answer,
/// so a page that renders a shorter list than the vault holds says so.
class _TierCounts extends StatelessWidget {
  const _TierCounts({required this.row, required this.palette});

  final MemoryTierState row;
  final AppPalette palette;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        _StatusLine(
          text: l10n.memoryTierItemCount(row.noteCount),
          tone: palette.textMuted,
        ),
        _StatusLine(
          text: l10n.memoryTierPendingCount(row.pendingCandidateCount),
          tone: palette.textMuted,
        ),
      ],
    );
  }
}

class _SectionHeading extends StatelessWidget {
  const _SectionHeading({required this.text, required this.palette});

  final String text;
  final AppPalette palette;

  @override
  Widget build(BuildContext context) => Text(
    text,
    style: TextStyle(
      fontSize: 16,
      fontWeight: FontWeight.w700,
      color: palette.text,
    ),
  );
}

class _Card extends StatelessWidget {
  const _Card({required this.palette, required this.child});

  final AppPalette palette;
  final Widget child;

  @override
  Widget build(BuildContext context) => Material(
    color: palette.surface,
    shape: RoundedRectangleBorder(
      borderRadius: BorderRadius.circular(12),
      side: BorderSide(color: palette.border),
    ),
    child: Padding(padding: const EdgeInsets.all(16), child: child),
  );
}

class _StatusLine extends StatelessWidget {
  const _StatusLine({required this.text, required this.tone});

  final String text;
  final Color tone;

  @override
  Widget build(BuildContext context) {
    final color = AppColors.of(context).resolveSemantic(tone);
    return Padding(
      padding: const EdgeInsets.only(top: 4),
      child: Text(
        text,
        style: TextStyle(fontSize: 12.5, height: 1.4, color: color),
      ),
    );
  }
}

class _ErrorLine extends StatelessWidget {
  const _ErrorLine({required this.message});

  final String message;

  @override
  Widget build(BuildContext context) {
    final danger = AppColors.of(context).danger;
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Icon(Icons.warning_amber_rounded, size: 16, color: danger),
        const SizedBox(width: 7),
        Expanded(
          child: SelectableText(
            message,
            style: TextStyle(fontSize: 12.5, height: 1.35, color: danger),
          ),
        ),
      ],
    );
  }
}

class _MemoryTracesCard extends StatelessWidget {
  const _MemoryTracesCard({
    super.key,
    required this.traces,
    required this.nextCursor,
    required this.filterKind,
    required this.loading,
    required this.busy,
    required this.error,
    required this.l10n,
    required this.palette,
    required this.onChangeFilter,
    required this.onRefresh,
    required this.onLoadMore,
  });

  final List<MemoryTrace> traces;
  final String nextCursor;
  final MemoryTraceEventKind filterKind;
  final bool loading;
  final bool busy;
  final String error;
  final AppLocalizations l10n;
  final AppPalette palette;
  final ValueChanged<MemoryTraceEventKind> onChangeFilter;
  final VoidCallback onRefresh;
  final VoidCallback onLoadMore;

  @override
  Widget build(BuildContext context) {
    final controlsDisabled = busy || loading;
    return _Card(
      palette: palette,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            l10n.memoryActivitySubtitle,
            style: TextStyle(fontSize: 12.5, color: palette.textMuted),
          ),
          const SizedBox(height: 12),
          Wrap(
            spacing: 10,
            runSpacing: 8,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              DropdownButton<MemoryTraceEventKind>(
                key: const Key('memory-traces-kind-filter'),
                value: filterKind,
                isDense: true,
                onChanged: controlsDisabled
                    ? null
                    : (next) {
                        if (next != null) onChangeFilter(next);
                      },
                items: [
                  DropdownMenuItem(
                    value: MemoryTraceEventKind.unspecified,
                    child: Text(l10n.memoryActivityFilterAll),
                  ),
                  for (final kind in const [
                    MemoryTraceEventKind.retrieved,
                    MemoryTraceEventKind.injected,
                    MemoryTraceEventKind.suppressed,
                    MemoryTraceEventKind.extracted,
                    MemoryTraceEventKind.promoted,
                    MemoryTraceEventKind.rejected,
                    MemoryTraceEventKind.superseded,
                    MemoryTraceEventKind.reverted,
                    MemoryTraceEventKind.deleted,
                  ])
                    DropdownMenuItem(
                      value: kind,
                      child: Text(localizedMemoryTraceEventKindCopy(l10n, kind)),
                    ),
                ],
              ),
              OutlinedButton(
                key: const Key('memory-traces-refresh'),
                onPressed: controlsDisabled ? null : onRefresh,
                child: Text(l10n.memoryActivityRefreshAction),
              ),
            ],
          ),
          if (error.isNotEmpty) ...[
            const SizedBox(height: 10),
            _ErrorLine(message: error),
          ],
          const SizedBox(height: 12),
          if (traces.isEmpty)
            Text(
              l10n.memoryActivityEmpty,
              style: TextStyle(fontSize: 12.5, color: palette.textMuted),
            )
          else
            for (final trace in traces)
              Padding(
                padding: const EdgeInsets.only(bottom: 10),
                child: _TraceRow(trace: trace, l10n: l10n, palette: palette),
              ),
          if (nextCursor.isNotEmpty) ...[
            const SizedBox(height: 4),
            OutlinedButton(
              key: const Key('memory-traces-load-more'),
              onPressed: controlsDisabled ? null : onLoadMore,
              child: Text(l10n.memoryActivityLoadMoreAction),
            ),
          ],
        ],
      ),
    );
  }
}

class _TraceRow extends StatelessWidget {
  const _TraceRow({
    required this.trace,
    required this.l10n,
    required this.palette,
  });

  final MemoryTrace trace;
  final AppLocalizations l10n;
  final AppPalette palette;

  Color _badgeTone() {
    switch (trace.eventKind) {
      case MemoryTraceEventKind.suppressed:
        return AppColors.warning;
      case MemoryTraceEventKind.deleted:
      case MemoryTraceEventKind.rejected:
        return AppColors.danger;
      case MemoryTraceEventKind.promoted:
      case MemoryTraceEventKind.injected:
        return AppColors.success;
      case MemoryTraceEventKind.retrieved:
      case MemoryTraceEventKind.extracted:
      case MemoryTraceEventKind.superseded:
      case MemoryTraceEventKind.reverted:
      case MemoryTraceEventKind.unspecified:
        return palette.text;
    }
  }

  @override
  Widget build(BuildContext context) {
    final tone = palette.resolveSemantic(_badgeTone());
    final scoreLabel = localizedMemoryTraceScoreBucketCopy(
      l10n,
      trace.scoreBucket,
    );
    final metaParts = <String>[
      if (trace.createdAt != null) trace.createdAt!.toUtc().toIso8601String(),
      if (trace.targetTier.isNotEmpty)
        l10n.memoryTraceMetaTier(
          localizedMemoryTraceTierCopy(l10n, trace.targetTier),
        ),
      if (trace.destinationKind.isNotEmpty)
        l10n.memoryTraceMetaDestination(
          localizedMemoryTraceDestinationCopy(l10n, trace.destinationKind),
        ),
      if (trace.sensitivity != MemorySensitivity.unspecified)
        localizedMemorySensitivityCopy(l10n, trace.sensitivity),
      if (trace.rank > 0) '#${trace.rank}',
      if (trace.noteId.isNotEmpty) l10n.memoryTraceMetaNote(trace.noteId),
      if (trace.candidateId.isNotEmpty)
        l10n.memoryTraceMetaCandidate(trace.candidateId),
      if (trace.revisionId.isNotEmpty)
        l10n.memoryTraceMetaRevision(trace.revisionId),
      if (trace.toolEvidenceId.isNotEmpty)
        l10n.memoryTraceMetaEvidence(trace.toolEvidenceId),
      if (trace.runId.isNotEmpty) l10n.memoryTraceMetaRun(trace.runId),
      if (trace.sessionId.isNotEmpty)
        l10n.memoryTraceMetaSession(trace.sessionId),
    ];
    return Container(
      key: Key('memory-trace-row-${trace.traceId}'),
      padding: const EdgeInsets.all(10),
      decoration: BoxDecoration(
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: palette.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: 8,
            runSpacing: 4,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              Text(
                localizedMemoryTraceEventKindCopy(l10n, trace.eventKind),
                style: TextStyle(
                  fontSize: 12.5,
                  fontWeight: FontWeight.w700,
                  color: tone,
                ),
              ),
              if (trace.sourceKind != MemoryTraceSourceKind.unspecified)
                Text(
                  localizedMemoryTraceSourceKindCopy(l10n, trace.sourceKind),
                  style: TextStyle(fontSize: 12, color: palette.textMuted),
                ),
              if (scoreLabel.isNotEmpty)
                Text(
                  scoreLabel,
                  style: TextStyle(fontSize: 12, color: palette.textMuted),
                ),
            ],
          ),
          const SizedBox(height: 4),
          Text(
            localizedMemoryTraceReasonCopy(l10n, trace.reason),
            style: TextStyle(fontSize: 13, color: palette.text),
          ),
          if (metaParts.isNotEmpty) ...[
            const SizedBox(height: 4),
            SelectableText(
              metaParts.join(' · '),
              style: TextStyle(fontSize: 11.5, color: palette.textMuted),
            ),
          ],
        ],
      ),
    );
  }
}

class _WhyUsedDialog extends StatefulWidget {
  const _WhyUsedDialog({
    required this.note,
    required this.initialPage,
    required this.apiClient,
    required this.l10n,
    required this.palette,
  });

  final MemoryNote note;
  final MemoryTracesPage initialPage;
  final TuringApi apiClient;
  final AppLocalizations l10n;
  final AppPalette palette;

  @override
  State<_WhyUsedDialog> createState() => _WhyUsedDialogState();
}

class _WhyUsedDialogState extends State<_WhyUsedDialog> {
  late List<MemoryTrace> _traces;
  late String _nextCursor;
  bool _loadingMore = false;
  String _error = '';

  @override
  void initState() {
    super.initState();
    _traces = List.of(widget.initialPage.traces);
    _nextCursor = widget.initialPage.nextCursor;
  }

  Future<void> _loadMore() async {
    if (_loadingMore || _nextCursor.isEmpty) return;
    setState(() {
      _loadingMore = true;
      _error = '';
    });
    try {
      final page = await widget.apiClient.listMemoryTraces(
        noteId: widget.note.noteId,
        limit: 50,
        cursor: _nextCursor,
      );
      if (!mounted) return;
      setState(() {
        _loadingMore = false;
        _traces = [..._traces, ...page.traces];
        _nextCursor = page.nextCursor;
      });
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _loadingMore = false;
        _error = error is TuringApiException ? error.message : '$error';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = widget.l10n;
    final palette = widget.palette;
    return AlertDialog(
      key: Key('memory-why-used-dialog-${widget.note.noteId}'),
      title: Text(l10n.memoryNoteWhyUsedDialogTitle),
      content: SizedBox(
        width: 560,
        child: _traces.isEmpty
            ? Text(
                l10n.memoryNoteWhyUsedEmpty,
                style: TextStyle(color: palette.textMuted),
              )
            : SingleChildScrollView(
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Text(
                      l10n.memoryActivitySubtitle,
                      style: TextStyle(fontSize: 12, color: palette.textMuted),
                    ),
                    if (_error.isNotEmpty) ...[
                      const SizedBox(height: 8),
                      _ErrorLine(message: _error),
                    ],
                    const SizedBox(height: 12),
                    for (final trace in _traces)
                      Padding(
                        padding: const EdgeInsets.only(bottom: 10),
                        child: _TraceRow(
                          trace: trace,
                          l10n: l10n,
                          palette: palette,
                        ),
                      ),
                    if (_nextCursor.isNotEmpty)
                      Align(
                        alignment: Alignment.centerLeft,
                        child: OutlinedButton(
                          key: const Key('memory-why-used-load-more'),
                          onPressed: _loadingMore ? null : _loadMore,
                          child: Text(l10n.memoryActivityLoadMoreAction),
                        ),
                      ),
                  ],
                ),
              ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: Text(l10n.memoryCancelEditAction),
        ),
      ],
    );
  }
}

Color _reasonTone(MemoryUnavailableReason reason) {
  switch (reason) {
    case MemoryUnavailableReason.none:
      return AppColors.success;
    case MemoryUnavailableReason.disabled:
    case MemoryUnavailableReason.unspecified:
      return AppColors.warning;
    case MemoryUnavailableReason.vaultMissing:
      return AppColors.warning;
    case MemoryUnavailableReason.vaultUnreadable:
    case MemoryUnavailableReason.contentParseFailed:
    case MemoryUnavailableReason.contentTooLarge:
      return AppColors.danger;
  }
}
