// This is a generated file - do not edit.
//
// Generated from turing/v1/harnesses.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports
// ignore_for_file: unused_import

import 'dart:convert' as $convert;
import 'dart:core' as $core;
import 'dart:typed_data' as $typed_data;

@$core.Deprecated('Use agentHarnessVendorDescriptor instead')
const AgentHarnessVendor$json = {
  '1': 'AgentHarnessVendor',
  '2': [
    {'1': 'AGENT_HARNESS_VENDOR_UNSPECIFIED', '2': 0},
    {'1': 'AGENT_HARNESS_VENDOR_CLAUDE', '2': 1},
    {'1': 'AGENT_HARNESS_VENDOR_CODEX', '2': 2},
    {'1': 'AGENT_HARNESS_VENDOR_COPILOT', '2': 3},
    {'1': 'AGENT_HARNESS_VENDOR_ANTIGRAVITY', '2': 4},
    {'1': 'AGENT_HARNESS_VENDOR_ACP_CUSTOM', '2': 5},
  ],
};

/// Descriptor for `AgentHarnessVendor`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List agentHarnessVendorDescriptor = $convert.base64Decode(
    'ChJBZ2VudEhhcm5lc3NWZW5kb3ISJAogQUdFTlRfSEFSTkVTU19WRU5ET1JfVU5TUEVDSUZJRU'
    'QQABIfChtBR0VOVF9IQVJORVNTX1ZFTkRPUl9DTEFVREUQARIeChpBR0VOVF9IQVJORVNTX1ZF'
    'TkRPUl9DT0RFWBACEiAKHEFHRU5UX0hBUk5FU1NfVkVORE9SX0NPUElMT1QQAxIkCiBBR0VOVF'
    '9IQVJORVNTX1ZFTkRPUl9BTlRJR1JBVklUWRAEEiMKH0FHRU5UX0hBUk5FU1NfVkVORE9SX0FD'
    'UF9DVVNUT00QBQ==');

@$core.Deprecated('Use agentHarnessTransportDescriptor instead')
const AgentHarnessTransport$json = {
  '1': 'AgentHarnessTransport',
  '2': [
    {'1': 'AGENT_HARNESS_TRANSPORT_UNSPECIFIED', '2': 0},
    {'1': 'AGENT_HARNESS_TRANSPORT_ACP_STDIO', '2': 1},
    {'1': 'AGENT_HARNESS_TRANSPORT_CLI_EXEC', '2': 2},
    {'1': 'AGENT_HARNESS_TRANSPORT_HTTP_ACP', '2': 3},
  ],
};

/// Descriptor for `AgentHarnessTransport`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List agentHarnessTransportDescriptor = $convert.base64Decode(
    'ChVBZ2VudEhhcm5lc3NUcmFuc3BvcnQSJwojQUdFTlRfSEFSTkVTU19UUkFOU1BPUlRfVU5TUE'
    'VDSUZJRUQQABIlCiFBR0VOVF9IQVJORVNTX1RSQU5TUE9SVF9BQ1BfU1RESU8QARIkCiBBR0VO'
    'VF9IQVJORVNTX1RSQU5TUE9SVF9DTElfRVhFQxACEiQKIEFHRU5UX0hBUk5FU1NfVFJBTlNQT1'
    'JUX0hUVFBfQUNQEAM=');

@$core.Deprecated('Use agentHarnessGovernanceModeDescriptor instead')
const AgentHarnessGovernanceMode$json = {
  '1': 'AgentHarnessGovernanceMode',
  '2': [
    {'1': 'AGENT_HARNESS_GOVERNANCE_MODE_UNSPECIFIED', '2': 0},
    {'1': 'AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY', '2': 1},
    {'1': 'AGENT_HARNESS_GOVERNANCE_MODE_HARNESS_MANAGED_DISCLOSED', '2': 2},
  ],
};

/// Descriptor for `AgentHarnessGovernanceMode`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List agentHarnessGovernanceModeDescriptor = $convert.base64Decode(
    'ChpBZ2VudEhhcm5lc3NHb3Zlcm5hbmNlTW9kZRItCilBR0VOVF9IQVJORVNTX0dPVkVSTkFOQ0'
    'VfTU9ERV9VTlNQRUNJRklFRBAAEjEKLUFHRU5UX0hBUk5FU1NfR09WRVJOQU5DRV9NT0RFX1RV'
    'UklOR19NQ1BfT05MWRABEjsKN0FHRU5UX0hBUk5FU1NfR09WRVJOQU5DRV9NT0RFX0hBUk5FU1'
    'NfTUFOQUdFRF9ESVNDTE9TRUQQAg==');

@$core.Deprecated('Use agentHarnessDescriptor instead')
const AgentHarness$json = {
  '1': 'AgentHarness',
  '2': [
    {'1': 'harness_id', '3': 1, '4': 1, '5': 9, '10': 'harnessId'},
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {
      '1': 'vendor',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AgentHarnessVendor',
      '10': 'vendor'
    },
    {
      '1': 'transport',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AgentHarnessTransport',
      '10': 'transport'
    },
    {'1': 'profile_id', '3': 5, '4': 1, '5': 9, '10': 'profileId'},
    {'1': 'model_override', '3': 6, '4': 1, '5': 9, '10': 'modelOverride'},
    {
      '1': 'governance_mode',
      '3': 7,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AgentHarnessGovernanceMode',
      '10': 'governanceMode'
    },
    {
      '1': 'turing_mcp_bridge_enabled',
      '3': 8,
      '4': 1,
      '5': 8,
      '10': 'turingMcpBridgeEnabled'
    },
    {
      '1': 'ephemeral_session_mode',
      '3': 9,
      '4': 1,
      '5': 8,
      '10': 'ephemeralSessionMode'
    },
    {'1': 'enabled', '3': 10, '4': 1, '5': 8, '10': 'enabled'},
    {
      '1': 'profile_available',
      '3': 11,
      '4': 1,
      '5': 8,
      '10': 'profileAvailable'
    },
    {
      '1': 'created_at',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'updated_at',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
  ],
};

/// Descriptor for `AgentHarness`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List agentHarnessDescriptor = $convert.base64Decode(
    'CgxBZ2VudEhhcm5lc3MSHQoKaGFybmVzc19pZBgBIAEoCVIJaGFybmVzc0lkEiEKDGRpc3BsYX'
    'lfbmFtZRgCIAEoCVILZGlzcGxheU5hbWUSNQoGdmVuZG9yGAMgASgOMh0udHVyaW5nLnYxLkFn'
    'ZW50SGFybmVzc1ZlbmRvclIGdmVuZG9yEj4KCXRyYW5zcG9ydBgEIAEoDjIgLnR1cmluZy52MS'
    '5BZ2VudEhhcm5lc3NUcmFuc3BvcnRSCXRyYW5zcG9ydBIdCgpwcm9maWxlX2lkGAUgASgJUglw'
    'cm9maWxlSWQSJQoObW9kZWxfb3ZlcnJpZGUYBiABKAlSDW1vZGVsT3ZlcnJpZGUSTgoPZ292ZX'
    'JuYW5jZV9tb2RlGAcgASgOMiUudHVyaW5nLnYxLkFnZW50SGFybmVzc0dvdmVybmFuY2VNb2Rl'
    'Ug5nb3Zlcm5hbmNlTW9kZRI5Chl0dXJpbmdfbWNwX2JyaWRnZV9lbmFibGVkGAggASgIUhZ0dX'
    'JpbmdNY3BCcmlkZ2VFbmFibGVkEjQKFmVwaGVtZXJhbF9zZXNzaW9uX21vZGUYCSABKAhSFGVw'
    'aGVtZXJhbFNlc3Npb25Nb2RlEhgKB2VuYWJsZWQYCiABKAhSB2VuYWJsZWQSKwoRcHJvZmlsZV'
    '9hdmFpbGFibGUYCyABKAhSEHByb2ZpbGVBdmFpbGFibGUSOQoKY3JlYXRlZF9hdBgMIAEoCzIa'
    'Lmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCWNyZWF0ZWRBdBI5Cgp1cGRhdGVkX2F0GA0gAS'
    'gLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJdXBkYXRlZEF0');

@$core.Deprecated('Use advertisedHarnessProfileDescriptor instead')
const AdvertisedHarnessProfile$json = {
  '1': 'AdvertisedHarnessProfile',
  '2': [
    {'1': 'profile_id', '3': 1, '4': 1, '5': 9, '10': 'profileId'},
    {
      '1': 'vendor',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AgentHarnessVendor',
      '10': 'vendor'
    },
    {
      '1': 'transport',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AgentHarnessTransport',
      '10': 'transport'
    },
    {'1': 'display_name', '3': 4, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'default_model', '3': 5, '4': 1, '5': 9, '10': 'defaultModel'},
    {
      '1': 'supports_turing_mcp_only',
      '3': 6,
      '4': 1,
      '5': 8,
      '10': 'supportsTuringMcpOnly'
    },
    {'1': 'endpoint_host', '3': 7, '4': 1, '5': 9, '10': 'endpointHost'},
    {
      '1': 'supports_mcp_bridge',
      '3': 8,
      '4': 1,
      '5': 8,
      '10': 'supportsMcpBridge'
    },
  ],
};

/// Descriptor for `AdvertisedHarnessProfile`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List advertisedHarnessProfileDescriptor = $convert.base64Decode(
    'ChhBZHZlcnRpc2VkSGFybmVzc1Byb2ZpbGUSHQoKcHJvZmlsZV9pZBgBIAEoCVIJcHJvZmlsZU'
    'lkEjUKBnZlbmRvchgCIAEoDjIdLnR1cmluZy52MS5BZ2VudEhhcm5lc3NWZW5kb3JSBnZlbmRv'
    'chI+Cgl0cmFuc3BvcnQYAyABKA4yIC50dXJpbmcudjEuQWdlbnRIYXJuZXNzVHJhbnNwb3J0Ug'
    'l0cmFuc3BvcnQSIQoMZGlzcGxheV9uYW1lGAQgASgJUgtkaXNwbGF5TmFtZRIjCg1kZWZhdWx0'
    'X21vZGVsGAUgASgJUgxkZWZhdWx0TW9kZWwSNwoYc3VwcG9ydHNfdHVyaW5nX21jcF9vbmx5GA'
    'YgASgIUhVzdXBwb3J0c1R1cmluZ01jcE9ubHkSIwoNZW5kcG9pbnRfaG9zdBgHIAEoCVIMZW5k'
    'cG9pbnRIb3N0Ei4KE3N1cHBvcnRzX21jcF9icmlkZ2UYCCABKAhSEXN1cHBvcnRzTWNwQnJpZG'
    'dl');

@$core.Deprecated('Use createAgentHarnessRequestDescriptor instead')
const CreateAgentHarnessRequest$json = {
  '1': 'CreateAgentHarnessRequest',
  '2': [
    {'1': 'display_name', '3': 1, '4': 1, '5': 9, '10': 'displayName'},
    {
      '1': 'vendor',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AgentHarnessVendor',
      '10': 'vendor'
    },
    {
      '1': 'transport',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AgentHarnessTransport',
      '10': 'transport'
    },
    {'1': 'profile_id', '3': 4, '4': 1, '5': 9, '10': 'profileId'},
    {'1': 'model_override', '3': 5, '4': 1, '5': 9, '10': 'modelOverride'},
    {
      '1': 'governance_mode',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AgentHarnessGovernanceMode',
      '10': 'governanceMode'
    },
    {
      '1': 'turing_mcp_bridge_enabled',
      '3': 7,
      '4': 1,
      '5': 8,
      '10': 'turingMcpBridgeEnabled'
    },
    {
      '1': 'ephemeral_session_mode',
      '3': 8,
      '4': 1,
      '5': 8,
      '10': 'ephemeralSessionMode'
    },
    {'1': 'enabled', '3': 9, '4': 1, '5': 8, '10': 'enabled'},
  ],
};

/// Descriptor for `CreateAgentHarnessRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createAgentHarnessRequestDescriptor = $convert.base64Decode(
    'ChlDcmVhdGVBZ2VudEhhcm5lc3NSZXF1ZXN0EiEKDGRpc3BsYXlfbmFtZRgBIAEoCVILZGlzcG'
    'xheU5hbWUSNQoGdmVuZG9yGAIgASgOMh0udHVyaW5nLnYxLkFnZW50SGFybmVzc1ZlbmRvclIG'
    'dmVuZG9yEj4KCXRyYW5zcG9ydBgDIAEoDjIgLnR1cmluZy52MS5BZ2VudEhhcm5lc3NUcmFuc3'
    'BvcnRSCXRyYW5zcG9ydBIdCgpwcm9maWxlX2lkGAQgASgJUglwcm9maWxlSWQSJQoObW9kZWxf'
    'b3ZlcnJpZGUYBSABKAlSDW1vZGVsT3ZlcnJpZGUSTgoPZ292ZXJuYW5jZV9tb2RlGAYgASgOMi'
    'UudHVyaW5nLnYxLkFnZW50SGFybmVzc0dvdmVybmFuY2VNb2RlUg5nb3Zlcm5hbmNlTW9kZRI5'
    'Chl0dXJpbmdfbWNwX2JyaWRnZV9lbmFibGVkGAcgASgIUhZ0dXJpbmdNY3BCcmlkZ2VFbmFibG'
    'VkEjQKFmVwaGVtZXJhbF9zZXNzaW9uX21vZGUYCCABKAhSFGVwaGVtZXJhbFNlc3Npb25Nb2Rl'
    'EhgKB2VuYWJsZWQYCSABKAhSB2VuYWJsZWQ=');

@$core.Deprecated('Use updateAgentHarnessRequestDescriptor instead')
const UpdateAgentHarnessRequest$json = {
  '1': 'UpdateAgentHarnessRequest',
  '2': [
    {'1': 'harness_id', '3': 1, '4': 1, '5': 9, '10': 'harnessId'},
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {
      '1': 'vendor',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AgentHarnessVendor',
      '10': 'vendor'
    },
    {
      '1': 'transport',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AgentHarnessTransport',
      '10': 'transport'
    },
    {'1': 'profile_id', '3': 5, '4': 1, '5': 9, '10': 'profileId'},
    {'1': 'model_override', '3': 6, '4': 1, '5': 9, '10': 'modelOverride'},
    {
      '1': 'governance_mode',
      '3': 7,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AgentHarnessGovernanceMode',
      '10': 'governanceMode'
    },
    {
      '1': 'turing_mcp_bridge_enabled',
      '3': 8,
      '4': 1,
      '5': 8,
      '10': 'turingMcpBridgeEnabled'
    },
    {
      '1': 'ephemeral_session_mode',
      '3': 9,
      '4': 1,
      '5': 8,
      '10': 'ephemeralSessionMode'
    },
    {'1': 'enabled', '3': 10, '4': 1, '5': 8, '10': 'enabled'},
  ],
};

/// Descriptor for `UpdateAgentHarnessRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateAgentHarnessRequestDescriptor = $convert.base64Decode(
    'ChlVcGRhdGVBZ2VudEhhcm5lc3NSZXF1ZXN0Eh0KCmhhcm5lc3NfaWQYASABKAlSCWhhcm5lc3'
    'NJZBIhCgxkaXNwbGF5X25hbWUYAiABKAlSC2Rpc3BsYXlOYW1lEjUKBnZlbmRvchgDIAEoDjId'
    'LnR1cmluZy52MS5BZ2VudEhhcm5lc3NWZW5kb3JSBnZlbmRvchI+Cgl0cmFuc3BvcnQYBCABKA'
    '4yIC50dXJpbmcudjEuQWdlbnRIYXJuZXNzVHJhbnNwb3J0Ugl0cmFuc3BvcnQSHQoKcHJvZmls'
    'ZV9pZBgFIAEoCVIJcHJvZmlsZUlkEiUKDm1vZGVsX292ZXJyaWRlGAYgASgJUg1tb2RlbE92ZX'
    'JyaWRlEk4KD2dvdmVybmFuY2VfbW9kZRgHIAEoDjIlLnR1cmluZy52MS5BZ2VudEhhcm5lc3NH'
    'b3Zlcm5hbmNlTW9kZVIOZ292ZXJuYW5jZU1vZGUSOQoZdHVyaW5nX21jcF9icmlkZ2VfZW5hYm'
    'xlZBgIIAEoCFIWdHVyaW5nTWNwQnJpZGdlRW5hYmxlZBI0ChZlcGhlbWVyYWxfc2Vzc2lvbl9t'
    'b2RlGAkgASgIUhRlcGhlbWVyYWxTZXNzaW9uTW9kZRIYCgdlbmFibGVkGAogASgIUgdlbmFibG'
    'Vk');

@$core.Deprecated('Use deleteAgentHarnessRequestDescriptor instead')
const DeleteAgentHarnessRequest$json = {
  '1': 'DeleteAgentHarnessRequest',
  '2': [
    {'1': 'harness_id', '3': 1, '4': 1, '5': 9, '10': 'harnessId'},
  ],
};

/// Descriptor for `DeleteAgentHarnessRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteAgentHarnessRequestDescriptor =
    $convert.base64Decode(
        'ChlEZWxldGVBZ2VudEhhcm5lc3NSZXF1ZXN0Eh0KCmhhcm5lc3NfaWQYASABKAlSCWhhcm5lc3'
        'NJZA==');

@$core.Deprecated('Use deleteAgentHarnessResponseDescriptor instead')
const DeleteAgentHarnessResponse$json = {
  '1': 'DeleteAgentHarnessResponse',
};

/// Descriptor for `DeleteAgentHarnessResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteAgentHarnessResponseDescriptor =
    $convert.base64Decode('ChpEZWxldGVBZ2VudEhhcm5lc3NSZXNwb25zZQ==');

@$core.Deprecated('Use listAgentHarnessesRequestDescriptor instead')
const ListAgentHarnessesRequest$json = {
  '1': 'ListAgentHarnessesRequest',
};

/// Descriptor for `ListAgentHarnessesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listAgentHarnessesRequestDescriptor =
    $convert.base64Decode('ChlMaXN0QWdlbnRIYXJuZXNzZXNSZXF1ZXN0');

@$core.Deprecated('Use listAgentHarnessesResponseDescriptor instead')
const ListAgentHarnessesResponse$json = {
  '1': 'ListAgentHarnessesResponse',
  '2': [
    {
      '1': 'harnesses',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.AgentHarness',
      '10': 'harnesses'
    },
    {'1': 'feature_enabled', '3': 2, '4': 1, '5': 8, '10': 'featureEnabled'},
  ],
};

/// Descriptor for `ListAgentHarnessesResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listAgentHarnessesResponseDescriptor =
    $convert.base64Decode(
        'ChpMaXN0QWdlbnRIYXJuZXNzZXNSZXNwb25zZRI1CgloYXJuZXNzZXMYASADKAsyFy50dXJpbm'
        'cudjEuQWdlbnRIYXJuZXNzUgloYXJuZXNzZXMSJwoPZmVhdHVyZV9lbmFibGVkGAIgASgIUg5m'
        'ZWF0dXJlRW5hYmxlZA==');

@$core.Deprecated('Use listAvailableHarnessProfilesRequestDescriptor instead')
const ListAvailableHarnessProfilesRequest$json = {
  '1': 'ListAvailableHarnessProfilesRequest',
};

/// Descriptor for `ListAvailableHarnessProfilesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listAvailableHarnessProfilesRequestDescriptor =
    $convert
        .base64Decode('CiNMaXN0QXZhaWxhYmxlSGFybmVzc1Byb2ZpbGVzUmVxdWVzdA==');

@$core.Deprecated('Use listAvailableHarnessProfilesResponseDescriptor instead')
const ListAvailableHarnessProfilesResponse$json = {
  '1': 'ListAvailableHarnessProfilesResponse',
  '2': [
    {
      '1': 'profiles',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.AdvertisedHarnessProfile',
      '10': 'profiles'
    },
    {'1': 'feature_enabled', '3': 2, '4': 1, '5': 8, '10': 'featureEnabled'},
  ],
};

/// Descriptor for `ListAvailableHarnessProfilesResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listAvailableHarnessProfilesResponseDescriptor =
    $convert.base64Decode(
        'CiRMaXN0QXZhaWxhYmxlSGFybmVzc1Byb2ZpbGVzUmVzcG9uc2USPwoIcHJvZmlsZXMYASADKA'
        'syIy50dXJpbmcudjEuQWR2ZXJ0aXNlZEhhcm5lc3NQcm9maWxlUghwcm9maWxlcxInCg9mZWF0'
        'dXJlX2VuYWJsZWQYAiABKAhSDmZlYXR1cmVFbmFibGVk');

@$core.Deprecated('Use getSessionAgentHarnessRequestDescriptor instead')
const GetSessionAgentHarnessRequest$json = {
  '1': 'GetSessionAgentHarnessRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
  ],
};

/// Descriptor for `GetSessionAgentHarnessRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getSessionAgentHarnessRequestDescriptor =
    $convert.base64Decode(
        'Ch1HZXRTZXNzaW9uQWdlbnRIYXJuZXNzUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZX'
        'NzaW9uSWQ=');

@$core.Deprecated('Use setSessionAgentHarnessRequestDescriptor instead')
const SetSessionAgentHarnessRequest$json = {
  '1': 'SetSessionAgentHarnessRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'harness_id', '3': 2, '4': 1, '5': 9, '10': 'harnessId'},
  ],
};

/// Descriptor for `SetSessionAgentHarnessRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setSessionAgentHarnessRequestDescriptor =
    $convert.base64Decode(
        'Ch1TZXRTZXNzaW9uQWdlbnRIYXJuZXNzUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZX'
        'NzaW9uSWQSHQoKaGFybmVzc19pZBgCIAEoCVIJaGFybmVzc0lk');

@$core.Deprecated('Use clearSessionAgentHarnessRequestDescriptor instead')
const ClearSessionAgentHarnessRequest$json = {
  '1': 'ClearSessionAgentHarnessRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
  ],
};

/// Descriptor for `ClearSessionAgentHarnessRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List clearSessionAgentHarnessRequestDescriptor =
    $convert.base64Decode(
        'Ch9DbGVhclNlc3Npb25BZ2VudEhhcm5lc3NSZXF1ZXN0Eh0KCnNlc3Npb25faWQYASABKAlSCX'
        'Nlc3Npb25JZA==');

@$core.Deprecated('Use sessionAgentHarnessResponseDescriptor instead')
const SessionAgentHarnessResponse$json = {
  '1': 'SessionAgentHarnessResponse',
  '2': [
    {
      '1': 'harness',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.AgentHarness',
      '10': 'harness'
    },
  ],
};

/// Descriptor for `SessionAgentHarnessResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionAgentHarnessResponseDescriptor =
    $convert.base64Decode(
        'ChtTZXNzaW9uQWdlbnRIYXJuZXNzUmVzcG9uc2USMQoHaGFybmVzcxgBIAEoCzIXLnR1cmluZy'
        '52MS5BZ2VudEhhcm5lc3NSB2hhcm5lc3M=');
