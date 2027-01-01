// This is a generated file - do not edit.
//
// Generated from turing/v1/harnesses.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as $1;

import 'harnesses.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'harnesses.pbenum.dart';

/// An external coding/agent harness (such as Claude Code, Codex, Copilot,
/// Antigravity, or a custom ACP harness) backed by a host-configured worker
/// profile. Never holds arbitrary shell commands or credentials; profile_id
/// selects a pre-configured profile advertised by a live runtime worker.
class AgentHarness extends $pb.GeneratedMessage {
  factory AgentHarness({
    $core.String? harnessId,
    $core.String? displayName,
    AgentHarnessVendor? vendor,
    AgentHarnessTransport? transport,
    $core.String? profileId,
    $core.String? modelOverride,
    AgentHarnessGovernanceMode? governanceMode,
    $core.bool? turingMcpBridgeEnabled,
    $core.bool? ephemeralSessionMode,
    $core.bool? enabled,
    $core.bool? profileAvailable,
    $1.Timestamp? createdAt,
    $1.Timestamp? updatedAt,
  }) {
    final result = AgentHarness._();
    if (harnessId != null) result.harnessId = harnessId;
    if (displayName != null) result.displayName = displayName;
    if (vendor != null) result.vendor = vendor;
    if (transport != null) result.transport = transport;
    if (profileId != null) result.profileId = profileId;
    if (modelOverride != null) result.modelOverride = modelOverride;
    if (governanceMode != null) result.governanceMode = governanceMode;
    if (turingMcpBridgeEnabled != null)
      result.turingMcpBridgeEnabled = turingMcpBridgeEnabled;
    if (ephemeralSessionMode != null)
      result.ephemeralSessionMode = ephemeralSessionMode;
    if (enabled != null) result.enabled = enabled;
    if (profileAvailable != null) result.profileAvailable = profileAvailable;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    return result;
  }

  AgentHarness._();

  factory AgentHarness.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentHarness()..mergeFromBuffer(data, registry);
  factory AgentHarness.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AgentHarness()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AgentHarness',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: AgentHarness.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'harnessId')
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aE<AgentHarnessVendor>(3, _omitFieldNames ? '' : 'vendor',
        enumValues: AgentHarnessVendor.values)
    ..aE<AgentHarnessTransport>(4, _omitFieldNames ? '' : 'transport',
        enumValues: AgentHarnessTransport.values)
    ..aOS(5, _omitFieldNames ? '' : 'profileId')
    ..aOS(6, _omitFieldNames ? '' : 'modelOverride')
    ..aE<AgentHarnessGovernanceMode>(7, _omitFieldNames ? '' : 'governanceMode',
        enumValues: AgentHarnessGovernanceMode.values)
    ..aOB(8, _omitFieldNames ? '' : 'turingMcpBridgeEnabled')
    ..aOB(9, _omitFieldNames ? '' : 'ephemeralSessionMode')
    ..aOB(10, _omitFieldNames ? '' : 'enabled')
    ..aOB(11, _omitFieldNames ? '' : 'profileAvailable')
    ..aOM<$1.Timestamp>(12, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(13, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentHarness clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AgentHarness copyWith(void Function(AgentHarness) updates) =>
      super.copyWith((message) => updates(message as AgentHarness))
          as AgentHarness;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AgentHarness() / AgentHarness.new instead')
  static AgentHarness create() => AgentHarness._();
  static $pb.GeneratedMessage $_createMessage() => AgentHarness._();
  @$core.override
  AgentHarness createEmptyInstance() => AgentHarness._();
  @$core.pragma('dart2js:noInline')
  static AgentHarness getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<AgentHarness>(
          AgentHarness.$_createMessage);
  static AgentHarness? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get harnessId => $_getSZ(0);
  @$pb.TagNumber(1)
  set harnessId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasHarnessId() => $_has(0);
  @$pb.TagNumber(1)
  void clearHarnessId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  @$pb.TagNumber(3)
  AgentHarnessVendor get vendor => $_getN(2);
  @$pb.TagNumber(3)
  set vendor(AgentHarnessVendor value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasVendor() => $_has(2);
  @$pb.TagNumber(3)
  void clearVendor() => $_clearField(3);

  @$pb.TagNumber(4)
  AgentHarnessTransport get transport => $_getN(3);
  @$pb.TagNumber(4)
  set transport(AgentHarnessTransport value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasTransport() => $_has(3);
  @$pb.TagNumber(4)
  void clearTransport() => $_clearField(4);

  /// Host-configured worker profile identifier (never an arbitrary command or secret).
  @$pb.TagNumber(5)
  $core.String get profileId => $_getSZ(4);
  @$pb.TagNumber(5)
  set profileId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasProfileId() => $_has(4);
  @$pb.TagNumber(5)
  void clearProfileId() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get modelOverride => $_getSZ(5);
  @$pb.TagNumber(6)
  set modelOverride($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasModelOverride() => $_has(5);
  @$pb.TagNumber(6)
  void clearModelOverride() => $_clearField(6);

  @$pb.TagNumber(7)
  AgentHarnessGovernanceMode get governanceMode => $_getN(6);
  @$pb.TagNumber(7)
  set governanceMode(AgentHarnessGovernanceMode value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasGovernanceMode() => $_has(6);
  @$pb.TagNumber(7)
  void clearGovernanceMode() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.bool get turingMcpBridgeEnabled => $_getBF(7);
  @$pb.TagNumber(8)
  set turingMcpBridgeEnabled($core.bool value) => $_setBool(7, value);
  @$pb.TagNumber(8)
  $core.bool hasTuringMcpBridgeEnabled() => $_has(7);
  @$pb.TagNumber(8)
  void clearTuringMcpBridgeEnabled() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.bool get ephemeralSessionMode => $_getBF(8);
  @$pb.TagNumber(9)
  set ephemeralSessionMode($core.bool value) => $_setBool(8, value);
  @$pb.TagNumber(9)
  $core.bool hasEphemeralSessionMode() => $_has(8);
  @$pb.TagNumber(9)
  void clearEphemeralSessionMode() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.bool get enabled => $_getBF(9);
  @$pb.TagNumber(10)
  set enabled($core.bool value) => $_setBool(9, value);
  @$pb.TagNumber(10)
  $core.bool hasEnabled() => $_has(9);
  @$pb.TagNumber(10)
  void clearEnabled() => $_clearField(10);

  /// Whether at least one live connected worker currently advertises profile_id
  /// with a matching vendor, transport, and governance capability.
  @$pb.TagNumber(11)
  $core.bool get profileAvailable => $_getBF(10);
  @$pb.TagNumber(11)
  set profileAvailable($core.bool value) => $_setBool(10, value);
  @$pb.TagNumber(11)
  $core.bool hasProfileAvailable() => $_has(10);
  @$pb.TagNumber(11)
  void clearProfileAvailable() => $_clearField(11);

  @$pb.TagNumber(12)
  $1.Timestamp get createdAt => $_getN(11);
  @$pb.TagNumber(12)
  set createdAt($1.Timestamp value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasCreatedAt() => $_has(11);
  @$pb.TagNumber(12)
  void clearCreatedAt() => $_clearField(12);
  @$pb.TagNumber(12)
  $1.Timestamp ensureCreatedAt() => $_ensure(11);

  @$pb.TagNumber(13)
  $1.Timestamp get updatedAt => $_getN(12);
  @$pb.TagNumber(13)
  set updatedAt($1.Timestamp value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasUpdatedAt() => $_has(12);
  @$pb.TagNumber(13)
  void clearUpdatedAt() => $_clearField(13);
  @$pb.TagNumber(13)
  $1.Timestamp ensureUpdatedAt() => $_ensure(12);
}

/// One host-configured harness profile advertised by a connected worker.
/// Contains capability metadata only — never host paths, commands, or secrets.
class AdvertisedHarnessProfile extends $pb.GeneratedMessage {
  factory AdvertisedHarnessProfile({
    $core.String? profileId,
    AgentHarnessVendor? vendor,
    AgentHarnessTransport? transport,
    $core.String? displayName,
    $core.String? defaultModel,
    $core.bool? supportsTuringMcpOnly,
    $core.String? endpointHost,
    $core.bool? supportsMcpBridge,
  }) {
    final result = AdvertisedHarnessProfile._();
    if (profileId != null) result.profileId = profileId;
    if (vendor != null) result.vendor = vendor;
    if (transport != null) result.transport = transport;
    if (displayName != null) result.displayName = displayName;
    if (defaultModel != null) result.defaultModel = defaultModel;
    if (supportsTuringMcpOnly != null)
      result.supportsTuringMcpOnly = supportsTuringMcpOnly;
    if (endpointHost != null) result.endpointHost = endpointHost;
    if (supportsMcpBridge != null) result.supportsMcpBridge = supportsMcpBridge;
    return result;
  }

  AdvertisedHarnessProfile._();

  factory AdvertisedHarnessProfile.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AdvertisedHarnessProfile()..mergeFromBuffer(data, registry);
  factory AdvertisedHarnessProfile.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AdvertisedHarnessProfile()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AdvertisedHarnessProfile',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: AdvertisedHarnessProfile.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'profileId')
    ..aE<AgentHarnessVendor>(2, _omitFieldNames ? '' : 'vendor',
        enumValues: AgentHarnessVendor.values)
    ..aE<AgentHarnessTransport>(3, _omitFieldNames ? '' : 'transport',
        enumValues: AgentHarnessTransport.values)
    ..aOS(4, _omitFieldNames ? '' : 'displayName')
    ..aOS(5, _omitFieldNames ? '' : 'defaultModel')
    ..aOB(6, _omitFieldNames ? '' : 'supportsTuringMcpOnly')
    ..aOS(7, _omitFieldNames ? '' : 'endpointHost')
    ..aOB(8, _omitFieldNames ? '' : 'supportsMcpBridge')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AdvertisedHarnessProfile clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AdvertisedHarnessProfile copyWith(
          void Function(AdvertisedHarnessProfile) updates) =>
      super.copyWith((message) => updates(message as AdvertisedHarnessProfile))
          as AdvertisedHarnessProfile;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AdvertisedHarnessProfile() / AdvertisedHarnessProfile.new instead')
  static AdvertisedHarnessProfile create() => AdvertisedHarnessProfile._();
  static $pb.GeneratedMessage $_createMessage() => AdvertisedHarnessProfile._();
  @$core.override
  AdvertisedHarnessProfile createEmptyInstance() =>
      AdvertisedHarnessProfile._();
  @$core.pragma('dart2js:noInline')
  static AdvertisedHarnessProfile getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AdvertisedHarnessProfile>(
          AdvertisedHarnessProfile.$_createMessage);
  static AdvertisedHarnessProfile? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get profileId => $_getSZ(0);
  @$pb.TagNumber(1)
  set profileId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasProfileId() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfileId() => $_clearField(1);

  @$pb.TagNumber(2)
  AgentHarnessVendor get vendor => $_getN(1);
  @$pb.TagNumber(2)
  set vendor(AgentHarnessVendor value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasVendor() => $_has(1);
  @$pb.TagNumber(2)
  void clearVendor() => $_clearField(2);

  @$pb.TagNumber(3)
  AgentHarnessTransport get transport => $_getN(2);
  @$pb.TagNumber(3)
  set transport(AgentHarnessTransport value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasTransport() => $_has(2);
  @$pb.TagNumber(3)
  void clearTransport() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get displayName => $_getSZ(3);
  @$pb.TagNumber(4)
  set displayName($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasDisplayName() => $_has(3);
  @$pb.TagNumber(4)
  void clearDisplayName() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get defaultModel => $_getSZ(4);
  @$pb.TagNumber(5)
  set defaultModel($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasDefaultModel() => $_has(4);
  @$pb.TagNumber(5)
  void clearDefaultModel() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get supportsTuringMcpOnly => $_getBF(5);
  @$pb.TagNumber(6)
  set supportsTuringMcpOnly($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasSupportsTuringMcpOnly() => $_has(5);
  @$pb.TagNumber(6)
  void clearSupportsTuringMcpOnly() => $_clearField(6);

  /// Canonical remote endpoint host for http_acp profiles only (empty for
  /// acp_stdio and cli_exec transports). Disclosed in egress consent and bound
  /// in claim matching so re-pointing endpoint_url cannot redirect queued runs.
  @$pb.TagNumber(7)
  $core.String get endpointHost => $_getSZ(6);
  @$pb.TagNumber(7)
  set endpointHost($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasEndpointHost() => $_has(6);
  @$pb.TagNumber(7)
  void clearEndpointHost() => $_clearField(7);

  /// Whether the advertising worker has a validated loopback Turing MCP bridge
  /// configured (endpoint URL, bearer token, and explicit allowed tool names)
  /// to serve harnesses with turing_mcp_bridge_enabled = true.
  @$pb.TagNumber(8)
  $core.bool get supportsMcpBridge => $_getBF(7);
  @$pb.TagNumber(8)
  set supportsMcpBridge($core.bool value) => $_setBool(7, value);
  @$pb.TagNumber(8)
  $core.bool hasSupportsMcpBridge() => $_has(7);
  @$pb.TagNumber(8)
  void clearSupportsMcpBridge() => $_clearField(8);
}

class CreateAgentHarnessRequest extends $pb.GeneratedMessage {
  factory CreateAgentHarnessRequest({
    $core.String? displayName,
    AgentHarnessVendor? vendor,
    AgentHarnessTransport? transport,
    $core.String? profileId,
    $core.String? modelOverride,
    AgentHarnessGovernanceMode? governanceMode,
    $core.bool? turingMcpBridgeEnabled,
    $core.bool? ephemeralSessionMode,
    $core.bool? enabled,
  }) {
    final result = CreateAgentHarnessRequest._();
    if (displayName != null) result.displayName = displayName;
    if (vendor != null) result.vendor = vendor;
    if (transport != null) result.transport = transport;
    if (profileId != null) result.profileId = profileId;
    if (modelOverride != null) result.modelOverride = modelOverride;
    if (governanceMode != null) result.governanceMode = governanceMode;
    if (turingMcpBridgeEnabled != null)
      result.turingMcpBridgeEnabled = turingMcpBridgeEnabled;
    if (ephemeralSessionMode != null)
      result.ephemeralSessionMode = ephemeralSessionMode;
    if (enabled != null) result.enabled = enabled;
    return result;
  }

  CreateAgentHarnessRequest._();

  factory CreateAgentHarnessRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateAgentHarnessRequest()..mergeFromBuffer(data, registry);
  factory CreateAgentHarnessRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateAgentHarnessRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateAgentHarnessRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CreateAgentHarnessRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'displayName')
    ..aE<AgentHarnessVendor>(2, _omitFieldNames ? '' : 'vendor',
        enumValues: AgentHarnessVendor.values)
    ..aE<AgentHarnessTransport>(3, _omitFieldNames ? '' : 'transport',
        enumValues: AgentHarnessTransport.values)
    ..aOS(4, _omitFieldNames ? '' : 'profileId')
    ..aOS(5, _omitFieldNames ? '' : 'modelOverride')
    ..aE<AgentHarnessGovernanceMode>(6, _omitFieldNames ? '' : 'governanceMode',
        enumValues: AgentHarnessGovernanceMode.values)
    ..aOB(7, _omitFieldNames ? '' : 'turingMcpBridgeEnabled')
    ..aOB(8, _omitFieldNames ? '' : 'ephemeralSessionMode')
    ..aOB(9, _omitFieldNames ? '' : 'enabled')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateAgentHarnessRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateAgentHarnessRequest copyWith(
          void Function(CreateAgentHarnessRequest) updates) =>
      super.copyWith((message) => updates(message as CreateAgentHarnessRequest))
          as CreateAgentHarnessRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CreateAgentHarnessRequest() / CreateAgentHarnessRequest.new instead')
  static CreateAgentHarnessRequest create() => CreateAgentHarnessRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      CreateAgentHarnessRequest._();
  @$core.override
  CreateAgentHarnessRequest createEmptyInstance() =>
      CreateAgentHarnessRequest._();
  @$core.pragma('dart2js:noInline')
  static CreateAgentHarnessRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateAgentHarnessRequest>(
          CreateAgentHarnessRequest.$_createMessage);
  static CreateAgentHarnessRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get displayName => $_getSZ(0);
  @$pb.TagNumber(1)
  set displayName($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDisplayName() => $_has(0);
  @$pb.TagNumber(1)
  void clearDisplayName() => $_clearField(1);

  @$pb.TagNumber(2)
  AgentHarnessVendor get vendor => $_getN(1);
  @$pb.TagNumber(2)
  set vendor(AgentHarnessVendor value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasVendor() => $_has(1);
  @$pb.TagNumber(2)
  void clearVendor() => $_clearField(2);

  @$pb.TagNumber(3)
  AgentHarnessTransport get transport => $_getN(2);
  @$pb.TagNumber(3)
  set transport(AgentHarnessTransport value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasTransport() => $_has(2);
  @$pb.TagNumber(3)
  void clearTransport() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get profileId => $_getSZ(3);
  @$pb.TagNumber(4)
  set profileId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasProfileId() => $_has(3);
  @$pb.TagNumber(4)
  void clearProfileId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get modelOverride => $_getSZ(4);
  @$pb.TagNumber(5)
  set modelOverride($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasModelOverride() => $_has(4);
  @$pb.TagNumber(5)
  void clearModelOverride() => $_clearField(5);

  @$pb.TagNumber(6)
  AgentHarnessGovernanceMode get governanceMode => $_getN(5);
  @$pb.TagNumber(6)
  set governanceMode(AgentHarnessGovernanceMode value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasGovernanceMode() => $_has(5);
  @$pb.TagNumber(6)
  void clearGovernanceMode() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.bool get turingMcpBridgeEnabled => $_getBF(6);
  @$pb.TagNumber(7)
  set turingMcpBridgeEnabled($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasTuringMcpBridgeEnabled() => $_has(6);
  @$pb.TagNumber(7)
  void clearTuringMcpBridgeEnabled() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.bool get ephemeralSessionMode => $_getBF(7);
  @$pb.TagNumber(8)
  set ephemeralSessionMode($core.bool value) => $_setBool(7, value);
  @$pb.TagNumber(8)
  $core.bool hasEphemeralSessionMode() => $_has(7);
  @$pb.TagNumber(8)
  void clearEphemeralSessionMode() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.bool get enabled => $_getBF(8);
  @$pb.TagNumber(9)
  set enabled($core.bool value) => $_setBool(8, value);
  @$pb.TagNumber(9)
  $core.bool hasEnabled() => $_has(8);
  @$pb.TagNumber(9)
  void clearEnabled() => $_clearField(9);
}

class UpdateAgentHarnessRequest extends $pb.GeneratedMessage {
  factory UpdateAgentHarnessRequest({
    $core.String? harnessId,
    $core.String? displayName,
    AgentHarnessVendor? vendor,
    AgentHarnessTransport? transport,
    $core.String? profileId,
    $core.String? modelOverride,
    AgentHarnessGovernanceMode? governanceMode,
    $core.bool? turingMcpBridgeEnabled,
    $core.bool? ephemeralSessionMode,
    $core.bool? enabled,
  }) {
    final result = UpdateAgentHarnessRequest._();
    if (harnessId != null) result.harnessId = harnessId;
    if (displayName != null) result.displayName = displayName;
    if (vendor != null) result.vendor = vendor;
    if (transport != null) result.transport = transport;
    if (profileId != null) result.profileId = profileId;
    if (modelOverride != null) result.modelOverride = modelOverride;
    if (governanceMode != null) result.governanceMode = governanceMode;
    if (turingMcpBridgeEnabled != null)
      result.turingMcpBridgeEnabled = turingMcpBridgeEnabled;
    if (ephemeralSessionMode != null)
      result.ephemeralSessionMode = ephemeralSessionMode;
    if (enabled != null) result.enabled = enabled;
    return result;
  }

  UpdateAgentHarnessRequest._();

  factory UpdateAgentHarnessRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateAgentHarnessRequest()..mergeFromBuffer(data, registry);
  factory UpdateAgentHarnessRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateAgentHarnessRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UpdateAgentHarnessRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: UpdateAgentHarnessRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'harnessId')
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aE<AgentHarnessVendor>(3, _omitFieldNames ? '' : 'vendor',
        enumValues: AgentHarnessVendor.values)
    ..aE<AgentHarnessTransport>(4, _omitFieldNames ? '' : 'transport',
        enumValues: AgentHarnessTransport.values)
    ..aOS(5, _omitFieldNames ? '' : 'profileId')
    ..aOS(6, _omitFieldNames ? '' : 'modelOverride')
    ..aE<AgentHarnessGovernanceMode>(7, _omitFieldNames ? '' : 'governanceMode',
        enumValues: AgentHarnessGovernanceMode.values)
    ..aOB(8, _omitFieldNames ? '' : 'turingMcpBridgeEnabled')
    ..aOB(9, _omitFieldNames ? '' : 'ephemeralSessionMode')
    ..aOB(10, _omitFieldNames ? '' : 'enabled')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateAgentHarnessRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateAgentHarnessRequest copyWith(
          void Function(UpdateAgentHarnessRequest) updates) =>
      super.copyWith((message) => updates(message as UpdateAgentHarnessRequest))
          as UpdateAgentHarnessRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UpdateAgentHarnessRequest() / UpdateAgentHarnessRequest.new instead')
  static UpdateAgentHarnessRequest create() => UpdateAgentHarnessRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      UpdateAgentHarnessRequest._();
  @$core.override
  UpdateAgentHarnessRequest createEmptyInstance() =>
      UpdateAgentHarnessRequest._();
  @$core.pragma('dart2js:noInline')
  static UpdateAgentHarnessRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UpdateAgentHarnessRequest>(
          UpdateAgentHarnessRequest.$_createMessage);
  static UpdateAgentHarnessRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get harnessId => $_getSZ(0);
  @$pb.TagNumber(1)
  set harnessId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasHarnessId() => $_has(0);
  @$pb.TagNumber(1)
  void clearHarnessId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  @$pb.TagNumber(3)
  AgentHarnessVendor get vendor => $_getN(2);
  @$pb.TagNumber(3)
  set vendor(AgentHarnessVendor value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasVendor() => $_has(2);
  @$pb.TagNumber(3)
  void clearVendor() => $_clearField(3);

  @$pb.TagNumber(4)
  AgentHarnessTransport get transport => $_getN(3);
  @$pb.TagNumber(4)
  set transport(AgentHarnessTransport value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasTransport() => $_has(3);
  @$pb.TagNumber(4)
  void clearTransport() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get profileId => $_getSZ(4);
  @$pb.TagNumber(5)
  set profileId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasProfileId() => $_has(4);
  @$pb.TagNumber(5)
  void clearProfileId() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get modelOverride => $_getSZ(5);
  @$pb.TagNumber(6)
  set modelOverride($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasModelOverride() => $_has(5);
  @$pb.TagNumber(6)
  void clearModelOverride() => $_clearField(6);

  @$pb.TagNumber(7)
  AgentHarnessGovernanceMode get governanceMode => $_getN(6);
  @$pb.TagNumber(7)
  set governanceMode(AgentHarnessGovernanceMode value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasGovernanceMode() => $_has(6);
  @$pb.TagNumber(7)
  void clearGovernanceMode() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.bool get turingMcpBridgeEnabled => $_getBF(7);
  @$pb.TagNumber(8)
  set turingMcpBridgeEnabled($core.bool value) => $_setBool(7, value);
  @$pb.TagNumber(8)
  $core.bool hasTuringMcpBridgeEnabled() => $_has(7);
  @$pb.TagNumber(8)
  void clearTuringMcpBridgeEnabled() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.bool get ephemeralSessionMode => $_getBF(8);
  @$pb.TagNumber(9)
  set ephemeralSessionMode($core.bool value) => $_setBool(8, value);
  @$pb.TagNumber(9)
  $core.bool hasEphemeralSessionMode() => $_has(8);
  @$pb.TagNumber(9)
  void clearEphemeralSessionMode() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.bool get enabled => $_getBF(9);
  @$pb.TagNumber(10)
  set enabled($core.bool value) => $_setBool(9, value);
  @$pb.TagNumber(10)
  $core.bool hasEnabled() => $_has(9);
  @$pb.TagNumber(10)
  void clearEnabled() => $_clearField(10);
}

class DeleteAgentHarnessRequest extends $pb.GeneratedMessage {
  factory DeleteAgentHarnessRequest({
    $core.String? harnessId,
  }) {
    final result = DeleteAgentHarnessRequest._();
    if (harnessId != null) result.harnessId = harnessId;
    return result;
  }

  DeleteAgentHarnessRequest._();

  factory DeleteAgentHarnessRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteAgentHarnessRequest()..mergeFromBuffer(data, registry);
  factory DeleteAgentHarnessRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteAgentHarnessRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteAgentHarnessRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteAgentHarnessRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'harnessId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteAgentHarnessRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteAgentHarnessRequest copyWith(
          void Function(DeleteAgentHarnessRequest) updates) =>
      super.copyWith((message) => updates(message as DeleteAgentHarnessRequest))
          as DeleteAgentHarnessRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteAgentHarnessRequest() / DeleteAgentHarnessRequest.new instead')
  static DeleteAgentHarnessRequest create() => DeleteAgentHarnessRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      DeleteAgentHarnessRequest._();
  @$core.override
  DeleteAgentHarnessRequest createEmptyInstance() =>
      DeleteAgentHarnessRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteAgentHarnessRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteAgentHarnessRequest>(
          DeleteAgentHarnessRequest.$_createMessage);
  static DeleteAgentHarnessRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get harnessId => $_getSZ(0);
  @$pb.TagNumber(1)
  set harnessId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasHarnessId() => $_has(0);
  @$pb.TagNumber(1)
  void clearHarnessId() => $_clearField(1);
}

class DeleteAgentHarnessResponse extends $pb.GeneratedMessage {
  factory DeleteAgentHarnessResponse() => DeleteAgentHarnessResponse._();

  DeleteAgentHarnessResponse._();

  factory DeleteAgentHarnessResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteAgentHarnessResponse()..mergeFromBuffer(data, registry);
  factory DeleteAgentHarnessResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteAgentHarnessResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteAgentHarnessResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteAgentHarnessResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteAgentHarnessResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteAgentHarnessResponse copyWith(
          void Function(DeleteAgentHarnessResponse) updates) =>
      super.copyWith(
              (message) => updates(message as DeleteAgentHarnessResponse))
          as DeleteAgentHarnessResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteAgentHarnessResponse() / DeleteAgentHarnessResponse.new instead')
  static DeleteAgentHarnessResponse create() => DeleteAgentHarnessResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      DeleteAgentHarnessResponse._();
  @$core.override
  DeleteAgentHarnessResponse createEmptyInstance() =>
      DeleteAgentHarnessResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteAgentHarnessResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteAgentHarnessResponse>(
          DeleteAgentHarnessResponse.$_createMessage);
  static DeleteAgentHarnessResponse? _defaultInstance;
}

class ListAgentHarnessesRequest extends $pb.GeneratedMessage {
  factory ListAgentHarnessesRequest() => ListAgentHarnessesRequest._();

  ListAgentHarnessesRequest._();

  factory ListAgentHarnessesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAgentHarnessesRequest()..mergeFromBuffer(data, registry);
  factory ListAgentHarnessesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAgentHarnessesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListAgentHarnessesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListAgentHarnessesRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAgentHarnessesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAgentHarnessesRequest copyWith(
          void Function(ListAgentHarnessesRequest) updates) =>
      super.copyWith((message) => updates(message as ListAgentHarnessesRequest))
          as ListAgentHarnessesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListAgentHarnessesRequest() / ListAgentHarnessesRequest.new instead')
  static ListAgentHarnessesRequest create() => ListAgentHarnessesRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListAgentHarnessesRequest._();
  @$core.override
  ListAgentHarnessesRequest createEmptyInstance() =>
      ListAgentHarnessesRequest._();
  @$core.pragma('dart2js:noInline')
  static ListAgentHarnessesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListAgentHarnessesRequest>(
          ListAgentHarnessesRequest.$_createMessage);
  static ListAgentHarnessesRequest? _defaultInstance;
}

class ListAgentHarnessesResponse extends $pb.GeneratedMessage {
  factory ListAgentHarnessesResponse({
    $core.Iterable<AgentHarness>? harnesses,
    $core.bool? featureEnabled,
  }) {
    final result = ListAgentHarnessesResponse._();
    if (harnesses != null) result.harnesses.addAll(harnesses);
    if (featureEnabled != null) result.featureEnabled = featureEnabled;
    return result;
  }

  ListAgentHarnessesResponse._();

  factory ListAgentHarnessesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAgentHarnessesResponse()..mergeFromBuffer(data, registry);
  factory ListAgentHarnessesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAgentHarnessesResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListAgentHarnessesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListAgentHarnessesResponse.$_createMessage)
    ..pPM<AgentHarness>(1, _omitFieldNames ? '' : 'harnesses',
        subBuilder: AgentHarness.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'featureEnabled')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAgentHarnessesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAgentHarnessesResponse copyWith(
          void Function(ListAgentHarnessesResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListAgentHarnessesResponse))
          as ListAgentHarnessesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListAgentHarnessesResponse() / ListAgentHarnessesResponse.new instead')
  static ListAgentHarnessesResponse create() => ListAgentHarnessesResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListAgentHarnessesResponse._();
  @$core.override
  ListAgentHarnessesResponse createEmptyInstance() =>
      ListAgentHarnessesResponse._();
  @$core.pragma('dart2js:noInline')
  static ListAgentHarnessesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListAgentHarnessesResponse>(
          ListAgentHarnessesResponse.$_createMessage);
  static ListAgentHarnessesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<AgentHarness> get harnesses => $_getList(0);

  @$pb.TagNumber(2)
  $core.bool get featureEnabled => $_getBF(1);
  @$pb.TagNumber(2)
  set featureEnabled($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasFeatureEnabled() => $_has(1);
  @$pb.TagNumber(2)
  void clearFeatureEnabled() => $_clearField(2);
}

class ListAvailableHarnessProfilesRequest extends $pb.GeneratedMessage {
  factory ListAvailableHarnessProfilesRequest() =>
      ListAvailableHarnessProfilesRequest._();

  ListAvailableHarnessProfilesRequest._();

  factory ListAvailableHarnessProfilesRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAvailableHarnessProfilesRequest()..mergeFromBuffer(data, registry);
  factory ListAvailableHarnessProfilesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAvailableHarnessProfilesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListAvailableHarnessProfilesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListAvailableHarnessProfilesRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAvailableHarnessProfilesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAvailableHarnessProfilesRequest copyWith(
          void Function(ListAvailableHarnessProfilesRequest) updates) =>
      super.copyWith((message) =>
              updates(message as ListAvailableHarnessProfilesRequest))
          as ListAvailableHarnessProfilesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListAvailableHarnessProfilesRequest() / ListAvailableHarnessProfilesRequest.new instead')
  static ListAvailableHarnessProfilesRequest create() =>
      ListAvailableHarnessProfilesRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListAvailableHarnessProfilesRequest._();
  @$core.override
  ListAvailableHarnessProfilesRequest createEmptyInstance() =>
      ListAvailableHarnessProfilesRequest._();
  @$core.pragma('dart2js:noInline')
  static ListAvailableHarnessProfilesRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              ListAvailableHarnessProfilesRequest>(
          ListAvailableHarnessProfilesRequest.$_createMessage);
  static ListAvailableHarnessProfilesRequest? _defaultInstance;
}

class ListAvailableHarnessProfilesResponse extends $pb.GeneratedMessage {
  factory ListAvailableHarnessProfilesResponse({
    $core.Iterable<AdvertisedHarnessProfile>? profiles,
    $core.bool? featureEnabled,
  }) {
    final result = ListAvailableHarnessProfilesResponse._();
    if (profiles != null) result.profiles.addAll(profiles);
    if (featureEnabled != null) result.featureEnabled = featureEnabled;
    return result;
  }

  ListAvailableHarnessProfilesResponse._();

  factory ListAvailableHarnessProfilesResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAvailableHarnessProfilesResponse()..mergeFromBuffer(data, registry);
  factory ListAvailableHarnessProfilesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAvailableHarnessProfilesResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListAvailableHarnessProfilesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListAvailableHarnessProfilesResponse.$_createMessage)
    ..pPM<AdvertisedHarnessProfile>(1, _omitFieldNames ? '' : 'profiles',
        subBuilder: AdvertisedHarnessProfile.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'featureEnabled')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAvailableHarnessProfilesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAvailableHarnessProfilesResponse copyWith(
          void Function(ListAvailableHarnessProfilesResponse) updates) =>
      super.copyWith((message) =>
              updates(message as ListAvailableHarnessProfilesResponse))
          as ListAvailableHarnessProfilesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListAvailableHarnessProfilesResponse() / ListAvailableHarnessProfilesResponse.new instead')
  static ListAvailableHarnessProfilesResponse create() =>
      ListAvailableHarnessProfilesResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListAvailableHarnessProfilesResponse._();
  @$core.override
  ListAvailableHarnessProfilesResponse createEmptyInstance() =>
      ListAvailableHarnessProfilesResponse._();
  @$core.pragma('dart2js:noInline')
  static ListAvailableHarnessProfilesResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              ListAvailableHarnessProfilesResponse>(
          ListAvailableHarnessProfilesResponse.$_createMessage);
  static ListAvailableHarnessProfilesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<AdvertisedHarnessProfile> get profiles => $_getList(0);

  @$pb.TagNumber(2)
  $core.bool get featureEnabled => $_getBF(1);
  @$pb.TagNumber(2)
  set featureEnabled($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasFeatureEnabled() => $_has(1);
  @$pb.TagNumber(2)
  void clearFeatureEnabled() => $_clearField(2);
}

class GetSessionAgentHarnessRequest extends $pb.GeneratedMessage {
  factory GetSessionAgentHarnessRequest({
    $core.String? sessionId,
  }) {
    final result = GetSessionAgentHarnessRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  GetSessionAgentHarnessRequest._();

  factory GetSessionAgentHarnessRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSessionAgentHarnessRequest()..mergeFromBuffer(data, registry);
  factory GetSessionAgentHarnessRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSessionAgentHarnessRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSessionAgentHarnessRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetSessionAgentHarnessRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionAgentHarnessRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionAgentHarnessRequest copyWith(
          void Function(GetSessionAgentHarnessRequest) updates) =>
      super.copyWith(
              (message) => updates(message as GetSessionAgentHarnessRequest))
          as GetSessionAgentHarnessRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetSessionAgentHarnessRequest() / GetSessionAgentHarnessRequest.new instead')
  static GetSessionAgentHarnessRequest create() =>
      GetSessionAgentHarnessRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetSessionAgentHarnessRequest._();
  @$core.override
  GetSessionAgentHarnessRequest createEmptyInstance() =>
      GetSessionAgentHarnessRequest._();
  @$core.pragma('dart2js:noInline')
  static GetSessionAgentHarnessRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetSessionAgentHarnessRequest>(
          GetSessionAgentHarnessRequest.$_createMessage);
  static GetSessionAgentHarnessRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);
}

class SetSessionAgentHarnessRequest extends $pb.GeneratedMessage {
  factory SetSessionAgentHarnessRequest({
    $core.String? sessionId,
    $core.String? harnessId,
  }) {
    final result = SetSessionAgentHarnessRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (harnessId != null) result.harnessId = harnessId;
    return result;
  }

  SetSessionAgentHarnessRequest._();

  factory SetSessionAgentHarnessRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetSessionAgentHarnessRequest()..mergeFromBuffer(data, registry);
  factory SetSessionAgentHarnessRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetSessionAgentHarnessRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetSessionAgentHarnessRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetSessionAgentHarnessRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'harnessId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetSessionAgentHarnessRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetSessionAgentHarnessRequest copyWith(
          void Function(SetSessionAgentHarnessRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SetSessionAgentHarnessRequest))
          as SetSessionAgentHarnessRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetSessionAgentHarnessRequest() / SetSessionAgentHarnessRequest.new instead')
  static SetSessionAgentHarnessRequest create() =>
      SetSessionAgentHarnessRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SetSessionAgentHarnessRequest._();
  @$core.override
  SetSessionAgentHarnessRequest createEmptyInstance() =>
      SetSessionAgentHarnessRequest._();
  @$core.pragma('dart2js:noInline')
  static SetSessionAgentHarnessRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetSessionAgentHarnessRequest>(
          SetSessionAgentHarnessRequest.$_createMessage);
  static SetSessionAgentHarnessRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get harnessId => $_getSZ(1);
  @$pb.TagNumber(2)
  set harnessId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasHarnessId() => $_has(1);
  @$pb.TagNumber(2)
  void clearHarnessId() => $_clearField(2);
}

class ClearSessionAgentHarnessRequest extends $pb.GeneratedMessage {
  factory ClearSessionAgentHarnessRequest({
    $core.String? sessionId,
  }) {
    final result = ClearSessionAgentHarnessRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  ClearSessionAgentHarnessRequest._();

  factory ClearSessionAgentHarnessRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ClearSessionAgentHarnessRequest()..mergeFromBuffer(data, registry);
  factory ClearSessionAgentHarnessRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ClearSessionAgentHarnessRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ClearSessionAgentHarnessRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ClearSessionAgentHarnessRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ClearSessionAgentHarnessRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ClearSessionAgentHarnessRequest copyWith(
          void Function(ClearSessionAgentHarnessRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ClearSessionAgentHarnessRequest))
          as ClearSessionAgentHarnessRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ClearSessionAgentHarnessRequest() / ClearSessionAgentHarnessRequest.new instead')
  static ClearSessionAgentHarnessRequest create() =>
      ClearSessionAgentHarnessRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ClearSessionAgentHarnessRequest._();
  @$core.override
  ClearSessionAgentHarnessRequest createEmptyInstance() =>
      ClearSessionAgentHarnessRequest._();
  @$core.pragma('dart2js:noInline')
  static ClearSessionAgentHarnessRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ClearSessionAgentHarnessRequest>(
          ClearSessionAgentHarnessRequest.$_createMessage);
  static ClearSessionAgentHarnessRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);
}

/// Active external agent harness pinned to a conversation, if any.
/// Mutually exclusive with ExternalAgent and LocalEngine overrides.
class SessionAgentHarnessResponse extends $pb.GeneratedMessage {
  factory SessionAgentHarnessResponse({
    AgentHarness? harness,
  }) {
    final result = SessionAgentHarnessResponse._();
    if (harness != null) result.harness = harness;
    return result;
  }

  SessionAgentHarnessResponse._();

  factory SessionAgentHarnessResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionAgentHarnessResponse()..mergeFromBuffer(data, registry);
  factory SessionAgentHarnessResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionAgentHarnessResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SessionAgentHarnessResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SessionAgentHarnessResponse.$_createMessage)
    ..aOM<AgentHarness>(1, _omitFieldNames ? '' : 'harness',
        subBuilder: AgentHarness.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionAgentHarnessResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionAgentHarnessResponse copyWith(
          void Function(SessionAgentHarnessResponse) updates) =>
      super.copyWith(
              (message) => updates(message as SessionAgentHarnessResponse))
          as SessionAgentHarnessResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SessionAgentHarnessResponse() / SessionAgentHarnessResponse.new instead')
  static SessionAgentHarnessResponse create() =>
      SessionAgentHarnessResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      SessionAgentHarnessResponse._();
  @$core.override
  SessionAgentHarnessResponse createEmptyInstance() =>
      SessionAgentHarnessResponse._();
  @$core.pragma('dart2js:noInline')
  static SessionAgentHarnessResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SessionAgentHarnessResponse>(
          SessionAgentHarnessResponse.$_createMessage);
  static SessionAgentHarnessResponse? _defaultInstance;

  @$pb.TagNumber(1)
  AgentHarness get harness => $_getN(0);
  @$pb.TagNumber(1)
  set harness(AgentHarness value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasHarness() => $_has(0);
  @$pb.TagNumber(1)
  void clearHarness() => $_clearField(1);
  @$pb.TagNumber(1)
  AgentHarness ensureHarness() => $_ensure(0);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
