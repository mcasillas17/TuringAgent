/// Registered inbound Agent2Agent (A2A) v1.0 peer credentials (A2A-002).
///
/// [InboundA2aPeer] never carries a raw bearer token or its SHA-256 digest:
/// raw tokens are returned once in [InboundA2aPeerSecret] at creation or
/// rotation and never stored or retrievable again.
library;

/// Explicit closed-vocabulary capabilities granted to a registered inbound
/// A2A v1.0 peer. Anonymous callers receive zero capability.
enum InboundA2aScope {
  cardRead('card:read'),
  tasksSubmit('tasks:submit'),
  tasksRead('tasks:read'),
  tasksCancel('tasks:cancel'),

  /// A scope sent by a newer backend that this build does not recognize.
  unknown('unknown');

  const InboundA2aScope(this.wireName);

  final String wireName;

  static const List<InboundA2aScope> selectable = [
    cardRead,
    tasksSubmit,
    tasksRead,
    tasksCancel,
  ];
}

enum InboundA2aPeerStatus { active, revoked, unknown }

/// Metadata for a registered inbound A2A v1.0 peer credential. Never contains
/// a bearer token.
class InboundA2aPeer {
  InboundA2aPeer({
    required this.peerId,
    required this.name,
    this.tokenHint = '',
    List<InboundA2aScope> scopes = const [],
    List<String> allowedSessionIds = const [],
    List<String> allowedTools = const [],
    List<String> allowedSkills = const [],
    this.maxRequestsPerMinute = 0,
    this.maxResponseBytes = 0,
    this.status = InboundA2aPeerStatus.unknown,
    this.createdAt,
    this.updatedAt,
    this.revokedAt,
    this.lastUsedAt,
  }) : scopes = List.unmodifiable(scopes),
       allowedSessionIds = List.unmodifiable(allowedSessionIds),
       allowedTools = List.unmodifiable(allowedTools),
       allowedSkills = List.unmodifiable(allowedSkills);

  final String peerId;
  final String name;
  final String tokenHint;
  final List<InboundA2aScope> scopes;
  final List<String> allowedSessionIds;
  final List<String> allowedTools;
  final List<String> allowedSkills;
  final int maxRequestsPerMinute;
  final int maxResponseBytes;
  final InboundA2aPeerStatus status;
  final DateTime? createdAt;
  final DateTime? updatedAt;
  final DateTime? revokedAt;
  final DateTime? lastUsedAt;

  bool get isActive => status == InboundA2aPeerStatus.active;
  bool get isRevoked => status == InboundA2aPeerStatus.revoked;
}

/// One-time bearer token returned by peer creation or token rotation.
///
/// The UI displays [bearerToken] once for copying and never stores or re-shows
/// it after dismissal.
class InboundA2aPeerSecret {
  const InboundA2aPeerSecret({required this.peer, required this.bearerToken});

  final InboundA2aPeer peer;
  final String bearerToken;
}
