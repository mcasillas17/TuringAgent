// This is a generated file - do not edit.
//
// Generated from turing/v1/inbound_mcp.proto.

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

import 'inbound_mcp.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'inbound_mcp.pbenum.dart';

/// Metadata for a paired inbound MCP client. Never contains the raw bearer
/// token, OAuth client secret, or their stored SHA-256 digests.
class InboundMcpClient extends $pb.GeneratedMessage {
  factory InboundMcpClient({
    $core.String? clientId,
    $core.String? name,
    $core.String? tokenHint,
    $core.Iterable<InboundMcpScope>? scopes,
    $core.Iterable<$core.String>? allowedSessionIds,
    InboundMcpClientStatus? status,
    $1.Timestamp? createdAt,
    $1.Timestamp? updatedAt,
    $1.Timestamp? revokedAt,
    $1.Timestamp? lastUsedAt,
    $core.int? activeSubscriptionCount,
    InboundMcpAuthMode? authMode,
    $core.Iterable<$core.String>? redirectUris,
    $core.bool? egressGranted,
    $core.int? maxResponseBytes,
    $core.Iterable<$core.String>? allowedTools,
    $core.String? hostProfile,
  }) {
    final result = InboundMcpClient._();
    if (clientId != null) result.clientId = clientId;
    if (name != null) result.name = name;
    if (tokenHint != null) result.tokenHint = tokenHint;
    if (scopes != null) result.scopes.addAll(scopes);
    if (allowedSessionIds != null)
      result.allowedSessionIds.addAll(allowedSessionIds);
    if (status != null) result.status = status;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    if (revokedAt != null) result.revokedAt = revokedAt;
    if (lastUsedAt != null) result.lastUsedAt = lastUsedAt;
    if (activeSubscriptionCount != null)
      result.activeSubscriptionCount = activeSubscriptionCount;
    if (authMode != null) result.authMode = authMode;
    if (redirectUris != null) result.redirectUris.addAll(redirectUris);
    if (egressGranted != null) result.egressGranted = egressGranted;
    if (maxResponseBytes != null) result.maxResponseBytes = maxResponseBytes;
    if (allowedTools != null) result.allowedTools.addAll(allowedTools);
    if (hostProfile != null) result.hostProfile = hostProfile;
    return result;
  }

  InboundMcpClient._();

  factory InboundMcpClient.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InboundMcpClient()..mergeFromBuffer(data, registry);
  factory InboundMcpClient.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InboundMcpClient()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'InboundMcpClient',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: InboundMcpClient.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'clientId')
    ..aOS(2, _omitFieldNames ? '' : 'name')
    ..aOS(3, _omitFieldNames ? '' : 'tokenHint')
    ..pc<InboundMcpScope>(
        4, _omitFieldNames ? '' : 'scopes', $pb.PbFieldType.KE,
        valueOf: InboundMcpScope.valueOf,
        enumValues: InboundMcpScope.values,
        defaultEnumValue: InboundMcpScope.INBOUND_MCP_SCOPE_UNSPECIFIED)
    ..pPS(5, _omitFieldNames ? '' : 'allowedSessionIds')
    ..aE<InboundMcpClientStatus>(6, _omitFieldNames ? '' : 'status',
        enumValues: InboundMcpClientStatus.values)
    ..aOM<$1.Timestamp>(7, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(8, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(9, _omitFieldNames ? '' : 'revokedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(10, _omitFieldNames ? '' : 'lastUsedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aI(11, _omitFieldNames ? '' : 'activeSubscriptionCount')
    ..aE<InboundMcpAuthMode>(12, _omitFieldNames ? '' : 'authMode',
        enumValues: InboundMcpAuthMode.values)
    ..pPS(13, _omitFieldNames ? '' : 'redirectUris')
    ..aOB(14, _omitFieldNames ? '' : 'egressGranted')
    ..aI(15, _omitFieldNames ? '' : 'maxResponseBytes')
    ..pPS(16, _omitFieldNames ? '' : 'allowedTools')
    ..aOS(17, _omitFieldNames ? '' : 'hostProfile')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InboundMcpClient clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InboundMcpClient copyWith(void Function(InboundMcpClient) updates) =>
      super.copyWith((message) => updates(message as InboundMcpClient))
          as InboundMcpClient;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use InboundMcpClient() / InboundMcpClient.new instead')
  static InboundMcpClient create() => InboundMcpClient._();
  static $pb.GeneratedMessage $_createMessage() => InboundMcpClient._();
  @$core.override
  InboundMcpClient createEmptyInstance() => InboundMcpClient._();
  @$core.pragma('dart2js:noInline')
  static InboundMcpClient getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<InboundMcpClient>(
          InboundMcpClient.$_createMessage);
  static InboundMcpClient? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get clientId => $_getSZ(0);
  @$pb.TagNumber(1)
  set clientId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasClientId() => $_has(0);
  @$pb.TagNumber(1)
  void clearClientId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get name => $_getSZ(1);
  @$pb.TagNumber(2)
  set name($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasName() => $_has(1);
  @$pb.TagNumber(2)
  void clearName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get tokenHint => $_getSZ(2);
  @$pb.TagNumber(3)
  set tokenHint($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTokenHint() => $_has(2);
  @$pb.TagNumber(3)
  void clearTokenHint() => $_clearField(3);

  @$pb.TagNumber(4)
  $pb.PbList<InboundMcpScope> get scopes => $_getList(3);

  @$pb.TagNumber(5)
  $pb.PbList<$core.String> get allowedSessionIds => $_getList(4);

  @$pb.TagNumber(6)
  InboundMcpClientStatus get status => $_getN(5);
  @$pb.TagNumber(6)
  set status(InboundMcpClientStatus value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasStatus() => $_has(5);
  @$pb.TagNumber(6)
  void clearStatus() => $_clearField(6);

  @$pb.TagNumber(7)
  $1.Timestamp get createdAt => $_getN(6);
  @$pb.TagNumber(7)
  set createdAt($1.Timestamp value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasCreatedAt() => $_has(6);
  @$pb.TagNumber(7)
  void clearCreatedAt() => $_clearField(7);
  @$pb.TagNumber(7)
  $1.Timestamp ensureCreatedAt() => $_ensure(6);

  @$pb.TagNumber(8)
  $1.Timestamp get updatedAt => $_getN(7);
  @$pb.TagNumber(8)
  set updatedAt($1.Timestamp value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasUpdatedAt() => $_has(7);
  @$pb.TagNumber(8)
  void clearUpdatedAt() => $_clearField(8);
  @$pb.TagNumber(8)
  $1.Timestamp ensureUpdatedAt() => $_ensure(7);

  @$pb.TagNumber(9)
  $1.Timestamp get revokedAt => $_getN(8);
  @$pb.TagNumber(9)
  set revokedAt($1.Timestamp value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasRevokedAt() => $_has(8);
  @$pb.TagNumber(9)
  void clearRevokedAt() => $_clearField(9);
  @$pb.TagNumber(9)
  $1.Timestamp ensureRevokedAt() => $_ensure(8);

  @$pb.TagNumber(10)
  $1.Timestamp get lastUsedAt => $_getN(9);
  @$pb.TagNumber(10)
  set lastUsedAt($1.Timestamp value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasLastUsedAt() => $_has(9);
  @$pb.TagNumber(10)
  void clearLastUsedAt() => $_clearField(10);
  @$pb.TagNumber(10)
  $1.Timestamp ensureLastUsedAt() => $_ensure(9);

  @$pb.TagNumber(11)
  $core.int get activeSubscriptionCount => $_getIZ(10);
  @$pb.TagNumber(11)
  set activeSubscriptionCount($core.int value) => $_setSignedInt32(10, value);
  @$pb.TagNumber(11)
  $core.bool hasActiveSubscriptionCount() => $_has(10);
  @$pb.TagNumber(11)
  void clearActiveSubscriptionCount() => $_clearField(11);

  @$pb.TagNumber(12)
  InboundMcpAuthMode get authMode => $_getN(11);
  @$pb.TagNumber(12)
  set authMode(InboundMcpAuthMode value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasAuthMode() => $_has(11);
  @$pb.TagNumber(12)
  void clearAuthMode() => $_clearField(12);

  @$pb.TagNumber(13)
  $pb.PbList<$core.String> get redirectUris => $_getList(12);

  @$pb.TagNumber(14)
  $core.bool get egressGranted => $_getBF(13);
  @$pb.TagNumber(14)
  set egressGranted($core.bool value) => $_setBool(13, value);
  @$pb.TagNumber(14)
  $core.bool hasEgressGranted() => $_has(13);
  @$pb.TagNumber(14)
  void clearEgressGranted() => $_clearField(14);

  @$pb.TagNumber(15)
  $core.int get maxResponseBytes => $_getIZ(14);
  @$pb.TagNumber(15)
  set maxResponseBytes($core.int value) => $_setSignedInt32(14, value);
  @$pb.TagNumber(15)
  $core.bool hasMaxResponseBytes() => $_has(14);
  @$pb.TagNumber(15)
  void clearMaxResponseBytes() => $_clearField(15);

  @$pb.TagNumber(16)
  $pb.PbList<$core.String> get allowedTools => $_getList(15);

  @$pb.TagNumber(17)
  $core.String get hostProfile => $_getSZ(16);
  @$pb.TagNumber(17)
  set hostProfile($core.String value) => $_setString(16, value);
  @$pb.TagNumber(17)
  $core.bool hasHostProfile() => $_has(16);
  @$pb.TagNumber(17)
  void clearHostProfile() => $_clearField(17);
}

/// Metadata for a pending or decided OAuth 2.1 + PKCE authorization request.
class InboundMcpOAuthRequest extends $pb.GeneratedMessage {
  factory InboundMcpOAuthRequest({
    $core.String? requestId,
    $core.String? clientId,
    $core.String? clientName,
    $core.String? redirectUri,
    $core.Iterable<InboundMcpScope>? requestedScopes,
    $core.Iterable<InboundMcpScope>? approvedScopes,
    $core.String? resource,
    InboundMcpOAuthRequestStatus? status,
    $1.Timestamp? expiresAt,
    $1.Timestamp? decidedAt,
    $1.Timestamp? createdAt,
  }) {
    final result = InboundMcpOAuthRequest._();
    if (requestId != null) result.requestId = requestId;
    if (clientId != null) result.clientId = clientId;
    if (clientName != null) result.clientName = clientName;
    if (redirectUri != null) result.redirectUri = redirectUri;
    if (requestedScopes != null) result.requestedScopes.addAll(requestedScopes);
    if (approvedScopes != null) result.approvedScopes.addAll(approvedScopes);
    if (resource != null) result.resource = resource;
    if (status != null) result.status = status;
    if (expiresAt != null) result.expiresAt = expiresAt;
    if (decidedAt != null) result.decidedAt = decidedAt;
    if (createdAt != null) result.createdAt = createdAt;
    return result;
  }

  InboundMcpOAuthRequest._();

  factory InboundMcpOAuthRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InboundMcpOAuthRequest()..mergeFromBuffer(data, registry);
  factory InboundMcpOAuthRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InboundMcpOAuthRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'InboundMcpOAuthRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: InboundMcpOAuthRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'requestId')
    ..aOS(2, _omitFieldNames ? '' : 'clientId')
    ..aOS(3, _omitFieldNames ? '' : 'clientName')
    ..aOS(4, _omitFieldNames ? '' : 'redirectUri')
    ..pc<InboundMcpScope>(
        5, _omitFieldNames ? '' : 'requestedScopes', $pb.PbFieldType.KE,
        valueOf: InboundMcpScope.valueOf,
        enumValues: InboundMcpScope.values,
        defaultEnumValue: InboundMcpScope.INBOUND_MCP_SCOPE_UNSPECIFIED)
    ..pc<InboundMcpScope>(
        6, _omitFieldNames ? '' : 'approvedScopes', $pb.PbFieldType.KE,
        valueOf: InboundMcpScope.valueOf,
        enumValues: InboundMcpScope.values,
        defaultEnumValue: InboundMcpScope.INBOUND_MCP_SCOPE_UNSPECIFIED)
    ..aOS(7, _omitFieldNames ? '' : 'resource')
    ..aE<InboundMcpOAuthRequestStatus>(8, _omitFieldNames ? '' : 'status',
        enumValues: InboundMcpOAuthRequestStatus.values)
    ..aOM<$1.Timestamp>(9, _omitFieldNames ? '' : 'expiresAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(10, _omitFieldNames ? '' : 'decidedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(11, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InboundMcpOAuthRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InboundMcpOAuthRequest copyWith(
          void Function(InboundMcpOAuthRequest) updates) =>
      super.copyWith((message) => updates(message as InboundMcpOAuthRequest))
          as InboundMcpOAuthRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use InboundMcpOAuthRequest() / InboundMcpOAuthRequest.new instead')
  static InboundMcpOAuthRequest create() => InboundMcpOAuthRequest._();
  static $pb.GeneratedMessage $_createMessage() => InboundMcpOAuthRequest._();
  @$core.override
  InboundMcpOAuthRequest createEmptyInstance() => InboundMcpOAuthRequest._();
  @$core.pragma('dart2js:noInline')
  static InboundMcpOAuthRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<InboundMcpOAuthRequest>(
          InboundMcpOAuthRequest.$_createMessage);
  static InboundMcpOAuthRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get requestId => $_getSZ(0);
  @$pb.TagNumber(1)
  set requestId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRequestId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRequestId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get clientId => $_getSZ(1);
  @$pb.TagNumber(2)
  set clientId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasClientId() => $_has(1);
  @$pb.TagNumber(2)
  void clearClientId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get clientName => $_getSZ(2);
  @$pb.TagNumber(3)
  set clientName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasClientName() => $_has(2);
  @$pb.TagNumber(3)
  void clearClientName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get redirectUri => $_getSZ(3);
  @$pb.TagNumber(4)
  set redirectUri($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRedirectUri() => $_has(3);
  @$pb.TagNumber(4)
  void clearRedirectUri() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<InboundMcpScope> get requestedScopes => $_getList(4);

  @$pb.TagNumber(6)
  $pb.PbList<InboundMcpScope> get approvedScopes => $_getList(5);

  @$pb.TagNumber(7)
  $core.String get resource => $_getSZ(6);
  @$pb.TagNumber(7)
  set resource($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasResource() => $_has(6);
  @$pb.TagNumber(7)
  void clearResource() => $_clearField(7);

  @$pb.TagNumber(8)
  InboundMcpOAuthRequestStatus get status => $_getN(7);
  @$pb.TagNumber(8)
  set status(InboundMcpOAuthRequestStatus value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasStatus() => $_has(7);
  @$pb.TagNumber(8)
  void clearStatus() => $_clearField(8);

  @$pb.TagNumber(9)
  $1.Timestamp get expiresAt => $_getN(8);
  @$pb.TagNumber(9)
  set expiresAt($1.Timestamp value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasExpiresAt() => $_has(8);
  @$pb.TagNumber(9)
  void clearExpiresAt() => $_clearField(9);
  @$pb.TagNumber(9)
  $1.Timestamp ensureExpiresAt() => $_ensure(8);

  @$pb.TagNumber(10)
  $1.Timestamp get decidedAt => $_getN(9);
  @$pb.TagNumber(10)
  set decidedAt($1.Timestamp value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasDecidedAt() => $_has(9);
  @$pb.TagNumber(10)
  void clearDecidedAt() => $_clearField(10);
  @$pb.TagNumber(10)
  $1.Timestamp ensureDecidedAt() => $_ensure(9);

  @$pb.TagNumber(11)
  $1.Timestamp get createdAt => $_getN(10);
  @$pb.TagNumber(11)
  set createdAt($1.Timestamp value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasCreatedAt() => $_has(10);
  @$pb.TagNumber(11)
  void clearCreatedAt() => $_clearField(11);
  @$pb.TagNumber(11)
  $1.Timestamp ensureCreatedAt() => $_ensure(10);
}

/// Metadata for a persisted MCP Events webhook subscription. Never contains the
/// signing secret.
class InboundMcpEventSubscription extends $pb.GeneratedMessage {
  factory InboundMcpEventSubscription({
    $core.String? subscriptionId,
    $core.String? clientId,
    $core.String? eventName,
    $core.String? callbackUrl,
    InboundMcpSubscriptionStatus? status,
    $1.Timestamp? expiresAt,
    $1.Timestamp? createdAt,
    $1.Timestamp? updatedAt,
  }) {
    final result = InboundMcpEventSubscription._();
    if (subscriptionId != null) result.subscriptionId = subscriptionId;
    if (clientId != null) result.clientId = clientId;
    if (eventName != null) result.eventName = eventName;
    if (callbackUrl != null) result.callbackUrl = callbackUrl;
    if (status != null) result.status = status;
    if (expiresAt != null) result.expiresAt = expiresAt;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    return result;
  }

  InboundMcpEventSubscription._();

  factory InboundMcpEventSubscription.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InboundMcpEventSubscription()..mergeFromBuffer(data, registry);
  factory InboundMcpEventSubscription.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InboundMcpEventSubscription()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'InboundMcpEventSubscription',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: InboundMcpEventSubscription.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'subscriptionId')
    ..aOS(2, _omitFieldNames ? '' : 'clientId')
    ..aOS(3, _omitFieldNames ? '' : 'eventName')
    ..aOS(4, _omitFieldNames ? '' : 'callbackUrl')
    ..aE<InboundMcpSubscriptionStatus>(5, _omitFieldNames ? '' : 'status',
        enumValues: InboundMcpSubscriptionStatus.values)
    ..aOM<$1.Timestamp>(6, _omitFieldNames ? '' : 'expiresAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(7, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(8, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InboundMcpEventSubscription clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InboundMcpEventSubscription copyWith(
          void Function(InboundMcpEventSubscription) updates) =>
      super.copyWith(
              (message) => updates(message as InboundMcpEventSubscription))
          as InboundMcpEventSubscription;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use InboundMcpEventSubscription() / InboundMcpEventSubscription.new instead')
  static InboundMcpEventSubscription create() =>
      InboundMcpEventSubscription._();
  static $pb.GeneratedMessage $_createMessage() =>
      InboundMcpEventSubscription._();
  @$core.override
  InboundMcpEventSubscription createEmptyInstance() =>
      InboundMcpEventSubscription._();
  @$core.pragma('dart2js:noInline')
  static InboundMcpEventSubscription getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<InboundMcpEventSubscription>(
          InboundMcpEventSubscription.$_createMessage);
  static InboundMcpEventSubscription? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get subscriptionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set subscriptionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSubscriptionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSubscriptionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get clientId => $_getSZ(1);
  @$pb.TagNumber(2)
  set clientId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasClientId() => $_has(1);
  @$pb.TagNumber(2)
  void clearClientId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get eventName => $_getSZ(2);
  @$pb.TagNumber(3)
  set eventName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasEventName() => $_has(2);
  @$pb.TagNumber(3)
  void clearEventName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get callbackUrl => $_getSZ(3);
  @$pb.TagNumber(4)
  set callbackUrl($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasCallbackUrl() => $_has(3);
  @$pb.TagNumber(4)
  void clearCallbackUrl() => $_clearField(4);

  @$pb.TagNumber(5)
  InboundMcpSubscriptionStatus get status => $_getN(4);
  @$pb.TagNumber(5)
  set status(InboundMcpSubscriptionStatus value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasStatus() => $_has(4);
  @$pb.TagNumber(5)
  void clearStatus() => $_clearField(5);

  @$pb.TagNumber(6)
  $1.Timestamp get expiresAt => $_getN(5);
  @$pb.TagNumber(6)
  set expiresAt($1.Timestamp value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasExpiresAt() => $_has(5);
  @$pb.TagNumber(6)
  void clearExpiresAt() => $_clearField(6);
  @$pb.TagNumber(6)
  $1.Timestamp ensureExpiresAt() => $_ensure(5);

  @$pb.TagNumber(7)
  $1.Timestamp get createdAt => $_getN(6);
  @$pb.TagNumber(7)
  set createdAt($1.Timestamp value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasCreatedAt() => $_has(6);
  @$pb.TagNumber(7)
  void clearCreatedAt() => $_clearField(7);
  @$pb.TagNumber(7)
  $1.Timestamp ensureCreatedAt() => $_ensure(6);

  @$pb.TagNumber(8)
  $1.Timestamp get updatedAt => $_getN(7);
  @$pb.TagNumber(8)
  set updatedAt($1.Timestamp value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasUpdatedAt() => $_has(7);
  @$pb.TagNumber(8)
  void clearUpdatedAt() => $_clearField(8);
  @$pb.TagNumber(8)
  $1.Timestamp ensureUpdatedAt() => $_ensure(7);
}

class CreateInboundMcpClientRequest extends $pb.GeneratedMessage {
  factory CreateInboundMcpClientRequest({
    $core.String? name,
    $core.Iterable<InboundMcpScope>? scopes,
    $core.Iterable<$core.String>? allowedSessionIds,
    $core.Iterable<$core.String>? redirectUris,
    $core.bool? egressGranted,
    $core.int? maxResponseBytes,
    $core.Iterable<$core.String>? allowedTools,
    $core.String? hostProfile,
  }) {
    final result = CreateInboundMcpClientRequest._();
    if (name != null) result.name = name;
    if (scopes != null) result.scopes.addAll(scopes);
    if (allowedSessionIds != null)
      result.allowedSessionIds.addAll(allowedSessionIds);
    if (redirectUris != null) result.redirectUris.addAll(redirectUris);
    if (egressGranted != null) result.egressGranted = egressGranted;
    if (maxResponseBytes != null) result.maxResponseBytes = maxResponseBytes;
    if (allowedTools != null) result.allowedTools.addAll(allowedTools);
    if (hostProfile != null) result.hostProfile = hostProfile;
    return result;
  }

  CreateInboundMcpClientRequest._();

  factory CreateInboundMcpClientRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateInboundMcpClientRequest()..mergeFromBuffer(data, registry);
  factory CreateInboundMcpClientRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateInboundMcpClientRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateInboundMcpClientRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CreateInboundMcpClientRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'name')
    ..pc<InboundMcpScope>(
        2, _omitFieldNames ? '' : 'scopes', $pb.PbFieldType.KE,
        valueOf: InboundMcpScope.valueOf,
        enumValues: InboundMcpScope.values,
        defaultEnumValue: InboundMcpScope.INBOUND_MCP_SCOPE_UNSPECIFIED)
    ..pPS(3, _omitFieldNames ? '' : 'allowedSessionIds')
    ..pPS(4, _omitFieldNames ? '' : 'redirectUris')
    ..aOB(5, _omitFieldNames ? '' : 'egressGranted')
    ..aI(6, _omitFieldNames ? '' : 'maxResponseBytes')
    ..pPS(7, _omitFieldNames ? '' : 'allowedTools')
    ..aOS(8, _omitFieldNames ? '' : 'hostProfile')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateInboundMcpClientRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateInboundMcpClientRequest copyWith(
          void Function(CreateInboundMcpClientRequest) updates) =>
      super.copyWith(
              (message) => updates(message as CreateInboundMcpClientRequest))
          as CreateInboundMcpClientRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CreateInboundMcpClientRequest() / CreateInboundMcpClientRequest.new instead')
  static CreateInboundMcpClientRequest create() =>
      CreateInboundMcpClientRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      CreateInboundMcpClientRequest._();
  @$core.override
  CreateInboundMcpClientRequest createEmptyInstance() =>
      CreateInboundMcpClientRequest._();
  @$core.pragma('dart2js:noInline')
  static CreateInboundMcpClientRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateInboundMcpClientRequest>(
          CreateInboundMcpClientRequest.$_createMessage);
  static CreateInboundMcpClientRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get name => $_getSZ(0);
  @$pb.TagNumber(1)
  set name($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasName() => $_has(0);
  @$pb.TagNumber(1)
  void clearName() => $_clearField(1);

  @$pb.TagNumber(2)
  $pb.PbList<InboundMcpScope> get scopes => $_getList(1);

  @$pb.TagNumber(3)
  $pb.PbList<$core.String> get allowedSessionIds => $_getList(2);

  @$pb.TagNumber(4)
  $pb.PbList<$core.String> get redirectUris => $_getList(3);

  @$pb.TagNumber(5)
  $core.bool get egressGranted => $_getBF(4);
  @$pb.TagNumber(5)
  set egressGranted($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasEgressGranted() => $_has(4);
  @$pb.TagNumber(5)
  void clearEgressGranted() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.int get maxResponseBytes => $_getIZ(5);
  @$pb.TagNumber(6)
  set maxResponseBytes($core.int value) => $_setSignedInt32(5, value);
  @$pb.TagNumber(6)
  $core.bool hasMaxResponseBytes() => $_has(5);
  @$pb.TagNumber(6)
  void clearMaxResponseBytes() => $_clearField(6);

  @$pb.TagNumber(7)
  $pb.PbList<$core.String> get allowedTools => $_getList(6);

  @$pb.TagNumber(8)
  $core.String get hostProfile => $_getSZ(7);
  @$pb.TagNumber(8)
  set hostProfile($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasHostProfile() => $_has(7);
  @$pb.TagNumber(8)
  void clearHostProfile() => $_clearField(8);
}

class CreateInboundMcpClientResponse extends $pb.GeneratedMessage {
  factory CreateInboundMcpClientResponse({
    InboundMcpClient? client,
    $core.String? bearerToken,
  }) {
    final result = CreateInboundMcpClientResponse._();
    if (client != null) result.client = client;
    if (bearerToken != null) result.bearerToken = bearerToken;
    return result;
  }

  CreateInboundMcpClientResponse._();

  factory CreateInboundMcpClientResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateInboundMcpClientResponse()..mergeFromBuffer(data, registry);
  factory CreateInboundMcpClientResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateInboundMcpClientResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateInboundMcpClientResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CreateInboundMcpClientResponse.$_createMessage)
    ..aOM<InboundMcpClient>(1, _omitFieldNames ? '' : 'client',
        subBuilder: InboundMcpClient.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'bearerToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateInboundMcpClientResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateInboundMcpClientResponse copyWith(
          void Function(CreateInboundMcpClientResponse) updates) =>
      super.copyWith(
              (message) => updates(message as CreateInboundMcpClientResponse))
          as CreateInboundMcpClientResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CreateInboundMcpClientResponse() / CreateInboundMcpClientResponse.new instead')
  static CreateInboundMcpClientResponse create() =>
      CreateInboundMcpClientResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      CreateInboundMcpClientResponse._();
  @$core.override
  CreateInboundMcpClientResponse createEmptyInstance() =>
      CreateInboundMcpClientResponse._();
  @$core.pragma('dart2js:noInline')
  static CreateInboundMcpClientResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateInboundMcpClientResponse>(
          CreateInboundMcpClientResponse.$_createMessage);
  static CreateInboundMcpClientResponse? _defaultInstance;

  @$pb.TagNumber(1)
  InboundMcpClient get client => $_getN(0);
  @$pb.TagNumber(1)
  set client(InboundMcpClient value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasClient() => $_has(0);
  @$pb.TagNumber(1)
  void clearClient() => $_clearField(1);
  @$pb.TagNumber(1)
  InboundMcpClient ensureClient() => $_ensure(0);

  /// Returned once at creation and never stored or retrievable again.
  @$pb.TagNumber(2)
  $core.String get bearerToken => $_getSZ(1);
  @$pb.TagNumber(2)
  set bearerToken($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasBearerToken() => $_has(1);
  @$pb.TagNumber(2)
  void clearBearerToken() => $_clearField(2);
}

class ListInboundMcpClientsRequest extends $pb.GeneratedMessage {
  factory ListInboundMcpClientsRequest() => ListInboundMcpClientsRequest._();

  ListInboundMcpClientsRequest._();

  factory ListInboundMcpClientsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListInboundMcpClientsRequest()..mergeFromBuffer(data, registry);
  factory ListInboundMcpClientsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListInboundMcpClientsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListInboundMcpClientsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListInboundMcpClientsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListInboundMcpClientsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListInboundMcpClientsRequest copyWith(
          void Function(ListInboundMcpClientsRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListInboundMcpClientsRequest))
          as ListInboundMcpClientsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListInboundMcpClientsRequest() / ListInboundMcpClientsRequest.new instead')
  static ListInboundMcpClientsRequest create() =>
      ListInboundMcpClientsRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListInboundMcpClientsRequest._();
  @$core.override
  ListInboundMcpClientsRequest createEmptyInstance() =>
      ListInboundMcpClientsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListInboundMcpClientsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListInboundMcpClientsRequest>(
          ListInboundMcpClientsRequest.$_createMessage);
  static ListInboundMcpClientsRequest? _defaultInstance;
}

class ListInboundMcpClientsResponse extends $pb.GeneratedMessage {
  factory ListInboundMcpClientsResponse({
    $core.Iterable<InboundMcpClient>? clients,
  }) {
    final result = ListInboundMcpClientsResponse._();
    if (clients != null) result.clients.addAll(clients);
    return result;
  }

  ListInboundMcpClientsResponse._();

  factory ListInboundMcpClientsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListInboundMcpClientsResponse()..mergeFromBuffer(data, registry);
  factory ListInboundMcpClientsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListInboundMcpClientsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListInboundMcpClientsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListInboundMcpClientsResponse.$_createMessage)
    ..pPM<InboundMcpClient>(1, _omitFieldNames ? '' : 'clients',
        subBuilder: InboundMcpClient.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListInboundMcpClientsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListInboundMcpClientsResponse copyWith(
          void Function(ListInboundMcpClientsResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListInboundMcpClientsResponse))
          as ListInboundMcpClientsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListInboundMcpClientsResponse() / ListInboundMcpClientsResponse.new instead')
  static ListInboundMcpClientsResponse create() =>
      ListInboundMcpClientsResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListInboundMcpClientsResponse._();
  @$core.override
  ListInboundMcpClientsResponse createEmptyInstance() =>
      ListInboundMcpClientsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListInboundMcpClientsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListInboundMcpClientsResponse>(
          ListInboundMcpClientsResponse.$_createMessage);
  static ListInboundMcpClientsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<InboundMcpClient> get clients => $_getList(0);
}

class GetInboundMcpClientRequest extends $pb.GeneratedMessage {
  factory GetInboundMcpClientRequest({
    $core.String? clientId,
  }) {
    final result = GetInboundMcpClientRequest._();
    if (clientId != null) result.clientId = clientId;
    return result;
  }

  GetInboundMcpClientRequest._();

  factory GetInboundMcpClientRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetInboundMcpClientRequest()..mergeFromBuffer(data, registry);
  factory GetInboundMcpClientRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetInboundMcpClientRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetInboundMcpClientRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetInboundMcpClientRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'clientId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetInboundMcpClientRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetInboundMcpClientRequest copyWith(
          void Function(GetInboundMcpClientRequest) updates) =>
      super.copyWith(
              (message) => updates(message as GetInboundMcpClientRequest))
          as GetInboundMcpClientRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetInboundMcpClientRequest() / GetInboundMcpClientRequest.new instead')
  static GetInboundMcpClientRequest create() => GetInboundMcpClientRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetInboundMcpClientRequest._();
  @$core.override
  GetInboundMcpClientRequest createEmptyInstance() =>
      GetInboundMcpClientRequest._();
  @$core.pragma('dart2js:noInline')
  static GetInboundMcpClientRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetInboundMcpClientRequest>(
          GetInboundMcpClientRequest.$_createMessage);
  static GetInboundMcpClientRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get clientId => $_getSZ(0);
  @$pb.TagNumber(1)
  set clientId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasClientId() => $_has(0);
  @$pb.TagNumber(1)
  void clearClientId() => $_clearField(1);
}

class UpdateInboundMcpClientScopesRequest extends $pb.GeneratedMessage {
  factory UpdateInboundMcpClientScopesRequest({
    $core.String? clientId,
    $core.Iterable<InboundMcpScope>? scopes,
    $core.Iterable<$core.String>? allowedSessionIds,
  }) {
    final result = UpdateInboundMcpClientScopesRequest._();
    if (clientId != null) result.clientId = clientId;
    if (scopes != null) result.scopes.addAll(scopes);
    if (allowedSessionIds != null)
      result.allowedSessionIds.addAll(allowedSessionIds);
    return result;
  }

  UpdateInboundMcpClientScopesRequest._();

  factory UpdateInboundMcpClientScopesRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateInboundMcpClientScopesRequest()..mergeFromBuffer(data, registry);
  factory UpdateInboundMcpClientScopesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateInboundMcpClientScopesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UpdateInboundMcpClientScopesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: UpdateInboundMcpClientScopesRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'clientId')
    ..pc<InboundMcpScope>(
        2, _omitFieldNames ? '' : 'scopes', $pb.PbFieldType.KE,
        valueOf: InboundMcpScope.valueOf,
        enumValues: InboundMcpScope.values,
        defaultEnumValue: InboundMcpScope.INBOUND_MCP_SCOPE_UNSPECIFIED)
    ..pPS(3, _omitFieldNames ? '' : 'allowedSessionIds')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateInboundMcpClientScopesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateInboundMcpClientScopesRequest copyWith(
          void Function(UpdateInboundMcpClientScopesRequest) updates) =>
      super.copyWith((message) =>
              updates(message as UpdateInboundMcpClientScopesRequest))
          as UpdateInboundMcpClientScopesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UpdateInboundMcpClientScopesRequest() / UpdateInboundMcpClientScopesRequest.new instead')
  static UpdateInboundMcpClientScopesRequest create() =>
      UpdateInboundMcpClientScopesRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      UpdateInboundMcpClientScopesRequest._();
  @$core.override
  UpdateInboundMcpClientScopesRequest createEmptyInstance() =>
      UpdateInboundMcpClientScopesRequest._();
  @$core.pragma('dart2js:noInline')
  static UpdateInboundMcpClientScopesRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              UpdateInboundMcpClientScopesRequest>(
          UpdateInboundMcpClientScopesRequest.$_createMessage);
  static UpdateInboundMcpClientScopesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get clientId => $_getSZ(0);
  @$pb.TagNumber(1)
  set clientId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasClientId() => $_has(0);
  @$pb.TagNumber(1)
  void clearClientId() => $_clearField(1);

  @$pb.TagNumber(2)
  $pb.PbList<InboundMcpScope> get scopes => $_getList(1);

  @$pb.TagNumber(3)
  $pb.PbList<$core.String> get allowedSessionIds => $_getList(2);
}

class UpdateInboundMcpClientEgressPolicyRequest extends $pb.GeneratedMessage {
  factory UpdateInboundMcpClientEgressPolicyRequest({
    $core.String? clientId,
    $core.bool? egressGranted,
    $core.int? maxResponseBytes,
    $core.Iterable<$core.String>? allowedTools,
    $core.Iterable<$core.String>? redirectUris,
    $core.bool? replaceAllowedTools,
    $core.bool? replaceRedirectUris,
  }) {
    final result = UpdateInboundMcpClientEgressPolicyRequest._();
    if (clientId != null) result.clientId = clientId;
    if (egressGranted != null) result.egressGranted = egressGranted;
    if (maxResponseBytes != null) result.maxResponseBytes = maxResponseBytes;
    if (allowedTools != null) result.allowedTools.addAll(allowedTools);
    if (redirectUris != null) result.redirectUris.addAll(redirectUris);
    if (replaceAllowedTools != null)
      result.replaceAllowedTools = replaceAllowedTools;
    if (replaceRedirectUris != null)
      result.replaceRedirectUris = replaceRedirectUris;
    return result;
  }

  UpdateInboundMcpClientEgressPolicyRequest._();

  factory UpdateInboundMcpClientEgressPolicyRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateInboundMcpClientEgressPolicyRequest()
        ..mergeFromBuffer(data, registry);
  factory UpdateInboundMcpClientEgressPolicyRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateInboundMcpClientEgressPolicyRequest()
        ..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UpdateInboundMcpClientEgressPolicyRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance:
          UpdateInboundMcpClientEgressPolicyRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'clientId')
    ..aOB(2, _omitFieldNames ? '' : 'egressGranted')
    ..aI(3, _omitFieldNames ? '' : 'maxResponseBytes')
    ..pPS(4, _omitFieldNames ? '' : 'allowedTools')
    ..pPS(5, _omitFieldNames ? '' : 'redirectUris')
    ..aOB(6, _omitFieldNames ? '' : 'replaceAllowedTools')
    ..aOB(7, _omitFieldNames ? '' : 'replaceRedirectUris')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateInboundMcpClientEgressPolicyRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateInboundMcpClientEgressPolicyRequest copyWith(
          void Function(UpdateInboundMcpClientEgressPolicyRequest) updates) =>
      super.copyWith((message) =>
              updates(message as UpdateInboundMcpClientEgressPolicyRequest))
          as UpdateInboundMcpClientEgressPolicyRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UpdateInboundMcpClientEgressPolicyRequest() / UpdateInboundMcpClientEgressPolicyRequest.new instead')
  static UpdateInboundMcpClientEgressPolicyRequest create() =>
      UpdateInboundMcpClientEgressPolicyRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      UpdateInboundMcpClientEgressPolicyRequest._();
  @$core.override
  UpdateInboundMcpClientEgressPolicyRequest createEmptyInstance() =>
      UpdateInboundMcpClientEgressPolicyRequest._();
  @$core.pragma('dart2js:noInline')
  static UpdateInboundMcpClientEgressPolicyRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              UpdateInboundMcpClientEgressPolicyRequest>(
          UpdateInboundMcpClientEgressPolicyRequest.$_createMessage);
  static UpdateInboundMcpClientEgressPolicyRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get clientId => $_getSZ(0);
  @$pb.TagNumber(1)
  set clientId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasClientId() => $_has(0);
  @$pb.TagNumber(1)
  void clearClientId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get egressGranted => $_getBF(1);
  @$pb.TagNumber(2)
  set egressGranted($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEgressGranted() => $_has(1);
  @$pb.TagNumber(2)
  void clearEgressGranted() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get maxResponseBytes => $_getIZ(2);
  @$pb.TagNumber(3)
  set maxResponseBytes($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasMaxResponseBytes() => $_has(2);
  @$pb.TagNumber(3)
  void clearMaxResponseBytes() => $_clearField(3);

  @$pb.TagNumber(4)
  $pb.PbList<$core.String> get allowedTools => $_getList(3);

  @$pb.TagNumber(5)
  $pb.PbList<$core.String> get redirectUris => $_getList(4);

  @$pb.TagNumber(6)
  $core.bool get replaceAllowedTools => $_getBF(5);
  @$pb.TagNumber(6)
  set replaceAllowedTools($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasReplaceAllowedTools() => $_has(5);
  @$pb.TagNumber(6)
  void clearReplaceAllowedTools() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.bool get replaceRedirectUris => $_getBF(6);
  @$pb.TagNumber(7)
  set replaceRedirectUris($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasReplaceRedirectUris() => $_has(6);
  @$pb.TagNumber(7)
  void clearReplaceRedirectUris() => $_clearField(7);
}

class RotateInboundMcpClientTokenRequest extends $pb.GeneratedMessage {
  factory RotateInboundMcpClientTokenRequest({
    $core.String? clientId,
  }) {
    final result = RotateInboundMcpClientTokenRequest._();
    if (clientId != null) result.clientId = clientId;
    return result;
  }

  RotateInboundMcpClientTokenRequest._();

  factory RotateInboundMcpClientTokenRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RotateInboundMcpClientTokenRequest()..mergeFromBuffer(data, registry);
  factory RotateInboundMcpClientTokenRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RotateInboundMcpClientTokenRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RotateInboundMcpClientTokenRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RotateInboundMcpClientTokenRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'clientId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RotateInboundMcpClientTokenRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RotateInboundMcpClientTokenRequest copyWith(
          void Function(RotateInboundMcpClientTokenRequest) updates) =>
      super.copyWith((message) =>
              updates(message as RotateInboundMcpClientTokenRequest))
          as RotateInboundMcpClientTokenRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RotateInboundMcpClientTokenRequest() / RotateInboundMcpClientTokenRequest.new instead')
  static RotateInboundMcpClientTokenRequest create() =>
      RotateInboundMcpClientTokenRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RotateInboundMcpClientTokenRequest._();
  @$core.override
  RotateInboundMcpClientTokenRequest createEmptyInstance() =>
      RotateInboundMcpClientTokenRequest._();
  @$core.pragma('dart2js:noInline')
  static RotateInboundMcpClientTokenRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RotateInboundMcpClientTokenRequest>(
          RotateInboundMcpClientTokenRequest.$_createMessage);
  static RotateInboundMcpClientTokenRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get clientId => $_getSZ(0);
  @$pb.TagNumber(1)
  set clientId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasClientId() => $_has(0);
  @$pb.TagNumber(1)
  void clearClientId() => $_clearField(1);
}

class RotateInboundMcpClientTokenResponse extends $pb.GeneratedMessage {
  factory RotateInboundMcpClientTokenResponse({
    InboundMcpClient? client,
    $core.String? bearerToken,
  }) {
    final result = RotateInboundMcpClientTokenResponse._();
    if (client != null) result.client = client;
    if (bearerToken != null) result.bearerToken = bearerToken;
    return result;
  }

  RotateInboundMcpClientTokenResponse._();

  factory RotateInboundMcpClientTokenResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RotateInboundMcpClientTokenResponse()..mergeFromBuffer(data, registry);
  factory RotateInboundMcpClientTokenResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RotateInboundMcpClientTokenResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RotateInboundMcpClientTokenResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RotateInboundMcpClientTokenResponse.$_createMessage)
    ..aOM<InboundMcpClient>(1, _omitFieldNames ? '' : 'client',
        subBuilder: InboundMcpClient.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'bearerToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RotateInboundMcpClientTokenResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RotateInboundMcpClientTokenResponse copyWith(
          void Function(RotateInboundMcpClientTokenResponse) updates) =>
      super.copyWith((message) =>
              updates(message as RotateInboundMcpClientTokenResponse))
          as RotateInboundMcpClientTokenResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RotateInboundMcpClientTokenResponse() / RotateInboundMcpClientTokenResponse.new instead')
  static RotateInboundMcpClientTokenResponse create() =>
      RotateInboundMcpClientTokenResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      RotateInboundMcpClientTokenResponse._();
  @$core.override
  RotateInboundMcpClientTokenResponse createEmptyInstance() =>
      RotateInboundMcpClientTokenResponse._();
  @$core.pragma('dart2js:noInline')
  static RotateInboundMcpClientTokenResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              RotateInboundMcpClientTokenResponse>(
          RotateInboundMcpClientTokenResponse.$_createMessage);
  static RotateInboundMcpClientTokenResponse? _defaultInstance;

  @$pb.TagNumber(1)
  InboundMcpClient get client => $_getN(0);
  @$pb.TagNumber(1)
  set client(InboundMcpClient value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasClient() => $_has(0);
  @$pb.TagNumber(1)
  void clearClient() => $_clearField(1);
  @$pb.TagNumber(1)
  InboundMcpClient ensureClient() => $_ensure(0);

  /// Returned once at rotation; the previous bearer token is invalidated immediately.
  @$pb.TagNumber(2)
  $core.String get bearerToken => $_getSZ(1);
  @$pb.TagNumber(2)
  set bearerToken($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasBearerToken() => $_has(1);
  @$pb.TagNumber(2)
  void clearBearerToken() => $_clearField(2);
}

class RevokeInboundMcpClientRequest extends $pb.GeneratedMessage {
  factory RevokeInboundMcpClientRequest({
    $core.String? clientId,
  }) {
    final result = RevokeInboundMcpClientRequest._();
    if (clientId != null) result.clientId = clientId;
    return result;
  }

  RevokeInboundMcpClientRequest._();

  factory RevokeInboundMcpClientRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeInboundMcpClientRequest()..mergeFromBuffer(data, registry);
  factory RevokeInboundMcpClientRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeInboundMcpClientRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevokeInboundMcpClientRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RevokeInboundMcpClientRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'clientId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeInboundMcpClientRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeInboundMcpClientRequest copyWith(
          void Function(RevokeInboundMcpClientRequest) updates) =>
      super.copyWith(
              (message) => updates(message as RevokeInboundMcpClientRequest))
          as RevokeInboundMcpClientRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RevokeInboundMcpClientRequest() / RevokeInboundMcpClientRequest.new instead')
  static RevokeInboundMcpClientRequest create() =>
      RevokeInboundMcpClientRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RevokeInboundMcpClientRequest._();
  @$core.override
  RevokeInboundMcpClientRequest createEmptyInstance() =>
      RevokeInboundMcpClientRequest._();
  @$core.pragma('dart2js:noInline')
  static RevokeInboundMcpClientRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RevokeInboundMcpClientRequest>(
          RevokeInboundMcpClientRequest.$_createMessage);
  static RevokeInboundMcpClientRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get clientId => $_getSZ(0);
  @$pb.TagNumber(1)
  set clientId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasClientId() => $_has(0);
  @$pb.TagNumber(1)
  void clearClientId() => $_clearField(1);
}

class DeleteInboundMcpClientRequest extends $pb.GeneratedMessage {
  factory DeleteInboundMcpClientRequest({
    $core.String? clientId,
  }) {
    final result = DeleteInboundMcpClientRequest._();
    if (clientId != null) result.clientId = clientId;
    return result;
  }

  DeleteInboundMcpClientRequest._();

  factory DeleteInboundMcpClientRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteInboundMcpClientRequest()..mergeFromBuffer(data, registry);
  factory DeleteInboundMcpClientRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteInboundMcpClientRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteInboundMcpClientRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteInboundMcpClientRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'clientId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteInboundMcpClientRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteInboundMcpClientRequest copyWith(
          void Function(DeleteInboundMcpClientRequest) updates) =>
      super.copyWith(
              (message) => updates(message as DeleteInboundMcpClientRequest))
          as DeleteInboundMcpClientRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteInboundMcpClientRequest() / DeleteInboundMcpClientRequest.new instead')
  static DeleteInboundMcpClientRequest create() =>
      DeleteInboundMcpClientRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      DeleteInboundMcpClientRequest._();
  @$core.override
  DeleteInboundMcpClientRequest createEmptyInstance() =>
      DeleteInboundMcpClientRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteInboundMcpClientRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteInboundMcpClientRequest>(
          DeleteInboundMcpClientRequest.$_createMessage);
  static DeleteInboundMcpClientRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get clientId => $_getSZ(0);
  @$pb.TagNumber(1)
  set clientId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasClientId() => $_has(0);
  @$pb.TagNumber(1)
  void clearClientId() => $_clearField(1);
}

class DeleteInboundMcpClientResponse extends $pb.GeneratedMessage {
  factory DeleteInboundMcpClientResponse() =>
      DeleteInboundMcpClientResponse._();

  DeleteInboundMcpClientResponse._();

  factory DeleteInboundMcpClientResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteInboundMcpClientResponse()..mergeFromBuffer(data, registry);
  factory DeleteInboundMcpClientResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteInboundMcpClientResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteInboundMcpClientResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteInboundMcpClientResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteInboundMcpClientResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteInboundMcpClientResponse copyWith(
          void Function(DeleteInboundMcpClientResponse) updates) =>
      super.copyWith(
              (message) => updates(message as DeleteInboundMcpClientResponse))
          as DeleteInboundMcpClientResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteInboundMcpClientResponse() / DeleteInboundMcpClientResponse.new instead')
  static DeleteInboundMcpClientResponse create() =>
      DeleteInboundMcpClientResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      DeleteInboundMcpClientResponse._();
  @$core.override
  DeleteInboundMcpClientResponse createEmptyInstance() =>
      DeleteInboundMcpClientResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteInboundMcpClientResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteInboundMcpClientResponse>(
          DeleteInboundMcpClientResponse.$_createMessage);
  static DeleteInboundMcpClientResponse? _defaultInstance;
}

class ListInboundMcpEventSubscriptionsRequest extends $pb.GeneratedMessage {
  factory ListInboundMcpEventSubscriptionsRequest({
    $core.String? clientId,
  }) {
    final result = ListInboundMcpEventSubscriptionsRequest._();
    if (clientId != null) result.clientId = clientId;
    return result;
  }

  ListInboundMcpEventSubscriptionsRequest._();

  factory ListInboundMcpEventSubscriptionsRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListInboundMcpEventSubscriptionsRequest()
        ..mergeFromBuffer(data, registry);
  factory ListInboundMcpEventSubscriptionsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListInboundMcpEventSubscriptionsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListInboundMcpEventSubscriptionsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance:
          ListInboundMcpEventSubscriptionsRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'clientId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListInboundMcpEventSubscriptionsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListInboundMcpEventSubscriptionsRequest copyWith(
          void Function(ListInboundMcpEventSubscriptionsRequest) updates) =>
      super.copyWith((message) =>
              updates(message as ListInboundMcpEventSubscriptionsRequest))
          as ListInboundMcpEventSubscriptionsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListInboundMcpEventSubscriptionsRequest() / ListInboundMcpEventSubscriptionsRequest.new instead')
  static ListInboundMcpEventSubscriptionsRequest create() =>
      ListInboundMcpEventSubscriptionsRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListInboundMcpEventSubscriptionsRequest._();
  @$core.override
  ListInboundMcpEventSubscriptionsRequest createEmptyInstance() =>
      ListInboundMcpEventSubscriptionsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListInboundMcpEventSubscriptionsRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              ListInboundMcpEventSubscriptionsRequest>(
          ListInboundMcpEventSubscriptionsRequest.$_createMessage);
  static ListInboundMcpEventSubscriptionsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get clientId => $_getSZ(0);
  @$pb.TagNumber(1)
  set clientId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasClientId() => $_has(0);
  @$pb.TagNumber(1)
  void clearClientId() => $_clearField(1);
}

class ListInboundMcpEventSubscriptionsResponse extends $pb.GeneratedMessage {
  factory ListInboundMcpEventSubscriptionsResponse({
    $core.Iterable<InboundMcpEventSubscription>? subscriptions,
  }) {
    final result = ListInboundMcpEventSubscriptionsResponse._();
    if (subscriptions != null) result.subscriptions.addAll(subscriptions);
    return result;
  }

  ListInboundMcpEventSubscriptionsResponse._();

  factory ListInboundMcpEventSubscriptionsResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListInboundMcpEventSubscriptionsResponse()
        ..mergeFromBuffer(data, registry);
  factory ListInboundMcpEventSubscriptionsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListInboundMcpEventSubscriptionsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListInboundMcpEventSubscriptionsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance:
          ListInboundMcpEventSubscriptionsResponse.$_createMessage)
    ..pPM<InboundMcpEventSubscription>(
        1, _omitFieldNames ? '' : 'subscriptions',
        subBuilder: InboundMcpEventSubscription.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListInboundMcpEventSubscriptionsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListInboundMcpEventSubscriptionsResponse copyWith(
          void Function(ListInboundMcpEventSubscriptionsResponse) updates) =>
      super.copyWith((message) =>
              updates(message as ListInboundMcpEventSubscriptionsResponse))
          as ListInboundMcpEventSubscriptionsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListInboundMcpEventSubscriptionsResponse() / ListInboundMcpEventSubscriptionsResponse.new instead')
  static ListInboundMcpEventSubscriptionsResponse create() =>
      ListInboundMcpEventSubscriptionsResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListInboundMcpEventSubscriptionsResponse._();
  @$core.override
  ListInboundMcpEventSubscriptionsResponse createEmptyInstance() =>
      ListInboundMcpEventSubscriptionsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListInboundMcpEventSubscriptionsResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              ListInboundMcpEventSubscriptionsResponse>(
          ListInboundMcpEventSubscriptionsResponse.$_createMessage);
  static ListInboundMcpEventSubscriptionsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<InboundMcpEventSubscription> get subscriptions => $_getList(0);
}

class RevokeInboundMcpEventSubscriptionRequest extends $pb.GeneratedMessage {
  factory RevokeInboundMcpEventSubscriptionRequest({
    $core.String? subscriptionId,
  }) {
    final result = RevokeInboundMcpEventSubscriptionRequest._();
    if (subscriptionId != null) result.subscriptionId = subscriptionId;
    return result;
  }

  RevokeInboundMcpEventSubscriptionRequest._();

  factory RevokeInboundMcpEventSubscriptionRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeInboundMcpEventSubscriptionRequest()
        ..mergeFromBuffer(data, registry);
  factory RevokeInboundMcpEventSubscriptionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeInboundMcpEventSubscriptionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevokeInboundMcpEventSubscriptionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance:
          RevokeInboundMcpEventSubscriptionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'subscriptionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeInboundMcpEventSubscriptionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeInboundMcpEventSubscriptionRequest copyWith(
          void Function(RevokeInboundMcpEventSubscriptionRequest) updates) =>
      super.copyWith((message) =>
              updates(message as RevokeInboundMcpEventSubscriptionRequest))
          as RevokeInboundMcpEventSubscriptionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RevokeInboundMcpEventSubscriptionRequest() / RevokeInboundMcpEventSubscriptionRequest.new instead')
  static RevokeInboundMcpEventSubscriptionRequest create() =>
      RevokeInboundMcpEventSubscriptionRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RevokeInboundMcpEventSubscriptionRequest._();
  @$core.override
  RevokeInboundMcpEventSubscriptionRequest createEmptyInstance() =>
      RevokeInboundMcpEventSubscriptionRequest._();
  @$core.pragma('dart2js:noInline')
  static RevokeInboundMcpEventSubscriptionRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              RevokeInboundMcpEventSubscriptionRequest>(
          RevokeInboundMcpEventSubscriptionRequest.$_createMessage);
  static RevokeInboundMcpEventSubscriptionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get subscriptionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set subscriptionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSubscriptionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSubscriptionId() => $_clearField(1);
}

class RevokeInboundMcpEventSubscriptionResponse extends $pb.GeneratedMessage {
  factory RevokeInboundMcpEventSubscriptionResponse() =>
      RevokeInboundMcpEventSubscriptionResponse._();

  RevokeInboundMcpEventSubscriptionResponse._();

  factory RevokeInboundMcpEventSubscriptionResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeInboundMcpEventSubscriptionResponse()
        ..mergeFromBuffer(data, registry);
  factory RevokeInboundMcpEventSubscriptionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeInboundMcpEventSubscriptionResponse()
        ..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevokeInboundMcpEventSubscriptionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance:
          RevokeInboundMcpEventSubscriptionResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeInboundMcpEventSubscriptionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeInboundMcpEventSubscriptionResponse copyWith(
          void Function(RevokeInboundMcpEventSubscriptionResponse) updates) =>
      super.copyWith((message) =>
              updates(message as RevokeInboundMcpEventSubscriptionResponse))
          as RevokeInboundMcpEventSubscriptionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RevokeInboundMcpEventSubscriptionResponse() / RevokeInboundMcpEventSubscriptionResponse.new instead')
  static RevokeInboundMcpEventSubscriptionResponse create() =>
      RevokeInboundMcpEventSubscriptionResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      RevokeInboundMcpEventSubscriptionResponse._();
  @$core.override
  RevokeInboundMcpEventSubscriptionResponse createEmptyInstance() =>
      RevokeInboundMcpEventSubscriptionResponse._();
  @$core.pragma('dart2js:noInline')
  static RevokeInboundMcpEventSubscriptionResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              RevokeInboundMcpEventSubscriptionResponse>(
          RevokeInboundMcpEventSubscriptionResponse.$_createMessage);
  static RevokeInboundMcpEventSubscriptionResponse? _defaultInstance;
}

class ListInboundMcpOAuthRequestsRequest extends $pb.GeneratedMessage {
  factory ListInboundMcpOAuthRequestsRequest({
    $core.String? clientId,
  }) {
    final result = ListInboundMcpOAuthRequestsRequest._();
    if (clientId != null) result.clientId = clientId;
    return result;
  }

  ListInboundMcpOAuthRequestsRequest._();

  factory ListInboundMcpOAuthRequestsRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListInboundMcpOAuthRequestsRequest()..mergeFromBuffer(data, registry);
  factory ListInboundMcpOAuthRequestsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListInboundMcpOAuthRequestsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListInboundMcpOAuthRequestsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListInboundMcpOAuthRequestsRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'clientId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListInboundMcpOAuthRequestsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListInboundMcpOAuthRequestsRequest copyWith(
          void Function(ListInboundMcpOAuthRequestsRequest) updates) =>
      super.copyWith((message) =>
              updates(message as ListInboundMcpOAuthRequestsRequest))
          as ListInboundMcpOAuthRequestsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListInboundMcpOAuthRequestsRequest() / ListInboundMcpOAuthRequestsRequest.new instead')
  static ListInboundMcpOAuthRequestsRequest create() =>
      ListInboundMcpOAuthRequestsRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListInboundMcpOAuthRequestsRequest._();
  @$core.override
  ListInboundMcpOAuthRequestsRequest createEmptyInstance() =>
      ListInboundMcpOAuthRequestsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListInboundMcpOAuthRequestsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListInboundMcpOAuthRequestsRequest>(
          ListInboundMcpOAuthRequestsRequest.$_createMessage);
  static ListInboundMcpOAuthRequestsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get clientId => $_getSZ(0);
  @$pb.TagNumber(1)
  set clientId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasClientId() => $_has(0);
  @$pb.TagNumber(1)
  void clearClientId() => $_clearField(1);
}

class ListInboundMcpOAuthRequestsResponse extends $pb.GeneratedMessage {
  factory ListInboundMcpOAuthRequestsResponse({
    $core.Iterable<InboundMcpOAuthRequest>? requests,
  }) {
    final result = ListInboundMcpOAuthRequestsResponse._();
    if (requests != null) result.requests.addAll(requests);
    return result;
  }

  ListInboundMcpOAuthRequestsResponse._();

  factory ListInboundMcpOAuthRequestsResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListInboundMcpOAuthRequestsResponse()..mergeFromBuffer(data, registry);
  factory ListInboundMcpOAuthRequestsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListInboundMcpOAuthRequestsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListInboundMcpOAuthRequestsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListInboundMcpOAuthRequestsResponse.$_createMessage)
    ..pPM<InboundMcpOAuthRequest>(1, _omitFieldNames ? '' : 'requests',
        subBuilder: InboundMcpOAuthRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListInboundMcpOAuthRequestsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListInboundMcpOAuthRequestsResponse copyWith(
          void Function(ListInboundMcpOAuthRequestsResponse) updates) =>
      super.copyWith((message) =>
              updates(message as ListInboundMcpOAuthRequestsResponse))
          as ListInboundMcpOAuthRequestsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListInboundMcpOAuthRequestsResponse() / ListInboundMcpOAuthRequestsResponse.new instead')
  static ListInboundMcpOAuthRequestsResponse create() =>
      ListInboundMcpOAuthRequestsResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListInboundMcpOAuthRequestsResponse._();
  @$core.override
  ListInboundMcpOAuthRequestsResponse createEmptyInstance() =>
      ListInboundMcpOAuthRequestsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListInboundMcpOAuthRequestsResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              ListInboundMcpOAuthRequestsResponse>(
          ListInboundMcpOAuthRequestsResponse.$_createMessage);
  static ListInboundMcpOAuthRequestsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<InboundMcpOAuthRequest> get requests => $_getList(0);
}

class ApproveInboundMcpOAuthRequestRequest extends $pb.GeneratedMessage {
  factory ApproveInboundMcpOAuthRequestRequest({
    $core.String? requestId,
    $core.Iterable<InboundMcpScope>? approvedScopes,
    $core.Iterable<$core.String>? allowedSessionIds,
    $core.bool? egressGranted,
    $core.int? maxResponseBytes,
    $core.Iterable<$core.String>? allowedTools,
    $core.bool? replaceAllowedTools,
  }) {
    final result = ApproveInboundMcpOAuthRequestRequest._();
    if (requestId != null) result.requestId = requestId;
    if (approvedScopes != null) result.approvedScopes.addAll(approvedScopes);
    if (allowedSessionIds != null)
      result.allowedSessionIds.addAll(allowedSessionIds);
    if (egressGranted != null) result.egressGranted = egressGranted;
    if (maxResponseBytes != null) result.maxResponseBytes = maxResponseBytes;
    if (allowedTools != null) result.allowedTools.addAll(allowedTools);
    if (replaceAllowedTools != null)
      result.replaceAllowedTools = replaceAllowedTools;
    return result;
  }

  ApproveInboundMcpOAuthRequestRequest._();

  factory ApproveInboundMcpOAuthRequestRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApproveInboundMcpOAuthRequestRequest()..mergeFromBuffer(data, registry);
  factory ApproveInboundMcpOAuthRequestRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApproveInboundMcpOAuthRequestRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ApproveInboundMcpOAuthRequestRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ApproveInboundMcpOAuthRequestRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'requestId')
    ..pc<InboundMcpScope>(
        2, _omitFieldNames ? '' : 'approvedScopes', $pb.PbFieldType.KE,
        valueOf: InboundMcpScope.valueOf,
        enumValues: InboundMcpScope.values,
        defaultEnumValue: InboundMcpScope.INBOUND_MCP_SCOPE_UNSPECIFIED)
    ..pPS(3, _omitFieldNames ? '' : 'allowedSessionIds')
    ..aOB(4, _omitFieldNames ? '' : 'egressGranted')
    ..aI(5, _omitFieldNames ? '' : 'maxResponseBytes')
    ..pPS(6, _omitFieldNames ? '' : 'allowedTools')
    ..aOB(7, _omitFieldNames ? '' : 'replaceAllowedTools')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApproveInboundMcpOAuthRequestRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApproveInboundMcpOAuthRequestRequest copyWith(
          void Function(ApproveInboundMcpOAuthRequestRequest) updates) =>
      super.copyWith((message) =>
              updates(message as ApproveInboundMcpOAuthRequestRequest))
          as ApproveInboundMcpOAuthRequestRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ApproveInboundMcpOAuthRequestRequest() / ApproveInboundMcpOAuthRequestRequest.new instead')
  static ApproveInboundMcpOAuthRequestRequest create() =>
      ApproveInboundMcpOAuthRequestRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ApproveInboundMcpOAuthRequestRequest._();
  @$core.override
  ApproveInboundMcpOAuthRequestRequest createEmptyInstance() =>
      ApproveInboundMcpOAuthRequestRequest._();
  @$core.pragma('dart2js:noInline')
  static ApproveInboundMcpOAuthRequestRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              ApproveInboundMcpOAuthRequestRequest>(
          ApproveInboundMcpOAuthRequestRequest.$_createMessage);
  static ApproveInboundMcpOAuthRequestRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get requestId => $_getSZ(0);
  @$pb.TagNumber(1)
  set requestId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRequestId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRequestId() => $_clearField(1);

  @$pb.TagNumber(2)
  $pb.PbList<InboundMcpScope> get approvedScopes => $_getList(1);

  @$pb.TagNumber(3)
  $pb.PbList<$core.String> get allowedSessionIds => $_getList(2);

  @$pb.TagNumber(4)
  $core.bool get egressGranted => $_getBF(3);
  @$pb.TagNumber(4)
  set egressGranted($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasEgressGranted() => $_has(3);
  @$pb.TagNumber(4)
  void clearEgressGranted() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.int get maxResponseBytes => $_getIZ(4);
  @$pb.TagNumber(5)
  set maxResponseBytes($core.int value) => $_setSignedInt32(4, value);
  @$pb.TagNumber(5)
  $core.bool hasMaxResponseBytes() => $_has(4);
  @$pb.TagNumber(5)
  void clearMaxResponseBytes() => $_clearField(5);

  @$pb.TagNumber(6)
  $pb.PbList<$core.String> get allowedTools => $_getList(5);

  @$pb.TagNumber(7)
  $core.bool get replaceAllowedTools => $_getBF(6);
  @$pb.TagNumber(7)
  set replaceAllowedTools($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasReplaceAllowedTools() => $_has(6);
  @$pb.TagNumber(7)
  void clearReplaceAllowedTools() => $_clearField(7);
}

class ApproveInboundMcpOAuthRequestResponse extends $pb.GeneratedMessage {
  factory ApproveInboundMcpOAuthRequestResponse({
    InboundMcpOAuthRequest? request,
    $core.String? authorizationCode,
    $core.String? callbackUrl,
  }) {
    final result = ApproveInboundMcpOAuthRequestResponse._();
    if (request != null) result.request = request;
    if (authorizationCode != null) result.authorizationCode = authorizationCode;
    if (callbackUrl != null) result.callbackUrl = callbackUrl;
    return result;
  }

  ApproveInboundMcpOAuthRequestResponse._();

  factory ApproveInboundMcpOAuthRequestResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApproveInboundMcpOAuthRequestResponse()..mergeFromBuffer(data, registry);
  factory ApproveInboundMcpOAuthRequestResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApproveInboundMcpOAuthRequestResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ApproveInboundMcpOAuthRequestResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance:
          ApproveInboundMcpOAuthRequestResponse.$_createMessage)
    ..aOM<InboundMcpOAuthRequest>(1, _omitFieldNames ? '' : 'request',
        subBuilder: InboundMcpOAuthRequest.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'authorizationCode')
    ..aOS(3, _omitFieldNames ? '' : 'callbackUrl')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApproveInboundMcpOAuthRequestResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApproveInboundMcpOAuthRequestResponse copyWith(
          void Function(ApproveInboundMcpOAuthRequestResponse) updates) =>
      super.copyWith((message) =>
              updates(message as ApproveInboundMcpOAuthRequestResponse))
          as ApproveInboundMcpOAuthRequestResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ApproveInboundMcpOAuthRequestResponse() / ApproveInboundMcpOAuthRequestResponse.new instead')
  static ApproveInboundMcpOAuthRequestResponse create() =>
      ApproveInboundMcpOAuthRequestResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ApproveInboundMcpOAuthRequestResponse._();
  @$core.override
  ApproveInboundMcpOAuthRequestResponse createEmptyInstance() =>
      ApproveInboundMcpOAuthRequestResponse._();
  @$core.pragma('dart2js:noInline')
  static ApproveInboundMcpOAuthRequestResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              ApproveInboundMcpOAuthRequestResponse>(
          ApproveInboundMcpOAuthRequestResponse.$_createMessage);
  static ApproveInboundMcpOAuthRequestResponse? _defaultInstance;

  @$pb.TagNumber(1)
  InboundMcpOAuthRequest get request => $_getN(0);
  @$pb.TagNumber(1)
  set request(InboundMcpOAuthRequest value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasRequest() => $_has(0);
  @$pb.TagNumber(1)
  void clearRequest() => $_clearField(1);
  @$pb.TagNumber(1)
  InboundMcpOAuthRequest ensureRequest() => $_ensure(0);

  /// Returned once at approval and never stored in plaintext.
  @$pb.TagNumber(2)
  $core.String get authorizationCode => $_getSZ(1);
  @$pb.TagNumber(2)
  set authorizationCode($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAuthorizationCode() => $_has(1);
  @$pb.TagNumber(2)
  void clearAuthorizationCode() => $_clearField(2);

  /// Redirect URL with code and state bound to the request's redirect_uri.
  @$pb.TagNumber(3)
  $core.String get callbackUrl => $_getSZ(2);
  @$pb.TagNumber(3)
  set callbackUrl($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasCallbackUrl() => $_has(2);
  @$pb.TagNumber(3)
  void clearCallbackUrl() => $_clearField(3);
}

class DenyInboundMcpOAuthRequestRequest extends $pb.GeneratedMessage {
  factory DenyInboundMcpOAuthRequestRequest({
    $core.String? requestId,
  }) {
    final result = DenyInboundMcpOAuthRequestRequest._();
    if (requestId != null) result.requestId = requestId;
    return result;
  }

  DenyInboundMcpOAuthRequestRequest._();

  factory DenyInboundMcpOAuthRequestRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DenyInboundMcpOAuthRequestRequest()..mergeFromBuffer(data, registry);
  factory DenyInboundMcpOAuthRequestRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DenyInboundMcpOAuthRequestRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DenyInboundMcpOAuthRequestRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DenyInboundMcpOAuthRequestRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'requestId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DenyInboundMcpOAuthRequestRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DenyInboundMcpOAuthRequestRequest copyWith(
          void Function(DenyInboundMcpOAuthRequestRequest) updates) =>
      super.copyWith((message) =>
              updates(message as DenyInboundMcpOAuthRequestRequest))
          as DenyInboundMcpOAuthRequestRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DenyInboundMcpOAuthRequestRequest() / DenyInboundMcpOAuthRequestRequest.new instead')
  static DenyInboundMcpOAuthRequestRequest create() =>
      DenyInboundMcpOAuthRequestRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      DenyInboundMcpOAuthRequestRequest._();
  @$core.override
  DenyInboundMcpOAuthRequestRequest createEmptyInstance() =>
      DenyInboundMcpOAuthRequestRequest._();
  @$core.pragma('dart2js:noInline')
  static DenyInboundMcpOAuthRequestRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DenyInboundMcpOAuthRequestRequest>(
          DenyInboundMcpOAuthRequestRequest.$_createMessage);
  static DenyInboundMcpOAuthRequestRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get requestId => $_getSZ(0);
  @$pb.TagNumber(1)
  set requestId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRequestId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRequestId() => $_clearField(1);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
