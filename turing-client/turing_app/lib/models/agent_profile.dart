/// Where a specialist profile stands. Exactly one applies.
enum AgentProfileState {
  active,
  disabled,
  needsGrant,
  unavailable,
  parseError,

  /// A state this build does not know. Never treated as active.
  unknown,
}

/// How much of the memory vault a specialist's runs may touch.
enum AgentProfileMemoryAccess {
  none,

  /// memory.search and memory.read.
  read,

  /// Also memory.remember, which still needs an approval per call.
  propose,

  /// A level this build does not know.
  unknown,
}

/// Classification against Turing's shipped seed templates (F8).
enum AgentProfileDefaultStatus {
  custom,
  current,
  unchangedOldDefault,
  edited,
  unknown,
}

/// A registered tool the profile's patterns match that its runs would still
/// not receive, and why.
class AgentProfileToolExclusion {
  const AgentProfileToolExclusion({required this.tool, required this.reason});

  final String tool;
  final String reason;
}

/// A `team/<id>/AGENT.md` file and the user's decisions about it.
///
/// Everything except [enabled] and [grantedRevision] is read from the file by
/// the backend on every call. A grant is bound to [revision], so granting
/// sends back exactly the revision the user reviewed.
class AgentProfile {
  const AgentProfile({
    required this.profileId,
    required this.name,
    required this.emoji,
    required this.description,
    required this.version,
    required this.model,
    required this.resolvedModel,
    required this.tools,
    required this.skills,
    required this.memory,
    required this.requires,
    required this.maxToolCalls,
    this.effectiveMaxToolCalls = 0,
    this.workerMaxToolCalls = 0,
    this.maxToolIterations = 0,
    this.effectiveMaxToolIterations = 0,
    this.workerMaxToolIterations = 0,
    required this.revision,
    required this.enabled,
    required this.grantedRevision,
    required this.state,
    required this.resolvedTools,
    this.consentTools = const [],
    required this.unavailableReasons,
    required this.excludedTools,
    required this.parseError,
    this.externalAgent = '',
    this.resolvedExternalAgentId = '',
    this.resolvedExternalAgentName = '',
    this.resolvedExternalAgentEndpointHost = '',
    this.contentHash = '',
    this.defaultStatus = AgentProfileDefaultStatus.custom,
  });

  final String profileId;
  final String name;
  final String emoji;
  final String description;
  final String version;

  /// The declared local model. Empty means Turing's default model.
  final String model;

  /// The model a delegated run would use now. Empty when no worker serves one.
  final String resolvedModel;

  /// The declared tool patterns.
  final List<String> tools;

  /// The declared skill patterns.
  final List<String> skills;
  final AgentProfileMemoryAccess memory;

  /// Tool patterns that must resolve for the profile to be available.
  final List<String> requires;

  /// The declared limit. Zero means the worker's own per-run limit.
  final int maxToolCalls;

  /// The per-run tool-call limit a delegated run would actually receive now,
  /// after applying live workers' ceiling. Zero when no live worker on the
  /// profile's route advertises a ceiling.
  final int effectiveMaxToolCalls;

  /// The tightest per-run tool-call ceiling advertised by live workers on the
  /// profile's route. Zero when none advertise one.
  final int workerMaxToolCalls;

  /// The declared tool-iteration limit. Zero means the worker's own limit.
  final int maxToolIterations;

  /// The per-run tool-iteration limit a delegated run would actually receive
  /// now, after applying live workers' ceiling. Zero when no live worker on
  /// the profile's route advertises a ceiling.
  final int effectiveMaxToolIterations;

  /// The tightest per-run tool-iteration ceiling advertised by live workers on
  /// the profile's route. Zero when none advertise one.
  final int workerMaxToolIterations;
  final String revision;
  final bool enabled;

  /// The revision the user granted, or empty.
  final String grantedRevision;
  final AgentProfileState state;

  /// The tools a delegated run would receive now, qualified as server/tool.
  final List<String> resolvedTools;

  /// Declared tools that leave the machine: a delegated run receives them
  /// only after the user consents for that one task.
  final List<String> consentTools;
  final List<String> unavailableReasons;
  final List<AgentProfileToolExclusion> excludedTools;
  final String parseError;

  /// Optional ExternalAgent ID or display name for a remote-model specialist.
  /// Empty means the specialist runs on a local model.
  final String externalAgent;

  /// Resolved ExternalAgent identity when [externalAgent] matches a configured
  /// ExternalAgent; empty otherwise.
  final String resolvedExternalAgentId;
  final String resolvedExternalAgentName;
  final String resolvedExternalAgentEndpointHost;
  final String contentHash;
  final AgentProfileDefaultStatus defaultStatus;

  bool get hasUpdatedDefault =>
      defaultStatus == AgentProfileDefaultStatus.unchangedOldDefault;

  bool get usesExternalAgent => externalAgent.isNotEmpty;

  bool get grantsCurrentRevision =>
      revision.isNotEmpty && grantedRevision == revision;

  bool get isToolCallsClamped =>
      maxToolCalls > 0 &&
      effectiveMaxToolCalls > 0 &&
      maxToolCalls > effectiveMaxToolCalls;

  bool get isToolIterationsClamped =>
      maxToolIterations > 0 &&
      effectiveMaxToolIterations > 0 &&
      maxToolIterations > effectiveMaxToolIterations;

  /// The name as the user knows it, falling back to the folder name for a
  /// file that did not parse far enough to have one.
  String get label => name.isEmpty ? profileId : name;
}

class AgentProfileLibrarySnapshot {
  const AgentProfileLibrarySnapshot({
    required this.profiles,
    required this.teamRootWritable,
  });

  final List<AgentProfile> profiles;
  final bool teamRootWritable;
}

class AgentProfileDocument {
  const AgentProfileDocument({
    this.profile,
    required this.rawContent,
    required this.contentHash,
    required this.writable,
    required this.defaultStatus,
    this.shippedDefaultContent = '',
  });

  final AgentProfile? profile;
  final String rawContent;
  final String contentHash;
  final bool writable;
  final AgentProfileDefaultStatus defaultStatus;
  final String shippedDefaultContent;
}

class PreviewAgentProfileEditResult {
  const PreviewAgentProfileEditResult({
    required this.preview,
    required this.diff,
    required this.authorityChanged,
    required this.stale,
    required this.currentContentHash,
    required this.writable,
  });

  final AgentProfile preview;
  final String diff;
  final bool authorityChanged;
  final bool stale;
  final String currentContentHash;
  final bool writable;
}

class SaveAgentProfileDocumentResult {
  const SaveAgentProfileDocumentResult({
    required this.document,
    required this.stale,
    required this.changed,
    required this.authorityChanged,
  });

  final AgentProfileDocument document;
  final bool stale;
  final bool changed;
  final bool authorityChanged;
}
