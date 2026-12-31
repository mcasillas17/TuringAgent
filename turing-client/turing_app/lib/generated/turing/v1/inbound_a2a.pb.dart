// This is a generated file - do not edit.
//
// Generated from turing/v1/inbound_a2a.proto.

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

import 'inbound_a2a.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'inbound_a2a.pbenum.dart';

/// Metadata for a registered inbound A2A v1.0 peer credential. Never contains
/// the raw bearer token or its stored SHA-256 digest.
class InboundA2aPeer extends $pb.GeneratedMessage {
  factory InboundA2aPeer({
    $core.String? peerId,
    $core.String? name,
    $core.String? tokenHint,
    $core.Iterable<InboundA2aScope>? scopes,
    $core.Iterable<$core.String>? allowedSessionIds,
    $core.Iterable<$core.String>? allowedTools,
    $core.Iterable<$core.String>? allowedSkills,
    $core.int? maxRequestsPerMinute,
    $core.int? maxResponseBytes,
    InboundA2aPeerStatus? status,
    $1.Timestamp? createdAt,
    $1.Timestamp? updatedAt,
    $1.Timestamp? revokedAt,
    $1.Timestamp? lastUsedAt,
  }) {
    final result = InboundA2aPeer._();
    if (peerId != null) result.peerId = peerId;
    if (name != null) result.name = name;
    if (tokenHint != null) result.tokenHint = tokenHint;
    if (scopes != null) result.scopes.addAll(scopes);
    if (allowedSessionIds != null)
      result.allowedSessionIds.addAll(allowedSessionIds);
    if (allowedTools != null) result.allowedTools.addAll(allowedTools);
    if (allowedSkills != null) result.allowedSkills.addAll(allowedSkills);
    if (maxRequestsPerMinute != null)
      result.maxRequestsPerMinute = maxRequestsPerMinute;
    if (maxResponseBytes != null) result.maxResponseBytes = maxResponseBytes;
    if (status != null) result.status = status;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    if (revokedAt != null) result.revokedAt = revokedAt;
    if (lastUsedAt != null) result.lastUsedAt = lastUsedAt;
    return result;
  }

  InboundA2aPeer._();

  factory InboundA2aPeer.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InboundA2aPeer()..mergeFromBuffer(data, registry);
  factory InboundA2aPeer.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InboundA2aPeer()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'InboundA2aPeer',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: InboundA2aPeer.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'peerId')
    ..aOS(2, _omitFieldNames ? '' : 'name')
    ..aOS(3, _omitFieldNames ? '' : 'tokenHint')
    ..pc<InboundA2aScope>(
        4, _omitFieldNames ? '' : 'scopes', $pb.PbFieldType.KE,
        valueOf: InboundA2aScope.valueOf,
        enumValues: InboundA2aScope.values,
        defaultEnumValue: InboundA2aScope.INBOUND_A2A_SCOPE_UNSPECIFIED)
    ..pPS(5, _omitFieldNames ? '' : 'allowedSessionIds')
    ..pPS(6, _omitFieldNames ? '' : 'allowedTools')
    ..pPS(7, _omitFieldNames ? '' : 'allowedSkills')
    ..aI(8, _omitFieldNames ? '' : 'maxRequestsPerMinute')
    ..aI(9, _omitFieldNames ? '' : 'maxResponseBytes')
    ..aE<InboundA2aPeerStatus>(10, _omitFieldNames ? '' : 'status',
        enumValues: InboundA2aPeerStatus.values)
    ..aOM<$1.Timestamp>(11, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(12, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(13, _omitFieldNames ? '' : 'revokedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(14, _omitFieldNames ? '' : 'lastUsedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InboundA2aPeer clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InboundA2aPeer copyWith(void Function(InboundA2aPeer) updates) =>
      super.copyWith((message) => updates(message as InboundA2aPeer))
          as InboundA2aPeer;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use InboundA2aPeer() / InboundA2aPeer.new instead')
  static InboundA2aPeer create() => InboundA2aPeer._();
  static $pb.GeneratedMessage $_createMessage() => InboundA2aPeer._();
  @$core.override
  InboundA2aPeer createEmptyInstance() => InboundA2aPeer._();
  @$core.pragma('dart2js:noInline')
  static InboundA2aPeer getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<InboundA2aPeer>(
          InboundA2aPeer.$_createMessage);
  static InboundA2aPeer? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get peerId => $_getSZ(0);
  @$pb.TagNumber(1)
  set peerId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPeerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearPeerId() => $_clearField(1);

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
  $pb.PbList<InboundA2aScope> get scopes => $_getList(3);

  @$pb.TagNumber(5)
  $pb.PbList<$core.String> get allowedSessionIds => $_getList(4);

  @$pb.TagNumber(6)
  $pb.PbList<$core.String> get allowedTools => $_getList(5);

  @$pb.TagNumber(7)
  $pb.PbList<$core.String> get allowedSkills => $_getList(6);

  @$pb.TagNumber(8)
  $core.int get maxRequestsPerMinute => $_getIZ(7);
  @$pb.TagNumber(8)
  set maxRequestsPerMinute($core.int value) => $_setSignedInt32(7, value);
  @$pb.TagNumber(8)
  $core.bool hasMaxRequestsPerMinute() => $_has(7);
  @$pb.TagNumber(8)
  void clearMaxRequestsPerMinute() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.int get maxResponseBytes => $_getIZ(8);
  @$pb.TagNumber(9)
  set maxResponseBytes($core.int value) => $_setSignedInt32(8, value);
  @$pb.TagNumber(9)
  $core.bool hasMaxResponseBytes() => $_has(8);
  @$pb.TagNumber(9)
  void clearMaxResponseBytes() => $_clearField(9);

  @$pb.TagNumber(10)
  InboundA2aPeerStatus get status => $_getN(9);
  @$pb.TagNumber(10)
  set status(InboundA2aPeerStatus value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasStatus() => $_has(9);
  @$pb.TagNumber(10)
  void clearStatus() => $_clearField(10);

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

  @$pb.TagNumber(12)
  $1.Timestamp get updatedAt => $_getN(11);
  @$pb.TagNumber(12)
  set updatedAt($1.Timestamp value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasUpdatedAt() => $_has(11);
  @$pb.TagNumber(12)
  void clearUpdatedAt() => $_clearField(12);
  @$pb.TagNumber(12)
  $1.Timestamp ensureUpdatedAt() => $_ensure(11);

  @$pb.TagNumber(13)
  $1.Timestamp get revokedAt => $_getN(12);
  @$pb.TagNumber(13)
  set revokedAt($1.Timestamp value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasRevokedAt() => $_has(12);
  @$pb.TagNumber(13)
  void clearRevokedAt() => $_clearField(13);
  @$pb.TagNumber(13)
  $1.Timestamp ensureRevokedAt() => $_ensure(12);

  @$pb.TagNumber(14)
  $1.Timestamp get lastUsedAt => $_getN(13);
  @$pb.TagNumber(14)
  set lastUsedAt($1.Timestamp value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasLastUsedAt() => $_has(13);
  @$pb.TagNumber(14)
  void clearLastUsedAt() => $_clearField(14);
  @$pb.TagNumber(14)
  $1.Timestamp ensureLastUsedAt() => $_ensure(13);
}

class CreateInboundA2aPeerRequest extends $pb.GeneratedMessage {
  factory CreateInboundA2aPeerRequest({
    $core.String? name,
    $core.Iterable<InboundA2aScope>? scopes,
    $core.Iterable<$core.String>? allowedSessionIds,
    $core.Iterable<$core.String>? allowedTools,
    $core.Iterable<$core.String>? allowedSkills,
    $core.int? maxRequestsPerMinute,
    $core.int? maxResponseBytes,
  }) {
    final result = CreateInboundA2aPeerRequest._();
    if (name != null) result.name = name;
    if (scopes != null) result.scopes.addAll(scopes);
    if (allowedSessionIds != null)
      result.allowedSessionIds.addAll(allowedSessionIds);
    if (allowedTools != null) result.allowedTools.addAll(allowedTools);
    if (allowedSkills != null) result.allowedSkills.addAll(allowedSkills);
    if (maxRequestsPerMinute != null)
      result.maxRequestsPerMinute = maxRequestsPerMinute;
    if (maxResponseBytes != null) result.maxResponseBytes = maxResponseBytes;
    return result;
  }

  CreateInboundA2aPeerRequest._();

  factory CreateInboundA2aPeerRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateInboundA2aPeerRequest()..mergeFromBuffer(data, registry);
  factory CreateInboundA2aPeerRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateInboundA2aPeerRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateInboundA2aPeerRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CreateInboundA2aPeerRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'name')
    ..pc<InboundA2aScope>(
        2, _omitFieldNames ? '' : 'scopes', $pb.PbFieldType.KE,
        valueOf: InboundA2aScope.valueOf,
        enumValues: InboundA2aScope.values,
        defaultEnumValue: InboundA2aScope.INBOUND_A2A_SCOPE_UNSPECIFIED)
    ..pPS(3, _omitFieldNames ? '' : 'allowedSessionIds')
    ..pPS(4, _omitFieldNames ? '' : 'allowedTools')
    ..pPS(5, _omitFieldNames ? '' : 'allowedSkills')
    ..aI(6, _omitFieldNames ? '' : 'maxRequestsPerMinute')
    ..aI(7, _omitFieldNames ? '' : 'maxResponseBytes')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateInboundA2aPeerRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateInboundA2aPeerRequest copyWith(
          void Function(CreateInboundA2aPeerRequest) updates) =>
      super.copyWith(
              (message) => updates(message as CreateInboundA2aPeerRequest))
          as CreateInboundA2aPeerRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CreateInboundA2aPeerRequest() / CreateInboundA2aPeerRequest.new instead')
  static CreateInboundA2aPeerRequest create() =>
      CreateInboundA2aPeerRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      CreateInboundA2aPeerRequest._();
  @$core.override
  CreateInboundA2aPeerRequest createEmptyInstance() =>
      CreateInboundA2aPeerRequest._();
  @$core.pragma('dart2js:noInline')
  static CreateInboundA2aPeerRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateInboundA2aPeerRequest>(
          CreateInboundA2aPeerRequest.$_createMessage);
  static CreateInboundA2aPeerRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get name => $_getSZ(0);
  @$pb.TagNumber(1)
  set name($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasName() => $_has(0);
  @$pb.TagNumber(1)
  void clearName() => $_clearField(1);

  @$pb.TagNumber(2)
  $pb.PbList<InboundA2aScope> get scopes => $_getList(1);

  @$pb.TagNumber(3)
  $pb.PbList<$core.String> get allowedSessionIds => $_getList(2);

  @$pb.TagNumber(4)
  $pb.PbList<$core.String> get allowedTools => $_getList(3);

  @$pb.TagNumber(5)
  $pb.PbList<$core.String> get allowedSkills => $_getList(4);

  @$pb.TagNumber(6)
  $core.int get maxRequestsPerMinute => $_getIZ(5);
  @$pb.TagNumber(6)
  set maxRequestsPerMinute($core.int value) => $_setSignedInt32(5, value);
  @$pb.TagNumber(6)
  $core.bool hasMaxRequestsPerMinute() => $_has(5);
  @$pb.TagNumber(6)
  void clearMaxRequestsPerMinute() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.int get maxResponseBytes => $_getIZ(6);
  @$pb.TagNumber(7)
  set maxResponseBytes($core.int value) => $_setSignedInt32(6, value);
  @$pb.TagNumber(7)
  $core.bool hasMaxResponseBytes() => $_has(6);
  @$pb.TagNumber(7)
  void clearMaxResponseBytes() => $_clearField(7);
}

class CreateInboundA2aPeerResponse extends $pb.GeneratedMessage {
  factory CreateInboundA2aPeerResponse({
    InboundA2aPeer? peer,
    $core.String? bearerToken,
  }) {
    final result = CreateInboundA2aPeerResponse._();
    if (peer != null) result.peer = peer;
    if (bearerToken != null) result.bearerToken = bearerToken;
    return result;
  }

  CreateInboundA2aPeerResponse._();

  factory CreateInboundA2aPeerResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateInboundA2aPeerResponse()..mergeFromBuffer(data, registry);
  factory CreateInboundA2aPeerResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateInboundA2aPeerResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateInboundA2aPeerResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CreateInboundA2aPeerResponse.$_createMessage)
    ..aOM<InboundA2aPeer>(1, _omitFieldNames ? '' : 'peer',
        subBuilder: InboundA2aPeer.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'bearerToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateInboundA2aPeerResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateInboundA2aPeerResponse copyWith(
          void Function(CreateInboundA2aPeerResponse) updates) =>
      super.copyWith(
              (message) => updates(message as CreateInboundA2aPeerResponse))
          as CreateInboundA2aPeerResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CreateInboundA2aPeerResponse() / CreateInboundA2aPeerResponse.new instead')
  static CreateInboundA2aPeerResponse create() =>
      CreateInboundA2aPeerResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      CreateInboundA2aPeerResponse._();
  @$core.override
  CreateInboundA2aPeerResponse createEmptyInstance() =>
      CreateInboundA2aPeerResponse._();
  @$core.pragma('dart2js:noInline')
  static CreateInboundA2aPeerResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateInboundA2aPeerResponse>(
          CreateInboundA2aPeerResponse.$_createMessage);
  static CreateInboundA2aPeerResponse? _defaultInstance;

  @$pb.TagNumber(1)
  InboundA2aPeer get peer => $_getN(0);
  @$pb.TagNumber(1)
  set peer(InboundA2aPeer value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasPeer() => $_has(0);
  @$pb.TagNumber(1)
  void clearPeer() => $_clearField(1);
  @$pb.TagNumber(1)
  InboundA2aPeer ensurePeer() => $_ensure(0);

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

class ListInboundA2aPeersRequest extends $pb.GeneratedMessage {
  factory ListInboundA2aPeersRequest() => ListInboundA2aPeersRequest._();

  ListInboundA2aPeersRequest._();

  factory ListInboundA2aPeersRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListInboundA2aPeersRequest()..mergeFromBuffer(data, registry);
  factory ListInboundA2aPeersRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListInboundA2aPeersRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListInboundA2aPeersRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListInboundA2aPeersRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListInboundA2aPeersRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListInboundA2aPeersRequest copyWith(
          void Function(ListInboundA2aPeersRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListInboundA2aPeersRequest))
          as ListInboundA2aPeersRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListInboundA2aPeersRequest() / ListInboundA2aPeersRequest.new instead')
  static ListInboundA2aPeersRequest create() => ListInboundA2aPeersRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListInboundA2aPeersRequest._();
  @$core.override
  ListInboundA2aPeersRequest createEmptyInstance() =>
      ListInboundA2aPeersRequest._();
  @$core.pragma('dart2js:noInline')
  static ListInboundA2aPeersRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListInboundA2aPeersRequest>(
          ListInboundA2aPeersRequest.$_createMessage);
  static ListInboundA2aPeersRequest? _defaultInstance;
}

class ListInboundA2aPeersResponse extends $pb.GeneratedMessage {
  factory ListInboundA2aPeersResponse({
    $core.Iterable<InboundA2aPeer>? peers,
  }) {
    final result = ListInboundA2aPeersResponse._();
    if (peers != null) result.peers.addAll(peers);
    return result;
  }

  ListInboundA2aPeersResponse._();

  factory ListInboundA2aPeersResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListInboundA2aPeersResponse()..mergeFromBuffer(data, registry);
  factory ListInboundA2aPeersResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListInboundA2aPeersResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListInboundA2aPeersResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListInboundA2aPeersResponse.$_createMessage)
    ..pPM<InboundA2aPeer>(1, _omitFieldNames ? '' : 'peers',
        subBuilder: InboundA2aPeer.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListInboundA2aPeersResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListInboundA2aPeersResponse copyWith(
          void Function(ListInboundA2aPeersResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListInboundA2aPeersResponse))
          as ListInboundA2aPeersResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListInboundA2aPeersResponse() / ListInboundA2aPeersResponse.new instead')
  static ListInboundA2aPeersResponse create() =>
      ListInboundA2aPeersResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListInboundA2aPeersResponse._();
  @$core.override
  ListInboundA2aPeersResponse createEmptyInstance() =>
      ListInboundA2aPeersResponse._();
  @$core.pragma('dart2js:noInline')
  static ListInboundA2aPeersResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListInboundA2aPeersResponse>(
          ListInboundA2aPeersResponse.$_createMessage);
  static ListInboundA2aPeersResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<InboundA2aPeer> get peers => $_getList(0);
}

class GetInboundA2aPeerRequest extends $pb.GeneratedMessage {
  factory GetInboundA2aPeerRequest({
    $core.String? peerId,
  }) {
    final result = GetInboundA2aPeerRequest._();
    if (peerId != null) result.peerId = peerId;
    return result;
  }

  GetInboundA2aPeerRequest._();

  factory GetInboundA2aPeerRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetInboundA2aPeerRequest()..mergeFromBuffer(data, registry);
  factory GetInboundA2aPeerRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetInboundA2aPeerRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetInboundA2aPeerRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetInboundA2aPeerRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'peerId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetInboundA2aPeerRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetInboundA2aPeerRequest copyWith(
          void Function(GetInboundA2aPeerRequest) updates) =>
      super.copyWith((message) => updates(message as GetInboundA2aPeerRequest))
          as GetInboundA2aPeerRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetInboundA2aPeerRequest() / GetInboundA2aPeerRequest.new instead')
  static GetInboundA2aPeerRequest create() => GetInboundA2aPeerRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetInboundA2aPeerRequest._();
  @$core.override
  GetInboundA2aPeerRequest createEmptyInstance() =>
      GetInboundA2aPeerRequest._();
  @$core.pragma('dart2js:noInline')
  static GetInboundA2aPeerRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetInboundA2aPeerRequest>(
          GetInboundA2aPeerRequest.$_createMessage);
  static GetInboundA2aPeerRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get peerId => $_getSZ(0);
  @$pb.TagNumber(1)
  set peerId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPeerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearPeerId() => $_clearField(1);
}

class UpdateInboundA2aPeerPolicyRequest extends $pb.GeneratedMessage {
  factory UpdateInboundA2aPeerPolicyRequest({
    $core.String? peerId,
    $core.Iterable<InboundA2aScope>? scopes,
    $core.Iterable<$core.String>? allowedSessionIds,
    $core.Iterable<$core.String>? allowedTools,
    $core.Iterable<$core.String>? allowedSkills,
    $core.int? maxRequestsPerMinute,
    $core.int? maxResponseBytes,
  }) {
    final result = UpdateInboundA2aPeerPolicyRequest._();
    if (peerId != null) result.peerId = peerId;
    if (scopes != null) result.scopes.addAll(scopes);
    if (allowedSessionIds != null)
      result.allowedSessionIds.addAll(allowedSessionIds);
    if (allowedTools != null) result.allowedTools.addAll(allowedTools);
    if (allowedSkills != null) result.allowedSkills.addAll(allowedSkills);
    if (maxRequestsPerMinute != null)
      result.maxRequestsPerMinute = maxRequestsPerMinute;
    if (maxResponseBytes != null) result.maxResponseBytes = maxResponseBytes;
    return result;
  }

  UpdateInboundA2aPeerPolicyRequest._();

  factory UpdateInboundA2aPeerPolicyRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateInboundA2aPeerPolicyRequest()..mergeFromBuffer(data, registry);
  factory UpdateInboundA2aPeerPolicyRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateInboundA2aPeerPolicyRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UpdateInboundA2aPeerPolicyRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: UpdateInboundA2aPeerPolicyRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'peerId')
    ..pc<InboundA2aScope>(
        2, _omitFieldNames ? '' : 'scopes', $pb.PbFieldType.KE,
        valueOf: InboundA2aScope.valueOf,
        enumValues: InboundA2aScope.values,
        defaultEnumValue: InboundA2aScope.INBOUND_A2A_SCOPE_UNSPECIFIED)
    ..pPS(3, _omitFieldNames ? '' : 'allowedSessionIds')
    ..pPS(4, _omitFieldNames ? '' : 'allowedTools')
    ..pPS(5, _omitFieldNames ? '' : 'allowedSkills')
    ..aI(6, _omitFieldNames ? '' : 'maxRequestsPerMinute')
    ..aI(7, _omitFieldNames ? '' : 'maxResponseBytes')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateInboundA2aPeerPolicyRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateInboundA2aPeerPolicyRequest copyWith(
          void Function(UpdateInboundA2aPeerPolicyRequest) updates) =>
      super.copyWith((message) =>
              updates(message as UpdateInboundA2aPeerPolicyRequest))
          as UpdateInboundA2aPeerPolicyRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UpdateInboundA2aPeerPolicyRequest() / UpdateInboundA2aPeerPolicyRequest.new instead')
  static UpdateInboundA2aPeerPolicyRequest create() =>
      UpdateInboundA2aPeerPolicyRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      UpdateInboundA2aPeerPolicyRequest._();
  @$core.override
  UpdateInboundA2aPeerPolicyRequest createEmptyInstance() =>
      UpdateInboundA2aPeerPolicyRequest._();
  @$core.pragma('dart2js:noInline')
  static UpdateInboundA2aPeerPolicyRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UpdateInboundA2aPeerPolicyRequest>(
          UpdateInboundA2aPeerPolicyRequest.$_createMessage);
  static UpdateInboundA2aPeerPolicyRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get peerId => $_getSZ(0);
  @$pb.TagNumber(1)
  set peerId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPeerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearPeerId() => $_clearField(1);

  @$pb.TagNumber(2)
  $pb.PbList<InboundA2aScope> get scopes => $_getList(1);

  @$pb.TagNumber(3)
  $pb.PbList<$core.String> get allowedSessionIds => $_getList(2);

  @$pb.TagNumber(4)
  $pb.PbList<$core.String> get allowedTools => $_getList(3);

  @$pb.TagNumber(5)
  $pb.PbList<$core.String> get allowedSkills => $_getList(4);

  @$pb.TagNumber(6)
  $core.int get maxRequestsPerMinute => $_getIZ(5);
  @$pb.TagNumber(6)
  set maxRequestsPerMinute($core.int value) => $_setSignedInt32(5, value);
  @$pb.TagNumber(6)
  $core.bool hasMaxRequestsPerMinute() => $_has(5);
  @$pb.TagNumber(6)
  void clearMaxRequestsPerMinute() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.int get maxResponseBytes => $_getIZ(6);
  @$pb.TagNumber(7)
  set maxResponseBytes($core.int value) => $_setSignedInt32(6, value);
  @$pb.TagNumber(7)
  $core.bool hasMaxResponseBytes() => $_has(6);
  @$pb.TagNumber(7)
  void clearMaxResponseBytes() => $_clearField(7);
}

class RotateInboundA2aPeerTokenRequest extends $pb.GeneratedMessage {
  factory RotateInboundA2aPeerTokenRequest({
    $core.String? peerId,
  }) {
    final result = RotateInboundA2aPeerTokenRequest._();
    if (peerId != null) result.peerId = peerId;
    return result;
  }

  RotateInboundA2aPeerTokenRequest._();

  factory RotateInboundA2aPeerTokenRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RotateInboundA2aPeerTokenRequest()..mergeFromBuffer(data, registry);
  factory RotateInboundA2aPeerTokenRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RotateInboundA2aPeerTokenRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RotateInboundA2aPeerTokenRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RotateInboundA2aPeerTokenRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'peerId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RotateInboundA2aPeerTokenRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RotateInboundA2aPeerTokenRequest copyWith(
          void Function(RotateInboundA2aPeerTokenRequest) updates) =>
      super.copyWith(
              (message) => updates(message as RotateInboundA2aPeerTokenRequest))
          as RotateInboundA2aPeerTokenRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RotateInboundA2aPeerTokenRequest() / RotateInboundA2aPeerTokenRequest.new instead')
  static RotateInboundA2aPeerTokenRequest create() =>
      RotateInboundA2aPeerTokenRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RotateInboundA2aPeerTokenRequest._();
  @$core.override
  RotateInboundA2aPeerTokenRequest createEmptyInstance() =>
      RotateInboundA2aPeerTokenRequest._();
  @$core.pragma('dart2js:noInline')
  static RotateInboundA2aPeerTokenRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RotateInboundA2aPeerTokenRequest>(
          RotateInboundA2aPeerTokenRequest.$_createMessage);
  static RotateInboundA2aPeerTokenRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get peerId => $_getSZ(0);
  @$pb.TagNumber(1)
  set peerId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPeerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearPeerId() => $_clearField(1);
}

class RotateInboundA2aPeerTokenResponse extends $pb.GeneratedMessage {
  factory RotateInboundA2aPeerTokenResponse({
    InboundA2aPeer? peer,
    $core.String? bearerToken,
  }) {
    final result = RotateInboundA2aPeerTokenResponse._();
    if (peer != null) result.peer = peer;
    if (bearerToken != null) result.bearerToken = bearerToken;
    return result;
  }

  RotateInboundA2aPeerTokenResponse._();

  factory RotateInboundA2aPeerTokenResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RotateInboundA2aPeerTokenResponse()..mergeFromBuffer(data, registry);
  factory RotateInboundA2aPeerTokenResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RotateInboundA2aPeerTokenResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RotateInboundA2aPeerTokenResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RotateInboundA2aPeerTokenResponse.$_createMessage)
    ..aOM<InboundA2aPeer>(1, _omitFieldNames ? '' : 'peer',
        subBuilder: InboundA2aPeer.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'bearerToken')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RotateInboundA2aPeerTokenResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RotateInboundA2aPeerTokenResponse copyWith(
          void Function(RotateInboundA2aPeerTokenResponse) updates) =>
      super.copyWith((message) =>
              updates(message as RotateInboundA2aPeerTokenResponse))
          as RotateInboundA2aPeerTokenResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RotateInboundA2aPeerTokenResponse() / RotateInboundA2aPeerTokenResponse.new instead')
  static RotateInboundA2aPeerTokenResponse create() =>
      RotateInboundA2aPeerTokenResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      RotateInboundA2aPeerTokenResponse._();
  @$core.override
  RotateInboundA2aPeerTokenResponse createEmptyInstance() =>
      RotateInboundA2aPeerTokenResponse._();
  @$core.pragma('dart2js:noInline')
  static RotateInboundA2aPeerTokenResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RotateInboundA2aPeerTokenResponse>(
          RotateInboundA2aPeerTokenResponse.$_createMessage);
  static RotateInboundA2aPeerTokenResponse? _defaultInstance;

  @$pb.TagNumber(1)
  InboundA2aPeer get peer => $_getN(0);
  @$pb.TagNumber(1)
  set peer(InboundA2aPeer value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasPeer() => $_has(0);
  @$pb.TagNumber(1)
  void clearPeer() => $_clearField(1);
  @$pb.TagNumber(1)
  InboundA2aPeer ensurePeer() => $_ensure(0);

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

class RevokeInboundA2aPeerRequest extends $pb.GeneratedMessage {
  factory RevokeInboundA2aPeerRequest({
    $core.String? peerId,
  }) {
    final result = RevokeInboundA2aPeerRequest._();
    if (peerId != null) result.peerId = peerId;
    return result;
  }

  RevokeInboundA2aPeerRequest._();

  factory RevokeInboundA2aPeerRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeInboundA2aPeerRequest()..mergeFromBuffer(data, registry);
  factory RevokeInboundA2aPeerRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeInboundA2aPeerRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevokeInboundA2aPeerRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RevokeInboundA2aPeerRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'peerId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeInboundA2aPeerRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeInboundA2aPeerRequest copyWith(
          void Function(RevokeInboundA2aPeerRequest) updates) =>
      super.copyWith(
              (message) => updates(message as RevokeInboundA2aPeerRequest))
          as RevokeInboundA2aPeerRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RevokeInboundA2aPeerRequest() / RevokeInboundA2aPeerRequest.new instead')
  static RevokeInboundA2aPeerRequest create() =>
      RevokeInboundA2aPeerRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RevokeInboundA2aPeerRequest._();
  @$core.override
  RevokeInboundA2aPeerRequest createEmptyInstance() =>
      RevokeInboundA2aPeerRequest._();
  @$core.pragma('dart2js:noInline')
  static RevokeInboundA2aPeerRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RevokeInboundA2aPeerRequest>(
          RevokeInboundA2aPeerRequest.$_createMessage);
  static RevokeInboundA2aPeerRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get peerId => $_getSZ(0);
  @$pb.TagNumber(1)
  set peerId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPeerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearPeerId() => $_clearField(1);
}

class DeleteInboundA2aPeerRequest extends $pb.GeneratedMessage {
  factory DeleteInboundA2aPeerRequest({
    $core.String? peerId,
  }) {
    final result = DeleteInboundA2aPeerRequest._();
    if (peerId != null) result.peerId = peerId;
    return result;
  }

  DeleteInboundA2aPeerRequest._();

  factory DeleteInboundA2aPeerRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteInboundA2aPeerRequest()..mergeFromBuffer(data, registry);
  factory DeleteInboundA2aPeerRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteInboundA2aPeerRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteInboundA2aPeerRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteInboundA2aPeerRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'peerId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteInboundA2aPeerRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteInboundA2aPeerRequest copyWith(
          void Function(DeleteInboundA2aPeerRequest) updates) =>
      super.copyWith(
              (message) => updates(message as DeleteInboundA2aPeerRequest))
          as DeleteInboundA2aPeerRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteInboundA2aPeerRequest() / DeleteInboundA2aPeerRequest.new instead')
  static DeleteInboundA2aPeerRequest create() =>
      DeleteInboundA2aPeerRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      DeleteInboundA2aPeerRequest._();
  @$core.override
  DeleteInboundA2aPeerRequest createEmptyInstance() =>
      DeleteInboundA2aPeerRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteInboundA2aPeerRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteInboundA2aPeerRequest>(
          DeleteInboundA2aPeerRequest.$_createMessage);
  static DeleteInboundA2aPeerRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get peerId => $_getSZ(0);
  @$pb.TagNumber(1)
  set peerId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPeerId() => $_has(0);
  @$pb.TagNumber(1)
  void clearPeerId() => $_clearField(1);
}

class DeleteInboundA2aPeerResponse extends $pb.GeneratedMessage {
  factory DeleteInboundA2aPeerResponse() => DeleteInboundA2aPeerResponse._();

  DeleteInboundA2aPeerResponse._();

  factory DeleteInboundA2aPeerResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteInboundA2aPeerResponse()..mergeFromBuffer(data, registry);
  factory DeleteInboundA2aPeerResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteInboundA2aPeerResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteInboundA2aPeerResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteInboundA2aPeerResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteInboundA2aPeerResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteInboundA2aPeerResponse copyWith(
          void Function(DeleteInboundA2aPeerResponse) updates) =>
      super.copyWith(
              (message) => updates(message as DeleteInboundA2aPeerResponse))
          as DeleteInboundA2aPeerResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteInboundA2aPeerResponse() / DeleteInboundA2aPeerResponse.new instead')
  static DeleteInboundA2aPeerResponse create() =>
      DeleteInboundA2aPeerResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      DeleteInboundA2aPeerResponse._();
  @$core.override
  DeleteInboundA2aPeerResponse createEmptyInstance() =>
      DeleteInboundA2aPeerResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteInboundA2aPeerResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteInboundA2aPeerResponse>(
          DeleteInboundA2aPeerResponse.$_createMessage);
  static DeleteInboundA2aPeerResponse? _defaultInstance;
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
