// This is a generated file - do not edit.
//
// Generated from turing/v1/common.proto.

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

@$core.Deprecated('Use agentIdDescriptor instead')
const AgentId$json = {
  '1': 'AgentId',
  '2': [
    {'1': 'AGENT_ID_UNSPECIFIED', '2': 0},
    {'1': 'AGENT_ID_GENERAL_ASSISTANT', '2': 1},
  ],
};

/// Descriptor for `AgentId`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List agentIdDescriptor = $convert.base64Decode(
    'CgdBZ2VudElkEhgKFEFHRU5UX0lEX1VOU1BFQ0lGSUVEEAASHgoaQUdFTlRfSURfR0VORVJBTF'
    '9BU1NJU1RBTlQQAQ==');

@$core.Deprecated('Use modelProviderDescriptor instead')
const ModelProvider$json = {
  '1': 'ModelProvider',
  '2': [
    {'1': 'MODEL_PROVIDER_UNSPECIFIED', '2': 0},
    {'1': 'MODEL_PROVIDER_OLLAMA', '2': 1},
    {'1': 'MODEL_PROVIDER_OPENAI_COMPATIBLE', '2': 2},
  ],
};

/// Descriptor for `ModelProvider`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List modelProviderDescriptor = $convert.base64Decode(
    'Cg1Nb2RlbFByb3ZpZGVyEh4KGk1PREVMX1BST1ZJREVSX1VOU1BFQ0lGSUVEEAASGQoVTU9ERU'
    'xfUFJPVklERVJfT0xMQU1BEAESJAogTU9ERUxfUFJPVklERVJfT1BFTkFJX0NPTVBBVElCTEUQ'
    'Ag==');

@$core.Deprecated('Use egressDataCategoryDescriptor instead')
const EgressDataCategory$json = {
  '1': 'EgressDataCategory',
  '2': [
    {'1': 'EGRESS_DATA_CATEGORY_UNSPECIFIED', '2': 0},
    {'1': 'EGRESS_DATA_CATEGORY_CURRENT_MESSAGE', '2': 1},
    {'1': 'EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY', '2': 2},
    {'1': 'EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL', '2': 3},
    {'1': 'EGRESS_DATA_CATEGORY_MEMORY_PROFILE', '2': 4},
    {'1': 'EGRESS_DATA_CATEGORY_SKILL_CONTENT', '2': 5},
    {'1': 'EGRESS_DATA_CATEGORY_TOOL_SCHEMAS', '2': 6},
    {'1': 'EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS', '2': 7},
    {'1': 'EGRESS_DATA_CATEGORY_TOOL_RESULTS', '2': 8},
    {'1': 'EGRESS_DATA_CATEGORY_ATTACHMENTS', '2': 9},
    {'1': 'EGRESS_DATA_CATEGORY_IMAGES', '2': 10},
    {'1': 'EGRESS_DATA_CATEGORY_AUDIO', '2': 11},
    {'1': 'EGRESS_DATA_CATEGORY_FILES', '2': 12},
  ],
};

/// Descriptor for `EgressDataCategory`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List egressDataCategoryDescriptor = $convert.base64Decode(
    'ChJFZ3Jlc3NEYXRhQ2F0ZWdvcnkSJAogRUdSRVNTX0RBVEFfQ0FURUdPUllfVU5TUEVDSUZJRU'
    'QQABIoCiRFR1JFU1NfREFUQV9DQVRFR09SWV9DVVJSRU5UX01FU1NBR0UQARItCilFR1JFU1Nf'
    'REFUQV9DQVRFR09SWV9DT05WRVJTQVRJT05fSElTVE9SWRACEi0KKUVHUkVTU19EQVRBX0NBVE'
    'VHT1JZX0NST1NTX1NFU1NJT05fUkVDQUxMEAMSJwojRUdSRVNTX0RBVEFfQ0FURUdPUllfTUVN'
    'T1JZX1BST0ZJTEUQBBImCiJFR1JFU1NfREFUQV9DQVRFR09SWV9TS0lMTF9DT05URU5UEAUSJQ'
    'ohRUdSRVNTX0RBVEFfQ0FURUdPUllfVE9PTF9TQ0hFTUFTEAYSJwojRUdSRVNTX0RBVEFfQ0FU'
    'RUdPUllfVE9PTF9BUkdVTUVOVFMQBxIlCiFFR1JFU1NfREFUQV9DQVRFR09SWV9UT09MX1JFU1'
    'VMVFMQCBIkCiBFR1JFU1NfREFUQV9DQVRFR09SWV9BVFRBQ0hNRU5UUxAJEh8KG0VHUkVTU19E'
    'QVRBX0NBVEVHT1JZX0lNQUdFUxAKEh4KGkVHUkVTU19EQVRBX0NBVEVHT1JZX0FVRElPEAsSHg'
    'oaRUdSRVNTX0RBVEFfQ0FURUdPUllfRklMRVMQDA==');

@$core.Deprecated('Use memoryTierDescriptor instead')
const MemoryTier$json = {
  '1': 'MemoryTier',
  '2': [
    {'1': 'MEMORY_TIER_UNSPECIFIED', '2': 0},
    {'1': 'MEMORY_TIER_PERSONA', '2': 1},
    {'1': 'MEMORY_TIER_PROFILE', '2': 2},
    {'1': 'MEMORY_TIER_BELIEF', '2': 3},
    {'1': 'MEMORY_TIER_NOTE', '2': 4},
  ],
};

/// Descriptor for `MemoryTier`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List memoryTierDescriptor = $convert.base64Decode(
    'CgpNZW1vcnlUaWVyEhsKF01FTU9SWV9USUVSX1VOU1BFQ0lGSUVEEAASFwoTTUVNT1JZX1RJRV'
    'JfUEVSU09OQRABEhcKE01FTU9SWV9USUVSX1BST0ZJTEUQAhIWChJNRU1PUllfVElFUl9CRUxJ'
    'RUYQAxIUChBNRU1PUllfVElFUl9OT1RFEAQ=');

@$core.Deprecated('Use memorySensitivityDescriptor instead')
const MemorySensitivity$json = {
  '1': 'MemorySensitivity',
  '2': [
    {'1': 'MEMORY_SENSITIVITY_UNSPECIFIED', '2': 0},
    {'1': 'MEMORY_SENSITIVITY_LOCAL_ONLY', '2': 1},
    {'1': 'MEMORY_SENSITIVITY_REMOTE_OK', '2': 2},
    {'1': 'MEMORY_SENSITIVITY_AGENT_SHAREABLE', '2': 3},
  ],
};

/// Descriptor for `MemorySensitivity`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List memorySensitivityDescriptor = $convert.base64Decode(
    'ChFNZW1vcnlTZW5zaXRpdml0eRIiCh5NRU1PUllfU0VOU0lUSVZJVFlfVU5TUEVDSUZJRUQQAB'
    'IhCh1NRU1PUllfU0VOU0lUSVZJVFlfTE9DQUxfT05MWRABEiAKHE1FTU9SWV9TRU5TSVRJVklU'
    'WV9SRU1PVEVfT0sQAhImCiJNRU1PUllfU0VOU0lUSVZJVFlfQUdFTlRfU0hBUkVBQkxFEAM=');

@$core.Deprecated('Use routingRequirementKindDescriptor instead')
const RoutingRequirementKind$json = {
  '1': 'RoutingRequirementKind',
  '2': [
    {'1': 'ROUTING_REQUIREMENT_KIND_UNSPECIFIED', '2': 0},
    {'1': 'ROUTING_REQUIREMENT_KIND_PROVIDER', '2': 1},
    {'1': 'ROUTING_REQUIREMENT_KIND_MODEL', '2': 2},
    {'1': 'ROUTING_REQUIREMENT_KIND_CONTEXT', '2': 3},
    {'1': 'ROUTING_REQUIREMENT_KIND_TOOL', '2': 4},
    {'1': 'ROUTING_REQUIREMENT_KIND_AGENT', '2': 5},
    {'1': 'ROUTING_REQUIREMENT_KIND_CAPACITY', '2': 6},
    {'1': 'ROUTING_REQUIREMENT_KIND_EXTERNAL_AGENT_CREDENTIAL', '2': 7},
    {'1': 'ROUTING_REQUIREMENT_KIND_VISION', '2': 8},
    {'1': 'ROUTING_REQUIREMENT_KIND_ATTACHMENTS', '2': 9},
    {'1': 'ROUTING_REQUIREMENT_KIND_MODALITY', '2': 10},
    {'1': 'ROUTING_REQUIREMENT_KIND_TOOL_CALLING', '2': 11},
    {'1': 'ROUTING_REQUIREMENT_KIND_REASONING', '2': 12},
    {'1': 'ROUTING_REQUIREMENT_KIND_MAX_OUTPUT', '2': 13},
    {'1': 'ROUTING_REQUIREMENT_KIND_LOCAL_ENGINE', '2': 14},
    {'1': 'ROUTING_REQUIREMENT_KIND_AGENT_HARNESS', '2': 15},
  ],
};

/// Descriptor for `RoutingRequirementKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List routingRequirementKindDescriptor = $convert.base64Decode(
    'ChZSb3V0aW5nUmVxdWlyZW1lbnRLaW5kEigKJFJPVVRJTkdfUkVRVUlSRU1FTlRfS0lORF9VTl'
    'NQRUNJRklFRBAAEiUKIVJPVVRJTkdfUkVRVUlSRU1FTlRfS0lORF9QUk9WSURFUhABEiIKHlJP'
    'VVRJTkdfUkVRVUlSRU1FTlRfS0lORF9NT0RFTBACEiQKIFJPVVRJTkdfUkVRVUlSRU1FTlRfS0'
    'lORF9DT05URVhUEAMSIQodUk9VVElOR19SRVFVSVJFTUVOVF9LSU5EX1RPT0wQBBIiCh5ST1VU'
    'SU5HX1JFUVVJUkVNRU5UX0tJTkRfQUdFTlQQBRIlCiFST1VUSU5HX1JFUVVJUkVNRU5UX0tJTk'
    'RfQ0FQQUNJVFkQBhI2CjJST1VUSU5HX1JFUVVJUkVNRU5UX0tJTkRfRVhURVJOQUxfQUdFTlRf'
    'Q1JFREVOVElBTBAHEiMKH1JPVVRJTkdfUkVRVUlSRU1FTlRfS0lORF9WSVNJT04QCBIoCiRST1'
    'VUSU5HX1JFUVVJUkVNRU5UX0tJTkRfQVRUQUNITUVOVFMQCRIlCiFST1VUSU5HX1JFUVVJUkVN'
    'RU5UX0tJTkRfTU9EQUxJVFkQChIpCiVST1VUSU5HX1JFUVVJUkVNRU5UX0tJTkRfVE9PTF9DQU'
    'xMSU5HEAsSJgoiUk9VVElOR19SRVFVSVJFTUVOVF9LSU5EX1JFQVNPTklORxAMEicKI1JPVVRJ'
    'TkdfUkVRVUlSRU1FTlRfS0lORF9NQVhfT1VUUFVUEA0SKQolUk9VVElOR19SRVFVSVJFTUVOVF'
    '9LSU5EX0xPQ0FMX0VOR0lORRAOEioKJlJPVVRJTkdfUkVRVUlSRU1FTlRfS0lORF9BR0VOVF9I'
    'QVJORVNTEA8=');

@$core.Deprecated('Use localEngineKindDescriptor instead')
const LocalEngineKind$json = {
  '1': 'LocalEngineKind',
  '2': [
    {'1': 'LOCAL_ENGINE_KIND_UNSPECIFIED', '2': 0},
    {'1': 'LOCAL_ENGINE_KIND_OLLAMA', '2': 1},
    {'1': 'LOCAL_ENGINE_KIND_DS4', '2': 2},
    {'1': 'LOCAL_ENGINE_KIND_OPENAI_COMPATIBLE', '2': 3},
  ],
};

/// Descriptor for `LocalEngineKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List localEngineKindDescriptor = $convert.base64Decode(
    'Cg9Mb2NhbEVuZ2luZUtpbmQSIQodTE9DQUxfRU5HSU5FX0tJTkRfVU5TUEVDSUZJRUQQABIcCh'
    'hMT0NBTF9FTkdJTkVfS0lORF9PTExBTUEQARIZChVMT0NBTF9FTkdJTkVfS0lORF9EUzQQAhIn'
    'CiNMT0NBTF9FTkdJTkVfS0lORF9PUEVOQUlfQ09NUEFUSUJMRRAD');

@$core.Deprecated('Use modelModalityDescriptor instead')
const ModelModality$json = {
  '1': 'ModelModality',
  '2': [
    {'1': 'MODEL_MODALITY_UNSPECIFIED', '2': 0},
    {'1': 'MODEL_MODALITY_TEXT', '2': 1},
    {'1': 'MODEL_MODALITY_VISION', '2': 2},
    {'1': 'MODEL_MODALITY_AUDIO', '2': 3},
  ],
};

/// Descriptor for `ModelModality`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List modelModalityDescriptor = $convert.base64Decode(
    'Cg1Nb2RlbE1vZGFsaXR5Eh4KGk1PREVMX01PREFMSVRZX1VOU1BFQ0lGSUVEEAASFwoTTU9ERU'
    'xfTU9EQUxJVFlfVEVYVBABEhkKFU1PREVMX01PREFMSVRZX1ZJU0lPThACEhgKFE1PREVMX01P'
    'REFMSVRZX0FVRElPEAM=');

@$core.Deprecated('Use capabilitySourceDescriptor instead')
const CapabilitySource$json = {
  '1': 'CapabilitySource',
  '2': [
    {'1': 'CAPABILITY_SOURCE_UNSPECIFIED', '2': 0},
    {'1': 'CAPABILITY_SOURCE_CONFIG', '2': 1},
    {'1': 'CAPABILITY_SOURCE_DISCOVERED', '2': 2},
    {'1': 'CAPABILITY_SOURCE_FALLBACK', '2': 3},
  ],
};

/// Descriptor for `CapabilitySource`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List capabilitySourceDescriptor = $convert.base64Decode(
    'ChBDYXBhYmlsaXR5U291cmNlEiEKHUNBUEFCSUxJVFlfU09VUkNFX1VOU1BFQ0lGSUVEEAASHA'
    'oYQ0FQQUJJTElUWV9TT1VSQ0VfQ09ORklHEAESIAocQ0FQQUJJTElUWV9TT1VSQ0VfRElTQ09W'
    'RVJFRBACEh4KGkNBUEFCSUxJVFlfU09VUkNFX0ZBTExCQUNLEAM=');

@$core.Deprecated('Use reasoningEffortDescriptor instead')
const ReasoningEffort$json = {
  '1': 'ReasoningEffort',
  '2': [
    {'1': 'REASONING_EFFORT_UNSPECIFIED', '2': 0},
    {'1': 'REASONING_EFFORT_NONE', '2': 1},
    {'1': 'REASONING_EFFORT_LOW', '2': 2},
    {'1': 'REASONING_EFFORT_MEDIUM', '2': 3},
    {'1': 'REASONING_EFFORT_HIGH', '2': 4},
  ],
};

/// Descriptor for `ReasoningEffort`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List reasoningEffortDescriptor = $convert.base64Decode(
    'Cg9SZWFzb25pbmdFZmZvcnQSIAocUkVBU09OSU5HX0VGRk9SVF9VTlNQRUNJRklFRBAAEhkKFV'
    'JFQVNPTklOR19FRkZPUlRfTk9ORRABEhgKFFJFQVNPTklOR19FRkZPUlRfTE9XEAISGwoXUkVB'
    'U09OSU5HX0VGRk9SVF9NRURJVU0QAxIZChVSRUFTT05JTkdfRUZGT1JUX0hJR0gQBA==');

@$core.Deprecated('Use messageRoleDescriptor instead')
const MessageRole$json = {
  '1': 'MessageRole',
  '2': [
    {'1': 'MESSAGE_ROLE_UNSPECIFIED', '2': 0},
    {'1': 'MESSAGE_ROLE_SYSTEM', '2': 1},
    {'1': 'MESSAGE_ROLE_USER', '2': 2},
    {'1': 'MESSAGE_ROLE_ASSISTANT', '2': 3},
    {'1': 'MESSAGE_ROLE_TOOL', '2': 4},
  ],
};

/// Descriptor for `MessageRole`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List messageRoleDescriptor = $convert.base64Decode(
    'CgtNZXNzYWdlUm9sZRIcChhNRVNTQUdFX1JPTEVfVU5TUEVDSUZJRUQQABIXChNNRVNTQUdFX1'
    'JPTEVfU1lTVEVNEAESFQoRTUVTU0FHRV9ST0xFX1VTRVIQAhIaChZNRVNTQUdFX1JPTEVfQVNT'
    'SVNUQU5UEAMSFQoRTUVTU0FHRV9ST0xFX1RPT0wQBA==');

@$core.Deprecated('Use toolPolicyDescriptor instead')
const ToolPolicy$json = {
  '1': 'ToolPolicy',
  '2': [
    {'1': 'TOOL_POLICY_UNSPECIFIED', '2': 0},
    {'1': 'TOOL_POLICY_SAFE', '2': 1},
    {'1': 'TOOL_POLICY_APPROVAL_REQUIRED', '2': 2},
    {'1': 'TOOL_POLICY_DISABLED', '2': 3},
  ],
};

/// Descriptor for `ToolPolicy`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List toolPolicyDescriptor = $convert.base64Decode(
    'CgpUb29sUG9saWN5EhsKF1RPT0xfUE9MSUNZX1VOU1BFQ0lGSUVEEAASFAoQVE9PTF9QT0xJQ1'
    'lfU0FGRRABEiEKHVRPT0xfUE9MSUNZX0FQUFJPVkFMX1JFUVVJUkVEEAISGAoUVE9PTF9QT0xJ'
    'Q1lfRElTQUJMRUQQAw==');

@$core.Deprecated('Use runStatusDescriptor instead')
const RunStatus$json = {
  '1': 'RunStatus',
  '2': [
    {'1': 'RUN_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'RUN_STATUS_QUEUED', '2': 1},
    {'1': 'RUN_STATUS_RUNNING', '2': 2},
    {'1': 'RUN_STATUS_WAITING_APPROVAL', '2': 3},
    {'1': 'RUN_STATUS_COMPLETED', '2': 4},
    {'1': 'RUN_STATUS_FAILED', '2': 5},
    {'1': 'RUN_STATUS_CANCELLED', '2': 6},
  ],
};

/// Descriptor for `RunStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List runStatusDescriptor = $convert.base64Decode(
    'CglSdW5TdGF0dXMSGgoWUlVOX1NUQVRVU19VTlNQRUNJRklFRBAAEhUKEVJVTl9TVEFUVVNfUV'
    'VFVUVEEAESFgoSUlVOX1NUQVRVU19SVU5OSU5HEAISHwobUlVOX1NUQVRVU19XQUlUSU5HX0FQ'
    'UFJPVkFMEAMSGAoUUlVOX1NUQVRVU19DT01QTEVURUQQBBIVChFSVU5fU1RBVFVTX0ZBSUxFRB'
    'AFEhgKFFJVTl9TVEFUVVNfQ0FOQ0VMTEVEEAY=');

@$core.Deprecated('Use runLifecycleDescriptor instead')
const RunLifecycle$json = {
  '1': 'RunLifecycle',
  '2': [
    {'1': 'RUN_LIFECYCLE_UNSPECIFIED', '2': 0},
    {'1': 'RUN_LIFECYCLE_UNKNOWN', '2': 1},
    {'1': 'RUN_LIFECYCLE_QUEUED', '2': 2},
    {'1': 'RUN_LIFECYCLE_RUNNING', '2': 3},
    {'1': 'RUN_LIFECYCLE_WAITING_APPROVAL', '2': 4},
    {'1': 'RUN_LIFECYCLE_RECOVERING', '2': 5},
    {'1': 'RUN_LIFECYCLE_COMPLETED', '2': 6},
    {'1': 'RUN_LIFECYCLE_FAILED', '2': 7},
    {'1': 'RUN_LIFECYCLE_CANCELLED', '2': 8},
  ],
};

/// Descriptor for `RunLifecycle`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List runLifecycleDescriptor = $convert.base64Decode(
    'CgxSdW5MaWZlY3ljbGUSHQoZUlVOX0xJRkVDWUNMRV9VTlNQRUNJRklFRBAAEhkKFVJVTl9MSU'
    'ZFQ1lDTEVfVU5LTk9XThABEhgKFFJVTl9MSUZFQ1lDTEVfUVVFVUVEEAISGQoVUlVOX0xJRkVD'
    'WUNMRV9SVU5OSU5HEAMSIgoeUlVOX0xJRkVDWUNMRV9XQUlUSU5HX0FQUFJPVkFMEAQSHAoYUl'
    'VOX0xJRkVDWUNMRV9SRUNPVkVSSU5HEAUSGwoXUlVOX0xJRkVDWUNMRV9DT01QTEVURUQQBhIY'
    'ChRSVU5fTElGRUNZQ0xFX0ZBSUxFRBAHEhsKF1JVTl9MSUZFQ1lDTEVfQ0FOQ0VMTEVEEAg=');

@$core.Deprecated('Use runOutcomeReasonDescriptor instead')
const RunOutcomeReason$json = {
  '1': 'RunOutcomeReason',
  '2': [
    {'1': 'RUN_OUTCOME_REASON_UNSPECIFIED', '2': 0},
    {'1': 'RUN_OUTCOME_REASON_UNKNOWN', '2': 1},
    {'1': 'RUN_OUTCOME_REASON_NONE', '2': 2},
    {'1': 'RUN_OUTCOME_REASON_COMPLETED_NO_CONTENT', '2': 3},
    {'1': 'RUN_OUTCOME_REASON_USER_CANCELLED', '2': 4},
    {'1': 'RUN_OUTCOME_REASON_ABANDONED', '2': 5},
    {'1': 'RUN_OUTCOME_REASON_EXPIRED', '2': 6},
    {'1': 'RUN_OUTCOME_REASON_CONTEXT_LIMIT', '2': 7},
    {'1': 'RUN_OUTCOME_REASON_PROVIDER_FAILURE', '2': 8},
    {'1': 'RUN_OUTCOME_REASON_TOOL_FAILURE', '2': 9},
    {'1': 'RUN_OUTCOME_REASON_POLICY_DENIED', '2': 10},
    {'1': 'RUN_OUTCOME_REASON_RETRIES_EXHAUSTED', '2': 11},
    {'1': 'RUN_OUTCOME_REASON_RECOVERY_INTERRUPTED', '2': 12},
    {'1': 'RUN_OUTCOME_REASON_SIDE_EFFECT_UNCERTAIN', '2': 13},
    {'1': 'RUN_OUTCOME_REASON_APPROVAL_DELIVERY_FAILED', '2': 14},
    {'1': 'RUN_OUTCOME_REASON_INTERNAL_FAILURE', '2': 15},
    {'1': 'RUN_OUTCOME_REASON_LEGACY_UNKNOWN', '2': 16},
  ],
};

/// Descriptor for `RunOutcomeReason`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List runOutcomeReasonDescriptor = $convert.base64Decode(
    'ChBSdW5PdXRjb21lUmVhc29uEiIKHlJVTl9PVVRDT01FX1JFQVNPTl9VTlNQRUNJRklFRBAAEh'
    '4KGlJVTl9PVVRDT01FX1JFQVNPTl9VTktOT1dOEAESGwoXUlVOX09VVENPTUVfUkVBU09OX05P'
    'TkUQAhIrCidSVU5fT1VUQ09NRV9SRUFTT05fQ09NUExFVEVEX05PX0NPTlRFTlQQAxIlCiFSVU'
    '5fT1VUQ09NRV9SRUFTT05fVVNFUl9DQU5DRUxMRUQQBBIgChxSVU5fT1VUQ09NRV9SRUFTT05f'
    'QUJBTkRPTkVEEAUSHgoaUlVOX09VVENPTUVfUkVBU09OX0VYUElSRUQQBhIkCiBSVU5fT1VUQ0'
    '9NRV9SRUFTT05fQ09OVEVYVF9MSU1JVBAHEicKI1JVTl9PVVRDT01FX1JFQVNPTl9QUk9WSURF'
    'Ul9GQUlMVVJFEAgSIwofUlVOX09VVENPTUVfUkVBU09OX1RPT0xfRkFJTFVSRRAJEiQKIFJVTl'
    '9PVVRDT01FX1JFQVNPTl9QT0xJQ1lfREVOSUVEEAoSKAokUlVOX09VVENPTUVfUkVBU09OX1JF'
    'VFJJRVNfRVhIQVVTVEVEEAsSKwonUlVOX09VVENPTUVfUkVBU09OX1JFQ09WRVJZX0lOVEVSUl'
    'VQVEVEEAwSLAooUlVOX09VVENPTUVfUkVBU09OX1NJREVfRUZGRUNUX1VOQ0VSVEFJThANEi8K'
    'K1JVTl9PVVRDT01FX1JFQVNPTl9BUFBST1ZBTF9ERUxJVkVSWV9GQUlMRUQQDhInCiNSVU5fT1'
    'VUQ09NRV9SRUFTT05fSU5URVJOQUxfRkFJTFVSRRAPEiUKIVJVTl9PVVRDT01FX1JFQVNPTl9M'
    'RUdBQ1lfVU5LTk9XThAQ');

@$core.Deprecated('Use queueWaitReasonDescriptor instead')
const QueueWaitReason$json = {
  '1': 'QueueWaitReason',
  '2': [
    {'1': 'QUEUE_WAIT_REASON_UNSPECIFIED', '2': 0},
    {'1': 'QUEUE_WAIT_REASON_UNKNOWN', '2': 1},
    {'1': 'QUEUE_WAIT_REASON_NONE', '2': 2},
    {'1': 'QUEUE_WAIT_REASON_NO_COMPATIBLE_WORKER', '2': 3},
    {'1': 'QUEUE_WAIT_REASON_QUEUE_TIMEOUT', '2': 4},
  ],
};

/// Descriptor for `QueueWaitReason`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List queueWaitReasonDescriptor = $convert.base64Decode(
    'Cg9RdWV1ZVdhaXRSZWFzb24SIQodUVVFVUVfV0FJVF9SRUFTT05fVU5TUEVDSUZJRUQQABIdCh'
    'lRVUVVRV9XQUlUX1JFQVNPTl9VTktOT1dOEAESGgoWUVVFVUVfV0FJVF9SRUFTT05fTk9ORRAC'
    'EioKJlFVRVVFX1dBSVRfUkVBU09OX05PX0NPTVBBVElCTEVfV09SS0VSEAMSIwofUVVFVUVfV0'
    'FJVF9SRUFTT05fUVVFVUVfVElNRU9VVBAE');

@$core.Deprecated('Use transcriptItemKindDescriptor instead')
const TranscriptItemKind$json = {
  '1': 'TranscriptItemKind',
  '2': [
    {'1': 'TRANSCRIPT_ITEM_KIND_UNSPECIFIED', '2': 0},
    {'1': 'TRANSCRIPT_ITEM_KIND_TEXT', '2': 1},
    {'1': 'TRANSCRIPT_ITEM_KIND_TOOL_CALL', '2': 2},
    {'1': 'TRANSCRIPT_ITEM_KIND_RUN_NOTICE', '2': 3},
    {'1': 'TRANSCRIPT_ITEM_KIND_APPROVAL', '2': 4},
  ],
};

/// Descriptor for `TranscriptItemKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List transcriptItemKindDescriptor = $convert.base64Decode(
    'ChJUcmFuc2NyaXB0SXRlbUtpbmQSJAogVFJBTlNDUklQVF9JVEVNX0tJTkRfVU5TUEVDSUZJRU'
    'QQABIdChlUUkFOU0NSSVBUX0lURU1fS0lORF9URVhUEAESIgoeVFJBTlNDUklQVF9JVEVNX0tJ'
    'TkRfVE9PTF9DQUxMEAISIwofVFJBTlNDUklQVF9JVEVNX0tJTkRfUlVOX05PVElDRRADEiEKHV'
    'RSQU5TQ1JJUFRfSVRFTV9LSU5EX0FQUFJPVkFMEAQ=');

@$core.Deprecated('Use transcriptToolStatusDescriptor instead')
const TranscriptToolStatus$json = {
  '1': 'TranscriptToolStatus',
  '2': [
    {'1': 'TRANSCRIPT_TOOL_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'TRANSCRIPT_TOOL_STATUS_RUNNING', '2': 1},
    {'1': 'TRANSCRIPT_TOOL_STATUS_COMPLETED', '2': 2},
    {'1': 'TRANSCRIPT_TOOL_STATUS_FAILED', '2': 3},
    {'1': 'TRANSCRIPT_TOOL_STATUS_DENIED', '2': 4},
  ],
};

/// Descriptor for `TranscriptToolStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List transcriptToolStatusDescriptor = $convert.base64Decode(
    'ChRUcmFuc2NyaXB0VG9vbFN0YXR1cxImCiJUUkFOU0NSSVBUX1RPT0xfU1RBVFVTX1VOU1BFQ0'
    'lGSUVEEAASIgoeVFJBTlNDUklQVF9UT09MX1NUQVRVU19SVU5OSU5HEAESJAogVFJBTlNDUklQ'
    'VF9UT09MX1NUQVRVU19DT01QTEVURUQQAhIhCh1UUkFOU0NSSVBUX1RPT0xfU1RBVFVTX0ZBSU'
    'xFRBADEiEKHVRSQU5TQ1JJUFRfVE9PTF9TVEFUVVNfREVOSUVEEAQ=');

@$core.Deprecated('Use transcriptApprovalStatusDescriptor instead')
const TranscriptApprovalStatus$json = {
  '1': 'TranscriptApprovalStatus',
  '2': [
    {'1': 'TRANSCRIPT_APPROVAL_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'TRANSCRIPT_APPROVAL_STATUS_PENDING', '2': 1},
    {'1': 'TRANSCRIPT_APPROVAL_STATUS_APPROVED', '2': 2},
    {'1': 'TRANSCRIPT_APPROVAL_STATUS_DENIED', '2': 3},
    {'1': 'TRANSCRIPT_APPROVAL_STATUS_EXPIRED', '2': 4},
    {'1': 'TRANSCRIPT_APPROVAL_STATUS_CONSUMED', '2': 5},
  ],
};

/// Descriptor for `TranscriptApprovalStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List transcriptApprovalStatusDescriptor = $convert.base64Decode(
    'ChhUcmFuc2NyaXB0QXBwcm92YWxTdGF0dXMSKgomVFJBTlNDUklQVF9BUFBST1ZBTF9TVEFUVV'
    'NfVU5TUEVDSUZJRUQQABImCiJUUkFOU0NSSVBUX0FQUFJPVkFMX1NUQVRVU19QRU5ESU5HEAES'
    'JwojVFJBTlNDUklQVF9BUFBST1ZBTF9TVEFUVVNfQVBQUk9WRUQQAhIlCiFUUkFOU0NSSVBUX0'
    'FQUFJPVkFMX1NUQVRVU19ERU5JRUQQAxImCiJUUkFOU0NSSVBUX0FQUFJPVkFMX1NUQVRVU19F'
    'WFBJUkVEEAQSJwojVFJBTlNDUklQVF9BUFBST1ZBTF9TVEFUVVNfQ09OU1VNRUQQBQ==');

@$core.Deprecated('Use memoryControlDescriptor instead')
const MemoryControl$json = {
  '1': 'MemoryControl',
  '2': [
    {
      '1': 'enabled',
      '3': 1,
      '4': 1,
      '5': 8,
      '9': 0,
      '10': 'enabled',
      '17': true
    },
    {
      '1': 'persona_enabled',
      '3': 2,
      '4': 1,
      '5': 8,
      '9': 1,
      '10': 'personaEnabled',
      '17': true
    },
    {
      '1': 'profile_enabled',
      '3': 3,
      '4': 1,
      '5': 8,
      '9': 2,
      '10': 'profileEnabled',
      '17': true
    },
    {
      '1': 'belief_enabled',
      '3': 4,
      '4': 1,
      '5': 8,
      '9': 3,
      '10': 'beliefEnabled',
      '17': true
    },
    {
      '1': 'recall_enabled',
      '3': 5,
      '4': 1,
      '5': 8,
      '9': 4,
      '10': 'recallEnabled',
      '17': true
    },
    {
      '1': 'external_recall_enabled',
      '3': 6,
      '4': 1,
      '5': 8,
      '9': 5,
      '10': 'externalRecallEnabled',
      '17': true
    },
    {
      '1': 'external_delegation_enabled',
      '3': 7,
      '4': 1,
      '5': 8,
      '9': 6,
      '10': 'externalDelegationEnabled',
      '17': true
    },
  ],
  '8': [
    {'1': '_enabled'},
    {'1': '_persona_enabled'},
    {'1': '_profile_enabled'},
    {'1': '_belief_enabled'},
    {'1': '_recall_enabled'},
    {'1': '_external_recall_enabled'},
    {'1': '_external_delegation_enabled'},
  ],
};

/// Descriptor for `MemoryControl`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List memoryControlDescriptor = $convert.base64Decode(
    'Cg1NZW1vcnlDb250cm9sEh0KB2VuYWJsZWQYASABKAhIAFIHZW5hYmxlZIgBARIsCg9wZXJzb2'
    '5hX2VuYWJsZWQYAiABKAhIAVIOcGVyc29uYUVuYWJsZWSIAQESLAoPcHJvZmlsZV9lbmFibGVk'
    'GAMgASgISAJSDnByb2ZpbGVFbmFibGVkiAEBEioKDmJlbGllZl9lbmFibGVkGAQgASgISANSDW'
    'JlbGllZkVuYWJsZWSIAQESKgoOcmVjYWxsX2VuYWJsZWQYBSABKAhIBFINcmVjYWxsRW5hYmxl'
    'ZIgBARI7ChdleHRlcm5hbF9yZWNhbGxfZW5hYmxlZBgGIAEoCEgFUhVleHRlcm5hbFJlY2FsbE'
    'VuYWJsZWSIAQESQwobZXh0ZXJuYWxfZGVsZWdhdGlvbl9lbmFibGVkGAcgASgISAZSGWV4dGVy'
    'bmFsRGVsZWdhdGlvbkVuYWJsZWSIAQFCCgoIX2VuYWJsZWRCEgoQX3BlcnNvbmFfZW5hYmxlZE'
    'ISChBfcHJvZmlsZV9lbmFibGVkQhEKD19iZWxpZWZfZW5hYmxlZEIRCg9fcmVjYWxsX2VuYWJs'
    'ZWRCGgoYX2V4dGVybmFsX3JlY2FsbF9lbmFibGVkQh4KHF9leHRlcm5hbF9kZWxlZ2F0aW9uX2'
    'VuYWJsZWQ=');

@$core.Deprecated('Use reasoningCapabilityDescriptor instead')
const ReasoningCapability$json = {
  '1': 'ReasoningCapability',
  '2': [
    {'1': 'supported', '3': 1, '4': 1, '5': 8, '10': 'supported'},
    {
      '1': 'supported_efforts',
      '3': 2,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.ReasoningEffort',
      '10': 'supportedEfforts'
    },
    {
      '1': 'supports_budget_tokens',
      '3': 3,
      '4': 1,
      '5': 8,
      '10': 'supportsBudgetTokens'
    },
  ],
};

/// Descriptor for `ReasoningCapability`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List reasoningCapabilityDescriptor = $convert.base64Decode(
    'ChNSZWFzb25pbmdDYXBhYmlsaXR5EhwKCXN1cHBvcnRlZBgBIAEoCFIJc3VwcG9ydGVkEkcKEX'
    'N1cHBvcnRlZF9lZmZvcnRzGAIgAygOMhoudHVyaW5nLnYxLlJlYXNvbmluZ0VmZm9ydFIQc3Vw'
    'cG9ydGVkRWZmb3J0cxI0ChZzdXBwb3J0c19idWRnZXRfdG9rZW5zGAMgASgIUhRzdXBwb3J0c0'
    'J1ZGdldFRva2Vucw==');

@$core.Deprecated('Use providerCapabilityRecordDescriptor instead')
const ProviderCapabilityRecord$json = {
  '1': 'ProviderCapabilityRecord',
  '2': [
    {'1': 'version', '3': 1, '4': 1, '5': 5, '10': 'version'},
    {
      '1': 'source',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.CapabilitySource',
      '10': 'source'
    },
    {
      '1': 'context_window_tokens',
      '3': 3,
      '4': 1,
      '5': 5,
      '10': 'contextWindowTokens'
    },
    {'1': 'max_output_tokens', '3': 4, '4': 1, '5': 5, '10': 'maxOutputTokens'},
    {
      '1': 'supported_modalities',
      '3': 5,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.ModelModality',
      '10': 'supportedModalities'
    },
    {'1': 'supports_tools', '3': 6, '4': 1, '5': 8, '10': 'supportsTools'},
    {
      '1': 'supports_native_usage',
      '3': 7,
      '4': 1,
      '5': 8,
      '10': 'supportsNativeUsage'
    },
    {
      '1': 'reasoning',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.ReasoningCapability',
      '10': 'reasoning'
    },
    {
      '1': 'discovered_at',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'discoveredAt'
    },
  ],
};

/// Descriptor for `ProviderCapabilityRecord`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List providerCapabilityRecordDescriptor = $convert.base64Decode(
    'ChhQcm92aWRlckNhcGFiaWxpdHlSZWNvcmQSGAoHdmVyc2lvbhgBIAEoBVIHdmVyc2lvbhIzCg'
    'Zzb3VyY2UYAiABKA4yGy50dXJpbmcudjEuQ2FwYWJpbGl0eVNvdXJjZVIGc291cmNlEjIKFWNv'
    'bnRleHRfd2luZG93X3Rva2VucxgDIAEoBVITY29udGV4dFdpbmRvd1Rva2VucxIqChFtYXhfb3'
    'V0cHV0X3Rva2VucxgEIAEoBVIPbWF4T3V0cHV0VG9rZW5zEksKFHN1cHBvcnRlZF9tb2RhbGl0'
    'aWVzGAUgAygOMhgudHVyaW5nLnYxLk1vZGVsTW9kYWxpdHlSE3N1cHBvcnRlZE1vZGFsaXRpZX'
    'MSJQoOc3VwcG9ydHNfdG9vbHMYBiABKAhSDXN1cHBvcnRzVG9vbHMSMgoVc3VwcG9ydHNfbmF0'
    'aXZlX3VzYWdlGAcgASgIUhNzdXBwb3J0c05hdGl2ZVVzYWdlEjwKCXJlYXNvbmluZxgIIAEoCz'
    'IeLnR1cmluZy52MS5SZWFzb25pbmdDYXBhYmlsaXR5UglyZWFzb25pbmcSPwoNZGlzY292ZXJl'
    'ZF9hdBgJIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSDGRpc2NvdmVyZWRBdA==');

@$core.Deprecated('Use sessionSummaryDescriptor instead')
const SessionSummary$json = {
  '1': 'SessionSummary',
  '2': [
    {'1': 'summary_id', '3': 1, '4': 1, '5': 9, '10': 'summaryId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'up_to_sequence', '3': 3, '4': 1, '5': 3, '10': 'upToSequence'},
    {'1': 'up_to_message_id', '3': 4, '4': 1, '5': 9, '10': 'upToMessageId'},
    {'1': 'summary_text', '3': 5, '4': 1, '5': 9, '10': 'summaryText'},
    {
      '1': 'source_message_ids',
      '3': 6,
      '4': 3,
      '5': 9,
      '10': 'sourceMessageIds'
    },
    {'1': 'estimated_tokens', '3': 7, '4': 1, '5': 5, '10': 'estimatedTokens'},
    {'1': 'model_provider', '3': 8, '4': 1, '5': 9, '10': 'modelProvider'},
    {'1': 'model_name', '3': 9, '4': 1, '5': 9, '10': 'modelName'},
    {
      '1': 'created_at',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
  ],
};

/// Descriptor for `SessionSummary`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionSummaryDescriptor = $convert.base64Decode(
    'Cg5TZXNzaW9uU3VtbWFyeRIdCgpzdW1tYXJ5X2lkGAEgASgJUglzdW1tYXJ5SWQSHQoKc2Vzc2'
    'lvbl9pZBgCIAEoCVIJc2Vzc2lvbklkEiQKDnVwX3RvX3NlcXVlbmNlGAMgASgDUgx1cFRvU2Vx'
    'dWVuY2USJwoQdXBfdG9fbWVzc2FnZV9pZBgEIAEoCVINdXBUb01lc3NhZ2VJZBIhCgxzdW1tYX'
    'J5X3RleHQYBSABKAlSC3N1bW1hcnlUZXh0EiwKEnNvdXJjZV9tZXNzYWdlX2lkcxgGIAMoCVIQ'
    'c291cmNlTWVzc2FnZUlkcxIpChBlc3RpbWF0ZWRfdG9rZW5zGAcgASgFUg9lc3RpbWF0ZWRUb2'
    'tlbnMSJQoObW9kZWxfcHJvdmlkZXIYCCABKAlSDW1vZGVsUHJvdmlkZXISHQoKbW9kZWxfbmFt'
    'ZRgJIAEoCVIJbW9kZWxOYW1lEjkKCmNyZWF0ZWRfYXQYCiABKAsyGi5nb29nbGUucHJvdG9idW'
    'YuVGltZXN0YW1wUgljcmVhdGVkQXQ=');

@$core.Deprecated('Use runStateDescriptor instead')
const RunState$json = {
  '1': 'RunState',
  '2': [
    {'1': 'run_id', '3': 1, '4': 1, '5': 9, '10': 'runId'},
    {'1': 'user_message_id', '3': 2, '4': 1, '5': 9, '10': 'userMessageId'},
    {
      '1': 'assistant_message_id',
      '3': 3,
      '4': 1,
      '5': 9,
      '10': 'assistantMessageId'
    },
    {
      '1': 'lifecycle',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.RunLifecycle',
      '10': 'lifecycle'
    },
    {
      '1': 'outcome_reason',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.RunOutcomeReason',
      '10': 'outcomeReason'
    },
    {'1': 'state_version', '3': 6, '4': 1, '5': 3, '10': 'stateVersion'},
    {
      '1': 'state_updated_at',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'stateUpdatedAt'
    },
    {
      '1': 'finished_at',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'finishedAt'
    },
    {
      '1': 'has_displayable_content',
      '3': 9,
      '4': 1,
      '5': 8,
      '10': 'hasDisplayableContent'
    },
    {
      '1': 'queue_wait_reason',
      '3': 10,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.QueueWaitReason',
      '10': 'queueWaitReason'
    },
  ],
};

/// Descriptor for `RunState`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runStateDescriptor = $convert.base64Decode(
    'CghSdW5TdGF0ZRIVCgZydW5faWQYASABKAlSBXJ1bklkEiYKD3VzZXJfbWVzc2FnZV9pZBgCIA'
    'EoCVINdXNlck1lc3NhZ2VJZBIwChRhc3Npc3RhbnRfbWVzc2FnZV9pZBgDIAEoCVISYXNzaXN0'
    'YW50TWVzc2FnZUlkEjUKCWxpZmVjeWNsZRgEIAEoDjIXLnR1cmluZy52MS5SdW5MaWZlY3ljbG'
    'VSCWxpZmVjeWNsZRJCCg5vdXRjb21lX3JlYXNvbhgFIAEoDjIbLnR1cmluZy52MS5SdW5PdXRj'
    'b21lUmVhc29uUg1vdXRjb21lUmVhc29uEiMKDXN0YXRlX3ZlcnNpb24YBiABKANSDHN0YXRlVm'
    'Vyc2lvbhJEChBzdGF0ZV91cGRhdGVkX2F0GAcgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVz'
    'dGFtcFIOc3RhdGVVcGRhdGVkQXQSOwoLZmluaXNoZWRfYXQYCCABKAsyGi5nb29nbGUucHJvdG'
    '9idWYuVGltZXN0YW1wUgpmaW5pc2hlZEF0EjYKF2hhc19kaXNwbGF5YWJsZV9jb250ZW50GAkg'
    'ASgIUhVoYXNEaXNwbGF5YWJsZUNvbnRlbnQSRgoRcXVldWVfd2FpdF9yZWFzb24YCiABKA4yGi'
    '50dXJpbmcudjEuUXVldWVXYWl0UmVhc29uUg9xdWV1ZVdhaXRSZWFzb24=');

@$core.Deprecated('Use requestMetadataDescriptor instead')
const RequestMetadata$json = {
  '1': 'RequestMetadata',
  '2': [
    {'1': 'request_id', '3': 1, '4': 1, '5': 9, '10': 'requestId'},
  ],
};

/// Descriptor for `RequestMetadata`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List requestMetadataDescriptor = $convert.base64Decode(
    'Cg9SZXF1ZXN0TWV0YWRhdGESHQoKcmVxdWVzdF9pZBgBIAEoCVIJcmVxdWVzdElk');

@$core.Deprecated('Use pageRequestDescriptor instead')
const PageRequest$json = {
  '1': 'PageRequest',
  '2': [
    {'1': 'limit', '3': 1, '4': 1, '5': 5, '10': 'limit'},
    {'1': 'cursor', '3': 2, '4': 1, '5': 9, '10': 'cursor'},
  ],
};

/// Descriptor for `PageRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List pageRequestDescriptor = $convert.base64Decode(
    'CgtQYWdlUmVxdWVzdBIUCgVsaW1pdBgBIAEoBVIFbGltaXQSFgoGY3Vyc29yGAIgASgJUgZjdX'
    'Jzb3I=');

@$core.Deprecated('Use pageResponseDescriptor instead')
const PageResponse$json = {
  '1': 'PageResponse',
  '2': [
    {'1': 'next_cursor', '3': 1, '4': 1, '5': 9, '10': 'nextCursor'},
  ],
};

/// Descriptor for `PageResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List pageResponseDescriptor = $convert.base64Decode(
    'CgxQYWdlUmVzcG9uc2USHwoLbmV4dF9jdXJzb3IYASABKAlSCm5leHRDdXJzb3I=');

@$core.Deprecated('Use errorDetailDescriptor instead')
const ErrorDetail$json = {
  '1': 'ErrorDetail',
  '2': [
    {'1': 'code', '3': 1, '4': 1, '5': 9, '10': 'code'},
    {'1': 'message', '3': 2, '4': 1, '5': 9, '10': 'message'},
    {'1': 'request_id', '3': 3, '4': 1, '5': 9, '10': 'requestId'},
    {
      '1': 'details',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Struct',
      '10': 'details'
    },
  ],
};

/// Descriptor for `ErrorDetail`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List errorDetailDescriptor = $convert.base64Decode(
    'CgtFcnJvckRldGFpbBISCgRjb2RlGAEgASgJUgRjb2RlEhgKB21lc3NhZ2UYAiABKAlSB21lc3'
    'NhZ2USHQoKcmVxdWVzdF9pZBgDIAEoCVIJcmVxdWVzdElkEjEKB2RldGFpbHMYBCABKAsyFy5n'
    'b29nbGUucHJvdG9idWYuU3RydWN0UgdkZXRhaWxz');

@$core.Deprecated('Use routingUnavailableDetailDescriptor instead')
const RoutingUnavailableDetail$json = {
  '1': 'RoutingUnavailableDetail',
  '2': [
    {
      '1': 'kind',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.RoutingRequirementKind',
      '10': 'kind'
    },
    {'1': 'requested', '3': 2, '4': 1, '5': 9, '10': 'requested'},
    {'1': 'available', '3': 3, '4': 3, '5': 9, '10': 'available'},
  ],
};

/// Descriptor for `RoutingUnavailableDetail`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List routingUnavailableDetailDescriptor = $convert.base64Decode(
    'ChhSb3V0aW5nVW5hdmFpbGFibGVEZXRhaWwSNQoEa2luZBgBIAEoDjIhLnR1cmluZy52MS5Sb3'
    'V0aW5nUmVxdWlyZW1lbnRLaW5kUgRraW5kEhwKCXJlcXVlc3RlZBgCIAEoCVIJcmVxdWVzdGVk'
    'EhwKCWF2YWlsYWJsZRgDIAMoCVIJYXZhaWxhYmxl');

@$core.Deprecated('Use modelCapabilityDescriptor instead')
const ModelCapability$json = {
  '1': 'ModelCapability',
  '2': [
    {
      '1': 'provider',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ModelProvider',
      '10': 'provider'
    },
    {'1': 'model', '3': 2, '4': 1, '5': 9, '10': 'model'},
    {
      '1': 'max_context_tokens',
      '3': 3,
      '4': 1,
      '5': 5,
      '10': 'maxContextTokens'
    },
    {'1': 'engine', '3': 4, '4': 1, '5': 9, '10': 'engine'},
    {'1': 'supports_vision', '3': 5, '4': 1, '5': 8, '10': 'supportsVision'},
    {
      '1': 'capabilities',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.ProviderCapabilityRecord',
      '10': 'capabilities'
    },
    {'1': 'engine_id', '3': 7, '4': 1, '5': 9, '10': 'engineId'},
    {
      '1': 'engine_kind',
      '3': 8,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.LocalEngineKind',
      '10': 'engineKind'
    },
  ],
};

/// Descriptor for `ModelCapability`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List modelCapabilityDescriptor = $convert.base64Decode(
    'Cg9Nb2RlbENhcGFiaWxpdHkSNAoIcHJvdmlkZXIYASABKA4yGC50dXJpbmcudjEuTW9kZWxQcm'
    '92aWRlclIIcHJvdmlkZXISFAoFbW9kZWwYAiABKAlSBW1vZGVsEiwKEm1heF9jb250ZXh0X3Rv'
    'a2VucxgDIAEoBVIQbWF4Q29udGV4dFRva2VucxIWCgZlbmdpbmUYBCABKAlSBmVuZ2luZRInCg'
    '9zdXBwb3J0c192aXNpb24YBSABKAhSDnN1cHBvcnRzVmlzaW9uEkcKDGNhcGFiaWxpdGllcxgG'
    'IAEoCzIjLnR1cmluZy52MS5Qcm92aWRlckNhcGFiaWxpdHlSZWNvcmRSDGNhcGFiaWxpdGllcx'
    'IbCgllbmdpbmVfaWQYByABKAlSCGVuZ2luZUlkEjsKC2VuZ2luZV9raW5kGAggASgOMhoudHVy'
    'aW5nLnYxLkxvY2FsRW5naW5lS2luZFIKZW5naW5lS2luZA==');

@$core.Deprecated('Use localEngineDescriptorDescriptor instead')
const LocalEngineDescriptor$json = {
  '1': 'LocalEngineDescriptor',
  '2': [
    {'1': 'engine_id', '3': 1, '4': 1, '5': 9, '10': 'engineId'},
    {
      '1': 'kind',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.LocalEngineKind',
      '10': 'kind'
    },
    {'1': 'display_name', '3': 3, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'model', '3': 4, '4': 1, '5': 9, '10': 'model'},
    {'1': 'available', '3': 5, '4': 1, '5': 8, '10': 'available'},
    {'1': 'is_default', '3': 6, '4': 1, '5': 8, '10': 'isDefault'},
    {
      '1': 'max_context_tokens',
      '3': 7,
      '4': 1,
      '5': 5,
      '10': 'maxContextTokens'
    },
    {'1': 'supports_vision', '3': 8, '4': 1, '5': 8, '10': 'supportsVision'},
    {
      '1': 'capabilities',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.ProviderCapabilityRecord',
      '10': 'capabilities'
    },
  ],
};

/// Descriptor for `LocalEngineDescriptor`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List localEngineDescriptorDescriptor = $convert.base64Decode(
    'ChVMb2NhbEVuZ2luZURlc2NyaXB0b3ISGwoJZW5naW5lX2lkGAEgASgJUghlbmdpbmVJZBIuCg'
    'RraW5kGAIgASgOMhoudHVyaW5nLnYxLkxvY2FsRW5naW5lS2luZFIEa2luZBIhCgxkaXNwbGF5'
    'X25hbWUYAyABKAlSC2Rpc3BsYXlOYW1lEhQKBW1vZGVsGAQgASgJUgVtb2RlbBIcCglhdmFpbG'
    'FibGUYBSABKAhSCWF2YWlsYWJsZRIdCgppc19kZWZhdWx0GAYgASgIUglpc0RlZmF1bHQSLAoS'
    'bWF4X2NvbnRleHRfdG9rZW5zGAcgASgFUhBtYXhDb250ZXh0VG9rZW5zEicKD3N1cHBvcnRzX3'
    'Zpc2lvbhgIIAEoCFIOc3VwcG9ydHNWaXNpb24SRwoMY2FwYWJpbGl0aWVzGAkgASgLMiMudHVy'
    'aW5nLnYxLlByb3ZpZGVyQ2FwYWJpbGl0eVJlY29yZFIMY2FwYWJpbGl0aWVz');

@$core.Deprecated('Use providerConfigDescriptor instead')
const ProviderConfig$json = {
  '1': 'ProviderConfig',
  '2': [
    {
      '1': 'provider',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ModelProvider',
      '10': 'provider'
    },
    {'1': 'enabled', '3': 2, '4': 1, '5': 8, '10': 'enabled'},
    {'1': 'default_model', '3': 3, '4': 1, '5': 9, '10': 'defaultModel'},
    {
      '1': 'models',
      '3': 4,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.ModelCapability',
      '10': 'models'
    },
    {'1': 'remote_endpoint', '3': 5, '4': 1, '5': 9, '10': 'remoteEndpoint'},
    {
      '1': 'requires_per_run_consent',
      '3': 6,
      '4': 1,
      '5': 8,
      '10': 'requiresPerRunConsent'
    },
  ],
};

/// Descriptor for `ProviderConfig`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List providerConfigDescriptor = $convert.base64Decode(
    'Cg5Qcm92aWRlckNvbmZpZxI0Cghwcm92aWRlchgBIAEoDjIYLnR1cmluZy52MS5Nb2RlbFByb3'
    'ZpZGVyUghwcm92aWRlchIYCgdlbmFibGVkGAIgASgIUgdlbmFibGVkEiMKDWRlZmF1bHRfbW9k'
    'ZWwYAyABKAlSDGRlZmF1bHRNb2RlbBIyCgZtb2RlbHMYBCADKAsyGi50dXJpbmcudjEuTW9kZW'
    'xDYXBhYmlsaXR5UgZtb2RlbHMSJwoPcmVtb3RlX2VuZHBvaW50GAUgASgJUg5yZW1vdGVFbmRw'
    'b2ludBI3ChhyZXF1aXJlc19wZXJfcnVuX2NvbnNlbnQYBiABKAhSFXJlcXVpcmVzUGVyUnVuQ2'
    '9uc2VudA==');

@$core.Deprecated('Use remoteEgressDisclosureDescriptor instead')
const RemoteEgressDisclosure$json = {
  '1': 'RemoteEgressDisclosure',
  '2': [
    {'1': 'challenge', '3': 1, '4': 1, '5': 9, '10': 'challenge'},
    {
      '1': 'provider',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ModelProvider',
      '10': 'provider'
    },
    {'1': 'model', '3': 3, '4': 1, '5': 9, '10': 'model'},
    {'1': 'endpoint', '3': 4, '4': 1, '5': 9, '10': 'endpoint'},
    {'1': 'endpoint_host', '3': 5, '4': 1, '5': 9, '10': 'endpointHost'},
    {'1': 'external_agent_id', '3': 6, '4': 1, '5': 9, '10': 'externalAgentId'},
    {
      '1': 'data_categories',
      '3': 7,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.EgressDataCategory',
      '10': 'dataCategories'
    },
    {
      '1': 'expires_at',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'expiresAt'
    },
    {
      '1': 'remote_mcp_servers',
      '3': 9,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.RemoteMcpEgressDestination',
      '10': 'remoteMcpServers'
    },
    {'1': 'selected_tools', '3': 10, '4': 3, '5': 9, '10': 'selectedTools'},
    {
      '1': 'integration_endpoints',
      '3': 11,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.IntegrationEgressDestination',
      '10': 'integrationEndpoints'
    },
    {
      '1': 'skills',
      '3': 12,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.SkillEgressDisclosure',
      '10': 'skills'
    },
    {
      '1': 'memory_notes',
      '3': 13,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.MemoryEgressDisclosure',
      '10': 'memoryNotes'
    },
    {
      '1': 'memory_profile_may_be_sent',
      '3': 14,
      '4': 1,
      '5': 8,
      '10': 'memoryProfileMayBeSent'
    },
    {
      '1': 'web_destinations',
      '3': 15,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.WebEgressDestination',
      '10': 'webDestinations'
    },
    {
      '1': 'webhook_endpoints',
      '3': 16,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.WebhookEgressDestination',
      '10': 'webhookEndpoints'
    },
    {
      '1': 'a2a_peers',
      '3': 17,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.A2aPeerEgressDestination',
      '10': 'a2aPeers'
    },
    {
      '1': 'remote_mcp_deferred_polling',
      '3': 18,
      '4': 1,
      '5': 8,
      '10': 'remoteMcpDeferredPolling'
    },
    {
      '1': 'attachments',
      '3': 19,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.AttachmentEgressDisclosure',
      '10': 'attachments'
    },
    {'1': 'agent_harness_id', '3': 20, '4': 1, '5': 9, '10': 'agentHarnessId'},
    {
      '1': 'agent_harness_vendor',
      '3': 21,
      '4': 1,
      '5': 9,
      '10': 'agentHarnessVendor'
    },
    {
      '1': 'agent_harness_profile_id',
      '3': 22,
      '4': 1,
      '5': 9,
      '10': 'agentHarnessProfileId'
    },
    {
      '1': 'agent_harness_governance_mode',
      '3': 23,
      '4': 1,
      '5': 9,
      '10': 'agentHarnessGovernanceMode'
    },
    {
      '1': 'agent_harness_ephemeral_session',
      '3': 24,
      '4': 1,
      '5': 8,
      '10': 'agentHarnessEphemeralSession'
    },
    {
      '1': 'agent_harness_mcp_bridge_enabled',
      '3': 25,
      '4': 1,
      '5': 8,
      '10': 'agentHarnessMcpBridgeEnabled'
    },
    {
      '1': 'agent_harness_transport',
      '3': 26,
      '4': 1,
      '5': 9,
      '10': 'agentHarnessTransport'
    },
  ],
};

/// Descriptor for `RemoteEgressDisclosure`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List remoteEgressDisclosureDescriptor = $convert.base64Decode(
    'ChZSZW1vdGVFZ3Jlc3NEaXNjbG9zdXJlEhwKCWNoYWxsZW5nZRgBIAEoCVIJY2hhbGxlbmdlEj'
    'QKCHByb3ZpZGVyGAIgASgOMhgudHVyaW5nLnYxLk1vZGVsUHJvdmlkZXJSCHByb3ZpZGVyEhQK'
    'BW1vZGVsGAMgASgJUgVtb2RlbBIaCghlbmRwb2ludBgEIAEoCVIIZW5kcG9pbnQSIwoNZW5kcG'
    '9pbnRfaG9zdBgFIAEoCVIMZW5kcG9pbnRIb3N0EioKEWV4dGVybmFsX2FnZW50X2lkGAYgASgJ'
    'Ug9leHRlcm5hbEFnZW50SWQSRgoPZGF0YV9jYXRlZ29yaWVzGAcgAygOMh0udHVyaW5nLnYxLk'
    'VncmVzc0RhdGFDYXRlZ29yeVIOZGF0YUNhdGVnb3JpZXMSOQoKZXhwaXJlc19hdBgIIAEoCzIa'
    'Lmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCWV4cGlyZXNBdBJTChJyZW1vdGVfbWNwX3Nlcn'
    'ZlcnMYCSADKAsyJS50dXJpbmcudjEuUmVtb3RlTWNwRWdyZXNzRGVzdGluYXRpb25SEHJlbW90'
    'ZU1jcFNlcnZlcnMSJQoOc2VsZWN0ZWRfdG9vbHMYCiADKAlSDXNlbGVjdGVkVG9vbHMSXAoVaW'
    '50ZWdyYXRpb25fZW5kcG9pbnRzGAsgAygLMicudHVyaW5nLnYxLkludGVncmF0aW9uRWdyZXNz'
    'RGVzdGluYXRpb25SFGludGVncmF0aW9uRW5kcG9pbnRzEjgKBnNraWxscxgMIAMoCzIgLnR1cm'
    'luZy52MS5Ta2lsbEVncmVzc0Rpc2Nsb3N1cmVSBnNraWxscxJECgxtZW1vcnlfbm90ZXMYDSAD'
    'KAsyIS50dXJpbmcudjEuTWVtb3J5RWdyZXNzRGlzY2xvc3VyZVILbWVtb3J5Tm90ZXMSOgoabW'
    'Vtb3J5X3Byb2ZpbGVfbWF5X2JlX3NlbnQYDiABKAhSFm1lbW9yeVByb2ZpbGVNYXlCZVNlbnQS'
    'SgoQd2ViX2Rlc3RpbmF0aW9ucxgPIAMoCzIfLnR1cmluZy52MS5XZWJFZ3Jlc3NEZXN0aW5hdG'
    'lvblIPd2ViRGVzdGluYXRpb25zElAKEXdlYmhvb2tfZW5kcG9pbnRzGBAgAygLMiMudHVyaW5n'
    'LnYxLldlYmhvb2tFZ3Jlc3NEZXN0aW5hdGlvblIQd2ViaG9va0VuZHBvaW50cxJACglhMmFfcG'
    'VlcnMYESADKAsyIy50dXJpbmcudjEuQTJhUGVlckVncmVzc0Rlc3RpbmF0aW9uUghhMmFQZWVy'
    'cxI9ChtyZW1vdGVfbWNwX2RlZmVycmVkX3BvbGxpbmcYEiABKAhSGHJlbW90ZU1jcERlZmVycm'
    'VkUG9sbGluZxJHCgthdHRhY2htZW50cxgTIAEoCzIlLnR1cmluZy52MS5BdHRhY2htZW50RWdy'
    'ZXNzRGlzY2xvc3VyZVILYXR0YWNobWVudHMSKAoQYWdlbnRfaGFybmVzc19pZBgUIAEoCVIOYW'
    'dlbnRIYXJuZXNzSWQSMAoUYWdlbnRfaGFybmVzc192ZW5kb3IYFSABKAlSEmFnZW50SGFybmVz'
    'c1ZlbmRvchI3ChhhZ2VudF9oYXJuZXNzX3Byb2ZpbGVfaWQYFiABKAlSFWFnZW50SGFybmVzc1'
    'Byb2ZpbGVJZBJBCh1hZ2VudF9oYXJuZXNzX2dvdmVybmFuY2VfbW9kZRgXIAEoCVIaYWdlbnRI'
    'YXJuZXNzR292ZXJuYW5jZU1vZGUSRQofYWdlbnRfaGFybmVzc19lcGhlbWVyYWxfc2Vzc2lvbh'
    'gYIAEoCFIcYWdlbnRIYXJuZXNzRXBoZW1lcmFsU2Vzc2lvbhJGCiBhZ2VudF9oYXJuZXNzX21j'
    'cF9icmlkZ2VfZW5hYmxlZBgZIAEoCFIcYWdlbnRIYXJuZXNzTWNwQnJpZGdlRW5hYmxlZBI2Ch'
    'dhZ2VudF9oYXJuZXNzX3RyYW5zcG9ydBgaIAEoCVIVYWdlbnRIYXJuZXNzVHJhbnNwb3J0');

@$core.Deprecated('Use attachmentEgressDisclosureDescriptor instead')
const AttachmentEgressDisclosure$json = {
  '1': 'AttachmentEgressDisclosure',
  '2': [
    {'1': 'image_count', '3': 1, '4': 1, '5': 5, '10': 'imageCount'},
    {'1': 'audio_count', '3': 2, '4': 1, '5': 5, '10': 'audioCount'},
    {'1': 'file_count', '3': 3, '4': 1, '5': 5, '10': 'fileCount'},
    {'1': 'total_bytes', '3': 4, '4': 1, '5': 3, '10': 'totalBytes'},
    {
      '1': 'items',
      '3': 5,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.AttachmentEgressItem',
      '10': 'items'
    },
  ],
};

/// Descriptor for `AttachmentEgressDisclosure`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List attachmentEgressDisclosureDescriptor = $convert.base64Decode(
    'ChpBdHRhY2htZW50RWdyZXNzRGlzY2xvc3VyZRIfCgtpbWFnZV9jb3VudBgBIAEoBVIKaW1hZ2'
    'VDb3VudBIfCgthdWRpb19jb3VudBgCIAEoBVIKYXVkaW9Db3VudBIdCgpmaWxlX2NvdW50GAMg'
    'ASgFUglmaWxlQ291bnQSHwoLdG90YWxfYnl0ZXMYBCABKANSCnRvdGFsQnl0ZXMSNQoFaXRlbX'
    'MYBSADKAsyHy50dXJpbmcudjEuQXR0YWNobWVudEVncmVzc0l0ZW1SBWl0ZW1z');

@$core.Deprecated('Use attachmentEgressItemDescriptor instead')
const AttachmentEgressItem$json = {
  '1': 'AttachmentEgressItem',
  '2': [
    {'1': 'attachment_id', '3': 1, '4': 1, '5': 9, '10': 'attachmentId'},
    {'1': 'kind', '3': 2, '4': 1, '5': 9, '10': 'kind'},
    {'1': 'mime_type', '3': 3, '4': 1, '5': 9, '10': 'mimeType'},
    {'1': 'display_name', '3': 4, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'size_bytes', '3': 5, '4': 1, '5': 3, '10': 'sizeBytes'},
    {'1': 'sha256', '3': 6, '4': 1, '5': 9, '10': 'sha256'},
    {
      '1': 'metadata_stripped',
      '3': 7,
      '4': 1,
      '5': 8,
      '10': 'metadataStripped'
    },
    {'1': 'has_transcript', '3': 8, '4': 1, '5': 8, '10': 'hasTranscript'},
  ],
};

/// Descriptor for `AttachmentEgressItem`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List attachmentEgressItemDescriptor = $convert.base64Decode(
    'ChRBdHRhY2htZW50RWdyZXNzSXRlbRIjCg1hdHRhY2htZW50X2lkGAEgASgJUgxhdHRhY2htZW'
    '50SWQSEgoEa2luZBgCIAEoCVIEa2luZBIbCgltaW1lX3R5cGUYAyABKAlSCG1pbWVUeXBlEiEK'
    'DGRpc3BsYXlfbmFtZRgEIAEoCVILZGlzcGxheU5hbWUSHQoKc2l6ZV9ieXRlcxgFIAEoA1IJc2'
    'l6ZUJ5dGVzEhYKBnNoYTI1NhgGIAEoCVIGc2hhMjU2EisKEW1ldGFkYXRhX3N0cmlwcGVkGAcg'
    'ASgIUhBtZXRhZGF0YVN0cmlwcGVkEiUKDmhhc190cmFuc2NyaXB0GAggASgIUg1oYXNUcmFuc2'
    'NyaXB0');

@$core.Deprecated('Use webEgressDestinationDescriptor instead')
const WebEgressDestination$json = {
  '1': 'WebEgressDestination',
  '2': [
    {'1': 'kind', '3': 1, '4': 1, '5': 9, '10': 'kind'},
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'endpoint', '3': 3, '4': 1, '5': 9, '10': 'endpoint'},
    {'1': 'endpoint_host', '3': 4, '4': 1, '5': 9, '10': 'endpointHost'},
    {'1': 'tools', '3': 5, '4': 3, '5': 9, '10': 'tools'},
    {'1': 'allowed_domains', '3': 6, '4': 3, '5': 9, '10': 'allowedDomains'},
    {'1': 'denied_domains', '3': 7, '4': 3, '5': 9, '10': 'deniedDomains'},
  ],
};

/// Descriptor for `WebEgressDestination`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List webEgressDestinationDescriptor = $convert.base64Decode(
    'ChRXZWJFZ3Jlc3NEZXN0aW5hdGlvbhISCgRraW5kGAEgASgJUgRraW5kEiEKDGRpc3BsYXlfbm'
    'FtZRgCIAEoCVILZGlzcGxheU5hbWUSGgoIZW5kcG9pbnQYAyABKAlSCGVuZHBvaW50EiMKDWVu'
    'ZHBvaW50X2hvc3QYBCABKAlSDGVuZHBvaW50SG9zdBIUCgV0b29scxgFIAMoCVIFdG9vbHMSJw'
    'oPYWxsb3dlZF9kb21haW5zGAYgAygJUg5hbGxvd2VkRG9tYWlucxIlCg5kZW5pZWRfZG9tYWlu'
    'cxgHIAMoCVINZGVuaWVkRG9tYWlucw==');

@$core.Deprecated('Use memoryEgressDisclosureDescriptor instead')
const MemoryEgressDisclosure$json = {
  '1': 'MemoryEgressDisclosure',
  '2': [
    {'1': 'note_id', '3': 1, '4': 1, '5': 9, '10': 'noteId'},
    {'1': 'title', '3': 2, '4': 1, '5': 9, '10': 'title'},
    {'1': 'vault_path', '3': 3, '4': 1, '5': 9, '10': 'vaultPath'},
    {
      '1': 'tier',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryTier',
      '10': 'tier'
    },
    {'1': 'body_may_be_sent', '3': 5, '4': 1, '5': 8, '10': 'bodyMayBeSent'},
    {
      '1': 'sensitivity',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemorySensitivity',
      '10': 'sensitivity'
    },
  ],
};

/// Descriptor for `MemoryEgressDisclosure`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List memoryEgressDisclosureDescriptor = $convert.base64Decode(
    'ChZNZW1vcnlFZ3Jlc3NEaXNjbG9zdXJlEhcKB25vdGVfaWQYASABKAlSBm5vdGVJZBIUCgV0aX'
    'RsZRgCIAEoCVIFdGl0bGUSHQoKdmF1bHRfcGF0aBgDIAEoCVIJdmF1bHRQYXRoEikKBHRpZXIY'
    'BCABKA4yFS50dXJpbmcudjEuTWVtb3J5VGllclIEdGllchInChBib2R5X21heV9iZV9zZW50GA'
    'UgASgIUg1ib2R5TWF5QmVTZW50Ej4KC3NlbnNpdGl2aXR5GAYgASgOMhwudHVyaW5nLnYxLk1l'
    'bW9yeVNlbnNpdGl2aXR5UgtzZW5zaXRpdml0eQ==');

@$core.Deprecated('Use skillEgressDisclosureDescriptor instead')
const SkillEgressDisclosure$json = {
  '1': 'SkillEgressDisclosure',
  '2': [
    {'1': 'skill_id', '3': 1, '4': 1, '5': 9, '10': 'skillId'},
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'body_may_be_sent', '3': 3, '4': 1, '5': 8, '10': 'bodyMayBeSent'},
  ],
};

/// Descriptor for `SkillEgressDisclosure`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List skillEgressDisclosureDescriptor = $convert.base64Decode(
    'ChVTa2lsbEVncmVzc0Rpc2Nsb3N1cmUSGQoIc2tpbGxfaWQYASABKAlSB3NraWxsSWQSIQoMZG'
    'lzcGxheV9uYW1lGAIgASgJUgtkaXNwbGF5TmFtZRInChBib2R5X21heV9iZV9zZW50GAMgASgI'
    'Ug1ib2R5TWF5QmVTZW50');

@$core.Deprecated('Use remoteMcpEgressDestinationDescriptor instead')
const RemoteMcpEgressDestination$json = {
  '1': 'RemoteMcpEgressDestination',
  '2': [
    {'1': 'server_name', '3': 1, '4': 1, '5': 9, '10': 'serverName'},
    {'1': 'endpoint', '3': 2, '4': 1, '5': 9, '10': 'endpoint'},
    {'1': 'endpoint_host', '3': 3, '4': 1, '5': 9, '10': 'endpointHost'},
  ],
};

/// Descriptor for `RemoteMcpEgressDestination`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List remoteMcpEgressDestinationDescriptor =
    $convert.base64Decode(
        'ChpSZW1vdGVNY3BFZ3Jlc3NEZXN0aW5hdGlvbhIfCgtzZXJ2ZXJfbmFtZRgBIAEoCVIKc2Vydm'
        'VyTmFtZRIaCghlbmRwb2ludBgCIAEoCVIIZW5kcG9pbnQSIwoNZW5kcG9pbnRfaG9zdBgDIAEo'
        'CVIMZW5kcG9pbnRIb3N0');

@$core.Deprecated('Use integrationEgressDestinationDescriptor instead')
const IntegrationEgressDestination$json = {
  '1': 'IntegrationEgressDestination',
  '2': [
    {'1': 'endpoint', '3': 1, '4': 1, '5': 9, '10': 'endpoint'},
    {'1': 'endpoint_host', '3': 2, '4': 1, '5': 9, '10': 'endpointHost'},
    {'1': 'connection_id', '3': 3, '4': 1, '5': 9, '10': 'connectionId'},
    {'1': 'display_name', '3': 4, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'tools', '3': 5, '4': 3, '5': 9, '10': 'tools'},
  ],
};

/// Descriptor for `IntegrationEgressDestination`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List integrationEgressDestinationDescriptor = $convert.base64Decode(
    'ChxJbnRlZ3JhdGlvbkVncmVzc0Rlc3RpbmF0aW9uEhoKCGVuZHBvaW50GAEgASgJUghlbmRwb2'
    'ludBIjCg1lbmRwb2ludF9ob3N0GAIgASgJUgxlbmRwb2ludEhvc3QSIwoNY29ubmVjdGlvbl9p'
    'ZBgDIAEoCVIMY29ubmVjdGlvbklkEiEKDGRpc3BsYXlfbmFtZRgEIAEoCVILZGlzcGxheU5hbW'
    'USFAoFdG9vbHMYBSADKAlSBXRvb2xz');

@$core.Deprecated('Use webhookEgressDestinationDescriptor instead')
const WebhookEgressDestination$json = {
  '1': 'WebhookEgressDestination',
  '2': [
    {'1': 'webhook_id', '3': 1, '4': 1, '5': 9, '10': 'webhookId'},
    {'1': 'name', '3': 2, '4': 1, '5': 9, '10': 'name'},
    {'1': 'display_name', '3': 3, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'endpoint', '3': 4, '4': 1, '5': 9, '10': 'endpoint'},
    {'1': 'endpoint_host', '3': 5, '4': 1, '5': 9, '10': 'endpointHost'},
    {'1': 'tools', '3': 6, '4': 3, '5': 9, '10': 'tools'},
  ],
};

/// Descriptor for `WebhookEgressDestination`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List webhookEgressDestinationDescriptor = $convert.base64Decode(
    'ChhXZWJob29rRWdyZXNzRGVzdGluYXRpb24SHQoKd2ViaG9va19pZBgBIAEoCVIJd2ViaG9va0'
    'lkEhIKBG5hbWUYAiABKAlSBG5hbWUSIQoMZGlzcGxheV9uYW1lGAMgASgJUgtkaXNwbGF5TmFt'
    'ZRIaCghlbmRwb2ludBgEIAEoCVIIZW5kcG9pbnQSIwoNZW5kcG9pbnRfaG9zdBgFIAEoCVIMZW'
    '5kcG9pbnRIb3N0EhQKBXRvb2xzGAYgAygJUgV0b29scw==');

@$core.Deprecated('Use a2aPeerEgressDestinationDescriptor instead')
const A2aPeerEgressDestination$json = {
  '1': 'A2aPeerEgressDestination',
  '2': [
    {'1': 'peer_id', '3': 1, '4': 1, '5': 9, '10': 'peerId'},
    {'1': 'peer_name', '3': 2, '4': 1, '5': 9, '10': 'peerName'},
    {'1': 'display_name', '3': 3, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'endpoint', '3': 4, '4': 1, '5': 9, '10': 'endpoint'},
    {'1': 'endpoint_host', '3': 5, '4': 1, '5': 9, '10': 'endpointHost'},
    {'1': 'tool_name', '3': 6, '4': 1, '5': 9, '10': 'toolName'},
  ],
};

/// Descriptor for `A2aPeerEgressDestination`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List a2aPeerEgressDestinationDescriptor = $convert.base64Decode(
    'ChhBMmFQZWVyRWdyZXNzRGVzdGluYXRpb24SFwoHcGVlcl9pZBgBIAEoCVIGcGVlcklkEhsKCX'
    'BlZXJfbmFtZRgCIAEoCVIIcGVlck5hbWUSIQoMZGlzcGxheV9uYW1lGAMgASgJUgtkaXNwbGF5'
    'TmFtZRIaCghlbmRwb2ludBgEIAEoCVIIZW5kcG9pbnQSIwoNZW5kcG9pbnRfaG9zdBgFIAEoCV'
    'IMZW5kcG9pbnRIb3N0EhsKCXRvb2xfbmFtZRgGIAEoCVIIdG9vbE5hbWU=');

@$core.Deprecated('Use remoteEgressConsentDescriptor instead')
const RemoteEgressConsent$json = {
  '1': 'RemoteEgressConsent',
  '2': [
    {'1': 'challenge', '3': 1, '4': 1, '5': 9, '10': 'challenge'},
    {
      '1': 'acknowledged_data_categories',
      '3': 2,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.EgressDataCategory',
      '10': 'acknowledgedDataCategories'
    },
    {'1': 'acknowledged', '3': 3, '4': 1, '5': 8, '10': 'acknowledged'},
  ],
};

/// Descriptor for `RemoteEgressConsent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List remoteEgressConsentDescriptor = $convert.base64Decode(
    'ChNSZW1vdGVFZ3Jlc3NDb25zZW50EhwKCWNoYWxsZW5nZRgBIAEoCVIJY2hhbGxlbmdlEl8KHG'
    'Fja25vd2xlZGdlZF9kYXRhX2NhdGVnb3JpZXMYAiADKA4yHS50dXJpbmcudjEuRWdyZXNzRGF0'
    'YUNhdGVnb3J5UhphY2tub3dsZWRnZWREYXRhQ2F0ZWdvcmllcxIiCgxhY2tub3dsZWRnZWQYAy'
    'ABKAhSDGFja25vd2xlZGdlZA==');

@$core.Deprecated('Use runEgressDecisionDescriptor instead')
const RunEgressDecision$json = {
  '1': 'RunEgressDecision',
  '2': [
    {'1': 'decision_id', '3': 1, '4': 1, '5': 9, '10': 'decisionId'},
    {'1': 'version', '3': 2, '4': 1, '5': 5, '10': 'version'},
    {
      '1': 'provider',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ModelProvider',
      '10': 'provider'
    },
    {'1': 'model', '3': 4, '4': 1, '5': 9, '10': 'model'},
    {'1': 'endpoint', '3': 5, '4': 1, '5': 9, '10': 'endpoint'},
    {'1': 'endpoint_host', '3': 6, '4': 1, '5': 9, '10': 'endpointHost'},
    {'1': 'external_agent_id', '3': 7, '4': 1, '5': 9, '10': 'externalAgentId'},
    {
      '1': 'data_categories',
      '3': 8,
      '4': 3,
      '5': 14,
      '6': '.turing.v1.EgressDataCategory',
      '10': 'dataCategories'
    },
    {
      '1': 'consent_granted_at',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'consentGrantedAt'
    },
    {
      '1': 'challenge_fingerprint',
      '3': 10,
      '4': 1,
      '5': 9,
      '10': 'challengeFingerprint'
    },
    {'1': 'selected_tools', '3': 11, '4': 3, '5': 9, '10': 'selectedTools'},
    {
      '1': 'skill_snapshot_fingerprint',
      '3': 12,
      '4': 1,
      '5': 9,
      '10': 'skillSnapshotFingerprint'
    },
    {
      '1': 'recall_applicable',
      '3': 13,
      '4': 1,
      '5': 8,
      '10': 'recallApplicable'
    },
    {
      '1': 'memory_profile_applicable',
      '3': 14,
      '4': 1,
      '5': 8,
      '10': 'memoryProfileApplicable'
    },
    {
      '1': 'external_credential_ref_hash',
      '3': 15,
      '4': 1,
      '5': 9,
      '10': 'externalCredentialRefHash'
    },
    {'1': 'request_digest', '3': 16, '4': 1, '5': 9, '10': 'requestDigest'},
    {
      '1': 'remote_mcp_servers',
      '3': 17,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.RemoteMcpEgressDestination',
      '10': 'remoteMcpServers'
    },
    {
      '1': 'integration_endpoints',
      '3': 18,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.IntegrationEgressDestination',
      '10': 'integrationEndpoints'
    },
    {
      '1': 'memory_snapshot_fingerprint',
      '3': 19,
      '4': 1,
      '5': 9,
      '10': 'memorySnapshotFingerprint'
    },
    {
      '1': 'web_destinations',
      '3': 20,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.WebEgressDestination',
      '10': 'webDestinations'
    },
    {
      '1': 'webhook_endpoints',
      '3': 21,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.WebhookEgressDestination',
      '10': 'webhookEndpoints'
    },
    {
      '1': 'a2a_peers',
      '3': 22,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.A2aPeerEgressDestination',
      '10': 'a2aPeers'
    },
    {
      '1': 'attachment_snapshot_fingerprint',
      '3': 23,
      '4': 1,
      '5': 9,
      '10': 'attachmentSnapshotFingerprint'
    },
    {
      '1': 'image_attachment_count',
      '3': 24,
      '4': 1,
      '5': 5,
      '10': 'imageAttachmentCount'
    },
    {
      '1': 'audio_attachment_count',
      '3': 25,
      '4': 1,
      '5': 5,
      '10': 'audioAttachmentCount'
    },
    {
      '1': 'file_attachment_count',
      '3': 26,
      '4': 1,
      '5': 5,
      '10': 'fileAttachmentCount'
    },
    {'1': 'agent_harness_id', '3': 27, '4': 1, '5': 9, '10': 'agentHarnessId'},
    {
      '1': 'agent_harness_vendor',
      '3': 28,
      '4': 1,
      '5': 9,
      '10': 'agentHarnessVendor'
    },
    {
      '1': 'agent_harness_profile_id',
      '3': 29,
      '4': 1,
      '5': 9,
      '10': 'agentHarnessProfileId'
    },
    {
      '1': 'agent_harness_governance_mode',
      '3': 30,
      '4': 1,
      '5': 9,
      '10': 'agentHarnessGovernanceMode'
    },
    {
      '1': 'agent_harness_ephemeral_session',
      '3': 31,
      '4': 1,
      '5': 8,
      '10': 'agentHarnessEphemeralSession'
    },
    {
      '1': 'agent_harness_mcp_bridge_enabled',
      '3': 32,
      '4': 1,
      '5': 8,
      '10': 'agentHarnessMcpBridgeEnabled'
    },
    {
      '1': 'agent_harness_transport',
      '3': 33,
      '4': 1,
      '5': 9,
      '10': 'agentHarnessTransport'
    },
  ],
};

/// Descriptor for `RunEgressDecision`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List runEgressDecisionDescriptor = $convert.base64Decode(
    'ChFSdW5FZ3Jlc3NEZWNpc2lvbhIfCgtkZWNpc2lvbl9pZBgBIAEoCVIKZGVjaXNpb25JZBIYCg'
    'd2ZXJzaW9uGAIgASgFUgd2ZXJzaW9uEjQKCHByb3ZpZGVyGAMgASgOMhgudHVyaW5nLnYxLk1v'
    'ZGVsUHJvdmlkZXJSCHByb3ZpZGVyEhQKBW1vZGVsGAQgASgJUgVtb2RlbBIaCghlbmRwb2ludB'
    'gFIAEoCVIIZW5kcG9pbnQSIwoNZW5kcG9pbnRfaG9zdBgGIAEoCVIMZW5kcG9pbnRIb3N0EioK'
    'EWV4dGVybmFsX2FnZW50X2lkGAcgASgJUg9leHRlcm5hbEFnZW50SWQSRgoPZGF0YV9jYXRlZ2'
    '9yaWVzGAggAygOMh0udHVyaW5nLnYxLkVncmVzc0RhdGFDYXRlZ29yeVIOZGF0YUNhdGVnb3Jp'
    'ZXMSSAoSY29uc2VudF9ncmFudGVkX2F0GAkgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdG'
    'FtcFIQY29uc2VudEdyYW50ZWRBdBIzChVjaGFsbGVuZ2VfZmluZ2VycHJpbnQYCiABKAlSFGNo'
    'YWxsZW5nZUZpbmdlcnByaW50EiUKDnNlbGVjdGVkX3Rvb2xzGAsgAygJUg1zZWxlY3RlZFRvb2'
    'xzEjwKGnNraWxsX3NuYXBzaG90X2ZpbmdlcnByaW50GAwgASgJUhhza2lsbFNuYXBzaG90Rmlu'
    'Z2VycHJpbnQSKwoRcmVjYWxsX2FwcGxpY2FibGUYDSABKAhSEHJlY2FsbEFwcGxpY2FibGUSOg'
    'oZbWVtb3J5X3Byb2ZpbGVfYXBwbGljYWJsZRgOIAEoCFIXbWVtb3J5UHJvZmlsZUFwcGxpY2Fi'
    'bGUSPwocZXh0ZXJuYWxfY3JlZGVudGlhbF9yZWZfaGFzaBgPIAEoCVIZZXh0ZXJuYWxDcmVkZW'
    '50aWFsUmVmSGFzaBIlCg5yZXF1ZXN0X2RpZ2VzdBgQIAEoCVINcmVxdWVzdERpZ2VzdBJTChJy'
    'ZW1vdGVfbWNwX3NlcnZlcnMYESADKAsyJS50dXJpbmcudjEuUmVtb3RlTWNwRWdyZXNzRGVzdG'
    'luYXRpb25SEHJlbW90ZU1jcFNlcnZlcnMSXAoVaW50ZWdyYXRpb25fZW5kcG9pbnRzGBIgAygL'
    'MicudHVyaW5nLnYxLkludGVncmF0aW9uRWdyZXNzRGVzdGluYXRpb25SFGludGVncmF0aW9uRW'
    '5kcG9pbnRzEj4KG21lbW9yeV9zbmFwc2hvdF9maW5nZXJwcmludBgTIAEoCVIZbWVtb3J5U25h'
    'cHNob3RGaW5nZXJwcmludBJKChB3ZWJfZGVzdGluYXRpb25zGBQgAygLMh8udHVyaW5nLnYxLl'
    'dlYkVncmVzc0Rlc3RpbmF0aW9uUg93ZWJEZXN0aW5hdGlvbnMSUAoRd2ViaG9va19lbmRwb2lu'
    'dHMYFSADKAsyIy50dXJpbmcudjEuV2ViaG9va0VncmVzc0Rlc3RpbmF0aW9uUhB3ZWJob29rRW'
    '5kcG9pbnRzEkAKCWEyYV9wZWVycxgWIAMoCzIjLnR1cmluZy52MS5BMmFQZWVyRWdyZXNzRGVz'
    'dGluYXRpb25SCGEyYVBlZXJzEkYKH2F0dGFjaG1lbnRfc25hcHNob3RfZmluZ2VycHJpbnQYFy'
    'ABKAlSHWF0dGFjaG1lbnRTbmFwc2hvdEZpbmdlcnByaW50EjQKFmltYWdlX2F0dGFjaG1lbnRf'
    'Y291bnQYGCABKAVSFGltYWdlQXR0YWNobWVudENvdW50EjQKFmF1ZGlvX2F0dGFjaG1lbnRfY2'
    '91bnQYGSABKAVSFGF1ZGlvQXR0YWNobWVudENvdW50EjIKFWZpbGVfYXR0YWNobWVudF9jb3Vu'
    'dBgaIAEoBVITZmlsZUF0dGFjaG1lbnRDb3VudBIoChBhZ2VudF9oYXJuZXNzX2lkGBsgASgJUg'
    '5hZ2VudEhhcm5lc3NJZBIwChRhZ2VudF9oYXJuZXNzX3ZlbmRvchgcIAEoCVISYWdlbnRIYXJu'
    'ZXNzVmVuZG9yEjcKGGFnZW50X2hhcm5lc3NfcHJvZmlsZV9pZBgdIAEoCVIVYWdlbnRIYXJuZX'
    'NzUHJvZmlsZUlkEkEKHWFnZW50X2hhcm5lc3NfZ292ZXJuYW5jZV9tb2RlGB4gASgJUhphZ2Vu'
    'dEhhcm5lc3NHb3Zlcm5hbmNlTW9kZRJFCh9hZ2VudF9oYXJuZXNzX2VwaGVtZXJhbF9zZXNzaW'
    '9uGB8gASgIUhxhZ2VudEhhcm5lc3NFcGhlbWVyYWxTZXNzaW9uEkYKIGFnZW50X2hhcm5lc3Nf'
    'bWNwX2JyaWRnZV9lbmFibGVkGCAgASgIUhxhZ2VudEhhcm5lc3NNY3BCcmlkZ2VFbmFibGVkEj'
    'YKF2FnZW50X2hhcm5lc3NfdHJhbnNwb3J0GCEgASgJUhVhZ2VudEhhcm5lc3NUcmFuc3BvcnQ=');

@$core.Deprecated('Use agentDescriptorDescriptor instead')
const AgentDescriptor$json = {
  '1': 'AgentDescriptor',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 14, '6': '.turing.v1.AgentId', '10': 'id'},
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'available', '3': 3, '4': 1, '5': 8, '10': 'available'},
  ],
};

/// Descriptor for `AgentDescriptor`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List agentDescriptorDescriptor = $convert.base64Decode(
    'Cg9BZ2VudERlc2NyaXB0b3ISIgoCaWQYASABKA4yEi50dXJpbmcudjEuQWdlbnRJZFICaWQSIQ'
    'oMZGlzcGxheV9uYW1lGAIgASgJUgtkaXNwbGF5TmFtZRIcCglhdmFpbGFibGUYAyABKAhSCWF2'
    'YWlsYWJsZQ==');

@$core.Deprecated('Use transcriptItemDescriptor instead')
const TranscriptItem$json = {
  '1': 'TranscriptItem',
  '2': [
    {
      '1': 'kind',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.TranscriptItemKind',
      '10': 'kind'
    },
    {'1': 'event_sequence', '3': 2, '4': 1, '5': 3, '10': 'eventSequence'},
    {
      '1': 'last_event_sequence',
      '3': 3,
      '4': 1,
      '5': 3,
      '10': 'lastEventSequence'
    },
    {
      '1': 'created_at',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {'1': 'text', '3': 5, '4': 1, '5': 9, '10': 'text'},
    {'1': 'tool_call_id', '3': 6, '4': 1, '5': 9, '10': 'toolCallId'},
    {'1': 'tool_name', '3': 7, '4': 1, '5': 9, '10': 'toolName'},
    {'1': 'server_name', '3': 8, '4': 1, '5': 9, '10': 'serverName'},
    {
      '1': 'tool_status',
      '3': 9,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.TranscriptToolStatus',
      '10': 'toolStatus'
    },
    {'1': 'tool_category', '3': 10, '4': 1, '5': 9, '10': 'toolCategory'},
    {'1': 'notice_note', '3': 11, '4': 1, '5': 9, '10': 'noticeNote'},
    {'1': 'notice_category', '3': 12, '4': 1, '5': 9, '10': 'noticeCategory'},
    {'1': 'notice_attempt', '3': 13, '4': 1, '5': 5, '10': 'noticeAttempt'},
    {
      '1': 'notice_max_attempts',
      '3': 14,
      '4': 1,
      '5': 5,
      '10': 'noticeMaxAttempts'
    },
    {
      '1': 'notice_state_version',
      '3': 15,
      '4': 1,
      '5': 3,
      '10': 'noticeStateVersion'
    },
    {'1': 'approval_id', '3': 16, '4': 1, '5': 9, '10': 'approvalId'},
    {
      '1': 'approval_tool_call_id',
      '3': 17,
      '4': 1,
      '5': 9,
      '10': 'approvalToolCallId'
    },
    {
      '1': 'approval_tool_name',
      '3': 18,
      '4': 1,
      '5': 9,
      '10': 'approvalToolName'
    },
    {
      '1': 'approval_status',
      '3': 19,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.TranscriptApprovalStatus',
      '10': 'approvalStatus'
    },
  ],
};

/// Descriptor for `TranscriptItem`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List transcriptItemDescriptor = $convert.base64Decode(
    'Cg5UcmFuc2NyaXB0SXRlbRIxCgRraW5kGAEgASgOMh0udHVyaW5nLnYxLlRyYW5zY3JpcHRJdG'
    'VtS2luZFIEa2luZBIlCg5ldmVudF9zZXF1ZW5jZRgCIAEoA1INZXZlbnRTZXF1ZW5jZRIuChNs'
    'YXN0X2V2ZW50X3NlcXVlbmNlGAMgASgDUhFsYXN0RXZlbnRTZXF1ZW5jZRI5CgpjcmVhdGVkX2'
    'F0GAQgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJY3JlYXRlZEF0EhIKBHRleHQY'
    'BSABKAlSBHRleHQSIAoMdG9vbF9jYWxsX2lkGAYgASgJUgp0b29sQ2FsbElkEhsKCXRvb2xfbm'
    'FtZRgHIAEoCVIIdG9vbE5hbWUSHwoLc2VydmVyX25hbWUYCCABKAlSCnNlcnZlck5hbWUSQAoL'
    'dG9vbF9zdGF0dXMYCSABKA4yHy50dXJpbmcudjEuVHJhbnNjcmlwdFRvb2xTdGF0dXNSCnRvb2'
    'xTdGF0dXMSIwoNdG9vbF9jYXRlZ29yeRgKIAEoCVIMdG9vbENhdGVnb3J5Eh8KC25vdGljZV9u'
    'b3RlGAsgASgJUgpub3RpY2VOb3RlEicKD25vdGljZV9jYXRlZ29yeRgMIAEoCVIObm90aWNlQ2'
    'F0ZWdvcnkSJQoObm90aWNlX2F0dGVtcHQYDSABKAVSDW5vdGljZUF0dGVtcHQSLgoTbm90aWNl'
    'X21heF9hdHRlbXB0cxgOIAEoBVIRbm90aWNlTWF4QXR0ZW1wdHMSMAoUbm90aWNlX3N0YXRlX3'
    'ZlcnNpb24YDyABKANSEm5vdGljZVN0YXRlVmVyc2lvbhIfCgthcHByb3ZhbF9pZBgQIAEoCVIK'
    'YXBwcm92YWxJZBIxChVhcHByb3ZhbF90b29sX2NhbGxfaWQYESABKAlSEmFwcHJvdmFsVG9vbE'
    'NhbGxJZBIsChJhcHByb3ZhbF90b29sX25hbWUYEiABKAlSEGFwcHJvdmFsVG9vbE5hbWUSTAoP'
    'YXBwcm92YWxfc3RhdHVzGBMgASgOMiMudHVyaW5nLnYxLlRyYW5zY3JpcHRBcHByb3ZhbFN0YX'
    'R1c1IOYXBwcm92YWxTdGF0dXM=');

@$core.Deprecated('Use messageDescriptor instead')
const Message$json = {
  '1': 'Message',
  '2': [
    {'1': 'message_id', '3': 1, '4': 1, '5': 9, '10': 'messageId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'run_id', '3': 3, '4': 1, '5': 9, '10': 'runId'},
    {
      '1': 'role',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MessageRole',
      '10': 'role'
    },
    {'1': 'content', '3': 5, '4': 1, '5': 9, '10': 'content'},
    {'1': 'content_type', '3': 6, '4': 1, '5': 9, '10': 'contentType'},
    {'1': 'sequence', '3': 7, '4': 1, '5': 3, '10': 'sequence'},
    {
      '1': 'created_at',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'run_state',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.RunState',
      '10': 'runState'
    },
    {'1': 'event_sequence', '3': 10, '4': 1, '5': 3, '10': 'eventSequence'},
    {
      '1': 'transcript_items',
      '3': 11,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.TranscriptItem',
      '10': 'transcriptItems'
    },
    {
      '1': 'attachments',
      '3': 12,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.AttachmentSummary',
      '10': 'attachments'
    },
  ],
};

/// Descriptor for `Message`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List messageDescriptor = $convert.base64Decode(
    'CgdNZXNzYWdlEh0KCm1lc3NhZ2VfaWQYASABKAlSCW1lc3NhZ2VJZBIdCgpzZXNzaW9uX2lkGA'
    'IgASgJUglzZXNzaW9uSWQSFQoGcnVuX2lkGAMgASgJUgVydW5JZBIqCgRyb2xlGAQgASgOMhYu'
    'dHVyaW5nLnYxLk1lc3NhZ2VSb2xlUgRyb2xlEhgKB2NvbnRlbnQYBSABKAlSB2NvbnRlbnQSIQ'
    'oMY29udGVudF90eXBlGAYgASgJUgtjb250ZW50VHlwZRIaCghzZXF1ZW5jZRgHIAEoA1IIc2Vx'
    'dWVuY2USOQoKY3JlYXRlZF9hdBgIIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBSCW'
    'NyZWF0ZWRBdBIwCglydW5fc3RhdGUYCSABKAsyEy50dXJpbmcudjEuUnVuU3RhdGVSCHJ1blN0'
    'YXRlEiUKDmV2ZW50X3NlcXVlbmNlGAogASgDUg1ldmVudFNlcXVlbmNlEkQKEHRyYW5zY3JpcH'
    'RfaXRlbXMYCyADKAsyGS50dXJpbmcudjEuVHJhbnNjcmlwdEl0ZW1SD3RyYW5zY3JpcHRJdGVt'
    'cxI+CgthdHRhY2htZW50cxgMIAMoCzIcLnR1cmluZy52MS5BdHRhY2htZW50U3VtbWFyeVILYX'
    'R0YWNobWVudHM=');

@$core.Deprecated('Use attachmentSummaryDescriptor instead')
const AttachmentSummary$json = {
  '1': 'AttachmentSummary',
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
  ],
};

/// Descriptor for `AttachmentSummary`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List attachmentSummaryDescriptor = $convert.base64Decode(
    'ChFBdHRhY2htZW50U3VtbWFyeRIjCg1hdHRhY2htZW50X2lkGAEgASgJUgxhdHRhY2htZW50SW'
    'QSEgoEa2luZBgCIAEoCVIEa2luZBIbCgltaW1lX3R5cGUYAyABKAlSCG1pbWVUeXBlEiEKDGRp'
    'c3BsYXlfbmFtZRgEIAEoCVILZGlzcGxheU5hbWUSHQoKc2l6ZV9ieXRlcxgFIAEoA1IJc2l6ZU'
    'J5dGVzEhYKBnNoYTI1NhgGIAEoCVIGc2hhMjU2EhQKBXdpZHRoGAcgASgFUgV3aWR0aBIWCgZo'
    'ZWlnaHQYCCABKAVSBmhlaWdodBIeCgp0cmFuc2NyaXB0GAkgASgJUgp0cmFuc2NyaXB0EisKEW'
    '1ldGFkYXRhX3N0cmlwcGVkGAogASgIUhBtZXRhZGF0YVN0cmlwcGVk');
