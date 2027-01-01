// This is a generated file - do not edit.
//
// Generated from turing/v1/chat.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;
import 'package:protobuf/well_known_types/google/protobuf/struct.pb.dart' as $2;

import 'chat.pbenum.dart';
import 'common.pb.dart' as $1;
import 'events.pb.dart' as $3;

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'chat.pbenum.dart';

class SendMessageRequest extends $pb.GeneratedMessage {
  factory SendMessageRequest({
    $core.String? sessionId,
    $core.String? content,
    $core.String? contentType,
    $1.AgentId? agentId,
    $1.ModelProvider? modelProvider,
    $core.String? model,
    $core.String? idempotencyKey,
    $core.Iterable<$core.String>? requestedTools,
    $core.int? requiredContextTokens,
    $core.int? minimumWorkerMaxConcurrentRuns,
    $1.RemoteEgressConsent? remoteEgressConsent,
    $1.MemoryControl? memoryControl,
    $core.Iterable<$core.String>? attachmentIds,
    $core.Iterable<$1.ModelModality>? requiredModalities,
    $1.ReasoningEffort? reasoningEffort,
    $core.int? requiredMaxOutputTokens,
    $core.String? localEngineId,
  }) {
    final result = SendMessageRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (content != null) result.content = content;
    if (contentType != null) result.contentType = contentType;
    if (agentId != null) result.agentId = agentId;
    if (modelProvider != null) result.modelProvider = modelProvider;
    if (model != null) result.model = model;
    if (idempotencyKey != null) result.idempotencyKey = idempotencyKey;
    if (requestedTools != null) result.requestedTools.addAll(requestedTools);
    if (requiredContextTokens != null)
      result.requiredContextTokens = requiredContextTokens;
    if (minimumWorkerMaxConcurrentRuns != null)
      result.minimumWorkerMaxConcurrentRuns = minimumWorkerMaxConcurrentRuns;
    if (remoteEgressConsent != null)
      result.remoteEgressConsent = remoteEgressConsent;
    if (memoryControl != null) result.memoryControl = memoryControl;
    if (attachmentIds != null) result.attachmentIds.addAll(attachmentIds);
    if (requiredModalities != null)
      result.requiredModalities.addAll(requiredModalities);
    if (reasoningEffort != null) result.reasoningEffort = reasoningEffort;
    if (requiredMaxOutputTokens != null)
      result.requiredMaxOutputTokens = requiredMaxOutputTokens;
    if (localEngineId != null) result.localEngineId = localEngineId;
    return result;
  }

  SendMessageRequest._();

  factory SendMessageRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SendMessageRequest()..mergeFromBuffer(data, registry);
  factory SendMessageRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SendMessageRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SendMessageRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SendMessageRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'content')
    ..aOS(3, _omitFieldNames ? '' : 'contentType')
    ..aE<$1.AgentId>(4, _omitFieldNames ? '' : 'agentId',
        enumValues: $1.AgentId.values)
    ..aE<$1.ModelProvider>(5, _omitFieldNames ? '' : 'modelProvider',
        enumValues: $1.ModelProvider.values)
    ..aOS(6, _omitFieldNames ? '' : 'model')
    ..aOS(7, _omitFieldNames ? '' : 'idempotencyKey')
    ..pPS(8, _omitFieldNames ? '' : 'requestedTools')
    ..aI(9, _omitFieldNames ? '' : 'requiredContextTokens')
    ..aI(10, _omitFieldNames ? '' : 'minimumWorkerMaxConcurrentRuns')
    ..aOM<$1.RemoteEgressConsent>(
        11, _omitFieldNames ? '' : 'remoteEgressConsent',
        subBuilder: $1.RemoteEgressConsent.$_createMessage)
    ..aOM<$1.MemoryControl>(12, _omitFieldNames ? '' : 'memoryControl',
        subBuilder: $1.MemoryControl.$_createMessage)
    ..pPS(13, _omitFieldNames ? '' : 'attachmentIds')
    ..pc<$1.ModelModality>(
        14, _omitFieldNames ? '' : 'requiredModalities', $pb.PbFieldType.KE,
        valueOf: $1.ModelModality.valueOf,
        enumValues: $1.ModelModality.values,
        defaultEnumValue: $1.ModelModality.MODEL_MODALITY_UNSPECIFIED)
    ..aE<$1.ReasoningEffort>(15, _omitFieldNames ? '' : 'reasoningEffort',
        enumValues: $1.ReasoningEffort.values)
    ..aI(16, _omitFieldNames ? '' : 'requiredMaxOutputTokens')
    ..aOS(17, _omitFieldNames ? '' : 'localEngineId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SendMessageRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SendMessageRequest copyWith(void Function(SendMessageRequest) updates) =>
      super.copyWith((message) => updates(message as SendMessageRequest))
          as SendMessageRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SendMessageRequest() / SendMessageRequest.new instead')
  static SendMessageRequest create() => SendMessageRequest._();
  static $pb.GeneratedMessage $_createMessage() => SendMessageRequest._();
  @$core.override
  SendMessageRequest createEmptyInstance() => SendMessageRequest._();
  @$core.pragma('dart2js:noInline')
  static SendMessageRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SendMessageRequest>(
          SendMessageRequest.$_createMessage);
  static SendMessageRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get content => $_getSZ(1);
  @$pb.TagNumber(2)
  set content($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasContent() => $_has(1);
  @$pb.TagNumber(2)
  void clearContent() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get contentType => $_getSZ(2);
  @$pb.TagNumber(3)
  set contentType($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasContentType() => $_has(2);
  @$pb.TagNumber(3)
  void clearContentType() => $_clearField(3);

  @$pb.TagNumber(4)
  $1.AgentId get agentId => $_getN(3);
  @$pb.TagNumber(4)
  set agentId($1.AgentId value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasAgentId() => $_has(3);
  @$pb.TagNumber(4)
  void clearAgentId() => $_clearField(4);

  @$pb.TagNumber(5)
  $1.ModelProvider get modelProvider => $_getN(4);
  @$pb.TagNumber(5)
  set modelProvider($1.ModelProvider value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasModelProvider() => $_has(4);
  @$pb.TagNumber(5)
  void clearModelProvider() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get model => $_getSZ(5);
  @$pb.TagNumber(6)
  set model($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasModel() => $_has(5);
  @$pb.TagNumber(6)
  void clearModel() => $_clearField(6);

  /// Opaque key retained for retries of this exact operation. Reusing a key
  /// with a different normalized request returns ALREADY_EXISTS.
  @$pb.TagNumber(7)
  $core.String get idempotencyKey => $_getSZ(6);
  @$pb.TagNumber(7)
  set idempotencyKey($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasIdempotencyKey() => $_has(6);
  @$pb.TagNumber(7)
  void clearIdempotencyKey() => $_clearField(7);

  /// Exact server/tool names that a compatible worker must advertise.
  @$pb.TagNumber(8)
  $pb.PbList<$core.String> get requestedTools => $_getList(7);

  @$pb.TagNumber(9)
  $core.int get requiredContextTokens => $_getIZ(8);
  @$pb.TagNumber(9)
  set requiredContextTokens($core.int value) => $_setSignedInt32(8, value);
  @$pb.TagNumber(9)
  $core.bool hasRequiredContextTokens() => $_has(8);
  @$pb.TagNumber(9)
  void clearRequiredContextTokens() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.int get minimumWorkerMaxConcurrentRuns => $_getIZ(9);
  @$pb.TagNumber(10)
  set minimumWorkerMaxConcurrentRuns($core.int value) =>
      $_setSignedInt32(9, value);
  @$pb.TagNumber(10)
  $core.bool hasMinimumWorkerMaxConcurrentRuns() => $_has(9);
  @$pb.TagNumber(10)
  void clearMinimumWorkerMaxConcurrentRuns() => $_clearField(10);

  @$pb.TagNumber(11)
  $1.RemoteEgressConsent get remoteEgressConsent => $_getN(10);
  @$pb.TagNumber(11)
  set remoteEgressConsent($1.RemoteEgressConsent value) =>
      $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasRemoteEgressConsent() => $_has(10);
  @$pb.TagNumber(11)
  void clearRemoteEgressConsent() => $_clearField(11);
  @$pb.TagNumber(11)
  $1.RemoteEgressConsent ensureRemoteEgressConsent() => $_ensure(10);

  /// Optional per-turn memory overrides. Unset inherits session and global
  /// memory settings; global disables remain a hard ceiling.
  @$pb.TagNumber(12)
  $1.MemoryControl get memoryControl => $_getN(11);
  @$pb.TagNumber(12)
  set memoryControl($1.MemoryControl value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasMemoryControl() => $_has(11);
  @$pb.TagNumber(12)
  void clearMemoryControl() => $_clearField(12);
  @$pb.TagNumber(12)
  $1.MemoryControl ensureMemoryControl() => $_ensure(11);

  /// Staged attachment IDs belonging to session_id to bind to this user turn.
  @$pb.TagNumber(13)
  $pb.PbList<$core.String> get attachmentIds => $_getList(12);

  /// Optional PROV-002 pre-enqueue capability requirements. Any unsupported
  /// modality, reasoning effort, or output-token target fails BEFORE enqueue.
  @$pb.TagNumber(14)
  $pb.PbList<$1.ModelModality> get requiredModalities => $_getList(13);

  @$pb.TagNumber(15)
  $1.ReasoningEffort get reasoningEffort => $_getN(14);
  @$pb.TagNumber(15)
  set reasoningEffort($1.ReasoningEffort value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasReasoningEffort() => $_has(14);
  @$pb.TagNumber(15)
  void clearReasoningEffort() => $_clearField(15);

  @$pb.TagNumber(16)
  $core.int get requiredMaxOutputTokens => $_getIZ(15);
  @$pb.TagNumber(16)
  set requiredMaxOutputTokens($core.int value) => $_setSignedInt32(15, value);
  @$pb.TagNumber(16)
  $core.bool hasRequiredMaxOutputTokens() => $_has(15);
  @$pb.TagNumber(16)
  void clearRequiredMaxOutputTokens() => $_clearField(16);

  /// Optional canonical local engine ID override (for example "ollama", "ds4",
  /// or "openai"). Empty inherits the session's pinned local engine or the
  /// runtime's default local engine. Only valid with the local provider.
  @$pb.TagNumber(17)
  $core.String get localEngineId => $_getSZ(16);
  @$pb.TagNumber(17)
  set localEngineId($core.String value) => $_setString(16, value);
  @$pb.TagNumber(17)
  $core.bool hasLocalEngineId() => $_has(16);
  @$pb.TagNumber(17)
  void clearLocalEngineId() => $_clearField(17);
}

/// Side-effect-free preflight for the exact SendMessage payload that may leave
/// the machine. The exact idempotency_key value is bound, including empty.
class PrepareRemoteEgressRequest extends $pb.GeneratedMessage {
  factory PrepareRemoteEgressRequest({
    $core.String? sessionId,
    $core.String? content,
    $core.String? contentType,
    $1.AgentId? agentId,
    $1.ModelProvider? modelProvider,
    $core.String? model,
    $core.String? idempotencyKey,
    $core.Iterable<$core.String>? requestedTools,
    $core.int? requiredContextTokens,
    $core.int? minimumWorkerMaxConcurrentRuns,
    $1.MemoryControl? memoryControl,
    $core.Iterable<$core.String>? attachmentIds,
    $core.Iterable<$1.ModelModality>? requiredModalities,
    $1.ReasoningEffort? reasoningEffort,
    $core.int? requiredMaxOutputTokens,
    $core.String? localEngineId,
  }) {
    final result = PrepareRemoteEgressRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (content != null) result.content = content;
    if (contentType != null) result.contentType = contentType;
    if (agentId != null) result.agentId = agentId;
    if (modelProvider != null) result.modelProvider = modelProvider;
    if (model != null) result.model = model;
    if (idempotencyKey != null) result.idempotencyKey = idempotencyKey;
    if (requestedTools != null) result.requestedTools.addAll(requestedTools);
    if (requiredContextTokens != null)
      result.requiredContextTokens = requiredContextTokens;
    if (minimumWorkerMaxConcurrentRuns != null)
      result.minimumWorkerMaxConcurrentRuns = minimumWorkerMaxConcurrentRuns;
    if (memoryControl != null) result.memoryControl = memoryControl;
    if (attachmentIds != null) result.attachmentIds.addAll(attachmentIds);
    if (requiredModalities != null)
      result.requiredModalities.addAll(requiredModalities);
    if (reasoningEffort != null) result.reasoningEffort = reasoningEffort;
    if (requiredMaxOutputTokens != null)
      result.requiredMaxOutputTokens = requiredMaxOutputTokens;
    if (localEngineId != null) result.localEngineId = localEngineId;
    return result;
  }

  PrepareRemoteEgressRequest._();

  factory PrepareRemoteEgressRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PrepareRemoteEgressRequest()..mergeFromBuffer(data, registry);
  factory PrepareRemoteEgressRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PrepareRemoteEgressRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PrepareRemoteEgressRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: PrepareRemoteEgressRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'content')
    ..aOS(3, _omitFieldNames ? '' : 'contentType')
    ..aE<$1.AgentId>(4, _omitFieldNames ? '' : 'agentId',
        enumValues: $1.AgentId.values)
    ..aE<$1.ModelProvider>(5, _omitFieldNames ? '' : 'modelProvider',
        enumValues: $1.ModelProvider.values)
    ..aOS(6, _omitFieldNames ? '' : 'model')
    ..aOS(7, _omitFieldNames ? '' : 'idempotencyKey')
    ..pPS(8, _omitFieldNames ? '' : 'requestedTools')
    ..aI(9, _omitFieldNames ? '' : 'requiredContextTokens')
    ..aI(10, _omitFieldNames ? '' : 'minimumWorkerMaxConcurrentRuns')
    ..aOM<$1.MemoryControl>(11, _omitFieldNames ? '' : 'memoryControl',
        subBuilder: $1.MemoryControl.$_createMessage)
    ..pPS(12, _omitFieldNames ? '' : 'attachmentIds')
    ..pc<$1.ModelModality>(
        13, _omitFieldNames ? '' : 'requiredModalities', $pb.PbFieldType.KE,
        valueOf: $1.ModelModality.valueOf,
        enumValues: $1.ModelModality.values,
        defaultEnumValue: $1.ModelModality.MODEL_MODALITY_UNSPECIFIED)
    ..aE<$1.ReasoningEffort>(14, _omitFieldNames ? '' : 'reasoningEffort',
        enumValues: $1.ReasoningEffort.values)
    ..aI(15, _omitFieldNames ? '' : 'requiredMaxOutputTokens')
    ..aOS(16, _omitFieldNames ? '' : 'localEngineId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareRemoteEgressRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareRemoteEgressRequest copyWith(
          void Function(PrepareRemoteEgressRequest) updates) =>
      super.copyWith(
              (message) => updates(message as PrepareRemoteEgressRequest))
          as PrepareRemoteEgressRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PrepareRemoteEgressRequest() / PrepareRemoteEgressRequest.new instead')
  static PrepareRemoteEgressRequest create() => PrepareRemoteEgressRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      PrepareRemoteEgressRequest._();
  @$core.override
  PrepareRemoteEgressRequest createEmptyInstance() =>
      PrepareRemoteEgressRequest._();
  @$core.pragma('dart2js:noInline')
  static PrepareRemoteEgressRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PrepareRemoteEgressRequest>(
          PrepareRemoteEgressRequest.$_createMessage);
  static PrepareRemoteEgressRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get content => $_getSZ(1);
  @$pb.TagNumber(2)
  set content($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasContent() => $_has(1);
  @$pb.TagNumber(2)
  void clearContent() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get contentType => $_getSZ(2);
  @$pb.TagNumber(3)
  set contentType($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasContentType() => $_has(2);
  @$pb.TagNumber(3)
  void clearContentType() => $_clearField(3);

  @$pb.TagNumber(4)
  $1.AgentId get agentId => $_getN(3);
  @$pb.TagNumber(4)
  set agentId($1.AgentId value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasAgentId() => $_has(3);
  @$pb.TagNumber(4)
  void clearAgentId() => $_clearField(4);

  @$pb.TagNumber(5)
  $1.ModelProvider get modelProvider => $_getN(4);
  @$pb.TagNumber(5)
  set modelProvider($1.ModelProvider value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasModelProvider() => $_has(4);
  @$pb.TagNumber(5)
  void clearModelProvider() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get model => $_getSZ(5);
  @$pb.TagNumber(6)
  set model($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasModel() => $_has(5);
  @$pb.TagNumber(6)
  void clearModel() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get idempotencyKey => $_getSZ(6);
  @$pb.TagNumber(7)
  set idempotencyKey($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasIdempotencyKey() => $_has(6);
  @$pb.TagNumber(7)
  void clearIdempotencyKey() => $_clearField(7);

  @$pb.TagNumber(8)
  $pb.PbList<$core.String> get requestedTools => $_getList(7);

  @$pb.TagNumber(9)
  $core.int get requiredContextTokens => $_getIZ(8);
  @$pb.TagNumber(9)
  set requiredContextTokens($core.int value) => $_setSignedInt32(8, value);
  @$pb.TagNumber(9)
  $core.bool hasRequiredContextTokens() => $_has(8);
  @$pb.TagNumber(9)
  void clearRequiredContextTokens() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.int get minimumWorkerMaxConcurrentRuns => $_getIZ(9);
  @$pb.TagNumber(10)
  set minimumWorkerMaxConcurrentRuns($core.int value) =>
      $_setSignedInt32(9, value);
  @$pb.TagNumber(10)
  $core.bool hasMinimumWorkerMaxConcurrentRuns() => $_has(9);
  @$pb.TagNumber(10)
  void clearMinimumWorkerMaxConcurrentRuns() => $_clearField(10);

  @$pb.TagNumber(11)
  $1.MemoryControl get memoryControl => $_getN(10);
  @$pb.TagNumber(11)
  set memoryControl($1.MemoryControl value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasMemoryControl() => $_has(10);
  @$pb.TagNumber(11)
  void clearMemoryControl() => $_clearField(11);
  @$pb.TagNumber(11)
  $1.MemoryControl ensureMemoryControl() => $_ensure(10);

  /// Staged attachment IDs belonging to session_id to bind to this user turn.
  @$pb.TagNumber(12)
  $pb.PbList<$core.String> get attachmentIds => $_getList(11);

  @$pb.TagNumber(13)
  $pb.PbList<$1.ModelModality> get requiredModalities => $_getList(12);

  @$pb.TagNumber(14)
  $1.ReasoningEffort get reasoningEffort => $_getN(13);
  @$pb.TagNumber(14)
  set reasoningEffort($1.ReasoningEffort value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasReasoningEffort() => $_has(13);
  @$pb.TagNumber(14)
  void clearReasoningEffort() => $_clearField(14);

  @$pb.TagNumber(15)
  $core.int get requiredMaxOutputTokens => $_getIZ(14);
  @$pb.TagNumber(15)
  set requiredMaxOutputTokens($core.int value) => $_setSignedInt32(14, value);
  @$pb.TagNumber(15)
  $core.bool hasRequiredMaxOutputTokens() => $_has(14);
  @$pb.TagNumber(15)
  void clearRequiredMaxOutputTokens() => $_clearField(15);

  @$pb.TagNumber(16)
  $core.String get localEngineId => $_getSZ(15);
  @$pb.TagNumber(16)
  set localEngineId($core.String value) => $_setString(15, value);
  @$pb.TagNumber(16)
  $core.bool hasLocalEngineId() => $_has(15);
  @$pb.TagNumber(16)
  void clearLocalEngineId() => $_clearField(16);
}

class PrepareRemoteEgressResponse extends $pb.GeneratedMessage {
  factory PrepareRemoteEgressResponse({
    $1.RemoteEgressDisclosure? disclosure,
  }) {
    final result = PrepareRemoteEgressResponse._();
    if (disclosure != null) result.disclosure = disclosure;
    return result;
  }

  PrepareRemoteEgressResponse._();

  factory PrepareRemoteEgressResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PrepareRemoteEgressResponse()..mergeFromBuffer(data, registry);
  factory PrepareRemoteEgressResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PrepareRemoteEgressResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PrepareRemoteEgressResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: PrepareRemoteEgressResponse.$_createMessage)
    ..aOM<$1.RemoteEgressDisclosure>(1, _omitFieldNames ? '' : 'disclosure',
        subBuilder: $1.RemoteEgressDisclosure.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareRemoteEgressResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PrepareRemoteEgressResponse copyWith(
          void Function(PrepareRemoteEgressResponse) updates) =>
      super.copyWith(
              (message) => updates(message as PrepareRemoteEgressResponse))
          as PrepareRemoteEgressResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PrepareRemoteEgressResponse() / PrepareRemoteEgressResponse.new instead')
  static PrepareRemoteEgressResponse create() =>
      PrepareRemoteEgressResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      PrepareRemoteEgressResponse._();
  @$core.override
  PrepareRemoteEgressResponse createEmptyInstance() =>
      PrepareRemoteEgressResponse._();
  @$core.pragma('dart2js:noInline')
  static PrepareRemoteEgressResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PrepareRemoteEgressResponse>(
          PrepareRemoteEgressResponse.$_createMessage);
  static PrepareRemoteEgressResponse? _defaultInstance;

  /// Absent for a request whose effective route is local.
  @$pb.TagNumber(1)
  $1.RemoteEgressDisclosure get disclosure => $_getN(0);
  @$pb.TagNumber(1)
  set disclosure($1.RemoteEgressDisclosure value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDisclosure() => $_has(0);
  @$pb.TagNumber(1)
  void clearDisclosure() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.RemoteEgressDisclosure ensureDisclosure() => $_ensure(0);
}

class RunQueued extends $pb.GeneratedMessage {
  factory RunQueued({
    $core.String? runId,
    $core.String? jobId,
    $core.String? traceId,
    $1.RunState? runState,
  }) {
    final result = RunQueued._();
    if (runId != null) result.runId = runId;
    if (jobId != null) result.jobId = jobId;
    if (traceId != null) result.traceId = traceId;
    if (runState != null) result.runState = runState;
    return result;
  }

  RunQueued._();

  factory RunQueued.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RunQueued()..mergeFromBuffer(data, registry);
  factory RunQueued.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RunQueued()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RunQueued',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RunQueued.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..aOS(2, _omitFieldNames ? '' : 'jobId')
    ..aOS(3, _omitFieldNames ? '' : 'traceId')
    ..aOM<$1.RunState>(4, _omitFieldNames ? '' : 'runState',
        subBuilder: $1.RunState.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RunQueued clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RunQueued copyWith(void Function(RunQueued) updates) =>
      super.copyWith((message) => updates(message as RunQueued)) as RunQueued;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use RunQueued() / RunQueued.new instead')
  static RunQueued create() => RunQueued._();
  static $pb.GeneratedMessage $_createMessage() => RunQueued._();
  @$core.override
  RunQueued createEmptyInstance() => RunQueued._();
  @$core.pragma('dart2js:noInline')
  static RunQueued getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RunQueued>(RunQueued.$_createMessage);
  static RunQueued? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get runId => $_getSZ(0);
  @$pb.TagNumber(1)
  set runId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRunId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRunId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get jobId => $_getSZ(1);
  @$pb.TagNumber(2)
  set jobId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasJobId() => $_has(1);
  @$pb.TagNumber(2)
  void clearJobId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get traceId => $_getSZ(2);
  @$pb.TagNumber(3)
  set traceId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTraceId() => $_has(2);
  @$pb.TagNumber(3)
  void clearTraceId() => $_clearField(3);

  @$pb.TagNumber(4)
  $1.RunState get runState => $_getN(3);
  @$pb.TagNumber(4)
  set runState($1.RunState value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasRunState() => $_has(3);
  @$pb.TagNumber(4)
  void clearRunState() => $_clearField(4);
  @$pb.TagNumber(4)
  $1.RunState ensureRunState() => $_ensure(3);
}

class RunStarted extends $pb.GeneratedMessage {
  factory RunStarted({
    $core.String? runId,
    $core.String? jobId,
    $core.int? attempt,
    $1.RunState? runState,
  }) {
    final result = RunStarted._();
    if (runId != null) result.runId = runId;
    if (jobId != null) result.jobId = jobId;
    if (attempt != null) result.attempt = attempt;
    if (runState != null) result.runState = runState;
    return result;
  }

  RunStarted._();

  factory RunStarted.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RunStarted()..mergeFromBuffer(data, registry);
  factory RunStarted.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RunStarted()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RunStarted',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RunStarted.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..aOS(2, _omitFieldNames ? '' : 'jobId')
    ..aI(3, _omitFieldNames ? '' : 'attempt')
    ..aOM<$1.RunState>(4, _omitFieldNames ? '' : 'runState',
        subBuilder: $1.RunState.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RunStarted clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RunStarted copyWith(void Function(RunStarted) updates) =>
      super.copyWith((message) => updates(message as RunStarted)) as RunStarted;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use RunStarted() / RunStarted.new instead')
  static RunStarted create() => RunStarted._();
  static $pb.GeneratedMessage $_createMessage() => RunStarted._();
  @$core.override
  RunStarted createEmptyInstance() => RunStarted._();
  @$core.pragma('dart2js:noInline')
  static RunStarted getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RunStarted>(RunStarted.$_createMessage);
  static RunStarted? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get runId => $_getSZ(0);
  @$pb.TagNumber(1)
  set runId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRunId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRunId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get jobId => $_getSZ(1);
  @$pb.TagNumber(2)
  set jobId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasJobId() => $_has(1);
  @$pb.TagNumber(2)
  void clearJobId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get attempt => $_getIZ(2);
  @$pb.TagNumber(3)
  set attempt($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAttempt() => $_has(2);
  @$pb.TagNumber(3)
  void clearAttempt() => $_clearField(3);

  @$pb.TagNumber(4)
  $1.RunState get runState => $_getN(3);
  @$pb.TagNumber(4)
  set runState($1.RunState value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasRunState() => $_has(3);
  @$pb.TagNumber(4)
  void clearRunState() => $_clearField(4);
  @$pb.TagNumber(4)
  $1.RunState ensureRunState() => $_ensure(3);
}

class MessageStarted extends $pb.GeneratedMessage {
  factory MessageStarted({
    $core.String? messageId,
    $1.MessageRole? role,
  }) {
    final result = MessageStarted._();
    if (messageId != null) result.messageId = messageId;
    if (role != null) result.role = role;
    return result;
  }

  MessageStarted._();

  factory MessageStarted.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MessageStarted()..mergeFromBuffer(data, registry);
  factory MessageStarted.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MessageStarted()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MessageStarted',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: MessageStarted.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'messageId')
    ..aE<$1.MessageRole>(2, _omitFieldNames ? '' : 'role',
        enumValues: $1.MessageRole.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MessageStarted clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MessageStarted copyWith(void Function(MessageStarted) updates) =>
      super.copyWith((message) => updates(message as MessageStarted))
          as MessageStarted;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use MessageStarted() / MessageStarted.new instead')
  static MessageStarted create() => MessageStarted._();
  static $pb.GeneratedMessage $_createMessage() => MessageStarted._();
  @$core.override
  MessageStarted createEmptyInstance() => MessageStarted._();
  @$core.pragma('dart2js:noInline')
  static MessageStarted getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<MessageStarted>(
          MessageStarted.$_createMessage);
  static MessageStarted? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get messageId => $_getSZ(0);
  @$pb.TagNumber(1)
  set messageId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasMessageId() => $_has(0);
  @$pb.TagNumber(1)
  void clearMessageId() => $_clearField(1);

  @$pb.TagNumber(2)
  $1.MessageRole get role => $_getN(1);
  @$pb.TagNumber(2)
  set role($1.MessageRole value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasRole() => $_has(1);
  @$pb.TagNumber(2)
  void clearRole() => $_clearField(2);
}

class TokenDelta extends $pb.GeneratedMessage {
  factory TokenDelta({
    $core.String? messageId,
    $core.String? delta,
  }) {
    final result = TokenDelta._();
    if (messageId != null) result.messageId = messageId;
    if (delta != null) result.delta = delta;
    return result;
  }

  TokenDelta._();

  factory TokenDelta.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TokenDelta()..mergeFromBuffer(data, registry);
  factory TokenDelta.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TokenDelta()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'TokenDelta',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: TokenDelta.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'messageId')
    ..aOS(2, _omitFieldNames ? '' : 'delta')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TokenDelta clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TokenDelta copyWith(void Function(TokenDelta) updates) =>
      super.copyWith((message) => updates(message as TokenDelta)) as TokenDelta;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use TokenDelta() / TokenDelta.new instead')
  static TokenDelta create() => TokenDelta._();
  static $pb.GeneratedMessage $_createMessage() => TokenDelta._();
  @$core.override
  TokenDelta createEmptyInstance() => TokenDelta._();
  @$core.pragma('dart2js:noInline')
  static TokenDelta getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<TokenDelta>(TokenDelta.$_createMessage);
  static TokenDelta? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get messageId => $_getSZ(0);
  @$pb.TagNumber(1)
  set messageId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasMessageId() => $_has(0);
  @$pb.TagNumber(1)
  void clearMessageId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get delta => $_getSZ(1);
  @$pb.TagNumber(2)
  set delta($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDelta() => $_has(1);
  @$pb.TagNumber(2)
  void clearDelta() => $_clearField(2);
}

class ToolEvent extends $pb.GeneratedMessage {
  factory ToolEvent({
    $core.String? toolCallId,
    $core.String? serverName,
    $core.String? toolName,
    $2.Struct? payload,
  }) {
    final result = ToolEvent._();
    if (toolCallId != null) result.toolCallId = toolCallId;
    if (serverName != null) result.serverName = serverName;
    if (toolName != null) result.toolName = toolName;
    if (payload != null) result.payload = payload;
    return result;
  }

  ToolEvent._();

  factory ToolEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ToolEvent()..mergeFromBuffer(data, registry);
  factory ToolEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ToolEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ToolEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ToolEvent.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'toolCallId')
    ..aOS(2, _omitFieldNames ? '' : 'serverName')
    ..aOS(3, _omitFieldNames ? '' : 'toolName')
    ..aOM<$2.Struct>(4, _omitFieldNames ? '' : 'payload',
        subBuilder: $2.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ToolEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ToolEvent copyWith(void Function(ToolEvent) updates) =>
      super.copyWith((message) => updates(message as ToolEvent)) as ToolEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ToolEvent() / ToolEvent.new instead')
  static ToolEvent create() => ToolEvent._();
  static $pb.GeneratedMessage $_createMessage() => ToolEvent._();
  @$core.override
  ToolEvent createEmptyInstance() => ToolEvent._();
  @$core.pragma('dart2js:noInline')
  static ToolEvent getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ToolEvent>(ToolEvent.$_createMessage);
  static ToolEvent? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get toolCallId => $_getSZ(0);
  @$pb.TagNumber(1)
  set toolCallId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasToolCallId() => $_has(0);
  @$pb.TagNumber(1)
  void clearToolCallId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get serverName => $_getSZ(1);
  @$pb.TagNumber(2)
  set serverName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasServerName() => $_has(1);
  @$pb.TagNumber(2)
  void clearServerName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get toolName => $_getSZ(2);
  @$pb.TagNumber(3)
  set toolName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasToolName() => $_has(2);
  @$pb.TagNumber(3)
  void clearToolName() => $_clearField(3);

  @$pb.TagNumber(4)
  $2.Struct get payload => $_getN(3);
  @$pb.TagNumber(4)
  set payload($2.Struct value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasPayload() => $_has(3);
  @$pb.TagNumber(4)
  void clearPayload() => $_clearField(4);
  @$pb.TagNumber(4)
  $2.Struct ensurePayload() => $_ensure(3);
}

class ApprovalEvent extends $pb.GeneratedMessage {
  factory ApprovalEvent({
    $core.String? approvalId,
    $core.String? toolName,
    $core.String? argsSummary,
    $1.RunState? runState,
  }) {
    final result = ApprovalEvent._();
    if (approvalId != null) result.approvalId = approvalId;
    if (toolName != null) result.toolName = toolName;
    if (argsSummary != null) result.argsSummary = argsSummary;
    if (runState != null) result.runState = runState;
    return result;
  }

  ApprovalEvent._();

  factory ApprovalEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApprovalEvent()..mergeFromBuffer(data, registry);
  factory ApprovalEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApprovalEvent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ApprovalEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ApprovalEvent.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'approvalId')
    ..aOS(2, _omitFieldNames ? '' : 'toolName')
    ..aOS(3, _omitFieldNames ? '' : 'argsSummary')
    ..aOM<$1.RunState>(4, _omitFieldNames ? '' : 'runState',
        subBuilder: $1.RunState.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApprovalEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApprovalEvent copyWith(void Function(ApprovalEvent) updates) =>
      super.copyWith((message) => updates(message as ApprovalEvent))
          as ApprovalEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ApprovalEvent() / ApprovalEvent.new instead')
  static ApprovalEvent create() => ApprovalEvent._();
  static $pb.GeneratedMessage $_createMessage() => ApprovalEvent._();
  @$core.override
  ApprovalEvent createEmptyInstance() => ApprovalEvent._();
  @$core.pragma('dart2js:noInline')
  static ApprovalEvent getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ApprovalEvent>(
          ApprovalEvent.$_createMessage);
  static ApprovalEvent? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get approvalId => $_getSZ(0);
  @$pb.TagNumber(1)
  set approvalId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasApprovalId() => $_has(0);
  @$pb.TagNumber(1)
  void clearApprovalId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get toolName => $_getSZ(1);
  @$pb.TagNumber(2)
  set toolName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasToolName() => $_has(1);
  @$pb.TagNumber(2)
  void clearToolName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get argsSummary => $_getSZ(2);
  @$pb.TagNumber(3)
  set argsSummary($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasArgsSummary() => $_has(2);
  @$pb.TagNumber(3)
  void clearArgsSummary() => $_clearField(3);

  /// Present when this approval event is the one that moved the run's
  /// lifecycle, so the client learns waiting-approval or resumed-running from
  /// the same event that reports the approval.
  @$pb.TagNumber(4)
  $1.RunState get runState => $_getN(3);
  @$pb.TagNumber(4)
  set runState($1.RunState value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasRunState() => $_has(3);
  @$pb.TagNumber(4)
  void clearRunState() => $_clearField(4);
  @$pb.TagNumber(4)
  $1.RunState ensureRunState() => $_ensure(3);
}

class MessageCompleted extends $pb.GeneratedMessage {
  factory MessageCompleted({
    $core.String? messageId,
    $core.String? content,
  }) {
    final result = MessageCompleted._();
    if (messageId != null) result.messageId = messageId;
    if (content != null) result.content = content;
    return result;
  }

  MessageCompleted._();

  factory MessageCompleted.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MessageCompleted()..mergeFromBuffer(data, registry);
  factory MessageCompleted.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MessageCompleted()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MessageCompleted',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: MessageCompleted.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'messageId')
    ..aOS(2, _omitFieldNames ? '' : 'content')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MessageCompleted clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MessageCompleted copyWith(void Function(MessageCompleted) updates) =>
      super.copyWith((message) => updates(message as MessageCompleted))
          as MessageCompleted;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use MessageCompleted() / MessageCompleted.new instead')
  static MessageCompleted create() => MessageCompleted._();
  static $pb.GeneratedMessage $_createMessage() => MessageCompleted._();
  @$core.override
  MessageCompleted createEmptyInstance() => MessageCompleted._();
  @$core.pragma('dart2js:noInline')
  static MessageCompleted getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<MessageCompleted>(
          MessageCompleted.$_createMessage);
  static MessageCompleted? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get messageId => $_getSZ(0);
  @$pb.TagNumber(1)
  set messageId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasMessageId() => $_has(0);
  @$pb.TagNumber(1)
  void clearMessageId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get content => $_getSZ(1);
  @$pb.TagNumber(2)
  set content($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasContent() => $_has(1);
  @$pb.TagNumber(2)
  void clearContent() => $_clearField(2);
}

class RunCompleted extends $pb.GeneratedMessage {
  factory RunCompleted({
    $core.String? runId,
    $core.String? assistantMessageId,
    $1.RunState? runState,
  }) {
    final result = RunCompleted._();
    if (runId != null) result.runId = runId;
    if (assistantMessageId != null)
      result.assistantMessageId = assistantMessageId;
    if (runState != null) result.runState = runState;
    return result;
  }

  RunCompleted._();

  factory RunCompleted.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RunCompleted()..mergeFromBuffer(data, registry);
  factory RunCompleted.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RunCompleted()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RunCompleted',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RunCompleted.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..aOS(2, _omitFieldNames ? '' : 'assistantMessageId')
    ..aOM<$1.RunState>(3, _omitFieldNames ? '' : 'runState',
        subBuilder: $1.RunState.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RunCompleted clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RunCompleted copyWith(void Function(RunCompleted) updates) =>
      super.copyWith((message) => updates(message as RunCompleted))
          as RunCompleted;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use RunCompleted() / RunCompleted.new instead')
  static RunCompleted create() => RunCompleted._();
  static $pb.GeneratedMessage $_createMessage() => RunCompleted._();
  @$core.override
  RunCompleted createEmptyInstance() => RunCompleted._();
  @$core.pragma('dart2js:noInline')
  static RunCompleted getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<RunCompleted>(
          RunCompleted.$_createMessage);
  static RunCompleted? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get runId => $_getSZ(0);
  @$pb.TagNumber(1)
  set runId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRunId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRunId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get assistantMessageId => $_getSZ(1);
  @$pb.TagNumber(2)
  set assistantMessageId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAssistantMessageId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAssistantMessageId() => $_clearField(2);

  @$pb.TagNumber(3)
  $1.RunState get runState => $_getN(2);
  @$pb.TagNumber(3)
  set runState($1.RunState value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasRunState() => $_has(2);
  @$pb.TagNumber(3)
  void clearRunState() => $_clearField(3);
  @$pb.TagNumber(3)
  $1.RunState ensureRunState() => $_ensure(2);
}

class RunFailed extends $pb.GeneratedMessage {
  factory RunFailed({
    $core.String? runId,
    $core.String? code,
    $core.String? message,
    @$core.Deprecated('This field is deprecated.') $core.bool? retryable,
    $1.RunState? runState,
  }) {
    final result = RunFailed._();
    if (runId != null) result.runId = runId;
    if (code != null) result.code = code;
    if (message != null) result.message = message;
    if (retryable != null) result.retryable = retryable;
    if (runState != null) result.runState = runState;
    return result;
  }

  RunFailed._();

  factory RunFailed.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RunFailed()..mergeFromBuffer(data, registry);
  factory RunFailed.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RunFailed()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RunFailed',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RunFailed.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..aOS(2, _omitFieldNames ? '' : 'code')
    ..aOS(3, _omitFieldNames ? '' : 'message')
    ..aOB(4, _omitFieldNames ? '' : 'retryable')
    ..aOM<$1.RunState>(5, _omitFieldNames ? '' : 'runState',
        subBuilder: $1.RunState.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RunFailed clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RunFailed copyWith(void Function(RunFailed) updates) =>
      super.copyWith((message) => updates(message as RunFailed)) as RunFailed;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use RunFailed() / RunFailed.new instead')
  static RunFailed create() => RunFailed._();
  static $pb.GeneratedMessage $_createMessage() => RunFailed._();
  @$core.override
  RunFailed createEmptyInstance() => RunFailed._();
  @$core.pragma('dart2js:noInline')
  static RunFailed getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RunFailed>(RunFailed.$_createMessage);
  static RunFailed? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get runId => $_getSZ(0);
  @$pb.TagNumber(1)
  set runId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRunId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRunId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get code => $_getSZ(1);
  @$pb.TagNumber(2)
  set code($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCode() => $_has(1);
  @$pb.TagNumber(2)
  void clearCode() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get message => $_getSZ(2);
  @$pb.TagNumber(3)
  set message($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasMessage() => $_has(2);
  @$pb.TagNumber(3)
  void clearMessage() => $_clearField(3);

  /// Automatic retry is an internal dispatch decision, not a promise that
  /// repeating the request is safe. Always serialized as false for new events
  /// and ignored by new clients; kept at field 4 for wire compatibility.
  @$core.Deprecated('This field is deprecated.')
  @$pb.TagNumber(4)
  $core.bool get retryable => $_getBF(3);
  @$core.Deprecated('This field is deprecated.')
  @$pb.TagNumber(4)
  set retryable($core.bool value) => $_setBool(3, value);
  @$core.Deprecated('This field is deprecated.')
  @$pb.TagNumber(4)
  $core.bool hasRetryable() => $_has(3);
  @$core.Deprecated('This field is deprecated.')
  @$pb.TagNumber(4)
  void clearRetryable() => $_clearField(4);

  @$pb.TagNumber(5)
  $1.RunState get runState => $_getN(4);
  @$pb.TagNumber(5)
  set runState($1.RunState value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasRunState() => $_has(4);
  @$pb.TagNumber(5)
  void clearRunState() => $_clearField(5);
  @$pb.TagNumber(5)
  $1.RunState ensureRunState() => $_ensure(4);
}

class RunCancelled extends $pb.GeneratedMessage {
  factory RunCancelled({
    $core.String? runId,
    $core.String? reason,
    $1.RunState? runState,
  }) {
    final result = RunCancelled._();
    if (runId != null) result.runId = runId;
    if (reason != null) result.reason = reason;
    if (runState != null) result.runState = runState;
    return result;
  }

  RunCancelled._();

  factory RunCancelled.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RunCancelled()..mergeFromBuffer(data, registry);
  factory RunCancelled.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RunCancelled()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RunCancelled',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RunCancelled.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..aOS(2, _omitFieldNames ? '' : 'reason')
    ..aOM<$1.RunState>(3, _omitFieldNames ? '' : 'runState',
        subBuilder: $1.RunState.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RunCancelled clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RunCancelled copyWith(void Function(RunCancelled) updates) =>
      super.copyWith((message) => updates(message as RunCancelled))
          as RunCancelled;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use RunCancelled() / RunCancelled.new instead')
  static RunCancelled create() => RunCancelled._();
  static $pb.GeneratedMessage $_createMessage() => RunCancelled._();
  @$core.override
  RunCancelled createEmptyInstance() => RunCancelled._();
  @$core.pragma('dart2js:noInline')
  static RunCancelled getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<RunCancelled>(
          RunCancelled.$_createMessage);
  static RunCancelled? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get runId => $_getSZ(0);
  @$pb.TagNumber(1)
  set runId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRunId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRunId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get reason => $_getSZ(1);
  @$pb.TagNumber(2)
  set reason($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasReason() => $_has(1);
  @$pb.TagNumber(2)
  void clearReason() => $_clearField(2);

  @$pb.TagNumber(3)
  $1.RunState get runState => $_getN(2);
  @$pb.TagNumber(3)
  set runState($1.RunState value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasRunState() => $_has(2);
  @$pb.TagNumber(3)
  void clearRunState() => $_clearField(3);
  @$pb.TagNumber(3)
  $1.RunState ensureRunState() => $_ensure(2);
}

class CancelRunRequest extends $pb.GeneratedMessage {
  factory CancelRunRequest({
    $core.String? sessionId,
    $core.String? runId,
    $core.String? idempotencyKey,
  }) {
    final result = CancelRunRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (runId != null) result.runId = runId;
    if (idempotencyKey != null) result.idempotencyKey = idempotencyKey;
    return result;
  }

  CancelRunRequest._();

  factory CancelRunRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelRunRequest()..mergeFromBuffer(data, registry);
  factory CancelRunRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelRunRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CancelRunRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CancelRunRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'runId')
    ..aOS(3, _omitFieldNames ? '' : 'idempotencyKey')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelRunRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelRunRequest copyWith(void Function(CancelRunRequest) updates) =>
      super.copyWith((message) => updates(message as CancelRunRequest))
          as CancelRunRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use CancelRunRequest() / CancelRunRequest.new instead')
  static CancelRunRequest create() => CancelRunRequest._();
  static $pb.GeneratedMessage $_createMessage() => CancelRunRequest._();
  @$core.override
  CancelRunRequest createEmptyInstance() => CancelRunRequest._();
  @$core.pragma('dart2js:noInline')
  static CancelRunRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<CancelRunRequest>(
          CancelRunRequest.$_createMessage);
  static CancelRunRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get runId => $_getSZ(1);
  @$pb.TagNumber(2)
  set runId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRunId() => $_has(1);
  @$pb.TagNumber(2)
  void clearRunId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get idempotencyKey => $_getSZ(2);
  @$pb.TagNumber(3)
  set idempotencyKey($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasIdempotencyKey() => $_has(2);
  @$pb.TagNumber(3)
  void clearIdempotencyKey() => $_clearField(3);
}

class CancelRunResponse extends $pb.GeneratedMessage {
  factory CancelRunResponse({
    CancelRunResult? result,
    $1.RunState? runState,
    CancellationProgress? progress,
  }) {
    final result$ = CancelRunResponse._();
    if (result != null) result$.result = result;
    if (runState != null) result$.runState = runState;
    if (progress != null) result$.progress = progress;
    return result$;
  }

  CancelRunResponse._();

  factory CancelRunResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelRunResponse()..mergeFromBuffer(data, registry);
  factory CancelRunResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CancelRunResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CancelRunResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CancelRunResponse.$_createMessage)
    ..aE<CancelRunResult>(1, _omitFieldNames ? '' : 'result',
        enumValues: CancelRunResult.values)
    ..aOM<$1.RunState>(2, _omitFieldNames ? '' : 'runState',
        subBuilder: $1.RunState.$_createMessage)
    ..aE<CancellationProgress>(3, _omitFieldNames ? '' : 'progress',
        enumValues: CancellationProgress.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelRunResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CancelRunResponse copyWith(void Function(CancelRunResponse) updates) =>
      super.copyWith((message) => updates(message as CancelRunResponse))
          as CancelRunResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use CancelRunResponse() / CancelRunResponse.new instead')
  static CancelRunResponse create() => CancelRunResponse._();
  static $pb.GeneratedMessage $_createMessage() => CancelRunResponse._();
  @$core.override
  CancelRunResponse createEmptyInstance() => CancelRunResponse._();
  @$core.pragma('dart2js:noInline')
  static CancelRunResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<CancelRunResponse>(
          CancelRunResponse.$_createMessage);
  static CancelRunResponse? _defaultInstance;

  @$pb.TagNumber(1)
  CancelRunResult get result => $_getN(0);
  @$pb.TagNumber(1)
  set result(CancelRunResult value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasResult() => $_has(0);
  @$pb.TagNumber(1)
  void clearResult() => $_clearField(1);

  /// The immutable result stored for this operation, including on replay.
  @$pb.TagNumber(2)
  $1.RunState get runState => $_getN(1);
  @$pb.TagNumber(2)
  set runState($1.RunState value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasRunState() => $_has(1);
  @$pb.TagNumber(2)
  void clearRunState() => $_clearField(2);
  @$pb.TagNumber(2)
  $1.RunState ensureRunState() => $_ensure(1);

  /// Fresh execution observation; accepting a stop does not prove worker exit.
  @$pb.TagNumber(3)
  CancellationProgress get progress => $_getN(2);
  @$pb.TagNumber(3)
  set progress(CancellationProgress value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasProgress() => $_has(2);
  @$pb.TagNumber(3)
  void clearProgress() => $_clearField(3);
}

class GetRunCancellationRequest extends $pb.GeneratedMessage {
  factory GetRunCancellationRequest({
    $core.String? sessionId,
    $core.String? runId,
  }) {
    final result = GetRunCancellationRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (runId != null) result.runId = runId;
    return result;
  }

  GetRunCancellationRequest._();

  factory GetRunCancellationRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetRunCancellationRequest()..mergeFromBuffer(data, registry);
  factory GetRunCancellationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetRunCancellationRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetRunCancellationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetRunCancellationRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'runId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetRunCancellationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetRunCancellationRequest copyWith(
          void Function(GetRunCancellationRequest) updates) =>
      super.copyWith((message) => updates(message as GetRunCancellationRequest))
          as GetRunCancellationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetRunCancellationRequest() / GetRunCancellationRequest.new instead')
  static GetRunCancellationRequest create() => GetRunCancellationRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetRunCancellationRequest._();
  @$core.override
  GetRunCancellationRequest createEmptyInstance() =>
      GetRunCancellationRequest._();
  @$core.pragma('dart2js:noInline')
  static GetRunCancellationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetRunCancellationRequest>(
          GetRunCancellationRequest.$_createMessage);
  static GetRunCancellationRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get runId => $_getSZ(1);
  @$pb.TagNumber(2)
  set runId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRunId() => $_has(1);
  @$pb.TagNumber(2)
  void clearRunId() => $_clearField(2);
}

class GetRunCancellationResponse extends $pb.GeneratedMessage {
  factory GetRunCancellationResponse({
    $core.bool? available,
    $1.RunState? runState,
    CancellationProgress? progress,
  }) {
    final result = GetRunCancellationResponse._();
    if (available != null) result.available = available;
    if (runState != null) result.runState = runState;
    if (progress != null) result.progress = progress;
    return result;
  }

  GetRunCancellationResponse._();

  factory GetRunCancellationResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetRunCancellationResponse()..mergeFromBuffer(data, registry);
  factory GetRunCancellationResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetRunCancellationResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetRunCancellationResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetRunCancellationResponse.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'available')
    ..aOM<$1.RunState>(2, _omitFieldNames ? '' : 'runState',
        subBuilder: $1.RunState.$_createMessage)
    ..aE<CancellationProgress>(3, _omitFieldNames ? '' : 'progress',
        enumValues: CancellationProgress.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetRunCancellationResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetRunCancellationResponse copyWith(
          void Function(GetRunCancellationResponse) updates) =>
      super.copyWith(
              (message) => updates(message as GetRunCancellationResponse))
          as GetRunCancellationResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetRunCancellationResponse() / GetRunCancellationResponse.new instead')
  static GetRunCancellationResponse create() => GetRunCancellationResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetRunCancellationResponse._();
  @$core.override
  GetRunCancellationResponse createEmptyInstance() =>
      GetRunCancellationResponse._();
  @$core.pragma('dart2js:noInline')
  static GetRunCancellationResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetRunCancellationResponse>(
          GetRunCancellationResponse.$_createMessage);
  static GetRunCancellationResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get available => $_getBF(0);
  @$pb.TagNumber(1)
  set available($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAvailable() => $_has(0);
  @$pb.TagNumber(1)
  void clearAvailable() => $_clearField(1);

  @$pb.TagNumber(2)
  $1.RunState get runState => $_getN(1);
  @$pb.TagNumber(2)
  set runState($1.RunState value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasRunState() => $_has(1);
  @$pb.TagNumber(2)
  void clearRunState() => $_clearField(2);
  @$pb.TagNumber(2)
  $1.RunState ensureRunState() => $_ensure(1);

  @$pb.TagNumber(3)
  CancellationProgress get progress => $_getN(2);
  @$pb.TagNumber(3)
  set progress(CancellationProgress value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasProgress() => $_has(2);
  @$pb.TagNumber(3)
  void clearProgress() => $_clearField(3);
}

/// A lifecycle transition that has no existing lifecycle event of its own, such
/// as entering recovering or returning to running. Terminal transitions keep
/// using their existing completed/failed/cancelled events and never also emit
/// this one, so a transition is never reported twice.
class RunStateChanged extends $pb.GeneratedMessage {
  factory RunStateChanged({
    $1.RunState? runState,
  }) {
    final result = RunStateChanged._();
    if (runState != null) result.runState = runState;
    return result;
  }

  RunStateChanged._();

  factory RunStateChanged.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RunStateChanged()..mergeFromBuffer(data, registry);
  factory RunStateChanged.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RunStateChanged()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RunStateChanged',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RunStateChanged.$_createMessage)
    ..aOM<$1.RunState>(1, _omitFieldNames ? '' : 'runState',
        subBuilder: $1.RunState.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RunStateChanged clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RunStateChanged copyWith(void Function(RunStateChanged) updates) =>
      super.copyWith((message) => updates(message as RunStateChanged))
          as RunStateChanged;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use RunStateChanged() / RunStateChanged.new instead')
  static RunStateChanged create() => RunStateChanged._();
  static $pb.GeneratedMessage $_createMessage() => RunStateChanged._();
  @$core.override
  RunStateChanged createEmptyInstance() => RunStateChanged._();
  @$core.pragma('dart2js:noInline')
  static RunStateChanged getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<RunStateChanged>(
          RunStateChanged.$_createMessage);
  static RunStateChanged? _defaultInstance;

  @$pb.TagNumber(1)
  $1.RunState get runState => $_getN(0);
  @$pb.TagNumber(1)
  set runState($1.RunState value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasRunState() => $_has(0);
  @$pb.TagNumber(1)
  void clearRunState() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.RunState ensureRunState() => $_ensure(0);
}

enum ChatStreamEvent_Event {
  runQueued,
  runStarted,
  messageStarted,
  tokenDelta,
  toolCallStarted,
  toolCallCompleted,
  toolCallFailed,
  approvalRequested,
  approvalApproved,
  approvalDenied,
  approvalExpired,
  approvalConsumed,
  messageCompleted,
  runCompleted,
  runFailed,
  runCancelled,
  persistedEvent,
  runStateChanged,
  notSet
}

class ChatStreamEvent extends $pb.GeneratedMessage {
  factory ChatStreamEvent({
    $core.String? sessionId,
    $core.String? runId,
    $core.String? traceId,
    $fixnum.Int64? sequence,
    RunQueued? runQueued,
    RunStarted? runStarted,
    MessageStarted? messageStarted,
    TokenDelta? tokenDelta,
    ToolEvent? toolCallStarted,
    ToolEvent? toolCallCompleted,
    ToolEvent? toolCallFailed,
    ApprovalEvent? approvalRequested,
    ApprovalEvent? approvalApproved,
    ApprovalEvent? approvalDenied,
    ApprovalEvent? approvalExpired,
    ApprovalEvent? approvalConsumed,
    MessageCompleted? messageCompleted,
    RunCompleted? runCompleted,
    RunFailed? runFailed,
    RunCancelled? runCancelled,
    $3.TuringEvent? persistedEvent,
    RunStateChanged? runStateChanged,
  }) {
    final result = ChatStreamEvent._();
    if (sessionId != null) result.sessionId = sessionId;
    if (runId != null) result.runId = runId;
    if (traceId != null) result.traceId = traceId;
    if (sequence != null) result.sequence = sequence;
    if (runQueued != null) result.runQueued = runQueued;
    if (runStarted != null) result.runStarted = runStarted;
    if (messageStarted != null) result.messageStarted = messageStarted;
    if (tokenDelta != null) result.tokenDelta = tokenDelta;
    if (toolCallStarted != null) result.toolCallStarted = toolCallStarted;
    if (toolCallCompleted != null) result.toolCallCompleted = toolCallCompleted;
    if (toolCallFailed != null) result.toolCallFailed = toolCallFailed;
    if (approvalRequested != null) result.approvalRequested = approvalRequested;
    if (approvalApproved != null) result.approvalApproved = approvalApproved;
    if (approvalDenied != null) result.approvalDenied = approvalDenied;
    if (approvalExpired != null) result.approvalExpired = approvalExpired;
    if (approvalConsumed != null) result.approvalConsumed = approvalConsumed;
    if (messageCompleted != null) result.messageCompleted = messageCompleted;
    if (runCompleted != null) result.runCompleted = runCompleted;
    if (runFailed != null) result.runFailed = runFailed;
    if (runCancelled != null) result.runCancelled = runCancelled;
    if (persistedEvent != null) result.persistedEvent = persistedEvent;
    if (runStateChanged != null) result.runStateChanged = runStateChanged;
    return result;
  }

  ChatStreamEvent._();

  factory ChatStreamEvent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ChatStreamEvent()..mergeFromBuffer(data, registry);
  factory ChatStreamEvent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ChatStreamEvent()..mergeFromJson(json, registry);

  static const $core.Map<$core.int, ChatStreamEvent_Event>
      _ChatStreamEvent_EventByTag = {
    10: ChatStreamEvent_Event.runQueued,
    11: ChatStreamEvent_Event.runStarted,
    12: ChatStreamEvent_Event.messageStarted,
    13: ChatStreamEvent_Event.tokenDelta,
    14: ChatStreamEvent_Event.toolCallStarted,
    15: ChatStreamEvent_Event.toolCallCompleted,
    16: ChatStreamEvent_Event.toolCallFailed,
    17: ChatStreamEvent_Event.approvalRequested,
    18: ChatStreamEvent_Event.approvalApproved,
    19: ChatStreamEvent_Event.approvalDenied,
    20: ChatStreamEvent_Event.approvalExpired,
    21: ChatStreamEvent_Event.approvalConsumed,
    22: ChatStreamEvent_Event.messageCompleted,
    23: ChatStreamEvent_Event.runCompleted,
    24: ChatStreamEvent_Event.runFailed,
    25: ChatStreamEvent_Event.runCancelled,
    26: ChatStreamEvent_Event.persistedEvent,
    27: ChatStreamEvent_Event.runStateChanged,
    0: ChatStreamEvent_Event.notSet
  };
  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ChatStreamEvent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ChatStreamEvent.$_createMessage)
    ..oo(0, [
      10,
      11,
      12,
      13,
      14,
      15,
      16,
      17,
      18,
      19,
      20,
      21,
      22,
      23,
      24,
      25,
      26,
      27
    ])
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'runId')
    ..aOS(3, _omitFieldNames ? '' : 'traceId')
    ..aInt64(4, _omitFieldNames ? '' : 'sequence')
    ..aOM<RunQueued>(10, _omitFieldNames ? '' : 'runQueued',
        subBuilder: RunQueued.$_createMessage)
    ..aOM<RunStarted>(11, _omitFieldNames ? '' : 'runStarted',
        subBuilder: RunStarted.$_createMessage)
    ..aOM<MessageStarted>(12, _omitFieldNames ? '' : 'messageStarted',
        subBuilder: MessageStarted.$_createMessage)
    ..aOM<TokenDelta>(13, _omitFieldNames ? '' : 'tokenDelta',
        subBuilder: TokenDelta.$_createMessage)
    ..aOM<ToolEvent>(14, _omitFieldNames ? '' : 'toolCallStarted',
        subBuilder: ToolEvent.$_createMessage)
    ..aOM<ToolEvent>(15, _omitFieldNames ? '' : 'toolCallCompleted',
        subBuilder: ToolEvent.$_createMessage)
    ..aOM<ToolEvent>(16, _omitFieldNames ? '' : 'toolCallFailed',
        subBuilder: ToolEvent.$_createMessage)
    ..aOM<ApprovalEvent>(17, _omitFieldNames ? '' : 'approvalRequested',
        subBuilder: ApprovalEvent.$_createMessage)
    ..aOM<ApprovalEvent>(18, _omitFieldNames ? '' : 'approvalApproved',
        subBuilder: ApprovalEvent.$_createMessage)
    ..aOM<ApprovalEvent>(19, _omitFieldNames ? '' : 'approvalDenied',
        subBuilder: ApprovalEvent.$_createMessage)
    ..aOM<ApprovalEvent>(20, _omitFieldNames ? '' : 'approvalExpired',
        subBuilder: ApprovalEvent.$_createMessage)
    ..aOM<ApprovalEvent>(21, _omitFieldNames ? '' : 'approvalConsumed',
        subBuilder: ApprovalEvent.$_createMessage)
    ..aOM<MessageCompleted>(22, _omitFieldNames ? '' : 'messageCompleted',
        subBuilder: MessageCompleted.$_createMessage)
    ..aOM<RunCompleted>(23, _omitFieldNames ? '' : 'runCompleted',
        subBuilder: RunCompleted.$_createMessage)
    ..aOM<RunFailed>(24, _omitFieldNames ? '' : 'runFailed',
        subBuilder: RunFailed.$_createMessage)
    ..aOM<RunCancelled>(25, _omitFieldNames ? '' : 'runCancelled',
        subBuilder: RunCancelled.$_createMessage)
    ..aOM<$3.TuringEvent>(26, _omitFieldNames ? '' : 'persistedEvent',
        subBuilder: $3.TuringEvent.$_createMessage)
    ..aOM<RunStateChanged>(27, _omitFieldNames ? '' : 'runStateChanged',
        subBuilder: RunStateChanged.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ChatStreamEvent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ChatStreamEvent copyWith(void Function(ChatStreamEvent) updates) =>
      super.copyWith((message) => updates(message as ChatStreamEvent))
          as ChatStreamEvent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ChatStreamEvent() / ChatStreamEvent.new instead')
  static ChatStreamEvent create() => ChatStreamEvent._();
  static $pb.GeneratedMessage $_createMessage() => ChatStreamEvent._();
  @$core.override
  ChatStreamEvent createEmptyInstance() => ChatStreamEvent._();
  @$core.pragma('dart2js:noInline')
  static ChatStreamEvent getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ChatStreamEvent>(
          ChatStreamEvent.$_createMessage);
  static ChatStreamEvent? _defaultInstance;

  @$pb.TagNumber(10)
  @$pb.TagNumber(11)
  @$pb.TagNumber(12)
  @$pb.TagNumber(13)
  @$pb.TagNumber(14)
  @$pb.TagNumber(15)
  @$pb.TagNumber(16)
  @$pb.TagNumber(17)
  @$pb.TagNumber(18)
  @$pb.TagNumber(19)
  @$pb.TagNumber(20)
  @$pb.TagNumber(21)
  @$pb.TagNumber(22)
  @$pb.TagNumber(23)
  @$pb.TagNumber(24)
  @$pb.TagNumber(25)
  @$pb.TagNumber(26)
  @$pb.TagNumber(27)
  ChatStreamEvent_Event whichEvent() =>
      _ChatStreamEvent_EventByTag[$_whichOneof(0)]!;
  @$pb.TagNumber(10)
  @$pb.TagNumber(11)
  @$pb.TagNumber(12)
  @$pb.TagNumber(13)
  @$pb.TagNumber(14)
  @$pb.TagNumber(15)
  @$pb.TagNumber(16)
  @$pb.TagNumber(17)
  @$pb.TagNumber(18)
  @$pb.TagNumber(19)
  @$pb.TagNumber(20)
  @$pb.TagNumber(21)
  @$pb.TagNumber(22)
  @$pb.TagNumber(23)
  @$pb.TagNumber(24)
  @$pb.TagNumber(25)
  @$pb.TagNumber(26)
  @$pb.TagNumber(27)
  void clearEvent() => $_clearField($_whichOneof(0));

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get runId => $_getSZ(1);
  @$pb.TagNumber(2)
  set runId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRunId() => $_has(1);
  @$pb.TagNumber(2)
  void clearRunId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get traceId => $_getSZ(2);
  @$pb.TagNumber(3)
  set traceId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTraceId() => $_has(2);
  @$pb.TagNumber(3)
  void clearTraceId() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get sequence => $_getI64(3);
  @$pb.TagNumber(4)
  set sequence($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasSequence() => $_has(3);
  @$pb.TagNumber(4)
  void clearSequence() => $_clearField(4);

  @$pb.TagNumber(10)
  RunQueued get runQueued => $_getN(4);
  @$pb.TagNumber(10)
  set runQueued(RunQueued value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasRunQueued() => $_has(4);
  @$pb.TagNumber(10)
  void clearRunQueued() => $_clearField(10);
  @$pb.TagNumber(10)
  RunQueued ensureRunQueued() => $_ensure(4);

  @$pb.TagNumber(11)
  RunStarted get runStarted => $_getN(5);
  @$pb.TagNumber(11)
  set runStarted(RunStarted value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasRunStarted() => $_has(5);
  @$pb.TagNumber(11)
  void clearRunStarted() => $_clearField(11);
  @$pb.TagNumber(11)
  RunStarted ensureRunStarted() => $_ensure(5);

  @$pb.TagNumber(12)
  MessageStarted get messageStarted => $_getN(6);
  @$pb.TagNumber(12)
  set messageStarted(MessageStarted value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasMessageStarted() => $_has(6);
  @$pb.TagNumber(12)
  void clearMessageStarted() => $_clearField(12);
  @$pb.TagNumber(12)
  MessageStarted ensureMessageStarted() => $_ensure(6);

  @$pb.TagNumber(13)
  TokenDelta get tokenDelta => $_getN(7);
  @$pb.TagNumber(13)
  set tokenDelta(TokenDelta value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasTokenDelta() => $_has(7);
  @$pb.TagNumber(13)
  void clearTokenDelta() => $_clearField(13);
  @$pb.TagNumber(13)
  TokenDelta ensureTokenDelta() => $_ensure(7);

  @$pb.TagNumber(14)
  ToolEvent get toolCallStarted => $_getN(8);
  @$pb.TagNumber(14)
  set toolCallStarted(ToolEvent value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasToolCallStarted() => $_has(8);
  @$pb.TagNumber(14)
  void clearToolCallStarted() => $_clearField(14);
  @$pb.TagNumber(14)
  ToolEvent ensureToolCallStarted() => $_ensure(8);

  @$pb.TagNumber(15)
  ToolEvent get toolCallCompleted => $_getN(9);
  @$pb.TagNumber(15)
  set toolCallCompleted(ToolEvent value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasToolCallCompleted() => $_has(9);
  @$pb.TagNumber(15)
  void clearToolCallCompleted() => $_clearField(15);
  @$pb.TagNumber(15)
  ToolEvent ensureToolCallCompleted() => $_ensure(9);

  @$pb.TagNumber(16)
  ToolEvent get toolCallFailed => $_getN(10);
  @$pb.TagNumber(16)
  set toolCallFailed(ToolEvent value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasToolCallFailed() => $_has(10);
  @$pb.TagNumber(16)
  void clearToolCallFailed() => $_clearField(16);
  @$pb.TagNumber(16)
  ToolEvent ensureToolCallFailed() => $_ensure(10);

  @$pb.TagNumber(17)
  ApprovalEvent get approvalRequested => $_getN(11);
  @$pb.TagNumber(17)
  set approvalRequested(ApprovalEvent value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasApprovalRequested() => $_has(11);
  @$pb.TagNumber(17)
  void clearApprovalRequested() => $_clearField(17);
  @$pb.TagNumber(17)
  ApprovalEvent ensureApprovalRequested() => $_ensure(11);

  @$pb.TagNumber(18)
  ApprovalEvent get approvalApproved => $_getN(12);
  @$pb.TagNumber(18)
  set approvalApproved(ApprovalEvent value) => $_setField(18, value);
  @$pb.TagNumber(18)
  $core.bool hasApprovalApproved() => $_has(12);
  @$pb.TagNumber(18)
  void clearApprovalApproved() => $_clearField(18);
  @$pb.TagNumber(18)
  ApprovalEvent ensureApprovalApproved() => $_ensure(12);

  @$pb.TagNumber(19)
  ApprovalEvent get approvalDenied => $_getN(13);
  @$pb.TagNumber(19)
  set approvalDenied(ApprovalEvent value) => $_setField(19, value);
  @$pb.TagNumber(19)
  $core.bool hasApprovalDenied() => $_has(13);
  @$pb.TagNumber(19)
  void clearApprovalDenied() => $_clearField(19);
  @$pb.TagNumber(19)
  ApprovalEvent ensureApprovalDenied() => $_ensure(13);

  @$pb.TagNumber(20)
  ApprovalEvent get approvalExpired => $_getN(14);
  @$pb.TagNumber(20)
  set approvalExpired(ApprovalEvent value) => $_setField(20, value);
  @$pb.TagNumber(20)
  $core.bool hasApprovalExpired() => $_has(14);
  @$pb.TagNumber(20)
  void clearApprovalExpired() => $_clearField(20);
  @$pb.TagNumber(20)
  ApprovalEvent ensureApprovalExpired() => $_ensure(14);

  @$pb.TagNumber(21)
  ApprovalEvent get approvalConsumed => $_getN(15);
  @$pb.TagNumber(21)
  set approvalConsumed(ApprovalEvent value) => $_setField(21, value);
  @$pb.TagNumber(21)
  $core.bool hasApprovalConsumed() => $_has(15);
  @$pb.TagNumber(21)
  void clearApprovalConsumed() => $_clearField(21);
  @$pb.TagNumber(21)
  ApprovalEvent ensureApprovalConsumed() => $_ensure(15);

  @$pb.TagNumber(22)
  MessageCompleted get messageCompleted => $_getN(16);
  @$pb.TagNumber(22)
  set messageCompleted(MessageCompleted value) => $_setField(22, value);
  @$pb.TagNumber(22)
  $core.bool hasMessageCompleted() => $_has(16);
  @$pb.TagNumber(22)
  void clearMessageCompleted() => $_clearField(22);
  @$pb.TagNumber(22)
  MessageCompleted ensureMessageCompleted() => $_ensure(16);

  @$pb.TagNumber(23)
  RunCompleted get runCompleted => $_getN(17);
  @$pb.TagNumber(23)
  set runCompleted(RunCompleted value) => $_setField(23, value);
  @$pb.TagNumber(23)
  $core.bool hasRunCompleted() => $_has(17);
  @$pb.TagNumber(23)
  void clearRunCompleted() => $_clearField(23);
  @$pb.TagNumber(23)
  RunCompleted ensureRunCompleted() => $_ensure(17);

  @$pb.TagNumber(24)
  RunFailed get runFailed => $_getN(18);
  @$pb.TagNumber(24)
  set runFailed(RunFailed value) => $_setField(24, value);
  @$pb.TagNumber(24)
  $core.bool hasRunFailed() => $_has(18);
  @$pb.TagNumber(24)
  void clearRunFailed() => $_clearField(24);
  @$pb.TagNumber(24)
  RunFailed ensureRunFailed() => $_ensure(18);

  @$pb.TagNumber(25)
  RunCancelled get runCancelled => $_getN(19);
  @$pb.TagNumber(25)
  set runCancelled(RunCancelled value) => $_setField(25, value);
  @$pb.TagNumber(25)
  $core.bool hasRunCancelled() => $_has(19);
  @$pb.TagNumber(25)
  void clearRunCancelled() => $_clearField(25);
  @$pb.TagNumber(25)
  RunCancelled ensureRunCancelled() => $_ensure(19);

  @$pb.TagNumber(26)
  $3.TuringEvent get persistedEvent => $_getN(20);
  @$pb.TagNumber(26)
  set persistedEvent($3.TuringEvent value) => $_setField(26, value);
  @$pb.TagNumber(26)
  $core.bool hasPersistedEvent() => $_has(20);
  @$pb.TagNumber(26)
  void clearPersistedEvent() => $_clearField(26);
  @$pb.TagNumber(26)
  $3.TuringEvent ensurePersistedEvent() => $_ensure(20);

  @$pb.TagNumber(27)
  RunStateChanged get runStateChanged => $_getN(21);
  @$pb.TagNumber(27)
  set runStateChanged(RunStateChanged value) => $_setField(27, value);
  @$pb.TagNumber(27)
  $core.bool hasRunStateChanged() => $_has(21);
  @$pb.TagNumber(27)
  void clearRunStateChanged() => $_clearField(27);
  @$pb.TagNumber(27)
  RunStateChanged ensureRunStateChanged() => $_ensure(21);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
