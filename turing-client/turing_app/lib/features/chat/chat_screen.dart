import 'dart:async';
import 'dart:io';
import 'dart:math';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_markdown_plus/flutter_markdown_plus.dart';
import 'package:grpc/grpc.dart' show GrpcError, StatusCode;

import '../../constants/app_colors.dart';
import '../../l10n/generated/app_localizations.dart';
import '../../ui/widgets/spiderverse_backdrop.dart';
import '../../ui/widgets/turing_mark.dart';
import '../../models/approval.dart';
import '../../models/attachment.dart';
import '../../models/delegation.dart';
import '../../models/mcp_elicitation.dart';
import '../../models/memory.dart';
import '../../models/message.dart';
import '../../models/remote_egress.dart';
import '../../models/remote_operation.dart';
import '../../models/run_cancellation.dart';
import '../../models/run_lifecycle.dart';
import '../../models/run_state.dart';
import '../../models/turing_event.dart';
import '../../networking/api_client.dart';
import '../../networking/device_auth_controller.dart';
import '../../networking/event_source.dart';
import '../../utils/content_presence.dart';
import '../approvals/approval_card.dart';
import '../voice/audio_playback_controller.dart';
import '../voice/voice_capture_controller.dart';
import '../voice/voice_composer_controls.dart';
import 'approval_outcome_row.dart';
import 'attachment_widgets.dart';
import 'delegation_card.dart';
import 'delegation_transcript_screen.dart';
import 'elicitation_form_card.dart';
import 'markdown_style.dart';
import 'message_send_failure_card.dart';
import 'message_send_unconfirmed_card.dart';
import 'run_cancelled_card.dart';
import 'run_failure_card.dart';
import 'run_notice_card.dart';
import 'remote_egress_dialog.dart';
import 'remote_operation_card.dart';
import 'run_state_card.dart';
import 'run_state_reconciler.dart';
import 'run_cancellation_controller.dart';
import 'run_stop_control.dart';
import 'tool_call_card.dart';
import '../../models/model_provider.dart';

final Random _sendIdempotencyRandom = Random.secure();

String _newIdempotencyKey(String purpose) {
  final bytes = List<int>.generate(
    16,
    (_) => _sendIdempotencyRandom.nextInt(256),
  );
  return '$purpose-${bytes.map((byte) => byte.toRadixString(16).padLeft(2, '0')).join()}';
}

bool _isHarnessAvailabilityPreflightError(Object error) {
  if (error is GrpcError) {
    return error.code == StatusCode.failedPrecondition ||
        error.code == StatusCode.unavailable;
  }
  if (error is TuringApiException) {
    return error.code == 'failed_precondition' || error.code == 'unavailable';
  }
  return false;
}

class ChatScreen extends StatefulWidget {
  const ChatScreen({
    super.key,
    required this.sessionId,
    required this.apiClient,
    required this.eventSource,
    this.embedded = false,
    this.modelProvider = localModelProvider,
    this.localEngineId,
    this.routingKnown = true,
    this.isNonLocalRouted = false,
    this.isAgentHarness = false,
    this.onSessionUpdated,
    this.onSessionDeleted,
    this.onBeforeReconnect,
    this.onAuthFailure,
    this.onPickAttachment,
    this.onCaptureAudio,
    this.onPlayAudio,
    this.voiceCaptureController,
    this.audioPlaybackController,
    this.onInspectAudit,
  });

  final String sessionId;
  final TuringApi apiClient;
  final TuringEventSource eventSource;

  /// When hosted inside the shell there is already a Scaffold and the
  /// conversation is the whole right-hand pane, so it must not nest another
  /// Scaffold or repeat an app bar.
  final bool embedded;

  /// Chosen once in Settings rather than shown above every conversation.
  final String modelProvider;

  /// Optional preferred local engine ID (`'ds4'`, `'ollama'`, `'openai'`)
  /// forwarded on local-provider sends when this session does not already pin
  /// its own local engine.
  final String? localEngineId;

  /// False while the shell has not yet confirmed where this conversation goes
  /// (e.g. while `SessionAgentBar` is loading or failed to read routing), so a
  /// failed remote-egress preflight fails closed instead of sending without
  /// consent.
  final bool routingKnown;

  /// True when the session bar confirms this conversation is routed to a
  /// non-local destination (either a cloud model provider or an agent harness),
  /// so a failed remote-egress preflight never falls through to an unconsented
  /// send.
  final bool isNonLocalRouted;

  /// True when the conversation is routed to an external agent harness
  /// (`AgentHarness`). Harness runs refuse attachments fail-closed on the
  /// backend, so the composer disables attachment staging and guards sends.
  final bool isAgentHarness;

  /// Delivers durable session metadata changes to the shell that owns the
  /// conversation list. The event payload is authoritative, so the shell does
  /// not need to poll after a send.
  final ValueChanged<TuringEvent>? onSessionUpdated;
  final ValueChanged<String>? onSessionDeleted;
  final ValueChanged<String>? onInspectAudit;

  /// Invoked before reconnecting or resyncing after background resume so the
  /// shell can refresh an expiring paired-device token first.
  final Future<void> Function()? onBeforeReconnect;

  /// Invoked when an RPC or stream rejects with `UNAUTHENTICATED` so the shell
  /// can rotate the paired device token or surface an explicit revocation notice.
  final VoidCallback? onAuthFailure;

  /// Optional override for selecting a local attachment file (images, audio,
  /// or safe text/PDF documents) without coupling tests to OS file dialogs.
  final Future<PendingAttachmentInput?> Function()? onPickAttachment;

  /// Optional override for capturing local audio bytes for STT transcription.
  final Future<PendingAttachmentInput?> Function()? onCaptureAudio;

  /// Optional override for playing synthesized local TTS audio bytes.
  final Future<void> Function(Uint8List audioBytes, String mimeType)?
  onPlayAudio;

  /// Optional injectable controller for live push-to-talk / tap-to-record
  /// microphone capture (MOD-003 / MOB-001). When omitted, [ChatScreen] owns
  /// a default [VoiceCaptureController] backed by [PlatformMicrophoneRecorder].
  final VoiceCaptureController? voiceCaptureController;

  /// Optional injectable controller for local TTS audio synthesis and playback.
  /// When omitted, [ChatScreen] owns an [AudioPlaybackController] backed by
  /// [SystemAudioPlayer].
  final AudioPlaybackController? audioPlaybackController;

  @override
  State<ChatScreen> createState() => _ChatScreenState();
}

class _ChatScreenState extends State<ChatScreen> with WidgetsBindingObserver {
  /// The event source this screen is currently subscribed to, captured at mount
  /// and swapped only when the host rotates credentials (replacing both
  /// [ChatScreen.apiClient] and [ChatScreen.eventSource]).
  late TuringEventSource _eventSource = widget.eventSource;

  static const _historyPageLimit = 50;

  final _controller = TextEditingController();
  late final FocusNode _composerFocusNode = FocusNode(
    onKeyEvent: _handleComposerKey,
  );
  final _scrollController = ScrollController();
  final List<_ChatEntry> _messages = [];
  bool _hasMoreHistory = false;
  bool _loadingEarlierMessages = false;
  bool _showLoadEarlierBar = false;
  String? _oldestHistoryMessageId;
  final Map<String, _MessageEntry> _assistantEntries = {};
  final Map<String, _ToolCallEntry> _toolEntries = {};
  final Map<String, _ApprovalOutcomeEntry> _approvalOutcomeEntries = {};
  final Map<String, String> _knownApprovalToolNames = {};
  final Map<String, int> _seenApprovalSequences = {};
  final Map<String, int> _transcriptWatermarkByRun = {};
  final Map<String, int> _highestLiveEventSequenceByRun = {};
  int _snapshotEventSequence = 0;
  final List<_PendingApproval> _approvals = [];
  final Set<String> _completedHistoryRunIds = {};

  /// Every task this conversation delegated, by delegation ID, in the order
  /// they were asked for — see [_loadDelegations] and [_applyDelegationEvent].
  final Map<String, Delegation> _delegations = {};

  /// The one [_DelegationsEntry] holding each asking turn's cards, by the
  /// turn's run ID — see [_placeDelegations].
  final Map<String, _DelegationsEntry> _delegationEntries = {};

  /// True once [_loadDelegations] read the durable cards. Their snapshot is
  /// newer than every replayed event, so those are then skipped; without it,
  /// the replayed events are what builds the cards.
  bool _delegationsLoaded = false;
  final Set<String> _cancellingDelegations = {};

  /// Delegation IDs with a consent decision open — see
  /// [_allowDelegationEgress] and [_declineDelegationEgress].
  final Set<String> _decidingDelegations = {};

  /// Deferred remote MCP operations belonging to this conversation, by
  /// Turing's operation ID (never carrying raw peer task handles).
  final Map<String, RemoteOperation> _remoteOperations = {};

  /// The one [_RemoteOperationsEntry] holding each asking turn's remote
  /// operation cards, by parent run ID — see [_placeRemoteOperations].
  final Map<String, _RemoteOperationsEntry> _remoteOperationEntries = {};

  /// True once [_loadRemoteOperations] succeeded at startup so older replayed
  /// `mcp.operation.*` events at or below [_replayWatermarkSequence] are
  /// skipped.
  bool _remoteOperationsLoaded = false;
  final Set<String> _cancellingRemoteOperations = {};

  /// Pending MCP 2026-07-28 user-answered form elicitations for this
  /// conversation (MCPP-007), keyed by elicitation_id.
  final Map<String, McpElicitationRequest> _elicitations = {};
  bool _elicitationsLoaded = false;
  final Set<String> _resolvedElicitationIds = {};
  final Set<String> _submittingElicitations = {};
  final Set<String> _loadingElicitations = {};

  /// Approval IDs whose details are being read to relay them onto a card,
  /// and those whose read failed, which the card then offers to read again.
  final Set<String> _relayingApprovals = {};
  final Set<String> _relayFailedApprovals = {};

  /// One accepted [RunState] per run ID, reconciled from every message page
  /// and every live/replayed event alike — the design's "history and live
  /// events use this same path" requirement. See `run_state_reconciler.dart`.
  final RunStateReconciler _runStateReconciler = RunStateReconciler();
  final Map<String, RunCancellationController> _runCancellations = {};

  /// The adjacent [_RunStateCardEntry] currently rendered for each run ID
  /// that wants one, per [_wantsAdjacentCard]. Removed once a run no longer
  /// wants a card (e.g. it completed with displayable content).
  final Map<String, _RunStateCardEntry> _runStateEntries = {};

  /// The neutral [_NoResponseCardEntry] currently rendered beside an
  /// EMPTY, TUR-009-unaware historical assistant row (no [RunState] at
  /// all) — keyed by that row's own message ID. Cleared the moment a delta
  /// actually fills that row with content; see [_applyMessageDelta].
  final Map<String, _NoResponseCardEntry> _noResponseEntries = {};

  /// Bounded holding area for a [RunState] snapshot that arrives before
  /// this screen's own startup ([_initializing]) has settled. Drained, in
  /// one batch, the moment startup finishes.
  final RunStateLoadBuffer _runStateLoadBuffer = RunStateLoadBuffer();

  /// True while one coalesced newest-page resync pass is in flight.
  bool _resyncScheduled = false;

  /// Records that at least one unloaded snapshot arrived after the current
  /// resync request began. Any number of such arrivals costs one follow-up
  /// page request, so a terminal transition cannot be lost behind a stale
  /// in-flight response without degrading into one request per event.
  bool _resyncPending = false;

  /// Approval ids with an `approveApproval`/`denyApproval` RPC currently in
  /// flight — see [_approve]/[_deny]. Drives each [ApprovalCard.busy] so a
  /// second decision for the SAME approval (a duplicate tap, or Approve and
  /// Deny racing each other) is refused while the first is still
  /// unresolved, rather than firing a second, possibly contradictory RPC.
  /// Membership is keyed by approvalId, not by identity, because a
  /// [_PendingApproval] is rebuilt (not mutated in place) whenever
  /// [_addApproval] replaces one.
  final Set<String> _approvalsInFlight = {};
  final Map<String, int> _approvalReviewVersions = {};

  /// Approval ids whose most recent `approveApproval`/`denyApproval` RPC
  /// rejected AND whose approval is still pending — see [_approve]/[_deny]'s
  /// `catch`, and [_isApprovalPending]. Unlike a run's own terminal outcome,
  /// an approval DECISION failing is not part of the message transcript, so
  /// it is surfaced as a screen-level banner (like [_streamEndedNotice])
  /// rather than an inline card: `build()` shows that banner, with the
  /// fixed, generic [_approvalActionFailedNotice] copy, whenever this set is
  /// non-empty. The copy itself is never stored per id — every failure
  /// shares the exact same safe, generic text — so this set only needs to
  /// track WHICH approvals are affected, never what to say about them.
  ///
  /// A `Set`, not a single id (round 12, finding 2): more than one
  /// [ApprovalCard] can be on screen at once, each with its own,
  /// independent decision RPC. Resolving or retrying ONE approval must
  /// never hide a notice still owed to a DIFFERENT approval also pending on
  /// screen, so an id is removed only for the approval it belongs to, by
  /// [_clearApprovalActionFailureFor] — never by clearing this whole set at
  /// once. The banner disappears only once every affected id has been
  /// removed, i.e. once this set is empty again.
  final Set<String> _approvalActionFailedApprovalIds = {};

  /// Ids of history messages whose text is already complete on screen. The
  /// stream replays the deltas that produced them, and those must not be
  /// applied a second time.
  final Set<String> _completedHistoryMessageIds = {};

  /// Sequence of the newest event already persisted when this screen opened.
  /// The subscription replays the log from its start, so every event at or
  /// below this sequence is a REPLAY of business that finished before the
  /// screen existed — see [_applyToolCall]. Null until the boundary is loaded.
  int? _replayWatermarkSequence;
  int _prunedThroughSequence = 0;
  int _lastSeenEventSequence = 0;
  bool _reconnecting = false;
  bool _pendingReconnectAfterSwap = false;
  StreamSubscription<TuringEvent>? _subscription;
  String get _modelProvider => widget.modelProvider;

  /// True whenever the live subscription is not currently able to deliver —
  /// set by [_handleStreamEnded], whether reached from an `onError`, an
  /// `onDone`, or a synchronous setup failure in [_openSubscription]. This
  /// alone does NOT mean the subscription is permanently gone: `cancelOnError`
  /// is false (see [_openSubscription]), so an `onError` never ends the
  /// stream, and [_applyEvent] clears this flag the moment a further event
  /// proves the stream is still alive. [_startupFailed] is the separate,
  /// permanent flag for when nothing ever will follow.
  ///
  /// Gates the composer alongside [_initializing] and [_startupFailed] (see
  /// [_composerDisabled]) — a send while this is true could never reach the
  /// user, whether or not the drop turns out to be recoverable.
  bool _streamEnded = false;
  bool _historyLoadFailed = false;
  bool _sessionDeleted = false;

  // Staged composer attachments & bounded in-memory thumbnail cache (MOD-001/MOD-002).
  final List<Attachment> _stagedAttachments = [];
  bool _uploadingAttachment = false;
  final Map<String, Uint8List> _imageBytesCache = {};

  // Local-first voice capabilities & cancellation/interruption state (MOD-003).
  VoiceCapabilities _voiceCapabilities = const VoiceCapabilities();
  bool _voiceBusy = false;
  String? _voiceBannerMessage;
  String? _transcribingAttachmentId;
  int _voiceGeneration = 0;
  bool _voiceHoldActive = false;
  VoiceCancelToken? _activeVoiceCancelToken;
  late final VoiceCaptureController _voiceCaptureController;
  late final bool _ownsVoiceCaptureController;
  late final AudioPlaybackController _audioPlaybackController;
  late final bool _ownsAudioPlaybackController;

  /// True while startup is still IN PROGRESS — not yet ready, but also not
  /// yet known to have failed. The composer stays disabled, with a spinner
  /// in place of the send icon, for as long as this holds. See
  /// [_startupFailed] for the terminal counterpart: the two flags are never
  /// true at the same time (see its doc), so `build()` can tell "still
  /// starting" apart from "will never start" and show truthful copy for
  /// each, instead of showing a spinner or "Loading session..." for a
  /// failure that will never resolve.
  ///
  /// Startup only clears this flag — reaching either readiness or terminal
  /// failure — once every one of the following holds:
  ///  - the replay watermark has loaded, so [_isHistoricalRunEvent] has a
  ///    boundary to filter replay against. A message sent before this is
  ///    fixed could terminally fail or cancel fast enough that the eventual
  ///    watermark covers that very run, replay-suppressing its own live
  ///    terminal event.
  ///  - the initial history load has settled — either it succeeded, or it
  ///    failed and that failure was given its own visible handling (see
  ///    [_historyLoadFailed], which — unlike [_startupFailed] — does not
  ///    stop startup from reaching readiness). [_loadInitialMessages] seeds
  ///    history by PREPENDING (`_messages.insertAll(0, ...)`) once
  ///    `listMessages` resolves, so a live send while it is still in flight
  ///    risks a duplicate or misordered bubble: the same turn appended live,
  ///    then ALSO returned by that very `listMessages` call.
  ///  - the event subscription is open and was not already dead on arrival —
  ///    genuinely closed (`onDone`) or never opened at all, not merely
  ///    erroring once (see [_openSubscription] and [_streamEnded]) — nothing
  ///    else on this screen can carry a send's results back to the user once
  ///    that happens.
  ///
  /// A failure in either of the first or third condition above is terminal:
  /// this screen has no retry path, so it is reported by setting
  /// [_startupFailed] together with clearing this flag, never on its own.
  bool _initializing = true;

  /// True once startup has reached a TERMINAL failure: the replay watermark
  /// could not be loaded, or the event subscription itself could never be
  /// opened — either `connect()`/`listen()` threw synchronously, or the
  /// returned subscription signalled `onDone` (not merely `onError`)
  /// synchronously, before `listen()` even returned (see
  /// [_openSubscription]). A synchronous `onError` alone never sets this:
  /// `cancelOnError` is false, so an error does not end the stream, and a
  /// later event can still arrive on that very same subscription — see
  /// [_streamEnded], which covers that recoverable case instead. This screen
  /// has no retry path for a genuine terminal failure, so unlike
  /// [_historyLoadFailed] or [_streamEnded] there is no later event that
  /// clears this once set.
  ///
  /// Always set in the same update that clears [_initializing], and always
  /// alongside a call to [_handleStreamEnded], so the composer's disabled,
  /// truthful copy and the connection-lost notice ([_streamEnded] /
  /// [_streamEndedNotice]) always appear together as one consistent
  /// explanation, not two different ones for the same cause. The converse
  /// does not hold: [_handleStreamEnded] alone (a recoverable `onError`, or
  /// an async drop after startup already succeeded) sets only
  /// [_streamEnded], never this flag.
  bool _startupFailed = false;

  /// True from the moment [_sendMessage] accepts the composer's text for the
  /// CURRENT attempt until that attempt's `sendMessage` RPC resolves or
  /// rejects. Included in [_composerDisabled] so a second, overlapping
  /// attempt — a fast double-tap, or a queued `onSubmitted` racing the RPC —
  /// is refused rather than firing a second concurrent send: without this,
  /// nothing would stop two attempts' optimistic bubbles and outcomes from
  /// interleaving in an order neither [_sendMessage] nor a reader could
  /// disentangle. Cleared in both the success and failure branches of
  /// [_sendMessage] alike — whether the composer is ready to accept a NEW
  /// attempt does not depend on how the last one ended, only on whether one
  /// is still outstanding.
  bool _sending = false;
  bool _turnMemoryDisabled = false;
  _RetryableSend? _retryableSend;

  /// True whenever a send could never reach the user — still starting up,
  /// terminally failed to start, a live subscription that has since dropped
  /// (recoverably or not), or a previous attempt still in flight
  /// ([_sending]). Gates both the composer in `build()` and
  /// [_sendMessage]'s own defensive guard, so a queued `onSubmitted` call
  /// that bypasses the widget's `enabled`/`onPressed` gating is refused for
  /// exactly the same reasons.
  bool get _composerDisabled =>
      _initializing ||
      _startupFailed ||
      _streamEnded ||
      _sending ||
      _uploadingAttachment;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _ownsVoiceCaptureController = widget.voiceCaptureController == null;
    _voiceCaptureController =
        widget.voiceCaptureController ?? VoiceCaptureController();
    _voiceCaptureController.addListener(_onVoiceControllerChanged);
    _voiceCaptureController.onAutoCapReached ??= _handleAutoCappedClip;
    _ownsAudioPlaybackController = widget.audioPlaybackController == null;
    _audioPlaybackController =
        widget.audioPlaybackController ??
        AudioPlaybackController(
          player: SystemAudioPlayer(onPlayOverride: widget.onPlayAudio),
        );
    _audioPlaybackController.addListener(_onVoiceControllerChanged);
    _controller.addListener(_discardRetryForEditedText);
    _scrollController.addListener(_updateLoadEarlierVisibility);
    unawaited(_start());
  }

  void _onVoiceControllerChanged() {
    if (mounted) {
      setState(() {});
    }
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state != AppLifecycleState.resumed) {
      // Never leave the microphone open when the app is backgrounded or loses focus.
      _voiceHoldActive = false;
      if (_voiceCaptureController.isRecording ||
          _voiceCaptureController.isRequestingPermission) {
        unawaited(_voiceCaptureController.cancel());
      }
      return;
    }
    if (!mounted || _initializing || _sessionDeleted) return;
    unawaited(_handleAppResumed());
  }

  Future<void> _handleAppResumed() async {
    if (_reconnecting || !mounted || _sessionDeleted) return;
    if (_streamEnded || _startupFailed) {
      await _reconnectAndResync();
      return;
    }
    try {
      await widget.onBeforeReconnect?.call();
    } catch (_) {
      // Offline check failures must never crash resume.
    }
    if (!mounted || _sessionDeleted) return;
    _requireCoalescedResync();
    unawaited(_loadDelegations());
    unawaited(_loadRemoteOperations());
  }

  Future<void> _reconnectAndResync() async {
    if (_reconnecting || !mounted || _sessionDeleted) return;
    setState(() => _reconnecting = true);
    try {
      try {
        await widget.onBeforeReconnect?.call();
      } catch (_) {}
      if (!mounted || _sessionDeleted) return;

      final priorSub = _subscription;
      _subscription = null;
      if (priorSub != null) {
        unawaited(priorSub.cancel());
      }
      if (!mounted || _sessionDeleted) return;

      if (_replayWatermarkSequence == null) {
        final boundaryLoaded = await _loadReplayWatermark();
        if (!mounted || !boundaryLoaded) return;
        try {
          await _loadInitialMessages();
          if (mounted && _historyLoadFailed) {
            setState(() => _historyLoadFailed = false);
          }
        } catch (error) {
          if (DeviceAuthController.isAuthFailure(error)) {
            widget.onAuthFailure?.call();
          }
          if (mounted) setState(() => _historyLoadFailed = true);
        }
        await _loadDelegations();
        await _loadRemoteOperations();
        if (!mounted || _sessionDeleted) return;
        if (_openSubscription(lastSequence: 0)) {
          setState(() {
            _streamEnded = false;
            _startupFailed = false;
          });
          for (final control in _runCancellations.values) {
            control.reconnect();
          }
        }
        return;
      }

      final synced = await _resyncNewestPageForReconnect();
      if (!mounted || !synced || _sessionDeleted) return;
      await _loadDelegations();
      await _loadRemoteOperations();
      if (!mounted || _sessionDeleted) return;
      if (_openSubscription(lastSequence: _lastSeenEventSequence)) {
        setState(() {
          _streamEnded = false;
          _startupFailed = false;
        });
        for (final control in _runCancellations.values) {
          control.reconnect();
        }
      }
    } finally {
      if (mounted) {
        final followUp = _pendingReconnectAfterSwap;
        _pendingReconnectAfterSwap = false;
        setState(() => _reconnecting = false);
        if (followUp && !_sessionDeleted) {
          unawaited(_reconnectAndResync());
        }
      }
    }
  }

  Future<bool> _resyncNewestPageForReconnect() async {
    final MessagePage page;
    try {
      page = await widget.apiClient.listMessagePage(
        sessionId: widget.sessionId,
      );
    } catch (error) {
      if (DeviceAuthController.isAuthFailure(error)) {
        widget.onAuthFailure?.call();
      }
      return false;
    }
    if (!mounted) return false;
    if (page.latestEventSequence > _snapshotEventSequence) {
      _snapshotEventSequence = page.latestEventSequence;
    }
    if (page.messages.isNotEmpty) {
      setState(() {
        _ingestMessagePage(
          page.messages,
          isInitialLoad: false,
          snapshotEventSequence: page.latestEventSequence,
        );
        _historyLoadFailed = false;
      });
    }
    return true;
  }

  void _updateLoadEarlierVisibility() {
    if (!mounted || !_hasMoreHistory || !_scrollController.hasClients) return;
    final atTop = _scrollController.position.pixels <= 12;
    if (atTop != _showLoadEarlierBar) {
      setState(() => _showLoadEarlierBar = atTop);
    }
  }

  @override
  void didUpdateWidget(ChatScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.apiClient != widget.apiClient) {
      unawaited(_loadVoiceCapabilities());
    }
    if (oldWidget.modelProvider != widget.modelProvider ||
        oldWidget.localEngineId != widget.localEngineId) {
      final retry = _retryableSend;
      if (retry != null) {
        _retryableSend = _RetryableSend(
          retry.content,
          retry.modelProvider,
          retry.idempotencyKey,
          retry.attempt,
          null,
          retry.memoryControl,
          retry.attachmentIds,
          retry.localEngineId,
        );
      }
    }
    // Seamless paired-device token rotation: when the host replaces both the
    // API client and event source for the same session, close the old source
    // and reconnect with the fresh credentials while preserving transcript and
    // draft composer text.
    if (oldWidget.apiClient != widget.apiClient &&
        oldWidget.eventSource != widget.eventSource &&
        oldWidget.sessionId == widget.sessionId) {
      final oldSource = _eventSource;
      _eventSource = widget.eventSource;
      unawaited(_swapRotatedEventSource(oldSource));
    }
  }

  Future<void> _swapRotatedEventSource(TuringEventSource oldSource) async {
    final priorSub = _subscription;
    _subscription = null;
    if (priorSub != null) {
      unawaited(priorSub.cancel());
    }
    oldSource.close();
    if (!mounted || _initializing || _sessionDeleted) return;
    if (_reconnecting) {
      _pendingReconnectAfterSwap = true;
      return;
    }
    await _reconnectAndResync();
  }

  /// History is seeded BEFORE the subscription opens, never concurrently with
  /// it. `SubscribeSessionEvents` replays the session's persisted events from
  /// the requested sequence and only then goes live, so every `message.delta`
  /// of every earlier turn is re-delivered. Applying those while `listMessages`
  /// is still in flight would render a second copy of the conversation with no
  /// way to tell which bubbles history already covers.
  ///
  /// The load is awaited but never allowed to fail startup on its own:
  /// `listMessages` hits a backend that routinely is not up (gRPC
  /// unavailable, stale token, deadline). Letting that propagate would skip
  /// `connect()` entirely and leave a screen that receives no deltas, no tool
  /// cards and — because the drop notice is raised from the subscription —
  /// no signal at all. Degrade to "no history" instead, and say so. That
  /// holds even when startup has already failed terminally for the unrelated
  /// reason below: a transcript the backend can still serve is better than
  /// none, even though the session can never go live.
  Future<void> _start() async {
    // Snapshot the persisted event boundary before history starts loading.
    // Events committed during that RPC remain above the cursor and replay as
    // live after history is seeded.
    final replayBoundaryLoaded = await _loadReplayWatermark();
    if (!mounted) return;
    if (!replayBoundaryLoaded) {
      // No boundary means [_isHistoricalRunEvent] has nothing to filter
      // replay against, so the subscription must never open (enforced below,
      // after the history attempt this shares with the success path). Raise
      // the visible, TERMINAL failure right now instead of after
      // `_loadInitialMessages`: that unrelated, best-effort read-only load
      // must not hold the notice or the composer's truthful disabled state
      // hostage to however long — or whether ever — it resolves.
      _handleStreamEnded();
      if (!mounted) return;
      setState(() {
        _initializing = false;
        _startupFailed = true;
      });
    }
    try {
      await _loadInitialMessages();
    } catch (_) {
      // The dedup sets stay empty, so replayed deltas may re-render text the
      // server already persisted. A duplicated transcript beats a silent
      // one — true whether or not the watermark above already failed.
      if (mounted) setState(() => _historyLoadFailed = true);
    }
    // Before the subscription opens, so a replayed event cannot race the
    // durable cards it is older than.
    await _loadDelegations();
    await _loadRemoteOperations();
    await _loadPendingElicitations();
    unawaited(_loadVoiceCapabilities());
    if (!mounted || !replayBoundaryLoaded) return;
    if (!_openSubscription()) {
      setState(() {
        _initializing = false;
        _startupFailed = true;
      });
      return;
    }
    // Every condition in [_initializing]'s doc is met: the watermark is
    // fixed, history has settled (loaded or visibly failed) so a send cannot
    // race its own prepend, and the subscription that would carry that
    // send's events is open and was not dead on arrival.
    //
    // Drain whatever the bounded run-state buffer collected during this
    // exact window BEFORE flipping `_initializing` — a snapshot for a run
    // whose message this batch itself loaded reconciles and renders right
    // now; one for a run this screen still has no local row for (or the
    // buffer's own 65th-distinct-run overflow) is deferred to exactly one
    // coalesced resync, requested only once startup itself is done.
    final bufferOverflowed = _runStateLoadBuffer.resyncRequired;
    final buffered = _runStateLoadBuffer.drainAndClear();
    var needsResync = bufferOverflowed;
    setState(() {
      for (final state in buffered) {
        final assistantIndex = _assistantEntryIndexForRun(state.runId);
        final result = _runStateReconciler.reconcile(
          state,
          isLoaded: assistantIndex != null,
        );
        if (result.outcome == RunStateReconciliationOutcome.unloaded) {
          needsResync = true;
          continue;
        }
        if (assistantIndex == null) continue;
        if (result.isAccepted) {
          // By this point `_loadInitialMessages` has already fully seeded
          // `_messages`, so this is exactly the same "reconstructing a row
          // already placed as part of a batch" shape `_ingestMessagePage`
          // handles — the buffered run's own row can sit anywhere in that
          // batch, not only at its current end. `_upsertRunStateCard`
          // itself resolves the correct position: right after every
          // contiguous same-run tool/notice artifact this run already has
          // on screen, which a live tool event delivered during this exact
          // startup window (not buffered — only `RunState` is) can already
          // have created.
          _upsertRunStateCard(
            result.current!,
            _messages[assistantIndex] as _MessageEntry,
          );
        }
      }
      _initializing = false;
    });
    if (needsResync) _requireCoalescedResync();
  }

  /// Opens the live event subscription and reports whether it is actually,
  /// permanently usable — not just whether `listen()` itself returned
  /// without throwing.
  ///
  /// [TuringEventSource] is an interface over an arbitrary `Stream`, and
  /// nothing pinned in this repo proves any particular real implementation's
  /// exact timing — only what `Stream.listen`'s own documented contract
  /// already permits. That contract allows both of the following, and this
  /// method's `try`/`catch` plus the `onDone` closure below exist to turn
  /// each into a handled, visible failure instead of an unhandled Future
  /// rejection (`_start` is fire-and-forget, `unawaited` from `initState`):
  ///  - `connect()` or `listen()` itself can throw SYNCHRONOUSLY rather than
  ///    ever producing a subscription.
  ///  - a source that is already closed can invoke `onDone` SYNCHRONOUSLY,
  ///    within `listen()` itself, before `listen()` has even returned a
  ///    subscription for this method to assign.
  ///
  /// Both are genuinely terminal — nothing further can ever arrive — so this
  /// method returns `false` for either: the throw does so directly from its
  /// `catch` below, and the sync `onDone` does so via `subscriptionClosed`,
  /// read by the final `return` once `listen()` itself has returned. A
  /// synchronous `onError` is deliberately NOT one of them:
  /// `cancelOnError` is false (see the `listen` call below), so an error
  /// never itself ends the stream, and a later event can still arrive on
  /// the very same subscription. `onError` still routes through
  /// [_handleStreamEnded] — the caller must still show the drop notice and
  /// disable the composer — but it must not set `subscriptionClosed`;
  /// [_applyEvent] clears that notice itself once a further event proves
  /// the stream is still alive, which a genuinely closed subscription never
  /// could.
  bool _openSubscription({int lastSequence = 0}) {
    // Local, not a field: only the synchronous window inside this method's
    // own `try` matters here. An `onDone` invoked later, asynchronously,
    // still reaches `_handleStreamEnded` below, but by then this method has
    // already returned and used its result — mutating a field at that point
    // would have no reader left to observe it.
    var subscriptionClosed = false;
    try {
      _subscription = _eventSource
          .connect(
            sessionId: widget.sessionId,
            // Replay approval lifecycle events from the earliest unpruned
            // sequence on initial mount so an unresolved request is
            // reconstructed without hitting a TUR-017 retention replay gap;
            // resume reconnects pass `_lastSeenEventSequence` (clamped to the
            // pruned watermark floor) to avoid duplicate replay.
            lastSequence: lastSequence < _prunedThroughSequence
                ? _prunedThroughSequence
                : lastSequence,
          )
          .listen(
            _applyEvent,
            onError: _handleStreamEnded,
            onDone: () {
              subscriptionClosed = true;
              _handleStreamEnded();
            },
          );
    } catch (error, stackTrace) {
      _handleStreamEnded(error, stackTrace);
      return false;
    }
    return !subscriptionClosed;
  }

  static const _streamEndedNotice =
      'Connection to the session lost. Reopen the session to continue.';

  static const _historyFailedNotice =
      'Earlier messages could not be loaded. This session is live from here on.';

  /// Shown instead of [_historyFailedNotice] when [_startupFailed] or
  /// [_streamEnded] holds: that copy's "This session is live from here on"
  /// claim is false whenever the stream is not CURRENTLY able to deliver,
  /// whether because no subscription will ever exist ([_startupFailed] —
  /// the replay watermark failed to load, or [_openSubscription] itself
  /// could never open one) or because one opened fine but has since gone
  /// dark, recoverably or not ([_streamEnded], set asynchronously by
  /// [_handleStreamEnded] from an `onError`/`onDone` reached after this
  /// banner may already be showing the live copy). Nothing about this
  /// session is "live" in any of those cases.
  static const _historyFailedNoSubscriptionNotice =
      'Earlier messages could not be loaded.';

  static const _loadingNotice = 'Loading session...';

  /// Shown while [_sending] holds — a `sendMessage` RPC for the current
  /// attempt is outstanding. Distinct from [_loadingNotice]: this is a
  /// per-send, transient state on an otherwise ready composer, not the
  /// screen's own startup.
  static const _sendingNotice = 'Sending...';

  /// `GrpcError` codes CONFIRMED — by the backend's own `SendMessage`
  /// handler (orchestrator-go internal/service/chat/service.go) — to occur
  /// only before it ever reaches `EnqueueUserMessage`, never after:
  ///
  ///   * [StatusCode.unauthenticated] — the stream's own auth interceptor
  ///     (internal/auth/interceptor.go, wired via `grpc.StreamInterceptor`
  ///     in internal/app/app.go) rejects the RPC before `SendMessage`'s
  ///     handler body ever runs, unconditionally.
  ///   * [StatusCode.invalidArgument] — every one of the handler's own
  ///     upfront request-validation checks (nil request; empty session_id
  ///     or content; unrecognized content_type, agent_id, or
  ///     model_provider) returns this code, and each precedes
  ///     `EnqueueUserMessage`. No other call site in the handler returns
  ///     it.
  ///   * [StatusCode.notFound] — the session lookup's `mapSessionError`
  ///     translation of `sql.ErrNoRows` ("session not found"); its only
  ///     call site, the `GetSession` check, precedes `EnqueueUserMessage`.
  ///     No other call site in the handler returns it.
  ///   * [StatusCode.alreadyExists] — an idempotency-key conflict is detected
  ///     before the enqueue transaction creates anything for this request.
  ///   * [StatusCode.failedPrecondition] — remote-egress and routing validation
  ///     either finishes before enqueue or rolls its enqueue transaction back.
  ///
  /// Deliberately excludes `StatusCode.canceled` and `StatusCode.internal`:
  /// the very same handler ALSO returns both from several points AFTER
  /// `EnqueueUserMessage`, so either one proves nothing about ordering. See
  /// [_isConfirmedPreEnqueueSendFailure].
  static const _confirmedPreEnqueueSendFailureCodes = {
    StatusCode.unauthenticated,
    StatusCode.invalidArgument,
    StatusCode.notFound,
    StatusCode.alreadyExists,
    StatusCode.failedPrecondition,
  };

  /// Whether [error] — whatever `sendMessage` rejected with, in
  /// [_sendMessage]'s own `catch` — is CONCLUSIVELY proven to have occurred
  /// before the backend's `SendMessage` handler ever reached
  /// `EnqueueUserMessage`, i.e. before the message or its run could exist
  /// server-side at all. Only a `GrpcError` whose `code` is in
  /// [_confirmedPreEnqueueSendFailureCodes] qualifies — see that constant
  /// for the exact allowlist and why each code belongs there.
  ///
  /// Everything else returns `false`, the safe default whenever this proof
  /// cannot be made: any OTHER `GrpcError` code (including
  /// `StatusCode.canceled`/`StatusCode.internal`, which the same handler
  /// also returns from points after `EnqueueUserMessage`, and any code this
  /// classifier does not recognize at all), and every `TuringApiException`
  /// unconditionally — its `code` (`api_client.dart`) is an ad-hoc,
  /// app-defined string with no contractual tie to a gRPC status, so it can
  /// never satisfy this proof, not even the real `code: 'empty_stream'`
  /// case (which only means the stream ended with no `RunQueued` seen, not
  /// that nothing was persisted). `false` here routes to
  /// [MessageSendUnconfirmedCard]; `true` routes to [MessageSendFailureCard]
  /// — see [_sendMessage]'s own `catch`.
  static bool _isConfirmedPreEnqueueSendFailure(Object error) {
    return error is GrpcError &&
        _confirmedPreEnqueueSendFailureCodes.contains(error.code);
  }

  /// Shown when `sendMessage` rejects with anything OTHER than
  /// [_isConfirmedPreEnqueueSendFailure]'s allowlist — see [_sendMessage]'s
  /// `catch`. Deliberately fixed and generic rather than derived from the
  /// thrown error: unlike [_applyRunFailed]/[_applyRunCancelled]'s own
  /// legacy fallback, which resolves only a fixed, safe `RunOutcomeReason`
  /// rather than any payload text, here there is no server-authored payload
  /// to read from at all — the thrown value is a raw
  /// `GrpcError`/[TuringApiException] never meant for display, and may
  /// carry request ids or other diagnostic detail unsafe to echo.
  ///
  /// Deliberately does NOT say "not sent" or "failed": the backend persists
  /// the enqueued message and its run BEFORE attempting to acknowledge it
  /// with a `RunQueued` event on this same stream (`SendMessage`,
  /// orchestrator-go internal/service/chat/service.go), so a rejection here
  /// can happen after the message was already durably accepted — this
  /// client simply never saw the acknowledgement. The honest state is
  /// UNKNOWN, so the copy says so and tells the user how to find out
  /// (check the conversation) rather than asserting a failure that may not
  /// have happened. For the narrow allowlist where the outcome IS known,
  /// see [_messageSendFailedNotice] instead.
  static const _messageSendUnconfirmedNotice =
      "We couldn't confirm whether this message was sent. Check the "
      'conversation before sending it again.';

  /// Shown when `sendMessage` rejects with a status
  /// [_isConfirmedPreEnqueueSendFailure] confirms occurred before
  /// `EnqueueUserMessage` — see [_sendMessage]'s `catch`. Unlike
  /// [_messageSendUnconfirmedNotice], the outcome genuinely IS known here:
  /// the message was never accepted, so this copy may truthfully say so.
  /// Still deliberately fixed and generic rather than derived from the
  /// thrown error, for the same reason as [_messageSendUnconfirmedNotice] —
  /// the value is a raw `GrpcError` never meant for display — and stays
  /// safe and actionable: it never echoes the request's own content,
  /// session id, or any other diagnostic detail, and only suggests a
  /// generic remedy that holds across all three allowlisted codes
  /// (expired/invalid auth, a rejected argument, or a missing session)
  /// rather than naming any one of them specifically.
  static const _messageSendFailedNotice =
      "Your message wasn't sent. Check your session and try again.";

  /// Shown when `approveApproval`/`denyApproval` itself rejects — see
  /// [_approve]/[_deny]'s `catch`. Deliberately fixed and generic for the
  /// same reason as [_messageSendUnconfirmedNotice]: the thrown value is a
  /// raw `GrpcError`/[TuringApiException] never meant for display. Unlike
  /// that notice, this one is framed as a plain failure rather than an
  /// unconfirmed outcome: retrying a decision for the same approval can
  /// never corrupt state or apply a second, contradictory decision. The
  /// backend (orchestrator-go internal/service/approvals/service.go and
  /// internal/repository/approvals.go) guards every decision by the
  /// approval's CURRENT status: repeating the exact same decision on an
  /// approval that is still pending (or already matches, and unexpired) is
  /// a safe no-op, while a conflicting or stale decision — denying one
  /// already approved, or deciding one already expired or consumed — fails
  /// outright instead of silently applying. So a retry is never a
  /// duplicated action the way resending a chat message could be, even
  /// though not every retry is guaranteed to be a silent no-op.
  ///
  /// Exactly one, fixed string, shared by every approval currently in
  /// [_approvalActionFailedApprovalIds] (round 12, finding 2): the banner in
  /// `build()` never varies this copy per id, so two DIFFERENT approvals
  /// failing at once still show this SAME text, just for longer — until
  /// every affected id clears.
  static const _approvalActionFailedNotice =
      'Could not send your decision. Please try again.';

  /// The event stream is the only source of terminal `tool.call.*` events. On
  /// `onDone`, or a subscription that never opened, no further event can ever
  /// arrive on it, so any card still in [ToolCallStatus.running] genuinely can
  /// never resolve. On `onError` that is not guaranteed — `cancelOnError` is
  /// false (see [_openSubscription]), so the stream can keep delivering after
  /// an error — but a card may still never see a real terminal event, so mark
  /// it pessimistically with the same 'connection lost' placeholder; a later
  /// terminal event for that call replaces it via [_applyToolCall] if the
  /// stream recovers. Either way, left alone the card would spin forever and
  /// tell the user a tool is still executing. Already-terminal cards are
  /// untouched.
  ///
  /// Resolving cards is not enough on its own: usually no tool call is in
  /// flight when the stream drops, and [TuringEventSource] never reconnects, so
  /// the screen would go permanently silent with no user-visible signal. Raise
  /// a persistent notice too.
  void _handleStreamEnded([Object? error, StackTrace? stackTrace]) {
    if (!mounted) return;
    if (error != null && DeviceAuthController.isAuthFailure(error)) {
      widget.onAuthFailure?.call();
    }
    for (final entry in _toolEntries.values) {
      final current = entry.state.value;
      if (current.status != ToolCallStatus.running) continue;
      entry.state.value = (
        toolName: current.toolName,
        status: ToolCallStatus.failed,
        error: 'connection lost',
        serverName: current.serverName,
      );
    }
    setState(() => _streamEnded = true);
  }

  /// Payloads arrive as a `Map<String, dynamic>` decoded from a proto Struct,
  /// so a producer bug can put any type behind a contract key. An `as String?`
  /// cast would throw a `TypeError` out of the listener and take the whole
  /// subscription (and therefore every later event) down with it.
  static String? _asString(Object? value) => value is String ? value : null;

  /// Fallback label for a card whose events have not yet carried a usable
  /// `toolName`. Doubles as the "still unresolved" marker so a later event can
  /// heal the card (see [_applyToolCall]).
  static const _placeholderToolName = 'tool';

  /// Reads the already-persisted event page and its authoritative latest
  /// sequence so [_applyToolCall] can tell a replayed event from a live one.
  /// Sequence is exact and free of clock skew; message timestamps are not
  /// usable for this — the backend stamps a turn's rows at enqueue time and
  /// never restamps them, so a finished turn's messages are stamped BEFORE its
  /// own tool events.
  ///
  /// Without this boundary a replayed tool event is indistinguishable from a
  /// live one, so startup must not open the event stream on failure.
  Future<bool> _loadReplayWatermark() async {
    final TuringEventPage page;
    try {
      page = await widget.apiClient.listEvents(sessionId: widget.sessionId);
    } catch (error) {
      if (DeviceAuthController.isAuthFailure(error)) {
        widget.onAuthFailure?.call();
      }
      return false;
    }
    if (!mounted) return false;
    // `latestSequence` covers persisted rows beyond the 500-event response
    // page. Taking the max also keeps alternate API implementations honest.
    // Do NOT advance `_lastSeenEventSequence` here: events up to `watermark`
    // have not yet been delivered by the live stream, and advancing early
    // would skip undelivered `approval.requested` rows if the initial stream
    // drops mid-replay.
    var watermark = page.latestSequence;
    for (final event in page.events) {
      if (event.sequence > watermark) watermark = event.sequence;
    }
    _replayWatermarkSequence = watermark;
    _prunedThroughSequence = page.prunedThroughSequence;
    return true;
  }

  Future<void> _loadInitialMessages() async {
    final page = await widget.apiClient.listMessagePage(
      sessionId: widget.sessionId,
    );
    final messages = page.messages;
    if (!mounted) return;
    if (page.latestEventSequence > _snapshotEventSequence) {
      _snapshotEventSequence = page.latestEventSequence;
    }
    if (messages.isEmpty) return;
    setState(() {
      _ingestMessagePage(
        messages,
        isInitialLoad: true,
        snapshotEventSequence: page.latestEventSequence,
      );
      _oldestHistoryMessageId = messages.first.messageId;
      _hasMoreHistory = messages.length >= _historyPageLimit;
    });
    _scrollToBottom();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted || !_hasMoreHistory || !_scrollController.hasClients) return;
      if (_scrollController.position.maxScrollExtent <= 12 &&
          !_showLoadEarlierBar) {
        setState(() => _showLoadEarlierBar = true);
      }
    });
  }

  Future<void> _loadEarlierMessages() async {
    final beforeId = _oldestHistoryMessageId;
    if (!_hasMoreHistory || _loadingEarlierMessages || beforeId == null) return;
    final anchorEntry = _messages.firstOrNull;
    final hasScroll = _scrollController.hasClients;
    setState(() => _loadingEarlierMessages = true);
    try {
      final page = await widget.apiClient.listMessagePage(
        sessionId: widget.sessionId,
        limit: _historyPageLimit,
        before: beforeId,
      );
      final older = page.messages;
      if (!mounted) return;
      final stillAtTop =
          hasScroll &&
          _scrollController.hasClients &&
          _scrollController.position.pixels <= 48;
      final prepended = older.isNotEmpty;
      setState(() {
        if (!prepended) {
          _hasMoreHistory = false;
          _showLoadEarlierBar = false;
        } else {
          // Do not advance the session-wide live snapshot watermark from an
          // older page: a live turn at the bottom may have committed newer
          // events after startup that are not part of this older window.
          _ingestMessagePage(
            older,
            isInitialLoad: true,
            adoptPendingSends: false,
            snapshotEventSequence: 0,
          );
          final nextOldest = older.first.messageId;
          _hasMoreHistory =
              older.length >= _historyPageLimit && nextOldest != beforeId;
          _oldestHistoryMessageId = nextOldest;
          _showLoadEarlierBar = false;
        }
      });
      if (prepended && stillAtTop && anchorEntry != null) {
        _anchorToEntryAfterPrepend(anchorEntry);
      }
    } on Exception {
      if (!mounted) return;
      ScaffoldMessenger.maybeOf(context)?.showSnackBar(
        const SnackBar(content: Text('Could not load earlier messages.')),
      );
    } finally {
      if (mounted) setState(() => _loadingEarlierMessages = false);
    }
  }

  /// Keeps [anchorEntry] pinned at the top of the viewport after prepending an
  /// older page whose rows may have uneven heights, when the reader stayed at
  /// the top while loading. Steps forward until [anchorEntry] mounts or the
  /// scroll extent ends, then snaps its RenderBox to `alignment: 0.0`.
  void _anchorToEntryAfterPrepend(
    _ChatEntry anchorEntry, {
    int remainingSteps = 500,
  }) {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted || !_scrollController.hasClients) return;
      final ctx = GlobalObjectKey(anchorEntry).currentContext;
      if (ctx != null && ctx.mounted) {
        unawaited(
          Scrollable.ensureVisible(
            ctx,
            alignment: 0.0,
            duration: Duration.zero,
          ),
        );
        return;
      }
      if (remainingSteps <= 0) return;
      final pos = _scrollController.position;
      final step = pos.viewportDimension > 0
          ? pos.viewportDimension * 0.85
          : 300.0;
      final next = (pos.pixels + step).clamp(0.0, pos.maxScrollExtent);
      if (next <= pos.pixels) return;
      _scrollController.jumpTo(next);
      _anchorToEntryAfterPrepend(
        anchorEntry,
        remainingSteps: remainingSteps - 1,
      );
    });
  }

  KeyEventResult _handleComposerKey(FocusNode node, KeyEvent event) {
    if (event is! KeyDownEvent && event is! KeyRepeatEvent) {
      return KeyEventResult.ignored;
    }
    final isEnter =
        event.logicalKey == LogicalKeyboardKey.enter ||
        event.logicalKey == LogicalKeyboardKey.numpadEnter;
    if (!isEnter) return KeyEventResult.ignored;
    // Never steal Enter while an IME composition (e.g. CJK/accented input)
    // is active.
    final composing = _controller.value.composing;
    if (composing.isValid && !composing.isCollapsed) {
      return KeyEventResult.ignored;
    }
    final keyboard = HardwareKeyboard.instance;
    if (keyboard.isShiftPressed ||
        keyboard.isMetaPressed ||
        keyboard.isControlPressed ||
        keyboard.isAltPressed) {
      return KeyEventResult.ignored;
    }
    if (event is KeyDownEvent) {
      unawaited(_sendMessage());
    }
    return KeyEventResult.handled;
  }

  void _applyStarterPrompt(String prompt) {
    if (_composerDisabled || _controller.text.trim().isNotEmpty) return;
    _controller
      ..text = prompt
      ..selection = TextSelection.collapsed(offset: prompt.length);
    _composerFocusNode.requestFocus();
  }

  void _refocusComposerIfCurrent() {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted || _composerDisabled) return;
      final isCurrent = ModalRoute.of(context)?.isCurrent ?? true;
      if (isCurrent) {
        _composerFocusNode.requestFocus();
      }
    });
  }

  /// Applies one page of message rows — either the very first history load
  /// ([isInitialLoad] true, prepended above any live entries as one block)
  /// or a later coalesced newest-page resync ([isInitialLoad] false,
  /// appended) — as a single unit: every row's message ID is deduplicated
  /// against what is already on screen, and every row's own [RunState] (if
  /// any) is independently reconciled and rendered beside that row.
  ///
  /// Must be called from inside a `setState`.
  void _ingestMessagePage(
    List<Message> messages, {
    required bool isInitialLoad,
    bool adoptPendingSends = true,
    int snapshotEventSequence = 0,
  }) {
    if (messages.isEmpty) return;
    if (snapshotEventSequence > _snapshotEventSequence) {
      _snapshotEventSequence = snapshotEventSequence;
    }
    if (adoptPendingSends) {
      _adoptPersistedUserMessageIdentities(messages);
    }
    final alreadyLoadedMessageIds = _messages
        .whereType<_MessageEntry>()
        .map((entry) => entry.messageId)
        .toSet();
    final loadedRunIds = {
      ..._messages
          .whereType<_MessageEntry>()
          .where((entry) => !entry.isUser && entry.runId != null)
          .map((entry) => entry.runId!),
      ...messages
          .where(
            (message) => message.role == 'assistant' && message.runId != null,
          )
          .map((message) => message.runId!),
    };
    final pageResults = reconcilePage(
      _runStateReconciler,
      messages.map(
        (message) => MessagePageEntry(
          messageId: message.messageId,
          runState: message.runState,
        ),
      ),
      alreadyLoadedMessageIds,
      loadedRunIds: loadedRunIds,
    );
    final prepend = <_ChatEntry>[];
    final pendingNoResponse = <_MessageEntry>[];
    for (var i = 0; i < messages.length; i++) {
      final message = messages[i];
      final pageResult = pageResults[i];
      if (pageResult.isDuplicateMessage) {
        final existingEntries = _messageEntries(message.messageId);
        final existing = existingEntries.first;
        if (message.role == 'assistant' && message.runId != null) {
          for (final entry in existingEntries) {
            entry.runId ??= message.runId;
          }
        }
        final stateOutcome = pageResult.stateResult?.outcome;
        final canApplyPersistedContent =
            stateOutcome != RunStateReconciliationOutcome.stale &&
            stateOutcome != RunStateReconciliationOutcome.inconsistent;
        if (!existing.isUser &&
            canApplyPersistedContent &&
            message.transcriptItems.isNotEmpty) {
          final runId = message.runId;
          final pageWatermark = _transcriptSnapshotWatermark(
            message,
            snapshotEventSequence: snapshotEventSequence,
          );
          final liveSeq = runId == null
              ? 0
              : (_highestLiveEventSequenceByRun[runId] ?? 0);
          if (pageWatermark >= liveSeq) {
            _replaceRunTranscriptBlock(
              message,
              snapshotEventSequence: snapshotEventSequence,
            );
          }
        } else if (!existing.isUser && canApplyPersistedContent) {
          // Legacy / plain-text resync path when no durable transcriptItems
          // projection is attached.
          if (hasDisplayableContent(message.content)) {
            existing.content.value = message.content;
            for (final trailing in existingEntries.skip(1)) {
              trailing.content.value = '';
            }
          } else if (!existingEntries.any(
            (entry) => hasDisplayableContent(entry.content.value),
          )) {
            existing.content.value = message.content;
          }
          if (hasDisplayableContent(message.content)) {
            final noResponseCard = _noResponseEntries.remove(message.messageId);
            if (noResponseCard != null) {
              _messages.remove(noResponseCard);
              noResponseCard.dispose();
            }
            _assistantEntries.remove(message.messageId);
            _completedHistoryMessageIds.add(message.messageId);
            final runId = message.runId;
            if (message.role == 'assistant' && runId != null) {
              _completedHistoryRunIds.add(runId);
            }
          }
        }
        final runId = message.runId;
        if (runId != null && pageResult.stateResult?.isAccepted != true) {
          final state = _runStateReconciler.stateFor(runId);
          if (state != null) {
            _syncRunStateCardPresenceForContent(state);
          }
        }
        continue;
      }
      if (message.role == 'assistant' && message.transcriptItems.isNotEmpty) {
        final firstLiveIndex = _firstAssistantTranscriptIndex(
          message.messageId,
          message.runId,
        );
        if (!isInitialLoad && firstLiveIndex != null) {
          final runId = message.runId;
          final pageWatermark = _transcriptSnapshotWatermark(
            message,
            snapshotEventSequence: snapshotEventSequence,
          );
          final liveSeq = runId == null
              ? 0
              : (_highestLiveEventSequenceByRun[runId] ?? 0);
          if (pageWatermark >= liveSeq) {
            _replaceRunTranscriptBlock(
              message,
              snapshotEventSequence: snapshotEventSequence,
            );
          } else {
            // Live events have already advanced past this resync snapshot:
            // anchor the durable message ID ahead of the run's live entries
            // without duplicating or clobbering newer live items.
            if (runId != null && pageWatermark > 0) {
              final prior = _transcriptWatermarkByRun[runId] ?? 0;
              if (pageWatermark > prior) {
                _transcriptWatermarkByRun[runId] = pageWatermark;
              }
            }
            _messages.insert(
              firstLiveIndex,
              _MessageEntry.assistant(
                messageId: message.messageId,
                content: '',
                runId: runId,
              ),
            );
          }
          continue;
        }
        final built = _buildEntriesForTranscript(
          message,
          snapshotEventSequence: snapshotEventSequence,
        );
        if (isInitialLoad) {
          prepend.addAll(built);
        } else if (_historyLoadFailed) {
          _insertRecoveredHistoryEntries(built, messages, i);
        } else {
          _messages.addAll(built);
        }
        continue;
      }
      final entry = _MessageEntry.fromMessage(message);
      if (isInitialLoad) {
        prepend.add(entry);
      } else if (_historyLoadFailed || message.role == 'system') {
        // A row the orchestrator writes itself — a team's results, a notice
        // that tasks were stopped — can reach this screen by resync after a
        // live row that follows it, so it takes its place in the page order.
        _insertRecoveredHistoryEntry(entry, messages, i);
      } else {
        _messages.add(entry);
      }
      if (!entry.isUser && !hasDisplayableContent(message.content)) {
        // An assistant row with no content is a turn that is still
        // streaming: the row is inserted empty when the job is created.
        // Adopt it as the live bubble so replayed and live deltas land IN
        // it rather than opening a duplicate bubble underneath.
        _assistantEntries[message.messageId] = entry;
        if (message.runState == null) {
          // No canonical state at all for this empty row: this app cannot
          // tell running from abandoned from anything else, so it must not
          // guess. Show the neutral, terminal-only legacy fallback instead
          // of silence — cleared the moment real content actually arrives
          // (see `_applyMessageDelta`).
          pendingNoResponse.add(entry);
        }
      } else {
        _completedHistoryMessageIds.add(message.messageId);
        final runId = message.runId;
        if (message.role == 'assistant' && runId != null) {
          _completedHistoryRunIds.add(runId);
        }
      }
    }
    // Seed history non-destructively: prepend it above any live entries. A
    // destructive clear+addAll here would leak their notifiers and orphan
    // the correlation maps (`_toolEntries` / `_assistantEntries`) so later
    // terminal events would mutate cards no widget listens to.
    if (prepend.isNotEmpty) _messages.insertAll(0, prepend);
    for (final entry in pendingNoResponse) {
      final card = _NoResponseCardEntry();
      _noResponseEntries[entry.messageId] = card;
      _messages.insert(_messages.indexOf(entry) + 1, card);
    }
    for (final result in pageResults) {
      final stateResult = result.stateResult;
      if (stateResult == null || !stateResult.isAccepted) continue;
      final state = stateResult.current!;
      final assistantIndex = _assistantEntryIndexForRun(state.runId);
      if (assistantIndex == null) continue;
      _upsertRunStateCard(state, _messages[assistantIndex] as _MessageEntry);
    }
    _placeDelegations();
    _placeRemoteOperations();
  }

  static String _toolEntryKey(String? runId, String toolCallId) =>
      (runId == null || runId.isEmpty) ? toolCallId : '$runId:$toolCallId';

  static int _transcriptSnapshotWatermark(
    Message message, {
    required int snapshotEventSequence,
  }) {
    var watermark = max(snapshotEventSequence, message.eventSequence);
    for (final item in message.transcriptItems) {
      if (item.eventSequence > watermark) watermark = item.eventSequence;
      if (item.lastEventSequence > watermark) {
        watermark = item.lastEventSequence;
      }
    }
    return watermark;
  }

  /// Materializes the durable interleaved timeline entries for one correlated
  /// assistant message carrying [Message.transcriptItems] (EVT-001).
  ///
  /// Must be called from inside a `setState`.
  List<_ChatEntry> _buildEntriesForTranscript(
    Message message, {
    required int snapshotEventSequence,
  }) {
    final runId = message.runId;
    final runWatermark = _transcriptSnapshotWatermark(
      message,
      snapshotEventSequence: snapshotEventSequence,
    );
    if (runId != null && runWatermark > 0) {
      final prior = _transcriptWatermarkByRun[runId] ?? 0;
      if (runWatermark > prior) {
        _transcriptWatermarkByRun[runId] = runWatermark;
      }
    }
    final reconciledState = runId == null
        ? message.runState
        : (_runStateReconciler.stateFor(runId) ?? message.runState);
    final isTerminal = reconciledState?.isTerminal ?? false;

    final entries = <_ChatEntry>[];
    final hasAnyText = message.transcriptItems.any(
      (item) => item.kind == TranscriptItemKind.text,
    );
    if (!hasAnyText) {
      entries.add(
        _MessageEntry.assistant(
          messageId: message.messageId,
          content: '',
          runId: runId,
        ),
      );
    }
    _MessageEntry? trailingTextEntry;

    for (final item in message.transcriptItems) {
      switch (item.kind) {
        case TranscriptItemKind.text:
          final textEntry = _MessageEntry.assistant(
            messageId: message.messageId,
            content: item.text,
            runId: runId,
          );
          entries.add(textEntry);
          trailingTextEntry = textEntry;
        case TranscriptItemKind.toolCall:
          if (item.toolCallId.isEmpty) continue;
          trailingTextEntry = null;
          final key = _toolEntryKey(runId, item.toolCallId);
          final toolEntry = _ToolCallEntry(
            toolCallId: item.toolCallId,
            runId: runId,
            toolName: item.toolName.isEmpty
                ? _placeholderToolName
                : item.toolName,
            serverName: item.serverName.isEmpty ? null : item.serverName,
            status: _toolStatusFromTranscript(item.toolStatus),
          );
          _toolEntries[key] = toolEntry;
          entries.add(toolEntry);
        case TranscriptItemKind.runNotice:
          trailingTextEntry = null;
          final category = _runStepNoticeCategoryFromName(item.noticeCategory);
          final _RunNoticeEntry noticeEntry;
          if (category != null) {
            final validAttempts =
                item.noticeAttempt >= 1 &&
                item.noticeMaxAttempts >= 1 &&
                item.noticeMaxAttempts <= maxRunStepNoticeAttempts &&
                item.noticeAttempt <= item.noticeMaxAttempts;
            noticeEntry = validAttempts
                ? _RunNoticeEntry.localized(
                    category: category,
                    attempt: item.noticeAttempt,
                    maxAttempts: item.noticeMaxAttempts,
                    runId: runId,
                  )
                : _RunNoticeEntry.freeform(
                    _runStepFallbackNotice,
                    runId: runId,
                  );
          } else {
            final note = item.noticeNote.trim();
            noticeEntry = _RunNoticeEntry.freeform(
              note.isEmpty ? _runStepFallbackNotice : note,
              runId: runId,
            );
          }
          entries.add(noticeEntry);
        case TranscriptItemKind.approval:
          if (item.approvalId.isEmpty) continue;
          final seq = max(item.eventSequence, item.lastEventSequence);
          final priorSeq = _seenApprovalSequences[item.approvalId] ?? 0;
          if (seq > priorSeq) {
            _seenApprovalSequences[item.approvalId] = seq;
          }
          final toolName = item.approvalToolName.isEmpty
              ? (_knownApprovalToolNames[item.approvalId] ??
                    _placeholderToolName)
              : item.approvalToolName;
          _knownApprovalToolNames[item.approvalId] = toolName;
          if (item.approvalStatus == TranscriptApprovalStatus.pending) {
            if (!isTerminal && !_isApprovalPending(item.approvalId)) {
              _approvals.add(
                _PendingApproval(
                  approvalId: item.approvalId,
                  toolName: toolName,
                  runId: runId,
                  sessionId: widget.sessionId,
                ),
              );
            }
          } else if (item.approvalStatus != TranscriptApprovalStatus.unknown) {
            trailingTextEntry = null;
            _approvals.removeWhere((a) => a.approvalId == item.approvalId);
            final outcomeEntry = _ApprovalOutcomeEntry(
              approvalId: item.approvalId,
              runId: runId,
              toolName: toolName,
              status: item.approvalStatus,
            );
            _approvalOutcomeEntries[item.approvalId] = outcomeEntry;
            entries.add(outcomeEntry);
          }
        case TranscriptItemKind.unknown:
          continue;
      }
    }

    final staleNoResponse = _noResponseEntries.remove(message.messageId);
    if (staleNoResponse != null) {
      _messages.remove(staleNoResponse);
      staleNoResponse.dispose();
    }

    if (isTerminal) {
      _assistantEntries.remove(message.messageId);
      _completedHistoryMessageIds.add(message.messageId);
      if (runId != null) {
        _completedHistoryRunIds.add(runId);
      }
    } else if (trailingTextEntry != null) {
      _assistantEntries[message.messageId] = trailingTextEntry;
    } else if (entries.length == 1 &&
        entries.first is _MessageEntry &&
        !hasDisplayableContent((entries.first as _MessageEntry).content.value)) {
      _assistantEntries[message.messageId] = entries.first as _MessageEntry;
    } else {
      _assistantEntries.remove(message.messageId);
    }
    return entries;
  }

  static bool _belongsToAssistantTranscript(
    _ChatEntry entry,
    String messageId,
    String? runId,
  ) {
    if (entry is _MessageEntry && !entry.isUser) {
      if (entry.messageId == messageId) return true;
      if (runId != null && runId.isNotEmpty && entry.runId == runId) {
        return true;
      }
    }
    if (runId != null && runId.isNotEmpty) {
      if (entry is _ToolCallEntry && entry.runId == runId) return true;
      if (entry is _RunNoticeEntry && entry.runId == runId) return true;
      if (entry is _ApprovalOutcomeEntry && entry.runId == runId) return true;
    }
    return false;
  }

  int? _firstAssistantTranscriptIndex(String messageId, String? runId) {
    for (var i = 0; i < _messages.length; i++) {
      if (_belongsToAssistantTranscript(_messages[i], messageId, runId)) {
        return i;
      }
    }
    return null;
  }

  /// Replaces an assistant turn's existing timeline entries — including any
  /// leading tool card, egress notice, or resolved approval preceding its
  /// first text segment — with a newer durable transcript projection from a
  /// coalesced resync, inserting the rebuilt block at the lowest removed index.
  ///
  /// Must be called from inside a `setState`.
  void _replaceRunTranscriptBlock(
    Message message, {
    required int snapshotEventSequence,
  }) {
    final runId = message.runId;
    int? insertAt;
    final removed = <_ChatEntry>[];
    for (var i = 0; i < _messages.length; i++) {
      final entry = _messages[i];
      if (_belongsToAssistantTranscript(entry, message.messageId, runId)) {
        insertAt ??= i;
        removed.add(entry);
      }
    }
    if (insertAt == null) return;
    _messages.removeWhere(
      (entry) => _belongsToAssistantTranscript(entry, message.messageId, runId),
    );
    _assistantEntries.remove(message.messageId);
    for (final entry in removed) {
      if (entry is _ToolCallEntry) {
        final key = _toolEntryKey(entry.runId, entry.toolCallId);
        if (identical(_toolEntries[key], entry)) {
          _toolEntries.remove(key);
        }
      } else if (entry is _ApprovalOutcomeEntry) {
        if (identical(_approvalOutcomeEntries[entry.approvalId], entry)) {
          _approvalOutcomeEntries.remove(entry.approvalId);
        }
      }
      entry.dispose();
    }
    final rebuilt = _buildEntriesForTranscript(
      message,
      snapshotEventSequence: snapshotEventSequence,
    );
    _messages.insertAll(insertAt, rebuilt);
  }

  static ToolCallStatus _toolStatusFromTranscript(TranscriptToolStatus status) {
    switch (status) {
      case TranscriptToolStatus.running:
        return ToolCallStatus.running;
      case TranscriptToolStatus.completed:
        return ToolCallStatus.completed;
      case TranscriptToolStatus.denied:
        return ToolCallStatus.denied;
      case TranscriptToolStatus.failed:
      case TranscriptToolStatus.unknown:
        return ToolCallStatus.failed;
    }
  }

  void _insertRecoveredHistoryEntries(
    List<_ChatEntry> entries,
    List<Message> page,
    int pageIndex,
  ) {
    for (var i = pageIndex + 1; i < page.length; i++) {
      final nextIndex = _messageEntryIndex(page[i].messageId);
      if (nextIndex != null) {
        _messages.insertAll(nextIndex, entries);
        return;
      }
    }
    _messages.addAll(entries);
  }

  /// Inserts one newly recovered row according to the durable page order
  /// without replacing live rows, send attempts, tool cards, or state truth.
  ///
  /// The next page row that is already present is a stable insertion anchor.
  /// If none exists, this row belongs after everything currently visible.
  void _insertRecoveredHistoryEntry(
    _MessageEntry entry,
    List<Message> page,
    int pageIndex,
  ) {
    for (var i = pageIndex + 1; i < page.length; i++) {
      final nextIndex = _messageEntryIndex(page[i].messageId);
      if (nextIndex != null) {
        _messages.insert(nextIndex, entry);
        return;
      }
    }
    _messages.add(entry);
  }

  /// Replaces a pending optimistic user's local identity with the durable
  /// message/run identity returned by a newest-page resync.
  ///
  /// A queued run-state event can reach the session subscription before the
  /// independent SendMessage RPC future resolves. That event has no loaded
  /// assistant row yet, so it correctly triggers a resync. The page's user
  /// row is the durable form of the optimistic bubble already on screen; it
  /// must adopt that bubble rather than render a second copy.
  void _adoptPersistedUserMessageIdentities(List<Message> messages) {
    final runIdByUserMessageId = <String, String>{};
    for (final message in messages) {
      final state = message.runState;
      if (state != null && state.userMessageId.isNotEmpty) {
        runIdByUserMessageId[state.userMessageId] = state.runId;
      }
    }
    for (final message in messages) {
      final runId = runIdByUserMessageId[message.messageId];
      if (message.role != 'user' ||
          runId == null ||
          _messageEntryIndex(message.messageId) != null) {
        continue;
      }
      final candidates = _messages.whereType<_MessageEntry>().where(
        (entry) =>
            entry.isUser &&
            entry.canAdoptPersistedIdentity &&
            entry.content.value == message.content &&
            (entry.runId == null || entry.runId == runId),
      );
      _MessageEntry? candidate;
      for (final entry in candidates) {
        if (entry.runId == runId) {
          candidate = entry;
          break;
        }
        candidate ??= entry;
      }
      if (candidate == null) continue;
      candidate.messageId = message.messageId;
      candidate.runId = runId;
      candidate.canAdoptPersistedIdentity = false;
      candidate.hasAdoptedPersistedIdentity = true;
      // Adopting a durable row disproves this attempt's unconfirmed-send
      // warning even if the user has since edited the retry draft (which
      // independently clears `_retryableSend`).
      _removeSendOutcomeAfter(candidate);
      final retry = _retryableSend;
      if (retry != null && identical(retry.attempt, candidate)) {
        // The page has now supplied the durable identity/correlation that the
        // rejected RPC could not confirm. The warning and retry draft are
        // stale; keep only the one adopted timeline bubble.
        _retryableSend = null;
        if (_controller.text.trim() == retry.content) _controller.clear();
      }
    }
  }

  /// Handles a [RunState] snapshot from a live or replayed event —
  /// reconciled at the very top of [_applyEvent], before its type-specific
  /// switch. During the narrow startup window before [_initializing]
  /// settles, snapshots are held in [_runStateLoadBuffer] instead of acted
  /// on immediately (see [_start]'s drain).
  void _handleIncomingRunState(RunState incoming) {
    if (_initializing) {
      _runStateLoadBuffer.offer(incoming);
      return;
    }
    final assistantIndex = _assistantEntryIndexForRun(incoming.runId);
    final result = _runStateReconciler.reconcile(
      incoming,
      isLoaded: assistantIndex != null,
    );
    if (result.outcome == RunStateReconciliationOutcome.unloaded) {
      // No local row for this run at all: reconciling it now would let the
      // reconciler accept a state this screen can never actually SHOW,
      // silently desynchronizing it from what is on screen. Discard the
      // event and ask for exactly one coalesced resync instead — the next
      // newest-page load either brings this run's row along (and its
      // state reconciles normally then) or still doesn't, in which case
      // nothing was lost by not guessing here.
      _requireCoalescedResync();
      return;
    }
    if (assistantIndex == null) return;
    if (!result.isAccepted) return;
    _upsertRunStateCard(
      result.current!,
      _messages[assistantIndex] as _MessageEntry,
    );
  }

  /// Requests exactly one coalesced newest-page reload if none is already
  /// scheduled or in flight — see [_resyncScheduled]'s own doc.
  void _requireCoalescedResync() {
    if (_resyncScheduled) {
      _resyncPending = true;
      return;
    }
    _resyncScheduled = true;
    unawaited(_runCoalescedResync());
  }

  Future<void> _runCoalescedResync() async {
    try {
      do {
        _resyncPending = false;
        await _reloadNewestPage();
      } while (mounted && _resyncPending);
    } finally {
      _resyncScheduled = false;
      _resyncPending = false;
    }
  }

  /// Best-effort: reuses the same `listMessages` call [_loadInitialMessages]
  /// makes for its own first load, rather than adding a second pagination
  /// mechanism. A failure here is silent and non-fatal — nothing was ever
  /// promised to the user for a run this screen could not otherwise show,
  /// so the composer/notice state this screen already has is untouched;
  /// a later resync attempt (or a live event that DOES have a local row)
  /// can still succeed independently.
  Future<void> _reloadNewestPage() async {
    final MessagePage page;
    try {
      page = await widget.apiClient.listMessagePage(
        sessionId: widget.sessionId,
      );
    } catch (_) {
      return;
    }
    if (!mounted) return;
    final messages = page.messages;
    // An empty successful response cannot prove that the failed initial
    // projection was empty. Keep replayed content and the warning intact.
    if (messages.isEmpty) return;
    setState(() {
      _ingestMessagePage(
        messages,
        isInitialLoad: false,
        snapshotEventSequence: page.latestEventSequence,
      );
      _historyLoadFailed = false;
      if (_oldestHistoryMessageId == null) {
        _oldestHistoryMessageId = messages.first.messageId;
        _hasMoreHistory = messages.length >= _historyPageLimit;
      }
    });
    _scrollToBottom();
  }

  /// The index of the [_MessageEntry] for [messageId], or null if no such
  /// row is currently on screen.
  int? _messageEntryIndex(String messageId) {
    for (var i = 0; i < _messages.length; i++) {
      final entry = _messages[i];
      if (entry is _MessageEntry && entry.messageId == messageId) return i;
    }
    return null;
  }

  List<_MessageEntry> _messageEntries(String messageId) => _messages
      .whereType<_MessageEntry>()
      .where((entry) => entry.messageId == messageId)
      .toList(growable: false);

  /// The index of the ASSISTANT [_MessageEntry] belonging to [runId], or
  /// null if this screen has no local row for that run at all. This is the
  /// one place a run-state card's position, and its very eligibility to be
  /// rendered at all, is decided — never beside a user bubble, and never
  /// detached with no row at all.
  int? _assistantEntryIndexForRun(String runId) {
    for (var i = _messages.length - 1; i >= 0; i--) {
      final entry = _messages[i];
      if (entry is _MessageEntry && !entry.isUser && entry.runId == runId) {
        return i;
      }
    }
    return null;
  }

  /// Whether [state] should show its own adjacent card right now, per the
  /// design's timeline-rendering matrix:
  ///
  ///  - failed/cancelled: always — the matching card renders regardless of
  ///    whether displayable content also survived (the bubble itself
  ///    already renders or not, independently, via [_MessageBubble]'s own
  ///    empty-content guard);
  ///  - completed: when canonical content does not exist, or while content
  ///    that canonically exists has not reached this screen yet;
  ///  - queued/running/waiting approval/recovering/unspecified/unknown:
  ///    only while [liveHasContent] is false — computed from what this
  ///    screen can currently see in the row itself, since a nonterminal
  ///    `RunState` carries no completed-message content of its own to
  ///    trust either way.
  bool _wantsAdjacentCard(RunState state, {required bool liveHasContent}) {
    switch (state.lifecycle) {
      case RunLifecycle.failed:
      case RunLifecycle.cancelled:
        return true;
      case RunLifecycle.completed:
        return !state.hasDisplayableContent || !liveHasContent;
      case RunLifecycle.queued:
      case RunLifecycle.running:
      case RunLifecycle.waitingApproval:
      case RunLifecycle.recovering:
      case RunLifecycle.unspecified:
      case RunLifecycle.unknown:
        return !liveHasContent;
    }
  }

  /// Creates, updates, or removes [state.runId]'s ONE adjacent
  /// [_RunStateCardEntry] beside [assistantEntry] — never a second one, and
  /// never a detached one. An update to an already-present card removes and
  /// reinserts that same entry at [_runStateCardInsertionIndex], which
  /// always follows the contiguous same-run tool/notice artifacts
  /// immediately following [assistantEntry] — the run's anchor row. Those
  /// artifacts are live-only: [_isHistoricalRunEvent] suppresses a tool
  /// call or notice replayed from history before it ever renders, so
  /// nothing beneath the anchor is ever a replayed artifact. The run-state
  /// update that reaches THIS method, by contrast, may be live, replayed,
  /// page-loaded, or startup-buffer-drained alike, so the card never lands
  /// immediately beside the assistant row while a same-run artifact this
  /// screen already rendered (typically live, before the reconciled state
  /// itself arrived) sits below it. The presence-sync callers of
  /// [_syncRunStateCardPresenceForContent] — the duplicate-row page path
  /// and the live `message.delta` path alike — reach this method only when
  /// a run's card-wanted presence itself flips, so either one can only
  /// CREATE a card that did not exist or REMOVE one that no longer wants to
  /// exist — never reinsert an already-present card purely to reposition
  /// it. This method itself never crosses into a later turn
  /// merely because its own state update arrived late — insertion only ever
  /// walks over contiguous same-run tool/notice entries and stops at any
  /// other entry, including one belonging to a different run or turn, not
  /// merely the first different-run entry.
  ///
  /// Must be called from inside a `setState`.
  void _upsertRunStateCard(RunState state, _MessageEntry assistantEntry) {
    final cancellation = _runCancellations[state.runId];
    if (cancellation != null) {
      cancellation.updateState(state);
    } else if (!state.isTerminal ||
        state.lifecycle == RunLifecycle.cancelled) {
      _runCancellations[state.runId] = RunCancellationController(
        api: widget.apiClient,
        sessionId: widget.sessionId,
        state: state,
        onRunState: (incoming) {
          if (!mounted || _sessionDeleted) return;
          setState(() => _handleIncomingRunState(incoming));
        },
      );
    }
    if (state.isTerminal) {
      _approvals.removeWhere((approval) {
        if (approval.runId != state.runId) return false;
        _approvalsInFlight.remove(approval.approvalId);
        _approvalReviewVersions.remove(approval.approvalId);
        _clearApprovalActionFailureFor(approval.approvalId);
        return true;
      });
    }
    // A genuine, reconciled `RunState` is now known for this exact row —
    // any neutral "no response recorded" fallback beside it (rendered
    // because the row was originally loaded with no `RunState` at all; see
    // `_ingestMessagePage`) would now misstate what this app actually
    // knows, whether or not the reconciled state itself wants its own
    // adjacent card below.
    final staleNoResponseCard = _noResponseEntries.remove(
      assistantEntry.messageId,
    );
    if (staleNoResponseCard != null) {
      _messages.remove(staleNoResponseCard);
      staleNoResponseCard.dispose();
    }
    final liveHasContent = _runHasDisplayableContent(state.runId);
    final wantsCard = _wantsAdjacentCard(state, liveHasContent: liveHasContent);
    final responseContentUnavailable =
        state.lifecycle == RunLifecycle.completed &&
        state.hasDisplayableContent &&
        !liveHasContent;
    if (responseContentUnavailable) {
      // The terminal state promises durable answer bytes this screen does not
      // have. Keep a truthful temporary completion card and coalesce a newest-
      // page reload rather than collapsing the turn to unexplained blankness.
      _requireCoalescedResync();
    }
    final existing = _runStateEntries[state.runId];
    if (!wantsCard) {
      if (existing != null) {
        _messages.remove(existing);
        _runStateEntries.remove(state.runId);
        existing.dispose();
      }
      return;
    }
    if (existing != null) {
      // Updated in place: the same one card tracks this run's state for as
      // long as it wants one, rather than a new card being created per
      // update.
      existing.state.value = state;
      existing.responseContentUnavailable = responseContentUnavailable;
      _messages.remove(existing);
      _messages.insert(
        _runStateCardInsertionIndex(state.runId, assistantEntry),
        existing,
      );
      return;
    }
    final entry = _RunStateCardEntry(
      state,
      responseContentUnavailable: responseContentUnavailable,
    );
    _runStateEntries[state.runId] = entry;
    _messages.insert(
      _runStateCardInsertionIndex(state.runId, assistantEntry),
      entry,
    );
  }

  /// The index right after every contiguous tool/notice artifact [runId]
  /// already has directly beneath [assistantEntry] — or immediately beneath
  /// [assistantEntry] itself if it has none. Stops at the first entry that
  /// does not belong to [runId] (including one belonging to a different
  /// run), so a run's own card can never leap past a later, unrelated
  /// turn's artifact.
  int _runStateCardInsertionIndex(String runId, _MessageEntry assistantEntry) {
    var index = _messages.indexOf(assistantEntry) + 1;
    while (index < _messages.length) {
      final entry = _messages[index];
      final belongsToRun =
          entry is _ToolCallEntry && entry.runId == runId ||
          entry is _RunNoticeEntry && entry.runId == runId ||
          entry is _ApprovalOutcomeEntry && entry.runId == runId;
      if (!belongsToRun) break;
      index++;
    }
    return index;
  }

  /// Insertion index for a new live entry belonging to [runId]: placed at the
  /// end of [runId]'s contiguous block (above its RunStateCard and above any
  /// queued later turn), or appended when no anchor row exists yet.
  int _runInsertionIndex(String? runId) {
    if (runId == null || runId.isEmpty) return _messages.length;
    final anchorIndex = _assistantEntryIndexForRun(runId);
    if (anchorIndex == null) return _messages.length;
    return _runStateCardInsertionIndex(
      runId,
      _messages[anchorIndex] as _MessageEntry,
    );
  }

  void _recordLiveRunEventSequence(String? runId, int sequence) {
    if (runId == null || runId.isEmpty || sequence <= 0) return;
    final prior = _highestLiveEventSequenceByRun[runId] ?? 0;
    if (sequence > prior) {
      _highestLiveEventSequenceByRun[runId] = sequence;
    }
  }

  void _sealAssistantBubblesForRun(String? runId) {
    if (runId == null || runId.isEmpty) {
      _assistantEntries.clear();
      return;
    }
    _assistantEntries.removeWhere(
      (_, entry) => entry.runId == null || entry.runId == runId,
    );
  }

  bool _runHasDisplayableContent(String runId) =>
      _messages.whereType<_MessageEntry>().any(
        (entry) =>
            !entry.isUser &&
            entry.runId == runId &&
            hasDisplayableContent(entry.content.value),
      );

  /// Content can arrive independently of an already-reconciled state. Only
  /// mutate the timeline when that changes whether the run needs a card;
  /// otherwise streaming remains notifier-only and does not rebuild/reposition
  /// the list for every token.
  void _syncRunStateCardPresenceForContent(RunState state) {
    if (_runStateCardPresenceMatchesContent(state)) return;
    final assistantIndex = _assistantEntryIndexForRun(state.runId);
    if (assistantIndex == null) return;
    _upsertRunStateCard(state, _messages[assistantIndex] as _MessageEntry);
  }

  bool _runStateCardPresenceMatchesContent(RunState state) {
    final wantsCard = _wantsAdjacentCard(
      state,
      liveHasContent: _runHasDisplayableContent(state.runId),
    );
    return (_runStateEntries[state.runId] != null) == wantsCard;
  }

  void _applyEvent(TuringEvent event) {
    // `dispose` cancels the subscription, but cancellation of a gRPC-backed
    // stream is asynchronous: an event already scheduled for delivery can still
    // land here after the State is gone, and every handler below calls
    // `setState`. Guard once at the entry point — it covers all four of them,
    // and mirrors [_handleStreamEnded].
    if (!mounted) return;
    if (_sessionDeleted) return;
    if (event.sequence > _lastSeenEventSequence) {
      _lastSeenEventSequence = event.sequence;
    }
    // Events are arriving, so any earlier drop notice is stale: an error does
    // not cancel the subscription (`cancelOnError` defaults to false), and the
    // stream can keep delivering after one.
    if (_streamEnded) {
      setState(() => _streamEnded = false);
      for (final control in _runCancellations.values) {
        control.reconnect();
      }
    }
    // Reconcile any canonical `RunState` this event carries BEFORE the
    // type-specific switch below, regardless of the event's own type —
    // `queued`, `started`, an approval lifecycle event, `state_changed`,
    // `completed`, `failed`, and `cancelled` alike. A pre-TUR-009 (or
    // otherwise malformed) event carries no `RunState` at all and is
    // untouched by this step; its type-specific handler below falls back to
    // its own safe legacy mapping instead.
    final runState = event.runState;
    if (runState != null) {
      setState(() => _handleIncomingRunState(runState));
    }
    switch (event.type) {
      case 'message.delta':
        _applyMessageDelta(event);
        break;
      case 'session.updated':
        widget.onSessionUpdated?.call(event);
        break;
      case 'session.deleted':
        setState(() {
          _sessionDeleted = true;
          for (final control in _runCancellations.values) {
            control.dispose();
          }
          _runCancellations.clear();
          _approvals.clear();
          _approvalsInFlight.clear();
          _approvalReviewVersions.clear();
          _approvalActionFailedApprovalIds.clear();
        });
        widget.onSessionDeleted?.call(event.sessionId);
        unawaited(_subscription?.cancel());
        _eventSource.close();
        return;
      case 'agent.run.step':
        _applyRunStep(event);
        break;
      case 'agent.run.failed':
        _applyRunFailed(event);
        break;
      case 'agent.run.cancelled':
        _applyRunCancelled(event);
        break;
      case 'approval.requested':
        _addApproval(event);
        break;
      case 'approval.approved':
      case 'approval.denied':
      case 'approval.expired':
      case 'approval.consumed':
        _clearApproval(event);
        break;
      case 'tool.call.started':
        _applyToolCall(event, ToolCallStatus.running);
        break;
      case 'tool.call.completed':
        _applyToolCall(event, ToolCallStatus.completed);
        break;
      case 'tool.call.failed':
        _applyToolCall(event, ToolCallStatus.failed);
        break;
      case 'tool.call.denied':
        _applyToolCall(event, ToolCallStatus.denied);
        break;
      case 'agent.run.state_changed':
        // No extra effect beyond the unconditional reconciliation above:
        // this event type carries nothing but the state snapshot itself.
        break;
      case 'delegation.started':
      case 'delegation.updated':
      case 'delegation.finished':
        _applyDelegationEvent(event);
        break;
      case 'mcp.operation.started':
      case 'mcp.operation.updated':
      case 'mcp.operation.finished':
        _applyRemoteOperationEvent(event);
        break;
      case 'mcp.elicitation.requested':
      case 'mcp.elicitation.resolved':
        _applyElicitationEvent(event);
        break;
      // Everything below has no case above and so is deliberately left
      // unhandled — it falls out of this switch untouched, not implicitly
      // grouped with any handled case above (in particular, not with the
      // `agent.run.failed` / `agent.run.cancelled` handling just above):
      //  - `agent.run.started` / `agent.run.queued`: surfacing them beyond
      //    the reconciliation step above would just add noise ahead of the
      //    real content.
      //  - `agent.run.completed`: its completion is already evidenced by
      //    the assistant's own answer arriving via `message.delta`, and any
      //    no-content/nonterminal-status card it needs is already handled
      //    by the reconciliation step above.
    }
  }

  /// Shown for an `agent.run.step` event whose payload carries neither a
  /// usable `note` nor a recognized `category` — a producer-neutral
  /// governed fallback for genuinely uninformative payloads. Kept
  /// unchanged from before TUR-009: this is the ONE piece of `note` text
  /// that was already fixed, safe app copy rather than backend prose.
  static const _runStepFallbackNotice =
      'The run reported a step with no description';

  void _applyRunStep(TuringEvent event) {
    if (_isHistoricalRunEvent(event)) return;
    _recordLiveRunEventSequence(event.runId, event.sequence);

    final category = _runStepNoticeCategoryFromPayload(event.payload);
    final _ChatEntry entry;
    if (category != null) {
      // One of the three allowlisted failure-adjacent notice categories:
      // localized, bounded copy only — the payload's own `note` (if any) is
      // never read for these, so it cannot leak backend prose.
      final attempt = _runStepAttemptValue(event.payload['attempt']);
      final maxAttempts = _runStepAttemptValue(event.payload['maxAttempts']);
      if (attempt == null || maxAttempts == null || attempt > maxAttempts) {
        entry = _RunNoticeEntry.freeform(
          _runStepFallbackNotice,
          runId: event.runId,
        );
      } else {
        entry = _RunNoticeEntry.localized(
          category: category,
          attempt: attempt,
          maxAttempts: maxAttempts,
          runId: event.runId,
        );
      }
    } else {
      // Preserved governed nonfailure notice: the backend's own `note` text
      // for redacted egress/model-limit and similar approved payloads
      // continues to render verbatim, exactly as before.
      final rawNote = _asString(event.payload['note'])?.trim();
      final note = (rawNote == null || rawNote.isEmpty)
          ? _runStepFallbackNotice
          : rawNote;
      entry = _RunNoticeEntry.freeform(note, runId: event.runId);
    }
    // Seal any in-progress assistant bubble for this run so text streamed after
    // a notice renders below the notice, matching reopened transcript order.
    _sealAssistantBubblesForRun(event.runId);
    setState(() => _messages.insert(_runInsertionIndex(event.runId), entry));
    _scrollToBottom();
  }

  /// Safely classifies an `agent.run.step` payload's own `category`
  /// field into one of the three allowlisted, LOCALIZED failure-adjacent
  /// notice categories — never trusting the raw string itself as display
  /// copy. Absent, unrecognized, or malformed values all return null,
  /// routing to [_applyRunStep]'s governed nonfailure fallback instead.
  static RunStepNoticeCategory? _runStepNoticeCategoryFromPayload(
    Map<String, dynamic> payload,
  ) => _runStepNoticeCategoryFromName(_asString(payload['category']));

  static RunStepNoticeCategory? _runStepNoticeCategoryFromName(String? raw) {
    switch (raw) {
      case 'dispatch_retry':
        return RunStepNoticeCategory.dispatchRetry;
      case 'recovery_retry':
        return RunStepNoticeCategory.recoveryRetry;
      case 'recovery_exhausted':
        return RunStepNoticeCategory.recoveryExhausted;
      default:
        return null;
    }
  }

  /// Accepts only the backend notice contract's bounded positive integers.
  /// Protobuf `Struct` numbers arrive as doubles, so exact integral doubles
  /// are valid; fractional, non-finite, string, and out-of-range values fail
  /// closed to the governed fallback in [_applyRunStep].
  static int? _runStepAttemptValue(Object? raw) {
    final int value;
    if (raw is int) {
      value = raw;
    } else if (raw is double && raw.isFinite && raw == raw.truncateToDouble()) {
      value = raw.toInt();
    } else {
      return null;
    }
    if (value < 1 || value > maxRunStepNoticeAttempts) return null;
    return value;
  }

  void _applyRunFailed(TuringEvent event) {
    if (event.runState != null) {
      // A canonical `RunState` already fully handled this run's outcome via
      // the unconditional reconciliation step at the top of [_applyEvent]
      // — its adjacent `RunStateCard` already reflects it (or the event
      // was correctly discarded/deferred as unloaded). Nothing further to
      // do for a modern event.
      return;
    }
    if (_isHistoricalRunEvent(event)) return;

    // Pre-TUR-009 legacy event with no canonical state at all: the
    // payload's own `message`/`code` are machine metadata this app must
    // never echo, and there is no safe table mapping arbitrary legacy
    // codes to a more specific outcome, so every legacy failure resolves
    // to the same truthful, generic "Run failed" copy.
    final entry = _RunFailureEntry(RunOutcomeReason.none);
    setState(() => _messages.add(entry));
    _scrollToBottom();
  }

  /// The only `reason` value the backend currently emits with
  /// `agent.run.cancelled` (`cancelRun`, orchestrator-go
  /// internal/service/chat/service.go). It fires on exactly two conditions:
  /// `SendMessage`'s own context being cancelled — checked at four
  /// checkpoints (the initial `RunQueued` send, the dispatch loop's
  /// teardown, a replay-events error, and a relayed event send) — or a
  /// `DispatchPending` failure, which cancels unconditionally regardless of
  /// context state. A bare `stream.Send` failure never triggers this by
  /// itself; it only does at those checkpoints once the context is already
  /// cancelled.
  static const _clientCancelledReason = 'client_cancelled';

  /// The event stream is the only channel `agent.run.cancelled` arrives on,
  /// and `cancelRun` fires it on exactly two conditions (see
  /// [_clientCancelledReason]): `SendMessage`'s own context is cancelled, or
  /// `DispatchPending` fails. Left unhandled, the event would fall through
  /// [_applyEvent]'s switch and leave a silent, unexplained turn on screen.
  void _applyRunCancelled(TuringEvent event) {
    if (event.runState != null) {
      // See [_applyRunFailed]'s own doc: a modern event is already fully
      // handled by the reconciliation step at the top of [_applyEvent].
      return;
    }
    if (_isHistoricalRunEvent(event)) return;

    // `reason` is machine metadata, not display copy (see
    // [_clientCancelledReason]'s own doc), so it is only ever used to
    // select a semantic `RunOutcomeReason` — never rendered verbatim. The
    // design's own ambiguous-`client_cancelled` mapping is the one legacy
    // reason this app can classify more specifically than "unknown";
    // anything else (absent, unrecognized, non-string) falls back to the
    // same generic, truthful cancellation copy.
    final rawReason = _asString(event.payload['reason'])?.trim();
    final reason = rawReason == _clientCancelledReason
        ? RunOutcomeReason.abandoned
        : RunOutcomeReason.none;
    final entry = _RunCancelledEntry(reason);
    setState(() => _messages.add(entry));
    _scrollToBottom();
  }

  /// Whether an inline run artifact belongs to history that is already on
  /// screen. Approvals deliberately replay to rebuild pending state, while
  /// tool cards, run notices, and the LEGACY (no-`RunState`) terminal
  /// failure/cancellation fallback ([_applyRunFailed], [_applyRunCancelled])
  /// cannot be interleaved into message history and therefore stay hidden
  /// once that history is complete. A modern, `RunState`-bearing terminal
  /// event is unaffected by this guard — its own adjacent card is governed
  /// entirely by [RunStateReconciler] instead, which is inherently replay-
  /// safe (a replayed report reconciles as a duplicate/stale no-op).
  bool _isCoveredByTranscriptSnapshot(TuringEvent event) {
    final runId = event.runId;
    if (runId == null || runId.isEmpty) return false;
    final runWatermark = _transcriptWatermarkByRun[runId];
    return runWatermark != null && event.sequence <= runWatermark;
  }

  bool _isHistoricalRunEvent(TuringEvent event) {
    if (_isCoveredByTranscriptSnapshot(event)) return true;
    final watermark = _replayWatermarkSequence;
    if (watermark != null && event.sequence <= watermark) return true;
    if (_snapshotEventSequence > 0 &&
        event.sequence <= _snapshotEventSequence) {
      return true;
    }
    final runId = event.runId;
    return runId != null && _completedHistoryRunIds.contains(runId);
  }

  void _applyToolCall(TuringEvent event, ToolCallStatus status) {
    // Replayed tool events at or below the durable snapshot/watermark are
    // already represented in `Message.transcriptItems` (EVT-001) or belong to
    // legacy history without durable interleaving metadata. Live events above
    // that boundary update reconstructed cards in place or append new ones.
    if (_isHistoricalRunEvent(event)) return;
    final runId = event.runId;
    final toolCallId = _asString(event.payload['toolCallId']);
    if (toolCallId == null || toolCallId.isEmpty) return;
    _recordLiveRunEventSequence(runId, event.sequence);
    // The frozen proto contract carries `toolName` as a non-nullable scalar, so
    // an unset value arrives as '' (not null) on the live stream. Treat empty as
    // missing so the card never renders a blank label.
    final rawToolName = _asString(event.payload['toolName']);
    final error = _asString(event.payload['error']);

    // The contract only guarantees `toolCallId` correlates started -> terminal
    // WITHIN a run, and a runtime that mints ids itself (call_0, call_1, ...
    // when the model supplies none) restarts the numbering every turn. Scope
    // the correlation key by the event's own runId so turn 2's `call_1` cannot
    // hijack turn 1's card — the payload contract is untouched, and
    // `toolCallId` stays the entry's own field.
    final key = _toolEntryKey(runId, toolCallId);
    var entry = _toolEntries[key];
    if (entry == null) {
      // Create on 'started', or defensively on a terminal event that arrives
      // without a prior start (e.g. an event-replay gap).
      entry = _ToolCallEntry(
        toolCallId: toolCallId,
        runId: runId,
        toolName: (rawToolName == null || rawToolName.isEmpty)
            ? _placeholderToolName
            : rawToolName,
        serverName: _asString(event.payload['serverName']),
        status: status,
        error: error,
      );
      _toolEntries[key] = entry;
      // Seal any in-progress assistant bubbles: the runtime reuses one
      // assistantMessageId across the whole turn, so text streamed AFTER this
      // tool call must start a fresh bubble below the card rather than append
      // to the pre-tool bubble above it.
      _assistantEntries.clear();
      setState(() => _messages.insert(_runInsertionIndex(runId), entry!));
      _scrollToBottom();
      return;
    }
    final current = entry.state.value;
    // Only `tool.call.started` is guaranteed to carry `serverName`, and it can
    // arrive after a terminal event (replay gap). Adopt the metadata whenever
    // the card is still missing it, even on an event that is otherwise ignored.
    final incomingServer = _asString(event.payload['serverName']);
    final serverName =
        (current.serverName == null || current.serverName!.isEmpty)
        ? incomingServer
        : current.serverName;
    // Same self-healing for the name: if the first event the client saw carried
    // a malformed/empty `toolName` the card is stuck on the placeholder, so take
    // the first real name any later event supplies. A good name is never
    // downgraded back to the placeholder by a later malformed event.
    final toolName =
        (current.toolName == _placeholderToolName &&
            rawToolName != null &&
            rawToolName.isNotEmpty)
        ? rawToolName
        : current.toolName;
    // Terminal states are final: ignore a stale/duplicate 'started' replayed
    // (at-least-once redelivery, reconnect, replay overlap) after the call has
    // already resolved, so a finished card never regresses to a spinner.
    if (status == ToolCallStatus.running &&
        current.status != ToolCallStatus.running) {
      entry.state.value = (
        toolName: toolName,
        status: current.status,
        error: current.error,
        serverName: serverName,
      );
      return;
    }
    // Update the existing card in place with a single write: everything the
    // card renders lives in one notifier, so a changed error (or a newly
    // adopted serverName) still rebuilds even when `status` is unchanged.
    entry.state.value = (
      toolName: toolName,
      status: status,
      error: error ?? current.error,
      serverName: serverName,
    );
    _scrollToBottom();
  }

  void _applyMessageDelta(TuringEvent event) {
    if (_isCoveredByTranscriptSnapshot(event)) return;
    final messageId =
        _asString(event.payload['messageId']) ?? 'active_assistant';
    final runId = event.runId ?? _assistantEntries[messageId]?.runId;
    if (runId != null &&
        _runStateReconciler.stateFor(runId)?.lifecycle ==
            RunLifecycle.cancelled) {
      return;
    }
    // The replayed deltas that produced an already-complete history message
    // would otherwise render its text a second time below the history block.
    if (_completedHistoryMessageIds.contains(messageId)) return;
    _recordLiveRunEventSequence(runId, event.sequence);
    final delta = _asString(event.payload['delta']) ?? '';
    var entry = _assistantEntries[messageId];
    if (entry == null) {
      entry = _MessageEntry.assistant(
        messageId: messageId,
        content: '',
        runId: event.runId,
      );
      _assistantEntries[messageId] = entry;
      setState(() {
        _messages.insert(_runInsertionIndex(event.runId), entry!);
        _placeDelegations();
        _placeRemoteOperations();
      });
    }
    entry.content.value = '${entry.content.value}$delta';
    // The row was adopted (empty, no `RunState` at all) with a neutral
    // no-response fallback beside it — see `_ingestMessagePage`. Real
    // content arriving proves that fallback was never the truth; clear it
    // the moment there is something displayable to show instead.
    final noResponseCard = _noResponseEntries[messageId];
    if (noResponseCard != null && hasDisplayableContent(entry.content.value)) {
      _noResponseEntries.remove(messageId);
      setState(() {
        _messages.remove(noResponseCard);
        noResponseCard.dispose();
      });
    }
    final state = entry.runId == null
        ? null
        : _runStateReconciler.stateFor(entry.runId!);
    if (state != null &&
        hasDisplayableContent(entry.content.value) &&
        !_runStateCardPresenceMatchesContent(state)) {
      setState(() => _syncRunStateCardPresenceForContent(state));
    }
    _scrollToBottom();
  }

  void _addApproval(TuringEvent event) {
    final approvalId = _asString(event.payload['approvalId']);
    final toolName = _asString(event.payload['toolName']);
    if (approvalId == null || toolName == null) return;
    final seenSeq = _seenApprovalSequences[approvalId];
    if (seenSeq != null && event.sequence <= seenSeq) return;
    final runId = event.runId;
    if (runId != null &&
        (_runStateReconciler.stateFor(runId)?.isTerminal ?? false)) {
      return;
    }
    _knownApprovalToolNames[approvalId] = toolName;
    if (event.sequence > (seenSeq ?? 0)) {
      _seenApprovalSequences[approvalId] = event.sequence;
    }
    if (!_isHistoricalRunEvent(event)) {
      _recordLiveRunEventSequence(runId, event.sequence);
    }
    setState(() {
      _approvals.removeWhere((approval) => approval.approvalId == approvalId);
      _approvals.add(
        _PendingApproval(
          approvalId: approvalId,
          toolName: toolName,
          runId: runId,
          sessionId: widget.sessionId,
        ),
      );
    });
    _scrollToBottomIfNearBottom();
  }

  static TranscriptApprovalStatus? _resolvedApprovalStatusForEvent(
    String type,
  ) {
    switch (type) {
      case 'approval.approved':
        return TranscriptApprovalStatus.approved;
      case 'approval.denied':
        return TranscriptApprovalStatus.denied;
      case 'approval.expired':
        return TranscriptApprovalStatus.expired;
      case 'approval.consumed':
        return TranscriptApprovalStatus.consumed;
      default:
        return null;
    }
  }

  static int _approvalStatusRank(TranscriptApprovalStatus status) {
    switch (status) {
      case TranscriptApprovalStatus.pending:
        return 1;
      case TranscriptApprovalStatus.approved:
        return 2;
      case TranscriptApprovalStatus.consumed:
      case TranscriptApprovalStatus.denied:
      case TranscriptApprovalStatus.expired:
        return 3;
      case TranscriptApprovalStatus.unknown:
        return 0;
    }
  }

  void _clearApproval(TuringEvent event) {
    final approvalId = _asString(event.payload['approvalId']);
    if (approvalId == null) return;
    final resolvedStatus = _resolvedApprovalStatusForEvent(event.type);
    final seenSeq = _seenApprovalSequences[approvalId];
    final alreadyCovered = seenSeq != null && event.sequence <= seenSeq;
    final isLiveResolution =
        !alreadyCovered &&
        resolvedStatus != null &&
        (!_isHistoricalRunEvent(event) ||
            _approvalOutcomeEntries.containsKey(approvalId));
    if (event.sequence > (seenSeq ?? 0)) {
      _seenApprovalSequences[approvalId] = event.sequence;
    }
    setState(() {
      _PendingApproval? cleared;
      for (final approval in _approvals) {
        if (approval.approvalId == approvalId) {
          cleared = approval;
          break;
        }
      }
      _approvals.removeWhere((approval) => approval.approvalId == approvalId);
      // The backend can resolve an approval by itself (e.g. expiry) while a
      // decision RPC for it is in flight or already failed — either way,
      // that approval's own card is gone now, so neither the in-flight
      // guard nor its own membership in the decision-failure set should
      // outlive it. This stream event is authoritative over that RPC's own
      // outcome (round 12, finding 1): see [_approve]/[_deny]'s `catch`.
      _approvalsInFlight.remove(approvalId);
      _approvalReviewVersions.remove(approvalId);
      _clearApprovalActionFailureFor(approvalId);

      if (isLiveResolution) {
        final runId = event.runId ?? cleared?.runId;
        _recordLiveRunEventSequence(runId, event.sequence);
        final toolName =
            _asString(event.payload['toolName']) ??
            cleared?.toolName ??
            _knownApprovalToolNames[approvalId] ??
            _placeholderToolName;
        _knownApprovalToolNames[approvalId] = toolName;
        final existing = _approvalOutcomeEntries[approvalId];
        if (existing != null) {
          if (_approvalStatusRank(resolvedStatus) >=
              _approvalStatusRank(existing.status.value)) {
            existing.status.value = resolvedStatus;
          }
        } else {
          _sealAssistantBubblesForRun(runId);
          final outcome = _ApprovalOutcomeEntry(
            approvalId: approvalId,
            runId: runId,
            toolName: toolName,
            status: resolvedStatus,
          );
          _approvalOutcomeEntries[approvalId] = outcome;
          _messages.insert(_runInsertionIndex(runId), outcome);
        }
      }
    });
  }

  Future<void> _sendMessage() async {
    // The composer's `enabled`/`onPressed` gating in `build()` is the
    // primary defence, but `TextField.onSubmitted` stays wired to this
    // method regardless of `enabled` — that flag only affects Flutter's own
    // focus/input routing, not whether this callback itself runs. A queued
    // IME commit (captured before the field became disabled) or any future
    // programmatic caller could still invoke it directly, so this method
    // must refuse on its own rather than trust the UI to have blocked it.
    // [_sending] is one of the flags [_composerDisabled] combines, so this
    // same guard also refuses a second, overlapping attempt while one is
    // already in flight — see [_sending]'s own doc for why that matters.
    if (_composerDisabled) return;
    final text = _controller.text.trim();
    final staged = List<Attachment>.from(_stagedAttachments);
    final attachmentIds = staged
        .map((a) => a.attachmentId)
        .toList(growable: false);
    if (text.isEmpty && attachmentIds.isEmpty) return;
    if (widget.isAgentHarness && attachmentIds.isNotEmpty) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text(
            'Attachments are not supported on agent harness conversations. '
            'Remove staged attachments before sending.',
          ),
        ),
      );
      return;
    }
    final modelProvider = _modelProvider;
    final rawLocalEngine = widget.localEngineId?.trim() ?? '';
    final String? localEngineId =
        modelProvider == localModelProvider && rawLocalEngine.isNotEmpty
            ? rawLocalEngine
            : null;
    final MemoryControl? turnMemoryControl = _turnMemoryDisabled
        ? const MemoryControl(enabled: false)
        : null;
    final retry = _retryableSend;
    final retryMatchesBase =
        retry != null &&
        retry.content == text &&
        retry.modelProvider == modelProvider &&
        retry.memoryControl == turnMemoryControl &&
        _stringListEquals(retry.attachmentIds, attachmentIds);
    // If the original send started before routing finished loading
    // (retry.localEngineId == null), keep its original engine ID and
    // idempotency key so the backend deduplicates instead of creating a
    // duplicate message.
    final isMatchingRetry =
        retryMatchesBase &&
        (retry.localEngineId == localEngineId || retry.localEngineId == null);
    final String? effectiveLocalEngineId =
        isMatchingRetry ? retry.localEngineId : localEngineId;
    final idempotencyKey = isMatchingRetry
        ? retry.idempotencyKey
        : _newIdempotencyKey('send');
    RemoteEgressConsent? remoteEgressConsent = isMatchingRetry
        ? retry.remoteEgressConsent
        : null;
    final remoteEgressApi = widget.apiClient;
    if (remoteEgressConsent == null) {
      setState(() => _sending = true);
      try {
        final disclosure =
            (attachmentIds.isNotEmpty || effectiveLocalEngineId != null)
            ? await remoteEgressApi.prepareRemoteEgressWithAttachments(
                sessionId: widget.sessionId,
                content: text,
                modelProvider: modelProvider,
                idempotencyKey: idempotencyKey,
                memoryControl: turnMemoryControl,
                attachmentIds: attachmentIds,
                localEngineId: effectiveLocalEngineId,
              )
            : turnMemoryControl == null
            ? await remoteEgressApi.prepareRemoteEgress(
                sessionId: widget.sessionId,
                content: text,
                modelProvider: modelProvider,
                idempotencyKey: idempotencyKey,
              )
            : await remoteEgressApi.prepareRemoteEgressWithMemoryControl(
                sessionId: widget.sessionId,
                content: text,
                modelProvider: modelProvider,
                idempotencyKey: idempotencyKey,
                memoryControl: turnMemoryControl,
              );
        if (!mounted) return;
        if (disclosure != null) {
          final confirmed = await showRemoteEgressDialog(context, disclosure);
          if (!mounted) return;
          if (!confirmed) {
            setState(() => _sending = false);
            _refocusComposerIfCurrent();
            return;
          }
          remoteEgressConsent = RemoteEgressConsent(
            challenge: disclosure.challenge,
            acknowledgedDataCategories: disclosure.dataCategories,
          );
        }
      } on Exception catch (error) {
        if (!mounted) return;
        if (modelProvider != localModelProvider ||
            !widget.routingKnown ||
            widget.isNonLocalRouted ||
            widget.isAgentHarness) {
          setState(() => _sending = false);
          final message = widget.isAgentHarness &&
                  _isHarnessAvailabilityPreflightError(error)
              ? 'Could not prepare agent provider run — check that it is '
                    'enabled and its host profile is available under Providers.'
              : 'Could not prepare remote send';
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(content: Text(message)),
          );
          _refocusComposerIfCurrent();
          return;
        }
        // A confirmed-local Ollama send must not depend on the disclosure
        // preflight. If this session is actually routed away, SendMessage
        // still rejects it server-side because no consent accompanies the
        // request.
      }
    }
    _retryableSend = null;
    // Captured by reference (not looked up again later): `_messages` may
    // grow while this RPC is in flight (an unrelated run's own stream
    // events), so finding "this attempt's bubble" later means finding THIS
    // object, not re-deriving it from state that has since moved on.
    final attempt = isMatchingRetry
        ? retry.attempt
        : _MessageEntry.user(
            messageId: 'local_${DateTime.now().microsecondsSinceEpoch}',
            content: text,
            attachments: staged.map((a) => a.toSummary()).toList(),
            canAdoptPersistedIdentity: true,
          );
    setState(() {
      if (isMatchingRetry) {
        _removeSendOutcomeAfter(attempt);
        attempt.canAdoptPersistedIdentity = true;
      } else {
        _messages.add(attempt);
      }
      _stagedAttachments.clear();
      _sending = true;
    });
    _controller.clear();
    _scrollToBottom();
    // `sendMessage` (`TuringApi`, `networking/api_client.dart`) resolves once
    // a run is queued and rejects otherwise — the real `TuringGrpcApi`
    // implementation (`networking/grpc_client.dart`) rejects with a
    // `GrpcError` from the underlying call, or a `TuringApiException` if the
    // stream ends having never queued one. Both `implements Exception`
    // (unlike `Error` and its subtypes), so `on Exception` catches exactly
    // this RPC failure boundary without masking a programming bug elsewhere
    // in this method. Left unguarded, this `await` rejecting becomes an
    // unhandled Future rejection — the bubble above is added, then silence.
    try {
      final queued =
          (attachmentIds.isNotEmpty || effectiveLocalEngineId != null)
          ? await widget.apiClient.sendMessageWithAttachments(
              sessionId: widget.sessionId,
              content: text,
              modelProvider: modelProvider,
              idempotencyKey: idempotencyKey,
              consent: remoteEgressConsent,
              memoryControl: turnMemoryControl,
              attachmentIds: attachmentIds,
              localEngineId: effectiveLocalEngineId,
            )
          : turnMemoryControl != null
          ? await widget.apiClient.sendMessageWithMemoryControl(
              sessionId: widget.sessionId,
              content: text,
              modelProvider: modelProvider,
              idempotencyKey: idempotencyKey,
              consent: remoteEgressConsent,
              memoryControl: turnMemoryControl,
            )
          : remoteEgressConsent == null
          ? await widget.apiClient.sendMessage(
              sessionId: widget.sessionId,
              content: text,
              modelProvider: modelProvider,
              idempotencyKey: idempotencyKey,
            )
          : await remoteEgressApi.sendMessageWithRemoteEgressConsent(
              sessionId: widget.sessionId,
              content: text,
              modelProvider: modelProvider,
              idempotencyKey: idempotencyKey,
              consent: remoteEgressConsent,
            );
      if (!mounted) return;
      setState(() {
        final runId = _asString(queued['runId']);
        if (runId != null && runId.isNotEmpty) attempt.runId = runId;
        _sending = false;
        _turnMemoryDisabled = false;
      });
      _refocusComposerIfCurrent();
    } on Exception catch (error) {
      if (!mounted) return;
      // Only actually inserting a warning/failure card below (or otherwise
      // making a new visible change) warrants forcing the viewport back to
      // the bottom. An adopted attempt's early `return` restores nothing
      // and adds nothing, so scrolling it would only yank a user who is
      // reading older history for no on-screen reason.
      var shouldScroll = false;
      setState(() {
        // Whether the composer actually re-enables still depends on
        // [_composerDisabled]'s OTHER flags: if the stream ended or startup
        // failed while this RPC was pending, clearing [_sending] alone
        // will not unblock it, which is exactly the desired behaviour —
        // this send's own outcome must never override a startup/stream
        // state that arrived independently of it.
        _sending = false;
        if (attempt.hasAdoptedPersistedIdentity) {
          // A resync/live page already replaced this attempt's local
          // identity with a durable message/run id WHILE this same RPC was
          // still pending (see `_adoptPersistedUserMessageIdentities`).
          // Durable identity is authoritative proof the send was accepted
          // server-side; this rejection is just this client never seeing
          // its own acknowledgement. Re-arming retry/warning state for an
          // attempt already proven durable would contradict what is
          // already correctly on screen, so this stale outcome changes
          // nothing else.
          return;
        }
        final confirmedPreEnqueue = _isConfirmedPreEnqueueSendFailure(error);
        // An unconfirmed rejection may have persisted successfully. Keep its
        // optimistic row eligible to adopt the durable identity if a resync
        // proves that exact content/run correlation. A confirmed pre-enqueue
        // failure cannot have created a row and must never adopt an older one.
        attempt.canAdoptPersistedIdentity = !confirmedPreEnqueue;
        // The user's own text is restored either way, confirmed failure or
        // not — they can retry or edit it instead of retyping it from
        // memory. Only the CARD differs: [_isConfirmedPreEnqueueSendFailure]
        // picks between the two truthfully, per its own doc — everything
        // else about recovering from this rejection (draft restoration,
        // anchoring, the mounted guard above) is identical for both.
        _controller.text = text;
        if (staged.isNotEmpty) {
          _stagedAttachments
            ..clear()
            ..addAll(staged);
        }
        if (_isConfirmedPreEnqueueSendFailure(error)) {
          _retryableSend = null;
        } else {
          _retryableSend = _RetryableSend(
            text,
            modelProvider,
            idempotencyKey,
            attempt,
            remoteEgressConsent,
            turnMemoryControl,
            attachmentIds,
            effectiveLocalEngineId,
          );
        }
        // Anchored immediately after `attempt`, never appended to the
        // list's end: an unrelated stream event for another in-flight run
        // may have already been appended while this RPC was pending, and
        // this outcome must still read as belonging to ITS OWN bubble, not
        // to whatever happens to be last.
        _insertAfterEntry(
          attempt,
          confirmedPreEnqueue
              ? _MessageSendFailureEntry(_messageSendFailedNotice)
              : _MessageSendUnconfirmedEntry(_messageSendUnconfirmedNotice),
        );
        shouldScroll = true;
      });
      if (shouldScroll) _scrollToBottom();
      _refocusComposerIfCurrent();
    }
  }

  void _discardRetryForEditedText() {
    final retry = _retryableSend;
    if (retry != null && _controller.text.trim() != retry.content) {
      _retryableSend = null;
    }
  }

  void _removeSendOutcomeAfter(_MessageEntry attempt) {
    final index = _messages.indexOf(attempt);
    if (index == -1 || index + 1 >= _messages.length) return;
    final outcome = _messages[index + 1];
    if (outcome is _MessageSendUnconfirmedEntry ||
        outcome is _MessageSendFailureEntry) {
      _messages.removeAt(index + 1).dispose();
    }
  }

  /// Inserts [entry] immediately after [origin] in [_messages] rather than
  /// at the list's end. [origin] must already be present; falls back to
  /// appending if it somehow is not (defensive — entries are never removed
  /// from [_messages] once added, so this should not happen in practice).
  /// Must be called from inside a `setState` — it mutates [_messages]
  /// directly and does not schedule a rebuild itself.
  void _insertAfterEntry(_ChatEntry origin, _ChatEntry entry) {
    final index = _messages.indexOf(origin);
    if (index == -1) {
      _messages.add(entry);
      return;
    }
    _messages.insert(index + 1, entry);
  }

  void _scrollToBottom() {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!_scrollController.hasClients) return;
      _scrollController.animateTo(
        _scrollController.position.maxScrollExtent,
        duration: const Duration(milliseconds: 160),
        curve: Curves.easeOut,
      );
    });
  }

  /// Keeps the newest row visible when a docked approval arrives or expands,
  /// without yanking a reader who has scrolled up into older history.
  void _scrollToBottomIfNearBottom() {
    if (!_scrollController.hasClients) return;
    if (_scrollController.position.extentAfter > 120) return;
    _scrollToBottom();
  }

  /// Truthful copy for the composer's hint text and send-button tooltip in
  /// every state `build()` can be in. Checked in this order because a
  /// still-loading composer must say so specifically, never "Send" — even
  /// though [_initializing] is also one of the four flags [_composerDisabled]
  /// combines, so checking that first would collapse the distinct loading
  /// case into the same generic unavailable copy used for a real drop.
  /// [_startupFailed]/[_streamEnded] are checked before [_sending] for the
  /// same reason in reverse: they describe this SESSION as broken, which
  /// stays true regardless of how the current send resolves, so that copy
  /// must win over a merely transient "Sending..." if both were ever true
  /// at once (an event-stream drop landing while a `sendMessage` RPC — a
  /// separate stream — is still outstanding).
  String _composerCopy(String readyCopy) {
    if (_initializing) return _loadingNotice;
    if (_startupFailed || _streamEnded) return _streamEndedNotice;
    if (_sending) return _sendingNotice;
    return readyCopy;
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    // A task's approval sits on its card; one whose card is not on screen
    // (its turn is older than the loaded page) still has to be decidable.
    final docked = _approvals
        .where((approval) => _cardFor(approval) == null)
        .toList();
    final dockedFailures = _delegations.values
        .where(
          (delegation) =>
              _relayFailedApprovals.contains(delegation.approvalId) &&
              !_delegationEntries.containsKey(delegation.turnRunId),
        )
        .toList();
    final dockedElicitations = _elicitations.values
        .where((el) => el.isPending && !_isElicitationRenderedOnOpCard(el))
        .toList();
    final body = Column(
      children: [
        if (_hasMoreHistory && (_showLoadEarlierBar || _loadingEarlierMessages))
          _buildLoadEarlierBar(palette),
        Expanded(
          key: const ValueKey('chat-transcript-pane'),
          // A selected-but-empty conversation rendered as a tall black void
          // with the composer stranded at the bottom. An empty room should say
          // what to do in it.
          child: _messages.isEmpty && !_initializing && _approvals.isEmpty
              ? _EmptyConversation(
                  enabled: !_composerDisabled,
                  onPickPrompt: _applyStarterPrompt,
                )
              : LayoutBuilder(
                  builder: (context, constraints) {
                    final horizontalPadding = constraints.maxWidth > 876
                        ? (constraints.maxWidth - 820) / 2
                        : 28.0;
                    return ListView.builder(
                      controller: _scrollController,
                      scrollCacheExtent: const ScrollCacheExtent.pixels(500),
                      padding: EdgeInsets.symmetric(
                        horizontal: horizontalPadding,
                        vertical: 16,
                      ),
                      itemCount: _messages.length,
                      // Key on the entry itself: `_loadInitialMessages` prepends
                      // history with `insertAll(0, ...)`, shifting every live entry's
                      // index. GlobalObjectKey preserves Element identity and lets
                      // `_anchorToEntryAfterPrepend` lock directly onto the anchor row.
                      itemBuilder: (context, index) {
                        final entry = _messages[index];
                        final runId =
                            entry is _MessageEntry &&
                                !entry.isUser &&
                                entry.runId != null &&
                                _assistantEntryIndexForRun(entry.runId!) ==
                                    index
                            ? entry.runId
                            : null;
                        final state = runId == null
                            ? null
                            : _runStateReconciler.stateFor(runId);
                        // An answer Turing wrote from its team's results says who
                        // helped.
                        final helpers = runId == null
                            ? const <Delegation>[]
                            : _delegations.values
                                  .where(
                                    (delegation) =>
                                        delegation.continuationRunId == runId,
                                  )
                                  .toList();
                        final remoteHelpers = runId == null
                            ? const <RemoteOperation>[]
                            : _remoteOperations.values
                                  .where((op) => op.continuationRunId == runId)
                                  .toList();
                        return Column(
                          key: GlobalObjectKey(entry),
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            if (entry is _DelegationsEntry)
                              ..._orderedDelegationsForTurn(
                                entry.parentRunId,
                              ).map(_delegationCard)
                            else if (entry is _RemoteOperationsEntry)
                              ..._remoteOperations.values
                                  .where(
                                    (op) => op.parentRunId == entry.parentRunId,
                                  )
                                  .map(_remoteOperationCard)
                            else
                              _ChatMessageTile(
                                entry: entry,
                                onDeleteMessage:
                                    entry is _MessageEntry &&
                                        _canDeleteMessage(entry)
                                    ? () => _confirmDeleteMessage(entry)
                                    : null,
                                loadImageBytes: _loadAttachmentImageBytes,
                                onSpeakMessage:
                                    entry is _MessageEntry &&
                                        !entry.isUser &&
                                        _voiceCapabilities.ttsAvailable
                                    ? () => _speakAssistantMessage(entry)
                                    : null,
                                isSynthesizingMessage:
                                    entry is _MessageEntry &&
                                    _audioPlaybackController
                                        .isSynthesizingMessage(entry.messageId),
                                isPlayingMessage:
                                    entry is _MessageEntry &&
                                    _audioPlaybackController.isPlayingMessage(
                                      entry.messageId,
                                    ),
                                playbackElapsed:
                                    entry is _MessageEntry &&
                                        _audioPlaybackController
                                            .isPlayingMessage(entry.messageId)
                                    ? _audioPlaybackController.elapsed
                                    : Duration.zero,
                              ),
                            if (helpers.isNotEmpty)
                              ContinuationChip(
                                delegations: helpers,
                                onPressed: () => _showDelegations(helpers),
                              ),
                            if (remoteHelpers.isNotEmpty)
                              RemoteOperationContinuationChip(
                                operations: remoteHelpers,
                                onPressed: () =>
                                    _showRemoteOperations(remoteHelpers),
                              ),
                            if (state != null && !_sessionDeleted)
                              if (_runCancellations[state.runId]
                                  case final control?)
                                RunStopControl(
                                  key: ValueKey(
                                    'cancel-control-${state.runId}',
                                  ),
                                  controller: control,
                                ),
                          ],
                        );
                      },
                    );
                  },
                ),
        ),
        if (_historyLoadFailed)
          _SessionNotice(
            // `_historyFailedNotice`'s "This session is live from here on"
            // is only true while a subscription is CURRENTLY able to
            // deliver. That fails on [_startupFailed] (no subscription
            // will ever exist, whether from the watermark or from
            // [_openSubscription] itself) just as surely as on
            // [_streamEnded] (a subscription that opened fine has since
            // gone dark, recoverably or not — see [_handleStreamEnded]):
            // either one alone already makes the claim false, and
            // [_streamEnded] is set ASYNCHRONOUSLY, after this banner may
            // already be showing the live copy, so it must be checked
            // here too, not just at first render. Both flags share the
            // same corrected copy because the distinction between them —
            // permanent vs. recoverable — is already carried by whether
            // the connection-lost notice below persists or later clears.
            message: _startupFailed || _streamEnded
                ? _historyFailedNoSubscriptionNotice
                : _historyFailedNotice,
          ),
        if (_streamEnded)
          _SessionNotice(
            message: _streamEndedNotice,
            actionLabel: _initializing
                ? null
                : (_reconnecting ? 'Reconnecting...' : 'Reconnect'),
            actionKey: const Key('chat-reconnect-button'),
            onAction: _initializing || _reconnecting
                ? null
                : () => unawaited(_reconnectAndResync()),
          ),
        if (_approvalActionFailedApprovalIds.isNotEmpty)
          _SessionNotice(
            message: _approvalActionFailedNotice,
            // Distinct from both the connection-lost banner's icon AND
            // `TerminalOutcomeCard`'s (used by every card in the
            // transcript, including this same screen's own
            // `MessageSendUnconfirmedCard`): this banner must be
            // findable and readable as its own, unambiguous thing, not
            // visually or programmatically conflated with either.
            icon: Icons.warning_amber_rounded,
          ),
        if (docked.isNotEmpty ||
            dockedFailures.isNotEmpty ||
            dockedElicitations.isNotEmpty)
          Flexible(
            flex: 0,
            child: ConstrainedBox(
              constraints: BoxConstraints(
                maxHeight: MediaQuery.sizeOf(context).height * 0.55,
              ),
              child: SingleChildScrollView(
                primary: false,
                child: Center(
                  child: ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: 820),
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        for (final approval in docked)
                          _approvalCard(approval, scrollToBottomOnLoad: true),
                        for (final elicitation in dockedElicitations)
                          _elicitationCard(elicitation, embedded: false),
                        for (final delegation in dockedFailures)
                          Card(
                            margin: const EdgeInsets.fromLTRB(12, 8, 12, 4),
                            child: Padding(
                              padding: const EdgeInsets.symmetric(
                                horizontal: 16,
                              ),
                              child: _approvalLoadFailure(delegation),
                            ),
                          ),
                      ],
                    ),
                  ),
                ),
              ),
            ),
          ),
        Divider(height: 1, color: palette.border),
        SafeArea(
          top: false,
          child: Padding(
            padding: EdgeInsets.fromLTRB(
              MediaQuery.sizeOf(context).width < 600 ? 12 : 28,
              6,
              MediaQuery.sizeOf(context).width < 600 ? 12 : 28,
              10,
            ),
            child: Center(
              child: ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 820),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    VoiceCaptureBar(
                      controller: _voiceCaptureController,
                      onCancel: () => unawaited(_cancelRecordingOnly()),
                      onStopAndTranscribe: () =>
                          unawaited(_stopRecordingAndTranscribe()),
                      onImportAudioFile:
                          _voiceCapabilities.sttAvailable &&
                              _supportsAudioFileImport
                          ? () => unawaited(_pickAndTranscribeAudioFile())
                          : null,
                      onDismissFeedback: () =>
                          _voiceCaptureController.clearFeedback(),
                    ),
                    if (_shouldShowVoiceActivityBanner)
                      VoiceActivityBanner(
                        label: _activeVoiceBannerLabel(context),
                        busy: _anyVoiceOperationBusy,
                        onCancel: _anyVoiceOperationBusy
                            ? _cancelVoiceOperation
                            : null,
                        onDismiss: _anyVoiceOperationBusy
                            ? null
                            : () => setState(() => _voiceBannerMessage = null),
                      ),
                    if (_stagedAttachments.isNotEmpty)
                      StagedAttachmentsBar(
                        attachments: _stagedAttachments,
                        onRemove: _removeStagedAttachment,
                        onTranscribe: _transcribeStagedAttachment,
                        transcribingAttachmentId: _transcribingAttachmentId,
                        sttAvailable: _voiceCapabilities.sttAvailable,
                      ),
                    Row(
                      crossAxisAlignment: CrossAxisAlignment.end,
                      children: [
                        Builder(
                          builder: (_) {
                            final button = Semantics(
                              button: true,
                              enabled:
                                  !widget.isAgentHarness &&
                                  !_composerDisabled &&
                                  !_uploadingAttachment,
                              label: widget.isAgentHarness
                                  ? 'Attachments are not supported on agent '
                                        'harness conversations'
                                  : 'Attach image, audio, or file',
                              child: Material(
                                color: palette.surface,
                                shape: RoundedRectangleBorder(
                                  borderRadius: BorderRadius.circular(10),
                                  side: BorderSide(
                                    color: palette.border,
                                    width: 1.25,
                                  ),
                                ),
                                child: InkWell(
                                  key: const Key('chat-attach-button'),
                                  borderRadius: BorderRadius.circular(10),
                                  onTap:
                                      (widget.isAgentHarness ||
                                          _composerDisabled ||
                                          _uploadingAttachment)
                                      ? null
                                      : _pickAndStageAttachment,
                                  child: SizedBox(
                                    width: 40,
                                    height: 44,
                                    child: Center(
                                      child: _uploadingAttachment
                                          ? SizedBox.square(
                                              dimension: 16,
                                              child: CircularProgressIndicator(
                                                strokeWidth: 2,
                                                color: palette.cyan,
                                              ),
                                            )
                                          : Icon(
                                              Icons.attach_file,
                                              size: 18,
                                              color: widget.isAgentHarness
                                                  ? palette.textMuted
                                                        .withValues(alpha: 0.4)
                                                  : palette.textMuted,
                                            ),
                                    ),
                                  ),
                                ),
                              ),
                            );
                            if (!widget.isAgentHarness) return button;
                            return Tooltip(
                              message:
                                  'Attachments are not supported on agent '
                                  'harness conversations',
                              child: button,
                            );
                          },
                        ),
                        const SizedBox(width: 6),
                        VoiceRecordButton(
                          sttAvailable: _voiceCapabilities.sttAvailable,
                          isRecording: _voiceCaptureController.isRecording,
                          isBusy: _anyVoiceOperationBusy,
                          disabled: _composerDisabled,
                          onTap: () => unawaited(_handleVoiceButton()),
                          onHoldStart: () => unawaited(_handleVoiceHoldStart()),
                          onHoldEnd: () => unawaited(_handleVoiceHoldEnd()),
                          onHoldCancel: () =>
                              unawaited(_handleVoiceHoldCancel()),
                        ),
                        const SizedBox(width: 8),
                        Expanded(
                          child: TextField(
                        controller: _controller,
                        focusNode: _composerFocusNode,
                        enabled: !_composerDisabled,
                        minLines: 1,
                        maxLines: 6,
                        keyboardType: TextInputType.multiline,
                        textInputAction: TextInputAction.newline,
                        onSubmitted: (_) => _sendMessage(),
                        decoration: InputDecoration(
                          hintText: _composerCopy('Ask Turing...'),
                          filled: true,
                          fillColor: palette.surface,
                          contentPadding: const EdgeInsets.symmetric(
                            horizontal: 14,
                            vertical: 10,
                          ),
                          border: OutlineInputBorder(
                            borderRadius: BorderRadius.circular(10),
                            borderSide: BorderSide(
                              color: palette.border,
                              width: 1.25,
                            ),
                          ),
                          enabledBorder: OutlineInputBorder(
                            borderRadius: BorderRadius.circular(10),
                            borderSide: BorderSide(
                              color: palette.border,
                              width: 1.25,
                            ),
                          ),
                          focusedBorder: OutlineInputBorder(
                            borderRadius: BorderRadius.circular(10),
                            borderSide: BorderSide(
                              color: palette.cyan,
                              width: 1.5,
                            ),
                          ),
                          disabledBorder: OutlineInputBorder(
                            borderRadius: BorderRadius.circular(10),
                            borderSide: BorderSide(
                              color: palette.border.withValues(alpha: 0.6),
                            ),
                          ),
                        ),
                      ),
                    ),
                    const SizedBox(width: 8),
                    Semantics(
                      button: true,
                      toggled: _turnMemoryDisabled,
                      label: _turnMemoryDisabled
                          ? 'Memory is off for this turn'
                          : 'Turn off memory for this turn',
                      child: Material(
                        color: _turnMemoryDisabled
                            ? palette.warning.withValues(alpha: 0.18)
                            : palette.surface,
                        shape: RoundedRectangleBorder(
                          borderRadius: BorderRadius.circular(10),
                          side: BorderSide(
                            color: _turnMemoryDisabled
                                ? palette.warning
                                : palette.border,
                            width: 1.25,
                          ),
                        ),
                        child: InkWell(
                          key: const Key('chat-turn-memory-toggle'),
                          borderRadius: BorderRadius.circular(10),
                          onTap: _composerDisabled
                              ? null
                              : () => setState(
                                  () => _turnMemoryDisabled =
                                      !_turnMemoryDisabled,
                                ),
                          child: SizedBox(
                            height: 44,
                            child: Padding(
                              padding: const EdgeInsets.symmetric(
                                horizontal: 10,
                              ),
                              child: Row(
                                mainAxisSize: MainAxisSize.min,
                                children: [
                                  Icon(
                                    _turnMemoryDisabled
                                        ? Icons.visibility_off_outlined
                                        : Icons.psychology_outlined,
                                    size: 16,
                                    color: _turnMemoryDisabled
                                        ? palette.warning
                                        : palette.textMuted,
                                  ),
                                  const SizedBox(width: 4),
                                  Text(
                                    _turnMemoryDisabled
                                        ? 'No memory'
                                        : 'Memory',
                                    style: TextStyle(
                                      fontSize: 12,
                                      fontWeight: FontWeight.w600,
                                      color: _turnMemoryDisabled
                                          ? palette.warning
                                          : palette.textMuted,
                                    ),
                                  ),
                                ],
                              ),
                            ),
                          ),
                        ),
                      ),
                    ),
                    const SizedBox(width: 8),
                    ValueListenableBuilder<TextEditingValue>(
                      valueListenable: _controller,
                      builder: (context, value, _) {
                        final hasDraft =
                            value.text.trim().isNotEmpty ||
                            _stagedAttachments.isNotEmpty;
                        return IconButton(
                          tooltip: _composerCopy('Send'),
                          style: IconButton.styleFrom(
                            backgroundColor: hasDraft
                                ? palette.brandFill
                                : palette.raised,
                            foregroundColor: hasDraft
                                ? palette.onBrand
                                : palette.textMuted,
                            disabledBackgroundColor: palette.raised,
                            disabledForegroundColor: palette.textMuted,
                            minimumSize: const Size(44, 44),
                            shape: RoundedRectangleBorder(
                              borderRadius: BorderRadius.circular(10),
                              side: hasDraft
                                  ? BorderSide.none
                                  : BorderSide(color: palette.border),
                            ),
                          ),
                          icon: (_initializing || _sending)
                              ? SizedBox.square(
                                  dimension: 18,
                                  child: CircularProgressIndicator(
                                    strokeWidth: 2,
                                    color: palette.textMuted,
                                  ),
                                )
                              : const Icon(Icons.send, size: 18),
                          onPressed: _composerDisabled ? null : _sendMessage,
                        );
                      },
                    ),
                  ],
                ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ],
    );
    // Standalone (tests, deep links) still gets its own Scaffold; embedded
    // in the shell it is just the right-hand pane.
    if (widget.embedded) return body;
    return Scaffold(
      appBar: AppBar(title: const Text('Project Turing')),
      body: body,
    );
  }

  Widget _buildLoadEarlierBar(AppPalette palette) => Container(
    key: const ValueKey('chat-load-earlier-bar'),
    width: double.infinity,
    padding: const EdgeInsets.symmetric(horizontal: 28, vertical: 6),
    decoration: BoxDecoration(
      color: palette.surface,
      border: Border(bottom: BorderSide(color: palette.border)),
    ),
    child: Center(
      child: Material(
        color: palette.raised,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(20),
          side: BorderSide(color: palette.border, width: 1.25),
        ),
        child: InkWell(
          key: const Key('chat-load-earlier'),
          borderRadius: BorderRadius.circular(20),
          onTap: _loadingEarlierMessages ? null : _loadEarlierMessages,
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 5),
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                if (_loadingEarlierMessages)
                  SizedBox.square(
                    dimension: 13,
                    child: CircularProgressIndicator(
                      strokeWidth: 2,
                      color: palette.cyan,
                    ),
                  )
                else
                  Icon(Icons.history, size: 14, color: palette.cyan),
                const SizedBox(width: 7),
                Text(
                  _loadingEarlierMessages
                      ? 'Loading earlier messages...'
                      : 'Load earlier messages',
                  style: TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    ),
  );

  Widget _approvalCard(
    _PendingApproval approval, {
    bool scrollToBottomOnLoad = false,
  }) => ApprovalCard(
    key: ValueKey(
      '${approval.approvalId}:${_approvalReviewVersions[approval.approvalId] ?? 0}',
    ),
    approvalId: approval.approvalId,
    toolName: approval.toolName,
    requester: approval.requester,
    loadDetails: (refresh) => _loadApprovalDetails(approval, refresh),
    onDetailsLoaded: scrollToBottomOnLoad ? _scrollToBottomIfNearBottom : null,
    onApprove: (details) => _approve(approval, details),
    onDeny: () => _deny(approval),
    busy: _approvalsInFlight.contains(approval.approvalId),
  );

  /// Orders all delegations belonging to a root chat turn as a depth-first
  /// tree so brokered `team.ask` cards sit directly beneath the specialist that
  /// asked them.
  List<Delegation> _orderedDelegationsForTurn(String turnRunId) {
    final matching = _delegations.values
        .where((delegation) => delegation.turnRunId == turnRunId)
        .toList();
    if (matching.length <= 1) return matching;
    final byId = {for (final d in matching) d.delegationId: d};
    final children = <String, List<Delegation>>{};
    final roots = <Delegation>[];
    for (final d in matching) {
      if (d.askedByDelegationId.isNotEmpty &&
          byId.containsKey(d.askedByDelegationId)) {
        children.putIfAbsent(d.askedByDelegationId, () => []).add(d);
      } else {
        roots.add(d);
      }
    }
    final ordered = <Delegation>[];
    final visited = <String>{};
    void visit(Delegation d) {
      if (!visited.add(d.delegationId)) return;
      ordered.add(d);
      for (final child in children[d.delegationId] ?? const <Delegation>[]) {
        visit(child);
      }
    }

    for (final root in roots) {
      visit(root);
    }
    for (final d in matching) {
      visit(d);
    }
    return ordered;
  }

  /// The on-screen card of the task a relayed [approval] belongs to.
  Delegation? _cardFor(_PendingApproval approval) {
    if (approval.requester == null) return null;
    return _delegations.values
        .where(
          (delegation) =>
              delegation.matchesRunId(approval.runId) &&
              _delegationEntries.containsKey(delegation.turnRunId),
        )
        .firstOrNull;
  }

  bool _canDeleteMessage(_MessageEntry message) {
    if (_sessionDeleted) return false;
    if (message.messageId.isEmpty || message.messageId.startsWith('local_')) {
      return false;
    }
    if (message.contentType != 'text') return false;
    final runId = message.runId;
    if (runId != null && runId.isNotEmpty) {
      final state = _runStateReconciler.stateFor(runId);
      if (state != null && !state.isTerminal) {
        return false;
      }
    }
    return true;
  }

  Future<void> _confirmDeleteMessage(_MessageEntry message) async {
    final l10n = Localizations.of<AppLocalizations>(context, AppLocalizations);
    final title = l10n?.chatDeleteMessageDialogTitle ?? 'Delete message?';
    final body = message.isUser
        ? (l10n?.chatDeleteUserMessageDialogBody ??
              'Deleting this message withdraws the turn, removes it from search, deletes inbox proposals derived from it, and withdraws beliefs whose only evidence came from it.')
        : (l10n?.chatDeleteAssistantMessageDialogBody ??
              'Deleting this reply removes it from the conversation and search index while keeping your prompt.');
    final cancelLabel = l10n?.memoryCancelEditAction ?? 'Cancel';
    final confirmLabel = l10n?.memoryConfirmDeleteAction ?? 'Delete';

    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(title),
        content: Text(body),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: Text(cancelLabel),
          ),
          FilledButton(
            key: const Key('chat-delete-message-confirm'),
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: Text(confirmLabel),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    try {
      final result = await widget.apiClient.deleteMessage(
        sessionId: widget.sessionId,
        messageId: message.messageId,
      );
      if (!mounted) return;
      final removedIds = result.deletedMessageIds.isEmpty
          ? {message.messageId}
          : result.deletedMessageIds.toSet();
      final removedRunIds = _messages
          .whereType<_MessageEntry>()
          .where(
            (entry) =>
                !entry.isUser &&
                removedIds.contains(entry.messageId) &&
                entry.runId != null &&
                entry.runId!.isNotEmpty,
          )
          .map((entry) => entry.runId!)
          .toSet();
      final removedEntries = <_ChatEntry>[];
      setState(() {
        _messages.removeWhere((entry) {
          final shouldRemove = switch (entry) {
            _MessageEntry m => removedIds.contains(m.messageId),
            _ToolCallEntry t =>
              t.runId != null && removedRunIds.contains(t.runId),
            _RunNoticeEntry n =>
              n.runId != null && removedRunIds.contains(n.runId),
            _ApprovalOutcomeEntry a =>
              a.runId != null && removedRunIds.contains(a.runId),
            _RunStateCardEntry s => removedRunIds.contains(s.state.value.runId),
            _ => false,
          };
          if (shouldRemove) {
            removedEntries.add(entry);
            if (entry is _MessageEntry) {
              _assistantEntries.remove(entry.messageId);
              for (final att in entry.attachments) {
                _imageBytesCache.remove(att.attachmentId);
              }
            } else if (entry is _ToolCallEntry) {
              final key = _toolEntryKey(entry.runId, entry.toolCallId);
              if (identical(_toolEntries[key], entry)) {
                _toolEntries.remove(key);
              }
            } else if (entry is _ApprovalOutcomeEntry) {
              if (identical(_approvalOutcomeEntries[entry.approvalId], entry)) {
                _approvalOutcomeEntries.remove(entry.approvalId);
              }
            } else if (entry is _RunStateCardEntry) {
              if (identical(_runStateEntries[entry.state.value.runId], entry)) {
                _runStateEntries.remove(entry.state.value.runId);
              }
            }
          }
          return shouldRemove;
        });
      });
      WidgetsBinding.instance.addPostFrameCallback((_) {
        for (final entry in removedEntries) {
          entry.dispose();
        }
      });
    } catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(error.toString())),
      );
    }
  }

  Widget _delegationCard(Delegation delegation) {
    final relayed = _approvals
        .where(
          (approval) =>
              approval.requester != null &&
              delegation.matchesRunId(approval.runId),
        )
        .firstOrNull;
    return DelegationCard(
      key: ValueKey('delegation-${delegation.delegationId}'),
      delegation: delegation,
      cancelling: _cancellingDelegations.contains(delegation.delegationId),
      onCancel: delegation.isTerminal || _sessionDeleted
          ? null
          : () => _cancelDelegation(delegation),
      onViewWork: delegation.childSessionId.isEmpty
          ? null
          : () => _openDelegationTranscript(delegation),
      onInspectAudit:
          widget.onInspectAudit == null ||
              delegation.auditCorrelationId.isEmpty
          ? null
          : () => widget.onInspectAudit!(delegation.auditCorrelationId),
      deciding: _decidingDelegations.contains(delegation.delegationId),
      onAllowEgress: _sessionDeleted
          ? null
          : () => _allowDelegationEgress(delegation),
      onDeclineEgress: _sessionDeleted
          ? null
          : () => _declineDelegationEgress(delegation),
      approval: relayed != null
          ? _approvalCard(relayed)
          : _relayFailedApprovals.contains(delegation.approvalId)
          ? _approvalLoadFailure(delegation)
          : null,
    );
  }

  /// A waiting task's approval whose read failed: the task may send no
  /// further update while it waits, so reading it again is the user's.
  Widget _approvalLoadFailure(Delegation delegation) => Row(
    children: [
      Expanded(
        child: Text(
          'The approval ${delegation.specialist} asked for could not be '
          'loaded.',
        ),
      ),
      TextButton(
        onPressed: _syncDelegationApprovals,
        child: const Text('Load approval'),
      ),
    ],
  );

  Future<void> _loadVoiceCapabilities() async {
    try {
      final caps = await widget.apiClient.getVoiceCapabilities();
      if (!mounted) return;
      setState(() => _voiceCapabilities = caps);
    } on Exception {
      // Degrade cleanly to unavailable when voice is unsupported or unreachable.
    }
  }

  Future<PendingAttachmentInput?> _pickDesktopAttachment({
    bool audioOnly = false,
  }) async {
    if (audioOnly && widget.onCaptureAudio != null) {
      return widget.onCaptureAudio!();
    }
    if (!audioOnly && widget.onPickAttachment != null) {
      return widget.onPickAttachment!();
    }
    try {
      String? chosenPath;
      if (Platform.isMacOS) {
        final prompt = audioOnly
            ? 'Choose an audio file to transcribe locally'
            : 'Choose an image, audio, or document to attach';
        final result = await Process.run('osascript', [
          '-e',
          'POSIX path of (choose file with prompt "$prompt")',
        ]);
        if (result.exitCode == 0) {
          chosenPath = (result.stdout as String).trim();
        } else {
          final stderrText = '${result.stderr}'.toLowerCase();
          if (stderrText.contains('user canceled') ||
              stderrText.contains('-128')) {
            return null;
          }
          if (mounted) {
            ScaffoldMessenger.of(context).showSnackBar(
              const SnackBar(
                content: Text('Could not open the system file picker.'),
              ),
            );
          }
          return null;
        }
      } else if (Platform.isLinux) {
        final result = await Process.run('zenity', [
          '--file-selection',
          '--title=${audioOnly ? 'Choose audio file' : 'Choose attachment'}',
        ]);
        if (result.exitCode == 0) {
          chosenPath = (result.stdout as String).trim();
        } else if (result.exitCode == 1) {
          return null;
        } else {
          if (mounted) {
            ScaffoldMessenger.of(context).showSnackBar(
              const SnackBar(
                content: Text('Could not open the system file picker.'),
              ),
            );
          }
          return null;
        }
      }
      if (chosenPath == null || chosenPath.isEmpty) return null;
      final file = File(chosenPath);
      final bytes = await file.readAsBytes();
      final name = chosenPath.split(Platform.pathSeparator).last;
      return PendingAttachmentInput(
        displayName: name,
        bytes: bytes,
        retention: audioOnly
            ? AttachmentRetention.ephemeral
            : AttachmentRetention.unspecified,
      );
    } on Object catch (error) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Could not read selected file: $error')),
        );
      }
      return null;
    }
  }

  Future<void> _pickAndStageAttachment() async {
    final picked = await _pickDesktopAttachment();
    if (picked == null || !mounted) return;
    setState(() => _uploadingAttachment = true);
    try {
      final uploaded = await widget.apiClient.uploadAttachment(
        sessionId: widget.sessionId,
        displayName: picked.displayName,
        content: picked.bytes,
        declaredMimeType: picked.declaredMimeType,
        retention: picked.retention,
      );
      if (!mounted) return;
      // Do not cache pre-upload client bytes: thumbnails load the server's
      // EXIF-stripped canonical bytes via GetAttachment on demand.
      setState(() {
        _stagedAttachments.add(uploaded);
        _uploadingAttachment = false;
      });
    } on Exception catch (error) {
      if (!mounted) return;
      setState(() => _uploadingAttachment = false);
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Could not attach file: $error')),
      );
    }
  }

  Future<void> _removeStagedAttachment(Attachment att) async {
    setState(() {
      _stagedAttachments.removeWhere((a) => a.attachmentId == att.attachmentId);
      _imageBytesCache.remove(att.attachmentId);
    });
    try {
      await widget.apiClient.deleteAttachment(
        sessionId: widget.sessionId,
        attachmentId: att.attachmentId,
      );
    } on Exception {
      // Best-effort cleanup of staged attachment; maintenance loop also sweeps.
    }
  }

  bool get _anyVoiceOperationBusy =>
      _voiceBusy ||
      _voiceCaptureController.isTranscribing ||
      _audioPlaybackController.isBusy;

  bool get _shouldShowVoiceActivityBanner {
    final captureShowsOwnBar =
        _voiceCaptureController.phase != VoiceCapturePhase.idle &&
        _voiceCaptureController.phase != VoiceCapturePhase.transcribing;
    if (captureShowsOwnBar) return false;
    return _anyVoiceOperationBusy || _voiceBannerMessage != null;
  }

  String _activeVoiceBannerLabel(BuildContext context) {
    final l10n = Localizations.of<AppLocalizations>(context, AppLocalizations);
    if (_audioPlaybackController.isSynthesizing) {
      return l10n?.voiceSynthesizingLabel ?? 'Synthesizing speech locally…';
    }
    if (_audioPlaybackController.isPlaying) {
      final elapsed = formatVoiceDuration(_audioPlaybackController.elapsed);
      return l10n?.voicePlayingElapsedLabel(elapsed) ??
          'Playing local speech ($elapsed)';
    }
    if (_voiceCaptureController.isTranscribing) {
      return l10n?.voiceTranscribingLabel ?? 'Transcribing audio locally…';
    }
    return _voiceBannerMessage ??
        (l10n?.voiceTranscribingLabel ?? 'Local voice active…');
  }

  bool get _supportsAudioFileImport =>
      widget.onCaptureAudio != null ||
      (!kIsWeb && (Platform.isMacOS || Platform.isLinux));

  VoiceCancelToken _beginVoiceToken() {
    _stopActiveVoiceBeforeStarting();
    final token = VoiceCancelToken();
    _activeVoiceCancelToken = token;
    return token;
  }

  /// Stops any prior recording, transcription, or playback and resets shared
  /// composer busy flags so one voice action can never strand another's
  /// spinner or leave a microphone/RPC running orphaned.
  void _stopActiveVoiceBeforeStarting({bool stopPlayback = true}) {
    _activeVoiceCancelToken?.cancel();
    _activeVoiceCancelToken = null;
    if (_voiceCaptureController.isBusy) {
      unawaited(_voiceCaptureController.cancel());
    }
    if (stopPlayback && _audioPlaybackController.isBusy) {
      unawaited(_audioPlaybackController.stop());
    }
    _voiceBusy = false;
    _transcribingAttachmentId = null;
  }

  void _insertTranscriptForReview(
    String transcript, {
    required int durationMs,
    VoiceCaptureCapReason? capReason,
  }) {
    final l10n = mounted
        ? Localizations.of<AppLocalizations>(context, AppLocalizations)
        : null;
    final trimmed = transcript.trim();
    if (trimmed.isNotEmpty) {
      final existing = _controller.text.trim();
      _controller.text = existing.isEmpty ? trimmed : '$existing $trimmed';
      _controller.selection = TextSelection.collapsed(
        offset: _controller.text.length,
      );
      _composerFocusNode.requestFocus();
      if (capReason != null) {
        final reasonText = switch (capReason) {
          VoiceCaptureCapReason.maxDuration =>
            l10n?.voiceCapReasonDuration ?? 'maximum duration',
          VoiceCaptureCapReason.maxBytes =>
            l10n?.voiceCapReasonSize ?? '2 MB audio size',
        };
        _voiceBannerMessage =
            l10n?.voiceTranscribedCappedReviewBanner(reasonText, durationMs) ??
            'Recording reached the $reasonText limit. Transcribed locally ($durationMs ms) — review before sending.';
      } else {
        _voiceBannerMessage =
            l10n?.voiceTranscribedReviewBanner(durationMs) ??
            'Transcribed locally ($durationMs ms) — review before sending.';
      }
    } else {
      _voiceBannerMessage =
          l10n?.voiceNoSpeechDetected ?? 'No speech detected in audio clip.';
    }
  }

  Future<void> _transcribeStagedAttachment(Attachment att) async {
    final l10n = Localizations.of<AppLocalizations>(context, AppLocalizations);
    if (!_voiceCapabilities.sttAvailable) {
      setState(() {
        _voiceBannerMessage = _voiceCapabilities.statusDetail.isNotEmpty
            ? _voiceCapabilities.statusDetail
            : (l10n?.voiceNotConfiguredDetail ??
                  'Local voice is not configured.');
      });
      return;
    }
    final generation = ++_voiceGeneration;
    final cancelToken = _beginVoiceToken();
    setState(() {
      _voiceBusy = true;
      _transcribingAttachmentId = att.attachmentId;
      _voiceBannerMessage =
          l10n?.voiceTranscribingAttachmentLabel(att.displayName) ??
          'Transcribing ${att.displayName} locally…';
    });
    try {
      final result = await widget.apiClient.transcribeAudio(
        sessionId: widget.sessionId,
        attachmentId: att.attachmentId,
        cancelToken: cancelToken,
      );
      if (!mounted || generation != _voiceGeneration) return;
      setState(() {
        _voiceBusy = false;
        _transcribingAttachmentId = null;
        if (result.attachment != null) {
          final idx = _stagedAttachments.indexWhere(
            (a) => a.attachmentId == att.attachmentId,
          );
          if (idx >= 0) {
            _stagedAttachments[idx] = result.attachment!;
          }
        }
        _insertTranscriptForReview(
          result.transcript,
          durationMs: result.durationMs,
        );
      });
    } on Exception catch (error) {
      if (!mounted || generation != _voiceGeneration) return;
      setState(() {
        _voiceBusy = false;
        _transcribingAttachmentId = null;
        _voiceBannerMessage =
            l10n?.voiceTranscriptionFailed('$error') ??
            'Local transcription failed: $error';
      });
    }
  }

  Future<void> _handleVoiceButton() async {
    if (_voiceCaptureController.isRecording) {
      await _stopRecordingAndTranscribe();
      return;
    }
    if (_anyVoiceOperationBusy) {
      _cancelVoiceOperation();
      return;
    }
    final l10n = Localizations.of<AppLocalizations>(context, AppLocalizations);
    if (!_voiceCapabilities.sttAvailable) {
      setState(() {
        _voiceBannerMessage = _voiceCapabilities.statusDetail.isNotEmpty
            ? _voiceCapabilities.statusDetail
            : (l10n?.voiceNotConfiguredDetail ??
                  'Local voice is not configured.');
      });
      return;
    }
    // Preserve direct audio-capture callback compatibility when callers inject
    // `onCaptureAudio` without a live `VoiceCaptureController`.
    if (widget.onCaptureAudio != null &&
        widget.voiceCaptureController == null) {
      await _pickAndTranscribeAudioFile();
      return;
    }
    await _startLiveRecording();
  }

  Future<void> _handleVoiceHoldStart() async {
    if (_anyVoiceOperationBusy || _voiceCaptureController.isRecording) return;
    if (!_voiceCapabilities.sttAvailable) return;
    if (widget.onCaptureAudio != null &&
        widget.voiceCaptureController == null) {
      return;
    }
    _voiceHoldActive = true;
    final started = await _startLiveRecording();
    // If the user released or cancelled the hold gesture while permission
    // checks or recorder startup were still in flight, close the mic immediately
    // so recording can never continue unattended.
    if (!_voiceHoldActive || !mounted) {
      if (started || _voiceCaptureController.isRecording) {
        await _voiceCaptureController.cancel();
      }
    }
  }

  Future<void> _handleVoiceHoldEnd() async {
    _voiceHoldActive = false;
    if (_voiceCaptureController.isRequestingPermission) {
      await _voiceCaptureController.cancel();
      return;
    }
    if (_voiceCaptureController.isRecording) {
      await _stopRecordingAndTranscribe();
    }
  }

  Future<void> _handleVoiceHoldCancel() async {
    _voiceHoldActive = false;
    if (_voiceCaptureController.isRecording ||
        _voiceCaptureController.isRequestingPermission) {
      await _voiceCaptureController.cancel();
    }
  }

  Future<bool> _startLiveRecording() async {
    _stopActiveVoiceBeforeStarting();
    if (!mounted) return false;
    setState(() => _voiceBannerMessage = null);
    return _voiceCaptureController.startRecording();
  }

  Future<void> _cancelRecordingOnly() async {
    _voiceHoldActive = false;
    await _voiceCaptureController.cancel();
    if (!mounted) return;
    final l10n = Localizations.of<AppLocalizations>(context, AppLocalizations);
    setState(() {
      _voiceBannerMessage =
          l10n?.voiceOperationStopped ?? 'Voice operation stopped.';
    });
  }

  Future<void> _stopRecordingAndTranscribe() async {
    final clip = await _voiceCaptureController.stopRecording();
    if (clip == null || !mounted) return;
    await _transcribeCapturedClip(clip);
  }

  void _handleAutoCappedClip(RecordedAudioClip clip) {
    if (!mounted) return;
    unawaited(_transcribeCapturedClip(clip));
  }

  Future<void> _transcribeCapturedClip(RecordedAudioClip clip) async {
    final l10n = Localizations.of<AppLocalizations>(context, AppLocalizations);
    _stopActiveVoiceBeforeStarting();
    final generation = ++_voiceGeneration;
    setState(() {
      _voiceBannerMessage =
          l10n?.voiceTranscribingLabel ?? 'Transcribing audio locally…';
    });
    try {
      final result = await _voiceCaptureController.transcribeClip(
        clip: clip,
        transcribe: (captured, token) {
          _activeVoiceCancelToken = token;
          return widget.apiClient.transcribeAudio(
            sessionId: widget.sessionId,
            displayName: captured.displayName,
            declaredMimeType: captured.mimeType,
            audioContent: captured.bytes,
            stageAttachment: !widget.isAgentHarness,
            retention: AttachmentRetention.ephemeral,
            cancelToken: token,
          );
        },
      );
      if (!mounted || generation != _voiceGeneration || result == null) return;
      setState(() {
        if (result.attachment != null) {
          _stagedAttachments.add(result.attachment!);
        }
        _insertTranscriptForReview(
          result.transcript,
          durationMs: result.durationMs,
          capReason: clip.capReason,
        );
      });
    } on Exception catch (error) {
      if (!mounted || generation != _voiceGeneration) return;
      setState(() {
        _voiceBannerMessage =
            l10n?.voiceTranscriptionFailed('$error') ??
            'Local transcription failed: $error';
      });
    }
  }

  Future<void> _pickAndTranscribeAudioFile() async {
    _voiceCaptureController.clearFeedback();
    final picked = await _pickDesktopAttachment(audioOnly: true);
    if (picked == null || !mounted) return;
    final l10n = Localizations.of<AppLocalizations>(context, AppLocalizations);
    final generation = ++_voiceGeneration;
    final cancelToken = _beginVoiceToken();
    setState(() {
      _voiceBusy = true;
      _voiceBannerMessage =
          l10n?.voiceTranscribingLabel ?? 'Transcribing audio locally…';
    });
    try {
      final result = await widget.apiClient.transcribeAudio(
        sessionId: widget.sessionId,
        displayName: picked.displayName,
        declaredMimeType: picked.declaredMimeType,
        audioContent: picked.bytes,
        stageAttachment: !widget.isAgentHarness,
        retention: AttachmentRetention.ephemeral,
        cancelToken: cancelToken,
      );
      if (!mounted || generation != _voiceGeneration) return;
      setState(() {
        _voiceBusy = false;
        if (result.attachment != null) {
          _stagedAttachments.add(result.attachment!);
        }
        _insertTranscriptForReview(
          result.transcript,
          durationMs: result.durationMs,
        );
      });
    } on Exception catch (error) {
      if (!mounted || generation != _voiceGeneration) return;
      setState(() {
        _voiceBusy = false;
        _voiceBannerMessage =
            l10n?.voiceTranscriptionFailed('$error') ??
            'Local transcription failed: $error';
      });
    }
  }

  Future<void> _speakAssistantMessage(_MessageEntry entry) async {
    if (!_voiceCapabilities.ttsAvailable) return;
    final text = entry.content.value.trim();
    if (text.isEmpty) return;
    // Tapping the currently speaking message stops playback; otherwise cancel
    // any in-flight recording or transcription cleanly before starting speech.
    if (!_audioPlaybackController.isActiveForMessage(entry.messageId)) {
      _voiceHoldActive = false;
      _stopActiveVoiceBeforeStarting(stopPlayback: false);
    }
    final generation = ++_voiceGeneration;
    final outcome = await _audioPlaybackController.speakMessage(
      messageId: entry.messageId,
      synthesize: (token) {
        _activeVoiceCancelToken = token;
        return widget.apiClient.synthesizeSpeech(
          sessionId: widget.sessionId,
          text: text,
          cancelToken: token,
        );
      },
    );
    if (!mounted || generation != _voiceGeneration) return;
    final l10n = Localizations.of<AppLocalizations>(context, AppLocalizations);
    final sizeLabel = formatAttachmentBytes(
      _audioPlaybackController.lastAudioBytes,
    );
    setState(() {
      switch (outcome) {
        case AudioPlaybackOutcome.played:
          _voiceBannerMessage =
              l10n?.voicePlayedLocallyLabel(sizeLabel) ??
              'Speech played locally ($sizeLabel)';
        case AudioPlaybackOutcome.playbackUnavailable:
          _voiceBannerMessage =
              l10n?.voicePlaybackUnavailableLabel(sizeLabel) ??
              'Speech synthesized locally ($sizeLabel; local audio playback unavailable)';
        case AudioPlaybackOutcome.stopped:
          _voiceBannerMessage =
              l10n?.voiceOperationStopped ?? 'Voice operation stopped.';
        case AudioPlaybackOutcome.failed:
          _voiceBannerMessage =
              l10n?.voiceSpeechFailedLabel(
                _audioPlaybackController.errorDetail,
              ) ??
              'Local speech failed: ${_audioPlaybackController.errorDetail}';
      }
    });
  }

  void _cancelVoiceOperation() {
    _voiceHoldActive = false;
    _voiceGeneration++;
    _stopActiveVoiceBeforeStarting();
    final l10n = Localizations.of<AppLocalizations>(context, AppLocalizations);
    setState(() {
      _voiceBannerMessage =
          l10n?.voiceOperationStopped ?? 'Voice operation stopped.';
    });
  }

  Future<Uint8List?> _loadAttachmentImageBytes(String attachmentId) async {
    final cached = _imageBytesCache[attachmentId];
    if (cached != null) return cached;
    try {
      final loaded = await widget.apiClient.getAttachment(
        sessionId: widget.sessionId,
        attachmentId: attachmentId,
        includeContent: true,
      );
      if (!mounted) return null;
      _cacheImageBytes(attachmentId, loaded.bytes);
      return loaded.bytes;
    } on Exception {
      return null;
    }
  }

  void _cacheImageBytes(String attachmentId, Uint8List bytes) {
    if (_imageBytesCache.length >= 24) {
      _imageBytesCache.remove(_imageBytesCache.keys.first);
    }
    _imageBytesCache[attachmentId] = bytes;
  }

  static bool _stringListEquals(List<String> a, List<String> b) {
    if (a.length != b.length) return false;
    for (var i = 0; i < a.length; i++) {
      if (a[i] != b[i]) return false;
    }
    return true;
  }

  /// Reads the durable cards once, at startup. A server without the read API,
  /// or with the team switched off, refuses it; the replayed events then
  /// build whatever cards there are.
  Future<void> _loadDelegations() async {
    final List<Delegation> delegations;
    try {
      delegations = await widget.apiClient.listDelegations(
        parentSessionId: widget.sessionId,
      );
    } on Exception {
      return;
    }
    if (!mounted) return;
    setState(() {
      _delegationsLoaded = true;
      for (final delegation in delegations) {
        _delegations[delegation.delegationId] = delegation;
      }
      _placeDelegations();
    });
    _syncDelegationApprovals();
  }

  void _applyDelegationEvent(TuringEvent event) {
    final watermark = _replayWatermarkSequence;
    final replayed = watermark != null && event.sequence <= watermark;
    if (replayed && _delegationsLoaded) return;
    final id = _asString(event.payload['delegationId']);
    if (id == null) return;
    final current = _delegations[id];
    final next = Delegation.fromEvent(current, event.payload);
    if (next == null || identical(next, current)) return;
    setState(() {
      _delegations[id] = next;
      _placeDelegations();
    });
    _syncDelegationApprovals();
    // A task's end can write a notice that tasks were stopped, or the join
    // and its answer; both are messages this screen does not have yet. Even
    // a card the startup read already showed ended may have ended after the
    // history read, so a live terminal event always asks.
    if (!replayed && next.isTerminal) _requireCoalescedResync();
  }

  /// Gives each asking turn whose answer is on screen its one entry of cards,
  /// right after the turn's last answer row and that row's own tool and
  /// notice rows — where reopening puts them. A turn whose answer is not
  /// loaded yet gets its entry once it is, and an entry follows its turn when
  /// a later row of the same answer streams in below it.
  ///
  /// Must be called from inside a `setState`.
  void _placeDelegations() {
    final runIds = {
      for (final delegation in _delegations.values) delegation.turnRunId,
    };
    for (final runId in runIds) {
      final assistantIndex = _assistantEntryIndexForRun(runId);
      if (assistantIndex == null) continue;
      final anchor = _messages[assistantIndex] as _MessageEntry;
      final existing = _delegationEntries[runId];
      if (existing != null) _messages.remove(existing);
      final entry = existing ?? _DelegationsEntry(runId);
      _delegationEntries[runId] = entry;
      _messages.insert(_runStateCardInsertionIndex(runId, anchor), entry);
    }
  }

  /// Puts the approval each waiting task names on its card, and takes off any
  /// its task no longer names. The task's own conversation carries the
  /// approval's events, so its card's state is what this screen follows.
  void _syncDelegationApprovals() {
    final waiting = {
      for (final delegation in _delegations.values)
        if (delegation.state == 'waiting_approval' &&
            delegation.approvalId.isNotEmpty)
          delegation.approvalId: delegation,
    };
    final stale = _approvals
        .where(
          (approval) =>
              approval.requester != null &&
              !waiting.containsKey(approval.approvalId),
        )
        .map((approval) => approval.approvalId)
        .toList();
    setState(() {
      _relayFailedApprovals.removeWhere(
        (approvalId) => !waiting.containsKey(approvalId),
      );
    });
    if (stale.isNotEmpty) {
      setState(() {
        for (final approvalId in stale) {
          _approvals.removeWhere((item) => item.approvalId == approvalId);
          _approvalsInFlight.remove(approvalId);
          _approvalReviewVersions.remove(approvalId);
          _clearApprovalActionFailureFor(approvalId);
        }
      });
    }
    for (final delegation in waiting.values) {
      if (_isApprovalPending(delegation.approvalId) ||
          !_relayingApprovals.add(delegation.approvalId)) {
        continue;
      }
      unawaited(_relayApproval(delegation));
    }
  }

  Future<void> _relayApproval(Delegation delegation) async {
    final approvalId = delegation.approvalId;
    try {
      final details = await widget.apiClient.getApprovalDetails(approvalId);
      final current = _delegations[delegation.delegationId];
      // Only a decision still open, on the task's own run, that the task
      // still waits on: an approval already decided reaches this read while
      // the task's next update is on its way.
      if (!mounted ||
          _sessionDeleted ||
          current == null ||
          current.state != 'waiting_approval' ||
          current.approvalId != approvalId ||
          details.approvalId != approvalId ||
          details.sessionId != delegation.childSessionId ||
          !delegation.matchesRunId(details.runId) ||
          details.status != 'pending' ||
          _isApprovalPending(approvalId)) {
        return;
      }
      setState(
        () => _approvals.add(
          _PendingApproval(
            approvalId: approvalId,
            toolName: details.toolName,
            runId: details.runId,
            sessionId: delegation.childSessionId,
            requester: delegation.specialist,
          ),
        ),
      );
      _relayFailedApprovals.remove(approvalId);
    } on Exception {
      // The task's next update may be a long way off, so its card offers to
      // read the approval again.
      if (mounted) setState(() => _relayFailedApprovals.add(approvalId));
    } finally {
      _relayingApprovals.remove(approvalId);
    }
  }

  Future<void> _cancelDelegation(Delegation delegation) async {
    if (_cancellingDelegations.contains(delegation.delegationId)) return;
    setState(() => _cancellingDelegations.add(delegation.delegationId));
    String? problem;
    try {
      // The specialist's own run, as the user: its join says "cancelled by
      // you". The card follows from the task's next update.
      final receipt = await widget.apiClient.cancelRun(
        sessionId: delegation.childSessionId,
        runId: delegation.cancelRunId,
        idempotencyKey: _newIdempotencyKey('cancel'),
      );
      problem = switch (receipt.result) {
        CancelRunResult.accepted || CancelRunResult.alreadyTerminal => null,
        CancelRunResult.unavailable =>
          '${delegation.specialist}\'s task can no longer be cancelled.',
        CancelRunResult.unknown =>
          'Could not cancel ${delegation.specialist}\'s task. Try again.',
      };
    } on Exception {
      problem = 'Could not cancel ${delegation.specialist}\'s task. Try again.';
    } finally {
      if (mounted) {
        setState(() => _cancellingDelegations.remove(delegation.delegationId));
      }
    }
    if (problem != null && mounted) {
      ScaffoldMessenger.maybeOf(
        context,
      )?.showSnackBar(SnackBar(content: Text(problem)));
    }
  }

  /// Shows what the task's tools may send and where, and records the user's
  /// consent if they allow it. The card follows from the task's next update.
  Future<void> _allowDelegationEgress(Delegation delegation) async {
    await _decideDelegationEgress(delegation, () async {
      final RemoteEgressDisclosure disclosure;
      try {
        disclosure = await widget.apiClient.prepareDelegationEgress(
          delegationId: delegation.delegationId,
        );
      } on Exception catch (error) {
        return _consentProblem(
          "Could not open ${delegation.specialist}'s request",
          error,
        );
      }
      if (!mounted) return null;
      final allowed = await showRemoteEgressDialog(
        context,
        disclosure,
        requester: delegation.specialist,
      );
      if (!allowed || !mounted) return null;
      return _recordDelegationEgress(
        delegation,
        RemoteEgressConsent(
          challenge: disclosure.challenge,
          acknowledgedDataCategories: disclosure.dataCategories,
        ),
      );
    });
  }

  Future<void> _declineDelegationEgress(Delegation delegation) =>
      _decideDelegationEgress(
        delegation,
        () => _recordDelegationEgress(delegation, null),
      );

  Future<String?> _recordDelegationEgress(
    Delegation delegation,
    RemoteEgressConsent? consent,
  ) async {
    try {
      final decided = await widget.apiClient.decideDelegationEgress(
        delegationId: delegation.delegationId,
        consent: consent,
      );
      _applyDecidedDelegation(decided);
      return null;
    } on Exception catch (error) {
      return _consentProblem(
        "Could not record your decision for ${delegation.specialist}'s task",
        error,
      );
    }
  }

  /// The orchestrator's answer to a decision, so the card follows it even if
  /// the task's update is late or lost. It applies only while the card still
  /// waits for consent: an update that already moved the task on is newer.
  void _applyDecidedDelegation(Delegation decided) {
    final current = _delegations[decided.delegationId];
    if (!mounted || current == null || !current.waitingForConsent) return;
    setState(() {
      _delegations[decided.delegationId] = decided;
      _placeDelegations();
    });
    _syncDelegationApprovals();
    if (decided.isTerminal) _requireCoalescedResync();
  }

  /// A refusal the orchestrator explains — the task changed, or stopped
  /// waiting — is shown in its words; anything else is not echoed.
  static String _consentProblem(String lead, Exception error) =>
      error is TuringApiException && error.code == 'failed_precondition'
      ? '$lead: ${error.message}'
      : '$lead. Try again.';

  /// Runs one consent decision for [delegation] at a time, and reports the
  /// problem [decide] returns, if any.
  Future<void> _decideDelegationEgress(
    Delegation delegation,
    Future<String?> Function() decide,
  ) async {
    if (_decidingDelegations.contains(delegation.delegationId)) return;
    setState(() => _decidingDelegations.add(delegation.delegationId));
    String? problem;
    try {
      problem = await decide();
    } finally {
      if (mounted) {
        setState(() => _decidingDelegations.remove(delegation.delegationId));
      }
    }
    if (problem != null && mounted) {
      ScaffoldMessenger.maybeOf(
        context,
      )?.showSnackBar(SnackBar(content: Text(problem)));
    }
  }

  void _openDelegationTranscript(Delegation delegation) {
    final onInspectAudit = widget.onInspectAudit;
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (routeContext) => DelegationTranscriptScreen(
          delegation: delegation,
          apiClient: widget.apiClient,
          onInspectAudit:
              onInspectAudit == null || delegation.auditCorrelationId.isEmpty
              ? null
              : () {
                  Navigator.of(routeContext).pop();
                  onInspectAudit(delegation.auditCorrelationId);
                },
        ),
      ),
    );
  }

  void _showDelegations(List<Delegation> delegations) {
    final onInspectAudit = widget.onInspectAudit;
    showModalBottomSheet<void>(
      context: context,
      showDragHandle: true,
      builder: (sheetContext) => ListView(
        shrinkWrap: true,
        padding: const EdgeInsets.fromLTRB(16, 0, 16, 16),
        children: [
          for (final delegation in delegations)
            DelegationCard(
              delegation: delegation,
              onViewWork: delegation.childSessionId.isEmpty
                  ? null
                  : () {
                      // Dismiss the helper sheet before pushing the transcript
                      // so tapping Audit from the transcript cannot leave an
                      // orphaned sheet over AuditPage after ChatScreen unmounts.
                      Navigator.of(sheetContext).pop();
                      _openDelegationTranscript(delegation);
                    },
              onInspectAudit:
                  onInspectAudit == null ||
                      delegation.auditCorrelationId.isEmpty
                  ? null
                  : () {
                      Navigator.of(sheetContext).pop();
                      onInspectAudit(delegation.auditCorrelationId);
                    },
            ),
        ],
      ),
    );
  }

  bool _isElicitationRenderedOnOpCard(McpElicitationRequest elicitation) {
    if (elicitation.operationId.isEmpty) return false;
    final op = _remoteOperations[elicitation.operationId];
    if (op == null || !op.isWaitingInput) return false;
    if (op.pendingElicitationId != elicitation.elicitationId) return false;
    return _remoteOperationEntries.containsKey(op.parentRunId);
  }

  Widget _elicitationCard(
    McpElicitationRequest request, {
    required bool embedded,
  }) {
    return ElicitationFormCard(
      key: ValueKey('elicitation-${request.elicitationId}'),
      request: request,
      embedded: embedded,
      busy:
          _sessionDeleted ||
          _submittingElicitations.contains(request.elicitationId),
      onSubmit: (answers, acknowledged) =>
          _submitElicitation(request, answers, acknowledged),
      onDecline: () => _declineElicitation(request),
    );
  }

  Widget _remoteOperationCard(RemoteOperation operation) {
    Widget? embeddedForm;
    var waitingForUrl = false;
    if (operation.isWaitingInput) {
      final pending = _elicitations[operation.pendingElicitationId];
      if (pending != null && pending.isPending) {
        waitingForUrl = pending.isUrlMode;
        embeddedForm = _elicitationCard(pending, embedded: true);
      }
    }
    return RemoteOperationCard(
      key: ValueKey('remote-op-${operation.operationId}'),
      operation: operation,
      cancelling: _cancellingRemoteOperations.contains(operation.operationId),
      elicitation: embeddedForm,
      waitingForUrl: waitingForUrl,
      onCancel: !operation.canCancel || _sessionDeleted
          ? null
          : () => _cancelRemoteOperation(operation),
    );
  }

  Future<void> _loadPendingElicitations() async {
    final List<McpElicitationRequest> list;
    try {
      list = await widget.apiClient.listPendingElicitations(
        sessionId: widget.sessionId,
      );
    } on Exception {
      return;
    }
    if (!mounted) return;
    setState(() {
      _elicitationsLoaded = true;
      for (final item in list) {
        if (item.isPending &&
            !_resolvedElicitationIds.contains(item.elicitationId)) {
          _elicitations[item.elicitationId] = item;
        }
      }
    });
  }

  Future<void> _fetchElicitation(
    String elicitationId, {
    String operationId = '',
  }) async {
    if (elicitationId.isEmpty ||
        _resolvedElicitationIds.contains(elicitationId) ||
        !_loadingElicitations.add(elicitationId)) {
      return;
    }
    try {
      final fetched = await widget.apiClient.getElicitation(
        elicitationId: elicitationId,
      );
      if (!mounted) return;
      if (_resolvedElicitationIds.contains(elicitationId)) {
        return;
      }
      if (fetched.isPending) {
        setState(() => _elicitations[elicitationId] = fetched);
      } else {
        _resolvedElicitationIds.add(elicitationId);
        setState(() => _elicitations.remove(elicitationId));
        final opId = operationId.isNotEmpty ? operationId : fetched.operationId;
        if (opId.isNotEmpty) {
          unawaited(_refreshRemoteOperationOnce(opId));
        }
      }
    } on Exception {
      // Best effort; the user can also answer from the Needs-you queue.
    } finally {
      _loadingElicitations.remove(elicitationId);
    }
  }

  Future<void> _refreshRemoteOperationOnce(String operationId) async {
    try {
      final latest = await widget.apiClient.getRemoteOperation(
        operationId: operationId,
      );
      if (!mounted) return;
      setState(() {
        _remoteOperations[operationId] = RemoteOperation.merge(
          _remoteOperations[operationId],
          latest,
        );
        _placeRemoteOperations();
      });
    } on Exception {
      // Ignore refresh failures on silent/offline paths.
    }
  }

  void _applyElicitationEvent(TuringEvent event) {
    final watermark = _replayWatermarkSequence;
    final replayed = watermark != null && event.sequence <= watermark;
    if (replayed && _elicitationsLoaded) return;
    final id = _asString(event.payload['elicitationId']);
    if (id == null || id.isEmpty) return;
    if (event.type == 'mcp.elicitation.resolved') {
      _resolvedElicitationIds.add(id);
      if (_elicitations.containsKey(id)) {
        setState(() => _elicitations.remove(id));
      }
      return;
    }
    if (_resolvedElicitationIds.contains(id)) return;
    final opId = _asString(event.payload['operationId']) ?? '';
    unawaited(_fetchElicitation(id, operationId: opId));
  }

  Future<void> _submitElicitation(
    McpElicitationRequest request,
    Map<String, Map<String, dynamic>> answers,
    bool egressAcknowledged,
  ) async {
    if (!_submittingElicitations.add(request.elicitationId)) return;
    setState(() {});
    try {
      await widget.apiClient.submitElicitationResponse(
        elicitationId: request.elicitationId,
        answers: request.isUrlMode ? const {} : answers,
        egressAcknowledged: egressAcknowledged,
        urlCompleted: request.isUrlMode,
      );
      if (!mounted) return;
      _resolvedElicitationIds.add(request.elicitationId);
      setState(() => _elicitations.remove(request.elicitationId));
      if (request.operationId.isNotEmpty) {
        unawaited(_refreshRemoteOperationOnce(request.operationId));
      }
    } finally {
      _submittingElicitations.remove(request.elicitationId);
      if (mounted) setState(() {});
    }
  }

  Future<void> _declineElicitation(McpElicitationRequest request) async {
    if (!_submittingElicitations.add(request.elicitationId)) return;
    setState(() {});
    try {
      await widget.apiClient.declineElicitation(
        elicitationId: request.elicitationId,
      );
      if (!mounted) return;
      _resolvedElicitationIds.add(request.elicitationId);
      setState(() => _elicitations.remove(request.elicitationId));
      if (request.operationId.isNotEmpty) {
        unawaited(_refreshRemoteOperationOnce(request.operationId));
      }
    } finally {
      _submittingElicitations.remove(request.elicitationId);
      if (mounted) setState(() {});
    }
  }

  /// Reads the durable remote MCP operations once at startup. Servers or test
  /// fakes without the RPC refuse it; replayed events then build any cards.
  Future<void> _loadRemoteOperations() async {
    final List<RemoteOperation> operations;
    try {
      operations = await widget.apiClient.listRemoteOperations(
        sessionId: widget.sessionId,
      );
    } on Exception {
      return;
    }
    if (!mounted) return;
    setState(() {
      _remoteOperationsLoaded = true;
      for (final operation in operations) {
        _remoteOperations[operation.operationId] = RemoteOperation.merge(
          _remoteOperations[operation.operationId],
          operation,
        );
      }
      _placeRemoteOperations();
    });
    for (final op in _remoteOperations.values) {
      if (op.isWaitingInput &&
          !_elicitations.containsKey(op.pendingElicitationId) &&
          !_resolvedElicitationIds.contains(op.pendingElicitationId)) {
        unawaited(
          _fetchElicitation(
            op.pendingElicitationId,
            operationId: op.operationId,
          ),
        );
      }
    }
  }

  void _applyRemoteOperationEvent(TuringEvent event) {
    final watermark = _replayWatermarkSequence;
    final replayed = watermark != null && event.sequence <= watermark;
    if (replayed && _remoteOperationsLoaded) return;
    final id = _asString(event.payload['operationId']);
    if (id == null || id.isEmpty) return;
    final current = _remoteOperations[id];
    final next = RemoteOperation.fromEvent(current, event.payload);
    if (next == null || identical(next, current)) return;
    setState(() {
      _remoteOperations[id] = next;
      _placeRemoteOperations();
    });
    if (next.isWaitingInput &&
        !_elicitations.containsKey(next.pendingElicitationId) &&
        !_resolvedElicitationIds.contains(next.pendingElicitationId)) {
      unawaited(
        _fetchElicitation(
          next.pendingElicitationId,
          operationId: next.operationId,
        ),
      );
    }
    if (!replayed && next.isTerminal) _requireCoalescedResync();
  }

  /// Places one [_RemoteOperationsEntry] per asking turn whose answer row is
  /// on screen, right after any [_DelegationsEntry] for that same turn.
  /// Must be called inside `setState`.
  void _placeRemoteOperations() {
    final runIds = {
      for (final op in _remoteOperations.values) op.parentRunId,
    };
    for (final runId in runIds) {
      final assistantIndex = _assistantEntryIndexForRun(runId);
      if (assistantIndex == null) continue;
      final anchor = _messages[assistantIndex] as _MessageEntry;
      final existing = _remoteOperationEntries[runId];
      if (existing != null) _messages.remove(existing);
      final entry = existing ?? _RemoteOperationsEntry(runId);
      _remoteOperationEntries[runId] = entry;
      var insertAt = _runStateCardInsertionIndex(runId, anchor);
      final delegationsEntry = _delegationEntries[runId];
      if (delegationsEntry != null) {
        final delegationIndex = _messages.indexOf(delegationsEntry);
        if (delegationIndex >= 0 && delegationIndex + 1 > insertAt) {
          insertAt = delegationIndex + 1;
        }
      }
      _messages.insert(insertAt, entry);
    }
  }

  Future<void> _cancelRemoteOperation(RemoteOperation operation) async {
    if (_cancellingRemoteOperations.contains(operation.operationId)) return;
    setState(() => _cancellingRemoteOperations.add(operation.operationId));
    String? notice;
    try {
      final receipt = await widget.apiClient.cancelRemoteOperation(
        operationId: operation.operationId,
      );
      if (!mounted) return;
      final merged = RemoteOperation.merge(
        _remoteOperations[operation.operationId],
        receipt.operation,
      );
      setState(() {
        _remoteOperations[operation.operationId] = merged;
        _placeRemoteOperations();
      });
      if (merged.isTerminal) _requireCoalescedResync();
      if (receipt.receiptSummary.isNotEmpty) {
        notice = receipt.receiptSummary;
      }
    } on Exception {
      notice =
          'Could not cancel ${operation.toolLabel}. Check the card and try again.';
    } finally {
      if (mounted) {
        setState(
          () => _cancellingRemoteOperations.remove(operation.operationId),
        );
      }
    }
    if (notice != null && mounted) {
      ScaffoldMessenger.maybeOf(
        context,
      )?.showSnackBar(SnackBar(content: Text(notice)));
    }
  }

  void _showRemoteOperations(List<RemoteOperation> operations) {
    showModalBottomSheet<void>(
      context: context,
      showDragHandle: true,
      builder: (sheetContext) => ListView(
        shrinkWrap: true,
        padding: const EdgeInsets.fromLTRB(16, 0, 16, 16),
        children: [
          for (final operation in operations)
            RemoteOperationCard(operation: operation),
        ],
      ),
    );
  }

  /// Whether [approvalId] is still present in [_approvals] — i.e. still
  /// pending a decision, as opposed to already resolved by ANY means (an
  /// approve, a deny, an expiry, or a consumption) via the event stream.
  /// Read by [_approve]/[_deny]'s own `catch` (round 12, finding 1): the
  /// event stream is authoritative over a decision RPC's own outcome, so a
  /// rejection for an approval that the stream already resolved while the
  /// RPC was in flight must be ignored rather than recorded as a fresh
  /// failure.
  bool _isApprovalPending(String approvalId) =>
      _approvals.any((item) => item.approvalId == approvalId);

  /// Removes [approvalId] from [_approvalActionFailedApprovalIds] — a no-op
  /// if it is not a member. Scoped to exactly this one id (round 12,
  /// finding 2) so resolving or retrying one approval never hides a
  /// decision-failure banner still owed to a DIFFERENT approval also
  /// pending on screen — see that field's own doc. Called both when a NEW
  /// decision attempt starts for this approval ([_approve]/[_deny],
  /// clearing their own stale failure right away, even before the new
  /// attempt itself resolves) and when the approval is resolved by ANY
  /// means via the event stream ([_clearApproval]). Must be called from
  /// inside a `setState`.
  void _clearApprovalActionFailureFor(String approvalId) {
    _approvalActionFailedApprovalIds.remove(approvalId);
  }

  Future<ApprovalDetails> _loadApprovalDetails(
    _PendingApproval approval,
    bool refresh,
  ) async {
    final details = await widget.apiClient.getApprovalDetails(
      approval.approvalId,
      refreshPreview: refresh,
    );
    if (!mounted ||
        _sessionDeleted ||
        !_isApprovalPending(approval.approvalId) ||
        details.approvalId != approval.approvalId ||
        details.sessionId != approval.sessionId ||
        details.runId != approval.runId ||
        details.toolName != approval.toolName) {
      throw const TuringApiException(
        code: 'approval_unavailable',
        message: 'This approval is no longer available',
      );
    }
    return details;
  }

  Future<void> _approve(
    _PendingApproval approval,
    ApprovalDetails details,
  ) async {
    // Approve and Deny are mutually exclusive outcomes for the SAME
    // approval, so a duplicate tap or the other action racing an
    // already-in-flight decision for this one must be refused here, not
    // just at the button's own disabled state — the same reasoning
    // `_sendMessage` applies to its own `_composerDisabled` guard.
    if (_sessionDeleted ||
        !_isApprovalPending(approval.approvalId) ||
        _approvalsInFlight.contains(approval.approvalId) ||
        details.approvalId != approval.approvalId ||
        details.runId != approval.runId ||
        details.sessionId != approval.sessionId ||
        !details.canApproveAt(DateTime.now())) {
      return;
    }
    setState(() {
      _approvalsInFlight.add(approval.approvalId);
      _clearApprovalActionFailureFor(approval.approvalId);
    });
    // Left unguarded, this `await` rejecting is an unhandled Future error —
    // the same hazard `_sendMessage` guards against, and just as reachable:
    // the backend can reject this decision (an already-resolved approval, a
    // dropped connection, ...) for reasons this client cannot always
    // prevent. `GrpcError`/[TuringApiException] both `implements Exception`,
    // so `on Exception` catches exactly this RPC failure boundary.
    try {
      await widget.apiClient.approveReviewedApproval(details);
      if (!mounted) return;
      setState(() {
        _approvals.removeWhere(
          (item) => item.approvalId == approval.approvalId,
        );
        _approvalsInFlight.remove(approval.approvalId);
        _approvalReviewVersions.remove(approval.approvalId);
        // Provably a no-op today: a fresh attempt always clears its own id
        // right away (above, before this `await`), and `_approvalsInFlight`
        // blocks any OTHER concurrent attempt for the same id from
        // re-adding it before this one finishes. Kept anyway so this
        // success path stays explicitly self-consistent — mirroring
        // `_clearApproval` — rather than relying on that invariant holding
        // across future changes.
        _clearApprovalActionFailureFor(approval.approvalId);
      });
    } on Exception catch (_) {
      if (!mounted) return;
      setState(() {
        _approvalsInFlight.remove(approval.approvalId);
        // A stream lifecycle event may have ALREADY resolved (or otherwise
        // removed) this very approval — e.g. it expired, or another client
        // decided it — WHILE the `await` above was still outstanding; see
        // `_clearApproval`, which is authoritative and runs the moment that
        // event arrives, regardless of this RPC's own eventual outcome
        // (round 12, finding 1). This rejection landing only now, for an
        // approval no longer even pending, must not resurrect a notice for
        // it. Only when the approval is STILL pending does the failure
        // belong on screen: its card stays in `_approvals` so it remains
        // actionable — the decision was never confirmed, so removing it
        // here would silently drop the user's request instead of letting
        // them retry it. The notice is generic and never echoes the raw
        // error — see `_approvalActionFailedNotice`'s own doc.
        if (_isApprovalPending(approval.approvalId)) {
          _approvalActionFailedApprovalIds.add(approval.approvalId);
          _approvalReviewVersions.update(
            approval.approvalId,
            (version) => version + 1,
            ifAbsent: () => 1,
          );
        }
      });
    }
  }

  Future<void> _deny(_PendingApproval approval) async {
    if (_sessionDeleted ||
        !_isApprovalPending(approval.approvalId) ||
        _approvalsInFlight.contains(approval.approvalId)) {
      return;
    }
    setState(() {
      _approvalsInFlight.add(approval.approvalId);
      _clearApprovalActionFailureFor(approval.approvalId);
    });
    try {
      await widget.apiClient.denyApproval(approval.approvalId);
      if (!mounted) return;
      setState(() {
        _approvals.removeWhere(
          (item) => item.approvalId == approval.approvalId,
        );
        _approvalsInFlight.remove(approval.approvalId);
        _approvalReviewVersions.remove(approval.approvalId);
        // See `_approve`'s own success path for why this is a provable
        // no-op, kept only for explicit self-consistency.
        _clearApprovalActionFailureFor(approval.approvalId);
      });
    } on Exception catch (_) {
      if (!mounted) return;
      setState(() {
        _approvalsInFlight.remove(approval.approvalId);
        // See `_approve`'s own `catch` for why this is conditional on the
        // approval still being pending (round 12, finding 1).
        if (_isApprovalPending(approval.approvalId)) {
          _approvalActionFailedApprovalIds.add(approval.approvalId);
        }
      });
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    _activeVoiceCancelToken?.cancel();
    _activeVoiceCancelToken = null;
    _voiceCaptureController.removeListener(_onVoiceControllerChanged);
    if (_voiceCaptureController.onAutoCapReached == _handleAutoCappedClip) {
      _voiceCaptureController.onAutoCapReached = null;
    }
    if (_ownsVoiceCaptureController) {
      _voiceCaptureController.dispose();
    } else if (_voiceCaptureController.isRecording ||
        _voiceCaptureController.isRequestingPermission) {
      unawaited(_voiceCaptureController.cancel());
    }
    _audioPlaybackController.removeListener(_onVoiceControllerChanged);
    if (_ownsAudioPlaybackController) {
      _audioPlaybackController.dispose();
    }
    _subscription?.cancel();
    // The instance captured at mount, not widget.eventSource: if the host
    // rebuilt with a different source, widget.eventSource is one this screen
    // never connected to, and closing THAT would leave the live channel open
    // forever while shutting down an unused one.
    _eventSource.close();
    for (final control in _runCancellations.values) {
      control.dispose();
    }
    for (final entry in _messages) {
      entry.dispose();
    }
    _controller.removeListener(_discardRetryForEditedText);
    _controller.dispose();
    _composerFocusNode.dispose();
    _scrollController.removeListener(_updateLoadEarlierVisibility);
    _scrollController.dispose();
    super.dispose();
  }
}

class _RetryableSend {
  const _RetryableSend(
    this.content,
    this.modelProvider,
    this.idempotencyKey,
    this.attempt,
    this.remoteEgressConsent,
    this.memoryControl, [
    this.attachmentIds = const [],
    this.localEngineId,
  ]);

  final String content;
  final String modelProvider;
  final String idempotencyKey;
  final _MessageEntry attempt;
  final RemoteEgressConsent? remoteEgressConsent;
  final MemoryControl? memoryControl;
  final List<String> attachmentIds;
  final String? localEngineId;
}

class _ChatMessageTile extends StatelessWidget {
  const _ChatMessageTile({
    required this.entry,
    this.onDeleteMessage,
    this.loadImageBytes,
    this.onSpeakMessage,
    this.isSynthesizingMessage = false,
    this.isPlayingMessage = false,
    this.playbackElapsed = Duration.zero,
  });

  final _ChatEntry entry;
  final VoidCallback? onDeleteMessage;
  final Future<Uint8List?> Function(String attachmentId)? loadImageBytes;
  final VoidCallback? onSpeakMessage;
  final bool isSynthesizingMessage;
  final bool isPlayingMessage;
  final Duration playbackElapsed;

  @override
  Widget build(BuildContext context) {
    switch (entry) {
      case _MessageEntry message
          when message.contentType == 'delegation_results':
        return _TeamResultsRow(content: message.content.value);
      case _MessageEntry message
          when message.contentType == 'delegation_notice':
        return RunNoticeCard(note: message.content.value);
      case _MessageEntry message
          when message.contentType == 'integration_uncertain':
        return _IntegrationUncertainNoticeCard(content: message.content.value);
      case _MessageEntry message
          when message.contentType == 'watch_event':
        return _WatchEventCard(content: message.content.value);
      case _MessageEntry message:
        return _MessageBubble(
          entry: message,
          onDelete: onDeleteMessage,
          loadImageBytes: loadImageBytes,
          onSpeak: onSpeakMessage,
          isSynthesizing: isSynthesizingMessage,
          isPlaying: isPlayingMessage,
          playbackElapsed: playbackElapsed,
        );
      case _DelegationsEntry _:
      case _RemoteOperationsEntry _:
        // Rendered by the screen itself, which owns the cards' actions.
        return const SizedBox.shrink();
      case _ToolCallEntry tool:
        return ValueListenableBuilder<_ToolCallState>(
          valueListenable: tool.state,
          builder: (context, state, _) => ToolCallCard(
            toolName: state.toolName,
            serverName: state.serverName,
            status: state.status,
            error: state.error,
          ),
        );
      case _RunNoticeEntry notice:
        final category = notice.category;
        return category != null
            ? RunNoticeCard.localized(
                category: category,
                attempt: notice.attempt,
                maxAttempts: notice.maxAttempts,
              )
            : RunNoticeCard(note: notice.note!);
      case _ApprovalOutcomeEntry approval:
        return ValueListenableBuilder<TranscriptApprovalStatus>(
          valueListenable: approval.status,
          builder: (context, status, _) =>
              ApprovalOutcomeRow(toolName: approval.toolName, status: status),
        );
      case _RunFailureEntry failure:
        return RunFailureCard(reason: failure.reason);
      case _RunCancelledEntry cancelled:
        return RunCancelledCard(reason: cancelled.reason);
      case _RunStateCardEntry stateCard:
        return ValueListenableBuilder<RunState>(
          valueListenable: stateCard.state,
          builder: (context, state, _) => RunStateCard(
            state: state,
            responseContentUnavailable: stateCard.responseContentUnavailable,
          ),
        );
      case _NoResponseCardEntry _:
        return const NoResponseCard();
      case _MessageSendUnconfirmedEntry sendUnconfirmed:
        return MessageSendUnconfirmedCard(message: sendUnconfirmed.message);
      case _MessageSendFailureEntry sendFailed:
        return MessageSendFailureCard(message: sendFailed.message);
    }
  }
}

/// Warning-toned notice for an F20 uncertain GitHub comment write, displaying
/// the content-free explanation and an explicit selectable/copyable GitHub
/// issue link built by the orchestrator from approved arguments.
class _IntegrationUncertainNoticeCard extends StatelessWidget {
  const _IntegrationUncertainNoticeCard({required this.content});

  final String content;

  static final RegExp _githubIssueUrl = RegExp(
    r'https://github\.com/[^\s]+',
  );

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final match = _githubIssueUrl.firstMatch(content);
    final issueUrl = match?.group(0);
    return Semantics(
      container: true,
      child: Container(
        key: const ValueKey('integration-uncertain-notice'),
        margin: const EdgeInsets.symmetric(vertical: 6),
        padding: const EdgeInsets.all(14),
        decoration: BoxDecoration(
          color: palette.surface,
          borderRadius: BorderRadius.circular(12),
          border: Border.all(
            color: palette.warning.withValues(alpha: palette.isDark ? 0.45 : 0.4),
          ),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Icon(
                  Icons.warning_amber_rounded,
                  size: 18,
                  color: palette.warning,
                ),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    'GitHub comment outcome uncertain',
                    style: TextStyle(
                      fontSize: 13.5,
                      fontWeight: FontWeight.w600,
                      color: palette.text,
                    ),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 6),
            SelectableText(
              content,
              style: TextStyle(
                fontSize: 13,
                height: 1.5,
                color: palette.textMuted,
              ),
            ),
            if (issueUrl != null) ...[
              const SizedBox(height: 8),
              Wrap(
                spacing: 8,
                runSpacing: 4,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  SelectableText(
                    issueUrl,
                    key: const ValueKey('integration-uncertain-link'),
                    style: TextStyle(
                      fontSize: 12.5,
                      fontWeight: FontWeight.w600,
                      color: palette.brand,
                    ),
                  ),
                  TextButton.icon(
                    onPressed: () async {
                      await Clipboard.setData(ClipboardData(text: issueUrl));
                      if (!context.mounted) return;
                      ScaffoldMessenger.maybeOf(context)?.showSnackBar(
                        const SnackBar(
                          content: Text('GitHub issue link copied'),
                        ),
                      );
                    },
                    icon: const Icon(Icons.copy, size: 14),
                    label: const Text('Copy issue link'),
                  ),
                ],
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// Plain-text display for an untrusted third-party GitHub `watch_event` row.
class _WatchEventCard extends StatelessWidget {
  const _WatchEventCard({required this.content});

  final String content;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return Container(
      key: const ValueKey('watch-event-card'),
      margin: const EdgeInsets.symmetric(vertical: 6),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: palette.raised,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            'GitHub watch event (untrusted third-party text)',
            style: TextStyle(
              fontSize: 11.5,
              fontWeight: FontWeight.w600,
              color: palette.textMuted,
            ),
          ),
          const SizedBox(height: 6),
          SelectableText(
            content,
            style: TextStyle(fontSize: 13.5, height: 1.5, color: palette.text),
          ),
        ],
      ),
    );
  }
}

/// Persistent, screen-reader-announced banner for a screen-level notice —
/// an event stream that is gone, history that failed to load, or an
/// approval decision the backend rejected. Presentational only: the parent
/// owns when it is shown and which [icon] fits its cause.
class _SessionNotice extends StatelessWidget {
  const _SessionNotice({
    required this.message,
    this.icon = Icons.cloud_off,
    this.actionLabel,
    this.actionKey,
    this.onAction,
  });

  final String message;

  /// Defaults to the original connection-lost glyph so every pre-existing
  /// caller keeps its exact appearance unchanged.
  final IconData icon;
  final String? actionLabel;
  final Key? actionKey;
  final VoidCallback? onAction;

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return Semantics(
      container: true,
      liveRegion: true,
      child: Container(
        width: double.infinity,
        color: colorScheme.errorContainer,
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
        child: Row(
          children: [
            Icon(icon, size: 18, color: colorScheme.onErrorContainer),
            const SizedBox(width: 8),
            Expanded(
              child: Text(
                message,
                style: TextStyle(color: colorScheme.onErrorContainer),
              ),
            ),
            if (actionLabel != null) ...[
              const SizedBox(width: 8),
              TextButton(
                key: actionKey,
                onPressed: onAction,
                style: TextButton.styleFrom(
                  foregroundColor: colorScheme.onErrorContainer,
                  padding: const EdgeInsets.symmetric(
                    horizontal: 10,
                    vertical: 6,
                  ),
                  minimumSize: const Size(0, 32),
                ),
                child: Text(actionLabel!),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// Markdown styling for assistant turns. Code and inline code sit on the
/// raised surface so they read as quoted machine output rather than prose,
/// and headings stay close to body size — an answer inside a conversation
/// should not shout like a document title. Anything not set here (tables,
/// smaller headings, blockquote text) keeps the app theme's style.
MarkdownStyleSheet _assistantMarkdown(
  BuildContext context,
  AppPalette palette,
) {
  final body = TextStyle(fontSize: 15, height: 1.6, color: palette.text);
  final mono = TextStyle(
    fontFamily: 'Menlo',
    fontFamilyFallback: const ['monospace'],
    fontSize: 13,
    height: 1.5,
    color: palette.text,
  );
  return markdownStyleSheetFromTheme(Theme.of(context)).merge(
    MarkdownStyleSheet(
      p: body,
      listBullet: body,
      strong: body.copyWith(fontWeight: FontWeight.w600),
      em: body.copyWith(fontStyle: FontStyle.italic),
      h1: body.copyWith(fontSize: 19, fontWeight: FontWeight.w700),
      h2: body.copyWith(fontSize: 17, fontWeight: FontWeight.w700),
      h3: body.copyWith(fontSize: 15.5, fontWeight: FontWeight.w700),
      code: mono.copyWith(backgroundColor: Colors.transparent),
      blockSpacing: 10,
    ),
  );
}

/// A team's or remote MCP operation's results, which Turing answered from:
/// collapsed, because the answer below it is what the user came for.
class _TeamResultsRow extends StatelessWidget {
  const _TeamResultsRow({required this.content});

  final String content;

  String get _heading {
    final firstLine = content.split('\n').first;
    final hasRemoteOps = firstLine.contains('remote MCP operation');
    final hasDelegated = firstLine.contains('delegated task');
    if (hasRemoteOps && hasDelegated) {
      return 'Results from the team & remote operations';
    }
    if (hasRemoteOps) {
      return 'Results from remote operations';
    }
    return 'Results from the team';
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final isRemoteOnly = _heading == 'Results from remote operations';
    return ExpansionTile(
      leading: Icon(
        isRemoteOnly ? Icons.cloud_done_outlined : Icons.groups_outlined,
      ),
      title: Text(_heading),
      tilePadding: EdgeInsets.zero,
      childrenPadding: const EdgeInsets.only(bottom: 12),
      expandedCrossAxisAlignment: CrossAxisAlignment.start,
      children: [
        MarkdownBody(
          data: content,
          selectable: true,
          styleSheet: _assistantMarkdown(context, palette),
        ),
      ],
    );
  }
}

class _EmptyConversation extends StatelessWidget {
  const _EmptyConversation({this.enabled = true, this.onPickPrompt});

  final bool enabled;
  final ValueChanged<String>? onPickPrompt;

  static const _starterPrompts = [
    'List sandbox files',
    'Check memory vault',
    'Show enabled skills',
  ];

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return SpiderVerseBackdrop(
      child: Center(
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(24),
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 520),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                const TuringMark(size: 48),
                const SizedBox(height: 18),
                Text(
                  'What can I help with?',
                  style: TextStyle(
                    fontSize: 20,
                    fontWeight: FontWeight.w700,
                    letterSpacing: -0.3,
                    color: palette.text,
                  ),
                ),
                const SizedBox(height: 8),
                Text(
                  'Runs on this machine, can use tools, and remembers earlier '
                  'conversations.',
                  textAlign: TextAlign.center,
                  style: TextStyle(
                    fontSize: 13.5,
                    height: 1.55,
                    color: palette.textMuted,
                  ),
                ),
                if (onPickPrompt != null) ...[
                  const SizedBox(height: 20),
                  Wrap(
                    alignment: WrapAlignment.center,
                    spacing: 8,
                    runSpacing: 8,
                    children: [
                      for (final prompt in _starterPrompts)
                        ActionChip(
                          avatar: Icon(
                            Icons.bolt_outlined,
                            size: 15,
                            color: enabled ? palette.cyan : palette.textMuted,
                          ),
                          label: Text(prompt),
                          backgroundColor: palette.surface,
                          side: BorderSide(
                            color: palette.border,
                            width: 1.25,
                          ),
                          onPressed: enabled
                              ? () => onPickPrompt!(prompt)
                              : null,
                        ),
                    ],
                  ),
                ],
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _MessageBubble extends StatelessWidget {
  const _MessageBubble({
    required this.entry,
    this.onDelete,
    this.loadImageBytes,
    this.onSpeak,
    this.isSynthesizing = false,
    this.isPlaying = false,
    this.playbackElapsed = Duration.zero,
  });

  final _MessageEntry entry;
  final VoidCallback? onDelete;
  final Future<Uint8List?> Function(String attachmentId)? loadImageBytes;
  final VoidCallback? onSpeak;
  final bool isSynthesizing;
  final bool isPlaying;
  final Duration playbackElapsed;

  /// A conversation should read as a conversation, not a column of equal-weight
  /// boxes. So the two roles are rendered differently on purpose:
  ///
  /// The user's turn is a compact tinted block, right-aligned — it is short and
  /// it is an instruction, so it should look like one. The assistant's turn is
  /// plain text on the page at a comfortable measure, because it is the content
  /// you actually came to read; wrapping it in a bubble made it compete with
  /// the tool and notice cards around it.
  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final deleteTooltip =
        Localizations.of<AppLocalizations>(
          context,
          AppLocalizations,
        )?.chatDeleteMessageTooltip ??
        'Delete message';
    // The builder wraps the chrome, not just the text: an entry can legitimately
    // hold no content — an assistant row adopted from a mid-run reopen before
    // its first delta, or one sealed by a tool call that arrived before any text
    // — and a decorated Container with an empty Text paints as a stray pill that
    // screen readers announce as an empty node. The entry (and its ObjectKey
    // identity) is deliberately left in place so late deltas can still fill it.
    return ValueListenableBuilder<String>(
      valueListenable: entry.content,
      builder: (context, content, _) {
        if (!hasDisplayableContent(content) && entry.attachments.isEmpty) {
          return const SizedBox.shrink();
        }
        final deleteButton = onDelete == null
            ? null
            : Semantics(
                button: true,
                label: deleteTooltip,
                child: InkWell(
                  key: Key('chat-delete-message-${entry.messageId}'),
                  borderRadius: BorderRadius.circular(6),
                  onTap: onDelete,
                  child: Padding(
                    padding: const EdgeInsets.all(5),
                    child: Icon(
                      Icons.delete_outline,
                      size: 16,
                      color: palette.textMuted,
                    ),
                  ),
                ),
              );
        if (entry.isUser) {
          return Align(
            alignment: Alignment.centerRight,
            child: Row(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.end,
              children: [
                if (deleteButton != null) deleteButton,
                Flexible(
                  child: ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: 560),
                    child: Container(
                      margin: const EdgeInsets.only(
                        top: 14,
                        bottom: 6,
                        left: 8,
                      ),
                      padding: const EdgeInsets.symmetric(
                        horizontal: 13,
                        vertical: 9,
                      ),
                      decoration: BoxDecoration(
                        color: palette.userBubbleFill,
                        border: Border.all(
                          color: palette.brand.withValues(
                            alpha: palette.isDark ? 0.58 : 0.38,
                          ),
                          width: 1.25,
                        ),
                        boxShadow: [
                          BoxShadow(
                            color: palette.violet.withValues(
                              alpha: palette.isDark ? 0.24 : 0.10,
                            ),
                            offset: const Offset(0, 2),
                            blurRadius: 8,
                          ),
                        ],
                        borderRadius: const BorderRadius.only(
                          topLeft: Radius.circular(10),
                          topRight: Radius.circular(10),
                          bottomLeft: Radius.circular(10),
                          bottomRight: Radius.circular(3),
                        ),
                      ),
                      child: Column(
                        mainAxisSize: MainAxisSize.min,
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          if (entry.attachments.isNotEmpty)
                            MessageAttachmentsView(
                              attachments: entry.attachments,
                              loadImageBytes: loadImageBytes,
                            ),
                          if (hasDisplayableContent(content))
                            SelectableText(
                              content,
                              style: TextStyle(
                                fontSize: 14.5,
                                height: 1.5,
                                color: palette.text,
                              ),
                            ),
                        ],
                      ),
                    ),
                  ),
                ),
              ],
            ),
          );
        }
        // Rendered as markdown, not plain text: the assistant writes lists,
        // code and tables, and a wall of unformatted characters is the
        // difference between a transcript you can read and one you have to
        // decode. Selectable with a one-click copy action beside the answer.
        return _AssistantMessageView(
          messageId: entry.messageId,
          content: content,
          palette: palette,
          deleteButton: deleteButton,
          onSpeak: onSpeak,
          isSynthesizing: isSynthesizing,
          isPlaying: isPlaying,
          playbackElapsed: playbackElapsed,
        );
      },
    );
  }
}

class _AssistantMessageView extends StatefulWidget {
  const _AssistantMessageView({
    required this.messageId,
    required this.content,
    required this.palette,
    this.deleteButton,
    this.onSpeak,
    this.isSynthesizing = false,
    this.isPlaying = false,
    this.playbackElapsed = Duration.zero,
  });

  final String messageId;
  final String content;
  final AppPalette palette;
  final Widget? deleteButton;
  final VoidCallback? onSpeak;
  final bool isSynthesizing;
  final bool isPlaying;
  final Duration playbackElapsed;

  @override
  State<_AssistantMessageView> createState() => _AssistantMessageViewState();
}

class _AssistantMessageViewState extends State<_AssistantMessageView> {
  bool _copied = false;
  Timer? _resetTimer;

  @override
  void dispose() {
    _resetTimer?.cancel();
    super.dispose();
  }

  Future<void> _copy() async {
    await Clipboard.setData(ClipboardData(text: widget.content));
    if (!mounted) return;
    _resetTimer?.cancel();
    setState(() => _copied = true);
    _resetTimer = Timer(const Duration(milliseconds: 1500), () {
      if (mounted) setState(() => _copied = false);
    });
  }

  @override
  Widget build(BuildContext context) {
    final palette = widget.palette;
    return Align(
      alignment: Alignment.centerLeft,
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 792),
        child: Padding(
          padding: const EdgeInsets.only(top: 6, bottom: 14, right: 8),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: MarkdownBody(
                  data: widget.content,
                  selectable: true,
                  styleSheet: _assistantMarkdown(context, palette),
                ),
              ),
              const SizedBox(width: 6),
              Semantics(
                button: true,
                label: _copied ? 'Copied' : 'Copy reply',
                child: InkWell(
                  key: const ValueKey('assistant-copy-button'),
                  onTap: _copy,
                  borderRadius: BorderRadius.circular(6),
                  child: Padding(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 6,
                      vertical: 3,
                    ),
                    child: Icon(
                      _copied
                          ? Icons.check_rounded
                          : Icons.content_copy_outlined,
                      size: 14,
                      color: _copied ? palette.success : palette.textMuted,
                    ),
                  ),
                ),
              ),
              if (widget.onSpeak != null) ...[
                const SizedBox(width: 2),
                AssistantAudioPlaybackButton(
                  messageId: widget.messageId,
                  isSynthesizing: widget.isSynthesizing,
                  isPlaying: widget.isPlaying,
                  elapsed: widget.playbackElapsed,
                  onPressed: widget.onSpeak!,
                ),
              ],
              if (widget.deleteButton != null) ...[
                const SizedBox(width: 2),
                widget.deleteButton!,
              ],
            ],
          ),
        ),
      ),
    );
  }
}

sealed class _ChatEntry {
  void dispose();
}

class _MessageEntry extends _ChatEntry {
  _MessageEntry({
    required this.messageId,
    required this.isUser,
    required String content,
    this.runId,
    this.canAdoptPersistedIdentity = false,
    this.contentType = 'text',
    this.attachments = const [],
  }) : content = ValueNotifier(content);

  factory _MessageEntry.user({
    required String messageId,
    required String content,
    String? runId,
    bool canAdoptPersistedIdentity = false,
    List<AttachmentSummary> attachments = const [],
  }) {
    return _MessageEntry(
      messageId: messageId,
      isUser: true,
      content: content,
      runId: runId,
      canAdoptPersistedIdentity: canAdoptPersistedIdentity,
      attachments: attachments,
    );
  }

  factory _MessageEntry.assistant({
    required String messageId,
    required String content,
    String? runId,
  }) {
    return _MessageEntry(
      messageId: messageId,
      isUser: false,
      content: content,
      runId: runId,
    );
  }

  factory _MessageEntry.fromMessage(Message message) {
    return _MessageEntry(
      messageId: message.messageId,
      isUser: message.role == 'user',
      content: message.content,
      runId: message.runId,
      contentType: message.contentType,
      attachments: message.attachments,
    );
  }

  String messageId;
  final bool isUser;

  /// A team's results (`delegation_results`) and a notice that tasks were
  /// stopped (`delegation_notice`) render as their own rows, not as answers.
  final String contentType;
  final List<AttachmentSummary> attachments;

  /// The run this row belongs to, if any — used by
  /// [_ChatScreenState._assistantEntryIndexForRun] to place (and find) the
  /// one adjacent [_RunStateCardEntry] a run's reconciled state wants.
  String? runId;
  bool canAdoptPersistedIdentity;

  /// True once [_ChatScreenState._adoptPersistedUserMessageIdentities] has
  /// replaced this row's local identity with a durable message/run id —
  /// distinct from [canAdoptPersistedIdentity] going `false`, which ALSO
  /// happens for an attempt that never becomes eligible to adopt at all
  /// (a confirmed pre-enqueue failure in [_ChatScreenState._sendMessage]'s
  /// `catch`). That other `false` means "not eligible"; this one means
  /// "already durably proven" — [_ChatScreenState._sendMessage]'s `catch`
  /// needs the latter specifically to recognise its own pending RPC as
  /// stale once a resync has adopted this row out from under it, without
  /// being fooled by the former.
  bool hasAdoptedPersistedIdentity = false;
  final ValueNotifier<String> content;

  @override
  void dispose() => content.dispose();
}

/// Everything a [ToolCallCard] renders that can change after creation, held in
/// ONE notifier. Records have value equality, so any changed member (a
/// corrected `error`, a late `serverName` or `toolName`) notifies even when
/// `status` is the same — a plain field read during build would silently go
/// stale instead.
typedef _ToolCallState = ({
  String toolName,
  ToolCallStatus status,
  String? error,
  String? serverName,
});

class _ToolCallEntry extends _ChatEntry {
  _ToolCallEntry({
    required this.toolCallId,
    required this.runId,
    required String toolName,
    required ToolCallStatus status,
    String? serverName,
    String? error,
  }) : state = ValueNotifier((
         toolName: toolName,
         status: status,
         error: error,
         serverName: serverName,
       ));

  final String toolCallId;
  final String? runId;
  final ValueNotifier<_ToolCallState> state;

  @override
  void dispose() => state.dispose();
}

class _RunNoticeEntry extends _ChatEntry {
  _RunNoticeEntry.freeform(this.note, {required this.runId})
    : category = null,
      attempt = 0,
      maxAttempts = 0;

  _RunNoticeEntry.localized({
    required RunStepNoticeCategory this.category,
    required this.attempt,
    required this.maxAttempts,
    required this.runId,
  }) : note = null;

  /// Governed nonfailure notice text, verbatim — null for a
  /// [RunNoticeEntry.localized] entry, which never carries free text at all.
  final String? note;

  /// Set only for one of the three allowlisted failure-adjacent notice
  /// categories; null for a governed nonfailure [note].
  final RunStepNoticeCategory? category;
  final int attempt;
  final int maxAttempts;
  final String? runId;

  @override
  void dispose() {}
}

class _ApprovalOutcomeEntry extends _ChatEntry {
  _ApprovalOutcomeEntry({
    required this.approvalId,
    required this.runId,
    required this.toolName,
    required TranscriptApprovalStatus status,
  }) : status = ValueNotifier(status);

  final String approvalId;
  final String? runId;
  final String toolName;
  final ValueNotifier<TranscriptApprovalStatus> status;

  @override
  void dispose() => status.dispose();
}

class _RunFailureEntry extends _ChatEntry {
  _RunFailureEntry(this.reason);

  final RunOutcomeReason reason;

  @override
  void dispose() {}
}

class _RunCancelledEntry extends _ChatEntry {
  _RunCancelledEntry(this.reason);

  final RunOutcomeReason reason;

  @override
  void dispose() {}
}

/// The one adjacent card [_ChatScreenState._upsertRunStateCard] maintains
/// per run ID for a [RunState] that wants one — see
/// [_ChatScreenState._wantsAdjacentCard]. A [ValueNotifier] so an in-place
/// update (a new, still-card-worthy state for the same run) re-renders the
/// SAME entry instance and payload rather than recreating it — but that
/// stable identity does not mean a fixed position in the message list:
/// [_ChatScreenState._upsertRunStateCard] may still remove and reinsert this
/// same entry elsewhere in [_ChatScreenState._messages], to keep it
/// positioned relative to its turn's other entries (see
/// [_ChatScreenState._runStateCardInsertionIndex]).
class _RunStateCardEntry extends _ChatEntry {
  _RunStateCardEntry(RunState state, {required this.responseContentUnavailable})
    : state = ValueNotifier(state);

  final ValueNotifier<RunState> state;
  bool responseContentUnavailable;

  @override
  void dispose() => state.dispose();
}

/// The terminal-only neutral legacy-correlation fallback beside an EMPTY
/// historical assistant row that carries no [RunState] at all — see
/// [_ChatScreenState._ingestMessagePage] (creation) and
/// [_ChatScreenState._applyMessageDelta] (clearing it once real content
/// arrives). Stateless: [NoResponseCard] itself has no parameters.
class _NoResponseCardEntry extends _ChatEntry {
  @override
  void dispose() {}
}

/// Where the cards of the tasks one turn delegated sit: under that turn's
/// answer, after its own tool and notice rows — see
/// [_ChatScreenState._placeDelegations].
class _DelegationsEntry extends _ChatEntry {
  _DelegationsEntry(this.parentRunId);

  final String parentRunId;

  @override
  void dispose() {}
}

/// Where the cards of deferred remote MCP operations one turn launched sit:
/// under that turn's answer, right after any [_DelegationsEntry].
class _RemoteOperationsEntry extends _ChatEntry {
  _RemoteOperationsEntry(this.parentRunId);

  final String parentRunId;

  @override
  void dispose() {}
}

/// A `sendMessage` RPC rejected before any `RunQueued` event ever arrived,
/// with a status NOT in [_ChatScreenState._isConfirmedPreEnqueueSendFailure]'s
/// allowlist — see [MessageSendUnconfirmedCard] for why the true outcome is
/// unknown, not a confirmed failure, and must never be conflated with
/// [_RunFailureEntry] or [_MessageSendFailureEntry]. Inserted immediately
/// after the optimistic [_MessageEntry.user] bubble for the same attempt via
/// [_ChatScreenState._insertAfterEntry] in [_ChatScreenState._sendMessage]'s
/// own `catch` — never appended to the list's end, and never from the event
/// stream, so it stays anchored to its own attempt even if an unrelated
/// stream event for another in-flight run arrives first.
class _MessageSendUnconfirmedEntry extends _ChatEntry {
  _MessageSendUnconfirmedEntry(this.message);

  final String message;

  @override
  void dispose() {}
}

/// A `sendMessage` RPC rejected before any `RunQueued` event ever arrived,
/// with a status
/// [_ChatScreenState._isConfirmedPreEnqueueSendFailure] confirms occurred
/// before `EnqueueUserMessage` — see [MessageSendFailureCard] for the exact
/// allowlist and why each entry qualifies, and why this must never be
/// conflated with [_MessageSendUnconfirmedEntry] or [_RunFailureEntry].
/// Inserted immediately after the optimistic [_MessageEntry.user] bubble for
/// the same attempt via [_ChatScreenState._insertAfterEntry] in
/// [_ChatScreenState._sendMessage]'s own `catch` — never appended to the
/// list's end, and never from the event stream, so it stays anchored to its
/// own attempt even if an unrelated stream event for another in-flight run
/// arrives first.
class _MessageSendFailureEntry extends _ChatEntry {
  _MessageSendFailureEntry(this.message);

  final String message;

  @override
  void dispose() {}
}

class _PendingApproval {
  const _PendingApproval({
    required this.approvalId,
    required this.toolName,
    required this.runId,
    required this.sessionId,
    this.requester,
  });

  final String approvalId;
  final String toolName;
  final String? runId;

  /// The conversation the approval belongs to: this one, or a delegated
  /// task's own.
  final String sessionId;

  /// The specialist asking, for an approval relayed from a delegated task;
  /// such an approval is shown on that task's card rather than in the dock.
  final String? requester;
}
