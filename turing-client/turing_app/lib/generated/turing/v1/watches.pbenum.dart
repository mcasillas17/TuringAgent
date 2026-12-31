// This is a generated file - do not edit.
//
// Generated from turing/v1/watches.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// How an enabled watch acts when an admitted event matches a rule.
class WatchMode extends $pb.ProtobufEnum {
  static const WatchMode WATCH_MODE_UNSPECIFIED =
      WatchMode._(0, _omitEnumNames ? '' : 'WATCH_MODE_UNSPECIFIED');

  /// Default: records an observe-first proposal for the owner to review and
  /// start or dismiss. Never starts a run on its own.
  static const WatchMode WATCH_MODE_OBSERVE =
      WatchMode._(1, _omitEnumNames ? '' : 'WATCH_MODE_OBSERVE');

  /// Optional: fires at most one read-only unattended run per matching event,
  /// gated on TURING_PROACTIVE_AUTO_ENABLED, listed actor scope, and an audited
  /// owner acknowledgement.
  static const WatchMode WATCH_MODE_AUTO =
      WatchMode._(2, _omitEnumNames ? '' : 'WATCH_MODE_AUTO');

  static const $core.List<WatchMode> values = <WatchMode>[
    WATCH_MODE_UNSPECIFIED,
    WATCH_MODE_OBSERVE,
    WATCH_MODE_AUTO,
  ];

  static final $core.List<WatchMode?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static WatchMode? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const WatchMode._(super.value, super.name);
}

/// Which GitHub authors a watch's deterministic gate admits.
class WatchActorScope extends $pb.ProtobufEnum {
  static const WatchActorScope WATCH_ACTOR_SCOPE_UNSPECIFIED =
      WatchActorScope._(
          0, _omitEnumNames ? '' : 'WATCH_ACTOR_SCOPE_UNSPECIFIED');

  /// Default: admit only authors whose numeric GitHub user id is listed.
  static const WatchActorScope WATCH_ACTOR_SCOPE_LISTED =
      WatchActorScope._(1, _omitEnumNames ? '' : 'WATCH_ACTOR_SCOPE_LISTED');

  /// Observe-only: admit any non-bot author (or listed bot). Auto mode is
  /// refused for ANYONE.
  static const WatchActorScope WATCH_ACTOR_SCOPE_ANYONE =
      WatchActorScope._(2, _omitEnumNames ? '' : 'WATCH_ACTOR_SCOPE_ANYONE');

  static const $core.List<WatchActorScope> values = <WatchActorScope>[
    WATCH_ACTOR_SCOPE_UNSPECIFIED,
    WATCH_ACTOR_SCOPE_LISTED,
    WATCH_ACTOR_SCOPE_ANYONE,
  ];

  static final $core.List<WatchActorScope?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static WatchActorScope? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const WatchActorScope._(super.value, super.name);
}

/// Closed health status of a watch (spec §21).
class WatchStatus extends $pb.ProtobufEnum {
  static const WatchStatus WATCH_STATUS_UNSPECIFIED =
      WatchStatus._(0, _omitEnumNames ? '' : 'WATCH_STATUS_UNSPECIFIED');

  /// Disabled by the owner, or held by the owner's quiet switch while not
  /// suspended.
  static const WatchStatus WATCH_STATUS_PAUSED =
      WatchStatus._(1, _omitEnumNames ? '' : 'WATCH_STATUS_PAUSED');

  /// Enabled and polling normally.
  static const WatchStatus WATCH_STATUS_HEALTHY =
      WatchStatus._(2, _omitEnumNames ? '' : 'WATCH_STATUS_HEALTHY');

  /// Enabled with at least one stream at 3+ consecutive failed polls (no
  /// suspension).
  static const WatchStatus WATCH_STATUS_ERROR =
      WatchStatus._(3, _omitEnumNames ? '' : 'WATCH_STATUS_ERROR');

  /// Enabled with at least one stream in backlog (3+ consecutive behind polls).
  static const WatchStatus WATCH_STATUS_BACKLOG =
      WatchStatus._(4, _omitEnumNames ? '' : 'WATCH_STATUS_BACKLOG');

  /// Suspended by a definitive source failure (401, unexpected redirect,
  /// revoked/changed connection, or 3 consecutive access failures). Raises a
  /// Needs-you row until the owner resumes or disables it.
  static const WatchStatus WATCH_STATUS_SUSPENDED =
      WatchStatus._(5, _omitEnumNames ? '' : 'WATCH_STATUS_SUSPENDED');

  static const $core.List<WatchStatus> values = <WatchStatus>[
    WATCH_STATUS_UNSPECIFIED,
    WATCH_STATUS_PAUSED,
    WATCH_STATUS_HEALTHY,
    WATCH_STATUS_ERROR,
    WATCH_STATUS_BACKLOG,
    WATCH_STATUS_SUSPENDED,
  ];

  static final $core.List<WatchStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static WatchStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const WatchStatus._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
