// This is a generated file - do not edit.
//
// Generated from turing/v1/webhooks.proto.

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

@$core.Deprecated('Use webhookAuthModeDescriptor instead')
const WebhookAuthMode$json = {
  '1': 'WebhookAuthMode',
  '2': [
    {'1': 'WEBHOOK_AUTH_MODE_UNSPECIFIED', '2': 0},
    {'1': 'WEBHOOK_AUTH_MODE_BEARER', '2': 1},
    {'1': 'WEBHOOK_AUTH_MODE_STANDARD_WEBHOOKS_HMAC', '2': 2},
  ],
};

/// Descriptor for `WebhookAuthMode`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List webhookAuthModeDescriptor = $convert.base64Decode(
    'Cg9XZWJob29rQXV0aE1vZGUSIQodV0VCSE9PS19BVVRIX01PREVfVU5TUEVDSUZJRUQQABIcCh'
    'hXRUJIT09LX0FVVEhfTU9ERV9CRUFSRVIQARIsCihXRUJIT09LX0FVVEhfTU9ERV9TVEFOREFS'
    'RF9XRUJIT09LU19ITUFDEAI=');

@$core.Deprecated('Use webhookStatusDescriptor instead')
const WebhookStatus$json = {
  '1': 'WebhookStatus',
  '2': [
    {'1': 'WEBHOOK_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'WEBHOOK_STATUS_ACTIVE', '2': 1},
    {'1': 'WEBHOOK_STATUS_REVOKED', '2': 2},
  ],
};

/// Descriptor for `WebhookStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List webhookStatusDescriptor = $convert.base64Decode(
    'Cg1XZWJob29rU3RhdHVzEh4KGldFQkhPT0tfU1RBVFVTX1VOU1BFQ0lGSUVEEAASGQoVV0VCSE'
    '9PS19TVEFUVVNfQUNUSVZFEAESGgoWV0VCSE9PS19TVEFUVVNfUkVWT0tFRBAC');

@$core.Deprecated('Use outboundWebhookDescriptor instead')
const OutboundWebhook$json = {
  '1': 'OutboundWebhook',
  '2': [
    {'1': 'webhook_id', '3': 1, '4': 1, '5': 9, '10': 'webhookId'},
    {'1': 'name', '3': 2, '4': 1, '5': 9, '10': 'name'},
    {'1': 'display_name', '3': 3, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'endpoint', '3': 4, '4': 1, '5': 9, '10': 'endpoint'},
    {'1': 'endpoint_host', '3': 5, '4': 1, '5': 9, '10': 'endpointHost'},
    {
      '1': 'auth_mode',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.WebhookAuthMode',
      '10': 'authMode'
    },
    {'1': 'credential_hint', '3': 7, '4': 1, '5': 9, '10': 'credentialHint'},
    {
      '1': 'status',
      '3': 8,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.WebhookStatus',
      '10': 'status'
    },
    {'1': 'granted_scopes', '3': 9, '4': 3, '5': 9, '10': 'grantedScopes'},
    {
      '1': 'consent_granted_at',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'consentGrantedAt'
    },
    {
      '1': 'revoked_at',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'revokedAt'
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
    {
      '1': 'credential_unreadable',
      '3': 14,
      '4': 1,
      '5': 8,
      '10': 'credentialUnreadable'
    },
  ],
};

/// Descriptor for `OutboundWebhook`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List outboundWebhookDescriptor = $convert.base64Decode(
    'Cg9PdXRib3VuZFdlYmhvb2sSHQoKd2ViaG9va19pZBgBIAEoCVIJd2ViaG9va0lkEhIKBG5hbW'
    'UYAiABKAlSBG5hbWUSIQoMZGlzcGxheV9uYW1lGAMgASgJUgtkaXNwbGF5TmFtZRIaCghlbmRw'
    'b2ludBgEIAEoCVIIZW5kcG9pbnQSIwoNZW5kcG9pbnRfaG9zdBgFIAEoCVIMZW5kcG9pbnRIb3'
    'N0EjcKCWF1dGhfbW9kZRgGIAEoDjIaLnR1cmluZy52MS5XZWJob29rQXV0aE1vZGVSCGF1dGhN'
    'b2RlEicKD2NyZWRlbnRpYWxfaGludBgHIAEoCVIOY3JlZGVudGlhbEhpbnQSMAoGc3RhdHVzGA'
    'ggASgOMhgudHVyaW5nLnYxLldlYmhvb2tTdGF0dXNSBnN0YXR1cxIlCg5ncmFudGVkX3Njb3Bl'
    'cxgJIAMoCVINZ3JhbnRlZFNjb3BlcxJIChJjb25zZW50X2dyYW50ZWRfYXQYCiABKAsyGi5nb2'
    '9nbGUucHJvdG9idWYuVGltZXN0YW1wUhBjb25zZW50R3JhbnRlZEF0EjkKCnJldm9rZWRfYXQY'
    'CyABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUglyZXZva2VkQXQSOQoKY3JlYXRlZF'
    '9hdBgMIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCWNyZWF0ZWRBdBI5Cgp1cGRh'
    'dGVkX2F0GA0gASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJdXBkYXRlZEF0EjMKFW'
    'NyZWRlbnRpYWxfdW5yZWFkYWJsZRgOIAEoCFIUY3JlZGVudGlhbFVucmVhZGFibGU=');

@$core.Deprecated('Use createWebhookRequestDescriptor instead')
const CreateWebhookRequest$json = {
  '1': 'CreateWebhookRequest',
  '2': [
    {'1': 'name', '3': 1, '4': 1, '5': 9, '10': 'name'},
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'endpoint', '3': 3, '4': 1, '5': 9, '10': 'endpoint'},
    {
      '1': 'auth_mode',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.WebhookAuthMode',
      '10': 'authMode'
    },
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

/// Descriptor for `CreateWebhookRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createWebhookRequestDescriptor = $convert.base64Decode(
    'ChRDcmVhdGVXZWJob29rUmVxdWVzdBISCgRuYW1lGAEgASgJUgRuYW1lEiEKDGRpc3BsYXlfbm'
    'FtZRgCIAEoCVILZGlzcGxheU5hbWUSGgoIZW5kcG9pbnQYAyABKAlSCGVuZHBvaW50EjcKCWF1'
    'dGhfbW9kZRgEIAEoDjIaLnR1cmluZy52MS5XZWJob29rQXV0aE1vZGVSCGF1dGhNb2RlEh4KCm'
    'NyZWRlbnRpYWwYBSABKAlSCmNyZWRlbnRpYWwSMQoUY29uc2VudF9hY2tub3dsZWRnZWQYBiAB'
    'KAhSE2NvbnNlbnRBY2tub3dsZWRnZWQ=');

@$core.Deprecated('Use listWebhooksRequestDescriptor instead')
const ListWebhooksRequest$json = {
  '1': 'ListWebhooksRequest',
};

/// Descriptor for `ListWebhooksRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listWebhooksRequestDescriptor =
    $convert.base64Decode('ChNMaXN0V2ViaG9va3NSZXF1ZXN0');

@$core.Deprecated('Use listWebhooksResponseDescriptor instead')
const ListWebhooksResponse$json = {
  '1': 'ListWebhooksResponse',
  '2': [
    {
      '1': 'webhooks',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.OutboundWebhook',
      '10': 'webhooks'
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

/// Descriptor for `ListWebhooksResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listWebhooksResponseDescriptor = $convert.base64Decode(
    'ChRMaXN0V2ViaG9va3NSZXNwb25zZRI2Cgh3ZWJob29rcxgBIAMoCzIaLnR1cmluZy52MS5PdX'
    'Rib3VuZFdlYmhvb2tSCHdlYmhvb2tzEkIKHWNyZWRlbnRpYWxfc3RvcmFnZV9jb25maWd1cmVk'
    'GAIgASgIUhtjcmVkZW50aWFsU3RvcmFnZUNvbmZpZ3VyZWQSPgobc3RvcmFnZV91bmNvbmZpZ3'
    'VyZWRfcmVhc29uGAMgASgJUhlzdG9yYWdlVW5jb25maWd1cmVkUmVhc29u');

@$core.Deprecated('Use getWebhookRequestDescriptor instead')
const GetWebhookRequest$json = {
  '1': 'GetWebhookRequest',
  '2': [
    {'1': 'webhook_id', '3': 1, '4': 1, '5': 9, '10': 'webhookId'},
  ],
};

/// Descriptor for `GetWebhookRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getWebhookRequestDescriptor = $convert.base64Decode(
    'ChFHZXRXZWJob29rUmVxdWVzdBIdCgp3ZWJob29rX2lkGAEgASgJUgl3ZWJob29rSWQ=');

@$core.Deprecated('Use revokeWebhookRequestDescriptor instead')
const RevokeWebhookRequest$json = {
  '1': 'RevokeWebhookRequest',
  '2': [
    {'1': 'webhook_id', '3': 1, '4': 1, '5': 9, '10': 'webhookId'},
  ],
};

/// Descriptor for `RevokeWebhookRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List revokeWebhookRequestDescriptor = $convert.base64Decode(
    'ChRSZXZva2VXZWJob29rUmVxdWVzdBIdCgp3ZWJob29rX2lkGAEgASgJUgl3ZWJob29rSWQ=');

@$core.Deprecated('Use deleteWebhookRequestDescriptor instead')
const DeleteWebhookRequest$json = {
  '1': 'DeleteWebhookRequest',
  '2': [
    {'1': 'webhook_id', '3': 1, '4': 1, '5': 9, '10': 'webhookId'},
  ],
};

/// Descriptor for `DeleteWebhookRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteWebhookRequestDescriptor = $convert.base64Decode(
    'ChREZWxldGVXZWJob29rUmVxdWVzdBIdCgp3ZWJob29rX2lkGAEgASgJUgl3ZWJob29rSWQ=');

@$core.Deprecated('Use deleteWebhookResponseDescriptor instead')
const DeleteWebhookResponse$json = {
  '1': 'DeleteWebhookResponse',
};

/// Descriptor for `DeleteWebhookResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteWebhookResponseDescriptor =
    $convert.base64Decode('ChVEZWxldGVXZWJob29rUmVzcG9uc2U=');

@$core.Deprecated('Use webhookToolDescriptorDescriptor instead')
const WebhookToolDescriptor$json = {
  '1': 'WebhookToolDescriptor',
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
    {'1': 'read_only', '3': 4, '4': 1, '5': 8, '10': 'readOnly'},
    {
      '1': 'policy',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ToolPolicy',
      '10': 'policy'
    },
  ],
};

/// Descriptor for `WebhookToolDescriptor`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List webhookToolDescriptorDescriptor = $convert.base64Decode(
    'ChVXZWJob29rVG9vbERlc2NyaXB0b3ISGwoJdG9vbF9uYW1lGAEgASgJUgh0b29sTmFtZRIgCg'
    'tkZXNjcmlwdGlvbhgCIAEoCVILZGVzY3JpcHRpb24SLwoGc2NoZW1hGAMgASgLMhcuZ29vZ2xl'
    'LnByb3RvYnVmLlN0cnVjdFIGc2NoZW1hEhsKCXJlYWRfb25seRgEIAEoCFIIcmVhZE9ubHkSLQ'
    'oGcG9saWN5GAUgASgOMhUudHVyaW5nLnYxLlRvb2xQb2xpY3lSBnBvbGljeQ==');

@$core.Deprecated('Use listWebhookToolsRequestDescriptor instead')
const ListWebhookToolsRequest$json = {
  '1': 'ListWebhookToolsRequest',
};

/// Descriptor for `ListWebhookToolsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listWebhookToolsRequestDescriptor =
    $convert.base64Decode('ChdMaXN0V2ViaG9va1Rvb2xzUmVxdWVzdA==');

@$core.Deprecated('Use listWebhookToolsResponseDescriptor instead')
const ListWebhookToolsResponse$json = {
  '1': 'ListWebhookToolsResponse',
  '2': [
    {
      '1': 'tools',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.WebhookToolDescriptor',
      '10': 'tools'
    },
  ],
};

/// Descriptor for `ListWebhookToolsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listWebhookToolsResponseDescriptor =
    $convert.base64Decode(
        'ChhMaXN0V2ViaG9va1Rvb2xzUmVzcG9uc2USNgoFdG9vbHMYASADKAsyIC50dXJpbmcudjEuV2'
        'ViaG9va1Rvb2xEZXNjcmlwdG9yUgV0b29scw==');

@$core.Deprecated('Use callWebhookToolRequestDescriptor instead')
const CallWebhookToolRequest$json = {
  '1': 'CallWebhookToolRequest',
  '2': [
    {'1': 'run_id', '3': 1, '4': 1, '5': 9, '10': 'runId'},
    {'1': 'approval_id', '3': 2, '4': 1, '5': 9, '10': 'approvalId'},
    {'1': 'tool_name', '3': 3, '4': 1, '5': 9, '10': 'toolName'},
    {
      '1': 'args',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Struct',
      '10': 'args'
    },
  ],
};

/// Descriptor for `CallWebhookToolRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List callWebhookToolRequestDescriptor = $convert.base64Decode(
    'ChZDYWxsV2ViaG9va1Rvb2xSZXF1ZXN0EhUKBnJ1bl9pZBgBIAEoCVIFcnVuSWQSHwoLYXBwcm'
    '92YWxfaWQYAiABKAlSCmFwcHJvdmFsSWQSGwoJdG9vbF9uYW1lGAMgASgJUgh0b29sTmFtZRIr'
    'CgRhcmdzGAQgASgLMhcuZ29vZ2xlLnByb3RvYnVmLlN0cnVjdFIEYXJncw==');

@$core.Deprecated('Use callWebhookToolResponseDescriptor instead')
const CallWebhookToolResponse$json = {
  '1': 'CallWebhookToolResponse',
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

/// Descriptor for `CallWebhookToolResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List callWebhookToolResponseDescriptor =
    $convert.base64Decode(
        'ChdDYWxsV2ViaG9va1Rvb2xSZXNwb25zZRIvCgZyZXN1bHQYASABKAsyFy5nb29nbGUucHJvdG'
        '9idWYuU3RydWN0UgZyZXN1bHQ=');
