// This is a generated file - do not edit.
//
// Generated from turing/v1/inbound_a2a.proto.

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

@$core.Deprecated('Use inboundA2aScopeDescriptor instead')
const InboundA2aScope$json = {
  '1': 'InboundA2aScope',
  '2': [
    {'1': 'INBOUND_A2A_SCOPE_UNSPECIFIED', '2': 0},
    {'1': 'INBOUND_A2A_SCOPE_CARD_READ', '2': 1},
    {'1': 'INBOUND_A2A_SCOPE_TASKS_SUBMIT', '2': 2},
    {'1': 'INBOUND_A2A_SCOPE_TASKS_READ', '2': 3},
    {'1': 'INBOUND_A2A_SCOPE_TASKS_CANCEL', '2': 4},
  ],
};

/// Descriptor for `InboundA2aScope`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List inboundA2aScopeDescriptor = $convert.base64Decode(
    'Cg9JbmJvdW5kQTJhU2NvcGUSIQodSU5CT1VORF9BMkFfU0NPUEVfVU5TUEVDSUZJRUQQABIfCh'
    'tJTkJPVU5EX0EyQV9TQ09QRV9DQVJEX1JFQUQQARIiCh5JTkJPVU5EX0EyQV9TQ09QRV9UQVNL'
    'U19TVUJNSVQQAhIgChxJTkJPVU5EX0EyQV9TQ09QRV9UQVNLU19SRUFEEAMSIgoeSU5CT1VORF'
    '9BMkFfU0NPUEVfVEFTS1NfQ0FOQ0VMEAQ=');

@$core.Deprecated('Use inboundA2aPeerStatusDescriptor instead')
const InboundA2aPeerStatus$json = {
  '1': 'InboundA2aPeerStatus',
  '2': [
    {'1': 'INBOUND_A2A_PEER_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'INBOUND_A2A_PEER_STATUS_ACTIVE', '2': 1},
    {'1': 'INBOUND_A2A_PEER_STATUS_REVOKED', '2': 2},
  ],
};

/// Descriptor for `InboundA2aPeerStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List inboundA2aPeerStatusDescriptor = $convert.base64Decode(
    'ChRJbmJvdW5kQTJhUGVlclN0YXR1cxInCiNJTkJPVU5EX0EyQV9QRUVSX1NUQVRVU19VTlNQRU'
    'NJRklFRBAAEiIKHklOQk9VTkRfQTJBX1BFRVJfU1RBVFVTX0FDVElWRRABEiMKH0lOQk9VTkRf'
    'QTJBX1BFRVJfU1RBVFVTX1JFVk9LRUQQAg==');

@$core.Deprecated('Use inboundA2aPeerDescriptor instead')
const InboundA2aPeer$json = {
  '1': 'InboundA2aPeer',
  '2': [
    {'1': 'peer_id', '3': 1, '4': 1, '5': 9, '10': 'peerId'},
    {'1': 'name', '3': 2, '4': 1, '5': 9, '10': 'name'},
    {'1': 'token_hint', '3': 3, '4': 1, '5': 9, '10': 'tokenHint'},
    {
      '1': 'scopes',
      '3': 4,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.InboundA2aScope',
      '10': 'scopes'
    },
    {
      '1': 'allowed_session_ids',
      '3': 5,
      '4': 3,
      '5': 9,
      '10': 'allowedSessionIds'
    },
    {'1': 'allowed_tools', '3': 6, '4': 3, '5': 9, '10': 'allowedTools'},
    {'1': 'allowed_skills', '3': 7, '4': 3, '5': 9, '10': 'allowedSkills'},
    {
      '1': 'max_requests_per_minute',
      '3': 8,
      '4': 1,
      '5': 5,
      '10': 'maxRequestsPerMinute'
    },
    {
      '1': 'max_response_bytes',
      '3': 9,
      '4': 1,
      '5': 5,
      '10': 'maxResponseBytes'
    },
    {
      '1': 'status',
      '3': 10,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.InboundA2aPeerStatus',
      '10': 'status'
    },
    {
      '1': 'created_at',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'updated_at',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
    {
      '1': 'revoked_at',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'revokedAt'
    },
    {
      '1': 'last_used_at',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'lastUsedAt'
    },
  ],
};

/// Descriptor for `InboundA2aPeer`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List inboundA2aPeerDescriptor = $convert.base64Decode(
    'Cg5JbmJvdW5kQTJhUGVlchIXCgdwZWVyX2lkGAEgASgJUgZwZWVySWQSEgoEbmFtZRgCIAEoCV'
    'IEbmFtZRIdCgp0b2tlbl9oaW50GAMgASgJUgl0b2tlbkhpbnQSMgoGc2NvcGVzGAQgAygOMhou'
    'dHVyaW5nLnYxLkluYm91bmRBMmFTY29wZVIGc2NvcGVzEi4KE2FsbG93ZWRfc2Vzc2lvbl9pZH'
    'MYBSADKAlSEWFsbG93ZWRTZXNzaW9uSWRzEiMKDWFsbG93ZWRfdG9vbHMYBiADKAlSDGFsbG93'
    'ZWRUb29scxIlCg5hbGxvd2VkX3NraWxscxgHIAMoCVINYWxsb3dlZFNraWxscxI1ChdtYXhfcm'
    'VxdWVzdHNfcGVyX21pbnV0ZRgIIAEoBVIUbWF4UmVxdWVzdHNQZXJNaW51dGUSLAoSbWF4X3Jl'
    'c3BvbnNlX2J5dGVzGAkgASgFUhBtYXhSZXNwb25zZUJ5dGVzEjcKBnN0YXR1cxgKIAEoDjIfLn'
    'R1cmluZy52MS5JbmJvdW5kQTJhUGVlclN0YXR1c1IGc3RhdHVzEjkKCmNyZWF0ZWRfYXQYCyAB'
    'KAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUgljcmVhdGVkQXQSOQoKdXBkYXRlZF9hdB'
    'gMIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCXVwZGF0ZWRBdBI5CgpyZXZva2Vk'
    'X2F0GA0gASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJcmV2b2tlZEF0EjwKDGxhc3'
    'RfdXNlZF9hdBgOIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCmxhc3RVc2VkQXQ=');

@$core.Deprecated('Use createInboundA2aPeerRequestDescriptor instead')
const CreateInboundA2aPeerRequest$json = {
  '1': 'CreateInboundA2aPeerRequest',
  '2': [
    {'1': 'name', '3': 1, '4': 1, '5': 9, '10': 'name'},
    {
      '1': 'scopes',
      '3': 2,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.InboundA2aScope',
      '10': 'scopes'
    },
    {
      '1': 'allowed_session_ids',
      '3': 3,
      '4': 3,
      '5': 9,
      '10': 'allowedSessionIds'
    },
    {'1': 'allowed_tools', '3': 4, '4': 3, '5': 9, '10': 'allowedTools'},
    {'1': 'allowed_skills', '3': 5, '4': 3, '5': 9, '10': 'allowedSkills'},
    {
      '1': 'max_requests_per_minute',
      '3': 6,
      '4': 1,
      '5': 5,
      '10': 'maxRequestsPerMinute'
    },
    {
      '1': 'max_response_bytes',
      '3': 7,
      '4': 1,
      '5': 5,
      '10': 'maxResponseBytes'
    },
  ],
};

/// Descriptor for `CreateInboundA2aPeerRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createInboundA2aPeerRequestDescriptor = $convert.base64Decode(
    'ChtDcmVhdGVJbmJvdW5kQTJhUGVlclJlcXVlc3QSEgoEbmFtZRgBIAEoCVIEbmFtZRIyCgZzY2'
    '9wZXMYAiADKA4yGi50dXJpbmcudjEuSW5ib3VuZEEyYVNjb3BlUgZzY29wZXMSLgoTYWxsb3dl'
    'ZF9zZXNzaW9uX2lkcxgDIAMoCVIRYWxsb3dlZFNlc3Npb25JZHMSIwoNYWxsb3dlZF90b29scx'
    'gEIAMoCVIMYWxsb3dlZFRvb2xzEiUKDmFsbG93ZWRfc2tpbGxzGAUgAygJUg1hbGxvd2VkU2tp'
    'bGxzEjUKF21heF9yZXF1ZXN0c19wZXJfbWludXRlGAYgASgFUhRtYXhSZXF1ZXN0c1Blck1pbn'
    'V0ZRIsChJtYXhfcmVzcG9uc2VfYnl0ZXMYByABKAVSEG1heFJlc3BvbnNlQnl0ZXM=');

@$core.Deprecated('Use createInboundA2aPeerResponseDescriptor instead')
const CreateInboundA2aPeerResponse$json = {
  '1': 'CreateInboundA2aPeerResponse',
  '2': [
    {
      '1': 'peer',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.InboundA2aPeer',
      '10': 'peer'
    },
    {'1': 'bearer_token', '3': 2, '4': 1, '5': 9, '10': 'bearerToken'},
  ],
};

/// Descriptor for `CreateInboundA2aPeerResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createInboundA2aPeerResponseDescriptor =
    $convert.base64Decode(
        'ChxDcmVhdGVJbmJvdW5kQTJhUGVlclJlc3BvbnNlEi0KBHBlZXIYASABKAsyGS50dXJpbmcudj'
        'EuSW5ib3VuZEEyYVBlZXJSBHBlZXISIQoMYmVhcmVyX3Rva2VuGAIgASgJUgtiZWFyZXJUb2tl'
        'bg==');

@$core.Deprecated('Use listInboundA2aPeersRequestDescriptor instead')
const ListInboundA2aPeersRequest$json = {
  '1': 'ListInboundA2aPeersRequest',
};

/// Descriptor for `ListInboundA2aPeersRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listInboundA2aPeersRequestDescriptor =
    $convert.base64Decode('ChpMaXN0SW5ib3VuZEEyYVBlZXJzUmVxdWVzdA==');

@$core.Deprecated('Use listInboundA2aPeersResponseDescriptor instead')
const ListInboundA2aPeersResponse$json = {
  '1': 'ListInboundA2aPeersResponse',
  '2': [
    {
      '1': 'peers',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.InboundA2aPeer',
      '10': 'peers'
    },
  ],
};

/// Descriptor for `ListInboundA2aPeersResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listInboundA2aPeersResponseDescriptor =
    $convert.base64Decode(
        'ChtMaXN0SW5ib3VuZEEyYVBlZXJzUmVzcG9uc2USLwoFcGVlcnMYASADKAsyGS50dXJpbmcudj'
        'EuSW5ib3VuZEEyYVBlZXJSBXBlZXJz');

@$core.Deprecated('Use getInboundA2aPeerRequestDescriptor instead')
const GetInboundA2aPeerRequest$json = {
  '1': 'GetInboundA2aPeerRequest',
  '2': [
    {'1': 'peer_id', '3': 1, '4': 1, '5': 9, '10': 'peerId'},
  ],
};

/// Descriptor for `GetInboundA2aPeerRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getInboundA2aPeerRequestDescriptor =
    $convert.base64Decode(
        'ChhHZXRJbmJvdW5kQTJhUGVlclJlcXVlc3QSFwoHcGVlcl9pZBgBIAEoCVIGcGVlcklk');

@$core.Deprecated('Use updateInboundA2aPeerPolicyRequestDescriptor instead')
const UpdateInboundA2aPeerPolicyRequest$json = {
  '1': 'UpdateInboundA2aPeerPolicyRequest',
  '2': [
    {'1': 'peer_id', '3': 1, '4': 1, '5': 9, '10': 'peerId'},
    {
      '1': 'scopes',
      '3': 2,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.InboundA2aScope',
      '10': 'scopes'
    },
    {
      '1': 'allowed_session_ids',
      '3': 3,
      '4': 3,
      '5': 9,
      '10': 'allowedSessionIds'
    },
    {'1': 'allowed_tools', '3': 4, '4': 3, '5': 9, '10': 'allowedTools'},
    {'1': 'allowed_skills', '3': 5, '4': 3, '5': 9, '10': 'allowedSkills'},
    {
      '1': 'max_requests_per_minute',
      '3': 6,
      '4': 1,
      '5': 5,
      '10': 'maxRequestsPerMinute'
    },
    {
      '1': 'max_response_bytes',
      '3': 7,
      '4': 1,
      '5': 5,
      '10': 'maxResponseBytes'
    },
  ],
};

/// Descriptor for `UpdateInboundA2aPeerPolicyRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateInboundA2aPeerPolicyRequestDescriptor = $convert.base64Decode(
    'CiFVcGRhdGVJbmJvdW5kQTJhUGVlclBvbGljeVJlcXVlc3QSFwoHcGVlcl9pZBgBIAEoCVIGcG'
    'VlcklkEjIKBnNjb3BlcxgCIAMoDjIaLnR1cmluZy52MS5JbmJvdW5kQTJhU2NvcGVSBnNjb3Bl'
    'cxIuChNhbGxvd2VkX3Nlc3Npb25faWRzGAMgAygJUhFhbGxvd2VkU2Vzc2lvbklkcxIjCg1hbG'
    'xvd2VkX3Rvb2xzGAQgAygJUgxhbGxvd2VkVG9vbHMSJQoOYWxsb3dlZF9za2lsbHMYBSADKAlS'
    'DWFsbG93ZWRTa2lsbHMSNQoXbWF4X3JlcXVlc3RzX3Blcl9taW51dGUYBiABKAVSFG1heFJlcX'
    'Vlc3RzUGVyTWludXRlEiwKEm1heF9yZXNwb25zZV9ieXRlcxgHIAEoBVIQbWF4UmVzcG9uc2VC'
    'eXRlcw==');

@$core.Deprecated('Use rotateInboundA2aPeerTokenRequestDescriptor instead')
const RotateInboundA2aPeerTokenRequest$json = {
  '1': 'RotateInboundA2aPeerTokenRequest',
  '2': [
    {'1': 'peer_id', '3': 1, '4': 1, '5': 9, '10': 'peerId'},
  ],
};

/// Descriptor for `RotateInboundA2aPeerTokenRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rotateInboundA2aPeerTokenRequestDescriptor =
    $convert.base64Decode(
        'CiBSb3RhdGVJbmJvdW5kQTJhUGVlclRva2VuUmVxdWVzdBIXCgdwZWVyX2lkGAEgASgJUgZwZW'
        'VySWQ=');

@$core.Deprecated('Use rotateInboundA2aPeerTokenResponseDescriptor instead')
const RotateInboundA2aPeerTokenResponse$json = {
  '1': 'RotateInboundA2aPeerTokenResponse',
  '2': [
    {
      '1': 'peer',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.InboundA2aPeer',
      '10': 'peer'
    },
    {'1': 'bearer_token', '3': 2, '4': 1, '5': 9, '10': 'bearerToken'},
  ],
};

/// Descriptor for `RotateInboundA2aPeerTokenResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rotateInboundA2aPeerTokenResponseDescriptor =
    $convert.base64Decode(
        'CiFSb3RhdGVJbmJvdW5kQTJhUGVlclRva2VuUmVzcG9uc2USLQoEcGVlchgBIAEoCzIZLnR1cm'
        'luZy52MS5JbmJvdW5kQTJhUGVlclIEcGVlchIhCgxiZWFyZXJfdG9rZW4YAiABKAlSC2JlYXJl'
        'clRva2Vu');

@$core.Deprecated('Use revokeInboundA2aPeerRequestDescriptor instead')
const RevokeInboundA2aPeerRequest$json = {
  '1': 'RevokeInboundA2aPeerRequest',
  '2': [
    {'1': 'peer_id', '3': 1, '4': 1, '5': 9, '10': 'peerId'},
  ],
};

/// Descriptor for `RevokeInboundA2aPeerRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List revokeInboundA2aPeerRequestDescriptor =
    $convert.base64Decode(
        'ChtSZXZva2VJbmJvdW5kQTJhUGVlclJlcXVlc3QSFwoHcGVlcl9pZBgBIAEoCVIGcGVlcklk');

@$core.Deprecated('Use deleteInboundA2aPeerRequestDescriptor instead')
const DeleteInboundA2aPeerRequest$json = {
  '1': 'DeleteInboundA2aPeerRequest',
  '2': [
    {'1': 'peer_id', '3': 1, '4': 1, '5': 9, '10': 'peerId'},
  ],
};

/// Descriptor for `DeleteInboundA2aPeerRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteInboundA2aPeerRequestDescriptor =
    $convert.base64Decode(
        'ChtEZWxldGVJbmJvdW5kQTJhUGVlclJlcXVlc3QSFwoHcGVlcl9pZBgBIAEoCVIGcGVlcklk');

@$core.Deprecated('Use deleteInboundA2aPeerResponseDescriptor instead')
const DeleteInboundA2aPeerResponse$json = {
  '1': 'DeleteInboundA2aPeerResponse',
};

/// Descriptor for `DeleteInboundA2aPeerResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteInboundA2aPeerResponseDescriptor =
    $convert.base64Decode('ChxEZWxldGVJbmJvdW5kQTJhUGVlclJlc3BvbnNl');
