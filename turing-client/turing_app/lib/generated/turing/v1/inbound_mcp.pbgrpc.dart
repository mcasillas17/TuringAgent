// This is a generated file - do not edit.
//
// Generated from turing/v1/inbound_mcp.proto.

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

import 'inbound_mcp.pb.dart' as $0;

export 'inbound_mcp.pb.dart';

/// Public-only management surface for the opt-in loopback inbound Turing MCP
/// server (MCPX-001/MCPX-002), its OAuth 2.1 approvals, and its OpenAI MCP
/// Events subscriptions.
@$pb.GrpcServiceName('turing.v1.InboundMcpService')
class InboundMcpServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  InboundMcpServiceClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.CreateInboundMcpClientResponse>
      createInboundMcpClient(
    $0.CreateInboundMcpClientRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$createInboundMcpClient, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.ListInboundMcpClientsResponse> listInboundMcpClients(
    $0.ListInboundMcpClientsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listInboundMcpClients, request, options: options);
  }

  $grpc.ResponseFuture<$0.InboundMcpClient> getInboundMcpClient(
    $0.GetInboundMcpClientRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getInboundMcpClient, request, options: options);
  }

  $grpc.ResponseFuture<$0.InboundMcpClient> updateInboundMcpClientScopes(
    $0.UpdateInboundMcpClientScopesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$updateInboundMcpClientScopes, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.InboundMcpClient> updateInboundMcpClientEgressPolicy(
    $0.UpdateInboundMcpClientEgressPolicyRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$updateInboundMcpClientEgressPolicy, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.RotateInboundMcpClientTokenResponse>
      rotateInboundMcpClientToken(
    $0.RotateInboundMcpClientTokenRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$rotateInboundMcpClientToken, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.InboundMcpClient> revokeInboundMcpClient(
    $0.RevokeInboundMcpClientRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$revokeInboundMcpClient, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.DeleteInboundMcpClientResponse>
      deleteInboundMcpClient(
    $0.DeleteInboundMcpClientRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$deleteInboundMcpClient, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.ListInboundMcpEventSubscriptionsResponse>
      listInboundMcpEventSubscriptions(
    $0.ListInboundMcpEventSubscriptionsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listInboundMcpEventSubscriptions, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.RevokeInboundMcpEventSubscriptionResponse>
      revokeInboundMcpEventSubscription(
    $0.RevokeInboundMcpEventSubscriptionRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$revokeInboundMcpEventSubscription, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.ListInboundMcpOAuthRequestsResponse>
      listInboundMcpOAuthRequests(
    $0.ListInboundMcpOAuthRequestsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listInboundMcpOAuthRequests, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.ApproveInboundMcpOAuthRequestResponse>
      approveInboundMcpOAuthRequest(
    $0.ApproveInboundMcpOAuthRequestRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$approveInboundMcpOAuthRequest, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.InboundMcpOAuthRequest> denyInboundMcpOAuthRequest(
    $0.DenyInboundMcpOAuthRequestRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$denyInboundMcpOAuthRequest, request,
        options: options);
  }

  // method descriptors

  static final _$createInboundMcpClient = $grpc.ClientMethod<
          $0.CreateInboundMcpClientRequest, $0.CreateInboundMcpClientResponse>(
      '/turing.v1.InboundMcpService/CreateInboundMcpClient',
      ($0.CreateInboundMcpClientRequest value) => value.writeToBuffer(),
      $0.CreateInboundMcpClientResponse.fromBuffer);
  static final _$listInboundMcpClients = $grpc.ClientMethod<
          $0.ListInboundMcpClientsRequest, $0.ListInboundMcpClientsResponse>(
      '/turing.v1.InboundMcpService/ListInboundMcpClients',
      ($0.ListInboundMcpClientsRequest value) => value.writeToBuffer(),
      $0.ListInboundMcpClientsResponse.fromBuffer);
  static final _$getInboundMcpClient =
      $grpc.ClientMethod<$0.GetInboundMcpClientRequest, $0.InboundMcpClient>(
          '/turing.v1.InboundMcpService/GetInboundMcpClient',
          ($0.GetInboundMcpClientRequest value) => value.writeToBuffer(),
          $0.InboundMcpClient.fromBuffer);
  static final _$updateInboundMcpClientScopes = $grpc.ClientMethod<
          $0.UpdateInboundMcpClientScopesRequest, $0.InboundMcpClient>(
      '/turing.v1.InboundMcpService/UpdateInboundMcpClientScopes',
      ($0.UpdateInboundMcpClientScopesRequest value) => value.writeToBuffer(),
      $0.InboundMcpClient.fromBuffer);
  static final _$updateInboundMcpClientEgressPolicy = $grpc.ClientMethod<
          $0.UpdateInboundMcpClientEgressPolicyRequest, $0.InboundMcpClient>(
      '/turing.v1.InboundMcpService/UpdateInboundMcpClientEgressPolicy',
      ($0.UpdateInboundMcpClientEgressPolicyRequest value) =>
          value.writeToBuffer(),
      $0.InboundMcpClient.fromBuffer);
  static final _$rotateInboundMcpClientToken = $grpc.ClientMethod<
          $0.RotateInboundMcpClientTokenRequest,
          $0.RotateInboundMcpClientTokenResponse>(
      '/turing.v1.InboundMcpService/RotateInboundMcpClientToken',
      ($0.RotateInboundMcpClientTokenRequest value) => value.writeToBuffer(),
      $0.RotateInboundMcpClientTokenResponse.fromBuffer);
  static final _$revokeInboundMcpClient =
      $grpc.ClientMethod<$0.RevokeInboundMcpClientRequest, $0.InboundMcpClient>(
          '/turing.v1.InboundMcpService/RevokeInboundMcpClient',
          ($0.RevokeInboundMcpClientRequest value) => value.writeToBuffer(),
          $0.InboundMcpClient.fromBuffer);
  static final _$deleteInboundMcpClient = $grpc.ClientMethod<
          $0.DeleteInboundMcpClientRequest, $0.DeleteInboundMcpClientResponse>(
      '/turing.v1.InboundMcpService/DeleteInboundMcpClient',
      ($0.DeleteInboundMcpClientRequest value) => value.writeToBuffer(),
      $0.DeleteInboundMcpClientResponse.fromBuffer);
  static final _$listInboundMcpEventSubscriptions = $grpc.ClientMethod<
          $0.ListInboundMcpEventSubscriptionsRequest,
          $0.ListInboundMcpEventSubscriptionsResponse>(
      '/turing.v1.InboundMcpService/ListInboundMcpEventSubscriptions',
      ($0.ListInboundMcpEventSubscriptionsRequest value) =>
          value.writeToBuffer(),
      $0.ListInboundMcpEventSubscriptionsResponse.fromBuffer);
  static final _$revokeInboundMcpEventSubscription = $grpc.ClientMethod<
          $0.RevokeInboundMcpEventSubscriptionRequest,
          $0.RevokeInboundMcpEventSubscriptionResponse>(
      '/turing.v1.InboundMcpService/RevokeInboundMcpEventSubscription',
      ($0.RevokeInboundMcpEventSubscriptionRequest value) =>
          value.writeToBuffer(),
      $0.RevokeInboundMcpEventSubscriptionResponse.fromBuffer);
  static final _$listInboundMcpOAuthRequests = $grpc.ClientMethod<
          $0.ListInboundMcpOAuthRequestsRequest,
          $0.ListInboundMcpOAuthRequestsResponse>(
      '/turing.v1.InboundMcpService/ListInboundMcpOAuthRequests',
      ($0.ListInboundMcpOAuthRequestsRequest value) => value.writeToBuffer(),
      $0.ListInboundMcpOAuthRequestsResponse.fromBuffer);
  static final _$approveInboundMcpOAuthRequest = $grpc.ClientMethod<
          $0.ApproveInboundMcpOAuthRequestRequest,
          $0.ApproveInboundMcpOAuthRequestResponse>(
      '/turing.v1.InboundMcpService/ApproveInboundMcpOAuthRequest',
      ($0.ApproveInboundMcpOAuthRequestRequest value) => value.writeToBuffer(),
      $0.ApproveInboundMcpOAuthRequestResponse.fromBuffer);
  static final _$denyInboundMcpOAuthRequest = $grpc.ClientMethod<
          $0.DenyInboundMcpOAuthRequestRequest, $0.InboundMcpOAuthRequest>(
      '/turing.v1.InboundMcpService/DenyInboundMcpOAuthRequest',
      ($0.DenyInboundMcpOAuthRequestRequest value) => value.writeToBuffer(),
      $0.InboundMcpOAuthRequest.fromBuffer);
}

@$pb.GrpcServiceName('turing.v1.InboundMcpService')
abstract class InboundMcpServiceBase extends $grpc.Service {
  $core.String get $name => 'turing.v1.InboundMcpService';

  InboundMcpServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.CreateInboundMcpClientRequest,
            $0.CreateInboundMcpClientResponse>(
        'CreateInboundMcpClient',
        createInboundMcpClient_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.CreateInboundMcpClientRequest.fromBuffer(value),
        ($0.CreateInboundMcpClientResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListInboundMcpClientsRequest,
            $0.ListInboundMcpClientsResponse>(
        'ListInboundMcpClients',
        listInboundMcpClients_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListInboundMcpClientsRequest.fromBuffer(value),
        ($0.ListInboundMcpClientsResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.GetInboundMcpClientRequest, $0.InboundMcpClient>(
            'GetInboundMcpClient',
            getInboundMcpClient_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.GetInboundMcpClientRequest.fromBuffer(value),
            ($0.InboundMcpClient value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.UpdateInboundMcpClientScopesRequest,
            $0.InboundMcpClient>(
        'UpdateInboundMcpClientScopes',
        updateInboundMcpClientScopes_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.UpdateInboundMcpClientScopesRequest.fromBuffer(value),
        ($0.InboundMcpClient value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.UpdateInboundMcpClientEgressPolicyRequest,
            $0.InboundMcpClient>(
        'UpdateInboundMcpClientEgressPolicy',
        updateInboundMcpClientEgressPolicy_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.UpdateInboundMcpClientEgressPolicyRequest.fromBuffer(value),
        ($0.InboundMcpClient value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RotateInboundMcpClientTokenRequest,
            $0.RotateInboundMcpClientTokenResponse>(
        'RotateInboundMcpClientToken',
        rotateInboundMcpClientToken_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RotateInboundMcpClientTokenRequest.fromBuffer(value),
        ($0.RotateInboundMcpClientTokenResponse value) =>
            value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RevokeInboundMcpClientRequest,
            $0.InboundMcpClient>(
        'RevokeInboundMcpClient',
        revokeInboundMcpClient_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RevokeInboundMcpClientRequest.fromBuffer(value),
        ($0.InboundMcpClient value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DeleteInboundMcpClientRequest,
            $0.DeleteInboundMcpClientResponse>(
        'DeleteInboundMcpClient',
        deleteInboundMcpClient_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.DeleteInboundMcpClientRequest.fromBuffer(value),
        ($0.DeleteInboundMcpClientResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListInboundMcpEventSubscriptionsRequest,
            $0.ListInboundMcpEventSubscriptionsResponse>(
        'ListInboundMcpEventSubscriptions',
        listInboundMcpEventSubscriptions_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListInboundMcpEventSubscriptionsRequest.fromBuffer(value),
        ($0.ListInboundMcpEventSubscriptionsResponse value) =>
            value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RevokeInboundMcpEventSubscriptionRequest,
            $0.RevokeInboundMcpEventSubscriptionResponse>(
        'RevokeInboundMcpEventSubscription',
        revokeInboundMcpEventSubscription_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RevokeInboundMcpEventSubscriptionRequest.fromBuffer(value),
        ($0.RevokeInboundMcpEventSubscriptionResponse value) =>
            value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListInboundMcpOAuthRequestsRequest,
            $0.ListInboundMcpOAuthRequestsResponse>(
        'ListInboundMcpOAuthRequests',
        listInboundMcpOAuthRequests_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListInboundMcpOAuthRequestsRequest.fromBuffer(value),
        ($0.ListInboundMcpOAuthRequestsResponse value) =>
            value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ApproveInboundMcpOAuthRequestRequest,
            $0.ApproveInboundMcpOAuthRequestResponse>(
        'ApproveInboundMcpOAuthRequest',
        approveInboundMcpOAuthRequest_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ApproveInboundMcpOAuthRequestRequest.fromBuffer(value),
        ($0.ApproveInboundMcpOAuthRequestResponse value) =>
            value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DenyInboundMcpOAuthRequestRequest,
            $0.InboundMcpOAuthRequest>(
        'DenyInboundMcpOAuthRequest',
        denyInboundMcpOAuthRequest_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.DenyInboundMcpOAuthRequestRequest.fromBuffer(value),
        ($0.InboundMcpOAuthRequest value) => value.writeToBuffer()));
  }

  $async.Future<$0.CreateInboundMcpClientResponse> createInboundMcpClient_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.CreateInboundMcpClientRequest> $request) async {
    return createInboundMcpClient($call, await $request);
  }

  $async.Future<$0.CreateInboundMcpClientResponse> createInboundMcpClient(
      $grpc.ServiceCall call, $0.CreateInboundMcpClientRequest request);

  $async.Future<$0.ListInboundMcpClientsResponse> listInboundMcpClients_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListInboundMcpClientsRequest> $request) async {
    return listInboundMcpClients($call, await $request);
  }

  $async.Future<$0.ListInboundMcpClientsResponse> listInboundMcpClients(
      $grpc.ServiceCall call, $0.ListInboundMcpClientsRequest request);

  $async.Future<$0.InboundMcpClient> getInboundMcpClient_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetInboundMcpClientRequest> $request) async {
    return getInboundMcpClient($call, await $request);
  }

  $async.Future<$0.InboundMcpClient> getInboundMcpClient(
      $grpc.ServiceCall call, $0.GetInboundMcpClientRequest request);

  $async.Future<$0.InboundMcpClient> updateInboundMcpClientScopes_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.UpdateInboundMcpClientScopesRequest> $request) async {
    return updateInboundMcpClientScopes($call, await $request);
  }

  $async.Future<$0.InboundMcpClient> updateInboundMcpClientScopes(
      $grpc.ServiceCall call, $0.UpdateInboundMcpClientScopesRequest request);

  $async.Future<$0.InboundMcpClient> updateInboundMcpClientEgressPolicy_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.UpdateInboundMcpClientEgressPolicyRequest>
          $request) async {
    return updateInboundMcpClientEgressPolicy($call, await $request);
  }

  $async.Future<$0.InboundMcpClient> updateInboundMcpClientEgressPolicy(
      $grpc.ServiceCall call,
      $0.UpdateInboundMcpClientEgressPolicyRequest request);

  $async.Future<$0.RotateInboundMcpClientTokenResponse>
      rotateInboundMcpClientToken_Pre($grpc.ServiceCall $call,
          $async.Future<$0.RotateInboundMcpClientTokenRequest> $request) async {
    return rotateInboundMcpClientToken($call, await $request);
  }

  $async.Future<$0.RotateInboundMcpClientTokenResponse>
      rotateInboundMcpClientToken($grpc.ServiceCall call,
          $0.RotateInboundMcpClientTokenRequest request);

  $async.Future<$0.InboundMcpClient> revokeInboundMcpClient_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RevokeInboundMcpClientRequest> $request) async {
    return revokeInboundMcpClient($call, await $request);
  }

  $async.Future<$0.InboundMcpClient> revokeInboundMcpClient(
      $grpc.ServiceCall call, $0.RevokeInboundMcpClientRequest request);

  $async.Future<$0.DeleteInboundMcpClientResponse> deleteInboundMcpClient_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.DeleteInboundMcpClientRequest> $request) async {
    return deleteInboundMcpClient($call, await $request);
  }

  $async.Future<$0.DeleteInboundMcpClientResponse> deleteInboundMcpClient(
      $grpc.ServiceCall call, $0.DeleteInboundMcpClientRequest request);

  $async.Future<$0.ListInboundMcpEventSubscriptionsResponse>
      listInboundMcpEventSubscriptions_Pre(
          $grpc.ServiceCall $call,
          $async.Future<$0.ListInboundMcpEventSubscriptionsRequest>
              $request) async {
    return listInboundMcpEventSubscriptions($call, await $request);
  }

  $async.Future<$0.ListInboundMcpEventSubscriptionsResponse>
      listInboundMcpEventSubscriptions($grpc.ServiceCall call,
          $0.ListInboundMcpEventSubscriptionsRequest request);

  $async.Future<$0.RevokeInboundMcpEventSubscriptionResponse>
      revokeInboundMcpEventSubscription_Pre(
          $grpc.ServiceCall $call,
          $async.Future<$0.RevokeInboundMcpEventSubscriptionRequest>
              $request) async {
    return revokeInboundMcpEventSubscription($call, await $request);
  }

  $async.Future<$0.RevokeInboundMcpEventSubscriptionResponse>
      revokeInboundMcpEventSubscription($grpc.ServiceCall call,
          $0.RevokeInboundMcpEventSubscriptionRequest request);

  $async.Future<$0.ListInboundMcpOAuthRequestsResponse>
      listInboundMcpOAuthRequests_Pre($grpc.ServiceCall $call,
          $async.Future<$0.ListInboundMcpOAuthRequestsRequest> $request) async {
    return listInboundMcpOAuthRequests($call, await $request);
  }

  $async.Future<$0.ListInboundMcpOAuthRequestsResponse>
      listInboundMcpOAuthRequests($grpc.ServiceCall call,
          $0.ListInboundMcpOAuthRequestsRequest request);

  $async.Future<$0.ApproveInboundMcpOAuthRequestResponse>
      approveInboundMcpOAuthRequest_Pre(
          $grpc.ServiceCall $call,
          $async.Future<$0.ApproveInboundMcpOAuthRequestRequest>
              $request) async {
    return approveInboundMcpOAuthRequest($call, await $request);
  }

  $async.Future<$0.ApproveInboundMcpOAuthRequestResponse>
      approveInboundMcpOAuthRequest($grpc.ServiceCall call,
          $0.ApproveInboundMcpOAuthRequestRequest request);

  $async.Future<$0.InboundMcpOAuthRequest> denyInboundMcpOAuthRequest_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.DenyInboundMcpOAuthRequestRequest> $request) async {
    return denyInboundMcpOAuthRequest($call, await $request);
  }

  $async.Future<$0.InboundMcpOAuthRequest> denyInboundMcpOAuthRequest(
      $grpc.ServiceCall call, $0.DenyInboundMcpOAuthRequestRequest request);
}
