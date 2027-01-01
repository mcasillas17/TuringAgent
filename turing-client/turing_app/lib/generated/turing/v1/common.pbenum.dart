// This is a generated file - do not edit.
//
// Generated from turing/v1/common.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

class AgentId extends $pb.ProtobufEnum {
  static const AgentId AGENT_ID_UNSPECIFIED =
      AgentId._(0, _omitEnumNames ? '' : 'AGENT_ID_UNSPECIFIED');
  static const AgentId AGENT_ID_GENERAL_ASSISTANT =
      AgentId._(1, _omitEnumNames ? '' : 'AGENT_ID_GENERAL_ASSISTANT');

  static const $core.List<AgentId> values = <AgentId>[
    AGENT_ID_UNSPECIFIED,
    AGENT_ID_GENERAL_ASSISTANT,
  ];

  static final $core.List<AgentId?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 1);
  static AgentId? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const AgentId._(super.value, super.name);
}

class ModelProvider extends $pb.ProtobufEnum {
  static const ModelProvider MODEL_PROVIDER_UNSPECIFIED =
      ModelProvider._(0, _omitEnumNames ? '' : 'MODEL_PROVIDER_UNSPECIFIED');

  /// The local route on this machine, whichever engine serves it: Ollama or an
  /// OpenAI-compatible server. Named before other engines existed; the name is
  /// kept because the wire value and stored identity cannot change.
  static const ModelProvider MODEL_PROVIDER_OLLAMA =
      ModelProvider._(1, _omitEnumNames ? '' : 'MODEL_PROVIDER_OLLAMA');
  static const ModelProvider MODEL_PROVIDER_OPENAI_COMPATIBLE = ModelProvider._(
      2, _omitEnumNames ? '' : 'MODEL_PROVIDER_OPENAI_COMPATIBLE');

  static const $core.List<ModelProvider> values = <ModelProvider>[
    MODEL_PROVIDER_UNSPECIFIED,
    MODEL_PROVIDER_OLLAMA,
    MODEL_PROVIDER_OPENAI_COMPATIBLE,
  ];

  static final $core.List<ModelProvider?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static ModelProvider? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ModelProvider._(super.value, super.name);
}

class EgressDataCategory extends $pb.ProtobufEnum {
  static const EgressDataCategory EGRESS_DATA_CATEGORY_UNSPECIFIED =
      EgressDataCategory._(
          0, _omitEnumNames ? '' : 'EGRESS_DATA_CATEGORY_UNSPECIFIED');
  static const EgressDataCategory EGRESS_DATA_CATEGORY_CURRENT_MESSAGE =
      EgressDataCategory._(
          1, _omitEnumNames ? '' : 'EGRESS_DATA_CATEGORY_CURRENT_MESSAGE');
  static const EgressDataCategory EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY =
      EgressDataCategory._(
          2, _omitEnumNames ? '' : 'EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY');
  static const EgressDataCategory EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL =
      EgressDataCategory._(
          3, _omitEnumNames ? '' : 'EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL');
  static const EgressDataCategory EGRESS_DATA_CATEGORY_MEMORY_PROFILE =
      EgressDataCategory._(
          4, _omitEnumNames ? '' : 'EGRESS_DATA_CATEGORY_MEMORY_PROFILE');
  static const EgressDataCategory EGRESS_DATA_CATEGORY_SKILL_CONTENT =
      EgressDataCategory._(
          5, _omitEnumNames ? '' : 'EGRESS_DATA_CATEGORY_SKILL_CONTENT');
  static const EgressDataCategory EGRESS_DATA_CATEGORY_TOOL_SCHEMAS =
      EgressDataCategory._(
          6, _omitEnumNames ? '' : 'EGRESS_DATA_CATEGORY_TOOL_SCHEMAS');
  static const EgressDataCategory EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS =
      EgressDataCategory._(
          7, _omitEnumNames ? '' : 'EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS');
  static const EgressDataCategory EGRESS_DATA_CATEGORY_TOOL_RESULTS =
      EgressDataCategory._(
          8, _omitEnumNames ? '' : 'EGRESS_DATA_CATEGORY_TOOL_RESULTS');
  static const EgressDataCategory EGRESS_DATA_CATEGORY_ATTACHMENTS =
      EgressDataCategory._(
          9, _omitEnumNames ? '' : 'EGRESS_DATA_CATEGORY_ATTACHMENTS');
  static const EgressDataCategory EGRESS_DATA_CATEGORY_IMAGES =
      EgressDataCategory._(
          10, _omitEnumNames ? '' : 'EGRESS_DATA_CATEGORY_IMAGES');
  static const EgressDataCategory EGRESS_DATA_CATEGORY_AUDIO =
      EgressDataCategory._(
          11, _omitEnumNames ? '' : 'EGRESS_DATA_CATEGORY_AUDIO');
  static const EgressDataCategory EGRESS_DATA_CATEGORY_FILES =
      EgressDataCategory._(
          12, _omitEnumNames ? '' : 'EGRESS_DATA_CATEGORY_FILES');

  static const $core.List<EgressDataCategory> values = <EgressDataCategory>[
    EGRESS_DATA_CATEGORY_UNSPECIFIED,
    EGRESS_DATA_CATEGORY_CURRENT_MESSAGE,
    EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY,
    EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL,
    EGRESS_DATA_CATEGORY_MEMORY_PROFILE,
    EGRESS_DATA_CATEGORY_SKILL_CONTENT,
    EGRESS_DATA_CATEGORY_TOOL_SCHEMAS,
    EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
    EGRESS_DATA_CATEGORY_TOOL_RESULTS,
    EGRESS_DATA_CATEGORY_ATTACHMENTS,
    EGRESS_DATA_CATEGORY_IMAGES,
    EGRESS_DATA_CATEGORY_AUDIO,
    EGRESS_DATA_CATEGORY_FILES,
  ];

  static final $core.List<EgressDataCategory?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 12);
  static EgressDataCategory? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const EgressDataCategory._(super.value, super.name);
}

/// The vault's shelves. A tier is the unit a user turns on or off, so the
/// disclosure and the settings surface name the same vocabulary.
class MemoryTier extends $pb.ProtobufEnum {
  static const MemoryTier MEMORY_TIER_UNSPECIFIED =
      MemoryTier._(0, _omitEnumNames ? '' : 'MEMORY_TIER_UNSPECIFIED');
  static const MemoryTier MEMORY_TIER_PERSONA =
      MemoryTier._(1, _omitEnumNames ? '' : 'MEMORY_TIER_PERSONA');
  static const MemoryTier MEMORY_TIER_PROFILE =
      MemoryTier._(2, _omitEnumNames ? '' : 'MEMORY_TIER_PROFILE');
  static const MemoryTier MEMORY_TIER_BELIEF =
      MemoryTier._(3, _omitEnumNames ? '' : 'MEMORY_TIER_BELIEF');
  static const MemoryTier MEMORY_TIER_NOTE =
      MemoryTier._(4, _omitEnumNames ? '' : 'MEMORY_TIER_NOTE');

  static const $core.List<MemoryTier> values = <MemoryTier>[
    MEMORY_TIER_UNSPECIFIED,
    MEMORY_TIER_PERSONA,
    MEMORY_TIER_PROFILE,
    MEMORY_TIER_BELIEF,
    MEMORY_TIER_NOTE,
  ];

  static final $core.List<MemoryTier?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static MemoryTier? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const MemoryTier._(super.value, super.name);
}

/// Where a memory item may travel. Unspecified fails closed to local_only.
class MemorySensitivity extends $pb.ProtobufEnum {
  static const MemorySensitivity MEMORY_SENSITIVITY_UNSPECIFIED =
      MemorySensitivity._(
          0, _omitEnumNames ? '' : 'MEMORY_SENSITIVITY_UNSPECIFIED');
  static const MemorySensitivity MEMORY_SENSITIVITY_LOCAL_ONLY =
      MemorySensitivity._(
          1, _omitEnumNames ? '' : 'MEMORY_SENSITIVITY_LOCAL_ONLY');
  static const MemorySensitivity MEMORY_SENSITIVITY_REMOTE_OK =
      MemorySensitivity._(
          2, _omitEnumNames ? '' : 'MEMORY_SENSITIVITY_REMOTE_OK');
  static const MemorySensitivity MEMORY_SENSITIVITY_AGENT_SHAREABLE =
      MemorySensitivity._(
          3, _omitEnumNames ? '' : 'MEMORY_SENSITIVITY_AGENT_SHAREABLE');

  static const $core.List<MemorySensitivity> values = <MemorySensitivity>[
    MEMORY_SENSITIVITY_UNSPECIFIED,
    MEMORY_SENSITIVITY_LOCAL_ONLY,
    MEMORY_SENSITIVITY_REMOTE_OK,
    MEMORY_SENSITIVITY_AGENT_SHAREABLE,
  ];

  static final $core.List<MemorySensitivity?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static MemorySensitivity? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const MemorySensitivity._(super.value, super.name);
}

class RoutingRequirementKind extends $pb.ProtobufEnum {
  static const RoutingRequirementKind ROUTING_REQUIREMENT_KIND_UNSPECIFIED =
      RoutingRequirementKind._(
          0, _omitEnumNames ? '' : 'ROUTING_REQUIREMENT_KIND_UNSPECIFIED');
  static const RoutingRequirementKind ROUTING_REQUIREMENT_KIND_PROVIDER =
      RoutingRequirementKind._(
          1, _omitEnumNames ? '' : 'ROUTING_REQUIREMENT_KIND_PROVIDER');
  static const RoutingRequirementKind ROUTING_REQUIREMENT_KIND_MODEL =
      RoutingRequirementKind._(
          2, _omitEnumNames ? '' : 'ROUTING_REQUIREMENT_KIND_MODEL');
  static const RoutingRequirementKind ROUTING_REQUIREMENT_KIND_CONTEXT =
      RoutingRequirementKind._(
          3, _omitEnumNames ? '' : 'ROUTING_REQUIREMENT_KIND_CONTEXT');
  static const RoutingRequirementKind ROUTING_REQUIREMENT_KIND_TOOL =
      RoutingRequirementKind._(
          4, _omitEnumNames ? '' : 'ROUTING_REQUIREMENT_KIND_TOOL');
  static const RoutingRequirementKind ROUTING_REQUIREMENT_KIND_AGENT =
      RoutingRequirementKind._(
          5, _omitEnumNames ? '' : 'ROUTING_REQUIREMENT_KIND_AGENT');
  static const RoutingRequirementKind ROUTING_REQUIREMENT_KIND_CAPACITY =
      RoutingRequirementKind._(
          6, _omitEnumNames ? '' : 'ROUTING_REQUIREMENT_KIND_CAPACITY');
  static const RoutingRequirementKind
      ROUTING_REQUIREMENT_KIND_EXTERNAL_AGENT_CREDENTIAL =
      RoutingRequirementKind._(
          7,
          _omitEnumNames
              ? ''
              : 'ROUTING_REQUIREMENT_KIND_EXTERNAL_AGENT_CREDENTIAL');
  static const RoutingRequirementKind ROUTING_REQUIREMENT_KIND_VISION =
      RoutingRequirementKind._(
          8, _omitEnumNames ? '' : 'ROUTING_REQUIREMENT_KIND_VISION');
  static const RoutingRequirementKind ROUTING_REQUIREMENT_KIND_ATTACHMENTS =
      RoutingRequirementKind._(
          9, _omitEnumNames ? '' : 'ROUTING_REQUIREMENT_KIND_ATTACHMENTS');
  static const RoutingRequirementKind ROUTING_REQUIREMENT_KIND_MODALITY =
      RoutingRequirementKind._(
          10, _omitEnumNames ? '' : 'ROUTING_REQUIREMENT_KIND_MODALITY');
  static const RoutingRequirementKind ROUTING_REQUIREMENT_KIND_TOOL_CALLING =
      RoutingRequirementKind._(
          11, _omitEnumNames ? '' : 'ROUTING_REQUIREMENT_KIND_TOOL_CALLING');
  static const RoutingRequirementKind ROUTING_REQUIREMENT_KIND_REASONING =
      RoutingRequirementKind._(
          12, _omitEnumNames ? '' : 'ROUTING_REQUIREMENT_KIND_REASONING');
  static const RoutingRequirementKind ROUTING_REQUIREMENT_KIND_MAX_OUTPUT =
      RoutingRequirementKind._(
          13, _omitEnumNames ? '' : 'ROUTING_REQUIREMENT_KIND_MAX_OUTPUT');
  static const RoutingRequirementKind ROUTING_REQUIREMENT_KIND_LOCAL_ENGINE =
      RoutingRequirementKind._(
          14, _omitEnumNames ? '' : 'ROUTING_REQUIREMENT_KIND_LOCAL_ENGINE');
  static const RoutingRequirementKind ROUTING_REQUIREMENT_KIND_AGENT_HARNESS =
      RoutingRequirementKind._(
          15, _omitEnumNames ? '' : 'ROUTING_REQUIREMENT_KIND_AGENT_HARNESS');

  static const $core.List<RoutingRequirementKind> values =
      <RoutingRequirementKind>[
    ROUTING_REQUIREMENT_KIND_UNSPECIFIED,
    ROUTING_REQUIREMENT_KIND_PROVIDER,
    ROUTING_REQUIREMENT_KIND_MODEL,
    ROUTING_REQUIREMENT_KIND_CONTEXT,
    ROUTING_REQUIREMENT_KIND_TOOL,
    ROUTING_REQUIREMENT_KIND_AGENT,
    ROUTING_REQUIREMENT_KIND_CAPACITY,
    ROUTING_REQUIREMENT_KIND_EXTERNAL_AGENT_CREDENTIAL,
    ROUTING_REQUIREMENT_KIND_VISION,
    ROUTING_REQUIREMENT_KIND_ATTACHMENTS,
    ROUTING_REQUIREMENT_KIND_MODALITY,
    ROUTING_REQUIREMENT_KIND_TOOL_CALLING,
    ROUTING_REQUIREMENT_KIND_REASONING,
    ROUTING_REQUIREMENT_KIND_MAX_OUTPUT,
    ROUTING_REQUIREMENT_KIND_LOCAL_ENGINE,
    ROUTING_REQUIREMENT_KIND_AGENT_HARNESS,
  ];

  static final $core.List<RoutingRequirementKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 15);
  static RoutingRequirementKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const RoutingRequirementKind._(super.value, super.name);
}

/// Closed kind for a local inference engine on this machine. Every local engine
/// runs under MODEL_PROVIDER_OLLAMA for wire/storage compatibility and stays on
/// this machine with zero remote egress.
class LocalEngineKind extends $pb.ProtobufEnum {
  static const LocalEngineKind LOCAL_ENGINE_KIND_UNSPECIFIED =
      LocalEngineKind._(
          0, _omitEnumNames ? '' : 'LOCAL_ENGINE_KIND_UNSPECIFIED');
  static const LocalEngineKind LOCAL_ENGINE_KIND_OLLAMA =
      LocalEngineKind._(1, _omitEnumNames ? '' : 'LOCAL_ENGINE_KIND_OLLAMA');
  static const LocalEngineKind LOCAL_ENGINE_KIND_DS4 =
      LocalEngineKind._(2, _omitEnumNames ? '' : 'LOCAL_ENGINE_KIND_DS4');
  static const LocalEngineKind LOCAL_ENGINE_KIND_OPENAI_COMPATIBLE =
      LocalEngineKind._(
          3, _omitEnumNames ? '' : 'LOCAL_ENGINE_KIND_OPENAI_COMPATIBLE');

  static const $core.List<LocalEngineKind> values = <LocalEngineKind>[
    LOCAL_ENGINE_KIND_UNSPECIFIED,
    LOCAL_ENGINE_KIND_OLLAMA,
    LOCAL_ENGINE_KIND_DS4,
    LOCAL_ENGINE_KIND_OPENAI_COMPATIBLE,
  ];

  static final $core.List<LocalEngineKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static LocalEngineKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const LocalEngineKind._(super.value, super.name);
}

/// Input/output modalities a provider model can accept (PROV-002).
class ModelModality extends $pb.ProtobufEnum {
  static const ModelModality MODEL_MODALITY_UNSPECIFIED =
      ModelModality._(0, _omitEnumNames ? '' : 'MODEL_MODALITY_UNSPECIFIED');
  static const ModelModality MODEL_MODALITY_TEXT =
      ModelModality._(1, _omitEnumNames ? '' : 'MODEL_MODALITY_TEXT');
  static const ModelModality MODEL_MODALITY_VISION =
      ModelModality._(2, _omitEnumNames ? '' : 'MODEL_MODALITY_VISION');
  static const ModelModality MODEL_MODALITY_AUDIO =
      ModelModality._(3, _omitEnumNames ? '' : 'MODEL_MODALITY_AUDIO');

  static const $core.List<ModelModality> values = <ModelModality>[
    MODEL_MODALITY_UNSPECIFIED,
    MODEL_MODALITY_TEXT,
    MODEL_MODALITY_VISION,
    MODEL_MODALITY_AUDIO,
  ];

  static final $core.List<ModelModality?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static ModelModality? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ModelModality._(super.value, super.name);
}

/// Where a versioned provider capability record came from (PROV-002).
class CapabilitySource extends $pb.ProtobufEnum {
  static const CapabilitySource CAPABILITY_SOURCE_UNSPECIFIED =
      CapabilitySource._(
          0, _omitEnumNames ? '' : 'CAPABILITY_SOURCE_UNSPECIFIED');
  static const CapabilitySource CAPABILITY_SOURCE_CONFIG =
      CapabilitySource._(1, _omitEnumNames ? '' : 'CAPABILITY_SOURCE_CONFIG');
  static const CapabilitySource CAPABILITY_SOURCE_DISCOVERED =
      CapabilitySource._(
          2, _omitEnumNames ? '' : 'CAPABILITY_SOURCE_DISCOVERED');
  static const CapabilitySource CAPABILITY_SOURCE_FALLBACK =
      CapabilitySource._(3, _omitEnumNames ? '' : 'CAPABILITY_SOURCE_FALLBACK');

  static const $core.List<CapabilitySource> values = <CapabilitySource>[
    CAPABILITY_SOURCE_UNSPECIFIED,
    CAPABILITY_SOURCE_CONFIG,
    CAPABILITY_SOURCE_DISCOVERED,
    CAPABILITY_SOURCE_FALLBACK,
  ];

  static final $core.List<CapabilitySource?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static CapabilitySource? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const CapabilitySource._(super.value, super.name);
}

/// Provider-neutral reasoning effort selector (PROV-002).
class ReasoningEffort extends $pb.ProtobufEnum {
  static const ReasoningEffort REASONING_EFFORT_UNSPECIFIED = ReasoningEffort._(
      0, _omitEnumNames ? '' : 'REASONING_EFFORT_UNSPECIFIED');
  static const ReasoningEffort REASONING_EFFORT_NONE =
      ReasoningEffort._(1, _omitEnumNames ? '' : 'REASONING_EFFORT_NONE');
  static const ReasoningEffort REASONING_EFFORT_LOW =
      ReasoningEffort._(2, _omitEnumNames ? '' : 'REASONING_EFFORT_LOW');
  static const ReasoningEffort REASONING_EFFORT_MEDIUM =
      ReasoningEffort._(3, _omitEnumNames ? '' : 'REASONING_EFFORT_MEDIUM');
  static const ReasoningEffort REASONING_EFFORT_HIGH =
      ReasoningEffort._(4, _omitEnumNames ? '' : 'REASONING_EFFORT_HIGH');

  static const $core.List<ReasoningEffort> values = <ReasoningEffort>[
    REASONING_EFFORT_UNSPECIFIED,
    REASONING_EFFORT_NONE,
    REASONING_EFFORT_LOW,
    REASONING_EFFORT_MEDIUM,
    REASONING_EFFORT_HIGH,
  ];

  static final $core.List<ReasoningEffort?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static ReasoningEffort? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ReasoningEffort._(super.value, super.name);
}

class MessageRole extends $pb.ProtobufEnum {
  static const MessageRole MESSAGE_ROLE_UNSPECIFIED =
      MessageRole._(0, _omitEnumNames ? '' : 'MESSAGE_ROLE_UNSPECIFIED');
  static const MessageRole MESSAGE_ROLE_SYSTEM =
      MessageRole._(1, _omitEnumNames ? '' : 'MESSAGE_ROLE_SYSTEM');
  static const MessageRole MESSAGE_ROLE_USER =
      MessageRole._(2, _omitEnumNames ? '' : 'MESSAGE_ROLE_USER');
  static const MessageRole MESSAGE_ROLE_ASSISTANT =
      MessageRole._(3, _omitEnumNames ? '' : 'MESSAGE_ROLE_ASSISTANT');
  static const MessageRole MESSAGE_ROLE_TOOL =
      MessageRole._(4, _omitEnumNames ? '' : 'MESSAGE_ROLE_TOOL');

  static const $core.List<MessageRole> values = <MessageRole>[
    MESSAGE_ROLE_UNSPECIFIED,
    MESSAGE_ROLE_SYSTEM,
    MESSAGE_ROLE_USER,
    MESSAGE_ROLE_ASSISTANT,
    MESSAGE_ROLE_TOOL,
  ];

  static final $core.List<MessageRole?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static MessageRole? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const MessageRole._(super.value, super.name);
}

class ToolPolicy extends $pb.ProtobufEnum {
  static const ToolPolicy TOOL_POLICY_UNSPECIFIED =
      ToolPolicy._(0, _omitEnumNames ? '' : 'TOOL_POLICY_UNSPECIFIED');
  static const ToolPolicy TOOL_POLICY_SAFE =
      ToolPolicy._(1, _omitEnumNames ? '' : 'TOOL_POLICY_SAFE');
  static const ToolPolicy TOOL_POLICY_APPROVAL_REQUIRED =
      ToolPolicy._(2, _omitEnumNames ? '' : 'TOOL_POLICY_APPROVAL_REQUIRED');
  static const ToolPolicy TOOL_POLICY_DISABLED =
      ToolPolicy._(3, _omitEnumNames ? '' : 'TOOL_POLICY_DISABLED');

  static const $core.List<ToolPolicy> values = <ToolPolicy>[
    TOOL_POLICY_UNSPECIFIED,
    TOOL_POLICY_SAFE,
    TOOL_POLICY_APPROVAL_REQUIRED,
    TOOL_POLICY_DISABLED,
  ];

  static final $core.List<ToolPolicy?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static ToolPolicy? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ToolPolicy._(super.value, super.name);
}

/// Legacy run status. Superseded for durable public outcome snapshots by
/// RunLifecycle, which adds recovering plus explicit unspecified/unknown
/// handling. Retained and unrenumbered: existing clients and stored payloads
/// still read these numbers.
class RunStatus extends $pb.ProtobufEnum {
  static const RunStatus RUN_STATUS_UNSPECIFIED =
      RunStatus._(0, _omitEnumNames ? '' : 'RUN_STATUS_UNSPECIFIED');
  static const RunStatus RUN_STATUS_QUEUED =
      RunStatus._(1, _omitEnumNames ? '' : 'RUN_STATUS_QUEUED');
  static const RunStatus RUN_STATUS_RUNNING =
      RunStatus._(2, _omitEnumNames ? '' : 'RUN_STATUS_RUNNING');
  static const RunStatus RUN_STATUS_WAITING_APPROVAL =
      RunStatus._(3, _omitEnumNames ? '' : 'RUN_STATUS_WAITING_APPROVAL');
  static const RunStatus RUN_STATUS_COMPLETED =
      RunStatus._(4, _omitEnumNames ? '' : 'RUN_STATUS_COMPLETED');
  static const RunStatus RUN_STATUS_FAILED =
      RunStatus._(5, _omitEnumNames ? '' : 'RUN_STATUS_FAILED');
  static const RunStatus RUN_STATUS_CANCELLED =
      RunStatus._(6, _omitEnumNames ? '' : 'RUN_STATUS_CANCELLED');

  static const $core.List<RunStatus> values = <RunStatus>[
    RUN_STATUS_UNSPECIFIED,
    RUN_STATUS_QUEUED,
    RUN_STATUS_RUNNING,
    RUN_STATUS_WAITING_APPROVAL,
    RUN_STATUS_COMPLETED,
    RUN_STATUS_FAILED,
    RUN_STATUS_CANCELLED,
  ];

  static final $core.List<RunStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 6);
  static RunStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const RunStatus._(super.value, super.name);
}

/// The authoritative public phase of a run. UNSPECIFIED means the field was
/// absent on the wire and UNKNOWN stands for a phase a newer server introduced
/// that this reader cannot name, so neither is ever treated as a real phase;
/// TUR-009 itself never persists or emits UNKNOWN. Terminal phases (completed,
/// failed, cancelled) are immutable. Recovering is durable and observable: while
/// worker ownership is uncertain, both reopen and live streaming show recovering
/// rather than running.
class RunLifecycle extends $pb.ProtobufEnum {
  static const RunLifecycle RUN_LIFECYCLE_UNSPECIFIED =
      RunLifecycle._(0, _omitEnumNames ? '' : 'RUN_LIFECYCLE_UNSPECIFIED');
  static const RunLifecycle RUN_LIFECYCLE_UNKNOWN =
      RunLifecycle._(1, _omitEnumNames ? '' : 'RUN_LIFECYCLE_UNKNOWN');
  static const RunLifecycle RUN_LIFECYCLE_QUEUED =
      RunLifecycle._(2, _omitEnumNames ? '' : 'RUN_LIFECYCLE_QUEUED');
  static const RunLifecycle RUN_LIFECYCLE_RUNNING =
      RunLifecycle._(3, _omitEnumNames ? '' : 'RUN_LIFECYCLE_RUNNING');
  static const RunLifecycle RUN_LIFECYCLE_WAITING_APPROVAL =
      RunLifecycle._(4, _omitEnumNames ? '' : 'RUN_LIFECYCLE_WAITING_APPROVAL');
  static const RunLifecycle RUN_LIFECYCLE_RECOVERING =
      RunLifecycle._(5, _omitEnumNames ? '' : 'RUN_LIFECYCLE_RECOVERING');
  static const RunLifecycle RUN_LIFECYCLE_COMPLETED =
      RunLifecycle._(6, _omitEnumNames ? '' : 'RUN_LIFECYCLE_COMPLETED');
  static const RunLifecycle RUN_LIFECYCLE_FAILED =
      RunLifecycle._(7, _omitEnumNames ? '' : 'RUN_LIFECYCLE_FAILED');
  static const RunLifecycle RUN_LIFECYCLE_CANCELLED =
      RunLifecycle._(8, _omitEnumNames ? '' : 'RUN_LIFECYCLE_CANCELLED');

  static const $core.List<RunLifecycle> values = <RunLifecycle>[
    RUN_LIFECYCLE_UNSPECIFIED,
    RUN_LIFECYCLE_UNKNOWN,
    RUN_LIFECYCLE_QUEUED,
    RUN_LIFECYCLE_RUNNING,
    RUN_LIFECYCLE_WAITING_APPROVAL,
    RUN_LIFECYCLE_RECOVERING,
    RUN_LIFECYCLE_COMPLETED,
    RUN_LIFECYCLE_FAILED,
    RUN_LIFECYCLE_CANCELLED,
  ];

  static final $core.List<RunLifecycle?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 8);
  static RunLifecycle? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const RunLifecycle._(super.value, super.name);
}

/// Why a run reached its terminal lifecycle, as a closed vocabulary a client can
/// localize instead of rendering server prose. NONE is the reason every
/// nonterminal phase carries, and also a completed run that produced displayable
/// content; COMPLETED_NO_CONTENT is a success that produced none. Which reasons
/// are legal for which lifecycle is fixed by the normative matrix in the design:
/// cancelled allows only USER_CANCELLED or ABANDONED, failed allows the failure
/// reasons, and LEGACY_UNKNOWN marks a pre-migration row whose real reason was
/// never recorded.
class RunOutcomeReason extends $pb.ProtobufEnum {
  static const RunOutcomeReason RUN_OUTCOME_REASON_UNSPECIFIED =
      RunOutcomeReason._(
          0, _omitEnumNames ? '' : 'RUN_OUTCOME_REASON_UNSPECIFIED');
  static const RunOutcomeReason RUN_OUTCOME_REASON_UNKNOWN =
      RunOutcomeReason._(1, _omitEnumNames ? '' : 'RUN_OUTCOME_REASON_UNKNOWN');
  static const RunOutcomeReason RUN_OUTCOME_REASON_NONE =
      RunOutcomeReason._(2, _omitEnumNames ? '' : 'RUN_OUTCOME_REASON_NONE');
  static const RunOutcomeReason RUN_OUTCOME_REASON_COMPLETED_NO_CONTENT =
      RunOutcomeReason._(
          3, _omitEnumNames ? '' : 'RUN_OUTCOME_REASON_COMPLETED_NO_CONTENT');
  static const RunOutcomeReason RUN_OUTCOME_REASON_USER_CANCELLED =
      RunOutcomeReason._(
          4, _omitEnumNames ? '' : 'RUN_OUTCOME_REASON_USER_CANCELLED');
  static const RunOutcomeReason RUN_OUTCOME_REASON_ABANDONED =
      RunOutcomeReason._(
          5, _omitEnumNames ? '' : 'RUN_OUTCOME_REASON_ABANDONED');
  static const RunOutcomeReason RUN_OUTCOME_REASON_EXPIRED =
      RunOutcomeReason._(6, _omitEnumNames ? '' : 'RUN_OUTCOME_REASON_EXPIRED');
  static const RunOutcomeReason RUN_OUTCOME_REASON_CONTEXT_LIMIT =
      RunOutcomeReason._(
          7, _omitEnumNames ? '' : 'RUN_OUTCOME_REASON_CONTEXT_LIMIT');
  static const RunOutcomeReason RUN_OUTCOME_REASON_PROVIDER_FAILURE =
      RunOutcomeReason._(
          8, _omitEnumNames ? '' : 'RUN_OUTCOME_REASON_PROVIDER_FAILURE');
  static const RunOutcomeReason RUN_OUTCOME_REASON_TOOL_FAILURE =
      RunOutcomeReason._(
          9, _omitEnumNames ? '' : 'RUN_OUTCOME_REASON_TOOL_FAILURE');
  static const RunOutcomeReason RUN_OUTCOME_REASON_POLICY_DENIED =
      RunOutcomeReason._(
          10, _omitEnumNames ? '' : 'RUN_OUTCOME_REASON_POLICY_DENIED');
  static const RunOutcomeReason RUN_OUTCOME_REASON_RETRIES_EXHAUSTED =
      RunOutcomeReason._(
          11, _omitEnumNames ? '' : 'RUN_OUTCOME_REASON_RETRIES_EXHAUSTED');
  static const RunOutcomeReason RUN_OUTCOME_REASON_RECOVERY_INTERRUPTED =
      RunOutcomeReason._(
          12, _omitEnumNames ? '' : 'RUN_OUTCOME_REASON_RECOVERY_INTERRUPTED');
  static const RunOutcomeReason RUN_OUTCOME_REASON_SIDE_EFFECT_UNCERTAIN =
      RunOutcomeReason._(
          13, _omitEnumNames ? '' : 'RUN_OUTCOME_REASON_SIDE_EFFECT_UNCERTAIN');
  static const RunOutcomeReason RUN_OUTCOME_REASON_APPROVAL_DELIVERY_FAILED =
      RunOutcomeReason._(14,
          _omitEnumNames ? '' : 'RUN_OUTCOME_REASON_APPROVAL_DELIVERY_FAILED');
  static const RunOutcomeReason RUN_OUTCOME_REASON_INTERNAL_FAILURE =
      RunOutcomeReason._(
          15, _omitEnumNames ? '' : 'RUN_OUTCOME_REASON_INTERNAL_FAILURE');
  static const RunOutcomeReason RUN_OUTCOME_REASON_LEGACY_UNKNOWN =
      RunOutcomeReason._(
          16, _omitEnumNames ? '' : 'RUN_OUTCOME_REASON_LEGACY_UNKNOWN');

  static const $core.List<RunOutcomeReason> values = <RunOutcomeReason>[
    RUN_OUTCOME_REASON_UNSPECIFIED,
    RUN_OUTCOME_REASON_UNKNOWN,
    RUN_OUTCOME_REASON_NONE,
    RUN_OUTCOME_REASON_COMPLETED_NO_CONTENT,
    RUN_OUTCOME_REASON_USER_CANCELLED,
    RUN_OUTCOME_REASON_ABANDONED,
    RUN_OUTCOME_REASON_EXPIRED,
    RUN_OUTCOME_REASON_CONTEXT_LIMIT,
    RUN_OUTCOME_REASON_PROVIDER_FAILURE,
    RUN_OUTCOME_REASON_TOOL_FAILURE,
    RUN_OUTCOME_REASON_POLICY_DENIED,
    RUN_OUTCOME_REASON_RETRIES_EXHAUSTED,
    RUN_OUTCOME_REASON_RECOVERY_INTERRUPTED,
    RUN_OUTCOME_REASON_SIDE_EFFECT_UNCERTAIN,
    RUN_OUTCOME_REASON_APPROVAL_DELIVERY_FAILED,
    RUN_OUTCOME_REASON_INTERNAL_FAILURE,
    RUN_OUTCOME_REASON_LEGACY_UNKNOWN,
  ];

  static final $core.List<RunOutcomeReason?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 16);
  static RunOutcomeReason? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const RunOutcomeReason._(super.value, super.name);
}

/// Why a queued run is still waiting, as a closed vocabulary a client can
/// localize. It answers a different question from RunLifecycle: queued already
/// says the run has not started, and this says whether anything is currently
/// able to start it.
///
/// NONE is the normal queue: at least one live worker satisfies the run's frozen
/// route, so the run is only waiting its turn or waiting for that worker to free
/// a slot. NO_COMPATIBLE_WORKER means the orchestrator observed that no live
/// worker satisfies the route at all — absent, heartbeat-expired, or advertising
/// capabilities the route needs and does not have. Only that second state starts
/// the no-worker deadline; the overall queue-age deadline applies to both.
///
/// QUEUE_TIMEOUT appears only on a terminal snapshot, and means the overall
/// queue-age bound ran out — whichever condition the run was waiting under.
/// NO_COMPATIBLE_WORKER is reported for a terminal run instead only when the
/// no-worker bound is enabled and was reached first, so a run whose worker
/// vanished shortly before its total queue age expired still reports
/// QUEUE_TIMEOUT. Either value separates a run that ran out of queue time from
/// an approval that ran out of its own, since both report EXPIRED.
///
/// A terminal snapshot carries a value only when the queue bound that ended the
/// run asserted it, so a reopened conversation can say which bound ran out. A run
/// that left the queue for any other reason — it was picked up, cancelled, or
/// abandoned by its client — reports NONE, because the reason describes waiting
/// and that run stopped waiting.
class QueueWaitReason extends $pb.ProtobufEnum {
  static const QueueWaitReason QUEUE_WAIT_REASON_UNSPECIFIED =
      QueueWaitReason._(
          0, _omitEnumNames ? '' : 'QUEUE_WAIT_REASON_UNSPECIFIED');
  static const QueueWaitReason QUEUE_WAIT_REASON_UNKNOWN =
      QueueWaitReason._(1, _omitEnumNames ? '' : 'QUEUE_WAIT_REASON_UNKNOWN');
  static const QueueWaitReason QUEUE_WAIT_REASON_NONE =
      QueueWaitReason._(2, _omitEnumNames ? '' : 'QUEUE_WAIT_REASON_NONE');
  static const QueueWaitReason QUEUE_WAIT_REASON_NO_COMPATIBLE_WORKER =
      QueueWaitReason._(
          3, _omitEnumNames ? '' : 'QUEUE_WAIT_REASON_NO_COMPATIBLE_WORKER');
  static const QueueWaitReason QUEUE_WAIT_REASON_QUEUE_TIMEOUT =
      QueueWaitReason._(
          4, _omitEnumNames ? '' : 'QUEUE_WAIT_REASON_QUEUE_TIMEOUT');

  static const $core.List<QueueWaitReason> values = <QueueWaitReason>[
    QUEUE_WAIT_REASON_UNSPECIFIED,
    QUEUE_WAIT_REASON_UNKNOWN,
    QUEUE_WAIT_REASON_NONE,
    QUEUE_WAIT_REASON_NO_COMPATIBLE_WORKER,
    QUEUE_WAIT_REASON_QUEUE_TIMEOUT,
  ];

  static final $core.List<QueueWaitReason?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static QueueWaitReason? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const QueueWaitReason._(super.value, super.name);
}

class TranscriptItemKind extends $pb.ProtobufEnum {
  static const TranscriptItemKind TRANSCRIPT_ITEM_KIND_UNSPECIFIED =
      TranscriptItemKind._(
          0, _omitEnumNames ? '' : 'TRANSCRIPT_ITEM_KIND_UNSPECIFIED');
  static const TranscriptItemKind TRANSCRIPT_ITEM_KIND_TEXT =
      TranscriptItemKind._(
          1, _omitEnumNames ? '' : 'TRANSCRIPT_ITEM_KIND_TEXT');
  static const TranscriptItemKind TRANSCRIPT_ITEM_KIND_TOOL_CALL =
      TranscriptItemKind._(
          2, _omitEnumNames ? '' : 'TRANSCRIPT_ITEM_KIND_TOOL_CALL');
  static const TranscriptItemKind TRANSCRIPT_ITEM_KIND_RUN_NOTICE =
      TranscriptItemKind._(
          3, _omitEnumNames ? '' : 'TRANSCRIPT_ITEM_KIND_RUN_NOTICE');
  static const TranscriptItemKind TRANSCRIPT_ITEM_KIND_APPROVAL =
      TranscriptItemKind._(
          4, _omitEnumNames ? '' : 'TRANSCRIPT_ITEM_KIND_APPROVAL');

  static const $core.List<TranscriptItemKind> values = <TranscriptItemKind>[
    TRANSCRIPT_ITEM_KIND_UNSPECIFIED,
    TRANSCRIPT_ITEM_KIND_TEXT,
    TRANSCRIPT_ITEM_KIND_TOOL_CALL,
    TRANSCRIPT_ITEM_KIND_RUN_NOTICE,
    TRANSCRIPT_ITEM_KIND_APPROVAL,
  ];

  static final $core.List<TranscriptItemKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static TranscriptItemKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const TranscriptItemKind._(super.value, super.name);
}

class TranscriptToolStatus extends $pb.ProtobufEnum {
  static const TranscriptToolStatus TRANSCRIPT_TOOL_STATUS_UNSPECIFIED =
      TranscriptToolStatus._(
          0, _omitEnumNames ? '' : 'TRANSCRIPT_TOOL_STATUS_UNSPECIFIED');
  static const TranscriptToolStatus TRANSCRIPT_TOOL_STATUS_RUNNING =
      TranscriptToolStatus._(
          1, _omitEnumNames ? '' : 'TRANSCRIPT_TOOL_STATUS_RUNNING');
  static const TranscriptToolStatus TRANSCRIPT_TOOL_STATUS_COMPLETED =
      TranscriptToolStatus._(
          2, _omitEnumNames ? '' : 'TRANSCRIPT_TOOL_STATUS_COMPLETED');
  static const TranscriptToolStatus TRANSCRIPT_TOOL_STATUS_FAILED =
      TranscriptToolStatus._(
          3, _omitEnumNames ? '' : 'TRANSCRIPT_TOOL_STATUS_FAILED');
  static const TranscriptToolStatus TRANSCRIPT_TOOL_STATUS_DENIED =
      TranscriptToolStatus._(
          4, _omitEnumNames ? '' : 'TRANSCRIPT_TOOL_STATUS_DENIED');

  static const $core.List<TranscriptToolStatus> values = <TranscriptToolStatus>[
    TRANSCRIPT_TOOL_STATUS_UNSPECIFIED,
    TRANSCRIPT_TOOL_STATUS_RUNNING,
    TRANSCRIPT_TOOL_STATUS_COMPLETED,
    TRANSCRIPT_TOOL_STATUS_FAILED,
    TRANSCRIPT_TOOL_STATUS_DENIED,
  ];

  static final $core.List<TranscriptToolStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static TranscriptToolStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const TranscriptToolStatus._(super.value, super.name);
}

class TranscriptApprovalStatus extends $pb.ProtobufEnum {
  static const TranscriptApprovalStatus TRANSCRIPT_APPROVAL_STATUS_UNSPECIFIED =
      TranscriptApprovalStatus._(
          0, _omitEnumNames ? '' : 'TRANSCRIPT_APPROVAL_STATUS_UNSPECIFIED');
  static const TranscriptApprovalStatus TRANSCRIPT_APPROVAL_STATUS_PENDING =
      TranscriptApprovalStatus._(
          1, _omitEnumNames ? '' : 'TRANSCRIPT_APPROVAL_STATUS_PENDING');
  static const TranscriptApprovalStatus TRANSCRIPT_APPROVAL_STATUS_APPROVED =
      TranscriptApprovalStatus._(
          2, _omitEnumNames ? '' : 'TRANSCRIPT_APPROVAL_STATUS_APPROVED');
  static const TranscriptApprovalStatus TRANSCRIPT_APPROVAL_STATUS_DENIED =
      TranscriptApprovalStatus._(
          3, _omitEnumNames ? '' : 'TRANSCRIPT_APPROVAL_STATUS_DENIED');
  static const TranscriptApprovalStatus TRANSCRIPT_APPROVAL_STATUS_EXPIRED =
      TranscriptApprovalStatus._(
          4, _omitEnumNames ? '' : 'TRANSCRIPT_APPROVAL_STATUS_EXPIRED');
  static const TranscriptApprovalStatus TRANSCRIPT_APPROVAL_STATUS_CONSUMED =
      TranscriptApprovalStatus._(
          5, _omitEnumNames ? '' : 'TRANSCRIPT_APPROVAL_STATUS_CONSUMED');

  static const $core.List<TranscriptApprovalStatus> values =
      <TranscriptApprovalStatus>[
    TRANSCRIPT_APPROVAL_STATUS_UNSPECIFIED,
    TRANSCRIPT_APPROVAL_STATUS_PENDING,
    TRANSCRIPT_APPROVAL_STATUS_APPROVED,
    TRANSCRIPT_APPROVAL_STATUS_DENIED,
    TRANSCRIPT_APPROVAL_STATUS_EXPIRED,
    TRANSCRIPT_APPROVAL_STATUS_CONSUMED,
  ];

  static final $core.List<TranscriptApprovalStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static TranscriptApprovalStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const TranscriptApprovalStatus._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
