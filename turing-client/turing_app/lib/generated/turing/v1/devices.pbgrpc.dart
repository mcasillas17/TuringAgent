// This is a generated file - do not edit.
//
// Generated from turing/v1/devices.proto.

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

import 'devices.pb.dart' as $0;

export 'devices.pb.dart';

/// Public-only per-device identity, pairing, credential rotation, and
/// revocation service. Never registered on the internal server.
@$pb.GrpcServiceName('turing.v1.DeviceService')
class DeviceServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  DeviceServiceClient(super.channel, {super.options, super.interceptors});

  /// Creates a short-lived, single-use pairing challenge. Requires loopback
  /// client auth or a paired device holding DEVICE_SCOPE_DEVICES_MANAGE.
  $grpc.ResponseFuture<$0.CreatePairingChallengeResponse>
      createPairingChallenge(
    $0.CreatePairingChallengeRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$createPairingChallenge, request,
        options: options);
  }

  /// Completes pairing by proving possession of the one-time pairing_code and
  /// the Ed25519 private key matching public_key.
  $grpc.ResponseFuture<$0.CompletePairingResponse> completePairing(
    $0.CompletePairingRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$completePairing, request, options: options);
  }

  /// Issues a short-lived, single-use nonce for an active device to rotate or
  /// refresh its credential.
  $grpc.ResponseFuture<$0.RequestTokenRefreshChallengeResponse>
      requestTokenRefreshChallenge(
    $0.RequestTokenRefreshChallengeRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$requestTokenRefreshChallenge, request,
        options: options);
  }

  /// Mints a fresh short-lived device credential after verifying the Ed25519
  /// signature over the refresh challenge.
  $grpc.ResponseFuture<$0.RefreshDeviceTokenResponse> refreshDeviceToken(
    $0.RefreshDeviceTokenRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$refreshDeviceToken, request, options: options);
  }

  /// Lists paired devices with status and last-seen metadata.
  $grpc.ResponseFuture<$0.ListDevicesResponse> listDevices(
    $0.ListDevicesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listDevices, request, options: options);
  }

  /// Immediately revokes a device and every active token issued to it.
  $grpc.ResponseFuture<$0.RevokeDeviceResponse> revokeDevice(
    $0.RevokeDeviceRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$revokeDevice, request, options: options);
  }

  // method descriptors

  static final _$createPairingChallenge = $grpc.ClientMethod<
          $0.CreatePairingChallengeRequest, $0.CreatePairingChallengeResponse>(
      '/turing.v1.DeviceService/CreatePairingChallenge',
      ($0.CreatePairingChallengeRequest value) => value.writeToBuffer(),
      $0.CreatePairingChallengeResponse.fromBuffer);
  static final _$completePairing =
      $grpc.ClientMethod<$0.CompletePairingRequest, $0.CompletePairingResponse>(
          '/turing.v1.DeviceService/CompletePairing',
          ($0.CompletePairingRequest value) => value.writeToBuffer(),
          $0.CompletePairingResponse.fromBuffer);
  static final _$requestTokenRefreshChallenge = $grpc.ClientMethod<
          $0.RequestTokenRefreshChallengeRequest,
          $0.RequestTokenRefreshChallengeResponse>(
      '/turing.v1.DeviceService/RequestTokenRefreshChallenge',
      ($0.RequestTokenRefreshChallengeRequest value) => value.writeToBuffer(),
      $0.RequestTokenRefreshChallengeResponse.fromBuffer);
  static final _$refreshDeviceToken = $grpc.ClientMethod<
          $0.RefreshDeviceTokenRequest, $0.RefreshDeviceTokenResponse>(
      '/turing.v1.DeviceService/RefreshDeviceToken',
      ($0.RefreshDeviceTokenRequest value) => value.writeToBuffer(),
      $0.RefreshDeviceTokenResponse.fromBuffer);
  static final _$listDevices =
      $grpc.ClientMethod<$0.ListDevicesRequest, $0.ListDevicesResponse>(
          '/turing.v1.DeviceService/ListDevices',
          ($0.ListDevicesRequest value) => value.writeToBuffer(),
          $0.ListDevicesResponse.fromBuffer);
  static final _$revokeDevice =
      $grpc.ClientMethod<$0.RevokeDeviceRequest, $0.RevokeDeviceResponse>(
          '/turing.v1.DeviceService/RevokeDevice',
          ($0.RevokeDeviceRequest value) => value.writeToBuffer(),
          $0.RevokeDeviceResponse.fromBuffer);
}

@$pb.GrpcServiceName('turing.v1.DeviceService')
abstract class DeviceServiceBase extends $grpc.Service {
  $core.String get $name => 'turing.v1.DeviceService';

  DeviceServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.CreatePairingChallengeRequest,
            $0.CreatePairingChallengeResponse>(
        'CreatePairingChallenge',
        createPairingChallenge_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.CreatePairingChallengeRequest.fromBuffer(value),
        ($0.CreatePairingChallengeResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.CompletePairingRequest,
            $0.CompletePairingResponse>(
        'CompletePairing',
        completePairing_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.CompletePairingRequest.fromBuffer(value),
        ($0.CompletePairingResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RequestTokenRefreshChallengeRequest,
            $0.RequestTokenRefreshChallengeResponse>(
        'RequestTokenRefreshChallenge',
        requestTokenRefreshChallenge_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RequestTokenRefreshChallengeRequest.fromBuffer(value),
        ($0.RequestTokenRefreshChallengeResponse value) =>
            value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RefreshDeviceTokenRequest,
            $0.RefreshDeviceTokenResponse>(
        'RefreshDeviceToken',
        refreshDeviceToken_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RefreshDeviceTokenRequest.fromBuffer(value),
        ($0.RefreshDeviceTokenResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.ListDevicesRequest, $0.ListDevicesResponse>(
            'ListDevices',
            listDevices_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.ListDevicesRequest.fromBuffer(value),
            ($0.ListDevicesResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.RevokeDeviceRequest, $0.RevokeDeviceResponse>(
            'RevokeDevice',
            revokeDevice_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.RevokeDeviceRequest.fromBuffer(value),
            ($0.RevokeDeviceResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.CreatePairingChallengeResponse> createPairingChallenge_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.CreatePairingChallengeRequest> $request) async {
    return createPairingChallenge($call, await $request);
  }

  $async.Future<$0.CreatePairingChallengeResponse> createPairingChallenge(
      $grpc.ServiceCall call, $0.CreatePairingChallengeRequest request);

  $async.Future<$0.CompletePairingResponse> completePairing_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.CompletePairingRequest> $request) async {
    return completePairing($call, await $request);
  }

  $async.Future<$0.CompletePairingResponse> completePairing(
      $grpc.ServiceCall call, $0.CompletePairingRequest request);

  $async.Future<$0.RequestTokenRefreshChallengeResponse>
      requestTokenRefreshChallenge_Pre(
          $grpc.ServiceCall $call,
          $async.Future<$0.RequestTokenRefreshChallengeRequest>
              $request) async {
    return requestTokenRefreshChallenge($call, await $request);
  }

  $async.Future<$0.RequestTokenRefreshChallengeResponse>
      requestTokenRefreshChallenge($grpc.ServiceCall call,
          $0.RequestTokenRefreshChallengeRequest request);

  $async.Future<$0.RefreshDeviceTokenResponse> refreshDeviceToken_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RefreshDeviceTokenRequest> $request) async {
    return refreshDeviceToken($call, await $request);
  }

  $async.Future<$0.RefreshDeviceTokenResponse> refreshDeviceToken(
      $grpc.ServiceCall call, $0.RefreshDeviceTokenRequest request);

  $async.Future<$0.ListDevicesResponse> listDevices_Pre($grpc.ServiceCall $call,
      $async.Future<$0.ListDevicesRequest> $request) async {
    return listDevices($call, await $request);
  }

  $async.Future<$0.ListDevicesResponse> listDevices(
      $grpc.ServiceCall call, $0.ListDevicesRequest request);

  $async.Future<$0.RevokeDeviceResponse> revokeDevice_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RevokeDeviceRequest> $request) async {
    return revokeDevice($call, await $request);
  }

  $async.Future<$0.RevokeDeviceResponse> revokeDevice(
      $grpc.ServiceCall call, $0.RevokeDeviceRequest request);
}
