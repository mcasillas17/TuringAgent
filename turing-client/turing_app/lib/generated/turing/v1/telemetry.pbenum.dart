// This is a generated file - do not edit.
//
// Generated from turing/v1/telemetry.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// Where reported token counts come from. Turing records only counts the
/// provider itself returned; local context-budget estimates and inferred dollar
/// costs are strictly excluded.
class UsageProvenance extends $pb.ProtobufEnum {
  static const UsageProvenance USAGE_PROVENANCE_UNSPECIFIED = UsageProvenance._(
      0, _omitEnumNames ? '' : 'USAGE_PROVENANCE_UNSPECIFIED');
  static const UsageProvenance USAGE_PROVENANCE_PROVIDER_REPORTED =
      UsageProvenance._(
          1, _omitEnumNames ? '' : 'USAGE_PROVENANCE_PROVIDER_REPORTED');

  static const $core.List<UsageProvenance> values = <UsageProvenance>[
    USAGE_PROVENANCE_UNSPECIFIED,
    USAGE_PROVENANCE_PROVIDER_REPORTED,
  ];

  static final $core.List<UsageProvenance?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 1);
  static UsageProvenance? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const UsageProvenance._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
