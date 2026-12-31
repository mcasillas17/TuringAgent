// This is a generated file - do not edit.
//
// Generated from turing/v1/a2a.proto.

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

@$core.Deprecated('Use a2aAuthSchemeDescriptor instead')
const A2aAuthScheme$json = {
  '1': 'A2aAuthScheme',
  '2': [
    {'1': 'A2A_AUTH_SCHEME_UNSPECIFIED', '2': 0},
    {'1': 'A2A_AUTH_SCHEME_NONE', '2': 1},
    {'1': 'A2A_AUTH_SCHEME_BEARER', '2': 2},
    {'1': 'A2A_AUTH_SCHEME_API_KEY', '2': 3},
  ],
};

/// Descriptor for `A2aAuthScheme`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List a2aAuthSchemeDescriptor = $convert.base64Decode(
    'Cg1BMmFBdXRoU2NoZW1lEh8KG0EyQV9BVVRIX1NDSEVNRV9VTlNQRUNJRklFRBAAEhgKFEEyQV'
    '9BVVRIX1NDSEVNRV9OT05FEAESGgoWQTJBX0FVVEhfU0NIRU1FX0JFQVJFUhACEhsKF0EyQV9B'
    'VVRIX1NDSEVNRV9BUElfS0VZEAM=');

@$core.Deprecated('Use a2aPeerLivenessDescriptor instead')
const A2aPeerLiveness$json = {
  '1': 'A2aPeerLiveness',
  '2': [
    {'1': 'A2A_PEER_LIVENESS_UNSPECIFIED', '2': 0},
    {'1': 'A2A_PEER_LIVENESS_UNKNOWN', '2': 1},
    {'1': 'A2A_PEER_LIVENESS_UP', '2': 2},
    {'1': 'A2A_PEER_LIVENESS_DOWN', '2': 3},
  ],
};

/// Descriptor for `A2aPeerLiveness`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List a2aPeerLivenessDescriptor = $convert.base64Decode(
    'Cg9BMmFQZWVyTGl2ZW5lc3MSIQodQTJBX1BFRVJfTElWRU5FU1NfVU5TUEVDSUZJRUQQABIdCh'
    'lBMkFfUEVFUl9MSVZFTkVTU19VTktOT1dOEAESGAoUQTJBX1BFRVJfTElWRU5FU1NfVVAQAhIa'
    'ChZBMkFfUEVFUl9MSVZFTkVTU19ET1dOEAM=');

@$core.Deprecated('Use a2aPeerSkillDescriptor instead')
const A2aPeerSkill$json = {
  '1': 'A2aPeerSkill',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'name', '3': 2, '4': 1, '5': 9, '10': 'name'},
    {'1': 'description', '3': 3, '4': 1, '5': 9, '10': 'description'},
    {'1': 'tags', '3': 4, '4': 3, '5': 9, '10': 'tags'},
  ],
};

/// Descriptor for `A2aPeerSkill`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List a2aPeerSkillDescriptor = $convert.base64Decode(
    'CgxBMmFQZWVyU2tpbGwSDgoCaWQYASABKAlSAmlkEhIKBG5hbWUYAiABKAlSBG5hbWUSIAoLZG'
    'VzY3JpcHRpb24YAyABKAlSC2Rlc2NyaXB0aW9uEhIKBHRhZ3MYBCADKAlSBHRhZ3M=');

@$core.Deprecated('Use a2aPeerDescriptor instead')
const A2aPeer$json = {
  '1': 'A2aPeer',
  '2': [
    {'1': 'peer_id', '3': 1, '4': 1, '5': 9, '10': 'peerId'},
    {'1': 'name', '3': 2, '4': 1, '5': 9, '10': 'name'},
    {'1': 'display_name', '3': 3, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'base_url', '3': 4, '4': 1, '5': 9, '10': 'baseUrl'},
    {'1': 'interface_url', '3': 5, '4': 1, '5': 9, '10': 'interfaceUrl'},
    {'1': 'endpoint_host', '3': 6, '4': 1, '5': 9, '10': 'endpointHost'},
    {'1': 'description', '3': 7, '4': 1, '5': 9, '10': 'description'},
    {'1': 'version', '3': 8, '4': 1, '5': 9, '10': 'version'},
    {'1': 'protocol_version', '3': 9, '4': 1, '5': 9, '10': 'protocolVersion'},
    {'1': 'card_sha256', '3': 10, '4': 1, '5': 9, '10': 'cardSha256'},
    {
      '1': 'skills',
      '3': 11,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.A2aPeerSkill',
      '10': 'skills'
    },
    {
      '1': 'auth_scheme',
      '3': 12,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.A2aAuthScheme',
      '10': 'authScheme'
    },
    {'1': 'auth_header', '3': 13, '4': 1, '5': 9, '10': 'authHeader'},
    {'1': 'credential_hint', '3': 14, '4': 1, '5': 9, '10': 'credentialHint'},
    {
      '1': 'credential_unreadable',
      '3': 15,
      '4': 1,
      '5': 8,
      '10': 'credentialUnreadable'
    },
    {'1': 'enabled', '3': 16, '4': 1, '5': 8, '10': 'enabled'},
    {
      '1': 'liveness',
      '3': 17,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.A2aPeerLiveness',
      '10': 'liveness'
    },
    {'1': 'status_message', '3': 18, '4': 1, '5': 9, '10': 'statusMessage'},
    {'1': 'tool_name', '3': 19, '4': 1, '5': 9, '10': 'toolName'},
    {
      '1': 'tool_policy',
      '3': 20,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ToolPolicy',
      '10': 'toolPolicy'
    },
    {
      '1': 'last_checked_at',
      '3': 21,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'lastCheckedAt'
    },
    {
      '1': 'created_at',
      '3': 22,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'updated_at',
      '3': 23,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
  ],
};

/// Descriptor for `A2aPeer`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List a2aPeerDescriptor = $convert.base64Decode(
    'CgdBMmFQZWVyEhcKB3BlZXJfaWQYASABKAlSBnBlZXJJZBISCgRuYW1lGAIgASgJUgRuYW1lEi'
    'EKDGRpc3BsYXlfbmFtZRgDIAEoCVILZGlzcGxheU5hbWUSGQoIYmFzZV91cmwYBCABKAlSB2Jh'
    'c2VVcmwSIwoNaW50ZXJmYWNlX3VybBgFIAEoCVIMaW50ZXJmYWNlVXJsEiMKDWVuZHBvaW50X2'
    'hvc3QYBiABKAlSDGVuZHBvaW50SG9zdBIgCgtkZXNjcmlwdGlvbhgHIAEoCVILZGVzY3JpcHRp'
    'b24SGAoHdmVyc2lvbhgIIAEoCVIHdmVyc2lvbhIpChBwcm90b2NvbF92ZXJzaW9uGAkgASgJUg'
    '9wcm90b2NvbFZlcnNpb24SHwoLY2FyZF9zaGEyNTYYCiABKAlSCmNhcmRTaGEyNTYSLwoGc2tp'
    'bGxzGAsgAygLMhcudHVyaW5nLnYxLkEyYVBlZXJTa2lsbFIGc2tpbGxzEjkKC2F1dGhfc2NoZW'
    '1lGAwgASgOMhgudHVyaW5nLnYxLkEyYUF1dGhTY2hlbWVSCmF1dGhTY2hlbWUSHwoLYXV0aF9o'
    'ZWFkZXIYDSABKAlSCmF1dGhIZWFkZXISJwoPY3JlZGVudGlhbF9oaW50GA4gASgJUg5jcmVkZW'
    '50aWFsSGludBIzChVjcmVkZW50aWFsX3VucmVhZGFibGUYDyABKAhSFGNyZWRlbnRpYWxVbnJl'
    'YWRhYmxlEhgKB2VuYWJsZWQYECABKAhSB2VuYWJsZWQSNgoIbGl2ZW5lc3MYESABKA4yGi50dX'
    'JpbmcudjEuQTJhUGVlckxpdmVuZXNzUghsaXZlbmVzcxIlCg5zdGF0dXNfbWVzc2FnZRgSIAEo'
    'CVINc3RhdHVzTWVzc2FnZRIbCgl0b29sX25hbWUYEyABKAlSCHRvb2xOYW1lEjYKC3Rvb2xfcG'
    '9saWN5GBQgASgOMhUudHVyaW5nLnYxLlRvb2xQb2xpY3lSCnRvb2xQb2xpY3kSQgoPbGFzdF9j'
    'aGVja2VkX2F0GBUgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFINbGFzdENoZWNrZW'
    'RBdBI5CgpjcmVhdGVkX2F0GBYgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJY3Jl'
    'YXRlZEF0EjkKCnVwZGF0ZWRfYXQYFyABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUg'
    'l1cGRhdGVkQXQ=');

@$core.Deprecated('Use registerA2aPeerRequestDescriptor instead')
const RegisterA2aPeerRequest$json = {
  '1': 'RegisterA2aPeerRequest',
  '2': [
    {'1': 'name', '3': 1, '4': 1, '5': 9, '10': 'name'},
    {'1': 'base_url', '3': 2, '4': 1, '5': 9, '10': 'baseUrl'},
    {
      '1': 'auth_scheme',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.A2aAuthScheme',
      '10': 'authScheme'
    },
    {'1': 'auth_header', '3': 4, '4': 1, '5': 9, '10': 'authHeader'},
    {'1': 'credential', '3': 5, '4': 1, '5': 9, '10': 'credential'},
    {
      '1': 'consent_acknowledged',
      '3': 6,
      '4': 1,
      '5': 8,
      '10': 'consentAcknowledged'
    },
  ],
};

/// Descriptor for `RegisterA2aPeerRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List registerA2aPeerRequestDescriptor = $convert.base64Decode(
    'ChZSZWdpc3RlckEyYVBlZXJSZXF1ZXN0EhIKBG5hbWUYASABKAlSBG5hbWUSGQoIYmFzZV91cm'
    'wYAiABKAlSB2Jhc2VVcmwSOQoLYXV0aF9zY2hlbWUYAyABKA4yGC50dXJpbmcudjEuQTJhQXV0'
    'aFNjaGVtZVIKYXV0aFNjaGVtZRIfCgthdXRoX2hlYWRlchgEIAEoCVIKYXV0aEhlYWRlchIeCg'
    'pjcmVkZW50aWFsGAUgASgJUgpjcmVkZW50aWFsEjEKFGNvbnNlbnRfYWNrbm93bGVkZ2VkGAYg'
    'ASgIUhNjb25zZW50QWNrbm93bGVkZ2Vk');

@$core.Deprecated('Use listA2aPeersRequestDescriptor instead')
const ListA2aPeersRequest$json = {
  '1': 'ListA2aPeersRequest',
};

/// Descriptor for `ListA2aPeersRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listA2aPeersRequestDescriptor =
    $convert.base64Decode('ChNMaXN0QTJhUGVlcnNSZXF1ZXN0');

@$core.Deprecated('Use listA2aPeersResponseDescriptor instead')
const ListA2aPeersResponse$json = {
  '1': 'ListA2aPeersResponse',
  '2': [
    {
      '1': 'peers',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.A2aPeer',
      '10': 'peers'
    },
    {
      '1': 'credential_storage_configured',
      '3': 2,
      '4': 1,
      '5': 8,
      '10': 'credentialStorageConfigured'
    },
    {
      '1': 'storage_unconfigured_reason',
      '3': 3,
      '4': 1,
      '5': 9,
      '10': 'storageUnconfiguredReason'
    },
  ],
};

/// Descriptor for `ListA2aPeersResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listA2aPeersResponseDescriptor = $convert.base64Decode(
    'ChRMaXN0QTJhUGVlcnNSZXNwb25zZRIoCgVwZWVycxgBIAMoCzISLnR1cmluZy52MS5BMmFQZW'
    'VyUgVwZWVycxJCCh1jcmVkZW50aWFsX3N0b3JhZ2VfY29uZmlndXJlZBgCIAEoCFIbY3JlZGVu'
    'dGlhbFN0b3JhZ2VDb25maWd1cmVkEj4KG3N0b3JhZ2VfdW5jb25maWd1cmVkX3JlYXNvbhgDIA'
    'EoCVIZc3RvcmFnZVVuY29uZmlndXJlZFJlYXNvbg==');

@$core.Deprecated('Use getA2aPeerRequestDescriptor instead')
const GetA2aPeerRequest$json = {
  '1': 'GetA2aPeerRequest',
  '2': [
    {'1': 'peer_id', '3': 1, '4': 1, '5': 9, '10': 'peerId'},
  ],
};

/// Descriptor for `GetA2aPeerRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getA2aPeerRequestDescriptor = $convert.base64Decode(
    'ChFHZXRBMmFQZWVyUmVxdWVzdBIXCgdwZWVyX2lkGAEgASgJUgZwZWVySWQ=');

@$core.Deprecated('Use setA2aPeerEnabledRequestDescriptor instead')
const SetA2aPeerEnabledRequest$json = {
  '1': 'SetA2aPeerEnabledRequest',
  '2': [
    {'1': 'peer_id', '3': 1, '4': 1, '5': 9, '10': 'peerId'},
    {'1': 'enabled', '3': 2, '4': 1, '5': 8, '10': 'enabled'},
  ],
};

/// Descriptor for `SetA2aPeerEnabledRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setA2aPeerEnabledRequestDescriptor =
    $convert.base64Decode(
        'ChhTZXRBMmFQZWVyRW5hYmxlZFJlcXVlc3QSFwoHcGVlcl9pZBgBIAEoCVIGcGVlcklkEhgKB2'
        'VuYWJsZWQYAiABKAhSB2VuYWJsZWQ=');

@$core.Deprecated('Use refreshA2aPeerCardRequestDescriptor instead')
const RefreshA2aPeerCardRequest$json = {
  '1': 'RefreshA2aPeerCardRequest',
  '2': [
    {'1': 'peer_id', '3': 1, '4': 1, '5': 9, '10': 'peerId'},
  ],
};

/// Descriptor for `RefreshA2aPeerCardRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List refreshA2aPeerCardRequestDescriptor =
    $convert.base64Decode(
        'ChlSZWZyZXNoQTJhUGVlckNhcmRSZXF1ZXN0EhcKB3BlZXJfaWQYASABKAlSBnBlZXJJZA==');

@$core.Deprecated('Use rotateA2aPeerCredentialRequestDescriptor instead')
const RotateA2aPeerCredentialRequest$json = {
  '1': 'RotateA2aPeerCredentialRequest',
  '2': [
    {'1': 'peer_id', '3': 1, '4': 1, '5': 9, '10': 'peerId'},
    {
      '1': 'auth_scheme',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.A2aAuthScheme',
      '10': 'authScheme'
    },
    {'1': 'auth_header', '3': 3, '4': 1, '5': 9, '10': 'authHeader'},
    {'1': 'credential', '3': 4, '4': 1, '5': 9, '10': 'credential'},
  ],
};

/// Descriptor for `RotateA2aPeerCredentialRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rotateA2aPeerCredentialRequestDescriptor =
    $convert.base64Decode(
        'Ch5Sb3RhdGVBMmFQZWVyQ3JlZGVudGlhbFJlcXVlc3QSFwoHcGVlcl9pZBgBIAEoCVIGcGVlck'
        'lkEjkKC2F1dGhfc2NoZW1lGAIgASgOMhgudHVyaW5nLnYxLkEyYUF1dGhTY2hlbWVSCmF1dGhT'
        'Y2hlbWUSHwoLYXV0aF9oZWFkZXIYAyABKAlSCmF1dGhIZWFkZXISHgoKY3JlZGVudGlhbBgEIA'
        'EoCVIKY3JlZGVudGlhbA==');

@$core.Deprecated('Use deleteA2aPeerRequestDescriptor instead')
const DeleteA2aPeerRequest$json = {
  '1': 'DeleteA2aPeerRequest',
  '2': [
    {'1': 'peer_id', '3': 1, '4': 1, '5': 9, '10': 'peerId'},
  ],
};

/// Descriptor for `DeleteA2aPeerRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteA2aPeerRequestDescriptor =
    $convert.base64Decode(
        'ChREZWxldGVBMmFQZWVyUmVxdWVzdBIXCgdwZWVyX2lkGAEgASgJUgZwZWVySWQ=');

@$core.Deprecated('Use deleteA2aPeerResponseDescriptor instead')
const DeleteA2aPeerResponse$json = {
  '1': 'DeleteA2aPeerResponse',
};

/// Descriptor for `DeleteA2aPeerResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteA2aPeerResponseDescriptor =
    $convert.base64Decode('ChVEZWxldGVBMmFQZWVyUmVzcG9uc2U=');

@$core.Deprecated('Use a2aToolDescriptorDescriptor instead')
const A2aToolDescriptor$json = {
  '1': 'A2aToolDescriptor',
  '2': [
    {'1': 'tool_name', '3': 1, '4': 1, '5': 9, '10': 'toolName'},
    {'1': 'description', '3': 2, '4': 1, '5': 9, '10': 'description'},
    {
      '1': 'schema',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Struct',
      '10': 'schema'
    },
    {
      '1': 'policy',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ToolPolicy',
      '10': 'policy'
    },
    {'1': 'peer_id', '3': 5, '4': 1, '5': 9, '10': 'peerId'},
    {'1': 'peer_name', '3': 6, '4': 1, '5': 9, '10': 'peerName'},
  ],
};

/// Descriptor for `A2aToolDescriptor`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List a2aToolDescriptorDescriptor = $convert.base64Decode(
    'ChFBMmFUb29sRGVzY3JpcHRvchIbCgl0b29sX25hbWUYASABKAlSCHRvb2xOYW1lEiAKC2Rlc2'
    'NyaXB0aW9uGAIgASgJUgtkZXNjcmlwdGlvbhIvCgZzY2hlbWEYAyABKAsyFy5nb29nbGUucHJv'
    'dG9idWYuU3RydWN0UgZzY2hlbWESLQoGcG9saWN5GAQgASgOMhUudHVyaW5nLnYxLlRvb2xQb2'
    'xpY3lSBnBvbGljeRIXCgdwZWVyX2lkGAUgASgJUgZwZWVySWQSGwoJcGVlcl9uYW1lGAYgASgJ'
    'UghwZWVyTmFtZQ==');

@$core.Deprecated('Use listA2aToolsRequestDescriptor instead')
const ListA2aToolsRequest$json = {
  '1': 'ListA2aToolsRequest',
};

/// Descriptor for `ListA2aToolsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listA2aToolsRequestDescriptor =
    $convert.base64Decode('ChNMaXN0QTJhVG9vbHNSZXF1ZXN0');

@$core.Deprecated('Use listA2aToolsResponseDescriptor instead')
const ListA2aToolsResponse$json = {
  '1': 'ListA2aToolsResponse',
  '2': [
    {
      '1': 'tools',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.A2aToolDescriptor',
      '10': 'tools'
    },
  ],
};

/// Descriptor for `ListA2aToolsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listA2aToolsResponseDescriptor = $convert.base64Decode(
    'ChRMaXN0QTJhVG9vbHNSZXNwb25zZRIyCgV0b29scxgBIAMoCzIcLnR1cmluZy52MS5BMmFUb2'
    '9sRGVzY3JpcHRvclIFdG9vbHM=');

@$core.Deprecated('Use callA2aToolRequestDescriptor instead')
const CallA2aToolRequest$json = {
  '1': 'CallA2aToolRequest',
  '2': [
    {'1': 'run_id', '3': 1, '4': 1, '5': 9, '10': 'runId'},
    {
      '1': 'assignment_attempt_id',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'assignmentAttemptId'
    },
    {'1': 'approval_id', '3': 3, '4': 1, '5': 9, '10': 'approvalId'},
    {'1': 'tool_call_id', '3': 4, '4': 1, '5': 9, '10': 'toolCallId'},
    {'1': 'tool_name', '3': 5, '4': 1, '5': 9, '10': 'toolName'},
    {
      '1': 'args',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Struct',
      '10': 'args'
    },
  ],
};

/// Descriptor for `CallA2aToolRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List callA2aToolRequestDescriptor = $convert.base64Decode(
    'ChJDYWxsQTJhVG9vbFJlcXVlc3QSFQoGcnVuX2lkGAEgASgJUgVydW5JZBIyChVhc3NpZ25tZW'
    '50X2F0dGVtcHRfaWQYAiABKAlSE2Fzc2lnbm1lbnRBdHRlbXB0SWQSHwoLYXBwcm92YWxfaWQY'
    'AyABKAlSCmFwcHJvdmFsSWQSIAoMdG9vbF9jYWxsX2lkGAQgASgJUgp0b29sQ2FsbElkEhsKCX'
    'Rvb2xfbmFtZRgFIAEoCVIIdG9vbE5hbWUSKwoEYXJncxgGIAEoCzIXLmdvb2dsZS5wcm90b2J1'
    'Zi5TdHJ1Y3RSBGFyZ3M=');

@$core.Deprecated('Use callA2aToolResponseDescriptor instead')
const CallA2aToolResponse$json = {
  '1': 'CallA2aToolResponse',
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

/// Descriptor for `CallA2aToolResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List callA2aToolResponseDescriptor = $convert.base64Decode(
    'ChNDYWxsQTJhVG9vbFJlc3BvbnNlEi8KBnJlc3VsdBgBIAEoCzIXLmdvb2dsZS5wcm90b2J1Zi'
    '5TdHJ1Y3RSBnJlc3VsdA==');
