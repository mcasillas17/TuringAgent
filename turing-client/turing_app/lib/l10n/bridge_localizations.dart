import '../models/channel.dart';
import '../models/inbound_a2a.dart';
import '../models/inbound_mcp.dart';
import '../models/tool_descriptor.dart';
import '../models/webhook.dart';
import 'generated/app_localizations.dart';

String localizedInboundMcpScopeLabel(
  AppLocalizations l10n,
  InboundMcpScope scope,
) {
  switch (scope) {
    case InboundMcpScope.memoryRead:
      return l10n.inboundMcpScopeMemoryRead;
    case InboundMcpScope.memoryPropose:
      return l10n.inboundMcpScopeMemoryPropose;
    case InboundMcpScope.tasksSubmit:
      return l10n.inboundMcpScopeTasksSubmit;
    case InboundMcpScope.tasksRead:
      return l10n.inboundMcpScopeTasksRead;
    case InboundMcpScope.eventsSubscribe:
      return l10n.inboundMcpScopeEventsSubscribe;
    case InboundMcpScope.teamRead:
      return l10n.inboundMcpScopeTeamRead;
    case InboundMcpScope.teamDelegate:
      return l10n.inboundMcpScopeTeamDelegate;
    case InboundMcpScope.memoryTracesRead:
      return l10n.inboundMcpScopeMemoryTracesRead;
    case InboundMcpScope.unknown:
      return l10n.inboundMcpScopeUnknown;
  }
}

String localizedInboundMcpScopeHint(
  AppLocalizations l10n,
  InboundMcpScope scope,
) {
  switch (scope) {
    case InboundMcpScope.memoryRead:
      return l10n.inboundMcpScopeMemoryReadHint;
    case InboundMcpScope.memoryPropose:
      return l10n.inboundMcpScopeMemoryProposeHint;
    case InboundMcpScope.tasksSubmit:
      return l10n.inboundMcpScopeTasksSubmitHint;
    case InboundMcpScope.tasksRead:
      return l10n.inboundMcpScopeTasksReadHint;
    case InboundMcpScope.eventsSubscribe:
      return l10n.inboundMcpScopeEventsSubscribeHint;
    case InboundMcpScope.teamRead:
      return l10n.inboundMcpScopeTeamReadHint;
    case InboundMcpScope.teamDelegate:
      return l10n.inboundMcpScopeTeamDelegateHint;
    case InboundMcpScope.memoryTracesRead:
      return l10n.inboundMcpScopeMemoryTracesReadHint;
    case InboundMcpScope.unknown:
      return l10n.inboundMcpScopeUnknown;
  }
}

String localizedInboundMcpClientStatusLabel(
  AppLocalizations l10n,
  InboundMcpClientStatus status,
) {
  switch (status) {
    case InboundMcpClientStatus.active:
      return l10n.inboundMcpStatusActive;
    case InboundMcpClientStatus.revoked:
      return l10n.inboundMcpStatusRevoked;
    case InboundMcpClientStatus.unknown:
      return l10n.inboundMcpStatusUnknown;
  }
}

String localizedInboundMcpSubscriptionStatusLabel(
  AppLocalizations l10n,
  InboundMcpSubscriptionStatus status,
) {
  switch (status) {
    case InboundMcpSubscriptionStatus.active:
      return l10n.inboundMcpStatusActive;
    case InboundMcpSubscriptionStatus.revoked:
      return l10n.inboundMcpStatusRevoked;
    case InboundMcpSubscriptionStatus.unknown:
      return l10n.inboundMcpStatusUnknown;
  }
}

String localizedWebhookAuthModeLabel(
  AppLocalizations l10n,
  WebhookAuthMode mode,
) {
  switch (mode) {
    case WebhookAuthMode.bearer:
      return l10n.webhooksAuthBearer;
    case WebhookAuthMode.standardWebhooksHmac:
      return l10n.webhooksAuthStandardWebhooksHmac;
    case WebhookAuthMode.unknown:
      return l10n.webhooksAuthUnknown;
  }
}

String localizedWebhookStatusLabel(
  AppLocalizations l10n,
  WebhookStatus status,
) {
  switch (status) {
    case WebhookStatus.active:
      return l10n.webhooksStatusActive;
    case WebhookStatus.revoked:
      return l10n.webhooksStatusRevoked;
    case WebhookStatus.unknown:
      return l10n.webhooksStatusUnknown;
  }
}

String localizedWebhookToolPolicyLabel(
  AppLocalizations l10n,
  ToolPolicy policy,
) {
  switch (policy) {
    case ToolPolicy.safe:
      return l10n.webhooksPolicySafe;
    case ToolPolicy.approvalRequired:
      return l10n.webhooksPolicyApprovalRequired;
    case ToolPolicy.disabled:
      return l10n.webhooksPolicyDisabled;
    case ToolPolicy.unspecified:
      return l10n.webhooksStatusUnknown;
  }
}

String localizedInboundMcpHostProfileLabel(
  AppLocalizations l10n,
  String profile,
) {
  switch (profile.trim().toLowerCase()) {
    case 'openai_dots':
    case 'openai-dots':
      return l10n.inboundMcpHostPresetOpenAiDots;
    case 'claude_duet':
    case 'claude-duet':
      return l10n.inboundMcpHostPresetClaudeDuet;
    case 'grok_bot':
    case 'grok-bot':
      return l10n.inboundMcpHostPresetGrokBot;
    case 'gemini_spark':
    case 'gemini-spark':
      return l10n.inboundMcpHostPresetGeminiSpark;
    default:
      return profile;
  }
}

String localizedInboundMcpAuthModeLabel(
  AppLocalizations l10n,
  InboundMcpAuthMode mode,
) {
  switch (mode) {
    case InboundMcpAuthMode.bearer:
      return l10n.inboundMcpAuthBearer;
    case InboundMcpAuthMode.oauthPublic:
      return l10n.inboundMcpAuthOAuthPublic;
    case InboundMcpAuthMode.oauthConfidential:
      return l10n.inboundMcpAuthOAuthConfidential;
    case InboundMcpAuthMode.unknown:
      return l10n.inboundMcpAuthUnknown;
  }
}

String localizedInboundMcpOAuthRequestStatusLabel(
  AppLocalizations l10n,
  InboundMcpOAuthRequestStatus status,
) {
  switch (status) {
    case InboundMcpOAuthRequestStatus.pending:
      return l10n.inboundMcpOAuthStatusPending;
    case InboundMcpOAuthRequestStatus.approved:
      return l10n.inboundMcpOAuthStatusApproved;
    case InboundMcpOAuthRequestStatus.denied:
      return l10n.inboundMcpOAuthStatusDenied;
    case InboundMcpOAuthRequestStatus.expired:
      return l10n.inboundMcpOAuthStatusExpired;
    case InboundMcpOAuthRequestStatus.unknown:
      return l10n.inboundMcpOAuthStatusUnknown;
  }
}

String localizedInboundA2aScopeLabel(
  AppLocalizations l10n,
  InboundA2aScope scope,
) {
  switch (scope) {
    case InboundA2aScope.cardRead:
      return l10n.inboundA2aScopeCardRead;
    case InboundA2aScope.tasksSubmit:
      return l10n.inboundA2aScopeTasksSubmit;
    case InboundA2aScope.tasksRead:
      return l10n.inboundA2aScopeTasksRead;
    case InboundA2aScope.tasksCancel:
      return l10n.inboundA2aScopeTasksCancel;
    case InboundA2aScope.unknown:
      return l10n.inboundA2aScopeUnknown;
  }
}

String localizedInboundA2aScopeHint(
  AppLocalizations l10n,
  InboundA2aScope scope,
) {
  switch (scope) {
    case InboundA2aScope.cardRead:
      return l10n.inboundA2aScopeCardReadHint;
    case InboundA2aScope.tasksSubmit:
      return l10n.inboundA2aScopeTasksSubmitHint;
    case InboundA2aScope.tasksRead:
      return l10n.inboundA2aScopeTasksReadHint;
    case InboundA2aScope.tasksCancel:
      return l10n.inboundA2aScopeTasksCancelHint;
    case InboundA2aScope.unknown:
      return l10n.inboundA2aScopeUnknown;
  }
}

String localizedInboundA2aPeerStatusLabel(
  AppLocalizations l10n,
  InboundA2aPeerStatus status,
) {
  switch (status) {
    case InboundA2aPeerStatus.active:
      return l10n.inboundA2aStatusActive;
    case InboundA2aPeerStatus.revoked:
      return l10n.inboundA2aStatusRevoked;
    case InboundA2aPeerStatus.unknown:
      return l10n.inboundA2aStatusUnknown;
  }
}

String localizedChannelPlatformLabel(
  AppLocalizations l10n,
  ChannelPlatform platform,
) {
  switch (platform) {
    case ChannelPlatform.slack:
      return l10n.channelsPlatformSlack;
    case ChannelPlatform.telegram:
      return l10n.channelsPlatformTelegram;
    case ChannelPlatform.whatsapp:
      return l10n.channelsPlatformWhatsApp;
    case ChannelPlatform.teams:
      return l10n.channelsPlatformTeams;
    case ChannelPlatform.unknown:
      return l10n.channelsPlatformUnknown;
  }
}

String localizedChannelBindingStatusLabel(
  AppLocalizations l10n,
  ChannelBindingStatus status,
) {
  switch (status) {
    case ChannelBindingStatus.active:
      return l10n.channelsBindingStatusActive;
    case ChannelBindingStatus.revoked:
      return l10n.channelsBindingStatusRevoked;
    case ChannelBindingStatus.unknown:
      return l10n.channelsBindingStatusUnknown;
  }
}

String localizedChannelDeliveryStatusLabel(
  AppLocalizations l10n,
  ChannelDeliveryStatus status,
) {
  switch (status) {
    case ChannelDeliveryStatus.queued:
      return l10n.channelsDeliveryStatusQueued;
    case ChannelDeliveryStatus.inFlight:
      return l10n.channelsDeliveryStatusInFlight;
    case ChannelDeliveryStatus.sent:
      return l10n.channelsDeliveryStatusSent;
    case ChannelDeliveryStatus.deferred:
      return l10n.channelsDeliveryStatusDeferred;
    case ChannelDeliveryStatus.dropped:
      return l10n.channelsDeliveryStatusDropped;
    case ChannelDeliveryStatus.gone:
      return l10n.channelsDeliveryStatusGone;
    case ChannelDeliveryStatus.uncertain:
      return l10n.channelsDeliveryStatusUncertain;
    case ChannelDeliveryStatus.expired:
      return l10n.channelsDeliveryStatusExpired;
    case ChannelDeliveryStatus.unknown:
      return l10n.channelsDeliveryStatusUnknown;
  }
}

String localizedChannelDeliveryReasonLabel(
  AppLocalizations l10n,
  ChannelDeliveryReason reason,
) {
  switch (reason) {
    case ChannelDeliveryReason.turnReply:
      return l10n.channelsDeliveryReasonTurnReply;
    case ChannelDeliveryReason.usableResult:
      return l10n.channelsDeliveryReasonUsableResult;
    case ChannelDeliveryReason.actionableObligation:
      return l10n.channelsDeliveryReasonActionableObligation;
    case ChannelDeliveryReason.dueReminder:
      return l10n.channelsDeliveryReasonDueReminder;
    case ChannelDeliveryReason.requestedStatus:
      return l10n.channelsDeliveryReasonRequestedStatus;
    case ChannelDeliveryReason.unknown:
      return l10n.channelsDeliveryReasonUnknown;
  }
}
