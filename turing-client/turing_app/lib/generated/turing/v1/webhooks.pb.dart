// This is a generated file - do not edit.
//
// Generated from turing/v1/webhooks.proto.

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

import 'common.pbenum.dart' as $3;
import 'webhooks.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'webhooks.pbenum.dart';

/// Metadata for a registered remote outbound webhook target. Never carries the
/// stored credential.
class OutboundWebhook extends $pb.GeneratedMessage {
  factory OutboundWebhook({
    $core.String? webhookId,
    $core.String? name,
    $core.String? displayName,
    $core.String? endpoint,
    $core.String? endpointHost,
    WebhookAuthMode? authMode,
    $core.String? credentialHint,
    WebhookStatus? status,
    $core.Iterable<$core.String>? grantedScopes,
    $1.Timestamp? consentGrantedAt,
    $1.Timestamp? revokedAt,
    $1.Timestamp? createdAt,
    $1.Timestamp? updatedAt,
    $core.bool? credentialUnreadable,
  }) {
    final result = OutboundWebhook._();
    if (webhookId != null) result.webhookId = webhookId;
    if (name != null) result.name = name;
    if (displayName != null) result.displayName = displayName;
    if (endpoint != null) result.endpoint = endpoint;
    if (endpointHost != null) result.endpointHost = endpointHost;
    if (authMode != null) result.authMode = authMode;
    if (credentialHint != null) result.credentialHint = credentialHint;
    if (status != null) result.status = status;
    if (grantedScopes != null) result.grantedScopes.addAll(grantedScopes);
    if (consentGrantedAt != null) result.consentGrantedAt = consentGrantedAt;
    if (revokedAt != null) result.revokedAt = revokedAt;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    if (credentialUnreadable != null)
      result.credentialUnreadable = credentialUnreadable;
    return result;
  }

  OutboundWebhook._();

  factory OutboundWebhook.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      OutboundWebhook()..mergeFromBuffer(data, registry);
  factory OutboundWebhook.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      OutboundWebhook()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'OutboundWebhook',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: OutboundWebhook.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'webhookId')
    ..aOS(2, _omitFieldNames ? '' : 'name')
    ..aOS(3, _omitFieldNames ? '' : 'displayName')
    ..aOS(4, _omitFieldNames ? '' : 'endpoint')
    ..aOS(5, _omitFieldNames ? '' : 'endpointHost')
    ..aE<WebhookAuthMode>(6, _omitFieldNames ? '' : 'authMode',
        enumValues: WebhookAuthMode.values)
    ..aOS(7, _omitFieldNames ? '' : 'credentialHint')
    ..aE<WebhookStatus>(8, _omitFieldNames ? '' : 'status',
        enumValues: WebhookStatus.values)
    ..pPS(9, _omitFieldNames ? '' : 'grantedScopes')
    ..aOM<$1.Timestamp>(10, _omitFieldNames ? '' : 'consentGrantedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(11, _omitFieldNames ? '' : 'revokedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(12, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(13, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOB(14, _omitFieldNames ? '' : 'credentialUnreadable')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  OutboundWebhook clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  OutboundWebhook copyWith(void Function(OutboundWebhook) updates) =>
      super.copyWith((message) => updates(message as OutboundWebhook))
          as OutboundWebhook;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use OutboundWebhook() / OutboundWebhook.new instead')
  static OutboundWebhook create() => OutboundWebhook._();
  static $pb.GeneratedMessage $_createMessage() => OutboundWebhook._();
  @$core.override
  OutboundWebhook createEmptyInstance() => OutboundWebhook._();
  @$core.pragma('dart2js:noInline')
  static OutboundWebhook getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<OutboundWebhook>(
          OutboundWebhook.$_createMessage);
  static OutboundWebhook? _defaultInstance;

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
  WebhookAuthMode get authMode => $_getN(5);
  @$pb.TagNumber(6)
  set authMode(WebhookAuthMode value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasAuthMode() => $_has(5);
  @$pb.TagNumber(6)
  void clearAuthMode() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get credentialHint => $_getSZ(6);
  @$pb.TagNumber(7)
  set credentialHint($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasCredentialHint() => $_has(6);
  @$pb.TagNumber(7)
  void clearCredentialHint() => $_clearField(7);

  @$pb.TagNumber(8)
  WebhookStatus get status => $_getN(7);
  @$pb.TagNumber(8)
  set status(WebhookStatus value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasStatus() => $_has(7);
  @$pb.TagNumber(8)
  void clearStatus() => $_clearField(8);

  @$pb.TagNumber(9)
  $pb.PbList<$core.String> get grantedScopes => $_getList(8);

  @$pb.TagNumber(10)
  $1.Timestamp get consentGrantedAt => $_getN(9);
  @$pb.TagNumber(10)
  set consentGrantedAt($1.Timestamp value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasConsentGrantedAt() => $_has(9);
  @$pb.TagNumber(10)
  void clearConsentGrantedAt() => $_clearField(10);
  @$pb.TagNumber(10)
  $1.Timestamp ensureConsentGrantedAt() => $_ensure(9);

  @$pb.TagNumber(11)
  $1.Timestamp get revokedAt => $_getN(10);
  @$pb.TagNumber(11)
  set revokedAt($1.Timestamp value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasRevokedAt() => $_has(10);
  @$pb.TagNumber(11)
  void clearRevokedAt() => $_clearField(11);
  @$pb.TagNumber(11)
  $1.Timestamp ensureRevokedAt() => $_ensure(10);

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

  @$pb.TagNumber(14)
  $core.bool get credentialUnreadable => $_getBF(13);
  @$pb.TagNumber(14)
  set credentialUnreadable($core.bool value) => $_setBool(13, value);
  @$pb.TagNumber(14)
  $core.bool hasCredentialUnreadable() => $_has(13);
  @$pb.TagNumber(14)
  void clearCredentialUnreadable() => $_clearField(14);
}

class CreateWebhookRequest extends $pb.GeneratedMessage {
  factory CreateWebhookRequest({
    $core.String? name,
    $core.String? displayName,
    $core.String? endpoint,
    WebhookAuthMode? authMode,
    $core.String? credential,
    $core.bool? consentAcknowledged,
  }) {
    final result = CreateWebhookRequest._();
    if (name != null) result.name = name;
    if (displayName != null) result.displayName = displayName;
    if (endpoint != null) result.endpoint = endpoint;
    if (authMode != null) result.authMode = authMode;
    if (credential != null) result.credential = credential;
    if (consentAcknowledged != null)
      result.consentAcknowledged = consentAcknowledged;
    return result;
  }

  CreateWebhookRequest._();

  factory CreateWebhookRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateWebhookRequest()..mergeFromBuffer(data, registry);
  factory CreateWebhookRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateWebhookRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateWebhookRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CreateWebhookRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'name')
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOS(3, _omitFieldNames ? '' : 'endpoint')
    ..aE<WebhookAuthMode>(4, _omitFieldNames ? '' : 'authMode',
        enumValues: WebhookAuthMode.values)
    ..aOS(5, _omitFieldNames ? '' : 'credential')
    ..aOB(6, _omitFieldNames ? '' : 'consentAcknowledged')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateWebhookRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateWebhookRequest copyWith(void Function(CreateWebhookRequest) updates) =>
      super.copyWith((message) => updates(message as CreateWebhookRequest))
          as CreateWebhookRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CreateWebhookRequest() / CreateWebhookRequest.new instead')
  static CreateWebhookRequest create() => CreateWebhookRequest._();
  static $pb.GeneratedMessage $_createMessage() => CreateWebhookRequest._();
  @$core.override
  CreateWebhookRequest createEmptyInstance() => CreateWebhookRequest._();
  @$core.pragma('dart2js:noInline')
  static CreateWebhookRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateWebhookRequest>(
          CreateWebhookRequest.$_createMessage);
  static CreateWebhookRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get name => $_getSZ(0);
  @$pb.TagNumber(1)
  set name($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasName() => $_has(0);
  @$pb.TagNumber(1)
  void clearName() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get endpoint => $_getSZ(2);
  @$pb.TagNumber(3)
  set endpoint($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasEndpoint() => $_has(2);
  @$pb.TagNumber(3)
  void clearEndpoint() => $_clearField(3);

  @$pb.TagNumber(4)
  WebhookAuthMode get authMode => $_getN(3);
  @$pb.TagNumber(4)
  set authMode(WebhookAuthMode value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasAuthMode() => $_has(3);
  @$pb.TagNumber(4)
  void clearAuthMode() => $_clearField(4);

  /// Write-only credential sealed with TURING_INTEGRATION_KEY before storage.
  @$pb.TagNumber(5)
  $core.String get credential => $_getSZ(4);
  @$pb.TagNumber(5)
  set credential($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasCredential() => $_has(4);
  @$pb.TagNumber(5)
  void clearCredential() => $_clearField(5);

  /// Explicit user consent acknowledging remote HTTPS egress to endpoint.
  @$pb.TagNumber(6)
  $core.bool get consentAcknowledged => $_getBF(5);
  @$pb.TagNumber(6)
  set consentAcknowledged($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasConsentAcknowledged() => $_has(5);
  @$pb.TagNumber(6)
  void clearConsentAcknowledged() => $_clearField(6);
}

class ListWebhooksRequest extends $pb.GeneratedMessage {
  factory ListWebhooksRequest() => ListWebhooksRequest._();

  ListWebhooksRequest._();

  factory ListWebhooksRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWebhooksRequest()..mergeFromBuffer(data, registry);
  factory ListWebhooksRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWebhooksRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListWebhooksRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListWebhooksRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWebhooksRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWebhooksRequest copyWith(void Function(ListWebhooksRequest) updates) =>
      super.copyWith((message) => updates(message as ListWebhooksRequest))
          as ListWebhooksRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use ListWebhooksRequest() / ListWebhooksRequest.new instead')
  static ListWebhooksRequest create() => ListWebhooksRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListWebhooksRequest._();
  @$core.override
  ListWebhooksRequest createEmptyInstance() => ListWebhooksRequest._();
  @$core.pragma('dart2js:noInline')
  static ListWebhooksRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListWebhooksRequest>(
          ListWebhooksRequest.$_createMessage);
  static ListWebhooksRequest? _defaultInstance;
}

class ListWebhooksResponse extends $pb.GeneratedMessage {
  factory ListWebhooksResponse({
    $core.Iterable<OutboundWebhook>? webhooks,
    $core.bool? credentialStorageConfigured,
    $core.String? storageUnconfiguredReason,
  }) {
    final result = ListWebhooksResponse._();
    if (webhooks != null) result.webhooks.addAll(webhooks);
    if (credentialStorageConfigured != null)
      result.credentialStorageConfigured = credentialStorageConfigured;
    if (storageUnconfiguredReason != null)
      result.storageUnconfiguredReason = storageUnconfiguredReason;
    return result;
  }

  ListWebhooksResponse._();

  factory ListWebhooksResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWebhooksResponse()..mergeFromBuffer(data, registry);
  factory ListWebhooksResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWebhooksResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListWebhooksResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListWebhooksResponse.$_createMessage)
    ..pPM<OutboundWebhook>(1, _omitFieldNames ? '' : 'webhooks',
        subBuilder: OutboundWebhook.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'credentialStorageConfigured')
    ..aOS(3, _omitFieldNames ? '' : 'storageUnconfiguredReason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWebhooksResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWebhooksResponse copyWith(void Function(ListWebhooksResponse) updates) =>
      super.copyWith((message) => updates(message as ListWebhooksResponse))
          as ListWebhooksResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListWebhooksResponse() / ListWebhooksResponse.new instead')
  static ListWebhooksResponse create() => ListWebhooksResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListWebhooksResponse._();
  @$core.override
  ListWebhooksResponse createEmptyInstance() => ListWebhooksResponse._();
  @$core.pragma('dart2js:noInline')
  static ListWebhooksResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListWebhooksResponse>(
          ListWebhooksResponse.$_createMessage);
  static ListWebhooksResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<OutboundWebhook> get webhooks => $_getList(0);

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

class GetWebhookRequest extends $pb.GeneratedMessage {
  factory GetWebhookRequest({
    $core.String? webhookId,
  }) {
    final result = GetWebhookRequest._();
    if (webhookId != null) result.webhookId = webhookId;
    return result;
  }

  GetWebhookRequest._();

  factory GetWebhookRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetWebhookRequest()..mergeFromBuffer(data, registry);
  factory GetWebhookRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetWebhookRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetWebhookRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetWebhookRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'webhookId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetWebhookRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetWebhookRequest copyWith(void Function(GetWebhookRequest) updates) =>
      super.copyWith((message) => updates(message as GetWebhookRequest))
          as GetWebhookRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use GetWebhookRequest() / GetWebhookRequest.new instead')
  static GetWebhookRequest create() => GetWebhookRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetWebhookRequest._();
  @$core.override
  GetWebhookRequest createEmptyInstance() => GetWebhookRequest._();
  @$core.pragma('dart2js:noInline')
  static GetWebhookRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<GetWebhookRequest>(
          GetWebhookRequest.$_createMessage);
  static GetWebhookRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get webhookId => $_getSZ(0);
  @$pb.TagNumber(1)
  set webhookId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasWebhookId() => $_has(0);
  @$pb.TagNumber(1)
  void clearWebhookId() => $_clearField(1);
}

class RevokeWebhookRequest extends $pb.GeneratedMessage {
  factory RevokeWebhookRequest({
    $core.String? webhookId,
  }) {
    final result = RevokeWebhookRequest._();
    if (webhookId != null) result.webhookId = webhookId;
    return result;
  }

  RevokeWebhookRequest._();

  factory RevokeWebhookRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeWebhookRequest()..mergeFromBuffer(data, registry);
  factory RevokeWebhookRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeWebhookRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevokeWebhookRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RevokeWebhookRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'webhookId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeWebhookRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeWebhookRequest copyWith(void Function(RevokeWebhookRequest) updates) =>
      super.copyWith((message) => updates(message as RevokeWebhookRequest))
          as RevokeWebhookRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RevokeWebhookRequest() / RevokeWebhookRequest.new instead')
  static RevokeWebhookRequest create() => RevokeWebhookRequest._();
  static $pb.GeneratedMessage $_createMessage() => RevokeWebhookRequest._();
  @$core.override
  RevokeWebhookRequest createEmptyInstance() => RevokeWebhookRequest._();
  @$core.pragma('dart2js:noInline')
  static RevokeWebhookRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RevokeWebhookRequest>(
          RevokeWebhookRequest.$_createMessage);
  static RevokeWebhookRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get webhookId => $_getSZ(0);
  @$pb.TagNumber(1)
  set webhookId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasWebhookId() => $_has(0);
  @$pb.TagNumber(1)
  void clearWebhookId() => $_clearField(1);
}

class DeleteWebhookRequest extends $pb.GeneratedMessage {
  factory DeleteWebhookRequest({
    $core.String? webhookId,
  }) {
    final result = DeleteWebhookRequest._();
    if (webhookId != null) result.webhookId = webhookId;
    return result;
  }

  DeleteWebhookRequest._();

  factory DeleteWebhookRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteWebhookRequest()..mergeFromBuffer(data, registry);
  factory DeleteWebhookRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteWebhookRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteWebhookRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteWebhookRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'webhookId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteWebhookRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteWebhookRequest copyWith(void Function(DeleteWebhookRequest) updates) =>
      super.copyWith((message) => updates(message as DeleteWebhookRequest))
          as DeleteWebhookRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteWebhookRequest() / DeleteWebhookRequest.new instead')
  static DeleteWebhookRequest create() => DeleteWebhookRequest._();
  static $pb.GeneratedMessage $_createMessage() => DeleteWebhookRequest._();
  @$core.override
  DeleteWebhookRequest createEmptyInstance() => DeleteWebhookRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteWebhookRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteWebhookRequest>(
          DeleteWebhookRequest.$_createMessage);
  static DeleteWebhookRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get webhookId => $_getSZ(0);
  @$pb.TagNumber(1)
  set webhookId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasWebhookId() => $_has(0);
  @$pb.TagNumber(1)
  void clearWebhookId() => $_clearField(1);
}

class DeleteWebhookResponse extends $pb.GeneratedMessage {
  factory DeleteWebhookResponse() => DeleteWebhookResponse._();

  DeleteWebhookResponse._();

  factory DeleteWebhookResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteWebhookResponse()..mergeFromBuffer(data, registry);
  factory DeleteWebhookResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteWebhookResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteWebhookResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteWebhookResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteWebhookResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteWebhookResponse copyWith(
          void Function(DeleteWebhookResponse) updates) =>
      super.copyWith((message) => updates(message as DeleteWebhookResponse))
          as DeleteWebhookResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteWebhookResponse() / DeleteWebhookResponse.new instead')
  static DeleteWebhookResponse create() => DeleteWebhookResponse._();
  static $pb.GeneratedMessage $_createMessage() => DeleteWebhookResponse._();
  @$core.override
  DeleteWebhookResponse createEmptyInstance() => DeleteWebhookResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteWebhookResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteWebhookResponse>(
          DeleteWebhookResponse.$_createMessage);
  static DeleteWebhookResponse? _defaultInstance;
}

class WebhookToolDescriptor extends $pb.GeneratedMessage {
  factory WebhookToolDescriptor({
    $core.String? toolName,
    $core.String? description,
    $2.Struct? schema,
    $core.bool? readOnly,
    $3.ToolPolicy? policy,
  }) {
    final result = WebhookToolDescriptor._();
    if (toolName != null) result.toolName = toolName;
    if (description != null) result.description = description;
    if (schema != null) result.schema = schema;
    if (readOnly != null) result.readOnly = readOnly;
    if (policy != null) result.policy = policy;
    return result;
  }

  WebhookToolDescriptor._();

  factory WebhookToolDescriptor.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WebhookToolDescriptor()..mergeFromBuffer(data, registry);
  factory WebhookToolDescriptor.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WebhookToolDescriptor()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WebhookToolDescriptor',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: WebhookToolDescriptor.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'toolName')
    ..aOS(2, _omitFieldNames ? '' : 'description')
    ..aOM<$2.Struct>(3, _omitFieldNames ? '' : 'schema',
        subBuilder: $2.Struct.$_createMessage)
    ..aOB(4, _omitFieldNames ? '' : 'readOnly')
    ..aE<$3.ToolPolicy>(5, _omitFieldNames ? '' : 'policy',
        enumValues: $3.ToolPolicy.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WebhookToolDescriptor clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WebhookToolDescriptor copyWith(
          void Function(WebhookToolDescriptor) updates) =>
      super.copyWith((message) => updates(message as WebhookToolDescriptor))
          as WebhookToolDescriptor;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use WebhookToolDescriptor() / WebhookToolDescriptor.new instead')
  static WebhookToolDescriptor create() => WebhookToolDescriptor._();
  static $pb.GeneratedMessage $_createMessage() => WebhookToolDescriptor._();
  @$core.override
  WebhookToolDescriptor createEmptyInstance() => WebhookToolDescriptor._();
  @$core.pragma('dart2js:noInline')
  static WebhookToolDescriptor getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<WebhookToolDescriptor>(
          WebhookToolDescriptor.$_createMessage);
  static WebhookToolDescriptor? _defaultInstance;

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
  $core.bool get readOnly => $_getBF(3);
  @$pb.TagNumber(4)
  set readOnly($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasReadOnly() => $_has(3);
  @$pb.TagNumber(4)
  void clearReadOnly() => $_clearField(4);

  @$pb.TagNumber(5)
  $3.ToolPolicy get policy => $_getN(4);
  @$pb.TagNumber(5)
  set policy($3.ToolPolicy value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasPolicy() => $_has(4);
  @$pb.TagNumber(5)
  void clearPolicy() => $_clearField(5);
}

class ListWebhookToolsRequest extends $pb.GeneratedMessage {
  factory ListWebhookToolsRequest() => ListWebhookToolsRequest._();

  ListWebhookToolsRequest._();

  factory ListWebhookToolsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWebhookToolsRequest()..mergeFromBuffer(data, registry);
  factory ListWebhookToolsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWebhookToolsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListWebhookToolsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListWebhookToolsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWebhookToolsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWebhookToolsRequest copyWith(
          void Function(ListWebhookToolsRequest) updates) =>
      super.copyWith((message) => updates(message as ListWebhookToolsRequest))
          as ListWebhookToolsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListWebhookToolsRequest() / ListWebhookToolsRequest.new instead')
  static ListWebhookToolsRequest create() => ListWebhookToolsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListWebhookToolsRequest._();
  @$core.override
  ListWebhookToolsRequest createEmptyInstance() => ListWebhookToolsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListWebhookToolsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListWebhookToolsRequest>(
          ListWebhookToolsRequest.$_createMessage);
  static ListWebhookToolsRequest? _defaultInstance;
}

class ListWebhookToolsResponse extends $pb.GeneratedMessage {
  factory ListWebhookToolsResponse({
    $core.Iterable<WebhookToolDescriptor>? tools,
  }) {
    final result = ListWebhookToolsResponse._();
    if (tools != null) result.tools.addAll(tools);
    return result;
  }

  ListWebhookToolsResponse._();

  factory ListWebhookToolsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWebhookToolsResponse()..mergeFromBuffer(data, registry);
  factory ListWebhookToolsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWebhookToolsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListWebhookToolsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListWebhookToolsResponse.$_createMessage)
    ..pPM<WebhookToolDescriptor>(1, _omitFieldNames ? '' : 'tools',
        subBuilder: WebhookToolDescriptor.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWebhookToolsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWebhookToolsResponse copyWith(
          void Function(ListWebhookToolsResponse) updates) =>
      super.copyWith((message) => updates(message as ListWebhookToolsResponse))
          as ListWebhookToolsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListWebhookToolsResponse() / ListWebhookToolsResponse.new instead')
  static ListWebhookToolsResponse create() => ListWebhookToolsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListWebhookToolsResponse._();
  @$core.override
  ListWebhookToolsResponse createEmptyInstance() =>
      ListWebhookToolsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListWebhookToolsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListWebhookToolsResponse>(
          ListWebhookToolsResponse.$_createMessage);
  static ListWebhookToolsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<WebhookToolDescriptor> get tools => $_getList(0);
}

class CallWebhookToolRequest extends $pb.GeneratedMessage {
  factory CallWebhookToolRequest({
    $core.String? runId,
    $core.String? approvalId,
    $core.String? toolName,
    $2.Struct? args,
  }) {
    final result = CallWebhookToolRequest._();
    if (runId != null) result.runId = runId;
    if (approvalId != null) result.approvalId = approvalId;
    if (toolName != null) result.toolName = toolName;
    if (args != null) result.args = args;
    return result;
  }

  CallWebhookToolRequest._();

  factory CallWebhookToolRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallWebhookToolRequest()..mergeFromBuffer(data, registry);
  factory CallWebhookToolRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallWebhookToolRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CallWebhookToolRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CallWebhookToolRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..aOS(2, _omitFieldNames ? '' : 'approvalId')
    ..aOS(3, _omitFieldNames ? '' : 'toolName')
    ..aOM<$2.Struct>(4, _omitFieldNames ? '' : 'args',
        subBuilder: $2.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallWebhookToolRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallWebhookToolRequest copyWith(
          void Function(CallWebhookToolRequest) updates) =>
      super.copyWith((message) => updates(message as CallWebhookToolRequest))
          as CallWebhookToolRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CallWebhookToolRequest() / CallWebhookToolRequest.new instead')
  static CallWebhookToolRequest create() => CallWebhookToolRequest._();
  static $pb.GeneratedMessage $_createMessage() => CallWebhookToolRequest._();
  @$core.override
  CallWebhookToolRequest createEmptyInstance() => CallWebhookToolRequest._();
  @$core.pragma('dart2js:noInline')
  static CallWebhookToolRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CallWebhookToolRequest>(
          CallWebhookToolRequest.$_createMessage);
  static CallWebhookToolRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get runId => $_getSZ(0);
  @$pb.TagNumber(1)
  set runId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRunId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRunId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get approvalId => $_getSZ(1);
  @$pb.TagNumber(2)
  set approvalId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasApprovalId() => $_has(1);
  @$pb.TagNumber(2)
  void clearApprovalId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get toolName => $_getSZ(2);
  @$pb.TagNumber(3)
  set toolName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasToolName() => $_has(2);
  @$pb.TagNumber(3)
  void clearToolName() => $_clearField(3);

  @$pb.TagNumber(4)
  $2.Struct get args => $_getN(3);
  @$pb.TagNumber(4)
  set args($2.Struct value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasArgs() => $_has(3);
  @$pb.TagNumber(4)
  void clearArgs() => $_clearField(4);
  @$pb.TagNumber(4)
  $2.Struct ensureArgs() => $_ensure(3);
}

class CallWebhookToolResponse extends $pb.GeneratedMessage {
  factory CallWebhookToolResponse({
    $2.Struct? result,
  }) {
    final result$ = CallWebhookToolResponse._();
    if (result != null) result$.result = result;
    return result$;
  }

  CallWebhookToolResponse._();

  factory CallWebhookToolResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallWebhookToolResponse()..mergeFromBuffer(data, registry);
  factory CallWebhookToolResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallWebhookToolResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CallWebhookToolResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CallWebhookToolResponse.$_createMessage)
    ..aOM<$2.Struct>(1, _omitFieldNames ? '' : 'result',
        subBuilder: $2.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallWebhookToolResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallWebhookToolResponse copyWith(
          void Function(CallWebhookToolResponse) updates) =>
      super.copyWith((message) => updates(message as CallWebhookToolResponse))
          as CallWebhookToolResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CallWebhookToolResponse() / CallWebhookToolResponse.new instead')
  static CallWebhookToolResponse create() => CallWebhookToolResponse._();
  static $pb.GeneratedMessage $_createMessage() => CallWebhookToolResponse._();
  @$core.override
  CallWebhookToolResponse createEmptyInstance() => CallWebhookToolResponse._();
  @$core.pragma('dart2js:noInline')
  static CallWebhookToolResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CallWebhookToolResponse>(
          CallWebhookToolResponse.$_createMessage);
  static CallWebhookToolResponse? _defaultInstance;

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
