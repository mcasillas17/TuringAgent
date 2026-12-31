// This is a generated file - do not edit.
//
// Generated from turing/v1/inbound_a2a.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// Explicit closed-vocabulary capabilities granted to a registered inbound
/// A2A v1.0 peer (A2A-002). Anonymous callers receive zero capability.
class InboundA2aScope extends $pb.ProtobufEnum {
  static const InboundA2aScope INBOUND_A2A_SCOPE_UNSPECIFIED =
      InboundA2aScope._(
          0, _omitEnumNames ? '' : 'INBOUND_A2A_SCOPE_UNSPECIFIED');
  static const InboundA2aScope INBOUND_A2A_SCOPE_CARD_READ =
      InboundA2aScope._(1, _omitEnumNames ? '' : 'INBOUND_A2A_SCOPE_CARD_READ');
  static const InboundA2aScope INBOUND_A2A_SCOPE_TASKS_SUBMIT =
      InboundA2aScope._(
          2, _omitEnumNames ? '' : 'INBOUND_A2A_SCOPE_TASKS_SUBMIT');
  static const InboundA2aScope INBOUND_A2A_SCOPE_TASKS_READ = InboundA2aScope._(
      3, _omitEnumNames ? '' : 'INBOUND_A2A_SCOPE_TASKS_READ');
  static const InboundA2aScope INBOUND_A2A_SCOPE_TASKS_CANCEL =
      InboundA2aScope._(
          4, _omitEnumNames ? '' : 'INBOUND_A2A_SCOPE_TASKS_CANCEL');

  static const $core.List<InboundA2aScope> values = <InboundA2aScope>[
    INBOUND_A2A_SCOPE_UNSPECIFIED,
    INBOUND_A2A_SCOPE_CARD_READ,
    INBOUND_A2A_SCOPE_TASKS_SUBMIT,
    INBOUND_A2A_SCOPE_TASKS_READ,
    INBOUND_A2A_SCOPE_TASKS_CANCEL,
  ];

  static final $core.List<InboundA2aScope?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static InboundA2aScope? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const InboundA2aScope._(super.value, super.name);
}

class InboundA2aPeerStatus extends $pb.ProtobufEnum {
  static const InboundA2aPeerStatus INBOUND_A2A_PEER_STATUS_UNSPECIFIED =
      InboundA2aPeerStatus._(
          0, _omitEnumNames ? '' : 'INBOUND_A2A_PEER_STATUS_UNSPECIFIED');
  static const InboundA2aPeerStatus INBOUND_A2A_PEER_STATUS_ACTIVE =
      InboundA2aPeerStatus._(
          1, _omitEnumNames ? '' : 'INBOUND_A2A_PEER_STATUS_ACTIVE');
  static const InboundA2aPeerStatus INBOUND_A2A_PEER_STATUS_REVOKED =
      InboundA2aPeerStatus._(
          2, _omitEnumNames ? '' : 'INBOUND_A2A_PEER_STATUS_REVOKED');

  static const $core.List<InboundA2aPeerStatus> values = <InboundA2aPeerStatus>[
    INBOUND_A2A_PEER_STATUS_UNSPECIFIED,
    INBOUND_A2A_PEER_STATUS_ACTIVE,
    INBOUND_A2A_PEER_STATUS_REVOKED,
  ];

  static final $core.List<InboundA2aPeerStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static InboundA2aPeerStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const InboundA2aPeerStatus._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
