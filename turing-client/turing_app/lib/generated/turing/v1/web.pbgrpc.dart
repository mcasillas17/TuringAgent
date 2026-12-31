// This is a generated file - do not edit.
//
// Generated from turing/v1/web.proto.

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

import 'web.pb.dart' as $0;

export 'web.pb.dart';

/// Internal-only service: the runtime discovers and invokes web.search and
/// web.fetch through the orchestrator, which owns SSRF enforcement, domain
/// policy, search provider credentials, egress consent verification, and
/// untrusted content framing.
@$pb.GrpcServiceName('turing.v1.WebService')
class WebServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  WebServiceClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.ListWebToolsResponse> listWebTools(
    $0.ListWebToolsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listWebTools, request, options: options);
  }

  $grpc.ResponseFuture<$0.CallWebToolResponse> callWebTool(
    $0.CallWebToolRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$callWebTool, request, options: options);
  }

  // method descriptors

  static final _$listWebTools =
      $grpc.ClientMethod<$0.ListWebToolsRequest, $0.ListWebToolsResponse>(
          '/turing.v1.WebService/ListWebTools',
          ($0.ListWebToolsRequest value) => value.writeToBuffer(),
          $0.ListWebToolsResponse.fromBuffer);
  static final _$callWebTool =
      $grpc.ClientMethod<$0.CallWebToolRequest, $0.CallWebToolResponse>(
          '/turing.v1.WebService/CallWebTool',
          ($0.CallWebToolRequest value) => value.writeToBuffer(),
          $0.CallWebToolResponse.fromBuffer);
}

@$pb.GrpcServiceName('turing.v1.WebService')
abstract class WebServiceBase extends $grpc.Service {
  $core.String get $name => 'turing.v1.WebService';

  WebServiceBase() {
    $addMethod(
        $grpc.ServiceMethod<$0.ListWebToolsRequest, $0.ListWebToolsResponse>(
            'ListWebTools',
            listWebTools_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.ListWebToolsRequest.fromBuffer(value),
            ($0.ListWebToolsResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.CallWebToolRequest, $0.CallWebToolResponse>(
            'CallWebTool',
            callWebTool_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.CallWebToolRequest.fromBuffer(value),
            ($0.CallWebToolResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.ListWebToolsResponse> listWebTools_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListWebToolsRequest> $request) async {
    return listWebTools($call, await $request);
  }

  $async.Future<$0.ListWebToolsResponse> listWebTools(
      $grpc.ServiceCall call, $0.ListWebToolsRequest request);

  $async.Future<$0.CallWebToolResponse> callWebTool_Pre($grpc.ServiceCall $call,
      $async.Future<$0.CallWebToolRequest> $request) async {
    return callWebTool($call, await $request);
  }

  $async.Future<$0.CallWebToolResponse> callWebTool(
      $grpc.ServiceCall call, $0.CallWebToolRequest request);
}
