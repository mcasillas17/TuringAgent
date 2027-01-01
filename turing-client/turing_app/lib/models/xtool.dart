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

class XToolTestSummary {
  const XToolTestSummary({
    required this.sourceSha256,
    required this.passed,
    required this.passedCount,
    required this.failedCount,
    required this.exitCode,
    required this.durationMs,
    this.outputPreview = '',
    this.sandboxMode = 'subprocess',
    this.networkIsolated = false,
    this.testedAt,
  });

  final String sourceSha256;
  final bool passed;
  final int passedCount;
  final int failedCount;
  final int exitCode;
  final int durationMs;
  final String outputPreview;
  final String sandboxMode;
  final bool networkIsolated;
  final DateTime? testedAt;
}

class XToolTestCaseInput {
  const XToolTestCaseInput({
    this.name = '',
    this.inputJson = '{}',
    this.expectedExitCode = 0,
    this.expectedStdoutContains = '',
  });

  final String name;
  final String inputJson;
  final int expectedExitCode;
  final String expectedStdoutContains;
}

class XToolTestCaseResult {
  const XToolTestCaseResult({
    required this.name,
    required this.passed,
    required this.outcome,
    required this.exitCode,
    required this.durationMs,
    this.stdoutPreview = '',
    this.stderrPreview = '',
    this.outputTruncated = false,
    this.failureReason = '',
  });

  final String name;
  final bool passed;
  final String outcome;
  final int exitCode;
  final int durationMs;
  final String stdoutPreview;
  final String stderrPreview;
  final bool outputTruncated;
  final String failureReason;
}

class XToolTestRunResult {
  const XToolTestRunResult({
    required this.candidate,
    this.summary,
    this.results = const [],
  });

  final ToolCandidate candidate;
  final XToolTestSummary? summary;
  final List<XToolTestCaseResult> results;
}

class XToolRevision {
  const XToolRevision({
    required this.revisionId,
    required this.candidateId,
    required this.revisionNumber,
    required this.sourceSha256,
    required this.manifestJson,
    required this.displayName,
    required this.description,
    required this.runtime,
    required this.inputSchemaJson,
    required this.sourceCode,
    required this.declaredEnv,
    required this.timeoutMs,
    required this.maxOutputBytes,
    required this.scanFindings,
    required this.action,
    required this.actorType,
    this.actorId = '',
    this.rolledBackFromRevisionId = '',
    this.createdAt,
  });

  final String revisionId;
  final String candidateId;
  final int revisionNumber;
  final String sourceSha256;
  final String manifestJson;
  final String displayName;
  final String description;
  final XToolRuntime runtime;
  final String inputSchemaJson;
  final String sourceCode;
  final List<String> declaredEnv;
  final int timeoutMs;
  final int maxOutputBytes;
  final List<XToolScanFinding> scanFindings;
  final String action;
  final String actorType;
  final String actorId;
  final String rolledBackFromRevisionId;
  final DateTime? createdAt;

  String get shortHash =>
      sourceSha256.length > 12 ? sourceSha256.substring(0, 12) : sourceSha256;
}

class XToolRollbackResult {
  const XToolRollbackResult({
    required this.candidate,
    required this.appliedRevision,
  });

  final ToolCandidate candidate;
  final XToolRevision appliedRevision;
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
    this.lastTestSummary,
    this.revisionCount = 0,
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
  final XToolTestSummary? lastTestSummary;
  final int revisionCount;

  String get toolName => 'xtools.$name';

  String get label => displayName.isNotEmpty ? displayName : name;

  String get shortHash =>
      sourceSha256.length > 12 ? sourceSha256.substring(0, 12) : sourceSha256;

  bool get isApprovedAtCurrentRevision =>
      status == XToolCandidateStatus.approved &&
      approvedSourceSha256.isNotEmpty &&
      approvedSourceSha256 == sourceSha256;

  bool get hasCurrentTestSummary =>
      lastTestSummary != null &&
      lastTestSummary!.sourceSha256.isNotEmpty &&
      lastTestSummary!.sourceSha256 == sourceSha256;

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
    this.sandboxMode = 'subprocess',
    this.networkIsolated = false,
  });

  final List<ToolCandidate> candidates;
  final bool runtimeEnabled;
  final int maxTimeoutMs;
  final int maxOutputBytes;
  final String sandboxMode;
  final bool networkIsolated;
}
