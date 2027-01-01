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

import 'package:fixnum/fixnum.dart' as $fixnum;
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
    XToolTestSummary? lastTestSummary,
    $core.int? revisionCount,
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
    if (lastTestSummary != null) result.lastTestSummary = lastTestSummary;
    if (revisionCount != null) result.revisionCount = revisionCount;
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
    ..aOM<XToolTestSummary>(27, _omitFieldNames ? '' : 'lastTestSummary',
        subBuilder: XToolTestSummary.$_createMessage)
    ..aI(28, _omitFieldNames ? '' : 'revisionCount')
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

  /// Latest bounded sandbox test summary bound strictly to source_sha256.
  /// Cleared whenever the candidate is edited or rolled back.
  @$pb.TagNumber(27)
  XToolTestSummary get lastTestSummary => $_getN(26);
  @$pb.TagNumber(27)
  set lastTestSummary(XToolTestSummary value) => $_setField(27, value);
  @$pb.TagNumber(27)
  $core.bool hasLastTestSummary() => $_has(26);
  @$pb.TagNumber(27)
  void clearLastTestSummary() => $_clearField(27);
  @$pb.TagNumber(27)
  XToolTestSummary ensureLastTestSummary() => $_ensure(26);

  /// Number of immutable approved/applied revisions stored for this candidate.
  @$pb.TagNumber(28)
  $core.int get revisionCount => $_getIZ(27);
  @$pb.TagNumber(28)
  set revisionCount($core.int value) => $_setSignedInt32(27, value);
  @$pb.TagNumber(28)
  $core.bool hasRevisionCount() => $_has(27);
  @$pb.TagNumber(28)
  void clearRevisionCount() => $_clearField(28);
}

/// Bounded summary of the latest sandbox test-fixture run against a specific
/// candidate source_sha256 (XTOOL-002).
class XToolTestSummary extends $pb.GeneratedMessage {
  factory XToolTestSummary({
    $core.String? sourceSha256,
    $core.bool? passed,
    $core.int? passedCount,
    $core.int? failedCount,
    $core.int? exitCode,
    $fixnum.Int64? durationMs,
    $core.String? outputPreview,
    $core.String? sandboxMode,
    $core.bool? networkIsolated,
    $1.Timestamp? testedAt,
  }) {
    final result = XToolTestSummary._();
    if (sourceSha256 != null) result.sourceSha256 = sourceSha256;
    if (passed != null) result.passed = passed;
    if (passedCount != null) result.passedCount = passedCount;
    if (failedCount != null) result.failedCount = failedCount;
    if (exitCode != null) result.exitCode = exitCode;
    if (durationMs != null) result.durationMs = durationMs;
    if (outputPreview != null) result.outputPreview = outputPreview;
    if (sandboxMode != null) result.sandboxMode = sandboxMode;
    if (networkIsolated != null) result.networkIsolated = networkIsolated;
    if (testedAt != null) result.testedAt = testedAt;
    return result;
  }

  XToolTestSummary._();

  factory XToolTestSummary.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      XToolTestSummary()..mergeFromBuffer(data, registry);
  factory XToolTestSummary.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      XToolTestSummary()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'XToolTestSummary',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: XToolTestSummary.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sourceSha256')
    ..aOB(2, _omitFieldNames ? '' : 'passed')
    ..aI(3, _omitFieldNames ? '' : 'passedCount')
    ..aI(4, _omitFieldNames ? '' : 'failedCount')
    ..aI(5, _omitFieldNames ? '' : 'exitCode')
    ..aInt64(6, _omitFieldNames ? '' : 'durationMs')
    ..aOS(7, _omitFieldNames ? '' : 'outputPreview')
    ..aOS(8, _omitFieldNames ? '' : 'sandboxMode')
    ..aOB(9, _omitFieldNames ? '' : 'networkIsolated')
    ..aOM<$1.Timestamp>(10, _omitFieldNames ? '' : 'testedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  XToolTestSummary clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  XToolTestSummary copyWith(void Function(XToolTestSummary) updates) =>
      super.copyWith((message) => updates(message as XToolTestSummary))
          as XToolTestSummary;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use XToolTestSummary() / XToolTestSummary.new instead')
  static XToolTestSummary create() => XToolTestSummary._();
  static $pb.GeneratedMessage $_createMessage() => XToolTestSummary._();
  @$core.override
  XToolTestSummary createEmptyInstance() => XToolTestSummary._();
  @$core.pragma('dart2js:noInline')
  static XToolTestSummary getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<XToolTestSummary>(
          XToolTestSummary.$_createMessage);
  static XToolTestSummary? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sourceSha256 => $_getSZ(0);
  @$pb.TagNumber(1)
  set sourceSha256($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSourceSha256() => $_has(0);
  @$pb.TagNumber(1)
  void clearSourceSha256() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get passed => $_getBF(1);
  @$pb.TagNumber(2)
  set passed($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPassed() => $_has(1);
  @$pb.TagNumber(2)
  void clearPassed() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get passedCount => $_getIZ(2);
  @$pb.TagNumber(3)
  set passedCount($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPassedCount() => $_has(2);
  @$pb.TagNumber(3)
  void clearPassedCount() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.int get failedCount => $_getIZ(3);
  @$pb.TagNumber(4)
  set failedCount($core.int value) => $_setSignedInt32(3, value);
  @$pb.TagNumber(4)
  $core.bool hasFailedCount() => $_has(3);
  @$pb.TagNumber(4)
  void clearFailedCount() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.int get exitCode => $_getIZ(4);
  @$pb.TagNumber(5)
  set exitCode($core.int value) => $_setSignedInt32(4, value);
  @$pb.TagNumber(5)
  $core.bool hasExitCode() => $_has(4);
  @$pb.TagNumber(5)
  void clearExitCode() => $_clearField(5);

  @$pb.TagNumber(6)
  $fixnum.Int64 get durationMs => $_getI64(5);
  @$pb.TagNumber(6)
  set durationMs($fixnum.Int64 value) => $_setInt64(5, value);
  @$pb.TagNumber(6)
  $core.bool hasDurationMs() => $_has(5);
  @$pb.TagNumber(6)
  void clearDurationMs() => $_clearField(6);

  /// Redacted, bounded combined stdout/stderr preview.
  @$pb.TagNumber(7)
  $core.String get outputPreview => $_getSZ(6);
  @$pb.TagNumber(7)
  set outputPreview($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasOutputPreview() => $_has(6);
  @$pb.TagNumber(7)
  void clearOutputPreview() => $_clearField(7);

  /// Active sandbox backend that executed the tests ("subprocess" or "container").
  @$pb.TagNumber(8)
  $core.String get sandboxMode => $_getSZ(7);
  @$pb.TagNumber(8)
  set sandboxMode($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasSandboxMode() => $_has(7);
  @$pb.TagNumber(8)
  void clearSandboxMode() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.bool get networkIsolated => $_getBF(8);
  @$pb.TagNumber(9)
  set networkIsolated($core.bool value) => $_setBool(8, value);
  @$pb.TagNumber(9)
  $core.bool hasNetworkIsolated() => $_has(8);
  @$pb.TagNumber(9)
  void clearNetworkIsolated() => $_clearField(9);

  @$pb.TagNumber(10)
  $1.Timestamp get testedAt => $_getN(9);
  @$pb.TagNumber(10)
  set testedAt($1.Timestamp value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasTestedAt() => $_has(9);
  @$pb.TagNumber(10)
  void clearTestedAt() => $_clearField(10);
  @$pb.TagNumber(10)
  $1.Timestamp ensureTestedAt() => $_ensure(9);
}

class XToolTestCase extends $pb.GeneratedMessage {
  factory XToolTestCase({
    $core.String? name,
    $core.String? inputJson,
    $core.int? expectedExitCode,
    $core.String? expectedStdoutContains,
  }) {
    final result = XToolTestCase._();
    if (name != null) result.name = name;
    if (inputJson != null) result.inputJson = inputJson;
    if (expectedExitCode != null) result.expectedExitCode = expectedExitCode;
    if (expectedStdoutContains != null)
      result.expectedStdoutContains = expectedStdoutContains;
    return result;
  }

  XToolTestCase._();

  factory XToolTestCase.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      XToolTestCase()..mergeFromBuffer(data, registry);
  factory XToolTestCase.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      XToolTestCase()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'XToolTestCase',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: XToolTestCase.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'name')
    ..aOS(2, _omitFieldNames ? '' : 'inputJson')
    ..aI(3, _omitFieldNames ? '' : 'expectedExitCode')
    ..aOS(4, _omitFieldNames ? '' : 'expectedStdoutContains')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  XToolTestCase clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  XToolTestCase copyWith(void Function(XToolTestCase) updates) =>
      super.copyWith((message) => updates(message as XToolTestCase))
          as XToolTestCase;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use XToolTestCase() / XToolTestCase.new instead')
  static XToolTestCase create() => XToolTestCase._();
  static $pb.GeneratedMessage $_createMessage() => XToolTestCase._();
  @$core.override
  XToolTestCase createEmptyInstance() => XToolTestCase._();
  @$core.pragma('dart2js:noInline')
  static XToolTestCase getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<XToolTestCase>(
          XToolTestCase.$_createMessage);
  static XToolTestCase? _defaultInstance;

  /// Optional short label for this test case (defaults to "case-N").
  @$pb.TagNumber(1)
  $core.String get name => $_getSZ(0);
  @$pb.TagNumber(1)
  set name($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasName() => $_has(0);
  @$pb.TagNumber(1)
  void clearName() => $_clearField(1);

  /// JSON object string validated against the candidate's input_schema_json.
  @$pb.TagNumber(2)
  $core.String get inputJson => $_getSZ(1);
  @$pb.TagNumber(2)
  set inputJson($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasInputJson() => $_has(1);
  @$pb.TagNumber(2)
  void clearInputJson() => $_clearField(2);

  /// Expected exit code (0..255; defaults to 0).
  @$pb.TagNumber(3)
  $core.int get expectedExitCode => $_getIZ(2);
  @$pb.TagNumber(3)
  set expectedExitCode($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasExpectedExitCode() => $_has(2);
  @$pb.TagNumber(3)
  void clearExpectedExitCode() => $_clearField(3);

  /// Optional substring that must appear in stdout for this case to pass.
  @$pb.TagNumber(4)
  $core.String get expectedStdoutContains => $_getSZ(3);
  @$pb.TagNumber(4)
  set expectedStdoutContains($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasExpectedStdoutContains() => $_has(3);
  @$pb.TagNumber(4)
  void clearExpectedStdoutContains() => $_clearField(4);
}

class XToolTestCaseResult extends $pb.GeneratedMessage {
  factory XToolTestCaseResult({
    $core.String? name,
    $core.bool? passed,
    $core.String? outcome,
    $core.int? exitCode,
    $fixnum.Int64? durationMs,
    $core.String? stdoutPreview,
    $core.String? stderrPreview,
    $core.bool? outputTruncated,
    $core.String? failureReason,
  }) {
    final result = XToolTestCaseResult._();
    if (name != null) result.name = name;
    if (passed != null) result.passed = passed;
    if (outcome != null) result.outcome = outcome;
    if (exitCode != null) result.exitCode = exitCode;
    if (durationMs != null) result.durationMs = durationMs;
    if (stdoutPreview != null) result.stdoutPreview = stdoutPreview;
    if (stderrPreview != null) result.stderrPreview = stderrPreview;
    if (outputTruncated != null) result.outputTruncated = outputTruncated;
    if (failureReason != null) result.failureReason = failureReason;
    return result;
  }

  XToolTestCaseResult._();

  factory XToolTestCaseResult.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      XToolTestCaseResult()..mergeFromBuffer(data, registry);
  factory XToolTestCaseResult.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      XToolTestCaseResult()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'XToolTestCaseResult',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: XToolTestCaseResult.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'name')
    ..aOB(2, _omitFieldNames ? '' : 'passed')
    ..aOS(3, _omitFieldNames ? '' : 'outcome')
    ..aI(4, _omitFieldNames ? '' : 'exitCode')
    ..aInt64(5, _omitFieldNames ? '' : 'durationMs')
    ..aOS(6, _omitFieldNames ? '' : 'stdoutPreview')
    ..aOS(7, _omitFieldNames ? '' : 'stderrPreview')
    ..aOB(8, _omitFieldNames ? '' : 'outputTruncated')
    ..aOS(9, _omitFieldNames ? '' : 'failureReason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  XToolTestCaseResult clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  XToolTestCaseResult copyWith(void Function(XToolTestCaseResult) updates) =>
      super.copyWith((message) => updates(message as XToolTestCaseResult))
          as XToolTestCaseResult;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use XToolTestCaseResult() / XToolTestCaseResult.new instead')
  static XToolTestCaseResult create() => XToolTestCaseResult._();
  static $pb.GeneratedMessage $_createMessage() => XToolTestCaseResult._();
  @$core.override
  XToolTestCaseResult createEmptyInstance() => XToolTestCaseResult._();
  @$core.pragma('dart2js:noInline')
  static XToolTestCaseResult getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<XToolTestCaseResult>(
          XToolTestCaseResult.$_createMessage);
  static XToolTestCaseResult? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get name => $_getSZ(0);
  @$pb.TagNumber(1)
  set name($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasName() => $_has(0);
  @$pb.TagNumber(1)
  void clearName() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get passed => $_getBF(1);
  @$pb.TagNumber(2)
  set passed($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPassed() => $_has(1);
  @$pb.TagNumber(2)
  void clearPassed() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get outcome => $_getSZ(2);
  @$pb.TagNumber(3)
  set outcome($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasOutcome() => $_has(2);
  @$pb.TagNumber(3)
  void clearOutcome() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.int get exitCode => $_getIZ(3);
  @$pb.TagNumber(4)
  set exitCode($core.int value) => $_setSignedInt32(3, value);
  @$pb.TagNumber(4)
  $core.bool hasExitCode() => $_has(3);
  @$pb.TagNumber(4)
  void clearExitCode() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get durationMs => $_getI64(4);
  @$pb.TagNumber(5)
  set durationMs($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasDurationMs() => $_has(4);
  @$pb.TagNumber(5)
  void clearDurationMs() => $_clearField(5);

  /// Redacted, bounded stdout/stderr previews.
  @$pb.TagNumber(6)
  $core.String get stdoutPreview => $_getSZ(5);
  @$pb.TagNumber(6)
  set stdoutPreview($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasStdoutPreview() => $_has(5);
  @$pb.TagNumber(6)
  void clearStdoutPreview() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get stderrPreview => $_getSZ(6);
  @$pb.TagNumber(7)
  set stderrPreview($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasStderrPreview() => $_has(6);
  @$pb.TagNumber(7)
  void clearStderrPreview() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.bool get outputTruncated => $_getBF(7);
  @$pb.TagNumber(8)
  set outputTruncated($core.bool value) => $_setBool(7, value);
  @$pb.TagNumber(8)
  $core.bool hasOutputTruncated() => $_has(7);
  @$pb.TagNumber(8)
  void clearOutputTruncated() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get failureReason => $_getSZ(8);
  @$pb.TagNumber(9)
  set failureReason($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasFailureReason() => $_has(8);
  @$pb.TagNumber(9)
  void clearFailureReason() => $_clearField(9);
}

class TestXToolCandidateRequest extends $pb.GeneratedMessage {
  factory TestXToolCandidateRequest({
    $core.String? candidateId,
    $core.String? sourceSha256,
    $core.Iterable<XToolTestCase>? testCases,
    $core.bool? allowUnisolatedSubprocess,
  }) {
    final result = TestXToolCandidateRequest._();
    if (candidateId != null) result.candidateId = candidateId;
    if (sourceSha256 != null) result.sourceSha256 = sourceSha256;
    if (testCases != null) result.testCases.addAll(testCases);
    if (allowUnisolatedSubprocess != null)
      result.allowUnisolatedSubprocess = allowUnisolatedSubprocess;
    return result;
  }

  TestXToolCandidateRequest._();

  factory TestXToolCandidateRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TestXToolCandidateRequest()..mergeFromBuffer(data, registry);
  factory TestXToolCandidateRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TestXToolCandidateRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'TestXToolCandidateRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: TestXToolCandidateRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'candidateId')
    ..aOS(2, _omitFieldNames ? '' : 'sourceSha256')
    ..pPM<XToolTestCase>(3, _omitFieldNames ? '' : 'testCases',
        subBuilder: XToolTestCase.$_createMessage)
    ..aOB(4, _omitFieldNames ? '' : 'allowUnisolatedSubprocess')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TestXToolCandidateRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TestXToolCandidateRequest copyWith(
          void Function(TestXToolCandidateRequest) updates) =>
      super.copyWith((message) => updates(message as TestXToolCandidateRequest))
          as TestXToolCandidateRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use TestXToolCandidateRequest() / TestXToolCandidateRequest.new instead')
  static TestXToolCandidateRequest create() => TestXToolCandidateRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      TestXToolCandidateRequest._();
  @$core.override
  TestXToolCandidateRequest createEmptyInstance() =>
      TestXToolCandidateRequest._();
  @$core.pragma('dart2js:noInline')
  static TestXToolCandidateRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<TestXToolCandidateRequest>(
          TestXToolCandidateRequest.$_createMessage);
  static TestXToolCandidateRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get candidateId => $_getSZ(0);
  @$pb.TagNumber(1)
  set candidateId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCandidateId() => $_has(0);
  @$pb.TagNumber(1)
  void clearCandidateId() => $_clearField(1);

  /// Required exact SHA-256 binding against the candidate's current source_sha256.
  @$pb.TagNumber(2)
  $core.String get sourceSha256 => $_getSZ(1);
  @$pb.TagNumber(2)
  set sourceSha256($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSourceSha256() => $_has(1);
  @$pb.TagNumber(2)
  void clearSourceSha256() => $_clearField(2);

  /// Bounded fixture cases (up to 8). If empty, runs one default "{}" smoke case.
  @$pb.TagNumber(3)
  $pb.PbList<XToolTestCase> get testCases => $_getList(2);

  /// Required explicit acknowledgement when the orchestrator is running the
  /// non-isolated subprocess fallback (TURING_XTOOLS_SANDBOX_MODE=subprocess).
  /// Not required in container sandbox mode (--network=none).
  @$pb.TagNumber(4)
  $core.bool get allowUnisolatedSubprocess => $_getBF(3);
  @$pb.TagNumber(4)
  set allowUnisolatedSubprocess($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAllowUnisolatedSubprocess() => $_has(3);
  @$pb.TagNumber(4)
  void clearAllowUnisolatedSubprocess() => $_clearField(4);
}

class TestXToolCandidateResponse extends $pb.GeneratedMessage {
  factory TestXToolCandidateResponse({
    ToolCandidate? candidate,
    XToolTestSummary? summary,
    $core.Iterable<XToolTestCaseResult>? results,
  }) {
    final result = TestXToolCandidateResponse._();
    if (candidate != null) result.candidate = candidate;
    if (summary != null) result.summary = summary;
    if (results != null) result.results.addAll(results);
    return result;
  }

  TestXToolCandidateResponse._();

  factory TestXToolCandidateResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TestXToolCandidateResponse()..mergeFromBuffer(data, registry);
  factory TestXToolCandidateResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TestXToolCandidateResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'TestXToolCandidateResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: TestXToolCandidateResponse.$_createMessage)
    ..aOM<ToolCandidate>(1, _omitFieldNames ? '' : 'candidate',
        subBuilder: ToolCandidate.$_createMessage)
    ..aOM<XToolTestSummary>(2, _omitFieldNames ? '' : 'summary',
        subBuilder: XToolTestSummary.$_createMessage)
    ..pPM<XToolTestCaseResult>(3, _omitFieldNames ? '' : 'results',
        subBuilder: XToolTestCaseResult.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TestXToolCandidateResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TestXToolCandidateResponse copyWith(
          void Function(TestXToolCandidateResponse) updates) =>
      super.copyWith(
              (message) => updates(message as TestXToolCandidateResponse))
          as TestXToolCandidateResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use TestXToolCandidateResponse() / TestXToolCandidateResponse.new instead')
  static TestXToolCandidateResponse create() => TestXToolCandidateResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      TestXToolCandidateResponse._();
  @$core.override
  TestXToolCandidateResponse createEmptyInstance() =>
      TestXToolCandidateResponse._();
  @$core.pragma('dart2js:noInline')
  static TestXToolCandidateResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<TestXToolCandidateResponse>(
          TestXToolCandidateResponse.$_createMessage);
  static TestXToolCandidateResponse? _defaultInstance;

  @$pb.TagNumber(1)
  ToolCandidate get candidate => $_getN(0);
  @$pb.TagNumber(1)
  set candidate(ToolCandidate value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasCandidate() => $_has(0);
  @$pb.TagNumber(1)
  void clearCandidate() => $_clearField(1);
  @$pb.TagNumber(1)
  ToolCandidate ensureCandidate() => $_ensure(0);

  @$pb.TagNumber(2)
  XToolTestSummary get summary => $_getN(1);
  @$pb.TagNumber(2)
  set summary(XToolTestSummary value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasSummary() => $_has(1);
  @$pb.TagNumber(2)
  void clearSummary() => $_clearField(2);
  @$pb.TagNumber(2)
  XToolTestSummary ensureSummary() => $_ensure(1);

  @$pb.TagNumber(3)
  $pb.PbList<XToolTestCaseResult> get results => $_getList(2);
}

/// One immutable approved or rolled-back revision of a custom tool candidate.
class XToolRevision extends $pb.GeneratedMessage {
  factory XToolRevision({
    $core.String? revisionId,
    $core.String? candidateId,
    $core.int? revisionNumber,
    $core.String? sourceSha256,
    $core.String? manifestJson,
    $core.String? displayName,
    $core.String? description,
    XToolRuntime? runtime,
    $core.String? inputSchemaJson,
    $core.String? sourceCode,
    $core.Iterable<$core.String>? declaredEnv,
    $core.int? timeoutMs,
    $core.int? maxOutputBytes,
    $core.Iterable<XToolScanFinding>? scanFindings,
    $core.String? action,
    $core.String? actorType,
    $core.String? actorId,
    $core.String? rolledBackFromRevisionId,
    $1.Timestamp? createdAt,
  }) {
    final result = XToolRevision._();
    if (revisionId != null) result.revisionId = revisionId;
    if (candidateId != null) result.candidateId = candidateId;
    if (revisionNumber != null) result.revisionNumber = revisionNumber;
    if (sourceSha256 != null) result.sourceSha256 = sourceSha256;
    if (manifestJson != null) result.manifestJson = manifestJson;
    if (displayName != null) result.displayName = displayName;
    if (description != null) result.description = description;
    if (runtime != null) result.runtime = runtime;
    if (inputSchemaJson != null) result.inputSchemaJson = inputSchemaJson;
    if (sourceCode != null) result.sourceCode = sourceCode;
    if (declaredEnv != null) result.declaredEnv.addAll(declaredEnv);
    if (timeoutMs != null) result.timeoutMs = timeoutMs;
    if (maxOutputBytes != null) result.maxOutputBytes = maxOutputBytes;
    if (scanFindings != null) result.scanFindings.addAll(scanFindings);
    if (action != null) result.action = action;
    if (actorType != null) result.actorType = actorType;
    if (actorId != null) result.actorId = actorId;
    if (rolledBackFromRevisionId != null)
      result.rolledBackFromRevisionId = rolledBackFromRevisionId;
    if (createdAt != null) result.createdAt = createdAt;
    return result;
  }

  XToolRevision._();

  factory XToolRevision.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      XToolRevision()..mergeFromBuffer(data, registry);
  factory XToolRevision.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      XToolRevision()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'XToolRevision',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: XToolRevision.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'revisionId')
    ..aOS(2, _omitFieldNames ? '' : 'candidateId')
    ..aI(3, _omitFieldNames ? '' : 'revisionNumber')
    ..aOS(4, _omitFieldNames ? '' : 'sourceSha256')
    ..aOS(5, _omitFieldNames ? '' : 'manifestJson')
    ..aOS(6, _omitFieldNames ? '' : 'displayName')
    ..aOS(7, _omitFieldNames ? '' : 'description')
    ..aE<XToolRuntime>(8, _omitFieldNames ? '' : 'runtime',
        enumValues: XToolRuntime.values)
    ..aOS(9, _omitFieldNames ? '' : 'inputSchemaJson')
    ..aOS(10, _omitFieldNames ? '' : 'sourceCode')
    ..pPS(11, _omitFieldNames ? '' : 'declaredEnv')
    ..aI(12, _omitFieldNames ? '' : 'timeoutMs')
    ..aI(13, _omitFieldNames ? '' : 'maxOutputBytes')
    ..pPM<XToolScanFinding>(14, _omitFieldNames ? '' : 'scanFindings',
        subBuilder: XToolScanFinding.$_createMessage)
    ..aOS(15, _omitFieldNames ? '' : 'action')
    ..aOS(16, _omitFieldNames ? '' : 'actorType')
    ..aOS(17, _omitFieldNames ? '' : 'actorId')
    ..aOS(18, _omitFieldNames ? '' : 'rolledBackFromRevisionId')
    ..aOM<$1.Timestamp>(19, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  XToolRevision clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  XToolRevision copyWith(void Function(XToolRevision) updates) =>
      super.copyWith((message) => updates(message as XToolRevision))
          as XToolRevision;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use XToolRevision() / XToolRevision.new instead')
  static XToolRevision create() => XToolRevision._();
  static $pb.GeneratedMessage $_createMessage() => XToolRevision._();
  @$core.override
  XToolRevision createEmptyInstance() => XToolRevision._();
  @$core.pragma('dart2js:noInline')
  static XToolRevision getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<XToolRevision>(
          XToolRevision.$_createMessage);
  static XToolRevision? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get revisionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set revisionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRevisionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRevisionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get candidateId => $_getSZ(1);
  @$pb.TagNumber(2)
  set candidateId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCandidateId() => $_has(1);
  @$pb.TagNumber(2)
  void clearCandidateId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get revisionNumber => $_getIZ(2);
  @$pb.TagNumber(3)
  set revisionNumber($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRevisionNumber() => $_has(2);
  @$pb.TagNumber(3)
  void clearRevisionNumber() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get sourceSha256 => $_getSZ(3);
  @$pb.TagNumber(4)
  set sourceSha256($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasSourceSha256() => $_has(3);
  @$pb.TagNumber(4)
  void clearSourceSha256() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get manifestJson => $_getSZ(4);
  @$pb.TagNumber(5)
  set manifestJson($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasManifestJson() => $_has(4);
  @$pb.TagNumber(5)
  void clearManifestJson() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get displayName => $_getSZ(5);
  @$pb.TagNumber(6)
  set displayName($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasDisplayName() => $_has(5);
  @$pb.TagNumber(6)
  void clearDisplayName() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get description => $_getSZ(6);
  @$pb.TagNumber(7)
  set description($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasDescription() => $_has(6);
  @$pb.TagNumber(7)
  void clearDescription() => $_clearField(7);

  @$pb.TagNumber(8)
  XToolRuntime get runtime => $_getN(7);
  @$pb.TagNumber(8)
  set runtime(XToolRuntime value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasRuntime() => $_has(7);
  @$pb.TagNumber(8)
  void clearRuntime() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get inputSchemaJson => $_getSZ(8);
  @$pb.TagNumber(9)
  set inputSchemaJson($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasInputSchemaJson() => $_has(8);
  @$pb.TagNumber(9)
  void clearInputSchemaJson() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get sourceCode => $_getSZ(9);
  @$pb.TagNumber(10)
  set sourceCode($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasSourceCode() => $_has(9);
  @$pb.TagNumber(10)
  void clearSourceCode() => $_clearField(10);

  @$pb.TagNumber(11)
  $pb.PbList<$core.String> get declaredEnv => $_getList(10);

  @$pb.TagNumber(12)
  $core.int get timeoutMs => $_getIZ(11);
  @$pb.TagNumber(12)
  set timeoutMs($core.int value) => $_setSignedInt32(11, value);
  @$pb.TagNumber(12)
  $core.bool hasTimeoutMs() => $_has(11);
  @$pb.TagNumber(12)
  void clearTimeoutMs() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.int get maxOutputBytes => $_getIZ(12);
  @$pb.TagNumber(13)
  set maxOutputBytes($core.int value) => $_setSignedInt32(12, value);
  @$pb.TagNumber(13)
  $core.bool hasMaxOutputBytes() => $_has(12);
  @$pb.TagNumber(13)
  void clearMaxOutputBytes() => $_clearField(13);

  @$pb.TagNumber(14)
  $pb.PbList<XToolScanFinding> get scanFindings => $_getList(13);

  /// "approved" or "rolled_back".
  @$pb.TagNumber(15)
  $core.String get action => $_getSZ(14);
  @$pb.TagNumber(15)
  set action($core.String value) => $_setString(14, value);
  @$pb.TagNumber(15)
  $core.bool hasAction() => $_has(14);
  @$pb.TagNumber(15)
  void clearAction() => $_clearField(15);

  @$pb.TagNumber(16)
  $core.String get actorType => $_getSZ(15);
  @$pb.TagNumber(16)
  set actorType($core.String value) => $_setString(15, value);
  @$pb.TagNumber(16)
  $core.bool hasActorType() => $_has(15);
  @$pb.TagNumber(16)
  void clearActorType() => $_clearField(16);

  @$pb.TagNumber(17)
  $core.String get actorId => $_getSZ(16);
  @$pb.TagNumber(17)
  set actorId($core.String value) => $_setString(16, value);
  @$pb.TagNumber(17)
  $core.bool hasActorId() => $_has(16);
  @$pb.TagNumber(17)
  void clearActorId() => $_clearField(17);

  @$pb.TagNumber(18)
  $core.String get rolledBackFromRevisionId => $_getSZ(17);
  @$pb.TagNumber(18)
  set rolledBackFromRevisionId($core.String value) => $_setString(17, value);
  @$pb.TagNumber(18)
  $core.bool hasRolledBackFromRevisionId() => $_has(17);
  @$pb.TagNumber(18)
  void clearRolledBackFromRevisionId() => $_clearField(18);

  @$pb.TagNumber(19)
  $1.Timestamp get createdAt => $_getN(18);
  @$pb.TagNumber(19)
  set createdAt($1.Timestamp value) => $_setField(19, value);
  @$pb.TagNumber(19)
  $core.bool hasCreatedAt() => $_has(18);
  @$pb.TagNumber(19)
  void clearCreatedAt() => $_clearField(19);
  @$pb.TagNumber(19)
  $1.Timestamp ensureCreatedAt() => $_ensure(18);
}

class ListXToolRevisionsRequest extends $pb.GeneratedMessage {
  factory ListXToolRevisionsRequest({
    $core.String? candidateId,
    $core.int? limit,
  }) {
    final result = ListXToolRevisionsRequest._();
    if (candidateId != null) result.candidateId = candidateId;
    if (limit != null) result.limit = limit;
    return result;
  }

  ListXToolRevisionsRequest._();

  factory ListXToolRevisionsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListXToolRevisionsRequest()..mergeFromBuffer(data, registry);
  factory ListXToolRevisionsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListXToolRevisionsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListXToolRevisionsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListXToolRevisionsRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'candidateId')
    ..aI(2, _omitFieldNames ? '' : 'limit')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListXToolRevisionsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListXToolRevisionsRequest copyWith(
          void Function(ListXToolRevisionsRequest) updates) =>
      super.copyWith((message) => updates(message as ListXToolRevisionsRequest))
          as ListXToolRevisionsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListXToolRevisionsRequest() / ListXToolRevisionsRequest.new instead')
  static ListXToolRevisionsRequest create() => ListXToolRevisionsRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListXToolRevisionsRequest._();
  @$core.override
  ListXToolRevisionsRequest createEmptyInstance() =>
      ListXToolRevisionsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListXToolRevisionsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListXToolRevisionsRequest>(
          ListXToolRevisionsRequest.$_createMessage);
  static ListXToolRevisionsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get candidateId => $_getSZ(0);
  @$pb.TagNumber(1)
  set candidateId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCandidateId() => $_has(0);
  @$pb.TagNumber(1)
  void clearCandidateId() => $_clearField(1);

  /// Maximum revisions returned (default 25, max 50; further bounded by gRPC size safety ceiling).
  @$pb.TagNumber(2)
  $core.int get limit => $_getIZ(1);
  @$pb.TagNumber(2)
  set limit($core.int value) => $_setSignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLimit() => $_has(1);
  @$pb.TagNumber(2)
  void clearLimit() => $_clearField(2);
}

class ListXToolRevisionsResponse extends $pb.GeneratedMessage {
  factory ListXToolRevisionsResponse({
    $core.Iterable<XToolRevision>? revisions,
    $core.bool? hasMore,
  }) {
    final result = ListXToolRevisionsResponse._();
    if (revisions != null) result.revisions.addAll(revisions);
    if (hasMore != null) result.hasMore = hasMore;
    return result;
  }

  ListXToolRevisionsResponse._();

  factory ListXToolRevisionsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListXToolRevisionsResponse()..mergeFromBuffer(data, registry);
  factory ListXToolRevisionsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListXToolRevisionsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListXToolRevisionsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListXToolRevisionsResponse.$_createMessage)
    ..pPM<XToolRevision>(1, _omitFieldNames ? '' : 'revisions',
        subBuilder: XToolRevision.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'hasMore')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListXToolRevisionsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListXToolRevisionsResponse copyWith(
          void Function(ListXToolRevisionsResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListXToolRevisionsResponse))
          as ListXToolRevisionsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListXToolRevisionsResponse() / ListXToolRevisionsResponse.new instead')
  static ListXToolRevisionsResponse create() => ListXToolRevisionsResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListXToolRevisionsResponse._();
  @$core.override
  ListXToolRevisionsResponse createEmptyInstance() =>
      ListXToolRevisionsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListXToolRevisionsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListXToolRevisionsResponse>(
          ListXToolRevisionsResponse.$_createMessage);
  static ListXToolRevisionsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<XToolRevision> get revisions => $_getList(0);

  @$pb.TagNumber(2)
  $core.bool get hasMore => $_getBF(1);
  @$pb.TagNumber(2)
  set hasMore($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasHasMore() => $_has(1);
  @$pb.TagNumber(2)
  void clearHasMore() => $_clearField(2);
}

class RollbackXToolCandidateRequest extends $pb.GeneratedMessage {
  factory RollbackXToolCandidateRequest({
    $core.String? candidateId,
    $core.String? targetRevisionId,
    $core.String? expectedCurrentSourceSha256,
  }) {
    final result = RollbackXToolCandidateRequest._();
    if (candidateId != null) result.candidateId = candidateId;
    if (targetRevisionId != null) result.targetRevisionId = targetRevisionId;
    if (expectedCurrentSourceSha256 != null)
      result.expectedCurrentSourceSha256 = expectedCurrentSourceSha256;
    return result;
  }

  RollbackXToolCandidateRequest._();

  factory RollbackXToolCandidateRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RollbackXToolCandidateRequest()..mergeFromBuffer(data, registry);
  factory RollbackXToolCandidateRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RollbackXToolCandidateRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RollbackXToolCandidateRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RollbackXToolCandidateRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'candidateId')
    ..aOS(2, _omitFieldNames ? '' : 'targetRevisionId')
    ..aOS(3, _omitFieldNames ? '' : 'expectedCurrentSourceSha256')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RollbackXToolCandidateRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RollbackXToolCandidateRequest copyWith(
          void Function(RollbackXToolCandidateRequest) updates) =>
      super.copyWith(
              (message) => updates(message as RollbackXToolCandidateRequest))
          as RollbackXToolCandidateRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RollbackXToolCandidateRequest() / RollbackXToolCandidateRequest.new instead')
  static RollbackXToolCandidateRequest create() =>
      RollbackXToolCandidateRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RollbackXToolCandidateRequest._();
  @$core.override
  RollbackXToolCandidateRequest createEmptyInstance() =>
      RollbackXToolCandidateRequest._();
  @$core.pragma('dart2js:noInline')
  static RollbackXToolCandidateRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RollbackXToolCandidateRequest>(
          RollbackXToolCandidateRequest.$_createMessage);
  static RollbackXToolCandidateRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get candidateId => $_getSZ(0);
  @$pb.TagNumber(1)
  set candidateId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCandidateId() => $_has(0);
  @$pb.TagNumber(1)
  void clearCandidateId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get targetRevisionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set targetRevisionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTargetRevisionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearTargetRevisionId() => $_clearField(2);

  /// Required compare-and-set binding against the candidate's current source_sha256.
  @$pb.TagNumber(3)
  $core.String get expectedCurrentSourceSha256 => $_getSZ(2);
  @$pb.TagNumber(3)
  set expectedCurrentSourceSha256($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasExpectedCurrentSourceSha256() => $_has(2);
  @$pb.TagNumber(3)
  void clearExpectedCurrentSourceSha256() => $_clearField(3);
}

class RollbackXToolCandidateResponse extends $pb.GeneratedMessage {
  factory RollbackXToolCandidateResponse({
    ToolCandidate? candidate,
    XToolRevision? appliedRevision,
  }) {
    final result = RollbackXToolCandidateResponse._();
    if (candidate != null) result.candidate = candidate;
    if (appliedRevision != null) result.appliedRevision = appliedRevision;
    return result;
  }

  RollbackXToolCandidateResponse._();

  factory RollbackXToolCandidateResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RollbackXToolCandidateResponse()..mergeFromBuffer(data, registry);
  factory RollbackXToolCandidateResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RollbackXToolCandidateResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RollbackXToolCandidateResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RollbackXToolCandidateResponse.$_createMessage)
    ..aOM<ToolCandidate>(1, _omitFieldNames ? '' : 'candidate',
        subBuilder: ToolCandidate.$_createMessage)
    ..aOM<XToolRevision>(2, _omitFieldNames ? '' : 'appliedRevision',
        subBuilder: XToolRevision.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RollbackXToolCandidateResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RollbackXToolCandidateResponse copyWith(
          void Function(RollbackXToolCandidateResponse) updates) =>
      super.copyWith(
              (message) => updates(message as RollbackXToolCandidateResponse))
          as RollbackXToolCandidateResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RollbackXToolCandidateResponse() / RollbackXToolCandidateResponse.new instead')
  static RollbackXToolCandidateResponse create() =>
      RollbackXToolCandidateResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      RollbackXToolCandidateResponse._();
  @$core.override
  RollbackXToolCandidateResponse createEmptyInstance() =>
      RollbackXToolCandidateResponse._();
  @$core.pragma('dart2js:noInline')
  static RollbackXToolCandidateResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RollbackXToolCandidateResponse>(
          RollbackXToolCandidateResponse.$_createMessage);
  static RollbackXToolCandidateResponse? _defaultInstance;

  @$pb.TagNumber(1)
  ToolCandidate get candidate => $_getN(0);
  @$pb.TagNumber(1)
  set candidate(ToolCandidate value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasCandidate() => $_has(0);
  @$pb.TagNumber(1)
  void clearCandidate() => $_clearField(1);
  @$pb.TagNumber(1)
  ToolCandidate ensureCandidate() => $_ensure(0);

  @$pb.TagNumber(2)
  XToolRevision get appliedRevision => $_getN(1);
  @$pb.TagNumber(2)
  set appliedRevision(XToolRevision value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasAppliedRevision() => $_has(1);
  @$pb.TagNumber(2)
  void clearAppliedRevision() => $_clearField(2);
  @$pb.TagNumber(2)
  XToolRevision ensureAppliedRevision() => $_ensure(1);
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
    $core.String? sandboxMode,
    $core.bool? networkIsolated,
  }) {
    final result = ListToolCandidatesResponse._();
    if (candidates != null) result.candidates.addAll(candidates);
    if (runtimeEnabled != null) result.runtimeEnabled = runtimeEnabled;
    if (maxTimeoutMs != null) result.maxTimeoutMs = maxTimeoutMs;
    if (maxOutputBytes != null) result.maxOutputBytes = maxOutputBytes;
    if (sandboxMode != null) result.sandboxMode = sandboxMode;
    if (networkIsolated != null) result.networkIsolated = networkIsolated;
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
    ..aOS(5, _omitFieldNames ? '' : 'sandboxMode')
    ..aOB(6, _omitFieldNames ? '' : 'networkIsolated')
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

  /// Active sandbox backend ("subprocess" or "container").
  @$pb.TagNumber(5)
  $core.String get sandboxMode => $_getSZ(4);
  @$pb.TagNumber(5)
  set sandboxMode($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasSandboxMode() => $_has(4);
  @$pb.TagNumber(5)
  void clearSandboxMode() => $_clearField(5);

  /// True only when the active backend enforces OS network isolation (--network=none).
  @$pb.TagNumber(6)
  $core.bool get networkIsolated => $_getBF(5);
  @$pb.TagNumber(6)
  set networkIsolated($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasNetworkIsolated() => $_has(5);
  @$pb.TagNumber(6)
  void clearNetworkIsolated() => $_clearField(6);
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
