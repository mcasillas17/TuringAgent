// This is a generated file - do not edit.
//
// Generated from turing/v1/inbound_mcp.proto.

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

@$core.Deprecated('Use inboundMcpScopeDescriptor instead')
const InboundMcpScope$json = {
  '1': 'InboundMcpScope',
  '2': [
    {'1': 'INBOUND_MCP_SCOPE_UNSPECIFIED', '2': 0},
    {'1': 'INBOUND_MCP_SCOPE_MEMORY_READ', '2': 1},
    {'1': 'INBOUND_MCP_SCOPE_MEMORY_PROPOSE', '2': 2},
    {'1': 'INBOUND_MCP_SCOPE_TASKS_SUBMIT', '2': 3},
    {'1': 'INBOUND_MCP_SCOPE_TASKS_READ', '2': 4},
    {'1': 'INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE', '2': 5},
    {'1': 'INBOUND_MCP_SCOPE_TEAM_READ', '2': 6},
    {'1': 'INBOUND_MCP_SCOPE_TEAM_DELEGATE', '2': 7},
    {'1': 'INBOUND_MCP_SCOPE_MEMORY_TRACES_READ', '2': 8},
  ],
};

/// Descriptor for `InboundMcpScope`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List inboundMcpScopeDescriptor = $convert.base64Decode(
    'Cg9JbmJvdW5kTWNwU2NvcGUSIQodSU5CT1VORF9NQ1BfU0NPUEVfVU5TUEVDSUZJRUQQABIhCh'
    '1JTkJPVU5EX01DUF9TQ09QRV9NRU1PUllfUkVBRBABEiQKIElOQk9VTkRfTUNQX1NDT1BFX01F'
    'TU9SWV9QUk9QT1NFEAISIgoeSU5CT1VORF9NQ1BfU0NPUEVfVEFTS1NfU1VCTUlUEAMSIAocSU'
    '5CT1VORF9NQ1BfU0NPUEVfVEFTS1NfUkVBRBAEEiYKIklOQk9VTkRfTUNQX1NDT1BFX0VWRU5U'
    'U19TVUJTQ1JJQkUQBRIfChtJTkJPVU5EX01DUF9TQ09QRV9URUFNX1JFQUQQBhIjCh9JTkJPVU'
    '5EX01DUF9TQ09QRV9URUFNX0RFTEVHQVRFEAcSKAokSU5CT1VORF9NQ1BfU0NPUEVfTUVNT1JZ'
    'X1RSQUNFU19SRUFEEAg=');

@$core.Deprecated('Use inboundMcpClientStatusDescriptor instead')
const InboundMcpClientStatus$json = {
  '1': 'InboundMcpClientStatus',
  '2': [
    {'1': 'INBOUND_MCP_CLIENT_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'INBOUND_MCP_CLIENT_STATUS_ACTIVE', '2': 1},
    {'1': 'INBOUND_MCP_CLIENT_STATUS_REVOKED', '2': 2},
  ],
};

/// Descriptor for `InboundMcpClientStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List inboundMcpClientStatusDescriptor = $convert.base64Decode(
    'ChZJbmJvdW5kTWNwQ2xpZW50U3RhdHVzEikKJUlOQk9VTkRfTUNQX0NMSUVOVF9TVEFUVVNfVU'
    '5TUEVDSUZJRUQQABIkCiBJTkJPVU5EX01DUF9DTElFTlRfU1RBVFVTX0FDVElWRRABEiUKIUlO'
    'Qk9VTkRfTUNQX0NMSUVOVF9TVEFUVVNfUkVWT0tFRBAC');

@$core.Deprecated('Use inboundMcpSubscriptionStatusDescriptor instead')
const InboundMcpSubscriptionStatus$json = {
  '1': 'InboundMcpSubscriptionStatus',
  '2': [
    {'1': 'INBOUND_MCP_SUBSCRIPTION_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'INBOUND_MCP_SUBSCRIPTION_STATUS_ACTIVE', '2': 1},
    {'1': 'INBOUND_MCP_SUBSCRIPTION_STATUS_REVOKED', '2': 2},
  ],
};

/// Descriptor for `InboundMcpSubscriptionStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List inboundMcpSubscriptionStatusDescriptor = $convert.base64Decode(
    'ChxJbmJvdW5kTWNwU3Vic2NyaXB0aW9uU3RhdHVzEi8KK0lOQk9VTkRfTUNQX1NVQlNDUklQVE'
    'lPTl9TVEFUVVNfVU5TUEVDSUZJRUQQABIqCiZJTkJPVU5EX01DUF9TVUJTQ1JJUFRJT05fU1RB'
    'VFVTX0FDVElWRRABEisKJ0lOQk9VTkRfTUNQX1NVQlNDUklQVElPTl9TVEFUVVNfUkVWT0tFRB'
    'AC');

@$core.Deprecated('Use inboundMcpAuthModeDescriptor instead')
const InboundMcpAuthMode$json = {
  '1': 'InboundMcpAuthMode',
  '2': [
    {'1': 'INBOUND_MCP_AUTH_MODE_UNSPECIFIED', '2': 0},
    {'1': 'INBOUND_MCP_AUTH_MODE_BEARER', '2': 1},
    {'1': 'INBOUND_MCP_AUTH_MODE_OAUTH_PUBLIC', '2': 2},
    {'1': 'INBOUND_MCP_AUTH_MODE_OAUTH_CONFIDENTIAL', '2': 3},
  ],
};

/// Descriptor for `InboundMcpAuthMode`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List inboundMcpAuthModeDescriptor = $convert.base64Decode(
    'ChJJbmJvdW5kTWNwQXV0aE1vZGUSJQohSU5CT1VORF9NQ1BfQVVUSF9NT0RFX1VOU1BFQ0lGSU'
    'VEEAASIAocSU5CT1VORF9NQ1BfQVVUSF9NT0RFX0JFQVJFUhABEiYKIklOQk9VTkRfTUNQX0FV'
    'VEhfTU9ERV9PQVVUSF9QVUJMSUMQAhIsCihJTkJPVU5EX01DUF9BVVRIX01PREVfT0FVVEhfQ0'
    '9ORklERU5USUFMEAM=');

@$core.Deprecated('Use inboundMcpOAuthRequestStatusDescriptor instead')
const InboundMcpOAuthRequestStatus$json = {
  '1': 'InboundMcpOAuthRequestStatus',
  '2': [
    {'1': 'INBOUND_MCP_OAUTH_REQUEST_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'INBOUND_MCP_OAUTH_REQUEST_STATUS_PENDING', '2': 1},
    {'1': 'INBOUND_MCP_OAUTH_REQUEST_STATUS_APPROVED', '2': 2},
    {'1': 'INBOUND_MCP_OAUTH_REQUEST_STATUS_DENIED', '2': 3},
    {'1': 'INBOUND_MCP_OAUTH_REQUEST_STATUS_EXPIRED', '2': 4},
  ],
};

/// Descriptor for `InboundMcpOAuthRequestStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List inboundMcpOAuthRequestStatusDescriptor = $convert.base64Decode(
    'ChxJbmJvdW5kTWNwT0F1dGhSZXF1ZXN0U3RhdHVzEjAKLElOQk9VTkRfTUNQX09BVVRIX1JFUV'
    'VFU1RfU1RBVFVTX1VOU1BFQ0lGSUVEEAASLAooSU5CT1VORF9NQ1BfT0FVVEhfUkVRVUVTVF9T'
    'VEFUVVNfUEVORElORxABEi0KKUlOQk9VTkRfTUNQX09BVVRIX1JFUVVFU1RfU1RBVFVTX0FQUF'
    'JPVkVEEAISKwonSU5CT1VORF9NQ1BfT0FVVEhfUkVRVUVTVF9TVEFUVVNfREVOSUVEEAMSLAoo'
    'SU5CT1VORF9NQ1BfT0FVVEhfUkVRVUVTVF9TVEFUVVNfRVhQSVJFRBAE');

@$core.Deprecated('Use inboundMcpClientDescriptor instead')
const InboundMcpClient$json = {
  '1': 'InboundMcpClient',
  '2': [
    {'1': 'client_id', '3': 1, '4': 1, '5': 9, '10': 'clientId'},
    {'1': 'name', '3': 2, '4': 1, '5': 9, '10': 'name'},
    {'1': 'token_hint', '3': 3, '4': 1, '5': 9, '10': 'tokenHint'},
    {
      '1': 'scopes',
      '3': 4,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.InboundMcpScope',
      '10': 'scopes'
    },
    {
      '1': 'allowed_session_ids',
      '3': 5,
      '4': 3,
      '5': 9,
      '10': 'allowedSessionIds'
    },
    {
      '1': 'status',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.InboundMcpClientStatus',
      '10': 'status'
    },
    {
      '1': 'created_at',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'updated_at',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
    {
      '1': 'revoked_at',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'revokedAt'
    },
    {
      '1': 'last_used_at',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'lastUsedAt'
    },
    {
      '1': 'active_subscription_count',
      '3': 11,
      '4': 1,
      '5': 5,
      '10': 'activeSubscriptionCount'
    },
    {
      '1': 'auth_mode',
      '3': 12,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.InboundMcpAuthMode',
      '10': 'authMode'
    },
    {'1': 'redirect_uris', '3': 13, '4': 3, '5': 9, '10': 'redirectUris'},
    {'1': 'egress_granted', '3': 14, '4': 1, '5': 8, '10': 'egressGranted'},
    {
      '1': 'max_response_bytes',
      '3': 15,
      '4': 1,
      '5': 5,
      '10': 'maxResponseBytes'
    },
    {'1': 'allowed_tools', '3': 16, '4': 3, '5': 9, '10': 'allowedTools'},
    {'1': 'host_profile', '3': 17, '4': 1, '5': 9, '10': 'hostProfile'},
  ],
};

/// Descriptor for `InboundMcpClient`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List inboundMcpClientDescriptor = $convert.base64Decode(
    'ChBJbmJvdW5kTWNwQ2xpZW50EhsKCWNsaWVudF9pZBgBIAEoCVIIY2xpZW50SWQSEgoEbmFtZR'
    'gCIAEoCVIEbmFtZRIdCgp0b2tlbl9oaW50GAMgASgJUgl0b2tlbkhpbnQSMgoGc2NvcGVzGAQg'
    'AygOMhoudHVyaW5nLnYxLkluYm91bmRNY3BTY29wZVIGc2NvcGVzEi4KE2FsbG93ZWRfc2Vzc2'
    'lvbl9pZHMYBSADKAlSEWFsbG93ZWRTZXNzaW9uSWRzEjkKBnN0YXR1cxgGIAEoDjIhLnR1cmlu'
    'Zy52MS5JbmJvdW5kTWNwQ2xpZW50U3RhdHVzUgZzdGF0dXMSOQoKY3JlYXRlZF9hdBgHIAEoCz'
    'IaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCWNyZWF0ZWRBdBI5Cgp1cGRhdGVkX2F0GAgg'
    'ASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJdXBkYXRlZEF0EjkKCnJldm9rZWRfYX'
    'QYCSABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUglyZXZva2VkQXQSPAoMbGFzdF91'
    'c2VkX2F0GAogASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIKbGFzdFVzZWRBdBI6Ch'
    'lhY3RpdmVfc3Vic2NyaXB0aW9uX2NvdW50GAsgASgFUhdhY3RpdmVTdWJzY3JpcHRpb25Db3Vu'
    'dBI6CglhdXRoX21vZGUYDCABKA4yHS50dXJpbmcudjEuSW5ib3VuZE1jcEF1dGhNb2RlUghhdX'
    'RoTW9kZRIjCg1yZWRpcmVjdF91cmlzGA0gAygJUgxyZWRpcmVjdFVyaXMSJQoOZWdyZXNzX2dy'
    'YW50ZWQYDiABKAhSDWVncmVzc0dyYW50ZWQSLAoSbWF4X3Jlc3BvbnNlX2J5dGVzGA8gASgFUh'
    'BtYXhSZXNwb25zZUJ5dGVzEiMKDWFsbG93ZWRfdG9vbHMYECADKAlSDGFsbG93ZWRUb29scxIh'
    'Cgxob3N0X3Byb2ZpbGUYESABKAlSC2hvc3RQcm9maWxl');

@$core.Deprecated('Use inboundMcpOAuthRequestDescriptor instead')
const InboundMcpOAuthRequest$json = {
  '1': 'InboundMcpOAuthRequest',
  '2': [
    {'1': 'request_id', '3': 1, '4': 1, '5': 9, '10': 'requestId'},
    {'1': 'client_id', '3': 2, '4': 1, '5': 9, '10': 'clientId'},
    {'1': 'client_name', '3': 3, '4': 1, '5': 9, '10': 'clientName'},
    {'1': 'redirect_uri', '3': 4, '4': 1, '5': 9, '10': 'redirectUri'},
    {
      '1': 'requested_scopes',
      '3': 5,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.InboundMcpScope',
      '10': 'requestedScopes'
    },
    {
      '1': 'approved_scopes',
      '3': 6,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.InboundMcpScope',
      '10': 'approvedScopes'
    },
    {'1': 'resource', '3': 7, '4': 1, '5': 9, '10': 'resource'},
    {
      '1': 'status',
      '3': 8,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.InboundMcpOAuthRequestStatus',
      '10': 'status'
    },
    {
      '1': 'expires_at',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'expiresAt'
    },
    {
      '1': 'decided_at',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'decidedAt'
    },
    {
      '1': 'created_at',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
  ],
};

/// Descriptor for `InboundMcpOAuthRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List inboundMcpOAuthRequestDescriptor = $convert.base64Decode(
    'ChZJbmJvdW5kTWNwT0F1dGhSZXF1ZXN0Eh0KCnJlcXVlc3RfaWQYASABKAlSCXJlcXVlc3RJZB'
    'IbCgljbGllbnRfaWQYAiABKAlSCGNsaWVudElkEh8KC2NsaWVudF9uYW1lGAMgASgJUgpjbGll'
    'bnROYW1lEiEKDHJlZGlyZWN0X3VyaRgEIAEoCVILcmVkaXJlY3RVcmkSRQoQcmVxdWVzdGVkX3'
    'Njb3BlcxgFIAMoDjIaLnR1cmluZy52MS5JbmJvdW5kTWNwU2NvcGVSD3JlcXVlc3RlZFNjb3Bl'
    'cxJDCg9hcHByb3ZlZF9zY29wZXMYBiADKA4yGi50dXJpbmcudjEuSW5ib3VuZE1jcFNjb3BlUg'
    '5hcHByb3ZlZFNjb3BlcxIaCghyZXNvdXJjZRgHIAEoCVIIcmVzb3VyY2USPwoGc3RhdHVzGAgg'
    'ASgOMicudHVyaW5nLnYxLkluYm91bmRNY3BPQXV0aFJlcXVlc3RTdGF0dXNSBnN0YXR1cxI5Cg'
    'pleHBpcmVzX2F0GAkgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJZXhwaXJlc0F0'
    'EjkKCmRlY2lkZWRfYXQYCiABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUglkZWNpZG'
    'VkQXQSOQoKY3JlYXRlZF9hdBgLIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCWNy'
    'ZWF0ZWRBdA==');

@$core.Deprecated('Use inboundMcpEventSubscriptionDescriptor instead')
const InboundMcpEventSubscription$json = {
  '1': 'InboundMcpEventSubscription',
  '2': [
    {'1': 'subscription_id', '3': 1, '4': 1, '5': 9, '10': 'subscriptionId'},
    {'1': 'client_id', '3': 2, '4': 1, '5': 9, '10': 'clientId'},
    {'1': 'event_name', '3': 3, '4': 1, '5': 9, '10': 'eventName'},
    {'1': 'callback_url', '3': 4, '4': 1, '5': 9, '10': 'callbackUrl'},
    {
      '1': 'status',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.InboundMcpSubscriptionStatus',
      '10': 'status'
    },
    {
      '1': 'expires_at',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'expiresAt'
    },
    {
      '1': 'created_at',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'updated_at',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
  ],
};

/// Descriptor for `InboundMcpEventSubscription`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List inboundMcpEventSubscriptionDescriptor = $convert.base64Decode(
    'ChtJbmJvdW5kTWNwRXZlbnRTdWJzY3JpcHRpb24SJwoPc3Vic2NyaXB0aW9uX2lkGAEgASgJUg'
    '5zdWJzY3JpcHRpb25JZBIbCgljbGllbnRfaWQYAiABKAlSCGNsaWVudElkEh0KCmV2ZW50X25h'
    'bWUYAyABKAlSCWV2ZW50TmFtZRIhCgxjYWxsYmFja191cmwYBCABKAlSC2NhbGxiYWNrVXJsEj'
    '8KBnN0YXR1cxgFIAEoDjInLnR1cmluZy52MS5JbmJvdW5kTWNwU3Vic2NyaXB0aW9uU3RhdHVz'
    'UgZzdGF0dXMSOQoKZXhwaXJlc19hdBgGIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbX'
    'BSCWV4cGlyZXNBdBI5CgpjcmVhdGVkX2F0GAcgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVz'
    'dGFtcFIJY3JlYXRlZEF0EjkKCnVwZGF0ZWRfYXQYCCABKAsyGi5nb29nbGUucHJvdG9idWYuVG'
    'ltZXN0YW1wUgl1cGRhdGVkQXQ=');

@$core.Deprecated('Use createInboundMcpClientRequestDescriptor instead')
const CreateInboundMcpClientRequest$json = {
  '1': 'CreateInboundMcpClientRequest',
  '2': [
    {'1': 'name', '3': 1, '4': 1, '5': 9, '10': 'name'},
    {
      '1': 'scopes',
      '3': 2,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.InboundMcpScope',
      '10': 'scopes'
    },
    {
      '1': 'allowed_session_ids',
      '3': 3,
      '4': 3,
      '5': 9,
      '10': 'allowedSessionIds'
    },
    {'1': 'redirect_uris', '3': 4, '4': 3, '5': 9, '10': 'redirectUris'},
    {
      '1': 'egress_granted',
      '3': 5,
      '4': 1,
      '5': 8,
      '9': 0,
      '10': 'egressGranted',
      '17': true
    },
    {
      '1': 'max_response_bytes',
      '3': 6,
      '4': 1,
      '5': 5,
      '10': 'maxResponseBytes'
    },
    {'1': 'allowed_tools', '3': 7, '4': 3, '5': 9, '10': 'allowedTools'},
    {'1': 'host_profile', '3': 8, '4': 1, '5': 9, '10': 'hostProfile'},
  ],
  '8': [
    {'1': '_egress_granted'},
  ],
};

/// Descriptor for `CreateInboundMcpClientRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createInboundMcpClientRequestDescriptor = $convert.base64Decode(
    'Ch1DcmVhdGVJbmJvdW5kTWNwQ2xpZW50UmVxdWVzdBISCgRuYW1lGAEgASgJUgRuYW1lEjIKBn'
    'Njb3BlcxgCIAMoDjIaLnR1cmluZy52MS5JbmJvdW5kTWNwU2NvcGVSBnNjb3BlcxIuChNhbGxv'
    'd2VkX3Nlc3Npb25faWRzGAMgAygJUhFhbGxvd2VkU2Vzc2lvbklkcxIjCg1yZWRpcmVjdF91cm'
    'lzGAQgAygJUgxyZWRpcmVjdFVyaXMSKgoOZWdyZXNzX2dyYW50ZWQYBSABKAhIAFINZWdyZXNz'
    'R3JhbnRlZIgBARIsChJtYXhfcmVzcG9uc2VfYnl0ZXMYBiABKAVSEG1heFJlc3BvbnNlQnl0ZX'
    'MSIwoNYWxsb3dlZF90b29scxgHIAMoCVIMYWxsb3dlZFRvb2xzEiEKDGhvc3RfcHJvZmlsZRgI'
    'IAEoCVILaG9zdFByb2ZpbGVCEQoPX2VncmVzc19ncmFudGVk');

@$core.Deprecated('Use createInboundMcpClientResponseDescriptor instead')
const CreateInboundMcpClientResponse$json = {
  '1': 'CreateInboundMcpClientResponse',
  '2': [
    {
      '1': 'client',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.InboundMcpClient',
      '10': 'client'
    },
    {'1': 'bearer_token', '3': 2, '4': 1, '5': 9, '10': 'bearerToken'},
  ],
};

/// Descriptor for `CreateInboundMcpClientResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createInboundMcpClientResponseDescriptor =
    $convert.base64Decode(
        'Ch5DcmVhdGVJbmJvdW5kTWNwQ2xpZW50UmVzcG9uc2USMwoGY2xpZW50GAEgASgLMhsudHVyaW'
        '5nLnYxLkluYm91bmRNY3BDbGllbnRSBmNsaWVudBIhCgxiZWFyZXJfdG9rZW4YAiABKAlSC2Jl'
        'YXJlclRva2Vu');

@$core.Deprecated('Use listInboundMcpClientsRequestDescriptor instead')
const ListInboundMcpClientsRequest$json = {
  '1': 'ListInboundMcpClientsRequest',
};

/// Descriptor for `ListInboundMcpClientsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listInboundMcpClientsRequestDescriptor =
    $convert.base64Decode('ChxMaXN0SW5ib3VuZE1jcENsaWVudHNSZXF1ZXN0');

@$core.Deprecated('Use listInboundMcpClientsResponseDescriptor instead')
const ListInboundMcpClientsResponse$json = {
  '1': 'ListInboundMcpClientsResponse',
  '2': [
    {
      '1': 'clients',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.InboundMcpClient',
      '10': 'clients'
    },
  ],
};

/// Descriptor for `ListInboundMcpClientsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listInboundMcpClientsResponseDescriptor =
    $convert.base64Decode(
        'Ch1MaXN0SW5ib3VuZE1jcENsaWVudHNSZXNwb25zZRI1CgdjbGllbnRzGAEgAygLMhsudHVyaW'
        '5nLnYxLkluYm91bmRNY3BDbGllbnRSB2NsaWVudHM=');

@$core.Deprecated('Use getInboundMcpClientRequestDescriptor instead')
const GetInboundMcpClientRequest$json = {
  '1': 'GetInboundMcpClientRequest',
  '2': [
    {'1': 'client_id', '3': 1, '4': 1, '5': 9, '10': 'clientId'},
  ],
};

/// Descriptor for `GetInboundMcpClientRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getInboundMcpClientRequestDescriptor =
    $convert.base64Decode(
        'ChpHZXRJbmJvdW5kTWNwQ2xpZW50UmVxdWVzdBIbCgljbGllbnRfaWQYASABKAlSCGNsaWVudE'
        'lk');

@$core.Deprecated('Use updateInboundMcpClientScopesRequestDescriptor instead')
const UpdateInboundMcpClientScopesRequest$json = {
  '1': 'UpdateInboundMcpClientScopesRequest',
  '2': [
    {'1': 'client_id', '3': 1, '4': 1, '5': 9, '10': 'clientId'},
    {
      '1': 'scopes',
      '3': 2,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.InboundMcpScope',
      '10': 'scopes'
    },
    {
      '1': 'allowed_session_ids',
      '3': 3,
      '4': 3,
      '5': 9,
      '10': 'allowedSessionIds'
    },
  ],
};

/// Descriptor for `UpdateInboundMcpClientScopesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateInboundMcpClientScopesRequestDescriptor =
    $convert.base64Decode(
        'CiNVcGRhdGVJbmJvdW5kTWNwQ2xpZW50U2NvcGVzUmVxdWVzdBIbCgljbGllbnRfaWQYASABKA'
        'lSCGNsaWVudElkEjIKBnNjb3BlcxgCIAMoDjIaLnR1cmluZy52MS5JbmJvdW5kTWNwU2NvcGVS'
        'BnNjb3BlcxIuChNhbGxvd2VkX3Nlc3Npb25faWRzGAMgAygJUhFhbGxvd2VkU2Vzc2lvbklkcw'
        '==');

@$core.Deprecated(
    'Use updateInboundMcpClientEgressPolicyRequestDescriptor instead')
const UpdateInboundMcpClientEgressPolicyRequest$json = {
  '1': 'UpdateInboundMcpClientEgressPolicyRequest',
  '2': [
    {'1': 'client_id', '3': 1, '4': 1, '5': 9, '10': 'clientId'},
    {'1': 'egress_granted', '3': 2, '4': 1, '5': 8, '10': 'egressGranted'},
    {
      '1': 'max_response_bytes',
      '3': 3,
      '4': 1,
      '5': 5,
      '10': 'maxResponseBytes'
    },
    {'1': 'allowed_tools', '3': 4, '4': 3, '5': 9, '10': 'allowedTools'},
    {'1': 'redirect_uris', '3': 5, '4': 3, '5': 9, '10': 'redirectUris'},
    {
      '1': 'replace_allowed_tools',
      '3': 6,
      '4': 1,
      '5': 8,
      '10': 'replaceAllowedTools'
    },
    {
      '1': 'replace_redirect_uris',
      '3': 7,
      '4': 1,
      '5': 8,
      '10': 'replaceRedirectUris'
    },
  ],
};

/// Descriptor for `UpdateInboundMcpClientEgressPolicyRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateInboundMcpClientEgressPolicyRequestDescriptor = $convert.base64Decode(
    'CilVcGRhdGVJbmJvdW5kTWNwQ2xpZW50RWdyZXNzUG9saWN5UmVxdWVzdBIbCgljbGllbnRfaW'
    'QYASABKAlSCGNsaWVudElkEiUKDmVncmVzc19ncmFudGVkGAIgASgIUg1lZ3Jlc3NHcmFudGVk'
    'EiwKEm1heF9yZXNwb25zZV9ieXRlcxgDIAEoBVIQbWF4UmVzcG9uc2VCeXRlcxIjCg1hbGxvd2'
    'VkX3Rvb2xzGAQgAygJUgxhbGxvd2VkVG9vbHMSIwoNcmVkaXJlY3RfdXJpcxgFIAMoCVIMcmVk'
    'aXJlY3RVcmlzEjIKFXJlcGxhY2VfYWxsb3dlZF90b29scxgGIAEoCFITcmVwbGFjZUFsbG93ZW'
    'RUb29scxIyChVyZXBsYWNlX3JlZGlyZWN0X3VyaXMYByABKAhSE3JlcGxhY2VSZWRpcmVjdFVy'
    'aXM=');

@$core.Deprecated('Use rotateInboundMcpClientTokenRequestDescriptor instead')
const RotateInboundMcpClientTokenRequest$json = {
  '1': 'RotateInboundMcpClientTokenRequest',
  '2': [
    {'1': 'client_id', '3': 1, '4': 1, '5': 9, '10': 'clientId'},
  ],
};

/// Descriptor for `RotateInboundMcpClientTokenRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rotateInboundMcpClientTokenRequestDescriptor =
    $convert.base64Decode(
        'CiJSb3RhdGVJbmJvdW5kTWNwQ2xpZW50VG9rZW5SZXF1ZXN0EhsKCWNsaWVudF9pZBgBIAEoCV'
        'IIY2xpZW50SWQ=');

@$core.Deprecated('Use rotateInboundMcpClientTokenResponseDescriptor instead')
const RotateInboundMcpClientTokenResponse$json = {
  '1': 'RotateInboundMcpClientTokenResponse',
  '2': [
    {
      '1': 'client',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.InboundMcpClient',
      '10': 'client'
    },
    {'1': 'bearer_token', '3': 2, '4': 1, '5': 9, '10': 'bearerToken'},
  ],
};

/// Descriptor for `RotateInboundMcpClientTokenResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rotateInboundMcpClientTokenResponseDescriptor =
    $convert.base64Decode(
        'CiNSb3RhdGVJbmJvdW5kTWNwQ2xpZW50VG9rZW5SZXNwb25zZRIzCgZjbGllbnQYASABKAsyGy'
        '50dXJpbmcudjEuSW5ib3VuZE1jcENsaWVudFIGY2xpZW50EiEKDGJlYXJlcl90b2tlbhgCIAEo'
        'CVILYmVhcmVyVG9rZW4=');

@$core.Deprecated('Use revokeInboundMcpClientRequestDescriptor instead')
const RevokeInboundMcpClientRequest$json = {
  '1': 'RevokeInboundMcpClientRequest',
  '2': [
    {'1': 'client_id', '3': 1, '4': 1, '5': 9, '10': 'clientId'},
  ],
};

/// Descriptor for `RevokeInboundMcpClientRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List revokeInboundMcpClientRequestDescriptor =
    $convert.base64Decode(
        'Ch1SZXZva2VJbmJvdW5kTWNwQ2xpZW50UmVxdWVzdBIbCgljbGllbnRfaWQYASABKAlSCGNsaW'
        'VudElk');

@$core.Deprecated('Use deleteInboundMcpClientRequestDescriptor instead')
const DeleteInboundMcpClientRequest$json = {
  '1': 'DeleteInboundMcpClientRequest',
  '2': [
    {'1': 'client_id', '3': 1, '4': 1, '5': 9, '10': 'clientId'},
  ],
};

/// Descriptor for `DeleteInboundMcpClientRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteInboundMcpClientRequestDescriptor =
    $convert.base64Decode(
        'Ch1EZWxldGVJbmJvdW5kTWNwQ2xpZW50UmVxdWVzdBIbCgljbGllbnRfaWQYASABKAlSCGNsaW'
        'VudElk');

@$core.Deprecated('Use deleteInboundMcpClientResponseDescriptor instead')
const DeleteInboundMcpClientResponse$json = {
  '1': 'DeleteInboundMcpClientResponse',
};

/// Descriptor for `DeleteInboundMcpClientResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteInboundMcpClientResponseDescriptor =
    $convert.base64Decode('Ch5EZWxldGVJbmJvdW5kTWNwQ2xpZW50UmVzcG9uc2U=');

@$core
    .Deprecated('Use listInboundMcpEventSubscriptionsRequestDescriptor instead')
const ListInboundMcpEventSubscriptionsRequest$json = {
  '1': 'ListInboundMcpEventSubscriptionsRequest',
  '2': [
    {'1': 'client_id', '3': 1, '4': 1, '5': 9, '10': 'clientId'},
  ],
};

/// Descriptor for `ListInboundMcpEventSubscriptionsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listInboundMcpEventSubscriptionsRequestDescriptor =
    $convert.base64Decode(
        'CidMaXN0SW5ib3VuZE1jcEV2ZW50U3Vic2NyaXB0aW9uc1JlcXVlc3QSGwoJY2xpZW50X2lkGA'
        'EgASgJUghjbGllbnRJZA==');

@$core.Deprecated(
    'Use listInboundMcpEventSubscriptionsResponseDescriptor instead')
const ListInboundMcpEventSubscriptionsResponse$json = {
  '1': 'ListInboundMcpEventSubscriptionsResponse',
  '2': [
    {
      '1': 'subscriptions',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.InboundMcpEventSubscription',
      '10': 'subscriptions'
    },
  ],
};

/// Descriptor for `ListInboundMcpEventSubscriptionsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listInboundMcpEventSubscriptionsResponseDescriptor =
    $convert.base64Decode(
        'CihMaXN0SW5ib3VuZE1jcEV2ZW50U3Vic2NyaXB0aW9uc1Jlc3BvbnNlEkwKDXN1YnNjcmlwdG'
        'lvbnMYASADKAsyJi50dXJpbmcudjEuSW5ib3VuZE1jcEV2ZW50U3Vic2NyaXB0aW9uUg1zdWJz'
        'Y3JpcHRpb25z');

@$core.Deprecated(
    'Use revokeInboundMcpEventSubscriptionRequestDescriptor instead')
const RevokeInboundMcpEventSubscriptionRequest$json = {
  '1': 'RevokeInboundMcpEventSubscriptionRequest',
  '2': [
    {'1': 'subscription_id', '3': 1, '4': 1, '5': 9, '10': 'subscriptionId'},
  ],
};

/// Descriptor for `RevokeInboundMcpEventSubscriptionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List revokeInboundMcpEventSubscriptionRequestDescriptor =
    $convert.base64Decode(
        'CihSZXZva2VJbmJvdW5kTWNwRXZlbnRTdWJzY3JpcHRpb25SZXF1ZXN0EicKD3N1YnNjcmlwdG'
        'lvbl9pZBgBIAEoCVIOc3Vic2NyaXB0aW9uSWQ=');

@$core.Deprecated(
    'Use revokeInboundMcpEventSubscriptionResponseDescriptor instead')
const RevokeInboundMcpEventSubscriptionResponse$json = {
  '1': 'RevokeInboundMcpEventSubscriptionResponse',
};

/// Descriptor for `RevokeInboundMcpEventSubscriptionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List
    revokeInboundMcpEventSubscriptionResponseDescriptor = $convert.base64Decode(
        'CilSZXZva2VJbmJvdW5kTWNwRXZlbnRTdWJzY3JpcHRpb25SZXNwb25zZQ==');

@$core.Deprecated('Use listInboundMcpOAuthRequestsRequestDescriptor instead')
const ListInboundMcpOAuthRequestsRequest$json = {
  '1': 'ListInboundMcpOAuthRequestsRequest',
  '2': [
    {'1': 'client_id', '3': 1, '4': 1, '5': 9, '10': 'clientId'},
  ],
};

/// Descriptor for `ListInboundMcpOAuthRequestsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listInboundMcpOAuthRequestsRequestDescriptor =
    $convert.base64Decode(
        'CiJMaXN0SW5ib3VuZE1jcE9BdXRoUmVxdWVzdHNSZXF1ZXN0EhsKCWNsaWVudF9pZBgBIAEoCV'
        'IIY2xpZW50SWQ=');

@$core.Deprecated('Use listInboundMcpOAuthRequestsResponseDescriptor instead')
const ListInboundMcpOAuthRequestsResponse$json = {
  '1': 'ListInboundMcpOAuthRequestsResponse',
  '2': [
    {
      '1': 'requests',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.InboundMcpOAuthRequest',
      '10': 'requests'
    },
  ],
};

/// Descriptor for `ListInboundMcpOAuthRequestsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listInboundMcpOAuthRequestsResponseDescriptor =
    $convert.base64Decode(
        'CiNMaXN0SW5ib3VuZE1jcE9BdXRoUmVxdWVzdHNSZXNwb25zZRI9CghyZXF1ZXN0cxgBIAMoCz'
        'IhLnR1cmluZy52MS5JbmJvdW5kTWNwT0F1dGhSZXF1ZXN0UghyZXF1ZXN0cw==');

@$core.Deprecated('Use approveInboundMcpOAuthRequestRequestDescriptor instead')
const ApproveInboundMcpOAuthRequestRequest$json = {
  '1': 'ApproveInboundMcpOAuthRequestRequest',
  '2': [
    {'1': 'request_id', '3': 1, '4': 1, '5': 9, '10': 'requestId'},
    {
      '1': 'approved_scopes',
      '3': 2,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.InboundMcpScope',
      '10': 'approvedScopes'
    },
    {
      '1': 'allowed_session_ids',
      '3': 3,
      '4': 3,
      '5': 9,
      '10': 'allowedSessionIds'
    },
    {'1': 'egress_granted', '3': 4, '4': 1, '5': 8, '10': 'egressGranted'},
    {
      '1': 'max_response_bytes',
      '3': 5,
      '4': 1,
      '5': 5,
      '10': 'maxResponseBytes'
    },
    {'1': 'allowed_tools', '3': 6, '4': 3, '5': 9, '10': 'allowedTools'},
    {
      '1': 'replace_allowed_tools',
      '3': 7,
      '4': 1,
      '5': 8,
      '10': 'replaceAllowedTools'
    },
  ],
};

/// Descriptor for `ApproveInboundMcpOAuthRequestRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List approveInboundMcpOAuthRequestRequestDescriptor = $convert.base64Decode(
    'CiRBcHByb3ZlSW5ib3VuZE1jcE9BdXRoUmVxdWVzdFJlcXVlc3QSHQoKcmVxdWVzdF9pZBgBIA'
    'EoCVIJcmVxdWVzdElkEkMKD2FwcHJvdmVkX3Njb3BlcxgCIAMoDjIaLnR1cmluZy52MS5JbmJv'
    'dW5kTWNwU2NvcGVSDmFwcHJvdmVkU2NvcGVzEi4KE2FsbG93ZWRfc2Vzc2lvbl9pZHMYAyADKA'
    'lSEWFsbG93ZWRTZXNzaW9uSWRzEiUKDmVncmVzc19ncmFudGVkGAQgASgIUg1lZ3Jlc3NHcmFu'
    'dGVkEiwKEm1heF9yZXNwb25zZV9ieXRlcxgFIAEoBVIQbWF4UmVzcG9uc2VCeXRlcxIjCg1hbG'
    'xvd2VkX3Rvb2xzGAYgAygJUgxhbGxvd2VkVG9vbHMSMgoVcmVwbGFjZV9hbGxvd2VkX3Rvb2xz'
    'GAcgASgIUhNyZXBsYWNlQWxsb3dlZFRvb2xz');

@$core.Deprecated('Use approveInboundMcpOAuthRequestResponseDescriptor instead')
const ApproveInboundMcpOAuthRequestResponse$json = {
  '1': 'ApproveInboundMcpOAuthRequestResponse',
  '2': [
    {
      '1': 'request',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.InboundMcpOAuthRequest',
      '10': 'request'
    },
    {
      '1': 'authorization_code',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'authorizationCode'
    },
    {'1': 'callback_url', '3': 3, '4': 1, '5': 9, '10': 'callbackUrl'},
  ],
};

/// Descriptor for `ApproveInboundMcpOAuthRequestResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List approveInboundMcpOAuthRequestResponseDescriptor =
    $convert.base64Decode(
        'CiVBcHByb3ZlSW5ib3VuZE1jcE9BdXRoUmVxdWVzdFJlc3BvbnNlEjsKB3JlcXVlc3QYASABKA'
        'syIS50dXJpbmcudjEuSW5ib3VuZE1jcE9BdXRoUmVxdWVzdFIHcmVxdWVzdBItChJhdXRob3Jp'
        'emF0aW9uX2NvZGUYAiABKAlSEWF1dGhvcml6YXRpb25Db2RlEiEKDGNhbGxiYWNrX3VybBgDIA'
        'EoCVILY2FsbGJhY2tVcmw=');

@$core.Deprecated('Use denyInboundMcpOAuthRequestRequestDescriptor instead')
const DenyInboundMcpOAuthRequestRequest$json = {
  '1': 'DenyInboundMcpOAuthRequestRequest',
  '2': [
    {'1': 'request_id', '3': 1, '4': 1, '5': 9, '10': 'requestId'},
  ],
};

/// Descriptor for `DenyInboundMcpOAuthRequestRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List denyInboundMcpOAuthRequestRequestDescriptor =
    $convert.base64Decode(
        'CiFEZW55SW5ib3VuZE1jcE9BdXRoUmVxdWVzdFJlcXVlc3QSHQoKcmVxdWVzdF9pZBgBIAEoCV'
        'IJcmVxdWVzdElk');
