// This is a generated file - do not edit.
//
// Generated from turing/v1/mcp.proto.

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

@$core.Deprecated('Use mcpServerTierDescriptor instead')
const McpServerTier$json = {
  '1': 'McpServerTier',
  '2': [
    {'1': 'MCP_SERVER_TIER_UNSPECIFIED', '2': 0},
    {'1': 'MCP_SERVER_TIER_BUNDLED', '2': 1},
    {'1': 'MCP_SERVER_TIER_LOCAL_CONTAINER', '2': 2},
    {'1': 'MCP_SERVER_TIER_REMOTE_URL', '2': 3},
  ],
};

/// Descriptor for `McpServerTier`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List mcpServerTierDescriptor = $convert.base64Decode(
    'Cg1NY3BTZXJ2ZXJUaWVyEh8KG01DUF9TRVJWRVJfVElFUl9VTlNQRUNJRklFRBAAEhsKF01DUF'
    '9TRVJWRVJfVElFUl9CVU5ETEVEEAESIwofTUNQX1NFUlZFUl9USUVSX0xPQ0FMX0NPTlRBSU5F'
    'UhACEh4KGk1DUF9TRVJWRVJfVElFUl9SRU1PVEVfVVJMEAM=');

@$core.Deprecated('Use mcpServerLivenessDescriptor instead')
const McpServerLiveness$json = {
  '1': 'McpServerLiveness',
  '2': [
    {'1': 'MCP_SERVER_LIVENESS_UNSPECIFIED', '2': 0},
    {'1': 'MCP_SERVER_LIVENESS_UNKNOWN', '2': 1},
    {'1': 'MCP_SERVER_LIVENESS_UP', '2': 2},
    {'1': 'MCP_SERVER_LIVENESS_DOWN', '2': 3},
  ],
};

/// Descriptor for `McpServerLiveness`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List mcpServerLivenessDescriptor = $convert.base64Decode(
    'ChFNY3BTZXJ2ZXJMaXZlbmVzcxIjCh9NQ1BfU0VSVkVSX0xJVkVORVNTX1VOU1BFQ0lGSUVEEA'
    'ASHwobTUNQX1NFUlZFUl9MSVZFTkVTU19VTktOT1dOEAESGgoWTUNQX1NFUlZFUl9MSVZFTkVT'
    'U19VUBACEhwKGE1DUF9TRVJWRVJfTElWRU5FU1NfRE9XThAD');

@$core.Deprecated('Use mcpOAuthGrantTypeDescriptor instead')
const McpOAuthGrantType$json = {
  '1': 'McpOAuthGrantType',
  '2': [
    {'1': 'MCP_OAUTH_GRANT_TYPE_UNSPECIFIED', '2': 0},
    {'1': 'MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS', '2': 1},
    {'1': 'MCP_OAUTH_GRANT_TYPE_REFRESH_TOKEN', '2': 2},
  ],
};

/// Descriptor for `McpOAuthGrantType`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List mcpOAuthGrantTypeDescriptor = $convert.base64Decode(
    'ChFNY3BPQXV0aEdyYW50VHlwZRIkCiBNQ1BfT0FVVEhfR1JBTlRfVFlQRV9VTlNQRUNJRklFRB'
    'AAEisKJ01DUF9PQVVUSF9HUkFOVF9UWVBFX0NMSUVOVF9DUkVERU5USUFMUxABEiYKIk1DUF9P'
    'QVVUSF9HUkFOVF9UWVBFX1JFRlJFU0hfVE9LRU4QAg==');

@$core.Deprecated('Use mcpRemoteOperationStateDescriptor instead')
const McpRemoteOperationState$json = {
  '1': 'McpRemoteOperationState',
  '2': [
    {'1': 'MCP_REMOTE_OPERATION_STATE_UNSPECIFIED', '2': 0},
    {'1': 'MCP_REMOTE_OPERATION_STATE_PENDING', '2': 1},
    {'1': 'MCP_REMOTE_OPERATION_STATE_WORKING', '2': 2},
    {'1': 'MCP_REMOTE_OPERATION_STATE_CANCEL_REQUESTED', '2': 3},
    {'1': 'MCP_REMOTE_OPERATION_STATE_COMPLETED', '2': 4},
    {'1': 'MCP_REMOTE_OPERATION_STATE_FAILED', '2': 5},
    {'1': 'MCP_REMOTE_OPERATION_STATE_CANCELLED', '2': 6},
    {'1': 'MCP_REMOTE_OPERATION_STATE_UNKNOWN_OUTCOME', '2': 7},
  ],
};

/// Descriptor for `McpRemoteOperationState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List mcpRemoteOperationStateDescriptor = $convert.base64Decode(
    'ChdNY3BSZW1vdGVPcGVyYXRpb25TdGF0ZRIqCiZNQ1BfUkVNT1RFX09QRVJBVElPTl9TVEFURV'
    '9VTlNQRUNJRklFRBAAEiYKIk1DUF9SRU1PVEVfT1BFUkFUSU9OX1NUQVRFX1BFTkRJTkcQARIm'
    'CiJNQ1BfUkVNT1RFX09QRVJBVElPTl9TVEFURV9XT1JLSU5HEAISLworTUNQX1JFTU9URV9PUE'
    'VSQVRJT05fU1RBVEVfQ0FOQ0VMX1JFUVVFU1RFRBADEigKJE1DUF9SRU1PVEVfT1BFUkFUSU9O'
    'X1NUQVRFX0NPTVBMRVRFRBAEEiUKIU1DUF9SRU1PVEVfT1BFUkFUSU9OX1NUQVRFX0ZBSUxFRB'
    'AFEigKJE1DUF9SRU1PVEVfT1BFUkFUSU9OX1NUQVRFX0NBTkNFTExFRBAGEi4KKk1DUF9SRU1P'
    'VEVfT1BFUkFUSU9OX1NUQVRFX1VOS05PV05fT1VUQ09NRRAH');

@$core.Deprecated('Use mcpRemoteOperationCancelStateDescriptor instead')
const McpRemoteOperationCancelState$json = {
  '1': 'McpRemoteOperationCancelState',
  '2': [
    {'1': 'MCP_REMOTE_OPERATION_CANCEL_STATE_UNSPECIFIED', '2': 0},
    {'1': 'MCP_REMOTE_OPERATION_CANCEL_STATE_NONE', '2': 1},
    {'1': 'MCP_REMOTE_OPERATION_CANCEL_STATE_REQUESTED', '2': 2},
    {'1': 'MCP_REMOTE_OPERATION_CANCEL_STATE_ACKNOWLEDGED', '2': 3},
    {'1': 'MCP_REMOTE_OPERATION_CANCEL_STATE_CONFIRMED', '2': 4},
    {'1': 'MCP_REMOTE_OPERATION_CANCEL_STATE_UNCERTAIN', '2': 5},
    {'1': 'MCP_REMOTE_OPERATION_CANCEL_STATE_REVOKED', '2': 6},
  ],
};

/// Descriptor for `McpRemoteOperationCancelState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List mcpRemoteOperationCancelStateDescriptor = $convert.base64Decode(
    'Ch1NY3BSZW1vdGVPcGVyYXRpb25DYW5jZWxTdGF0ZRIxCi1NQ1BfUkVNT1RFX09QRVJBVElPTl'
    '9DQU5DRUxfU1RBVEVfVU5TUEVDSUZJRUQQABIqCiZNQ1BfUkVNT1RFX09QRVJBVElPTl9DQU5D'
    'RUxfU1RBVEVfTk9ORRABEi8KK01DUF9SRU1PVEVfT1BFUkFUSU9OX0NBTkNFTF9TVEFURV9SRV'
    'FVRVNURUQQAhIyCi5NQ1BfUkVNT1RFX09QRVJBVElPTl9DQU5DRUxfU1RBVEVfQUNLTk9XTEVE'
    'R0VEEAMSLworTUNQX1JFTU9URV9PUEVSQVRJT05fQ0FOQ0VMX1NUQVRFX0NPTkZJUk1FRBAEEi'
    '8KK01DUF9SRU1PVEVfT1BFUkFUSU9OX0NBTkNFTF9TVEFURV9VTkNFUlRBSU4QBRItCilNQ1Bf'
    'UkVNT1RFX09QRVJBVElPTl9DQU5DRUxfU1RBVEVfUkVWT0tFRBAG');

@$core.Deprecated('Use mcpOAuthConfigInputDescriptor instead')
const McpOAuthConfigInput$json = {
  '1': 'McpOAuthConfigInput',
  '2': [
    {
      '1': 'grant_type',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.McpOAuthGrantType',
      '10': 'grantType'
    },
    {'1': 'token_url', '3': 2, '4': 1, '5': 9, '10': 'tokenUrl'},
    {'1': 'client_id', '3': 3, '4': 1, '5': 9, '10': 'clientId'},
    {'1': 'client_secret', '3': 4, '4': 1, '5': 9, '10': 'clientSecret'},
    {'1': 'refresh_token', '3': 5, '4': 1, '5': 9, '10': 'refreshToken'},
    {'1': 'scopes', '3': 6, '4': 3, '5': 9, '10': 'scopes'},
    {'1': 'resource', '3': 7, '4': 1, '5': 9, '10': 'resource'},
  ],
};

/// Descriptor for `McpOAuthConfigInput`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List mcpOAuthConfigInputDescriptor = $convert.base64Decode(
    'ChNNY3BPQXV0aENvbmZpZ0lucHV0EjsKCmdyYW50X3R5cGUYASABKA4yHC50dXJpbmcudjEuTW'
    'NwT0F1dGhHcmFudFR5cGVSCWdyYW50VHlwZRIbCgl0b2tlbl91cmwYAiABKAlSCHRva2VuVXJs'
    'EhsKCWNsaWVudF9pZBgDIAEoCVIIY2xpZW50SWQSIwoNY2xpZW50X3NlY3JldBgEIAEoCVIMY2'
    'xpZW50U2VjcmV0EiMKDXJlZnJlc2hfdG9rZW4YBSABKAlSDHJlZnJlc2hUb2tlbhIWCgZzY29w'
    'ZXMYBiADKAlSBnNjb3BlcxIaCghyZXNvdXJjZRgHIAEoCVIIcmVzb3VyY2U=');

@$core.Deprecated('Use mcpOAuthConfigSummaryDescriptor instead')
const McpOAuthConfigSummary$json = {
  '1': 'McpOAuthConfigSummary',
  '2': [
    {'1': 'configured', '3': 1, '4': 1, '5': 8, '10': 'configured'},
    {
      '1': 'grant_type',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.McpOAuthGrantType',
      '10': 'grantType'
    },
    {'1': 'token_url', '3': 3, '4': 1, '5': 9, '10': 'tokenUrl'},
    {'1': 'client_id', '3': 4, '4': 1, '5': 9, '10': 'clientId'},
    {'1': 'scopes', '3': 5, '4': 3, '5': 9, '10': 'scopes'},
    {'1': 'resource', '3': 6, '4': 1, '5': 9, '10': 'resource'},
  ],
};

/// Descriptor for `McpOAuthConfigSummary`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List mcpOAuthConfigSummaryDescriptor = $convert.base64Decode(
    'ChVNY3BPQXV0aENvbmZpZ1N1bW1hcnkSHgoKY29uZmlndXJlZBgBIAEoCFIKY29uZmlndXJlZB'
    'I7CgpncmFudF90eXBlGAIgASgOMhwudHVyaW5nLnYxLk1jcE9BdXRoR3JhbnRUeXBlUglncmFu'
    'dFR5cGUSGwoJdG9rZW5fdXJsGAMgASgJUgh0b2tlblVybBIbCgljbGllbnRfaWQYBCABKAlSCG'
    'NsaWVudElkEhYKBnNjb3BlcxgFIAMoCVIGc2NvcGVzEhoKCHJlc291cmNlGAYgASgJUghyZXNv'
    'dXJjZQ==');

@$core.Deprecated('Use mcpToolDescriptorDescriptor instead')
const McpToolDescriptor$json = {
  '1': 'McpToolDescriptor',
  '2': [
    {'1': 'tool_name', '3': 1, '4': 1, '5': 9, '10': 'toolName'},
    {
      '1': 'policy',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ToolPolicy',
      '10': 'policy'
    },
    {
      '1': 'schema',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Struct',
      '10': 'schema'
    },
    {'1': 'enabled', '3': 4, '4': 1, '5': 8, '10': 'enabled'},
    {'1': 'present', '3': 5, '4': 1, '5': 8, '10': 'present'},
  ],
};

/// Descriptor for `McpToolDescriptor`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List mcpToolDescriptorDescriptor = $convert.base64Decode(
    'ChFNY3BUb29sRGVzY3JpcHRvchIbCgl0b29sX25hbWUYASABKAlSCHRvb2xOYW1lEi0KBnBvbG'
    'ljeRgCIAEoDjIVLnR1cmluZy52MS5Ub29sUG9saWN5UgZwb2xpY3kSLwoGc2NoZW1hGAMgASgL'
    'MhcuZ29vZ2xlLnByb3RvYnVmLlN0cnVjdFIGc2NoZW1hEhgKB2VuYWJsZWQYBCABKAhSB2VuYW'
    'JsZWQSGAoHcHJlc2VudBgFIAEoCFIHcHJlc2VudA==');

@$core.Deprecated('Use mcpServerDescriptorDescriptor instead')
const McpServerDescriptor$json = {
  '1': 'McpServerDescriptor',
  '2': [
    {'1': 'server_id', '3': 1, '4': 1, '5': 9, '10': 'serverId'},
    {'1': 'name', '3': 2, '4': 1, '5': 9, '10': 'name'},
    {'1': 'transport', '3': 3, '4': 1, '5': 9, '10': 'transport'},
    {'1': 'url', '3': 4, '4': 1, '5': 9, '10': 'url'},
    {
      '1': 'tier',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.McpServerTier',
      '10': 'tier'
    },
    {'1': 'enabled', '3': 6, '4': 1, '5': 8, '10': 'enabled'},
    {
      '1': 'liveness',
      '3': 7,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.McpServerLiveness',
      '10': 'liveness'
    },
    {'1': 'status_message', '3': 8, '4': 1, '5': 9, '10': 'statusMessage'},
    {'1': 'sandbox_confined', '3': 9, '4': 1, '5': 8, '10': 'sandboxConfined'},
    {
      '1': 'tools',
      '3': 10,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.McpToolDescriptor',
      '10': 'tools'
    },
    {
      '1': 'custom_header_names',
      '3': 11,
      '4': 3,
      '5': 9,
      '10': 'customHeaderNames'
    },
    {
      '1': 'oauth',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.McpOAuthConfigSummary',
      '10': 'oauth'
    },
    {
      '1': 'bearer_token_configured',
      '3': 13,
      '4': 1,
      '5': 8,
      '10': 'bearerTokenConfigured'
    },
  ],
};

/// Descriptor for `McpServerDescriptor`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List mcpServerDescriptorDescriptor = $convert.base64Decode(
    'ChNNY3BTZXJ2ZXJEZXNjcmlwdG9yEhsKCXNlcnZlcl9pZBgBIAEoCVIIc2VydmVySWQSEgoEbm'
    'FtZRgCIAEoCVIEbmFtZRIcCgl0cmFuc3BvcnQYAyABKAlSCXRyYW5zcG9ydBIQCgN1cmwYBCAB'
    'KAlSA3VybBIsCgR0aWVyGAUgASgOMhgudHVyaW5nLnYxLk1jcFNlcnZlclRpZXJSBHRpZXISGA'
    'oHZW5hYmxlZBgGIAEoCFIHZW5hYmxlZBI4CghsaXZlbmVzcxgHIAEoDjIcLnR1cmluZy52MS5N'
    'Y3BTZXJ2ZXJMaXZlbmVzc1IIbGl2ZW5lc3MSJQoOc3RhdHVzX21lc3NhZ2UYCCABKAlSDXN0YX'
    'R1c01lc3NhZ2USKQoQc2FuZGJveF9jb25maW5lZBgJIAEoCFIPc2FuZGJveENvbmZpbmVkEjIK'
    'BXRvb2xzGAogAygLMhwudHVyaW5nLnYxLk1jcFRvb2xEZXNjcmlwdG9yUgV0b29scxIuChNjdX'
    'N0b21faGVhZGVyX25hbWVzGAsgAygJUhFjdXN0b21IZWFkZXJOYW1lcxI2CgVvYXV0aBgMIAEo'
    'CzIgLnR1cmluZy52MS5NY3BPQXV0aENvbmZpZ1N1bW1hcnlSBW9hdXRoEjYKF2JlYXJlcl90b2'
    'tlbl9jb25maWd1cmVkGA0gASgIUhViZWFyZXJUb2tlbkNvbmZpZ3VyZWQ=');

@$core.Deprecated('Use unsupportedMcpServerDescriptor instead')
const UnsupportedMcpServer$json = {
  '1': 'UnsupportedMcpServer',
  '2': [
    {'1': 'name', '3': 1, '4': 1, '5': 9, '10': 'name'},
    {'1': 'reason', '3': 2, '4': 1, '5': 9, '10': 'reason'},
  ],
};

/// Descriptor for `UnsupportedMcpServer`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List unsupportedMcpServerDescriptor = $convert.base64Decode(
    'ChRVbnN1cHBvcnRlZE1jcFNlcnZlchISCgRuYW1lGAEgASgJUgRuYW1lEhYKBnJlYXNvbhgCIA'
    'EoCVIGcmVhc29u');

@$core.Deprecated('Use listMcpServersRequestDescriptor instead')
const ListMcpServersRequest$json = {
  '1': 'ListMcpServersRequest',
};

/// Descriptor for `ListMcpServersRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listMcpServersRequestDescriptor =
    $convert.base64Decode('ChVMaXN0TWNwU2VydmVyc1JlcXVlc3Q=');

@$core.Deprecated('Use listMcpServersResponseDescriptor instead')
const ListMcpServersResponse$json = {
  '1': 'ListMcpServersResponse',
  '2': [
    {
      '1': 'servers',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.McpServerDescriptor',
      '10': 'servers'
    },
    {
      '1': 'unsupported',
      '3': 2,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.UnsupportedMcpServer',
      '10': 'unsupported'
    },
    {
      '1': 'registry_degraded',
      '3': 3,
      '4': 1,
      '5': 8,
      '10': 'registryDegraded'
    },
    {
      '1': 'registry_degradation_reason',
      '3': 4,
      '4': 1,
      '5': 9,
      '10': 'registryDegradationReason'
    },
  ],
};

/// Descriptor for `ListMcpServersResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listMcpServersResponseDescriptor = $convert.base64Decode(
    'ChZMaXN0TWNwU2VydmVyc1Jlc3BvbnNlEjgKB3NlcnZlcnMYASADKAsyHi50dXJpbmcudjEuTW'
    'NwU2VydmVyRGVzY3JpcHRvclIHc2VydmVycxJBCgt1bnN1cHBvcnRlZBgCIAMoCzIfLnR1cmlu'
    'Zy52MS5VbnN1cHBvcnRlZE1jcFNlcnZlclILdW5zdXBwb3J0ZWQSKwoRcmVnaXN0cnlfZGVncm'
    'FkZWQYAyABKAhSEHJlZ2lzdHJ5RGVncmFkZWQSPgobcmVnaXN0cnlfZGVncmFkYXRpb25fcmVh'
    'c29uGAQgASgJUhlyZWdpc3RyeURlZ3JhZGF0aW9uUmVhc29u');

@$core.Deprecated('Use setMcpServerEnabledRequestDescriptor instead')
const SetMcpServerEnabledRequest$json = {
  '1': 'SetMcpServerEnabledRequest',
  '2': [
    {'1': 'server_id', '3': 1, '4': 1, '5': 9, '10': 'serverId'},
    {'1': 'enabled', '3': 2, '4': 1, '5': 8, '10': 'enabled'},
  ],
};

/// Descriptor for `SetMcpServerEnabledRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setMcpServerEnabledRequestDescriptor =
    $convert.base64Decode(
        'ChpTZXRNY3BTZXJ2ZXJFbmFibGVkUmVxdWVzdBIbCglzZXJ2ZXJfaWQYASABKAlSCHNlcnZlck'
        'lkEhgKB2VuYWJsZWQYAiABKAhSB2VuYWJsZWQ=');

@$core.Deprecated('Use updateMcpToolPolicyRequestDescriptor instead')
const UpdateMcpToolPolicyRequest$json = {
  '1': 'UpdateMcpToolPolicyRequest',
  '2': [
    {'1': 'server_id', '3': 1, '4': 1, '5': 9, '10': 'serverId'},
    {'1': 'tool_name', '3': 2, '4': 1, '5': 9, '10': 'toolName'},
    {
      '1': 'policy',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ToolPolicy',
      '10': 'policy'
    },
  ],
};

/// Descriptor for `UpdateMcpToolPolicyRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateMcpToolPolicyRequestDescriptor =
    $convert.base64Decode(
        'ChpVcGRhdGVNY3BUb29sUG9saWN5UmVxdWVzdBIbCglzZXJ2ZXJfaWQYASABKAlSCHNlcnZlck'
        'lkEhsKCXRvb2xfbmFtZRgCIAEoCVIIdG9vbE5hbWUSLQoGcG9saWN5GAMgASgOMhUudHVyaW5n'
        'LnYxLlRvb2xQb2xpY3lSBnBvbGljeQ==');

@$core.Deprecated('Use updateToolPolicyByNameRequestDescriptor instead')
const UpdateToolPolicyByNameRequest$json = {
  '1': 'UpdateToolPolicyByNameRequest',
  '2': [
    {'1': 'server_name', '3': 1, '4': 1, '5': 9, '10': 'serverName'},
    {'1': 'tool_name', '3': 2, '4': 1, '5': 9, '10': 'toolName'},
    {
      '1': 'policy',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ToolPolicy',
      '10': 'policy'
    },
  ],
};

/// Descriptor for `UpdateToolPolicyByNameRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateToolPolicyByNameRequestDescriptor =
    $convert.base64Decode(
        'Ch1VcGRhdGVUb29sUG9saWN5QnlOYW1lUmVxdWVzdBIfCgtzZXJ2ZXJfbmFtZRgBIAEoCVIKc2'
        'VydmVyTmFtZRIbCgl0b29sX25hbWUYAiABKAlSCHRvb2xOYW1lEi0KBnBvbGljeRgDIAEoDjIV'
        'LnR1cmluZy52MS5Ub29sUG9saWN5UgZwb2xpY3k=');

@$core.Deprecated('Use listPseudoServerToolsRequestDescriptor instead')
const ListPseudoServerToolsRequest$json = {
  '1': 'ListPseudoServerToolsRequest',
  '2': [
    {'1': 'server_name', '3': 1, '4': 1, '5': 9, '10': 'serverName'},
  ],
};

/// Descriptor for `ListPseudoServerToolsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listPseudoServerToolsRequestDescriptor =
    $convert.base64Decode(
        'ChxMaXN0UHNldWRvU2VydmVyVG9vbHNSZXF1ZXN0Eh8KC3NlcnZlcl9uYW1lGAEgASgJUgpzZX'
        'J2ZXJOYW1l');

@$core.Deprecated('Use listPseudoServerToolsResponseDescriptor instead')
const ListPseudoServerToolsResponse$json = {
  '1': 'ListPseudoServerToolsResponse',
  '2': [
    {
      '1': 'tools',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.McpToolDescriptor',
      '10': 'tools'
    },
  ],
};

/// Descriptor for `ListPseudoServerToolsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listPseudoServerToolsResponseDescriptor =
    $convert.base64Decode(
        'Ch1MaXN0UHNldWRvU2VydmVyVG9vbHNSZXNwb25zZRIyCgV0b29scxgBIAMoCzIcLnR1cmluZy'
        '52MS5NY3BUb29sRGVzY3JpcHRvclIFdG9vbHM=');

@$core.Deprecated('Use deleteMcpServerRequestDescriptor instead')
const DeleteMcpServerRequest$json = {
  '1': 'DeleteMcpServerRequest',
  '2': [
    {'1': 'server_id', '3': 1, '4': 1, '5': 9, '10': 'serverId'},
  ],
};

/// Descriptor for `DeleteMcpServerRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteMcpServerRequestDescriptor =
    $convert.base64Decode(
        'ChZEZWxldGVNY3BTZXJ2ZXJSZXF1ZXN0EhsKCXNlcnZlcl9pZBgBIAEoCVIIc2VydmVySWQ=');

@$core.Deprecated('Use deleteMcpServerResponseDescriptor instead')
const DeleteMcpServerResponse$json = {
  '1': 'DeleteMcpServerResponse',
};

/// Descriptor for `DeleteMcpServerResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteMcpServerResponseDescriptor =
    $convert.base64Decode('ChdEZWxldGVNY3BTZXJ2ZXJSZXNwb25zZQ==');

@$core.Deprecated('Use registerMcpServerRequestDescriptor instead')
const RegisterMcpServerRequest$json = {
  '1': 'RegisterMcpServerRequest',
  '2': [
    {'1': 'name', '3': 1, '4': 1, '5': 9, '10': 'name'},
    {'1': 'url', '3': 2, '4': 1, '5': 9, '10': 'url'},
    {'1': 'bearer_token', '3': 3, '4': 1, '5': 9, '10': 'bearerToken'},
    {
      '1': 'tier',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.McpServerTier',
      '10': 'tier'
    },
    {
      '1': 'custom_headers',
      '3': 5,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.RegisterMcpServerRequest.CustomHeadersEntry',
      '10': 'customHeaders'
    },
    {
      '1': 'oauth',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.McpOAuthConfigInput',
      '10': 'oauth'
    },
  ],
  '3': [RegisterMcpServerRequest_CustomHeadersEntry$json],
};

@$core.Deprecated('Use registerMcpServerRequestDescriptor instead')
const RegisterMcpServerRequest_CustomHeadersEntry$json = {
  '1': 'CustomHeadersEntry',
  '2': [
    {'1': 'key', '3': 1, '4': 1, '5': 9, '10': 'key'},
    {'1': 'value', '3': 2, '4': 1, '5': 9, '10': 'value'},
  ],
  '7': {'7': true},
};

/// Descriptor for `RegisterMcpServerRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List registerMcpServerRequestDescriptor = $convert.base64Decode(
    'ChhSZWdpc3Rlck1jcFNlcnZlclJlcXVlc3QSEgoEbmFtZRgBIAEoCVIEbmFtZRIQCgN1cmwYAi'
    'ABKAlSA3VybBIhCgxiZWFyZXJfdG9rZW4YAyABKAlSC2JlYXJlclRva2VuEiwKBHRpZXIYBCAB'
    'KA4yGC50dXJpbmcudjEuTWNwU2VydmVyVGllclIEdGllchJdCg5jdXN0b21faGVhZGVycxgFIA'
    'MoCzI2LnR1cmluZy52MS5SZWdpc3Rlck1jcFNlcnZlclJlcXVlc3QuQ3VzdG9tSGVhZGVyc0Vu'
    'dHJ5Ug1jdXN0b21IZWFkZXJzEjQKBW9hdXRoGAYgASgLMh4udHVyaW5nLnYxLk1jcE9BdXRoQ2'
    '9uZmlnSW5wdXRSBW9hdXRoGkAKEkN1c3RvbUhlYWRlcnNFbnRyeRIQCgNrZXkYASABKAlSA2tl'
    'eRIUCgV2YWx1ZRgCIAEoCVIFdmFsdWU6AjgB');

@$core.Deprecated('Use setMcpServerCustomHeadersRequestDescriptor instead')
const SetMcpServerCustomHeadersRequest$json = {
  '1': 'SetMcpServerCustomHeadersRequest',
  '2': [
    {'1': 'server_id', '3': 1, '4': 1, '5': 9, '10': 'serverId'},
    {
      '1': 'custom_headers',
      '3': 2,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.SetMcpServerCustomHeadersRequest.CustomHeadersEntry',
      '10': 'customHeaders'
    },
  ],
  '3': [SetMcpServerCustomHeadersRequest_CustomHeadersEntry$json],
};

@$core.Deprecated('Use setMcpServerCustomHeadersRequestDescriptor instead')
const SetMcpServerCustomHeadersRequest_CustomHeadersEntry$json = {
  '1': 'CustomHeadersEntry',
  '2': [
    {'1': 'key', '3': 1, '4': 1, '5': 9, '10': 'key'},
    {'1': 'value', '3': 2, '4': 1, '5': 9, '10': 'value'},
  ],
  '7': {'7': true},
};

/// Descriptor for `SetMcpServerCustomHeadersRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setMcpServerCustomHeadersRequestDescriptor = $convert.base64Decode(
    'CiBTZXRNY3BTZXJ2ZXJDdXN0b21IZWFkZXJzUmVxdWVzdBIbCglzZXJ2ZXJfaWQYASABKAlSCH'
    'NlcnZlcklkEmUKDmN1c3RvbV9oZWFkZXJzGAIgAygLMj4udHVyaW5nLnYxLlNldE1jcFNlcnZl'
    'ckN1c3RvbUhlYWRlcnNSZXF1ZXN0LkN1c3RvbUhlYWRlcnNFbnRyeVINY3VzdG9tSGVhZGVycx'
    'pAChJDdXN0b21IZWFkZXJzRW50cnkSEAoDa2V5GAEgASgJUgNrZXkSFAoFdmFsdWUYAiABKAlS'
    'BXZhbHVlOgI4AQ==');

@$core.Deprecated('Use setMcpServerOAuthConfigRequestDescriptor instead')
const SetMcpServerOAuthConfigRequest$json = {
  '1': 'SetMcpServerOAuthConfigRequest',
  '2': [
    {'1': 'server_id', '3': 1, '4': 1, '5': 9, '10': 'serverId'},
    {
      '1': 'oauth',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.McpOAuthConfigInput',
      '10': 'oauth'
    },
    {'1': 'clear', '3': 3, '4': 1, '5': 8, '10': 'clear'},
  ],
};

/// Descriptor for `SetMcpServerOAuthConfigRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setMcpServerOAuthConfigRequestDescriptor =
    $convert.base64Decode(
        'Ch5TZXRNY3BTZXJ2ZXJPQXV0aENvbmZpZ1JlcXVlc3QSGwoJc2VydmVyX2lkGAEgASgJUghzZX'
        'J2ZXJJZBI0CgVvYXV0aBgCIAEoCzIeLnR1cmluZy52MS5NY3BPQXV0aENvbmZpZ0lucHV0UgVv'
        'YXV0aBIUCgVjbGVhchgDIAEoCFIFY2xlYXI=');

@$core.Deprecated('Use reimportMcpJsonRequestDescriptor instead')
const ReimportMcpJsonRequest$json = {
  '1': 'ReimportMcpJsonRequest',
};

/// Descriptor for `ReimportMcpJsonRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List reimportMcpJsonRequestDescriptor =
    $convert.base64Decode('ChZSZWltcG9ydE1jcEpzb25SZXF1ZXN0');

@$core.Deprecated('Use reimportMcpJsonResponseDescriptor instead')
const ReimportMcpJsonResponse$json = {
  '1': 'ReimportMcpJsonResponse',
  '2': [
    {'1': 'imported', '3': 1, '4': 3, '5': 9, '10': 'imported'},
    {
      '1': 'unsupported',
      '3': 2,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.UnsupportedMcpServer',
      '10': 'unsupported'
    },
    {'1': 'skipped', '3': 3, '4': 3, '5': 9, '10': 'skipped'},
  ],
};

/// Descriptor for `ReimportMcpJsonResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List reimportMcpJsonResponseDescriptor = $convert.base64Decode(
    'ChdSZWltcG9ydE1jcEpzb25SZXNwb25zZRIaCghpbXBvcnRlZBgBIAMoCVIIaW1wb3J0ZWQSQQ'
    'oLdW5zdXBwb3J0ZWQYAiADKAsyHy50dXJpbmcudjEuVW5zdXBwb3J0ZWRNY3BTZXJ2ZXJSC3Vu'
    'c3VwcG9ydGVkEhgKB3NraXBwZWQYAyADKAlSB3NraXBwZWQ=');

@$core.Deprecated('Use rotateMcpServerTokenRequestDescriptor instead')
const RotateMcpServerTokenRequest$json = {
  '1': 'RotateMcpServerTokenRequest',
  '2': [
    {'1': 'server_id', '3': 1, '4': 1, '5': 9, '10': 'serverId'},
    {'1': 'bearer_token', '3': 2, '4': 1, '5': 9, '10': 'bearerToken'},
  ],
};

/// Descriptor for `RotateMcpServerTokenRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rotateMcpServerTokenRequestDescriptor =
    $convert.base64Decode(
        'ChtSb3RhdGVNY3BTZXJ2ZXJUb2tlblJlcXVlc3QSGwoJc2VydmVyX2lkGAEgASgJUghzZXJ2ZX'
        'JJZBIhCgxiZWFyZXJfdG9rZW4YAiABKAlSC2JlYXJlclRva2Vu');

@$core.Deprecated('Use callRegisteredMcpToolRequestDescriptor instead')
const CallRegisteredMcpToolRequest$json = {
  '1': 'CallRegisteredMcpToolRequest',
  '2': [
    {'1': 'server_id', '3': 1, '4': 1, '5': 9, '10': 'serverId'},
    {'1': 'run_id', '3': 2, '4': 1, '5': 9, '10': 'runId'},
    {'1': 'approval_id', '3': 3, '4': 1, '5': 9, '10': 'approvalId'},
    {'1': 'tool_name', '3': 4, '4': 1, '5': 9, '10': 'toolName'},
    {
      '1': 'args',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Struct',
      '10': 'args'
    },
    {
      '1': 'assignment_attempt_id',
      '3': 6,
      '4': 1,
      '5': 9,
      '10': 'assignmentAttemptId'
    },
    {'1': 'tool_call_id', '3': 7, '4': 1, '5': 9, '10': 'toolCallId'},
  ],
};

/// Descriptor for `CallRegisteredMcpToolRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List callRegisteredMcpToolRequestDescriptor = $convert.base64Decode(
    'ChxDYWxsUmVnaXN0ZXJlZE1jcFRvb2xSZXF1ZXN0EhsKCXNlcnZlcl9pZBgBIAEoCVIIc2Vydm'
    'VySWQSFQoGcnVuX2lkGAIgASgJUgVydW5JZBIfCgthcHByb3ZhbF9pZBgDIAEoCVIKYXBwcm92'
    'YWxJZBIbCgl0b29sX25hbWUYBCABKAlSCHRvb2xOYW1lEisKBGFyZ3MYBSABKAsyFy5nb29nbG'
    'UucHJvdG9idWYuU3RydWN0UgRhcmdzEjIKFWFzc2lnbm1lbnRfYXR0ZW1wdF9pZBgGIAEoCVIT'
    'YXNzaWdubWVudEF0dGVtcHRJZBIgCgx0b29sX2NhbGxfaWQYByABKAlSCnRvb2xDYWxsSWQ=');

@$core.Deprecated('Use callRegisteredMcpToolResponseDescriptor instead')
const CallRegisteredMcpToolResponse$json = {
  '1': 'CallRegisteredMcpToolResponse',
  '2': [
    {
      '1': 'result',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Struct',
      '10': 'result'
    },
  ],
};

/// Descriptor for `CallRegisteredMcpToolResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List callRegisteredMcpToolResponseDescriptor =
    $convert.base64Decode(
        'Ch1DYWxsUmVnaXN0ZXJlZE1jcFRvb2xSZXNwb25zZRIvCgZyZXN1bHQYASABKAsyFy5nb29nbG'
        'UucHJvdG9idWYuU3RydWN0UgZyZXN1bHQ=');

@$core.Deprecated('Use mcpRemoteOperationDescriptor instead')
const McpRemoteOperation$json = {
  '1': 'McpRemoteOperation',
  '2': [
    {'1': 'operation_id', '3': 1, '4': 1, '5': 9, '10': 'operationId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'parent_run_id', '3': 3, '4': 1, '5': 9, '10': 'parentRunId'},
    {'1': 'server_id', '3': 4, '4': 1, '5': 9, '10': 'serverId'},
    {'1': 'server_name', '3': 5, '4': 1, '5': 9, '10': 'serverName'},
    {'1': 'tool_name', '3': 6, '4': 1, '5': 9, '10': 'toolName'},
    {'1': 'endpoint_host', '3': 7, '4': 1, '5': 9, '10': 'endpointHost'},
    {
      '1': 'state',
      '3': 8,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.McpRemoteOperationState',
      '10': 'state'
    },
    {
      '1': 'cancel_state',
      '3': 9,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.McpRemoteOperationCancelState',
      '10': 'cancelState'
    },
    {
      '1': 'cancel_receipt_summary',
      '3': 10,
      '4': 1,
      '5': 9,
      '10': 'cancelReceiptSummary'
    },
    {'1': 'summary', '3': 11, '4': 1, '5': 9, '10': 'summary'},
    {'1': 'status_message', '3': 12, '4': 1, '5': 9, '10': 'statusMessage'},
    {'1': 'result_is_error', '3': 13, '4': 1, '5': 8, '10': 'resultIsError'},
    {'1': 'error_code', '3': 14, '4': 1, '5': 9, '10': 'errorCode'},
    {'1': 'joined', '3': 15, '4': 1, '5': 8, '10': 'joined'},
    {
      '1': 'continuation_run_id',
      '3': 16,
      '4': 1,
      '5': 9,
      '10': 'continuationRunId'
    },
    {'1': 'created_at', '3': 17, '4': 1, '5': 9, '10': 'createdAt'},
    {'1': 'updated_at', '3': 18, '4': 1, '5': 9, '10': 'updatedAt'},
    {'1': 'deadline_at', '3': 19, '4': 1, '5': 9, '10': 'deadlineAt'},
    {'1': 'finished_at', '3': 20, '4': 1, '5': 9, '10': 'finishedAt'},
  ],
};

/// Descriptor for `McpRemoteOperation`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List mcpRemoteOperationDescriptor = $convert.base64Decode(
    'ChJNY3BSZW1vdGVPcGVyYXRpb24SIQoMb3BlcmF0aW9uX2lkGAEgASgJUgtvcGVyYXRpb25JZB'
    'IdCgpzZXNzaW9uX2lkGAIgASgJUglzZXNzaW9uSWQSIgoNcGFyZW50X3J1bl9pZBgDIAEoCVIL'
    'cGFyZW50UnVuSWQSGwoJc2VydmVyX2lkGAQgASgJUghzZXJ2ZXJJZBIfCgtzZXJ2ZXJfbmFtZR'
    'gFIAEoCVIKc2VydmVyTmFtZRIbCgl0b29sX25hbWUYBiABKAlSCHRvb2xOYW1lEiMKDWVuZHBv'
    'aW50X2hvc3QYByABKAlSDGVuZHBvaW50SG9zdBI4CgVzdGF0ZRgIIAEoDjIiLnR1cmluZy52MS'
    '5NY3BSZW1vdGVPcGVyYXRpb25TdGF0ZVIFc3RhdGUSSwoMY2FuY2VsX3N0YXRlGAkgASgOMigu'
    'dHVyaW5nLnYxLk1jcFJlbW90ZU9wZXJhdGlvbkNhbmNlbFN0YXRlUgtjYW5jZWxTdGF0ZRI0Ch'
    'ZjYW5jZWxfcmVjZWlwdF9zdW1tYXJ5GAogASgJUhRjYW5jZWxSZWNlaXB0U3VtbWFyeRIYCgdz'
    'dW1tYXJ5GAsgASgJUgdzdW1tYXJ5EiUKDnN0YXR1c19tZXNzYWdlGAwgASgJUg1zdGF0dXNNZX'
    'NzYWdlEiYKD3Jlc3VsdF9pc19lcnJvchgNIAEoCFINcmVzdWx0SXNFcnJvchIdCgplcnJvcl9j'
    'b2RlGA4gASgJUgllcnJvckNvZGUSFgoGam9pbmVkGA8gASgIUgZqb2luZWQSLgoTY29udGludW'
    'F0aW9uX3J1bl9pZBgQIAEoCVIRY29udGludWF0aW9uUnVuSWQSHQoKY3JlYXRlZF9hdBgRIAEo'
    'CVIJY3JlYXRlZEF0Eh0KCnVwZGF0ZWRfYXQYEiABKAlSCXVwZGF0ZWRBdBIfCgtkZWFkbGluZV'
    '9hdBgTIAEoCVIKZGVhZGxpbmVBdBIfCgtmaW5pc2hlZF9hdBgUIAEoCVIKZmluaXNoZWRBdA==');

@$core.Deprecated('Use listRemoteOperationsRequestDescriptor instead')
const ListRemoteOperationsRequest$json = {
  '1': 'ListRemoteOperationsRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
  ],
};

/// Descriptor for `ListRemoteOperationsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listRemoteOperationsRequestDescriptor =
    $convert.base64Decode(
        'ChtMaXN0UmVtb3RlT3BlcmF0aW9uc1JlcXVlc3QSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2'
        'lvbklk');

@$core.Deprecated('Use listRemoteOperationsResponseDescriptor instead')
const ListRemoteOperationsResponse$json = {
  '1': 'ListRemoteOperationsResponse',
  '2': [
    {
      '1': 'operations',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.McpRemoteOperation',
      '10': 'operations'
    },
  ],
};

/// Descriptor for `ListRemoteOperationsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listRemoteOperationsResponseDescriptor =
    $convert.base64Decode(
        'ChxMaXN0UmVtb3RlT3BlcmF0aW9uc1Jlc3BvbnNlEj0KCm9wZXJhdGlvbnMYASADKAsyHS50dX'
        'JpbmcudjEuTWNwUmVtb3RlT3BlcmF0aW9uUgpvcGVyYXRpb25z');

@$core.Deprecated('Use getRemoteOperationRequestDescriptor instead')
const GetRemoteOperationRequest$json = {
  '1': 'GetRemoteOperationRequest',
  '2': [
    {'1': 'operation_id', '3': 1, '4': 1, '5': 9, '10': 'operationId'},
  ],
};

/// Descriptor for `GetRemoteOperationRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getRemoteOperationRequestDescriptor =
    $convert.base64Decode(
        'ChlHZXRSZW1vdGVPcGVyYXRpb25SZXF1ZXN0EiEKDG9wZXJhdGlvbl9pZBgBIAEoCVILb3Blcm'
        'F0aW9uSWQ=');

@$core.Deprecated('Use cancelRemoteOperationRequestDescriptor instead')
const CancelRemoteOperationRequest$json = {
  '1': 'CancelRemoteOperationRequest',
  '2': [
    {'1': 'operation_id', '3': 1, '4': 1, '5': 9, '10': 'operationId'},
  ],
};

/// Descriptor for `CancelRemoteOperationRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List cancelRemoteOperationRequestDescriptor =
    $convert.base64Decode(
        'ChxDYW5jZWxSZW1vdGVPcGVyYXRpb25SZXF1ZXN0EiEKDG9wZXJhdGlvbl9pZBgBIAEoCVILb3'
        'BlcmF0aW9uSWQ=');

@$core.Deprecated('Use cancelRemoteOperationResponseDescriptor instead')
const CancelRemoteOperationResponse$json = {
  '1': 'CancelRemoteOperationResponse',
  '2': [
    {
      '1': 'operation',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.McpRemoteOperation',
      '10': 'operation'
    },
    {'1': 'receipt_summary', '3': 2, '4': 1, '5': 9, '10': 'receiptSummary'},
  ],
};

/// Descriptor for `CancelRemoteOperationResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List cancelRemoteOperationResponseDescriptor =
    $convert.base64Decode(
        'Ch1DYW5jZWxSZW1vdGVPcGVyYXRpb25SZXNwb25zZRI7CglvcGVyYXRpb24YASABKAsyHS50dX'
        'JpbmcudjEuTWNwUmVtb3RlT3BlcmF0aW9uUglvcGVyYXRpb24SJwoPcmVjZWlwdF9zdW1tYXJ5'
        'GAIgASgJUg5yZWNlaXB0U3VtbWFyeQ==');

@$core.Deprecated('Use mcpRequestDescriptor instead')
const McpRequest$json = {
  '1': 'McpRequest',
  '2': [
    {'1': 'server_name', '3': 1, '4': 1, '5': 9, '10': 'serverName'},
    {'1': 'method', '3': 2, '4': 1, '5': 9, '10': 'method'},
    {
      '1': 'params',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Struct',
      '10': 'params'
    },
  ],
};

/// Descriptor for `McpRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List mcpRequestDescriptor = $convert.base64Decode(
    'CgpNY3BSZXF1ZXN0Eh8KC3NlcnZlcl9uYW1lGAEgASgJUgpzZXJ2ZXJOYW1lEhYKBm1ldGhvZB'
    'gCIAEoCVIGbWV0aG9kEi8KBnBhcmFtcxgDIAEoCzIXLmdvb2dsZS5wcm90b2J1Zi5TdHJ1Y3RS'
    'BnBhcmFtcw==');

@$core.Deprecated('Use mcpResultDescriptor instead')
const McpResult$json = {
  '1': 'McpResult',
  '2': [
    {
      '1': 'result',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Struct',
      '10': 'result'
    },
  ],
};

/// Descriptor for `McpResult`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List mcpResultDescriptor = $convert.base64Decode(
    'CglNY3BSZXN1bHQSLwoGcmVzdWx0GAEgASgLMhcuZ29vZ2xlLnByb3RvYnVmLlN0cnVjdFIGcm'
    'VzdWx0');
