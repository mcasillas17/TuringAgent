// This is a generated file - do not edit.
//
// Generated from turing/v1/watches.proto.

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

import 'watches.pb.dart' as $0;

export 'watches.pb.dart';

/// Observe-first proactive GitHub watches and proposal actions (PRO-001).
/// Public only: no runtime or internal identity can read or mutate watches.
@$pb.GrpcServiceName('turing.v1.WatchService')
class WatchServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  WatchServiceClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.Watch> createWatch(
    $0.CreateWatchRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$createWatch, request, options: options);
  }

  $grpc.ResponseFuture<$0.Watch> updateWatch(
    $0.UpdateWatchRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$updateWatch, request, options: options);
  }

  $grpc.ResponseFuture<$0.Watch> getWatch(
    $0.GetWatchRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getWatch, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListWatchesResponse> listWatches(
    $0.ListWatchesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listWatches, request, options: options);
  }

  $grpc.ResponseFuture<$0.Watch> setWatchEnabled(
    $0.SetWatchEnabledRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setWatchEnabled, request, options: options);
  }

  $grpc.ResponseFuture<$0.Watch> setWatchMode(
    $0.SetWatchModeRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setWatchMode, request, options: options);
  }

  $grpc.ResponseFuture<$0.Watch> resumeWatch(
    $0.ResumeWatchRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$resumeWatch, request, options: options);
  }

  $grpc.ResponseFuture<$0.DeleteWatchResponse> deleteWatch(
    $0.DeleteWatchRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$deleteWatch, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListWatchProposalsResponse> listWatchProposals(
    $0.ListWatchProposalsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listWatchProposals, request, options: options);
  }

  $grpc.ResponseFuture<$0.WatchProposal> getWatchProposal(
    $0.GetWatchProposalRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getWatchProposal, request, options: options);
  }

  $grpc.ResponseFuture<$0.AcceptWatchProposalResponse> acceptWatchProposal(
    $0.AcceptWatchProposalRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$acceptWatchProposal, request, options: options);
  }

  $grpc.ResponseFuture<$0.DismissWatchProposalResponse> dismissWatchProposal(
    $0.DismissWatchProposalRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$dismissWatchProposal, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListWatchThreadsResponse> listWatchThreads(
    $0.ListWatchThreadsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listWatchThreads, request, options: options);
  }

  $grpc.ResponseFuture<$0.WatchThread> rewatchThread(
    $0.RewatchThreadRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$rewatchThread, request, options: options);
  }

  $grpc.ResponseFuture<$0.DetachWatchThreadSessionResponse>
      detachWatchThreadSession(
    $0.DetachWatchThreadSessionRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$detachWatchThreadSession, request,
        options: options);
  }

  // method descriptors

  static final _$createWatch =
      $grpc.ClientMethod<$0.CreateWatchRequest, $0.Watch>(
          '/turing.v1.WatchService/CreateWatch',
          ($0.CreateWatchRequest value) => value.writeToBuffer(),
          $0.Watch.fromBuffer);
  static final _$updateWatch =
      $grpc.ClientMethod<$0.UpdateWatchRequest, $0.Watch>(
          '/turing.v1.WatchService/UpdateWatch',
          ($0.UpdateWatchRequest value) => value.writeToBuffer(),
          $0.Watch.fromBuffer);
  static final _$getWatch = $grpc.ClientMethod<$0.GetWatchRequest, $0.Watch>(
      '/turing.v1.WatchService/GetWatch',
      ($0.GetWatchRequest value) => value.writeToBuffer(),
      $0.Watch.fromBuffer);
  static final _$listWatches =
      $grpc.ClientMethod<$0.ListWatchesRequest, $0.ListWatchesResponse>(
          '/turing.v1.WatchService/ListWatches',
          ($0.ListWatchesRequest value) => value.writeToBuffer(),
          $0.ListWatchesResponse.fromBuffer);
  static final _$setWatchEnabled =
      $grpc.ClientMethod<$0.SetWatchEnabledRequest, $0.Watch>(
          '/turing.v1.WatchService/SetWatchEnabled',
          ($0.SetWatchEnabledRequest value) => value.writeToBuffer(),
          $0.Watch.fromBuffer);
  static final _$setWatchMode =
      $grpc.ClientMethod<$0.SetWatchModeRequest, $0.Watch>(
          '/turing.v1.WatchService/SetWatchMode',
          ($0.SetWatchModeRequest value) => value.writeToBuffer(),
          $0.Watch.fromBuffer);
  static final _$resumeWatch =
      $grpc.ClientMethod<$0.ResumeWatchRequest, $0.Watch>(
          '/turing.v1.WatchService/ResumeWatch',
          ($0.ResumeWatchRequest value) => value.writeToBuffer(),
          $0.Watch.fromBuffer);
  static final _$deleteWatch =
      $grpc.ClientMethod<$0.DeleteWatchRequest, $0.DeleteWatchResponse>(
          '/turing.v1.WatchService/DeleteWatch',
          ($0.DeleteWatchRequest value) => value.writeToBuffer(),
          $0.DeleteWatchResponse.fromBuffer);
  static final _$listWatchProposals = $grpc.ClientMethod<
          $0.ListWatchProposalsRequest, $0.ListWatchProposalsResponse>(
      '/turing.v1.WatchService/ListWatchProposals',
      ($0.ListWatchProposalsRequest value) => value.writeToBuffer(),
      $0.ListWatchProposalsResponse.fromBuffer);
  static final _$getWatchProposal =
      $grpc.ClientMethod<$0.GetWatchProposalRequest, $0.WatchProposal>(
          '/turing.v1.WatchService/GetWatchProposal',
          ($0.GetWatchProposalRequest value) => value.writeToBuffer(),
          $0.WatchProposal.fromBuffer);
  static final _$acceptWatchProposal = $grpc.ClientMethod<
          $0.AcceptWatchProposalRequest, $0.AcceptWatchProposalResponse>(
      '/turing.v1.WatchService/AcceptWatchProposal',
      ($0.AcceptWatchProposalRequest value) => value.writeToBuffer(),
      $0.AcceptWatchProposalResponse.fromBuffer);
  static final _$dismissWatchProposal = $grpc.ClientMethod<
          $0.DismissWatchProposalRequest, $0.DismissWatchProposalResponse>(
      '/turing.v1.WatchService/DismissWatchProposal',
      ($0.DismissWatchProposalRequest value) => value.writeToBuffer(),
      $0.DismissWatchProposalResponse.fromBuffer);
  static final _$listWatchThreads = $grpc.ClientMethod<
          $0.ListWatchThreadsRequest, $0.ListWatchThreadsResponse>(
      '/turing.v1.WatchService/ListWatchThreads',
      ($0.ListWatchThreadsRequest value) => value.writeToBuffer(),
      $0.ListWatchThreadsResponse.fromBuffer);
  static final _$rewatchThread =
      $grpc.ClientMethod<$0.RewatchThreadRequest, $0.WatchThread>(
          '/turing.v1.WatchService/RewatchThread',
          ($0.RewatchThreadRequest value) => value.writeToBuffer(),
          $0.WatchThread.fromBuffer);
  static final _$detachWatchThreadSession = $grpc.ClientMethod<
          $0.DetachWatchThreadSessionRequest,
          $0.DetachWatchThreadSessionResponse>(
      '/turing.v1.WatchService/DetachWatchThreadSession',
      ($0.DetachWatchThreadSessionRequest value) => value.writeToBuffer(),
      $0.DetachWatchThreadSessionResponse.fromBuffer);
}

@$pb.GrpcServiceName('turing.v1.WatchService')
abstract class WatchServiceBase extends $grpc.Service {
  $core.String get $name => 'turing.v1.WatchService';

  WatchServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.CreateWatchRequest, $0.Watch>(
        'CreateWatch',
        createWatch_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.CreateWatchRequest.fromBuffer(value),
        ($0.Watch value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.UpdateWatchRequest, $0.Watch>(
        'UpdateWatch',
        updateWatch_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.UpdateWatchRequest.fromBuffer(value),
        ($0.Watch value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.GetWatchRequest, $0.Watch>(
        'GetWatch',
        getWatch_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.GetWatchRequest.fromBuffer(value),
        ($0.Watch value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.ListWatchesRequest, $0.ListWatchesResponse>(
            'ListWatches',
            listWatches_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.ListWatchesRequest.fromBuffer(value),
            ($0.ListWatchesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SetWatchEnabledRequest, $0.Watch>(
        'SetWatchEnabled',
        setWatchEnabled_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SetWatchEnabledRequest.fromBuffer(value),
        ($0.Watch value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SetWatchModeRequest, $0.Watch>(
        'SetWatchMode',
        setWatchMode_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SetWatchModeRequest.fromBuffer(value),
        ($0.Watch value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ResumeWatchRequest, $0.Watch>(
        'ResumeWatch',
        resumeWatch_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ResumeWatchRequest.fromBuffer(value),
        ($0.Watch value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.DeleteWatchRequest, $0.DeleteWatchResponse>(
            'DeleteWatch',
            deleteWatch_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.DeleteWatchRequest.fromBuffer(value),
            ($0.DeleteWatchResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListWatchProposalsRequest,
            $0.ListWatchProposalsResponse>(
        'ListWatchProposals',
        listWatchProposals_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListWatchProposalsRequest.fromBuffer(value),
        ($0.ListWatchProposalsResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.GetWatchProposalRequest, $0.WatchProposal>(
            'GetWatchProposal',
            getWatchProposal_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.GetWatchProposalRequest.fromBuffer(value),
            ($0.WatchProposal value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.AcceptWatchProposalRequest,
            $0.AcceptWatchProposalResponse>(
        'AcceptWatchProposal',
        acceptWatchProposal_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.AcceptWatchProposalRequest.fromBuffer(value),
        ($0.AcceptWatchProposalResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DismissWatchProposalRequest,
            $0.DismissWatchProposalResponse>(
        'DismissWatchProposal',
        dismissWatchProposal_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.DismissWatchProposalRequest.fromBuffer(value),
        ($0.DismissWatchProposalResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListWatchThreadsRequest,
            $0.ListWatchThreadsResponse>(
        'ListWatchThreads',
        listWatchThreads_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListWatchThreadsRequest.fromBuffer(value),
        ($0.ListWatchThreadsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RewatchThreadRequest, $0.WatchThread>(
        'RewatchThread',
        rewatchThread_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RewatchThreadRequest.fromBuffer(value),
        ($0.WatchThread value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DetachWatchThreadSessionRequest,
            $0.DetachWatchThreadSessionResponse>(
        'DetachWatchThreadSession',
        detachWatchThreadSession_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.DetachWatchThreadSessionRequest.fromBuffer(value),
        ($0.DetachWatchThreadSessionResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.Watch> createWatch_Pre($grpc.ServiceCall $call,
      $async.Future<$0.CreateWatchRequest> $request) async {
    return createWatch($call, await $request);
  }

  $async.Future<$0.Watch> createWatch(
      $grpc.ServiceCall call, $0.CreateWatchRequest request);

  $async.Future<$0.Watch> updateWatch_Pre($grpc.ServiceCall $call,
      $async.Future<$0.UpdateWatchRequest> $request) async {
    return updateWatch($call, await $request);
  }

  $async.Future<$0.Watch> updateWatch(
      $grpc.ServiceCall call, $0.UpdateWatchRequest request);

  $async.Future<$0.Watch> getWatch_Pre($grpc.ServiceCall $call,
      $async.Future<$0.GetWatchRequest> $request) async {
    return getWatch($call, await $request);
  }

  $async.Future<$0.Watch> getWatch(
      $grpc.ServiceCall call, $0.GetWatchRequest request);

  $async.Future<$0.ListWatchesResponse> listWatches_Pre($grpc.ServiceCall $call,
      $async.Future<$0.ListWatchesRequest> $request) async {
    return listWatches($call, await $request);
  }

  $async.Future<$0.ListWatchesResponse> listWatches(
      $grpc.ServiceCall call, $0.ListWatchesRequest request);

  $async.Future<$0.Watch> setWatchEnabled_Pre($grpc.ServiceCall $call,
      $async.Future<$0.SetWatchEnabledRequest> $request) async {
    return setWatchEnabled($call, await $request);
  }

  $async.Future<$0.Watch> setWatchEnabled(
      $grpc.ServiceCall call, $0.SetWatchEnabledRequest request);

  $async.Future<$0.Watch> setWatchMode_Pre($grpc.ServiceCall $call,
      $async.Future<$0.SetWatchModeRequest> $request) async {
    return setWatchMode($call, await $request);
  }

  $async.Future<$0.Watch> setWatchMode(
      $grpc.ServiceCall call, $0.SetWatchModeRequest request);

  $async.Future<$0.Watch> resumeWatch_Pre($grpc.ServiceCall $call,
      $async.Future<$0.ResumeWatchRequest> $request) async {
    return resumeWatch($call, await $request);
  }

  $async.Future<$0.Watch> resumeWatch(
      $grpc.ServiceCall call, $0.ResumeWatchRequest request);

  $async.Future<$0.DeleteWatchResponse> deleteWatch_Pre($grpc.ServiceCall $call,
      $async.Future<$0.DeleteWatchRequest> $request) async {
    return deleteWatch($call, await $request);
  }

  $async.Future<$0.DeleteWatchResponse> deleteWatch(
      $grpc.ServiceCall call, $0.DeleteWatchRequest request);

  $async.Future<$0.ListWatchProposalsResponse> listWatchProposals_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListWatchProposalsRequest> $request) async {
    return listWatchProposals($call, await $request);
  }

  $async.Future<$0.ListWatchProposalsResponse> listWatchProposals(
      $grpc.ServiceCall call, $0.ListWatchProposalsRequest request);

  $async.Future<$0.WatchProposal> getWatchProposal_Pre($grpc.ServiceCall $call,
      $async.Future<$0.GetWatchProposalRequest> $request) async {
    return getWatchProposal($call, await $request);
  }

  $async.Future<$0.WatchProposal> getWatchProposal(
      $grpc.ServiceCall call, $0.GetWatchProposalRequest request);

  $async.Future<$0.AcceptWatchProposalResponse> acceptWatchProposal_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.AcceptWatchProposalRequest> $request) async {
    return acceptWatchProposal($call, await $request);
  }

  $async.Future<$0.AcceptWatchProposalResponse> acceptWatchProposal(
      $grpc.ServiceCall call, $0.AcceptWatchProposalRequest request);

  $async.Future<$0.DismissWatchProposalResponse> dismissWatchProposal_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.DismissWatchProposalRequest> $request) async {
    return dismissWatchProposal($call, await $request);
  }

  $async.Future<$0.DismissWatchProposalResponse> dismissWatchProposal(
      $grpc.ServiceCall call, $0.DismissWatchProposalRequest request);

  $async.Future<$0.ListWatchThreadsResponse> listWatchThreads_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListWatchThreadsRequest> $request) async {
    return listWatchThreads($call, await $request);
  }

  $async.Future<$0.ListWatchThreadsResponse> listWatchThreads(
      $grpc.ServiceCall call, $0.ListWatchThreadsRequest request);

  $async.Future<$0.WatchThread> rewatchThread_Pre($grpc.ServiceCall $call,
      $async.Future<$0.RewatchThreadRequest> $request) async {
    return rewatchThread($call, await $request);
  }

  $async.Future<$0.WatchThread> rewatchThread(
      $grpc.ServiceCall call, $0.RewatchThreadRequest request);

  $async.Future<$0.DetachWatchThreadSessionResponse>
      detachWatchThreadSession_Pre($grpc.ServiceCall $call,
          $async.Future<$0.DetachWatchThreadSessionRequest> $request) async {
    return detachWatchThreadSession($call, await $request);
  }

  $async.Future<$0.DetachWatchThreadSessionResponse> detachWatchThreadSession(
      $grpc.ServiceCall call, $0.DetachWatchThreadSessionRequest request);
}
