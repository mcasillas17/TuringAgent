// This is a generated file - do not edit.
//
// Generated from turing/v1/channels.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as $1;

import 'channels.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'channels.pbenum.dart';

/// Exact owner-only direct-message binding metadata. Never carries raw tokens.
class ChannelBinding extends $pb.GeneratedMessage {
  factory ChannelBinding({
    $core.String? bindingId,
    ChannelPlatform? platform,
    $core.String? displayName,
    $core.String? workspaceId,
    $core.String? ownerUserId,
    $core.String? dmChannelId,
    $core.String? sessionId,
    $core.String? appTokenHint,
    $core.String? botTokenHint,
    $core.String? signingSecretHint,
    ChannelBindingStatus? status,
    $core.bool? allowPointerFallback,
    $core.bool? credentialsUnreadable,
    $1.Timestamp? consentGrantedAt,
    $1.Timestamp? revokedAt,
    $1.Timestamp? createdAt,
    $1.Timestamp? updatedAt,
  }) {
    final result = ChannelBinding._();
    if (bindingId != null) result.bindingId = bindingId;
    if (platform != null) result.platform = platform;
    if (displayName != null) result.displayName = displayName;
    if (workspaceId != null) result.workspaceId = workspaceId;
    if (ownerUserId != null) result.ownerUserId = ownerUserId;
    if (dmChannelId != null) result.dmChannelId = dmChannelId;
    if (sessionId != null) result.sessionId = sessionId;
    if (appTokenHint != null) result.appTokenHint = appTokenHint;
    if (botTokenHint != null) result.botTokenHint = botTokenHint;
    if (signingSecretHint != null) result.signingSecretHint = signingSecretHint;
    if (status != null) result.status = status;
    if (allowPointerFallback != null)
      result.allowPointerFallback = allowPointerFallback;
    if (credentialsUnreadable != null)
      result.credentialsUnreadable = credentialsUnreadable;
    if (consentGrantedAt != null) result.consentGrantedAt = consentGrantedAt;
    if (revokedAt != null) result.revokedAt = revokedAt;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    return result;
  }

  ChannelBinding._();

  factory ChannelBinding.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ChannelBinding()..mergeFromBuffer(data, registry);
  factory ChannelBinding.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ChannelBinding()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ChannelBinding',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ChannelBinding.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'bindingId')
    ..aE<ChannelPlatform>(2, _omitFieldNames ? '' : 'platform',
        enumValues: ChannelPlatform.values)
    ..aOS(3, _omitFieldNames ? '' : 'displayName')
    ..aOS(4, _omitFieldNames ? '' : 'workspaceId')
    ..aOS(5, _omitFieldNames ? '' : 'ownerUserId')
    ..aOS(6, _omitFieldNames ? '' : 'dmChannelId')
    ..aOS(7, _omitFieldNames ? '' : 'sessionId')
    ..aOS(8, _omitFieldNames ? '' : 'appTokenHint')
    ..aOS(9, _omitFieldNames ? '' : 'botTokenHint')
    ..aOS(10, _omitFieldNames ? '' : 'signingSecretHint')
    ..aE<ChannelBindingStatus>(11, _omitFieldNames ? '' : 'status',
        enumValues: ChannelBindingStatus.values)
    ..aOB(12, _omitFieldNames ? '' : 'allowPointerFallback')
    ..aOB(13, _omitFieldNames ? '' : 'credentialsUnreadable')
    ..aOM<$1.Timestamp>(14, _omitFieldNames ? '' : 'consentGrantedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(15, _omitFieldNames ? '' : 'revokedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(16, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(17, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ChannelBinding clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ChannelBinding copyWith(void Function(ChannelBinding) updates) =>
      super.copyWith((message) => updates(message as ChannelBinding))
          as ChannelBinding;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ChannelBinding() / ChannelBinding.new instead')
  static ChannelBinding create() => ChannelBinding._();
  static $pb.GeneratedMessage $_createMessage() => ChannelBinding._();
  @$core.override
  ChannelBinding createEmptyInstance() => ChannelBinding._();
  @$core.pragma('dart2js:noInline')
  static ChannelBinding getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ChannelBinding>(
          ChannelBinding.$_createMessage);
  static ChannelBinding? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get bindingId => $_getSZ(0);
  @$pb.TagNumber(1)
  set bindingId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasBindingId() => $_has(0);
  @$pb.TagNumber(1)
  void clearBindingId() => $_clearField(1);

  @$pb.TagNumber(2)
  ChannelPlatform get platform => $_getN(1);
  @$pb.TagNumber(2)
  set platform(ChannelPlatform value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPlatform() => $_has(1);
  @$pb.TagNumber(2)
  void clearPlatform() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get displayName => $_getSZ(2);
  @$pb.TagNumber(3)
  set displayName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDisplayName() => $_has(2);
  @$pb.TagNumber(3)
  void clearDisplayName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get workspaceId => $_getSZ(3);
  @$pb.TagNumber(4)
  set workspaceId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasWorkspaceId() => $_has(3);
  @$pb.TagNumber(4)
  void clearWorkspaceId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get ownerUserId => $_getSZ(4);
  @$pb.TagNumber(5)
  set ownerUserId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasOwnerUserId() => $_has(4);
  @$pb.TagNumber(5)
  void clearOwnerUserId() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get dmChannelId => $_getSZ(5);
  @$pb.TagNumber(6)
  set dmChannelId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasDmChannelId() => $_has(5);
  @$pb.TagNumber(6)
  void clearDmChannelId() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get sessionId => $_getSZ(6);
  @$pb.TagNumber(7)
  set sessionId($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasSessionId() => $_has(6);
  @$pb.TagNumber(7)
  void clearSessionId() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get appTokenHint => $_getSZ(7);
  @$pb.TagNumber(8)
  set appTokenHint($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasAppTokenHint() => $_has(7);
  @$pb.TagNumber(8)
  void clearAppTokenHint() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get botTokenHint => $_getSZ(8);
  @$pb.TagNumber(9)
  set botTokenHint($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasBotTokenHint() => $_has(8);
  @$pb.TagNumber(9)
  void clearBotTokenHint() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get signingSecretHint => $_getSZ(9);
  @$pb.TagNumber(10)
  set signingSecretHint($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasSigningSecretHint() => $_has(9);
  @$pb.TagNumber(10)
  void clearSigningSecretHint() => $_clearField(10);

  @$pb.TagNumber(11)
  ChannelBindingStatus get status => $_getN(10);
  @$pb.TagNumber(11)
  set status(ChannelBindingStatus value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasStatus() => $_has(10);
  @$pb.TagNumber(11)
  void clearStatus() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.bool get allowPointerFallback => $_getBF(11);
  @$pb.TagNumber(12)
  set allowPointerFallback($core.bool value) => $_setBool(11, value);
  @$pb.TagNumber(12)
  $core.bool hasAllowPointerFallback() => $_has(11);
  @$pb.TagNumber(12)
  void clearAllowPointerFallback() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.bool get credentialsUnreadable => $_getBF(12);
  @$pb.TagNumber(13)
  set credentialsUnreadable($core.bool value) => $_setBool(12, value);
  @$pb.TagNumber(13)
  $core.bool hasCredentialsUnreadable() => $_has(12);
  @$pb.TagNumber(13)
  void clearCredentialsUnreadable() => $_clearField(13);

  @$pb.TagNumber(14)
  $1.Timestamp get consentGrantedAt => $_getN(13);
  @$pb.TagNumber(14)
  set consentGrantedAt($1.Timestamp value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasConsentGrantedAt() => $_has(13);
  @$pb.TagNumber(14)
  void clearConsentGrantedAt() => $_clearField(14);
  @$pb.TagNumber(14)
  $1.Timestamp ensureConsentGrantedAt() => $_ensure(13);

  @$pb.TagNumber(15)
  $1.Timestamp get revokedAt => $_getN(14);
  @$pb.TagNumber(15)
  set revokedAt($1.Timestamp value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasRevokedAt() => $_has(14);
  @$pb.TagNumber(15)
  void clearRevokedAt() => $_clearField(15);
  @$pb.TagNumber(15)
  $1.Timestamp ensureRevokedAt() => $_ensure(14);

  @$pb.TagNumber(16)
  $1.Timestamp get createdAt => $_getN(15);
  @$pb.TagNumber(16)
  set createdAt($1.Timestamp value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasCreatedAt() => $_has(15);
  @$pb.TagNumber(16)
  void clearCreatedAt() => $_clearField(16);
  @$pb.TagNumber(16)
  $1.Timestamp ensureCreatedAt() => $_ensure(15);

  @$pb.TagNumber(17)
  $1.Timestamp get updatedAt => $_getN(16);
  @$pb.TagNumber(17)
  set updatedAt($1.Timestamp value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasUpdatedAt() => $_has(16);
  @$pb.TagNumber(17)
  void clearUpdatedAt() => $_clearField(17);
  @$pb.TagNumber(17)
  $1.Timestamp ensureUpdatedAt() => $_ensure(16);
}

/// One row in the durable outbound delivery ledger (CHN-002, F14, F21).
/// Dropped, gone, and expired rows are always content-free (empty payload_text).
class ChannelDelivery extends $pb.GeneratedMessage {
  factory ChannelDelivery({
    $core.String? deliveryId,
    $core.String? bindingId,
    $core.String? sessionId,
    $core.String? runId,
    $core.String? deliveryKey,
    $core.String? subjectId,
    ChannelDeliveryReason? reason,
    $fixnum.Int64? stateVersion,
    $fixnum.Int64? generation,
    $fixnum.Int64? sequence,
    ChannelDeliveryStatus? status,
    $core.String? payloadText,
    $core.bool? isPointerOnly,
    $core.int? attemptCount,
    $core.int? maxAttempts,
    $core.String? platformMessageId,
    $core.String? terminalReasonCode,
    $1.Timestamp? nextAttemptAt,
    $1.Timestamp? lastAttemptAt,
    $1.Timestamp? createdAt,
    $1.Timestamp? updatedAt,
    $1.Timestamp? expiresAt,
  }) {
    final result = ChannelDelivery._();
    if (deliveryId != null) result.deliveryId = deliveryId;
    if (bindingId != null) result.bindingId = bindingId;
    if (sessionId != null) result.sessionId = sessionId;
    if (runId != null) result.runId = runId;
    if (deliveryKey != null) result.deliveryKey = deliveryKey;
    if (subjectId != null) result.subjectId = subjectId;
    if (reason != null) result.reason = reason;
    if (stateVersion != null) result.stateVersion = stateVersion;
    if (generation != null) result.generation = generation;
    if (sequence != null) result.sequence = sequence;
    if (status != null) result.status = status;
    if (payloadText != null) result.payloadText = payloadText;
    if (isPointerOnly != null) result.isPointerOnly = isPointerOnly;
    if (attemptCount != null) result.attemptCount = attemptCount;
    if (maxAttempts != null) result.maxAttempts = maxAttempts;
    if (platformMessageId != null) result.platformMessageId = platformMessageId;
    if (terminalReasonCode != null)
      result.terminalReasonCode = terminalReasonCode;
    if (nextAttemptAt != null) result.nextAttemptAt = nextAttemptAt;
    if (lastAttemptAt != null) result.lastAttemptAt = lastAttemptAt;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    if (expiresAt != null) result.expiresAt = expiresAt;
    return result;
  }

  ChannelDelivery._();

  factory ChannelDelivery.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ChannelDelivery()..mergeFromBuffer(data, registry);
  factory ChannelDelivery.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ChannelDelivery()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ChannelDelivery',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ChannelDelivery.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'deliveryId')
    ..aOS(2, _omitFieldNames ? '' : 'bindingId')
    ..aOS(3, _omitFieldNames ? '' : 'sessionId')
    ..aOS(4, _omitFieldNames ? '' : 'runId')
    ..aOS(5, _omitFieldNames ? '' : 'deliveryKey')
    ..aOS(6, _omitFieldNames ? '' : 'subjectId')
    ..aE<ChannelDeliveryReason>(7, _omitFieldNames ? '' : 'reason',
        enumValues: ChannelDeliveryReason.values)
    ..aInt64(8, _omitFieldNames ? '' : 'stateVersion')
    ..aInt64(9, _omitFieldNames ? '' : 'generation')
    ..aInt64(10, _omitFieldNames ? '' : 'sequence')
    ..aE<ChannelDeliveryStatus>(11, _omitFieldNames ? '' : 'status',
        enumValues: ChannelDeliveryStatus.values)
    ..aOS(12, _omitFieldNames ? '' : 'payloadText')
    ..aOB(13, _omitFieldNames ? '' : 'isPointerOnly')
    ..aI(14, _omitFieldNames ? '' : 'attemptCount')
    ..aI(15, _omitFieldNames ? '' : 'maxAttempts')
    ..aOS(16, _omitFieldNames ? '' : 'platformMessageId')
    ..aOS(17, _omitFieldNames ? '' : 'terminalReasonCode')
    ..aOM<$1.Timestamp>(18, _omitFieldNames ? '' : 'nextAttemptAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(19, _omitFieldNames ? '' : 'lastAttemptAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(20, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(21, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(22, _omitFieldNames ? '' : 'expiresAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ChannelDelivery clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ChannelDelivery copyWith(void Function(ChannelDelivery) updates) =>
      super.copyWith((message) => updates(message as ChannelDelivery))
          as ChannelDelivery;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ChannelDelivery() / ChannelDelivery.new instead')
  static ChannelDelivery create() => ChannelDelivery._();
  static $pb.GeneratedMessage $_createMessage() => ChannelDelivery._();
  @$core.override
  ChannelDelivery createEmptyInstance() => ChannelDelivery._();
  @$core.pragma('dart2js:noInline')
  static ChannelDelivery getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ChannelDelivery>(
          ChannelDelivery.$_createMessage);
  static ChannelDelivery? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get deliveryId => $_getSZ(0);
  @$pb.TagNumber(1)
  set deliveryId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDeliveryId() => $_has(0);
  @$pb.TagNumber(1)
  void clearDeliveryId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get bindingId => $_getSZ(1);
  @$pb.TagNumber(2)
  set bindingId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasBindingId() => $_has(1);
  @$pb.TagNumber(2)
  void clearBindingId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get sessionId => $_getSZ(2);
  @$pb.TagNumber(3)
  set sessionId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSessionId() => $_has(2);
  @$pb.TagNumber(3)
  void clearSessionId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get runId => $_getSZ(3);
  @$pb.TagNumber(4)
  set runId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRunId() => $_has(3);
  @$pb.TagNumber(4)
  void clearRunId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get deliveryKey => $_getSZ(4);
  @$pb.TagNumber(5)
  set deliveryKey($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasDeliveryKey() => $_has(4);
  @$pb.TagNumber(5)
  void clearDeliveryKey() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get subjectId => $_getSZ(5);
  @$pb.TagNumber(6)
  set subjectId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasSubjectId() => $_has(5);
  @$pb.TagNumber(6)
  void clearSubjectId() => $_clearField(6);

  @$pb.TagNumber(7)
  ChannelDeliveryReason get reason => $_getN(6);
  @$pb.TagNumber(7)
  set reason(ChannelDeliveryReason value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasReason() => $_has(6);
  @$pb.TagNumber(7)
  void clearReason() => $_clearField(7);

  @$pb.TagNumber(8)
  $fixnum.Int64 get stateVersion => $_getI64(7);
  @$pb.TagNumber(8)
  set stateVersion($fixnum.Int64 value) => $_setInt64(7, value);
  @$pb.TagNumber(8)
  $core.bool hasStateVersion() => $_has(7);
  @$pb.TagNumber(8)
  void clearStateVersion() => $_clearField(8);

  @$pb.TagNumber(9)
  $fixnum.Int64 get generation => $_getI64(8);
  @$pb.TagNumber(9)
  set generation($fixnum.Int64 value) => $_setInt64(8, value);
  @$pb.TagNumber(9)
  $core.bool hasGeneration() => $_has(8);
  @$pb.TagNumber(9)
  void clearGeneration() => $_clearField(9);

  @$pb.TagNumber(10)
  $fixnum.Int64 get sequence => $_getI64(9);
  @$pb.TagNumber(10)
  set sequence($fixnum.Int64 value) => $_setInt64(9, value);
  @$pb.TagNumber(10)
  $core.bool hasSequence() => $_has(9);
  @$pb.TagNumber(10)
  void clearSequence() => $_clearField(10);

  @$pb.TagNumber(11)
  ChannelDeliveryStatus get status => $_getN(10);
  @$pb.TagNumber(11)
  set status(ChannelDeliveryStatus value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasStatus() => $_has(10);
  @$pb.TagNumber(11)
  void clearStatus() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.String get payloadText => $_getSZ(11);
  @$pb.TagNumber(12)
  set payloadText($core.String value) => $_setString(11, value);
  @$pb.TagNumber(12)
  $core.bool hasPayloadText() => $_has(11);
  @$pb.TagNumber(12)
  void clearPayloadText() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.bool get isPointerOnly => $_getBF(12);
  @$pb.TagNumber(13)
  set isPointerOnly($core.bool value) => $_setBool(12, value);
  @$pb.TagNumber(13)
  $core.bool hasIsPointerOnly() => $_has(12);
  @$pb.TagNumber(13)
  void clearIsPointerOnly() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.int get attemptCount => $_getIZ(13);
  @$pb.TagNumber(14)
  set attemptCount($core.int value) => $_setSignedInt32(13, value);
  @$pb.TagNumber(14)
  $core.bool hasAttemptCount() => $_has(13);
  @$pb.TagNumber(14)
  void clearAttemptCount() => $_clearField(14);

  @$pb.TagNumber(15)
  $core.int get maxAttempts => $_getIZ(14);
  @$pb.TagNumber(15)
  set maxAttempts($core.int value) => $_setSignedInt32(14, value);
  @$pb.TagNumber(15)
  $core.bool hasMaxAttempts() => $_has(14);
  @$pb.TagNumber(15)
  void clearMaxAttempts() => $_clearField(15);

  @$pb.TagNumber(16)
  $core.String get platformMessageId => $_getSZ(15);
  @$pb.TagNumber(16)
  set platformMessageId($core.String value) => $_setString(15, value);
  @$pb.TagNumber(16)
  $core.bool hasPlatformMessageId() => $_has(15);
  @$pb.TagNumber(16)
  void clearPlatformMessageId() => $_clearField(16);

  @$pb.TagNumber(17)
  $core.String get terminalReasonCode => $_getSZ(16);
  @$pb.TagNumber(17)
  set terminalReasonCode($core.String value) => $_setString(16, value);
  @$pb.TagNumber(17)
  $core.bool hasTerminalReasonCode() => $_has(16);
  @$pb.TagNumber(17)
  void clearTerminalReasonCode() => $_clearField(17);

  @$pb.TagNumber(18)
  $1.Timestamp get nextAttemptAt => $_getN(17);
  @$pb.TagNumber(18)
  set nextAttemptAt($1.Timestamp value) => $_setField(18, value);
  @$pb.TagNumber(18)
  $core.bool hasNextAttemptAt() => $_has(17);
  @$pb.TagNumber(18)
  void clearNextAttemptAt() => $_clearField(18);
  @$pb.TagNumber(18)
  $1.Timestamp ensureNextAttemptAt() => $_ensure(17);

  @$pb.TagNumber(19)
  $1.Timestamp get lastAttemptAt => $_getN(18);
  @$pb.TagNumber(19)
  set lastAttemptAt($1.Timestamp value) => $_setField(19, value);
  @$pb.TagNumber(19)
  $core.bool hasLastAttemptAt() => $_has(18);
  @$pb.TagNumber(19)
  void clearLastAttemptAt() => $_clearField(19);
  @$pb.TagNumber(19)
  $1.Timestamp ensureLastAttemptAt() => $_ensure(18);

  @$pb.TagNumber(20)
  $1.Timestamp get createdAt => $_getN(19);
  @$pb.TagNumber(20)
  set createdAt($1.Timestamp value) => $_setField(20, value);
  @$pb.TagNumber(20)
  $core.bool hasCreatedAt() => $_has(19);
  @$pb.TagNumber(20)
  void clearCreatedAt() => $_clearField(20);
  @$pb.TagNumber(20)
  $1.Timestamp ensureCreatedAt() => $_ensure(19);

  @$pb.TagNumber(21)
  $1.Timestamp get updatedAt => $_getN(20);
  @$pb.TagNumber(21)
  set updatedAt($1.Timestamp value) => $_setField(21, value);
  @$pb.TagNumber(21)
  $core.bool hasUpdatedAt() => $_has(20);
  @$pb.TagNumber(21)
  void clearUpdatedAt() => $_clearField(21);
  @$pb.TagNumber(21)
  $1.Timestamp ensureUpdatedAt() => $_ensure(20);

  @$pb.TagNumber(22)
  $1.Timestamp get expiresAt => $_getN(21);
  @$pb.TagNumber(22)
  set expiresAt($1.Timestamp value) => $_setField(22, value);
  @$pb.TagNumber(22)
  $core.bool hasExpiresAt() => $_has(21);
  @$pb.TagNumber(22)
  void clearExpiresAt() => $_clearField(22);
  @$pb.TagNumber(22)
  $1.Timestamp ensureExpiresAt() => $_ensure(21);
}

class CreateChannelBindingRequest extends $pb.GeneratedMessage {
  factory CreateChannelBindingRequest({
    ChannelPlatform? platform,
    $core.String? displayName,
    $core.String? workspaceId,
    $core.String? ownerUserId,
    $core.String? dmChannelId,
    $core.String? sessionId,
    $core.String? appToken,
    $core.String? botToken,
    $core.String? signingSecret,
    $core.bool? consentAcknowledged,
    $core.bool? disablePointerFallback,
  }) {
    final result = CreateChannelBindingRequest._();
    if (platform != null) result.platform = platform;
    if (displayName != null) result.displayName = displayName;
    if (workspaceId != null) result.workspaceId = workspaceId;
    if (ownerUserId != null) result.ownerUserId = ownerUserId;
    if (dmChannelId != null) result.dmChannelId = dmChannelId;
    if (sessionId != null) result.sessionId = sessionId;
    if (appToken != null) result.appToken = appToken;
    if (botToken != null) result.botToken = botToken;
    if (signingSecret != null) result.signingSecret = signingSecret;
    if (consentAcknowledged != null)
      result.consentAcknowledged = consentAcknowledged;
    if (disablePointerFallback != null)
      result.disablePointerFallback = disablePointerFallback;
    return result;
  }

  CreateChannelBindingRequest._();

  factory CreateChannelBindingRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateChannelBindingRequest()..mergeFromBuffer(data, registry);
  factory CreateChannelBindingRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateChannelBindingRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateChannelBindingRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CreateChannelBindingRequest.$_createMessage)
    ..aE<ChannelPlatform>(1, _omitFieldNames ? '' : 'platform',
        enumValues: ChannelPlatform.values)
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOS(3, _omitFieldNames ? '' : 'workspaceId')
    ..aOS(4, _omitFieldNames ? '' : 'ownerUserId')
    ..aOS(5, _omitFieldNames ? '' : 'dmChannelId')
    ..aOS(6, _omitFieldNames ? '' : 'sessionId')
    ..aOS(7, _omitFieldNames ? '' : 'appToken')
    ..aOS(8, _omitFieldNames ? '' : 'botToken')
    ..aOS(9, _omitFieldNames ? '' : 'signingSecret')
    ..aOB(10, _omitFieldNames ? '' : 'consentAcknowledged')
    ..aOB(11, _omitFieldNames ? '' : 'disablePointerFallback')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateChannelBindingRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateChannelBindingRequest copyWith(
          void Function(CreateChannelBindingRequest) updates) =>
      super.copyWith(
              (message) => updates(message as CreateChannelBindingRequest))
          as CreateChannelBindingRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CreateChannelBindingRequest() / CreateChannelBindingRequest.new instead')
  static CreateChannelBindingRequest create() =>
      CreateChannelBindingRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      CreateChannelBindingRequest._();
  @$core.override
  CreateChannelBindingRequest createEmptyInstance() =>
      CreateChannelBindingRequest._();
  @$core.pragma('dart2js:noInline')
  static CreateChannelBindingRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateChannelBindingRequest>(
          CreateChannelBindingRequest.$_createMessage);
  static CreateChannelBindingRequest? _defaultInstance;

  @$pb.TagNumber(1)
  ChannelPlatform get platform => $_getN(0);
  @$pb.TagNumber(1)
  set platform(ChannelPlatform value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasPlatform() => $_has(0);
  @$pb.TagNumber(1)
  void clearPlatform() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  /// Exact workspace/scope ID: Slack workspace ID (T.../E...), "telegram"
  /// (optional; defaults to "telegram") for Telegram Bot API bindings, Meta
  /// WhatsApp Cloud Phone Number ID (digits) for WhatsApp bindings, or Entra ID
  /// Tenant ID (UUID) for Microsoft Teams bindings.
  @$pb.TagNumber(3)
  $core.String get workspaceId => $_getSZ(2);
  @$pb.TagNumber(3)
  set workspaceId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasWorkspaceId() => $_has(2);
  @$pb.TagNumber(3)
  void clearWorkspaceId() => $_clearField(3);

  /// Exact bound owner user ID: Slack user ID (U.../W...), positive numeric
  /// Telegram user ID (from.id), WhatsApp owner E.164 digits (wa_id), or
  /// Entra/AAD user object ID (UUID) for Microsoft Teams.
  @$pb.TagNumber(4)
  $core.String get ownerUserId => $_getSZ(3);
  @$pb.TagNumber(4)
  set ownerUserId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasOwnerUserId() => $_has(3);
  @$pb.TagNumber(4)
  void clearOwnerUserId() => $_clearField(4);

  /// Exact direct-message channel/chat ID: Slack DM ID (D...), positive numeric
  /// Telegram private chat ID (chat.id), WhatsApp owner wa_id (must match
  /// owner_user_id), or Microsoft Teams 1:1 personal conversation ID. Group
  /// chats, channels, and broadcast threads are refused.
  @$pb.TagNumber(5)
  $core.String get dmChannelId => $_getSZ(4);
  @$pb.TagNumber(5)
  set dmChannelId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasDmChannelId() => $_has(4);
  @$pb.TagNumber(5)
  void clearDmChannelId() => $_clearField(5);

  /// Optional existing active chat session ID to bind. When empty, a new chat
  /// session is created with minimal-context defaults.
  @$pb.TagNumber(6)
  $core.String get sessionId => $_getSZ(5);
  @$pb.TagNumber(6)
  set sessionId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasSessionId() => $_has(5);
  @$pb.TagNumber(6)
  void clearSessionId() => $_clearField(6);

  /// Write-only app-level credential, sealed at rest: Slack Socket Mode
  /// app-level token (xapp-...) or Microsoft Teams Bot Entra App/Client ID
  /// (UUID). Must be empty for Telegram and WhatsApp bindings.
  @$pb.TagNumber(7)
  $core.String get appToken => $_getSZ(6);
  @$pb.TagNumber(7)
  set appToken($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasAppToken() => $_has(6);
  @$pb.TagNumber(7)
  void clearAppToken() => $_clearField(7);

  /// Write-only bot/API credential, sealed at rest: Slack bot token (`xoxb-...`),
  /// Telegram bot token (`<digits>:<secret>`), WhatsApp Cloud API access token,
  /// or Microsoft Teams Entra client secret.
  @$pb.TagNumber(8)
  $core.String get botToken => $_getSZ(7);
  @$pb.TagNumber(8)
  set botToken($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasBotToken() => $_has(7);
  @$pb.TagNumber(8)
  void clearBotToken() => $_clearField(8);

  /// Write-only webhook signing secret, sealed at rest: optional Slack signing
  /// secret or required Meta WhatsApp App Secret (for X-Hub-Signature-256).
  /// Must be empty for Telegram and Microsoft Teams bindings.
  @$pb.TagNumber(9)
  $core.String get signingSecret => $_getSZ(8);
  @$pb.TagNumber(9)
  set signingSecret($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasSigningSecret() => $_has(8);
  @$pb.TagNumber(9)
  void clearSigningSecret() => $_clearField(9);

  /// Explicit owner consent acknowledging third-party platform custody (the
  /// messaging platform sees DM traffic; Turing never claims end-to-end
  /// encryption over third-party platforms).
  @$pb.TagNumber(10)
  $core.bool get consentAcknowledged => $_getBF(9);
  @$pb.TagNumber(10)
  set consentAcknowledged($core.bool value) => $_setBool(9, value);
  @$pb.TagNumber(10)
  $core.bool hasConsentAcknowledged() => $_has(9);
  @$pb.TagNumber(10)
  void clearConsentAcknowledged() => $_clearField(10);

  /// When true (default when unset via pointer_fallback_mode or explicit true),
  /// oversize deliverables send a short pointer to the native Turing app; when
  /// false, oversize deliverables are refused and recorded as content-free drops.
  @$pb.TagNumber(11)
  $core.bool get disablePointerFallback => $_getBF(10);
  @$pb.TagNumber(11)
  set disablePointerFallback($core.bool value) => $_setBool(10, value);
  @$pb.TagNumber(11)
  $core.bool hasDisablePointerFallback() => $_has(10);
  @$pb.TagNumber(11)
  void clearDisablePointerFallback() => $_clearField(11);
}

class ListChannelBindingsRequest extends $pb.GeneratedMessage {
  factory ListChannelBindingsRequest() => ListChannelBindingsRequest._();

  ListChannelBindingsRequest._();

  factory ListChannelBindingsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListChannelBindingsRequest()..mergeFromBuffer(data, registry);
  factory ListChannelBindingsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListChannelBindingsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListChannelBindingsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListChannelBindingsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListChannelBindingsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListChannelBindingsRequest copyWith(
          void Function(ListChannelBindingsRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListChannelBindingsRequest))
          as ListChannelBindingsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListChannelBindingsRequest() / ListChannelBindingsRequest.new instead')
  static ListChannelBindingsRequest create() => ListChannelBindingsRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListChannelBindingsRequest._();
  @$core.override
  ListChannelBindingsRequest createEmptyInstance() =>
      ListChannelBindingsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListChannelBindingsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListChannelBindingsRequest>(
          ListChannelBindingsRequest.$_createMessage);
  static ListChannelBindingsRequest? _defaultInstance;
}

class ListChannelBindingsResponse extends $pb.GeneratedMessage {
  factory ListChannelBindingsResponse({
    $core.Iterable<ChannelBinding>? bindings,
    $core.bool? credentialStorageConfigured,
    $core.String? storageUnconfiguredReason,
  }) {
    final result = ListChannelBindingsResponse._();
    if (bindings != null) result.bindings.addAll(bindings);
    if (credentialStorageConfigured != null)
      result.credentialStorageConfigured = credentialStorageConfigured;
    if (storageUnconfiguredReason != null)
      result.storageUnconfiguredReason = storageUnconfiguredReason;
    return result;
  }

  ListChannelBindingsResponse._();

  factory ListChannelBindingsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListChannelBindingsResponse()..mergeFromBuffer(data, registry);
  factory ListChannelBindingsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListChannelBindingsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListChannelBindingsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListChannelBindingsResponse.$_createMessage)
    ..pPM<ChannelBinding>(1, _omitFieldNames ? '' : 'bindings',
        subBuilder: ChannelBinding.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'credentialStorageConfigured')
    ..aOS(3, _omitFieldNames ? '' : 'storageUnconfiguredReason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListChannelBindingsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListChannelBindingsResponse copyWith(
          void Function(ListChannelBindingsResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListChannelBindingsResponse))
          as ListChannelBindingsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListChannelBindingsResponse() / ListChannelBindingsResponse.new instead')
  static ListChannelBindingsResponse create() =>
      ListChannelBindingsResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListChannelBindingsResponse._();
  @$core.override
  ListChannelBindingsResponse createEmptyInstance() =>
      ListChannelBindingsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListChannelBindingsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListChannelBindingsResponse>(
          ListChannelBindingsResponse.$_createMessage);
  static ListChannelBindingsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<ChannelBinding> get bindings => $_getList(0);

  @$pb.TagNumber(2)
  $core.bool get credentialStorageConfigured => $_getBF(1);
  @$pb.TagNumber(2)
  set credentialStorageConfigured($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCredentialStorageConfigured() => $_has(1);
  @$pb.TagNumber(2)
  void clearCredentialStorageConfigured() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get storageUnconfiguredReason => $_getSZ(2);
  @$pb.TagNumber(3)
  set storageUnconfiguredReason($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasStorageUnconfiguredReason() => $_has(2);
  @$pb.TagNumber(3)
  void clearStorageUnconfiguredReason() => $_clearField(3);
}

class GetChannelBindingRequest extends $pb.GeneratedMessage {
  factory GetChannelBindingRequest({
    $core.String? bindingId,
  }) {
    final result = GetChannelBindingRequest._();
    if (bindingId != null) result.bindingId = bindingId;
    return result;
  }

  GetChannelBindingRequest._();

  factory GetChannelBindingRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetChannelBindingRequest()..mergeFromBuffer(data, registry);
  factory GetChannelBindingRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetChannelBindingRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetChannelBindingRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetChannelBindingRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'bindingId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetChannelBindingRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetChannelBindingRequest copyWith(
          void Function(GetChannelBindingRequest) updates) =>
      super.copyWith((message) => updates(message as GetChannelBindingRequest))
          as GetChannelBindingRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetChannelBindingRequest() / GetChannelBindingRequest.new instead')
  static GetChannelBindingRequest create() => GetChannelBindingRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetChannelBindingRequest._();
  @$core.override
  GetChannelBindingRequest createEmptyInstance() =>
      GetChannelBindingRequest._();
  @$core.pragma('dart2js:noInline')
  static GetChannelBindingRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetChannelBindingRequest>(
          GetChannelBindingRequest.$_createMessage);
  static GetChannelBindingRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get bindingId => $_getSZ(0);
  @$pb.TagNumber(1)
  set bindingId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasBindingId() => $_has(0);
  @$pb.TagNumber(1)
  void clearBindingId() => $_clearField(1);
}

class RotateChannelBindingTokensRequest extends $pb.GeneratedMessage {
  factory RotateChannelBindingTokensRequest({
    $core.String? bindingId,
    $core.String? appToken,
    $core.String? botToken,
    $core.String? signingSecret,
  }) {
    final result = RotateChannelBindingTokensRequest._();
    if (bindingId != null) result.bindingId = bindingId;
    if (appToken != null) result.appToken = appToken;
    if (botToken != null) result.botToken = botToken;
    if (signingSecret != null) result.signingSecret = signingSecret;
    return result;
  }

  RotateChannelBindingTokensRequest._();

  factory RotateChannelBindingTokensRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RotateChannelBindingTokensRequest()..mergeFromBuffer(data, registry);
  factory RotateChannelBindingTokensRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RotateChannelBindingTokensRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RotateChannelBindingTokensRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RotateChannelBindingTokensRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'bindingId')
    ..aOS(2, _omitFieldNames ? '' : 'appToken')
    ..aOS(3, _omitFieldNames ? '' : 'botToken')
    ..aOS(4, _omitFieldNames ? '' : 'signingSecret')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RotateChannelBindingTokensRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RotateChannelBindingTokensRequest copyWith(
          void Function(RotateChannelBindingTokensRequest) updates) =>
      super.copyWith((message) =>
              updates(message as RotateChannelBindingTokensRequest))
          as RotateChannelBindingTokensRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RotateChannelBindingTokensRequest() / RotateChannelBindingTokensRequest.new instead')
  static RotateChannelBindingTokensRequest create() =>
      RotateChannelBindingTokensRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RotateChannelBindingTokensRequest._();
  @$core.override
  RotateChannelBindingTokensRequest createEmptyInstance() =>
      RotateChannelBindingTokensRequest._();
  @$core.pragma('dart2js:noInline')
  static RotateChannelBindingTokensRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RotateChannelBindingTokensRequest>(
          RotateChannelBindingTokensRequest.$_createMessage);
  static RotateChannelBindingTokensRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get bindingId => $_getSZ(0);
  @$pb.TagNumber(1)
  set bindingId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasBindingId() => $_has(0);
  @$pb.TagNumber(1)
  void clearBindingId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get appToken => $_getSZ(1);
  @$pb.TagNumber(2)
  set appToken($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAppToken() => $_has(1);
  @$pb.TagNumber(2)
  void clearAppToken() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get botToken => $_getSZ(2);
  @$pb.TagNumber(3)
  set botToken($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasBotToken() => $_has(2);
  @$pb.TagNumber(3)
  void clearBotToken() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get signingSecret => $_getSZ(3);
  @$pb.TagNumber(4)
  set signingSecret($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasSigningSecret() => $_has(3);
  @$pb.TagNumber(4)
  void clearSigningSecret() => $_clearField(4);
}

class RevokeChannelBindingRequest extends $pb.GeneratedMessage {
  factory RevokeChannelBindingRequest({
    $core.String? bindingId,
  }) {
    final result = RevokeChannelBindingRequest._();
    if (bindingId != null) result.bindingId = bindingId;
    return result;
  }

  RevokeChannelBindingRequest._();

  factory RevokeChannelBindingRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeChannelBindingRequest()..mergeFromBuffer(data, registry);
  factory RevokeChannelBindingRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeChannelBindingRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevokeChannelBindingRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RevokeChannelBindingRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'bindingId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeChannelBindingRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeChannelBindingRequest copyWith(
          void Function(RevokeChannelBindingRequest) updates) =>
      super.copyWith(
              (message) => updates(message as RevokeChannelBindingRequest))
          as RevokeChannelBindingRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RevokeChannelBindingRequest() / RevokeChannelBindingRequest.new instead')
  static RevokeChannelBindingRequest create() =>
      RevokeChannelBindingRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RevokeChannelBindingRequest._();
  @$core.override
  RevokeChannelBindingRequest createEmptyInstance() =>
      RevokeChannelBindingRequest._();
  @$core.pragma('dart2js:noInline')
  static RevokeChannelBindingRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RevokeChannelBindingRequest>(
          RevokeChannelBindingRequest.$_createMessage);
  static RevokeChannelBindingRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get bindingId => $_getSZ(0);
  @$pb.TagNumber(1)
  set bindingId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasBindingId() => $_has(0);
  @$pb.TagNumber(1)
  void clearBindingId() => $_clearField(1);
}

class DeleteChannelBindingRequest extends $pb.GeneratedMessage {
  factory DeleteChannelBindingRequest({
    $core.String? bindingId,
  }) {
    final result = DeleteChannelBindingRequest._();
    if (bindingId != null) result.bindingId = bindingId;
    return result;
  }

  DeleteChannelBindingRequest._();

  factory DeleteChannelBindingRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteChannelBindingRequest()..mergeFromBuffer(data, registry);
  factory DeleteChannelBindingRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteChannelBindingRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteChannelBindingRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteChannelBindingRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'bindingId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteChannelBindingRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteChannelBindingRequest copyWith(
          void Function(DeleteChannelBindingRequest) updates) =>
      super.copyWith(
              (message) => updates(message as DeleteChannelBindingRequest))
          as DeleteChannelBindingRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteChannelBindingRequest() / DeleteChannelBindingRequest.new instead')
  static DeleteChannelBindingRequest create() =>
      DeleteChannelBindingRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      DeleteChannelBindingRequest._();
  @$core.override
  DeleteChannelBindingRequest createEmptyInstance() =>
      DeleteChannelBindingRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteChannelBindingRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteChannelBindingRequest>(
          DeleteChannelBindingRequest.$_createMessage);
  static DeleteChannelBindingRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get bindingId => $_getSZ(0);
  @$pb.TagNumber(1)
  set bindingId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasBindingId() => $_has(0);
  @$pb.TagNumber(1)
  void clearBindingId() => $_clearField(1);
}

class DeleteChannelBindingResponse extends $pb.GeneratedMessage {
  factory DeleteChannelBindingResponse() => DeleteChannelBindingResponse._();

  DeleteChannelBindingResponse._();

  factory DeleteChannelBindingResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteChannelBindingResponse()..mergeFromBuffer(data, registry);
  factory DeleteChannelBindingResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteChannelBindingResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteChannelBindingResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteChannelBindingResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteChannelBindingResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteChannelBindingResponse copyWith(
          void Function(DeleteChannelBindingResponse) updates) =>
      super.copyWith(
              (message) => updates(message as DeleteChannelBindingResponse))
          as DeleteChannelBindingResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteChannelBindingResponse() / DeleteChannelBindingResponse.new instead')
  static DeleteChannelBindingResponse create() =>
      DeleteChannelBindingResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      DeleteChannelBindingResponse._();
  @$core.override
  DeleteChannelBindingResponse createEmptyInstance() =>
      DeleteChannelBindingResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteChannelBindingResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteChannelBindingResponse>(
          DeleteChannelBindingResponse.$_createMessage);
  static DeleteChannelBindingResponse? _defaultInstance;
}

class ListChannelDeliveriesRequest extends $pb.GeneratedMessage {
  factory ListChannelDeliveriesRequest({
    $core.String? bindingId,
    $core.int? limit,
  }) {
    final result = ListChannelDeliveriesRequest._();
    if (bindingId != null) result.bindingId = bindingId;
    if (limit != null) result.limit = limit;
    return result;
  }

  ListChannelDeliveriesRequest._();

  factory ListChannelDeliveriesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListChannelDeliveriesRequest()..mergeFromBuffer(data, registry);
  factory ListChannelDeliveriesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListChannelDeliveriesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListChannelDeliveriesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListChannelDeliveriesRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'bindingId')
    ..aI(2, _omitFieldNames ? '' : 'limit')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListChannelDeliveriesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListChannelDeliveriesRequest copyWith(
          void Function(ListChannelDeliveriesRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListChannelDeliveriesRequest))
          as ListChannelDeliveriesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListChannelDeliveriesRequest() / ListChannelDeliveriesRequest.new instead')
  static ListChannelDeliveriesRequest create() =>
      ListChannelDeliveriesRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListChannelDeliveriesRequest._();
  @$core.override
  ListChannelDeliveriesRequest createEmptyInstance() =>
      ListChannelDeliveriesRequest._();
  @$core.pragma('dart2js:noInline')
  static ListChannelDeliveriesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListChannelDeliveriesRequest>(
          ListChannelDeliveriesRequest.$_createMessage);
  static ListChannelDeliveriesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get bindingId => $_getSZ(0);
  @$pb.TagNumber(1)
  set bindingId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasBindingId() => $_has(0);
  @$pb.TagNumber(1)
  void clearBindingId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.int get limit => $_getIZ(1);
  @$pb.TagNumber(2)
  set limit($core.int value) => $_setSignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLimit() => $_has(1);
  @$pb.TagNumber(2)
  void clearLimit() => $_clearField(2);
}

class ListChannelDeliveriesResponse extends $pb.GeneratedMessage {
  factory ListChannelDeliveriesResponse({
    $core.Iterable<ChannelDelivery>? deliveries,
  }) {
    final result = ListChannelDeliveriesResponse._();
    if (deliveries != null) result.deliveries.addAll(deliveries);
    return result;
  }

  ListChannelDeliveriesResponse._();

  factory ListChannelDeliveriesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListChannelDeliveriesResponse()..mergeFromBuffer(data, registry);
  factory ListChannelDeliveriesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListChannelDeliveriesResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListChannelDeliveriesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListChannelDeliveriesResponse.$_createMessage)
    ..pPM<ChannelDelivery>(1, _omitFieldNames ? '' : 'deliveries',
        subBuilder: ChannelDelivery.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListChannelDeliveriesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListChannelDeliveriesResponse copyWith(
          void Function(ListChannelDeliveriesResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListChannelDeliveriesResponse))
          as ListChannelDeliveriesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListChannelDeliveriesResponse() / ListChannelDeliveriesResponse.new instead')
  static ListChannelDeliveriesResponse create() =>
      ListChannelDeliveriesResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListChannelDeliveriesResponse._();
  @$core.override
  ListChannelDeliveriesResponse createEmptyInstance() =>
      ListChannelDeliveriesResponse._();
  @$core.pragma('dart2js:noInline')
  static ListChannelDeliveriesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListChannelDeliveriesResponse>(
          ListChannelDeliveriesResponse.$_createMessage);
  static ListChannelDeliveriesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<ChannelDelivery> get deliveries => $_getList(0);
}

class IngestChannelEventRequest extends $pb.GeneratedMessage {
  factory IngestChannelEventRequest({
    ChannelPlatform? platform,
    $core.String? workspaceId,
    $core.String? senderUserId,
    $core.String? channelId,
    $core.String? channelType,
    $core.String? platformEventId,
    $core.String? messageText,
    $1.Timestamp? eventTimestamp,
  }) {
    final result = IngestChannelEventRequest._();
    if (platform != null) result.platform = platform;
    if (workspaceId != null) result.workspaceId = workspaceId;
    if (senderUserId != null) result.senderUserId = senderUserId;
    if (channelId != null) result.channelId = channelId;
    if (channelType != null) result.channelType = channelType;
    if (platformEventId != null) result.platformEventId = platformEventId;
    if (messageText != null) result.messageText = messageText;
    if (eventTimestamp != null) result.eventTimestamp = eventTimestamp;
    return result;
  }

  IngestChannelEventRequest._();

  factory IngestChannelEventRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      IngestChannelEventRequest()..mergeFromBuffer(data, registry);
  factory IngestChannelEventRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      IngestChannelEventRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'IngestChannelEventRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: IngestChannelEventRequest.$_createMessage)
    ..aE<ChannelPlatform>(1, _omitFieldNames ? '' : 'platform',
        enumValues: ChannelPlatform.values)
    ..aOS(2, _omitFieldNames ? '' : 'workspaceId')
    ..aOS(3, _omitFieldNames ? '' : 'senderUserId')
    ..aOS(4, _omitFieldNames ? '' : 'channelId')
    ..aOS(5, _omitFieldNames ? '' : 'channelType')
    ..aOS(6, _omitFieldNames ? '' : 'platformEventId')
    ..aOS(7, _omitFieldNames ? '' : 'messageText')
    ..aOM<$1.Timestamp>(8, _omitFieldNames ? '' : 'eventTimestamp',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  IngestChannelEventRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  IngestChannelEventRequest copyWith(
          void Function(IngestChannelEventRequest) updates) =>
      super.copyWith((message) => updates(message as IngestChannelEventRequest))
          as IngestChannelEventRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use IngestChannelEventRequest() / IngestChannelEventRequest.new instead')
  static IngestChannelEventRequest create() => IngestChannelEventRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      IngestChannelEventRequest._();
  @$core.override
  IngestChannelEventRequest createEmptyInstance() =>
      IngestChannelEventRequest._();
  @$core.pragma('dart2js:noInline')
  static IngestChannelEventRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<IngestChannelEventRequest>(
          IngestChannelEventRequest.$_createMessage);
  static IngestChannelEventRequest? _defaultInstance;

  @$pb.TagNumber(1)
  ChannelPlatform get platform => $_getN(0);
  @$pb.TagNumber(1)
  set platform(ChannelPlatform value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasPlatform() => $_has(0);
  @$pb.TagNumber(1)
  void clearPlatform() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get workspaceId => $_getSZ(1);
  @$pb.TagNumber(2)
  set workspaceId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasWorkspaceId() => $_has(1);
  @$pb.TagNumber(2)
  void clearWorkspaceId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get senderUserId => $_getSZ(2);
  @$pb.TagNumber(3)
  set senderUserId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSenderUserId() => $_has(2);
  @$pb.TagNumber(3)
  void clearSenderUserId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get channelId => $_getSZ(3);
  @$pb.TagNumber(4)
  set channelId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasChannelId() => $_has(3);
  @$pb.TagNumber(4)
  void clearChannelId() => $_clearField(4);

  /// Platform channel type (e.g. "im" for Slack direct messages). Any non-DM
  /// type runs no model and stores no message content.
  @$pb.TagNumber(5)
  $core.String get channelType => $_getSZ(4);
  @$pb.TagNumber(5)
  set channelType($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasChannelType() => $_has(4);
  @$pb.TagNumber(5)
  void clearChannelType() => $_clearField(5);

  /// Stable platform event identity used for idempotent deduplication.
  @$pb.TagNumber(6)
  $core.String get platformEventId => $_getSZ(5);
  @$pb.TagNumber(6)
  set platformEventId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasPlatformEventId() => $_has(5);
  @$pb.TagNumber(6)
  void clearPlatformEventId() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get messageText => $_getSZ(6);
  @$pb.TagNumber(7)
  set messageText($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasMessageText() => $_has(6);
  @$pb.TagNumber(7)
  void clearMessageText() => $_clearField(7);

  @$pb.TagNumber(8)
  $1.Timestamp get eventTimestamp => $_getN(7);
  @$pb.TagNumber(8)
  set eventTimestamp($1.Timestamp value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasEventTimestamp() => $_has(7);
  @$pb.TagNumber(8)
  void clearEventTimestamp() => $_clearField(8);
  @$pb.TagNumber(8)
  $1.Timestamp ensureEventTimestamp() => $_ensure(7);
}

class IngestChannelEventResponse extends $pb.GeneratedMessage {
  factory IngestChannelEventResponse({
    ChannelInboundStatus? status,
    $core.String? bindingId,
    $core.String? sessionId,
    $core.String? runId,
    $core.String? rejectionReason,
  }) {
    final result = IngestChannelEventResponse._();
    if (status != null) result.status = status;
    if (bindingId != null) result.bindingId = bindingId;
    if (sessionId != null) result.sessionId = sessionId;
    if (runId != null) result.runId = runId;
    if (rejectionReason != null) result.rejectionReason = rejectionReason;
    return result;
  }

  IngestChannelEventResponse._();

  factory IngestChannelEventResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      IngestChannelEventResponse()..mergeFromBuffer(data, registry);
  factory IngestChannelEventResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      IngestChannelEventResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'IngestChannelEventResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: IngestChannelEventResponse.$_createMessage)
    ..aE<ChannelInboundStatus>(1, _omitFieldNames ? '' : 'status',
        enumValues: ChannelInboundStatus.values)
    ..aOS(2, _omitFieldNames ? '' : 'bindingId')
    ..aOS(3, _omitFieldNames ? '' : 'sessionId')
    ..aOS(4, _omitFieldNames ? '' : 'runId')
    ..aOS(5, _omitFieldNames ? '' : 'rejectionReason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  IngestChannelEventResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  IngestChannelEventResponse copyWith(
          void Function(IngestChannelEventResponse) updates) =>
      super.copyWith(
              (message) => updates(message as IngestChannelEventResponse))
          as IngestChannelEventResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use IngestChannelEventResponse() / IngestChannelEventResponse.new instead')
  static IngestChannelEventResponse create() => IngestChannelEventResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      IngestChannelEventResponse._();
  @$core.override
  IngestChannelEventResponse createEmptyInstance() =>
      IngestChannelEventResponse._();
  @$core.pragma('dart2js:noInline')
  static IngestChannelEventResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<IngestChannelEventResponse>(
          IngestChannelEventResponse.$_createMessage);
  static IngestChannelEventResponse? _defaultInstance;

  @$pb.TagNumber(1)
  ChannelInboundStatus get status => $_getN(0);
  @$pb.TagNumber(1)
  set status(ChannelInboundStatus value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasStatus() => $_has(0);
  @$pb.TagNumber(1)
  void clearStatus() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get bindingId => $_getSZ(1);
  @$pb.TagNumber(2)
  set bindingId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasBindingId() => $_has(1);
  @$pb.TagNumber(2)
  void clearBindingId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get sessionId => $_getSZ(2);
  @$pb.TagNumber(3)
  set sessionId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSessionId() => $_has(2);
  @$pb.TagNumber(3)
  void clearSessionId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get runId => $_getSZ(3);
  @$pb.TagNumber(4)
  set runId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRunId() => $_has(3);
  @$pb.TagNumber(4)
  void clearRunId() => $_clearField(4);

  /// Closed, content-free rejection reason when status == REJECTED.
  @$pb.TagNumber(5)
  $core.String get rejectionReason => $_getSZ(4);
  @$pb.TagNumber(5)
  set rejectionReason($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasRejectionReason() => $_has(4);
  @$pb.TagNumber(5)
  void clearRejectionReason() => $_clearField(5);
}

class PollOutboundDeliveriesRequest extends $pb.GeneratedMessage {
  factory PollOutboundDeliveriesRequest({
    ChannelPlatform? platform,
    $core.int? limit,
    $fixnum.Int64? leaseMs,
  }) {
    final result = PollOutboundDeliveriesRequest._();
    if (platform != null) result.platform = platform;
    if (limit != null) result.limit = limit;
    if (leaseMs != null) result.leaseMs = leaseMs;
    return result;
  }

  PollOutboundDeliveriesRequest._();

  factory PollOutboundDeliveriesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PollOutboundDeliveriesRequest()..mergeFromBuffer(data, registry);
  factory PollOutboundDeliveriesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PollOutboundDeliveriesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PollOutboundDeliveriesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: PollOutboundDeliveriesRequest.$_createMessage)
    ..aE<ChannelPlatform>(1, _omitFieldNames ? '' : 'platform',
        enumValues: ChannelPlatform.values)
    ..aI(2, _omitFieldNames ? '' : 'limit')
    ..aInt64(3, _omitFieldNames ? '' : 'leaseMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PollOutboundDeliveriesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PollOutboundDeliveriesRequest copyWith(
          void Function(PollOutboundDeliveriesRequest) updates) =>
      super.copyWith(
              (message) => updates(message as PollOutboundDeliveriesRequest))
          as PollOutboundDeliveriesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PollOutboundDeliveriesRequest() / PollOutboundDeliveriesRequest.new instead')
  static PollOutboundDeliveriesRequest create() =>
      PollOutboundDeliveriesRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      PollOutboundDeliveriesRequest._();
  @$core.override
  PollOutboundDeliveriesRequest createEmptyInstance() =>
      PollOutboundDeliveriesRequest._();
  @$core.pragma('dart2js:noInline')
  static PollOutboundDeliveriesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PollOutboundDeliveriesRequest>(
          PollOutboundDeliveriesRequest.$_createMessage);
  static PollOutboundDeliveriesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  ChannelPlatform get platform => $_getN(0);
  @$pb.TagNumber(1)
  set platform(ChannelPlatform value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasPlatform() => $_has(0);
  @$pb.TagNumber(1)
  void clearPlatform() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.int get limit => $_getIZ(1);
  @$pb.TagNumber(2)
  set limit($core.int value) => $_setSignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLimit() => $_has(1);
  @$pb.TagNumber(2)
  void clearLimit() => $_clearField(2);

  /// Lease duration in milliseconds for claimed in-flight deliveries.
  @$pb.TagNumber(3)
  $fixnum.Int64 get leaseMs => $_getI64(2);
  @$pb.TagNumber(3)
  set leaseMs($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasLeaseMs() => $_has(2);
  @$pb.TagNumber(3)
  void clearLeaseMs() => $_clearField(3);
}

class ClaimedChannelDelivery extends $pb.GeneratedMessage {
  factory ClaimedChannelDelivery({
    ChannelDelivery? delivery,
    $core.String? workspaceId,
    $core.String? ownerUserId,
    $core.String? dmChannelId,
    $core.String? claimToken,
    $1.Timestamp? claimExpiresAt,
  }) {
    final result = ClaimedChannelDelivery._();
    if (delivery != null) result.delivery = delivery;
    if (workspaceId != null) result.workspaceId = workspaceId;
    if (ownerUserId != null) result.ownerUserId = ownerUserId;
    if (dmChannelId != null) result.dmChannelId = dmChannelId;
    if (claimToken != null) result.claimToken = claimToken;
    if (claimExpiresAt != null) result.claimExpiresAt = claimExpiresAt;
    return result;
  }

  ClaimedChannelDelivery._();

  factory ClaimedChannelDelivery.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ClaimedChannelDelivery()..mergeFromBuffer(data, registry);
  factory ClaimedChannelDelivery.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ClaimedChannelDelivery()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ClaimedChannelDelivery',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ClaimedChannelDelivery.$_createMessage)
    ..aOM<ChannelDelivery>(1, _omitFieldNames ? '' : 'delivery',
        subBuilder: ChannelDelivery.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'workspaceId')
    ..aOS(3, _omitFieldNames ? '' : 'ownerUserId')
    ..aOS(4, _omitFieldNames ? '' : 'dmChannelId')
    ..aOS(5, _omitFieldNames ? '' : 'claimToken')
    ..aOM<$1.Timestamp>(6, _omitFieldNames ? '' : 'claimExpiresAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ClaimedChannelDelivery clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ClaimedChannelDelivery copyWith(
          void Function(ClaimedChannelDelivery) updates) =>
      super.copyWith((message) => updates(message as ClaimedChannelDelivery))
          as ClaimedChannelDelivery;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ClaimedChannelDelivery() / ClaimedChannelDelivery.new instead')
  static ClaimedChannelDelivery create() => ClaimedChannelDelivery._();
  static $pb.GeneratedMessage $_createMessage() => ClaimedChannelDelivery._();
  @$core.override
  ClaimedChannelDelivery createEmptyInstance() => ClaimedChannelDelivery._();
  @$core.pragma('dart2js:noInline')
  static ClaimedChannelDelivery getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ClaimedChannelDelivery>(
          ClaimedChannelDelivery.$_createMessage);
  static ClaimedChannelDelivery? _defaultInstance;

  @$pb.TagNumber(1)
  ChannelDelivery get delivery => $_getN(0);
  @$pb.TagNumber(1)
  set delivery(ChannelDelivery value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDelivery() => $_has(0);
  @$pb.TagNumber(1)
  void clearDelivery() => $_clearField(1);
  @$pb.TagNumber(1)
  ChannelDelivery ensureDelivery() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get workspaceId => $_getSZ(1);
  @$pb.TagNumber(2)
  set workspaceId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasWorkspaceId() => $_has(1);
  @$pb.TagNumber(2)
  void clearWorkspaceId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get ownerUserId => $_getSZ(2);
  @$pb.TagNumber(3)
  set ownerUserId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasOwnerUserId() => $_has(2);
  @$pb.TagNumber(3)
  void clearOwnerUserId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get dmChannelId => $_getSZ(3);
  @$pb.TagNumber(4)
  set dmChannelId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasDmChannelId() => $_has(3);
  @$pb.TagNumber(4)
  void clearDmChannelId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get claimToken => $_getSZ(4);
  @$pb.TagNumber(5)
  set claimToken($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasClaimToken() => $_has(4);
  @$pb.TagNumber(5)
  void clearClaimToken() => $_clearField(5);

  @$pb.TagNumber(6)
  $1.Timestamp get claimExpiresAt => $_getN(5);
  @$pb.TagNumber(6)
  set claimExpiresAt($1.Timestamp value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasClaimExpiresAt() => $_has(5);
  @$pb.TagNumber(6)
  void clearClaimExpiresAt() => $_clearField(6);
  @$pb.TagNumber(6)
  $1.Timestamp ensureClaimExpiresAt() => $_ensure(5);
}

class PollOutboundDeliveriesResponse extends $pb.GeneratedMessage {
  factory PollOutboundDeliveriesResponse({
    $core.Iterable<ClaimedChannelDelivery>? deliveries,
  }) {
    final result = PollOutboundDeliveriesResponse._();
    if (deliveries != null) result.deliveries.addAll(deliveries);
    return result;
  }

  PollOutboundDeliveriesResponse._();

  factory PollOutboundDeliveriesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PollOutboundDeliveriesResponse()..mergeFromBuffer(data, registry);
  factory PollOutboundDeliveriesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PollOutboundDeliveriesResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PollOutboundDeliveriesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: PollOutboundDeliveriesResponse.$_createMessage)
    ..pPM<ClaimedChannelDelivery>(1, _omitFieldNames ? '' : 'deliveries',
        subBuilder: ClaimedChannelDelivery.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PollOutboundDeliveriesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PollOutboundDeliveriesResponse copyWith(
          void Function(PollOutboundDeliveriesResponse) updates) =>
      super.copyWith(
              (message) => updates(message as PollOutboundDeliveriesResponse))
          as PollOutboundDeliveriesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PollOutboundDeliveriesResponse() / PollOutboundDeliveriesResponse.new instead')
  static PollOutboundDeliveriesResponse create() =>
      PollOutboundDeliveriesResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      PollOutboundDeliveriesResponse._();
  @$core.override
  PollOutboundDeliveriesResponse createEmptyInstance() =>
      PollOutboundDeliveriesResponse._();
  @$core.pragma('dart2js:noInline')
  static PollOutboundDeliveriesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PollOutboundDeliveriesResponse>(
          PollOutboundDeliveriesResponse.$_createMessage);
  static PollOutboundDeliveriesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<ClaimedChannelDelivery> get deliveries => $_getList(0);
}

class ReportDeliveryOutcomeRequest extends $pb.GeneratedMessage {
  factory ReportDeliveryOutcomeRequest({
    $core.String? deliveryId,
    $fixnum.Int64? generation,
    $core.String? claimToken,
    ChannelDeliveryOutcomeKind? outcome,
    $core.String? platformMessageId,
    $core.String? reasonCode,
    $fixnum.Int64? retryAfterMs,
  }) {
    final result = ReportDeliveryOutcomeRequest._();
    if (deliveryId != null) result.deliveryId = deliveryId;
    if (generation != null) result.generation = generation;
    if (claimToken != null) result.claimToken = claimToken;
    if (outcome != null) result.outcome = outcome;
    if (platformMessageId != null) result.platformMessageId = platformMessageId;
    if (reasonCode != null) result.reasonCode = reasonCode;
    if (retryAfterMs != null) result.retryAfterMs = retryAfterMs;
    return result;
  }

  ReportDeliveryOutcomeRequest._();

  factory ReportDeliveryOutcomeRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ReportDeliveryOutcomeRequest()..mergeFromBuffer(data, registry);
  factory ReportDeliveryOutcomeRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ReportDeliveryOutcomeRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ReportDeliveryOutcomeRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ReportDeliveryOutcomeRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'deliveryId')
    ..aInt64(2, _omitFieldNames ? '' : 'generation')
    ..aOS(3, _omitFieldNames ? '' : 'claimToken')
    ..aE<ChannelDeliveryOutcomeKind>(4, _omitFieldNames ? '' : 'outcome',
        enumValues: ChannelDeliveryOutcomeKind.values)
    ..aOS(5, _omitFieldNames ? '' : 'platformMessageId')
    ..aOS(6, _omitFieldNames ? '' : 'reasonCode')
    ..aInt64(7, _omitFieldNames ? '' : 'retryAfterMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReportDeliveryOutcomeRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReportDeliveryOutcomeRequest copyWith(
          void Function(ReportDeliveryOutcomeRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ReportDeliveryOutcomeRequest))
          as ReportDeliveryOutcomeRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ReportDeliveryOutcomeRequest() / ReportDeliveryOutcomeRequest.new instead')
  static ReportDeliveryOutcomeRequest create() =>
      ReportDeliveryOutcomeRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ReportDeliveryOutcomeRequest._();
  @$core.override
  ReportDeliveryOutcomeRequest createEmptyInstance() =>
      ReportDeliveryOutcomeRequest._();
  @$core.pragma('dart2js:noInline')
  static ReportDeliveryOutcomeRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ReportDeliveryOutcomeRequest>(
          ReportDeliveryOutcomeRequest.$_createMessage);
  static ReportDeliveryOutcomeRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get deliveryId => $_getSZ(0);
  @$pb.TagNumber(1)
  set deliveryId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDeliveryId() => $_has(0);
  @$pb.TagNumber(1)
  void clearDeliveryId() => $_clearField(1);

  @$pb.TagNumber(2)
  $fixnum.Int64 get generation => $_getI64(1);
  @$pb.TagNumber(2)
  set generation($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasGeneration() => $_has(1);
  @$pb.TagNumber(2)
  void clearGeneration() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get claimToken => $_getSZ(2);
  @$pb.TagNumber(3)
  set claimToken($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasClaimToken() => $_has(2);
  @$pb.TagNumber(3)
  void clearClaimToken() => $_clearField(3);

  @$pb.TagNumber(4)
  ChannelDeliveryOutcomeKind get outcome => $_getN(3);
  @$pb.TagNumber(4)
  set outcome(ChannelDeliveryOutcomeKind value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasOutcome() => $_has(3);
  @$pb.TagNumber(4)
  void clearOutcome() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get platformMessageId => $_getSZ(4);
  @$pb.TagNumber(5)
  set platformMessageId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasPlatformMessageId() => $_has(4);
  @$pb.TagNumber(5)
  void clearPlatformMessageId() => $_clearField(5);

  /// Closed content-free reason code (e.g. Slack typed error code on gone).
  @$pb.TagNumber(6)
  $core.String get reasonCode => $_getSZ(5);
  @$pb.TagNumber(6)
  set reasonCode($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasReasonCode() => $_has(5);
  @$pb.TagNumber(6)
  void clearReasonCode() => $_clearField(6);

  /// Optional backoff hint in milliseconds when outcome is DEFERRED or
  /// RETRYABLE_FAILURE.
  @$pb.TagNumber(7)
  $fixnum.Int64 get retryAfterMs => $_getI64(6);
  @$pb.TagNumber(7)
  set retryAfterMs($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasRetryAfterMs() => $_has(6);
  @$pb.TagNumber(7)
  void clearRetryAfterMs() => $_clearField(7);
}

class ReportDeliveryOutcomeResponse extends $pb.GeneratedMessage {
  factory ReportDeliveryOutcomeResponse({
    ChannelDelivery? delivery,
    $core.bool? staleGeneration,
  }) {
    final result = ReportDeliveryOutcomeResponse._();
    if (delivery != null) result.delivery = delivery;
    if (staleGeneration != null) result.staleGeneration = staleGeneration;
    return result;
  }

  ReportDeliveryOutcomeResponse._();

  factory ReportDeliveryOutcomeResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ReportDeliveryOutcomeResponse()..mergeFromBuffer(data, registry);
  factory ReportDeliveryOutcomeResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ReportDeliveryOutcomeResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ReportDeliveryOutcomeResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ReportDeliveryOutcomeResponse.$_createMessage)
    ..aOM<ChannelDelivery>(1, _omitFieldNames ? '' : 'delivery',
        subBuilder: ChannelDelivery.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'staleGeneration')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReportDeliveryOutcomeResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ReportDeliveryOutcomeResponse copyWith(
          void Function(ReportDeliveryOutcomeResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ReportDeliveryOutcomeResponse))
          as ReportDeliveryOutcomeResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ReportDeliveryOutcomeResponse() / ReportDeliveryOutcomeResponse.new instead')
  static ReportDeliveryOutcomeResponse create() =>
      ReportDeliveryOutcomeResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ReportDeliveryOutcomeResponse._();
  @$core.override
  ReportDeliveryOutcomeResponse createEmptyInstance() =>
      ReportDeliveryOutcomeResponse._();
  @$core.pragma('dart2js:noInline')
  static ReportDeliveryOutcomeResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ReportDeliveryOutcomeResponse>(
          ReportDeliveryOutcomeResponse.$_createMessage);
  static ReportDeliveryOutcomeResponse? _defaultInstance;

  @$pb.TagNumber(1)
  ChannelDelivery get delivery => $_getN(0);
  @$pb.TagNumber(1)
  set delivery(ChannelDelivery value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDelivery() => $_has(0);
  @$pb.TagNumber(1)
  void clearDelivery() => $_clearField(1);
  @$pb.TagNumber(1)
  ChannelDelivery ensureDelivery() => $_ensure(0);

  /// True when a newer state version superseded this attempt's generation, so
  /// the report did not overwrite or remove the newer payload.
  @$pb.TagNumber(2)
  $core.bool get staleGeneration => $_getBF(1);
  @$pb.TagNumber(2)
  set staleGeneration($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasStaleGeneration() => $_has(1);
  @$pb.TagNumber(2)
  void clearStaleGeneration() => $_clearField(2);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
