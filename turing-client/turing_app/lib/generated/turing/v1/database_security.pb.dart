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

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;

import 'database_security.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'database_security.pbenum.dart';

class EncryptionMigrationProgress extends $pb.GeneratedMessage {
  factory EncryptionMigrationProgress({
    $core.bool? active,
    EncryptionMigrationDirection? direction,
    $core.String? currentTable,
    $core.int? tablesCompleted,
    $core.int? tablesTotal,
    $fixnum.Int64? rowsCopied,
    $fixnum.Int64? batchesCompleted,
    $fixnum.Int64? adaptiveHalvings,
    $core.String? lastError,
  }) {
    final result = EncryptionMigrationProgress._();
    if (active != null) result.active = active;
    if (direction != null) result.direction = direction;
    if (currentTable != null) result.currentTable = currentTable;
    if (tablesCompleted != null) result.tablesCompleted = tablesCompleted;
    if (tablesTotal != null) result.tablesTotal = tablesTotal;
    if (rowsCopied != null) result.rowsCopied = rowsCopied;
    if (batchesCompleted != null) result.batchesCompleted = batchesCompleted;
    if (adaptiveHalvings != null) result.adaptiveHalvings = adaptiveHalvings;
    if (lastError != null) result.lastError = lastError;
    return result;
  }

  EncryptionMigrationProgress._();

  factory EncryptionMigrationProgress.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      EncryptionMigrationProgress()..mergeFromBuffer(data, registry);
  factory EncryptionMigrationProgress.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      EncryptionMigrationProgress()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'EncryptionMigrationProgress',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: EncryptionMigrationProgress.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'active')
    ..aE<EncryptionMigrationDirection>(2, _omitFieldNames ? '' : 'direction',
        enumValues: EncryptionMigrationDirection.values)
    ..aOS(3, _omitFieldNames ? '' : 'currentTable')
    ..aI(4, _omitFieldNames ? '' : 'tablesCompleted')
    ..aI(5, _omitFieldNames ? '' : 'tablesTotal')
    ..aInt64(6, _omitFieldNames ? '' : 'rowsCopied')
    ..aInt64(7, _omitFieldNames ? '' : 'batchesCompleted')
    ..aInt64(8, _omitFieldNames ? '' : 'adaptiveHalvings')
    ..aOS(9, _omitFieldNames ? '' : 'lastError')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EncryptionMigrationProgress clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  EncryptionMigrationProgress copyWith(
          void Function(EncryptionMigrationProgress) updates) =>
      super.copyWith(
              (message) => updates(message as EncryptionMigrationProgress))
          as EncryptionMigrationProgress;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use EncryptionMigrationProgress() / EncryptionMigrationProgress.new instead')
  static EncryptionMigrationProgress create() =>
      EncryptionMigrationProgress._();
  static $pb.GeneratedMessage $_createMessage() =>
      EncryptionMigrationProgress._();
  @$core.override
  EncryptionMigrationProgress createEmptyInstance() =>
      EncryptionMigrationProgress._();
  @$core.pragma('dart2js:noInline')
  static EncryptionMigrationProgress getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<EncryptionMigrationProgress>(
          EncryptionMigrationProgress.$_createMessage);
  static EncryptionMigrationProgress? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get active => $_getBF(0);
  @$pb.TagNumber(1)
  set active($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasActive() => $_has(0);
  @$pb.TagNumber(1)
  void clearActive() => $_clearField(1);

  @$pb.TagNumber(2)
  EncryptionMigrationDirection get direction => $_getN(1);
  @$pb.TagNumber(2)
  set direction(EncryptionMigrationDirection value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasDirection() => $_has(1);
  @$pb.TagNumber(2)
  void clearDirection() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get currentTable => $_getSZ(2);
  @$pb.TagNumber(3)
  set currentTable($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasCurrentTable() => $_has(2);
  @$pb.TagNumber(3)
  void clearCurrentTable() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.int get tablesCompleted => $_getIZ(3);
  @$pb.TagNumber(4)
  set tablesCompleted($core.int value) => $_setSignedInt32(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTablesCompleted() => $_has(3);
  @$pb.TagNumber(4)
  void clearTablesCompleted() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.int get tablesTotal => $_getIZ(4);
  @$pb.TagNumber(5)
  set tablesTotal($core.int value) => $_setSignedInt32(4, value);
  @$pb.TagNumber(5)
  $core.bool hasTablesTotal() => $_has(4);
  @$pb.TagNumber(5)
  void clearTablesTotal() => $_clearField(5);

  @$pb.TagNumber(6)
  $fixnum.Int64 get rowsCopied => $_getI64(5);
  @$pb.TagNumber(6)
  set rowsCopied($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasRowsCopied() => $_has(5);
  @$pb.TagNumber(6)
  void clearRowsCopied() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get batchesCompleted => $_getI64(6);
  @$pb.TagNumber(7)
  set batchesCompleted($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasBatchesCompleted() => $_has(6);
  @$pb.TagNumber(7)
  void clearBatchesCompleted() => $_clearField(7);

  @$pb.TagNumber(8)
  $fixnum.Int64 get adaptiveHalvings => $_getI64(7);
  @$pb.TagNumber(8)
  set adaptiveHalvings($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasAdaptiveHalvings() => $_has(7);
  @$pb.TagNumber(8)
  void clearAdaptiveHalvings() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get lastError => $_getSZ(8);
  @$pb.TagNumber(9)
  set lastError($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasLastError() => $_has(8);
  @$pb.TagNumber(9)
  void clearLastError() => $_clearField(9);
}

class DatabaseSecurityStatus extends $pb.GeneratedMessage {
  factory DatabaseSecurityStatus({
    DatabaseLifecycleState? lifecycleState,
    $core.String? encryptionMode,
    DatabaseLockedReason? lockedReason,
    KeyCustodyClass? custodyClass,
    ExternalWrapperState? externalWrapperState,
    $core.bool? retirementEligible,
    $core.Iterable<$core.String>? retirementBlockers,
    $core.bool? hasPlaintextPredecessor,
    $core.String? predecessorDisplayName,
    $core.String? cipherVersion,
    EncryptionMigrationProgress? migrationProgress,
    $core.int? legacySkillRecoveryRowCount,
    $fixnum.Int64? lockedAutomationFailures,
    $core.String? honestyNotice,
  }) {
    final result = DatabaseSecurityStatus._();
    if (lifecycleState != null) result.lifecycleState = lifecycleState;
    if (encryptionMode != null) result.encryptionMode = encryptionMode;
    if (lockedReason != null) result.lockedReason = lockedReason;
    if (custodyClass != null) result.custodyClass = custodyClass;
    if (externalWrapperState != null)
      result.externalWrapperState = externalWrapperState;
    if (retirementEligible != null)
      result.retirementEligible = retirementEligible;
    if (retirementBlockers != null)
      result.retirementBlockers.addAll(retirementBlockers);
    if (hasPlaintextPredecessor != null)
      result.hasPlaintextPredecessor = hasPlaintextPredecessor;
    if (predecessorDisplayName != null)
      result.predecessorDisplayName = predecessorDisplayName;
    if (cipherVersion != null) result.cipherVersion = cipherVersion;
    if (migrationProgress != null) result.migrationProgress = migrationProgress;
    if (legacySkillRecoveryRowCount != null)
      result.legacySkillRecoveryRowCount = legacySkillRecoveryRowCount;
    if (lockedAutomationFailures != null)
      result.lockedAutomationFailures = lockedAutomationFailures;
    if (honestyNotice != null) result.honestyNotice = honestyNotice;
    return result;
  }

  DatabaseSecurityStatus._();

  factory DatabaseSecurityStatus.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DatabaseSecurityStatus()..mergeFromBuffer(data, registry);
  factory DatabaseSecurityStatus.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DatabaseSecurityStatus()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DatabaseSecurityStatus',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DatabaseSecurityStatus.$_createMessage)
    ..aE<DatabaseLifecycleState>(1, _omitFieldNames ? '' : 'lifecycleState',
        enumValues: DatabaseLifecycleState.values)
    ..aOS(2, _omitFieldNames ? '' : 'encryptionMode')
    ..aE<DatabaseLockedReason>(3, _omitFieldNames ? '' : 'lockedReason',
        enumValues: DatabaseLockedReason.values)
    ..aE<KeyCustodyClass>(4, _omitFieldNames ? '' : 'custodyClass',
        enumValues: KeyCustodyClass.values)
    ..aE<ExternalWrapperState>(5, _omitFieldNames ? '' : 'externalWrapperState',
        enumValues: ExternalWrapperState.values)
    ..aOB(6, _omitFieldNames ? '' : 'retirementEligible')
    ..pPS(7, _omitFieldNames ? '' : 'retirementBlockers')
    ..aOB(8, _omitFieldNames ? '' : 'hasPlaintextPredecessor')
    ..aOS(9, _omitFieldNames ? '' : 'predecessorDisplayName')
    ..aOS(10, _omitFieldNames ? '' : 'cipherVersion')
    ..aOM<EncryptionMigrationProgress>(
        11, _omitFieldNames ? '' : 'migrationProgress',
        subBuilder: EncryptionMigrationProgress.$_createMessage)
    ..aI(12, _omitFieldNames ? '' : 'legacySkillRecoveryRowCount')
    ..aInt64(13, _omitFieldNames ? '' : 'lockedAutomationFailures')
    ..aOS(14, _omitFieldNames ? '' : 'honestyNotice')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DatabaseSecurityStatus clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DatabaseSecurityStatus copyWith(
          void Function(DatabaseSecurityStatus) updates) =>
      super.copyWith((message) => updates(message as DatabaseSecurityStatus))
          as DatabaseSecurityStatus;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DatabaseSecurityStatus() / DatabaseSecurityStatus.new instead')
  static DatabaseSecurityStatus create() => DatabaseSecurityStatus._();
  static $pb.GeneratedMessage $_createMessage() => DatabaseSecurityStatus._();
  @$core.override
  DatabaseSecurityStatus createEmptyInstance() => DatabaseSecurityStatus._();
  @$core.pragma('dart2js:noInline')
  static DatabaseSecurityStatus getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DatabaseSecurityStatus>(
          DatabaseSecurityStatus.$_createMessage);
  static DatabaseSecurityStatus? _defaultInstance;

  @$pb.TagNumber(1)
  DatabaseLifecycleState get lifecycleState => $_getN(0);
  @$pb.TagNumber(1)
  set lifecycleState(DatabaseLifecycleState value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasLifecycleState() => $_has(0);
  @$pb.TagNumber(1)
  void clearLifecycleState() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get encryptionMode => $_getSZ(1);
  @$pb.TagNumber(2)
  set encryptionMode($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEncryptionMode() => $_has(1);
  @$pb.TagNumber(2)
  void clearEncryptionMode() => $_clearField(2);

  @$pb.TagNumber(3)
  DatabaseLockedReason get lockedReason => $_getN(2);
  @$pb.TagNumber(3)
  set lockedReason(DatabaseLockedReason value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasLockedReason() => $_has(2);
  @$pb.TagNumber(3)
  void clearLockedReason() => $_clearField(3);

  @$pb.TagNumber(4)
  KeyCustodyClass get custodyClass => $_getN(3);
  @$pb.TagNumber(4)
  set custodyClass(KeyCustodyClass value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasCustodyClass() => $_has(3);
  @$pb.TagNumber(4)
  void clearCustodyClass() => $_clearField(4);

  @$pb.TagNumber(5)
  ExternalWrapperState get externalWrapperState => $_getN(4);
  @$pb.TagNumber(5)
  set externalWrapperState(ExternalWrapperState value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasExternalWrapperState() => $_has(4);
  @$pb.TagNumber(5)
  void clearExternalWrapperState() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get retirementEligible => $_getBF(5);
  @$pb.TagNumber(6)
  set retirementEligible($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasRetirementEligible() => $_has(5);
  @$pb.TagNumber(6)
  void clearRetirementEligible() => $_clearField(6);

  @$pb.TagNumber(7)
  $pb.PbList<$core.String> get retirementBlockers => $_getList(6);

  @$pb.TagNumber(8)
  $core.bool get hasPlaintextPredecessor => $_getBF(7);
  @$pb.TagNumber(8)
  set hasPlaintextPredecessor($core.bool value) => $_setBool(7, value);
  @$pb.TagNumber(8)
  $core.bool hasHasPlaintextPredecessor() => $_has(7);
  @$pb.TagNumber(8)
  void clearHasPlaintextPredecessor() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get predecessorDisplayName => $_getSZ(8);
  @$pb.TagNumber(9)
  set predecessorDisplayName($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasPredecessorDisplayName() => $_has(8);
  @$pb.TagNumber(9)
  void clearPredecessorDisplayName() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get cipherVersion => $_getSZ(9);
  @$pb.TagNumber(10)
  set cipherVersion($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasCipherVersion() => $_has(9);
  @$pb.TagNumber(10)
  void clearCipherVersion() => $_clearField(10);

  @$pb.TagNumber(11)
  EncryptionMigrationProgress get migrationProgress => $_getN(10);
  @$pb.TagNumber(11)
  set migrationProgress(EncryptionMigrationProgress value) =>
      $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasMigrationProgress() => $_has(10);
  @$pb.TagNumber(11)
  void clearMigrationProgress() => $_clearField(11);
  @$pb.TagNumber(11)
  EncryptionMigrationProgress ensureMigrationProgress() => $_ensure(10);

  @$pb.TagNumber(12)
  $core.int get legacySkillRecoveryRowCount => $_getIZ(11);
  @$pb.TagNumber(12)
  set legacySkillRecoveryRowCount($core.int value) =>
      $_setSignedInt32(11, value);
  @$pb.TagNumber(12)
  $core.bool hasLegacySkillRecoveryRowCount() => $_has(11);
  @$pb.TagNumber(12)
  void clearLegacySkillRecoveryRowCount() => $_clearField(12);

  @$pb.TagNumber(13)
  $fixnum.Int64 get lockedAutomationFailures => $_getI64(12);
  @$pb.TagNumber(13)
  set lockedAutomationFailures($fixnum.Int64 value) => $_setInt64(12, value);
  @$pb.TagNumber(13)
  $core.bool hasLockedAutomationFailures() => $_has(12);
  @$pb.TagNumber(13)
  void clearLockedAutomationFailures() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.String get honestyNotice => $_getSZ(13);
  @$pb.TagNumber(14)
  set honestyNotice($core.String value) => $_setString(13, value);
  @$pb.TagNumber(14)
  $core.bool hasHonestyNotice() => $_has(13);
  @$pb.TagNumber(14)
  void clearHonestyNotice() => $_clearField(14);
}

/// KEK-sealed database DEK envelope stored at data/keys/turing.db.dek.
/// Contains ciphertext and metadata only; never plaintext key bytes.
class WrappedKeyEnvelope extends $pb.GeneratedMessage {
  factory WrappedKeyEnvelope({
    $core.int? formatVersion,
    $core.String? kekId,
    KeyCustodyClass? custodyClass,
    ExternalWrapperState? externalWrapperState,
    $core.String? algorithm,
    $core.String? wrappedDekB64,
    $core.String? dekFingerprint,
    $core.String? createdAt,
    $core.String? rotatedAt,
  }) {
    final result = WrappedKeyEnvelope._();
    if (formatVersion != null) result.formatVersion = formatVersion;
    if (kekId != null) result.kekId = kekId;
    if (custodyClass != null) result.custodyClass = custodyClass;
    if (externalWrapperState != null)
      result.externalWrapperState = externalWrapperState;
    if (algorithm != null) result.algorithm = algorithm;
    if (wrappedDekB64 != null) result.wrappedDekB64 = wrappedDekB64;
    if (dekFingerprint != null) result.dekFingerprint = dekFingerprint;
    if (createdAt != null) result.createdAt = createdAt;
    if (rotatedAt != null) result.rotatedAt = rotatedAt;
    return result;
  }

  WrappedKeyEnvelope._();

  factory WrappedKeyEnvelope.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WrappedKeyEnvelope()..mergeFromBuffer(data, registry);
  factory WrappedKeyEnvelope.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WrappedKeyEnvelope()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WrappedKeyEnvelope',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: WrappedKeyEnvelope.$_createMessage)
    ..aI(1, _omitFieldNames ? '' : 'formatVersion')
    ..aOS(2, _omitFieldNames ? '' : 'kekId')
    ..aE<KeyCustodyClass>(3, _omitFieldNames ? '' : 'custodyClass',
        enumValues: KeyCustodyClass.values)
    ..aE<ExternalWrapperState>(4, _omitFieldNames ? '' : 'externalWrapperState',
        enumValues: ExternalWrapperState.values)
    ..aOS(5, _omitFieldNames ? '' : 'algorithm')
    ..aOS(6, _omitFieldNames ? '' : 'wrappedDekB64')
    ..aOS(7, _omitFieldNames ? '' : 'dekFingerprint')
    ..aOS(8, _omitFieldNames ? '' : 'createdAt')
    ..aOS(9, _omitFieldNames ? '' : 'rotatedAt')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WrappedKeyEnvelope clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WrappedKeyEnvelope copyWith(void Function(WrappedKeyEnvelope) updates) =>
      super.copyWith((message) => updates(message as WrappedKeyEnvelope))
          as WrappedKeyEnvelope;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use WrappedKeyEnvelope() / WrappedKeyEnvelope.new instead')
  static WrappedKeyEnvelope create() => WrappedKeyEnvelope._();
  static $pb.GeneratedMessage $_createMessage() => WrappedKeyEnvelope._();
  @$core.override
  WrappedKeyEnvelope createEmptyInstance() => WrappedKeyEnvelope._();
  @$core.pragma('dart2js:noInline')
  static WrappedKeyEnvelope getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<WrappedKeyEnvelope>(
          WrappedKeyEnvelope.$_createMessage);
  static WrappedKeyEnvelope? _defaultInstance;

  @$pb.TagNumber(1)
  $core.int get formatVersion => $_getIZ(0);
  @$pb.TagNumber(1)
  set formatVersion($core.int value) => $_setSignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasFormatVersion() => $_has(0);
  @$pb.TagNumber(1)
  void clearFormatVersion() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get kekId => $_getSZ(1);
  @$pb.TagNumber(2)
  set kekId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasKekId() => $_has(1);
  @$pb.TagNumber(2)
  void clearKekId() => $_clearField(2);

  @$pb.TagNumber(3)
  KeyCustodyClass get custodyClass => $_getN(2);
  @$pb.TagNumber(3)
  set custodyClass(KeyCustodyClass value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasCustodyClass() => $_has(2);
  @$pb.TagNumber(3)
  void clearCustodyClass() => $_clearField(3);

  @$pb.TagNumber(4)
  ExternalWrapperState get externalWrapperState => $_getN(3);
  @$pb.TagNumber(4)
  set externalWrapperState(ExternalWrapperState value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasExternalWrapperState() => $_has(3);
  @$pb.TagNumber(4)
  void clearExternalWrapperState() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get algorithm => $_getSZ(4);
  @$pb.TagNumber(5)
  set algorithm($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAlgorithm() => $_has(4);
  @$pb.TagNumber(5)
  void clearAlgorithm() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get wrappedDekB64 => $_getSZ(5);
  @$pb.TagNumber(6)
  set wrappedDekB64($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasWrappedDekB64() => $_has(5);
  @$pb.TagNumber(6)
  void clearWrappedDekB64() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get dekFingerprint => $_getSZ(6);
  @$pb.TagNumber(7)
  set dekFingerprint($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasDekFingerprint() => $_has(6);
  @$pb.TagNumber(7)
  void clearDekFingerprint() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get createdAt => $_getSZ(7);
  @$pb.TagNumber(8)
  set createdAt($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasCreatedAt() => $_has(7);
  @$pb.TagNumber(8)
  void clearCreatedAt() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get rotatedAt => $_getSZ(8);
  @$pb.TagNumber(9)
  set rotatedAt($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasRotatedAt() => $_has(8);
  @$pb.TagNumber(9)
  void clearRotatedAt() => $_clearField(9);
}

class GetDatabaseSecurityStatusRequest extends $pb.GeneratedMessage {
  factory GetDatabaseSecurityStatusRequest() =>
      GetDatabaseSecurityStatusRequest._();

  GetDatabaseSecurityStatusRequest._();

  factory GetDatabaseSecurityStatusRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetDatabaseSecurityStatusRequest()..mergeFromBuffer(data, registry);
  factory GetDatabaseSecurityStatusRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetDatabaseSecurityStatusRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetDatabaseSecurityStatusRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetDatabaseSecurityStatusRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetDatabaseSecurityStatusRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetDatabaseSecurityStatusRequest copyWith(
          void Function(GetDatabaseSecurityStatusRequest) updates) =>
      super.copyWith(
              (message) => updates(message as GetDatabaseSecurityStatusRequest))
          as GetDatabaseSecurityStatusRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetDatabaseSecurityStatusRequest() / GetDatabaseSecurityStatusRequest.new instead')
  static GetDatabaseSecurityStatusRequest create() =>
      GetDatabaseSecurityStatusRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetDatabaseSecurityStatusRequest._();
  @$core.override
  GetDatabaseSecurityStatusRequest createEmptyInstance() =>
      GetDatabaseSecurityStatusRequest._();
  @$core.pragma('dart2js:noInline')
  static GetDatabaseSecurityStatusRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetDatabaseSecurityStatusRequest>(
          GetDatabaseSecurityStatusRequest.$_createMessage);
  static GetDatabaseSecurityStatusRequest? _defaultInstance;
}

class FetchWrapperRequest extends $pb.GeneratedMessage {
  factory FetchWrapperRequest() => FetchWrapperRequest._();

  FetchWrapperRequest._();

  factory FetchWrapperRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FetchWrapperRequest()..mergeFromBuffer(data, registry);
  factory FetchWrapperRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FetchWrapperRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FetchWrapperRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: FetchWrapperRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FetchWrapperRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FetchWrapperRequest copyWith(void Function(FetchWrapperRequest) updates) =>
      super.copyWith((message) => updates(message as FetchWrapperRequest))
          as FetchWrapperRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use FetchWrapperRequest() / FetchWrapperRequest.new instead')
  static FetchWrapperRequest create() => FetchWrapperRequest._();
  static $pb.GeneratedMessage $_createMessage() => FetchWrapperRequest._();
  @$core.override
  FetchWrapperRequest createEmptyInstance() => FetchWrapperRequest._();
  @$core.pragma('dart2js:noInline')
  static FetchWrapperRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<FetchWrapperRequest>(
          FetchWrapperRequest.$_createMessage);
  static FetchWrapperRequest? _defaultInstance;
}

class FetchWrapperResponse extends $pb.GeneratedMessage {
  factory FetchWrapperResponse({
    $core.bool? present,
    WrappedKeyEnvelope? envelope,
  }) {
    final result = FetchWrapperResponse._();
    if (present != null) result.present = present;
    if (envelope != null) result.envelope = envelope;
    return result;
  }

  FetchWrapperResponse._();

  factory FetchWrapperResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FetchWrapperResponse()..mergeFromBuffer(data, registry);
  factory FetchWrapperResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FetchWrapperResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FetchWrapperResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: FetchWrapperResponse.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'present')
    ..aOM<WrappedKeyEnvelope>(2, _omitFieldNames ? '' : 'envelope',
        subBuilder: WrappedKeyEnvelope.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FetchWrapperResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FetchWrapperResponse copyWith(void Function(FetchWrapperResponse) updates) =>
      super.copyWith((message) => updates(message as FetchWrapperResponse))
          as FetchWrapperResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use FetchWrapperResponse() / FetchWrapperResponse.new instead')
  static FetchWrapperResponse create() => FetchWrapperResponse._();
  static $pb.GeneratedMessage $_createMessage() => FetchWrapperResponse._();
  @$core.override
  FetchWrapperResponse createEmptyInstance() => FetchWrapperResponse._();
  @$core.pragma('dart2js:noInline')
  static FetchWrapperResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<FetchWrapperResponse>(
          FetchWrapperResponse.$_createMessage);
  static FetchWrapperResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get present => $_getBF(0);
  @$pb.TagNumber(1)
  set present($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPresent() => $_has(0);
  @$pb.TagNumber(1)
  void clearPresent() => $_clearField(1);

  @$pb.TagNumber(2)
  WrappedKeyEnvelope get envelope => $_getN(1);
  @$pb.TagNumber(2)
  set envelope(WrappedKeyEnvelope value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasEnvelope() => $_has(1);
  @$pb.TagNumber(2)
  void clearEnvelope() => $_clearField(2);
  @$pb.TagNumber(2)
  WrappedKeyEnvelope ensureEnvelope() => $_ensure(1);
}

class StoreWrapperRequest extends $pb.GeneratedMessage {
  factory StoreWrapperRequest({
    WrappedKeyEnvelope? envelope,
    $core.bool? stagingRotation,
    $core.bool? commitRotation,
  }) {
    final result = StoreWrapperRequest._();
    if (envelope != null) result.envelope = envelope;
    if (stagingRotation != null) result.stagingRotation = stagingRotation;
    if (commitRotation != null) result.commitRotation = commitRotation;
    return result;
  }

  StoreWrapperRequest._();

  factory StoreWrapperRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StoreWrapperRequest()..mergeFromBuffer(data, registry);
  factory StoreWrapperRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StoreWrapperRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StoreWrapperRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: StoreWrapperRequest.$_createMessage)
    ..aOM<WrappedKeyEnvelope>(1, _omitFieldNames ? '' : 'envelope',
        subBuilder: WrappedKeyEnvelope.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'stagingRotation')
    ..aOB(3, _omitFieldNames ? '' : 'commitRotation')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StoreWrapperRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StoreWrapperRequest copyWith(void Function(StoreWrapperRequest) updates) =>
      super.copyWith((message) => updates(message as StoreWrapperRequest))
          as StoreWrapperRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use StoreWrapperRequest() / StoreWrapperRequest.new instead')
  static StoreWrapperRequest create() => StoreWrapperRequest._();
  static $pb.GeneratedMessage $_createMessage() => StoreWrapperRequest._();
  @$core.override
  StoreWrapperRequest createEmptyInstance() => StoreWrapperRequest._();
  @$core.pragma('dart2js:noInline')
  static StoreWrapperRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StoreWrapperRequest>(
          StoreWrapperRequest.$_createMessage);
  static StoreWrapperRequest? _defaultInstance;

  @$pb.TagNumber(1)
  WrappedKeyEnvelope get envelope => $_getN(0);
  @$pb.TagNumber(1)
  set envelope(WrappedKeyEnvelope value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasEnvelope() => $_has(0);
  @$pb.TagNumber(1)
  void clearEnvelope() => $_clearField(1);
  @$pb.TagNumber(1)
  WrappedKeyEnvelope ensureEnvelope() => $_ensure(0);

  /// When true, writes to data/keys/turing.db.dek.next for atomic KEK rotation.
  @$pb.TagNumber(2)
  $core.bool get stagingRotation => $_getBF(1);
  @$pb.TagNumber(2)
  set stagingRotation($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasStagingRotation() => $_has(1);
  @$pb.TagNumber(2)
  void clearStagingRotation() => $_clearField(2);

  /// When true, atomically commits data/keys/turing.db.dek.next over the primary
  /// wrapper without touching turing.db (TUR-022 G9).
  @$pb.TagNumber(3)
  $core.bool get commitRotation => $_getBF(2);
  @$pb.TagNumber(3)
  set commitRotation($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasCommitRotation() => $_has(2);
  @$pb.TagNumber(3)
  void clearCommitRotation() => $_clearField(3);
}

class StoreWrapperResponse extends $pb.GeneratedMessage {
  factory StoreWrapperResponse({
    $core.bool? stored,
    $core.bool? committed,
  }) {
    final result = StoreWrapperResponse._();
    if (stored != null) result.stored = stored;
    if (committed != null) result.committed = committed;
    return result;
  }

  StoreWrapperResponse._();

  factory StoreWrapperResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StoreWrapperResponse()..mergeFromBuffer(data, registry);
  factory StoreWrapperResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StoreWrapperResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StoreWrapperResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: StoreWrapperResponse.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'stored')
    ..aOB(2, _omitFieldNames ? '' : 'committed')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StoreWrapperResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StoreWrapperResponse copyWith(void Function(StoreWrapperResponse) updates) =>
      super.copyWith((message) => updates(message as StoreWrapperResponse))
          as StoreWrapperResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use StoreWrapperResponse() / StoreWrapperResponse.new instead')
  static StoreWrapperResponse create() => StoreWrapperResponse._();
  static $pb.GeneratedMessage $_createMessage() => StoreWrapperResponse._();
  @$core.override
  StoreWrapperResponse createEmptyInstance() => StoreWrapperResponse._();
  @$core.pragma('dart2js:noInline')
  static StoreWrapperResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StoreWrapperResponse>(
          StoreWrapperResponse.$_createMessage);
  static StoreWrapperResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get stored => $_getBF(0);
  @$pb.TagNumber(1)
  set stored($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasStored() => $_has(0);
  @$pb.TagNumber(1)
  void clearStored() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get committed => $_getBF(1);
  @$pb.TagNumber(2)
  set committed($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCommitted() => $_has(1);
  @$pb.TagNumber(2)
  void clearCommitted() => $_clearField(2);
}

class UnlockDatabaseRequest extends $pb.GeneratedMessage {
  factory UnlockDatabaseRequest({
    $core.List<$core.int>? dek,
  }) {
    final result = UnlockDatabaseRequest._();
    if (dek != null) result.dek = dek;
    return result;
  }

  UnlockDatabaseRequest._();

  factory UnlockDatabaseRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UnlockDatabaseRequest()..mergeFromBuffer(data, registry);
  factory UnlockDatabaseRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UnlockDatabaseRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UnlockDatabaseRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: UnlockDatabaseRequest.$_createMessage)
    ..a<$core.List<$core.int>>(
        1, _omitFieldNames ? '' : 'dek', $pb.PbFieldType.OY)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UnlockDatabaseRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UnlockDatabaseRequest copyWith(
          void Function(UnlockDatabaseRequest) updates) =>
      super.copyWith((message) => updates(message as UnlockDatabaseRequest))
          as UnlockDatabaseRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UnlockDatabaseRequest() / UnlockDatabaseRequest.new instead')
  static UnlockDatabaseRequest create() => UnlockDatabaseRequest._();
  static $pb.GeneratedMessage $_createMessage() => UnlockDatabaseRequest._();
  @$core.override
  UnlockDatabaseRequest createEmptyInstance() => UnlockDatabaseRequest._();
  @$core.pragma('dart2js:noInline')
  static UnlockDatabaseRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UnlockDatabaseRequest>(
          UnlockDatabaseRequest.$_createMessage);
  static UnlockDatabaseRequest? _defaultInstance;

  /// Raw 32-byte database DEK delivered once per boot over authenticated
  /// loopback gRPC. Never logged, persisted, or echoed in errors.
  @$pb.TagNumber(1)
  $core.List<$core.int> get dek => $_getN(0);
  @$pb.TagNumber(1)
  set dek($core.List<$core.int> value) => $_setBytes(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDek() => $_has(0);
  @$pb.TagNumber(1)
  void clearDek() => $_clearField(1);
}

class UnlockDatabaseResponse extends $pb.GeneratedMessage {
  factory UnlockDatabaseResponse({
    DatabaseSecurityStatus? status,
  }) {
    final result = UnlockDatabaseResponse._();
    if (status != null) result.status = status;
    return result;
  }

  UnlockDatabaseResponse._();

  factory UnlockDatabaseResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UnlockDatabaseResponse()..mergeFromBuffer(data, registry);
  factory UnlockDatabaseResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UnlockDatabaseResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UnlockDatabaseResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: UnlockDatabaseResponse.$_createMessage)
    ..aOM<DatabaseSecurityStatus>(1, _omitFieldNames ? '' : 'status',
        subBuilder: DatabaseSecurityStatus.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UnlockDatabaseResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UnlockDatabaseResponse copyWith(
          void Function(UnlockDatabaseResponse) updates) =>
      super.copyWith((message) => updates(message as UnlockDatabaseResponse))
          as UnlockDatabaseResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UnlockDatabaseResponse() / UnlockDatabaseResponse.new instead')
  static UnlockDatabaseResponse create() => UnlockDatabaseResponse._();
  static $pb.GeneratedMessage $_createMessage() => UnlockDatabaseResponse._();
  @$core.override
  UnlockDatabaseResponse createEmptyInstance() => UnlockDatabaseResponse._();
  @$core.pragma('dart2js:noInline')
  static UnlockDatabaseResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UnlockDatabaseResponse>(
          UnlockDatabaseResponse.$_createMessage);
  static UnlockDatabaseResponse? _defaultInstance;

  @$pb.TagNumber(1)
  DatabaseSecurityStatus get status => $_getN(0);
  @$pb.TagNumber(1)
  set status(DatabaseSecurityStatus value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasStatus() => $_has(0);
  @$pb.TagNumber(1)
  void clearStatus() => $_clearField(1);
  @$pb.TagNumber(1)
  DatabaseSecurityStatus ensureStatus() => $_ensure(0);
}

class StartEncryptionMigrationRequest extends $pb.GeneratedMessage {
  factory StartEncryptionMigrationRequest({
    EncryptionMigrationDirection? direction,
    $core.List<$core.int>? newDek,
    WrappedKeyEnvelope? newWrapper,
    $core.bool? acknowledgeExistingEncryptedBackups,
  }) {
    final result = StartEncryptionMigrationRequest._();
    if (direction != null) result.direction = direction;
    if (newDek != null) result.newDek = newDek;
    if (newWrapper != null) result.newWrapper = newWrapper;
    if (acknowledgeExistingEncryptedBackups != null)
      result.acknowledgeExistingEncryptedBackups =
          acknowledgeExistingEncryptedBackups;
    return result;
  }

  StartEncryptionMigrationRequest._();

  factory StartEncryptionMigrationRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartEncryptionMigrationRequest()..mergeFromBuffer(data, registry);
  factory StartEncryptionMigrationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartEncryptionMigrationRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StartEncryptionMigrationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: StartEncryptionMigrationRequest.$_createMessage)
    ..aE<EncryptionMigrationDirection>(1, _omitFieldNames ? '' : 'direction',
        enumValues: EncryptionMigrationDirection.values)
    ..a<$core.List<$core.int>>(
        2, _omitFieldNames ? '' : 'newDek', $pb.PbFieldType.OY)
    ..aOM<WrappedKeyEnvelope>(3, _omitFieldNames ? '' : 'newWrapper',
        subBuilder: WrappedKeyEnvelope.$_createMessage)
    ..aOB(4, _omitFieldNames ? '' : 'acknowledgeExistingEncryptedBackups')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartEncryptionMigrationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartEncryptionMigrationRequest copyWith(
          void Function(StartEncryptionMigrationRequest) updates) =>
      super.copyWith(
              (message) => updates(message as StartEncryptionMigrationRequest))
          as StartEncryptionMigrationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use StartEncryptionMigrationRequest() / StartEncryptionMigrationRequest.new instead')
  static StartEncryptionMigrationRequest create() =>
      StartEncryptionMigrationRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      StartEncryptionMigrationRequest._();
  @$core.override
  StartEncryptionMigrationRequest createEmptyInstance() =>
      StartEncryptionMigrationRequest._();
  @$core.pragma('dart2js:noInline')
  static StartEncryptionMigrationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StartEncryptionMigrationRequest>(
          StartEncryptionMigrationRequest.$_createMessage);
  static StartEncryptionMigrationRequest? _defaultInstance;

  @$pb.TagNumber(1)
  EncryptionMigrationDirection get direction => $_getN(0);
  @$pb.TagNumber(1)
  set direction(EncryptionMigrationDirection value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDirection() => $_has(0);
  @$pb.TagNumber(1)
  void clearDirection() => $_clearField(1);

  /// New 32-byte DEK for ENCRYPT or ROTATE_DEK; empty for ROLLBACK.
  @$pb.TagNumber(2)
  $core.List<$core.int> get newDek => $_getN(1);
  @$pb.TagNumber(2)
  set newDek($core.List<$core.int> value) => $_setBytes(1, value);
  @$pb.TagNumber(2)
  $core.bool hasNewDek() => $_has(1);
  @$pb.TagNumber(2)
  void clearNewDek() => $_clearField(2);

  /// KEK-sealed wrapper for new_dek (required for ENCRYPT and ROTATE_DEK).
  @$pb.TagNumber(3)
  WrappedKeyEnvelope get newWrapper => $_getN(2);
  @$pb.TagNumber(3)
  set newWrapper(WrappedKeyEnvelope value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasNewWrapper() => $_has(2);
  @$pb.TagNumber(3)
  void clearNewWrapper() => $_clearField(3);
  @$pb.TagNumber(3)
  WrappedKeyEnvelope ensureNewWrapper() => $_ensure(2);

  /// Required for ROTATE_DEK and ROLLBACK when existing encrypted managed
  /// backups under the previous DEK are present (acknowledging those older
  /// backups become unreadable once the previous DEK wrapper is replaced).
  @$pb.TagNumber(4)
  $core.bool get acknowledgeExistingEncryptedBackups => $_getBF(3);
  @$pb.TagNumber(4)
  set acknowledgeExistingEncryptedBackups($core.bool value) =>
      $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAcknowledgeExistingEncryptedBackups() => $_has(3);
  @$pb.TagNumber(4)
  void clearAcknowledgeExistingEncryptedBackups() => $_clearField(4);
}

class StartEncryptionMigrationResponse extends $pb.GeneratedMessage {
  factory StartEncryptionMigrationResponse({
    DatabaseSecurityStatus? status,
  }) {
    final result = StartEncryptionMigrationResponse._();
    if (status != null) result.status = status;
    return result;
  }

  StartEncryptionMigrationResponse._();

  factory StartEncryptionMigrationResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartEncryptionMigrationResponse()..mergeFromBuffer(data, registry);
  factory StartEncryptionMigrationResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StartEncryptionMigrationResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StartEncryptionMigrationResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: StartEncryptionMigrationResponse.$_createMessage)
    ..aOM<DatabaseSecurityStatus>(1, _omitFieldNames ? '' : 'status',
        subBuilder: DatabaseSecurityStatus.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartEncryptionMigrationResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StartEncryptionMigrationResponse copyWith(
          void Function(StartEncryptionMigrationResponse) updates) =>
      super.copyWith(
              (message) => updates(message as StartEncryptionMigrationResponse))
          as StartEncryptionMigrationResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use StartEncryptionMigrationResponse() / StartEncryptionMigrationResponse.new instead')
  static StartEncryptionMigrationResponse create() =>
      StartEncryptionMigrationResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      StartEncryptionMigrationResponse._();
  @$core.override
  StartEncryptionMigrationResponse createEmptyInstance() =>
      StartEncryptionMigrationResponse._();
  @$core.pragma('dart2js:noInline')
  static StartEncryptionMigrationResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StartEncryptionMigrationResponse>(
          StartEncryptionMigrationResponse.$_createMessage);
  static StartEncryptionMigrationResponse? _defaultInstance;

  @$pb.TagNumber(1)
  DatabaseSecurityStatus get status => $_getN(0);
  @$pb.TagNumber(1)
  set status(DatabaseSecurityStatus value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasStatus() => $_has(0);
  @$pb.TagNumber(1)
  void clearStatus() => $_clearField(1);
  @$pb.TagNumber(1)
  DatabaseSecurityStatus ensureStatus() => $_ensure(0);
}

class CancelEncryptionMigrationRequest extends $pb.GeneratedMessage {
  factory CancelEncryptionMigrationRequest() =>
      CancelEncryptionMigrationRequest._();

  CancelEncryptionMigrationRequest._();

  factory CancelEncryptionMigrationRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelEncryptionMigrationRequest()..mergeFromBuffer(data, registry);
  factory CancelEncryptionMigrationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelEncryptionMigrationRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CancelEncryptionMigrationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CancelEncryptionMigrationRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelEncryptionMigrationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelEncryptionMigrationRequest copyWith(
          void Function(CancelEncryptionMigrationRequest) updates) =>
      super.copyWith(
              (message) => updates(message as CancelEncryptionMigrationRequest))
          as CancelEncryptionMigrationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CancelEncryptionMigrationRequest() / CancelEncryptionMigrationRequest.new instead')
  static CancelEncryptionMigrationRequest create() =>
      CancelEncryptionMigrationRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      CancelEncryptionMigrationRequest._();
  @$core.override
  CancelEncryptionMigrationRequest createEmptyInstance() =>
      CancelEncryptionMigrationRequest._();
  @$core.pragma('dart2js:noInline')
  static CancelEncryptionMigrationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CancelEncryptionMigrationRequest>(
          CancelEncryptionMigrationRequest.$_createMessage);
  static CancelEncryptionMigrationRequest? _defaultInstance;
}

class CancelEncryptionMigrationResponse extends $pb.GeneratedMessage {
  factory CancelEncryptionMigrationResponse({
    $core.bool? cancelled,
    DatabaseSecurityStatus? status,
  }) {
    final result = CancelEncryptionMigrationResponse._();
    if (cancelled != null) result.cancelled = cancelled;
    if (status != null) result.status = status;
    return result;
  }

  CancelEncryptionMigrationResponse._();

  factory CancelEncryptionMigrationResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelEncryptionMigrationResponse()..mergeFromBuffer(data, registry);
  factory CancelEncryptionMigrationResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelEncryptionMigrationResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CancelEncryptionMigrationResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CancelEncryptionMigrationResponse.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'cancelled')
    ..aOM<DatabaseSecurityStatus>(2, _omitFieldNames ? '' : 'status',
        subBuilder: DatabaseSecurityStatus.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelEncryptionMigrationResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelEncryptionMigrationResponse copyWith(
          void Function(CancelEncryptionMigrationResponse) updates) =>
      super.copyWith((message) =>
              updates(message as CancelEncryptionMigrationResponse))
          as CancelEncryptionMigrationResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CancelEncryptionMigrationResponse() / CancelEncryptionMigrationResponse.new instead')
  static CancelEncryptionMigrationResponse create() =>
      CancelEncryptionMigrationResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      CancelEncryptionMigrationResponse._();
  @$core.override
  CancelEncryptionMigrationResponse createEmptyInstance() =>
      CancelEncryptionMigrationResponse._();
  @$core.pragma('dart2js:noInline')
  static CancelEncryptionMigrationResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CancelEncryptionMigrationResponse>(
          CancelEncryptionMigrationResponse.$_createMessage);
  static CancelEncryptionMigrationResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get cancelled => $_getBF(0);
  @$pb.TagNumber(1)
  set cancelled($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCancelled() => $_has(0);
  @$pb.TagNumber(1)
  void clearCancelled() => $_clearField(1);

  @$pb.TagNumber(2)
  DatabaseSecurityStatus get status => $_getN(1);
  @$pb.TagNumber(2)
  set status(DatabaseSecurityStatus value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasStatus() => $_has(1);
  @$pb.TagNumber(2)
  void clearStatus() => $_clearField(2);
  @$pb.TagNumber(2)
  DatabaseSecurityStatus ensureStatus() => $_ensure(1);
}

class ManagedArtifactEntry extends $pb.GeneratedMessage {
  factory ManagedArtifactEntry({
    ArtifactInventoryClass? artifactClass,
    $core.String? category,
    $core.String? displayPath,
    $fixnum.Int64? sizeBytes,
    $core.bool? encrypted,
    $core.bool? plaintextReadable,
    $core.bool? retiresWithDek,
    $core.String? note,
  }) {
    final result = ManagedArtifactEntry._();
    if (artifactClass != null) result.artifactClass = artifactClass;
    if (category != null) result.category = category;
    if (displayPath != null) result.displayPath = displayPath;
    if (sizeBytes != null) result.sizeBytes = sizeBytes;
    if (encrypted != null) result.encrypted = encrypted;
    if (plaintextReadable != null) result.plaintextReadable = plaintextReadable;
    if (retiresWithDek != null) result.retiresWithDek = retiresWithDek;
    if (note != null) result.note = note;
    return result;
  }

  ManagedArtifactEntry._();

  factory ManagedArtifactEntry.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ManagedArtifactEntry()..mergeFromBuffer(data, registry);
  factory ManagedArtifactEntry.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ManagedArtifactEntry()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ManagedArtifactEntry',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ManagedArtifactEntry.$_createMessage)
    ..aE<ArtifactInventoryClass>(1, _omitFieldNames ? '' : 'artifactClass',
        enumValues: ArtifactInventoryClass.values)
    ..aOS(2, _omitFieldNames ? '' : 'category')
    ..aOS(3, _omitFieldNames ? '' : 'displayPath')
    ..aInt64(4, _omitFieldNames ? '' : 'sizeBytes')
    ..aOB(5, _omitFieldNames ? '' : 'encrypted')
    ..aOB(6, _omitFieldNames ? '' : 'plaintextReadable')
    ..aOB(7, _omitFieldNames ? '' : 'retiresWithDek')
    ..aOS(8, _omitFieldNames ? '' : 'note')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ManagedArtifactEntry clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ManagedArtifactEntry copyWith(void Function(ManagedArtifactEntry) updates) =>
      super.copyWith((message) => updates(message as ManagedArtifactEntry))
          as ManagedArtifactEntry;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ManagedArtifactEntry() / ManagedArtifactEntry.new instead')
  static ManagedArtifactEntry create() => ManagedArtifactEntry._();
  static $pb.GeneratedMessage $_createMessage() => ManagedArtifactEntry._();
  @$core.override
  ManagedArtifactEntry createEmptyInstance() => ManagedArtifactEntry._();
  @$core.pragma('dart2js:noInline')
  static ManagedArtifactEntry getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ManagedArtifactEntry>(
          ManagedArtifactEntry.$_createMessage);
  static ManagedArtifactEntry? _defaultInstance;

  @$pb.TagNumber(1)
  ArtifactInventoryClass get artifactClass => $_getN(0);
  @$pb.TagNumber(1)
  set artifactClass(ArtifactInventoryClass value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasArtifactClass() => $_has(0);
  @$pb.TagNumber(1)
  void clearArtifactClass() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get category => $_getSZ(1);
  @$pb.TagNumber(2)
  set category($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCategory() => $_has(1);
  @$pb.TagNumber(2)
  void clearCategory() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get displayPath => $_getSZ(2);
  @$pb.TagNumber(3)
  set displayPath($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDisplayPath() => $_has(2);
  @$pb.TagNumber(3)
  void clearDisplayPath() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get sizeBytes => $_getI64(3);
  @$pb.TagNumber(4)
  set sizeBytes($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasSizeBytes() => $_has(3);
  @$pb.TagNumber(4)
  void clearSizeBytes() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get encrypted => $_getBF(4);
  @$pb.TagNumber(5)
  set encrypted($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasEncrypted() => $_has(4);
  @$pb.TagNumber(5)
  void clearEncrypted() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get plaintextReadable => $_getBF(5);
  @$pb.TagNumber(6)
  set plaintextReadable($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasPlaintextReadable() => $_has(5);
  @$pb.TagNumber(6)
  void clearPlaintextReadable() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.bool get retiresWithDek => $_getBF(6);
  @$pb.TagNumber(7)
  set retiresWithDek($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasRetiresWithDek() => $_has(6);
  @$pb.TagNumber(7)
  void clearRetiresWithDek() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get note => $_getSZ(7);
  @$pb.TagNumber(8)
  set note($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasNote() => $_has(7);
  @$pb.TagNumber(8)
  void clearNote() => $_clearField(8);
}

class GetArtifactInventoryRequest extends $pb.GeneratedMessage {
  factory GetArtifactInventoryRequest() => GetArtifactInventoryRequest._();

  GetArtifactInventoryRequest._();

  factory GetArtifactInventoryRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetArtifactInventoryRequest()..mergeFromBuffer(data, registry);
  factory GetArtifactInventoryRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetArtifactInventoryRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetArtifactInventoryRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetArtifactInventoryRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetArtifactInventoryRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetArtifactInventoryRequest copyWith(
          void Function(GetArtifactInventoryRequest) updates) =>
      super.copyWith(
              (message) => updates(message as GetArtifactInventoryRequest))
          as GetArtifactInventoryRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetArtifactInventoryRequest() / GetArtifactInventoryRequest.new instead')
  static GetArtifactInventoryRequest create() =>
      GetArtifactInventoryRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetArtifactInventoryRequest._();
  @$core.override
  GetArtifactInventoryRequest createEmptyInstance() =>
      GetArtifactInventoryRequest._();
  @$core.pragma('dart2js:noInline')
  static GetArtifactInventoryRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetArtifactInventoryRequest>(
          GetArtifactInventoryRequest.$_createMessage);
  static GetArtifactInventoryRequest? _defaultInstance;
}

class GetArtifactInventoryResponse extends $pb.GeneratedMessage {
  factory GetArtifactInventoryResponse({
    $core.Iterable<ManagedArtifactEntry>? entries,
    $core.Iterable<$core.String>? disclosures,
    $core.int? legacySkillRecoveryRows,
    $core.bool? hasReadablePlaintextPredecessor,
  }) {
    final result = GetArtifactInventoryResponse._();
    if (entries != null) result.entries.addAll(entries);
    if (disclosures != null) result.disclosures.addAll(disclosures);
    if (legacySkillRecoveryRows != null)
      result.legacySkillRecoveryRows = legacySkillRecoveryRows;
    if (hasReadablePlaintextPredecessor != null)
      result.hasReadablePlaintextPredecessor = hasReadablePlaintextPredecessor;
    return result;
  }

  GetArtifactInventoryResponse._();

  factory GetArtifactInventoryResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetArtifactInventoryResponse()..mergeFromBuffer(data, registry);
  factory GetArtifactInventoryResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetArtifactInventoryResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetArtifactInventoryResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetArtifactInventoryResponse.$_createMessage)
    ..pPM<ManagedArtifactEntry>(1, _omitFieldNames ? '' : 'entries',
        subBuilder: ManagedArtifactEntry.$_createMessage)
    ..pPS(2, _omitFieldNames ? '' : 'disclosures')
    ..aI(3, _omitFieldNames ? '' : 'legacySkillRecoveryRows')
    ..aOB(4, _omitFieldNames ? '' : 'hasReadablePlaintextPredecessor')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetArtifactInventoryResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetArtifactInventoryResponse copyWith(
          void Function(GetArtifactInventoryResponse) updates) =>
      super.copyWith(
              (message) => updates(message as GetArtifactInventoryResponse))
          as GetArtifactInventoryResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetArtifactInventoryResponse() / GetArtifactInventoryResponse.new instead')
  static GetArtifactInventoryResponse create() =>
      GetArtifactInventoryResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetArtifactInventoryResponse._();
  @$core.override
  GetArtifactInventoryResponse createEmptyInstance() =>
      GetArtifactInventoryResponse._();
  @$core.pragma('dart2js:noInline')
  static GetArtifactInventoryResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetArtifactInventoryResponse>(
          GetArtifactInventoryResponse.$_createMessage);
  static GetArtifactInventoryResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<ManagedArtifactEntry> get entries => $_getList(0);

  @$pb.TagNumber(2)
  $pb.PbList<$core.String> get disclosures => $_getList(1);

  @$pb.TagNumber(3)
  $core.int get legacySkillRecoveryRows => $_getIZ(2);
  @$pb.TagNumber(3)
  set legacySkillRecoveryRows($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasLegacySkillRecoveryRows() => $_has(2);
  @$pb.TagNumber(3)
  void clearLegacySkillRecoveryRows() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get hasReadablePlaintextPredecessor => $_getBF(3);
  @$pb.TagNumber(4)
  set hasReadablePlaintextPredecessor($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasHasReadablePlaintextPredecessor() => $_has(3);
  @$pb.TagNumber(4)
  void clearHasReadablePlaintextPredecessor() => $_clearField(4);
}

class DropLegacySkillRecoveryRequest extends $pb.GeneratedMessage {
  factory DropLegacySkillRecoveryRequest({
    $core.int? expectedRowCount,
    $core.bool? confirmed,
  }) {
    final result = DropLegacySkillRecoveryRequest._();
    if (expectedRowCount != null) result.expectedRowCount = expectedRowCount;
    if (confirmed != null) result.confirmed = confirmed;
    return result;
  }

  DropLegacySkillRecoveryRequest._();

  factory DropLegacySkillRecoveryRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DropLegacySkillRecoveryRequest()..mergeFromBuffer(data, registry);
  factory DropLegacySkillRecoveryRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DropLegacySkillRecoveryRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DropLegacySkillRecoveryRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DropLegacySkillRecoveryRequest.$_createMessage)
    ..aI(1, _omitFieldNames ? '' : 'expectedRowCount')
    ..aOB(2, _omitFieldNames ? '' : 'confirmed')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DropLegacySkillRecoveryRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DropLegacySkillRecoveryRequest copyWith(
          void Function(DropLegacySkillRecoveryRequest) updates) =>
      super.copyWith(
              (message) => updates(message as DropLegacySkillRecoveryRequest))
          as DropLegacySkillRecoveryRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DropLegacySkillRecoveryRequest() / DropLegacySkillRecoveryRequest.new instead')
  static DropLegacySkillRecoveryRequest create() =>
      DropLegacySkillRecoveryRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      DropLegacySkillRecoveryRequest._();
  @$core.override
  DropLegacySkillRecoveryRequest createEmptyInstance() =>
      DropLegacySkillRecoveryRequest._();
  @$core.pragma('dart2js:noInline')
  static DropLegacySkillRecoveryRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DropLegacySkillRecoveryRequest>(
          DropLegacySkillRecoveryRequest.$_createMessage);
  static DropLegacySkillRecoveryRequest? _defaultInstance;

  /// Explicit operator confirmation naming the exact verified row count (G13).
  @$pb.TagNumber(1)
  $core.int get expectedRowCount => $_getIZ(0);
  @$pb.TagNumber(1)
  set expectedRowCount($core.int value) => $_setSignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasExpectedRowCount() => $_has(0);
  @$pb.TagNumber(1)
  void clearExpectedRowCount() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get confirmed => $_getBF(1);
  @$pb.TagNumber(2)
  set confirmed($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasConfirmed() => $_has(1);
  @$pb.TagNumber(2)
  void clearConfirmed() => $_clearField(2);
}

class DropLegacySkillRecoveryResponse extends $pb.GeneratedMessage {
  factory DropLegacySkillRecoveryResponse({
    $core.int? droppedRows,
    $core.String? verifiedBackupId,
  }) {
    final result = DropLegacySkillRecoveryResponse._();
    if (droppedRows != null) result.droppedRows = droppedRows;
    if (verifiedBackupId != null) result.verifiedBackupId = verifiedBackupId;
    return result;
  }

  DropLegacySkillRecoveryResponse._();

  factory DropLegacySkillRecoveryResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DropLegacySkillRecoveryResponse()..mergeFromBuffer(data, registry);
  factory DropLegacySkillRecoveryResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DropLegacySkillRecoveryResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DropLegacySkillRecoveryResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DropLegacySkillRecoveryResponse.$_createMessage)
    ..aI(1, _omitFieldNames ? '' : 'droppedRows')
    ..aOS(2, _omitFieldNames ? '' : 'verifiedBackupId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DropLegacySkillRecoveryResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DropLegacySkillRecoveryResponse copyWith(
          void Function(DropLegacySkillRecoveryResponse) updates) =>
      super.copyWith(
              (message) => updates(message as DropLegacySkillRecoveryResponse))
          as DropLegacySkillRecoveryResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DropLegacySkillRecoveryResponse() / DropLegacySkillRecoveryResponse.new instead')
  static DropLegacySkillRecoveryResponse create() =>
      DropLegacySkillRecoveryResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      DropLegacySkillRecoveryResponse._();
  @$core.override
  DropLegacySkillRecoveryResponse createEmptyInstance() =>
      DropLegacySkillRecoveryResponse._();
  @$core.pragma('dart2js:noInline')
  static DropLegacySkillRecoveryResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DropLegacySkillRecoveryResponse>(
          DropLegacySkillRecoveryResponse.$_createMessage);
  static DropLegacySkillRecoveryResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.int get droppedRows => $_getIZ(0);
  @$pb.TagNumber(1)
  set droppedRows($core.int value) => $_setSignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDroppedRows() => $_has(0);
  @$pb.TagNumber(1)
  void clearDroppedRows() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get verifiedBackupId => $_getSZ(1);
  @$pb.TagNumber(2)
  set verifiedBackupId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasVerifiedBackupId() => $_has(1);
  @$pb.TagNumber(2)
  void clearVerifiedBackupId() => $_clearField(2);
}

class RecoverFromKeyLossRequest extends $pb.GeneratedMessage {
  factory RecoverFromKeyLossRequest({
    KeyLossRecoveryAction? action,
    $core.bool? confirmed,
    $core.bool? acknowledgedDataLossWindow,
  }) {
    final result = RecoverFromKeyLossRequest._();
    if (action != null) result.action = action;
    if (confirmed != null) result.confirmed = confirmed;
    if (acknowledgedDataLossWindow != null)
      result.acknowledgedDataLossWindow = acknowledgedDataLossWindow;
    return result;
  }

  RecoverFromKeyLossRequest._();

  factory RecoverFromKeyLossRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecoverFromKeyLossRequest()..mergeFromBuffer(data, registry);
  factory RecoverFromKeyLossRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecoverFromKeyLossRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RecoverFromKeyLossRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RecoverFromKeyLossRequest.$_createMessage)
    ..aE<KeyLossRecoveryAction>(1, _omitFieldNames ? '' : 'action',
        enumValues: KeyLossRecoveryAction.values)
    ..aOB(2, _omitFieldNames ? '' : 'confirmed')
    ..aOB(3, _omitFieldNames ? '' : 'acknowledgedDataLossWindow')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecoverFromKeyLossRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecoverFromKeyLossRequest copyWith(
          void Function(RecoverFromKeyLossRequest) updates) =>
      super.copyWith((message) => updates(message as RecoverFromKeyLossRequest))
          as RecoverFromKeyLossRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RecoverFromKeyLossRequest() / RecoverFromKeyLossRequest.new instead')
  static RecoverFromKeyLossRequest create() => RecoverFromKeyLossRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RecoverFromKeyLossRequest._();
  @$core.override
  RecoverFromKeyLossRequest createEmptyInstance() =>
      RecoverFromKeyLossRequest._();
  @$core.pragma('dart2js:noInline')
  static RecoverFromKeyLossRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RecoverFromKeyLossRequest>(
          RecoverFromKeyLossRequest.$_createMessage);
  static RecoverFromKeyLossRequest? _defaultInstance;

  @$pb.TagNumber(1)
  KeyLossRecoveryAction get action => $_getN(0);
  @$pb.TagNumber(1)
  set action(KeyLossRecoveryAction value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAction() => $_has(0);
  @$pb.TagNumber(1)
  void clearAction() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get confirmed => $_getBF(1);
  @$pb.TagNumber(2)
  set confirmed($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasConfirmed() => $_has(1);
  @$pb.TagNumber(2)
  void clearConfirmed() => $_clearField(2);

  /// Required for PROMOTE_PREDECESSOR: acknowledges everything written since the
  /// encryption swap is absent from the retained predecessor.
  @$pb.TagNumber(3)
  $core.bool get acknowledgedDataLossWindow => $_getBF(2);
  @$pb.TagNumber(3)
  set acknowledgedDataLossWindow($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAcknowledgedDataLossWindow() => $_has(2);
  @$pb.TagNumber(3)
  void clearAcknowledgedDataLossWindow() => $_clearField(3);
}

class RecoverFromKeyLossResponse extends $pb.GeneratedMessage {
  factory RecoverFromKeyLossResponse({
    $core.String? archivedUnreadablePath,
    DatabaseSecurityStatus? status,
  }) {
    final result = RecoverFromKeyLossResponse._();
    if (archivedUnreadablePath != null)
      result.archivedUnreadablePath = archivedUnreadablePath;
    if (status != null) result.status = status;
    return result;
  }

  RecoverFromKeyLossResponse._();

  factory RecoverFromKeyLossResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecoverFromKeyLossResponse()..mergeFromBuffer(data, registry);
  factory RecoverFromKeyLossResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecoverFromKeyLossResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RecoverFromKeyLossResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RecoverFromKeyLossResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'archivedUnreadablePath')
    ..aOM<DatabaseSecurityStatus>(2, _omitFieldNames ? '' : 'status',
        subBuilder: DatabaseSecurityStatus.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecoverFromKeyLossResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecoverFromKeyLossResponse copyWith(
          void Function(RecoverFromKeyLossResponse) updates) =>
      super.copyWith(
              (message) => updates(message as RecoverFromKeyLossResponse))
          as RecoverFromKeyLossResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RecoverFromKeyLossResponse() / RecoverFromKeyLossResponse.new instead')
  static RecoverFromKeyLossResponse create() => RecoverFromKeyLossResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      RecoverFromKeyLossResponse._();
  @$core.override
  RecoverFromKeyLossResponse createEmptyInstance() =>
      RecoverFromKeyLossResponse._();
  @$core.pragma('dart2js:noInline')
  static RecoverFromKeyLossResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RecoverFromKeyLossResponse>(
          RecoverFromKeyLossResponse.$_createMessage);
  static RecoverFromKeyLossResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get archivedUnreadablePath => $_getSZ(0);
  @$pb.TagNumber(1)
  set archivedUnreadablePath($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasArchivedUnreadablePath() => $_has(0);
  @$pb.TagNumber(1)
  void clearArchivedUnreadablePath() => $_clearField(1);

  @$pb.TagNumber(2)
  DatabaseSecurityStatus get status => $_getN(1);
  @$pb.TagNumber(2)
  set status(DatabaseSecurityStatus value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasStatus() => $_has(1);
  @$pb.TagNumber(2)
  void clearStatus() => $_clearField(2);
  @$pb.TagNumber(2)
  DatabaseSecurityStatus ensureStatus() => $_ensure(1);
}

class RetireDatabaseRequest extends $pb.GeneratedMessage {
  factory RetireDatabaseRequest({
    $core.bool? confirmed,
    $core.bool? clientKeyHolderQuiesced,
    $core.bool? kekDestroyedInKeystore,
    $core.bool? removeEncryptedFiles,
    $core.bool? prepareOnly,
  }) {
    final result = RetireDatabaseRequest._();
    if (confirmed != null) result.confirmed = confirmed;
    if (clientKeyHolderQuiesced != null)
      result.clientKeyHolderQuiesced = clientKeyHolderQuiesced;
    if (kekDestroyedInKeystore != null)
      result.kekDestroyedInKeystore = kekDestroyedInKeystore;
    if (removeEncryptedFiles != null)
      result.removeEncryptedFiles = removeEncryptedFiles;
    if (prepareOnly != null) result.prepareOnly = prepareOnly;
    return result;
  }

  RetireDatabaseRequest._();

  factory RetireDatabaseRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RetireDatabaseRequest()..mergeFromBuffer(data, registry);
  factory RetireDatabaseRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RetireDatabaseRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RetireDatabaseRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RetireDatabaseRequest.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'confirmed')
    ..aOB(2, _omitFieldNames ? '' : 'clientKeyHolderQuiesced')
    ..aOB(3, _omitFieldNames ? '' : 'kekDestroyedInKeystore')
    ..aOB(4, _omitFieldNames ? '' : 'removeEncryptedFiles')
    ..aOB(5, _omitFieldNames ? '' : 'prepareOnly')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RetireDatabaseRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RetireDatabaseRequest copyWith(
          void Function(RetireDatabaseRequest) updates) =>
      super.copyWith((message) => updates(message as RetireDatabaseRequest))
          as RetireDatabaseRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RetireDatabaseRequest() / RetireDatabaseRequest.new instead')
  static RetireDatabaseRequest create() => RetireDatabaseRequest._();
  static $pb.GeneratedMessage $_createMessage() => RetireDatabaseRequest._();
  @$core.override
  RetireDatabaseRequest createEmptyInstance() => RetireDatabaseRequest._();
  @$core.pragma('dart2js:noInline')
  static RetireDatabaseRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RetireDatabaseRequest>(
          RetireDatabaseRequest.$_createMessage);
  static RetireDatabaseRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get confirmed => $_getBF(0);
  @$pb.TagNumber(1)
  set confirmed($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasConfirmed() => $_has(0);
  @$pb.TagNumber(1)
  void clearConfirmed() => $_clearField(1);

  /// Attestation that the desktop unlock agent has zeroed its transient DEK
  /// buffer and has no unlock in flight (zero live key holders, G11).
  @$pb.TagNumber(2)
  $core.bool get clientKeyHolderQuiesced => $_getBF(1);
  @$pb.TagNumber(2)
  set clientKeyHolderQuiesced($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasClientKeyHolderQuiesced() => $_has(1);
  @$pb.TagNumber(2)
  void clearClientKeyHolderQuiesced() => $_clearField(2);

  /// Attestation that the hardware/keystore KEK has been destroyed on the host
  /// (required when prepare_only is false).
  @$pb.TagNumber(3)
  $core.bool get kekDestroyedInKeystore => $_getBF(2);
  @$pb.TagNumber(3)
  set kekDestroyedInKeystore($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasKekDestroyedInKeystore() => $_has(2);
  @$pb.TagNumber(3)
  void clearKekDestroyedInKeystore() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get removeEncryptedFiles => $_getBF(3);
  @$pb.TagNumber(4)
  set removeEncryptedFiles($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRemoveEncryptedFiles() => $_has(3);
  @$pb.TagNumber(4)
  void clearRemoveEncryptedFiles() => $_clearField(4);

  /// Two-phase retirement (TUR-022): when true, verifies every eligibility and
  /// predecessor gate, fences the server into RETIRING with a durable sentinel,
  /// quiesces streams/loops, closes DB handles, and zeroes the orchestrator DEK
  /// BEFORE the client destroys the host KEK. When false, destroys managed
  /// wrappers and writes the durable retirement receipt.
  @$pb.TagNumber(5)
  $core.bool get prepareOnly => $_getBF(4);
  @$pb.TagNumber(5)
  set prepareOnly($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasPrepareOnly() => $_has(4);
  @$pb.TagNumber(5)
  void clearPrepareOnly() => $_clearField(5);
}

class CreateManagedBackupRequest extends $pb.GeneratedMessage {
  factory CreateManagedBackupRequest() => CreateManagedBackupRequest._();

  CreateManagedBackupRequest._();

  factory CreateManagedBackupRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateManagedBackupRequest()..mergeFromBuffer(data, registry);
  factory CreateManagedBackupRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateManagedBackupRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateManagedBackupRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CreateManagedBackupRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateManagedBackupRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateManagedBackupRequest copyWith(
          void Function(CreateManagedBackupRequest) updates) =>
      super.copyWith(
              (message) => updates(message as CreateManagedBackupRequest))
          as CreateManagedBackupRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CreateManagedBackupRequest() / CreateManagedBackupRequest.new instead')
  static CreateManagedBackupRequest create() => CreateManagedBackupRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      CreateManagedBackupRequest._();
  @$core.override
  CreateManagedBackupRequest createEmptyInstance() =>
      CreateManagedBackupRequest._();
  @$core.pragma('dart2js:noInline')
  static CreateManagedBackupRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateManagedBackupRequest>(
          CreateManagedBackupRequest.$_createMessage);
  static CreateManagedBackupRequest? _defaultInstance;
}

class CreateManagedBackupResponse extends $pb.GeneratedMessage {
  factory CreateManagedBackupResponse({
    $core.String? backupId,
    $core.bool? encrypted,
    $fixnum.Int64? databaseSizeBytes,
    $core.String? databaseSha256,
    $core.String? schemaVersion,
  }) {
    final result = CreateManagedBackupResponse._();
    if (backupId != null) result.backupId = backupId;
    if (encrypted != null) result.encrypted = encrypted;
    if (databaseSizeBytes != null) result.databaseSizeBytes = databaseSizeBytes;
    if (databaseSha256 != null) result.databaseSha256 = databaseSha256;
    if (schemaVersion != null) result.schemaVersion = schemaVersion;
    return result;
  }

  CreateManagedBackupResponse._();

  factory CreateManagedBackupResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateManagedBackupResponse()..mergeFromBuffer(data, registry);
  factory CreateManagedBackupResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateManagedBackupResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateManagedBackupResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CreateManagedBackupResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'backupId')
    ..aOB(2, _omitFieldNames ? '' : 'encrypted')
    ..aInt64(3, _omitFieldNames ? '' : 'databaseSizeBytes')
    ..aOS(4, _omitFieldNames ? '' : 'databaseSha256')
    ..aOS(5, _omitFieldNames ? '' : 'schemaVersion')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateManagedBackupResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateManagedBackupResponse copyWith(
          void Function(CreateManagedBackupResponse) updates) =>
      super.copyWith(
              (message) => updates(message as CreateManagedBackupResponse))
          as CreateManagedBackupResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CreateManagedBackupResponse() / CreateManagedBackupResponse.new instead')
  static CreateManagedBackupResponse create() =>
      CreateManagedBackupResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      CreateManagedBackupResponse._();
  @$core.override
  CreateManagedBackupResponse createEmptyInstance() =>
      CreateManagedBackupResponse._();
  @$core.pragma('dart2js:noInline')
  static CreateManagedBackupResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateManagedBackupResponse>(
          CreateManagedBackupResponse.$_createMessage);
  static CreateManagedBackupResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get backupId => $_getSZ(0);
  @$pb.TagNumber(1)
  set backupId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasBackupId() => $_has(0);
  @$pb.TagNumber(1)
  void clearBackupId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get encrypted => $_getBF(1);
  @$pb.TagNumber(2)
  set encrypted($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEncrypted() => $_has(1);
  @$pb.TagNumber(2)
  void clearEncrypted() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get databaseSizeBytes => $_getI64(2);
  @$pb.TagNumber(3)
  set databaseSizeBytes($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDatabaseSizeBytes() => $_has(2);
  @$pb.TagNumber(3)
  void clearDatabaseSizeBytes() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get databaseSha256 => $_getSZ(3);
  @$pb.TagNumber(4)
  set databaseSha256($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasDatabaseSha256() => $_has(3);
  @$pb.TagNumber(4)
  void clearDatabaseSha256() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get schemaVersion => $_getSZ(4);
  @$pb.TagNumber(5)
  set schemaVersion($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasSchemaVersion() => $_has(4);
  @$pb.TagNumber(5)
  void clearSchemaVersion() => $_clearField(5);
}

class DestroyPlaintextPredecessorsRequest extends $pb.GeneratedMessage {
  factory DestroyPlaintextPredecessorsRequest({
    $core.bool? confirmed,
  }) {
    final result = DestroyPlaintextPredecessorsRequest._();
    if (confirmed != null) result.confirmed = confirmed;
    return result;
  }

  DestroyPlaintextPredecessorsRequest._();

  factory DestroyPlaintextPredecessorsRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DestroyPlaintextPredecessorsRequest()..mergeFromBuffer(data, registry);
  factory DestroyPlaintextPredecessorsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DestroyPlaintextPredecessorsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DestroyPlaintextPredecessorsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DestroyPlaintextPredecessorsRequest.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'confirmed')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DestroyPlaintextPredecessorsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DestroyPlaintextPredecessorsRequest copyWith(
          void Function(DestroyPlaintextPredecessorsRequest) updates) =>
      super.copyWith((message) =>
              updates(message as DestroyPlaintextPredecessorsRequest))
          as DestroyPlaintextPredecessorsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DestroyPlaintextPredecessorsRequest() / DestroyPlaintextPredecessorsRequest.new instead')
  static DestroyPlaintextPredecessorsRequest create() =>
      DestroyPlaintextPredecessorsRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      DestroyPlaintextPredecessorsRequest._();
  @$core.override
  DestroyPlaintextPredecessorsRequest createEmptyInstance() =>
      DestroyPlaintextPredecessorsRequest._();
  @$core.pragma('dart2js:noInline')
  static DestroyPlaintextPredecessorsRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              DestroyPlaintextPredecessorsRequest>(
          DestroyPlaintextPredecessorsRequest.$_createMessage);
  static DestroyPlaintextPredecessorsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get confirmed => $_getBF(0);
  @$pb.TagNumber(1)
  set confirmed($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasConfirmed() => $_has(0);
  @$pb.TagNumber(1)
  void clearConfirmed() => $_clearField(1);
}

class DestroyPlaintextPredecessorsResponse extends $pb.GeneratedMessage {
  factory DestroyPlaintextPredecessorsResponse({
    $core.Iterable<$core.String>? removedPaths,
    DatabaseSecurityStatus? status,
  }) {
    final result = DestroyPlaintextPredecessorsResponse._();
    if (removedPaths != null) result.removedPaths.addAll(removedPaths);
    if (status != null) result.status = status;
    return result;
  }

  DestroyPlaintextPredecessorsResponse._();

  factory DestroyPlaintextPredecessorsResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DestroyPlaintextPredecessorsResponse()..mergeFromBuffer(data, registry);
  factory DestroyPlaintextPredecessorsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DestroyPlaintextPredecessorsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DestroyPlaintextPredecessorsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DestroyPlaintextPredecessorsResponse.$_createMessage)
    ..pPS(1, _omitFieldNames ? '' : 'removedPaths')
    ..aOM<DatabaseSecurityStatus>(2, _omitFieldNames ? '' : 'status',
        subBuilder: DatabaseSecurityStatus.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DestroyPlaintextPredecessorsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DestroyPlaintextPredecessorsResponse copyWith(
          void Function(DestroyPlaintextPredecessorsResponse) updates) =>
      super.copyWith((message) =>
              updates(message as DestroyPlaintextPredecessorsResponse))
          as DestroyPlaintextPredecessorsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DestroyPlaintextPredecessorsResponse() / DestroyPlaintextPredecessorsResponse.new instead')
  static DestroyPlaintextPredecessorsResponse create() =>
      DestroyPlaintextPredecessorsResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      DestroyPlaintextPredecessorsResponse._();
  @$core.override
  DestroyPlaintextPredecessorsResponse createEmptyInstance() =>
      DestroyPlaintextPredecessorsResponse._();
  @$core.pragma('dart2js:noInline')
  static DestroyPlaintextPredecessorsResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              DestroyPlaintextPredecessorsResponse>(
          DestroyPlaintextPredecessorsResponse.$_createMessage);
  static DestroyPlaintextPredecessorsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$core.String> get removedPaths => $_getList(0);

  @$pb.TagNumber(2)
  DatabaseSecurityStatus get status => $_getN(1);
  @$pb.TagNumber(2)
  set status(DatabaseSecurityStatus value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasStatus() => $_has(1);
  @$pb.TagNumber(2)
  void clearStatus() => $_clearField(2);
  @$pb.TagNumber(2)
  DatabaseSecurityStatus ensureStatus() => $_ensure(1);
}

class DatabaseRetirementReceipt extends $pb.GeneratedMessage {
  factory DatabaseRetirementReceipt({
    $core.String? retiredAt,
    KeyCustodyClass? custodyClass,
    $core.bool? zeroLiveKeyHolders,
    $core.bool? clientKeyHolderQuiesced,
    $core.Iterable<$core.String>? destroyedWrappers,
    $core.Iterable<$core.String>? retiredManagedArtifacts,
    $core.Iterable<$core.String>? disclosedExternalArtifacts,
    $fixnum.Int64? residualStorageBytes,
    $core.String? honestyNotice,
  }) {
    final result = DatabaseRetirementReceipt._();
    if (retiredAt != null) result.retiredAt = retiredAt;
    if (custodyClass != null) result.custodyClass = custodyClass;
    if (zeroLiveKeyHolders != null)
      result.zeroLiveKeyHolders = zeroLiveKeyHolders;
    if (clientKeyHolderQuiesced != null)
      result.clientKeyHolderQuiesced = clientKeyHolderQuiesced;
    if (destroyedWrappers != null)
      result.destroyedWrappers.addAll(destroyedWrappers);
    if (retiredManagedArtifacts != null)
      result.retiredManagedArtifacts.addAll(retiredManagedArtifacts);
    if (disclosedExternalArtifacts != null)
      result.disclosedExternalArtifacts.addAll(disclosedExternalArtifacts);
    if (residualStorageBytes != null)
      result.residualStorageBytes = residualStorageBytes;
    if (honestyNotice != null) result.honestyNotice = honestyNotice;
    return result;
  }

  DatabaseRetirementReceipt._();

  factory DatabaseRetirementReceipt.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DatabaseRetirementReceipt()..mergeFromBuffer(data, registry);
  factory DatabaseRetirementReceipt.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DatabaseRetirementReceipt()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DatabaseRetirementReceipt',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DatabaseRetirementReceipt.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'retiredAt')
    ..aE<KeyCustodyClass>(2, _omitFieldNames ? '' : 'custodyClass',
        enumValues: KeyCustodyClass.values)
    ..aOB(3, _omitFieldNames ? '' : 'zeroLiveKeyHolders')
    ..aOB(4, _omitFieldNames ? '' : 'clientKeyHolderQuiesced')
    ..pPS(5, _omitFieldNames ? '' : 'destroyedWrappers')
    ..pPS(6, _omitFieldNames ? '' : 'retiredManagedArtifacts')
    ..pPS(7, _omitFieldNames ? '' : 'disclosedExternalArtifacts')
    ..aInt64(8, _omitFieldNames ? '' : 'residualStorageBytes')
    ..aOS(9, _omitFieldNames ? '' : 'honestyNotice')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DatabaseRetirementReceipt clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DatabaseRetirementReceipt copyWith(
          void Function(DatabaseRetirementReceipt) updates) =>
      super.copyWith((message) => updates(message as DatabaseRetirementReceipt))
          as DatabaseRetirementReceipt;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DatabaseRetirementReceipt() / DatabaseRetirementReceipt.new instead')
  static DatabaseRetirementReceipt create() => DatabaseRetirementReceipt._();
  static $pb.GeneratedMessage $_createMessage() =>
      DatabaseRetirementReceipt._();
  @$core.override
  DatabaseRetirementReceipt createEmptyInstance() =>
      DatabaseRetirementReceipt._();
  @$core.pragma('dart2js:noInline')
  static DatabaseRetirementReceipt getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DatabaseRetirementReceipt>(
          DatabaseRetirementReceipt.$_createMessage);
  static DatabaseRetirementReceipt? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get retiredAt => $_getSZ(0);
  @$pb.TagNumber(1)
  set retiredAt($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRetiredAt() => $_has(0);
  @$pb.TagNumber(1)
  void clearRetiredAt() => $_clearField(1);

  @$pb.TagNumber(2)
  KeyCustodyClass get custodyClass => $_getN(1);
  @$pb.TagNumber(2)
  set custodyClass(KeyCustodyClass value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasCustodyClass() => $_has(1);
  @$pb.TagNumber(2)
  void clearCustodyClass() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get zeroLiveKeyHolders => $_getBF(2);
  @$pb.TagNumber(3)
  set zeroLiveKeyHolders($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasZeroLiveKeyHolders() => $_has(2);
  @$pb.TagNumber(3)
  void clearZeroLiveKeyHolders() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get clientKeyHolderQuiesced => $_getBF(3);
  @$pb.TagNumber(4)
  set clientKeyHolderQuiesced($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasClientKeyHolderQuiesced() => $_has(3);
  @$pb.TagNumber(4)
  void clearClientKeyHolderQuiesced() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<$core.String> get destroyedWrappers => $_getList(4);

  @$pb.TagNumber(6)
  $pb.PbList<$core.String> get retiredManagedArtifacts => $_getList(5);

  @$pb.TagNumber(7)
  $pb.PbList<$core.String> get disclosedExternalArtifacts => $_getList(6);

  @$pb.TagNumber(8)
  $fixnum.Int64 get residualStorageBytes => $_getI64(7);
  @$pb.TagNumber(8)
  set residualStorageBytes($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasResidualStorageBytes() => $_has(7);
  @$pb.TagNumber(8)
  void clearResidualStorageBytes() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get honestyNotice => $_getSZ(8);
  @$pb.TagNumber(9)
  set honestyNotice($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasHonestyNotice() => $_has(8);
  @$pb.TagNumber(9)
  void clearHonestyNotice() => $_clearField(9);
}

class RetireDatabaseResponse extends $pb.GeneratedMessage {
  factory RetireDatabaseResponse({
    DatabaseRetirementReceipt? receipt,
    DatabaseSecurityStatus? status,
  }) {
    final result = RetireDatabaseResponse._();
    if (receipt != null) result.receipt = receipt;
    if (status != null) result.status = status;
    return result;
  }

  RetireDatabaseResponse._();

  factory RetireDatabaseResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RetireDatabaseResponse()..mergeFromBuffer(data, registry);
  factory RetireDatabaseResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RetireDatabaseResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RetireDatabaseResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RetireDatabaseResponse.$_createMessage)
    ..aOM<DatabaseRetirementReceipt>(1, _omitFieldNames ? '' : 'receipt',
        subBuilder: DatabaseRetirementReceipt.$_createMessage)
    ..aOM<DatabaseSecurityStatus>(2, _omitFieldNames ? '' : 'status',
        subBuilder: DatabaseSecurityStatus.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RetireDatabaseResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RetireDatabaseResponse copyWith(
          void Function(RetireDatabaseResponse) updates) =>
      super.copyWith((message) => updates(message as RetireDatabaseResponse))
          as RetireDatabaseResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RetireDatabaseResponse() / RetireDatabaseResponse.new instead')
  static RetireDatabaseResponse create() => RetireDatabaseResponse._();
  static $pb.GeneratedMessage $_createMessage() => RetireDatabaseResponse._();
  @$core.override
  RetireDatabaseResponse createEmptyInstance() => RetireDatabaseResponse._();
  @$core.pragma('dart2js:noInline')
  static RetireDatabaseResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RetireDatabaseResponse>(
          RetireDatabaseResponse.$_createMessage);
  static RetireDatabaseResponse? _defaultInstance;

  @$pb.TagNumber(1)
  DatabaseRetirementReceipt get receipt => $_getN(0);
  @$pb.TagNumber(1)
  set receipt(DatabaseRetirementReceipt value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasReceipt() => $_has(0);
  @$pb.TagNumber(1)
  void clearReceipt() => $_clearField(1);
  @$pb.TagNumber(1)
  DatabaseRetirementReceipt ensureReceipt() => $_ensure(0);

  @$pb.TagNumber(2)
  DatabaseSecurityStatus get status => $_getN(1);
  @$pb.TagNumber(2)
  set status(DatabaseSecurityStatus value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasStatus() => $_has(1);
  @$pb.TagNumber(2)
  void clearStatus() => $_clearField(2);
  @$pb.TagNumber(2)
  DatabaseSecurityStatus ensureStatus() => $_ensure(1);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
