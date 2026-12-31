// This is a generated file - do not edit.
//
// Generated from turing/v1/attachments.proto.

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

import 'attachments.pb.dart' as $0;

export 'attachments.pb.dart';

@$pb.GrpcServiceName('turing.v1.AttachmentService')
class AttachmentServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  AttachmentServiceClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.UploadAttachmentResponse> uploadAttachment(
    $0.UploadAttachmentRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$uploadAttachment, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListAttachmentsResponse> listAttachments(
    $0.ListAttachmentsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listAttachments, request, options: options);
  }

  $grpc.ResponseFuture<$0.GetAttachmentResponse> getAttachment(
    $0.GetAttachmentRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getAttachment, request, options: options);
  }

  $grpc.ResponseFuture<$0.DeleteAttachmentResponse> deleteAttachment(
    $0.DeleteAttachmentRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$deleteAttachment, request, options: options);
  }

  $grpc.ResponseFuture<$0.VoiceCapabilities> getVoiceCapabilities(
    $0.GetVoiceCapabilitiesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getVoiceCapabilities, request, options: options);
  }

  $grpc.ResponseFuture<$0.TranscribeAudioResponse> transcribeAudio(
    $0.TranscribeAudioRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$transcribeAudio, request, options: options);
  }

  $grpc.ResponseFuture<$0.SynthesizeSpeechResponse> synthesizeSpeech(
    $0.SynthesizeSpeechRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$synthesizeSpeech, request, options: options);
  }

  $grpc.ResponseFuture<$0.FetchAttachmentForRuntimeResponse>
      fetchAttachmentForRuntime(
    $0.FetchAttachmentForRuntimeRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$fetchAttachmentForRuntime, request,
        options: options);
  }

  // method descriptors

  static final _$uploadAttachment = $grpc.ClientMethod<
          $0.UploadAttachmentRequest, $0.UploadAttachmentResponse>(
      '/turing.v1.AttachmentService/UploadAttachment',
      ($0.UploadAttachmentRequest value) => value.writeToBuffer(),
      $0.UploadAttachmentResponse.fromBuffer);
  static final _$listAttachments =
      $grpc.ClientMethod<$0.ListAttachmentsRequest, $0.ListAttachmentsResponse>(
          '/turing.v1.AttachmentService/ListAttachments',
          ($0.ListAttachmentsRequest value) => value.writeToBuffer(),
          $0.ListAttachmentsResponse.fromBuffer);
  static final _$getAttachment =
      $grpc.ClientMethod<$0.GetAttachmentRequest, $0.GetAttachmentResponse>(
          '/turing.v1.AttachmentService/GetAttachment',
          ($0.GetAttachmentRequest value) => value.writeToBuffer(),
          $0.GetAttachmentResponse.fromBuffer);
  static final _$deleteAttachment = $grpc.ClientMethod<
          $0.DeleteAttachmentRequest, $0.DeleteAttachmentResponse>(
      '/turing.v1.AttachmentService/DeleteAttachment',
      ($0.DeleteAttachmentRequest value) => value.writeToBuffer(),
      $0.DeleteAttachmentResponse.fromBuffer);
  static final _$getVoiceCapabilities =
      $grpc.ClientMethod<$0.GetVoiceCapabilitiesRequest, $0.VoiceCapabilities>(
          '/turing.v1.AttachmentService/GetVoiceCapabilities',
          ($0.GetVoiceCapabilitiesRequest value) => value.writeToBuffer(),
          $0.VoiceCapabilities.fromBuffer);
  static final _$transcribeAudio =
      $grpc.ClientMethod<$0.TranscribeAudioRequest, $0.TranscribeAudioResponse>(
          '/turing.v1.AttachmentService/TranscribeAudio',
          ($0.TranscribeAudioRequest value) => value.writeToBuffer(),
          $0.TranscribeAudioResponse.fromBuffer);
  static final _$synthesizeSpeech = $grpc.ClientMethod<
          $0.SynthesizeSpeechRequest, $0.SynthesizeSpeechResponse>(
      '/turing.v1.AttachmentService/SynthesizeSpeech',
      ($0.SynthesizeSpeechRequest value) => value.writeToBuffer(),
      $0.SynthesizeSpeechResponse.fromBuffer);
  static final _$fetchAttachmentForRuntime = $grpc.ClientMethod<
          $0.FetchAttachmentForRuntimeRequest,
          $0.FetchAttachmentForRuntimeResponse>(
      '/turing.v1.AttachmentService/FetchAttachmentForRuntime',
      ($0.FetchAttachmentForRuntimeRequest value) => value.writeToBuffer(),
      $0.FetchAttachmentForRuntimeResponse.fromBuffer);
}

@$pb.GrpcServiceName('turing.v1.AttachmentService')
abstract class AttachmentServiceBase extends $grpc.Service {
  $core.String get $name => 'turing.v1.AttachmentService';

  AttachmentServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.UploadAttachmentRequest,
            $0.UploadAttachmentResponse>(
        'UploadAttachment',
        uploadAttachment_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.UploadAttachmentRequest.fromBuffer(value),
        ($0.UploadAttachmentResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListAttachmentsRequest,
            $0.ListAttachmentsResponse>(
        'ListAttachments',
        listAttachments_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListAttachmentsRequest.fromBuffer(value),
        ($0.ListAttachmentsResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.GetAttachmentRequest, $0.GetAttachmentResponse>(
            'GetAttachment',
            getAttachment_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.GetAttachmentRequest.fromBuffer(value),
            ($0.GetAttachmentResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DeleteAttachmentRequest,
            $0.DeleteAttachmentResponse>(
        'DeleteAttachment',
        deleteAttachment_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.DeleteAttachmentRequest.fromBuffer(value),
        ($0.DeleteAttachmentResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.GetVoiceCapabilitiesRequest,
            $0.VoiceCapabilities>(
        'GetVoiceCapabilities',
        getVoiceCapabilities_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.GetVoiceCapabilitiesRequest.fromBuffer(value),
        ($0.VoiceCapabilities value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.TranscribeAudioRequest,
            $0.TranscribeAudioResponse>(
        'TranscribeAudio',
        transcribeAudio_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.TranscribeAudioRequest.fromBuffer(value),
        ($0.TranscribeAudioResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SynthesizeSpeechRequest,
            $0.SynthesizeSpeechResponse>(
        'SynthesizeSpeech',
        synthesizeSpeech_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SynthesizeSpeechRequest.fromBuffer(value),
        ($0.SynthesizeSpeechResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.FetchAttachmentForRuntimeRequest,
            $0.FetchAttachmentForRuntimeResponse>(
        'FetchAttachmentForRuntime',
        fetchAttachmentForRuntime_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.FetchAttachmentForRuntimeRequest.fromBuffer(value),
        ($0.FetchAttachmentForRuntimeResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.UploadAttachmentResponse> uploadAttachment_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.UploadAttachmentRequest> $request) async {
    return uploadAttachment($call, await $request);
  }

  $async.Future<$0.UploadAttachmentResponse> uploadAttachment(
      $grpc.ServiceCall call, $0.UploadAttachmentRequest request);

  $async.Future<$0.ListAttachmentsResponse> listAttachments_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListAttachmentsRequest> $request) async {
    return listAttachments($call, await $request);
  }

  $async.Future<$0.ListAttachmentsResponse> listAttachments(
      $grpc.ServiceCall call, $0.ListAttachmentsRequest request);

  $async.Future<$0.GetAttachmentResponse> getAttachment_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetAttachmentRequest> $request) async {
    return getAttachment($call, await $request);
  }

  $async.Future<$0.GetAttachmentResponse> getAttachment(
      $grpc.ServiceCall call, $0.GetAttachmentRequest request);

  $async.Future<$0.DeleteAttachmentResponse> deleteAttachment_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.DeleteAttachmentRequest> $request) async {
    return deleteAttachment($call, await $request);
  }

  $async.Future<$0.DeleteAttachmentResponse> deleteAttachment(
      $grpc.ServiceCall call, $0.DeleteAttachmentRequest request);

  $async.Future<$0.VoiceCapabilities> getVoiceCapabilities_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetVoiceCapabilitiesRequest> $request) async {
    return getVoiceCapabilities($call, await $request);
  }

  $async.Future<$0.VoiceCapabilities> getVoiceCapabilities(
      $grpc.ServiceCall call, $0.GetVoiceCapabilitiesRequest request);

  $async.Future<$0.TranscribeAudioResponse> transcribeAudio_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.TranscribeAudioRequest> $request) async {
    return transcribeAudio($call, await $request);
  }

  $async.Future<$0.TranscribeAudioResponse> transcribeAudio(
      $grpc.ServiceCall call, $0.TranscribeAudioRequest request);

  $async.Future<$0.SynthesizeSpeechResponse> synthesizeSpeech_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.SynthesizeSpeechRequest> $request) async {
    return synthesizeSpeech($call, await $request);
  }

  $async.Future<$0.SynthesizeSpeechResponse> synthesizeSpeech(
      $grpc.ServiceCall call, $0.SynthesizeSpeechRequest request);

  $async.Future<$0.FetchAttachmentForRuntimeResponse>
      fetchAttachmentForRuntime_Pre($grpc.ServiceCall $call,
          $async.Future<$0.FetchAttachmentForRuntimeRequest> $request) async {
    return fetchAttachmentForRuntime($call, await $request);
  }

  $async.Future<$0.FetchAttachmentForRuntimeResponse> fetchAttachmentForRuntime(
      $grpc.ServiceCall call, $0.FetchAttachmentForRuntimeRequest request);
}
