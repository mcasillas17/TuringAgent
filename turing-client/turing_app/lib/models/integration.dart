/// Third-party accounts the user has connected, and the catalogue of what can
/// be connected at all.
///
/// No type in this file has a field for a credential, and none should ever
/// grow one. The secret travels exactly once — from the connect form to the
/// backend — and is never read back.
library;

enum IntegrationProviderKind {
  imap,
  caldav,
  notion,
  github,
  googleWorkspace,
  microsoft365,
  slack,

  /// A provider this build does not know, sent by a newer backend. Rendered
  /// as unknown rather than guessed at.
  unknown,
}

enum IntegrationConnectionState {
  connected,
  revoked,

  /// A state this build does not know. Never treated as connected: claiming
  /// an account still has access when we cannot tell is the wrong answer.
  unknown,
}

/// The catalogue, plus whether this backend can store a credential at all.
class IntegrationCatalogue {
  const IntegrationCatalogue({
    required this.providers,
    required this.storageConfigured,
    this.storageUnconfiguredReason = '',
  });

  final List<IntegrationProviderInfo> providers;

  /// False when the backend has no TURING_INTEGRATION_KEY. Sent with the
  /// catalogue so the client can say so before asking anyone to paste a live
  /// app password into a form that cannot work.
  final bool storageConfigured;
  final String storageUnconfiguredReason;

  List<IntegrationProviderInfo> get connectable =>
      providers.where((provider) => provider.supported).toList();

  List<IntegrationProviderInfo> get refused =>
      providers.where((provider) => !provider.supported).toList();
}

/// What a provider is, what it takes, and what holding its credential allows.
class IntegrationProviderInfo {
  const IntegrationProviderInfo({
    required this.kind,
    required this.displayName,
    required this.category,
    required this.supported,
    this.unsupportedReason = '',
    this.secretLabel = '',
    this.secretHelp = '',
    this.accountLabel = '',
    this.requiresEndpoint = false,
    this.endpointLabel = '',
    this.grants = const [],
  });

  final IntegrationProviderKind kind;
  final String displayName;
  final String category;

  /// Whether the backend accepts new connections for implemented tools.
  /// Unsupported providers remain visible with [unsupportedReason].
  final bool supported;
  final String unsupportedReason;

  final String secretLabel;
  final String secretHelp;
  final String accountLabel;
  final bool requiresEndpoint;
  final String endpointLabel;

  /// Exactly what the credential allows, in the user's terms. Shown in full
  /// before connecting; none of it is optional, so none of it is a checkbox.
  final List<String> grants;
}

  /// A saved account and its historical consent. Stored lifecycle state is
/// independent of provider support and functional tool availability.
class IntegrationConnection {
  const IntegrationConnection({
    required this.connectionId,
    required this.provider,
    required this.displayName,
    required this.state,
    this.accountLabel = '',
    this.endpoint = '',
    this.credentialHint = '',
    this.grantedScopes = const [],
    this.connectedAt,
    this.revokedAt,
    this.credentialUnreadable = false,
    this.oauthRegistrationId = '',
    this.lifecycle,
  });

  final String connectionId;
  final IntegrationProviderKind provider;
  final String displayName;
  final IntegrationConnectionState state;
  final String accountLabel;
  final String endpoint;

  /// A redaction — bullets and at most four trailing characters. The backend
  /// never sends the credential itself.
  final String credentialHint;

  /// What the user agreed this connection allows, captured when they
  /// connected it.
  final List<String> grantedScopes;

  /// True when the key that sealed this credential is gone — rotated, lost,
  /// or restored from a different .env. Cleanup remains possible without
  /// decrypting. Reconnection is only offered for supported providers.
  final bool credentialUnreadable;

  final DateTime? connectedAt;
  final DateTime? revokedAt;
  final String oauthRegistrationId;
  final ConnectorLifecycleInfo? lifecycle;

  bool get isConnected => state == IntegrationConnectionState.connected;
}

enum ConnectorSyncStateKind { idle, syncing, paused, revoked, error, unknown }

/// Unified CON-004 connector lifecycle snapshot.
class ConnectorLifecycleInfo {
  const ConnectorLifecycleInfo({
    required this.connectionId,
    required this.provider,
    required this.trustClass,
    required this.syncCursor,
    required this.syncGeneration,
    required this.syncState,
    this.scopeSnapshot = const [],
    this.providerRevokeLimit = '',
    this.activeSourceItems = 0,
    this.deletedSourceItems = 0,
    this.lastErrorCode = '',
    this.lastSyncedAt,
    this.lastRotatedAt,
    this.revokedAt,
  });

  final String connectionId;
  final IntegrationProviderKind provider;
  final String trustClass;
  final String syncCursor;
  final int syncGeneration;
  final ConnectorSyncStateKind syncState;
  final List<String> scopeSnapshot;
  final String providerRevokeLimit;
  final int activeSourceItems;
  final int deletedSourceItems;
  final String lastErrorCode;
  final DateTime? lastSyncedAt;
  final DateTime? lastRotatedAt;
  final DateTime? revokedAt;
}

enum OAuthClientStatusKind { active, revoked, unknown }

/// User-owned OAuth 2.0/2.1 client registration (INT-002).
class OAuthClientInfo {
  const OAuthClientInfo({
    required this.registrationId,
    required this.provider,
    required this.displayName,
    required this.clientId,
    required this.redirectUri,
    required this.status,
    this.hasClientSecret = false,
    this.clientSecretHint = '',
    this.authUrl = '',
    this.tokenUrl = '',
    this.revokeUrl = '',
    this.scopes = const [],
    this.credentialUnreadable = false,
    this.providerRevokeLimit = '',
    this.createdAt,
    this.revokedAt,
  });

  final String registrationId;
  final IntegrationProviderKind provider;
  final String displayName;
  final String clientId;
  final String redirectUri;
  final OAuthClientStatusKind status;
  final bool hasClientSecret;
  final String clientSecretHint;
  final String authUrl;
  final String tokenUrl;
  final String revokeUrl;
  final List<String> scopes;
  final bool credentialUnreadable;
  final String providerRevokeLimit;
  final DateTime? createdAt;
  final DateTime? revokedAt;

  bool get isActive => status == OAuthClientStatusKind.active;
}

class OAuthAuthorizationStart {
  const OAuthAuthorizationStart({
    required this.authSessionId,
    required this.authorizationUrl,
    required this.state,
    required this.nonce,
    this.frozenScopes = const [],
    this.requiresReconsent = false,
    this.providerRevokeLimit = '',
    this.expiresAt,
  });

  final String authSessionId;
  final String authorizationUrl;
  final String state;
  final String nonce;
  final List<String> frozenScopes;
  final bool requiresReconsent;
  final String providerRevokeLimit;
  final DateTime? expiresAt;
}

class OAuthAuthorizationResult {
  const OAuthAuthorizationResult({
    required this.connection,
    this.rotated = false,
    this.providerRevokeLimit = '',
  });

  final IntegrationConnection connection;
  final bool rotated;
  final String providerRevokeLimit;
}

enum LocalImportFormatKind { markdown, json }

enum LocalImportStatusKind { committed, rolledBack, unknown }

enum LocalImportItemStatusKind {
  pending,
  promoted,
  rejected,
  rolledBack,
  unknown,
}

class LocalImportPreviewItemInfo {
  const LocalImportPreviewItemInfo({
    required this.itemKey,
    required this.title,
    required this.bodyPreview,
    required this.contentHash,
    this.alreadyImported = false,
    this.targetKind = 'belief',
    this.ignoredClaimNotice = '',
  });

  final String itemKey;
  final String title;
  final String bodyPreview;
  final String contentHash;
  final bool alreadyImported;
  final String targetKind;
  final String ignoredClaimNotice;
}

class LocalImportPreview {
  const LocalImportPreview({
    required this.sourceIdentity,
    required this.format,
    required this.payloadSha256,
    this.alreadyImported = false,
    this.existingImportId = '',
    this.newItemCount = 0,
    this.duplicateItemCount = 0,
    this.items = const [],
    this.warnings = const [],
  });

  final String sourceIdentity;
  final LocalImportFormatKind format;
  final String payloadSha256;
  final bool alreadyImported;
  final String existingImportId;
  final int newItemCount;
  final int duplicateItemCount;
  final List<LocalImportPreviewItemInfo> items;
  final List<String> warnings;
}

class LocalImportItemInfo {
  const LocalImportItemInfo({
    required this.itemId,
    required this.itemKey,
    required this.title,
    required this.contentHash,
    required this.status,
    this.inboxPath = '',
    this.noteId = '',
    this.promotedNoteId = '',
  });

  final String itemId;
  final String itemKey;
  final String title;
  final String contentHash;
  final LocalImportItemStatusKind status;
  final String inboxPath;
  final String noteId;
  final String promotedNoteId;
}

class LocalImportBatch {
  const LocalImportBatch({
    required this.importId,
    required this.sourceIdentity,
    required this.format,
    required this.payloadSha256,
    required this.status,
    this.itemCount = 0,
    this.pendingCount = 0,
    this.promotedCount = 0,
    this.idempotentReplay = false,
    this.createdAt,
    this.rolledBackAt,
    this.items = const [],
  });

  final String importId;
  final String sourceIdentity;
  final LocalImportFormatKind format;
  final String payloadSha256;
  final LocalImportStatusKind status;
  final int itemCount;
  final int pendingCount;
  final int promotedCount;
  final bool idempotentReplay;
  final DateTime? createdAt;
  final DateTime? rolledBackAt;
  final List<LocalImportItemInfo> items;

  bool get isCommitted => status == LocalImportStatusKind.committed;
}

class LocalImportRollbackResult {
  const LocalImportRollbackResult({
    required this.record,
    required this.inboxFilesRemoved,
    required this.beliefsRemoved,
  });

  final LocalImportBatch record;
  final int inboxFilesRemoved;
  final int beliefsRemoved;
}
