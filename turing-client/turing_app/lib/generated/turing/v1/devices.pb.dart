// This is a generated file - do not edit.
//
// Generated from turing/v1/devices.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as $1;

import 'devices.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'devices.pbenum.dart';

/// One paired device's public identity and lifecycle metadata. Never carries
/// bearer tokens, token hashes, or pairing secrets.
class DeviceRecord extends $pb.GeneratedMessage {
  factory DeviceRecord({
    $core.String? deviceId,
    $core.String? displayName,
    $core.String? publicKeyFingerprint,
    $core.List<$core.int>? publicKey,
    $core.Iterable<DeviceScope>? scopes,
    DeviceStatus? status,
    $1.Timestamp? createdAt,
    $1.Timestamp? lastSeenAt,
    $1.Timestamp? revokedAt,
    $core.String? revokedReason,
  }) {
    final result = DeviceRecord._();
    if (deviceId != null) result.deviceId = deviceId;
    if (displayName != null) result.displayName = displayName;
    if (publicKeyFingerprint != null)
      result.publicKeyFingerprint = publicKeyFingerprint;
    if (publicKey != null) result.publicKey = publicKey;
    if (scopes != null) result.scopes.addAll(scopes);
    if (status != null) result.status = status;
    if (createdAt != null) result.createdAt = createdAt;
    if (lastSeenAt != null) result.lastSeenAt = lastSeenAt;
    if (revokedAt != null) result.revokedAt = revokedAt;
    if (revokedReason != null) result.revokedReason = revokedReason;
    return result;
  }

  DeviceRecord._();

  factory DeviceRecord.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeviceRecord()..mergeFromBuffer(data, registry);
  factory DeviceRecord.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeviceRecord()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeviceRecord',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeviceRecord.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'deviceId')
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOS(3, _omitFieldNames ? '' : 'publicKeyFingerprint')
    ..a<$core.List<$core.int>>(
        4, _omitFieldNames ? '' : 'publicKey', $pb.PbFieldType.OY)
    ..pc<DeviceScope>(5, _omitFieldNames ? '' : 'scopes', $pb.PbFieldType.KE,
        valueOf: DeviceScope.valueOf,
        enumValues: DeviceScope.values,
        defaultEnumValue: DeviceScope.DEVICE_SCOPE_UNSPECIFIED)
    ..aE<DeviceStatus>(6, _omitFieldNames ? '' : 'status',
        enumValues: DeviceStatus.values)
    ..aOM<$1.Timestamp>(7, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(8, _omitFieldNames ? '' : 'lastSeenAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(9, _omitFieldNames ? '' : 'revokedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOS(10, _omitFieldNames ? '' : 'revokedReason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeviceRecord clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeviceRecord copyWith(void Function(DeviceRecord) updates) =>
      super.copyWith((message) => updates(message as DeviceRecord))
          as DeviceRecord;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use DeviceRecord() / DeviceRecord.new instead')
  static DeviceRecord create() => DeviceRecord._();
  static $pb.GeneratedMessage $_createMessage() => DeviceRecord._();
  @$core.override
  DeviceRecord createEmptyInstance() => DeviceRecord._();
  @$core.pragma('dart2js:noInline')
  static DeviceRecord getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<DeviceRecord>(
          DeviceRecord.$_createMessage);
  static DeviceRecord? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get deviceId => $_getSZ(0);
  @$pb.TagNumber(1)
  set deviceId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDeviceId() => $_has(0);
  @$pb.TagNumber(1)
  void clearDeviceId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  /// Lowercase hex SHA-256 digest of the device's 32-byte Ed25519 public key.
  @$pb.TagNumber(3)
  $core.String get publicKeyFingerprint => $_getSZ(2);
  @$pb.TagNumber(3)
  set publicKeyFingerprint($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPublicKeyFingerprint() => $_has(2);
  @$pb.TagNumber(3)
  void clearPublicKeyFingerprint() => $_clearField(3);

  /// Raw 32-byte Ed25519 public key.
  @$pb.TagNumber(4)
  $core.List<$core.int> get publicKey => $_getN(3);
  @$pb.TagNumber(4)
  set publicKey($core.List<$core.int> value) => $_setBytes(3, value);
  @$pb.TagNumber(4)
  $core.bool hasPublicKey() => $_has(3);
  @$pb.TagNumber(4)
  void clearPublicKey() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<DeviceScope> get scopes => $_getList(4);

  @$pb.TagNumber(6)
  DeviceStatus get status => $_getN(5);
  @$pb.TagNumber(6)
  set status(DeviceStatus value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasStatus() => $_has(5);
  @$pb.TagNumber(6)
  void clearStatus() => $_clearField(6);

  @$pb.TagNumber(7)
  $1.Timestamp get createdAt => $_getN(6);
  @$pb.TagNumber(7)
  set createdAt($1.Timestamp value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasCreatedAt() => $_has(6);
  @$pb.TagNumber(7)
  void clearCreatedAt() => $_clearField(7);
  @$pb.TagNumber(7)
  $1.Timestamp ensureCreatedAt() => $_ensure(6);

  @$pb.TagNumber(8)
  $1.Timestamp get lastSeenAt => $_getN(7);
  @$pb.TagNumber(8)
  set lastSeenAt($1.Timestamp value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasLastSeenAt() => $_has(7);
  @$pb.TagNumber(8)
  void clearLastSeenAt() => $_clearField(8);
  @$pb.TagNumber(8)
  $1.Timestamp ensureLastSeenAt() => $_ensure(7);

  @$pb.TagNumber(9)
  $1.Timestamp get revokedAt => $_getN(8);
  @$pb.TagNumber(9)
  set revokedAt($1.Timestamp value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasRevokedAt() => $_has(8);
  @$pb.TagNumber(9)
  void clearRevokedAt() => $_clearField(9);
  @$pb.TagNumber(9)
  $1.Timestamp ensureRevokedAt() => $_ensure(8);

  @$pb.TagNumber(10)
  $core.String get revokedReason => $_getSZ(9);
  @$pb.TagNumber(10)
  set revokedReason($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasRevokedReason() => $_has(9);
  @$pb.TagNumber(10)
  void clearRevokedReason() => $_clearField(10);
}

class CreatePairingChallengeRequest extends $pb.GeneratedMessage {
  factory CreatePairingChallengeRequest({
    $core.String? displayName,
    $core.Iterable<DeviceScope>? scopes,
    $core.int? ttlSeconds,
  }) {
    final result = CreatePairingChallengeRequest._();
    if (displayName != null) result.displayName = displayName;
    if (scopes != null) result.scopes.addAll(scopes);
    if (ttlSeconds != null) result.ttlSeconds = ttlSeconds;
    return result;
  }

  CreatePairingChallengeRequest._();

  factory CreatePairingChallengeRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreatePairingChallengeRequest()..mergeFromBuffer(data, registry);
  factory CreatePairingChallengeRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreatePairingChallengeRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreatePairingChallengeRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CreatePairingChallengeRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'displayName')
    ..pc<DeviceScope>(2, _omitFieldNames ? '' : 'scopes', $pb.PbFieldType.KE,
        valueOf: DeviceScope.valueOf,
        enumValues: DeviceScope.values,
        defaultEnumValue: DeviceScope.DEVICE_SCOPE_UNSPECIFIED)
    ..aI(3, _omitFieldNames ? '' : 'ttlSeconds')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreatePairingChallengeRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreatePairingChallengeRequest copyWith(
          void Function(CreatePairingChallengeRequest) updates) =>
      super.copyWith(
              (message) => updates(message as CreatePairingChallengeRequest))
          as CreatePairingChallengeRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CreatePairingChallengeRequest() / CreatePairingChallengeRequest.new instead')
  static CreatePairingChallengeRequest create() =>
      CreatePairingChallengeRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      CreatePairingChallengeRequest._();
  @$core.override
  CreatePairingChallengeRequest createEmptyInstance() =>
      CreatePairingChallengeRequest._();
  @$core.pragma('dart2js:noInline')
  static CreatePairingChallengeRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreatePairingChallengeRequest>(
          CreatePairingChallengeRequest.$_createMessage);
  static CreatePairingChallengeRequest? _defaultInstance;

  /// Optional suggested display name for the device being paired.
  @$pb.TagNumber(1)
  $core.String get displayName => $_getSZ(0);
  @$pb.TagNumber(1)
  set displayName($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDisplayName() => $_has(0);
  @$pb.TagNumber(1)
  void clearDisplayName() => $_clearField(1);

  /// Scopes granted upon pairing completion. When empty, defaults to
  /// READ, CHAT, and APPROVALS (omitting WORKSPACE and DEVICES_MANAGE).
  @$pb.TagNumber(2)
  $pb.PbList<DeviceScope> get scopes => $_getList(1);

  /// Optional challenge lifetime in seconds (bounded to 30..900, default 300).
  @$pb.TagNumber(3)
  $core.int get ttlSeconds => $_getIZ(2);
  @$pb.TagNumber(3)
  set ttlSeconds($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTtlSeconds() => $_has(2);
  @$pb.TagNumber(3)
  void clearTtlSeconds() => $_clearField(3);
}

class CreatePairingChallengeResponse extends $pb.GeneratedMessage {
  factory CreatePairingChallengeResponse({
    $core.String? challengeId,
    $core.String? pairingCode,
    $core.List<$core.int>? challengeNonce,
    $core.String? displayName,
    $core.Iterable<DeviceScope>? scopes,
    $1.Timestamp? expiresAt,
  }) {
    final result = CreatePairingChallengeResponse._();
    if (challengeId != null) result.challengeId = challengeId;
    if (pairingCode != null) result.pairingCode = pairingCode;
    if (challengeNonce != null) result.challengeNonce = challengeNonce;
    if (displayName != null) result.displayName = displayName;
    if (scopes != null) result.scopes.addAll(scopes);
    if (expiresAt != null) result.expiresAt = expiresAt;
    return result;
  }

  CreatePairingChallengeResponse._();

  factory CreatePairingChallengeResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreatePairingChallengeResponse()..mergeFromBuffer(data, registry);
  factory CreatePairingChallengeResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreatePairingChallengeResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreatePairingChallengeResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CreatePairingChallengeResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'challengeId')
    ..aOS(2, _omitFieldNames ? '' : 'pairingCode')
    ..a<$core.List<$core.int>>(
        3, _omitFieldNames ? '' : 'challengeNonce', $pb.PbFieldType.OY)
    ..aOS(4, _omitFieldNames ? '' : 'displayName')
    ..pc<DeviceScope>(5, _omitFieldNames ? '' : 'scopes', $pb.PbFieldType.KE,
        valueOf: DeviceScope.valueOf,
        enumValues: DeviceScope.values,
        defaultEnumValue: DeviceScope.DEVICE_SCOPE_UNSPECIFIED)
    ..aOM<$1.Timestamp>(6, _omitFieldNames ? '' : 'expiresAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreatePairingChallengeResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreatePairingChallengeResponse copyWith(
          void Function(CreatePairingChallengeResponse) updates) =>
      super.copyWith(
              (message) => updates(message as CreatePairingChallengeResponse))
          as CreatePairingChallengeResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CreatePairingChallengeResponse() / CreatePairingChallengeResponse.new instead')
  static CreatePairingChallengeResponse create() =>
      CreatePairingChallengeResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      CreatePairingChallengeResponse._();
  @$core.override
  CreatePairingChallengeResponse createEmptyInstance() =>
      CreatePairingChallengeResponse._();
  @$core.pragma('dart2js:noInline')
  static CreatePairingChallengeResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreatePairingChallengeResponse>(
          CreatePairingChallengeResponse.$_createMessage);
  static CreatePairingChallengeResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get challengeId => $_getSZ(0);
  @$pb.TagNumber(1)
  set challengeId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasChallengeId() => $_has(0);
  @$pb.TagNumber(1)
  void clearChallengeId() => $_clearField(1);

  /// High-entropy one-time pairing secret shown once for out-of-band transfer.
  /// Stored server-side only as its SHA-256 digest.
  @$pb.TagNumber(2)
  $core.String get pairingCode => $_getSZ(1);
  @$pb.TagNumber(2)
  set pairingCode($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPairingCode() => $_has(1);
  @$pb.TagNumber(2)
  void clearPairingCode() => $_clearField(2);

  /// Random 32-byte nonce signed by the device's Ed25519 private key in
  /// CompletePairing.
  @$pb.TagNumber(3)
  $core.List<$core.int> get challengeNonce => $_getN(2);
  @$pb.TagNumber(3)
  set challengeNonce($core.List<$core.int> value) => $_setBytes(2, value);
  @$pb.TagNumber(3)
  $core.bool hasChallengeNonce() => $_has(2);
  @$pb.TagNumber(3)
  void clearChallengeNonce() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get displayName => $_getSZ(3);
  @$pb.TagNumber(4)
  set displayName($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasDisplayName() => $_has(3);
  @$pb.TagNumber(4)
  void clearDisplayName() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<DeviceScope> get scopes => $_getList(4);

  @$pb.TagNumber(6)
  $1.Timestamp get expiresAt => $_getN(5);
  @$pb.TagNumber(6)
  set expiresAt($1.Timestamp value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasExpiresAt() => $_has(5);
  @$pb.TagNumber(6)
  void clearExpiresAt() => $_clearField(6);
  @$pb.TagNumber(6)
  $1.Timestamp ensureExpiresAt() => $_ensure(5);
}

class CompletePairingRequest extends $pb.GeneratedMessage {
  factory CompletePairingRequest({
    $core.String? challengeId,
    $core.String? pairingCode,
    $core.String? displayName,
    $core.List<$core.int>? publicKey,
    $core.List<$core.int>? signature,
  }) {
    final result = CompletePairingRequest._();
    if (challengeId != null) result.challengeId = challengeId;
    if (pairingCode != null) result.pairingCode = pairingCode;
    if (displayName != null) result.displayName = displayName;
    if (publicKey != null) result.publicKey = publicKey;
    if (signature != null) result.signature = signature;
    return result;
  }

  CompletePairingRequest._();

  factory CompletePairingRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CompletePairingRequest()..mergeFromBuffer(data, registry);
  factory CompletePairingRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CompletePairingRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CompletePairingRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CompletePairingRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'challengeId')
    ..aOS(2, _omitFieldNames ? '' : 'pairingCode')
    ..aOS(3, _omitFieldNames ? '' : 'displayName')
    ..a<$core.List<$core.int>>(
        4, _omitFieldNames ? '' : 'publicKey', $pb.PbFieldType.OY)
    ..a<$core.List<$core.int>>(
        5, _omitFieldNames ? '' : 'signature', $pb.PbFieldType.OY)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CompletePairingRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CompletePairingRequest copyWith(
          void Function(CompletePairingRequest) updates) =>
      super.copyWith((message) => updates(message as CompletePairingRequest))
          as CompletePairingRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CompletePairingRequest() / CompletePairingRequest.new instead')
  static CompletePairingRequest create() => CompletePairingRequest._();
  static $pb.GeneratedMessage $_createMessage() => CompletePairingRequest._();
  @$core.override
  CompletePairingRequest createEmptyInstance() => CompletePairingRequest._();
  @$core.pragma('dart2js:noInline')
  static CompletePairingRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CompletePairingRequest>(
          CompletePairingRequest.$_createMessage);
  static CompletePairingRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get challengeId => $_getSZ(0);
  @$pb.TagNumber(1)
  set challengeId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasChallengeId() => $_has(0);
  @$pb.TagNumber(1)
  void clearChallengeId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get pairingCode => $_getSZ(1);
  @$pb.TagNumber(2)
  set pairingCode($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPairingCode() => $_has(1);
  @$pb.TagNumber(2)
  void clearPairingCode() => $_clearField(2);

  /// Device-proposed display name, used only when the owner left the pairing
  /// challenge's display_name blank. Required if the challenge had no name.
  @$pb.TagNumber(3)
  $core.String get displayName => $_getSZ(2);
  @$pb.TagNumber(3)
  set displayName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDisplayName() => $_has(2);
  @$pb.TagNumber(3)
  void clearDisplayName() => $_clearField(3);

  /// Raw 32-byte Ed25519 public key.
  @$pb.TagNumber(4)
  $core.List<$core.int> get publicKey => $_getN(3);
  @$pb.TagNumber(4)
  set publicKey($core.List<$core.int> value) => $_setBytes(3, value);
  @$pb.TagNumber(4)
  $core.bool hasPublicKey() => $_has(3);
  @$pb.TagNumber(4)
  void clearPublicKey() => $_clearField(4);

  /// Raw 64-byte Ed25519 signature over the domain-separated pairing transcript.
  @$pb.TagNumber(5)
  $core.List<$core.int> get signature => $_getN(4);
  @$pb.TagNumber(5)
  set signature($core.List<$core.int> value) => $_setBytes(4, value);
  @$pb.TagNumber(5)
  $core.bool hasSignature() => $_has(4);
  @$pb.TagNumber(5)
  void clearSignature() => $_clearField(5);
}

class CompletePairingResponse extends $pb.GeneratedMessage {
  factory CompletePairingResponse({
    DeviceRecord? device,
    $core.String? accessToken,
    $1.Timestamp? tokenExpiresAt,
    $core.String? tokenId,
  }) {
    final result = CompletePairingResponse._();
    if (device != null) result.device = device;
    if (accessToken != null) result.accessToken = accessToken;
    if (tokenExpiresAt != null) result.tokenExpiresAt = tokenExpiresAt;
    if (tokenId != null) result.tokenId = tokenId;
    return result;
  }

  CompletePairingResponse._();

  factory CompletePairingResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CompletePairingResponse()..mergeFromBuffer(data, registry);
  factory CompletePairingResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CompletePairingResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CompletePairingResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CompletePairingResponse.$_createMessage)
    ..aOM<DeviceRecord>(1, _omitFieldNames ? '' : 'device',
        subBuilder: DeviceRecord.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'accessToken')
    ..aOM<$1.Timestamp>(3, _omitFieldNames ? '' : 'tokenExpiresAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOS(4, _omitFieldNames ? '' : 'tokenId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CompletePairingResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CompletePairingResponse copyWith(
          void Function(CompletePairingResponse) updates) =>
      super.copyWith((message) => updates(message as CompletePairingResponse))
          as CompletePairingResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CompletePairingResponse() / CompletePairingResponse.new instead')
  static CompletePairingResponse create() => CompletePairingResponse._();
  static $pb.GeneratedMessage $_createMessage() => CompletePairingResponse._();
  @$core.override
  CompletePairingResponse createEmptyInstance() => CompletePairingResponse._();
  @$core.pragma('dart2js:noInline')
  static CompletePairingResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CompletePairingResponse>(
          CompletePairingResponse.$_createMessage);
  static CompletePairingResponse? _defaultInstance;

  @$pb.TagNumber(1)
  DeviceRecord get device => $_getN(0);
  @$pb.TagNumber(1)
  set device(DeviceRecord value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDevice() => $_has(0);
  @$pb.TagNumber(1)
  void clearDevice() => $_clearField(1);
  @$pb.TagNumber(1)
  DeviceRecord ensureDevice() => $_ensure(0);

  /// Short-lived scoped bearer credential ("tdt_..."). Returned once; stored
  /// server-side only as its SHA-256 digest.
  @$pb.TagNumber(2)
  $core.String get accessToken => $_getSZ(1);
  @$pb.TagNumber(2)
  set accessToken($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAccessToken() => $_has(1);
  @$pb.TagNumber(2)
  void clearAccessToken() => $_clearField(2);

  @$pb.TagNumber(3)
  $1.Timestamp get tokenExpiresAt => $_getN(2);
  @$pb.TagNumber(3)
  set tokenExpiresAt($1.Timestamp value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasTokenExpiresAt() => $_has(2);
  @$pb.TagNumber(3)
  void clearTokenExpiresAt() => $_clearField(3);
  @$pb.TagNumber(3)
  $1.Timestamp ensureTokenExpiresAt() => $_ensure(2);

  @$pb.TagNumber(4)
  $core.String get tokenId => $_getSZ(3);
  @$pb.TagNumber(4)
  set tokenId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTokenId() => $_has(3);
  @$pb.TagNumber(4)
  void clearTokenId() => $_clearField(4);
}

class RequestTokenRefreshChallengeRequest extends $pb.GeneratedMessage {
  factory RequestTokenRefreshChallengeRequest({
    $core.String? deviceId,
  }) {
    final result = RequestTokenRefreshChallengeRequest._();
    if (deviceId != null) result.deviceId = deviceId;
    return result;
  }

  RequestTokenRefreshChallengeRequest._();

  factory RequestTokenRefreshChallengeRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RequestTokenRefreshChallengeRequest()..mergeFromBuffer(data, registry);
  factory RequestTokenRefreshChallengeRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RequestTokenRefreshChallengeRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RequestTokenRefreshChallengeRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RequestTokenRefreshChallengeRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'deviceId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RequestTokenRefreshChallengeRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RequestTokenRefreshChallengeRequest copyWith(
          void Function(RequestTokenRefreshChallengeRequest) updates) =>
      super.copyWith((message) =>
              updates(message as RequestTokenRefreshChallengeRequest))
          as RequestTokenRefreshChallengeRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RequestTokenRefreshChallengeRequest() / RequestTokenRefreshChallengeRequest.new instead')
  static RequestTokenRefreshChallengeRequest create() =>
      RequestTokenRefreshChallengeRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RequestTokenRefreshChallengeRequest._();
  @$core.override
  RequestTokenRefreshChallengeRequest createEmptyInstance() =>
      RequestTokenRefreshChallengeRequest._();
  @$core.pragma('dart2js:noInline')
  static RequestTokenRefreshChallengeRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              RequestTokenRefreshChallengeRequest>(
          RequestTokenRefreshChallengeRequest.$_createMessage);
  static RequestTokenRefreshChallengeRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get deviceId => $_getSZ(0);
  @$pb.TagNumber(1)
  set deviceId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDeviceId() => $_has(0);
  @$pb.TagNumber(1)
  void clearDeviceId() => $_clearField(1);
}

class RequestTokenRefreshChallengeResponse extends $pb.GeneratedMessage {
  factory RequestTokenRefreshChallengeResponse({
    $core.String? challengeId,
    $core.List<$core.int>? challengeNonce,
    $1.Timestamp? expiresAt,
  }) {
    final result = RequestTokenRefreshChallengeResponse._();
    if (challengeId != null) result.challengeId = challengeId;
    if (challengeNonce != null) result.challengeNonce = challengeNonce;
    if (expiresAt != null) result.expiresAt = expiresAt;
    return result;
  }

  RequestTokenRefreshChallengeResponse._();

  factory RequestTokenRefreshChallengeResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RequestTokenRefreshChallengeResponse()..mergeFromBuffer(data, registry);
  factory RequestTokenRefreshChallengeResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RequestTokenRefreshChallengeResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RequestTokenRefreshChallengeResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RequestTokenRefreshChallengeResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'challengeId')
    ..a<$core.List<$core.int>>(
        2, _omitFieldNames ? '' : 'challengeNonce', $pb.PbFieldType.OY)
    ..aOM<$1.Timestamp>(3, _omitFieldNames ? '' : 'expiresAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RequestTokenRefreshChallengeResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RequestTokenRefreshChallengeResponse copyWith(
          void Function(RequestTokenRefreshChallengeResponse) updates) =>
      super.copyWith((message) =>
              updates(message as RequestTokenRefreshChallengeResponse))
          as RequestTokenRefreshChallengeResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RequestTokenRefreshChallengeResponse() / RequestTokenRefreshChallengeResponse.new instead')
  static RequestTokenRefreshChallengeResponse create() =>
      RequestTokenRefreshChallengeResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      RequestTokenRefreshChallengeResponse._();
  @$core.override
  RequestTokenRefreshChallengeResponse createEmptyInstance() =>
      RequestTokenRefreshChallengeResponse._();
  @$core.pragma('dart2js:noInline')
  static RequestTokenRefreshChallengeResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              RequestTokenRefreshChallengeResponse>(
          RequestTokenRefreshChallengeResponse.$_createMessage);
  static RequestTokenRefreshChallengeResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get challengeId => $_getSZ(0);
  @$pb.TagNumber(1)
  set challengeId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasChallengeId() => $_has(0);
  @$pb.TagNumber(1)
  void clearChallengeId() => $_clearField(1);

  /// Random 32-byte nonce signed by the device's registered Ed25519 private key
  /// in RefreshDeviceToken.
  @$pb.TagNumber(2)
  $core.List<$core.int> get challengeNonce => $_getN(1);
  @$pb.TagNumber(2)
  set challengeNonce($core.List<$core.int> value) => $_setBytes(1, value);
  @$pb.TagNumber(2)
  $core.bool hasChallengeNonce() => $_has(1);
  @$pb.TagNumber(2)
  void clearChallengeNonce() => $_clearField(2);

  @$pb.TagNumber(3)
  $1.Timestamp get expiresAt => $_getN(2);
  @$pb.TagNumber(3)
  set expiresAt($1.Timestamp value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasExpiresAt() => $_has(2);
  @$pb.TagNumber(3)
  void clearExpiresAt() => $_clearField(3);
  @$pb.TagNumber(3)
  $1.Timestamp ensureExpiresAt() => $_ensure(2);
}

class RefreshDeviceTokenRequest extends $pb.GeneratedMessage {
  factory RefreshDeviceTokenRequest({
    $core.String? deviceId,
    $core.String? challengeId,
    $core.List<$core.int>? signature,
    $core.bool? revokePreviousTokens,
  }) {
    final result = RefreshDeviceTokenRequest._();
    if (deviceId != null) result.deviceId = deviceId;
    if (challengeId != null) result.challengeId = challengeId;
    if (signature != null) result.signature = signature;
    if (revokePreviousTokens != null)
      result.revokePreviousTokens = revokePreviousTokens;
    return result;
  }

  RefreshDeviceTokenRequest._();

  factory RefreshDeviceTokenRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RefreshDeviceTokenRequest()..mergeFromBuffer(data, registry);
  factory RefreshDeviceTokenRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RefreshDeviceTokenRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RefreshDeviceTokenRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RefreshDeviceTokenRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'deviceId')
    ..aOS(2, _omitFieldNames ? '' : 'challengeId')
    ..a<$core.List<$core.int>>(
        3, _omitFieldNames ? '' : 'signature', $pb.PbFieldType.OY)
    ..aOB(4, _omitFieldNames ? '' : 'revokePreviousTokens')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RefreshDeviceTokenRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RefreshDeviceTokenRequest copyWith(
          void Function(RefreshDeviceTokenRequest) updates) =>
      super.copyWith((message) => updates(message as RefreshDeviceTokenRequest))
          as RefreshDeviceTokenRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RefreshDeviceTokenRequest() / RefreshDeviceTokenRequest.new instead')
  static RefreshDeviceTokenRequest create() => RefreshDeviceTokenRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RefreshDeviceTokenRequest._();
  @$core.override
  RefreshDeviceTokenRequest createEmptyInstance() =>
      RefreshDeviceTokenRequest._();
  @$core.pragma('dart2js:noInline')
  static RefreshDeviceTokenRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RefreshDeviceTokenRequest>(
          RefreshDeviceTokenRequest.$_createMessage);
  static RefreshDeviceTokenRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get deviceId => $_getSZ(0);
  @$pb.TagNumber(1)
  set deviceId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDeviceId() => $_has(0);
  @$pb.TagNumber(1)
  void clearDeviceId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get challengeId => $_getSZ(1);
  @$pb.TagNumber(2)
  set challengeId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasChallengeId() => $_has(1);
  @$pb.TagNumber(2)
  void clearChallengeId() => $_clearField(2);

  /// Raw 64-byte Ed25519 signature over the domain-separated refresh transcript.
  @$pb.TagNumber(3)
  $core.List<$core.int> get signature => $_getN(2);
  @$pb.TagNumber(3)
  set signature($core.List<$core.int> value) => $_setBytes(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSignature() => $_has(2);
  @$pb.TagNumber(3)
  void clearSignature() => $_clearField(3);

  /// When true, revokes every previously active token issued to this device
  /// atomically with minting the new token.
  @$pb.TagNumber(4)
  $core.bool get revokePreviousTokens => $_getBF(3);
  @$pb.TagNumber(4)
  set revokePreviousTokens($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRevokePreviousTokens() => $_has(3);
  @$pb.TagNumber(4)
  void clearRevokePreviousTokens() => $_clearField(4);
}

class RefreshDeviceTokenResponse extends $pb.GeneratedMessage {
  factory RefreshDeviceTokenResponse({
    $core.String? accessToken,
    $1.Timestamp? tokenExpiresAt,
    $core.String? tokenId,
    $core.Iterable<DeviceScope>? scopes,
  }) {
    final result = RefreshDeviceTokenResponse._();
    if (accessToken != null) result.accessToken = accessToken;
    if (tokenExpiresAt != null) result.tokenExpiresAt = tokenExpiresAt;
    if (tokenId != null) result.tokenId = tokenId;
    if (scopes != null) result.scopes.addAll(scopes);
    return result;
  }

  RefreshDeviceTokenResponse._();

  factory RefreshDeviceTokenResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RefreshDeviceTokenResponse()..mergeFromBuffer(data, registry);
  factory RefreshDeviceTokenResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RefreshDeviceTokenResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RefreshDeviceTokenResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RefreshDeviceTokenResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'accessToken')
    ..aOM<$1.Timestamp>(2, _omitFieldNames ? '' : 'tokenExpiresAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOS(3, _omitFieldNames ? '' : 'tokenId')
    ..pc<DeviceScope>(4, _omitFieldNames ? '' : 'scopes', $pb.PbFieldType.KE,
        valueOf: DeviceScope.valueOf,
        enumValues: DeviceScope.values,
        defaultEnumValue: DeviceScope.DEVICE_SCOPE_UNSPECIFIED)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RefreshDeviceTokenResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RefreshDeviceTokenResponse copyWith(
          void Function(RefreshDeviceTokenResponse) updates) =>
      super.copyWith(
              (message) => updates(message as RefreshDeviceTokenResponse))
          as RefreshDeviceTokenResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RefreshDeviceTokenResponse() / RefreshDeviceTokenResponse.new instead')
  static RefreshDeviceTokenResponse create() => RefreshDeviceTokenResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      RefreshDeviceTokenResponse._();
  @$core.override
  RefreshDeviceTokenResponse createEmptyInstance() =>
      RefreshDeviceTokenResponse._();
  @$core.pragma('dart2js:noInline')
  static RefreshDeviceTokenResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RefreshDeviceTokenResponse>(
          RefreshDeviceTokenResponse.$_createMessage);
  static RefreshDeviceTokenResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get accessToken => $_getSZ(0);
  @$pb.TagNumber(1)
  set accessToken($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAccessToken() => $_has(0);
  @$pb.TagNumber(1)
  void clearAccessToken() => $_clearField(1);

  @$pb.TagNumber(2)
  $1.Timestamp get tokenExpiresAt => $_getN(1);
  @$pb.TagNumber(2)
  set tokenExpiresAt($1.Timestamp value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasTokenExpiresAt() => $_has(1);
  @$pb.TagNumber(2)
  void clearTokenExpiresAt() => $_clearField(2);
  @$pb.TagNumber(2)
  $1.Timestamp ensureTokenExpiresAt() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.String get tokenId => $_getSZ(2);
  @$pb.TagNumber(3)
  set tokenId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTokenId() => $_has(2);
  @$pb.TagNumber(3)
  void clearTokenId() => $_clearField(3);

  @$pb.TagNumber(4)
  $pb.PbList<DeviceScope> get scopes => $_getList(3);
}

class ListDevicesRequest extends $pb.GeneratedMessage {
  factory ListDevicesRequest({
    $core.bool? includeRevoked,
  }) {
    final result = ListDevicesRequest._();
    if (includeRevoked != null) result.includeRevoked = includeRevoked;
    return result;
  }

  ListDevicesRequest._();

  factory ListDevicesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListDevicesRequest()..mergeFromBuffer(data, registry);
  factory ListDevicesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListDevicesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListDevicesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListDevicesRequest.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'includeRevoked')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListDevicesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListDevicesRequest copyWith(void Function(ListDevicesRequest) updates) =>
      super.copyWith((message) => updates(message as ListDevicesRequest))
          as ListDevicesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ListDevicesRequest() / ListDevicesRequest.new instead')
  static ListDevicesRequest create() => ListDevicesRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListDevicesRequest._();
  @$core.override
  ListDevicesRequest createEmptyInstance() => ListDevicesRequest._();
  @$core.pragma('dart2js:noInline')
  static ListDevicesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListDevicesRequest>(
          ListDevicesRequest.$_createMessage);
  static ListDevicesRequest? _defaultInstance;

  /// When true, includes revoked devices alongside active ones.
  @$pb.TagNumber(1)
  $core.bool get includeRevoked => $_getBF(0);
  @$pb.TagNumber(1)
  set includeRevoked($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasIncludeRevoked() => $_has(0);
  @$pb.TagNumber(1)
  void clearIncludeRevoked() => $_clearField(1);
}

class ListDevicesResponse extends $pb.GeneratedMessage {
  factory ListDevicesResponse({
    $core.Iterable<DeviceRecord>? devices,
  }) {
    final result = ListDevicesResponse._();
    if (devices != null) result.devices.addAll(devices);
    return result;
  }

  ListDevicesResponse._();

  factory ListDevicesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListDevicesResponse()..mergeFromBuffer(data, registry);
  factory ListDevicesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListDevicesResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListDevicesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListDevicesResponse.$_createMessage)
    ..pPM<DeviceRecord>(1, _omitFieldNames ? '' : 'devices',
        subBuilder: DeviceRecord.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListDevicesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListDevicesResponse copyWith(void Function(ListDevicesResponse) updates) =>
      super.copyWith((message) => updates(message as ListDevicesResponse))
          as ListDevicesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use ListDevicesResponse() / ListDevicesResponse.new instead')
  static ListDevicesResponse create() => ListDevicesResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListDevicesResponse._();
  @$core.override
  ListDevicesResponse createEmptyInstance() => ListDevicesResponse._();
  @$core.pragma('dart2js:noInline')
  static ListDevicesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListDevicesResponse>(
          ListDevicesResponse.$_createMessage);
  static ListDevicesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<DeviceRecord> get devices => $_getList(0);
}

class RevokeDeviceRequest extends $pb.GeneratedMessage {
  factory RevokeDeviceRequest({
    $core.String? deviceId,
    $core.String? reason,
  }) {
    final result = RevokeDeviceRequest._();
    if (deviceId != null) result.deviceId = deviceId;
    if (reason != null) result.reason = reason;
    return result;
  }

  RevokeDeviceRequest._();

  factory RevokeDeviceRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeDeviceRequest()..mergeFromBuffer(data, registry);
  factory RevokeDeviceRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeDeviceRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevokeDeviceRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RevokeDeviceRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'deviceId')
    ..aOS(2, _omitFieldNames ? '' : 'reason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeDeviceRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeDeviceRequest copyWith(void Function(RevokeDeviceRequest) updates) =>
      super.copyWith((message) => updates(message as RevokeDeviceRequest))
          as RevokeDeviceRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use RevokeDeviceRequest() / RevokeDeviceRequest.new instead')
  static RevokeDeviceRequest create() => RevokeDeviceRequest._();
  static $pb.GeneratedMessage $_createMessage() => RevokeDeviceRequest._();
  @$core.override
  RevokeDeviceRequest createEmptyInstance() => RevokeDeviceRequest._();
  @$core.pragma('dart2js:noInline')
  static RevokeDeviceRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RevokeDeviceRequest>(
          RevokeDeviceRequest.$_createMessage);
  static RevokeDeviceRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get deviceId => $_getSZ(0);
  @$pb.TagNumber(1)
  set deviceId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDeviceId() => $_has(0);
  @$pb.TagNumber(1)
  void clearDeviceId() => $_clearField(1);

  /// Optional operator-authored revocation reason (bounded to 256 bytes).
  @$pb.TagNumber(2)
  $core.String get reason => $_getSZ(1);
  @$pb.TagNumber(2)
  set reason($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasReason() => $_has(1);
  @$pb.TagNumber(2)
  void clearReason() => $_clearField(2);
}

class RevokeDeviceResponse extends $pb.GeneratedMessage {
  factory RevokeDeviceResponse({
    DeviceRecord? device,
  }) {
    final result = RevokeDeviceResponse._();
    if (device != null) result.device = device;
    return result;
  }

  RevokeDeviceResponse._();

  factory RevokeDeviceResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeDeviceResponse()..mergeFromBuffer(data, registry);
  factory RevokeDeviceResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeDeviceResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevokeDeviceResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RevokeDeviceResponse.$_createMessage)
    ..aOM<DeviceRecord>(1, _omitFieldNames ? '' : 'device',
        subBuilder: DeviceRecord.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeDeviceResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeDeviceResponse copyWith(void Function(RevokeDeviceResponse) updates) =>
      super.copyWith((message) => updates(message as RevokeDeviceResponse))
          as RevokeDeviceResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RevokeDeviceResponse() / RevokeDeviceResponse.new instead')
  static RevokeDeviceResponse create() => RevokeDeviceResponse._();
  static $pb.GeneratedMessage $_createMessage() => RevokeDeviceResponse._();
  @$core.override
  RevokeDeviceResponse createEmptyInstance() => RevokeDeviceResponse._();
  @$core.pragma('dart2js:noInline')
  static RevokeDeviceResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RevokeDeviceResponse>(
          RevokeDeviceResponse.$_createMessage);
  static RevokeDeviceResponse? _defaultInstance;

  @$pb.TagNumber(1)
  DeviceRecord get device => $_getN(0);
  @$pb.TagNumber(1)
  set device(DeviceRecord value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDevice() => $_has(0);
  @$pb.TagNumber(1)
  void clearDevice() => $_clearField(1);
  @$pb.TagNumber(1)
  DeviceRecord ensureDevice() => $_ensure(0);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
