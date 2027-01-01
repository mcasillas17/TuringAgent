// This is a generated file - do not edit.
//
// Generated from turing/v1/channels.proto.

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

@$core.Deprecated('Use channelPlatformDescriptor instead')
const ChannelPlatform$json = {
  '1': 'ChannelPlatform',
  '2': [
    {'1': 'CHANNEL_PLATFORM_UNSPECIFIED', '2': 0},
    {'1': 'CHANNEL_PLATFORM_SLACK', '2': 1},
    {'1': 'CHANNEL_PLATFORM_TELEGRAM', '2': 2},
    {'1': 'CHANNEL_PLATFORM_WHATSAPP', '2': 3},
    {'1': 'CHANNEL_PLATFORM_TEAMS', '2': 4},
  ],
};

/// Descriptor for `ChannelPlatform`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List channelPlatformDescriptor = $convert.base64Decode(
    'Cg9DaGFubmVsUGxhdGZvcm0SIAocQ0hBTk5FTF9QTEFURk9STV9VTlNQRUNJRklFRBAAEhoKFk'
    'NIQU5ORUxfUExBVEZPUk1fU0xBQ0sQARIdChlDSEFOTkVMX1BMQVRGT1JNX1RFTEVHUkFNEAIS'
    'HQoZQ0hBTk5FTF9QTEFURk9STV9XSEFUU0FQUBADEhoKFkNIQU5ORUxfUExBVEZPUk1fVEVBTV'
    'MQBA==');

@$core.Deprecated('Use channelBindingStatusDescriptor instead')
const ChannelBindingStatus$json = {
  '1': 'ChannelBindingStatus',
  '2': [
    {'1': 'CHANNEL_BINDING_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'CHANNEL_BINDING_STATUS_ACTIVE', '2': 1},
    {'1': 'CHANNEL_BINDING_STATUS_REVOKED', '2': 2},
  ],
};

/// Descriptor for `ChannelBindingStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List channelBindingStatusDescriptor = $convert.base64Decode(
    'ChRDaGFubmVsQmluZGluZ1N0YXR1cxImCiJDSEFOTkVMX0JJTkRJTkdfU1RBVFVTX1VOU1BFQ0'
    'lGSUVEEAASIQodQ0hBTk5FTF9CSU5ESU5HX1NUQVRVU19BQ1RJVkUQARIiCh5DSEFOTkVMX0JJ'
    'TkRJTkdfU1RBVFVTX1JFVk9LRUQQAg==');

@$core.Deprecated('Use channelDeliveryReasonDescriptor instead')
const ChannelDeliveryReason$json = {
  '1': 'ChannelDeliveryReason',
  '2': [
    {'1': 'CHANNEL_DELIVERY_REASON_UNSPECIFIED', '2': 0},
    {'1': 'CHANNEL_DELIVERY_REASON_TURN_REPLY', '2': 1},
    {'1': 'CHANNEL_DELIVERY_REASON_USABLE_RESULT', '2': 2},
    {'1': 'CHANNEL_DELIVERY_REASON_ACTIONABLE_OBLIGATION', '2': 3},
    {'1': 'CHANNEL_DELIVERY_REASON_DUE_REMINDER', '2': 4},
    {'1': 'CHANNEL_DELIVERY_REASON_REQUESTED_STATUS', '2': 5},
  ],
};

/// Descriptor for `ChannelDeliveryReason`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List channelDeliveryReasonDescriptor = $convert.base64Decode(
    'ChVDaGFubmVsRGVsaXZlcnlSZWFzb24SJwojQ0hBTk5FTF9ERUxJVkVSWV9SRUFTT05fVU5TUE'
    'VDSUZJRUQQABImCiJDSEFOTkVMX0RFTElWRVJZX1JFQVNPTl9UVVJOX1JFUExZEAESKQolQ0hB'
    'Tk5FTF9ERUxJVkVSWV9SRUFTT05fVVNBQkxFX1JFU1VMVBACEjEKLUNIQU5ORUxfREVMSVZFUl'
    'lfUkVBU09OX0FDVElPTkFCTEVfT0JMSUdBVElPThADEigKJENIQU5ORUxfREVMSVZFUllfUkVB'
    'U09OX0RVRV9SRU1JTkRFUhAEEiwKKENIQU5ORUxfREVMSVZFUllfUkVBU09OX1JFUVVFU1RFRF'
    '9TVEFUVVMQBQ==');

@$core.Deprecated('Use channelDeliveryStatusDescriptor instead')
const ChannelDeliveryStatus$json = {
  '1': 'ChannelDeliveryStatus',
  '2': [
    {'1': 'CHANNEL_DELIVERY_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'CHANNEL_DELIVERY_STATUS_QUEUED', '2': 1},
    {'1': 'CHANNEL_DELIVERY_STATUS_IN_FLIGHT', '2': 2},
    {'1': 'CHANNEL_DELIVERY_STATUS_SENT', '2': 3},
    {'1': 'CHANNEL_DELIVERY_STATUS_DEFERRED', '2': 4},
    {'1': 'CHANNEL_DELIVERY_STATUS_DROPPED', '2': 5},
    {'1': 'CHANNEL_DELIVERY_STATUS_GONE', '2': 6},
    {'1': 'CHANNEL_DELIVERY_STATUS_UNCERTAIN', '2': 7},
    {'1': 'CHANNEL_DELIVERY_STATUS_EXPIRED', '2': 8},
  ],
};

/// Descriptor for `ChannelDeliveryStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List channelDeliveryStatusDescriptor = $convert.base64Decode(
    'ChVDaGFubmVsRGVsaXZlcnlTdGF0dXMSJwojQ0hBTk5FTF9ERUxJVkVSWV9TVEFUVVNfVU5TUE'
    'VDSUZJRUQQABIiCh5DSEFOTkVMX0RFTElWRVJZX1NUQVRVU19RVUVVRUQQARIlCiFDSEFOTkVM'
    'X0RFTElWRVJZX1NUQVRVU19JTl9GTElHSFQQAhIgChxDSEFOTkVMX0RFTElWRVJZX1NUQVRVU1'
    '9TRU5UEAMSJAogQ0hBTk5FTF9ERUxJVkVSWV9TVEFUVVNfREVGRVJSRUQQBBIjCh9DSEFOTkVM'
    'X0RFTElWRVJZX1NUQVRVU19EUk9QUEVEEAUSIAocQ0hBTk5FTF9ERUxJVkVSWV9TVEFUVVNfR0'
    '9ORRAGEiUKIUNIQU5ORUxfREVMSVZFUllfU1RBVFVTX1VOQ0VSVEFJThAHEiMKH0NIQU5ORUxf'
    'REVMSVZFUllfU1RBVFVTX0VYUElSRUQQCA==');

@$core.Deprecated('Use channelDeliveryOutcomeKindDescriptor instead')
const ChannelDeliveryOutcomeKind$json = {
  '1': 'ChannelDeliveryOutcomeKind',
  '2': [
    {'1': 'CHANNEL_DELIVERY_OUTCOME_KIND_UNSPECIFIED', '2': 0},
    {'1': 'CHANNEL_DELIVERY_OUTCOME_KIND_SENT', '2': 1},
    {'1': 'CHANNEL_DELIVERY_OUTCOME_KIND_DEFERRED', '2': 2},
    {'1': 'CHANNEL_DELIVERY_OUTCOME_KIND_RETRYABLE_FAILURE', '2': 3},
    {'1': 'CHANNEL_DELIVERY_OUTCOME_KIND_PLATFORM_GONE', '2': 4},
    {'1': 'CHANNEL_DELIVERY_OUTCOME_KIND_UNCERTAIN', '2': 5},
  ],
};

/// Descriptor for `ChannelDeliveryOutcomeKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List channelDeliveryOutcomeKindDescriptor = $convert.base64Decode(
    'ChpDaGFubmVsRGVsaXZlcnlPdXRjb21lS2luZBItCilDSEFOTkVMX0RFTElWRVJZX09VVENPTU'
    'VfS0lORF9VTlNQRUNJRklFRBAAEiYKIkNIQU5ORUxfREVMSVZFUllfT1VUQ09NRV9LSU5EX1NF'
    'TlQQARIqCiZDSEFOTkVMX0RFTElWRVJZX09VVENPTUVfS0lORF9ERUZFUlJFRBACEjMKL0NIQU'
    '5ORUxfREVMSVZFUllfT1VUQ09NRV9LSU5EX1JFVFJZQUJMRV9GQUlMVVJFEAMSLworQ0hBTk5F'
    'TF9ERUxJVkVSWV9PVVRDT01FX0tJTkRfUExBVEZPUk1fR09ORRAEEisKJ0NIQU5ORUxfREVMSV'
    'ZFUllfT1VUQ09NRV9LSU5EX1VOQ0VSVEFJThAF');

@$core.Deprecated('Use channelInboundStatusDescriptor instead')
const ChannelInboundStatus$json = {
  '1': 'ChannelInboundStatus',
  '2': [
    {'1': 'CHANNEL_INBOUND_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'CHANNEL_INBOUND_STATUS_ENQUEUED', '2': 1},
    {'1': 'CHANNEL_INBOUND_STATUS_DUPLICATE', '2': 2},
    {'1': 'CHANNEL_INBOUND_STATUS_REJECTED', '2': 3},
  ],
};

/// Descriptor for `ChannelInboundStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List channelInboundStatusDescriptor = $convert.base64Decode(
    'ChRDaGFubmVsSW5ib3VuZFN0YXR1cxImCiJDSEFOTkVMX0lOQk9VTkRfU1RBVFVTX1VOU1BFQ0'
    'lGSUVEEAASIwofQ0hBTk5FTF9JTkJPVU5EX1NUQVRVU19FTlFVRVVFRBABEiQKIENIQU5ORUxf'
    'SU5CT1VORF9TVEFUVVNfRFVQTElDQVRFEAISIwofQ0hBTk5FTF9JTkJPVU5EX1NUQVRVU19SRU'
    'pFQ1RFRBAD');

@$core.Deprecated('Use channelBindingDescriptor instead')
const ChannelBinding$json = {
  '1': 'ChannelBinding',
  '2': [
    {'1': 'binding_id', '3': 1, '4': 1, '5': 9, '10': 'bindingId'},
    {
      '1': 'platform',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ChannelPlatform',
      '10': 'platform'
    },
    {'1': 'display_name', '3': 3, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'workspace_id', '3': 4, '4': 1, '5': 9, '10': 'workspaceId'},
    {'1': 'owner_user_id', '3': 5, '4': 1, '5': 9, '10': 'ownerUserId'},
    {'1': 'dm_channel_id', '3': 6, '4': 1, '5': 9, '10': 'dmChannelId'},
    {'1': 'session_id', '3': 7, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'app_token_hint', '3': 8, '4': 1, '5': 9, '10': 'appTokenHint'},
    {'1': 'bot_token_hint', '3': 9, '4': 1, '5': 9, '10': 'botTokenHint'},
    {
      '1': 'signing_secret_hint',
      '3': 10,
      '4': 1,
      '5': 9,
      '10': 'signingSecretHint'
    },
    {
      '1': 'status',
      '3': 11,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ChannelBindingStatus',
      '10': 'status'
    },
    {
      '1': 'allow_pointer_fallback',
      '3': 12,
      '4': 1,
      '5': 8,
      '10': 'allowPointerFallback'
    },
    {
      '1': 'credentials_unreadable',
      '3': 13,
      '4': 1,
      '5': 8,
      '10': 'credentialsUnreadable'
    },
    {
      '1': 'consent_granted_at',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'consentGrantedAt'
    },
    {
      '1': 'revoked_at',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'revokedAt'
    },
    {
      '1': 'created_at',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'updated_at',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
  ],
};

/// Descriptor for `ChannelBinding`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List channelBindingDescriptor = $convert.base64Decode(
    'Cg5DaGFubmVsQmluZGluZxIdCgpiaW5kaW5nX2lkGAEgASgJUgliaW5kaW5nSWQSNgoIcGxhdG'
    'Zvcm0YAiABKA4yGi50dXJpbmcudjEuQ2hhbm5lbFBsYXRmb3JtUghwbGF0Zm9ybRIhCgxkaXNw'
    'bGF5X25hbWUYAyABKAlSC2Rpc3BsYXlOYW1lEiEKDHdvcmtzcGFjZV9pZBgEIAEoCVILd29ya3'
    'NwYWNlSWQSIgoNb3duZXJfdXNlcl9pZBgFIAEoCVILb3duZXJVc2VySWQSIgoNZG1fY2hhbm5l'
    'bF9pZBgGIAEoCVILZG1DaGFubmVsSWQSHQoKc2Vzc2lvbl9pZBgHIAEoCVIJc2Vzc2lvbklkEi'
    'QKDmFwcF90b2tlbl9oaW50GAggASgJUgxhcHBUb2tlbkhpbnQSJAoOYm90X3Rva2VuX2hpbnQY'
    'CSABKAlSDGJvdFRva2VuSGludBIuChNzaWduaW5nX3NlY3JldF9oaW50GAogASgJUhFzaWduaW'
    '5nU2VjcmV0SGludBI3CgZzdGF0dXMYCyABKA4yHy50dXJpbmcudjEuQ2hhbm5lbEJpbmRpbmdT'
    'dGF0dXNSBnN0YXR1cxI0ChZhbGxvd19wb2ludGVyX2ZhbGxiYWNrGAwgASgIUhRhbGxvd1BvaW'
    '50ZXJGYWxsYmFjaxI1ChZjcmVkZW50aWFsc191bnJlYWRhYmxlGA0gASgIUhVjcmVkZW50aWFs'
    'c1VucmVhZGFibGUSSAoSY29uc2VudF9ncmFudGVkX2F0GA4gASgLMhouZ29vZ2xlLnByb3RvYn'
    'VmLlRpbWVzdGFtcFIQY29uc2VudEdyYW50ZWRBdBI5CgpyZXZva2VkX2F0GA8gASgLMhouZ29v'
    'Z2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJcmV2b2tlZEF0EjkKCmNyZWF0ZWRfYXQYECABKAsyGi'
    '5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUgljcmVhdGVkQXQSOQoKdXBkYXRlZF9hdBgRIAEo'
    'CzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCXVwZGF0ZWRBdA==');

@$core.Deprecated('Use channelDeliveryDescriptor instead')
const ChannelDelivery$json = {
  '1': 'ChannelDelivery',
  '2': [
    {'1': 'delivery_id', '3': 1, '4': 1, '5': 9, '10': 'deliveryId'},
    {'1': 'binding_id', '3': 2, '4': 1, '5': 9, '10': 'bindingId'},
    {'1': 'session_id', '3': 3, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'run_id', '3': 4, '4': 1, '5': 9, '10': 'runId'},
    {'1': 'delivery_key', '3': 5, '4': 1, '5': 9, '10': 'deliveryKey'},
    {'1': 'subject_id', '3': 6, '4': 1, '5': 9, '10': 'subjectId'},
    {
      '1': 'reason',
      '3': 7,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ChannelDeliveryReason',
      '10': 'reason'
    },
    {'1': 'state_version', '3': 8, '4': 1, '5': 3, '10': 'stateVersion'},
    {'1': 'generation', '3': 9, '4': 1, '5': 3, '10': 'generation'},
    {'1': 'sequence', '3': 10, '4': 1, '5': 3, '10': 'sequence'},
    {
      '1': 'status',
      '3': 11,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ChannelDeliveryStatus',
      '10': 'status'
    },
    {'1': 'payload_text', '3': 12, '4': 1, '5': 9, '10': 'payloadText'},
    {'1': 'is_pointer_only', '3': 13, '4': 1, '5': 8, '10': 'isPointerOnly'},
    {'1': 'attempt_count', '3': 14, '4': 1, '5': 5, '10': 'attemptCount'},
    {'1': 'max_attempts', '3': 15, '4': 1, '5': 5, '10': 'maxAttempts'},
    {
      '1': 'platform_message_id',
      '3': 16,
      '4': 1,
      '5': 9,
      '10': 'platformMessageId'
    },
    {
      '1': 'terminal_reason_code',
      '3': 17,
      '4': 1,
      '5': 9,
      '10': 'terminalReasonCode'
    },
    {
      '1': 'next_attempt_at',
      '3': 18,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'nextAttemptAt'
    },
    {
      '1': 'last_attempt_at',
      '3': 19,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'lastAttemptAt'
    },
    {
      '1': 'created_at',
      '3': 20,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'updated_at',
      '3': 21,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
    {
      '1': 'expires_at',
      '3': 22,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'expiresAt'
    },
  ],
};

/// Descriptor for `ChannelDelivery`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List channelDeliveryDescriptor = $convert.base64Decode(
    'Cg9DaGFubmVsRGVsaXZlcnkSHwoLZGVsaXZlcnlfaWQYASABKAlSCmRlbGl2ZXJ5SWQSHQoKYm'
    'luZGluZ19pZBgCIAEoCVIJYmluZGluZ0lkEh0KCnNlc3Npb25faWQYAyABKAlSCXNlc3Npb25J'
    'ZBIVCgZydW5faWQYBCABKAlSBXJ1bklkEiEKDGRlbGl2ZXJ5X2tleRgFIAEoCVILZGVsaXZlcn'
    'lLZXkSHQoKc3ViamVjdF9pZBgGIAEoCVIJc3ViamVjdElkEjgKBnJlYXNvbhgHIAEoDjIgLnR1'
    'cmluZy52MS5DaGFubmVsRGVsaXZlcnlSZWFzb25SBnJlYXNvbhIjCg1zdGF0ZV92ZXJzaW9uGA'
    'ggASgDUgxzdGF0ZVZlcnNpb24SHgoKZ2VuZXJhdGlvbhgJIAEoA1IKZ2VuZXJhdGlvbhIaCghz'
    'ZXF1ZW5jZRgKIAEoA1IIc2VxdWVuY2USOAoGc3RhdHVzGAsgASgOMiAudHVyaW5nLnYxLkNoYW'
    '5uZWxEZWxpdmVyeVN0YXR1c1IGc3RhdHVzEiEKDHBheWxvYWRfdGV4dBgMIAEoCVILcGF5bG9h'
    'ZFRleHQSJgoPaXNfcG9pbnRlcl9vbmx5GA0gASgIUg1pc1BvaW50ZXJPbmx5EiMKDWF0dGVtcH'
    'RfY291bnQYDiABKAVSDGF0dGVtcHRDb3VudBIhCgxtYXhfYXR0ZW1wdHMYDyABKAVSC21heEF0'
    'dGVtcHRzEi4KE3BsYXRmb3JtX21lc3NhZ2VfaWQYECABKAlSEXBsYXRmb3JtTWVzc2FnZUlkEj'
    'AKFHRlcm1pbmFsX3JlYXNvbl9jb2RlGBEgASgJUhJ0ZXJtaW5hbFJlYXNvbkNvZGUSQgoPbmV4'
    'dF9hdHRlbXB0X2F0GBIgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFINbmV4dEF0dG'
    'VtcHRBdBJCCg9sYXN0X2F0dGVtcHRfYXQYEyABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0'
    'YW1wUg1sYXN0QXR0ZW1wdEF0EjkKCmNyZWF0ZWRfYXQYFCABKAsyGi5nb29nbGUucHJvdG9idW'
    'YuVGltZXN0YW1wUgljcmVhdGVkQXQSOQoKdXBkYXRlZF9hdBgVIAEoCzIaLmdvb2dsZS5wcm90'
    'b2J1Zi5UaW1lc3RhbXBSCXVwZGF0ZWRBdBI5CgpleHBpcmVzX2F0GBYgASgLMhouZ29vZ2xlLn'
    'Byb3RvYnVmLlRpbWVzdGFtcFIJZXhwaXJlc0F0');

@$core.Deprecated('Use createChannelBindingRequestDescriptor instead')
const CreateChannelBindingRequest$json = {
  '1': 'CreateChannelBindingRequest',
  '2': [
    {
      '1': 'platform',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ChannelPlatform',
      '10': 'platform'
    },
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'workspace_id', '3': 3, '4': 1, '5': 9, '10': 'workspaceId'},
    {'1': 'owner_user_id', '3': 4, '4': 1, '5': 9, '10': 'ownerUserId'},
    {'1': 'dm_channel_id', '3': 5, '4': 1, '5': 9, '10': 'dmChannelId'},
    {'1': 'session_id', '3': 6, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'app_token', '3': 7, '4': 1, '5': 9, '10': 'appToken'},
    {'1': 'bot_token', '3': 8, '4': 1, '5': 9, '10': 'botToken'},
    {'1': 'signing_secret', '3': 9, '4': 1, '5': 9, '10': 'signingSecret'},
    {
      '1': 'consent_acknowledged',
      '3': 10,
      '4': 1,
      '5': 8,
      '10': 'consentAcknowledged'
    },
    {
      '1': 'disable_pointer_fallback',
      '3': 11,
      '4': 1,
      '5': 8,
      '10': 'disablePointerFallback'
    },
  ],
};

/// Descriptor for `CreateChannelBindingRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createChannelBindingRequestDescriptor = $convert.base64Decode(
    'ChtDcmVhdGVDaGFubmVsQmluZGluZ1JlcXVlc3QSNgoIcGxhdGZvcm0YASABKA4yGi50dXJpbm'
    'cudjEuQ2hhbm5lbFBsYXRmb3JtUghwbGF0Zm9ybRIhCgxkaXNwbGF5X25hbWUYAiABKAlSC2Rp'
    'c3BsYXlOYW1lEiEKDHdvcmtzcGFjZV9pZBgDIAEoCVILd29ya3NwYWNlSWQSIgoNb3duZXJfdX'
    'Nlcl9pZBgEIAEoCVILb3duZXJVc2VySWQSIgoNZG1fY2hhbm5lbF9pZBgFIAEoCVILZG1DaGFu'
    'bmVsSWQSHQoKc2Vzc2lvbl9pZBgGIAEoCVIJc2Vzc2lvbklkEhsKCWFwcF90b2tlbhgHIAEoCV'
    'IIYXBwVG9rZW4SGwoJYm90X3Rva2VuGAggASgJUghib3RUb2tlbhIlCg5zaWduaW5nX3NlY3Jl'
    'dBgJIAEoCVINc2lnbmluZ1NlY3JldBIxChRjb25zZW50X2Fja25vd2xlZGdlZBgKIAEoCFITY2'
    '9uc2VudEFja25vd2xlZGdlZBI4ChhkaXNhYmxlX3BvaW50ZXJfZmFsbGJhY2sYCyABKAhSFmRp'
    'c2FibGVQb2ludGVyRmFsbGJhY2s=');

@$core.Deprecated('Use listChannelBindingsRequestDescriptor instead')
const ListChannelBindingsRequest$json = {
  '1': 'ListChannelBindingsRequest',
};

/// Descriptor for `ListChannelBindingsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listChannelBindingsRequestDescriptor =
    $convert.base64Decode('ChpMaXN0Q2hhbm5lbEJpbmRpbmdzUmVxdWVzdA==');

@$core.Deprecated('Use listChannelBindingsResponseDescriptor instead')
const ListChannelBindingsResponse$json = {
  '1': 'ListChannelBindingsResponse',
  '2': [
    {
      '1': 'bindings',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.ChannelBinding',
      '10': 'bindings'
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

/// Descriptor for `ListChannelBindingsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listChannelBindingsResponseDescriptor = $convert.base64Decode(
    'ChtMaXN0Q2hhbm5lbEJpbmRpbmdzUmVzcG9uc2USNQoIYmluZGluZ3MYASADKAsyGS50dXJpbm'
    'cudjEuQ2hhbm5lbEJpbmRpbmdSCGJpbmRpbmdzEkIKHWNyZWRlbnRpYWxfc3RvcmFnZV9jb25m'
    'aWd1cmVkGAIgASgIUhtjcmVkZW50aWFsU3RvcmFnZUNvbmZpZ3VyZWQSPgobc3RvcmFnZV91bm'
    'NvbmZpZ3VyZWRfcmVhc29uGAMgASgJUhlzdG9yYWdlVW5jb25maWd1cmVkUmVhc29u');

@$core.Deprecated('Use getChannelBindingRequestDescriptor instead')
const GetChannelBindingRequest$json = {
  '1': 'GetChannelBindingRequest',
  '2': [
    {'1': 'binding_id', '3': 1, '4': 1, '5': 9, '10': 'bindingId'},
  ],
};

/// Descriptor for `GetChannelBindingRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getChannelBindingRequestDescriptor =
    $convert.base64Decode(
        'ChhHZXRDaGFubmVsQmluZGluZ1JlcXVlc3QSHQoKYmluZGluZ19pZBgBIAEoCVIJYmluZGluZ0'
        'lk');

@$core.Deprecated('Use rotateChannelBindingTokensRequestDescriptor instead')
const RotateChannelBindingTokensRequest$json = {
  '1': 'RotateChannelBindingTokensRequest',
  '2': [
    {'1': 'binding_id', '3': 1, '4': 1, '5': 9, '10': 'bindingId'},
    {'1': 'app_token', '3': 2, '4': 1, '5': 9, '10': 'appToken'},
    {'1': 'bot_token', '3': 3, '4': 1, '5': 9, '10': 'botToken'},
    {'1': 'signing_secret', '3': 4, '4': 1, '5': 9, '10': 'signingSecret'},
  ],
};

/// Descriptor for `RotateChannelBindingTokensRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rotateChannelBindingTokensRequestDescriptor =
    $convert.base64Decode(
        'CiFSb3RhdGVDaGFubmVsQmluZGluZ1Rva2Vuc1JlcXVlc3QSHQoKYmluZGluZ19pZBgBIAEoCV'
        'IJYmluZGluZ0lkEhsKCWFwcF90b2tlbhgCIAEoCVIIYXBwVG9rZW4SGwoJYm90X3Rva2VuGAMg'
        'ASgJUghib3RUb2tlbhIlCg5zaWduaW5nX3NlY3JldBgEIAEoCVINc2lnbmluZ1NlY3JldA==');

@$core.Deprecated('Use revokeChannelBindingRequestDescriptor instead')
const RevokeChannelBindingRequest$json = {
  '1': 'RevokeChannelBindingRequest',
  '2': [
    {'1': 'binding_id', '3': 1, '4': 1, '5': 9, '10': 'bindingId'},
  ],
};

/// Descriptor for `RevokeChannelBindingRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List revokeChannelBindingRequestDescriptor =
    $convert.base64Decode(
        'ChtSZXZva2VDaGFubmVsQmluZGluZ1JlcXVlc3QSHQoKYmluZGluZ19pZBgBIAEoCVIJYmluZG'
        'luZ0lk');

@$core.Deprecated('Use deleteChannelBindingRequestDescriptor instead')
const DeleteChannelBindingRequest$json = {
  '1': 'DeleteChannelBindingRequest',
  '2': [
    {'1': 'binding_id', '3': 1, '4': 1, '5': 9, '10': 'bindingId'},
  ],
};

/// Descriptor for `DeleteChannelBindingRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteChannelBindingRequestDescriptor =
    $convert.base64Decode(
        'ChtEZWxldGVDaGFubmVsQmluZGluZ1JlcXVlc3QSHQoKYmluZGluZ19pZBgBIAEoCVIJYmluZG'
        'luZ0lk');

@$core.Deprecated('Use deleteChannelBindingResponseDescriptor instead')
const DeleteChannelBindingResponse$json = {
  '1': 'DeleteChannelBindingResponse',
};

/// Descriptor for `DeleteChannelBindingResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteChannelBindingResponseDescriptor =
    $convert.base64Decode('ChxEZWxldGVDaGFubmVsQmluZGluZ1Jlc3BvbnNl');

@$core.Deprecated('Use listChannelDeliveriesRequestDescriptor instead')
const ListChannelDeliveriesRequest$json = {
  '1': 'ListChannelDeliveriesRequest',
  '2': [
    {'1': 'binding_id', '3': 1, '4': 1, '5': 9, '10': 'bindingId'},
    {'1': 'limit', '3': 2, '4': 1, '5': 5, '10': 'limit'},
  ],
};

/// Descriptor for `ListChannelDeliveriesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listChannelDeliveriesRequestDescriptor =
    $convert.base64Decode(
        'ChxMaXN0Q2hhbm5lbERlbGl2ZXJpZXNSZXF1ZXN0Eh0KCmJpbmRpbmdfaWQYASABKAlSCWJpbm'
        'RpbmdJZBIUCgVsaW1pdBgCIAEoBVIFbGltaXQ=');

@$core.Deprecated('Use listChannelDeliveriesResponseDescriptor instead')
const ListChannelDeliveriesResponse$json = {
  '1': 'ListChannelDeliveriesResponse',
  '2': [
    {
      '1': 'deliveries',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.ChannelDelivery',
      '10': 'deliveries'
    },
  ],
};

/// Descriptor for `ListChannelDeliveriesResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listChannelDeliveriesResponseDescriptor =
    $convert.base64Decode(
        'Ch1MaXN0Q2hhbm5lbERlbGl2ZXJpZXNSZXNwb25zZRI6CgpkZWxpdmVyaWVzGAEgAygLMhoudH'
        'VyaW5nLnYxLkNoYW5uZWxEZWxpdmVyeVIKZGVsaXZlcmllcw==');

@$core.Deprecated('Use ingestChannelEventRequestDescriptor instead')
const IngestChannelEventRequest$json = {
  '1': 'IngestChannelEventRequest',
  '2': [
    {
      '1': 'platform',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ChannelPlatform',
      '10': 'platform'
    },
    {'1': 'workspace_id', '3': 2, '4': 1, '5': 9, '10': 'workspaceId'},
    {'1': 'sender_user_id', '3': 3, '4': 1, '5': 9, '10': 'senderUserId'},
    {'1': 'channel_id', '3': 4, '4': 1, '5': 9, '10': 'channelId'},
    {'1': 'channel_type', '3': 5, '4': 1, '5': 9, '10': 'channelType'},
    {'1': 'platform_event_id', '3': 6, '4': 1, '5': 9, '10': 'platformEventId'},
    {'1': 'message_text', '3': 7, '4': 1, '5': 9, '10': 'messageText'},
    {
      '1': 'event_timestamp',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'eventTimestamp'
    },
  ],
};

/// Descriptor for `IngestChannelEventRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List ingestChannelEventRequestDescriptor = $convert.base64Decode(
    'ChlJbmdlc3RDaGFubmVsRXZlbnRSZXF1ZXN0EjYKCHBsYXRmb3JtGAEgASgOMhoudHVyaW5nLn'
    'YxLkNoYW5uZWxQbGF0Zm9ybVIIcGxhdGZvcm0SIQoMd29ya3NwYWNlX2lkGAIgASgJUgt3b3Jr'
    'c3BhY2VJZBIkCg5zZW5kZXJfdXNlcl9pZBgDIAEoCVIMc2VuZGVyVXNlcklkEh0KCmNoYW5uZW'
    'xfaWQYBCABKAlSCWNoYW5uZWxJZBIhCgxjaGFubmVsX3R5cGUYBSABKAlSC2NoYW5uZWxUeXBl'
    'EioKEXBsYXRmb3JtX2V2ZW50X2lkGAYgASgJUg9wbGF0Zm9ybUV2ZW50SWQSIQoMbWVzc2FnZV'
    '90ZXh0GAcgASgJUgttZXNzYWdlVGV4dBJDCg9ldmVudF90aW1lc3RhbXAYCCABKAsyGi5nb29n'
    'bGUucHJvdG9idWYuVGltZXN0YW1wUg5ldmVudFRpbWVzdGFtcA==');

@$core.Deprecated('Use ingestChannelEventResponseDescriptor instead')
const IngestChannelEventResponse$json = {
  '1': 'IngestChannelEventResponse',
  '2': [
    {
      '1': 'status',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ChannelInboundStatus',
      '10': 'status'
    },
    {'1': 'binding_id', '3': 2, '4': 1, '5': 9, '10': 'bindingId'},
    {'1': 'session_id', '3': 3, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'run_id', '3': 4, '4': 1, '5': 9, '10': 'runId'},
    {'1': 'rejection_reason', '3': 5, '4': 1, '5': 9, '10': 'rejectionReason'},
  ],
};

/// Descriptor for `IngestChannelEventResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List ingestChannelEventResponseDescriptor = $convert.base64Decode(
    'ChpJbmdlc3RDaGFubmVsRXZlbnRSZXNwb25zZRI3CgZzdGF0dXMYASABKA4yHy50dXJpbmcudj'
    'EuQ2hhbm5lbEluYm91bmRTdGF0dXNSBnN0YXR1cxIdCgpiaW5kaW5nX2lkGAIgASgJUgliaW5k'
    'aW5nSWQSHQoKc2Vzc2lvbl9pZBgDIAEoCVIJc2Vzc2lvbklkEhUKBnJ1bl9pZBgEIAEoCVIFcn'
    'VuSWQSKQoQcmVqZWN0aW9uX3JlYXNvbhgFIAEoCVIPcmVqZWN0aW9uUmVhc29u');

@$core.Deprecated('Use pollOutboundDeliveriesRequestDescriptor instead')
const PollOutboundDeliveriesRequest$json = {
  '1': 'PollOutboundDeliveriesRequest',
  '2': [
    {
      '1': 'platform',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ChannelPlatform',
      '10': 'platform'
    },
    {'1': 'limit', '3': 2, '4': 1, '5': 5, '10': 'limit'},
    {'1': 'lease_ms', '3': 3, '4': 1, '5': 3, '10': 'leaseMs'},
  ],
};

/// Descriptor for `PollOutboundDeliveriesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List pollOutboundDeliveriesRequestDescriptor =
    $convert.base64Decode(
        'Ch1Qb2xsT3V0Ym91bmREZWxpdmVyaWVzUmVxdWVzdBI2CghwbGF0Zm9ybRgBIAEoDjIaLnR1cm'
        'luZy52MS5DaGFubmVsUGxhdGZvcm1SCHBsYXRmb3JtEhQKBWxpbWl0GAIgASgFUgVsaW1pdBIZ'
        'CghsZWFzZV9tcxgDIAEoA1IHbGVhc2VNcw==');

@$core.Deprecated('Use claimedChannelDeliveryDescriptor instead')
const ClaimedChannelDelivery$json = {
  '1': 'ClaimedChannelDelivery',
  '2': [
    {
      '1': 'delivery',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.ChannelDelivery',
      '10': 'delivery'
    },
    {'1': 'workspace_id', '3': 2, '4': 1, '5': 9, '10': 'workspaceId'},
    {'1': 'owner_user_id', '3': 3, '4': 1, '5': 9, '10': 'ownerUserId'},
    {'1': 'dm_channel_id', '3': 4, '4': 1, '5': 9, '10': 'dmChannelId'},
    {'1': 'claim_token', '3': 5, '4': 1, '5': 9, '10': 'claimToken'},
    {
      '1': 'claim_expires_at',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'claimExpiresAt'
    },
  ],
};

/// Descriptor for `ClaimedChannelDelivery`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List claimedChannelDeliveryDescriptor = $convert.base64Decode(
    'ChZDbGFpbWVkQ2hhbm5lbERlbGl2ZXJ5EjYKCGRlbGl2ZXJ5GAEgASgLMhoudHVyaW5nLnYxLk'
    'NoYW5uZWxEZWxpdmVyeVIIZGVsaXZlcnkSIQoMd29ya3NwYWNlX2lkGAIgASgJUgt3b3Jrc3Bh'
    'Y2VJZBIiCg1vd25lcl91c2VyX2lkGAMgASgJUgtvd25lclVzZXJJZBIiCg1kbV9jaGFubmVsX2'
    'lkGAQgASgJUgtkbUNoYW5uZWxJZBIfCgtjbGFpbV90b2tlbhgFIAEoCVIKY2xhaW1Ub2tlbhJE'
    'ChBjbGFpbV9leHBpcmVzX2F0GAYgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIOY2'
    'xhaW1FeHBpcmVzQXQ=');

@$core.Deprecated('Use pollOutboundDeliveriesResponseDescriptor instead')
const PollOutboundDeliveriesResponse$json = {
  '1': 'PollOutboundDeliveriesResponse',
  '2': [
    {
      '1': 'deliveries',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.ClaimedChannelDelivery',
      '10': 'deliveries'
    },
  ],
};

/// Descriptor for `PollOutboundDeliveriesResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List pollOutboundDeliveriesResponseDescriptor =
    $convert.base64Decode(
        'Ch5Qb2xsT3V0Ym91bmREZWxpdmVyaWVzUmVzcG9uc2USQQoKZGVsaXZlcmllcxgBIAMoCzIhLn'
        'R1cmluZy52MS5DbGFpbWVkQ2hhbm5lbERlbGl2ZXJ5UgpkZWxpdmVyaWVz');

@$core.Deprecated('Use reportDeliveryOutcomeRequestDescriptor instead')
const ReportDeliveryOutcomeRequest$json = {
  '1': 'ReportDeliveryOutcomeRequest',
  '2': [
    {'1': 'delivery_id', '3': 1, '4': 1, '5': 9, '10': 'deliveryId'},
    {'1': 'generation', '3': 2, '4': 1, '5': 3, '10': 'generation'},
    {'1': 'claim_token', '3': 3, '4': 1, '5': 9, '10': 'claimToken'},
    {
      '1': 'outcome',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ChannelDeliveryOutcomeKind',
      '10': 'outcome'
    },
    {
      '1': 'platform_message_id',
      '3': 5,
      '4': 1,
      '5': 9,
      '10': 'platformMessageId'
    },
    {'1': 'reason_code', '3': 6, '4': 1, '5': 9, '10': 'reasonCode'},
    {'1': 'retry_after_ms', '3': 7, '4': 1, '5': 3, '10': 'retryAfterMs'},
  ],
};

/// Descriptor for `ReportDeliveryOutcomeRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List reportDeliveryOutcomeRequestDescriptor = $convert.base64Decode(
    'ChxSZXBvcnREZWxpdmVyeU91dGNvbWVSZXF1ZXN0Eh8KC2RlbGl2ZXJ5X2lkGAEgASgJUgpkZW'
    'xpdmVyeUlkEh4KCmdlbmVyYXRpb24YAiABKANSCmdlbmVyYXRpb24SHwoLY2xhaW1fdG9rZW4Y'
    'AyABKAlSCmNsYWltVG9rZW4SPwoHb3V0Y29tZRgEIAEoDjIlLnR1cmluZy52MS5DaGFubmVsRG'
    'VsaXZlcnlPdXRjb21lS2luZFIHb3V0Y29tZRIuChNwbGF0Zm9ybV9tZXNzYWdlX2lkGAUgASgJ'
    'UhFwbGF0Zm9ybU1lc3NhZ2VJZBIfCgtyZWFzb25fY29kZRgGIAEoCVIKcmVhc29uQ29kZRIkCg'
    '5yZXRyeV9hZnRlcl9tcxgHIAEoA1IMcmV0cnlBZnRlck1z');

@$core.Deprecated('Use reportDeliveryOutcomeResponseDescriptor instead')
const ReportDeliveryOutcomeResponse$json = {
  '1': 'ReportDeliveryOutcomeResponse',
  '2': [
    {
      '1': 'delivery',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.ChannelDelivery',
      '10': 'delivery'
    },
    {'1': 'stale_generation', '3': 2, '4': 1, '5': 8, '10': 'staleGeneration'},
  ],
};

/// Descriptor for `ReportDeliveryOutcomeResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List reportDeliveryOutcomeResponseDescriptor =
    $convert.base64Decode(
        'Ch1SZXBvcnREZWxpdmVyeU91dGNvbWVSZXNwb25zZRI2CghkZWxpdmVyeRgBIAEoCzIaLnR1cm'
        'luZy52MS5DaGFubmVsRGVsaXZlcnlSCGRlbGl2ZXJ5EikKEHN0YWxlX2dlbmVyYXRpb24YAiAB'
        'KAhSD3N0YWxlR2VuZXJhdGlvbg==');
