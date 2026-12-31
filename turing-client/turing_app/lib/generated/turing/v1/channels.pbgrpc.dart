// This is a generated file - do not edit.
//
// Generated from turing/v1/channels.proto.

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

import 'channels.pb.dart' as $0;

export 'channels.pb.dart';

/// Split public/internal Channel Gateway service (CHN-001, CHN-002).
/// Public management RPCs are owner-only; internal ingest/delivery RPCs are
/// authorized strictly to the `channel-gateway` ServiceIdentity.
@$pb.GrpcServiceName('turing.v1.ChannelService')
class ChannelServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  ChannelServiceClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.ListChannelBindingsResponse> listChannelBindings(
    $0.ListChannelBindingsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listChannelBindings, request, options: options);
  }

  $grpc.ResponseFuture<$0.ChannelBinding> getChannelBinding(
    $0.GetChannelBindingRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getChannelBinding, request, options: options);
  }

  $grpc.ResponseFuture<$0.ChannelBinding> createChannelBinding(
    $0.CreateChannelBindingRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$createChannelBinding, request, options: options);
  }

  $grpc.ResponseFuture<$0.ChannelBinding> rotateChannelBindingTokens(
    $0.RotateChannelBindingTokensRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$rotateChannelBindingTokens, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.ChannelBinding> revokeChannelBinding(
    $0.RevokeChannelBindingRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$revokeChannelBinding, request, options: options);
  }

  $grpc.ResponseFuture<$0.DeleteChannelBindingResponse> deleteChannelBinding(
    $0.DeleteChannelBindingRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$deleteChannelBinding, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListChannelDeliveriesResponse> listChannelDeliveries(
    $0.ListChannelDeliveriesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listChannelDeliveries, request, options: options);
  }

  $grpc.ResponseFuture<$0.IngestChannelEventResponse> ingestChannelEvent(
    $0.IngestChannelEventRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$ingestChannelEvent, request, options: options);
  }

  $grpc.ResponseFuture<$0.PollOutboundDeliveriesResponse>
      pollOutboundDeliveries(
    $0.PollOutboundDeliveriesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$pollOutboundDeliveries, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.ReportDeliveryOutcomeResponse> reportDeliveryOutcome(
    $0.ReportDeliveryOutcomeRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$reportDeliveryOutcome, request, options: options);
  }

  // method descriptors

  static final _$listChannelBindings = $grpc.ClientMethod<
          $0.ListChannelBindingsRequest, $0.ListChannelBindingsResponse>(
      '/turing.v1.ChannelService/ListChannelBindings',
      ($0.ListChannelBindingsRequest value) => value.writeToBuffer(),
      $0.ListChannelBindingsResponse.fromBuffer);
  static final _$getChannelBinding =
      $grpc.ClientMethod<$0.GetChannelBindingRequest, $0.ChannelBinding>(
          '/turing.v1.ChannelService/GetChannelBinding',
          ($0.GetChannelBindingRequest value) => value.writeToBuffer(),
          $0.ChannelBinding.fromBuffer);
  static final _$createChannelBinding =
      $grpc.ClientMethod<$0.CreateChannelBindingRequest, $0.ChannelBinding>(
          '/turing.v1.ChannelService/CreateChannelBinding',
          ($0.CreateChannelBindingRequest value) => value.writeToBuffer(),
          $0.ChannelBinding.fromBuffer);
  static final _$rotateChannelBindingTokens = $grpc.ClientMethod<
          $0.RotateChannelBindingTokensRequest, $0.ChannelBinding>(
      '/turing.v1.ChannelService/RotateChannelBindingTokens',
      ($0.RotateChannelBindingTokensRequest value) => value.writeToBuffer(),
      $0.ChannelBinding.fromBuffer);
  static final _$revokeChannelBinding =
      $grpc.ClientMethod<$0.RevokeChannelBindingRequest, $0.ChannelBinding>(
          '/turing.v1.ChannelService/RevokeChannelBinding',
          ($0.RevokeChannelBindingRequest value) => value.writeToBuffer(),
          $0.ChannelBinding.fromBuffer);
  static final _$deleteChannelBinding = $grpc.ClientMethod<
          $0.DeleteChannelBindingRequest, $0.DeleteChannelBindingResponse>(
      '/turing.v1.ChannelService/DeleteChannelBinding',
      ($0.DeleteChannelBindingRequest value) => value.writeToBuffer(),
      $0.DeleteChannelBindingResponse.fromBuffer);
  static final _$listChannelDeliveries = $grpc.ClientMethod<
          $0.ListChannelDeliveriesRequest, $0.ListChannelDeliveriesResponse>(
      '/turing.v1.ChannelService/ListChannelDeliveries',
      ($0.ListChannelDeliveriesRequest value) => value.writeToBuffer(),
      $0.ListChannelDeliveriesResponse.fromBuffer);
  static final _$ingestChannelEvent = $grpc.ClientMethod<
          $0.IngestChannelEventRequest, $0.IngestChannelEventResponse>(
      '/turing.v1.ChannelService/IngestChannelEvent',
      ($0.IngestChannelEventRequest value) => value.writeToBuffer(),
      $0.IngestChannelEventResponse.fromBuffer);
  static final _$pollOutboundDeliveries = $grpc.ClientMethod<
          $0.PollOutboundDeliveriesRequest, $0.PollOutboundDeliveriesResponse>(
      '/turing.v1.ChannelService/PollOutboundDeliveries',
      ($0.PollOutboundDeliveriesRequest value) => value.writeToBuffer(),
      $0.PollOutboundDeliveriesResponse.fromBuffer);
  static final _$reportDeliveryOutcome = $grpc.ClientMethod<
          $0.ReportDeliveryOutcomeRequest, $0.ReportDeliveryOutcomeResponse>(
      '/turing.v1.ChannelService/ReportDeliveryOutcome',
      ($0.ReportDeliveryOutcomeRequest value) => value.writeToBuffer(),
      $0.ReportDeliveryOutcomeResponse.fromBuffer);
}

@$pb.GrpcServiceName('turing.v1.ChannelService')
abstract class ChannelServiceBase extends $grpc.Service {
  $core.String get $name => 'turing.v1.ChannelService';

  ChannelServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.ListChannelBindingsRequest,
            $0.ListChannelBindingsResponse>(
        'ListChannelBindings',
        listChannelBindings_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListChannelBindingsRequest.fromBuffer(value),
        ($0.ListChannelBindingsResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.GetChannelBindingRequest, $0.ChannelBinding>(
            'GetChannelBinding',
            getChannelBinding_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.GetChannelBindingRequest.fromBuffer(value),
            ($0.ChannelBinding value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.CreateChannelBindingRequest, $0.ChannelBinding>(
            'CreateChannelBinding',
            createChannelBinding_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.CreateChannelBindingRequest.fromBuffer(value),
            ($0.ChannelBinding value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RotateChannelBindingTokensRequest,
            $0.ChannelBinding>(
        'RotateChannelBindingTokens',
        rotateChannelBindingTokens_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RotateChannelBindingTokensRequest.fromBuffer(value),
        ($0.ChannelBinding value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.RevokeChannelBindingRequest, $0.ChannelBinding>(
            'RevokeChannelBinding',
            revokeChannelBinding_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.RevokeChannelBindingRequest.fromBuffer(value),
            ($0.ChannelBinding value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DeleteChannelBindingRequest,
            $0.DeleteChannelBindingResponse>(
        'DeleteChannelBinding',
        deleteChannelBinding_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.DeleteChannelBindingRequest.fromBuffer(value),
        ($0.DeleteChannelBindingResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListChannelDeliveriesRequest,
            $0.ListChannelDeliveriesResponse>(
        'ListChannelDeliveries',
        listChannelDeliveries_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListChannelDeliveriesRequest.fromBuffer(value),
        ($0.ListChannelDeliveriesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.IngestChannelEventRequest,
            $0.IngestChannelEventResponse>(
        'IngestChannelEvent',
        ingestChannelEvent_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.IngestChannelEventRequest.fromBuffer(value),
        ($0.IngestChannelEventResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.PollOutboundDeliveriesRequest,
            $0.PollOutboundDeliveriesResponse>(
        'PollOutboundDeliveries',
        pollOutboundDeliveries_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.PollOutboundDeliveriesRequest.fromBuffer(value),
        ($0.PollOutboundDeliveriesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ReportDeliveryOutcomeRequest,
            $0.ReportDeliveryOutcomeResponse>(
        'ReportDeliveryOutcome',
        reportDeliveryOutcome_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ReportDeliveryOutcomeRequest.fromBuffer(value),
        ($0.ReportDeliveryOutcomeResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.ListChannelBindingsResponse> listChannelBindings_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListChannelBindingsRequest> $request) async {
    return listChannelBindings($call, await $request);
  }

  $async.Future<$0.ListChannelBindingsResponse> listChannelBindings(
      $grpc.ServiceCall call, $0.ListChannelBindingsRequest request);

  $async.Future<$0.ChannelBinding> getChannelBinding_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetChannelBindingRequest> $request) async {
    return getChannelBinding($call, await $request);
  }

  $async.Future<$0.ChannelBinding> getChannelBinding(
      $grpc.ServiceCall call, $0.GetChannelBindingRequest request);

  $async.Future<$0.ChannelBinding> createChannelBinding_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.CreateChannelBindingRequest> $request) async {
    return createChannelBinding($call, await $request);
  }

  $async.Future<$0.ChannelBinding> createChannelBinding(
      $grpc.ServiceCall call, $0.CreateChannelBindingRequest request);

  $async.Future<$0.ChannelBinding> rotateChannelBindingTokens_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RotateChannelBindingTokensRequest> $request) async {
    return rotateChannelBindingTokens($call, await $request);
  }

  $async.Future<$0.ChannelBinding> rotateChannelBindingTokens(
      $grpc.ServiceCall call, $0.RotateChannelBindingTokensRequest request);

  $async.Future<$0.ChannelBinding> revokeChannelBinding_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RevokeChannelBindingRequest> $request) async {
    return revokeChannelBinding($call, await $request);
  }

  $async.Future<$0.ChannelBinding> revokeChannelBinding(
      $grpc.ServiceCall call, $0.RevokeChannelBindingRequest request);

  $async.Future<$0.DeleteChannelBindingResponse> deleteChannelBinding_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.DeleteChannelBindingRequest> $request) async {
    return deleteChannelBinding($call, await $request);
  }

  $async.Future<$0.DeleteChannelBindingResponse> deleteChannelBinding(
      $grpc.ServiceCall call, $0.DeleteChannelBindingRequest request);

  $async.Future<$0.ListChannelDeliveriesResponse> listChannelDeliveries_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListChannelDeliveriesRequest> $request) async {
    return listChannelDeliveries($call, await $request);
  }

  $async.Future<$0.ListChannelDeliveriesResponse> listChannelDeliveries(
      $grpc.ServiceCall call, $0.ListChannelDeliveriesRequest request);

  $async.Future<$0.IngestChannelEventResponse> ingestChannelEvent_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.IngestChannelEventRequest> $request) async {
    return ingestChannelEvent($call, await $request);
  }

  $async.Future<$0.IngestChannelEventResponse> ingestChannelEvent(
      $grpc.ServiceCall call, $0.IngestChannelEventRequest request);

  $async.Future<$0.PollOutboundDeliveriesResponse> pollOutboundDeliveries_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.PollOutboundDeliveriesRequest> $request) async {
    return pollOutboundDeliveries($call, await $request);
  }

  $async.Future<$0.PollOutboundDeliveriesResponse> pollOutboundDeliveries(
      $grpc.ServiceCall call, $0.PollOutboundDeliveriesRequest request);

  $async.Future<$0.ReportDeliveryOutcomeResponse> reportDeliveryOutcome_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ReportDeliveryOutcomeRequest> $request) async {
    return reportDeliveryOutcome($call, await $request);
  }

  $async.Future<$0.ReportDeliveryOutcomeResponse> reportDeliveryOutcome(
      $grpc.ServiceCall call, $0.ReportDeliveryOutcomeRequest request);
}
