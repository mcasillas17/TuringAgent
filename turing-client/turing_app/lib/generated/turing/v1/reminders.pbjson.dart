// This is a generated file - do not edit.
//
// Generated from turing/v1/reminders.proto.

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

@$core.Deprecated('Use reminderStatusDescriptor instead')
const ReminderStatus$json = {
  '1': 'ReminderStatus',
  '2': [
    {'1': 'REMINDER_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'REMINDER_STATUS_PENDING', '2': 1},
    {'1': 'REMINDER_STATUS_DUE', '2': 2},
    {'1': 'REMINDER_STATUS_DELIVERED', '2': 3},
    {'1': 'REMINDER_STATUS_SNOOZED', '2': 4},
    {'1': 'REMINDER_STATUS_COMPLETED', '2': 5},
    {'1': 'REMINDER_STATUS_CANCELLED', '2': 6},
  ],
};

/// Descriptor for `ReminderStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List reminderStatusDescriptor = $convert.base64Decode(
    'Cg5SZW1pbmRlclN0YXR1cxIfChtSRU1JTkRFUl9TVEFUVVNfVU5TUEVDSUZJRUQQABIbChdSRU'
    '1JTkRFUl9TVEFUVVNfUEVORElORxABEhcKE1JFTUlOREVSX1NUQVRVU19EVUUQAhIdChlSRU1J'
    'TkRFUl9TVEFUVVNfREVMSVZFUkVEEAMSGwoXUkVNSU5ERVJfU1RBVFVTX1NOT09aRUQQBBIdCh'
    'lSRU1JTkRFUl9TVEFUVVNfQ09NUExFVEVEEAUSHQoZUkVNSU5ERVJfU1RBVFVTX0NBTkNFTExF'
    'RBAG');

@$core.Deprecated('Use reminderDeliveryStatusDescriptor instead')
const ReminderDeliveryStatus$json = {
  '1': 'ReminderDeliveryStatus',
  '2': [
    {'1': 'REMINDER_DELIVERY_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'REMINDER_DELIVERY_STATUS_NONE', '2': 1},
    {'1': 'REMINDER_DELIVERY_STATUS_IN_APP_ONLY', '2': 2},
    {'1': 'REMINDER_DELIVERY_STATUS_QUEUED', '2': 3},
    {'1': 'REMINDER_DELIVERY_STATUS_SENT', '2': 4},
    {'1': 'REMINDER_DELIVERY_STATUS_MISSED', '2': 5},
    {'1': 'REMINDER_DELIVERY_STATUS_REFUSED', '2': 6},
    {'1': 'REMINDER_DELIVERY_STATUS_SKIPPED_QUIET', '2': 7},
  ],
};

/// Descriptor for `ReminderDeliveryStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List reminderDeliveryStatusDescriptor = $convert.base64Decode(
    'ChZSZW1pbmRlckRlbGl2ZXJ5U3RhdHVzEigKJFJFTUlOREVSX0RFTElWRVJZX1NUQVRVU19VTl'
    'NQRUNJRklFRBAAEiEKHVJFTUlOREVSX0RFTElWRVJZX1NUQVRVU19OT05FEAESKAokUkVNSU5E'
    'RVJfREVMSVZFUllfU1RBVFVTX0lOX0FQUF9PTkxZEAISIwofUkVNSU5ERVJfREVMSVZFUllfU1'
    'RBVFVTX1FVRVVFRBADEiEKHVJFTUlOREVSX0RFTElWRVJZX1NUQVRVU19TRU5UEAQSIwofUkVN'
    'SU5ERVJfREVMSVZFUllfU1RBVFVTX01JU1NFRBAFEiQKIFJFTUlOREVSX0RFTElWRVJZX1NUQV'
    'RVU19SRUZVU0VEEAYSKgomUkVNSU5ERVJfREVMSVZFUllfU1RBVFVTX1NLSVBQRURfUVVJRVQQ'
    'Bw==');

@$core.Deprecated('Use reminderDescriptor instead')
const Reminder$json = {
  '1': 'Reminder',
  '2': [
    {'1': 'reminder_id', '3': 1, '4': 1, '5': 9, '10': 'reminderId'},
    {'1': 'title', '3': 2, '4': 1, '5': 9, '10': 'title'},
    {'1': 'body', '3': 3, '4': 1, '5': 9, '10': 'body'},
    {
      '1': 'due_at',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'dueAt'
    },
    {'1': 'timezone', '3': 5, '4': 1, '5': 9, '10': 'timezone'},
    {'1': 'local_due_wall', '3': 6, '4': 1, '5': 9, '10': 'localDueWall'},
    {
      '1': 'status',
      '3': 7,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ReminderStatus',
      '10': 'status'
    },
    {'1': 'state_version', '3': 8, '4': 1, '5': 3, '10': 'stateVersion'},
    {
      '1': 'last_delivered_version',
      '3': 9,
      '4': 1,
      '5': 3,
      '10': 'lastDeliveredVersion'
    },
    {
      '1': 'last_delivered_at',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'lastDeliveredAt'
    },
    {
      '1': 'delivery_status',
      '3': 11,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ReminderDeliveryStatus',
      '10': 'deliveryStatus'
    },
    {
      '1': 'delivery_reason_code',
      '3': 12,
      '4': 1,
      '5': 9,
      '10': 'deliveryReasonCode'
    },
    {
      '1': 'snoozed_until',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'snoozedUntil'
    },
    {
      '1': 'completed_at',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'completedAt'
    },
    {
      '1': 'cancelled_at',
      '3': 15,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'cancelledAt'
    },
    {'1': 'session_id', '3': 16, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'automation_id', '3': 17, '4': 1, '5': 9, '10': 'automationId'},
    {
      '1': 'channel_binding_id',
      '3': 18,
      '4': 1,
      '5': 9,
      '10': 'channelBindingId'
    },
    {
      '1': 'created_at',
      '3': 19,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'updated_at',
      '3': 20,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
  ],
};

/// Descriptor for `Reminder`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List reminderDescriptor = $convert.base64Decode(
    'CghSZW1pbmRlchIfCgtyZW1pbmRlcl9pZBgBIAEoCVIKcmVtaW5kZXJJZBIUCgV0aXRsZRgCIA'
    'EoCVIFdGl0bGUSEgoEYm9keRgDIAEoCVIEYm9keRIxCgZkdWVfYXQYBCABKAsyGi5nb29nbGUu'
    'cHJvdG9idWYuVGltZXN0YW1wUgVkdWVBdBIaCgh0aW1lem9uZRgFIAEoCVIIdGltZXpvbmUSJA'
    'oObG9jYWxfZHVlX3dhbGwYBiABKAlSDGxvY2FsRHVlV2FsbBIxCgZzdGF0dXMYByABKA4yGS50'
    'dXJpbmcudjEuUmVtaW5kZXJTdGF0dXNSBnN0YXR1cxIjCg1zdGF0ZV92ZXJzaW9uGAggASgDUg'
    'xzdGF0ZVZlcnNpb24SNAoWbGFzdF9kZWxpdmVyZWRfdmVyc2lvbhgJIAEoA1IUbGFzdERlbGl2'
    'ZXJlZFZlcnNpb24SRgoRbGFzdF9kZWxpdmVyZWRfYXQYCiABKAsyGi5nb29nbGUucHJvdG9idW'
    'YuVGltZXN0YW1wUg9sYXN0RGVsaXZlcmVkQXQSSgoPZGVsaXZlcnlfc3RhdHVzGAsgASgOMiEu'
    'dHVyaW5nLnYxLlJlbWluZGVyRGVsaXZlcnlTdGF0dXNSDmRlbGl2ZXJ5U3RhdHVzEjAKFGRlbG'
    'l2ZXJ5X3JlYXNvbl9jb2RlGAwgASgJUhJkZWxpdmVyeVJlYXNvbkNvZGUSPwoNc25vb3plZF91'
    'bnRpbBgNIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSDHNub296ZWRVbnRpbBI9Cg'
    'xjb21wbGV0ZWRfYXQYDiABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUgtjb21wbGV0'
    'ZWRBdBI9CgxjYW5jZWxsZWRfYXQYDyABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUg'
    'tjYW5jZWxsZWRBdBIdCgpzZXNzaW9uX2lkGBAgASgJUglzZXNzaW9uSWQSIwoNYXV0b21hdGlv'
    'bl9pZBgRIAEoCVIMYXV0b21hdGlvbklkEiwKEmNoYW5uZWxfYmluZGluZ19pZBgSIAEoCVIQY2'
    'hhbm5lbEJpbmRpbmdJZBI5CgpjcmVhdGVkX2F0GBMgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRp'
    'bWVzdGFtcFIJY3JlYXRlZEF0EjkKCnVwZGF0ZWRfYXQYFCABKAsyGi5nb29nbGUucHJvdG9idW'
    'YuVGltZXN0YW1wUgl1cGRhdGVkQXQ=');

@$core.Deprecated('Use createReminderRequestDescriptor instead')
const CreateReminderRequest$json = {
  '1': 'CreateReminderRequest',
  '2': [
    {'1': 'title', '3': 1, '4': 1, '5': 9, '10': 'title'},
    {'1': 'body', '3': 2, '4': 1, '5': 9, '10': 'body'},
    {
      '1': 'due_at',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'dueAt'
    },
    {'1': 'timezone', '3': 4, '4': 1, '5': 9, '10': 'timezone'},
    {'1': 'local_due_wall', '3': 5, '4': 1, '5': 9, '10': 'localDueWall'},
    {'1': 'session_id', '3': 6, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'automation_id', '3': 7, '4': 1, '5': 9, '10': 'automationId'},
    {
      '1': 'channel_binding_id',
      '3': 8,
      '4': 1,
      '5': 9,
      '10': 'channelBindingId'
    },
  ],
};

/// Descriptor for `CreateReminderRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createReminderRequestDescriptor = $convert.base64Decode(
    'ChVDcmVhdGVSZW1pbmRlclJlcXVlc3QSFAoFdGl0bGUYASABKAlSBXRpdGxlEhIKBGJvZHkYAi'
    'ABKAlSBGJvZHkSMQoGZHVlX2F0GAMgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIF'
    'ZHVlQXQSGgoIdGltZXpvbmUYBCABKAlSCHRpbWV6b25lEiQKDmxvY2FsX2R1ZV93YWxsGAUgAS'
    'gJUgxsb2NhbER1ZVdhbGwSHQoKc2Vzc2lvbl9pZBgGIAEoCVIJc2Vzc2lvbklkEiMKDWF1dG9t'
    'YXRpb25faWQYByABKAlSDGF1dG9tYXRpb25JZBIsChJjaGFubmVsX2JpbmRpbmdfaWQYCCABKA'
    'lSEGNoYW5uZWxCaW5kaW5nSWQ=');

@$core.Deprecated('Use getReminderRequestDescriptor instead')
const GetReminderRequest$json = {
  '1': 'GetReminderRequest',
  '2': [
    {'1': 'reminder_id', '3': 1, '4': 1, '5': 9, '10': 'reminderId'},
  ],
};

/// Descriptor for `GetReminderRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getReminderRequestDescriptor = $convert.base64Decode(
    'ChJHZXRSZW1pbmRlclJlcXVlc3QSHwoLcmVtaW5kZXJfaWQYASABKAlSCnJlbWluZGVySWQ=');

@$core.Deprecated('Use listRemindersRequestDescriptor instead')
const ListRemindersRequest$json = {
  '1': 'ListRemindersRequest',
  '2': [
    {
      '1': 'statuses',
      '3': 1,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.ReminderStatus',
      '10': 'statuses'
    },
    {'1': 'include_terminal', '3': 2, '4': 1, '5': 8, '10': 'includeTerminal'},
    {'1': 'limit', '3': 3, '4': 1, '5': 5, '10': 'limit'},
  ],
};

/// Descriptor for `ListRemindersRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listRemindersRequestDescriptor = $convert.base64Decode(
    'ChRMaXN0UmVtaW5kZXJzUmVxdWVzdBI1CghzdGF0dXNlcxgBIAMoDjIZLnR1cmluZy52MS5SZW'
    '1pbmRlclN0YXR1c1IIc3RhdHVzZXMSKQoQaW5jbHVkZV90ZXJtaW5hbBgCIAEoCFIPaW5jbHVk'
    'ZVRlcm1pbmFsEhQKBWxpbWl0GAMgASgFUgVsaW1pdA==');

@$core.Deprecated('Use listRemindersResponseDescriptor instead')
const ListRemindersResponse$json = {
  '1': 'ListRemindersResponse',
  '2': [
    {
      '1': 'reminders',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.Reminder',
      '10': 'reminders'
    },
  ],
};

/// Descriptor for `ListRemindersResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listRemindersResponseDescriptor = $convert.base64Decode(
    'ChVMaXN0UmVtaW5kZXJzUmVzcG9uc2USMQoJcmVtaW5kZXJzGAEgAygLMhMudHVyaW5nLnYxLl'
    'JlbWluZGVyUglyZW1pbmRlcnM=');

@$core.Deprecated('Use updateReminderRequestDescriptor instead')
const UpdateReminderRequest$json = {
  '1': 'UpdateReminderRequest',
  '2': [
    {'1': 'reminder_id', '3': 1, '4': 1, '5': 9, '10': 'reminderId'},
    {'1': 'title', '3': 2, '4': 1, '5': 9, '10': 'title'},
    {'1': 'body', '3': 3, '4': 1, '5': 9, '10': 'body'},
    {
      '1': 'due_at',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'dueAt'
    },
    {'1': 'timezone', '3': 5, '4': 1, '5': 9, '10': 'timezone'},
    {'1': 'local_due_wall', '3': 6, '4': 1, '5': 9, '10': 'localDueWall'},
    {
      '1': 'preserve_wall_time',
      '3': 7,
      '4': 1,
      '5': 8,
      '10': 'preserveWallTime'
    },
    {'1': 'session_id', '3': 8, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'automation_id', '3': 9, '4': 1, '5': 9, '10': 'automationId'},
    {
      '1': 'channel_binding_id',
      '3': 10,
      '4': 1,
      '5': 9,
      '10': 'channelBindingId'
    },
    {'1': 'clear_session_id', '3': 11, '4': 1, '5': 8, '10': 'clearSessionId'},
    {
      '1': 'clear_automation_id',
      '3': 12,
      '4': 1,
      '5': 8,
      '10': 'clearAutomationId'
    },
    {
      '1': 'clear_channel_binding_id',
      '3': 13,
      '4': 1,
      '5': 8,
      '10': 'clearChannelBindingId'
    },
  ],
};

/// Descriptor for `UpdateReminderRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateReminderRequestDescriptor = $convert.base64Decode(
    'ChVVcGRhdGVSZW1pbmRlclJlcXVlc3QSHwoLcmVtaW5kZXJfaWQYASABKAlSCnJlbWluZGVySW'
    'QSFAoFdGl0bGUYAiABKAlSBXRpdGxlEhIKBGJvZHkYAyABKAlSBGJvZHkSMQoGZHVlX2F0GAQg'
    'ASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIFZHVlQXQSGgoIdGltZXpvbmUYBSABKA'
    'lSCHRpbWV6b25lEiQKDmxvY2FsX2R1ZV93YWxsGAYgASgJUgxsb2NhbER1ZVdhbGwSLAoScHJl'
    'c2VydmVfd2FsbF90aW1lGAcgASgIUhBwcmVzZXJ2ZVdhbGxUaW1lEh0KCnNlc3Npb25faWQYCC'
    'ABKAlSCXNlc3Npb25JZBIjCg1hdXRvbWF0aW9uX2lkGAkgASgJUgxhdXRvbWF0aW9uSWQSLAoS'
    'Y2hhbm5lbF9iaW5kaW5nX2lkGAogASgJUhBjaGFubmVsQmluZGluZ0lkEigKEGNsZWFyX3Nlc3'
    'Npb25faWQYCyABKAhSDmNsZWFyU2Vzc2lvbklkEi4KE2NsZWFyX2F1dG9tYXRpb25faWQYDCAB'
    'KAhSEWNsZWFyQXV0b21hdGlvbklkEjcKGGNsZWFyX2NoYW5uZWxfYmluZGluZ19pZBgNIAEoCF'
    'IVY2xlYXJDaGFubmVsQmluZGluZ0lk');

@$core.Deprecated('Use snoozeReminderRequestDescriptor instead')
const SnoozeReminderRequest$json = {
  '1': 'SnoozeReminderRequest',
  '2': [
    {'1': 'reminder_id', '3': 1, '4': 1, '5': 9, '10': 'reminderId'},
    {
      '1': 'snooze_until',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'snoozeUntil'
    },
    {'1': 'duration_minutes', '3': 3, '4': 1, '5': 5, '10': 'durationMinutes'},
  ],
};

/// Descriptor for `SnoozeReminderRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List snoozeReminderRequestDescriptor = $convert.base64Decode(
    'ChVTbm9vemVSZW1pbmRlclJlcXVlc3QSHwoLcmVtaW5kZXJfaWQYASABKAlSCnJlbWluZGVySW'
    'QSPQoMc25vb3plX3VudGlsGAIgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFILc25v'
    'b3plVW50aWwSKQoQZHVyYXRpb25fbWludXRlcxgDIAEoBVIPZHVyYXRpb25NaW51dGVz');

@$core.Deprecated('Use completeReminderRequestDescriptor instead')
const CompleteReminderRequest$json = {
  '1': 'CompleteReminderRequest',
  '2': [
    {'1': 'reminder_id', '3': 1, '4': 1, '5': 9, '10': 'reminderId'},
  ],
};

/// Descriptor for `CompleteReminderRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List completeReminderRequestDescriptor =
    $convert.base64Decode(
        'ChdDb21wbGV0ZVJlbWluZGVyUmVxdWVzdBIfCgtyZW1pbmRlcl9pZBgBIAEoCVIKcmVtaW5kZX'
        'JJZA==');

@$core.Deprecated('Use cancelReminderRequestDescriptor instead')
const CancelReminderRequest$json = {
  '1': 'CancelReminderRequest',
  '2': [
    {'1': 'reminder_id', '3': 1, '4': 1, '5': 9, '10': 'reminderId'},
  ],
};

/// Descriptor for `CancelReminderRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List cancelReminderRequestDescriptor = $convert.base64Decode(
    'ChVDYW5jZWxSZW1pbmRlclJlcXVlc3QSHwoLcmVtaW5kZXJfaWQYASABKAlSCnJlbWluZGVySW'
    'Q=');

@$core.Deprecated('Use deleteReminderRequestDescriptor instead')
const DeleteReminderRequest$json = {
  '1': 'DeleteReminderRequest',
  '2': [
    {'1': 'reminder_id', '3': 1, '4': 1, '5': 9, '10': 'reminderId'},
  ],
};

/// Descriptor for `DeleteReminderRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteReminderRequestDescriptor = $convert.base64Decode(
    'ChVEZWxldGVSZW1pbmRlclJlcXVlc3QSHwoLcmVtaW5kZXJfaWQYASABKAlSCnJlbWluZGVySW'
    'Q=');

@$core.Deprecated('Use deleteReminderResponseDescriptor instead')
const DeleteReminderResponse$json = {
  '1': 'DeleteReminderResponse',
};

/// Descriptor for `DeleteReminderResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteReminderResponseDescriptor =
    $convert.base64Decode('ChZEZWxldGVSZW1pbmRlclJlc3BvbnNl');
