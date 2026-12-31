// This is a generated file - do not edit.
//
// Generated from turing/v1/reminders.proto.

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

import 'reminders.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'reminders.pbenum.dart';

/// A structured prospective-memory reminder or intended action (PRS-001).
/// Stored in its own durable domain table — never prose hidden inside beliefs.
/// An optional automation_id is strictly an organizational link and never
/// triggers or widens unattended tool permission.
class Reminder extends $pb.GeneratedMessage {
  factory Reminder({
    $core.String? reminderId,
    $core.String? title,
    $core.String? body,
    $1.Timestamp? dueAt,
    $core.String? timezone,
    $core.String? localDueWall,
    ReminderStatus? status,
    $fixnum.Int64? stateVersion,
    $fixnum.Int64? lastDeliveredVersion,
    $1.Timestamp? lastDeliveredAt,
    ReminderDeliveryStatus? deliveryStatus,
    $core.String? deliveryReasonCode,
    $1.Timestamp? snoozedUntil,
    $1.Timestamp? completedAt,
    $1.Timestamp? cancelledAt,
    $core.String? sessionId,
    $core.String? automationId,
    $core.String? channelBindingId,
    $1.Timestamp? createdAt,
    $1.Timestamp? updatedAt,
  }) {
    final result = Reminder._();
    if (reminderId != null) result.reminderId = reminderId;
    if (title != null) result.title = title;
    if (body != null) result.body = body;
    if (dueAt != null) result.dueAt = dueAt;
    if (timezone != null) result.timezone = timezone;
    if (localDueWall != null) result.localDueWall = localDueWall;
    if (status != null) result.status = status;
    if (stateVersion != null) result.stateVersion = stateVersion;
    if (lastDeliveredVersion != null)
      result.lastDeliveredVersion = lastDeliveredVersion;
    if (lastDeliveredAt != null) result.lastDeliveredAt = lastDeliveredAt;
    if (deliveryStatus != null) result.deliveryStatus = deliveryStatus;
    if (deliveryReasonCode != null)
      result.deliveryReasonCode = deliveryReasonCode;
    if (snoozedUntil != null) result.snoozedUntil = snoozedUntil;
    if (completedAt != null) result.completedAt = completedAt;
    if (cancelledAt != null) result.cancelledAt = cancelledAt;
    if (sessionId != null) result.sessionId = sessionId;
    if (automationId != null) result.automationId = automationId;
    if (channelBindingId != null) result.channelBindingId = channelBindingId;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    return result;
  }

  Reminder._();

  factory Reminder.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Reminder()..mergeFromBuffer(data, registry);
  factory Reminder.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Reminder()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Reminder',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: Reminder.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'reminderId')
    ..aOS(2, _omitFieldNames ? '' : 'title')
    ..aOS(3, _omitFieldNames ? '' : 'body')
    ..aOM<$1.Timestamp>(4, _omitFieldNames ? '' : 'dueAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOS(5, _omitFieldNames ? '' : 'timezone')
    ..aOS(6, _omitFieldNames ? '' : 'localDueWall')
    ..aE<ReminderStatus>(7, _omitFieldNames ? '' : 'status',
        enumValues: ReminderStatus.values)
    ..aInt64(8, _omitFieldNames ? '' : 'stateVersion')
    ..aInt64(9, _omitFieldNames ? '' : 'lastDeliveredVersion')
    ..aOM<$1.Timestamp>(10, _omitFieldNames ? '' : 'lastDeliveredAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aE<ReminderDeliveryStatus>(11, _omitFieldNames ? '' : 'deliveryStatus',
        enumValues: ReminderDeliveryStatus.values)
    ..aOS(12, _omitFieldNames ? '' : 'deliveryReasonCode')
    ..aOM<$1.Timestamp>(13, _omitFieldNames ? '' : 'snoozedUntil',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(14, _omitFieldNames ? '' : 'completedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(15, _omitFieldNames ? '' : 'cancelledAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOS(16, _omitFieldNames ? '' : 'sessionId')
    ..aOS(17, _omitFieldNames ? '' : 'automationId')
    ..aOS(18, _omitFieldNames ? '' : 'channelBindingId')
    ..aOM<$1.Timestamp>(19, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(20, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Reminder clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Reminder copyWith(void Function(Reminder) updates) =>
      super.copyWith((message) => updates(message as Reminder)) as Reminder;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Reminder() / Reminder.new instead')
  static Reminder create() => Reminder._();
  static $pb.GeneratedMessage $_createMessage() => Reminder._();
  @$core.override
  Reminder createEmptyInstance() => Reminder._();
  @$core.pragma('dart2js:noInline')
  static Reminder getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Reminder>(Reminder.$_createMessage);
  static Reminder? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get reminderId => $_getSZ(0);
  @$pb.TagNumber(1)
  set reminderId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasReminderId() => $_has(0);
  @$pb.TagNumber(1)
  void clearReminderId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get title => $_getSZ(1);
  @$pb.TagNumber(2)
  set title($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTitle() => $_has(1);
  @$pb.TagNumber(2)
  void clearTitle() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get body => $_getSZ(2);
  @$pb.TagNumber(3)
  set body($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasBody() => $_has(2);
  @$pb.TagNumber(3)
  void clearBody() => $_clearField(3);

  /// Canonical due instant in UTC.
  @$pb.TagNumber(4)
  $1.Timestamp get dueAt => $_getN(3);
  @$pb.TagNumber(4)
  set dueAt($1.Timestamp value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasDueAt() => $_has(3);
  @$pb.TagNumber(4)
  void clearDueAt() => $_clearField(4);
  @$pb.TagNumber(4)
  $1.Timestamp ensureDueAt() => $_ensure(3);

  /// Valid IANA timezone name (e.g. "America/New_York", "UTC").
  @$pb.TagNumber(5)
  $core.String get timezone => $_getSZ(4);
  @$pb.TagNumber(5)
  set timezone($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasTimezone() => $_has(4);
  @$pb.TagNumber(5)
  void clearTimezone() => $_clearField(5);

  /// Local wall-clock anchor ("YYYY-MM-DDTHH:MM:SS") in timezone so timezone
  /// updates and DST transitions resolve deterministically.
  @$pb.TagNumber(6)
  $core.String get localDueWall => $_getSZ(5);
  @$pb.TagNumber(6)
  set localDueWall($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasLocalDueWall() => $_has(5);
  @$pb.TagNumber(6)
  void clearLocalDueWall() => $_clearField(6);

  @$pb.TagNumber(7)
  ReminderStatus get status => $_getN(6);
  @$pb.TagNumber(7)
  set status(ReminderStatus value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasStatus() => $_has(6);
  @$pb.TagNumber(7)
  void clearStatus() => $_clearField(7);

  /// Monotonic version incremented on every state mutation; F14 outward
  /// delivery sends at most once per state_version.
  @$pb.TagNumber(8)
  $fixnum.Int64 get stateVersion => $_getI64(7);
  @$pb.TagNumber(8)
  set stateVersion($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasStateVersion() => $_has(7);
  @$pb.TagNumber(8)
  void clearStateVersion() => $_clearField(8);

  @$pb.TagNumber(9)
  $fixnum.Int64 get lastDeliveredVersion => $_getI64(8);
  @$pb.TagNumber(9)
  set lastDeliveredVersion($fixnum.Int64 value) => $_setInt64(8, value);
  @$pb.TagNumber(9)
  $core.bool hasLastDeliveredVersion() => $_has(8);
  @$pb.TagNumber(9)
  void clearLastDeliveredVersion() => $_clearField(9);

  @$pb.TagNumber(10)
  $1.Timestamp get lastDeliveredAt => $_getN(9);
  @$pb.TagNumber(10)
  set lastDeliveredAt($1.Timestamp value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasLastDeliveredAt() => $_has(9);
  @$pb.TagNumber(10)
  void clearLastDeliveredAt() => $_clearField(10);
  @$pb.TagNumber(10)
  $1.Timestamp ensureLastDeliveredAt() => $_ensure(9);

  @$pb.TagNumber(11)
  ReminderDeliveryStatus get deliveryStatus => $_getN(10);
  @$pb.TagNumber(11)
  set deliveryStatus(ReminderDeliveryStatus value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasDeliveryStatus() => $_has(10);
  @$pb.TagNumber(11)
  void clearDeliveryStatus() => $_clearField(11);

  /// Closed content-free reason code for missed/refused/quiet-fenced delivery.
  @$pb.TagNumber(12)
  $core.String get deliveryReasonCode => $_getSZ(11);
  @$pb.TagNumber(12)
  set deliveryReasonCode($core.String value) => $_setString(11, value);
  @$pb.TagNumber(12)
  $core.bool hasDeliveryReasonCode() => $_has(11);
  @$pb.TagNumber(12)
  void clearDeliveryReasonCode() => $_clearField(12);

  @$pb.TagNumber(13)
  $1.Timestamp get snoozedUntil => $_getN(12);
  @$pb.TagNumber(13)
  set snoozedUntil($1.Timestamp value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasSnoozedUntil() => $_has(12);
  @$pb.TagNumber(13)
  void clearSnoozedUntil() => $_clearField(13);
  @$pb.TagNumber(13)
  $1.Timestamp ensureSnoozedUntil() => $_ensure(12);

  @$pb.TagNumber(14)
  $1.Timestamp get completedAt => $_getN(13);
  @$pb.TagNumber(14)
  set completedAt($1.Timestamp value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasCompletedAt() => $_has(13);
  @$pb.TagNumber(14)
  void clearCompletedAt() => $_clearField(14);
  @$pb.TagNumber(14)
  $1.Timestamp ensureCompletedAt() => $_ensure(13);

  @$pb.TagNumber(15)
  $1.Timestamp get cancelledAt => $_getN(14);
  @$pb.TagNumber(15)
  set cancelledAt($1.Timestamp value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasCancelledAt() => $_has(14);
  @$pb.TagNumber(15)
  void clearCancelledAt() => $_clearField(15);
  @$pb.TagNumber(15)
  $1.Timestamp ensureCancelledAt() => $_ensure(14);

  /// Optional linked conversation, automation reference, or single channel
  /// delivery target (CHN-002; no fallback to other bindings).
  @$pb.TagNumber(16)
  $core.String get sessionId => $_getSZ(15);
  @$pb.TagNumber(16)
  set sessionId($core.String value) => $_setString(15, value);
  @$pb.TagNumber(16)
  $core.bool hasSessionId() => $_has(15);
  @$pb.TagNumber(16)
  void clearSessionId() => $_clearField(16);

  @$pb.TagNumber(17)
  $core.String get automationId => $_getSZ(16);
  @$pb.TagNumber(17)
  set automationId($core.String value) => $_setString(16, value);
  @$pb.TagNumber(17)
  $core.bool hasAutomationId() => $_has(16);
  @$pb.TagNumber(17)
  void clearAutomationId() => $_clearField(17);

  @$pb.TagNumber(18)
  $core.String get channelBindingId => $_getSZ(17);
  @$pb.TagNumber(18)
  set channelBindingId($core.String value) => $_setString(17, value);
  @$pb.TagNumber(18)
  $core.bool hasChannelBindingId() => $_has(17);
  @$pb.TagNumber(18)
  void clearChannelBindingId() => $_clearField(18);

  @$pb.TagNumber(19)
  $1.Timestamp get createdAt => $_getN(18);
  @$pb.TagNumber(19)
  set createdAt($1.Timestamp value) => $_setField(19, value);
  @$pb.TagNumber(19)
  $core.bool hasCreatedAt() => $_has(18);
  @$pb.TagNumber(19)
  void clearCreatedAt() => $_clearField(19);
  @$pb.TagNumber(19)
  $1.Timestamp ensureCreatedAt() => $_ensure(18);

  @$pb.TagNumber(20)
  $1.Timestamp get updatedAt => $_getN(19);
  @$pb.TagNumber(20)
  set updatedAt($1.Timestamp value) => $_setField(20, value);
  @$pb.TagNumber(20)
  $core.bool hasUpdatedAt() => $_has(19);
  @$pb.TagNumber(20)
  void clearUpdatedAt() => $_clearField(20);
  @$pb.TagNumber(20)
  $1.Timestamp ensureUpdatedAt() => $_ensure(19);
}

class CreateReminderRequest extends $pb.GeneratedMessage {
  factory CreateReminderRequest({
    $core.String? title,
    $core.String? body,
    $1.Timestamp? dueAt,
    $core.String? timezone,
    $core.String? localDueWall,
    $core.String? sessionId,
    $core.String? automationId,
    $core.String? channelBindingId,
  }) {
    final result = CreateReminderRequest._();
    if (title != null) result.title = title;
    if (body != null) result.body = body;
    if (dueAt != null) result.dueAt = dueAt;
    if (timezone != null) result.timezone = timezone;
    if (localDueWall != null) result.localDueWall = localDueWall;
    if (sessionId != null) result.sessionId = sessionId;
    if (automationId != null) result.automationId = automationId;
    if (channelBindingId != null) result.channelBindingId = channelBindingId;
    return result;
  }

  CreateReminderRequest._();

  factory CreateReminderRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateReminderRequest()..mergeFromBuffer(data, registry);
  factory CreateReminderRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateReminderRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateReminderRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CreateReminderRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'title')
    ..aOS(2, _omitFieldNames ? '' : 'body')
    ..aOM<$1.Timestamp>(3, _omitFieldNames ? '' : 'dueAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOS(4, _omitFieldNames ? '' : 'timezone')
    ..aOS(5, _omitFieldNames ? '' : 'localDueWall')
    ..aOS(6, _omitFieldNames ? '' : 'sessionId')
    ..aOS(7, _omitFieldNames ? '' : 'automationId')
    ..aOS(8, _omitFieldNames ? '' : 'channelBindingId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateReminderRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateReminderRequest copyWith(
          void Function(CreateReminderRequest) updates) =>
      super.copyWith((message) => updates(message as CreateReminderRequest))
          as CreateReminderRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CreateReminderRequest() / CreateReminderRequest.new instead')
  static CreateReminderRequest create() => CreateReminderRequest._();
  static $pb.GeneratedMessage $_createMessage() => CreateReminderRequest._();
  @$core.override
  CreateReminderRequest createEmptyInstance() => CreateReminderRequest._();
  @$core.pragma('dart2js:noInline')
  static CreateReminderRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateReminderRequest>(
          CreateReminderRequest.$_createMessage);
  static CreateReminderRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get title => $_getSZ(0);
  @$pb.TagNumber(1)
  set title($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasTitle() => $_has(0);
  @$pb.TagNumber(1)
  void clearTitle() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get body => $_getSZ(1);
  @$pb.TagNumber(2)
  set body($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasBody() => $_has(1);
  @$pb.TagNumber(2)
  void clearBody() => $_clearField(2);

  /// Supply either due_at (UTC instant) or local_due_wall ("YYYY-MM-DDTHH:MM"
  /// or "YYYY-MM-DDTHH:MM:SS") resolved deterministically in timezone.
  @$pb.TagNumber(3)
  $1.Timestamp get dueAt => $_getN(2);
  @$pb.TagNumber(3)
  set dueAt($1.Timestamp value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasDueAt() => $_has(2);
  @$pb.TagNumber(3)
  void clearDueAt() => $_clearField(3);
  @$pb.TagNumber(3)
  $1.Timestamp ensureDueAt() => $_ensure(2);

  @$pb.TagNumber(4)
  $core.String get timezone => $_getSZ(3);
  @$pb.TagNumber(4)
  set timezone($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTimezone() => $_has(3);
  @$pb.TagNumber(4)
  void clearTimezone() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get localDueWall => $_getSZ(4);
  @$pb.TagNumber(5)
  set localDueWall($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasLocalDueWall() => $_has(4);
  @$pb.TagNumber(5)
  void clearLocalDueWall() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get sessionId => $_getSZ(5);
  @$pb.TagNumber(6)
  set sessionId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasSessionId() => $_has(5);
  @$pb.TagNumber(6)
  void clearSessionId() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get automationId => $_getSZ(6);
  @$pb.TagNumber(7)
  set automationId($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasAutomationId() => $_has(6);
  @$pb.TagNumber(7)
  void clearAutomationId() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get channelBindingId => $_getSZ(7);
  @$pb.TagNumber(8)
  set channelBindingId($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasChannelBindingId() => $_has(7);
  @$pb.TagNumber(8)
  void clearChannelBindingId() => $_clearField(8);
}

class GetReminderRequest extends $pb.GeneratedMessage {
  factory GetReminderRequest({
    $core.String? reminderId,
  }) {
    final result = GetReminderRequest._();
    if (reminderId != null) result.reminderId = reminderId;
    return result;
  }

  GetReminderRequest._();

  factory GetReminderRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetReminderRequest()..mergeFromBuffer(data, registry);
  factory GetReminderRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetReminderRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetReminderRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetReminderRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'reminderId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetReminderRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetReminderRequest copyWith(void Function(GetReminderRequest) updates) =>
      super.copyWith((message) => updates(message as GetReminderRequest))
          as GetReminderRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use GetReminderRequest() / GetReminderRequest.new instead')
  static GetReminderRequest create() => GetReminderRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetReminderRequest._();
  @$core.override
  GetReminderRequest createEmptyInstance() => GetReminderRequest._();
  @$core.pragma('dart2js:noInline')
  static GetReminderRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetReminderRequest>(
          GetReminderRequest.$_createMessage);
  static GetReminderRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get reminderId => $_getSZ(0);
  @$pb.TagNumber(1)
  set reminderId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasReminderId() => $_has(0);
  @$pb.TagNumber(1)
  void clearReminderId() => $_clearField(1);
}

class ListRemindersRequest extends $pb.GeneratedMessage {
  factory ListRemindersRequest({
    $core.Iterable<ReminderStatus>? statuses,
    $core.bool? includeTerminal,
    $core.int? limit,
  }) {
    final result = ListRemindersRequest._();
    if (statuses != null) result.statuses.addAll(statuses);
    if (includeTerminal != null) result.includeTerminal = includeTerminal;
    if (limit != null) result.limit = limit;
    return result;
  }

  ListRemindersRequest._();

  factory ListRemindersRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListRemindersRequest()..mergeFromBuffer(data, registry);
  factory ListRemindersRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListRemindersRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListRemindersRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListRemindersRequest.$_createMessage)
    ..pc<ReminderStatus>(
        1, _omitFieldNames ? '' : 'statuses', $pb.PbFieldType.KE,
        valueOf: ReminderStatus.valueOf,
        enumValues: ReminderStatus.values,
        defaultEnumValue: ReminderStatus.REMINDER_STATUS_UNSPECIFIED)
    ..aOB(2, _omitFieldNames ? '' : 'includeTerminal')
    ..aI(3, _omitFieldNames ? '' : 'limit')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListRemindersRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListRemindersRequest copyWith(void Function(ListRemindersRequest) updates) =>
      super.copyWith((message) => updates(message as ListRemindersRequest))
          as ListRemindersRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListRemindersRequest() / ListRemindersRequest.new instead')
  static ListRemindersRequest create() => ListRemindersRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListRemindersRequest._();
  @$core.override
  ListRemindersRequest createEmptyInstance() => ListRemindersRequest._();
  @$core.pragma('dart2js:noInline')
  static ListRemindersRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListRemindersRequest>(
          ListRemindersRequest.$_createMessage);
  static ListRemindersRequest? _defaultInstance;

  /// Optional status allowlist. Empty returns all active reminders (plus
  /// terminal reminders when include_terminal is true).
  @$pb.TagNumber(1)
  $pb.PbList<ReminderStatus> get statuses => $_getList(0);

  @$pb.TagNumber(2)
  $core.bool get includeTerminal => $_getBF(1);
  @$pb.TagNumber(2)
  set includeTerminal($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasIncludeTerminal() => $_has(1);
  @$pb.TagNumber(2)
  void clearIncludeTerminal() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get limit => $_getIZ(2);
  @$pb.TagNumber(3)
  set limit($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasLimit() => $_has(2);
  @$pb.TagNumber(3)
  void clearLimit() => $_clearField(3);
}

class ListRemindersResponse extends $pb.GeneratedMessage {
  factory ListRemindersResponse({
    $core.Iterable<Reminder>? reminders,
  }) {
    final result = ListRemindersResponse._();
    if (reminders != null) result.reminders.addAll(reminders);
    return result;
  }

  ListRemindersResponse._();

  factory ListRemindersResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListRemindersResponse()..mergeFromBuffer(data, registry);
  factory ListRemindersResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListRemindersResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListRemindersResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListRemindersResponse.$_createMessage)
    ..pPM<Reminder>(1, _omitFieldNames ? '' : 'reminders',
        subBuilder: Reminder.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListRemindersResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListRemindersResponse copyWith(
          void Function(ListRemindersResponse) updates) =>
      super.copyWith((message) => updates(message as ListRemindersResponse))
          as ListRemindersResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListRemindersResponse() / ListRemindersResponse.new instead')
  static ListRemindersResponse create() => ListRemindersResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListRemindersResponse._();
  @$core.override
  ListRemindersResponse createEmptyInstance() => ListRemindersResponse._();
  @$core.pragma('dart2js:noInline')
  static ListRemindersResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListRemindersResponse>(
          ListRemindersResponse.$_createMessage);
  static ListRemindersResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<Reminder> get reminders => $_getList(0);
}

class UpdateReminderRequest extends $pb.GeneratedMessage {
  factory UpdateReminderRequest({
    $core.String? reminderId,
    $core.String? title,
    $core.String? body,
    $1.Timestamp? dueAt,
    $core.String? timezone,
    $core.String? localDueWall,
    $core.bool? preserveWallTime,
    $core.String? sessionId,
    $core.String? automationId,
    $core.String? channelBindingId,
    $core.bool? clearSessionId_11,
    $core.bool? clearAutomationId_12,
    $core.bool? clearChannelBindingId_13,
  }) {
    final result = UpdateReminderRequest._();
    if (reminderId != null) result.reminderId = reminderId;
    if (title != null) result.title = title;
    if (body != null) result.body = body;
    if (dueAt != null) result.dueAt = dueAt;
    if (timezone != null) result.timezone = timezone;
    if (localDueWall != null) result.localDueWall = localDueWall;
    if (preserveWallTime != null) result.preserveWallTime = preserveWallTime;
    if (sessionId != null) result.sessionId = sessionId;
    if (automationId != null) result.automationId = automationId;
    if (channelBindingId != null) result.channelBindingId = channelBindingId;
    if (clearSessionId_11 != null) result.clearSessionId_11 = clearSessionId_11;
    if (clearAutomationId_12 != null)
      result.clearAutomationId_12 = clearAutomationId_12;
    if (clearChannelBindingId_13 != null)
      result.clearChannelBindingId_13 = clearChannelBindingId_13;
    return result;
  }

  UpdateReminderRequest._();

  factory UpdateReminderRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateReminderRequest()..mergeFromBuffer(data, registry);
  factory UpdateReminderRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateReminderRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UpdateReminderRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: UpdateReminderRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'reminderId')
    ..aOS(2, _omitFieldNames ? '' : 'title')
    ..aOS(3, _omitFieldNames ? '' : 'body')
    ..aOM<$1.Timestamp>(4, _omitFieldNames ? '' : 'dueAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOS(5, _omitFieldNames ? '' : 'timezone')
    ..aOS(6, _omitFieldNames ? '' : 'localDueWall')
    ..aOB(7, _omitFieldNames ? '' : 'preserveWallTime')
    ..aOS(8, _omitFieldNames ? '' : 'sessionId')
    ..aOS(9, _omitFieldNames ? '' : 'automationId')
    ..aOS(10, _omitFieldNames ? '' : 'channelBindingId')
    ..aOB(11, _omitFieldNames ? '' : 'clearSessionId')
    ..aOB(12, _omitFieldNames ? '' : 'clearAutomationId')
    ..aOB(13, _omitFieldNames ? '' : 'clearChannelBindingId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateReminderRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateReminderRequest copyWith(
          void Function(UpdateReminderRequest) updates) =>
      super.copyWith((message) => updates(message as UpdateReminderRequest))
          as UpdateReminderRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UpdateReminderRequest() / UpdateReminderRequest.new instead')
  static UpdateReminderRequest create() => UpdateReminderRequest._();
  static $pb.GeneratedMessage $_createMessage() => UpdateReminderRequest._();
  @$core.override
  UpdateReminderRequest createEmptyInstance() => UpdateReminderRequest._();
  @$core.pragma('dart2js:noInline')
  static UpdateReminderRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UpdateReminderRequest>(
          UpdateReminderRequest.$_createMessage);
  static UpdateReminderRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get reminderId => $_getSZ(0);
  @$pb.TagNumber(1)
  set reminderId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasReminderId() => $_has(0);
  @$pb.TagNumber(1)
  void clearReminderId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get title => $_getSZ(1);
  @$pb.TagNumber(2)
  set title($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTitle() => $_has(1);
  @$pb.TagNumber(2)
  void clearTitle() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get body => $_getSZ(2);
  @$pb.TagNumber(3)
  set body($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasBody() => $_has(2);
  @$pb.TagNumber(3)
  void clearBody() => $_clearField(3);

  @$pb.TagNumber(4)
  $1.Timestamp get dueAt => $_getN(3);
  @$pb.TagNumber(4)
  set dueAt($1.Timestamp value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasDueAt() => $_has(3);
  @$pb.TagNumber(4)
  void clearDueAt() => $_clearField(4);
  @$pb.TagNumber(4)
  $1.Timestamp ensureDueAt() => $_ensure(3);

  @$pb.TagNumber(5)
  $core.String get timezone => $_getSZ(4);
  @$pb.TagNumber(5)
  set timezone($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasTimezone() => $_has(4);
  @$pb.TagNumber(5)
  void clearTimezone() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get localDueWall => $_getSZ(5);
  @$pb.TagNumber(6)
  set localDueWall($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasLocalDueWall() => $_has(5);
  @$pb.TagNumber(6)
  void clearLocalDueWall() => $_clearField(6);

  /// When true and timezone changes without an explicit due_at, recomputes
  /// due_at deterministically by keeping the stored local wall-clock time in
  /// the new IANA timezone. When false, preserves the exact UTC instant.
  @$pb.TagNumber(7)
  $core.bool get preserveWallTime => $_getBF(6);
  @$pb.TagNumber(7)
  set preserveWallTime($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasPreserveWallTime() => $_has(6);
  @$pb.TagNumber(7)
  void clearPreserveWallTime() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get sessionId => $_getSZ(7);
  @$pb.TagNumber(8)
  set sessionId($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasSessionId() => $_has(7);
  @$pb.TagNumber(8)
  void clearSessionId() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get automationId => $_getSZ(8);
  @$pb.TagNumber(9)
  set automationId($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasAutomationId() => $_has(8);
  @$pb.TagNumber(9)
  void clearAutomationId() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get channelBindingId => $_getSZ(9);
  @$pb.TagNumber(10)
  set channelBindingId($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasChannelBindingId() => $_has(9);
  @$pb.TagNumber(10)
  void clearChannelBindingId() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.bool get clearSessionId_11 => $_getBF(10);
  @$pb.TagNumber(11)
  set clearSessionId_11($core.bool value) => $_setBool(10, value);
  @$pb.TagNumber(11)
  $core.bool hasClearSessionId_11() => $_has(10);
  @$pb.TagNumber(11)
  void clearClearSessionId_11() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.bool get clearAutomationId_12 => $_getBF(11);
  @$pb.TagNumber(12)
  set clearAutomationId_12($core.bool value) => $_setBool(11, value);
  @$pb.TagNumber(12)
  $core.bool hasClearAutomationId_12() => $_has(11);
  @$pb.TagNumber(12)
  void clearClearAutomationId_12() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.bool get clearChannelBindingId_13 => $_getBF(12);
  @$pb.TagNumber(13)
  set clearChannelBindingId_13($core.bool value) => $_setBool(12, value);
  @$pb.TagNumber(13)
  $core.bool hasClearChannelBindingId_13() => $_has(12);
  @$pb.TagNumber(13)
  void clearClearChannelBindingId_13() => $_clearField(13);
}

class SnoozeReminderRequest extends $pb.GeneratedMessage {
  factory SnoozeReminderRequest({
    $core.String? reminderId,
    $1.Timestamp? snoozeUntil,
    $core.int? durationMinutes,
  }) {
    final result = SnoozeReminderRequest._();
    if (reminderId != null) result.reminderId = reminderId;
    if (snoozeUntil != null) result.snoozeUntil = snoozeUntil;
    if (durationMinutes != null) result.durationMinutes = durationMinutes;
    return result;
  }

  SnoozeReminderRequest._();

  factory SnoozeReminderRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SnoozeReminderRequest()..mergeFromBuffer(data, registry);
  factory SnoozeReminderRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SnoozeReminderRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SnoozeReminderRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SnoozeReminderRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'reminderId')
    ..aOM<$1.Timestamp>(2, _omitFieldNames ? '' : 'snoozeUntil',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aI(3, _omitFieldNames ? '' : 'durationMinutes')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SnoozeReminderRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SnoozeReminderRequest copyWith(
          void Function(SnoozeReminderRequest) updates) =>
      super.copyWith((message) => updates(message as SnoozeReminderRequest))
          as SnoozeReminderRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SnoozeReminderRequest() / SnoozeReminderRequest.new instead')
  static SnoozeReminderRequest create() => SnoozeReminderRequest._();
  static $pb.GeneratedMessage $_createMessage() => SnoozeReminderRequest._();
  @$core.override
  SnoozeReminderRequest createEmptyInstance() => SnoozeReminderRequest._();
  @$core.pragma('dart2js:noInline')
  static SnoozeReminderRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SnoozeReminderRequest>(
          SnoozeReminderRequest.$_createMessage);
  static SnoozeReminderRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get reminderId => $_getSZ(0);
  @$pb.TagNumber(1)
  set reminderId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasReminderId() => $_has(0);
  @$pb.TagNumber(1)
  void clearReminderId() => $_clearField(1);

  /// Supply either an explicit future snooze_until timestamp or a positive
  /// duration_minutes offset from now.
  @$pb.TagNumber(2)
  $1.Timestamp get snoozeUntil => $_getN(1);
  @$pb.TagNumber(2)
  set snoozeUntil($1.Timestamp value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasSnoozeUntil() => $_has(1);
  @$pb.TagNumber(2)
  void clearSnoozeUntil() => $_clearField(2);
  @$pb.TagNumber(2)
  $1.Timestamp ensureSnoozeUntil() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.int get durationMinutes => $_getIZ(2);
  @$pb.TagNumber(3)
  set durationMinutes($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDurationMinutes() => $_has(2);
  @$pb.TagNumber(3)
  void clearDurationMinutes() => $_clearField(3);
}

class CompleteReminderRequest extends $pb.GeneratedMessage {
  factory CompleteReminderRequest({
    $core.String? reminderId,
  }) {
    final result = CompleteReminderRequest._();
    if (reminderId != null) result.reminderId = reminderId;
    return result;
  }

  CompleteReminderRequest._();

  factory CompleteReminderRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CompleteReminderRequest()..mergeFromBuffer(data, registry);
  factory CompleteReminderRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CompleteReminderRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CompleteReminderRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CompleteReminderRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'reminderId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CompleteReminderRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CompleteReminderRequest copyWith(
          void Function(CompleteReminderRequest) updates) =>
      super.copyWith((message) => updates(message as CompleteReminderRequest))
          as CompleteReminderRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CompleteReminderRequest() / CompleteReminderRequest.new instead')
  static CompleteReminderRequest create() => CompleteReminderRequest._();
  static $pb.GeneratedMessage $_createMessage() => CompleteReminderRequest._();
  @$core.override
  CompleteReminderRequest createEmptyInstance() => CompleteReminderRequest._();
  @$core.pragma('dart2js:noInline')
  static CompleteReminderRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CompleteReminderRequest>(
          CompleteReminderRequest.$_createMessage);
  static CompleteReminderRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get reminderId => $_getSZ(0);
  @$pb.TagNumber(1)
  set reminderId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasReminderId() => $_has(0);
  @$pb.TagNumber(1)
  void clearReminderId() => $_clearField(1);
}

class CancelReminderRequest extends $pb.GeneratedMessage {
  factory CancelReminderRequest({
    $core.String? reminderId,
  }) {
    final result = CancelReminderRequest._();
    if (reminderId != null) result.reminderId = reminderId;
    return result;
  }

  CancelReminderRequest._();

  factory CancelReminderRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelReminderRequest()..mergeFromBuffer(data, registry);
  factory CancelReminderRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelReminderRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CancelReminderRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CancelReminderRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'reminderId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelReminderRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelReminderRequest copyWith(
          void Function(CancelReminderRequest) updates) =>
      super.copyWith((message) => updates(message as CancelReminderRequest))
          as CancelReminderRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CancelReminderRequest() / CancelReminderRequest.new instead')
  static CancelReminderRequest create() => CancelReminderRequest._();
  static $pb.GeneratedMessage $_createMessage() => CancelReminderRequest._();
  @$core.override
  CancelReminderRequest createEmptyInstance() => CancelReminderRequest._();
  @$core.pragma('dart2js:noInline')
  static CancelReminderRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CancelReminderRequest>(
          CancelReminderRequest.$_createMessage);
  static CancelReminderRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get reminderId => $_getSZ(0);
  @$pb.TagNumber(1)
  set reminderId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasReminderId() => $_has(0);
  @$pb.TagNumber(1)
  void clearReminderId() => $_clearField(1);
}

class DeleteReminderRequest extends $pb.GeneratedMessage {
  factory DeleteReminderRequest({
    $core.String? reminderId,
  }) {
    final result = DeleteReminderRequest._();
    if (reminderId != null) result.reminderId = reminderId;
    return result;
  }

  DeleteReminderRequest._();

  factory DeleteReminderRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteReminderRequest()..mergeFromBuffer(data, registry);
  factory DeleteReminderRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteReminderRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteReminderRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteReminderRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'reminderId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteReminderRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteReminderRequest copyWith(
          void Function(DeleteReminderRequest) updates) =>
      super.copyWith((message) => updates(message as DeleteReminderRequest))
          as DeleteReminderRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteReminderRequest() / DeleteReminderRequest.new instead')
  static DeleteReminderRequest create() => DeleteReminderRequest._();
  static $pb.GeneratedMessage $_createMessage() => DeleteReminderRequest._();
  @$core.override
  DeleteReminderRequest createEmptyInstance() => DeleteReminderRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteReminderRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteReminderRequest>(
          DeleteReminderRequest.$_createMessage);
  static DeleteReminderRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get reminderId => $_getSZ(0);
  @$pb.TagNumber(1)
  set reminderId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasReminderId() => $_has(0);
  @$pb.TagNumber(1)
  void clearReminderId() => $_clearField(1);
}

class DeleteReminderResponse extends $pb.GeneratedMessage {
  factory DeleteReminderResponse() => DeleteReminderResponse._();

  DeleteReminderResponse._();

  factory DeleteReminderResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteReminderResponse()..mergeFromBuffer(data, registry);
  factory DeleteReminderResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteReminderResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteReminderResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteReminderResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteReminderResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteReminderResponse copyWith(
          void Function(DeleteReminderResponse) updates) =>
      super.copyWith((message) => updates(message as DeleteReminderResponse))
          as DeleteReminderResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteReminderResponse() / DeleteReminderResponse.new instead')
  static DeleteReminderResponse create() => DeleteReminderResponse._();
  static $pb.GeneratedMessage $_createMessage() => DeleteReminderResponse._();
  @$core.override
  DeleteReminderResponse createEmptyInstance() => DeleteReminderResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteReminderResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteReminderResponse>(
          DeleteReminderResponse.$_createMessage);
  static DeleteReminderResponse? _defaultInstance;
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
