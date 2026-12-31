// This is a generated file - do not edit.
//
// Generated from turing/v1/settings.proto.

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

@$core.Deprecated('Use serverSettingsGroupDescriptor instead')
const ServerSettingsGroup$json = {
  '1': 'ServerSettingsGroup',
  '2': [
    {'1': 'SERVER_SETTINGS_GROUP_UNSPECIFIED', '2': 0},
    {'1': 'SERVER_SETTINGS_GROUP_DELEGATION', '2': 1},
    {'1': 'SERVER_SETTINGS_GROUP_APPROVALS', '2': 2},
    {'1': 'SERVER_SETTINGS_GROUP_STREAMING', '2': 3},
    {'1': 'SERVER_SETTINGS_GROUP_QUEUE', '2': 4},
  ],
};

/// Descriptor for `ServerSettingsGroup`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List serverSettingsGroupDescriptor = $convert.base64Decode(
    'ChNTZXJ2ZXJTZXR0aW5nc0dyb3VwEiUKIVNFUlZFUl9TRVRUSU5HU19HUk9VUF9VTlNQRUNJRk'
    'lFRBAAEiQKIFNFUlZFUl9TRVRUSU5HU19HUk9VUF9ERUxFR0FUSU9OEAESIwofU0VSVkVSX1NF'
    'VFRJTkdTX0dST1VQX0FQUFJPVkFMUxACEiMKH1NFUlZFUl9TRVRUSU5HU19HUk9VUF9TVFJFQU'
    '1JTkcQAxIfChtTRVJWRVJfU0VUVElOR1NfR1JPVVBfUVVFVUUQBA==');

@$core.Deprecated('Use delegationServerSettingsDescriptor instead')
const DelegationServerSettings$json = {
  '1': 'DelegationServerSettings',
  '2': [
    {
      '1': 'agent_team_enabled',
      '3': 1,
      '4': 1,
      '5': 8,
      '10': 'agentTeamEnabled'
    },
    {
      '1': 'max_delegations_per_run',
      '3': 2,
      '4': 1,
      '5': 5,
      '10': 'maxDelegationsPerRun'
    },
    {
      '1': 'delegation_result_max_bytes',
      '3': 3,
      '4': 1,
      '5': 5,
      '10': 'delegationResultMaxBytes'
    },
    {'1': 'revision', '3': 4, '4': 1, '5': 3, '10': 'revision'},
    {'1': 'unavailable', '3': 5, '4': 1, '5': 8, '10': 'unavailable'},
  ],
};

/// Descriptor for `DelegationServerSettings`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List delegationServerSettingsDescriptor = $convert.base64Decode(
    'ChhEZWxlZ2F0aW9uU2VydmVyU2V0dGluZ3MSLAoSYWdlbnRfdGVhbV9lbmFibGVkGAEgASgIUh'
    'BhZ2VudFRlYW1FbmFibGVkEjUKF21heF9kZWxlZ2F0aW9uc19wZXJfcnVuGAIgASgFUhRtYXhE'
    'ZWxlZ2F0aW9uc1BlclJ1bhI9ChtkZWxlZ2F0aW9uX3Jlc3VsdF9tYXhfYnl0ZXMYAyABKAVSGG'
    'RlbGVnYXRpb25SZXN1bHRNYXhCeXRlcxIaCghyZXZpc2lvbhgEIAEoA1IIcmV2aXNpb24SIAoL'
    'dW5hdmFpbGFibGUYBSABKAhSC3VuYXZhaWxhYmxl');

@$core.Deprecated('Use approvalsServerSettingsDescriptor instead')
const ApprovalsServerSettings$json = {
  '1': 'ApprovalsServerSettings',
  '2': [
    {
      '1': 'approval_timeout_ms',
      '3': 1,
      '4': 1,
      '5': 5,
      '10': 'approvalTimeoutMs'
    },
    {'1': 'revision', '3': 2, '4': 1, '5': 3, '10': 'revision'},
    {'1': 'unavailable', '3': 3, '4': 1, '5': 8, '10': 'unavailable'},
  ],
};

/// Descriptor for `ApprovalsServerSettings`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List approvalsServerSettingsDescriptor = $convert.base64Decode(
    'ChdBcHByb3ZhbHNTZXJ2ZXJTZXR0aW5ncxIuChNhcHByb3ZhbF90aW1lb3V0X21zGAEgASgFUh'
    'FhcHByb3ZhbFRpbWVvdXRNcxIaCghyZXZpc2lvbhgCIAEoA1IIcmV2aXNpb24SIAoLdW5hdmFp'
    'bGFibGUYAyABKAhSC3VuYXZhaWxhYmxl');

@$core.Deprecated('Use streamingServerSettingsDescriptor instead')
const StreamingServerSettings$json = {
  '1': 'StreamingServerSettings',
  '2': [
    {
      '1': 'delta_flush_interval_ms',
      '3': 1,
      '4': 1,
      '5': 5,
      '10': 'deltaFlushIntervalMs'
    },
    {
      '1': 'delta_flush_max_bytes',
      '3': 2,
      '4': 1,
      '5': 5,
      '10': 'deltaFlushMaxBytes'
    },
    {'1': 'revision', '3': 3, '4': 1, '5': 3, '10': 'revision'},
    {'1': 'unavailable', '3': 4, '4': 1, '5': 8, '10': 'unavailable'},
  ],
};

/// Descriptor for `StreamingServerSettings`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List streamingServerSettingsDescriptor = $convert.base64Decode(
    'ChdTdHJlYW1pbmdTZXJ2ZXJTZXR0aW5ncxI1ChdkZWx0YV9mbHVzaF9pbnRlcnZhbF9tcxgBIA'
    'EoBVIUZGVsdGFGbHVzaEludGVydmFsTXMSMQoVZGVsdGFfZmx1c2hfbWF4X2J5dGVzGAIgASgF'
    'UhJkZWx0YUZsdXNoTWF4Qnl0ZXMSGgoIcmV2aXNpb24YAyABKANSCHJldmlzaW9uEiAKC3VuYX'
    'ZhaWxhYmxlGAQgASgIUgt1bmF2YWlsYWJsZQ==');

@$core.Deprecated('Use queueServerSettingsDescriptor instead')
const QueueServerSettings$json = {
  '1': 'QueueServerSettings',
  '2': [
    {'1': 'queue_max_wait_ms', '3': 1, '4': 1, '5': 3, '10': 'queueMaxWaitMs'},
    {
      '1': 'queue_no_worker_timeout_ms',
      '3': 2,
      '4': 1,
      '5': 3,
      '10': 'queueNoWorkerTimeoutMs'
    },
    {
      '1': 'queue_timeout_policy',
      '3': 3,
      '4': 1,
      '5': 9,
      '10': 'queueTimeoutPolicy'
    },
    {'1': 'job_max_attempts', '3': 4, '4': 1, '5': 5, '10': 'jobMaxAttempts'},
    {'1': 'revision', '3': 5, '4': 1, '5': 3, '10': 'revision'},
    {'1': 'unavailable', '3': 6, '4': 1, '5': 8, '10': 'unavailable'},
  ],
};

/// Descriptor for `QueueServerSettings`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List queueServerSettingsDescriptor = $convert.base64Decode(
    'ChNRdWV1ZVNlcnZlclNldHRpbmdzEikKEXF1ZXVlX21heF93YWl0X21zGAEgASgDUg5xdWV1ZU'
    '1heFdhaXRNcxI6ChpxdWV1ZV9ub193b3JrZXJfdGltZW91dF9tcxgCIAEoA1IWcXVldWVOb1dv'
    'cmtlclRpbWVvdXRNcxIwChRxdWV1ZV90aW1lb3V0X3BvbGljeRgDIAEoCVIScXVldWVUaW1lb3'
    'V0UG9saWN5EigKEGpvYl9tYXhfYXR0ZW1wdHMYBCABKAVSDmpvYk1heEF0dGVtcHRzEhoKCHJl'
    'dmlzaW9uGAUgASgDUghyZXZpc2lvbhIgCgt1bmF2YWlsYWJsZRgGIAEoCFILdW5hdmFpbGFibG'
    'U=');

@$core.Deprecated('Use serverSettingsSnapshotDescriptor instead')
const ServerSettingsSnapshot$json = {
  '1': 'ServerSettingsSnapshot',
  '2': [
    {
      '1': 'delegation',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.DelegationServerSettings',
      '10': 'delegation'
    },
    {
      '1': 'approvals',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.ApprovalsServerSettings',
      '10': 'approvals'
    },
    {
      '1': 'streaming',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.StreamingServerSettings',
      '10': 'streaming'
    },
    {
      '1': 'queue',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.QueueServerSettings',
      '10': 'queue'
    },
    {
      '1': 'host_owned_categories',
      '3': 5,
      '4': 3,
      '5': 9,
      '10': 'hostOwnedCategories'
    },
    {
      '1': 'job_reaper_enabled',
      '3': 6,
      '4': 1,
      '5': 8,
      '10': 'jobReaperEnabled'
    },
  ],
};

/// Descriptor for `ServerSettingsSnapshot`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List serverSettingsSnapshotDescriptor = $convert.base64Decode(
    'ChZTZXJ2ZXJTZXR0aW5nc1NuYXBzaG90EkMKCmRlbGVnYXRpb24YASABKAsyIy50dXJpbmcudj'
    'EuRGVsZWdhdGlvblNlcnZlclNldHRpbmdzUgpkZWxlZ2F0aW9uEkAKCWFwcHJvdmFscxgCIAEo'
    'CzIiLnR1cmluZy52MS5BcHByb3ZhbHNTZXJ2ZXJTZXR0aW5nc1IJYXBwcm92YWxzEkAKCXN0cm'
    'VhbWluZxgDIAEoCzIiLnR1cmluZy52MS5TdHJlYW1pbmdTZXJ2ZXJTZXR0aW5nc1IJc3RyZWFt'
    'aW5nEjQKBXF1ZXVlGAQgASgLMh4udHVyaW5nLnYxLlF1ZXVlU2VydmVyU2V0dGluZ3NSBXF1ZX'
    'VlEjIKFWhvc3Rfb3duZWRfY2F0ZWdvcmllcxgFIAMoCVITaG9zdE93bmVkQ2F0ZWdvcmllcxIs'
    'ChJqb2JfcmVhcGVyX2VuYWJsZWQYBiABKAhSEGpvYlJlYXBlckVuYWJsZWQ=');

@$core.Deprecated('Use getServerSettingsRequestDescriptor instead')
const GetServerSettingsRequest$json = {
  '1': 'GetServerSettingsRequest',
};

/// Descriptor for `GetServerSettingsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getServerSettingsRequestDescriptor =
    $convert.base64Decode('ChhHZXRTZXJ2ZXJTZXR0aW5nc1JlcXVlc3Q=');

@$core.Deprecated('Use updateServerSettingsGroupRequestDescriptor instead')
const UpdateServerSettingsGroupRequest$json = {
  '1': 'UpdateServerSettingsGroupRequest',
  '2': [
    {
      '1': 'group',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ServerSettingsGroup',
      '10': 'group'
    },
    {
      '1': 'expected_revision',
      '3': 2,
      '4': 1,
      '5': 3,
      '10': 'expectedRevision'
    },
    {
      '1': 'dependency_revisions',
      '3': 3,
      '4': 3,
      '5': 11,
      '6':
          '.turing.v1.UpdateServerSettingsGroupRequest.DependencyRevisionsEntry',
      '10': 'dependencyRevisions'
    },
    {
      '1': 'delegation',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.DelegationServerSettings',
      '9': 0,
      '10': 'delegation'
    },
    {
      '1': 'approvals',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.ApprovalsServerSettings',
      '9': 0,
      '10': 'approvals'
    },
    {
      '1': 'streaming',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.StreamingServerSettings',
      '9': 0,
      '10': 'streaming'
    },
    {
      '1': 'queue',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.QueueServerSettings',
      '9': 0,
      '10': 'queue'
    },
  ],
  '3': [UpdateServerSettingsGroupRequest_DependencyRevisionsEntry$json],
  '8': [
    {'1': 'settings'},
  ],
};

@$core.Deprecated('Use updateServerSettingsGroupRequestDescriptor instead')
const UpdateServerSettingsGroupRequest_DependencyRevisionsEntry$json = {
  '1': 'DependencyRevisionsEntry',
  '2': [
    {'1': 'key', '3': 1, '4': 1, '5': 9, '10': 'key'},
    {'1': 'value', '3': 2, '4': 1, '5': 3, '10': 'value'},
  ],
  '7': {'7': true},
};

/// Descriptor for `UpdateServerSettingsGroupRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateServerSettingsGroupRequestDescriptor = $convert.base64Decode(
    'CiBVcGRhdGVTZXJ2ZXJTZXR0aW5nc0dyb3VwUmVxdWVzdBI0CgVncm91cBgBIAEoDjIeLnR1cm'
    'luZy52MS5TZXJ2ZXJTZXR0aW5nc0dyb3VwUgVncm91cBIrChFleHBlY3RlZF9yZXZpc2lvbhgC'
    'IAEoA1IQZXhwZWN0ZWRSZXZpc2lvbhJ3ChRkZXBlbmRlbmN5X3JldmlzaW9ucxgDIAMoCzJELn'
    'R1cmluZy52MS5VcGRhdGVTZXJ2ZXJTZXR0aW5nc0dyb3VwUmVxdWVzdC5EZXBlbmRlbmN5UmV2'
    'aXNpb25zRW50cnlSE2RlcGVuZGVuY3lSZXZpc2lvbnMSRQoKZGVsZWdhdGlvbhgEIAEoCzIjLn'
    'R1cmluZy52MS5EZWxlZ2F0aW9uU2VydmVyU2V0dGluZ3NIAFIKZGVsZWdhdGlvbhJCCglhcHBy'
    'b3ZhbHMYBSABKAsyIi50dXJpbmcudjEuQXBwcm92YWxzU2VydmVyU2V0dGluZ3NIAFIJYXBwcm'
    '92YWxzEkIKCXN0cmVhbWluZxgGIAEoCzIiLnR1cmluZy52MS5TdHJlYW1pbmdTZXJ2ZXJTZXR0'
    'aW5nc0gAUglzdHJlYW1pbmcSNgoFcXVldWUYByABKAsyHi50dXJpbmcudjEuUXVldWVTZXJ2ZX'
    'JTZXR0aW5nc0gAUgVxdWV1ZRpGChhEZXBlbmRlbmN5UmV2aXNpb25zRW50cnkSEAoDa2V5GAEg'
    'ASgJUgNrZXkSFAoFdmFsdWUYAiABKANSBXZhbHVlOgI4AUIKCghzZXR0aW5ncw==');

@$core.Deprecated('Use updateServerSettingsGroupResponseDescriptor instead')
const UpdateServerSettingsGroupResponse$json = {
  '1': 'UpdateServerSettingsGroupResponse',
  '2': [
    {
      '1': 'snapshot',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.ServerSettingsSnapshot',
      '10': 'snapshot'
    },
    {'1': 'stale', '3': 2, '4': 1, '5': 8, '10': 'stale'},
    {'1': 'changed', '3': 3, '4': 1, '5': 8, '10': 'changed'},
    {'1': 'applied_live', '3': 4, '4': 1, '5': 8, '10': 'appliedLive'},
    {'1': 'apply_message', '3': 5, '4': 1, '5': 9, '10': 'applyMessage'},
  ],
};

/// Descriptor for `UpdateServerSettingsGroupResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateServerSettingsGroupResponseDescriptor =
    $convert.base64Decode(
        'CiFVcGRhdGVTZXJ2ZXJTZXR0aW5nc0dyb3VwUmVzcG9uc2USPQoIc25hcHNob3QYASABKAsyIS'
        '50dXJpbmcudjEuU2VydmVyU2V0dGluZ3NTbmFwc2hvdFIIc25hcHNob3QSFAoFc3RhbGUYAiAB'
        'KAhSBXN0YWxlEhgKB2NoYW5nZWQYAyABKAhSB2NoYW5nZWQSIQoMYXBwbGllZF9saXZlGAQgAS'
        'gIUgthcHBsaWVkTGl2ZRIjCg1hcHBseV9tZXNzYWdlGAUgASgJUgxhcHBseU1lc3NhZ2U=');
