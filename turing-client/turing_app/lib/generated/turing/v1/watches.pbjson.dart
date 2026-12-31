// This is a generated file - do not edit.
//
// Generated from turing/v1/watches.proto.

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

@$core.Deprecated('Use watchModeDescriptor instead')
const WatchMode$json = {
  '1': 'WatchMode',
  '2': [
    {'1': 'WATCH_MODE_UNSPECIFIED', '2': 0},
    {'1': 'WATCH_MODE_OBSERVE', '2': 1},
    {'1': 'WATCH_MODE_AUTO', '2': 2},
  ],
};

/// Descriptor for `WatchMode`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List watchModeDescriptor = $convert.base64Decode(
    'CglXYXRjaE1vZGUSGgoWV0FUQ0hfTU9ERV9VTlNQRUNJRklFRBAAEhYKEldBVENIX01PREVfT0'
    'JTRVJWRRABEhMKD1dBVENIX01PREVfQVVUTxAC');

@$core.Deprecated('Use watchActorScopeDescriptor instead')
const WatchActorScope$json = {
  '1': 'WatchActorScope',
  '2': [
    {'1': 'WATCH_ACTOR_SCOPE_UNSPECIFIED', '2': 0},
    {'1': 'WATCH_ACTOR_SCOPE_LISTED', '2': 1},
    {'1': 'WATCH_ACTOR_SCOPE_ANYONE', '2': 2},
  ],
};

/// Descriptor for `WatchActorScope`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List watchActorScopeDescriptor = $convert.base64Decode(
    'Cg9XYXRjaEFjdG9yU2NvcGUSIQodV0FUQ0hfQUNUT1JfU0NPUEVfVU5TUEVDSUZJRUQQABIcCh'
    'hXQVRDSF9BQ1RPUl9TQ09QRV9MSVNURUQQARIcChhXQVRDSF9BQ1RPUl9TQ09QRV9BTllPTkUQ'
    'Ag==');

@$core.Deprecated('Use watchStatusDescriptor instead')
const WatchStatus$json = {
  '1': 'WatchStatus',
  '2': [
    {'1': 'WATCH_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'WATCH_STATUS_PAUSED', '2': 1},
    {'1': 'WATCH_STATUS_HEALTHY', '2': 2},
    {'1': 'WATCH_STATUS_ERROR', '2': 3},
    {'1': 'WATCH_STATUS_BACKLOG', '2': 4},
    {'1': 'WATCH_STATUS_SUSPENDED', '2': 5},
  ],
};

/// Descriptor for `WatchStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List watchStatusDescriptor = $convert.base64Decode(
    'CgtXYXRjaFN0YXR1cxIcChhXQVRDSF9TVEFUVVNfVU5TUEVDSUZJRUQQABIXChNXQVRDSF9TVE'
    'FUVVNfUEFVU0VEEAESGAoUV0FUQ0hfU1RBVFVTX0hFQUxUSFkQAhIWChJXQVRDSF9TVEFUVVNf'
    'RVJST1IQAxIYChRXQVRDSF9TVEFUVVNfQkFDS0xPRxAEEhoKFldBVENIX1NUQVRVU19TVVNQRU'
    '5ERUQQBQ==');

@$core.Deprecated('Use watchRepositoryDescriptor instead')
const WatchRepository$json = {
  '1': 'WatchRepository',
  '2': [
    {'1': 'repo_id', '3': 1, '4': 1, '5': 3, '10': 'repoId'},
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {
      '1': 'added_at',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'addedAt'
    },
  ],
};

/// Descriptor for `WatchRepository`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List watchRepositoryDescriptor = $convert.base64Decode(
    'Cg9XYXRjaFJlcG9zaXRvcnkSFwoHcmVwb19pZBgBIAEoA1IGcmVwb0lkEiEKDGRpc3BsYXlfbm'
    'FtZRgCIAEoCVILZGlzcGxheU5hbWUSNQoIYWRkZWRfYXQYAyABKAsyGi5nb29nbGUucHJvdG9i'
    'dWYuVGltZXN0YW1wUgdhZGRlZEF0');

@$core.Deprecated('Use watchActorDescriptor instead')
const WatchActor$json = {
  '1': 'WatchActor',
  '2': [
    {'1': 'user_id', '3': 1, '4': 1, '5': 3, '10': 'userId'},
    {'1': 'login', '3': 2, '4': 1, '5': 9, '10': 'login'},
    {'1': 'is_bot', '3': 3, '4': 1, '5': 8, '10': 'isBot'},
  ],
};

/// Descriptor for `WatchActor`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List watchActorDescriptor = $convert.base64Decode(
    'CgpXYXRjaEFjdG9yEhcKB3VzZXJfaWQYASABKANSBnVzZXJJZBIUCgVsb2dpbhgCIAEoCVIFbG'
    '9naW4SFQoGaXNfYm90GAMgASgIUgVpc0JvdA==');

@$core.Deprecated('Use watchStreamStatusDescriptor instead')
const WatchStreamStatus$json = {
  '1': 'WatchStreamStatus',
  '2': [
    {'1': 'repo_id', '3': 1, '4': 1, '5': 3, '10': 'repoId'},
    {'1': 'stream', '3': 2, '4': 1, '5': 9, '10': 'stream'},
    {
      '1': 'since',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'since'
    },
    {'1': 'failed_polls', '3': 4, '4': 1, '5': 5, '10': 'failedPolls'},
    {'1': 'access_failures', '3': 5, '4': 1, '5': 5, '10': 'accessFailures'},
    {
      '1': 'consecutive_behind',
      '3': 6,
      '4': 1,
      '5': 5,
      '10': 'consecutiveBehind'
    },
    {'1': 'in_backlog', '3': 7, '4': 1, '5': 8, '10': 'inBacklog'},
    {'1': 'last_status_code', '3': 8, '4': 1, '5': 5, '10': 'lastStatusCode'},
    {'1': 'last_skipped_from', '3': 9, '4': 1, '5': 9, '10': 'lastSkippedFrom'},
    {'1': 'last_skipped_to', '3': 10, '4': 1, '5': 9, '10': 'lastSkippedTo'},
    {
      '1': 'behind_polls_total',
      '3': 11,
      '4': 1,
      '5': 3,
      '10': 'behindPollsTotal'
    },
  ],
};

/// Descriptor for `WatchStreamStatus`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List watchStreamStatusDescriptor = $convert.base64Decode(
    'ChFXYXRjaFN0cmVhbVN0YXR1cxIXCgdyZXBvX2lkGAEgASgDUgZyZXBvSWQSFgoGc3RyZWFtGA'
    'IgASgJUgZzdHJlYW0SMAoFc2luY2UYAyABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1w'
    'UgVzaW5jZRIhCgxmYWlsZWRfcG9sbHMYBCABKAVSC2ZhaWxlZFBvbGxzEicKD2FjY2Vzc19mYW'
    'lsdXJlcxgFIAEoBVIOYWNjZXNzRmFpbHVyZXMSLQoSY29uc2VjdXRpdmVfYmVoaW5kGAYgASgF'
    'UhFjb25zZWN1dGl2ZUJlaGluZBIdCgppbl9iYWNrbG9nGAcgASgIUglpbkJhY2tsb2cSKAoQbG'
    'FzdF9zdGF0dXNfY29kZRgIIAEoBVIObGFzdFN0YXR1c0NvZGUSKgoRbGFzdF9za2lwcGVkX2Zy'
    'b20YCSABKAlSD2xhc3RTa2lwcGVkRnJvbRImCg9sYXN0X3NraXBwZWRfdG8YCiABKAlSDWxhc3'
    'RTa2lwcGVkVG8SLAoSYmVoaW5kX3BvbGxzX3RvdGFsGAsgASgDUhBiZWhpbmRQb2xsc1RvdGFs');

@$core.Deprecated('Use watchDescriptor instead')
const Watch$json = {
  '1': 'Watch',
  '2': [
    {'1': 'watch_id', '3': 1, '4': 1, '5': 9, '10': 'watchId'},
    {'1': 'name', '3': 2, '4': 1, '5': 9, '10': 'name'},
    {'1': 'connection_id', '3': 3, '4': 1, '5': 9, '10': 'connectionId'},
    {'1': 'enabled', '3': 4, '4': 1, '5': 8, '10': 'enabled'},
    {
      '1': 'mode',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.WatchMode',
      '10': 'mode'
    },
    {
      '1': 'effective_mode',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.WatchMode',
      '10': 'effectiveMode'
    },
    {
      '1': 'actor_scope',
      '3': 7,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.WatchActorScope',
      '10': 'actorScope'
    },
    {'1': 'event_kinds', '3': 8, '4': 3, '5': 9, '10': 'eventKinds'},
    {
      '1': 'repositories',
      '3': 9,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.WatchRepository',
      '10': 'repositories'
    },
    {
      '1': 'listed_actors',
      '3': 10,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.WatchActor',
      '10': 'listedActors'
    },
    {
      '1': 'poll_interval_seconds',
      '3': 11,
      '4': 1,
      '5': 5,
      '10': 'pollIntervalSeconds'
    },
    {
      '1': 'max_admitted_per_hour',
      '3': 12,
      '4': 1,
      '5': 5,
      '10': 'maxAdmittedPerHour'
    },
    {'1': 'excerpt_bytes', '3': 13, '4': 1, '5': 3, '10': 'excerptBytes'},
    {
      '1': 'status',
      '3': 14,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.WatchStatus',
      '10': 'status'
    },
    {'1': 'suspended', '3': 15, '4': 1, '5': 8, '10': 'suspended'},
    {'1': 'suspended_cause', '3': 16, '4': 1, '5': 9, '10': 'suspendedCause'},
    {
      '1': 'suspended_at',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'suspendedAt'
    },
    {'1': 'quiet_held', '3': 18, '4': 1, '5': 8, '10': 'quietHeld'},
    {
      '1': 'stale_skipped_count',
      '3': 19,
      '4': 1,
      '5': 3,
      '10': 'staleSkippedCount'
    },
    {
      '1': 'malformed_skipped_count',
      '3': 20,
      '4': 1,
      '5': 3,
      '10': 'malformedSkippedCount'
    },
    {
      '1': 'streams',
      '3': 21,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.WatchStreamStatus',
      '10': 'streams'
    },
    {
      '1': 'enabled_at',
      '3': 22,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'enabledAt'
    },
    {
      '1': 'created_at',
      '3': 23,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'updated_at',
      '3': 24,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
  ],
};

/// Descriptor for `Watch`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List watchDescriptor = $convert.base64Decode(
    'CgVXYXRjaBIZCgh3YXRjaF9pZBgBIAEoCVIHd2F0Y2hJZBISCgRuYW1lGAIgASgJUgRuYW1lEi'
    'MKDWNvbm5lY3Rpb25faWQYAyABKAlSDGNvbm5lY3Rpb25JZBIYCgdlbmFibGVkGAQgASgIUgdl'
    'bmFibGVkEigKBG1vZGUYBSABKA4yFC50dXJpbmcudjEuV2F0Y2hNb2RlUgRtb2RlEjsKDmVmZm'
    'VjdGl2ZV9tb2RlGAYgASgOMhQudHVyaW5nLnYxLldhdGNoTW9kZVINZWZmZWN0aXZlTW9kZRI7'
    'CgthY3Rvcl9zY29wZRgHIAEoDjIaLnR1cmluZy52MS5XYXRjaEFjdG9yU2NvcGVSCmFjdG9yU2'
    'NvcGUSHwoLZXZlbnRfa2luZHMYCCADKAlSCmV2ZW50S2luZHMSPgoMcmVwb3NpdG9yaWVzGAkg'
    'AygLMhoudHVyaW5nLnYxLldhdGNoUmVwb3NpdG9yeVIMcmVwb3NpdG9yaWVzEjoKDWxpc3RlZF'
    '9hY3RvcnMYCiADKAsyFS50dXJpbmcudjEuV2F0Y2hBY3RvclIMbGlzdGVkQWN0b3JzEjIKFXBv'
    'bGxfaW50ZXJ2YWxfc2Vjb25kcxgLIAEoBVITcG9sbEludGVydmFsU2Vjb25kcxIxChVtYXhfYW'
    'RtaXR0ZWRfcGVyX2hvdXIYDCABKAVSEm1heEFkbWl0dGVkUGVySG91chIjCg1leGNlcnB0X2J5'
    'dGVzGA0gASgDUgxleGNlcnB0Qnl0ZXMSLgoGc3RhdHVzGA4gASgOMhYudHVyaW5nLnYxLldhdG'
    'NoU3RhdHVzUgZzdGF0dXMSHAoJc3VzcGVuZGVkGA8gASgIUglzdXNwZW5kZWQSJwoPc3VzcGVu'
    'ZGVkX2NhdXNlGBAgASgJUg5zdXNwZW5kZWRDYXVzZRI9CgxzdXNwZW5kZWRfYXQYESABKAsyGi'
    '5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUgtzdXNwZW5kZWRBdBIdCgpxdWlldF9oZWxkGBIg'
    'ASgIUglxdWlldEhlbGQSLgoTc3RhbGVfc2tpcHBlZF9jb3VudBgTIAEoA1IRc3RhbGVTa2lwcG'
    'VkQ291bnQSNgoXbWFsZm9ybWVkX3NraXBwZWRfY291bnQYFCABKANSFW1hbGZvcm1lZFNraXBw'
    'ZWRDb3VudBI2CgdzdHJlYW1zGBUgAygLMhwudHVyaW5nLnYxLldhdGNoU3RyZWFtU3RhdHVzUg'
    'dzdHJlYW1zEjkKCmVuYWJsZWRfYXQYFiABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1w'
    'UgllbmFibGVkQXQSOQoKY3JlYXRlZF9hdBgXIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3'
    'RhbXBSCWNyZWF0ZWRBdBI5Cgp1cGRhdGVkX2F0GBggASgLMhouZ29vZ2xlLnByb3RvYnVmLlRp'
    'bWVzdGFtcFIJdXBkYXRlZEF0');

@$core.Deprecated('Use watchProposalMatchDescriptor instead')
const WatchProposalMatch$json = {
  '1': 'WatchProposalMatch',
  '2': [
    {'1': 'automation_id', '3': 1, '4': 1, '5': 9, '10': 'automationId'},
    {'1': 'automation_name', '3': 2, '4': 1, '5': 9, '10': 'automationName'},
    {
      '1': 'allowed_tools',
      '3': 3,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.AutomationTool',
      '10': 'allowedTools'
    },
    {'1': 'startable', '3': 4, '4': 1, '5': 8, '10': 'startable'},
    {
      '1': 'unstartable_reason',
      '3': 5,
      '4': 1,
      '5': 9,
      '10': 'unstartableReason'
    },
  ],
};

/// Descriptor for `WatchProposalMatch`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List watchProposalMatchDescriptor = $convert.base64Decode(
    'ChJXYXRjaFByb3Bvc2FsTWF0Y2gSIwoNYXV0b21hdGlvbl9pZBgBIAEoCVIMYXV0b21hdGlvbk'
    'lkEicKD2F1dG9tYXRpb25fbmFtZRgCIAEoCVIOYXV0b21hdGlvbk5hbWUSPgoNYWxsb3dlZF90'
    'b29scxgDIAMoCzIZLnR1cmluZy52MS5BdXRvbWF0aW9uVG9vbFIMYWxsb3dlZFRvb2xzEhwKCX'
    'N0YXJ0YWJsZRgEIAEoCFIJc3RhcnRhYmxlEi0KEnVuc3RhcnRhYmxlX3JlYXNvbhgFIAEoCVIR'
    'dW5zdGFydGFibGVSZWFzb24=');

@$core.Deprecated('Use watchProposalDescriptor instead')
const WatchProposal$json = {
  '1': 'WatchProposal',
  '2': [
    {'1': 'thread_id', '3': 1, '4': 1, '5': 9, '10': 'threadId'},
    {'1': 'watch_id', '3': 2, '4': 1, '5': 9, '10': 'watchId'},
    {'1': 'watch_name', '3': 3, '4': 1, '5': 9, '10': 'watchName'},
    {'1': 'repo_id', '3': 4, '4': 1, '5': 3, '10': 'repoId'},
    {'1': 'repository', '3': 5, '4': 1, '5': 9, '10': 'repository'},
    {'1': 'issue_number', '3': 6, '4': 1, '5': 5, '10': 'issueNumber'},
    {'1': 'event_id', '3': 7, '4': 1, '5': 9, '10': 'eventId'},
    {'1': 'event_kind', '3': 8, '4': 1, '5': 9, '10': 'eventKind'},
    {'1': 'author_login', '3': 9, '4': 1, '5': 9, '10': 'authorLogin'},
    {'1': 'author_is_bot', '3': 10, '4': 1, '5': 8, '10': 'authorIsBot'},
    {'1': 'labels', '3': 11, '4': 3, '5': 9, '10': 'labels'},
    {'1': 'excerpt', '3': 12, '4': 1, '5': 9, '10': 'excerpt'},
    {'1': 'excerpt_revision', '3': 13, '4': 1, '5': 9, '10': 'excerptRevision'},
    {'1': 'observe_only', '3': 14, '4': 1, '5': 8, '10': 'observeOnly'},
    {'1': 'status', '3': 15, '4': 1, '5': 9, '10': 'status'},
    {'1': 'reason', '3': 16, '4': 1, '5': 9, '10': 'reason'},
    {'1': 'session_id', '3': 17, '4': 1, '5': 9, '10': 'sessionId'},
    {
      '1': 'matches',
      '3': 18,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.WatchProposalMatch',
      '10': 'matches'
    },
    {
      '1': 'opened_at',
      '3': 19,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'openedAt'
    },
    {
      '1': 'dismissed_at',
      '3': 20,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'dismissedAt'
    },
  ],
};

/// Descriptor for `WatchProposal`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List watchProposalDescriptor = $convert.base64Decode(
    'Cg1XYXRjaFByb3Bvc2FsEhsKCXRocmVhZF9pZBgBIAEoCVIIdGhyZWFkSWQSGQoId2F0Y2hfaW'
    'QYAiABKAlSB3dhdGNoSWQSHQoKd2F0Y2hfbmFtZRgDIAEoCVIJd2F0Y2hOYW1lEhcKB3JlcG9f'
    'aWQYBCABKANSBnJlcG9JZBIeCgpyZXBvc2l0b3J5GAUgASgJUgpyZXBvc2l0b3J5EiEKDGlzc3'
    'VlX251bWJlchgGIAEoBVILaXNzdWVOdW1iZXISGQoIZXZlbnRfaWQYByABKAlSB2V2ZW50SWQS'
    'HQoKZXZlbnRfa2luZBgIIAEoCVIJZXZlbnRLaW5kEiEKDGF1dGhvcl9sb2dpbhgJIAEoCVILYX'
    'V0aG9yTG9naW4SIgoNYXV0aG9yX2lzX2JvdBgKIAEoCFILYXV0aG9ySXNCb3QSFgoGbGFiZWxz'
    'GAsgAygJUgZsYWJlbHMSGAoHZXhjZXJwdBgMIAEoCVIHZXhjZXJwdBIpChBleGNlcnB0X3Jldm'
    'lzaW9uGA0gASgJUg9leGNlcnB0UmV2aXNpb24SIQoMb2JzZXJ2ZV9vbmx5GA4gASgIUgtvYnNl'
    'cnZlT25seRIWCgZzdGF0dXMYDyABKAlSBnN0YXR1cxIWCgZyZWFzb24YECABKAlSBnJlYXNvbh'
    'IdCgpzZXNzaW9uX2lkGBEgASgJUglzZXNzaW9uSWQSNwoHbWF0Y2hlcxgSIAMoCzIdLnR1cmlu'
    'Zy52MS5XYXRjaFByb3Bvc2FsTWF0Y2hSB21hdGNoZXMSNwoJb3BlbmVkX2F0GBMgASgLMhouZ2'
    '9vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIIb3BlbmVkQXQSPQoMZGlzbWlzc2VkX2F0GBQgASgL'
    'MhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFILZGlzbWlzc2VkQXQ=');

@$core.Deprecated('Use watchThreadDescriptor instead')
const WatchThread$json = {
  '1': 'WatchThread',
  '2': [
    {'1': 'thread_id', '3': 1, '4': 1, '5': 9, '10': 'threadId'},
    {'1': 'watch_id', '3': 2, '4': 1, '5': 9, '10': 'watchId'},
    {'1': 'repo_id', '3': 3, '4': 1, '5': 3, '10': 'repoId'},
    {'1': 'repository', '3': 4, '4': 1, '5': 9, '10': 'repository'},
    {'1': 'issue_number', '3': 5, '4': 1, '5': 5, '10': 'issueNumber'},
    {'1': 'session_id', '3': 6, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'proposal_status', '3': 7, '4': 1, '5': 9, '10': 'proposalStatus'},
    {
      '1': 'dismissed_at',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'dismissedAt'
    },
    {
      '1': 'dismiss_generation',
      '3': 9,
      '4': 1,
      '5': 3,
      '10': 'dismissGeneration'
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

/// Descriptor for `WatchThread`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List watchThreadDescriptor = $convert.base64Decode(
    'CgtXYXRjaFRocmVhZBIbCgl0aHJlYWRfaWQYASABKAlSCHRocmVhZElkEhkKCHdhdGNoX2lkGA'
    'IgASgJUgd3YXRjaElkEhcKB3JlcG9faWQYAyABKANSBnJlcG9JZBIeCgpyZXBvc2l0b3J5GAQg'
    'ASgJUgpyZXBvc2l0b3J5EiEKDGlzc3VlX251bWJlchgFIAEoBVILaXNzdWVOdW1iZXISHQoKc2'
    'Vzc2lvbl9pZBgGIAEoCVIJc2Vzc2lvbklkEicKD3Byb3Bvc2FsX3N0YXR1cxgHIAEoCVIOcHJv'
    'cG9zYWxTdGF0dXMSPQoMZGlzbWlzc2VkX2F0GAggASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbW'
    'VzdGFtcFILZGlzbWlzc2VkQXQSLQoSZGlzbWlzc19nZW5lcmF0aW9uGAkgASgDUhFkaXNtaXNz'
    'R2VuZXJhdGlvbhI5Cgp1cGRhdGVkX2F0GAogASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdG'
    'FtcFIJdXBkYXRlZEF0');

@$core.Deprecated('Use createWatchRequestDescriptor instead')
const CreateWatchRequest$json = {
  '1': 'CreateWatchRequest',
  '2': [
    {'1': 'name', '3': 1, '4': 1, '5': 9, '10': 'name'},
    {'1': 'connection_id', '3': 2, '4': 1, '5': 9, '10': 'connectionId'},
    {'1': 'repositories', '3': 3, '4': 3, '5': 9, '10': 'repositories'},
    {'1': 'event_kinds', '3': 4, '4': 3, '5': 9, '10': 'eventKinds'},
    {
      '1': 'actor_scope',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.WatchActorScope',
      '10': 'actorScope'
    },
    {
      '1': 'listed_actor_logins',
      '3': 6,
      '4': 3,
      '5': 9,
      '10': 'listedActorLogins'
    },
    {'1': 'listed_bot_logins', '3': 7, '4': 3, '5': 9, '10': 'listedBotLogins'},
    {
      '1': 'poll_interval_seconds',
      '3': 8,
      '4': 1,
      '5': 5,
      '10': 'pollIntervalSeconds'
    },
    {
      '1': 'max_admitted_per_hour',
      '3': 9,
      '4': 1,
      '5': 5,
      '10': 'maxAdmittedPerHour'
    },
  ],
};

/// Descriptor for `CreateWatchRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createWatchRequestDescriptor = $convert.base64Decode(
    'ChJDcmVhdGVXYXRjaFJlcXVlc3QSEgoEbmFtZRgBIAEoCVIEbmFtZRIjCg1jb25uZWN0aW9uX2'
    'lkGAIgASgJUgxjb25uZWN0aW9uSWQSIgoMcmVwb3NpdG9yaWVzGAMgAygJUgxyZXBvc2l0b3Jp'
    'ZXMSHwoLZXZlbnRfa2luZHMYBCADKAlSCmV2ZW50S2luZHMSOwoLYWN0b3Jfc2NvcGUYBSABKA'
    '4yGi50dXJpbmcudjEuV2F0Y2hBY3RvclNjb3BlUgphY3RvclNjb3BlEi4KE2xpc3RlZF9hY3Rv'
    'cl9sb2dpbnMYBiADKAlSEWxpc3RlZEFjdG9yTG9naW5zEioKEWxpc3RlZF9ib3RfbG9naW5zGA'
    'cgAygJUg9saXN0ZWRCb3RMb2dpbnMSMgoVcG9sbF9pbnRlcnZhbF9zZWNvbmRzGAggASgFUhNw'
    'b2xsSW50ZXJ2YWxTZWNvbmRzEjEKFW1heF9hZG1pdHRlZF9wZXJfaG91chgJIAEoBVISbWF4QW'
    'RtaXR0ZWRQZXJIb3Vy');

@$core.Deprecated('Use updateWatchRequestDescriptor instead')
const UpdateWatchRequest$json = {
  '1': 'UpdateWatchRequest',
  '2': [
    {'1': 'watch_id', '3': 1, '4': 1, '5': 9, '10': 'watchId'},
    {'1': 'name', '3': 2, '4': 1, '5': 9, '10': 'name'},
    {'1': 'repositories', '3': 3, '4': 3, '5': 9, '10': 'repositories'},
    {'1': 'event_kinds', '3': 4, '4': 3, '5': 9, '10': 'eventKinds'},
    {
      '1': 'actor_scope',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.WatchActorScope',
      '10': 'actorScope'
    },
    {
      '1': 'listed_actor_logins',
      '3': 6,
      '4': 3,
      '5': 9,
      '10': 'listedActorLogins'
    },
    {'1': 'listed_bot_logins', '3': 7, '4': 3, '5': 9, '10': 'listedBotLogins'},
    {
      '1': 'poll_interval_seconds',
      '3': 8,
      '4': 1,
      '5': 5,
      '10': 'pollIntervalSeconds'
    },
    {
      '1': 'max_admitted_per_hour',
      '3': 9,
      '4': 1,
      '5': 5,
      '10': 'maxAdmittedPerHour'
    },
  ],
};

/// Descriptor for `UpdateWatchRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateWatchRequestDescriptor = $convert.base64Decode(
    'ChJVcGRhdGVXYXRjaFJlcXVlc3QSGQoId2F0Y2hfaWQYASABKAlSB3dhdGNoSWQSEgoEbmFtZR'
    'gCIAEoCVIEbmFtZRIiCgxyZXBvc2l0b3JpZXMYAyADKAlSDHJlcG9zaXRvcmllcxIfCgtldmVu'
    'dF9raW5kcxgEIAMoCVIKZXZlbnRLaW5kcxI7CgthY3Rvcl9zY29wZRgFIAEoDjIaLnR1cmluZy'
    '52MS5XYXRjaEFjdG9yU2NvcGVSCmFjdG9yU2NvcGUSLgoTbGlzdGVkX2FjdG9yX2xvZ2lucxgG'
    'IAMoCVIRbGlzdGVkQWN0b3JMb2dpbnMSKgoRbGlzdGVkX2JvdF9sb2dpbnMYByADKAlSD2xpc3'
    'RlZEJvdExvZ2lucxIyChVwb2xsX2ludGVydmFsX3NlY29uZHMYCCABKAVSE3BvbGxJbnRlcnZh'
    'bFNlY29uZHMSMQoVbWF4X2FkbWl0dGVkX3Blcl9ob3VyGAkgASgFUhJtYXhBZG1pdHRlZFBlck'
    'hvdXI=');

@$core.Deprecated('Use getWatchRequestDescriptor instead')
const GetWatchRequest$json = {
  '1': 'GetWatchRequest',
  '2': [
    {'1': 'watch_id', '3': 1, '4': 1, '5': 9, '10': 'watchId'},
  ],
};

/// Descriptor for `GetWatchRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getWatchRequestDescriptor = $convert.base64Decode(
    'Cg9HZXRXYXRjaFJlcXVlc3QSGQoId2F0Y2hfaWQYASABKAlSB3dhdGNoSWQ=');

@$core.Deprecated('Use listWatchesRequestDescriptor instead')
const ListWatchesRequest$json = {
  '1': 'ListWatchesRequest',
};

/// Descriptor for `ListWatchesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listWatchesRequestDescriptor =
    $convert.base64Decode('ChJMaXN0V2F0Y2hlc1JlcXVlc3Q=');

@$core.Deprecated('Use listWatchesResponseDescriptor instead')
const ListWatchesResponse$json = {
  '1': 'ListWatchesResponse',
  '2': [
    {
      '1': 'watches',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.Watch',
      '10': 'watches'
    },
    {
      '1': 'auto_mode_available',
      '3': 2,
      '4': 1,
      '5': 8,
      '10': 'autoModeAvailable'
    },
    {'1': 'quiet_active', '3': 3, '4': 1, '5': 8, '10': 'quietActive'},
  ],
};

/// Descriptor for `ListWatchesResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listWatchesResponseDescriptor = $convert.base64Decode(
    'ChNMaXN0V2F0Y2hlc1Jlc3BvbnNlEioKB3dhdGNoZXMYASADKAsyEC50dXJpbmcudjEuV2F0Y2'
    'hSB3dhdGNoZXMSLgoTYXV0b19tb2RlX2F2YWlsYWJsZRgCIAEoCFIRYXV0b01vZGVBdmFpbGFi'
    'bGUSIQoMcXVpZXRfYWN0aXZlGAMgASgIUgtxdWlldEFjdGl2ZQ==');

@$core.Deprecated('Use setWatchEnabledRequestDescriptor instead')
const SetWatchEnabledRequest$json = {
  '1': 'SetWatchEnabledRequest',
  '2': [
    {'1': 'watch_id', '3': 1, '4': 1, '5': 9, '10': 'watchId'},
    {'1': 'enabled', '3': 2, '4': 1, '5': 8, '10': 'enabled'},
  ],
};

/// Descriptor for `SetWatchEnabledRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setWatchEnabledRequestDescriptor =
    $convert.base64Decode(
        'ChZTZXRXYXRjaEVuYWJsZWRSZXF1ZXN0EhkKCHdhdGNoX2lkGAEgASgJUgd3YXRjaElkEhgKB2'
        'VuYWJsZWQYAiABKAhSB2VuYWJsZWQ=');

@$core.Deprecated('Use setWatchModeRequestDescriptor instead')
const SetWatchModeRequest$json = {
  '1': 'SetWatchModeRequest',
  '2': [
    {'1': 'watch_id', '3': 1, '4': 1, '5': 9, '10': 'watchId'},
    {
      '1': 'mode',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.WatchMode',
      '10': 'mode'
    },
    {
      '1': 'auto_acknowledged',
      '3': 3,
      '4': 1,
      '5': 8,
      '10': 'autoAcknowledged'
    },
  ],
};

/// Descriptor for `SetWatchModeRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setWatchModeRequestDescriptor = $convert.base64Decode(
    'ChNTZXRXYXRjaE1vZGVSZXF1ZXN0EhkKCHdhdGNoX2lkGAEgASgJUgd3YXRjaElkEigKBG1vZG'
    'UYAiABKA4yFC50dXJpbmcudjEuV2F0Y2hNb2RlUgRtb2RlEisKEWF1dG9fYWNrbm93bGVkZ2Vk'
    'GAMgASgIUhBhdXRvQWNrbm93bGVkZ2Vk');

@$core.Deprecated('Use resumeWatchRequestDescriptor instead')
const ResumeWatchRequest$json = {
  '1': 'ResumeWatchRequest',
  '2': [
    {'1': 'watch_id', '3': 1, '4': 1, '5': 9, '10': 'watchId'},
  ],
};

/// Descriptor for `ResumeWatchRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List resumeWatchRequestDescriptor =
    $convert.base64Decode(
        'ChJSZXN1bWVXYXRjaFJlcXVlc3QSGQoId2F0Y2hfaWQYASABKAlSB3dhdGNoSWQ=');

@$core.Deprecated('Use deleteWatchRequestDescriptor instead')
const DeleteWatchRequest$json = {
  '1': 'DeleteWatchRequest',
  '2': [
    {'1': 'watch_id', '3': 1, '4': 1, '5': 9, '10': 'watchId'},
  ],
};

/// Descriptor for `DeleteWatchRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteWatchRequestDescriptor =
    $convert.base64Decode(
        'ChJEZWxldGVXYXRjaFJlcXVlc3QSGQoId2F0Y2hfaWQYASABKAlSB3dhdGNoSWQ=');

@$core.Deprecated('Use deleteWatchResponseDescriptor instead')
const DeleteWatchResponse$json = {
  '1': 'DeleteWatchResponse',
};

/// Descriptor for `DeleteWatchResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteWatchResponseDescriptor =
    $convert.base64Decode('ChNEZWxldGVXYXRjaFJlc3BvbnNl');

@$core.Deprecated('Use listWatchProposalsRequestDescriptor instead')
const ListWatchProposalsRequest$json = {
  '1': 'ListWatchProposalsRequest',
  '2': [
    {'1': 'watch_id', '3': 1, '4': 1, '5': 9, '10': 'watchId'},
  ],
};

/// Descriptor for `ListWatchProposalsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listWatchProposalsRequestDescriptor =
    $convert.base64Decode(
        'ChlMaXN0V2F0Y2hQcm9wb3NhbHNSZXF1ZXN0EhkKCHdhdGNoX2lkGAEgASgJUgd3YXRjaElk');

@$core.Deprecated('Use listWatchProposalsResponseDescriptor instead')
const ListWatchProposalsResponse$json = {
  '1': 'ListWatchProposalsResponse',
  '2': [
    {
      '1': 'proposals',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.WatchProposal',
      '10': 'proposals'
    },
  ],
};

/// Descriptor for `ListWatchProposalsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listWatchProposalsResponseDescriptor =
    $convert.base64Decode(
        'ChpMaXN0V2F0Y2hQcm9wb3NhbHNSZXNwb25zZRI2Cglwcm9wb3NhbHMYASADKAsyGC50dXJpbm'
        'cudjEuV2F0Y2hQcm9wb3NhbFIJcHJvcG9zYWxz');

@$core.Deprecated('Use getWatchProposalRequestDescriptor instead')
const GetWatchProposalRequest$json = {
  '1': 'GetWatchProposalRequest',
  '2': [
    {'1': 'thread_id', '3': 1, '4': 1, '5': 9, '10': 'threadId'},
  ],
};

/// Descriptor for `GetWatchProposalRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getWatchProposalRequestDescriptor =
    $convert.base64Decode(
        'ChdHZXRXYXRjaFByb3Bvc2FsUmVxdWVzdBIbCgl0aHJlYWRfaWQYASABKAlSCHRocmVhZElk');

@$core.Deprecated('Use acceptWatchProposalRequestDescriptor instead')
const AcceptWatchProposalRequest$json = {
  '1': 'AcceptWatchProposalRequest',
  '2': [
    {'1': 'thread_id', '3': 1, '4': 1, '5': 9, '10': 'threadId'},
    {'1': 'excerpt_revision', '3': 2, '4': 1, '5': 9, '10': 'excerptRevision'},
    {'1': 'automation_id', '3': 3, '4': 1, '5': 9, '10': 'automationId'},
  ],
};

/// Descriptor for `AcceptWatchProposalRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List acceptWatchProposalRequestDescriptor =
    $convert.base64Decode(
        'ChpBY2NlcHRXYXRjaFByb3Bvc2FsUmVxdWVzdBIbCgl0aHJlYWRfaWQYASABKAlSCHRocmVhZE'
        'lkEikKEGV4Y2VycHRfcmV2aXNpb24YAiABKAlSD2V4Y2VycHRSZXZpc2lvbhIjCg1hdXRvbWF0'
        'aW9uX2lkGAMgASgJUgxhdXRvbWF0aW9uSWQ=');

@$core.Deprecated('Use acceptWatchProposalResponseDescriptor instead')
const AcceptWatchProposalResponse$json = {
  '1': 'AcceptWatchProposalResponse',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'run_id', '3': 2, '4': 1, '5': 9, '10': 'runId'},
    {'1': 'job_id', '3': 3, '4': 1, '5': 9, '10': 'jobId'},
  ],
};

/// Descriptor for `AcceptWatchProposalResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List acceptWatchProposalResponseDescriptor =
    $convert.base64Decode(
        'ChtBY2NlcHRXYXRjaFByb3Bvc2FsUmVzcG9uc2USHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2'
        'lvbklkEhUKBnJ1bl9pZBgCIAEoCVIFcnVuSWQSFQoGam9iX2lkGAMgASgJUgVqb2JJZA==');

@$core.Deprecated('Use dismissWatchProposalRequestDescriptor instead')
const DismissWatchProposalRequest$json = {
  '1': 'DismissWatchProposalRequest',
  '2': [
    {'1': 'thread_id', '3': 1, '4': 1, '5': 9, '10': 'threadId'},
  ],
};

/// Descriptor for `DismissWatchProposalRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List dismissWatchProposalRequestDescriptor =
    $convert.base64Decode(
        'ChtEaXNtaXNzV2F0Y2hQcm9wb3NhbFJlcXVlc3QSGwoJdGhyZWFkX2lkGAEgASgJUgh0aHJlYW'
        'RJZA==');

@$core.Deprecated('Use dismissWatchProposalResponseDescriptor instead')
const DismissWatchProposalResponse$json = {
  '1': 'DismissWatchProposalResponse',
};

/// Descriptor for `DismissWatchProposalResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List dismissWatchProposalResponseDescriptor =
    $convert.base64Decode('ChxEaXNtaXNzV2F0Y2hQcm9wb3NhbFJlc3BvbnNl');

@$core.Deprecated('Use listWatchThreadsRequestDescriptor instead')
const ListWatchThreadsRequest$json = {
  '1': 'ListWatchThreadsRequest',
  '2': [
    {'1': 'watch_id', '3': 1, '4': 1, '5': 9, '10': 'watchId'},
  ],
};

/// Descriptor for `ListWatchThreadsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listWatchThreadsRequestDescriptor =
    $convert.base64Decode(
        'ChdMaXN0V2F0Y2hUaHJlYWRzUmVxdWVzdBIZCgh3YXRjaF9pZBgBIAEoCVIHd2F0Y2hJZA==');

@$core.Deprecated('Use listWatchThreadsResponseDescriptor instead')
const ListWatchThreadsResponse$json = {
  '1': 'ListWatchThreadsResponse',
  '2': [
    {
      '1': 'threads',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.WatchThread',
      '10': 'threads'
    },
  ],
};

/// Descriptor for `ListWatchThreadsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listWatchThreadsResponseDescriptor =
    $convert.base64Decode(
        'ChhMaXN0V2F0Y2hUaHJlYWRzUmVzcG9uc2USMAoHdGhyZWFkcxgBIAMoCzIWLnR1cmluZy52MS'
        '5XYXRjaFRocmVhZFIHdGhyZWFkcw==');

@$core.Deprecated('Use rewatchThreadRequestDescriptor instead')
const RewatchThreadRequest$json = {
  '1': 'RewatchThreadRequest',
  '2': [
    {'1': 'thread_id', '3': 1, '4': 1, '5': 9, '10': 'threadId'},
  ],
};

/// Descriptor for `RewatchThreadRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rewatchThreadRequestDescriptor =
    $convert.base64Decode(
        'ChRSZXdhdGNoVGhyZWFkUmVxdWVzdBIbCgl0aHJlYWRfaWQYASABKAlSCHRocmVhZElk');

@$core.Deprecated('Use detachWatchThreadSessionRequestDescriptor instead')
const DetachWatchThreadSessionRequest$json = {
  '1': 'DetachWatchThreadSessionRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
  ],
};

/// Descriptor for `DetachWatchThreadSessionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List detachWatchThreadSessionRequestDescriptor =
    $convert.base64Decode(
        'Ch9EZXRhY2hXYXRjaFRocmVhZFNlc3Npb25SZXF1ZXN0Eh0KCnNlc3Npb25faWQYASABKAlSCX'
        'Nlc3Npb25JZA==');

@$core.Deprecated('Use detachWatchThreadSessionResponseDescriptor instead')
const DetachWatchThreadSessionResponse$json = {
  '1': 'DetachWatchThreadSessionResponse',
};

/// Descriptor for `DetachWatchThreadSessionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List detachWatchThreadSessionResponseDescriptor =
    $convert.base64Decode('CiBEZXRhY2hXYXRjaFRocmVhZFNlc3Npb25SZXNwb25zZQ==');
