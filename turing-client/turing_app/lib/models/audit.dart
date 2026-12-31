import 'remote_egress.dart';

/// The exact wire/storage tombstone literal written by the orchestrator when
/// an audit row's payload is scrubbed upon session deletion or withdrawal.
const String auditScrubbedTombstone = '{"scrubbed":true}';

/// Sort direction for `AuditService.ListAuditEntries`.
enum AuditOrder { descending, ascending }

/// Whether an audit entry's stored payload was absent, present (projected
/// through the server's per-action allowlist), or replaced by the deletion
/// tombstone (`{"scrubbed":true}`).
enum AuditPayloadState {
  /// The server omitted the payload state or returned an enum value this build
  /// does not recognize.
  unspecified,

  /// No payload was ever stored for the row (SQL `NULL`).
  absent,

  /// A payload existed; only action-allowlisted typed fields may be returned.
  /// Having zero disclosed fields is an expected, valid outcome for
  /// metadata-only, unknown, malformed, or oversized stored payloads.
  present,

  /// Stored content was deliberately replaced with `{"scrubbed":true}` after
  /// conversation withdrawal or deletion.
  scrubbed,
}

/// The allowlisted, redacted payload projected by `AuditService`.
///
/// Every scalar field stays nullable so an absent field is never collapsed into
/// protobuf's zero/empty/false default. For [decisionComment] and
/// [denialReason], a present empty string (`""`) means a human decided and
/// typed nothing, whereas `null` means no human rationale was recorded.
class AuditPayload {
  const AuditPayload({
    required this.state,
    this.toolName,
    this.serverName,
    this.phase,
    this.status,
    this.reason,
    this.durationMs,
    this.errorCode,
    this.provider,
    this.displayName,
    this.unattended,
    this.automationId,
    this.automationName,
    this.method,
    this.requestId,
    this.deletedRuns,
    this.deletedMessages,
    this.decisionComment,
    this.decisionCommentTruncated,
    this.denialReason,
    this.denialReasonTruncated,
    this.endpointHost,
    this.egressDataCategories = const [],
    this.hasUnknownEgressDataCategories = false,
    this.egressDecisionVersion,
    this.egressConsentGrantedAt,
    this.mcpServerTier,
    this.mcpServerUrl,
    this.adopted,
    this.tokenConfigured,
    this.remoteDiscoveryAttempted,
    this.discoverySucceeded,
    this.importedServers,
    this.skippedServers,
    this.refusedServers,
    this.toolPolicy,
    this.deviceId,
    this.publicKeyFingerprint,
    this.tokenId,
    this.scopes = const [],
  });

  final AuditPayloadState state;
  final String? toolName;
  final String? serverName;
  final String? phase;
  final String? status;
  final String? reason;
  final int? durationMs;
  final String? errorCode;
  final String? provider;
  final String? displayName;
  final bool? unattended;
  final String? automationId;
  final String? automationName;
  final String? method;
  final String? requestId;
  final int? deletedRuns;
  final int? deletedMessages;
  final String? decisionComment;
  final bool? decisionCommentTruncated;
  final String? denialReason;
  final bool? denialReasonTruncated;
  final String? endpointHost;
  final List<EgressDataCategory> egressDataCategories;
  final bool hasUnknownEgressDataCategories;
  final int? egressDecisionVersion;
  final DateTime? egressConsentGrantedAt;
  final String? mcpServerTier;
  final String? mcpServerUrl;
  final bool? adopted;
  final bool? tokenConfigured;
  final bool? remoteDiscoveryAttempted;
  final bool? discoverySucceeded;
  final int? importedServers;
  final int? skippedServers;
  final int? refusedServers;
  final String? toolPolicy;
  final String? deviceId;
  final String? publicKeyFingerprint;
  final String? tokenId;
  final List<String> scopes;

  bool get hasDisclosedFields =>
      toolName != null ||
      serverName != null ||
      phase != null ||
      status != null ||
      reason != null ||
      durationMs != null ||
      errorCode != null ||
      provider != null ||
      displayName != null ||
      unattended != null ||
      automationId != null ||
      automationName != null ||
      method != null ||
      requestId != null ||
      deletedRuns != null ||
      deletedMessages != null ||
      decisionComment != null ||
      denialReason != null ||
      endpointHost != null ||
      egressDataCategories.isNotEmpty ||
      hasUnknownEgressDataCategories ||
      egressDecisionVersion != null ||
      egressConsentGrantedAt != null ||
      mcpServerTier != null ||
      mcpServerUrl != null ||
      adopted != null ||
      tokenConfigured != null ||
      remoteDiscoveryAttempted != null ||
      discoverySucceeded != null ||
      importedServers != null ||
      skippedServers != null ||
      refusedServers != null ||
      toolPolicy != null ||
      deviceId != null ||
      publicKeyFingerprint != null ||
      tokenId != null ||
      scopes.isNotEmpty;
}

/// One redacted row from `AuditService.ListAuditEntries`.
class AuditEntry {
  const AuditEntry({
    required this.auditId,
    this.correlationId,
    required this.actorType,
    this.actorId,
    required this.action,
    this.target,
    required this.payload,
    this.createdAt,
  });

  final String auditId;
  final String? correlationId;
  final String actorType;
  final String? actorId;
  final String action;
  final String? target;
  final AuditPayload payload;
  final DateTime? createdAt;
}

/// One cursor-paginated page of audit entries.
class AuditEntryPage {
  AuditEntryPage({required List<AuditEntry> entries, this.nextCursor})
    : entries = List.unmodifiable(entries);

  final List<AuditEntry> entries;
  final String? nextCursor;
}
