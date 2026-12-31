// This is a generated file - do not edit.
//
// Generated from turing/v1/database_security.proto.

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

import 'database_security.pb.dart' as $0;

export 'database_security.pb.dart';

/// Public-only database encryption lifecycle, unlock, inventory, recovery, and
/// cryptographic retirement surface (TUR-022). Never registered on the internal
/// server.
@$pb.GrpcServiceName('turing.v1.DatabaseSecurityService')
class DatabaseSecurityServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  DatabaseSecurityServiceClient(super.channel,
      {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.DatabaseSecurityStatus> getDatabaseSecurityStatus(
    $0.GetDatabaseSecurityStatusRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getDatabaseSecurityStatus, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.FetchWrapperResponse> fetchWrapper(
    $0.FetchWrapperRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$fetchWrapper, request, options: options);
  }

  $grpc.ResponseFuture<$0.StoreWrapperResponse> storeWrapper(
    $0.StoreWrapperRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$storeWrapper, request, options: options);
  }

  $grpc.ResponseFuture<$0.UnlockDatabaseResponse> unlockDatabase(
    $0.UnlockDatabaseRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$unlockDatabase, request, options: options);
  }

  $grpc.ResponseFuture<$0.StartEncryptionMigrationResponse>
      startEncryptionMigration(
    $0.StartEncryptionMigrationRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$startEncryptionMigration, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.CancelEncryptionMigrationResponse>
      cancelEncryptionMigration(
    $0.CancelEncryptionMigrationRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$cancelEncryptionMigration, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.GetArtifactInventoryResponse> getArtifactInventory(
    $0.GetArtifactInventoryRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getArtifactInventory, request, options: options);
  }

  $grpc.ResponseFuture<$0.DropLegacySkillRecoveryResponse>
      dropLegacySkillRecovery(
    $0.DropLegacySkillRecoveryRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$dropLegacySkillRecovery, request,
        options: options);
  }

  $grpc.ResponseFuture<$0.RecoverFromKeyLossResponse> recoverFromKeyLoss(
    $0.RecoverFromKeyLossRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$recoverFromKeyLoss, request, options: options);
  }

  $grpc.ResponseFuture<$0.RetireDatabaseResponse> retireDatabase(
    $0.RetireDatabaseRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$retireDatabase, request, options: options);
  }

  $grpc.ResponseFuture<$0.CreateManagedBackupResponse> createManagedBackup(
    $0.CreateManagedBackupRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$createManagedBackup, request, options: options);
  }

  $grpc.ResponseFuture<$0.DestroyPlaintextPredecessorsResponse>
      destroyPlaintextPredecessors(
    $0.DestroyPlaintextPredecessorsRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$destroyPlaintextPredecessors, request,
        options: options);
  }

  // method descriptors

  static final _$getDatabaseSecurityStatus = $grpc.ClientMethod<
          $0.GetDatabaseSecurityStatusRequest, $0.DatabaseSecurityStatus>(
      '/turing.v1.DatabaseSecurityService/GetDatabaseSecurityStatus',
      ($0.GetDatabaseSecurityStatusRequest value) => value.writeToBuffer(),
      $0.DatabaseSecurityStatus.fromBuffer);
  static final _$fetchWrapper =
      $grpc.ClientMethod<$0.FetchWrapperRequest, $0.FetchWrapperResponse>(
          '/turing.v1.DatabaseSecurityService/FetchWrapper',
          ($0.FetchWrapperRequest value) => value.writeToBuffer(),
          $0.FetchWrapperResponse.fromBuffer);
  static final _$storeWrapper =
      $grpc.ClientMethod<$0.StoreWrapperRequest, $0.StoreWrapperResponse>(
          '/turing.v1.DatabaseSecurityService/StoreWrapper',
          ($0.StoreWrapperRequest value) => value.writeToBuffer(),
          $0.StoreWrapperResponse.fromBuffer);
  static final _$unlockDatabase =
      $grpc.ClientMethod<$0.UnlockDatabaseRequest, $0.UnlockDatabaseResponse>(
          '/turing.v1.DatabaseSecurityService/UnlockDatabase',
          ($0.UnlockDatabaseRequest value) => value.writeToBuffer(),
          $0.UnlockDatabaseResponse.fromBuffer);
  static final _$startEncryptionMigration = $grpc.ClientMethod<
          $0.StartEncryptionMigrationRequest,
          $0.StartEncryptionMigrationResponse>(
      '/turing.v1.DatabaseSecurityService/StartEncryptionMigration',
      ($0.StartEncryptionMigrationRequest value) => value.writeToBuffer(),
      $0.StartEncryptionMigrationResponse.fromBuffer);
  static final _$cancelEncryptionMigration = $grpc.ClientMethod<
          $0.CancelEncryptionMigrationRequest,
          $0.CancelEncryptionMigrationResponse>(
      '/turing.v1.DatabaseSecurityService/CancelEncryptionMigration',
      ($0.CancelEncryptionMigrationRequest value) => value.writeToBuffer(),
      $0.CancelEncryptionMigrationResponse.fromBuffer);
  static final _$getArtifactInventory = $grpc.ClientMethod<
          $0.GetArtifactInventoryRequest, $0.GetArtifactInventoryResponse>(
      '/turing.v1.DatabaseSecurityService/GetArtifactInventory',
      ($0.GetArtifactInventoryRequest value) => value.writeToBuffer(),
      $0.GetArtifactInventoryResponse.fromBuffer);
  static final _$dropLegacySkillRecovery = $grpc.ClientMethod<
          $0.DropLegacySkillRecoveryRequest,
          $0.DropLegacySkillRecoveryResponse>(
      '/turing.v1.DatabaseSecurityService/DropLegacySkillRecovery',
      ($0.DropLegacySkillRecoveryRequest value) => value.writeToBuffer(),
      $0.DropLegacySkillRecoveryResponse.fromBuffer);
  static final _$recoverFromKeyLoss = $grpc.ClientMethod<
          $0.RecoverFromKeyLossRequest, $0.RecoverFromKeyLossResponse>(
      '/turing.v1.DatabaseSecurityService/RecoverFromKeyLoss',
      ($0.RecoverFromKeyLossRequest value) => value.writeToBuffer(),
      $0.RecoverFromKeyLossResponse.fromBuffer);
  static final _$retireDatabase =
      $grpc.ClientMethod<$0.RetireDatabaseRequest, $0.RetireDatabaseResponse>(
          '/turing.v1.DatabaseSecurityService/RetireDatabase',
          ($0.RetireDatabaseRequest value) => value.writeToBuffer(),
          $0.RetireDatabaseResponse.fromBuffer);
  static final _$createManagedBackup = $grpc.ClientMethod<
          $0.CreateManagedBackupRequest, $0.CreateManagedBackupResponse>(
      '/turing.v1.DatabaseSecurityService/CreateManagedBackup',
      ($0.CreateManagedBackupRequest value) => value.writeToBuffer(),
      $0.CreateManagedBackupResponse.fromBuffer);
  static final _$destroyPlaintextPredecessors = $grpc.ClientMethod<
          $0.DestroyPlaintextPredecessorsRequest,
          $0.DestroyPlaintextPredecessorsResponse>(
      '/turing.v1.DatabaseSecurityService/DestroyPlaintextPredecessors',
      ($0.DestroyPlaintextPredecessorsRequest value) => value.writeToBuffer(),
      $0.DestroyPlaintextPredecessorsResponse.fromBuffer);
}

@$pb.GrpcServiceName('turing.v1.DatabaseSecurityService')
abstract class DatabaseSecurityServiceBase extends $grpc.Service {
  $core.String get $name => 'turing.v1.DatabaseSecurityService';

  DatabaseSecurityServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.GetDatabaseSecurityStatusRequest,
            $0.DatabaseSecurityStatus>(
        'GetDatabaseSecurityStatus',
        getDatabaseSecurityStatus_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.GetDatabaseSecurityStatusRequest.fromBuffer(value),
        ($0.DatabaseSecurityStatus value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.FetchWrapperRequest, $0.FetchWrapperResponse>(
            'FetchWrapper',
            fetchWrapper_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.FetchWrapperRequest.fromBuffer(value),
            ($0.FetchWrapperResponse value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.StoreWrapperRequest, $0.StoreWrapperResponse>(
            'StoreWrapper',
            storeWrapper_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.StoreWrapperRequest.fromBuffer(value),
            ($0.StoreWrapperResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.UnlockDatabaseRequest,
            $0.UnlockDatabaseResponse>(
        'UnlockDatabase',
        unlockDatabase_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.UnlockDatabaseRequest.fromBuffer(value),
        ($0.UnlockDatabaseResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.StartEncryptionMigrationRequest,
            $0.StartEncryptionMigrationResponse>(
        'StartEncryptionMigration',
        startEncryptionMigration_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.StartEncryptionMigrationRequest.fromBuffer(value),
        ($0.StartEncryptionMigrationResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.CancelEncryptionMigrationRequest,
            $0.CancelEncryptionMigrationResponse>(
        'CancelEncryptionMigration',
        cancelEncryptionMigration_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.CancelEncryptionMigrationRequest.fromBuffer(value),
        ($0.CancelEncryptionMigrationResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.GetArtifactInventoryRequest,
            $0.GetArtifactInventoryResponse>(
        'GetArtifactInventory',
        getArtifactInventory_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.GetArtifactInventoryRequest.fromBuffer(value),
        ($0.GetArtifactInventoryResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DropLegacySkillRecoveryRequest,
            $0.DropLegacySkillRecoveryResponse>(
        'DropLegacySkillRecovery',
        dropLegacySkillRecovery_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.DropLegacySkillRecoveryRequest.fromBuffer(value),
        ($0.DropLegacySkillRecoveryResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RecoverFromKeyLossRequest,
            $0.RecoverFromKeyLossResponse>(
        'RecoverFromKeyLoss',
        recoverFromKeyLoss_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RecoverFromKeyLossRequest.fromBuffer(value),
        ($0.RecoverFromKeyLossResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.RetireDatabaseRequest,
            $0.RetireDatabaseResponse>(
        'RetireDatabase',
        retireDatabase_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.RetireDatabaseRequest.fromBuffer(value),
        ($0.RetireDatabaseResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.CreateManagedBackupRequest,
            $0.CreateManagedBackupResponse>(
        'CreateManagedBackup',
        createManagedBackup_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.CreateManagedBackupRequest.fromBuffer(value),
        ($0.CreateManagedBackupResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DestroyPlaintextPredecessorsRequest,
            $0.DestroyPlaintextPredecessorsResponse>(
        'DestroyPlaintextPredecessors',
        destroyPlaintextPredecessors_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.DestroyPlaintextPredecessorsRequest.fromBuffer(value),
        ($0.DestroyPlaintextPredecessorsResponse value) =>
            value.writeToBuffer()));
  }

  $async.Future<$0.DatabaseSecurityStatus> getDatabaseSecurityStatus_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetDatabaseSecurityStatusRequest> $request) async {
    return getDatabaseSecurityStatus($call, await $request);
  }

  $async.Future<$0.DatabaseSecurityStatus> getDatabaseSecurityStatus(
      $grpc.ServiceCall call, $0.GetDatabaseSecurityStatusRequest request);

  $async.Future<$0.FetchWrapperResponse> fetchWrapper_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.FetchWrapperRequest> $request) async {
    return fetchWrapper($call, await $request);
  }

  $async.Future<$0.FetchWrapperResponse> fetchWrapper(
      $grpc.ServiceCall call, $0.FetchWrapperRequest request);

  $async.Future<$0.StoreWrapperResponse> storeWrapper_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.StoreWrapperRequest> $request) async {
    return storeWrapper($call, await $request);
  }

  $async.Future<$0.StoreWrapperResponse> storeWrapper(
      $grpc.ServiceCall call, $0.StoreWrapperRequest request);

  $async.Future<$0.UnlockDatabaseResponse> unlockDatabase_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.UnlockDatabaseRequest> $request) async {
    return unlockDatabase($call, await $request);
  }

  $async.Future<$0.UnlockDatabaseResponse> unlockDatabase(
      $grpc.ServiceCall call, $0.UnlockDatabaseRequest request);

  $async.Future<$0.StartEncryptionMigrationResponse>
      startEncryptionMigration_Pre($grpc.ServiceCall $call,
          $async.Future<$0.StartEncryptionMigrationRequest> $request) async {
    return startEncryptionMigration($call, await $request);
  }

  $async.Future<$0.StartEncryptionMigrationResponse> startEncryptionMigration(
      $grpc.ServiceCall call, $0.StartEncryptionMigrationRequest request);

  $async.Future<$0.CancelEncryptionMigrationResponse>
      cancelEncryptionMigration_Pre($grpc.ServiceCall $call,
          $async.Future<$0.CancelEncryptionMigrationRequest> $request) async {
    return cancelEncryptionMigration($call, await $request);
  }

  $async.Future<$0.CancelEncryptionMigrationResponse> cancelEncryptionMigration(
      $grpc.ServiceCall call, $0.CancelEncryptionMigrationRequest request);

  $async.Future<$0.GetArtifactInventoryResponse> getArtifactInventory_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.GetArtifactInventoryRequest> $request) async {
    return getArtifactInventory($call, await $request);
  }

  $async.Future<$0.GetArtifactInventoryResponse> getArtifactInventory(
      $grpc.ServiceCall call, $0.GetArtifactInventoryRequest request);

  $async.Future<$0.DropLegacySkillRecoveryResponse> dropLegacySkillRecovery_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.DropLegacySkillRecoveryRequest> $request) async {
    return dropLegacySkillRecovery($call, await $request);
  }

  $async.Future<$0.DropLegacySkillRecoveryResponse> dropLegacySkillRecovery(
      $grpc.ServiceCall call, $0.DropLegacySkillRecoveryRequest request);

  $async.Future<$0.RecoverFromKeyLossResponse> recoverFromKeyLoss_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RecoverFromKeyLossRequest> $request) async {
    return recoverFromKeyLoss($call, await $request);
  }

  $async.Future<$0.RecoverFromKeyLossResponse> recoverFromKeyLoss(
      $grpc.ServiceCall call, $0.RecoverFromKeyLossRequest request);

  $async.Future<$0.RetireDatabaseResponse> retireDatabase_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.RetireDatabaseRequest> $request) async {
    return retireDatabase($call, await $request);
  }

  $async.Future<$0.RetireDatabaseResponse> retireDatabase(
      $grpc.ServiceCall call, $0.RetireDatabaseRequest request);

  $async.Future<$0.CreateManagedBackupResponse> createManagedBackup_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.CreateManagedBackupRequest> $request) async {
    return createManagedBackup($call, await $request);
  }

  $async.Future<$0.CreateManagedBackupResponse> createManagedBackup(
      $grpc.ServiceCall call, $0.CreateManagedBackupRequest request);

  $async.Future<$0.DestroyPlaintextPredecessorsResponse>
      destroyPlaintextPredecessors_Pre(
          $grpc.ServiceCall $call,
          $async.Future<$0.DestroyPlaintextPredecessorsRequest>
              $request) async {
    return destroyPlaintextPredecessors($call, await $request);
  }

  $async.Future<$0.DestroyPlaintextPredecessorsResponse>
      destroyPlaintextPredecessors($grpc.ServiceCall call,
          $0.DestroyPlaintextPredecessorsRequest request);
}
