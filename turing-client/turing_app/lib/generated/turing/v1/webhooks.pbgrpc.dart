// This is a generated file - do not edit.
//
// Generated from turing/v1/webhooks.proto.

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

import 'webhooks.pb.dart' as $0;

export 'webhooks.pb.dart';

/// Governed outbound webhook trigger registry (public management facet) and
/// caller-enforced tool dispatch (internal runtime facet).
@$pb.GrpcServiceName('turing.v1.WebhookService')
class WebhookServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  WebhookServiceClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.OutboundWebhook> createWebhook(
    $0.CreateWebhookRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$createWebhook, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListWebhooksResponse> listWebhooks(
    $0.ListWebhooksRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listWebhooks, request, options: options);
  }

  $grpc.ResponseFuture<$0.OutboundWebhook> getWebhook(
    $0.GetWebhookRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getWebhook, request, options: options);
  }

  $grpc.ResponseFuture<$0.OutboundWebhook> revokeWebhook(
    $0.RevokeWebhookRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$revokeWebhook, request, options: options);
  }

  $grpc.ResponseFuture<$0.DeleteWebhookResponse> deleteWebhook(
    $0.DeleteWebhookRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$deleteWebhook, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListWebhookToolsResponse> listWebhookTools(
    $0.ListWebhookToolsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listWebhookTools, request, options: options);
  }

  $grpc.ResponseFuture<$0.CallWebhookToolResponse> callWebhookTool(
    $0.CallWebhookToolRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$callWebhookTool, request, options: options);
  }

  // method descriptors

  static final _$createWebhook =
      $grpc.ClientMethod<$0.CreateWebhookRequest, $0.OutboundWebhook>(
          '/turing.v1.WebhookService/CreateWebhook',
          ($0.CreateWebhookRequest value) => value.writeToBuffer(),
          $0.OutboundWebhook.fromBuffer);
  static final _$listWebhooks =
      $grpc.ClientMethod<$0.ListWebhooksRequest, $0.ListWebhooksResponse>(
          '/turing.v1.WebhookService/ListWebhooks',
          ($0.ListWebhooksRequest value) => value.writeToBuffer(),
          $0.ListWebhooksResponse.fromBuffer);
  static final _$getWebhook =
      $grpc.ClientMethod<$0.GetWebhookRequest, $0.OutboundWebhook>(
          '/turing.v1.WebhookService/GetWebhook',
          ($0.GetWebhookRequest value) => value.writeToBuffer(),
          $0.OutboundWebhook.fromBuffer);
  static final _$revokeWebhook =
      $grpc.ClientMethod<$0.RevokeWebhookRequest, $0.OutboundWebhook>(
          '/turing.v1.WebhookService/RevokeWebhook',
          ($0.RevokeWebhookRequest value) => value.writeToBuffer(),
          $0.OutboundWebhook.fromBuffer);
  static final _$deleteWebhook =
      $grpc.ClientMethod<$0.DeleteWebhookRequest, $0.DeleteWebhookResponse>(
          '/turing.v1.WebhookService/DeleteWebhook',
          ($0.DeleteWebhookRequest value) => value.writeToBuffer(),
          $0.DeleteWebhookResponse.fromBuffer);
  static final _$listWebhookTools = $grpc.ClientMethod<
          $0.ListWebhookToolsRequest, $0.ListWebhookToolsResponse>(
      '/turing.v1.WebhookService/ListWebhookTools',
      ($0.ListWebhookToolsRequest value) => value.writeToBuffer(),
      $0.ListWebhookToolsResponse.fromBuffer);
  static final _$callWebhookTool =
      $grpc.ClientMethod<$0.CallWebhookToolRequest, $0.CallWebhookToolResponse>(
          '/turing.v1.WebhookService/CallWebhookTool',
          ($0.CallWebhookToolRequest value) => value.writeToBuffer(),
          $0.CallWebhookToolResponse.fromBuffer);
}

@$pb.GrpcServiceName('turing.v1.WebhookService')
abstract class WebhookServiceBase extends $grpc.Service {
  $core.String get $name => 'turing.v1.WebhookService';

  WebhookServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.CreateWebhookRequest, $0.OutboundWebhook>(
        'CreateWebhook',
        createWebhook_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.CreateWebhookRequest.fromBuffer(value),
        ($0.OutboundWebhook value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.ListWebhooksRequest, $0.ListWebhooksResponse>(
            'ListWebhooks',
            listWebhooks_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.ListWebhooksRequest.fromBuffer(value),
            ($0.ListWebhooksResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.GetWebhookRequest, $0.OutboundWebhook>(
        'GetWebhook',
        getWebhook_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.GetWebhookRequest.fromBuffer(value),
        ($0.OutboundWebhook value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RevokeWebhookRequest, $0.OutboundWebhook>(
        'RevokeWebhook',
        revokeWebhook_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RevokeWebhookRequest.fromBuffer(value),
        ($0.OutboundWebhook value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.DeleteWebhookRequest, $0.DeleteWebhookResponse>(
            'DeleteWebhook',
            deleteWebhook_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.DeleteWebhookRequest.fromBuffer(value),
            ($0.DeleteWebhookResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListWebhookToolsRequest,
            $0.ListWebhookToolsResponse>(
        'ListWebhookTools',
        listWebhookTools_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListWebhookToolsRequest.fromBuffer(value),
        ($0.ListWebhookToolsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.CallWebhookToolRequest,
            $0.CallWebhookToolResponse>(
        'CallWebhookTool',
        callWebhookTool_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.CallWebhookToolRequest.fromBuffer(value),
        ($0.CallWebhookToolResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.OutboundWebhook> createWebhook_Pre($grpc.ServiceCall $call,
      $async.Future<$0.CreateWebhookRequest> $request) async {
    return createWebhook($call, await $request);
  }

  $async.Future<$0.OutboundWebhook> createWebhook(
      $grpc.ServiceCall call, $0.CreateWebhookRequest request);

  $async.Future<$0.ListWebhooksResponse> listWebhooks_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListWebhooksRequest> $request) async {
    return listWebhooks($call, await $request);
  }

  $async.Future<$0.ListWebhooksResponse> listWebhooks(
      $grpc.ServiceCall call, $0.ListWebhooksRequest request);

  $async.Future<$0.OutboundWebhook> getWebhook_Pre($grpc.ServiceCall $call,
      $async.Future<$0.GetWebhookRequest> $request) async {
    return getWebhook($call, await $request);
  }

  $async.Future<$0.OutboundWebhook> getWebhook(
      $grpc.ServiceCall call, $0.GetWebhookRequest request);

  $async.Future<$0.OutboundWebhook> revokeWebhook_Pre($grpc.ServiceCall $call,
      $async.Future<$0.RevokeWebhookRequest> $request) async {
    return revokeWebhook($call, await $request);
  }

  $async.Future<$0.OutboundWebhook> revokeWebhook(
      $grpc.ServiceCall call, $0.RevokeWebhookRequest request);

  $async.Future<$0.DeleteWebhookResponse> deleteWebhook_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.DeleteWebhookRequest> $request) async {
    return deleteWebhook($call, await $request);
  }

  $async.Future<$0.DeleteWebhookResponse> deleteWebhook(
      $grpc.ServiceCall call, $0.DeleteWebhookRequest request);

  $async.Future<$0.ListWebhookToolsResponse> listWebhookTools_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListWebhookToolsRequest> $request) async {
    return listWebhookTools($call, await $request);
  }

  $async.Future<$0.ListWebhookToolsResponse> listWebhookTools(
      $grpc.ServiceCall call, $0.ListWebhookToolsRequest request);

  $async.Future<$0.CallWebhookToolResponse> callWebhookTool_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.CallWebhookToolRequest> $request) async {
    return callWebhookTool($call, await $request);
  }

  $async.Future<$0.CallWebhookToolResponse> callWebhookTool(
      $grpc.ServiceCall call, $0.CallWebhookToolRequest request);
}
