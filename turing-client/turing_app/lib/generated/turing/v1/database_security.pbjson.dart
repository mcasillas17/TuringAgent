// This is a generated file - do not edit.
//
// Generated from turing/v1/database_security.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports
// ignore_for_file: unused_import

import 'dart:convert' as $convert;
import 'dart:core' as $core;
import 'dart:typed_data' as $typed_data;

@$core.Deprecated('Use databaseLifecycleStateDescriptor instead')
const DatabaseLifecycleState$json = {
  '1': 'DatabaseLifecycleState',
  '2': [
    {'1': 'DATABASE_LIFECYCLE_STATE_UNSPECIFIED', '2': 0},
    {'1': 'DATABASE_LIFECYCLE_STATE_OPEN', '2': 1},
    {'1': 'DATABASE_LIFECYCLE_STATE_LOCKED', '2': 2},
    {'1': 'DATABASE_LIFECYCLE_STATE_MIGRATING', '2': 3},
    {'1': 'DATABASE_LIFECYCLE_STATE_RETIRING', '2': 4},
    {'1': 'DATABASE_LIFECYCLE_STATE_RETIRED', '2': 5},
  ],
};

/// Descriptor for `DatabaseLifecycleState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List databaseLifecycleStateDescriptor = $convert.base64Decode(
    'ChZEYXRhYmFzZUxpZmVjeWNsZVN0YXRlEigKJERBVEFCQVNFX0xJRkVDWUNMRV9TVEFURV9VTl'
    'NQRUNJRklFRBAAEiEKHURBVEFCQVNFX0xJRkVDWUNMRV9TVEFURV9PUEVOEAESIwofREFUQUJB'
    'U0VfTElGRUNZQ0xFX1NUQVRFX0xPQ0tFRBACEiYKIkRBVEFCQVNFX0xJRkVDWUNMRV9TVEFURV'
    '9NSUdSQVRJTkcQAxIlCiFEQVRBQkFTRV9MSUZFQ1lDTEVfU1RBVEVfUkVUSVJJTkcQBBIkCiBE'
    'QVRBQkFTRV9MSUZFQ1lDTEVfU1RBVEVfUkVUSVJFRBAF');

@$core.Deprecated('Use databaseLockedReasonDescriptor instead')
const DatabaseLockedReason$json = {
  '1': 'DatabaseLockedReason',
  '2': [
    {'1': 'DATABASE_LOCKED_REASON_UNSPECIFIED', '2': 0},
    {'1': 'DATABASE_LOCKED_REASON_NONE', '2': 1},
    {'1': 'DATABASE_LOCKED_REASON_AWAITING_UNLOCK', '2': 2},
    {'1': 'DATABASE_LOCKED_REASON_KEYSTORE_UNAVAILABLE', '2': 3},
    {'1': 'DATABASE_LOCKED_REASON_KEY_LOSS', '2': 4},
    {'1': 'DATABASE_LOCKED_REASON_WRONG_KEY', '2': 5},
    {'1': 'DATABASE_LOCKED_REASON_WRAPPER_CORRUPT', '2': 6},
  ],
};

/// Descriptor for `DatabaseLockedReason`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List databaseLockedReasonDescriptor = $convert.base64Decode(
    'ChREYXRhYmFzZUxvY2tlZFJlYXNvbhImCiJEQVRBQkFTRV9MT0NLRURfUkVBU09OX1VOU1BFQ0'
    'lGSUVEEAASHwobREFUQUJBU0VfTE9DS0VEX1JFQVNPTl9OT05FEAESKgomREFUQUJBU0VfTE9D'
    'S0VEX1JFQVNPTl9BV0FJVElOR19VTkxPQ0sQAhIvCitEQVRBQkFTRV9MT0NLRURfUkVBU09OX0'
    'tFWVNUT1JFX1VOQVZBSUxBQkxFEAMSIwofREFUQUJBU0VfTE9DS0VEX1JFQVNPTl9LRVlfTE9T'
    'UxAEEiQKIERBVEFCQVNFX0xPQ0tFRF9SRUFTT05fV1JPTkdfS0VZEAUSKgomREFUQUJBU0VfTE'
    '9DS0VEX1JFQVNPTl9XUkFQUEVSX0NPUlJVUFQQBg==');

@$core.Deprecated('Use keyCustodyClassDescriptor instead')
const KeyCustodyClass$json = {
  '1': 'KeyCustodyClass',
  '2': [
    {'1': 'KEY_CUSTODY_CLASS_UNSPECIFIED', '2': 0},
    {'1': 'KEY_CUSTODY_CLASS_ENCRYPTION_ONLY', '2': 1},
    {'1': 'KEY_CUSTODY_CLASS_RETIREMENT_ELIGIBLE', '2': 2},
  ],
};

/// Descriptor for `KeyCustodyClass`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List keyCustodyClassDescriptor = $convert.base64Decode(
    'Cg9LZXlDdXN0b2R5Q2xhc3MSIQodS0VZX0NVU1RPRFlfQ0xBU1NfVU5TUEVDSUZJRUQQABIlCi'
    'FLRVlfQ1VTVE9EWV9DTEFTU19FTkNSWVBUSU9OX09OTFkQARIpCiVLRVlfQ1VTVE9EWV9DTEFT'
    'U19SRVRJUkVNRU5UX0VMSUdJQkxFEAI=');

@$core.Deprecated('Use externalWrapperStateDescriptor instead')
const ExternalWrapperState$json = {
  '1': 'ExternalWrapperState',
  '2': [
    {'1': 'EXTERNAL_WRAPPER_STATE_UNSPECIFIED', '2': 0},
    {'1': 'EXTERNAL_WRAPPER_STATE_UNKNOWN', '2': 1},
    {'1': 'EXTERNAL_WRAPPER_STATE_NONE_CONFIRMED', '2': 2},
    {'1': 'EXTERNAL_WRAPPER_STATE_RECOVERABLE_EXTERNAL_EXISTS', '2': 3},
  ],
};

/// Descriptor for `ExternalWrapperState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List externalWrapperStateDescriptor = $convert.base64Decode(
    'ChRFeHRlcm5hbFdyYXBwZXJTdGF0ZRImCiJFWFRFUk5BTF9XUkFQUEVSX1NUQVRFX1VOU1BFQ0'
    'lGSUVEEAASIgoeRVhURVJOQUxfV1JBUFBFUl9TVEFURV9VTktOT1dOEAESKQolRVhURVJOQUxf'
    'V1JBUFBFUl9TVEFURV9OT05FX0NPTkZJUk1FRBACEjYKMkVYVEVSTkFMX1dSQVBQRVJfU1RBVE'
    'VfUkVDT1ZFUkFCTEVfRVhURVJOQUxfRVhJU1RTEAM=');

@$core.Deprecated('Use encryptionMigrationDirectionDescriptor instead')
const EncryptionMigrationDirection$json = {
  '1': 'EncryptionMigrationDirection',
  '2': [
    {'1': 'ENCRYPTION_MIGRATION_DIRECTION_UNSPECIFIED', '2': 0},
    {'1': 'ENCRYPTION_MIGRATION_DIRECTION_ENCRYPT', '2': 1},
    {'1': 'ENCRYPTION_MIGRATION_DIRECTION_ROTATE_DEK', '2': 2},
    {'1': 'ENCRYPTION_MIGRATION_DIRECTION_ROLLBACK', '2': 3},
  ],
};

/// Descriptor for `EncryptionMigrationDirection`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List encryptionMigrationDirectionDescriptor = $convert.base64Decode(
    'ChxFbmNyeXB0aW9uTWlncmF0aW9uRGlyZWN0aW9uEi4KKkVOQ1JZUFRJT05fTUlHUkFUSU9OX0'
    'RJUkVDVElPTl9VTlNQRUNJRklFRBAAEioKJkVOQ1JZUFRJT05fTUlHUkFUSU9OX0RJUkVDVElP'
    'Tl9FTkNSWVBUEAESLQopRU5DUllQVElPTl9NSUdSQVRJT05fRElSRUNUSU9OX1JPVEFURV9ERU'
    'sQAhIrCidFTkNSWVBUSU9OX01JR1JBVElPTl9ESVJFQ1RJT05fUk9MTEJBQ0sQAw==');

@$core.Deprecated('Use artifactInventoryClassDescriptor instead')
const ArtifactInventoryClass$json = {
  '1': 'ArtifactInventoryClass',
  '2': [
    {'1': 'ARTIFACT_INVENTORY_CLASS_UNSPECIFIED', '2': 0},
    {'1': 'ARTIFACT_INVENTORY_CLASS_MANAGED_DATABASE', '2': 1},
    {'1': 'ARTIFACT_INVENTORY_CLASS_MANAGED_WRAPPER', '2': 2},
    {'1': 'ARTIFACT_INVENTORY_CLASS_DISCLOSED_EXTERNAL', '2': 3},
  ],
};

/// Descriptor for `ArtifactInventoryClass`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List artifactInventoryClassDescriptor = $convert.base64Decode(
    'ChZBcnRpZmFjdEludmVudG9yeUNsYXNzEigKJEFSVElGQUNUX0lOVkVOVE9SWV9DTEFTU19VTl'
    'NQRUNJRklFRBAAEi0KKUFSVElGQUNUX0lOVkVOVE9SWV9DTEFTU19NQU5BR0VEX0RBVEFCQVNF'
    'EAESLAooQVJUSUZBQ1RfSU5WRU5UT1JZX0NMQVNTX01BTkFHRURfV1JBUFBFUhACEi8KK0FSVE'
    'lGQUNUX0lOVkVOVE9SWV9DTEFTU19ESVNDTE9TRURfRVhURVJOQUwQAw==');

@$core.Deprecated('Use keyLossRecoveryActionDescriptor instead')
const KeyLossRecoveryAction$json = {
  '1': 'KeyLossRecoveryAction',
  '2': [
    {'1': 'KEY_LOSS_RECOVERY_ACTION_UNSPECIFIED', '2': 0},
    {'1': 'KEY_LOSS_RECOVERY_ACTION_PROMOTE_PREDECESSOR', '2': 1},
    {'1': 'KEY_LOSS_RECOVERY_ACTION_CREATE_FRESH_DATABASE', '2': 2},
  ],
};

/// Descriptor for `KeyLossRecoveryAction`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List keyLossRecoveryActionDescriptor = $convert.base64Decode(
    'ChVLZXlMb3NzUmVjb3ZlcnlBY3Rpb24SKAokS0VZX0xPU1NfUkVDT1ZFUllfQUNUSU9OX1VOU1'
    'BFQ0lGSUVEEAASMAosS0VZX0xPU1NfUkVDT1ZFUllfQUNUSU9OX1BST01PVEVfUFJFREVDRVNT'
    'T1IQARIyCi5LRVlfTE9TU19SRUNPVkVSWV9BQ1RJT05fQ1JFQVRFX0ZSRVNIX0RBVEFCQVNFEA'
    'I=');

@$core.Deprecated('Use encryptionMigrationProgressDescriptor instead')
const EncryptionMigrationProgress$json = {
  '1': 'EncryptionMigrationProgress',
  '2': [
    {'1': 'active', '3': 1, '4': 1, '5': 8, '10': 'active'},
    {
      '1': 'direction',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.EncryptionMigrationDirection',
      '10': 'direction'
    },
    {'1': 'current_table', '3': 3, '4': 1, '5': 9, '10': 'currentTable'},
    {'1': 'tables_completed', '3': 4, '4': 1, '5': 5, '10': 'tablesCompleted'},
    {'1': 'tables_total', '3': 5, '4': 1, '5': 5, '10': 'tablesTotal'},
    {'1': 'rows_copied', '3': 6, '4': 1, '5': 3, '10': 'rowsCopied'},
    {
      '1': 'batches_completed',
      '3': 7,
      '4': 1,
      '5': 3,
      '10': 'batchesCompleted'
    },
    {
      '1': 'adaptive_halvings',
      '3': 8,
      '4': 1,
      '5': 3,
      '10': 'adaptiveHalvings'
    },
    {'1': 'last_error', '3': 9, '4': 1, '5': 9, '10': 'lastError'},
  ],
};

/// Descriptor for `EncryptionMigrationProgress`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List encryptionMigrationProgressDescriptor = $convert.base64Decode(
    'ChtFbmNyeXB0aW9uTWlncmF0aW9uUHJvZ3Jlc3MSFgoGYWN0aXZlGAEgASgIUgZhY3RpdmUSRQ'
    'oJZGlyZWN0aW9uGAIgASgOMicudHVyaW5nLnYxLkVuY3J5cHRpb25NaWdyYXRpb25EaXJlY3Rp'
    'b25SCWRpcmVjdGlvbhIjCg1jdXJyZW50X3RhYmxlGAMgASgJUgxjdXJyZW50VGFibGUSKQoQdG'
    'FibGVzX2NvbXBsZXRlZBgEIAEoBVIPdGFibGVzQ29tcGxldGVkEiEKDHRhYmxlc190b3RhbBgF'
    'IAEoBVILdGFibGVzVG90YWwSHwoLcm93c19jb3BpZWQYBiABKANSCnJvd3NDb3BpZWQSKwoRYm'
    'F0Y2hlc19jb21wbGV0ZWQYByABKANSEGJhdGNoZXNDb21wbGV0ZWQSKwoRYWRhcHRpdmVfaGFs'
    'dmluZ3MYCCABKANSEGFkYXB0aXZlSGFsdmluZ3MSHQoKbGFzdF9lcnJvchgJIAEoCVIJbGFzdE'
    'Vycm9y');

@$core.Deprecated('Use databaseSecurityStatusDescriptor instead')
const DatabaseSecurityStatus$json = {
  '1': 'DatabaseSecurityStatus',
  '2': [
    {
      '1': 'lifecycle_state',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.DatabaseLifecycleState',
      '10': 'lifecycleState'
    },
    {'1': 'encryption_mode', '3': 2, '4': 1, '5': 9, '10': 'encryptionMode'},
    {
      '1': 'locked_reason',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.DatabaseLockedReason',
      '10': 'lockedReason'
    },
    {
      '1': 'custody_class',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.KeyCustodyClass',
      '10': 'custodyClass'
    },
    {
      '1': 'external_wrapper_state',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ExternalWrapperState',
      '10': 'externalWrapperState'
    },
    {
      '1': 'retirement_eligible',
      '3': 6,
      '4': 1,
      '5': 8,
      '10': 'retirementEligible'
    },
    {
      '1': 'retirement_blockers',
      '3': 7,
      '4': 3,
      '5': 9,
      '10': 'retirementBlockers'
    },
    {
      '1': 'has_plaintext_predecessor',
      '3': 8,
      '4': 1,
      '5': 8,
      '10': 'hasPlaintextPredecessor'
    },
    {
      '1': 'predecessor_display_name',
      '3': 9,
      '4': 1,
      '5': 9,
      '10': 'predecessorDisplayName'
    },
    {'1': 'cipher_version', '3': 10, '4': 1, '5': 9, '10': 'cipherVersion'},
    {
      '1': 'migration_progress',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.EncryptionMigrationProgress',
      '10': 'migrationProgress'
    },
    {
      '1': 'legacy_skill_recovery_row_count',
      '3': 12,
      '4': 1,
      '5': 5,
      '10': 'legacySkillRecoveryRowCount'
    },
    {
      '1': 'locked_automation_failures',
      '3': 13,
      '4': 1,
      '5': 3,
      '10': 'lockedAutomationFailures'
    },
    {'1': 'honesty_notice', '3': 14, '4': 1, '5': 9, '10': 'honestyNotice'},
  ],
};

/// Descriptor for `DatabaseSecurityStatus`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List databaseSecurityStatusDescriptor = $convert.base64Decode(
    'ChZEYXRhYmFzZVNlY3VyaXR5U3RhdHVzEkoKD2xpZmVjeWNsZV9zdGF0ZRgBIAEoDjIhLnR1cm'
    'luZy52MS5EYXRhYmFzZUxpZmVjeWNsZVN0YXRlUg5saWZlY3ljbGVTdGF0ZRInCg9lbmNyeXB0'
    'aW9uX21vZGUYAiABKAlSDmVuY3J5cHRpb25Nb2RlEkQKDWxvY2tlZF9yZWFzb24YAyABKA4yHy'
    '50dXJpbmcudjEuRGF0YWJhc2VMb2NrZWRSZWFzb25SDGxvY2tlZFJlYXNvbhI/Cg1jdXN0b2R5'
    'X2NsYXNzGAQgASgOMhoudHVyaW5nLnYxLktleUN1c3RvZHlDbGFzc1IMY3VzdG9keUNsYXNzEl'
    'UKFmV4dGVybmFsX3dyYXBwZXJfc3RhdGUYBSABKA4yHy50dXJpbmcudjEuRXh0ZXJuYWxXcmFw'
    'cGVyU3RhdGVSFGV4dGVybmFsV3JhcHBlclN0YXRlEi8KE3JldGlyZW1lbnRfZWxpZ2libGUYBi'
    'ABKAhSEnJldGlyZW1lbnRFbGlnaWJsZRIvChNyZXRpcmVtZW50X2Jsb2NrZXJzGAcgAygJUhJy'
    'ZXRpcmVtZW50QmxvY2tlcnMSOgoZaGFzX3BsYWludGV4dF9wcmVkZWNlc3NvchgIIAEoCFIXaG'
    'FzUGxhaW50ZXh0UHJlZGVjZXNzb3ISOAoYcHJlZGVjZXNzb3JfZGlzcGxheV9uYW1lGAkgASgJ'
    'UhZwcmVkZWNlc3NvckRpc3BsYXlOYW1lEiUKDmNpcGhlcl92ZXJzaW9uGAogASgJUg1jaXBoZX'
    'JWZXJzaW9uElUKEm1pZ3JhdGlvbl9wcm9ncmVzcxgLIAEoCzImLnR1cmluZy52MS5FbmNyeXB0'
    'aW9uTWlncmF0aW9uUHJvZ3Jlc3NSEW1pZ3JhdGlvblByb2dyZXNzEkQKH2xlZ2FjeV9za2lsbF'
    '9yZWNvdmVyeV9yb3dfY291bnQYDCABKAVSG2xlZ2FjeVNraWxsUmVjb3ZlcnlSb3dDb3VudBI8'
    'Chpsb2NrZWRfYXV0b21hdGlvbl9mYWlsdXJlcxgNIAEoA1IYbG9ja2VkQXV0b21hdGlvbkZhaW'
    'x1cmVzEiUKDmhvbmVzdHlfbm90aWNlGA4gASgJUg1ob25lc3R5Tm90aWNl');

@$core.Deprecated('Use wrappedKeyEnvelopeDescriptor instead')
const WrappedKeyEnvelope$json = {
  '1': 'WrappedKeyEnvelope',
  '2': [
    {'1': 'format_version', '3': 1, '4': 1, '5': 5, '10': 'formatVersion'},
    {'1': 'kek_id', '3': 2, '4': 1, '5': 9, '10': 'kekId'},
    {
      '1': 'custody_class',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.KeyCustodyClass',
      '10': 'custodyClass'
    },
    {
      '1': 'external_wrapper_state',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ExternalWrapperState',
      '10': 'externalWrapperState'
    },
    {'1': 'algorithm', '3': 5, '4': 1, '5': 9, '10': 'algorithm'},
    {'1': 'wrapped_dek_b64', '3': 6, '4': 1, '5': 9, '10': 'wrappedDekB64'},
    {'1': 'dek_fingerprint', '3': 7, '4': 1, '5': 9, '10': 'dekFingerprint'},
    {'1': 'created_at', '3': 8, '4': 1, '5': 9, '10': 'createdAt'},
    {'1': 'rotated_at', '3': 9, '4': 1, '5': 9, '10': 'rotatedAt'},
  ],
};

/// Descriptor for `WrappedKeyEnvelope`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List wrappedKeyEnvelopeDescriptor = $convert.base64Decode(
    'ChJXcmFwcGVkS2V5RW52ZWxvcGUSJQoOZm9ybWF0X3ZlcnNpb24YASABKAVSDWZvcm1hdFZlcn'
    'Npb24SFQoGa2VrX2lkGAIgASgJUgVrZWtJZBI/Cg1jdXN0b2R5X2NsYXNzGAMgASgOMhoudHVy'
    'aW5nLnYxLktleUN1c3RvZHlDbGFzc1IMY3VzdG9keUNsYXNzElUKFmV4dGVybmFsX3dyYXBwZX'
    'Jfc3RhdGUYBCABKA4yHy50dXJpbmcudjEuRXh0ZXJuYWxXcmFwcGVyU3RhdGVSFGV4dGVybmFs'
    'V3JhcHBlclN0YXRlEhwKCWFsZ29yaXRobRgFIAEoCVIJYWxnb3JpdGhtEiYKD3dyYXBwZWRfZG'
    'VrX2I2NBgGIAEoCVINd3JhcHBlZERla0I2NBInCg9kZWtfZmluZ2VycHJpbnQYByABKAlSDmRl'
    'a0ZpbmdlcnByaW50Eh0KCmNyZWF0ZWRfYXQYCCABKAlSCWNyZWF0ZWRBdBIdCgpyb3RhdGVkX2'
    'F0GAkgASgJUglyb3RhdGVkQXQ=');

@$core.Deprecated('Use getDatabaseSecurityStatusRequestDescriptor instead')
const GetDatabaseSecurityStatusRequest$json = {
  '1': 'GetDatabaseSecurityStatusRequest',
};

/// Descriptor for `GetDatabaseSecurityStatusRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getDatabaseSecurityStatusRequestDescriptor =
    $convert.base64Decode('CiBHZXREYXRhYmFzZVNlY3VyaXR5U3RhdHVzUmVxdWVzdA==');

@$core.Deprecated('Use fetchWrapperRequestDescriptor instead')
const FetchWrapperRequest$json = {
  '1': 'FetchWrapperRequest',
};

/// Descriptor for `FetchWrapperRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List fetchWrapperRequestDescriptor =
    $convert.base64Decode('ChNGZXRjaFdyYXBwZXJSZXF1ZXN0');

@$core.Deprecated('Use fetchWrapperResponseDescriptor instead')
const FetchWrapperResponse$json = {
  '1': 'FetchWrapperResponse',
  '2': [
    {'1': 'present', '3': 1, '4': 1, '5': 8, '10': 'present'},
    {
      '1': 'envelope',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.WrappedKeyEnvelope',
      '10': 'envelope'
    },
  ],
};

/// Descriptor for `FetchWrapperResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List fetchWrapperResponseDescriptor = $convert.base64Decode(
    'ChRGZXRjaFdyYXBwZXJSZXNwb25zZRIYCgdwcmVzZW50GAEgASgIUgdwcmVzZW50EjkKCGVudm'
    'Vsb3BlGAIgASgLMh0udHVyaW5nLnYxLldyYXBwZWRLZXlFbnZlbG9wZVIIZW52ZWxvcGU=');

@$core.Deprecated('Use storeWrapperRequestDescriptor instead')
const StoreWrapperRequest$json = {
  '1': 'StoreWrapperRequest',
  '2': [
    {
      '1': 'envelope',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.WrappedKeyEnvelope',
      '10': 'envelope'
    },
    {'1': 'staging_rotation', '3': 2, '4': 1, '5': 8, '10': 'stagingRotation'},
    {'1': 'commit_rotation', '3': 3, '4': 1, '5': 8, '10': 'commitRotation'},
  ],
};

/// Descriptor for `StoreWrapperRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List storeWrapperRequestDescriptor = $convert.base64Decode(
    'ChNTdG9yZVdyYXBwZXJSZXF1ZXN0EjkKCGVudmVsb3BlGAEgASgLMh0udHVyaW5nLnYxLldyYX'
    'BwZWRLZXlFbnZlbG9wZVIIZW52ZWxvcGUSKQoQc3RhZ2luZ19yb3RhdGlvbhgCIAEoCFIPc3Rh'
    'Z2luZ1JvdGF0aW9uEicKD2NvbW1pdF9yb3RhdGlvbhgDIAEoCFIOY29tbWl0Um90YXRpb24=');

@$core.Deprecated('Use storeWrapperResponseDescriptor instead')
const StoreWrapperResponse$json = {
  '1': 'StoreWrapperResponse',
  '2': [
    {'1': 'stored', '3': 1, '4': 1, '5': 8, '10': 'stored'},
    {'1': 'committed', '3': 2, '4': 1, '5': 8, '10': 'committed'},
  ],
};

/// Descriptor for `StoreWrapperResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List storeWrapperResponseDescriptor = $convert.base64Decode(
    'ChRTdG9yZVdyYXBwZXJSZXNwb25zZRIWCgZzdG9yZWQYASABKAhSBnN0b3JlZBIcCgljb21taX'
    'R0ZWQYAiABKAhSCWNvbW1pdHRlZA==');

@$core.Deprecated('Use unlockDatabaseRequestDescriptor instead')
const UnlockDatabaseRequest$json = {
  '1': 'UnlockDatabaseRequest',
  '2': [
    {'1': 'dek', '3': 1, '4': 1, '5': 12, '10': 'dek'},
  ],
};

/// Descriptor for `UnlockDatabaseRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List unlockDatabaseRequestDescriptor = $convert
    .base64Decode('ChVVbmxvY2tEYXRhYmFzZVJlcXVlc3QSEAoDZGVrGAEgASgMUgNkZWs=');

@$core.Deprecated('Use unlockDatabaseResponseDescriptor instead')
const UnlockDatabaseResponse$json = {
  '1': 'UnlockDatabaseResponse',
  '2': [
    {
      '1': 'status',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.DatabaseSecurityStatus',
      '10': 'status'
    },
  ],
};

/// Descriptor for `UnlockDatabaseResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List unlockDatabaseResponseDescriptor =
    $convert.base64Decode(
        'ChZVbmxvY2tEYXRhYmFzZVJlc3BvbnNlEjkKBnN0YXR1cxgBIAEoCzIhLnR1cmluZy52MS5EYX'
        'RhYmFzZVNlY3VyaXR5U3RhdHVzUgZzdGF0dXM=');

@$core.Deprecated('Use startEncryptionMigrationRequestDescriptor instead')
const StartEncryptionMigrationRequest$json = {
  '1': 'StartEncryptionMigrationRequest',
  '2': [
    {
      '1': 'direction',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.EncryptionMigrationDirection',
      '10': 'direction'
    },
    {'1': 'new_dek', '3': 2, '4': 1, '5': 12, '10': 'newDek'},
    {
      '1': 'new_wrapper',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.WrappedKeyEnvelope',
      '10': 'newWrapper'
    },
    {
      '1': 'acknowledge_existing_encrypted_backups',
      '3': 4,
      '4': 1,
      '5': 8,
      '10': 'acknowledgeExistingEncryptedBackups'
    },
  ],
};

/// Descriptor for `StartEncryptionMigrationRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List startEncryptionMigrationRequestDescriptor = $convert.base64Decode(
    'Ch9TdGFydEVuY3J5cHRpb25NaWdyYXRpb25SZXF1ZXN0EkUKCWRpcmVjdGlvbhgBIAEoDjInLn'
    'R1cmluZy52MS5FbmNyeXB0aW9uTWlncmF0aW9uRGlyZWN0aW9uUglkaXJlY3Rpb24SFwoHbmV3'
    'X2RlaxgCIAEoDFIGbmV3RGVrEj4KC25ld193cmFwcGVyGAMgASgLMh0udHVyaW5nLnYxLldyYX'
    'BwZWRLZXlFbnZlbG9wZVIKbmV3V3JhcHBlchJTCiZhY2tub3dsZWRnZV9leGlzdGluZ19lbmNy'
    'eXB0ZWRfYmFja3VwcxgEIAEoCFIjYWNrbm93bGVkZ2VFeGlzdGluZ0VuY3J5cHRlZEJhY2t1cH'
    'M=');

@$core.Deprecated('Use startEncryptionMigrationResponseDescriptor instead')
const StartEncryptionMigrationResponse$json = {
  '1': 'StartEncryptionMigrationResponse',
  '2': [
    {
      '1': 'status',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.DatabaseSecurityStatus',
      '10': 'status'
    },
  ],
};

/// Descriptor for `StartEncryptionMigrationResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List startEncryptionMigrationResponseDescriptor =
    $convert.base64Decode(
        'CiBTdGFydEVuY3J5cHRpb25NaWdyYXRpb25SZXNwb25zZRI5CgZzdGF0dXMYASABKAsyIS50dX'
        'JpbmcudjEuRGF0YWJhc2VTZWN1cml0eVN0YXR1c1IGc3RhdHVz');

@$core.Deprecated('Use cancelEncryptionMigrationRequestDescriptor instead')
const CancelEncryptionMigrationRequest$json = {
  '1': 'CancelEncryptionMigrationRequest',
};

/// Descriptor for `CancelEncryptionMigrationRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List cancelEncryptionMigrationRequestDescriptor =
    $convert.base64Decode('CiBDYW5jZWxFbmNyeXB0aW9uTWlncmF0aW9uUmVxdWVzdA==');

@$core.Deprecated('Use cancelEncryptionMigrationResponseDescriptor instead')
const CancelEncryptionMigrationResponse$json = {
  '1': 'CancelEncryptionMigrationResponse',
  '2': [
    {'1': 'cancelled', '3': 1, '4': 1, '5': 8, '10': 'cancelled'},
    {
      '1': 'status',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.DatabaseSecurityStatus',
      '10': 'status'
    },
  ],
};

/// Descriptor for `CancelEncryptionMigrationResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List cancelEncryptionMigrationResponseDescriptor =
    $convert.base64Decode(
        'CiFDYW5jZWxFbmNyeXB0aW9uTWlncmF0aW9uUmVzcG9uc2USHAoJY2FuY2VsbGVkGAEgASgIUg'
        'ljYW5jZWxsZWQSOQoGc3RhdHVzGAIgASgLMiEudHVyaW5nLnYxLkRhdGFiYXNlU2VjdXJpdHlT'
        'dGF0dXNSBnN0YXR1cw==');

@$core.Deprecated('Use managedArtifactEntryDescriptor instead')
const ManagedArtifactEntry$json = {
  '1': 'ManagedArtifactEntry',
  '2': [
    {
      '1': 'artifact_class',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ArtifactInventoryClass',
      '10': 'artifactClass'
    },
    {'1': 'category', '3': 2, '4': 1, '5': 9, '10': 'category'},
    {'1': 'display_path', '3': 3, '4': 1, '5': 9, '10': 'displayPath'},
    {'1': 'size_bytes', '3': 4, '4': 1, '5': 3, '10': 'sizeBytes'},
    {'1': 'encrypted', '3': 5, '4': 1, '5': 8, '10': 'encrypted'},
    {
      '1': 'plaintext_readable',
      '3': 6,
      '4': 1,
      '5': 8,
      '10': 'plaintextReadable'
    },
    {'1': 'retires_with_dek', '3': 7, '4': 1, '5': 8, '10': 'retiresWithDek'},
    {'1': 'note', '3': 8, '4': 1, '5': 9, '10': 'note'},
  ],
};

/// Descriptor for `ManagedArtifactEntry`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List managedArtifactEntryDescriptor = $convert.base64Decode(
    'ChRNYW5hZ2VkQXJ0aWZhY3RFbnRyeRJICg5hcnRpZmFjdF9jbGFzcxgBIAEoDjIhLnR1cmluZy'
    '52MS5BcnRpZmFjdEludmVudG9yeUNsYXNzUg1hcnRpZmFjdENsYXNzEhoKCGNhdGVnb3J5GAIg'
    'ASgJUghjYXRlZ29yeRIhCgxkaXNwbGF5X3BhdGgYAyABKAlSC2Rpc3BsYXlQYXRoEh0KCnNpem'
    'VfYnl0ZXMYBCABKANSCXNpemVCeXRlcxIcCgllbmNyeXB0ZWQYBSABKAhSCWVuY3J5cHRlZBIt'
    'ChJwbGFpbnRleHRfcmVhZGFibGUYBiABKAhSEXBsYWludGV4dFJlYWRhYmxlEigKEHJldGlyZX'
    'Nfd2l0aF9kZWsYByABKAhSDnJldGlyZXNXaXRoRGVrEhIKBG5vdGUYCCABKAlSBG5vdGU=');

@$core.Deprecated('Use getArtifactInventoryRequestDescriptor instead')
const GetArtifactInventoryRequest$json = {
  '1': 'GetArtifactInventoryRequest',
};

/// Descriptor for `GetArtifactInventoryRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getArtifactInventoryRequestDescriptor =
    $convert.base64Decode('ChtHZXRBcnRpZmFjdEludmVudG9yeVJlcXVlc3Q=');

@$core.Deprecated('Use getArtifactInventoryResponseDescriptor instead')
const GetArtifactInventoryResponse$json = {
  '1': 'GetArtifactInventoryResponse',
  '2': [
    {
      '1': 'entries',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.ManagedArtifactEntry',
      '10': 'entries'
    },
    {'1': 'disclosures', '3': 2, '4': 3, '5': 9, '10': 'disclosures'},
    {
      '1': 'legacy_skill_recovery_rows',
      '3': 3,
      '4': 1,
      '5': 5,
      '10': 'legacySkillRecoveryRows'
    },
    {
      '1': 'has_readable_plaintext_predecessor',
      '3': 4,
      '4': 1,
      '5': 8,
      '10': 'hasReadablePlaintextPredecessor'
    },
  ],
};

/// Descriptor for `GetArtifactInventoryResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getArtifactInventoryResponseDescriptor = $convert.base64Decode(
    'ChxHZXRBcnRpZmFjdEludmVudG9yeVJlc3BvbnNlEjkKB2VudHJpZXMYASADKAsyHy50dXJpbm'
    'cudjEuTWFuYWdlZEFydGlmYWN0RW50cnlSB2VudHJpZXMSIAoLZGlzY2xvc3VyZXMYAiADKAlS'
    'C2Rpc2Nsb3N1cmVzEjsKGmxlZ2FjeV9za2lsbF9yZWNvdmVyeV9yb3dzGAMgASgFUhdsZWdhY3'
    'lTa2lsbFJlY292ZXJ5Um93cxJLCiJoYXNfcmVhZGFibGVfcGxhaW50ZXh0X3ByZWRlY2Vzc29y'
    'GAQgASgIUh9oYXNSZWFkYWJsZVBsYWludGV4dFByZWRlY2Vzc29y');

@$core.Deprecated('Use dropLegacySkillRecoveryRequestDescriptor instead')
const DropLegacySkillRecoveryRequest$json = {
  '1': 'DropLegacySkillRecoveryRequest',
  '2': [
    {
      '1': 'expected_row_count',
      '3': 1,
      '4': 1,
      '5': 5,
      '10': 'expectedRowCount'
    },
    {'1': 'confirmed', '3': 2, '4': 1, '5': 8, '10': 'confirmed'},
  ],
};

/// Descriptor for `DropLegacySkillRecoveryRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List dropLegacySkillRecoveryRequestDescriptor =
    $convert.base64Decode(
        'Ch5Ecm9wTGVnYWN5U2tpbGxSZWNvdmVyeVJlcXVlc3QSLAoSZXhwZWN0ZWRfcm93X2NvdW50GA'
        'EgASgFUhBleHBlY3RlZFJvd0NvdW50EhwKCWNvbmZpcm1lZBgCIAEoCFIJY29uZmlybWVk');

@$core.Deprecated('Use dropLegacySkillRecoveryResponseDescriptor instead')
const DropLegacySkillRecoveryResponse$json = {
  '1': 'DropLegacySkillRecoveryResponse',
  '2': [
    {'1': 'dropped_rows', '3': 1, '4': 1, '5': 5, '10': 'droppedRows'},
    {
      '1': 'verified_backup_id',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'verifiedBackupId'
    },
  ],
};

/// Descriptor for `DropLegacySkillRecoveryResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List dropLegacySkillRecoveryResponseDescriptor =
    $convert.base64Decode(
        'Ch9Ecm9wTGVnYWN5U2tpbGxSZWNvdmVyeVJlc3BvbnNlEiEKDGRyb3BwZWRfcm93cxgBIAEoBV'
        'ILZHJvcHBlZFJvd3MSLAoSdmVyaWZpZWRfYmFja3VwX2lkGAIgASgJUhB2ZXJpZmllZEJhY2t1'
        'cElk');

@$core.Deprecated('Use recoverFromKeyLossRequestDescriptor instead')
const RecoverFromKeyLossRequest$json = {
  '1': 'RecoverFromKeyLossRequest',
  '2': [
    {
      '1': 'action',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.KeyLossRecoveryAction',
      '10': 'action'
    },
    {'1': 'confirmed', '3': 2, '4': 1, '5': 8, '10': 'confirmed'},
    {
      '1': 'acknowledged_data_loss_window',
      '3': 3,
      '4': 1,
      '5': 8,
      '10': 'acknowledgedDataLossWindow'
    },
  ],
};

/// Descriptor for `RecoverFromKeyLossRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List recoverFromKeyLossRequestDescriptor = $convert.base64Decode(
    'ChlSZWNvdmVyRnJvbUtleUxvc3NSZXF1ZXN0EjgKBmFjdGlvbhgBIAEoDjIgLnR1cmluZy52MS'
    '5LZXlMb3NzUmVjb3ZlcnlBY3Rpb25SBmFjdGlvbhIcCgljb25maXJtZWQYAiABKAhSCWNvbmZp'
    'cm1lZBJBCh1hY2tub3dsZWRnZWRfZGF0YV9sb3NzX3dpbmRvdxgDIAEoCFIaYWNrbm93bGVkZ2'
    'VkRGF0YUxvc3NXaW5kb3c=');

@$core.Deprecated('Use recoverFromKeyLossResponseDescriptor instead')
const RecoverFromKeyLossResponse$json = {
  '1': 'RecoverFromKeyLossResponse',
  '2': [
    {
      '1': 'archived_unreadable_path',
      '3': 1,
      '4': 1,
      '5': 9,
      '10': 'archivedUnreadablePath'
    },
    {
      '1': 'status',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.DatabaseSecurityStatus',
      '10': 'status'
    },
  ],
};

/// Descriptor for `RecoverFromKeyLossResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List recoverFromKeyLossResponseDescriptor =
    $convert.base64Decode(
        'ChpSZWNvdmVyRnJvbUtleUxvc3NSZXNwb25zZRI4ChhhcmNoaXZlZF91bnJlYWRhYmxlX3BhdG'
        'gYASABKAlSFmFyY2hpdmVkVW5yZWFkYWJsZVBhdGgSOQoGc3RhdHVzGAIgASgLMiEudHVyaW5n'
        'LnYxLkRhdGFiYXNlU2VjdXJpdHlTdGF0dXNSBnN0YXR1cw==');

@$core.Deprecated('Use retireDatabaseRequestDescriptor instead')
const RetireDatabaseRequest$json = {
  '1': 'RetireDatabaseRequest',
  '2': [
    {'1': 'confirmed', '3': 1, '4': 1, '5': 8, '10': 'confirmed'},
    {
      '1': 'client_key_holder_quiesced',
      '3': 2,
      '4': 1,
      '5': 8,
      '10': 'clientKeyHolderQuiesced'
    },
    {
      '1': 'kek_destroyed_in_keystore',
      '3': 3,
      '4': 1,
      '5': 8,
      '10': 'kekDestroyedInKeystore'
    },
    {
      '1': 'remove_encrypted_files',
      '3': 4,
      '4': 1,
      '5': 8,
      '10': 'removeEncryptedFiles'
    },
    {'1': 'prepare_only', '3': 5, '4': 1, '5': 8, '10': 'prepareOnly'},
  ],
};

/// Descriptor for `RetireDatabaseRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List retireDatabaseRequestDescriptor = $convert.base64Decode(
    'ChVSZXRpcmVEYXRhYmFzZVJlcXVlc3QSHAoJY29uZmlybWVkGAEgASgIUgljb25maXJtZWQSOw'
    'oaY2xpZW50X2tleV9ob2xkZXJfcXVpZXNjZWQYAiABKAhSF2NsaWVudEtleUhvbGRlclF1aWVz'
    'Y2VkEjkKGWtla19kZXN0cm95ZWRfaW5fa2V5c3RvcmUYAyABKAhSFmtla0Rlc3Ryb3llZEluS2'
    'V5c3RvcmUSNAoWcmVtb3ZlX2VuY3J5cHRlZF9maWxlcxgEIAEoCFIUcmVtb3ZlRW5jcnlwdGVk'
    'RmlsZXMSIQoMcHJlcGFyZV9vbmx5GAUgASgIUgtwcmVwYXJlT25seQ==');

@$core.Deprecated('Use createManagedBackupRequestDescriptor instead')
const CreateManagedBackupRequest$json = {
  '1': 'CreateManagedBackupRequest',
};

/// Descriptor for `CreateManagedBackupRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createManagedBackupRequestDescriptor =
    $convert.base64Decode('ChpDcmVhdGVNYW5hZ2VkQmFja3VwUmVxdWVzdA==');

@$core.Deprecated('Use createManagedBackupResponseDescriptor instead')
const CreateManagedBackupResponse$json = {
  '1': 'CreateManagedBackupResponse',
  '2': [
    {'1': 'backup_id', '3': 1, '4': 1, '5': 9, '10': 'backupId'},
    {'1': 'encrypted', '3': 2, '4': 1, '5': 8, '10': 'encrypted'},
    {
      '1': 'database_size_bytes',
      '3': 3,
      '4': 1,
      '5': 3,
      '10': 'databaseSizeBytes'
    },
    {'1': 'database_sha256', '3': 4, '4': 1, '5': 9, '10': 'databaseSha256'},
    {'1': 'schema_version', '3': 5, '4': 1, '5': 9, '10': 'schemaVersion'},
  ],
};

/// Descriptor for `CreateManagedBackupResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createManagedBackupResponseDescriptor = $convert.base64Decode(
    'ChtDcmVhdGVNYW5hZ2VkQmFja3VwUmVzcG9uc2USGwoJYmFja3VwX2lkGAEgASgJUghiYWNrdX'
    'BJZBIcCgllbmNyeXB0ZWQYAiABKAhSCWVuY3J5cHRlZBIuChNkYXRhYmFzZV9zaXplX2J5dGVz'
    'GAMgASgDUhFkYXRhYmFzZVNpemVCeXRlcxInCg9kYXRhYmFzZV9zaGEyNTYYBCABKAlSDmRhdG'
    'FiYXNlU2hhMjU2EiUKDnNjaGVtYV92ZXJzaW9uGAUgASgJUg1zY2hlbWFWZXJzaW9u');

@$core.Deprecated('Use destroyPlaintextPredecessorsRequestDescriptor instead')
const DestroyPlaintextPredecessorsRequest$json = {
  '1': 'DestroyPlaintextPredecessorsRequest',
  '2': [
    {'1': 'confirmed', '3': 1, '4': 1, '5': 8, '10': 'confirmed'},
  ],
};

/// Descriptor for `DestroyPlaintextPredecessorsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List destroyPlaintextPredecessorsRequestDescriptor =
    $convert.base64Decode(
        'CiNEZXN0cm95UGxhaW50ZXh0UHJlZGVjZXNzb3JzUmVxdWVzdBIcCgljb25maXJtZWQYASABKA'
        'hSCWNvbmZpcm1lZA==');

@$core.Deprecated('Use destroyPlaintextPredecessorsResponseDescriptor instead')
const DestroyPlaintextPredecessorsResponse$json = {
  '1': 'DestroyPlaintextPredecessorsResponse',
  '2': [
    {'1': 'removed_paths', '3': 1, '4': 3, '5': 9, '10': 'removedPaths'},
    {
      '1': 'status',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.DatabaseSecurityStatus',
      '10': 'status'
    },
  ],
};

/// Descriptor for `DestroyPlaintextPredecessorsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List destroyPlaintextPredecessorsResponseDescriptor =
    $convert.base64Decode(
        'CiREZXN0cm95UGxhaW50ZXh0UHJlZGVjZXNzb3JzUmVzcG9uc2USIwoNcmVtb3ZlZF9wYXRocx'
        'gBIAMoCVIMcmVtb3ZlZFBhdGhzEjkKBnN0YXR1cxgCIAEoCzIhLnR1cmluZy52MS5EYXRhYmFz'
        'ZVNlY3VyaXR5U3RhdHVzUgZzdGF0dXM=');

@$core.Deprecated('Use databaseRetirementReceiptDescriptor instead')
const DatabaseRetirementReceipt$json = {
  '1': 'DatabaseRetirementReceipt',
  '2': [
    {'1': 'retired_at', '3': 1, '4': 1, '5': 9, '10': 'retiredAt'},
    {
      '1': 'custody_class',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.KeyCustodyClass',
      '10': 'custodyClass'
    },
    {
      '1': 'zero_live_key_holders',
      '3': 3,
      '4': 1,
      '5': 8,
      '10': 'zeroLiveKeyHolders'
    },
    {
      '1': 'client_key_holder_quiesced',
      '3': 4,
      '4': 1,
      '5': 8,
      '10': 'clientKeyHolderQuiesced'
    },
    {
      '1': 'destroyed_wrappers',
      '3': 5,
      '4': 3,
      '5': 9,
      '10': 'destroyedWrappers'
    },
    {
      '1': 'retired_managed_artifacts',
      '3': 6,
      '4': 3,
      '5': 9,
      '10': 'retiredManagedArtifacts'
    },
    {
      '1': 'disclosed_external_artifacts',
      '3': 7,
      '4': 3,
      '5': 9,
      '10': 'disclosedExternalArtifacts'
    },
    {
      '1': 'residual_storage_bytes',
      '3': 8,
      '4': 1,
      '5': 3,
      '10': 'residualStorageBytes'
    },
    {'1': 'honesty_notice', '3': 9, '4': 1, '5': 9, '10': 'honestyNotice'},
  ],
};

/// Descriptor for `DatabaseRetirementReceipt`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List databaseRetirementReceiptDescriptor = $convert.base64Decode(
    'ChlEYXRhYmFzZVJldGlyZW1lbnRSZWNlaXB0Eh0KCnJldGlyZWRfYXQYASABKAlSCXJldGlyZW'
    'RBdBI/Cg1jdXN0b2R5X2NsYXNzGAIgASgOMhoudHVyaW5nLnYxLktleUN1c3RvZHlDbGFzc1IM'
    'Y3VzdG9keUNsYXNzEjEKFXplcm9fbGl2ZV9rZXlfaG9sZGVycxgDIAEoCFISemVyb0xpdmVLZX'
    'lIb2xkZXJzEjsKGmNsaWVudF9rZXlfaG9sZGVyX3F1aWVzY2VkGAQgASgIUhdjbGllbnRLZXlI'
    'b2xkZXJRdWllc2NlZBItChJkZXN0cm95ZWRfd3JhcHBlcnMYBSADKAlSEWRlc3Ryb3llZFdyYX'
    'BwZXJzEjoKGXJldGlyZWRfbWFuYWdlZF9hcnRpZmFjdHMYBiADKAlSF3JldGlyZWRNYW5hZ2Vk'
    'QXJ0aWZhY3RzEkAKHGRpc2Nsb3NlZF9leHRlcm5hbF9hcnRpZmFjdHMYByADKAlSGmRpc2Nsb3'
    'NlZEV4dGVybmFsQXJ0aWZhY3RzEjQKFnJlc2lkdWFsX3N0b3JhZ2VfYnl0ZXMYCCABKANSFHJl'
    'c2lkdWFsU3RvcmFnZUJ5dGVzEiUKDmhvbmVzdHlfbm90aWNlGAkgASgJUg1ob25lc3R5Tm90aW'
    'Nl');

@$core.Deprecated('Use retireDatabaseResponseDescriptor instead')
const RetireDatabaseResponse$json = {
  '1': 'RetireDatabaseResponse',
  '2': [
    {
      '1': 'receipt',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.DatabaseRetirementReceipt',
      '10': 'receipt'
    },
    {
      '1': 'status',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.DatabaseSecurityStatus',
      '10': 'status'
    },
  ],
};

/// Descriptor for `RetireDatabaseResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List retireDatabaseResponseDescriptor = $convert.base64Decode(
    'ChZSZXRpcmVEYXRhYmFzZVJlc3BvbnNlEj4KB3JlY2VpcHQYASABKAsyJC50dXJpbmcudjEuRG'
    'F0YWJhc2VSZXRpcmVtZW50UmVjZWlwdFIHcmVjZWlwdBI5CgZzdGF0dXMYAiABKAsyIS50dXJp'
    'bmcudjEuRGF0YWJhc2VTZWN1cml0eVN0YXR1c1IGc3RhdHVz');
