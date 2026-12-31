// This is a generated file - do not edit.
//
// Generated from turing/v1/health.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as $1;

import 'health.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'health.pbenum.dart';

/// One bounded numeric detail on a component health entry. Never carries freeform
/// text, error messages, or peer/provider content.
class ComponentMetric extends $pb.GeneratedMessage {
  factory ComponentMetric({
    $core.String? key,
    $fixnum.Int64? value,
  }) {
    final result = ComponentMetric._();
    if (key != null) result.key = key;
    if (value != null) result.value = value;
    return result;
  }

  ComponentMetric._();

  factory ComponentMetric.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ComponentMetric()..mergeFromBuffer(data, registry);
  factory ComponentMetric.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ComponentMetric()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ComponentMetric',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ComponentMetric.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'key')
    ..aInt64(2, _omitFieldNames ? '' : 'value')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ComponentMetric clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ComponentMetric copyWith(void Function(ComponentMetric) updates) =>
      super.copyWith((message) => updates(message as ComponentMetric))
          as ComponentMetric;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ComponentMetric() / ComponentMetric.new instead')
  static ComponentMetric create() => ComponentMetric._();
  static $pb.GeneratedMessage $_createMessage() => ComponentMetric._();
  @$core.override
  ComponentMetric createEmptyInstance() => ComponentMetric._();
  @$core.pragma('dart2js:noInline')
  static ComponentMetric getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ComponentMetric>(
          ComponentMetric.$_createMessage);
  static ComponentMetric? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get key => $_getSZ(0);
  @$pb.TagNumber(1)
  set key($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasKey() => $_has(0);
  @$pb.TagNumber(1)
  void clearKey() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get value => $_getI64(1);
  @$pb.TagNumber(2)
  set value($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasValue() => $_has(1);
  @$pb.TagNumber(2)
  void clearValue() => $_clearField(2);
}

/// Structured health state of one named dependency or subsystem.
class ComponentHealth extends $pb.GeneratedMessage {
  factory ComponentHealth({
    $core.String? id,
    $core.bool? required,
    ComponentHealthState? state,
    HealthRemediation? remediation,
    $core.String? reasonCode,
    $core.String? summary,
    $core.int? consecutiveFailures,
    $core.Iterable<ComponentMetric>? metrics,
    $1.Timestamp? updatedAt,
  }) {
    final result = ComponentHealth._();
    if (id != null) result.id = id;
    if (required != null) result.required = required;
    if (state != null) result.state = state;
    if (remediation != null) result.remediation = remediation;
    if (reasonCode != null) result.reasonCode = reasonCode;
    if (summary != null) result.summary = summary;
    if (consecutiveFailures != null)
      result.consecutiveFailures = consecutiveFailures;
    if (metrics != null) result.metrics.addAll(metrics);
    if (updatedAt != null) result.updatedAt = updatedAt;
    return result;
  }

  ComponentHealth._();

  factory ComponentHealth.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ComponentHealth()..mergeFromBuffer(data, registry);
  factory ComponentHealth.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ComponentHealth()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ComponentHealth',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ComponentHealth.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'id')
    ..aOB(2, _omitFieldNames ? '' : 'required')
    ..aE<ComponentHealthState>(3, _omitFieldNames ? '' : 'state',
        enumValues: ComponentHealthState.values)
    ..aE<HealthRemediation>(4, _omitFieldNames ? '' : 'remediation',
        enumValues: HealthRemediation.values)
    ..aOS(5, _omitFieldNames ? '' : 'reasonCode')
    ..aOS(6, _omitFieldNames ? '' : 'summary')
    ..aI(7, _omitFieldNames ? '' : 'consecutiveFailures')
    ..pPM<ComponentMetric>(8, _omitFieldNames ? '' : 'metrics',
        subBuilder: ComponentMetric.$_createMessage)
    ..aOM<$1.Timestamp>(9, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ComponentHealth clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ComponentHealth copyWith(void Function(ComponentHealth) updates) =>
      super.copyWith((message) => updates(message as ComponentHealth))
          as ComponentHealth;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ComponentHealth() / ComponentHealth.new instead')
  static ComponentHealth create() => ComponentHealth._();
  static $pb.GeneratedMessage $_createMessage() => ComponentHealth._();
  @$core.override
  ComponentHealth createEmptyInstance() => ComponentHealth._();
  @$core.pragma('dart2js:noInline')
  static ComponentHealth getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ComponentHealth>(
          ComponentHealth.$_createMessage);
  static ComponentHealth? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get id => $_getSZ(0);
  @$pb.TagNumber(1)
  set id($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasId() => $_has(0);
  @$pb.TagNumber(1)
  void clearId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get required => $_getBF(1);
  @$pb.TagNumber(2)
  set required($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRequired() => $_has(1);
  @$pb.TagNumber(2)
  void clearRequired() => $_clearField(2);

  @$pb.TagNumber(3)
  ComponentHealthState get state => $_getN(2);
  @$pb.TagNumber(3)
  set state(ComponentHealthState value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasState() => $_has(2);
  @$pb.TagNumber(3)
  void clearState() => $_clearField(3);

  @$pb.TagNumber(4)
  HealthRemediation get remediation => $_getN(3);
  @$pb.TagNumber(4)
  set remediation(HealthRemediation value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasRemediation() => $_has(3);
  @$pb.TagNumber(4)
  void clearRemediation() => $_clearField(4);

  /// Fixed closed-vocabulary reason code (never peer or provider text).
  @$pb.TagNumber(5)
  $core.String get reasonCode => $_getSZ(4);
  @$pb.TagNumber(5)
  set reasonCode($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasReasonCode() => $_has(4);
  @$pb.TagNumber(5)
  void clearReasonCode() => $_clearField(5);

  /// Static human-readable summary looked up strictly from reason_code.
  @$pb.TagNumber(6)
  $core.String get summary => $_getSZ(5);
  @$pb.TagNumber(6)
  set summary($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasSummary() => $_has(5);
  @$pb.TagNumber(6)
  void clearSummary() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.int get consecutiveFailures => $_getIZ(6);
  @$pb.TagNumber(7)
  set consecutiveFailures($core.int value) => $_setSignedInt32(6, value);
  @$pb.TagNumber(7)
  $core.bool hasConsecutiveFailures() => $_has(6);
  @$pb.TagNumber(7)
  void clearConsecutiveFailures() => $_clearField(7);

  @$pb.TagNumber(8)
  $pb.PbList<ComponentMetric> get metrics => $_getList(7);

  @$pb.TagNumber(9)
  $1.Timestamp get updatedAt => $_getN(8);
  @$pb.TagNumber(9)
  set updatedAt($1.Timestamp value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasUpdatedAt() => $_has(8);
  @$pb.TagNumber(9)
  void clearUpdatedAt() => $_clearField(9);
  @$pb.TagNumber(9)
  $1.Timestamp ensureUpdatedAt() => $_ensure(8);
}

/// Live local queue and concurrency pressure snapshot (no sensitive content).
class QueuePressure extends $pb.GeneratedMessage {
  factory QueuePressure({
    $fixnum.Int64? queuedTotal,
    $fixnum.Int64? queuedAttended,
    $fixnum.Int64? queuedUnattended,
    $fixnum.Int64? inFlightRuns,
    $fixnum.Int64? waitingApprovalRuns,
    $fixnum.Int64? unroutableQueued,
    $fixnum.Int64? oldestQueuedAgeMs,
    $core.int? maxConcurrentRuns,
    $core.int? attendedReserveSlots,
    $core.int? connectedWorkers,
  }) {
    final result = QueuePressure._();
    if (queuedTotal != null) result.queuedTotal = queuedTotal;
    if (queuedAttended != null) result.queuedAttended = queuedAttended;
    if (queuedUnattended != null) result.queuedUnattended = queuedUnattended;
    if (inFlightRuns != null) result.inFlightRuns = inFlightRuns;
    if (waitingApprovalRuns != null)
      result.waitingApprovalRuns = waitingApprovalRuns;
    if (unroutableQueued != null) result.unroutableQueued = unroutableQueued;
    if (oldestQueuedAgeMs != null) result.oldestQueuedAgeMs = oldestQueuedAgeMs;
    if (maxConcurrentRuns != null) result.maxConcurrentRuns = maxConcurrentRuns;
    if (attendedReserveSlots != null)
      result.attendedReserveSlots = attendedReserveSlots;
    if (connectedWorkers != null) result.connectedWorkers = connectedWorkers;
    return result;
  }

  QueuePressure._();

  factory QueuePressure.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      QueuePressure()..mergeFromBuffer(data, registry);
  factory QueuePressure.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      QueuePressure()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'QueuePressure',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: QueuePressure.$_createMessage)
    ..aInt64(1, _omitFieldNames ? '' : 'queuedTotal')
    ..aInt64(2, _omitFieldNames ? '' : 'queuedAttended')
    ..aInt64(3, _omitFieldNames ? '' : 'queuedUnattended')
    ..aInt64(4, _omitFieldNames ? '' : 'inFlightRuns')
    ..aInt64(5, _omitFieldNames ? '' : 'waitingApprovalRuns')
    ..aInt64(6, _omitFieldNames ? '' : 'unroutableQueued')
    ..aInt64(7, _omitFieldNames ? '' : 'oldestQueuedAgeMs')
    ..aI(8, _omitFieldNames ? '' : 'maxConcurrentRuns')
    ..aI(9, _omitFieldNames ? '' : 'attendedReserveSlots')
    ..aI(10, _omitFieldNames ? '' : 'connectedWorkers')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  QueuePressure clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  QueuePressure copyWith(void Function(QueuePressure) updates) =>
      super.copyWith((message) => updates(message as QueuePressure))
          as QueuePressure;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use QueuePressure() / QueuePressure.new instead')
  static QueuePressure create() => QueuePressure._();
  static $pb.GeneratedMessage $_createMessage() => QueuePressure._();
  @$core.override
  QueuePressure createEmptyInstance() => QueuePressure._();
  @$core.pragma('dart2js:noInline')
  static QueuePressure getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<QueuePressure>(
          QueuePressure.$_createMessage);
  static QueuePressure? _defaultInstance;

  @$pb.TagNumber(1)
  $fixnum.Int64 get queuedTotal => $_getI64(0);
  @$pb.TagNumber(1)
  set queuedTotal($fixnum.Int64 value) => $_setInt64(0, value);
  @$pb.TagNumber(1)
  $core.bool hasQueuedTotal() => $_has(0);
  @$pb.TagNumber(1)
  void clearQueuedTotal() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get queuedAttended => $_getI64(1);
  @$pb.TagNumber(2)
  set queuedAttended($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasQueuedAttended() => $_has(1);
  @$pb.TagNumber(2)
  void clearQueuedAttended() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get queuedUnattended => $_getI64(2);
  @$pb.TagNumber(3)
  set queuedUnattended($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasQueuedUnattended() => $_has(2);
  @$pb.TagNumber(3)
  void clearQueuedUnattended() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get inFlightRuns => $_getI64(3);
  @$pb.TagNumber(4)
  set inFlightRuns($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasInFlightRuns() => $_has(3);
  @$pb.TagNumber(4)
  void clearInFlightRuns() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get waitingApprovalRuns => $_getI64(4);
  @$pb.TagNumber(5)
  set waitingApprovalRuns($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasWaitingApprovalRuns() => $_has(4);
  @$pb.TagNumber(5)
  void clearWaitingApprovalRuns() => $_clearField(5);

  @$pb.TagNumber(6)
  $fixnum.Int64 get unroutableQueued => $_getI64(5);
  @$pb.TagNumber(6)
  set unroutableQueued($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasUnroutableQueued() => $_has(5);
  @$pb.TagNumber(6)
  void clearUnroutableQueued() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get oldestQueuedAgeMs => $_getI64(6);
  @$pb.TagNumber(7)
  set oldestQueuedAgeMs($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasOldestQueuedAgeMs() => $_has(6);
  @$pb.TagNumber(7)
  void clearOldestQueuedAgeMs() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.int get maxConcurrentRuns => $_getIZ(7);
  @$pb.TagNumber(8)
  set maxConcurrentRuns($core.int value) => $_setSignedInt32(7, value);
  @$pb.TagNumber(8)
  $core.bool hasMaxConcurrentRuns() => $_has(7);
  @$pb.TagNumber(8)
  void clearMaxConcurrentRuns() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.int get attendedReserveSlots => $_getIZ(8);
  @$pb.TagNumber(9)
  set attendedReserveSlots($core.int value) => $_setSignedInt32(8, value);
  @$pb.TagNumber(9)
  $core.bool hasAttendedReserveSlots() => $_has(8);
  @$pb.TagNumber(9)
  void clearAttendedReserveSlots() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.int get connectedWorkers => $_getIZ(9);
  @$pb.TagNumber(10)
  set connectedWorkers($core.int value) => $_setSignedInt32(9, value);
  @$pb.TagNumber(10)
  $core.bool hasConnectedWorkers() => $_has(9);
  @$pb.TagNumber(10)
  void clearConnectedWorkers() => $_clearField(10);
}

class HealthCheckRequest extends $pb.GeneratedMessage {
  factory HealthCheckRequest() => HealthCheckRequest._();

  HealthCheckRequest._();

  factory HealthCheckRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      HealthCheckRequest()..mergeFromBuffer(data, registry);
  factory HealthCheckRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      HealthCheckRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'HealthCheckRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: HealthCheckRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HealthCheckRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HealthCheckRequest copyWith(void Function(HealthCheckRequest) updates) =>
      super.copyWith((message) => updates(message as HealthCheckRequest))
          as HealthCheckRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use HealthCheckRequest() / HealthCheckRequest.new instead')
  static HealthCheckRequest create() => HealthCheckRequest._();
  static $pb.GeneratedMessage $_createMessage() => HealthCheckRequest._();
  @$core.override
  HealthCheckRequest createEmptyInstance() => HealthCheckRequest._();
  @$core.pragma('dart2js:noInline')
  static HealthCheckRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<HealthCheckRequest>(
          HealthCheckRequest.$_createMessage);
  static HealthCheckRequest? _defaultInstance;
}

class HealthCheckResponse extends $pb.GeneratedMessage {
  factory HealthCheckResponse({
    $core.bool? ok,
    ReadinessStatus? readiness,
    $core.Iterable<ComponentHealth>? components,
    QueuePressure? queuePressure,
    $1.Timestamp? checkedAt,
  }) {
    final result = HealthCheckResponse._();
    if (ok != null) result.ok = ok;
    if (readiness != null) result.readiness = readiness;
    if (components != null) result.components.addAll(components);
    if (queuePressure != null) result.queuePressure = queuePressure;
    if (checkedAt != null) result.checkedAt = checkedAt;
    return result;
  }

  HealthCheckResponse._();

  factory HealthCheckResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      HealthCheckResponse()..mergeFromBuffer(data, registry);
  factory HealthCheckResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      HealthCheckResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'HealthCheckResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: HealthCheckResponse.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'ok')
    ..aE<ReadinessStatus>(2, _omitFieldNames ? '' : 'readiness',
        enumValues: ReadinessStatus.values)
    ..pPM<ComponentHealth>(3, _omitFieldNames ? '' : 'components',
        subBuilder: ComponentHealth.$_createMessage)
    ..aOM<QueuePressure>(4, _omitFieldNames ? '' : 'queuePressure',
        subBuilder: QueuePressure.$_createMessage)
    ..aOM<$1.Timestamp>(5, _omitFieldNames ? '' : 'checkedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HealthCheckResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  HealthCheckResponse copyWith(void Function(HealthCheckResponse) updates) =>
      super.copyWith((message) => updates(message as HealthCheckResponse))
          as HealthCheckResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use HealthCheckResponse() / HealthCheckResponse.new instead')
  static HealthCheckResponse create() => HealthCheckResponse._();
  static $pb.GeneratedMessage $_createMessage() => HealthCheckResponse._();
  @$core.override
  HealthCheckResponse createEmptyInstance() => HealthCheckResponse._();
  @$core.pragma('dart2js:noInline')
  static HealthCheckResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<HealthCheckResponse>(
          HealthCheckResponse.$_createMessage);
  static HealthCheckResponse? _defaultInstance;

  /// True when no required dependency is degraded or in error.
  @$pb.TagNumber(1)
  $core.bool get ok => $_getBF(0);
  @$pb.TagNumber(1)
  set ok($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasOk() => $_has(0);
  @$pb.TagNumber(1)
  void clearOk() => $_clearField(1);

  @$pb.TagNumber(2)
  ReadinessStatus get readiness => $_getN(1);
  @$pb.TagNumber(2)
  set readiness(ReadinessStatus value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasReadiness() => $_has(1);
  @$pb.TagNumber(2)
  void clearReadiness() => $_clearField(2);

  @$pb.TagNumber(3)
  $pb.PbList<ComponentHealth> get components => $_getList(2);

  @$pb.TagNumber(4)
  QueuePressure get queuePressure => $_getN(3);
  @$pb.TagNumber(4)
  set queuePressure(QueuePressure value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasQueuePressure() => $_has(3);
  @$pb.TagNumber(4)
  void clearQueuePressure() => $_clearField(4);
  @$pb.TagNumber(4)
  QueuePressure ensureQueuePressure() => $_ensure(3);

  @$pb.TagNumber(5)
  $1.Timestamp get checkedAt => $_getN(4);
  @$pb.TagNumber(5)
  set checkedAt($1.Timestamp value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasCheckedAt() => $_has(4);
  @$pb.TagNumber(5)
  void clearCheckedAt() => $_clearField(5);
  @$pb.TagNumber(5)
  $1.Timestamp ensureCheckedAt() => $_ensure(4);
}

class VersionRequest extends $pb.GeneratedMessage {
  factory VersionRequest() => VersionRequest._();

  VersionRequest._();

  factory VersionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      VersionRequest()..mergeFromBuffer(data, registry);
  factory VersionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      VersionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'VersionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: VersionRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  VersionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  VersionRequest copyWith(void Function(VersionRequest) updates) =>
      super.copyWith((message) => updates(message as VersionRequest))
          as VersionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use VersionRequest() / VersionRequest.new instead')
  static VersionRequest create() => VersionRequest._();
  static $pb.GeneratedMessage $_createMessage() => VersionRequest._();
  @$core.override
  VersionRequest createEmptyInstance() => VersionRequest._();
  @$core.pragma('dart2js:noInline')
  static VersionRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<VersionRequest>(
          VersionRequest.$_createMessage);
  static VersionRequest? _defaultInstance;
}

class VersionResponse extends $pb.GeneratedMessage {
  factory VersionResponse({
    $core.String? version,
    $core.String? schemaVersion,
  }) {
    final result = VersionResponse._();
    if (version != null) result.version = version;
    if (schemaVersion != null) result.schemaVersion = schemaVersion;
    return result;
  }

  VersionResponse._();

  factory VersionResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      VersionResponse()..mergeFromBuffer(data, registry);
  factory VersionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      VersionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'VersionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: VersionResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'version')
    ..aOS(2, _omitFieldNames ? '' : 'schemaVersion')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  VersionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  VersionResponse copyWith(void Function(VersionResponse) updates) =>
      super.copyWith((message) => updates(message as VersionResponse))
          as VersionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use VersionResponse() / VersionResponse.new instead')
  static VersionResponse create() => VersionResponse._();
  static $pb.GeneratedMessage $_createMessage() => VersionResponse._();
  @$core.override
  VersionResponse createEmptyInstance() => VersionResponse._();
  @$core.pragma('dart2js:noInline')
  static VersionResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<VersionResponse>(
          VersionResponse.$_createMessage);
  static VersionResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get version => $_getSZ(0);
  @$pb.TagNumber(1)
  set version($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasVersion() => $_has(0);
  @$pb.TagNumber(1)
  void clearVersion() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get schemaVersion => $_getSZ(1);
  @$pb.TagNumber(2)
  set schemaVersion($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSchemaVersion() => $_has(1);
  @$pb.TagNumber(2)
  void clearSchemaVersion() => $_clearField(2);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
