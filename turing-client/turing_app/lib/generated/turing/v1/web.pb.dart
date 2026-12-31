// This is a generated file - do not edit.
//
// Generated from turing/v1/web.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;
import 'package:protobuf/well_known_types/google/protobuf/struct.pb.dart' as $1;

import 'common.pbenum.dart' as $2;

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

/// One orchestrator-owned web tool advertised to the runtime.
class WebToolDescriptor extends $pb.GeneratedMessage {
  factory WebToolDescriptor({
    $core.String? toolName,
    $core.String? description,
    $1.Struct? schema,
    $core.bool? readOnly,
    $2.ToolPolicy? policy,
  }) {
    final result = WebToolDescriptor._();
    if (toolName != null) result.toolName = toolName;
    if (description != null) result.description = description;
    if (schema != null) result.schema = schema;
    if (readOnly != null) result.readOnly = readOnly;
    if (policy != null) result.policy = policy;
    return result;
  }

  WebToolDescriptor._();

  factory WebToolDescriptor.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WebToolDescriptor()..mergeFromBuffer(data, registry);
  factory WebToolDescriptor.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WebToolDescriptor()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WebToolDescriptor',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: WebToolDescriptor.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'toolName')
    ..aOS(2, _omitFieldNames ? '' : 'description')
    ..aOM<$1.Struct>(3, _omitFieldNames ? '' : 'schema',
        subBuilder: $1.Struct.$_createMessage)
    ..aOB(4, _omitFieldNames ? '' : 'readOnly')
    ..aE<$2.ToolPolicy>(5, _omitFieldNames ? '' : 'policy',
        enumValues: $2.ToolPolicy.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WebToolDescriptor clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WebToolDescriptor copyWith(void Function(WebToolDescriptor) updates) =>
      super.copyWith((message) => updates(message as WebToolDescriptor))
          as WebToolDescriptor;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use WebToolDescriptor() / WebToolDescriptor.new instead')
  static WebToolDescriptor create() => WebToolDescriptor._();
  static $pb.GeneratedMessage $_createMessage() => WebToolDescriptor._();
  @$core.override
  WebToolDescriptor createEmptyInstance() => WebToolDescriptor._();
  @$core.pragma('dart2js:noInline')
  static WebToolDescriptor getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<WebToolDescriptor>(
          WebToolDescriptor.$_createMessage);
  static WebToolDescriptor? _defaultInstance;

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
  $core.bool get readOnly => $_getBF(3);
  @$pb.TagNumber(4)
  set readOnly($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasReadOnly() => $_has(3);
  @$pb.TagNumber(4)
  void clearReadOnly() => $_clearField(4);

  @$pb.TagNumber(5)
  $2.ToolPolicy get policy => $_getN(4);
  @$pb.TagNumber(5)
  set policy($2.ToolPolicy value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasPolicy() => $_has(4);
  @$pb.TagNumber(5)
  void clearPolicy() => $_clearField(5);
}

class ListWebToolsRequest extends $pb.GeneratedMessage {
  factory ListWebToolsRequest() => ListWebToolsRequest._();

  ListWebToolsRequest._();

  factory ListWebToolsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWebToolsRequest()..mergeFromBuffer(data, registry);
  factory ListWebToolsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWebToolsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListWebToolsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListWebToolsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWebToolsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWebToolsRequest copyWith(void Function(ListWebToolsRequest) updates) =>
      super.copyWith((message) => updates(message as ListWebToolsRequest))
          as ListWebToolsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use ListWebToolsRequest() / ListWebToolsRequest.new instead')
  static ListWebToolsRequest create() => ListWebToolsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListWebToolsRequest._();
  @$core.override
  ListWebToolsRequest createEmptyInstance() => ListWebToolsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListWebToolsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListWebToolsRequest>(
          ListWebToolsRequest.$_createMessage);
  static ListWebToolsRequest? _defaultInstance;
}

class ListWebToolsResponse extends $pb.GeneratedMessage {
  factory ListWebToolsResponse({
    $core.Iterable<WebToolDescriptor>? tools,
  }) {
    final result = ListWebToolsResponse._();
    if (tools != null) result.tools.addAll(tools);
    return result;
  }

  ListWebToolsResponse._();

  factory ListWebToolsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWebToolsResponse()..mergeFromBuffer(data, registry);
  factory ListWebToolsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWebToolsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListWebToolsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListWebToolsResponse.$_createMessage)
    ..pPM<WebToolDescriptor>(1, _omitFieldNames ? '' : 'tools',
        subBuilder: WebToolDescriptor.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWebToolsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWebToolsResponse copyWith(void Function(ListWebToolsResponse) updates) =>
      super.copyWith((message) => updates(message as ListWebToolsResponse))
          as ListWebToolsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListWebToolsResponse() / ListWebToolsResponse.new instead')
  static ListWebToolsResponse create() => ListWebToolsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListWebToolsResponse._();
  @$core.override
  ListWebToolsResponse createEmptyInstance() => ListWebToolsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListWebToolsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListWebToolsResponse>(
          ListWebToolsResponse.$_createMessage);
  static ListWebToolsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<WebToolDescriptor> get tools => $_getList(0);
}

class CallWebToolRequest extends $pb.GeneratedMessage {
  factory CallWebToolRequest({
    $core.String? runId,
    $core.String? approvalId,
    $core.String? toolName,
    $1.Struct? args,
  }) {
    final result = CallWebToolRequest._();
    if (runId != null) result.runId = runId;
    if (approvalId != null) result.approvalId = approvalId;
    if (toolName != null) result.toolName = toolName;
    if (args != null) result.args = args;
    return result;
  }

  CallWebToolRequest._();

  factory CallWebToolRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallWebToolRequest()..mergeFromBuffer(data, registry);
  factory CallWebToolRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallWebToolRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CallWebToolRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CallWebToolRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..aOS(2, _omitFieldNames ? '' : 'approvalId')
    ..aOS(3, _omitFieldNames ? '' : 'toolName')
    ..aOM<$1.Struct>(4, _omitFieldNames ? '' : 'args',
        subBuilder: $1.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallWebToolRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallWebToolRequest copyWith(void Function(CallWebToolRequest) updates) =>
      super.copyWith((message) => updates(message as CallWebToolRequest))
          as CallWebToolRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use CallWebToolRequest() / CallWebToolRequest.new instead')
  static CallWebToolRequest create() => CallWebToolRequest._();
  static $pb.GeneratedMessage $_createMessage() => CallWebToolRequest._();
  @$core.override
  CallWebToolRequest createEmptyInstance() => CallWebToolRequest._();
  @$core.pragma('dart2js:noInline')
  static CallWebToolRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CallWebToolRequest>(
          CallWebToolRequest.$_createMessage);
  static CallWebToolRequest? _defaultInstance;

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
  $1.Struct get args => $_getN(3);
  @$pb.TagNumber(4)
  set args($1.Struct value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasArgs() => $_has(3);
  @$pb.TagNumber(4)
  void clearArgs() => $_clearField(4);
  @$pb.TagNumber(4)
  $1.Struct ensureArgs() => $_ensure(3);
}

class CallWebToolResponse extends $pb.GeneratedMessage {
  factory CallWebToolResponse({
    $1.Struct? result,
  }) {
    final result$ = CallWebToolResponse._();
    if (result != null) result$.result = result;
    return result$;
  }

  CallWebToolResponse._();

  factory CallWebToolResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallWebToolResponse()..mergeFromBuffer(data, registry);
  factory CallWebToolResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallWebToolResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CallWebToolResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CallWebToolResponse.$_createMessage)
    ..aOM<$1.Struct>(1, _omitFieldNames ? '' : 'result',
        subBuilder: $1.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallWebToolResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallWebToolResponse copyWith(void Function(CallWebToolResponse) updates) =>
      super.copyWith((message) => updates(message as CallWebToolResponse))
          as CallWebToolResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use CallWebToolResponse() / CallWebToolResponse.new instead')
  static CallWebToolResponse create() => CallWebToolResponse._();
  static $pb.GeneratedMessage $_createMessage() => CallWebToolResponse._();
  @$core.override
  CallWebToolResponse createEmptyInstance() => CallWebToolResponse._();
  @$core.pragma('dart2js:noInline')
  static CallWebToolResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CallWebToolResponse>(
          CallWebToolResponse.$_createMessage);
  static CallWebToolResponse? _defaultInstance;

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

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
