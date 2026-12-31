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

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as $1;

import 'automations.pb.dart' as $2;
import 'watches.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'watches.pbenum.dart';

/// A watched GitHub repository bound by its immutable numeric repository id.
class WatchRepository extends $pb.GeneratedMessage {
  factory WatchRepository({
    $fixnum.Int64? repoId,
    $core.String? displayName,
    $1.Timestamp? addedAt,
  }) {
    final result = WatchRepository._();
    if (repoId != null) result.repoId = repoId;
    if (displayName != null) result.displayName = displayName;
    if (addedAt != null) result.addedAt = addedAt;
    return result;
  }

  WatchRepository._();

  factory WatchRepository.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WatchRepository()..mergeFromBuffer(data, registry);
  factory WatchRepository.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WatchRepository()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WatchRepository',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: WatchRepository.$_createMessage)
    ..aInt64(1, _omitFieldNames ? '' : 'repoId')
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOM<$1.Timestamp>(3, _omitFieldNames ? '' : 'addedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchRepository clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchRepository copyWith(void Function(WatchRepository) updates) =>
      super.copyWith((message) => updates(message as WatchRepository))
          as WatchRepository;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use WatchRepository() / WatchRepository.new instead')
  static WatchRepository create() => WatchRepository._();
  static $pb.GeneratedMessage $_createMessage() => WatchRepository._();
  @$core.override
  WatchRepository createEmptyInstance() => WatchRepository._();
  @$core.pragma('dart2js:noInline')
  static WatchRepository getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<WatchRepository>(
          WatchRepository.$_createMessage);
  static WatchRepository? _defaultInstance;

  @$pb.TagNumber(1)
  $fixnum.Int64 get repoId => $_getI64(0);
  @$pb.TagNumber(1)
  set repoId($fixnum.Int64 value) => $_setInt64(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRepoId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRepoId() => $_clearField(1);

  /// Last-seen "owner/repo", refreshed by numeric id. Display only.
  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  @$pb.TagNumber(3)
  $1.Timestamp get addedAt => $_getN(2);
  @$pb.TagNumber(3)
  set addedAt($1.Timestamp value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasAddedAt() => $_has(2);
  @$pb.TagNumber(3)
  void clearAddedAt() => $_clearField(3);
  @$pb.TagNumber(3)
  $1.Timestamp ensureAddedAt() => $_ensure(2);
}

/// A GitHub account bound by its immutable numeric user id.
class WatchActor extends $pb.GeneratedMessage {
  factory WatchActor({
    $fixnum.Int64? userId,
    $core.String? login,
    $core.bool? isBot,
  }) {
    final result = WatchActor._();
    if (userId != null) result.userId = userId;
    if (login != null) result.login = login;
    if (isBot != null) result.isBot = isBot;
    return result;
  }

  WatchActor._();

  factory WatchActor.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WatchActor()..mergeFromBuffer(data, registry);
  factory WatchActor.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WatchActor()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WatchActor',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: WatchActor.$_createMessage)
    ..aInt64(1, _omitFieldNames ? '' : 'userId')
    ..aOS(2, _omitFieldNames ? '' : 'login')
    ..aOB(3, _omitFieldNames ? '' : 'isBot')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchActor clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchActor copyWith(void Function(WatchActor) updates) =>
      super.copyWith((message) => updates(message as WatchActor)) as WatchActor;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use WatchActor() / WatchActor.new instead')
  static WatchActor create() => WatchActor._();
  static $pb.GeneratedMessage $_createMessage() => WatchActor._();
  @$core.override
  WatchActor createEmptyInstance() => WatchActor._();
  @$core.pragma('dart2js:noInline')
  static WatchActor getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<WatchActor>(WatchActor.$_createMessage);
  static WatchActor? _defaultInstance;

  @$pb.TagNumber(1)
  $fixnum.Int64 get userId => $_getI64(0);
  @$pb.TagNumber(1)
  set userId($fixnum.Int64 value) => $_setInt64(0, value);
  @$pb.TagNumber(1)
  $core.bool hasUserId() => $_has(0);
  @$pb.TagNumber(1)
  void clearUserId() => $_clearField(1);

  /// Login as resolved at save time. Display only; never used for matching.
  @$pb.TagNumber(2)
  $core.String get login => $_getSZ(1);
  @$pb.TagNumber(2)
  set login($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLogin() => $_has(1);
  @$pb.TagNumber(2)
  void clearLogin() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get isBot => $_getBF(2);
  @$pb.TagNumber(3)
  set isBot($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasIsBot() => $_has(2);
  @$pb.TagNumber(3)
  void clearIsBot() => $_clearField(3);
}

/// Per-(repository, stream) polling progress and failure state (F10).
class WatchStreamStatus extends $pb.GeneratedMessage {
  factory WatchStreamStatus({
    $fixnum.Int64? repoId,
    $core.String? stream,
    $1.Timestamp? since,
    $core.int? failedPolls,
    $core.int? accessFailures,
    $core.int? consecutiveBehind,
    $core.bool? inBacklog,
    $core.int? lastStatusCode,
    $core.String? lastSkippedFrom,
    $core.String? lastSkippedTo,
    $fixnum.Int64? behindPollsTotal,
  }) {
    final result = WatchStreamStatus._();
    if (repoId != null) result.repoId = repoId;
    if (stream != null) result.stream = stream;
    if (since != null) result.since = since;
    if (failedPolls != null) result.failedPolls = failedPolls;
    if (accessFailures != null) result.accessFailures = accessFailures;
    if (consecutiveBehind != null) result.consecutiveBehind = consecutiveBehind;
    if (inBacklog != null) result.inBacklog = inBacklog;
    if (lastStatusCode != null) result.lastStatusCode = lastStatusCode;
    if (lastSkippedFrom != null) result.lastSkippedFrom = lastSkippedFrom;
    if (lastSkippedTo != null) result.lastSkippedTo = lastSkippedTo;
    if (behindPollsTotal != null) result.behindPollsTotal = behindPollsTotal;
    return result;
  }

  WatchStreamStatus._();

  factory WatchStreamStatus.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WatchStreamStatus()..mergeFromBuffer(data, registry);
  factory WatchStreamStatus.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WatchStreamStatus()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WatchStreamStatus',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: WatchStreamStatus.$_createMessage)
    ..aInt64(1, _omitFieldNames ? '' : 'repoId')
    ..aOS(2, _omitFieldNames ? '' : 'stream')
    ..aOM<$1.Timestamp>(3, _omitFieldNames ? '' : 'since',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aI(4, _omitFieldNames ? '' : 'failedPolls')
    ..aI(5, _omitFieldNames ? '' : 'accessFailures')
    ..aI(6, _omitFieldNames ? '' : 'consecutiveBehind')
    ..aOB(7, _omitFieldNames ? '' : 'inBacklog')
    ..aI(8, _omitFieldNames ? '' : 'lastStatusCode')
    ..aOS(9, _omitFieldNames ? '' : 'lastSkippedFrom')
    ..aOS(10, _omitFieldNames ? '' : 'lastSkippedTo')
    ..aInt64(11, _omitFieldNames ? '' : 'behindPollsTotal')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchStreamStatus clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchStreamStatus copyWith(void Function(WatchStreamStatus) updates) =>
      super.copyWith((message) => updates(message as WatchStreamStatus))
          as WatchStreamStatus;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use WatchStreamStatus() / WatchStreamStatus.new instead')
  static WatchStreamStatus create() => WatchStreamStatus._();
  static $pb.GeneratedMessage $_createMessage() => WatchStreamStatus._();
  @$core.override
  WatchStreamStatus createEmptyInstance() => WatchStreamStatus._();
  @$core.pragma('dart2js:noInline')
  static WatchStreamStatus getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<WatchStreamStatus>(
          WatchStreamStatus.$_createMessage);
  static WatchStreamStatus? _defaultInstance;

  @$pb.TagNumber(1)
  $fixnum.Int64 get repoId => $_getI64(0);
  @$pb.TagNumber(1)
  set repoId($fixnum.Int64 value) => $_setInt64(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRepoId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRepoId() => $_clearField(1);

  /// "issues" or "comments".
  @$pb.TagNumber(2)
  $core.String get stream => $_getSZ(1);
  @$pb.TagNumber(2)
  set stream($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasStream() => $_has(1);
  @$pb.TagNumber(2)
  void clearStream() => $_clearField(2);

  @$pb.TagNumber(3)
  $1.Timestamp get since => $_getN(2);
  @$pb.TagNumber(3)
  set since($1.Timestamp value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasSince() => $_has(2);
  @$pb.TagNumber(3)
  void clearSince() => $_clearField(3);
  @$pb.TagNumber(3)
  $1.Timestamp ensureSince() => $_ensure(2);

  @$pb.TagNumber(4)
  $core.int get failedPolls => $_getIZ(3);
  @$pb.TagNumber(4)
  set failedPolls($core.int value) => $_setSignedInt32(3, value);
  @$pb.TagNumber(4)
  $core.bool hasFailedPolls() => $_has(3);
  @$pb.TagNumber(4)
  void clearFailedPolls() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.int get accessFailures => $_getIZ(4);
  @$pb.TagNumber(5)
  set accessFailures($core.int value) => $_setSignedInt32(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAccessFailures() => $_has(4);
  @$pb.TagNumber(5)
  void clearAccessFailures() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.int get consecutiveBehind => $_getIZ(5);
  @$pb.TagNumber(6)
  set consecutiveBehind($core.int value) => $_setSignedInt32(5, value);
  @$pb.TagNumber(6)
  $core.bool hasConsecutiveBehind() => $_has(5);
  @$pb.TagNumber(6)
  void clearConsecutiveBehind() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.bool get inBacklog => $_getBF(6);
  @$pb.TagNumber(7)
  set inBacklog($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasInBacklog() => $_has(6);
  @$pb.TagNumber(7)
  void clearInBacklog() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.int get lastStatusCode => $_getIZ(7);
  @$pb.TagNumber(8)
  set lastStatusCode($core.int value) => $_setSignedInt32(7, value);
  @$pb.TagNumber(8)
  $core.bool hasLastStatusCode() => $_has(7);
  @$pb.TagNumber(8)
  void clearLastStatusCode() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get lastSkippedFrom => $_getSZ(8);
  @$pb.TagNumber(9)
  set lastSkippedFrom($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasLastSkippedFrom() => $_has(8);
  @$pb.TagNumber(9)
  void clearLastSkippedFrom() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get lastSkippedTo => $_getSZ(9);
  @$pb.TagNumber(10)
  set lastSkippedTo($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasLastSkippedTo() => $_has(9);
  @$pb.TagNumber(10)
  void clearLastSkippedTo() => $_clearField(10);

  @$pb.TagNumber(11)
  $fixnum.Int64 get behindPollsTotal => $_getI64(10);
  @$pb.TagNumber(11)
  set behindPollsTotal($fixnum.Int64 value) => $_setInt64(10, value);
  @$pb.TagNumber(11)
  $core.bool hasBehindPollsTotal() => $_has(10);
  @$pb.TagNumber(11)
  void clearBehindPollsTotal() => $_clearField(11);
}

/// Owner-authored proactive GitHub watch rule.
class Watch extends $pb.GeneratedMessage {
  factory Watch({
    $core.String? watchId,
    $core.String? name,
    $core.String? connectionId,
    $core.bool? enabled,
    WatchMode? mode,
    WatchMode? effectiveMode,
    WatchActorScope? actorScope,
    $core.Iterable<$core.String>? eventKinds,
    $core.Iterable<WatchRepository>? repositories,
    $core.Iterable<WatchActor>? listedActors,
    $core.int? pollIntervalSeconds,
    $core.int? maxAdmittedPerHour,
    $fixnum.Int64? excerptBytes,
    WatchStatus? status,
    $core.bool? suspended,
    $core.String? suspendedCause,
    $1.Timestamp? suspendedAt,
    $core.bool? quietHeld,
    $fixnum.Int64? staleSkippedCount,
    $fixnum.Int64? malformedSkippedCount,
    $core.Iterable<WatchStreamStatus>? streams,
    $1.Timestamp? enabledAt,
    $1.Timestamp? createdAt,
    $1.Timestamp? updatedAt,
  }) {
    final result = Watch._();
    if (watchId != null) result.watchId = watchId;
    if (name != null) result.name = name;
    if (connectionId != null) result.connectionId = connectionId;
    if (enabled != null) result.enabled = enabled;
    if (mode != null) result.mode = mode;
    if (effectiveMode != null) result.effectiveMode = effectiveMode;
    if (actorScope != null) result.actorScope = actorScope;
    if (eventKinds != null) result.eventKinds.addAll(eventKinds);
    if (repositories != null) result.repositories.addAll(repositories);
    if (listedActors != null) result.listedActors.addAll(listedActors);
    if (pollIntervalSeconds != null)
      result.pollIntervalSeconds = pollIntervalSeconds;
    if (maxAdmittedPerHour != null)
      result.maxAdmittedPerHour = maxAdmittedPerHour;
    if (excerptBytes != null) result.excerptBytes = excerptBytes;
    if (status != null) result.status = status;
    if (suspended != null) result.suspended = suspended;
    if (suspendedCause != null) result.suspendedCause = suspendedCause;
    if (suspendedAt != null) result.suspendedAt = suspendedAt;
    if (quietHeld != null) result.quietHeld = quietHeld;
    if (staleSkippedCount != null) result.staleSkippedCount = staleSkippedCount;
    if (malformedSkippedCount != null)
      result.malformedSkippedCount = malformedSkippedCount;
    if (streams != null) result.streams.addAll(streams);
    if (enabledAt != null) result.enabledAt = enabledAt;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    return result;
  }

  Watch._();

  factory Watch.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Watch()..mergeFromBuffer(data, registry);
  factory Watch.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Watch()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Watch',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: Watch.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'watchId')
    ..aOS(2, _omitFieldNames ? '' : 'name')
    ..aOS(3, _omitFieldNames ? '' : 'connectionId')
    ..aOB(4, _omitFieldNames ? '' : 'enabled')
    ..aE<WatchMode>(5, _omitFieldNames ? '' : 'mode',
        enumValues: WatchMode.values)
    ..aE<WatchMode>(6, _omitFieldNames ? '' : 'effectiveMode',
        enumValues: WatchMode.values)
    ..aE<WatchActorScope>(7, _omitFieldNames ? '' : 'actorScope',
        enumValues: WatchActorScope.values)
    ..pPS(8, _omitFieldNames ? '' : 'eventKinds')
    ..pPM<WatchRepository>(9, _omitFieldNames ? '' : 'repositories',
        subBuilder: WatchRepository.$_createMessage)
    ..pPM<WatchActor>(10, _omitFieldNames ? '' : 'listedActors',
        subBuilder: WatchActor.$_createMessage)
    ..aI(11, _omitFieldNames ? '' : 'pollIntervalSeconds')
    ..aI(12, _omitFieldNames ? '' : 'maxAdmittedPerHour')
    ..aInt64(13, _omitFieldNames ? '' : 'excerptBytes')
    ..aE<WatchStatus>(14, _omitFieldNames ? '' : 'status',
        enumValues: WatchStatus.values)
    ..aOB(15, _omitFieldNames ? '' : 'suspended')
    ..aOS(16, _omitFieldNames ? '' : 'suspendedCause')
    ..aOM<$1.Timestamp>(17, _omitFieldNames ? '' : 'suspendedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOB(18, _omitFieldNames ? '' : 'quietHeld')
    ..aInt64(19, _omitFieldNames ? '' : 'staleSkippedCount')
    ..aInt64(20, _omitFieldNames ? '' : 'malformedSkippedCount')
    ..pPM<WatchStreamStatus>(21, _omitFieldNames ? '' : 'streams',
        subBuilder: WatchStreamStatus.$_createMessage)
    ..aOM<$1.Timestamp>(22, _omitFieldNames ? '' : 'enabledAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(23, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(24, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Watch clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Watch copyWith(void Function(Watch) updates) =>
      super.copyWith((message) => updates(message as Watch)) as Watch;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Watch() / Watch.new instead')
  static Watch create() => Watch._();
  static $pb.GeneratedMessage $_createMessage() => Watch._();
  @$core.override
  Watch createEmptyInstance() => Watch._();
  @$core.pragma('dart2js:noInline')
  static Watch getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Watch>(Watch.$_createMessage);
  static Watch? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get watchId => $_getSZ(0);
  @$pb.TagNumber(1)
  set watchId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasWatchId() => $_has(0);
  @$pb.TagNumber(1)
  void clearWatchId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get name => $_getSZ(1);
  @$pb.TagNumber(2)
  set name($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasName() => $_has(1);
  @$pb.TagNumber(2)
  void clearName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get connectionId => $_getSZ(2);
  @$pb.TagNumber(3)
  set connectionId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasConnectionId() => $_has(2);
  @$pb.TagNumber(3)
  void clearConnectionId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get enabled => $_getBF(3);
  @$pb.TagNumber(4)
  set enabled($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasEnabled() => $_has(3);
  @$pb.TagNumber(4)
  void clearEnabled() => $_clearField(4);

  @$pb.TagNumber(5)
  WatchMode get mode => $_getN(4);
  @$pb.TagNumber(5)
  set mode(WatchMode value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasMode() => $_has(4);
  @$pb.TagNumber(5)
  void clearMode() => $_clearField(5);

  /// Effective mode enforced by the server: reports OBSERVE whenever
  /// TURING_PROACTIVE_AUTO_ENABLED is false.
  @$pb.TagNumber(6)
  WatchMode get effectiveMode => $_getN(5);
  @$pb.TagNumber(6)
  set effectiveMode(WatchMode value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasEffectiveMode() => $_has(5);
  @$pb.TagNumber(6)
  void clearEffectiveMode() => $_clearField(6);

  @$pb.TagNumber(7)
  WatchActorScope get actorScope => $_getN(6);
  @$pb.TagNumber(7)
  set actorScope(WatchActorScope value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasActorScope() => $_has(6);
  @$pb.TagNumber(7)
  void clearActorScope() => $_clearField(7);

  /// Subset of "issue", "pull_request", "comment".
  @$pb.TagNumber(8)
  $pb.PbList<$core.String> get eventKinds => $_getList(7);

  @$pb.TagNumber(9)
  $pb.PbList<WatchRepository> get repositories => $_getList(8);

  @$pb.TagNumber(10)
  $pb.PbList<WatchActor> get listedActors => $_getList(9);

  @$pb.TagNumber(11)
  $core.int get pollIntervalSeconds => $_getIZ(10);
  @$pb.TagNumber(11)
  set pollIntervalSeconds($core.int value) => $_setSignedInt32(10, value);
  @$pb.TagNumber(11)
  $core.bool hasPollIntervalSeconds() => $_has(10);
  @$pb.TagNumber(11)
  void clearPollIntervalSeconds() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.int get maxAdmittedPerHour => $_getIZ(11);
  @$pb.TagNumber(12)
  set maxAdmittedPerHour($core.int value) => $_setSignedInt32(11, value);
  @$pb.TagNumber(12)
  $core.bool hasMaxAdmittedPerHour() => $_has(11);
  @$pb.TagNumber(12)
  void clearMaxAdmittedPerHour() => $_clearField(12);

  @$pb.TagNumber(13)
  $fixnum.Int64 get excerptBytes => $_getI64(12);
  @$pb.TagNumber(13)
  set excerptBytes($fixnum.Int64 value) => $_setInt64(12, value);
  @$pb.TagNumber(13)
  $core.bool hasExcerptBytes() => $_has(12);
  @$pb.TagNumber(13)
  void clearExcerptBytes() => $_clearField(13);

  @$pb.TagNumber(14)
  WatchStatus get status => $_getN(13);
  @$pb.TagNumber(14)
  set status(WatchStatus value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasStatus() => $_has(13);
  @$pb.TagNumber(14)
  void clearStatus() => $_clearField(14);

  @$pb.TagNumber(15)
  $core.bool get suspended => $_getBF(14);
  @$pb.TagNumber(15)
  set suspended($core.bool value) => $_setBool(14, value);
  @$pb.TagNumber(15)
  $core.bool hasSuspended() => $_has(14);
  @$pb.TagNumber(15)
  void clearSuspended() => $_clearField(15);

  @$pb.TagNumber(16)
  $core.String get suspendedCause => $_getSZ(15);
  @$pb.TagNumber(16)
  set suspendedCause($core.String value) => $_setString(15, value);
  @$pb.TagNumber(16)
  $core.bool hasSuspendedCause() => $_has(15);
  @$pb.TagNumber(16)
  void clearSuspendedCause() => $_clearField(16);

  @$pb.TagNumber(17)
  $1.Timestamp get suspendedAt => $_getN(16);
  @$pb.TagNumber(17)
  set suspendedAt($1.Timestamp value) => $_setField(17, value);
  @$pb.TagNumber(17)
  $core.bool hasSuspendedAt() => $_has(16);
  @$pb.TagNumber(17)
  void clearSuspendedAt() => $_clearField(17);
  @$pb.TagNumber(17)
  $1.Timestamp ensureSuspendedAt() => $_ensure(16);

  /// True when the owner's quiet switch (TUR-028) is currently holding polls.
  @$pb.TagNumber(18)
  $core.bool get quietHeld => $_getBF(17);
  @$pb.TagNumber(18)
  set quietHeld($core.bool value) => $_setBool(17, value);
  @$pb.TagNumber(18)
  $core.bool hasQuietHeld() => $_has(17);
  @$pb.TagNumber(18)
  void clearQuietHeld() => $_clearField(18);

  @$pb.TagNumber(19)
  $fixnum.Int64 get staleSkippedCount => $_getI64(18);
  @$pb.TagNumber(19)
  set staleSkippedCount($fixnum.Int64 value) => $_setInt64(18, value);
  @$pb.TagNumber(19)
  $core.bool hasStaleSkippedCount() => $_has(18);
  @$pb.TagNumber(19)
  void clearStaleSkippedCount() => $_clearField(19);

  @$pb.TagNumber(20)
  $fixnum.Int64 get malformedSkippedCount => $_getI64(19);
  @$pb.TagNumber(20)
  set malformedSkippedCount($fixnum.Int64 value) => $_setInt64(19, value);
  @$pb.TagNumber(20)
  $core.bool hasMalformedSkippedCount() => $_has(19);
  @$pb.TagNumber(20)
  void clearMalformedSkippedCount() => $_clearField(20);

  @$pb.TagNumber(21)
  $pb.PbList<WatchStreamStatus> get streams => $_getList(20);

  @$pb.TagNumber(22)
  $1.Timestamp get enabledAt => $_getN(21);
  @$pb.TagNumber(22)
  set enabledAt($1.Timestamp value) => $_setField(22, value);
  @$pb.TagNumber(22)
  $core.bool hasEnabledAt() => $_has(21);
  @$pb.TagNumber(22)
  void clearEnabledAt() => $_clearField(22);
  @$pb.TagNumber(22)
  $1.Timestamp ensureEnabledAt() => $_ensure(21);

  @$pb.TagNumber(23)
  $1.Timestamp get createdAt => $_getN(22);
  @$pb.TagNumber(23)
  set createdAt($1.Timestamp value) => $_setField(23, value);
  @$pb.TagNumber(23)
  $core.bool hasCreatedAt() => $_has(22);
  @$pb.TagNumber(23)
  void clearCreatedAt() => $_clearField(23);
  @$pb.TagNumber(23)
  $1.Timestamp ensureCreatedAt() => $_ensure(22);

  @$pb.TagNumber(24)
  $1.Timestamp get updatedAt => $_getN(23);
  @$pb.TagNumber(24)
  set updatedAt($1.Timestamp value) => $_setField(24, value);
  @$pb.TagNumber(24)
  $core.bool hasUpdatedAt() => $_has(23);
  @$pb.TagNumber(24)
  void clearUpdatedAt() => $_clearField(24);
  @$pb.TagNumber(24)
  $1.Timestamp ensureUpdatedAt() => $_ensure(23);
}

/// One matched event automation shown in a proposal's Start preview.
class WatchProposalMatch extends $pb.GeneratedMessage {
  factory WatchProposalMatch({
    $core.String? automationId,
    $core.String? automationName,
    $core.Iterable<$2.AutomationTool>? allowedTools,
    $core.bool? startable,
    $core.String? unstartableReason,
  }) {
    final result = WatchProposalMatch._();
    if (automationId != null) result.automationId = automationId;
    if (automationName != null) result.automationName = automationName;
    if (allowedTools != null) result.allowedTools.addAll(allowedTools);
    if (startable != null) result.startable = startable;
    if (unstartableReason != null) result.unstartableReason = unstartableReason;
    return result;
  }

  WatchProposalMatch._();

  factory WatchProposalMatch.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WatchProposalMatch()..mergeFromBuffer(data, registry);
  factory WatchProposalMatch.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WatchProposalMatch()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WatchProposalMatch',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: WatchProposalMatch.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'automationId')
    ..aOS(2, _omitFieldNames ? '' : 'automationName')
    ..pPM<$2.AutomationTool>(3, _omitFieldNames ? '' : 'allowedTools',
        subBuilder: $2.AutomationTool.$_createMessage)
    ..aOB(4, _omitFieldNames ? '' : 'startable')
    ..aOS(5, _omitFieldNames ? '' : 'unstartableReason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchProposalMatch clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchProposalMatch copyWith(void Function(WatchProposalMatch) updates) =>
      super.copyWith((message) => updates(message as WatchProposalMatch))
          as WatchProposalMatch;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use WatchProposalMatch() / WatchProposalMatch.new instead')
  static WatchProposalMatch create() => WatchProposalMatch._();
  static $pb.GeneratedMessage $_createMessage() => WatchProposalMatch._();
  @$core.override
  WatchProposalMatch createEmptyInstance() => WatchProposalMatch._();
  @$core.pragma('dart2js:noInline')
  static WatchProposalMatch getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<WatchProposalMatch>(
          WatchProposalMatch.$_createMessage);
  static WatchProposalMatch? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get automationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set automationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAutomationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAutomationId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get automationName => $_getSZ(1);
  @$pb.TagNumber(2)
  set automationName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAutomationName() => $_has(1);
  @$pb.TagNumber(2)
  void clearAutomationName() => $_clearField(2);

  @$pb.TagNumber(3)
  $pb.PbList<$2.AutomationTool> get allowedTools => $_getList(2);

  /// False when any allowlisted tool is not sandbox-confined (remote_url or
  /// third-party local_container).
  @$pb.TagNumber(4)
  $core.bool get startable => $_getBF(3);
  @$pb.TagNumber(4)
  set startable($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasStartable() => $_has(3);
  @$pb.TagNumber(4)
  void clearStartable() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get unstartableReason => $_getSZ(4);
  @$pb.TagNumber(5)
  set unstartableReason($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasUnstartableReason() => $_has(4);
  @$pb.TagNumber(5)
  void clearUnstartableReason() => $_clearField(5);
}

/// Full preview of one open watch proposal for two-step Start/Confirm or Dismiss.
class WatchProposal extends $pb.GeneratedMessage {
  factory WatchProposal({
    $core.String? threadId,
    $core.String? watchId,
    $core.String? watchName,
    $fixnum.Int64? repoId,
    $core.String? repository,
    $core.int? issueNumber,
    $core.String? eventId,
    $core.String? eventKind,
    $core.String? authorLogin,
    $core.bool? authorIsBot,
    $core.Iterable<$core.String>? labels,
    $core.String? excerpt,
    $core.String? excerptRevision,
    $core.bool? observeOnly,
    $core.String? status,
    $core.String? reason,
    $core.String? sessionId,
    $core.Iterable<WatchProposalMatch>? matches,
    $1.Timestamp? openedAt,
    $1.Timestamp? dismissedAt,
  }) {
    final result = WatchProposal._();
    if (threadId != null) result.threadId = threadId;
    if (watchId != null) result.watchId = watchId;
    if (watchName != null) result.watchName = watchName;
    if (repoId != null) result.repoId = repoId;
    if (repository != null) result.repository = repository;
    if (issueNumber != null) result.issueNumber = issueNumber;
    if (eventId != null) result.eventId = eventId;
    if (eventKind != null) result.eventKind = eventKind;
    if (authorLogin != null) result.authorLogin = authorLogin;
    if (authorIsBot != null) result.authorIsBot = authorIsBot;
    if (labels != null) result.labels.addAll(labels);
    if (excerpt != null) result.excerpt = excerpt;
    if (excerptRevision != null) result.excerptRevision = excerptRevision;
    if (observeOnly != null) result.observeOnly = observeOnly;
    if (status != null) result.status = status;
    if (reason != null) result.reason = reason;
    if (sessionId != null) result.sessionId = sessionId;
    if (matches != null) result.matches.addAll(matches);
    if (openedAt != null) result.openedAt = openedAt;
    if (dismissedAt != null) result.dismissedAt = dismissedAt;
    return result;
  }

  WatchProposal._();

  factory WatchProposal.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WatchProposal()..mergeFromBuffer(data, registry);
  factory WatchProposal.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WatchProposal()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WatchProposal',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: WatchProposal.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'threadId')
    ..aOS(2, _omitFieldNames ? '' : 'watchId')
    ..aOS(3, _omitFieldNames ? '' : 'watchName')
    ..aInt64(4, _omitFieldNames ? '' : 'repoId')
    ..aOS(5, _omitFieldNames ? '' : 'repository')
    ..aI(6, _omitFieldNames ? '' : 'issueNumber')
    ..aOS(7, _omitFieldNames ? '' : 'eventId')
    ..aOS(8, _omitFieldNames ? '' : 'eventKind')
    ..aOS(9, _omitFieldNames ? '' : 'authorLogin')
    ..aOB(10, _omitFieldNames ? '' : 'authorIsBot')
    ..pPS(11, _omitFieldNames ? '' : 'labels')
    ..aOS(12, _omitFieldNames ? '' : 'excerpt')
    ..aOS(13, _omitFieldNames ? '' : 'excerptRevision')
    ..aOB(14, _omitFieldNames ? '' : 'observeOnly')
    ..aOS(15, _omitFieldNames ? '' : 'status')
    ..aOS(16, _omitFieldNames ? '' : 'reason')
    ..aOS(17, _omitFieldNames ? '' : 'sessionId')
    ..pPM<WatchProposalMatch>(18, _omitFieldNames ? '' : 'matches',
        subBuilder: WatchProposalMatch.$_createMessage)
    ..aOM<$1.Timestamp>(19, _omitFieldNames ? '' : 'openedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(20, _omitFieldNames ? '' : 'dismissedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchProposal clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchProposal copyWith(void Function(WatchProposal) updates) =>
      super.copyWith((message) => updates(message as WatchProposal))
          as WatchProposal;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use WatchProposal() / WatchProposal.new instead')
  static WatchProposal create() => WatchProposal._();
  static $pb.GeneratedMessage $_createMessage() => WatchProposal._();
  @$core.override
  WatchProposal createEmptyInstance() => WatchProposal._();
  @$core.pragma('dart2js:noInline')
  static WatchProposal getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<WatchProposal>(
          WatchProposal.$_createMessage);
  static WatchProposal? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get threadId => $_getSZ(0);
  @$pb.TagNumber(1)
  set threadId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasThreadId() => $_has(0);
  @$pb.TagNumber(1)
  void clearThreadId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get watchId => $_getSZ(1);
  @$pb.TagNumber(2)
  set watchId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasWatchId() => $_has(1);
  @$pb.TagNumber(2)
  void clearWatchId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get watchName => $_getSZ(2);
  @$pb.TagNumber(3)
  set watchName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasWatchName() => $_has(2);
  @$pb.TagNumber(3)
  void clearWatchName() => $_clearField(3);

  @$pb.TagNumber(4)
  $fixnum.Int64 get repoId => $_getI64(3);
  @$pb.TagNumber(4)
  set repoId($fixnum.Int64 value) => $_setInt64(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRepoId() => $_has(3);
  @$pb.TagNumber(4)
  void clearRepoId() => $_clearField(4);

  /// Last-seen "owner/repo". Display only.
  @$pb.TagNumber(5)
  $core.String get repository => $_getSZ(4);
  @$pb.TagNumber(5)
  set repository($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasRepository() => $_has(4);
  @$pb.TagNumber(5)
  void clearRepository() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.int get issueNumber => $_getIZ(5);
  @$pb.TagNumber(6)
  set issueNumber($core.int value) => $_setSignedInt32(5, value);
  @$pb.TagNumber(6)
  $core.bool hasIssueNumber() => $_has(5);
  @$pb.TagNumber(6)
  void clearIssueNumber() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get eventId => $_getSZ(6);
  @$pb.TagNumber(7)
  set eventId($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasEventId() => $_has(6);
  @$pb.TagNumber(7)
  void clearEventId() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get eventKind => $_getSZ(7);
  @$pb.TagNumber(8)
  set eventKind($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasEventKind() => $_has(7);
  @$pb.TagNumber(8)
  void clearEventKind() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get authorLogin => $_getSZ(8);
  @$pb.TagNumber(9)
  set authorLogin($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasAuthorLogin() => $_has(8);
  @$pb.TagNumber(9)
  void clearAuthorLogin() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.bool get authorIsBot => $_getBF(9);
  @$pb.TagNumber(10)
  set authorIsBot($core.bool value) => $_setBool(9, value);
  @$pb.TagNumber(10)
  $core.bool hasAuthorIsBot() => $_has(9);
  @$pb.TagNumber(10)
  void clearAuthorIsBot() => $_clearField(10);

  @$pb.TagNumber(11)
  $pb.PbList<$core.String> get labels => $_getList(10);

  /// Plain-text bounded excerpt (<= 16 KiB, credential-redacted). Untrusted
  /// third-party text: always render as plain text.
  @$pb.TagNumber(12)
  $core.String get excerpt => $_getSZ(11);
  @$pb.TagNumber(12)
  set excerpt($core.String value) => $_setString(11, value);
  @$pb.TagNumber(12)
  $core.bool hasExcerpt() => $_has(11);
  @$pb.TagNumber(12)
  void clearExcerpt() => $_clearField(12);

  /// SHA-256 of the redacted decoded body. AcceptWatchProposal sends this back
  /// unchanged so an edit made since the preview opened refuses stale confirms.
  @$pb.TagNumber(13)
  $core.String get excerptRevision => $_getSZ(12);
  @$pb.TagNumber(13)
  set excerptRevision($core.String value) => $_setString(12, value);
  @$pb.TagNumber(13)
  $core.bool hasExcerptRevision() => $_has(12);
  @$pb.TagNumber(13)
  void clearExcerptRevision() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.bool get observeOnly => $_getBF(13);
  @$pb.TagNumber(14)
  set observeOnly($core.bool value) => $_setBool(13, value);
  @$pb.TagNumber(14)
  $core.bool hasObserveOnly() => $_has(13);
  @$pb.TagNumber(14)
  void clearObserveOnly() => $_clearField(14);

  @$pb.TagNumber(15)
  $core.String get status => $_getSZ(14);
  @$pb.TagNumber(15)
  set status($core.String value) => $_setString(14, value);
  @$pb.TagNumber(15)
  $core.bool hasStatus() => $_has(14);
  @$pb.TagNumber(15)
  void clearStatus() => $_clearField(15);

  @$pb.TagNumber(16)
  $core.String get reason => $_getSZ(15);
  @$pb.TagNumber(16)
  set reason($core.String value) => $_setString(15, value);
  @$pb.TagNumber(16)
  $core.bool hasReason() => $_has(15);
  @$pb.TagNumber(16)
  void clearReason() => $_clearField(16);

  @$pb.TagNumber(17)
  $core.String get sessionId => $_getSZ(16);
  @$pb.TagNumber(17)
  set sessionId($core.String value) => $_setString(16, value);
  @$pb.TagNumber(17)
  $core.bool hasSessionId() => $_has(16);
  @$pb.TagNumber(17)
  void clearSessionId() => $_clearField(17);

  @$pb.TagNumber(18)
  $pb.PbList<WatchProposalMatch> get matches => $_getList(17);

  @$pb.TagNumber(19)
  $1.Timestamp get openedAt => $_getN(18);
  @$pb.TagNumber(19)
  set openedAt($1.Timestamp value) => $_setField(19, value);
  @$pb.TagNumber(19)
  $core.bool hasOpenedAt() => $_has(18);
  @$pb.TagNumber(19)
  void clearOpenedAt() => $_clearField(19);
  @$pb.TagNumber(19)
  $1.Timestamp ensureOpenedAt() => $_ensure(18);

  @$pb.TagNumber(20)
  $1.Timestamp get dismissedAt => $_getN(19);
  @$pb.TagNumber(20)
  set dismissedAt($1.Timestamp value) => $_setField(20, value);
  @$pb.TagNumber(20)
  $core.bool hasDismissedAt() => $_has(19);
  @$pb.TagNumber(20)
  void clearDismissedAt() => $_clearField(20);
  @$pb.TagNumber(20)
  $1.Timestamp ensureDismissedAt() => $_ensure(19);
}

/// Summary of one watched external thread, including dismissed threads so the
/// owner can lift sticky dismissal with RewatchThread.
class WatchThread extends $pb.GeneratedMessage {
  factory WatchThread({
    $core.String? threadId,
    $core.String? watchId,
    $fixnum.Int64? repoId,
    $core.String? repository,
    $core.int? issueNumber,
    $core.String? sessionId,
    $core.String? proposalStatus,
    $1.Timestamp? dismissedAt,
    $fixnum.Int64? dismissGeneration,
    $1.Timestamp? updatedAt,
  }) {
    final result = WatchThread._();
    if (threadId != null) result.threadId = threadId;
    if (watchId != null) result.watchId = watchId;
    if (repoId != null) result.repoId = repoId;
    if (repository != null) result.repository = repository;
    if (issueNumber != null) result.issueNumber = issueNumber;
    if (sessionId != null) result.sessionId = sessionId;
    if (proposalStatus != null) result.proposalStatus = proposalStatus;
    if (dismissedAt != null) result.dismissedAt = dismissedAt;
    if (dismissGeneration != null) result.dismissGeneration = dismissGeneration;
    if (updatedAt != null) result.updatedAt = updatedAt;
    return result;
  }

  WatchThread._();

  factory WatchThread.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WatchThread()..mergeFromBuffer(data, registry);
  factory WatchThread.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      WatchThread()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'WatchThread',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: WatchThread.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'threadId')
    ..aOS(2, _omitFieldNames ? '' : 'watchId')
    ..aInt64(3, _omitFieldNames ? '' : 'repoId')
    ..aOS(4, _omitFieldNames ? '' : 'repository')
    ..aI(5, _omitFieldNames ? '' : 'issueNumber')
    ..aOS(6, _omitFieldNames ? '' : 'sessionId')
    ..aOS(7, _omitFieldNames ? '' : 'proposalStatus')
    ..aOM<$1.Timestamp>(8, _omitFieldNames ? '' : 'dismissedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aInt64(9, _omitFieldNames ? '' : 'dismissGeneration')
    ..aOM<$1.Timestamp>(10, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchThread clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  WatchThread copyWith(void Function(WatchThread) updates) =>
      super.copyWith((message) => updates(message as WatchThread))
          as WatchThread;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use WatchThread() / WatchThread.new instead')
  static WatchThread create() => WatchThread._();
  static $pb.GeneratedMessage $_createMessage() => WatchThread._();
  @$core.override
  WatchThread createEmptyInstance() => WatchThread._();
  @$core.pragma('dart2js:noInline')
  static WatchThread getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<WatchThread>(
          WatchThread.$_createMessage);
  static WatchThread? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get threadId => $_getSZ(0);
  @$pb.TagNumber(1)
  set threadId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasThreadId() => $_has(0);
  @$pb.TagNumber(1)
  void clearThreadId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get watchId => $_getSZ(1);
  @$pb.TagNumber(2)
  set watchId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasWatchId() => $_has(1);
  @$pb.TagNumber(2)
  void clearWatchId() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get repoId => $_getI64(2);
  @$pb.TagNumber(3)
  set repoId($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRepoId() => $_has(2);
  @$pb.TagNumber(3)
  void clearRepoId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get repository => $_getSZ(3);
  @$pb.TagNumber(4)
  set repository($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRepository() => $_has(3);
  @$pb.TagNumber(4)
  void clearRepository() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.int get issueNumber => $_getIZ(4);
  @$pb.TagNumber(5)
  set issueNumber($core.int value) => $_setSignedInt32(4, value);
  @$pb.TagNumber(5)
  $core.bool hasIssueNumber() => $_has(4);
  @$pb.TagNumber(5)
  void clearIssueNumber() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get sessionId => $_getSZ(5);
  @$pb.TagNumber(6)
  set sessionId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasSessionId() => $_has(5);
  @$pb.TagNumber(6)
  void clearSessionId() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get proposalStatus => $_getSZ(6);
  @$pb.TagNumber(7)
  set proposalStatus($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasProposalStatus() => $_has(6);
  @$pb.TagNumber(7)
  void clearProposalStatus() => $_clearField(7);

  @$pb.TagNumber(8)
  $1.Timestamp get dismissedAt => $_getN(7);
  @$pb.TagNumber(8)
  set dismissedAt($1.Timestamp value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasDismissedAt() => $_has(7);
  @$pb.TagNumber(8)
  void clearDismissedAt() => $_clearField(8);
  @$pb.TagNumber(8)
  $1.Timestamp ensureDismissedAt() => $_ensure(7);

  @$pb.TagNumber(9)
  $fixnum.Int64 get dismissGeneration => $_getI64(8);
  @$pb.TagNumber(9)
  set dismissGeneration($fixnum.Int64 value) => $_setInt64(8, value);
  @$pb.TagNumber(9)
  $core.bool hasDismissGeneration() => $_has(8);
  @$pb.TagNumber(9)
  void clearDismissGeneration() => $_clearField(9);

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
}

class CreateWatchRequest extends $pb.GeneratedMessage {
  factory CreateWatchRequest({
    $core.String? name,
    $core.String? connectionId,
    $core.Iterable<$core.String>? repositories,
    $core.Iterable<$core.String>? eventKinds,
    WatchActorScope? actorScope,
    $core.Iterable<$core.String>? listedActorLogins,
    $core.Iterable<$core.String>? listedBotLogins,
    $core.int? pollIntervalSeconds,
    $core.int? maxAdmittedPerHour,
  }) {
    final result = CreateWatchRequest._();
    if (name != null) result.name = name;
    if (connectionId != null) result.connectionId = connectionId;
    if (repositories != null) result.repositories.addAll(repositories);
    if (eventKinds != null) result.eventKinds.addAll(eventKinds);
    if (actorScope != null) result.actorScope = actorScope;
    if (listedActorLogins != null)
      result.listedActorLogins.addAll(listedActorLogins);
    if (listedBotLogins != null) result.listedBotLogins.addAll(listedBotLogins);
    if (pollIntervalSeconds != null)
      result.pollIntervalSeconds = pollIntervalSeconds;
    if (maxAdmittedPerHour != null)
      result.maxAdmittedPerHour = maxAdmittedPerHour;
    return result;
  }

  CreateWatchRequest._();

  factory CreateWatchRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateWatchRequest()..mergeFromBuffer(data, registry);
  factory CreateWatchRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateWatchRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateWatchRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CreateWatchRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'name')
    ..aOS(2, _omitFieldNames ? '' : 'connectionId')
    ..pPS(3, _omitFieldNames ? '' : 'repositories')
    ..pPS(4, _omitFieldNames ? '' : 'eventKinds')
    ..aE<WatchActorScope>(5, _omitFieldNames ? '' : 'actorScope',
        enumValues: WatchActorScope.values)
    ..pPS(6, _omitFieldNames ? '' : 'listedActorLogins')
    ..pPS(7, _omitFieldNames ? '' : 'listedBotLogins')
    ..aI(8, _omitFieldNames ? '' : 'pollIntervalSeconds')
    ..aI(9, _omitFieldNames ? '' : 'maxAdmittedPerHour')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateWatchRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateWatchRequest copyWith(void Function(CreateWatchRequest) updates) =>
      super.copyWith((message) => updates(message as CreateWatchRequest))
          as CreateWatchRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use CreateWatchRequest() / CreateWatchRequest.new instead')
  static CreateWatchRequest create() => CreateWatchRequest._();
  static $pb.GeneratedMessage $_createMessage() => CreateWatchRequest._();
  @$core.override
  CreateWatchRequest createEmptyInstance() => CreateWatchRequest._();
  @$core.pragma('dart2js:noInline')
  static CreateWatchRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateWatchRequest>(
          CreateWatchRequest.$_createMessage);
  static CreateWatchRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get name => $_getSZ(0);
  @$pb.TagNumber(1)
  set name($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasName() => $_has(0);
  @$pb.TagNumber(1)
  void clearName() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get connectionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set connectionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasConnectionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearConnectionId() => $_clearField(2);

  /// Repository "owner/repo" strings, each resolved to its numeric GitHub id
  /// at save time through the watch's connection. At most 10.
  @$pb.TagNumber(3)
  $pb.PbList<$core.String> get repositories => $_getList(2);

  /// Non-empty subset of "issue", "pull_request", "comment".
  @$pb.TagNumber(4)
  $pb.PbList<$core.String> get eventKinds => $_getList(3);

  @$pb.TagNumber(5)
  WatchActorScope get actorScope => $_getN(4);
  @$pb.TagNumber(5)
  set actorScope(WatchActorScope value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasActorScope() => $_has(4);
  @$pb.TagNumber(5)
  void clearActorScope() => $_clearField(5);

  /// Non-bot GitHub logins resolved to numeric user ids at save time.
  @$pb.TagNumber(6)
  $pb.PbList<$core.String> get listedActorLogins => $_getList(5);

  /// Bot GitHub logins resolved to numeric user ids at save time.
  @$pb.TagNumber(7)
  $pb.PbList<$core.String> get listedBotLogins => $_getList(6);

  /// Poll cadence in seconds (0 = default 300; minimum 60).
  @$pb.TagNumber(8)
  $core.int get pollIntervalSeconds => $_getIZ(7);
  @$pb.TagNumber(8)
  set pollIntervalSeconds($core.int value) => $_setSignedInt32(7, value);
  @$pb.TagNumber(8)
  $core.bool hasPollIntervalSeconds() => $_has(7);
  @$pb.TagNumber(8)
  void clearPollIntervalSeconds() => $_clearField(8);

  /// Hourly admission cap (0 = default 60; maximum 1000).
  @$pb.TagNumber(9)
  $core.int get maxAdmittedPerHour => $_getIZ(8);
  @$pb.TagNumber(9)
  set maxAdmittedPerHour($core.int value) => $_setSignedInt32(8, value);
  @$pb.TagNumber(9)
  $core.bool hasMaxAdmittedPerHour() => $_has(8);
  @$pb.TagNumber(9)
  void clearMaxAdmittedPerHour() => $_clearField(9);
}

class UpdateWatchRequest extends $pb.GeneratedMessage {
  factory UpdateWatchRequest({
    $core.String? watchId,
    $core.String? name,
    $core.Iterable<$core.String>? repositories,
    $core.Iterable<$core.String>? eventKinds,
    WatchActorScope? actorScope,
    $core.Iterable<$core.String>? listedActorLogins,
    $core.Iterable<$core.String>? listedBotLogins,
    $core.int? pollIntervalSeconds,
    $core.int? maxAdmittedPerHour,
  }) {
    final result = UpdateWatchRequest._();
    if (watchId != null) result.watchId = watchId;
    if (name != null) result.name = name;
    if (repositories != null) result.repositories.addAll(repositories);
    if (eventKinds != null) result.eventKinds.addAll(eventKinds);
    if (actorScope != null) result.actorScope = actorScope;
    if (listedActorLogins != null)
      result.listedActorLogins.addAll(listedActorLogins);
    if (listedBotLogins != null) result.listedBotLogins.addAll(listedBotLogins);
    if (pollIntervalSeconds != null)
      result.pollIntervalSeconds = pollIntervalSeconds;
    if (maxAdmittedPerHour != null)
      result.maxAdmittedPerHour = maxAdmittedPerHour;
    return result;
  }

  UpdateWatchRequest._();

  factory UpdateWatchRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateWatchRequest()..mergeFromBuffer(data, registry);
  factory UpdateWatchRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateWatchRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UpdateWatchRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: UpdateWatchRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'watchId')
    ..aOS(2, _omitFieldNames ? '' : 'name')
    ..pPS(3, _omitFieldNames ? '' : 'repositories')
    ..pPS(4, _omitFieldNames ? '' : 'eventKinds')
    ..aE<WatchActorScope>(5, _omitFieldNames ? '' : 'actorScope',
        enumValues: WatchActorScope.values)
    ..pPS(6, _omitFieldNames ? '' : 'listedActorLogins')
    ..pPS(7, _omitFieldNames ? '' : 'listedBotLogins')
    ..aI(8, _omitFieldNames ? '' : 'pollIntervalSeconds')
    ..aI(9, _omitFieldNames ? '' : 'maxAdmittedPerHour')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateWatchRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateWatchRequest copyWith(void Function(UpdateWatchRequest) updates) =>
      super.copyWith((message) => updates(message as UpdateWatchRequest))
          as UpdateWatchRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use UpdateWatchRequest() / UpdateWatchRequest.new instead')
  static UpdateWatchRequest create() => UpdateWatchRequest._();
  static $pb.GeneratedMessage $_createMessage() => UpdateWatchRequest._();
  @$core.override
  UpdateWatchRequest createEmptyInstance() => UpdateWatchRequest._();
  @$core.pragma('dart2js:noInline')
  static UpdateWatchRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UpdateWatchRequest>(
          UpdateWatchRequest.$_createMessage);
  static UpdateWatchRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get watchId => $_getSZ(0);
  @$pb.TagNumber(1)
  set watchId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasWatchId() => $_has(0);
  @$pb.TagNumber(1)
  void clearWatchId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get name => $_getSZ(1);
  @$pb.TagNumber(2)
  set name($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasName() => $_has(1);
  @$pb.TagNumber(2)
  void clearName() => $_clearField(2);

  @$pb.TagNumber(3)
  $pb.PbList<$core.String> get repositories => $_getList(2);

  @$pb.TagNumber(4)
  $pb.PbList<$core.String> get eventKinds => $_getList(3);

  @$pb.TagNumber(5)
  WatchActorScope get actorScope => $_getN(4);
  @$pb.TagNumber(5)
  set actorScope(WatchActorScope value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasActorScope() => $_has(4);
  @$pb.TagNumber(5)
  void clearActorScope() => $_clearField(5);

  @$pb.TagNumber(6)
  $pb.PbList<$core.String> get listedActorLogins => $_getList(5);

  @$pb.TagNumber(7)
  $pb.PbList<$core.String> get listedBotLogins => $_getList(6);

  @$pb.TagNumber(8)
  $core.int get pollIntervalSeconds => $_getIZ(7);
  @$pb.TagNumber(8)
  set pollIntervalSeconds($core.int value) => $_setSignedInt32(7, value);
  @$pb.TagNumber(8)
  $core.bool hasPollIntervalSeconds() => $_has(7);
  @$pb.TagNumber(8)
  void clearPollIntervalSeconds() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.int get maxAdmittedPerHour => $_getIZ(8);
  @$pb.TagNumber(9)
  set maxAdmittedPerHour($core.int value) => $_setSignedInt32(8, value);
  @$pb.TagNumber(9)
  $core.bool hasMaxAdmittedPerHour() => $_has(8);
  @$pb.TagNumber(9)
  void clearMaxAdmittedPerHour() => $_clearField(9);
}

class GetWatchRequest extends $pb.GeneratedMessage {
  factory GetWatchRequest({
    $core.String? watchId,
  }) {
    final result = GetWatchRequest._();
    if (watchId != null) result.watchId = watchId;
    return result;
  }

  GetWatchRequest._();

  factory GetWatchRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetWatchRequest()..mergeFromBuffer(data, registry);
  factory GetWatchRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetWatchRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetWatchRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetWatchRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'watchId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetWatchRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetWatchRequest copyWith(void Function(GetWatchRequest) updates) =>
      super.copyWith((message) => updates(message as GetWatchRequest))
          as GetWatchRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use GetWatchRequest() / GetWatchRequest.new instead')
  static GetWatchRequest create() => GetWatchRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetWatchRequest._();
  @$core.override
  GetWatchRequest createEmptyInstance() => GetWatchRequest._();
  @$core.pragma('dart2js:noInline')
  static GetWatchRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<GetWatchRequest>(
          GetWatchRequest.$_createMessage);
  static GetWatchRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get watchId => $_getSZ(0);
  @$pb.TagNumber(1)
  set watchId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasWatchId() => $_has(0);
  @$pb.TagNumber(1)
  void clearWatchId() => $_clearField(1);
}

class ListWatchesRequest extends $pb.GeneratedMessage {
  factory ListWatchesRequest() => ListWatchesRequest._();

  ListWatchesRequest._();

  factory ListWatchesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWatchesRequest()..mergeFromBuffer(data, registry);
  factory ListWatchesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWatchesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListWatchesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListWatchesRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWatchesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWatchesRequest copyWith(void Function(ListWatchesRequest) updates) =>
      super.copyWith((message) => updates(message as ListWatchesRequest))
          as ListWatchesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ListWatchesRequest() / ListWatchesRequest.new instead')
  static ListWatchesRequest create() => ListWatchesRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListWatchesRequest._();
  @$core.override
  ListWatchesRequest createEmptyInstance() => ListWatchesRequest._();
  @$core.pragma('dart2js:noInline')
  static ListWatchesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListWatchesRequest>(
          ListWatchesRequest.$_createMessage);
  static ListWatchesRequest? _defaultInstance;
}

class ListWatchesResponse extends $pb.GeneratedMessage {
  factory ListWatchesResponse({
    $core.Iterable<Watch>? watches,
    $core.bool? autoModeAvailable,
    $core.bool? quietActive,
  }) {
    final result = ListWatchesResponse._();
    if (watches != null) result.watches.addAll(watches);
    if (autoModeAvailable != null) result.autoModeAvailable = autoModeAvailable;
    if (quietActive != null) result.quietActive = quietActive;
    return result;
  }

  ListWatchesResponse._();

  factory ListWatchesResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWatchesResponse()..mergeFromBuffer(data, registry);
  factory ListWatchesResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWatchesResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListWatchesResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListWatchesResponse.$_createMessage)
    ..pPM<Watch>(1, _omitFieldNames ? '' : 'watches',
        subBuilder: Watch.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'autoModeAvailable')
    ..aOB(3, _omitFieldNames ? '' : 'quietActive')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWatchesResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWatchesResponse copyWith(void Function(ListWatchesResponse) updates) =>
      super.copyWith((message) => updates(message as ListWatchesResponse))
          as ListWatchesResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use ListWatchesResponse() / ListWatchesResponse.new instead')
  static ListWatchesResponse create() => ListWatchesResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListWatchesResponse._();
  @$core.override
  ListWatchesResponse createEmptyInstance() => ListWatchesResponse._();
  @$core.pragma('dart2js:noInline')
  static ListWatchesResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListWatchesResponse>(
          ListWatchesResponse.$_createMessage);
  static ListWatchesResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<Watch> get watches => $_getList(0);

  /// True when TURING_PROACTIVE_AUTO_ENABLED is on for this orchestrator.
  @$pb.TagNumber(2)
  $core.bool get autoModeAvailable => $_getBF(1);
  @$pb.TagNumber(2)
  set autoModeAvailable($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAutoModeAvailable() => $_has(1);
  @$pb.TagNumber(2)
  void clearAutoModeAvailable() => $_clearField(2);

  /// True when the owner's quiet switch (TUR-028) is currently active.
  @$pb.TagNumber(3)
  $core.bool get quietActive => $_getBF(2);
  @$pb.TagNumber(3)
  set quietActive($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasQuietActive() => $_has(2);
  @$pb.TagNumber(3)
  void clearQuietActive() => $_clearField(3);
}

class SetWatchEnabledRequest extends $pb.GeneratedMessage {
  factory SetWatchEnabledRequest({
    $core.String? watchId,
    $core.bool? enabled,
  }) {
    final result = SetWatchEnabledRequest._();
    if (watchId != null) result.watchId = watchId;
    if (enabled != null) result.enabled = enabled;
    return result;
  }

  SetWatchEnabledRequest._();

  factory SetWatchEnabledRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetWatchEnabledRequest()..mergeFromBuffer(data, registry);
  factory SetWatchEnabledRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetWatchEnabledRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetWatchEnabledRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetWatchEnabledRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'watchId')
    ..aOB(2, _omitFieldNames ? '' : 'enabled')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetWatchEnabledRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetWatchEnabledRequest copyWith(
          void Function(SetWatchEnabledRequest) updates) =>
      super.copyWith((message) => updates(message as SetWatchEnabledRequest))
          as SetWatchEnabledRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetWatchEnabledRequest() / SetWatchEnabledRequest.new instead')
  static SetWatchEnabledRequest create() => SetWatchEnabledRequest._();
  static $pb.GeneratedMessage $_createMessage() => SetWatchEnabledRequest._();
  @$core.override
  SetWatchEnabledRequest createEmptyInstance() => SetWatchEnabledRequest._();
  @$core.pragma('dart2js:noInline')
  static SetWatchEnabledRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetWatchEnabledRequest>(
          SetWatchEnabledRequest.$_createMessage);
  static SetWatchEnabledRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get watchId => $_getSZ(0);
  @$pb.TagNumber(1)
  set watchId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasWatchId() => $_has(0);
  @$pb.TagNumber(1)
  void clearWatchId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get enabled => $_getBF(1);
  @$pb.TagNumber(2)
  set enabled($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEnabled() => $_has(1);
  @$pb.TagNumber(2)
  void clearEnabled() => $_clearField(2);
}

class SetWatchModeRequest extends $pb.GeneratedMessage {
  factory SetWatchModeRequest({
    $core.String? watchId,
    WatchMode? mode,
    $core.bool? autoAcknowledged,
  }) {
    final result = SetWatchModeRequest._();
    if (watchId != null) result.watchId = watchId;
    if (mode != null) result.mode = mode;
    if (autoAcknowledged != null) result.autoAcknowledged = autoAcknowledged;
    return result;
  }

  SetWatchModeRequest._();

  factory SetWatchModeRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetWatchModeRequest()..mergeFromBuffer(data, registry);
  factory SetWatchModeRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetWatchModeRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetWatchModeRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetWatchModeRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'watchId')
    ..aE<WatchMode>(2, _omitFieldNames ? '' : 'mode',
        enumValues: WatchMode.values)
    ..aOB(3, _omitFieldNames ? '' : 'autoAcknowledged')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetWatchModeRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetWatchModeRequest copyWith(void Function(SetWatchModeRequest) updates) =>
      super.copyWith((message) => updates(message as SetWatchModeRequest))
          as SetWatchModeRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use SetWatchModeRequest() / SetWatchModeRequest.new instead')
  static SetWatchModeRequest create() => SetWatchModeRequest._();
  static $pb.GeneratedMessage $_createMessage() => SetWatchModeRequest._();
  @$core.override
  SetWatchModeRequest createEmptyInstance() => SetWatchModeRequest._();
  @$core.pragma('dart2js:noInline')
  static SetWatchModeRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetWatchModeRequest>(
          SetWatchModeRequest.$_createMessage);
  static SetWatchModeRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get watchId => $_getSZ(0);
  @$pb.TagNumber(1)
  set watchId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasWatchId() => $_has(0);
  @$pb.TagNumber(1)
  void clearWatchId() => $_clearField(1);

  @$pb.TagNumber(2)
  WatchMode get mode => $_getN(1);
  @$pb.TagNumber(2)
  set mode(WatchMode value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasMode() => $_has(1);
  @$pb.TagNumber(2)
  void clearMode() => $_clearField(2);

  /// Required and audited when switching to WATCH_MODE_AUTO.
  @$pb.TagNumber(3)
  $core.bool get autoAcknowledged => $_getBF(2);
  @$pb.TagNumber(3)
  set autoAcknowledged($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAutoAcknowledged() => $_has(2);
  @$pb.TagNumber(3)
  void clearAutoAcknowledged() => $_clearField(3);
}

class ResumeWatchRequest extends $pb.GeneratedMessage {
  factory ResumeWatchRequest({
    $core.String? watchId,
  }) {
    final result = ResumeWatchRequest._();
    if (watchId != null) result.watchId = watchId;
    return result;
  }

  ResumeWatchRequest._();

  factory ResumeWatchRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ResumeWatchRequest()..mergeFromBuffer(data, registry);
  factory ResumeWatchRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ResumeWatchRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ResumeWatchRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ResumeWatchRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'watchId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResumeWatchRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ResumeWatchRequest copyWith(void Function(ResumeWatchRequest) updates) =>
      super.copyWith((message) => updates(message as ResumeWatchRequest))
          as ResumeWatchRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ResumeWatchRequest() / ResumeWatchRequest.new instead')
  static ResumeWatchRequest create() => ResumeWatchRequest._();
  static $pb.GeneratedMessage $_createMessage() => ResumeWatchRequest._();
  @$core.override
  ResumeWatchRequest createEmptyInstance() => ResumeWatchRequest._();
  @$core.pragma('dart2js:noInline')
  static ResumeWatchRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ResumeWatchRequest>(
          ResumeWatchRequest.$_createMessage);
  static ResumeWatchRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get watchId => $_getSZ(0);
  @$pb.TagNumber(1)
  set watchId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasWatchId() => $_has(0);
  @$pb.TagNumber(1)
  void clearWatchId() => $_clearField(1);
}

class DeleteWatchRequest extends $pb.GeneratedMessage {
  factory DeleteWatchRequest({
    $core.String? watchId,
  }) {
    final result = DeleteWatchRequest._();
    if (watchId != null) result.watchId = watchId;
    return result;
  }

  DeleteWatchRequest._();

  factory DeleteWatchRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteWatchRequest()..mergeFromBuffer(data, registry);
  factory DeleteWatchRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteWatchRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteWatchRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteWatchRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'watchId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteWatchRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteWatchRequest copyWith(void Function(DeleteWatchRequest) updates) =>
      super.copyWith((message) => updates(message as DeleteWatchRequest))
          as DeleteWatchRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use DeleteWatchRequest() / DeleteWatchRequest.new instead')
  static DeleteWatchRequest create() => DeleteWatchRequest._();
  static $pb.GeneratedMessage $_createMessage() => DeleteWatchRequest._();
  @$core.override
  DeleteWatchRequest createEmptyInstance() => DeleteWatchRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteWatchRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteWatchRequest>(
          DeleteWatchRequest.$_createMessage);
  static DeleteWatchRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get watchId => $_getSZ(0);
  @$pb.TagNumber(1)
  set watchId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasWatchId() => $_has(0);
  @$pb.TagNumber(1)
  void clearWatchId() => $_clearField(1);
}

class DeleteWatchResponse extends $pb.GeneratedMessage {
  factory DeleteWatchResponse() => DeleteWatchResponse._();

  DeleteWatchResponse._();

  factory DeleteWatchResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteWatchResponse()..mergeFromBuffer(data, registry);
  factory DeleteWatchResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteWatchResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteWatchResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteWatchResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteWatchResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteWatchResponse copyWith(void Function(DeleteWatchResponse) updates) =>
      super.copyWith((message) => updates(message as DeleteWatchResponse))
          as DeleteWatchResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use DeleteWatchResponse() / DeleteWatchResponse.new instead')
  static DeleteWatchResponse create() => DeleteWatchResponse._();
  static $pb.GeneratedMessage $_createMessage() => DeleteWatchResponse._();
  @$core.override
  DeleteWatchResponse createEmptyInstance() => DeleteWatchResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteWatchResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteWatchResponse>(
          DeleteWatchResponse.$_createMessage);
  static DeleteWatchResponse? _defaultInstance;
}

class ListWatchProposalsRequest extends $pb.GeneratedMessage {
  factory ListWatchProposalsRequest({
    $core.String? watchId,
  }) {
    final result = ListWatchProposalsRequest._();
    if (watchId != null) result.watchId = watchId;
    return result;
  }

  ListWatchProposalsRequest._();

  factory ListWatchProposalsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWatchProposalsRequest()..mergeFromBuffer(data, registry);
  factory ListWatchProposalsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWatchProposalsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListWatchProposalsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListWatchProposalsRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'watchId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWatchProposalsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWatchProposalsRequest copyWith(
          void Function(ListWatchProposalsRequest) updates) =>
      super.copyWith((message) => updates(message as ListWatchProposalsRequest))
          as ListWatchProposalsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListWatchProposalsRequest() / ListWatchProposalsRequest.new instead')
  static ListWatchProposalsRequest create() => ListWatchProposalsRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListWatchProposalsRequest._();
  @$core.override
  ListWatchProposalsRequest createEmptyInstance() =>
      ListWatchProposalsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListWatchProposalsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListWatchProposalsRequest>(
          ListWatchProposalsRequest.$_createMessage);
  static ListWatchProposalsRequest? _defaultInstance;

  /// Optional filter to one watch.
  @$pb.TagNumber(1)
  $core.String get watchId => $_getSZ(0);
  @$pb.TagNumber(1)
  set watchId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasWatchId() => $_has(0);
  @$pb.TagNumber(1)
  void clearWatchId() => $_clearField(1);
}

class ListWatchProposalsResponse extends $pb.GeneratedMessage {
  factory ListWatchProposalsResponse({
    $core.Iterable<WatchProposal>? proposals,
  }) {
    final result = ListWatchProposalsResponse._();
    if (proposals != null) result.proposals.addAll(proposals);
    return result;
  }

  ListWatchProposalsResponse._();

  factory ListWatchProposalsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWatchProposalsResponse()..mergeFromBuffer(data, registry);
  factory ListWatchProposalsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWatchProposalsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListWatchProposalsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListWatchProposalsResponse.$_createMessage)
    ..pPM<WatchProposal>(1, _omitFieldNames ? '' : 'proposals',
        subBuilder: WatchProposal.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWatchProposalsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWatchProposalsResponse copyWith(
          void Function(ListWatchProposalsResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListWatchProposalsResponse))
          as ListWatchProposalsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListWatchProposalsResponse() / ListWatchProposalsResponse.new instead')
  static ListWatchProposalsResponse create() => ListWatchProposalsResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListWatchProposalsResponse._();
  @$core.override
  ListWatchProposalsResponse createEmptyInstance() =>
      ListWatchProposalsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListWatchProposalsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListWatchProposalsResponse>(
          ListWatchProposalsResponse.$_createMessage);
  static ListWatchProposalsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<WatchProposal> get proposals => $_getList(0);
}

class GetWatchProposalRequest extends $pb.GeneratedMessage {
  factory GetWatchProposalRequest({
    $core.String? threadId,
  }) {
    final result = GetWatchProposalRequest._();
    if (threadId != null) result.threadId = threadId;
    return result;
  }

  GetWatchProposalRequest._();

  factory GetWatchProposalRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetWatchProposalRequest()..mergeFromBuffer(data, registry);
  factory GetWatchProposalRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetWatchProposalRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetWatchProposalRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetWatchProposalRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'threadId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetWatchProposalRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetWatchProposalRequest copyWith(
          void Function(GetWatchProposalRequest) updates) =>
      super.copyWith((message) => updates(message as GetWatchProposalRequest))
          as GetWatchProposalRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetWatchProposalRequest() / GetWatchProposalRequest.new instead')
  static GetWatchProposalRequest create() => GetWatchProposalRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetWatchProposalRequest._();
  @$core.override
  GetWatchProposalRequest createEmptyInstance() => GetWatchProposalRequest._();
  @$core.pragma('dart2js:noInline')
  static GetWatchProposalRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetWatchProposalRequest>(
          GetWatchProposalRequest.$_createMessage);
  static GetWatchProposalRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get threadId => $_getSZ(0);
  @$pb.TagNumber(1)
  set threadId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasThreadId() => $_has(0);
  @$pb.TagNumber(1)
  void clearThreadId() => $_clearField(1);
}

class AcceptWatchProposalRequest extends $pb.GeneratedMessage {
  factory AcceptWatchProposalRequest({
    $core.String? threadId,
    $core.String? excerptRevision,
    $core.String? automationId,
  }) {
    final result = AcceptWatchProposalRequest._();
    if (threadId != null) result.threadId = threadId;
    if (excerptRevision != null) result.excerptRevision = excerptRevision;
    if (automationId != null) result.automationId = automationId;
    return result;
  }

  AcceptWatchProposalRequest._();

  factory AcceptWatchProposalRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AcceptWatchProposalRequest()..mergeFromBuffer(data, registry);
  factory AcceptWatchProposalRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AcceptWatchProposalRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AcceptWatchProposalRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: AcceptWatchProposalRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'threadId')
    ..aOS(2, _omitFieldNames ? '' : 'excerptRevision')
    ..aOS(3, _omitFieldNames ? '' : 'automationId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AcceptWatchProposalRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AcceptWatchProposalRequest copyWith(
          void Function(AcceptWatchProposalRequest) updates) =>
      super.copyWith(
              (message) => updates(message as AcceptWatchProposalRequest))
          as AcceptWatchProposalRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AcceptWatchProposalRequest() / AcceptWatchProposalRequest.new instead')
  static AcceptWatchProposalRequest create() => AcceptWatchProposalRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      AcceptWatchProposalRequest._();
  @$core.override
  AcceptWatchProposalRequest createEmptyInstance() =>
      AcceptWatchProposalRequest._();
  @$core.pragma('dart2js:noInline')
  static AcceptWatchProposalRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AcceptWatchProposalRequest>(
          AcceptWatchProposalRequest.$_createMessage);
  static AcceptWatchProposalRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get threadId => $_getSZ(0);
  @$pb.TagNumber(1)
  set threadId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasThreadId() => $_has(0);
  @$pb.TagNumber(1)
  void clearThreadId() => $_clearField(1);

  /// Exact excerpt_revision shown in the preview. Refused if an edit replaced
  /// the excerpt since.
  @$pb.TagNumber(2)
  $core.String get excerptRevision => $_getSZ(1);
  @$pb.TagNumber(2)
  set excerptRevision($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasExcerptRevision() => $_has(1);
  @$pb.TagNumber(2)
  void clearExcerptRevision() => $_clearField(2);

  /// Required when the proposal matched one or more event automations; empty
  /// only for an observe-only proposal with no matched event automation.
  @$pb.TagNumber(3)
  $core.String get automationId => $_getSZ(2);
  @$pb.TagNumber(3)
  set automationId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAutomationId() => $_has(2);
  @$pb.TagNumber(3)
  void clearAutomationId() => $_clearField(3);
}

class AcceptWatchProposalResponse extends $pb.GeneratedMessage {
  factory AcceptWatchProposalResponse({
    $core.String? sessionId,
    $core.String? runId,
    $core.String? jobId,
  }) {
    final result = AcceptWatchProposalResponse._();
    if (sessionId != null) result.sessionId = sessionId;
    if (runId != null) result.runId = runId;
    if (jobId != null) result.jobId = jobId;
    return result;
  }

  AcceptWatchProposalResponse._();

  factory AcceptWatchProposalResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AcceptWatchProposalResponse()..mergeFromBuffer(data, registry);
  factory AcceptWatchProposalResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AcceptWatchProposalResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AcceptWatchProposalResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: AcceptWatchProposalResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'runId')
    ..aOS(3, _omitFieldNames ? '' : 'jobId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AcceptWatchProposalResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AcceptWatchProposalResponse copyWith(
          void Function(AcceptWatchProposalResponse) updates) =>
      super.copyWith(
              (message) => updates(message as AcceptWatchProposalResponse))
          as AcceptWatchProposalResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AcceptWatchProposalResponse() / AcceptWatchProposalResponse.new instead')
  static AcceptWatchProposalResponse create() =>
      AcceptWatchProposalResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      AcceptWatchProposalResponse._();
  @$core.override
  AcceptWatchProposalResponse createEmptyInstance() =>
      AcceptWatchProposalResponse._();
  @$core.pragma('dart2js:noInline')
  static AcceptWatchProposalResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AcceptWatchProposalResponse>(
          AcceptWatchProposalResponse.$_createMessage);
  static AcceptWatchProposalResponse? _defaultInstance;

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
  $core.String get jobId => $_getSZ(2);
  @$pb.TagNumber(3)
  set jobId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasJobId() => $_has(2);
  @$pb.TagNumber(3)
  void clearJobId() => $_clearField(3);
}

class DismissWatchProposalRequest extends $pb.GeneratedMessage {
  factory DismissWatchProposalRequest({
    $core.String? threadId,
  }) {
    final result = DismissWatchProposalRequest._();
    if (threadId != null) result.threadId = threadId;
    return result;
  }

  DismissWatchProposalRequest._();

  factory DismissWatchProposalRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DismissWatchProposalRequest()..mergeFromBuffer(data, registry);
  factory DismissWatchProposalRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DismissWatchProposalRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DismissWatchProposalRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DismissWatchProposalRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'threadId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DismissWatchProposalRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DismissWatchProposalRequest copyWith(
          void Function(DismissWatchProposalRequest) updates) =>
      super.copyWith(
              (message) => updates(message as DismissWatchProposalRequest))
          as DismissWatchProposalRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DismissWatchProposalRequest() / DismissWatchProposalRequest.new instead')
  static DismissWatchProposalRequest create() =>
      DismissWatchProposalRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      DismissWatchProposalRequest._();
  @$core.override
  DismissWatchProposalRequest createEmptyInstance() =>
      DismissWatchProposalRequest._();
  @$core.pragma('dart2js:noInline')
  static DismissWatchProposalRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DismissWatchProposalRequest>(
          DismissWatchProposalRequest.$_createMessage);
  static DismissWatchProposalRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get threadId => $_getSZ(0);
  @$pb.TagNumber(1)
  set threadId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasThreadId() => $_has(0);
  @$pb.TagNumber(1)
  void clearThreadId() => $_clearField(1);
}

class DismissWatchProposalResponse extends $pb.GeneratedMessage {
  factory DismissWatchProposalResponse() => DismissWatchProposalResponse._();

  DismissWatchProposalResponse._();

  factory DismissWatchProposalResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DismissWatchProposalResponse()..mergeFromBuffer(data, registry);
  factory DismissWatchProposalResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DismissWatchProposalResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DismissWatchProposalResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DismissWatchProposalResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DismissWatchProposalResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DismissWatchProposalResponse copyWith(
          void Function(DismissWatchProposalResponse) updates) =>
      super.copyWith(
              (message) => updates(message as DismissWatchProposalResponse))
          as DismissWatchProposalResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DismissWatchProposalResponse() / DismissWatchProposalResponse.new instead')
  static DismissWatchProposalResponse create() =>
      DismissWatchProposalResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      DismissWatchProposalResponse._();
  @$core.override
  DismissWatchProposalResponse createEmptyInstance() =>
      DismissWatchProposalResponse._();
  @$core.pragma('dart2js:noInline')
  static DismissWatchProposalResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DismissWatchProposalResponse>(
          DismissWatchProposalResponse.$_createMessage);
  static DismissWatchProposalResponse? _defaultInstance;
}

class ListWatchThreadsRequest extends $pb.GeneratedMessage {
  factory ListWatchThreadsRequest({
    $core.String? watchId,
  }) {
    final result = ListWatchThreadsRequest._();
    if (watchId != null) result.watchId = watchId;
    return result;
  }

  ListWatchThreadsRequest._();

  factory ListWatchThreadsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWatchThreadsRequest()..mergeFromBuffer(data, registry);
  factory ListWatchThreadsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWatchThreadsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListWatchThreadsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListWatchThreadsRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'watchId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWatchThreadsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWatchThreadsRequest copyWith(
          void Function(ListWatchThreadsRequest) updates) =>
      super.copyWith((message) => updates(message as ListWatchThreadsRequest))
          as ListWatchThreadsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListWatchThreadsRequest() / ListWatchThreadsRequest.new instead')
  static ListWatchThreadsRequest create() => ListWatchThreadsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListWatchThreadsRequest._();
  @$core.override
  ListWatchThreadsRequest createEmptyInstance() => ListWatchThreadsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListWatchThreadsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListWatchThreadsRequest>(
          ListWatchThreadsRequest.$_createMessage);
  static ListWatchThreadsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get watchId => $_getSZ(0);
  @$pb.TagNumber(1)
  set watchId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasWatchId() => $_has(0);
  @$pb.TagNumber(1)
  void clearWatchId() => $_clearField(1);
}

class ListWatchThreadsResponse extends $pb.GeneratedMessage {
  factory ListWatchThreadsResponse({
    $core.Iterable<WatchThread>? threads,
  }) {
    final result = ListWatchThreadsResponse._();
    if (threads != null) result.threads.addAll(threads);
    return result;
  }

  ListWatchThreadsResponse._();

  factory ListWatchThreadsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWatchThreadsResponse()..mergeFromBuffer(data, registry);
  factory ListWatchThreadsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListWatchThreadsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListWatchThreadsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListWatchThreadsResponse.$_createMessage)
    ..pPM<WatchThread>(1, _omitFieldNames ? '' : 'threads',
        subBuilder: WatchThread.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWatchThreadsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListWatchThreadsResponse copyWith(
          void Function(ListWatchThreadsResponse) updates) =>
      super.copyWith((message) => updates(message as ListWatchThreadsResponse))
          as ListWatchThreadsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListWatchThreadsResponse() / ListWatchThreadsResponse.new instead')
  static ListWatchThreadsResponse create() => ListWatchThreadsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListWatchThreadsResponse._();
  @$core.override
  ListWatchThreadsResponse createEmptyInstance() =>
      ListWatchThreadsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListWatchThreadsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListWatchThreadsResponse>(
          ListWatchThreadsResponse.$_createMessage);
  static ListWatchThreadsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<WatchThread> get threads => $_getList(0);
}

class RewatchThreadRequest extends $pb.GeneratedMessage {
  factory RewatchThreadRequest({
    $core.String? threadId,
  }) {
    final result = RewatchThreadRequest._();
    if (threadId != null) result.threadId = threadId;
    return result;
  }

  RewatchThreadRequest._();

  factory RewatchThreadRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RewatchThreadRequest()..mergeFromBuffer(data, registry);
  factory RewatchThreadRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RewatchThreadRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RewatchThreadRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RewatchThreadRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'threadId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RewatchThreadRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RewatchThreadRequest copyWith(void Function(RewatchThreadRequest) updates) =>
      super.copyWith((message) => updates(message as RewatchThreadRequest))
          as RewatchThreadRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RewatchThreadRequest() / RewatchThreadRequest.new instead')
  static RewatchThreadRequest create() => RewatchThreadRequest._();
  static $pb.GeneratedMessage $_createMessage() => RewatchThreadRequest._();
  @$core.override
  RewatchThreadRequest createEmptyInstance() => RewatchThreadRequest._();
  @$core.pragma('dart2js:noInline')
  static RewatchThreadRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RewatchThreadRequest>(
          RewatchThreadRequest.$_createMessage);
  static RewatchThreadRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get threadId => $_getSZ(0);
  @$pb.TagNumber(1)
  set threadId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasThreadId() => $_has(0);
  @$pb.TagNumber(1)
  void clearThreadId() => $_clearField(1);
}

class DetachWatchThreadSessionRequest extends $pb.GeneratedMessage {
  factory DetachWatchThreadSessionRequest({
    $core.String? sessionId,
  }) {
    final result = DetachWatchThreadSessionRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    return result;
  }

  DetachWatchThreadSessionRequest._();

  factory DetachWatchThreadSessionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DetachWatchThreadSessionRequest()..mergeFromBuffer(data, registry);
  factory DetachWatchThreadSessionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DetachWatchThreadSessionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DetachWatchThreadSessionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DetachWatchThreadSessionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DetachWatchThreadSessionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DetachWatchThreadSessionRequest copyWith(
          void Function(DetachWatchThreadSessionRequest) updates) =>
      super.copyWith(
              (message) => updates(message as DetachWatchThreadSessionRequest))
          as DetachWatchThreadSessionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DetachWatchThreadSessionRequest() / DetachWatchThreadSessionRequest.new instead')
  static DetachWatchThreadSessionRequest create() =>
      DetachWatchThreadSessionRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      DetachWatchThreadSessionRequest._();
  @$core.override
  DetachWatchThreadSessionRequest createEmptyInstance() =>
      DetachWatchThreadSessionRequest._();
  @$core.pragma('dart2js:noInline')
  static DetachWatchThreadSessionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DetachWatchThreadSessionRequest>(
          DetachWatchThreadSessionRequest.$_createMessage);
  static DetachWatchThreadSessionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);
}

class DetachWatchThreadSessionResponse extends $pb.GeneratedMessage {
  factory DetachWatchThreadSessionResponse() =>
      DetachWatchThreadSessionResponse._();

  DetachWatchThreadSessionResponse._();

  factory DetachWatchThreadSessionResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DetachWatchThreadSessionResponse()..mergeFromBuffer(data, registry);
  factory DetachWatchThreadSessionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DetachWatchThreadSessionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DetachWatchThreadSessionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DetachWatchThreadSessionResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DetachWatchThreadSessionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DetachWatchThreadSessionResponse copyWith(
          void Function(DetachWatchThreadSessionResponse) updates) =>
      super.copyWith(
              (message) => updates(message as DetachWatchThreadSessionResponse))
          as DetachWatchThreadSessionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DetachWatchThreadSessionResponse() / DetachWatchThreadSessionResponse.new instead')
  static DetachWatchThreadSessionResponse create() =>
      DetachWatchThreadSessionResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      DetachWatchThreadSessionResponse._();
  @$core.override
  DetachWatchThreadSessionResponse createEmptyInstance() =>
      DetachWatchThreadSessionResponse._();
  @$core.pragma('dart2js:noInline')
  static DetachWatchThreadSessionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DetachWatchThreadSessionResponse>(
          DetachWatchThreadSessionResponse.$_createMessage);
  static DetachWatchThreadSessionResponse? _defaultInstance;
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
