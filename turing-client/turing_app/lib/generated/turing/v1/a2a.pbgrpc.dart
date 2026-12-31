// This is a generated file - do not edit.
//
// Generated from turing/v1/a2a.proto.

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

import 'a2a.pb.dart' as $0;

export 'a2a.pb.dart';

/// Split into public management and internal runtime dispatch facets:
/// public manages peers; internal lists and invokes enabled peer tools.
@$pb.GrpcServiceName('turing.v1.A2aService')
class A2aServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  A2aServiceClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.A2aPeer> registerA2aPeer(
    $0.RegisterA2aPeerRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$registerA2aPeer, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListA2aPeersResponse> listA2aPeers(
    $0.ListA2aPeersRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listA2aPeers, request, options: options);
  }

  $grpc.ResponseFuture<$0.A2aPeer> getA2aPeer(
    $0.GetA2aPeerRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getA2aPeer, request, options: options);
  }

  $grpc.ResponseFuture<$0.A2aPeer> setA2aPeerEnabled(
    $0.SetA2aPeerEnabledRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setA2aPeerEnabled, request, options: options);
  }

  $grpc.ResponseFuture<$0.A2aPeer> refreshA2aPeerCard(
    $0.RefreshA2aPeerCardRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$refreshA2aPeerCard, request, options: options);
  }

  $grpc.ResponseFuture<$0.A2aPeer> rotateA2aPeerCredential(
    $0.RotateA2aPeerCredentialRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$rotateA2aPeerCredential, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.DeleteA2aPeerResponse> deleteA2aPeer(
    $0.DeleteA2aPeerRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$deleteA2aPeer, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListA2aToolsResponse> listA2aTools(
    $0.ListA2aToolsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listA2aTools, request, options: options);
  }

  $grpc.ResponseFuture<$0.CallA2aToolResponse> callA2aTool(
    $0.CallA2aToolRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$callA2aTool, request, options: options);
  }

  // method descriptors

  static final _$registerA2aPeer =
      $grpc.ClientMethod<$0.RegisterA2aPeerRequest, $0.A2aPeer>(
          '/turing.v1.A2aService/RegisterA2aPeer',
          ($0.RegisterA2aPeerRequest value) => value.writeToBuffer(),
          $0.A2aPeer.fromBuffer);
  static final _$listA2aPeers =
      $grpc.ClientMethod<$0.ListA2aPeersRequest, $0.ListA2aPeersResponse>(
          '/turing.v1.A2aService/ListA2aPeers',
          ($0.ListA2aPeersRequest value) => value.writeToBuffer(),
          $0.ListA2aPeersResponse.fromBuffer);
  static final _$getA2aPeer =
      $grpc.ClientMethod<$0.GetA2aPeerRequest, $0.A2aPeer>(
          '/turing.v1.A2aService/GetA2aPeer',
          ($0.GetA2aPeerRequest value) => value.writeToBuffer(),
          $0.A2aPeer.fromBuffer);
  static final _$setA2aPeerEnabled =
      $grpc.ClientMethod<$0.SetA2aPeerEnabledRequest, $0.A2aPeer>(
          '/turing.v1.A2aService/SetA2aPeerEnabled',
          ($0.SetA2aPeerEnabledRequest value) => value.writeToBuffer(),
          $0.A2aPeer.fromBuffer);
  static final _$refreshA2aPeerCard =
      $grpc.ClientMethod<$0.RefreshA2aPeerCardRequest, $0.A2aPeer>(
          '/turing.v1.A2aService/RefreshA2aPeerCard',
          ($0.RefreshA2aPeerCardRequest value) => value.writeToBuffer(),
          $0.A2aPeer.fromBuffer);
  static final _$rotateA2aPeerCredential =
      $grpc.ClientMethod<$0.RotateA2aPeerCredentialRequest, $0.A2aPeer>(
          '/turing.v1.A2aService/RotateA2aPeerCredential',
          ($0.RotateA2aPeerCredentialRequest value) => value.writeToBuffer(),
          $0.A2aPeer.fromBuffer);
  static final _$deleteA2aPeer =
      $grpc.ClientMethod<$0.DeleteA2aPeerRequest, $0.DeleteA2aPeerResponse>(
          '/turing.v1.A2aService/DeleteA2aPeer',
          ($0.DeleteA2aPeerRequest value) => value.writeToBuffer(),
          $0.DeleteA2aPeerResponse.fromBuffer);
  static final _$listA2aTools =
      $grpc.ClientMethod<$0.ListA2aToolsRequest, $0.ListA2aToolsResponse>(
          '/turing.v1.A2aService/ListA2aTools',
          ($0.ListA2aToolsRequest value) => value.writeToBuffer(),
          $0.ListA2aToolsResponse.fromBuffer);
  static final _$callA2aTool =
      $grpc.ClientMethod<$0.CallA2aToolRequest, $0.CallA2aToolResponse>(
          '/turing.v1.A2aService/CallA2aTool',
          ($0.CallA2aToolRequest value) => value.writeToBuffer(),
          $0.CallA2aToolResponse.fromBuffer);
}

@$pb.GrpcServiceName('turing.v1.A2aService')
abstract class A2aServiceBase extends $grpc.Service {
  $core.String get $name => 'turing.v1.A2aService';

  A2aServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.RegisterA2aPeerRequest, $0.A2aPeer>(
        'RegisterA2aPeer',
        registerA2aPeer_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RegisterA2aPeerRequest.fromBuffer(value),
        ($0.A2aPeer value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.ListA2aPeersRequest, $0.ListA2aPeersResponse>(
            'ListA2aPeers',
            listA2aPeers_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.ListA2aPeersRequest.fromBuffer(value),
            ($0.ListA2aPeersResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.GetA2aPeerRequest, $0.A2aPeer>(
        'GetA2aPeer',
        getA2aPeer_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.GetA2aPeerRequest.fromBuffer(value),
        ($0.A2aPeer value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SetA2aPeerEnabledRequest, $0.A2aPeer>(
        'SetA2aPeerEnabled',
        setA2aPeerEnabled_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SetA2aPeerEnabledRequest.fromBuffer(value),
        ($0.A2aPeer value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RefreshA2aPeerCardRequest, $0.A2aPeer>(
        'RefreshA2aPeerCard',
        refreshA2aPeerCard_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RefreshA2aPeerCardRequest.fromBuffer(value),
        ($0.A2aPeer value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.RotateA2aPeerCredentialRequest, $0.A2aPeer>(
            'RotateA2aPeerCredential',
            rotateA2aPeerCredential_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.RotateA2aPeerCredentialRequest.fromBuffer(value),
            ($0.A2aPeer value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.DeleteA2aPeerRequest, $0.DeleteA2aPeerResponse>(
            'DeleteA2aPeer',
            deleteA2aPeer_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.DeleteA2aPeerRequest.fromBuffer(value),
            ($0.DeleteA2aPeerResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.ListA2aToolsRequest, $0.ListA2aToolsResponse>(
            'ListA2aTools',
            listA2aTools_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.ListA2aToolsRequest.fromBuffer(value),
            ($0.ListA2aToolsResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.CallA2aToolRequest, $0.CallA2aToolResponse>(
            'CallA2aTool',
            callA2aTool_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.CallA2aToolRequest.fromBuffer(value),
            ($0.CallA2aToolResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.A2aPeer> registerA2aPeer_Pre($grpc.ServiceCall $call,
      $async.Future<$0.RegisterA2aPeerRequest> $request) async {
    return registerA2aPeer($call, await $request);
  }

  $async.Future<$0.A2aPeer> registerA2aPeer(
      $grpc.ServiceCall call, $0.RegisterA2aPeerRequest request);

  $async.Future<$0.ListA2aPeersResponse> listA2aPeers_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListA2aPeersRequest> $request) async {
    return listA2aPeers($call, await $request);
  }

  $async.Future<$0.ListA2aPeersResponse> listA2aPeers(
      $grpc.ServiceCall call, $0.ListA2aPeersRequest request);

  $async.Future<$0.A2aPeer> getA2aPeer_Pre($grpc.ServiceCall $call,
      $async.Future<$0.GetA2aPeerRequest> $request) async {
    return getA2aPeer($call, await $request);
  }

  $async.Future<$0.A2aPeer> getA2aPeer(
      $grpc.ServiceCall call, $0.GetA2aPeerRequest request);

  $async.Future<$0.A2aPeer> setA2aPeerEnabled_Pre($grpc.ServiceCall $call,
      $async.Future<$0.SetA2aPeerEnabledRequest> $request) async {
    return setA2aPeerEnabled($call, await $request);
  }

  $async.Future<$0.A2aPeer> setA2aPeerEnabled(
      $grpc.ServiceCall call, $0.SetA2aPeerEnabledRequest request);

  $async.Future<$0.A2aPeer> refreshA2aPeerCard_Pre($grpc.ServiceCall $call,
      $async.Future<$0.RefreshA2aPeerCardRequest> $request) async {
    return refreshA2aPeerCard($call, await $request);
  }

  $async.Future<$0.A2aPeer> refreshA2aPeerCard(
      $grpc.ServiceCall call, $0.RefreshA2aPeerCardRequest request);

  $async.Future<$0.A2aPeer> rotateA2aPeerCredential_Pre($grpc.ServiceCall $call,
      $async.Future<$0.RotateA2aPeerCredentialRequest> $request) async {
    return rotateA2aPeerCredential($call, await $request);
  }

  $async.Future<$0.A2aPeer> rotateA2aPeerCredential(
      $grpc.ServiceCall call, $0.RotateA2aPeerCredentialRequest request);

  $async.Future<$0.DeleteA2aPeerResponse> deleteA2aPeer_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.DeleteA2aPeerRequest> $request) async {
    return deleteA2aPeer($call, await $request);
  }

  $async.Future<$0.DeleteA2aPeerResponse> deleteA2aPeer(
      $grpc.ServiceCall call, $0.DeleteA2aPeerRequest request);

  $async.Future<$0.ListA2aToolsResponse> listA2aTools_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListA2aToolsRequest> $request) async {
    return listA2aTools($call, await $request);
  }

  $async.Future<$0.ListA2aToolsResponse> listA2aTools(
      $grpc.ServiceCall call, $0.ListA2aToolsRequest request);

  $async.Future<$0.CallA2aToolResponse> callA2aTool_Pre($grpc.ServiceCall $call,
      $async.Future<$0.CallA2aToolRequest> $request) async {
    return callA2aTool($call, await $request);
  }

  $async.Future<$0.CallA2aToolResponse> callA2aTool(
      $grpc.ServiceCall call, $0.CallA2aToolRequest request);
}
