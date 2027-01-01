// This is a generated file - do not edit.
//
// Generated from turing/v1/channels.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// Supported direct-message channel platforms (CHN-000, CHN-SL-001, CHN-TG-001,
/// CHN-WA-001, CHN-TEAMS-001).
class ChannelPlatform extends $pb.ProtobufEnum {
  static const ChannelPlatform CHANNEL_PLATFORM_UNSPECIFIED = ChannelPlatform._(
      0, _omitEnumNames ? '' : 'CHANNEL_PLATFORM_UNSPECIFIED');
  static const ChannelPlatform CHANNEL_PLATFORM_SLACK =
      ChannelPlatform._(1, _omitEnumNames ? '' : 'CHANNEL_PLATFORM_SLACK');
  static const ChannelPlatform CHANNEL_PLATFORM_TELEGRAM =
      ChannelPlatform._(2, _omitEnumNames ? '' : 'CHANNEL_PLATFORM_TELEGRAM');
  static const ChannelPlatform CHANNEL_PLATFORM_WHATSAPP =
      ChannelPlatform._(3, _omitEnumNames ? '' : 'CHANNEL_PLATFORM_WHATSAPP');
  static const ChannelPlatform CHANNEL_PLATFORM_TEAMS =
      ChannelPlatform._(4, _omitEnumNames ? '' : 'CHANNEL_PLATFORM_TEAMS');

  static const $core.List<ChannelPlatform> values = <ChannelPlatform>[
    CHANNEL_PLATFORM_UNSPECIFIED,
    CHANNEL_PLATFORM_SLACK,
    CHANNEL_PLATFORM_TELEGRAM,
    CHANNEL_PLATFORM_WHATSAPP,
    CHANNEL_PLATFORM_TEAMS,
  ];

  static final $core.List<ChannelPlatform?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static ChannelPlatform? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ChannelPlatform._(super.value, super.name);
}

class ChannelBindingStatus extends $pb.ProtobufEnum {
  static const ChannelBindingStatus CHANNEL_BINDING_STATUS_UNSPECIFIED =
      ChannelBindingStatus._(
          0, _omitEnumNames ? '' : 'CHANNEL_BINDING_STATUS_UNSPECIFIED');
  static const ChannelBindingStatus CHANNEL_BINDING_STATUS_ACTIVE =
      ChannelBindingStatus._(
          1, _omitEnumNames ? '' : 'CHANNEL_BINDING_STATUS_ACTIVE');
  static const ChannelBindingStatus CHANNEL_BINDING_STATUS_REVOKED =
      ChannelBindingStatus._(
          2, _omitEnumNames ? '' : 'CHANNEL_BINDING_STATUS_REVOKED');

  static const $core.List<ChannelBindingStatus> values = <ChannelBindingStatus>[
    CHANNEL_BINDING_STATUS_UNSPECIFIED,
    CHANNEL_BINDING_STATUS_ACTIVE,
    CHANNEL_BINDING_STATUS_REVOKED,
  ];

  static final $core.List<ChannelBindingStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static ChannelBindingStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ChannelBindingStatus._(super.value, super.name);
}

/// Closed, host-owned set of outbound notification reasons (CHN-000, F14).
/// Progress, started, retrying, queued, and model-invented reasons are never
/// representable here.
class ChannelDeliveryReason extends $pb.ProtobufEnum {
  static const ChannelDeliveryReason CHANNEL_DELIVERY_REASON_UNSPECIFIED =
      ChannelDeliveryReason._(
          0, _omitEnumNames ? '' : 'CHANNEL_DELIVERY_REASON_UNSPECIFIED');
  static const ChannelDeliveryReason CHANNEL_DELIVERY_REASON_TURN_REPLY =
      ChannelDeliveryReason._(
          1, _omitEnumNames ? '' : 'CHANNEL_DELIVERY_REASON_TURN_REPLY');
  static const ChannelDeliveryReason CHANNEL_DELIVERY_REASON_USABLE_RESULT =
      ChannelDeliveryReason._(
          2, _omitEnumNames ? '' : 'CHANNEL_DELIVERY_REASON_USABLE_RESULT');
  static const ChannelDeliveryReason
      CHANNEL_DELIVERY_REASON_ACTIONABLE_OBLIGATION = ChannelDeliveryReason._(
          3,
          _omitEnumNames
              ? ''
              : 'CHANNEL_DELIVERY_REASON_ACTIONABLE_OBLIGATION');
  static const ChannelDeliveryReason CHANNEL_DELIVERY_REASON_DUE_REMINDER =
      ChannelDeliveryReason._(
          4, _omitEnumNames ? '' : 'CHANNEL_DELIVERY_REASON_DUE_REMINDER');
  static const ChannelDeliveryReason CHANNEL_DELIVERY_REASON_REQUESTED_STATUS =
      ChannelDeliveryReason._(
          5, _omitEnumNames ? '' : 'CHANNEL_DELIVERY_REASON_REQUESTED_STATUS');

  static const $core.List<ChannelDeliveryReason> values =
      <ChannelDeliveryReason>[
    CHANNEL_DELIVERY_REASON_UNSPECIFIED,
    CHANNEL_DELIVERY_REASON_TURN_REPLY,
    CHANNEL_DELIVERY_REASON_USABLE_RESULT,
    CHANNEL_DELIVERY_REASON_ACTIONABLE_OBLIGATION,
    CHANNEL_DELIVERY_REASON_DUE_REMINDER,
    CHANNEL_DELIVERY_REASON_REQUESTED_STATUS,
  ];

  static final $core.List<ChannelDeliveryReason?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static ChannelDeliveryReason? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ChannelDeliveryReason._(super.value, super.name);
}

/// Distinct delivery-ledger states (CHN-002, F21). Queued is never reported as
/// delivered, and uncertain is never silently replayed.
class ChannelDeliveryStatus extends $pb.ProtobufEnum {
  static const ChannelDeliveryStatus CHANNEL_DELIVERY_STATUS_UNSPECIFIED =
      ChannelDeliveryStatus._(
          0, _omitEnumNames ? '' : 'CHANNEL_DELIVERY_STATUS_UNSPECIFIED');
  static const ChannelDeliveryStatus CHANNEL_DELIVERY_STATUS_QUEUED =
      ChannelDeliveryStatus._(
          1, _omitEnumNames ? '' : 'CHANNEL_DELIVERY_STATUS_QUEUED');
  static const ChannelDeliveryStatus CHANNEL_DELIVERY_STATUS_IN_FLIGHT =
      ChannelDeliveryStatus._(
          2, _omitEnumNames ? '' : 'CHANNEL_DELIVERY_STATUS_IN_FLIGHT');
  static const ChannelDeliveryStatus CHANNEL_DELIVERY_STATUS_SENT =
      ChannelDeliveryStatus._(
          3, _omitEnumNames ? '' : 'CHANNEL_DELIVERY_STATUS_SENT');
  static const ChannelDeliveryStatus CHANNEL_DELIVERY_STATUS_DEFERRED =
      ChannelDeliveryStatus._(
          4, _omitEnumNames ? '' : 'CHANNEL_DELIVERY_STATUS_DEFERRED');
  static const ChannelDeliveryStatus CHANNEL_DELIVERY_STATUS_DROPPED =
      ChannelDeliveryStatus._(
          5, _omitEnumNames ? '' : 'CHANNEL_DELIVERY_STATUS_DROPPED');
  static const ChannelDeliveryStatus CHANNEL_DELIVERY_STATUS_GONE =
      ChannelDeliveryStatus._(
          6, _omitEnumNames ? '' : 'CHANNEL_DELIVERY_STATUS_GONE');
  static const ChannelDeliveryStatus CHANNEL_DELIVERY_STATUS_UNCERTAIN =
      ChannelDeliveryStatus._(
          7, _omitEnumNames ? '' : 'CHANNEL_DELIVERY_STATUS_UNCERTAIN');
  static const ChannelDeliveryStatus CHANNEL_DELIVERY_STATUS_EXPIRED =
      ChannelDeliveryStatus._(
          8, _omitEnumNames ? '' : 'CHANNEL_DELIVERY_STATUS_EXPIRED');

  static const $core.List<ChannelDeliveryStatus> values =
      <ChannelDeliveryStatus>[
    CHANNEL_DELIVERY_STATUS_UNSPECIFIED,
    CHANNEL_DELIVERY_STATUS_QUEUED,
    CHANNEL_DELIVERY_STATUS_IN_FLIGHT,
    CHANNEL_DELIVERY_STATUS_SENT,
    CHANNEL_DELIVERY_STATUS_DEFERRED,
    CHANNEL_DELIVERY_STATUS_DROPPED,
    CHANNEL_DELIVERY_STATUS_GONE,
    CHANNEL_DELIVERY_STATUS_UNCERTAIN,
    CHANNEL_DELIVERY_STATUS_EXPIRED,
  ];

  static final $core.List<ChannelDeliveryStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 8);
  static ChannelDeliveryStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ChannelDeliveryStatus._(super.value, super.name);
}

/// Typed attempt outcomes reported by the channel-gateway identity.
class ChannelDeliveryOutcomeKind extends $pb.ProtobufEnum {
  static const ChannelDeliveryOutcomeKind
      CHANNEL_DELIVERY_OUTCOME_KIND_UNSPECIFIED = ChannelDeliveryOutcomeKind._(
          0, _omitEnumNames ? '' : 'CHANNEL_DELIVERY_OUTCOME_KIND_UNSPECIFIED');
  static const ChannelDeliveryOutcomeKind CHANNEL_DELIVERY_OUTCOME_KIND_SENT =
      ChannelDeliveryOutcomeKind._(
          1, _omitEnumNames ? '' : 'CHANNEL_DELIVERY_OUTCOME_KIND_SENT');
  static const ChannelDeliveryOutcomeKind
      CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED = ChannelDeliveryOutcomeKind._(
          2, _omitEnumNames ? '' : 'CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED');
  static const ChannelDeliveryOutcomeKind
      CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE =
      ChannelDeliveryOutcomeKind._(
          3,
          _omitEnumNames
              ? ''
              : 'CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE');
  static const ChannelDeliveryOutcomeKind
      CHANNEL_DELIVERY_OUTCOME_KIND_PLATFORM_GONE =
      ChannelDeliveryOutcomeKind._(4,
          _omitEnumNames ? '' : 'CHANNEL_DELIVERY_OUTCOME_KIND_PLATFORM_GONE');
  static const ChannelDeliveryOutcomeKind
      CHANNEL_DELIVERY_OUTCOME_KIND_UNCERTAIN = ChannelDeliveryOutcomeKind._(
          5, _omitEnumNames ? '' : 'CHANNEL_DELIVERY_OUTCOME_KIND_UNCERTAIN');

  static const $core.List<ChannelDeliveryOutcomeKind> values =
      <ChannelDeliveryOutcomeKind>[
    CHANNEL_DELIVERY_OUTCOME_KIND_UNSPECIFIED,
    CHANNEL_DELIVERY_OUTCOME_KIND_SENT,
    CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED,
    CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE,
    CHANNEL_DELIVERY_OUTCOME_KIND_PLATFORM_GONE,
    CHANNEL_DELIVERY_OUTCOME_KIND_UNCERTAIN,
  ];

  static final $core.List<ChannelDeliveryOutcomeKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static ChannelDeliveryOutcomeKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ChannelDeliveryOutcomeKind._(super.value, super.name);
}

class ChannelInboundStatus extends $pb.ProtobufEnum {
  static const ChannelInboundStatus CHANNEL_INBOUND_STATUS_UNSPECIFIED =
      ChannelInboundStatus._(
          0, _omitEnumNames ? '' : 'CHANNEL_INBOUND_STATUS_UNSPECIFIED');
  static const ChannelInboundStatus CHANNEL_INBOUND_STATUS_ENQUEUED =
      ChannelInboundStatus._(
          1, _omitEnumNames ? '' : 'CHANNEL_INBOUND_STATUS_ENQUEUED');
  static const ChannelInboundStatus CHANNEL_INBOUND_STATUS_DUPLICATE =
      ChannelInboundStatus._(
          2, _omitEnumNames ? '' : 'CHANNEL_INBOUND_STATUS_DUPLICATE');
  static const ChannelInboundStatus CHANNEL_INBOUND_STATUS_REJECTED =
      ChannelInboundStatus._(
          3, _omitEnumNames ? '' : 'CHANNEL_INBOUND_STATUS_REJECTED');

  static const $core.List<ChannelInboundStatus> values = <ChannelInboundStatus>[
    CHANNEL_INBOUND_STATUS_UNSPECIFIED,
    CHANNEL_INBOUND_STATUS_ENQUEUED,
    CHANNEL_INBOUND_STATUS_DUPLICATE,
    CHANNEL_INBOUND_STATUS_REJECTED,
  ];

  static final $core.List<ChannelInboundStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static ChannelInboundStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ChannelInboundStatus._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
