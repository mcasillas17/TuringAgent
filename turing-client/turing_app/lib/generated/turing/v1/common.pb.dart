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

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;
import 'package:protobuf/well_known_types/google/protobuf/struct.pb.dart' as $1;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as $0;

import 'common.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'common.pbenum.dart';

/// Per-session or per-turn memory controls. Every field is optional: unset
/// inherits the enclosing scope (turn inherits session, session inherits global
/// memory settings). Setting a field to false disables that channel; global
/// settings remain a hard ceiling that no session or turn control can widen.
///
/// external_recall_enabled and external_delegation_enabled default to false on
/// ExternalAgent-routed conversations and require explicit opt-in plus per-run
/// PrepareRemoteEgress acknowledgment.
class MemoryControl extends $pb.GeneratedMessage {
  factory MemoryControl({
    $core.bool? enabled,
    $core.bool? personaEnabled,
    $core.bool? profileEnabled,
    $core.bool? beliefEnabled,
    $core.bool? recallEnabled,
    $core.bool? externalRecallEnabled,
    $core.bool? externalDelegationEnabled,
  }) {
    final result = MemoryControl._();
    if (enabled != null) result.enabled = enabled;
    if (personaEnabled != null) result.personaEnabled = personaEnabled;
    if (profileEnabled != null) result.profileEnabled = profileEnabled;
    if (beliefEnabled != null) result.beliefEnabled = beliefEnabled;
    if (recallEnabled != null) result.recallEnabled = recallEnabled;
    if (externalRecallEnabled != null)
      result.externalRecallEnabled = externalRecallEnabled;
    if (externalDelegationEnabled != null)
      result.externalDelegationEnabled = externalDelegationEnabled;
    return result;
  }

  MemoryControl._();

  factory MemoryControl.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryControl()..mergeFromBuffer(data, registry);
  factory MemoryControl.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryControl()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MemoryControl',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: MemoryControl.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'enabled')
    ..aOB(2, _omitFieldNames ? '' : 'personaEnabled')
    ..aOB(3, _omitFieldNames ? '' : 'profileEnabled')
    ..aOB(4, _omitFieldNames ? '' : 'beliefEnabled')
    ..aOB(5, _omitFieldNames ? '' : 'recallEnabled')
    ..aOB(6, _omitFieldNames ? '' : 'externalRecallEnabled')
    ..aOB(7, _omitFieldNames ? '' : 'externalDelegationEnabled')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryControl clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryControl copyWith(void Function(MemoryControl) updates) =>
      super.copyWith((message) => updates(message as MemoryControl))
          as MemoryControl;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use MemoryControl() / MemoryControl.new instead')
  static MemoryControl create() => MemoryControl._();
  static $pb.GeneratedMessage $_createMessage() => MemoryControl._();
  @$core.override
  MemoryControl createEmptyInstance() => MemoryControl._();
  @$core.pragma('dart2js:noInline')
  static MemoryControl getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<MemoryControl>(
          MemoryControl.$_createMessage);
  static MemoryControl? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get enabled => $_getBF(0);
  @$pb.TagNumber(1)
  set enabled($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasEnabled() => $_has(0);
  @$pb.TagNumber(1)
  void clearEnabled() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get personaEnabled => $_getBF(1);
  @$pb.TagNumber(2)
  set personaEnabled($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPersonaEnabled() => $_has(1);
  @$pb.TagNumber(2)
  void clearPersonaEnabled() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get profileEnabled => $_getBF(2);
  @$pb.TagNumber(3)
  set profileEnabled($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasProfileEnabled() => $_has(2);
  @$pb.TagNumber(3)
  void clearProfileEnabled() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get beliefEnabled => $_getBF(3);
  @$pb.TagNumber(4)
  set beliefEnabled($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasBeliefEnabled() => $_has(3);
  @$pb.TagNumber(4)
  void clearBeliefEnabled() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get recallEnabled => $_getBF(4);
  @$pb.TagNumber(5)
  set recallEnabled($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasRecallEnabled() => $_has(4);
  @$pb.TagNumber(5)
  void clearRecallEnabled() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get externalRecallEnabled => $_getBF(5);
  @$pb.TagNumber(6)
  set externalRecallEnabled($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasExternalRecallEnabled() => $_has(5);
  @$pb.TagNumber(6)
  void clearExternalRecallEnabled() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.bool get externalDelegationEnabled => $_getBF(6);
  @$pb.TagNumber(7)
  set externalDelegationEnabled($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasExternalDelegationEnabled() => $_has(6);
  @$pb.TagNumber(7)
  void clearExternalDelegationEnabled() => $_clearField(7);
}

/// Declared reasoning controls for one model capability record (PROV-002).
class ReasoningCapability extends $pb.GeneratedMessage {
  factory ReasoningCapability({
    $core.bool? supported,
    $core.Iterable<ReasoningEffort>? supportedEfforts,
    $core.bool? supportsBudgetTokens,
  }) {
    final result = ReasoningCapability._();
    if (supported != null) result.supported = supported;
    if (supportedEfforts != null)
      result.supportedEfforts.addAll(supportedEfforts);
    if (supportsBudgetTokens != null)
      result.supportsBudgetTokens = supportsBudgetTokens;
    return result;
  }

  ReasoningCapability._();

  factory ReasoningCapability.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ReasoningCapability()..mergeFromBuffer(data, registry);
  factory ReasoningCapability.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ReasoningCapability()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ReasoningCapability',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ReasoningCapability.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'supported')
    ..pc<ReasoningEffort>(
        2, _omitFieldNames ? '' : 'supportedEfforts', $pb.PbFieldType.KE,
        valueOf: ReasoningEffort.valueOf,
        enumValues: ReasoningEffort.values,
        defaultEnumValue: ReasoningEffort.REASONING_EFFORT_UNSPECIFIED)
    ..aOB(3, _omitFieldNames ? '' : 'supportsBudgetTokens')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReasoningCapability clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReasoningCapability copyWith(void Function(ReasoningCapability) updates) =>
      super.copyWith((message) => updates(message as ReasoningCapability))
          as ReasoningCapability;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use ReasoningCapability() / ReasoningCapability.new instead')
  static ReasoningCapability create() => ReasoningCapability._();
  static $pb.GeneratedMessage $_createMessage() => ReasoningCapability._();
  @$core.override
  ReasoningCapability createEmptyInstance() => ReasoningCapability._();
  @$core.pragma('dart2js:noInline')
  static ReasoningCapability getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ReasoningCapability>(
          ReasoningCapability.$_createMessage);
  static ReasoningCapability? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get supported => $_getBF(0);
  @$pb.TagNumber(1)
  set supported($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSupported() => $_has(0);
  @$pb.TagNumber(1)
  void clearSupported() => $_clearField(1);

  @$pb.TagNumber(2)
  $pb.PbList<ReasoningEffort> get supportedEfforts => $_getList(1);

  @$pb.TagNumber(3)
  $core.bool get supportsBudgetTokens => $_getBF(2);
  @$pb.TagNumber(3)
  set supportsBudgetTokens($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSupportsBudgetTokens() => $_has(2);
  @$pb.TagNumber(3)
  void clearSupportsBudgetTokens() => $_clearField(3);
}

/// Versioned provider capability record (PROV-002), populated from explicit
/// configuration or safe provider discovery with conservative fallbacks, and
/// frozen onto each queued run so later capability refreshes never rewrite
/// queued-run truth.
class ProviderCapabilityRecord extends $pb.GeneratedMessage {
  factory ProviderCapabilityRecord({
    $core.int? version,
    CapabilitySource? source,
    $core.int? contextWindowTokens,
    $core.int? maxOutputTokens,
    $core.Iterable<ModelModality>? supportedModalities,
    $core.bool? supportsTools,
    $core.bool? supportsNativeUsage,
    ReasoningCapability? reasoning,
    $0.Timestamp? discoveredAt,
  }) {
    final result = ProviderCapabilityRecord._();
    if (version != null) result.version = version;
    if (source != null) result.source = source;
    if (contextWindowTokens != null)
      result.contextWindowTokens = contextWindowTokens;
    if (maxOutputTokens != null) result.maxOutputTokens = maxOutputTokens;
    if (supportedModalities != null)
      result.supportedModalities.addAll(supportedModalities);
    if (supportsTools != null) result.supportsTools = supportsTools;
    if (supportsNativeUsage != null)
      result.supportsNativeUsage = supportsNativeUsage;
    if (reasoning != null) result.reasoning = reasoning;
    if (discoveredAt != null) result.discoveredAt = discoveredAt;
    return result;
  }

  ProviderCapabilityRecord._();

  factory ProviderCapabilityRecord.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ProviderCapabilityRecord()..mergeFromBuffer(data, registry);
  factory ProviderCapabilityRecord.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ProviderCapabilityRecord()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ProviderCapabilityRecord',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ProviderCapabilityRecord.$_createMessage)
    ..aI(1, _omitFieldNames ? '' : 'version')
    ..aE<CapabilitySource>(2, _omitFieldNames ? '' : 'source',
        enumValues: CapabilitySource.values)
    ..aI(3, _omitFieldNames ? '' : 'contextWindowTokens')
    ..aI(4, _omitFieldNames ? '' : 'maxOutputTokens')
    ..pc<ModelModality>(
        5, _omitFieldNames ? '' : 'supportedModalities', $pb.PbFieldType.KE,
        valueOf: ModelModality.valueOf,
        enumValues: ModelModality.values,
        defaultEnumValue: ModelModality.MODEL_MODALITY_UNSPECIFIED)
    ..aOB(6, _omitFieldNames ? '' : 'supportsTools')
    ..aOB(7, _omitFieldNames ? '' : 'supportsNativeUsage')
    ..aOM<ReasoningCapability>(8, _omitFieldNames ? '' : 'reasoning',
        subBuilder: ReasoningCapability.$_createMessage)
    ..aOM<$0.Timestamp>(9, _omitFieldNames ? '' : 'discoveredAt',
        subBuilder: $0.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ProviderCapabilityRecord clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ProviderCapabilityRecord copyWith(
          void Function(ProviderCapabilityRecord) updates) =>
      super.copyWith((message) => updates(message as ProviderCapabilityRecord))
          as ProviderCapabilityRecord;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ProviderCapabilityRecord() / ProviderCapabilityRecord.new instead')
  static ProviderCapabilityRecord create() => ProviderCapabilityRecord._();
  static $pb.GeneratedMessage $_createMessage() => ProviderCapabilityRecord._();
  @$core.override
  ProviderCapabilityRecord createEmptyInstance() =>
      ProviderCapabilityRecord._();
  @$core.pragma('dart2js:noInline')
  static ProviderCapabilityRecord getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ProviderCapabilityRecord>(
          ProviderCapabilityRecord.$_createMessage);
  static ProviderCapabilityRecord? _defaultInstance;

  @$pb.TagNumber(1)
  $core.int get version => $_getIZ(0);
  @$pb.TagNumber(1)
  set version($core.int value) => $_setSignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasVersion() => $_has(0);
  @$pb.TagNumber(1)
  void clearVersion() => $_clearField(1);

  @$pb.TagNumber(2)
  CapabilitySource get source => $_getN(1);
  @$pb.TagNumber(2)
  set source(CapabilitySource value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasSource() => $_has(1);
  @$pb.TagNumber(2)
  void clearSource() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get contextWindowTokens => $_getIZ(2);
  @$pb.TagNumber(3)
  set contextWindowTokens($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasContextWindowTokens() => $_has(2);
  @$pb.TagNumber(3)
  void clearContextWindowTokens() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.int get maxOutputTokens => $_getIZ(3);
  @$pb.TagNumber(4)
  set maxOutputTokens($core.int value) => $_setSignedInt32(3, value);
  @$pb.TagNumber(4)
  $core.bool hasMaxOutputTokens() => $_has(3);
  @$pb.TagNumber(4)
  void clearMaxOutputTokens() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<ModelModality> get supportedModalities => $_getList(4);

  @$pb.TagNumber(6)
  $core.bool get supportsTools => $_getBF(5);
  @$pb.TagNumber(6)
  set supportsTools($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasSupportsTools() => $_has(5);
  @$pb.TagNumber(6)
  void clearSupportsTools() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.bool get supportsNativeUsage => $_getBF(6);
  @$pb.TagNumber(7)
  set supportsNativeUsage($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasSupportsNativeUsage() => $_has(6);
  @$pb.TagNumber(7)
  void clearSupportsNativeUsage() => $_clearField(7);

  @$pb.TagNumber(8)
  ReasoningCapability get reasoning => $_getN(7);
  @$pb.TagNumber(8)
  set reasoning(ReasoningCapability value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasReasoning() => $_has(7);
  @$pb.TagNumber(8)
  void clearReasoning() => $_clearField(8);
  @$pb.TagNumber(8)
  ReasoningCapability ensureReasoning() => $_ensure(7);

  @$pb.TagNumber(9)
  $0.Timestamp get discoveredAt => $_getN(8);
  @$pb.TagNumber(9)
  set discoveredAt($0.Timestamp value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasDiscoveredAt() => $_has(8);
  @$pb.TagNumber(9)
  void clearDiscoveredAt() => $_clearField(9);
  @$pb.TagNumber(9)
  $0.Timestamp ensureDiscoveredAt() => $_ensure(8);
}

/// Durable, source-linked token-aware conversation summary (MEM-014).
/// Invalidated and removed whenever the session or any source message is
/// deleted.
class SessionSummary extends $pb.GeneratedMessage {
  factory SessionSummary({
    $core.String? summaryId,
    $core.String? sessionId,
    $fixnum.Int64? upToSequence,
    $core.String? upToMessageId,
    $core.String? summaryText,
    $core.Iterable<$core.String>? sourceMessageIds,
    $core.int? estimatedTokens,
    $core.String? modelProvider,
    $core.String? modelName,
    $0.Timestamp? createdAt,
  }) {
    final result = SessionSummary._();
    if (summaryId != null) result.summaryId = summaryId;
    if (sessionId != null) result.sessionId = sessionId;
    if (upToSequence != null) result.upToSequence = upToSequence;
    if (upToMessageId != null) result.upToMessageId = upToMessageId;
    if (summaryText != null) result.summaryText = summaryText;
    if (sourceMessageIds != null)
      result.sourceMessageIds.addAll(sourceMessageIds);
    if (estimatedTokens != null) result.estimatedTokens = estimatedTokens;
    if (modelProvider != null) result.modelProvider = modelProvider;
    if (modelName != null) result.modelName = modelName;
    if (createdAt != null) result.createdAt = createdAt;
    return result;
  }

  SessionSummary._();

  factory SessionSummary.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionSummary()..mergeFromBuffer(data, registry);
  factory SessionSummary.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionSummary()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SessionSummary',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SessionSummary.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'summaryId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aInt64(3, _omitFieldNames ? '' : 'upToSequence')
    ..aOS(4, _omitFieldNames ? '' : 'upToMessageId')
    ..aOS(5, _omitFieldNames ? '' : 'summaryText')
    ..pPS(6, _omitFieldNames ? '' : 'sourceMessageIds')
    ..aI(7, _omitFieldNames ? '' : 'estimatedTokens')
    ..aOS(8, _omitFieldNames ? '' : 'modelProvider')
    ..aOS(9, _omitFieldNames ? '' : 'modelName')
    ..aOM<$0.Timestamp>(10, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $0.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionSummary clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionSummary copyWith(void Function(SessionSummary) updates) =>
      super.copyWith((message) => updates(message as SessionSummary))
          as SessionSummary;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SessionSummary() / SessionSummary.new instead')
  static SessionSummary create() => SessionSummary._();
  static $pb.GeneratedMessage $_createMessage() => SessionSummary._();
  @$core.override
  SessionSummary createEmptyInstance() => SessionSummary._();
  @$core.pragma('dart2js:noInline')
  static SessionSummary getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SessionSummary>(
          SessionSummary.$_createMessage);
  static SessionSummary? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get summaryId => $_getSZ(0);
  @$pb.TagNumber(1)
  set summaryId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSummaryId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSummaryId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionId() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get upToSequence => $_getI64(2);
  @$pb.TagNumber(3)
  set upToSequence($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasUpToSequence() => $_has(2);
  @$pb.TagNumber(3)
  void clearUpToSequence() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get upToMessageId => $_getSZ(3);
  @$pb.TagNumber(4)
  set upToMessageId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasUpToMessageId() => $_has(3);
  @$pb.TagNumber(4)
  void clearUpToMessageId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get summaryText => $_getSZ(4);
  @$pb.TagNumber(5)
  set summaryText($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasSummaryText() => $_has(4);
  @$pb.TagNumber(5)
  void clearSummaryText() => $_clearField(5);

  @$pb.TagNumber(6)
  $pb.PbList<$core.String> get sourceMessageIds => $_getList(5);

  @$pb.TagNumber(7)
  $core.int get estimatedTokens => $_getIZ(6);
  @$pb.TagNumber(7)
  set estimatedTokens($core.int value) => $_setSignedInt32(6, value);
  @$pb.TagNumber(7)
  $core.bool hasEstimatedTokens() => $_has(6);
  @$pb.TagNumber(7)
  void clearEstimatedTokens() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get modelProvider => $_getSZ(7);
  @$pb.TagNumber(8)
  set modelProvider($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasModelProvider() => $_has(7);
  @$pb.TagNumber(8)
  void clearModelProvider() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get modelName => $_getSZ(8);
  @$pb.TagNumber(9)
  set modelName($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasModelName() => $_has(8);
  @$pb.TagNumber(9)
  void clearModelName() => $_clearField(9);

  @$pb.TagNumber(10)
  $0.Timestamp get createdAt => $_getN(9);
  @$pb.TagNumber(10)
  set createdAt($0.Timestamp value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasCreatedAt() => $_has(9);
  @$pb.TagNumber(10)
  void clearCreatedAt() => $_clearField(10);
  @$pb.TagNumber(10)
  $0.Timestamp ensureCreatedAt() => $_ensure(9);
}

/// The durable, self-contained answer to "what happened to this run", carried on
/// history and on every lifecycle event so a reopened session and a live stream
/// agree without replaying the timeline.
///
/// There is deliberately no retryable field: whether the system retries is an
/// internal dispatch decision, not a promise that repeating the request is safe.
class RunState extends $pb.GeneratedMessage {
  factory RunState({
    $core.String? runId,
    $core.String? userMessageId,
    $core.String? assistantMessageId,
    RunLifecycle? lifecycle,
    RunOutcomeReason? outcomeReason,
    $fixnum.Int64? stateVersion,
    $0.Timestamp? stateUpdatedAt,
    $0.Timestamp? finishedAt,
    $core.bool? hasDisplayableContent,
    QueueWaitReason? queueWaitReason,
  }) {
    final result = RunState._();
    if (runId != null) result.runId = runId;
    if (userMessageId != null) result.userMessageId = userMessageId;
    if (assistantMessageId != null)
      result.assistantMessageId = assistantMessageId;
    if (lifecycle != null) result.lifecycle = lifecycle;
    if (outcomeReason != null) result.outcomeReason = outcomeReason;
    if (stateVersion != null) result.stateVersion = stateVersion;
    if (stateUpdatedAt != null) result.stateUpdatedAt = stateUpdatedAt;
    if (finishedAt != null) result.finishedAt = finishedAt;
    if (hasDisplayableContent != null)
      result.hasDisplayableContent = hasDisplayableContent;
    if (queueWaitReason != null) result.queueWaitReason = queueWaitReason;
    return result;
  }

  RunState._();

  factory RunState.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RunState()..mergeFromBuffer(data, registry);
  factory RunState.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RunState()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RunState',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RunState.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..aOS(2, _omitFieldNames ? '' : 'userMessageId')
    ..aOS(3, _omitFieldNames ? '' : 'assistantMessageId')
    ..aE<RunLifecycle>(4, _omitFieldNames ? '' : 'lifecycle',
        enumValues: RunLifecycle.values)
    ..aE<RunOutcomeReason>(5, _omitFieldNames ? '' : 'outcomeReason',
        enumValues: RunOutcomeReason.values)
    ..aInt64(6, _omitFieldNames ? '' : 'stateVersion')
    ..aOM<$0.Timestamp>(7, _omitFieldNames ? '' : 'stateUpdatedAt',
        subBuilder: $0.Timestamp.$_createMessage)
    ..aOM<$0.Timestamp>(8, _omitFieldNames ? '' : 'finishedAt',
        subBuilder: $0.Timestamp.$_createMessage)
    ..aOB(9, _omitFieldNames ? '' : 'hasDisplayableContent')
    ..aE<QueueWaitReason>(10, _omitFieldNames ? '' : 'queueWaitReason',
        enumValues: QueueWaitReason.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RunState clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RunState copyWith(void Function(RunState) updates) =>
      super.copyWith((message) => updates(message as RunState)) as RunState;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use RunState() / RunState.new instead')
  static RunState create() => RunState._();
  static $pb.GeneratedMessage $_createMessage() => RunState._();
  @$core.override
  RunState createEmptyInstance() => RunState._();
  @$core.pragma('dart2js:noInline')
  static RunState getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RunState>(RunState.$_createMessage);
  static RunState? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get runId => $_getSZ(0);
  @$pb.TagNumber(1)
  set runId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRunId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRunId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get userMessageId => $_getSZ(1);
  @$pb.TagNumber(2)
  set userMessageId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasUserMessageId() => $_has(1);
  @$pb.TagNumber(2)
  void clearUserMessageId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get assistantMessageId => $_getSZ(2);
  @$pb.TagNumber(3)
  set assistantMessageId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAssistantMessageId() => $_has(2);
  @$pb.TagNumber(3)
  void clearAssistantMessageId() => $_clearField(3);

  @$pb.TagNumber(4)
  RunLifecycle get lifecycle => $_getN(3);
  @$pb.TagNumber(4)
  set lifecycle(RunLifecycle value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasLifecycle() => $_has(3);
  @$pb.TagNumber(4)
  void clearLifecycle() => $_clearField(4);

  @$pb.TagNumber(5)
  RunOutcomeReason get outcomeReason => $_getN(4);
  @$pb.TagNumber(5)
  set outcomeReason(RunOutcomeReason value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasOutcomeReason() => $_has(4);
  @$pb.TagNumber(5)
  void clearOutcomeReason() => $_clearField(5);

  /// Per-run monotonic version, starting at 1, incremented exactly once per real
  /// public transition. Semantic no-ops do not increment it. It is the only
  /// ordering authority for reconciliation: a client keeps the higher version
  /// and drops anything older, so out-of-order or duplicate delivery cannot
  /// resurrect a stale phase. Zero means absent, never "version zero".
  @$pb.TagNumber(6)
  $fixnum.Int64 get stateVersion => $_getI64(5);
  @$pb.TagNumber(6)
  set stateVersion($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasStateVersion() => $_has(5);
  @$pb.TagNumber(6)
  void clearStateVersion() => $_clearField(6);

  /// Required on every published snapshot: the durable, public record of when
  /// this version was recorded. A publisher that cannot vouch for this value —
  /// because it is absent or fails to parse — omits the whole snapshot rather
  /// than send a RunState without it, so a client that receives this message
  /// can always rely on this field being set.
  @$pb.TagNumber(7)
  $0.Timestamp get stateUpdatedAt => $_getN(6);
  @$pb.TagNumber(7)
  set stateUpdatedAt($0.Timestamp value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasStateUpdatedAt() => $_has(6);
  @$pb.TagNumber(7)
  void clearStateUpdatedAt() => $_clearField(7);
  @$pb.TagNumber(7)
  $0.Timestamp ensureStateUpdatedAt() => $_ensure(6);

  /// Set only for terminal lifecycles.
  @$pb.TagNumber(8)
  $0.Timestamp get finishedAt => $_getN(7);
  @$pb.TagNumber(8)
  set finishedAt($0.Timestamp value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasFinishedAt() => $_has(7);
  @$pb.TagNumber(8)
  void clearFinishedAt() => $_clearField(8);
  @$pb.TagNumber(8)
  $0.Timestamp ensureFinishedAt() => $_ensure(7);

  /// Whether the canonical assistant message has content worth rendering, so a
  /// client can distinguish a silent success from a lost one without inspecting
  /// message bodies.
  @$pb.TagNumber(9)
  $core.bool get hasDisplayableContent => $_getBF(8);
  @$pb.TagNumber(9)
  set hasDisplayableContent($core.bool value) => $_setBool(8, value);
  @$pb.TagNumber(9)
  $core.bool hasHasDisplayableContent() => $_has(8);
  @$pb.TagNumber(9)
  void clearHasDisplayableContent() => $_clearField(9);

  /// Why this run is still in the queue, and — once it is terminal — why it
  /// stopped waiting. NONE for every run that is not being held back by a
  /// missing route, which is every run in normal operation.
  @$pb.TagNumber(10)
  QueueWaitReason get queueWaitReason => $_getN(9);
  @$pb.TagNumber(10)
  set queueWaitReason(QueueWaitReason value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasQueueWaitReason() => $_has(9);
  @$pb.TagNumber(10)
  void clearQueueWaitReason() => $_clearField(10);
}

class RequestMetadata extends $pb.GeneratedMessage {
  factory RequestMetadata({
    $core.String? requestId,
  }) {
    final result = RequestMetadata._();
    if (requestId != null) result.requestId = requestId;
    return result;
  }

  RequestMetadata._();

  factory RequestMetadata.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RequestMetadata()..mergeFromBuffer(data, registry);
  factory RequestMetadata.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RequestMetadata()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RequestMetadata',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RequestMetadata.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'requestId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RequestMetadata clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RequestMetadata copyWith(void Function(RequestMetadata) updates) =>
      super.copyWith((message) => updates(message as RequestMetadata))
          as RequestMetadata;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use RequestMetadata() / RequestMetadata.new instead')
  static RequestMetadata create() => RequestMetadata._();
  static $pb.GeneratedMessage $_createMessage() => RequestMetadata._();
  @$core.override
  RequestMetadata createEmptyInstance() => RequestMetadata._();
  @$core.pragma('dart2js:noInline')
  static RequestMetadata getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<RequestMetadata>(
          RequestMetadata.$_createMessage);
  static RequestMetadata? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get requestId => $_getSZ(0);
  @$pb.TagNumber(1)
  set requestId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRequestId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRequestId() => $_clearField(1);
}

class PageRequest extends $pb.GeneratedMessage {
  factory PageRequest({
    $core.int? limit,
    $core.String? cursor,
  }) {
    final result = PageRequest._();
    if (limit != null) result.limit = limit;
    if (cursor != null) result.cursor = cursor;
    return result;
  }

  PageRequest._();

  factory PageRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PageRequest()..mergeFromBuffer(data, registry);
  factory PageRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PageRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PageRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: PageRequest.$_createMessage)
    ..aI(1, _omitFieldNames ? '' : 'limit')
    ..aOS(2, _omitFieldNames ? '' : 'cursor')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PageRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PageRequest copyWith(void Function(PageRequest) updates) =>
      super.copyWith((message) => updates(message as PageRequest))
          as PageRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use PageRequest() / PageRequest.new instead')
  static PageRequest create() => PageRequest._();
  static $pb.GeneratedMessage $_createMessage() => PageRequest._();
  @$core.override
  PageRequest createEmptyInstance() => PageRequest._();
  @$core.pragma('dart2js:noInline')
  static PageRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<PageRequest>(
          PageRequest.$_createMessage);
  static PageRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.int get limit => $_getIZ(0);
  @$pb.TagNumber(1)
  set limit($core.int value) => $_setSignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasLimit() => $_has(0);
  @$pb.TagNumber(1)
  void clearLimit() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get cursor => $_getSZ(1);
  @$pb.TagNumber(2)
  set cursor($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCursor() => $_has(1);
  @$pb.TagNumber(2)
  void clearCursor() => $_clearField(2);
}

class PageResponse extends $pb.GeneratedMessage {
  factory PageResponse({
    $core.String? nextCursor,
  }) {
    final result = PageResponse._();
    if (nextCursor != null) result.nextCursor = nextCursor;
    return result;
  }

  PageResponse._();

  factory PageResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PageResponse()..mergeFromBuffer(data, registry);
  factory PageResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PageResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PageResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: PageResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'nextCursor')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PageResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PageResponse copyWith(void Function(PageResponse) updates) =>
      super.copyWith((message) => updates(message as PageResponse))
          as PageResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use PageResponse() / PageResponse.new instead')
  static PageResponse create() => PageResponse._();
  static $pb.GeneratedMessage $_createMessage() => PageResponse._();
  @$core.override
  PageResponse createEmptyInstance() => PageResponse._();
  @$core.pragma('dart2js:noInline')
  static PageResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<PageResponse>(
          PageResponse.$_createMessage);
  static PageResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get nextCursor => $_getSZ(0);
  @$pb.TagNumber(1)
  set nextCursor($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasNextCursor() => $_has(0);
  @$pb.TagNumber(1)
  void clearNextCursor() => $_clearField(1);
}

class ErrorDetail extends $pb.GeneratedMessage {
  factory ErrorDetail({
    $core.String? code,
    $core.String? message,
    $core.String? requestId,
    $1.Struct? details,
  }) {
    final result = ErrorDetail._();
    if (code != null) result.code = code;
    if (message != null) result.message = message;
    if (requestId != null) result.requestId = requestId;
    if (details != null) result.details = details;
    return result;
  }

  ErrorDetail._();

  factory ErrorDetail.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ErrorDetail()..mergeFromBuffer(data, registry);
  factory ErrorDetail.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ErrorDetail()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ErrorDetail',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ErrorDetail.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'code')
    ..aOS(2, _omitFieldNames ? '' : 'message')
    ..aOS(3, _omitFieldNames ? '' : 'requestId')
    ..aOM<$1.Struct>(4, _omitFieldNames ? '' : 'details',
        subBuilder: $1.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ErrorDetail clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ErrorDetail copyWith(void Function(ErrorDetail) updates) =>
      super.copyWith((message) => updates(message as ErrorDetail))
          as ErrorDetail;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ErrorDetail() / ErrorDetail.new instead')
  static ErrorDetail create() => ErrorDetail._();
  static $pb.GeneratedMessage $_createMessage() => ErrorDetail._();
  @$core.override
  ErrorDetail createEmptyInstance() => ErrorDetail._();
  @$core.pragma('dart2js:noInline')
  static ErrorDetail getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ErrorDetail>(
          ErrorDetail.$_createMessage);
  static ErrorDetail? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get code => $_getSZ(0);
  @$pb.TagNumber(1)
  set code($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCode() => $_has(0);
  @$pb.TagNumber(1)
  void clearCode() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get message => $_getSZ(1);
  @$pb.TagNumber(2)
  set message($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasMessage() => $_has(1);
  @$pb.TagNumber(2)
  void clearMessage() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get requestId => $_getSZ(2);
  @$pb.TagNumber(3)
  set requestId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRequestId() => $_has(2);
  @$pb.TagNumber(3)
  void clearRequestId() => $_clearField(3);

  @$pb.TagNumber(4)
  $1.Struct get details => $_getN(3);
  @$pb.TagNumber(4)
  set details($1.Struct value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasDetails() => $_has(3);
  @$pb.TagNumber(4)
  void clearDetails() => $_clearField(4);
  @$pb.TagNumber(4)
  $1.Struct ensureDetails() => $_ensure(3);
}

class RoutingUnavailableDetail extends $pb.GeneratedMessage {
  factory RoutingUnavailableDetail({
    RoutingRequirementKind? kind,
    $core.String? requested,
    $core.Iterable<$core.String>? available,
  }) {
    final result = RoutingUnavailableDetail._();
    if (kind != null) result.kind = kind;
    if (requested != null) result.requested = requested;
    if (available != null) result.available.addAll(available);
    return result;
  }

  RoutingUnavailableDetail._();

  factory RoutingUnavailableDetail.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RoutingUnavailableDetail()..mergeFromBuffer(data, registry);
  factory RoutingUnavailableDetail.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RoutingUnavailableDetail()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RoutingUnavailableDetail',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RoutingUnavailableDetail.$_createMessage)
    ..aE<RoutingRequirementKind>(1, _omitFieldNames ? '' : 'kind',
        enumValues: RoutingRequirementKind.values)
    ..aOS(2, _omitFieldNames ? '' : 'requested')
    ..pPS(3, _omitFieldNames ? '' : 'available')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RoutingUnavailableDetail clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RoutingUnavailableDetail copyWith(
          void Function(RoutingUnavailableDetail) updates) =>
      super.copyWith((message) => updates(message as RoutingUnavailableDetail))
          as RoutingUnavailableDetail;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RoutingUnavailableDetail() / RoutingUnavailableDetail.new instead')
  static RoutingUnavailableDetail create() => RoutingUnavailableDetail._();
  static $pb.GeneratedMessage $_createMessage() => RoutingUnavailableDetail._();
  @$core.override
  RoutingUnavailableDetail createEmptyInstance() =>
      RoutingUnavailableDetail._();
  @$core.pragma('dart2js:noInline')
  static RoutingUnavailableDetail getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RoutingUnavailableDetail>(
          RoutingUnavailableDetail.$_createMessage);
  static RoutingUnavailableDetail? _defaultInstance;

  @$pb.TagNumber(1)
  RoutingRequirementKind get kind => $_getN(0);
  @$pb.TagNumber(1)
  set kind(RoutingRequirementKind value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasKind() => $_has(0);
  @$pb.TagNumber(1)
  void clearKind() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get requested => $_getSZ(1);
  @$pb.TagNumber(2)
  set requested($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRequested() => $_has(1);
  @$pb.TagNumber(2)
  void clearRequested() => $_clearField(2);

  @$pb.TagNumber(3)
  $pb.PbList<$core.String> get available => $_getList(2);
}

class ModelCapability extends $pb.GeneratedMessage {
  factory ModelCapability({
    ModelProvider? provider,
    $core.String? model,
    $core.int? maxContextTokens,
    $core.String? engine,
    $core.bool? supportsVision,
    ProviderCapabilityRecord? capabilities,
    $core.String? engineId,
    LocalEngineKind? engineKind,
  }) {
    final result = ModelCapability._();
    if (provider != null) result.provider = provider;
    if (model != null) result.model = model;
    if (maxContextTokens != null) result.maxContextTokens = maxContextTokens;
    if (engine != null) result.engine = engine;
    if (supportsVision != null) result.supportsVision = supportsVision;
    if (capabilities != null) result.capabilities = capabilities;
    if (engineId != null) result.engineId = engineId;
    if (engineKind != null) result.engineKind = engineKind;
    return result;
  }

  ModelCapability._();

  factory ModelCapability.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ModelCapability()..mergeFromBuffer(data, registry);
  factory ModelCapability.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ModelCapability()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ModelCapability',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ModelCapability.$_createMessage)
    ..aE<ModelProvider>(1, _omitFieldNames ? '' : 'provider',
        enumValues: ModelProvider.values)
    ..aOS(2, _omitFieldNames ? '' : 'model')
    ..aI(3, _omitFieldNames ? '' : 'maxContextTokens')
    ..aOS(4, _omitFieldNames ? '' : 'engine')
    ..aOB(5, _omitFieldNames ? '' : 'supportsVision')
    ..aOM<ProviderCapabilityRecord>(6, _omitFieldNames ? '' : 'capabilities',
        subBuilder: ProviderCapabilityRecord.$_createMessage)
    ..aOS(7, _omitFieldNames ? '' : 'engineId')
    ..aE<LocalEngineKind>(8, _omitFieldNames ? '' : 'engineKind',
        enumValues: LocalEngineKind.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ModelCapability clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ModelCapability copyWith(void Function(ModelCapability) updates) =>
      super.copyWith((message) => updates(message as ModelCapability))
          as ModelCapability;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ModelCapability() / ModelCapability.new instead')
  static ModelCapability create() => ModelCapability._();
  static $pb.GeneratedMessage $_createMessage() => ModelCapability._();
  @$core.override
  ModelCapability createEmptyInstance() => ModelCapability._();
  @$core.pragma('dart2js:noInline')
  static ModelCapability getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ModelCapability>(
          ModelCapability.$_createMessage);
  static ModelCapability? _defaultInstance;

  @$pb.TagNumber(1)
  ModelProvider get provider => $_getN(0);
  @$pb.TagNumber(1)
  set provider(ModelProvider value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProvider() => $_has(0);
  @$pb.TagNumber(1)
  void clearProvider() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get model => $_getSZ(1);
  @$pb.TagNumber(2)
  set model($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasModel() => $_has(1);
  @$pb.TagNumber(2)
  void clearModel() => $_clearField(2);

  /// An operator-configured routing guarantee, not a value inferred from a
  /// provider label or model name.
  @$pb.TagNumber(3)
  $core.int get maxContextTokens => $_getIZ(2);
  @$pb.TagNumber(3)
  set maxContextTokens($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasMaxContextTokens() => $_has(2);
  @$pb.TagNumber(3)
  void clearMaxContextTokens() => $_clearField(3);

  /// Display label of the engine serving this model, such as "Ollama" or
  /// "ds4". Never used for routing.
  @$pb.TagNumber(4)
  $core.String get engine => $_getSZ(3);
  @$pb.TagNumber(4)
  set engine($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasEngine() => $_has(3);
  @$pb.TagNumber(4)
  void clearEngine() => $_clearField(4);

  /// Operator-declared vision capability for this model route. Image
  /// attachments are refused before enqueue unless this is true.
  @$pb.TagNumber(5)
  $core.bool get supportsVision => $_getBF(4);
  @$pb.TagNumber(5)
  set supportsVision($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasSupportsVision() => $_has(4);
  @$pb.TagNumber(5)
  void clearSupportsVision() => $_clearField(5);

  /// Versioned capability metadata (PROV-002): context/output limits,
  /// supported modalities, tool calling, native usage, and reasoning controls.
  @$pb.TagNumber(6)
  ProviderCapabilityRecord get capabilities => $_getN(5);
  @$pb.TagNumber(6)
  set capabilities(ProviderCapabilityRecord value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasCapabilities() => $_has(5);
  @$pb.TagNumber(6)
  void clearCapabilities() => $_clearField(6);
  @$pb.TagNumber(6)
  ProviderCapabilityRecord ensureCapabilities() => $_ensure(5);

  /// Canonical identifier for the local engine serving this model (for example
  /// "ollama", "ds4", or "openai"). Empty for remote providers or legacy
  /// workers.
  @$pb.TagNumber(7)
  $core.String get engineId => $_getSZ(6);
  @$pb.TagNumber(7)
  set engineId($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasEngineId() => $_has(6);
  @$pb.TagNumber(7)
  void clearEngineId() => $_clearField(7);

  /// Closed kind for the local engine serving this model.
  @$pb.TagNumber(8)
  LocalEngineKind get engineKind => $_getN(7);
  @$pb.TagNumber(8)
  set engineKind(LocalEngineKind value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasEngineKind() => $_has(7);
  @$pb.TagNumber(8)
  void clearEngineKind() => $_clearField(8);
}

/// One local inference engine advertised by the runtime on this machine (or a
/// first-class local engine stub when not yet configured/running).
class LocalEngineDescriptor extends $pb.GeneratedMessage {
  factory LocalEngineDescriptor({
    $core.String? engineId,
    LocalEngineKind? kind,
    $core.String? displayName,
    $core.String? model,
    $core.bool? available,
    $core.bool? isDefault,
    $core.int? maxContextTokens,
    $core.bool? supportsVision,
    ProviderCapabilityRecord? capabilities,
  }) {
    final result = LocalEngineDescriptor._();
    if (engineId != null) result.engineId = engineId;
    if (kind != null) result.kind = kind;
    if (displayName != null) result.displayName = displayName;
    if (model != null) result.model = model;
    if (available != null) result.available = available;
    if (isDefault != null) result.isDefault = isDefault;
    if (maxContextTokens != null) result.maxContextTokens = maxContextTokens;
    if (supportsVision != null) result.supportsVision = supportsVision;
    if (capabilities != null) result.capabilities = capabilities;
    return result;
  }

  LocalEngineDescriptor._();

  factory LocalEngineDescriptor.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      LocalEngineDescriptor()..mergeFromBuffer(data, registry);
  factory LocalEngineDescriptor.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      LocalEngineDescriptor()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'LocalEngineDescriptor',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: LocalEngineDescriptor.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'engineId')
    ..aE<LocalEngineKind>(2, _omitFieldNames ? '' : 'kind',
        enumValues: LocalEngineKind.values)
    ..aOS(3, _omitFieldNames ? '' : 'displayName')
    ..aOS(4, _omitFieldNames ? '' : 'model')
    ..aOB(5, _omitFieldNames ? '' : 'available')
    ..aOB(6, _omitFieldNames ? '' : 'isDefault')
    ..aI(7, _omitFieldNames ? '' : 'maxContextTokens')
    ..aOB(8, _omitFieldNames ? '' : 'supportsVision')
    ..aOM<ProviderCapabilityRecord>(9, _omitFieldNames ? '' : 'capabilities',
        subBuilder: ProviderCapabilityRecord.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  LocalEngineDescriptor clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  LocalEngineDescriptor copyWith(
          void Function(LocalEngineDescriptor) updates) =>
      super.copyWith((message) => updates(message as LocalEngineDescriptor))
          as LocalEngineDescriptor;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use LocalEngineDescriptor() / LocalEngineDescriptor.new instead')
  static LocalEngineDescriptor create() => LocalEngineDescriptor._();
  static $pb.GeneratedMessage $_createMessage() => LocalEngineDescriptor._();
  @$core.override
  LocalEngineDescriptor createEmptyInstance() => LocalEngineDescriptor._();
  @$core.pragma('dart2js:noInline')
  static LocalEngineDescriptor getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<LocalEngineDescriptor>(
          LocalEngineDescriptor.$_createMessage);
  static LocalEngineDescriptor? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get engineId => $_getSZ(0);
  @$pb.TagNumber(1)
  set engineId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasEngineId() => $_has(0);
  @$pb.TagNumber(1)
  void clearEngineId() => $_clearField(1);

  @$pb.TagNumber(2)
  LocalEngineKind get kind => $_getN(1);
  @$pb.TagNumber(2)
  set kind(LocalEngineKind value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasKind() => $_has(1);
  @$pb.TagNumber(2)
  void clearKind() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get displayName => $_getSZ(2);
  @$pb.TagNumber(3)
  set displayName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDisplayName() => $_has(2);
  @$pb.TagNumber(3)
  void clearDisplayName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get model => $_getSZ(3);
  @$pb.TagNumber(4)
  set model($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasModel() => $_has(3);
  @$pb.TagNumber(4)
  void clearModel() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get available => $_getBF(4);
  @$pb.TagNumber(5)
  set available($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAvailable() => $_has(4);
  @$pb.TagNumber(5)
  void clearAvailable() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get isDefault => $_getBF(5);
  @$pb.TagNumber(6)
  set isDefault($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasIsDefault() => $_has(5);
  @$pb.TagNumber(6)
  void clearIsDefault() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.int get maxContextTokens => $_getIZ(6);
  @$pb.TagNumber(7)
  set maxContextTokens($core.int value) => $_setSignedInt32(6, value);
  @$pb.TagNumber(7)
  $core.bool hasMaxContextTokens() => $_has(6);
  @$pb.TagNumber(7)
  void clearMaxContextTokens() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.bool get supportsVision => $_getBF(7);
  @$pb.TagNumber(8)
  set supportsVision($core.bool value) => $_setBool(7, value);
  @$pb.TagNumber(8)
  $core.bool hasSupportsVision() => $_has(7);
  @$pb.TagNumber(8)
  void clearSupportsVision() => $_clearField(8);

  @$pb.TagNumber(9)
  ProviderCapabilityRecord get capabilities => $_getN(8);
  @$pb.TagNumber(9)
  set capabilities(ProviderCapabilityRecord value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasCapabilities() => $_has(8);
  @$pb.TagNumber(9)
  void clearCapabilities() => $_clearField(9);
  @$pb.TagNumber(9)
  ProviderCapabilityRecord ensureCapabilities() => $_ensure(8);
}

class ProviderConfig extends $pb.GeneratedMessage {
  factory ProviderConfig({
    ModelProvider? provider,
    $core.bool? enabled,
    $core.String? defaultModel,
    $core.Iterable<ModelCapability>? models,
    $core.String? remoteEndpoint,
    $core.bool? requiresPerRunConsent,
  }) {
    final result = ProviderConfig._();
    if (provider != null) result.provider = provider;
    if (enabled != null) result.enabled = enabled;
    if (defaultModel != null) result.defaultModel = defaultModel;
    if (models != null) result.models.addAll(models);
    if (remoteEndpoint != null) result.remoteEndpoint = remoteEndpoint;
    if (requiresPerRunConsent != null)
      result.requiresPerRunConsent = requiresPerRunConsent;
    return result;
  }

  ProviderConfig._();

  factory ProviderConfig.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ProviderConfig()..mergeFromBuffer(data, registry);
  factory ProviderConfig.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ProviderConfig()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ProviderConfig',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ProviderConfig.$_createMessage)
    ..aE<ModelProvider>(1, _omitFieldNames ? '' : 'provider',
        enumValues: ModelProvider.values)
    ..aOB(2, _omitFieldNames ? '' : 'enabled')
    ..aOS(3, _omitFieldNames ? '' : 'defaultModel')
    ..pPM<ModelCapability>(4, _omitFieldNames ? '' : 'models',
        subBuilder: ModelCapability.$_createMessage)
    ..aOS(5, _omitFieldNames ? '' : 'remoteEndpoint')
    ..aOB(6, _omitFieldNames ? '' : 'requiresPerRunConsent')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ProviderConfig clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ProviderConfig copyWith(void Function(ProviderConfig) updates) =>
      super.copyWith((message) => updates(message as ProviderConfig))
          as ProviderConfig;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ProviderConfig() / ProviderConfig.new instead')
  static ProviderConfig create() => ProviderConfig._();
  static $pb.GeneratedMessage $_createMessage() => ProviderConfig._();
  @$core.override
  ProviderConfig createEmptyInstance() => ProviderConfig._();
  @$core.pragma('dart2js:noInline')
  static ProviderConfig getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ProviderConfig>(
          ProviderConfig.$_createMessage);
  static ProviderConfig? _defaultInstance;

  @$pb.TagNumber(1)
  ModelProvider get provider => $_getN(0);
  @$pb.TagNumber(1)
  set provider(ModelProvider value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProvider() => $_has(0);
  @$pb.TagNumber(1)
  void clearProvider() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get enabled => $_getBF(1);
  @$pb.TagNumber(2)
  set enabled($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEnabled() => $_has(1);
  @$pb.TagNumber(2)
  void clearEnabled() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get defaultModel => $_getSZ(2);
  @$pb.TagNumber(3)
  set defaultModel($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDefaultModel() => $_has(2);
  @$pb.TagNumber(3)
  void clearDefaultModel() => $_clearField(3);

  @$pb.TagNumber(4)
  $pb.PbList<ModelCapability> get models => $_getList(3);

  /// Canonical provider base endpoint. Empty for local providers.
  @$pb.TagNumber(5)
  $core.String get remoteEndpoint => $_getSZ(4);
  @$pb.TagNumber(5)
  set remoteEndpoint($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasRemoteEndpoint() => $_has(4);
  @$pb.TagNumber(5)
  void clearRemoteEndpoint() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get requiresPerRunConsent => $_getBF(5);
  @$pb.TagNumber(6)
  set requiresPerRunConsent($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasRequiresPerRunConsent() => $_has(5);
  @$pb.TagNumber(6)
  void clearRequiresPerRunConsent() => $_clearField(6);
}

class RemoteEgressDisclosure extends $pb.GeneratedMessage {
  factory RemoteEgressDisclosure({
    $core.String? challenge,
    ModelProvider? provider,
    $core.String? model,
    $core.String? endpoint,
    $core.String? endpointHost,
    $core.String? externalAgentId,
    $core.Iterable<EgressDataCategory>? dataCategories,
    $0.Timestamp? expiresAt,
    $core.Iterable<RemoteMcpEgressDestination>? remoteMcpServers,
    $core.Iterable<$core.String>? selectedTools,
    $core.Iterable<IntegrationEgressDestination>? integrationEndpoints,
    $core.Iterable<SkillEgressDisclosure>? skills,
    $core.Iterable<MemoryEgressDisclosure>? memoryNotes,
    $core.bool? memoryProfileMayBeSent,
    $core.Iterable<WebEgressDestination>? webDestinations,
    $core.Iterable<WebhookEgressDestination>? webhookEndpoints,
    $core.Iterable<A2aPeerEgressDestination>? a2aPeers,
    $core.bool? remoteMcpDeferredPolling,
    AttachmentEgressDisclosure? attachments,
    $core.String? agentHarnessId,
    $core.String? agentHarnessVendor,
    $core.String? agentHarnessProfileId,
    $core.String? agentHarnessGovernanceMode,
    $core.bool? agentHarnessEphemeralSession,
    $core.bool? agentHarnessMcpBridgeEnabled,
    $core.String? agentHarnessTransport,
  }) {
    final result = RemoteEgressDisclosure._();
    if (challenge != null) result.challenge = challenge;
    if (provider != null) result.provider = provider;
    if (model != null) result.model = model;
    if (endpoint != null) result.endpoint = endpoint;
    if (endpointHost != null) result.endpointHost = endpointHost;
    if (externalAgentId != null) result.externalAgentId = externalAgentId;
    if (dataCategories != null) result.dataCategories.addAll(dataCategories);
    if (expiresAt != null) result.expiresAt = expiresAt;
    if (remoteMcpServers != null)
      result.remoteMcpServers.addAll(remoteMcpServers);
    if (selectedTools != null) result.selectedTools.addAll(selectedTools);
    if (integrationEndpoints != null)
      result.integrationEndpoints.addAll(integrationEndpoints);
    if (skills != null) result.skills.addAll(skills);
    if (memoryNotes != null) result.memoryNotes.addAll(memoryNotes);
    if (memoryProfileMayBeSent != null)
      result.memoryProfileMayBeSent = memoryProfileMayBeSent;
    if (webDestinations != null) result.webDestinations.addAll(webDestinations);
    if (webhookEndpoints != null)
      result.webhookEndpoints.addAll(webhookEndpoints);
    if (a2aPeers != null) result.a2aPeers.addAll(a2aPeers);
    if (remoteMcpDeferredPolling != null)
      result.remoteMcpDeferredPolling = remoteMcpDeferredPolling;
    if (attachments != null) result.attachments = attachments;
    if (agentHarnessId != null) result.agentHarnessId = agentHarnessId;
    if (agentHarnessVendor != null)
      result.agentHarnessVendor = agentHarnessVendor;
    if (agentHarnessProfileId != null)
      result.agentHarnessProfileId = agentHarnessProfileId;
    if (agentHarnessGovernanceMode != null)
      result.agentHarnessGovernanceMode = agentHarnessGovernanceMode;
    if (agentHarnessEphemeralSession != null)
      result.agentHarnessEphemeralSession = agentHarnessEphemeralSession;
    if (agentHarnessMcpBridgeEnabled != null)
      result.agentHarnessMcpBridgeEnabled = agentHarnessMcpBridgeEnabled;
    if (agentHarnessTransport != null)
      result.agentHarnessTransport = agentHarnessTransport;
    return result;
  }

  RemoteEgressDisclosure._();

  factory RemoteEgressDisclosure.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoteEgressDisclosure()..mergeFromBuffer(data, registry);
  factory RemoteEgressDisclosure.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoteEgressDisclosure()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoteEgressDisclosure',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RemoteEgressDisclosure.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'challenge')
    ..aE<ModelProvider>(2, _omitFieldNames ? '' : 'provider',
        enumValues: ModelProvider.values)
    ..aOS(3, _omitFieldNames ? '' : 'model')
    ..aOS(4, _omitFieldNames ? '' : 'endpoint')
    ..aOS(5, _omitFieldNames ? '' : 'endpointHost')
    ..aOS(6, _omitFieldNames ? '' : 'externalAgentId')
    ..pc<EgressDataCategory>(
        7, _omitFieldNames ? '' : 'dataCategories', $pb.PbFieldType.KE,
        valueOf: EgressDataCategory.valueOf,
        enumValues: EgressDataCategory.values,
        defaultEnumValue: EgressDataCategory.EGRESS_DATA_CATEGORY_UNSPECIFIED)
    ..aOM<$0.Timestamp>(8, _omitFieldNames ? '' : 'expiresAt',
        subBuilder: $0.Timestamp.$_createMessage)
    ..pPM<RemoteMcpEgressDestination>(
        9, _omitFieldNames ? '' : 'remoteMcpServers',
        subBuilder: RemoteMcpEgressDestination.$_createMessage)
    ..pPS(10, _omitFieldNames ? '' : 'selectedTools')
    ..pPM<IntegrationEgressDestination>(
        11, _omitFieldNames ? '' : 'integrationEndpoints',
        subBuilder: IntegrationEgressDestination.$_createMessage)
    ..pPM<SkillEgressDisclosure>(12, _omitFieldNames ? '' : 'skills',
        subBuilder: SkillEgressDisclosure.$_createMessage)
    ..pPM<MemoryEgressDisclosure>(13, _omitFieldNames ? '' : 'memoryNotes',
        subBuilder: MemoryEgressDisclosure.$_createMessage)
    ..aOB(14, _omitFieldNames ? '' : 'memoryProfileMayBeSent')
    ..pPM<WebEgressDestination>(15, _omitFieldNames ? '' : 'webDestinations',
        subBuilder: WebEgressDestination.$_createMessage)
    ..pPM<WebhookEgressDestination>(
        16, _omitFieldNames ? '' : 'webhookEndpoints',
        subBuilder: WebhookEgressDestination.$_createMessage)
    ..pPM<A2aPeerEgressDestination>(17, _omitFieldNames ? '' : 'a2aPeers',
        subBuilder: A2aPeerEgressDestination.$_createMessage)
    ..aOB(18, _omitFieldNames ? '' : 'remoteMcpDeferredPolling')
    ..aOM<AttachmentEgressDisclosure>(19, _omitFieldNames ? '' : 'attachments',
        subBuilder: AttachmentEgressDisclosure.$_createMessage)
    ..aOS(20, _omitFieldNames ? '' : 'agentHarnessId')
    ..aOS(21, _omitFieldNames ? '' : 'agentHarnessVendor')
    ..aOS(22, _omitFieldNames ? '' : 'agentHarnessProfileId')
    ..aOS(23, _omitFieldNames ? '' : 'agentHarnessGovernanceMode')
    ..aOB(24, _omitFieldNames ? '' : 'agentHarnessEphemeralSession')
    ..aOB(25, _omitFieldNames ? '' : 'agentHarnessMcpBridgeEnabled')
    ..aOS(26, _omitFieldNames ? '' : 'agentHarnessTransport')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoteEgressDisclosure clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoteEgressDisclosure copyWith(
          void Function(RemoteEgressDisclosure) updates) =>
      super.copyWith((message) => updates(message as RemoteEgressDisclosure))
          as RemoteEgressDisclosure;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RemoteEgressDisclosure() / RemoteEgressDisclosure.new instead')
  static RemoteEgressDisclosure create() => RemoteEgressDisclosure._();
  static $pb.GeneratedMessage $_createMessage() => RemoteEgressDisclosure._();
  @$core.override
  RemoteEgressDisclosure createEmptyInstance() => RemoteEgressDisclosure._();
  @$core.pragma('dart2js:noInline')
  static RemoteEgressDisclosure getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoteEgressDisclosure>(
          RemoteEgressDisclosure.$_createMessage);
  static RemoteEgressDisclosure? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get challenge => $_getSZ(0);
  @$pb.TagNumber(1)
  set challenge($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasChallenge() => $_has(0);
  @$pb.TagNumber(1)
  void clearChallenge() => $_clearField(1);

  @$pb.TagNumber(2)
  ModelProvider get provider => $_getN(1);
  @$pb.TagNumber(2)
  set provider(ModelProvider value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProvider() => $_has(1);
  @$pb.TagNumber(2)
  void clearProvider() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get model => $_getSZ(2);
  @$pb.TagNumber(3)
  set model($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasModel() => $_has(2);
  @$pb.TagNumber(3)
  void clearModel() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get endpoint => $_getSZ(3);
  @$pb.TagNumber(4)
  set endpoint($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasEndpoint() => $_has(3);
  @$pb.TagNumber(4)
  void clearEndpoint() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get endpointHost => $_getSZ(4);
  @$pb.TagNumber(5)
  set endpointHost($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasEndpointHost() => $_has(4);
  @$pb.TagNumber(5)
  void clearEndpointHost() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get externalAgentId => $_getSZ(5);
  @$pb.TagNumber(6)
  set externalAgentId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasExternalAgentId() => $_has(5);
  @$pb.TagNumber(6)
  void clearExternalAgentId() => $_clearField(6);

  @$pb.TagNumber(7)
  $pb.PbList<EgressDataCategory> get dataCategories => $_getList(6);

  @$pb.TagNumber(8)
  $0.Timestamp get expiresAt => $_getN(7);
  @$pb.TagNumber(8)
  set expiresAt($0.Timestamp value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasExpiresAt() => $_has(7);
  @$pb.TagNumber(8)
  void clearExpiresAt() => $_clearField(8);
  @$pb.TagNumber(8)
  $0.Timestamp ensureExpiresAt() => $_ensure(7);

  @$pb.TagNumber(9)
  $pb.PbList<RemoteMcpEgressDestination> get remoteMcpServers => $_getList(8);

  @$pb.TagNumber(10)
  $pb.PbList<$core.String> get selectedTools => $_getList(9);

  @$pb.TagNumber(11)
  $pb.PbList<IntegrationEgressDestination> get integrationEndpoints =>
      $_getList(10);

  @$pb.TagNumber(12)
  $pb.PbList<SkillEgressDisclosure> get skills => $_getList(11);

  /// Memory that would leave the machine, named note by note. The disclosure is
  /// what the user reads before consenting, so it carries titles and vault
  /// paths and never the signed snapshot fingerprint the run-owned decision
  /// uses internally.
  @$pb.TagNumber(13)
  $pb.PbList<MemoryEgressDisclosure> get memoryNotes => $_getList(12);

  @$pb.TagNumber(14)
  $core.bool get memoryProfileMayBeSent => $_getBF(13);
  @$pb.TagNumber(14)
  set memoryProfileMayBeSent($core.bool value) => $_setBool(13, value);
  @$pb.TagNumber(14)
  $core.bool hasMemoryProfileMayBeSent() => $_has(13);
  @$pb.TagNumber(14)
  void clearMemoryProfileMayBeSent() => $_clearField(14);

  @$pb.TagNumber(15)
  $pb.PbList<WebEgressDestination> get webDestinations => $_getList(14);

  @$pb.TagNumber(16)
  $pb.PbList<WebhookEgressDestination> get webhookEndpoints => $_getList(15);

  @$pb.TagNumber(17)
  $pb.PbList<A2aPeerEgressDestination> get a2aPeers => $_getList(16);

  /// True when deferred remote MCP task polling (tasks/get) and cooperative
  /// cancellation (tasks/cancel) may continue to the disclosed remote MCP
  /// endpoint(s) after the initial turn completes, up to the operation deadline.
  @$pb.TagNumber(18)
  $core.bool get remoteMcpDeferredPolling => $_getBF(17);
  @$pb.TagNumber(18)
  set remoteMcpDeferredPolling($core.bool value) => $_setBool(17, value);
  @$pb.TagNumber(18)
  $core.bool hasRemoteMcpDeferredPolling() => $_has(17);
  @$pb.TagNumber(18)
  void clearRemoteMcpDeferredPolling() => $_clearField(18);

  /// Explicit summary of staged attachments (counts by kind and sanitized
  /// metadata) that would leave the machine on this run (MOD-001/MOD-002/MOD-003).
  @$pb.TagNumber(19)
  AttachmentEgressDisclosure get attachments => $_getN(18);
  @$pb.TagNumber(19)
  set attachments(AttachmentEgressDisclosure value) => $_setField(19, value);
  @$pb.TagNumber(19)
  $core.bool hasAttachments() => $_has(18);
  @$pb.TagNumber(19)
  void clearAttachments() => $_clearField(19);
  @$pb.TagNumber(19)
  AttachmentEgressDisclosure ensureAttachments() => $_ensure(18);

  /// External agent harness disclosure fields (non-empty only when the
  /// conversation is routed to a configured AgentHarness).
  @$pb.TagNumber(20)
  $core.String get agentHarnessId => $_getSZ(19);
  @$pb.TagNumber(20)
  set agentHarnessId($core.String value) => $_setString(19, value);
  @$pb.TagNumber(20)
  $core.bool hasAgentHarnessId() => $_has(19);
  @$pb.TagNumber(20)
  void clearAgentHarnessId() => $_clearField(20);

  @$pb.TagNumber(21)
  $core.String get agentHarnessVendor => $_getSZ(20);
  @$pb.TagNumber(21)
  set agentHarnessVendor($core.String value) => $_setString(20, value);
  @$pb.TagNumber(21)
  $core.bool hasAgentHarnessVendor() => $_has(20);
  @$pb.TagNumber(21)
  void clearAgentHarnessVendor() => $_clearField(21);

  @$pb.TagNumber(22)
  $core.String get agentHarnessProfileId => $_getSZ(21);
  @$pb.TagNumber(22)
  set agentHarnessProfileId($core.String value) => $_setString(21, value);
  @$pb.TagNumber(22)
  $core.bool hasAgentHarnessProfileId() => $_has(21);
  @$pb.TagNumber(22)
  void clearAgentHarnessProfileId() => $_clearField(22);

  @$pb.TagNumber(23)
  $core.String get agentHarnessGovernanceMode => $_getSZ(22);
  @$pb.TagNumber(23)
  set agentHarnessGovernanceMode($core.String value) => $_setString(22, value);
  @$pb.TagNumber(23)
  $core.bool hasAgentHarnessGovernanceMode() => $_has(22);
  @$pb.TagNumber(23)
  void clearAgentHarnessGovernanceMode() => $_clearField(23);

  @$pb.TagNumber(24)
  $core.bool get agentHarnessEphemeralSession => $_getBF(23);
  @$pb.TagNumber(24)
  set agentHarnessEphemeralSession($core.bool value) => $_setBool(23, value);
  @$pb.TagNumber(24)
  $core.bool hasAgentHarnessEphemeralSession() => $_has(23);
  @$pb.TagNumber(24)
  void clearAgentHarnessEphemeralSession() => $_clearField(24);

  @$pb.TagNumber(25)
  $core.bool get agentHarnessMcpBridgeEnabled => $_getBF(24);
  @$pb.TagNumber(25)
  set agentHarnessMcpBridgeEnabled($core.bool value) => $_setBool(24, value);
  @$pb.TagNumber(25)
  $core.bool hasAgentHarnessMcpBridgeEnabled() => $_has(24);
  @$pb.TagNumber(25)
  void clearAgentHarnessMcpBridgeEnabled() => $_clearField(25);

  @$pb.TagNumber(26)
  $core.String get agentHarnessTransport => $_getSZ(25);
  @$pb.TagNumber(26)
  set agentHarnessTransport($core.String value) => $_setString(25, value);
  @$pb.TagNumber(26)
  $core.bool hasAgentHarnessTransport() => $_has(25);
  @$pb.TagNumber(26)
  void clearAgentHarnessTransport() => $_clearField(26);
}

class AttachmentEgressDisclosure extends $pb.GeneratedMessage {
  factory AttachmentEgressDisclosure({
    $core.int? imageCount,
    $core.int? audioCount,
    $core.int? fileCount,
    $fixnum.Int64? totalBytes,
    $core.Iterable<AttachmentEgressItem>? items,
  }) {
    final result = AttachmentEgressDisclosure._();
    if (imageCount != null) result.imageCount = imageCount;
    if (audioCount != null) result.audioCount = audioCount;
    if (fileCount != null) result.fileCount = fileCount;
    if (totalBytes != null) result.totalBytes = totalBytes;
    if (items != null) result.items.addAll(items);
    return result;
  }

  AttachmentEgressDisclosure._();

  factory AttachmentEgressDisclosure.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AttachmentEgressDisclosure()..mergeFromBuffer(data, registry);
  factory AttachmentEgressDisclosure.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AttachmentEgressDisclosure()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AttachmentEgressDisclosure',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: AttachmentEgressDisclosure.$_createMessage)
    ..aI(1, _omitFieldNames ? '' : 'imageCount')
    ..aI(2, _omitFieldNames ? '' : 'audioCount')
    ..aI(3, _omitFieldNames ? '' : 'fileCount')
    ..aInt64(4, _omitFieldNames ? '' : 'totalBytes')
    ..pPM<AttachmentEgressItem>(5, _omitFieldNames ? '' : 'items',
        subBuilder: AttachmentEgressItem.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AttachmentEgressDisclosure clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AttachmentEgressDisclosure copyWith(
          void Function(AttachmentEgressDisclosure) updates) =>
      super.copyWith(
              (message) => updates(message as AttachmentEgressDisclosure))
          as AttachmentEgressDisclosure;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AttachmentEgressDisclosure() / AttachmentEgressDisclosure.new instead')
  static AttachmentEgressDisclosure create() => AttachmentEgressDisclosure._();
  static $pb.GeneratedMessage $_createMessage() =>
      AttachmentEgressDisclosure._();
  @$core.override
  AttachmentEgressDisclosure createEmptyInstance() =>
      AttachmentEgressDisclosure._();
  @$core.pragma('dart2js:noInline')
  static AttachmentEgressDisclosure getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AttachmentEgressDisclosure>(
          AttachmentEgressDisclosure.$_createMessage);
  static AttachmentEgressDisclosure? _defaultInstance;

  @$pb.TagNumber(1)
  $core.int get imageCount => $_getIZ(0);
  @$pb.TagNumber(1)
  set imageCount($core.int value) => $_setSignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasImageCount() => $_has(0);
  @$pb.TagNumber(1)
  void clearImageCount() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.int get audioCount => $_getIZ(1);
  @$pb.TagNumber(2)
  set audioCount($core.int value) => $_setSignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAudioCount() => $_has(1);
  @$pb.TagNumber(2)
  void clearAudioCount() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get fileCount => $_getIZ(2);
  @$pb.TagNumber(3)
  set fileCount($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasFileCount() => $_has(2);
  @$pb.TagNumber(3)
  void clearFileCount() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get totalBytes => $_getI64(3);
  @$pb.TagNumber(4)
  set totalBytes($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTotalBytes() => $_has(3);
  @$pb.TagNumber(4)
  void clearTotalBytes() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<AttachmentEgressItem> get items => $_getList(4);
}

class AttachmentEgressItem extends $pb.GeneratedMessage {
  factory AttachmentEgressItem({
    $core.String? attachmentId,
    $core.String? kind,
    $core.String? mimeType,
    $core.String? displayName,
    $fixnum.Int64? sizeBytes,
    $core.String? sha256,
    $core.bool? metadataStripped,
    $core.bool? hasTranscript,
  }) {
    final result = AttachmentEgressItem._();
    if (attachmentId != null) result.attachmentId = attachmentId;
    if (kind != null) result.kind = kind;
    if (mimeType != null) result.mimeType = mimeType;
    if (displayName != null) result.displayName = displayName;
    if (sizeBytes != null) result.sizeBytes = sizeBytes;
    if (sha256 != null) result.sha256 = sha256;
    if (metadataStripped != null) result.metadataStripped = metadataStripped;
    if (hasTranscript != null) result.hasTranscript = hasTranscript;
    return result;
  }

  AttachmentEgressItem._();

  factory AttachmentEgressItem.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AttachmentEgressItem()..mergeFromBuffer(data, registry);
  factory AttachmentEgressItem.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AttachmentEgressItem()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AttachmentEgressItem',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: AttachmentEgressItem.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'attachmentId')
    ..aOS(2, _omitFieldNames ? '' : 'kind')
    ..aOS(3, _omitFieldNames ? '' : 'mimeType')
    ..aOS(4, _omitFieldNames ? '' : 'displayName')
    ..aInt64(5, _omitFieldNames ? '' : 'sizeBytes')
    ..aOS(6, _omitFieldNames ? '' : 'sha256')
    ..aOB(7, _omitFieldNames ? '' : 'metadataStripped')
    ..aOB(8, _omitFieldNames ? '' : 'hasTranscript')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AttachmentEgressItem clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AttachmentEgressItem copyWith(void Function(AttachmentEgressItem) updates) =>
      super.copyWith((message) => updates(message as AttachmentEgressItem))
          as AttachmentEgressItem;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AttachmentEgressItem() / AttachmentEgressItem.new instead')
  static AttachmentEgressItem create() => AttachmentEgressItem._();
  static $pb.GeneratedMessage $_createMessage() => AttachmentEgressItem._();
  @$core.override
  AttachmentEgressItem createEmptyInstance() => AttachmentEgressItem._();
  @$core.pragma('dart2js:noInline')
  static AttachmentEgressItem getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AttachmentEgressItem>(
          AttachmentEgressItem.$_createMessage);
  static AttachmentEgressItem? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get attachmentId => $_getSZ(0);
  @$pb.TagNumber(1)
  set attachmentId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAttachmentId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttachmentId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get kind => $_getSZ(1);
  @$pb.TagNumber(2)
  set kind($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasKind() => $_has(1);
  @$pb.TagNumber(2)
  void clearKind() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get mimeType => $_getSZ(2);
  @$pb.TagNumber(3)
  set mimeType($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasMimeType() => $_has(2);
  @$pb.TagNumber(3)
  void clearMimeType() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get displayName => $_getSZ(3);
  @$pb.TagNumber(4)
  set displayName($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasDisplayName() => $_has(3);
  @$pb.TagNumber(4)
  void clearDisplayName() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get sizeBytes => $_getI64(4);
  @$pb.TagNumber(5)
  set sizeBytes($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasSizeBytes() => $_has(4);
  @$pb.TagNumber(5)
  void clearSizeBytes() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get sha256 => $_getSZ(5);
  @$pb.TagNumber(6)
  set sha256($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasSha256() => $_has(5);
  @$pb.TagNumber(6)
  void clearSha256() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.bool get metadataStripped => $_getBF(6);
  @$pb.TagNumber(7)
  set metadataStripped($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasMetadataStripped() => $_has(6);
  @$pb.TagNumber(7)
  void clearMetadataStripped() => $_clearField(7);

  /// True when an audio attachment carries a derived transcript that will be
  /// included in the prompt sent off this machine.
  @$pb.TagNumber(8)
  $core.bool get hasTranscript => $_getBF(7);
  @$pb.TagNumber(8)
  set hasTranscript($core.bool value) => $_setBool(7, value);
  @$pb.TagNumber(8)
  $core.bool hasHasTranscript() => $_has(7);
  @$pb.TagNumber(8)
  void clearHasTranscript() => $_clearField(8);
}

class WebEgressDestination extends $pb.GeneratedMessage {
  factory WebEgressDestination({
    $core.String? kind,
    $core.String? displayName,
    $core.String? endpoint,
    $core.String? endpointHost,
    $core.Iterable<$core.String>? tools,
    $core.Iterable<$core.String>? allowedDomains,
    $core.Iterable<$core.String>? deniedDomains,
  }) {
    final result = WebEgressDestination._();
    if (kind != null) result.kind = kind;
    if (displayName != null) result.displayName = displayName;
    if (endpoint != null) result.endpoint = endpoint;
    if (endpointHost != null) result.endpointHost = endpointHost;
    if (tools != null) result.tools.addAll(tools);
    if (allowedDomains != null) result.allowedDomains.addAll(allowedDomains);
    if (deniedDomains != null) result.deniedDomains.addAll(deniedDomains);
    return result;
  }

  WebEgressDestination._();

  factory WebEgressDestination.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WebEgressDestination()..mergeFromBuffer(data, registry);
  factory WebEgressDestination.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WebEgressDestination()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WebEgressDestination',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: WebEgressDestination.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'kind')
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOS(3, _omitFieldNames ? '' : 'endpoint')
    ..aOS(4, _omitFieldNames ? '' : 'endpointHost')
    ..pPS(5, _omitFieldNames ? '' : 'tools')
    ..pPS(6, _omitFieldNames ? '' : 'allowedDomains')
    ..pPS(7, _omitFieldNames ? '' : 'deniedDomains')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WebEgressDestination clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WebEgressDestination copyWith(void Function(WebEgressDestination) updates) =>
      super.copyWith((message) => updates(message as WebEgressDestination))
          as WebEgressDestination;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use WebEgressDestination() / WebEgressDestination.new instead')
  static WebEgressDestination create() => WebEgressDestination._();
  static $pb.GeneratedMessage $_createMessage() => WebEgressDestination._();
  @$core.override
  WebEgressDestination createEmptyInstance() => WebEgressDestination._();
  @$core.pragma('dart2js:noInline')
  static WebEgressDestination getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<WebEgressDestination>(
          WebEgressDestination.$_createMessage);
  static WebEgressDestination? _defaultInstance;

  /// "fetch" for web.fetch or "search" for web.search.
  @$pb.TagNumber(1)
  $core.String get kind => $_getSZ(0);
  @$pb.TagNumber(1)
  set kind($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasKind() => $_has(0);
  @$pb.TagNumber(1)
  void clearKind() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  /// Canonical HTTPS endpoint for web.search; empty for web.fetch.
  @$pb.TagNumber(3)
  $core.String get endpoint => $_getSZ(2);
  @$pb.TagNumber(3)
  set endpoint($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasEndpoint() => $_has(2);
  @$pb.TagNumber(3)
  void clearEndpoint() => $_clearField(3);

  /// Host or scope shown in disclosures and run notices.
  @$pb.TagNumber(4)
  $core.String get endpointHost => $_getSZ(3);
  @$pb.TagNumber(4)
  set endpointHost($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasEndpointHost() => $_has(3);
  @$pb.TagNumber(4)
  void clearEndpointHost() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<$core.String> get tools => $_getList(4);

  @$pb.TagNumber(6)
  $pb.PbList<$core.String> get allowedDomains => $_getList(5);

  @$pb.TagNumber(7)
  $pb.PbList<$core.String> get deniedDomains => $_getList(6);
}

class MemoryEgressDisclosure extends $pb.GeneratedMessage {
  factory MemoryEgressDisclosure({
    $core.String? noteId,
    $core.String? title,
    $core.String? vaultPath,
    MemoryTier? tier,
    $core.bool? bodyMayBeSent,
    MemorySensitivity? sensitivity,
  }) {
    final result = MemoryEgressDisclosure._();
    if (noteId != null) result.noteId = noteId;
    if (title != null) result.title = title;
    if (vaultPath != null) result.vaultPath = vaultPath;
    if (tier != null) result.tier = tier;
    if (bodyMayBeSent != null) result.bodyMayBeSent = bodyMayBeSent;
    if (sensitivity != null) result.sensitivity = sensitivity;
    return result;
  }

  MemoryEgressDisclosure._();

  factory MemoryEgressDisclosure.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryEgressDisclosure()..mergeFromBuffer(data, registry);
  factory MemoryEgressDisclosure.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryEgressDisclosure()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MemoryEgressDisclosure',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: MemoryEgressDisclosure.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'noteId')
    ..aOS(2, _omitFieldNames ? '' : 'title')
    ..aOS(3, _omitFieldNames ? '' : 'vaultPath')
    ..aE<MemoryTier>(4, _omitFieldNames ? '' : 'tier',
        enumValues: MemoryTier.values)
    ..aOB(5, _omitFieldNames ? '' : 'bodyMayBeSent')
    ..aE<MemorySensitivity>(6, _omitFieldNames ? '' : 'sensitivity',
        enumValues: MemorySensitivity.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryEgressDisclosure clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryEgressDisclosure copyWith(
          void Function(MemoryEgressDisclosure) updates) =>
      super.copyWith((message) => updates(message as MemoryEgressDisclosure))
          as MemoryEgressDisclosure;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use MemoryEgressDisclosure() / MemoryEgressDisclosure.new instead')
  static MemoryEgressDisclosure create() => MemoryEgressDisclosure._();
  static $pb.GeneratedMessage $_createMessage() => MemoryEgressDisclosure._();
  @$core.override
  MemoryEgressDisclosure createEmptyInstance() => MemoryEgressDisclosure._();
  @$core.pragma('dart2js:noInline')
  static MemoryEgressDisclosure getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<MemoryEgressDisclosure>(
          MemoryEgressDisclosure.$_createMessage);
  static MemoryEgressDisclosure? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get noteId => $_getSZ(0);
  @$pb.TagNumber(1)
  set noteId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasNoteId() => $_has(0);
  @$pb.TagNumber(1)
  void clearNoteId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get title => $_getSZ(1);
  @$pb.TagNumber(2)
  set title($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTitle() => $_has(1);
  @$pb.TagNumber(2)
  void clearTitle() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get vaultPath => $_getSZ(2);
  @$pb.TagNumber(3)
  set vaultPath($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasVaultPath() => $_has(2);
  @$pb.TagNumber(3)
  void clearVaultPath() => $_clearField(3);

  @$pb.TagNumber(4)
  MemoryTier get tier => $_getN(3);
  @$pb.TagNumber(4)
  set tier(MemoryTier value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasTier() => $_has(3);
  @$pb.TagNumber(4)
  void clearTier() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get bodyMayBeSent => $_getBF(4);
  @$pb.TagNumber(5)
  set bodyMayBeSent($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasBodyMayBeSent() => $_has(4);
  @$pb.TagNumber(5)
  void clearBodyMayBeSent() => $_clearField(5);

  @$pb.TagNumber(6)
  MemorySensitivity get sensitivity => $_getN(5);
  @$pb.TagNumber(6)
  set sensitivity(MemorySensitivity value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasSensitivity() => $_has(5);
  @$pb.TagNumber(6)
  void clearSensitivity() => $_clearField(6);
}

class SkillEgressDisclosure extends $pb.GeneratedMessage {
  factory SkillEgressDisclosure({
    $core.String? skillId,
    $core.String? displayName,
    $core.bool? bodyMayBeSent,
  }) {
    final result = SkillEgressDisclosure._();
    if (skillId != null) result.skillId = skillId;
    if (displayName != null) result.displayName = displayName;
    if (bodyMayBeSent != null) result.bodyMayBeSent = bodyMayBeSent;
    return result;
  }

  SkillEgressDisclosure._();

  factory SkillEgressDisclosure.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillEgressDisclosure()..mergeFromBuffer(data, registry);
  factory SkillEgressDisclosure.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillEgressDisclosure()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SkillEgressDisclosure',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SkillEgressDisclosure.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'skillId')
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOB(3, _omitFieldNames ? '' : 'bodyMayBeSent')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillEgressDisclosure clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillEgressDisclosure copyWith(
          void Function(SkillEgressDisclosure) updates) =>
      super.copyWith((message) => updates(message as SkillEgressDisclosure))
          as SkillEgressDisclosure;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SkillEgressDisclosure() / SkillEgressDisclosure.new instead')
  static SkillEgressDisclosure create() => SkillEgressDisclosure._();
  static $pb.GeneratedMessage $_createMessage() => SkillEgressDisclosure._();
  @$core.override
  SkillEgressDisclosure createEmptyInstance() => SkillEgressDisclosure._();
  @$core.pragma('dart2js:noInline')
  static SkillEgressDisclosure getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SkillEgressDisclosure>(
          SkillEgressDisclosure.$_createMessage);
  static SkillEgressDisclosure? _defaultInstance;

  /// Raw identity, not sanitized or length-capped. Render display_name, never
  /// this field.
  @$pb.TagNumber(1)
  $core.String get skillId => $_getSZ(0);
  @$pb.TagNumber(1)
  set skillId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSkillId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSkillId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get bodyMayBeSent => $_getBF(2);
  @$pb.TagNumber(3)
  set bodyMayBeSent($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasBodyMayBeSent() => $_has(2);
  @$pb.TagNumber(3)
  void clearBodyMayBeSent() => $_clearField(3);
}

class RemoteMcpEgressDestination extends $pb.GeneratedMessage {
  factory RemoteMcpEgressDestination({
    $core.String? serverName,
    $core.String? endpoint,
    $core.String? endpointHost,
  }) {
    final result = RemoteMcpEgressDestination._();
    if (serverName != null) result.serverName = serverName;
    if (endpoint != null) result.endpoint = endpoint;
    if (endpointHost != null) result.endpointHost = endpointHost;
    return result;
  }

  RemoteMcpEgressDestination._();

  factory RemoteMcpEgressDestination.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoteMcpEgressDestination()..mergeFromBuffer(data, registry);
  factory RemoteMcpEgressDestination.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoteMcpEgressDestination()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoteMcpEgressDestination',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RemoteMcpEgressDestination.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'serverName')
    ..aOS(2, _omitFieldNames ? '' : 'endpoint')
    ..aOS(3, _omitFieldNames ? '' : 'endpointHost')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoteMcpEgressDestination clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoteMcpEgressDestination copyWith(
          void Function(RemoteMcpEgressDestination) updates) =>
      super.copyWith(
              (message) => updates(message as RemoteMcpEgressDestination))
          as RemoteMcpEgressDestination;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RemoteMcpEgressDestination() / RemoteMcpEgressDestination.new instead')
  static RemoteMcpEgressDestination create() => RemoteMcpEgressDestination._();
  static $pb.GeneratedMessage $_createMessage() =>
      RemoteMcpEgressDestination._();
  @$core.override
  RemoteMcpEgressDestination createEmptyInstance() =>
      RemoteMcpEgressDestination._();
  @$core.pragma('dart2js:noInline')
  static RemoteMcpEgressDestination getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoteMcpEgressDestination>(
          RemoteMcpEgressDestination.$_createMessage);
  static RemoteMcpEgressDestination? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get serverName => $_getSZ(0);
  @$pb.TagNumber(1)
  set serverName($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasServerName() => $_has(0);
  @$pb.TagNumber(1)
  void clearServerName() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get endpoint => $_getSZ(1);
  @$pb.TagNumber(2)
  set endpoint($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEndpoint() => $_has(1);
  @$pb.TagNumber(2)
  void clearEndpoint() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get endpointHost => $_getSZ(2);
  @$pb.TagNumber(3)
  set endpointHost($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasEndpointHost() => $_has(2);
  @$pb.TagNumber(3)
  void clearEndpointHost() => $_clearField(3);
}

class IntegrationEgressDestination extends $pb.GeneratedMessage {
  factory IntegrationEgressDestination({
    $core.String? endpoint,
    $core.String? endpointHost,
    $core.String? connectionId,
    $core.String? displayName,
    $core.Iterable<$core.String>? tools,
  }) {
    final result = IntegrationEgressDestination._();
    if (endpoint != null) result.endpoint = endpoint;
    if (endpointHost != null) result.endpointHost = endpointHost;
    if (connectionId != null) result.connectionId = connectionId;
    if (displayName != null) result.displayName = displayName;
    if (tools != null) result.tools.addAll(tools);
    return result;
  }

  IntegrationEgressDestination._();

  factory IntegrationEgressDestination.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      IntegrationEgressDestination()..mergeFromBuffer(data, registry);
  factory IntegrationEgressDestination.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      IntegrationEgressDestination()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'IntegrationEgressDestination',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: IntegrationEgressDestination.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'endpoint')
    ..aOS(2, _omitFieldNames ? '' : 'endpointHost')
    ..aOS(3, _omitFieldNames ? '' : 'connectionId')
    ..aOS(4, _omitFieldNames ? '' : 'displayName')
    ..pPS(5, _omitFieldNames ? '' : 'tools')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  IntegrationEgressDestination clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  IntegrationEgressDestination copyWith(
          void Function(IntegrationEgressDestination) updates) =>
      super.copyWith(
              (message) => updates(message as IntegrationEgressDestination))
          as IntegrationEgressDestination;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use IntegrationEgressDestination() / IntegrationEgressDestination.new instead')
  static IntegrationEgressDestination create() =>
      IntegrationEgressDestination._();
  static $pb.GeneratedMessage $_createMessage() =>
      IntegrationEgressDestination._();
  @$core.override
  IntegrationEgressDestination createEmptyInstance() =>
      IntegrationEgressDestination._();
  @$core.pragma('dart2js:noInline')
  static IntegrationEgressDestination getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<IntegrationEgressDestination>(
          IntegrationEgressDestination.$_createMessage);
  static IntegrationEgressDestination? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get endpoint => $_getSZ(0);
  @$pb.TagNumber(1)
  set endpoint($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasEndpoint() => $_has(0);
  @$pb.TagNumber(1)
  void clearEndpoint() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get endpointHost => $_getSZ(1);
  @$pb.TagNumber(2)
  set endpointHost($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEndpointHost() => $_has(1);
  @$pb.TagNumber(2)
  void clearEndpointHost() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get connectionId => $_getSZ(2);
  @$pb.TagNumber(3)
  set connectionId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasConnectionId() => $_has(2);
  @$pb.TagNumber(3)
  void clearConnectionId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get displayName => $_getSZ(3);
  @$pb.TagNumber(4)
  set displayName($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasDisplayName() => $_has(3);
  @$pb.TagNumber(4)
  void clearDisplayName() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<$core.String> get tools => $_getList(4);
}

class WebhookEgressDestination extends $pb.GeneratedMessage {
  factory WebhookEgressDestination({
    $core.String? webhookId,
    $core.String? name,
    $core.String? displayName,
    $core.String? endpoint,
    $core.String? endpointHost,
    $core.Iterable<$core.String>? tools,
  }) {
    final result = WebhookEgressDestination._();
    if (webhookId != null) result.webhookId = webhookId;
    if (name != null) result.name = name;
    if (displayName != null) result.displayName = displayName;
    if (endpoint != null) result.endpoint = endpoint;
    if (endpointHost != null) result.endpointHost = endpointHost;
    if (tools != null) result.tools.addAll(tools);
    return result;
  }

  WebhookEgressDestination._();

  factory WebhookEgressDestination.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WebhookEgressDestination()..mergeFromBuffer(data, registry);
  factory WebhookEgressDestination.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WebhookEgressDestination()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WebhookEgressDestination',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: WebhookEgressDestination.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'webhookId')
    ..aOS(2, _omitFieldNames ? '' : 'name')
    ..aOS(3, _omitFieldNames ? '' : 'displayName')
    ..aOS(4, _omitFieldNames ? '' : 'endpoint')
    ..aOS(5, _omitFieldNames ? '' : 'endpointHost')
    ..pPS(6, _omitFieldNames ? '' : 'tools')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WebhookEgressDestination clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WebhookEgressDestination copyWith(
          void Function(WebhookEgressDestination) updates) =>
      super.copyWith((message) => updates(message as WebhookEgressDestination))
          as WebhookEgressDestination;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use WebhookEgressDestination() / WebhookEgressDestination.new instead')
  static WebhookEgressDestination create() => WebhookEgressDestination._();
  static $pb.GeneratedMessage $_createMessage() => WebhookEgressDestination._();
  @$core.override
  WebhookEgressDestination createEmptyInstance() =>
      WebhookEgressDestination._();
  @$core.pragma('dart2js:noInline')
  static WebhookEgressDestination getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<WebhookEgressDestination>(
          WebhookEgressDestination.$_createMessage);
  static WebhookEgressDestination? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get webhookId => $_getSZ(0);
  @$pb.TagNumber(1)
  set webhookId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasWebhookId() => $_has(0);
  @$pb.TagNumber(1)
  void clearWebhookId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get name => $_getSZ(1);
  @$pb.TagNumber(2)
  set name($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasName() => $_has(1);
  @$pb.TagNumber(2)
  void clearName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get displayName => $_getSZ(2);
  @$pb.TagNumber(3)
  set displayName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDisplayName() => $_has(2);
  @$pb.TagNumber(3)
  void clearDisplayName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get endpoint => $_getSZ(3);
  @$pb.TagNumber(4)
  set endpoint($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasEndpoint() => $_has(3);
  @$pb.TagNumber(4)
  void clearEndpoint() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get endpointHost => $_getSZ(4);
  @$pb.TagNumber(5)
  set endpointHost($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasEndpointHost() => $_has(4);
  @$pb.TagNumber(5)
  void clearEndpointHost() => $_clearField(5);

  @$pb.TagNumber(6)
  $pb.PbList<$core.String> get tools => $_getList(5);
}

class A2aPeerEgressDestination extends $pb.GeneratedMessage {
  factory A2aPeerEgressDestination({
    $core.String? peerId,
    $core.String? peerName,
    $core.String? displayName,
    $core.String? endpoint,
    $core.String? endpointHost,
    $core.String? toolName,
  }) {
    final result = A2aPeerEgressDestination._();
    if (peerId != null) result.peerId = peerId;
    if (peerName != null) result.peerName = peerName;
    if (displayName != null) result.displayName = displayName;
    if (endpoint != null) result.endpoint = endpoint;
    if (endpointHost != null) result.endpointHost = endpointHost;
    if (toolName != null) result.toolName = toolName;
    return result;
  }

  A2aPeerEgressDestination._();

  factory A2aPeerEgressDestination.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      A2aPeerEgressDestination()..mergeFromBuffer(data, registry);
  factory A2aPeerEgressDestination.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      A2aPeerEgressDestination()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'A2aPeerEgressDestination',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: A2aPeerEgressDestination.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'peerId')
    ..aOS(2, _omitFieldNames ? '' : 'peerName')
    ..aOS(3, _omitFieldNames ? '' : 'displayName')
    ..aOS(4, _omitFieldNames ? '' : 'endpoint')
    ..aOS(5, _omitFieldNames ? '' : 'endpointHost')
    ..aOS(6, _omitFieldNames ? '' : 'toolName')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  A2aPeerEgressDestination clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  A2aPeerEgressDestination copyWith(
          void Function(A2aPeerEgressDestination) updates) =>
      super.copyWith((message) => updates(message as A2aPeerEgressDestination))
          as A2aPeerEgressDestination;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use A2aPeerEgressDestination() / A2aPeerEgressDestination.new instead')
  static A2aPeerEgressDestination create() => A2aPeerEgressDestination._();
  static $pb.GeneratedMessage $_createMessage() => A2aPeerEgressDestination._();
  @$core.override
  A2aPeerEgressDestination createEmptyInstance() =>
      A2aPeerEgressDestination._();
  @$core.pragma('dart2js:noInline')
  static A2aPeerEgressDestination getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<A2aPeerEgressDestination>(
          A2aPeerEgressDestination.$_createMessage);
  static A2aPeerEgressDestination? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get peerId => $_getSZ(0);
  @$pb.TagNumber(1)
  set peerId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPeerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearPeerId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get peerName => $_getSZ(1);
  @$pb.TagNumber(2)
  set peerName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPeerName() => $_has(1);
  @$pb.TagNumber(2)
  void clearPeerName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get displayName => $_getSZ(2);
  @$pb.TagNumber(3)
  set displayName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDisplayName() => $_has(2);
  @$pb.TagNumber(3)
  void clearDisplayName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get endpoint => $_getSZ(3);
  @$pb.TagNumber(4)
  set endpoint($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasEndpoint() => $_has(3);
  @$pb.TagNumber(4)
  void clearEndpoint() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get endpointHost => $_getSZ(4);
  @$pb.TagNumber(5)
  set endpointHost($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasEndpointHost() => $_has(4);
  @$pb.TagNumber(5)
  void clearEndpointHost() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get toolName => $_getSZ(5);
  @$pb.TagNumber(6)
  set toolName($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasToolName() => $_has(5);
  @$pb.TagNumber(6)
  void clearToolName() => $_clearField(6);
}

class RemoteEgressConsent extends $pb.GeneratedMessage {
  factory RemoteEgressConsent({
    $core.String? challenge,
    $core.Iterable<EgressDataCategory>? acknowledgedDataCategories,
    $core.bool? acknowledged,
  }) {
    final result = RemoteEgressConsent._();
    if (challenge != null) result.challenge = challenge;
    if (acknowledgedDataCategories != null)
      result.acknowledgedDataCategories.addAll(acknowledgedDataCategories);
    if (acknowledged != null) result.acknowledged = acknowledged;
    return result;
  }

  RemoteEgressConsent._();

  factory RemoteEgressConsent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoteEgressConsent()..mergeFromBuffer(data, registry);
  factory RemoteEgressConsent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RemoteEgressConsent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RemoteEgressConsent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RemoteEgressConsent.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'challenge')
    ..pc<EgressDataCategory>(2,
        _omitFieldNames ? '' : 'acknowledgedDataCategories', $pb.PbFieldType.KE,
        valueOf: EgressDataCategory.valueOf,
        enumValues: EgressDataCategory.values,
        defaultEnumValue: EgressDataCategory.EGRESS_DATA_CATEGORY_UNSPECIFIED)
    ..aOB(3, _omitFieldNames ? '' : 'acknowledged')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoteEgressConsent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RemoteEgressConsent copyWith(void Function(RemoteEgressConsent) updates) =>
      super.copyWith((message) => updates(message as RemoteEgressConsent))
          as RemoteEgressConsent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use RemoteEgressConsent() / RemoteEgressConsent.new instead')
  static RemoteEgressConsent create() => RemoteEgressConsent._();
  static $pb.GeneratedMessage $_createMessage() => RemoteEgressConsent._();
  @$core.override
  RemoteEgressConsent createEmptyInstance() => RemoteEgressConsent._();
  @$core.pragma('dart2js:noInline')
  static RemoteEgressConsent getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RemoteEgressConsent>(
          RemoteEgressConsent.$_createMessage);
  static RemoteEgressConsent? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get challenge => $_getSZ(0);
  @$pb.TagNumber(1)
  set challenge($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasChallenge() => $_has(0);
  @$pb.TagNumber(1)
  void clearChallenge() => $_clearField(1);

  @$pb.TagNumber(2)
  $pb.PbList<EgressDataCategory> get acknowledgedDataCategories => $_getList(1);

  @$pb.TagNumber(3)
  $core.bool get acknowledged => $_getBF(2);
  @$pb.TagNumber(3)
  set acknowledged($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAcknowledged() => $_has(2);
  @$pb.TagNumber(3)
  void clearAcknowledged() => $_clearField(3);
}

/// The orchestrator-owned decision frozen for one remote run. It contains no
/// challenge, nonce, credential value/reference, or request content; one-way
/// digests bind those inputs without disclosing them.
class RunEgressDecision extends $pb.GeneratedMessage {
  factory RunEgressDecision({
    $core.String? decisionId,
    $core.int? version,
    ModelProvider? provider,
    $core.String? model,
    $core.String? endpoint,
    $core.String? endpointHost,
    $core.String? externalAgentId,
    $core.Iterable<EgressDataCategory>? dataCategories,
    $0.Timestamp? consentGrantedAt,
    $core.String? challengeFingerprint,
    $core.Iterable<$core.String>? selectedTools,
    $core.String? skillSnapshotFingerprint,
    $core.bool? recallApplicable,
    $core.bool? memoryProfileApplicable,
    $core.String? externalCredentialRefHash,
    $core.String? requestDigest,
    $core.Iterable<RemoteMcpEgressDestination>? remoteMcpServers,
    $core.Iterable<IntegrationEgressDestination>? integrationEndpoints,
    $core.String? memorySnapshotFingerprint,
    $core.Iterable<WebEgressDestination>? webDestinations,
    $core.Iterable<WebhookEgressDestination>? webhookEndpoints,
    $core.Iterable<A2aPeerEgressDestination>? a2aPeers,
    $core.String? attachmentSnapshotFingerprint,
    $core.int? imageAttachmentCount,
    $core.int? audioAttachmentCount,
    $core.int? fileAttachmentCount,
    $core.String? agentHarnessId,
    $core.String? agentHarnessVendor,
    $core.String? agentHarnessProfileId,
    $core.String? agentHarnessGovernanceMode,
    $core.bool? agentHarnessEphemeralSession,
    $core.bool? agentHarnessMcpBridgeEnabled,
    $core.String? agentHarnessTransport,
  }) {
    final result = RunEgressDecision._();
    if (decisionId != null) result.decisionId = decisionId;
    if (version != null) result.version = version;
    if (provider != null) result.provider = provider;
    if (model != null) result.model = model;
    if (endpoint != null) result.endpoint = endpoint;
    if (endpointHost != null) result.endpointHost = endpointHost;
    if (externalAgentId != null) result.externalAgentId = externalAgentId;
    if (dataCategories != null) result.dataCategories.addAll(dataCategories);
    if (consentGrantedAt != null) result.consentGrantedAt = consentGrantedAt;
    if (challengeFingerprint != null)
      result.challengeFingerprint = challengeFingerprint;
    if (selectedTools != null) result.selectedTools.addAll(selectedTools);
    if (skillSnapshotFingerprint != null)
      result.skillSnapshotFingerprint = skillSnapshotFingerprint;
    if (recallApplicable != null) result.recallApplicable = recallApplicable;
    if (memoryProfileApplicable != null)
      result.memoryProfileApplicable = memoryProfileApplicable;
    if (externalCredentialRefHash != null)
      result.externalCredentialRefHash = externalCredentialRefHash;
    if (requestDigest != null) result.requestDigest = requestDigest;
    if (remoteMcpServers != null)
      result.remoteMcpServers.addAll(remoteMcpServers);
    if (integrationEndpoints != null)
      result.integrationEndpoints.addAll(integrationEndpoints);
    if (memorySnapshotFingerprint != null)
      result.memorySnapshotFingerprint = memorySnapshotFingerprint;
    if (webDestinations != null) result.webDestinations.addAll(webDestinations);
    if (webhookEndpoints != null)
      result.webhookEndpoints.addAll(webhookEndpoints);
    if (a2aPeers != null) result.a2aPeers.addAll(a2aPeers);
    if (attachmentSnapshotFingerprint != null)
      result.attachmentSnapshotFingerprint = attachmentSnapshotFingerprint;
    if (imageAttachmentCount != null)
      result.imageAttachmentCount = imageAttachmentCount;
    if (audioAttachmentCount != null)
      result.audioAttachmentCount = audioAttachmentCount;
    if (fileAttachmentCount != null)
      result.fileAttachmentCount = fileAttachmentCount;
    if (agentHarnessId != null) result.agentHarnessId = agentHarnessId;
    if (agentHarnessVendor != null)
      result.agentHarnessVendor = agentHarnessVendor;
    if (agentHarnessProfileId != null)
      result.agentHarnessProfileId = agentHarnessProfileId;
    if (agentHarnessGovernanceMode != null)
      result.agentHarnessGovernanceMode = agentHarnessGovernanceMode;
    if (agentHarnessEphemeralSession != null)
      result.agentHarnessEphemeralSession = agentHarnessEphemeralSession;
    if (agentHarnessMcpBridgeEnabled != null)
      result.agentHarnessMcpBridgeEnabled = agentHarnessMcpBridgeEnabled;
    if (agentHarnessTransport != null)
      result.agentHarnessTransport = agentHarnessTransport;
    return result;
  }

  RunEgressDecision._();

  factory RunEgressDecision.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RunEgressDecision()..mergeFromBuffer(data, registry);
  factory RunEgressDecision.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RunEgressDecision()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RunEgressDecision',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RunEgressDecision.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'decisionId')
    ..aI(2, _omitFieldNames ? '' : 'version')
    ..aE<ModelProvider>(3, _omitFieldNames ? '' : 'provider',
        enumValues: ModelProvider.values)
    ..aOS(4, _omitFieldNames ? '' : 'model')
    ..aOS(5, _omitFieldNames ? '' : 'endpoint')
    ..aOS(6, _omitFieldNames ? '' : 'endpointHost')
    ..aOS(7, _omitFieldNames ? '' : 'externalAgentId')
    ..pc<EgressDataCategory>(
        8, _omitFieldNames ? '' : 'dataCategories', $pb.PbFieldType.KE,
        valueOf: EgressDataCategory.valueOf,
        enumValues: EgressDataCategory.values,
        defaultEnumValue: EgressDataCategory.EGRESS_DATA_CATEGORY_UNSPECIFIED)
    ..aOM<$0.Timestamp>(9, _omitFieldNames ? '' : 'consentGrantedAt',
        subBuilder: $0.Timestamp.$_createMessage)
    ..aOS(10, _omitFieldNames ? '' : 'challengeFingerprint')
    ..pPS(11, _omitFieldNames ? '' : 'selectedTools')
    ..aOS(12, _omitFieldNames ? '' : 'skillSnapshotFingerprint')
    ..aOB(13, _omitFieldNames ? '' : 'recallApplicable')
    ..aOB(14, _omitFieldNames ? '' : 'memoryProfileApplicable')
    ..aOS(15, _omitFieldNames ? '' : 'externalCredentialRefHash')
    ..aOS(16, _omitFieldNames ? '' : 'requestDigest')
    ..pPM<RemoteMcpEgressDestination>(
        17, _omitFieldNames ? '' : 'remoteMcpServers',
        subBuilder: RemoteMcpEgressDestination.$_createMessage)
    ..pPM<IntegrationEgressDestination>(
        18, _omitFieldNames ? '' : 'integrationEndpoints',
        subBuilder: IntegrationEgressDestination.$_createMessage)
    ..aOS(19, _omitFieldNames ? '' : 'memorySnapshotFingerprint')
    ..pPM<WebEgressDestination>(20, _omitFieldNames ? '' : 'webDestinations',
        subBuilder: WebEgressDestination.$_createMessage)
    ..pPM<WebhookEgressDestination>(
        21, _omitFieldNames ? '' : 'webhookEndpoints',
        subBuilder: WebhookEgressDestination.$_createMessage)
    ..pPM<A2aPeerEgressDestination>(22, _omitFieldNames ? '' : 'a2aPeers',
        subBuilder: A2aPeerEgressDestination.$_createMessage)
    ..aOS(23, _omitFieldNames ? '' : 'attachmentSnapshotFingerprint')
    ..aI(24, _omitFieldNames ? '' : 'imageAttachmentCount')
    ..aI(25, _omitFieldNames ? '' : 'audioAttachmentCount')
    ..aI(26, _omitFieldNames ? '' : 'fileAttachmentCount')
    ..aOS(27, _omitFieldNames ? '' : 'agentHarnessId')
    ..aOS(28, _omitFieldNames ? '' : 'agentHarnessVendor')
    ..aOS(29, _omitFieldNames ? '' : 'agentHarnessProfileId')
    ..aOS(30, _omitFieldNames ? '' : 'agentHarnessGovernanceMode')
    ..aOB(31, _omitFieldNames ? '' : 'agentHarnessEphemeralSession')
    ..aOB(32, _omitFieldNames ? '' : 'agentHarnessMcpBridgeEnabled')
    ..aOS(33, _omitFieldNames ? '' : 'agentHarnessTransport')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RunEgressDecision clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RunEgressDecision copyWith(void Function(RunEgressDecision) updates) =>
      super.copyWith((message) => updates(message as RunEgressDecision))
          as RunEgressDecision;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use RunEgressDecision() / RunEgressDecision.new instead')
  static RunEgressDecision create() => RunEgressDecision._();
  static $pb.GeneratedMessage $_createMessage() => RunEgressDecision._();
  @$core.override
  RunEgressDecision createEmptyInstance() => RunEgressDecision._();
  @$core.pragma('dart2js:noInline')
  static RunEgressDecision getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<RunEgressDecision>(
          RunEgressDecision.$_createMessage);
  static RunEgressDecision? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get decisionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set decisionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDecisionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearDecisionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.int get version => $_getIZ(1);
  @$pb.TagNumber(2)
  set version($core.int value) => $_setSignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasVersion() => $_has(1);
  @$pb.TagNumber(2)
  void clearVersion() => $_clearField(2);

  @$pb.TagNumber(3)
  ModelProvider get provider => $_getN(2);
  @$pb.TagNumber(3)
  set provider(ModelProvider value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasProvider() => $_has(2);
  @$pb.TagNumber(3)
  void clearProvider() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get model => $_getSZ(3);
  @$pb.TagNumber(4)
  set model($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasModel() => $_has(3);
  @$pb.TagNumber(4)
  void clearModel() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get endpoint => $_getSZ(4);
  @$pb.TagNumber(5)
  set endpoint($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasEndpoint() => $_has(4);
  @$pb.TagNumber(5)
  void clearEndpoint() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get endpointHost => $_getSZ(5);
  @$pb.TagNumber(6)
  set endpointHost($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasEndpointHost() => $_has(5);
  @$pb.TagNumber(6)
  void clearEndpointHost() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get externalAgentId => $_getSZ(6);
  @$pb.TagNumber(7)
  set externalAgentId($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasExternalAgentId() => $_has(6);
  @$pb.TagNumber(7)
  void clearExternalAgentId() => $_clearField(7);

  @$pb.TagNumber(8)
  $pb.PbList<EgressDataCategory> get dataCategories => $_getList(7);

  @$pb.TagNumber(9)
  $0.Timestamp get consentGrantedAt => $_getN(8);
  @$pb.TagNumber(9)
  set consentGrantedAt($0.Timestamp value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasConsentGrantedAt() => $_has(8);
  @$pb.TagNumber(9)
  void clearConsentGrantedAt() => $_clearField(9);
  @$pb.TagNumber(9)
  $0.Timestamp ensureConsentGrantedAt() => $_ensure(8);

  @$pb.TagNumber(10)
  $core.String get challengeFingerprint => $_getSZ(9);
  @$pb.TagNumber(10)
  set challengeFingerprint($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasChallengeFingerprint() => $_has(9);
  @$pb.TagNumber(10)
  void clearChallengeFingerprint() => $_clearField(10);

  @$pb.TagNumber(11)
  $pb.PbList<$core.String> get selectedTools => $_getList(10);

  @$pb.TagNumber(12)
  $core.String get skillSnapshotFingerprint => $_getSZ(11);
  @$pb.TagNumber(12)
  set skillSnapshotFingerprint($core.String value) => $_setString(11, value);
  @$pb.TagNumber(12)
  $core.bool hasSkillSnapshotFingerprint() => $_has(11);
  @$pb.TagNumber(12)
  void clearSkillSnapshotFingerprint() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.bool get recallApplicable => $_getBF(12);
  @$pb.TagNumber(13)
  set recallApplicable($core.bool value) => $_setBool(12, value);
  @$pb.TagNumber(13)
  $core.bool hasRecallApplicable() => $_has(12);
  @$pb.TagNumber(13)
  void clearRecallApplicable() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.bool get memoryProfileApplicable => $_getBF(13);
  @$pb.TagNumber(14)
  set memoryProfileApplicable($core.bool value) => $_setBool(13, value);
  @$pb.TagNumber(14)
  $core.bool hasMemoryProfileApplicable() => $_has(13);
  @$pb.TagNumber(14)
  void clearMemoryProfileApplicable() => $_clearField(14);

  @$pb.TagNumber(15)
  $core.String get externalCredentialRefHash => $_getSZ(14);
  @$pb.TagNumber(15)
  set externalCredentialRefHash($core.String value) => $_setString(14, value);
  @$pb.TagNumber(15)
  $core.bool hasExternalCredentialRefHash() => $_has(14);
  @$pb.TagNumber(15)
  void clearExternalCredentialRefHash() => $_clearField(15);

  @$pb.TagNumber(16)
  $core.String get requestDigest => $_getSZ(15);
  @$pb.TagNumber(16)
  set requestDigest($core.String value) => $_setString(15, value);
  @$pb.TagNumber(16)
  $core.bool hasRequestDigest() => $_has(15);
  @$pb.TagNumber(16)
  void clearRequestDigest() => $_clearField(16);

  @$pb.TagNumber(17)
  $pb.PbList<RemoteMcpEgressDestination> get remoteMcpServers => $_getList(16);

  @$pb.TagNumber(18)
  $pb.PbList<IntegrationEgressDestination> get integrationEndpoints =>
      $_getList(17);

  /// Binds the run to the exact memory snapshot the user consented to. Run-owned
  /// and internal: it is never surfaced on a public or audit response.
  @$pb.TagNumber(19)
  $core.String get memorySnapshotFingerprint => $_getSZ(18);
  @$pb.TagNumber(19)
  set memorySnapshotFingerprint($core.String value) => $_setString(18, value);
  @$pb.TagNumber(19)
  $core.bool hasMemorySnapshotFingerprint() => $_has(18);
  @$pb.TagNumber(19)
  void clearMemorySnapshotFingerprint() => $_clearField(19);

  @$pb.TagNumber(20)
  $pb.PbList<WebEgressDestination> get webDestinations => $_getList(19);

  @$pb.TagNumber(21)
  $pb.PbList<WebhookEgressDestination> get webhookEndpoints => $_getList(20);

  @$pb.TagNumber(22)
  $pb.PbList<A2aPeerEgressDestination> get a2aPeers => $_getList(21);

  /// One-way digest and counts binding the exact attachment snapshot the user
  /// consented to send off this machine (empty / 0 when no attachments leave).
  @$pb.TagNumber(23)
  $core.String get attachmentSnapshotFingerprint => $_getSZ(22);
  @$pb.TagNumber(23)
  set attachmentSnapshotFingerprint($core.String value) =>
      $_setString(22, value);
  @$pb.TagNumber(23)
  $core.bool hasAttachmentSnapshotFingerprint() => $_has(22);
  @$pb.TagNumber(23)
  void clearAttachmentSnapshotFingerprint() => $_clearField(23);

  @$pb.TagNumber(24)
  $core.int get imageAttachmentCount => $_getIZ(23);
  @$pb.TagNumber(24)
  set imageAttachmentCount($core.int value) => $_setSignedInt32(23, value);
  @$pb.TagNumber(24)
  $core.bool hasImageAttachmentCount() => $_has(23);
  @$pb.TagNumber(24)
  void clearImageAttachmentCount() => $_clearField(24);

  @$pb.TagNumber(25)
  $core.int get audioAttachmentCount => $_getIZ(24);
  @$pb.TagNumber(25)
  set audioAttachmentCount($core.int value) => $_setSignedInt32(24, value);
  @$pb.TagNumber(25)
  $core.bool hasAudioAttachmentCount() => $_has(24);
  @$pb.TagNumber(25)
  void clearAudioAttachmentCount() => $_clearField(25);

  @$pb.TagNumber(26)
  $core.int get fileAttachmentCount => $_getIZ(25);
  @$pb.TagNumber(26)
  set fileAttachmentCount($core.int value) => $_setSignedInt32(25, value);
  @$pb.TagNumber(26)
  $core.bool hasFileAttachmentCount() => $_has(25);
  @$pb.TagNumber(26)
  void clearFileAttachmentCount() => $_clearField(26);

  /// External agent harness bindings frozen into the run-owned egress decision.
  @$pb.TagNumber(27)
  $core.String get agentHarnessId => $_getSZ(26);
  @$pb.TagNumber(27)
  set agentHarnessId($core.String value) => $_setString(26, value);
  @$pb.TagNumber(27)
  $core.bool hasAgentHarnessId() => $_has(26);
  @$pb.TagNumber(27)
  void clearAgentHarnessId() => $_clearField(27);

  @$pb.TagNumber(28)
  $core.String get agentHarnessVendor => $_getSZ(27);
  @$pb.TagNumber(28)
  set agentHarnessVendor($core.String value) => $_setString(27, value);
  @$pb.TagNumber(28)
  $core.bool hasAgentHarnessVendor() => $_has(27);
  @$pb.TagNumber(28)
  void clearAgentHarnessVendor() => $_clearField(28);

  @$pb.TagNumber(29)
  $core.String get agentHarnessProfileId => $_getSZ(28);
  @$pb.TagNumber(29)
  set agentHarnessProfileId($core.String value) => $_setString(28, value);
  @$pb.TagNumber(29)
  $core.bool hasAgentHarnessProfileId() => $_has(28);
  @$pb.TagNumber(29)
  void clearAgentHarnessProfileId() => $_clearField(29);

  @$pb.TagNumber(30)
  $core.String get agentHarnessGovernanceMode => $_getSZ(29);
  @$pb.TagNumber(30)
  set agentHarnessGovernanceMode($core.String value) => $_setString(29, value);
  @$pb.TagNumber(30)
  $core.bool hasAgentHarnessGovernanceMode() => $_has(29);
  @$pb.TagNumber(30)
  void clearAgentHarnessGovernanceMode() => $_clearField(30);

  @$pb.TagNumber(31)
  $core.bool get agentHarnessEphemeralSession => $_getBF(30);
  @$pb.TagNumber(31)
  set agentHarnessEphemeralSession($core.bool value) => $_setBool(30, value);
  @$pb.TagNumber(31)
  $core.bool hasAgentHarnessEphemeralSession() => $_has(30);
  @$pb.TagNumber(31)
  void clearAgentHarnessEphemeralSession() => $_clearField(31);

  @$pb.TagNumber(32)
  $core.bool get agentHarnessMcpBridgeEnabled => $_getBF(31);
  @$pb.TagNumber(32)
  set agentHarnessMcpBridgeEnabled($core.bool value) => $_setBool(31, value);
  @$pb.TagNumber(32)
  $core.bool hasAgentHarnessMcpBridgeEnabled() => $_has(31);
  @$pb.TagNumber(32)
  void clearAgentHarnessMcpBridgeEnabled() => $_clearField(32);

  @$pb.TagNumber(33)
  $core.String get agentHarnessTransport => $_getSZ(32);
  @$pb.TagNumber(33)
  set agentHarnessTransport($core.String value) => $_setString(32, value);
  @$pb.TagNumber(33)
  $core.bool hasAgentHarnessTransport() => $_has(32);
  @$pb.TagNumber(33)
  void clearAgentHarnessTransport() => $_clearField(33);
}

class AgentDescriptor extends $pb.GeneratedMessage {
  factory AgentDescriptor({
    AgentId? id,
    $core.String? displayName,
    $core.bool? available,
  }) {
    final result = AgentDescriptor._();
    if (id != null) result.id = id;
    if (displayName != null) result.displayName = displayName;
    if (available != null) result.available = available;
    return result;
  }

  AgentDescriptor._();

  factory AgentDescriptor.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentDescriptor()..mergeFromBuffer(data, registry);
  factory AgentDescriptor.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentDescriptor()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AgentDescriptor',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: AgentDescriptor.$_createMessage)
    ..aE<AgentId>(1, _omitFieldNames ? '' : 'id', enumValues: AgentId.values)
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOB(3, _omitFieldNames ? '' : 'available')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentDescriptor clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentDescriptor copyWith(void Function(AgentDescriptor) updates) =>
      super.copyWith((message) => updates(message as AgentDescriptor))
          as AgentDescriptor;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AgentDescriptor() / AgentDescriptor.new instead')
  static AgentDescriptor create() => AgentDescriptor._();
  static $pb.GeneratedMessage $_createMessage() => AgentDescriptor._();
  @$core.override
  AgentDescriptor createEmptyInstance() => AgentDescriptor._();
  @$core.pragma('dart2js:noInline')
  static AgentDescriptor getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<AgentDescriptor>(
          AgentDescriptor.$_createMessage);
  static AgentDescriptor? _defaultInstance;

  @$pb.TagNumber(1)
  AgentId get id => $_getN(0);
  @$pb.TagNumber(1)
  set id(AgentId value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasId() => $_has(0);
  @$pb.TagNumber(1)
  void clearId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get available => $_getBF(2);
  @$pb.TagNumber(3)
  set available($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAvailable() => $_has(2);
  @$pb.TagNumber(3)
  void clearAvailable() => $_clearField(3);
}

/// One durable, chronologically interleaved entry belonging to a run's
/// assistant turn (EVT-001). Projected strictly through the public event
/// allowlist without duplicating agent_runs lifecycle truth: RunState stays
/// exclusively on Message.run_state and lifecycle carrier events.
class TranscriptItem extends $pb.GeneratedMessage {
  factory TranscriptItem({
    TranscriptItemKind? kind,
    $fixnum.Int64? eventSequence,
    $fixnum.Int64? lastEventSequence,
    $0.Timestamp? createdAt,
    $core.String? text,
    $core.String? toolCallId,
    $core.String? toolName,
    $core.String? serverName,
    TranscriptToolStatus? toolStatus,
    $core.String? toolCategory,
    $core.String? noticeNote,
    $core.String? noticeCategory,
    $core.int? noticeAttempt,
    $core.int? noticeMaxAttempts,
    $fixnum.Int64? noticeStateVersion,
    $core.String? approvalId,
    $core.String? approvalToolCallId,
    $core.String? approvalToolName,
    TranscriptApprovalStatus? approvalStatus,
  }) {
    final result = TranscriptItem._();
    if (kind != null) result.kind = kind;
    if (eventSequence != null) result.eventSequence = eventSequence;
    if (lastEventSequence != null) result.lastEventSequence = lastEventSequence;
    if (createdAt != null) result.createdAt = createdAt;
    if (text != null) result.text = text;
    if (toolCallId != null) result.toolCallId = toolCallId;
    if (toolName != null) result.toolName = toolName;
    if (serverName != null) result.serverName = serverName;
    if (toolStatus != null) result.toolStatus = toolStatus;
    if (toolCategory != null) result.toolCategory = toolCategory;
    if (noticeNote != null) result.noticeNote = noticeNote;
    if (noticeCategory != null) result.noticeCategory = noticeCategory;
    if (noticeAttempt != null) result.noticeAttempt = noticeAttempt;
    if (noticeMaxAttempts != null) result.noticeMaxAttempts = noticeMaxAttempts;
    if (noticeStateVersion != null)
      result.noticeStateVersion = noticeStateVersion;
    if (approvalId != null) result.approvalId = approvalId;
    if (approvalToolCallId != null)
      result.approvalToolCallId = approvalToolCallId;
    if (approvalToolName != null) result.approvalToolName = approvalToolName;
    if (approvalStatus != null) result.approvalStatus = approvalStatus;
    return result;
  }

  TranscriptItem._();

  factory TranscriptItem.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TranscriptItem()..mergeFromBuffer(data, registry);
  factory TranscriptItem.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TranscriptItem()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'TranscriptItem',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: TranscriptItem.$_createMessage)
    ..aE<TranscriptItemKind>(1, _omitFieldNames ? '' : 'kind',
        enumValues: TranscriptItemKind.values)
    ..aInt64(2, _omitFieldNames ? '' : 'eventSequence')
    ..aInt64(3, _omitFieldNames ? '' : 'lastEventSequence')
    ..aOM<$0.Timestamp>(4, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $0.Timestamp.$_createMessage)
    ..aOS(5, _omitFieldNames ? '' : 'text')
    ..aOS(6, _omitFieldNames ? '' : 'toolCallId')
    ..aOS(7, _omitFieldNames ? '' : 'toolName')
    ..aOS(8, _omitFieldNames ? '' : 'serverName')
    ..aE<TranscriptToolStatus>(9, _omitFieldNames ? '' : 'toolStatus',
        enumValues: TranscriptToolStatus.values)
    ..aOS(10, _omitFieldNames ? '' : 'toolCategory')
    ..aOS(11, _omitFieldNames ? '' : 'noticeNote')
    ..aOS(12, _omitFieldNames ? '' : 'noticeCategory')
    ..aI(13, _omitFieldNames ? '' : 'noticeAttempt')
    ..aI(14, _omitFieldNames ? '' : 'noticeMaxAttempts')
    ..aInt64(15, _omitFieldNames ? '' : 'noticeStateVersion')
    ..aOS(16, _omitFieldNames ? '' : 'approvalId')
    ..aOS(17, _omitFieldNames ? '' : 'approvalToolCallId')
    ..aOS(18, _omitFieldNames ? '' : 'approvalToolName')
    ..aE<TranscriptApprovalStatus>(19, _omitFieldNames ? '' : 'approvalStatus',
        enumValues: TranscriptApprovalStatus.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TranscriptItem clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TranscriptItem copyWith(void Function(TranscriptItem) updates) =>
      super.copyWith((message) => updates(message as TranscriptItem))
          as TranscriptItem;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use TranscriptItem() / TranscriptItem.new instead')
  static TranscriptItem create() => TranscriptItem._();
  static $pb.GeneratedMessage $_createMessage() => TranscriptItem._();
  @$core.override
  TranscriptItem createEmptyInstance() => TranscriptItem._();
  @$core.pragma('dart2js:noInline')
  static TranscriptItem getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<TranscriptItem>(
          TranscriptItem.$_createMessage);
  static TranscriptItem? _defaultInstance;

  @$pb.TagNumber(1)
  TranscriptItemKind get kind => $_getN(0);
  @$pb.TagNumber(1)
  set kind(TranscriptItemKind value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasKind() => $_has(0);
  @$pb.TagNumber(1)
  void clearKind() => $_clearField(1);

  /// Session-monotonic event sequence where this entry first appeared in the
  /// transcript (the durable interleaving order key).
  @$pb.TagNumber(2)
  $fixnum.Int64 get eventSequence => $_getI64(1);
  @$pb.TagNumber(2)
  set eventSequence($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEventSequence() => $_has(1);
  @$pb.TagNumber(2)
  void clearEventSequence() => $_clearField(2);

  /// Latest session-monotonic event sequence folded into this entry (e.g., the
  /// last coalesced delta in a text segment, a tool call's terminal event, or
  /// an approval's resolution event).
  @$pb.TagNumber(3)
  $fixnum.Int64 get lastEventSequence => $_getI64(2);
  @$pb.TagNumber(3)
  set lastEventSequence($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasLastEventSequence() => $_has(2);
  @$pb.TagNumber(3)
  void clearLastEventSequence() => $_clearField(3);

  @$pb.TagNumber(4)
  $0.Timestamp get createdAt => $_getN(3);
  @$pb.TagNumber(4)
  set createdAt($0.Timestamp value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasCreatedAt() => $_has(3);
  @$pb.TagNumber(4)
  void clearCreatedAt() => $_clearField(4);
  @$pb.TagNumber(4)
  $0.Timestamp ensureCreatedAt() => $_ensure(3);

  /// Populated for TRANSCRIPT_ITEM_KIND_TEXT (partial or final assistant text
  /// segment bounded by tool calls or run notices).
  @$pb.TagNumber(5)
  $core.String get text => $_getSZ(4);
  @$pb.TagNumber(5)
  set text($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasText() => $_has(4);
  @$pb.TagNumber(5)
  void clearText() => $_clearField(5);

  /// Populated for TRANSCRIPT_ITEM_KIND_TOOL_CALL.
  @$pb.TagNumber(6)
  $core.String get toolCallId => $_getSZ(5);
  @$pb.TagNumber(6)
  set toolCallId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasToolCallId() => $_has(5);
  @$pb.TagNumber(6)
  void clearToolCallId() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get toolName => $_getSZ(6);
  @$pb.TagNumber(7)
  set toolName($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasToolName() => $_has(6);
  @$pb.TagNumber(7)
  void clearToolName() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get serverName => $_getSZ(7);
  @$pb.TagNumber(8)
  set serverName($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasServerName() => $_has(7);
  @$pb.TagNumber(8)
  void clearServerName() => $_clearField(8);

  @$pb.TagNumber(9)
  TranscriptToolStatus get toolStatus => $_getN(8);
  @$pb.TagNumber(9)
  set toolStatus(TranscriptToolStatus value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasToolStatus() => $_has(8);
  @$pb.TagNumber(9)
  void clearToolStatus() => $_clearField(9);

  /// Allowlisted outcome category for failed/denied tool calls (never raw
  /// provider or tool prose).
  @$pb.TagNumber(10)
  $core.String get toolCategory => $_getSZ(9);
  @$pb.TagNumber(10)
  set toolCategory($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasToolCategory() => $_has(9);
  @$pb.TagNumber(10)
  void clearToolCategory() => $_clearField(10);

  /// Populated for TRANSCRIPT_ITEM_KIND_RUN_NOTICE.
  /// Either a governed freeform note (notice_note) OR one of the allowlisted
  /// failure-adjacent categories (notice_category + bounded attempt counters).
  @$pb.TagNumber(11)
  $core.String get noticeNote => $_getSZ(10);
  @$pb.TagNumber(11)
  set noticeNote($core.String value) => $_setString(10, value);
  @$pb.TagNumber(11)
  $core.bool hasNoticeNote() => $_has(10);
  @$pb.TagNumber(11)
  void clearNoticeNote() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.String get noticeCategory => $_getSZ(11);
  @$pb.TagNumber(12)
  set noticeCategory($core.String value) => $_setString(11, value);
  @$pb.TagNumber(12)
  $core.bool hasNoticeCategory() => $_has(11);
  @$pb.TagNumber(12)
  void clearNoticeCategory() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.int get noticeAttempt => $_getIZ(12);
  @$pb.TagNumber(13)
  set noticeAttempt($core.int value) => $_setSignedInt32(12, value);
  @$pb.TagNumber(13)
  $core.bool hasNoticeAttempt() => $_has(12);
  @$pb.TagNumber(13)
  void clearNoticeAttempt() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.int get noticeMaxAttempts => $_getIZ(13);
  @$pb.TagNumber(14)
  set noticeMaxAttempts($core.int value) => $_setSignedInt32(13, value);
  @$pb.TagNumber(14)
  $core.bool hasNoticeMaxAttempts() => $_has(13);
  @$pb.TagNumber(14)
  void clearNoticeMaxAttempts() => $_clearField(14);

  @$pb.TagNumber(15)
  $fixnum.Int64 get noticeStateVersion => $_getI64(14);
  @$pb.TagNumber(15)
  set noticeStateVersion($fixnum.Int64 value) => $_setInt64(14, value);
  @$pb.TagNumber(15)
  $core.bool hasNoticeStateVersion() => $_has(14);
  @$pb.TagNumber(15)
  void clearNoticeStateVersion() => $_clearField(15);

  /// Populated for TRANSCRIPT_ITEM_KIND_APPROVAL.
  @$pb.TagNumber(16)
  $core.String get approvalId => $_getSZ(15);
  @$pb.TagNumber(16)
  set approvalId($core.String value) => $_setString(15, value);
  @$pb.TagNumber(16)
  $core.bool hasApprovalId() => $_has(15);
  @$pb.TagNumber(16)
  void clearApprovalId() => $_clearField(16);

  @$pb.TagNumber(17)
  $core.String get approvalToolCallId => $_getSZ(16);
  @$pb.TagNumber(17)
  set approvalToolCallId($core.String value) => $_setString(16, value);
  @$pb.TagNumber(17)
  $core.bool hasApprovalToolCallId() => $_has(16);
  @$pb.TagNumber(17)
  void clearApprovalToolCallId() => $_clearField(17);

  @$pb.TagNumber(18)
  $core.String get approvalToolName => $_getSZ(17);
  @$pb.TagNumber(18)
  set approvalToolName($core.String value) => $_setString(17, value);
  @$pb.TagNumber(18)
  $core.bool hasApprovalToolName() => $_has(17);
  @$pb.TagNumber(18)
  void clearApprovalToolName() => $_clearField(18);

  @$pb.TagNumber(19)
  TranscriptApprovalStatus get approvalStatus => $_getN(18);
  @$pb.TagNumber(19)
  set approvalStatus(TranscriptApprovalStatus value) => $_setField(19, value);
  @$pb.TagNumber(19)
  $core.bool hasApprovalStatus() => $_has(18);
  @$pb.TagNumber(19)
  void clearApprovalStatus() => $_clearField(19);
}

class Message extends $pb.GeneratedMessage {
  factory Message({
    $core.String? messageId,
    $core.String? sessionId,
    $core.String? runId,
    MessageRole? role,
    $core.String? content,
    $core.String? contentType,
    $fixnum.Int64? sequence,
    $0.Timestamp? createdAt,
    RunState? runState,
    $fixnum.Int64? eventSequence,
    $core.Iterable<TranscriptItem>? transcriptItems,
    $core.Iterable<AttachmentSummary>? attachments,
  }) {
    final result = Message._();
    if (messageId != null) result.messageId = messageId;
    if (sessionId != null) result.sessionId = sessionId;
    if (runId != null) result.runId = runId;
    if (role != null) result.role = role;
    if (content != null) result.content = content;
    if (contentType != null) result.contentType = contentType;
    if (sequence != null) result.sequence = sequence;
    if (createdAt != null) result.createdAt = createdAt;
    if (runState != null) result.runState = runState;
    if (eventSequence != null) result.eventSequence = eventSequence;
    if (transcriptItems != null) result.transcriptItems.addAll(transcriptItems);
    if (attachments != null) result.attachments.addAll(attachments);
    return result;
  }

  Message._();

  factory Message.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Message()..mergeFromBuffer(data, registry);
  factory Message.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Message()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Message',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: Message.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'messageId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aOS(3, _omitFieldNames ? '' : 'runId')
    ..aE<MessageRole>(4, _omitFieldNames ? '' : 'role',
        enumValues: MessageRole.values)
    ..aOS(5, _omitFieldNames ? '' : 'content')
    ..aOS(6, _omitFieldNames ? '' : 'contentType')
    ..aInt64(7, _omitFieldNames ? '' : 'sequence')
    ..aOM<$0.Timestamp>(8, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $0.Timestamp.$_createMessage)
    ..aOM<RunState>(9, _omitFieldNames ? '' : 'runState',
        subBuilder: RunState.$_createMessage)
    ..aInt64(10, _omitFieldNames ? '' : 'eventSequence')
    ..pPM<TranscriptItem>(11, _omitFieldNames ? '' : 'transcriptItems',
        subBuilder: TranscriptItem.$_createMessage)
    ..pPM<AttachmentSummary>(12, _omitFieldNames ? '' : 'attachments',
        subBuilder: AttachmentSummary.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Message clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Message copyWith(void Function(Message) updates) =>
      super.copyWith((message) => updates(message as Message)) as Message;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Message() / Message.new instead')
  static Message create() => Message._();
  static $pb.GeneratedMessage $_createMessage() => Message._();
  @$core.override
  Message createEmptyInstance() => Message._();
  @$core.pragma('dart2js:noInline')
  static Message getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Message>(Message.$_createMessage);
  static Message? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get messageId => $_getSZ(0);
  @$pb.TagNumber(1)
  set messageId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasMessageId() => $_has(0);
  @$pb.TagNumber(1)
  void clearMessageId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get runId => $_getSZ(2);
  @$pb.TagNumber(3)
  set runId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRunId() => $_has(2);
  @$pb.TagNumber(3)
  void clearRunId() => $_clearField(3);

  @$pb.TagNumber(4)
  MessageRole get role => $_getN(3);
  @$pb.TagNumber(4)
  set role(MessageRole value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasRole() => $_has(3);
  @$pb.TagNumber(4)
  void clearRole() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get content => $_getSZ(4);
  @$pb.TagNumber(5)
  set content($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasContent() => $_has(4);
  @$pb.TagNumber(5)
  void clearContent() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get contentType => $_getSZ(5);
  @$pb.TagNumber(6)
  set contentType($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasContentType() => $_has(5);
  @$pb.TagNumber(6)
  void clearContentType() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get sequence => $_getI64(6);
  @$pb.TagNumber(7)
  set sequence($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasSequence() => $_has(6);
  @$pb.TagNumber(7)
  void clearSequence() => $_clearField(7);

  @$pb.TagNumber(8)
  $0.Timestamp get createdAt => $_getN(7);
  @$pb.TagNumber(8)
  set createdAt($0.Timestamp value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasCreatedAt() => $_has(7);
  @$pb.TagNumber(8)
  void clearCreatedAt() => $_clearField(8);
  @$pb.TagNumber(8)
  $0.Timestamp ensureCreatedAt() => $_ensure(7);

  /// The authoritative state of the run that produced this message, so reopened
  /// history needs no separate query to know the outcome. Absent when the
  /// message has no run correlation, or when legacy correlation is inconsistent.
  @$pb.TagNumber(9)
  RunState get runState => $_getN(8);
  @$pb.TagNumber(9)
  set runState(RunState value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasRunState() => $_has(8);
  @$pb.TagNumber(9)
  void clearRunState() => $_clearField(9);
  @$pb.TagNumber(9)
  RunState ensureRunState() => $_ensure(8);

  /// Durable session event sequence anchoring this message in the session's
  /// monotonic event timeline (0 when absent on legacy rows with no events).
  @$pb.TagNumber(10)
  $fixnum.Int64 get eventSequence => $_getI64(9);
  @$pb.TagNumber(10)
  set eventSequence($fixnum.Int64 value) => $_setInt64(9, value);
  @$pb.TagNumber(10)
  $core.bool hasEventSequence() => $_has(9);
  @$pb.TagNumber(10)
  void clearEventSequence() => $_clearField(10);

  /// Chronologically ordered interleaved transcript entries (partial/final text
  /// segments, tool calls, run notices, and pending/resolved approvals)
  /// projected for this run's canonical assistant message. Empty for plain
  /// single-segment completed answers, user/system messages, legacy runs
  /// without durable events, and search results.
  @$pb.TagNumber(11)
  $pb.PbList<TranscriptItem> get transcriptItems => $_getList(10);

  /// Sanitized metadata for typed attachments bound to this message (no binary
  /// bytes inline; clients fetch bytes on demand via AttachmentService).
  @$pb.TagNumber(12)
  $pb.PbList<AttachmentSummary> get attachments => $_getList(11);
}

class AttachmentSummary extends $pb.GeneratedMessage {
  factory AttachmentSummary({
    $core.String? attachmentId,
    $core.String? kind,
    $core.String? mimeType,
    $core.String? displayName,
    $fixnum.Int64? sizeBytes,
    $core.String? sha256,
    $core.int? width,
    $core.int? height,
    $core.String? transcript,
    $core.bool? metadataStripped,
  }) {
    final result = AttachmentSummary._();
    if (attachmentId != null) result.attachmentId = attachmentId;
    if (kind != null) result.kind = kind;
    if (mimeType != null) result.mimeType = mimeType;
    if (displayName != null) result.displayName = displayName;
    if (sizeBytes != null) result.sizeBytes = sizeBytes;
    if (sha256 != null) result.sha256 = sha256;
    if (width != null) result.width = width;
    if (height != null) result.height = height;
    if (transcript != null) result.transcript = transcript;
    if (metadataStripped != null) result.metadataStripped = metadataStripped;
    return result;
  }

  AttachmentSummary._();

  factory AttachmentSummary.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AttachmentSummary()..mergeFromBuffer(data, registry);
  factory AttachmentSummary.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AttachmentSummary()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AttachmentSummary',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: AttachmentSummary.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'attachmentId')
    ..aOS(2, _omitFieldNames ? '' : 'kind')
    ..aOS(3, _omitFieldNames ? '' : 'mimeType')
    ..aOS(4, _omitFieldNames ? '' : 'displayName')
    ..aInt64(5, _omitFieldNames ? '' : 'sizeBytes')
    ..aOS(6, _omitFieldNames ? '' : 'sha256')
    ..aI(7, _omitFieldNames ? '' : 'width')
    ..aI(8, _omitFieldNames ? '' : 'height')
    ..aOS(9, _omitFieldNames ? '' : 'transcript')
    ..aOB(10, _omitFieldNames ? '' : 'metadataStripped')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AttachmentSummary clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AttachmentSummary copyWith(void Function(AttachmentSummary) updates) =>
      super.copyWith((message) => updates(message as AttachmentSummary))
          as AttachmentSummary;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AttachmentSummary() / AttachmentSummary.new instead')
  static AttachmentSummary create() => AttachmentSummary._();
  static $pb.GeneratedMessage $_createMessage() => AttachmentSummary._();
  @$core.override
  AttachmentSummary createEmptyInstance() => AttachmentSummary._();
  @$core.pragma('dart2js:noInline')
  static AttachmentSummary getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<AttachmentSummary>(
          AttachmentSummary.$_createMessage);
  static AttachmentSummary? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get attachmentId => $_getSZ(0);
  @$pb.TagNumber(1)
  set attachmentId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAttachmentId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttachmentId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get kind => $_getSZ(1);
  @$pb.TagNumber(2)
  set kind($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasKind() => $_has(1);
  @$pb.TagNumber(2)
  void clearKind() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get mimeType => $_getSZ(2);
  @$pb.TagNumber(3)
  set mimeType($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasMimeType() => $_has(2);
  @$pb.TagNumber(3)
  void clearMimeType() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get displayName => $_getSZ(3);
  @$pb.TagNumber(4)
  set displayName($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasDisplayName() => $_has(3);
  @$pb.TagNumber(4)
  void clearDisplayName() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get sizeBytes => $_getI64(4);
  @$pb.TagNumber(5)
  set sizeBytes($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasSizeBytes() => $_has(4);
  @$pb.TagNumber(5)
  void clearSizeBytes() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get sha256 => $_getSZ(5);
  @$pb.TagNumber(6)
  set sha256($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasSha256() => $_has(5);
  @$pb.TagNumber(6)
  void clearSha256() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.int get width => $_getIZ(6);
  @$pb.TagNumber(7)
  set width($core.int value) => $_setSignedInt32(6, value);
  @$pb.TagNumber(7)
  $core.bool hasWidth() => $_has(6);
  @$pb.TagNumber(7)
  void clearWidth() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.int get height => $_getIZ(7);
  @$pb.TagNumber(8)
  set height($core.int value) => $_setSignedInt32(7, value);
  @$pb.TagNumber(8)
  $core.bool hasHeight() => $_has(7);
  @$pb.TagNumber(8)
  void clearHeight() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get transcript => $_getSZ(8);
  @$pb.TagNumber(9)
  set transcript($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasTranscript() => $_has(8);
  @$pb.TagNumber(9)
  void clearTranscript() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.bool get metadataStripped => $_getBF(9);
  @$pb.TagNumber(10)
  set metadataStripped($core.bool value) => $_setBool(9, value);
  @$pb.TagNumber(10)
  $core.bool hasMetadataStripped() => $_has(9);
  @$pb.TagNumber(10)
  void clearMetadataStripped() => $_clearField(10);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
