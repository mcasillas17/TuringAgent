// This is a generated file - do not edit.
//
// Generated from turing/v1/integrations.proto.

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

@$core.Deprecated('Use integrationProviderDescriptor instead')
const IntegrationProvider$json = {
  '1': 'IntegrationProvider',
  '2': [
    {'1': 'INTEGRATION_PROVIDER_UNSPECIFIED', '2': 0},
    {'1': 'INTEGRATION_PROVIDER_IMAP', '2': 1},
    {'1': 'INTEGRATION_PROVIDER_CALDAV', '2': 2},
    {'1': 'INTEGRATION_PROVIDER_NOTION', '2': 3},
    {'1': 'INTEGRATION_PROVIDER_GITHUB', '2': 4},
    {'1': 'INTEGRATION_PROVIDER_GOOGLE_WORKSPACE', '2': 5},
    {'1': 'INTEGRATION_PROVIDER_MICROSOFT_365', '2': 6},
    {'1': 'INTEGRATION_PROVIDER_SLACK', '2': 7},
  ],
};

/// Descriptor for `IntegrationProvider`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List integrationProviderDescriptor = $convert.base64Decode(
    'ChNJbnRlZ3JhdGlvblByb3ZpZGVyEiQKIElOVEVHUkFUSU9OX1BST1ZJREVSX1VOU1BFQ0lGSU'
    'VEEAASHQoZSU5URUdSQVRJT05fUFJPVklERVJfSU1BUBABEh8KG0lOVEVHUkFUSU9OX1BST1ZJ'
    'REVSX0NBTERBVhACEh8KG0lOVEVHUkFUSU9OX1BST1ZJREVSX05PVElPThADEh8KG0lOVEVHUk'
    'FUSU9OX1BST1ZJREVSX0dJVEhVQhAEEikKJUlOVEVHUkFUSU9OX1BST1ZJREVSX0dPT0dMRV9X'
    'T1JLU1BBQ0UQBRImCiJJTlRFR1JBVElPTl9QUk9WSURFUl9NSUNST1NPRlRfMzY1EAYSHgoaSU'
    '5URUdSQVRJT05fUFJPVklERVJfU0xBQ0sQBw==');

@$core.Deprecated('Use connectionStatusDescriptor instead')
const ConnectionStatus$json = {
  '1': 'ConnectionStatus',
  '2': [
    {'1': 'CONNECTION_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'CONNECTION_STATUS_CONNECTED', '2': 1},
    {'1': 'CONNECTION_STATUS_REVOKED', '2': 2},
  ],
};

/// Descriptor for `ConnectionStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List connectionStatusDescriptor = $convert.base64Decode(
    'ChBDb25uZWN0aW9uU3RhdHVzEiEKHUNPTk5FQ1RJT05fU1RBVFVTX1VOU1BFQ0lGSUVEEAASHw'
    'obQ09OTkVDVElPTl9TVEFUVVNfQ09OTkVDVEVEEAESHQoZQ09OTkVDVElPTl9TVEFUVVNfUkVW'
    'T0tFRBAC');

@$core.Deprecated('Use oAuthClientStatusDescriptor instead')
const OAuthClientStatus$json = {
  '1': 'OAuthClientStatus',
  '2': [
    {'1': 'OAUTH_CLIENT_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'OAUTH_CLIENT_STATUS_ACTIVE', '2': 1},
    {'1': 'OAUTH_CLIENT_STATUS_REVOKED', '2': 2},
  ],
};

/// Descriptor for `OAuthClientStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List oAuthClientStatusDescriptor = $convert.base64Decode(
    'ChFPQXV0aENsaWVudFN0YXR1cxIjCh9PQVVUSF9DTElFTlRfU1RBVFVTX1VOU1BFQ0lGSUVEEA'
    'ASHgoaT0FVVEhfQ0xJRU5UX1NUQVRVU19BQ1RJVkUQARIfChtPQVVUSF9DTElFTlRfU1RBVFVT'
    'X1JFVk9LRUQQAg==');

@$core.Deprecated('Use connectorSyncStateDescriptor instead')
const ConnectorSyncState$json = {
  '1': 'ConnectorSyncState',
  '2': [
    {'1': 'CONNECTOR_SYNC_STATE_UNSPECIFIED', '2': 0},
    {'1': 'CONNECTOR_SYNC_STATE_IDLE', '2': 1},
    {'1': 'CONNECTOR_SYNC_STATE_SYNCING', '2': 2},
    {'1': 'CONNECTOR_SYNC_STATE_PAUSED', '2': 3},
    {'1': 'CONNECTOR_SYNC_STATE_REVOKED', '2': 4},
    {'1': 'CONNECTOR_SYNC_STATE_ERROR', '2': 5},
  ],
};

/// Descriptor for `ConnectorSyncState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List connectorSyncStateDescriptor = $convert.base64Decode(
    'ChJDb25uZWN0b3JTeW5jU3RhdGUSJAogQ09OTkVDVE9SX1NZTkNfU1RBVEVfVU5TUEVDSUZJRU'
    'QQABIdChlDT05ORUNUT1JfU1lOQ19TVEFURV9JRExFEAESIAocQ09OTkVDVE9SX1NZTkNfU1RB'
    'VEVfU1lOQ0lORxACEh8KG0NPTk5FQ1RPUl9TWU5DX1NUQVRFX1BBVVNFRBADEiAKHENPTk5FQ1'
    'RPUl9TWU5DX1NUQVRFX1JFVk9LRUQQBBIeChpDT05ORUNUT1JfU1lOQ19TVEFURV9FUlJPUhAF');

@$core.Deprecated('Use localImportFormatDescriptor instead')
const LocalImportFormat$json = {
  '1': 'LocalImportFormat',
  '2': [
    {'1': 'LOCAL_IMPORT_FORMAT_UNSPECIFIED', '2': 0},
    {'1': 'LOCAL_IMPORT_FORMAT_MARKDOWN', '2': 1},
    {'1': 'LOCAL_IMPORT_FORMAT_JSON', '2': 2},
  ],
};

/// Descriptor for `LocalImportFormat`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List localImportFormatDescriptor = $convert.base64Decode(
    'ChFMb2NhbEltcG9ydEZvcm1hdBIjCh9MT0NBTF9JTVBPUlRfRk9STUFUX1VOU1BFQ0lGSUVEEA'
    'ASIAocTE9DQUxfSU1QT1JUX0ZPUk1BVF9NQVJLRE9XThABEhwKGExPQ0FMX0lNUE9SVF9GT1JN'
    'QVRfSlNPThAC');

@$core.Deprecated('Use localImportStatusDescriptor instead')
const LocalImportStatus$json = {
  '1': 'LocalImportStatus',
  '2': [
    {'1': 'LOCAL_IMPORT_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'LOCAL_IMPORT_STATUS_COMMITTED', '2': 1},
    {'1': 'LOCAL_IMPORT_STATUS_ROLLED_BACK', '2': 2},
  ],
};

/// Descriptor for `LocalImportStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List localImportStatusDescriptor = $convert.base64Decode(
    'ChFMb2NhbEltcG9ydFN0YXR1cxIjCh9MT0NBTF9JTVBPUlRfU1RBVFVTX1VOU1BFQ0lGSUVEEA'
    'ASIQodTE9DQUxfSU1QT1JUX1NUQVRVU19DT01NSVRURUQQARIjCh9MT0NBTF9JTVBPUlRfU1RB'
    'VFVTX1JPTExFRF9CQUNLEAI=');

@$core.Deprecated('Use localImportItemStatusDescriptor instead')
const LocalImportItemStatus$json = {
  '1': 'LocalImportItemStatus',
  '2': [
    {'1': 'LOCAL_IMPORT_ITEM_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'LOCAL_IMPORT_ITEM_STATUS_PENDING', '2': 1},
    {'1': 'LOCAL_IMPORT_ITEM_STATUS_PROMOTED', '2': 2},
    {'1': 'LOCAL_IMPORT_ITEM_STATUS_REJECTED', '2': 3},
    {'1': 'LOCAL_IMPORT_ITEM_STATUS_ROLLED_BACK', '2': 4},
  ],
};

/// Descriptor for `LocalImportItemStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List localImportItemStatusDescriptor = $convert.base64Decode(
    'ChVMb2NhbEltcG9ydEl0ZW1TdGF0dXMSKAokTE9DQUxfSU1QT1JUX0lURU1fU1RBVFVTX1VOU1'
    'BFQ0lGSUVEEAASJAogTE9DQUxfSU1QT1JUX0lURU1fU1RBVFVTX1BFTkRJTkcQARIlCiFMT0NB'
    'TF9JTVBPUlRfSVRFTV9TVEFUVVNfUFJPTU9URUQQAhIlCiFMT0NBTF9JTVBPUlRfSVRFTV9TVE'
    'FUVVNfUkVKRUNURUQQAxIoCiRMT0NBTF9JTVBPUlRfSVRFTV9TVEFUVVNfUk9MTEVEX0JBQ0sQ'
    'BA==');

@$core.Deprecated('Use providerDescriptorDescriptor instead')
const ProviderDescriptor$json = {
  '1': 'ProviderDescriptor',
  '2': [
    {
      '1': 'provider',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.IntegrationProvider',
      '10': 'provider'
    },
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'category', '3': 3, '4': 1, '5': 9, '10': 'category'},
    {'1': 'supported', '3': 4, '4': 1, '5': 8, '10': 'supported'},
    {
      '1': 'unsupported_reason',
      '3': 5,
      '4': 1,
      '5': 9,
      '10': 'unsupportedReason'
    },
    {'1': 'secret_label', '3': 6, '4': 1, '5': 9, '10': 'secretLabel'},
    {'1': 'secret_help', '3': 7, '4': 1, '5': 9, '10': 'secretHelp'},
    {'1': 'account_label', '3': 8, '4': 1, '5': 9, '10': 'accountLabel'},
    {
      '1': 'requires_endpoint',
      '3': 9,
      '4': 1,
      '5': 8,
      '10': 'requiresEndpoint'
    },
    {'1': 'endpoint_label', '3': 10, '4': 1, '5': 9, '10': 'endpointLabel'},
    {'1': 'grants', '3': 11, '4': 3, '5': 9, '10': 'grants'},
  ],
};

/// Descriptor for `ProviderDescriptor`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List providerDescriptorDescriptor = $convert.base64Decode(
    'ChJQcm92aWRlckRlc2NyaXB0b3ISOgoIcHJvdmlkZXIYASABKA4yHi50dXJpbmcudjEuSW50ZW'
    'dyYXRpb25Qcm92aWRlclIIcHJvdmlkZXISIQoMZGlzcGxheV9uYW1lGAIgASgJUgtkaXNwbGF5'
    'TmFtZRIaCghjYXRlZ29yeRgDIAEoCVIIY2F0ZWdvcnkSHAoJc3VwcG9ydGVkGAQgASgIUglzdX'
    'Bwb3J0ZWQSLQoSdW5zdXBwb3J0ZWRfcmVhc29uGAUgASgJUhF1bnN1cHBvcnRlZFJlYXNvbhIh'
    'CgxzZWNyZXRfbGFiZWwYBiABKAlSC3NlY3JldExhYmVsEh8KC3NlY3JldF9oZWxwGAcgASgJUg'
    'pzZWNyZXRIZWxwEiMKDWFjY291bnRfbGFiZWwYCCABKAlSDGFjY291bnRMYWJlbBIrChFyZXF1'
    'aXJlc19lbmRwb2ludBgJIAEoCFIQcmVxdWlyZXNFbmRwb2ludBIlCg5lbmRwb2ludF9sYWJlbB'
    'gKIAEoCVINZW5kcG9pbnRMYWJlbBIWCgZncmFudHMYCyADKAlSBmdyYW50cw==');

@$core.Deprecated('Use connectionDescriptor instead')
const Connection$json = {
  '1': 'Connection',
  '2': [
    {'1': 'connection_id', '3': 1, '4': 1, '5': 9, '10': 'connectionId'},
    {
      '1': 'provider',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.IntegrationProvider',
      '10': 'provider'
    },
    {'1': 'display_name', '3': 3, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'account_label', '3': 4, '4': 1, '5': 9, '10': 'accountLabel'},
    {'1': 'endpoint', '3': 5, '4': 1, '5': 9, '10': 'endpoint'},
    {'1': 'credential_hint', '3': 6, '4': 1, '5': 9, '10': 'credentialHint'},
    {
      '1': 'status',
      '3': 7,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ConnectionStatus',
      '10': 'status'
    },
    {'1': 'granted_scopes', '3': 8, '4': 3, '5': 9, '10': 'grantedScopes'},
    {
      '1': 'consent_granted_at',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'consentGrantedAt'
    },
    {
      '1': 'connected_at',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'connectedAt'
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
      '1': 'updated_at',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
    {
      '1': 'credential_unreadable',
      '3': 13,
      '4': 1,
      '5': 8,
      '10': 'credentialUnreadable'
    },
    {
      '1': 'oauth_registration_id',
      '3': 14,
      '4': 1,
      '5': 9,
      '10': 'oauthRegistrationId'
    },
    {
      '1': 'lifecycle',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.ConnectorLifecycle',
      '10': 'lifecycle'
    },
  ],
};

/// Descriptor for `Connection`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List connectionDescriptor = $convert.base64Decode(
    'CgpDb25uZWN0aW9uEiMKDWNvbm5lY3Rpb25faWQYASABKAlSDGNvbm5lY3Rpb25JZBI6Cghwcm'
    '92aWRlchgCIAEoDjIeLnR1cmluZy52MS5JbnRlZ3JhdGlvblByb3ZpZGVyUghwcm92aWRlchIh'
    'CgxkaXNwbGF5X25hbWUYAyABKAlSC2Rpc3BsYXlOYW1lEiMKDWFjY291bnRfbGFiZWwYBCABKA'
    'lSDGFjY291bnRMYWJlbBIaCghlbmRwb2ludBgFIAEoCVIIZW5kcG9pbnQSJwoPY3JlZGVudGlh'
    'bF9oaW50GAYgASgJUg5jcmVkZW50aWFsSGludBIzCgZzdGF0dXMYByABKA4yGy50dXJpbmcudj'
    'EuQ29ubmVjdGlvblN0YXR1c1IGc3RhdHVzEiUKDmdyYW50ZWRfc2NvcGVzGAggAygJUg1ncmFu'
    'dGVkU2NvcGVzEkgKEmNvbnNlbnRfZ3JhbnRlZF9hdBgJIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi'
    '5UaW1lc3RhbXBSEGNvbnNlbnRHcmFudGVkQXQSPQoMY29ubmVjdGVkX2F0GAogASgLMhouZ29v'
    'Z2xlLnByb3RvYnVmLlRpbWVzdGFtcFILY29ubmVjdGVkQXQSOQoKcmV2b2tlZF9hdBgLIAEoCz'
    'IaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCXJldm9rZWRBdBI5Cgp1cGRhdGVkX2F0GAwg'
    'ASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJdXBkYXRlZEF0EjMKFWNyZWRlbnRpYW'
    'xfdW5yZWFkYWJsZRgNIAEoCFIUY3JlZGVudGlhbFVucmVhZGFibGUSMgoVb2F1dGhfcmVnaXN0'
    'cmF0aW9uX2lkGA4gASgJUhNvYXV0aFJlZ2lzdHJhdGlvbklkEjsKCWxpZmVjeWNsZRgPIAEoCz'
    'IdLnR1cmluZy52MS5Db25uZWN0b3JMaWZlY3ljbGVSCWxpZmVjeWNsZQ==');

@$core.Deprecated('Use oAuthClientRegistrationDescriptor instead')
const OAuthClientRegistration$json = {
  '1': 'OAuthClientRegistration',
  '2': [
    {'1': 'registration_id', '3': 1, '4': 1, '5': 9, '10': 'registrationId'},
    {
      '1': 'provider',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.IntegrationProvider',
      '10': 'provider'
    },
    {'1': 'display_name', '3': 3, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'client_id', '3': 4, '4': 1, '5': 9, '10': 'clientId'},
    {'1': 'has_client_secret', '3': 5, '4': 1, '5': 8, '10': 'hasClientSecret'},
    {
      '1': 'client_secret_hint',
      '3': 6,
      '4': 1,
      '5': 9,
      '10': 'clientSecretHint'
    },
    {'1': 'auth_url', '3': 7, '4': 1, '5': 9, '10': 'authUrl'},
    {'1': 'token_url', '3': 8, '4': 1, '5': 9, '10': 'tokenUrl'},
    {'1': 'revoke_url', '3': 9, '4': 1, '5': 9, '10': 'revokeUrl'},
    {'1': 'redirect_uri', '3': 10, '4': 1, '5': 9, '10': 'redirectUri'},
    {'1': 'scopes', '3': 11, '4': 3, '5': 9, '10': 'scopes'},
    {
      '1': 'status',
      '3': 12,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.OAuthClientStatus',
      '10': 'status'
    },
    {
      '1': 'credential_unreadable',
      '3': 13,
      '4': 1,
      '5': 8,
      '10': 'credentialUnreadable'
    },
    {
      '1': 'created_at',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'updated_at',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
    {
      '1': 'revoked_at',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'revokedAt'
    },
    {
      '1': 'provider_revoke_limit',
      '3': 17,
      '4': 1,
      '5': 9,
      '10': 'providerRevokeLimit'
    },
  ],
};

/// Descriptor for `OAuthClientRegistration`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List oAuthClientRegistrationDescriptor = $convert.base64Decode(
    'ChdPQXV0aENsaWVudFJlZ2lzdHJhdGlvbhInCg9yZWdpc3RyYXRpb25faWQYASABKAlSDnJlZ2'
    'lzdHJhdGlvbklkEjoKCHByb3ZpZGVyGAIgASgOMh4udHVyaW5nLnYxLkludGVncmF0aW9uUHJv'
    'dmlkZXJSCHByb3ZpZGVyEiEKDGRpc3BsYXlfbmFtZRgDIAEoCVILZGlzcGxheU5hbWUSGwoJY2'
    'xpZW50X2lkGAQgASgJUghjbGllbnRJZBIqChFoYXNfY2xpZW50X3NlY3JldBgFIAEoCFIPaGFz'
    'Q2xpZW50U2VjcmV0EiwKEmNsaWVudF9zZWNyZXRfaGludBgGIAEoCVIQY2xpZW50U2VjcmV0SG'
    'ludBIZCghhdXRoX3VybBgHIAEoCVIHYXV0aFVybBIbCgl0b2tlbl91cmwYCCABKAlSCHRva2Vu'
    'VXJsEh0KCnJldm9rZV91cmwYCSABKAlSCXJldm9rZVVybBIhCgxyZWRpcmVjdF91cmkYCiABKA'
    'lSC3JlZGlyZWN0VXJpEhYKBnNjb3BlcxgLIAMoCVIGc2NvcGVzEjQKBnN0YXR1cxgMIAEoDjIc'
    'LnR1cmluZy52MS5PQXV0aENsaWVudFN0YXR1c1IGc3RhdHVzEjMKFWNyZWRlbnRpYWxfdW5yZW'
    'FkYWJsZRgNIAEoCFIUY3JlZGVudGlhbFVucmVhZGFibGUSOQoKY3JlYXRlZF9hdBgOIAEoCzIa'
    'Lmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCWNyZWF0ZWRBdBI5Cgp1cGRhdGVkX2F0GA8gAS'
    'gLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJdXBkYXRlZEF0EjkKCnJldm9rZWRfYXQY'
    'ECABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUglyZXZva2VkQXQSMgoVcHJvdmlkZX'
    'JfcmV2b2tlX2xpbWl0GBEgASgJUhNwcm92aWRlclJldm9rZUxpbWl0');

@$core.Deprecated('Use registerOAuthClientRequestDescriptor instead')
const RegisterOAuthClientRequest$json = {
  '1': 'RegisterOAuthClientRequest',
  '2': [
    {
      '1': 'provider',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.IntegrationProvider',
      '10': 'provider'
    },
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'client_id', '3': 3, '4': 1, '5': 9, '10': 'clientId'},
    {'1': 'client_secret', '3': 4, '4': 1, '5': 9, '10': 'clientSecret'},
    {'1': 'auth_url', '3': 5, '4': 1, '5': 9, '10': 'authUrl'},
    {'1': 'token_url', '3': 6, '4': 1, '5': 9, '10': 'tokenUrl'},
    {'1': 'revoke_url', '3': 7, '4': 1, '5': 9, '10': 'revokeUrl'},
    {'1': 'redirect_uri', '3': 8, '4': 1, '5': 9, '10': 'redirectUri'},
    {'1': 'scopes', '3': 9, '4': 3, '5': 9, '10': 'scopes'},
  ],
};

/// Descriptor for `RegisterOAuthClientRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List registerOAuthClientRequestDescriptor = $convert.base64Decode(
    'ChpSZWdpc3Rlck9BdXRoQ2xpZW50UmVxdWVzdBI6Cghwcm92aWRlchgBIAEoDjIeLnR1cmluZy'
    '52MS5JbnRlZ3JhdGlvblByb3ZpZGVyUghwcm92aWRlchIhCgxkaXNwbGF5X25hbWUYAiABKAlS'
    'C2Rpc3BsYXlOYW1lEhsKCWNsaWVudF9pZBgDIAEoCVIIY2xpZW50SWQSIwoNY2xpZW50X3NlY3'
    'JldBgEIAEoCVIMY2xpZW50U2VjcmV0EhkKCGF1dGhfdXJsGAUgASgJUgdhdXRoVXJsEhsKCXRv'
    'a2VuX3VybBgGIAEoCVIIdG9rZW5VcmwSHQoKcmV2b2tlX3VybBgHIAEoCVIJcmV2b2tlVXJsEi'
    'EKDHJlZGlyZWN0X3VyaRgIIAEoCVILcmVkaXJlY3RVcmkSFgoGc2NvcGVzGAkgAygJUgZzY29w'
    'ZXM=');

@$core.Deprecated('Use listOAuthClientsRequestDescriptor instead')
const ListOAuthClientsRequest$json = {
  '1': 'ListOAuthClientsRequest',
};

/// Descriptor for `ListOAuthClientsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listOAuthClientsRequestDescriptor =
    $convert.base64Decode('ChdMaXN0T0F1dGhDbGllbnRzUmVxdWVzdA==');

@$core.Deprecated('Use listOAuthClientsResponseDescriptor instead')
const ListOAuthClientsResponse$json = {
  '1': 'ListOAuthClientsResponse',
  '2': [
    {
      '1': 'registrations',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.OAuthClientRegistration',
      '10': 'registrations'
    },
  ],
};

/// Descriptor for `ListOAuthClientsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listOAuthClientsResponseDescriptor =
    $convert.base64Decode(
        'ChhMaXN0T0F1dGhDbGllbnRzUmVzcG9uc2USSAoNcmVnaXN0cmF0aW9ucxgBIAMoCzIiLnR1cm'
        'luZy52MS5PQXV0aENsaWVudFJlZ2lzdHJhdGlvblINcmVnaXN0cmF0aW9ucw==');

@$core.Deprecated('Use revokeOAuthClientRequestDescriptor instead')
const RevokeOAuthClientRequest$json = {
  '1': 'RevokeOAuthClientRequest',
  '2': [
    {'1': 'registration_id', '3': 1, '4': 1, '5': 9, '10': 'registrationId'},
  ],
};

/// Descriptor for `RevokeOAuthClientRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List revokeOAuthClientRequestDescriptor =
    $convert.base64Decode(
        'ChhSZXZva2VPQXV0aENsaWVudFJlcXVlc3QSJwoPcmVnaXN0cmF0aW9uX2lkGAEgASgJUg5yZW'
        'dpc3RyYXRpb25JZA==');

@$core.Deprecated('Use deleteOAuthClientRequestDescriptor instead')
const DeleteOAuthClientRequest$json = {
  '1': 'DeleteOAuthClientRequest',
  '2': [
    {'1': 'registration_id', '3': 1, '4': 1, '5': 9, '10': 'registrationId'},
  ],
};

/// Descriptor for `DeleteOAuthClientRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteOAuthClientRequestDescriptor =
    $convert.base64Decode(
        'ChhEZWxldGVPQXV0aENsaWVudFJlcXVlc3QSJwoPcmVnaXN0cmF0aW9uX2lkGAEgASgJUg5yZW'
        'dpc3RyYXRpb25JZA==');

@$core.Deprecated('Use deleteOAuthClientResponseDescriptor instead')
const DeleteOAuthClientResponse$json = {
  '1': 'DeleteOAuthClientResponse',
};

/// Descriptor for `DeleteOAuthClientResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteOAuthClientResponseDescriptor =
    $convert.base64Decode('ChlEZWxldGVPQXV0aENsaWVudFJlc3BvbnNl');

@$core.Deprecated('Use beginOAuthAuthorizationRequestDescriptor instead')
const BeginOAuthAuthorizationRequest$json = {
  '1': 'BeginOAuthAuthorizationRequest',
  '2': [
    {'1': 'registration_id', '3': 1, '4': 1, '5': 9, '10': 'registrationId'},
    {'1': 'connection_id', '3': 2, '4': 1, '5': 9, '10': 'connectionId'},
    {'1': 'display_name', '3': 3, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'account_label', '3': 4, '4': 1, '5': 9, '10': 'accountLabel'},
    {'1': 'endpoint', '3': 5, '4': 1, '5': 9, '10': 'endpoint'},
    {'1': 'requested_scopes', '3': 6, '4': 3, '5': 9, '10': 'requestedScopes'},
    {
      '1': 'consent_acknowledged',
      '3': 7,
      '4': 1,
      '5': 8,
      '10': 'consentAcknowledged'
    },
  ],
};

/// Descriptor for `BeginOAuthAuthorizationRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List beginOAuthAuthorizationRequestDescriptor = $convert.base64Decode(
    'Ch5CZWdpbk9BdXRoQXV0aG9yaXphdGlvblJlcXVlc3QSJwoPcmVnaXN0cmF0aW9uX2lkGAEgAS'
    'gJUg5yZWdpc3RyYXRpb25JZBIjCg1jb25uZWN0aW9uX2lkGAIgASgJUgxjb25uZWN0aW9uSWQS'
    'IQoMZGlzcGxheV9uYW1lGAMgASgJUgtkaXNwbGF5TmFtZRIjCg1hY2NvdW50X2xhYmVsGAQgAS'
    'gJUgxhY2NvdW50TGFiZWwSGgoIZW5kcG9pbnQYBSABKAlSCGVuZHBvaW50EikKEHJlcXVlc3Rl'
    'ZF9zY29wZXMYBiADKAlSD3JlcXVlc3RlZFNjb3BlcxIxChRjb25zZW50X2Fja25vd2xlZGdlZB'
    'gHIAEoCFITY29uc2VudEFja25vd2xlZGdlZA==');

@$core.Deprecated('Use beginOAuthAuthorizationResponseDescriptor instead')
const BeginOAuthAuthorizationResponse$json = {
  '1': 'BeginOAuthAuthorizationResponse',
  '2': [
    {'1': 'auth_session_id', '3': 1, '4': 1, '5': 9, '10': 'authSessionId'},
    {
      '1': 'authorization_url',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'authorizationUrl'
    },
    {'1': 'state', '3': 3, '4': 1, '5': 9, '10': 'state'},
    {'1': 'nonce', '3': 4, '4': 1, '5': 9, '10': 'nonce'},
    {'1': 'frozen_scopes', '3': 5, '4': 3, '5': 9, '10': 'frozenScopes'},
    {
      '1': 'requires_reconsent',
      '3': 6,
      '4': 1,
      '5': 8,
      '10': 'requiresReconsent'
    },
    {
      '1': 'provider_revoke_limit',
      '3': 7,
      '4': 1,
      '5': 9,
      '10': 'providerRevokeLimit'
    },
    {
      '1': 'expires_at',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'expiresAt'
    },
  ],
};

/// Descriptor for `BeginOAuthAuthorizationResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List beginOAuthAuthorizationResponseDescriptor = $convert.base64Decode(
    'Ch9CZWdpbk9BdXRoQXV0aG9yaXphdGlvblJlc3BvbnNlEiYKD2F1dGhfc2Vzc2lvbl9pZBgBIA'
    'EoCVINYXV0aFNlc3Npb25JZBIrChFhdXRob3JpemF0aW9uX3VybBgCIAEoCVIQYXV0aG9yaXph'
    'dGlvblVybBIUCgVzdGF0ZRgDIAEoCVIFc3RhdGUSFAoFbm9uY2UYBCABKAlSBW5vbmNlEiMKDW'
    'Zyb3plbl9zY29wZXMYBSADKAlSDGZyb3plblNjb3BlcxItChJyZXF1aXJlc19yZWNvbnNlbnQY'
    'BiABKAhSEXJlcXVpcmVzUmVjb25zZW50EjIKFXByb3ZpZGVyX3Jldm9rZV9saW1pdBgHIAEoCV'
    'ITcHJvdmlkZXJSZXZva2VMaW1pdBI5CgpleHBpcmVzX2F0GAggASgLMhouZ29vZ2xlLnByb3Rv'
    'YnVmLlRpbWVzdGFtcFIJZXhwaXJlc0F0');

@$core.Deprecated('Use completeOAuthAuthorizationRequestDescriptor instead')
const CompleteOAuthAuthorizationRequest$json = {
  '1': 'CompleteOAuthAuthorizationRequest',
  '2': [
    {'1': 'auth_session_id', '3': 1, '4': 1, '5': 9, '10': 'authSessionId'},
    {'1': 'code', '3': 2, '4': 1, '5': 9, '10': 'code'},
    {'1': 'state', '3': 3, '4': 1, '5': 9, '10': 'state'},
    {'1': 'nonce', '3': 4, '4': 1, '5': 9, '10': 'nonce'},
  ],
};

/// Descriptor for `CompleteOAuthAuthorizationRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List completeOAuthAuthorizationRequestDescriptor =
    $convert.base64Decode(
        'CiFDb21wbGV0ZU9BdXRoQXV0aG9yaXphdGlvblJlcXVlc3QSJgoPYXV0aF9zZXNzaW9uX2lkGA'
        'EgASgJUg1hdXRoU2Vzc2lvbklkEhIKBGNvZGUYAiABKAlSBGNvZGUSFAoFc3RhdGUYAyABKAlS'
        'BXN0YXRlEhQKBW5vbmNlGAQgASgJUgVub25jZQ==');

@$core.Deprecated('Use completeOAuthAuthorizationResponseDescriptor instead')
const CompleteOAuthAuthorizationResponse$json = {
  '1': 'CompleteOAuthAuthorizationResponse',
  '2': [
    {
      '1': 'connection',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.Connection',
      '10': 'connection'
    },
    {'1': 'rotated', '3': 2, '4': 1, '5': 8, '10': 'rotated'},
    {
      '1': 'provider_revoke_limit',
      '3': 3,
      '4': 1,
      '5': 9,
      '10': 'providerRevokeLimit'
    },
  ],
};

/// Descriptor for `CompleteOAuthAuthorizationResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List completeOAuthAuthorizationResponseDescriptor =
    $convert.base64Decode(
        'CiJDb21wbGV0ZU9BdXRoQXV0aG9yaXphdGlvblJlc3BvbnNlEjUKCmNvbm5lY3Rpb24YASABKA'
        'syFS50dXJpbmcudjEuQ29ubmVjdGlvblIKY29ubmVjdGlvbhIYCgdyb3RhdGVkGAIgASgIUgdy'
        'b3RhdGVkEjIKFXByb3ZpZGVyX3Jldm9rZV9saW1pdBgDIAEoCVITcHJvdmlkZXJSZXZva2VMaW'
        '1pdA==');

@$core.Deprecated('Use rotateConnectionCredentialRequestDescriptor instead')
const RotateConnectionCredentialRequest$json = {
  '1': 'RotateConnectionCredentialRequest',
  '2': [
    {'1': 'connection_id', '3': 1, '4': 1, '5': 9, '10': 'connectionId'},
    {'1': 'credential', '3': 2, '4': 1, '5': 9, '10': 'credential'},
    {'1': 'widened_scopes', '3': 3, '4': 3, '5': 9, '10': 'widenedScopes'},
    {
      '1': 'consent_acknowledged',
      '3': 4,
      '4': 1,
      '5': 8,
      '10': 'consentAcknowledged'
    },
  ],
};

/// Descriptor for `RotateConnectionCredentialRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rotateConnectionCredentialRequestDescriptor =
    $convert.base64Decode(
        'CiFSb3RhdGVDb25uZWN0aW9uQ3JlZGVudGlhbFJlcXVlc3QSIwoNY29ubmVjdGlvbl9pZBgBIA'
        'EoCVIMY29ubmVjdGlvbklkEh4KCmNyZWRlbnRpYWwYAiABKAlSCmNyZWRlbnRpYWwSJQoOd2lk'
        'ZW5lZF9zY29wZXMYAyADKAlSDXdpZGVuZWRTY29wZXMSMQoUY29uc2VudF9hY2tub3dsZWRnZW'
        'QYBCABKAhSE2NvbnNlbnRBY2tub3dsZWRnZWQ=');

@$core.Deprecated('Use rotateConnectionCredentialResponseDescriptor instead')
const RotateConnectionCredentialResponse$json = {
  '1': 'RotateConnectionCredentialResponse',
  '2': [
    {
      '1': 'connection',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.Connection',
      '10': 'connection'
    },
    {
      '1': 'provider_revoke_limit',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'providerRevokeLimit'
    },
  ],
};

/// Descriptor for `RotateConnectionCredentialResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rotateConnectionCredentialResponseDescriptor =
    $convert.base64Decode(
        'CiJSb3RhdGVDb25uZWN0aW9uQ3JlZGVudGlhbFJlc3BvbnNlEjUKCmNvbm5lY3Rpb24YASABKA'
        'syFS50dXJpbmcudjEuQ29ubmVjdGlvblIKY29ubmVjdGlvbhIyChVwcm92aWRlcl9yZXZva2Vf'
        'bGltaXQYAiABKAlSE3Byb3ZpZGVyUmV2b2tlTGltaXQ=');

@$core.Deprecated('Use connectorLifecycleDescriptor instead')
const ConnectorLifecycle$json = {
  '1': 'ConnectorLifecycle',
  '2': [
    {'1': 'connection_id', '3': 1, '4': 1, '5': 9, '10': 'connectionId'},
    {
      '1': 'provider',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.IntegrationProvider',
      '10': 'provider'
    },
    {'1': 'trust_class', '3': 3, '4': 1, '5': 9, '10': 'trustClass'},
    {'1': 'sync_cursor', '3': 4, '4': 1, '5': 9, '10': 'syncCursor'},
    {'1': 'sync_generation', '3': 5, '4': 1, '5': 3, '10': 'syncGeneration'},
    {
      '1': 'sync_state',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ConnectorSyncState',
      '10': 'syncState'
    },
    {'1': 'scope_snapshot', '3': 7, '4': 3, '5': 9, '10': 'scopeSnapshot'},
    {
      '1': 'provider_revoke_limit',
      '3': 8,
      '4': 1,
      '5': 9,
      '10': 'providerRevokeLimit'
    },
    {
      '1': 'active_source_items',
      '3': 9,
      '4': 1,
      '5': 5,
      '10': 'activeSourceItems'
    },
    {
      '1': 'deleted_source_items',
      '3': 10,
      '4': 1,
      '5': 5,
      '10': 'deletedSourceItems'
    },
    {'1': 'last_error_code', '3': 11, '4': 1, '5': 9, '10': 'lastErrorCode'},
    {
      '1': 'last_synced_at',
      '3': 12,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'lastSyncedAt'
    },
    {
      '1': 'last_rotated_at',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'lastRotatedAt'
    },
    {
      '1': 'revoked_at',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'revokedAt'
    },
    {
      '1': 'updated_at',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
  ],
};

/// Descriptor for `ConnectorLifecycle`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List connectorLifecycleDescriptor = $convert.base64Decode(
    'ChJDb25uZWN0b3JMaWZlY3ljbGUSIwoNY29ubmVjdGlvbl9pZBgBIAEoCVIMY29ubmVjdGlvbk'
    'lkEjoKCHByb3ZpZGVyGAIgASgOMh4udHVyaW5nLnYxLkludGVncmF0aW9uUHJvdmlkZXJSCHBy'
    'b3ZpZGVyEh8KC3RydXN0X2NsYXNzGAMgASgJUgp0cnVzdENsYXNzEh8KC3N5bmNfY3Vyc29yGA'
    'QgASgJUgpzeW5jQ3Vyc29yEicKD3N5bmNfZ2VuZXJhdGlvbhgFIAEoA1IOc3luY0dlbmVyYXRp'
    'b24SPAoKc3luY19zdGF0ZRgGIAEoDjIdLnR1cmluZy52MS5Db25uZWN0b3JTeW5jU3RhdGVSCX'
    'N5bmNTdGF0ZRIlCg5zY29wZV9zbmFwc2hvdBgHIAMoCVINc2NvcGVTbmFwc2hvdBIyChVwcm92'
    'aWRlcl9yZXZva2VfbGltaXQYCCABKAlSE3Byb3ZpZGVyUmV2b2tlTGltaXQSLgoTYWN0aXZlX3'
    'NvdXJjZV9pdGVtcxgJIAEoBVIRYWN0aXZlU291cmNlSXRlbXMSMAoUZGVsZXRlZF9zb3VyY2Vf'
    'aXRlbXMYCiABKAVSEmRlbGV0ZWRTb3VyY2VJdGVtcxImCg9sYXN0X2Vycm9yX2NvZGUYCyABKA'
    'lSDWxhc3RFcnJvckNvZGUSQAoObGFzdF9zeW5jZWRfYXQYDCABKAsyGi5nb29nbGUucHJvdG9i'
    'dWYuVGltZXN0YW1wUgxsYXN0U3luY2VkQXQSQgoPbGFzdF9yb3RhdGVkX2F0GA0gASgLMhouZ2'
    '9vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFINbGFzdFJvdGF0ZWRBdBI5CgpyZXZva2VkX2F0GA4g'
    'ASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJcmV2b2tlZEF0EjkKCnVwZGF0ZWRfYX'
    'QYDyABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUgl1cGRhdGVkQXQ=');

@$core.Deprecated('Use getConnectorLifecycleRequestDescriptor instead')
const GetConnectorLifecycleRequest$json = {
  '1': 'GetConnectorLifecycleRequest',
  '2': [
    {'1': 'connection_id', '3': 1, '4': 1, '5': 9, '10': 'connectionId'},
  ],
};

/// Descriptor for `GetConnectorLifecycleRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getConnectorLifecycleRequestDescriptor =
    $convert.base64Decode(
        'ChxHZXRDb25uZWN0b3JMaWZlY3ljbGVSZXF1ZXN0EiMKDWNvbm5lY3Rpb25faWQYASABKAlSDG'
        'Nvbm5lY3Rpb25JZA==');

@$core
    .Deprecated('Use propagateConnectorSourceDeletionRequestDescriptor instead')
const PropagateConnectorSourceDeletionRequest$json = {
  '1': 'PropagateConnectorSourceDeletionRequest',
  '2': [
    {'1': 'connection_id', '3': 1, '4': 1, '5': 9, '10': 'connectionId'},
    {'1': 'external_item_ids', '3': 2, '4': 3, '5': 9, '10': 'externalItemIds'},
  ],
};

/// Descriptor for `PropagateConnectorSourceDeletionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List propagateConnectorSourceDeletionRequestDescriptor =
    $convert.base64Decode(
        'CidQcm9wYWdhdGVDb25uZWN0b3JTb3VyY2VEZWxldGlvblJlcXVlc3QSIwoNY29ubmVjdGlvbl'
        '9pZBgBIAEoCVIMY29ubmVjdGlvbklkEioKEWV4dGVybmFsX2l0ZW1faWRzGAIgAygJUg9leHRl'
        'cm5hbEl0ZW1JZHM=');

@$core.Deprecated(
    'Use propagateConnectorSourceDeletionResponseDescriptor instead')
const PropagateConnectorSourceDeletionResponse$json = {
  '1': 'PropagateConnectorSourceDeletionResponse',
  '2': [
    {'1': 'connection_id', '3': 1, '4': 1, '5': 9, '10': 'connectionId'},
    {
      '1': 'items_marked_deleted',
      '3': 2,
      '4': 1,
      '5': 5,
      '10': 'itemsMarkedDeleted'
    },
    {
      '1': 'candidates_removed',
      '3': 3,
      '4': 1,
      '5': 5,
      '10': 'candidatesRemoved'
    },
    {'1': 'notes_withdrawn', '3': 4, '4': 1, '5': 5, '10': 'notesWithdrawn'},
  ],
};

/// Descriptor for `PropagateConnectorSourceDeletionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List propagateConnectorSourceDeletionResponseDescriptor =
    $convert.base64Decode(
        'CihQcm9wYWdhdGVDb25uZWN0b3JTb3VyY2VEZWxldGlvblJlc3BvbnNlEiMKDWNvbm5lY3Rpb2'
        '5faWQYASABKAlSDGNvbm5lY3Rpb25JZBIwChRpdGVtc19tYXJrZWRfZGVsZXRlZBgCIAEoBVIS'
        'aXRlbXNNYXJrZWREZWxldGVkEi0KEmNhbmRpZGF0ZXNfcmVtb3ZlZBgDIAEoBVIRY2FuZGlkYX'
        'Rlc1JlbW92ZWQSJwoPbm90ZXNfd2l0aGRyYXduGAQgASgFUg5ub3Rlc1dpdGhkcmF3bg==');

@$core.Deprecated('Use localImportPreviewItemDescriptor instead')
const LocalImportPreviewItem$json = {
  '1': 'LocalImportPreviewItem',
  '2': [
    {'1': 'item_key', '3': 1, '4': 1, '5': 9, '10': 'itemKey'},
    {'1': 'title', '3': 2, '4': 1, '5': 9, '10': 'title'},
    {'1': 'body_preview', '3': 3, '4': 1, '5': 9, '10': 'bodyPreview'},
    {'1': 'content_hash', '3': 4, '4': 1, '5': 9, '10': 'contentHash'},
    {'1': 'already_imported', '3': 5, '4': 1, '5': 8, '10': 'alreadyImported'},
    {'1': 'target_kind', '3': 6, '4': 1, '5': 9, '10': 'targetKind'},
    {
      '1': 'ignored_claim_notice',
      '3': 7,
      '4': 1,
      '5': 9,
      '10': 'ignoredClaimNotice'
    },
  ],
};

/// Descriptor for `LocalImportPreviewItem`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List localImportPreviewItemDescriptor = $convert.base64Decode(
    'ChZMb2NhbEltcG9ydFByZXZpZXdJdGVtEhkKCGl0ZW1fa2V5GAEgASgJUgdpdGVtS2V5EhQKBX'
    'RpdGxlGAIgASgJUgV0aXRsZRIhCgxib2R5X3ByZXZpZXcYAyABKAlSC2JvZHlQcmV2aWV3EiEK'
    'DGNvbnRlbnRfaGFzaBgEIAEoCVILY29udGVudEhhc2gSKQoQYWxyZWFkeV9pbXBvcnRlZBgFIA'
    'EoCFIPYWxyZWFkeUltcG9ydGVkEh8KC3RhcmdldF9raW5kGAYgASgJUgp0YXJnZXRLaW5kEjAK'
    'FGlnbm9yZWRfY2xhaW1fbm90aWNlGAcgASgJUhJpZ25vcmVkQ2xhaW1Ob3RpY2U=');

@$core.Deprecated('Use previewLocalImportRequestDescriptor instead')
const PreviewLocalImportRequest$json = {
  '1': 'PreviewLocalImportRequest',
  '2': [
    {'1': 'source_identity', '3': 1, '4': 1, '5': 9, '10': 'sourceIdentity'},
    {
      '1': 'format',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.LocalImportFormat',
      '10': 'format'
    },
    {'1': 'content', '3': 3, '4': 1, '5': 9, '10': 'content'},
  ],
};

/// Descriptor for `PreviewLocalImportRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List previewLocalImportRequestDescriptor = $convert.base64Decode(
    'ChlQcmV2aWV3TG9jYWxJbXBvcnRSZXF1ZXN0EicKD3NvdXJjZV9pZGVudGl0eRgBIAEoCVIOc2'
    '91cmNlSWRlbnRpdHkSNAoGZm9ybWF0GAIgASgOMhwudHVyaW5nLnYxLkxvY2FsSW1wb3J0Rm9y'
    'bWF0UgZmb3JtYXQSGAoHY29udGVudBgDIAEoCVIHY29udGVudA==');

@$core.Deprecated('Use previewLocalImportResponseDescriptor instead')
const PreviewLocalImportResponse$json = {
  '1': 'PreviewLocalImportResponse',
  '2': [
    {'1': 'source_identity', '3': 1, '4': 1, '5': 9, '10': 'sourceIdentity'},
    {
      '1': 'format',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.LocalImportFormat',
      '10': 'format'
    },
    {'1': 'payload_sha256', '3': 3, '4': 1, '5': 9, '10': 'payloadSha256'},
    {'1': 'already_imported', '3': 4, '4': 1, '5': 8, '10': 'alreadyImported'},
    {
      '1': 'existing_import_id',
      '3': 5,
      '4': 1,
      '5': 9,
      '10': 'existingImportId'
    },
    {'1': 'new_item_count', '3': 6, '4': 1, '5': 5, '10': 'newItemCount'},
    {
      '1': 'duplicate_item_count',
      '3': 7,
      '4': 1,
      '5': 5,
      '10': 'duplicateItemCount'
    },
    {
      '1': 'items',
      '3': 8,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.LocalImportPreviewItem',
      '10': 'items'
    },
    {'1': 'warnings', '3': 9, '4': 3, '5': 9, '10': 'warnings'},
  ],
};

/// Descriptor for `PreviewLocalImportResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List previewLocalImportResponseDescriptor = $convert.base64Decode(
    'ChpQcmV2aWV3TG9jYWxJbXBvcnRSZXNwb25zZRInCg9zb3VyY2VfaWRlbnRpdHkYASABKAlSDn'
    'NvdXJjZUlkZW50aXR5EjQKBmZvcm1hdBgCIAEoDjIcLnR1cmluZy52MS5Mb2NhbEltcG9ydEZv'
    'cm1hdFIGZm9ybWF0EiUKDnBheWxvYWRfc2hhMjU2GAMgASgJUg1wYXlsb2FkU2hhMjU2EikKEG'
    'FscmVhZHlfaW1wb3J0ZWQYBCABKAhSD2FscmVhZHlJbXBvcnRlZBIsChJleGlzdGluZ19pbXBv'
    'cnRfaWQYBSABKAlSEGV4aXN0aW5nSW1wb3J0SWQSJAoObmV3X2l0ZW1fY291bnQYBiABKAVSDG'
    '5ld0l0ZW1Db3VudBIwChRkdXBsaWNhdGVfaXRlbV9jb3VudBgHIAEoBVISZHVwbGljYXRlSXRl'
    'bUNvdW50EjcKBWl0ZW1zGAggAygLMiEudHVyaW5nLnYxLkxvY2FsSW1wb3J0UHJldmlld0l0ZW'
    '1SBWl0ZW1zEhoKCHdhcm5pbmdzGAkgAygJUgh3YXJuaW5ncw==');

@$core.Deprecated('Use commitLocalImportRequestDescriptor instead')
const CommitLocalImportRequest$json = {
  '1': 'CommitLocalImportRequest',
  '2': [
    {'1': 'source_identity', '3': 1, '4': 1, '5': 9, '10': 'sourceIdentity'},
    {
      '1': 'format',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.LocalImportFormat',
      '10': 'format'
    },
    {'1': 'content', '3': 3, '4': 1, '5': 9, '10': 'content'},
    {
      '1': 'expected_payload_sha256',
      '3': 4,
      '4': 1,
      '5': 9,
      '10': 'expectedPayloadSha256'
    },
  ],
};

/// Descriptor for `CommitLocalImportRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List commitLocalImportRequestDescriptor = $convert.base64Decode(
    'ChhDb21taXRMb2NhbEltcG9ydFJlcXVlc3QSJwoPc291cmNlX2lkZW50aXR5GAEgASgJUg5zb3'
    'VyY2VJZGVudGl0eRI0CgZmb3JtYXQYAiABKA4yHC50dXJpbmcudjEuTG9jYWxJbXBvcnRGb3Jt'
    'YXRSBmZvcm1hdBIYCgdjb250ZW50GAMgASgJUgdjb250ZW50EjYKF2V4cGVjdGVkX3BheWxvYW'
    'Rfc2hhMjU2GAQgASgJUhVleHBlY3RlZFBheWxvYWRTaGEyNTY=');

@$core.Deprecated('Use localImportItemDescriptor instead')
const LocalImportItem$json = {
  '1': 'LocalImportItem',
  '2': [
    {'1': 'item_id', '3': 1, '4': 1, '5': 9, '10': 'itemId'},
    {'1': 'item_key', '3': 2, '4': 1, '5': 9, '10': 'itemKey'},
    {'1': 'title', '3': 3, '4': 1, '5': 9, '10': 'title'},
    {'1': 'content_hash', '3': 4, '4': 1, '5': 9, '10': 'contentHash'},
    {'1': 'inbox_path', '3': 5, '4': 1, '5': 9, '10': 'inboxPath'},
    {'1': 'note_id', '3': 6, '4': 1, '5': 9, '10': 'noteId'},
    {'1': 'promoted_note_id', '3': 7, '4': 1, '5': 9, '10': 'promotedNoteId'},
    {
      '1': 'status',
      '3': 8,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.LocalImportItemStatus',
      '10': 'status'
    },
    {
      '1': 'created_at',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'updated_at',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
  ],
};

/// Descriptor for `LocalImportItem`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List localImportItemDescriptor = $convert.base64Decode(
    'Cg9Mb2NhbEltcG9ydEl0ZW0SFwoHaXRlbV9pZBgBIAEoCVIGaXRlbUlkEhkKCGl0ZW1fa2V5GA'
    'IgASgJUgdpdGVtS2V5EhQKBXRpdGxlGAMgASgJUgV0aXRsZRIhCgxjb250ZW50X2hhc2gYBCAB'
    'KAlSC2NvbnRlbnRIYXNoEh0KCmluYm94X3BhdGgYBSABKAlSCWluYm94UGF0aBIXCgdub3RlX2'
    'lkGAYgASgJUgZub3RlSWQSKAoQcHJvbW90ZWRfbm90ZV9pZBgHIAEoCVIOcHJvbW90ZWROb3Rl'
    'SWQSOAoGc3RhdHVzGAggASgOMiAudHVyaW5nLnYxLkxvY2FsSW1wb3J0SXRlbVN0YXR1c1IGc3'
    'RhdHVzEjkKCmNyZWF0ZWRfYXQYCSABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUglj'
    'cmVhdGVkQXQSOQoKdXBkYXRlZF9hdBgKIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbX'
    'BSCXVwZGF0ZWRBdA==');

@$core.Deprecated('Use localImportRecordDescriptor instead')
const LocalImportRecord$json = {
  '1': 'LocalImportRecord',
  '2': [
    {'1': 'import_id', '3': 1, '4': 1, '5': 9, '10': 'importId'},
    {'1': 'source_identity', '3': 2, '4': 1, '5': 9, '10': 'sourceIdentity'},
    {
      '1': 'format',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.LocalImportFormat',
      '10': 'format'
    },
    {'1': 'payload_sha256', '3': 4, '4': 1, '5': 9, '10': 'payloadSha256'},
    {
      '1': 'status',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.LocalImportStatus',
      '10': 'status'
    },
    {'1': 'item_count', '3': 6, '4': 1, '5': 5, '10': 'itemCount'},
    {'1': 'pending_count', '3': 7, '4': 1, '5': 5, '10': 'pendingCount'},
    {'1': 'promoted_count', '3': 8, '4': 1, '5': 5, '10': 'promotedCount'},
    {
      '1': 'idempotent_replay',
      '3': 9,
      '4': 1,
      '5': 8,
      '10': 'idempotentReplay'
    },
    {
      '1': 'created_at',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'rolled_back_at',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'rolledBackAt'
    },
    {
      '1': 'items',
      '3': 12,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.LocalImportItem',
      '10': 'items'
    },
  ],
};

/// Descriptor for `LocalImportRecord`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List localImportRecordDescriptor = $convert.base64Decode(
    'ChFMb2NhbEltcG9ydFJlY29yZBIbCglpbXBvcnRfaWQYASABKAlSCGltcG9ydElkEicKD3NvdX'
    'JjZV9pZGVudGl0eRgCIAEoCVIOc291cmNlSWRlbnRpdHkSNAoGZm9ybWF0GAMgASgOMhwudHVy'
    'aW5nLnYxLkxvY2FsSW1wb3J0Rm9ybWF0UgZmb3JtYXQSJQoOcGF5bG9hZF9zaGEyNTYYBCABKA'
    'lSDXBheWxvYWRTaGEyNTYSNAoGc3RhdHVzGAUgASgOMhwudHVyaW5nLnYxLkxvY2FsSW1wb3J0'
    'U3RhdHVzUgZzdGF0dXMSHQoKaXRlbV9jb3VudBgGIAEoBVIJaXRlbUNvdW50EiMKDXBlbmRpbm'
    'dfY291bnQYByABKAVSDHBlbmRpbmdDb3VudBIlCg5wcm9tb3RlZF9jb3VudBgIIAEoBVINcHJv'
    'bW90ZWRDb3VudBIrChFpZGVtcG90ZW50X3JlcGxheRgJIAEoCFIQaWRlbXBvdGVudFJlcGxheR'
    'I5CgpjcmVhdGVkX2F0GAogASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJY3JlYXRl'
    'ZEF0EkAKDnJvbGxlZF9iYWNrX2F0GAsgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcF'
    'IMcm9sbGVkQmFja0F0EjAKBWl0ZW1zGAwgAygLMhoudHVyaW5nLnYxLkxvY2FsSW1wb3J0SXRl'
    'bVIFaXRlbXM=');

@$core.Deprecated('Use listLocalImportsRequestDescriptor instead')
const ListLocalImportsRequest$json = {
  '1': 'ListLocalImportsRequest',
};

/// Descriptor for `ListLocalImportsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listLocalImportsRequestDescriptor =
    $convert.base64Decode('ChdMaXN0TG9jYWxJbXBvcnRzUmVxdWVzdA==');

@$core.Deprecated('Use listLocalImportsResponseDescriptor instead')
const ListLocalImportsResponse$json = {
  '1': 'ListLocalImportsResponse',
  '2': [
    {
      '1': 'imports',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.LocalImportRecord',
      '10': 'imports'
    },
  ],
};

/// Descriptor for `ListLocalImportsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listLocalImportsResponseDescriptor =
    $convert.base64Decode(
        'ChhMaXN0TG9jYWxJbXBvcnRzUmVzcG9uc2USNgoHaW1wb3J0cxgBIAMoCzIcLnR1cmluZy52MS'
        '5Mb2NhbEltcG9ydFJlY29yZFIHaW1wb3J0cw==');

@$core.Deprecated('Use promoteLocalImportItemRequestDescriptor instead')
const PromoteLocalImportItemRequest$json = {
  '1': 'PromoteLocalImportItemRequest',
  '2': [
    {'1': 'import_id', '3': 1, '4': 1, '5': 9, '10': 'importId'},
    {'1': 'item_id', '3': 2, '4': 1, '5': 9, '10': 'itemId'},
    {
      '1': 'expected_content_hash',
      '3': 3,
      '4': 1,
      '5': 9,
      '10': 'expectedContentHash'
    },
  ],
};

/// Descriptor for `PromoteLocalImportItemRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List promoteLocalImportItemRequestDescriptor =
    $convert.base64Decode(
        'Ch1Qcm9tb3RlTG9jYWxJbXBvcnRJdGVtUmVxdWVzdBIbCglpbXBvcnRfaWQYASABKAlSCGltcG'
        '9ydElkEhcKB2l0ZW1faWQYAiABKAlSBml0ZW1JZBIyChVleHBlY3RlZF9jb250ZW50X2hhc2gY'
        'AyABKAlSE2V4cGVjdGVkQ29udGVudEhhc2g=');

@$core.Deprecated('Use promoteLocalImportItemResponseDescriptor instead')
const PromoteLocalImportItemResponse$json = {
  '1': 'PromoteLocalImportItemResponse',
  '2': [
    {
      '1': 'item',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.LocalImportItem',
      '10': 'item'
    },
    {'1': 'promoted_note_id', '3': 2, '4': 1, '5': 9, '10': 'promotedNoteId'},
  ],
};

/// Descriptor for `PromoteLocalImportItemResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List promoteLocalImportItemResponseDescriptor =
    $convert.base64Decode(
        'Ch5Qcm9tb3RlTG9jYWxJbXBvcnRJdGVtUmVzcG9uc2USLgoEaXRlbRgBIAEoCzIaLnR1cmluZy'
        '52MS5Mb2NhbEltcG9ydEl0ZW1SBGl0ZW0SKAoQcHJvbW90ZWRfbm90ZV9pZBgCIAEoCVIOcHJv'
        'bW90ZWROb3RlSWQ=');

@$core.Deprecated('Use rollbackLocalImportRequestDescriptor instead')
const RollbackLocalImportRequest$json = {
  '1': 'RollbackLocalImportRequest',
  '2': [
    {'1': 'import_id', '3': 1, '4': 1, '5': 9, '10': 'importId'},
  ],
};

/// Descriptor for `RollbackLocalImportRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rollbackLocalImportRequestDescriptor =
    $convert.base64Decode(
        'ChpSb2xsYmFja0xvY2FsSW1wb3J0UmVxdWVzdBIbCglpbXBvcnRfaWQYASABKAlSCGltcG9ydE'
        'lk');

@$core.Deprecated('Use rollbackLocalImportResponseDescriptor instead')
const RollbackLocalImportResponse$json = {
  '1': 'RollbackLocalImportResponse',
  '2': [
    {
      '1': 'record',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.LocalImportRecord',
      '10': 'record'
    },
    {
      '1': 'inbox_files_removed',
      '3': 2,
      '4': 1,
      '5': 5,
      '10': 'inboxFilesRemoved'
    },
    {'1': 'beliefs_removed', '3': 3, '4': 1, '5': 5, '10': 'beliefsRemoved'},
  ],
};

/// Descriptor for `RollbackLocalImportResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rollbackLocalImportResponseDescriptor = $convert.base64Decode(
    'ChtSb2xsYmFja0xvY2FsSW1wb3J0UmVzcG9uc2USNAoGcmVjb3JkGAEgASgLMhwudHVyaW5nLn'
    'YxLkxvY2FsSW1wb3J0UmVjb3JkUgZyZWNvcmQSLgoTaW5ib3hfZmlsZXNfcmVtb3ZlZBgCIAEo'
    'BVIRaW5ib3hGaWxlc1JlbW92ZWQSJwoPYmVsaWVmc19yZW1vdmVkGAMgASgFUg5iZWxpZWZzUm'
    'Vtb3ZlZA==');

@$core.Deprecated('Use listProvidersRequestDescriptor instead')
const ListProvidersRequest$json = {
  '1': 'ListProvidersRequest',
};

/// Descriptor for `ListProvidersRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listProvidersRequestDescriptor =
    $convert.base64Decode('ChRMaXN0UHJvdmlkZXJzUmVxdWVzdA==');

@$core.Deprecated('Use listProvidersResponseDescriptor instead')
const ListProvidersResponse$json = {
  '1': 'ListProvidersResponse',
  '2': [
    {
      '1': 'providers',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.ProviderDescriptor',
      '10': 'providers'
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

/// Descriptor for `ListProvidersResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listProvidersResponseDescriptor = $convert.base64Decode(
    'ChVMaXN0UHJvdmlkZXJzUmVzcG9uc2USOwoJcHJvdmlkZXJzGAEgAygLMh0udHVyaW5nLnYxLl'
    'Byb3ZpZGVyRGVzY3JpcHRvclIJcHJvdmlkZXJzEkIKHWNyZWRlbnRpYWxfc3RvcmFnZV9jb25m'
    'aWd1cmVkGAIgASgIUhtjcmVkZW50aWFsU3RvcmFnZUNvbmZpZ3VyZWQSPgobc3RvcmFnZV91bm'
    'NvbmZpZ3VyZWRfcmVhc29uGAMgASgJUhlzdG9yYWdlVW5jb25maWd1cmVkUmVhc29u');

@$core.Deprecated('Use connectAccountRequestDescriptor instead')
const ConnectAccountRequest$json = {
  '1': 'ConnectAccountRequest',
  '2': [
    {
      '1': 'provider',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.IntegrationProvider',
      '10': 'provider'
    },
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'account_label', '3': 3, '4': 1, '5': 9, '10': 'accountLabel'},
    {'1': 'endpoint', '3': 4, '4': 1, '5': 9, '10': 'endpoint'},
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

/// Descriptor for `ConnectAccountRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List connectAccountRequestDescriptor = $convert.base64Decode(
    'ChVDb25uZWN0QWNjb3VudFJlcXVlc3QSOgoIcHJvdmlkZXIYASABKA4yHi50dXJpbmcudjEuSW'
    '50ZWdyYXRpb25Qcm92aWRlclIIcHJvdmlkZXISIQoMZGlzcGxheV9uYW1lGAIgASgJUgtkaXNw'
    'bGF5TmFtZRIjCg1hY2NvdW50X2xhYmVsGAMgASgJUgxhY2NvdW50TGFiZWwSGgoIZW5kcG9pbn'
    'QYBCABKAlSCGVuZHBvaW50Eh4KCmNyZWRlbnRpYWwYBSABKAlSCmNyZWRlbnRpYWwSMQoUY29u'
    'c2VudF9hY2tub3dsZWRnZWQYBiABKAhSE2NvbnNlbnRBY2tub3dsZWRnZWQ=');

@$core.Deprecated('Use listConnectionsRequestDescriptor instead')
const ListConnectionsRequest$json = {
  '1': 'ListConnectionsRequest',
};

/// Descriptor for `ListConnectionsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listConnectionsRequestDescriptor =
    $convert.base64Decode('ChZMaXN0Q29ubmVjdGlvbnNSZXF1ZXN0');

@$core.Deprecated('Use listConnectionsResponseDescriptor instead')
const ListConnectionsResponse$json = {
  '1': 'ListConnectionsResponse',
  '2': [
    {
      '1': 'connections',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.Connection',
      '10': 'connections'
    },
  ],
};

/// Descriptor for `ListConnectionsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listConnectionsResponseDescriptor =
    $convert.base64Decode(
        'ChdMaXN0Q29ubmVjdGlvbnNSZXNwb25zZRI3Cgtjb25uZWN0aW9ucxgBIAMoCzIVLnR1cmluZy'
        '52MS5Db25uZWN0aW9uUgtjb25uZWN0aW9ucw==');

@$core.Deprecated('Use getConnectionRequestDescriptor instead')
const GetConnectionRequest$json = {
  '1': 'GetConnectionRequest',
  '2': [
    {'1': 'connection_id', '3': 1, '4': 1, '5': 9, '10': 'connectionId'},
  ],
};

/// Descriptor for `GetConnectionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getConnectionRequestDescriptor = $convert.base64Decode(
    'ChRHZXRDb25uZWN0aW9uUmVxdWVzdBIjCg1jb25uZWN0aW9uX2lkGAEgASgJUgxjb25uZWN0aW'
    '9uSWQ=');

@$core.Deprecated('Use revokeConnectionRequestDescriptor instead')
const RevokeConnectionRequest$json = {
  '1': 'RevokeConnectionRequest',
  '2': [
    {'1': 'connection_id', '3': 1, '4': 1, '5': 9, '10': 'connectionId'},
  ],
};

/// Descriptor for `RevokeConnectionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List revokeConnectionRequestDescriptor =
    $convert.base64Decode(
        'ChdSZXZva2VDb25uZWN0aW9uUmVxdWVzdBIjCg1jb25uZWN0aW9uX2lkGAEgASgJUgxjb25uZW'
        'N0aW9uSWQ=');

@$core.Deprecated('Use deleteConnectionRequestDescriptor instead')
const DeleteConnectionRequest$json = {
  '1': 'DeleteConnectionRequest',
  '2': [
    {'1': 'connection_id', '3': 1, '4': 1, '5': 9, '10': 'connectionId'},
  ],
};

/// Descriptor for `DeleteConnectionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteConnectionRequestDescriptor =
    $convert.base64Decode(
        'ChdEZWxldGVDb25uZWN0aW9uUmVxdWVzdBIjCg1jb25uZWN0aW9uX2lkGAEgASgJUgxjb25uZW'
        'N0aW9uSWQ=');

@$core.Deprecated('Use deleteConnectionResponseDescriptor instead')
const DeleteConnectionResponse$json = {
  '1': 'DeleteConnectionResponse',
};

/// Descriptor for `DeleteConnectionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteConnectionResponseDescriptor =
    $convert.base64Decode('ChhEZWxldGVDb25uZWN0aW9uUmVzcG9uc2U=');

@$core.Deprecated('Use integrationToolDescriptorDescriptor instead')
const IntegrationToolDescriptor$json = {
  '1': 'IntegrationToolDescriptor',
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

/// Descriptor for `IntegrationToolDescriptor`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List integrationToolDescriptorDescriptor = $convert.base64Decode(
    'ChlJbnRlZ3JhdGlvblRvb2xEZXNjcmlwdG9yEhsKCXRvb2xfbmFtZRgBIAEoCVIIdG9vbE5hbW'
    'USIAoLZGVzY3JpcHRpb24YAiABKAlSC2Rlc2NyaXB0aW9uEi8KBnNjaGVtYRgDIAEoCzIXLmdv'
    'b2dsZS5wcm90b2J1Zi5TdHJ1Y3RSBnNjaGVtYRIbCglyZWFkX29ubHkYBCABKAhSCHJlYWRPbm'
    'x5Ei0KBnBvbGljeRgFIAEoDjIVLnR1cmluZy52MS5Ub29sUG9saWN5UgZwb2xpY3k=');

@$core.Deprecated('Use listIntegrationToolsRequestDescriptor instead')
const ListIntegrationToolsRequest$json = {
  '1': 'ListIntegrationToolsRequest',
};

/// Descriptor for `ListIntegrationToolsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listIntegrationToolsRequestDescriptor =
    $convert.base64Decode('ChtMaXN0SW50ZWdyYXRpb25Ub29sc1JlcXVlc3Q=');

@$core.Deprecated('Use listIntegrationToolsResponseDescriptor instead')
const ListIntegrationToolsResponse$json = {
  '1': 'ListIntegrationToolsResponse',
  '2': [
    {
      '1': 'tools',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.IntegrationToolDescriptor',
      '10': 'tools'
    },
  ],
};

/// Descriptor for `ListIntegrationToolsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listIntegrationToolsResponseDescriptor =
    $convert.base64Decode(
        'ChxMaXN0SW50ZWdyYXRpb25Ub29sc1Jlc3BvbnNlEjoKBXRvb2xzGAEgAygLMiQudHVyaW5nLn'
        'YxLkludGVncmF0aW9uVG9vbERlc2NyaXB0b3JSBXRvb2xz');

@$core.Deprecated('Use callIntegrationToolRequestDescriptor instead')
const CallIntegrationToolRequest$json = {
  '1': 'CallIntegrationToolRequest',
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

/// Descriptor for `CallIntegrationToolRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List callIntegrationToolRequestDescriptor =
    $convert.base64Decode(
        'ChpDYWxsSW50ZWdyYXRpb25Ub29sUmVxdWVzdBIVCgZydW5faWQYASABKAlSBXJ1bklkEh8KC2'
        'FwcHJvdmFsX2lkGAIgASgJUgphcHByb3ZhbElkEhsKCXRvb2xfbmFtZRgDIAEoCVIIdG9vbE5h'
        'bWUSKwoEYXJncxgEIAEoCzIXLmdvb2dsZS5wcm90b2J1Zi5TdHJ1Y3RSBGFyZ3M=');

@$core.Deprecated('Use callIntegrationToolResponseDescriptor instead')
const CallIntegrationToolResponse$json = {
  '1': 'CallIntegrationToolResponse',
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

/// Descriptor for `CallIntegrationToolResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List callIntegrationToolResponseDescriptor =
    $convert.base64Decode(
        'ChtDYWxsSW50ZWdyYXRpb25Ub29sUmVzcG9uc2USLwoGcmVzdWx0GAEgASgLMhcuZ29vZ2xlLn'
        'Byb3RvYnVmLlN0cnVjdFIGcmVzdWx0');
