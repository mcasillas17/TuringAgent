/// Orchestrator-owned live runtime settings groups (OPS-002 / F22).
enum ServerSettingsGroup {
  delegation,
  approvals,
  streaming,
  queue;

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

class ServerSettingsSnapshot {
  const ServerSettingsSnapshot({
    required this.delegation,
    required this.approvals,
    required this.streaming,
    required this.queue,
    this.hostOwnedCategories = const [],
    this.jobReaperEnabled = true,
  });

  final DelegationServerSettings delegation;
  final ApprovalsServerSettings approvals;
  final StreamingServerSettings streaming;
  final QueueServerSettings queue;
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
