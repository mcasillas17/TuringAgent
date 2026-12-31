// This is a generated file - do not edit.
//
// Generated from turing/v1/devices.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// Lifecycle state of a paired remote device. Revocation is permanent: a
/// revoked keypair cannot be re-paired or refreshed.
class DeviceStatus extends $pb.ProtobufEnum {
  static const DeviceStatus DEVICE_STATUS_UNSPECIFIED =
      DeviceStatus._(0, _omitEnumNames ? '' : 'DEVICE_STATUS_UNSPECIFIED');
  static const DeviceStatus DEVICE_STATUS_ACTIVE =
      DeviceStatus._(1, _omitEnumNames ? '' : 'DEVICE_STATUS_ACTIVE');
  static const DeviceStatus DEVICE_STATUS_REVOKED =
      DeviceStatus._(2, _omitEnumNames ? '' : 'DEVICE_STATUS_REVOKED');

  static const $core.List<DeviceStatus> values = <DeviceStatus>[
    DEVICE_STATUS_UNSPECIFIED,
    DEVICE_STATUS_ACTIVE,
    DEVICE_STATUS_REVOKED,
  ];

  static final $core.List<DeviceStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static DeviceStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const DeviceStatus._(super.value, super.name);
}

/// Least-privilege capability scopes granted to a paired device credential.
/// Every public RPC maps to an explicit scope; unmapped methods are denied
/// by default for device tokens.
class DeviceScope extends $pb.ProtobufEnum {
  static const DeviceScope DEVICE_SCOPE_UNSPECIFIED =
      DeviceScope._(0, _omitEnumNames ? '' : 'DEVICE_SCOPE_UNSPECIFIED');

  /// Read-only access to health, sessions, messages, events, config, skills,
  /// memory, team, automations, integrations, MCP servers, attention,
  /// telemetry, audit, and device listings.
  static const DeviceScope DEVICE_SCOPE_READ =
      DeviceScope._(1, _omitEnumNames ? '' : 'DEVICE_SCOPE_READ');

  /// Send messages, create/rename/archive/restore/delete sessions, cancel runs,
  /// prepare remote egress consent, and choose per-session external agents.
  static const DeviceScope DEVICE_SCOPE_CHAT =
      DeviceScope._(2, _omitEnumNames ? '' : 'DEVICE_SCOPE_CHAT');

  /// Approve or deny tool approvals, decide delegated egress consent, and
  /// dismiss Needs-you automation rows.
  static const DeviceScope DEVICE_SCOPE_APPROVALS =
      DeviceScope._(3, _omitEnumNames ? '' : 'DEVICE_SCOPE_APPROVALS');

  /// Mutate workspace configuration: skills, memory vault, integrations, MCP
  /// servers, automations, quiet switch, external agents, and team profiles.
  static const DeviceScope DEVICE_SCOPE_WORKSPACE =
      DeviceScope._(4, _omitEnumNames ? '' : 'DEVICE_SCOPE_WORKSPACE');

  /// Create pairing challenges, list devices, and revoke paired devices.
  static const DeviceScope DEVICE_SCOPE_DEVICES_MANAGE =
      DeviceScope._(5, _omitEnumNames ? '' : 'DEVICE_SCOPE_DEVICES_MANAGE');

  static const $core.List<DeviceScope> values = <DeviceScope>[
    DEVICE_SCOPE_UNSPECIFIED,
    DEVICE_SCOPE_READ,
    DEVICE_SCOPE_CHAT,
    DEVICE_SCOPE_APPROVALS,
    DEVICE_SCOPE_WORKSPACE,
    DEVICE_SCOPE_DEVICES_MANAGE,
  ];

  static final $core.List<DeviceScope?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static DeviceScope? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const DeviceScope._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
