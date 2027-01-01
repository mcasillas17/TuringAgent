// This is a generated file - do not edit.
//
// Generated from turing/v1/mcp.proto.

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

import 'common.pbenum.dart' as $2;
import 'mcp.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'mcp.pbenum.dart';

/// Write-only OAuth 2.0/2.1 client configuration for a registered remote MCP
/// server. Secrets (client_secret, refresh_token) are sealed at rest with
/// TURING_INTEGRATION_KEY and never echoed by any response.
class McpOAuthConfigInput extends $pb.GeneratedMessage {
  factory McpOAuthConfigInput({
    McpOAuthGrantType? grantType,
    $core.String? tokenUrl,
    $core.String? clientId,
    $core.String? clientSecret,
    $core.String? refreshToken,
    $core.Iterable<$core.String>? scopes,
    $core.String? resource,
  }) {
    final result = McpOAuthConfigInput._();
    if (grantType != null) result.grantType = grantType;
    if (tokenUrl != null) result.tokenUrl = tokenUrl;
    if (clientId != null) result.clientId = clientId;
    if (clientSecret != null) result.clientSecret = clientSecret;
    if (refreshToken != null) result.refreshToken = refreshToken;
    if (scopes != null) result.scopes.addAll(scopes);
    if (resource != null) result.resource = resource;
    return result;
  }

  McpOAuthConfigInput._();

  factory McpOAuthConfigInput.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpOAuthConfigInput()..mergeFromBuffer(data, registry);
  factory McpOAuthConfigInput.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpOAuthConfigInput()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'McpOAuthConfigInput',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: McpOAuthConfigInput.$_createMessage)
    ..aE<McpOAuthGrantType>(1, _omitFieldNames ? '' : 'grantType',
        enumValues: McpOAuthGrantType.values)
    ..aOS(2, _omitFieldNames ? '' : 'tokenUrl')
    ..aOS(3, _omitFieldNames ? '' : 'clientId')
    ..aOS(4, _omitFieldNames ? '' : 'clientSecret')
    ..aOS(5, _omitFieldNames ? '' : 'refreshToken')
    ..pPS(6, _omitFieldNames ? '' : 'scopes')
    ..aOS(7, _omitFieldNames ? '' : 'resource')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpOAuthConfigInput clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpOAuthConfigInput copyWith(void Function(McpOAuthConfigInput) updates) =>
      super.copyWith((message) => updates(message as McpOAuthConfigInput))
          as McpOAuthConfigInput;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use McpOAuthConfigInput() / McpOAuthConfigInput.new instead')
  static McpOAuthConfigInput create() => McpOAuthConfigInput._();
  static $pb.GeneratedMessage $_createMessage() => McpOAuthConfigInput._();
  @$core.override
  McpOAuthConfigInput createEmptyInstance() => McpOAuthConfigInput._();
  @$core.pragma('dart2js:noInline')
  static McpOAuthConfigInput getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<McpOAuthConfigInput>(
          McpOAuthConfigInput.$_createMessage);
  static McpOAuthConfigInput? _defaultInstance;

  @$pb.TagNumber(1)
  McpOAuthGrantType get grantType => $_getN(0);
  @$pb.TagNumber(1)
  set grantType(McpOAuthGrantType value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasGrantType() => $_has(0);
  @$pb.TagNumber(1)
  void clearGrantType() => $_clearField(1);

  /// Canonical public HTTPS token endpoint URL (no userinfo, query, or fragment).
  @$pb.TagNumber(2)
  $core.String get tokenUrl => $_getSZ(1);
  @$pb.TagNumber(2)
  set tokenUrl($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTokenUrl() => $_has(1);
  @$pb.TagNumber(2)
  void clearTokenUrl() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get clientId => $_getSZ(2);
  @$pb.TagNumber(3)
  set clientId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasClientId() => $_has(2);
  @$pb.TagNumber(3)
  void clearClientId() => $_clearField(3);

  /// Write-only: required for client_credentials; optional for public
  /// refresh_token clients.
  @$pb.TagNumber(4)
  $core.String get clientSecret => $_getSZ(3);
  @$pb.TagNumber(4)
  set clientSecret($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasClientSecret() => $_has(3);
  @$pb.TagNumber(4)
  void clearClientSecret() => $_clearField(4);

  /// Write-only: required for refresh_token grant.
  @$pb.TagNumber(5)
  $core.String get refreshToken => $_getSZ(4);
  @$pb.TagNumber(5)
  set refreshToken($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasRefreshToken() => $_has(4);
  @$pb.TagNumber(5)
  void clearRefreshToken() => $_clearField(5);

  @$pb.TagNumber(6)
  $pb.PbList<$core.String> get scopes => $_getList(5);

  /// Optional RFC 8707 resource indicator (canonical public HTTPS URL when set).
  @$pb.TagNumber(7)
  $core.String get resource => $_getSZ(6);
  @$pb.TagNumber(7)
  set resource($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasResource() => $_has(6);
  @$pb.TagNumber(7)
  void clearResource() => $_clearField(7);
}

/// Read-only, non-sensitive summary of a server's OAuth client configuration.
/// Never carries client_secret, refresh_token, or access tokens.
class McpOAuthConfigSummary extends $pb.GeneratedMessage {
  factory McpOAuthConfigSummary({
    $core.bool? configured,
    McpOAuthGrantType? grantType,
    $core.String? tokenUrl,
    $core.String? clientId,
    $core.Iterable<$core.String>? scopes,
    $core.String? resource,
  }) {
    final result = McpOAuthConfigSummary._();
    if (configured != null) result.configured = configured;
    if (grantType != null) result.grantType = grantType;
    if (tokenUrl != null) result.tokenUrl = tokenUrl;
    if (clientId != null) result.clientId = clientId;
    if (scopes != null) result.scopes.addAll(scopes);
    if (resource != null) result.resource = resource;
    return result;
  }

  McpOAuthConfigSummary._();

  factory McpOAuthConfigSummary.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpOAuthConfigSummary()..mergeFromBuffer(data, registry);
  factory McpOAuthConfigSummary.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpOAuthConfigSummary()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'McpOAuthConfigSummary',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: McpOAuthConfigSummary.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'configured')
    ..aE<McpOAuthGrantType>(2, _omitFieldNames ? '' : 'grantType',
        enumValues: McpOAuthGrantType.values)
    ..aOS(3, _omitFieldNames ? '' : 'tokenUrl')
    ..aOS(4, _omitFieldNames ? '' : 'clientId')
    ..pPS(5, _omitFieldNames ? '' : 'scopes')
    ..aOS(6, _omitFieldNames ? '' : 'resource')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpOAuthConfigSummary clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpOAuthConfigSummary copyWith(
          void Function(McpOAuthConfigSummary) updates) =>
      super.copyWith((message) => updates(message as McpOAuthConfigSummary))
          as McpOAuthConfigSummary;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use McpOAuthConfigSummary() / McpOAuthConfigSummary.new instead')
  static McpOAuthConfigSummary create() => McpOAuthConfigSummary._();
  static $pb.GeneratedMessage $_createMessage() => McpOAuthConfigSummary._();
  @$core.override
  McpOAuthConfigSummary createEmptyInstance() => McpOAuthConfigSummary._();
  @$core.pragma('dart2js:noInline')
  static McpOAuthConfigSummary getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<McpOAuthConfigSummary>(
          McpOAuthConfigSummary.$_createMessage);
  static McpOAuthConfigSummary? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get configured => $_getBF(0);
  @$pb.TagNumber(1)
  set configured($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasConfigured() => $_has(0);
  @$pb.TagNumber(1)
  void clearConfigured() => $_clearField(1);

  @$pb.TagNumber(2)
  McpOAuthGrantType get grantType => $_getN(1);
  @$pb.TagNumber(2)
  set grantType(McpOAuthGrantType value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasGrantType() => $_has(1);
  @$pb.TagNumber(2)
  void clearGrantType() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get tokenUrl => $_getSZ(2);
  @$pb.TagNumber(3)
  set tokenUrl($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTokenUrl() => $_has(2);
  @$pb.TagNumber(3)
  void clearTokenUrl() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get clientId => $_getSZ(3);
  @$pb.TagNumber(4)
  set clientId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasClientId() => $_has(3);
  @$pb.TagNumber(4)
  void clearClientId() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<$core.String> get scopes => $_getList(4);

  @$pb.TagNumber(6)
  $core.String get resource => $_getSZ(5);
  @$pb.TagNumber(6)
  set resource($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasResource() => $_has(5);
  @$pb.TagNumber(6)
  void clearResource() => $_clearField(6);
}

class McpToolDescriptor extends $pb.GeneratedMessage {
  factory McpToolDescriptor({
    $core.String? toolName,
    $2.ToolPolicy? policy,
    $1.Struct? schema,
    $core.bool? enabled,
    $core.bool? present,
  }) {
    final result = McpToolDescriptor._();
    if (toolName != null) result.toolName = toolName;
    if (policy != null) result.policy = policy;
    if (schema != null) result.schema = schema;
    if (enabled != null) result.enabled = enabled;
    if (present != null) result.present = present;
    return result;
  }

  McpToolDescriptor._();

  factory McpToolDescriptor.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpToolDescriptor()..mergeFromBuffer(data, registry);
  factory McpToolDescriptor.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpToolDescriptor()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'McpToolDescriptor',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: McpToolDescriptor.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'toolName')
    ..aE<$2.ToolPolicy>(2, _omitFieldNames ? '' : 'policy',
        enumValues: $2.ToolPolicy.values)
    ..aOM<$1.Struct>(3, _omitFieldNames ? '' : 'schema',
        subBuilder: $1.Struct.$_createMessage)
    ..aOB(4, _omitFieldNames ? '' : 'enabled')
    ..aOB(5, _omitFieldNames ? '' : 'present')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpToolDescriptor clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpToolDescriptor copyWith(void Function(McpToolDescriptor) updates) =>
      super.copyWith((message) => updates(message as McpToolDescriptor))
          as McpToolDescriptor;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use McpToolDescriptor() / McpToolDescriptor.new instead')
  static McpToolDescriptor create() => McpToolDescriptor._();
  static $pb.GeneratedMessage $_createMessage() => McpToolDescriptor._();
  @$core.override
  McpToolDescriptor createEmptyInstance() => McpToolDescriptor._();
  @$core.pragma('dart2js:noInline')
  static McpToolDescriptor getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<McpToolDescriptor>(
          McpToolDescriptor.$_createMessage);
  static McpToolDescriptor? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get toolName => $_getSZ(0);
  @$pb.TagNumber(1)
  set toolName($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasToolName() => $_has(0);
  @$pb.TagNumber(1)
  void clearToolName() => $_clearField(1);

  @$pb.TagNumber(2)
  $2.ToolPolicy get policy => $_getN(1);
  @$pb.TagNumber(2)
  set policy($2.ToolPolicy value) => $_setField(2, value);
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
  $core.bool get present => $_getBF(4);
  @$pb.TagNumber(5)
  set present($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasPresent() => $_has(4);
  @$pb.TagNumber(5)
  void clearPresent() => $_clearField(5);
}

class McpServerDescriptor extends $pb.GeneratedMessage {
  factory McpServerDescriptor({
    $core.String? serverId,
    $core.String? name,
    $core.String? transport,
    $core.String? url,
    McpServerTier? tier,
    $core.bool? enabled,
    McpServerLiveness? liveness,
    $core.String? statusMessage,
    $core.bool? sandboxConfined,
    $core.Iterable<McpToolDescriptor>? tools,
    $core.Iterable<$core.String>? customHeaderNames,
    McpOAuthConfigSummary? oauth,
    $core.bool? bearerTokenConfigured,
  }) {
    final result = McpServerDescriptor._();
    if (serverId != null) result.serverId = serverId;
    if (name != null) result.name = name;
    if (transport != null) result.transport = transport;
    if (url != null) result.url = url;
    if (tier != null) result.tier = tier;
    if (enabled != null) result.enabled = enabled;
    if (liveness != null) result.liveness = liveness;
    if (statusMessage != null) result.statusMessage = statusMessage;
    if (sandboxConfined != null) result.sandboxConfined = sandboxConfined;
    if (tools != null) result.tools.addAll(tools);
    if (customHeaderNames != null)
      result.customHeaderNames.addAll(customHeaderNames);
    if (oauth != null) result.oauth = oauth;
    if (bearerTokenConfigured != null)
      result.bearerTokenConfigured = bearerTokenConfigured;
    return result;
  }

  McpServerDescriptor._();

  factory McpServerDescriptor.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpServerDescriptor()..mergeFromBuffer(data, registry);
  factory McpServerDescriptor.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpServerDescriptor()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'McpServerDescriptor',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: McpServerDescriptor.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'serverId')
    ..aOS(2, _omitFieldNames ? '' : 'name')
    ..aOS(3, _omitFieldNames ? '' : 'transport')
    ..aOS(4, _omitFieldNames ? '' : 'url')
    ..aE<McpServerTier>(5, _omitFieldNames ? '' : 'tier',
        enumValues: McpServerTier.values)
    ..aOB(6, _omitFieldNames ? '' : 'enabled')
    ..aE<McpServerLiveness>(7, _omitFieldNames ? '' : 'liveness',
        enumValues: McpServerLiveness.values)
    ..aOS(8, _omitFieldNames ? '' : 'statusMessage')
    ..aOB(9, _omitFieldNames ? '' : 'sandboxConfined')
    ..pPM<McpToolDescriptor>(10, _omitFieldNames ? '' : 'tools',
        subBuilder: McpToolDescriptor.$_createMessage)
    ..pPS(11, _omitFieldNames ? '' : 'customHeaderNames')
    ..aOM<McpOAuthConfigSummary>(12, _omitFieldNames ? '' : 'oauth',
        subBuilder: McpOAuthConfigSummary.$_createMessage)
    ..aOB(13, _omitFieldNames ? '' : 'bearerTokenConfigured')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpServerDescriptor clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpServerDescriptor copyWith(void Function(McpServerDescriptor) updates) =>
      super.copyWith((message) => updates(message as McpServerDescriptor))
          as McpServerDescriptor;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use McpServerDescriptor() / McpServerDescriptor.new instead')
  static McpServerDescriptor create() => McpServerDescriptor._();
  static $pb.GeneratedMessage $_createMessage() => McpServerDescriptor._();
  @$core.override
  McpServerDescriptor createEmptyInstance() => McpServerDescriptor._();
  @$core.pragma('dart2js:noInline')
  static McpServerDescriptor getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<McpServerDescriptor>(
          McpServerDescriptor.$_createMessage);
  static McpServerDescriptor? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get serverId => $_getSZ(0);
  @$pb.TagNumber(1)
  set serverId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasServerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearServerId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get name => $_getSZ(1);
  @$pb.TagNumber(2)
  set name($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasName() => $_has(1);
  @$pb.TagNumber(2)
  void clearName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get transport => $_getSZ(2);
  @$pb.TagNumber(3)
  set transport($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTransport() => $_has(2);
  @$pb.TagNumber(3)
  void clearTransport() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get url => $_getSZ(3);
  @$pb.TagNumber(4)
  set url($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasUrl() => $_has(3);
  @$pb.TagNumber(4)
  void clearUrl() => $_clearField(4);

  @$pb.TagNumber(5)
  McpServerTier get tier => $_getN(4);
  @$pb.TagNumber(5)
  set tier(McpServerTier value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasTier() => $_has(4);
  @$pb.TagNumber(5)
  void clearTier() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get enabled => $_getBF(5);
  @$pb.TagNumber(6)
  set enabled($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasEnabled() => $_has(5);
  @$pb.TagNumber(6)
  void clearEnabled() => $_clearField(6);

  @$pb.TagNumber(7)
  McpServerLiveness get liveness => $_getN(6);
  @$pb.TagNumber(7)
  set liveness(McpServerLiveness value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasLiveness() => $_has(6);
  @$pb.TagNumber(7)
  void clearLiveness() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get statusMessage => $_getSZ(7);
  @$pb.TagNumber(8)
  set statusMessage($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasStatusMessage() => $_has(7);
  @$pb.TagNumber(8)
  void clearStatusMessage() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.bool get sandboxConfined => $_getBF(8);
  @$pb.TagNumber(9)
  set sandboxConfined($core.bool value) => $_setBool(8, value);
  @$pb.TagNumber(9)
  $core.bool hasSandboxConfined() => $_has(8);
  @$pb.TagNumber(9)
  void clearSandboxConfined() => $_clearField(9);

  @$pb.TagNumber(10)
  $pb.PbList<McpToolDescriptor> get tools => $_getList(9);

  /// Sorted names (never values) of configured write-only custom HTTP headers.
  @$pb.TagNumber(11)
  $pb.PbList<$core.String> get customHeaderNames => $_getList(10);

  /// Non-sensitive summary of configured OAuth client authentication, if any.
  @$pb.TagNumber(12)
  McpOAuthConfigSummary get oauth => $_getN(11);
  @$pb.TagNumber(12)
  set oauth(McpOAuthConfigSummary value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasOauth() => $_has(11);
  @$pb.TagNumber(12)
  void clearOauth() => $_clearField(12);
  @$pb.TagNumber(12)
  McpOAuthConfigSummary ensureOauth() => $_ensure(11);

  /// True when a static bearer token is configured for this server.
  @$pb.TagNumber(13)
  $core.bool get bearerTokenConfigured => $_getBF(12);
  @$pb.TagNumber(13)
  set bearerTokenConfigured($core.bool value) => $_setBool(12, value);
  @$pb.TagNumber(13)
  $core.bool hasBearerTokenConfigured() => $_has(12);
  @$pb.TagNumber(13)
  void clearBearerTokenConfigured() => $_clearField(13);
}

class UnsupportedMcpServer extends $pb.GeneratedMessage {
  factory UnsupportedMcpServer({
    $core.String? name,
    $core.String? reason,
  }) {
    final result = UnsupportedMcpServer._();
    if (name != null) result.name = name;
    if (reason != null) result.reason = reason;
    return result;
  }

  UnsupportedMcpServer._();

  factory UnsupportedMcpServer.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UnsupportedMcpServer()..mergeFromBuffer(data, registry);
  factory UnsupportedMcpServer.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UnsupportedMcpServer()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UnsupportedMcpServer',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: UnsupportedMcpServer.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'name')
    ..aOS(2, _omitFieldNames ? '' : 'reason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UnsupportedMcpServer clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UnsupportedMcpServer copyWith(void Function(UnsupportedMcpServer) updates) =>
      super.copyWith((message) => updates(message as UnsupportedMcpServer))
          as UnsupportedMcpServer;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UnsupportedMcpServer() / UnsupportedMcpServer.new instead')
  static UnsupportedMcpServer create() => UnsupportedMcpServer._();
  static $pb.GeneratedMessage $_createMessage() => UnsupportedMcpServer._();
  @$core.override
  UnsupportedMcpServer createEmptyInstance() => UnsupportedMcpServer._();
  @$core.pragma('dart2js:noInline')
  static UnsupportedMcpServer getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UnsupportedMcpServer>(
          UnsupportedMcpServer.$_createMessage);
  static UnsupportedMcpServer? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get name => $_getSZ(0);
  @$pb.TagNumber(1)
  set name($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasName() => $_has(0);
  @$pb.TagNumber(1)
  void clearName() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get reason => $_getSZ(1);
  @$pb.TagNumber(2)
  set reason($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasReason() => $_has(1);
  @$pb.TagNumber(2)
  void clearReason() => $_clearField(2);
}

class ListMcpServersRequest extends $pb.GeneratedMessage {
  factory ListMcpServersRequest() => ListMcpServersRequest._();

  ListMcpServersRequest._();

  factory ListMcpServersRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMcpServersRequest()..mergeFromBuffer(data, registry);
  factory ListMcpServersRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMcpServersRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListMcpServersRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListMcpServersRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMcpServersRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMcpServersRequest copyWith(
          void Function(ListMcpServersRequest) updates) =>
      super.copyWith((message) => updates(message as ListMcpServersRequest))
          as ListMcpServersRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListMcpServersRequest() / ListMcpServersRequest.new instead')
  static ListMcpServersRequest create() => ListMcpServersRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListMcpServersRequest._();
  @$core.override
  ListMcpServersRequest createEmptyInstance() => ListMcpServersRequest._();
  @$core.pragma('dart2js:noInline')
  static ListMcpServersRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListMcpServersRequest>(
          ListMcpServersRequest.$_createMessage);
  static ListMcpServersRequest? _defaultInstance;
}

class ListMcpServersResponse extends $pb.GeneratedMessage {
  factory ListMcpServersResponse({
    $core.Iterable<McpServerDescriptor>? servers,
    $core.Iterable<UnsupportedMcpServer>? unsupported,
    $core.bool? registryDegraded,
    $core.String? registryDegradationReason,
  }) {
    final result = ListMcpServersResponse._();
    if (servers != null) result.servers.addAll(servers);
    if (unsupported != null) result.unsupported.addAll(unsupported);
    if (registryDegraded != null) result.registryDegraded = registryDegraded;
    if (registryDegradationReason != null)
      result.registryDegradationReason = registryDegradationReason;
    return result;
  }

  ListMcpServersResponse._();

  factory ListMcpServersResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMcpServersResponse()..mergeFromBuffer(data, registry);
  factory ListMcpServersResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMcpServersResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListMcpServersResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListMcpServersResponse.$_createMessage)
    ..pPM<McpServerDescriptor>(1, _omitFieldNames ? '' : 'servers',
        subBuilder: McpServerDescriptor.$_createMessage)
    ..pPM<UnsupportedMcpServer>(2, _omitFieldNames ? '' : 'unsupported',
        subBuilder: UnsupportedMcpServer.$_createMessage)
    ..aOB(3, _omitFieldNames ? '' : 'registryDegraded')
    ..aOS(4, _omitFieldNames ? '' : 'registryDegradationReason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMcpServersResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMcpServersResponse copyWith(
          void Function(ListMcpServersResponse) updates) =>
      super.copyWith((message) => updates(message as ListMcpServersResponse))
          as ListMcpServersResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListMcpServersResponse() / ListMcpServersResponse.new instead')
  static ListMcpServersResponse create() => ListMcpServersResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListMcpServersResponse._();
  @$core.override
  ListMcpServersResponse createEmptyInstance() => ListMcpServersResponse._();
  @$core.pragma('dart2js:noInline')
  static ListMcpServersResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListMcpServersResponse>(
          ListMcpServersResponse.$_createMessage);
  static ListMcpServersResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<McpServerDescriptor> get servers => $_getList(0);

  @$pb.TagNumber(2)
  $pb.PbList<UnsupportedMcpServer> get unsupported => $_getList(1);

  /// True when the registry could not safely return complete, healthy
  /// state — more servers, more import issues, or a larger aggregate
  /// tool-byte total than the registry's own operating bounds allow (see
  /// repository.MaxMCPRegistryServers/MaxMCPRegistryToolBytes) — and
  /// returned a safe, bounded, degraded view instead: every server
  /// descriptor this response does return has its own `tools` left empty,
  /// regardless of which of those three bounds was the one exceeded. When
  /// the server *count* itself is over repository.MaxMCPRegistryServers,
  /// `servers` is additionally truncated to exactly that many
  /// descriptors, in name order, rather than every server being listed
  /// (an operator still retains enough identity — id, name, endpoint — to
  /// find and delete whichever one is responsible, from among that
  /// bounded set); for the other two over-cap reasons (too many import
  /// issues, or too large an aggregate tool-byte total), every server
  /// descriptor is listed, just with `tools` empty as above. This is an
  /// explicit, structured signal, never a synthetic entry appended to
  /// `unsupported` (which continues to describe only ordinary per-entry
  /// import refusals).
  @$pb.TagNumber(3)
  $core.bool get registryDegraded => $_getBF(2);
  @$pb.TagNumber(3)
  set registryDegraded($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRegistryDegraded() => $_has(2);
  @$pb.TagNumber(3)
  void clearRegistryDegraded() => $_clearField(3);

  /// Set only when registry_degraded is true: a fixed, non-sensitive
  /// explanation of which bound was exceeded.
  @$pb.TagNumber(4)
  $core.String get registryDegradationReason => $_getSZ(3);
  @$pb.TagNumber(4)
  set registryDegradationReason($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRegistryDegradationReason() => $_has(3);
  @$pb.TagNumber(4)
  void clearRegistryDegradationReason() => $_clearField(4);
}

class SetMcpServerEnabledRequest extends $pb.GeneratedMessage {
  factory SetMcpServerEnabledRequest({
    $core.String? serverId,
    $core.bool? enabled,
  }) {
    final result = SetMcpServerEnabledRequest._();
    if (serverId != null) result.serverId = serverId;
    if (enabled != null) result.enabled = enabled;
    return result;
  }

  SetMcpServerEnabledRequest._();

  factory SetMcpServerEnabledRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetMcpServerEnabledRequest()..mergeFromBuffer(data, registry);
  factory SetMcpServerEnabledRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetMcpServerEnabledRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetMcpServerEnabledRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetMcpServerEnabledRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'serverId')
    ..aOB(2, _omitFieldNames ? '' : 'enabled')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetMcpServerEnabledRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetMcpServerEnabledRequest copyWith(
          void Function(SetMcpServerEnabledRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SetMcpServerEnabledRequest))
          as SetMcpServerEnabledRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetMcpServerEnabledRequest() / SetMcpServerEnabledRequest.new instead')
  static SetMcpServerEnabledRequest create() => SetMcpServerEnabledRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SetMcpServerEnabledRequest._();
  @$core.override
  SetMcpServerEnabledRequest createEmptyInstance() =>
      SetMcpServerEnabledRequest._();
  @$core.pragma('dart2js:noInline')
  static SetMcpServerEnabledRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetMcpServerEnabledRequest>(
          SetMcpServerEnabledRequest.$_createMessage);
  static SetMcpServerEnabledRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get serverId => $_getSZ(0);
  @$pb.TagNumber(1)
  set serverId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasServerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearServerId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get enabled => $_getBF(1);
  @$pb.TagNumber(2)
  set enabled($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEnabled() => $_has(1);
  @$pb.TagNumber(2)
  void clearEnabled() => $_clearField(2);
}

class UpdateMcpToolPolicyRequest extends $pb.GeneratedMessage {
  factory UpdateMcpToolPolicyRequest({
    $core.String? serverId,
    $core.String? toolName,
    $2.ToolPolicy? policy,
  }) {
    final result = UpdateMcpToolPolicyRequest._();
    if (serverId != null) result.serverId = serverId;
    if (toolName != null) result.toolName = toolName;
    if (policy != null) result.policy = policy;
    return result;
  }

  UpdateMcpToolPolicyRequest._();

  factory UpdateMcpToolPolicyRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateMcpToolPolicyRequest()..mergeFromBuffer(data, registry);
  factory UpdateMcpToolPolicyRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateMcpToolPolicyRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UpdateMcpToolPolicyRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: UpdateMcpToolPolicyRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'serverId')
    ..aOS(2, _omitFieldNames ? '' : 'toolName')
    ..aE<$2.ToolPolicy>(3, _omitFieldNames ? '' : 'policy',
        enumValues: $2.ToolPolicy.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateMcpToolPolicyRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateMcpToolPolicyRequest copyWith(
          void Function(UpdateMcpToolPolicyRequest) updates) =>
      super.copyWith(
              (message) => updates(message as UpdateMcpToolPolicyRequest))
          as UpdateMcpToolPolicyRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UpdateMcpToolPolicyRequest() / UpdateMcpToolPolicyRequest.new instead')
  static UpdateMcpToolPolicyRequest create() => UpdateMcpToolPolicyRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      UpdateMcpToolPolicyRequest._();
  @$core.override
  UpdateMcpToolPolicyRequest createEmptyInstance() =>
      UpdateMcpToolPolicyRequest._();
  @$core.pragma('dart2js:noInline')
  static UpdateMcpToolPolicyRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UpdateMcpToolPolicyRequest>(
          UpdateMcpToolPolicyRequest.$_createMessage);
  static UpdateMcpToolPolicyRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get serverId => $_getSZ(0);
  @$pb.TagNumber(1)
  set serverId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasServerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearServerId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get toolName => $_getSZ(1);
  @$pb.TagNumber(2)
  set toolName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasToolName() => $_has(1);
  @$pb.TagNumber(2)
  void clearToolName() => $_clearField(2);

  @$pb.TagNumber(3)
  $2.ToolPolicy get policy => $_getN(2);
  @$pb.TagNumber(3)
  set policy($2.ToolPolicy value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasPolicy() => $_has(2);
  @$pb.TagNumber(3)
  void clearPolicy() => $_clearField(3);
}

class UpdateToolPolicyByNameRequest extends $pb.GeneratedMessage {
  factory UpdateToolPolicyByNameRequest({
    $core.String? serverName,
    $core.String? toolName,
    $2.ToolPolicy? policy,
  }) {
    final result = UpdateToolPolicyByNameRequest._();
    if (serverName != null) result.serverName = serverName;
    if (toolName != null) result.toolName = toolName;
    if (policy != null) result.policy = policy;
    return result;
  }

  UpdateToolPolicyByNameRequest._();

  factory UpdateToolPolicyByNameRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateToolPolicyByNameRequest()..mergeFromBuffer(data, registry);
  factory UpdateToolPolicyByNameRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateToolPolicyByNameRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UpdateToolPolicyByNameRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: UpdateToolPolicyByNameRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'serverName')
    ..aOS(2, _omitFieldNames ? '' : 'toolName')
    ..aE<$2.ToolPolicy>(3, _omitFieldNames ? '' : 'policy',
        enumValues: $2.ToolPolicy.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateToolPolicyByNameRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateToolPolicyByNameRequest copyWith(
          void Function(UpdateToolPolicyByNameRequest) updates) =>
      super.copyWith(
              (message) => updates(message as UpdateToolPolicyByNameRequest))
          as UpdateToolPolicyByNameRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UpdateToolPolicyByNameRequest() / UpdateToolPolicyByNameRequest.new instead')
  static UpdateToolPolicyByNameRequest create() =>
      UpdateToolPolicyByNameRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      UpdateToolPolicyByNameRequest._();
  @$core.override
  UpdateToolPolicyByNameRequest createEmptyInstance() =>
      UpdateToolPolicyByNameRequest._();
  @$core.pragma('dart2js:noInline')
  static UpdateToolPolicyByNameRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UpdateToolPolicyByNameRequest>(
          UpdateToolPolicyByNameRequest.$_createMessage);
  static UpdateToolPolicyByNameRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get serverName => $_getSZ(0);
  @$pb.TagNumber(1)
  set serverName($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasServerName() => $_has(0);
  @$pb.TagNumber(1)
  void clearServerName() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get toolName => $_getSZ(1);
  @$pb.TagNumber(2)
  set toolName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasToolName() => $_has(1);
  @$pb.TagNumber(2)
  void clearToolName() => $_clearField(2);

  @$pb.TagNumber(3)
  $2.ToolPolicy get policy => $_getN(2);
  @$pb.TagNumber(3)
  set policy($2.ToolPolicy value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasPolicy() => $_has(2);
  @$pb.TagNumber(3)
  void clearPolicy() => $_clearField(3);
}

class ListPseudoServerToolsRequest extends $pb.GeneratedMessage {
  factory ListPseudoServerToolsRequest({
    $core.String? serverName,
  }) {
    final result = ListPseudoServerToolsRequest._();
    if (serverName != null) result.serverName = serverName;
    return result;
  }

  ListPseudoServerToolsRequest._();

  factory ListPseudoServerToolsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListPseudoServerToolsRequest()..mergeFromBuffer(data, registry);
  factory ListPseudoServerToolsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListPseudoServerToolsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListPseudoServerToolsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListPseudoServerToolsRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'serverName')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListPseudoServerToolsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListPseudoServerToolsRequest copyWith(
          void Function(ListPseudoServerToolsRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListPseudoServerToolsRequest))
          as ListPseudoServerToolsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListPseudoServerToolsRequest() / ListPseudoServerToolsRequest.new instead')
  static ListPseudoServerToolsRequest create() =>
      ListPseudoServerToolsRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListPseudoServerToolsRequest._();
  @$core.override
  ListPseudoServerToolsRequest createEmptyInstance() =>
      ListPseudoServerToolsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListPseudoServerToolsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListPseudoServerToolsRequest>(
          ListPseudoServerToolsRequest.$_createMessage);
  static ListPseudoServerToolsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get serverName => $_getSZ(0);
  @$pb.TagNumber(1)
  set serverName($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasServerName() => $_has(0);
  @$pb.TagNumber(1)
  void clearServerName() => $_clearField(1);
}

class ListPseudoServerToolsResponse extends $pb.GeneratedMessage {
  factory ListPseudoServerToolsResponse({
    $core.Iterable<McpToolDescriptor>? tools,
  }) {
    final result = ListPseudoServerToolsResponse._();
    if (tools != null) result.tools.addAll(tools);
    return result;
  }

  ListPseudoServerToolsResponse._();

  factory ListPseudoServerToolsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListPseudoServerToolsResponse()..mergeFromBuffer(data, registry);
  factory ListPseudoServerToolsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListPseudoServerToolsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListPseudoServerToolsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListPseudoServerToolsResponse.$_createMessage)
    ..pPM<McpToolDescriptor>(1, _omitFieldNames ? '' : 'tools',
        subBuilder: McpToolDescriptor.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListPseudoServerToolsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListPseudoServerToolsResponse copyWith(
          void Function(ListPseudoServerToolsResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListPseudoServerToolsResponse))
          as ListPseudoServerToolsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListPseudoServerToolsResponse() / ListPseudoServerToolsResponse.new instead')
  static ListPseudoServerToolsResponse create() =>
      ListPseudoServerToolsResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListPseudoServerToolsResponse._();
  @$core.override
  ListPseudoServerToolsResponse createEmptyInstance() =>
      ListPseudoServerToolsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListPseudoServerToolsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListPseudoServerToolsResponse>(
          ListPseudoServerToolsResponse.$_createMessage);
  static ListPseudoServerToolsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<McpToolDescriptor> get tools => $_getList(0);
}

class DeleteMcpServerRequest extends $pb.GeneratedMessage {
  factory DeleteMcpServerRequest({
    $core.String? serverId,
  }) {
    final result = DeleteMcpServerRequest._();
    if (serverId != null) result.serverId = serverId;
    return result;
  }

  DeleteMcpServerRequest._();

  factory DeleteMcpServerRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteMcpServerRequest()..mergeFromBuffer(data, registry);
  factory DeleteMcpServerRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteMcpServerRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteMcpServerRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteMcpServerRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'serverId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteMcpServerRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteMcpServerRequest copyWith(
          void Function(DeleteMcpServerRequest) updates) =>
      super.copyWith((message) => updates(message as DeleteMcpServerRequest))
          as DeleteMcpServerRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteMcpServerRequest() / DeleteMcpServerRequest.new instead')
  static DeleteMcpServerRequest create() => DeleteMcpServerRequest._();
  static $pb.GeneratedMessage $_createMessage() => DeleteMcpServerRequest._();
  @$core.override
  DeleteMcpServerRequest createEmptyInstance() => DeleteMcpServerRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteMcpServerRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteMcpServerRequest>(
          DeleteMcpServerRequest.$_createMessage);
  static DeleteMcpServerRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get serverId => $_getSZ(0);
  @$pb.TagNumber(1)
  set serverId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasServerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearServerId() => $_clearField(1);
}

class DeleteMcpServerResponse extends $pb.GeneratedMessage {
  factory DeleteMcpServerResponse() => DeleteMcpServerResponse._();

  DeleteMcpServerResponse._();

  factory DeleteMcpServerResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteMcpServerResponse()..mergeFromBuffer(data, registry);
  factory DeleteMcpServerResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteMcpServerResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteMcpServerResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteMcpServerResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteMcpServerResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteMcpServerResponse copyWith(
          void Function(DeleteMcpServerResponse) updates) =>
      super.copyWith((message) => updates(message as DeleteMcpServerResponse))
          as DeleteMcpServerResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteMcpServerResponse() / DeleteMcpServerResponse.new instead')
  static DeleteMcpServerResponse create() => DeleteMcpServerResponse._();
  static $pb.GeneratedMessage $_createMessage() => DeleteMcpServerResponse._();
  @$core.override
  DeleteMcpServerResponse createEmptyInstance() => DeleteMcpServerResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteMcpServerResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteMcpServerResponse>(
          DeleteMcpServerResponse.$_createMessage);
  static DeleteMcpServerResponse? _defaultInstance;
}

class RegisterMcpServerRequest extends $pb.GeneratedMessage {
  factory RegisterMcpServerRequest({
    $core.String? name,
    $core.String? url,
    $core.String? bearerToken,
    McpServerTier? tier,
    $core.Iterable<$core.MapEntry<$core.String, $core.String>>? customHeaders,
    McpOAuthConfigInput? oauth,
  }) {
    final result = RegisterMcpServerRequest._();
    if (name != null) result.name = name;
    if (url != null) result.url = url;
    if (bearerToken != null) result.bearerToken = bearerToken;
    if (tier != null) result.tier = tier;
    if (customHeaders != null) result.customHeaders.addEntries(customHeaders);
    if (oauth != null) result.oauth = oauth;
    return result;
  }

  RegisterMcpServerRequest._();

  factory RegisterMcpServerRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RegisterMcpServerRequest()..mergeFromBuffer(data, registry);
  factory RegisterMcpServerRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RegisterMcpServerRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RegisterMcpServerRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RegisterMcpServerRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'name')
    ..aOS(2, _omitFieldNames ? '' : 'url')
    ..aOS(3, _omitFieldNames ? '' : 'bearerToken')
    ..aE<McpServerTier>(4, _omitFieldNames ? '' : 'tier',
        enumValues: McpServerTier.values)
    ..m<$core.String, $core.String>(5, _omitFieldNames ? '' : 'customHeaders',
        entryClassName: 'RegisterMcpServerRequest.CustomHeadersEntry',
        keyFieldType: $pb.PbFieldType.OS,
        valueFieldType: $pb.PbFieldType.OS,
        packageName: const $pb.PackageName('turing.v1'))
    ..aOM<McpOAuthConfigInput>(6, _omitFieldNames ? '' : 'oauth',
        subBuilder: McpOAuthConfigInput.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RegisterMcpServerRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RegisterMcpServerRequest copyWith(
          void Function(RegisterMcpServerRequest) updates) =>
      super.copyWith((message) => updates(message as RegisterMcpServerRequest))
          as RegisterMcpServerRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RegisterMcpServerRequest() / RegisterMcpServerRequest.new instead')
  static RegisterMcpServerRequest create() => RegisterMcpServerRequest._();
  static $pb.GeneratedMessage $_createMessage() => RegisterMcpServerRequest._();
  @$core.override
  RegisterMcpServerRequest createEmptyInstance() =>
      RegisterMcpServerRequest._();
  @$core.pragma('dart2js:noInline')
  static RegisterMcpServerRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RegisterMcpServerRequest>(
          RegisterMcpServerRequest.$_createMessage);
  static RegisterMcpServerRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get name => $_getSZ(0);
  @$pb.TagNumber(1)
  set name($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasName() => $_has(0);
  @$pb.TagNumber(1)
  void clearName() => $_clearField(1);

  /// Absolute HTTP(S) endpoint. The tier is always derived from the hardened
  /// URL exactly as mcp.json import derives it; `tier` below is only a caller
  /// assertion that must agree with that derivation.
  @$pb.TagNumber(2)
  $core.String get url => $_getSZ(1);
  @$pb.TagNumber(2)
  set url($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasUrl() => $_has(1);
  @$pb.TagNumber(2)
  void clearUrl() => $_clearField(2);

  /// Optional bearer token. Write-only: sealed at rest, never echoed by any
  /// response, and absent from McpServerDescriptor by construction.
  @$pb.TagNumber(3)
  $core.String get bearerToken => $_getSZ(2);
  @$pb.TagNumber(3)
  set bearerToken($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasBearerToken() => $_has(2);
  @$pb.TagNumber(3)
  void clearBearerToken() => $_clearField(3);

  /// Optional caller-declared tier. MCP_SERVER_TIER_UNSPECIFIED accepts the
  /// tier derived from `url`; any other value must match that derivation or the
  /// request is refused. MCP_SERVER_TIER_BUNDLED is never accepted.
  @$pb.TagNumber(4)
  McpServerTier get tier => $_getN(3);
  @$pb.TagNumber(4)
  set tier(McpServerTier value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasTier() => $_has(3);
  @$pb.TagNumber(4)
  void clearTier() => $_clearField(4);

  /// Optional write-only custom HTTP headers (e.g. API key headers). Values are
  /// sealed at rest and never echoed; only header names appear on
  /// McpServerDescriptor.custom_header_names.
  @$pb.TagNumber(5)
  $pb.PbMap<$core.String, $core.String> get customHeaders => $_getMap(4);

  /// Optional write-only OAuth 2.0/2.1 client configuration (remote_url tier
  /// only; mutually exclusive with bearer_token).
  @$pb.TagNumber(6)
  McpOAuthConfigInput get oauth => $_getN(5);
  @$pb.TagNumber(6)
  set oauth(McpOAuthConfigInput value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasOauth() => $_has(5);
  @$pb.TagNumber(6)
  void clearOauth() => $_clearField(6);
  @$pb.TagNumber(6)
  McpOAuthConfigInput ensureOauth() => $_ensure(5);
}

class SetMcpServerCustomHeadersRequest extends $pb.GeneratedMessage {
  factory SetMcpServerCustomHeadersRequest({
    $core.String? serverId,
    $core.Iterable<$core.MapEntry<$core.String, $core.String>>? customHeaders,
  }) {
    final result = SetMcpServerCustomHeadersRequest._();
    if (serverId != null) result.serverId = serverId;
    if (customHeaders != null) result.customHeaders.addEntries(customHeaders);
    return result;
  }

  SetMcpServerCustomHeadersRequest._();

  factory SetMcpServerCustomHeadersRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetMcpServerCustomHeadersRequest()..mergeFromBuffer(data, registry);
  factory SetMcpServerCustomHeadersRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetMcpServerCustomHeadersRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetMcpServerCustomHeadersRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetMcpServerCustomHeadersRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'serverId')
    ..m<$core.String, $core.String>(2, _omitFieldNames ? '' : 'customHeaders',
        entryClassName: 'SetMcpServerCustomHeadersRequest.CustomHeadersEntry',
        keyFieldType: $pb.PbFieldType.OS,
        valueFieldType: $pb.PbFieldType.OS,
        packageName: const $pb.PackageName('turing.v1'))
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetMcpServerCustomHeadersRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetMcpServerCustomHeadersRequest copyWith(
          void Function(SetMcpServerCustomHeadersRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SetMcpServerCustomHeadersRequest))
          as SetMcpServerCustomHeadersRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetMcpServerCustomHeadersRequest() / SetMcpServerCustomHeadersRequest.new instead')
  static SetMcpServerCustomHeadersRequest create() =>
      SetMcpServerCustomHeadersRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SetMcpServerCustomHeadersRequest._();
  @$core.override
  SetMcpServerCustomHeadersRequest createEmptyInstance() =>
      SetMcpServerCustomHeadersRequest._();
  @$core.pragma('dart2js:noInline')
  static SetMcpServerCustomHeadersRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetMcpServerCustomHeadersRequest>(
          SetMcpServerCustomHeadersRequest.$_createMessage);
  static SetMcpServerCustomHeadersRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get serverId => $_getSZ(0);
  @$pb.TagNumber(1)
  set serverId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasServerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearServerId() => $_clearField(1);

  /// Replaces all stored custom headers for this server. Empty map clears them.
  /// Write-only: sealed at rest, never echoed.
  @$pb.TagNumber(2)
  $pb.PbMap<$core.String, $core.String> get customHeaders => $_getMap(1);
}

class SetMcpServerOAuthConfigRequest extends $pb.GeneratedMessage {
  factory SetMcpServerOAuthConfigRequest({
    $core.String? serverId,
    McpOAuthConfigInput? oauth,
    $core.bool? clear_3,
  }) {
    final result = SetMcpServerOAuthConfigRequest._();
    if (serverId != null) result.serverId = serverId;
    if (oauth != null) result.oauth = oauth;
    if (clear_3 != null) result.clear_3 = clear_3;
    return result;
  }

  SetMcpServerOAuthConfigRequest._();

  factory SetMcpServerOAuthConfigRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetMcpServerOAuthConfigRequest()..mergeFromBuffer(data, registry);
  factory SetMcpServerOAuthConfigRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetMcpServerOAuthConfigRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetMcpServerOAuthConfigRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetMcpServerOAuthConfigRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'serverId')
    ..aOM<McpOAuthConfigInput>(2, _omitFieldNames ? '' : 'oauth',
        subBuilder: McpOAuthConfigInput.$_createMessage)
    ..aOB(3, _omitFieldNames ? '' : 'clear')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetMcpServerOAuthConfigRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetMcpServerOAuthConfigRequest copyWith(
          void Function(SetMcpServerOAuthConfigRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SetMcpServerOAuthConfigRequest))
          as SetMcpServerOAuthConfigRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetMcpServerOAuthConfigRequest() / SetMcpServerOAuthConfigRequest.new instead')
  static SetMcpServerOAuthConfigRequest create() =>
      SetMcpServerOAuthConfigRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SetMcpServerOAuthConfigRequest._();
  @$core.override
  SetMcpServerOAuthConfigRequest createEmptyInstance() =>
      SetMcpServerOAuthConfigRequest._();
  @$core.pragma('dart2js:noInline')
  static SetMcpServerOAuthConfigRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetMcpServerOAuthConfigRequest>(
          SetMcpServerOAuthConfigRequest.$_createMessage);
  static SetMcpServerOAuthConfigRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get serverId => $_getSZ(0);
  @$pb.TagNumber(1)
  set serverId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasServerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearServerId() => $_clearField(1);

  /// Replaces the stored OAuth client configuration. Set `clear = true` (or
  /// omit `oauth`) to remove stored OAuth credentials.
  @$pb.TagNumber(2)
  McpOAuthConfigInput get oauth => $_getN(1);
  @$pb.TagNumber(2)
  set oauth(McpOAuthConfigInput value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasOauth() => $_has(1);
  @$pb.TagNumber(2)
  void clearOauth() => $_clearField(2);
  @$pb.TagNumber(2)
  McpOAuthConfigInput ensureOauth() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.bool get clear_3 => $_getBF(2);
  @$pb.TagNumber(3)
  set clear_3($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasClear_3() => $_has(2);
  @$pb.TagNumber(3)
  void clearClear_3() => $_clearField(3);
}

class ReimportMcpJsonRequest extends $pb.GeneratedMessage {
  factory ReimportMcpJsonRequest() => ReimportMcpJsonRequest._();

  ReimportMcpJsonRequest._();

  factory ReimportMcpJsonRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ReimportMcpJsonRequest()..mergeFromBuffer(data, registry);
  factory ReimportMcpJsonRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ReimportMcpJsonRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ReimportMcpJsonRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ReimportMcpJsonRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReimportMcpJsonRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReimportMcpJsonRequest copyWith(
          void Function(ReimportMcpJsonRequest) updates) =>
      super.copyWith((message) => updates(message as ReimportMcpJsonRequest))
          as ReimportMcpJsonRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ReimportMcpJsonRequest() / ReimportMcpJsonRequest.new instead')
  static ReimportMcpJsonRequest create() => ReimportMcpJsonRequest._();
  static $pb.GeneratedMessage $_createMessage() => ReimportMcpJsonRequest._();
  @$core.override
  ReimportMcpJsonRequest createEmptyInstance() => ReimportMcpJsonRequest._();
  @$core.pragma('dart2js:noInline')
  static ReimportMcpJsonRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ReimportMcpJsonRequest>(
          ReimportMcpJsonRequest.$_createMessage);
  static ReimportMcpJsonRequest? _defaultInstance;
}

class ReimportMcpJsonResponse extends $pb.GeneratedMessage {
  factory ReimportMcpJsonResponse({
    $core.Iterable<$core.String>? imported,
    $core.Iterable<UnsupportedMcpServer>? unsupported,
    $core.Iterable<$core.String>? skipped,
  }) {
    final result = ReimportMcpJsonResponse._();
    if (imported != null) result.imported.addAll(imported);
    if (unsupported != null) result.unsupported.addAll(unsupported);
    if (skipped != null) result.skipped.addAll(skipped);
    return result;
  }

  ReimportMcpJsonResponse._();

  factory ReimportMcpJsonResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ReimportMcpJsonResponse()..mergeFromBuffer(data, registry);
  factory ReimportMcpJsonResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ReimportMcpJsonResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ReimportMcpJsonResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ReimportMcpJsonResponse.$_createMessage)
    ..pPS(1, _omitFieldNames ? '' : 'imported')
    ..pPM<UnsupportedMcpServer>(2, _omitFieldNames ? '' : 'unsupported',
        subBuilder: UnsupportedMcpServer.$_createMessage)
    ..pPS(3, _omitFieldNames ? '' : 'skipped')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReimportMcpJsonResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReimportMcpJsonResponse copyWith(
          void Function(ReimportMcpJsonResponse) updates) =>
      super.copyWith((message) => updates(message as ReimportMcpJsonResponse))
          as ReimportMcpJsonResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ReimportMcpJsonResponse() / ReimportMcpJsonResponse.new instead')
  static ReimportMcpJsonResponse create() => ReimportMcpJsonResponse._();
  static $pb.GeneratedMessage $_createMessage() => ReimportMcpJsonResponse._();
  @$core.override
  ReimportMcpJsonResponse createEmptyInstance() => ReimportMcpJsonResponse._();
  @$core.pragma('dart2js:noInline')
  static ReimportMcpJsonResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ReimportMcpJsonResponse>(
          ReimportMcpJsonResponse.$_createMessage);
  static ReimportMcpJsonResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$core.String> get imported => $_getList(0);

  /// Entries the registry refused to import, with a redacted reason.
  @$pb.TagNumber(2)
  $pb.PbList<UnsupportedMcpServer> get unsupported => $_getList(1);

  /// Entries left untouched because a server with that identity already exists.
  @$pb.TagNumber(3)
  $pb.PbList<$core.String> get skipped => $_getList(2);
}

class RotateMcpServerTokenRequest extends $pb.GeneratedMessage {
  factory RotateMcpServerTokenRequest({
    $core.String? serverId,
    $core.String? bearerToken,
  }) {
    final result = RotateMcpServerTokenRequest._();
    if (serverId != null) result.serverId = serverId;
    if (bearerToken != null) result.bearerToken = bearerToken;
    return result;
  }

  RotateMcpServerTokenRequest._();

  factory RotateMcpServerTokenRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RotateMcpServerTokenRequest()..mergeFromBuffer(data, registry);
  factory RotateMcpServerTokenRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RotateMcpServerTokenRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RotateMcpServerTokenRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RotateMcpServerTokenRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'serverId')
    ..aOS(2, _omitFieldNames ? '' : 'bearerToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RotateMcpServerTokenRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RotateMcpServerTokenRequest copyWith(
          void Function(RotateMcpServerTokenRequest) updates) =>
      super.copyWith(
              (message) => updates(message as RotateMcpServerTokenRequest))
          as RotateMcpServerTokenRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RotateMcpServerTokenRequest() / RotateMcpServerTokenRequest.new instead')
  static RotateMcpServerTokenRequest create() =>
      RotateMcpServerTokenRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RotateMcpServerTokenRequest._();
  @$core.override
  RotateMcpServerTokenRequest createEmptyInstance() =>
      RotateMcpServerTokenRequest._();
  @$core.pragma('dart2js:noInline')
  static RotateMcpServerTokenRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RotateMcpServerTokenRequest>(
          RotateMcpServerTokenRequest.$_createMessage);
  static RotateMcpServerTokenRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get serverId => $_getSZ(0);
  @$pb.TagNumber(1)
  set serverId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasServerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearServerId() => $_clearField(1);

  /// The replacement bearer token. Empty clears the stored token. Write-only,
  /// like RegisterMcpServerRequest.bearer_token.
  @$pb.TagNumber(2)
  $core.String get bearerToken => $_getSZ(1);
  @$pb.TagNumber(2)
  set bearerToken($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasBearerToken() => $_has(1);
  @$pb.TagNumber(2)
  void clearBearerToken() => $_clearField(2);
}

class CallRegisteredMcpToolRequest extends $pb.GeneratedMessage {
  factory CallRegisteredMcpToolRequest({
    $core.String? serverId,
    $core.String? runId,
    $core.String? approvalId,
    $core.String? toolName,
    $1.Struct? args,
    $core.String? assignmentAttemptId,
    $core.String? toolCallId,
  }) {
    final result = CallRegisteredMcpToolRequest._();
    if (serverId != null) result.serverId = serverId;
    if (runId != null) result.runId = runId;
    if (approvalId != null) result.approvalId = approvalId;
    if (toolName != null) result.toolName = toolName;
    if (args != null) result.args = args;
    if (assignmentAttemptId != null)
      result.assignmentAttemptId = assignmentAttemptId;
    if (toolCallId != null) result.toolCallId = toolCallId;
    return result;
  }

  CallRegisteredMcpToolRequest._();

  factory CallRegisteredMcpToolRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallRegisteredMcpToolRequest()..mergeFromBuffer(data, registry);
  factory CallRegisteredMcpToolRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallRegisteredMcpToolRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CallRegisteredMcpToolRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CallRegisteredMcpToolRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'serverId')
    ..aOS(2, _omitFieldNames ? '' : 'runId')
    ..aOS(3, _omitFieldNames ? '' : 'approvalId')
    ..aOS(4, _omitFieldNames ? '' : 'toolName')
    ..aOM<$1.Struct>(5, _omitFieldNames ? '' : 'args',
        subBuilder: $1.Struct.$_createMessage)
    ..aOS(6, _omitFieldNames ? '' : 'assignmentAttemptId')
    ..aOS(7, _omitFieldNames ? '' : 'toolCallId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallRegisteredMcpToolRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallRegisteredMcpToolRequest copyWith(
          void Function(CallRegisteredMcpToolRequest) updates) =>
      super.copyWith(
              (message) => updates(message as CallRegisteredMcpToolRequest))
          as CallRegisteredMcpToolRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CallRegisteredMcpToolRequest() / CallRegisteredMcpToolRequest.new instead')
  static CallRegisteredMcpToolRequest create() =>
      CallRegisteredMcpToolRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      CallRegisteredMcpToolRequest._();
  @$core.override
  CallRegisteredMcpToolRequest createEmptyInstance() =>
      CallRegisteredMcpToolRequest._();
  @$core.pragma('dart2js:noInline')
  static CallRegisteredMcpToolRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CallRegisteredMcpToolRequest>(
          CallRegisteredMcpToolRequest.$_createMessage);
  static CallRegisteredMcpToolRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get serverId => $_getSZ(0);
  @$pb.TagNumber(1)
  set serverId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasServerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearServerId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get runId => $_getSZ(1);
  @$pb.TagNumber(2)
  set runId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRunId() => $_has(1);
  @$pb.TagNumber(2)
  void clearRunId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get approvalId => $_getSZ(2);
  @$pb.TagNumber(3)
  set approvalId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasApprovalId() => $_has(2);
  @$pb.TagNumber(3)
  void clearApprovalId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get toolName => $_getSZ(3);
  @$pb.TagNumber(4)
  set toolName($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasToolName() => $_has(3);
  @$pb.TagNumber(4)
  void clearToolName() => $_clearField(4);

  @$pb.TagNumber(5)
  $1.Struct get args => $_getN(4);
  @$pb.TagNumber(5)
  set args($1.Struct value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasArgs() => $_has(4);
  @$pb.TagNumber(5)
  void clearArgs() => $_clearField(5);
  @$pb.TagNumber(5)
  $1.Struct ensureArgs() => $_ensure(4);

  /// Optional active assignment attempt ID and model tool call ID, used to
  /// fence durable MCPP-005 deferred task custody and prevent duplicate replay.
  @$pb.TagNumber(6)
  $core.String get assignmentAttemptId => $_getSZ(5);
  @$pb.TagNumber(6)
  set assignmentAttemptId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasAssignmentAttemptId() => $_has(5);
  @$pb.TagNumber(6)
  void clearAssignmentAttemptId() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get toolCallId => $_getSZ(6);
  @$pb.TagNumber(7)
  set toolCallId($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasToolCallId() => $_has(6);
  @$pb.TagNumber(7)
  void clearToolCallId() => $_clearField(7);
}

class CallRegisteredMcpToolResponse extends $pb.GeneratedMessage {
  factory CallRegisteredMcpToolResponse({
    $1.Struct? result,
  }) {
    final result$ = CallRegisteredMcpToolResponse._();
    if (result != null) result$.result = result;
    return result$;
  }

  CallRegisteredMcpToolResponse._();

  factory CallRegisteredMcpToolResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallRegisteredMcpToolResponse()..mergeFromBuffer(data, registry);
  factory CallRegisteredMcpToolResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallRegisteredMcpToolResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CallRegisteredMcpToolResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CallRegisteredMcpToolResponse.$_createMessage)
    ..aOM<$1.Struct>(1, _omitFieldNames ? '' : 'result',
        subBuilder: $1.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallRegisteredMcpToolResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallRegisteredMcpToolResponse copyWith(
          void Function(CallRegisteredMcpToolResponse) updates) =>
      super.copyWith(
              (message) => updates(message as CallRegisteredMcpToolResponse))
          as CallRegisteredMcpToolResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CallRegisteredMcpToolResponse() / CallRegisteredMcpToolResponse.new instead')
  static CallRegisteredMcpToolResponse create() =>
      CallRegisteredMcpToolResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      CallRegisteredMcpToolResponse._();
  @$core.override
  CallRegisteredMcpToolResponse createEmptyInstance() =>
      CallRegisteredMcpToolResponse._();
  @$core.pragma('dart2js:noInline')
  static CallRegisteredMcpToolResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CallRegisteredMcpToolResponse>(
          CallRegisteredMcpToolResponse.$_createMessage);
  static CallRegisteredMcpToolResponse? _defaultInstance;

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

/// Public, reopenable projection of one deferred remote MCP operation.
/// Carries ONLY Turing's operation_id — never the remote server's opaque taskId,
/// credentials, or raw headers.
class McpRemoteOperation extends $pb.GeneratedMessage {
  factory McpRemoteOperation({
    $core.String? operationId,
    $core.String? sessionId,
    $core.String? parentRunId,
    $core.String? serverId,
    $core.String? serverName,
    $core.String? toolName,
    $core.String? endpointHost,
    McpRemoteOperationState? state,
    McpRemoteOperationCancelState? cancelState,
    $core.String? cancelReceiptSummary,
    $core.String? summary,
    $core.String? statusMessage,
    $core.bool? resultIsError,
    $core.String? errorCode,
    $core.bool? joined,
    $core.String? continuationRunId,
    $core.String? createdAt,
    $core.String? updatedAt,
    $core.String? deadlineAt,
    $core.String? finishedAt,
    $core.String? pendingElicitationId,
  }) {
    final result = McpRemoteOperation._();
    if (operationId != null) result.operationId = operationId;
    if (sessionId != null) result.sessionId = sessionId;
    if (parentRunId != null) result.parentRunId = parentRunId;
    if (serverId != null) result.serverId = serverId;
    if (serverName != null) result.serverName = serverName;
    if (toolName != null) result.toolName = toolName;
    if (endpointHost != null) result.endpointHost = endpointHost;
    if (state != null) result.state = state;
    if (cancelState != null) result.cancelState = cancelState;
    if (cancelReceiptSummary != null)
      result.cancelReceiptSummary = cancelReceiptSummary;
    if (summary != null) result.summary = summary;
    if (statusMessage != null) result.statusMessage = statusMessage;
    if (resultIsError != null) result.resultIsError = resultIsError;
    if (errorCode != null) result.errorCode = errorCode;
    if (joined != null) result.joined = joined;
    if (continuationRunId != null) result.continuationRunId = continuationRunId;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    if (deadlineAt != null) result.deadlineAt = deadlineAt;
    if (finishedAt != null) result.finishedAt = finishedAt;
    if (pendingElicitationId != null)
      result.pendingElicitationId = pendingElicitationId;
    return result;
  }

  McpRemoteOperation._();

  factory McpRemoteOperation.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpRemoteOperation()..mergeFromBuffer(data, registry);
  factory McpRemoteOperation.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpRemoteOperation()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'McpRemoteOperation',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: McpRemoteOperation.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'operationId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aOS(3, _omitFieldNames ? '' : 'parentRunId')
    ..aOS(4, _omitFieldNames ? '' : 'serverId')
    ..aOS(5, _omitFieldNames ? '' : 'serverName')
    ..aOS(6, _omitFieldNames ? '' : 'toolName')
    ..aOS(7, _omitFieldNames ? '' : 'endpointHost')
    ..aE<McpRemoteOperationState>(8, _omitFieldNames ? '' : 'state',
        enumValues: McpRemoteOperationState.values)
    ..aE<McpRemoteOperationCancelState>(9, _omitFieldNames ? '' : 'cancelState',
        enumValues: McpRemoteOperationCancelState.values)
    ..aOS(10, _omitFieldNames ? '' : 'cancelReceiptSummary')
    ..aOS(11, _omitFieldNames ? '' : 'summary')
    ..aOS(12, _omitFieldNames ? '' : 'statusMessage')
    ..aOB(13, _omitFieldNames ? '' : 'resultIsError')
    ..aOS(14, _omitFieldNames ? '' : 'errorCode')
    ..aOB(15, _omitFieldNames ? '' : 'joined')
    ..aOS(16, _omitFieldNames ? '' : 'continuationRunId')
    ..aOS(17, _omitFieldNames ? '' : 'createdAt')
    ..aOS(18, _omitFieldNames ? '' : 'updatedAt')
    ..aOS(19, _omitFieldNames ? '' : 'deadlineAt')
    ..aOS(20, _omitFieldNames ? '' : 'finishedAt')
    ..aOS(21, _omitFieldNames ? '' : 'pendingElicitationId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpRemoteOperation clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpRemoteOperation copyWith(void Function(McpRemoteOperation) updates) =>
      super.copyWith((message) => updates(message as McpRemoteOperation))
          as McpRemoteOperation;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use McpRemoteOperation() / McpRemoteOperation.new instead')
  static McpRemoteOperation create() => McpRemoteOperation._();
  static $pb.GeneratedMessage $_createMessage() => McpRemoteOperation._();
  @$core.override
  McpRemoteOperation createEmptyInstance() => McpRemoteOperation._();
  @$core.pragma('dart2js:noInline')
  static McpRemoteOperation getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<McpRemoteOperation>(
          McpRemoteOperation.$_createMessage);
  static McpRemoteOperation? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get operationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set operationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasOperationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearOperationId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get parentRunId => $_getSZ(2);
  @$pb.TagNumber(3)
  set parentRunId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasParentRunId() => $_has(2);
  @$pb.TagNumber(3)
  void clearParentRunId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get serverId => $_getSZ(3);
  @$pb.TagNumber(4)
  set serverId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasServerId() => $_has(3);
  @$pb.TagNumber(4)
  void clearServerId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get serverName => $_getSZ(4);
  @$pb.TagNumber(5)
  set serverName($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasServerName() => $_has(4);
  @$pb.TagNumber(5)
  void clearServerName() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get toolName => $_getSZ(5);
  @$pb.TagNumber(6)
  set toolName($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasToolName() => $_has(5);
  @$pb.TagNumber(6)
  void clearToolName() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get endpointHost => $_getSZ(6);
  @$pb.TagNumber(7)
  set endpointHost($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasEndpointHost() => $_has(6);
  @$pb.TagNumber(7)
  void clearEndpointHost() => $_clearField(7);

  @$pb.TagNumber(8)
  McpRemoteOperationState get state => $_getN(7);
  @$pb.TagNumber(8)
  set state(McpRemoteOperationState value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasState() => $_has(7);
  @$pb.TagNumber(8)
  void clearState() => $_clearField(8);

  @$pb.TagNumber(9)
  McpRemoteOperationCancelState get cancelState => $_getN(8);
  @$pb.TagNumber(9)
  set cancelState(McpRemoteOperationCancelState value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasCancelState() => $_has(8);
  @$pb.TagNumber(9)
  void clearCancelState() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get cancelReceiptSummary => $_getSZ(9);
  @$pb.TagNumber(10)
  set cancelReceiptSummary($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasCancelReceiptSummary() => $_has(9);
  @$pb.TagNumber(10)
  void clearCancelReceiptSummary() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.String get summary => $_getSZ(10);
  @$pb.TagNumber(11)
  set summary($core.String value) => $_setString(10, value);
  @$pb.TagNumber(11)
  $core.bool hasSummary() => $_has(10);
  @$pb.TagNumber(11)
  void clearSummary() => $_clearField(11);

  /// Bounded, redacted, sanitized peer status message (never trusted prose).
  @$pb.TagNumber(12)
  $core.String get statusMessage => $_getSZ(11);
  @$pb.TagNumber(12)
  set statusMessage($core.String value) => $_setString(11, value);
  @$pb.TagNumber(12)
  $core.bool hasStatusMessage() => $_has(11);
  @$pb.TagNumber(12)
  void clearStatusMessage() => $_clearField(12);

  /// True when state is COMPLETED and the remote tool returned isError: true.
  @$pb.TagNumber(13)
  $core.bool get resultIsError => $_getBF(12);
  @$pb.TagNumber(13)
  set resultIsError($core.bool value) => $_setBool(12, value);
  @$pb.TagNumber(13)
  $core.bool hasResultIsError() => $_has(12);
  @$pb.TagNumber(13)
  void clearResultIsError() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.String get errorCode => $_getSZ(13);
  @$pb.TagNumber(14)
  set errorCode($core.String value) => $_setString(13, value);
  @$pb.TagNumber(14)
  $core.bool hasErrorCode() => $_has(13);
  @$pb.TagNumber(14)
  void clearErrorCode() => $_clearField(14);

  @$pb.TagNumber(15)
  $core.bool get joined => $_getBF(14);
  @$pb.TagNumber(15)
  set joined($core.bool value) => $_setBool(14, value);
  @$pb.TagNumber(15)
  $core.bool hasJoined() => $_has(14);
  @$pb.TagNumber(15)
  void clearJoined() => $_clearField(15);

  @$pb.TagNumber(16)
  $core.String get continuationRunId => $_getSZ(15);
  @$pb.TagNumber(16)
  set continuationRunId($core.String value) => $_setString(15, value);
  @$pb.TagNumber(16)
  $core.bool hasContinuationRunId() => $_has(15);
  @$pb.TagNumber(16)
  void clearContinuationRunId() => $_clearField(16);

  @$pb.TagNumber(17)
  $core.String get createdAt => $_getSZ(16);
  @$pb.TagNumber(17)
  set createdAt($core.String value) => $_setString(16, value);
  @$pb.TagNumber(17)
  $core.bool hasCreatedAt() => $_has(16);
  @$pb.TagNumber(17)
  void clearCreatedAt() => $_clearField(17);

  @$pb.TagNumber(18)
  $core.String get updatedAt => $_getSZ(17);
  @$pb.TagNumber(18)
  set updatedAt($core.String value) => $_setString(17, value);
  @$pb.TagNumber(18)
  $core.bool hasUpdatedAt() => $_has(17);
  @$pb.TagNumber(18)
  void clearUpdatedAt() => $_clearField(18);

  @$pb.TagNumber(19)
  $core.String get deadlineAt => $_getSZ(18);
  @$pb.TagNumber(19)
  set deadlineAt($core.String value) => $_setString(18, value);
  @$pb.TagNumber(19)
  $core.bool hasDeadlineAt() => $_has(18);
  @$pb.TagNumber(19)
  void clearDeadlineAt() => $_clearField(19);

  @$pb.TagNumber(20)
  $core.String get finishedAt => $_getSZ(19);
  @$pb.TagNumber(20)
  set finishedAt($core.String value) => $_setString(19, value);
  @$pb.TagNumber(20)
  $core.bool hasFinishedAt() => $_has(19);
  @$pb.TagNumber(20)
  void clearFinishedAt() => $_clearField(20);

  /// Set when state is WAITING_INPUT: Turing's pending elicitation_id.
  @$pb.TagNumber(21)
  $core.String get pendingElicitationId => $_getSZ(20);
  @$pb.TagNumber(21)
  set pendingElicitationId($core.String value) => $_setString(20, value);
  @$pb.TagNumber(21)
  $core.bool hasPendingElicitationId() => $_has(20);
  @$pb.TagNumber(21)
  void clearPendingElicitationId() => $_clearField(21);
}

class McpElicitationEnumOption extends $pb.GeneratedMessage {
  factory McpElicitationEnumOption({
    $core.String? value,
    $core.String? title,
  }) {
    final result = McpElicitationEnumOption._();
    if (value != null) result.value = value;
    if (title != null) result.title = title;
    return result;
  }

  McpElicitationEnumOption._();

  factory McpElicitationEnumOption.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpElicitationEnumOption()..mergeFromBuffer(data, registry);
  factory McpElicitationEnumOption.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpElicitationEnumOption()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'McpElicitationEnumOption',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: McpElicitationEnumOption.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'value')
    ..aOS(2, _omitFieldNames ? '' : 'title')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpElicitationEnumOption clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpElicitationEnumOption copyWith(
          void Function(McpElicitationEnumOption) updates) =>
      super.copyWith((message) => updates(message as McpElicitationEnumOption))
          as McpElicitationEnumOption;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use McpElicitationEnumOption() / McpElicitationEnumOption.new instead')
  static McpElicitationEnumOption create() => McpElicitationEnumOption._();
  static $pb.GeneratedMessage $_createMessage() => McpElicitationEnumOption._();
  @$core.override
  McpElicitationEnumOption createEmptyInstance() =>
      McpElicitationEnumOption._();
  @$core.pragma('dart2js:noInline')
  static McpElicitationEnumOption getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<McpElicitationEnumOption>(
          McpElicitationEnumOption.$_createMessage);
  static McpElicitationEnumOption? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get value => $_getSZ(0);
  @$pb.TagNumber(1)
  set value($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasValue() => $_has(0);
  @$pb.TagNumber(1)
  void clearValue() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get title => $_getSZ(1);
  @$pb.TagNumber(2)
  set title($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTitle() => $_has(1);
  @$pb.TagNumber(2)
  void clearTitle() => $_clearField(2);
}

class McpElicitationField extends $pb.GeneratedMessage {
  factory McpElicitationField({
    $core.String? name,
    McpElicitationFieldType? type,
    $core.String? title,
    $core.String? description,
    $core.bool? required,
    $core.String? format,
    $fixnum.Int64? minLength,
    $fixnum.Int64? maxLength,
    $core.double? minimum,
    $core.double? maximum,
    $fixnum.Int64? minItems,
    $fixnum.Int64? maxItems,
    $core.Iterable<McpElicitationEnumOption>? enumOptions,
    $1.Value? defaultValue,
  }) {
    final result = McpElicitationField._();
    if (name != null) result.name = name;
    if (type != null) result.type = type;
    if (title != null) result.title = title;
    if (description != null) result.description = description;
    if (required != null) result.required = required;
    if (format != null) result.format = format;
    if (minLength != null) result.minLength = minLength;
    if (maxLength != null) result.maxLength = maxLength;
    if (minimum != null) result.minimum = minimum;
    if (maximum != null) result.maximum = maximum;
    if (minItems != null) result.minItems = minItems;
    if (maxItems != null) result.maxItems = maxItems;
    if (enumOptions != null) result.enumOptions.addAll(enumOptions);
    if (defaultValue != null) result.defaultValue = defaultValue;
    return result;
  }

  McpElicitationField._();

  factory McpElicitationField.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpElicitationField()..mergeFromBuffer(data, registry);
  factory McpElicitationField.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpElicitationField()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'McpElicitationField',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: McpElicitationField.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'name')
    ..aE<McpElicitationFieldType>(2, _omitFieldNames ? '' : 'type',
        enumValues: McpElicitationFieldType.values)
    ..aOS(3, _omitFieldNames ? '' : 'title')
    ..aOS(4, _omitFieldNames ? '' : 'description')
    ..aOB(5, _omitFieldNames ? '' : 'required')
    ..aOS(6, _omitFieldNames ? '' : 'format')
    ..aInt64(7, _omitFieldNames ? '' : 'minLength')
    ..aInt64(8, _omitFieldNames ? '' : 'maxLength')
    ..aD(9, _omitFieldNames ? '' : 'minimum')
    ..aD(10, _omitFieldNames ? '' : 'maximum')
    ..aInt64(11, _omitFieldNames ? '' : 'minItems')
    ..aInt64(12, _omitFieldNames ? '' : 'maxItems')
    ..pPM<McpElicitationEnumOption>(13, _omitFieldNames ? '' : 'enumOptions',
        subBuilder: McpElicitationEnumOption.$_createMessage)
    ..aOM<$1.Value>(14, _omitFieldNames ? '' : 'defaultValue',
        subBuilder: $1.Value.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpElicitationField clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpElicitationField copyWith(void Function(McpElicitationField) updates) =>
      super.copyWith((message) => updates(message as McpElicitationField))
          as McpElicitationField;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use McpElicitationField() / McpElicitationField.new instead')
  static McpElicitationField create() => McpElicitationField._();
  static $pb.GeneratedMessage $_createMessage() => McpElicitationField._();
  @$core.override
  McpElicitationField createEmptyInstance() => McpElicitationField._();
  @$core.pragma('dart2js:noInline')
  static McpElicitationField getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<McpElicitationField>(
          McpElicitationField.$_createMessage);
  static McpElicitationField? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get name => $_getSZ(0);
  @$pb.TagNumber(1)
  set name($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasName() => $_has(0);
  @$pb.TagNumber(1)
  void clearName() => $_clearField(1);

  @$pb.TagNumber(2)
  McpElicitationFieldType get type => $_getN(1);
  @$pb.TagNumber(2)
  set type(McpElicitationFieldType value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasType() => $_has(1);
  @$pb.TagNumber(2)
  void clearType() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get title => $_getSZ(2);
  @$pb.TagNumber(3)
  set title($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTitle() => $_has(2);
  @$pb.TagNumber(3)
  void clearTitle() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get description => $_getSZ(3);
  @$pb.TagNumber(4)
  set description($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasDescription() => $_has(3);
  @$pb.TagNumber(4)
  void clearDescription() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get required => $_getBF(4);
  @$pb.TagNumber(5)
  set required($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasRequired() => $_has(4);
  @$pb.TagNumber(5)
  void clearRequired() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get format => $_getSZ(5);
  @$pb.TagNumber(6)
  set format($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasFormat() => $_has(5);
  @$pb.TagNumber(6)
  void clearFormat() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get minLength => $_getI64(6);
  @$pb.TagNumber(7)
  set minLength($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasMinLength() => $_has(6);
  @$pb.TagNumber(7)
  void clearMinLength() => $_clearField(7);

  @$pb.TagNumber(8)
  $fixnum.Int64 get maxLength => $_getI64(7);
  @$pb.TagNumber(8)
  set maxLength($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasMaxLength() => $_has(7);
  @$pb.TagNumber(8)
  void clearMaxLength() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.double get minimum => $_getN(8);
  @$pb.TagNumber(9)
  set minimum($core.double value) => $_setDouble(8, value);
  @$pb.TagNumber(9)
  $core.bool hasMinimum() => $_has(8);
  @$pb.TagNumber(9)
  void clearMinimum() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.double get maximum => $_getN(9);
  @$pb.TagNumber(10)
  set maximum($core.double value) => $_setDouble(9, value);
  @$pb.TagNumber(10)
  $core.bool hasMaximum() => $_has(9);
  @$pb.TagNumber(10)
  void clearMaximum() => $_clearField(10);

  @$pb.TagNumber(11)
  $fixnum.Int64 get minItems => $_getI64(10);
  @$pb.TagNumber(11)
  set minItems($fixnum.Int64 value) => $_setInt64(10, value);
  @$pb.TagNumber(11)
  $core.bool hasMinItems() => $_has(10);
  @$pb.TagNumber(11)
  void clearMinItems() => $_clearField(11);

  @$pb.TagNumber(12)
  $fixnum.Int64 get maxItems => $_getI64(11);
  @$pb.TagNumber(12)
  set maxItems($fixnum.Int64 value) => $_setInt64(11, value);
  @$pb.TagNumber(12)
  $core.bool hasMaxItems() => $_has(11);
  @$pb.TagNumber(12)
  void clearMaxItems() => $_clearField(12);

  @$pb.TagNumber(13)
  $pb.PbList<McpElicitationEnumOption> get enumOptions => $_getList(12);

  @$pb.TagNumber(14)
  $1.Value get defaultValue => $_getN(13);
  @$pb.TagNumber(14)
  set defaultValue($1.Value value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasDefaultValue() => $_has(13);
  @$pb.TagNumber(14)
  void clearDefaultValue() => $_clearField(14);
  @$pb.TagNumber(14)
  $1.Value ensureDefaultValue() => $_ensure(13);
}

class McpElicitationFormPrompt extends $pb.GeneratedMessage {
  factory McpElicitationFormPrompt({
    $core.String? requestKey,
    $core.String? message,
    $core.Iterable<McpElicitationField>? fields,
  }) {
    final result = McpElicitationFormPrompt._();
    if (requestKey != null) result.requestKey = requestKey;
    if (message != null) result.message = message;
    if (fields != null) result.fields.addAll(fields);
    return result;
  }

  McpElicitationFormPrompt._();

  factory McpElicitationFormPrompt.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpElicitationFormPrompt()..mergeFromBuffer(data, registry);
  factory McpElicitationFormPrompt.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpElicitationFormPrompt()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'McpElicitationFormPrompt',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: McpElicitationFormPrompt.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'requestKey')
    ..aOS(2, _omitFieldNames ? '' : 'message')
    ..pPM<McpElicitationField>(3, _omitFieldNames ? '' : 'fields',
        subBuilder: McpElicitationField.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpElicitationFormPrompt clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpElicitationFormPrompt copyWith(
          void Function(McpElicitationFormPrompt) updates) =>
      super.copyWith((message) => updates(message as McpElicitationFormPrompt))
          as McpElicitationFormPrompt;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use McpElicitationFormPrompt() / McpElicitationFormPrompt.new instead')
  static McpElicitationFormPrompt create() => McpElicitationFormPrompt._();
  static $pb.GeneratedMessage $_createMessage() => McpElicitationFormPrompt._();
  @$core.override
  McpElicitationFormPrompt createEmptyInstance() =>
      McpElicitationFormPrompt._();
  @$core.pragma('dart2js:noInline')
  static McpElicitationFormPrompt getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<McpElicitationFormPrompt>(
          McpElicitationFormPrompt.$_createMessage);
  static McpElicitationFormPrompt? _defaultInstance;

  /// Server-assigned key in MCP inputRequests.
  @$pb.TagNumber(1)
  $core.String get requestKey => $_getSZ(0);
  @$pb.TagNumber(1)
  set requestKey($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRequestKey() => $_has(0);
  @$pb.TagNumber(1)
  void clearRequestKey() => $_clearField(1);

  /// Sanitized, bounded prompt message explaining what the server asks for.
  @$pb.TagNumber(2)
  $core.String get message => $_getSZ(1);
  @$pb.TagNumber(2)
  set message($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasMessage() => $_has(1);
  @$pb.TagNumber(2)
  void clearMessage() => $_clearField(2);

  @$pb.TagNumber(3)
  $pb.PbList<McpElicitationField> get fields => $_getList(2);
}

/// Public projection of one MCP 2026-07-28 user-answered elicitation request
/// (MCPP-007 form mode and opt-in URL mode). Carries ONLY Turing's
/// elicitation_id and bounded metadata — NEVER the peer's opaque requestState,
/// remote taskId, or previously submitted user form answers.
class McpElicitationRequest extends $pb.GeneratedMessage {
  factory McpElicitationRequest({
    $core.String? elicitationId,
    $core.String? sessionId,
    $core.String? runId,
    $core.String? operationId,
    $core.String? serverId,
    $core.String? serverName,
    $core.String? toolName,
    $core.String? endpoint,
    $core.String? endpointHost,
    $core.String? mode,
    $core.int? roundNumber,
    $core.int? maxRounds,
    McpElicitationStatus? status,
    $core.String? resolutionAction,
    $core.String? resolutionNote,
    $core.String? disclosureSummary,
    $core.Iterable<McpElicitationFormPrompt>? prompts,
    $core.String? createdAt,
    $core.String? updatedAt,
    $core.String? expiresAt,
    $core.String? resolvedAt,
    $core.String? elicitationMode,
    $core.String? targetUrl,
    $core.String? targetHost,
    $core.String? externalElicitationId,
  }) {
    final result = McpElicitationRequest._();
    if (elicitationId != null) result.elicitationId = elicitationId;
    if (sessionId != null) result.sessionId = sessionId;
    if (runId != null) result.runId = runId;
    if (operationId != null) result.operationId = operationId;
    if (serverId != null) result.serverId = serverId;
    if (serverName != null) result.serverName = serverName;
    if (toolName != null) result.toolName = toolName;
    if (endpoint != null) result.endpoint = endpoint;
    if (endpointHost != null) result.endpointHost = endpointHost;
    if (mode != null) result.mode = mode;
    if (roundNumber != null) result.roundNumber = roundNumber;
    if (maxRounds != null) result.maxRounds = maxRounds;
    if (status != null) result.status = status;
    if (resolutionAction != null) result.resolutionAction = resolutionAction;
    if (resolutionNote != null) result.resolutionNote = resolutionNote;
    if (disclosureSummary != null) result.disclosureSummary = disclosureSummary;
    if (prompts != null) result.prompts.addAll(prompts);
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    if (expiresAt != null) result.expiresAt = expiresAt;
    if (resolvedAt != null) result.resolvedAt = resolvedAt;
    if (elicitationMode != null) result.elicitationMode = elicitationMode;
    if (targetUrl != null) result.targetUrl = targetUrl;
    if (targetHost != null) result.targetHost = targetHost;
    if (externalElicitationId != null)
      result.externalElicitationId = externalElicitationId;
    return result;
  }

  McpElicitationRequest._();

  factory McpElicitationRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpElicitationRequest()..mergeFromBuffer(data, registry);
  factory McpElicitationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpElicitationRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'McpElicitationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: McpElicitationRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'elicitationId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aOS(3, _omitFieldNames ? '' : 'runId')
    ..aOS(4, _omitFieldNames ? '' : 'operationId')
    ..aOS(5, _omitFieldNames ? '' : 'serverId')
    ..aOS(6, _omitFieldNames ? '' : 'serverName')
    ..aOS(7, _omitFieldNames ? '' : 'toolName')
    ..aOS(8, _omitFieldNames ? '' : 'endpoint')
    ..aOS(9, _omitFieldNames ? '' : 'endpointHost')
    ..aOS(10, _omitFieldNames ? '' : 'mode')
    ..aI(11, _omitFieldNames ? '' : 'roundNumber')
    ..aI(12, _omitFieldNames ? '' : 'maxRounds')
    ..aE<McpElicitationStatus>(13, _omitFieldNames ? '' : 'status',
        enumValues: McpElicitationStatus.values)
    ..aOS(14, _omitFieldNames ? '' : 'resolutionAction')
    ..aOS(15, _omitFieldNames ? '' : 'resolutionNote')
    ..aOS(16, _omitFieldNames ? '' : 'disclosureSummary')
    ..pPM<McpElicitationFormPrompt>(17, _omitFieldNames ? '' : 'prompts',
        subBuilder: McpElicitationFormPrompt.$_createMessage)
    ..aOS(18, _omitFieldNames ? '' : 'createdAt')
    ..aOS(19, _omitFieldNames ? '' : 'updatedAt')
    ..aOS(20, _omitFieldNames ? '' : 'expiresAt')
    ..aOS(21, _omitFieldNames ? '' : 'resolvedAt')
    ..aOS(22, _omitFieldNames ? '' : 'elicitationMode')
    ..aOS(23, _omitFieldNames ? '' : 'targetUrl')
    ..aOS(24, _omitFieldNames ? '' : 'targetHost')
    ..aOS(25, _omitFieldNames ? '' : 'externalElicitationId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpElicitationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpElicitationRequest copyWith(
          void Function(McpElicitationRequest) updates) =>
      super.copyWith((message) => updates(message as McpElicitationRequest))
          as McpElicitationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use McpElicitationRequest() / McpElicitationRequest.new instead')
  static McpElicitationRequest create() => McpElicitationRequest._();
  static $pb.GeneratedMessage $_createMessage() => McpElicitationRequest._();
  @$core.override
  McpElicitationRequest createEmptyInstance() => McpElicitationRequest._();
  @$core.pragma('dart2js:noInline')
  static McpElicitationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<McpElicitationRequest>(
          McpElicitationRequest.$_createMessage);
  static McpElicitationRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get elicitationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set elicitationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasElicitationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearElicitationId() => $_clearField(1);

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
  $core.String get operationId => $_getSZ(3);
  @$pb.TagNumber(4)
  set operationId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasOperationId() => $_has(3);
  @$pb.TagNumber(4)
  void clearOperationId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get serverId => $_getSZ(4);
  @$pb.TagNumber(5)
  set serverId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasServerId() => $_has(4);
  @$pb.TagNumber(5)
  void clearServerId() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get serverName => $_getSZ(5);
  @$pb.TagNumber(6)
  set serverName($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasServerName() => $_has(5);
  @$pb.TagNumber(6)
  void clearServerName() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get toolName => $_getSZ(6);
  @$pb.TagNumber(7)
  set toolName($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasToolName() => $_has(6);
  @$pb.TagNumber(7)
  void clearToolName() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get endpoint => $_getSZ(7);
  @$pb.TagNumber(8)
  set endpoint($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasEndpoint() => $_has(7);
  @$pb.TagNumber(8)
  void clearEndpoint() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get endpointHost => $_getSZ(8);
  @$pb.TagNumber(9)
  set endpointHost($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasEndpointHost() => $_has(8);
  @$pb.TagNumber(9)
  void clearEndpointHost() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get mode => $_getSZ(9);
  @$pb.TagNumber(10)
  set mode($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasMode() => $_has(9);
  @$pb.TagNumber(10)
  void clearMode() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.int get roundNumber => $_getIZ(10);
  @$pb.TagNumber(11)
  set roundNumber($core.int value) => $_setSignedInt32(10, value);
  @$pb.TagNumber(11)
  $core.bool hasRoundNumber() => $_has(10);
  @$pb.TagNumber(11)
  void clearRoundNumber() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.int get maxRounds => $_getIZ(11);
  @$pb.TagNumber(12)
  set maxRounds($core.int value) => $_setSignedInt32(11, value);
  @$pb.TagNumber(12)
  $core.bool hasMaxRounds() => $_has(11);
  @$pb.TagNumber(12)
  void clearMaxRounds() => $_clearField(12);

  @$pb.TagNumber(13)
  McpElicitationStatus get status => $_getN(12);
  @$pb.TagNumber(13)
  set status(McpElicitationStatus value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasStatus() => $_has(12);
  @$pb.TagNumber(13)
  void clearStatus() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.String get resolutionAction => $_getSZ(13);
  @$pb.TagNumber(14)
  set resolutionAction($core.String value) => $_setString(13, value);
  @$pb.TagNumber(14)
  $core.bool hasResolutionAction() => $_has(13);
  @$pb.TagNumber(14)
  void clearResolutionAction() => $_clearField(14);

  @$pb.TagNumber(15)
  $core.String get resolutionNote => $_getSZ(14);
  @$pb.TagNumber(15)
  set resolutionNote($core.String value) => $_setString(14, value);
  @$pb.TagNumber(15)
  $core.bool hasResolutionNote() => $_has(14);
  @$pb.TagNumber(15)
  void clearResolutionNote() => $_clearField(15);

  /// Explicit orchestrator-authored egress disclosure explaining which
  /// destination MCP server and endpoint host (or verified target_host for URL
  /// mode) are involved.
  @$pb.TagNumber(16)
  $core.String get disclosureSummary => $_getSZ(15);
  @$pb.TagNumber(16)
  set disclosureSummary($core.String value) => $_setString(15, value);
  @$pb.TagNumber(16)
  $core.bool hasDisclosureSummary() => $_has(15);
  @$pb.TagNumber(16)
  void clearDisclosureSummary() => $_clearField(16);

  @$pb.TagNumber(17)
  $pb.PbList<McpElicitationFormPrompt> get prompts => $_getList(16);

  @$pb.TagNumber(18)
  $core.String get createdAt => $_getSZ(17);
  @$pb.TagNumber(18)
  set createdAt($core.String value) => $_setString(17, value);
  @$pb.TagNumber(18)
  $core.bool hasCreatedAt() => $_has(17);
  @$pb.TagNumber(18)
  void clearCreatedAt() => $_clearField(18);

  @$pb.TagNumber(19)
  $core.String get updatedAt => $_getSZ(18);
  @$pb.TagNumber(19)
  set updatedAt($core.String value) => $_setString(18, value);
  @$pb.TagNumber(19)
  $core.bool hasUpdatedAt() => $_has(18);
  @$pb.TagNumber(19)
  void clearUpdatedAt() => $_clearField(19);

  @$pb.TagNumber(20)
  $core.String get expiresAt => $_getSZ(19);
  @$pb.TagNumber(20)
  set expiresAt($core.String value) => $_setString(19, value);
  @$pb.TagNumber(20)
  $core.bool hasExpiresAt() => $_has(19);
  @$pb.TagNumber(20)
  void clearExpiresAt() => $_clearField(20);

  @$pb.TagNumber(21)
  $core.String get resolvedAt => $_getSZ(20);
  @$pb.TagNumber(21)
  set resolvedAt($core.String value) => $_setString(20, value);
  @$pb.TagNumber(21)
  $core.bool hasResolvedAt() => $_has(20);
  @$pb.TagNumber(21)
  void clearResolvedAt() => $_clearField(21);

  /// Interaction mode for this elicitation: "form" (default) or "url".
  @$pb.TagNumber(22)
  $core.String get elicitationMode => $_getSZ(21);
  @$pb.TagNumber(22)
  set elicitationMode($core.String value) => $_setString(21, value);
  @$pb.TagNumber(22)
  $core.bool hasElicitationMode() => $_has(21);
  @$pb.TagNumber(22)
  void clearElicitationMode() => $_clearField(22);

  /// Verified, IDNA-normalized public HTTPS URL for explicit user review and
  /// manual browser opening when elicitation_mode == "url" and status is
  /// PENDING. Cleared (empty) once terminal because the sealed URL is purged.
  @$pb.TagNumber(23)
  $core.String get targetUrl => $_getSZ(22);
  @$pb.TagNumber(23)
  set targetUrl($core.String value) => $_setString(22, value);
  @$pb.TagNumber(23)
  $core.bool hasTargetUrl() => $_has(22);
  @$pb.TagNumber(23)
  void clearTargetUrl() => $_clearField(23);

  /// Verified, IDNA-normalized ASCII destination host (with non-default port if
  /// present) for URL-mode elicitations. Never carries query parameters.
  @$pb.TagNumber(24)
  $core.String get targetHost => $_getSZ(23);
  @$pb.TagNumber(24)
  set targetHost($core.String value) => $_setString(23, value);
  @$pb.TagNumber(24)
  $core.bool hasTargetHost() => $_has(23);
  @$pb.TagNumber(24)
  void clearTargetHost() => $_clearField(24);

  /// Optional bounded server-assigned elicitationId from URL-mode params.
  @$pb.TagNumber(25)
  $core.String get externalElicitationId => $_getSZ(24);
  @$pb.TagNumber(25)
  set externalElicitationId($core.String value) => $_setString(24, value);
  @$pb.TagNumber(25)
  $core.bool hasExternalElicitationId() => $_has(24);
  @$pb.TagNumber(25)
  void clearExternalElicitationId() => $_clearField(25);
}

class ListPendingElicitationsRequest extends $pb.GeneratedMessage {
  factory ListPendingElicitationsRequest({
    $core.String? sessionId,
  }) {
    final result = ListPendingElicitationsRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  ListPendingElicitationsRequest._();

  factory ListPendingElicitationsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListPendingElicitationsRequest()..mergeFromBuffer(data, registry);
  factory ListPendingElicitationsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListPendingElicitationsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListPendingElicitationsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListPendingElicitationsRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListPendingElicitationsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListPendingElicitationsRequest copyWith(
          void Function(ListPendingElicitationsRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListPendingElicitationsRequest))
          as ListPendingElicitationsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListPendingElicitationsRequest() / ListPendingElicitationsRequest.new instead')
  static ListPendingElicitationsRequest create() =>
      ListPendingElicitationsRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListPendingElicitationsRequest._();
  @$core.override
  ListPendingElicitationsRequest createEmptyInstance() =>
      ListPendingElicitationsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListPendingElicitationsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListPendingElicitationsRequest>(
          ListPendingElicitationsRequest.$_createMessage);
  static ListPendingElicitationsRequest? _defaultInstance;

  /// Optional session_id filter; empty lists pending elicitations across all
  /// active chat sessions.
  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);
}

class ListPendingElicitationsResponse extends $pb.GeneratedMessage {
  factory ListPendingElicitationsResponse({
    $core.Iterable<McpElicitationRequest>? elicitations,
  }) {
    final result = ListPendingElicitationsResponse._();
    if (elicitations != null) result.elicitations.addAll(elicitations);
    return result;
  }

  ListPendingElicitationsResponse._();

  factory ListPendingElicitationsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListPendingElicitationsResponse()..mergeFromBuffer(data, registry);
  factory ListPendingElicitationsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListPendingElicitationsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListPendingElicitationsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListPendingElicitationsResponse.$_createMessage)
    ..pPM<McpElicitationRequest>(1, _omitFieldNames ? '' : 'elicitations',
        subBuilder: McpElicitationRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListPendingElicitationsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListPendingElicitationsResponse copyWith(
          void Function(ListPendingElicitationsResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListPendingElicitationsResponse))
          as ListPendingElicitationsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListPendingElicitationsResponse() / ListPendingElicitationsResponse.new instead')
  static ListPendingElicitationsResponse create() =>
      ListPendingElicitationsResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListPendingElicitationsResponse._();
  @$core.override
  ListPendingElicitationsResponse createEmptyInstance() =>
      ListPendingElicitationsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListPendingElicitationsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListPendingElicitationsResponse>(
          ListPendingElicitationsResponse.$_createMessage);
  static ListPendingElicitationsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<McpElicitationRequest> get elicitations => $_getList(0);
}

class GetElicitationRequest extends $pb.GeneratedMessage {
  factory GetElicitationRequest({
    $core.String? elicitationId,
  }) {
    final result = GetElicitationRequest._();
    if (elicitationId != null) result.elicitationId = elicitationId;
    return result;
  }

  GetElicitationRequest._();

  factory GetElicitationRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetElicitationRequest()..mergeFromBuffer(data, registry);
  factory GetElicitationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetElicitationRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetElicitationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetElicitationRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'elicitationId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetElicitationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetElicitationRequest copyWith(
          void Function(GetElicitationRequest) updates) =>
      super.copyWith((message) => updates(message as GetElicitationRequest))
          as GetElicitationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetElicitationRequest() / GetElicitationRequest.new instead')
  static GetElicitationRequest create() => GetElicitationRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetElicitationRequest._();
  @$core.override
  GetElicitationRequest createEmptyInstance() => GetElicitationRequest._();
  @$core.pragma('dart2js:noInline')
  static GetElicitationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetElicitationRequest>(
          GetElicitationRequest.$_createMessage);
  static GetElicitationRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get elicitationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set elicitationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasElicitationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearElicitationId() => $_clearField(1);
}

class McpElicitationPromptAnswer extends $pb.GeneratedMessage {
  factory McpElicitationPromptAnswer({
    $core.String? requestKey,
    $1.Struct? content,
  }) {
    final result = McpElicitationPromptAnswer._();
    if (requestKey != null) result.requestKey = requestKey;
    if (content != null) result.content = content;
    return result;
  }

  McpElicitationPromptAnswer._();

  factory McpElicitationPromptAnswer.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpElicitationPromptAnswer()..mergeFromBuffer(data, registry);
  factory McpElicitationPromptAnswer.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpElicitationPromptAnswer()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'McpElicitationPromptAnswer',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: McpElicitationPromptAnswer.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'requestKey')
    ..aOM<$1.Struct>(2, _omitFieldNames ? '' : 'content',
        subBuilder: $1.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpElicitationPromptAnswer clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpElicitationPromptAnswer copyWith(
          void Function(McpElicitationPromptAnswer) updates) =>
      super.copyWith(
              (message) => updates(message as McpElicitationPromptAnswer))
          as McpElicitationPromptAnswer;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use McpElicitationPromptAnswer() / McpElicitationPromptAnswer.new instead')
  static McpElicitationPromptAnswer create() => McpElicitationPromptAnswer._();
  static $pb.GeneratedMessage $_createMessage() =>
      McpElicitationPromptAnswer._();
  @$core.override
  McpElicitationPromptAnswer createEmptyInstance() =>
      McpElicitationPromptAnswer._();
  @$core.pragma('dart2js:noInline')
  static McpElicitationPromptAnswer getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<McpElicitationPromptAnswer>(
          McpElicitationPromptAnswer.$_createMessage);
  static McpElicitationPromptAnswer? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get requestKey => $_getSZ(0);
  @$pb.TagNumber(1)
  set requestKey($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRequestKey() => $_has(0);
  @$pb.TagNumber(1)
  void clearRequestKey() => $_clearField(1);

  /// Field-name -> typed JSON value map matching the prompt's declared fields.
  @$pb.TagNumber(2)
  $1.Struct get content => $_getN(1);
  @$pb.TagNumber(2)
  set content($1.Struct value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasContent() => $_has(1);
  @$pb.TagNumber(2)
  void clearContent() => $_clearField(2);
  @$pb.TagNumber(2)
  $1.Struct ensureContent() => $_ensure(1);
}

class SubmitElicitationResponseRequest extends $pb.GeneratedMessage {
  factory SubmitElicitationResponseRequest({
    $core.String? elicitationId,
    $core.Iterable<McpElicitationPromptAnswer>? answers,
    $core.bool? egressAcknowledged,
    $core.bool? urlCompleted,
  }) {
    final result = SubmitElicitationResponseRequest._();
    if (elicitationId != null) result.elicitationId = elicitationId;
    if (answers != null) result.answers.addAll(answers);
    if (egressAcknowledged != null)
      result.egressAcknowledged = egressAcknowledged;
    if (urlCompleted != null) result.urlCompleted = urlCompleted;
    return result;
  }

  SubmitElicitationResponseRequest._();

  factory SubmitElicitationResponseRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubmitElicitationResponseRequest()..mergeFromBuffer(data, registry);
  factory SubmitElicitationResponseRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubmitElicitationResponseRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SubmitElicitationResponseRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SubmitElicitationResponseRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'elicitationId')
    ..pPM<McpElicitationPromptAnswer>(2, _omitFieldNames ? '' : 'answers',
        subBuilder: McpElicitationPromptAnswer.$_createMessage)
    ..aOB(3, _omitFieldNames ? '' : 'egressAcknowledged')
    ..aOB(4, _omitFieldNames ? '' : 'urlCompleted')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubmitElicitationResponseRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubmitElicitationResponseRequest copyWith(
          void Function(SubmitElicitationResponseRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SubmitElicitationResponseRequest))
          as SubmitElicitationResponseRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SubmitElicitationResponseRequest() / SubmitElicitationResponseRequest.new instead')
  static SubmitElicitationResponseRequest create() =>
      SubmitElicitationResponseRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SubmitElicitationResponseRequest._();
  @$core.override
  SubmitElicitationResponseRequest createEmptyInstance() =>
      SubmitElicitationResponseRequest._();
  @$core.pragma('dart2js:noInline')
  static SubmitElicitationResponseRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SubmitElicitationResponseRequest>(
          SubmitElicitationResponseRequest.$_createMessage);
  static SubmitElicitationResponseRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get elicitationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set elicitationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasElicitationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearElicitationId() => $_clearField(1);

  @$pb.TagNumber(2)
  $pb.PbList<McpElicitationPromptAnswer> get answers => $_getList(1);

  /// Must be true, confirming the user reviewed the destination MCP server and
  /// endpoint host (and verified target_host for URL mode) disclosure before
  /// submitting or confirming completion.
  @$pb.TagNumber(3)
  $core.bool get egressAcknowledged => $_getBF(2);
  @$pb.TagNumber(3)
  set egressAcknowledged($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasEgressAcknowledged() => $_has(2);
  @$pb.TagNumber(3)
  void clearEgressAcknowledged() => $_clearField(3);

  /// Must be true for URL-mode elicitations to confirm the owner explicitly
  /// completed the external browser flow; must be false for form-mode requests.
  @$pb.TagNumber(4)
  $core.bool get urlCompleted => $_getBF(3);
  @$pb.TagNumber(4)
  set urlCompleted($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasUrlCompleted() => $_has(3);
  @$pb.TagNumber(4)
  void clearUrlCompleted() => $_clearField(4);
}

class SubmitElicitationResponseResponse extends $pb.GeneratedMessage {
  factory SubmitElicitationResponseResponse({
    McpElicitationRequest? elicitation,
  }) {
    final result = SubmitElicitationResponseResponse._();
    if (elicitation != null) result.elicitation = elicitation;
    return result;
  }

  SubmitElicitationResponseResponse._();

  factory SubmitElicitationResponseResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubmitElicitationResponseResponse()..mergeFromBuffer(data, registry);
  factory SubmitElicitationResponseResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SubmitElicitationResponseResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SubmitElicitationResponseResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SubmitElicitationResponseResponse.$_createMessage)
    ..aOM<McpElicitationRequest>(1, _omitFieldNames ? '' : 'elicitation',
        subBuilder: McpElicitationRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubmitElicitationResponseResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SubmitElicitationResponseResponse copyWith(
          void Function(SubmitElicitationResponseResponse) updates) =>
      super.copyWith((message) =>
              updates(message as SubmitElicitationResponseResponse))
          as SubmitElicitationResponseResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SubmitElicitationResponseResponse() / SubmitElicitationResponseResponse.new instead')
  static SubmitElicitationResponseResponse create() =>
      SubmitElicitationResponseResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      SubmitElicitationResponseResponse._();
  @$core.override
  SubmitElicitationResponseResponse createEmptyInstance() =>
      SubmitElicitationResponseResponse._();
  @$core.pragma('dart2js:noInline')
  static SubmitElicitationResponseResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SubmitElicitationResponseResponse>(
          SubmitElicitationResponseResponse.$_createMessage);
  static SubmitElicitationResponseResponse? _defaultInstance;

  @$pb.TagNumber(1)
  McpElicitationRequest get elicitation => $_getN(0);
  @$pb.TagNumber(1)
  set elicitation(McpElicitationRequest value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasElicitation() => $_has(0);
  @$pb.TagNumber(1)
  void clearElicitation() => $_clearField(1);
  @$pb.TagNumber(1)
  McpElicitationRequest ensureElicitation() => $_ensure(0);
}

class DeclineElicitationRequest extends $pb.GeneratedMessage {
  factory DeclineElicitationRequest({
    $core.String? elicitationId,
    $core.String? action,
  }) {
    final result = DeclineElicitationRequest._();
    if (elicitationId != null) result.elicitationId = elicitationId;
    if (action != null) result.action = action;
    return result;
  }

  DeclineElicitationRequest._();

  factory DeclineElicitationRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeclineElicitationRequest()..mergeFromBuffer(data, registry);
  factory DeclineElicitationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeclineElicitationRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeclineElicitationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeclineElicitationRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'elicitationId')
    ..aOS(2, _omitFieldNames ? '' : 'action')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeclineElicitationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeclineElicitationRequest copyWith(
          void Function(DeclineElicitationRequest) updates) =>
      super.copyWith((message) => updates(message as DeclineElicitationRequest))
          as DeclineElicitationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeclineElicitationRequest() / DeclineElicitationRequest.new instead')
  static DeclineElicitationRequest create() => DeclineElicitationRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      DeclineElicitationRequest._();
  @$core.override
  DeclineElicitationRequest createEmptyInstance() =>
      DeclineElicitationRequest._();
  @$core.pragma('dart2js:noInline')
  static DeclineElicitationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeclineElicitationRequest>(
          DeclineElicitationRequest.$_createMessage);
  static DeclineElicitationRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get elicitationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set elicitationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasElicitationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearElicitationId() => $_clearField(1);

  /// Optional: "decline" (default) or "cancel".
  @$pb.TagNumber(2)
  $core.String get action => $_getSZ(1);
  @$pb.TagNumber(2)
  set action($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAction() => $_has(1);
  @$pb.TagNumber(2)
  void clearAction() => $_clearField(2);
}

class DeclineElicitationResponse extends $pb.GeneratedMessage {
  factory DeclineElicitationResponse({
    McpElicitationRequest? elicitation,
  }) {
    final result = DeclineElicitationResponse._();
    if (elicitation != null) result.elicitation = elicitation;
    return result;
  }

  DeclineElicitationResponse._();

  factory DeclineElicitationResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeclineElicitationResponse()..mergeFromBuffer(data, registry);
  factory DeclineElicitationResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeclineElicitationResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeclineElicitationResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeclineElicitationResponse.$_createMessage)
    ..aOM<McpElicitationRequest>(1, _omitFieldNames ? '' : 'elicitation',
        subBuilder: McpElicitationRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeclineElicitationResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeclineElicitationResponse copyWith(
          void Function(DeclineElicitationResponse) updates) =>
      super.copyWith(
              (message) => updates(message as DeclineElicitationResponse))
          as DeclineElicitationResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeclineElicitationResponse() / DeclineElicitationResponse.new instead')
  static DeclineElicitationResponse create() => DeclineElicitationResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      DeclineElicitationResponse._();
  @$core.override
  DeclineElicitationResponse createEmptyInstance() =>
      DeclineElicitationResponse._();
  @$core.pragma('dart2js:noInline')
  static DeclineElicitationResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeclineElicitationResponse>(
          DeclineElicitationResponse.$_createMessage);
  static DeclineElicitationResponse? _defaultInstance;

  @$pb.TagNumber(1)
  McpElicitationRequest get elicitation => $_getN(0);
  @$pb.TagNumber(1)
  set elicitation(McpElicitationRequest value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasElicitation() => $_has(0);
  @$pb.TagNumber(1)
  void clearElicitation() => $_clearField(1);
  @$pb.TagNumber(1)
  McpElicitationRequest ensureElicitation() => $_ensure(0);
}

class ListRemoteOperationsRequest extends $pb.GeneratedMessage {
  factory ListRemoteOperationsRequest({
    $core.String? sessionId,
  }) {
    final result = ListRemoteOperationsRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  ListRemoteOperationsRequest._();

  factory ListRemoteOperationsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListRemoteOperationsRequest()..mergeFromBuffer(data, registry);
  factory ListRemoteOperationsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListRemoteOperationsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListRemoteOperationsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListRemoteOperationsRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListRemoteOperationsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListRemoteOperationsRequest copyWith(
          void Function(ListRemoteOperationsRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListRemoteOperationsRequest))
          as ListRemoteOperationsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListRemoteOperationsRequest() / ListRemoteOperationsRequest.new instead')
  static ListRemoteOperationsRequest create() =>
      ListRemoteOperationsRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListRemoteOperationsRequest._();
  @$core.override
  ListRemoteOperationsRequest createEmptyInstance() =>
      ListRemoteOperationsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListRemoteOperationsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListRemoteOperationsRequest>(
          ListRemoteOperationsRequest.$_createMessage);
  static ListRemoteOperationsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);
}

class ListRemoteOperationsResponse extends $pb.GeneratedMessage {
  factory ListRemoteOperationsResponse({
    $core.Iterable<McpRemoteOperation>? operations,
  }) {
    final result = ListRemoteOperationsResponse._();
    if (operations != null) result.operations.addAll(operations);
    return result;
  }

  ListRemoteOperationsResponse._();

  factory ListRemoteOperationsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListRemoteOperationsResponse()..mergeFromBuffer(data, registry);
  factory ListRemoteOperationsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListRemoteOperationsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListRemoteOperationsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListRemoteOperationsResponse.$_createMessage)
    ..pPM<McpRemoteOperation>(1, _omitFieldNames ? '' : 'operations',
        subBuilder: McpRemoteOperation.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListRemoteOperationsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListRemoteOperationsResponse copyWith(
          void Function(ListRemoteOperationsResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListRemoteOperationsResponse))
          as ListRemoteOperationsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListRemoteOperationsResponse() / ListRemoteOperationsResponse.new instead')
  static ListRemoteOperationsResponse create() =>
      ListRemoteOperationsResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListRemoteOperationsResponse._();
  @$core.override
  ListRemoteOperationsResponse createEmptyInstance() =>
      ListRemoteOperationsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListRemoteOperationsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListRemoteOperationsResponse>(
          ListRemoteOperationsResponse.$_createMessage);
  static ListRemoteOperationsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<McpRemoteOperation> get operations => $_getList(0);
}

class GetRemoteOperationRequest extends $pb.GeneratedMessage {
  factory GetRemoteOperationRequest({
    $core.String? operationId,
  }) {
    final result = GetRemoteOperationRequest._();
    if (operationId != null) result.operationId = operationId;
    return result;
  }

  GetRemoteOperationRequest._();

  factory GetRemoteOperationRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetRemoteOperationRequest()..mergeFromBuffer(data, registry);
  factory GetRemoteOperationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetRemoteOperationRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetRemoteOperationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetRemoteOperationRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'operationId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetRemoteOperationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetRemoteOperationRequest copyWith(
          void Function(GetRemoteOperationRequest) updates) =>
      super.copyWith((message) => updates(message as GetRemoteOperationRequest))
          as GetRemoteOperationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetRemoteOperationRequest() / GetRemoteOperationRequest.new instead')
  static GetRemoteOperationRequest create() => GetRemoteOperationRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetRemoteOperationRequest._();
  @$core.override
  GetRemoteOperationRequest createEmptyInstance() =>
      GetRemoteOperationRequest._();
  @$core.pragma('dart2js:noInline')
  static GetRemoteOperationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetRemoteOperationRequest>(
          GetRemoteOperationRequest.$_createMessage);
  static GetRemoteOperationRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get operationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set operationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasOperationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearOperationId() => $_clearField(1);
}

class CancelRemoteOperationRequest extends $pb.GeneratedMessage {
  factory CancelRemoteOperationRequest({
    $core.String? operationId,
  }) {
    final result = CancelRemoteOperationRequest._();
    if (operationId != null) result.operationId = operationId;
    return result;
  }

  CancelRemoteOperationRequest._();

  factory CancelRemoteOperationRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelRemoteOperationRequest()..mergeFromBuffer(data, registry);
  factory CancelRemoteOperationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelRemoteOperationRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CancelRemoteOperationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CancelRemoteOperationRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'operationId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelRemoteOperationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelRemoteOperationRequest copyWith(
          void Function(CancelRemoteOperationRequest) updates) =>
      super.copyWith(
              (message) => updates(message as CancelRemoteOperationRequest))
          as CancelRemoteOperationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CancelRemoteOperationRequest() / CancelRemoteOperationRequest.new instead')
  static CancelRemoteOperationRequest create() =>
      CancelRemoteOperationRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      CancelRemoteOperationRequest._();
  @$core.override
  CancelRemoteOperationRequest createEmptyInstance() =>
      CancelRemoteOperationRequest._();
  @$core.pragma('dart2js:noInline')
  static CancelRemoteOperationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CancelRemoteOperationRequest>(
          CancelRemoteOperationRequest.$_createMessage);
  static CancelRemoteOperationRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get operationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set operationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasOperationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearOperationId() => $_clearField(1);
}

class CancelRemoteOperationResponse extends $pb.GeneratedMessage {
  factory CancelRemoteOperationResponse({
    McpRemoteOperation? operation,
    $core.String? receiptSummary,
  }) {
    final result = CancelRemoteOperationResponse._();
    if (operation != null) result.operation = operation;
    if (receiptSummary != null) result.receiptSummary = receiptSummary;
    return result;
  }

  CancelRemoteOperationResponse._();

  factory CancelRemoteOperationResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelRemoteOperationResponse()..mergeFromBuffer(data, registry);
  factory CancelRemoteOperationResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelRemoteOperationResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CancelRemoteOperationResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CancelRemoteOperationResponse.$_createMessage)
    ..aOM<McpRemoteOperation>(1, _omitFieldNames ? '' : 'operation',
        subBuilder: McpRemoteOperation.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'receiptSummary')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelRemoteOperationResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelRemoteOperationResponse copyWith(
          void Function(CancelRemoteOperationResponse) updates) =>
      super.copyWith(
              (message) => updates(message as CancelRemoteOperationResponse))
          as CancelRemoteOperationResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CancelRemoteOperationResponse() / CancelRemoteOperationResponse.new instead')
  static CancelRemoteOperationResponse create() =>
      CancelRemoteOperationResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      CancelRemoteOperationResponse._();
  @$core.override
  CancelRemoteOperationResponse createEmptyInstance() =>
      CancelRemoteOperationResponse._();
  @$core.pragma('dart2js:noInline')
  static CancelRemoteOperationResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CancelRemoteOperationResponse>(
          CancelRemoteOperationResponse.$_createMessage);
  static CancelRemoteOperationResponse? _defaultInstance;

  @$pb.TagNumber(1)
  McpRemoteOperation get operation => $_getN(0);
  @$pb.TagNumber(1)
  set operation(McpRemoteOperation value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasOperation() => $_has(0);
  @$pb.TagNumber(1)
  void clearOperation() => $_clearField(1);
  @$pb.TagNumber(1)
  McpRemoteOperation ensureOperation() => $_ensure(0);

  /// Explicit orchestrator-authored receipt describing the cancellation outcome:
  /// confirmed, acknowledged (remote work may still complete), already terminal,
  /// uncertain, or suppressed due to authorization/credential revocation.
  @$pb.TagNumber(2)
  $core.String get receiptSummary => $_getSZ(1);
  @$pb.TagNumber(2)
  set receiptSummary($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasReceiptSummary() => $_has(1);
  @$pb.TagNumber(2)
  void clearReceiptSummary() => $_clearField(2);
}

class McpRequest extends $pb.GeneratedMessage {
  factory McpRequest({
    $core.String? serverName,
    $core.String? method,
    $1.Struct? params,
  }) {
    final result = McpRequest._();
    if (serverName != null) result.serverName = serverName;
    if (method != null) result.method = method;
    if (params != null) result.params = params;
    return result;
  }

  McpRequest._();

  factory McpRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpRequest()..mergeFromBuffer(data, registry);
  factory McpRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'McpRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: McpRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'serverName')
    ..aOS(2, _omitFieldNames ? '' : 'method')
    ..aOM<$1.Struct>(3, _omitFieldNames ? '' : 'params',
        subBuilder: $1.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpRequest copyWith(void Function(McpRequest) updates) =>
      super.copyWith((message) => updates(message as McpRequest)) as McpRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use McpRequest() / McpRequest.new instead')
  static McpRequest create() => McpRequest._();
  static $pb.GeneratedMessage $_createMessage() => McpRequest._();
  @$core.override
  McpRequest createEmptyInstance() => McpRequest._();
  @$core.pragma('dart2js:noInline')
  static McpRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<McpRequest>(McpRequest.$_createMessage);
  static McpRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get serverName => $_getSZ(0);
  @$pb.TagNumber(1)
  set serverName($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasServerName() => $_has(0);
  @$pb.TagNumber(1)
  void clearServerName() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get method => $_getSZ(1);
  @$pb.TagNumber(2)
  set method($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasMethod() => $_has(1);
  @$pb.TagNumber(2)
  void clearMethod() => $_clearField(2);

  @$pb.TagNumber(3)
  $1.Struct get params => $_getN(2);
  @$pb.TagNumber(3)
  set params($1.Struct value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasParams() => $_has(2);
  @$pb.TagNumber(3)
  void clearParams() => $_clearField(3);
  @$pb.TagNumber(3)
  $1.Struct ensureParams() => $_ensure(2);
}

class McpResult extends $pb.GeneratedMessage {
  factory McpResult({
    $1.Struct? result,
  }) {
    final result$ = McpResult._();
    if (result != null) result$.result = result;
    return result$;
  }

  McpResult._();

  factory McpResult.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpResult()..mergeFromBuffer(data, registry);
  factory McpResult.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      McpResult()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'McpResult',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: McpResult.$_createMessage)
    ..aOM<$1.Struct>(1, _omitFieldNames ? '' : 'result',
        subBuilder: $1.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpResult clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  McpResult copyWith(void Function(McpResult) updates) =>
      super.copyWith((message) => updates(message as McpResult)) as McpResult;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use McpResult() / McpResult.new instead')
  static McpResult create() => McpResult._();
  static $pb.GeneratedMessage $_createMessage() => McpResult._();
  @$core.override
  McpResult createEmptyInstance() => McpResult._();
  @$core.pragma('dart2js:noInline')
  static McpResult getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<McpResult>(McpResult.$_createMessage);
  static McpResult? _defaultInstance;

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

/// One read-only curated MCP server manifest entry (CON-REG-001).
/// Registry presence is never trust: importing registers the server disabled
/// with zero stored credentials and approval-required tool policies.
class CuratedMcpCatalogEntry extends $pb.GeneratedMessage {
  factory CuratedMcpCatalogEntry({
    $core.String? entryId,
    $core.String? namespace,
    $core.String? name,
    $core.String? displayName,
    $core.String? description,
    $core.String? category,
    $core.String? version,
    $core.String? sha256,
    $core.String? sourceUrl,
    $core.String? homepageUrl,
    $core.String? license,
    McpServerTier? tier,
    $core.String? endpointUrl,
    $core.String? authHint,
    $core.Iterable<$core.String>? capabilities,
    $core.String? trustNote,
    $core.String? sourceOrigin,
    $core.bool? alreadyRegistered,
  }) {
    final result = CuratedMcpCatalogEntry._();
    if (entryId != null) result.entryId = entryId;
    if (namespace != null) result.namespace = namespace;
    if (name != null) result.name = name;
    if (displayName != null) result.displayName = displayName;
    if (description != null) result.description = description;
    if (category != null) result.category = category;
    if (version != null) result.version = version;
    if (sha256 != null) result.sha256 = sha256;
    if (sourceUrl != null) result.sourceUrl = sourceUrl;
    if (homepageUrl != null) result.homepageUrl = homepageUrl;
    if (license != null) result.license = license;
    if (tier != null) result.tier = tier;
    if (endpointUrl != null) result.endpointUrl = endpointUrl;
    if (authHint != null) result.authHint = authHint;
    if (capabilities != null) result.capabilities.addAll(capabilities);
    if (trustNote != null) result.trustNote = trustNote;
    if (sourceOrigin != null) result.sourceOrigin = sourceOrigin;
    if (alreadyRegistered != null) result.alreadyRegistered = alreadyRegistered;
    return result;
  }

  CuratedMcpCatalogEntry._();

  factory CuratedMcpCatalogEntry.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CuratedMcpCatalogEntry()..mergeFromBuffer(data, registry);
  factory CuratedMcpCatalogEntry.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CuratedMcpCatalogEntry()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CuratedMcpCatalogEntry',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CuratedMcpCatalogEntry.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'entryId')
    ..aOS(2, _omitFieldNames ? '' : 'namespace')
    ..aOS(3, _omitFieldNames ? '' : 'name')
    ..aOS(4, _omitFieldNames ? '' : 'displayName')
    ..aOS(5, _omitFieldNames ? '' : 'description')
    ..aOS(6, _omitFieldNames ? '' : 'category')
    ..aOS(7, _omitFieldNames ? '' : 'version')
    ..aOS(8, _omitFieldNames ? '' : 'sha256')
    ..aOS(9, _omitFieldNames ? '' : 'sourceUrl')
    ..aOS(10, _omitFieldNames ? '' : 'homepageUrl')
    ..aOS(11, _omitFieldNames ? '' : 'license')
    ..aE<McpServerTier>(12, _omitFieldNames ? '' : 'tier',
        enumValues: McpServerTier.values)
    ..aOS(13, _omitFieldNames ? '' : 'endpointUrl')
    ..aOS(14, _omitFieldNames ? '' : 'authHint')
    ..pPS(15, _omitFieldNames ? '' : 'capabilities')
    ..aOS(16, _omitFieldNames ? '' : 'trustNote')
    ..aOS(17, _omitFieldNames ? '' : 'sourceOrigin')
    ..aOB(18, _omitFieldNames ? '' : 'alreadyRegistered')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CuratedMcpCatalogEntry clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CuratedMcpCatalogEntry copyWith(
          void Function(CuratedMcpCatalogEntry) updates) =>
      super.copyWith((message) => updates(message as CuratedMcpCatalogEntry))
          as CuratedMcpCatalogEntry;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CuratedMcpCatalogEntry() / CuratedMcpCatalogEntry.new instead')
  static CuratedMcpCatalogEntry create() => CuratedMcpCatalogEntry._();
  static $pb.GeneratedMessage $_createMessage() => CuratedMcpCatalogEntry._();
  @$core.override
  CuratedMcpCatalogEntry createEmptyInstance() => CuratedMcpCatalogEntry._();
  @$core.pragma('dart2js:noInline')
  static CuratedMcpCatalogEntry getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CuratedMcpCatalogEntry>(
          CuratedMcpCatalogEntry.$_createMessage);
  static CuratedMcpCatalogEntry? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get entryId => $_getSZ(0);
  @$pb.TagNumber(1)
  set entryId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasEntryId() => $_has(0);
  @$pb.TagNumber(1)
  void clearEntryId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get namespace => $_getSZ(1);
  @$pb.TagNumber(2)
  set namespace($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasNamespace() => $_has(1);
  @$pb.TagNumber(2)
  void clearNamespace() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get name => $_getSZ(2);
  @$pb.TagNumber(3)
  set name($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasName() => $_has(2);
  @$pb.TagNumber(3)
  void clearName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get displayName => $_getSZ(3);
  @$pb.TagNumber(4)
  set displayName($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasDisplayName() => $_has(3);
  @$pb.TagNumber(4)
  void clearDisplayName() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get description => $_getSZ(4);
  @$pb.TagNumber(5)
  set description($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasDescription() => $_has(4);
  @$pb.TagNumber(5)
  void clearDescription() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get category => $_getSZ(5);
  @$pb.TagNumber(6)
  set category($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasCategory() => $_has(5);
  @$pb.TagNumber(6)
  void clearCategory() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get version => $_getSZ(6);
  @$pb.TagNumber(7)
  set version($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasVersion() => $_has(6);
  @$pb.TagNumber(7)
  void clearVersion() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get sha256 => $_getSZ(7);
  @$pb.TagNumber(8)
  set sha256($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasSha256() => $_has(7);
  @$pb.TagNumber(8)
  void clearSha256() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get sourceUrl => $_getSZ(8);
  @$pb.TagNumber(9)
  set sourceUrl($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasSourceUrl() => $_has(8);
  @$pb.TagNumber(9)
  void clearSourceUrl() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get homepageUrl => $_getSZ(9);
  @$pb.TagNumber(10)
  set homepageUrl($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasHomepageUrl() => $_has(9);
  @$pb.TagNumber(10)
  void clearHomepageUrl() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.String get license => $_getSZ(10);
  @$pb.TagNumber(11)
  set license($core.String value) => $_setString(10, value);
  @$pb.TagNumber(11)
  $core.bool hasLicense() => $_has(10);
  @$pb.TagNumber(11)
  void clearLicense() => $_clearField(11);

  @$pb.TagNumber(12)
  McpServerTier get tier => $_getN(11);
  @$pb.TagNumber(12)
  set tier(McpServerTier value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasTier() => $_has(11);
  @$pb.TagNumber(12)
  void clearTier() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.String get endpointUrl => $_getSZ(12);
  @$pb.TagNumber(13)
  set endpointUrl($core.String value) => $_setString(12, value);
  @$pb.TagNumber(13)
  $core.bool hasEndpointUrl() => $_has(12);
  @$pb.TagNumber(13)
  void clearEndpointUrl() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.String get authHint => $_getSZ(13);
  @$pb.TagNumber(14)
  set authHint($core.String value) => $_setString(13, value);
  @$pb.TagNumber(14)
  $core.bool hasAuthHint() => $_has(13);
  @$pb.TagNumber(14)
  void clearAuthHint() => $_clearField(14);

  @$pb.TagNumber(15)
  $pb.PbList<$core.String> get capabilities => $_getList(14);

  @$pb.TagNumber(16)
  $core.String get trustNote => $_getSZ(15);
  @$pb.TagNumber(16)
  set trustNote($core.String value) => $_setString(15, value);
  @$pb.TagNumber(16)
  $core.bool hasTrustNote() => $_has(15);
  @$pb.TagNumber(16)
  void clearTrustNote() => $_clearField(16);

  @$pb.TagNumber(17)
  $core.String get sourceOrigin => $_getSZ(16);
  @$pb.TagNumber(17)
  set sourceOrigin($core.String value) => $_setString(16, value);
  @$pb.TagNumber(17)
  $core.bool hasSourceOrigin() => $_has(16);
  @$pb.TagNumber(17)
  void clearSourceOrigin() => $_clearField(17);

  @$pb.TagNumber(18)
  $core.bool get alreadyRegistered => $_getBF(17);
  @$pb.TagNumber(18)
  set alreadyRegistered($core.bool value) => $_setBool(17, value);
  @$pb.TagNumber(18)
  $core.bool hasAlreadyRegistered() => $_has(17);
  @$pb.TagNumber(18)
  void clearAlreadyRegistered() => $_clearField(18);
}

class ListCuratedMcpCatalogRequest extends $pb.GeneratedMessage {
  factory ListCuratedMcpCatalogRequest({
    $core.String? query,
    $core.String? namespace,
  }) {
    final result = ListCuratedMcpCatalogRequest._();
    if (query != null) result.query = query;
    if (namespace != null) result.namespace = namespace;
    return result;
  }

  ListCuratedMcpCatalogRequest._();

  factory ListCuratedMcpCatalogRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListCuratedMcpCatalogRequest()..mergeFromBuffer(data, registry);
  factory ListCuratedMcpCatalogRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListCuratedMcpCatalogRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListCuratedMcpCatalogRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListCuratedMcpCatalogRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'query')
    ..aOS(2, _omitFieldNames ? '' : 'namespace')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListCuratedMcpCatalogRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListCuratedMcpCatalogRequest copyWith(
          void Function(ListCuratedMcpCatalogRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListCuratedMcpCatalogRequest))
          as ListCuratedMcpCatalogRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListCuratedMcpCatalogRequest() / ListCuratedMcpCatalogRequest.new instead')
  static ListCuratedMcpCatalogRequest create() =>
      ListCuratedMcpCatalogRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListCuratedMcpCatalogRequest._();
  @$core.override
  ListCuratedMcpCatalogRequest createEmptyInstance() =>
      ListCuratedMcpCatalogRequest._();
  @$core.pragma('dart2js:noInline')
  static ListCuratedMcpCatalogRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListCuratedMcpCatalogRequest>(
          ListCuratedMcpCatalogRequest.$_createMessage);
  static ListCuratedMcpCatalogRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get query => $_getSZ(0);
  @$pb.TagNumber(1)
  set query($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasQuery() => $_has(0);
  @$pb.TagNumber(1)
  void clearQuery() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get namespace => $_getSZ(1);
  @$pb.TagNumber(2)
  set namespace($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasNamespace() => $_has(1);
  @$pb.TagNumber(2)
  void clearNamespace() => $_clearField(2);
}

class ListCuratedMcpCatalogResponse extends $pb.GeneratedMessage {
  factory ListCuratedMcpCatalogResponse({
    $core.Iterable<CuratedMcpCatalogEntry>? entries,
    $core.String? catalogVersion,
    $core.String? manifestSha256,
    $core.String? refreshedAt,
    $core.String? refreshPolicy,
    $core.Iterable<$core.String>? warnings,
  }) {
    final result = ListCuratedMcpCatalogResponse._();
    if (entries != null) result.entries.addAll(entries);
    if (catalogVersion != null) result.catalogVersion = catalogVersion;
    if (manifestSha256 != null) result.manifestSha256 = manifestSha256;
    if (refreshedAt != null) result.refreshedAt = refreshedAt;
    if (refreshPolicy != null) result.refreshPolicy = refreshPolicy;
    if (warnings != null) result.warnings.addAll(warnings);
    return result;
  }

  ListCuratedMcpCatalogResponse._();

  factory ListCuratedMcpCatalogResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListCuratedMcpCatalogResponse()..mergeFromBuffer(data, registry);
  factory ListCuratedMcpCatalogResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListCuratedMcpCatalogResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListCuratedMcpCatalogResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListCuratedMcpCatalogResponse.$_createMessage)
    ..pPM<CuratedMcpCatalogEntry>(1, _omitFieldNames ? '' : 'entries',
        subBuilder: CuratedMcpCatalogEntry.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'catalogVersion')
    ..aOS(3, _omitFieldNames ? '' : 'manifestSha256')
    ..aOS(4, _omitFieldNames ? '' : 'refreshedAt')
    ..aOS(5, _omitFieldNames ? '' : 'refreshPolicy')
    ..pPS(6, _omitFieldNames ? '' : 'warnings')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListCuratedMcpCatalogResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListCuratedMcpCatalogResponse copyWith(
          void Function(ListCuratedMcpCatalogResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListCuratedMcpCatalogResponse))
          as ListCuratedMcpCatalogResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListCuratedMcpCatalogResponse() / ListCuratedMcpCatalogResponse.new instead')
  static ListCuratedMcpCatalogResponse create() =>
      ListCuratedMcpCatalogResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListCuratedMcpCatalogResponse._();
  @$core.override
  ListCuratedMcpCatalogResponse createEmptyInstance() =>
      ListCuratedMcpCatalogResponse._();
  @$core.pragma('dart2js:noInline')
  static ListCuratedMcpCatalogResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListCuratedMcpCatalogResponse>(
          ListCuratedMcpCatalogResponse.$_createMessage);
  static ListCuratedMcpCatalogResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<CuratedMcpCatalogEntry> get entries => $_getList(0);

  @$pb.TagNumber(2)
  $core.String get catalogVersion => $_getSZ(1);
  @$pb.TagNumber(2)
  set catalogVersion($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCatalogVersion() => $_has(1);
  @$pb.TagNumber(2)
  void clearCatalogVersion() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get manifestSha256 => $_getSZ(2);
  @$pb.TagNumber(3)
  set manifestSha256($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasManifestSha256() => $_has(2);
  @$pb.TagNumber(3)
  void clearManifestSha256() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get refreshedAt => $_getSZ(3);
  @$pb.TagNumber(4)
  set refreshedAt($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRefreshedAt() => $_has(3);
  @$pb.TagNumber(4)
  void clearRefreshedAt() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get refreshPolicy => $_getSZ(4);
  @$pb.TagNumber(5)
  set refreshPolicy($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasRefreshPolicy() => $_has(4);
  @$pb.TagNumber(5)
  void clearRefreshPolicy() => $_clearField(5);

  @$pb.TagNumber(6)
  $pb.PbList<$core.String> get warnings => $_getList(5);
}

class ImportCuratedMcpServerRequest extends $pb.GeneratedMessage {
  factory ImportCuratedMcpServerRequest({
    $core.String? entryId,
    $core.String? expectedSha256,
    $core.String? overrideName,
    $core.String? overrideUrl,
  }) {
    final result = ImportCuratedMcpServerRequest._();
    if (entryId != null) result.entryId = entryId;
    if (expectedSha256 != null) result.expectedSha256 = expectedSha256;
    if (overrideName != null) result.overrideName = overrideName;
    if (overrideUrl != null) result.overrideUrl = overrideUrl;
    return result;
  }

  ImportCuratedMcpServerRequest._();

  factory ImportCuratedMcpServerRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ImportCuratedMcpServerRequest()..mergeFromBuffer(data, registry);
  factory ImportCuratedMcpServerRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ImportCuratedMcpServerRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ImportCuratedMcpServerRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ImportCuratedMcpServerRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'entryId')
    ..aOS(2, _omitFieldNames ? '' : 'expectedSha256')
    ..aOS(3, _omitFieldNames ? '' : 'overrideName')
    ..aOS(4, _omitFieldNames ? '' : 'overrideUrl')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ImportCuratedMcpServerRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ImportCuratedMcpServerRequest copyWith(
          void Function(ImportCuratedMcpServerRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ImportCuratedMcpServerRequest))
          as ImportCuratedMcpServerRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ImportCuratedMcpServerRequest() / ImportCuratedMcpServerRequest.new instead')
  static ImportCuratedMcpServerRequest create() =>
      ImportCuratedMcpServerRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ImportCuratedMcpServerRequest._();
  @$core.override
  ImportCuratedMcpServerRequest createEmptyInstance() =>
      ImportCuratedMcpServerRequest._();
  @$core.pragma('dart2js:noInline')
  static ImportCuratedMcpServerRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ImportCuratedMcpServerRequest>(
          ImportCuratedMcpServerRequest.$_createMessage);
  static ImportCuratedMcpServerRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get entryId => $_getSZ(0);
  @$pb.TagNumber(1)
  set entryId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasEntryId() => $_has(0);
  @$pb.TagNumber(1)
  void clearEntryId() => $_clearField(1);

  /// Must match CuratedMcpCatalogEntry.sha256 from discovery review.
  @$pb.TagNumber(2)
  $core.String get expectedSha256 => $_getSZ(1);
  @$pb.TagNumber(2)
  set expectedSha256($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasExpectedSha256() => $_has(1);
  @$pb.TagNumber(2)
  void clearExpectedSha256() => $_clearField(2);

  /// Optional override for the registered server name.
  @$pb.TagNumber(3)
  $core.String get overrideName => $_getSZ(2);
  @$pb.TagNumber(3)
  set overrideName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasOverrideName() => $_has(2);
  @$pb.TagNumber(3)
  void clearOverrideName() => $_clearField(3);

  /// Optional override endpoint URL; validated through McpRegistryService URL
  /// hardening exactly like RegisterMcpServer.
  @$pb.TagNumber(4)
  $core.String get overrideUrl => $_getSZ(3);
  @$pb.TagNumber(4)
  set overrideUrl($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasOverrideUrl() => $_has(3);
  @$pb.TagNumber(4)
  void clearOverrideUrl() => $_clearField(4);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
