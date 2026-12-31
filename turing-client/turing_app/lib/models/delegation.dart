/// A task Turing delegated to a specialist, as its card in the conversation
/// shows it.
class Delegation {
  const Delegation({
    required this.delegationId,
    required this.parentRunId,
    this.rootRunId = '',
    this.childSessionId = '',
    this.childRunId = '',
    this.activeRunId = '',
    this.displayName = '',
    this.emoji = '',
    this.askedByDelegationId = '',
    this.askedByProfileId = '',
    this.askedByDisplayName = '',
    this.askedByEmoji = '',
    this.depth = 1,
    this.task = '',
    this.state = 'queued',
    this.approvalId = '',
    this.errorCode = '',
    this.summary = '',
    this.continuationRunId = '',
    this.egressTools = const [],
    this.egressConsent = '',
    this.egressRequired = false,
    this.externalAgentId = '',
    this.externalAgentName = '',
    this.externalAgentEndpointHost = '',
    this.model = '',
    this.selectedTools = const [],
    this.handoffFiles = const [],
    this.handoffState = '',
    this.returnArtifacts = const [],
    this.traceId = '',
    this.stepSummary = '',
    this.toolCallCount = 0,
  });

  final String delegationId;

  /// The run that directly created this delegation (Turing's turn for
  /// team.delegate, or the asking specialist's run for brokered team.ask).
  final String parentRunId;

  /// The root chat turn run ID owning this delegation tree. Equals
  /// [parentRunId] for direct Turing delegations.
  final String rootRunId;

  /// The specialist's own hidden conversation and run, which View work reads
  /// and Cancel stops.
  final String childSessionId;
  final String childRunId;

  /// The specialist run currently executing or holding the final answer
  /// (the specialist's continuation run once peer results join, otherwise
  /// [childRunId]).
  final String activeRunId;
  final String displayName;
  final String emoji;

  /// Non-empty when another specialist brokered this request via team.ask.
  final String askedByDelegationId;
  final String askedByProfileId;
  final String askedByDisplayName;
  final String askedByEmoji;

  /// Nesting depth: 1 for team.delegate, >= 2 for brokered team.ask.
  final int depth;

  /// What Turing asked for, as the model wrote it.
  final String task;

  /// queued, running, waiting_approval, completed, failed or cancelled.
  final String state;

  /// The approval the task waits on, while it waits.
  final String approvalId;

  /// Failure or cancellation code once ended, when present.
  final String errorCode;

  /// One line written by the orchestrator, never by a model.
  final String summary;

  /// The run that answered from this task's result once it was joined.
  final String continuationRunId;

  /// Tools that leave the machine which the task asked the user's consent
  /// for, where that consent stands (pending, granted, declined, or empty
  /// when none was needed), and whether declining ends the task.
  final List<String> egressTools;
  final String egressConsent;
  final bool egressRequired;

  /// Set when this task runs on a remote ExternalAgent rather than a local
  /// model. Empty for local-model specialists.
  final String externalAgentId;
  final String externalAgentName;
  final String externalAgentEndpointHost;

  /// The model serving this task, when known.
  final String model;

  /// Frozen local tool scope granted to this delegated run (AGT-003).
  final List<String> selectedTools;

  /// Read-only parent -> child sandbox files handed off for this task (#214).
  final List<String> handoffFiles;

  /// Sandbox handoff state: '', 'pending', 'ready', or 'failed'.
  final String handoffState;

  /// Child-authored sandbox artifacts promoted back to the parent conversation.
  final List<String> returnArtifacts;

  /// AUD-001 event/trace correlation ID for this delegation's root turn.
  final String traceId;

  /// Orchestrator-authored active planning/handoff step summary.
  final String stepSummary;

  /// Number of tool calls recorded across this specialist run so far.
  final int toolCallCount;

  /// Whether this task targets a remote ExternalAgent.
  bool get usesExternalAgent => externalAgentId.isNotEmpty;

  /// The task waits, unclaimed, for the user to allow or decline its tools.
  bool get waitingForConsent => state == 'waiting_consent';

  String get specialist => '$emoji $displayName'.trim();

  /// Whether another specialist brokered this task via `team.ask`.
  bool get isBrokered => askedByDelegationId.isNotEmpty;

  /// Display label for the specialist that brokered this request.
  String get askedBySpecialist {
    final formatted = '$askedByEmoji $askedByDisplayName'.trim();
    return formatted.isNotEmpty ? formatted : askedByProfileId;
  }

  /// Root conversation turn run ID under which this card renders in chat.
  String get turnRunId => rootRunId.isNotEmpty ? rootRunId : parentRunId;

  /// Run ID to target when cancelling this task.
  String get cancelRunId => activeRunId.isNotEmpty ? activeRunId : childRunId;

  /// AUD-001 correlation ID identifying this delegation's audit records.
  String get auditCorrelationId =>
      parentRunId.isNotEmpty ? parentRunId : childRunId;

  bool matchesRunId(String? runId) =>
      runId != null &&
      runId.isNotEmpty &&
      (runId == childRunId || (activeRunId.isNotEmpty && runId == activeRunId));

  bool get isTerminal =>
      state == 'completed' || state == 'failed' || state == 'cancelled';

  /// The card after a `delegation.*` event about it. Every event carries the
  /// card's whole displayed state, so its state, summary and approval replace
  /// what an earlier one said; the task, names and continuation are kept when
  /// an event leaves them out. An event about another delegation changes
  /// nothing, and one that names no delegation or no turn makes no card.
  static Delegation? fromEvent(
    Delegation? current,
    Map<String, dynamic> payload,
  ) {
    String read(String key) {
      final value = payload[key];
      return value is String ? value : '';
    }

    String keep(String key, String old) {
      final value = read(key);
      return value.isEmpty ? old : value;
    }

    List<String> keepList(String key, List<String> old) {
      final raw = payload[key];
      if (raw is List && raw.isNotEmpty) {
        return List.unmodifiable(raw.whereType<String>());
      }
      return old;
    }

    final required = payload['egressRequired'];
    final rawDepth = payload['depth'];
    final depth = rawDepth is num && rawDepth.toInt() >= 1
        ? rawDepth.toInt()
        : current?.depth ?? 1;
    final rawToolCalls = payload['toolCallCount'];
    final toolCallCount = rawToolCalls is num && rawToolCalls.toInt() >= 0
        ? rawToolCalls.toInt()
        : current?.toolCallCount ?? 0;

    final id = read('delegationId');
    if (current != null && current.delegationId != id) return current;
    final parentRunId = keep('parentRunId', current?.parentRunId ?? '');
    if (id.isEmpty || parentRunId.isEmpty) return current;
    final rootRunId = keep('rootRunId', current?.rootRunId ?? '');
    return Delegation(
      delegationId: id,
      parentRunId: parentRunId,
      rootRunId: rootRunId,
      childSessionId: keep('childSessionId', current?.childSessionId ?? ''),
      childRunId: keep('childRunId', current?.childRunId ?? ''),
      activeRunId: keep('activeRunId', current?.activeRunId ?? ''),
      displayName: keep('displayName', current?.displayName ?? ''),
      emoji: keep('emoji', current?.emoji ?? ''),
      askedByDelegationId: keep(
        'askedByDelegationId',
        current?.askedByDelegationId ?? '',
      ),
      askedByProfileId: keep(
        'askedByProfileId',
        current?.askedByProfileId ?? '',
      ),
      askedByDisplayName: keep(
        'askedByDisplayName',
        current?.askedByDisplayName ?? '',
      ),
      askedByEmoji: keep('askedByEmoji', current?.askedByEmoji ?? ''),
      depth: depth,
      task: keep('task', current?.task ?? ''),
      state: keep('state', current?.state ?? 'queued'),
      approvalId: read('approvalId'),
      errorCode: keep('errorCode', current?.errorCode ?? ''),
      summary: keep('summary', current?.summary ?? ''),
      continuationRunId: keep(
        'continuationRunId',
        current?.continuationRunId ?? '',
      ),
      egressTools: keepList('egressTools', current?.egressTools ?? const []),
      egressConsent: keep('egressConsent', current?.egressConsent ?? ''),
      egressRequired: required is bool
          ? required
          : current?.egressRequired ?? false,
      externalAgentId: keep('externalAgentId', current?.externalAgentId ?? ''),
      externalAgentName: keep(
        'externalAgentName',
        current?.externalAgentName ?? '',
      ),
      externalAgentEndpointHost: keep(
        'externalAgentEndpointHost',
        current?.externalAgentEndpointHost ?? '',
      ),
      model: keep('model', current?.model ?? ''),
      selectedTools: keepList(
        'selectedTools',
        current?.selectedTools ?? const [],
      ),
      handoffFiles: keepList('handoffFiles', current?.handoffFiles ?? const []),
      handoffState: keep('handoffState', current?.handoffState ?? ''),
      returnArtifacts: keepList(
        'returnArtifacts',
        current?.returnArtifacts ?? const [],
      ),
      traceId: keep('traceId', current?.traceId ?? ''),
      stepSummary: keep('stepSummary', current?.stepSummary ?? ''),
      toolCallCount: toolCallCount,
    );
  }
}
