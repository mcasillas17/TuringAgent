enum XToolRuntime { posixSh, python3 }

enum XToolCandidateStatus { pendingReview, approved, rejected, unknown }

enum XToolCandidateOrigin { user, model, unknown }

enum XToolScanSeverity { info, warning, high, unknown }

class XToolScanFinding {
  const XToolScanFinding({
    required this.severity,
    required this.code,
    required this.line,
    required this.message,
  });

  final XToolScanSeverity severity;
  final String code;
  final int line;
  final String message;
}

class ToolCandidate {
  const ToolCandidate({
    required this.candidateId,
    required this.name,
    required this.displayName,
    required this.description,
    required this.runtime,
    required this.inputSchemaJson,
    required this.sourceCode,
    required this.sourceSha256,
    required this.declaredEnv,
    required this.timeoutMs,
    required this.maxOutputBytes,
    required this.scanFindings,
    required this.status,
    required this.enabled,
    required this.approvedSourceSha256,
    this.approvedAt,
    this.rejectedAt,
    this.rejectionReason = '',
    required this.origin,
    this.proposedBySessionId = '',
    this.proposedByRunId = '',
    this.previousSourceCode = '',
    this.previousSourceSha256 = '',
    this.sourceDiff = '',
    this.createdAt,
    this.updatedAt,
  });

  final String candidateId;
  final String name;
  final String displayName;
  final String description;
  final XToolRuntime runtime;
  final String inputSchemaJson;
  final String sourceCode;
  final String sourceSha256;
  final List<String> declaredEnv;
  final int timeoutMs;
  final int maxOutputBytes;
  final List<XToolScanFinding> scanFindings;
  final XToolCandidateStatus status;
  final bool enabled;
  final String approvedSourceSha256;
  final DateTime? approvedAt;
  final DateTime? rejectedAt;
  final String rejectionReason;
  final XToolCandidateOrigin origin;
  final String proposedBySessionId;
  final String proposedByRunId;
  final String previousSourceCode;
  final String previousSourceSha256;
  final String sourceDiff;
  final DateTime? createdAt;
  final DateTime? updatedAt;

  String get toolName => 'xtools.$name';

  String get label => displayName.isNotEmpty ? displayName : name;

  String get shortHash =>
      sourceSha256.length > 12 ? sourceSha256.substring(0, 12) : sourceSha256;

  bool get isApprovedAtCurrentRevision =>
      status == XToolCandidateStatus.approved &&
      approvedSourceSha256.isNotEmpty &&
      approvedSourceSha256 == sourceSha256;

  String get runtimeLabel => switch (runtime) {
    XToolRuntime.posixSh => 'posix_sh',
    XToolRuntime.python3 => 'python3',
  };
}

class ToolCandidatesCatalog {
  const ToolCandidatesCatalog({
    required this.candidates,
    required this.runtimeEnabled,
    required this.maxTimeoutMs,
    required this.maxOutputBytes,
  });

  final List<ToolCandidate> candidates;
  final bool runtimeEnabled;
  final int maxTimeoutMs;
  final int maxOutputBytes;
}
