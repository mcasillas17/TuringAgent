// This is a generated file - do not edit.
//
// Generated from turing/v1/devices.proto.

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

@$core.Deprecated('Use deviceStatusDescriptor instead')
const DeviceStatus$json = {
  '1': 'DeviceStatus',
  '2': [
    {'1': 'DEVICE_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'DEVICE_STATUS_ACTIVE', '2': 1},
    {'1': 'DEVICE_STATUS_REVOKED', '2': 2},
  ],
};

/// Descriptor for `DeviceStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List deviceStatusDescriptor = $convert.base64Decode(
    'CgxEZXZpY2VTdGF0dXMSHQoZREVWSUNFX1NUQVRVU19VTlNQRUNJRklFRBAAEhgKFERFVklDRV'
    '9TVEFUVVNfQUNUSVZFEAESGQoVREVWSUNFX1NUQVRVU19SRVZPS0VEEAI=');

@$core.Deprecated('Use deviceScopeDescriptor instead')
const DeviceScope$json = {
  '1': 'DeviceScope',
  '2': [
    {'1': 'DEVICE_SCOPE_UNSPECIFIED', '2': 0},
    {'1': 'DEVICE_SCOPE_READ', '2': 1},
    {'1': 'DEVICE_SCOPE_CHAT', '2': 2},
    {'1': 'DEVICE_SCOPE_APPROVALS', '2': 3},
    {'1': 'DEVICE_SCOPE_WORKSPACE', '2': 4},
    {'1': 'DEVICE_SCOPE_DEVICES_MANAGE', '2': 5},
  ],
};

/// Descriptor for `DeviceScope`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List deviceScopeDescriptor = $convert.base64Decode(
    'CgtEZXZpY2VTY29wZRIcChhERVZJQ0VfU0NPUEVfVU5TUEVDSUZJRUQQABIVChFERVZJQ0VfU0'
    'NPUEVfUkVBRBABEhUKEURFVklDRV9TQ09QRV9DSEFUEAISGgoWREVWSUNFX1NDT1BFX0FQUFJP'
    'VkFMUxADEhoKFkRFVklDRV9TQ09QRV9XT1JLU1BBQ0UQBBIfChtERVZJQ0VfU0NPUEVfREVWSU'
    'NFU19NQU5BR0UQBQ==');

@$core.Deprecated('Use deviceRecordDescriptor instead')
const DeviceRecord$json = {
  '1': 'DeviceRecord',
  '2': [
    {'1': 'device_id', '3': 1, '4': 1, '5': 9, '10': 'deviceId'},
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {
      '1': 'public_key_fingerprint',
      '3': 3,
      '4': 1,
      '5': 9,
      '10': 'publicKeyFingerprint'
    },
    {'1': 'public_key', '3': 4, '4': 1, '5': 12, '10': 'publicKey'},
    {
      '1': 'scopes',
      '3': 5,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.DeviceScope',
      '10': 'scopes'
    },
    {
      '1': 'status',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.DeviceStatus',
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
      '1': 'last_seen_at',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'lastSeenAt'
    },
    {
      '1': 'revoked_at',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'revokedAt'
    },
    {'1': 'revoked_reason', '3': 10, '4': 1, '5': 9, '10': 'revokedReason'},
  ],
};

/// Descriptor for `DeviceRecord`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deviceRecordDescriptor = $convert.base64Decode(
    'CgxEZXZpY2VSZWNvcmQSGwoJZGV2aWNlX2lkGAEgASgJUghkZXZpY2VJZBIhCgxkaXNwbGF5X2'
    '5hbWUYAiABKAlSC2Rpc3BsYXlOYW1lEjQKFnB1YmxpY19rZXlfZmluZ2VycHJpbnQYAyABKAlS'
    'FHB1YmxpY0tleUZpbmdlcnByaW50Eh0KCnB1YmxpY19rZXkYBCABKAxSCXB1YmxpY0tleRIuCg'
    'ZzY29wZXMYBSADKA4yFi50dXJpbmcudjEuRGV2aWNlU2NvcGVSBnNjb3BlcxIvCgZzdGF0dXMY'
    'BiABKA4yFy50dXJpbmcudjEuRGV2aWNlU3RhdHVzUgZzdGF0dXMSOQoKY3JlYXRlZF9hdBgHIA'
    'EoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCWNyZWF0ZWRBdBI8CgxsYXN0X3NlZW5f'
    'YXQYCCABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUgpsYXN0U2VlbkF0EjkKCnJldm'
    '9rZWRfYXQYCSABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUglyZXZva2VkQXQSJQoO'
    'cmV2b2tlZF9yZWFzb24YCiABKAlSDXJldm9rZWRSZWFzb24=');

@$core.Deprecated('Use createPairingChallengeRequestDescriptor instead')
const CreatePairingChallengeRequest$json = {
  '1': 'CreatePairingChallengeRequest',
  '2': [
    {'1': 'display_name', '3': 1, '4': 1, '5': 9, '10': 'displayName'},
    {
      '1': 'scopes',
      '3': 2,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.DeviceScope',
      '10': 'scopes'
    },
    {'1': 'ttl_seconds', '3': 3, '4': 1, '5': 5, '10': 'ttlSeconds'},
  ],
};

/// Descriptor for `CreatePairingChallengeRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createPairingChallengeRequestDescriptor =
    $convert.base64Decode(
        'Ch1DcmVhdGVQYWlyaW5nQ2hhbGxlbmdlUmVxdWVzdBIhCgxkaXNwbGF5X25hbWUYASABKAlSC2'
        'Rpc3BsYXlOYW1lEi4KBnNjb3BlcxgCIAMoDjIWLnR1cmluZy52MS5EZXZpY2VTY29wZVIGc2Nv'
        'cGVzEh8KC3R0bF9zZWNvbmRzGAMgASgFUgp0dGxTZWNvbmRz');

@$core.Deprecated('Use createPairingChallengeResponseDescriptor instead')
const CreatePairingChallengeResponse$json = {
  '1': 'CreatePairingChallengeResponse',
  '2': [
    {'1': 'challenge_id', '3': 1, '4': 1, '5': 9, '10': 'challengeId'},
    {'1': 'pairing_code', '3': 2, '4': 1, '5': 9, '10': 'pairingCode'},
    {'1': 'challenge_nonce', '3': 3, '4': 1, '5': 12, '10': 'challengeNonce'},
    {'1': 'display_name', '3': 4, '4': 1, '5': 9, '10': 'displayName'},
    {
      '1': 'scopes',
      '3': 5,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.DeviceScope',
      '10': 'scopes'
    },
    {
      '1': 'expires_at',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'expiresAt'
    },
  ],
};

/// Descriptor for `CreatePairingChallengeResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createPairingChallengeResponseDescriptor = $convert.base64Decode(
    'Ch5DcmVhdGVQYWlyaW5nQ2hhbGxlbmdlUmVzcG9uc2USIQoMY2hhbGxlbmdlX2lkGAEgASgJUg'
    'tjaGFsbGVuZ2VJZBIhCgxwYWlyaW5nX2NvZGUYAiABKAlSC3BhaXJpbmdDb2RlEicKD2NoYWxs'
    'ZW5nZV9ub25jZRgDIAEoDFIOY2hhbGxlbmdlTm9uY2USIQoMZGlzcGxheV9uYW1lGAQgASgJUg'
    'tkaXNwbGF5TmFtZRIuCgZzY29wZXMYBSADKA4yFi50dXJpbmcudjEuRGV2aWNlU2NvcGVSBnNj'
    'b3BlcxI5CgpleHBpcmVzX2F0GAYgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJZX'
    'hwaXJlc0F0');

@$core.Deprecated('Use completePairingRequestDescriptor instead')
const CompletePairingRequest$json = {
  '1': 'CompletePairingRequest',
  '2': [
    {'1': 'challenge_id', '3': 1, '4': 1, '5': 9, '10': 'challengeId'},
    {'1': 'pairing_code', '3': 2, '4': 1, '5': 9, '10': 'pairingCode'},
    {'1': 'display_name', '3': 3, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'public_key', '3': 4, '4': 1, '5': 12, '10': 'publicKey'},
    {'1': 'signature', '3': 5, '4': 1, '5': 12, '10': 'signature'},
  ],
};

/// Descriptor for `CompletePairingRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List completePairingRequestDescriptor = $convert.base64Decode(
    'ChZDb21wbGV0ZVBhaXJpbmdSZXF1ZXN0EiEKDGNoYWxsZW5nZV9pZBgBIAEoCVILY2hhbGxlbm'
    'dlSWQSIQoMcGFpcmluZ19jb2RlGAIgASgJUgtwYWlyaW5nQ29kZRIhCgxkaXNwbGF5X25hbWUY'
    'AyABKAlSC2Rpc3BsYXlOYW1lEh0KCnB1YmxpY19rZXkYBCABKAxSCXB1YmxpY0tleRIcCglzaW'
    'duYXR1cmUYBSABKAxSCXNpZ25hdHVyZQ==');

@$core.Deprecated('Use completePairingResponseDescriptor instead')
const CompletePairingResponse$json = {
  '1': 'CompletePairingResponse',
  '2': [
    {
      '1': 'device',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.DeviceRecord',
      '10': 'device'
    },
    {'1': 'access_token', '3': 2, '4': 1, '5': 9, '10': 'accessToken'},
    {
      '1': 'token_expires_at',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'tokenExpiresAt'
    },
    {'1': 'token_id', '3': 4, '4': 1, '5': 9, '10': 'tokenId'},
  ],
};

/// Descriptor for `CompletePairingResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List completePairingResponseDescriptor = $convert.base64Decode(
    'ChdDb21wbGV0ZVBhaXJpbmdSZXNwb25zZRIvCgZkZXZpY2UYASABKAsyFy50dXJpbmcudjEuRG'
    'V2aWNlUmVjb3JkUgZkZXZpY2USIQoMYWNjZXNzX3Rva2VuGAIgASgJUgthY2Nlc3NUb2tlbhJE'
    'ChB0b2tlbl9leHBpcmVzX2F0GAMgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIOdG'
    '9rZW5FeHBpcmVzQXQSGQoIdG9rZW5faWQYBCABKAlSB3Rva2VuSWQ=');

@$core.Deprecated('Use requestTokenRefreshChallengeRequestDescriptor instead')
const RequestTokenRefreshChallengeRequest$json = {
  '1': 'RequestTokenRefreshChallengeRequest',
  '2': [
    {'1': 'device_id', '3': 1, '4': 1, '5': 9, '10': 'deviceId'},
  ],
};

/// Descriptor for `RequestTokenRefreshChallengeRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List requestTokenRefreshChallengeRequestDescriptor =
    $convert.base64Decode(
        'CiNSZXF1ZXN0VG9rZW5SZWZyZXNoQ2hhbGxlbmdlUmVxdWVzdBIbCglkZXZpY2VfaWQYASABKA'
        'lSCGRldmljZUlk');

@$core.Deprecated('Use requestTokenRefreshChallengeResponseDescriptor instead')
const RequestTokenRefreshChallengeResponse$json = {
  '1': 'RequestTokenRefreshChallengeResponse',
  '2': [
    {'1': 'challenge_id', '3': 1, '4': 1, '5': 9, '10': 'challengeId'},
    {'1': 'challenge_nonce', '3': 2, '4': 1, '5': 12, '10': 'challengeNonce'},
    {
      '1': 'expires_at',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'expiresAt'
    },
  ],
};

/// Descriptor for `RequestTokenRefreshChallengeResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List requestTokenRefreshChallengeResponseDescriptor =
    $convert.base64Decode(
        'CiRSZXF1ZXN0VG9rZW5SZWZyZXNoQ2hhbGxlbmdlUmVzcG9uc2USIQoMY2hhbGxlbmdlX2lkGA'
        'EgASgJUgtjaGFsbGVuZ2VJZBInCg9jaGFsbGVuZ2Vfbm9uY2UYAiABKAxSDmNoYWxsZW5nZU5v'
        'bmNlEjkKCmV4cGlyZXNfYXQYAyABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUglleH'
        'BpcmVzQXQ=');

@$core.Deprecated('Use refreshDeviceTokenRequestDescriptor instead')
const RefreshDeviceTokenRequest$json = {
  '1': 'RefreshDeviceTokenRequest',
  '2': [
    {'1': 'device_id', '3': 1, '4': 1, '5': 9, '10': 'deviceId'},
    {'1': 'challenge_id', '3': 2, '4': 1, '5': 9, '10': 'challengeId'},
    {'1': 'signature', '3': 3, '4': 1, '5': 12, '10': 'signature'},
    {
      '1': 'revoke_previous_tokens',
      '3': 4,
      '4': 1,
      '5': 8,
      '10': 'revokePreviousTokens'
    },
  ],
};

/// Descriptor for `RefreshDeviceTokenRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List refreshDeviceTokenRequestDescriptor = $convert.base64Decode(
    'ChlSZWZyZXNoRGV2aWNlVG9rZW5SZXF1ZXN0EhsKCWRldmljZV9pZBgBIAEoCVIIZGV2aWNlSW'
    'QSIQoMY2hhbGxlbmdlX2lkGAIgASgJUgtjaGFsbGVuZ2VJZBIcCglzaWduYXR1cmUYAyABKAxS'
    'CXNpZ25hdHVyZRI0ChZyZXZva2VfcHJldmlvdXNfdG9rZW5zGAQgASgIUhRyZXZva2VQcmV2aW'
    '91c1Rva2Vucw==');

@$core.Deprecated('Use refreshDeviceTokenResponseDescriptor instead')
const RefreshDeviceTokenResponse$json = {
  '1': 'RefreshDeviceTokenResponse',
  '2': [
    {'1': 'access_token', '3': 1, '4': 1, '5': 9, '10': 'accessToken'},
    {
      '1': 'token_expires_at',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'tokenExpiresAt'
    },
    {'1': 'token_id', '3': 3, '4': 1, '5': 9, '10': 'tokenId'},
    {
      '1': 'scopes',
      '3': 4,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.DeviceScope',
      '10': 'scopes'
    },
  ],
};

/// Descriptor for `RefreshDeviceTokenResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List refreshDeviceTokenResponseDescriptor = $convert.base64Decode(
    'ChpSZWZyZXNoRGV2aWNlVG9rZW5SZXNwb25zZRIhCgxhY2Nlc3NfdG9rZW4YASABKAlSC2FjY2'
    'Vzc1Rva2VuEkQKEHRva2VuX2V4cGlyZXNfYXQYAiABKAsyGi5nb29nbGUucHJvdG9idWYuVGlt'
    'ZXN0YW1wUg50b2tlbkV4cGlyZXNBdBIZCgh0b2tlbl9pZBgDIAEoCVIHdG9rZW5JZBIuCgZzY2'
    '9wZXMYBCADKA4yFi50dXJpbmcudjEuRGV2aWNlU2NvcGVSBnNjb3Blcw==');

@$core.Deprecated('Use listDevicesRequestDescriptor instead')
const ListDevicesRequest$json = {
  '1': 'ListDevicesRequest',
  '2': [
    {'1': 'include_revoked', '3': 1, '4': 1, '5': 8, '10': 'includeRevoked'},
  ],
};

/// Descriptor for `ListDevicesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listDevicesRequestDescriptor = $convert.base64Decode(
    'ChJMaXN0RGV2aWNlc1JlcXVlc3QSJwoPaW5jbHVkZV9yZXZva2VkGAEgASgIUg5pbmNsdWRlUm'
    'V2b2tlZA==');

@$core.Deprecated('Use listDevicesResponseDescriptor instead')
const ListDevicesResponse$json = {
  '1': 'ListDevicesResponse',
  '2': [
    {
      '1': 'devices',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.DeviceRecord',
      '10': 'devices'
    },
  ],
};

/// Descriptor for `ListDevicesResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listDevicesResponseDescriptor = $convert.base64Decode(
    'ChNMaXN0RGV2aWNlc1Jlc3BvbnNlEjEKB2RldmljZXMYASADKAsyFy50dXJpbmcudjEuRGV2aW'
    'NlUmVjb3JkUgdkZXZpY2Vz');

@$core.Deprecated('Use revokeDeviceRequestDescriptor instead')
const RevokeDeviceRequest$json = {
  '1': 'RevokeDeviceRequest',
  '2': [
    {'1': 'device_id', '3': 1, '4': 1, '5': 9, '10': 'deviceId'},
    {'1': 'reason', '3': 2, '4': 1, '5': 9, '10': 'reason'},
  ],
};

/// Descriptor for `RevokeDeviceRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List revokeDeviceRequestDescriptor = $convert.base64Decode(
    'ChNSZXZva2VEZXZpY2VSZXF1ZXN0EhsKCWRldmljZV9pZBgBIAEoCVIIZGV2aWNlSWQSFgoGcm'
    'Vhc29uGAIgASgJUgZyZWFzb24=');

@$core.Deprecated('Use revokeDeviceResponseDescriptor instead')
const RevokeDeviceResponse$json = {
  '1': 'RevokeDeviceResponse',
  '2': [
    {
      '1': 'device',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.DeviceRecord',
      '10': 'device'
    },
  ],
};

/// Descriptor for `RevokeDeviceResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List revokeDeviceResponseDescriptor = $convert.base64Decode(
    'ChRSZXZva2VEZXZpY2VSZXNwb25zZRIvCgZkZXZpY2UYASABKAsyFy50dXJpbmcudjEuRGV2aW'
    'NlUmVjb3JkUgZkZXZpY2U=');
