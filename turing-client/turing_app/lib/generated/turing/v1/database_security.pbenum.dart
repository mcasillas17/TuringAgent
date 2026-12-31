// This is a generated file - do not edit.
//
// Generated from turing/v1/database_security.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// Orchestrator database encryption lifecycle state (TUR-022).
class DatabaseLifecycleState extends $pb.ProtobufEnum {
  static const DatabaseLifecycleState DATABASE_LIFECYCLE_STATE_UNSPECIFIED =
      DatabaseLifecycleState._(
          0, _omitEnumNames ? '' : 'DATABASE_LIFECYCLE_STATE_UNSPECIFIED');
  static const DatabaseLifecycleState DATABASE_LIFECYCLE_STATE_OPEN =
      DatabaseLifecycleState._(
          1, _omitEnumNames ? '' : 'DATABASE_LIFECYCLE_STATE_OPEN');
  static const DatabaseLifecycleState DATABASE_LIFECYCLE_STATE_LOCKED =
      DatabaseLifecycleState._(
          2, _omitEnumNames ? '' : 'DATABASE_LIFECYCLE_STATE_LOCKED');
  static const DatabaseLifecycleState DATABASE_LIFECYCLE_STATE_MIGRATING =
      DatabaseLifecycleState._(
          3, _omitEnumNames ? '' : 'DATABASE_LIFECYCLE_STATE_MIGRATING');
  static const DatabaseLifecycleState DATABASE_LIFECYCLE_STATE_RETIRING =
      DatabaseLifecycleState._(
          4, _omitEnumNames ? '' : 'DATABASE_LIFECYCLE_STATE_RETIRING');
  static const DatabaseLifecycleState DATABASE_LIFECYCLE_STATE_RETIRED =
      DatabaseLifecycleState._(
          5, _omitEnumNames ? '' : 'DATABASE_LIFECYCLE_STATE_RETIRED');

  static const $core.List<DatabaseLifecycleState> values =
      <DatabaseLifecycleState>[
    DATABASE_LIFECYCLE_STATE_UNSPECIFIED,
    DATABASE_LIFECYCLE_STATE_OPEN,
    DATABASE_LIFECYCLE_STATE_LOCKED,
    DATABASE_LIFECYCLE_STATE_MIGRATING,
    DATABASE_LIFECYCLE_STATE_RETIRING,
    DATABASE_LIFECYCLE_STATE_RETIRED,
  ];

  static final $core.List<DatabaseLifecycleState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static DatabaseLifecycleState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const DatabaseLifecycleState._(super.value, super.name);
}

/// Explicit non-destructive lock/recovery classification (TUR-022 G5).
class DatabaseLockedReason extends $pb.ProtobufEnum {
  static const DatabaseLockedReason DATABASE_LOCKED_REASON_UNSPECIFIED =
      DatabaseLockedReason._(
          0, _omitEnumNames ? '' : 'DATABASE_LOCKED_REASON_UNSPECIFIED');
  static const DatabaseLockedReason DATABASE_LOCKED_REASON_NONE =
      DatabaseLockedReason._(
          1, _omitEnumNames ? '' : 'DATABASE_LOCKED_REASON_NONE');
  static const DatabaseLockedReason DATABASE_LOCKED_REASON_AWAITING_UNLOCK =
      DatabaseLockedReason._(
          2, _omitEnumNames ? '' : 'DATABASE_LOCKED_REASON_AWAITING_UNLOCK');
  static const DatabaseLockedReason
      DATABASE_LOCKED_REASON_KEYSTORE_UNAVAILABLE = DatabaseLockedReason._(3,
          _omitEnumNames ? '' : 'DATABASE_LOCKED_REASON_KEYSTORE_UNAVAILABLE');
  static const DatabaseLockedReason DATABASE_LOCKED_REASON_KEY_LOSS =
      DatabaseLockedReason._(
          4, _omitEnumNames ? '' : 'DATABASE_LOCKED_REASON_KEY_LOSS');
  static const DatabaseLockedReason DATABASE_LOCKED_REASON_WRONG_KEY =
      DatabaseLockedReason._(
          5, _omitEnumNames ? '' : 'DATABASE_LOCKED_REASON_WRONG_KEY');
  static const DatabaseLockedReason DATABASE_LOCKED_REASON_WRAPPER_CORRUPT =
      DatabaseLockedReason._(
          6, _omitEnumNames ? '' : 'DATABASE_LOCKED_REASON_WRAPPER_CORRUPT');

  static const $core.List<DatabaseLockedReason> values = <DatabaseLockedReason>[
    DATABASE_LOCKED_REASON_UNSPECIFIED,
    DATABASE_LOCKED_REASON_NONE,
    DATABASE_LOCKED_REASON_AWAITING_UNLOCK,
    DATABASE_LOCKED_REASON_KEYSTORE_UNAVAILABLE,
    DATABASE_LOCKED_REASON_KEY_LOSS,
    DATABASE_LOCKED_REASON_WRONG_KEY,
    DATABASE_LOCKED_REASON_WRAPPER_CORRUPT,
  ];

  static final $core.List<DatabaseLockedReason?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 6);
  static DatabaseLockedReason? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const DatabaseLockedReason._(super.value, super.name);
}

/// Platform key-encryption-key (KEK) custody class. Defaults closed to
/// ENCRYPTION_ONLY when unknown, synced, escrowed, exportable, or unproved.
class KeyCustodyClass extends $pb.ProtobufEnum {
  static const KeyCustodyClass KEY_CUSTODY_CLASS_UNSPECIFIED =
      KeyCustodyClass._(
          0, _omitEnumNames ? '' : 'KEY_CUSTODY_CLASS_UNSPECIFIED');
  static const KeyCustodyClass KEY_CUSTODY_CLASS_ENCRYPTION_ONLY =
      KeyCustodyClass._(
          1, _omitEnumNames ? '' : 'KEY_CUSTODY_CLASS_ENCRYPTION_ONLY');
  static const KeyCustodyClass KEY_CUSTODY_CLASS_RETIREMENT_ELIGIBLE =
      KeyCustodyClass._(
          2, _omitEnumNames ? '' : 'KEY_CUSTODY_CLASS_RETIREMENT_ELIGIBLE');

  static const $core.List<KeyCustodyClass> values = <KeyCustodyClass>[
    KEY_CUSTODY_CLASS_UNSPECIFIED,
    KEY_CUSTODY_CLASS_ENCRYPTION_ONLY,
    KEY_CUSTODY_CLASS_RETIREMENT_ELIGIBLE,
  ];

  static final $core.List<KeyCustodyClass?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static KeyCustodyClass? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const KeyCustodyClass._(super.value, super.name);
}

/// Whether external/synced/escrowed wrapper copies are known not to exist.
/// UNKNOWN blocks cryptographic retirement fail-closed.
class ExternalWrapperState extends $pb.ProtobufEnum {
  static const ExternalWrapperState EXTERNAL_WRAPPER_STATE_UNSPECIFIED =
      ExternalWrapperState._(
          0, _omitEnumNames ? '' : 'EXTERNAL_WRAPPER_STATE_UNSPECIFIED');
  static const ExternalWrapperState EXTERNAL_WRAPPER_STATE_UNKNOWN =
      ExternalWrapperState._(
          1, _omitEnumNames ? '' : 'EXTERNAL_WRAPPER_STATE_UNKNOWN');
  static const ExternalWrapperState EXTERNAL_WRAPPER_STATE_NONE_CONFIRMED =
      ExternalWrapperState._(
          2, _omitEnumNames ? '' : 'EXTERNAL_WRAPPER_STATE_NONE_CONFIRMED');
  static const ExternalWrapperState
      EXTERNAL_WRAPPER_STATE_RECOVERABLE_EXTERNAL_EXISTS =
      ExternalWrapperState._(
          3,
          _omitEnumNames
              ? ''
              : 'EXTERNAL_WRAPPER_STATE_RECOVERABLE_EXTERNAL_EXISTS');

  static const $core.List<ExternalWrapperState> values = <ExternalWrapperState>[
    EXTERNAL_WRAPPER_STATE_UNSPECIFIED,
    EXTERNAL_WRAPPER_STATE_UNKNOWN,
    EXTERNAL_WRAPPER_STATE_NONE_CONFIRMED,
    EXTERNAL_WRAPPER_STATE_RECOVERABLE_EXTERNAL_EXISTS,
  ];

  static final $core.List<ExternalWrapperState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static ExternalWrapperState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ExternalWrapperState._(super.value, super.name);
}

class EncryptionMigrationDirection extends $pb.ProtobufEnum {
  static const EncryptionMigrationDirection
      ENCRYPTION_MIGRATION_DIRECTION_UNSPECIFIED =
      EncryptionMigrationDirection._(0,
          _omitEnumNames ? '' : 'ENCRYPTION_MIGRATION_DIRECTION_UNSPECIFIED');
  static const EncryptionMigrationDirection
      ENCRYPTION_MIGRATION_DIRECTION_ENCRYPT = EncryptionMigrationDirection._(
          1, _omitEnumNames ? '' : 'ENCRYPTION_MIGRATION_DIRECTION_ENCRYPT');
  static const EncryptionMigrationDirection
      ENCRYPTION_MIGRATION_DIRECTION_ROTATE_DEK =
      EncryptionMigrationDirection._(
          2, _omitEnumNames ? '' : 'ENCRYPTION_MIGRATION_DIRECTION_ROTATE_DEK');
  static const EncryptionMigrationDirection
      ENCRYPTION_MIGRATION_DIRECTION_ROLLBACK = EncryptionMigrationDirection._(
          3, _omitEnumNames ? '' : 'ENCRYPTION_MIGRATION_DIRECTION_ROLLBACK');

  static const $core.List<EncryptionMigrationDirection> values =
      <EncryptionMigrationDirection>[
    ENCRYPTION_MIGRATION_DIRECTION_UNSPECIFIED,
    ENCRYPTION_MIGRATION_DIRECTION_ENCRYPT,
    ENCRYPTION_MIGRATION_DIRECTION_ROTATE_DEK,
    ENCRYPTION_MIGRATION_DIRECTION_ROLLBACK,
  ];

  static final $core.List<EncryptionMigrationDirection?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static EncryptionMigrationDirection? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const EncryptionMigrationDirection._(super.value, super.name);
}

class ArtifactInventoryClass extends $pb.ProtobufEnum {
  static const ArtifactInventoryClass ARTIFACT_INVENTORY_CLASS_UNSPECIFIED =
      ArtifactInventoryClass._(
          0, _omitEnumNames ? '' : 'ARTIFACT_INVENTORY_CLASS_UNSPECIFIED');
  static const ArtifactInventoryClass
      ARTIFACT_INVENTORY_CLASS_MANAGED_DATABASE = ArtifactInventoryClass._(
          1, _omitEnumNames ? '' : 'ARTIFACT_INVENTORY_CLASS_MANAGED_DATABASE');
  static const ArtifactInventoryClass ARTIFACT_INVENTORY_CLASS_MANAGED_WRAPPER =
      ArtifactInventoryClass._(
          2, _omitEnumNames ? '' : 'ARTIFACT_INVENTORY_CLASS_MANAGED_WRAPPER');
  static const ArtifactInventoryClass
      ARTIFACT_INVENTORY_CLASS_DISCLOSED_EXTERNAL = ArtifactInventoryClass._(3,
          _omitEnumNames ? '' : 'ARTIFACT_INVENTORY_CLASS_DISCLOSED_EXTERNAL');

  static const $core.List<ArtifactInventoryClass> values =
      <ArtifactInventoryClass>[
    ARTIFACT_INVENTORY_CLASS_UNSPECIFIED,
    ARTIFACT_INVENTORY_CLASS_MANAGED_DATABASE,
    ARTIFACT_INVENTORY_CLASS_MANAGED_WRAPPER,
    ARTIFACT_INVENTORY_CLASS_DISCLOSED_EXTERNAL,
  ];

  static final $core.List<ArtifactInventoryClass?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static ArtifactInventoryClass? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ArtifactInventoryClass._(super.value, super.name);
}

class KeyLossRecoveryAction extends $pb.ProtobufEnum {
  static const KeyLossRecoveryAction KEY_LOSS_RECOVERY_ACTION_UNSPECIFIED =
      KeyLossRecoveryAction._(
          0, _omitEnumNames ? '' : 'KEY_LOSS_RECOVERY_ACTION_UNSPECIFIED');
  static const KeyLossRecoveryAction
      KEY_LOSS_RECOVERY_ACTION_PROMOTE_PREDECESSOR = KeyLossRecoveryAction._(1,
          _omitEnumNames ? '' : 'KEY_LOSS_RECOVERY_ACTION_PROMOTE_PREDECESSOR');
  static const KeyLossRecoveryAction
      KEY_LOSS_RECOVERY_ACTION_CREATE_FRESH_DATABASE = KeyLossRecoveryAction._(
          2,
          _omitEnumNames
              ? ''
              : 'KEY_LOSS_RECOVERY_ACTION_CREATE_FRESH_DATABASE');

  static const $core.List<KeyLossRecoveryAction> values =
      <KeyLossRecoveryAction>[
    KEY_LOSS_RECOVERY_ACTION_UNSPECIFIED,
    KEY_LOSS_RECOVERY_ACTION_PROMOTE_PREDECESSOR,
    KEY_LOSS_RECOVERY_ACTION_CREATE_FRESH_DATABASE,
  ];

  static final $core.List<KeyLossRecoveryAction?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static KeyLossRecoveryAction? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const KeyLossRecoveryAction._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
