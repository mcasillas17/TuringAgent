/// Models for TUR-022 database encryption lifecycle, key custody,
/// non-destructive key-loss recovery, managed artifact inventory, and
/// cryptographic retirement.
enum DatabaseLifecycleState { open, locked, migrating, retiring, retired }

enum DatabaseLockedReason {
  none,
  awaitingUnlock,
  keystoreUnavailable,
  keyLoss,
  wrongKey,
  wrapperCorrupt,
}

enum KeyCustodyClass { encryptionOnly, retirementEligible }

enum ExternalWrapperState { unknown, noneConfirmed, recoverableExternalExists }

enum EncryptionMigrationDirection { encrypt, rotateDek, rollback }

enum ArtifactInventoryClass {
  managedDatabase,
  managedWrapper,
  disclosedExternal,
}

enum KeyLossRecoveryAction { promotePredecessor, createFreshDatabase }

class EncryptionMigrationProgress {
  const EncryptionMigrationProgress({
    this.active = false,
    this.direction = EncryptionMigrationDirection.encrypt,
    this.currentTable = '',
    this.tablesCompleted = 0,
    this.tablesTotal = 0,
    this.rowsCopied = 0,
    this.batchesCompleted = 0,
    this.adaptiveHalvings = 0,
    this.lastError = '',
  });

  final bool active;
  final EncryptionMigrationDirection direction;
  final String currentTable;
  final int tablesCompleted;
  final int tablesTotal;
  final int rowsCopied;
  final int batchesCompleted;
  final int adaptiveHalvings;
  final String lastError;
}

class DatabaseSecurityStatus {
  const DatabaseSecurityStatus({
    required this.lifecycleState,
    required this.encryptionMode,
    required this.lockedReason,
    required this.custodyClass,
    required this.externalWrapperState,
    required this.retirementEligible,
    this.retirementBlockers = const [],
    this.hasPlaintextPredecessor = false,
    this.predecessorDisplayName = '',
    this.cipherVersion = '',
    this.migrationProgress,
    this.legacySkillRecoveryRowCount = 0,
    this.lockedAutomationFailures = 0,
    this.honestyNotice = defaultHonestyNotice,
  });

  static const defaultHonestyNotice =
      'Database encryption and cryptographic retirement govern the entire '
      'managed SQLite database and managed backups as one unit; one database '
      'key cannot erase an individual conversation (per-session deletion '
      'remains TUR-004 logical withdrawal). Cryptographic retirement makes '
      'managed ciphertext unreachable by destroying managed wrappers and '
      'hardware-bound custody keys, not by forensic media erasure — it does '
      'not wipe process-memory remnants, pre-encryption disk remnants, SSD '
      'wear-leveling blocks, separately governed skills/imported/*/SKILL.md '
      'recovery exports, data/attachments/ blobs, sandbox artifacts, '
      'session/memory exports, or user-created copies.';

  final DatabaseLifecycleState lifecycleState;
  final String encryptionMode;
  final DatabaseLockedReason lockedReason;
  final KeyCustodyClass custodyClass;
  final ExternalWrapperState externalWrapperState;
  final bool retirementEligible;
  final List<String> retirementBlockers;
  final bool hasPlaintextPredecessor;
  final String predecessorDisplayName;
  final String cipherVersion;
  final EncryptionMigrationProgress? migrationProgress;
  final int legacySkillRecoveryRowCount;
  final int lockedAutomationFailures;
  final String honestyNotice;
}

class WrappedKeyEnvelope {
  const WrappedKeyEnvelope({
    this.formatVersion = 1,
    required this.kekId,
    required this.custodyClass,
    required this.externalWrapperState,
    required this.algorithm,
    required this.wrappedDekB64,
    required this.dekFingerprint,
    required this.createdAt,
    this.rotatedAt = '',
  });

  final int formatVersion;
  final String kekId;
  final KeyCustodyClass custodyClass;
  final ExternalWrapperState externalWrapperState;
  final String algorithm;
  final String wrappedDekB64;
  final String dekFingerprint;
  final String createdAt;
  final String rotatedAt;
}

class ManagedArtifactEntry {
  const ManagedArtifactEntry({
    required this.artifactClass,
    required this.category,
    required this.displayPath,
    required this.sizeBytes,
    required this.encrypted,
    required this.plaintextReadable,
    required this.retiresWithDek,
    this.note = '',
  });

  final ArtifactInventoryClass artifactClass;
  final String category;
  final String displayPath;
  final int sizeBytes;
  final bool encrypted;
  final bool plaintextReadable;
  final bool retiresWithDek;
  final String note;
}

class ArtifactInventorySnapshot {
  const ArtifactInventorySnapshot({
    this.entries = const [],
    this.disclosures = const [],
    this.legacySkillRecoveryRows = 0,
    this.hasReadablePlaintextPredecessor = false,
  });

  final List<ManagedArtifactEntry> entries;
  final List<String> disclosures;
  final int legacySkillRecoveryRows;
  final bool hasReadablePlaintextPredecessor;
}

class LegacySkillRecoveryDropResult {
  const LegacySkillRecoveryDropResult({
    required this.droppedRows,
    required this.verifiedBackupId,
  });

  final int droppedRows;
  final String verifiedBackupId;
}

class KeyLossRecoveryResult {
  const KeyLossRecoveryResult({
    required this.archivedUnreadablePath,
    required this.status,
  });

  final String archivedUnreadablePath;
  final DatabaseSecurityStatus status;
}

class DatabaseRetirementReceipt {
  const DatabaseRetirementReceipt({
    required this.retiredAt,
    required this.custodyClass,
    required this.zeroLiveKeyHolders,
    required this.clientKeyHolderQuiesced,
    this.destroyedWrappers = const [],
    this.retiredManagedArtifacts = const [],
    this.disclosedExternalArtifacts = const [],
    this.residualStorageBytes = 0,
    this.honestyNotice = DatabaseSecurityStatus.defaultHonestyNotice,
  });

  final String retiredAt;
  final KeyCustodyClass custodyClass;
  final bool zeroLiveKeyHolders;
  final bool clientKeyHolderQuiesced;
  final List<String> destroyedWrappers;
  final List<String> retiredManagedArtifacts;
  final List<String> disclosedExternalArtifacts;
  final int residualStorageBytes;
  final String honestyNotice;
}

class RetireDatabaseResult {
  const RetireDatabaseResult({required this.receipt, required this.status});

  final DatabaseRetirementReceipt receipt;
  final DatabaseSecurityStatus status;
}

class ManagedBackupResult {
  const ManagedBackupResult({
    required this.backupId,
    required this.encrypted,
    required this.databaseSizeBytes,
    required this.databaseSha256,
    required this.schemaVersion,
  });

  final String backupId;
  final bool encrypted;
  final int databaseSizeBytes;
  final String databaseSha256;
  final String schemaVersion;
}

class DestroyPredecessorsResult {
  const DestroyPredecessorsResult({
    required this.removedPaths,
    required this.status,
  });

  final List<String> removedPaths;
  final DatabaseSecurityStatus status;
}
