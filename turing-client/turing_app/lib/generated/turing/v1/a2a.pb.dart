// This is a generated file - do not edit.
//
// Generated from turing/v1/a2a.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;
import 'package:protobuf/well_known_types/google/protobuf/struct.pb.dart' as $2;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as $1;

import 'a2a.pbenum.dart';
import 'common.pbenum.dart' as $3;

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'a2a.pbenum.dart';

/// A skill advertised in the peer's Agent Card. Untrusted peer-authored
/// metadata displayed for operator review and never treated as authorization.
class A2aPeerSkill extends $pb.GeneratedMessage {
  factory A2aPeerSkill({
    $core.String? id,
    $core.String? name,
    $core.String? description,
    $core.Iterable<$core.String>? tags,
  }) {
    final result = A2aPeerSkill._();
    if (id != null) result.id = id;
    if (name != null) result.name = name;
    if (description != null) result.description = description;
    if (tags != null) result.tags.addAll(tags);
    return result;
  }

  A2aPeerSkill._();

  factory A2aPeerSkill.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      A2aPeerSkill()..mergeFromBuffer(data, registry);
  factory A2aPeerSkill.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      A2aPeerSkill()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'A2aPeerSkill',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: A2aPeerSkill.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'id')
    ..aOS(2, _omitFieldNames ? '' : 'name')
    ..aOS(3, _omitFieldNames ? '' : 'description')
    ..pPS(4, _omitFieldNames ? '' : 'tags')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  A2aPeerSkill clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  A2aPeerSkill copyWith(void Function(A2aPeerSkill) updates) =>
      super.copyWith((message) => updates(message as A2aPeerSkill))
          as A2aPeerSkill;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use A2aPeerSkill() / A2aPeerSkill.new instead')
  static A2aPeerSkill create() => A2aPeerSkill._();
  static $pb.GeneratedMessage $_createMessage() => A2aPeerSkill._();
  @$core.override
  A2aPeerSkill createEmptyInstance() => A2aPeerSkill._();
  @$core.pragma('dart2js:noInline')
  static A2aPeerSkill getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<A2aPeerSkill>(
          A2aPeerSkill.$_createMessage);
  static A2aPeerSkill? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get id => $_getSZ(0);
  @$pb.TagNumber(1)
  set id($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasId() => $_has(0);
  @$pb.TagNumber(1)
  void clearId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get name => $_getSZ(1);
  @$pb.TagNumber(2)
  set name($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasName() => $_has(1);
  @$pb.TagNumber(2)
  void clearName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get description => $_getSZ(2);
  @$pb.TagNumber(3)
  set description($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDescription() => $_has(2);
  @$pb.TagNumber(3)
  void clearDescription() => $_clearField(3);

  @$pb.TagNumber(4)
  $pb.PbList<$core.String> get tags => $_getList(3);
}

/// A registered outbound A2A v1.0 peer agent.
///
/// No field here carries a credential, and none ever will: secrets are sealed
/// at rest via secretbox and never returned over any RPC.
class A2aPeer extends $pb.GeneratedMessage {
  factory A2aPeer({
    $core.String? peerId,
    $core.String? name,
    $core.String? displayName,
    $core.String? baseUrl,
    $core.String? interfaceUrl,
    $core.String? endpointHost,
    $core.String? description,
    $core.String? version,
    $core.String? protocolVersion,
    $core.String? cardSha256,
    $core.Iterable<A2aPeerSkill>? skills,
    A2aAuthScheme? authScheme,
    $core.String? authHeader,
    $core.String? credentialHint,
    $core.bool? credentialUnreadable,
    $core.bool? enabled,
    A2aPeerLiveness? liveness,
    $core.String? statusMessage,
    $core.String? toolName,
    $3.ToolPolicy? toolPolicy,
    $1.Timestamp? lastCheckedAt,
    $1.Timestamp? createdAt,
    $1.Timestamp? updatedAt,
  }) {
    final result = A2aPeer._();
    if (peerId != null) result.peerId = peerId;
    if (name != null) result.name = name;
    if (displayName != null) result.displayName = displayName;
    if (baseUrl != null) result.baseUrl = baseUrl;
    if (interfaceUrl != null) result.interfaceUrl = interfaceUrl;
    if (endpointHost != null) result.endpointHost = endpointHost;
    if (description != null) result.description = description;
    if (version != null) result.version = version;
    if (protocolVersion != null) result.protocolVersion = protocolVersion;
    if (cardSha256 != null) result.cardSha256 = cardSha256;
    if (skills != null) result.skills.addAll(skills);
    if (authScheme != null) result.authScheme = authScheme;
    if (authHeader != null) result.authHeader = authHeader;
    if (credentialHint != null) result.credentialHint = credentialHint;
    if (credentialUnreadable != null)
      result.credentialUnreadable = credentialUnreadable;
    if (enabled != null) result.enabled = enabled;
    if (liveness != null) result.liveness = liveness;
    if (statusMessage != null) result.statusMessage = statusMessage;
    if (toolName != null) result.toolName = toolName;
    if (toolPolicy != null) result.toolPolicy = toolPolicy;
    if (lastCheckedAt != null) result.lastCheckedAt = lastCheckedAt;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    return result;
  }

  A2aPeer._();

  factory A2aPeer.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      A2aPeer()..mergeFromBuffer(data, registry);
  factory A2aPeer.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      A2aPeer()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'A2aPeer',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: A2aPeer.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'peerId')
    ..aOS(2, _omitFieldNames ? '' : 'name')
    ..aOS(3, _omitFieldNames ? '' : 'displayName')
    ..aOS(4, _omitFieldNames ? '' : 'baseUrl')
    ..aOS(5, _omitFieldNames ? '' : 'interfaceUrl')
    ..aOS(6, _omitFieldNames ? '' : 'endpointHost')
    ..aOS(7, _omitFieldNames ? '' : 'description')
    ..aOS(8, _omitFieldNames ? '' : 'version')
    ..aOS(9, _omitFieldNames ? '' : 'protocolVersion')
    ..aOS(10, _omitFieldNames ? '' : 'cardSha256')
    ..pPM<A2aPeerSkill>(11, _omitFieldNames ? '' : 'skills',
        subBuilder: A2aPeerSkill.$_createMessage)
    ..aE<A2aAuthScheme>(12, _omitFieldNames ? '' : 'authScheme',
        enumValues: A2aAuthScheme.values)
    ..aOS(13, _omitFieldNames ? '' : 'authHeader')
    ..aOS(14, _omitFieldNames ? '' : 'credentialHint')
    ..aOB(15, _omitFieldNames ? '' : 'credentialUnreadable')
    ..aOB(16, _omitFieldNames ? '' : 'enabled')
    ..aE<A2aPeerLiveness>(17, _omitFieldNames ? '' : 'liveness',
        enumValues: A2aPeerLiveness.values)
    ..aOS(18, _omitFieldNames ? '' : 'statusMessage')
    ..aOS(19, _omitFieldNames ? '' : 'toolName')
    ..aE<$3.ToolPolicy>(20, _omitFieldNames ? '' : 'toolPolicy',
        enumValues: $3.ToolPolicy.values)
    ..aOM<$1.Timestamp>(21, _omitFieldNames ? '' : 'lastCheckedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(22, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(23, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  A2aPeer clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  A2aPeer copyWith(void Function(A2aPeer) updates) =>
      super.copyWith((message) => updates(message as A2aPeer)) as A2aPeer;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use A2aPeer() / A2aPeer.new instead')
  static A2aPeer create() => A2aPeer._();
  static $pb.GeneratedMessage $_createMessage() => A2aPeer._();
  @$core.override
  A2aPeer createEmptyInstance() => A2aPeer._();
  @$core.pragma('dart2js:noInline')
  static A2aPeer getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<A2aPeer>(A2aPeer.$_createMessage);
  static A2aPeer? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get peerId => $_getSZ(0);
  @$pb.TagNumber(1)
  set peerId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPeerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearPeerId() => $_clearField(1);

  /// Local slug identity (e.g. "weather-bot"), also forming the tool name
  /// `a2a.{name}`. Unique case-insensitively.
  @$pb.TagNumber(2)
  $core.String get name => $_getSZ(1);
  @$pb.TagNumber(2)
  set name($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasName() => $_has(1);
  @$pb.TagNumber(2)
  void clearName() => $_clearField(2);

  /// Display name from the peer's Agent Card (sanitized), or name when absent.
  @$pb.TagNumber(3)
  $core.String get displayName => $_getSZ(2);
  @$pb.TagNumber(3)
  set displayName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDisplayName() => $_has(2);
  @$pb.TagNumber(3)
  void clearDisplayName() => $_clearField(3);

  /// Canonical HTTPS base URL registered by the user.
  @$pb.TagNumber(4)
  $core.String get baseUrl => $_getSZ(3);
  @$pb.TagNumber(4)
  set baseUrl($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasBaseUrl() => $_has(3);
  @$pb.TagNumber(4)
  void clearBaseUrl() => $_clearField(4);

  /// Canonical HTTPS A2A v1.0 HTTP/JSON interface URL pinned on the same
  /// origin as base_url.
  @$pb.TagNumber(5)
  $core.String get interfaceUrl => $_getSZ(4);
  @$pb.TagNumber(5)
  set interfaceUrl($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasInterfaceUrl() => $_has(4);
  @$pb.TagNumber(5)
  void clearInterfaceUrl() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get endpointHost => $_getSZ(5);
  @$pb.TagNumber(6)
  set endpointHost($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasEndpointHost() => $_has(5);
  @$pb.TagNumber(6)
  void clearEndpointHost() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get description => $_getSZ(6);
  @$pb.TagNumber(7)
  set description($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasDescription() => $_has(6);
  @$pb.TagNumber(7)
  void clearDescription() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get version => $_getSZ(7);
  @$pb.TagNumber(8)
  set version($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasVersion() => $_has(7);
  @$pb.TagNumber(8)
  void clearVersion() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get protocolVersion => $_getSZ(8);
  @$pb.TagNumber(9)
  set protocolVersion($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasProtocolVersion() => $_has(8);
  @$pb.TagNumber(9)
  void clearProtocolVersion() => $_clearField(9);

  /// SHA-256 hex digest of the last validated Agent Card JSON document.
  @$pb.TagNumber(10)
  $core.String get cardSha256 => $_getSZ(9);
  @$pb.TagNumber(10)
  set cardSha256($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasCardSha256() => $_has(9);
  @$pb.TagNumber(10)
  void clearCardSha256() => $_clearField(10);

  @$pb.TagNumber(11)
  $pb.PbList<A2aPeerSkill> get skills => $_getList(10);

  @$pb.TagNumber(12)
  A2aAuthScheme get authScheme => $_getN(11);
  @$pb.TagNumber(12)
  set authScheme(A2aAuthScheme value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasAuthScheme() => $_has(11);
  @$pb.TagNumber(12)
  void clearAuthScheme() => $_clearField(12);

  /// Custom header name when auth_scheme is API_KEY (default X-API-Key).
  @$pb.TagNumber(13)
  $core.String get authHeader => $_getSZ(12);
  @$pb.TagNumber(13)
  set authHeader($core.String value) => $_setString(12, value);
  @$pb.TagNumber(13)
  $core.bool hasAuthHeader() => $_has(12);
  @$pb.TagNumber(13)
  void clearAuthHeader() => $_clearField(13);

  /// Redacted hint of the sealed credential, or empty when no credential is set.
  @$pb.TagNumber(14)
  $core.String get credentialHint => $_getSZ(13);
  @$pb.TagNumber(14)
  set credentialHint($core.String value) => $_setString(13, value);
  @$pb.TagNumber(14)
  $core.bool hasCredentialHint() => $_has(13);
  @$pb.TagNumber(14)
  void clearCredentialHint() => $_clearField(14);

  @$pb.TagNumber(15)
  $core.bool get credentialUnreadable => $_getBF(14);
  @$pb.TagNumber(15)
  set credentialUnreadable($core.bool value) => $_setBool(14, value);
  @$pb.TagNumber(15)
  $core.bool hasCredentialUnreadable() => $_has(14);
  @$pb.TagNumber(15)
  void clearCredentialUnreadable() => $_clearField(15);

  @$pb.TagNumber(16)
  $core.bool get enabled => $_getBF(15);
  @$pb.TagNumber(16)
  set enabled($core.bool value) => $_setBool(15, value);
  @$pb.TagNumber(16)
  $core.bool hasEnabled() => $_has(15);
  @$pb.TagNumber(16)
  void clearEnabled() => $_clearField(16);

  @$pb.TagNumber(17)
  A2aPeerLiveness get liveness => $_getN(16);
  @$pb.TagNumber(17)
  set liveness(A2aPeerLiveness value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasLiveness() => $_has(16);
  @$pb.TagNumber(17)
  void clearLiveness() => $_clearField(17);

  @$pb.TagNumber(18)
  $core.String get statusMessage => $_getSZ(17);
  @$pb.TagNumber(18)
  set statusMessage($core.String value) => $_setString(17, value);
  @$pb.TagNumber(18)
  $core.bool hasStatusMessage() => $_has(17);
  @$pb.TagNumber(18)
  void clearStatusMessage() => $_clearField(18);

  /// The orchestrator tool name exposed for this peer (`a2a.{name}`).
  @$pb.TagNumber(19)
  $core.String get toolName => $_getSZ(18);
  @$pb.TagNumber(19)
  set toolName($core.String value) => $_setString(18, value);
  @$pb.TagNumber(19)
  $core.bool hasToolName() => $_has(18);
  @$pb.TagNumber(19)
  void clearToolName() => $_clearField(19);

  @$pb.TagNumber(20)
  $3.ToolPolicy get toolPolicy => $_getN(19);
  @$pb.TagNumber(20)
  set toolPolicy($3.ToolPolicy value) => $_setField(20, value);
  @$pb.TagNumber(20)
  $core.bool hasToolPolicy() => $_has(19);
  @$pb.TagNumber(20)
  void clearToolPolicy() => $_clearField(20);

  @$pb.TagNumber(21)
  $1.Timestamp get lastCheckedAt => $_getN(20);
  @$pb.TagNumber(21)
  set lastCheckedAt($1.Timestamp value) => $_setField(21, value);
  @$pb.TagNumber(21)
  $core.bool hasLastCheckedAt() => $_has(20);
  @$pb.TagNumber(21)
  void clearLastCheckedAt() => $_clearField(21);
  @$pb.TagNumber(21)
  $1.Timestamp ensureLastCheckedAt() => $_ensure(20);

  @$pb.TagNumber(22)
  $1.Timestamp get createdAt => $_getN(21);
  @$pb.TagNumber(22)
  set createdAt($1.Timestamp value) => $_setField(22, value);
  @$pb.TagNumber(22)
  $core.bool hasCreatedAt() => $_has(21);
  @$pb.TagNumber(22)
  void clearCreatedAt() => $_clearField(22);
  @$pb.TagNumber(22)
  $1.Timestamp ensureCreatedAt() => $_ensure(21);

  @$pb.TagNumber(23)
  $1.Timestamp get updatedAt => $_getN(22);
  @$pb.TagNumber(23)
  set updatedAt($1.Timestamp value) => $_setField(23, value);
  @$pb.TagNumber(23)
  $core.bool hasUpdatedAt() => $_has(22);
  @$pb.TagNumber(23)
  void clearUpdatedAt() => $_clearField(23);
  @$pb.TagNumber(23)
  $1.Timestamp ensureUpdatedAt() => $_ensure(22);
}

class RegisterA2aPeerRequest extends $pb.GeneratedMessage {
  factory RegisterA2aPeerRequest({
    $core.String? name,
    $core.String? baseUrl,
    A2aAuthScheme? authScheme,
    $core.String? authHeader,
    $core.String? credential,
    $core.bool? consentAcknowledged,
  }) {
    final result = RegisterA2aPeerRequest._();
    if (name != null) result.name = name;
    if (baseUrl != null) result.baseUrl = baseUrl;
    if (authScheme != null) result.authScheme = authScheme;
    if (authHeader != null) result.authHeader = authHeader;
    if (credential != null) result.credential = credential;
    if (consentAcknowledged != null)
      result.consentAcknowledged = consentAcknowledged;
    return result;
  }

  RegisterA2aPeerRequest._();

  factory RegisterA2aPeerRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RegisterA2aPeerRequest()..mergeFromBuffer(data, registry);
  factory RegisterA2aPeerRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RegisterA2aPeerRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RegisterA2aPeerRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RegisterA2aPeerRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'name')
    ..aOS(2, _omitFieldNames ? '' : 'baseUrl')
    ..aE<A2aAuthScheme>(3, _omitFieldNames ? '' : 'authScheme',
        enumValues: A2aAuthScheme.values)
    ..aOS(4, _omitFieldNames ? '' : 'authHeader')
    ..aOS(5, _omitFieldNames ? '' : 'credential')
    ..aOB(6, _omitFieldNames ? '' : 'consentAcknowledged')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RegisterA2aPeerRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RegisterA2aPeerRequest copyWith(
          void Function(RegisterA2aPeerRequest) updates) =>
      super.copyWith((message) => updates(message as RegisterA2aPeerRequest))
          as RegisterA2aPeerRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RegisterA2aPeerRequest() / RegisterA2aPeerRequest.new instead')
  static RegisterA2aPeerRequest create() => RegisterA2aPeerRequest._();
  static $pb.GeneratedMessage $_createMessage() => RegisterA2aPeerRequest._();
  @$core.override
  RegisterA2aPeerRequest createEmptyInstance() => RegisterA2aPeerRequest._();
  @$core.pragma('dart2js:noInline')
  static RegisterA2aPeerRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RegisterA2aPeerRequest>(
          RegisterA2aPeerRequest.$_createMessage);
  static RegisterA2aPeerRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get name => $_getSZ(0);
  @$pb.TagNumber(1)
  set name($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasName() => $_has(0);
  @$pb.TagNumber(1)
  void clearName() => $_clearField(1);

  /// Absolute HTTPS URL of the A2A v1.0 peer.
  @$pb.TagNumber(2)
  $core.String get baseUrl => $_getSZ(1);
  @$pb.TagNumber(2)
  set baseUrl($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasBaseUrl() => $_has(1);
  @$pb.TagNumber(2)
  void clearBaseUrl() => $_clearField(2);

  @$pb.TagNumber(3)
  A2aAuthScheme get authScheme => $_getN(2);
  @$pb.TagNumber(3)
  set authScheme(A2aAuthScheme value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasAuthScheme() => $_has(2);
  @$pb.TagNumber(3)
  void clearAuthScheme() => $_clearField(3);

  /// Custom header name when auth_scheme is API_KEY. Empty defaults to X-API-Key.
  @$pb.TagNumber(4)
  $core.String get authHeader => $_getSZ(3);
  @$pb.TagNumber(4)
  set authHeader($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAuthHeader() => $_has(3);
  @$pb.TagNumber(4)
  void clearAuthHeader() => $_clearField(4);

  /// Write-only credential. Sealed at rest, never echoed, never audited.
  @$pb.TagNumber(5)
  $core.String get credential => $_getSZ(4);
  @$pb.TagNumber(5)
  set credential($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasCredential() => $_has(4);
  @$pb.TagNumber(5)
  void clearCredential() => $_clearField(5);

  /// Explicit user consent to fetch the peer's Agent Card and register it.
  @$pb.TagNumber(6)
  $core.bool get consentAcknowledged => $_getBF(5);
  @$pb.TagNumber(6)
  set consentAcknowledged($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasConsentAcknowledged() => $_has(5);
  @$pb.TagNumber(6)
  void clearConsentAcknowledged() => $_clearField(6);
}

class ListA2aPeersRequest extends $pb.GeneratedMessage {
  factory ListA2aPeersRequest() => ListA2aPeersRequest._();

  ListA2aPeersRequest._();

  factory ListA2aPeersRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListA2aPeersRequest()..mergeFromBuffer(data, registry);
  factory ListA2aPeersRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListA2aPeersRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListA2aPeersRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListA2aPeersRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListA2aPeersRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListA2aPeersRequest copyWith(void Function(ListA2aPeersRequest) updates) =>
      super.copyWith((message) => updates(message as ListA2aPeersRequest))
          as ListA2aPeersRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use ListA2aPeersRequest() / ListA2aPeersRequest.new instead')
  static ListA2aPeersRequest create() => ListA2aPeersRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListA2aPeersRequest._();
  @$core.override
  ListA2aPeersRequest createEmptyInstance() => ListA2aPeersRequest._();
  @$core.pragma('dart2js:noInline')
  static ListA2aPeersRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListA2aPeersRequest>(
          ListA2aPeersRequest.$_createMessage);
  static ListA2aPeersRequest? _defaultInstance;
}

class ListA2aPeersResponse extends $pb.GeneratedMessage {
  factory ListA2aPeersResponse({
    $core.Iterable<A2aPeer>? peers,
    $core.bool? credentialStorageConfigured,
    $core.String? storageUnconfiguredReason,
  }) {
    final result = ListA2aPeersResponse._();
    if (peers != null) result.peers.addAll(peers);
    if (credentialStorageConfigured != null)
      result.credentialStorageConfigured = credentialStorageConfigured;
    if (storageUnconfiguredReason != null)
      result.storageUnconfiguredReason = storageUnconfiguredReason;
    return result;
  }

  ListA2aPeersResponse._();

  factory ListA2aPeersResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListA2aPeersResponse()..mergeFromBuffer(data, registry);
  factory ListA2aPeersResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListA2aPeersResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListA2aPeersResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListA2aPeersResponse.$_createMessage)
    ..pPM<A2aPeer>(1, _omitFieldNames ? '' : 'peers',
        subBuilder: A2aPeer.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'credentialStorageConfigured')
    ..aOS(3, _omitFieldNames ? '' : 'storageUnconfiguredReason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListA2aPeersResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListA2aPeersResponse copyWith(void Function(ListA2aPeersResponse) updates) =>
      super.copyWith((message) => updates(message as ListA2aPeersResponse))
          as ListA2aPeersResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListA2aPeersResponse() / ListA2aPeersResponse.new instead')
  static ListA2aPeersResponse create() => ListA2aPeersResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListA2aPeersResponse._();
  @$core.override
  ListA2aPeersResponse createEmptyInstance() => ListA2aPeersResponse._();
  @$core.pragma('dart2js:noInline')
  static ListA2aPeersResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListA2aPeersResponse>(
          ListA2aPeersResponse.$_createMessage);
  static ListA2aPeersResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<A2aPeer> get peers => $_getList(0);

  @$pb.TagNumber(2)
  $core.bool get credentialStorageConfigured => $_getBF(1);
  @$pb.TagNumber(2)
  set credentialStorageConfigured($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCredentialStorageConfigured() => $_has(1);
  @$pb.TagNumber(2)
  void clearCredentialStorageConfigured() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get storageUnconfiguredReason => $_getSZ(2);
  @$pb.TagNumber(3)
  set storageUnconfiguredReason($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasStorageUnconfiguredReason() => $_has(2);
  @$pb.TagNumber(3)
  void clearStorageUnconfiguredReason() => $_clearField(3);
}

class GetA2aPeerRequest extends $pb.GeneratedMessage {
  factory GetA2aPeerRequest({
    $core.String? peerId,
  }) {
    final result = GetA2aPeerRequest._();
    if (peerId != null) result.peerId = peerId;
    return result;
  }

  GetA2aPeerRequest._();

  factory GetA2aPeerRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetA2aPeerRequest()..mergeFromBuffer(data, registry);
  factory GetA2aPeerRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetA2aPeerRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetA2aPeerRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetA2aPeerRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'peerId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetA2aPeerRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetA2aPeerRequest copyWith(void Function(GetA2aPeerRequest) updates) =>
      super.copyWith((message) => updates(message as GetA2aPeerRequest))
          as GetA2aPeerRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use GetA2aPeerRequest() / GetA2aPeerRequest.new instead')
  static GetA2aPeerRequest create() => GetA2aPeerRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetA2aPeerRequest._();
  @$core.override
  GetA2aPeerRequest createEmptyInstance() => GetA2aPeerRequest._();
  @$core.pragma('dart2js:noInline')
  static GetA2aPeerRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<GetA2aPeerRequest>(
          GetA2aPeerRequest.$_createMessage);
  static GetA2aPeerRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get peerId => $_getSZ(0);
  @$pb.TagNumber(1)
  set peerId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPeerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearPeerId() => $_clearField(1);
}

class SetA2aPeerEnabledRequest extends $pb.GeneratedMessage {
  factory SetA2aPeerEnabledRequest({
    $core.String? peerId,
    $core.bool? enabled,
  }) {
    final result = SetA2aPeerEnabledRequest._();
    if (peerId != null) result.peerId = peerId;
    if (enabled != null) result.enabled = enabled;
    return result;
  }

  SetA2aPeerEnabledRequest._();

  factory SetA2aPeerEnabledRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetA2aPeerEnabledRequest()..mergeFromBuffer(data, registry);
  factory SetA2aPeerEnabledRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetA2aPeerEnabledRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetA2aPeerEnabledRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetA2aPeerEnabledRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'peerId')
    ..aOB(2, _omitFieldNames ? '' : 'enabled')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetA2aPeerEnabledRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetA2aPeerEnabledRequest copyWith(
          void Function(SetA2aPeerEnabledRequest) updates) =>
      super.copyWith((message) => updates(message as SetA2aPeerEnabledRequest))
          as SetA2aPeerEnabledRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetA2aPeerEnabledRequest() / SetA2aPeerEnabledRequest.new instead')
  static SetA2aPeerEnabledRequest create() => SetA2aPeerEnabledRequest._();
  static $pb.GeneratedMessage $_createMessage() => SetA2aPeerEnabledRequest._();
  @$core.override
  SetA2aPeerEnabledRequest createEmptyInstance() =>
      SetA2aPeerEnabledRequest._();
  @$core.pragma('dart2js:noInline')
  static SetA2aPeerEnabledRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetA2aPeerEnabledRequest>(
          SetA2aPeerEnabledRequest.$_createMessage);
  static SetA2aPeerEnabledRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get peerId => $_getSZ(0);
  @$pb.TagNumber(1)
  set peerId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPeerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearPeerId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get enabled => $_getBF(1);
  @$pb.TagNumber(2)
  set enabled($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEnabled() => $_has(1);
  @$pb.TagNumber(2)
  void clearEnabled() => $_clearField(2);
}

class RefreshA2aPeerCardRequest extends $pb.GeneratedMessage {
  factory RefreshA2aPeerCardRequest({
    $core.String? peerId,
  }) {
    final result = RefreshA2aPeerCardRequest._();
    if (peerId != null) result.peerId = peerId;
    return result;
  }

  RefreshA2aPeerCardRequest._();

  factory RefreshA2aPeerCardRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RefreshA2aPeerCardRequest()..mergeFromBuffer(data, registry);
  factory RefreshA2aPeerCardRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RefreshA2aPeerCardRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RefreshA2aPeerCardRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RefreshA2aPeerCardRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'peerId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RefreshA2aPeerCardRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RefreshA2aPeerCardRequest copyWith(
          void Function(RefreshA2aPeerCardRequest) updates) =>
      super.copyWith((message) => updates(message as RefreshA2aPeerCardRequest))
          as RefreshA2aPeerCardRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RefreshA2aPeerCardRequest() / RefreshA2aPeerCardRequest.new instead')
  static RefreshA2aPeerCardRequest create() => RefreshA2aPeerCardRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RefreshA2aPeerCardRequest._();
  @$core.override
  RefreshA2aPeerCardRequest createEmptyInstance() =>
      RefreshA2aPeerCardRequest._();
  @$core.pragma('dart2js:noInline')
  static RefreshA2aPeerCardRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RefreshA2aPeerCardRequest>(
          RefreshA2aPeerCardRequest.$_createMessage);
  static RefreshA2aPeerCardRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get peerId => $_getSZ(0);
  @$pb.TagNumber(1)
  set peerId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPeerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearPeerId() => $_clearField(1);
}

class RotateA2aPeerCredentialRequest extends $pb.GeneratedMessage {
  factory RotateA2aPeerCredentialRequest({
    $core.String? peerId,
    A2aAuthScheme? authScheme,
    $core.String? authHeader,
    $core.String? credential,
  }) {
    final result = RotateA2aPeerCredentialRequest._();
    if (peerId != null) result.peerId = peerId;
    if (authScheme != null) result.authScheme = authScheme;
    if (authHeader != null) result.authHeader = authHeader;
    if (credential != null) result.credential = credential;
    return result;
  }

  RotateA2aPeerCredentialRequest._();

  factory RotateA2aPeerCredentialRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RotateA2aPeerCredentialRequest()..mergeFromBuffer(data, registry);
  factory RotateA2aPeerCredentialRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RotateA2aPeerCredentialRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RotateA2aPeerCredentialRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RotateA2aPeerCredentialRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'peerId')
    ..aE<A2aAuthScheme>(2, _omitFieldNames ? '' : 'authScheme',
        enumValues: A2aAuthScheme.values)
    ..aOS(3, _omitFieldNames ? '' : 'authHeader')
    ..aOS(4, _omitFieldNames ? '' : 'credential')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RotateA2aPeerCredentialRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RotateA2aPeerCredentialRequest copyWith(
          void Function(RotateA2aPeerCredentialRequest) updates) =>
      super.copyWith(
              (message) => updates(message as RotateA2aPeerCredentialRequest))
          as RotateA2aPeerCredentialRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RotateA2aPeerCredentialRequest() / RotateA2aPeerCredentialRequest.new instead')
  static RotateA2aPeerCredentialRequest create() =>
      RotateA2aPeerCredentialRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RotateA2aPeerCredentialRequest._();
  @$core.override
  RotateA2aPeerCredentialRequest createEmptyInstance() =>
      RotateA2aPeerCredentialRequest._();
  @$core.pragma('dart2js:noInline')
  static RotateA2aPeerCredentialRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RotateA2aPeerCredentialRequest>(
          RotateA2aPeerCredentialRequest.$_createMessage);
  static RotateA2aPeerCredentialRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get peerId => $_getSZ(0);
  @$pb.TagNumber(1)
  set peerId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPeerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearPeerId() => $_clearField(1);

  @$pb.TagNumber(2)
  A2aAuthScheme get authScheme => $_getN(1);
  @$pb.TagNumber(2)
  set authScheme(A2aAuthScheme value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasAuthScheme() => $_has(1);
  @$pb.TagNumber(2)
  void clearAuthScheme() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get authHeader => $_getSZ(2);
  @$pb.TagNumber(3)
  set authHeader($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAuthHeader() => $_has(2);
  @$pb.TagNumber(3)
  void clearAuthHeader() => $_clearField(3);

  /// Write-only replacement credential. Empty clears stored credential when
  /// auth_scheme is NONE.
  @$pb.TagNumber(4)
  $core.String get credential => $_getSZ(3);
  @$pb.TagNumber(4)
  set credential($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasCredential() => $_has(3);
  @$pb.TagNumber(4)
  void clearCredential() => $_clearField(4);
}

class DeleteA2aPeerRequest extends $pb.GeneratedMessage {
  factory DeleteA2aPeerRequest({
    $core.String? peerId,
  }) {
    final result = DeleteA2aPeerRequest._();
    if (peerId != null) result.peerId = peerId;
    return result;
  }

  DeleteA2aPeerRequest._();

  factory DeleteA2aPeerRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteA2aPeerRequest()..mergeFromBuffer(data, registry);
  factory DeleteA2aPeerRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteA2aPeerRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteA2aPeerRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteA2aPeerRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'peerId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteA2aPeerRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteA2aPeerRequest copyWith(void Function(DeleteA2aPeerRequest) updates) =>
      super.copyWith((message) => updates(message as DeleteA2aPeerRequest))
          as DeleteA2aPeerRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteA2aPeerRequest() / DeleteA2aPeerRequest.new instead')
  static DeleteA2aPeerRequest create() => DeleteA2aPeerRequest._();
  static $pb.GeneratedMessage $_createMessage() => DeleteA2aPeerRequest._();
  @$core.override
  DeleteA2aPeerRequest createEmptyInstance() => DeleteA2aPeerRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteA2aPeerRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteA2aPeerRequest>(
          DeleteA2aPeerRequest.$_createMessage);
  static DeleteA2aPeerRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get peerId => $_getSZ(0);
  @$pb.TagNumber(1)
  set peerId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPeerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearPeerId() => $_clearField(1);
}

class DeleteA2aPeerResponse extends $pb.GeneratedMessage {
  factory DeleteA2aPeerResponse() => DeleteA2aPeerResponse._();

  DeleteA2aPeerResponse._();

  factory DeleteA2aPeerResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteA2aPeerResponse()..mergeFromBuffer(data, registry);
  factory DeleteA2aPeerResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteA2aPeerResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteA2aPeerResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteA2aPeerResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteA2aPeerResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteA2aPeerResponse copyWith(
          void Function(DeleteA2aPeerResponse) updates) =>
      super.copyWith((message) => updates(message as DeleteA2aPeerResponse))
          as DeleteA2aPeerResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteA2aPeerResponse() / DeleteA2aPeerResponse.new instead')
  static DeleteA2aPeerResponse create() => DeleteA2aPeerResponse._();
  static $pb.GeneratedMessage $_createMessage() => DeleteA2aPeerResponse._();
  @$core.override
  DeleteA2aPeerResponse createEmptyInstance() => DeleteA2aPeerResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteA2aPeerResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteA2aPeerResponse>(
          DeleteA2aPeerResponse.$_createMessage);
  static DeleteA2aPeerResponse? _defaultInstance;
}

class A2aToolDescriptor extends $pb.GeneratedMessage {
  factory A2aToolDescriptor({
    $core.String? toolName,
    $core.String? description,
    $2.Struct? schema,
    $3.ToolPolicy? policy,
    $core.String? peerId,
    $core.String? peerName,
  }) {
    final result = A2aToolDescriptor._();
    if (toolName != null) result.toolName = toolName;
    if (description != null) result.description = description;
    if (schema != null) result.schema = schema;
    if (policy != null) result.policy = policy;
    if (peerId != null) result.peerId = peerId;
    if (peerName != null) result.peerName = peerName;
    return result;
  }

  A2aToolDescriptor._();

  factory A2aToolDescriptor.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      A2aToolDescriptor()..mergeFromBuffer(data, registry);
  factory A2aToolDescriptor.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      A2aToolDescriptor()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'A2aToolDescriptor',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: A2aToolDescriptor.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'toolName')
    ..aOS(2, _omitFieldNames ? '' : 'description')
    ..aOM<$2.Struct>(3, _omitFieldNames ? '' : 'schema',
        subBuilder: $2.Struct.$_createMessage)
    ..aE<$3.ToolPolicy>(4, _omitFieldNames ? '' : 'policy',
        enumValues: $3.ToolPolicy.values)
    ..aOS(5, _omitFieldNames ? '' : 'peerId')
    ..aOS(6, _omitFieldNames ? '' : 'peerName')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  A2aToolDescriptor clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  A2aToolDescriptor copyWith(void Function(A2aToolDescriptor) updates) =>
      super.copyWith((message) => updates(message as A2aToolDescriptor))
          as A2aToolDescriptor;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use A2aToolDescriptor() / A2aToolDescriptor.new instead')
  static A2aToolDescriptor create() => A2aToolDescriptor._();
  static $pb.GeneratedMessage $_createMessage() => A2aToolDescriptor._();
  @$core.override
  A2aToolDescriptor createEmptyInstance() => A2aToolDescriptor._();
  @$core.pragma('dart2js:noInline')
  static A2aToolDescriptor getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<A2aToolDescriptor>(
          A2aToolDescriptor.$_createMessage);
  static A2aToolDescriptor? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get toolName => $_getSZ(0);
  @$pb.TagNumber(1)
  set toolName($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasToolName() => $_has(0);
  @$pb.TagNumber(1)
  void clearToolName() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get description => $_getSZ(1);
  @$pb.TagNumber(2)
  set description($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDescription() => $_has(1);
  @$pb.TagNumber(2)
  void clearDescription() => $_clearField(2);

  @$pb.TagNumber(3)
  $2.Struct get schema => $_getN(2);
  @$pb.TagNumber(3)
  set schema($2.Struct value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasSchema() => $_has(2);
  @$pb.TagNumber(3)
  void clearSchema() => $_clearField(3);
  @$pb.TagNumber(3)
  $2.Struct ensureSchema() => $_ensure(2);

  @$pb.TagNumber(4)
  $3.ToolPolicy get policy => $_getN(3);
  @$pb.TagNumber(4)
  set policy($3.ToolPolicy value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasPolicy() => $_has(3);
  @$pb.TagNumber(4)
  void clearPolicy() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get peerId => $_getSZ(4);
  @$pb.TagNumber(5)
  set peerId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasPeerId() => $_has(4);
  @$pb.TagNumber(5)
  void clearPeerId() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get peerName => $_getSZ(5);
  @$pb.TagNumber(6)
  set peerName($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasPeerName() => $_has(5);
  @$pb.TagNumber(6)
  void clearPeerName() => $_clearField(6);
}

class ListA2aToolsRequest extends $pb.GeneratedMessage {
  factory ListA2aToolsRequest() => ListA2aToolsRequest._();

  ListA2aToolsRequest._();

  factory ListA2aToolsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListA2aToolsRequest()..mergeFromBuffer(data, registry);
  factory ListA2aToolsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListA2aToolsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListA2aToolsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListA2aToolsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListA2aToolsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListA2aToolsRequest copyWith(void Function(ListA2aToolsRequest) updates) =>
      super.copyWith((message) => updates(message as ListA2aToolsRequest))
          as ListA2aToolsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use ListA2aToolsRequest() / ListA2aToolsRequest.new instead')
  static ListA2aToolsRequest create() => ListA2aToolsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListA2aToolsRequest._();
  @$core.override
  ListA2aToolsRequest createEmptyInstance() => ListA2aToolsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListA2aToolsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListA2aToolsRequest>(
          ListA2aToolsRequest.$_createMessage);
  static ListA2aToolsRequest? _defaultInstance;
}

class ListA2aToolsResponse extends $pb.GeneratedMessage {
  factory ListA2aToolsResponse({
    $core.Iterable<A2aToolDescriptor>? tools,
  }) {
    final result = ListA2aToolsResponse._();
    if (tools != null) result.tools.addAll(tools);
    return result;
  }

  ListA2aToolsResponse._();

  factory ListA2aToolsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListA2aToolsResponse()..mergeFromBuffer(data, registry);
  factory ListA2aToolsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListA2aToolsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListA2aToolsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListA2aToolsResponse.$_createMessage)
    ..pPM<A2aToolDescriptor>(1, _omitFieldNames ? '' : 'tools',
        subBuilder: A2aToolDescriptor.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListA2aToolsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListA2aToolsResponse copyWith(void Function(ListA2aToolsResponse) updates) =>
      super.copyWith((message) => updates(message as ListA2aToolsResponse))
          as ListA2aToolsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListA2aToolsResponse() / ListA2aToolsResponse.new instead')
  static ListA2aToolsResponse create() => ListA2aToolsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListA2aToolsResponse._();
  @$core.override
  ListA2aToolsResponse createEmptyInstance() => ListA2aToolsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListA2aToolsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListA2aToolsResponse>(
          ListA2aToolsResponse.$_createMessage);
  static ListA2aToolsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<A2aToolDescriptor> get tools => $_getList(0);
}

class CallA2aToolRequest extends $pb.GeneratedMessage {
  factory CallA2aToolRequest({
    $core.String? runId,
    $core.String? assignmentAttemptId,
    $core.String? approvalId,
    $core.String? toolCallId,
    $core.String? toolName,
    $2.Struct? args,
  }) {
    final result = CallA2aToolRequest._();
    if (runId != null) result.runId = runId;
    if (assignmentAttemptId != null)
      result.assignmentAttemptId = assignmentAttemptId;
    if (approvalId != null) result.approvalId = approvalId;
    if (toolCallId != null) result.toolCallId = toolCallId;
    if (toolName != null) result.toolName = toolName;
    if (args != null) result.args = args;
    return result;
  }

  CallA2aToolRequest._();

  factory CallA2aToolRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallA2aToolRequest()..mergeFromBuffer(data, registry);
  factory CallA2aToolRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallA2aToolRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CallA2aToolRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CallA2aToolRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..aOS(2, _omitFieldNames ? '' : 'assignmentAttemptId')
    ..aOS(3, _omitFieldNames ? '' : 'approvalId')
    ..aOS(4, _omitFieldNames ? '' : 'toolCallId')
    ..aOS(5, _omitFieldNames ? '' : 'toolName')
    ..aOM<$2.Struct>(6, _omitFieldNames ? '' : 'args',
        subBuilder: $2.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallA2aToolRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallA2aToolRequest copyWith(void Function(CallA2aToolRequest) updates) =>
      super.copyWith((message) => updates(message as CallA2aToolRequest))
          as CallA2aToolRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use CallA2aToolRequest() / CallA2aToolRequest.new instead')
  static CallA2aToolRequest create() => CallA2aToolRequest._();
  static $pb.GeneratedMessage $_createMessage() => CallA2aToolRequest._();
  @$core.override
  CallA2aToolRequest createEmptyInstance() => CallA2aToolRequest._();
  @$core.pragma('dart2js:noInline')
  static CallA2aToolRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CallA2aToolRequest>(
          CallA2aToolRequest.$_createMessage);
  static CallA2aToolRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get runId => $_getSZ(0);
  @$pb.TagNumber(1)
  set runId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRunId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRunId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get assignmentAttemptId => $_getSZ(1);
  @$pb.TagNumber(2)
  set assignmentAttemptId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAssignmentAttemptId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAssignmentAttemptId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get approvalId => $_getSZ(2);
  @$pb.TagNumber(3)
  set approvalId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasApprovalId() => $_has(2);
  @$pb.TagNumber(3)
  void clearApprovalId() => $_clearField(3);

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
  $2.Struct get args => $_getN(5);
  @$pb.TagNumber(6)
  set args($2.Struct value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasArgs() => $_has(5);
  @$pb.TagNumber(6)
  void clearArgs() => $_clearField(6);
  @$pb.TagNumber(6)
  $2.Struct ensureArgs() => $_ensure(5);
}

class CallA2aToolResponse extends $pb.GeneratedMessage {
  factory CallA2aToolResponse({
    $2.Struct? result,
  }) {
    final result$ = CallA2aToolResponse._();
    if (result != null) result$.result = result;
    return result$;
  }

  CallA2aToolResponse._();

  factory CallA2aToolResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallA2aToolResponse()..mergeFromBuffer(data, registry);
  factory CallA2aToolResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallA2aToolResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CallA2aToolResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CallA2aToolResponse.$_createMessage)
    ..aOM<$2.Struct>(1, _omitFieldNames ? '' : 'result',
        subBuilder: $2.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallA2aToolResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallA2aToolResponse copyWith(void Function(CallA2aToolResponse) updates) =>
      super.copyWith((message) => updates(message as CallA2aToolResponse))
          as CallA2aToolResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use CallA2aToolResponse() / CallA2aToolResponse.new instead')
  static CallA2aToolResponse create() => CallA2aToolResponse._();
  static $pb.GeneratedMessage $_createMessage() => CallA2aToolResponse._();
  @$core.override
  CallA2aToolResponse createEmptyInstance() => CallA2aToolResponse._();
  @$core.pragma('dart2js:noInline')
  static CallA2aToolResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CallA2aToolResponse>(
          CallA2aToolResponse.$_createMessage);
  static CallA2aToolResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $2.Struct get result => $_getN(0);
  @$pb.TagNumber(1)
  set result($2.Struct value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasResult() => $_has(0);
  @$pb.TagNumber(1)
  void clearResult() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.Struct ensureResult() => $_ensure(0);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
