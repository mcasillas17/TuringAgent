/// Owner-only direct-message channel bindings (CHN-000, CHN-001, CHN-SL-001,
/// CHN-TG-001, CHN-WA-001, CHN-TEAMS-001) and the durable outbound delivery
/// ledger (CHN-002, F14, F21).
///
/// [ChannelBinding] never carries raw Slack/Telegram/WhatsApp/Teams tokens or
/// signing secrets — only redacted hints and whether stored credentials can be
/// decrypted with the backend's active key.
library;

enum ChannelPlatform { slack, telegram, whatsapp, teams, unknown }

enum ChannelBindingStatus { active, revoked, unknown }

/// Closed, host-owned outbound notification reasons (CHN-000, F14).
enum ChannelDeliveryReason {
  turnReply('turn_reply'),
  usableResult('usable_result'),
  actionableObligation('actionable_obligation'),
  dueReminder('due_reminder'),
  requestedStatus('requested_status'),
  unknown('unknown');

  const ChannelDeliveryReason(this.wireName);

  final String wireName;
}

/// Distinct delivery-ledger states (CHN-002, F21).
enum ChannelDeliveryStatus {
  queued,
  inFlight,
  sent,
  deferred,
  dropped,
  gone,
  uncertain,
  expired,
  unknown,
}

/// Exact owner-only direct-message channel binding metadata.
class ChannelBinding {
  const ChannelBinding({
    required this.bindingId,
    required this.platform,
    required this.displayName,
    required this.workspaceId,
    required this.ownerUserId,
    required this.dmChannelId,
    required this.sessionId,
    this.appTokenHint = '',
    this.botTokenHint = '',
    this.signingSecretHint = '',
    this.status = ChannelBindingStatus.unknown,
    this.allowPointerFallback = true,
    this.credentialsUnreadable = false,
    this.consentGrantedAt,
    this.revokedAt,
    this.createdAt,
    this.updatedAt,
  });

  final String bindingId;
  final ChannelPlatform platform;
  final String displayName;
  final String workspaceId;
  final String ownerUserId;
  final String dmChannelId;
  final String sessionId;
  final String appTokenHint;
  final String botTokenHint;
  final String signingSecretHint;
  final ChannelBindingStatus status;
  final bool allowPointerFallback;
  final bool credentialsUnreadable;
  final DateTime? consentGrantedAt;
  final DateTime? revokedAt;
  final DateTime? createdAt;
  final DateTime? updatedAt;

  String get label =>
      displayName.trim().isNotEmpty ? displayName : bindingId;

  bool get isActive => status == ChannelBindingStatus.active;
  bool get isRevoked => status == ChannelBindingStatus.revoked;
}

/// Saved channel bindings together with whether the backend has a key
/// configured to seal write-only channel tokens.
class ChannelBindingsCatalog {
  ChannelBindingsCatalog({
    required List<ChannelBinding> bindings,
    required this.credentialStorageConfigured,
    this.storageUnconfiguredReason = '',
  }) : bindings = List.unmodifiable(bindings);

  final List<ChannelBinding> bindings;
  final bool credentialStorageConfigured;
  final String storageUnconfiguredReason;
}

/// One row in the durable outbound channel delivery ledger (CHN-002, F14, F21).
/// Dropped, gone, and expired rows are always content-free.
class ChannelDelivery {
  const ChannelDelivery({
    required this.deliveryId,
    required this.bindingId,
    required this.sessionId,
    this.runId = '',
    this.deliveryKey = '',
    this.subjectId = '',
    this.reason = ChannelDeliveryReason.unknown,
    this.stateVersion = 0,
    this.generation = 0,
    this.sequence = 0,
    this.status = ChannelDeliveryStatus.unknown,
    this.payloadText = '',
    this.isPointerOnly = false,
    this.attemptCount = 0,
    this.maxAttempts = 0,
    this.platformMessageId = '',
    this.terminalReasonCode = '',
    this.nextAttemptAt,
    this.lastAttemptAt,
    this.createdAt,
    this.updatedAt,
    this.expiresAt,
  });

  final String deliveryId;
  final String bindingId;
  final String sessionId;
  final String runId;
  final String deliveryKey;
  final String subjectId;
  final ChannelDeliveryReason reason;
  final int stateVersion;
  final int generation;
  final int sequence;
  final ChannelDeliveryStatus status;
  final String payloadText;
  final bool isPointerOnly;
  final int attemptCount;
  final int maxAttempts;
  final String platformMessageId;
  final String terminalReasonCode;
  final DateTime? nextAttemptAt;
  final DateTime? lastAttemptAt;
  final DateTime? createdAt;
  final DateTime? updatedAt;
  final DateTime? expiresAt;

  bool get isContentFreeStatus =>
      status == ChannelDeliveryStatus.dropped ||
      status == ChannelDeliveryStatus.gone ||
      status == ChannelDeliveryStatus.expired;
}
