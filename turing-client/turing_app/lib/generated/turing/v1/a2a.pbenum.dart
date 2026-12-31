// This is a generated file - do not edit.
//
// Generated from turing/v1/a2a.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

class A2aAuthScheme extends $pb.ProtobufEnum {
  static const A2aAuthScheme A2A_AUTH_SCHEME_UNSPECIFIED =
      A2aAuthScheme._(0, _omitEnumNames ? '' : 'A2A_AUTH_SCHEME_UNSPECIFIED');
  static const A2aAuthScheme A2A_AUTH_SCHEME_NONE =
      A2aAuthScheme._(1, _omitEnumNames ? '' : 'A2A_AUTH_SCHEME_NONE');
  static const A2aAuthScheme A2A_AUTH_SCHEME_BEARER =
      A2aAuthScheme._(2, _omitEnumNames ? '' : 'A2A_AUTH_SCHEME_BEARER');
  static const A2aAuthScheme A2A_AUTH_SCHEME_API_KEY =
      A2aAuthScheme._(3, _omitEnumNames ? '' : 'A2A_AUTH_SCHEME_API_KEY');

  static const $core.List<A2aAuthScheme> values = <A2aAuthScheme>[
    A2A_AUTH_SCHEME_UNSPECIFIED,
    A2A_AUTH_SCHEME_NONE,
    A2A_AUTH_SCHEME_BEARER,
    A2A_AUTH_SCHEME_API_KEY,
  ];

  static final $core.List<A2aAuthScheme?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static A2aAuthScheme? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const A2aAuthScheme._(super.value, super.name);
}

class A2aPeerLiveness extends $pb.ProtobufEnum {
  static const A2aPeerLiveness A2A_PEER_LIVENESS_UNSPECIFIED =
      A2aPeerLiveness._(
          0, _omitEnumNames ? '' : 'A2A_PEER_LIVENESS_UNSPECIFIED');
  static const A2aPeerLiveness A2A_PEER_LIVENESS_UNKNOWN =
      A2aPeerLiveness._(1, _omitEnumNames ? '' : 'A2A_PEER_LIVENESS_UNKNOWN');
  static const A2aPeerLiveness A2A_PEER_LIVENESS_UP =
      A2aPeerLiveness._(2, _omitEnumNames ? '' : 'A2A_PEER_LIVENESS_UP');
  static const A2aPeerLiveness A2A_PEER_LIVENESS_DOWN =
      A2aPeerLiveness._(3, _omitEnumNames ? '' : 'A2A_PEER_LIVENESS_DOWN');

  static const $core.List<A2aPeerLiveness> values = <A2aPeerLiveness>[
    A2A_PEER_LIVENESS_UNSPECIFIED,
    A2A_PEER_LIVENESS_UNKNOWN,
    A2A_PEER_LIVENESS_UP,
    A2A_PEER_LIVENESS_DOWN,
  ];

  static final $core.List<A2aPeerLiveness?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static A2aPeerLiveness? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const A2aPeerLiveness._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
