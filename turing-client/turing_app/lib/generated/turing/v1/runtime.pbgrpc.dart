// This is a generated file - do not edit.
//
// Generated from turing/v1/runtime.proto.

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

import 'common.pb.dart' as $1;
import 'runtime.pb.dart' as $0;

export 'runtime.pb.dart';

@$pb.GrpcServiceName('turing.v1.RuntimeService')
class RuntimeServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  RuntimeServiceClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseStream<$0.RuntimeCommand> connectWorker(
    $async.Stream<$0.RuntimeUpdate> request, {
    $grpc.CallOptions? options,
  }) {
    return $createStreamingCall(_$connectWorker, request, options: options);
  }

  $grpc.ResponseFuture<$1.SessionSummary> saveSessionSummary(
    $0.SaveSessionSummaryRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$saveSessionSummary, request, options: options);
  }

  // method descriptors

  static final _$connectWorker =
      $grpc.ClientMethod<$0.RuntimeUpdate, $0.RuntimeCommand>(
          '/turing.v1.RuntimeService/ConnectWorker',
          ($0.RuntimeUpdate value) => value.writeToBuffer(),
          $0.RuntimeCommand.fromBuffer);
  static final _$saveSessionSummary =
      $grpc.ClientMethod<$0.SaveSessionSummaryRequest, $1.SessionSummary>(
          '/turing.v1.RuntimeService/SaveSessionSummary',
          ($0.SaveSessionSummaryRequest value) => value.writeToBuffer(),
          $1.SessionSummary.fromBuffer);
}

@$pb.GrpcServiceName('turing.v1.RuntimeService')
abstract class RuntimeServiceBase extends $grpc.Service {
  $core.String get $name => 'turing.v1.RuntimeService';

  RuntimeServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.RuntimeUpdate, $0.RuntimeCommand>(
        'ConnectWorker',
        connectWorker,
        true,
        true,
        ($core.List<$core.int> value) => $0.RuntimeUpdate.fromBuffer(value),
        ($0.RuntimeCommand value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.SaveSessionSummaryRequest, $1.SessionSummary>(
            'SaveSessionSummary',
            saveSessionSummary_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.SaveSessionSummaryRequest.fromBuffer(value),
            ($1.SessionSummary value) => value.writeToBuffer()));
  }

  $async.Stream<$0.RuntimeCommand> connectWorker(
      $grpc.ServiceCall call, $async.Stream<$0.RuntimeUpdate> request);

  $async.Future<$1.SessionSummary> saveSessionSummary_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.SaveSessionSummaryRequest> $request) async {
    return saveSessionSummary($call, await $request);
  }

  $async.Future<$1.SessionSummary> saveSessionSummary(
      $grpc.ServiceCall call, $0.SaveSessionSummaryRequest request);
}
