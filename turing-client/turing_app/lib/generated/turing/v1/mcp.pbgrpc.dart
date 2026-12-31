// This is a generated file - do not edit.
//
// Generated from turing/v1/mcp.proto.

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

import 'mcp.pb.dart' as $0;

export 'mcp.pb.dart';

@$pb.GrpcServiceName('turing.v1.McpRegistryService')
class McpRegistryServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  McpRegistryServiceClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.ListMcpServersResponse> listMcpServers(
    $0.ListMcpServersRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listMcpServers, request, options: options);
  }

  $grpc.ResponseFuture<$0.McpServerDescriptor> setMcpServerEnabled(
    $0.SetMcpServerEnabledRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setMcpServerEnabled, request, options: options);
  }

  $grpc.ResponseFuture<$0.McpToolDescriptor> updateMcpToolPolicy(
    $0.UpdateMcpToolPolicyRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$updateMcpToolPolicy, request, options: options);
  }

  $grpc.ResponseFuture<$0.McpToolDescriptor> updateToolPolicyByName(
    $0.UpdateToolPolicyByNameRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$updateToolPolicyByName, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.ListPseudoServerToolsResponse> listPseudoServerTools(
    $0.ListPseudoServerToolsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listPseudoServerTools, request, options: options);
  }

  $grpc.ResponseFuture<$0.DeleteMcpServerResponse> deleteMcpServer(
    $0.DeleteMcpServerRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$deleteMcpServer, request, options: options);
  }

  $grpc.ResponseFuture<$0.McpServerDescriptor> registerMcpServer(
    $0.RegisterMcpServerRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$registerMcpServer, request, options: options);
  }

  $grpc.ResponseFuture<$0.ReimportMcpJsonResponse> reimportMcpJson(
    $0.ReimportMcpJsonRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$reimportMcpJson, request, options: options);
  }

  $grpc.ResponseFuture<$0.McpServerDescriptor> rotateMcpServerToken(
    $0.RotateMcpServerTokenRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$rotateMcpServerToken, request, options: options);
  }

  $grpc.ResponseFuture<$0.McpServerDescriptor> setMcpServerCustomHeaders(
    $0.SetMcpServerCustomHeadersRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setMcpServerCustomHeaders, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.McpServerDescriptor> setMcpServerOAuthConfig(
    $0.SetMcpServerOAuthConfigRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setMcpServerOAuthConfig, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.CallRegisteredMcpToolResponse> callRegisteredMcpTool(
    $0.CallRegisteredMcpToolRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$callRegisteredMcpTool, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListRemoteOperationsResponse> listRemoteOperations(
    $0.ListRemoteOperationsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listRemoteOperations, request, options: options);
  }

  $grpc.ResponseFuture<$0.McpRemoteOperation> getRemoteOperation(
    $0.GetRemoteOperationRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getRemoteOperation, request, options: options);
  }

  $grpc.ResponseFuture<$0.CancelRemoteOperationResponse> cancelRemoteOperation(
    $0.CancelRemoteOperationRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$cancelRemoteOperation, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListPendingElicitationsResponse>
      listPendingElicitations(
    $0.ListPendingElicitationsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listPendingElicitations, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.McpElicitationRequest> getElicitation(
    $0.GetElicitationRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getElicitation, request, options: options);
  }

  $grpc.ResponseFuture<$0.SubmitElicitationResponseResponse>
      submitElicitationResponse(
    $0.SubmitElicitationResponseRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$submitElicitationResponse, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.DeclineElicitationResponse> declineElicitation(
    $0.DeclineElicitationRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$declineElicitation, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListCuratedMcpCatalogResponse> listCuratedMcpCatalog(
    $0.ListCuratedMcpCatalogRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listCuratedMcpCatalog, request, options: options);
  }

  $grpc.ResponseFuture<$0.McpServerDescriptor> importCuratedMcpServer(
    $0.ImportCuratedMcpServerRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$importCuratedMcpServer, request,
        options: options);
  }

  // method descriptors

  static final _$listMcpServers =
      $grpc.ClientMethod<$0.ListMcpServersRequest, $0.ListMcpServersResponse>(
          '/turing.v1.McpRegistryService/ListMcpServers',
          ($0.ListMcpServersRequest value) => value.writeToBuffer(),
          $0.ListMcpServersResponse.fromBuffer);
  static final _$setMcpServerEnabled =
      $grpc.ClientMethod<$0.SetMcpServerEnabledRequest, $0.McpServerDescriptor>(
          '/turing.v1.McpRegistryService/SetMcpServerEnabled',
          ($0.SetMcpServerEnabledRequest value) => value.writeToBuffer(),
          $0.McpServerDescriptor.fromBuffer);
  static final _$updateMcpToolPolicy =
      $grpc.ClientMethod<$0.UpdateMcpToolPolicyRequest, $0.McpToolDescriptor>(
          '/turing.v1.McpRegistryService/UpdateMcpToolPolicy',
          ($0.UpdateMcpToolPolicyRequest value) => value.writeToBuffer(),
          $0.McpToolDescriptor.fromBuffer);
  static final _$updateToolPolicyByName = $grpc.ClientMethod<
          $0.UpdateToolPolicyByNameRequest, $0.McpToolDescriptor>(
      '/turing.v1.McpRegistryService/UpdateToolPolicyByName',
      ($0.UpdateToolPolicyByNameRequest value) => value.writeToBuffer(),
      $0.McpToolDescriptor.fromBuffer);
  static final _$listPseudoServerTools = $grpc.ClientMethod<
          $0.ListPseudoServerToolsRequest, $0.ListPseudoServerToolsResponse>(
      '/turing.v1.McpRegistryService/ListPseudoServerTools',
      ($0.ListPseudoServerToolsRequest value) => value.writeToBuffer(),
      $0.ListPseudoServerToolsResponse.fromBuffer);
  static final _$deleteMcpServer =
      $grpc.ClientMethod<$0.DeleteMcpServerRequest, $0.DeleteMcpServerResponse>(
          '/turing.v1.McpRegistryService/DeleteMcpServer',
          ($0.DeleteMcpServerRequest value) => value.writeToBuffer(),
          $0.DeleteMcpServerResponse.fromBuffer);
  static final _$registerMcpServer =
      $grpc.ClientMethod<$0.RegisterMcpServerRequest, $0.McpServerDescriptor>(
          '/turing.v1.McpRegistryService/RegisterMcpServer',
          ($0.RegisterMcpServerRequest value) => value.writeToBuffer(),
          $0.McpServerDescriptor.fromBuffer);
  static final _$reimportMcpJson =
      $grpc.ClientMethod<$0.ReimportMcpJsonRequest, $0.ReimportMcpJsonResponse>(
          '/turing.v1.McpRegistryService/ReimportMcpJson',
          ($0.ReimportMcpJsonRequest value) => value.writeToBuffer(),
          $0.ReimportMcpJsonResponse.fromBuffer);
  static final _$rotateMcpServerToken = $grpc.ClientMethod<
          $0.RotateMcpServerTokenRequest, $0.McpServerDescriptor>(
      '/turing.v1.McpRegistryService/RotateMcpServerToken',
      ($0.RotateMcpServerTokenRequest value) => value.writeToBuffer(),
      $0.McpServerDescriptor.fromBuffer);
  static final _$setMcpServerCustomHeaders = $grpc.ClientMethod<
          $0.SetMcpServerCustomHeadersRequest, $0.McpServerDescriptor>(
      '/turing.v1.McpRegistryService/SetMcpServerCustomHeaders',
      ($0.SetMcpServerCustomHeadersRequest value) => value.writeToBuffer(),
      $0.McpServerDescriptor.fromBuffer);
  static final _$setMcpServerOAuthConfig = $grpc.ClientMethod<
          $0.SetMcpServerOAuthConfigRequest, $0.McpServerDescriptor>(
      '/turing.v1.McpRegistryService/SetMcpServerOAuthConfig',
      ($0.SetMcpServerOAuthConfigRequest value) => value.writeToBuffer(),
      $0.McpServerDescriptor.fromBuffer);
  static final _$callRegisteredMcpTool = $grpc.ClientMethod<
          $0.CallRegisteredMcpToolRequest, $0.CallRegisteredMcpToolResponse>(
      '/turing.v1.McpRegistryService/CallRegisteredMcpTool',
      ($0.CallRegisteredMcpToolRequest value) => value.writeToBuffer(),
      $0.CallRegisteredMcpToolResponse.fromBuffer);
  static final _$listRemoteOperations = $grpc.ClientMethod<
          $0.ListRemoteOperationsRequest, $0.ListRemoteOperationsResponse>(
      '/turing.v1.McpRegistryService/ListRemoteOperations',
      ($0.ListRemoteOperationsRequest value) => value.writeToBuffer(),
      $0.ListRemoteOperationsResponse.fromBuffer);
  static final _$getRemoteOperation =
      $grpc.ClientMethod<$0.GetRemoteOperationRequest, $0.McpRemoteOperation>(
          '/turing.v1.McpRegistryService/GetRemoteOperation',
          ($0.GetRemoteOperationRequest value) => value.writeToBuffer(),
          $0.McpRemoteOperation.fromBuffer);
  static final _$cancelRemoteOperation = $grpc.ClientMethod<
          $0.CancelRemoteOperationRequest, $0.CancelRemoteOperationResponse>(
      '/turing.v1.McpRegistryService/CancelRemoteOperation',
      ($0.CancelRemoteOperationRequest value) => value.writeToBuffer(),
      $0.CancelRemoteOperationResponse.fromBuffer);
  static final _$listPendingElicitations = $grpc.ClientMethod<
          $0.ListPendingElicitationsRequest,
          $0.ListPendingElicitationsResponse>(
      '/turing.v1.McpRegistryService/ListPendingElicitations',
      ($0.ListPendingElicitationsRequest value) => value.writeToBuffer(),
      $0.ListPendingElicitationsResponse.fromBuffer);
  static final _$getElicitation =
      $grpc.ClientMethod<$0.GetElicitationRequest, $0.McpElicitationRequest>(
          '/turing.v1.McpRegistryService/GetElicitation',
          ($0.GetElicitationRequest value) => value.writeToBuffer(),
          $0.McpElicitationRequest.fromBuffer);
  static final _$submitElicitationResponse = $grpc.ClientMethod<
          $0.SubmitElicitationResponseRequest,
          $0.SubmitElicitationResponseResponse>(
      '/turing.v1.McpRegistryService/SubmitElicitationResponse',
      ($0.SubmitElicitationResponseRequest value) => value.writeToBuffer(),
      $0.SubmitElicitationResponseResponse.fromBuffer);
  static final _$declineElicitation = $grpc.ClientMethod<
          $0.DeclineElicitationRequest, $0.DeclineElicitationResponse>(
      '/turing.v1.McpRegistryService/DeclineElicitation',
      ($0.DeclineElicitationRequest value) => value.writeToBuffer(),
      $0.DeclineElicitationResponse.fromBuffer);
  static final _$listCuratedMcpCatalog = $grpc.ClientMethod<
          $0.ListCuratedMcpCatalogRequest, $0.ListCuratedMcpCatalogResponse>(
      '/turing.v1.McpRegistryService/ListCuratedMcpCatalog',
      ($0.ListCuratedMcpCatalogRequest value) => value.writeToBuffer(),
      $0.ListCuratedMcpCatalogResponse.fromBuffer);
  static final _$importCuratedMcpServer = $grpc.ClientMethod<
          $0.ImportCuratedMcpServerRequest, $0.McpServerDescriptor>(
      '/turing.v1.McpRegistryService/ImportCuratedMcpServer',
      ($0.ImportCuratedMcpServerRequest value) => value.writeToBuffer(),
      $0.McpServerDescriptor.fromBuffer);
}

@$pb.GrpcServiceName('turing.v1.McpRegistryService')
abstract class McpRegistryServiceBase extends $grpc.Service {
  $core.String get $name => 'turing.v1.McpRegistryService';

  McpRegistryServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.ListMcpServersRequest,
            $0.ListMcpServersResponse>(
        'ListMcpServers',
        listMcpServers_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListMcpServersRequest.fromBuffer(value),
        ($0.ListMcpServersResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SetMcpServerEnabledRequest,
            $0.McpServerDescriptor>(
        'SetMcpServerEnabled',
        setMcpServerEnabled_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SetMcpServerEnabledRequest.fromBuffer(value),
        ($0.McpServerDescriptor value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.UpdateMcpToolPolicyRequest,
            $0.McpToolDescriptor>(
        'UpdateMcpToolPolicy',
        updateMcpToolPolicy_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.UpdateMcpToolPolicyRequest.fromBuffer(value),
        ($0.McpToolDescriptor value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.UpdateToolPolicyByNameRequest,
            $0.McpToolDescriptor>(
        'UpdateToolPolicyByName',
        updateToolPolicyByName_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.UpdateToolPolicyByNameRequest.fromBuffer(value),
        ($0.McpToolDescriptor value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListPseudoServerToolsRequest,
            $0.ListPseudoServerToolsResponse>(
        'ListPseudoServerTools',
        listPseudoServerTools_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListPseudoServerToolsRequest.fromBuffer(value),
        ($0.ListPseudoServerToolsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DeleteMcpServerRequest,
            $0.DeleteMcpServerResponse>(
        'DeleteMcpServer',
        deleteMcpServer_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.DeleteMcpServerRequest.fromBuffer(value),
        ($0.DeleteMcpServerResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RegisterMcpServerRequest,
            $0.McpServerDescriptor>(
        'RegisterMcpServer',
        registerMcpServer_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RegisterMcpServerRequest.fromBuffer(value),
        ($0.McpServerDescriptor value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ReimportMcpJsonRequest,
            $0.ReimportMcpJsonResponse>(
        'ReimportMcpJson',
        reimportMcpJson_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ReimportMcpJsonRequest.fromBuffer(value),
        ($0.ReimportMcpJsonResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RotateMcpServerTokenRequest,
            $0.McpServerDescriptor>(
        'RotateMcpServerToken',
        rotateMcpServerToken_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RotateMcpServerTokenRequest.fromBuffer(value),
        ($0.McpServerDescriptor value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SetMcpServerCustomHeadersRequest,
            $0.McpServerDescriptor>(
        'SetMcpServerCustomHeaders',
        setMcpServerCustomHeaders_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SetMcpServerCustomHeadersRequest.fromBuffer(value),
        ($0.McpServerDescriptor value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SetMcpServerOAuthConfigRequest,
            $0.McpServerDescriptor>(
        'SetMcpServerOAuthConfig',
        setMcpServerOAuthConfig_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SetMcpServerOAuthConfigRequest.fromBuffer(value),
        ($0.McpServerDescriptor value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.CallRegisteredMcpToolRequest,
            $0.CallRegisteredMcpToolResponse>(
        'CallRegisteredMcpTool',
        callRegisteredMcpTool_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.CallRegisteredMcpToolRequest.fromBuffer(value),
        ($0.CallRegisteredMcpToolResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListRemoteOperationsRequest,
            $0.ListRemoteOperationsResponse>(
        'ListRemoteOperations',
        listRemoteOperations_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListRemoteOperationsRequest.fromBuffer(value),
        ($0.ListRemoteOperationsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.GetRemoteOperationRequest,
            $0.McpRemoteOperation>(
        'GetRemoteOperation',
        getRemoteOperation_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.GetRemoteOperationRequest.fromBuffer(value),
        ($0.McpRemoteOperation value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.CancelRemoteOperationRequest,
            $0.CancelRemoteOperationResponse>(
        'CancelRemoteOperation',
        cancelRemoteOperation_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.CancelRemoteOperationRequest.fromBuffer(value),
        ($0.CancelRemoteOperationResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListPendingElicitationsRequest,
            $0.ListPendingElicitationsResponse>(
        'ListPendingElicitations',
        listPendingElicitations_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListPendingElicitationsRequest.fromBuffer(value),
        ($0.ListPendingElicitationsResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.GetElicitationRequest, $0.McpElicitationRequest>(
            'GetElicitation',
            getElicitation_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.GetElicitationRequest.fromBuffer(value),
            ($0.McpElicitationRequest value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SubmitElicitationResponseRequest,
            $0.SubmitElicitationResponseResponse>(
        'SubmitElicitationResponse',
        submitElicitationResponse_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SubmitElicitationResponseRequest.fromBuffer(value),
        ($0.SubmitElicitationResponseResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DeclineElicitationRequest,
            $0.DeclineElicitationResponse>(
        'DeclineElicitation',
        declineElicitation_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.DeclineElicitationRequest.fromBuffer(value),
        ($0.DeclineElicitationResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListCuratedMcpCatalogRequest,
            $0.ListCuratedMcpCatalogResponse>(
        'ListCuratedMcpCatalog',
        listCuratedMcpCatalog_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListCuratedMcpCatalogRequest.fromBuffer(value),
        ($0.ListCuratedMcpCatalogResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ImportCuratedMcpServerRequest,
            $0.McpServerDescriptor>(
        'ImportCuratedMcpServer',
        importCuratedMcpServer_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ImportCuratedMcpServerRequest.fromBuffer(value),
        ($0.McpServerDescriptor value) => value.writeToBuffer()));
  }

  $async.Future<$0.ListMcpServersResponse> listMcpServers_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListMcpServersRequest> $request) async {
    return listMcpServers($call, await $request);
  }

  $async.Future<$0.ListMcpServersResponse> listMcpServers(
      $grpc.ServiceCall call, $0.ListMcpServersRequest request);

  $async.Future<$0.McpServerDescriptor> setMcpServerEnabled_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.SetMcpServerEnabledRequest> $request) async {
    return setMcpServerEnabled($call, await $request);
  }

  $async.Future<$0.McpServerDescriptor> setMcpServerEnabled(
      $grpc.ServiceCall call, $0.SetMcpServerEnabledRequest request);

  $async.Future<$0.McpToolDescriptor> updateMcpToolPolicy_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.UpdateMcpToolPolicyRequest> $request) async {
    return updateMcpToolPolicy($call, await $request);
  }

  $async.Future<$0.McpToolDescriptor> updateMcpToolPolicy(
      $grpc.ServiceCall call, $0.UpdateMcpToolPolicyRequest request);

  $async.Future<$0.McpToolDescriptor> updateToolPolicyByName_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.UpdateToolPolicyByNameRequest> $request) async {
    return updateToolPolicyByName($call, await $request);
  }

  $async.Future<$0.McpToolDescriptor> updateToolPolicyByName(
      $grpc.ServiceCall call, $0.UpdateToolPolicyByNameRequest request);

  $async.Future<$0.ListPseudoServerToolsResponse> listPseudoServerTools_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListPseudoServerToolsRequest> $request) async {
    return listPseudoServerTools($call, await $request);
  }

  $async.Future<$0.ListPseudoServerToolsResponse> listPseudoServerTools(
      $grpc.ServiceCall call, $0.ListPseudoServerToolsRequest request);

  $async.Future<$0.DeleteMcpServerResponse> deleteMcpServer_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.DeleteMcpServerRequest> $request) async {
    return deleteMcpServer($call, await $request);
  }

  $async.Future<$0.DeleteMcpServerResponse> deleteMcpServer(
      $grpc.ServiceCall call, $0.DeleteMcpServerRequest request);

  $async.Future<$0.McpServerDescriptor> registerMcpServer_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RegisterMcpServerRequest> $request) async {
    return registerMcpServer($call, await $request);
  }

  $async.Future<$0.McpServerDescriptor> registerMcpServer(
      $grpc.ServiceCall call, $0.RegisterMcpServerRequest request);

  $async.Future<$0.ReimportMcpJsonResponse> reimportMcpJson_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ReimportMcpJsonRequest> $request) async {
    return reimportMcpJson($call, await $request);
  }

  $async.Future<$0.ReimportMcpJsonResponse> reimportMcpJson(
      $grpc.ServiceCall call, $0.ReimportMcpJsonRequest request);

  $async.Future<$0.McpServerDescriptor> rotateMcpServerToken_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RotateMcpServerTokenRequest> $request) async {
    return rotateMcpServerToken($call, await $request);
  }

  $async.Future<$0.McpServerDescriptor> rotateMcpServerToken(
      $grpc.ServiceCall call, $0.RotateMcpServerTokenRequest request);

  $async.Future<$0.McpServerDescriptor> setMcpServerCustomHeaders_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.SetMcpServerCustomHeadersRequest> $request) async {
    return setMcpServerCustomHeaders($call, await $request);
  }

  $async.Future<$0.McpServerDescriptor> setMcpServerCustomHeaders(
      $grpc.ServiceCall call, $0.SetMcpServerCustomHeadersRequest request);

  $async.Future<$0.McpServerDescriptor> setMcpServerOAuthConfig_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.SetMcpServerOAuthConfigRequest> $request) async {
    return setMcpServerOAuthConfig($call, await $request);
  }

  $async.Future<$0.McpServerDescriptor> setMcpServerOAuthConfig(
      $grpc.ServiceCall call, $0.SetMcpServerOAuthConfigRequest request);

  $async.Future<$0.CallRegisteredMcpToolResponse> callRegisteredMcpTool_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.CallRegisteredMcpToolRequest> $request) async {
    return callRegisteredMcpTool($call, await $request);
  }

  $async.Future<$0.CallRegisteredMcpToolResponse> callRegisteredMcpTool(
      $grpc.ServiceCall call, $0.CallRegisteredMcpToolRequest request);

  $async.Future<$0.ListRemoteOperationsResponse> listRemoteOperations_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListRemoteOperationsRequest> $request) async {
    return listRemoteOperations($call, await $request);
  }

  $async.Future<$0.ListRemoteOperationsResponse> listRemoteOperations(
      $grpc.ServiceCall call, $0.ListRemoteOperationsRequest request);

  $async.Future<$0.McpRemoteOperation> getRemoteOperation_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetRemoteOperationRequest> $request) async {
    return getRemoteOperation($call, await $request);
  }

  $async.Future<$0.McpRemoteOperation> getRemoteOperation(
      $grpc.ServiceCall call, $0.GetRemoteOperationRequest request);

  $async.Future<$0.CancelRemoteOperationResponse> cancelRemoteOperation_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.CancelRemoteOperationRequest> $request) async {
    return cancelRemoteOperation($call, await $request);
  }

  $async.Future<$0.CancelRemoteOperationResponse> cancelRemoteOperation(
      $grpc.ServiceCall call, $0.CancelRemoteOperationRequest request);

  $async.Future<$0.ListPendingElicitationsResponse> listPendingElicitations_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListPendingElicitationsRequest> $request) async {
    return listPendingElicitations($call, await $request);
  }

  $async.Future<$0.ListPendingElicitationsResponse> listPendingElicitations(
      $grpc.ServiceCall call, $0.ListPendingElicitationsRequest request);

  $async.Future<$0.McpElicitationRequest> getElicitation_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetElicitationRequest> $request) async {
    return getElicitation($call, await $request);
  }

  $async.Future<$0.McpElicitationRequest> getElicitation(
      $grpc.ServiceCall call, $0.GetElicitationRequest request);

  $async.Future<$0.SubmitElicitationResponseResponse>
      submitElicitationResponse_Pre($grpc.ServiceCall $call,
          $async.Future<$0.SubmitElicitationResponseRequest> $request) async {
    return submitElicitationResponse($call, await $request);
  }

  $async.Future<$0.SubmitElicitationResponseResponse> submitElicitationResponse(
      $grpc.ServiceCall call, $0.SubmitElicitationResponseRequest request);

  $async.Future<$0.DeclineElicitationResponse> declineElicitation_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.DeclineElicitationRequest> $request) async {
    return declineElicitation($call, await $request);
  }

  $async.Future<$0.DeclineElicitationResponse> declineElicitation(
      $grpc.ServiceCall call, $0.DeclineElicitationRequest request);

  $async.Future<$0.ListCuratedMcpCatalogResponse> listCuratedMcpCatalog_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListCuratedMcpCatalogRequest> $request) async {
    return listCuratedMcpCatalog($call, await $request);
  }

  $async.Future<$0.ListCuratedMcpCatalogResponse> listCuratedMcpCatalog(
      $grpc.ServiceCall call, $0.ListCuratedMcpCatalogRequest request);

  $async.Future<$0.McpServerDescriptor> importCuratedMcpServer_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ImportCuratedMcpServerRequest> $request) async {
    return importCuratedMcpServer($call, await $request);
  }

  $async.Future<$0.McpServerDescriptor> importCuratedMcpServer(
      $grpc.ServiceCall call, $0.ImportCuratedMcpServerRequest request);
}
