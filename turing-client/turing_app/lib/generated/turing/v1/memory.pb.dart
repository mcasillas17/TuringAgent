// This is a generated file - do not edit.
//
// Generated from turing/v1/memory.proto.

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

import 'common.pb.dart' as $3;
import 'memory.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'memory.pbenum.dart';

/// Where a claim came from, and whether it still stands.
class MemoryProvenance extends $pb.GeneratedMessage {
  factory MemoryProvenance({
    MemoryProvenanceKind? kind,
    $core.String? sourceSessionId,
    $core.String? sourceSessionTitle,
    $1.Timestamp? observedAt,
    $core.bool? withdrawn,
    $1.Timestamp? withdrawnAt,
    $core.int? evidenceCount,
  }) {
    final result = MemoryProvenance._();
    if (kind != null) result.kind = kind;
    if (sourceSessionId != null) result.sourceSessionId = sourceSessionId;
    if (sourceSessionTitle != null)
      result.sourceSessionTitle = sourceSessionTitle;
    if (observedAt != null) result.observedAt = observedAt;
    if (withdrawn != null) result.withdrawn = withdrawn;
    if (withdrawnAt != null) result.withdrawnAt = withdrawnAt;
    if (evidenceCount != null) result.evidenceCount = evidenceCount;
    return result;
  }

  MemoryProvenance._();

  factory MemoryProvenance.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryProvenance()..mergeFromBuffer(data, registry);
  factory MemoryProvenance.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryProvenance()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MemoryProvenance',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: MemoryProvenance.$_createMessage)
    ..aE<MemoryProvenanceKind>(1, _omitFieldNames ? '' : 'kind',
        enumValues: MemoryProvenanceKind.values)
    ..aOS(2, _omitFieldNames ? '' : 'sourceSessionId')
    ..aOS(3, _omitFieldNames ? '' : 'sourceSessionTitle')
    ..aOM<$1.Timestamp>(4, _omitFieldNames ? '' : 'observedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOB(5, _omitFieldNames ? '' : 'withdrawn')
    ..aOM<$1.Timestamp>(6, _omitFieldNames ? '' : 'withdrawnAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aI(7, _omitFieldNames ? '' : 'evidenceCount')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryProvenance clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryProvenance copyWith(void Function(MemoryProvenance) updates) =>
      super.copyWith((message) => updates(message as MemoryProvenance))
          as MemoryProvenance;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use MemoryProvenance() / MemoryProvenance.new instead')
  static MemoryProvenance create() => MemoryProvenance._();
  static $pb.GeneratedMessage $_createMessage() => MemoryProvenance._();
  @$core.override
  MemoryProvenance createEmptyInstance() => MemoryProvenance._();
  @$core.pragma('dart2js:noInline')
  static MemoryProvenance getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<MemoryProvenance>(
          MemoryProvenance.$_createMessage);
  static MemoryProvenance? _defaultInstance;

  @$pb.TagNumber(1)
  MemoryProvenanceKind get kind => $_getN(0);
  @$pb.TagNumber(1)
  set kind(MemoryProvenanceKind value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasKind() => $_has(0);
  @$pb.TagNumber(1)
  void clearKind() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sourceSessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sourceSessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSourceSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSourceSessionId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get sourceSessionTitle => $_getSZ(2);
  @$pb.TagNumber(3)
  set sourceSessionTitle($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSourceSessionTitle() => $_has(2);
  @$pb.TagNumber(3)
  void clearSourceSessionTitle() => $_clearField(3);

  @$pb.TagNumber(4)
  $1.Timestamp get observedAt => $_getN(3);
  @$pb.TagNumber(4)
  set observedAt($1.Timestamp value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasObservedAt() => $_has(3);
  @$pb.TagNumber(4)
  void clearObservedAt() => $_clearField(4);
  @$pb.TagNumber(4)
  $1.Timestamp ensureObservedAt() => $_ensure(3);

  /// Set once the originating session is gone. The note survives deletion, so
  /// the client has to be able to say the evidence behind it no longer exists
  /// rather than presenting an unsupported claim as supported.
  @$pb.TagNumber(5)
  $core.bool get withdrawn => $_getBF(4);
  @$pb.TagNumber(5)
  set withdrawn($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasWithdrawn() => $_has(4);
  @$pb.TagNumber(5)
  void clearWithdrawn() => $_clearField(5);

  @$pb.TagNumber(6)
  $1.Timestamp get withdrawnAt => $_getN(5);
  @$pb.TagNumber(6)
  set withdrawnAt($1.Timestamp value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasWithdrawnAt() => $_has(5);
  @$pb.TagNumber(6)
  void clearWithdrawnAt() => $_clearField(6);
  @$pb.TagNumber(6)
  $1.Timestamp ensureWithdrawnAt() => $_ensure(5);

  /// Count only. Excerpts are never returned; the vault holds hashes of them.
  @$pb.TagNumber(7)
  $core.int get evidenceCount => $_getIZ(6);
  @$pb.TagNumber(7)
  set evidenceCount($core.int value) => $_setSignedInt32(6, value);
  @$pb.TagNumber(7)
  $core.bool hasEvidenceCount() => $_has(6);
  @$pb.TagNumber(7)
  void clearEvidenceCount() => $_clearField(7);
}

/// A proposed memory awaiting the user's decision.
class MemoryCandidate extends $pb.GeneratedMessage {
  factory MemoryCandidate({
    $core.String? candidateId,
    MemoryCandidateKind? kind,
    $core.String? inboxPath,
    $core.String? content,
    $core.String? contentHash,
    MemoryCandidateState? state,
    $core.Iterable<MemoryProvenance>? provenance,
    $core.String? promotedNoteId,
    $1.Timestamp? createdAt,
    $1.Timestamp? updatedAt,
    $1.Timestamp? decidedAt,
    $core.String? parseError,
    MemoryUnavailableReason? unavailableReason,
    $core.bool? managed,
    $core.bool? untracked,
    $3.MemorySensitivity? sensitivity,
    MemoryCandidateOrigin? origin,
  }) {
    final result = MemoryCandidate._();
    if (candidateId != null) result.candidateId = candidateId;
    if (kind != null) result.kind = kind;
    if (inboxPath != null) result.inboxPath = inboxPath;
    if (content != null) result.content = content;
    if (contentHash != null) result.contentHash = contentHash;
    if (state != null) result.state = state;
    if (provenance != null) result.provenance.addAll(provenance);
    if (promotedNoteId != null) result.promotedNoteId = promotedNoteId;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    if (decidedAt != null) result.decidedAt = decidedAt;
    if (parseError != null) result.parseError = parseError;
    if (unavailableReason != null) result.unavailableReason = unavailableReason;
    if (managed != null) result.managed = managed;
    if (untracked != null) result.untracked = untracked;
    if (sensitivity != null) result.sensitivity = sensitivity;
    if (origin != null) result.origin = origin;
    return result;
  }

  MemoryCandidate._();

  factory MemoryCandidate.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryCandidate()..mergeFromBuffer(data, registry);
  factory MemoryCandidate.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryCandidate()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MemoryCandidate',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: MemoryCandidate.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'candidateId')
    ..aE<MemoryCandidateKind>(2, _omitFieldNames ? '' : 'kind',
        enumValues: MemoryCandidateKind.values)
    ..aOS(3, _omitFieldNames ? '' : 'inboxPath')
    ..aOS(4, _omitFieldNames ? '' : 'content')
    ..aOS(5, _omitFieldNames ? '' : 'contentHash')
    ..aE<MemoryCandidateState>(6, _omitFieldNames ? '' : 'state',
        enumValues: MemoryCandidateState.values)
    ..pPM<MemoryProvenance>(7, _omitFieldNames ? '' : 'provenance',
        subBuilder: MemoryProvenance.$_createMessage)
    ..aOS(8, _omitFieldNames ? '' : 'promotedNoteId')
    ..aOM<$1.Timestamp>(9, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(10, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(11, _omitFieldNames ? '' : 'decidedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOS(12, _omitFieldNames ? '' : 'parseError')
    ..aE<MemoryUnavailableReason>(
        13, _omitFieldNames ? '' : 'unavailableReason',
        enumValues: MemoryUnavailableReason.values)
    ..aOB(14, _omitFieldNames ? '' : 'managed')
    ..aOB(15, _omitFieldNames ? '' : 'untracked')
    ..aE<$3.MemorySensitivity>(16, _omitFieldNames ? '' : 'sensitivity',
        enumValues: $3.MemorySensitivity.values)
    ..aE<MemoryCandidateOrigin>(17, _omitFieldNames ? '' : 'origin',
        enumValues: MemoryCandidateOrigin.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryCandidate clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryCandidate copyWith(void Function(MemoryCandidate) updates) =>
      super.copyWith((message) => updates(message as MemoryCandidate))
          as MemoryCandidate;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use MemoryCandidate() / MemoryCandidate.new instead')
  static MemoryCandidate create() => MemoryCandidate._();
  static $pb.GeneratedMessage $_createMessage() => MemoryCandidate._();
  @$core.override
  MemoryCandidate createEmptyInstance() => MemoryCandidate._();
  @$core.pragma('dart2js:noInline')
  static MemoryCandidate getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<MemoryCandidate>(
          MemoryCandidate.$_createMessage);
  static MemoryCandidate? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get candidateId => $_getSZ(0);
  @$pb.TagNumber(1)
  set candidateId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCandidateId() => $_has(0);
  @$pb.TagNumber(1)
  void clearCandidateId() => $_clearField(1);

  @$pb.TagNumber(2)
  MemoryCandidateKind get kind => $_getN(1);
  @$pb.TagNumber(2)
  set kind(MemoryCandidateKind value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasKind() => $_has(1);
  @$pb.TagNumber(2)
  void clearKind() => $_clearField(2);

  /// Path of the inbox file, relative to the vault root, so the user can open
  /// the same thing Turing is describing.
  @$pb.TagNumber(3)
  $core.String get inboxPath => $_getSZ(2);
  @$pb.TagNumber(3)
  set inboxPath($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasInboxPath() => $_has(2);
  @$pb.TagNumber(3)
  void clearInboxPath() => $_clearField(3);

  /// The complete proposed text, never a preview or truncation: the user is
  /// being asked to accept exactly this.
  @$pb.TagNumber(4)
  $core.String get content => $_getSZ(3);
  @$pb.TagNumber(4)
  set content($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasContent() => $_has(3);
  @$pb.TagNumber(4)
  void clearContent() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get contentHash => $_getSZ(4);
  @$pb.TagNumber(5)
  set contentHash($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasContentHash() => $_has(4);
  @$pb.TagNumber(5)
  void clearContentHash() => $_clearField(5);

  @$pb.TagNumber(6)
  MemoryCandidateState get state => $_getN(5);
  @$pb.TagNumber(6)
  set state(MemoryCandidateState value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasState() => $_has(5);
  @$pb.TagNumber(6)
  void clearState() => $_clearField(6);

  @$pb.TagNumber(7)
  $pb.PbList<MemoryProvenance> get provenance => $_getList(6);

  @$pb.TagNumber(8)
  $core.String get promotedNoteId => $_getSZ(7);
  @$pb.TagNumber(8)
  set promotedNoteId($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasPromotedNoteId() => $_has(7);
  @$pb.TagNumber(8)
  void clearPromotedNoteId() => $_clearField(8);

  @$pb.TagNumber(9)
  $1.Timestamp get createdAt => $_getN(8);
  @$pb.TagNumber(9)
  set createdAt($1.Timestamp value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasCreatedAt() => $_has(8);
  @$pb.TagNumber(9)
  void clearCreatedAt() => $_clearField(9);
  @$pb.TagNumber(9)
  $1.Timestamp ensureCreatedAt() => $_ensure(8);

  @$pb.TagNumber(10)
  $1.Timestamp get updatedAt => $_getN(9);
  @$pb.TagNumber(10)
  set updatedAt($1.Timestamp value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasUpdatedAt() => $_has(9);
  @$pb.TagNumber(10)
  void clearUpdatedAt() => $_clearField(10);
  @$pb.TagNumber(10)
  $1.Timestamp ensureUpdatedAt() => $_ensure(9);

  @$pb.TagNumber(11)
  $1.Timestamp get decidedAt => $_getN(10);
  @$pb.TagNumber(11)
  set decidedAt($1.Timestamp value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasDecidedAt() => $_has(10);
  @$pb.TagNumber(11)
  void clearDecidedAt() => $_clearField(11);
  @$pb.TagNumber(11)
  $1.Timestamp ensureDecidedAt() => $_ensure(10);

  /// Human-readable detail for unavailable_reason. Empty when content is whole.
  @$pb.TagNumber(12)
  $core.String get parseError => $_getSZ(11);
  @$pb.TagNumber(12)
  set parseError($core.String value) => $_setString(11, value);
  @$pb.TagNumber(12)
  $core.bool hasParseError() => $_has(11);
  @$pb.TagNumber(12)
  void clearParseError() => $_clearField(12);

  @$pb.TagNumber(13)
  MemoryUnavailableReason get unavailableReason => $_getN(12);
  @$pb.TagNumber(13)
  set unavailableReason(MemoryUnavailableReason value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasUnavailableReason() => $_has(12);
  @$pb.TagNumber(13)
  void clearUnavailableReason() => $_clearField(13);

  /// False for a draft the user dropped into the inbox themselves. Turing has
  /// no row for it and will not rewrite or move it, so it is listed for reading
  /// and there is no RPC that promotes it — the user moves the file. A client
  /// that rendered an unmanaged draft with a Promote button would be offering
  /// an action the server refuses.
  @$pb.TagNumber(14)
  $core.bool get managed => $_getBF(13);
  @$pb.TagNumber(14)
  set managed($core.bool value) => $_setBool(13, value);
  @$pb.TagNumber(14)
  $core.bool hasManaged() => $_has(13);
  @$pb.TagNumber(14)
  void clearManaged() => $_clearField(14);

  /// True for an inbox file Turing wrote and then lost the record of: a
  /// creation that crashed between the write and its transaction. It is
  /// unmanaged for exactly the same reason a hand-dropped draft is — there is
  /// no row, so no decision RPC applies — but it is not the user's own draft,
  /// and telling them it is would be a lie about who wrote a claim about them.
  /// It is listed rather than deleted, because a file they may already have
  /// read is not something to remove on a guess.
  @$pb.TagNumber(15)
  $core.bool get untracked => $_getBF(14);
  @$pb.TagNumber(15)
  set untracked($core.bool value) => $_setBool(14, value);
  @$pb.TagNumber(15)
  $core.bool hasUntracked() => $_has(14);
  @$pb.TagNumber(15)
  void clearUntracked() => $_clearField(15);

  @$pb.TagNumber(16)
  $3.MemorySensitivity get sensitivity => $_getN(15);
  @$pb.TagNumber(16)
  set sensitivity($3.MemorySensitivity value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasSensitivity() => $_has(15);
  @$pb.TagNumber(16)
  void clearSensitivity() => $_clearField(16);

  @$pb.TagNumber(17)
  MemoryCandidateOrigin get origin => $_getN(16);
  @$pb.TagNumber(17)
  set origin(MemoryCandidateOrigin value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasOrigin() => $_has(16);
  @$pb.TagNumber(17)
  void clearOrigin() => $_clearField(17);
}

/// An accepted memory: a Markdown file in the user's vault.
class MemoryNote extends $pb.GeneratedMessage {
  factory MemoryNote({
    $core.String? noteId,
    $core.String? path,
    $core.String? title,
    $core.String? content,
    $core.String? contentHash,
    MemoryNoteStatus? status,
    $3.MemoryTier? tier,
    $core.Iterable<MemoryProvenance>? provenance,
    $1.Timestamp? createdAt,
    $1.Timestamp? updatedAt,
    $core.String? parseError,
    MemoryUnavailableReason? unavailableReason,
    $3.MemorySensitivity? sensitivity,
    $core.String? currentRevisionId,
    $core.int? revisionCount,
    $core.String? supersededByNoteId,
    $1.Timestamp? supersededAt,
  }) {
    final result = MemoryNote._();
    if (noteId != null) result.noteId = noteId;
    if (path != null) result.path = path;
    if (title != null) result.title = title;
    if (content != null) result.content = content;
    if (contentHash != null) result.contentHash = contentHash;
    if (status != null) result.status = status;
    if (tier != null) result.tier = tier;
    if (provenance != null) result.provenance.addAll(provenance);
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    if (parseError != null) result.parseError = parseError;
    if (unavailableReason != null) result.unavailableReason = unavailableReason;
    if (sensitivity != null) result.sensitivity = sensitivity;
    if (currentRevisionId != null) result.currentRevisionId = currentRevisionId;
    if (revisionCount != null) result.revisionCount = revisionCount;
    if (supersededByNoteId != null)
      result.supersededByNoteId = supersededByNoteId;
    if (supersededAt != null) result.supersededAt = supersededAt;
    return result;
  }

  MemoryNote._();

  factory MemoryNote.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryNote()..mergeFromBuffer(data, registry);
  factory MemoryNote.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryNote()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MemoryNote',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: MemoryNote.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'noteId')
    ..aOS(2, _omitFieldNames ? '' : 'path')
    ..aOS(3, _omitFieldNames ? '' : 'title')
    ..aOS(4, _omitFieldNames ? '' : 'content')
    ..aOS(5, _omitFieldNames ? '' : 'contentHash')
    ..aE<MemoryNoteStatus>(6, _omitFieldNames ? '' : 'status',
        enumValues: MemoryNoteStatus.values)
    ..aE<$3.MemoryTier>(7, _omitFieldNames ? '' : 'tier',
        enumValues: $3.MemoryTier.values)
    ..pPM<MemoryProvenance>(8, _omitFieldNames ? '' : 'provenance',
        subBuilder: MemoryProvenance.$_createMessage)
    ..aOM<$1.Timestamp>(9, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(10, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOS(11, _omitFieldNames ? '' : 'parseError')
    ..aE<MemoryUnavailableReason>(
        12, _omitFieldNames ? '' : 'unavailableReason',
        enumValues: MemoryUnavailableReason.values)
    ..aE<$3.MemorySensitivity>(13, _omitFieldNames ? '' : 'sensitivity',
        enumValues: $3.MemorySensitivity.values)
    ..aOS(14, _omitFieldNames ? '' : 'currentRevisionId')
    ..aI(15, _omitFieldNames ? '' : 'revisionCount')
    ..aOS(16, _omitFieldNames ? '' : 'supersededByNoteId')
    ..aOM<$1.Timestamp>(17, _omitFieldNames ? '' : 'supersededAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryNote clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryNote copyWith(void Function(MemoryNote) updates) =>
      super.copyWith((message) => updates(message as MemoryNote)) as MemoryNote;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use MemoryNote() / MemoryNote.new instead')
  static MemoryNote create() => MemoryNote._();
  static $pb.GeneratedMessage $_createMessage() => MemoryNote._();
  @$core.override
  MemoryNote createEmptyInstance() => MemoryNote._();
  @$core.pragma('dart2js:noInline')
  static MemoryNote getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<MemoryNote>(MemoryNote.$_createMessage);
  static MemoryNote? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get noteId => $_getSZ(0);
  @$pb.TagNumber(1)
  set noteId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasNoteId() => $_has(0);
  @$pb.TagNumber(1)
  void clearNoteId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get path => $_getSZ(1);
  @$pb.TagNumber(2)
  set path($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPath() => $_has(1);
  @$pb.TagNumber(2)
  void clearPath() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get title => $_getSZ(2);
  @$pb.TagNumber(3)
  set title($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTitle() => $_has(2);
  @$pb.TagNumber(3)
  void clearTitle() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get content => $_getSZ(3);
  @$pb.TagNumber(4)
  set content($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasContent() => $_has(3);
  @$pb.TagNumber(4)
  void clearContent() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get contentHash => $_getSZ(4);
  @$pb.TagNumber(5)
  set contentHash($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasContentHash() => $_has(4);
  @$pb.TagNumber(5)
  void clearContentHash() => $_clearField(5);

  @$pb.TagNumber(6)
  MemoryNoteStatus get status => $_getN(5);
  @$pb.TagNumber(6)
  set status(MemoryNoteStatus value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasStatus() => $_has(5);
  @$pb.TagNumber(6)
  void clearStatus() => $_clearField(6);

  @$pb.TagNumber(7)
  $3.MemoryTier get tier => $_getN(6);
  @$pb.TagNumber(7)
  set tier($3.MemoryTier value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasTier() => $_has(6);
  @$pb.TagNumber(7)
  void clearTier() => $_clearField(7);

  @$pb.TagNumber(8)
  $pb.PbList<MemoryProvenance> get provenance => $_getList(7);

  @$pb.TagNumber(9)
  $1.Timestamp get createdAt => $_getN(8);
  @$pb.TagNumber(9)
  set createdAt($1.Timestamp value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasCreatedAt() => $_has(8);
  @$pb.TagNumber(9)
  void clearCreatedAt() => $_clearField(9);
  @$pb.TagNumber(9)
  $1.Timestamp ensureCreatedAt() => $_ensure(8);

  @$pb.TagNumber(10)
  $1.Timestamp get updatedAt => $_getN(9);
  @$pb.TagNumber(10)
  set updatedAt($1.Timestamp value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasUpdatedAt() => $_has(9);
  @$pb.TagNumber(10)
  void clearUpdatedAt() => $_clearField(10);
  @$pb.TagNumber(10)
  $1.Timestamp ensureUpdatedAt() => $_ensure(9);

  @$pb.TagNumber(11)
  $core.String get parseError => $_getSZ(10);
  @$pb.TagNumber(11)
  set parseError($core.String value) => $_setString(10, value);
  @$pb.TagNumber(11)
  $core.bool hasParseError() => $_has(10);
  @$pb.TagNumber(11)
  void clearParseError() => $_clearField(11);

  @$pb.TagNumber(12)
  MemoryUnavailableReason get unavailableReason => $_getN(11);
  @$pb.TagNumber(12)
  set unavailableReason(MemoryUnavailableReason value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasUnavailableReason() => $_has(11);
  @$pb.TagNumber(12)
  void clearUnavailableReason() => $_clearField(12);

  @$pb.TagNumber(13)
  $3.MemorySensitivity get sensitivity => $_getN(12);
  @$pb.TagNumber(13)
  set sensitivity($3.MemorySensitivity value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasSensitivity() => $_has(12);
  @$pb.TagNumber(13)
  void clearSensitivity() => $_clearField(13);

  /// Current active revision ID for this belief, when tracked.
  @$pb.TagNumber(14)
  $core.String get currentRevisionId => $_getSZ(13);
  @$pb.TagNumber(14)
  set currentRevisionId($core.String value) => $_setString(13, value);
  @$pb.TagNumber(14)
  $core.bool hasCurrentRevisionId() => $_has(13);
  @$pb.TagNumber(14)
  void clearCurrentRevisionId() => $_clearField(14);

  /// Total immutable revisions recorded for this belief.
  @$pb.TagNumber(15)
  $core.int get revisionCount => $_getIZ(14);
  @$pb.TagNumber(15)
  set revisionCount($core.int value) => $_setSignedInt32(14, value);
  @$pb.TagNumber(15)
  $core.bool hasRevisionCount() => $_has(14);
  @$pb.TagNumber(15)
  void clearRevisionCount() => $_clearField(15);

  /// Non-empty when this belief was superseded by another belief. A superseded
  /// belief is excluded from current-belief search and recall while remaining
  /// inspectable and reversible in revision history.
  @$pb.TagNumber(16)
  $core.String get supersededByNoteId => $_getSZ(15);
  @$pb.TagNumber(16)
  set supersededByNoteId($core.String value) => $_setString(15, value);
  @$pb.TagNumber(16)
  $core.bool hasSupersededByNoteId() => $_has(15);
  @$pb.TagNumber(16)
  void clearSupersededByNoteId() => $_clearField(16);

  /// Set when this belief was superseded; remains set even if the superseding
  /// note is later deleted, until explicitly reverted.
  @$pb.TagNumber(17)
  $1.Timestamp get supersededAt => $_getN(16);
  @$pb.TagNumber(17)
  set supersededAt($1.Timestamp value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasSupersededAt() => $_has(16);
  @$pb.TagNumber(17)
  void clearSupersededAt() => $_clearField(17);
  @$pb.TagNumber(17)
  $1.Timestamp ensureSupersededAt() => $_ensure(16);
}

/// The single profile document.
class MemoryProfile extends $pb.GeneratedMessage {
  factory MemoryProfile({
    $core.String? content,
    $core.String? contentHash,
    MemoryNoteStatus? status,
    $1.Timestamp? updatedAt,
    $core.String? parseError,
    MemoryUnavailableReason? unavailableReason,
    $core.bool? pinnedTruncated,
    $core.int? pinnedBytes,
    $3.MemorySensitivity? sensitivity,
  }) {
    final result = MemoryProfile._();
    if (content != null) result.content = content;
    if (contentHash != null) result.contentHash = contentHash;
    if (status != null) result.status = status;
    if (updatedAt != null) result.updatedAt = updatedAt;
    if (parseError != null) result.parseError = parseError;
    if (unavailableReason != null) result.unavailableReason = unavailableReason;
    if (pinnedTruncated != null) result.pinnedTruncated = pinnedTruncated;
    if (pinnedBytes != null) result.pinnedBytes = pinnedBytes;
    if (sensitivity != null) result.sensitivity = sensitivity;
    return result;
  }

  MemoryProfile._();

  factory MemoryProfile.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryProfile()..mergeFromBuffer(data, registry);
  factory MemoryProfile.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryProfile()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MemoryProfile',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: MemoryProfile.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'content')
    ..aOS(2, _omitFieldNames ? '' : 'contentHash')
    ..aE<MemoryNoteStatus>(3, _omitFieldNames ? '' : 'status',
        enumValues: MemoryNoteStatus.values)
    ..aOM<$1.Timestamp>(4, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOS(5, _omitFieldNames ? '' : 'parseError')
    ..aE<MemoryUnavailableReason>(6, _omitFieldNames ? '' : 'unavailableReason',
        enumValues: MemoryUnavailableReason.values)
    ..aOB(7, _omitFieldNames ? '' : 'pinnedTruncated')
    ..aI(8, _omitFieldNames ? '' : 'pinnedBytes')
    ..aE<$3.MemorySensitivity>(9, _omitFieldNames ? '' : 'sensitivity',
        enumValues: $3.MemorySensitivity.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryProfile clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryProfile copyWith(void Function(MemoryProfile) updates) =>
      super.copyWith((message) => updates(message as MemoryProfile))
          as MemoryProfile;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use MemoryProfile() / MemoryProfile.new instead')
  static MemoryProfile create() => MemoryProfile._();
  static $pb.GeneratedMessage $_createMessage() => MemoryProfile._();
  @$core.override
  MemoryProfile createEmptyInstance() => MemoryProfile._();
  @$core.pragma('dart2js:noInline')
  static MemoryProfile getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<MemoryProfile>(
          MemoryProfile.$_createMessage);
  static MemoryProfile? _defaultInstance;

  /// The document as it stands on disk, whole. This is an editor's view, not a
  /// run's: the runtime's pin is bounded and carries a notice saying so, and
  /// handing that here would put words in the editor the user never typed and
  /// save them back into their own file.
  @$pb.TagNumber(1)
  $core.String get content => $_getSZ(0);
  @$pb.TagNumber(1)
  set content($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasContent() => $_has(0);
  @$pb.TagNumber(1)
  void clearContent() => $_clearField(1);

  /// A hash of exactly the bytes in `content`. Doubles as the compare-and-set
  /// token for ApplyMemoryProfile and for the user's own SaveMemoryProfile,
  /// which are verified against the file — so this can never be the pin's
  /// post-truncation hash, or a long document could be read and never saved.
  @$pb.TagNumber(2)
  $core.String get contentHash => $_getSZ(1);
  @$pb.TagNumber(2)
  set contentHash($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasContentHash() => $_has(1);
  @$pb.TagNumber(2)
  void clearContentHash() => $_clearField(2);

  @$pb.TagNumber(3)
  MemoryNoteStatus get status => $_getN(2);
  @$pb.TagNumber(3)
  set status(MemoryNoteStatus value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasStatus() => $_has(2);
  @$pb.TagNumber(3)
  void clearStatus() => $_clearField(3);

  @$pb.TagNumber(4)
  $1.Timestamp get updatedAt => $_getN(3);
  @$pb.TagNumber(4)
  set updatedAt($1.Timestamp value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasUpdatedAt() => $_has(3);
  @$pb.TagNumber(4)
  void clearUpdatedAt() => $_clearField(4);
  @$pb.TagNumber(4)
  $1.Timestamp ensureUpdatedAt() => $_ensure(3);

  @$pb.TagNumber(5)
  $core.String get parseError => $_getSZ(4);
  @$pb.TagNumber(5)
  set parseError($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasParseError() => $_has(4);
  @$pb.TagNumber(5)
  void clearParseError() => $_clearField(5);

  @$pb.TagNumber(6)
  MemoryUnavailableReason get unavailableReason => $_getN(5);
  @$pb.TagNumber(6)
  set unavailableReason(MemoryUnavailableReason value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasUnavailableReason() => $_has(5);
  @$pb.TagNumber(6)
  void clearUnavailableReason() => $_clearField(6);

  /// True when this document is longer than the runtime's pin budget, so a run
  /// carries a fragment of what is above. Stated rather than left for a client
  /// to infer from a byte count it would have to know the budget to interpret.
  @$pb.TagNumber(7)
  $core.bool get pinnedTruncated => $_getBF(6);
  @$pb.TagNumber(7)
  set pinnedTruncated($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasPinnedTruncated() => $_has(6);
  @$pb.TagNumber(7)
  void clearPinnedTruncated() => $_clearField(7);

  /// How many bytes of this document reach a prompt: the rune-safe cut at or
  /// below the budget when it is truncated, its whole length when it is not,
  /// and zero when nothing survives trimming. It counts the document's own
  /// bytes, never the truncation notice the runtime appends to the pin.
  @$pb.TagNumber(8)
  $core.int get pinnedBytes => $_getIZ(7);
  @$pb.TagNumber(8)
  set pinnedBytes($core.int value) => $_setSignedInt32(7, value);
  @$pb.TagNumber(8)
  $core.bool hasPinnedBytes() => $_has(7);
  @$pb.TagNumber(8)
  void clearPinnedBytes() => $_clearField(8);

  @$pb.TagNumber(9)
  $3.MemorySensitivity get sensitivity => $_getN(8);
  @$pb.TagNumber(9)
  set sensitivity($3.MemorySensitivity value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasSensitivity() => $_has(8);
  @$pb.TagNumber(9)
  void clearSensitivity() => $_clearField(9);
}

/// The single persona document: who Turing is.
///
/// It is not a second profile. The profile is a description of the user that
/// the agent may propose edits to; the persona is the user's instruction about
/// Turing, pinned unframed into every run, and no agent-facing path in the
/// system writes it. Its own message keeps that asymmetry visible on the wire
/// instead of leaving it to a comment on a shared one.
class MemoryPersona extends $pb.GeneratedMessage {
  factory MemoryPersona({
    $core.String? content,
    $core.String? contentHash,
    MemoryNoteStatus? status,
    $1.Timestamp? updatedAt,
    $core.String? parseError,
    MemoryUnavailableReason? unavailableReason,
    $core.bool? pinnedTruncated,
    $core.int? pinnedBytes,
    $3.MemorySensitivity? sensitivity,
  }) {
    final result = MemoryPersona._();
    if (content != null) result.content = content;
    if (contentHash != null) result.contentHash = contentHash;
    if (status != null) result.status = status;
    if (updatedAt != null) result.updatedAt = updatedAt;
    if (parseError != null) result.parseError = parseError;
    if (unavailableReason != null) result.unavailableReason = unavailableReason;
    if (pinnedTruncated != null) result.pinnedTruncated = pinnedTruncated;
    if (pinnedBytes != null) result.pinnedBytes = pinnedBytes;
    if (sensitivity != null) result.sensitivity = sensitivity;
    return result;
  }

  MemoryPersona._();

  factory MemoryPersona.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryPersona()..mergeFromBuffer(data, registry);
  factory MemoryPersona.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryPersona()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MemoryPersona',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: MemoryPersona.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'content')
    ..aOS(2, _omitFieldNames ? '' : 'contentHash')
    ..aE<MemoryNoteStatus>(3, _omitFieldNames ? '' : 'status',
        enumValues: MemoryNoteStatus.values)
    ..aOM<$1.Timestamp>(4, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOS(5, _omitFieldNames ? '' : 'parseError')
    ..aE<MemoryUnavailableReason>(6, _omitFieldNames ? '' : 'unavailableReason',
        enumValues: MemoryUnavailableReason.values)
    ..aOB(7, _omitFieldNames ? '' : 'pinnedTruncated')
    ..aI(8, _omitFieldNames ? '' : 'pinnedBytes')
    ..aE<$3.MemorySensitivity>(9, _omitFieldNames ? '' : 'sensitivity',
        enumValues: $3.MemorySensitivity.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryPersona clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryPersona copyWith(void Function(MemoryPersona) updates) =>
      super.copyWith((message) => updates(message as MemoryPersona))
          as MemoryPersona;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use MemoryPersona() / MemoryPersona.new instead')
  static MemoryPersona create() => MemoryPersona._();
  static $pb.GeneratedMessage $_createMessage() => MemoryPersona._();
  @$core.override
  MemoryPersona createEmptyInstance() => MemoryPersona._();
  @$core.pragma('dart2js:noInline')
  static MemoryPersona getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<MemoryPersona>(
          MemoryPersona.$_createMessage);
  static MemoryPersona? _defaultInstance;

  /// The document as it stands on disk, whole. See MemoryProfile.content.
  @$pb.TagNumber(1)
  $core.String get content => $_getSZ(0);
  @$pb.TagNumber(1)
  set content($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasContent() => $_has(0);
  @$pb.TagNumber(1)
  void clearContent() => $_clearField(1);

  /// A hash of exactly the bytes in `content`, and the compare-and-set token
  /// for SaveMemoryPersona.
  @$pb.TagNumber(2)
  $core.String get contentHash => $_getSZ(1);
  @$pb.TagNumber(2)
  set contentHash($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasContentHash() => $_has(1);
  @$pb.TagNumber(2)
  void clearContentHash() => $_clearField(2);

  /// Always UNMANAGED: Turing reads this document and never rewrites it.
  @$pb.TagNumber(3)
  MemoryNoteStatus get status => $_getN(2);
  @$pb.TagNumber(3)
  set status(MemoryNoteStatus value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasStatus() => $_has(2);
  @$pb.TagNumber(3)
  void clearStatus() => $_clearField(3);

  @$pb.TagNumber(4)
  $1.Timestamp get updatedAt => $_getN(3);
  @$pb.TagNumber(4)
  set updatedAt($1.Timestamp value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasUpdatedAt() => $_has(3);
  @$pb.TagNumber(4)
  void clearUpdatedAt() => $_clearField(4);
  @$pb.TagNumber(4)
  $1.Timestamp ensureUpdatedAt() => $_ensure(3);

  @$pb.TagNumber(5)
  $core.String get parseError => $_getSZ(4);
  @$pb.TagNumber(5)
  set parseError($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasParseError() => $_has(4);
  @$pb.TagNumber(5)
  void clearParseError() => $_clearField(5);

  @$pb.TagNumber(6)
  MemoryUnavailableReason get unavailableReason => $_getN(5);
  @$pb.TagNumber(6)
  set unavailableReason(MemoryUnavailableReason value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasUnavailableReason() => $_has(5);
  @$pb.TagNumber(6)
  void clearUnavailableReason() => $_clearField(6);

  /// True when a run carries only part of this document.
  @$pb.TagNumber(7)
  $core.bool get pinnedTruncated => $_getBF(6);
  @$pb.TagNumber(7)
  set pinnedTruncated($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasPinnedTruncated() => $_has(6);
  @$pb.TagNumber(7)
  void clearPinnedTruncated() => $_clearField(7);

  /// How many bytes of this document reach a prompt.
  @$pb.TagNumber(8)
  $core.int get pinnedBytes => $_getIZ(7);
  @$pb.TagNumber(8)
  set pinnedBytes($core.int value) => $_setSignedInt32(7, value);
  @$pb.TagNumber(8)
  $core.bool hasPinnedBytes() => $_has(7);
  @$pb.TagNumber(8)
  void clearPinnedBytes() => $_clearField(8);

  @$pb.TagNumber(9)
  $3.MemorySensitivity get sensitivity => $_getN(8);
  @$pb.TagNumber(9)
  set sensitivity($3.MemorySensitivity value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasSensitivity() => $_has(8);
  @$pb.TagNumber(9)
  void clearSensitivity() => $_clearField(9);
}

class MemoryTierState extends $pb.GeneratedMessage {
  factory MemoryTierState({
    $3.MemoryTier? tier,
    $core.bool? enabled,
    $core.int? noteCount,
    $core.int? pendingCandidateCount,
    $1.Timestamp? updatedAt,
    MemoryUnavailableReason? unavailableReason,
    $core.String? parseError,
  }) {
    final result = MemoryTierState._();
    if (tier != null) result.tier = tier;
    if (enabled != null) result.enabled = enabled;
    if (noteCount != null) result.noteCount = noteCount;
    if (pendingCandidateCount != null)
      result.pendingCandidateCount = pendingCandidateCount;
    if (updatedAt != null) result.updatedAt = updatedAt;
    if (unavailableReason != null) result.unavailableReason = unavailableReason;
    if (parseError != null) result.parseError = parseError;
    return result;
  }

  MemoryTierState._();

  factory MemoryTierState.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryTierState()..mergeFromBuffer(data, registry);
  factory MemoryTierState.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryTierState()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MemoryTierState',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: MemoryTierState.$_createMessage)
    ..aE<$3.MemoryTier>(1, _omitFieldNames ? '' : 'tier',
        enumValues: $3.MemoryTier.values)
    ..aOB(2, _omitFieldNames ? '' : 'enabled')
    ..aI(3, _omitFieldNames ? '' : 'noteCount')
    ..aI(4, _omitFieldNames ? '' : 'pendingCandidateCount')
    ..aOM<$1.Timestamp>(5, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aE<MemoryUnavailableReason>(6, _omitFieldNames ? '' : 'unavailableReason',
        enumValues: MemoryUnavailableReason.values)
    ..aOS(7, _omitFieldNames ? '' : 'parseError')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryTierState clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryTierState copyWith(void Function(MemoryTierState) updates) =>
      super.copyWith((message) => updates(message as MemoryTierState))
          as MemoryTierState;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use MemoryTierState() / MemoryTierState.new instead')
  static MemoryTierState create() => MemoryTierState._();
  static $pb.GeneratedMessage $_createMessage() => MemoryTierState._();
  @$core.override
  MemoryTierState createEmptyInstance() => MemoryTierState._();
  @$core.pragma('dart2js:noInline')
  static MemoryTierState getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<MemoryTierState>(
          MemoryTierState.$_createMessage);
  static MemoryTierState? _defaultInstance;

  @$pb.TagNumber(1)
  $3.MemoryTier get tier => $_getN(0);
  @$pb.TagNumber(1)
  set tier($3.MemoryTier value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasTier() => $_has(0);
  @$pb.TagNumber(1)
  void clearTier() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get enabled => $_getBF(1);
  @$pb.TagNumber(2)
  set enabled($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEnabled() => $_has(1);
  @$pb.TagNumber(2)
  void clearEnabled() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get noteCount => $_getIZ(2);
  @$pb.TagNumber(3)
  set noteCount($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasNoteCount() => $_has(2);
  @$pb.TagNumber(3)
  void clearNoteCount() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.int get pendingCandidateCount => $_getIZ(3);
  @$pb.TagNumber(4)
  set pendingCandidateCount($core.int value) => $_setSignedInt32(3, value);
  @$pb.TagNumber(4)
  $core.bool hasPendingCandidateCount() => $_has(3);
  @$pb.TagNumber(4)
  void clearPendingCandidateCount() => $_clearField(4);

  @$pb.TagNumber(5)
  $1.Timestamp get updatedAt => $_getN(4);
  @$pb.TagNumber(5)
  set updatedAt($1.Timestamp value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasUpdatedAt() => $_has(4);
  @$pb.TagNumber(5)
  void clearUpdatedAt() => $_clearField(5);
  @$pb.TagNumber(5)
  $1.Timestamp ensureUpdatedAt() => $_ensure(4);

  @$pb.TagNumber(6)
  MemoryUnavailableReason get unavailableReason => $_getN(5);
  @$pb.TagNumber(6)
  set unavailableReason(MemoryUnavailableReason value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasUnavailableReason() => $_has(5);
  @$pb.TagNumber(6)
  void clearUnavailableReason() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get parseError => $_getSZ(6);
  @$pb.TagNumber(7)
  set parseError($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasParseError() => $_has(6);
  @$pb.TagNumber(7)
  void clearParseError() => $_clearField(7);
}

class MemoryTierToggles extends $pb.GeneratedMessage {
  factory MemoryTierToggles({
    $core.bool? personaEnabled,
    $core.bool? profileEnabled,
    $core.bool? beliefEnabled,
    $3.MemorySensitivity? personaSensitivity,
    $3.MemorySensitivity? profileSensitivity,
  }) {
    final result = MemoryTierToggles._();
    if (personaEnabled != null) result.personaEnabled = personaEnabled;
    if (profileEnabled != null) result.profileEnabled = profileEnabled;
    if (beliefEnabled != null) result.beliefEnabled = beliefEnabled;
    if (personaSensitivity != null)
      result.personaSensitivity = personaSensitivity;
    if (profileSensitivity != null)
      result.profileSensitivity = profileSensitivity;
    return result;
  }

  MemoryTierToggles._();

  factory MemoryTierToggles.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryTierToggles()..mergeFromBuffer(data, registry);
  factory MemoryTierToggles.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryTierToggles()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MemoryTierToggles',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: MemoryTierToggles.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'personaEnabled')
    ..aOB(2, _omitFieldNames ? '' : 'profileEnabled')
    ..aOB(3, _omitFieldNames ? '' : 'beliefEnabled')
    ..aE<$3.MemorySensitivity>(4, _omitFieldNames ? '' : 'personaSensitivity',
        enumValues: $3.MemorySensitivity.values)
    ..aE<$3.MemorySensitivity>(5, _omitFieldNames ? '' : 'profileSensitivity',
        enumValues: $3.MemorySensitivity.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryTierToggles clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryTierToggles copyWith(void Function(MemoryTierToggles) updates) =>
      super.copyWith((message) => updates(message as MemoryTierToggles))
          as MemoryTierToggles;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use MemoryTierToggles() / MemoryTierToggles.new instead')
  static MemoryTierToggles create() => MemoryTierToggles._();
  static $pb.GeneratedMessage $_createMessage() => MemoryTierToggles._();
  @$core.override
  MemoryTierToggles createEmptyInstance() => MemoryTierToggles._();
  @$core.pragma('dart2js:noInline')
  static MemoryTierToggles getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<MemoryTierToggles>(
          MemoryTierToggles.$_createMessage);
  static MemoryTierToggles? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get personaEnabled => $_getBF(0);
  @$pb.TagNumber(1)
  set personaEnabled($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPersonaEnabled() => $_has(0);
  @$pb.TagNumber(1)
  void clearPersonaEnabled() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get profileEnabled => $_getBF(1);
  @$pb.TagNumber(2)
  set profileEnabled($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasProfileEnabled() => $_has(1);
  @$pb.TagNumber(2)
  void clearProfileEnabled() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get beliefEnabled => $_getBF(2);
  @$pb.TagNumber(3)
  set beliefEnabled($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasBeliefEnabled() => $_has(2);
  @$pb.TagNumber(3)
  void clearBeliefEnabled() => $_clearField(3);

  @$pb.TagNumber(4)
  $3.MemorySensitivity get personaSensitivity => $_getN(3);
  @$pb.TagNumber(4)
  set personaSensitivity($3.MemorySensitivity value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasPersonaSensitivity() => $_has(3);
  @$pb.TagNumber(4)
  void clearPersonaSensitivity() => $_clearField(4);

  @$pb.TagNumber(5)
  $3.MemorySensitivity get profileSensitivity => $_getN(4);
  @$pb.TagNumber(5)
  set profileSensitivity($3.MemorySensitivity value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasProfileSensitivity() => $_has(4);
  @$pb.TagNumber(5)
  void clearProfileSensitivity() => $_clearField(5);
}

class MemorySettings extends $pb.GeneratedMessage {
  factory MemorySettings({
    $core.bool? enabled,
    $core.String? vaultRoot,
    $core.bool? vaultWritable,
    MemoryUnavailableReason? unavailableReason,
    $core.String? parseError,
    MemoryTierToggles? tierToggles,
    $core.bool? autoExtractEnabled,
  }) {
    final result = MemorySettings._();
    if (enabled != null) result.enabled = enabled;
    if (vaultRoot != null) result.vaultRoot = vaultRoot;
    if (vaultWritable != null) result.vaultWritable = vaultWritable;
    if (unavailableReason != null) result.unavailableReason = unavailableReason;
    if (parseError != null) result.parseError = parseError;
    if (tierToggles != null) result.tierToggles = tierToggles;
    if (autoExtractEnabled != null)
      result.autoExtractEnabled = autoExtractEnabled;
    return result;
  }

  MemorySettings._();

  factory MemorySettings.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemorySettings()..mergeFromBuffer(data, registry);
  factory MemorySettings.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemorySettings()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MemorySettings',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: MemorySettings.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'enabled')
    ..aOS(2, _omitFieldNames ? '' : 'vaultRoot')
    ..aOB(3, _omitFieldNames ? '' : 'vaultWritable')
    ..aE<MemoryUnavailableReason>(4, _omitFieldNames ? '' : 'unavailableReason',
        enumValues: MemoryUnavailableReason.values)
    ..aOS(5, _omitFieldNames ? '' : 'parseError')
    ..aOM<MemoryTierToggles>(6, _omitFieldNames ? '' : 'tierToggles',
        subBuilder: MemoryTierToggles.$_createMessage)
    ..aOB(7, _omitFieldNames ? '' : 'autoExtractEnabled')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemorySettings clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemorySettings copyWith(void Function(MemorySettings) updates) =>
      super.copyWith((message) => updates(message as MemorySettings))
          as MemorySettings;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use MemorySettings() / MemorySettings.new instead')
  static MemorySettings create() => MemorySettings._();
  static $pb.GeneratedMessage $_createMessage() => MemorySettings._();
  @$core.override
  MemorySettings createEmptyInstance() => MemorySettings._();
  @$core.pragma('dart2js:noInline')
  static MemorySettings getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<MemorySettings>(
          MemorySettings.$_createMessage);
  static MemorySettings? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get enabled => $_getBF(0);
  @$pb.TagNumber(1)
  set enabled($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasEnabled() => $_has(0);
  @$pb.TagNumber(1)
  void clearEnabled() => $_clearField(1);

  /// Absolute path so the user can open the vault in their own editor.
  @$pb.TagNumber(2)
  $core.String get vaultRoot => $_getSZ(1);
  @$pb.TagNumber(2)
  set vaultRoot($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasVaultRoot() => $_has(1);
  @$pb.TagNumber(2)
  void clearVaultRoot() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get vaultWritable => $_getBF(2);
  @$pb.TagNumber(3)
  set vaultWritable($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasVaultWritable() => $_has(2);
  @$pb.TagNumber(3)
  void clearVaultWritable() => $_clearField(3);

  @$pb.TagNumber(4)
  MemoryUnavailableReason get unavailableReason => $_getN(3);
  @$pb.TagNumber(4)
  set unavailableReason(MemoryUnavailableReason value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasUnavailableReason() => $_has(3);
  @$pb.TagNumber(4)
  void clearUnavailableReason() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get parseError => $_getSZ(4);
  @$pb.TagNumber(5)
  set parseError($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasParseError() => $_has(4);
  @$pb.TagNumber(5)
  void clearParseError() => $_clearField(5);

  @$pb.TagNumber(6)
  MemoryTierToggles get tierToggles => $_getN(5);
  @$pb.TagNumber(6)
  set tierToggles(MemoryTierToggles value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasTierToggles() => $_has(5);
  @$pb.TagNumber(6)
  void clearTierToggles() => $_clearField(6);
  @$pb.TagNumber(6)
  MemoryTierToggles ensureTierToggles() => $_ensure(5);

  /// Opt-in strictly local post-run candidate extraction from user-authored
  /// chat messages (MEM-009). Off by default.
  @$pb.TagNumber(7)
  $core.bool get autoExtractEnabled => $_getBF(6);
  @$pb.TagNumber(7)
  set autoExtractEnabled($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasAutoExtractEnabled() => $_has(6);
  @$pb.TagNumber(7)
  void clearAutoExtractEnabled() => $_clearField(7);
}

class ListMemoryStateRequest extends $pb.GeneratedMessage {
  factory ListMemoryStateRequest() => ListMemoryStateRequest._();

  ListMemoryStateRequest._();

  factory ListMemoryStateRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryStateRequest()..mergeFromBuffer(data, registry);
  factory ListMemoryStateRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryStateRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListMemoryStateRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListMemoryStateRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryStateRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryStateRequest copyWith(
          void Function(ListMemoryStateRequest) updates) =>
      super.copyWith((message) => updates(message as ListMemoryStateRequest))
          as ListMemoryStateRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListMemoryStateRequest() / ListMemoryStateRequest.new instead')
  static ListMemoryStateRequest create() => ListMemoryStateRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListMemoryStateRequest._();
  @$core.override
  ListMemoryStateRequest createEmptyInstance() => ListMemoryStateRequest._();
  @$core.pragma('dart2js:noInline')
  static ListMemoryStateRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListMemoryStateRequest>(
          ListMemoryStateRequest.$_createMessage);
  static ListMemoryStateRequest? _defaultInstance;
}

class ListMemoryStateResponse extends $pb.GeneratedMessage {
  factory ListMemoryStateResponse({
    MemorySettings? settings,
    $core.Iterable<MemoryTierState>? tiers,
    $core.Iterable<MemoryNote>? notes,
    $core.Iterable<MemoryCandidate>? candidates,
    MemoryProfile? profile,
    MemoryPersona? persona,
  }) {
    final result = ListMemoryStateResponse._();
    if (settings != null) result.settings = settings;
    if (tiers != null) result.tiers.addAll(tiers);
    if (notes != null) result.notes.addAll(notes);
    if (candidates != null) result.candidates.addAll(candidates);
    if (profile != null) result.profile = profile;
    if (persona != null) result.persona = persona;
    return result;
  }

  ListMemoryStateResponse._();

  factory ListMemoryStateResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryStateResponse()..mergeFromBuffer(data, registry);
  factory ListMemoryStateResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryStateResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListMemoryStateResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListMemoryStateResponse.$_createMessage)
    ..aOM<MemorySettings>(1, _omitFieldNames ? '' : 'settings',
        subBuilder: MemorySettings.$_createMessage)
    ..pPM<MemoryTierState>(2, _omitFieldNames ? '' : 'tiers',
        subBuilder: MemoryTierState.$_createMessage)
    ..pPM<MemoryNote>(3, _omitFieldNames ? '' : 'notes',
        subBuilder: MemoryNote.$_createMessage)
    ..pPM<MemoryCandidate>(4, _omitFieldNames ? '' : 'candidates',
        subBuilder: MemoryCandidate.$_createMessage)
    ..aOM<MemoryProfile>(5, _omitFieldNames ? '' : 'profile',
        subBuilder: MemoryProfile.$_createMessage)
    ..aOM<MemoryPersona>(6, _omitFieldNames ? '' : 'persona',
        subBuilder: MemoryPersona.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryStateResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryStateResponse copyWith(
          void Function(ListMemoryStateResponse) updates) =>
      super.copyWith((message) => updates(message as ListMemoryStateResponse))
          as ListMemoryStateResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListMemoryStateResponse() / ListMemoryStateResponse.new instead')
  static ListMemoryStateResponse create() => ListMemoryStateResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListMemoryStateResponse._();
  @$core.override
  ListMemoryStateResponse createEmptyInstance() => ListMemoryStateResponse._();
  @$core.pragma('dart2js:noInline')
  static ListMemoryStateResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListMemoryStateResponse>(
          ListMemoryStateResponse.$_createMessage);
  static ListMemoryStateResponse? _defaultInstance;

  @$pb.TagNumber(1)
  MemorySettings get settings => $_getN(0);
  @$pb.TagNumber(1)
  set settings(MemorySettings value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSettings() => $_has(0);
  @$pb.TagNumber(1)
  void clearSettings() => $_clearField(1);
  @$pb.TagNumber(1)
  MemorySettings ensureSettings() => $_ensure(0);

  @$pb.TagNumber(2)
  $pb.PbList<MemoryTierState> get tiers => $_getList(1);

  @$pb.TagNumber(3)
  $pb.PbList<MemoryNote> get notes => $_getList(2);

  @$pb.TagNumber(4)
  $pb.PbList<MemoryCandidate> get candidates => $_getList(3);

  @$pb.TagNumber(5)
  MemoryProfile get profile => $_getN(4);
  @$pb.TagNumber(5)
  set profile(MemoryProfile value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasProfile() => $_has(4);
  @$pb.TagNumber(5)
  void clearProfile() => $_clearField(5);
  @$pb.TagNumber(5)
  MemoryProfile ensureProfile() => $_ensure(4);

  @$pb.TagNumber(6)
  MemoryPersona get persona => $_getN(5);
  @$pb.TagNumber(6)
  set persona(MemoryPersona value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasPersona() => $_has(5);
  @$pb.TagNumber(6)
  void clearPersona() => $_clearField(6);
  @$pb.TagNumber(6)
  MemoryPersona ensurePersona() => $_ensure(5);
}

class GetMemorySettingsRequest extends $pb.GeneratedMessage {
  factory GetMemorySettingsRequest() => GetMemorySettingsRequest._();

  GetMemorySettingsRequest._();

  factory GetMemorySettingsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetMemorySettingsRequest()..mergeFromBuffer(data, registry);
  factory GetMemorySettingsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetMemorySettingsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetMemorySettingsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetMemorySettingsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetMemorySettingsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetMemorySettingsRequest copyWith(
          void Function(GetMemorySettingsRequest) updates) =>
      super.copyWith((message) => updates(message as GetMemorySettingsRequest))
          as GetMemorySettingsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetMemorySettingsRequest() / GetMemorySettingsRequest.new instead')
  static GetMemorySettingsRequest create() => GetMemorySettingsRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetMemorySettingsRequest._();
  @$core.override
  GetMemorySettingsRequest createEmptyInstance() =>
      GetMemorySettingsRequest._();
  @$core.pragma('dart2js:noInline')
  static GetMemorySettingsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetMemorySettingsRequest>(
          GetMemorySettingsRequest.$_createMessage);
  static GetMemorySettingsRequest? _defaultInstance;
}

class SetMemoryEnabledRequest extends $pb.GeneratedMessage {
  factory SetMemoryEnabledRequest({
    $core.bool? enabled,
    $3.MemoryTier? tier,
  }) {
    final result = SetMemoryEnabledRequest._();
    if (enabled != null) result.enabled = enabled;
    if (tier != null) result.tier = tier;
    return result;
  }

  SetMemoryEnabledRequest._();

  factory SetMemoryEnabledRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetMemoryEnabledRequest()..mergeFromBuffer(data, registry);
  factory SetMemoryEnabledRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetMemoryEnabledRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetMemoryEnabledRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetMemoryEnabledRequest.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'enabled')
    ..aE<$3.MemoryTier>(2, _omitFieldNames ? '' : 'tier',
        enumValues: $3.MemoryTier.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetMemoryEnabledRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetMemoryEnabledRequest copyWith(
          void Function(SetMemoryEnabledRequest) updates) =>
      super.copyWith((message) => updates(message as SetMemoryEnabledRequest))
          as SetMemoryEnabledRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetMemoryEnabledRequest() / SetMemoryEnabledRequest.new instead')
  static SetMemoryEnabledRequest create() => SetMemoryEnabledRequest._();
  static $pb.GeneratedMessage $_createMessage() => SetMemoryEnabledRequest._();
  @$core.override
  SetMemoryEnabledRequest createEmptyInstance() => SetMemoryEnabledRequest._();
  @$core.pragma('dart2js:noInline')
  static SetMemoryEnabledRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetMemoryEnabledRequest>(
          SetMemoryEnabledRequest.$_createMessage);
  static SetMemoryEnabledRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get enabled => $_getBF(0);
  @$pb.TagNumber(1)
  set enabled($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasEnabled() => $_has(0);
  @$pb.TagNumber(1)
  void clearEnabled() => $_clearField(1);

  /// Unset (MEMORY_TIER_UNSPECIFIED) toggles memory as a whole.
  @$pb.TagNumber(2)
  $3.MemoryTier get tier => $_getN(1);
  @$pb.TagNumber(2)
  set tier($3.MemoryTier value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasTier() => $_has(1);
  @$pb.TagNumber(2)
  void clearTier() => $_clearField(2);
}

class ListMemoryCandidatesRequest extends $pb.GeneratedMessage {
  factory ListMemoryCandidatesRequest({
    MemoryCandidateState? state,
    MemoryCandidateKind? kind,
  }) {
    final result = ListMemoryCandidatesRequest._();
    if (state != null) result.state = state;
    if (kind != null) result.kind = kind;
    return result;
  }

  ListMemoryCandidatesRequest._();

  factory ListMemoryCandidatesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryCandidatesRequest()..mergeFromBuffer(data, registry);
  factory ListMemoryCandidatesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryCandidatesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListMemoryCandidatesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListMemoryCandidatesRequest.$_createMessage)
    ..aE<MemoryCandidateState>(1, _omitFieldNames ? '' : 'state',
        enumValues: MemoryCandidateState.values)
    ..aE<MemoryCandidateKind>(2, _omitFieldNames ? '' : 'kind',
        enumValues: MemoryCandidateKind.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryCandidatesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryCandidatesRequest copyWith(
          void Function(ListMemoryCandidatesRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListMemoryCandidatesRequest))
          as ListMemoryCandidatesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListMemoryCandidatesRequest() / ListMemoryCandidatesRequest.new instead')
  static ListMemoryCandidatesRequest create() =>
      ListMemoryCandidatesRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListMemoryCandidatesRequest._();
  @$core.override
  ListMemoryCandidatesRequest createEmptyInstance() =>
      ListMemoryCandidatesRequest._();
  @$core.pragma('dart2js:noInline')
  static ListMemoryCandidatesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListMemoryCandidatesRequest>(
          ListMemoryCandidatesRequest.$_createMessage);
  static ListMemoryCandidatesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  MemoryCandidateState get state => $_getN(0);
  @$pb.TagNumber(1)
  set state(MemoryCandidateState value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasState() => $_has(0);
  @$pb.TagNumber(1)
  void clearState() => $_clearField(1);

  @$pb.TagNumber(2)
  MemoryCandidateKind get kind => $_getN(1);
  @$pb.TagNumber(2)
  set kind(MemoryCandidateKind value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasKind() => $_has(1);
  @$pb.TagNumber(2)
  void clearKind() => $_clearField(2);
}

class ListMemoryCandidatesResponse extends $pb.GeneratedMessage {
  factory ListMemoryCandidatesResponse({
    $core.Iterable<MemoryCandidate>? candidates,
    MemoryUnavailableReason? unavailableReason,
  }) {
    final result = ListMemoryCandidatesResponse._();
    if (candidates != null) result.candidates.addAll(candidates);
    if (unavailableReason != null) result.unavailableReason = unavailableReason;
    return result;
  }

  ListMemoryCandidatesResponse._();

  factory ListMemoryCandidatesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryCandidatesResponse()..mergeFromBuffer(data, registry);
  factory ListMemoryCandidatesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryCandidatesResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListMemoryCandidatesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListMemoryCandidatesResponse.$_createMessage)
    ..pPM<MemoryCandidate>(1, _omitFieldNames ? '' : 'candidates',
        subBuilder: MemoryCandidate.$_createMessage)
    ..aE<MemoryUnavailableReason>(2, _omitFieldNames ? '' : 'unavailableReason',
        enumValues: MemoryUnavailableReason.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryCandidatesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryCandidatesResponse copyWith(
          void Function(ListMemoryCandidatesResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListMemoryCandidatesResponse))
          as ListMemoryCandidatesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListMemoryCandidatesResponse() / ListMemoryCandidatesResponse.new instead')
  static ListMemoryCandidatesResponse create() =>
      ListMemoryCandidatesResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListMemoryCandidatesResponse._();
  @$core.override
  ListMemoryCandidatesResponse createEmptyInstance() =>
      ListMemoryCandidatesResponse._();
  @$core.pragma('dart2js:noInline')
  static ListMemoryCandidatesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListMemoryCandidatesResponse>(
          ListMemoryCandidatesResponse.$_createMessage);
  static ListMemoryCandidatesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<MemoryCandidate> get candidates => $_getList(0);

  @$pb.TagNumber(2)
  MemoryUnavailableReason get unavailableReason => $_getN(1);
  @$pb.TagNumber(2)
  set unavailableReason(MemoryUnavailableReason value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasUnavailableReason() => $_has(1);
  @$pb.TagNumber(2)
  void clearUnavailableReason() => $_clearField(2);
}

class GetMemoryCandidateRequest extends $pb.GeneratedMessage {
  factory GetMemoryCandidateRequest({
    $core.String? candidateId,
  }) {
    final result = GetMemoryCandidateRequest._();
    if (candidateId != null) result.candidateId = candidateId;
    return result;
  }

  GetMemoryCandidateRequest._();

  factory GetMemoryCandidateRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetMemoryCandidateRequest()..mergeFromBuffer(data, registry);
  factory GetMemoryCandidateRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetMemoryCandidateRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetMemoryCandidateRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetMemoryCandidateRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'candidateId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetMemoryCandidateRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetMemoryCandidateRequest copyWith(
          void Function(GetMemoryCandidateRequest) updates) =>
      super.copyWith((message) => updates(message as GetMemoryCandidateRequest))
          as GetMemoryCandidateRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetMemoryCandidateRequest() / GetMemoryCandidateRequest.new instead')
  static GetMemoryCandidateRequest create() => GetMemoryCandidateRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetMemoryCandidateRequest._();
  @$core.override
  GetMemoryCandidateRequest createEmptyInstance() =>
      GetMemoryCandidateRequest._();
  @$core.pragma('dart2js:noInline')
  static GetMemoryCandidateRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetMemoryCandidateRequest>(
          GetMemoryCandidateRequest.$_createMessage);
  static GetMemoryCandidateRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get candidateId => $_getSZ(0);
  @$pb.TagNumber(1)
  set candidateId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCandidateId() => $_has(0);
  @$pb.TagNumber(1)
  void clearCandidateId() => $_clearField(1);
}

class PromoteMemoryCandidateRequest extends $pb.GeneratedMessage {
  factory PromoteMemoryCandidateRequest({
    $core.String? candidateId,
    @$core.Deprecated('This field is deprecated.')
    $core.String? expectedContentHash,
    $core.String? editedContent,
    $3.MemoryTier? targetTier,
    $core.String? expectedCandidateHash,
  }) {
    final result = PromoteMemoryCandidateRequest._();
    if (candidateId != null) result.candidateId = candidateId;
    if (expectedContentHash != null)
      result.expectedContentHash = expectedContentHash;
    if (editedContent != null) result.editedContent = editedContent;
    if (targetTier != null) result.targetTier = targetTier;
    if (expectedCandidateHash != null)
      result.expectedCandidateHash = expectedCandidateHash;
    return result;
  }

  PromoteMemoryCandidateRequest._();

  factory PromoteMemoryCandidateRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PromoteMemoryCandidateRequest()..mergeFromBuffer(data, registry);
  factory PromoteMemoryCandidateRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PromoteMemoryCandidateRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PromoteMemoryCandidateRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: PromoteMemoryCandidateRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'candidateId')
    ..aOS(2, _omitFieldNames ? '' : 'expectedContentHash')
    ..aOS(3, _omitFieldNames ? '' : 'editedContent')
    ..aE<$3.MemoryTier>(4, _omitFieldNames ? '' : 'targetTier',
        enumValues: $3.MemoryTier.values)
    ..aOS(5, _omitFieldNames ? '' : 'expectedCandidateHash')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PromoteMemoryCandidateRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PromoteMemoryCandidateRequest copyWith(
          void Function(PromoteMemoryCandidateRequest) updates) =>
      super.copyWith(
              (message) => updates(message as PromoteMemoryCandidateRequest))
          as PromoteMemoryCandidateRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PromoteMemoryCandidateRequest() / PromoteMemoryCandidateRequest.new instead')
  static PromoteMemoryCandidateRequest create() =>
      PromoteMemoryCandidateRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      PromoteMemoryCandidateRequest._();
  @$core.override
  PromoteMemoryCandidateRequest createEmptyInstance() =>
      PromoteMemoryCandidateRequest._();
  @$core.pragma('dart2js:noInline')
  static PromoteMemoryCandidateRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PromoteMemoryCandidateRequest>(
          PromoteMemoryCandidateRequest.$_createMessage);
  static PromoteMemoryCandidateRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get candidateId => $_getSZ(0);
  @$pb.TagNumber(1)
  set candidateId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCandidateId() => $_has(0);
  @$pb.TagNumber(1)
  void clearCandidateId() => $_clearField(1);

  /// Deprecated: the older spelling of expected_candidate_hash, and checked
  /// against exactly the same thing. It once named the database row's copy of
  /// the proposal, which made every proposal the user edited in their vault
  /// permanently undecidable — the listing can only ever serve the file's hash,
  /// and the row's was the only one that would be accepted. It is still honoured
  /// when expected_candidate_hash is empty, so a client built before the split
  /// is not left with no compare-and-set at all. New clients send
  /// expected_candidate_hash.
  @$core.Deprecated('This field is deprecated.')
  @$pb.TagNumber(2)
  $core.String get expectedContentHash => $_getSZ(1);
  @$core.Deprecated('This field is deprecated.')
  @$pb.TagNumber(2)
  set expectedContentHash($core.String value) => $_setString(1, value);
  @$core.Deprecated('This field is deprecated.')
  @$pb.TagNumber(2)
  $core.bool hasExpectedContentHash() => $_has(1);
  @$core.Deprecated('This field is deprecated.')
  @$pb.TagNumber(2)
  void clearExpectedContentHash() => $_clearField(2);

  /// Optional user edit accepted in place of the proposed content.
  @$pb.TagNumber(3)
  $core.String get editedContent => $_getSZ(2);
  @$pb.TagNumber(3)
  set editedContent($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasEditedContent() => $_has(2);
  @$pb.TagNumber(3)
  void clearEditedContent() => $_clearField(3);

  @$pb.TagNumber(4)
  $3.MemoryTier get targetTier => $_getN(3);
  @$pb.TagNumber(4)
  set targetTier($3.MemoryTier value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasTargetTier() => $_has(3);
  @$pb.TagNumber(4)
  void clearTargetTier() => $_clearField(4);

  /// Compare-and-set against the candidate file's own bytes as they read now,
  /// re-read at decision time inside the same serialisation as the mutation.
  ///
  /// This is the only candidate compare-and-set there is. It names the file
  /// rather than the row because the file is what every listing serves and what
  /// the user was shown — the vault is a vault so they can open a proposal and
  /// rewrite it — so a proposal edited between the listing and the decision is
  /// refused instead of promoted as text they never read. Empty means the caller
  /// is making no claim about the file.
  ///
  /// Which decision applies is read from the same bytes: a proposal the file now
  /// declares a profile_edit is not promoted into beliefs/, whatever the row
  /// remembers Turing having proposed.
  @$pb.TagNumber(5)
  $core.String get expectedCandidateHash => $_getSZ(4);
  @$pb.TagNumber(5)
  set expectedCandidateHash($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasExpectedCandidateHash() => $_has(4);
  @$pb.TagNumber(5)
  void clearExpectedCandidateHash() => $_clearField(5);
}

class PromoteMemoryCandidateResponse extends $pb.GeneratedMessage {
  factory PromoteMemoryCandidateResponse({
    MemoryCandidate? candidate,
    MemoryNote? note,
  }) {
    final result = PromoteMemoryCandidateResponse._();
    if (candidate != null) result.candidate = candidate;
    if (note != null) result.note = note;
    return result;
  }

  PromoteMemoryCandidateResponse._();

  factory PromoteMemoryCandidateResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PromoteMemoryCandidateResponse()..mergeFromBuffer(data, registry);
  factory PromoteMemoryCandidateResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PromoteMemoryCandidateResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PromoteMemoryCandidateResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: PromoteMemoryCandidateResponse.$_createMessage)
    ..aOM<MemoryCandidate>(1, _omitFieldNames ? '' : 'candidate',
        subBuilder: MemoryCandidate.$_createMessage)
    ..aOM<MemoryNote>(2, _omitFieldNames ? '' : 'note',
        subBuilder: MemoryNote.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PromoteMemoryCandidateResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PromoteMemoryCandidateResponse copyWith(
          void Function(PromoteMemoryCandidateResponse) updates) =>
      super.copyWith(
              (message) => updates(message as PromoteMemoryCandidateResponse))
          as PromoteMemoryCandidateResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PromoteMemoryCandidateResponse() / PromoteMemoryCandidateResponse.new instead')
  static PromoteMemoryCandidateResponse create() =>
      PromoteMemoryCandidateResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      PromoteMemoryCandidateResponse._();
  @$core.override
  PromoteMemoryCandidateResponse createEmptyInstance() =>
      PromoteMemoryCandidateResponse._();
  @$core.pragma('dart2js:noInline')
  static PromoteMemoryCandidateResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PromoteMemoryCandidateResponse>(
          PromoteMemoryCandidateResponse.$_createMessage);
  static PromoteMemoryCandidateResponse? _defaultInstance;

  @$pb.TagNumber(1)
  MemoryCandidate get candidate => $_getN(0);
  @$pb.TagNumber(1)
  set candidate(MemoryCandidate value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasCandidate() => $_has(0);
  @$pb.TagNumber(1)
  void clearCandidate() => $_clearField(1);
  @$pb.TagNumber(1)
  MemoryCandidate ensureCandidate() => $_ensure(0);

  @$pb.TagNumber(2)
  MemoryNote get note => $_getN(1);
  @$pb.TagNumber(2)
  set note(MemoryNote value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasNote() => $_has(1);
  @$pb.TagNumber(2)
  void clearNote() => $_clearField(2);
  @$pb.TagNumber(2)
  MemoryNote ensureNote() => $_ensure(1);
}

class RejectMemoryCandidateRequest extends $pb.GeneratedMessage {
  factory RejectMemoryCandidateRequest({
    $core.String? candidateId,
    @$core.Deprecated('This field is deprecated.')
    $core.String? expectedContentHash,
    $core.String? reason,
    $core.String? expectedCandidateHash,
  }) {
    final result = RejectMemoryCandidateRequest._();
    if (candidateId != null) result.candidateId = candidateId;
    if (expectedContentHash != null)
      result.expectedContentHash = expectedContentHash;
    if (reason != null) result.reason = reason;
    if (expectedCandidateHash != null)
      result.expectedCandidateHash = expectedCandidateHash;
    return result;
  }

  RejectMemoryCandidateRequest._();

  factory RejectMemoryCandidateRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RejectMemoryCandidateRequest()..mergeFromBuffer(data, registry);
  factory RejectMemoryCandidateRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RejectMemoryCandidateRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RejectMemoryCandidateRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RejectMemoryCandidateRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'candidateId')
    ..aOS(2, _omitFieldNames ? '' : 'expectedContentHash')
    ..aOS(3, _omitFieldNames ? '' : 'reason')
    ..aOS(4, _omitFieldNames ? '' : 'expectedCandidateHash')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RejectMemoryCandidateRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RejectMemoryCandidateRequest copyWith(
          void Function(RejectMemoryCandidateRequest) updates) =>
      super.copyWith(
              (message) => updates(message as RejectMemoryCandidateRequest))
          as RejectMemoryCandidateRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RejectMemoryCandidateRequest() / RejectMemoryCandidateRequest.new instead')
  static RejectMemoryCandidateRequest create() =>
      RejectMemoryCandidateRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RejectMemoryCandidateRequest._();
  @$core.override
  RejectMemoryCandidateRequest createEmptyInstance() =>
      RejectMemoryCandidateRequest._();
  @$core.pragma('dart2js:noInline')
  static RejectMemoryCandidateRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RejectMemoryCandidateRequest>(
          RejectMemoryCandidateRequest.$_createMessage);
  static RejectMemoryCandidateRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get candidateId => $_getSZ(0);
  @$pb.TagNumber(1)
  set candidateId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasCandidateId() => $_has(0);
  @$pb.TagNumber(1)
  void clearCandidateId() => $_clearField(1);

  /// Deprecated: the older spelling of expected_candidate_hash, honoured only
  /// when that field is empty. See
  /// PromoteMemoryCandidateRequest.expected_content_hash.
  @$core.Deprecated('This field is deprecated.')
  @$pb.TagNumber(2)
  $core.String get expectedContentHash => $_getSZ(1);
  @$core.Deprecated('This field is deprecated.')
  @$pb.TagNumber(2)
  set expectedContentHash($core.String value) => $_setString(1, value);
  @$core.Deprecated('This field is deprecated.')
  @$pb.TagNumber(2)
  $core.bool hasExpectedContentHash() => $_has(1);
  @$core.Deprecated('This field is deprecated.')
  @$pb.TagNumber(2)
  void clearExpectedContentHash() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get reason => $_getSZ(2);
  @$pb.TagNumber(3)
  set reason($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasReason() => $_has(2);
  @$pb.TagNumber(3)
  void clearReason() => $_clearField(3);

  /// Compare-and-set against the candidate file's own bytes. See
  /// PromoteMemoryCandidateRequest.expected_candidate_hash: a rejection is a
  /// decision about a claim, and a claim the user did not read is not one they
  /// refused. A rejection asks nothing about the kind — it is the user saying no
  /// to whatever is there — so a proposal whose frontmatter no longer parses can
  /// still be thrown away.
  ///
  /// Optional, and deliberately so. A client that could not read the proposal
  /// has no hash to make a claim with, and sending one it invented — or the
  /// hash of the bytes it failed to parse — would be answering a question it
  /// cannot answer. Empty is that client saying it is making no claim about the
  /// file, which is the one case where a rejection may proceed over a file the
  /// server cannot read either. A non-empty hash against an unreadable file is
  /// still refused: the claim cannot be checked, so it cannot be honoured.
  @$pb.TagNumber(4)
  $core.String get expectedCandidateHash => $_getSZ(3);
  @$pb.TagNumber(4)
  set expectedCandidateHash($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasExpectedCandidateHash() => $_has(3);
  @$pb.TagNumber(4)
  void clearExpectedCandidateHash() => $_clearField(4);
}

class RejectMemoryCandidateResponse extends $pb.GeneratedMessage {
  factory RejectMemoryCandidateResponse({
    MemoryCandidate? candidate,
  }) {
    final result = RejectMemoryCandidateResponse._();
    if (candidate != null) result.candidate = candidate;
    return result;
  }

  RejectMemoryCandidateResponse._();

  factory RejectMemoryCandidateResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RejectMemoryCandidateResponse()..mergeFromBuffer(data, registry);
  factory RejectMemoryCandidateResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RejectMemoryCandidateResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RejectMemoryCandidateResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RejectMemoryCandidateResponse.$_createMessage)
    ..aOM<MemoryCandidate>(1, _omitFieldNames ? '' : 'candidate',
        subBuilder: MemoryCandidate.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RejectMemoryCandidateResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RejectMemoryCandidateResponse copyWith(
          void Function(RejectMemoryCandidateResponse) updates) =>
      super.copyWith(
              (message) => updates(message as RejectMemoryCandidateResponse))
          as RejectMemoryCandidateResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RejectMemoryCandidateResponse() / RejectMemoryCandidateResponse.new instead')
  static RejectMemoryCandidateResponse create() =>
      RejectMemoryCandidateResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      RejectMemoryCandidateResponse._();
  @$core.override
  RejectMemoryCandidateResponse createEmptyInstance() =>
      RejectMemoryCandidateResponse._();
  @$core.pragma('dart2js:noInline')
  static RejectMemoryCandidateResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RejectMemoryCandidateResponse>(
          RejectMemoryCandidateResponse.$_createMessage);
  static RejectMemoryCandidateResponse? _defaultInstance;

  @$pb.TagNumber(1)
  MemoryCandidate get candidate => $_getN(0);
  @$pb.TagNumber(1)
  set candidate(MemoryCandidate value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasCandidate() => $_has(0);
  @$pb.TagNumber(1)
  void clearCandidate() => $_clearField(1);
  @$pb.TagNumber(1)
  MemoryCandidate ensureCandidate() => $_ensure(0);
}

class GetMemoryProfileRequest extends $pb.GeneratedMessage {
  factory GetMemoryProfileRequest() => GetMemoryProfileRequest._();

  GetMemoryProfileRequest._();

  factory GetMemoryProfileRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetMemoryProfileRequest()..mergeFromBuffer(data, registry);
  factory GetMemoryProfileRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetMemoryProfileRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetMemoryProfileRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetMemoryProfileRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetMemoryProfileRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetMemoryProfileRequest copyWith(
          void Function(GetMemoryProfileRequest) updates) =>
      super.copyWith((message) => updates(message as GetMemoryProfileRequest))
          as GetMemoryProfileRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetMemoryProfileRequest() / GetMemoryProfileRequest.new instead')
  static GetMemoryProfileRequest create() => GetMemoryProfileRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetMemoryProfileRequest._();
  @$core.override
  GetMemoryProfileRequest createEmptyInstance() => GetMemoryProfileRequest._();
  @$core.pragma('dart2js:noInline')
  static GetMemoryProfileRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetMemoryProfileRequest>(
          GetMemoryProfileRequest.$_createMessage);
  static GetMemoryProfileRequest? _defaultInstance;
}

class ApplyMemoryProfileRequest extends $pb.GeneratedMessage {
  factory ApplyMemoryProfileRequest({
    $core.String? content,
    $core.String? expectedContentHash,
    $core.String? candidateId,
    $core.String? expectedCandidateHash,
  }) {
    final result = ApplyMemoryProfileRequest._();
    if (content != null) result.content = content;
    if (expectedContentHash != null)
      result.expectedContentHash = expectedContentHash;
    if (candidateId != null) result.candidateId = candidateId;
    if (expectedCandidateHash != null)
      result.expectedCandidateHash = expectedCandidateHash;
    return result;
  }

  ApplyMemoryProfileRequest._();

  factory ApplyMemoryProfileRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApplyMemoryProfileRequest()..mergeFromBuffer(data, registry);
  factory ApplyMemoryProfileRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApplyMemoryProfileRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ApplyMemoryProfileRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ApplyMemoryProfileRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'content')
    ..aOS(2, _omitFieldNames ? '' : 'expectedContentHash')
    ..aOS(3, _omitFieldNames ? '' : 'candidateId')
    ..aOS(4, _omitFieldNames ? '' : 'expectedCandidateHash')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApplyMemoryProfileRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApplyMemoryProfileRequest copyWith(
          void Function(ApplyMemoryProfileRequest) updates) =>
      super.copyWith((message) => updates(message as ApplyMemoryProfileRequest))
          as ApplyMemoryProfileRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ApplyMemoryProfileRequest() / ApplyMemoryProfileRequest.new instead')
  static ApplyMemoryProfileRequest create() => ApplyMemoryProfileRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ApplyMemoryProfileRequest._();
  @$core.override
  ApplyMemoryProfileRequest createEmptyInstance() =>
      ApplyMemoryProfileRequest._();
  @$core.pragma('dart2js:noInline')
  static ApplyMemoryProfileRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ApplyMemoryProfileRequest>(
          ApplyMemoryProfileRequest.$_createMessage);
  static ApplyMemoryProfileRequest? _defaultInstance;

  /// The whole resulting profile document, as the user reviewed it — never the
  /// proposal on its own. A client that sent the candidate's fragment here
  /// would be asking the server to replace the user's profile with a paragraph.
  @$pb.TagNumber(1)
  $core.String get content => $_getSZ(0);
  @$pb.TagNumber(1)
  set content($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasContent() => $_has(0);
  @$pb.TagNumber(1)
  void clearContent() => $_clearField(1);

  /// Compare-and-set against MemoryProfile.content_hash — the profile document
  /// this apply is replacing, and nothing else. This is the one request where
  /// expected_content_hash still names a document rather than a candidate.
  ///
  /// It must be the hash the resulting document was *composed against*, which is
  /// not always the most recent one read: a client holding a result the user has
  /// edited, over a profile that has since moved, has to send the older token and
  /// be refused, rather than pair those words with a document they never saw.
  /// Empty means the caller expects no profile to exist yet.
  @$pb.TagNumber(2)
  $core.String get expectedContentHash => $_getSZ(1);
  @$pb.TagNumber(2)
  set expectedContentHash($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasExpectedContentHash() => $_has(1);
  @$pb.TagNumber(2)
  void clearExpectedContentHash() => $_clearField(2);

  /// The pending profile_edit candidate this apply acts on. Turing writes
  /// profile.md only on the authority of a proposal the user is looking at, so
  /// there is no path here and no way to write the profile without one. Whether
  /// it is a profile_edit is read from the candidate file, not from the row.
  @$pb.TagNumber(3)
  $core.String get candidateId => $_getSZ(2);
  @$pb.TagNumber(3)
  set candidateId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasCandidateId() => $_has(2);
  @$pb.TagNumber(3)
  void clearCandidateId() => $_clearField(3);

  /// Compare-and-set against the candidate file's own bytes. See
  /// PromoteMemoryCandidateRequest.expected_candidate_hash: this binds the
  /// resulting document to the exact proposal it was composed from, so a
  /// proposal edited in the vault after the user read it cannot be applied as
  /// though they had accepted the new words.
  @$pb.TagNumber(4)
  $core.String get expectedCandidateHash => $_getSZ(3);
  @$pb.TagNumber(4)
  set expectedCandidateHash($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasExpectedCandidateHash() => $_has(3);
  @$pb.TagNumber(4)
  void clearExpectedCandidateHash() => $_clearField(4);
}

class ApplyMemoryProfileResponse extends $pb.GeneratedMessage {
  factory ApplyMemoryProfileResponse({
    MemoryProfile? profile,
    $core.bool? cleanupPending,
  }) {
    final result = ApplyMemoryProfileResponse._();
    if (profile != null) result.profile = profile;
    if (cleanupPending != null) result.cleanupPending = cleanupPending;
    return result;
  }

  ApplyMemoryProfileResponse._();

  factory ApplyMemoryProfileResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApplyMemoryProfileResponse()..mergeFromBuffer(data, registry);
  factory ApplyMemoryProfileResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ApplyMemoryProfileResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ApplyMemoryProfileResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ApplyMemoryProfileResponse.$_createMessage)
    ..aOM<MemoryProfile>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: MemoryProfile.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'cleanupPending')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApplyMemoryProfileResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ApplyMemoryProfileResponse copyWith(
          void Function(ApplyMemoryProfileResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ApplyMemoryProfileResponse))
          as ApplyMemoryProfileResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ApplyMemoryProfileResponse() / ApplyMemoryProfileResponse.new instead')
  static ApplyMemoryProfileResponse create() => ApplyMemoryProfileResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ApplyMemoryProfileResponse._();
  @$core.override
  ApplyMemoryProfileResponse createEmptyInstance() =>
      ApplyMemoryProfileResponse._();
  @$core.pragma('dart2js:noInline')
  static ApplyMemoryProfileResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ApplyMemoryProfileResponse>(
          ApplyMemoryProfileResponse.$_createMessage);
  static ApplyMemoryProfileResponse? _defaultInstance;

  @$pb.TagNumber(1)
  MemoryProfile get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile(MemoryProfile value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  MemoryProfile ensureProfile() => $_ensure(0);

  /// True when profile.md now holds `content` and the proposal it came from is
  /// still sitting in the inbox because it could not be removed. The write is
  /// the part that matters and it landed, so this is not a failure — but the
  /// user would otherwise be shown a proposal they have already accepted, with
  /// no explanation, and no decision RPC will take it. Turing's own cleanup
  /// finishes it; saying so is what keeps the page honest in the meantime.
  @$pb.TagNumber(2)
  $core.bool get cleanupPending => $_getBF(1);
  @$pb.TagNumber(2)
  set cleanupPending($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCleanupPending() => $_has(1);
  @$pb.TagNumber(2)
  void clearCleanupPending() => $_clearField(2);
}

class GetMemoryPersonaRequest extends $pb.GeneratedMessage {
  factory GetMemoryPersonaRequest() => GetMemoryPersonaRequest._();

  GetMemoryPersonaRequest._();

  factory GetMemoryPersonaRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetMemoryPersonaRequest()..mergeFromBuffer(data, registry);
  factory GetMemoryPersonaRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetMemoryPersonaRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetMemoryPersonaRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetMemoryPersonaRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetMemoryPersonaRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetMemoryPersonaRequest copyWith(
          void Function(GetMemoryPersonaRequest) updates) =>
      super.copyWith((message) => updates(message as GetMemoryPersonaRequest))
          as GetMemoryPersonaRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetMemoryPersonaRequest() / GetMemoryPersonaRequest.new instead')
  static GetMemoryPersonaRequest create() => GetMemoryPersonaRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetMemoryPersonaRequest._();
  @$core.override
  GetMemoryPersonaRequest createEmptyInstance() => GetMemoryPersonaRequest._();
  @$core.pragma('dart2js:noInline')
  static GetMemoryPersonaRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetMemoryPersonaRequest>(
          GetMemoryPersonaRequest.$_createMessage);
  static GetMemoryPersonaRequest? _defaultInstance;
}

/// The user saving persona.md by hand. There is no candidate here and no path:
/// this is the one document the user alone authors, and the only file this
/// request can write.
class SaveMemoryPersonaRequest extends $pb.GeneratedMessage {
  factory SaveMemoryPersonaRequest({
    $core.String? content,
    $core.String? expectedContentHash,
  }) {
    final result = SaveMemoryPersonaRequest._();
    if (content != null) result.content = content;
    if (expectedContentHash != null)
      result.expectedContentHash = expectedContentHash;
    return result;
  }

  SaveMemoryPersonaRequest._();

  factory SaveMemoryPersonaRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SaveMemoryPersonaRequest()..mergeFromBuffer(data, registry);
  factory SaveMemoryPersonaRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SaveMemoryPersonaRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SaveMemoryPersonaRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SaveMemoryPersonaRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'content')
    ..aOS(2, _omitFieldNames ? '' : 'expectedContentHash')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SaveMemoryPersonaRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SaveMemoryPersonaRequest copyWith(
          void Function(SaveMemoryPersonaRequest) updates) =>
      super.copyWith((message) => updates(message as SaveMemoryPersonaRequest))
          as SaveMemoryPersonaRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SaveMemoryPersonaRequest() / SaveMemoryPersonaRequest.new instead')
  static SaveMemoryPersonaRequest create() => SaveMemoryPersonaRequest._();
  static $pb.GeneratedMessage $_createMessage() => SaveMemoryPersonaRequest._();
  @$core.override
  SaveMemoryPersonaRequest createEmptyInstance() =>
      SaveMemoryPersonaRequest._();
  @$core.pragma('dart2js:noInline')
  static SaveMemoryPersonaRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SaveMemoryPersonaRequest>(
          SaveMemoryPersonaRequest.$_createMessage);
  static SaveMemoryPersonaRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get content => $_getSZ(0);
  @$pb.TagNumber(1)
  set content($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasContent() => $_has(0);
  @$pb.TagNumber(1)
  void clearContent() => $_clearField(1);

  /// Compare-and-set against MemoryPersona.content_hash. Empty means the caller
  /// expects no persona to exist yet. A save composed against text the vault has
  /// since moved on from is refused rather than applied over the newer words —
  /// the same posture as ApplyMemoryProfile, for the same reason: the file is
  /// open in the user's own editor.
  @$pb.TagNumber(2)
  $core.String get expectedContentHash => $_getSZ(1);
  @$pb.TagNumber(2)
  set expectedContentHash($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasExpectedContentHash() => $_has(1);
  @$pb.TagNumber(2)
  void clearExpectedContentHash() => $_clearField(2);
}

class SaveMemoryPersonaResponse extends $pb.GeneratedMessage {
  factory SaveMemoryPersonaResponse({
    MemoryPersona? persona,
  }) {
    final result = SaveMemoryPersonaResponse._();
    if (persona != null) result.persona = persona;
    return result;
  }

  SaveMemoryPersonaResponse._();

  factory SaveMemoryPersonaResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SaveMemoryPersonaResponse()..mergeFromBuffer(data, registry);
  factory SaveMemoryPersonaResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SaveMemoryPersonaResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SaveMemoryPersonaResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SaveMemoryPersonaResponse.$_createMessage)
    ..aOM<MemoryPersona>(1, _omitFieldNames ? '' : 'persona',
        subBuilder: MemoryPersona.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SaveMemoryPersonaResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SaveMemoryPersonaResponse copyWith(
          void Function(SaveMemoryPersonaResponse) updates) =>
      super.copyWith((message) => updates(message as SaveMemoryPersonaResponse))
          as SaveMemoryPersonaResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SaveMemoryPersonaResponse() / SaveMemoryPersonaResponse.new instead')
  static SaveMemoryPersonaResponse create() => SaveMemoryPersonaResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      SaveMemoryPersonaResponse._();
  @$core.override
  SaveMemoryPersonaResponse createEmptyInstance() =>
      SaveMemoryPersonaResponse._();
  @$core.pragma('dart2js:noInline')
  static SaveMemoryPersonaResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SaveMemoryPersonaResponse>(
          SaveMemoryPersonaResponse.$_createMessage);
  static SaveMemoryPersonaResponse? _defaultInstance;

  @$pb.TagNumber(1)
  MemoryPersona get persona => $_getN(0);
  @$pb.TagNumber(1)
  set persona(MemoryPersona value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasPersona() => $_has(0);
  @$pb.TagNumber(1)
  void clearPersona() => $_clearField(1);
  @$pb.TagNumber(1)
  MemoryPersona ensurePersona() => $_ensure(0);
}

/// The user saving profile.md by hand, which is a different authority from
/// ApplyMemoryProfile: that one applies a proposal Turing wrote and the user
/// accepted, this one is the user writing about themselves directly. Keeping
/// them separate is what lets the proposal path keep requiring a candidate.
class SaveMemoryProfileRequest extends $pb.GeneratedMessage {
  factory SaveMemoryProfileRequest({
    $core.String? content,
    $core.String? expectedContentHash,
  }) {
    final result = SaveMemoryProfileRequest._();
    if (content != null) result.content = content;
    if (expectedContentHash != null)
      result.expectedContentHash = expectedContentHash;
    return result;
  }

  SaveMemoryProfileRequest._();

  factory SaveMemoryProfileRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SaveMemoryProfileRequest()..mergeFromBuffer(data, registry);
  factory SaveMemoryProfileRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SaveMemoryProfileRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SaveMemoryProfileRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SaveMemoryProfileRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'content')
    ..aOS(2, _omitFieldNames ? '' : 'expectedContentHash')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SaveMemoryProfileRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SaveMemoryProfileRequest copyWith(
          void Function(SaveMemoryProfileRequest) updates) =>
      super.copyWith((message) => updates(message as SaveMemoryProfileRequest))
          as SaveMemoryProfileRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SaveMemoryProfileRequest() / SaveMemoryProfileRequest.new instead')
  static SaveMemoryProfileRequest create() => SaveMemoryProfileRequest._();
  static $pb.GeneratedMessage $_createMessage() => SaveMemoryProfileRequest._();
  @$core.override
  SaveMemoryProfileRequest createEmptyInstance() =>
      SaveMemoryProfileRequest._();
  @$core.pragma('dart2js:noInline')
  static SaveMemoryProfileRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SaveMemoryProfileRequest>(
          SaveMemoryProfileRequest.$_createMessage);
  static SaveMemoryProfileRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get content => $_getSZ(0);
  @$pb.TagNumber(1)
  set content($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasContent() => $_has(0);
  @$pb.TagNumber(1)
  void clearContent() => $_clearField(1);

  /// Compare-and-set against MemoryProfile.content_hash. Empty means the caller
  /// expects no profile to exist yet.
  @$pb.TagNumber(2)
  $core.String get expectedContentHash => $_getSZ(1);
  @$pb.TagNumber(2)
  set expectedContentHash($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasExpectedContentHash() => $_has(1);
  @$pb.TagNumber(2)
  void clearExpectedContentHash() => $_clearField(2);
}

class SaveMemoryProfileResponse extends $pb.GeneratedMessage {
  factory SaveMemoryProfileResponse({
    MemoryProfile? profile,
  }) {
    final result = SaveMemoryProfileResponse._();
    if (profile != null) result.profile = profile;
    return result;
  }

  SaveMemoryProfileResponse._();

  factory SaveMemoryProfileResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SaveMemoryProfileResponse()..mergeFromBuffer(data, registry);
  factory SaveMemoryProfileResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SaveMemoryProfileResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SaveMemoryProfileResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SaveMemoryProfileResponse.$_createMessage)
    ..aOM<MemoryProfile>(1, _omitFieldNames ? '' : 'profile',
        subBuilder: MemoryProfile.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SaveMemoryProfileResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SaveMemoryProfileResponse copyWith(
          void Function(SaveMemoryProfileResponse) updates) =>
      super.copyWith((message) => updates(message as SaveMemoryProfileResponse))
          as SaveMemoryProfileResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SaveMemoryProfileResponse() / SaveMemoryProfileResponse.new instead')
  static SaveMemoryProfileResponse create() => SaveMemoryProfileResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      SaveMemoryProfileResponse._();
  @$core.override
  SaveMemoryProfileResponse createEmptyInstance() =>
      SaveMemoryProfileResponse._();
  @$core.pragma('dart2js:noInline')
  static SaveMemoryProfileResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SaveMemoryProfileResponse>(
          SaveMemoryProfileResponse.$_createMessage);
  static SaveMemoryProfileResponse? _defaultInstance;

  @$pb.TagNumber(1)
  MemoryProfile get profile => $_getN(0);
  @$pb.TagNumber(1)
  set profile(MemoryProfile value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProfile() => $_has(0);
  @$pb.TagNumber(1)
  void clearProfile() => $_clearField(1);
  @$pb.TagNumber(1)
  MemoryProfile ensureProfile() => $_ensure(0);
}

class MemoryToolDescriptor extends $pb.GeneratedMessage {
  factory MemoryToolDescriptor({
    $core.String? toolName,
    $3.ToolPolicy? policy,
    $2.Struct? schema,
    $core.bool? enabled,
    $core.String? description,
  }) {
    final result = MemoryToolDescriptor._();
    if (toolName != null) result.toolName = toolName;
    if (policy != null) result.policy = policy;
    if (schema != null) result.schema = schema;
    if (enabled != null) result.enabled = enabled;
    if (description != null) result.description = description;
    return result;
  }

  MemoryToolDescriptor._();

  factory MemoryToolDescriptor.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryToolDescriptor()..mergeFromBuffer(data, registry);
  factory MemoryToolDescriptor.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryToolDescriptor()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MemoryToolDescriptor',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: MemoryToolDescriptor.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'toolName')
    ..aE<$3.ToolPolicy>(2, _omitFieldNames ? '' : 'policy',
        enumValues: $3.ToolPolicy.values)
    ..aOM<$2.Struct>(3, _omitFieldNames ? '' : 'schema',
        subBuilder: $2.Struct.$_createMessage)
    ..aOB(4, _omitFieldNames ? '' : 'enabled')
    ..aOS(5, _omitFieldNames ? '' : 'description')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryToolDescriptor clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryToolDescriptor copyWith(void Function(MemoryToolDescriptor) updates) =>
      super.copyWith((message) => updates(message as MemoryToolDescriptor))
          as MemoryToolDescriptor;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use MemoryToolDescriptor() / MemoryToolDescriptor.new instead')
  static MemoryToolDescriptor create() => MemoryToolDescriptor._();
  static $pb.GeneratedMessage $_createMessage() => MemoryToolDescriptor._();
  @$core.override
  MemoryToolDescriptor createEmptyInstance() => MemoryToolDescriptor._();
  @$core.pragma('dart2js:noInline')
  static MemoryToolDescriptor getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<MemoryToolDescriptor>(
          MemoryToolDescriptor.$_createMessage);
  static MemoryToolDescriptor? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get toolName => $_getSZ(0);
  @$pb.TagNumber(1)
  set toolName($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasToolName() => $_has(0);
  @$pb.TagNumber(1)
  void clearToolName() => $_clearField(1);

  @$pb.TagNumber(2)
  $3.ToolPolicy get policy => $_getN(1);
  @$pb.TagNumber(2)
  set policy($3.ToolPolicy value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPolicy() => $_has(1);
  @$pb.TagNumber(2)
  void clearPolicy() => $_clearField(2);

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
  $core.bool get enabled => $_getBF(3);
  @$pb.TagNumber(4)
  set enabled($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasEnabled() => $_has(3);
  @$pb.TagNumber(4)
  void clearEnabled() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get description => $_getSZ(4);
  @$pb.TagNumber(5)
  set description($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasDescription() => $_has(4);
  @$pb.TagNumber(5)
  void clearDescription() => $_clearField(5);
}

class ListMemoryToolsRequest extends $pb.GeneratedMessage {
  factory ListMemoryToolsRequest() => ListMemoryToolsRequest._();

  ListMemoryToolsRequest._();

  factory ListMemoryToolsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryToolsRequest()..mergeFromBuffer(data, registry);
  factory ListMemoryToolsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryToolsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListMemoryToolsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListMemoryToolsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryToolsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryToolsRequest copyWith(
          void Function(ListMemoryToolsRequest) updates) =>
      super.copyWith((message) => updates(message as ListMemoryToolsRequest))
          as ListMemoryToolsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListMemoryToolsRequest() / ListMemoryToolsRequest.new instead')
  static ListMemoryToolsRequest create() => ListMemoryToolsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListMemoryToolsRequest._();
  @$core.override
  ListMemoryToolsRequest createEmptyInstance() => ListMemoryToolsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListMemoryToolsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListMemoryToolsRequest>(
          ListMemoryToolsRequest.$_createMessage);
  static ListMemoryToolsRequest? _defaultInstance;
}

class ListMemoryToolsResponse extends $pb.GeneratedMessage {
  factory ListMemoryToolsResponse({
    $core.Iterable<MemoryToolDescriptor>? tools,
  }) {
    final result = ListMemoryToolsResponse._();
    if (tools != null) result.tools.addAll(tools);
    return result;
  }

  ListMemoryToolsResponse._();

  factory ListMemoryToolsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryToolsResponse()..mergeFromBuffer(data, registry);
  factory ListMemoryToolsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryToolsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListMemoryToolsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListMemoryToolsResponse.$_createMessage)
    ..pPM<MemoryToolDescriptor>(1, _omitFieldNames ? '' : 'tools',
        subBuilder: MemoryToolDescriptor.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryToolsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryToolsResponse copyWith(
          void Function(ListMemoryToolsResponse) updates) =>
      super.copyWith((message) => updates(message as ListMemoryToolsResponse))
          as ListMemoryToolsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListMemoryToolsResponse() / ListMemoryToolsResponse.new instead')
  static ListMemoryToolsResponse create() => ListMemoryToolsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListMemoryToolsResponse._();
  @$core.override
  ListMemoryToolsResponse createEmptyInstance() => ListMemoryToolsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListMemoryToolsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListMemoryToolsResponse>(
          ListMemoryToolsResponse.$_createMessage);
  static ListMemoryToolsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<MemoryToolDescriptor> get tools => $_getList(0);
}

/// A memory tool call, dispatched by the runtime over the internal channel.
///
/// There is no session_id and no vault path. The run names itself, and the
/// server resolves the conversation the run belongs to from its own tables: a
/// caller that could name the session could file a memory against a
/// conversation it has nothing to do with.
class CallMemoryToolRequest extends $pb.GeneratedMessage {
  factory CallMemoryToolRequest({
    $core.String? runId,
    $core.String? approvalId,
    $core.String? toolName,
    $2.Struct? args,
  }) {
    final result = CallMemoryToolRequest._();
    if (runId != null) result.runId = runId;
    if (approvalId != null) result.approvalId = approvalId;
    if (toolName != null) result.toolName = toolName;
    if (args != null) result.args = args;
    return result;
  }

  CallMemoryToolRequest._();

  factory CallMemoryToolRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallMemoryToolRequest()..mergeFromBuffer(data, registry);
  factory CallMemoryToolRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallMemoryToolRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CallMemoryToolRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CallMemoryToolRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..aOS(2, _omitFieldNames ? '' : 'approvalId')
    ..aOS(3, _omitFieldNames ? '' : 'toolName')
    ..aOM<$2.Struct>(4, _omitFieldNames ? '' : 'args',
        subBuilder: $2.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallMemoryToolRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallMemoryToolRequest copyWith(
          void Function(CallMemoryToolRequest) updates) =>
      super.copyWith((message) => updates(message as CallMemoryToolRequest))
          as CallMemoryToolRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CallMemoryToolRequest() / CallMemoryToolRequest.new instead')
  static CallMemoryToolRequest create() => CallMemoryToolRequest._();
  static $pb.GeneratedMessage $_createMessage() => CallMemoryToolRequest._();
  @$core.override
  CallMemoryToolRequest createEmptyInstance() => CallMemoryToolRequest._();
  @$core.pragma('dart2js:noInline')
  static CallMemoryToolRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CallMemoryToolRequest>(
          CallMemoryToolRequest.$_createMessage);
  static CallMemoryToolRequest? _defaultInstance;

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

class CallMemoryToolResponse extends $pb.GeneratedMessage {
  factory CallMemoryToolResponse({
    $2.Struct? result,
  }) {
    final result$ = CallMemoryToolResponse._();
    if (result != null) result$.result = result;
    return result$;
  }

  CallMemoryToolResponse._();

  factory CallMemoryToolResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallMemoryToolResponse()..mergeFromBuffer(data, registry);
  factory CallMemoryToolResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallMemoryToolResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CallMemoryToolResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CallMemoryToolResponse.$_createMessage)
    ..aOM<$2.Struct>(1, _omitFieldNames ? '' : 'result',
        subBuilder: $2.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallMemoryToolResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallMemoryToolResponse copyWith(
          void Function(CallMemoryToolResponse) updates) =>
      super.copyWith((message) => updates(message as CallMemoryToolResponse))
          as CallMemoryToolResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CallMemoryToolResponse() / CallMemoryToolResponse.new instead')
  static CallMemoryToolResponse create() => CallMemoryToolResponse._();
  static $pb.GeneratedMessage $_createMessage() => CallMemoryToolResponse._();
  @$core.override
  CallMemoryToolResponse createEmptyInstance() => CallMemoryToolResponse._();
  @$core.pragma('dart2js:noInline')
  static CallMemoryToolResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CallMemoryToolResponse>(
          CallMemoryToolResponse.$_createMessage);
  static CallMemoryToolResponse? _defaultInstance;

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

class SessionMemorySettings extends $pb.GeneratedMessage {
  factory SessionMemorySettings({
    $core.String? sessionId,
    $3.MemoryControl? control,
    $1.Timestamp? updatedAt,
  }) {
    final result = SessionMemorySettings._();
    if (sessionId != null) result.sessionId = sessionId;
    if (control != null) result.control = control;
    if (updatedAt != null) result.updatedAt = updatedAt;
    return result;
  }

  SessionMemorySettings._();

  factory SessionMemorySettings.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionMemorySettings()..mergeFromBuffer(data, registry);
  factory SessionMemorySettings.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SessionMemorySettings()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SessionMemorySettings',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SessionMemorySettings.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOM<$3.MemoryControl>(2, _omitFieldNames ? '' : 'control',
        subBuilder: $3.MemoryControl.$_createMessage)
    ..aOM<$1.Timestamp>(3, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionMemorySettings clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SessionMemorySettings copyWith(
          void Function(SessionMemorySettings) updates) =>
      super.copyWith((message) => updates(message as SessionMemorySettings))
          as SessionMemorySettings;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SessionMemorySettings() / SessionMemorySettings.new instead')
  static SessionMemorySettings create() => SessionMemorySettings._();
  static $pb.GeneratedMessage $_createMessage() => SessionMemorySettings._();
  @$core.override
  SessionMemorySettings createEmptyInstance() => SessionMemorySettings._();
  @$core.pragma('dart2js:noInline')
  static SessionMemorySettings getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SessionMemorySettings>(
          SessionMemorySettings.$_createMessage);
  static SessionMemorySettings? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $3.MemoryControl get control => $_getN(1);
  @$pb.TagNumber(2)
  set control($3.MemoryControl value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasControl() => $_has(1);
  @$pb.TagNumber(2)
  void clearControl() => $_clearField(2);
  @$pb.TagNumber(2)
  $3.MemoryControl ensureControl() => $_ensure(1);

  @$pb.TagNumber(3)
  $1.Timestamp get updatedAt => $_getN(2);
  @$pb.TagNumber(3)
  set updatedAt($1.Timestamp value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasUpdatedAt() => $_has(2);
  @$pb.TagNumber(3)
  void clearUpdatedAt() => $_clearField(3);
  @$pb.TagNumber(3)
  $1.Timestamp ensureUpdatedAt() => $_ensure(2);
}

class GetSessionMemorySettingsRequest extends $pb.GeneratedMessage {
  factory GetSessionMemorySettingsRequest({
    $core.String? sessionId,
  }) {
    final result = GetSessionMemorySettingsRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  GetSessionMemorySettingsRequest._();

  factory GetSessionMemorySettingsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSessionMemorySettingsRequest()..mergeFromBuffer(data, registry);
  factory GetSessionMemorySettingsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSessionMemorySettingsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSessionMemorySettingsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetSessionMemorySettingsRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionMemorySettingsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSessionMemorySettingsRequest copyWith(
          void Function(GetSessionMemorySettingsRequest) updates) =>
      super.copyWith(
              (message) => updates(message as GetSessionMemorySettingsRequest))
          as GetSessionMemorySettingsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetSessionMemorySettingsRequest() / GetSessionMemorySettingsRequest.new instead')
  static GetSessionMemorySettingsRequest create() =>
      GetSessionMemorySettingsRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetSessionMemorySettingsRequest._();
  @$core.override
  GetSessionMemorySettingsRequest createEmptyInstance() =>
      GetSessionMemorySettingsRequest._();
  @$core.pragma('dart2js:noInline')
  static GetSessionMemorySettingsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetSessionMemorySettingsRequest>(
          GetSessionMemorySettingsRequest.$_createMessage);
  static GetSessionMemorySettingsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);
}

class SetSessionMemorySettingsRequest extends $pb.GeneratedMessage {
  factory SetSessionMemorySettingsRequest({
    $core.String? sessionId,
    $3.MemoryControl? control,
  }) {
    final result = SetSessionMemorySettingsRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (control != null) result.control = control;
    return result;
  }

  SetSessionMemorySettingsRequest._();

  factory SetSessionMemorySettingsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetSessionMemorySettingsRequest()..mergeFromBuffer(data, registry);
  factory SetSessionMemorySettingsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetSessionMemorySettingsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetSessionMemorySettingsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetSessionMemorySettingsRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOM<$3.MemoryControl>(2, _omitFieldNames ? '' : 'control',
        subBuilder: $3.MemoryControl.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetSessionMemorySettingsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetSessionMemorySettingsRequest copyWith(
          void Function(SetSessionMemorySettingsRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SetSessionMemorySettingsRequest))
          as SetSessionMemorySettingsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetSessionMemorySettingsRequest() / SetSessionMemorySettingsRequest.new instead')
  static SetSessionMemorySettingsRequest create() =>
      SetSessionMemorySettingsRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SetSessionMemorySettingsRequest._();
  @$core.override
  SetSessionMemorySettingsRequest createEmptyInstance() =>
      SetSessionMemorySettingsRequest._();
  @$core.pragma('dart2js:noInline')
  static SetSessionMemorySettingsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetSessionMemorySettingsRequest>(
          SetSessionMemorySettingsRequest.$_createMessage);
  static SetSessionMemorySettingsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $3.MemoryControl get control => $_getN(1);
  @$pb.TagNumber(2)
  set control($3.MemoryControl value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasControl() => $_has(1);
  @$pb.TagNumber(2)
  void clearControl() => $_clearField(2);
  @$pb.TagNumber(2)
  $3.MemoryControl ensureControl() => $_ensure(1);
}

class SetMemoryNoteSensitivityRequest extends $pb.GeneratedMessage {
  factory SetMemoryNoteSensitivityRequest({
    $core.String? noteId,
    $3.MemorySensitivity? sensitivity,
  }) {
    final result = SetMemoryNoteSensitivityRequest._();
    if (noteId != null) result.noteId = noteId;
    if (sensitivity != null) result.sensitivity = sensitivity;
    return result;
  }

  SetMemoryNoteSensitivityRequest._();

  factory SetMemoryNoteSensitivityRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetMemoryNoteSensitivityRequest()..mergeFromBuffer(data, registry);
  factory SetMemoryNoteSensitivityRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetMemoryNoteSensitivityRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetMemoryNoteSensitivityRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetMemoryNoteSensitivityRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'noteId')
    ..aE<$3.MemorySensitivity>(2, _omitFieldNames ? '' : 'sensitivity',
        enumValues: $3.MemorySensitivity.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetMemoryNoteSensitivityRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetMemoryNoteSensitivityRequest copyWith(
          void Function(SetMemoryNoteSensitivityRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SetMemoryNoteSensitivityRequest))
          as SetMemoryNoteSensitivityRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetMemoryNoteSensitivityRequest() / SetMemoryNoteSensitivityRequest.new instead')
  static SetMemoryNoteSensitivityRequest create() =>
      SetMemoryNoteSensitivityRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SetMemoryNoteSensitivityRequest._();
  @$core.override
  SetMemoryNoteSensitivityRequest createEmptyInstance() =>
      SetMemoryNoteSensitivityRequest._();
  @$core.pragma('dart2js:noInline')
  static SetMemoryNoteSensitivityRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetMemoryNoteSensitivityRequest>(
          SetMemoryNoteSensitivityRequest.$_createMessage);
  static SetMemoryNoteSensitivityRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get noteId => $_getSZ(0);
  @$pb.TagNumber(1)
  set noteId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasNoteId() => $_has(0);
  @$pb.TagNumber(1)
  void clearNoteId() => $_clearField(1);

  @$pb.TagNumber(2)
  $3.MemorySensitivity get sensitivity => $_getN(1);
  @$pb.TagNumber(2)
  set sensitivity($3.MemorySensitivity value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasSensitivity() => $_has(1);
  @$pb.TagNumber(2)
  void clearSensitivity() => $_clearField(2);
}

class SetMemoryTierSensitivityRequest extends $pb.GeneratedMessage {
  factory SetMemoryTierSensitivityRequest({
    $3.MemoryTier? tier,
    $3.MemorySensitivity? sensitivity,
  }) {
    final result = SetMemoryTierSensitivityRequest._();
    if (tier != null) result.tier = tier;
    if (sensitivity != null) result.sensitivity = sensitivity;
    return result;
  }

  SetMemoryTierSensitivityRequest._();

  factory SetMemoryTierSensitivityRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetMemoryTierSensitivityRequest()..mergeFromBuffer(data, registry);
  factory SetMemoryTierSensitivityRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetMemoryTierSensitivityRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetMemoryTierSensitivityRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetMemoryTierSensitivityRequest.$_createMessage)
    ..aE<$3.MemoryTier>(1, _omitFieldNames ? '' : 'tier',
        enumValues: $3.MemoryTier.values)
    ..aE<$3.MemorySensitivity>(2, _omitFieldNames ? '' : 'sensitivity',
        enumValues: $3.MemorySensitivity.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetMemoryTierSensitivityRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetMemoryTierSensitivityRequest copyWith(
          void Function(SetMemoryTierSensitivityRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SetMemoryTierSensitivityRequest))
          as SetMemoryTierSensitivityRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetMemoryTierSensitivityRequest() / SetMemoryTierSensitivityRequest.new instead')
  static SetMemoryTierSensitivityRequest create() =>
      SetMemoryTierSensitivityRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SetMemoryTierSensitivityRequest._();
  @$core.override
  SetMemoryTierSensitivityRequest createEmptyInstance() =>
      SetMemoryTierSensitivityRequest._();
  @$core.pragma('dart2js:noInline')
  static SetMemoryTierSensitivityRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetMemoryTierSensitivityRequest>(
          SetMemoryTierSensitivityRequest.$_createMessage);
  static SetMemoryTierSensitivityRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $3.MemoryTier get tier => $_getN(0);
  @$pb.TagNumber(1)
  set tier($3.MemoryTier value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasTier() => $_has(0);
  @$pb.TagNumber(1)
  void clearTier() => $_clearField(1);

  @$pb.TagNumber(2)
  $3.MemorySensitivity get sensitivity => $_getN(1);
  @$pb.TagNumber(2)
  set sensitivity($3.MemorySensitivity value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasSensitivity() => $_has(1);
  @$pb.TagNumber(2)
  void clearSensitivity() => $_clearField(2);
}

class MemorySensitivityOverride extends $pb.GeneratedMessage {
  factory MemorySensitivityOverride({
    $core.String? overrideId,
    MemorySensitivityTargetKind? targetKind,
    $core.String? targetId,
    MemorySensitivityDestinationKind? destinationKind,
    $core.String? destination,
    $core.bool? allowed,
    $1.Timestamp? createdAt,
    $1.Timestamp? updatedAt,
  }) {
    final result = MemorySensitivityOverride._();
    if (overrideId != null) result.overrideId = overrideId;
    if (targetKind != null) result.targetKind = targetKind;
    if (targetId != null) result.targetId = targetId;
    if (destinationKind != null) result.destinationKind = destinationKind;
    if (destination != null) result.destination = destination;
    if (allowed != null) result.allowed = allowed;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    return result;
  }

  MemorySensitivityOverride._();

  factory MemorySensitivityOverride.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemorySensitivityOverride()..mergeFromBuffer(data, registry);
  factory MemorySensitivityOverride.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemorySensitivityOverride()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MemorySensitivityOverride',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: MemorySensitivityOverride.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'overrideId')
    ..aE<MemorySensitivityTargetKind>(2, _omitFieldNames ? '' : 'targetKind',
        enumValues: MemorySensitivityTargetKind.values)
    ..aOS(3, _omitFieldNames ? '' : 'targetId')
    ..aE<MemorySensitivityDestinationKind>(
        4, _omitFieldNames ? '' : 'destinationKind',
        enumValues: MemorySensitivityDestinationKind.values)
    ..aOS(5, _omitFieldNames ? '' : 'destination')
    ..aOB(6, _omitFieldNames ? '' : 'allowed')
    ..aOM<$1.Timestamp>(7, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(8, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemorySensitivityOverride clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemorySensitivityOverride copyWith(
          void Function(MemorySensitivityOverride) updates) =>
      super.copyWith((message) => updates(message as MemorySensitivityOverride))
          as MemorySensitivityOverride;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use MemorySensitivityOverride() / MemorySensitivityOverride.new instead')
  static MemorySensitivityOverride create() => MemorySensitivityOverride._();
  static $pb.GeneratedMessage $_createMessage() =>
      MemorySensitivityOverride._();
  @$core.override
  MemorySensitivityOverride createEmptyInstance() =>
      MemorySensitivityOverride._();
  @$core.pragma('dart2js:noInline')
  static MemorySensitivityOverride getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<MemorySensitivityOverride>(
          MemorySensitivityOverride.$_createMessage);
  static MemorySensitivityOverride? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get overrideId => $_getSZ(0);
  @$pb.TagNumber(1)
  set overrideId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasOverrideId() => $_has(0);
  @$pb.TagNumber(1)
  void clearOverrideId() => $_clearField(1);

  @$pb.TagNumber(2)
  MemorySensitivityTargetKind get targetKind => $_getN(1);
  @$pb.TagNumber(2)
  set targetKind(MemorySensitivityTargetKind value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasTargetKind() => $_has(1);
  @$pb.TagNumber(2)
  void clearTargetKind() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get targetId => $_getSZ(2);
  @$pb.TagNumber(3)
  set targetId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTargetId() => $_has(2);
  @$pb.TagNumber(3)
  void clearTargetId() => $_clearField(3);

  @$pb.TagNumber(4)
  MemorySensitivityDestinationKind get destinationKind => $_getN(3);
  @$pb.TagNumber(4)
  set destinationKind(MemorySensitivityDestinationKind value) =>
      $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasDestinationKind() => $_has(3);
  @$pb.TagNumber(4)
  void clearDestinationKind() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get destination => $_getSZ(4);
  @$pb.TagNumber(5)
  set destination($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasDestination() => $_has(4);
  @$pb.TagNumber(5)
  void clearDestination() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get allowed => $_getBF(5);
  @$pb.TagNumber(6)
  set allowed($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasAllowed() => $_has(5);
  @$pb.TagNumber(6)
  void clearAllowed() => $_clearField(6);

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
  $1.Timestamp get updatedAt => $_getN(7);
  @$pb.TagNumber(8)
  set updatedAt($1.Timestamp value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasUpdatedAt() => $_has(7);
  @$pb.TagNumber(8)
  void clearUpdatedAt() => $_clearField(8);
  @$pb.TagNumber(8)
  $1.Timestamp ensureUpdatedAt() => $_ensure(7);
}

class ListMemorySensitivityOverridesRequest extends $pb.GeneratedMessage {
  factory ListMemorySensitivityOverridesRequest({
    MemorySensitivityTargetKind? targetKind,
    $core.String? targetId,
    MemorySensitivityDestinationKind? destinationKind,
    $core.String? destination,
  }) {
    final result = ListMemorySensitivityOverridesRequest._();
    if (targetKind != null) result.targetKind = targetKind;
    if (targetId != null) result.targetId = targetId;
    if (destinationKind != null) result.destinationKind = destinationKind;
    if (destination != null) result.destination = destination;
    return result;
  }

  ListMemorySensitivityOverridesRequest._();

  factory ListMemorySensitivityOverridesRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemorySensitivityOverridesRequest()..mergeFromBuffer(data, registry);
  factory ListMemorySensitivityOverridesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemorySensitivityOverridesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListMemorySensitivityOverridesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance:
          ListMemorySensitivityOverridesRequest.$_createMessage)
    ..aE<MemorySensitivityTargetKind>(1, _omitFieldNames ? '' : 'targetKind',
        enumValues: MemorySensitivityTargetKind.values)
    ..aOS(2, _omitFieldNames ? '' : 'targetId')
    ..aE<MemorySensitivityDestinationKind>(
        3, _omitFieldNames ? '' : 'destinationKind',
        enumValues: MemorySensitivityDestinationKind.values)
    ..aOS(4, _omitFieldNames ? '' : 'destination')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemorySensitivityOverridesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemorySensitivityOverridesRequest copyWith(
          void Function(ListMemorySensitivityOverridesRequest) updates) =>
      super.copyWith((message) =>
              updates(message as ListMemorySensitivityOverridesRequest))
          as ListMemorySensitivityOverridesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListMemorySensitivityOverridesRequest() / ListMemorySensitivityOverridesRequest.new instead')
  static ListMemorySensitivityOverridesRequest create() =>
      ListMemorySensitivityOverridesRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListMemorySensitivityOverridesRequest._();
  @$core.override
  ListMemorySensitivityOverridesRequest createEmptyInstance() =>
      ListMemorySensitivityOverridesRequest._();
  @$core.pragma('dart2js:noInline')
  static ListMemorySensitivityOverridesRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              ListMemorySensitivityOverridesRequest>(
          ListMemorySensitivityOverridesRequest.$_createMessage);
  static ListMemorySensitivityOverridesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  MemorySensitivityTargetKind get targetKind => $_getN(0);
  @$pb.TagNumber(1)
  set targetKind(MemorySensitivityTargetKind value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasTargetKind() => $_has(0);
  @$pb.TagNumber(1)
  void clearTargetKind() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get targetId => $_getSZ(1);
  @$pb.TagNumber(2)
  set targetId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTargetId() => $_has(1);
  @$pb.TagNumber(2)
  void clearTargetId() => $_clearField(2);

  @$pb.TagNumber(3)
  MemorySensitivityDestinationKind get destinationKind => $_getN(2);
  @$pb.TagNumber(3)
  set destinationKind(MemorySensitivityDestinationKind value) =>
      $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasDestinationKind() => $_has(2);
  @$pb.TagNumber(3)
  void clearDestinationKind() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get destination => $_getSZ(3);
  @$pb.TagNumber(4)
  set destination($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasDestination() => $_has(3);
  @$pb.TagNumber(4)
  void clearDestination() => $_clearField(4);
}

class ListMemorySensitivityOverridesResponse extends $pb.GeneratedMessage {
  factory ListMemorySensitivityOverridesResponse({
    $core.Iterable<MemorySensitivityOverride>? overrides,
  }) {
    final result = ListMemorySensitivityOverridesResponse._();
    if (overrides != null) result.overrides.addAll(overrides);
    return result;
  }

  ListMemorySensitivityOverridesResponse._();

  factory ListMemorySensitivityOverridesResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemorySensitivityOverridesResponse()..mergeFromBuffer(data, registry);
  factory ListMemorySensitivityOverridesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemorySensitivityOverridesResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListMemorySensitivityOverridesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance:
          ListMemorySensitivityOverridesResponse.$_createMessage)
    ..pPM<MemorySensitivityOverride>(1, _omitFieldNames ? '' : 'overrides',
        subBuilder: MemorySensitivityOverride.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemorySensitivityOverridesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemorySensitivityOverridesResponse copyWith(
          void Function(ListMemorySensitivityOverridesResponse) updates) =>
      super.copyWith((message) =>
              updates(message as ListMemorySensitivityOverridesResponse))
          as ListMemorySensitivityOverridesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListMemorySensitivityOverridesResponse() / ListMemorySensitivityOverridesResponse.new instead')
  static ListMemorySensitivityOverridesResponse create() =>
      ListMemorySensitivityOverridesResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListMemorySensitivityOverridesResponse._();
  @$core.override
  ListMemorySensitivityOverridesResponse createEmptyInstance() =>
      ListMemorySensitivityOverridesResponse._();
  @$core.pragma('dart2js:noInline')
  static ListMemorySensitivityOverridesResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              ListMemorySensitivityOverridesResponse>(
          ListMemorySensitivityOverridesResponse.$_createMessage);
  static ListMemorySensitivityOverridesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<MemorySensitivityOverride> get overrides => $_getList(0);
}

class SetMemorySensitivityOverrideRequest extends $pb.GeneratedMessage {
  factory SetMemorySensitivityOverrideRequest({
    MemorySensitivityTargetKind? targetKind,
    $core.String? targetId,
    MemorySensitivityDestinationKind? destinationKind,
    $core.String? destination,
    $core.bool? allowed,
  }) {
    final result = SetMemorySensitivityOverrideRequest._();
    if (targetKind != null) result.targetKind = targetKind;
    if (targetId != null) result.targetId = targetId;
    if (destinationKind != null) result.destinationKind = destinationKind;
    if (destination != null) result.destination = destination;
    if (allowed != null) result.allowed = allowed;
    return result;
  }

  SetMemorySensitivityOverrideRequest._();

  factory SetMemorySensitivityOverrideRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetMemorySensitivityOverrideRequest()..mergeFromBuffer(data, registry);
  factory SetMemorySensitivityOverrideRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetMemorySensitivityOverrideRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetMemorySensitivityOverrideRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetMemorySensitivityOverrideRequest.$_createMessage)
    ..aE<MemorySensitivityTargetKind>(1, _omitFieldNames ? '' : 'targetKind',
        enumValues: MemorySensitivityTargetKind.values)
    ..aOS(2, _omitFieldNames ? '' : 'targetId')
    ..aE<MemorySensitivityDestinationKind>(
        3, _omitFieldNames ? '' : 'destinationKind',
        enumValues: MemorySensitivityDestinationKind.values)
    ..aOS(4, _omitFieldNames ? '' : 'destination')
    ..aOB(5, _omitFieldNames ? '' : 'allowed')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetMemorySensitivityOverrideRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetMemorySensitivityOverrideRequest copyWith(
          void Function(SetMemorySensitivityOverrideRequest) updates) =>
      super.copyWith((message) =>
              updates(message as SetMemorySensitivityOverrideRequest))
          as SetMemorySensitivityOverrideRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetMemorySensitivityOverrideRequest() / SetMemorySensitivityOverrideRequest.new instead')
  static SetMemorySensitivityOverrideRequest create() =>
      SetMemorySensitivityOverrideRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SetMemorySensitivityOverrideRequest._();
  @$core.override
  SetMemorySensitivityOverrideRequest createEmptyInstance() =>
      SetMemorySensitivityOverrideRequest._();
  @$core.pragma('dart2js:noInline')
  static SetMemorySensitivityOverrideRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              SetMemorySensitivityOverrideRequest>(
          SetMemorySensitivityOverrideRequest.$_createMessage);
  static SetMemorySensitivityOverrideRequest? _defaultInstance;

  @$pb.TagNumber(1)
  MemorySensitivityTargetKind get targetKind => $_getN(0);
  @$pb.TagNumber(1)
  set targetKind(MemorySensitivityTargetKind value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasTargetKind() => $_has(0);
  @$pb.TagNumber(1)
  void clearTargetKind() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get targetId => $_getSZ(1);
  @$pb.TagNumber(2)
  set targetId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTargetId() => $_has(1);
  @$pb.TagNumber(2)
  void clearTargetId() => $_clearField(2);

  @$pb.TagNumber(3)
  MemorySensitivityDestinationKind get destinationKind => $_getN(2);
  @$pb.TagNumber(3)
  set destinationKind(MemorySensitivityDestinationKind value) =>
      $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasDestinationKind() => $_has(2);
  @$pb.TagNumber(3)
  void clearDestinationKind() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get destination => $_getSZ(3);
  @$pb.TagNumber(4)
  set destination($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasDestination() => $_has(3);
  @$pb.TagNumber(4)
  void clearDestination() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get allowed => $_getBF(4);
  @$pb.TagNumber(5)
  set allowed($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAllowed() => $_has(4);
  @$pb.TagNumber(5)
  void clearAllowed() => $_clearField(5);
}

class DeleteMemorySensitivityOverrideRequest extends $pb.GeneratedMessage {
  factory DeleteMemorySensitivityOverrideRequest({
    $core.String? overrideId,
  }) {
    final result = DeleteMemorySensitivityOverrideRequest._();
    if (overrideId != null) result.overrideId = overrideId;
    return result;
  }

  DeleteMemorySensitivityOverrideRequest._();

  factory DeleteMemorySensitivityOverrideRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteMemorySensitivityOverrideRequest()..mergeFromBuffer(data, registry);
  factory DeleteMemorySensitivityOverrideRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteMemorySensitivityOverrideRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteMemorySensitivityOverrideRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance:
          DeleteMemorySensitivityOverrideRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'overrideId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteMemorySensitivityOverrideRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteMemorySensitivityOverrideRequest copyWith(
          void Function(DeleteMemorySensitivityOverrideRequest) updates) =>
      super.copyWith((message) =>
              updates(message as DeleteMemorySensitivityOverrideRequest))
          as DeleteMemorySensitivityOverrideRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteMemorySensitivityOverrideRequest() / DeleteMemorySensitivityOverrideRequest.new instead')
  static DeleteMemorySensitivityOverrideRequest create() =>
      DeleteMemorySensitivityOverrideRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      DeleteMemorySensitivityOverrideRequest._();
  @$core.override
  DeleteMemorySensitivityOverrideRequest createEmptyInstance() =>
      DeleteMemorySensitivityOverrideRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteMemorySensitivityOverrideRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              DeleteMemorySensitivityOverrideRequest>(
          DeleteMemorySensitivityOverrideRequest.$_createMessage);
  static DeleteMemorySensitivityOverrideRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get overrideId => $_getSZ(0);
  @$pb.TagNumber(1)
  set overrideId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasOverrideId() => $_has(0);
  @$pb.TagNumber(1)
  void clearOverrideId() => $_clearField(1);
}

class DeleteMemorySensitivityOverrideResponse extends $pb.GeneratedMessage {
  factory DeleteMemorySensitivityOverrideResponse({
    $core.bool? deleted,
  }) {
    final result = DeleteMemorySensitivityOverrideResponse._();
    if (deleted != null) result.deleted = deleted;
    return result;
  }

  DeleteMemorySensitivityOverrideResponse._();

  factory DeleteMemorySensitivityOverrideResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteMemorySensitivityOverrideResponse()
        ..mergeFromBuffer(data, registry);
  factory DeleteMemorySensitivityOverrideResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteMemorySensitivityOverrideResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteMemorySensitivityOverrideResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance:
          DeleteMemorySensitivityOverrideResponse.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'deleted')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteMemorySensitivityOverrideResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteMemorySensitivityOverrideResponse copyWith(
          void Function(DeleteMemorySensitivityOverrideResponse) updates) =>
      super.copyWith((message) =>
              updates(message as DeleteMemorySensitivityOverrideResponse))
          as DeleteMemorySensitivityOverrideResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteMemorySensitivityOverrideResponse() / DeleteMemorySensitivityOverrideResponse.new instead')
  static DeleteMemorySensitivityOverrideResponse create() =>
      DeleteMemorySensitivityOverrideResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      DeleteMemorySensitivityOverrideResponse._();
  @$core.override
  DeleteMemorySensitivityOverrideResponse createEmptyInstance() =>
      DeleteMemorySensitivityOverrideResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteMemorySensitivityOverrideResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              DeleteMemorySensitivityOverrideResponse>(
          DeleteMemorySensitivityOverrideResponse.$_createMessage);
  static DeleteMemorySensitivityOverrideResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get deleted => $_getBF(0);
  @$pb.TagNumber(1)
  set deleted($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasDeleted() => $_has(0);
  @$pb.TagNumber(1)
  void clearDeleted() => $_clearField(1);
}

class SetMemoryAutoExtractEnabledRequest extends $pb.GeneratedMessage {
  factory SetMemoryAutoExtractEnabledRequest({
    $core.bool? enabled,
  }) {
    final result = SetMemoryAutoExtractEnabledRequest._();
    if (enabled != null) result.enabled = enabled;
    return result;
  }

  SetMemoryAutoExtractEnabledRequest._();

  factory SetMemoryAutoExtractEnabledRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetMemoryAutoExtractEnabledRequest()..mergeFromBuffer(data, registry);
  factory SetMemoryAutoExtractEnabledRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetMemoryAutoExtractEnabledRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetMemoryAutoExtractEnabledRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetMemoryAutoExtractEnabledRequest.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'enabled')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetMemoryAutoExtractEnabledRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetMemoryAutoExtractEnabledRequest copyWith(
          void Function(SetMemoryAutoExtractEnabledRequest) updates) =>
      super.copyWith((message) =>
              updates(message as SetMemoryAutoExtractEnabledRequest))
          as SetMemoryAutoExtractEnabledRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetMemoryAutoExtractEnabledRequest() / SetMemoryAutoExtractEnabledRequest.new instead')
  static SetMemoryAutoExtractEnabledRequest create() =>
      SetMemoryAutoExtractEnabledRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SetMemoryAutoExtractEnabledRequest._();
  @$core.override
  SetMemoryAutoExtractEnabledRequest createEmptyInstance() =>
      SetMemoryAutoExtractEnabledRequest._();
  @$core.pragma('dart2js:noInline')
  static SetMemoryAutoExtractEnabledRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetMemoryAutoExtractEnabledRequest>(
          SetMemoryAutoExtractEnabledRequest.$_createMessage);
  static SetMemoryAutoExtractEnabledRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get enabled => $_getBF(0);
  @$pb.TagNumber(1)
  set enabled($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasEnabled() => $_has(0);
  @$pb.TagNumber(1)
  void clearEnabled() => $_clearField(1);
}

/// One immutable snapshot in a belief's revision and supersession history.
class MemoryNoteRevision extends $pb.GeneratedMessage {
  factory MemoryNoteRevision({
    $core.String? revisionId,
    $core.String? noteId,
    $core.int? revisionNumber,
    MemoryNoteRevisionAction? action,
    $core.String? actorType,
    $core.String? preimageHash,
    $core.String? postimageHash,
    $core.String? content,
    $core.String? parentRevisionId,
    $core.String? supersedesNoteId,
    $core.String? reason,
    $core.Iterable<MemoryProvenance>? provenance,
    $1.Timestamp? createdAt,
  }) {
    final result = MemoryNoteRevision._();
    if (revisionId != null) result.revisionId = revisionId;
    if (noteId != null) result.noteId = noteId;
    if (revisionNumber != null) result.revisionNumber = revisionNumber;
    if (action != null) result.action = action;
    if (actorType != null) result.actorType = actorType;
    if (preimageHash != null) result.preimageHash = preimageHash;
    if (postimageHash != null) result.postimageHash = postimageHash;
    if (content != null) result.content = content;
    if (parentRevisionId != null) result.parentRevisionId = parentRevisionId;
    if (supersedesNoteId != null) result.supersedesNoteId = supersedesNoteId;
    if (reason != null) result.reason = reason;
    if (provenance != null) result.provenance.addAll(provenance);
    if (createdAt != null) result.createdAt = createdAt;
    return result;
  }

  MemoryNoteRevision._();

  factory MemoryNoteRevision.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryNoteRevision()..mergeFromBuffer(data, registry);
  factory MemoryNoteRevision.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryNoteRevision()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MemoryNoteRevision',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: MemoryNoteRevision.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'revisionId')
    ..aOS(2, _omitFieldNames ? '' : 'noteId')
    ..aI(3, _omitFieldNames ? '' : 'revisionNumber')
    ..aE<MemoryNoteRevisionAction>(4, _omitFieldNames ? '' : 'action',
        enumValues: MemoryNoteRevisionAction.values)
    ..aOS(5, _omitFieldNames ? '' : 'actorType')
    ..aOS(6, _omitFieldNames ? '' : 'preimageHash')
    ..aOS(7, _omitFieldNames ? '' : 'postimageHash')
    ..aOS(8, _omitFieldNames ? '' : 'content')
    ..aOS(9, _omitFieldNames ? '' : 'parentRevisionId')
    ..aOS(10, _omitFieldNames ? '' : 'supersedesNoteId')
    ..aOS(11, _omitFieldNames ? '' : 'reason')
    ..pPM<MemoryProvenance>(12, _omitFieldNames ? '' : 'provenance',
        subBuilder: MemoryProvenance.$_createMessage)
    ..aOM<$1.Timestamp>(13, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryNoteRevision clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryNoteRevision copyWith(void Function(MemoryNoteRevision) updates) =>
      super.copyWith((message) => updates(message as MemoryNoteRevision))
          as MemoryNoteRevision;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use MemoryNoteRevision() / MemoryNoteRevision.new instead')
  static MemoryNoteRevision create() => MemoryNoteRevision._();
  static $pb.GeneratedMessage $_createMessage() => MemoryNoteRevision._();
  @$core.override
  MemoryNoteRevision createEmptyInstance() => MemoryNoteRevision._();
  @$core.pragma('dart2js:noInline')
  static MemoryNoteRevision getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<MemoryNoteRevision>(
          MemoryNoteRevision.$_createMessage);
  static MemoryNoteRevision? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get revisionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set revisionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRevisionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRevisionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get noteId => $_getSZ(1);
  @$pb.TagNumber(2)
  set noteId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasNoteId() => $_has(1);
  @$pb.TagNumber(2)
  void clearNoteId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get revisionNumber => $_getIZ(2);
  @$pb.TagNumber(3)
  set revisionNumber($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRevisionNumber() => $_has(2);
  @$pb.TagNumber(3)
  void clearRevisionNumber() => $_clearField(3);

  @$pb.TagNumber(4)
  MemoryNoteRevisionAction get action => $_getN(3);
  @$pb.TagNumber(4)
  set action(MemoryNoteRevisionAction value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasAction() => $_has(3);
  @$pb.TagNumber(4)
  void clearAction() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get actorType => $_getSZ(4);
  @$pb.TagNumber(5)
  set actorType($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasActorType() => $_has(4);
  @$pb.TagNumber(5)
  void clearActorType() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get preimageHash => $_getSZ(5);
  @$pb.TagNumber(6)
  set preimageHash($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasPreimageHash() => $_has(5);
  @$pb.TagNumber(6)
  void clearPreimageHash() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get postimageHash => $_getSZ(6);
  @$pb.TagNumber(7)
  set postimageHash($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasPostimageHash() => $_has(6);
  @$pb.TagNumber(7)
  void clearPostimageHash() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get content => $_getSZ(7);
  @$pb.TagNumber(8)
  set content($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasContent() => $_has(7);
  @$pb.TagNumber(8)
  void clearContent() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get parentRevisionId => $_getSZ(8);
  @$pb.TagNumber(9)
  set parentRevisionId($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasParentRevisionId() => $_has(8);
  @$pb.TagNumber(9)
  void clearParentRevisionId() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get supersedesNoteId => $_getSZ(9);
  @$pb.TagNumber(10)
  set supersedesNoteId($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasSupersedesNoteId() => $_has(9);
  @$pb.TagNumber(10)
  void clearSupersedesNoteId() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.String get reason => $_getSZ(10);
  @$pb.TagNumber(11)
  set reason($core.String value) => $_setString(10, value);
  @$pb.TagNumber(11)
  $core.bool hasReason() => $_has(10);
  @$pb.TagNumber(11)
  void clearReason() => $_clearField(11);

  @$pb.TagNumber(12)
  $pb.PbList<MemoryProvenance> get provenance => $_getList(11);

  @$pb.TagNumber(13)
  $1.Timestamp get createdAt => $_getN(12);
  @$pb.TagNumber(13)
  set createdAt($1.Timestamp value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasCreatedAt() => $_has(12);
  @$pb.TagNumber(13)
  void clearCreatedAt() => $_clearField(13);
  @$pb.TagNumber(13)
  $1.Timestamp ensureCreatedAt() => $_ensure(12);
}

class ListMemoryNoteRevisionsRequest extends $pb.GeneratedMessage {
  factory ListMemoryNoteRevisionsRequest({
    $core.String? noteId,
    $core.int? limit,
  }) {
    final result = ListMemoryNoteRevisionsRequest._();
    if (noteId != null) result.noteId = noteId;
    if (limit != null) result.limit = limit;
    return result;
  }

  ListMemoryNoteRevisionsRequest._();

  factory ListMemoryNoteRevisionsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryNoteRevisionsRequest()..mergeFromBuffer(data, registry);
  factory ListMemoryNoteRevisionsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryNoteRevisionsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListMemoryNoteRevisionsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListMemoryNoteRevisionsRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'noteId')
    ..aI(2, _omitFieldNames ? '' : 'limit')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryNoteRevisionsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryNoteRevisionsRequest copyWith(
          void Function(ListMemoryNoteRevisionsRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListMemoryNoteRevisionsRequest))
          as ListMemoryNoteRevisionsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListMemoryNoteRevisionsRequest() / ListMemoryNoteRevisionsRequest.new instead')
  static ListMemoryNoteRevisionsRequest create() =>
      ListMemoryNoteRevisionsRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListMemoryNoteRevisionsRequest._();
  @$core.override
  ListMemoryNoteRevisionsRequest createEmptyInstance() =>
      ListMemoryNoteRevisionsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListMemoryNoteRevisionsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListMemoryNoteRevisionsRequest>(
          ListMemoryNoteRevisionsRequest.$_createMessage);
  static ListMemoryNoteRevisionsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get noteId => $_getSZ(0);
  @$pb.TagNumber(1)
  set noteId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasNoteId() => $_has(0);
  @$pb.TagNumber(1)
  void clearNoteId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.int get limit => $_getIZ(1);
  @$pb.TagNumber(2)
  set limit($core.int value) => $_setSignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLimit() => $_has(1);
  @$pb.TagNumber(2)
  void clearLimit() => $_clearField(2);
}

class ListMemoryNoteRevisionsResponse extends $pb.GeneratedMessage {
  factory ListMemoryNoteRevisionsResponse({
    $core.Iterable<MemoryNoteRevision>? revisions,
    $core.String? currentRevisionId,
  }) {
    final result = ListMemoryNoteRevisionsResponse._();
    if (revisions != null) result.revisions.addAll(revisions);
    if (currentRevisionId != null) result.currentRevisionId = currentRevisionId;
    return result;
  }

  ListMemoryNoteRevisionsResponse._();

  factory ListMemoryNoteRevisionsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryNoteRevisionsResponse()..mergeFromBuffer(data, registry);
  factory ListMemoryNoteRevisionsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryNoteRevisionsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListMemoryNoteRevisionsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListMemoryNoteRevisionsResponse.$_createMessage)
    ..pPM<MemoryNoteRevision>(1, _omitFieldNames ? '' : 'revisions',
        subBuilder: MemoryNoteRevision.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'currentRevisionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryNoteRevisionsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryNoteRevisionsResponse copyWith(
          void Function(ListMemoryNoteRevisionsResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListMemoryNoteRevisionsResponse))
          as ListMemoryNoteRevisionsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListMemoryNoteRevisionsResponse() / ListMemoryNoteRevisionsResponse.new instead')
  static ListMemoryNoteRevisionsResponse create() =>
      ListMemoryNoteRevisionsResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListMemoryNoteRevisionsResponse._();
  @$core.override
  ListMemoryNoteRevisionsResponse createEmptyInstance() =>
      ListMemoryNoteRevisionsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListMemoryNoteRevisionsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListMemoryNoteRevisionsResponse>(
          ListMemoryNoteRevisionsResponse.$_createMessage);
  static ListMemoryNoteRevisionsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<MemoryNoteRevision> get revisions => $_getList(0);

  @$pb.TagNumber(2)
  $core.String get currentRevisionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set currentRevisionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCurrentRevisionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearCurrentRevisionId() => $_clearField(2);
}

class SupersedeMemoryNoteRequest extends $pb.GeneratedMessage {
  factory SupersedeMemoryNoteRequest({
    $core.String? noteId,
    $core.String? expectedContentHash,
    $core.String? newContent,
    $core.String? reason,
    $core.String? candidateId,
    $core.String? expectedCandidateHash,
    $core.String? supersedesNoteId,
  }) {
    final result = SupersedeMemoryNoteRequest._();
    if (noteId != null) result.noteId = noteId;
    if (expectedContentHash != null)
      result.expectedContentHash = expectedContentHash;
    if (newContent != null) result.newContent = newContent;
    if (reason != null) result.reason = reason;
    if (candidateId != null) result.candidateId = candidateId;
    if (expectedCandidateHash != null)
      result.expectedCandidateHash = expectedCandidateHash;
    if (supersedesNoteId != null) result.supersedesNoteId = supersedesNoteId;
    return result;
  }

  SupersedeMemoryNoteRequest._();

  factory SupersedeMemoryNoteRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SupersedeMemoryNoteRequest()..mergeFromBuffer(data, registry);
  factory SupersedeMemoryNoteRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SupersedeMemoryNoteRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SupersedeMemoryNoteRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SupersedeMemoryNoteRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'noteId')
    ..aOS(2, _omitFieldNames ? '' : 'expectedContentHash')
    ..aOS(3, _omitFieldNames ? '' : 'newContent')
    ..aOS(4, _omitFieldNames ? '' : 'reason')
    ..aOS(5, _omitFieldNames ? '' : 'candidateId')
    ..aOS(6, _omitFieldNames ? '' : 'expectedCandidateHash')
    ..aOS(7, _omitFieldNames ? '' : 'supersedesNoteId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SupersedeMemoryNoteRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SupersedeMemoryNoteRequest copyWith(
          void Function(SupersedeMemoryNoteRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SupersedeMemoryNoteRequest))
          as SupersedeMemoryNoteRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SupersedeMemoryNoteRequest() / SupersedeMemoryNoteRequest.new instead')
  static SupersedeMemoryNoteRequest create() => SupersedeMemoryNoteRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SupersedeMemoryNoteRequest._();
  @$core.override
  SupersedeMemoryNoteRequest createEmptyInstance() =>
      SupersedeMemoryNoteRequest._();
  @$core.pragma('dart2js:noInline')
  static SupersedeMemoryNoteRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SupersedeMemoryNoteRequest>(
          SupersedeMemoryNoteRequest.$_createMessage);
  static SupersedeMemoryNoteRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get noteId => $_getSZ(0);
  @$pb.TagNumber(1)
  set noteId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasNoteId() => $_has(0);
  @$pb.TagNumber(1)
  void clearNoteId() => $_clearField(1);

  /// Compare-and-set against MemoryNote.content_hash as currently shown.
  @$pb.TagNumber(2)
  $core.String get expectedContentHash => $_getSZ(1);
  @$pb.TagNumber(2)
  set expectedContentHash($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasExpectedContentHash() => $_has(1);
  @$pb.TagNumber(2)
  void clearExpectedContentHash() => $_clearField(2);

  /// Replacement belief body prose. Required unless candidate_id is set.
  @$pb.TagNumber(3)
  $core.String get newContent => $_getSZ(2);
  @$pb.TagNumber(3)
  set newContent($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasNewContent() => $_has(2);
  @$pb.TagNumber(3)
  void clearNewContent() => $_clearField(3);

  /// Optional explanation recorded on the new immutable revision.
  @$pb.TagNumber(4)
  $core.String get reason => $_getSZ(3);
  @$pb.TagNumber(4)
  set reason($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasReason() => $_has(3);
  @$pb.TagNumber(4)
  void clearReason() => $_clearField(4);

  /// Optional pending belief candidate whose claim replaces this belief.
  @$pb.TagNumber(5)
  $core.String get candidateId => $_getSZ(4);
  @$pb.TagNumber(5)
  set candidateId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasCandidateId() => $_has(4);
  @$pb.TagNumber(5)
  void clearCandidateId() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get expectedCandidateHash => $_getSZ(5);
  @$pb.TagNumber(6)
  set expectedCandidateHash($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasExpectedCandidateHash() => $_has(5);
  @$pb.TagNumber(6)
  void clearExpectedCandidateHash() => $_clearField(6);

  /// Optional ID of another active belief that this note supersedes.
  @$pb.TagNumber(7)
  $core.String get supersedesNoteId => $_getSZ(6);
  @$pb.TagNumber(7)
  set supersedesNoteId($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasSupersedesNoteId() => $_has(6);
  @$pb.TagNumber(7)
  void clearSupersedesNoteId() => $_clearField(7);
}

class SupersedeMemoryNoteResponse extends $pb.GeneratedMessage {
  factory SupersedeMemoryNoteResponse({
    MemoryNote? note,
    MemoryNoteRevision? revision,
  }) {
    final result = SupersedeMemoryNoteResponse._();
    if (note != null) result.note = note;
    if (revision != null) result.revision = revision;
    return result;
  }

  SupersedeMemoryNoteResponse._();

  factory SupersedeMemoryNoteResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SupersedeMemoryNoteResponse()..mergeFromBuffer(data, registry);
  factory SupersedeMemoryNoteResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SupersedeMemoryNoteResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SupersedeMemoryNoteResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SupersedeMemoryNoteResponse.$_createMessage)
    ..aOM<MemoryNote>(1, _omitFieldNames ? '' : 'note',
        subBuilder: MemoryNote.$_createMessage)
    ..aOM<MemoryNoteRevision>(2, _omitFieldNames ? '' : 'revision',
        subBuilder: MemoryNoteRevision.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SupersedeMemoryNoteResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SupersedeMemoryNoteResponse copyWith(
          void Function(SupersedeMemoryNoteResponse) updates) =>
      super.copyWith(
              (message) => updates(message as SupersedeMemoryNoteResponse))
          as SupersedeMemoryNoteResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SupersedeMemoryNoteResponse() / SupersedeMemoryNoteResponse.new instead')
  static SupersedeMemoryNoteResponse create() =>
      SupersedeMemoryNoteResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      SupersedeMemoryNoteResponse._();
  @$core.override
  SupersedeMemoryNoteResponse createEmptyInstance() =>
      SupersedeMemoryNoteResponse._();
  @$core.pragma('dart2js:noInline')
  static SupersedeMemoryNoteResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SupersedeMemoryNoteResponse>(
          SupersedeMemoryNoteResponse.$_createMessage);
  static SupersedeMemoryNoteResponse? _defaultInstance;

  @$pb.TagNumber(1)
  MemoryNote get note => $_getN(0);
  @$pb.TagNumber(1)
  set note(MemoryNote value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasNote() => $_has(0);
  @$pb.TagNumber(1)
  void clearNote() => $_clearField(1);
  @$pb.TagNumber(1)
  MemoryNote ensureNote() => $_ensure(0);

  @$pb.TagNumber(2)
  MemoryNoteRevision get revision => $_getN(1);
  @$pb.TagNumber(2)
  set revision(MemoryNoteRevision value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasRevision() => $_has(1);
  @$pb.TagNumber(2)
  void clearRevision() => $_clearField(2);
  @$pb.TagNumber(2)
  MemoryNoteRevision ensureRevision() => $_ensure(1);
}

class RevertMemoryNoteRevisionRequest extends $pb.GeneratedMessage {
  factory RevertMemoryNoteRevisionRequest({
    $core.String? noteId,
    $core.String? targetRevisionId,
    $core.String? expectedContentHash,
    $core.String? reason,
  }) {
    final result = RevertMemoryNoteRevisionRequest._();
    if (noteId != null) result.noteId = noteId;
    if (targetRevisionId != null) result.targetRevisionId = targetRevisionId;
    if (expectedContentHash != null)
      result.expectedContentHash = expectedContentHash;
    if (reason != null) result.reason = reason;
    return result;
  }

  RevertMemoryNoteRevisionRequest._();

  factory RevertMemoryNoteRevisionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevertMemoryNoteRevisionRequest()..mergeFromBuffer(data, registry);
  factory RevertMemoryNoteRevisionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevertMemoryNoteRevisionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevertMemoryNoteRevisionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RevertMemoryNoteRevisionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'noteId')
    ..aOS(2, _omitFieldNames ? '' : 'targetRevisionId')
    ..aOS(3, _omitFieldNames ? '' : 'expectedContentHash')
    ..aOS(4, _omitFieldNames ? '' : 'reason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevertMemoryNoteRevisionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevertMemoryNoteRevisionRequest copyWith(
          void Function(RevertMemoryNoteRevisionRequest) updates) =>
      super.copyWith(
              (message) => updates(message as RevertMemoryNoteRevisionRequest))
          as RevertMemoryNoteRevisionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RevertMemoryNoteRevisionRequest() / RevertMemoryNoteRevisionRequest.new instead')
  static RevertMemoryNoteRevisionRequest create() =>
      RevertMemoryNoteRevisionRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RevertMemoryNoteRevisionRequest._();
  @$core.override
  RevertMemoryNoteRevisionRequest createEmptyInstance() =>
      RevertMemoryNoteRevisionRequest._();
  @$core.pragma('dart2js:noInline')
  static RevertMemoryNoteRevisionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RevertMemoryNoteRevisionRequest>(
          RevertMemoryNoteRevisionRequest.$_createMessage);
  static RevertMemoryNoteRevisionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get noteId => $_getSZ(0);
  @$pb.TagNumber(1)
  set noteId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasNoteId() => $_has(0);
  @$pb.TagNumber(1)
  void clearNoteId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get targetRevisionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set targetRevisionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTargetRevisionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearTargetRevisionId() => $_clearField(2);

  /// Compare-and-set against MemoryNote.content_hash as currently shown.
  @$pb.TagNumber(3)
  $core.String get expectedContentHash => $_getSZ(2);
  @$pb.TagNumber(3)
  set expectedContentHash($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasExpectedContentHash() => $_has(2);
  @$pb.TagNumber(3)
  void clearExpectedContentHash() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get reason => $_getSZ(3);
  @$pb.TagNumber(4)
  set reason($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasReason() => $_has(3);
  @$pb.TagNumber(4)
  void clearReason() => $_clearField(4);
}

class RevertMemoryNoteRevisionResponse extends $pb.GeneratedMessage {
  factory RevertMemoryNoteRevisionResponse({
    MemoryNote? note,
    MemoryNoteRevision? revision,
  }) {
    final result = RevertMemoryNoteRevisionResponse._();
    if (note != null) result.note = note;
    if (revision != null) result.revision = revision;
    return result;
  }

  RevertMemoryNoteRevisionResponse._();

  factory RevertMemoryNoteRevisionResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevertMemoryNoteRevisionResponse()..mergeFromBuffer(data, registry);
  factory RevertMemoryNoteRevisionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevertMemoryNoteRevisionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevertMemoryNoteRevisionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RevertMemoryNoteRevisionResponse.$_createMessage)
    ..aOM<MemoryNote>(1, _omitFieldNames ? '' : 'note',
        subBuilder: MemoryNote.$_createMessage)
    ..aOM<MemoryNoteRevision>(2, _omitFieldNames ? '' : 'revision',
        subBuilder: MemoryNoteRevision.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevertMemoryNoteRevisionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevertMemoryNoteRevisionResponse copyWith(
          void Function(RevertMemoryNoteRevisionResponse) updates) =>
      super.copyWith(
              (message) => updates(message as RevertMemoryNoteRevisionResponse))
          as RevertMemoryNoteRevisionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RevertMemoryNoteRevisionResponse() / RevertMemoryNoteRevisionResponse.new instead')
  static RevertMemoryNoteRevisionResponse create() =>
      RevertMemoryNoteRevisionResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      RevertMemoryNoteRevisionResponse._();
  @$core.override
  RevertMemoryNoteRevisionResponse createEmptyInstance() =>
      RevertMemoryNoteRevisionResponse._();
  @$core.pragma('dart2js:noInline')
  static RevertMemoryNoteRevisionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RevertMemoryNoteRevisionResponse>(
          RevertMemoryNoteRevisionResponse.$_createMessage);
  static RevertMemoryNoteRevisionResponse? _defaultInstance;

  @$pb.TagNumber(1)
  MemoryNote get note => $_getN(0);
  @$pb.TagNumber(1)
  set note(MemoryNote value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasNote() => $_has(0);
  @$pb.TagNumber(1)
  void clearNote() => $_clearField(1);
  @$pb.TagNumber(1)
  MemoryNote ensureNote() => $_ensure(0);

  @$pb.TagNumber(2)
  MemoryNoteRevision get revision => $_getN(1);
  @$pb.TagNumber(2)
  set revision(MemoryNoteRevision value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasRevision() => $_has(1);
  @$pb.TagNumber(2)
  void clearRevision() => $_clearField(2);
  @$pb.TagNumber(2)
  MemoryNoteRevision ensureRevision() => $_ensure(1);
}

class DeleteMemoryNoteRequest extends $pb.GeneratedMessage {
  factory DeleteMemoryNoteRequest({
    $core.String? noteId,
    $core.String? expectedContentHash,
  }) {
    final result = DeleteMemoryNoteRequest._();
    if (noteId != null) result.noteId = noteId;
    if (expectedContentHash != null)
      result.expectedContentHash = expectedContentHash;
    return result;
  }

  DeleteMemoryNoteRequest._();

  factory DeleteMemoryNoteRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteMemoryNoteRequest()..mergeFromBuffer(data, registry);
  factory DeleteMemoryNoteRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteMemoryNoteRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteMemoryNoteRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteMemoryNoteRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'noteId')
    ..aOS(2, _omitFieldNames ? '' : 'expectedContentHash')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteMemoryNoteRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteMemoryNoteRequest copyWith(
          void Function(DeleteMemoryNoteRequest) updates) =>
      super.copyWith((message) => updates(message as DeleteMemoryNoteRequest))
          as DeleteMemoryNoteRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteMemoryNoteRequest() / DeleteMemoryNoteRequest.new instead')
  static DeleteMemoryNoteRequest create() => DeleteMemoryNoteRequest._();
  static $pb.GeneratedMessage $_createMessage() => DeleteMemoryNoteRequest._();
  @$core.override
  DeleteMemoryNoteRequest createEmptyInstance() => DeleteMemoryNoteRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteMemoryNoteRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteMemoryNoteRequest>(
          DeleteMemoryNoteRequest.$_createMessage);
  static DeleteMemoryNoteRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get noteId => $_getSZ(0);
  @$pb.TagNumber(1)
  set noteId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasNoteId() => $_has(0);
  @$pb.TagNumber(1)
  void clearNoteId() => $_clearField(1);

  /// Compare-and-set against MemoryNote.content_hash as currently shown.
  @$pb.TagNumber(2)
  $core.String get expectedContentHash => $_getSZ(1);
  @$pb.TagNumber(2)
  set expectedContentHash($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasExpectedContentHash() => $_has(1);
  @$pb.TagNumber(2)
  void clearExpectedContentHash() => $_clearField(2);
}

class DeleteMemoryNoteResponse extends $pb.GeneratedMessage {
  factory DeleteMemoryNoteResponse({
    $core.String? noteId,
    $core.bool? deleted,
  }) {
    final result = DeleteMemoryNoteResponse._();
    if (noteId != null) result.noteId = noteId;
    if (deleted != null) result.deleted = deleted;
    return result;
  }

  DeleteMemoryNoteResponse._();

  factory DeleteMemoryNoteResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteMemoryNoteResponse()..mergeFromBuffer(data, registry);
  factory DeleteMemoryNoteResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteMemoryNoteResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteMemoryNoteResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteMemoryNoteResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'noteId')
    ..aOB(2, _omitFieldNames ? '' : 'deleted')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteMemoryNoteResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteMemoryNoteResponse copyWith(
          void Function(DeleteMemoryNoteResponse) updates) =>
      super.copyWith((message) => updates(message as DeleteMemoryNoteResponse))
          as DeleteMemoryNoteResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteMemoryNoteResponse() / DeleteMemoryNoteResponse.new instead')
  static DeleteMemoryNoteResponse create() => DeleteMemoryNoteResponse._();
  static $pb.GeneratedMessage $_createMessage() => DeleteMemoryNoteResponse._();
  @$core.override
  DeleteMemoryNoteResponse createEmptyInstance() =>
      DeleteMemoryNoteResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteMemoryNoteResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteMemoryNoteResponse>(
          DeleteMemoryNoteResponse.$_createMessage);
  static DeleteMemoryNoteResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get noteId => $_getSZ(0);
  @$pb.TagNumber(1)
  set noteId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasNoteId() => $_has(0);
  @$pb.TagNumber(1)
  void clearNoteId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get deleted => $_getBF(1);
  @$pb.TagNumber(2)
  set deleted($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDeleted() => $_has(1);
  @$pb.TagNumber(2)
  void clearDeleted() => $_clearField(2);
}

/// One content-free memory lifecycle trace event (MEM-012).
/// Never carries private memory prose, message bodies, queries, or tool text.
class MemoryTrace extends $pb.GeneratedMessage {
  factory MemoryTrace({
    $core.String? traceId,
    $core.String? sessionId,
    $core.String? runId,
    MemoryTraceEventKind? eventKind,
    MemoryTraceSourceKind? sourceKind,
    $core.String? reason,
    MemoryTraceScoreBucket? scoreBucket,
    $core.int? rank,
    $core.String? noteId,
    $core.String? candidateId,
    $core.String? revisionId,
    $core.String? messageId,
    $core.String? toolEvidenceId,
    $core.String? targetTier,
    $3.MemorySensitivity? sensitivity,
    $core.String? destinationKind,
    $1.Timestamp? createdAt,
  }) {
    final result = MemoryTrace._();
    if (traceId != null) result.traceId = traceId;
    if (sessionId != null) result.sessionId = sessionId;
    if (runId != null) result.runId = runId;
    if (eventKind != null) result.eventKind = eventKind;
    if (sourceKind != null) result.sourceKind = sourceKind;
    if (reason != null) result.reason = reason;
    if (scoreBucket != null) result.scoreBucket = scoreBucket;
    if (rank != null) result.rank = rank;
    if (noteId != null) result.noteId = noteId;
    if (candidateId != null) result.candidateId = candidateId;
    if (revisionId != null) result.revisionId = revisionId;
    if (messageId != null) result.messageId = messageId;
    if (toolEvidenceId != null) result.toolEvidenceId = toolEvidenceId;
    if (targetTier != null) result.targetTier = targetTier;
    if (sensitivity != null) result.sensitivity = sensitivity;
    if (destinationKind != null) result.destinationKind = destinationKind;
    if (createdAt != null) result.createdAt = createdAt;
    return result;
  }

  MemoryTrace._();

  factory MemoryTrace.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryTrace()..mergeFromBuffer(data, registry);
  factory MemoryTrace.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryTrace()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MemoryTrace',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: MemoryTrace.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'traceId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aOS(3, _omitFieldNames ? '' : 'runId')
    ..aE<MemoryTraceEventKind>(4, _omitFieldNames ? '' : 'eventKind',
        enumValues: MemoryTraceEventKind.values)
    ..aE<MemoryTraceSourceKind>(5, _omitFieldNames ? '' : 'sourceKind',
        enumValues: MemoryTraceSourceKind.values)
    ..aOS(6, _omitFieldNames ? '' : 'reason')
    ..aE<MemoryTraceScoreBucket>(7, _omitFieldNames ? '' : 'scoreBucket',
        enumValues: MemoryTraceScoreBucket.values)
    ..aI(8, _omitFieldNames ? '' : 'rank')
    ..aOS(9, _omitFieldNames ? '' : 'noteId')
    ..aOS(10, _omitFieldNames ? '' : 'candidateId')
    ..aOS(11, _omitFieldNames ? '' : 'revisionId')
    ..aOS(12, _omitFieldNames ? '' : 'messageId')
    ..aOS(13, _omitFieldNames ? '' : 'toolEvidenceId')
    ..aOS(14, _omitFieldNames ? '' : 'targetTier')
    ..aE<$3.MemorySensitivity>(15, _omitFieldNames ? '' : 'sensitivity',
        enumValues: $3.MemorySensitivity.values)
    ..aOS(16, _omitFieldNames ? '' : 'destinationKind')
    ..aOM<$1.Timestamp>(17, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryTrace clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryTrace copyWith(void Function(MemoryTrace) updates) =>
      super.copyWith((message) => updates(message as MemoryTrace))
          as MemoryTrace;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use MemoryTrace() / MemoryTrace.new instead')
  static MemoryTrace create() => MemoryTrace._();
  static $pb.GeneratedMessage $_createMessage() => MemoryTrace._();
  @$core.override
  MemoryTrace createEmptyInstance() => MemoryTrace._();
  @$core.pragma('dart2js:noInline')
  static MemoryTrace getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<MemoryTrace>(
          MemoryTrace.$_createMessage);
  static MemoryTrace? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get traceId => $_getSZ(0);
  @$pb.TagNumber(1)
  set traceId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasTraceId() => $_has(0);
  @$pb.TagNumber(1)
  void clearTraceId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get runId => $_getSZ(2);
  @$pb.TagNumber(3)
  set runId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRunId() => $_has(2);
  @$pb.TagNumber(3)
  void clearRunId() => $_clearField(3);

  @$pb.TagNumber(4)
  MemoryTraceEventKind get eventKind => $_getN(3);
  @$pb.TagNumber(4)
  set eventKind(MemoryTraceEventKind value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasEventKind() => $_has(3);
  @$pb.TagNumber(4)
  void clearEventKind() => $_clearField(4);

  @$pb.TagNumber(5)
  MemoryTraceSourceKind get sourceKind => $_getN(4);
  @$pb.TagNumber(5)
  set sourceKind(MemoryTraceSourceKind value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasSourceKind() => $_has(4);
  @$pb.TagNumber(5)
  void clearSourceKind() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get reason => $_getSZ(5);
  @$pb.TagNumber(6)
  set reason($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasReason() => $_has(5);
  @$pb.TagNumber(6)
  void clearReason() => $_clearField(6);

  @$pb.TagNumber(7)
  MemoryTraceScoreBucket get scoreBucket => $_getN(6);
  @$pb.TagNumber(7)
  set scoreBucket(MemoryTraceScoreBucket value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasScoreBucket() => $_has(6);
  @$pb.TagNumber(7)
  void clearScoreBucket() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.int get rank => $_getIZ(7);
  @$pb.TagNumber(8)
  set rank($core.int value) => $_setSignedInt32(7, value);
  @$pb.TagNumber(8)
  $core.bool hasRank() => $_has(7);
  @$pb.TagNumber(8)
  void clearRank() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get noteId => $_getSZ(8);
  @$pb.TagNumber(9)
  set noteId($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasNoteId() => $_has(8);
  @$pb.TagNumber(9)
  void clearNoteId() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get candidateId => $_getSZ(9);
  @$pb.TagNumber(10)
  set candidateId($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasCandidateId() => $_has(9);
  @$pb.TagNumber(10)
  void clearCandidateId() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.String get revisionId => $_getSZ(10);
  @$pb.TagNumber(11)
  set revisionId($core.String value) => $_setString(10, value);
  @$pb.TagNumber(11)
  $core.bool hasRevisionId() => $_has(10);
  @$pb.TagNumber(11)
  void clearRevisionId() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.String get messageId => $_getSZ(11);
  @$pb.TagNumber(12)
  set messageId($core.String value) => $_setString(11, value);
  @$pb.TagNumber(12)
  $core.bool hasMessageId() => $_has(11);
  @$pb.TagNumber(12)
  void clearMessageId() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.String get toolEvidenceId => $_getSZ(12);
  @$pb.TagNumber(13)
  set toolEvidenceId($core.String value) => $_setString(12, value);
  @$pb.TagNumber(13)
  $core.bool hasToolEvidenceId() => $_has(12);
  @$pb.TagNumber(13)
  void clearToolEvidenceId() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.String get targetTier => $_getSZ(13);
  @$pb.TagNumber(14)
  set targetTier($core.String value) => $_setString(13, value);
  @$pb.TagNumber(14)
  $core.bool hasTargetTier() => $_has(13);
  @$pb.TagNumber(14)
  void clearTargetTier() => $_clearField(14);

  @$pb.TagNumber(15)
  $3.MemorySensitivity get sensitivity => $_getN(14);
  @$pb.TagNumber(15)
  set sensitivity($3.MemorySensitivity value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasSensitivity() => $_has(14);
  @$pb.TagNumber(15)
  void clearSensitivity() => $_clearField(15);

  @$pb.TagNumber(16)
  $core.String get destinationKind => $_getSZ(15);
  @$pb.TagNumber(16)
  set destinationKind($core.String value) => $_setString(15, value);
  @$pb.TagNumber(16)
  $core.bool hasDestinationKind() => $_has(15);
  @$pb.TagNumber(16)
  void clearDestinationKind() => $_clearField(16);

  @$pb.TagNumber(17)
  $1.Timestamp get createdAt => $_getN(16);
  @$pb.TagNumber(17)
  set createdAt($1.Timestamp value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasCreatedAt() => $_has(16);
  @$pb.TagNumber(17)
  void clearCreatedAt() => $_clearField(17);
  @$pb.TagNumber(17)
  $1.Timestamp ensureCreatedAt() => $_ensure(16);
}

class ListMemoryTracesRequest extends $pb.GeneratedMessage {
  factory ListMemoryTracesRequest({
    $core.String? sessionId,
    $core.String? runId,
    $core.String? noteId,
    MemoryTraceEventKind? eventKind,
    $3.PageRequest? page,
  }) {
    final result = ListMemoryTracesRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (runId != null) result.runId = runId;
    if (noteId != null) result.noteId = noteId;
    if (eventKind != null) result.eventKind = eventKind;
    if (page != null) result.page = page;
    return result;
  }

  ListMemoryTracesRequest._();

  factory ListMemoryTracesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryTracesRequest()..mergeFromBuffer(data, registry);
  factory ListMemoryTracesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryTracesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListMemoryTracesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListMemoryTracesRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'runId')
    ..aOS(3, _omitFieldNames ? '' : 'noteId')
    ..aE<MemoryTraceEventKind>(4, _omitFieldNames ? '' : 'eventKind',
        enumValues: MemoryTraceEventKind.values)
    ..aOM<$3.PageRequest>(5, _omitFieldNames ? '' : 'page',
        subBuilder: $3.PageRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryTracesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryTracesRequest copyWith(
          void Function(ListMemoryTracesRequest) updates) =>
      super.copyWith((message) => updates(message as ListMemoryTracesRequest))
          as ListMemoryTracesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListMemoryTracesRequest() / ListMemoryTracesRequest.new instead')
  static ListMemoryTracesRequest create() => ListMemoryTracesRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListMemoryTracesRequest._();
  @$core.override
  ListMemoryTracesRequest createEmptyInstance() => ListMemoryTracesRequest._();
  @$core.pragma('dart2js:noInline')
  static ListMemoryTracesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListMemoryTracesRequest>(
          ListMemoryTracesRequest.$_createMessage);
  static ListMemoryTracesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get runId => $_getSZ(1);
  @$pb.TagNumber(2)
  set runId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRunId() => $_has(1);
  @$pb.TagNumber(2)
  void clearRunId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get noteId => $_getSZ(2);
  @$pb.TagNumber(3)
  set noteId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasNoteId() => $_has(2);
  @$pb.TagNumber(3)
  void clearNoteId() => $_clearField(3);

  @$pb.TagNumber(4)
  MemoryTraceEventKind get eventKind => $_getN(3);
  @$pb.TagNumber(4)
  set eventKind(MemoryTraceEventKind value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasEventKind() => $_has(3);
  @$pb.TagNumber(4)
  void clearEventKind() => $_clearField(4);

  @$pb.TagNumber(5)
  $3.PageRequest get page => $_getN(4);
  @$pb.TagNumber(5)
  set page($3.PageRequest value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasPage() => $_has(4);
  @$pb.TagNumber(5)
  void clearPage() => $_clearField(5);
  @$pb.TagNumber(5)
  $3.PageRequest ensurePage() => $_ensure(4);
}

class ListMemoryTracesResponse extends $pb.GeneratedMessage {
  factory ListMemoryTracesResponse({
    $core.Iterable<MemoryTrace>? traces,
    $3.PageResponse? page,
  }) {
    final result = ListMemoryTracesResponse._();
    if (traces != null) result.traces.addAll(traces);
    if (page != null) result.page = page;
    return result;
  }

  ListMemoryTracesResponse._();

  factory ListMemoryTracesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryTracesResponse()..mergeFromBuffer(data, registry);
  factory ListMemoryTracesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListMemoryTracesResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListMemoryTracesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListMemoryTracesResponse.$_createMessage)
    ..pPM<MemoryTrace>(1, _omitFieldNames ? '' : 'traces',
        subBuilder: MemoryTrace.$_createMessage)
    ..aOM<$3.PageResponse>(2, _omitFieldNames ? '' : 'page',
        subBuilder: $3.PageResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryTracesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListMemoryTracesResponse copyWith(
          void Function(ListMemoryTracesResponse) updates) =>
      super.copyWith((message) => updates(message as ListMemoryTracesResponse))
          as ListMemoryTracesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListMemoryTracesResponse() / ListMemoryTracesResponse.new instead')
  static ListMemoryTracesResponse create() => ListMemoryTracesResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListMemoryTracesResponse._();
  @$core.override
  ListMemoryTracesResponse createEmptyInstance() =>
      ListMemoryTracesResponse._();
  @$core.pragma('dart2js:noInline')
  static ListMemoryTracesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListMemoryTracesResponse>(
          ListMemoryTracesResponse.$_createMessage);
  static ListMemoryTracesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<MemoryTrace> get traces => $_getList(0);

  @$pb.TagNumber(2)
  $3.PageResponse get page => $_getN(1);
  @$pb.TagNumber(2)
  set page($3.PageResponse value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPage() => $_has(1);
  @$pb.TagNumber(2)
  void clearPage() => $_clearField(2);
  @$pb.TagNumber(2)
  $3.PageResponse ensurePage() => $_ensure(1);
}

/// One content-free trace entry reported by the runtime after prompt assembly.
class MemoryTraceInput extends $pb.GeneratedMessage {
  factory MemoryTraceInput({
    MemoryTraceEventKind? eventKind,
    MemoryTraceSourceKind? sourceKind,
    $core.String? reason,
    MemoryTraceScoreBucket? scoreBucket,
    $core.int? rank,
    $core.String? messageId,
    $core.String? toolEvidenceId,
    $core.String? targetTier,
  }) {
    final result = MemoryTraceInput._();
    if (eventKind != null) result.eventKind = eventKind;
    if (sourceKind != null) result.sourceKind = sourceKind;
    if (reason != null) result.reason = reason;
    if (scoreBucket != null) result.scoreBucket = scoreBucket;
    if (rank != null) result.rank = rank;
    if (messageId != null) result.messageId = messageId;
    if (toolEvidenceId != null) result.toolEvidenceId = toolEvidenceId;
    if (targetTier != null) result.targetTier = targetTier;
    return result;
  }

  MemoryTraceInput._();

  factory MemoryTraceInput.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryTraceInput()..mergeFromBuffer(data, registry);
  factory MemoryTraceInput.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      MemoryTraceInput()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'MemoryTraceInput',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: MemoryTraceInput.$_createMessage)
    ..aE<MemoryTraceEventKind>(1, _omitFieldNames ? '' : 'eventKind',
        enumValues: MemoryTraceEventKind.values)
    ..aE<MemoryTraceSourceKind>(2, _omitFieldNames ? '' : 'sourceKind',
        enumValues: MemoryTraceSourceKind.values)
    ..aOS(3, _omitFieldNames ? '' : 'reason')
    ..aE<MemoryTraceScoreBucket>(4, _omitFieldNames ? '' : 'scoreBucket',
        enumValues: MemoryTraceScoreBucket.values)
    ..aI(5, _omitFieldNames ? '' : 'rank')
    ..aOS(6, _omitFieldNames ? '' : 'messageId')
    ..aOS(7, _omitFieldNames ? '' : 'toolEvidenceId')
    ..aOS(8, _omitFieldNames ? '' : 'targetTier')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryTraceInput clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  MemoryTraceInput copyWith(void Function(MemoryTraceInput) updates) =>
      super.copyWith((message) => updates(message as MemoryTraceInput))
          as MemoryTraceInput;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use MemoryTraceInput() / MemoryTraceInput.new instead')
  static MemoryTraceInput create() => MemoryTraceInput._();
  static $pb.GeneratedMessage $_createMessage() => MemoryTraceInput._();
  @$core.override
  MemoryTraceInput createEmptyInstance() => MemoryTraceInput._();
  @$core.pragma('dart2js:noInline')
  static MemoryTraceInput getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<MemoryTraceInput>(
          MemoryTraceInput.$_createMessage);
  static MemoryTraceInput? _defaultInstance;

  @$pb.TagNumber(1)
  MemoryTraceEventKind get eventKind => $_getN(0);
  @$pb.TagNumber(1)
  set eventKind(MemoryTraceEventKind value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasEventKind() => $_has(0);
  @$pb.TagNumber(1)
  void clearEventKind() => $_clearField(1);

  @$pb.TagNumber(2)
  MemoryTraceSourceKind get sourceKind => $_getN(1);
  @$pb.TagNumber(2)
  set sourceKind(MemoryTraceSourceKind value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasSourceKind() => $_has(1);
  @$pb.TagNumber(2)
  void clearSourceKind() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get reason => $_getSZ(2);
  @$pb.TagNumber(3)
  set reason($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasReason() => $_has(2);
  @$pb.TagNumber(3)
  void clearReason() => $_clearField(3);

  @$pb.TagNumber(4)
  MemoryTraceScoreBucket get scoreBucket => $_getN(3);
  @$pb.TagNumber(4)
  set scoreBucket(MemoryTraceScoreBucket value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasScoreBucket() => $_has(3);
  @$pb.TagNumber(4)
  void clearScoreBucket() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.int get rank => $_getIZ(4);
  @$pb.TagNumber(5)
  set rank($core.int value) => $_setSignedInt32(4, value);
  @$pb.TagNumber(5)
  $core.bool hasRank() => $_has(4);
  @$pb.TagNumber(5)
  void clearRank() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get messageId => $_getSZ(5);
  @$pb.TagNumber(6)
  set messageId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasMessageId() => $_has(5);
  @$pb.TagNumber(6)
  void clearMessageId() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get toolEvidenceId => $_getSZ(6);
  @$pb.TagNumber(7)
  set toolEvidenceId($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasToolEvidenceId() => $_has(6);
  @$pb.TagNumber(7)
  void clearToolEvidenceId() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get targetTier => $_getSZ(7);
  @$pb.TagNumber(8)
  set targetTier($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasTargetTier() => $_has(7);
  @$pb.TagNumber(8)
  void clearTargetTier() => $_clearField(8);
}

class RecordMemoryTracesRequest extends $pb.GeneratedMessage {
  factory RecordMemoryTracesRequest({
    $core.String? runId,
    $core.Iterable<MemoryTraceInput>? traces,
  }) {
    final result = RecordMemoryTracesRequest._();
    if (runId != null) result.runId = runId;
    if (traces != null) result.traces.addAll(traces);
    return result;
  }

  RecordMemoryTracesRequest._();

  factory RecordMemoryTracesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecordMemoryTracesRequest()..mergeFromBuffer(data, registry);
  factory RecordMemoryTracesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecordMemoryTracesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RecordMemoryTracesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RecordMemoryTracesRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..pPM<MemoryTraceInput>(2, _omitFieldNames ? '' : 'traces',
        subBuilder: MemoryTraceInput.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecordMemoryTracesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecordMemoryTracesRequest copyWith(
          void Function(RecordMemoryTracesRequest) updates) =>
      super.copyWith((message) => updates(message as RecordMemoryTracesRequest))
          as RecordMemoryTracesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RecordMemoryTracesRequest() / RecordMemoryTracesRequest.new instead')
  static RecordMemoryTracesRequest create() => RecordMemoryTracesRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RecordMemoryTracesRequest._();
  @$core.override
  RecordMemoryTracesRequest createEmptyInstance() =>
      RecordMemoryTracesRequest._();
  @$core.pragma('dart2js:noInline')
  static RecordMemoryTracesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RecordMemoryTracesRequest>(
          RecordMemoryTracesRequest.$_createMessage);
  static RecordMemoryTracesRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get runId => $_getSZ(0);
  @$pb.TagNumber(1)
  set runId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRunId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRunId() => $_clearField(1);

  @$pb.TagNumber(2)
  $pb.PbList<MemoryTraceInput> get traces => $_getList(1);
}

class RecordMemoryTracesResponse extends $pb.GeneratedMessage {
  factory RecordMemoryTracesResponse({
    $core.int? recordedCount,
  }) {
    final result = RecordMemoryTracesResponse._();
    if (recordedCount != null) result.recordedCount = recordedCount;
    return result;
  }

  RecordMemoryTracesResponse._();

  factory RecordMemoryTracesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecordMemoryTracesResponse()..mergeFromBuffer(data, registry);
  factory RecordMemoryTracesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecordMemoryTracesResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RecordMemoryTracesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RecordMemoryTracesResponse.$_createMessage)
    ..aI(1, _omitFieldNames ? '' : 'recordedCount')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecordMemoryTracesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecordMemoryTracesResponse copyWith(
          void Function(RecordMemoryTracesResponse) updates) =>
      super.copyWith(
              (message) => updates(message as RecordMemoryTracesResponse))
          as RecordMemoryTracesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RecordMemoryTracesResponse() / RecordMemoryTracesResponse.new instead')
  static RecordMemoryTracesResponse create() => RecordMemoryTracesResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      RecordMemoryTracesResponse._();
  @$core.override
  RecordMemoryTracesResponse createEmptyInstance() =>
      RecordMemoryTracesResponse._();
  @$core.pragma('dart2js:noInline')
  static RecordMemoryTracesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RecordMemoryTracesResponse>(
          RecordMemoryTracesResponse.$_createMessage);
  static RecordMemoryTracesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.int get recordedCount => $_getIZ(0);
  @$pb.TagNumber(1)
  set recordedCount($core.int value) => $_setSignedInt32(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRecordedCount() => $_has(0);
  @$pb.TagNumber(1)
  void clearRecordedCount() => $_clearField(1);
}

/// Internal-facet capture of an allowlisted read-only external tool output
/// (MEM-015). The orchestrator validates run/tool_call ownership and enforces
/// its own read-only allowlist before persisting bounded untrusted evidence.
class RecordToolEvidenceRequest extends $pb.GeneratedMessage {
  factory RecordToolEvidenceRequest({
    $core.String? runId,
    $core.String? toolCallId,
    $core.String? serverName,
    $core.String? toolName,
    $core.String? sourceLabel,
    $core.String? content,
  }) {
    final result = RecordToolEvidenceRequest._();
    if (runId != null) result.runId = runId;
    if (toolCallId != null) result.toolCallId = toolCallId;
    if (serverName != null) result.serverName = serverName;
    if (toolName != null) result.toolName = toolName;
    if (sourceLabel != null) result.sourceLabel = sourceLabel;
    if (content != null) result.content = content;
    return result;
  }

  RecordToolEvidenceRequest._();

  factory RecordToolEvidenceRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecordToolEvidenceRequest()..mergeFromBuffer(data, registry);
  factory RecordToolEvidenceRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecordToolEvidenceRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RecordToolEvidenceRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RecordToolEvidenceRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..aOS(2, _omitFieldNames ? '' : 'toolCallId')
    ..aOS(3, _omitFieldNames ? '' : 'serverName')
    ..aOS(4, _omitFieldNames ? '' : 'toolName')
    ..aOS(5, _omitFieldNames ? '' : 'sourceLabel')
    ..aOS(6, _omitFieldNames ? '' : 'content')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecordToolEvidenceRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecordToolEvidenceRequest copyWith(
          void Function(RecordToolEvidenceRequest) updates) =>
      super.copyWith((message) => updates(message as RecordToolEvidenceRequest))
          as RecordToolEvidenceRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RecordToolEvidenceRequest() / RecordToolEvidenceRequest.new instead')
  static RecordToolEvidenceRequest create() => RecordToolEvidenceRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RecordToolEvidenceRequest._();
  @$core.override
  RecordToolEvidenceRequest createEmptyInstance() =>
      RecordToolEvidenceRequest._();
  @$core.pragma('dart2js:noInline')
  static RecordToolEvidenceRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RecordToolEvidenceRequest>(
          RecordToolEvidenceRequest.$_createMessage);
  static RecordToolEvidenceRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get runId => $_getSZ(0);
  @$pb.TagNumber(1)
  set runId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRunId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRunId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get toolCallId => $_getSZ(1);
  @$pb.TagNumber(2)
  set toolCallId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasToolCallId() => $_has(1);
  @$pb.TagNumber(2)
  void clearToolCallId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get serverName => $_getSZ(2);
  @$pb.TagNumber(3)
  set serverName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasServerName() => $_has(2);
  @$pb.TagNumber(3)
  void clearServerName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get toolName => $_getSZ(3);
  @$pb.TagNumber(4)
  set toolName($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasToolName() => $_has(3);
  @$pb.TagNumber(4)
  void clearToolName() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get sourceLabel => $_getSZ(4);
  @$pb.TagNumber(5)
  set sourceLabel($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasSourceLabel() => $_has(4);
  @$pb.TagNumber(5)
  void clearSourceLabel() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get content => $_getSZ(5);
  @$pb.TagNumber(6)
  set content($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasContent() => $_has(5);
  @$pb.TagNumber(6)
  void clearContent() => $_clearField(6);
}

class RecordToolEvidenceResponse extends $pb.GeneratedMessage {
  factory RecordToolEvidenceResponse({
    $core.String? evidenceId,
    $core.bool? recorded,
  }) {
    final result = RecordToolEvidenceResponse._();
    if (evidenceId != null) result.evidenceId = evidenceId;
    if (recorded != null) result.recorded = recorded;
    return result;
  }

  RecordToolEvidenceResponse._();

  factory RecordToolEvidenceResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecordToolEvidenceResponse()..mergeFromBuffer(data, registry);
  factory RecordToolEvidenceResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RecordToolEvidenceResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RecordToolEvidenceResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RecordToolEvidenceResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'evidenceId')
    ..aOB(2, _omitFieldNames ? '' : 'recorded')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecordToolEvidenceResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RecordToolEvidenceResponse copyWith(
          void Function(RecordToolEvidenceResponse) updates) =>
      super.copyWith(
              (message) => updates(message as RecordToolEvidenceResponse))
          as RecordToolEvidenceResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RecordToolEvidenceResponse() / RecordToolEvidenceResponse.new instead')
  static RecordToolEvidenceResponse create() => RecordToolEvidenceResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      RecordToolEvidenceResponse._();
  @$core.override
  RecordToolEvidenceResponse createEmptyInstance() =>
      RecordToolEvidenceResponse._();
  @$core.pragma('dart2js:noInline')
  static RecordToolEvidenceResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RecordToolEvidenceResponse>(
          RecordToolEvidenceResponse.$_createMessage);
  static RecordToolEvidenceResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get evidenceId => $_getSZ(0);
  @$pb.TagNumber(1)
  set evidenceId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasEvidenceId() => $_has(0);
  @$pb.TagNumber(1)
  void clearEvidenceId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get recorded => $_getBF(1);
  @$pb.TagNumber(2)
  set recorded($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRecorded() => $_has(1);
  @$pb.TagNumber(2)
  void clearRecorded() => $_clearField(2);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
