/// Registered outbound Agent2Agent (A2A) v1.0 peers.
///
/// No type in this file carries a credential: secrets are sealed at rest on
/// the backend and never returned over any RPC.
library;

import 'tool_descriptor.dart';

enum A2aAuthScheme {
  none('None'),
  bearer('Bearer token'),
  apiKey('API key'),

  /// A scheme this build does not recognise, sent by a newer backend.
  unknown('Unknown');

  const A2aAuthScheme(this.label);

  final String label;

  bool get requiresCredential => this == bearer || this == apiKey;

  static const List<A2aAuthScheme> selectable = [none, bearer, apiKey];
}

enum A2aPeerLiveness {
  unknown('Unknown'),
  up('Up'),
  down('Down');

  const A2aPeerLiveness(this.label);

  final String label;
}

/// A skill advertised in the peer's Agent Card. Untrusted peer-authored
/// metadata displayed for operator review and never treated as authorization.
class A2aPeerSkill {
  const A2aPeerSkill({
    required this.id,
    required this.name,
    this.description = '',
    this.tags = const [],
  });

  final String id;
  final String name;
  final String description;
  final List<String> tags;

  String get label => name.isEmpty ? id : name;
}

/// A registered outbound A2A v1.0 peer agent.
class A2aPeer {
  const A2aPeer({
    required this.peerId,
    required this.name,
    this.displayName = '',
    required this.baseUrl,
    this.interfaceUrl = '',
    this.endpointHost = '',
    this.description = '',
    this.version = '',
    this.protocolVersion = '',
    this.cardSha256 = '',
    this.skills = const [],
    this.authScheme = A2aAuthScheme.none,
    this.authHeader = '',
    this.credentialHint = '',
    this.credentialUnreadable = false,
    this.enabled = false,
    this.liveness = A2aPeerLiveness.unknown,
    this.statusMessage = '',
    this.toolName = '',
    this.toolPolicy = ToolPolicy.unspecified,
    this.lastCheckedAt,
    this.createdAt,
    this.updatedAt,
  });

  final String peerId;
  final String name;
  final String displayName;
  final String baseUrl;
  final String interfaceUrl;
  final String endpointHost;
  final String description;
  final String version;
  final String protocolVersion;
  final String cardSha256;
  final List<A2aPeerSkill> skills;
  final A2aAuthScheme authScheme;
  final String authHeader;
  final String credentialHint;
  final bool credentialUnreadable;
  final bool enabled;
  final A2aPeerLiveness liveness;
  final String statusMessage;
  final String toolName;
  final ToolPolicy toolPolicy;
  final DateTime? lastCheckedAt;
  final DateTime? createdAt;
  final DateTime? updatedAt;

  String get label => displayName.isEmpty ? name : displayName;

  String get effectiveToolName => toolName.isEmpty ? 'a2a.$name' : toolName;
}

/// Registered A2A peers together with whether the backend can seal credentials.
class A2aPeersCatalog {
  const A2aPeersCatalog({
    required this.peers,
    required this.credentialStorageConfigured,
    this.storageUnconfiguredReason = '',
  });

  final List<A2aPeer> peers;
  final bool credentialStorageConfigured;
  final String storageUnconfiguredReason;
}
