/// Paired inbound Turing MCP clients (MCPX-001) and their OpenAI MCP Events
/// webhook subscriptions.
///
/// [InboundMcpClient] never carries a raw bearer token or its SHA-256 digest:
/// raw tokens are returned once in [InboundMcpClientSecret] at creation or
/// rotation and never stored or retrievable again.
library;

/// Explicit closed-vocabulary capabilities granted to an external inbound MCP
/// client. Clients receive zero scopes by default.
enum InboundMcpScope {
  memoryRead('memory:read'),
  memoryPropose('memory:propose'),
  tasksSubmit('tasks:submit'),
  tasksRead('tasks:read'),
  eventsSubscribe('events:subscribe'),

  /// A scope sent by a newer backend that this build does not recognize.
  unknown('unknown');

  const InboundMcpScope(this.wireName);

  final String wireName;

  static const List<InboundMcpScope> selectable = [
    memoryRead,
    memoryPropose,
    tasksSubmit,
    tasksRead,
    eventsSubscribe,
  ];
}

enum InboundMcpClientStatus { active, revoked, unknown }

enum InboundMcpSubscriptionStatus { active, revoked, unknown }

/// Metadata for a paired inbound MCP client. Never contains a bearer token.
class InboundMcpClient {
  InboundMcpClient({
    required this.clientId,
    required this.name,
    this.tokenHint = '',
    List<InboundMcpScope> scopes = const [],
    List<String> allowedSessionIds = const [],
    this.status = InboundMcpClientStatus.unknown,
    this.createdAt,
    this.updatedAt,
    this.revokedAt,
    this.lastUsedAt,
    this.activeSubscriptionCount = 0,
  }) : scopes = List.unmodifiable(scopes),
       allowedSessionIds = List.unmodifiable(allowedSessionIds);

  final String clientId;
  final String name;
  final String tokenHint;
  final List<InboundMcpScope> scopes;
  final List<String> allowedSessionIds;
  final InboundMcpClientStatus status;
  final DateTime? createdAt;
  final DateTime? updatedAt;
  final DateTime? revokedAt;
  final DateTime? lastUsedAt;
  final int activeSubscriptionCount;

  bool get isActive => status == InboundMcpClientStatus.active;
  bool get isRevoked => status == InboundMcpClientStatus.revoked;
}

/// One-time bearer token returned by client creation or token rotation.
///
/// The UI displays [bearerToken] once for copying and never stores or re-shows
/// it after dismissal.
class InboundMcpClientSecret {
  const InboundMcpClientSecret({
    required this.client,
    required this.bearerToken,
  });

  final InboundMcpClient client;
  final String bearerToken;
}

/// Metadata for a persisted MCP Events webhook subscription. Never contains
/// the signing secret; [callbackUrl] is redacted by the backend.
class InboundMcpEventSubscription {
  const InboundMcpEventSubscription({
    required this.subscriptionId,
    required this.clientId,
    required this.eventName,
    required this.callbackUrl,
    this.status = InboundMcpSubscriptionStatus.unknown,
    this.expiresAt,
    this.createdAt,
    this.updatedAt,
  });

  final String subscriptionId;
  final String clientId;
  final String eventName;
  final String callbackUrl;
  final InboundMcpSubscriptionStatus status;
  final DateTime? expiresAt;
  final DateTime? createdAt;
  final DateTime? updatedAt;

  bool get isActive => status == InboundMcpSubscriptionStatus.active;
  bool get isRevoked => status == InboundMcpSubscriptionStatus.revoked;
}
