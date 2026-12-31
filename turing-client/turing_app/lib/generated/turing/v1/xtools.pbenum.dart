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

/// Execution runtime supported by the confined out-of-process XTOOL-001 runner.
class XToolRuntime extends $pb.ProtobufEnum {
  static const XToolRuntime XTOOL_RUNTIME_UNSPECIFIED =
      XToolRuntime._(0, _omitEnumNames ? '' : 'XTOOL_RUNTIME_UNSPECIFIED');
  static const XToolRuntime XTOOL_RUNTIME_POSIX_SH =
      XToolRuntime._(1, _omitEnumNames ? '' : 'XTOOL_RUNTIME_POSIX_SH');
  static const XToolRuntime XTOOL_RUNTIME_PYTHON3 =
      XToolRuntime._(2, _omitEnumNames ? '' : 'XTOOL_RUNTIME_PYTHON3');

  static const $core.List<XToolRuntime> values = <XToolRuntime>[
    XTOOL_RUNTIME_UNSPECIFIED,
    XTOOL_RUNTIME_POSIX_SH,
    XTOOL_RUNTIME_PYTHON3,
  ];

  static final $core.List<XToolRuntime?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static XToolRuntime? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const XToolRuntime._(super.value, super.name);
}

/// Lifecycle state of an XTOOL-002 tool candidate.
class XToolCandidateStatus extends $pb.ProtobufEnum {
  static const XToolCandidateStatus XTOOL_CANDIDATE_STATUS_UNSPECIFIED =
      XToolCandidateStatus._(
          0, _omitEnumNames ? '' : 'XTOOL_CANDIDATE_STATUS_UNSPECIFIED');

  /// Staged draft awaiting owner inspection; inert and disabled.
  static const XToolCandidateStatus XTOOL_CANDIDATE_STATUS_PENDING_REVIEW =
      XToolCandidateStatus._(
          1, _omitEnumNames ? '' : 'XTOOL_CANDIDATE_STATUS_PENDING_REVIEW');

  /// Owner explicitly approved approved_source_sha256; still requires explicit
  /// enablement (enabled = true) and TURING_XTOOLS_ENABLED = true to run.
  static const XToolCandidateStatus XTOOL_CANDIDATE_STATUS_APPROVED =
      XToolCandidateStatus._(
          2, _omitEnumNames ? '' : 'XTOOL_CANDIDATE_STATUS_APPROVED');

  /// Owner explicitly rejected this draft; inert and disabled.
  static const XToolCandidateStatus XTOOL_CANDIDATE_STATUS_REJECTED =
      XToolCandidateStatus._(
          3, _omitEnumNames ? '' : 'XTOOL_CANDIDATE_STATUS_REJECTED');

  static const $core.List<XToolCandidateStatus> values = <XToolCandidateStatus>[
    XTOOL_CANDIDATE_STATUS_UNSPECIFIED,
    XTOOL_CANDIDATE_STATUS_PENDING_REVIEW,
    XTOOL_CANDIDATE_STATUS_APPROVED,
    XTOOL_CANDIDATE_STATUS_REJECTED,
  ];

  static final $core.List<XToolCandidateStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static XToolCandidateStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const XToolCandidateStatus._(super.value, super.name);
}

/// Who authored or proposed a tool candidate.
class XToolCandidateOrigin extends $pb.ProtobufEnum {
  static const XToolCandidateOrigin XTOOL_CANDIDATE_ORIGIN_UNSPECIFIED =
      XToolCandidateOrigin._(
          0, _omitEnumNames ? '' : 'XTOOL_CANDIDATE_ORIGIN_UNSPECIFIED');
  static const XToolCandidateOrigin XTOOL_CANDIDATE_ORIGIN_USER =
      XToolCandidateOrigin._(
          1, _omitEnumNames ? '' : 'XTOOL_CANDIDATE_ORIGIN_USER');
  static const XToolCandidateOrigin XTOOL_CANDIDATE_ORIGIN_MODEL =
      XToolCandidateOrigin._(
          2, _omitEnumNames ? '' : 'XTOOL_CANDIDATE_ORIGIN_MODEL');

  static const $core.List<XToolCandidateOrigin> values = <XToolCandidateOrigin>[
    XTOOL_CANDIDATE_ORIGIN_UNSPECIFIED,
    XTOOL_CANDIDATE_ORIGIN_USER,
    XTOOL_CANDIDATE_ORIGIN_MODEL,
  ];

  static final $core.List<XToolCandidateOrigin?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static XToolCandidateOrigin? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const XToolCandidateOrigin._(super.value, super.name);
}

/// Diagnostic severity from static source review (informational review aid,
/// never a substitute for process/environment/approval confinement).
class XToolScanSeverity extends $pb.ProtobufEnum {
  static const XToolScanSeverity XTOOL_SCAN_SEVERITY_UNSPECIFIED =
      XToolScanSeverity._(
          0, _omitEnumNames ? '' : 'XTOOL_SCAN_SEVERITY_UNSPECIFIED');
  static const XToolScanSeverity XTOOL_SCAN_SEVERITY_INFO =
      XToolScanSeverity._(1, _omitEnumNames ? '' : 'XTOOL_SCAN_SEVERITY_INFO');
  static const XToolScanSeverity XTOOL_SCAN_SEVERITY_WARNING =
      XToolScanSeverity._(
          2, _omitEnumNames ? '' : 'XTOOL_SCAN_SEVERITY_WARNING');
  static const XToolScanSeverity XTOOL_SCAN_SEVERITY_HIGH =
      XToolScanSeverity._(3, _omitEnumNames ? '' : 'XTOOL_SCAN_SEVERITY_HIGH');

  static const $core.List<XToolScanSeverity> values = <XToolScanSeverity>[
    XTOOL_SCAN_SEVERITY_UNSPECIFIED,
    XTOOL_SCAN_SEVERITY_INFO,
    XTOOL_SCAN_SEVERITY_WARNING,
    XTOOL_SCAN_SEVERITY_HIGH,
  ];

  static final $core.List<XToolScanSeverity?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static XToolScanSeverity? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const XToolScanSeverity._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
