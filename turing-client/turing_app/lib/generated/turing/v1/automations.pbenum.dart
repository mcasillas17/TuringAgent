// This is a generated file - do not edit.
//
// Generated from turing/v1/automations.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// Owner setting deciding whether an automation's run outcome is pushed to its
/// configured channel binding (F14.2).
class AutomationResultPushPolicy extends $pb.ProtobufEnum {
  static const AutomationResultPushPolicy
      AUTOMATION_RESULT_PUSH_POLICY_UNSPECIFIED = AutomationResultPushPolicy._(
          0, _omitEnumNames ? '' : 'AUTOMATION_RESULT_PUSH_POLICY_UNSPECIFIED');
  static const AutomationResultPushPolicy
      AUTOMATION_RESULT_PUSH_POLICY_FAILURES_ONLY =
      AutomationResultPushPolicy._(1,
          _omitEnumNames ? '' : 'AUTOMATION_RESULT_PUSH_POLICY_FAILURES_ONLY');
  static const AutomationResultPushPolicy AUTOMATION_RESULT_PUSH_POLICY_ALWAYS =
      AutomationResultPushPolicy._(
          2, _omitEnumNames ? '' : 'AUTOMATION_RESULT_PUSH_POLICY_ALWAYS');
  static const AutomationResultPushPolicy AUTOMATION_RESULT_PUSH_POLICY_NEVER =
      AutomationResultPushPolicy._(
          3, _omitEnumNames ? '' : 'AUTOMATION_RESULT_PUSH_POLICY_NEVER');

  static const $core.List<AutomationResultPushPolicy> values =
      <AutomationResultPushPolicy>[
    AUTOMATION_RESULT_PUSH_POLICY_UNSPECIFIED,
    AUTOMATION_RESULT_PUSH_POLICY_FAILURES_ONLY,
    AUTOMATION_RESULT_PUSH_POLICY_ALWAYS,
    AUTOMATION_RESULT_PUSH_POLICY_NEVER,
  ];

  static final $core.List<AutomationResultPushPolicy?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static AutomationResultPushPolicy? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const AutomationResultPushPolicy._(super.value, super.name);
}

class AutomationScheduleKind extends $pb.ProtobufEnum {
  static const AutomationScheduleKind AUTOMATION_SCHEDULE_KIND_UNSPECIFIED =
      AutomationScheduleKind._(
          0, _omitEnumNames ? '' : 'AUTOMATION_SCHEDULE_KIND_UNSPECIFIED');
  static const AutomationScheduleKind AUTOMATION_SCHEDULE_KIND_INTERVAL =
      AutomationScheduleKind._(
          1, _omitEnumNames ? '' : 'AUTOMATION_SCHEDULE_KIND_INTERVAL');
  static const AutomationScheduleKind AUTOMATION_SCHEDULE_KIND_DAILY =
      AutomationScheduleKind._(
          2, _omitEnumNames ? '' : 'AUTOMATION_SCHEDULE_KIND_DAILY');

  /// Triggered by admitted events on a proactive GitHub watch (PRO-001).
  /// Never fired by the time scheduler.
  static const AutomationScheduleKind AUTOMATION_SCHEDULE_KIND_EVENT =
      AutomationScheduleKind._(
          3, _omitEnumNames ? '' : 'AUTOMATION_SCHEDULE_KIND_EVENT');

  static const $core.List<AutomationScheduleKind> values =
      <AutomationScheduleKind>[
    AUTOMATION_SCHEDULE_KIND_UNSPECIFIED,
    AUTOMATION_SCHEDULE_KIND_INTERVAL,
    AUTOMATION_SCHEDULE_KIND_DAILY,
    AUTOMATION_SCHEDULE_KIND_EVENT,
  ];

  static final $core.List<AutomationScheduleKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static AutomationScheduleKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const AutomationScheduleKind._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
