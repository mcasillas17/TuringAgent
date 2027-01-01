// This is a generated file - do not edit.
//
// Generated from turing/v1/inbound_mcp.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// Explicit closed-vocabulary capabilities granted to an external inbound MCP
/// client. No client receives any scope by default.
class InboundMcpScope extends $pb.ProtobufEnum {
  static const InboundMcpScope INBOUND_MCP_SCOPE_UNSPECIFIED =
      InboundMcpScope._(
          0, _omitEnumNames ? '' : 'INBOUND_MCP_SCOPE_UNSPECIFIED');
  static const InboundMcpScope INBOUND_MCP_SCOPE_MEMORY_READ =
      InboundMcpScope._(
          1, _omitEnumNames ? '' : 'INBOUND_MCP_SCOPE_MEMORY_READ');
  static const InboundMcpScope INBOUND_MCP_SCOPE_MEMORY_PROPOSE =
      InboundMcpScope._(
          2, _omitEnumNames ? '' : 'INBOUND_MCP_SCOPE_MEMORY_PROPOSE');
  static const InboundMcpScope INBOUND_MCP_SCOPE_TASKS_SUBMIT =
      InboundMcpScope._(
          3, _omitEnumNames ? '' : 'INBOUND_MCP_SCOPE_TASKS_SUBMIT');
  static const InboundMcpScope INBOUND_MCP_SCOPE_TASKS_READ = InboundMcpScope._(
      4, _omitEnumNames ? '' : 'INBOUND_MCP_SCOPE_TASKS_READ');
  static const InboundMcpScope INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE =
      InboundMcpScope._(
          5, _omitEnumNames ? '' : 'INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE');
  static const InboundMcpScope INBOUND_MCP_SCOPE_TEAM_READ =
      InboundMcpScope._(6, _omitEnumNames ? '' : 'INBOUND_MCP_SCOPE_TEAM_READ');
  static const InboundMcpScope INBOUND_MCP_SCOPE_TEAM_DELEGATE =
      InboundMcpScope._(
          7, _omitEnumNames ? '' : 'INBOUND_MCP_SCOPE_TEAM_DELEGATE');
  static const InboundMcpScope INBOUND_MCP_SCOPE_MEMORY_TRACES_READ =
      InboundMcpScope._(
          8, _omitEnumNames ? '' : 'INBOUND_MCP_SCOPE_MEMORY_TRACES_READ');

  static const $core.List<InboundMcpScope> values = <InboundMcpScope>[
    INBOUND_MCP_SCOPE_UNSPECIFIED,
    INBOUND_MCP_SCOPE_MEMORY_READ,
    INBOUND_MCP_SCOPE_MEMORY_PROPOSE,
    INBOUND_MCP_SCOPE_TASKS_SUBMIT,
    INBOUND_MCP_SCOPE_TASKS_READ,
    INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
    INBOUND_MCP_SCOPE_TEAM_READ,
    INBOUND_MCP_SCOPE_TEAM_DELEGATE,
    INBOUND_MCP_SCOPE_MEMORY_TRACES_READ,
  ];

  static final $core.List<InboundMcpScope?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 8);
  static InboundMcpScope? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const InboundMcpScope._(super.value, super.name);
}

class InboundMcpClientStatus extends $pb.ProtobufEnum {
  static const InboundMcpClientStatus INBOUND_MCP_CLIENT_STATUS_UNSPECIFIED =
      InboundMcpClientStatus._(
          0, _omitEnumNames ? '' : 'INBOUND_MCP_CLIENT_STATUS_UNSPECIFIED');
  static const InboundMcpClientStatus INBOUND_MCP_CLIENT_STATUS_ACTIVE =
      InboundMcpClientStatus._(
          1, _omitEnumNames ? '' : 'INBOUND_MCP_CLIENT_STATUS_ACTIVE');
  static const InboundMcpClientStatus INBOUND_MCP_CLIENT_STATUS_REVOKED =
      InboundMcpClientStatus._(
          2, _omitEnumNames ? '' : 'INBOUND_MCP_CLIENT_STATUS_REVOKED');

  static const $core.List<InboundMcpClientStatus> values =
      <InboundMcpClientStatus>[
    INBOUND_MCP_CLIENT_STATUS_UNSPECIFIED,
    INBOUND_MCP_CLIENT_STATUS_ACTIVE,
    INBOUND_MCP_CLIENT_STATUS_REVOKED,
  ];

  static final $core.List<InboundMcpClientStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static InboundMcpClientStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const InboundMcpClientStatus._(super.value, super.name);
}

class InboundMcpSubscriptionStatus extends $pb.ProtobufEnum {
  static const InboundMcpSubscriptionStatus
      INBOUND_MCP_SUBSCRIPTION_STATUS_UNSPECIFIED =
      InboundMcpSubscriptionStatus._(0,
          _omitEnumNames ? '' : 'INBOUND_MCP_SUBSCRIPTION_STATUS_UNSPECIFIED');
  static const InboundMcpSubscriptionStatus
      INBOUND_MCP_SUBSCRIPTION_STATUS_ACTIVE = InboundMcpSubscriptionStatus._(
          1, _omitEnumNames ? '' : 'INBOUND_MCP_SUBSCRIPTION_STATUS_ACTIVE');
  static const InboundMcpSubscriptionStatus
      INBOUND_MCP_SUBSCRIPTION_STATUS_REVOKED = InboundMcpSubscriptionStatus._(
          2, _omitEnumNames ? '' : 'INBOUND_MCP_SUBSCRIPTION_STATUS_REVOKED');

  static const $core.List<InboundMcpSubscriptionStatus> values =
      <InboundMcpSubscriptionStatus>[
    INBOUND_MCP_SUBSCRIPTION_STATUS_UNSPECIFIED,
    INBOUND_MCP_SUBSCRIPTION_STATUS_ACTIVE,
    INBOUND_MCP_SUBSCRIPTION_STATUS_REVOKED,
  ];

  static final $core.List<InboundMcpSubscriptionStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static InboundMcpSubscriptionStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const InboundMcpSubscriptionStatus._(super.value, super.name);
}

class InboundMcpAuthMode extends $pb.ProtobufEnum {
  static const InboundMcpAuthMode INBOUND_MCP_AUTH_MODE_UNSPECIFIED =
      InboundMcpAuthMode._(
          0, _omitEnumNames ? '' : 'INBOUND_MCP_AUTH_MODE_UNSPECIFIED');
  static const InboundMcpAuthMode INBOUND_MCP_AUTH_MODE_BEARER =
      InboundMcpAuthMode._(
          1, _omitEnumNames ? '' : 'INBOUND_MCP_AUTH_MODE_BEARER');
  static const InboundMcpAuthMode INBOUND_MCP_AUTH_MODE_OAUTH_PUBLIC =
      InboundMcpAuthMode._(
          2, _omitEnumNames ? '' : 'INBOUND_MCP_AUTH_MODE_OAUTH_PUBLIC');
  static const InboundMcpAuthMode INBOUND_MCP_AUTH_MODE_OAUTH_CONFIDENTIAL =
      InboundMcpAuthMode._(
          3, _omitEnumNames ? '' : 'INBOUND_MCP_AUTH_MODE_OAUTH_CONFIDENTIAL');

  static const $core.List<InboundMcpAuthMode> values = <InboundMcpAuthMode>[
    INBOUND_MCP_AUTH_MODE_UNSPECIFIED,
    INBOUND_MCP_AUTH_MODE_BEARER,
    INBOUND_MCP_AUTH_MODE_OAUTH_PUBLIC,
    INBOUND_MCP_AUTH_MODE_OAUTH_CONFIDENTIAL,
  ];

  static final $core.List<InboundMcpAuthMode?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static InboundMcpAuthMode? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const InboundMcpAuthMode._(super.value, super.name);
}

class InboundMcpOAuthRequestStatus extends $pb.ProtobufEnum {
  static const InboundMcpOAuthRequestStatus
      INBOUND_MCP_OAUTH_REQUEST_STATUS_UNSPECIFIED =
      InboundMcpOAuthRequestStatus._(0,
          _omitEnumNames ? '' : 'INBOUND_MCP_OAUTH_REQUEST_STATUS_UNSPECIFIED');
  static const InboundMcpOAuthRequestStatus
      INBOUND_MCP_OAUTH_REQUEST_STATUS_PENDING = InboundMcpOAuthRequestStatus._(
          1, _omitEnumNames ? '' : 'INBOUND_MCP_OAUTH_REQUEST_STATUS_PENDING');
  static const InboundMcpOAuthRequestStatus
      INBOUND_MCP_OAUTH_REQUEST_STATUS_APPROVED =
      InboundMcpOAuthRequestStatus._(
          2, _omitEnumNames ? '' : 'INBOUND_MCP_OAUTH_REQUEST_STATUS_APPROVED');
  static const InboundMcpOAuthRequestStatus
      INBOUND_MCP_OAUTH_REQUEST_STATUS_DENIED = InboundMcpOAuthRequestStatus._(
          3, _omitEnumNames ? '' : 'INBOUND_MCP_OAUTH_REQUEST_STATUS_DENIED');
  static const InboundMcpOAuthRequestStatus
      INBOUND_MCP_OAUTH_REQUEST_STATUS_EXPIRED = InboundMcpOAuthRequestStatus._(
          4, _omitEnumNames ? '' : 'INBOUND_MCP_OAUTH_REQUEST_STATUS_EXPIRED');

  static const $core.List<InboundMcpOAuthRequestStatus> values =
      <InboundMcpOAuthRequestStatus>[
    INBOUND_MCP_OAUTH_REQUEST_STATUS_UNSPECIFIED,
    INBOUND_MCP_OAUTH_REQUEST_STATUS_PENDING,
    INBOUND_MCP_OAUTH_REQUEST_STATUS_APPROVED,
    INBOUND_MCP_OAUTH_REQUEST_STATUS_DENIED,
    INBOUND_MCP_OAUTH_REQUEST_STATUS_EXPIRED,
  ];

  static final $core.List<InboundMcpOAuthRequestStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static InboundMcpOAuthRequestStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const InboundMcpOAuthRequestStatus._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
