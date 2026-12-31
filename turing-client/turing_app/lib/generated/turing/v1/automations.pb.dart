// This is a generated file - do not edit.
//
// Generated from turing/v1/automations.proto.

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

import 'automations.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'automations.pbenum.dart';

/// A saved prompt the orchestrator sends on a schedule, without the user
/// starting it.
///
/// Every other run in the system exists because someone typed something. An
/// automation is the exception, which is why it carries an explicit allowlist:
/// a run nobody is watching cannot stop and ask.
class Automation extends $pb.GeneratedMessage {
  factory Automation({
    $core.String? automationId,
    $core.String? name,
    $core.String? prompt,
    AutomationSchedule? schedule,
    $core.bool? enabled,
    $core.Iterable<AutomationTool>? allowedTools,
    $1.Timestamp? lastRunAt,
    $1.Timestamp? nextRunAt,
    $core.String? sessionId,
    $core.String? lastRunId,
    $core.String? lastRunStatus,
    $core.String? lastRunError,
    $1.Timestamp? createdAt,
    $1.Timestamp? updatedAt,
    $core.String? lastOccurrenceFailureCode,
    $1.Timestamp? lastOccurrenceFailedAt,
    $core.String? watchId,
    AutomationEventPredicate? eventPredicate,
    AutomationResultPushPolicy? resultPushPolicy,
    $core.String? resultChannelBindingId,
  }) {
    final result = Automation._();
    if (automationId != null) result.automationId = automationId;
    if (name != null) result.name = name;
    if (prompt != null) result.prompt = prompt;
    if (schedule != null) result.schedule = schedule;
    if (enabled != null) result.enabled = enabled;
    if (allowedTools != null) result.allowedTools.addAll(allowedTools);
    if (lastRunAt != null) result.lastRunAt = lastRunAt;
    if (nextRunAt != null) result.nextRunAt = nextRunAt;
    if (sessionId != null) result.sessionId = sessionId;
    if (lastRunId != null) result.lastRunId = lastRunId;
    if (lastRunStatus != null) result.lastRunStatus = lastRunStatus;
    if (lastRunError != null) result.lastRunError = lastRunError;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    if (lastOccurrenceFailureCode != null)
      result.lastOccurrenceFailureCode = lastOccurrenceFailureCode;
    if (lastOccurrenceFailedAt != null)
      result.lastOccurrenceFailedAt = lastOccurrenceFailedAt;
    if (watchId != null) result.watchId = watchId;
    if (eventPredicate != null) result.eventPredicate = eventPredicate;
    if (resultPushPolicy != null) result.resultPushPolicy = resultPushPolicy;
    if (resultChannelBindingId != null)
      result.resultChannelBindingId = resultChannelBindingId;
    return result;
  }

  Automation._();

  factory Automation.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Automation()..mergeFromBuffer(data, registry);
  factory Automation.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Automation()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Automation',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: Automation.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'automationId')
    ..aOS(2, _omitFieldNames ? '' : 'name')
    ..aOS(3, _omitFieldNames ? '' : 'prompt')
    ..aOM<AutomationSchedule>(4, _omitFieldNames ? '' : 'schedule',
        subBuilder: AutomationSchedule.$_createMessage)
    ..aOB(5, _omitFieldNames ? '' : 'enabled')
    ..pPM<AutomationTool>(6, _omitFieldNames ? '' : 'allowedTools',
        subBuilder: AutomationTool.$_createMessage)
    ..aOM<$1.Timestamp>(7, _omitFieldNames ? '' : 'lastRunAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(8, _omitFieldNames ? '' : 'nextRunAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOS(9, _omitFieldNames ? '' : 'sessionId')
    ..aOS(10, _omitFieldNames ? '' : 'lastRunId')
    ..aOS(11, _omitFieldNames ? '' : 'lastRunStatus')
    ..aOS(12, _omitFieldNames ? '' : 'lastRunError')
    ..aOM<$1.Timestamp>(13, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(14, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOS(15, _omitFieldNames ? '' : 'lastOccurrenceFailureCode')
    ..aOM<$1.Timestamp>(16, _omitFieldNames ? '' : 'lastOccurrenceFailedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOS(17, _omitFieldNames ? '' : 'watchId')
    ..aOM<AutomationEventPredicate>(18, _omitFieldNames ? '' : 'eventPredicate',
        subBuilder: AutomationEventPredicate.$_createMessage)
    ..aE<AutomationResultPushPolicy>(
        19, _omitFieldNames ? '' : 'resultPushPolicy',
        enumValues: AutomationResultPushPolicy.values)
    ..aOS(20, _omitFieldNames ? '' : 'resultChannelBindingId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Automation clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Automation copyWith(void Function(Automation) updates) =>
      super.copyWith((message) => updates(message as Automation)) as Automation;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Automation() / Automation.new instead')
  static Automation create() => Automation._();
  static $pb.GeneratedMessage $_createMessage() => Automation._();
  @$core.override
  Automation createEmptyInstance() => Automation._();
  @$core.pragma('dart2js:noInline')
  static Automation getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Automation>(Automation.$_createMessage);
  static Automation? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get automationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set automationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAutomationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAutomationId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get name => $_getSZ(1);
  @$pb.TagNumber(2)
  set name($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasName() => $_has(1);
  @$pb.TagNumber(2)
  void clearName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get prompt => $_getSZ(2);
  @$pb.TagNumber(3)
  set prompt($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPrompt() => $_has(2);
  @$pb.TagNumber(3)
  void clearPrompt() => $_clearField(3);

  @$pb.TagNumber(4)
  AutomationSchedule get schedule => $_getN(3);
  @$pb.TagNumber(4)
  set schedule(AutomationSchedule value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasSchedule() => $_has(3);
  @$pb.TagNumber(4)
  void clearSchedule() => $_clearField(4);
  @$pb.TagNumber(4)
  AutomationSchedule ensureSchedule() => $_ensure(3);

  @$pb.TagNumber(5)
  $core.bool get enabled => $_getBF(4);
  @$pb.TagNumber(5)
  set enabled($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasEnabled() => $_has(4);
  @$pb.TagNumber(5)
  void clearEnabled() => $_clearField(5);

  /// The tools this automation may run WITHOUT asking, named one by one, and
  /// the only tools its runs may use at all, safe reads included. There is
  /// deliberately no wildcard: "everything" is not a consent anyone can give
  /// in advance. A tool that is not in this list stops the run rather than
  /// waiting for a person who is not there. Memory and team tools are refused
  /// without stopping it, and a skill loader marked safe needs no entry here.
  ///
  /// Scoped to this automation only. It is never consulted for a conversation
  /// the user drives by hand.
  @$pb.TagNumber(6)
  $pb.PbList<AutomationTool> get allowedTools => $_getList(5);

  @$pb.TagNumber(7)
  $1.Timestamp get lastRunAt => $_getN(6);
  @$pb.TagNumber(7)
  set lastRunAt($1.Timestamp value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasLastRunAt() => $_has(6);
  @$pb.TagNumber(7)
  void clearLastRunAt() => $_clearField(7);
  @$pb.TagNumber(7)
  $1.Timestamp ensureLastRunAt() => $_ensure(6);

  /// Absent while the automation is disabled: a disabled automation has no
  /// next run, and showing one would be a claim about the future that is false.
  @$pb.TagNumber(8)
  $1.Timestamp get nextRunAt => $_getN(7);
  @$pb.TagNumber(8)
  set nextRunAt($1.Timestamp value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasNextRunAt() => $_has(7);
  @$pb.TagNumber(8)
  void clearNextRunAt() => $_clearField(8);
  @$pb.TagNumber(8)
  $1.Timestamp ensureNextRunAt() => $_ensure(7);

  /// Where the automation's runs land. Empty until it has fired once.
  @$pb.TagNumber(9)
  $core.String get sessionId => $_getSZ(8);
  @$pb.TagNumber(9)
  set sessionId($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasSessionId() => $_has(8);
  @$pb.TagNumber(9)
  void clearSessionId() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get lastRunId => $_getSZ(9);
  @$pb.TagNumber(10)
  set lastRunId($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasLastRunId() => $_has(9);
  @$pb.TagNumber(10)
  void clearLastRunId() => $_clearField(10);

  /// The outcome of the most recent run, so "what did this thing do while I
  /// was asleep" has an answer without opening the conversation.
  @$pb.TagNumber(11)
  $core.String get lastRunStatus => $_getSZ(10);
  @$pb.TagNumber(11)
  set lastRunStatus($core.String value) => $_setString(10, value);
  @$pb.TagNumber(11)
  $core.bool hasLastRunStatus() => $_has(10);
  @$pb.TagNumber(11)
  void clearLastRunStatus() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.String get lastRunError => $_getSZ(11);
  @$pb.TagNumber(12)
  set lastRunError($core.String value) => $_setString(11, value);
  @$pb.TagNumber(12)
  $core.bool hasLastRunError() => $_has(11);
  @$pb.TagNumber(12)
  void clearLastRunError() => $_clearField(12);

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

  @$pb.TagNumber(14)
  $1.Timestamp get updatedAt => $_getN(13);
  @$pb.TagNumber(14)
  set updatedAt($1.Timestamp value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasUpdatedAt() => $_has(13);
  @$pb.TagNumber(14)
  void clearUpdatedAt() => $_clearField(14);
  @$pb.TagNumber(14)
  $1.Timestamp ensureUpdatedAt() => $_ensure(13);

  /// Most recent scheduled occurrence that failed before a run could be
  /// created, kept separate so it never rewrites the outcome of last_run_id.
  @$pb.TagNumber(15)
  $core.String get lastOccurrenceFailureCode => $_getSZ(14);
  @$pb.TagNumber(15)
  set lastOccurrenceFailureCode($core.String value) => $_setString(14, value);
  @$pb.TagNumber(15)
  $core.bool hasLastOccurrenceFailureCode() => $_has(14);
  @$pb.TagNumber(15)
  void clearLastOccurrenceFailureCode() => $_clearField(15);

  @$pb.TagNumber(16)
  $1.Timestamp get lastOccurrenceFailedAt => $_getN(15);
  @$pb.TagNumber(16)
  set lastOccurrenceFailedAt($1.Timestamp value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasLastOccurrenceFailedAt() => $_has(15);
  @$pb.TagNumber(16)
  void clearLastOccurrenceFailedAt() => $_clearField(16);
  @$pb.TagNumber(16)
  $1.Timestamp ensureLastOccurrenceFailedAt() => $_ensure(15);

  /// Set when schedule.kind is AUTOMATION_SCHEDULE_KIND_EVENT: the watch this
  /// event automation belongs to and its deterministic metadata predicate.
  @$pb.TagNumber(17)
  $core.String get watchId => $_getSZ(16);
  @$pb.TagNumber(17)
  set watchId($core.String value) => $_setString(16, value);
  @$pb.TagNumber(17)
  $core.bool hasWatchId() => $_has(16);
  @$pb.TagNumber(17)
  void clearWatchId() => $_clearField(17);

  @$pb.TagNumber(18)
  AutomationEventPredicate get eventPredicate => $_getN(17);
  @$pb.TagNumber(18)
  set eventPredicate(AutomationEventPredicate value) => $_setField(18, value);
  @$pb.TagNumber(18)
  $core.bool hasEventPredicate() => $_has(17);
  @$pb.TagNumber(18)
  void clearEventPredicate() => $_clearField(18);
  @$pb.TagNumber(18)
  AutomationEventPredicate ensureEventPredicate() => $_ensure(17);

  /// Owner-controlled outward result push policy (F14.2, PRS-001). Defaults to
  /// FAILURES_ONLY; never decided by model text.
  @$pb.TagNumber(19)
  AutomationResultPushPolicy get resultPushPolicy => $_getN(18);
  @$pb.TagNumber(19)
  set resultPushPolicy(AutomationResultPushPolicy value) =>
      $_setField(19, value);
  @$pb.TagNumber(19)
  $core.bool hasResultPushPolicy() => $_has(18);
  @$pb.TagNumber(19)
  void clearResultPushPolicy() => $_clearField(19);

  /// Optional single channel binding destination for pushed automation results.
  /// Empty means results stay local in Turing; there is zero fallback to other
  /// bindings.
  @$pb.TagNumber(20)
  $core.String get resultChannelBindingId => $_getSZ(19);
  @$pb.TagNumber(20)
  set resultChannelBindingId($core.String value) => $_setString(19, value);
  @$pb.TagNumber(20)
  $core.bool hasResultChannelBindingId() => $_has(19);
  @$pb.TagNumber(20)
  void clearResultChannelBindingId() => $_clearField(20);
}

/// Deterministic metadata predicate for an event automation (PRO-001).
/// No wildcards are allowed. Any rule naming a label never fires auto.
class AutomationEventPredicate extends $pb.GeneratedMessage {
  factory AutomationEventPredicate({
    $core.Iterable<$core.String>? eventKinds,
    $core.Iterable<$fixnum.Int64>? repoIds,
    $core.Iterable<$core.String>? labels,
    $core.Iterable<$fixnum.Int64>? actorIds,
  }) {
    final result = AutomationEventPredicate._();
    if (eventKinds != null) result.eventKinds.addAll(eventKinds);
    if (repoIds != null) result.repoIds.addAll(repoIds);
    if (labels != null) result.labels.addAll(labels);
    if (actorIds != null) result.actorIds.addAll(actorIds);
    return result;
  }

  AutomationEventPredicate._();

  factory AutomationEventPredicate.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AutomationEventPredicate()..mergeFromBuffer(data, registry);
  factory AutomationEventPredicate.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AutomationEventPredicate()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AutomationEventPredicate',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: AutomationEventPredicate.$_createMessage)
    ..pPS(1, _omitFieldNames ? '' : 'eventKinds')
    ..p<$fixnum.Int64>(2, _omitFieldNames ? '' : 'repoIds', $pb.PbFieldType.K6)
    ..pPS(3, _omitFieldNames ? '' : 'labels')
    ..p<$fixnum.Int64>(4, _omitFieldNames ? '' : 'actorIds', $pb.PbFieldType.K6)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AutomationEventPredicate clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AutomationEventPredicate copyWith(
          void Function(AutomationEventPredicate) updates) =>
      super.copyWith((message) => updates(message as AutomationEventPredicate))
          as AutomationEventPredicate;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AutomationEventPredicate() / AutomationEventPredicate.new instead')
  static AutomationEventPredicate create() => AutomationEventPredicate._();
  static $pb.GeneratedMessage $_createMessage() => AutomationEventPredicate._();
  @$core.override
  AutomationEventPredicate createEmptyInstance() =>
      AutomationEventPredicate._();
  @$core.pragma('dart2js:noInline')
  static AutomationEventPredicate getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AutomationEventPredicate>(
          AutomationEventPredicate.$_createMessage);
  static AutomationEventPredicate? _defaultInstance;

  /// Non-empty subset of "issue", "pull_request", "comment".
  @$pb.TagNumber(1)
  $pb.PbList<$core.String> get eventKinds => $_getList(0);

  /// Optional subset of the watch's numeric repository ids.
  @$pb.TagNumber(2)
  $pb.PbList<$fixnum.Int64> get repoIds => $_getList(1);

  /// Optional exact label names (case-insensitive). Naming a label makes the
  /// rule observe-only.
  @$pb.TagNumber(3)
  $pb.PbList<$core.String> get labels => $_getList(2);

  /// Optional numeric GitHub user ids of admitted authors.
  @$pb.TagNumber(4)
  $pb.PbList<$fixnum.Int64> get actorIds => $_getList(3);
}

/// A tool named by the pair the orchestrator's policy lookup uses, so an
/// allowlist entry cannot accidentally match a same-named tool on a different
/// server.
class AutomationTool extends $pb.GeneratedMessage {
  factory AutomationTool({
    $core.String? serverName,
    $core.String? toolName,
  }) {
    final result = AutomationTool._();
    if (serverName != null) result.serverName = serverName;
    if (toolName != null) result.toolName = toolName;
    return result;
  }

  AutomationTool._();

  factory AutomationTool.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AutomationTool()..mergeFromBuffer(data, registry);
  factory AutomationTool.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AutomationTool()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AutomationTool',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: AutomationTool.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'serverName')
    ..aOS(2, _omitFieldNames ? '' : 'toolName')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AutomationTool clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AutomationTool copyWith(void Function(AutomationTool) updates) =>
      super.copyWith((message) => updates(message as AutomationTool))
          as AutomationTool;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AutomationTool() / AutomationTool.new instead')
  static AutomationTool create() => AutomationTool._();
  static $pb.GeneratedMessage $_createMessage() => AutomationTool._();
  @$core.override
  AutomationTool createEmptyInstance() => AutomationTool._();
  @$core.pragma('dart2js:noInline')
  static AutomationTool getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<AutomationTool>(
          AutomationTool.$_createMessage);
  static AutomationTool? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get serverName => $_getSZ(0);
  @$pb.TagNumber(1)
  set serverName($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasServerName() => $_has(0);
  @$pb.TagNumber(1)
  void clearServerName() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get toolName => $_getSZ(1);
  @$pb.TagNumber(2)
  set toolName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasToolName() => $_has(1);
  @$pb.TagNumber(2)
  void clearToolName() => $_clearField(2);
}

/// Two time-based shapes plus event-triggered watch rules.
class AutomationSchedule extends $pb.GeneratedMessage {
  factory AutomationSchedule({
    AutomationScheduleKind? kind,
    $core.int? intervalMinutes,
    $core.int? dailyMinuteUtc,
  }) {
    final result = AutomationSchedule._();
    if (kind != null) result.kind = kind;
    if (intervalMinutes != null) result.intervalMinutes = intervalMinutes;
    if (dailyMinuteUtc != null) result.dailyMinuteUtc = dailyMinuteUtc;
    return result;
  }

  AutomationSchedule._();

  factory AutomationSchedule.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AutomationSchedule()..mergeFromBuffer(data, registry);
  factory AutomationSchedule.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AutomationSchedule()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AutomationSchedule',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: AutomationSchedule.$_createMessage)
    ..aE<AutomationScheduleKind>(1, _omitFieldNames ? '' : 'kind',
        enumValues: AutomationScheduleKind.values)
    ..aI(2, _omitFieldNames ? '' : 'intervalMinutes')
    ..aI(3, _omitFieldNames ? '' : 'dailyMinuteUtc')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AutomationSchedule clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AutomationSchedule copyWith(void Function(AutomationSchedule) updates) =>
      super.copyWith((message) => updates(message as AutomationSchedule))
          as AutomationSchedule;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use AutomationSchedule() / AutomationSchedule.new instead')
  static AutomationSchedule create() => AutomationSchedule._();
  static $pb.GeneratedMessage $_createMessage() => AutomationSchedule._();
  @$core.override
  AutomationSchedule createEmptyInstance() => AutomationSchedule._();
  @$core.pragma('dart2js:noInline')
  static AutomationSchedule getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AutomationSchedule>(
          AutomationSchedule.$_createMessage);
  static AutomationSchedule? _defaultInstance;

  @$pb.TagNumber(1)
  AutomationScheduleKind get kind => $_getN(0);
  @$pb.TagNumber(1)
  set kind(AutomationScheduleKind value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasKind() => $_has(0);
  @$pb.TagNumber(1)
  void clearKind() => $_clearField(1);

  /// INTERVAL: how often, in minutes.
  @$pb.TagNumber(2)
  $core.int get intervalMinutes => $_getIZ(1);
  @$pb.TagNumber(2)
  set intervalMinutes($core.int value) => $_setSignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasIntervalMinutes() => $_has(1);
  @$pb.TagNumber(2)
  void clearIntervalMinutes() => $_clearField(2);

  /// DAILY: minutes past midnight, UTC. Stored in UTC rather than a local
  /// wall-clock time because the orchestrator has no reliable notion of the
  /// user's zone; clients convert for display.
  @$pb.TagNumber(3)
  $core.int get dailyMinuteUtc => $_getIZ(2);
  @$pb.TagNumber(3)
  set dailyMinuteUtc($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDailyMinuteUtc() => $_has(2);
  @$pb.TagNumber(3)
  void clearDailyMinuteUtc() => $_clearField(3);
}

class CreateAutomationRequest extends $pb.GeneratedMessage {
  factory CreateAutomationRequest({
    $core.String? name,
    $core.String? prompt,
    AutomationSchedule? schedule,
    $core.bool? enabled,
    $core.Iterable<AutomationTool>? allowedTools,
    $core.String? watchId,
    AutomationEventPredicate? eventPredicate,
    AutomationResultPushPolicy? resultPushPolicy,
    $core.String? resultChannelBindingId,
  }) {
    final result = CreateAutomationRequest._();
    if (name != null) result.name = name;
    if (prompt != null) result.prompt = prompt;
    if (schedule != null) result.schedule = schedule;
    if (enabled != null) result.enabled = enabled;
    if (allowedTools != null) result.allowedTools.addAll(allowedTools);
    if (watchId != null) result.watchId = watchId;
    if (eventPredicate != null) result.eventPredicate = eventPredicate;
    if (resultPushPolicy != null) result.resultPushPolicy = resultPushPolicy;
    if (resultChannelBindingId != null)
      result.resultChannelBindingId = resultChannelBindingId;
    return result;
  }

  CreateAutomationRequest._();

  factory CreateAutomationRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateAutomationRequest()..mergeFromBuffer(data, registry);
  factory CreateAutomationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CreateAutomationRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CreateAutomationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CreateAutomationRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'name')
    ..aOS(2, _omitFieldNames ? '' : 'prompt')
    ..aOM<AutomationSchedule>(3, _omitFieldNames ? '' : 'schedule',
        subBuilder: AutomationSchedule.$_createMessage)
    ..aOB(4, _omitFieldNames ? '' : 'enabled')
    ..pPM<AutomationTool>(5, _omitFieldNames ? '' : 'allowedTools',
        subBuilder: AutomationTool.$_createMessage)
    ..aOS(6, _omitFieldNames ? '' : 'watchId')
    ..aOM<AutomationEventPredicate>(7, _omitFieldNames ? '' : 'eventPredicate',
        subBuilder: AutomationEventPredicate.$_createMessage)
    ..aE<AutomationResultPushPolicy>(
        8, _omitFieldNames ? '' : 'resultPushPolicy',
        enumValues: AutomationResultPushPolicy.values)
    ..aOS(9, _omitFieldNames ? '' : 'resultChannelBindingId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateAutomationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CreateAutomationRequest copyWith(
          void Function(CreateAutomationRequest) updates) =>
      super.copyWith((message) => updates(message as CreateAutomationRequest))
          as CreateAutomationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CreateAutomationRequest() / CreateAutomationRequest.new instead')
  static CreateAutomationRequest create() => CreateAutomationRequest._();
  static $pb.GeneratedMessage $_createMessage() => CreateAutomationRequest._();
  @$core.override
  CreateAutomationRequest createEmptyInstance() => CreateAutomationRequest._();
  @$core.pragma('dart2js:noInline')
  static CreateAutomationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CreateAutomationRequest>(
          CreateAutomationRequest.$_createMessage);
  static CreateAutomationRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get name => $_getSZ(0);
  @$pb.TagNumber(1)
  set name($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasName() => $_has(0);
  @$pb.TagNumber(1)
  void clearName() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get prompt => $_getSZ(1);
  @$pb.TagNumber(2)
  set prompt($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPrompt() => $_has(1);
  @$pb.TagNumber(2)
  void clearPrompt() => $_clearField(2);

  @$pb.TagNumber(3)
  AutomationSchedule get schedule => $_getN(2);
  @$pb.TagNumber(3)
  set schedule(AutomationSchedule value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasSchedule() => $_has(2);
  @$pb.TagNumber(3)
  void clearSchedule() => $_clearField(3);
  @$pb.TagNumber(3)
  AutomationSchedule ensureSchedule() => $_ensure(2);

  @$pb.TagNumber(4)
  $core.bool get enabled => $_getBF(3);
  @$pb.TagNumber(4)
  set enabled($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasEnabled() => $_has(3);
  @$pb.TagNumber(4)
  void clearEnabled() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<AutomationTool> get allowedTools => $_getList(4);

  /// Required when schedule.kind is AUTOMATION_SCHEDULE_KIND_EVENT.
  @$pb.TagNumber(6)
  $core.String get watchId => $_getSZ(5);
  @$pb.TagNumber(6)
  set watchId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasWatchId() => $_has(5);
  @$pb.TagNumber(6)
  void clearWatchId() => $_clearField(6);

  @$pb.TagNumber(7)
  AutomationEventPredicate get eventPredicate => $_getN(6);
  @$pb.TagNumber(7)
  set eventPredicate(AutomationEventPredicate value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasEventPredicate() => $_has(6);
  @$pb.TagNumber(7)
  void clearEventPredicate() => $_clearField(7);
  @$pb.TagNumber(7)
  AutomationEventPredicate ensureEventPredicate() => $_ensure(6);

  @$pb.TagNumber(8)
  AutomationResultPushPolicy get resultPushPolicy => $_getN(7);
  @$pb.TagNumber(8)
  set resultPushPolicy(AutomationResultPushPolicy value) =>
      $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasResultPushPolicy() => $_has(7);
  @$pb.TagNumber(8)
  void clearResultPushPolicy() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get resultChannelBindingId => $_getSZ(8);
  @$pb.TagNumber(9)
  set resultChannelBindingId($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasResultChannelBindingId() => $_has(8);
  @$pb.TagNumber(9)
  void clearResultChannelBindingId() => $_clearField(9);
}

class UpdateAutomationRequest extends $pb.GeneratedMessage {
  factory UpdateAutomationRequest({
    $core.String? automationId,
    $core.String? name,
    $core.String? prompt,
    AutomationSchedule? schedule,
    $core.Iterable<AutomationTool>? allowedTools,
    $core.String? watchId,
    AutomationEventPredicate? eventPredicate,
    AutomationResultPushPolicy? resultPushPolicy,
    $core.String? resultChannelBindingId,
  }) {
    final result = UpdateAutomationRequest._();
    if (automationId != null) result.automationId = automationId;
    if (name != null) result.name = name;
    if (prompt != null) result.prompt = prompt;
    if (schedule != null) result.schedule = schedule;
    if (allowedTools != null) result.allowedTools.addAll(allowedTools);
    if (watchId != null) result.watchId = watchId;
    if (eventPredicate != null) result.eventPredicate = eventPredicate;
    if (resultPushPolicy != null) result.resultPushPolicy = resultPushPolicy;
    if (resultChannelBindingId != null)
      result.resultChannelBindingId = resultChannelBindingId;
    return result;
  }

  UpdateAutomationRequest._();

  factory UpdateAutomationRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateAutomationRequest()..mergeFromBuffer(data, registry);
  factory UpdateAutomationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UpdateAutomationRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UpdateAutomationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: UpdateAutomationRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'automationId')
    ..aOS(2, _omitFieldNames ? '' : 'name')
    ..aOS(3, _omitFieldNames ? '' : 'prompt')
    ..aOM<AutomationSchedule>(4, _omitFieldNames ? '' : 'schedule',
        subBuilder: AutomationSchedule.$_createMessage)
    ..pPM<AutomationTool>(5, _omitFieldNames ? '' : 'allowedTools',
        subBuilder: AutomationTool.$_createMessage)
    ..aOS(6, _omitFieldNames ? '' : 'watchId')
    ..aOM<AutomationEventPredicate>(7, _omitFieldNames ? '' : 'eventPredicate',
        subBuilder: AutomationEventPredicate.$_createMessage)
    ..aE<AutomationResultPushPolicy>(
        8, _omitFieldNames ? '' : 'resultPushPolicy',
        enumValues: AutomationResultPushPolicy.values)
    ..aOS(9, _omitFieldNames ? '' : 'resultChannelBindingId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateAutomationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UpdateAutomationRequest copyWith(
          void Function(UpdateAutomationRequest) updates) =>
      super.copyWith((message) => updates(message as UpdateAutomationRequest))
          as UpdateAutomationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UpdateAutomationRequest() / UpdateAutomationRequest.new instead')
  static UpdateAutomationRequest create() => UpdateAutomationRequest._();
  static $pb.GeneratedMessage $_createMessage() => UpdateAutomationRequest._();
  @$core.override
  UpdateAutomationRequest createEmptyInstance() => UpdateAutomationRequest._();
  @$core.pragma('dart2js:noInline')
  static UpdateAutomationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UpdateAutomationRequest>(
          UpdateAutomationRequest.$_createMessage);
  static UpdateAutomationRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get automationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set automationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAutomationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAutomationId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get name => $_getSZ(1);
  @$pb.TagNumber(2)
  set name($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasName() => $_has(1);
  @$pb.TagNumber(2)
  void clearName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get prompt => $_getSZ(2);
  @$pb.TagNumber(3)
  set prompt($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPrompt() => $_has(2);
  @$pb.TagNumber(3)
  void clearPrompt() => $_clearField(3);

  @$pb.TagNumber(4)
  AutomationSchedule get schedule => $_getN(3);
  @$pb.TagNumber(4)
  set schedule(AutomationSchedule value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasSchedule() => $_has(3);
  @$pb.TagNumber(4)
  void clearSchedule() => $_clearField(4);
  @$pb.TagNumber(4)
  AutomationSchedule ensureSchedule() => $_ensure(3);

  @$pb.TagNumber(5)
  $pb.PbList<AutomationTool> get allowedTools => $_getList(4);

  /// Required when schedule.kind is AUTOMATION_SCHEDULE_KIND_EVENT.
  @$pb.TagNumber(6)
  $core.String get watchId => $_getSZ(5);
  @$pb.TagNumber(6)
  set watchId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasWatchId() => $_has(5);
  @$pb.TagNumber(6)
  void clearWatchId() => $_clearField(6);

  @$pb.TagNumber(7)
  AutomationEventPredicate get eventPredicate => $_getN(6);
  @$pb.TagNumber(7)
  set eventPredicate(AutomationEventPredicate value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasEventPredicate() => $_has(6);
  @$pb.TagNumber(7)
  void clearEventPredicate() => $_clearField(7);
  @$pb.TagNumber(7)
  AutomationEventPredicate ensureEventPredicate() => $_ensure(6);

  @$pb.TagNumber(8)
  AutomationResultPushPolicy get resultPushPolicy => $_getN(7);
  @$pb.TagNumber(8)
  set resultPushPolicy(AutomationResultPushPolicy value) =>
      $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasResultPushPolicy() => $_has(7);
  @$pb.TagNumber(8)
  void clearResultPushPolicy() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get resultChannelBindingId => $_getSZ(8);
  @$pb.TagNumber(9)
  set resultChannelBindingId($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasResultChannelBindingId() => $_has(8);
  @$pb.TagNumber(9)
  void clearResultChannelBindingId() => $_clearField(9);
}

class SetAutomationEnabledRequest extends $pb.GeneratedMessage {
  factory SetAutomationEnabledRequest({
    $core.String? automationId,
    $core.bool? enabled,
  }) {
    final result = SetAutomationEnabledRequest._();
    if (automationId != null) result.automationId = automationId;
    if (enabled != null) result.enabled = enabled;
    return result;
  }

  SetAutomationEnabledRequest._();

  factory SetAutomationEnabledRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetAutomationEnabledRequest()..mergeFromBuffer(data, registry);
  factory SetAutomationEnabledRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetAutomationEnabledRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetAutomationEnabledRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetAutomationEnabledRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'automationId')
    ..aOB(2, _omitFieldNames ? '' : 'enabled')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetAutomationEnabledRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetAutomationEnabledRequest copyWith(
          void Function(SetAutomationEnabledRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SetAutomationEnabledRequest))
          as SetAutomationEnabledRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetAutomationEnabledRequest() / SetAutomationEnabledRequest.new instead')
  static SetAutomationEnabledRequest create() =>
      SetAutomationEnabledRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SetAutomationEnabledRequest._();
  @$core.override
  SetAutomationEnabledRequest createEmptyInstance() =>
      SetAutomationEnabledRequest._();
  @$core.pragma('dart2js:noInline')
  static SetAutomationEnabledRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetAutomationEnabledRequest>(
          SetAutomationEnabledRequest.$_createMessage);
  static SetAutomationEnabledRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get automationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set automationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAutomationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAutomationId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get enabled => $_getBF(1);
  @$pb.TagNumber(2)
  set enabled($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEnabled() => $_has(1);
  @$pb.TagNumber(2)
  void clearEnabled() => $_clearField(2);
}

class DeleteAutomationRequest extends $pb.GeneratedMessage {
  factory DeleteAutomationRequest({
    $core.String? automationId,
  }) {
    final result = DeleteAutomationRequest._();
    if (automationId != null) result.automationId = automationId;
    return result;
  }

  DeleteAutomationRequest._();

  factory DeleteAutomationRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteAutomationRequest()..mergeFromBuffer(data, registry);
  factory DeleteAutomationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteAutomationRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteAutomationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteAutomationRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'automationId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteAutomationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteAutomationRequest copyWith(
          void Function(DeleteAutomationRequest) updates) =>
      super.copyWith((message) => updates(message as DeleteAutomationRequest))
          as DeleteAutomationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteAutomationRequest() / DeleteAutomationRequest.new instead')
  static DeleteAutomationRequest create() => DeleteAutomationRequest._();
  static $pb.GeneratedMessage $_createMessage() => DeleteAutomationRequest._();
  @$core.override
  DeleteAutomationRequest createEmptyInstance() => DeleteAutomationRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteAutomationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteAutomationRequest>(
          DeleteAutomationRequest.$_createMessage);
  static DeleteAutomationRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get automationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set automationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAutomationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAutomationId() => $_clearField(1);
}

class DeleteAutomationResponse extends $pb.GeneratedMessage {
  factory DeleteAutomationResponse() => DeleteAutomationResponse._();

  DeleteAutomationResponse._();

  factory DeleteAutomationResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteAutomationResponse()..mergeFromBuffer(data, registry);
  factory DeleteAutomationResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteAutomationResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteAutomationResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteAutomationResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteAutomationResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteAutomationResponse copyWith(
          void Function(DeleteAutomationResponse) updates) =>
      super.copyWith((message) => updates(message as DeleteAutomationResponse))
          as DeleteAutomationResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteAutomationResponse() / DeleteAutomationResponse.new instead')
  static DeleteAutomationResponse create() => DeleteAutomationResponse._();
  static $pb.GeneratedMessage $_createMessage() => DeleteAutomationResponse._();
  @$core.override
  DeleteAutomationResponse createEmptyInstance() =>
      DeleteAutomationResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteAutomationResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteAutomationResponse>(
          DeleteAutomationResponse.$_createMessage);
  static DeleteAutomationResponse? _defaultInstance;
}

class ListAutomationsRequest extends $pb.GeneratedMessage {
  factory ListAutomationsRequest() => ListAutomationsRequest._();

  ListAutomationsRequest._();

  factory ListAutomationsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAutomationsRequest()..mergeFromBuffer(data, registry);
  factory ListAutomationsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAutomationsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListAutomationsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListAutomationsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAutomationsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAutomationsRequest copyWith(
          void Function(ListAutomationsRequest) updates) =>
      super.copyWith((message) => updates(message as ListAutomationsRequest))
          as ListAutomationsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListAutomationsRequest() / ListAutomationsRequest.new instead')
  static ListAutomationsRequest create() => ListAutomationsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListAutomationsRequest._();
  @$core.override
  ListAutomationsRequest createEmptyInstance() => ListAutomationsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListAutomationsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListAutomationsRequest>(
          ListAutomationsRequest.$_createMessage);
  static ListAutomationsRequest? _defaultInstance;
}

class ListAutomationsResponse extends $pb.GeneratedMessage {
  factory ListAutomationsResponse({
    $core.Iterable<Automation>? automations,
  }) {
    final result = ListAutomationsResponse._();
    if (automations != null) result.automations.addAll(automations);
    return result;
  }

  ListAutomationsResponse._();

  factory ListAutomationsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAutomationsResponse()..mergeFromBuffer(data, registry);
  factory ListAutomationsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAutomationsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListAutomationsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListAutomationsResponse.$_createMessage)
    ..pPM<Automation>(1, _omitFieldNames ? '' : 'automations',
        subBuilder: Automation.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAutomationsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAutomationsResponse copyWith(
          void Function(ListAutomationsResponse) updates) =>
      super.copyWith((message) => updates(message as ListAutomationsResponse))
          as ListAutomationsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListAutomationsResponse() / ListAutomationsResponse.new instead')
  static ListAutomationsResponse create() => ListAutomationsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListAutomationsResponse._();
  @$core.override
  ListAutomationsResponse createEmptyInstance() => ListAutomationsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListAutomationsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListAutomationsResponse>(
          ListAutomationsResponse.$_createMessage);
  static ListAutomationsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<Automation> get automations => $_getList(0);
}

/// The owner's quiet switch for unattended work (TUR-028a). While it is on, no
/// automation fires, no unattended run starts, queued unattended runs are
/// cancelled, and one that would go back to the queue is cancelled instead. A
/// run already going finishes. Turning it off starts nothing queued before
/// it: each automation that came due fires once, at the scheduler's next tick.
class UnattendedQuiet extends $pb.GeneratedMessage {
  factory UnattendedQuiet({
    $core.bool? quiet,
    $fixnum.Int64? revision,
    $core.bool? unavailable,
  }) {
    final result = UnattendedQuiet._();
    if (quiet != null) result.quiet = quiet;
    if (revision != null) result.revision = revision;
    if (unavailable != null) result.unavailable = unavailable;
    return result;
  }

  UnattendedQuiet._();

  factory UnattendedQuiet.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UnattendedQuiet()..mergeFromBuffer(data, registry);
  factory UnattendedQuiet.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UnattendedQuiet()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UnattendedQuiet',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: UnattendedQuiet.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'quiet')
    ..aInt64(2, _omitFieldNames ? '' : 'revision')
    ..aOB(3, _omitFieldNames ? '' : 'unavailable')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UnattendedQuiet clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UnattendedQuiet copyWith(void Function(UnattendedQuiet) updates) =>
      super.copyWith((message) => updates(message as UnattendedQuiet))
          as UnattendedQuiet;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use UnattendedQuiet() / UnattendedQuiet.new instead')
  static UnattendedQuiet create() => UnattendedQuiet._();
  static $pb.GeneratedMessage $_createMessage() => UnattendedQuiet._();
  @$core.override
  UnattendedQuiet createEmptyInstance() => UnattendedQuiet._();
  @$core.pragma('dart2js:noInline')
  static UnattendedQuiet getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<UnattendedQuiet>(
          UnattendedQuiet.$_createMessage);
  static UnattendedQuiet? _defaultInstance;

  /// True while no unattended work starts. A stored value the server cannot
  /// read counts as on, so unavailable is then true as well.
  @$pb.TagNumber(1)
  $core.bool get quiet => $_getBF(0);
  @$pb.TagNumber(1)
  set quiet($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasQuiet() => $_has(0);
  @$pb.TagNumber(1)
  void clearQuiet() => $_clearField(1);

  /// The revision a SetUnattendedQuiet must name. Every change advances it.
  @$pb.TagNumber(2)
  $fixnum.Int64 get revision => $_getI64(1);
  @$pb.TagNumber(2)
  set revision($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRevision() => $_has(1);
  @$pb.TagNumber(2)
  void clearRevision() => $_clearField(2);

  /// The stored value cannot be read. Quiet counts as on until a write, naming
  /// this revision, repairs it.
  @$pb.TagNumber(3)
  $core.bool get unavailable => $_getBF(2);
  @$pb.TagNumber(3)
  set unavailable($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasUnavailable() => $_has(2);
  @$pb.TagNumber(3)
  void clearUnavailable() => $_clearField(3);
}

class GetUnattendedQuietRequest extends $pb.GeneratedMessage {
  factory GetUnattendedQuietRequest() => GetUnattendedQuietRequest._();

  GetUnattendedQuietRequest._();

  factory GetUnattendedQuietRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetUnattendedQuietRequest()..mergeFromBuffer(data, registry);
  factory GetUnattendedQuietRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetUnattendedQuietRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetUnattendedQuietRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetUnattendedQuietRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetUnattendedQuietRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetUnattendedQuietRequest copyWith(
          void Function(GetUnattendedQuietRequest) updates) =>
      super.copyWith((message) => updates(message as GetUnattendedQuietRequest))
          as GetUnattendedQuietRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetUnattendedQuietRequest() / GetUnattendedQuietRequest.new instead')
  static GetUnattendedQuietRequest create() => GetUnattendedQuietRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetUnattendedQuietRequest._();
  @$core.override
  GetUnattendedQuietRequest createEmptyInstance() =>
      GetUnattendedQuietRequest._();
  @$core.pragma('dart2js:noInline')
  static GetUnattendedQuietRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetUnattendedQuietRequest>(
          GetUnattendedQuietRequest.$_createMessage);
  static GetUnattendedQuietRequest? _defaultInstance;
}

class SetUnattendedQuietRequest extends $pb.GeneratedMessage {
  factory SetUnattendedQuietRequest({
    $core.bool? quiet,
    $fixnum.Int64? revision,
  }) {
    final result = SetUnattendedQuietRequest._();
    if (quiet != null) result.quiet = quiet;
    if (revision != null) result.revision = revision;
    return result;
  }

  SetUnattendedQuietRequest._();

  factory SetUnattendedQuietRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetUnattendedQuietRequest()..mergeFromBuffer(data, registry);
  factory SetUnattendedQuietRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetUnattendedQuietRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetUnattendedQuietRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetUnattendedQuietRequest.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'quiet')
    ..aInt64(2, _omitFieldNames ? '' : 'revision')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetUnattendedQuietRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetUnattendedQuietRequest copyWith(
          void Function(SetUnattendedQuietRequest) updates) =>
      super.copyWith((message) => updates(message as SetUnattendedQuietRequest))
          as SetUnattendedQuietRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetUnattendedQuietRequest() / SetUnattendedQuietRequest.new instead')
  static SetUnattendedQuietRequest create() => SetUnattendedQuietRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SetUnattendedQuietRequest._();
  @$core.override
  SetUnattendedQuietRequest createEmptyInstance() =>
      SetUnattendedQuietRequest._();
  @$core.pragma('dart2js:noInline')
  static SetUnattendedQuietRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetUnattendedQuietRequest>(
          SetUnattendedQuietRequest.$_createMessage);
  static SetUnattendedQuietRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get quiet => $_getBF(0);
  @$pb.TagNumber(1)
  set quiet($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasQuiet() => $_has(0);
  @$pb.TagNumber(1)
  void clearQuiet() => $_clearField(1);

  /// The revision the caller read. A write from an older view is refused, so a
  /// stale screen can never turn quiet off after it was turned on.
  @$pb.TagNumber(2)
  $fixnum.Int64 get revision => $_getI64(1);
  @$pb.TagNumber(2)
  set revision($fixnum.Int64 value) => $_setInt64(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRevision() => $_has(1);
  @$pb.TagNumber(2)
  void clearRevision() => $_clearField(2);
}

class SetUnattendedQuietResponse extends $pb.GeneratedMessage {
  factory SetUnattendedQuietResponse({
    UnattendedQuiet? setting,
    $core.bool? stale,
  }) {
    final result = SetUnattendedQuietResponse._();
    if (setting != null) result.setting = setting;
    if (stale != null) result.stale = stale;
    return result;
  }

  SetUnattendedQuietResponse._();

  factory SetUnattendedQuietResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetUnattendedQuietResponse()..mergeFromBuffer(data, registry);
  factory SetUnattendedQuietResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetUnattendedQuietResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetUnattendedQuietResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetUnattendedQuietResponse.$_createMessage)
    ..aOM<UnattendedQuiet>(1, _omitFieldNames ? '' : 'setting',
        subBuilder: UnattendedQuiet.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'stale')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetUnattendedQuietResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetUnattendedQuietResponse copyWith(
          void Function(SetUnattendedQuietResponse) updates) =>
      super.copyWith(
              (message) => updates(message as SetUnattendedQuietResponse))
          as SetUnattendedQuietResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetUnattendedQuietResponse() / SetUnattendedQuietResponse.new instead')
  static SetUnattendedQuietResponse create() => SetUnattendedQuietResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      SetUnattendedQuietResponse._();
  @$core.override
  SetUnattendedQuietResponse createEmptyInstance() =>
      SetUnattendedQuietResponse._();
  @$core.pragma('dart2js:noInline')
  static SetUnattendedQuietResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetUnattendedQuietResponse>(
          SetUnattendedQuietResponse.$_createMessage);
  static SetUnattendedQuietResponse? _defaultInstance;

  /// The setting as it now stands: the one written, or, when stale is true,
  /// the current one, unchanged.
  @$pb.TagNumber(1)
  UnattendedQuiet get setting => $_getN(0);
  @$pb.TagNumber(1)
  set setting(UnattendedQuiet value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSetting() => $_has(0);
  @$pb.TagNumber(1)
  void clearSetting() => $_clearField(1);
  @$pb.TagNumber(1)
  UnattendedQuiet ensureSetting() => $_ensure(0);

  /// The named revision was not the current one, so nothing was written.
  @$pb.TagNumber(2)
  $core.bool get stale => $_getBF(1);
  @$pb.TagNumber(2)
  set stale($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasStale() => $_has(1);
  @$pb.TagNumber(2)
  void clearStale() => $_clearField(2);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
