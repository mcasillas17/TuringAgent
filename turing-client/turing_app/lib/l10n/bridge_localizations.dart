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
