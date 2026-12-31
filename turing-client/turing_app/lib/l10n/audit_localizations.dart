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

/// Localized category label for an audit action family, or null for unknown
/// future actions.
String? localizedAuditActionFamilyLabel(
  AppLocalizations l10n,
  String action, {
  String? serverName,
}) {
  if (action.startsWith('inbound_mcp.')) {
    return l10n.auditActionFamilyInboundMcp;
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
  if (action.startsWith('tool.call.') && serverName == 'web') {
    return l10n.auditActionFamilyWeb;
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
  if (action.startsWith('integration.')) {
    return l10n.auditActionFamilyIntegration;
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

/// Clean localized human-readable label for known Wave 1 audit actions, or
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
    case 'inbound_mcp.auth.failed':
      return l10n.auditActionInboundMcpAuthFailed;
    case 'inbound_mcp.origin.rejected':
      return l10n.auditActionInboundMcpOriginRejected;
    case 'inbound_mcp.tool.called':
      return l10n.auditActionInboundMcpToolCalled;
    case 'inbound_mcp.tool.denied':
      return l10n.auditActionInboundMcpToolDenied;
    case 'inbound_mcp.subscription.created':
      return l10n.auditActionInboundMcpSubscriptionCreated;
    case 'inbound_mcp.subscription.revoked':
      return l10n.auditActionInboundMcpSubscriptionRevoked;
    case 'inbound_mcp.event.delivered':
      return l10n.auditActionInboundMcpEventDelivered;
    case 'inbound_mcp.event.delivery_failed':
      return l10n.auditActionInboundMcpEventDeliveryFailed;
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
    default:
      return null;
  }
}
