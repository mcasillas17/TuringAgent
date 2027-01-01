// This is a generated file - do not edit.
//
// Generated from turing/v1/xtools.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:async' as $async;
import 'dart:core' as $core;

import 'package:grpc/service_api.dart' as $grpc;
import 'package:protobuf/protobuf.dart' as $pb;

import 'xtools.pb.dart' as $0;

export 'xtools.pb.dart';

/// Sandboxed executable custom tools (XTOOL-001) and generated tool candidate
/// review lifecycle (XTOOL-002). Public facet manages candidates; internal
/// runtime facet lists and dispatches enabled tools under mandatory approval.
@$pb.GrpcServiceName('turing.v1.XToolService')
class XToolServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  XToolServiceClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.ToolCandidate> createToolCandidate(
    $0.CreateToolCandidateRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$createToolCandidate, request, options: options);
  }

  $grpc.ResponseFuture<$0.ToolCandidate> updateToolCandidate(
    $0.UpdateToolCandidateRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$updateToolCandidate, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListToolCandidatesResponse> listToolCandidates(
    $0.ListToolCandidatesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listToolCandidates, request, options: options);
  }

  $grpc.ResponseFuture<$0.ToolCandidate> getToolCandidate(
    $0.GetToolCandidateRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getToolCandidate, request, options: options);
  }

  $grpc.ResponseFuture<$0.ToolCandidate> approveToolCandidate(
    $0.ApproveToolCandidateRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$approveToolCandidate, request, options: options);
  }

  $grpc.ResponseFuture<$0.ToolCandidate> rejectToolCandidate(
    $0.RejectToolCandidateRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$rejectToolCandidate, request, options: options);
  }

  $grpc.ResponseFuture<$0.ToolCandidate> setToolCandidateEnabled(
    $0.SetToolCandidateEnabledRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setToolCandidateEnabled, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.DeleteToolCandidateResponse> deleteToolCandidate(
    $0.DeleteToolCandidateRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$deleteToolCandidate, request, options: options);
  }

  $grpc.ResponseFuture<$0.TestXToolCandidateResponse> testXToolCandidate(
    $0.TestXToolCandidateRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$testXToolCandidate, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListXToolRevisionsResponse> listXToolRevisions(
    $0.ListXToolRevisionsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listXToolRevisions, request, options: options);
  }

  $grpc.ResponseFuture<$0.RollbackXToolCandidateResponse>
      rollbackXToolCandidate(
    $0.RollbackXToolCandidateRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$rollbackXToolCandidate, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.ListXToolsResponse> listXTools(
    $0.ListXToolsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listXTools, request, options: options);
  }

  $grpc.ResponseFuture<$0.CallXToolResponse> callXTool(
    $0.CallXToolRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$callXTool, request, options: options);
  }

  // method descriptors

  static final _$createToolCandidate =
      $grpc.ClientMethod<$0.CreateToolCandidateRequest, $0.ToolCandidate>(
          '/turing.v1.XToolService/CreateToolCandidate',
          ($0.CreateToolCandidateRequest value) => value.writeToBuffer(),
          $0.ToolCandidate.fromBuffer);
  static final _$updateToolCandidate =
      $grpc.ClientMethod<$0.UpdateToolCandidateRequest, $0.ToolCandidate>(
          '/turing.v1.XToolService/UpdateToolCandidate',
          ($0.UpdateToolCandidateRequest value) => value.writeToBuffer(),
          $0.ToolCandidate.fromBuffer);
  static final _$listToolCandidates = $grpc.ClientMethod<
          $0.ListToolCandidatesRequest, $0.ListToolCandidatesResponse>(
      '/turing.v1.XToolService/ListToolCandidates',
      ($0.ListToolCandidatesRequest value) => value.writeToBuffer(),
      $0.ListToolCandidatesResponse.fromBuffer);
  static final _$getToolCandidate =
      $grpc.ClientMethod<$0.GetToolCandidateRequest, $0.ToolCandidate>(
          '/turing.v1.XToolService/GetToolCandidate',
          ($0.GetToolCandidateRequest value) => value.writeToBuffer(),
          $0.ToolCandidate.fromBuffer);
  static final _$approveToolCandidate =
      $grpc.ClientMethod<$0.ApproveToolCandidateRequest, $0.ToolCandidate>(
          '/turing.v1.XToolService/ApproveToolCandidate',
          ($0.ApproveToolCandidateRequest value) => value.writeToBuffer(),
          $0.ToolCandidate.fromBuffer);
  static final _$rejectToolCandidate =
      $grpc.ClientMethod<$0.RejectToolCandidateRequest, $0.ToolCandidate>(
          '/turing.v1.XToolService/RejectToolCandidate',
          ($0.RejectToolCandidateRequest value) => value.writeToBuffer(),
          $0.ToolCandidate.fromBuffer);
  static final _$setToolCandidateEnabled =
      $grpc.ClientMethod<$0.SetToolCandidateEnabledRequest, $0.ToolCandidate>(
          '/turing.v1.XToolService/SetToolCandidateEnabled',
          ($0.SetToolCandidateEnabledRequest value) => value.writeToBuffer(),
          $0.ToolCandidate.fromBuffer);
  static final _$deleteToolCandidate = $grpc.ClientMethod<
          $0.DeleteToolCandidateRequest, $0.DeleteToolCandidateResponse>(
      '/turing.v1.XToolService/DeleteToolCandidate',
      ($0.DeleteToolCandidateRequest value) => value.writeToBuffer(),
      $0.DeleteToolCandidateResponse.fromBuffer);
  static final _$testXToolCandidate = $grpc.ClientMethod<
          $0.TestXToolCandidateRequest, $0.TestXToolCandidateResponse>(
      '/turing.v1.XToolService/TestXToolCandidate',
      ($0.TestXToolCandidateRequest value) => value.writeToBuffer(),
      $0.TestXToolCandidateResponse.fromBuffer);
  static final _$listXToolRevisions = $grpc.ClientMethod<
          $0.ListXToolRevisionsRequest, $0.ListXToolRevisionsResponse>(
      '/turing.v1.XToolService/ListXToolRevisions',
      ($0.ListXToolRevisionsRequest value) => value.writeToBuffer(),
      $0.ListXToolRevisionsResponse.fromBuffer);
  static final _$rollbackXToolCandidate = $grpc.ClientMethod<
          $0.RollbackXToolCandidateRequest, $0.RollbackXToolCandidateResponse>(
      '/turing.v1.XToolService/RollbackXToolCandidate',
      ($0.RollbackXToolCandidateRequest value) => value.writeToBuffer(),
      $0.RollbackXToolCandidateResponse.fromBuffer);
  static final _$listXTools =
      $grpc.ClientMethod<$0.ListXToolsRequest, $0.ListXToolsResponse>(
          '/turing.v1.XToolService/ListXTools',
          ($0.ListXToolsRequest value) => value.writeToBuffer(),
          $0.ListXToolsResponse.fromBuffer);
  static final _$callXTool =
      $grpc.ClientMethod<$0.CallXToolRequest, $0.CallXToolResponse>(
          '/turing.v1.XToolService/CallXTool',
          ($0.CallXToolRequest value) => value.writeToBuffer(),
          $0.CallXToolResponse.fromBuffer);
}

@$pb.GrpcServiceName('turing.v1.XToolService')
abstract class XToolServiceBase extends $grpc.Service {
  $core.String get $name => 'turing.v1.XToolService';

  XToolServiceBase() {
    $addMethod(
        $grpc.ServiceMethod<$0.CreateToolCandidateRequest, $0.ToolCandidate>(
            'CreateToolCandidate',
            createToolCandidate_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.CreateToolCandidateRequest.fromBuffer(value),
            ($0.ToolCandidate value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.UpdateToolCandidateRequest, $0.ToolCandidate>(
            'UpdateToolCandidate',
            updateToolCandidate_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.UpdateToolCandidateRequest.fromBuffer(value),
            ($0.ToolCandidate value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListToolCandidatesRequest,
            $0.ListToolCandidatesResponse>(
        'ListToolCandidates',
        listToolCandidates_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListToolCandidatesRequest.fromBuffer(value),
        ($0.ListToolCandidatesResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.GetToolCandidateRequest, $0.ToolCandidate>(
            'GetToolCandidate',
            getToolCandidate_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.GetToolCandidateRequest.fromBuffer(value),
            ($0.ToolCandidate value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.ApproveToolCandidateRequest, $0.ToolCandidate>(
            'ApproveToolCandidate',
            approveToolCandidate_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.ApproveToolCandidateRequest.fromBuffer(value),
            ($0.ToolCandidate value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.RejectToolCandidateRequest, $0.ToolCandidate>(
            'RejectToolCandidate',
            rejectToolCandidate_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.RejectToolCandidateRequest.fromBuffer(value),
            ($0.ToolCandidate value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SetToolCandidateEnabledRequest,
            $0.ToolCandidate>(
        'SetToolCandidateEnabled',
        setToolCandidateEnabled_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SetToolCandidateEnabledRequest.fromBuffer(value),
        ($0.ToolCandidate value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DeleteToolCandidateRequest,
            $0.DeleteToolCandidateResponse>(
        'DeleteToolCandidate',
        deleteToolCandidate_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.DeleteToolCandidateRequest.fromBuffer(value),
        ($0.DeleteToolCandidateResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.TestXToolCandidateRequest,
            $0.TestXToolCandidateResponse>(
        'TestXToolCandidate',
        testXToolCandidate_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.TestXToolCandidateRequest.fromBuffer(value),
        ($0.TestXToolCandidateResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListXToolRevisionsRequest,
            $0.ListXToolRevisionsResponse>(
        'ListXToolRevisions',
        listXToolRevisions_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListXToolRevisionsRequest.fromBuffer(value),
        ($0.ListXToolRevisionsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RollbackXToolCandidateRequest,
            $0.RollbackXToolCandidateResponse>(
        'RollbackXToolCandidate',
        rollbackXToolCandidate_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RollbackXToolCandidateRequest.fromBuffer(value),
        ($0.RollbackXToolCandidateResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListXToolsRequest, $0.ListXToolsResponse>(
        'ListXTools',
        listXTools_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.ListXToolsRequest.fromBuffer(value),
        ($0.ListXToolsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.CallXToolRequest, $0.CallXToolResponse>(
        'CallXTool',
        callXTool_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.CallXToolRequest.fromBuffer(value),
        ($0.CallXToolResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.ToolCandidate> createToolCandidate_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.CreateToolCandidateRequest> $request) async {
    return createToolCandidate($call, await $request);
  }

  $async.Future<$0.ToolCandidate> createToolCandidate(
      $grpc.ServiceCall call, $0.CreateToolCandidateRequest request);

  $async.Future<$0.ToolCandidate> updateToolCandidate_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.UpdateToolCandidateRequest> $request) async {
    return updateToolCandidate($call, await $request);
  }

  $async.Future<$0.ToolCandidate> updateToolCandidate(
      $grpc.ServiceCall call, $0.UpdateToolCandidateRequest request);

  $async.Future<$0.ListToolCandidatesResponse> listToolCandidates_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListToolCandidatesRequest> $request) async {
    return listToolCandidates($call, await $request);
  }

  $async.Future<$0.ListToolCandidatesResponse> listToolCandidates(
      $grpc.ServiceCall call, $0.ListToolCandidatesRequest request);

  $async.Future<$0.ToolCandidate> getToolCandidate_Pre($grpc.ServiceCall $call,
      $async.Future<$0.GetToolCandidateRequest> $request) async {
    return getToolCandidate($call, await $request);
  }

  $async.Future<$0.ToolCandidate> getToolCandidate(
      $grpc.ServiceCall call, $0.GetToolCandidateRequest request);

  $async.Future<$0.ToolCandidate> approveToolCandidate_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ApproveToolCandidateRequest> $request) async {
    return approveToolCandidate($call, await $request);
  }

  $async.Future<$0.ToolCandidate> approveToolCandidate(
      $grpc.ServiceCall call, $0.ApproveToolCandidateRequest request);

  $async.Future<$0.ToolCandidate> rejectToolCandidate_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RejectToolCandidateRequest> $request) async {
    return rejectToolCandidate($call, await $request);
  }

  $async.Future<$0.ToolCandidate> rejectToolCandidate(
      $grpc.ServiceCall call, $0.RejectToolCandidateRequest request);

  $async.Future<$0.ToolCandidate> setToolCandidateEnabled_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.SetToolCandidateEnabledRequest> $request) async {
    return setToolCandidateEnabled($call, await $request);
  }

  $async.Future<$0.ToolCandidate> setToolCandidateEnabled(
      $grpc.ServiceCall call, $0.SetToolCandidateEnabledRequest request);

  $async.Future<$0.DeleteToolCandidateResponse> deleteToolCandidate_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.DeleteToolCandidateRequest> $request) async {
    return deleteToolCandidate($call, await $request);
  }

  $async.Future<$0.DeleteToolCandidateResponse> deleteToolCandidate(
      $grpc.ServiceCall call, $0.DeleteToolCandidateRequest request);

  $async.Future<$0.TestXToolCandidateResponse> testXToolCandidate_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.TestXToolCandidateRequest> $request) async {
    return testXToolCandidate($call, await $request);
  }

  $async.Future<$0.TestXToolCandidateResponse> testXToolCandidate(
      $grpc.ServiceCall call, $0.TestXToolCandidateRequest request);

  $async.Future<$0.ListXToolRevisionsResponse> listXToolRevisions_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListXToolRevisionsRequest> $request) async {
    return listXToolRevisions($call, await $request);
  }

  $async.Future<$0.ListXToolRevisionsResponse> listXToolRevisions(
      $grpc.ServiceCall call, $0.ListXToolRevisionsRequest request);

  $async.Future<$0.RollbackXToolCandidateResponse> rollbackXToolCandidate_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RollbackXToolCandidateRequest> $request) async {
    return rollbackXToolCandidate($call, await $request);
  }

  $async.Future<$0.RollbackXToolCandidateResponse> rollbackXToolCandidate(
      $grpc.ServiceCall call, $0.RollbackXToolCandidateRequest request);

  $async.Future<$0.ListXToolsResponse> listXTools_Pre($grpc.ServiceCall $call,
      $async.Future<$0.ListXToolsRequest> $request) async {
    return listXTools($call, await $request);
  }

  $async.Future<$0.ListXToolsResponse> listXTools(
      $grpc.ServiceCall call, $0.ListXToolsRequest request);

  $async.Future<$0.CallXToolResponse> callXTool_Pre($grpc.ServiceCall $call,
      $async.Future<$0.CallXToolRequest> $request) async {
    return callXTool($call, await $request);
  }

  $async.Future<$0.CallXToolResponse> callXTool(
      $grpc.ServiceCall call, $0.CallXToolRequest request);
}
