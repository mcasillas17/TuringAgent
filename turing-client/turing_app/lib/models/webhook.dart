/// Governed outbound HTTPS webhook targets (for example Grok Bot routines and
/// Standard Webhooks receivers).
///
/// No type in this file carries a raw credential: secrets are write-only,
/// sealed at rest on the backend, and never returned over any RPC.
library;

enum WebhookAuthMode {
  bearer,
  standardWebhooksHmac,

  /// An auth mode sent by a newer backend that this build does not recognize.
  unknown;

  static const List<WebhookAuthMode> selectable = [
    bearer,
    standardWebhooksHmac,
  ];
}

enum WebhookStatus { active, revoked, unknown }

/// Metadata for a registered remote outbound webhook target.
class OutboundWebhook {
  OutboundWebhook({
    required this.webhookId,
    required this.name,
    this.displayName = '',
    required this.endpoint,
    this.endpointHost = '',
    this.authMode = WebhookAuthMode.unknown,
    this.credentialHint = '',
    this.status = WebhookStatus.unknown,
    List<String> grantedScopes = const [],
    this.consentGrantedAt,
    this.revokedAt,
    this.createdAt,
    this.updatedAt,
    this.credentialUnreadable = false,
  }) : grantedScopes = List.unmodifiable(grantedScopes);

  final String webhookId;
  final String name;
  final String displayName;
  final String endpoint;
  final String endpointHost;
  final WebhookAuthMode authMode;
  final String credentialHint;
  final WebhookStatus status;
  final List<String> grantedScopes;
  final DateTime? consentGrantedAt;
  final DateTime? revokedAt;
  final DateTime? createdAt;
  final DateTime? updatedAt;
  final bool credentialUnreadable;

  String get label => displayName.isEmpty ? name : displayName;
  bool get isActive => status == WebhookStatus.active;
  bool get isRevoked => status == WebhookStatus.revoked;
}

/// Registered outbound webhooks together with whether the backend has a key
/// configured to seal credentials.
class OutboundWebhooksCatalog {
  OutboundWebhooksCatalog({
    required List<OutboundWebhook> webhooks,
    required this.credentialStorageConfigured,
    this.storageUnconfiguredReason = '',
  }) : webhooks = List.unmodifiable(webhooks);

  final List<OutboundWebhook> webhooks;
  final bool credentialStorageConfigured;
  final String storageUnconfiguredReason;
}
