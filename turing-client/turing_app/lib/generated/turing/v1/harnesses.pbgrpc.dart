// This is a generated file - do not edit.
//
// Generated from turing/v1/harnesses.proto.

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

import 'harnesses.pb.dart' as $0;

export 'harnesses.pb.dart';

@$pb.GrpcServiceName('turing.v1.AgentHarnessService')
class AgentHarnessServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  AgentHarnessServiceClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.AgentHarness> createAgentHarness(
    $0.CreateAgentHarnessRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$createAgentHarness, request, options: options);
  }

  $grpc.ResponseFuture<$0.AgentHarness> updateAgentHarness(
    $0.UpdateAgentHarnessRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$updateAgentHarness, request, options: options);
  }

  $grpc.ResponseFuture<$0.DeleteAgentHarnessResponse> deleteAgentHarness(
    $0.DeleteAgentHarnessRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$deleteAgentHarness, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListAgentHarnessesResponse> listAgentHarnesses(
    $0.ListAgentHarnessesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listAgentHarnesses, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListAvailableHarnessProfilesResponse>
      listAvailableHarnessProfiles(
    $0.ListAvailableHarnessProfilesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listAvailableHarnessProfiles, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.SessionAgentHarnessResponse> getSessionAgentHarness(
    $0.GetSessionAgentHarnessRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getSessionAgentHarness, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.SessionAgentHarnessResponse> setSessionAgentHarness(
    $0.SetSessionAgentHarnessRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setSessionAgentHarness, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.SessionAgentHarnessResponse> clearSessionAgentHarness(
    $0.ClearSessionAgentHarnessRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$clearSessionAgentHarness, request,
        options: options);
  }

  // method descriptors

  static final _$createAgentHarness =
      $grpc.ClientMethod<$0.CreateAgentHarnessRequest, $0.AgentHarness>(
          '/turing.v1.AgentHarnessService/CreateAgentHarness',
          ($0.CreateAgentHarnessRequest value) => value.writeToBuffer(),
          $0.AgentHarness.fromBuffer);
  static final _$updateAgentHarness =
      $grpc.ClientMethod<$0.UpdateAgentHarnessRequest, $0.AgentHarness>(
          '/turing.v1.AgentHarnessService/UpdateAgentHarness',
          ($0.UpdateAgentHarnessRequest value) => value.writeToBuffer(),
          $0.AgentHarness.fromBuffer);
  static final _$deleteAgentHarness = $grpc.ClientMethod<
          $0.DeleteAgentHarnessRequest, $0.DeleteAgentHarnessResponse>(
      '/turing.v1.AgentHarnessService/DeleteAgentHarness',
      ($0.DeleteAgentHarnessRequest value) => value.writeToBuffer(),
      $0.DeleteAgentHarnessResponse.fromBuffer);
  static final _$listAgentHarnesses = $grpc.ClientMethod<
          $0.ListAgentHarnessesRequest, $0.ListAgentHarnessesResponse>(
      '/turing.v1.AgentHarnessService/ListAgentHarnesses',
      ($0.ListAgentHarnessesRequest value) => value.writeToBuffer(),
      $0.ListAgentHarnessesResponse.fromBuffer);
  static final _$listAvailableHarnessProfiles = $grpc.ClientMethod<
          $0.ListAvailableHarnessProfilesRequest,
          $0.ListAvailableHarnessProfilesResponse>(
      '/turing.v1.AgentHarnessService/ListAvailableHarnessProfiles',
      ($0.ListAvailableHarnessProfilesRequest value) => value.writeToBuffer(),
      $0.ListAvailableHarnessProfilesResponse.fromBuffer);
  static final _$getSessionAgentHarness = $grpc.ClientMethod<
          $0.GetSessionAgentHarnessRequest, $0.SessionAgentHarnessResponse>(
      '/turing.v1.AgentHarnessService/GetSessionAgentHarness',
      ($0.GetSessionAgentHarnessRequest value) => value.writeToBuffer(),
      $0.SessionAgentHarnessResponse.fromBuffer);
  static final _$setSessionAgentHarness = $grpc.ClientMethod<
          $0.SetSessionAgentHarnessRequest, $0.SessionAgentHarnessResponse>(
      '/turing.v1.AgentHarnessService/SetSessionAgentHarness',
      ($0.SetSessionAgentHarnessRequest value) => value.writeToBuffer(),
      $0.SessionAgentHarnessResponse.fromBuffer);
  static final _$clearSessionAgentHarness = $grpc.ClientMethod<
          $0.ClearSessionAgentHarnessRequest, $0.SessionAgentHarnessResponse>(
      '/turing.v1.AgentHarnessService/ClearSessionAgentHarness',
      ($0.ClearSessionAgentHarnessRequest value) => value.writeToBuffer(),
      $0.SessionAgentHarnessResponse.fromBuffer);
}

@$pb.GrpcServiceName('turing.v1.AgentHarnessService')
abstract class AgentHarnessServiceBase extends $grpc.Service {
  $core.String get $name => 'turing.v1.AgentHarnessService';

  AgentHarnessServiceBase() {
    $addMethod(
        $grpc.ServiceMethod<$0.CreateAgentHarnessRequest, $0.AgentHarness>(
            'CreateAgentHarness',
            createAgentHarness_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.CreateAgentHarnessRequest.fromBuffer(value),
            ($0.AgentHarness value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.UpdateAgentHarnessRequest, $0.AgentHarness>(
            'UpdateAgentHarness',
            updateAgentHarness_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.UpdateAgentHarnessRequest.fromBuffer(value),
            ($0.AgentHarness value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DeleteAgentHarnessRequest,
            $0.DeleteAgentHarnessResponse>(
        'DeleteAgentHarness',
        deleteAgentHarness_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.DeleteAgentHarnessRequest.fromBuffer(value),
        ($0.DeleteAgentHarnessResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListAgentHarnessesRequest,
            $0.ListAgentHarnessesResponse>(
        'ListAgentHarnesses',
        listAgentHarnesses_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListAgentHarnessesRequest.fromBuffer(value),
        ($0.ListAgentHarnessesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListAvailableHarnessProfilesRequest,
            $0.ListAvailableHarnessProfilesResponse>(
        'ListAvailableHarnessProfiles',
        listAvailableHarnessProfiles_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListAvailableHarnessProfilesRequest.fromBuffer(value),
        ($0.ListAvailableHarnessProfilesResponse value) =>
            value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.GetSessionAgentHarnessRequest,
            $0.SessionAgentHarnessResponse>(
        'GetSessionAgentHarness',
        getSessionAgentHarness_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.GetSessionAgentHarnessRequest.fromBuffer(value),
        ($0.SessionAgentHarnessResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SetSessionAgentHarnessRequest,
            $0.SessionAgentHarnessResponse>(
        'SetSessionAgentHarness',
        setSessionAgentHarness_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SetSessionAgentHarnessRequest.fromBuffer(value),
        ($0.SessionAgentHarnessResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ClearSessionAgentHarnessRequest,
            $0.SessionAgentHarnessResponse>(
        'ClearSessionAgentHarness',
        clearSessionAgentHarness_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ClearSessionAgentHarnessRequest.fromBuffer(value),
        ($0.SessionAgentHarnessResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.AgentHarness> createAgentHarness_Pre($grpc.ServiceCall $call,
      $async.Future<$0.CreateAgentHarnessRequest> $request) async {
    return createAgentHarness($call, await $request);
  }

  $async.Future<$0.AgentHarness> createAgentHarness(
      $grpc.ServiceCall call, $0.CreateAgentHarnessRequest request);

  $async.Future<$0.AgentHarness> updateAgentHarness_Pre($grpc.ServiceCall $call,
      $async.Future<$0.UpdateAgentHarnessRequest> $request) async {
    return updateAgentHarness($call, await $request);
  }

  $async.Future<$0.AgentHarness> updateAgentHarness(
      $grpc.ServiceCall call, $0.UpdateAgentHarnessRequest request);

  $async.Future<$0.DeleteAgentHarnessResponse> deleteAgentHarness_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.DeleteAgentHarnessRequest> $request) async {
    return deleteAgentHarness($call, await $request);
  }

  $async.Future<$0.DeleteAgentHarnessResponse> deleteAgentHarness(
      $grpc.ServiceCall call, $0.DeleteAgentHarnessRequest request);

  $async.Future<$0.ListAgentHarnessesResponse> listAgentHarnesses_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListAgentHarnessesRequest> $request) async {
    return listAgentHarnesses($call, await $request);
  }

  $async.Future<$0.ListAgentHarnessesResponse> listAgentHarnesses(
      $grpc.ServiceCall call, $0.ListAgentHarnessesRequest request);

  $async.Future<$0.ListAvailableHarnessProfilesResponse>
      listAvailableHarnessProfiles_Pre(
          $grpc.ServiceCall $call,
          $async.Future<$0.ListAvailableHarnessProfilesRequest>
              $request) async {
    return listAvailableHarnessProfiles($call, await $request);
  }

  $async.Future<$0.ListAvailableHarnessProfilesResponse>
      listAvailableHarnessProfiles($grpc.ServiceCall call,
          $0.ListAvailableHarnessProfilesRequest request);

  $async.Future<$0.SessionAgentHarnessResponse> getSessionAgentHarness_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetSessionAgentHarnessRequest> $request) async {
    return getSessionAgentHarness($call, await $request);
  }

  $async.Future<$0.SessionAgentHarnessResponse> getSessionAgentHarness(
      $grpc.ServiceCall call, $0.GetSessionAgentHarnessRequest request);

  $async.Future<$0.SessionAgentHarnessResponse> setSessionAgentHarness_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.SetSessionAgentHarnessRequest> $request) async {
    return setSessionAgentHarness($call, await $request);
  }

  $async.Future<$0.SessionAgentHarnessResponse> setSessionAgentHarness(
      $grpc.ServiceCall call, $0.SetSessionAgentHarnessRequest request);

  $async.Future<$0.SessionAgentHarnessResponse> clearSessionAgentHarness_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ClearSessionAgentHarnessRequest> $request) async {
    return clearSessionAgentHarness($call, await $request);
  }

  $async.Future<$0.SessionAgentHarnessResponse> clearSessionAgentHarness(
      $grpc.ServiceCall call, $0.ClearSessionAgentHarnessRequest request);
}
