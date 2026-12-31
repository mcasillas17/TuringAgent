/// One row of the Needs-you queue's closed stage table, read top to bottom.
/// Every stage is an obligation on the owner; healthy states are not rows.
enum AttentionStage {
  approval,
  consent,
  input,
  blocked,
  deletion,
  proposal,
  reminder,

  /// The orchestrator could not classify the row, or this build cannot act on
  /// what it says. It is still listed, so an empty queue is always a fact.
  unavailable,
}

/// Where a row came from, which together with its stage decides its action.
enum AttentionSourceKind {
  approval,
  delegation,
  mcpElicitation,
  automation,
  deletion,
  watch,
  proposal,
  reminder,
  skillProposal,
  toolCandidate,
  unknown,
}

/// One owner obligation, exactly as `ListAttention` returned it: the stage,
/// the conversation, when it happened and the ids its action needs. It never
/// holds tool arguments, message content or transcripts.
///
/// [sessionTitle] and [automationName] are untrusted text, shown as plain text.
class AttentionRow {
  const AttentionRow({
    required this.stage,
    required this.kind,
    this.since,
    this.sessionId = '',
    this.sessionTitle = '',
    this.approvalId = '',
    this.runId = '',
    this.delegationId = '',
    this.automationId = '',
    this.automationName = '',
    this.occurrenceKey = '',
    this.cause = '',
    this.watchId = '',
    this.watchName = '',
    this.watchThreadId = '',
    this.repository = '',
    this.issueNumber = 0,
    this.eventKind = '',
    this.elicitationId = '',
    this.operationId = '',
    this.serverName = '',
    this.toolName = '',
    this.reminderId = '',
    this.reminderTitle = '',
    this.reminderDueAt,
    this.reminderDeliveryStatus = '',
    this.skillProposalId = '',
    this.skillId = '',
    this.skillImportId = '',
    this.skillProposalKind = '',
    this.toolCandidateId = '',
    this.toolCandidateName = '',
    this.toolCandidateSha256 = '',
    this.toolCandidateRuntime = '',
  });

  final AttentionStage stage;
  final AttentionSourceKind kind;

  /// When the occurrence the row reports happened, or null when the server
  /// sent no time.
  final DateTime? since;
  final String sessionId;
  final String sessionTitle;
  final String approvalId;
  final String runId;
  final String delegationId;
  final String automationId;
  final String automationName;

  /// The key of the automation occurrence the row shows. Dismiss sends it back
  /// unchanged, so a newer failure is never hidden by a stale screen.
  final String occurrenceKey;

  /// A closed, content-free code: an automation's failure or block, a
  /// suspended watch's cause, or a deletion's failure class.
  final String cause;

  /// Set on suspended watch and open proposal rows.
  final String watchId;
  final String watchName;
  final String watchThreadId;
  final String repository;
  final int issueNumber;
  final String eventKind;

  /// Set on an MCP form elicitation row (MCPP-007).
  final String elicitationId;
  final String operationId;
  final String serverName;
  final String toolName;

  /// Set on due/missed reminder rows (PRS-001). Never carries reminder body.
  final String reminderId;
  final String reminderTitle;
  final DateTime? reminderDueAt;
  final String reminderDeliveryStatus;

  /// Set on a pending self-authored skill proposal row (SKL-003 / SKL-004).
  final String skillProposalId;
  final String skillId;
  final String skillImportId;
  final String skillProposalKind;

  /// Set on a pending custom executable tool candidate row (XTOOL-002).
  final String toolCandidateId;
  final String toolCandidateName;
  final String toolCandidateSha256;
  final String toolCandidateRuntime;

  /// The row's subject. One subject is one row, so this identifies a row
  /// across refetches even when its stage or position changes.
  String get key => switch (kind) {
    AttentionSourceKind.approval => 'approval:$approvalId',
    AttentionSourceKind.delegation => 'delegation:$delegationId',
    AttentionSourceKind.mcpElicitation => 'elicitation:$elicitationId',
    AttentionSourceKind.automation => 'automation:$automationId',
    AttentionSourceKind.deletion => 'deletion:$sessionId',
    AttentionSourceKind.watch when watchId.isNotEmpty => 'watch:$watchId',
    AttentionSourceKind.proposal when watchThreadId.isNotEmpty =>
      'proposal:$watchThreadId',
    AttentionSourceKind.reminder when reminderId.isNotEmpty =>
      'reminder:$reminderId',
    AttentionSourceKind.skillProposal when skillProposalId.isNotEmpty =>
      'skill_proposal:$skillProposalId',
    AttentionSourceKind.toolCandidate when toolCandidateId.isNotEmpty =>
      'xtool:$toolCandidateId',
    AttentionSourceKind.watch ||
    AttentionSourceKind.proposal ||
    AttentionSourceKind.reminder ||
    AttentionSourceKind.skillProposal ||
    AttentionSourceKind.toolCandidate ||
    AttentionSourceKind.unknown =>
      '${kind.name}:$sessionId:$runId:$automationId:$occurrenceKey:$reminderId',
  };
}

/// One page of the queue. [nextCursor] is set exactly when a later page
/// exists, and carries the first page's watermark.
class AttentionPage {
  const AttentionPage({required this.rows, this.nextCursor});

  final List<AttentionRow> rows;
  final String? nextCursor;
}
