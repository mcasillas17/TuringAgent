// This is a generated file - do not edit.
//
// Generated from turing/v1/runtime.proto.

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

@$core.Deprecated('Use failureOriginDescriptor instead')
const FailureOrigin$json = {
  '1': 'FailureOrigin',
  '2': [
    {'1': 'FAILURE_ORIGIN_UNSPECIFIED', '2': 0},
    {'1': 'FAILURE_ORIGIN_UNKNOWN', '2': 1},
    {'1': 'FAILURE_ORIGIN_CONTEXT_ASSEMBLY', '2': 2},
    {'1': 'FAILURE_ORIGIN_EXTERNAL_PROVIDER', '2': 3},
    {'1': 'FAILURE_ORIGIN_PROVIDER_CONFIGURATION', '2': 4},
    {'1': 'FAILURE_ORIGIN_PROVIDER_PROTOCOL', '2': 5},
    {'1': 'FAILURE_ORIGIN_PROVIDER_TRANSPORT', '2': 6},
    {'1': 'FAILURE_ORIGIN_PROVIDER_OUTPUT_GUARD', '2': 7},
    {'1': 'FAILURE_ORIGIN_TOOL_INFRASTRUCTURE', '2': 8},
    {'1': 'FAILURE_ORIGIN_TOOL_EXECUTION', '2': 9},
    {'1': 'FAILURE_ORIGIN_TOOL_GUARD', '2': 10},
    {'1': 'FAILURE_ORIGIN_TOOL_POLICY', '2': 11},
    {'1': 'FAILURE_ORIGIN_APPROVAL_TRANSPORT', '2': 12},
    {'1': 'FAILURE_ORIGIN_APPROVAL_EXPIRY', '2': 13},
    {'1': 'FAILURE_ORIGIN_AUTOMATION_POLICY', '2': 14},
    {'1': 'FAILURE_ORIGIN_WORKER_RUNTIME', '2': 15},
    {'1': 'FAILURE_ORIGIN_DISPATCH', '2': 16},
    {'1': 'FAILURE_ORIGIN_RECOVERY', '2': 17},
    {'1': 'FAILURE_ORIGIN_ORCHESTRATOR_INTERNAL', '2': 18},
    {'1': 'FAILURE_ORIGIN_CLIENT_LIFECYCLE', '2': 19},
  ],
};

/// Descriptor for `FailureOrigin`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List failureOriginDescriptor = $convert.base64Decode(
    'Cg1GYWlsdXJlT3JpZ2luEh4KGkZBSUxVUkVfT1JJR0lOX1VOU1BFQ0lGSUVEEAASGgoWRkFJTF'
    'VSRV9PUklHSU5fVU5LTk9XThABEiMKH0ZBSUxVUkVfT1JJR0lOX0NPTlRFWFRfQVNTRU1CTFkQ'
    'AhIkCiBGQUlMVVJFX09SSUdJTl9FWFRFUk5BTF9QUk9WSURFUhADEikKJUZBSUxVUkVfT1JJR0'
    'lOX1BST1ZJREVSX0NPTkZJR1VSQVRJT04QBBIkCiBGQUlMVVJFX09SSUdJTl9QUk9WSURFUl9Q'
    'Uk9UT0NPTBAFEiUKIUZBSUxVUkVfT1JJR0lOX1BST1ZJREVSX1RSQU5TUE9SVBAGEigKJEZBSU'
    'xVUkVfT1JJR0lOX1BST1ZJREVSX09VVFBVVF9HVUFSRBAHEiYKIkZBSUxVUkVfT1JJR0lOX1RP'
    'T0xfSU5GUkFTVFJVQ1RVUkUQCBIhCh1GQUlMVVJFX09SSUdJTl9UT09MX0VYRUNVVElPThAJEh'
    '0KGUZBSUxVUkVfT1JJR0lOX1RPT0xfR1VBUkQQChIeChpGQUlMVVJFX09SSUdJTl9UT09MX1BP'
    'TElDWRALEiUKIUZBSUxVUkVfT1JJR0lOX0FQUFJPVkFMX1RSQU5TUE9SVBAMEiIKHkZBSUxVUk'
    'VfT1JJR0lOX0FQUFJPVkFMX0VYUElSWRANEiQKIEZBSUxVUkVfT1JJR0lOX0FVVE9NQVRJT05f'
    'UE9MSUNZEA4SIQodRkFJTFVSRV9PUklHSU5fV09SS0VSX1JVTlRJTUUQDxIbChdGQUlMVVJFX0'
    '9SSUdJTl9ESVNQQVRDSBAQEhsKF0ZBSUxVUkVfT1JJR0lOX1JFQ09WRVJZEBESKAokRkFJTFVS'
    'RV9PUklHSU5fT1JDSEVTVFJBVE9SX0lOVEVSTkFMEBISIwofRkFJTFVSRV9PUklHSU5fQ0xJRU'
    '5UX0xJRkVDWUNMRRAT');

@$core.Deprecated('Use automaticRetryClassDescriptor instead')
const AutomaticRetryClass$json = {
  '1': 'AutomaticRetryClass',
  '2': [
    {'1': 'AUTOMATIC_RETRY_CLASS_UNSPECIFIED', '2': 0},
    {'1': 'AUTOMATIC_RETRY_CLASS_UNKNOWN', '2': 1},
    {'1': 'AUTOMATIC_RETRY_CLASS_NEVER', '2': 2},
    {'1': 'AUTOMATIC_RETRY_CLASS_SAME_RUN_TRANSIENT', '2': 3},
  ],
};

/// Descriptor for `AutomaticRetryClass`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List automaticRetryClassDescriptor = $convert.base64Decode(
    'ChNBdXRvbWF0aWNSZXRyeUNsYXNzEiUKIUFVVE9NQVRJQ19SRVRSWV9DTEFTU19VTlNQRUNJRk'
    'lFRBAAEiEKHUFVVE9NQVRJQ19SRVRSWV9DTEFTU19VTktOT1dOEAESHwobQVVUT01BVElDX1JF'
    'VFJZX0NMQVNTX05FVkVSEAISLAooQVVUT01BVElDX1JFVFJZX0NMQVNTX1NBTUVfUlVOX1RSQU'
    '5TSUVOVBAD');

@$core.Deprecated('Use toolDiscoveryStatusDescriptor instead')
const ToolDiscoveryStatus$json = {
  '1': 'ToolDiscoveryStatus',
  '2': [
    {'1': 'TOOL_DISCOVERY_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'TOOL_DISCOVERY_STATUS_COMPLETE', '2': 1},
    {'1': 'TOOL_DISCOVERY_STATUS_FAILED', '2': 2},
  ],
};

/// Descriptor for `ToolDiscoveryStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List toolDiscoveryStatusDescriptor = $convert.base64Decode(
    'ChNUb29sRGlzY292ZXJ5U3RhdHVzEiUKIVRPT0xfRElTQ09WRVJZX1NUQVRVU19VTlNQRUNJRk'
    'lFRBAAEiIKHlRPT0xfRElTQ09WRVJZX1NUQVRVU19DT01QTEVURRABEiAKHFRPT0xfRElTQ09W'
    'RVJZX1NUQVRVU19GQUlMRUQQAg==');

@$core.Deprecated('Use agentJobDescriptor instead')
const AgentJob$json = {
  '1': 'AgentJob',
  '2': [
    {'1': 'job_id', '3': 1, '4': 1, '5': 9, '10': 'jobId'},
    {'1': 'run_id', '3': 2, '4': 1, '5': 9, '10': 'runId'},
    {'1': 'session_id', '3': 3, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'user_message_id', '3': 4, '4': 1, '5': 9, '10': 'userMessageId'},
    {
      '1': 'assistant_message_id',
      '3': 5,
      '4': 1,
      '5': 9,
      '10': 'assistantMessageId'
    },
    {
      '1': 'agent_id',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AgentId',
      '10': 'agentId'
    },
    {'1': 'trace_id', '3': 7, '4': 1, '5': 9, '10': 'traceId'},
    {
      '1': 'model_provider',
      '3': 8,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ModelProvider',
      '10': 'modelProvider'
    },
    {'1': 'model', '3': 9, '4': 1, '5': 9, '10': 'model'},
    {'1': 'user_text', '3': 10, '4': 1, '5': 9, '10': 'userText'},
    {'1': 'requested_tools', '3': 11, '4': 3, '5': 9, '10': 'requestedTools'},
    {'1': 'attempt', '3': 12, '4': 1, '5': 5, '10': 'attempt'},
    {
      '1': 'skills',
      '3': 13,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.SkillSnapshot',
      '10': 'skills'
    },
    {
      '1': 'external_agent',
      '3': 14,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.ExternalAgentTarget',
      '10': 'externalAgent'
    },
    {
      '1': 'required_context_tokens',
      '3': 15,
      '4': 1,
      '5': 5,
      '10': 'requiredContextTokens'
    },
    {
      '1': 'minimum_worker_max_concurrent_runs',
      '3': 16,
      '4': 1,
      '5': 5,
      '10': 'minimumWorkerMaxConcurrentRuns'
    },
    {
      '1': 'egress_decision',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RunEgressDecision',
      '10': 'egressDecision'
    },
    {'1': 'selected_tools', '3': 18, '4': 3, '5': 9, '10': 'selectedTools'},
    {
      '1': 'expected_state_version',
      '3': 19,
      '4': 1,
      '5': 3,
      '10': 'expectedStateVersion'
    },
    {
      '1': 'assignment_attempt_id',
      '3': 20,
      '4': 1,
      '5': 9,
      '10': 'assignmentAttemptId'
    },
    {
      '1': 'pinned_persona',
      '3': 21,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.PinnedPersonaSnapshot',
      '10': 'pinnedPersona'
    },
    {
      '1': 'pinned_profile',
      '3': 22,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.PinnedProfileSnapshot',
      '10': 'pinnedProfile'
    },
    {
      '1': 'memory_snapshot_fingerprint',
      '3': 23,
      '4': 1,
      '5': 9,
      '10': 'memorySnapshotFingerprint'
    },
    {
      '1': 'agent_profile',
      '3': 24,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.AgentProfileSnapshot',
      '10': 'agentProfile'
    },
    {
      '1': 'enforce_selected_tools',
      '3': 25,
      '4': 1,
      '5': 8,
      '10': 'enforceSelectedTools'
    },
    {
      '1': 'skip_automatic_recall',
      '3': 26,
      '4': 1,
      '5': 8,
      '10': 'skipAutomaticRecall'
    },
    {
      '1': 'memory_policy',
      '3': 27,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RunMemoryPolicy',
      '10': 'memoryPolicy'
    },
    {
      '1': 'allow_external_agent_recall',
      '3': 28,
      '4': 1,
      '5': 8,
      '10': 'allowExternalAgentRecall'
    },
    {
      '1': 'attachments',
      '3': 29,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.JobAttachment',
      '10': 'attachments'
    },
    {
      '1': 'frozen_capabilities',
      '3': 30,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.ProviderCapabilityRecord',
      '10': 'frozenCapabilities'
    },
    {
      '1': 'reasoning_effort',
      '3': 31,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ReasoningEffort',
      '10': 'reasoningEffort'
    },
    {'1': 'local_engine_id', '3': 32, '4': 1, '5': 9, '10': 'localEngineId'},
    {
      '1': 'agent_harness',
      '3': 33,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.AgentHarnessTarget',
      '10': 'agentHarness'
    },
  ],
};

/// Descriptor for `AgentJob`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List agentJobDescriptor = $convert.base64Decode(
    'CghBZ2VudEpvYhIVCgZqb2JfaWQYASABKAlSBWpvYklkEhUKBnJ1bl9pZBgCIAEoCVIFcnVuSW'
    'QSHQoKc2Vzc2lvbl9pZBgDIAEoCVIJc2Vzc2lvbklkEiYKD3VzZXJfbWVzc2FnZV9pZBgEIAEo'
    'CVINdXNlck1lc3NhZ2VJZBIwChRhc3Npc3RhbnRfbWVzc2FnZV9pZBgFIAEoCVISYXNzaXN0YW'
    '50TWVzc2FnZUlkEi0KCGFnZW50X2lkGAYgASgOMhIudHVyaW5nLnYxLkFnZW50SWRSB2FnZW50'
    'SWQSGQoIdHJhY2VfaWQYByABKAlSB3RyYWNlSWQSPwoObW9kZWxfcHJvdmlkZXIYCCABKA4yGC'
    '50dXJpbmcudjEuTW9kZWxQcm92aWRlclINbW9kZWxQcm92aWRlchIUCgVtb2RlbBgJIAEoCVIF'
    'bW9kZWwSGwoJdXNlcl90ZXh0GAogASgJUgh1c2VyVGV4dBInCg9yZXF1ZXN0ZWRfdG9vbHMYCy'
    'ADKAlSDnJlcXVlc3RlZFRvb2xzEhgKB2F0dGVtcHQYDCABKAVSB2F0dGVtcHQSMAoGc2tpbGxz'
    'GA0gAygLMhgudHVyaW5nLnYxLlNraWxsU25hcHNob3RSBnNraWxscxJFCg5leHRlcm5hbF9hZ2'
    'VudBgOIAEoCzIeLnR1cmluZy52MS5FeHRlcm5hbEFnZW50VGFyZ2V0Ug1leHRlcm5hbEFnZW50'
    'EjYKF3JlcXVpcmVkX2NvbnRleHRfdG9rZW5zGA8gASgFUhVyZXF1aXJlZENvbnRleHRUb2tlbn'
    'MSSgoibWluaW11bV93b3JrZXJfbWF4X2NvbmN1cnJlbnRfcnVucxgQIAEoBVIebWluaW11bVdv'
    'cmtlck1heENvbmN1cnJlbnRSdW5zEkUKD2VncmVzc19kZWNpc2lvbhgRIAEoCzIcLnR1cmluZy'
    '52MS5SdW5FZ3Jlc3NEZWNpc2lvblIOZWdyZXNzRGVjaXNpb24SJQoOc2VsZWN0ZWRfdG9vbHMY'
    'EiADKAlSDXNlbGVjdGVkVG9vbHMSNAoWZXhwZWN0ZWRfc3RhdGVfdmVyc2lvbhgTIAEoA1IUZX'
    'hwZWN0ZWRTdGF0ZVZlcnNpb24SMgoVYXNzaWdubWVudF9hdHRlbXB0X2lkGBQgASgJUhNhc3Np'
    'Z25tZW50QXR0ZW1wdElkEkcKDnBpbm5lZF9wZXJzb25hGBUgASgLMiAudHVyaW5nLnYxLlBpbm'
    '5lZFBlcnNvbmFTbmFwc2hvdFINcGlubmVkUGVyc29uYRJHCg5waW5uZWRfcHJvZmlsZRgWIAEo'
    'CzIgLnR1cmluZy52MS5QaW5uZWRQcm9maWxlU25hcHNob3RSDXBpbm5lZFByb2ZpbGUSPgobbW'
    'Vtb3J5X3NuYXBzaG90X2ZpbmdlcnByaW50GBcgASgJUhltZW1vcnlTbmFwc2hvdEZpbmdlcnBy'
    'aW50EkQKDWFnZW50X3Byb2ZpbGUYGCABKAsyHy50dXJpbmcudjEuQWdlbnRQcm9maWxlU25hcH'
    'Nob3RSDGFnZW50UHJvZmlsZRI0ChZlbmZvcmNlX3NlbGVjdGVkX3Rvb2xzGBkgASgIUhRlbmZv'
    'cmNlU2VsZWN0ZWRUb29scxIyChVza2lwX2F1dG9tYXRpY19yZWNhbGwYGiABKAhSE3NraXBBdX'
    'RvbWF0aWNSZWNhbGwSPwoNbWVtb3J5X3BvbGljeRgbIAEoCzIaLnR1cmluZy52MS5SdW5NZW1v'
    'cnlQb2xpY3lSDG1lbW9yeVBvbGljeRI9ChthbGxvd19leHRlcm5hbF9hZ2VudF9yZWNhbGwYHC'
    'ABKAhSGGFsbG93RXh0ZXJuYWxBZ2VudFJlY2FsbBI6CgthdHRhY2htZW50cxgdIAMoCzIYLnR1'
    'cmluZy52MS5Kb2JBdHRhY2htZW50UgthdHRhY2htZW50cxJUChNmcm96ZW5fY2FwYWJpbGl0aW'
    'VzGB4gASgLMiMudHVyaW5nLnYxLlByb3ZpZGVyQ2FwYWJpbGl0eVJlY29yZFISZnJvemVuQ2Fw'
    'YWJpbGl0aWVzEkUKEHJlYXNvbmluZ19lZmZvcnQYHyABKA4yGi50dXJpbmcudjEuUmVhc29uaW'
    '5nRWZmb3J0Ug9yZWFzb25pbmdFZmZvcnQSJgoPbG9jYWxfZW5naW5lX2lkGCAgASgJUg1sb2Nh'
    'bEVuZ2luZUlkEkIKDWFnZW50X2hhcm5lc3MYISABKAsyHS50dXJpbmcudjEuQWdlbnRIYXJuZX'
    'NzVGFyZ2V0UgxhZ2VudEhhcm5lc3M=');

@$core.Deprecated('Use agentHarnessTargetDescriptor instead')
const AgentHarnessTarget$json = {
  '1': 'AgentHarnessTarget',
  '2': [
    {'1': 'harness_id', '3': 1, '4': 1, '5': 9, '10': 'harnessId'},
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {
      '1': 'vendor',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AgentHarnessVendor',
      '10': 'vendor'
    },
    {
      '1': 'transport',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AgentHarnessTransport',
      '10': 'transport'
    },
    {'1': 'profile_id', '3': 5, '4': 1, '5': 9, '10': 'profileId'},
    {'1': 'model_override', '3': 6, '4': 1, '5': 9, '10': 'modelOverride'},
    {
      '1': 'governance_mode',
      '3': 7,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AgentHarnessGovernanceMode',
      '10': 'governanceMode'
    },
    {
      '1': 'turing_mcp_bridge_enabled',
      '3': 8,
      '4': 1,
      '5': 8,
      '10': 'turingMcpBridgeEnabled'
    },
    {
      '1': 'ephemeral_session_mode',
      '3': 9,
      '4': 1,
      '5': 8,
      '10': 'ephemeralSessionMode'
    },
  ],
};

/// Descriptor for `AgentHarnessTarget`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List agentHarnessTargetDescriptor = $convert.base64Decode(
    'ChJBZ2VudEhhcm5lc3NUYXJnZXQSHQoKaGFybmVzc19pZBgBIAEoCVIJaGFybmVzc0lkEiEKDG'
    'Rpc3BsYXlfbmFtZRgCIAEoCVILZGlzcGxheU5hbWUSNQoGdmVuZG9yGAMgASgOMh0udHVyaW5n'
    'LnYxLkFnZW50SGFybmVzc1ZlbmRvclIGdmVuZG9yEj4KCXRyYW5zcG9ydBgEIAEoDjIgLnR1cm'
    'luZy52MS5BZ2VudEhhcm5lc3NUcmFuc3BvcnRSCXRyYW5zcG9ydBIdCgpwcm9maWxlX2lkGAUg'
    'ASgJUglwcm9maWxlSWQSJQoObW9kZWxfb3ZlcnJpZGUYBiABKAlSDW1vZGVsT3ZlcnJpZGUSTg'
    'oPZ292ZXJuYW5jZV9tb2RlGAcgASgOMiUudHVyaW5nLnYxLkFnZW50SGFybmVzc0dvdmVybmFu'
    'Y2VNb2RlUg5nb3Zlcm5hbmNlTW9kZRI5Chl0dXJpbmdfbWNwX2JyaWRnZV9lbmFibGVkGAggAS'
    'gIUhZ0dXJpbmdNY3BCcmlkZ2VFbmFibGVkEjQKFmVwaGVtZXJhbF9zZXNzaW9uX21vZGUYCSAB'
    'KAhSFGVwaGVtZXJhbFNlc3Npb25Nb2Rl');

@$core.Deprecated('Use jobAttachmentDescriptor instead')
const JobAttachment$json = {
  '1': 'JobAttachment',
  '2': [
    {'1': 'attachment_id', '3': 1, '4': 1, '5': 9, '10': 'attachmentId'},
    {'1': 'kind', '3': 2, '4': 1, '5': 9, '10': 'kind'},
    {'1': 'mime_type', '3': 3, '4': 1, '5': 9, '10': 'mimeType'},
    {'1': 'display_name', '3': 4, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'size_bytes', '3': 5, '4': 1, '5': 3, '10': 'sizeBytes'},
    {'1': 'sha256', '3': 6, '4': 1, '5': 9, '10': 'sha256'},
    {'1': 'width', '3': 7, '4': 1, '5': 5, '10': 'width'},
    {'1': 'height', '3': 8, '4': 1, '5': 5, '10': 'height'},
    {'1': 'transcript', '3': 9, '4': 1, '5': 9, '10': 'transcript'},
    {
      '1': 'metadata_stripped',
      '3': 10,
      '4': 1,
      '5': 8,
      '10': 'metadataStripped'
    },
    {
      '1': 'transcript_sha256',
      '3': 11,
      '4': 1,
      '5': 9,
      '10': 'transcriptSha256'
    },
  ],
};

/// Descriptor for `JobAttachment`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List jobAttachmentDescriptor = $convert.base64Decode(
    'Cg1Kb2JBdHRhY2htZW50EiMKDWF0dGFjaG1lbnRfaWQYASABKAlSDGF0dGFjaG1lbnRJZBISCg'
    'RraW5kGAIgASgJUgRraW5kEhsKCW1pbWVfdHlwZRgDIAEoCVIIbWltZVR5cGUSIQoMZGlzcGxh'
    'eV9uYW1lGAQgASgJUgtkaXNwbGF5TmFtZRIdCgpzaXplX2J5dGVzGAUgASgDUglzaXplQnl0ZX'
    'MSFgoGc2hhMjU2GAYgASgJUgZzaGEyNTYSFAoFd2lkdGgYByABKAVSBXdpZHRoEhYKBmhlaWdo'
    'dBgIIAEoBVIGaGVpZ2h0Eh4KCnRyYW5zY3JpcHQYCSABKAlSCnRyYW5zY3JpcHQSKwoRbWV0YW'
    'RhdGFfc3RyaXBwZWQYCiABKAhSEG1ldGFkYXRhU3RyaXBwZWQSKwoRdHJhbnNjcmlwdF9zaGEy'
    'NTYYCyABKAlSEHRyYW5zY3JpcHRTaGEyNTY=');

@$core.Deprecated('Use runMemoryPolicyDescriptor instead')
const RunMemoryPolicy$json = {
  '1': 'RunMemoryPolicy',
  '2': [
    {'1': 'persona_enabled', '3': 1, '4': 1, '5': 8, '10': 'personaEnabled'},
    {'1': 'profile_enabled', '3': 2, '4': 1, '5': 8, '10': 'profileEnabled'},
    {'1': 'belief_enabled', '3': 3, '4': 1, '5': 8, '10': 'beliefEnabled'},
    {'1': 'recall_enabled', '3': 4, '4': 1, '5': 8, '10': 'recallEnabled'},
    {
      '1': 'external_recall_enabled',
      '3': 5,
      '4': 1,
      '5': 8,
      '10': 'externalRecallEnabled'
    },
    {
      '1': 'external_delegation_enabled',
      '3': 6,
      '4': 1,
      '5': 8,
      '10': 'externalDelegationEnabled'
    },
  ],
};

/// Descriptor for `RunMemoryPolicy`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runMemoryPolicyDescriptor = $convert.base64Decode(
    'Cg9SdW5NZW1vcnlQb2xpY3kSJwoPcGVyc29uYV9lbmFibGVkGAEgASgIUg5wZXJzb25hRW5hYm'
    'xlZBInCg9wcm9maWxlX2VuYWJsZWQYAiABKAhSDnByb2ZpbGVFbmFibGVkEiUKDmJlbGllZl9l'
    'bmFibGVkGAMgASgIUg1iZWxpZWZFbmFibGVkEiUKDnJlY2FsbF9lbmFibGVkGAQgASgIUg1yZW'
    'NhbGxFbmFibGVkEjYKF2V4dGVybmFsX3JlY2FsbF9lbmFibGVkGAUgASgIUhVleHRlcm5hbFJl'
    'Y2FsbEVuYWJsZWQSPgobZXh0ZXJuYWxfZGVsZWdhdGlvbl9lbmFibGVkGAYgASgIUhlleHRlcm'
    '5hbERlbGVnYXRpb25FbmFibGVk');

@$core.Deprecated('Use agentProfileSnapshotDescriptor instead')
const AgentProfileSnapshot$json = {
  '1': 'AgentProfileSnapshot',
  '2': [
    {'1': 'profile_id', '3': 1, '4': 1, '5': 9, '10': 'profileId'},
    {'1': 'revision', '3': 2, '4': 1, '5': 9, '10': 'revision'},
    {'1': 'display_name', '3': 3, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'emoji', '3': 4, '4': 1, '5': 9, '10': 'emoji'},
    {'1': 'instructions', '3': 5, '4': 1, '5': 9, '10': 'instructions'},
    {'1': 'max_tool_calls', '3': 6, '4': 1, '5': 5, '10': 'maxToolCalls'},
    {
      '1': 'max_tool_iterations',
      '3': 7,
      '4': 1,
      '5': 5,
      '10': 'maxToolIterations'
    },
  ],
};

/// Descriptor for `AgentProfileSnapshot`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List agentProfileSnapshotDescriptor = $convert.base64Decode(
    'ChRBZ2VudFByb2ZpbGVTbmFwc2hvdBIdCgpwcm9maWxlX2lkGAEgASgJUglwcm9maWxlSWQSGg'
    'oIcmV2aXNpb24YAiABKAlSCHJldmlzaW9uEiEKDGRpc3BsYXlfbmFtZRgDIAEoCVILZGlzcGxh'
    'eU5hbWUSFAoFZW1vamkYBCABKAlSBWVtb2ppEiIKDGluc3RydWN0aW9ucxgFIAEoCVIMaW5zdH'
    'J1Y3Rpb25zEiQKDm1heF90b29sX2NhbGxzGAYgASgFUgxtYXhUb29sQ2FsbHMSLgoTbWF4X3Rv'
    'b2xfaXRlcmF0aW9ucxgHIAEoBVIRbWF4VG9vbEl0ZXJhdGlvbnM=');

@$core.Deprecated('Use pinnedPersonaSnapshotDescriptor instead')
const PinnedPersonaSnapshot$json = {
  '1': 'PinnedPersonaSnapshot',
  '2': [
    {'1': 'persona_id', '3': 1, '4': 1, '5': 9, '10': 'personaId'},
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'body', '3': 3, '4': 1, '5': 9, '10': 'body'},
    {'1': 'content_hash', '3': 4, '4': 1, '5': 9, '10': 'contentHash'},
    {'1': 'withheld', '3': 5, '4': 1, '5': 8, '10': 'withheld'},
    {
      '1': 'sensitivity',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemorySensitivity',
      '10': 'sensitivity'
    },
    {
      '1': 'sensitivity_override',
      '3': 7,
      '4': 1,
      '5': 8,
      '10': 'sensitivityOverride'
    },
  ],
};

/// Descriptor for `PinnedPersonaSnapshot`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List pinnedPersonaSnapshotDescriptor = $convert.base64Decode(
    'ChVQaW5uZWRQZXJzb25hU25hcHNob3QSHQoKcGVyc29uYV9pZBgBIAEoCVIJcGVyc29uYUlkEi'
    'EKDGRpc3BsYXlfbmFtZRgCIAEoCVILZGlzcGxheU5hbWUSEgoEYm9keRgDIAEoCVIEYm9keRIh'
    'Cgxjb250ZW50X2hhc2gYBCABKAlSC2NvbnRlbnRIYXNoEhoKCHdpdGhoZWxkGAUgASgIUgh3aX'
    'RoaGVsZBI+CgtzZW5zaXRpdml0eRgGIAEoDjIcLnR1cmluZy52MS5NZW1vcnlTZW5zaXRpdml0'
    'eVILc2Vuc2l0aXZpdHkSMQoUc2Vuc2l0aXZpdHlfb3ZlcnJpZGUYByABKAhSE3NlbnNpdGl2aX'
    'R5T3ZlcnJpZGU=');

@$core.Deprecated('Use pinnedProfileSnapshotDescriptor instead')
const PinnedProfileSnapshot$json = {
  '1': 'PinnedProfileSnapshot',
  '2': [
    {'1': 'profile_id', '3': 1, '4': 1, '5': 9, '10': 'profileId'},
    {'1': 'body', '3': 2, '4': 1, '5': 9, '10': 'body'},
    {'1': 'content_hash', '3': 3, '4': 1, '5': 9, '10': 'contentHash'},
    {'1': 'withheld', '3': 4, '4': 1, '5': 8, '10': 'withheld'},
    {
      '1': 'sensitivity',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemorySensitivity',
      '10': 'sensitivity'
    },
    {
      '1': 'sensitivity_override',
      '3': 6,
      '4': 1,
      '5': 8,
      '10': 'sensitivityOverride'
    },
  ],
};

/// Descriptor for `PinnedProfileSnapshot`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List pinnedProfileSnapshotDescriptor = $convert.base64Decode(
    'ChVQaW5uZWRQcm9maWxlU25hcHNob3QSHQoKcHJvZmlsZV9pZBgBIAEoCVIJcHJvZmlsZUlkEh'
    'IKBGJvZHkYAiABKAlSBGJvZHkSIQoMY29udGVudF9oYXNoGAMgASgJUgtjb250ZW50SGFzaBIa'
    'Cgh3aXRoaGVsZBgEIAEoCFIId2l0aGhlbGQSPgoLc2Vuc2l0aXZpdHkYBSABKA4yHC50dXJpbm'
    'cudjEuTWVtb3J5U2Vuc2l0aXZpdHlSC3NlbnNpdGl2aXR5EjEKFHNlbnNpdGl2aXR5X292ZXJy'
    'aWRlGAYgASgIUhNzZW5zaXRpdml0eU92ZXJyaWRl');

@$core.Deprecated('Use externalAgentTargetDescriptor instead')
const ExternalAgentTarget$json = {
  '1': 'ExternalAgentTarget',
  '2': [
    {'1': 'display_name', '3': 1, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'base_url', '3': 2, '4': 1, '5': 9, '10': 'baseUrl'},
    {'1': 'credential_ref', '3': 3, '4': 1, '5': 9, '10': 'credentialRef'},
    {'1': 'agent_id', '3': 4, '4': 1, '5': 9, '10': 'agentId'},
    {
      '1': 'provider',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ExternalAgentProvider',
      '10': 'provider'
    },
    {
      '1': 'wire_protocol',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ExternalAgentWireProtocol',
      '10': 'wireProtocol'
    },
    {
      '1': 'context_window_tokens',
      '3': 7,
      '4': 1,
      '5': 5,
      '10': 'contextWindowTokens'
    },
    {'1': 'max_output_tokens', '3': 8, '4': 1, '5': 5, '10': 'maxOutputTokens'},
    {'1': 'supports_vision', '3': 9, '4': 1, '5': 8, '10': 'supportsVision'},
    {
      '1': 'capabilities',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.ProviderCapabilityRecord',
      '10': 'capabilities'
    },
  ],
};

/// Descriptor for `ExternalAgentTarget`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List externalAgentTargetDescriptor = $convert.base64Decode(
    'ChNFeHRlcm5hbEFnZW50VGFyZ2V0EiEKDGRpc3BsYXlfbmFtZRgBIAEoCVILZGlzcGxheU5hbW'
    'USGQoIYmFzZV91cmwYAiABKAlSB2Jhc2VVcmwSJQoOY3JlZGVudGlhbF9yZWYYAyABKAlSDWNy'
    'ZWRlbnRpYWxSZWYSGQoIYWdlbnRfaWQYBCABKAlSB2FnZW50SWQSPAoIcHJvdmlkZXIYBSABKA'
    '4yIC50dXJpbmcudjEuRXh0ZXJuYWxBZ2VudFByb3ZpZGVyUghwcm92aWRlchJJCg13aXJlX3By'
    'b3RvY29sGAYgASgOMiQudHVyaW5nLnYxLkV4dGVybmFsQWdlbnRXaXJlUHJvdG9jb2xSDHdpcm'
    'VQcm90b2NvbBIyChVjb250ZXh0X3dpbmRvd190b2tlbnMYByABKAVSE2NvbnRleHRXaW5kb3dU'
    'b2tlbnMSKgoRbWF4X291dHB1dF90b2tlbnMYCCABKAVSD21heE91dHB1dFRva2VucxInCg9zdX'
    'Bwb3J0c192aXNpb24YCSABKAhSDnN1cHBvcnRzVmlzaW9uEkcKDGNhcGFiaWxpdGllcxgKIAEo'
    'CzIjLnR1cmluZy52MS5Qcm92aWRlckNhcGFiaWxpdHlSZWNvcmRSDGNhcGFiaWxpdGllcw==');

@$core.Deprecated('Use skillSnapshotDescriptor instead')
const SkillSnapshot$json = {
  '1': 'SkillSnapshot',
  '2': [
    {'1': 'name', '3': 1, '4': 1, '5': 9, '10': 'name'},
    {'1': 'instructions', '3': 2, '4': 1, '5': 9, '10': 'instructions'},
    {'1': 'skill_id', '3': 3, '4': 1, '5': 9, '10': 'skillId'},
    {'1': 'description', '3': 4, '4': 1, '5': 9, '10': 'description'},
    {'1': 'category', '3': 5, '4': 1, '5': 9, '10': 'category'},
    {
      '1': 'references',
      '3': 6,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.SkillSnapshot.ReferencesEntry',
      '10': 'references'
    },
    {'1': 'withheld', '3': 7, '4': 1, '5': 8, '10': 'withheld'},
    {
      '1': 'missing_capabilities',
      '3': 8,
      '4': 3,
      '5': 9,
      '10': 'missingCapabilities'
    },
  ],
  '3': [SkillSnapshot_ReferencesEntry$json],
};

@$core.Deprecated('Use skillSnapshotDescriptor instead')
const SkillSnapshot_ReferencesEntry$json = {
  '1': 'ReferencesEntry',
  '2': [
    {'1': 'key', '3': 1, '4': 1, '5': 9, '10': 'key'},
    {'1': 'value', '3': 2, '4': 1, '5': 9, '10': 'value'},
  ],
  '7': {'7': true},
};

/// Descriptor for `SkillSnapshot`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List skillSnapshotDescriptor = $convert.base64Decode(
    'Cg1Ta2lsbFNuYXBzaG90EhIKBG5hbWUYASABKAlSBG5hbWUSIgoMaW5zdHJ1Y3Rpb25zGAIgAS'
    'gJUgxpbnN0cnVjdGlvbnMSGQoIc2tpbGxfaWQYAyABKAlSB3NraWxsSWQSIAoLZGVzY3JpcHRp'
    'b24YBCABKAlSC2Rlc2NyaXB0aW9uEhoKCGNhdGVnb3J5GAUgASgJUghjYXRlZ29yeRJICgpyZW'
    'ZlcmVuY2VzGAYgAygLMigudHVyaW5nLnYxLlNraWxsU25hcHNob3QuUmVmZXJlbmNlc0VudHJ5'
    'UgpyZWZlcmVuY2VzEhoKCHdpdGhoZWxkGAcgASgIUgh3aXRoaGVsZBIxChRtaXNzaW5nX2NhcG'
    'FiaWxpdGllcxgIIAMoCVITbWlzc2luZ0NhcGFiaWxpdGllcxo9Cg9SZWZlcmVuY2VzRW50cnkS'
    'EAoDa2V5GAEgASgJUgNrZXkSFAoFdmFsdWUYAiABKAlSBXZhbHVlOgI4AQ==');

@$core.Deprecated('Use discoveredToolDescriptor instead')
const DiscoveredTool$json = {
  '1': 'DiscoveredTool',
  '2': [
    {'1': 'server_name', '3': 1, '4': 1, '5': 9, '10': 'serverName'},
    {'1': 'tool_name', '3': 2, '4': 1, '5': 9, '10': 'toolName'},
    {
      '1': 'schema',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Struct',
      '10': 'schema'
    },
  ],
};

/// Descriptor for `DiscoveredTool`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List discoveredToolDescriptor = $convert.base64Decode(
    'Cg5EaXNjb3ZlcmVkVG9vbBIfCgtzZXJ2ZXJfbmFtZRgBIAEoCVIKc2VydmVyTmFtZRIbCgl0b2'
    '9sX25hbWUYAiABKAlSCHRvb2xOYW1lEi8KBnNjaGVtYRgDIAEoCzIXLmdvb2dsZS5wcm90b2J1'
    'Zi5TdHJ1Y3RSBnNjaGVtYQ==');

@$core.Deprecated('Use workerCapabilitiesDescriptor instead')
const WorkerCapabilities$json = {
  '1': 'WorkerCapabilities',
  '2': [
    {
      '1': 'models',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.ModelCapability',
      '10': 'models'
    },
    {
      '1': 'agent_ids',
      '3': 2,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.AgentId',
      '10': 'agentIds'
    },
    {
      '1': 'tools',
      '3': 3,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.DiscoveredTool',
      '10': 'tools'
    },
    {
      '1': 'max_concurrent_runs',
      '3': 4,
      '4': 1,
      '5': 5,
      '10': 'maxConcurrentRuns'
    },
    {
      '1': 'supports_external_agents',
      '3': 5,
      '4': 1,
      '5': 8,
      '10': 'supportsExternalAgents'
    },
    {
      '1': 'external_agent_credential_refs',
      '3': 6,
      '4': 3,
      '5': 9,
      '10': 'externalAgentCredentialRefs'
    },
    {
      '1': 'remote_egress_decision_version',
      '3': 7,
      '4': 1,
      '5': 5,
      '10': 'remoteEgressDecisionVersion'
    },
    {
      '1': 'team_protocol_version',
      '3': 8,
      '4': 1,
      '5': 5,
      '10': 'teamProtocolVersion'
    },
    {
      '1': 'max_tool_calls_per_run',
      '3': 9,
      '4': 1,
      '5': 5,
      '10': 'maxToolCallsPerRun'
    },
    {
      '1': 'max_tool_iterations',
      '3': 10,
      '4': 1,
      '5': 5,
      '10': 'maxToolIterations'
    },
    {
      '1': 'supports_attachments',
      '3': 11,
      '4': 1,
      '5': 8,
      '10': 'supportsAttachments'
    },
    {
      '1': 'default_local_engine_id',
      '3': 12,
      '4': 1,
      '5': 9,
      '10': 'defaultLocalEngineId'
    },
    {
      '1': 'advertised_harness_profiles',
      '3': 13,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.AdvertisedHarnessProfile',
      '10': 'advertisedHarnessProfiles'
    },
    {
      '1': 'supports_agent_harnesses',
      '3': 14,
      '4': 1,
      '5': 8,
      '10': 'supportsAgentHarnesses'
    },
  ],
};

/// Descriptor for `WorkerCapabilities`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List workerCapabilitiesDescriptor = $convert.base64Decode(
    'ChJXb3JrZXJDYXBhYmlsaXRpZXMSMgoGbW9kZWxzGAEgAygLMhoudHVyaW5nLnYxLk1vZGVsQ2'
    'FwYWJpbGl0eVIGbW9kZWxzEi8KCWFnZW50X2lkcxgCIAMoDjISLnR1cmluZy52MS5BZ2VudElk'
    'UghhZ2VudElkcxIvCgV0b29scxgDIAMoCzIZLnR1cmluZy52MS5EaXNjb3ZlcmVkVG9vbFIFdG'
    '9vbHMSLgoTbWF4X2NvbmN1cnJlbnRfcnVucxgEIAEoBVIRbWF4Q29uY3VycmVudFJ1bnMSOAoY'
    'c3VwcG9ydHNfZXh0ZXJuYWxfYWdlbnRzGAUgASgIUhZzdXBwb3J0c0V4dGVybmFsQWdlbnRzEk'
    'MKHmV4dGVybmFsX2FnZW50X2NyZWRlbnRpYWxfcmVmcxgGIAMoCVIbZXh0ZXJuYWxBZ2VudENy'
    'ZWRlbnRpYWxSZWZzEkMKHnJlbW90ZV9lZ3Jlc3NfZGVjaXNpb25fdmVyc2lvbhgHIAEoBVIbcm'
    'Vtb3RlRWdyZXNzRGVjaXNpb25WZXJzaW9uEjIKFXRlYW1fcHJvdG9jb2xfdmVyc2lvbhgIIAEo'
    'BVITdGVhbVByb3RvY29sVmVyc2lvbhIyChZtYXhfdG9vbF9jYWxsc19wZXJfcnVuGAkgASgFUh'
    'JtYXhUb29sQ2FsbHNQZXJSdW4SLgoTbWF4X3Rvb2xfaXRlcmF0aW9ucxgKIAEoBVIRbWF4VG9v'
    'bEl0ZXJhdGlvbnMSMQoUc3VwcG9ydHNfYXR0YWNobWVudHMYCyABKAhSE3N1cHBvcnRzQXR0YW'
    'NobWVudHMSNQoXZGVmYXVsdF9sb2NhbF9lbmdpbmVfaWQYDCABKAlSFGRlZmF1bHRMb2NhbEVu'
    'Z2luZUlkEmMKG2FkdmVydGlzZWRfaGFybmVzc19wcm9maWxlcxgNIAMoCzIjLnR1cmluZy52MS'
    '5BZHZlcnRpc2VkSGFybmVzc1Byb2ZpbGVSGWFkdmVydGlzZWRIYXJuZXNzUHJvZmlsZXMSOAoY'
    'c3VwcG9ydHNfYWdlbnRfaGFybmVzc2VzGA4gASgIUhZzdXBwb3J0c0FnZW50SGFybmVzc2Vz');

@$core.Deprecated('Use runtimeWorkerReadyDescriptor instead')
const RuntimeWorkerReady$json = {
  '1': 'RuntimeWorkerReady',
  '2': [
    {'1': 'worker_id', '3': 1, '4': 1, '5': 9, '10': 'workerId'},
    {
      '1': 'agent_id',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AgentId',
      '10': 'agentId'
    },
    {
      '1': 'max_concurrent_runs',
      '3': 3,
      '4': 1,
      '5': 5,
      '10': 'maxConcurrentRuns'
    },
    {
      '1': 'tools',
      '3': 4,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.DiscoveredTool',
      '10': 'tools'
    },
    {
      '1': 'tool_discovery_status',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ToolDiscoveryStatus',
      '10': 'toolDiscoveryStatus'
    },
    {'1': 'registration_id', '3': 6, '4': 1, '5': 9, '10': 'registrationId'},
    {
      '1': 'capabilities',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.WorkerCapabilities',
      '10': 'capabilities'
    },
  ],
};

/// Descriptor for `RuntimeWorkerReady`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runtimeWorkerReadyDescriptor = $convert.base64Decode(
    'ChJSdW50aW1lV29ya2VyUmVhZHkSGwoJd29ya2VyX2lkGAEgASgJUgh3b3JrZXJJZBItCghhZ2'
    'VudF9pZBgCIAEoDjISLnR1cmluZy52MS5BZ2VudElkUgdhZ2VudElkEi4KE21heF9jb25jdXJy'
    'ZW50X3J1bnMYAyABKAVSEW1heENvbmN1cnJlbnRSdW5zEi8KBXRvb2xzGAQgAygLMhkudHVyaW'
    '5nLnYxLkRpc2NvdmVyZWRUb29sUgV0b29scxJSChV0b29sX2Rpc2NvdmVyeV9zdGF0dXMYBSAB'
    'KA4yHi50dXJpbmcudjEuVG9vbERpc2NvdmVyeVN0YXR1c1ITdG9vbERpc2NvdmVyeVN0YXR1cx'
    'InCg9yZWdpc3RyYXRpb25faWQYBiABKAlSDnJlZ2lzdHJhdGlvbklkEkEKDGNhcGFiaWxpdGll'
    'cxgHIAEoCzIdLnR1cmluZy52MS5Xb3JrZXJDYXBhYmlsaXRpZXNSDGNhcGFiaWxpdGllcw==');

@$core.Deprecated('Use runtimeWorkerCapabilitiesUpdatedDescriptor instead')
const RuntimeWorkerCapabilitiesUpdated$json = {
  '1': 'RuntimeWorkerCapabilitiesUpdated',
  '2': [
    {'1': 'worker_id', '3': 1, '4': 1, '5': 9, '10': 'workerId'},
    {'1': 'registration_id', '3': 2, '4': 1, '5': 9, '10': 'registrationId'},
    {
      '1': 'capabilities',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.WorkerCapabilities',
      '10': 'capabilities'
    },
  ],
};

/// Descriptor for `RuntimeWorkerCapabilitiesUpdated`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runtimeWorkerCapabilitiesUpdatedDescriptor =
    $convert.base64Decode(
        'CiBSdW50aW1lV29ya2VyQ2FwYWJpbGl0aWVzVXBkYXRlZBIbCgl3b3JrZXJfaWQYASABKAlSCH'
        'dvcmtlcklkEicKD3JlZ2lzdHJhdGlvbl9pZBgCIAEoCVIOcmVnaXN0cmF0aW9uSWQSQQoMY2Fw'
        'YWJpbGl0aWVzGAMgASgLMh0udHVyaW5nLnYxLldvcmtlckNhcGFiaWxpdGllc1IMY2FwYWJpbG'
        'l0aWVz');

@$core.Deprecated('Use runtimeHeartbeatDescriptor instead')
const RuntimeHeartbeat$json = {
  '1': 'RuntimeHeartbeat',
  '2': [
    {'1': 'worker_id', '3': 1, '4': 1, '5': 9, '10': 'workerId'},
  ],
};

/// Descriptor for `RuntimeHeartbeat`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runtimeHeartbeatDescriptor = $convert.base64Decode(
    'ChBSdW50aW1lSGVhcnRiZWF0EhsKCXdvcmtlcl9pZBgBIAEoCVIId29ya2VySWQ=');

@$core.Deprecated('Use runTokenUsageDescriptor instead')
const RunTokenUsage$json = {
  '1': 'RunTokenUsage',
  '2': [
    {
      '1': 'input_tokens',
      '3': 1,
      '4': 1,
      '5': 3,
      '9': 0,
      '10': 'inputTokens',
      '17': true
    },
    {
      '1': 'output_tokens',
      '3': 2,
      '4': 1,
      '5': 3,
      '9': 1,
      '10': 'outputTokens',
      '17': true
    },
    {
      '1': 'cache_read_tokens',
      '3': 3,
      '4': 1,
      '5': 3,
      '9': 2,
      '10': 'cacheReadTokens',
      '17': true
    },
    {
      '1': 'cache_creation_tokens',
      '3': 4,
      '4': 1,
      '5': 3,
      '9': 3,
      '10': 'cacheCreationTokens',
      '17': true
    },
  ],
  '8': [
    {'1': '_input_tokens'},
    {'1': '_output_tokens'},
    {'1': '_cache_read_tokens'},
    {'1': '_cache_creation_tokens'},
  ],
};

/// Descriptor for `RunTokenUsage`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runTokenUsageDescriptor = $convert.base64Decode(
    'Cg1SdW5Ub2tlblVzYWdlEiYKDGlucHV0X3Rva2VucxgBIAEoA0gAUgtpbnB1dFRva2Vuc4gBAR'
    'IoCg1vdXRwdXRfdG9rZW5zGAIgASgDSAFSDG91dHB1dFRva2Vuc4gBARIvChFjYWNoZV9yZWFk'
    'X3Rva2VucxgDIAEoA0gCUg9jYWNoZVJlYWRUb2tlbnOIAQESNwoVY2FjaGVfY3JlYXRpb25fdG'
    '9rZW5zGAQgASgDSANSE2NhY2hlQ3JlYXRpb25Ub2tlbnOIAQFCDwoNX2lucHV0X3Rva2Vuc0IQ'
    'Cg5fb3V0cHV0X3Rva2Vuc0IUChJfY2FjaGVfcmVhZF90b2tlbnNCGAoWX2NhY2hlX2NyZWF0aW'
    '9uX3Rva2Vucw==');

@$core.Deprecated('Use runProviderTimingDescriptor instead')
const RunProviderTiming$json = {
  '1': 'RunProviderTiming',
  '2': [
    {
      '1': 'provider_duration_ms',
      '3': 1,
      '4': 1,
      '5': 3,
      '9': 0,
      '10': 'providerDurationMs',
      '17': true
    },
    {
      '1': 'first_token_ms',
      '3': 2,
      '4': 1,
      '5': 3,
      '9': 1,
      '10': 'firstTokenMs',
      '17': true
    },
    {
      '1': 'model_turns',
      '3': 3,
      '4': 1,
      '5': 5,
      '9': 2,
      '10': 'modelTurns',
      '17': true
    },
  ],
  '8': [
    {'1': '_provider_duration_ms'},
    {'1': '_first_token_ms'},
    {'1': '_model_turns'},
  ],
};

/// Descriptor for `RunProviderTiming`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runProviderTimingDescriptor = $convert.base64Decode(
    'ChFSdW5Qcm92aWRlclRpbWluZxI1ChRwcm92aWRlcl9kdXJhdGlvbl9tcxgBIAEoA0gAUhJwcm'
    '92aWRlckR1cmF0aW9uTXOIAQESKQoOZmlyc3RfdG9rZW5fbXMYAiABKANIAVIMZmlyc3RUb2tl'
    'bk1ziAEBEiQKC21vZGVsX3R1cm5zGAMgASgFSAJSCm1vZGVsVHVybnOIAQFCFwoVX3Byb3ZpZG'
    'VyX2R1cmF0aW9uX21zQhEKD19maXJzdF90b2tlbl9tc0IOCgxfbW9kZWxfdHVybnM=');

@$core.Deprecated('Use runtimeRunCompletedDescriptor instead')
const RuntimeRunCompleted$json = {
  '1': 'RuntimeRunCompleted',
  '2': [
    {'1': 'run_id', '3': 1, '4': 1, '5': 9, '10': 'runId'},
    {
      '1': 'assistant_message_id',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'assistantMessageId'
    },
    {'1': 'content', '3': 3, '4': 1, '5': 9, '10': 'content'},
    {
      '1': 'usage',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Struct',
      '10': 'usage'
    },
    {
      '1': 'token_usage',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RunTokenUsage',
      '10': 'tokenUsage'
    },
    {
      '1': 'expected_state_version',
      '3': 6,
      '4': 1,
      '5': 3,
      '10': 'expectedStateVersion'
    },
    {
      '1': 'provider_timing',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RunProviderTiming',
      '10': 'providerTiming'
    },
  ],
};

/// Descriptor for `RuntimeRunCompleted`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runtimeRunCompletedDescriptor = $convert.base64Decode(
    'ChNSdW50aW1lUnVuQ29tcGxldGVkEhUKBnJ1bl9pZBgBIAEoCVIFcnVuSWQSMAoUYXNzaXN0YW'
    '50X21lc3NhZ2VfaWQYAiABKAlSEmFzc2lzdGFudE1lc3NhZ2VJZBIYCgdjb250ZW50GAMgASgJ'
    'Ugdjb250ZW50Ei0KBXVzYWdlGAQgASgLMhcuZ29vZ2xlLnByb3RvYnVmLlN0cnVjdFIFdXNhZ2'
    'USOQoLdG9rZW5fdXNhZ2UYBSABKAsyGC50dXJpbmcudjEuUnVuVG9rZW5Vc2FnZVIKdG9rZW5V'
    'c2FnZRI0ChZleHBlY3RlZF9zdGF0ZV92ZXJzaW9uGAYgASgDUhRleHBlY3RlZFN0YXRlVmVyc2'
    'lvbhJFCg9wcm92aWRlcl90aW1pbmcYByABKAsyHC50dXJpbmcudjEuUnVuUHJvdmlkZXJUaW1p'
    'bmdSDnByb3ZpZGVyVGltaW5n');

@$core.Deprecated('Use runtimeRunFailedDescriptor instead')
const RuntimeRunFailed$json = {
  '1': 'RuntimeRunFailed',
  '2': [
    {'1': 'run_id', '3': 1, '4': 1, '5': 9, '10': 'runId'},
    {'1': 'code', '3': 2, '4': 1, '5': 9, '10': 'code'},
    {'1': 'message', '3': 3, '4': 1, '5': 9, '10': 'message'},
    {'1': 'retryable', '3': 4, '4': 1, '5': 8, '10': 'retryable'},
    {
      '1': 'failure_origin',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.FailureOrigin',
      '10': 'failureOrigin'
    },
    {
      '1': 'automatic_retry_class',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AutomaticRetryClass',
      '10': 'automaticRetryClass'
    },
    {
      '1': 'expected_state_version',
      '3': 7,
      '4': 1,
      '5': 3,
      '10': 'expectedStateVersion'
    },
  ],
};

/// Descriptor for `RuntimeRunFailed`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runtimeRunFailedDescriptor = $convert.base64Decode(
    'ChBSdW50aW1lUnVuRmFpbGVkEhUKBnJ1bl9pZBgBIAEoCVIFcnVuSWQSEgoEY29kZRgCIAEoCV'
    'IEY29kZRIYCgdtZXNzYWdlGAMgASgJUgdtZXNzYWdlEhwKCXJldHJ5YWJsZRgEIAEoCFIJcmV0'
    'cnlhYmxlEj8KDmZhaWx1cmVfb3JpZ2luGAUgASgOMhgudHVyaW5nLnYxLkZhaWx1cmVPcmlnaW'
    '5SDWZhaWx1cmVPcmlnaW4SUgoVYXV0b21hdGljX3JldHJ5X2NsYXNzGAYgASgOMh4udHVyaW5n'
    'LnYxLkF1dG9tYXRpY1JldHJ5Q2xhc3NSE2F1dG9tYXRpY1JldHJ5Q2xhc3MSNAoWZXhwZWN0ZW'
    'Rfc3RhdGVfdmVyc2lvbhgHIAEoA1IUZXhwZWN0ZWRTdGF0ZVZlcnNpb24=');

@$core.Deprecated('Use runtimeCancelledAckDescriptor instead')
const RuntimeCancelledAck$json = {
  '1': 'RuntimeCancelledAck',
  '2': [
    {'1': 'run_id', '3': 1, '4': 1, '5': 9, '10': 'runId'},
    {
      '1': 'observed_state_version',
      '3': 2,
      '4': 1,
      '5': 3,
      '10': 'observedStateVersion'
    },
  ],
};

/// Descriptor for `RuntimeCancelledAck`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runtimeCancelledAckDescriptor = $convert.base64Decode(
    'ChNSdW50aW1lQ2FuY2VsbGVkQWNrEhUKBnJ1bl9pZBgBIAEoCVIFcnVuSWQSNAoWb2JzZXJ2ZW'
    'Rfc3RhdGVfdmVyc2lvbhgCIAEoA1IUb2JzZXJ2ZWRTdGF0ZVZlcnNpb24=');

@$core.Deprecated('Use runtimeApprovalResumeReadyDescriptor instead')
const RuntimeApprovalResumeReady$json = {
  '1': 'RuntimeApprovalResumeReady',
  '2': [
    {'1': 'run_id', '3': 1, '4': 1, '5': 9, '10': 'runId'},
    {'1': 'approval_id', '3': 2, '4': 1, '5': 9, '10': 'approvalId'},
    {
      '1': 'expected_state_version',
      '3': 3,
      '4': 1,
      '5': 3,
      '10': 'expectedStateVersion'
    },
    {
      '1': 'assignment_attempt_id',
      '3': 4,
      '4': 1,
      '5': 9,
      '10': 'assignmentAttemptId'
    },
  ],
};

/// Descriptor for `RuntimeApprovalResumeReady`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runtimeApprovalResumeReadyDescriptor = $convert.base64Decode(
    'ChpSdW50aW1lQXBwcm92YWxSZXN1bWVSZWFkeRIVCgZydW5faWQYASABKAlSBXJ1bklkEh8KC2'
    'FwcHJvdmFsX2lkGAIgASgJUgphcHByb3ZhbElkEjQKFmV4cGVjdGVkX3N0YXRlX3ZlcnNpb24Y'
    'AyABKANSFGV4cGVjdGVkU3RhdGVWZXJzaW9uEjIKFWFzc2lnbm1lbnRfYXR0ZW1wdF9pZBgEIA'
    'EoCVITYXNzaWdubWVudEF0dGVtcHRJZA==');

@$core.Deprecated('Use runtimeUpdateDescriptor instead')
const RuntimeUpdate$json = {
  '1': 'RuntimeUpdate',
  '2': [
    {
      '1': 'worker_ready',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RuntimeWorkerReady',
      '9': 0,
      '10': 'workerReady'
    },
    {
      '1': 'heartbeat',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RuntimeHeartbeat',
      '9': 0,
      '10': 'heartbeat'
    },
    {
      '1': 'event',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.TuringEvent',
      '9': 0,
      '10': 'event'
    },
    {
      '1': 'tool_beacon',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.ToolCallBeacon',
      '9': 0,
      '10': 'toolBeacon'
    },
    {
      '1': 'run_completed',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RuntimeRunCompleted',
      '9': 0,
      '10': 'runCompleted'
    },
    {
      '1': 'run_failed',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RuntimeRunFailed',
      '9': 0,
      '10': 'runFailed'
    },
    {
      '1': 'run_cancelled_ack',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RuntimeCancelledAck',
      '9': 0,
      '10': 'runCancelledAck'
    },
    {
      '1': 'worker_capabilities_updated',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RuntimeWorkerCapabilitiesUpdated',
      '9': 0,
      '10': 'workerCapabilitiesUpdated'
    },
    {
      '1': 'approval_resume_ready',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RuntimeApprovalResumeReady',
      '9': 0,
      '10': 'approvalResumeReady'
    },
  ],
  '8': [
    {'1': 'update'},
  ],
};

/// Descriptor for `RuntimeUpdate`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runtimeUpdateDescriptor = $convert.base64Decode(
    'Cg1SdW50aW1lVXBkYXRlEkIKDHdvcmtlcl9yZWFkeRgBIAEoCzIdLnR1cmluZy52MS5SdW50aW'
    '1lV29ya2VyUmVhZHlIAFILd29ya2VyUmVhZHkSOwoJaGVhcnRiZWF0GAIgASgLMhsudHVyaW5n'
    'LnYxLlJ1bnRpbWVIZWFydGJlYXRIAFIJaGVhcnRiZWF0Ei4KBWV2ZW50GAMgASgLMhYudHVyaW'
    '5nLnYxLlR1cmluZ0V2ZW50SABSBWV2ZW50EjwKC3Rvb2xfYmVhY29uGAQgASgLMhkudHVyaW5n'
    'LnYxLlRvb2xDYWxsQmVhY29uSABSCnRvb2xCZWFjb24SRQoNcnVuX2NvbXBsZXRlZBgFIAEoCz'
    'IeLnR1cmluZy52MS5SdW50aW1lUnVuQ29tcGxldGVkSABSDHJ1bkNvbXBsZXRlZBI8CgpydW5f'
    'ZmFpbGVkGAYgASgLMhsudHVyaW5nLnYxLlJ1bnRpbWVSdW5GYWlsZWRIAFIJcnVuRmFpbGVkEk'
    'wKEXJ1bl9jYW5jZWxsZWRfYWNrGAcgASgLMh4udHVyaW5nLnYxLlJ1bnRpbWVDYW5jZWxsZWRB'
    'Y2tIAFIPcnVuQ2FuY2VsbGVkQWNrEm0KG3dvcmtlcl9jYXBhYmlsaXRpZXNfdXBkYXRlZBgIIA'
    'EoCzIrLnR1cmluZy52MS5SdW50aW1lV29ya2VyQ2FwYWJpbGl0aWVzVXBkYXRlZEgAUhl3b3Jr'
    'ZXJDYXBhYmlsaXRpZXNVcGRhdGVkElsKFWFwcHJvdmFsX3Jlc3VtZV9yZWFkeRgJIAEoCzIlLn'
    'R1cmluZy52MS5SdW50aW1lQXBwcm92YWxSZXN1bWVSZWFkeUgAUhNhcHByb3ZhbFJlc3VtZVJl'
    'YWR5QggKBnVwZGF0ZQ==');

@$core.Deprecated('Use runtimeWorkerAcceptedDescriptor instead')
const RuntimeWorkerAccepted$json = {
  '1': 'RuntimeWorkerAccepted',
  '2': [
    {'1': 'worker_id', '3': 1, '4': 1, '5': 9, '10': 'workerId'},
    {'1': 'registration_id', '3': 2, '4': 1, '5': 9, '10': 'registrationId'},
  ],
};

/// Descriptor for `RuntimeWorkerAccepted`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runtimeWorkerAcceptedDescriptor = $convert.base64Decode(
    'ChVSdW50aW1lV29ya2VyQWNjZXB0ZWQSGwoJd29ya2VyX2lkGAEgASgJUgh3b3JrZXJJZBInCg'
    '9yZWdpc3RyYXRpb25faWQYAiABKAlSDnJlZ2lzdHJhdGlvbklk');

@$core.Deprecated('Use runtimeRunCancelledDescriptor instead')
const RuntimeRunCancelled$json = {
  '1': 'RuntimeRunCancelled',
  '2': [
    {'1': 'run_id', '3': 1, '4': 1, '5': 9, '10': 'runId'},
    {'1': 'reason', '3': 2, '4': 1, '5': 9, '10': 'reason'},
    {'1': 'state_version', '3': 3, '4': 1, '5': 3, '10': 'stateVersion'},
  ],
};

/// Descriptor for `RuntimeRunCancelled`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runtimeRunCancelledDescriptor = $convert.base64Decode(
    'ChNSdW50aW1lUnVuQ2FuY2VsbGVkEhUKBnJ1bl9pZBgBIAEoCVIFcnVuSWQSFgoGcmVhc29uGA'
    'IgASgJUgZyZWFzb24SIwoNc3RhdGVfdmVyc2lvbhgDIAEoA1IMc3RhdGVWZXJzaW9u');

@$core.Deprecated('Use runtimeApprovalUpdatedDescriptor instead')
const RuntimeApprovalUpdated$json = {
  '1': 'RuntimeApprovalUpdated',
  '2': [
    {'1': 'approval_id', '3': 1, '4': 1, '5': 9, '10': 'approvalId'},
    {'1': 'approval_token', '3': 2, '4': 1, '5': 9, '10': 'approvalToken'},
    {'1': 'status', '3': 3, '4': 1, '5': 9, '10': 'status'},
    {'1': 'state_version', '3': 4, '4': 1, '5': 3, '10': 'stateVersion'},
    {'1': 'run_id', '3': 5, '4': 1, '5': 9, '10': 'runId'},
    {
      '1': 'assignment_attempt_id',
      '3': 6,
      '4': 1,
      '5': 9,
      '10': 'assignmentAttemptId'
    },
    {'1': 'attempt', '3': 7, '4': 1, '5': 5, '10': 'attempt'},
  ],
};

/// Descriptor for `RuntimeApprovalUpdated`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runtimeApprovalUpdatedDescriptor = $convert.base64Decode(
    'ChZSdW50aW1lQXBwcm92YWxVcGRhdGVkEh8KC2FwcHJvdmFsX2lkGAEgASgJUgphcHByb3ZhbE'
    'lkEiUKDmFwcHJvdmFsX3Rva2VuGAIgASgJUg1hcHByb3ZhbFRva2VuEhYKBnN0YXR1cxgDIAEo'
    'CVIGc3RhdHVzEiMKDXN0YXRlX3ZlcnNpb24YBCABKANSDHN0YXRlVmVyc2lvbhIVCgZydW5faW'
    'QYBSABKAlSBXJ1bklkEjIKFWFzc2lnbm1lbnRfYXR0ZW1wdF9pZBgGIAEoCVITYXNzaWdubWVu'
    'dEF0dGVtcHRJZBIYCgdhdHRlbXB0GAcgASgFUgdhdHRlbXB0');

@$core.Deprecated('Use runtimeApprovalResumeAcceptedDescriptor instead')
const RuntimeApprovalResumeAccepted$json = {
  '1': 'RuntimeApprovalResumeAccepted',
  '2': [
    {'1': 'run_id', '3': 1, '4': 1, '5': 9, '10': 'runId'},
    {'1': 'approval_id', '3': 2, '4': 1, '5': 9, '10': 'approvalId'},
    {'1': 'state_version', '3': 3, '4': 1, '5': 3, '10': 'stateVersion'},
    {
      '1': 'assignment_attempt_id',
      '3': 4,
      '4': 1,
      '5': 9,
      '10': 'assignmentAttemptId'
    },
  ],
};

/// Descriptor for `RuntimeApprovalResumeAccepted`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runtimeApprovalResumeAcceptedDescriptor = $convert.base64Decode(
    'Ch1SdW50aW1lQXBwcm92YWxSZXN1bWVBY2NlcHRlZBIVCgZydW5faWQYASABKAlSBXJ1bklkEh'
    '8KC2FwcHJvdmFsX2lkGAIgASgJUgphcHByb3ZhbElkEiMKDXN0YXRlX3ZlcnNpb24YAyABKANS'
    'DHN0YXRlVmVyc2lvbhIyChVhc3NpZ25tZW50X2F0dGVtcHRfaWQYBCABKAlSE2Fzc2lnbm1lbn'
    'RBdHRlbXB0SWQ=');

@$core.Deprecated('Use runtimeShutdownRequestedDescriptor instead')
const RuntimeShutdownRequested$json = {
  '1': 'RuntimeShutdownRequested',
  '2': [
    {'1': 'reason', '3': 1, '4': 1, '5': 9, '10': 'reason'},
  ],
};

/// Descriptor for `RuntimeShutdownRequested`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runtimeShutdownRequestedDescriptor =
    $convert.base64Decode(
        'ChhSdW50aW1lU2h1dGRvd25SZXF1ZXN0ZWQSFgoGcmVhc29uGAEgASgJUgZyZWFzb24=');

@$core.Deprecated('Use runtimeMcpRegistryChangedDescriptor instead')
const RuntimeMcpRegistryChanged$json = {
  '1': 'RuntimeMcpRegistryChanged',
  '2': [
    {'1': 'registration_id', '3': 1, '4': 1, '5': 9, '10': 'registrationId'},
  ],
};

/// Descriptor for `RuntimeMcpRegistryChanged`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runtimeMcpRegistryChangedDescriptor =
    $convert.base64Decode(
        'ChlSdW50aW1lTWNwUmVnaXN0cnlDaGFuZ2VkEicKD3JlZ2lzdHJhdGlvbl9pZBgBIAEoCVIOcm'
        'VnaXN0cmF0aW9uSWQ=');

@$core.Deprecated('Use runtimeCommandDescriptor instead')
const RuntimeCommand$json = {
  '1': 'RuntimeCommand',
  '2': [
    {
      '1': 'worker_accepted',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RuntimeWorkerAccepted',
      '9': 0,
      '10': 'workerAccepted'
    },
    {
      '1': 'run_assigned',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.AgentJob',
      '9': 0,
      '10': 'runAssigned'
    },
    {
      '1': 'run_cancelled',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RuntimeRunCancelled',
      '9': 0,
      '10': 'runCancelled'
    },
    {
      '1': 'approval_updated',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RuntimeApprovalUpdated',
      '9': 0,
      '10': 'approvalUpdated'
    },
    {
      '1': 'shutdown_requested',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RuntimeShutdownRequested',
      '9': 0,
      '10': 'shutdownRequested'
    },
    {
      '1': 'tool_policy_decision',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.ToolPolicyDecision',
      '9': 0,
      '10': 'toolPolicyDecision'
    },
    {
      '1': 'mcp_registry_changed',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RuntimeMcpRegistryChanged',
      '9': 0,
      '10': 'mcpRegistryChanged'
    },
    {
      '1': 'approval_resume_accepted',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RuntimeApprovalResumeAccepted',
      '9': 0,
      '10': 'approvalResumeAccepted'
    },
  ],
  '8': [
    {'1': 'command'},
  ],
};

/// Descriptor for `RuntimeCommand`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runtimeCommandDescriptor = $convert.base64Decode(
    'Cg5SdW50aW1lQ29tbWFuZBJLCg93b3JrZXJfYWNjZXB0ZWQYASABKAsyIC50dXJpbmcudjEuUn'
    'VudGltZVdvcmtlckFjY2VwdGVkSABSDndvcmtlckFjY2VwdGVkEjgKDHJ1bl9hc3NpZ25lZBgC'
    'IAEoCzITLnR1cmluZy52MS5BZ2VudEpvYkgAUgtydW5Bc3NpZ25lZBJFCg1ydW5fY2FuY2VsbG'
    'VkGAMgASgLMh4udHVyaW5nLnYxLlJ1bnRpbWVSdW5DYW5jZWxsZWRIAFIMcnVuQ2FuY2VsbGVk'
    'Ek4KEGFwcHJvdmFsX3VwZGF0ZWQYBCABKAsyIS50dXJpbmcudjEuUnVudGltZUFwcHJvdmFsVX'
    'BkYXRlZEgAUg9hcHByb3ZhbFVwZGF0ZWQSVAoSc2h1dGRvd25fcmVxdWVzdGVkGAUgASgLMiMu'
    'dHVyaW5nLnYxLlJ1bnRpbWVTaHV0ZG93blJlcXVlc3RlZEgAUhFzaHV0ZG93blJlcXVlc3RlZB'
    'JRChR0b29sX3BvbGljeV9kZWNpc2lvbhgGIAEoCzIdLnR1cmluZy52MS5Ub29sUG9saWN5RGVj'
    'aXNpb25IAFISdG9vbFBvbGljeURlY2lzaW9uElgKFG1jcF9yZWdpc3RyeV9jaGFuZ2VkGAcgAS'
    'gLMiQudHVyaW5nLnYxLlJ1bnRpbWVNY3BSZWdpc3RyeUNoYW5nZWRIAFISbWNwUmVnaXN0cnlD'
    'aGFuZ2VkEmQKGGFwcHJvdmFsX3Jlc3VtZV9hY2NlcHRlZBgIIAEoCzIoLnR1cmluZy52MS5SdW'
    '50aW1lQXBwcm92YWxSZXN1bWVBY2NlcHRlZEgAUhZhcHByb3ZhbFJlc3VtZUFjY2VwdGVkQgkK'
    'B2NvbW1hbmQ=');

@$core.Deprecated('Use saveSessionSummaryRequestDescriptor instead')
const SaveSessionSummaryRequest$json = {
  '1': 'SaveSessionSummaryRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'run_id', '3': 2, '4': 1, '5': 9, '10': 'runId'},
    {
      '1': 'assignment_attempt_id',
      '3': 3,
      '4': 1,
      '5': 9,
      '10': 'assignmentAttemptId'
    },
    {'1': 'up_to_sequence', '3': 4, '4': 1, '5': 3, '10': 'upToSequence'},
    {'1': 'up_to_message_id', '3': 5, '4': 1, '5': 9, '10': 'upToMessageId'},
    {'1': 'summary_text', '3': 6, '4': 1, '5': 9, '10': 'summaryText'},
    {
      '1': 'source_message_ids',
      '3': 7,
      '4': 3,
      '5': 9,
      '10': 'sourceMessageIds'
    },
    {'1': 'estimated_tokens', '3': 8, '4': 1, '5': 5, '10': 'estimatedTokens'},
    {'1': 'model_provider', '3': 9, '4': 1, '5': 9, '10': 'modelProvider'},
    {'1': 'model_name', '3': 10, '4': 1, '5': 9, '10': 'modelName'},
    {
      '1': 'source_content_hashes',
      '3': 11,
      '4': 3,
      '5': 9,
      '10': 'sourceContentHashes'
    },
  ],
};

/// Descriptor for `SaveSessionSummaryRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List saveSessionSummaryRequestDescriptor = $convert.base64Decode(
    'ChlTYXZlU2Vzc2lvblN1bW1hcnlSZXF1ZXN0Eh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb2'
    '5JZBIVCgZydW5faWQYAiABKAlSBXJ1bklkEjIKFWFzc2lnbm1lbnRfYXR0ZW1wdF9pZBgDIAEo'
    'CVITYXNzaWdubWVudEF0dGVtcHRJZBIkCg51cF90b19zZXF1ZW5jZRgEIAEoA1IMdXBUb1NlcX'
    'VlbmNlEicKEHVwX3RvX21lc3NhZ2VfaWQYBSABKAlSDXVwVG9NZXNzYWdlSWQSIQoMc3VtbWFy'
    'eV90ZXh0GAYgASgJUgtzdW1tYXJ5VGV4dBIsChJzb3VyY2VfbWVzc2FnZV9pZHMYByADKAlSEH'
    'NvdXJjZU1lc3NhZ2VJZHMSKQoQZXN0aW1hdGVkX3Rva2VucxgIIAEoBVIPZXN0aW1hdGVkVG9r'
    'ZW5zEiUKDm1vZGVsX3Byb3ZpZGVyGAkgASgJUg1tb2RlbFByb3ZpZGVyEh0KCm1vZGVsX25hbW'
    'UYCiABKAlSCW1vZGVsTmFtZRIyChVzb3VyY2VfY29udGVudF9oYXNoZXMYCyADKAlSE3NvdXJj'
    'ZUNvbnRlbnRIYXNoZXM=');
