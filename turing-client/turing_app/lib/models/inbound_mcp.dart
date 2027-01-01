/// Paired inbound Turing MCP clients (MCPX-001/MCPX-002), their OAuth 2.1 +
/// PKCE authorization requests, and their OpenAI MCP Events webhook
/// subscriptions.
///
/// [InboundMcpClient] never carries a raw bearer token, OAuth client secret,
/// or their SHA-256 digests: raw tokens are returned once in
/// [InboundMcpClientSecret] at creation or rotation and never stored or
/// retrievable again.
library;

/// Explicit closed-vocabulary capabilities granted to an external inbound MCP
/// client. Clients receive zero scopes by default.
enum InboundMcpScope {
  memoryRead('memory:read'),
  memoryPropose('memory:propose'),
  tasksSubmit('tasks:submit'),
  tasksRead('tasks:read'),
  eventsSubscribe('events:subscribe'),
  teamRead('team:read'),
  teamDelegate('team:delegate'),
  memoryTracesRead('memory:traces:read'),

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
    teamRead,
    teamDelegate,
    memoryTracesRead,
  ];
}

enum InboundMcpClientStatus { active, revoked, unknown }

enum InboundMcpSubscriptionStatus { active, revoked, unknown }

enum InboundMcpAuthMode { bearer, oauthPublic, oauthConfidential, unknown }

enum InboundMcpOAuthRequestStatus {
  pending,
  approved,
  denied,
  expired,
  unknown,
}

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
    this.authMode = InboundMcpAuthMode.bearer,
    List<String> redirectUris = const [],
    this.egressGranted = false,
    this.maxResponseBytes = 0,
    List<String> allowedTools = const [],
    this.hostProfile = '',
  }) : scopes = List.unmodifiable(scopes),
       allowedSessionIds = List.unmodifiable(allowedSessionIds),
       redirectUris = List.unmodifiable(redirectUris),
       allowedTools = List.unmodifiable(allowedTools);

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
  final InboundMcpAuthMode authMode;
  final List<String> redirectUris;
  final bool egressGranted;
  final int maxResponseBytes;
  final List<String> allowedTools;
  final String hostProfile;

  bool get isActive => status == InboundMcpClientStatus.active;
  bool get isRevoked => status == InboundMcpClientStatus.revoked;
  bool get isOAuth =>
      authMode == InboundMcpAuthMode.oauthPublic ||
      authMode == InboundMcpAuthMode.oauthConfidential;
}

/// Metadata for a pending or decided OAuth 2.1 + PKCE authorization request.
class InboundMcpOAuthRequest {
  InboundMcpOAuthRequest({
    required this.requestId,
    required this.clientId,
    required this.clientName,
    required this.redirectUri,
    List<InboundMcpScope> requestedScopes = const [],
    List<InboundMcpScope> approvedScopes = const [],
    this.resource = '',
    this.status = InboundMcpOAuthRequestStatus.unknown,
    this.expiresAt,
    this.decidedAt,
    this.createdAt,
  }) : requestedScopes = List.unmodifiable(requestedScopes),
       approvedScopes = List.unmodifiable(approvedScopes);

  final String requestId;
  final String clientId;
  final String clientName;
  final String redirectUri;
  final List<InboundMcpScope> requestedScopes;
  final List<InboundMcpScope> approvedScopes;
  final String resource;
  final InboundMcpOAuthRequestStatus status;
  final DateTime? expiresAt;
  final DateTime? decidedAt;
  final DateTime? createdAt;

  String get displayClientName =>
      clientName.trim().isNotEmpty ? clientName : clientId;

  bool get isPending => status == InboundMcpOAuthRequestStatus.pending;
  bool get isApproved => status == InboundMcpOAuthRequestStatus.approved;
  bool get isDenied => status == InboundMcpOAuthRequestStatus.denied;
  bool get isExpired => status == InboundMcpOAuthRequestStatus.expired;
}

/// One-time authorization code and callback URL returned when approving a
/// pending OAuth 2.1 + PKCE request. Never stored in plaintext on the backend.
class InboundMcpOAuthApprovalResult {
  const InboundMcpOAuthApprovalResult({
    required this.request,
    required this.authorizationCode,
    required this.callbackUrl,
  });

  final InboundMcpOAuthRequest request;
  final String authorizationCode;
  final String callbackUrl;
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
