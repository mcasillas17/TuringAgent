// This is a generated file - do not edit.
//
// Generated from turing/v1/xtools.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;
import 'package:protobuf/well_known_types/google/protobuf/struct.pb.dart' as $2;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as $1;

import 'common.pbenum.dart' as $3;
import 'xtools.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'xtools.pbenum.dart';

class XToolScanFinding extends $pb.GeneratedMessage {
  factory XToolScanFinding({
    XToolScanSeverity? severity,
    $core.String? code,
    $core.int? line,
    $core.String? message,
  }) {
    final result = XToolScanFinding._();
    if (severity != null) result.severity = severity;
    if (code != null) result.code = code;
    if (line != null) result.line = line;
    if (message != null) result.message = message;
    return result;
  }

  XToolScanFinding._();

  factory XToolScanFinding.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      XToolScanFinding()..mergeFromBuffer(data, registry);
  factory XToolScanFinding.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      XToolScanFinding()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'XToolScanFinding',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: XToolScanFinding.$_createMessage)
    ..aE<XToolScanSeverity>(1, _omitFieldNames ? '' : 'severity',
        enumValues: XToolScanSeverity.values)
    ..aOS(2, _omitFieldNames ? '' : 'code')
    ..aI(3, _omitFieldNames ? '' : 'line')
    ..aOS(4, _omitFieldNames ? '' : 'message')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  XToolScanFinding clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  XToolScanFinding copyWith(void Function(XToolScanFinding) updates) =>
      super.copyWith((message) => updates(message as XToolScanFinding))
          as XToolScanFinding;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use XToolScanFinding() / XToolScanFinding.new instead')
  static XToolScanFinding create() => XToolScanFinding._();
  static $pb.GeneratedMessage $_createMessage() => XToolScanFinding._();
  @$core.override
  XToolScanFinding createEmptyInstance() => XToolScanFinding._();
  @$core.pragma('dart2js:noInline')
  static XToolScanFinding getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<XToolScanFinding>(
          XToolScanFinding.$_createMessage);
  static XToolScanFinding? _defaultInstance;

  @$pb.TagNumber(1)
  XToolScanSeverity get severity => $_getN(0);
  @$pb.TagNumber(1)
  set severity(XToolScanSeverity value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSeverity() => $_has(0);
  @$pb.TagNumber(1)
  void clearSeverity() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get code => $_getSZ(1);
  @$pb.TagNumber(2)
  set code($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCode() => $_has(1);
  @$pb.TagNumber(2)
  void clearCode() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get line => $_getIZ(2);
  @$pb.TagNumber(3)
  set line($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasLine() => $_has(2);
  @$pb.TagNumber(3)
  void clearLine() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get message => $_getSZ(3);
  @$pb.TagNumber(4)
  set message($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasMessage() => $_has(3);
  @$pb.TagNumber(4)
  void clearMessage() => $_clearField(4);
}

/// One versioned, SHA-256 hash-bound custom executable tool candidate (XTOOL-002).
class ToolCandidate extends $pb.GeneratedMessage {
  factory ToolCandidate({
    $core.String? candidateId,
    $core.String? name,
    $core.String? displayName,
    $core.String? description,
    XToolRuntime? runtime,
    $core.String? inputSchemaJson,
    $core.String? sourceCode,
    $core.String? sourceSha256,
    $core.Iterable<$core.String>? declaredEnv,
    $core.int? timeoutMs,
    $core.int? maxOutputBytes,
    $core.Iterable<XToolScanFinding>? scanFindings,
    XToolCandidateStatus? status,
    $core.bool? enabled,
    $core.String? approvedSourceSha256,
    $1.Timestamp? approvedAt,
    $1.Timestamp? rejectedAt,
    $core.String? rejectionReason,
    XToolCandidateOrigin? origin,
    $core.String? proposedBySessionId,
    $core.String? proposedByRunId,
    $core.String? previousSourceCode,
    $core.String? previousSourceSha256,
    $core.String? sourceDiff,
    $1.Timestamp? createdAt,
    $1.Timestamp? updatedAt,
  }) {
    final result = ToolCandidate._();
    if (candidateId != null) result.candidateId = candidateId;
    if (name != null) result.name = name;
    if (displayName != null) result.displayName = displayName;
    if (description != null) result.description = description;
    if (runtime != null) result.runtime = runtime;
    if (inputSchemaJson != null) result.inputSchemaJson = inputSchemaJson;
    if (sourceCode != null) result.sourceCode = sourceCode;
    if (sourceSha256 != null) result.sourceSha256 = sourceSha256;
    if (declaredEnv != null) result.declaredEnv.addAll(declaredEnv);
    if (timeoutMs != null) result.timeoutMs = timeoutMs;
    if (maxOutputBytes != null) result.maxOutputBytes = maxOutputBytes;
    if (scanFindings != null) result.scanFindings.addAll(scanFindings);
    if (status != null) result.status = status;
    if (enabled != null) result.enabled = enabled;
    if (approvedSourceSha256 != null)
      result.approvedSourceSha256 = approvedSourceSha256;
    if (approvedAt != null) result.approvedAt = approvedAt;
    if (rejectedAt != null) result.rejectedAt = rejectedAt;
    if (rejectionReason != null) result.rejectionReason = rejectionReason;
    if (origin != null) result.origin = origin;
    if (proposedBySessionId != null)
      result.proposedBySessionId = proposedBySessionId;
    if (proposedByRunId != null) result.proposedByRunId = proposedByRunId;
    if (previousSourceCode != null)
      result.previousSourceCode = previousSourceCode;
    if (previousSourceSha256 != null)
      result.previousSourceSha256 = previousSourceSha256;
    if (sourceDiff != null) result.sourceDiff = sourceDiff;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    return result;
  }

  ToolCandidate._();

  factory ToolCandidate.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ToolCandidate()..mergeFromBuffer(data, registry);
  factory ToolCandidate.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ToolCandidate()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ToolCandidate',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ToolCandidate.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'candidateId')
    ..aOS(2, _omitFieldNames ? '' : 'name')
    ..aOS(3, _omitFieldNames ? '' : 'displayName')
    ..aOS(4, _omitFieldNames ? '' : 'description')
    ..aE<XToolRuntime>(5, _omitFieldNames ? '' : 'runtime',
        enumValues: XToolRuntime.values)
    ..aOS(6, _omitFieldNames ? '' : 'inputSchemaJson')
    ..aOS(7, _omitFieldNames ? '' : 'sourceCode')
    ..aOS(8, _omitFieldNames ? '' : 'sourceSha256')
    ..pPS(9, _omitFieldNames ? '' : 'declaredEnv')
    ..aI(10, _omitFieldNames ? '' : 'timeoutMs')
    ..aI(11, _omitFieldNames ? '' : 'maxOutputBytes')
    ..pPM<XToolScanFinding>(12, _omitFieldNames ? '' : 'scanFindings',
        subBuilder: XToolScanFinding.$_createMessage)
    ..aE<XToolCandidateStatus>(13, _omitFieldNames ? '' : 'status',
        enumValues: XToolCandidateStatus.values)
    ..aOB(14, _omitFieldNames ? '' : 'enabled')
    ..aOS(15, _omitFieldNames ? '' : 'approvedSourceSha256')
    ..aOM<$1.Timestamp>(16, _omitFieldNames ? '' : 'approvedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(17, _omitFieldNames ? '' : 'rejectedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOS(18, _omitFieldNames ? '' : 'rejectionReason')
    ..aE<XToolCandidateOrigin>(19, _omitFieldNames ? '' : 'origin',
        enumValues: XToolCandidateOrigin.values)
    ..aOS(20, _omitFieldNames ? '' : 'proposedBySessionId')
    ..aOS(21, _omitFieldNames ? '' : 'proposedByRunId')
    ..aOS(22, _omitFieldNames ? '' : 'previousSourceCode')
    ..aOS(23, _omitFieldNames ? '' : 'previousSourceSha256')
    ..aOS(24, _omitFieldNames ? '' : 'sourceDiff')
    ..aOM<$1.Timestamp>(25, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(26, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ToolCandidate clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ToolCandidate copyWith(void Function(ToolCandidate) updates) =>
      super.copyWith((message) => updates(message as ToolCandidate))
          as ToolCandidate;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ToolCandidate() / ToolCandidate.new instead')
  static ToolCandidate create() => ToolCandidate._();
  static $pb.GeneratedMessage $_createMessage() => ToolCandidate._();
  @$core.override
  ToolCandidate createEmptyInstance() => ToolCandidate._();
  @$core.pragma('dart2js:noInline')
  static ToolCandidate getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ToolCandidate>(
          ToolCandidate.$_createMessage);
  static ToolCandidate? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get candidateId => $_getSZ(0);
  @$pb.TagNumber(1)
  set candidateId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCandidateId() => $_has(0);
  @$pb.TagNumber(1)
  void clearCandidateId() => $_clearField(1);

  /// Identifier under the xtools pseudo-server (exposed as `xtools.<name>`).
  @$pb.TagNumber(2)
  $core.String get name => $_getSZ(1);
  @$pb.TagNumber(2)
  set name($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasName() => $_has(1);
  @$pb.TagNumber(2)
  void clearName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get displayName => $_getSZ(2);
  @$pb.TagNumber(3)
  set displayName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDisplayName() => $_has(2);
  @$pb.TagNumber(3)
  void clearDisplayName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get description => $_getSZ(3);
  @$pb.TagNumber(4)
  set description($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasDescription() => $_has(3);
  @$pb.TagNumber(4)
  void clearDescription() => $_clearField(4);

  @$pb.TagNumber(5)
  XToolRuntime get runtime => $_getN(4);
  @$pb.TagNumber(5)
  set runtime(XToolRuntime value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasRuntime() => $_has(4);
  @$pb.TagNumber(5)
  void clearRuntime() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get inputSchemaJson => $_getSZ(5);
  @$pb.TagNumber(6)
  set inputSchemaJson($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasInputSchemaJson() => $_has(5);
  @$pb.TagNumber(6)
  void clearInputSchemaJson() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get sourceCode => $_getSZ(6);
  @$pb.TagNumber(7)
  set sourceCode($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasSourceCode() => $_has(6);
  @$pb.TagNumber(7)
  void clearSourceCode() => $_clearField(7);

  /// Lowercase hex SHA-256 of canonical source_code.
  @$pb.TagNumber(8)
  $core.String get sourceSha256 => $_getSZ(7);
  @$pb.TagNumber(8)
  set sourceSha256($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasSourceSha256() => $_has(7);
  @$pb.TagNumber(8)
  void clearSourceSha256() => $_clearField(8);

  /// Declared non-secret environment variable names permitted in the empty-
  /// allowlist sandbox environment (F7). Never accepts credential names.
  @$pb.TagNumber(9)
  $pb.PbList<$core.String> get declaredEnv => $_getList(8);

  /// Requested execution wall-clock limit in milliseconds (bounded by
  /// orchestrator TURING_XTOOLS_TIMEOUT_MS).
  @$pb.TagNumber(10)
  $core.int get timeoutMs => $_getIZ(9);
  @$pb.TagNumber(10)
  set timeoutMs($core.int value) => $_setSignedInt32(9, value);
  @$pb.TagNumber(10)
  $core.bool hasTimeoutMs() => $_has(9);
  @$pb.TagNumber(10)
  void clearTimeoutMs() => $_clearField(10);

  /// Requested combined stdout+stderr cap in bytes (bounded by orchestrator
  /// TURING_XTOOLS_MAX_OUTPUT_BYTES).
  @$pb.TagNumber(11)
  $core.int get maxOutputBytes => $_getIZ(10);
  @$pb.TagNumber(11)
  set maxOutputBytes($core.int value) => $_setSignedInt32(10, value);
  @$pb.TagNumber(11)
  $core.bool hasMaxOutputBytes() => $_has(10);
  @$pb.TagNumber(11)
  void clearMaxOutputBytes() => $_clearField(11);

  @$pb.TagNumber(12)
  $pb.PbList<XToolScanFinding> get scanFindings => $_getList(11);

  @$pb.TagNumber(13)
  XToolCandidateStatus get status => $_getN(12);
  @$pb.TagNumber(13)
  set status(XToolCandidateStatus value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasStatus() => $_has(12);
  @$pb.TagNumber(13)
  void clearStatus() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.bool get enabled => $_getBF(13);
  @$pb.TagNumber(14)
  set enabled($core.bool value) => $_setBool(13, value);
  @$pb.TagNumber(14)
  $core.bool hasEnabled() => $_has(13);
  @$pb.TagNumber(14)
  void clearEnabled() => $_clearField(14);

  @$pb.TagNumber(15)
  $core.String get approvedSourceSha256 => $_getSZ(14);
  @$pb.TagNumber(15)
  set approvedSourceSha256($core.String value) => $_setString(14, value);
  @$pb.TagNumber(15)
  $core.bool hasApprovedSourceSha256() => $_has(14);
  @$pb.TagNumber(15)
  void clearApprovedSourceSha256() => $_clearField(15);

  @$pb.TagNumber(16)
  $1.Timestamp get approvedAt => $_getN(15);
  @$pb.TagNumber(16)
  set approvedAt($1.Timestamp value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasApprovedAt() => $_has(15);
  @$pb.TagNumber(16)
  void clearApprovedAt() => $_clearField(16);
  @$pb.TagNumber(16)
  $1.Timestamp ensureApprovedAt() => $_ensure(15);

  @$pb.TagNumber(17)
  $1.Timestamp get rejectedAt => $_getN(16);
  @$pb.TagNumber(17)
  set rejectedAt($1.Timestamp value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasRejectedAt() => $_has(16);
  @$pb.TagNumber(17)
  void clearRejectedAt() => $_clearField(17);
  @$pb.TagNumber(17)
  $1.Timestamp ensureRejectedAt() => $_ensure(16);

  @$pb.TagNumber(18)
  $core.String get rejectionReason => $_getSZ(17);
  @$pb.TagNumber(18)
  set rejectionReason($core.String value) => $_setString(17, value);
  @$pb.TagNumber(18)
  $core.bool hasRejectionReason() => $_has(17);
  @$pb.TagNumber(18)
  void clearRejectionReason() => $_clearField(18);

  @$pb.TagNumber(19)
  XToolCandidateOrigin get origin => $_getN(18);
  @$pb.TagNumber(19)
  set origin(XToolCandidateOrigin value) => $_setField(19, value);
  @$pb.TagNumber(19)
  $core.bool hasOrigin() => $_has(18);
  @$pb.TagNumber(19)
  void clearOrigin() => $_clearField(19);

  @$pb.TagNumber(20)
  $core.String get proposedBySessionId => $_getSZ(19);
  @$pb.TagNumber(20)
  set proposedBySessionId($core.String value) => $_setString(19, value);
  @$pb.TagNumber(20)
  $core.bool hasProposedBySessionId() => $_has(19);
  @$pb.TagNumber(20)
  void clearProposedBySessionId() => $_clearField(20);

  @$pb.TagNumber(21)
  $core.String get proposedByRunId => $_getSZ(20);
  @$pb.TagNumber(21)
  set proposedByRunId($core.String value) => $_setString(20, value);
  @$pb.TagNumber(21)
  $core.bool hasProposedByRunId() => $_has(20);
  @$pb.TagNumber(21)
  void clearProposedByRunId() => $_clearField(21);

  @$pb.TagNumber(22)
  $core.String get previousSourceCode => $_getSZ(21);
  @$pb.TagNumber(22)
  set previousSourceCode($core.String value) => $_setString(21, value);
  @$pb.TagNumber(22)
  $core.bool hasPreviousSourceCode() => $_has(21);
  @$pb.TagNumber(22)
  void clearPreviousSourceCode() => $_clearField(22);

  @$pb.TagNumber(23)
  $core.String get previousSourceSha256 => $_getSZ(22);
  @$pb.TagNumber(23)
  set previousSourceSha256($core.String value) => $_setString(22, value);
  @$pb.TagNumber(23)
  $core.bool hasPreviousSourceSha256() => $_has(22);
  @$pb.TagNumber(23)
  void clearPreviousSourceSha256() => $_clearField(23);

  /// Unified diff from previous_source_code to source_code for owner review.
  @$pb.TagNumber(24)
  $core.String get sourceDiff => $_getSZ(23);
  @$pb.TagNumber(24)
  set sourceDiff($core.String value) => $_setString(23, value);
  @$pb.TagNumber(24)
  $core.bool hasSourceDiff() => $_has(23);
  @$pb.TagNumber(24)
  void clearSourceDiff() => $_clearField(24);

  @$pb.TagNumber(25)
  $1.Timestamp get createdAt => $_getN(24);
  @$pb.TagNumber(25)
  set createdAt($1.Timestamp value) => $_setField(25, value);
  @$pb.TagNumber(25)
  $core.bool hasCreatedAt() => $_has(24);
  @$pb.TagNumber(25)
  void clearCreatedAt() => $_clearField(25);
  @$pb.TagNumber(25)
  $1.Timestamp ensureCreatedAt() => $_ensure(24);

  @$pb.TagNumber(26)
  $1.Timestamp get updatedAt => $_getN(25);
  @$pb.TagNumber(26)
  set updatedAt($1.Timestamp value) => $_setField(26, value);
  @$pb.TagNumber(26)
  $core.bool hasUpdatedAt() => $_has(25);
  @$pb.TagNumber(26)
  void clearUpdatedAt() => $_clearField(26);
  @$pb.TagNumber(26)
  $1.Timestamp ensureUpdatedAt() => $_ensure(25);
}

class CreateToolCandidateRequest extends $pb.GeneratedMessage {
  factory CreateToolCandidateRequest({
    $core.String? name,
    $core.String? displayName,
    $core.String? description,
    XToolRuntime? runtime,
    $core.String? inputSchemaJson,
    $core.String? sourceCode,
    $core.Iterable<$core.String>? declaredEnv,
    $core.int? timeoutMs,
    $core.int? maxOutputBytes,
  }) {
    final result = CreateToolCandidateRequest._();
    if (name != null) result.name = name;
    if (displayName != null) result.displayName = displayName;
    if (description != null) result.description = description;
    if (runtime != null) result.runtime = runtime;
    if (inputSchemaJson != null) result.inputSchemaJson = inputSchemaJson;
    if (sourceCode != null) result.sourceCode = sourceCode;
    if (declaredEnv != null) result.declaredEnv.addAll(declaredEnv);
    if (timeoutMs != null) result.timeoutMs = timeoutMs;
    if (maxOutputBytes != null) result.maxOutputBytes = maxOutputBytes;
    return result;
  }

  CreateToolCandidateRequest._();

  factory CreateToolCandidateRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateToolCandidateRequest()..mergeFromBuffer(data, registry);
  factory CreateToolCandidateRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateToolCandidateRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateToolCandidateRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CreateToolCandidateRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'name')
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOS(3, _omitFieldNames ? '' : 'description')
    ..aE<XToolRuntime>(4, _omitFieldNames ? '' : 'runtime',
        enumValues: XToolRuntime.values)
    ..aOS(5, _omitFieldNames ? '' : 'inputSchemaJson')
    ..aOS(6, _omitFieldNames ? '' : 'sourceCode')
    ..pPS(7, _omitFieldNames ? '' : 'declaredEnv')
    ..aI(8, _omitFieldNames ? '' : 'timeoutMs')
    ..aI(9, _omitFieldNames ? '' : 'maxOutputBytes')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateToolCandidateRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateToolCandidateRequest copyWith(
          void Function(CreateToolCandidateRequest) updates) =>
      super.copyWith(
              (message) => updates(message as CreateToolCandidateRequest))
          as CreateToolCandidateRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CreateToolCandidateRequest() / CreateToolCandidateRequest.new instead')
  static CreateToolCandidateRequest create() => CreateToolCandidateRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      CreateToolCandidateRequest._();
  @$core.override
  CreateToolCandidateRequest createEmptyInstance() =>
      CreateToolCandidateRequest._();
  @$core.pragma('dart2js:noInline')
  static CreateToolCandidateRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateToolCandidateRequest>(
          CreateToolCandidateRequest.$_createMessage);
  static CreateToolCandidateRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get name => $_getSZ(0);
  @$pb.TagNumber(1)
  set name($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasName() => $_has(0);
  @$pb.TagNumber(1)
  void clearName() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get description => $_getSZ(2);
  @$pb.TagNumber(3)
  set description($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDescription() => $_has(2);
  @$pb.TagNumber(3)
  void clearDescription() => $_clearField(3);

  @$pb.TagNumber(4)
  XToolRuntime get runtime => $_getN(3);
  @$pb.TagNumber(4)
  set runtime(XToolRuntime value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasRuntime() => $_has(3);
  @$pb.TagNumber(4)
  void clearRuntime() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get inputSchemaJson => $_getSZ(4);
  @$pb.TagNumber(5)
  set inputSchemaJson($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasInputSchemaJson() => $_has(4);
  @$pb.TagNumber(5)
  void clearInputSchemaJson() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get sourceCode => $_getSZ(5);
  @$pb.TagNumber(6)
  set sourceCode($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasSourceCode() => $_has(5);
  @$pb.TagNumber(6)
  void clearSourceCode() => $_clearField(6);

  @$pb.TagNumber(7)
  $pb.PbList<$core.String> get declaredEnv => $_getList(6);

  @$pb.TagNumber(8)
  $core.int get timeoutMs => $_getIZ(7);
  @$pb.TagNumber(8)
  set timeoutMs($core.int value) => $_setSignedInt32(7, value);
  @$pb.TagNumber(8)
  $core.bool hasTimeoutMs() => $_has(7);
  @$pb.TagNumber(8)
  void clearTimeoutMs() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.int get maxOutputBytes => $_getIZ(8);
  @$pb.TagNumber(9)
  set maxOutputBytes($core.int value) => $_setSignedInt32(8, value);
  @$pb.TagNumber(9)
  $core.bool hasMaxOutputBytes() => $_has(8);
  @$pb.TagNumber(9)
  void clearMaxOutputBytes() => $_clearField(9);
}

class UpdateToolCandidateRequest extends $pb.GeneratedMessage {
  factory UpdateToolCandidateRequest({
    $core.String? candidateId,
    $core.String? displayName,
    $core.String? description,
    XToolRuntime? runtime,
    $core.String? inputSchemaJson,
    $core.String? sourceCode,
    $core.Iterable<$core.String>? declaredEnv,
    $core.int? timeoutMs,
    $core.int? maxOutputBytes,
  }) {
    final result = UpdateToolCandidateRequest._();
    if (candidateId != null) result.candidateId = candidateId;
    if (displayName != null) result.displayName = displayName;
    if (description != null) result.description = description;
    if (runtime != null) result.runtime = runtime;
    if (inputSchemaJson != null) result.inputSchemaJson = inputSchemaJson;
    if (sourceCode != null) result.sourceCode = sourceCode;
    if (declaredEnv != null) result.declaredEnv.addAll(declaredEnv);
    if (timeoutMs != null) result.timeoutMs = timeoutMs;
    if (maxOutputBytes != null) result.maxOutputBytes = maxOutputBytes;
    return result;
  }

  UpdateToolCandidateRequest._();

  factory UpdateToolCandidateRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateToolCandidateRequest()..mergeFromBuffer(data, registry);
  factory UpdateToolCandidateRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateToolCandidateRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UpdateToolCandidateRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: UpdateToolCandidateRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'candidateId')
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOS(3, _omitFieldNames ? '' : 'description')
    ..aE<XToolRuntime>(4, _omitFieldNames ? '' : 'runtime',
        enumValues: XToolRuntime.values)
    ..aOS(5, _omitFieldNames ? '' : 'inputSchemaJson')
    ..aOS(6, _omitFieldNames ? '' : 'sourceCode')
    ..pPS(7, _omitFieldNames ? '' : 'declaredEnv')
    ..aI(8, _omitFieldNames ? '' : 'timeoutMs')
    ..aI(9, _omitFieldNames ? '' : 'maxOutputBytes')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateToolCandidateRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateToolCandidateRequest copyWith(
          void Function(UpdateToolCandidateRequest) updates) =>
      super.copyWith(
              (message) => updates(message as UpdateToolCandidateRequest))
          as UpdateToolCandidateRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UpdateToolCandidateRequest() / UpdateToolCandidateRequest.new instead')
  static UpdateToolCandidateRequest create() => UpdateToolCandidateRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      UpdateToolCandidateRequest._();
  @$core.override
  UpdateToolCandidateRequest createEmptyInstance() =>
      UpdateToolCandidateRequest._();
  @$core.pragma('dart2js:noInline')
  static UpdateToolCandidateRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UpdateToolCandidateRequest>(
          UpdateToolCandidateRequest.$_createMessage);
  static UpdateToolCandidateRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get candidateId => $_getSZ(0);
  @$pb.TagNumber(1)
  set candidateId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCandidateId() => $_has(0);
  @$pb.TagNumber(1)
  void clearCandidateId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get description => $_getSZ(2);
  @$pb.TagNumber(3)
  set description($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDescription() => $_has(2);
  @$pb.TagNumber(3)
  void clearDescription() => $_clearField(3);

  @$pb.TagNumber(4)
  XToolRuntime get runtime => $_getN(3);
  @$pb.TagNumber(4)
  set runtime(XToolRuntime value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasRuntime() => $_has(3);
  @$pb.TagNumber(4)
  void clearRuntime() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get inputSchemaJson => $_getSZ(4);
  @$pb.TagNumber(5)
  set inputSchemaJson($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasInputSchemaJson() => $_has(4);
  @$pb.TagNumber(5)
  void clearInputSchemaJson() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get sourceCode => $_getSZ(5);
  @$pb.TagNumber(6)
  set sourceCode($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasSourceCode() => $_has(5);
  @$pb.TagNumber(6)
  void clearSourceCode() => $_clearField(6);

  @$pb.TagNumber(7)
  $pb.PbList<$core.String> get declaredEnv => $_getList(6);

  @$pb.TagNumber(8)
  $core.int get timeoutMs => $_getIZ(7);
  @$pb.TagNumber(8)
  set timeoutMs($core.int value) => $_setSignedInt32(7, value);
  @$pb.TagNumber(8)
  $core.bool hasTimeoutMs() => $_has(7);
  @$pb.TagNumber(8)
  void clearTimeoutMs() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.int get maxOutputBytes => $_getIZ(8);
  @$pb.TagNumber(9)
  set maxOutputBytes($core.int value) => $_setSignedInt32(8, value);
  @$pb.TagNumber(9)
  $core.bool hasMaxOutputBytes() => $_has(8);
  @$pb.TagNumber(9)
  void clearMaxOutputBytes() => $_clearField(9);
}

class ListToolCandidatesRequest extends $pb.GeneratedMessage {
  factory ListToolCandidatesRequest() => ListToolCandidatesRequest._();

  ListToolCandidatesRequest._();

  factory ListToolCandidatesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListToolCandidatesRequest()..mergeFromBuffer(data, registry);
  factory ListToolCandidatesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListToolCandidatesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListToolCandidatesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListToolCandidatesRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListToolCandidatesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListToolCandidatesRequest copyWith(
          void Function(ListToolCandidatesRequest) updates) =>
      super.copyWith((message) => updates(message as ListToolCandidatesRequest))
          as ListToolCandidatesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListToolCandidatesRequest() / ListToolCandidatesRequest.new instead')
  static ListToolCandidatesRequest create() => ListToolCandidatesRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListToolCandidatesRequest._();
  @$core.override
  ListToolCandidatesRequest createEmptyInstance() =>
      ListToolCandidatesRequest._();
  @$core.pragma('dart2js:noInline')
  static ListToolCandidatesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListToolCandidatesRequest>(
          ListToolCandidatesRequest.$_createMessage);
  static ListToolCandidatesRequest? _defaultInstance;
}

class ListToolCandidatesResponse extends $pb.GeneratedMessage {
  factory ListToolCandidatesResponse({
    $core.Iterable<ToolCandidate>? candidates,
    $core.bool? runtimeEnabled,
    $core.int? maxTimeoutMs,
    $core.int? maxOutputBytes,
  }) {
    final result = ListToolCandidatesResponse._();
    if (candidates != null) result.candidates.addAll(candidates);
    if (runtimeEnabled != null) result.runtimeEnabled = runtimeEnabled;
    if (maxTimeoutMs != null) result.maxTimeoutMs = maxTimeoutMs;
    if (maxOutputBytes != null) result.maxOutputBytes = maxOutputBytes;
    return result;
  }

  ListToolCandidatesResponse._();

  factory ListToolCandidatesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListToolCandidatesResponse()..mergeFromBuffer(data, registry);
  factory ListToolCandidatesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListToolCandidatesResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListToolCandidatesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListToolCandidatesResponse.$_createMessage)
    ..pPM<ToolCandidate>(1, _omitFieldNames ? '' : 'candidates',
        subBuilder: ToolCandidate.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'runtimeEnabled')
    ..aI(3, _omitFieldNames ? '' : 'maxTimeoutMs')
    ..aI(4, _omitFieldNames ? '' : 'maxOutputBytes')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListToolCandidatesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListToolCandidatesResponse copyWith(
          void Function(ListToolCandidatesResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListToolCandidatesResponse))
          as ListToolCandidatesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListToolCandidatesResponse() / ListToolCandidatesResponse.new instead')
  static ListToolCandidatesResponse create() => ListToolCandidatesResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListToolCandidatesResponse._();
  @$core.override
  ListToolCandidatesResponse createEmptyInstance() =>
      ListToolCandidatesResponse._();
  @$core.pragma('dart2js:noInline')
  static ListToolCandidatesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListToolCandidatesResponse>(
          ListToolCandidatesResponse.$_createMessage);
  static ListToolCandidatesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<ToolCandidate> get candidates => $_getList(0);

  /// True only when the orchestrator was explicitly started with
  /// TURING_XTOOLS_ENABLED=true.
  @$pb.TagNumber(2)
  $core.bool get runtimeEnabled => $_getBF(1);
  @$pb.TagNumber(2)
  set runtimeEnabled($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRuntimeEnabled() => $_has(1);
  @$pb.TagNumber(2)
  void clearRuntimeEnabled() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get maxTimeoutMs => $_getIZ(2);
  @$pb.TagNumber(3)
  set maxTimeoutMs($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasMaxTimeoutMs() => $_has(2);
  @$pb.TagNumber(3)
  void clearMaxTimeoutMs() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.int get maxOutputBytes => $_getIZ(3);
  @$pb.TagNumber(4)
  set maxOutputBytes($core.int value) => $_setSignedInt32(3, value);
  @$pb.TagNumber(4)
  $core.bool hasMaxOutputBytes() => $_has(3);
  @$pb.TagNumber(4)
  void clearMaxOutputBytes() => $_clearField(4);
}

class GetToolCandidateRequest extends $pb.GeneratedMessage {
  factory GetToolCandidateRequest({
    $core.String? candidateId,
  }) {
    final result = GetToolCandidateRequest._();
    if (candidateId != null) result.candidateId = candidateId;
    return result;
  }

  GetToolCandidateRequest._();

  factory GetToolCandidateRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetToolCandidateRequest()..mergeFromBuffer(data, registry);
  factory GetToolCandidateRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetToolCandidateRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetToolCandidateRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetToolCandidateRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'candidateId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetToolCandidateRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetToolCandidateRequest copyWith(
          void Function(GetToolCandidateRequest) updates) =>
      super.copyWith((message) => updates(message as GetToolCandidateRequest))
          as GetToolCandidateRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetToolCandidateRequest() / GetToolCandidateRequest.new instead')
  static GetToolCandidateRequest create() => GetToolCandidateRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetToolCandidateRequest._();
  @$core.override
  GetToolCandidateRequest createEmptyInstance() => GetToolCandidateRequest._();
  @$core.pragma('dart2js:noInline')
  static GetToolCandidateRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetToolCandidateRequest>(
          GetToolCandidateRequest.$_createMessage);
  static GetToolCandidateRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get candidateId => $_getSZ(0);
  @$pb.TagNumber(1)
  set candidateId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCandidateId() => $_has(0);
  @$pb.TagNumber(1)
  void clearCandidateId() => $_clearField(1);
}

class ApproveToolCandidateRequest extends $pb.GeneratedMessage {
  factory ApproveToolCandidateRequest({
    $core.String? candidateId,
    $core.String? sourceSha256,
  }) {
    final result = ApproveToolCandidateRequest._();
    if (candidateId != null) result.candidateId = candidateId;
    if (sourceSha256 != null) result.sourceSha256 = sourceSha256;
    return result;
  }

  ApproveToolCandidateRequest._();

  factory ApproveToolCandidateRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApproveToolCandidateRequest()..mergeFromBuffer(data, registry);
  factory ApproveToolCandidateRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApproveToolCandidateRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ApproveToolCandidateRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ApproveToolCandidateRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'candidateId')
    ..aOS(2, _omitFieldNames ? '' : 'sourceSha256')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApproveToolCandidateRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApproveToolCandidateRequest copyWith(
          void Function(ApproveToolCandidateRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ApproveToolCandidateRequest))
          as ApproveToolCandidateRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ApproveToolCandidateRequest() / ApproveToolCandidateRequest.new instead')
  static ApproveToolCandidateRequest create() =>
      ApproveToolCandidateRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ApproveToolCandidateRequest._();
  @$core.override
  ApproveToolCandidateRequest createEmptyInstance() =>
      ApproveToolCandidateRequest._();
  @$core.pragma('dart2js:noInline')
  static ApproveToolCandidateRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ApproveToolCandidateRequest>(
          ApproveToolCandidateRequest.$_createMessage);
  static ApproveToolCandidateRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get candidateId => $_getSZ(0);
  @$pb.TagNumber(1)
  set candidateId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCandidateId() => $_has(0);
  @$pb.TagNumber(1)
  void clearCandidateId() => $_clearField(1);

  /// Exact SHA-256 of the reviewed source_code. A mismatch is refused fail-closed.
  @$pb.TagNumber(2)
  $core.String get sourceSha256 => $_getSZ(1);
  @$pb.TagNumber(2)
  set sourceSha256($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSourceSha256() => $_has(1);
  @$pb.TagNumber(2)
  void clearSourceSha256() => $_clearField(2);
}

class RejectToolCandidateRequest extends $pb.GeneratedMessage {
  factory RejectToolCandidateRequest({
    $core.String? candidateId,
    $core.String? sourceSha256,
    $core.String? reason,
  }) {
    final result = RejectToolCandidateRequest._();
    if (candidateId != null) result.candidateId = candidateId;
    if (sourceSha256 != null) result.sourceSha256 = sourceSha256;
    if (reason != null) result.reason = reason;
    return result;
  }

  RejectToolCandidateRequest._();

  factory RejectToolCandidateRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RejectToolCandidateRequest()..mergeFromBuffer(data, registry);
  factory RejectToolCandidateRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RejectToolCandidateRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RejectToolCandidateRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RejectToolCandidateRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'candidateId')
    ..aOS(2, _omitFieldNames ? '' : 'sourceSha256')
    ..aOS(3, _omitFieldNames ? '' : 'reason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RejectToolCandidateRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RejectToolCandidateRequest copyWith(
          void Function(RejectToolCandidateRequest) updates) =>
      super.copyWith(
              (message) => updates(message as RejectToolCandidateRequest))
          as RejectToolCandidateRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RejectToolCandidateRequest() / RejectToolCandidateRequest.new instead')
  static RejectToolCandidateRequest create() => RejectToolCandidateRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RejectToolCandidateRequest._();
  @$core.override
  RejectToolCandidateRequest createEmptyInstance() =>
      RejectToolCandidateRequest._();
  @$core.pragma('dart2js:noInline')
  static RejectToolCandidateRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RejectToolCandidateRequest>(
          RejectToolCandidateRequest.$_createMessage);
  static RejectToolCandidateRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get candidateId => $_getSZ(0);
  @$pb.TagNumber(1)
  set candidateId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCandidateId() => $_has(0);
  @$pb.TagNumber(1)
  void clearCandidateId() => $_clearField(1);

  /// Optional exact SHA-256 binding; if set, must match current source_sha256.
  @$pb.TagNumber(2)
  $core.String get sourceSha256 => $_getSZ(1);
  @$pb.TagNumber(2)
  set sourceSha256($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSourceSha256() => $_has(1);
  @$pb.TagNumber(2)
  void clearSourceSha256() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get reason => $_getSZ(2);
  @$pb.TagNumber(3)
  set reason($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasReason() => $_has(2);
  @$pb.TagNumber(3)
  void clearReason() => $_clearField(3);
}

class SetToolCandidateEnabledRequest extends $pb.GeneratedMessage {
  factory SetToolCandidateEnabledRequest({
    $core.String? candidateId,
    $core.bool? enabled,
    $core.String? sourceSha256,
  }) {
    final result = SetToolCandidateEnabledRequest._();
    if (candidateId != null) result.candidateId = candidateId;
    if (enabled != null) result.enabled = enabled;
    if (sourceSha256 != null) result.sourceSha256 = sourceSha256;
    return result;
  }

  SetToolCandidateEnabledRequest._();

  factory SetToolCandidateEnabledRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetToolCandidateEnabledRequest()..mergeFromBuffer(data, registry);
  factory SetToolCandidateEnabledRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetToolCandidateEnabledRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetToolCandidateEnabledRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetToolCandidateEnabledRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'candidateId')
    ..aOB(2, _omitFieldNames ? '' : 'enabled')
    ..aOS(3, _omitFieldNames ? '' : 'sourceSha256')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetToolCandidateEnabledRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetToolCandidateEnabledRequest copyWith(
          void Function(SetToolCandidateEnabledRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SetToolCandidateEnabledRequest))
          as SetToolCandidateEnabledRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetToolCandidateEnabledRequest() / SetToolCandidateEnabledRequest.new instead')
  static SetToolCandidateEnabledRequest create() =>
      SetToolCandidateEnabledRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SetToolCandidateEnabledRequest._();
  @$core.override
  SetToolCandidateEnabledRequest createEmptyInstance() =>
      SetToolCandidateEnabledRequest._();
  @$core.pragma('dart2js:noInline')
  static SetToolCandidateEnabledRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetToolCandidateEnabledRequest>(
          SetToolCandidateEnabledRequest.$_createMessage);
  static SetToolCandidateEnabledRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get candidateId => $_getSZ(0);
  @$pb.TagNumber(1)
  set candidateId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCandidateId() => $_has(0);
  @$pb.TagNumber(1)
  void clearCandidateId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get enabled => $_getBF(1);
  @$pb.TagNumber(2)
  set enabled($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEnabled() => $_has(1);
  @$pb.TagNumber(2)
  void clearEnabled() => $_clearField(2);

  /// Required when enabled=true: must match both source_sha256 and
  /// approved_source_sha256.
  @$pb.TagNumber(3)
  $core.String get sourceSha256 => $_getSZ(2);
  @$pb.TagNumber(3)
  set sourceSha256($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSourceSha256() => $_has(2);
  @$pb.TagNumber(3)
  void clearSourceSha256() => $_clearField(3);
}

class DeleteToolCandidateRequest extends $pb.GeneratedMessage {
  factory DeleteToolCandidateRequest({
    $core.String? candidateId,
  }) {
    final result = DeleteToolCandidateRequest._();
    if (candidateId != null) result.candidateId = candidateId;
    return result;
  }

  DeleteToolCandidateRequest._();

  factory DeleteToolCandidateRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteToolCandidateRequest()..mergeFromBuffer(data, registry);
  factory DeleteToolCandidateRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteToolCandidateRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteToolCandidateRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteToolCandidateRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'candidateId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteToolCandidateRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteToolCandidateRequest copyWith(
          void Function(DeleteToolCandidateRequest) updates) =>
      super.copyWith(
              (message) => updates(message as DeleteToolCandidateRequest))
          as DeleteToolCandidateRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteToolCandidateRequest() / DeleteToolCandidateRequest.new instead')
  static DeleteToolCandidateRequest create() => DeleteToolCandidateRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      DeleteToolCandidateRequest._();
  @$core.override
  DeleteToolCandidateRequest createEmptyInstance() =>
      DeleteToolCandidateRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteToolCandidateRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteToolCandidateRequest>(
          DeleteToolCandidateRequest.$_createMessage);
  static DeleteToolCandidateRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get candidateId => $_getSZ(0);
  @$pb.TagNumber(1)
  set candidateId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCandidateId() => $_has(0);
  @$pb.TagNumber(1)
  void clearCandidateId() => $_clearField(1);
}

class DeleteToolCandidateResponse extends $pb.GeneratedMessage {
  factory DeleteToolCandidateResponse() => DeleteToolCandidateResponse._();

  DeleteToolCandidateResponse._();

  factory DeleteToolCandidateResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteToolCandidateResponse()..mergeFromBuffer(data, registry);
  factory DeleteToolCandidateResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteToolCandidateResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteToolCandidateResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteToolCandidateResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteToolCandidateResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteToolCandidateResponse copyWith(
          void Function(DeleteToolCandidateResponse) updates) =>
      super.copyWith(
              (message) => updates(message as DeleteToolCandidateResponse))
          as DeleteToolCandidateResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteToolCandidateResponse() / DeleteToolCandidateResponse.new instead')
  static DeleteToolCandidateResponse create() =>
      DeleteToolCandidateResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      DeleteToolCandidateResponse._();
  @$core.override
  DeleteToolCandidateResponse createEmptyInstance() =>
      DeleteToolCandidateResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteToolCandidateResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteToolCandidateResponse>(
          DeleteToolCandidateResponse.$_createMessage);
  static DeleteToolCandidateResponse? _defaultInstance;
}

class XToolDescriptor extends $pb.GeneratedMessage {
  factory XToolDescriptor({
    $core.String? toolName,
    $core.String? description,
    $2.Struct? schema,
    $core.bool? readOnly,
    $3.ToolPolicy? policy,
  }) {
    final result = XToolDescriptor._();
    if (toolName != null) result.toolName = toolName;
    if (description != null) result.description = description;
    if (schema != null) result.schema = schema;
    if (readOnly != null) result.readOnly = readOnly;
    if (policy != null) result.policy = policy;
    return result;
  }

  XToolDescriptor._();

  factory XToolDescriptor.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      XToolDescriptor()..mergeFromBuffer(data, registry);
  factory XToolDescriptor.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      XToolDescriptor()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'XToolDescriptor',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: XToolDescriptor.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'toolName')
    ..aOS(2, _omitFieldNames ? '' : 'description')
    ..aOM<$2.Struct>(3, _omitFieldNames ? '' : 'schema',
        subBuilder: $2.Struct.$_createMessage)
    ..aOB(4, _omitFieldNames ? '' : 'readOnly')
    ..aE<$3.ToolPolicy>(5, _omitFieldNames ? '' : 'policy',
        enumValues: $3.ToolPolicy.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  XToolDescriptor clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  XToolDescriptor copyWith(void Function(XToolDescriptor) updates) =>
      super.copyWith((message) => updates(message as XToolDescriptor))
          as XToolDescriptor;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use XToolDescriptor() / XToolDescriptor.new instead')
  static XToolDescriptor create() => XToolDescriptor._();
  static $pb.GeneratedMessage $_createMessage() => XToolDescriptor._();
  @$core.override
  XToolDescriptor createEmptyInstance() => XToolDescriptor._();
  @$core.pragma('dart2js:noInline')
  static XToolDescriptor getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<XToolDescriptor>(
          XToolDescriptor.$_createMessage);
  static XToolDescriptor? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get toolName => $_getSZ(0);
  @$pb.TagNumber(1)
  set toolName($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasToolName() => $_has(0);
  @$pb.TagNumber(1)
  void clearToolName() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get description => $_getSZ(1);
  @$pb.TagNumber(2)
  set description($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDescription() => $_has(1);
  @$pb.TagNumber(2)
  void clearDescription() => $_clearField(2);

  @$pb.TagNumber(3)
  $2.Struct get schema => $_getN(2);
  @$pb.TagNumber(3)
  set schema($2.Struct value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasSchema() => $_has(2);
  @$pb.TagNumber(3)
  void clearSchema() => $_clearField(3);
  @$pb.TagNumber(3)
  $2.Struct ensureSchema() => $_ensure(2);

  @$pb.TagNumber(4)
  $core.bool get readOnly => $_getBF(3);
  @$pb.TagNumber(4)
  set readOnly($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasReadOnly() => $_has(3);
  @$pb.TagNumber(4)
  void clearReadOnly() => $_clearField(4);

  @$pb.TagNumber(5)
  $3.ToolPolicy get policy => $_getN(4);
  @$pb.TagNumber(5)
  set policy($3.ToolPolicy value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasPolicy() => $_has(4);
  @$pb.TagNumber(5)
  void clearPolicy() => $_clearField(5);
}

class ListXToolsRequest extends $pb.GeneratedMessage {
  factory ListXToolsRequest() => ListXToolsRequest._();

  ListXToolsRequest._();

  factory ListXToolsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListXToolsRequest()..mergeFromBuffer(data, registry);
  factory ListXToolsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListXToolsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListXToolsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListXToolsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListXToolsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListXToolsRequest copyWith(void Function(ListXToolsRequest) updates) =>
      super.copyWith((message) => updates(message as ListXToolsRequest))
          as ListXToolsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ListXToolsRequest() / ListXToolsRequest.new instead')
  static ListXToolsRequest create() => ListXToolsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListXToolsRequest._();
  @$core.override
  ListXToolsRequest createEmptyInstance() => ListXToolsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListXToolsRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ListXToolsRequest>(
          ListXToolsRequest.$_createMessage);
  static ListXToolsRequest? _defaultInstance;
}

class ListXToolsResponse extends $pb.GeneratedMessage {
  factory ListXToolsResponse({
    $core.Iterable<XToolDescriptor>? tools,
  }) {
    final result = ListXToolsResponse._();
    if (tools != null) result.tools.addAll(tools);
    return result;
  }

  ListXToolsResponse._();

  factory ListXToolsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListXToolsResponse()..mergeFromBuffer(data, registry);
  factory ListXToolsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListXToolsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListXToolsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListXToolsResponse.$_createMessage)
    ..pPM<XToolDescriptor>(1, _omitFieldNames ? '' : 'tools',
        subBuilder: XToolDescriptor.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListXToolsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListXToolsResponse copyWith(void Function(ListXToolsResponse) updates) =>
      super.copyWith((message) => updates(message as ListXToolsResponse))
          as ListXToolsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ListXToolsResponse() / ListXToolsResponse.new instead')
  static ListXToolsResponse create() => ListXToolsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListXToolsResponse._();
  @$core.override
  ListXToolsResponse createEmptyInstance() => ListXToolsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListXToolsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListXToolsResponse>(
          ListXToolsResponse.$_createMessage);
  static ListXToolsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<XToolDescriptor> get tools => $_getList(0);
}

class CallXToolRequest extends $pb.GeneratedMessage {
  factory CallXToolRequest({
    $core.String? runId,
    $core.String? approvalId,
    $core.String? toolName,
    $2.Struct? args,
  }) {
    final result = CallXToolRequest._();
    if (runId != null) result.runId = runId;
    if (approvalId != null) result.approvalId = approvalId;
    if (toolName != null) result.toolName = toolName;
    if (args != null) result.args = args;
    return result;
  }

  CallXToolRequest._();

  factory CallXToolRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallXToolRequest()..mergeFromBuffer(data, registry);
  factory CallXToolRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallXToolRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CallXToolRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CallXToolRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..aOS(2, _omitFieldNames ? '' : 'approvalId')
    ..aOS(3, _omitFieldNames ? '' : 'toolName')
    ..aOM<$2.Struct>(4, _omitFieldNames ? '' : 'args',
        subBuilder: $2.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallXToolRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallXToolRequest copyWith(void Function(CallXToolRequest) updates) =>
      super.copyWith((message) => updates(message as CallXToolRequest))
          as CallXToolRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use CallXToolRequest() / CallXToolRequest.new instead')
  static CallXToolRequest create() => CallXToolRequest._();
  static $pb.GeneratedMessage $_createMessage() => CallXToolRequest._();
  @$core.override
  CallXToolRequest createEmptyInstance() => CallXToolRequest._();
  @$core.pragma('dart2js:noInline')
  static CallXToolRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<CallXToolRequest>(
          CallXToolRequest.$_createMessage);
  static CallXToolRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get runId => $_getSZ(0);
  @$pb.TagNumber(1)
  set runId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRunId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRunId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get approvalId => $_getSZ(1);
  @$pb.TagNumber(2)
  set approvalId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasApprovalId() => $_has(1);
  @$pb.TagNumber(2)
  void clearApprovalId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get toolName => $_getSZ(2);
  @$pb.TagNumber(3)
  set toolName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasToolName() => $_has(2);
  @$pb.TagNumber(3)
  void clearToolName() => $_clearField(3);

  @$pb.TagNumber(4)
  $2.Struct get args => $_getN(3);
  @$pb.TagNumber(4)
  set args($2.Struct value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasArgs() => $_has(3);
  @$pb.TagNumber(4)
  void clearArgs() => $_clearField(4);
  @$pb.TagNumber(4)
  $2.Struct ensureArgs() => $_ensure(3);
}

class CallXToolResponse extends $pb.GeneratedMessage {
  factory CallXToolResponse({
    $2.Struct? result,
  }) {
    final result$ = CallXToolResponse._();
    if (result != null) result$.result = result;
    return result$;
  }

  CallXToolResponse._();

  factory CallXToolResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallXToolResponse()..mergeFromBuffer(data, registry);
  factory CallXToolResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallXToolResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CallXToolResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CallXToolResponse.$_createMessage)
    ..aOM<$2.Struct>(1, _omitFieldNames ? '' : 'result',
        subBuilder: $2.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallXToolResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallXToolResponse copyWith(void Function(CallXToolResponse) updates) =>
      super.copyWith((message) => updates(message as CallXToolResponse))
          as CallXToolResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use CallXToolResponse() / CallXToolResponse.new instead')
  static CallXToolResponse create() => CallXToolResponse._();
  static $pb.GeneratedMessage $_createMessage() => CallXToolResponse._();
  @$core.override
  CallXToolResponse createEmptyInstance() => CallXToolResponse._();
  @$core.pragma('dart2js:noInline')
  static CallXToolResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<CallXToolResponse>(
          CallXToolResponse.$_createMessage);
  static CallXToolResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $2.Struct get result => $_getN(0);
  @$pb.TagNumber(1)
  set result($2.Struct value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasResult() => $_has(0);
  @$pb.TagNumber(1)
  void clearResult() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.Struct ensureResult() => $_ensure(0);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
