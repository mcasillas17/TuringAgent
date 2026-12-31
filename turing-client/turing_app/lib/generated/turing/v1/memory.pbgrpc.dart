// This is a generated file - do not edit.
//
// Generated from turing/v1/memory.proto.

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

import 'memory.pb.dart' as $0;

export 'memory.pb.dart';

/// The public facet is everything a client needs to read and decide; the
/// internal facet is ListMemoryTools, CallMemoryTool, RecordMemoryTraces, and
/// RecordToolEvidence, which the runtime calls over the internal channel.
/// The split is enforced by method name at the identity layer, so all of these
/// names must stay stable.
@$pb.GrpcServiceName('turing.v1.MemoryService')
class MemoryServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  MemoryServiceClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.ListMemoryStateResponse> listMemoryState(
    $0.ListMemoryStateRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listMemoryState, request, options: options);
  }

  $grpc.ResponseFuture<$0.MemorySettings> getMemorySettings(
    $0.GetMemorySettingsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getMemorySettings, request, options: options);
  }

  $grpc.ResponseFuture<$0.MemorySettings> setMemoryEnabled(
    $0.SetMemoryEnabledRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setMemoryEnabled, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListMemoryCandidatesResponse> listMemoryCandidates(
    $0.ListMemoryCandidatesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listMemoryCandidates, request, options: options);
  }

  $grpc.ResponseFuture<$0.MemoryCandidate> getMemoryCandidate(
    $0.GetMemoryCandidateRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getMemoryCandidate, request, options: options);
  }

  $grpc.ResponseFuture<$0.PromoteMemoryCandidateResponse>
      promoteMemoryCandidate(
    $0.PromoteMemoryCandidateRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$promoteMemoryCandidate, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.RejectMemoryCandidateResponse> rejectMemoryCandidate(
    $0.RejectMemoryCandidateRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$rejectMemoryCandidate, request, options: options);
  }

  $grpc.ResponseFuture<$0.MemoryProfile> getMemoryProfile(
    $0.GetMemoryProfileRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getMemoryProfile, request, options: options);
  }

  $grpc.ResponseFuture<$0.ApplyMemoryProfileResponse> applyMemoryProfile(
    $0.ApplyMemoryProfileRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$applyMemoryProfile, request, options: options);
  }

  /// The user's own hands on the two pinned documents. Public facet only: the
  /// runtime identity is not granted these names, so no agent path — not even a
  /// confused internal caller — can reach persona.md.
  $grpc.ResponseFuture<$0.MemoryPersona> getMemoryPersona(
    $0.GetMemoryPersonaRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getMemoryPersona, request, options: options);
  }

  $grpc.ResponseFuture<$0.SaveMemoryPersonaResponse> saveMemoryPersona(
    $0.SaveMemoryPersonaRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$saveMemoryPersona, request, options: options);
  }

  $grpc.ResponseFuture<$0.SaveMemoryProfileResponse> saveMemoryProfile(
    $0.SaveMemoryProfileRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$saveMemoryProfile, request, options: options);
  }

  /// Per-session memory controls and explicit sensitivity governance. Public
  /// facet only.
  $grpc.ResponseFuture<$0.SessionMemorySettings> getSessionMemorySettings(
    $0.GetSessionMemorySettingsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getSessionMemorySettings, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.SessionMemorySettings> setSessionMemorySettings(
    $0.SetSessionMemorySettingsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setSessionMemorySettings, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.MemoryNote> setMemoryNoteSensitivity(
    $0.SetMemoryNoteSensitivityRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setMemoryNoteSensitivity, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.MemorySettings> setMemoryTierSensitivity(
    $0.SetMemoryTierSensitivityRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setMemoryTierSensitivity, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.ListMemorySensitivityOverridesResponse>
      listMemorySensitivityOverrides(
    $0.ListMemorySensitivityOverridesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listMemorySensitivityOverrides, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.MemorySensitivityOverride>
      setMemorySensitivityOverride(
    $0.SetMemorySensitivityOverrideRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setMemorySensitivityOverride, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.DeleteMemorySensitivityOverrideResponse>
      deleteMemorySensitivityOverride(
    $0.DeleteMemorySensitivityOverrideRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$deleteMemorySensitivityOverride, request,
        options: options);
  }

  /// Local candidate extraction toggle (MEM-009), reversible belief revisions &
  /// supersession (MEM-010), single-fact forgetting (MEM-011), and content-free
  /// memory lifecycle observability (MEM-012). Public facet only.
  $grpc.ResponseFuture<$0.MemorySettings> setMemoryAutoExtractEnabled(
    $0.SetMemoryAutoExtractEnabledRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setMemoryAutoExtractEnabled, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.ListMemoryNoteRevisionsResponse>
      listMemoryNoteRevisions(
    $0.ListMemoryNoteRevisionsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listMemoryNoteRevisions, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.SupersedeMemoryNoteResponse> supersedeMemoryNote(
    $0.SupersedeMemoryNoteRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$supersedeMemoryNote, request, options: options);
  }

  $grpc.ResponseFuture<$0.RevertMemoryNoteRevisionResponse>
      revertMemoryNoteRevision(
    $0.RevertMemoryNoteRevisionRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$revertMemoryNoteRevision, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.DeleteMemoryNoteResponse> deleteMemoryNote(
    $0.DeleteMemoryNoteRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$deleteMemoryNote, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListMemoryTracesResponse> listMemoryTraces(
    $0.ListMemoryTracesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listMemoryTraces, request, options: options);
  }

  /// Internal facet only.
  $grpc.ResponseFuture<$0.ListMemoryToolsResponse> listMemoryTools(
    $0.ListMemoryToolsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listMemoryTools, request, options: options);
  }

  $grpc.ResponseFuture<$0.CallMemoryToolResponse> callMemoryTool(
    $0.CallMemoryToolRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$callMemoryTool, request, options: options);
  }

  $grpc.ResponseFuture<$0.RecordMemoryTracesResponse> recordMemoryTraces(
    $0.RecordMemoryTracesRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$recordMemoryTraces, request, options: options);
  }

  $grpc.ResponseFuture<$0.RecordToolEvidenceResponse> recordToolEvidence(
    $0.RecordToolEvidenceRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$recordToolEvidence, request, options: options);
  }

  // method descriptors

  static final _$listMemoryState =
      $grpc.ClientMethod<$0.ListMemoryStateRequest, $0.ListMemoryStateResponse>(
          '/turing.v1.MemoryService/ListMemoryState',
          ($0.ListMemoryStateRequest value) => value.writeToBuffer(),
          $0.ListMemoryStateResponse.fromBuffer);
  static final _$getMemorySettings =
      $grpc.ClientMethod<$0.GetMemorySettingsRequest, $0.MemorySettings>(
          '/turing.v1.MemoryService/GetMemorySettings',
          ($0.GetMemorySettingsRequest value) => value.writeToBuffer(),
          $0.MemorySettings.fromBuffer);
  static final _$setMemoryEnabled =
      $grpc.ClientMethod<$0.SetMemoryEnabledRequest, $0.MemorySettings>(
          '/turing.v1.MemoryService/SetMemoryEnabled',
          ($0.SetMemoryEnabledRequest value) => value.writeToBuffer(),
          $0.MemorySettings.fromBuffer);
  static final _$listMemoryCandidates = $grpc.ClientMethod<
          $0.ListMemoryCandidatesRequest, $0.ListMemoryCandidatesResponse>(
      '/turing.v1.MemoryService/ListMemoryCandidates',
      ($0.ListMemoryCandidatesRequest value) => value.writeToBuffer(),
      $0.ListMemoryCandidatesResponse.fromBuffer);
  static final _$getMemoryCandidate =
      $grpc.ClientMethod<$0.GetMemoryCandidateRequest, $0.MemoryCandidate>(
          '/turing.v1.MemoryService/GetMemoryCandidate',
          ($0.GetMemoryCandidateRequest value) => value.writeToBuffer(),
          $0.MemoryCandidate.fromBuffer);
  static final _$promoteMemoryCandidate = $grpc.ClientMethod<
          $0.PromoteMemoryCandidateRequest, $0.PromoteMemoryCandidateResponse>(
      '/turing.v1.MemoryService/PromoteMemoryCandidate',
      ($0.PromoteMemoryCandidateRequest value) => value.writeToBuffer(),
      $0.PromoteMemoryCandidateResponse.fromBuffer);
  static final _$rejectMemoryCandidate = $grpc.ClientMethod<
          $0.RejectMemoryCandidateRequest, $0.RejectMemoryCandidateResponse>(
      '/turing.v1.MemoryService/RejectMemoryCandidate',
      ($0.RejectMemoryCandidateRequest value) => value.writeToBuffer(),
      $0.RejectMemoryCandidateResponse.fromBuffer);
  static final _$getMemoryProfile =
      $grpc.ClientMethod<$0.GetMemoryProfileRequest, $0.MemoryProfile>(
          '/turing.v1.MemoryService/GetMemoryProfile',
          ($0.GetMemoryProfileRequest value) => value.writeToBuffer(),
          $0.MemoryProfile.fromBuffer);
  static final _$applyMemoryProfile = $grpc.ClientMethod<
          $0.ApplyMemoryProfileRequest, $0.ApplyMemoryProfileResponse>(
      '/turing.v1.MemoryService/ApplyMemoryProfile',
      ($0.ApplyMemoryProfileRequest value) => value.writeToBuffer(),
      $0.ApplyMemoryProfileResponse.fromBuffer);
  static final _$getMemoryPersona =
      $grpc.ClientMethod<$0.GetMemoryPersonaRequest, $0.MemoryPersona>(
          '/turing.v1.MemoryService/GetMemoryPersona',
          ($0.GetMemoryPersonaRequest value) => value.writeToBuffer(),
          $0.MemoryPersona.fromBuffer);
  static final _$saveMemoryPersona = $grpc.ClientMethod<
          $0.SaveMemoryPersonaRequest, $0.SaveMemoryPersonaResponse>(
      '/turing.v1.MemoryService/SaveMemoryPersona',
      ($0.SaveMemoryPersonaRequest value) => value.writeToBuffer(),
      $0.SaveMemoryPersonaResponse.fromBuffer);
  static final _$saveMemoryProfile = $grpc.ClientMethod<
          $0.SaveMemoryProfileRequest, $0.SaveMemoryProfileResponse>(
      '/turing.v1.MemoryService/SaveMemoryProfile',
      ($0.SaveMemoryProfileRequest value) => value.writeToBuffer(),
      $0.SaveMemoryProfileResponse.fromBuffer);
  static final _$getSessionMemorySettings = $grpc.ClientMethod<
          $0.GetSessionMemorySettingsRequest, $0.SessionMemorySettings>(
      '/turing.v1.MemoryService/GetSessionMemorySettings',
      ($0.GetSessionMemorySettingsRequest value) => value.writeToBuffer(),
      $0.SessionMemorySettings.fromBuffer);
  static final _$setSessionMemorySettings = $grpc.ClientMethod<
          $0.SetSessionMemorySettingsRequest, $0.SessionMemorySettings>(
      '/turing.v1.MemoryService/SetSessionMemorySettings',
      ($0.SetSessionMemorySettingsRequest value) => value.writeToBuffer(),
      $0.SessionMemorySettings.fromBuffer);
  static final _$setMemoryNoteSensitivity =
      $grpc.ClientMethod<$0.SetMemoryNoteSensitivityRequest, $0.MemoryNote>(
          '/turing.v1.MemoryService/SetMemoryNoteSensitivity',
          ($0.SetMemoryNoteSensitivityRequest value) => value.writeToBuffer(),
          $0.MemoryNote.fromBuffer);
  static final _$setMemoryTierSensitivity =
      $grpc.ClientMethod<$0.SetMemoryTierSensitivityRequest, $0.MemorySettings>(
          '/turing.v1.MemoryService/SetMemoryTierSensitivity',
          ($0.SetMemoryTierSensitivityRequest value) => value.writeToBuffer(),
          $0.MemorySettings.fromBuffer);
  static final _$listMemorySensitivityOverrides = $grpc.ClientMethod<
          $0.ListMemorySensitivityOverridesRequest,
          $0.ListMemorySensitivityOverridesResponse>(
      '/turing.v1.MemoryService/ListMemorySensitivityOverrides',
      ($0.ListMemorySensitivityOverridesRequest value) => value.writeToBuffer(),
      $0.ListMemorySensitivityOverridesResponse.fromBuffer);
  static final _$setMemorySensitivityOverride = $grpc.ClientMethod<
          $0.SetMemorySensitivityOverrideRequest, $0.MemorySensitivityOverride>(
      '/turing.v1.MemoryService/SetMemorySensitivityOverride',
      ($0.SetMemorySensitivityOverrideRequest value) => value.writeToBuffer(),
      $0.MemorySensitivityOverride.fromBuffer);
  static final _$deleteMemorySensitivityOverride = $grpc.ClientMethod<
          $0.DeleteMemorySensitivityOverrideRequest,
          $0.DeleteMemorySensitivityOverrideResponse>(
      '/turing.v1.MemoryService/DeleteMemorySensitivityOverride',
      ($0.DeleteMemorySensitivityOverrideRequest value) =>
          value.writeToBuffer(),
      $0.DeleteMemorySensitivityOverrideResponse.fromBuffer);
  static final _$setMemoryAutoExtractEnabled = $grpc.ClientMethod<
          $0.SetMemoryAutoExtractEnabledRequest, $0.MemorySettings>(
      '/turing.v1.MemoryService/SetMemoryAutoExtractEnabled',
      ($0.SetMemoryAutoExtractEnabledRequest value) => value.writeToBuffer(),
      $0.MemorySettings.fromBuffer);
  static final _$listMemoryNoteRevisions = $grpc.ClientMethod<
          $0.ListMemoryNoteRevisionsRequest,
          $0.ListMemoryNoteRevisionsResponse>(
      '/turing.v1.MemoryService/ListMemoryNoteRevisions',
      ($0.ListMemoryNoteRevisionsRequest value) => value.writeToBuffer(),
      $0.ListMemoryNoteRevisionsResponse.fromBuffer);
  static final _$supersedeMemoryNote = $grpc.ClientMethod<
          $0.SupersedeMemoryNoteRequest, $0.SupersedeMemoryNoteResponse>(
      '/turing.v1.MemoryService/SupersedeMemoryNote',
      ($0.SupersedeMemoryNoteRequest value) => value.writeToBuffer(),
      $0.SupersedeMemoryNoteResponse.fromBuffer);
  static final _$revertMemoryNoteRevision = $grpc.ClientMethod<
          $0.RevertMemoryNoteRevisionRequest,
          $0.RevertMemoryNoteRevisionResponse>(
      '/turing.v1.MemoryService/RevertMemoryNoteRevision',
      ($0.RevertMemoryNoteRevisionRequest value) => value.writeToBuffer(),
      $0.RevertMemoryNoteRevisionResponse.fromBuffer);
  static final _$deleteMemoryNote = $grpc.ClientMethod<
          $0.DeleteMemoryNoteRequest, $0.DeleteMemoryNoteResponse>(
      '/turing.v1.MemoryService/DeleteMemoryNote',
      ($0.DeleteMemoryNoteRequest value) => value.writeToBuffer(),
      $0.DeleteMemoryNoteResponse.fromBuffer);
  static final _$listMemoryTraces = $grpc.ClientMethod<
          $0.ListMemoryTracesRequest, $0.ListMemoryTracesResponse>(
      '/turing.v1.MemoryService/ListMemoryTraces',
      ($0.ListMemoryTracesRequest value) => value.writeToBuffer(),
      $0.ListMemoryTracesResponse.fromBuffer);
  static final _$listMemoryTools =
      $grpc.ClientMethod<$0.ListMemoryToolsRequest, $0.ListMemoryToolsResponse>(
          '/turing.v1.MemoryService/ListMemoryTools',
          ($0.ListMemoryToolsRequest value) => value.writeToBuffer(),
          $0.ListMemoryToolsResponse.fromBuffer);
  static final _$callMemoryTool =
      $grpc.ClientMethod<$0.CallMemoryToolRequest, $0.CallMemoryToolResponse>(
          '/turing.v1.MemoryService/CallMemoryTool',
          ($0.CallMemoryToolRequest value) => value.writeToBuffer(),
          $0.CallMemoryToolResponse.fromBuffer);
  static final _$recordMemoryTraces = $grpc.ClientMethod<
          $0.RecordMemoryTracesRequest, $0.RecordMemoryTracesResponse>(
      '/turing.v1.MemoryService/RecordMemoryTraces',
      ($0.RecordMemoryTracesRequest value) => value.writeToBuffer(),
      $0.RecordMemoryTracesResponse.fromBuffer);
  static final _$recordToolEvidence = $grpc.ClientMethod<
          $0.RecordToolEvidenceRequest, $0.RecordToolEvidenceResponse>(
      '/turing.v1.MemoryService/RecordToolEvidence',
      ($0.RecordToolEvidenceRequest value) => value.writeToBuffer(),
      $0.RecordToolEvidenceResponse.fromBuffer);
}

@$pb.GrpcServiceName('turing.v1.MemoryService')
abstract class MemoryServiceBase extends $grpc.Service {
  $core.String get $name => 'turing.v1.MemoryService';

  MemoryServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.ListMemoryStateRequest,
            $0.ListMemoryStateResponse>(
        'ListMemoryState',
        listMemoryState_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListMemoryStateRequest.fromBuffer(value),
        ($0.ListMemoryStateResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.GetMemorySettingsRequest, $0.MemorySettings>(
            'GetMemorySettings',
            getMemorySettings_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.GetMemorySettingsRequest.fromBuffer(value),
            ($0.MemorySettings value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.SetMemoryEnabledRequest, $0.MemorySettings>(
            'SetMemoryEnabled',
            setMemoryEnabled_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.SetMemoryEnabledRequest.fromBuffer(value),
            ($0.MemorySettings value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListMemoryCandidatesRequest,
            $0.ListMemoryCandidatesResponse>(
        'ListMemoryCandidates',
        listMemoryCandidates_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListMemoryCandidatesRequest.fromBuffer(value),
        ($0.ListMemoryCandidatesResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.GetMemoryCandidateRequest, $0.MemoryCandidate>(
            'GetMemoryCandidate',
            getMemoryCandidate_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.GetMemoryCandidateRequest.fromBuffer(value),
            ($0.MemoryCandidate value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.PromoteMemoryCandidateRequest,
            $0.PromoteMemoryCandidateResponse>(
        'PromoteMemoryCandidate',
        promoteMemoryCandidate_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.PromoteMemoryCandidateRequest.fromBuffer(value),
        ($0.PromoteMemoryCandidateResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RejectMemoryCandidateRequest,
            $0.RejectMemoryCandidateResponse>(
        'RejectMemoryCandidate',
        rejectMemoryCandidate_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RejectMemoryCandidateRequest.fromBuffer(value),
        ($0.RejectMemoryCandidateResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.GetMemoryProfileRequest, $0.MemoryProfile>(
            'GetMemoryProfile',
            getMemoryProfile_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.GetMemoryProfileRequest.fromBuffer(value),
            ($0.MemoryProfile value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ApplyMemoryProfileRequest,
            $0.ApplyMemoryProfileResponse>(
        'ApplyMemoryProfile',
        applyMemoryProfile_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ApplyMemoryProfileRequest.fromBuffer(value),
        ($0.ApplyMemoryProfileResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.GetMemoryPersonaRequest, $0.MemoryPersona>(
            'GetMemoryPersona',
            getMemoryPersona_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.GetMemoryPersonaRequest.fromBuffer(value),
            ($0.MemoryPersona value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SaveMemoryPersonaRequest,
            $0.SaveMemoryPersonaResponse>(
        'SaveMemoryPersona',
        saveMemoryPersona_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SaveMemoryPersonaRequest.fromBuffer(value),
        ($0.SaveMemoryPersonaResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SaveMemoryProfileRequest,
            $0.SaveMemoryProfileResponse>(
        'SaveMemoryProfile',
        saveMemoryProfile_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SaveMemoryProfileRequest.fromBuffer(value),
        ($0.SaveMemoryProfileResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.GetSessionMemorySettingsRequest,
            $0.SessionMemorySettings>(
        'GetSessionMemorySettings',
        getSessionMemorySettings_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.GetSessionMemorySettingsRequest.fromBuffer(value),
        ($0.SessionMemorySettings value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SetSessionMemorySettingsRequest,
            $0.SessionMemorySettings>(
        'SetSessionMemorySettings',
        setSessionMemorySettings_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SetSessionMemorySettingsRequest.fromBuffer(value),
        ($0.SessionMemorySettings value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.SetMemoryNoteSensitivityRequest, $0.MemoryNote>(
            'SetMemoryNoteSensitivity',
            setMemoryNoteSensitivity_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.SetMemoryNoteSensitivityRequest.fromBuffer(value),
            ($0.MemoryNote value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SetMemoryTierSensitivityRequest,
            $0.MemorySettings>(
        'SetMemoryTierSensitivity',
        setMemoryTierSensitivity_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SetMemoryTierSensitivityRequest.fromBuffer(value),
        ($0.MemorySettings value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListMemorySensitivityOverridesRequest,
            $0.ListMemorySensitivityOverridesResponse>(
        'ListMemorySensitivityOverrides',
        listMemorySensitivityOverrides_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListMemorySensitivityOverridesRequest.fromBuffer(value),
        ($0.ListMemorySensitivityOverridesResponse value) =>
            value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SetMemorySensitivityOverrideRequest,
            $0.MemorySensitivityOverride>(
        'SetMemorySensitivityOverride',
        setMemorySensitivityOverride_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SetMemorySensitivityOverrideRequest.fromBuffer(value),
        ($0.MemorySensitivityOverride value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DeleteMemorySensitivityOverrideRequest,
            $0.DeleteMemorySensitivityOverrideResponse>(
        'DeleteMemorySensitivityOverride',
        deleteMemorySensitivityOverride_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.DeleteMemorySensitivityOverrideRequest.fromBuffer(value),
        ($0.DeleteMemorySensitivityOverrideResponse value) =>
            value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SetMemoryAutoExtractEnabledRequest,
            $0.MemorySettings>(
        'SetMemoryAutoExtractEnabled',
        setMemoryAutoExtractEnabled_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SetMemoryAutoExtractEnabledRequest.fromBuffer(value),
        ($0.MemorySettings value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListMemoryNoteRevisionsRequest,
            $0.ListMemoryNoteRevisionsResponse>(
        'ListMemoryNoteRevisions',
        listMemoryNoteRevisions_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListMemoryNoteRevisionsRequest.fromBuffer(value),
        ($0.ListMemoryNoteRevisionsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SupersedeMemoryNoteRequest,
            $0.SupersedeMemoryNoteResponse>(
        'SupersedeMemoryNote',
        supersedeMemoryNote_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SupersedeMemoryNoteRequest.fromBuffer(value),
        ($0.SupersedeMemoryNoteResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RevertMemoryNoteRevisionRequest,
            $0.RevertMemoryNoteRevisionResponse>(
        'RevertMemoryNoteRevision',
        revertMemoryNoteRevision_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RevertMemoryNoteRevisionRequest.fromBuffer(value),
        ($0.RevertMemoryNoteRevisionResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DeleteMemoryNoteRequest,
            $0.DeleteMemoryNoteResponse>(
        'DeleteMemoryNote',
        deleteMemoryNote_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.DeleteMemoryNoteRequest.fromBuffer(value),
        ($0.DeleteMemoryNoteResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListMemoryTracesRequest,
            $0.ListMemoryTracesResponse>(
        'ListMemoryTraces',
        listMemoryTraces_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListMemoryTracesRequest.fromBuffer(value),
        ($0.ListMemoryTracesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListMemoryToolsRequest,
            $0.ListMemoryToolsResponse>(
        'ListMemoryTools',
        listMemoryTools_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListMemoryToolsRequest.fromBuffer(value),
        ($0.ListMemoryToolsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.CallMemoryToolRequest,
            $0.CallMemoryToolResponse>(
        'CallMemoryTool',
        callMemoryTool_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.CallMemoryToolRequest.fromBuffer(value),
        ($0.CallMemoryToolResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RecordMemoryTracesRequest,
            $0.RecordMemoryTracesResponse>(
        'RecordMemoryTraces',
        recordMemoryTraces_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RecordMemoryTracesRequest.fromBuffer(value),
        ($0.RecordMemoryTracesResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RecordToolEvidenceRequest,
            $0.RecordToolEvidenceResponse>(
        'RecordToolEvidence',
        recordToolEvidence_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RecordToolEvidenceRequest.fromBuffer(value),
        ($0.RecordToolEvidenceResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.ListMemoryStateResponse> listMemoryState_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListMemoryStateRequest> $request) async {
    return listMemoryState($call, await $request);
  }

  $async.Future<$0.ListMemoryStateResponse> listMemoryState(
      $grpc.ServiceCall call, $0.ListMemoryStateRequest request);

  $async.Future<$0.MemorySettings> getMemorySettings_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetMemorySettingsRequest> $request) async {
    return getMemorySettings($call, await $request);
  }

  $async.Future<$0.MemorySettings> getMemorySettings(
      $grpc.ServiceCall call, $0.GetMemorySettingsRequest request);

  $async.Future<$0.MemorySettings> setMemoryEnabled_Pre($grpc.ServiceCall $call,
      $async.Future<$0.SetMemoryEnabledRequest> $request) async {
    return setMemoryEnabled($call, await $request);
  }

  $async.Future<$0.MemorySettings> setMemoryEnabled(
      $grpc.ServiceCall call, $0.SetMemoryEnabledRequest request);

  $async.Future<$0.ListMemoryCandidatesResponse> listMemoryCandidates_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListMemoryCandidatesRequest> $request) async {
    return listMemoryCandidates($call, await $request);
  }

  $async.Future<$0.ListMemoryCandidatesResponse> listMemoryCandidates(
      $grpc.ServiceCall call, $0.ListMemoryCandidatesRequest request);

  $async.Future<$0.MemoryCandidate> getMemoryCandidate_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetMemoryCandidateRequest> $request) async {
    return getMemoryCandidate($call, await $request);
  }

  $async.Future<$0.MemoryCandidate> getMemoryCandidate(
      $grpc.ServiceCall call, $0.GetMemoryCandidateRequest request);

  $async.Future<$0.PromoteMemoryCandidateResponse> promoteMemoryCandidate_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.PromoteMemoryCandidateRequest> $request) async {
    return promoteMemoryCandidate($call, await $request);
  }

  $async.Future<$0.PromoteMemoryCandidateResponse> promoteMemoryCandidate(
      $grpc.ServiceCall call, $0.PromoteMemoryCandidateRequest request);

  $async.Future<$0.RejectMemoryCandidateResponse> rejectMemoryCandidate_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RejectMemoryCandidateRequest> $request) async {
    return rejectMemoryCandidate($call, await $request);
  }

  $async.Future<$0.RejectMemoryCandidateResponse> rejectMemoryCandidate(
      $grpc.ServiceCall call, $0.RejectMemoryCandidateRequest request);

  $async.Future<$0.MemoryProfile> getMemoryProfile_Pre($grpc.ServiceCall $call,
      $async.Future<$0.GetMemoryProfileRequest> $request) async {
    return getMemoryProfile($call, await $request);
  }

  $async.Future<$0.MemoryProfile> getMemoryProfile(
      $grpc.ServiceCall call, $0.GetMemoryProfileRequest request);

  $async.Future<$0.ApplyMemoryProfileResponse> applyMemoryProfile_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ApplyMemoryProfileRequest> $request) async {
    return applyMemoryProfile($call, await $request);
  }

  $async.Future<$0.ApplyMemoryProfileResponse> applyMemoryProfile(
      $grpc.ServiceCall call, $0.ApplyMemoryProfileRequest request);

  $async.Future<$0.MemoryPersona> getMemoryPersona_Pre($grpc.ServiceCall $call,
      $async.Future<$0.GetMemoryPersonaRequest> $request) async {
    return getMemoryPersona($call, await $request);
  }

  $async.Future<$0.MemoryPersona> getMemoryPersona(
      $grpc.ServiceCall call, $0.GetMemoryPersonaRequest request);

  $async.Future<$0.SaveMemoryPersonaResponse> saveMemoryPersona_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.SaveMemoryPersonaRequest> $request) async {
    return saveMemoryPersona($call, await $request);
  }

  $async.Future<$0.SaveMemoryPersonaResponse> saveMemoryPersona(
      $grpc.ServiceCall call, $0.SaveMemoryPersonaRequest request);

  $async.Future<$0.SaveMemoryProfileResponse> saveMemoryProfile_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.SaveMemoryProfileRequest> $request) async {
    return saveMemoryProfile($call, await $request);
  }

  $async.Future<$0.SaveMemoryProfileResponse> saveMemoryProfile(
      $grpc.ServiceCall call, $0.SaveMemoryProfileRequest request);

  $async.Future<$0.SessionMemorySettings> getSessionMemorySettings_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetSessionMemorySettingsRequest> $request) async {
    return getSessionMemorySettings($call, await $request);
  }

  $async.Future<$0.SessionMemorySettings> getSessionMemorySettings(
      $grpc.ServiceCall call, $0.GetSessionMemorySettingsRequest request);

  $async.Future<$0.SessionMemorySettings> setSessionMemorySettings_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.SetSessionMemorySettingsRequest> $request) async {
    return setSessionMemorySettings($call, await $request);
  }

  $async.Future<$0.SessionMemorySettings> setSessionMemorySettings(
      $grpc.ServiceCall call, $0.SetSessionMemorySettingsRequest request);

  $async.Future<$0.MemoryNote> setMemoryNoteSensitivity_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.SetMemoryNoteSensitivityRequest> $request) async {
    return setMemoryNoteSensitivity($call, await $request);
  }

  $async.Future<$0.MemoryNote> setMemoryNoteSensitivity(
      $grpc.ServiceCall call, $0.SetMemoryNoteSensitivityRequest request);

  $async.Future<$0.MemorySettings> setMemoryTierSensitivity_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.SetMemoryTierSensitivityRequest> $request) async {
    return setMemoryTierSensitivity($call, await $request);
  }

  $async.Future<$0.MemorySettings> setMemoryTierSensitivity(
      $grpc.ServiceCall call, $0.SetMemoryTierSensitivityRequest request);

  $async.Future<$0.ListMemorySensitivityOverridesResponse>
      listMemorySensitivityOverrides_Pre(
          $grpc.ServiceCall $call,
          $async.Future<$0.ListMemorySensitivityOverridesRequest>
              $request) async {
    return listMemorySensitivityOverrides($call, await $request);
  }

  $async.Future<$0.ListMemorySensitivityOverridesResponse>
      listMemorySensitivityOverrides($grpc.ServiceCall call,
          $0.ListMemorySensitivityOverridesRequest request);

  $async.Future<$0.MemorySensitivityOverride> setMemorySensitivityOverride_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.SetMemorySensitivityOverrideRequest> $request) async {
    return setMemorySensitivityOverride($call, await $request);
  }

  $async.Future<$0.MemorySensitivityOverride> setMemorySensitivityOverride(
      $grpc.ServiceCall call, $0.SetMemorySensitivityOverrideRequest request);

  $async.Future<$0.DeleteMemorySensitivityOverrideResponse>
      deleteMemorySensitivityOverride_Pre(
          $grpc.ServiceCall $call,
          $async.Future<$0.DeleteMemorySensitivityOverrideRequest>
              $request) async {
    return deleteMemorySensitivityOverride($call, await $request);
  }

  $async.Future<$0.DeleteMemorySensitivityOverrideResponse>
      deleteMemorySensitivityOverride($grpc.ServiceCall call,
          $0.DeleteMemorySensitivityOverrideRequest request);

  $async.Future<$0.MemorySettings> setMemoryAutoExtractEnabled_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.SetMemoryAutoExtractEnabledRequest> $request) async {
    return setMemoryAutoExtractEnabled($call, await $request);
  }

  $async.Future<$0.MemorySettings> setMemoryAutoExtractEnabled(
      $grpc.ServiceCall call, $0.SetMemoryAutoExtractEnabledRequest request);

  $async.Future<$0.ListMemoryNoteRevisionsResponse> listMemoryNoteRevisions_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListMemoryNoteRevisionsRequest> $request) async {
    return listMemoryNoteRevisions($call, await $request);
  }

  $async.Future<$0.ListMemoryNoteRevisionsResponse> listMemoryNoteRevisions(
      $grpc.ServiceCall call, $0.ListMemoryNoteRevisionsRequest request);

  $async.Future<$0.SupersedeMemoryNoteResponse> supersedeMemoryNote_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.SupersedeMemoryNoteRequest> $request) async {
    return supersedeMemoryNote($call, await $request);
  }

  $async.Future<$0.SupersedeMemoryNoteResponse> supersedeMemoryNote(
      $grpc.ServiceCall call, $0.SupersedeMemoryNoteRequest request);

  $async.Future<$0.RevertMemoryNoteRevisionResponse>
      revertMemoryNoteRevision_Pre($grpc.ServiceCall $call,
          $async.Future<$0.RevertMemoryNoteRevisionRequest> $request) async {
    return revertMemoryNoteRevision($call, await $request);
  }

  $async.Future<$0.RevertMemoryNoteRevisionResponse> revertMemoryNoteRevision(
      $grpc.ServiceCall call, $0.RevertMemoryNoteRevisionRequest request);

  $async.Future<$0.DeleteMemoryNoteResponse> deleteMemoryNote_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.DeleteMemoryNoteRequest> $request) async {
    return deleteMemoryNote($call, await $request);
  }

  $async.Future<$0.DeleteMemoryNoteResponse> deleteMemoryNote(
      $grpc.ServiceCall call, $0.DeleteMemoryNoteRequest request);

  $async.Future<$0.ListMemoryTracesResponse> listMemoryTraces_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListMemoryTracesRequest> $request) async {
    return listMemoryTraces($call, await $request);
  }

  $async.Future<$0.ListMemoryTracesResponse> listMemoryTraces(
      $grpc.ServiceCall call, $0.ListMemoryTracesRequest request);

  $async.Future<$0.ListMemoryToolsResponse> listMemoryTools_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListMemoryToolsRequest> $request) async {
    return listMemoryTools($call, await $request);
  }

  $async.Future<$0.ListMemoryToolsResponse> listMemoryTools(
      $grpc.ServiceCall call, $0.ListMemoryToolsRequest request);

  $async.Future<$0.CallMemoryToolResponse> callMemoryTool_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.CallMemoryToolRequest> $request) async {
    return callMemoryTool($call, await $request);
  }

  $async.Future<$0.CallMemoryToolResponse> callMemoryTool(
      $grpc.ServiceCall call, $0.CallMemoryToolRequest request);

  $async.Future<$0.RecordMemoryTracesResponse> recordMemoryTraces_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RecordMemoryTracesRequest> $request) async {
    return recordMemoryTraces($call, await $request);
  }

  $async.Future<$0.RecordMemoryTracesResponse> recordMemoryTraces(
      $grpc.ServiceCall call, $0.RecordMemoryTracesRequest request);

  $async.Future<$0.RecordToolEvidenceResponse> recordToolEvidence_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RecordToolEvidenceRequest> $request) async {
    return recordToolEvidence($call, await $request);
  }

  $async.Future<$0.RecordToolEvidenceResponse> recordToolEvidence(
      $grpc.ServiceCall call, $0.RecordToolEvidenceRequest request);
}
