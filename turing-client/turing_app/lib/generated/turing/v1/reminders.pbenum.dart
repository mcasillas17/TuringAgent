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

import 'package:protobuf/protobuf.dart' as $pb;

/// Lifecycle status of a structured prospective-memory reminder (PRS-001).
class ReminderStatus extends $pb.ProtobufEnum {
  static const ReminderStatus REMINDER_STATUS_UNSPECIFIED =
      ReminderStatus._(0, _omitEnumNames ? '' : 'REMINDER_STATUS_UNSPECIFIED');
  static const ReminderStatus REMINDER_STATUS_PENDING =
      ReminderStatus._(1, _omitEnumNames ? '' : 'REMINDER_STATUS_PENDING');
  static const ReminderStatus REMINDER_STATUS_DUE =
      ReminderStatus._(2, _omitEnumNames ? '' : 'REMINDER_STATUS_DUE');
  static const ReminderStatus REMINDER_STATUS_DELIVERED =
      ReminderStatus._(3, _omitEnumNames ? '' : 'REMINDER_STATUS_DELIVERED');
  static const ReminderStatus REMINDER_STATUS_SNOOZED =
      ReminderStatus._(4, _omitEnumNames ? '' : 'REMINDER_STATUS_SNOOZED');
  static const ReminderStatus REMINDER_STATUS_COMPLETED =
      ReminderStatus._(5, _omitEnumNames ? '' : 'REMINDER_STATUS_COMPLETED');
  static const ReminderStatus REMINDER_STATUS_CANCELLED =
      ReminderStatus._(6, _omitEnumNames ? '' : 'REMINDER_STATUS_CANCELLED');

  static const $core.List<ReminderStatus> values = <ReminderStatus>[
    REMINDER_STATUS_UNSPECIFIED,
    REMINDER_STATUS_PENDING,
    REMINDER_STATUS_DUE,
    REMINDER_STATUS_DELIVERED,
    REMINDER_STATUS_SNOOZED,
    REMINDER_STATUS_COMPLETED,
    REMINDER_STATUS_CANCELLED,
  ];

  static final $core.List<ReminderStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 6);
  static ReminderStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ReminderStatus._(super.value, super.name);
}

/// Explicit outward-delivery state for a reminder (PRS-001, F14). Missed,
/// refused, and quiet-fenced deliveries stay explicitly visible in Needs-you.
class ReminderDeliveryStatus extends $pb.ProtobufEnum {
  static const ReminderDeliveryStatus REMINDER_DELIVERY_STATUS_UNSPECIFIED =
      ReminderDeliveryStatus._(
          0, _omitEnumNames ? '' : 'REMINDER_DELIVERY_STATUS_UNSPECIFIED');
  static const ReminderDeliveryStatus REMINDER_DELIVERY_STATUS_NONE =
      ReminderDeliveryStatus._(
          1, _omitEnumNames ? '' : 'REMINDER_DELIVERY_STATUS_NONE');
  static const ReminderDeliveryStatus REMINDER_DELIVERY_STATUS_IN_APP_ONLY =
      ReminderDeliveryStatus._(
          2, _omitEnumNames ? '' : 'REMINDER_DELIVERY_STATUS_IN_APP_ONLY');
  static const ReminderDeliveryStatus REMINDER_DELIVERY_STATUS_QUEUED =
      ReminderDeliveryStatus._(
          3, _omitEnumNames ? '' : 'REMINDER_DELIVERY_STATUS_QUEUED');
  static const ReminderDeliveryStatus REMINDER_DELIVERY_STATUS_SENT =
      ReminderDeliveryStatus._(
          4, _omitEnumNames ? '' : 'REMINDER_DELIVERY_STATUS_SENT');
  static const ReminderDeliveryStatus REMINDER_DELIVERY_STATUS_MISSED =
      ReminderDeliveryStatus._(
          5, _omitEnumNames ? '' : 'REMINDER_DELIVERY_STATUS_MISSED');
  static const ReminderDeliveryStatus REMINDER_DELIVERY_STATUS_REFUSED =
      ReminderDeliveryStatus._(
          6, _omitEnumNames ? '' : 'REMINDER_DELIVERY_STATUS_REFUSED');
  static const ReminderDeliveryStatus REMINDER_DELIVERY_STATUS_SKIPPED_QUIET =
      ReminderDeliveryStatus._(
          7, _omitEnumNames ? '' : 'REMINDER_DELIVERY_STATUS_SKIPPED_QUIET');

  static const $core.List<ReminderDeliveryStatus> values =
      <ReminderDeliveryStatus>[
    REMINDER_DELIVERY_STATUS_UNSPECIFIED,
    REMINDER_DELIVERY_STATUS_NONE,
    REMINDER_DELIVERY_STATUS_IN_APP_ONLY,
    REMINDER_DELIVERY_STATUS_QUEUED,
    REMINDER_DELIVERY_STATUS_SENT,
    REMINDER_DELIVERY_STATUS_MISSED,
    REMINDER_DELIVERY_STATUS_REFUSED,
    REMINDER_DELIVERY_STATUS_SKIPPED_QUIET,
  ];

  static final $core.List<ReminderDeliveryStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 7);
  static ReminderDeliveryStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ReminderDeliveryStatus._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
