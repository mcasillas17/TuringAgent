import 'automation.dart';

enum WatchMode { observe, auto }

enum WatchActorScope { listed, anyone }

enum WatchStatus { paused, healthy, error, backlog, suspended, unknown }

class WatchRepository {
  const WatchRepository({
    required this.repoId,
    required this.displayName,
    this.addedAt,
  });

  final int repoId;

  /// Last-seen `owner/repo` refreshed by immutable numeric [repoId].
  final String displayName;
  final DateTime? addedAt;
}

class WatchActor {
  const WatchActor({
    required this.userId,
    required this.login,
    this.isBot = false,
  });

  final int userId;

  /// Login as resolved at save time. Display only.
  final String login;
  final bool isBot;
}

class WatchStreamStatus {
  const WatchStreamStatus({
    required this.repoId,
    required this.stream,
    this.since,
    this.failedPolls = 0,
    this.accessFailures = 0,
    this.consecutiveBehind = 0,
    this.inBacklog = false,
    this.lastStatusCode = 0,
    this.lastSkippedFrom = '',
    this.lastSkippedTo = '',
    this.behindPollsTotal = 0,
  });

  final int repoId;
  final String stream;
  final DateTime? since;
  final int failedPolls;
  final int accessFailures;
  final int consecutiveBehind;
  final bool inBacklog;
  final int lastStatusCode;
  final String lastSkippedFrom;
  final String lastSkippedTo;
  final int behindPollsTotal;
}

class GitHubWatch {
  const GitHubWatch({
    required this.watchId,
    required this.name,
    required this.connectionId,
    required this.enabled,
    required this.mode,
    required this.effectiveMode,
    required this.actorScope,
    required this.eventKinds,
    required this.repositories,
    required this.listedActors,
    required this.pollIntervalSeconds,
    required this.maxAdmittedPerHour,
    this.excerptBytes = 0,
    this.status = WatchStatus.paused,
    this.suspended = false,
    this.suspendedCause = '',
    this.suspendedAt,
    this.quietHeld = false,
    this.staleSkippedCount = 0,
    this.malformedSkippedCount = 0,
    this.streams = const [],
    this.enabledAt,
    this.createdAt,
    this.updatedAt,
  });

  final String watchId;
  final String name;
  final String connectionId;
  final bool enabled;
  final WatchMode mode;
  final WatchMode effectiveMode;
  final WatchActorScope actorScope;
  final List<String> eventKinds;
  final List<WatchRepository> repositories;
  final List<WatchActor> listedActors;
  final int pollIntervalSeconds;
  final int maxAdmittedPerHour;
  final int excerptBytes;
  final WatchStatus status;
  final bool suspended;
  final String suspendedCause;
  final DateTime? suspendedAt;
  final bool quietHeld;
  final int staleSkippedCount;
  final int malformedSkippedCount;
  final List<WatchStreamStatus> streams;
  final DateTime? enabledAt;
  final DateTime? createdAt;
  final DateTime? updatedAt;
}

class WatchListSnapshot {
  const WatchListSnapshot({
    required this.watches,
    this.autoModeAvailable = false,
    this.quietActive = false,
  });

  final List<GitHubWatch> watches;
  final bool autoModeAvailable;
  final bool quietActive;
}

class WatchProposalMatch {
  const WatchProposalMatch({
    required this.automationId,
    required this.automationName,
    required this.allowedTools,
    this.startable = true,
    this.unstartableReason = '',
  });

  final String automationId;
  final String automationName;
  final List<AutomationTool> allowedTools;
  final bool startable;
  final String unstartableReason;
}

class WatchProposal {
  const WatchProposal({
    required this.threadId,
    required this.watchId,
    required this.watchName,
    required this.repoId,
    required this.repository,
    required this.issueNumber,
    required this.eventId,
    required this.eventKind,
    this.authorLogin = '',
    this.authorIsBot = false,
    this.labels = const [],
    this.excerpt = '',
    this.excerptRevision = '',
    this.observeOnly = false,
    this.status = 'open',
    this.reason = '',
    this.sessionId = '',
    this.matches = const [],
    this.openedAt,
    this.dismissedAt,
  });

  final String threadId;
  final String watchId;
  final String watchName;
  final int repoId;
  final String repository;
  final int issueNumber;
  final String eventId;
  final String eventKind;
  final String authorLogin;
  final bool authorIsBot;
  final List<String> labels;
  final String excerpt;
  final String excerptRevision;
  final bool observeOnly;
  final String status;
  final String reason;
  final String sessionId;
  final List<WatchProposalMatch> matches;
  final DateTime? openedAt;
  final DateTime? dismissedAt;
}

class WatchProposalAcceptResult {
  const WatchProposalAcceptResult({
    required this.sessionId,
    required this.runId,
    required this.jobId,
  });

  final String sessionId;
  final String runId;
  final String jobId;
}

class WatchThread {
  const WatchThread({
    required this.threadId,
    required this.watchId,
    required this.repoId,
    required this.repository,
    required this.issueNumber,
    this.sessionId = '',
    this.proposalStatus = 'none',
    this.dismissedAt,
    this.dismissGeneration = 0,
    this.updatedAt,
  });

  final String threadId;
  final String watchId;
  final int repoId;
  final String repository;
  final int issueNumber;
  final String sessionId;
  final String proposalStatus;
  final DateTime? dismissedAt;
  final int dismissGeneration;
  final DateTime? updatedAt;
}
