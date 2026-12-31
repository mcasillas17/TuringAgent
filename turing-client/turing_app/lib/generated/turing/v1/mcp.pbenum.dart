// This is a generated file - do not edit.
//
// Generated from turing/v1/mcp.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

class McpServerTier extends $pb.ProtobufEnum {
  static const McpServerTier MCP_SERVER_TIER_UNSPECIFIED =
      McpServerTier._(0, _omitEnumNames ? '' : 'MCP_SERVER_TIER_UNSPECIFIED');
  static const McpServerTier MCP_SERVER_TIER_BUNDLED =
      McpServerTier._(1, _omitEnumNames ? '' : 'MCP_SERVER_TIER_BUNDLED');
  static const McpServerTier MCP_SERVER_TIER_LOCAL_CONTAINER = McpServerTier._(
      2, _omitEnumNames ? '' : 'MCP_SERVER_TIER_LOCAL_CONTAINER');
  static const McpServerTier MCP_SERVER_TIER_REMOTE_URL =
      McpServerTier._(3, _omitEnumNames ? '' : 'MCP_SERVER_TIER_REMOTE_URL');

  static const $core.List<McpServerTier> values = <McpServerTier>[
    MCP_SERVER_TIER_UNSPECIFIED,
    MCP_SERVER_TIER_BUNDLED,
    MCP_SERVER_TIER_LOCAL_CONTAINER,
    MCP_SERVER_TIER_REMOTE_URL,
  ];

  static final $core.List<McpServerTier?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static McpServerTier? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const McpServerTier._(super.value, super.name);
}

class McpServerLiveness extends $pb.ProtobufEnum {
  static const McpServerLiveness MCP_SERVER_LIVENESS_UNSPECIFIED =
      McpServerLiveness._(
          0, _omitEnumNames ? '' : 'MCP_SERVER_LIVENESS_UNSPECIFIED');
  static const McpServerLiveness MCP_SERVER_LIVENESS_UNKNOWN =
      McpServerLiveness._(
          1, _omitEnumNames ? '' : 'MCP_SERVER_LIVENESS_UNKNOWN');
  static const McpServerLiveness MCP_SERVER_LIVENESS_UP =
      McpServerLiveness._(2, _omitEnumNames ? '' : 'MCP_SERVER_LIVENESS_UP');
  static const McpServerLiveness MCP_SERVER_LIVENESS_DOWN =
      McpServerLiveness._(3, _omitEnumNames ? '' : 'MCP_SERVER_LIVENESS_DOWN');

  static const $core.List<McpServerLiveness> values = <McpServerLiveness>[
    MCP_SERVER_LIVENESS_UNSPECIFIED,
    MCP_SERVER_LIVENESS_UNKNOWN,
    MCP_SERVER_LIVENESS_UP,
    MCP_SERVER_LIVENESS_DOWN,
  ];

  static final $core.List<McpServerLiveness?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static McpServerLiveness? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const McpServerLiveness._(super.value, super.name);
}

class McpOAuthGrantType extends $pb.ProtobufEnum {
  static const McpOAuthGrantType MCP_OAUTH_GRANT_TYPE_UNSPECIFIED =
      McpOAuthGrantType._(
          0, _omitEnumNames ? '' : 'MCP_OAUTH_GRANT_TYPE_UNSPECIFIED');
  static const McpOAuthGrantType MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS =
      McpOAuthGrantType._(
          1, _omitEnumNames ? '' : 'MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS');
  static const McpOAuthGrantType MCP_OAUTH_GRANT_TYPE_REFRESH_TOKEN =
      McpOAuthGrantType._(
          2, _omitEnumNames ? '' : 'MCP_OAUTH_GRANT_TYPE_REFRESH_TOKEN');

  static const $core.List<McpOAuthGrantType> values = <McpOAuthGrantType>[
    MCP_OAUTH_GRANT_TYPE_UNSPECIFIED,
    MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS,
    MCP_OAUTH_GRANT_TYPE_REFRESH_TOKEN,
  ];

  static final $core.List<McpOAuthGrantType?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static McpOAuthGrantType? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const McpOAuthGrantType._(super.value, super.name);
}

class McpRemoteOperationState extends $pb.ProtobufEnum {
  static const McpRemoteOperationState MCP_REMOTE_OPERATION_STATE_UNSPECIFIED =
      McpRemoteOperationState._(
          0, _omitEnumNames ? '' : 'MCP_REMOTE_OPERATION_STATE_UNSPECIFIED');
  static const McpRemoteOperationState MCP_REMOTE_OPERATION_STATE_PENDING =
      McpRemoteOperationState._(
          1, _omitEnumNames ? '' : 'MCP_REMOTE_OPERATION_STATE_PENDING');
  static const McpRemoteOperationState MCP_REMOTE_OPERATION_STATE_WORKING =
      McpRemoteOperationState._(
          2, _omitEnumNames ? '' : 'MCP_REMOTE_OPERATION_STATE_WORKING');
  static const McpRemoteOperationState
      MCP_REMOTE_OPERATION_STATE_CANCEL_REQUESTED = McpRemoteOperationState._(3,
          _omitEnumNames ? '' : 'MCP_REMOTE_OPERATION_STATE_CANCEL_REQUESTED');
  static const McpRemoteOperationState MCP_REMOTE_OPERATION_STATE_COMPLETED =
      McpRemoteOperationState._(
          4, _omitEnumNames ? '' : 'MCP_REMOTE_OPERATION_STATE_COMPLETED');
  static const McpRemoteOperationState MCP_REMOTE_OPERATION_STATE_FAILED =
      McpRemoteOperationState._(
          5, _omitEnumNames ? '' : 'MCP_REMOTE_OPERATION_STATE_FAILED');
  static const McpRemoteOperationState MCP_REMOTE_OPERATION_STATE_CANCELLED =
      McpRemoteOperationState._(
          6, _omitEnumNames ? '' : 'MCP_REMOTE_OPERATION_STATE_CANCELLED');
  static const McpRemoteOperationState
      MCP_REMOTE_OPERATION_STATE_UNKNOWN_OUTCOME = McpRemoteOperationState._(7,
          _omitEnumNames ? '' : 'MCP_REMOTE_OPERATION_STATE_UNKNOWN_OUTCOME');
  static const McpRemoteOperationState
      MCP_REMOTE_OPERATION_STATE_WAITING_INPUT = McpRemoteOperationState._(
          8, _omitEnumNames ? '' : 'MCP_REMOTE_OPERATION_STATE_WAITING_INPUT');

  static const $core.List<McpRemoteOperationState> values =
      <McpRemoteOperationState>[
    MCP_REMOTE_OPERATION_STATE_UNSPECIFIED,
    MCP_REMOTE_OPERATION_STATE_PENDING,
    MCP_REMOTE_OPERATION_STATE_WORKING,
    MCP_REMOTE_OPERATION_STATE_CANCEL_REQUESTED,
    MCP_REMOTE_OPERATION_STATE_COMPLETED,
    MCP_REMOTE_OPERATION_STATE_FAILED,
    MCP_REMOTE_OPERATION_STATE_CANCELLED,
    MCP_REMOTE_OPERATION_STATE_UNKNOWN_OUTCOME,
    MCP_REMOTE_OPERATION_STATE_WAITING_INPUT,
  ];

  static final $core.List<McpRemoteOperationState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 8);
  static McpRemoteOperationState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const McpRemoteOperationState._(super.value, super.name);
}

class McpRemoteOperationCancelState extends $pb.ProtobufEnum {
  static const McpRemoteOperationCancelState
      MCP_REMOTE_OPERATION_CANCEL_STATE_UNSPECIFIED =
      McpRemoteOperationCancelState._(
          0,
          _omitEnumNames
              ? ''
              : 'MCP_REMOTE_OPERATION_CANCEL_STATE_UNSPECIFIED');
  static const McpRemoteOperationCancelState
      MCP_REMOTE_OPERATION_CANCEL_STATE_NONE = McpRemoteOperationCancelState._(
          1, _omitEnumNames ? '' : 'MCP_REMOTE_OPERATION_CANCEL_STATE_NONE');
  static const McpRemoteOperationCancelState
      MCP_REMOTE_OPERATION_CANCEL_STATE_REQUESTED =
      McpRemoteOperationCancelState._(2,
          _omitEnumNames ? '' : 'MCP_REMOTE_OPERATION_CANCEL_STATE_REQUESTED');
  static const McpRemoteOperationCancelState
      MCP_REMOTE_OPERATION_CANCEL_STATE_ACKNOWLEDGED =
      McpRemoteOperationCancelState._(
          3,
          _omitEnumNames
              ? ''
              : 'MCP_REMOTE_OPERATION_CANCEL_STATE_ACKNOWLEDGED');
  static const McpRemoteOperationCancelState
      MCP_REMOTE_OPERATION_CANCEL_STATE_CONFIRMED =
      McpRemoteOperationCancelState._(4,
          _omitEnumNames ? '' : 'MCP_REMOTE_OPERATION_CANCEL_STATE_CONFIRMED');
  static const McpRemoteOperationCancelState
      MCP_REMOTE_OPERATION_CANCEL_STATE_UNCERTAIN =
      McpRemoteOperationCancelState._(5,
          _omitEnumNames ? '' : 'MCP_REMOTE_OPERATION_CANCEL_STATE_UNCERTAIN');
  static const McpRemoteOperationCancelState
      MCP_REMOTE_OPERATION_CANCEL_STATE_REVOKED =
      McpRemoteOperationCancelState._(
          6, _omitEnumNames ? '' : 'MCP_REMOTE_OPERATION_CANCEL_STATE_REVOKED');

  static const $core.List<McpRemoteOperationCancelState> values =
      <McpRemoteOperationCancelState>[
    MCP_REMOTE_OPERATION_CANCEL_STATE_UNSPECIFIED,
    MCP_REMOTE_OPERATION_CANCEL_STATE_NONE,
    MCP_REMOTE_OPERATION_CANCEL_STATE_REQUESTED,
    MCP_REMOTE_OPERATION_CANCEL_STATE_ACKNOWLEDGED,
    MCP_REMOTE_OPERATION_CANCEL_STATE_CONFIRMED,
    MCP_REMOTE_OPERATION_CANCEL_STATE_UNCERTAIN,
    MCP_REMOTE_OPERATION_CANCEL_STATE_REVOKED,
  ];

  static final $core.List<McpRemoteOperationCancelState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 6);
  static McpRemoteOperationCancelState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const McpRemoteOperationCancelState._(super.value, super.name);
}

class McpElicitationStatus extends $pb.ProtobufEnum {
  static const McpElicitationStatus MCP_ELICITATION_STATUS_UNSPECIFIED =
      McpElicitationStatus._(
          0, _omitEnumNames ? '' : 'MCP_ELICITATION_STATUS_UNSPECIFIED');
  static const McpElicitationStatus MCP_ELICITATION_STATUS_PENDING =
      McpElicitationStatus._(
          1, _omitEnumNames ? '' : 'MCP_ELICITATION_STATUS_PENDING');
  static const McpElicitationStatus MCP_ELICITATION_STATUS_SUBMITTED =
      McpElicitationStatus._(
          2, _omitEnumNames ? '' : 'MCP_ELICITATION_STATUS_SUBMITTED');
  static const McpElicitationStatus MCP_ELICITATION_STATUS_DECLINED =
      McpElicitationStatus._(
          3, _omitEnumNames ? '' : 'MCP_ELICITATION_STATUS_DECLINED');
  static const McpElicitationStatus MCP_ELICITATION_STATUS_CANCELLED =
      McpElicitationStatus._(
          4, _omitEnumNames ? '' : 'MCP_ELICITATION_STATUS_CANCELLED');
  static const McpElicitationStatus MCP_ELICITATION_STATUS_EXPIRED =
      McpElicitationStatus._(
          5, _omitEnumNames ? '' : 'MCP_ELICITATION_STATUS_EXPIRED');
  static const McpElicitationStatus MCP_ELICITATION_STATUS_FAILED =
      McpElicitationStatus._(
          6, _omitEnumNames ? '' : 'MCP_ELICITATION_STATUS_FAILED');

  static const $core.List<McpElicitationStatus> values = <McpElicitationStatus>[
    MCP_ELICITATION_STATUS_UNSPECIFIED,
    MCP_ELICITATION_STATUS_PENDING,
    MCP_ELICITATION_STATUS_SUBMITTED,
    MCP_ELICITATION_STATUS_DECLINED,
    MCP_ELICITATION_STATUS_CANCELLED,
    MCP_ELICITATION_STATUS_EXPIRED,
    MCP_ELICITATION_STATUS_FAILED,
  ];

  static final $core.List<McpElicitationStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 6);
  static McpElicitationStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const McpElicitationStatus._(super.value, super.name);
}

class McpElicitationFieldType extends $pb.ProtobufEnum {
  static const McpElicitationFieldType MCP_ELICITATION_FIELD_TYPE_UNSPECIFIED =
      McpElicitationFieldType._(
          0, _omitEnumNames ? '' : 'MCP_ELICITATION_FIELD_TYPE_UNSPECIFIED');
  static const McpElicitationFieldType MCP_ELICITATION_FIELD_TYPE_STRING =
      McpElicitationFieldType._(
          1, _omitEnumNames ? '' : 'MCP_ELICITATION_FIELD_TYPE_STRING');
  static const McpElicitationFieldType MCP_ELICITATION_FIELD_TYPE_NUMBER =
      McpElicitationFieldType._(
          2, _omitEnumNames ? '' : 'MCP_ELICITATION_FIELD_TYPE_NUMBER');
  static const McpElicitationFieldType MCP_ELICITATION_FIELD_TYPE_INTEGER =
      McpElicitationFieldType._(
          3, _omitEnumNames ? '' : 'MCP_ELICITATION_FIELD_TYPE_INTEGER');
  static const McpElicitationFieldType MCP_ELICITATION_FIELD_TYPE_BOOLEAN =
      McpElicitationFieldType._(
          4, _omitEnumNames ? '' : 'MCP_ELICITATION_FIELD_TYPE_BOOLEAN');
  static const McpElicitationFieldType MCP_ELICITATION_FIELD_TYPE_ENUM =
      McpElicitationFieldType._(
          5, _omitEnumNames ? '' : 'MCP_ELICITATION_FIELD_TYPE_ENUM');
  static const McpElicitationFieldType MCP_ELICITATION_FIELD_TYPE_MULTI_ENUM =
      McpElicitationFieldType._(
          6, _omitEnumNames ? '' : 'MCP_ELICITATION_FIELD_TYPE_MULTI_ENUM');

  static const $core.List<McpElicitationFieldType> values =
      <McpElicitationFieldType>[
    MCP_ELICITATION_FIELD_TYPE_UNSPECIFIED,
    MCP_ELICITATION_FIELD_TYPE_STRING,
    MCP_ELICITATION_FIELD_TYPE_NUMBER,
    MCP_ELICITATION_FIELD_TYPE_INTEGER,
    MCP_ELICITATION_FIELD_TYPE_BOOLEAN,
    MCP_ELICITATION_FIELD_TYPE_ENUM,
    MCP_ELICITATION_FIELD_TYPE_MULTI_ENUM,
  ];

  static final $core.List<McpElicitationFieldType?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 6);
  static McpElicitationFieldType? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const McpElicitationFieldType._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
