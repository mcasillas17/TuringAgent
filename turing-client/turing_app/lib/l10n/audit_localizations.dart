import '../models/audit.dart';
import 'generated/app_localizations.dart';

/// Exhaustive copy helpers for audit enums so a state added to the wire never
/// falls through to a blank or misleading label.
String localizedAuditPayloadStateLabel(
  AppLocalizations l10n,
  AuditPayloadState state, {
  required bool hasDisclosedFields,
}) {
  switch (state) {
    case AuditPayloadState.unspecified:
      return l10n.auditPayloadStateUnspecifiedLabel;
    case AuditPayloadState.absent:
      return l10n.auditPayloadStateAbsentLabel;
    case AuditPayloadState.present:
      return hasDisclosedFields
          ? l10n.auditPayloadStatePresentLabel
          : l10n.auditPayloadStatePresentMetadataOnlyLabel;
    case AuditPayloadState.scrubbed:
      return l10n.auditPayloadStateScrubbedLabel;
  }
}

String localizedAuditPayloadStateDetail(
  AppLocalizations l10n,
  AuditPayloadState state,
) {
  switch (state) {
    case AuditPayloadState.unspecified:
      return l10n.auditPayloadStateUnspecifiedDetail;
    case AuditPayloadState.absent:
      return l10n.auditPayloadStateAbsentDetail;
    case AuditPayloadState.present:
      return l10n.auditPayloadStatePresentMetadataOnlyDetail;
    case AuditPayloadState.scrubbed:
      return l10n.auditPayloadStateScrubbedDetail;
  }
}

String localizedAuditOrderLabel(AppLocalizations l10n, AuditOrder order) {
  switch (order) {
    case AuditOrder.descending:
      return l10n.auditOrderNewest;
    case AuditOrder.ascending:
      return l10n.auditOrderOldest;
  }
}

/// Clean localized display label for known orchestrator audit actor types.
/// Unknown or future actor types fall back to the exact wire string so no
/// entry ever renders blank.
String localizedAuditActorLabel(AppLocalizations l10n, String actorType) {
  switch (actorType) {
    case 'client':
      return l10n.auditActorClient;
    case 'device':
      return l10n.auditActorDevice;
    case 'runtime':
      return l10n.auditActorRuntime;
    case 'automation':
      return l10n.auditActorAutomation;
    case 'mcp':
      return l10n.auditActorMcp;
    case 'channel-gateway':
      return l10n.auditActorChannelGateway;
    case 'system':
      return l10n.auditActorSystem;
    case 'approval-consumer':
      return l10n.auditActorApprovalConsumer;
    case 'internal-unknown':
      return l10n.auditActorInternalUnknown;
    default:
      return actorType.isEmpty ? l10n.auditValueUnavailable : actorType;
  }
}

/// Whether [action] belongs to the external agent harness lifecycle or
/// per-session harness routing audit family.
bool isAgentHarnessAuditAction(String action) =>
    action.startsWith('agent_harness.') ||
    action.startsWith('session.agent_harness.');

/// Localized category label for an audit action family, or null for unknown
/// future actions.
String? localizedAuditActionFamilyLabel(
  AppLocalizations l10n,
  String action, {
  String? serverName,
}) {
  if (action.startsWith('inbound_mcp.oauth.')) {
    return l10n.auditActionFamilyInboundMcpOAuth;
  }
  if (action.startsWith('inbound_mcp.')) {
    return l10n.auditActionFamilyInboundMcp;
  }
  if (action.startsWith('inbound_a2a.')) {
    return l10n.auditActionFamilyInboundA2a;
  }
  if (action.startsWith('blind_relay.')) {
    return l10n.auditActionFamilyBlindRelay;
  }
  if (action.startsWith('channel.')) {
    return l10n.auditActionFamilyChannel;
  }
  if (action.startsWith('webhook.')) {
    return l10n.auditActionFamilyWebhook;
  }
  if (action.startsWith('a2a.peer.') || action.startsWith('a2a.')) {
    return l10n.auditActionFamilyA2a;
  }
  if (action.startsWith('memory.sensitivity.') ||
      action == 'memory.session_settings.changed') {
    return l10n.auditActionFamilyMemorySensitivity;
  }
  if (action.startsWith('memory.')) {
    return l10n.auditActionFamilyMemory;
  }
  if (action.startsWith('message.')) {
    return l10n.auditActionFamilyMessage;
  }
  if (action.startsWith('tool.call.') && serverName == 'web') {
    return l10n.auditActionFamilyWeb;
  }
  if (action.startsWith('tool.call.') && serverName == 'team') {
    return l10n.auditActionFamilyTeam;
  }
  if (action.startsWith('team.')) {
    return l10n.auditActionFamilyTeam;
  }
  if (action.startsWith('skill.')) {
    return l10n.auditActionFamilySkill;
  }
  if (action.startsWith('server.settings.')) {
    return l10n.auditActionFamilyServerSettings;
  }
  if (action.startsWith('mcp.elicitation.')) {
    return l10n.auditActionFamilyMcpElicitation;
  }
  if (action.startsWith('mcp.operation.')) {
    return l10n.auditActionFamilyMcpOperation;
  }
  if (action.startsWith('mcp.server.oauth_')) {
    return l10n.auditActionFamilyMcpOAuth;
  }
  if (action.startsWith('mcp.server.headers_')) {
    return l10n.auditActionFamilyMcpHeaders;
  }
  if (action.startsWith('mcp.')) {
    return l10n.auditActionFamilyMcp;
  }
  if (action.startsWith('watch.')) {
    return l10n.auditActionFamilyWatch;
  }
  if (action.startsWith('device.')) {
    return l10n.auditActionFamilyDevice;
  }
  if (action.startsWith('approval.')) {
    return l10n.auditActionFamilyApproval;
  }
  if (action.startsWith('tool.call.')) {
    return l10n.auditActionFamilyToolCall;
  }
  if (action == 'egress.consent.recorded') {
    return l10n.auditActionFamilyEgress;
  }
  if (action.startsWith('automation.') ||
      action == 'unattended.quiet.changed') {
    return l10n.auditActionFamilyAutomation;
  }
  if (action.startsWith('integration.') || action.startsWith('connector.')) {
    return l10n.auditActionFamilyIntegration;
  }
  if (action.startsWith('xtool.')) {
    return l10n.auditActionFamilyXTool;
  }
  if (action.startsWith('retention.')) {
    return l10n.auditActionFamilyRetention;
  }
  if (action.startsWith('database.')) {
    return l10n.auditActionFamilyDatabaseSecurity;
  }
  if (action.startsWith('voice.')) {
    return l10n.auditActionFamilyVoice;
  }
  if (action.startsWith('attachment.')) {
    return l10n.auditActionFamilyAttachment;
  }
  if (action.startsWith('reminder.')) {
    return l10n.auditActionFamilyReminder;
  }
  if (action.startsWith('local_import.')) {
    return l10n.auditActionFamilyLocalImport;
  }
  if (isAgentHarnessAuditAction(action)) {
    return l10n.auditActionFamilyAgentHarness;
  }
  if (action.startsWith('session.local_engine.')) {
    return l10n.auditActionFamilyLocalEngine;
  }
  if (action.startsWith('session.summary.')) {
    return l10n.auditActionFamilySessionSummary;
  }
  if (action.startsWith('session.')) {
    return l10n.auditActionFamilySession;
  }
  if (action == 'auth.failed') {
    return l10n.auditActionFamilyAuth;
  }
  if (action.startsWith('run.')) {
    return l10n.auditActionFamilyRun;
  }
  return null;
}

/// Clean localized human-readable label for known audit actions, or
/// null when the canonical wire action name itself is the primary label.
String? localizedAuditActionLabel(AppLocalizations l10n, String action) {
  switch (action) {
    case 'inbound_mcp.client.created':
      return l10n.auditActionInboundMcpClientCreated;
    case 'inbound_mcp.client.scopes_updated':
      return l10n.auditActionInboundMcpClientScopesUpdated;
    case 'inbound_mcp.client.token_rotated':
      return l10n.auditActionInboundMcpClientTokenRotated;
    case 'inbound_mcp.client.revoked':
      return l10n.auditActionInboundMcpClientRevoked;
    case 'inbound_mcp.client.deleted':
      return l10n.auditActionInboundMcpClientDeleted;
    case 'inbound_mcp.client.egress_policy_updated':
      return l10n.auditActionInboundMcpClientEgressPolicyUpdated;
    case 'inbound_mcp.auth.failed':
      return l10n.auditActionInboundMcpAuthFailed;
    case 'inbound_mcp.origin.rejected':
      return l10n.auditActionInboundMcpOriginRejected;
    case 'inbound_mcp.tool.called':
      return l10n.auditActionInboundMcpToolCalled;
    case 'inbound_mcp.tool.denied':
      return l10n.auditActionInboundMcpToolDenied;
    case 'inbound_mcp.task.read':
      return l10n.auditActionInboundMcpTaskRead;
    case 'inbound_mcp.task.denied':
      return l10n.auditActionInboundMcpTaskDenied;
    case 'inbound_mcp.task.cancelled':
      return l10n.auditActionInboundMcpTaskCancelled;
    case 'inbound_mcp.oauth.dcr_rejected':
      return l10n.auditActionInboundMcpOAuthDcrRejected;
    case 'inbound_mcp.oauth.client_registered':
      return l10n.auditActionInboundMcpOAuthClientRegistered;
    case 'inbound_mcp.oauth.authorize_rate_limited':
      return l10n.auditActionInboundMcpOAuthAuthorizeRateLimited;
    case 'inbound_mcp.oauth.authorize_requested':
      return l10n.auditActionInboundMcpOAuthAuthorizeRequested;
    case 'inbound_mcp.oauth.authorize_approved':
      return l10n.auditActionInboundMcpOAuthAuthorizeApproved;
    case 'inbound_mcp.oauth.authorize_denied':
      return l10n.auditActionInboundMcpOAuthAuthorizeDenied;
    case 'inbound_mcp.oauth.token_rejected':
      return l10n.auditActionInboundMcpOAuthTokenRejected;
    case 'inbound_mcp.oauth.token_issued':
      return l10n.auditActionInboundMcpOAuthTokenIssued;
    case 'inbound_mcp.oauth.token_refreshed':
      return l10n.auditActionInboundMcpOAuthTokenRefreshed;
    case 'inbound_mcp.oauth.refresh_reuse_detected':
      return l10n.auditActionInboundMcpOAuthRefreshReuseDetected;
    case 'inbound_mcp.oauth.token_revoked':
      return l10n.auditActionInboundMcpOAuthTokenRevoked;
    case 'inbound_mcp.subscription.created':
      return l10n.auditActionInboundMcpSubscriptionCreated;
    case 'inbound_mcp.subscription.revoked':
      return l10n.auditActionInboundMcpSubscriptionRevoked;
    case 'inbound_mcp.event.delivered':
      return l10n.auditActionInboundMcpEventDelivered;
    case 'inbound_mcp.event.delivery_failed':
      return l10n.auditActionInboundMcpEventDeliveryFailed;
    case 'inbound_a2a.peer.created':
      return l10n.auditActionInboundA2aPeerCreated;
    case 'inbound_a2a.peer.policy_updated':
      return l10n.auditActionInboundA2aPeerPolicyUpdated;
    case 'inbound_a2a.peer.token_rotated':
      return l10n.auditActionInboundA2aPeerTokenRotated;
    case 'inbound_a2a.peer.revoked':
      return l10n.auditActionInboundA2aPeerRevoked;
    case 'inbound_a2a.peer.deleted':
      return l10n.auditActionInboundA2aPeerDeleted;
    case 'inbound_a2a.origin.rejected':
      return l10n.auditActionInboundA2aOriginRejected;
    case 'inbound_a2a.auth.failed':
      return l10n.auditActionInboundA2aAuthFailed;
    case 'inbound_a2a.rate_limited':
      return l10n.auditActionInboundA2aRateLimited;
    case 'inbound_a2a.denied':
      return l10n.auditActionInboundA2aDenied;
    case 'inbound_a2a.card.read':
      return l10n.auditActionInboundA2aCardRead;
    case 'inbound_a2a.task.submitted':
      return l10n.auditActionInboundA2aTaskSubmitted;
    case 'inbound_a2a.task.read':
      return l10n.auditActionInboundA2aTaskRead;
    case 'inbound_a2a.task.cancelled':
      return l10n.auditActionInboundA2aTaskCancelled;
    case 'channel.binding.created':
      return l10n.auditActionChannelBindingCreated;
    case 'channel.binding.tokens_rotated':
      return l10n.auditActionChannelBindingTokensRotated;
    case 'channel.binding.revoked':
      return l10n.auditActionChannelBindingRevoked;
    case 'channel.binding.deleted':
      return l10n.auditActionChannelBindingDeleted;
    case 'channel.inbound.accepted':
      return l10n.auditActionChannelInboundAccepted;
    case 'channel.inbound.rejected':
      return l10n.auditActionChannelInboundRejected;
    case 'channel.delivery.sent':
      return l10n.auditActionChannelDeliverySent;
    case 'channel.delivery.dropped':
      return l10n.auditActionChannelDeliveryDropped;
    case 'channel.delivery.gone':
      return l10n.auditActionChannelDeliveryGone;
    case 'channel.delivery.uncertain':
      return l10n.auditActionChannelDeliveryUncertain;
    case 'webhook.created':
      return l10n.auditActionWebhookCreated;
    case 'webhook.revoked':
      return l10n.auditActionWebhookRevoked;
    case 'webhook.deleted':
      return l10n.auditActionWebhookDeleted;
    case 'webhook.triggered':
      return l10n.auditActionWebhookTriggered;
    case 'a2a.peer.registered':
      return l10n.auditActionA2aPeerRegistered;
    case 'a2a.peer.enabled':
      return l10n.auditActionA2aPeerEnabled;
    case 'a2a.peer.disabled':
      return l10n.auditActionA2aPeerDisabled;
    case 'a2a.peer.card_refreshed':
      return l10n.auditActionA2aPeerCardRefreshed;
    case 'a2a.peer.credential_rotated':
      return l10n.auditActionA2aPeerCredentialRotated;
    case 'a2a.peer.credential_cleared':
      return l10n.auditActionA2aPeerCredentialCleared;
    case 'a2a.peer.deleted':
      return l10n.auditActionA2aPeerDeleted;
    case 'memory.sensitivity.changed':
      return l10n.auditActionMemorySensitivityChanged;
    case 'memory.sensitivity.override_set':
      return l10n.auditActionMemorySensitivityOverrideSet;
    case 'memory.sensitivity.override_revoked':
      return l10n.auditActionMemorySensitivityOverrideRevoked;
    case 'memory.sensitivity.override_used':
      return l10n.auditActionMemorySensitivityOverrideUsed;
    case 'memory.session_settings.changed':
      return l10n.auditActionMemorySessionSettingsChanged;
    case 'memory.candidate.extracted':
      return l10n.auditActionMemoryCandidateExtracted;
    case 'memory.candidate.expired':
      return l10n.auditActionMemoryCandidateExpired;
    case 'memory.auto_extract.changed':
      return l10n.auditActionMemoryAutoExtractChanged;
    case 'memory.note.superseded':
      return l10n.auditActionMemoryNoteSuperseded;
    case 'memory.note.reverted':
      return l10n.auditActionMemoryNoteReverted;
    case 'memory.note.deleted':
      return l10n.auditActionMemoryNoteDeleted;
    case 'message.deleted':
      return l10n.auditActionMessageDeleted;
    case 'mcp.operation.started':
      return l10n.auditActionMcpOperationStarted;
    case 'mcp.operation.updated':
      return l10n.auditActionMcpOperationUpdated;
    case 'mcp.operation.cancel_requested':
      return l10n.auditActionMcpOperationCancelRequested;
    case 'mcp.operation.finished':
      return l10n.auditActionMcpOperationFinished;
    case 'mcp.elicitation.requested':
      return l10n.auditActionMcpElicitationRequested;
    case 'mcp.elicitation.submitted':
      return l10n.auditActionMcpElicitationSubmitted;
    case 'mcp.elicitation.declined':
      return l10n.auditActionMcpElicitationDeclined;
    case 'mcp.elicitation.refused':
      return l10n.auditActionMcpElicitationRefused;
    case 'watch.created':
      return l10n.auditActionWatchCreated;
    case 'watch.updated':
      return l10n.auditActionWatchUpdated;
    case 'watch.enabled':
      return l10n.auditActionWatchEnabled;
    case 'watch.disabled':
      return l10n.auditActionWatchDisabled;
    case 'watch.mode.changed':
      return l10n.auditActionWatchModeChanged;
    case 'watch.auto.enabled':
      return l10n.auditActionWatchAutoEnabled;
    case 'watch.resumed':
      return l10n.auditActionWatchResumed;
    case 'watch.deleted':
      return l10n.auditActionWatchDeleted;
    case 'watch.suspended':
      return l10n.auditActionWatchSuspended;
    case 'watch.proposal.accepted':
      return l10n.auditActionWatchProposalAccepted;
    case 'watch.proposal.dismissed':
      return l10n.auditActionWatchProposalDismissed;
    case 'watch.thread.rewatched':
      return l10n.auditActionWatchThreadRewatched;
    case 'watch.thread.detached':
      return l10n.auditActionWatchThreadDetached;
    case 'watch.thread.session_full':
      return l10n.auditActionWatchThreadSessionFull;
    case 'team.delegate':
      return l10n.auditActionTeamDelegate;
    case 'team.ask':
      return l10n.auditActionTeamAsk;
    case 'team.handoff.completed':
      return l10n.auditActionTeamHandoffCompleted;
    case 'team.handoff.failed':
      return l10n.auditActionTeamHandoffFailed;
    case 'team.profile.saved':
      return l10n.auditActionTeamProfileSaved;
    case 'skill.import.staged':
      return l10n.auditActionSkillImportStaged;
    case 'skill.import.installed':
      return l10n.auditActionSkillImportInstalled;
    case 'skill.import.discarded':
      return l10n.auditActionSkillImportDiscarded;
    case 'skill.import.rolled_back':
      return l10n.auditActionSkillImportRolledBack;
    case 'skill.document.saved':
      return l10n.auditActionSkillDocumentSaved;
    case 'server.settings.updated':
      return l10n.auditActionServerSettingsUpdated;
    case 'mcp.server.headers_updated':
      return l10n.auditActionMcpServerHeadersUpdated;
    case 'mcp.server.headers_cleared':
      return l10n.auditActionMcpServerHeadersCleared;
    case 'mcp.server.oauth_updated':
      return l10n.auditActionMcpServerOAuthUpdated;
    case 'mcp.server.oauth_cleared':
      return l10n.auditActionMcpServerOAuthCleared;
    case 'device.paired':
      return l10n.auditActionDevicePaired;
    case 'device.token.issued':
      return l10n.auditActionDeviceTokenIssued;
    case 'device.revoked':
      return l10n.auditActionDeviceRevoked;
    case 'blind_relay.connected':
      return l10n.auditActionBlindRelayConnected;
    case 'blind_relay.outage':
      return l10n.auditActionBlindRelayOutage;
    case 'blind_relay.envelope.rejected':
      return l10n.auditActionBlindRelayEnvelopeRejected;
    case 'blind_relay.peer.revoked':
      return l10n.auditActionBlindRelayPeerRevoked;
    case 'session.summary.saved':
      return l10n.auditActionSessionSummarySaved;
    case 'session.summary.invalidated':
      return l10n.auditActionSessionSummaryInvalidated;
    case 'xtool.candidate.created':
      return l10n.auditActionXToolCandidateCreated;
    case 'xtool.candidate.proposed':
      return l10n.auditActionXToolCandidateProposed;
    case 'xtool.candidate.updated':
      return l10n.auditActionXToolCandidateUpdated;
    case 'xtool.candidate.approved':
      return l10n.auditActionXToolCandidateApproved;
    case 'xtool.candidate.rejected':
      return l10n.auditActionXToolCandidateRejected;
    case 'xtool.candidate.enabled':
      return l10n.auditActionXToolCandidateEnabled;
    case 'xtool.candidate.disabled':
      return l10n.auditActionXToolCandidateDisabled;
    case 'xtool.candidate.deleted':
      return l10n.auditActionXToolCandidateDeleted;
    case 'xtool.candidate.tested':
      return l10n.auditActionXToolCandidateTested;
    case 'xtool.candidate.rolled_back':
      return l10n.auditActionXToolCandidateRolledBack;
    case 'xtool.executed':
      return l10n.auditActionXToolExecuted;
    case 'skill.catalog.staged':
      return l10n.auditActionSkillCatalogStaged;
    case 'skill.proposal.created':
      return l10n.auditActionSkillProposalCreated;
    case 'skill.proposal.accepted':
      return l10n.auditActionSkillProposalAccepted;
    case 'skill.proposal.rejected':
      return l10n.auditActionSkillProposalRejected;
    case 'skill.proposal.rolled_back':
      return l10n.auditActionSkillProposalRolledBack;
    case 'mcp.catalog.imported':
      return l10n.auditActionMcpCatalogImported;
    case 'retention.sweep.completed':
      return l10n.auditActionRetentionSweepCompleted;
    case 'database.encryption.migrated':
      return l10n.auditActionDatabaseEncryptionMigrated;
    case 'database.encryption.rolled_back':
      return l10n.auditActionDatabaseEncryptionRolledBack;
    case 'database.key.rotated':
      return l10n.auditActionDatabaseKeyRotated;
    case 'database.legacy_skill_recovery.dropped':
      return l10n.auditActionDatabaseLegacySkillRecoveryDropped;
    case 'database.key_loss.recovered':
      return l10n.auditActionDatabaseKeyLossRecovered;
    case 'database.retired':
      return l10n.auditActionDatabaseRetired;
    case 'database.backup.created':
      return l10n.auditActionDatabaseBackupCreated;
    case 'database.predecessor.destroyed':
      return l10n.auditActionDatabasePredecessorDestroyed;
    case 'automation.blocked.database_locked':
      return l10n.auditActionAutomationBlockedDatabaseLocked;
    case 'voice.transcribed':
      return l10n.auditActionVoiceTranscribed;
    case 'voice.synthesized':
      return l10n.auditActionVoiceSynthesized;
    case 'attachment.uploaded':
      return l10n.auditActionAttachmentUploaded;
    case 'attachment.deleted':
      return l10n.auditActionAttachmentDeleted;
    case 'attachment.expired':
      return l10n.auditActionAttachmentExpired;
    case 'attachment.cleanup.failed':
      return l10n.auditActionAttachmentCleanupFailed;
    case 'reminder.created':
      return l10n.auditActionReminderCreated;
    case 'reminder.updated':
      return l10n.auditActionReminderUpdated;
    case 'reminder.snoozed':
      return l10n.auditActionReminderSnoozed;
    case 'reminder.completed':
      return l10n.auditActionReminderCompleted;
    case 'reminder.cancelled':
      return l10n.auditActionReminderCancelled;
    case 'reminder.deleted':
      return l10n.auditActionReminderDeleted;
    case 'integration.oauth_client.registered':
      return l10n.auditActionIntegrationOAuthClientRegistered;
    case 'integration.oauth_client.revoked':
      return l10n.auditActionIntegrationOAuthClientRevoked;
    case 'integration.oauth_client.deleted':
      return l10n.auditActionIntegrationOAuthClientDeleted;
    case 'integration.oauth.auth_started':
      return l10n.auditActionIntegrationOAuthAuthStarted;
    case 'integration.oauth.authorized':
      return l10n.auditActionIntegrationOAuthAuthorized;
    case 'integration.credential.rotated':
      return l10n.auditActionIntegrationCredentialRotated;
    case 'connector.source_deleted':
      return l10n.auditActionConnectorSourceDeleted;
    case 'local_import.committed':
      return l10n.auditActionLocalImportCommitted;
    case 'local_import.item_promoted':
      return l10n.auditActionLocalImportItemPromoted;
    case 'local_import.rolled_back':
      return l10n.auditActionLocalImportRolledBack;
    case 'agent_harness.created':
      return l10n.auditActionAgentHarnessCreated;
    case 'agent_harness.updated':
      return l10n.auditActionAgentHarnessUpdated;
    case 'agent_harness.deleted':
      return l10n.auditActionAgentHarnessDeleted;
    case 'session.agent_harness.set':
      return l10n.auditActionSessionAgentHarnessSet;
    case 'session.agent_harness.cleared':
      return l10n.auditActionSessionAgentHarnessCleared;
    case 'session.local_engine.set':
      return l10n.auditActionSessionLocalEngineSet;
    case 'session.local_engine.cleared':
      return l10n.auditActionSessionLocalEngineCleared;
    default:
      return null;
  }
}
