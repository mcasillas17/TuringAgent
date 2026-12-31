/// Structured backend readiness, per-component remediation, and live queue
/// pressure returned by `HealthService.Check` (TUR-014 / F19).
///
/// Every component detail is a fixed reason code and static summary — never
/// raw peer, provider, or error text.
library;

enum BackendReadinessStatus {
  unspecified,
  ready,
  starting,
  degraded,
  unhealthy,
}

enum ComponentHealthState {
  unspecified,
  starting,
  ready,
  paused,
  degraded,
  error,
}

enum HealthRemediation {
  unspecified,
  none,
  restartMayFix,
  needsPerson,
}

class ComponentHealth {
  const ComponentHealth({
    required this.id,
    required this.required,
    required this.state,
    required this.remediation,
    this.reasonCode = '',
    this.summary = '',
    this.consecutiveFailures = 0,
    this.metrics = const {},
    this.updatedAt,
  });

  final String id;
  final bool required;
  final ComponentHealthState state;
  final HealthRemediation remediation;
  final String reasonCode;
  final String summary;
  final int consecutiveFailures;
  final Map<String, int> metrics;
  final DateTime? updatedAt;
}

class QueuePressure {
  const QueuePressure({
    this.queuedTotal = 0,
    this.queuedAttended = 0,
    this.queuedUnattended = 0,
    this.inFlightRuns = 0,
    this.waitingApprovalRuns = 0,
    this.unroutableQueued = 0,
    this.oldestQueuedAgeMs,
    this.maxConcurrentRuns = 0,
    this.attendedReserveSlots = 0,
    this.connectedWorkers = 0,
  });

  final int queuedTotal;
  final int queuedAttended;
  final int queuedUnattended;
  final int inFlightRuns;
  final int waitingApprovalRuns;
  final int unroutableQueued;
  final int? oldestQueuedAgeMs;
  final int maxConcurrentRuns;
  final int attendedReserveSlots;
  final int connectedWorkers;
}

/// Snapshot returned by the backend's `HealthService.Check` and `Version`
/// RPCs, used by Settings and Telemetry to verify connectivity, display the
/// server build, and explain per-component readiness and remediation.
class BackendHealth {
  const BackendHealth({
    required this.ok,
    this.version = '',
    this.schemaVersion = '',
    this.readiness = BackendReadinessStatus.unspecified,
    this.components = const [],
    this.queuePressure,
    this.checkedAt,
  });

  final bool ok;
  final String version;
  final String schemaVersion;
  final BackendReadinessStatus readiness;
  final List<ComponentHealth> components;
  final QueuePressure? queuePressure;
  final DateTime? checkedAt;
}
