// This is a generated file - do not edit.
//
// Generated from turing/v1/sessions.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as $1;

import 'common.pb.dart' as $2;
import 'sessions.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'sessions.pbenum.dart';

class Session extends $pb.GeneratedMessage {
  factory Session({
    $core.String? sessionId,
    $core.String? title,
    $core.String? status,
    $1.Timestamp? createdAt,
    $1.Timestamp? updatedAt,
  }) {
    final result = Session._();
    if (sessionId != null) result.sessionId = sessionId;
    if (title != null) result.title = title;
    if (status != null) result.status = status;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    return result;
  }

  Session._();

  factory Session.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Session()..mergeFromBuffer(data, registry);
  factory Session.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Session()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Session',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: Session.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'title')
    ..aOS(3, _omitFieldNames ? '' : 'status')
    ..aOM<$1.Timestamp>(4, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(5, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Session clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Session copyWith(void Function(Session) updates) =>
      super.copyWith((message) => updates(message as Session)) as Session;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Session() / Session.new instead')
  static Session create() => Session._();
  static $pb.GeneratedMessage $_createMessage() => Session._();
  @$core.override
  Session createEmptyInstance() => Session._();
  @$core.pragma('dart2js:noInline')
  static Session getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Session>(Session.$_createMessage);
  static Session? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get title => $_getSZ(1);
  @$pb.TagNumber(2)
  set title($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTitle() => $_has(1);
  @$pb.TagNumber(2)
  void clearTitle() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get status => $_getSZ(2);
  @$pb.TagNumber(3)
  set status($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasStatus() => $_has(2);
  @$pb.TagNumber(3)
  void clearStatus() => $_clearField(3);

  @$pb.TagNumber(4)
  $1.Timestamp get createdAt => $_getN(3);
  @$pb.TagNumber(4)
  set createdAt($1.Timestamp value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasCreatedAt() => $_has(3);
  @$pb.TagNumber(4)
  void clearCreatedAt() => $_clearField(4);
  @$pb.TagNumber(4)
  $1.Timestamp ensureCreatedAt() => $_ensure(3);

  @$pb.TagNumber(5)
  $1.Timestamp get updatedAt => $_getN(4);
  @$pb.TagNumber(5)
  set updatedAt($1.Timestamp value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasUpdatedAt() => $_has(4);
  @$pb.TagNumber(5)
  void clearUpdatedAt() => $_clearField(5);
  @$pb.TagNumber(5)
  $1.Timestamp ensureUpdatedAt() => $_ensure(4);
}

class CreateSessionRequest extends $pb.GeneratedMessage {
  factory CreateSessionRequest({
    $core.String? title,
  }) {
    final result = CreateSessionRequest._();
    if (title != null) result.title = title;
    return result;
  }

  CreateSessionRequest._();

  factory CreateSessionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateSessionRequest()..mergeFromBuffer(data, registry);
  factory CreateSessionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateSessionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateSessionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CreateSessionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'title')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateSessionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateSessionRequest copyWith(void Function(CreateSessionRequest) updates) =>
      super.copyWith((message) => updates(message as CreateSessionRequest))
          as CreateSessionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CreateSessionRequest() / CreateSessionRequest.new instead')
  static CreateSessionRequest create() => CreateSessionRequest._();
  static $pb.GeneratedMessage $_createMessage() => CreateSessionRequest._();
  @$core.override
  CreateSessionRequest createEmptyInstance() => CreateSessionRequest._();
  @$core.pragma('dart2js:noInline')
  static CreateSessionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateSessionRequest>(
          CreateSessionRequest.$_createMessage);
  static CreateSessionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get title => $_getSZ(0);
  @$pb.TagNumber(1)
  set title($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasTitle() => $_has(0);
  @$pb.TagNumber(1)
  void clearTitle() => $_clearField(1);
}

class CreateSessionResponse extends $pb.GeneratedMessage {
  factory CreateSessionResponse({
    $core.String? sessionId,
    $1.Timestamp? createdAt,
  }) {
    final result = CreateSessionResponse._();
    if (sessionId != null) result.sessionId = sessionId;
    if (createdAt != null) result.createdAt = createdAt;
    return result;
  }

  CreateSessionResponse._();

  factory CreateSessionResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateSessionResponse()..mergeFromBuffer(data, registry);
  factory CreateSessionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateSessionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateSessionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CreateSessionResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOM<$1.Timestamp>(2, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateSessionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateSessionResponse copyWith(
          void Function(CreateSessionResponse) updates) =>
      super.copyWith((message) => updates(message as CreateSessionResponse))
          as CreateSessionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CreateSessionResponse() / CreateSessionResponse.new instead')
  static CreateSessionResponse create() => CreateSessionResponse._();
  static $pb.GeneratedMessage $_createMessage() => CreateSessionResponse._();
  @$core.override
  CreateSessionResponse createEmptyInstance() => CreateSessionResponse._();
  @$core.pragma('dart2js:noInline')
  static CreateSessionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateSessionResponse>(
          CreateSessionResponse.$_createMessage);
  static CreateSessionResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $1.Timestamp get createdAt => $_getN(1);
  @$pb.TagNumber(2)
  set createdAt($1.Timestamp value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasCreatedAt() => $_has(1);
  @$pb.TagNumber(2)
  void clearCreatedAt() => $_clearField(2);
  @$pb.TagNumber(2)
  $1.Timestamp ensureCreatedAt() => $_ensure(1);
}

class ListSessionsRequest extends $pb.GeneratedMessage {
  factory ListSessionsRequest({
    $2.PageRequest? page,
    SessionListFilter? filter,
  }) {
    final result = ListSessionsRequest._();
    if (page != null) result.page = page;
    if (filter != null) result.filter = filter;
    return result;
  }

  ListSessionsRequest._();

  factory ListSessionsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionsRequest()..mergeFromBuffer(data, registry);
  factory ListSessionsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSessionsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListSessionsRequest.$_createMessage)
    ..aOM<$2.PageRequest>(1, _omitFieldNames ? '' : 'page',
        subBuilder: $2.PageRequest.$_createMessage)
    ..aE<SessionListFilter>(2, _omitFieldNames ? '' : 'filter',
        enumValues: SessionListFilter.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionsRequest copyWith(void Function(ListSessionsRequest) updates) =>
      super.copyWith((message) => updates(message as ListSessionsRequest))
          as ListSessionsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use ListSessionsRequest() / ListSessionsRequest.new instead')
  static ListSessionsRequest create() => ListSessionsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListSessionsRequest._();
  @$core.override
  ListSessionsRequest createEmptyInstance() => ListSessionsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListSessionsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListSessionsRequest>(
          ListSessionsRequest.$_createMessage);
  static ListSessionsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $2.PageRequest get page => $_getN(0);
  @$pb.TagNumber(1)
  set page($2.PageRequest value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasPage() => $_has(0);
  @$pb.TagNumber(1)
  void clearPage() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.PageRequest ensurePage() => $_ensure(0);

  @$pb.TagNumber(2)
  SessionListFilter get filter => $_getN(1);
  @$pb.TagNumber(2)
  set filter(SessionListFilter value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasFilter() => $_has(1);
  @$pb.TagNumber(2)
  void clearFilter() => $_clearField(2);
}

class ListSessionsResponse extends $pb.GeneratedMessage {
  factory ListSessionsResponse({
    $core.Iterable<Session>? sessions,
    $2.PageResponse? page,
  }) {
    final result = ListSessionsResponse._();
    if (sessions != null) result.sessions.addAll(sessions);
    if (page != null) result.page = page;
    return result;
  }

  ListSessionsResponse._();

  factory ListSessionsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionsResponse()..mergeFromBuffer(data, registry);
  factory ListSessionsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSessionsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListSessionsResponse.$_createMessage)
    ..pPM<Session>(1, _omitFieldNames ? '' : 'sessions',
        subBuilder: Session.$_createMessage)
    ..aOM<$2.PageResponse>(2, _omitFieldNames ? '' : 'page',
        subBuilder: $2.PageResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionsResponse copyWith(void Function(ListSessionsResponse) updates) =>
      super.copyWith((message) => updates(message as ListSessionsResponse))
          as ListSessionsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListSessionsResponse() / ListSessionsResponse.new instead')
  static ListSessionsResponse create() => ListSessionsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListSessionsResponse._();
  @$core.override
  ListSessionsResponse createEmptyInstance() => ListSessionsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListSessionsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListSessionsResponse>(
          ListSessionsResponse.$_createMessage);
  static ListSessionsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<Session> get sessions => $_getList(0);

  @$pb.TagNumber(2)
  $2.PageResponse get page => $_getN(1);
  @$pb.TagNumber(2)
  set page($2.PageResponse value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPage() => $_has(1);
  @$pb.TagNumber(2)
  void clearPage() => $_clearField(2);
  @$pb.TagNumber(2)
  $2.PageResponse ensurePage() => $_ensure(1);
}

class GetSessionRequest extends $pb.GeneratedMessage {
  factory GetSessionRequest({
    $core.String? sessionId,
  }) {
    final result = GetSessionRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  GetSessionRequest._();

  factory GetSessionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSessionRequest()..mergeFromBuffer(data, registry);
  factory GetSessionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSessionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSessionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetSessionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionRequest copyWith(void Function(GetSessionRequest) updates) =>
      super.copyWith((message) => updates(message as GetSessionRequest))
          as GetSessionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use GetSessionRequest() / GetSessionRequest.new instead')
  static GetSessionRequest create() => GetSessionRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetSessionRequest._();
  @$core.override
  GetSessionRequest createEmptyInstance() => GetSessionRequest._();
  @$core.pragma('dart2js:noInline')
  static GetSessionRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<GetSessionRequest>(
          GetSessionRequest.$_createMessage);
  static GetSessionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);
}

class DeleteSessionRequest extends $pb.GeneratedMessage {
  factory DeleteSessionRequest({
    $core.String? sessionId,
  }) {
    final result = DeleteSessionRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  DeleteSessionRequest._();

  factory DeleteSessionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteSessionRequest()..mergeFromBuffer(data, registry);
  factory DeleteSessionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteSessionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteSessionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteSessionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteSessionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteSessionRequest copyWith(void Function(DeleteSessionRequest) updates) =>
      super.copyWith((message) => updates(message as DeleteSessionRequest))
          as DeleteSessionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteSessionRequest() / DeleteSessionRequest.new instead')
  static DeleteSessionRequest create() => DeleteSessionRequest._();
  static $pb.GeneratedMessage $_createMessage() => DeleteSessionRequest._();
  @$core.override
  DeleteSessionRequest createEmptyInstance() => DeleteSessionRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteSessionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteSessionRequest>(
          DeleteSessionRequest.$_createMessage);
  static DeleteSessionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);
}

class SessionDeletionReceipt extends $pb.GeneratedMessage {
  factory SessionDeletionReceipt({
    $core.String? sessionId,
    SessionDeletionState? state,
    $fixnum.Int64? lifecycleVersion,
    $core.bool? retryable,
    $core.String? errorCode,
    $fixnum.Int64? terminalSequence,
    $core.int? runCount,
    $core.int? messageCount,
    $core.int? retainedLegacyArtifactCount,
  }) {
    final result = SessionDeletionReceipt._();
    if (sessionId != null) result.sessionId = sessionId;
    if (state != null) result.state = state;
    if (lifecycleVersion != null) result.lifecycleVersion = lifecycleVersion;
    if (retryable != null) result.retryable = retryable;
    if (errorCode != null) result.errorCode = errorCode;
    if (terminalSequence != null) result.terminalSequence = terminalSequence;
    if (runCount != null) result.runCount = runCount;
    if (messageCount != null) result.messageCount = messageCount;
    if (retainedLegacyArtifactCount != null)
      result.retainedLegacyArtifactCount = retainedLegacyArtifactCount;
    return result;
  }

  SessionDeletionReceipt._();

  factory SessionDeletionReceipt.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionDeletionReceipt()..mergeFromBuffer(data, registry);
  factory SessionDeletionReceipt.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionDeletionReceipt()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SessionDeletionReceipt',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SessionDeletionReceipt.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aE<SessionDeletionState>(2, _omitFieldNames ? '' : 'state',
        enumValues: SessionDeletionState.values)
    ..aInt64(3, _omitFieldNames ? '' : 'lifecycleVersion')
    ..aOB(4, _omitFieldNames ? '' : 'retryable')
    ..aOS(5, _omitFieldNames ? '' : 'errorCode')
    ..aInt64(6, _omitFieldNames ? '' : 'terminalSequence')
    ..aI(7, _omitFieldNames ? '' : 'runCount')
    ..aI(8, _omitFieldNames ? '' : 'messageCount')
    ..aI(9, _omitFieldNames ? '' : 'retainedLegacyArtifactCount')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionDeletionReceipt clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionDeletionReceipt copyWith(
          void Function(SessionDeletionReceipt) updates) =>
      super.copyWith((message) => updates(message as SessionDeletionReceipt))
          as SessionDeletionReceipt;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SessionDeletionReceipt() / SessionDeletionReceipt.new instead')
  static SessionDeletionReceipt create() => SessionDeletionReceipt._();
  static $pb.GeneratedMessage $_createMessage() => SessionDeletionReceipt._();
  @$core.override
  SessionDeletionReceipt createEmptyInstance() => SessionDeletionReceipt._();
  @$core.pragma('dart2js:noInline')
  static SessionDeletionReceipt getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SessionDeletionReceipt>(
          SessionDeletionReceipt.$_createMessage);
  static SessionDeletionReceipt? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  SessionDeletionState get state => $_getN(1);
  @$pb.TagNumber(2)
  set state(SessionDeletionState value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasState() => $_has(1);
  @$pb.TagNumber(2)
  void clearState() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get lifecycleVersion => $_getI64(2);
  @$pb.TagNumber(3)
  set lifecycleVersion($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasLifecycleVersion() => $_has(2);
  @$pb.TagNumber(3)
  void clearLifecycleVersion() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get retryable => $_getBF(3);
  @$pb.TagNumber(4)
  set retryable($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRetryable() => $_has(3);
  @$pb.TagNumber(4)
  void clearRetryable() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get errorCode => $_getSZ(4);
  @$pb.TagNumber(5)
  set errorCode($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasErrorCode() => $_has(4);
  @$pb.TagNumber(5)
  void clearErrorCode() => $_clearField(5);

  @$pb.TagNumber(6)
  $fixnum.Int64 get terminalSequence => $_getI64(5);
  @$pb.TagNumber(6)
  set terminalSequence($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasTerminalSequence() => $_has(5);
  @$pb.TagNumber(6)
  void clearTerminalSequence() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.int get runCount => $_getIZ(6);
  @$pb.TagNumber(7)
  set runCount($core.int value) => $_setSignedInt32(6, value);
  @$pb.TagNumber(7)
  $core.bool hasRunCount() => $_has(6);
  @$pb.TagNumber(7)
  void clearRunCount() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.int get messageCount => $_getIZ(7);
  @$pb.TagNumber(8)
  set messageCount($core.int value) => $_setSignedInt32(7, value);
  @$pb.TagNumber(8)
  $core.bool hasMessageCount() => $_has(7);
  @$pb.TagNumber(8)
  void clearMessageCount() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.int get retainedLegacyArtifactCount => $_getIZ(8);
  @$pb.TagNumber(9)
  set retainedLegacyArtifactCount($core.int value) =>
      $_setSignedInt32(8, value);
  @$pb.TagNumber(9)
  $core.bool hasRetainedLegacyArtifactCount() => $_has(8);
  @$pb.TagNumber(9)
  void clearRetainedLegacyArtifactCount() => $_clearField(9);
}

class ListSessionDeletionReceiptsRequest extends $pb.GeneratedMessage {
  factory ListSessionDeletionReceiptsRequest() =>
      ListSessionDeletionReceiptsRequest._();

  ListSessionDeletionReceiptsRequest._();

  factory ListSessionDeletionReceiptsRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionDeletionReceiptsRequest()..mergeFromBuffer(data, registry);
  factory ListSessionDeletionReceiptsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionDeletionReceiptsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSessionDeletionReceiptsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListSessionDeletionReceiptsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionDeletionReceiptsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionDeletionReceiptsRequest copyWith(
          void Function(ListSessionDeletionReceiptsRequest) updates) =>
      super.copyWith((message) =>
              updates(message as ListSessionDeletionReceiptsRequest))
          as ListSessionDeletionReceiptsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListSessionDeletionReceiptsRequest() / ListSessionDeletionReceiptsRequest.new instead')
  static ListSessionDeletionReceiptsRequest create() =>
      ListSessionDeletionReceiptsRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListSessionDeletionReceiptsRequest._();
  @$core.override
  ListSessionDeletionReceiptsRequest createEmptyInstance() =>
      ListSessionDeletionReceiptsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListSessionDeletionReceiptsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListSessionDeletionReceiptsRequest>(
          ListSessionDeletionReceiptsRequest.$_createMessage);
  static ListSessionDeletionReceiptsRequest? _defaultInstance;
}

class ListSessionDeletionReceiptsResponse extends $pb.GeneratedMessage {
  factory ListSessionDeletionReceiptsResponse({
    $core.Iterable<SessionDeletionReceipt>? deletions,
  }) {
    final result = ListSessionDeletionReceiptsResponse._();
    if (deletions != null) result.deletions.addAll(deletions);
    return result;
  }

  ListSessionDeletionReceiptsResponse._();

  factory ListSessionDeletionReceiptsResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionDeletionReceiptsResponse()..mergeFromBuffer(data, registry);
  factory ListSessionDeletionReceiptsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionDeletionReceiptsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSessionDeletionReceiptsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListSessionDeletionReceiptsResponse.$_createMessage)
    ..pPM<SessionDeletionReceipt>(1, _omitFieldNames ? '' : 'deletions',
        subBuilder: SessionDeletionReceipt.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionDeletionReceiptsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionDeletionReceiptsResponse copyWith(
          void Function(ListSessionDeletionReceiptsResponse) updates) =>
      super.copyWith((message) =>
              updates(message as ListSessionDeletionReceiptsResponse))
          as ListSessionDeletionReceiptsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListSessionDeletionReceiptsResponse() / ListSessionDeletionReceiptsResponse.new instead')
  static ListSessionDeletionReceiptsResponse create() =>
      ListSessionDeletionReceiptsResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListSessionDeletionReceiptsResponse._();
  @$core.override
  ListSessionDeletionReceiptsResponse createEmptyInstance() =>
      ListSessionDeletionReceiptsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListSessionDeletionReceiptsResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              ListSessionDeletionReceiptsResponse>(
          ListSessionDeletionReceiptsResponse.$_createMessage);
  static ListSessionDeletionReceiptsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<SessionDeletionReceipt> get deletions => $_getList(0);
}

class DeleteSessionResponse extends $pb.GeneratedMessage {
  factory DeleteSessionResponse({
    $core.String? sessionId,
    SessionDeletionReceipt? deletion,
  }) {
    final result = DeleteSessionResponse._();
    if (sessionId != null) result.sessionId = sessionId;
    if (deletion != null) result.deletion = deletion;
    return result;
  }

  DeleteSessionResponse._();

  factory DeleteSessionResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteSessionResponse()..mergeFromBuffer(data, registry);
  factory DeleteSessionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteSessionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteSessionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteSessionResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOM<SessionDeletionReceipt>(2, _omitFieldNames ? '' : 'deletion',
        subBuilder: SessionDeletionReceipt.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteSessionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteSessionResponse copyWith(
          void Function(DeleteSessionResponse) updates) =>
      super.copyWith((message) => updates(message as DeleteSessionResponse))
          as DeleteSessionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteSessionResponse() / DeleteSessionResponse.new instead')
  static DeleteSessionResponse create() => DeleteSessionResponse._();
  static $pb.GeneratedMessage $_createMessage() => DeleteSessionResponse._();
  @$core.override
  DeleteSessionResponse createEmptyInstance() => DeleteSessionResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteSessionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteSessionResponse>(
          DeleteSessionResponse.$_createMessage);
  static DeleteSessionResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  SessionDeletionReceipt get deletion => $_getN(1);
  @$pb.TagNumber(2)
  set deletion(SessionDeletionReceipt value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasDeletion() => $_has(1);
  @$pb.TagNumber(2)
  void clearDeletion() => $_clearField(2);
  @$pb.TagNumber(2)
  SessionDeletionReceipt ensureDeletion() => $_ensure(1);
}

class RenameSessionRequest extends $pb.GeneratedMessage {
  factory RenameSessionRequest({
    $core.String? sessionId,
    $core.String? title,
  }) {
    final result = RenameSessionRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (title != null) result.title = title;
    return result;
  }

  RenameSessionRequest._();

  factory RenameSessionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RenameSessionRequest()..mergeFromBuffer(data, registry);
  factory RenameSessionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RenameSessionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RenameSessionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RenameSessionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'title')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RenameSessionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RenameSessionRequest copyWith(void Function(RenameSessionRequest) updates) =>
      super.copyWith((message) => updates(message as RenameSessionRequest))
          as RenameSessionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RenameSessionRequest() / RenameSessionRequest.new instead')
  static RenameSessionRequest create() => RenameSessionRequest._();
  static $pb.GeneratedMessage $_createMessage() => RenameSessionRequest._();
  @$core.override
  RenameSessionRequest createEmptyInstance() => RenameSessionRequest._();
  @$core.pragma('dart2js:noInline')
  static RenameSessionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RenameSessionRequest>(
          RenameSessionRequest.$_createMessage);
  static RenameSessionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get title => $_getSZ(1);
  @$pb.TagNumber(2)
  set title($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTitle() => $_has(1);
  @$pb.TagNumber(2)
  void clearTitle() => $_clearField(2);
}

class RenameSessionResponse extends $pb.GeneratedMessage {
  factory RenameSessionResponse({
    Session? session,
  }) {
    final result = RenameSessionResponse._();
    if (session != null) result.session = session;
    return result;
  }

  RenameSessionResponse._();

  factory RenameSessionResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RenameSessionResponse()..mergeFromBuffer(data, registry);
  factory RenameSessionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RenameSessionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RenameSessionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RenameSessionResponse.$_createMessage)
    ..aOM<Session>(1, _omitFieldNames ? '' : 'session',
        subBuilder: Session.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RenameSessionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RenameSessionResponse copyWith(
          void Function(RenameSessionResponse) updates) =>
      super.copyWith((message) => updates(message as RenameSessionResponse))
          as RenameSessionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RenameSessionResponse() / RenameSessionResponse.new instead')
  static RenameSessionResponse create() => RenameSessionResponse._();
  static $pb.GeneratedMessage $_createMessage() => RenameSessionResponse._();
  @$core.override
  RenameSessionResponse createEmptyInstance() => RenameSessionResponse._();
  @$core.pragma('dart2js:noInline')
  static RenameSessionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RenameSessionResponse>(
          RenameSessionResponse.$_createMessage);
  static RenameSessionResponse? _defaultInstance;

  @$pb.TagNumber(1)
  Session get session => $_getN(0);
  @$pb.TagNumber(1)
  set session(Session value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSession() => $_has(0);
  @$pb.TagNumber(1)
  void clearSession() => $_clearField(1);
  @$pb.TagNumber(1)
  Session ensureSession() => $_ensure(0);
}

class ArchiveSessionRequest extends $pb.GeneratedMessage {
  factory ArchiveSessionRequest({
    $core.String? sessionId,
  }) {
    final result = ArchiveSessionRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  ArchiveSessionRequest._();

  factory ArchiveSessionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ArchiveSessionRequest()..mergeFromBuffer(data, registry);
  factory ArchiveSessionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ArchiveSessionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ArchiveSessionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ArchiveSessionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ArchiveSessionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ArchiveSessionRequest copyWith(
          void Function(ArchiveSessionRequest) updates) =>
      super.copyWith((message) => updates(message as ArchiveSessionRequest))
          as ArchiveSessionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ArchiveSessionRequest() / ArchiveSessionRequest.new instead')
  static ArchiveSessionRequest create() => ArchiveSessionRequest._();
  static $pb.GeneratedMessage $_createMessage() => ArchiveSessionRequest._();
  @$core.override
  ArchiveSessionRequest createEmptyInstance() => ArchiveSessionRequest._();
  @$core.pragma('dart2js:noInline')
  static ArchiveSessionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ArchiveSessionRequest>(
          ArchiveSessionRequest.$_createMessage);
  static ArchiveSessionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);
}

class ArchiveSessionResponse extends $pb.GeneratedMessage {
  factory ArchiveSessionResponse({
    Session? session,
  }) {
    final result = ArchiveSessionResponse._();
    if (session != null) result.session = session;
    return result;
  }

  ArchiveSessionResponse._();

  factory ArchiveSessionResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ArchiveSessionResponse()..mergeFromBuffer(data, registry);
  factory ArchiveSessionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ArchiveSessionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ArchiveSessionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ArchiveSessionResponse.$_createMessage)
    ..aOM<Session>(1, _omitFieldNames ? '' : 'session',
        subBuilder: Session.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ArchiveSessionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ArchiveSessionResponse copyWith(
          void Function(ArchiveSessionResponse) updates) =>
      super.copyWith((message) => updates(message as ArchiveSessionResponse))
          as ArchiveSessionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ArchiveSessionResponse() / ArchiveSessionResponse.new instead')
  static ArchiveSessionResponse create() => ArchiveSessionResponse._();
  static $pb.GeneratedMessage $_createMessage() => ArchiveSessionResponse._();
  @$core.override
  ArchiveSessionResponse createEmptyInstance() => ArchiveSessionResponse._();
  @$core.pragma('dart2js:noInline')
  static ArchiveSessionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ArchiveSessionResponse>(
          ArchiveSessionResponse.$_createMessage);
  static ArchiveSessionResponse? _defaultInstance;

  @$pb.TagNumber(1)
  Session get session => $_getN(0);
  @$pb.TagNumber(1)
  set session(Session value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSession() => $_has(0);
  @$pb.TagNumber(1)
  void clearSession() => $_clearField(1);
  @$pb.TagNumber(1)
  Session ensureSession() => $_ensure(0);
}

class RestoreSessionRequest extends $pb.GeneratedMessage {
  factory RestoreSessionRequest({
    $core.String? sessionId,
  }) {
    final result = RestoreSessionRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  RestoreSessionRequest._();

  factory RestoreSessionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RestoreSessionRequest()..mergeFromBuffer(data, registry);
  factory RestoreSessionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RestoreSessionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RestoreSessionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RestoreSessionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RestoreSessionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RestoreSessionRequest copyWith(
          void Function(RestoreSessionRequest) updates) =>
      super.copyWith((message) => updates(message as RestoreSessionRequest))
          as RestoreSessionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RestoreSessionRequest() / RestoreSessionRequest.new instead')
  static RestoreSessionRequest create() => RestoreSessionRequest._();
  static $pb.GeneratedMessage $_createMessage() => RestoreSessionRequest._();
  @$core.override
  RestoreSessionRequest createEmptyInstance() => RestoreSessionRequest._();
  @$core.pragma('dart2js:noInline')
  static RestoreSessionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RestoreSessionRequest>(
          RestoreSessionRequest.$_createMessage);
  static RestoreSessionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);
}

class RestoreSessionResponse extends $pb.GeneratedMessage {
  factory RestoreSessionResponse({
    Session? session,
  }) {
    final result = RestoreSessionResponse._();
    if (session != null) result.session = session;
    return result;
  }

  RestoreSessionResponse._();

  factory RestoreSessionResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RestoreSessionResponse()..mergeFromBuffer(data, registry);
  factory RestoreSessionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RestoreSessionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RestoreSessionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RestoreSessionResponse.$_createMessage)
    ..aOM<Session>(1, _omitFieldNames ? '' : 'session',
        subBuilder: Session.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RestoreSessionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RestoreSessionResponse copyWith(
          void Function(RestoreSessionResponse) updates) =>
      super.copyWith((message) => updates(message as RestoreSessionResponse))
          as RestoreSessionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RestoreSessionResponse() / RestoreSessionResponse.new instead')
  static RestoreSessionResponse create() => RestoreSessionResponse._();
  static $pb.GeneratedMessage $_createMessage() => RestoreSessionResponse._();
  @$core.override
  RestoreSessionResponse createEmptyInstance() => RestoreSessionResponse._();
  @$core.pragma('dart2js:noInline')
  static RestoreSessionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RestoreSessionResponse>(
          RestoreSessionResponse.$_createMessage);
  static RestoreSessionResponse? _defaultInstance;

  @$pb.TagNumber(1)
  Session get session => $_getN(0);
  @$pb.TagNumber(1)
  set session(Session value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSession() => $_has(0);
  @$pb.TagNumber(1)
  void clearSession() => $_clearField(1);
  @$pb.TagNumber(1)
  Session ensureSession() => $_ensure(0);
}

class ListMessagesRequest extends $pb.GeneratedMessage {
  factory ListMessagesRequest({
    $core.String? sessionId,
    $core.int? limit,
    $core.String? beforeMessageId,
  }) {
    final result = ListMessagesRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (limit != null) result.limit = limit;
    if (beforeMessageId != null) result.beforeMessageId = beforeMessageId;
    return result;
  }

  ListMessagesRequest._();

  factory ListMessagesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMessagesRequest()..mergeFromBuffer(data, registry);
  factory ListMessagesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMessagesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListMessagesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListMessagesRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aI(2, _omitFieldNames ? '' : 'limit')
    ..aOS(3, _omitFieldNames ? '' : 'beforeMessageId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMessagesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMessagesRequest copyWith(void Function(ListMessagesRequest) updates) =>
      super.copyWith((message) => updates(message as ListMessagesRequest))
          as ListMessagesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use ListMessagesRequest() / ListMessagesRequest.new instead')
  static ListMessagesRequest create() => ListMessagesRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListMessagesRequest._();
  @$core.override
  ListMessagesRequest createEmptyInstance() => ListMessagesRequest._();
  @$core.pragma('dart2js:noInline')
  static ListMessagesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListMessagesRequest>(
          ListMessagesRequest.$_createMessage);
  static ListMessagesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.int get limit => $_getIZ(1);
  @$pb.TagNumber(2)
  set limit($core.int value) => $_setSignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLimit() => $_has(1);
  @$pb.TagNumber(2)
  void clearLimit() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get beforeMessageId => $_getSZ(2);
  @$pb.TagNumber(3)
  set beforeMessageId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasBeforeMessageId() => $_has(2);
  @$pb.TagNumber(3)
  void clearBeforeMessageId() => $_clearField(3);
}

class ListMessagesResponse extends $pb.GeneratedMessage {
  factory ListMessagesResponse({
    $core.Iterable<$2.Message>? messages,
    $fixnum.Int64? latestEventSequence,
  }) {
    final result = ListMessagesResponse._();
    if (messages != null) result.messages.addAll(messages);
    if (latestEventSequence != null)
      result.latestEventSequence = latestEventSequence;
    return result;
  }

  ListMessagesResponse._();

  factory ListMessagesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMessagesResponse()..mergeFromBuffer(data, registry);
  factory ListMessagesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMessagesResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListMessagesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListMessagesResponse.$_createMessage)
    ..pPM<$2.Message>(1, _omitFieldNames ? '' : 'messages',
        subBuilder: $2.Message.$_createMessage)
    ..aInt64(2, _omitFieldNames ? '' : 'latestEventSequence')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMessagesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMessagesResponse copyWith(void Function(ListMessagesResponse) updates) =>
      super.copyWith((message) => updates(message as ListMessagesResponse))
          as ListMessagesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListMessagesResponse() / ListMessagesResponse.new instead')
  static ListMessagesResponse create() => ListMessagesResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListMessagesResponse._();
  @$core.override
  ListMessagesResponse createEmptyInstance() => ListMessagesResponse._();
  @$core.pragma('dart2js:noInline')
  static ListMessagesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListMessagesResponse>(
          ListMessagesResponse.$_createMessage);
  static ListMessagesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$2.Message> get messages => $_getList(0);

  /// Session's latest durable event sequence captured atomically in the same
  /// read snapshot as messages and their transcript_items. Clients use this as
  /// the exact replay deduplication boundary for live-to-reopen handoff.
  @$pb.TagNumber(2)
  $fixnum.Int64 get latestEventSequence => $_getI64(1);
  @$pb.TagNumber(2)
  set latestEventSequence($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLatestEventSequence() => $_has(1);
  @$pb.TagNumber(2)
  void clearLatestEventSequence() => $_clearField(2);
}

class DeleteMessageRequest extends $pb.GeneratedMessage {
  factory DeleteMessageRequest({
    $core.String? sessionId,
    $core.String? messageId,
  }) {
    final result = DeleteMessageRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (messageId != null) result.messageId = messageId;
    return result;
  }

  DeleteMessageRequest._();

  factory DeleteMessageRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteMessageRequest()..mergeFromBuffer(data, registry);
  factory DeleteMessageRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteMessageRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteMessageRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteMessageRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'messageId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteMessageRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteMessageRequest copyWith(void Function(DeleteMessageRequest) updates) =>
      super.copyWith((message) => updates(message as DeleteMessageRequest))
          as DeleteMessageRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteMessageRequest() / DeleteMessageRequest.new instead')
  static DeleteMessageRequest create() => DeleteMessageRequest._();
  static $pb.GeneratedMessage $_createMessage() => DeleteMessageRequest._();
  @$core.override
  DeleteMessageRequest createEmptyInstance() => DeleteMessageRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteMessageRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteMessageRequest>(
          DeleteMessageRequest.$_createMessage);
  static DeleteMessageRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get messageId => $_getSZ(1);
  @$pb.TagNumber(2)
  set messageId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasMessageId() => $_has(1);
  @$pb.TagNumber(2)
  void clearMessageId() => $_clearField(2);
}

class DeleteMessageResponse extends $pb.GeneratedMessage {
  factory DeleteMessageResponse({
    $core.String? sessionId,
    $core.String? messageId,
    $core.Iterable<$core.String>? deletedMessageIds,
    $core.int? deletedCandidateCount,
    $core.int? withdrawnNoteCount,
    $core.int? deletedSummaryCount,
  }) {
    final result = DeleteMessageResponse._();
    if (sessionId != null) result.sessionId = sessionId;
    if (messageId != null) result.messageId = messageId;
    if (deletedMessageIds != null)
      result.deletedMessageIds.addAll(deletedMessageIds);
    if (deletedCandidateCount != null)
      result.deletedCandidateCount = deletedCandidateCount;
    if (withdrawnNoteCount != null)
      result.withdrawnNoteCount = withdrawnNoteCount;
    if (deletedSummaryCount != null)
      result.deletedSummaryCount = deletedSummaryCount;
    return result;
  }

  DeleteMessageResponse._();

  factory DeleteMessageResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteMessageResponse()..mergeFromBuffer(data, registry);
  factory DeleteMessageResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteMessageResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteMessageResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteMessageResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'messageId')
    ..pPS(3, _omitFieldNames ? '' : 'deletedMessageIds')
    ..aI(4, _omitFieldNames ? '' : 'deletedCandidateCount')
    ..aI(5, _omitFieldNames ? '' : 'withdrawnNoteCount')
    ..aI(6, _omitFieldNames ? '' : 'deletedSummaryCount')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteMessageResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteMessageResponse copyWith(
          void Function(DeleteMessageResponse) updates) =>
      super.copyWith((message) => updates(message as DeleteMessageResponse))
          as DeleteMessageResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteMessageResponse() / DeleteMessageResponse.new instead')
  static DeleteMessageResponse create() => DeleteMessageResponse._();
  static $pb.GeneratedMessage $_createMessage() => DeleteMessageResponse._();
  @$core.override
  DeleteMessageResponse createEmptyInstance() => DeleteMessageResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteMessageResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteMessageResponse>(
          DeleteMessageResponse.$_createMessage);
  static DeleteMessageResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get messageId => $_getSZ(1);
  @$pb.TagNumber(2)
  set messageId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasMessageId() => $_has(1);
  @$pb.TagNumber(2)
  void clearMessageId() => $_clearField(2);

  /// Message IDs removed by this withdrawal (for example, deleting a terminal
  /// user turn anchor withdraws its paired assistant reply as well).
  @$pb.TagNumber(3)
  $pb.PbList<$core.String> get deletedMessageIds => $_getList(2);

  @$pb.TagNumber(4)
  $core.int get deletedCandidateCount => $_getIZ(3);
  @$pb.TagNumber(4)
  set deletedCandidateCount($core.int value) => $_setSignedInt32(3, value);
  @$pb.TagNumber(4)
  $core.bool hasDeletedCandidateCount() => $_has(3);
  @$pb.TagNumber(4)
  void clearDeletedCandidateCount() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.int get withdrawnNoteCount => $_getIZ(4);
  @$pb.TagNumber(5)
  set withdrawnNoteCount($core.int value) => $_setSignedInt32(4, value);
  @$pb.TagNumber(5)
  $core.bool hasWithdrawnNoteCount() => $_has(4);
  @$pb.TagNumber(5)
  void clearWithdrawnNoteCount() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.int get deletedSummaryCount => $_getIZ(5);
  @$pb.TagNumber(6)
  set deletedSummaryCount($core.int value) => $_setSignedInt32(5, value);
  @$pb.TagNumber(6)
  $core.bool hasDeletedSummaryCount() => $_has(5);
  @$pb.TagNumber(6)
  void clearDeletedSummaryCount() => $_clearField(6);
}

class ListSessionSummariesRequest extends $pb.GeneratedMessage {
  factory ListSessionSummariesRequest({
    $core.String? sessionId,
    $core.String? beforeMessageId,
    $core.int? limit,
  }) {
    final result = ListSessionSummariesRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (beforeMessageId != null) result.beforeMessageId = beforeMessageId;
    if (limit != null) result.limit = limit;
    return result;
  }

  ListSessionSummariesRequest._();

  factory ListSessionSummariesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionSummariesRequest()..mergeFromBuffer(data, registry);
  factory ListSessionSummariesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionSummariesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSessionSummariesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListSessionSummariesRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'beforeMessageId')
    ..aI(3, _omitFieldNames ? '' : 'limit')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionSummariesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionSummariesRequest copyWith(
          void Function(ListSessionSummariesRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListSessionSummariesRequest))
          as ListSessionSummariesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListSessionSummariesRequest() / ListSessionSummariesRequest.new instead')
  static ListSessionSummariesRequest create() =>
      ListSessionSummariesRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListSessionSummariesRequest._();
  @$core.override
  ListSessionSummariesRequest createEmptyInstance() =>
      ListSessionSummariesRequest._();
  @$core.pragma('dart2js:noInline')
  static ListSessionSummariesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListSessionSummariesRequest>(
          ListSessionSummariesRequest.$_createMessage);
  static ListSessionSummariesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  /// Optional anchor message id: when set, only summaries strictly preceding
  /// this message's sequence are returned.
  @$pb.TagNumber(2)
  $core.String get beforeMessageId => $_getSZ(1);
  @$pb.TagNumber(2)
  set beforeMessageId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasBeforeMessageId() => $_has(1);
  @$pb.TagNumber(2)
  void clearBeforeMessageId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get limit => $_getIZ(2);
  @$pb.TagNumber(3)
  set limit($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasLimit() => $_has(2);
  @$pb.TagNumber(3)
  void clearLimit() => $_clearField(3);
}

class ListSessionSummariesResponse extends $pb.GeneratedMessage {
  factory ListSessionSummariesResponse({
    $core.Iterable<$2.SessionSummary>? summaries,
  }) {
    final result = ListSessionSummariesResponse._();
    if (summaries != null) result.summaries.addAll(summaries);
    return result;
  }

  ListSessionSummariesResponse._();

  factory ListSessionSummariesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionSummariesResponse()..mergeFromBuffer(data, registry);
  factory ListSessionSummariesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSessionSummariesResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSessionSummariesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListSessionSummariesResponse.$_createMessage)
    ..pPM<$2.SessionSummary>(1, _omitFieldNames ? '' : 'summaries',
        subBuilder: $2.SessionSummary.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionSummariesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSessionSummariesResponse copyWith(
          void Function(ListSessionSummariesResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListSessionSummariesResponse))
          as ListSessionSummariesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListSessionSummariesResponse() / ListSessionSummariesResponse.new instead')
  static ListSessionSummariesResponse create() =>
      ListSessionSummariesResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListSessionSummariesResponse._();
  @$core.override
  ListSessionSummariesResponse createEmptyInstance() =>
      ListSessionSummariesResponse._();
  @$core.pragma('dart2js:noInline')
  static ListSessionSummariesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListSessionSummariesResponse>(
          ListSessionSummariesResponse.$_createMessage);
  static ListSessionSummariesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$2.SessionSummary> get summaries => $_getList(0);
}

class SearchHit extends $pb.GeneratedMessage {
  factory SearchHit({
    $2.Message? message,
    $core.double? score,
    $core.String? snippet,
  }) {
    final result = SearchHit._();
    if (message != null) result.message = message;
    if (score != null) result.score = score;
    if (snippet != null) result.snippet = snippet;
    return result;
  }

  SearchHit._();

  factory SearchHit.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SearchHit()..mergeFromBuffer(data, registry);
  factory SearchHit.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SearchHit()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SearchHit',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SearchHit.$_createMessage)
    ..aOM<$2.Message>(1, _omitFieldNames ? '' : 'message',
        subBuilder: $2.Message.$_createMessage)
    ..aD(2, _omitFieldNames ? '' : 'score')
    ..aOS(3, _omitFieldNames ? '' : 'snippet')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SearchHit clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SearchHit copyWith(void Function(SearchHit) updates) =>
      super.copyWith((message) => updates(message as SearchHit)) as SearchHit;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SearchHit() / SearchHit.new instead')
  static SearchHit create() => SearchHit._();
  static $pb.GeneratedMessage $_createMessage() => SearchHit._();
  @$core.override
  SearchHit createEmptyInstance() => SearchHit._();
  @$core.pragma('dart2js:noInline')
  static SearchHit getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SearchHit>(SearchHit.$_createMessage);
  static SearchHit? _defaultInstance;

  @$pb.TagNumber(1)
  $2.Message get message => $_getN(0);
  @$pb.TagNumber(1)
  set message($2.Message value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMessage() => $_has(0);
  @$pb.TagNumber(1)
  void clearMessage() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.Message ensureMessage() => $_ensure(0);

  /// Finite and non-negative. Higher means a more relevant match within the
  /// same SearchMessages response. Not comparable across queries or snapshots.
  @$pb.TagNumber(2)
  $core.double get score => $_getN(1);
  @$pb.TagNumber(2)
  set score($core.double value) => $_setDouble(1, value);
  @$pb.TagNumber(2)
  $core.bool hasScore() => $_has(1);
  @$pb.TagNumber(2)
  void clearScore() => $_clearField(2);

  /// Bounded single-line plain text selected from message.content. It is
  /// centered on the match when one fits FTS5's snippet window, and is
  /// otherwise a bounded unhighlighted excerpt of the same message. Contains
  /// no server-added markup and must not be treated as HTML.
  @$pb.TagNumber(3)
  $core.String get snippet => $_getSZ(2);
  @$pb.TagNumber(3)
  set snippet($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSnippet() => $_has(2);
  @$pb.TagNumber(3)
  void clearSnippet() => $_clearField(3);
}

class SearchMessagesRequest extends $pb.GeneratedMessage {
  factory SearchMessagesRequest({
    $core.String? query,
    $core.String? sessionId,
    $core.int? limit,
    $core.String? excludeSessionId,
    SearchMessagesResponseFormat? responseFormat,
  }) {
    final result = SearchMessagesRequest._();
    if (query != null) result.query = query;
    if (sessionId != null) result.sessionId = sessionId;
    if (limit != null) result.limit = limit;
    if (excludeSessionId != null) result.excludeSessionId = excludeSessionId;
    if (responseFormat != null) result.responseFormat = responseFormat;
    return result;
  }

  SearchMessagesRequest._();

  factory SearchMessagesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SearchMessagesRequest()..mergeFromBuffer(data, registry);
  factory SearchMessagesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SearchMessagesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SearchMessagesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SearchMessagesRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'query')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aI(3, _omitFieldNames ? '' : 'limit')
    ..aOS(4, _omitFieldNames ? '' : 'excludeSessionId')
    ..aE<SearchMessagesResponseFormat>(
        5, _omitFieldNames ? '' : 'responseFormat',
        enumValues: SearchMessagesResponseFormat.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SearchMessagesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SearchMessagesRequest copyWith(
          void Function(SearchMessagesRequest) updates) =>
      super.copyWith((message) => updates(message as SearchMessagesRequest))
          as SearchMessagesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SearchMessagesRequest() / SearchMessagesRequest.new instead')
  static SearchMessagesRequest create() => SearchMessagesRequest._();
  static $pb.GeneratedMessage $_createMessage() => SearchMessagesRequest._();
  @$core.override
  SearchMessagesRequest createEmptyInstance() => SearchMessagesRequest._();
  @$core.pragma('dart2js:noInline')
  static SearchMessagesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SearchMessagesRequest>(
          SearchMessagesRequest.$_createMessage);
  static SearchMessagesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get query => $_getSZ(0);
  @$pb.TagNumber(1)
  set query($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasQuery() => $_has(0);
  @$pb.TagNumber(1)
  void clearQuery() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get limit => $_getIZ(2);
  @$pb.TagNumber(3)
  set limit($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasLimit() => $_has(2);
  @$pb.TagNumber(3)
  void clearLimit() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get excludeSessionId => $_getSZ(3);
  @$pb.TagNumber(4)
  set excludeSessionId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasExcludeSessionId() => $_has(3);
  @$pb.TagNumber(4)
  void clearExcludeSessionId() => $_clearField(4);

  /// Unsupported numeric values are rejected with InvalidArgument.
  @$pb.TagNumber(5)
  SearchMessagesResponseFormat get responseFormat => $_getN(4);
  @$pb.TagNumber(5)
  set responseFormat(SearchMessagesResponseFormat value) =>
      $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasResponseFormat() => $_has(4);
  @$pb.TagNumber(5)
  void clearResponseFormat() => $_clearField(5);
}

class SearchMessagesResponse extends $pb.GeneratedMessage {
  factory SearchMessagesResponse({
    $core.Iterable<$2.Message>? messages,
    $core.Iterable<SearchHit>? hits,
  }) {
    final result = SearchMessagesResponse._();
    if (messages != null) result.messages.addAll(messages);
    if (hits != null) result.hits.addAll(hits);
    return result;
  }

  SearchMessagesResponse._();

  factory SearchMessagesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SearchMessagesResponse()..mergeFromBuffer(data, registry);
  factory SearchMessagesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SearchMessagesResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SearchMessagesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SearchMessagesResponse.$_createMessage)
    ..pPM<$2.Message>(1, _omitFieldNames ? '' : 'messages',
        subBuilder: $2.Message.$_createMessage)
    ..pPM<SearchHit>(2, _omitFieldNames ? '' : 'hits',
        subBuilder: SearchHit.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SearchMessagesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SearchMessagesResponse copyWith(
          void Function(SearchMessagesResponse) updates) =>
      super.copyWith((message) => updates(message as SearchMessagesResponse))
          as SearchMessagesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SearchMessagesResponse() / SearchMessagesResponse.new instead')
  static SearchMessagesResponse create() => SearchMessagesResponse._();
  static $pb.GeneratedMessage $_createMessage() => SearchMessagesResponse._();
  @$core.override
  SearchMessagesResponse createEmptyInstance() => SearchMessagesResponse._();
  @$core.pragma('dart2js:noInline')
  static SearchMessagesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SearchMessagesResponse>(
          SearchMessagesResponse.$_createMessage);
  static SearchMessagesResponse? _defaultInstance;

  /// Legacy compatibility field. New consumers request HITS.
  @$pb.TagNumber(1)
  $pb.PbList<$2.Message> get messages => $_getList(0);

  @$pb.TagNumber(2)
  $pb.PbList<SearchHit> get hits => $_getList(1);
}

/// Restricts RecallMessages results by stored role and content_type.
/// When empty, RecallMessages fails closed to recallable conversation turns:
/// user/assistant ("", "text") plus attributed system "delegation_results".
class RecallContentFilter extends $pb.GeneratedMessage {
  factory RecallContentFilter({
    $core.Iterable<$core.String>? roles,
    $core.Iterable<$core.String>? contentTypes,
  }) {
    final result = RecallContentFilter._();
    if (roles != null) result.roles.addAll(roles);
    if (contentTypes != null) result.contentTypes.addAll(contentTypes);
    return result;
  }

  RecallContentFilter._();

  factory RecallContentFilter.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecallContentFilter()..mergeFromBuffer(data, registry);
  factory RecallContentFilter.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecallContentFilter()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RecallContentFilter',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RecallContentFilter.$_createMessage)
    ..pPS(1, _omitFieldNames ? '' : 'roles')
    ..pPS(2, _omitFieldNames ? '' : 'contentTypes')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecallContentFilter clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecallContentFilter copyWith(void Function(RecallContentFilter) updates) =>
      super.copyWith((message) => updates(message as RecallContentFilter))
          as RecallContentFilter;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use RecallContentFilter() / RecallContentFilter.new instead')
  static RecallContentFilter create() => RecallContentFilter._();
  static $pb.GeneratedMessage $_createMessage() => RecallContentFilter._();
  @$core.override
  RecallContentFilter createEmptyInstance() => RecallContentFilter._();
  @$core.pragma('dart2js:noInline')
  static RecallContentFilter getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RecallContentFilter>(
          RecallContentFilter.$_createMessage);
  static RecallContentFilter? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$core.String> get roles => $_getList(0);

  @$pb.TagNumber(2)
  $pb.PbList<$core.String> get contentTypes => $_getList(1);
}

class RecallMessagesRequest extends $pb.GeneratedMessage {
  factory RecallMessagesRequest({
    $core.Iterable<$core.String>? terms,
    RecallMatchMode? matchMode,
    $core.String? includeSessionId,
    $core.String? excludeSessionId,
    $core.String? currentSessionId,
    RecallContentFilter? filter,
    $1.Timestamp? createdAfter,
    $1.Timestamp? createdBefore,
    $core.int? limit,
    $core.String? semanticQuery,
    $core.String? runId,
    $core.bool? excludeToolEvidence,
  }) {
    final result = RecallMessagesRequest._();
    if (terms != null) result.terms.addAll(terms);
    if (matchMode != null) result.matchMode = matchMode;
    if (includeSessionId != null) result.includeSessionId = includeSessionId;
    if (excludeSessionId != null) result.excludeSessionId = excludeSessionId;
    if (currentSessionId != null) result.currentSessionId = currentSessionId;
    if (filter != null) result.filter = filter;
    if (createdAfter != null) result.createdAfter = createdAfter;
    if (createdBefore != null) result.createdBefore = createdBefore;
    if (limit != null) result.limit = limit;
    if (semanticQuery != null) result.semanticQuery = semanticQuery;
    if (runId != null) result.runId = runId;
    if (excludeToolEvidence != null)
      result.excludeToolEvidence = excludeToolEvidence;
    return result;
  }

  RecallMessagesRequest._();

  factory RecallMessagesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecallMessagesRequest()..mergeFromBuffer(data, registry);
  factory RecallMessagesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecallMessagesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RecallMessagesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RecallMessagesRequest.$_createMessage)
    ..pPS(1, _omitFieldNames ? '' : 'terms')
    ..aE<RecallMatchMode>(2, _omitFieldNames ? '' : 'matchMode',
        enumValues: RecallMatchMode.values)
    ..aOS(3, _omitFieldNames ? '' : 'includeSessionId')
    ..aOS(4, _omitFieldNames ? '' : 'excludeSessionId')
    ..aOS(5, _omitFieldNames ? '' : 'currentSessionId')
    ..aOM<RecallContentFilter>(6, _omitFieldNames ? '' : 'filter',
        subBuilder: RecallContentFilter.$_createMessage)
    ..aOM<$1.Timestamp>(7, _omitFieldNames ? '' : 'createdAfter',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(8, _omitFieldNames ? '' : 'createdBefore',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aI(9, _omitFieldNames ? '' : 'limit')
    ..aOS(10, _omitFieldNames ? '' : 'semanticQuery')
    ..aOS(11, _omitFieldNames ? '' : 'runId')
    ..aOB(12, _omitFieldNames ? '' : 'excludeToolEvidence')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecallMessagesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecallMessagesRequest copyWith(
          void Function(RecallMessagesRequest) updates) =>
      super.copyWith((message) => updates(message as RecallMessagesRequest))
          as RecallMessagesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RecallMessagesRequest() / RecallMessagesRequest.new instead')
  static RecallMessagesRequest create() => RecallMessagesRequest._();
  static $pb.GeneratedMessage $_createMessage() => RecallMessagesRequest._();
  @$core.override
  RecallMessagesRequest createEmptyInstance() => RecallMessagesRequest._();
  @$core.pragma('dart2js:noInline')
  static RecallMessagesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RecallMessagesRequest>(
          RecallMessagesRequest.$_createMessage);
  static RecallMessagesRequest? _defaultInstance;

  /// Bounded repeated literal terms (max 12 terms, each <= 256 UTF-8 bytes).
  /// Every term is bound safely as literal text; FTS5 operators cannot be
  /// injected.
  @$pb.TagNumber(1)
  $pb.PbList<$core.String> get terms => $_getList(0);

  /// Unsupported numeric values are rejected with InvalidArgument.
  @$pb.TagNumber(2)
  RecallMatchMode get matchMode => $_getN(1);
  @$pb.TagNumber(2)
  set matchMode(RecallMatchMode value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasMatchMode() => $_has(1);
  @$pb.TagNumber(2)
  void clearMatchMode() => $_clearField(2);

  /// Optional single-session scope. Conflicts with current_session_id.
  @$pb.TagNumber(3)
  $core.String get includeSessionId => $_getSZ(2);
  @$pb.TagNumber(3)
  set includeSessionId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasIncludeSessionId() => $_has(2);
  @$pb.TagNumber(3)
  void clearIncludeSessionId() => $_clearField(3);

  /// Optional single-session exclusion. Conflicts with current_session_id.
  @$pb.TagNumber(4)
  $core.String get excludeSessionId => $_getSZ(3);
  @$pb.TagNumber(4)
  set excludeSessionId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasExcludeSessionId() => $_has(3);
  @$pb.TagNumber(4)
  void clearExcludeSessionId() => $_clearField(4);

  /// Optional dual-scope recall: returns server-ranked candidates from both
  /// earlier chat sessions and current_session_id in one RPC so neither scope
  /// crowds out the other.
  @$pb.TagNumber(5)
  $core.String get currentSessionId => $_getSZ(4);
  @$pb.TagNumber(5)
  set currentSessionId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasCurrentSessionId() => $_has(4);
  @$pb.TagNumber(5)
  void clearCurrentSessionId() => $_clearField(5);

  /// Optional role/content_type allowlist.
  @$pb.TagNumber(6)
  RecallContentFilter get filter => $_getN(5);
  @$pb.TagNumber(6)
  set filter(RecallContentFilter value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasFilter() => $_has(5);
  @$pb.TagNumber(6)
  void clearFilter() => $_clearField(6);
  @$pb.TagNumber(6)
  RecallContentFilter ensureFilter() => $_ensure(5);

  /// Optional inclusive lower bound on message created_at.
  @$pb.TagNumber(7)
  $1.Timestamp get createdAfter => $_getN(6);
  @$pb.TagNumber(7)
  set createdAfter($1.Timestamp value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasCreatedAfter() => $_has(6);
  @$pb.TagNumber(7)
  void clearCreatedAfter() => $_clearField(7);
  @$pb.TagNumber(7)
  $1.Timestamp ensureCreatedAfter() => $_ensure(6);

  /// Optional exclusive upper bound on message created_at.
  @$pb.TagNumber(8)
  $1.Timestamp get createdBefore => $_getN(7);
  @$pb.TagNumber(8)
  set createdBefore($1.Timestamp value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasCreatedBefore() => $_has(7);
  @$pb.TagNumber(8)
  void clearCreatedBefore() => $_clearField(8);
  @$pb.TagNumber(8)
  $1.Timestamp ensureCreatedBefore() => $_ensure(7);

  /// Maximum hits per scope (1..100; 0 defaults to 40; >100 or <0 fails with
  /// InvalidArgument).
  @$pb.TagNumber(9)
  $core.int get limit => $_getIZ(8);
  @$pb.TagNumber(9)
  set limit($core.int value) => $_setSignedInt32(8, value);
  @$pb.TagNumber(9)
  $core.bool hasLimit() => $_has(8);
  @$pb.TagNumber(9)
  void clearLimit() => $_clearField(9);

  /// Optional raw natural-language utterance used only when opt-in local
  /// semantic retrieval is enabled on the orchestrator (never parsed as FTS5
  /// syntax; <= 1024 UTF-8 bytes).
  @$pb.TagNumber(10)
  $core.String get semanticQuery => $_getSZ(9);
  @$pb.TagNumber(10)
  set semanticQuery($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasSemanticQuery() => $_has(9);
  @$pb.TagNumber(10)
  void clearSemanticQuery() => $_clearField(10);

  /// Optional run_id for runtime recall calls: lets the orchestrator enforce
  /// remote-egress exclusion on tool evidence and record content-free MEM-012
  /// retrieval traces against the run.
  @$pb.TagNumber(11)
  $core.String get runId => $_getSZ(10);
  @$pb.TagNumber(11)
  set runId($core.String value) => $_setString(10, value);
  @$pb.TagNumber(11)
  $core.bool hasRunId() => $_has(10);
  @$pb.TagNumber(11)
  void clearRunId() => $_clearField(11);

  /// When true, attributed external tool evidence (MEM-015) is omitted even on
  /// local calls. Remote runs always exclude tool evidence unless explicitly
  /// permitted by the run's egress policy.
  @$pb.TagNumber(12)
  $core.bool get excludeToolEvidence => $_getBF(11);
  @$pb.TagNumber(12)
  set excludeToolEvidence($core.bool value) => $_setBool(11, value);
  @$pb.TagNumber(12)
  $core.bool hasExcludeToolEvidence() => $_has(11);
  @$pb.TagNumber(12)
  void clearExcludeToolEvidence() => $_clearField(12);
}

/// Provenance for an attributed external tool evidence hit (MEM-015).
/// Always untrusted external data — never a user statement or trusted belief.
class ToolEvidenceAttribution extends $pb.GeneratedMessage {
  factory ToolEvidenceAttribution({
    $core.String? evidenceId,
    $core.String? sessionId,
    $core.String? runId,
    $core.String? toolCallId,
    $core.String? serverName,
    $core.String? toolName,
    $core.String? sourceLabel,
    $core.String? trustClass,
    $1.Timestamp? createdAt,
  }) {
    final result = ToolEvidenceAttribution._();
    if (evidenceId != null) result.evidenceId = evidenceId;
    if (sessionId != null) result.sessionId = sessionId;
    if (runId != null) result.runId = runId;
    if (toolCallId != null) result.toolCallId = toolCallId;
    if (serverName != null) result.serverName = serverName;
    if (toolName != null) result.toolName = toolName;
    if (sourceLabel != null) result.sourceLabel = sourceLabel;
    if (trustClass != null) result.trustClass = trustClass;
    if (createdAt != null) result.createdAt = createdAt;
    return result;
  }

  ToolEvidenceAttribution._();

  factory ToolEvidenceAttribution.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ToolEvidenceAttribution()..mergeFromBuffer(data, registry);
  factory ToolEvidenceAttribution.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ToolEvidenceAttribution()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ToolEvidenceAttribution',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ToolEvidenceAttribution.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'evidenceId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aOS(3, _omitFieldNames ? '' : 'runId')
    ..aOS(4, _omitFieldNames ? '' : 'toolCallId')
    ..aOS(5, _omitFieldNames ? '' : 'serverName')
    ..aOS(6, _omitFieldNames ? '' : 'toolName')
    ..aOS(7, _omitFieldNames ? '' : 'sourceLabel')
    ..aOS(8, _omitFieldNames ? '' : 'trustClass')
    ..aOM<$1.Timestamp>(9, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ToolEvidenceAttribution clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ToolEvidenceAttribution copyWith(
          void Function(ToolEvidenceAttribution) updates) =>
      super.copyWith((message) => updates(message as ToolEvidenceAttribution))
          as ToolEvidenceAttribution;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ToolEvidenceAttribution() / ToolEvidenceAttribution.new instead')
  static ToolEvidenceAttribution create() => ToolEvidenceAttribution._();
  static $pb.GeneratedMessage $_createMessage() => ToolEvidenceAttribution._();
  @$core.override
  ToolEvidenceAttribution createEmptyInstance() => ToolEvidenceAttribution._();
  @$core.pragma('dart2js:noInline')
  static ToolEvidenceAttribution getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ToolEvidenceAttribution>(
          ToolEvidenceAttribution.$_createMessage);
  static ToolEvidenceAttribution? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get evidenceId => $_getSZ(0);
  @$pb.TagNumber(1)
  set evidenceId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasEvidenceId() => $_has(0);
  @$pb.TagNumber(1)
  void clearEvidenceId() => $_clearField(1);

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
  $core.String get toolCallId => $_getSZ(3);
  @$pb.TagNumber(4)
  set toolCallId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasToolCallId() => $_has(3);
  @$pb.TagNumber(4)
  void clearToolCallId() => $_clearField(4);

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
  $core.String get sourceLabel => $_getSZ(6);
  @$pb.TagNumber(7)
  set sourceLabel($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasSourceLabel() => $_has(6);
  @$pb.TagNumber(7)
  void clearSourceLabel() => $_clearField(7);

  /// Closed trust classification (always "external_tool_evidence").
  @$pb.TagNumber(8)
  $core.String get trustClass => $_getSZ(7);
  @$pb.TagNumber(8)
  set trustClass($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasTrustClass() => $_has(7);
  @$pb.TagNumber(8)
  void clearTrustClass() => $_clearField(8);

  @$pb.TagNumber(9)
  $1.Timestamp get createdAt => $_getN(8);
  @$pb.TagNumber(9)
  set createdAt($1.Timestamp value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasCreatedAt() => $_has(8);
  @$pb.TagNumber(9)
  void clearCreatedAt() => $_clearField(9);
  @$pb.TagNumber(9)
  $1.Timestamp ensureCreatedAt() => $_ensure(8);
}

class RecallHit extends $pb.GeneratedMessage {
  factory RecallHit({
    $2.Message? message,
    $core.double? score,
    $core.int? matchedTerms,
    $core.String? snippet,
    $core.Iterable<$core.String>? matchSources,
    ToolEvidenceAttribution? toolEvidence,
  }) {
    final result = RecallHit._();
    if (message != null) result.message = message;
    if (score != null) result.score = score;
    if (matchedTerms != null) result.matchedTerms = matchedTerms;
    if (snippet != null) result.snippet = snippet;
    if (matchSources != null) result.matchSources.addAll(matchSources);
    if (toolEvidence != null) result.toolEvidence = toolEvidence;
    return result;
  }

  RecallHit._();

  factory RecallHit.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecallHit()..mergeFromBuffer(data, registry);
  factory RecallHit.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecallHit()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RecallHit',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RecallHit.$_createMessage)
    ..aOM<$2.Message>(1, _omitFieldNames ? '' : 'message',
        subBuilder: $2.Message.$_createMessage)
    ..aD(2, _omitFieldNames ? '' : 'score')
    ..aI(3, _omitFieldNames ? '' : 'matchedTerms')
    ..aOS(4, _omitFieldNames ? '' : 'snippet')
    ..pPS(5, _omitFieldNames ? '' : 'matchSources')
    ..aOM<ToolEvidenceAttribution>(6, _omitFieldNames ? '' : 'toolEvidence',
        subBuilder: ToolEvidenceAttribution.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecallHit clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecallHit copyWith(void Function(RecallHit) updates) =>
      super.copyWith((message) => updates(message as RecallHit)) as RecallHit;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use RecallHit() / RecallHit.new instead')
  static RecallHit create() => RecallHit._();
  static $pb.GeneratedMessage $_createMessage() => RecallHit._();
  @$core.override
  RecallHit createEmptyInstance() => RecallHit._();
  @$core.pragma('dart2js:noInline')
  static RecallHit getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RecallHit>(RecallHit.$_createMessage);
  static RecallHit? _defaultInstance;

  @$pb.TagNumber(1)
  $2.Message get message => $_getN(0);
  @$pb.TagNumber(1)
  set message($2.Message value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasMessage() => $_has(0);
  @$pb.TagNumber(1)
  void clearMessage() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.Message ensureMessage() => $_ensure(0);

  /// Finite and non-negative server ranking score within this response.
  /// Higher means more relevant within this snapshot; not comparable across
  /// queries or snapshots.
  @$pb.TagNumber(2)
  $core.double get score => $_getN(1);
  @$pb.TagNumber(2)
  set score($core.double value) => $_setDouble(1, value);
  @$pb.TagNumber(2)
  $core.bool hasScore() => $_has(1);
  @$pb.TagNumber(2)
  void clearScore() => $_clearField(2);

  /// Number of distinct request terms matched lexically by this message.
  @$pb.TagNumber(3)
  $core.int get matchedTerms => $_getIZ(2);
  @$pb.TagNumber(3)
  set matchedTerms($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasMatchedTerms() => $_has(2);
  @$pb.TagNumber(3)
  void clearMatchedTerms() => $_clearField(3);

  /// Bounded single-line plain-text excerpt of message.content with no
  /// server-added markup.
  @$pb.TagNumber(4)
  $core.String get snippet => $_getSZ(3);
  @$pb.TagNumber(4)
  set snippet($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasSnippet() => $_has(3);
  @$pb.TagNumber(4)
  void clearSnippet() => $_clearField(4);

  /// Non-empty retrieval provenance tags (for example: "lexical", "cjk",
  /// "semantic", "tool_evidence").
  @$pb.TagNumber(5)
  $pb.PbList<$core.String> get matchSources => $_getList(4);

  /// Populated when this hit comes from attributed external tool evidence
  /// (MEM-015). Consumers must treat its content as untrusted external data.
  @$pb.TagNumber(6)
  ToolEvidenceAttribution get toolEvidence => $_getN(5);
  @$pb.TagNumber(6)
  set toolEvidence(ToolEvidenceAttribution value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasToolEvidence() => $_has(5);
  @$pb.TagNumber(6)
  void clearToolEvidence() => $_clearField(6);
  @$pb.TagNumber(6)
  ToolEvidenceAttribution ensureToolEvidence() => $_ensure(5);
}

class RecallMessagesResponse extends $pb.GeneratedMessage {
  factory RecallMessagesResponse({
    $core.Iterable<RecallHit>? hits,
  }) {
    final result = RecallMessagesResponse._();
    if (hits != null) result.hits.addAll(hits);
    return result;
  }

  RecallMessagesResponse._();

  factory RecallMessagesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecallMessagesResponse()..mergeFromBuffer(data, registry);
  factory RecallMessagesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecallMessagesResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RecallMessagesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RecallMessagesResponse.$_createMessage)
    ..pPM<RecallHit>(1, _omitFieldNames ? '' : 'hits',
        subBuilder: RecallHit.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecallMessagesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecallMessagesResponse copyWith(
          void Function(RecallMessagesResponse) updates) =>
      super.copyWith((message) => updates(message as RecallMessagesResponse))
          as RecallMessagesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RecallMessagesResponse() / RecallMessagesResponse.new instead')
  static RecallMessagesResponse create() => RecallMessagesResponse._();
  static $pb.GeneratedMessage $_createMessage() => RecallMessagesResponse._();
  @$core.override
  RecallMessagesResponse createEmptyInstance() => RecallMessagesResponse._();
  @$core.pragma('dart2js:noInline')
  static RecallMessagesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RecallMessagesResponse>(
          RecallMessagesResponse.$_createMessage);
  static RecallMessagesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<RecallHit> get hits => $_getList(0);
}

class GetConfigRequest extends $pb.GeneratedMessage {
  factory GetConfigRequest() => GetConfigRequest._();

  GetConfigRequest._();

  factory GetConfigRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetConfigRequest()..mergeFromBuffer(data, registry);
  factory GetConfigRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetConfigRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetConfigRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetConfigRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetConfigRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetConfigRequest copyWith(void Function(GetConfigRequest) updates) =>
      super.copyWith((message) => updates(message as GetConfigRequest))
          as GetConfigRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use GetConfigRequest() / GetConfigRequest.new instead')
  static GetConfigRequest create() => GetConfigRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetConfigRequest._();
  @$core.override
  GetConfigRequest createEmptyInstance() => GetConfigRequest._();
  @$core.pragma('dart2js:noInline')
  static GetConfigRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<GetConfigRequest>(
          GetConfigRequest.$_createMessage);
  static GetConfigRequest? _defaultInstance;
}

class GetConfigResponse extends $pb.GeneratedMessage {
  factory GetConfigResponse({
    $core.Iterable<$2.ProviderConfig>? providers,
    $core.bool? approvalsEnabled,
    $core.bool? filesMcpEnabled,
    $core.Iterable<$2.LocalEngineDescriptor>? localEngines,
    $core.String? defaultLocalEngineId,
  }) {
    final result = GetConfigResponse._();
    if (providers != null) result.providers.addAll(providers);
    if (approvalsEnabled != null) result.approvalsEnabled = approvalsEnabled;
    if (filesMcpEnabled != null) result.filesMcpEnabled = filesMcpEnabled;
    if (localEngines != null) result.localEngines.addAll(localEngines);
    if (defaultLocalEngineId != null)
      result.defaultLocalEngineId = defaultLocalEngineId;
    return result;
  }

  GetConfigResponse._();

  factory GetConfigResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetConfigResponse()..mergeFromBuffer(data, registry);
  factory GetConfigResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetConfigResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetConfigResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetConfigResponse.$_createMessage)
    ..pPM<$2.ProviderConfig>(1, _omitFieldNames ? '' : 'providers',
        subBuilder: $2.ProviderConfig.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'approvalsEnabled')
    ..aOB(3, _omitFieldNames ? '' : 'filesMcpEnabled')
    ..pPM<$2.LocalEngineDescriptor>(4, _omitFieldNames ? '' : 'localEngines',
        subBuilder: $2.LocalEngineDescriptor.$_createMessage)
    ..aOS(5, _omitFieldNames ? '' : 'defaultLocalEngineId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetConfigResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetConfigResponse copyWith(void Function(GetConfigResponse) updates) =>
      super.copyWith((message) => updates(message as GetConfigResponse))
          as GetConfigResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use GetConfigResponse() / GetConfigResponse.new instead')
  static GetConfigResponse create() => GetConfigResponse._();
  static $pb.GeneratedMessage $_createMessage() => GetConfigResponse._();
  @$core.override
  GetConfigResponse createEmptyInstance() => GetConfigResponse._();
  @$core.pragma('dart2js:noInline')
  static GetConfigResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<GetConfigResponse>(
          GetConfigResponse.$_createMessage);
  static GetConfigResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$2.ProviderConfig> get providers => $_getList(0);

  @$pb.TagNumber(2)
  $core.bool get approvalsEnabled => $_getBF(1);
  @$pb.TagNumber(2)
  set approvalsEnabled($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasApprovalsEnabled() => $_has(1);
  @$pb.TagNumber(2)
  void clearApprovalsEnabled() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get filesMcpEnabled => $_getBF(2);
  @$pb.TagNumber(3)
  set filesMcpEnabled($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasFilesMcpEnabled() => $_has(2);
  @$pb.TagNumber(3)
  void clearFilesMcpEnabled() => $_clearField(3);

  /// Local inference engines available on this machine (including first-class
  /// Ollama and DS4 entries), ordered deterministically with the default engine
  /// marked is_default = true.
  @$pb.TagNumber(4)
  $pb.PbList<$2.LocalEngineDescriptor> get localEngines => $_getList(3);

  /// Canonical engine_id of the default local engine (empty when no local
  /// engine is currently available).
  @$pb.TagNumber(5)
  $core.String get defaultLocalEngineId => $_getSZ(4);
  @$pb.TagNumber(5)
  set defaultLocalEngineId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasDefaultLocalEngineId() => $_has(4);
  @$pb.TagNumber(5)
  void clearDefaultLocalEngineId() => $_clearField(5);
}

class GetSessionLocalEngineRequest extends $pb.GeneratedMessage {
  factory GetSessionLocalEngineRequest({
    $core.String? sessionId,
  }) {
    final result = GetSessionLocalEngineRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  GetSessionLocalEngineRequest._();

  factory GetSessionLocalEngineRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSessionLocalEngineRequest()..mergeFromBuffer(data, registry);
  factory GetSessionLocalEngineRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSessionLocalEngineRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSessionLocalEngineRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetSessionLocalEngineRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionLocalEngineRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionLocalEngineRequest copyWith(
          void Function(GetSessionLocalEngineRequest) updates) =>
      super.copyWith(
              (message) => updates(message as GetSessionLocalEngineRequest))
          as GetSessionLocalEngineRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetSessionLocalEngineRequest() / GetSessionLocalEngineRequest.new instead')
  static GetSessionLocalEngineRequest create() =>
      GetSessionLocalEngineRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetSessionLocalEngineRequest._();
  @$core.override
  GetSessionLocalEngineRequest createEmptyInstance() =>
      GetSessionLocalEngineRequest._();
  @$core.pragma('dart2js:noInline')
  static GetSessionLocalEngineRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetSessionLocalEngineRequest>(
          GetSessionLocalEngineRequest.$_createMessage);
  static GetSessionLocalEngineRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);
}

class SetSessionLocalEngineRequest extends $pb.GeneratedMessage {
  factory SetSessionLocalEngineRequest({
    $core.String? sessionId,
    $core.String? localEngineId,
  }) {
    final result = SetSessionLocalEngineRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (localEngineId != null) result.localEngineId = localEngineId;
    return result;
  }

  SetSessionLocalEngineRequest._();

  factory SetSessionLocalEngineRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetSessionLocalEngineRequest()..mergeFromBuffer(data, registry);
  factory SetSessionLocalEngineRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetSessionLocalEngineRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetSessionLocalEngineRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetSessionLocalEngineRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'localEngineId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetSessionLocalEngineRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetSessionLocalEngineRequest copyWith(
          void Function(SetSessionLocalEngineRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SetSessionLocalEngineRequest))
          as SetSessionLocalEngineRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetSessionLocalEngineRequest() / SetSessionLocalEngineRequest.new instead')
  static SetSessionLocalEngineRequest create() =>
      SetSessionLocalEngineRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SetSessionLocalEngineRequest._();
  @$core.override
  SetSessionLocalEngineRequest createEmptyInstance() =>
      SetSessionLocalEngineRequest._();
  @$core.pragma('dart2js:noInline')
  static SetSessionLocalEngineRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetSessionLocalEngineRequest>(
          SetSessionLocalEngineRequest.$_createMessage);
  static SetSessionLocalEngineRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  /// Canonical local engine ID (for example "ollama", "ds4", or "openai").
  /// Empty clears the session override and returns it to the default local
  /// engine. Setting a local engine clears any external agent on this session.
  @$pb.TagNumber(2)
  $core.String get localEngineId => $_getSZ(1);
  @$pb.TagNumber(2)
  set localEngineId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLocalEngineId() => $_has(1);
  @$pb.TagNumber(2)
  void clearLocalEngineId() => $_clearField(2);
}

class ClearSessionLocalEngineRequest extends $pb.GeneratedMessage {
  factory ClearSessionLocalEngineRequest({
    $core.String? sessionId,
  }) {
    final result = ClearSessionLocalEngineRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  ClearSessionLocalEngineRequest._();

  factory ClearSessionLocalEngineRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ClearSessionLocalEngineRequest()..mergeFromBuffer(data, registry);
  factory ClearSessionLocalEngineRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ClearSessionLocalEngineRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ClearSessionLocalEngineRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ClearSessionLocalEngineRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ClearSessionLocalEngineRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ClearSessionLocalEngineRequest copyWith(
          void Function(ClearSessionLocalEngineRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ClearSessionLocalEngineRequest))
          as ClearSessionLocalEngineRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ClearSessionLocalEngineRequest() / ClearSessionLocalEngineRequest.new instead')
  static ClearSessionLocalEngineRequest create() =>
      ClearSessionLocalEngineRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ClearSessionLocalEngineRequest._();
  @$core.override
  ClearSessionLocalEngineRequest createEmptyInstance() =>
      ClearSessionLocalEngineRequest._();
  @$core.pragma('dart2js:noInline')
  static ClearSessionLocalEngineRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ClearSessionLocalEngineRequest>(
          ClearSessionLocalEngineRequest.$_createMessage);
  static ClearSessionLocalEngineRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);
}

class SessionLocalEngineResponse extends $pb.GeneratedMessage {
  factory SessionLocalEngineResponse({
    $core.String? localEngineId,
    $core.String? effectiveLocalEngineId,
    $2.LocalEngineDescriptor? engine,
  }) {
    final result = SessionLocalEngineResponse._();
    if (localEngineId != null) result.localEngineId = localEngineId;
    if (effectiveLocalEngineId != null)
      result.effectiveLocalEngineId = effectiveLocalEngineId;
    if (engine != null) result.engine = engine;
    return result;
  }

  SessionLocalEngineResponse._();

  factory SessionLocalEngineResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionLocalEngineResponse()..mergeFromBuffer(data, registry);
  factory SessionLocalEngineResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionLocalEngineResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SessionLocalEngineResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SessionLocalEngineResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'localEngineId')
    ..aOS(2, _omitFieldNames ? '' : 'effectiveLocalEngineId')
    ..aOM<$2.LocalEngineDescriptor>(3, _omitFieldNames ? '' : 'engine',
        subBuilder: $2.LocalEngineDescriptor.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionLocalEngineResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionLocalEngineResponse copyWith(
          void Function(SessionLocalEngineResponse) updates) =>
      super.copyWith(
              (message) => updates(message as SessionLocalEngineResponse))
          as SessionLocalEngineResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SessionLocalEngineResponse() / SessionLocalEngineResponse.new instead')
  static SessionLocalEngineResponse create() => SessionLocalEngineResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      SessionLocalEngineResponse._();
  @$core.override
  SessionLocalEngineResponse createEmptyInstance() =>
      SessionLocalEngineResponse._();
  @$core.pragma('dart2js:noInline')
  static SessionLocalEngineResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SessionLocalEngineResponse>(
          SessionLocalEngineResponse.$_createMessage);
  static SessionLocalEngineResponse? _defaultInstance;

  /// Explicit local engine ID pinned on this session, or empty when the session
  /// inherits the default local engine.
  @$pb.TagNumber(1)
  $core.String get localEngineId => $_getSZ(0);
  @$pb.TagNumber(1)
  set localEngineId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasLocalEngineId() => $_has(0);
  @$pb.TagNumber(1)
  void clearLocalEngineId() => $_clearField(1);

  /// Resolved local engine ID that serves local turns in this session.
  @$pb.TagNumber(2)
  $core.String get effectiveLocalEngineId => $_getSZ(1);
  @$pb.TagNumber(2)
  set effectiveLocalEngineId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEffectiveLocalEngineId() => $_has(1);
  @$pb.TagNumber(2)
  void clearEffectiveLocalEngineId() => $_clearField(2);

  /// Descriptor for effective_local_engine_id when known; absent otherwise.
  @$pb.TagNumber(3)
  $2.LocalEngineDescriptor get engine => $_getN(2);
  @$pb.TagNumber(3)
  set engine($2.LocalEngineDescriptor value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasEngine() => $_has(2);
  @$pb.TagNumber(3)
  void clearEngine() => $_clearField(3);
  @$pb.TagNumber(3)
  $2.LocalEngineDescriptor ensureEngine() => $_ensure(2);
}

class ListAgentsRequest extends $pb.GeneratedMessage {
  factory ListAgentsRequest() => ListAgentsRequest._();

  ListAgentsRequest._();

  factory ListAgentsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAgentsRequest()..mergeFromBuffer(data, registry);
  factory ListAgentsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAgentsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListAgentsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListAgentsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAgentsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAgentsRequest copyWith(void Function(ListAgentsRequest) updates) =>
      super.copyWith((message) => updates(message as ListAgentsRequest))
          as ListAgentsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ListAgentsRequest() / ListAgentsRequest.new instead')
  static ListAgentsRequest create() => ListAgentsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListAgentsRequest._();
  @$core.override
  ListAgentsRequest createEmptyInstance() => ListAgentsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListAgentsRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ListAgentsRequest>(
          ListAgentsRequest.$_createMessage);
  static ListAgentsRequest? _defaultInstance;
}

class ListAgentsResponse extends $pb.GeneratedMessage {
  factory ListAgentsResponse({
    $core.Iterable<$2.AgentDescriptor>? agents,
  }) {
    final result = ListAgentsResponse._();
    if (agents != null) result.agents.addAll(agents);
    return result;
  }

  ListAgentsResponse._();

  factory ListAgentsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAgentsResponse()..mergeFromBuffer(data, registry);
  factory ListAgentsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAgentsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListAgentsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListAgentsResponse.$_createMessage)
    ..pPM<$2.AgentDescriptor>(1, _omitFieldNames ? '' : 'agents',
        subBuilder: $2.AgentDescriptor.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAgentsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAgentsResponse copyWith(void Function(ListAgentsResponse) updates) =>
      super.copyWith((message) => updates(message as ListAgentsResponse))
          as ListAgentsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ListAgentsResponse() / ListAgentsResponse.new instead')
  static ListAgentsResponse create() => ListAgentsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListAgentsResponse._();
  @$core.override
  ListAgentsResponse createEmptyInstance() => ListAgentsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListAgentsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListAgentsResponse>(
          ListAgentsResponse.$_createMessage);
  static ListAgentsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<$2.AgentDescriptor> get agents => $_getList(0);
}

class ToolDescriptor extends $pb.GeneratedMessage {
  factory ToolDescriptor({
    $core.String? serverName,
    $core.String? toolName,
    $2.ToolPolicy? policy,
  }) {
    final result = ToolDescriptor._();
    if (serverName != null) result.serverName = serverName;
    if (toolName != null) result.toolName = toolName;
    if (policy != null) result.policy = policy;
    return result;
  }

  ToolDescriptor._();

  factory ToolDescriptor.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ToolDescriptor()..mergeFromBuffer(data, registry);
  factory ToolDescriptor.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ToolDescriptor()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ToolDescriptor',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ToolDescriptor.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'serverName')
    ..aOS(2, _omitFieldNames ? '' : 'toolName')
    ..aE<$2.ToolPolicy>(3, _omitFieldNames ? '' : 'policy',
        enumValues: $2.ToolPolicy.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ToolDescriptor clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ToolDescriptor copyWith(void Function(ToolDescriptor) updates) =>
      super.copyWith((message) => updates(message as ToolDescriptor))
          as ToolDescriptor;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ToolDescriptor() / ToolDescriptor.new instead')
  static ToolDescriptor create() => ToolDescriptor._();
  static $pb.GeneratedMessage $_createMessage() => ToolDescriptor._();
  @$core.override
  ToolDescriptor createEmptyInstance() => ToolDescriptor._();
  @$core.pragma('dart2js:noInline')
  static ToolDescriptor getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ToolDescriptor>(
          ToolDescriptor.$_createMessage);
  static ToolDescriptor? _defaultInstance;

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

class ListToolsRequest extends $pb.GeneratedMessage {
  factory ListToolsRequest() => ListToolsRequest._();

  ListToolsRequest._();

  factory ListToolsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListToolsRequest()..mergeFromBuffer(data, registry);
  factory ListToolsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListToolsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListToolsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListToolsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListToolsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListToolsRequest copyWith(void Function(ListToolsRequest) updates) =>
      super.copyWith((message) => updates(message as ListToolsRequest))
          as ListToolsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ListToolsRequest() / ListToolsRequest.new instead')
  static ListToolsRequest create() => ListToolsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListToolsRequest._();
  @$core.override
  ListToolsRequest createEmptyInstance() => ListToolsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListToolsRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ListToolsRequest>(
          ListToolsRequest.$_createMessage);
  static ListToolsRequest? _defaultInstance;
}

class ListToolsResponse extends $pb.GeneratedMessage {
  factory ListToolsResponse({
    $core.Iterable<ToolDescriptor>? tools,
  }) {
    final result = ListToolsResponse._();
    if (tools != null) result.tools.addAll(tools);
    return result;
  }

  ListToolsResponse._();

  factory ListToolsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListToolsResponse()..mergeFromBuffer(data, registry);
  factory ListToolsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListToolsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListToolsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListToolsResponse.$_createMessage)
    ..pPM<ToolDescriptor>(1, _omitFieldNames ? '' : 'tools',
        subBuilder: ToolDescriptor.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListToolsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListToolsResponse copyWith(void Function(ListToolsResponse) updates) =>
      super.copyWith((message) => updates(message as ListToolsResponse))
          as ListToolsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ListToolsResponse() / ListToolsResponse.new instead')
  static ListToolsResponse create() => ListToolsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListToolsResponse._();
  @$core.override
  ListToolsResponse createEmptyInstance() => ListToolsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListToolsResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ListToolsResponse>(
          ListToolsResponse.$_createMessage);
  static ListToolsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<ToolDescriptor> get tools => $_getList(0);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
