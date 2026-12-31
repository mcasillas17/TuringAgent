// This is a generated file - do not edit.
//
// Generated from turing/v1/settings.proto.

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

import 'settings.pb.dart' as $0;

export 'settings.pb.dart';

/// Public-only orchestrator settings management (OPS-002 / F22).
/// Never registered on the internal server so no worker or tool server can read
/// or change server settings.
@$pb.GrpcServiceName('turing.v1.SettingsService')
class SettingsServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  SettingsServiceClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.ServerSettingsSnapshot> getServerSettings(
    $0.GetServerSettingsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getServerSettings, request, options: options);
  }

  $grpc.ResponseFuture<$0.UpdateServerSettingsGroupResponse>
      updateServerSettingsGroup(
    $0.UpdateServerSettingsGroupRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$updateServerSettingsGroup, request,
        options: options);
  }

  // method descriptors

  static final _$getServerSettings = $grpc.ClientMethod<
          $0.GetServerSettingsRequest, $0.ServerSettingsSnapshot>(
      '/turing.v1.SettingsService/GetServerSettings',
      ($0.GetServerSettingsRequest value) => value.writeToBuffer(),
      $0.ServerSettingsSnapshot.fromBuffer);
  static final _$updateServerSettingsGroup = $grpc.ClientMethod<
          $0.UpdateServerSettingsGroupRequest,
          $0.UpdateServerSettingsGroupResponse>(
      '/turing.v1.SettingsService/UpdateServerSettingsGroup',
      ($0.UpdateServerSettingsGroupRequest value) => value.writeToBuffer(),
      $0.UpdateServerSettingsGroupResponse.fromBuffer);
}

@$pb.GrpcServiceName('turing.v1.SettingsService')
abstract class SettingsServiceBase extends $grpc.Service {
  $core.String get $name => 'turing.v1.SettingsService';

  SettingsServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.GetServerSettingsRequest,
            $0.ServerSettingsSnapshot>(
        'GetServerSettings',
        getServerSettings_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.GetServerSettingsRequest.fromBuffer(value),
        ($0.ServerSettingsSnapshot value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.UpdateServerSettingsGroupRequest,
            $0.UpdateServerSettingsGroupResponse>(
        'UpdateServerSettingsGroup',
        updateServerSettingsGroup_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.UpdateServerSettingsGroupRequest.fromBuffer(value),
        ($0.UpdateServerSettingsGroupResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.ServerSettingsSnapshot> getServerSettings_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetServerSettingsRequest> $request) async {
    return getServerSettings($call, await $request);
  }

  $async.Future<$0.ServerSettingsSnapshot> getServerSettings(
      $grpc.ServiceCall call, $0.GetServerSettingsRequest request);

  $async.Future<$0.UpdateServerSettingsGroupResponse>
      updateServerSettingsGroup_Pre($grpc.ServiceCall $call,
          $async.Future<$0.UpdateServerSettingsGroupRequest> $request) async {
    return updateServerSettingsGroup($call, await $request);
  }

  $async.Future<$0.UpdateServerSettingsGroupResponse> updateServerSettingsGroup(
      $grpc.ServiceCall call, $0.UpdateServerSettingsGroupRequest request);
}
