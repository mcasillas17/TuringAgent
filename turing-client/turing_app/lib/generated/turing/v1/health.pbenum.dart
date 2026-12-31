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

import 'package:protobuf/protobuf.dart' as $pb;

/// Overall readiness derived from component health states (TUR-014 / F19).
class ReadinessStatus extends $pb.ProtobufEnum {
  static const ReadinessStatus READINESS_STATUS_UNSPECIFIED = ReadinessStatus._(
      0, _omitEnumNames ? '' : 'READINESS_STATUS_UNSPECIFIED');
  static const ReadinessStatus READINESS_STATUS_READY =
      ReadinessStatus._(1, _omitEnumNames ? '' : 'READINESS_STATUS_READY');
  static const ReadinessStatus READINESS_STATUS_STARTING =
      ReadinessStatus._(2, _omitEnumNames ? '' : 'READINESS_STATUS_STARTING');
  static const ReadinessStatus READINESS_STATUS_DEGRADED =
      ReadinessStatus._(3, _omitEnumNames ? '' : 'READINESS_STATUS_DEGRADED');
  static const ReadinessStatus READINESS_STATUS_UNHEALTHY =
      ReadinessStatus._(4, _omitEnumNames ? '' : 'READINESS_STATUS_UNHEALTHY');

  static const $core.List<ReadinessStatus> values = <ReadinessStatus>[
    READINESS_STATUS_UNSPECIFIED,
    READINESS_STATUS_READY,
    READINESS_STATUS_STARTING,
    READINESS_STATUS_DEGRADED,
    READINESS_STATUS_UNHEALTHY,
  ];

  static final $core.List<ReadinessStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static ReadinessStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ReadinessStatus._(super.value, super.name);
}

/// Per-component health state (F19: five closed states).
/// PAUSED is reserved strictly for the owner's own acts (quiet switch or
/// disabling a component), never for a dependency or source failure.
class ComponentHealthState extends $pb.ProtobufEnum {
  static const ComponentHealthState COMPONENT_HEALTH_STATE_UNSPECIFIED =
      ComponentHealthState._(
          0, _omitEnumNames ? '' : 'COMPONENT_HEALTH_STATE_UNSPECIFIED');
  static const ComponentHealthState COMPONENT_HEALTH_STATE_STARTING =
      ComponentHealthState._(
          1, _omitEnumNames ? '' : 'COMPONENT_HEALTH_STATE_STARTING');
  static const ComponentHealthState COMPONENT_HEALTH_STATE_READY =
      ComponentHealthState._(
          2, _omitEnumNames ? '' : 'COMPONENT_HEALTH_STATE_READY');
  static const ComponentHealthState COMPONENT_HEALTH_STATE_PAUSED =
      ComponentHealthState._(
          3, _omitEnumNames ? '' : 'COMPONENT_HEALTH_STATE_PAUSED');
  static const ComponentHealthState COMPONENT_HEALTH_STATE_DEGRADED =
      ComponentHealthState._(
          4, _omitEnumNames ? '' : 'COMPONENT_HEALTH_STATE_DEGRADED');
  static const ComponentHealthState COMPONENT_HEALTH_STATE_ERROR =
      ComponentHealthState._(
          5, _omitEnumNames ? '' : 'COMPONENT_HEALTH_STATE_ERROR');

  static const $core.List<ComponentHealthState> values = <ComponentHealthState>[
    COMPONENT_HEALTH_STATE_UNSPECIFIED,
    COMPONENT_HEALTH_STATE_STARTING,
    COMPONENT_HEALTH_STATE_READY,
    COMPONENT_HEALTH_STATE_PAUSED,
    COMPONENT_HEALTH_STATE_DEGRADED,
    COMPONENT_HEALTH_STATE_ERROR,
  ];

  static final $core.List<ComponentHealthState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static ComponentHealthState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ComponentHealthState._(super.value, super.name);
}

/// Who can resolve a degraded or failing component (F19).
class HealthRemediation extends $pb.ProtobufEnum {
  static const HealthRemediation HEALTH_REMEDIATION_UNSPECIFIED =
      HealthRemediation._(
          0, _omitEnumNames ? '' : 'HEALTH_REMEDIATION_UNSPECIFIED');
  static const HealthRemediation HEALTH_REMEDIATION_NONE =
      HealthRemediation._(1, _omitEnumNames ? '' : 'HEALTH_REMEDIATION_NONE');
  static const HealthRemediation HEALTH_REMEDIATION_RESTART_MAY_FIX =
      HealthRemediation._(
          2, _omitEnumNames ? '' : 'HEALTH_REMEDIATION_RESTART_MAY_FIX');
  static const HealthRemediation HEALTH_REMEDIATION_NEEDS_PERSON =
      HealthRemediation._(
          3, _omitEnumNames ? '' : 'HEALTH_REMEDIATION_NEEDS_PERSON');

  static const $core.List<HealthRemediation> values = <HealthRemediation>[
    HEALTH_REMEDIATION_UNSPECIFIED,
    HEALTH_REMEDIATION_NONE,
    HEALTH_REMEDIATION_RESTART_MAY_FIX,
    HEALTH_REMEDIATION_NEEDS_PERSON,
  ];

  static final $core.List<HealthRemediation?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static HealthRemediation? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const HealthRemediation._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
