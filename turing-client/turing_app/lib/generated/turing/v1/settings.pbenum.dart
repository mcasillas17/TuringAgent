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

import 'package:protobuf/protobuf.dart' as $pb;

/// Orchestrator-owned live settings groups (OPS-002). Host-owned secrets,
/// ports, API keys, TLS credentials, and local engine selection stay on the
/// host in .env via `./turing config` (OPS-001) and are never exposed here.
class ServerSettingsGroup extends $pb.ProtobufEnum {
  static const ServerSettingsGroup SERVER_SETTINGS_GROUP_UNSPECIFIED =
      ServerSettingsGroup._(
          0, _omitEnumNames ? '' : 'SERVER_SETTINGS_GROUP_UNSPECIFIED');
  static const ServerSettingsGroup SERVER_SETTINGS_GROUP_DELEGATION =
      ServerSettingsGroup._(
          1, _omitEnumNames ? '' : 'SERVER_SETTINGS_GROUP_DELEGATION');
  static const ServerSettingsGroup SERVER_SETTINGS_GROUP_APPROVALS =
      ServerSettingsGroup._(
          2, _omitEnumNames ? '' : 'SERVER_SETTINGS_GROUP_APPROVALS');
  static const ServerSettingsGroup SERVER_SETTINGS_GROUP_STREAMING =
      ServerSettingsGroup._(
          3, _omitEnumNames ? '' : 'SERVER_SETTINGS_GROUP_STREAMING');
  static const ServerSettingsGroup SERVER_SETTINGS_GROUP_QUEUE =
      ServerSettingsGroup._(
          4, _omitEnumNames ? '' : 'SERVER_SETTINGS_GROUP_QUEUE');
  static const ServerSettingsGroup SERVER_SETTINGS_GROUP_RETENTION =
      ServerSettingsGroup._(
          5, _omitEnumNames ? '' : 'SERVER_SETTINGS_GROUP_RETENTION');

  static const $core.List<ServerSettingsGroup> values = <ServerSettingsGroup>[
    SERVER_SETTINGS_GROUP_UNSPECIFIED,
    SERVER_SETTINGS_GROUP_DELEGATION,
    SERVER_SETTINGS_GROUP_APPROVALS,
    SERVER_SETTINGS_GROUP_STREAMING,
    SERVER_SETTINGS_GROUP_QUEUE,
    SERVER_SETTINGS_GROUP_RETENTION,
  ];

  static final $core.List<ServerSettingsGroup?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static ServerSettingsGroup? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ServerSettingsGroup._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
