// This is a generated file - do not edit.
//
// Generated from turing/v1/harnesses.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// Closed set of supported external agent harness vendors.
class AgentHarnessVendor extends $pb.ProtobufEnum {
  static const AgentHarnessVendor AGENT_HARNESS_VENDOR_UNSPECIFIED =
      AgentHarnessVendor._(
          0, _omitEnumNames ? '' : 'AGENT_HARNESS_VENDOR_UNSPECIFIED');
  static const AgentHarnessVendor AGENT_HARNESS_VENDOR_CLAUDE =
      AgentHarnessVendor._(
          1, _omitEnumNames ? '' : 'AGENT_HARNESS_VENDOR_CLAUDE');
  static const AgentHarnessVendor AGENT_HARNESS_VENDOR_CODEX =
      AgentHarnessVendor._(
          2, _omitEnumNames ? '' : 'AGENT_HARNESS_VENDOR_CODEX');
  static const AgentHarnessVendor AGENT_HARNESS_VENDOR_COPILOT =
      AgentHarnessVendor._(
          3, _omitEnumNames ? '' : 'AGENT_HARNESS_VENDOR_COPILOT');
  static const AgentHarnessVendor AGENT_HARNESS_VENDOR_ANTIGRAVITY =
      AgentHarnessVendor._(
          4, _omitEnumNames ? '' : 'AGENT_HARNESS_VENDOR_ANTIGRAVITY');
  static const AgentHarnessVendor AGENT_HARNESS_VENDOR_ACP_CUSTOM =
      AgentHarnessVendor._(
          5, _omitEnumNames ? '' : 'AGENT_HARNESS_VENDOR_ACP_CUSTOM');

  static const $core.List<AgentHarnessVendor> values = <AgentHarnessVendor>[
    AGENT_HARNESS_VENDOR_UNSPECIFIED,
    AGENT_HARNESS_VENDOR_CLAUDE,
    AGENT_HARNESS_VENDOR_CODEX,
    AGENT_HARNESS_VENDOR_COPILOT,
    AGENT_HARNESS_VENDOR_ANTIGRAVITY,
    AGENT_HARNESS_VENDOR_ACP_CUSTOM,
  ];

  static final $core.List<AgentHarnessVendor?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static AgentHarnessVendor? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const AgentHarnessVendor._(super.value, super.name);
}

/// Closed set of supported harness execution transports.
class AgentHarnessTransport extends $pb.ProtobufEnum {
  static const AgentHarnessTransport AGENT_HARNESS_TRANSPORT_UNSPECIFIED =
      AgentHarnessTransport._(
          0, _omitEnumNames ? '' : 'AGENT_HARNESS_TRANSPORT_UNSPECIFIED');
  static const AgentHarnessTransport AGENT_HARNESS_TRANSPORT_ACP_STDIO =
      AgentHarnessTransport._(
          1, _omitEnumNames ? '' : 'AGENT_HARNESS_TRANSPORT_ACP_STDIO');
  static const AgentHarnessTransport AGENT_HARNESS_TRANSPORT_CLI_EXEC =
      AgentHarnessTransport._(
          2, _omitEnumNames ? '' : 'AGENT_HARNESS_TRANSPORT_CLI_EXEC');
  static const AgentHarnessTransport AGENT_HARNESS_TRANSPORT_HTTP_ACP =
      AgentHarnessTransport._(
          3, _omitEnumNames ? '' : 'AGENT_HARNESS_TRANSPORT_HTTP_ACP');

  static const $core.List<AgentHarnessTransport> values =
      <AgentHarnessTransport>[
    AGENT_HARNESS_TRANSPORT_UNSPECIFIED,
    AGENT_HARNESS_TRANSPORT_ACP_STDIO,
    AGENT_HARNESS_TRANSPORT_CLI_EXEC,
    AGENT_HARNESS_TRANSPORT_HTTP_ACP,
  ];

  static final $core.List<AgentHarnessTransport?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static AgentHarnessTransport? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const AgentHarnessTransport._(super.value, super.name);
}

/// Controls tool and permission authority during a harness run.
/// TURING_MCP_ONLY is the safe default; HARNESS_MANAGED_DISCLOSED requires
/// explicit per-run egress & governance disclosure.
class AgentHarnessGovernanceMode extends $pb.ProtobufEnum {
  static const AgentHarnessGovernanceMode
      AGENT_HARNESS_GOVERNANCE_MODE_UNSPECIFIED = AgentHarnessGovernanceMode._(
          0, _omitEnumNames ? '' : 'AGENT_HARNESS_GOVERNANCE_MODE_UNSPECIFIED');
  static const AgentHarnessGovernanceMode
      AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY =
      AgentHarnessGovernanceMode._(
          1,
          _omitEnumNames
              ? ''
              : 'AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY');
  static const AgentHarnessGovernanceMode
      AGENT_HARNESS_GOVERNANCE_MODE_HARNESS_MANAGED_DISCLOSED =
      AgentHarnessGovernanceMode._(
          2,
          _omitEnumNames
              ? ''
              : 'AGENT_HARNESS_GOVERNANCE_MODE_HARNESS_MANAGED_DISCLOSED');

  static const $core.List<AgentHarnessGovernanceMode> values =
      <AgentHarnessGovernanceMode>[
    AGENT_HARNESS_GOVERNANCE_MODE_UNSPECIFIED,
    AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY,
    AGENT_HARNESS_GOVERNANCE_MODE_HARNESS_MANAGED_DISCLOSED,
  ];

  static final $core.List<AgentHarnessGovernanceMode?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static AgentHarnessGovernanceMode? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const AgentHarnessGovernanceMode._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
