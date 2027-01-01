// This is a generated file - do not edit.
//
// Generated from turing/v1/sessions.proto.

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

@$core.Deprecated('Use sessionListFilterDescriptor instead')
const SessionListFilter$json = {
  '1': 'SessionListFilter',
  '2': [
    {'1': 'SESSION_LIST_FILTER_UNSPECIFIED', '2': 0},
    {'1': 'SESSION_LIST_FILTER_ACTIVE', '2': 1},
    {'1': 'SESSION_LIST_FILTER_ARCHIVED', '2': 2},
    {'1': 'SESSION_LIST_FILTER_ALL', '2': 3},
  ],
};

/// Descriptor for `SessionListFilter`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List sessionListFilterDescriptor = $convert.base64Decode(
    'ChFTZXNzaW9uTGlzdEZpbHRlchIjCh9TRVNTSU9OX0xJU1RfRklMVEVSX1VOU1BFQ0lGSUVEEA'
    'ASHgoaU0VTU0lPTl9MSVNUX0ZJTFRFUl9BQ1RJVkUQARIgChxTRVNTSU9OX0xJU1RfRklMVEVS'
    'X0FSQ0hJVkVEEAISGwoXU0VTU0lPTl9MSVNUX0ZJTFRFUl9BTEwQAw==');

@$core.Deprecated('Use sessionDeletionStateDescriptor instead')
const SessionDeletionState$json = {
  '1': 'SessionDeletionState',
  '2': [
    {'1': 'SESSION_DELETION_STATE_UNSPECIFIED', '2': 0},
    {'1': 'SESSION_DELETION_STATE_IN_PROGRESS', '2': 1},
    {'1': 'SESSION_DELETION_STATE_FAILED_EXTERNAL', '2': 2},
    {'1': 'SESSION_DELETION_STATE_COMPLETED', '2': 3},
  ],
};

/// Descriptor for `SessionDeletionState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List sessionDeletionStateDescriptor = $convert.base64Decode(
    'ChRTZXNzaW9uRGVsZXRpb25TdGF0ZRImCiJTRVNTSU9OX0RFTEVUSU9OX1NUQVRFX1VOU1BFQ0'
    'lGSUVEEAASJgoiU0VTU0lPTl9ERUxFVElPTl9TVEFURV9JTl9QUk9HUkVTUxABEioKJlNFU1NJ'
    'T05fREVMRVRJT05fU1RBVEVfRkFJTEVEX0VYVEVSTkFMEAISJAogU0VTU0lPTl9ERUxFVElPTl'
    '9TVEFURV9DT01QTEVURUQQAw==');

@$core.Deprecated('Use searchMessagesResponseFormatDescriptor instead')
const SearchMessagesResponseFormat$json = {
  '1': 'SearchMessagesResponseFormat',
  '2': [
    {'1': 'SEARCH_MESSAGES_RESPONSE_FORMAT_UNSPECIFIED', '2': 0},
    {'1': 'SEARCH_MESSAGES_RESPONSE_FORMAT_LEGACY_MESSAGES', '2': 1},
    {'1': 'SEARCH_MESSAGES_RESPONSE_FORMAT_HITS', '2': 2},
  ],
};

/// Descriptor for `SearchMessagesResponseFormat`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List searchMessagesResponseFormatDescriptor = $convert.base64Decode(
    'ChxTZWFyY2hNZXNzYWdlc1Jlc3BvbnNlRm9ybWF0Ei8KK1NFQVJDSF9NRVNTQUdFU19SRVNQT0'
    '5TRV9GT1JNQVRfVU5TUEVDSUZJRUQQABIzCi9TRUFSQ0hfTUVTU0FHRVNfUkVTUE9OU0VfRk9S'
    'TUFUX0xFR0FDWV9NRVNTQUdFUxABEigKJFNFQVJDSF9NRVNTQUdFU19SRVNQT05TRV9GT1JNQV'
    'RfSElUUxAC');

@$core.Deprecated('Use recallMatchModeDescriptor instead')
const RecallMatchMode$json = {
  '1': 'RecallMatchMode',
  '2': [
    {'1': 'RECALL_MATCH_MODE_UNSPECIFIED', '2': 0},
    {'1': 'RECALL_MATCH_MODE_TERMS', '2': 1},
    {'1': 'RECALL_MATCH_MODE_PHRASE', '2': 2},
  ],
};

/// Descriptor for `RecallMatchMode`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List recallMatchModeDescriptor = $convert.base64Decode(
    'Cg9SZWNhbGxNYXRjaE1vZGUSIQodUkVDQUxMX01BVENIX01PREVfVU5TUEVDSUZJRUQQABIbCh'
    'dSRUNBTExfTUFUQ0hfTU9ERV9URVJNUxABEhwKGFJFQ0FMTF9NQVRDSF9NT0RFX1BIUkFTRRAC');

@$core.Deprecated('Use sessionDescriptor instead')
const Session$json = {
  '1': 'Session',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'title', '3': 2, '4': 1, '5': 9, '10': 'title'},
    {'1': 'status', '3': 3, '4': 1, '5': 9, '10': 'status'},
    {
      '1': 'created_at',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'updated_at',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
  ],
};

/// Descriptor for `Session`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionDescriptor = $convert.base64Decode(
    'CgdTZXNzaW9uEh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZBIUCgV0aXRsZRgCIAEoCV'
    'IFdGl0bGUSFgoGc3RhdHVzGAMgASgJUgZzdGF0dXMSOQoKY3JlYXRlZF9hdBgEIAEoCzIaLmdv'
    'b2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCWNyZWF0ZWRBdBI5Cgp1cGRhdGVkX2F0GAUgASgLMh'
    'ouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJdXBkYXRlZEF0');

@$core.Deprecated('Use createSessionRequestDescriptor instead')
const CreateSessionRequest$json = {
  '1': 'CreateSessionRequest',
  '2': [
    {'1': 'title', '3': 1, '4': 1, '5': 9, '10': 'title'},
  ],
};

/// Descriptor for `CreateSessionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createSessionRequestDescriptor =
    $convert.base64Decode(
        'ChRDcmVhdGVTZXNzaW9uUmVxdWVzdBIUCgV0aXRsZRgBIAEoCVIFdGl0bGU=');

@$core.Deprecated('Use createSessionResponseDescriptor instead')
const CreateSessionResponse$json = {
  '1': 'CreateSessionResponse',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {
      '1': 'created_at',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
  ],
};

/// Descriptor for `CreateSessionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createSessionResponseDescriptor = $convert.base64Decode(
    'ChVDcmVhdGVTZXNzaW9uUmVzcG9uc2USHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklkEj'
    'kKCmNyZWF0ZWRfYXQYAiABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUgljcmVhdGVk'
    'QXQ=');

@$core.Deprecated('Use listSessionsRequestDescriptor instead')
const ListSessionsRequest$json = {
  '1': 'ListSessionsRequest',
  '2': [
    {
      '1': 'page',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.PageRequest',
      '10': 'page'
    },
    {
      '1': 'filter',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.SessionListFilter',
      '10': 'filter'
    },
  ],
};

/// Descriptor for `ListSessionsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSessionsRequestDescriptor = $convert.base64Decode(
    'ChNMaXN0U2Vzc2lvbnNSZXF1ZXN0EioKBHBhZ2UYASABKAsyFi50dXJpbmcudjEuUGFnZVJlcX'
    'Vlc3RSBHBhZ2USNAoGZmlsdGVyGAIgASgOMhwudHVyaW5nLnYxLlNlc3Npb25MaXN0RmlsdGVy'
    'UgZmaWx0ZXI=');

@$core.Deprecated('Use listSessionsResponseDescriptor instead')
const ListSessionsResponse$json = {
  '1': 'ListSessionsResponse',
  '2': [
    {
      '1': 'sessions',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.Session',
      '10': 'sessions'
    },
    {
      '1': 'page',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.PageResponse',
      '10': 'page'
    },
  ],
};

/// Descriptor for `ListSessionsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSessionsResponseDescriptor = $convert.base64Decode(
    'ChRMaXN0U2Vzc2lvbnNSZXNwb25zZRIuCghzZXNzaW9ucxgBIAMoCzISLnR1cmluZy52MS5TZX'
    'NzaW9uUghzZXNzaW9ucxIrCgRwYWdlGAIgASgLMhcudHVyaW5nLnYxLlBhZ2VSZXNwb25zZVIE'
    'cGFnZQ==');

@$core.Deprecated('Use getSessionRequestDescriptor instead')
const GetSessionRequest$json = {
  '1': 'GetSessionRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
  ],
};

/// Descriptor for `GetSessionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getSessionRequestDescriptor = $convert.base64Decode(
    'ChFHZXRTZXNzaW9uUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQ=');

@$core.Deprecated('Use deleteSessionRequestDescriptor instead')
const DeleteSessionRequest$json = {
  '1': 'DeleteSessionRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
  ],
};

/// Descriptor for `DeleteSessionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteSessionRequestDescriptor = $convert.base64Decode(
    'ChREZWxldGVTZXNzaW9uUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQ=');

@$core.Deprecated('Use sessionDeletionReceiptDescriptor instead')
const SessionDeletionReceipt$json = {
  '1': 'SessionDeletionReceipt',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {
      '1': 'state',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.SessionDeletionState',
      '10': 'state'
    },
    {
      '1': 'lifecycle_version',
      '3': 3,
      '4': 1,
      '5': 3,
      '10': 'lifecycleVersion'
    },
    {'1': 'retryable', '3': 4, '4': 1, '5': 8, '10': 'retryable'},
    {'1': 'error_code', '3': 5, '4': 1, '5': 9, '10': 'errorCode'},
    {
      '1': 'terminal_sequence',
      '3': 6,
      '4': 1,
      '5': 3,
      '10': 'terminalSequence'
    },
    {'1': 'run_count', '3': 7, '4': 1, '5': 5, '10': 'runCount'},
    {'1': 'message_count', '3': 8, '4': 1, '5': 5, '10': 'messageCount'},
    {
      '1': 'retained_legacy_artifact_count',
      '3': 9,
      '4': 1,
      '5': 5,
      '10': 'retainedLegacyArtifactCount'
    },
  ],
};

/// Descriptor for `SessionDeletionReceipt`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionDeletionReceiptDescriptor = $convert.base64Decode(
    'ChZTZXNzaW9uRGVsZXRpb25SZWNlaXB0Eh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZB'
    'I1CgVzdGF0ZRgCIAEoDjIfLnR1cmluZy52MS5TZXNzaW9uRGVsZXRpb25TdGF0ZVIFc3RhdGUS'
    'KwoRbGlmZWN5Y2xlX3ZlcnNpb24YAyABKANSEGxpZmVjeWNsZVZlcnNpb24SHAoJcmV0cnlhYm'
    'xlGAQgASgIUglyZXRyeWFibGUSHQoKZXJyb3JfY29kZRgFIAEoCVIJZXJyb3JDb2RlEisKEXRl'
    'cm1pbmFsX3NlcXVlbmNlGAYgASgDUhB0ZXJtaW5hbFNlcXVlbmNlEhsKCXJ1bl9jb3VudBgHIA'
    'EoBVIIcnVuQ291bnQSIwoNbWVzc2FnZV9jb3VudBgIIAEoBVIMbWVzc2FnZUNvdW50EkMKHnJl'
    'dGFpbmVkX2xlZ2FjeV9hcnRpZmFjdF9jb3VudBgJIAEoBVIbcmV0YWluZWRMZWdhY3lBcnRpZm'
    'FjdENvdW50');

@$core.Deprecated('Use listSessionDeletionReceiptsRequestDescriptor instead')
const ListSessionDeletionReceiptsRequest$json = {
  '1': 'ListSessionDeletionReceiptsRequest',
};

/// Descriptor for `ListSessionDeletionReceiptsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSessionDeletionReceiptsRequestDescriptor =
    $convert.base64Decode('CiJMaXN0U2Vzc2lvbkRlbGV0aW9uUmVjZWlwdHNSZXF1ZXN0');

@$core.Deprecated('Use listSessionDeletionReceiptsResponseDescriptor instead')
const ListSessionDeletionReceiptsResponse$json = {
  '1': 'ListSessionDeletionReceiptsResponse',
  '2': [
    {
      '1': 'deletions',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.SessionDeletionReceipt',
      '10': 'deletions'
    },
  ],
};

/// Descriptor for `ListSessionDeletionReceiptsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSessionDeletionReceiptsResponseDescriptor =
    $convert.base64Decode(
        'CiNMaXN0U2Vzc2lvbkRlbGV0aW9uUmVjZWlwdHNSZXNwb25zZRI/CglkZWxldGlvbnMYASADKA'
        'syIS50dXJpbmcudjEuU2Vzc2lvbkRlbGV0aW9uUmVjZWlwdFIJZGVsZXRpb25z');

@$core.Deprecated('Use deleteSessionResponseDescriptor instead')
const DeleteSessionResponse$json = {
  '1': 'DeleteSessionResponse',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {
      '1': 'deletion',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.SessionDeletionReceipt',
      '10': 'deletion'
    },
  ],
};

/// Descriptor for `DeleteSessionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteSessionResponseDescriptor = $convert.base64Decode(
    'ChVEZWxldGVTZXNzaW9uUmVzcG9uc2USHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklkEj'
    '0KCGRlbGV0aW9uGAIgASgLMiEudHVyaW5nLnYxLlNlc3Npb25EZWxldGlvblJlY2VpcHRSCGRl'
    'bGV0aW9u');

@$core.Deprecated('Use renameSessionRequestDescriptor instead')
const RenameSessionRequest$json = {
  '1': 'RenameSessionRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'title', '3': 2, '4': 1, '5': 9, '10': 'title'},
  ],
};

/// Descriptor for `RenameSessionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List renameSessionRequestDescriptor = $convert.base64Decode(
    'ChRSZW5hbWVTZXNzaW9uUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQSFA'
    'oFdGl0bGUYAiABKAlSBXRpdGxl');

@$core.Deprecated('Use renameSessionResponseDescriptor instead')
const RenameSessionResponse$json = {
  '1': 'RenameSessionResponse',
  '2': [
    {
      '1': 'session',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.Session',
      '10': 'session'
    },
  ],
};

/// Descriptor for `RenameSessionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List renameSessionResponseDescriptor = $convert.base64Decode(
    'ChVSZW5hbWVTZXNzaW9uUmVzcG9uc2USLAoHc2Vzc2lvbhgBIAEoCzISLnR1cmluZy52MS5TZX'
    'NzaW9uUgdzZXNzaW9u');

@$core.Deprecated('Use archiveSessionRequestDescriptor instead')
const ArchiveSessionRequest$json = {
  '1': 'ArchiveSessionRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
  ],
};

/// Descriptor for `ArchiveSessionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List archiveSessionRequestDescriptor = $convert.base64Decode(
    'ChVBcmNoaXZlU2Vzc2lvblJlcXVlc3QSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklk');

@$core.Deprecated('Use archiveSessionResponseDescriptor instead')
const ArchiveSessionResponse$json = {
  '1': 'ArchiveSessionResponse',
  '2': [
    {
      '1': 'session',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.Session',
      '10': 'session'
    },
  ],
};

/// Descriptor for `ArchiveSessionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List archiveSessionResponseDescriptor =
    $convert.base64Decode(
        'ChZBcmNoaXZlU2Vzc2lvblJlc3BvbnNlEiwKB3Nlc3Npb24YASABKAsyEi50dXJpbmcudjEuU2'
        'Vzc2lvblIHc2Vzc2lvbg==');

@$core.Deprecated('Use restoreSessionRequestDescriptor instead')
const RestoreSessionRequest$json = {
  '1': 'RestoreSessionRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
  ],
};

/// Descriptor for `RestoreSessionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List restoreSessionRequestDescriptor = $convert.base64Decode(
    'ChVSZXN0b3JlU2Vzc2lvblJlcXVlc3QSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklk');

@$core.Deprecated('Use restoreSessionResponseDescriptor instead')
const RestoreSessionResponse$json = {
  '1': 'RestoreSessionResponse',
  '2': [
    {
      '1': 'session',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.Session',
      '10': 'session'
    },
  ],
};

/// Descriptor for `RestoreSessionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List restoreSessionResponseDescriptor =
    $convert.base64Decode(
        'ChZSZXN0b3JlU2Vzc2lvblJlc3BvbnNlEiwKB3Nlc3Npb24YASABKAsyEi50dXJpbmcudjEuU2'
        'Vzc2lvblIHc2Vzc2lvbg==');

@$core.Deprecated('Use listMessagesRequestDescriptor instead')
const ListMessagesRequest$json = {
  '1': 'ListMessagesRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'limit', '3': 2, '4': 1, '5': 5, '10': 'limit'},
    {'1': 'before_message_id', '3': 3, '4': 1, '5': 9, '10': 'beforeMessageId'},
  ],
};

/// Descriptor for `ListMessagesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listMessagesRequestDescriptor = $convert.base64Decode(
    'ChNMaXN0TWVzc2FnZXNSZXF1ZXN0Eh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZBIUCg'
    'VsaW1pdBgCIAEoBVIFbGltaXQSKgoRYmVmb3JlX21lc3NhZ2VfaWQYAyABKAlSD2JlZm9yZU1l'
    'c3NhZ2VJZA==');

@$core.Deprecated('Use listMessagesResponseDescriptor instead')
const ListMessagesResponse$json = {
  '1': 'ListMessagesResponse',
  '2': [
    {
      '1': 'messages',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.Message',
      '10': 'messages'
    },
    {
      '1': 'latest_event_sequence',
      '3': 2,
      '4': 1,
      '5': 3,
      '10': 'latestEventSequence'
    },
  ],
};

/// Descriptor for `ListMessagesResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listMessagesResponseDescriptor = $convert.base64Decode(
    'ChRMaXN0TWVzc2FnZXNSZXNwb25zZRIuCghtZXNzYWdlcxgBIAMoCzISLnR1cmluZy52MS5NZX'
    'NzYWdlUghtZXNzYWdlcxIyChVsYXRlc3RfZXZlbnRfc2VxdWVuY2UYAiABKANSE2xhdGVzdEV2'
    'ZW50U2VxdWVuY2U=');

@$core.Deprecated('Use deleteMessageRequestDescriptor instead')
const DeleteMessageRequest$json = {
  '1': 'DeleteMessageRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'message_id', '3': 2, '4': 1, '5': 9, '10': 'messageId'},
  ],
};

/// Descriptor for `DeleteMessageRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteMessageRequestDescriptor = $convert.base64Decode(
    'ChREZWxldGVNZXNzYWdlUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQSHQ'
    'oKbWVzc2FnZV9pZBgCIAEoCVIJbWVzc2FnZUlk');

@$core.Deprecated('Use deleteMessageResponseDescriptor instead')
const DeleteMessageResponse$json = {
  '1': 'DeleteMessageResponse',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'message_id', '3': 2, '4': 1, '5': 9, '10': 'messageId'},
    {
      '1': 'deleted_message_ids',
      '3': 3,
      '4': 3,
      '5': 9,
      '10': 'deletedMessageIds'
    },
    {
      '1': 'deleted_candidate_count',
      '3': 4,
      '4': 1,
      '5': 5,
      '10': 'deletedCandidateCount'
    },
    {
      '1': 'withdrawn_note_count',
      '3': 5,
      '4': 1,
      '5': 5,
      '10': 'withdrawnNoteCount'
    },
    {
      '1': 'deleted_summary_count',
      '3': 6,
      '4': 1,
      '5': 5,
      '10': 'deletedSummaryCount'
    },
  ],
};

/// Descriptor for `DeleteMessageResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteMessageResponseDescriptor = $convert.base64Decode(
    'ChVEZWxldGVNZXNzYWdlUmVzcG9uc2USHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklkEh'
    '0KCm1lc3NhZ2VfaWQYAiABKAlSCW1lc3NhZ2VJZBIuChNkZWxldGVkX21lc3NhZ2VfaWRzGAMg'
    'AygJUhFkZWxldGVkTWVzc2FnZUlkcxI2ChdkZWxldGVkX2NhbmRpZGF0ZV9jb3VudBgEIAEoBV'
    'IVZGVsZXRlZENhbmRpZGF0ZUNvdW50EjAKFHdpdGhkcmF3bl9ub3RlX2NvdW50GAUgASgFUhJ3'
    'aXRoZHJhd25Ob3RlQ291bnQSMgoVZGVsZXRlZF9zdW1tYXJ5X2NvdW50GAYgASgFUhNkZWxldG'
    'VkU3VtbWFyeUNvdW50');

@$core.Deprecated('Use listSessionSummariesRequestDescriptor instead')
const ListSessionSummariesRequest$json = {
  '1': 'ListSessionSummariesRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'before_message_id', '3': 2, '4': 1, '5': 9, '10': 'beforeMessageId'},
    {'1': 'limit', '3': 3, '4': 1, '5': 5, '10': 'limit'},
  ],
};

/// Descriptor for `ListSessionSummariesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSessionSummariesRequestDescriptor =
    $convert.base64Decode(
        'ChtMaXN0U2Vzc2lvblN1bW1hcmllc1JlcXVlc3QSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2'
        'lvbklkEioKEWJlZm9yZV9tZXNzYWdlX2lkGAIgASgJUg9iZWZvcmVNZXNzYWdlSWQSFAoFbGlt'
        'aXQYAyABKAVSBWxpbWl0');

@$core.Deprecated('Use listSessionSummariesResponseDescriptor instead')
const ListSessionSummariesResponse$json = {
  '1': 'ListSessionSummariesResponse',
  '2': [
    {
      '1': 'summaries',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.SessionSummary',
      '10': 'summaries'
    },
  ],
};

/// Descriptor for `ListSessionSummariesResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSessionSummariesResponseDescriptor =
    $convert.base64Decode(
        'ChxMaXN0U2Vzc2lvblN1bW1hcmllc1Jlc3BvbnNlEjcKCXN1bW1hcmllcxgBIAMoCzIZLnR1cm'
        'luZy52MS5TZXNzaW9uU3VtbWFyeVIJc3VtbWFyaWVz');

@$core.Deprecated('Use searchHitDescriptor instead')
const SearchHit$json = {
  '1': 'SearchHit',
  '2': [
    {
      '1': 'message',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.Message',
      '10': 'message'
    },
    {'1': 'score', '3': 2, '4': 1, '5': 1, '10': 'score'},
    {'1': 'snippet', '3': 3, '4': 1, '5': 9, '10': 'snippet'},
  ],
};

/// Descriptor for `SearchHit`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List searchHitDescriptor = $convert.base64Decode(
    'CglTZWFyY2hIaXQSLAoHbWVzc2FnZRgBIAEoCzISLnR1cmluZy52MS5NZXNzYWdlUgdtZXNzYW'
    'dlEhQKBXNjb3JlGAIgASgBUgVzY29yZRIYCgdzbmlwcGV0GAMgASgJUgdzbmlwcGV0');

@$core.Deprecated('Use searchMessagesRequestDescriptor instead')
const SearchMessagesRequest$json = {
  '1': 'SearchMessagesRequest',
  '2': [
    {'1': 'query', '3': 1, '4': 1, '5': 9, '10': 'query'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'limit', '3': 3, '4': 1, '5': 5, '10': 'limit'},
    {
      '1': 'exclude_session_id',
      '3': 4,
      '4': 1,
      '5': 9,
      '10': 'excludeSessionId'
    },
    {
      '1': 'response_format',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.SearchMessagesResponseFormat',
      '10': 'responseFormat'
    },
  ],
};

/// Descriptor for `SearchMessagesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List searchMessagesRequestDescriptor = $convert.base64Decode(
    'ChVTZWFyY2hNZXNzYWdlc1JlcXVlc3QSFAoFcXVlcnkYASABKAlSBXF1ZXJ5Eh0KCnNlc3Npb2'
    '5faWQYAiABKAlSCXNlc3Npb25JZBIUCgVsaW1pdBgDIAEoBVIFbGltaXQSLAoSZXhjbHVkZV9z'
    'ZXNzaW9uX2lkGAQgASgJUhBleGNsdWRlU2Vzc2lvbklkElAKD3Jlc3BvbnNlX2Zvcm1hdBgFIA'
    'EoDjInLnR1cmluZy52MS5TZWFyY2hNZXNzYWdlc1Jlc3BvbnNlRm9ybWF0Ug5yZXNwb25zZUZv'
    'cm1hdA==');

@$core.Deprecated('Use searchMessagesResponseDescriptor instead')
const SearchMessagesResponse$json = {
  '1': 'SearchMessagesResponse',
  '2': [
    {
      '1': 'messages',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.Message',
      '10': 'messages'
    },
    {
      '1': 'hits',
      '3': 2,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.SearchHit',
      '10': 'hits'
    },
  ],
};

/// Descriptor for `SearchMessagesResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List searchMessagesResponseDescriptor = $convert.base64Decode(
    'ChZTZWFyY2hNZXNzYWdlc1Jlc3BvbnNlEi4KCG1lc3NhZ2VzGAEgAygLMhIudHVyaW5nLnYxLk'
    '1lc3NhZ2VSCG1lc3NhZ2VzEigKBGhpdHMYAiADKAsyFC50dXJpbmcudjEuU2VhcmNoSGl0UgRo'
    'aXRz');

@$core.Deprecated('Use recallContentFilterDescriptor instead')
const RecallContentFilter$json = {
  '1': 'RecallContentFilter',
  '2': [
    {'1': 'roles', '3': 1, '4': 3, '5': 9, '10': 'roles'},
    {'1': 'content_types', '3': 2, '4': 3, '5': 9, '10': 'contentTypes'},
  ],
};

/// Descriptor for `RecallContentFilter`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List recallContentFilterDescriptor = $convert.base64Decode(
    'ChNSZWNhbGxDb250ZW50RmlsdGVyEhQKBXJvbGVzGAEgAygJUgVyb2xlcxIjCg1jb250ZW50X3'
    'R5cGVzGAIgAygJUgxjb250ZW50VHlwZXM=');

@$core.Deprecated('Use recallMessagesRequestDescriptor instead')
const RecallMessagesRequest$json = {
  '1': 'RecallMessagesRequest',
  '2': [
    {'1': 'terms', '3': 1, '4': 3, '5': 9, '10': 'terms'},
    {
      '1': 'match_mode',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.RecallMatchMode',
      '10': 'matchMode'
    },
    {
      '1': 'include_session_id',
      '3': 3,
      '4': 1,
      '5': 9,
      '10': 'includeSessionId'
    },
    {
      '1': 'exclude_session_id',
      '3': 4,
      '4': 1,
      '5': 9,
      '10': 'excludeSessionId'
    },
    {
      '1': 'current_session_id',
      '3': 5,
      '4': 1,
      '5': 9,
      '10': 'currentSessionId'
    },
    {
      '1': 'filter',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RecallContentFilter',
      '10': 'filter'
    },
    {
      '1': 'created_after',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAfter'
    },
    {
      '1': 'created_before',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdBefore'
    },
    {'1': 'limit', '3': 9, '4': 1, '5': 5, '10': 'limit'},
    {'1': 'semantic_query', '3': 10, '4': 1, '5': 9, '10': 'semanticQuery'},
    {'1': 'run_id', '3': 11, '4': 1, '5': 9, '10': 'runId'},
    {
      '1': 'exclude_tool_evidence',
      '3': 12,
      '4': 1,
      '5': 8,
      '10': 'excludeToolEvidence'
    },
  ],
};

/// Descriptor for `RecallMessagesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List recallMessagesRequestDescriptor = $convert.base64Decode(
    'ChVSZWNhbGxNZXNzYWdlc1JlcXVlc3QSFAoFdGVybXMYASADKAlSBXRlcm1zEjkKCm1hdGNoX2'
    '1vZGUYAiABKA4yGi50dXJpbmcudjEuUmVjYWxsTWF0Y2hNb2RlUgltYXRjaE1vZGUSLAoSaW5j'
    'bHVkZV9zZXNzaW9uX2lkGAMgASgJUhBpbmNsdWRlU2Vzc2lvbklkEiwKEmV4Y2x1ZGVfc2Vzc2'
    'lvbl9pZBgEIAEoCVIQZXhjbHVkZVNlc3Npb25JZBIsChJjdXJyZW50X3Nlc3Npb25faWQYBSAB'
    'KAlSEGN1cnJlbnRTZXNzaW9uSWQSNgoGZmlsdGVyGAYgASgLMh4udHVyaW5nLnYxLlJlY2FsbE'
    'NvbnRlbnRGaWx0ZXJSBmZpbHRlchI/Cg1jcmVhdGVkX2FmdGVyGAcgASgLMhouZ29vZ2xlLnBy'
    'b3RvYnVmLlRpbWVzdGFtcFIMY3JlYXRlZEFmdGVyEkEKDmNyZWF0ZWRfYmVmb3JlGAggASgLMh'
    'ouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFINY3JlYXRlZEJlZm9yZRIUCgVsaW1pdBgJIAEo'
    'BVIFbGltaXQSJQoOc2VtYW50aWNfcXVlcnkYCiABKAlSDXNlbWFudGljUXVlcnkSFQoGcnVuX2'
    'lkGAsgASgJUgVydW5JZBIyChVleGNsdWRlX3Rvb2xfZXZpZGVuY2UYDCABKAhSE2V4Y2x1ZGVU'
    'b29sRXZpZGVuY2U=');

@$core.Deprecated('Use toolEvidenceAttributionDescriptor instead')
const ToolEvidenceAttribution$json = {
  '1': 'ToolEvidenceAttribution',
  '2': [
    {'1': 'evidence_id', '3': 1, '4': 1, '5': 9, '10': 'evidenceId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'run_id', '3': 3, '4': 1, '5': 9, '10': 'runId'},
    {'1': 'tool_call_id', '3': 4, '4': 1, '5': 9, '10': 'toolCallId'},
    {'1': 'server_name', '3': 5, '4': 1, '5': 9, '10': 'serverName'},
    {'1': 'tool_name', '3': 6, '4': 1, '5': 9, '10': 'toolName'},
    {'1': 'source_label', '3': 7, '4': 1, '5': 9, '10': 'sourceLabel'},
    {'1': 'trust_class', '3': 8, '4': 1, '5': 9, '10': 'trustClass'},
    {
      '1': 'created_at',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
  ],
};

/// Descriptor for `ToolEvidenceAttribution`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List toolEvidenceAttributionDescriptor = $convert.base64Decode(
    'ChdUb29sRXZpZGVuY2VBdHRyaWJ1dGlvbhIfCgtldmlkZW5jZV9pZBgBIAEoCVIKZXZpZGVuY2'
    'VJZBIdCgpzZXNzaW9uX2lkGAIgASgJUglzZXNzaW9uSWQSFQoGcnVuX2lkGAMgASgJUgVydW5J'
    'ZBIgCgx0b29sX2NhbGxfaWQYBCABKAlSCnRvb2xDYWxsSWQSHwoLc2VydmVyX25hbWUYBSABKA'
    'lSCnNlcnZlck5hbWUSGwoJdG9vbF9uYW1lGAYgASgJUgh0b29sTmFtZRIhCgxzb3VyY2VfbGFi'
    'ZWwYByABKAlSC3NvdXJjZUxhYmVsEh8KC3RydXN0X2NsYXNzGAggASgJUgp0cnVzdENsYXNzEj'
    'kKCmNyZWF0ZWRfYXQYCSABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUgljcmVhdGVk'
    'QXQ=');

@$core.Deprecated('Use recallHitDescriptor instead')
const RecallHit$json = {
  '1': 'RecallHit',
  '2': [
    {
      '1': 'message',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.Message',
      '10': 'message'
    },
    {'1': 'score', '3': 2, '4': 1, '5': 1, '10': 'score'},
    {'1': 'matched_terms', '3': 3, '4': 1, '5': 5, '10': 'matchedTerms'},
    {'1': 'snippet', '3': 4, '4': 1, '5': 9, '10': 'snippet'},
    {'1': 'match_sources', '3': 5, '4': 3, '5': 9, '10': 'matchSources'},
    {
      '1': 'tool_evidence',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.ToolEvidenceAttribution',
      '10': 'toolEvidence'
    },
  ],
};

/// Descriptor for `RecallHit`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List recallHitDescriptor = $convert.base64Decode(
    'CglSZWNhbGxIaXQSLAoHbWVzc2FnZRgBIAEoCzISLnR1cmluZy52MS5NZXNzYWdlUgdtZXNzYW'
    'dlEhQKBXNjb3JlGAIgASgBUgVzY29yZRIjCg1tYXRjaGVkX3Rlcm1zGAMgASgFUgxtYXRjaGVk'
    'VGVybXMSGAoHc25pcHBldBgEIAEoCVIHc25pcHBldBIjCg1tYXRjaF9zb3VyY2VzGAUgAygJUg'
    'xtYXRjaFNvdXJjZXMSRwoNdG9vbF9ldmlkZW5jZRgGIAEoCzIiLnR1cmluZy52MS5Ub29sRXZp'
    'ZGVuY2VBdHRyaWJ1dGlvblIMdG9vbEV2aWRlbmNl');

@$core.Deprecated('Use recallMessagesResponseDescriptor instead')
const RecallMessagesResponse$json = {
  '1': 'RecallMessagesResponse',
  '2': [
    {
      '1': 'hits',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.RecallHit',
      '10': 'hits'
    },
  ],
};

/// Descriptor for `RecallMessagesResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List recallMessagesResponseDescriptor =
    $convert.base64Decode(
        'ChZSZWNhbGxNZXNzYWdlc1Jlc3BvbnNlEigKBGhpdHMYASADKAsyFC50dXJpbmcudjEuUmVjYW'
        'xsSGl0UgRoaXRz');

@$core.Deprecated('Use getConfigRequestDescriptor instead')
const GetConfigRequest$json = {
  '1': 'GetConfigRequest',
};

/// Descriptor for `GetConfigRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getConfigRequestDescriptor =
    $convert.base64Decode('ChBHZXRDb25maWdSZXF1ZXN0');

@$core.Deprecated('Use getConfigResponseDescriptor instead')
const GetConfigResponse$json = {
  '1': 'GetConfigResponse',
  '2': [
    {
      '1': 'providers',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.ProviderConfig',
      '10': 'providers'
    },
    {
      '1': 'approvals_enabled',
      '3': 2,
      '4': 1,
      '5': 8,
      '10': 'approvalsEnabled'
    },
    {'1': 'files_mcp_enabled', '3': 3, '4': 1, '5': 8, '10': 'filesMcpEnabled'},
    {
      '1': 'local_engines',
      '3': 4,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.LocalEngineDescriptor',
      '10': 'localEngines'
    },
    {
      '1': 'default_local_engine_id',
      '3': 5,
      '4': 1,
      '5': 9,
      '10': 'defaultLocalEngineId'
    },
  ],
};

/// Descriptor for `GetConfigResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getConfigResponseDescriptor = $convert.base64Decode(
    'ChFHZXRDb25maWdSZXNwb25zZRI3Cglwcm92aWRlcnMYASADKAsyGS50dXJpbmcudjEuUHJvdm'
    'lkZXJDb25maWdSCXByb3ZpZGVycxIrChFhcHByb3ZhbHNfZW5hYmxlZBgCIAEoCFIQYXBwcm92'
    'YWxzRW5hYmxlZBIqChFmaWxlc19tY3BfZW5hYmxlZBgDIAEoCFIPZmlsZXNNY3BFbmFibGVkEk'
    'UKDWxvY2FsX2VuZ2luZXMYBCADKAsyIC50dXJpbmcudjEuTG9jYWxFbmdpbmVEZXNjcmlwdG9y'
    'Ugxsb2NhbEVuZ2luZXMSNQoXZGVmYXVsdF9sb2NhbF9lbmdpbmVfaWQYBSABKAlSFGRlZmF1bH'
    'RMb2NhbEVuZ2luZUlk');

@$core.Deprecated('Use getSessionLocalEngineRequestDescriptor instead')
const GetSessionLocalEngineRequest$json = {
  '1': 'GetSessionLocalEngineRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
  ],
};

/// Descriptor for `GetSessionLocalEngineRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getSessionLocalEngineRequestDescriptor =
    $convert.base64Decode(
        'ChxHZXRTZXNzaW9uTG9jYWxFbmdpbmVSZXF1ZXN0Eh0KCnNlc3Npb25faWQYASABKAlSCXNlc3'
        'Npb25JZA==');

@$core.Deprecated('Use setSessionLocalEngineRequestDescriptor instead')
const SetSessionLocalEngineRequest$json = {
  '1': 'SetSessionLocalEngineRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'local_engine_id', '3': 2, '4': 1, '5': 9, '10': 'localEngineId'},
  ],
};

/// Descriptor for `SetSessionLocalEngineRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setSessionLocalEngineRequestDescriptor =
    $convert.base64Decode(
        'ChxTZXRTZXNzaW9uTG9jYWxFbmdpbmVSZXF1ZXN0Eh0KCnNlc3Npb25faWQYASABKAlSCXNlc3'
        'Npb25JZBImCg9sb2NhbF9lbmdpbmVfaWQYAiABKAlSDWxvY2FsRW5naW5lSWQ=');

@$core.Deprecated('Use clearSessionLocalEngineRequestDescriptor instead')
const ClearSessionLocalEngineRequest$json = {
  '1': 'ClearSessionLocalEngineRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
  ],
};

/// Descriptor for `ClearSessionLocalEngineRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List clearSessionLocalEngineRequestDescriptor =
    $convert.base64Decode(
        'Ch5DbGVhclNlc3Npb25Mb2NhbEVuZ2luZVJlcXVlc3QSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2'
        'Vzc2lvbklk');

@$core.Deprecated('Use sessionLocalEngineResponseDescriptor instead')
const SessionLocalEngineResponse$json = {
  '1': 'SessionLocalEngineResponse',
  '2': [
    {'1': 'local_engine_id', '3': 1, '4': 1, '5': 9, '10': 'localEngineId'},
    {
      '1': 'effective_local_engine_id',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'effectiveLocalEngineId'
    },
    {
      '1': 'engine',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.LocalEngineDescriptor',
      '10': 'engine'
    },
  ],
};

/// Descriptor for `SessionLocalEngineResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionLocalEngineResponseDescriptor = $convert.base64Decode(
    'ChpTZXNzaW9uTG9jYWxFbmdpbmVSZXNwb25zZRImCg9sb2NhbF9lbmdpbmVfaWQYASABKAlSDW'
    'xvY2FsRW5naW5lSWQSOQoZZWZmZWN0aXZlX2xvY2FsX2VuZ2luZV9pZBgCIAEoCVIWZWZmZWN0'
    'aXZlTG9jYWxFbmdpbmVJZBI4CgZlbmdpbmUYAyABKAsyIC50dXJpbmcudjEuTG9jYWxFbmdpbm'
    'VEZXNjcmlwdG9yUgZlbmdpbmU=');

@$core.Deprecated('Use listAgentsRequestDescriptor instead')
const ListAgentsRequest$json = {
  '1': 'ListAgentsRequest',
};

/// Descriptor for `ListAgentsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listAgentsRequestDescriptor =
    $convert.base64Decode('ChFMaXN0QWdlbnRzUmVxdWVzdA==');

@$core.Deprecated('Use listAgentsResponseDescriptor instead')
const ListAgentsResponse$json = {
  '1': 'ListAgentsResponse',
  '2': [
    {
      '1': 'agents',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.AgentDescriptor',
      '10': 'agents'
    },
  ],
};

/// Descriptor for `ListAgentsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listAgentsResponseDescriptor = $convert.base64Decode(
    'ChJMaXN0QWdlbnRzUmVzcG9uc2USMgoGYWdlbnRzGAEgAygLMhoudHVyaW5nLnYxLkFnZW50RG'
    'VzY3JpcHRvclIGYWdlbnRz');

@$core.Deprecated('Use toolDescriptorDescriptor instead')
const ToolDescriptor$json = {
  '1': 'ToolDescriptor',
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

/// Descriptor for `ToolDescriptor`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List toolDescriptorDescriptor = $convert.base64Decode(
    'Cg5Ub29sRGVzY3JpcHRvchIfCgtzZXJ2ZXJfbmFtZRgBIAEoCVIKc2VydmVyTmFtZRIbCgl0b2'
    '9sX25hbWUYAiABKAlSCHRvb2xOYW1lEi0KBnBvbGljeRgDIAEoDjIVLnR1cmluZy52MS5Ub29s'
    'UG9saWN5UgZwb2xpY3k=');

@$core.Deprecated('Use listToolsRequestDescriptor instead')
const ListToolsRequest$json = {
  '1': 'ListToolsRequest',
};

/// Descriptor for `ListToolsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listToolsRequestDescriptor =
    $convert.base64Decode('ChBMaXN0VG9vbHNSZXF1ZXN0');

@$core.Deprecated('Use listToolsResponseDescriptor instead')
const ListToolsResponse$json = {
  '1': 'ListToolsResponse',
  '2': [
    {
      '1': 'tools',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.ToolDescriptor',
      '10': 'tools'
    },
  ],
};

/// Descriptor for `ListToolsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listToolsResponseDescriptor = $convert.base64Decode(
    'ChFMaXN0VG9vbHNSZXNwb25zZRIvCgV0b29scxgBIAMoCzIZLnR1cmluZy52MS5Ub29sRGVzY3'
    'JpcHRvclIFdG9vbHM=');
