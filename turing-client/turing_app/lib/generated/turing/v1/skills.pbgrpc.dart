// This is a generated file - do not edit.
//
// Generated from turing/v1/skills.proto.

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

import 'skills.pb.dart' as $0;

export 'skills.pb.dart';

@$pb.GrpcServiceName('turing.v1.SkillService')
class SkillServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  SkillServiceClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.ListSkillsResponse> listSkills(
    $0.ListSkillsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listSkills, request, options: options);
  }

  $grpc.ResponseFuture<$0.Skill> getSkill(
    $0.GetSkillRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getSkill, request, options: options);
  }

  $grpc.ResponseFuture<$0.Skill> setSkillEnabled(
    $0.SetSkillEnabledRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setSkillEnabled, request, options: options);
  }

  $grpc.ResponseFuture<$0.Skill> setSkillCapabilityGrant(
    $0.SetSkillCapabilityGrantRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$setSkillCapabilityGrant, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.StagedSkillImport> stageSkillImport(
    $0.StageSkillImportRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$stageSkillImport, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListStagedSkillImportsResponse>
      listStagedSkillImports(
    $0.ListStagedSkillImportsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listStagedSkillImports, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.InstallStagedSkillResponse> installStagedSkill(
    $0.InstallStagedSkillRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$installStagedSkill, request, options: options);
  }

  $grpc.ResponseFuture<$0.DiscardStagedSkillImportResponse>
      discardStagedSkillImport(
    $0.DiscardStagedSkillImportRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$discardStagedSkillImport, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.RollbackSkillInstallResponse> rollbackSkillInstall(
    $0.RollbackSkillInstallRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$rollbackSkillInstall, request, options: options);
  }

  $grpc.ResponseFuture<$0.SkillDocument> getSkillDocument(
    $0.GetSkillDocumentRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getSkillDocument, request, options: options);
  }

  $grpc.ResponseFuture<$0.PreviewSkillEditResponse> previewSkillEdit(
    $0.PreviewSkillEditRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$previewSkillEdit, request, options: options);
  }

  $grpc.ResponseFuture<$0.SaveSkillDocumentResponse> saveSkillDocument(
    $0.SaveSkillDocumentRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$saveSkillDocument, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListCuratedSkillCatalogResponse>
      listCuratedSkillCatalog(
    $0.ListCuratedSkillCatalogRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listCuratedSkillCatalog, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.StagedSkillImport> stageCuratedSkill(
    $0.StageCuratedSkillRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$stageCuratedSkill, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListSkillProposalsResponse> listSkillProposals(
    $0.ListSkillProposalsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listSkillProposals, request, options: options);
  }

  $grpc.ResponseFuture<$0.SkillProposal> getSkillProposal(
    $0.GetSkillProposalRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getSkillProposal, request, options: options);
  }

  $grpc.ResponseFuture<$0.AcceptSkillProposalResponse> acceptSkillProposal(
    $0.AcceptSkillProposalRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$acceptSkillProposal, request, options: options);
  }

  $grpc.ResponseFuture<$0.RejectSkillProposalResponse> rejectSkillProposal(
    $0.RejectSkillProposalRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$rejectSkillProposal, request, options: options);
  }

  $grpc.ResponseFuture<$0.RollbackSkillProposalResponse> rollbackSkillProposal(
    $0.RollbackSkillProposalRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$rollbackSkillProposal, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListSkillToolsResponse> listSkillTools(
    $0.ListSkillToolsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listSkillTools, request, options: options);
  }

  $grpc.ResponseFuture<$0.CallSkillToolResponse> callSkillTool(
    $0.CallSkillToolRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$callSkillTool, request, options: options);
  }

  // method descriptors

  static final _$listSkills =
      $grpc.ClientMethod<$0.ListSkillsRequest, $0.ListSkillsResponse>(
          '/turing.v1.SkillService/ListSkills',
          ($0.ListSkillsRequest value) => value.writeToBuffer(),
          $0.ListSkillsResponse.fromBuffer);
  static final _$getSkill = $grpc.ClientMethod<$0.GetSkillRequest, $0.Skill>(
      '/turing.v1.SkillService/GetSkill',
      ($0.GetSkillRequest value) => value.writeToBuffer(),
      $0.Skill.fromBuffer);
  static final _$setSkillEnabled =
      $grpc.ClientMethod<$0.SetSkillEnabledRequest, $0.Skill>(
          '/turing.v1.SkillService/SetSkillEnabled',
          ($0.SetSkillEnabledRequest value) => value.writeToBuffer(),
          $0.Skill.fromBuffer);
  static final _$setSkillCapabilityGrant =
      $grpc.ClientMethod<$0.SetSkillCapabilityGrantRequest, $0.Skill>(
          '/turing.v1.SkillService/SetSkillCapabilityGrant',
          ($0.SetSkillCapabilityGrantRequest value) => value.writeToBuffer(),
          $0.Skill.fromBuffer);
  static final _$stageSkillImport =
      $grpc.ClientMethod<$0.StageSkillImportRequest, $0.StagedSkillImport>(
          '/turing.v1.SkillService/StageSkillImport',
          ($0.StageSkillImportRequest value) => value.writeToBuffer(),
          $0.StagedSkillImport.fromBuffer);
  static final _$listStagedSkillImports = $grpc.ClientMethod<
          $0.ListStagedSkillImportsRequest, $0.ListStagedSkillImportsResponse>(
      '/turing.v1.SkillService/ListStagedSkillImports',
      ($0.ListStagedSkillImportsRequest value) => value.writeToBuffer(),
      $0.ListStagedSkillImportsResponse.fromBuffer);
  static final _$installStagedSkill = $grpc.ClientMethod<
          $0.InstallStagedSkillRequest, $0.InstallStagedSkillResponse>(
      '/turing.v1.SkillService/InstallStagedSkill',
      ($0.InstallStagedSkillRequest value) => value.writeToBuffer(),
      $0.InstallStagedSkillResponse.fromBuffer);
  static final _$discardStagedSkillImport = $grpc.ClientMethod<
          $0.DiscardStagedSkillImportRequest,
          $0.DiscardStagedSkillImportResponse>(
      '/turing.v1.SkillService/DiscardStagedSkillImport',
      ($0.DiscardStagedSkillImportRequest value) => value.writeToBuffer(),
      $0.DiscardStagedSkillImportResponse.fromBuffer);
  static final _$rollbackSkillInstall = $grpc.ClientMethod<
          $0.RollbackSkillInstallRequest, $0.RollbackSkillInstallResponse>(
      '/turing.v1.SkillService/RollbackSkillInstall',
      ($0.RollbackSkillInstallRequest value) => value.writeToBuffer(),
      $0.RollbackSkillInstallResponse.fromBuffer);
  static final _$getSkillDocument =
      $grpc.ClientMethod<$0.GetSkillDocumentRequest, $0.SkillDocument>(
          '/turing.v1.SkillService/GetSkillDocument',
          ($0.GetSkillDocumentRequest value) => value.writeToBuffer(),
          $0.SkillDocument.fromBuffer);
  static final _$previewSkillEdit = $grpc.ClientMethod<
          $0.PreviewSkillEditRequest, $0.PreviewSkillEditResponse>(
      '/turing.v1.SkillService/PreviewSkillEdit',
      ($0.PreviewSkillEditRequest value) => value.writeToBuffer(),
      $0.PreviewSkillEditResponse.fromBuffer);
  static final _$saveSkillDocument = $grpc.ClientMethod<
          $0.SaveSkillDocumentRequest, $0.SaveSkillDocumentResponse>(
      '/turing.v1.SkillService/SaveSkillDocument',
      ($0.SaveSkillDocumentRequest value) => value.writeToBuffer(),
      $0.SaveSkillDocumentResponse.fromBuffer);
  static final _$listCuratedSkillCatalog = $grpc.ClientMethod<
          $0.ListCuratedSkillCatalogRequest,
          $0.ListCuratedSkillCatalogResponse>(
      '/turing.v1.SkillService/ListCuratedSkillCatalog',
      ($0.ListCuratedSkillCatalogRequest value) => value.writeToBuffer(),
      $0.ListCuratedSkillCatalogResponse.fromBuffer);
  static final _$stageCuratedSkill =
      $grpc.ClientMethod<$0.StageCuratedSkillRequest, $0.StagedSkillImport>(
          '/turing.v1.SkillService/StageCuratedSkill',
          ($0.StageCuratedSkillRequest value) => value.writeToBuffer(),
          $0.StagedSkillImport.fromBuffer);
  static final _$listSkillProposals = $grpc.ClientMethod<
          $0.ListSkillProposalsRequest, $0.ListSkillProposalsResponse>(
      '/turing.v1.SkillService/ListSkillProposals',
      ($0.ListSkillProposalsRequest value) => value.writeToBuffer(),
      $0.ListSkillProposalsResponse.fromBuffer);
  static final _$getSkillProposal =
      $grpc.ClientMethod<$0.GetSkillProposalRequest, $0.SkillProposal>(
          '/turing.v1.SkillService/GetSkillProposal',
          ($0.GetSkillProposalRequest value) => value.writeToBuffer(),
          $0.SkillProposal.fromBuffer);
  static final _$acceptSkillProposal = $grpc.ClientMethod<
          $0.AcceptSkillProposalRequest, $0.AcceptSkillProposalResponse>(
      '/turing.v1.SkillService/AcceptSkillProposal',
      ($0.AcceptSkillProposalRequest value) => value.writeToBuffer(),
      $0.AcceptSkillProposalResponse.fromBuffer);
  static final _$rejectSkillProposal = $grpc.ClientMethod<
          $0.RejectSkillProposalRequest, $0.RejectSkillProposalResponse>(
      '/turing.v1.SkillService/RejectSkillProposal',
      ($0.RejectSkillProposalRequest value) => value.writeToBuffer(),
      $0.RejectSkillProposalResponse.fromBuffer);
  static final _$rollbackSkillProposal = $grpc.ClientMethod<
          $0.RollbackSkillProposalRequest, $0.RollbackSkillProposalResponse>(
      '/turing.v1.SkillService/RollbackSkillProposal',
      ($0.RollbackSkillProposalRequest value) => value.writeToBuffer(),
      $0.RollbackSkillProposalResponse.fromBuffer);
  static final _$listSkillTools =
      $grpc.ClientMethod<$0.ListSkillToolsRequest, $0.ListSkillToolsResponse>(
          '/turing.v1.SkillService/ListSkillTools',
          ($0.ListSkillToolsRequest value) => value.writeToBuffer(),
          $0.ListSkillToolsResponse.fromBuffer);
  static final _$callSkillTool =
      $grpc.ClientMethod<$0.CallSkillToolRequest, $0.CallSkillToolResponse>(
          '/turing.v1.SkillService/CallSkillTool',
          ($0.CallSkillToolRequest value) => value.writeToBuffer(),
          $0.CallSkillToolResponse.fromBuffer);
}

@$pb.GrpcServiceName('turing.v1.SkillService')
abstract class SkillServiceBase extends $grpc.Service {
  $core.String get $name => 'turing.v1.SkillService';

  SkillServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.ListSkillsRequest, $0.ListSkillsResponse>(
        'ListSkills',
        listSkills_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.ListSkillsRequest.fromBuffer(value),
        ($0.ListSkillsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.GetSkillRequest, $0.Skill>(
        'GetSkill',
        getSkill_Pre,
        false,
        false,
        ($core.List<$core.int> value) => $0.GetSkillRequest.fromBuffer(value),
        ($0.Skill value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SetSkillEnabledRequest, $0.Skill>(
        'SetSkillEnabled',
        setSkillEnabled_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SetSkillEnabledRequest.fromBuffer(value),
        ($0.Skill value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SetSkillCapabilityGrantRequest, $0.Skill>(
        'SetSkillCapabilityGrant',
        setSkillCapabilityGrant_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SetSkillCapabilityGrantRequest.fromBuffer(value),
        ($0.Skill value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.StageSkillImportRequest, $0.StagedSkillImport>(
            'StageSkillImport',
            stageSkillImport_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.StageSkillImportRequest.fromBuffer(value),
            ($0.StagedSkillImport value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListStagedSkillImportsRequest,
            $0.ListStagedSkillImportsResponse>(
        'ListStagedSkillImports',
        listStagedSkillImports_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListStagedSkillImportsRequest.fromBuffer(value),
        ($0.ListStagedSkillImportsResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.InstallStagedSkillRequest,
            $0.InstallStagedSkillResponse>(
        'InstallStagedSkill',
        installStagedSkill_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.InstallStagedSkillRequest.fromBuffer(value),
        ($0.InstallStagedSkillResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DiscardStagedSkillImportRequest,
            $0.DiscardStagedSkillImportResponse>(
        'DiscardStagedSkillImport',
        discardStagedSkillImport_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.DiscardStagedSkillImportRequest.fromBuffer(value),
        ($0.DiscardStagedSkillImportResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RollbackSkillInstallRequest,
            $0.RollbackSkillInstallResponse>(
        'RollbackSkillInstall',
        rollbackSkillInstall_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RollbackSkillInstallRequest.fromBuffer(value),
        ($0.RollbackSkillInstallResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.GetSkillDocumentRequest, $0.SkillDocument>(
            'GetSkillDocument',
            getSkillDocument_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.GetSkillDocumentRequest.fromBuffer(value),
            ($0.SkillDocument value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.PreviewSkillEditRequest,
            $0.PreviewSkillEditResponse>(
        'PreviewSkillEdit',
        previewSkillEdit_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.PreviewSkillEditRequest.fromBuffer(value),
        ($0.PreviewSkillEditResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SaveSkillDocumentRequest,
            $0.SaveSkillDocumentResponse>(
        'SaveSkillDocument',
        saveSkillDocument_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SaveSkillDocumentRequest.fromBuffer(value),
        ($0.SaveSkillDocumentResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListCuratedSkillCatalogRequest,
            $0.ListCuratedSkillCatalogResponse>(
        'ListCuratedSkillCatalog',
        listCuratedSkillCatalog_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListCuratedSkillCatalogRequest.fromBuffer(value),
        ($0.ListCuratedSkillCatalogResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.StageCuratedSkillRequest, $0.StagedSkillImport>(
            'StageCuratedSkill',
            stageCuratedSkill_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.StageCuratedSkillRequest.fromBuffer(value),
            ($0.StagedSkillImport value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListSkillProposalsRequest,
            $0.ListSkillProposalsResponse>(
        'ListSkillProposals',
        listSkillProposals_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListSkillProposalsRequest.fromBuffer(value),
        ($0.ListSkillProposalsResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.GetSkillProposalRequest, $0.SkillProposal>(
            'GetSkillProposal',
            getSkillProposal_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.GetSkillProposalRequest.fromBuffer(value),
            ($0.SkillProposal value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.AcceptSkillProposalRequest,
            $0.AcceptSkillProposalResponse>(
        'AcceptSkillProposal',
        acceptSkillProposal_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.AcceptSkillProposalRequest.fromBuffer(value),
        ($0.AcceptSkillProposalResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RejectSkillProposalRequest,
            $0.RejectSkillProposalResponse>(
        'RejectSkillProposal',
        rejectSkillProposal_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RejectSkillProposalRequest.fromBuffer(value),
        ($0.RejectSkillProposalResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RollbackSkillProposalRequest,
            $0.RollbackSkillProposalResponse>(
        'RollbackSkillProposal',
        rollbackSkillProposal_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RollbackSkillProposalRequest.fromBuffer(value),
        ($0.RollbackSkillProposalResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.ListSkillToolsRequest,
            $0.ListSkillToolsResponse>(
        'ListSkillTools',
        listSkillTools_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.ListSkillToolsRequest.fromBuffer(value),
        ($0.ListSkillToolsResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.CallSkillToolRequest, $0.CallSkillToolResponse>(
            'CallSkillTool',
            callSkillTool_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.CallSkillToolRequest.fromBuffer(value),
            ($0.CallSkillToolResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.ListSkillsResponse> listSkills_Pre($grpc.ServiceCall $call,
      $async.Future<$0.ListSkillsRequest> $request) async {
    return listSkills($call, await $request);
  }

  $async.Future<$0.ListSkillsResponse> listSkills(
      $grpc.ServiceCall call, $0.ListSkillsRequest request);

  $async.Future<$0.Skill> getSkill_Pre($grpc.ServiceCall $call,
      $async.Future<$0.GetSkillRequest> $request) async {
    return getSkill($call, await $request);
  }

  $async.Future<$0.Skill> getSkill(
      $grpc.ServiceCall call, $0.GetSkillRequest request);

  $async.Future<$0.Skill> setSkillEnabled_Pre($grpc.ServiceCall $call,
      $async.Future<$0.SetSkillEnabledRequest> $request) async {
    return setSkillEnabled($call, await $request);
  }

  $async.Future<$0.Skill> setSkillEnabled(
      $grpc.ServiceCall call, $0.SetSkillEnabledRequest request);

  $async.Future<$0.Skill> setSkillCapabilityGrant_Pre($grpc.ServiceCall $call,
      $async.Future<$0.SetSkillCapabilityGrantRequest> $request) async {
    return setSkillCapabilityGrant($call, await $request);
  }

  $async.Future<$0.Skill> setSkillCapabilityGrant(
      $grpc.ServiceCall call, $0.SetSkillCapabilityGrantRequest request);

  $async.Future<$0.StagedSkillImport> stageSkillImport_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.StageSkillImportRequest> $request) async {
    return stageSkillImport($call, await $request);
  }

  $async.Future<$0.StagedSkillImport> stageSkillImport(
      $grpc.ServiceCall call, $0.StageSkillImportRequest request);

  $async.Future<$0.ListStagedSkillImportsResponse> listStagedSkillImports_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListStagedSkillImportsRequest> $request) async {
    return listStagedSkillImports($call, await $request);
  }

  $async.Future<$0.ListStagedSkillImportsResponse> listStagedSkillImports(
      $grpc.ServiceCall call, $0.ListStagedSkillImportsRequest request);

  $async.Future<$0.InstallStagedSkillResponse> installStagedSkill_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.InstallStagedSkillRequest> $request) async {
    return installStagedSkill($call, await $request);
  }

  $async.Future<$0.InstallStagedSkillResponse> installStagedSkill(
      $grpc.ServiceCall call, $0.InstallStagedSkillRequest request);

  $async.Future<$0.DiscardStagedSkillImportResponse>
      discardStagedSkillImport_Pre($grpc.ServiceCall $call,
          $async.Future<$0.DiscardStagedSkillImportRequest> $request) async {
    return discardStagedSkillImport($call, await $request);
  }

  $async.Future<$0.DiscardStagedSkillImportResponse> discardStagedSkillImport(
      $grpc.ServiceCall call, $0.DiscardStagedSkillImportRequest request);

  $async.Future<$0.RollbackSkillInstallResponse> rollbackSkillInstall_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RollbackSkillInstallRequest> $request) async {
    return rollbackSkillInstall($call, await $request);
  }

  $async.Future<$0.RollbackSkillInstallResponse> rollbackSkillInstall(
      $grpc.ServiceCall call, $0.RollbackSkillInstallRequest request);

  $async.Future<$0.SkillDocument> getSkillDocument_Pre($grpc.ServiceCall $call,
      $async.Future<$0.GetSkillDocumentRequest> $request) async {
    return getSkillDocument($call, await $request);
  }

  $async.Future<$0.SkillDocument> getSkillDocument(
      $grpc.ServiceCall call, $0.GetSkillDocumentRequest request);

  $async.Future<$0.PreviewSkillEditResponse> previewSkillEdit_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.PreviewSkillEditRequest> $request) async {
    return previewSkillEdit($call, await $request);
  }

  $async.Future<$0.PreviewSkillEditResponse> previewSkillEdit(
      $grpc.ServiceCall call, $0.PreviewSkillEditRequest request);

  $async.Future<$0.SaveSkillDocumentResponse> saveSkillDocument_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.SaveSkillDocumentRequest> $request) async {
    return saveSkillDocument($call, await $request);
  }

  $async.Future<$0.SaveSkillDocumentResponse> saveSkillDocument(
      $grpc.ServiceCall call, $0.SaveSkillDocumentRequest request);

  $async.Future<$0.ListCuratedSkillCatalogResponse> listCuratedSkillCatalog_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListCuratedSkillCatalogRequest> $request) async {
    return listCuratedSkillCatalog($call, await $request);
  }

  $async.Future<$0.ListCuratedSkillCatalogResponse> listCuratedSkillCatalog(
      $grpc.ServiceCall call, $0.ListCuratedSkillCatalogRequest request);

  $async.Future<$0.StagedSkillImport> stageCuratedSkill_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.StageCuratedSkillRequest> $request) async {
    return stageCuratedSkill($call, await $request);
  }

  $async.Future<$0.StagedSkillImport> stageCuratedSkill(
      $grpc.ServiceCall call, $0.StageCuratedSkillRequest request);

  $async.Future<$0.ListSkillProposalsResponse> listSkillProposals_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListSkillProposalsRequest> $request) async {
    return listSkillProposals($call, await $request);
  }

  $async.Future<$0.ListSkillProposalsResponse> listSkillProposals(
      $grpc.ServiceCall call, $0.ListSkillProposalsRequest request);

  $async.Future<$0.SkillProposal> getSkillProposal_Pre($grpc.ServiceCall $call,
      $async.Future<$0.GetSkillProposalRequest> $request) async {
    return getSkillProposal($call, await $request);
  }

  $async.Future<$0.SkillProposal> getSkillProposal(
      $grpc.ServiceCall call, $0.GetSkillProposalRequest request);

  $async.Future<$0.AcceptSkillProposalResponse> acceptSkillProposal_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.AcceptSkillProposalRequest> $request) async {
    return acceptSkillProposal($call, await $request);
  }

  $async.Future<$0.AcceptSkillProposalResponse> acceptSkillProposal(
      $grpc.ServiceCall call, $0.AcceptSkillProposalRequest request);

  $async.Future<$0.RejectSkillProposalResponse> rejectSkillProposal_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RejectSkillProposalRequest> $request) async {
    return rejectSkillProposal($call, await $request);
  }

  $async.Future<$0.RejectSkillProposalResponse> rejectSkillProposal(
      $grpc.ServiceCall call, $0.RejectSkillProposalRequest request);

  $async.Future<$0.RollbackSkillProposalResponse> rollbackSkillProposal_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RollbackSkillProposalRequest> $request) async {
    return rollbackSkillProposal($call, await $request);
  }

  $async.Future<$0.RollbackSkillProposalResponse> rollbackSkillProposal(
      $grpc.ServiceCall call, $0.RollbackSkillProposalRequest request);

  $async.Future<$0.ListSkillToolsResponse> listSkillTools_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListSkillToolsRequest> $request) async {
    return listSkillTools($call, await $request);
  }

  $async.Future<$0.ListSkillToolsResponse> listSkillTools(
      $grpc.ServiceCall call, $0.ListSkillToolsRequest request);

  $async.Future<$0.CallSkillToolResponse> callSkillTool_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.CallSkillToolRequest> $request) async {
    return callSkillTool($call, await $request);
  }

  $async.Future<$0.CallSkillToolResponse> callSkillTool(
      $grpc.ServiceCall call, $0.CallSkillToolRequest request);
}
