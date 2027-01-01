// ignore_for_file: deprecated_member_use

// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for English (`en`).
class AppLocalizationsEn extends AppLocalizations {
  AppLocalizationsEn([String locale = 'en']) : super(locale);

  @override
  String approvalRequested(String tool) {
    return 'Approval requested: $tool';
  }

  @override
  String approvalRequestedBy(String requester, String tool) {
    return '$requester wants to use $tool';
  }

  @override
  String get approvalLoading => 'Loading approval preview';

  @override
  String get approvalUnavailable =>
      'Preview unavailable. Retry or deny this request.';

  @override
  String get approvalReviewInstructions =>
      'Review the complete change below. Scroll to inspect all content.';

  @override
  String get approvalUnsupported =>
      'Structured arguments only. This service cannot preview third-party effects.';

  @override
  String get approvalRedacted =>
      'Sensitive content is redacted. This file change cannot be approved here.';

  @override
  String get approvalOversized =>
      'Content exceeds the preview limits. No partial preview can authorize this file change.';

  @override
  String get approvalBinary =>
      'This file is not previewable text. The change cannot be approved here.';

  @override
  String get approvalExpired => 'This approval has expired.';

  @override
  String get approvalStale =>
      'The file changed. Refresh and review the new preview before approving.';

  @override
  String get approvalTerminal => 'This approval is no longer pending.';

  @override
  String approvalTarget(String path) {
    return 'Target: $path';
  }

  @override
  String get approvalExistingFile => 'Before: existing file';

  @override
  String get approvalAbsentFile =>
      'Before: file absent. Creation will not overwrite an existing file.';

  @override
  String get approvalBeforeAfter => 'Before and after content';

  @override
  String approvalBefore(String content) {
    return 'Before:\n$content';
  }

  @override
  String approvalAfter(String content) {
    return 'After:\n$content';
  }

  @override
  String get approvalBinding => 'Reviewed content identity';

  @override
  String approvalArgumentsHash(String hash) {
    return 'Arguments hash: $hash';
  }

  @override
  String approvalPreviewHash(String hash) {
    return 'Preview hash: $hash';
  }

  @override
  String approvalBeforeHash(String hash) {
    return 'Before hash: $hash';
  }

  @override
  String approvalAfterHash(String hash) {
    return 'After hash: $hash';
  }

  @override
  String get approvalApprove => 'Approve';

  @override
  String get approvalDeny => 'Deny';

  @override
  String get approvalRetry => 'Retry preview';

  @override
  String get approvalRefresh => 'Refresh preview';

  @override
  String get runStatusUnavailableTitle => 'Run status unavailable';

  @override
  String get runStatusUnavailableDetail =>
      'This app cannot identify the run\'s current status.';

  @override
  String get runQueuedTitle => 'Queued';

  @override
  String get runQueuedDetail => 'The run is waiting to start.';

  @override
  String get runQueuedNoWorkerTitle => 'Waiting for an assistant';

  @override
  String get runQueuedNoWorkerDetail =>
      'Nothing connected right now can run this. It will start on its own if one becomes available.';

  @override
  String get runQueueNoWorkerExpiredTitle => 'No assistant became available';

  @override
  String get runQueueNoWorkerExpiredDetail =>
      'This never started: nothing able to run it connected in time. Send it again once your assistant is running.';

  @override
  String get runQueueTimeoutTitle => 'Waited too long to start';

  @override
  String get runQueueTimeoutDetail =>
      'This never started: it stayed in the queue past the time allowed. Send it again when things are less busy.';

  @override
  String get runRunningTitle => 'Working';

  @override
  String get runRunningDetail => 'The assistant is working on this run.';

  @override
  String get runWaitingApprovalTitle => 'Waiting for approval';

  @override
  String get runWaitingApprovalDetail =>
      'The run is paused until an approval is decided.';

  @override
  String get runRecoveringTitle => 'Recovering';

  @override
  String get runRecoveringDetail =>
      'The app is recovering this run after an interruption.';

  @override
  String get runCompletedTitle => 'Completed';

  @override
  String get runCompletedDetail => 'The assistant response is complete.';

  @override
  String get runCompletedContentUnavailableTitle => 'Response unavailable';

  @override
  String get runCompletedContentUnavailableDetail =>
      'The run completed, but the saved assistant response could not be loaded.';

  @override
  String get runCompletedNoContentTitle => 'Completed';

  @override
  String get runCompletedNoContentDetail =>
      'No assistant response was recorded.';

  @override
  String get runFailedTitle => 'Run failed';

  @override
  String get runFailedDetail => 'The run ended before it could complete.';

  @override
  String get runCancelledTitle => 'Run interrupted';

  @override
  String get runCancelledDetail => 'The run ended before it could finish.';

  @override
  String get runOutcomeUnavailableTitle => 'Outcome unavailable';

  @override
  String get runOutcomeUnavailableDetail =>
      'This app cannot identify why the run ended.';

  @override
  String get runNoResponseTitle => 'No response recorded';

  @override
  String get runNoResponseDetail =>
      'No assistant response was recorded for this run.';

  @override
  String get runOutcomeNoneTitle => 'No terminal outcome';

  @override
  String get runOutcomeNoneDetail => 'The run has no terminal outcome.';

  @override
  String get runUserCancelledTitle => 'Run cancelled';

  @override
  String get runUserCancelledDetail => 'You cancelled this run.';

  @override
  String get runStop => 'Stop';

  @override
  String get runCancelRetry => 'Retry cancellation';

  @override
  String get runCancelCheck => 'Check status';

  @override
  String get runCancelChecking => 'Checking cancellation';

  @override
  String get runCancelUnconfirmed => 'Cancellation not yet confirmed.';

  @override
  String get runCancelRejected =>
      'Cancellation was not accepted. Check status before trying again.';

  @override
  String get runCancelUnsupported =>
      'Stopping runs is not supported by this backend.';

  @override
  String get runCancelUnavailable => 'This run is unavailable.';

  @override
  String get runCancelStatusFailed =>
      'Cancellation status could not be confirmed.';

  @override
  String get runCancelAlreadyTerminal => 'The run had already ended.';

  @override
  String get runCancelStopping =>
      'Worker shutdown is not yet confirmed. Completed effects are not undone.';

  @override
  String get runCancelReconciled =>
      'Execution is no longer held for this run. Completed effects are not undone.';

  @override
  String get runCancelShutdownUnknown =>
      'The run is cancelled. Worker shutdown status is not yet confirmed.';

  @override
  String get runAbandonedTitle => 'Run interrupted';

  @override
  String get runAbandonedDetail => 'The run ended before it could finish.';

  @override
  String get runExpiredTitle => 'Run expired';

  @override
  String get runExpiredDetail => 'The run expired before it could finish.';

  @override
  String get runContextLimitTitle => 'Context limit reached';

  @override
  String get runContextLimitDetail =>
      'The run could not continue within its context limit.';

  @override
  String get runProviderFailureTitle => 'Provider unavailable';

  @override
  String get runProviderFailureDetail =>
      'The model provider could not complete this run.';

  @override
  String get runToolFailureTitle => 'Tool failed';

  @override
  String get runToolFailureDetail => 'A tool could not complete this run.';

  @override
  String get runPolicyDeniedTitle => 'Action not allowed';

  @override
  String get runPolicyDeniedDetail =>
      'A policy prevented this run from continuing.';

  @override
  String get runRetriesExhaustedTitle => 'Retries exhausted';

  @override
  String get runRetriesExhaustedDetail =>
      'The run could not recover after its retry attempts.';

  @override
  String get runRecoveryInterruptedTitle => 'Recovery interrupted';

  @override
  String get runRecoveryInterruptedDetail =>
      'The run ended while the app was recovering it.';

  @override
  String get runSideEffectUncertainTitle => 'Result uncertain';

  @override
  String get runSideEffectUncertainDetail =>
      'The app could not confirm whether an action completed.';

  @override
  String get runApprovalDeliveryFailedTitle => 'Approval could not resume';

  @override
  String get runApprovalDeliveryFailedDetail =>
      'The approved action could not be delivered safely.';

  @override
  String get runInternalFailureTitle => 'Internal failure';

  @override
  String get runInternalFailureDetail => 'The app could not complete this run.';

  @override
  String runDispatchRetryNotice(int attempt, int maxAttempts) {
    return 'Starting attempt $attempt of $maxAttempts.';
  }

  @override
  String runRecoveryRetryNotice(int attempt, int maxAttempts) {
    return 'Recovering with attempt $attempt of $maxAttempts.';
  }

  @override
  String runRecoveryExhaustedNotice(int attempt, int maxAttempts) {
    return 'Recovery stopped after attempt $attempt of $maxAttempts.';
  }

  @override
  String get memoryPageTitle => 'Memory';

  @override
  String get memoryPageSubtitle =>
      'Memory is a vault of Markdown files you can open and edit yourself. Turing reads it, proposes additions into the inbox, and writes nothing you have not accepted. persona.md is yours alone.';

  @override
  String get memoryEnabledTitle => 'Memory is on';

  @override
  String get memoryDisabledTitle => 'Memory is off';

  @override
  String get memoryEnabledDetail =>
      'Turing pins persona.md and profile.md into each run and can search accepted beliefs.';

  @override
  String get memoryDisabledDetail =>
      'Memory tools are unavailable while memory is off, and nothing is pinned into a run. The vault stays on disk and stays readable here.';

  @override
  String get memoryVaultLocation => 'The vault is a folder on this computer:';

  @override
  String get memoryReasonUnspecified =>
      'The server did not say whether this could be read.';

  @override
  String get memoryReasonNone => 'Readable.';

  @override
  String get memoryReasonDisabled => 'Memory is off, so this is not in use.';

  @override
  String get memoryReasonVaultMissing => 'This is not in the vault yet.';

  @override
  String get memoryReasonVaultUnreadable =>
      'This could not be read from the vault.';

  @override
  String get memoryReasonContentParseFailed => 'This could not be parsed.';

  @override
  String get memoryReasonContentTooLarge => 'This is too large to read.';

  @override
  String memoryPinnedTruncated(int bytes) {
    return 'Longer than a run carries: only the first $bytes bytes reach a conversation. The whole document is here, and saving keeps all of it.';
  }

  @override
  String get memoryStatusUnspecified =>
      'The server did not say who may write this.';

  @override
  String get memoryStatusManaged => 'Turing may rewrite this file.';

  @override
  String get memoryStatusUnmanaged =>
      'You have taken this note over; Turing reads it and never writes it.';

  @override
  String get memoryStatusWithdrawn => 'Withdrawn.';

  @override
  String get memoryCandidateStateUnspecified =>
      'The server did not say where this proposal stands.';

  @override
  String get memoryCandidateStatePending => 'Waiting for you.';

  @override
  String get memoryCandidateStatePromoted => 'Accepted.';

  @override
  String get memoryCandidateStateRejected => 'Rejected.';

  @override
  String get memoryCandidateStateWithdrawn =>
      'The conversation behind this was deleted, so it can no longer be accepted.';

  @override
  String get memoryCandidateStateProfileApplying =>
      'You accepted this and it is being applied to profile.md. Turing is finishing it; there is nothing to decide here.';

  @override
  String get memoryCandidateKindUnspecified => 'Proposal';

  @override
  String get memoryCandidateKindBelief => 'Proposed belief';

  @override
  String get memoryCandidateKindProfileEdit => 'Proposed change to profile.md';

  @override
  String get memoryPersonaHeading => 'persona.md';

  @override
  String get memoryPersonaDescription =>
      'Who Turing is. You are its only author: Turing never writes it, and no proposal can reach it. It is pinned into every run as written.';

  @override
  String get memoryProfileHeading => 'profile.md';

  @override
  String get memoryProfileDescription =>
      'What Turing knows about you. You write it here; Turing can only propose changes into the inbox for you to accept.';

  @override
  String get memorySaveAction => 'Save';

  @override
  String get memoryRereadAction => 'Re-read from the vault';

  @override
  String get memoryUnmanagedDraftTitle => 'Your own draft';

  @override
  String get memoryUnmanagedDraftDetail =>
      'Turing did not create this file and will not move it. To accept it, move the file into beliefs/ in your vault.';

  @override
  String get memoryUntrackedInboxTitle =>
      'Turing wrote this file and lost track of it';

  @override
  String get memoryUntrackedInboxDetail =>
      'Turing wrote this proposal but has no record of it, so it cannot be accepted or rejected here. Read it in your vault and either move it into beliefs/ to keep it, or delete it.';

  @override
  String get memoryProposalDiscardOnly =>
      'This proposal could not be read in full, so there is nothing here to accept. You can still throw it away.';

  @override
  String get memoryProfileAppliedCleanupPending =>
      'Your profile was updated. The proposal it came from could not be removed from the inbox yet, so it is still listed below; Turing will clear it.';

  @override
  String get memoryNoteUnsearchable =>
      'This note is not searchable until the problem above is fixed.';

  @override
  String get memoryNoteWithdrawnEvidence =>
      'The evidence behind this was withdrawn with its conversation.';

  @override
  String get memoryNoteNoEvidence => 'Kept with no evidence behind it.';

  @override
  String memoryEvidenceCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count pieces of evidence',
      one: '1 piece of evidence',
    );
    return '$_temp0';
  }

  @override
  String get memoryInboxHeading => 'Inbox';

  @override
  String get memoryInboxEmpty => 'Nothing is waiting for you.';

  @override
  String get memoryBeliefsHeading => 'Beliefs';

  @override
  String get memoryBeliefsEmpty => 'No accepted beliefs yet.';

  @override
  String get memoryPromoteAction => 'Promote';

  @override
  String get memoryRejectAction => 'Reject';

  @override
  String get memoryApplyAction => 'Apply';

  @override
  String get memoryProposalUnreadable =>
      'This proposal could not be read in full, so there is nothing here to accept.';

  @override
  String get memoryProposalUnopenable =>
      'Turing could not read this file, so there is nothing here to decide. If it cannot open the file at all it cannot throw it away for you either: removing a file safely means proving which file is going, and that needs one Turing can open. Make it readable in your vault — or delete it there — and Turing will catch up.';

  @override
  String get memoryProposalUndecidable =>
      'This proposal is in a shape this version of Turing does not understand, so there is nothing safe to offer here. Open it in your vault, or update Turing.';

  @override
  String get memoryProfileResultHeading => 'The profile after applying this';

  @override
  String get memoryProfileResultDescription =>
      'This is what profile.md will say. It starts as your profile with the proposal added; edit it here and Apply writes exactly what you see.';

  @override
  String get memoryProfileResultEmpty =>
      'Add the text you want profile.md to hold before applying.';

  @override
  String memoryExpectedProposalHash(String hash) {
    return 'Applies only while the proposal still matches $hash.';
  }

  @override
  String memoryExpectedProfileHash(String hash) {
    return 'Applies only while profile.md still matches $hash.';
  }

  @override
  String get memoryBackendUnreachable => 'Could not reach the backend';

  @override
  String memoryEditingVersion(String hash) {
    return 'Editing version $hash';
  }

  @override
  String memoryLastChanged(DateTime date, DateTime time) {
    final intl.DateFormat dateDateFormat = intl.DateFormat.yMMMd(localeName);
    final String dateString = dateDateFormat.format(date);
    final intl.DateFormat timeDateFormat = intl.DateFormat.Hm(localeName);
    final String timeString = timeDateFormat.format(time);

    return 'Last changed $dateString at $timeString';
  }

  @override
  String memoryProvenanceFrom(String source) {
    return 'From $source';
  }

  @override
  String get memoryNoProfileYet => '(no profile yet)';

  @override
  String get memorySaveUnavailable =>
      'This document cannot be saved from here until the problem above is fixed.';

  @override
  String get memorySaveNeedsVault =>
      'The memory vault is not writable right now, so this cannot be saved.';

  @override
  String memoryTierItemCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count items in this tier.',
      one: '1 item in this tier.',
      zero: 'Nothing is in this tier.',
    );
    return '$_temp0';
  }

  @override
  String memoryTierPendingCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count proposals are waiting for this tier.',
      one: '1 proposal is waiting for this tier.',
      zero: 'No proposals are waiting for this tier.',
    );
    return '$_temp0';
  }

  @override
  String get egressDialogTitleUnknownHost => 'Send data off this machine?';

  @override
  String egressDialogTitle(String host) {
    return 'Send data to $host?';
  }

  @override
  String get egressDialogMaySendHeading => 'This run may send:';

  @override
  String get egressDialogMcpHeading => 'Remote MCP destinations:';

  @override
  String get egressDialogMcpDeferredPollingNotice =>
      'If a remote MCP tool returns a long-running task, Turing may continue sending status checks (tasks/get) and cancellation requests (tasks/cancel) to the exact disclosed endpoint after this turn completes, up to the operation deadline.';

  @override
  String get egressDialogIntegrationHeading =>
      'Connected-account destinations:';

  @override
  String get egressDialogWebHeading => 'Web destinations:';

  @override
  String egressDialogWebAllowedDomains(String domains) {
    return 'Allowed domains: $domains';
  }

  @override
  String egressDialogWebDeniedDomains(String domains) {
    return 'Blocked domains: $domains';
  }

  @override
  String get egressDialogWebhookHeading => 'Outbound webhook destinations:';

  @override
  String get egressDialogA2aHeading => 'A2A peer destinations:';

  @override
  String get egressDialogSkillsHeading => 'Skills that may be sent:';

  @override
  String get egressSkillBodyMayBeSent => 'full content may be sent';

  @override
  String get egressSkillNameOnly => 'name and description only';

  @override
  String get egressDialogSingleRunNotice =>
      'This consent applies only to this exact run.';

  @override
  String egressDialogExpiry(DateTime date, DateTime time) {
    final intl.DateFormat dateDateFormat = intl.DateFormat.yMMMd(localeName);
    final String dateString = dateDateFormat.format(date);
    final intl.DateFormat timeDateFormat = intl.DateFormat.Hm(localeName);
    final String timeString = timeDateFormat.format(time);

    return 'Confirm before $dateString at $timeString.';
  }

  @override
  String get egressDialogCancel => 'Cancel';

  @override
  String get egressDialogSend => 'Send';

  @override
  String get egressDialogLocalProvider => 'Local';

  @override
  String get egressDialogAllow => 'Allow';

  @override
  String egressDialogRequester(String requester) {
    return '$requester asks to use these tools for this one task.';
  }

  @override
  String egressDialogRequesterRemoteHost(String requester, String host) {
    return '$requester asks to run this task on $host.';
  }

  @override
  String egressDialogRequesterRemote(String requester) {
    return '$requester asks to run this task off this machine.';
  }

  @override
  String get egressCategoryCurrentMessage => 'Current message';

  @override
  String get egressCategoryConversationHistory => 'Conversation history';

  @override
  String get egressCategoryCrossSessionRecall => 'Cross-session recall';

  @override
  String get egressCategoryMemoryProfile => 'Memory and profile';

  @override
  String get egressCategorySkillContent => 'Enabled skill content';

  @override
  String get egressCategoryToolSchemas => 'Tool schemas';

  @override
  String get egressCategoryToolArguments => 'Tool arguments';

  @override
  String get egressCategoryToolResults => 'Tool results';

  @override
  String get egressCategoryAttachments => 'Attachments';

  @override
  String get egressCategoryImages => 'Image attachments (vision)';

  @override
  String get egressCategoryAudio => 'Audio attachments and transcripts';

  @override
  String get egressCategoryFiles => 'Document and text file attachments';

  @override
  String get egressDialogAttachmentsHeading =>
      'Attachments that may leave this machine:';

  @override
  String egressAttachmentImagesCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count images',
      one: '1 image',
    );
    return '$_temp0';
  }

  @override
  String egressAttachmentAudioCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count audio clips',
      one: '1 audio clip',
    );
    return '$_temp0';
  }

  @override
  String egressAttachmentFilesCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count files',
      one: '1 file',
    );
    return '$_temp0';
  }

  @override
  String get egressAttachmentExifStripped => 'EXIF stripped';

  @override
  String get egressAttachmentIncludesTranscript => 'includes transcript';

  @override
  String get egressMemoryTierUnspecified => 'Memory';

  @override
  String get egressMemoryTierPersona => 'Persona';

  @override
  String get egressMemoryTierProfile => 'Profile';

  @override
  String get egressMemoryTierBelief => 'Belief';

  @override
  String get egressMemoryTierNote => 'Note';

  @override
  String get memoryEgressPinnedHeading => 'Memory pinned into this run:';

  @override
  String get memoryEgressPinnedDetail =>
      'These documents are in the prompt as written.';

  @override
  String get memoryEgressReachableHeading =>
      'Memory the memory tools can reach:';

  @override
  String get memoryEgressReachableDetail =>
      'Nothing here is in the prompt. A tool call would have to go and read it, and whatever it read would then be part of this run.';

  @override
  String get memoryEgressToolsHeading => 'The memory tools this run may call:';

  @override
  String get memoryEgressToolsDetail =>
      'What those tools return is part of this run and may be sent with it.';

  @override
  String get memoryEgressUnnamed =>
      'The server did not name which memory this run may send.';

  @override
  String get memoryEgressBodyMayBeSent => 'full content may be sent';

  @override
  String get memoryEgressNameOnly => 'name and location only';

  @override
  String get auditPageTitle => 'Audit';

  @override
  String get auditPageSubtitle =>
      'Redacted record of actions taken on this machine. Only allowlisted fields are disclosed — raw payloads, tokens, and tool arguments are not returned; human approval comments and denial reasons appear as typed.';

  @override
  String get auditFilterActionLabel => 'Action';

  @override
  String get auditFilterActionHint => 'Exact action (e.g. tool.call.after)';

  @override
  String get auditFilterActionPickTooltip => 'Pick a known action';

  @override
  String get auditFilterActionAll => 'All actions';

  @override
  String get auditFilterCorrelationLabel => 'Correlation / run ID';

  @override
  String get auditFilterCorrelationHint => 'Exact correlation or run ID';

  @override
  String get auditFilterApply => 'Apply';

  @override
  String get auditFilterClear => 'Clear filters';

  @override
  String get auditRefreshAction => 'Refresh';

  @override
  String get auditTimeRangeAll => 'All time';

  @override
  String get auditTimeRange24h => 'Last 24h';

  @override
  String get auditTimeRange7d => 'Last 7d';

  @override
  String get auditTimeRange30d => 'Last 30d';

  @override
  String get auditTimeRangeCustom => 'Custom';

  @override
  String get auditTimeStartLabel => 'From (inclusive, UTC)';

  @override
  String get auditTimeEndLabel => 'To (exclusive, UTC)';

  @override
  String get auditTimeInputHint => 'YYYY-MM-DD HH:MM';

  @override
  String get auditTimePickTooltip => 'Pick date and time';

  @override
  String get auditTimeFormatInvalid =>
      'Use YYYY-MM-DD or YYYY-MM-DD HH:MM (UTC).';

  @override
  String get auditTimeRangeInvalid =>
      'Start time must be strictly before end time.';

  @override
  String auditTimestampUtc(String date, String time) {
    return '$date $time UTC';
  }

  @override
  String auditDurationMs(int ms) {
    return '$ms ms';
  }

  @override
  String auditDurationSeconds(String seconds) {
    return '$seconds s';
  }

  @override
  String auditDurationMinutes(String minutes) {
    return '$minutes min';
  }

  @override
  String get auditOrderNewest => 'Newest first';

  @override
  String get auditOrderOldest => 'Oldest first';

  @override
  String get auditActorAll => 'All actors';

  @override
  String get auditActorClient => 'Client';

  @override
  String get auditActorDevice => 'Paired device';

  @override
  String get auditActorRuntime => 'Runtime';

  @override
  String get auditActorAutomation => 'Automation';

  @override
  String get auditActorMcp => 'MCP client';

  @override
  String get auditActorChannelGateway => 'Channel gateway';

  @override
  String get auditActorSystem => 'System';

  @override
  String get auditActorApprovalConsumer => 'Approval consumer';

  @override
  String get auditActorInternalUnknown => 'Internal service';

  @override
  String get auditActorFilterScopeNote =>
      'Actor filter applies to loaded entries only — load more to check additional pages.';

  @override
  String get auditActionFamilyInboundMcpOAuth => 'Inbound MCP OAuth';

  @override
  String get auditActionFamilyInboundMcp => 'Inbound MCP';

  @override
  String get auditActionFamilyInboundA2a => 'Inbound A2A';

  @override
  String get auditActionFamilyBlindRelay => 'Blind relay';

  @override
  String get auditActionFamilyChannel => 'Channel gateway';

  @override
  String get auditActionFamilyWebhook => 'Outbound webhook';

  @override
  String get auditActionFamilyA2a => 'A2A peer';

  @override
  String get auditActionFamilyMemorySensitivity => 'Memory sensitivity';

  @override
  String get auditActionFamilyMemory => 'Memory';

  @override
  String get auditActionFamilyMessage => 'Message';

  @override
  String get auditActionFamilyWeb => 'Web tools';

  @override
  String get auditActionFamilyMcpElicitation => 'MCP elicitation';

  @override
  String get auditActionFamilyMcpOperation => 'Remote MCP operation';

  @override
  String get auditActionFamilyMcpOAuth => 'MCP OAuth';

  @override
  String get auditActionFamilyMcpHeaders => 'MCP headers';

  @override
  String get auditActionFamilyMcp => 'MCP registry';

  @override
  String get auditActionFamilyWatch => 'Proactive watch';

  @override
  String get auditActionFamilyTeam => 'Specialist team';

  @override
  String get auditActionFamilySkill => 'Skill';

  @override
  String get auditActionFamilyServerSettings => 'Server settings';

  @override
  String get auditActionFamilyDevice => 'Device identity';

  @override
  String get auditActionFamilyApproval => 'Approval';

  @override
  String get auditActionFamilyToolCall => 'Tool call';

  @override
  String get auditActionFamilyEgress => 'Remote egress';

  @override
  String get auditActionFamilyAutomation => 'Automation';

  @override
  String get auditActionFamilyIntegration => 'Integration';

  @override
  String get auditActionFamilySessionSummary => 'Session summary';

  @override
  String get auditActionFamilySession => 'Conversation';

  @override
  String get auditActionFamilyAuth => 'Authentication';

  @override
  String get auditActionFamilyRun => 'Run lifecycle';

  @override
  String get auditActionFamilyXTool => 'Custom tool';

  @override
  String get auditActionFamilyRetention => 'Retention';

  @override
  String get auditActionFamilyDatabaseSecurity => 'Database security';

  @override
  String get auditActionFamilyVoice => 'Local voice';

  @override
  String get auditActionFamilyAttachment => 'Attachment';

  @override
  String get auditActionFamilyReminder => 'Reminder';

  @override
  String get auditActionFamilyLocalImport => 'Local import';

  @override
  String get auditActionFamilyAgentHarness => 'Agent harness';

  @override
  String get auditActionFamilyLocalEngine => 'Local engine';

  @override
  String get auditActionInboundMcpClientCreated => 'Inbound MCP client created';

  @override
  String get auditActionInboundMcpClientScopesUpdated =>
      'Inbound MCP client scopes updated';

  @override
  String get auditActionInboundMcpClientTokenRotated =>
      'Inbound MCP client token rotated';

  @override
  String get auditActionInboundMcpClientRevoked => 'Inbound MCP client revoked';

  @override
  String get auditActionInboundMcpClientDeleted => 'Inbound MCP client deleted';

  @override
  String get auditActionInboundMcpClientEgressPolicyUpdated =>
      'Inbound MCP egress policy updated';

  @override
  String get auditActionInboundMcpAuthFailed =>
      'Inbound MCP authentication failed';

  @override
  String get auditActionInboundMcpOriginRejected =>
      'Inbound MCP origin rejected';

  @override
  String get auditActionInboundMcpToolCalled => 'Inbound MCP tool called';

  @override
  String get auditActionInboundMcpToolDenied => 'Inbound MCP tool denied';

  @override
  String get auditActionInboundMcpTaskRead => 'Inbound MCP task read';

  @override
  String get auditActionInboundMcpTaskDenied => 'Inbound MCP task denied';

  @override
  String get auditActionInboundMcpTaskCancelled => 'Inbound MCP task cancelled';

  @override
  String get auditActionInboundMcpOAuthDcrRejected =>
      'MCP OAuth registration rejected';

  @override
  String get auditActionInboundMcpOAuthClientRegistered =>
      'MCP OAuth client registered';

  @override
  String get auditActionInboundMcpOAuthAuthorizeRateLimited =>
      'MCP OAuth authorize rate limited';

  @override
  String get auditActionInboundMcpOAuthAuthorizeRequested =>
      'MCP OAuth authorization requested';

  @override
  String get auditActionInboundMcpOAuthAuthorizeApproved =>
      'MCP OAuth authorization approved';

  @override
  String get auditActionInboundMcpOAuthAuthorizeDenied =>
      'MCP OAuth authorization denied';

  @override
  String get auditActionInboundMcpOAuthTokenRejected =>
      'MCP OAuth token rejected';

  @override
  String get auditActionInboundMcpOAuthTokenIssued => 'MCP OAuth token issued';

  @override
  String get auditActionInboundMcpOAuthTokenRefreshed =>
      'MCP OAuth token refreshed';

  @override
  String get auditActionInboundMcpOAuthRefreshReuseDetected =>
      'MCP OAuth refresh token reuse detected';

  @override
  String get auditActionInboundMcpOAuthTokenRevoked =>
      'MCP OAuth token revoked';

  @override
  String get auditActionInboundMcpSubscriptionCreated =>
      'MCP Events subscription created';

  @override
  String get auditActionInboundMcpSubscriptionRevoked =>
      'MCP Events subscription revoked';

  @override
  String get auditActionInboundMcpEventDelivered => 'MCP Event delivered';

  @override
  String get auditActionInboundMcpEventDeliveryFailed =>
      'MCP Event delivery failed';

  @override
  String get auditActionInboundA2aPeerCreated => 'Inbound A2A peer created';

  @override
  String get auditActionInboundA2aPeerPolicyUpdated =>
      'Inbound A2A peer policy updated';

  @override
  String get auditActionInboundA2aPeerTokenRotated =>
      'Inbound A2A peer token rotated';

  @override
  String get auditActionInboundA2aPeerRevoked => 'Inbound A2A peer revoked';

  @override
  String get auditActionInboundA2aPeerDeleted => 'Inbound A2A peer deleted';

  @override
  String get auditActionInboundA2aOriginRejected =>
      'Inbound A2A origin rejected';

  @override
  String get auditActionInboundA2aAuthFailed =>
      'Inbound A2A authentication failed';

  @override
  String get auditActionInboundA2aRateLimited =>
      'Inbound A2A request rate limited';

  @override
  String get auditActionInboundA2aDenied => 'Inbound A2A request denied';

  @override
  String get auditActionInboundA2aCardRead => 'Inbound A2A agent card read';

  @override
  String get auditActionInboundA2aTaskSubmitted => 'Inbound A2A task submitted';

  @override
  String get auditActionInboundA2aTaskRead => 'Inbound A2A task read';

  @override
  String get auditActionInboundA2aTaskCancelled => 'Inbound A2A task cancelled';

  @override
  String get auditActionChannelBindingCreated => 'Channel binding created';

  @override
  String get auditActionChannelBindingTokensRotated =>
      'Channel binding tokens rotated';

  @override
  String get auditActionChannelBindingRevoked => 'Channel binding revoked';

  @override
  String get auditActionChannelBindingDeleted => 'Channel binding deleted';

  @override
  String get auditActionChannelInboundAccepted =>
      'Channel inbound message accepted';

  @override
  String get auditActionChannelInboundRejected =>
      'Channel inbound message rejected';

  @override
  String get auditActionChannelDeliverySent => 'Channel reply delivered';

  @override
  String get auditActionChannelDeliveryDropped => 'Channel reply dropped';

  @override
  String get auditActionChannelDeliveryGone => 'Channel destination gone';

  @override
  String get auditActionChannelDeliveryUncertain =>
      'Channel delivery outcome uncertain';

  @override
  String get auditActionWebhookCreated => 'Outbound webhook created';

  @override
  String get auditActionWebhookRevoked => 'Outbound webhook revoked';

  @override
  String get auditActionWebhookDeleted => 'Outbound webhook deleted';

  @override
  String get auditActionWebhookTriggered => 'Outbound webhook triggered';

  @override
  String get auditActionA2aPeerRegistered => 'A2A peer registered';

  @override
  String get auditActionA2aPeerEnabled => 'A2A peer enabled';

  @override
  String get auditActionA2aPeerDisabled => 'A2A peer disabled';

  @override
  String get auditActionA2aPeerCardRefreshed => 'A2A peer card refreshed';

  @override
  String get auditActionA2aPeerCredentialRotated =>
      'A2A peer credential rotated';

  @override
  String get auditActionA2aPeerCredentialCleared =>
      'A2A peer credential cleared';

  @override
  String get auditActionA2aPeerDeleted => 'A2A peer deleted';

  @override
  String get auditActionMemorySensitivityChanged =>
      'Memory sensitivity changed';

  @override
  String get auditActionMemorySensitivityOverrideSet =>
      'Memory sensitivity override saved';

  @override
  String get auditActionMemorySensitivityOverrideRevoked =>
      'Memory sensitivity override revoked';

  @override
  String get auditActionMemorySensitivityOverrideUsed =>
      'Memory sensitivity override used';

  @override
  String get auditActionMemorySessionSettingsChanged =>
      'Conversation memory settings changed';

  @override
  String get auditActionMemoryCandidateExtracted =>
      'Memory candidate auto-extracted';

  @override
  String get auditActionMemoryCandidateExpired =>
      'Auto-extracted memory candidate expired';

  @override
  String get auditActionMemoryAutoExtractChanged =>
      'Memory auto-extraction setting changed';

  @override
  String get auditActionMemoryNoteSuperseded => 'Memory belief superseded';

  @override
  String get auditActionMemoryNoteReverted => 'Memory belief reverted';

  @override
  String get auditActionMemoryNoteDeleted => 'Memory belief deleted';

  @override
  String get auditActionMessageDeleted => 'Conversation message deleted';

  @override
  String get auditActionMcpOperationStarted => 'Remote MCP operation started';

  @override
  String get auditActionMcpOperationUpdated => 'Remote MCP operation updated';

  @override
  String get auditActionMcpOperationCancelRequested =>
      'Remote MCP operation cancel requested';

  @override
  String get auditActionMcpOperationFinished => 'Remote MCP operation finished';

  @override
  String get auditActionMcpElicitationRequested => 'MCP form input requested';

  @override
  String get auditActionMcpElicitationSubmitted => 'MCP form input submitted';

  @override
  String get auditActionMcpElicitationDeclined => 'MCP form input declined';

  @override
  String get auditActionMcpElicitationRefused => 'MCP form input refused';

  @override
  String get auditActionWatchCreated => 'Watch created';

  @override
  String get auditActionWatchUpdated => 'Watch updated';

  @override
  String get auditActionWatchEnabled => 'Watch enabled';

  @override
  String get auditActionWatchDisabled => 'Watch disabled';

  @override
  String get auditActionWatchModeChanged => 'Watch mode changed';

  @override
  String get auditActionWatchAutoEnabled => 'Watch auto mode enabled';

  @override
  String get auditActionWatchResumed => 'Watch resumed';

  @override
  String get auditActionWatchDeleted => 'Watch deleted';

  @override
  String get auditActionWatchSuspended => 'Watch suspended';

  @override
  String get auditActionWatchProposalAccepted => 'Watch proposal accepted';

  @override
  String get auditActionWatchProposalDismissed => 'Watch proposal dismissed';

  @override
  String get auditActionWatchThreadRewatched => 'Watch thread re-watched';

  @override
  String get auditActionWatchThreadDetached => 'Watch thread detached';

  @override
  String get auditActionWatchThreadSessionFull =>
      'Watch thread reached run limit';

  @override
  String get auditActionTeamDelegate => 'Task delegated to specialist';

  @override
  String get auditActionTeamAsk => 'Specialist brokered peer request';

  @override
  String get auditActionTeamHandoffCompleted => 'Sandbox handoff ready';

  @override
  String get auditActionTeamHandoffFailed => 'Sandbox handoff failed';

  @override
  String get auditActionTeamProfileSaved => 'Specialist profile saved';

  @override
  String get auditActionSkillImportStaged => 'Skill import staged';

  @override
  String get auditActionSkillImportInstalled =>
      'Skill installed from quarantine';

  @override
  String get auditActionSkillImportDiscarded => 'Staged skill import discarded';

  @override
  String get auditActionSkillImportRolledBack => 'Skill import rolled back';

  @override
  String get auditActionSkillDocumentSaved => 'Skill document saved';

  @override
  String get auditActionServerSettingsUpdated => 'Server settings updated';

  @override
  String get auditActionMcpServerHeadersUpdated => 'MCP server headers updated';

  @override
  String get auditActionMcpServerHeadersCleared => 'MCP server headers cleared';

  @override
  String get auditActionMcpServerOAuthUpdated => 'MCP server OAuth updated';

  @override
  String get auditActionMcpServerOAuthCleared => 'MCP server OAuth cleared';

  @override
  String get auditActionDevicePaired => 'Device paired';

  @override
  String get auditActionDeviceTokenIssued => 'Device token issued';

  @override
  String get auditActionDeviceRevoked => 'Device revoked';

  @override
  String get auditActionBlindRelayConnected => 'Blind relay connected';

  @override
  String get auditActionBlindRelayOutage => 'Blind relay outage';

  @override
  String get auditActionBlindRelayEnvelopeRejected =>
      'Blind relay envelope rejected';

  @override
  String get auditActionBlindRelayPeerRevoked => 'Blind relay peer revoked';

  @override
  String get auditActionSessionSummarySaved => 'Session summary saved';

  @override
  String get auditActionSessionSummaryInvalidated =>
      'Session summary invalidated';

  @override
  String get auditActionXToolCandidateCreated =>
      'Custom tool candidate created';

  @override
  String get auditActionXToolCandidateProposed =>
      'Custom tool candidate proposed';

  @override
  String get auditActionXToolCandidateUpdated =>
      'Custom tool candidate updated';

  @override
  String get auditActionXToolCandidateApproved =>
      'Custom tool candidate approved';

  @override
  String get auditActionXToolCandidateRejected =>
      'Custom tool candidate rejected';

  @override
  String get auditActionXToolCandidateEnabled => 'Custom tool enabled';

  @override
  String get auditActionXToolCandidateDisabled => 'Custom tool disabled';

  @override
  String get auditActionXToolCandidateDeleted =>
      'Custom tool candidate deleted';

  @override
  String get auditActionXToolCandidateTested => 'Custom tool sandbox tests run';

  @override
  String get auditActionXToolCandidateRolledBack => 'Custom tool rolled back';

  @override
  String get auditActionXToolExecuted => 'Custom tool executed';

  @override
  String get auditActionSkillCatalogStaged => 'Curated skill staged';

  @override
  String get auditActionSkillProposalCreated => 'Skill proposal created';

  @override
  String get auditActionSkillProposalAccepted => 'Skill proposal accepted';

  @override
  String get auditActionSkillProposalRejected => 'Skill proposal rejected';

  @override
  String get auditActionSkillProposalRolledBack => 'Skill proposal rolled back';

  @override
  String get auditActionMcpCatalogImported => 'Curated MCP server imported';

  @override
  String get auditActionRetentionSweepCompleted => 'Retention sweep completed';

  @override
  String get auditActionDatabaseEncryptionMigrated =>
      'Database encryption migrated';

  @override
  String get auditActionDatabaseEncryptionRolledBack =>
      'Database encryption rolled back';

  @override
  String get auditActionDatabaseKeyRotated => 'Database encryption key rotated';

  @override
  String get auditActionDatabaseLegacySkillRecoveryDropped =>
      'Legacy skill recovery dropped';

  @override
  String get auditActionDatabaseKeyLossRecovered =>
      'Database key-loss recovery completed';

  @override
  String get auditActionDatabaseRetired => 'Database cryptographically retired';

  @override
  String get auditActionDatabaseBackupCreated => 'Database backup created';

  @override
  String get auditActionDatabasePredecessorDestroyed =>
      'Predecessor database destroyed';

  @override
  String get auditActionAutomationBlockedDatabaseLocked =>
      'Automation skipped (database locked)';

  @override
  String get auditActionVoiceTranscribed => 'Local audio transcribed';

  @override
  String get auditActionVoiceSynthesized => 'Local speech synthesized';

  @override
  String get auditActionAttachmentUploaded => 'Attachment uploaded';

  @override
  String get auditActionAttachmentDeleted => 'Attachment deleted';

  @override
  String get auditActionAttachmentExpired => 'Attachment expired';

  @override
  String get auditActionAttachmentCleanupFailed => 'Attachment cleanup failed';

  @override
  String get auditActionReminderCreated => 'Reminder created';

  @override
  String get auditActionReminderUpdated => 'Reminder updated';

  @override
  String get auditActionReminderSnoozed => 'Reminder snoozed';

  @override
  String get auditActionReminderCompleted => 'Reminder completed';

  @override
  String get auditActionReminderCancelled => 'Reminder cancelled';

  @override
  String get auditActionReminderDeleted => 'Reminder deleted';

  @override
  String get auditActionIntegrationOAuthClientRegistered =>
      'OAuth client registered';

  @override
  String get auditActionIntegrationOAuthClientRevoked => 'OAuth client revoked';

  @override
  String get auditActionIntegrationOAuthClientDeleted => 'OAuth client deleted';

  @override
  String get auditActionIntegrationOAuthAuthStarted =>
      'Integration OAuth started';

  @override
  String get auditActionIntegrationOAuthAuthorized =>
      'Integration OAuth authorized';

  @override
  String get auditActionIntegrationCredentialRotated =>
      'Integration credential rotated';

  @override
  String get auditActionConnectorSourceDeleted =>
      'Connector source items deleted';

  @override
  String get auditActionLocalImportCommitted => 'Local memory import committed';

  @override
  String get auditActionLocalImportItemPromoted => 'Local import item promoted';

  @override
  String get auditActionLocalImportRolledBack =>
      'Local memory import rolled back';

  @override
  String get auditActionAgentHarnessCreated => 'Agent harness created';

  @override
  String get auditActionAgentHarnessUpdated => 'Agent harness updated';

  @override
  String get auditActionAgentHarnessDeleted => 'Agent harness deleted';

  @override
  String get auditActionSessionAgentHarnessSet =>
      'Conversation routed to agent harness';

  @override
  String get auditActionSessionAgentHarnessCleared =>
      'Conversation agent harness cleared';

  @override
  String get auditActionSessionLocalEngineSet =>
      'Conversation local engine set';

  @override
  String get auditActionSessionLocalEngineCleared =>
      'Conversation local engine cleared';

  @override
  String get auditPayloadStateUnspecifiedLabel => 'State unknown';

  @override
  String get auditPayloadStateAbsentLabel => 'No payload';

  @override
  String get auditPayloadStatePresentLabel => 'Redacted payload';

  @override
  String get auditPayloadStatePresentMetadataOnlyLabel => 'Metadata only';

  @override
  String get auditPayloadStateScrubbedLabel => 'Scrubbed';

  @override
  String get auditPayloadStateUnspecifiedDetail =>
      'The server did not report a recognized payload state for this entry.';

  @override
  String get auditPayloadStateAbsentDetail =>
      'No payload was ever stored for this entry.';

  @override
  String get auditPayloadStatePresentMetadataOnlyDetail =>
      'A payload was recorded, but no fields are disclosed under the read allowlist — either this action is metadata-only, or the stored payload could not be projected.';

  @override
  String get auditPayloadStateScrubbedTitle => 'Payload scrubbed';

  @override
  String get auditPayloadStateScrubbedDetail =>
      'Stored payload content was intentionally replaced with a deletion tombstone when its conversation or record was withdrawn. Structural metadata above is preserved.';

  @override
  String get auditExpandTooltip => 'Inspect details';

  @override
  String get auditCollapseTooltip => 'Hide details';

  @override
  String get auditMetadataHeading => 'Metadata';

  @override
  String get auditPayloadHeading => 'Allowlisted payload';

  @override
  String get auditPayloadFooterNote =>
      'Only allowlisted fields are shown. Raw payloads, tokens, and tool arguments are not returned. Approval comments and denial reasons appear as typed.';

  @override
  String get auditFieldAuditId => 'Audit ID';

  @override
  String get auditFieldTimestamp => 'Recorded at';

  @override
  String get auditFieldActorType => 'Actor type';

  @override
  String get auditFieldActorId => 'Actor ID';

  @override
  String get auditFieldCorrelationId => 'Correlation ID';

  @override
  String get auditFieldTarget => 'Target';

  @override
  String get auditFilterByCorrelationAction => 'Filter by correlation';

  @override
  String get auditFilterByActionAction => 'Filter by action';

  @override
  String get auditValueUnavailable => 'Unavailable';

  @override
  String get auditValueEmpty => '(empty)';

  @override
  String get auditBoolYes => 'Yes';

  @override
  String get auditBoolNo => 'No';

  @override
  String get auditFieldToolName => 'Tool';

  @override
  String get auditFieldServerName => 'Server';

  @override
  String get auditFieldPhase => 'Phase';

  @override
  String get auditFieldMemoryTarget => 'Memory target';

  @override
  String get auditFieldCandidateKind => 'Candidate kind';

  @override
  String get auditFieldRevision => 'Revision';

  @override
  String get auditFieldSettingsGroup => 'Settings group';

  @override
  String get auditFieldElicitationRound => 'Round';

  @override
  String get auditFieldWatchActorScope => 'Actor scope';

  @override
  String get auditFieldWatchConsent => 'Auto consent';

  @override
  String get auditFieldStatus => 'Status';

  @override
  String get auditFieldReason => 'Policy reason';

  @override
  String get auditFieldDetailReason => 'Reason';

  @override
  String get auditFieldSuspensionCause => 'Suspension cause';

  @override
  String get auditFieldDuration => 'Duration';

  @override
  String get auditFieldErrorCode => 'Error code';

  @override
  String get auditFieldProvider => 'Provider';

  @override
  String get auditFieldSummaryProvider => 'Summary provider';

  @override
  String get auditFieldPlatform => 'Platform';

  @override
  String get auditFieldHostProfile => 'Host profile';

  @override
  String get auditFieldDestinationType => 'Destination type';

  @override
  String get auditFieldDisplayName => 'Display name';

  @override
  String get auditFieldSpecialist => 'Specialist';

  @override
  String get auditFieldSkillId => 'Skill';

  @override
  String get auditFieldWatchId => 'Watch ID';

  @override
  String get auditFieldUnattended => 'Unattended';

  @override
  String get auditFieldAutomationId => 'Automation ID';

  @override
  String get auditFieldAutomationName => 'Automation';

  @override
  String get auditFieldMethod => 'Method';

  @override
  String get auditFieldRelayStageOrTarget => 'Relay stage or target';

  @override
  String get auditFieldElicitationMode => 'Elicitation mode';

  @override
  String get auditFieldEventName => 'Event';

  @override
  String get auditFieldOAuthGrant => 'OAuth grant';

  @override
  String get auditFieldAuthMode => 'Auth mode';

  @override
  String get auditFieldRequestId => 'Request ID';

  @override
  String get auditFieldSummaryId => 'Summary ID';

  @override
  String get auditFieldOperationId => 'Operation ID';

  @override
  String get auditFieldConnectionId => 'Connection ID';

  @override
  String get auditFieldWatchEventId => 'Watch event ID';

  @override
  String get auditFieldWatchThreadId => 'Watch thread ID';

  @override
  String get auditFieldRevisionRef => 'Reference ID';

  @override
  String get auditFieldImportOrRollbackId => 'Import / rollback ID';

  @override
  String get auditFieldDeletedRuns => 'Deleted runs';

  @override
  String get auditFieldDeletedMessages => 'Deleted messages';

  @override
  String get auditFieldDecisionComment => 'Decision comment';

  @override
  String get auditFieldDenialReason => 'Denial reason';

  @override
  String get auditRationaleEmpty => 'No comment entered';

  @override
  String get auditDenialReasonEmpty => 'No reason entered';

  @override
  String get auditRationaleTruncated => 'Truncated to 512 bytes when recorded';

  @override
  String get auditFieldEndpointHost => 'Endpoint host';

  @override
  String get auditFieldRelayHost => 'Relay host';

  @override
  String get auditFieldWatchDestination => 'Destination';

  @override
  String get auditFieldRedirectHost => 'Redirect host';

  @override
  String get auditFieldTokenFamily => 'Token family';

  @override
  String get auditFieldChangedFields => 'Changed fields';

  @override
  String get auditFieldRequiredScope => 'Required scope';

  @override
  String get auditFieldRequestedFields => 'Requested fields';

  @override
  String get auditFieldAnsweredFields => 'Answered fields';

  @override
  String get auditFieldEgressCategories => 'Data categories';

  @override
  String get auditFieldEgressCategoryUnknown => 'Unrecognized category';

  @override
  String get auditFieldEgressDecisionVersion => 'Consent version';

  @override
  String get auditFieldEgressConsentGrantedAt => 'Consent granted at';

  @override
  String get auditFieldMcpServerTier => 'MCP server tier';

  @override
  String get auditFieldMcpServerUrl => 'MCP server URL';

  @override
  String get auditFieldAdopted => 'Adopted';

  @override
  String get auditFieldTokenConfigured => 'Token configured';

  @override
  String get auditFieldRemoteDiscoveryAttempted => 'Remote discovery attempted';

  @override
  String get auditFieldDiscoverySucceeded => 'Discovery succeeded';

  @override
  String get auditFieldImportedServers => 'Imported servers';

  @override
  String get auditFieldSkippedServers => 'Skipped servers';

  @override
  String get auditFieldRefusedServers => 'Refused servers';

  @override
  String get auditFieldToolPolicy => 'Tool policy';

  @override
  String get auditFieldDeviceId => 'Device ID';

  @override
  String get auditFieldPublicKeyFingerprint => 'Public key fingerprint';

  @override
  String get auditFieldTokenId => 'Token ID';

  @override
  String get auditFieldScopes => 'Scopes';

  @override
  String get auditFieldToolRuntime => 'Tool runtime';

  @override
  String get auditFieldProposalKind => 'Proposal kind';

  @override
  String get auditFieldProposalId => 'Proposal ID';

  @override
  String get auditFieldCatalogEntryId => 'Catalog entry';

  @override
  String get auditFieldOperationStage => 'Operation';

  @override
  String get auditFieldBackupId => 'Backup ID';

  @override
  String get auditFieldRetention => 'Retention';

  @override
  String get auditFieldRetentionSummary => 'Sweep summary';

  @override
  String get auditFieldMimeType => 'MIME type';

  @override
  String get auditFieldAttachmentKind => 'Attachment kind';

  @override
  String get auditFieldTimezone => 'Timezone';

  @override
  String get auditFieldOAuthRegistrationId => 'OAuth registration ID';

  @override
  String get auditFieldImportFormat => 'Import format';

  @override
  String get auditFieldImportId => 'Import ID';

  @override
  String get auditFieldHarnessVendor => 'Harness vendor';

  @override
  String get auditFieldGovernanceMode => 'Governance mode';

  @override
  String get auditFieldLocalEngine => 'Local engine';

  @override
  String get auditUnsupportedTitle => 'Audit log unavailable';

  @override
  String get auditUnsupportedBody =>
      'This backend does not support reading the audit trail.';

  @override
  String get auditErrorTitle => 'Could not load the audit log';

  @override
  String get auditLoadMoreErrorTitle => 'Could not load more entries';

  @override
  String get auditEmptyTitle => 'No audit entries yet';

  @override
  String get auditEmptyBody =>
      'Actions recorded by the backend — approvals, tool calls, connections, MCP changes, and session deletions — will appear here.';

  @override
  String get auditEmptyFilteredTitle => 'No matching audit entries';

  @override
  String get auditEmptyFilteredBody =>
      'No entries matched the active filters. Adjust or clear your filters to view the full trail.';

  @override
  String auditEmptyActorFilteredTitle(String actor) {
    return 'No loaded entries match actor \"$actor\"';
  }

  @override
  String get auditEmptyActorFilteredBody =>
      'Clear the actor filter to view the other entries in this result.';

  @override
  String get auditEmptyActorFilteredBodyWithMore =>
      'Clear the actor filter or load more pages to inspect additional entries.';

  @override
  String get auditClearActorFilter => 'Show all actors';

  @override
  String get auditLoadMore => 'Load more';

  @override
  String get auditLoadingMore => 'Loading...';

  @override
  String auditCountShowing(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Showing $count entries',
      one: 'Showing 1 entry',
    );
    return '$_temp0';
  }

  @override
  String auditCountShowingMore(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: 'Showing $count entries — more available',
      one: 'Showing 1 entry — more available',
    );
    return '$_temp0';
  }

  @override
  String auditCountShowingFiltered(int visible, int loaded) {
    return 'Showing $visible of $loaded loaded entries';
  }

  @override
  String get memorySensitivityLabel => 'Sensitivity';

  @override
  String get memorySensitivityLocalOnly => 'Local only';

  @override
  String get memorySensitivityRemoteOk => 'Remote OK';

  @override
  String get memorySensitivityAgentShareable => 'Agent shareable';

  @override
  String get memorySensitivityUnspecified => 'Local only (default)';

  @override
  String get memoryTierTogglePersona => 'Use persona';

  @override
  String get memoryTierToggleProfile => 'Use profile';

  @override
  String get memoryTierToggleBeliefs => 'Use beliefs';

  @override
  String get memoryTurnOffTooltip => 'Turn off memory for this turn';

  @override
  String get memoryTurnOffActiveTooltip =>
      'Memory is off for this turn (tap to restore)';

  @override
  String get memorySessionControlsTitle => 'Conversation memory';

  @override
  String get memorySessionControlsAction => 'Memory';

  @override
  String get memoryOverridesHeading => 'Destination sensitivity overrides';

  @override
  String get memoryOverridesDescription =>
      'Override sensitivity defaults for specific hosts or export targets. Every override creation, use, and revocation is recorded in the audit log.';

  @override
  String get memoryOverridesEmpty =>
      'No destination sensitivity overrides configured.';

  @override
  String get memoryOverrideTargetPersona => 'Persona';

  @override
  String get memoryOverrideTargetProfile => 'Profile';

  @override
  String get memoryOverrideTargetBelief => 'Belief note';

  @override
  String memoryOverrideTargetBeliefWithId(String id) {
    return 'Belief $id';
  }

  @override
  String get memoryOverrideDestRemoteModel => 'Remote model';

  @override
  String get memoryOverrideDestChannel => 'Channel';

  @override
  String get memoryOverrideDestMcpExport => 'MCP export';

  @override
  String get memoryOverrideDestA2A => 'Agent-to-agent';

  @override
  String get memoryOverrideDestUnknown => 'Unknown';

  @override
  String memoryOverrideRowSummary(
    String target,
    String destinationKind,
    String destination,
  ) {
    return '$target → $destinationKind ($destination)';
  }

  @override
  String get memoryOverrideAllowed => 'Explicitly allowed';

  @override
  String get memoryOverrideBlocked => 'Explicitly blocked';

  @override
  String get memoryOverrideRevoke => 'Revoke';

  @override
  String get memoryOverrideNoteIdLabel => 'Note ID';

  @override
  String get memoryOverrideDestinationLabel =>
      'Destination (e.g. api.openai.com)';

  @override
  String get memoryOverrideAllowAction => 'Allow';

  @override
  String get memoryOverrideBlockAction => 'Block';

  @override
  String get memoryOverrideSaveAction => 'Save override';

  @override
  String get inboundMcpSectionTitle => 'Inbound MCP clients & events';

  @override
  String get inboundMcpSectionSubtitle =>
      'Scoped bearer credentials for external MCP hosts connecting to Turing\'s opt-in loopback server (for example OpenAI Dots, Claude Duet, Grok Bot, or Gemini Spark). Clients start with zero scopes; raw tokens are shown once and never stored.';

  @override
  String get inboundMcpRefreshTooltip => 'Refresh inbound MCP clients';

  @override
  String get inboundMcpLoadErrorTitle => 'Could not load inbound MCP clients';

  @override
  String get inboundMcpAddClientAction => 'New inbound client';

  @override
  String get inboundMcpEmptyTitle => 'No inbound MCP clients';

  @override
  String get inboundMcpEmptyBody =>
      'Create a scoped client when you want an external agent host on this machine (or over a local tunnel) to call Turing\'s bounded MCP tools or subscribe to MCP Events.';

  @override
  String get inboundMcpStatusActive => 'Active';

  @override
  String get inboundMcpStatusRevoked => 'Revoked';

  @override
  String get inboundMcpStatusUnknown => 'Unknown';

  @override
  String get inboundMcpScopeMemoryRead => 'Read memory';

  @override
  String get inboundMcpScopeMemoryReadHint =>
      'Search and read accepted memory notes (turing.memory.search, turing.memory.read)';

  @override
  String get inboundMcpScopeMemoryPropose => 'Propose memory';

  @override
  String get inboundMcpScopeMemoryProposeHint =>
      'Draft untrusted proposals in inbox/ only — never changes active memory';

  @override
  String get inboundMcpScopeTasksSubmit => 'Submit tasks';

  @override
  String get inboundMcpScopeTasksSubmitHint =>
      'Start runs only in explicitly allowed conversation IDs under Turing\'s approval policy';

  @override
  String get inboundMcpScopeTasksRead => 'Read task status';

  @override
  String get inboundMcpScopeTasksReadHint =>
      'Inspect run status only for explicitly allowed conversation IDs';

  @override
  String get inboundMcpScopeEventsSubscribe => 'Subscribe to MCP Events';

  @override
  String get inboundMcpScopeEventsSubscribeHint =>
      'Register signed HTTPS webhook callbacks for Turing events (max 16 per client)';

  @override
  String get inboundMcpScopeTeamRead => 'List specialist profiles';

  @override
  String get inboundMcpScopeTeamReadHint =>
      'Inspect bounded metadata of active local specialists (turing.team.list) — never exposes raw instructions or secrets';

  @override
  String get inboundMcpScopeTeamDelegate => 'Delegate to specialists';

  @override
  String get inboundMcpScopeTeamDelegateHint =>
      'Queue tasks for active local specialists in explicitly allowed conversation IDs under Turing\'s approval policy (turing.tasks.delegate)';

  @override
  String get inboundMcpScopeMemoryTracesRead => 'Read memory traces';

  @override
  String get inboundMcpScopeMemoryTracesReadHint =>
      'Inspect content-free MEM-012 memory traces strictly for this client\'s own runs (turing.memory.traces)';

  @override
  String get inboundMcpScopeUnknown => 'Unrecognized scope';

  @override
  String get inboundMcpNoScopesChip => 'No scopes granted';

  @override
  String inboundMcpTokenHintLabel(String hint) {
    return 'Token: $hint';
  }

  @override
  String inboundMcpActiveSubscriptionsCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count active subscriptions',
      one: '1 active subscription',
    );
    return '$_temp0';
  }

  @override
  String inboundMcpAllowedSessionsLabel(String sessions) {
    return 'Allowed sessions: $sessions';
  }

  @override
  String inboundMcpLastUsedLabel(String timestamp) {
    return 'Last used $timestamp';
  }

  @override
  String get inboundMcpLastUsedNever => 'Never used';

  @override
  String inboundMcpRevokedAtLabel(String timestamp) {
    return 'Revoked $timestamp';
  }

  @override
  String get inboundMcpEditScopesAction => 'Edit scopes';

  @override
  String get inboundMcpRotateTokenAction => 'Rotate token';

  @override
  String get inboundMcpRevokeAction => 'Revoke';

  @override
  String get inboundMcpDeleteAction => 'Delete';

  @override
  String get inboundMcpCancelAction => 'Cancel';

  @override
  String get inboundMcpCreateDialogTitle => 'New inbound MCP client';

  @override
  String get inboundMcpNameLabel => 'Client name';

  @override
  String get inboundMcpNameHelper =>
      'For example \"OpenAI Dots\" or \"Claude Duet\" (up to 120 characters)';

  @override
  String get inboundMcpScopesHeading =>
      'Granted scopes (none selected by default)';

  @override
  String get inboundMcpAllowedSessionsFieldLabel =>
      'Allowed session IDs (optional)';

  @override
  String get inboundMcpAllowedSessionsFieldHelper =>
      'Comma- or newline-separated conversation IDs for tasks and session-scoped events (max 64)';

  @override
  String get inboundMcpCreateSubmit => 'Create client';

  @override
  String get inboundMcpCreatingSubmit => 'Creating…';

  @override
  String inboundMcpUpdateScopesTitle(String name) {
    return 'Edit scopes for \"$name\"';
  }

  @override
  String get inboundMcpSaveScopesSubmit => 'Save scopes';

  @override
  String get inboundMcpSavingSubmit => 'Saving…';

  @override
  String get inboundMcpRotatingSubmit => 'Rotating…';

  @override
  String get inboundMcpEditUnknownScopesWarning =>
      'This client holds unrecognized scopes from a newer backend. Saving changes here will remove them.';

  @override
  String get inboundMcpNameRequiredError => 'Enter a client name.';

  @override
  String get inboundMcpNameTooLongError =>
      'Client name must be 120 characters or fewer.';

  @override
  String get inboundMcpAllowedSessionsTooManyError =>
      'At most 64 allowed session IDs may be listed.';

  @override
  String get inboundMcpAllowedSessionIdTooLongError =>
      'Each session ID must be 256 characters or fewer.';

  @override
  String inboundMcpRotateConfirmTitle(String name) {
    return 'Rotate token for \"$name\"?';
  }

  @override
  String get inboundMcpRotateConfirmBody =>
      'Rotating immediately invalidates the previous bearer token and returns a new token once. Update the external client with the new token.';

  @override
  String inboundMcpRevokeConfirmTitle(String name) {
    return 'Revoke \"$name\"?';
  }

  @override
  String get inboundMcpRevokeConfirmBody =>
      'Revoking immediately invalidates this client\'s bearer token and stops delivery for its event subscriptions. The metadata record remains for audit visibility.';

  @override
  String inboundMcpDeleteConfirmTitle(String name) {
    return 'Delete \"$name\"?';
  }

  @override
  String get inboundMcpDeleteConfirmBody =>
      'Deleting permanently removes this client and all of its persisted MCP Events subscriptions. Audit records remain.';

  @override
  String inboundMcpOneTimeTokenCreatedTitle(String name) {
    return 'Bearer token for \"$name\"';
  }

  @override
  String inboundMcpOneTimeTokenRotatedTitle(String name) {
    return 'New bearer token for \"$name\"';
  }

  @override
  String get inboundMcpOneTimeTokenWarning =>
      'Copy this bearer token now. Turing stores only its SHA-256 digest and can never display it again after you close this dialog.';

  @override
  String get inboundMcpCopyTokenAction => 'Copy token';

  @override
  String get inboundMcpTokenCopiedMessage =>
      'Bearer token copied to clipboard.';

  @override
  String get inboundMcpDoneAction => 'Done';

  @override
  String inboundMcpMutationError(String name, String error) {
    return 'Could not update \"$name\": $error';
  }

  @override
  String get inboundMcpSubscriptionsHeading => 'MCP Events subscriptions';

  @override
  String get inboundMcpSubscriptionsLoadErrorTitle =>
      'Could not load MCP Events subscriptions';

  @override
  String get inboundMcpSubscriptionsEmptyBody =>
      'No persisted MCP Events webhook subscriptions.';

  @override
  String inboundMcpSubscriptionClientLabel(String client) {
    return 'Client: $client';
  }

  @override
  String inboundMcpSubscriptionExpiresLabel(String timestamp) {
    return 'Expires $timestamp';
  }

  @override
  String inboundMcpSubscriptionRevokeTitle(String eventName) {
    return 'Revoke \"$eventName\" subscription?';
  }

  @override
  String inboundMcpSubscriptionRevokeBody(
    String eventName,
    String callbackUrl,
  ) {
    return 'Turing will immediately stop delivering \"$eventName\" webhooks to $callbackUrl.';
  }

  @override
  String inboundMcpSubscriptionRevokeError(String error) {
    return 'Could not revoke subscription: $error';
  }

  @override
  String get webhooksSectionTitle => 'Outbound webhooks';

  @override
  String get webhooksSectionSubtitle =>
      'Governed HTTPS webhook targets (for example Grok Bot routines or Standard Webhooks receivers). Credentials are write-only and sealed on the backend; every run asks for remote egress consent and triggers default to \"Asks first\".';

  @override
  String get webhooksRefreshTooltip => 'Refresh outbound webhooks';

  @override
  String get webhooksLoadErrorTitle => 'Could not load outbound webhooks';

  @override
  String get webhooksStorageUnconfiguredTitle =>
      'Webhook credential storage is not configured';

  @override
  String get webhooksStorageUnconfiguredFallback =>
      'Set TURING_INTEGRATION_KEY on the backend so outbound webhook credentials can be stored sealed.';

  @override
  String get webhooksAddAction => 'Add webhook';

  @override
  String get webhooksEmptyTitle => 'No outbound webhooks registered';

  @override
  String get webhooksEmptyBody =>
      'Register a public HTTPS webhook endpoint with Bearer or Standard Webhooks HMAC-SHA256 authentication to expose it through the governed webhooks.trigger tool.';

  @override
  String get webhooksStatusActive => 'Active';

  @override
  String get webhooksStatusRevoked => 'Revoked';

  @override
  String get webhooksStatusUnknown => 'Unknown';

  @override
  String get webhooksAuthBearer => 'Bearer token';

  @override
  String get webhooksAuthStandardWebhooksHmac =>
      'Standard Webhooks HMAC-SHA256';

  @override
  String get webhooksAuthUnknown => 'Unknown auth';

  @override
  String webhooksCredentialHintLabel(String hint) {
    return 'Secret: $hint';
  }

  @override
  String get webhooksCredentialUnreadableWarning =>
      'Stored credential cannot be decrypted with the backend\'s current key. Revoke or delete this webhook and register it again.';

  @override
  String webhooksRevokedAtLabel(String timestamp) {
    return 'Revoked $timestamp';
  }

  @override
  String get webhooksRevokeAction => 'Revoke';

  @override
  String get webhooksDeleteAction => 'Delete';

  @override
  String get webhooksCancelAction => 'Cancel';

  @override
  String get webhooksCreateDialogTitle => 'Add outbound webhook';

  @override
  String get webhooksNameLabel => 'Webhook slug';

  @override
  String get webhooksNameHelper =>
      'Lowercase letters, digits, \'.\', \'_\' or \'-\' (1–64 chars); passed as webhook_name';

  @override
  String get webhooksDisplayNameLabel => 'Display name';

  @override
  String get webhooksDisplayNameHelper =>
      'Human-friendly label shown in egress disclosures (up to 64 chars)';

  @override
  String get webhooksEndpointLabel => 'Target HTTPS URL';

  @override
  String get webhooksEndpointHelper =>
      'Public HTTPS URL with no query string, fragment, or embedded credentials';

  @override
  String get webhooksAuthModeLabel => 'Authentication';

  @override
  String get webhooksBearerSecretLabel => 'Bearer token';

  @override
  String get webhooksBearerSecretHelper =>
      'Write-only. Sent as Authorization: Bearer and never shown again.';

  @override
  String get webhooksHmacSecretLabel => 'Signing secret (whsec_…)';

  @override
  String get webhooksHmacSecretHelper =>
      'Write-only Standard Webhooks secret starting with whsec_. Never shown again.';

  @override
  String get webhooksConsentLabel =>
      'I acknowledge Turing may send JSON POST payloads to this remote HTTPS endpoint after per-run egress consent, and that this secret is write-only.';

  @override
  String get webhooksCreateSubmit => 'Register webhook';

  @override
  String get webhooksCreatingSubmit => 'Registering…';

  @override
  String get webhooksNameInvalidError =>
      'Webhook slug must be 1–64 lowercase letters, digits, \'.\', \'_\' or \'-\', starting with a letter or digit.';

  @override
  String get webhooksDisplayNameInvalidError =>
      'Display name must be 1–64 characters.';

  @override
  String get webhooksEndpointInvalidError =>
      'Endpoint must be a public HTTPS URL without query parameters, fragments, or credentials.';

  @override
  String get webhooksSecretRequiredError => 'Enter a webhook secret.';

  @override
  String get webhooksHmacPrefixError =>
      'Standard Webhooks signing secrets must start with whsec_.';

  @override
  String webhooksRevokeConfirmTitle(String name) {
    return 'Revoke \"$name\"?';
  }

  @override
  String get webhooksRevokeConfirmBody =>
      'Revoking destroys the sealed credential stored for this webhook immediately. The metadata record remains visible until deleted.';

  @override
  String webhooksDeleteConfirmTitle(String name) {
    return 'Delete \"$name\"?';
  }

  @override
  String get webhooksDeleteConfirmBody =>
      'Deleting permanently removes this webhook record and destroys any stored credential. Audit records remain.';

  @override
  String webhooksMutationError(String name, String error) {
    return 'Could not update \"$name\": $error';
  }

  @override
  String get webhooksToolPolicyHeading => 'Webhook tool policy';

  @override
  String get webhooksPolicySafe => 'Runs freely';

  @override
  String get webhooksPolicyApprovalRequired => 'Asks first';

  @override
  String get webhooksPolicyDisabled => 'Disabled';

  @override
  String webhooksPolicyUpdateError(String error) {
    return 'Could not update webhook tool policy: $error';
  }

  @override
  String get memoryAutoExtractTitle => 'Local post-run candidate extraction';

  @override
  String get memoryAutoExtractDetail =>
      'Extract candidate proposals strictly locally from your own messages after completed chats. Zero network egress; proposals land in Inbox as local-only drafts and never activate automatically.';

  @override
  String get memoryCandidateOriginAutoExtract => 'Auto-extracted locally';

  @override
  String get memoryCandidateOriginTool => 'Proposed during chat';

  @override
  String get memoryCandidateOriginExternalMcp => 'Proposed via external MCP';

  @override
  String get memoryCandidateOriginUnspecified => 'Proposal';

  @override
  String get memoryEditBeforePromoteAction => 'Edit before promoting';

  @override
  String get memoryCancelEditAction => 'Cancel edit';

  @override
  String get memoryEditedProposalEmpty =>
      'Enter the belief text you want to promote.';

  @override
  String get memoryNoteSuperseded =>
      'Superseded (excluded from current search and recall).';

  @override
  String memoryNoteSupersededBy(String noteId) {
    return 'Superseded by belief $noteId (excluded from current search and recall).';
  }

  @override
  String memoryNoteRevisionCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count revisions',
      one: '1 revision',
    );
    return '$_temp0';
  }

  @override
  String get memoryNoteSupersedeAction => 'Supersede';

  @override
  String get memoryNoteRevisionsAction => 'Revisions';

  @override
  String get memoryNoteDeleteAction => 'Delete belief';

  @override
  String get memorySupersedeDialogTitle => 'Supersede belief';

  @override
  String get memorySupersedeContentLabel => 'Replacement belief text';

  @override
  String get memorySupersedeReasonLabel => 'Reason for change (optional)';

  @override
  String get memorySupersedeOtherLabel =>
      'Also mark another belief superseded (optional)';

  @override
  String get memorySupersedeNoneOption => 'None';

  @override
  String get memoryRevisionsDialogTitle => 'Revision history';

  @override
  String get memoryRevisionsEmpty => 'No revisions recorded yet.';

  @override
  String memoryRevisionHeading(int number, String action) {
    return 'Revision #$number — $action';
  }

  @override
  String get memoryRevisionCurrentBadge => 'Current';

  @override
  String get memoryRevisionRevertAction => 'Revert to this revision';

  @override
  String get memoryRevisionActionPromoted => 'Promoted';

  @override
  String get memoryRevisionActionSuperseded => 'Superseded';

  @override
  String get memoryRevisionActionReverted => 'Reverted';

  @override
  String get memoryRevisionActionReconciled => 'Reconciled';

  @override
  String get memoryRevisionActionUnspecified => 'Updated';

  @override
  String get memoryDeleteNoteDialogTitle => 'Delete belief?';

  @override
  String get memoryDeleteNoteDialogBody =>
      'This removes the belief file from your vault along with its search index, provenance, and revision history. Deleted beliefs cannot be recalled after restart.';

  @override
  String get memoryConfirmDeleteAction => 'Delete';

  @override
  String get chatDeleteMessageTooltip => 'Delete message';

  @override
  String get chatDeleteMessageDialogTitle => 'Delete message?';

  @override
  String get chatDeleteUserMessageDialogBody =>
      'Deleting this message withdraws the turn, removes it from search, deletes inbox proposals derived from it, and withdraws beliefs whose only evidence came from it.';

  @override
  String get chatDeleteAssistantMessageDialogBody =>
      'Deleting this reply removes it from the conversation and search index while keeping your prompt.';

  @override
  String get egressDialogLocalDelegationHeading =>
      'Local specialist delegation';

  @override
  String get egressDialogLocalDelegationDetail =>
      'team/team.delegate is enabled for local-only specialists. Specialist work and joined results stay on this machine.';

  @override
  String get inboundMcpAuthBearer => 'Bearer token';

  @override
  String get inboundMcpAuthOAuthPublic => 'OAuth 2.1 (PKCE public)';

  @override
  String get inboundMcpAuthOAuthConfidential => 'OAuth 2.1 (confidential)';

  @override
  String get inboundMcpAuthUnknown => 'Unknown auth';

  @override
  String inboundMcpHostProfileChip(String profile) {
    return 'Host: $profile';
  }

  @override
  String get inboundMcpEgressGrantedChip => 'Host egress granted';

  @override
  String get inboundMcpEgressBlockedChip => 'Host egress blocked';

  @override
  String inboundMcpMaxResponseBytesChip(String bytes) {
    return 'Max $bytes B';
  }

  @override
  String inboundMcpAllowedToolsLabel(String tools) {
    return 'Allowed tools: $tools';
  }

  @override
  String inboundMcpRedirectUrisLabel(String uris) {
    return 'Redirect URIs: $uris';
  }

  @override
  String get inboundMcpEditEgressPolicyAction => 'Edit egress & policy';

  @override
  String get inboundMcpHostProfileFieldLabel => 'Host profile (optional)';

  @override
  String get inboundMcpHostProfileFieldHelper =>
      'Preset or custom host identifier (up to 64 characters)';

  @override
  String get inboundMcpHostPresetOpenAiDots => 'OpenAI Dots';

  @override
  String get inboundMcpHostPresetClaudeDuet => 'Claude Duet';

  @override
  String get inboundMcpHostPresetGrokBot => 'Grok Bot';

  @override
  String get inboundMcpHostPresetGeminiSpark => 'Gemini Spark';

  @override
  String get inboundMcpEgressGrantedFieldLabel =>
      'Allow responses to leave this machine for this host';

  @override
  String get inboundMcpEgressGrantedFieldHelper =>
      'Required before remote OAuth hosts (OpenAI Dots, Claude Duet, Grok Bot, Gemini Spark) can call tools or keep MCP Events subscriptions active.';

  @override
  String get inboundMcpMaxResponseBytesFieldLabel =>
      'Max response size (bytes)';

  @override
  String get inboundMcpMaxResponseBytesFieldHelper =>
      'Bounded between 1,024 and 16,384 bytes (default 16,384)';

  @override
  String get inboundMcpAllowedToolsFieldLabel => 'Allowed tools (optional)';

  @override
  String get inboundMcpAllowedToolsFieldHelper =>
      'Comma- or newline-separated server/tool entries (max 64). Remote/recursive servers (integrations, web, webhooks, a2a, team) are refused.';

  @override
  String get inboundMcpRedirectUrisFieldLabel =>
      'OAuth 2.1 redirect URIs (optional)';

  @override
  String get inboundMcpRedirectUrisFieldHelper =>
      'Exact HTTPS redirect URIs with no wildcards, queries, or fragments (max 8). Adding one configures OAuth 2.1 + PKCE.';

  @override
  String get inboundMcpHostProfileTooLongError =>
      'Host profile must be 64 characters or fewer.';

  @override
  String get inboundMcpMaxResponseBytesInvalidError =>
      'Max response size must be a whole number between 1,024 and 16,384 bytes.';

  @override
  String get inboundMcpAllowedToolsTooManyError =>
      'At most 64 allowed tools may be listed.';

  @override
  String get inboundMcpAllowedToolInvalidError =>
      'Each allowed tool must use server/tool format (up to 256 bytes) without spaces or control characters.';

  @override
  String inboundMcpAllowedToolForbiddenServerError(String server) {
    return 'Server \"$server\" cannot be allowlisted for inbound clients.';
  }

  @override
  String get inboundMcpRedirectUrisTooManyError =>
      'At most 8 OAuth redirect URIs may be listed.';

  @override
  String get inboundMcpRedirectUriInvalidError =>
      'Each redirect URI must be an exact HTTPS URL with no wildcards, query string, fragment, or credentials.';

  @override
  String inboundMcpUpdateEgressPolicyTitle(String name) {
    return 'Edit egress & policy for \"$name\"';
  }

  @override
  String get inboundMcpSavePolicySubmit => 'Save policy';

  @override
  String get inboundMcpOAuthRequestsHeading =>
      'OAuth 2.1 authorization requests';

  @override
  String inboundMcpOAuthPendingCount(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other: '$count pending',
      one: '1 pending',
    );
    return '$_temp0';
  }

  @override
  String get inboundMcpOAuthLoadErrorTitle =>
      'Could not load OAuth 2.1 authorization requests';

  @override
  String get inboundMcpOAuthEmptyBody =>
      'No pending or recent OAuth 2.1 + PKCE authorization requests. When an external host like OpenAI Dots, Claude Duet, Grok Bot, or Gemini Spark starts OAuth, approve or deny it here.';

  @override
  String get inboundMcpOAuthStatusPending => 'Pending';

  @override
  String get inboundMcpOAuthStatusApproved => 'Approved';

  @override
  String get inboundMcpOAuthStatusDenied => 'Denied';

  @override
  String get inboundMcpOAuthStatusExpired => 'Expired';

  @override
  String get inboundMcpOAuthStatusUnknown => 'Unknown';

  @override
  String get inboundMcpOAuthPkceChip => 'PKCE S256';

  @override
  String inboundMcpOAuthRedirectUriLabel(String uri) {
    return 'Redirect URI: $uri';
  }

  @override
  String inboundMcpOAuthResourceLabel(String resource) {
    return 'Resource: $resource';
  }

  @override
  String get inboundMcpOAuthRequestedScopesLabel => 'Requested scopes';

  @override
  String get inboundMcpOAuthApprovedScopesLabel => 'Approved scopes';

  @override
  String inboundMcpOAuthExpiresLabel(String timestamp) {
    return 'Expires $timestamp';
  }

  @override
  String inboundMcpOAuthDecidedLabel(String timestamp) {
    return 'Decided $timestamp';
  }

  @override
  String get inboundMcpOAuthApproveAction => 'Review & approve';

  @override
  String get inboundMcpOAuthDenyAction => 'Deny';

  @override
  String inboundMcpOAuthApproveDialogTitle(String name) {
    return 'Approve OAuth 2.1 request for \"$name\"';
  }

  @override
  String get inboundMcpOAuthConsentDisclosure =>
      'Approving issues a single-use PKCE S256 authorization code bound strictly to this redirect URI. Only grant the scopes, sessions, tools, and host egress you intend this external host to use.';

  @override
  String get inboundMcpOAuthRequestedUnknownScopesWarning =>
      'This request asked for unrecognized scopes from a newer backend. Unrecognized scopes cannot be granted here.';

  @override
  String get inboundMcpOAuthApproveSubmit => 'Approve & issue code';

  @override
  String get inboundMcpOAuthApprovingSubmit => 'Approving…';

  @override
  String inboundMcpOAuthDenyConfirmTitle(String name) {
    return 'Deny OAuth request for \"$name\"?';
  }

  @override
  String get inboundMcpOAuthDenyConfirmBody =>
      'Denying cancels this pending authorization request immediately. No authorization code or token will be issued.';

  @override
  String inboundMcpOAuthDenyError(String error) {
    return 'Could not deny OAuth request: $error';
  }

  @override
  String inboundMcpOAuthApprovedResultTitle(String name) {
    return 'Authorization code issued for \"$name\"';
  }

  @override
  String get inboundMcpOAuthApprovedResultWarning =>
      'Copy the authorization code or callback URL now if completing authorization manually. Turing stores only its SHA-256 digest and never displays this authorization code again.';

  @override
  String get inboundMcpOAuthAuthCodeLabel => 'Authorization code';

  @override
  String get inboundMcpOAuthCallbackUrlLabel => 'Callback URL';

  @override
  String get inboundMcpOAuthCopyCodeAction => 'Copy code';

  @override
  String get inboundMcpOAuthCopyCallbackAction => 'Copy callback URL';

  @override
  String get inboundMcpOAuthCodeCopiedMessage =>
      'Authorization code copied to clipboard.';

  @override
  String get inboundMcpOAuthCallbackCopiedMessage =>
      'Callback URL copied to clipboard.';

  @override
  String get inboundA2aSectionTitle => 'Inbound A2A v1.0 peers';

  @override
  String get inboundA2aSectionSubtitle =>
      'Registered peer credentials for external Agent2Agent v1.0 callers reaching Turing\'s opt-in loopback server (A2A-002). Anonymous callers receive zero capability; peers start with zero scopes, run under MEM-017 agent_shareable memory isolation, and keep mutating approvals in Turing.';

  @override
  String get inboundA2aRefreshTooltip => 'Refresh inbound A2A peers';

  @override
  String get inboundA2aLoadErrorTitle => 'Could not load inbound A2A peers';

  @override
  String get inboundA2aAgentCardLabel => 'Local Agent Card path';

  @override
  String get inboundA2aAgentCardHelper =>
      'Served on the loopback A2A listener (default 127.0.0.1:3003) at /.well-known/agent-card.json and /v1/card. Requires a registered peer with card:read scope and A2A-Version: 1.0.';

  @override
  String get inboundA2aCopyCardPathAction => 'Copy path';

  @override
  String get inboundA2aCardPathCopiedMessage =>
      'Agent Card path copied to clipboard.';

  @override
  String get inboundA2aAddPeerAction => 'New inbound A2A peer';

  @override
  String get inboundA2aEmptyTitle => 'No inbound A2A peers';

  @override
  String get inboundA2aEmptyBody =>
      'Register a scoped bearer credential when you want an external A2A v1.0 agent to read Turing\'s Agent Card or submit bounded tasks to explicitly allowed conversations.';

  @override
  String get inboundA2aStatusActive => 'Active';

  @override
  String get inboundA2aStatusRevoked => 'Revoked';

  @override
  String get inboundA2aStatusUnknown => 'Unknown';

  @override
  String get inboundA2aScopeCardRead => 'Read Agent Card';

  @override
  String get inboundA2aScopeCardReadHint =>
      'Fetch /.well-known/agent-card.json and /v1/card';

  @override
  String get inboundA2aScopeTasksSubmit => 'Submit tasks';

  @override
  String get inboundA2aScopeTasksSubmitHint =>
      'Send messages via POST /message:send only in explicitly allowed sessions';

  @override
  String get inboundA2aScopeTasksRead => 'Read task status';

  @override
  String get inboundA2aScopeTasksReadHint =>
      'Poll task status via GET /tasks/<id> for this peer\'s tasks';

  @override
  String get inboundA2aScopeTasksCancel => 'Cancel tasks';

  @override
  String get inboundA2aScopeTasksCancelHint =>
      'Cancel in-flight tasks via POST /tasks/<id>:cancel for this peer';

  @override
  String get inboundA2aScopeUnknown => 'Unrecognized scope';

  @override
  String get inboundA2aNoScopesChip => 'No scopes granted';

  @override
  String inboundA2aTokenHintLabel(String hint) {
    return 'Token: $hint';
  }

  @override
  String inboundA2aRateLimitChip(int rpm) {
    return '$rpm req/min';
  }

  @override
  String inboundA2aMaxResponseBytesChip(String bytes) {
    return 'Max $bytes B';
  }

  @override
  String inboundA2aAllowedSessionsLabel(String sessions) {
    return 'Allowed sessions: $sessions';
  }

  @override
  String inboundA2aAllowedToolsLabel(String tools) {
    return 'Allowed tools: $tools';
  }

  @override
  String inboundA2aAllowedSkillsLabel(String skills) {
    return 'Allowed skills: $skills';
  }

  @override
  String inboundA2aLastUsedLabel(String timestamp) {
    return 'Last used $timestamp';
  }

  @override
  String get inboundA2aLastUsedNever => 'Never used';

  @override
  String inboundA2aRevokedAtLabel(String timestamp) {
    return 'Revoked $timestamp';
  }

  @override
  String get inboundA2aEditPolicyAction => 'Edit policy';

  @override
  String get inboundA2aRotateTokenAction => 'Rotate token';

  @override
  String get inboundA2aRevokeAction => 'Revoke';

  @override
  String get inboundA2aDeleteAction => 'Delete';

  @override
  String get inboundA2aCancelAction => 'Cancel';

  @override
  String get inboundA2aDoneAction => 'Done';

  @override
  String get inboundA2aCreateDialogTitle => 'New inbound A2A peer';

  @override
  String inboundA2aUpdatePolicyTitle(String name) {
    return 'Edit policy for \"$name\"';
  }

  @override
  String get inboundA2aNameLabel => 'Peer name';

  @override
  String get inboundA2aNameHelper =>
      'Unique label for the calling A2A agent (up to 120 characters)';

  @override
  String get inboundA2aScopesHeading =>
      'Granted scopes (none selected by default)';

  @override
  String get inboundA2aAllowedSessionsFieldLabel =>
      'Allowed session IDs (optional)';

  @override
  String get inboundA2aAllowedSessionsFieldHelper =>
      'Comma- or newline-separated chat session IDs this peer may target (max 64)';

  @override
  String get inboundA2aAllowedToolsFieldLabel => 'Allowed tools (optional)';

  @override
  String get inboundA2aAllowedToolsFieldHelper =>
      'Comma- or newline-separated server/tool entries (max 64). Remote/recursive servers (integrations, web, webhooks, a2a, team) are refused.';

  @override
  String get inboundA2aAllowedSkillsFieldLabel => 'Allowed skills (optional)';

  @override
  String get inboundA2aAllowedSkillsFieldHelper =>
      'One relative skill ID per line (max 64), e.g. dev/review';

  @override
  String get inboundA2aRateLimitFieldLabel =>
      'Rate limit (requests per minute)';

  @override
  String get inboundA2aRateLimitFieldHelper =>
      'Between 1 and 600 requests per minute (default 30)';

  @override
  String get inboundA2aMaxResponseBytesFieldLabel =>
      'Max response size (bytes)';

  @override
  String get inboundA2aMaxResponseBytesFieldHelper =>
      'Between 1,024 and 16,384 bytes (default 4,096)';

  @override
  String get inboundA2aCreateSubmit => 'Create peer';

  @override
  String get inboundA2aCreatingSubmit => 'Creating…';

  @override
  String get inboundA2aSavePolicySubmit => 'Save policy';

  @override
  String get inboundA2aSavingSubmit => 'Saving…';

  @override
  String get inboundA2aRotatingSubmit => 'Rotating…';

  @override
  String get inboundA2aEditUnknownScopesWarning =>
      'This peer holds unrecognized scopes from a newer backend. Saving changes here will remove them.';

  @override
  String get inboundA2aNameRequiredError => 'Enter a peer name.';

  @override
  String get inboundA2aNameTooLongError =>
      'Peer name must be 120 characters or fewer.';

  @override
  String get inboundA2aAllowedSessionsTooManyError =>
      'At most 64 allowed session IDs may be listed.';

  @override
  String get inboundA2aAllowedSessionIdTooLongError =>
      'Each session ID must be 256 characters or fewer.';

  @override
  String get inboundA2aAllowedSkillsTooManyError =>
      'At most 64 allowed skills may be listed.';

  @override
  String get inboundA2aAllowedSkillInvalidError =>
      'Each skill ID must be a relative path (up to 256 bytes) without leading slash, \'..\', backslash, or control characters.';

  @override
  String get inboundA2aRateLimitInvalidError =>
      'Rate limit must be a whole number between 1 and 600 requests per minute.';

  @override
  String get inboundA2aMaxResponseBytesInvalidError =>
      'Max response size must be a whole number between 1,024 and 16,384 bytes.';

  @override
  String inboundA2aRotateConfirmTitle(String name) {
    return 'Rotate token for \"$name\"?';
  }

  @override
  String get inboundA2aRotateConfirmBody =>
      'Rotating immediately invalidates the previous bearer token and displays a new token once. Update the external A2A peer with the replacement token.';

  @override
  String inboundA2aRevokeConfirmTitle(String name) {
    return 'Revoke \"$name\"?';
  }

  @override
  String get inboundA2aRevokeConfirmBody =>
      'Revoking immediately invalidates this peer\'s bearer token and refuses all future A2A calls. Audit records remain.';

  @override
  String inboundA2aDeleteConfirmTitle(String name) {
    return 'Delete \"$name\"?';
  }

  @override
  String get inboundA2aDeleteConfirmBody =>
      'Deleting permanently removes this inbound A2A peer credential. Audit records remain.';

  @override
  String inboundA2aOneTimeTokenCreatedTitle(String name) {
    return 'Bearer token for \"$name\"';
  }

  @override
  String inboundA2aOneTimeTokenRotatedTitle(String name) {
    return 'New bearer token for \"$name\"';
  }

  @override
  String get inboundA2aOneTimeTokenWarning =>
      'Copy this bearer token now. Turing stores only its SHA-256 digest and can never display it again after you close this dialog.';

  @override
  String get inboundA2aCopyTokenAction => 'Copy token';

  @override
  String get inboundA2aTokenCopiedMessage =>
      'Bearer token copied to clipboard.';

  @override
  String inboundA2aMutationError(String name, String error) {
    return 'Could not update \"$name\": $error';
  }

  @override
  String get channelsSectionTitle =>
      'Channels (Slack, Telegram, WhatsApp & Teams)';

  @override
  String get channelsSectionSubtitle =>
      'Owner-only direct-message bindings over Slack Socket Mode, Telegram Bot API long-polling, or blind-relay webhook ingress for WhatsApp Cloud and Microsoft Teams — zero public ports on Turing. Group chats, channels, and unbound senders are refused before any model run or message storage.';

  @override
  String get channelsRefreshTooltip =>
      'Refresh channel bindings and deliveries';

  @override
  String get channelsLoadErrorTitle => 'Could not load channel bindings';

  @override
  String get channelsCustodyNoticeTitle =>
      'Third-party platform custody — not end-to-end encrypted';

  @override
  String get channelsCustodyNoticeBody =>
      'Slack, Telegram, WhatsApp Business Cloud API (Meta), and Microsoft Teams receive and process direct-message traffic under each platform\'s third-party custody; Turing never claims consumer end-to-end encryption over any third-party messaging platform. Channel turns exclude local_only memory with cross-session recall off by default, and all mutating tool approvals remain strictly in Turing\'s native app.';

  @override
  String get channelsStorageUnconfiguredTitle =>
      'Channel token storage is not configured';

  @override
  String get channelsStorageUnconfiguredFallback =>
      'Set TURING_INTEGRATION_KEY on the backend so write-only channel tokens can be stored sealed.';

  @override
  String get channelsAddBindingAction => 'Bind channel DM';

  @override
  String get channelsEmptyTitle => 'No channel bindings configured';

  @override
  String get channelsEmptyBody =>
      'Bind your exact Slack DM, Telegram private DM, WhatsApp Cloud business number + phone number, or Microsoft Teams 1:1 personal chat to talk to Turing using write-only sealed credentials.';

  @override
  String get channelsPlatformSlack => 'Slack Socket Mode DM';

  @override
  String get channelsPlatformTelegram => 'Telegram long-polling DM';

  @override
  String get channelsPlatformWhatsApp => 'WhatsApp Cloud DM';

  @override
  String get channelsPlatformTeams => 'Microsoft Teams 1:1 DM';

  @override
  String get channelsPlatformUnknown => 'Unknown platform';

  @override
  String get channelsBindingStatusActive => 'Active';

  @override
  String get channelsBindingStatusRevoked => 'Revoked';

  @override
  String get channelsBindingStatusUnknown => 'Unknown';

  @override
  String channelsWorkspaceLabel(String id) {
    return 'Workspace: $id';
  }

  @override
  String channelsOwnerUserLabel(String id) {
    return 'Owner: $id';
  }

  @override
  String channelsDmChannelLabel(String id) {
    return 'DM channel: $id';
  }

  @override
  String channelsTelegramChatLabel(String id) {
    return 'Private chat: $id';
  }

  @override
  String channelsWhatsAppPhoneNumberIdLabel(String id) {
    return 'Phone Number ID: $id';
  }

  @override
  String channelsWhatsAppOwnerPhoneLabel(String id) {
    return 'Owner WhatsApp ID: $id';
  }

  @override
  String channelsTeamsTenantLabel(String id) {
    return 'Entra tenant: $id';
  }

  @override
  String channelsTeamsOwnerAadLabel(String id) {
    return 'Owner AAD ID: $id';
  }

  @override
  String channelsTeamsConversationLabel(String id) {
    return '1:1 conversation: $id';
  }

  @override
  String channelsSessionLabel(String id) {
    return 'Session: $id';
  }

  @override
  String channelsAppTokenHintLabel(String hint) {
    return 'App token: $hint';
  }

  @override
  String channelsBotTokenHintLabel(String hint) {
    return 'Bot token: $hint';
  }

  @override
  String channelsSigningSecretHintLabel(String hint) {
    return 'Signing secret: $hint';
  }

  @override
  String get channelsPointerFallbackEnabledChip => 'Oversize: app pointer';

  @override
  String get channelsPointerFallbackDisabledChip =>
      'Oversize: drop content-free';

  @override
  String get channelsCredentialsUnreadableWarning =>
      'Stored tokens cannot be decrypted with the backend\'s current key. Rotate the tokens or revoke and recreate this binding.';

  @override
  String channelsConsentGrantedAtLabel(String timestamp) {
    return 'Consent granted $timestamp';
  }

  @override
  String channelsRevokedAtLabel(String timestamp) {
    return 'Revoked $timestamp';
  }

  @override
  String get channelsRotateTokensAction => 'Rotate tokens';

  @override
  String get channelsRevokeAction => 'Revoke';

  @override
  String get channelsDeleteAction => 'Delete';

  @override
  String get channelsCancelAction => 'Cancel';

  @override
  String get channelsCreateDialogTitle => 'Bind direct-message channel';

  @override
  String get channelsCreatePlatformLabel => 'Channel platform';

  @override
  String get channelsDisplayNameLabel => 'Binding name';

  @override
  String get channelsDisplayNameHelper =>
      'Human-friendly label (up to 120 characters), e.g. \"Personal Slack DM\"';

  @override
  String get channelsTelegramDisplayNameHelper =>
      'Human-friendly label (up to 120 characters), e.g. \"Personal Telegram DM\"';

  @override
  String get channelsWhatsAppDisplayNameHelper =>
      'Human-friendly label (up to 120 characters), e.g. \"Personal WhatsApp DM\"';

  @override
  String get channelsTeamsDisplayNameHelper =>
      'Human-friendly label (up to 120 characters), e.g. \"Personal Teams DM\"';

  @override
  String get channelsWorkspaceIdLabel => 'Slack workspace ID';

  @override
  String get channelsWorkspaceIdHelper =>
      'Exact Slack team or enterprise ID starting with T or E (e.g. T01234567)';

  @override
  String get channelsWhatsAppPhoneNumberIdInputLabel =>
      'WhatsApp Phone Number ID';

  @override
  String get channelsWhatsAppPhoneNumberIdInputHelper =>
      'Exact Meta WhatsApp Cloud Phone Number ID (5–32 digits from Meta Developer Portal).';

  @override
  String get channelsTeamsTenantIdInputLabel => 'Entra ID tenant UUID';

  @override
  String get channelsTeamsTenantIdInputHelper =>
      'Exact Microsoft Entra ID tenant UUID (xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx). Tenant install alone grants nothing.';

  @override
  String get channelsOwnerUserIdLabel => 'Owner Slack user ID';

  @override
  String get channelsOwnerUserIdHelper =>
      'Exact Slack member ID starting with U or W (e.g. U01234567)';

  @override
  String get channelsTelegramOwnerUserIdLabel => 'Owner Telegram user ID';

  @override
  String get channelsTelegramOwnerUserIdHelper =>
      'Exact positive numeric Telegram user ID (from.id, e.g. 123456789).';

  @override
  String get channelsWhatsAppOwnerWaIdInputLabel =>
      'Owner WhatsApp ID (E.164 digits)';

  @override
  String get channelsWhatsAppOwnerWaIdInputHelper =>
      'Exact owner phone number in E.164 digits without \'+\' (7–15 digits, e.g. 15551234567). Unknown numbers run no model.';

  @override
  String get channelsTeamsOwnerAadInputLabel =>
      'Owner Entra/AAD user object ID';

  @override
  String get channelsTeamsOwnerAadInputHelper =>
      'Exact Microsoft Entra user object ID UUID (from.aadObjectId). Unknown users in the tenant run no model.';

  @override
  String get channelsDmChannelIdLabel => 'Direct-message channel ID';

  @override
  String get channelsDmChannelIdHelper =>
      'Exact 1:1 DM channel ID starting with D (e.g. D01234567). Group channels are refused.';

  @override
  String get channelsTelegramDmChannelIdLabel => 'Private DM chat ID';

  @override
  String get channelsTelegramDmChannelIdHelper =>
      'Exact positive numeric private chat ID (chat.id) matching your owner Telegram user ID. Group chats and channels are refused.';

  @override
  String get channelsTeamsConversationIdInputLabel =>
      'Teams 1:1 personal conversation ID';

  @override
  String get channelsTeamsConversationIdInputHelper =>
      'Exact 1:1 personal conversation ID (e.g. a:1…). Team channels (@thread.tacv2) and group chats (@thread.v2) are refused.';

  @override
  String get channelsSessionIdLabel => 'Chat session ID (optional)';

  @override
  String get channelsSessionIdHelper =>
      'Leave empty to create a dedicated chat session with minimal-context defaults';

  @override
  String get channelsAppTokenLabel => 'Socket Mode app token (xapp-…)';

  @override
  String get channelsAppTokenHelper =>
      'Write-only Slack app-level token starting with xapp-. Sealed on the backend and never shown again. Requires TURING_SLACK_SOCKET_MODE_ENABLED=true on the backend to connect.';

  @override
  String get channelsBotTokenLabel => 'Slack bot token (xoxb-…)';

  @override
  String get channelsBotTokenHelper =>
      'Write-only Slack bot token starting with xoxb-. Sealed on the backend and never shown again.';

  @override
  String get channelsTelegramBotTokenLabel => 'Telegram Bot API token';

  @override
  String get channelsTelegramBotTokenHelper =>
      'Write-only token from BotFather in <bot_id>:<secret> format. Sealed on the backend and never shown again. Only one active poller per bot is allowed; requires TURING_TELEGRAM_POLLING_ENABLED=true on the backend to poll.';

  @override
  String get channelsWhatsAppAccessTokenLabel =>
      'WhatsApp Cloud API access token';

  @override
  String get channelsWhatsAppAccessTokenHelper =>
      'Write-only Meta Cloud API access token (20+ chars). Sealed on the backend and never shown again. Requires TURING_WHATSAPP_ENABLED=true and a paired blind webhook ingress (CHN-RELAY-001).';

  @override
  String get channelsWhatsAppAppSecretLabel => 'Meta App Secret (required)';

  @override
  String get channelsWhatsAppAppSecretHelper =>
      'Write-only Meta App Secret used to verify X-Hub-Signature-256 on every inbound WhatsApp webhook inside Turing. Sealed on the backend and never shown again.';

  @override
  String get channelsTeamsAppIdLabel => 'Bot Entra App/Client ID (UUID)';

  @override
  String get channelsTeamsAppIdHelper =>
      'Write-only Microsoft Entra Application/Client ID UUID for the Teams bot. Sealed on the backend and used for single-tenant Entra OAuth and Bot Framework JWT audience checks.';

  @override
  String get channelsTeamsClientSecretLabel => 'Entra client secret';

  @override
  String get channelsTeamsClientSecretHelper =>
      'Write-only Microsoft Entra client secret for single-tenant OAuth token acquisition. Sealed on the backend and never shown again. Requires TURING_TEAMS_ENABLED=true and a paired blind webhook ingress.';

  @override
  String get channelsSigningSecretLabel => 'Signing secret (optional)';

  @override
  String get channelsSigningSecretHelper =>
      'Optional write-only Slack signing secret. Sealed on the backend and never shown again.';

  @override
  String get channelsPointerFallbackCheckboxTitle =>
      'Send a short pointer to the Turing app when replies exceed Slack size limits';

  @override
  String get channelsTelegramPointerFallbackCheckboxTitle =>
      'Send a short pointer to the Turing app when replies exceed Telegram size limits';

  @override
  String get channelsWhatsAppPointerFallbackCheckboxTitle =>
      'Send a short pointer to the Turing app when replies exceed WhatsApp size limits';

  @override
  String get channelsTeamsPointerFallbackCheckboxTitle =>
      'Send a short pointer to the Turing app when replies exceed Microsoft Teams size limits';

  @override
  String get channelsPointerFallbackCheckboxSubtitle =>
      'When unchecked, oversize deliverables are refused and recorded as content-free drops (never silently truncated or split).';

  @override
  String get channelsConsentCheckboxTitle =>
      'I acknowledge Slack holds DM traffic under third-party platform custody (Turing does not claim end-to-end encryption over Slack), group chats are refused, and all tokens are write-only.';

  @override
  String get channelsTelegramConsentCheckboxTitle =>
      'I acknowledge Telegram Bot API holds DM traffic under Telegram\'s third-party platform custody (Bot API DMs are not end-to-end encrypted; Turing does not claim end-to-end encryption over Telegram), group chats and channels are refused, only one active binding per bot is allowed, and the bot token is write-only.';

  @override
  String get channelsWhatsAppConsentCheckboxTitle =>
      'I acknowledge WhatsApp Business Cloud API traffic is processed by Meta under Meta\'s third-party custody (Turing does NOT claim consumer end-to-end encryption to Turing), outbound free-form replies are subject to Meta\'s 24-hour customer service window, unknown numbers run no model, and revoking in Turing does not erase messages already retained by WhatsApp/Meta.';

  @override
  String get channelsTeamsConsentCheckboxTitle =>
      'I acknowledge Microsoft Teams traffic is processed by Microsoft 365 / Bot Framework under Microsoft\'s custody (Turing does not claim end-to-end encryption over Teams), tenant installation alone grants no access, channels/group chats and unknown users run no model, and revoking in Turing does not remove the Entra app registration or messages retained in Microsoft 365.';

  @override
  String get channelsCreateSubmit => 'Create binding';

  @override
  String get channelsCreatingSubmit => 'Binding…';

  @override
  String channelsRotateDialogTitle(String name) {
    return 'Rotate tokens for \"$name\"';
  }

  @override
  String channelsRotateTelegramDialogTitle(String name) {
    return 'Rotate bot token for \"$name\"';
  }

  @override
  String get channelsRotateDialogHelper =>
      'Enter one or more replacement secrets. Leave any field empty to keep its existing sealed token. All values are write-only and never shown again.';

  @override
  String get channelsRotateTelegramDialogHelper =>
      'Enter a replacement Telegram Bot API token (<bot_id>:<secret>). The value is write-only, sealed on the backend, and never shown again.';

  @override
  String get channelsRotateAppTokenLabel => 'New app token (xapp-…, optional)';

  @override
  String get channelsRotateBotTokenLabel => 'New bot token (xoxb-…, optional)';

  @override
  String get channelsRotateTelegramBotTokenLabel =>
      'New Telegram bot token (<bot_id>:<secret>)';

  @override
  String get channelsRotateSigningSecretLabel =>
      'New signing secret (optional)';

  @override
  String get channelsRotateWhatsAppAccessTokenLabel =>
      'New WhatsApp Cloud API access token (optional)';

  @override
  String get channelsRotateWhatsAppAppSecretLabel =>
      'New Meta App Secret (optional)';

  @override
  String get channelsRotateTeamsAppIdLabel =>
      'New Bot Entra App/Client ID UUID (optional)';

  @override
  String get channelsRotateTeamsClientSecretLabel =>
      'New Entra client secret (optional)';

  @override
  String get channelsRotateSubmit => 'Save tokens';

  @override
  String get channelsRotatingSubmit => 'Saving…';

  @override
  String get channelsDisplayNameInvalidError =>
      'Binding name must be 1–120 characters.';

  @override
  String get channelsWorkspaceIdInvalidError =>
      'Workspace ID must be a Slack ID starting with T or E followed by letters or digits.';

  @override
  String get channelsOwnerUserIdInvalidError =>
      'Owner user ID must be a Slack ID starting with U or W followed by letters or digits.';

  @override
  String get channelsTelegramOwnerUserIdInvalidError =>
      'Owner user ID must be a positive numeric Telegram user ID.';

  @override
  String get channelsWhatsAppPhoneNumberIdInvalidError =>
      'Phone Number ID must be 5–32 digits from Meta WhatsApp Cloud.';

  @override
  String get channelsWhatsAppOwnerWaIdInvalidError =>
      'Owner WhatsApp ID must be 7–15 E.164 digits without \'+\'.';

  @override
  String get channelsWhatsAppAccessTokenInvalidError =>
      'WhatsApp Cloud API access token must be 20–4096 characters with no spaces or control characters.';

  @override
  String get channelsWhatsAppAppSecretInvalidError =>
      'Meta App Secret must be 16–512 characters with no spaces or control characters.';

  @override
  String get channelsTeamsTenantIdInvalidError =>
      'Entra tenant ID must be a canonical UUID (xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx).';

  @override
  String get channelsTeamsOwnerAadInvalidError =>
      'Owner AAD user object ID must be a canonical UUID.';

  @override
  String get channelsTeamsConversationIdInvalidError =>
      'Only Teams 1:1 personal conversation IDs are supported; team channels (@thread.tacv2) and group chats (@thread.v2) are refused.';

  @override
  String get channelsTeamsAppIdInvalidError =>
      'Bot Entra App/Client ID must be a canonical UUID.';

  @override
  String get channelsTeamsClientSecretInvalidError =>
      'Entra client secret must be 8–4096 characters with no spaces or control characters.';

  @override
  String get channelsDmChannelIdInvalidError =>
      'Only direct-message channel IDs starting with D are supported; group chats are refused.';

  @override
  String get channelsTelegramDmChannelIdInvalidError =>
      'Only positive numeric Telegram private chat IDs are supported; group chats and channels are refused.';

  @override
  String get channelsTelegramIdMismatchError =>
      'For Telegram private direct messages, owner user ID and private DM chat ID must match.';

  @override
  String get channelsAppTokenInvalidError =>
      'App token must start with xapp- and contain no spaces or control characters.';

  @override
  String get channelsBotTokenInvalidError =>
      'Bot token must start with xoxb- and contain no spaces or control characters.';

  @override
  String get channelsTelegramBotTokenInvalidError =>
      'Bot token must match Telegram Bot API format (<bot_id>:<secret>) with a 20–256 character secret.';

  @override
  String get channelsSigningSecretInvalidError =>
      'Signing secret is too long or contains forbidden characters.';

  @override
  String get channelsRotateRequiresTokenError =>
      'Enter at least one token or signing secret to rotate.';

  @override
  String get channelsRotateTelegramRequiresTokenError =>
      'Enter a replacement Telegram bot token to rotate.';

  @override
  String channelsRevokeConfirmTitle(String name) {
    return 'Revoke \"$name\"?';
  }

  @override
  String get channelsRevokeConfirmBody =>
      'Revoking immediately destroys the sealed Slack tokens and stops Socket Mode ingestion and delivery for this binding. Revoking here does not delete the app or tokens inside Slack.';

  @override
  String get channelsRevokeConfirmBodyTelegram =>
      'Revoking immediately destroys the sealed Telegram bot token and stops long-polling ingestion and delivery for this binding. Revoking here does not revoke the bot token in BotFather.';

  @override
  String get channelsRevokeConfirmBodyWhatsApp =>
      'Revoking immediately destroys the sealed WhatsApp Cloud API access token and Meta App Secret and stops ingestion and delivery for this binding. Revoking here does not revoke the token in Meta Business Manager or erase messages already retained by WhatsApp/Meta.';

  @override
  String get channelsRevokeConfirmBodyTeams =>
      'Revoking immediately destroys the sealed Entra credentials and stops Microsoft Teams ingestion and delivery for this binding. Revoking here does not remove the bot app or client secret in Microsoft Entra / Teams admin.';

  @override
  String get channelsRevokeConfirmBodyGeneric =>
      'Revoking immediately destroys the sealed tokens and stops channel ingestion and delivery for this binding.';

  @override
  String channelsDeleteConfirmTitle(String name) {
    return 'Delete \"$name\"?';
  }

  @override
  String get channelsDeleteConfirmBody =>
      'Deleting permanently removes this binding record, its sealed tokens, and its delivery ledger rows. Audit records remain.';

  @override
  String channelsMutationError(String name, String error) {
    return 'Could not update \"$name\": $error';
  }

  @override
  String get channelsDeliveriesHeading => 'Outbound delivery ledger';

  @override
  String get channelsDeliveriesFilterAll => 'All bindings';

  @override
  String get channelsDeliveriesLoadErrorTitle =>
      'Could not load channel deliveries';

  @override
  String get channelsDeliveriesEmptyBody =>
      'No outbound channel deliveries recorded yet.';

  @override
  String get channelsDeliveryStatusQueued => 'Queued';

  @override
  String get channelsDeliveryStatusInFlight => 'In flight';

  @override
  String get channelsDeliveryStatusSent => 'Sent';

  @override
  String get channelsDeliveryStatusDeferred => 'Deferred';

  @override
  String get channelsDeliveryStatusDropped => 'Dropped';

  @override
  String get channelsDeliveryStatusGone => 'Gone';

  @override
  String get channelsDeliveryStatusUncertain => 'Uncertain';

  @override
  String get channelsDeliveryStatusExpired => 'Expired';

  @override
  String get channelsDeliveryStatusUnknown => 'Unknown';

  @override
  String get channelsDeliveryReasonTurnReply => 'Turn reply';

  @override
  String get channelsDeliveryReasonUsableResult => 'Usable result';

  @override
  String get channelsDeliveryReasonActionableObligation =>
      'Actionable obligation';

  @override
  String get channelsDeliveryReasonDueReminder => 'Due reminder';

  @override
  String get channelsDeliveryReasonRequestedStatus => 'Requested status';

  @override
  String get channelsDeliveryReasonUnknown => 'Unknown reason';

  @override
  String get channelsDeliveryPointerOnlyChip => 'App pointer';

  @override
  String channelsDeliveryBindingLabel(String binding) {
    return 'Binding: $binding';
  }

  @override
  String channelsDeliveryMetaLine(
    int sequence,
    int generation,
    int attempts,
    int maxAttempts,
  ) {
    return 'Seq #$sequence · Gen $generation · $attempts/$maxAttempts attempts';
  }

  @override
  String get channelsDeliveryContentFreeNote =>
      'Content-free ledger entry (no message text retained).';

  @override
  String get channelsDeliveryUncertainWarning =>
      'Outcome could not be confirmed after an interrupted send. Turing never silently replays uncertain deliveries.';

  @override
  String channelsDeliveryTerminalReasonLabel(String code) {
    return 'Reason: $code';
  }

  @override
  String channelsDeliveryPlatformMsgLabel(String id) {
    return 'Slack message ID: $id';
  }

  @override
  String channelsDeliveryTelegramMsgLabel(String id) {
    return 'Telegram message ID: $id';
  }

  @override
  String channelsDeliveryWhatsAppMsgLabel(String id) {
    return 'WhatsApp message ID: $id';
  }

  @override
  String channelsDeliveryTeamsMsgLabel(String id) {
    return 'Teams activity ID: $id';
  }

  @override
  String channelsDeliveryGenericMsgLabel(String id) {
    return 'Platform message ID: $id';
  }

  @override
  String channelsDeliveryLastAttemptLabel(String timestamp) {
    return 'Last attempt $timestamp';
  }

  @override
  String channelsDeliveryNextAttemptLabel(String timestamp) {
    return 'Next attempt $timestamp';
  }

  @override
  String channelsDeliveryCreatedAtLabel(String timestamp) {
    return 'Queued $timestamp';
  }

  @override
  String inboundMcpClientIdLabel(String clientId) {
    return 'Client ID: $clientId';
  }

  @override
  String get inboundMcpClientIdFieldHeading => 'OAuth client ID';

  @override
  String get inboundMcpCopyClientIdAction => 'Copy client ID';

  @override
  String get inboundMcpClientIdCopiedMessage =>
      'Client ID copied to clipboard.';

  @override
  String get inboundMcpOneTimeOAuthClientTokenWarning =>
      'Configure your external OAuth host with this client ID. The static bearer token below also grants direct access and cannot be rotated for OAuth clients — revoking the client is the only way to invalidate it. Copy anything you need now; Turing never shows the bearer token again.';

  @override
  String inboundMcpOAuthUnrequestedScopesWarning(String scopes) {
    return 'You selected scopes this host did not request: $scopes. Only grant capabilities the host actually needs.';
  }

  @override
  String inboundMcpOAuthReplaceScopesWarning(String scopes) {
    return 'Approving replaces this client\'s existing scopes and will remove: $scopes.';
  }

  @override
  String inboundMcpOAuthRevokeSubscriptionsWarning(int count) {
    String _temp0 = intl.Intl.pluralLogic(
      count,
      locale: localeName,
      other:
          'Approving without host egress and Subscribe to MCP Events will immediately revoke $count active MCP Events subscriptions.',
      one: 'Approving without host egress and Subscribe to MCP Events will immediately revoke 1 active MCP Events subscription.',
    );
    return '$_temp0';
  }

  @override
  String get channelsDeliveriesStatusFilterAll => 'All statuses';

  @override
  String channelsDeliveriesTruncatedNote(int limit) {
    return 'Showing the most recent $limit deliveries.';
  }

  @override
  String get memoryActivityHeading => 'Memory activity';

  @override
  String get memoryActivitySubtitle =>
      'Content-free trace of why memory was retrieved, injected, suppressed, or changed. Private prose is never logged here.';

  @override
  String get memoryActivityEmpty => 'No memory activity recorded yet.';

  @override
  String get memoryActivityFilterLabel => 'Filter activity';

  @override
  String get memoryActivityFilterAll => 'All events';

  @override
  String get memoryActivityRefreshAction => 'Refresh';

  @override
  String get memoryActivityLoadMoreAction => 'Load more';

  @override
  String get memoryNoteWhyUsedAction => 'Why used?';

  @override
  String get memoryNoteWhyUsedDialogTitle => 'Why was this belief used?';

  @override
  String get memoryNoteWhyUsedEmpty =>
      'No activity recorded for this belief yet.';

  @override
  String get memoryTraceEventUnspecified => 'Activity';

  @override
  String get memoryTraceEventRetrieved => 'Retrieved';

  @override
  String get memoryTraceEventInjected => 'Injected';

  @override
  String get memoryTraceEventSuppressed => 'Suppressed';

  @override
  String get memoryTraceEventExtracted => 'Extracted';

  @override
  String get memoryTraceEventPromoted => 'Promoted';

  @override
  String get memoryTraceEventRejected => 'Rejected';

  @override
  String get memoryTraceEventSuperseded => 'Superseded';

  @override
  String get memoryTraceEventReverted => 'Reverted';

  @override
  String get memoryTraceEventDeleted => 'Deleted';

  @override
  String get memoryTraceSourceUnspecified => 'Memory';

  @override
  String get memoryTraceSourcePinned => 'Pinned';

  @override
  String get memoryTraceSourceLexical => 'Lexical';

  @override
  String get memoryTraceSourceCjk => 'CJK';

  @override
  String get memoryTraceSourceSemantic => 'Semantic';

  @override
  String get memoryTraceSourceToolEvidence => 'External tool evidence';

  @override
  String get memoryTraceSourceVault => 'Vault';

  @override
  String get memoryTraceScoreHigh => 'High match';

  @override
  String get memoryTraceScoreMedium => 'Medium match';

  @override
  String get memoryTraceScoreLow => 'Low match';

  @override
  String get memoryTraceScorePinned => 'Pinned';

  @override
  String get memoryTraceScoreUnspecified => '';

  @override
  String get memoryTraceReasonPinnedPersona =>
      'Pinned persona included in run prompt';

  @override
  String get memoryTraceReasonPinnedProfile =>
      'Pinned profile included in run prompt';

  @override
  String get memoryTraceReasonMemorySearch =>
      'Matched belief during memory.search';

  @override
  String get memoryTraceReasonMemoryRead => 'Belief read via memory.read';

  @override
  String get memoryTraceReasonConversationRecall =>
      'Matched earlier conversation during recall';

  @override
  String get memoryTraceReasonToolEvidenceRecall =>
      'Matched attributed external tool evidence during recall';

  @override
  String get memoryTraceReasonSessionSummary =>
      'Earlier conversation summary injected for trimmed history';

  @override
  String get memoryTraceReasonSessionSummaryOmitted =>
      'Earlier conversation summary omitted because the model context budget was full';

  @override
  String get memoryTraceReasonMemoryDisabled =>
      'Suppressed because memory is turned off globally';

  @override
  String get memoryTraceReasonTierDisabled =>
      'Suppressed because this memory tier is turned off';

  @override
  String get memoryTraceReasonSessionControlOff =>
      'Suppressed by this conversation\'s memory settings';

  @override
  String get memoryTraceReasonTurnControlOff =>
      'Suppressed by this turn\'s memory controls';

  @override
  String get memoryTraceReasonSensitivityLocalOnly =>
      'Suppressed because local-only sensitivity excludes this destination';

  @override
  String get memoryTraceReasonSensitivityRemoteOk =>
      'Suppressed because remote-ok sensitivity excludes this destination';

  @override
  String get memoryTraceReasonSensitivityBlocked =>
      'Suppressed by destination sensitivity policy';

  @override
  String get memoryTraceReasonRemoteEgressExcluded =>
      'Suppressed because external tool evidence is excluded from remote egress';

  @override
  String get memoryTraceReasonContextBudgetOmitted =>
      'Omitted because the model context budget was full';

  @override
  String get memoryTraceReasonWithdrawn =>
      'Suppressed because supporting evidence was withdrawn';

  @override
  String get memoryTraceReasonSuperseded =>
      'Suppressed because a newer belief superseded it';

  @override
  String get memoryTraceReasonContentUnreadable =>
      'Suppressed because the vault document could not be read';

  @override
  String get memoryTraceReasonAutoExtract =>
      'Proposed locally from your message after the run';

  @override
  String get memoryTraceReasonMemoryRemember =>
      'Proposed via memory.remember during chat';

  @override
  String get memoryTraceReasonUserPromoted =>
      'Promoted to an active belief by you';

  @override
  String get memoryTraceReasonProfileApplied =>
      'Applied to your profile by you';

  @override
  String get memoryTraceReasonUserRejected => 'Rejected from your inbox by you';

  @override
  String get memoryTraceReasonUserSuperseded =>
      'Updated with a new belief revision';

  @override
  String get memoryTraceReasonSupersededByNewer =>
      'Marked superseded by another belief';

  @override
  String get memoryTraceReasonUserReverted => 'Reverted to an earlier revision';

  @override
  String get memoryTraceReasonUserDeleted =>
      'Deleted from your vault and search index';

  @override
  String get memoryTraceReasonExpiredAutoExtract =>
      'Expired unreviewed auto-extracted draft removed';

  @override
  String get memoryTraceReasonUnknown => 'Recorded memory lifecycle decision';

  @override
  String memoryTraceMetaTier(String value) {
    return 'Tier: $value';
  }

  @override
  String memoryTraceMetaDestination(String value) {
    return 'Destination: $value';
  }

  @override
  String memoryTraceMetaNote(String id) {
    return 'Belief: $id';
  }

  @override
  String memoryTraceMetaCandidate(String id) {
    return 'Proposal: $id';
  }

  @override
  String memoryTraceMetaRevision(String id) {
    return 'Revision: $id';
  }

  @override
  String memoryTraceMetaEvidence(String id) {
    return 'Evidence: $id';
  }

  @override
  String memoryTraceMetaRun(String id) {
    return 'Run: $id';
  }

  @override
  String memoryTraceMetaSession(String id) {
    return 'Session: $id';
  }

  @override
  String get memoryTraceTierPersona => 'Persona';

  @override
  String get memoryTraceTierProfile => 'Profile';

  @override
  String get memoryTraceTierBelief => 'Belief';

  @override
  String get memoryTraceTierRecall => 'Recall';

  @override
  String get memoryTraceTierToolEvidence => 'Tool evidence';

  @override
  String get memoryTraceDestLocal => 'Local';

  @override
  String get memoryTraceDestRemoteModel => 'Remote model';

  @override
  String get memoryTraceDestChannel => 'Channel';

  @override
  String get memoryTraceDestMcpExport => 'MCP export';

  @override
  String get memoryTraceDestA2a => 'A2A';

  @override
  String elicitationCardTitle(String tool) {
    return 'Input requested by $tool';
  }

  @override
  String elicitationRoundBadge(int round, int maxRounds) {
    return 'Round $round of $maxRounds';
  }

  @override
  String get elicitationDisclosureHeading => 'Destination disclosure';

  @override
  String elicitationDisclosureDestination(String server, String host) {
    return 'Answers will leave this machine and be sent to MCP server $server ($host).';
  }

  @override
  String elicitationDisclosureAcknowledge(String server, String host) {
    return 'I understand my form answers will be sent to $server at $host.';
  }

  @override
  String get elicitationSubmitAction => 'Submit answers';

  @override
  String get elicitationSubmittingAction => 'Submitting…';

  @override
  String get elicitationDeclineAction => 'Decline';

  @override
  String get elicitationDecliningAction => 'Declining…';

  @override
  String get elicitationFieldRequired => 'This field is required.';

  @override
  String get elicitationFieldInvalidInteger => 'Enter a valid whole number.';

  @override
  String get elicitationFieldInvalidNumber => 'Enter a valid number.';

  @override
  String elicitationFieldBelowMinimum(String min) {
    return 'Value must be at least $min.';
  }

  @override
  String elicitationFieldAboveMaximum(String max) {
    return 'Value must be at most $max.';
  }

  @override
  String elicitationFieldTooShort(int min) {
    return 'Enter at least $min characters.';
  }

  @override
  String elicitationFieldTooLong(int max) {
    return 'Enter at most $max characters.';
  }

  @override
  String elicitationFieldMinItems(int min) {
    return 'Select at least $min option(s).';
  }

  @override
  String elicitationFieldMaxItems(int max) {
    return 'Select at most $max option(s).';
  }

  @override
  String get elicitationFieldInvalidEmail => 'Enter a valid email address.';

  @override
  String get elicitationFieldInvalidUri =>
      'Enter a valid URI (including scheme, e.g. https://...).';

  @override
  String get elicitationFieldInvalidDate => 'Enter a valid date (YYYY-MM-DD).';

  @override
  String get elicitationFieldInvalidDateTime =>
      'Enter a valid ISO date-time (e.g. 2026-12-31T12:00:00Z).';

  @override
  String elicitationExpiresAt(String timestamp) {
    return 'Expires: $timestamp';
  }

  @override
  String get elicitationSubmitGenericError =>
      'Could not submit your form answers. Try again.';

  @override
  String get elicitationDeclineGenericError =>
      'Could not decline this input request. Try again.';

  @override
  String get elicitationRemoteOpWaitingBadge => 'Waiting for input';

  @override
  String get elicitationRemoteOpWaitingUrlBadge => 'Waiting for browser step';

  @override
  String get elicitationNeedsYouHeadline => 'Input requested by MCP tool';

  @override
  String get elicitationNeedsYouDetail =>
      'A safe MCP tool is waiting for your input or external browser step.';

  @override
  String get elicitationLoadError => 'This input request could not be loaded.';

  @override
  String elicitationUrlCardTitle(String tool) {
    return 'External browser step requested by $tool';
  }

  @override
  String get elicitationUrlWarningHeading =>
      'External link — verify destination before opening';

  @override
  String elicitationUrlWarningDetail(String server, String host) {
    return 'MCP server $server ($host) wants you to open an external HTTPS link. Turing will never open links automatically. Only open this link if you trust the verified destination host below.';
  }

  @override
  String get elicitationUrlVerifiedHostLabel => 'Verified destination host';

  @override
  String get elicitationUrlAddressLabel => 'HTTPS URL';

  @override
  String get elicitationUrlOpenInBrowserAction => 'Open in browser';

  @override
  String get elicitationUrlCopyAction => 'Copy URL';

  @override
  String get elicitationUrlCopiedNotice => 'URL copied to clipboard.';

  @override
  String get elicitationUrlOpenFailedError =>
      'Could not launch your browser automatically. Copy the URL above and open it manually.';

  @override
  String elicitationUrlAcknowledge(String targetHost, String server) {
    return 'I verified destination host $targetHost and want to confirm completion to $server.';
  }

  @override
  String get elicitationUrlConfirmAction => 'I completed this — continue';

  @override
  String get elicitationUrlConfirmingAction => 'Confirming…';

  @override
  String get elicitationUrlSubmitGenericError =>
      'Could not confirm external browser completion. Try again.';

  @override
  String get voiceButtonLocalInputLabel =>
      'Record voice note (tap or hold to talk)';

  @override
  String get voiceButtonRecordingLabel => 'Stop voice recording';

  @override
  String get voiceButtonBusyLabel => 'Stop local voice';

  @override
  String get voiceButtonUnconfiguredLabel => 'Local voice not configured';

  @override
  String get voiceNotConfiguredDetail => 'Local voice is not configured.';

  @override
  String get voiceRequestingPermission => 'Checking microphone permission…';

  @override
  String get voiceRecordingLabel => 'Recording locally';

  @override
  String voiceRecordingTimer(String elapsed, String max) {
    return '$elapsed / $max';
  }

  @override
  String voiceRecordingSize(String recorded, String max) {
    return '$recorded / $max';
  }

  @override
  String get voiceCancelAction => 'Cancel';

  @override
  String get voiceStopAndTranscribeAction => 'Stop & transcribe';

  @override
  String get voiceImportAudioFallbackAction => 'Import audio file';

  @override
  String get voiceStopAction => 'Stop voice';

  @override
  String get voiceTranscribingLabel => 'Transcribing audio locally…';

  @override
  String voiceTranscribingAttachmentLabel(String name) {
    return 'Transcribing $name locally…';
  }

  @override
  String voiceTranscribedReviewBanner(int durationMs) {
    return 'Transcribed locally ($durationMs ms) — review before sending.';
  }

  @override
  String voiceTranscribedCappedReviewBanner(String capReason, int durationMs) {
    return 'Recording reached the $capReason limit. Transcribed locally ($durationMs ms) — review before sending.';
  }

  @override
  String get voiceCapReasonDuration => 'maximum duration';

  @override
  String get voiceCapReasonSize => '2 MB audio size';

  @override
  String get voiceNoSpeechDetected => 'No speech detected in audio clip.';

  @override
  String voiceTranscriptionFailed(String error) {
    return 'Local transcription failed: $error';
  }

  @override
  String get voicePermissionDeniedMessage =>
      'Microphone permission was denied. Grant access in system settings to record live audio, or import an audio file instead.';

  @override
  String get voicePermissionPermanentlyDeniedMessage =>
      'Microphone access is blocked in system settings. Enable microphone permission for Turing to record live audio, or import an audio file instead.';

  @override
  String get voiceCaptureUnavailableMessage =>
      'Live microphone capture is unavailable on this device. You can still import a local audio clip for transcription.';

  @override
  String voiceCaptureOversizedMessage(String limit) {
    return 'Recording exceeded the $limit attachment limit and was discarded.';
  }

  @override
  String get voiceCaptureEmptyMessage =>
      'No audio was captured. Try speaking while recording.';

  @override
  String voiceCaptureFailedMessage(String error) {
    return 'Could not record audio: $error';
  }

  @override
  String get voiceOperationStopped => 'Voice operation stopped.';

  @override
  String get voiceSynthesizingLabel => 'Synthesizing speech locally…';

  @override
  String get voicePlayingLabel => 'Playing local speech';

  @override
  String voicePlayingElapsedLabel(String elapsed) {
    return 'Playing local speech ($elapsed)';
  }

  @override
  String voicePlayedLocallyLabel(String size) {
    return 'Speech played locally ($size)';
  }

  @override
  String voicePlaybackUnavailableLabel(String size) {
    return 'Speech synthesized locally ($size; local audio playback unavailable)';
  }

  @override
  String voiceSpeechFailedLabel(String error) {
    return 'Local speech failed: $error';
  }

  @override
  String get voiceReadAloudTooltip => 'Read aloud';

  @override
  String get voiceStopReadingTooltip => 'Stop reading';

  @override
  String get voiceHoldHint => 'Hold or tap mic to speak locally';

  @override
  String get xtoolRunSandboxTestsButton => 'Run sandbox tests';

  @override
  String xtoolRevisionsButton(int count) {
    return 'Revisions ($count)';
  }

  @override
  String xtoolTestPassBadge(int passed, int total) {
    return 'Tests passed ($passed/$total)';
  }

  @override
  String xtoolTestFailBadge(int failed, int total) {
    return 'Tests failed ($failed/$total)';
  }

  @override
  String xtoolTestDialogTitle(String name) {
    return 'Run sandbox tests: $name';
  }

  @override
  String get xtoolTestDialogSubtitle =>
      'Executes bounded fixture inputs in the configured sandbox before approval without consuming approvals. Output is redacted and bound to this exact SHA-256.';

  @override
  String xtoolRevisionsDialogTitle(String name) {
    return 'Revisions: $name';
  }

  @override
  String get xtoolRevisionsEmpty =>
      'No approved revisions recorded yet. Approve a revision to snapshot it for rollback.';

  @override
  String get xtoolRollbackButton => 'Roll back';

  @override
  String xtoolRollbackConfirmTitle(String name, int revisionNumber) {
    return 'Roll back $name to revision #$revisionNumber?';
  }

  @override
  String xtoolRollbackConfirmBody(int revisionNumber, String shortHash) {
    return 'Restores the approved source and settings from revision #$revisionNumber ($shortHash) with execution disabled by default and clears prior test passes.';
  }

  @override
  String get xtoolSandboxContainerChip =>
      'Isolated container · read-only root · no network';

  @override
  String get xtoolSandboxSubprocessChip =>
      'Same-UID subprocess · ephemeral 0700 workspace';

  @override
  String get egressDialogAgentHarnessHeading => 'Agent provider (harness):';

  @override
  String get egressDialogAgentHarnessDefaultModel => 'host profile default';

  @override
  String egressDialogAgentHarnessProfileLine(
    String vendor,
    String profileId,
    String transport,
  ) {
    return '$vendor · profile $profileId · $transport';
  }

  @override
  String get egressDialogAgentHarnessGovernanceTuringMcpOnly =>
      'Governance: Turing MCP only — Turing governs tool permissions.';

  @override
  String get egressDialogAgentHarnessGovernanceElevatedTitle =>
      'Elevated authority: Harness-managed (disclosed)';

  @override
  String get egressDialogAgentHarnessGovernanceElevatedDetail =>
      'This external agent harness may invoke its own built-in tools outside Turing\'s per-call approval gate. Tool schemas, arguments, and results may leave your machine.';

  @override
  String egressDialogAgentHarnessGovernanceUnknownTitle(String mode) {
    return 'Unrecognised governance mode: $mode';
  }

  @override
  String get egressDialogAgentHarnessGovernanceUnknownDetail =>
      'This harness governance mode is not recognised by this app version; treat tool execution authority as elevated.';

  @override
  String get egressDialogAgentHarnessMcpBridgeEnabled =>
      'Turing MCP bridge: Enabled — Turing MCP tool schemas, arguments, and results may be shared with this harness.';

  @override
  String get egressDialogAgentHarnessMcpBridgeDisabled =>
      'Turing MCP bridge: Disabled';

  @override
  String get egressDialogAgentHarnessEphemeral =>
      'Session persistence: Ephemeral per-turn — no persistent vendor harness session.';

  @override
  String get egressDialogAgentHarnessPersistentTitle =>
      'Vendor session state may persist outside Turing';

  @override
  String get egressDialogAgentHarnessPersistentDetail =>
      'Ephemeral session mode is off. The vendor harness may retain conversation state outside Turing\'s DeleteSession withdrawal lifecycle.';
}
