// This is a generated file - do not edit.
//
// Generated from turing/v1/audit.proto.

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

import 'audit.pbenum.dart';
import 'common.pb.dart' as $2;

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'audit.pbenum.dart';

class AuditPayload extends $pb.GeneratedMessage {
  factory AuditPayload({
    AuditPayloadState? state,
    $core.String? toolName,
    $core.String? serverName,
    $core.String? phase,
    $core.String? status,
    $core.String? reason,
    $fixnum.Int64? durationMs,
    $core.String? errorCode,
    $core.String? provider,
    $core.String? displayName,
    $core.bool? unattended,
    $core.String? automationId,
    $core.String? automationName,
    $core.String? method,
    $core.String? requestId,
    $fixnum.Int64? deletedRuns,
    $fixnum.Int64? deletedMessages,
    $core.String? decisionComment,
    $core.bool? decisionCommentTruncated,
    $core.String? denialReason,
    $core.bool? denialReasonTruncated,
    $core.String? endpointHost,
    $core.Iterable<$2.EgressDataCategory>? egressDataCategories,
    $core.int? egressDecisionVersion,
    $1.Timestamp? egressConsentGrantedAt,
    $core.String? mcpServerTier,
    $core.String? mcpServerUrl,
    $core.bool? adopted,
    $core.bool? tokenConfigured,
    $core.bool? remoteDiscoveryAttempted,
    $core.bool? discoverySucceeded,
    $fixnum.Int64? importedServers,
    $fixnum.Int64? skippedServers,
    $fixnum.Int64? refusedServers,
    $core.String? toolPolicy,
    $core.String? deviceId,
    $core.String? publicKeyFingerprint,
    $core.String? tokenId,
    $core.Iterable<$core.String>? scopes,
  }) {
    final result = AuditPayload._();
    if (state != null) result.state = state;
    if (toolName != null) result.toolName = toolName;
    if (serverName != null) result.serverName = serverName;
    if (phase != null) result.phase = phase;
    if (status != null) result.status = status;
    if (reason != null) result.reason = reason;
    if (durationMs != null) result.durationMs = durationMs;
    if (errorCode != null) result.errorCode = errorCode;
    if (provider != null) result.provider = provider;
    if (displayName != null) result.displayName = displayName;
    if (unattended != null) result.unattended = unattended;
    if (automationId != null) result.automationId = automationId;
    if (automationName != null) result.automationName = automationName;
    if (method != null) result.method = method;
    if (requestId != null) result.requestId = requestId;
    if (deletedRuns != null) result.deletedRuns = deletedRuns;
    if (deletedMessages != null) result.deletedMessages = deletedMessages;
    if (decisionComment != null) result.decisionComment = decisionComment;
    if (decisionCommentTruncated != null)
      result.decisionCommentTruncated = decisionCommentTruncated;
    if (denialReason != null) result.denialReason = denialReason;
    if (denialReasonTruncated != null)
      result.denialReasonTruncated = denialReasonTruncated;
    if (endpointHost != null) result.endpointHost = endpointHost;
    if (egressDataCategories != null)
      result.egressDataCategories.addAll(egressDataCategories);
    if (egressDecisionVersion != null)
      result.egressDecisionVersion = egressDecisionVersion;
    if (egressConsentGrantedAt != null)
      result.egressConsentGrantedAt = egressConsentGrantedAt;
    if (mcpServerTier != null) result.mcpServerTier = mcpServerTier;
    if (mcpServerUrl != null) result.mcpServerUrl = mcpServerUrl;
    if (adopted != null) result.adopted = adopted;
    if (tokenConfigured != null) result.tokenConfigured = tokenConfigured;
    if (remoteDiscoveryAttempted != null)
      result.remoteDiscoveryAttempted = remoteDiscoveryAttempted;
    if (discoverySucceeded != null)
      result.discoverySucceeded = discoverySucceeded;
    if (importedServers != null) result.importedServers = importedServers;
    if (skippedServers != null) result.skippedServers = skippedServers;
    if (refusedServers != null) result.refusedServers = refusedServers;
    if (toolPolicy != null) result.toolPolicy = toolPolicy;
    if (deviceId != null) result.deviceId = deviceId;
    if (publicKeyFingerprint != null)
      result.publicKeyFingerprint = publicKeyFingerprint;
    if (tokenId != null) result.tokenId = tokenId;
    if (scopes != null) result.scopes.addAll(scopes);
    return result;
  }

  AuditPayload._();

  factory AuditPayload.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AuditPayload()..mergeFromBuffer(data, registry);
  factory AuditPayload.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AuditPayload()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AuditPayload',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: AuditPayload.$_createMessage)
    ..aE<AuditPayloadState>(1, _omitFieldNames ? '' : 'state',
        enumValues: AuditPayloadState.values)
    ..aOS(2, _omitFieldNames ? '' : 'toolName')
    ..aOS(3, _omitFieldNames ? '' : 'serverName')
    ..aOS(4, _omitFieldNames ? '' : 'phase')
    ..aOS(5, _omitFieldNames ? '' : 'status')
    ..aOS(6, _omitFieldNames ? '' : 'reason')
    ..aInt64(7, _omitFieldNames ? '' : 'durationMs')
    ..aOS(8, _omitFieldNames ? '' : 'errorCode')
    ..aOS(9, _omitFieldNames ? '' : 'provider')
    ..aOS(10, _omitFieldNames ? '' : 'displayName')
    ..aOB(11, _omitFieldNames ? '' : 'unattended')
    ..aOS(12, _omitFieldNames ? '' : 'automationId')
    ..aOS(13, _omitFieldNames ? '' : 'automationName')
    ..aOS(14, _omitFieldNames ? '' : 'method')
    ..aOS(15, _omitFieldNames ? '' : 'requestId')
    ..aInt64(16, _omitFieldNames ? '' : 'deletedRuns')
    ..aInt64(17, _omitFieldNames ? '' : 'deletedMessages')
    ..aOS(18, _omitFieldNames ? '' : 'decisionComment')
    ..aOB(19, _omitFieldNames ? '' : 'decisionCommentTruncated')
    ..aOS(20, _omitFieldNames ? '' : 'denialReason')
    ..aOB(21, _omitFieldNames ? '' : 'denialReasonTruncated')
    ..aOS(22, _omitFieldNames ? '' : 'endpointHost')
    ..pc<$2.EgressDataCategory>(
        23, _omitFieldNames ? '' : 'egressDataCategories', $pb.PbFieldType.KE,
        valueOf: $2.EgressDataCategory.valueOf,
        enumValues: $2.EgressDataCategory.values,
        defaultEnumValue:
            $2.EgressDataCategory.EGRESS_DATA_CATEGORY_UNSPECIFIED)
    ..aI(24, _omitFieldNames ? '' : 'egressDecisionVersion')
    ..aOM<$1.Timestamp>(25, _omitFieldNames ? '' : 'egressConsentGrantedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOS(26, _omitFieldNames ? '' : 'mcpServerTier')
    ..aOS(27, _omitFieldNames ? '' : 'mcpServerUrl')
    ..aOB(28, _omitFieldNames ? '' : 'adopted')
    ..aOB(29, _omitFieldNames ? '' : 'tokenConfigured')
    ..aOB(30, _omitFieldNames ? '' : 'remoteDiscoveryAttempted')
    ..aOB(31, _omitFieldNames ? '' : 'discoverySucceeded')
    ..aInt64(32, _omitFieldNames ? '' : 'importedServers')
    ..aInt64(33, _omitFieldNames ? '' : 'skippedServers')
    ..aInt64(34, _omitFieldNames ? '' : 'refusedServers')
    ..aOS(35, _omitFieldNames ? '' : 'toolPolicy')
    ..aOS(36, _omitFieldNames ? '' : 'deviceId')
    ..aOS(37, _omitFieldNames ? '' : 'publicKeyFingerprint')
    ..aOS(38, _omitFieldNames ? '' : 'tokenId')
    ..pPS(39, _omitFieldNames ? '' : 'scopes')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AuditPayload clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AuditPayload copyWith(void Function(AuditPayload) updates) =>
      super.copyWith((message) => updates(message as AuditPayload))
          as AuditPayload;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AuditPayload() / AuditPayload.new instead')
  static AuditPayload create() => AuditPayload._();
  static $pb.GeneratedMessage $_createMessage() => AuditPayload._();
  @$core.override
  AuditPayload createEmptyInstance() => AuditPayload._();
  @$core.pragma('dart2js:noInline')
  static AuditPayload getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<AuditPayload>(
          AuditPayload.$_createMessage);
  static AuditPayload? _defaultInstance;

  @$pb.TagNumber(1)
  AuditPayloadState get state => $_getN(0);
  @$pb.TagNumber(1)
  set state(AuditPayloadState value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasState() => $_has(0);
  @$pb.TagNumber(1)
  void clearState() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get toolName => $_getSZ(1);
  @$pb.TagNumber(2)
  set toolName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasToolName() => $_has(1);
  @$pb.TagNumber(2)
  void clearToolName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get serverName => $_getSZ(2);
  @$pb.TagNumber(3)
  set serverName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasServerName() => $_has(2);
  @$pb.TagNumber(3)
  void clearServerName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get phase => $_getSZ(3);
  @$pb.TagNumber(4)
  set phase($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasPhase() => $_has(3);
  @$pb.TagNumber(4)
  void clearPhase() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get status => $_getSZ(4);
  @$pb.TagNumber(5)
  set status($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasStatus() => $_has(4);
  @$pb.TagNumber(5)
  void clearStatus() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get reason => $_getSZ(5);
  @$pb.TagNumber(6)
  set reason($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasReason() => $_has(5);
  @$pb.TagNumber(6)
  void clearReason() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get durationMs => $_getI64(6);
  @$pb.TagNumber(7)
  set durationMs($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasDurationMs() => $_has(6);
  @$pb.TagNumber(7)
  void clearDurationMs() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get errorCode => $_getSZ(7);
  @$pb.TagNumber(8)
  set errorCode($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasErrorCode() => $_has(7);
  @$pb.TagNumber(8)
  void clearErrorCode() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get provider => $_getSZ(8);
  @$pb.TagNumber(9)
  set provider($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasProvider() => $_has(8);
  @$pb.TagNumber(9)
  void clearProvider() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get displayName => $_getSZ(9);
  @$pb.TagNumber(10)
  set displayName($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasDisplayName() => $_has(9);
  @$pb.TagNumber(10)
  void clearDisplayName() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.bool get unattended => $_getBF(10);
  @$pb.TagNumber(11)
  set unattended($core.bool value) => $_setBool(10, value);
  @$pb.TagNumber(11)
  $core.bool hasUnattended() => $_has(10);
  @$pb.TagNumber(11)
  void clearUnattended() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.String get automationId => $_getSZ(11);
  @$pb.TagNumber(12)
  set automationId($core.String value) => $_setString(11, value);
  @$pb.TagNumber(12)
  $core.bool hasAutomationId() => $_has(11);
  @$pb.TagNumber(12)
  void clearAutomationId() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.String get automationName => $_getSZ(12);
  @$pb.TagNumber(13)
  set automationName($core.String value) => $_setString(12, value);
  @$pb.TagNumber(13)
  $core.bool hasAutomationName() => $_has(12);
  @$pb.TagNumber(13)
  void clearAutomationName() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.String get method => $_getSZ(13);
  @$pb.TagNumber(14)
  set method($core.String value) => $_setString(13, value);
  @$pb.TagNumber(14)
  $core.bool hasMethod() => $_has(13);
  @$pb.TagNumber(14)
  void clearMethod() => $_clearField(14);

  @$pb.TagNumber(15)
  $core.String get requestId => $_getSZ(14);
  @$pb.TagNumber(15)
  set requestId($core.String value) => $_setString(14, value);
  @$pb.TagNumber(15)
  $core.bool hasRequestId() => $_has(14);
  @$pb.TagNumber(15)
  void clearRequestId() => $_clearField(15);

  @$pb.TagNumber(16)
  $fixnum.Int64 get deletedRuns => $_getI64(15);
  @$pb.TagNumber(16)
  set deletedRuns($fixnum.Int64 value) => $_setInt64(15, value);
  @$pb.TagNumber(16)
  $core.bool hasDeletedRuns() => $_has(15);
  @$pb.TagNumber(16)
  void clearDeletedRuns() => $_clearField(16);

  @$pb.TagNumber(17)
  $fixnum.Int64 get deletedMessages => $_getI64(16);
  @$pb.TagNumber(17)
  set deletedMessages($fixnum.Int64 value) => $_setInt64(16, value);
  @$pb.TagNumber(17)
  $core.bool hasDeletedMessages() => $_has(16);
  @$pb.TagNumber(17)
  void clearDeletedMessages() => $_clearField(17);

  /// Human-authored approval rationale, disclosed only for the two decision
  /// actions a person takes: decision_comment for approval.approved and
  /// denial_reason for approval.denied. Each carries the bounded (<= 512 byte)
  /// copy the approvals writer stored, never raw payload JSON and never the
  /// tool-policy `reason` above.
  ///
  /// Presence is the answer, not the value: a present empty string means the
  /// person decided and typed nothing, while an absent field means no human
  /// rationale was ever recorded for the row (an unattended automation grant,
  /// an expiry, a consumption) or that the stored value failed the read API's
  /// own checks.
  ///
  /// The *_truncated flags are present only when the stored audit payload
  /// itself carried that exact boolean; they report the writer's truncation,
  /// and this read path never truncates or repairs a value of its own.
  @$pb.TagNumber(18)
  $core.String get decisionComment => $_getSZ(17);
  @$pb.TagNumber(18)
  set decisionComment($core.String value) => $_setString(17, value);
  @$pb.TagNumber(18)
  $core.bool hasDecisionComment() => $_has(17);
  @$pb.TagNumber(18)
  void clearDecisionComment() => $_clearField(18);

  @$pb.TagNumber(19)
  $core.bool get decisionCommentTruncated => $_getBF(18);
  @$pb.TagNumber(19)
  set decisionCommentTruncated($core.bool value) => $_setBool(18, value);
  @$pb.TagNumber(19)
  $core.bool hasDecisionCommentTruncated() => $_has(18);
  @$pb.TagNumber(19)
  void clearDecisionCommentTruncated() => $_clearField(19);

  @$pb.TagNumber(20)
  $core.String get denialReason => $_getSZ(19);
  @$pb.TagNumber(20)
  set denialReason($core.String value) => $_setString(19, value);
  @$pb.TagNumber(20)
  $core.bool hasDenialReason() => $_has(19);
  @$pb.TagNumber(20)
  void clearDenialReason() => $_clearField(20);

  @$pb.TagNumber(21)
  $core.bool get denialReasonTruncated => $_getBF(20);
  @$pb.TagNumber(21)
  set denialReasonTruncated($core.bool value) => $_setBool(20, value);
  @$pb.TagNumber(21)
  $core.bool hasDenialReasonTruncated() => $_has(20);
  @$pb.TagNumber(21)
  void clearDenialReasonTruncated() => $_clearField(21);

  @$pb.TagNumber(22)
  $core.String get endpointHost => $_getSZ(21);
  @$pb.TagNumber(22)
  set endpointHost($core.String value) => $_setString(21, value);
  @$pb.TagNumber(22)
  $core.bool hasEndpointHost() => $_has(21);
  @$pb.TagNumber(22)
  void clearEndpointHost() => $_clearField(22);

  @$pb.TagNumber(23)
  $pb.PbList<$2.EgressDataCategory> get egressDataCategories => $_getList(22);

  @$pb.TagNumber(24)
  $core.int get egressDecisionVersion => $_getIZ(23);
  @$pb.TagNumber(24)
  set egressDecisionVersion($core.int value) => $_setSignedInt32(23, value);
  @$pb.TagNumber(24)
  $core.bool hasEgressDecisionVersion() => $_has(23);
  @$pb.TagNumber(24)
  void clearEgressDecisionVersion() => $_clearField(24);

  @$pb.TagNumber(25)
  $1.Timestamp get egressConsentGrantedAt => $_getN(24);
  @$pb.TagNumber(25)
  set egressConsentGrantedAt($1.Timestamp value) => $_setField(25, value);
  @$pb.TagNumber(25)
  $core.bool hasEgressConsentGrantedAt() => $_has(24);
  @$pb.TagNumber(25)
  void clearEgressConsentGrantedAt() => $_clearField(25);
  @$pb.TagNumber(25)
  $1.Timestamp ensureEgressConsentGrantedAt() => $_ensure(24);

  /// MCP registry fields. server_name (3) and tool_name (2) above are reused
  /// rather than duplicated; provider (9) and display_name (10) are the
  /// integration.* fields and are deliberately not reused here since an MCP
  /// server is not an integration.
  @$pb.TagNumber(26)
  $core.String get mcpServerTier => $_getSZ(25);
  @$pb.TagNumber(26)
  set mcpServerTier($core.String value) => $_setString(25, value);
  @$pb.TagNumber(26)
  $core.bool hasMcpServerTier() => $_has(25);
  @$pb.TagNumber(26)
  void clearMcpServerTier() => $_clearField(26);

  @$pb.TagNumber(27)
  $core.String get mcpServerUrl => $_getSZ(26);
  @$pb.TagNumber(27)
  set mcpServerUrl($core.String value) => $_setString(26, value);
  @$pb.TagNumber(27)
  $core.bool hasMcpServerUrl() => $_has(26);
  @$pb.TagNumber(27)
  void clearMcpServerUrl() => $_clearField(27);

  @$pb.TagNumber(28)
  $core.bool get adopted => $_getBF(27);
  @$pb.TagNumber(28)
  set adopted($core.bool value) => $_setBool(27, value);
  @$pb.TagNumber(28)
  $core.bool hasAdopted() => $_has(27);
  @$pb.TagNumber(28)
  void clearAdopted() => $_clearField(28);

  @$pb.TagNumber(29)
  $core.bool get tokenConfigured => $_getBF(28);
  @$pb.TagNumber(29)
  set tokenConfigured($core.bool value) => $_setBool(28, value);
  @$pb.TagNumber(29)
  $core.bool hasTokenConfigured() => $_has(28);
  @$pb.TagNumber(29)
  void clearTokenConfigured() => $_clearField(29);

  @$pb.TagNumber(30)
  $core.bool get remoteDiscoveryAttempted => $_getBF(29);
  @$pb.TagNumber(30)
  set remoteDiscoveryAttempted($core.bool value) => $_setBool(29, value);
  @$pb.TagNumber(30)
  $core.bool hasRemoteDiscoveryAttempted() => $_has(29);
  @$pb.TagNumber(30)
  void clearRemoteDiscoveryAttempted() => $_clearField(30);

  @$pb.TagNumber(31)
  $core.bool get discoverySucceeded => $_getBF(30);
  @$pb.TagNumber(31)
  set discoverySucceeded($core.bool value) => $_setBool(30, value);
  @$pb.TagNumber(31)
  $core.bool hasDiscoverySucceeded() => $_has(30);
  @$pb.TagNumber(31)
  void clearDiscoverySucceeded() => $_clearField(31);

  @$pb.TagNumber(32)
  $fixnum.Int64 get importedServers => $_getI64(31);
  @$pb.TagNumber(32)
  set importedServers($fixnum.Int64 value) => $_setInt64(31, value);
  @$pb.TagNumber(32)
  $core.bool hasImportedServers() => $_has(31);
  @$pb.TagNumber(32)
  void clearImportedServers() => $_clearField(32);

  @$pb.TagNumber(33)
  $fixnum.Int64 get skippedServers => $_getI64(32);
  @$pb.TagNumber(33)
  set skippedServers($fixnum.Int64 value) => $_setInt64(32, value);
  @$pb.TagNumber(33)
  $core.bool hasSkippedServers() => $_has(32);
  @$pb.TagNumber(33)
  void clearSkippedServers() => $_clearField(33);

  @$pb.TagNumber(34)
  $fixnum.Int64 get refusedServers => $_getI64(33);
  @$pb.TagNumber(34)
  set refusedServers($fixnum.Int64 value) => $_setInt64(33, value);
  @$pb.TagNumber(34)
  $core.bool hasRefusedServers() => $_has(33);
  @$pb.TagNumber(34)
  void clearRefusedServers() => $_clearField(34);

  @$pb.TagNumber(35)
  $core.String get toolPolicy => $_getSZ(34);
  @$pb.TagNumber(35)
  set toolPolicy($core.String value) => $_setString(34, value);
  @$pb.TagNumber(35)
  $core.bool hasToolPolicy() => $_has(34);
  @$pb.TagNumber(35)
  void clearToolPolicy() => $_clearField(35);

  /// Device identity and pairing fields (SEC-001). Content-free metadata only:
  /// never carries raw tokens, token hashes, pairing codes, or signatures.
  @$pb.TagNumber(36)
  $core.String get deviceId => $_getSZ(35);
  @$pb.TagNumber(36)
  set deviceId($core.String value) => $_setString(35, value);
  @$pb.TagNumber(36)
  $core.bool hasDeviceId() => $_has(35);
  @$pb.TagNumber(36)
  void clearDeviceId() => $_clearField(36);

  @$pb.TagNumber(37)
  $core.String get publicKeyFingerprint => $_getSZ(36);
  @$pb.TagNumber(37)
  set publicKeyFingerprint($core.String value) => $_setString(36, value);
  @$pb.TagNumber(37)
  $core.bool hasPublicKeyFingerprint() => $_has(36);
  @$pb.TagNumber(37)
  void clearPublicKeyFingerprint() => $_clearField(37);

  @$pb.TagNumber(38)
  $core.String get tokenId => $_getSZ(37);
  @$pb.TagNumber(38)
  set tokenId($core.String value) => $_setString(37, value);
  @$pb.TagNumber(38)
  $core.bool hasTokenId() => $_has(37);
  @$pb.TagNumber(38)
  void clearTokenId() => $_clearField(38);

  @$pb.TagNumber(39)
  $pb.PbList<$core.String> get scopes => $_getList(38);
}

class AuditEntry extends $pb.GeneratedMessage {
  factory AuditEntry({
    $core.String? auditId,
    $core.String? correlationId,
    $core.String? actorType,
    $core.String? actorId,
    $core.String? action,
    $core.String? target,
    AuditPayload? payload,
    $1.Timestamp? createdAt,
  }) {
    final result = AuditEntry._();
    if (auditId != null) result.auditId = auditId;
    if (correlationId != null) result.correlationId = correlationId;
    if (actorType != null) result.actorType = actorType;
    if (actorId != null) result.actorId = actorId;
    if (action != null) result.action = action;
    if (target != null) result.target = target;
    if (payload != null) result.payload = payload;
    if (createdAt != null) result.createdAt = createdAt;
    return result;
  }

  AuditEntry._();

  factory AuditEntry.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AuditEntry()..mergeFromBuffer(data, registry);
  factory AuditEntry.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AuditEntry()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AuditEntry',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: AuditEntry.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'auditId')
    ..aOS(2, _omitFieldNames ? '' : 'correlationId')
    ..aOS(3, _omitFieldNames ? '' : 'actorType')
    ..aOS(4, _omitFieldNames ? '' : 'actorId')
    ..aOS(5, _omitFieldNames ? '' : 'action')
    ..aOS(6, _omitFieldNames ? '' : 'target')
    ..aOM<AuditPayload>(7, _omitFieldNames ? '' : 'payload',
        subBuilder: AuditPayload.$_createMessage)
    ..aOM<$1.Timestamp>(8, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AuditEntry clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AuditEntry copyWith(void Function(AuditEntry) updates) =>
      super.copyWith((message) => updates(message as AuditEntry)) as AuditEntry;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AuditEntry() / AuditEntry.new instead')
  static AuditEntry create() => AuditEntry._();
  static $pb.GeneratedMessage $_createMessage() => AuditEntry._();
  @$core.override
  AuditEntry createEmptyInstance() => AuditEntry._();
  @$core.pragma('dart2js:noInline')
  static AuditEntry getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AuditEntry>(AuditEntry.$_createMessage);
  static AuditEntry? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get auditId => $_getSZ(0);
  @$pb.TagNumber(1)
  set auditId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAuditId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAuditId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get correlationId => $_getSZ(1);
  @$pb.TagNumber(2)
  set correlationId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCorrelationId() => $_has(1);
  @$pb.TagNumber(2)
  void clearCorrelationId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get actorType => $_getSZ(2);
  @$pb.TagNumber(3)
  set actorType($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasActorType() => $_has(2);
  @$pb.TagNumber(3)
  void clearActorType() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get actorId => $_getSZ(3);
  @$pb.TagNumber(4)
  set actorId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasActorId() => $_has(3);
  @$pb.TagNumber(4)
  void clearActorId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get action => $_getSZ(4);
  @$pb.TagNumber(5)
  set action($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAction() => $_has(4);
  @$pb.TagNumber(5)
  void clearAction() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get target => $_getSZ(5);
  @$pb.TagNumber(6)
  set target($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasTarget() => $_has(5);
  @$pb.TagNumber(6)
  void clearTarget() => $_clearField(6);

  @$pb.TagNumber(7)
  AuditPayload get payload => $_getN(6);
  @$pb.TagNumber(7)
  set payload(AuditPayload value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasPayload() => $_has(6);
  @$pb.TagNumber(7)
  void clearPayload() => $_clearField(7);
  @$pb.TagNumber(7)
  AuditPayload ensurePayload() => $_ensure(6);

  @$pb.TagNumber(8)
  $1.Timestamp get createdAt => $_getN(7);
  @$pb.TagNumber(8)
  set createdAt($1.Timestamp value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasCreatedAt() => $_has(7);
  @$pb.TagNumber(8)
  void clearCreatedAt() => $_clearField(8);
  @$pb.TagNumber(8)
  $1.Timestamp ensureCreatedAt() => $_ensure(7);
}

class ListAuditEntriesRequest extends $pb.GeneratedMessage {
  factory ListAuditEntriesRequest({
    $core.String? correlationId,
    $core.String? action,
    $1.Timestamp? createdAtStart,
    $1.Timestamp? createdAtEnd,
    AuditOrder? order,
    $2.PageRequest? page,
  }) {
    final result = ListAuditEntriesRequest._();
    if (correlationId != null) result.correlationId = correlationId;
    if (action != null) result.action = action;
    if (createdAtStart != null) result.createdAtStart = createdAtStart;
    if (createdAtEnd != null) result.createdAtEnd = createdAtEnd;
    if (order != null) result.order = order;
    if (page != null) result.page = page;
    return result;
  }

  ListAuditEntriesRequest._();

  factory ListAuditEntriesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAuditEntriesRequest()..mergeFromBuffer(data, registry);
  factory ListAuditEntriesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAuditEntriesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListAuditEntriesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListAuditEntriesRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'correlationId')
    ..aOS(2, _omitFieldNames ? '' : 'action')
    ..aOM<$1.Timestamp>(3, _omitFieldNames ? '' : 'createdAtStart',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(4, _omitFieldNames ? '' : 'createdAtEnd',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aE<AuditOrder>(5, _omitFieldNames ? '' : 'order',
        enumValues: AuditOrder.values)
    ..aOM<$2.PageRequest>(6, _omitFieldNames ? '' : 'page',
        subBuilder: $2.PageRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAuditEntriesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAuditEntriesRequest copyWith(
          void Function(ListAuditEntriesRequest) updates) =>
      super.copyWith((message) => updates(message as ListAuditEntriesRequest))
          as ListAuditEntriesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListAuditEntriesRequest() / ListAuditEntriesRequest.new instead')
  static ListAuditEntriesRequest create() => ListAuditEntriesRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListAuditEntriesRequest._();
  @$core.override
  ListAuditEntriesRequest createEmptyInstance() => ListAuditEntriesRequest._();
  @$core.pragma('dart2js:noInline')
  static ListAuditEntriesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListAuditEntriesRequest>(
          ListAuditEntriesRequest.$_createMessage);
  static ListAuditEntriesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get correlationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set correlationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCorrelationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearCorrelationId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get action => $_getSZ(1);
  @$pb.TagNumber(2)
  set action($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAction() => $_has(1);
  @$pb.TagNumber(2)
  void clearAction() => $_clearField(2);

  /// Inclusive lower bound on created_at.
  @$pb.TagNumber(3)
  $1.Timestamp get createdAtStart => $_getN(2);
  @$pb.TagNumber(3)
  set createdAtStart($1.Timestamp value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasCreatedAtStart() => $_has(2);
  @$pb.TagNumber(3)
  void clearCreatedAtStart() => $_clearField(3);
  @$pb.TagNumber(3)
  $1.Timestamp ensureCreatedAtStart() => $_ensure(2);

  /// Exclusive upper bound on created_at.
  @$pb.TagNumber(4)
  $1.Timestamp get createdAtEnd => $_getN(3);
  @$pb.TagNumber(4)
  set createdAtEnd($1.Timestamp value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasCreatedAtEnd() => $_has(3);
  @$pb.TagNumber(4)
  void clearCreatedAtEnd() => $_clearField(4);
  @$pb.TagNumber(4)
  $1.Timestamp ensureCreatedAtEnd() => $_ensure(3);

  /// Unspecified means descending.
  @$pb.TagNumber(5)
  AuditOrder get order => $_getN(4);
  @$pb.TagNumber(5)
  set order(AuditOrder value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasOrder() => $_has(4);
  @$pb.TagNumber(5)
  void clearOrder() => $_clearField(5);

  @$pb.TagNumber(6)
  $2.PageRequest get page => $_getN(5);
  @$pb.TagNumber(6)
  set page($2.PageRequest value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasPage() => $_has(5);
  @$pb.TagNumber(6)
  void clearPage() => $_clearField(6);
  @$pb.TagNumber(6)
  $2.PageRequest ensurePage() => $_ensure(5);
}

class ListAuditEntriesResponse extends $pb.GeneratedMessage {
  factory ListAuditEntriesResponse({
    $core.Iterable<AuditEntry>? entries,
    $2.PageResponse? page,
  }) {
    final result = ListAuditEntriesResponse._();
    if (entries != null) result.entries.addAll(entries);
    if (page != null) result.page = page;
    return result;
  }

  ListAuditEntriesResponse._();

  factory ListAuditEntriesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAuditEntriesResponse()..mergeFromBuffer(data, registry);
  factory ListAuditEntriesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAuditEntriesResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListAuditEntriesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListAuditEntriesResponse.$_createMessage)
    ..pPM<AuditEntry>(1, _omitFieldNames ? '' : 'entries',
        subBuilder: AuditEntry.$_createMessage)
    ..aOM<$2.PageResponse>(2, _omitFieldNames ? '' : 'page',
        subBuilder: $2.PageResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAuditEntriesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAuditEntriesResponse copyWith(
          void Function(ListAuditEntriesResponse) updates) =>
      super.copyWith((message) => updates(message as ListAuditEntriesResponse))
          as ListAuditEntriesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListAuditEntriesResponse() / ListAuditEntriesResponse.new instead')
  static ListAuditEntriesResponse create() => ListAuditEntriesResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListAuditEntriesResponse._();
  @$core.override
  ListAuditEntriesResponse createEmptyInstance() =>
      ListAuditEntriesResponse._();
  @$core.pragma('dart2js:noInline')
  static ListAuditEntriesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListAuditEntriesResponse>(
          ListAuditEntriesResponse.$_createMessage);
  static ListAuditEntriesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<AuditEntry> get entries => $_getList(0);

  @$pb.TagNumber(2)
  $2.PageResponse get page => $_getN(1);
  @$pb.TagNumber(2)
  set page($2.PageResponse value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPage() => $_has(1);
  @$pb.TagNumber(2)
  void clearPage() => $_clearField(2);
  @$pb.TagNumber(2)
  $2.PageResponse ensurePage() => $_ensure(1);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
