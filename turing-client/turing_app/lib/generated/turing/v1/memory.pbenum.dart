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

class MemoryCandidateKind extends $pb.ProtobufEnum {
  static const MemoryCandidateKind MEMORY_CANDIDATE_KIND_UNSPECIFIED =
      MemoryCandidateKind._(
          0, _omitEnumNames ? '' : 'MEMORY_CANDIDATE_KIND_UNSPECIFIED');
  static const MemoryCandidateKind MEMORY_CANDIDATE_KIND_BELIEF =
      MemoryCandidateKind._(
          1, _omitEnumNames ? '' : 'MEMORY_CANDIDATE_KIND_BELIEF');
  static const MemoryCandidateKind MEMORY_CANDIDATE_KIND_PROFILE_EDIT =
      MemoryCandidateKind._(
          2, _omitEnumNames ? '' : 'MEMORY_CANDIDATE_KIND_PROFILE_EDIT');

  static const $core.List<MemoryCandidateKind> values = <MemoryCandidateKind>[
    MEMORY_CANDIDATE_KIND_UNSPECIFIED,
    MEMORY_CANDIDATE_KIND_BELIEF,
    MEMORY_CANDIDATE_KIND_PROFILE_EDIT,
  ];

  static final $core.List<MemoryCandidateKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static MemoryCandidateKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const MemoryCandidateKind._(super.value, super.name);
}

class MemoryCandidateOrigin extends $pb.ProtobufEnum {
  static const MemoryCandidateOrigin MEMORY_CANDIDATE_ORIGIN_UNSPECIFIED =
      MemoryCandidateOrigin._(
          0, _omitEnumNames ? '' : 'MEMORY_CANDIDATE_ORIGIN_UNSPECIFIED');
  static const MemoryCandidateOrigin MEMORY_CANDIDATE_ORIGIN_TOOL =
      MemoryCandidateOrigin._(
          1, _omitEnumNames ? '' : 'MEMORY_CANDIDATE_ORIGIN_TOOL');
  static const MemoryCandidateOrigin MEMORY_CANDIDATE_ORIGIN_AUTO_EXTRACT =
      MemoryCandidateOrigin._(
          2, _omitEnumNames ? '' : 'MEMORY_CANDIDATE_ORIGIN_AUTO_EXTRACT');
  static const MemoryCandidateOrigin MEMORY_CANDIDATE_ORIGIN_EXTERNAL_MCP =
      MemoryCandidateOrigin._(
          3, _omitEnumNames ? '' : 'MEMORY_CANDIDATE_ORIGIN_EXTERNAL_MCP');

  static const $core.List<MemoryCandidateOrigin> values =
      <MemoryCandidateOrigin>[
    MEMORY_CANDIDATE_ORIGIN_UNSPECIFIED,
    MEMORY_CANDIDATE_ORIGIN_TOOL,
    MEMORY_CANDIDATE_ORIGIN_AUTO_EXTRACT,
    MEMORY_CANDIDATE_ORIGIN_EXTERNAL_MCP,
  ];

  static final $core.List<MemoryCandidateOrigin?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static MemoryCandidateOrigin? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const MemoryCandidateOrigin._(super.value, super.name);
}

class MemoryNoteRevisionAction extends $pb.ProtobufEnum {
  static const MemoryNoteRevisionAction
      MEMORY_NOTE_REVISION_ACTION_UNSPECIFIED = MemoryNoteRevisionAction._(
          0, _omitEnumNames ? '' : 'MEMORY_NOTE_REVISION_ACTION_UNSPECIFIED');
  static const MemoryNoteRevisionAction MEMORY_NOTE_REVISION_ACTION_PROMOTED =
      MemoryNoteRevisionAction._(
          1, _omitEnumNames ? '' : 'MEMORY_NOTE_REVISION_ACTION_PROMOTED');
  static const MemoryNoteRevisionAction MEMORY_NOTE_REVISION_ACTION_SUPERSEDED =
      MemoryNoteRevisionAction._(
          2, _omitEnumNames ? '' : 'MEMORY_NOTE_REVISION_ACTION_SUPERSEDED');
  static const MemoryNoteRevisionAction MEMORY_NOTE_REVISION_ACTION_REVERTED =
      MemoryNoteRevisionAction._(
          3, _omitEnumNames ? '' : 'MEMORY_NOTE_REVISION_ACTION_REVERTED');
  static const MemoryNoteRevisionAction MEMORY_NOTE_REVISION_ACTION_RECONCILED =
      MemoryNoteRevisionAction._(
          4, _omitEnumNames ? '' : 'MEMORY_NOTE_REVISION_ACTION_RECONCILED');

  static const $core.List<MemoryNoteRevisionAction> values =
      <MemoryNoteRevisionAction>[
    MEMORY_NOTE_REVISION_ACTION_UNSPECIFIED,
    MEMORY_NOTE_REVISION_ACTION_PROMOTED,
    MEMORY_NOTE_REVISION_ACTION_SUPERSEDED,
    MEMORY_NOTE_REVISION_ACTION_REVERTED,
    MEMORY_NOTE_REVISION_ACTION_RECONCILED,
  ];

  static final $core.List<MemoryNoteRevisionAction?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static MemoryNoteRevisionAction? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const MemoryNoteRevisionAction._(super.value, super.name);
}

class MemoryTraceEventKind extends $pb.ProtobufEnum {
  static const MemoryTraceEventKind MEMORY_TRACE_EVENT_KIND_UNSPECIFIED =
      MemoryTraceEventKind._(
          0, _omitEnumNames ? '' : 'MEMORY_TRACE_EVENT_KIND_UNSPECIFIED');
  static const MemoryTraceEventKind MEMORY_TRACE_EVENT_KIND_RETRIEVED =
      MemoryTraceEventKind._(
          1, _omitEnumNames ? '' : 'MEMORY_TRACE_EVENT_KIND_RETRIEVED');
  static const MemoryTraceEventKind MEMORY_TRACE_EVENT_KIND_INJECTED =
      MemoryTraceEventKind._(
          2, _omitEnumNames ? '' : 'MEMORY_TRACE_EVENT_KIND_INJECTED');
  static const MemoryTraceEventKind MEMORY_TRACE_EVENT_KIND_SUPPRESSED =
      MemoryTraceEventKind._(
          3, _omitEnumNames ? '' : 'MEMORY_TRACE_EVENT_KIND_SUPPRESSED');
  static const MemoryTraceEventKind MEMORY_TRACE_EVENT_KIND_EXTRACTED =
      MemoryTraceEventKind._(
          4, _omitEnumNames ? '' : 'MEMORY_TRACE_EVENT_KIND_EXTRACTED');
  static const MemoryTraceEventKind MEMORY_TRACE_EVENT_KIND_PROMOTED =
      MemoryTraceEventKind._(
          5, _omitEnumNames ? '' : 'MEMORY_TRACE_EVENT_KIND_PROMOTED');
  static const MemoryTraceEventKind MEMORY_TRACE_EVENT_KIND_REJECTED =
      MemoryTraceEventKind._(
          6, _omitEnumNames ? '' : 'MEMORY_TRACE_EVENT_KIND_REJECTED');
  static const MemoryTraceEventKind MEMORY_TRACE_EVENT_KIND_SUPERSEDED =
      MemoryTraceEventKind._(
          7, _omitEnumNames ? '' : 'MEMORY_TRACE_EVENT_KIND_SUPERSEDED');
  static const MemoryTraceEventKind MEMORY_TRACE_EVENT_KIND_REVERTED =
      MemoryTraceEventKind._(
          8, _omitEnumNames ? '' : 'MEMORY_TRACE_EVENT_KIND_REVERTED');
  static const MemoryTraceEventKind MEMORY_TRACE_EVENT_KIND_DELETED =
      MemoryTraceEventKind._(
          9, _omitEnumNames ? '' : 'MEMORY_TRACE_EVENT_KIND_DELETED');

  static const $core.List<MemoryTraceEventKind> values = <MemoryTraceEventKind>[
    MEMORY_TRACE_EVENT_KIND_UNSPECIFIED,
    MEMORY_TRACE_EVENT_KIND_RETRIEVED,
    MEMORY_TRACE_EVENT_KIND_INJECTED,
    MEMORY_TRACE_EVENT_KIND_SUPPRESSED,
    MEMORY_TRACE_EVENT_KIND_EXTRACTED,
    MEMORY_TRACE_EVENT_KIND_PROMOTED,
    MEMORY_TRACE_EVENT_KIND_REJECTED,
    MEMORY_TRACE_EVENT_KIND_SUPERSEDED,
    MEMORY_TRACE_EVENT_KIND_REVERTED,
    MEMORY_TRACE_EVENT_KIND_DELETED,
  ];

  static final $core.List<MemoryTraceEventKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 9);
  static MemoryTraceEventKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const MemoryTraceEventKind._(super.value, super.name);
}

class MemoryTraceSourceKind extends $pb.ProtobufEnum {
  static const MemoryTraceSourceKind MEMORY_TRACE_SOURCE_KIND_UNSPECIFIED =
      MemoryTraceSourceKind._(
          0, _omitEnumNames ? '' : 'MEMORY_TRACE_SOURCE_KIND_UNSPECIFIED');
  static const MemoryTraceSourceKind MEMORY_TRACE_SOURCE_KIND_PINNED =
      MemoryTraceSourceKind._(
          1, _omitEnumNames ? '' : 'MEMORY_TRACE_SOURCE_KIND_PINNED');
  static const MemoryTraceSourceKind MEMORY_TRACE_SOURCE_KIND_LEXICAL =
      MemoryTraceSourceKind._(
          2, _omitEnumNames ? '' : 'MEMORY_TRACE_SOURCE_KIND_LEXICAL');
  static const MemoryTraceSourceKind MEMORY_TRACE_SOURCE_KIND_CJK =
      MemoryTraceSourceKind._(
          3, _omitEnumNames ? '' : 'MEMORY_TRACE_SOURCE_KIND_CJK');
  static const MemoryTraceSourceKind MEMORY_TRACE_SOURCE_KIND_SEMANTIC =
      MemoryTraceSourceKind._(
          4, _omitEnumNames ? '' : 'MEMORY_TRACE_SOURCE_KIND_SEMANTIC');
  static const MemoryTraceSourceKind MEMORY_TRACE_SOURCE_KIND_TOOL_EVIDENCE =
      MemoryTraceSourceKind._(
          5, _omitEnumNames ? '' : 'MEMORY_TRACE_SOURCE_KIND_TOOL_EVIDENCE');
  static const MemoryTraceSourceKind MEMORY_TRACE_SOURCE_KIND_VAULT =
      MemoryTraceSourceKind._(
          6, _omitEnumNames ? '' : 'MEMORY_TRACE_SOURCE_KIND_VAULT');

  static const $core.List<MemoryTraceSourceKind> values =
      <MemoryTraceSourceKind>[
    MEMORY_TRACE_SOURCE_KIND_UNSPECIFIED,
    MEMORY_TRACE_SOURCE_KIND_PINNED,
    MEMORY_TRACE_SOURCE_KIND_LEXICAL,
    MEMORY_TRACE_SOURCE_KIND_CJK,
    MEMORY_TRACE_SOURCE_KIND_SEMANTIC,
    MEMORY_TRACE_SOURCE_KIND_TOOL_EVIDENCE,
    MEMORY_TRACE_SOURCE_KIND_VAULT,
  ];

  static final $core.List<MemoryTraceSourceKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 6);
  static MemoryTraceSourceKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const MemoryTraceSourceKind._(super.value, super.name);
}

class MemoryTraceScoreBucket extends $pb.ProtobufEnum {
  static const MemoryTraceScoreBucket MEMORY_TRACE_SCORE_BUCKET_UNSPECIFIED =
      MemoryTraceScoreBucket._(
          0, _omitEnumNames ? '' : 'MEMORY_TRACE_SCORE_BUCKET_UNSPECIFIED');
  static const MemoryTraceScoreBucket MEMORY_TRACE_SCORE_BUCKET_HIGH =
      MemoryTraceScoreBucket._(
          1, _omitEnumNames ? '' : 'MEMORY_TRACE_SCORE_BUCKET_HIGH');
  static const MemoryTraceScoreBucket MEMORY_TRACE_SCORE_BUCKET_MEDIUM =
      MemoryTraceScoreBucket._(
          2, _omitEnumNames ? '' : 'MEMORY_TRACE_SCORE_BUCKET_MEDIUM');
  static const MemoryTraceScoreBucket MEMORY_TRACE_SCORE_BUCKET_LOW =
      MemoryTraceScoreBucket._(
          3, _omitEnumNames ? '' : 'MEMORY_TRACE_SCORE_BUCKET_LOW');
  static const MemoryTraceScoreBucket MEMORY_TRACE_SCORE_BUCKET_PINNED =
      MemoryTraceScoreBucket._(
          4, _omitEnumNames ? '' : 'MEMORY_TRACE_SCORE_BUCKET_PINNED');

  static const $core.List<MemoryTraceScoreBucket> values =
      <MemoryTraceScoreBucket>[
    MEMORY_TRACE_SCORE_BUCKET_UNSPECIFIED,
    MEMORY_TRACE_SCORE_BUCKET_HIGH,
    MEMORY_TRACE_SCORE_BUCKET_MEDIUM,
    MEMORY_TRACE_SCORE_BUCKET_LOW,
    MEMORY_TRACE_SCORE_BUCKET_PINNED,
  ];

  static final $core.List<MemoryTraceScoreBucket?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static MemoryTraceScoreBucket? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const MemoryTraceScoreBucket._(super.value, super.name);
}

class MemoryCandidateState extends $pb.ProtobufEnum {
  static const MemoryCandidateState MEMORY_CANDIDATE_STATE_UNSPECIFIED =
      MemoryCandidateState._(
          0, _omitEnumNames ? '' : 'MEMORY_CANDIDATE_STATE_UNSPECIFIED');
  static const MemoryCandidateState MEMORY_CANDIDATE_STATE_PENDING =
      MemoryCandidateState._(
          1, _omitEnumNames ? '' : 'MEMORY_CANDIDATE_STATE_PENDING');
  static const MemoryCandidateState MEMORY_CANDIDATE_STATE_PROMOTED =
      MemoryCandidateState._(
          2, _omitEnumNames ? '' : 'MEMORY_CANDIDATE_STATE_PROMOTED');
  static const MemoryCandidateState MEMORY_CANDIDATE_STATE_REJECTED =
      MemoryCandidateState._(
          3, _omitEnumNames ? '' : 'MEMORY_CANDIDATE_STATE_REJECTED');

  /// The session that produced the candidate was deleted. The candidate is kept
  /// so the record does not silently vanish, but it can no longer be promoted.
  static const MemoryCandidateState MEMORY_CANDIDATE_STATE_WITHDRAWN =
      MemoryCandidateState._(
          4, _omitEnumNames ? '' : 'MEMORY_CANDIDATE_STATE_WITHDRAWN');

  /// The user accepted this profile edit and the server claimed the apply
  /// before touching profile.md. It is not a decision waiting to be taken: the
  /// decision was taken, and what is unfinished is the write or the bookkeeping
  /// after it. No decision RPC accepts a candidate in this state — in
  /// particular a rejection cannot win once the profile may already carry these
  /// words — and a client renders it as an apply being finished rather than as
  /// a proposal with buttons.
  static const MemoryCandidateState MEMORY_CANDIDATE_STATE_PROFILE_APPLYING =
      MemoryCandidateState._(
          5, _omitEnumNames ? '' : 'MEMORY_CANDIDATE_STATE_PROFILE_APPLYING');

  static const $core.List<MemoryCandidateState> values = <MemoryCandidateState>[
    MEMORY_CANDIDATE_STATE_UNSPECIFIED,
    MEMORY_CANDIDATE_STATE_PENDING,
    MEMORY_CANDIDATE_STATE_PROMOTED,
    MEMORY_CANDIDATE_STATE_REJECTED,
    MEMORY_CANDIDATE_STATE_WITHDRAWN,
    MEMORY_CANDIDATE_STATE_PROFILE_APPLYING,
  ];

  static final $core.List<MemoryCandidateState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static MemoryCandidateState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const MemoryCandidateState._(super.value, super.name);
}

/// Whether Turing may rewrite the file. An unmanaged note is one the user has
/// taken over by hand; Turing reads it and never writes it back.
class MemoryNoteStatus extends $pb.ProtobufEnum {
  static const MemoryNoteStatus MEMORY_NOTE_STATUS_UNSPECIFIED =
      MemoryNoteStatus._(
          0, _omitEnumNames ? '' : 'MEMORY_NOTE_STATUS_UNSPECIFIED');
  static const MemoryNoteStatus MEMORY_NOTE_STATUS_MANAGED =
      MemoryNoteStatus._(1, _omitEnumNames ? '' : 'MEMORY_NOTE_STATUS_MANAGED');
  static const MemoryNoteStatus MEMORY_NOTE_STATUS_UNMANAGED =
      MemoryNoteStatus._(
          2, _omitEnumNames ? '' : 'MEMORY_NOTE_STATUS_UNMANAGED');
  static const MemoryNoteStatus MEMORY_NOTE_STATUS_WITHDRAWN =
      MemoryNoteStatus._(
          3, _omitEnumNames ? '' : 'MEMORY_NOTE_STATUS_WITHDRAWN');

  static const $core.List<MemoryNoteStatus> values = <MemoryNoteStatus>[
    MEMORY_NOTE_STATUS_UNSPECIFIED,
    MEMORY_NOTE_STATUS_MANAGED,
    MEMORY_NOTE_STATUS_UNMANAGED,
    MEMORY_NOTE_STATUS_WITHDRAWN,
  ];

  static final $core.List<MemoryNoteStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static MemoryNoteStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const MemoryNoteStatus._(super.value, super.name);
}

class MemoryProvenanceKind extends $pb.ProtobufEnum {
  static const MemoryProvenanceKind MEMORY_PROVENANCE_KIND_UNSPECIFIED =
      MemoryProvenanceKind._(
          0, _omitEnumNames ? '' : 'MEMORY_PROVENANCE_KIND_UNSPECIFIED');
  static const MemoryProvenanceKind
      MEMORY_PROVENANCE_KIND_PROMOTED_FROM_CANDIDATE = MemoryProvenanceKind._(
          1,
          _omitEnumNames
              ? ''
              : 'MEMORY_PROVENANCE_KIND_PROMOTED_FROM_CANDIDATE');
  static const MemoryProvenanceKind MEMORY_PROVENANCE_KIND_USER_AUTHORED =
      MemoryProvenanceKind._(
          2, _omitEnumNames ? '' : 'MEMORY_PROVENANCE_KIND_USER_AUTHORED');
  static const MemoryProvenanceKind MEMORY_PROVENANCE_KIND_IMPORTED =
      MemoryProvenanceKind._(
          3, _omitEnumNames ? '' : 'MEMORY_PROVENANCE_KIND_IMPORTED');

  static const $core.List<MemoryProvenanceKind> values = <MemoryProvenanceKind>[
    MEMORY_PROVENANCE_KIND_UNSPECIFIED,
    MEMORY_PROVENANCE_KIND_PROMOTED_FROM_CANDIDATE,
    MEMORY_PROVENANCE_KIND_USER_AUTHORED,
    MEMORY_PROVENANCE_KIND_IMPORTED,
  ];

  static final $core.List<MemoryProvenanceKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static MemoryProvenanceKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const MemoryProvenanceKind._(super.value, super.name);
}

class MemorySensitivityTargetKind extends $pb.ProtobufEnum {
  static const MemorySensitivityTargetKind
      MEMORY_SENSITIVITY_TARGET_KIND_UNSPECIFIED =
      MemorySensitivityTargetKind._(0,
          _omitEnumNames ? '' : 'MEMORY_SENSITIVITY_TARGET_KIND_UNSPECIFIED');
  static const MemorySensitivityTargetKind MEMORY_SENSITIVITY_TARGET_KIND_NOTE =
      MemorySensitivityTargetKind._(
          1, _omitEnumNames ? '' : 'MEMORY_SENSITIVITY_TARGET_KIND_NOTE');
  static const MemorySensitivityTargetKind
      MEMORY_SENSITIVITY_TARGET_KIND_PERSONA = MemorySensitivityTargetKind._(
          2, _omitEnumNames ? '' : 'MEMORY_SENSITIVITY_TARGET_KIND_PERSONA');
  static const MemorySensitivityTargetKind
      MEMORY_SENSITIVITY_TARGET_KIND_PROFILE = MemorySensitivityTargetKind._(
          3, _omitEnumNames ? '' : 'MEMORY_SENSITIVITY_TARGET_KIND_PROFILE');

  static const $core.List<MemorySensitivityTargetKind> values =
      <MemorySensitivityTargetKind>[
    MEMORY_SENSITIVITY_TARGET_KIND_UNSPECIFIED,
    MEMORY_SENSITIVITY_TARGET_KIND_NOTE,
    MEMORY_SENSITIVITY_TARGET_KIND_PERSONA,
    MEMORY_SENSITIVITY_TARGET_KIND_PROFILE,
  ];

  static final $core.List<MemorySensitivityTargetKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static MemorySensitivityTargetKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const MemorySensitivityTargetKind._(super.value, super.name);
}

class MemorySensitivityDestinationKind extends $pb.ProtobufEnum {
  static const MemorySensitivityDestinationKind
      MEMORY_SENSITIVITY_DESTINATION_KIND_UNSPECIFIED =
      MemorySensitivityDestinationKind._(
          0,
          _omitEnumNames
              ? ''
              : 'MEMORY_SENSITIVITY_DESTINATION_KIND_UNSPECIFIED');
  static const MemorySensitivityDestinationKind
      MEMORY_SENSITIVITY_DESTINATION_KIND_REMOTE_MODEL =
      MemorySensitivityDestinationKind._(
          1,
          _omitEnumNames
              ? ''
              : 'MEMORY_SENSITIVITY_DESTINATION_KIND_REMOTE_MODEL');
  static const MemorySensitivityDestinationKind
      MEMORY_SENSITIVITY_DESTINATION_KIND_CHANNEL =
      MemorySensitivityDestinationKind._(2,
          _omitEnumNames ? '' : 'MEMORY_SENSITIVITY_DESTINATION_KIND_CHANNEL');
  static const MemorySensitivityDestinationKind
      MEMORY_SENSITIVITY_DESTINATION_KIND_MCP_EXPORT =
      MemorySensitivityDestinationKind._(
          3,
          _omitEnumNames
              ? ''
              : 'MEMORY_SENSITIVITY_DESTINATION_KIND_MCP_EXPORT');
  static const MemorySensitivityDestinationKind
      MEMORY_SENSITIVITY_DESTINATION_KIND_A2A =
      MemorySensitivityDestinationKind._(
          4, _omitEnumNames ? '' : 'MEMORY_SENSITIVITY_DESTINATION_KIND_A2A');

  static const $core.List<MemorySensitivityDestinationKind> values =
      <MemorySensitivityDestinationKind>[
    MEMORY_SENSITIVITY_DESTINATION_KIND_UNSPECIFIED,
    MEMORY_SENSITIVITY_DESTINATION_KIND_REMOTE_MODEL,
    MEMORY_SENSITIVITY_DESTINATION_KIND_CHANNEL,
    MEMORY_SENSITIVITY_DESTINATION_KIND_MCP_EXPORT,
    MEMORY_SENSITIVITY_DESTINATION_KIND_A2A,
  ];

  static final $core.List<MemorySensitivityDestinationKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static MemorySensitivityDestinationKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const MemorySensitivityDestinationKind._(super.value, super.name);
}

/// Why a read produced nothing. NONE is distinct from UNSPECIFIED so a client
/// can tell "the server answered: nothing is wrong" from "the server did not
/// say", and never renders an empty vault as a healthy one.
class MemoryUnavailableReason extends $pb.ProtobufEnum {
  static const MemoryUnavailableReason MEMORY_UNAVAILABLE_REASON_UNSPECIFIED =
      MemoryUnavailableReason._(
          0, _omitEnumNames ? '' : 'MEMORY_UNAVAILABLE_REASON_UNSPECIFIED');
  static const MemoryUnavailableReason MEMORY_UNAVAILABLE_REASON_NONE =
      MemoryUnavailableReason._(
          1, _omitEnumNames ? '' : 'MEMORY_UNAVAILABLE_REASON_NONE');
  static const MemoryUnavailableReason MEMORY_UNAVAILABLE_REASON_DISABLED =
      MemoryUnavailableReason._(
          2, _omitEnumNames ? '' : 'MEMORY_UNAVAILABLE_REASON_DISABLED');
  static const MemoryUnavailableReason MEMORY_UNAVAILABLE_REASON_VAULT_MISSING =
      MemoryUnavailableReason._(
          3, _omitEnumNames ? '' : 'MEMORY_UNAVAILABLE_REASON_VAULT_MISSING');
  static const MemoryUnavailableReason
      MEMORY_UNAVAILABLE_REASON_VAULT_UNREADABLE = MemoryUnavailableReason._(4,
          _omitEnumNames ? '' : 'MEMORY_UNAVAILABLE_REASON_VAULT_UNREADABLE');
  static const MemoryUnavailableReason
      MEMORY_UNAVAILABLE_REASON_CONTENT_PARSE_FAILED =
      MemoryUnavailableReason._(
          5,
          _omitEnumNames
              ? ''
              : 'MEMORY_UNAVAILABLE_REASON_CONTENT_PARSE_FAILED');
  static const MemoryUnavailableReason
      MEMORY_UNAVAILABLE_REASON_CONTENT_TOO_LARGE = MemoryUnavailableReason._(6,
          _omitEnumNames ? '' : 'MEMORY_UNAVAILABLE_REASON_CONTENT_TOO_LARGE');

  static const $core.List<MemoryUnavailableReason> values =
      <MemoryUnavailableReason>[
    MEMORY_UNAVAILABLE_REASON_UNSPECIFIED,
    MEMORY_UNAVAILABLE_REASON_NONE,
    MEMORY_UNAVAILABLE_REASON_DISABLED,
    MEMORY_UNAVAILABLE_REASON_VAULT_MISSING,
    MEMORY_UNAVAILABLE_REASON_VAULT_UNREADABLE,
    MEMORY_UNAVAILABLE_REASON_CONTENT_PARSE_FAILED,
    MEMORY_UNAVAILABLE_REASON_CONTENT_TOO_LARGE,
  ];

  static final $core.List<MemoryUnavailableReason?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 6);
  static MemoryUnavailableReason? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const MemoryUnavailableReason._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
