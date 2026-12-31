/// Orchestrator-owned live runtime settings groups (OPS-002 / F22 / TUR-017).
enum ServerSettingsGroup {
  delegation,
  approvals,
  streaming,
  queue,
  retention;

  String get wireName => name;
}

class DelegationServerSettings {
  const DelegationServerSettings({
    required this.agentTeamEnabled,
    required this.maxDelegationsPerRun,
    required this.delegationResultMaxBytes,
    required this.revision,
    this.unavailable = false,
  });

  final bool agentTeamEnabled;
  final int maxDelegationsPerRun;
  final int delegationResultMaxBytes;
  final int revision;
  final bool unavailable;
}

class ApprovalsServerSettings {
  const ApprovalsServerSettings({
    required this.approvalTimeoutMs,
    required this.revision,
    this.unavailable = false,
  });

  final int approvalTimeoutMs;
  final int revision;
  final bool unavailable;
}

class StreamingServerSettings {
  const StreamingServerSettings({
    required this.deltaFlushIntervalMs,
    required this.deltaFlushMaxBytes,
    required this.revision,
    this.unavailable = false,
  });

  final int deltaFlushIntervalMs;
  final int deltaFlushMaxBytes;
  final int revision;
  final bool unavailable;
}

class QueueServerSettings {
  const QueueServerSettings({
    required this.queueMaxWaitMs,
    required this.queueNoWorkerTimeoutMs,
    required this.queueTimeoutPolicy,
    required this.jobMaxAttempts,
    required this.revision,
    this.unavailable = false,
  });

  final int queueMaxWaitMs;
  final int queueNoWorkerTimeoutMs;
  final String queueTimeoutPolicy;
  final int jobMaxAttempts;
  final int revision;
  final bool unavailable;
}

class RetentionServerSettings {
  const RetentionServerSettings({
    this.eventsDays = 0,
    this.auditDays = 0,
    this.toolResultsDays = 0,
    this.rejectedCandidatesDays = 0,
    this.channelEnvelopesDays = 0,
    this.trashDays = 0,
    this.batchLimit = 200,
    this.revision = 0,
    this.unavailable = false,
  });

  final int eventsDays;
  final int auditDays;
  final int toolResultsDays;
  final int rejectedCandidatesDays;
  final int channelEnvelopesDays;
  final int trashDays;
  final int batchLimit;
  final int revision;
  final bool unavailable;
}

class RetentionSweepSummary {
  const RetentionSweepSummary({
    this.totalSweeps = 0,
    this.eventsPruned = 0,
    this.auditPruned = 0,
    this.toolResultsCompacted = 0,
    this.rejectedCandidatesPruned = 0,
    this.channelEnvelopesPruned = 0,
    this.trashPruned = 0,
    this.lastSweepAt = '',
    this.lastSweepDurationMs = 0,
  });

  final int totalSweeps;
  final int eventsPruned;
  final int auditPruned;
  final int toolResultsCompacted;
  final int rejectedCandidatesPruned;
  final int channelEnvelopesPruned;
  final int trashPruned;
  final String lastSweepAt;
  final int lastSweepDurationMs;
}

class ServerSettingsSnapshot {
  const ServerSettingsSnapshot({
    required this.delegation,
    required this.approvals,
    required this.streaming,
    required this.queue,
    this.retention = const RetentionServerSettings(),
    this.retentionSummary = const RetentionSweepSummary(),
    this.hostOwnedCategories = const [],
    this.jobReaperEnabled = true,
  });

  final DelegationServerSettings delegation;
  final ApprovalsServerSettings approvals;
  final StreamingServerSettings streaming;
  final QueueServerSettings queue;
  final RetentionServerSettings retention;
  final RetentionSweepSummary retentionSummary;
  final List<String> hostOwnedCategories;
  final bool jobReaperEnabled;
}

class ServerSettingsUpdateResult {
  const ServerSettingsUpdateResult({
    required this.snapshot,
    required this.stale,
    required this.changed,
    required this.appliedLive,
    required this.applyMessage,
  });

  final ServerSettingsSnapshot snapshot;
  final bool stale;
  final bool changed;
  final bool appliedLive;
  final String applyMessage;
}
