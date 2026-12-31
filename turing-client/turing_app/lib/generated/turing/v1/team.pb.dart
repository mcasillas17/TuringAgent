// This is a generated file - do not edit.
//
// Generated from turing/v1/team.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;
import 'package:protobuf/well_known_types/google/protobuf/struct.pb.dart' as $1;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as $2;

import 'common.pb.dart' as $3;
import 'team.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'team.pbenum.dart';

/// A registered tool the profile's patterns match that its runs would still
/// not receive, and why.
class AgentProfileToolExclusion extends $pb.GeneratedMessage {
  factory AgentProfileToolExclusion({
    $core.String? tool,
    $core.String? reason,
  }) {
    final result = AgentProfileToolExclusion._();
    if (tool != null) result.tool = tool;
    if (reason != null) result.reason = reason;
    return result;
  }

  AgentProfileToolExclusion._();

  factory AgentProfileToolExclusion.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentProfileToolExclusion()..mergeFromBuffer(data, registry);
  factory AgentProfileToolExclusion.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentProfileToolExclusion()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AgentProfileToolExclusion',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: AgentProfileToolExclusion.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'tool')
    ..aOS(2, _omitFieldNames ? '' : 'reason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentProfileToolExclusion clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentProfileToolExclusion copyWith(
          void Function(AgentProfileToolExclusion) updates) =>
      super.copyWith((message) => updates(message as AgentProfileToolExclusion))
          as AgentProfileToolExclusion;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AgentProfileToolExclusion() / AgentProfileToolExclusion.new instead')
  static AgentProfileToolExclusion create() => AgentProfileToolExclusion._();
  static $pb.GeneratedMessage $_createMessage() =>
      AgentProfileToolExclusion._();
  @$core.override
  AgentProfileToolExclusion createEmptyInstance() =>
      AgentProfileToolExclusion._();
  @$core.pragma('dart2js:noInline')
  static AgentProfileToolExclusion getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AgentProfileToolExclusion>(
          AgentProfileToolExclusion.$_createMessage);
  static AgentProfileToolExclusion? _defaultInstance;

  /// Qualified as server/tool.
  @$pb.TagNumber(1)
  $core.String get tool => $_getSZ(0);
  @$pb.TagNumber(1)
  set tool($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasTool() => $_has(0);
  @$pb.TagNumber(1)
  void clearTool() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get reason => $_getSZ(1);
  @$pb.TagNumber(2)
  set reason($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasReason() => $_has(1);
  @$pb.TagNumber(2)
  void clearReason() => $_clearField(2);
}

/// A team/{id}/AGENT.md file and the user's decisions about it. Everything but
/// enabled and granted_revision is read from disk on every call.
class AgentProfile extends $pb.GeneratedMessage {
  factory AgentProfile({
    $core.String? profileId,
    $core.String? name,
    $core.String? emoji,
    $core.String? description,
    $core.String? version,
    $core.String? model,
    $core.String? resolvedModel,
    $core.Iterable<$core.String>? tools,
    $core.Iterable<$core.String>? skills,
    AgentProfileMemoryAccess? memory,
    $core.Iterable<$core.String>? requires,
    $core.int? maxToolCalls,
    $core.String? revision,
    $core.bool? enabled,
    $core.String? grantedRevision,
    AgentProfileState? state,
    $core.Iterable<$core.String>? resolvedTools,
    $core.Iterable<$core.String>? unavailableReasons,
    $core.Iterable<AgentProfileToolExclusion>? excludedTools,
    $core.String? parseError,
    $core.Iterable<$core.String>? consentTools,
    $core.int? effectiveMaxToolCalls,
    $core.int? workerMaxToolCalls,
    $core.int? maxToolIterations,
    $core.int? effectiveMaxToolIterations,
    $core.int? workerMaxToolIterations,
    $core.String? externalAgent,
    $core.String? resolvedExternalAgentId,
    $core.String? resolvedExternalAgentName,
    $core.String? resolvedExternalAgentEndpointHost,
    $core.String? contentHash,
    AgentProfileDefaultStatus? defaultStatus,
  }) {
    final result = AgentProfile._();
    if (profileId != null) result.profileId = profileId;
    if (name != null) result.name = name;
    if (emoji != null) result.emoji = emoji;
    if (description != null) result.description = description;
    if (version != null) result.version = version;
    if (model != null) result.model = model;
    if (resolvedModel != null) result.resolvedModel = resolvedModel;
    if (tools != null) result.tools.addAll(tools);
    if (skills != null) result.skills.addAll(skills);
    if (memory != null) result.memory = memory;
    if (requires != null) result.requires.addAll(requires);
    if (maxToolCalls != null) result.maxToolCalls = maxToolCalls;
    if (revision != null) result.revision = revision;
    if (enabled != null) result.enabled = enabled;
    if (grantedRevision != null) result.grantedRevision = grantedRevision;
    if (state != null) result.state = state;
    if (resolvedTools != null) result.resolvedTools.addAll(resolvedTools);
    if (unavailableReasons != null)
      result.unavailableReasons.addAll(unavailableReasons);
    if (excludedTools != null) result.excludedTools.addAll(excludedTools);
    if (parseError != null) result.parseError = parseError;
    if (consentTools != null) result.consentTools.addAll(consentTools);
    if (effectiveMaxToolCalls != null)
      result.effectiveMaxToolCalls = effectiveMaxToolCalls;
    if (workerMaxToolCalls != null)
      result.workerMaxToolCalls = workerMaxToolCalls;
    if (maxToolIterations != null) result.maxToolIterations = maxToolIterations;
    if (effectiveMaxToolIterations != null)
      result.effectiveMaxToolIterations = effectiveMaxToolIterations;
    if (workerMaxToolIterations != null)
      result.workerMaxToolIterations = workerMaxToolIterations;
    if (externalAgent != null) result.externalAgent = externalAgent;
    if (resolvedExternalAgentId != null)
      result.resolvedExternalAgentId = resolvedExternalAgentId;
    if (resolvedExternalAgentName != null)
      result.resolvedExternalAgentName = resolvedExternalAgentName;
    if (resolvedExternalAgentEndpointHost != null)
      result.resolvedExternalAgentEndpointHost =
          resolvedExternalAgentEndpointHost;
    if (contentHash != null) result.contentHash = contentHash;
    if (defaultStatus != null) result.defaultStatus = defaultStatus;
    return result;
  }

  AgentProfile._();

  factory AgentProfile.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentProfile()..mergeFromBuffer(data, registry);
  factory AgentProfile.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentProfile()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AgentProfile',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: AgentProfile.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'profileId')
    ..aOS(2, _omitFieldNames ? '' : 'name')
    ..aOS(3, _omitFieldNames ? '' : 'emoji')
    ..aOS(4, _omitFieldNames ? '' : 'description')
    ..aOS(5, _omitFieldNames ? '' : 'version')
    ..aOS(6, _omitFieldNames ? '' : 'model')
    ..aOS(7, _omitFieldNames ? '' : 'resolvedModel')
    ..pPS(8, _omitFieldNames ? '' : 'tools')
    ..pPS(9, _omitFieldNames ? '' : 'skills')
    ..aE<AgentProfileMemoryAccess>(10, _omitFieldNames ? '' : 'memory',
        enumValues: AgentProfileMemoryAccess.values)
    ..pPS(11, _omitFieldNames ? '' : 'requires')
    ..aI(12, _omitFieldNames ? '' : 'maxToolCalls')
    ..aOS(13, _omitFieldNames ? '' : 'revision')
    ..aOB(14, _omitFieldNames ? '' : 'enabled')
    ..aOS(15, _omitFieldNames ? '' : 'grantedRevision')
    ..aE<AgentProfileState>(16, _omitFieldNames ? '' : 'state',
        enumValues: AgentProfileState.values)
    ..pPS(17, _omitFieldNames ? '' : 'resolvedTools')
    ..pPS(18, _omitFieldNames ? '' : 'unavailableReasons')
    ..pPM<AgentProfileToolExclusion>(19, _omitFieldNames ? '' : 'excludedTools',
        subBuilder: AgentProfileToolExclusion.$_createMessage)
    ..aOS(20, _omitFieldNames ? '' : 'parseError')
    ..pPS(21, _omitFieldNames ? '' : 'consentTools')
    ..aI(22, _omitFieldNames ? '' : 'effectiveMaxToolCalls')
    ..aI(23, _omitFieldNames ? '' : 'workerMaxToolCalls')
    ..aI(24, _omitFieldNames ? '' : 'maxToolIterations')
    ..aI(25, _omitFieldNames ? '' : 'effectiveMaxToolIterations')
    ..aI(26, _omitFieldNames ? '' : 'workerMaxToolIterations')
    ..aOS(27, _omitFieldNames ? '' : 'externalAgent')
    ..aOS(28, _omitFieldNames ? '' : 'resolvedExternalAgentId')
    ..aOS(29, _omitFieldNames ? '' : 'resolvedExternalAgentName')
    ..aOS(30, _omitFieldNames ? '' : 'resolvedExternalAgentEndpointHost')
    ..aOS(31, _omitFieldNames ? '' : 'contentHash')
    ..aE<AgentProfileDefaultStatus>(32, _omitFieldNames ? '' : 'defaultStatus',
        enumValues: AgentProfileDefaultStatus.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentProfile clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentProfile copyWith(void Function(AgentProfile) updates) =>
      super.copyWith((message) => updates(message as AgentProfile))
          as AgentProfile;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AgentProfile() / AgentProfile.new instead')
  static AgentProfile create() => AgentProfile._();
  static $pb.GeneratedMessage $_createMessage() => AgentProfile._();
  @$core.override
  AgentProfile createEmptyInstance() => AgentProfile._();
  @$core.pragma('dart2js:noInline')
  static AgentProfile getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<AgentProfile>(
          AgentProfile.$_createMessage);
  static AgentProfile? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get profileId => $_getSZ(0);
  @$pb.TagNumber(1)
  set profileId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasProfileId() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfileId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get name => $_getSZ(1);
  @$pb.TagNumber(2)
  set name($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasName() => $_has(1);
  @$pb.TagNumber(2)
  void clearName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get emoji => $_getSZ(2);
  @$pb.TagNumber(3)
  set emoji($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasEmoji() => $_has(2);
  @$pb.TagNumber(3)
  void clearEmoji() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get description => $_getSZ(3);
  @$pb.TagNumber(4)
  set description($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasDescription() => $_has(3);
  @$pb.TagNumber(4)
  void clearDescription() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get version => $_getSZ(4);
  @$pb.TagNumber(5)
  set version($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasVersion() => $_has(4);
  @$pb.TagNumber(5)
  void clearVersion() => $_clearField(5);

  /// The declared local model. Empty means Turing's default model.
  @$pb.TagNumber(6)
  $core.String get model => $_getSZ(5);
  @$pb.TagNumber(6)
  set model($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasModel() => $_has(5);
  @$pb.TagNumber(6)
  void clearModel() => $_clearField(6);

  /// The model a delegated run would use now. Empty when no worker serves one.
  @$pb.TagNumber(7)
  $core.String get resolvedModel => $_getSZ(6);
  @$pb.TagNumber(7)
  set resolvedModel($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasResolvedModel() => $_has(6);
  @$pb.TagNumber(7)
  void clearResolvedModel() => $_clearField(7);

  /// The declared tool patterns.
  @$pb.TagNumber(8)
  $pb.PbList<$core.String> get tools => $_getList(7);

  /// The declared skill patterns.
  @$pb.TagNumber(9)
  $pb.PbList<$core.String> get skills => $_getList(8);

  @$pb.TagNumber(10)
  AgentProfileMemoryAccess get memory => $_getN(9);
  @$pb.TagNumber(10)
  set memory(AgentProfileMemoryAccess value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasMemory() => $_has(9);
  @$pb.TagNumber(10)
  void clearMemory() => $_clearField(10);

  /// Tool patterns that must resolve for the profile to be available.
  @$pb.TagNumber(11)
  $pb.PbList<$core.String> get requires => $_getList(10);

  /// The declared limit. Zero means the worker's own per-run limit.
  @$pb.TagNumber(12)
  $core.int get maxToolCalls => $_getIZ(11);
  @$pb.TagNumber(12)
  set maxToolCalls($core.int value) => $_setSignedInt32(11, value);
  @$pb.TagNumber(12)
  $core.bool hasMaxToolCalls() => $_has(11);
  @$pb.TagNumber(12)
  void clearMaxToolCalls() => $_clearField(12);

  /// Hash of the authority fields. A grant is bound to it.
  @$pb.TagNumber(13)
  $core.String get revision => $_getSZ(12);
  @$pb.TagNumber(13)
  set revision($core.String value) => $_setString(12, value);
  @$pb.TagNumber(13)
  $core.bool hasRevision() => $_has(12);
  @$pb.TagNumber(13)
  void clearRevision() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.bool get enabled => $_getBF(13);
  @$pb.TagNumber(14)
  set enabled($core.bool value) => $_setBool(13, value);
  @$pb.TagNumber(14)
  $core.bool hasEnabled() => $_has(13);
  @$pb.TagNumber(14)
  void clearEnabled() => $_clearField(14);

  /// The revision the user granted, or empty.
  @$pb.TagNumber(15)
  $core.String get grantedRevision => $_getSZ(14);
  @$pb.TagNumber(15)
  set grantedRevision($core.String value) => $_setString(14, value);
  @$pb.TagNumber(15)
  $core.bool hasGrantedRevision() => $_has(14);
  @$pb.TagNumber(15)
  void clearGrantedRevision() => $_clearField(15);

  @$pb.TagNumber(16)
  AgentProfileState get state => $_getN(15);
  @$pb.TagNumber(16)
  set state(AgentProfileState value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasState() => $_has(15);
  @$pb.TagNumber(16)
  void clearState() => $_clearField(16);

  /// The tools a delegated run would receive now, qualified as server/tool.
  @$pb.TagNumber(17)
  $pb.PbList<$core.String> get resolvedTools => $_getList(16);

  /// Why the profile cannot be active even when enabled and granted.
  @$pb.TagNumber(18)
  $pb.PbList<$core.String> get unavailableReasons => $_getList(17);

  @$pb.TagNumber(19)
  $pb.PbList<AgentProfileToolExclusion> get excludedTools => $_getList(18);

  @$pb.TagNumber(20)
  $core.String get parseError => $_getSZ(19);
  @$pb.TagNumber(20)
  set parseError($core.String value) => $_setString(19, value);
  @$pb.TagNumber(20)
  $core.bool hasParseError() => $_has(19);
  @$pb.TagNumber(20)
  void clearParseError() => $_clearField(20);

  /// Declared tools that leave the machine (connected-account integrations,
  /// remote MCP servers, and A2A peers), qualified as server/tool. A delegated
  /// run receives them only after the user consents for that one task.
  @$pb.TagNumber(21)
  $pb.PbList<$core.String> get consentTools => $_getList(20);

  /// The per-run tool-call limit a delegated run would actually receive now,
  /// after applying live workers' TURING_MAX_TOOL_CALLS_PER_RUN ceiling.
  /// Zero when no live worker on the profile's route advertises a ceiling.
  @$pb.TagNumber(22)
  $core.int get effectiveMaxToolCalls => $_getIZ(21);
  @$pb.TagNumber(22)
  set effectiveMaxToolCalls($core.int value) => $_setSignedInt32(21, value);
  @$pb.TagNumber(22)
  $core.bool hasEffectiveMaxToolCalls() => $_has(21);
  @$pb.TagNumber(22)
  void clearEffectiveMaxToolCalls() => $_clearField(22);

  /// The tightest per-run tool-call ceiling advertised by live workers on the
  /// profile's route. Zero when none advertise one.
  @$pb.TagNumber(23)
  $core.int get workerMaxToolCalls => $_getIZ(22);
  @$pb.TagNumber(23)
  set workerMaxToolCalls($core.int value) => $_setSignedInt32(22, value);
  @$pb.TagNumber(23)
  $core.bool hasWorkerMaxToolCalls() => $_has(22);
  @$pb.TagNumber(23)
  void clearWorkerMaxToolCalls() => $_clearField(23);

  /// The declared tool-iteration limit. Zero means the worker's own limit.
  @$pb.TagNumber(24)
  $core.int get maxToolIterations => $_getIZ(23);
  @$pb.TagNumber(24)
  set maxToolIterations($core.int value) => $_setSignedInt32(23, value);
  @$pb.TagNumber(24)
  $core.bool hasMaxToolIterations() => $_has(23);
  @$pb.TagNumber(24)
  void clearMaxToolIterations() => $_clearField(24);

  /// The per-run tool-iteration limit a delegated run would actually receive
  /// now, after applying live workers' TURING_MAX_TOOL_ITERATIONS ceiling.
  /// Zero when no live worker on the profile's route advertises a ceiling.
  @$pb.TagNumber(25)
  $core.int get effectiveMaxToolIterations => $_getIZ(24);
  @$pb.TagNumber(25)
  set effectiveMaxToolIterations($core.int value) =>
      $_setSignedInt32(24, value);
  @$pb.TagNumber(25)
  $core.bool hasEffectiveMaxToolIterations() => $_has(24);
  @$pb.TagNumber(25)
  void clearEffectiveMaxToolIterations() => $_clearField(25);

  /// The tightest per-run tool-iteration ceiling advertised by live workers on
  /// the profile's route. Zero when none advertise one.
  @$pb.TagNumber(26)
  $core.int get workerMaxToolIterations => $_getIZ(25);
  @$pb.TagNumber(26)
  set workerMaxToolIterations($core.int value) => $_setSignedInt32(25, value);
  @$pb.TagNumber(26)
  $core.bool hasWorkerMaxToolIterations() => $_has(25);
  @$pb.TagNumber(26)
  void clearWorkerMaxToolIterations() => $_clearField(26);

  /// Optional ExternalAgent ID or display name for a remote-model specialist.
  /// Empty means the specialist runs on a local model.
  @$pb.TagNumber(27)
  $core.String get externalAgent => $_getSZ(26);
  @$pb.TagNumber(27)
  set externalAgent($core.String value) => $_setString(26, value);
  @$pb.TagNumber(27)
  $core.bool hasExternalAgent() => $_has(26);
  @$pb.TagNumber(27)
  void clearExternalAgent() => $_clearField(27);

  /// Resolved ExternalAgent identity when external_agent matches a configured
  /// ExternalAgent, empty otherwise.
  @$pb.TagNumber(28)
  $core.String get resolvedExternalAgentId => $_getSZ(27);
  @$pb.TagNumber(28)
  set resolvedExternalAgentId($core.String value) => $_setString(27, value);
  @$pb.TagNumber(28)
  $core.bool hasResolvedExternalAgentId() => $_has(27);
  @$pb.TagNumber(28)
  void clearResolvedExternalAgentId() => $_clearField(28);

  @$pb.TagNumber(29)
  $core.String get resolvedExternalAgentName => $_getSZ(28);
  @$pb.TagNumber(29)
  set resolvedExternalAgentName($core.String value) => $_setString(28, value);
  @$pb.TagNumber(29)
  $core.bool hasResolvedExternalAgentName() => $_has(28);
  @$pb.TagNumber(29)
  void clearResolvedExternalAgentName() => $_clearField(29);

  @$pb.TagNumber(30)
  $core.String get resolvedExternalAgentEndpointHost => $_getSZ(29);
  @$pb.TagNumber(30)
  set resolvedExternalAgentEndpointHost($core.String value) =>
      $_setString(29, value);
  @$pb.TagNumber(30)
  $core.bool hasResolvedExternalAgentEndpointHost() => $_has(29);
  @$pb.TagNumber(30)
  void clearResolvedExternalAgentEndpointHost() => $_clearField(30);

  /// SHA-256 hex hash of the raw AGENT.md bytes on disk, used for compare-and-set
  /// saves (OPS-003 / F8b). Empty when the file could not be read.
  @$pb.TagNumber(31)
  $core.String get contentHash => $_getSZ(30);
  @$pb.TagNumber(31)
  set contentHash($core.String value) => $_setString(30, value);
  @$pb.TagNumber(31)
  $core.bool hasContentHash() => $_has(30);
  @$pb.TagNumber(31)
  void clearContentHash() => $_clearField(31);

  /// Classification against Turing's shipped seed templates (F8).
  @$pb.TagNumber(32)
  AgentProfileDefaultStatus get defaultStatus => $_getN(31);
  @$pb.TagNumber(32)
  set defaultStatus(AgentProfileDefaultStatus value) => $_setField(32, value);
  @$pb.TagNumber(32)
  $core.bool hasDefaultStatus() => $_has(31);
  @$pb.TagNumber(32)
  void clearDefaultStatus() => $_clearField(32);
}

class ListAgentProfilesRequest extends $pb.GeneratedMessage {
  factory ListAgentProfilesRequest() => ListAgentProfilesRequest._();

  ListAgentProfilesRequest._();

  factory ListAgentProfilesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAgentProfilesRequest()..mergeFromBuffer(data, registry);
  factory ListAgentProfilesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAgentProfilesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListAgentProfilesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListAgentProfilesRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAgentProfilesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAgentProfilesRequest copyWith(
          void Function(ListAgentProfilesRequest) updates) =>
      super.copyWith((message) => updates(message as ListAgentProfilesRequest))
          as ListAgentProfilesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListAgentProfilesRequest() / ListAgentProfilesRequest.new instead')
  static ListAgentProfilesRequest create() => ListAgentProfilesRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListAgentProfilesRequest._();
  @$core.override
  ListAgentProfilesRequest createEmptyInstance() =>
      ListAgentProfilesRequest._();
  @$core.pragma('dart2js:noInline')
  static ListAgentProfilesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListAgentProfilesRequest>(
          ListAgentProfilesRequest.$_createMessage);
  static ListAgentProfilesRequest? _defaultInstance;
}

class ListAgentProfilesResponse extends $pb.GeneratedMessage {
  factory ListAgentProfilesResponse({
    $core.Iterable<AgentProfile>? profiles,
    $core.bool? teamRootWritable,
  }) {
    final result = ListAgentProfilesResponse._();
    if (profiles != null) result.profiles.addAll(profiles);
    if (teamRootWritable != null) result.teamRootWritable = teamRootWritable;
    return result;
  }

  ListAgentProfilesResponse._();

  factory ListAgentProfilesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAgentProfilesResponse()..mergeFromBuffer(data, registry);
  factory ListAgentProfilesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAgentProfilesResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListAgentProfilesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListAgentProfilesResponse.$_createMessage)
    ..pPM<AgentProfile>(1, _omitFieldNames ? '' : 'profiles',
        subBuilder: AgentProfile.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'teamRootWritable')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAgentProfilesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAgentProfilesResponse copyWith(
          void Function(ListAgentProfilesResponse) updates) =>
      super.copyWith((message) => updates(message as ListAgentProfilesResponse))
          as ListAgentProfilesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListAgentProfilesResponse() / ListAgentProfilesResponse.new instead')
  static ListAgentProfilesResponse create() => ListAgentProfilesResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListAgentProfilesResponse._();
  @$core.override
  ListAgentProfilesResponse createEmptyInstance() =>
      ListAgentProfilesResponse._();
  @$core.pragma('dart2js:noInline')
  static ListAgentProfilesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListAgentProfilesResponse>(
          ListAgentProfilesResponse.$_createMessage);
  static ListAgentProfilesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<AgentProfile> get profiles => $_getList(0);

  /// Whether TEAM_ROOT is writable by the orchestrator. Compose mounts /team
  /// read-only by default; when false, the editor opens read-only and saves
  /// fail cleanly with FailedPrecondition.
  @$pb.TagNumber(2)
  $core.bool get teamRootWritable => $_getBF(1);
  @$pb.TagNumber(2)
  set teamRootWritable($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTeamRootWritable() => $_has(1);
  @$pb.TagNumber(2)
  void clearTeamRootWritable() => $_clearField(2);
}

class GetAgentProfileDocumentRequest extends $pb.GeneratedMessage {
  factory GetAgentProfileDocumentRequest({
    $core.String? profileId,
  }) {
    final result = GetAgentProfileDocumentRequest._();
    if (profileId != null) result.profileId = profileId;
    return result;
  }

  GetAgentProfileDocumentRequest._();

  factory GetAgentProfileDocumentRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetAgentProfileDocumentRequest()..mergeFromBuffer(data, registry);
  factory GetAgentProfileDocumentRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetAgentProfileDocumentRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetAgentProfileDocumentRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetAgentProfileDocumentRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'profileId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetAgentProfileDocumentRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetAgentProfileDocumentRequest copyWith(
          void Function(GetAgentProfileDocumentRequest) updates) =>
      super.copyWith(
              (message) => updates(message as GetAgentProfileDocumentRequest))
          as GetAgentProfileDocumentRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetAgentProfileDocumentRequest() / GetAgentProfileDocumentRequest.new instead')
  static GetAgentProfileDocumentRequest create() =>
      GetAgentProfileDocumentRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetAgentProfileDocumentRequest._();
  @$core.override
  GetAgentProfileDocumentRequest createEmptyInstance() =>
      GetAgentProfileDocumentRequest._();
  @$core.pragma('dart2js:noInline')
  static GetAgentProfileDocumentRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetAgentProfileDocumentRequest>(
          GetAgentProfileDocumentRequest.$_createMessage);
  static GetAgentProfileDocumentRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get profileId => $_getSZ(0);
  @$pb.TagNumber(1)
  set profileId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasProfileId() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfileId() => $_clearField(1);
}

/// Raw AGENT.md document for the in-app specialist editor (OPS-003 / F8).
class AgentProfileDocument extends $pb.GeneratedMessage {
  factory AgentProfileDocument({
    AgentProfile? profile,
    $core.String? rawContent,
    $core.String? contentHash,
    $core.bool? writable,
    AgentProfileDefaultStatus? defaultStatus,
    $core.String? shippedDefaultContent,
  }) {
    final result = AgentProfileDocument._();
    if (profile != null) result.profile = profile;
    if (rawContent != null) result.rawContent = rawContent;
    if (contentHash != null) result.contentHash = contentHash;
    if (writable != null) result.writable = writable;
    if (defaultStatus != null) result.defaultStatus = defaultStatus;
    if (shippedDefaultContent != null)
      result.shippedDefaultContent = shippedDefaultContent;
    return result;
  }

  AgentProfileDocument._();

  factory AgentProfileDocument.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentProfileDocument()..mergeFromBuffer(data, registry);
  factory AgentProfileDocument.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentProfileDocument()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AgentProfileDocument',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: AgentProfileDocument.$_createMessage)
    ..aOM<AgentProfile>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: AgentProfile.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'rawContent')
    ..aOS(3, _omitFieldNames ? '' : 'contentHash')
    ..aOB(4, _omitFieldNames ? '' : 'writable')
    ..aE<AgentProfileDefaultStatus>(5, _omitFieldNames ? '' : 'defaultStatus',
        enumValues: AgentProfileDefaultStatus.values)
    ..aOS(6, _omitFieldNames ? '' : 'shippedDefaultContent')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentProfileDocument clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentProfileDocument copyWith(void Function(AgentProfileDocument) updates) =>
      super.copyWith((message) => updates(message as AgentProfileDocument))
          as AgentProfileDocument;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AgentProfileDocument() / AgentProfileDocument.new instead')
  static AgentProfileDocument create() => AgentProfileDocument._();
  static $pb.GeneratedMessage $_createMessage() => AgentProfileDocument._();
  @$core.override
  AgentProfileDocument createEmptyInstance() => AgentProfileDocument._();
  @$core.pragma('dart2js:noInline')
  static AgentProfileDocument getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AgentProfileDocument>(
          AgentProfileDocument.$_createMessage);
  static AgentProfileDocument? _defaultInstance;

  @$pb.TagNumber(1)
  AgentProfile get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile(AgentProfile value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  AgentProfile ensureProfile() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get rawContent => $_getSZ(1);
  @$pb.TagNumber(2)
  set rawContent($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRawContent() => $_has(1);
  @$pb.TagNumber(2)
  void clearRawContent() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get contentHash => $_getSZ(2);
  @$pb.TagNumber(3)
  set contentHash($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasContentHash() => $_has(2);
  @$pb.TagNumber(3)
  void clearContentHash() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get writable => $_getBF(3);
  @$pb.TagNumber(4)
  set writable($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasWritable() => $_has(3);
  @$pb.TagNumber(4)
  void clearWritable() => $_clearField(4);

  @$pb.TagNumber(5)
  AgentProfileDefaultStatus get defaultStatus => $_getN(4);
  @$pb.TagNumber(5)
  set defaultStatus(AgentProfileDefaultStatus value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasDefaultStatus() => $_has(4);
  @$pb.TagNumber(5)
  void clearDefaultStatus() => $_clearField(5);

  /// Current shipped template bytes when profile_id is a seeded specialist
  /// (dev, inbox, research), empty for custom profiles.
  @$pb.TagNumber(6)
  $core.String get shippedDefaultContent => $_getSZ(5);
  @$pb.TagNumber(6)
  set shippedDefaultContent($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasShippedDefaultContent() => $_has(5);
  @$pb.TagNumber(6)
  void clearShippedDefaultContent() => $_clearField(6);
}

class PreviewAgentProfileEditRequest extends $pb.GeneratedMessage {
  factory PreviewAgentProfileEditRequest({
    $core.String? profileId,
    $core.String? rawContent,
    $core.String? expectedContentHash,
  }) {
    final result = PreviewAgentProfileEditRequest._();
    if (profileId != null) result.profileId = profileId;
    if (rawContent != null) result.rawContent = rawContent;
    if (expectedContentHash != null)
      result.expectedContentHash = expectedContentHash;
    return result;
  }

  PreviewAgentProfileEditRequest._();

  factory PreviewAgentProfileEditRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PreviewAgentProfileEditRequest()..mergeFromBuffer(data, registry);
  factory PreviewAgentProfileEditRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PreviewAgentProfileEditRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PreviewAgentProfileEditRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: PreviewAgentProfileEditRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'profileId')
    ..aOS(2, _omitFieldNames ? '' : 'rawContent')
    ..aOS(3, _omitFieldNames ? '' : 'expectedContentHash')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PreviewAgentProfileEditRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PreviewAgentProfileEditRequest copyWith(
          void Function(PreviewAgentProfileEditRequest) updates) =>
      super.copyWith(
              (message) => updates(message as PreviewAgentProfileEditRequest))
          as PreviewAgentProfileEditRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PreviewAgentProfileEditRequest() / PreviewAgentProfileEditRequest.new instead')
  static PreviewAgentProfileEditRequest create() =>
      PreviewAgentProfileEditRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      PreviewAgentProfileEditRequest._();
  @$core.override
  PreviewAgentProfileEditRequest createEmptyInstance() =>
      PreviewAgentProfileEditRequest._();
  @$core.pragma('dart2js:noInline')
  static PreviewAgentProfileEditRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PreviewAgentProfileEditRequest>(
          PreviewAgentProfileEditRequest.$_createMessage);
  static PreviewAgentProfileEditRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get profileId => $_getSZ(0);
  @$pb.TagNumber(1)
  set profileId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasProfileId() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfileId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get rawContent => $_getSZ(1);
  @$pb.TagNumber(2)
  set rawContent($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRawContent() => $_has(1);
  @$pb.TagNumber(2)
  void clearRawContent() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get expectedContentHash => $_getSZ(2);
  @$pb.TagNumber(3)
  set expectedContentHash($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasExpectedContentHash() => $_has(2);
  @$pb.TagNumber(3)
  void clearExpectedContentHash() => $_clearField(3);
}

class PreviewAgentProfileEditResponse extends $pb.GeneratedMessage {
  factory PreviewAgentProfileEditResponse({
    AgentProfile? preview,
    $core.String? diff,
    $core.bool? authorityChanged,
    $core.bool? stale,
    $core.String? currentContentHash,
    $core.bool? writable,
  }) {
    final result = PreviewAgentProfileEditResponse._();
    if (preview != null) result.preview = preview;
    if (diff != null) result.diff = diff;
    if (authorityChanged != null) result.authorityChanged = authorityChanged;
    if (stale != null) result.stale = stale;
    if (currentContentHash != null)
      result.currentContentHash = currentContentHash;
    if (writable != null) result.writable = writable;
    return result;
  }

  PreviewAgentProfileEditResponse._();

  factory PreviewAgentProfileEditResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PreviewAgentProfileEditResponse()..mergeFromBuffer(data, registry);
  factory PreviewAgentProfileEditResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PreviewAgentProfileEditResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PreviewAgentProfileEditResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: PreviewAgentProfileEditResponse.$_createMessage)
    ..aOM<AgentProfile>(1, _omitFieldNames ? '' : 'preview',
        subBuilder: AgentProfile.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'diff')
    ..aOB(3, _omitFieldNames ? '' : 'authorityChanged')
    ..aOB(4, _omitFieldNames ? '' : 'stale')
    ..aOS(5, _omitFieldNames ? '' : 'currentContentHash')
    ..aOB(6, _omitFieldNames ? '' : 'writable')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PreviewAgentProfileEditResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PreviewAgentProfileEditResponse copyWith(
          void Function(PreviewAgentProfileEditResponse) updates) =>
      super.copyWith(
              (message) => updates(message as PreviewAgentProfileEditResponse))
          as PreviewAgentProfileEditResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PreviewAgentProfileEditResponse() / PreviewAgentProfileEditResponse.new instead')
  static PreviewAgentProfileEditResponse create() =>
      PreviewAgentProfileEditResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      PreviewAgentProfileEditResponse._();
  @$core.override
  PreviewAgentProfileEditResponse createEmptyInstance() =>
      PreviewAgentProfileEditResponse._();
  @$core.pragma('dart2js:noInline')
  static PreviewAgentProfileEditResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PreviewAgentProfileEditResponse>(
          PreviewAgentProfileEditResponse.$_createMessage);
  static PreviewAgentProfileEditResponse? _defaultInstance;

  @$pb.TagNumber(1)
  AgentProfile get preview => $_getN(0);
  @$pb.TagNumber(1)
  set preview(AgentProfile value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasPreview() => $_has(0);
  @$pb.TagNumber(1)
  void clearPreview() => $_clearField(1);
  @$pb.TagNumber(1)
  AgentProfile ensurePreview() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get diff => $_getSZ(1);
  @$pb.TagNumber(2)
  set diff($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDiff() => $_has(1);
  @$pb.TagNumber(2)
  void clearDiff() => $_clearField(2);

  /// True when saving would change authority fields (model, external_agent,
  /// tools, skills, memory, requires, max_tool_calls, max_tool_iterations) and
  /// therefore require a fresh owner grant.
  @$pb.TagNumber(3)
  $core.bool get authorityChanged => $_getBF(2);
  @$pb.TagNumber(3)
  set authorityChanged($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAuthorityChanged() => $_has(2);
  @$pb.TagNumber(3)
  void clearAuthorityChanged() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get stale => $_getBF(3);
  @$pb.TagNumber(4)
  set stale($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasStale() => $_has(3);
  @$pb.TagNumber(4)
  void clearStale() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get currentContentHash => $_getSZ(4);
  @$pb.TagNumber(5)
  set currentContentHash($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasCurrentContentHash() => $_has(4);
  @$pb.TagNumber(5)
  void clearCurrentContentHash() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get writable => $_getBF(5);
  @$pb.TagNumber(6)
  set writable($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasWritable() => $_has(5);
  @$pb.TagNumber(6)
  void clearWritable() => $_clearField(6);
}

class SaveAgentProfileDocumentRequest extends $pb.GeneratedMessage {
  factory SaveAgentProfileDocumentRequest({
    $core.String? profileId,
    $core.String? rawContent,
    $core.String? expectedContentHash,
    $core.bool? createNew,
  }) {
    final result = SaveAgentProfileDocumentRequest._();
    if (profileId != null) result.profileId = profileId;
    if (rawContent != null) result.rawContent = rawContent;
    if (expectedContentHash != null)
      result.expectedContentHash = expectedContentHash;
    if (createNew != null) result.createNew = createNew;
    return result;
  }

  SaveAgentProfileDocumentRequest._();

  factory SaveAgentProfileDocumentRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SaveAgentProfileDocumentRequest()..mergeFromBuffer(data, registry);
  factory SaveAgentProfileDocumentRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SaveAgentProfileDocumentRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SaveAgentProfileDocumentRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SaveAgentProfileDocumentRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'profileId')
    ..aOS(2, _omitFieldNames ? '' : 'rawContent')
    ..aOS(3, _omitFieldNames ? '' : 'expectedContentHash')
    ..aOB(4, _omitFieldNames ? '' : 'createNew')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SaveAgentProfileDocumentRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SaveAgentProfileDocumentRequest copyWith(
          void Function(SaveAgentProfileDocumentRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SaveAgentProfileDocumentRequest))
          as SaveAgentProfileDocumentRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SaveAgentProfileDocumentRequest() / SaveAgentProfileDocumentRequest.new instead')
  static SaveAgentProfileDocumentRequest create() =>
      SaveAgentProfileDocumentRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SaveAgentProfileDocumentRequest._();
  @$core.override
  SaveAgentProfileDocumentRequest createEmptyInstance() =>
      SaveAgentProfileDocumentRequest._();
  @$core.pragma('dart2js:noInline')
  static SaveAgentProfileDocumentRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SaveAgentProfileDocumentRequest>(
          SaveAgentProfileDocumentRequest.$_createMessage);
  static SaveAgentProfileDocumentRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get profileId => $_getSZ(0);
  @$pb.TagNumber(1)
  set profileId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasProfileId() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfileId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get rawContent => $_getSZ(1);
  @$pb.TagNumber(2)
  set rawContent($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRawContent() => $_has(1);
  @$pb.TagNumber(2)
  void clearRawContent() => $_clearField(2);

  /// Compare-and-set against AgentProfileDocument.content_hash. Empty when
  /// create_new=true.
  @$pb.TagNumber(3)
  $core.String get expectedContentHash => $_getSZ(2);
  @$pb.TagNumber(3)
  set expectedContentHash($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasExpectedContentHash() => $_has(2);
  @$pb.TagNumber(3)
  void clearExpectedContentHash() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get createNew => $_getBF(3);
  @$pb.TagNumber(4)
  set createNew($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasCreateNew() => $_has(3);
  @$pb.TagNumber(4)
  void clearCreateNew() => $_clearField(4);
}

class SaveAgentProfileDocumentResponse extends $pb.GeneratedMessage {
  factory SaveAgentProfileDocumentResponse({
    AgentProfileDocument? document,
    $core.bool? stale,
    $core.bool? changed,
    $core.bool? authorityChanged,
  }) {
    final result = SaveAgentProfileDocumentResponse._();
    if (document != null) result.document = document;
    if (stale != null) result.stale = stale;
    if (changed != null) result.changed = changed;
    if (authorityChanged != null) result.authorityChanged = authorityChanged;
    return result;
  }

  SaveAgentProfileDocumentResponse._();

  factory SaveAgentProfileDocumentResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SaveAgentProfileDocumentResponse()..mergeFromBuffer(data, registry);
  factory SaveAgentProfileDocumentResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SaveAgentProfileDocumentResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SaveAgentProfileDocumentResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SaveAgentProfileDocumentResponse.$_createMessage)
    ..aOM<AgentProfileDocument>(1, _omitFieldNames ? '' : 'document',
        subBuilder: AgentProfileDocument.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'stale')
    ..aOB(3, _omitFieldNames ? '' : 'changed')
    ..aOB(4, _omitFieldNames ? '' : 'authorityChanged')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SaveAgentProfileDocumentResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SaveAgentProfileDocumentResponse copyWith(
          void Function(SaveAgentProfileDocumentResponse) updates) =>
      super.copyWith(
              (message) => updates(message as SaveAgentProfileDocumentResponse))
          as SaveAgentProfileDocumentResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SaveAgentProfileDocumentResponse() / SaveAgentProfileDocumentResponse.new instead')
  static SaveAgentProfileDocumentResponse create() =>
      SaveAgentProfileDocumentResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      SaveAgentProfileDocumentResponse._();
  @$core.override
  SaveAgentProfileDocumentResponse createEmptyInstance() =>
      SaveAgentProfileDocumentResponse._();
  @$core.pragma('dart2js:noInline')
  static SaveAgentProfileDocumentResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SaveAgentProfileDocumentResponse>(
          SaveAgentProfileDocumentResponse.$_createMessage);
  static SaveAgentProfileDocumentResponse? _defaultInstance;

  @$pb.TagNumber(1)
  AgentProfileDocument get document => $_getN(0);
  @$pb.TagNumber(1)
  set document(AgentProfileDocument value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDocument() => $_has(0);
  @$pb.TagNumber(1)
  void clearDocument() => $_clearField(1);
  @$pb.TagNumber(1)
  AgentProfileDocument ensureDocument() => $_ensure(0);

  /// True when expected_content_hash did not match disk; nothing was written and
  /// document holds the current bytes and hash (F8b).
  @$pb.TagNumber(2)
  $core.bool get stale => $_getBF(1);
  @$pb.TagNumber(2)
  set stale($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasStale() => $_has(1);
  @$pb.TagNumber(2)
  void clearStale() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get changed => $_getBF(2);
  @$pb.TagNumber(3)
  set changed($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasChanged() => $_has(2);
  @$pb.TagNumber(3)
  void clearChanged() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get authorityChanged => $_getBF(3);
  @$pb.TagNumber(4)
  set authorityChanged($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAuthorityChanged() => $_has(3);
  @$pb.TagNumber(4)
  void clearAuthorityChanged() => $_clearField(4);
}

class SetAgentProfileEnabledRequest extends $pb.GeneratedMessage {
  factory SetAgentProfileEnabledRequest({
    $core.String? profileId,
    $core.bool? enabled,
  }) {
    final result = SetAgentProfileEnabledRequest._();
    if (profileId != null) result.profileId = profileId;
    if (enabled != null) result.enabled = enabled;
    return result;
  }

  SetAgentProfileEnabledRequest._();

  factory SetAgentProfileEnabledRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetAgentProfileEnabledRequest()..mergeFromBuffer(data, registry);
  factory SetAgentProfileEnabledRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetAgentProfileEnabledRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetAgentProfileEnabledRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetAgentProfileEnabledRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'profileId')
    ..aOB(2, _omitFieldNames ? '' : 'enabled')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetAgentProfileEnabledRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetAgentProfileEnabledRequest copyWith(
          void Function(SetAgentProfileEnabledRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SetAgentProfileEnabledRequest))
          as SetAgentProfileEnabledRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetAgentProfileEnabledRequest() / SetAgentProfileEnabledRequest.new instead')
  static SetAgentProfileEnabledRequest create() =>
      SetAgentProfileEnabledRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SetAgentProfileEnabledRequest._();
  @$core.override
  SetAgentProfileEnabledRequest createEmptyInstance() =>
      SetAgentProfileEnabledRequest._();
  @$core.pragma('dart2js:noInline')
  static SetAgentProfileEnabledRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetAgentProfileEnabledRequest>(
          SetAgentProfileEnabledRequest.$_createMessage);
  static SetAgentProfileEnabledRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get profileId => $_getSZ(0);
  @$pb.TagNumber(1)
  set profileId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasProfileId() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfileId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get enabled => $_getBF(1);
  @$pb.TagNumber(2)
  set enabled($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEnabled() => $_has(1);
  @$pb.TagNumber(2)
  void clearEnabled() => $_clearField(2);
}

class GrantAgentProfileRequest extends $pb.GeneratedMessage {
  factory GrantAgentProfileRequest({
    $core.String? profileId,
    $core.String? revision,
  }) {
    final result = GrantAgentProfileRequest._();
    if (profileId != null) result.profileId = profileId;
    if (revision != null) result.revision = revision;
    return result;
  }

  GrantAgentProfileRequest._();

  factory GrantAgentProfileRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GrantAgentProfileRequest()..mergeFromBuffer(data, registry);
  factory GrantAgentProfileRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GrantAgentProfileRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GrantAgentProfileRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GrantAgentProfileRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'profileId')
    ..aOS(2, _omitFieldNames ? '' : 'revision')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GrantAgentProfileRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GrantAgentProfileRequest copyWith(
          void Function(GrantAgentProfileRequest) updates) =>
      super.copyWith((message) => updates(message as GrantAgentProfileRequest))
          as GrantAgentProfileRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GrantAgentProfileRequest() / GrantAgentProfileRequest.new instead')
  static GrantAgentProfileRequest create() => GrantAgentProfileRequest._();
  static $pb.GeneratedMessage $_createMessage() => GrantAgentProfileRequest._();
  @$core.override
  GrantAgentProfileRequest createEmptyInstance() =>
      GrantAgentProfileRequest._();
  @$core.pragma('dart2js:noInline')
  static GrantAgentProfileRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GrantAgentProfileRequest>(
          GrantAgentProfileRequest.$_createMessage);
  static GrantAgentProfileRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get profileId => $_getSZ(0);
  @$pb.TagNumber(1)
  set profileId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasProfileId() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfileId() => $_clearField(1);

  /// The revision the user reviewed. It is refused once an authority field
  /// (model, tools, skills, memory, requires, max_tool_calls) has changed since;
  /// edits to the instructions or display fields keep the revision.
  @$pb.TagNumber(2)
  $core.String get revision => $_getSZ(1);
  @$pb.TagNumber(2)
  set revision($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRevision() => $_has(1);
  @$pb.TagNumber(2)
  void clearRevision() => $_clearField(2);
}

/// The team tool as one run is offered it, rendered from the roster frozen
/// onto that run's job when it was enqueued, never from the live profiles.
class TeamToolDescriptor extends $pb.GeneratedMessage {
  factory TeamToolDescriptor({
    $core.String? toolName,
    $3.ToolPolicy? policy,
    $1.Struct? schema,
    $core.bool? enabled,
    $core.String? description,
  }) {
    final result = TeamToolDescriptor._();
    if (toolName != null) result.toolName = toolName;
    if (policy != null) result.policy = policy;
    if (schema != null) result.schema = schema;
    if (enabled != null) result.enabled = enabled;
    if (description != null) result.description = description;
    return result;
  }

  TeamToolDescriptor._();

  factory TeamToolDescriptor.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TeamToolDescriptor()..mergeFromBuffer(data, registry);
  factory TeamToolDescriptor.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TeamToolDescriptor()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'TeamToolDescriptor',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: TeamToolDescriptor.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'toolName')
    ..aE<$3.ToolPolicy>(2, _omitFieldNames ? '' : 'policy',
        enumValues: $3.ToolPolicy.values)
    ..aOM<$1.Struct>(3, _omitFieldNames ? '' : 'schema',
        subBuilder: $1.Struct.$_createMessage)
    ..aOB(4, _omitFieldNames ? '' : 'enabled')
    ..aOS(5, _omitFieldNames ? '' : 'description')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TeamToolDescriptor clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TeamToolDescriptor copyWith(void Function(TeamToolDescriptor) updates) =>
      super.copyWith((message) => updates(message as TeamToolDescriptor))
          as TeamToolDescriptor;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use TeamToolDescriptor() / TeamToolDescriptor.new instead')
  static TeamToolDescriptor create() => TeamToolDescriptor._();
  static $pb.GeneratedMessage $_createMessage() => TeamToolDescriptor._();
  @$core.override
  TeamToolDescriptor createEmptyInstance() => TeamToolDescriptor._();
  @$core.pragma('dart2js:noInline')
  static TeamToolDescriptor getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<TeamToolDescriptor>(
          TeamToolDescriptor.$_createMessage);
  static TeamToolDescriptor? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get toolName => $_getSZ(0);
  @$pb.TagNumber(1)
  set toolName($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasToolName() => $_has(0);
  @$pb.TagNumber(1)
  void clearToolName() => $_clearField(1);

  @$pb.TagNumber(2)
  $3.ToolPolicy get policy => $_getN(1);
  @$pb.TagNumber(2)
  set policy($3.ToolPolicy value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPolicy() => $_has(1);
  @$pb.TagNumber(2)
  void clearPolicy() => $_clearField(2);

  @$pb.TagNumber(3)
  $1.Struct get schema => $_getN(2);
  @$pb.TagNumber(3)
  set schema($1.Struct value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasSchema() => $_has(2);
  @$pb.TagNumber(3)
  void clearSchema() => $_clearField(3);
  @$pb.TagNumber(3)
  $1.Struct ensureSchema() => $_ensure(2);

  @$pb.TagNumber(4)
  $core.bool get enabled => $_getBF(3);
  @$pb.TagNumber(4)
  set enabled($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasEnabled() => $_has(3);
  @$pb.TagNumber(4)
  void clearEnabled() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get description => $_getSZ(4);
  @$pb.TagNumber(5)
  set description($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasDescription() => $_has(4);
  @$pb.TagNumber(5)
  void clearDescription() => $_clearField(5);
}

/// Internal: the runtime asks for the run it is executing. A run that was not
/// offered the team, or any run while the team is off, gets no tools.
class ListTeamToolsRequest extends $pb.GeneratedMessage {
  factory ListTeamToolsRequest({
    $core.String? runId,
  }) {
    final result = ListTeamToolsRequest._();
    if (runId != null) result.runId = runId;
    return result;
  }

  ListTeamToolsRequest._();

  factory ListTeamToolsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListTeamToolsRequest()..mergeFromBuffer(data, registry);
  factory ListTeamToolsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListTeamToolsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListTeamToolsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListTeamToolsRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListTeamToolsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListTeamToolsRequest copyWith(void Function(ListTeamToolsRequest) updates) =>
      super.copyWith((message) => updates(message as ListTeamToolsRequest))
          as ListTeamToolsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListTeamToolsRequest() / ListTeamToolsRequest.new instead')
  static ListTeamToolsRequest create() => ListTeamToolsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListTeamToolsRequest._();
  @$core.override
  ListTeamToolsRequest createEmptyInstance() => ListTeamToolsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListTeamToolsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListTeamToolsRequest>(
          ListTeamToolsRequest.$_createMessage);
  static ListTeamToolsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get runId => $_getSZ(0);
  @$pb.TagNumber(1)
  set runId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRunId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRunId() => $_clearField(1);
}

class ListTeamToolsResponse extends $pb.GeneratedMessage {
  factory ListTeamToolsResponse({
    $core.Iterable<TeamToolDescriptor>? tools,
  }) {
    final result = ListTeamToolsResponse._();
    if (tools != null) result.tools.addAll(tools);
    return result;
  }

  ListTeamToolsResponse._();

  factory ListTeamToolsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListTeamToolsResponse()..mergeFromBuffer(data, registry);
  factory ListTeamToolsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListTeamToolsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListTeamToolsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListTeamToolsResponse.$_createMessage)
    ..pPM<TeamToolDescriptor>(1, _omitFieldNames ? '' : 'tools',
        subBuilder: TeamToolDescriptor.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListTeamToolsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListTeamToolsResponse copyWith(
          void Function(ListTeamToolsResponse) updates) =>
      super.copyWith((message) => updates(message as ListTeamToolsResponse))
          as ListTeamToolsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListTeamToolsResponse() / ListTeamToolsResponse.new instead')
  static ListTeamToolsResponse create() => ListTeamToolsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListTeamToolsResponse._();
  @$core.override
  ListTeamToolsResponse createEmptyInstance() => ListTeamToolsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListTeamToolsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListTeamToolsResponse>(
          ListTeamToolsResponse.$_createMessage);
  static ListTeamToolsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<TeamToolDescriptor> get tools => $_getList(0);
}

/// Internal: the runtime asks, for the run it is executing, to delegate one
/// task. The run names itself and the assignment it holds; everything else is
/// resolved from the orchestrator's own tables and the run's frozen roster.
class CallTeamToolRequest extends $pb.GeneratedMessage {
  factory CallTeamToolRequest({
    $core.String? runId,
    $core.String? assignmentAttemptId,
    $core.String? approvalId,
    $core.String? toolCallId,
    $core.String? toolName,
    $1.Struct? args,
  }) {
    final result = CallTeamToolRequest._();
    if (runId != null) result.runId = runId;
    if (assignmentAttemptId != null)
      result.assignmentAttemptId = assignmentAttemptId;
    if (approvalId != null) result.approvalId = approvalId;
    if (toolCallId != null) result.toolCallId = toolCallId;
    if (toolName != null) result.toolName = toolName;
    if (args != null) result.args = args;
    return result;
  }

  CallTeamToolRequest._();

  factory CallTeamToolRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallTeamToolRequest()..mergeFromBuffer(data, registry);
  factory CallTeamToolRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallTeamToolRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CallTeamToolRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CallTeamToolRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..aOS(2, _omitFieldNames ? '' : 'assignmentAttemptId')
    ..aOS(3, _omitFieldNames ? '' : 'approvalId')
    ..aOS(4, _omitFieldNames ? '' : 'toolCallId')
    ..aOS(5, _omitFieldNames ? '' : 'toolName')
    ..aOM<$1.Struct>(6, _omitFieldNames ? '' : 'args',
        subBuilder: $1.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallTeamToolRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallTeamToolRequest copyWith(void Function(CallTeamToolRequest) updates) =>
      super.copyWith((message) => updates(message as CallTeamToolRequest))
          as CallTeamToolRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use CallTeamToolRequest() / CallTeamToolRequest.new instead')
  static CallTeamToolRequest create() => CallTeamToolRequest._();
  static $pb.GeneratedMessage $_createMessage() => CallTeamToolRequest._();
  @$core.override
  CallTeamToolRequest createEmptyInstance() => CallTeamToolRequest._();
  @$core.pragma('dart2js:noInline')
  static CallTeamToolRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CallTeamToolRequest>(
          CallTeamToolRequest.$_createMessage);
  static CallTeamToolRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get runId => $_getSZ(0);
  @$pb.TagNumber(1)
  set runId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRunId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRunId() => $_clearField(1);

  /// Must be the run's current assignment attempt: a fenced or reassigned
  /// worker cannot create a delegation.
  @$pb.TagNumber(2)
  $core.String get assignmentAttemptId => $_getSZ(1);
  @$pb.TagNumber(2)
  set assignmentAttemptId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAssignmentAttemptId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAssignmentAttemptId() => $_clearField(2);

  /// The decided approval, when the team.delegate policy requires one.
  @$pb.TagNumber(3)
  $core.String get approvalId => $_getSZ(2);
  @$pb.TagNumber(3)
  set approvalId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasApprovalId() => $_has(2);
  @$pb.TagNumber(3)
  void clearApprovalId() => $_clearField(3);

  /// The model's tool call. A retry with the same ID and arguments returns the
  /// delegation it already created.
  @$pb.TagNumber(4)
  $core.String get toolCallId => $_getSZ(3);
  @$pb.TagNumber(4)
  set toolCallId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasToolCallId() => $_has(3);
  @$pb.TagNumber(4)
  void clearToolCallId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get toolName => $_getSZ(4);
  @$pb.TagNumber(5)
  set toolName($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasToolName() => $_has(4);
  @$pb.TagNumber(5)
  void clearToolName() => $_clearField(5);

  @$pb.TagNumber(6)
  $1.Struct get args => $_getN(5);
  @$pb.TagNumber(6)
  set args($1.Struct value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasArgs() => $_has(5);
  @$pb.TagNumber(6)
  void clearArgs() => $_clearField(6);
  @$pb.TagNumber(6)
  $1.Struct ensureArgs() => $_ensure(5);
}

/// The result the model sees: {delegation_id, agent, state}.
class CallTeamToolResponse extends $pb.GeneratedMessage {
  factory CallTeamToolResponse({
    $1.Struct? result,
  }) {
    final result$ = CallTeamToolResponse._();
    if (result != null) result$.result = result;
    return result$;
  }

  CallTeamToolResponse._();

  factory CallTeamToolResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallTeamToolResponse()..mergeFromBuffer(data, registry);
  factory CallTeamToolResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallTeamToolResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CallTeamToolResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CallTeamToolResponse.$_createMessage)
    ..aOM<$1.Struct>(1, _omitFieldNames ? '' : 'result',
        subBuilder: $1.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallTeamToolResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallTeamToolResponse copyWith(void Function(CallTeamToolResponse) updates) =>
      super.copyWith((message) => updates(message as CallTeamToolResponse))
          as CallTeamToolResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CallTeamToolResponse() / CallTeamToolResponse.new instead')
  static CallTeamToolResponse create() => CallTeamToolResponse._();
  static $pb.GeneratedMessage $_createMessage() => CallTeamToolResponse._();
  @$core.override
  CallTeamToolResponse createEmptyInstance() => CallTeamToolResponse._();
  @$core.pragma('dart2js:noInline')
  static CallTeamToolResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CallTeamToolResponse>(
          CallTeamToolResponse.$_createMessage);
  static CallTeamToolResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $1.Struct get result => $_getN(0);
  @$pb.TagNumber(1)
  set result($1.Struct value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasResult() => $_has(0);
  @$pb.TagNumber(1)
  void clearResult() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.Struct ensureResult() => $_ensure(0);
}

/// A task a Turing turn delegated to a specialist, as its card shows it.
class Delegation extends $pb.GeneratedMessage {
  factory Delegation({
    $core.String? delegationId,
    $core.String? parentSessionId,
    $core.String? parentRunId,
    $core.String? childSessionId,
    $core.String? childRunId,
    $core.String? profileId,
    $core.String? displayName,
    $core.String? emoji,
    $core.String? task,
    $core.String? state,
    $core.String? approvalId,
    $core.String? errorCode,
    $core.bool? joined,
    $core.String? continuationRunId,
    $2.Timestamp? createdAt,
    $2.Timestamp? finishedAt,
    $core.String? summary,
    $core.Iterable<$core.String>? egressTools,
    $core.String? egressConsent,
    $core.bool? egressRequired,
    $core.String? externalAgentId,
    $core.String? externalAgentName,
    $core.String? externalAgentEndpointHost,
    $core.String? model,
    $core.String? askedByDelegationId,
    $core.String? askedByProfileId,
    $core.String? askedByDisplayName,
    $core.String? askedByEmoji,
    $core.String? rootRunId,
    $core.int? depth,
    $core.String? activeRunId,
    $core.Iterable<$core.String>? selectedTools,
    $core.Iterable<$core.String>? handoffFiles,
    $core.String? handoffState,
    $core.Iterable<$core.String>? returnArtifacts,
    $core.String? traceId,
    $core.String? stepSummary,
    $core.int? toolCallCount,
  }) {
    final result = Delegation._();
    if (delegationId != null) result.delegationId = delegationId;
    if (parentSessionId != null) result.parentSessionId = parentSessionId;
    if (parentRunId != null) result.parentRunId = parentRunId;
    if (childSessionId != null) result.childSessionId = childSessionId;
    if (childRunId != null) result.childRunId = childRunId;
    if (profileId != null) result.profileId = profileId;
    if (displayName != null) result.displayName = displayName;
    if (emoji != null) result.emoji = emoji;
    if (task != null) result.task = task;
    if (state != null) result.state = state;
    if (approvalId != null) result.approvalId = approvalId;
    if (errorCode != null) result.errorCode = errorCode;
    if (joined != null) result.joined = joined;
    if (continuationRunId != null) result.continuationRunId = continuationRunId;
    if (createdAt != null) result.createdAt = createdAt;
    if (finishedAt != null) result.finishedAt = finishedAt;
    if (summary != null) result.summary = summary;
    if (egressTools != null) result.egressTools.addAll(egressTools);
    if (egressConsent != null) result.egressConsent = egressConsent;
    if (egressRequired != null) result.egressRequired = egressRequired;
    if (externalAgentId != null) result.externalAgentId = externalAgentId;
    if (externalAgentName != null) result.externalAgentName = externalAgentName;
    if (externalAgentEndpointHost != null)
      result.externalAgentEndpointHost = externalAgentEndpointHost;
    if (model != null) result.model = model;
    if (askedByDelegationId != null)
      result.askedByDelegationId = askedByDelegationId;
    if (askedByProfileId != null) result.askedByProfileId = askedByProfileId;
    if (askedByDisplayName != null)
      result.askedByDisplayName = askedByDisplayName;
    if (askedByEmoji != null) result.askedByEmoji = askedByEmoji;
    if (rootRunId != null) result.rootRunId = rootRunId;
    if (depth != null) result.depth = depth;
    if (activeRunId != null) result.activeRunId = activeRunId;
    if (selectedTools != null) result.selectedTools.addAll(selectedTools);
    if (handoffFiles != null) result.handoffFiles.addAll(handoffFiles);
    if (handoffState != null) result.handoffState = handoffState;
    if (returnArtifacts != null) result.returnArtifacts.addAll(returnArtifacts);
    if (traceId != null) result.traceId = traceId;
    if (stepSummary != null) result.stepSummary = stepSummary;
    if (toolCallCount != null) result.toolCallCount = toolCallCount;
    return result;
  }

  Delegation._();

  factory Delegation.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Delegation()..mergeFromBuffer(data, registry);
  factory Delegation.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Delegation()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Delegation',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: Delegation.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'delegationId')
    ..aOS(2, _omitFieldNames ? '' : 'parentSessionId')
    ..aOS(3, _omitFieldNames ? '' : 'parentRunId')
    ..aOS(4, _omitFieldNames ? '' : 'childSessionId')
    ..aOS(5, _omitFieldNames ? '' : 'childRunId')
    ..aOS(6, _omitFieldNames ? '' : 'profileId')
    ..aOS(7, _omitFieldNames ? '' : 'displayName')
    ..aOS(8, _omitFieldNames ? '' : 'emoji')
    ..aOS(9, _omitFieldNames ? '' : 'task')
    ..aOS(10, _omitFieldNames ? '' : 'state')
    ..aOS(11, _omitFieldNames ? '' : 'approvalId')
    ..aOS(12, _omitFieldNames ? '' : 'errorCode')
    ..aOB(13, _omitFieldNames ? '' : 'joined')
    ..aOS(14, _omitFieldNames ? '' : 'continuationRunId')
    ..aOM<$2.Timestamp>(15, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $2.Timestamp.$_createMessage)
    ..aOM<$2.Timestamp>(16, _omitFieldNames ? '' : 'finishedAt',
        subBuilder: $2.Timestamp.$_createMessage)
    ..aOS(17, _omitFieldNames ? '' : 'summary')
    ..pPS(18, _omitFieldNames ? '' : 'egressTools')
    ..aOS(19, _omitFieldNames ? '' : 'egressConsent')
    ..aOB(20, _omitFieldNames ? '' : 'egressRequired')
    ..aOS(21, _omitFieldNames ? '' : 'externalAgentId')
    ..aOS(22, _omitFieldNames ? '' : 'externalAgentName')
    ..aOS(23, _omitFieldNames ? '' : 'externalAgentEndpointHost')
    ..aOS(24, _omitFieldNames ? '' : 'model')
    ..aOS(25, _omitFieldNames ? '' : 'askedByDelegationId')
    ..aOS(26, _omitFieldNames ? '' : 'askedByProfileId')
    ..aOS(27, _omitFieldNames ? '' : 'askedByDisplayName')
    ..aOS(28, _omitFieldNames ? '' : 'askedByEmoji')
    ..aOS(29, _omitFieldNames ? '' : 'rootRunId')
    ..aI(30, _omitFieldNames ? '' : 'depth')
    ..aOS(31, _omitFieldNames ? '' : 'activeRunId')
    ..pPS(32, _omitFieldNames ? '' : 'selectedTools')
    ..pPS(33, _omitFieldNames ? '' : 'handoffFiles')
    ..aOS(34, _omitFieldNames ? '' : 'handoffState')
    ..pPS(35, _omitFieldNames ? '' : 'returnArtifacts')
    ..aOS(36, _omitFieldNames ? '' : 'traceId')
    ..aOS(37, _omitFieldNames ? '' : 'stepSummary')
    ..aI(38, _omitFieldNames ? '' : 'toolCallCount')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Delegation clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Delegation copyWith(void Function(Delegation) updates) =>
      super.copyWith((message) => updates(message as Delegation)) as Delegation;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Delegation() / Delegation.new instead')
  static Delegation create() => Delegation._();
  static $pb.GeneratedMessage $_createMessage() => Delegation._();
  @$core.override
  Delegation createEmptyInstance() => Delegation._();
  @$core.pragma('dart2js:noInline')
  static Delegation getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Delegation>(Delegation.$_createMessage);
  static Delegation? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get delegationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set delegationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDelegationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearDelegationId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get parentSessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set parentSessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasParentSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearParentSessionId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get parentRunId => $_getSZ(2);
  @$pb.TagNumber(3)
  set parentRunId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasParentRunId() => $_has(2);
  @$pb.TagNumber(3)
  void clearParentRunId() => $_clearField(3);

  /// The specialist's own hidden session and run. Its transcript is read with
  /// SessionService.ListMessages, and its run is cancelled with
  /// ChatService.CancelRun.
  @$pb.TagNumber(4)
  $core.String get childSessionId => $_getSZ(3);
  @$pb.TagNumber(4)
  set childSessionId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasChildSessionId() => $_has(3);
  @$pb.TagNumber(4)
  void clearChildSessionId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get childRunId => $_getSZ(4);
  @$pb.TagNumber(5)
  set childRunId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasChildRunId() => $_has(4);
  @$pb.TagNumber(5)
  void clearChildRunId() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get profileId => $_getSZ(5);
  @$pb.TagNumber(6)
  set profileId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasProfileId() => $_has(5);
  @$pb.TagNumber(6)
  void clearProfileId() => $_clearField(6);

  /// As the specialist was when the task was given, not as its profile reads
  /// now.
  @$pb.TagNumber(7)
  $core.String get displayName => $_getSZ(6);
  @$pb.TagNumber(7)
  set displayName($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasDisplayName() => $_has(6);
  @$pb.TagNumber(7)
  void clearDisplayName() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get emoji => $_getSZ(7);
  @$pb.TagNumber(8)
  set emoji($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasEmoji() => $_has(7);
  @$pb.TagNumber(8)
  void clearEmoji() => $_clearField(8);

  /// What Turing asked for, as the model wrote it. Empty for a delegation
  /// made before it was recorded.
  @$pb.TagNumber(9)
  $core.String get task => $_getSZ(8);
  @$pb.TagNumber(9)
  set task($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasTask() => $_has(8);
  @$pb.TagNumber(9)
  void clearTask() => $_clearField(9);

  /// The task's run status: queued, running (recovering is shown as running),
  /// waiting_approval, completed, failed or cancelled.
  @$pb.TagNumber(10)
  $core.String get state => $_getSZ(9);
  @$pb.TagNumber(10)
  set state($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasState() => $_has(9);
  @$pb.TagNumber(10)
  void clearState() => $_clearField(10);

  /// The approval the task is waiting on, while it waits.
  @$pb.TagNumber(11)
  $core.String get approvalId => $_getSZ(10);
  @$pb.TagNumber(11)
  set approvalId($core.String value) => $_setString(10, value);
  @$pb.TagNumber(11)
  $core.bool hasApprovalId() => $_has(10);
  @$pb.TagNumber(11)
  void clearApprovalId() => $_clearField(11);

  /// How a failed or cancelled task ended: the failure's or cancellation's
  /// code. parent_run_ended is a task stopped because its turn ended first.
  @$pb.TagNumber(12)
  $core.String get errorCode => $_getSZ(11);
  @$pb.TagNumber(12)
  set errorCode($core.String value) => $_setString(11, value);
  @$pb.TagNumber(12)
  $core.bool hasErrorCode() => $_has(11);
  @$pb.TagNumber(12)
  void clearErrorCode() => $_clearField(12);

  /// Whether the task's result went back to its conversation, and the run
  /// that answered from it.
  @$pb.TagNumber(13)
  $core.bool get joined => $_getBF(12);
  @$pb.TagNumber(13)
  set joined($core.bool value) => $_setBool(12, value);
  @$pb.TagNumber(13)
  $core.bool hasJoined() => $_has(12);
  @$pb.TagNumber(13)
  void clearJoined() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.String get continuationRunId => $_getSZ(13);
  @$pb.TagNumber(14)
  set continuationRunId($core.String value) => $_setString(13, value);
  @$pb.TagNumber(14)
  $core.bool hasContinuationRunId() => $_has(13);
  @$pb.TagNumber(14)
  void clearContinuationRunId() => $_clearField(14);

  @$pb.TagNumber(15)
  $2.Timestamp get createdAt => $_getN(14);
  @$pb.TagNumber(15)
  set createdAt($2.Timestamp value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasCreatedAt() => $_has(14);
  @$pb.TagNumber(15)
  void clearCreatedAt() => $_clearField(15);
  @$pb.TagNumber(15)
  $2.Timestamp ensureCreatedAt() => $_ensure(14);

  /// Absent while the task has not finished.
  @$pb.TagNumber(16)
  $2.Timestamp get finishedAt => $_getN(15);
  @$pb.TagNumber(16)
  set finishedAt($2.Timestamp value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasFinishedAt() => $_has(15);
  @$pb.TagNumber(16)
  void clearFinishedAt() => $_clearField(16);
  @$pb.TagNumber(16)
  $2.Timestamp ensureFinishedAt() => $_ensure(15);

  /// One line in the orchestrator's words, never a model's.
  @$pb.TagNumber(17)
  $core.String get summary => $_getSZ(16);
  @$pb.TagNumber(17)
  set summary($core.String value) => $_setString(16, value);
  @$pb.TagNumber(17)
  $core.bool hasSummary() => $_has(16);
  @$pb.TagNumber(17)
  void clearSummary() => $_clearField(17);

  /// Tools that leave the machine which the task asked the user's consent
  /// for, qualified as server/tool, and where that consent stands: pending,
  /// granted or declined, or empty when the task needed none. While it is
  /// pending the state is waiting_consent and no worker can take the task.
  @$pb.TagNumber(18)
  $pb.PbList<$core.String> get egressTools => $_getList(17);

  @$pb.TagNumber(19)
  $core.String get egressConsent => $_getSZ(18);
  @$pb.TagNumber(19)
  set egressConsent($core.String value) => $_setString(18, value);
  @$pb.TagNumber(19)
  $core.bool hasEgressConsent() => $_has(18);
  @$pb.TagNumber(19)
  void clearEgressConsent() => $_clearField(19);

  /// Declining ends the task instead of running it without egress_tools,
  /// because the specialist requires them (or targets a remote ExternalAgent).
  @$pb.TagNumber(20)
  $core.bool get egressRequired => $_getBF(19);
  @$pb.TagNumber(20)
  set egressRequired($core.bool value) => $_setBool(19, value);
  @$pb.TagNumber(20)
  $core.bool hasEgressRequired() => $_has(19);
  @$pb.TagNumber(20)
  void clearEgressRequired() => $_clearField(20);

  /// Set when this task runs on a remote ExternalAgent rather than a local
  /// model. Empty for local-model specialists.
  @$pb.TagNumber(21)
  $core.String get externalAgentId => $_getSZ(20);
  @$pb.TagNumber(21)
  set externalAgentId($core.String value) => $_setString(20, value);
  @$pb.TagNumber(21)
  $core.bool hasExternalAgentId() => $_has(20);
  @$pb.TagNumber(21)
  void clearExternalAgentId() => $_clearField(21);

  @$pb.TagNumber(22)
  $core.String get externalAgentName => $_getSZ(21);
  @$pb.TagNumber(22)
  set externalAgentName($core.String value) => $_setString(21, value);
  @$pb.TagNumber(22)
  $core.bool hasExternalAgentName() => $_has(21);
  @$pb.TagNumber(22)
  void clearExternalAgentName() => $_clearField(22);

  @$pb.TagNumber(23)
  $core.String get externalAgentEndpointHost => $_getSZ(22);
  @$pb.TagNumber(23)
  set externalAgentEndpointHost($core.String value) => $_setString(22, value);
  @$pb.TagNumber(23)
  $core.bool hasExternalAgentEndpointHost() => $_has(22);
  @$pb.TagNumber(23)
  void clearExternalAgentEndpointHost() => $_clearField(23);

  @$pb.TagNumber(24)
  $core.String get model => $_getSZ(23);
  @$pb.TagNumber(24)
  set model($core.String value) => $_setString(23, value);
  @$pb.TagNumber(24)
  $core.bool hasModel() => $_has(23);
  @$pb.TagNumber(24)
  void clearModel() => $_clearField(24);

  /// Set when another specialist brokered this request via team.ask rather than
  /// Turing delegating directly via team.delegate.
  @$pb.TagNumber(25)
  $core.String get askedByDelegationId => $_getSZ(24);
  @$pb.TagNumber(25)
  set askedByDelegationId($core.String value) => $_setString(24, value);
  @$pb.TagNumber(25)
  $core.bool hasAskedByDelegationId() => $_has(24);
  @$pb.TagNumber(25)
  void clearAskedByDelegationId() => $_clearField(25);

  @$pb.TagNumber(26)
  $core.String get askedByProfileId => $_getSZ(25);
  @$pb.TagNumber(26)
  set askedByProfileId($core.String value) => $_setString(25, value);
  @$pb.TagNumber(26)
  $core.bool hasAskedByProfileId() => $_has(25);
  @$pb.TagNumber(26)
  void clearAskedByProfileId() => $_clearField(26);

  @$pb.TagNumber(27)
  $core.String get askedByDisplayName => $_getSZ(26);
  @$pb.TagNumber(27)
  set askedByDisplayName($core.String value) => $_setString(26, value);
  @$pb.TagNumber(27)
  $core.bool hasAskedByDisplayName() => $_has(26);
  @$pb.TagNumber(27)
  void clearAskedByDisplayName() => $_clearField(27);

  @$pb.TagNumber(28)
  $core.String get askedByEmoji => $_getSZ(27);
  @$pb.TagNumber(28)
  set askedByEmoji($core.String value) => $_setString(27, value);
  @$pb.TagNumber(28)
  $core.bool hasAskedByEmoji() => $_has(27);
  @$pb.TagNumber(28)
  void clearAskedByEmoji() => $_clearField(28);

  /// The root chat turn run ID owning this delegation tree (equals
  /// parent_run_id for direct Turing delegations).
  @$pb.TagNumber(29)
  $core.String get rootRunId => $_getSZ(28);
  @$pb.TagNumber(29)
  set rootRunId($core.String value) => $_setString(28, value);
  @$pb.TagNumber(29)
  $core.bool hasRootRunId() => $_has(28);
  @$pb.TagNumber(29)
  void clearRootRunId() => $_clearField(29);

  /// Nesting depth: 1 for Turing's team.delegate, >= 2 for brokered team.ask.
  @$pb.TagNumber(30)
  $core.int get depth => $_getIZ(29);
  @$pb.TagNumber(30)
  set depth($core.int value) => $_setSignedInt32(29, value);
  @$pb.TagNumber(30)
  $core.bool hasDepth() => $_has(29);
  @$pb.TagNumber(30)
  void clearDepth() => $_clearField(30);

  /// The active specialist run (result_run_id once a specialist continuation is
  /// queued to synthesize peer results, otherwise child_run_id).
  @$pb.TagNumber(31)
  $core.String get activeRunId => $_getSZ(30);
  @$pb.TagNumber(31)
  set activeRunId($core.String value) => $_setString(30, value);
  @$pb.TagNumber(31)
  $core.bool hasActiveRunId() => $_has(30);
  @$pb.TagNumber(31)
  void clearActiveRunId() => $_clearField(31);

  /// Frozen local tool scope granted to the delegated run, qualified as
  /// server/tool (excluding tools behind pending consent until granted).
  @$pb.TagNumber(32)
  $pb.PbList<$core.String> get selectedTools => $_getList(31);

  /// Read-only parent -> child sandbox files handed off for this task (#214).
  @$pb.TagNumber(33)
  $pb.PbList<$core.String> get handoffFiles => $_getList(32);

  /// Sandbox handoff state: "", "pending", "ready", or "failed".
  @$pb.TagNumber(34)
  $core.String get handoffState => $_getSZ(33);
  @$pb.TagNumber(34)
  set handoffState($core.String value) => $_setString(33, value);
  @$pb.TagNumber(34)
  $core.bool hasHandoffState() => $_has(33);
  @$pb.TagNumber(34)
  void clearHandoffState() => $_clearField(34);

  /// Child-authored sandbox artifacts promoted back to the parent conversation
  /// (for example `delegations/{delegation_id}/{path}`).
  @$pb.TagNumber(35)
  $pb.PbList<$core.String> get returnArtifacts => $_getList(34);

  /// AUD-001 event/trace correlation ID for this delegation's root turn.
  @$pb.TagNumber(36)
  $core.String get traceId => $_getSZ(35);
  @$pb.TagNumber(36)
  set traceId($core.String value) => $_setString(35, value);
  @$pb.TagNumber(36)
  $core.bool hasTraceId() => $_has(35);
  @$pb.TagNumber(36)
  void clearTraceId() => $_clearField(36);

  /// Orchestrator-authored active planning and handoff step summary derived
  /// from committed state, never from a model.
  @$pb.TagNumber(37)
  $core.String get stepSummary => $_getSZ(36);
  @$pb.TagNumber(37)
  set stepSummary($core.String value) => $_setString(36, value);
  @$pb.TagNumber(37)
  $core.bool hasStepSummary() => $_has(36);
  @$pb.TagNumber(37)
  void clearStepSummary() => $_clearField(37);

  /// Number of tool calls recorded across the specialist run(s) so far.
  @$pb.TagNumber(38)
  $core.int get toolCallCount => $_getIZ(37);
  @$pb.TagNumber(38)
  set toolCallCount($core.int value) => $_setSignedInt32(37, value);
  @$pb.TagNumber(38)
  $core.bool hasToolCallCount() => $_has(37);
  @$pb.TagNumber(38)
  void clearToolCallCount() => $_clearField(38);
}

class ListDelegationsRequest extends $pb.GeneratedMessage {
  factory ListDelegationsRequest({
    $core.String? parentSessionId,
  }) {
    final result = ListDelegationsRequest._();
    if (parentSessionId != null) result.parentSessionId = parentSessionId;
    return result;
  }

  ListDelegationsRequest._();

  factory ListDelegationsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListDelegationsRequest()..mergeFromBuffer(data, registry);
  factory ListDelegationsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListDelegationsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListDelegationsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListDelegationsRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'parentSessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListDelegationsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListDelegationsRequest copyWith(
          void Function(ListDelegationsRequest) updates) =>
      super.copyWith((message) => updates(message as ListDelegationsRequest))
          as ListDelegationsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListDelegationsRequest() / ListDelegationsRequest.new instead')
  static ListDelegationsRequest create() => ListDelegationsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListDelegationsRequest._();
  @$core.override
  ListDelegationsRequest createEmptyInstance() => ListDelegationsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListDelegationsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListDelegationsRequest>(
          ListDelegationsRequest.$_createMessage);
  static ListDelegationsRequest? _defaultInstance;

  /// A conversation; a specialist's own session has no delegations.
  @$pb.TagNumber(1)
  $core.String get parentSessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set parentSessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasParentSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearParentSessionId() => $_clearField(1);
}

/// In the order the tasks were asked for.
class ListDelegationsResponse extends $pb.GeneratedMessage {
  factory ListDelegationsResponse({
    $core.Iterable<Delegation>? delegations,
  }) {
    final result = ListDelegationsResponse._();
    if (delegations != null) result.delegations.addAll(delegations);
    return result;
  }

  ListDelegationsResponse._();

  factory ListDelegationsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListDelegationsResponse()..mergeFromBuffer(data, registry);
  factory ListDelegationsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListDelegationsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListDelegationsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListDelegationsResponse.$_createMessage)
    ..pPM<Delegation>(1, _omitFieldNames ? '' : 'delegations',
        subBuilder: Delegation.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListDelegationsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListDelegationsResponse copyWith(
          void Function(ListDelegationsResponse) updates) =>
      super.copyWith((message) => updates(message as ListDelegationsResponse))
          as ListDelegationsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListDelegationsResponse() / ListDelegationsResponse.new instead')
  static ListDelegationsResponse create() => ListDelegationsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListDelegationsResponse._();
  @$core.override
  ListDelegationsResponse createEmptyInstance() => ListDelegationsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListDelegationsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListDelegationsResponse>(
          ListDelegationsResponse.$_createMessage);
  static ListDelegationsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<Delegation> get delegations => $_getList(0);
}

class GetDelegationRequest extends $pb.GeneratedMessage {
  factory GetDelegationRequest({
    $core.String? delegationId,
  }) {
    final result = GetDelegationRequest._();
    if (delegationId != null) result.delegationId = delegationId;
    return result;
  }

  GetDelegationRequest._();

  factory GetDelegationRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetDelegationRequest()..mergeFromBuffer(data, registry);
  factory GetDelegationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetDelegationRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetDelegationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetDelegationRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'delegationId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetDelegationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetDelegationRequest copyWith(void Function(GetDelegationRequest) updates) =>
      super.copyWith((message) => updates(message as GetDelegationRequest))
          as GetDelegationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetDelegationRequest() / GetDelegationRequest.new instead')
  static GetDelegationRequest create() => GetDelegationRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetDelegationRequest._();
  @$core.override
  GetDelegationRequest createEmptyInstance() => GetDelegationRequest._();
  @$core.pragma('dart2js:noInline')
  static GetDelegationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetDelegationRequest>(
          GetDelegationRequest.$_createMessage);
  static GetDelegationRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get delegationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set delegationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDelegationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearDelegationId() => $_clearField(1);
}

class PrepareDelegationEgressRequest extends $pb.GeneratedMessage {
  factory PrepareDelegationEgressRequest({
    $core.String? delegationId,
  }) {
    final result = PrepareDelegationEgressRequest._();
    if (delegationId != null) result.delegationId = delegationId;
    return result;
  }

  PrepareDelegationEgressRequest._();

  factory PrepareDelegationEgressRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PrepareDelegationEgressRequest()..mergeFromBuffer(data, registry);
  factory PrepareDelegationEgressRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PrepareDelegationEgressRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PrepareDelegationEgressRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: PrepareDelegationEgressRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'delegationId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareDelegationEgressRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareDelegationEgressRequest copyWith(
          void Function(PrepareDelegationEgressRequest) updates) =>
      super.copyWith(
              (message) => updates(message as PrepareDelegationEgressRequest))
          as PrepareDelegationEgressRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PrepareDelegationEgressRequest() / PrepareDelegationEgressRequest.new instead')
  static PrepareDelegationEgressRequest create() =>
      PrepareDelegationEgressRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      PrepareDelegationEgressRequest._();
  @$core.override
  PrepareDelegationEgressRequest createEmptyInstance() =>
      PrepareDelegationEgressRequest._();
  @$core.pragma('dart2js:noInline')
  static PrepareDelegationEgressRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PrepareDelegationEgressRequest>(
          PrepareDelegationEgressRequest.$_createMessage);
  static PrepareDelegationEgressRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get delegationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set delegationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDelegationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearDelegationId() => $_clearField(1);
}

class PrepareDelegationEgressResponse extends $pb.GeneratedMessage {
  factory PrepareDelegationEgressResponse({
    $3.RemoteEgressDisclosure? disclosure,
  }) {
    final result = PrepareDelegationEgressResponse._();
    if (disclosure != null) result.disclosure = disclosure;
    return result;
  }

  PrepareDelegationEgressResponse._();

  factory PrepareDelegationEgressResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PrepareDelegationEgressResponse()..mergeFromBuffer(data, registry);
  factory PrepareDelegationEgressResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PrepareDelegationEgressResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PrepareDelegationEgressResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: PrepareDelegationEgressResponse.$_createMessage)
    ..aOM<$3.RemoteEgressDisclosure>(1, _omitFieldNames ? '' : 'disclosure',
        subBuilder: $3.RemoteEgressDisclosure.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareDelegationEgressResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareDelegationEgressResponse copyWith(
          void Function(PrepareDelegationEgressResponse) updates) =>
      super.copyWith(
              (message) => updates(message as PrepareDelegationEgressResponse))
          as PrepareDelegationEgressResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PrepareDelegationEgressResponse() / PrepareDelegationEgressResponse.new instead')
  static PrepareDelegationEgressResponse create() =>
      PrepareDelegationEgressResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      PrepareDelegationEgressResponse._();
  @$core.override
  PrepareDelegationEgressResponse createEmptyInstance() =>
      PrepareDelegationEgressResponse._();
  @$core.pragma('dart2js:noInline')
  static PrepareDelegationEgressResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PrepareDelegationEgressResponse>(
          PrepareDelegationEgressResponse.$_createMessage);
  static PrepareDelegationEgressResponse? _defaultInstance;

  /// Where the task's tool calls may go and what may leave the machine. Its
  /// challenge is accepted only by DecideDelegationEgress for this
  /// delegation, never by ChatService.SendMessage.
  @$pb.TagNumber(1)
  $3.RemoteEgressDisclosure get disclosure => $_getN(0);
  @$pb.TagNumber(1)
  set disclosure($3.RemoteEgressDisclosure value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDisclosure() => $_has(0);
  @$pb.TagNumber(1)
  void clearDisclosure() => $_clearField(1);
  @$pb.TagNumber(1)
  $3.RemoteEgressDisclosure ensureDisclosure() => $_ensure(0);
}

class DecideDelegationEgressRequest extends $pb.GeneratedMessage {
  factory DecideDelegationEgressRequest({
    $core.String? delegationId,
    $3.RemoteEgressConsent? consent,
  }) {
    final result = DecideDelegationEgressRequest._();
    if (delegationId != null) result.delegationId = delegationId;
    if (consent != null) result.consent = consent;
    return result;
  }

  DecideDelegationEgressRequest._();

  factory DecideDelegationEgressRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DecideDelegationEgressRequest()..mergeFromBuffer(data, registry);
  factory DecideDelegationEgressRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DecideDelegationEgressRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DecideDelegationEgressRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DecideDelegationEgressRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'delegationId')
    ..aOM<$3.RemoteEgressConsent>(2, _omitFieldNames ? '' : 'consent',
        subBuilder: $3.RemoteEgressConsent.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DecideDelegationEgressRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DecideDelegationEgressRequest copyWith(
          void Function(DecideDelegationEgressRequest) updates) =>
      super.copyWith(
              (message) => updates(message as DecideDelegationEgressRequest))
          as DecideDelegationEgressRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DecideDelegationEgressRequest() / DecideDelegationEgressRequest.new instead')
  static DecideDelegationEgressRequest create() =>
      DecideDelegationEgressRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      DecideDelegationEgressRequest._();
  @$core.override
  DecideDelegationEgressRequest createEmptyInstance() =>
      DecideDelegationEgressRequest._();
  @$core.pragma('dart2js:noInline')
  static DecideDelegationEgressRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DecideDelegationEgressRequest>(
          DecideDelegationEgressRequest.$_createMessage);
  static DecideDelegationEgressRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get delegationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set delegationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDelegationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearDelegationId() => $_clearField(1);

  /// Present, and acknowledged, to let the task use the disclosed tools.
  /// Absent to decline: the task runs without them, or is ended when its
  /// specialist requires them.
  @$pb.TagNumber(2)
  $3.RemoteEgressConsent get consent => $_getN(1);
  @$pb.TagNumber(2)
  set consent($3.RemoteEgressConsent value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasConsent() => $_has(1);
  @$pb.TagNumber(2)
  void clearConsent() => $_clearField(2);
  @$pb.TagNumber(2)
  $3.RemoteEgressConsent ensureConsent() => $_ensure(1);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
