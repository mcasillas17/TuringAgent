// This is a generated file - do not edit.
//
// Generated from turing/v1/inbound_a2a.proto.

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

import 'inbound_a2a.pb.dart' as $0;

export 'inbound_a2a.pb.dart';

/// Public-only management surface for the opt-in loopback inbound A2A v1.0
/// server (A2A-002).
@$pb.GrpcServiceName('turing.v1.InboundA2aService')
class InboundA2aServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  InboundA2aServiceClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.CreateInboundA2aPeerResponse> createInboundA2aPeer(
    $0.CreateInboundA2aPeerRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$createInboundA2aPeer, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListInboundA2aPeersResponse> listInboundA2aPeers(
    $0.ListInboundA2aPeersRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listInboundA2aPeers, request, options: options);
  }

  $grpc.ResponseFuture<$0.InboundA2aPeer> getInboundA2aPeer(
    $0.GetInboundA2aPeerRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getInboundA2aPeer, request, options: options);
  }

  $grpc.ResponseFuture<$0.InboundA2aPeer> updateInboundA2aPeerPolicy(
    $0.UpdateInboundA2aPeerPolicyRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$updateInboundA2aPeerPolicy, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.RotateInboundA2aPeerTokenResponse>
      rotateInboundA2aPeerToken(
    $0.RotateInboundA2aPeerTokenRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$rotateInboundA2aPeerToken, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.InboundA2aPeer> revokeInboundA2aPeer(
    $0.RevokeInboundA2aPeerRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$revokeInboundA2aPeer, request, options: options);
  }

  $grpc.ResponseFuture<$0.DeleteInboundA2aPeerResponse> deleteInboundA2aPeer(
    $0.DeleteInboundA2aPeerRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$deleteInboundA2aPeer, request, options: options);
  }

  // method descriptors

  static final _$createInboundA2aPeer = $grpc.ClientMethod<
          $0.CreateInboundA2aPeerRequest, $0.CreateInboundA2aPeerResponse>(
      '/turing.v1.InboundA2aService/CreateInboundA2aPeer',
      ($0.CreateInboundA2aPeerRequest value) => value.writeToBuffer(),
      $0.CreateInboundA2aPeerResponse.fromBuffer);
  static final _$listInboundA2aPeers = $grpc.ClientMethod<
          $0.ListInboundA2aPeersRequest, $0.ListInboundA2aPeersResponse>(
      '/turing.v1.InboundA2aService/ListInboundA2aPeers',
      ($0.ListInboundA2aPeersRequest value) => value.writeToBuffer(),
      $0.ListInboundA2aPeersResponse.fromBuffer);
  static final _$getInboundA2aPeer =
      $grpc.ClientMethod<$0.GetInboundA2aPeerRequest, $0.InboundA2aPeer>(
          '/turing.v1.InboundA2aService/GetInboundA2aPeer',
          ($0.GetInboundA2aPeerRequest value) => value.writeToBuffer(),
          $0.InboundA2aPeer.fromBuffer);
  static final _$updateInboundA2aPeerPolicy = $grpc.ClientMethod<
          $0.UpdateInboundA2aPeerPolicyRequest, $0.InboundA2aPeer>(
      '/turing.v1.InboundA2aService/UpdateInboundA2aPeerPolicy',
      ($0.UpdateInboundA2aPeerPolicyRequest value) => value.writeToBuffer(),
      $0.InboundA2aPeer.fromBuffer);
  static final _$rotateInboundA2aPeerToken = $grpc.ClientMethod<
          $0.RotateInboundA2aPeerTokenRequest,
          $0.RotateInboundA2aPeerTokenResponse>(
      '/turing.v1.InboundA2aService/RotateInboundA2aPeerToken',
      ($0.RotateInboundA2aPeerTokenRequest value) => value.writeToBuffer(),
      $0.RotateInboundA2aPeerTokenResponse.fromBuffer);
  static final _$revokeInboundA2aPeer =
      $grpc.ClientMethod<$0.RevokeInboundA2aPeerRequest, $0.InboundA2aPeer>(
          '/turing.v1.InboundA2aService/RevokeInboundA2aPeer',
          ($0.RevokeInboundA2aPeerRequest value) => value.writeToBuffer(),
          $0.InboundA2aPeer.fromBuffer);
  static final _$deleteInboundA2aPeer = $grpc.ClientMethod<
          $0.DeleteInboundA2aPeerRequest, $0.DeleteInboundA2aPeerResponse>(
      '/turing.v1.InboundA2aService/DeleteInboundA2aPeer',
      ($0.DeleteInboundA2aPeerRequest value) => value.writeToBuffer(),
      $0.DeleteInboundA2aPeerResponse.fromBuffer);
}

@$pb.GrpcServiceName('turing.v1.InboundA2aService')
abstract class InboundA2aServiceBase extends $grpc.Service {
  $core.String get $name => 'turing.v1.InboundA2aService';

  InboundA2aServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.CreateInboundA2aPeerRequest,
            $0.CreateInboundA2aPeerResponse>(
        'CreateInboundA2aPeer',
        createInboundA2aPeer_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.CreateInboundA2aPeerRequest.fromBuffer(value),
        ($0.CreateInboundA2aPeerResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListInboundA2aPeersRequest,
            $0.ListInboundA2aPeersResponse>(
        'ListInboundA2aPeers',
        listInboundA2aPeers_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListInboundA2aPeersRequest.fromBuffer(value),
        ($0.ListInboundA2aPeersResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.GetInboundA2aPeerRequest, $0.InboundA2aPeer>(
            'GetInboundA2aPeer',
            getInboundA2aPeer_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.GetInboundA2aPeerRequest.fromBuffer(value),
            ($0.InboundA2aPeer value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.UpdateInboundA2aPeerPolicyRequest,
            $0.InboundA2aPeer>(
        'UpdateInboundA2aPeerPolicy',
        updateInboundA2aPeerPolicy_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.UpdateInboundA2aPeerPolicyRequest.fromBuffer(value),
        ($0.InboundA2aPeer value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RotateInboundA2aPeerTokenRequest,
            $0.RotateInboundA2aPeerTokenResponse>(
        'RotateInboundA2aPeerToken',
        rotateInboundA2aPeerToken_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RotateInboundA2aPeerTokenRequest.fromBuffer(value),
        ($0.RotateInboundA2aPeerTokenResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.RevokeInboundA2aPeerRequest, $0.InboundA2aPeer>(
            'RevokeInboundA2aPeer',
            revokeInboundA2aPeer_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.RevokeInboundA2aPeerRequest.fromBuffer(value),
            ($0.InboundA2aPeer value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DeleteInboundA2aPeerRequest,
            $0.DeleteInboundA2aPeerResponse>(
        'DeleteInboundA2aPeer',
        deleteInboundA2aPeer_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.DeleteInboundA2aPeerRequest.fromBuffer(value),
        ($0.DeleteInboundA2aPeerResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.CreateInboundA2aPeerResponse> createInboundA2aPeer_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.CreateInboundA2aPeerRequest> $request) async {
    return createInboundA2aPeer($call, await $request);
  }

  $async.Future<$0.CreateInboundA2aPeerResponse> createInboundA2aPeer(
      $grpc.ServiceCall call, $0.CreateInboundA2aPeerRequest request);

  $async.Future<$0.ListInboundA2aPeersResponse> listInboundA2aPeers_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListInboundA2aPeersRequest> $request) async {
    return listInboundA2aPeers($call, await $request);
  }

  $async.Future<$0.ListInboundA2aPeersResponse> listInboundA2aPeers(
      $grpc.ServiceCall call, $0.ListInboundA2aPeersRequest request);

  $async.Future<$0.InboundA2aPeer> getInboundA2aPeer_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetInboundA2aPeerRequest> $request) async {
    return getInboundA2aPeer($call, await $request);
  }

  $async.Future<$0.InboundA2aPeer> getInboundA2aPeer(
      $grpc.ServiceCall call, $0.GetInboundA2aPeerRequest request);

  $async.Future<$0.InboundA2aPeer> updateInboundA2aPeerPolicy_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.UpdateInboundA2aPeerPolicyRequest> $request) async {
    return updateInboundA2aPeerPolicy($call, await $request);
  }

  $async.Future<$0.InboundA2aPeer> updateInboundA2aPeerPolicy(
      $grpc.ServiceCall call, $0.UpdateInboundA2aPeerPolicyRequest request);

  $async.Future<$0.RotateInboundA2aPeerTokenResponse>
      rotateInboundA2aPeerToken_Pre($grpc.ServiceCall $call,
          $async.Future<$0.RotateInboundA2aPeerTokenRequest> $request) async {
    return rotateInboundA2aPeerToken($call, await $request);
  }

  $async.Future<$0.RotateInboundA2aPeerTokenResponse> rotateInboundA2aPeerToken(
      $grpc.ServiceCall call, $0.RotateInboundA2aPeerTokenRequest request);

  $async.Future<$0.InboundA2aPeer> revokeInboundA2aPeer_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RevokeInboundA2aPeerRequest> $request) async {
    return revokeInboundA2aPeer($call, await $request);
  }

  $async.Future<$0.InboundA2aPeer> revokeInboundA2aPeer(
      $grpc.ServiceCall call, $0.RevokeInboundA2aPeerRequest request);

  $async.Future<$0.DeleteInboundA2aPeerResponse> deleteInboundA2aPeer_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.DeleteInboundA2aPeerRequest> $request) async {
    return deleteInboundA2aPeer($call, await $request);
  }

  $async.Future<$0.DeleteInboundA2aPeerResponse> deleteInboundA2aPeer(
      $grpc.ServiceCall call, $0.DeleteInboundA2aPeerRequest request);
}
