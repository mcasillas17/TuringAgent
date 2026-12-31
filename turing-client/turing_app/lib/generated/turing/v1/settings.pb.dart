// This is a generated file - do not edit.
//
// Generated from turing/v1/settings.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;

import 'settings.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'settings.pbenum.dart';

/// Specialist delegation runtime limits and toggle.
class DelegationServerSettings extends $pb.GeneratedMessage {
  factory DelegationServerSettings({
    $core.bool? agentTeamEnabled,
    $core.int? maxDelegationsPerRun,
    $core.int? delegationResultMaxBytes,
    $fixnum.Int64? revision,
    $core.bool? unavailable,
  }) {
    final result = DelegationServerSettings._();
    if (agentTeamEnabled != null) result.agentTeamEnabled = agentTeamEnabled;
    if (maxDelegationsPerRun != null)
      result.maxDelegationsPerRun = maxDelegationsPerRun;
    if (delegationResultMaxBytes != null)
      result.delegationResultMaxBytes = delegationResultMaxBytes;
    if (revision != null) result.revision = revision;
    if (unavailable != null) result.unavailable = unavailable;
    return result;
  }

  DelegationServerSettings._();

  factory DelegationServerSettings.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DelegationServerSettings()..mergeFromBuffer(data, registry);
  factory DelegationServerSettings.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DelegationServerSettings()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DelegationServerSettings',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DelegationServerSettings.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'agentTeamEnabled')
    ..aI(2, _omitFieldNames ? '' : 'maxDelegationsPerRun')
    ..aI(3, _omitFieldNames ? '' : 'delegationResultMaxBytes')
    ..aInt64(4, _omitFieldNames ? '' : 'revision')
    ..aOB(5, _omitFieldNames ? '' : 'unavailable')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DelegationServerSettings clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DelegationServerSettings copyWith(
          void Function(DelegationServerSettings) updates) =>
      super.copyWith((message) => updates(message as DelegationServerSettings))
          as DelegationServerSettings;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DelegationServerSettings() / DelegationServerSettings.new instead')
  static DelegationServerSettings create() => DelegationServerSettings._();
  static $pb.GeneratedMessage $_createMessage() => DelegationServerSettings._();
  @$core.override
  DelegationServerSettings createEmptyInstance() =>
      DelegationServerSettings._();
  @$core.pragma('dart2js:noInline')
  static DelegationServerSettings getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DelegationServerSettings>(
          DelegationServerSettings.$_createMessage);
  static DelegationServerSettings? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get agentTeamEnabled => $_getBF(0);
  @$pb.TagNumber(1)
  set agentTeamEnabled($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAgentTeamEnabled() => $_has(0);
  @$pb.TagNumber(1)
  void clearAgentTeamEnabled() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.int get maxDelegationsPerRun => $_getIZ(1);
  @$pb.TagNumber(2)
  set maxDelegationsPerRun($core.int value) => $_setSignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasMaxDelegationsPerRun() => $_has(1);
  @$pb.TagNumber(2)
  void clearMaxDelegationsPerRun() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get delegationResultMaxBytes => $_getIZ(2);
  @$pb.TagNumber(3)
  set delegationResultMaxBytes($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDelegationResultMaxBytes() => $_has(2);
  @$pb.TagNumber(3)
  void clearDelegationResultMaxBytes() => $_clearField(3);

  /// Monotonic compare-and-set revision for this group (0 when unset in SQLite).
  @$pb.TagNumber(4)
  $fixnum.Int64 get revision => $_getI64(3);
  @$pb.TagNumber(4)
  set revision($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRevision() => $_has(3);
  @$pb.TagNumber(4)
  void clearRevision() => $_clearField(4);

  /// True when the stored group JSON could not be parsed and fell back to the
  /// startup environment baseline. Saving at `revision` repairs it.
  @$pb.TagNumber(5)
  $core.bool get unavailable => $_getBF(4);
  @$pb.TagNumber(5)
  set unavailable($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasUnavailable() => $_has(4);
  @$pb.TagNumber(5)
  void clearUnavailable() => $_clearField(5);
}

/// Approval TTL settings applied live to newly created approvals.
class ApprovalsServerSettings extends $pb.GeneratedMessage {
  factory ApprovalsServerSettings({
    $core.int? approvalTimeoutMs,
    $fixnum.Int64? revision,
    $core.bool? unavailable,
  }) {
    final result = ApprovalsServerSettings._();
    if (approvalTimeoutMs != null) result.approvalTimeoutMs = approvalTimeoutMs;
    if (revision != null) result.revision = revision;
    if (unavailable != null) result.unavailable = unavailable;
    return result;
  }

  ApprovalsServerSettings._();

  factory ApprovalsServerSettings.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApprovalsServerSettings()..mergeFromBuffer(data, registry);
  factory ApprovalsServerSettings.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApprovalsServerSettings()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ApprovalsServerSettings',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ApprovalsServerSettings.$_createMessage)
    ..aI(1, _omitFieldNames ? '' : 'approvalTimeoutMs')
    ..aInt64(2, _omitFieldNames ? '' : 'revision')
    ..aOB(3, _omitFieldNames ? '' : 'unavailable')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApprovalsServerSettings clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApprovalsServerSettings copyWith(
          void Function(ApprovalsServerSettings) updates) =>
      super.copyWith((message) => updates(message as ApprovalsServerSettings))
          as ApprovalsServerSettings;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ApprovalsServerSettings() / ApprovalsServerSettings.new instead')
  static ApprovalsServerSettings create() => ApprovalsServerSettings._();
  static $pb.GeneratedMessage $_createMessage() => ApprovalsServerSettings._();
  @$core.override
  ApprovalsServerSettings createEmptyInstance() => ApprovalsServerSettings._();
  @$core.pragma('dart2js:noInline')
  static ApprovalsServerSettings getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ApprovalsServerSettings>(
          ApprovalsServerSettings.$_createMessage);
  static ApprovalsServerSettings? _defaultInstance;

  @$pb.TagNumber(1)
  $core.int get approvalTimeoutMs => $_getIZ(0);
  @$pb.TagNumber(1)
  set approvalTimeoutMs($core.int value) => $_setSignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasApprovalTimeoutMs() => $_has(0);
  @$pb.TagNumber(1)
  void clearApprovalTimeoutMs() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get revision => $_getI64(1);
  @$pb.TagNumber(2)
  set revision($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRevision() => $_has(1);
  @$pb.TagNumber(2)
  void clearRevision() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get unavailable => $_getBF(2);
  @$pb.TagNumber(3)
  set unavailable($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasUnavailable() => $_has(2);
  @$pb.TagNumber(3)
  void clearUnavailable() => $_clearField(3);
}

/// Model delta coalescing settings (TUR-011) applied live to the runtime
/// delta batcher. Zero on either field disables coalescing.
class StreamingServerSettings extends $pb.GeneratedMessage {
  factory StreamingServerSettings({
    $core.int? deltaFlushIntervalMs,
    $core.int? deltaFlushMaxBytes,
    $fixnum.Int64? revision,
    $core.bool? unavailable,
  }) {
    final result = StreamingServerSettings._();
    if (deltaFlushIntervalMs != null)
      result.deltaFlushIntervalMs = deltaFlushIntervalMs;
    if (deltaFlushMaxBytes != null)
      result.deltaFlushMaxBytes = deltaFlushMaxBytes;
    if (revision != null) result.revision = revision;
    if (unavailable != null) result.unavailable = unavailable;
    return result;
  }

  StreamingServerSettings._();

  factory StreamingServerSettings.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StreamingServerSettings()..mergeFromBuffer(data, registry);
  factory StreamingServerSettings.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StreamingServerSettings()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StreamingServerSettings',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: StreamingServerSettings.$_createMessage)
    ..aI(1, _omitFieldNames ? '' : 'deltaFlushIntervalMs')
    ..aI(2, _omitFieldNames ? '' : 'deltaFlushMaxBytes')
    ..aInt64(3, _omitFieldNames ? '' : 'revision')
    ..aOB(4, _omitFieldNames ? '' : 'unavailable')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StreamingServerSettings clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StreamingServerSettings copyWith(
          void Function(StreamingServerSettings) updates) =>
      super.copyWith((message) => updates(message as StreamingServerSettings))
          as StreamingServerSettings;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use StreamingServerSettings() / StreamingServerSettings.new instead')
  static StreamingServerSettings create() => StreamingServerSettings._();
  static $pb.GeneratedMessage $_createMessage() => StreamingServerSettings._();
  @$core.override
  StreamingServerSettings createEmptyInstance() => StreamingServerSettings._();
  @$core.pragma('dart2js:noInline')
  static StreamingServerSettings getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StreamingServerSettings>(
          StreamingServerSettings.$_createMessage);
  static StreamingServerSettings? _defaultInstance;

  @$pb.TagNumber(1)
  $core.int get deltaFlushIntervalMs => $_getIZ(0);
  @$pb.TagNumber(1)
  set deltaFlushIntervalMs($core.int value) => $_setSignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDeltaFlushIntervalMs() => $_has(0);
  @$pb.TagNumber(1)
  void clearDeltaFlushIntervalMs() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.int get deltaFlushMaxBytes => $_getIZ(1);
  @$pb.TagNumber(2)
  set deltaFlushMaxBytes($core.int value) => $_setSignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDeltaFlushMaxBytes() => $_has(1);
  @$pb.TagNumber(2)
  void clearDeltaFlushMaxBytes() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get revision => $_getI64(2);
  @$pb.TagNumber(3)
  set revision($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRevision() => $_has(2);
  @$pb.TagNumber(3)
  void clearRevision() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get unavailable => $_getBF(3);
  @$pb.TagNumber(4)
  set unavailable($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasUnavailable() => $_has(3);
  @$pb.TagNumber(4)
  void clearUnavailable() => $_clearField(4);
}

/// Queue wait bounds and retry limits applied live to the runtime dispatcher.
class QueueServerSettings extends $pb.GeneratedMessage {
  factory QueueServerSettings({
    $fixnum.Int64? queueMaxWaitMs,
    $fixnum.Int64? queueNoWorkerTimeoutMs,
    $core.String? queueTimeoutPolicy,
    $core.int? jobMaxAttempts,
    $fixnum.Int64? revision,
    $core.bool? unavailable,
  }) {
    final result = QueueServerSettings._();
    if (queueMaxWaitMs != null) result.queueMaxWaitMs = queueMaxWaitMs;
    if (queueNoWorkerTimeoutMs != null)
      result.queueNoWorkerTimeoutMs = queueNoWorkerTimeoutMs;
    if (queueTimeoutPolicy != null)
      result.queueTimeoutPolicy = queueTimeoutPolicy;
    if (jobMaxAttempts != null) result.jobMaxAttempts = jobMaxAttempts;
    if (revision != null) result.revision = revision;
    if (unavailable != null) result.unavailable = unavailable;
    return result;
  }

  QueueServerSettings._();

  factory QueueServerSettings.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      QueueServerSettings()..mergeFromBuffer(data, registry);
  factory QueueServerSettings.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      QueueServerSettings()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'QueueServerSettings',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: QueueServerSettings.$_createMessage)
    ..aInt64(1, _omitFieldNames ? '' : 'queueMaxWaitMs')
    ..aInt64(2, _omitFieldNames ? '' : 'queueNoWorkerTimeoutMs')
    ..aOS(3, _omitFieldNames ? '' : 'queueTimeoutPolicy')
    ..aI(4, _omitFieldNames ? '' : 'jobMaxAttempts')
    ..aInt64(5, _omitFieldNames ? '' : 'revision')
    ..aOB(6, _omitFieldNames ? '' : 'unavailable')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  QueueServerSettings clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  QueueServerSettings copyWith(void Function(QueueServerSettings) updates) =>
      super.copyWith((message) => updates(message as QueueServerSettings))
          as QueueServerSettings;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use QueueServerSettings() / QueueServerSettings.new instead')
  static QueueServerSettings create() => QueueServerSettings._();
  static $pb.GeneratedMessage $_createMessage() => QueueServerSettings._();
  @$core.override
  QueueServerSettings createEmptyInstance() => QueueServerSettings._();
  @$core.pragma('dart2js:noInline')
  static QueueServerSettings getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<QueueServerSettings>(
          QueueServerSettings.$_createMessage);
  static QueueServerSettings? _defaultInstance;

  @$pb.TagNumber(1)
  $fixnum.Int64 get queueMaxWaitMs => $_getI64(0);
  @$pb.TagNumber(1)
  set queueMaxWaitMs($fixnum.Int64 value) => $_setInt64(0, value);
  @$pb.TagNumber(1)
  $core.bool hasQueueMaxWaitMs() => $_has(0);
  @$pb.TagNumber(1)
  void clearQueueMaxWaitMs() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get queueNoWorkerTimeoutMs => $_getI64(1);
  @$pb.TagNumber(2)
  set queueNoWorkerTimeoutMs($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasQueueNoWorkerTimeoutMs() => $_has(1);
  @$pb.TagNumber(2)
  void clearQueueNoWorkerTimeoutMs() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get queueTimeoutPolicy => $_getSZ(2);
  @$pb.TagNumber(3)
  set queueTimeoutPolicy($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasQueueTimeoutPolicy() => $_has(2);
  @$pb.TagNumber(3)
  void clearQueueTimeoutPolicy() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.int get jobMaxAttempts => $_getIZ(3);
  @$pb.TagNumber(4)
  set jobMaxAttempts($core.int value) => $_setSignedInt32(3, value);
  @$pb.TagNumber(4)
  $core.bool hasJobMaxAttempts() => $_has(3);
  @$pb.TagNumber(4)
  void clearJobMaxAttempts() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get revision => $_getI64(4);
  @$pb.TagNumber(5)
  set revision($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasRevision() => $_has(4);
  @$pb.TagNumber(5)
  void clearRevision() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get unavailable => $_getBF(5);
  @$pb.TagNumber(6)
  set unavailable($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasUnavailable() => $_has(5);
  @$pb.TagNumber(6)
  void clearUnavailable() => $_clearField(6);
}

/// Bounded retention policies (TUR-017). Zero on any day limit preserves data
/// indefinitely (the default for every category). Audit pruning removes only
/// high-volume operational trace actions and always preserves immutable
/// security, consent, approval, deletion, settings, and key-custody evidence.
class RetentionServerSettings extends $pb.GeneratedMessage {
  factory RetentionServerSettings({
    $core.int? eventsDays,
    $core.int? auditDays,
    $core.int? toolResultsDays,
    $core.int? rejectedCandidatesDays,
    $core.int? channelEnvelopesDays,
    $core.int? trashDays,
    $core.int? batchLimit,
    $fixnum.Int64? revision,
    $core.bool? unavailable,
  }) {
    final result = RetentionServerSettings._();
    if (eventsDays != null) result.eventsDays = eventsDays;
    if (auditDays != null) result.auditDays = auditDays;
    if (toolResultsDays != null) result.toolResultsDays = toolResultsDays;
    if (rejectedCandidatesDays != null)
      result.rejectedCandidatesDays = rejectedCandidatesDays;
    if (channelEnvelopesDays != null)
      result.channelEnvelopesDays = channelEnvelopesDays;
    if (trashDays != null) result.trashDays = trashDays;
    if (batchLimit != null) result.batchLimit = batchLimit;
    if (revision != null) result.revision = revision;
    if (unavailable != null) result.unavailable = unavailable;
    return result;
  }

  RetentionServerSettings._();

  factory RetentionServerSettings.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RetentionServerSettings()..mergeFromBuffer(data, registry);
  factory RetentionServerSettings.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RetentionServerSettings()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RetentionServerSettings',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RetentionServerSettings.$_createMessage)
    ..aI(1, _omitFieldNames ? '' : 'eventsDays')
    ..aI(2, _omitFieldNames ? '' : 'auditDays')
    ..aI(3, _omitFieldNames ? '' : 'toolResultsDays')
    ..aI(4, _omitFieldNames ? '' : 'rejectedCandidatesDays')
    ..aI(5, _omitFieldNames ? '' : 'channelEnvelopesDays')
    ..aI(6, _omitFieldNames ? '' : 'trashDays')
    ..aI(7, _omitFieldNames ? '' : 'batchLimit')
    ..aInt64(8, _omitFieldNames ? '' : 'revision')
    ..aOB(9, _omitFieldNames ? '' : 'unavailable')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RetentionServerSettings clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RetentionServerSettings copyWith(
          void Function(RetentionServerSettings) updates) =>
      super.copyWith((message) => updates(message as RetentionServerSettings))
          as RetentionServerSettings;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RetentionServerSettings() / RetentionServerSettings.new instead')
  static RetentionServerSettings create() => RetentionServerSettings._();
  static $pb.GeneratedMessage $_createMessage() => RetentionServerSettings._();
  @$core.override
  RetentionServerSettings createEmptyInstance() => RetentionServerSettings._();
  @$core.pragma('dart2js:noInline')
  static RetentionServerSettings getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RetentionServerSettings>(
          RetentionServerSettings.$_createMessage);
  static RetentionServerSettings? _defaultInstance;

  @$pb.TagNumber(1)
  $core.int get eventsDays => $_getIZ(0);
  @$pb.TagNumber(1)
  set eventsDays($core.int value) => $_setSignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasEventsDays() => $_has(0);
  @$pb.TagNumber(1)
  void clearEventsDays() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.int get auditDays => $_getIZ(1);
  @$pb.TagNumber(2)
  set auditDays($core.int value) => $_setSignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAuditDays() => $_has(1);
  @$pb.TagNumber(2)
  void clearAuditDays() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get toolResultsDays => $_getIZ(2);
  @$pb.TagNumber(3)
  set toolResultsDays($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasToolResultsDays() => $_has(2);
  @$pb.TagNumber(3)
  void clearToolResultsDays() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.int get rejectedCandidatesDays => $_getIZ(3);
  @$pb.TagNumber(4)
  set rejectedCandidatesDays($core.int value) => $_setSignedInt32(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRejectedCandidatesDays() => $_has(3);
  @$pb.TagNumber(4)
  void clearRejectedCandidatesDays() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.int get channelEnvelopesDays => $_getIZ(4);
  @$pb.TagNumber(5)
  set channelEnvelopesDays($core.int value) => $_setSignedInt32(4, value);
  @$pb.TagNumber(5)
  $core.bool hasChannelEnvelopesDays() => $_has(4);
  @$pb.TagNumber(5)
  void clearChannelEnvelopesDays() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.int get trashDays => $_getIZ(5);
  @$pb.TagNumber(6)
  set trashDays($core.int value) => $_setSignedInt32(5, value);
  @$pb.TagNumber(6)
  $core.bool hasTrashDays() => $_has(5);
  @$pb.TagNumber(6)
  void clearTrashDays() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.int get batchLimit => $_getIZ(6);
  @$pb.TagNumber(7)
  set batchLimit($core.int value) => $_setSignedInt32(6, value);
  @$pb.TagNumber(7)
  $core.bool hasBatchLimit() => $_has(6);
  @$pb.TagNumber(7)
  void clearBatchLimit() => $_clearField(7);

  @$pb.TagNumber(8)
  $fixnum.Int64 get revision => $_getI64(7);
  @$pb.TagNumber(8)
  set revision($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasRevision() => $_has(7);
  @$pb.TagNumber(8)
  void clearRevision() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.bool get unavailable => $_getBF(8);
  @$pb.TagNumber(9)
  set unavailable($core.bool value) => $_setBool(8, value);
  @$pb.TagNumber(9)
  $core.bool hasUnavailable() => $_has(8);
  @$pb.TagNumber(9)
  void clearUnavailable() => $_clearField(9);
}

/// Content-free observability summary for bounded retention sweeps (TUR-017).
class RetentionSweepSummary extends $pb.GeneratedMessage {
  factory RetentionSweepSummary({
    $fixnum.Int64? totalSweeps,
    $fixnum.Int64? eventsPruned,
    $fixnum.Int64? auditPruned,
    $fixnum.Int64? toolResultsCompacted,
    $fixnum.Int64? rejectedCandidatesPruned,
    $fixnum.Int64? channelEnvelopesPruned,
    $fixnum.Int64? trashPruned,
    $core.String? lastSweepAt,
    $fixnum.Int64? lastSweepDurationMs,
  }) {
    final result = RetentionSweepSummary._();
    if (totalSweeps != null) result.totalSweeps = totalSweeps;
    if (eventsPruned != null) result.eventsPruned = eventsPruned;
    if (auditPruned != null) result.auditPruned = auditPruned;
    if (toolResultsCompacted != null)
      result.toolResultsCompacted = toolResultsCompacted;
    if (rejectedCandidatesPruned != null)
      result.rejectedCandidatesPruned = rejectedCandidatesPruned;
    if (channelEnvelopesPruned != null)
      result.channelEnvelopesPruned = channelEnvelopesPruned;
    if (trashPruned != null) result.trashPruned = trashPruned;
    if (lastSweepAt != null) result.lastSweepAt = lastSweepAt;
    if (lastSweepDurationMs != null)
      result.lastSweepDurationMs = lastSweepDurationMs;
    return result;
  }

  RetentionSweepSummary._();

  factory RetentionSweepSummary.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RetentionSweepSummary()..mergeFromBuffer(data, registry);
  factory RetentionSweepSummary.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RetentionSweepSummary()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RetentionSweepSummary',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RetentionSweepSummary.$_createMessage)
    ..aInt64(1, _omitFieldNames ? '' : 'totalSweeps')
    ..aInt64(2, _omitFieldNames ? '' : 'eventsPruned')
    ..aInt64(3, _omitFieldNames ? '' : 'auditPruned')
    ..aInt64(4, _omitFieldNames ? '' : 'toolResultsCompacted')
    ..aInt64(5, _omitFieldNames ? '' : 'rejectedCandidatesPruned')
    ..aInt64(6, _omitFieldNames ? '' : 'channelEnvelopesPruned')
    ..aInt64(7, _omitFieldNames ? '' : 'trashPruned')
    ..aOS(8, _omitFieldNames ? '' : 'lastSweepAt')
    ..aInt64(9, _omitFieldNames ? '' : 'lastSweepDurationMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RetentionSweepSummary clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RetentionSweepSummary copyWith(
          void Function(RetentionSweepSummary) updates) =>
      super.copyWith((message) => updates(message as RetentionSweepSummary))
          as RetentionSweepSummary;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RetentionSweepSummary() / RetentionSweepSummary.new instead')
  static RetentionSweepSummary create() => RetentionSweepSummary._();
  static $pb.GeneratedMessage $_createMessage() => RetentionSweepSummary._();
  @$core.override
  RetentionSweepSummary createEmptyInstance() => RetentionSweepSummary._();
  @$core.pragma('dart2js:noInline')
  static RetentionSweepSummary getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RetentionSweepSummary>(
          RetentionSweepSummary.$_createMessage);
  static RetentionSweepSummary? _defaultInstance;

  @$pb.TagNumber(1)
  $fixnum.Int64 get totalSweeps => $_getI64(0);
  @$pb.TagNumber(1)
  set totalSweeps($fixnum.Int64 value) => $_setInt64(0, value);
  @$pb.TagNumber(1)
  $core.bool hasTotalSweeps() => $_has(0);
  @$pb.TagNumber(1)
  void clearTotalSweeps() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get eventsPruned => $_getI64(1);
  @$pb.TagNumber(2)
  set eventsPruned($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEventsPruned() => $_has(1);
  @$pb.TagNumber(2)
  void clearEventsPruned() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get auditPruned => $_getI64(2);
  @$pb.TagNumber(3)
  set auditPruned($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAuditPruned() => $_has(2);
  @$pb.TagNumber(3)
  void clearAuditPruned() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get toolResultsCompacted => $_getI64(3);
  @$pb.TagNumber(4)
  set toolResultsCompacted($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasToolResultsCompacted() => $_has(3);
  @$pb.TagNumber(4)
  void clearToolResultsCompacted() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get rejectedCandidatesPruned => $_getI64(4);
  @$pb.TagNumber(5)
  set rejectedCandidatesPruned($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasRejectedCandidatesPruned() => $_has(4);
  @$pb.TagNumber(5)
  void clearRejectedCandidatesPruned() => $_clearField(5);

  @$pb.TagNumber(6)
  $fixnum.Int64 get channelEnvelopesPruned => $_getI64(5);
  @$pb.TagNumber(6)
  set channelEnvelopesPruned($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasChannelEnvelopesPruned() => $_has(5);
  @$pb.TagNumber(6)
  void clearChannelEnvelopesPruned() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get trashPruned => $_getI64(6);
  @$pb.TagNumber(7)
  set trashPruned($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasTrashPruned() => $_has(6);
  @$pb.TagNumber(7)
  void clearTrashPruned() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get lastSweepAt => $_getSZ(7);
  @$pb.TagNumber(8)
  set lastSweepAt($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasLastSweepAt() => $_has(7);
  @$pb.TagNumber(8)
  void clearLastSweepAt() => $_clearField(8);

  @$pb.TagNumber(9)
  $fixnum.Int64 get lastSweepDurationMs => $_getI64(8);
  @$pb.TagNumber(9)
  set lastSweepDurationMs($fixnum.Int64 value) => $_setInt64(8, value);
  @$pb.TagNumber(9)
  $core.bool hasLastSweepDurationMs() => $_has(8);
  @$pb.TagNumber(9)
  void clearLastSweepDurationMs() => $_clearField(9);
}

class ServerSettingsSnapshot extends $pb.GeneratedMessage {
  factory ServerSettingsSnapshot({
    DelegationServerSettings? delegation,
    ApprovalsServerSettings? approvals,
    StreamingServerSettings? streaming,
    QueueServerSettings? queue,
    $core.Iterable<$core.String>? hostOwnedCategories,
    $core.bool? jobReaperEnabled,
    RetentionServerSettings? retention,
    RetentionSweepSummary? retentionSummary,
  }) {
    final result = ServerSettingsSnapshot._();
    if (delegation != null) result.delegation = delegation;
    if (approvals != null) result.approvals = approvals;
    if (streaming != null) result.streaming = streaming;
    if (queue != null) result.queue = queue;
    if (hostOwnedCategories != null)
      result.hostOwnedCategories.addAll(hostOwnedCategories);
    if (jobReaperEnabled != null) result.jobReaperEnabled = jobReaperEnabled;
    if (retention != null) result.retention = retention;
    if (retentionSummary != null) result.retentionSummary = retentionSummary;
    return result;
  }

  ServerSettingsSnapshot._();

  factory ServerSettingsSnapshot.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ServerSettingsSnapshot()..mergeFromBuffer(data, registry);
  factory ServerSettingsSnapshot.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ServerSettingsSnapshot()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ServerSettingsSnapshot',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ServerSettingsSnapshot.$_createMessage)
    ..aOM<DelegationServerSettings>(1, _omitFieldNames ? '' : 'delegation',
        subBuilder: DelegationServerSettings.$_createMessage)
    ..aOM<ApprovalsServerSettings>(2, _omitFieldNames ? '' : 'approvals',
        subBuilder: ApprovalsServerSettings.$_createMessage)
    ..aOM<StreamingServerSettings>(3, _omitFieldNames ? '' : 'streaming',
        subBuilder: StreamingServerSettings.$_createMessage)
    ..aOM<QueueServerSettings>(4, _omitFieldNames ? '' : 'queue',
        subBuilder: QueueServerSettings.$_createMessage)
    ..pPS(5, _omitFieldNames ? '' : 'hostOwnedCategories')
    ..aOB(6, _omitFieldNames ? '' : 'jobReaperEnabled')
    ..aOM<RetentionServerSettings>(7, _omitFieldNames ? '' : 'retention',
        subBuilder: RetentionServerSettings.$_createMessage)
    ..aOM<RetentionSweepSummary>(8, _omitFieldNames ? '' : 'retentionSummary',
        subBuilder: RetentionSweepSummary.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ServerSettingsSnapshot clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ServerSettingsSnapshot copyWith(
          void Function(ServerSettingsSnapshot) updates) =>
      super.copyWith((message) => updates(message as ServerSettingsSnapshot))
          as ServerSettingsSnapshot;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ServerSettingsSnapshot() / ServerSettingsSnapshot.new instead')
  static ServerSettingsSnapshot create() => ServerSettingsSnapshot._();
  static $pb.GeneratedMessage $_createMessage() => ServerSettingsSnapshot._();
  @$core.override
  ServerSettingsSnapshot createEmptyInstance() => ServerSettingsSnapshot._();
  @$core.pragma('dart2js:noInline')
  static ServerSettingsSnapshot getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ServerSettingsSnapshot>(
          ServerSettingsSnapshot.$_createMessage);
  static ServerSettingsSnapshot? _defaultInstance;

  @$pb.TagNumber(1)
  DelegationServerSettings get delegation => $_getN(0);
  @$pb.TagNumber(1)
  set delegation(DelegationServerSettings value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDelegation() => $_has(0);
  @$pb.TagNumber(1)
  void clearDelegation() => $_clearField(1);
  @$pb.TagNumber(1)
  DelegationServerSettings ensureDelegation() => $_ensure(0);

  @$pb.TagNumber(2)
  ApprovalsServerSettings get approvals => $_getN(1);
  @$pb.TagNumber(2)
  set approvals(ApprovalsServerSettings value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasApprovals() => $_has(1);
  @$pb.TagNumber(2)
  void clearApprovals() => $_clearField(2);
  @$pb.TagNumber(2)
  ApprovalsServerSettings ensureApprovals() => $_ensure(1);

  @$pb.TagNumber(3)
  StreamingServerSettings get streaming => $_getN(2);
  @$pb.TagNumber(3)
  set streaming(StreamingServerSettings value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasStreaming() => $_has(2);
  @$pb.TagNumber(3)
  void clearStreaming() => $_clearField(3);
  @$pb.TagNumber(3)
  StreamingServerSettings ensureStreaming() => $_ensure(2);

  @$pb.TagNumber(4)
  QueueServerSettings get queue => $_getN(3);
  @$pb.TagNumber(4)
  set queue(QueueServerSettings value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasQueue() => $_has(3);
  @$pb.TagNumber(4)
  void clearQueue() => $_clearField(4);
  @$pb.TagNumber(4)
  QueueServerSettings ensureQueue() => $_ensure(3);

  /// Informational descriptions of host-owned configuration that stays in .env
  /// and `./turing config` (never secrets or credential values).
  @$pb.TagNumber(5)
  $pb.PbList<$core.String> get hostOwnedCategories => $_getList(4);

  /// Whether TURING_JOB_REAPER_INTERVAL_MS > 0 on the host; enabling specialist
  /// delegation requires both the job reaper and queue_max_wait_ms > 0.
  @$pb.TagNumber(6)
  $core.bool get jobReaperEnabled => $_getBF(5);
  @$pb.TagNumber(6)
  set jobReaperEnabled($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasJobReaperEnabled() => $_has(5);
  @$pb.TagNumber(6)
  void clearJobReaperEnabled() => $_clearField(6);

  /// Bounded retention policies (TUR-017); defaults preserve all data.
  @$pb.TagNumber(7)
  RetentionServerSettings get retention => $_getN(6);
  @$pb.TagNumber(7)
  set retention(RetentionServerSettings value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasRetention() => $_has(6);
  @$pb.TagNumber(7)
  void clearRetention() => $_clearField(7);
  @$pb.TagNumber(7)
  RetentionServerSettings ensureRetention() => $_ensure(6);

  /// Content-free observability counters from maintenance retention sweeps.
  @$pb.TagNumber(8)
  RetentionSweepSummary get retentionSummary => $_getN(7);
  @$pb.TagNumber(8)
  set retentionSummary(RetentionSweepSummary value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasRetentionSummary() => $_has(7);
  @$pb.TagNumber(8)
  void clearRetentionSummary() => $_clearField(8);
  @$pb.TagNumber(8)
  RetentionSweepSummary ensureRetentionSummary() => $_ensure(7);
}

class GetServerSettingsRequest extends $pb.GeneratedMessage {
  factory GetServerSettingsRequest() => GetServerSettingsRequest._();

  GetServerSettingsRequest._();

  factory GetServerSettingsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetServerSettingsRequest()..mergeFromBuffer(data, registry);
  factory GetServerSettingsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetServerSettingsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetServerSettingsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetServerSettingsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetServerSettingsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetServerSettingsRequest copyWith(
          void Function(GetServerSettingsRequest) updates) =>
      super.copyWith((message) => updates(message as GetServerSettingsRequest))
          as GetServerSettingsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetServerSettingsRequest() / GetServerSettingsRequest.new instead')
  static GetServerSettingsRequest create() => GetServerSettingsRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetServerSettingsRequest._();
  @$core.override
  GetServerSettingsRequest createEmptyInstance() =>
      GetServerSettingsRequest._();
  @$core.pragma('dart2js:noInline')
  static GetServerSettingsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetServerSettingsRequest>(
          GetServerSettingsRequest.$_createMessage);
  static GetServerSettingsRequest? _defaultInstance;
}

enum UpdateServerSettingsGroupRequest_Settings {
  delegation,
  approvals,
  streaming,
  queue,
  retention,
  notSet
}

class UpdateServerSettingsGroupRequest extends $pb.GeneratedMessage {
  factory UpdateServerSettingsGroupRequest({
    ServerSettingsGroup? group,
    $fixnum.Int64? expectedRevision,
    $core.Iterable<$core.MapEntry<$core.String, $fixnum.Int64>>?
        dependencyRevisions,
    DelegationServerSettings? delegation,
    ApprovalsServerSettings? approvals,
    StreamingServerSettings? streaming,
    QueueServerSettings? queue,
    RetentionServerSettings? retention,
  }) {
    final result = UpdateServerSettingsGroupRequest._();
    if (group != null) result.group = group;
    if (expectedRevision != null) result.expectedRevision = expectedRevision;
    if (dependencyRevisions != null)
      result.dependencyRevisions.addEntries(dependencyRevisions);
    if (delegation != null) result.delegation = delegation;
    if (approvals != null) result.approvals = approvals;
    if (streaming != null) result.streaming = streaming;
    if (queue != null) result.queue = queue;
    if (retention != null) result.retention = retention;
    return result;
  }

  UpdateServerSettingsGroupRequest._();

  factory UpdateServerSettingsGroupRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateServerSettingsGroupRequest()..mergeFromBuffer(data, registry);
  factory UpdateServerSettingsGroupRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateServerSettingsGroupRequest()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, UpdateServerSettingsGroupRequest_Settings>
      _UpdateServerSettingsGroupRequest_SettingsByTag = {
    4: UpdateServerSettingsGroupRequest_Settings.delegation,
    5: UpdateServerSettingsGroupRequest_Settings.approvals,
    6: UpdateServerSettingsGroupRequest_Settings.streaming,
    7: UpdateServerSettingsGroupRequest_Settings.queue,
    8: UpdateServerSettingsGroupRequest_Settings.retention,
    0: UpdateServerSettingsGroupRequest_Settings.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UpdateServerSettingsGroupRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: UpdateServerSettingsGroupRequest.$_createMessage)
    ..oo(0, [4, 5, 6, 7, 8])
    ..aE<ServerSettingsGroup>(1, _omitFieldNames ? '' : 'group',
        enumValues: ServerSettingsGroup.values)
    ..aInt64(2, _omitFieldNames ? '' : 'expectedRevision')
    ..m<$core.String, $fixnum.Int64>(
        3, _omitFieldNames ? '' : 'dependencyRevisions',
        entryClassName:
            'UpdateServerSettingsGroupRequest.DependencyRevisionsEntry',
        keyFieldType: $pb.PbFieldType.OS,
        valueFieldType: $pb.PbFieldType.O6,
        packageName: const $pb.PackageName('turing.v1'))
    ..aOM<DelegationServerSettings>(4, _omitFieldNames ? '' : 'delegation',
        subBuilder: DelegationServerSettings.$_createMessage)
    ..aOM<ApprovalsServerSettings>(5, _omitFieldNames ? '' : 'approvals',
        subBuilder: ApprovalsServerSettings.$_createMessage)
    ..aOM<StreamingServerSettings>(6, _omitFieldNames ? '' : 'streaming',
        subBuilder: StreamingServerSettings.$_createMessage)
    ..aOM<QueueServerSettings>(7, _omitFieldNames ? '' : 'queue',
        subBuilder: QueueServerSettings.$_createMessage)
    ..aOM<RetentionServerSettings>(8, _omitFieldNames ? '' : 'retention',
        subBuilder: RetentionServerSettings.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateServerSettingsGroupRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateServerSettingsGroupRequest copyWith(
          void Function(UpdateServerSettingsGroupRequest) updates) =>
      super.copyWith(
              (message) => updates(message as UpdateServerSettingsGroupRequest))
          as UpdateServerSettingsGroupRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UpdateServerSettingsGroupRequest() / UpdateServerSettingsGroupRequest.new instead')
  static UpdateServerSettingsGroupRequest create() =>
      UpdateServerSettingsGroupRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      UpdateServerSettingsGroupRequest._();
  @$core.override
  UpdateServerSettingsGroupRequest createEmptyInstance() =>
      UpdateServerSettingsGroupRequest._();
  @$core.pragma('dart2js:noInline')
  static UpdateServerSettingsGroupRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UpdateServerSettingsGroupRequest>(
          UpdateServerSettingsGroupRequest.$_createMessage);
  static UpdateServerSettingsGroupRequest? _defaultInstance;

  @$pb.TagNumber(4)
  @$pb.TagNumber(5)
  @$pb.TagNumber(6)
  @$pb.TagNumber(7)
  @$pb.TagNumber(8)
  UpdateServerSettingsGroupRequest_Settings whichSettings() =>
      _UpdateServerSettingsGroupRequest_SettingsByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(4)
  @$pb.TagNumber(5)
  @$pb.TagNumber(6)
  @$pb.TagNumber(7)
  @$pb.TagNumber(8)
  void clearSettings() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  ServerSettingsGroup get group => $_getN(0);
  @$pb.TagNumber(1)
  set group(ServerSettingsGroup value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasGroup() => $_has(0);
  @$pb.TagNumber(1)
  void clearGroup() => $_clearField(1);

  /// Compare-and-set base revision read from ServerSettingsSnapshot.
  @$pb.TagNumber(2)
  $fixnum.Int64 get expectedRevision => $_getI64(1);
  @$pb.TagNumber(2)
  set expectedRevision($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasExpectedRevision() => $_has(1);
  @$pb.TagNumber(2)
  void clearExpectedRevision() => $_clearField(2);

  /// Optional cross-group revision guards (F22). Keys are canonical group names:
  /// "delegation", "approvals", "streaming", "queue", "retention". If any named
  /// group moved since validation, the write is refused as stale without
  /// mutating state.
  @$pb.TagNumber(3)
  $pb.PbMap<$core.String, $fixnum.Int64> get dependencyRevisions => $_getMap(2);

  @$pb.TagNumber(4)
  DelegationServerSettings get delegation => $_getN(3);
  @$pb.TagNumber(4)
  set delegation(DelegationServerSettings value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasDelegation() => $_has(3);
  @$pb.TagNumber(4)
  void clearDelegation() => $_clearField(4);
  @$pb.TagNumber(4)
  DelegationServerSettings ensureDelegation() => $_ensure(3);

  @$pb.TagNumber(5)
  ApprovalsServerSettings get approvals => $_getN(4);
  @$pb.TagNumber(5)
  set approvals(ApprovalsServerSettings value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasApprovals() => $_has(4);
  @$pb.TagNumber(5)
  void clearApprovals() => $_clearField(5);
  @$pb.TagNumber(5)
  ApprovalsServerSettings ensureApprovals() => $_ensure(4);

  @$pb.TagNumber(6)
  StreamingServerSettings get streaming => $_getN(5);
  @$pb.TagNumber(6)
  set streaming(StreamingServerSettings value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasStreaming() => $_has(5);
  @$pb.TagNumber(6)
  void clearStreaming() => $_clearField(6);
  @$pb.TagNumber(6)
  StreamingServerSettings ensureStreaming() => $_ensure(5);

  @$pb.TagNumber(7)
  QueueServerSettings get queue => $_getN(6);
  @$pb.TagNumber(7)
  set queue(QueueServerSettings value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasQueue() => $_has(6);
  @$pb.TagNumber(7)
  void clearQueue() => $_clearField(7);
  @$pb.TagNumber(7)
  QueueServerSettings ensureQueue() => $_ensure(6);

  @$pb.TagNumber(8)
  RetentionServerSettings get retention => $_getN(7);
  @$pb.TagNumber(8)
  set retention(RetentionServerSettings value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasRetention() => $_has(7);
  @$pb.TagNumber(8)
  void clearRetention() => $_clearField(8);
  @$pb.TagNumber(8)
  RetentionServerSettings ensureRetention() => $_ensure(7);
}

class UpdateServerSettingsGroupResponse extends $pb.GeneratedMessage {
  factory UpdateServerSettingsGroupResponse({
    ServerSettingsSnapshot? snapshot,
    $core.bool? stale,
    $core.bool? changed,
    $core.bool? appliedLive,
    $core.String? applyMessage,
  }) {
    final result = UpdateServerSettingsGroupResponse._();
    if (snapshot != null) result.snapshot = snapshot;
    if (stale != null) result.stale = stale;
    if (changed != null) result.changed = changed;
    if (appliedLive != null) result.appliedLive = appliedLive;
    if (applyMessage != null) result.applyMessage = applyMessage;
    return result;
  }

  UpdateServerSettingsGroupResponse._();

  factory UpdateServerSettingsGroupResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateServerSettingsGroupResponse()..mergeFromBuffer(data, registry);
  factory UpdateServerSettingsGroupResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateServerSettingsGroupResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UpdateServerSettingsGroupResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: UpdateServerSettingsGroupResponse.$_createMessage)
    ..aOM<ServerSettingsSnapshot>(1, _omitFieldNames ? '' : 'snapshot',
        subBuilder: ServerSettingsSnapshot.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'stale')
    ..aOB(3, _omitFieldNames ? '' : 'changed')
    ..aOB(4, _omitFieldNames ? '' : 'appliedLive')
    ..aOS(5, _omitFieldNames ? '' : 'applyMessage')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateServerSettingsGroupResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateServerSettingsGroupResponse copyWith(
          void Function(UpdateServerSettingsGroupResponse) updates) =>
      super.copyWith((message) =>
              updates(message as UpdateServerSettingsGroupResponse))
          as UpdateServerSettingsGroupResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UpdateServerSettingsGroupResponse() / UpdateServerSettingsGroupResponse.new instead')
  static UpdateServerSettingsGroupResponse create() =>
      UpdateServerSettingsGroupResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      UpdateServerSettingsGroupResponse._();
  @$core.override
  UpdateServerSettingsGroupResponse createEmptyInstance() =>
      UpdateServerSettingsGroupResponse._();
  @$core.pragma('dart2js:noInline')
  static UpdateServerSettingsGroupResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UpdateServerSettingsGroupResponse>(
          UpdateServerSettingsGroupResponse.$_createMessage);
  static UpdateServerSettingsGroupResponse? _defaultInstance;

  /// Current server settings snapshot (never contains secrets). On stale=true,
  /// carries the latest committed values so the client can keep its draft and
  /// let the owner reload or resolve explicitly.
  @$pb.TagNumber(1)
  ServerSettingsSnapshot get snapshot => $_getN(0);
  @$pb.TagNumber(1)
  set snapshot(ServerSettingsSnapshot value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSnapshot() => $_has(0);
  @$pb.TagNumber(1)
  void clearSnapshot() => $_clearField(1);
  @$pb.TagNumber(1)
  ServerSettingsSnapshot ensureSnapshot() => $_ensure(0);

  /// True when expected_revision or a dependency_revisions entry was stale.
  @$pb.TagNumber(2)
  $core.bool get stale => $_getBF(1);
  @$pb.TagNumber(2)
  set stale($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasStale() => $_has(1);
  @$pb.TagNumber(2)
  void clearStale() => $_clearField(2);

  /// True when the save wrote a new revision and recorded an audit entry.
  /// False on stale writes and equal-value no-op saves.
  @$pb.TagNumber(3)
  $core.bool get changed => $_getBF(2);
  @$pb.TagNumber(3)
  set changed($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasChanged() => $_has(2);
  @$pb.TagNumber(3)
  void clearChanged() => $_clearField(3);

  /// True when the committed settings are active without a restart.
  @$pb.TagNumber(4)
  $core.bool get appliedLive => $_getBF(3);
  @$pb.TagNumber(4)
  set appliedLive($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAppliedLive() => $_has(3);
  @$pb.TagNumber(4)
  void clearAppliedLive() => $_clearField(4);

  /// Concise human-readable status message.
  @$pb.TagNumber(5)
  $core.String get applyMessage => $_getSZ(4);
  @$pb.TagNumber(5)
  set applyMessage($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasApplyMessage() => $_has(4);
  @$pb.TagNumber(5)
  void clearApplyMessage() => $_clearField(5);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
