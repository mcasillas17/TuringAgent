// This is a generated file - do not edit.
//
// Generated from turing/v1/skills.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;
import 'package:protobuf/well_known_types/google/protobuf/struct.pb.dart' as $1;

import 'common.pbenum.dart' as $2;
import 'skills.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'skills.pbenum.dart';

/// An unsupported executable or script file detected inside a skill bundle.
/// TuringAgent never executes files from a skill bundle; scripts and
/// non-reference files are also excluded from prompts.
class SkillUnsupportedContent extends $pb.GeneratedMessage {
  factory SkillUnsupportedContent({
    $core.String? path,
    $core.String? reason,
  }) {
    final result = SkillUnsupportedContent._();
    if (path != null) result.path = path;
    if (reason != null) result.reason = reason;
    return result;
  }

  SkillUnsupportedContent._();

  factory SkillUnsupportedContent.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillUnsupportedContent()..mergeFromBuffer(data, registry);
  factory SkillUnsupportedContent.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillUnsupportedContent()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SkillUnsupportedContent',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SkillUnsupportedContent.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'path')
    ..aOS(2, _omitFieldNames ? '' : 'reason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillUnsupportedContent clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillUnsupportedContent copyWith(
          void Function(SkillUnsupportedContent) updates) =>
      super.copyWith((message) => updates(message as SkillUnsupportedContent))
          as SkillUnsupportedContent;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SkillUnsupportedContent() / SkillUnsupportedContent.new instead')
  static SkillUnsupportedContent create() => SkillUnsupportedContent._();
  static $pb.GeneratedMessage $_createMessage() => SkillUnsupportedContent._();
  @$core.override
  SkillUnsupportedContent createEmptyInstance() => SkillUnsupportedContent._();
  @$core.pragma('dart2js:noInline')
  static SkillUnsupportedContent getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SkillUnsupportedContent>(
          SkillUnsupportedContent.$_createMessage);
  static SkillUnsupportedContent? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get path => $_getSZ(0);
  @$pb.TagNumber(1)
  set path($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPath() => $_has(0);
  @$pb.TagNumber(1)
  void clearPath() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get reason => $_getSZ(1);
  @$pb.TagNumber(2)
  set reason($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasReason() => $_has(1);
  @$pb.TagNumber(2)
  void clearReason() => $_clearField(2);
}

/// A SKILL.md file and the user's decisions about whether it may load.
/// Metadata and body come from disk on every read; only enabled and capability
/// grants are persisted in SQLite.
class Skill extends $pb.GeneratedMessage {
  factory Skill({
    $core.String? skillId,
    $core.String? name,
    $core.String? description,
    $core.String? body,
    $core.String? category,
    $core.String? version,
    $core.String? author,
    $core.String? license,
    $core.Iterable<$core.String>? requires,
    $core.Iterable<$core.String>? grantedCapabilities,
    $core.Iterable<$core.String>? missingCapabilities,
    $core.bool? enabled,
    $core.String? parseError,
    $core.String? folderPath,
    $core.String? compatibility,
    $core.Iterable<$core.MapEntry<$core.String, $core.String>>? metadata,
    $core.Iterable<$core.String>? allowedTools,
    $core.Iterable<SkillUnsupportedContent>? unsupportedContent,
    $core.String? contentHash,
  }) {
    final result = Skill._();
    if (skillId != null) result.skillId = skillId;
    if (name != null) result.name = name;
    if (description != null) result.description = description;
    if (body != null) result.body = body;
    if (category != null) result.category = category;
    if (version != null) result.version = version;
    if (author != null) result.author = author;
    if (license != null) result.license = license;
    if (requires != null) result.requires.addAll(requires);
    if (grantedCapabilities != null)
      result.grantedCapabilities.addAll(grantedCapabilities);
    if (missingCapabilities != null)
      result.missingCapabilities.addAll(missingCapabilities);
    if (enabled != null) result.enabled = enabled;
    if (parseError != null) result.parseError = parseError;
    if (folderPath != null) result.folderPath = folderPath;
    if (compatibility != null) result.compatibility = compatibility;
    if (metadata != null) result.metadata.addEntries(metadata);
    if (allowedTools != null) result.allowedTools.addAll(allowedTools);
    if (unsupportedContent != null)
      result.unsupportedContent.addAll(unsupportedContent);
    if (contentHash != null) result.contentHash = contentHash;
    return result;
  }

  Skill._();

  factory Skill.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Skill()..mergeFromBuffer(data, registry);
  factory Skill.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Skill()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Skill',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: Skill.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'skillId')
    ..aOS(2, _omitFieldNames ? '' : 'name')
    ..aOS(3, _omitFieldNames ? '' : 'description')
    ..aOS(4, _omitFieldNames ? '' : 'body')
    ..aOS(5, _omitFieldNames ? '' : 'category')
    ..aOS(6, _omitFieldNames ? '' : 'version')
    ..aOS(7, _omitFieldNames ? '' : 'author')
    ..aOS(8, _omitFieldNames ? '' : 'license')
    ..pPS(9, _omitFieldNames ? '' : 'requires')
    ..pPS(10, _omitFieldNames ? '' : 'grantedCapabilities')
    ..pPS(11, _omitFieldNames ? '' : 'missingCapabilities')
    ..aOB(12, _omitFieldNames ? '' : 'enabled')
    ..aOS(13, _omitFieldNames ? '' : 'parseError')
    ..aOS(14, _omitFieldNames ? '' : 'folderPath')
    ..aOS(15, _omitFieldNames ? '' : 'compatibility')
    ..m<$core.String, $core.String>(16, _omitFieldNames ? '' : 'metadata',
        entryClassName: 'Skill.MetadataEntry',
        keyFieldType: $pb.PbFieldType.OS,
        valueFieldType: $pb.PbFieldType.OS,
        packageName: const $pb.PackageName('turing.v1'))
    ..pPS(17, _omitFieldNames ? '' : 'allowedTools')
    ..pPM<SkillUnsupportedContent>(
        18, _omitFieldNames ? '' : 'unsupportedContent',
        subBuilder: SkillUnsupportedContent.$_createMessage)
    ..aOS(19, _omitFieldNames ? '' : 'contentHash')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Skill clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Skill copyWith(void Function(Skill) updates) =>
      super.copyWith((message) => updates(message as Skill)) as Skill;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Skill() / Skill.new instead')
  static Skill create() => Skill._();
  static $pb.GeneratedMessage $_createMessage() => Skill._();
  @$core.override
  Skill createEmptyInstance() => Skill._();
  @$core.pragma('dart2js:noInline')
  static Skill getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Skill>(Skill.$_createMessage);
  static Skill? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get skillId => $_getSZ(0);
  @$pb.TagNumber(1)
  set skillId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSkillId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSkillId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get name => $_getSZ(1);
  @$pb.TagNumber(2)
  set name($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasName() => $_has(1);
  @$pb.TagNumber(2)
  void clearName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get description => $_getSZ(2);
  @$pb.TagNumber(3)
  set description($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDescription() => $_has(2);
  @$pb.TagNumber(3)
  void clearDescription() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get body => $_getSZ(3);
  @$pb.TagNumber(4)
  set body($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasBody() => $_has(3);
  @$pb.TagNumber(4)
  void clearBody() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get category => $_getSZ(4);
  @$pb.TagNumber(5)
  set category($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasCategory() => $_has(4);
  @$pb.TagNumber(5)
  void clearCategory() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get version => $_getSZ(5);
  @$pb.TagNumber(6)
  set version($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasVersion() => $_has(5);
  @$pb.TagNumber(6)
  void clearVersion() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get author => $_getSZ(6);
  @$pb.TagNumber(7)
  set author($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasAuthor() => $_has(6);
  @$pb.TagNumber(7)
  void clearAuthor() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get license => $_getSZ(7);
  @$pb.TagNumber(8)
  set license($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasLicense() => $_has(7);
  @$pb.TagNumber(8)
  void clearLicense() => $_clearField(8);

  @$pb.TagNumber(9)
  $pb.PbList<$core.String> get requires => $_getList(8);

  @$pb.TagNumber(10)
  $pb.PbList<$core.String> get grantedCapabilities => $_getList(9);

  @$pb.TagNumber(11)
  $pb.PbList<$core.String> get missingCapabilities => $_getList(10);

  @$pb.TagNumber(12)
  $core.bool get enabled => $_getBF(11);
  @$pb.TagNumber(12)
  set enabled($core.bool value) => $_setBool(11, value);
  @$pb.TagNumber(12)
  $core.bool hasEnabled() => $_has(11);
  @$pb.TagNumber(12)
  void clearEnabled() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.String get parseError => $_getSZ(12);
  @$pb.TagNumber(13)
  set parseError($core.String value) => $_setString(12, value);
  @$pb.TagNumber(13)
  $core.bool hasParseError() => $_has(12);
  @$pb.TagNumber(13)
  void clearParseError() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.String get folderPath => $_getSZ(13);
  @$pb.TagNumber(14)
  set folderPath($core.String value) => $_setString(13, value);
  @$pb.TagNumber(14)
  $core.bool hasFolderPath() => $_has(13);
  @$pb.TagNumber(14)
  void clearFolderPath() => $_clearField(14);

  /// Standard Agent Skills compatibility note (untrusted informational metadata).
  @$pb.TagNumber(15)
  $core.String get compatibility => $_getSZ(14);
  @$pb.TagNumber(15)
  set compatibility($core.String value) => $_setString(14, value);
  @$pb.TagNumber(15)
  $core.bool hasCompatibility() => $_has(14);
  @$pb.TagNumber(15)
  void clearCompatibility() => $_clearField(15);

  /// Standard Agent Skills arbitrary string metadata map (untrusted metadata).
  @$pb.TagNumber(16)
  $pb.PbMap<$core.String, $core.String> get metadata => $_getMap(15);

  /// Standard Agent Skills `allowed-tools` entries parsed from SKILL.md.
  /// Strictly untrusted requested metadata for owner inspection; never enables
  /// a tool, grants a capability, modifies tool policy, or authorizes a call.
  @$pb.TagNumber(17)
  $pb.PbList<$core.String> get allowedTools => $_getList(16);

  /// Unsupported executable or script files detected inside the skill bundle.
  /// Never executed; scripts and non-reference files are excluded from prompts.
  @$pb.TagNumber(18)
  $pb.PbList<SkillUnsupportedContent> get unsupportedContent => $_getList(17);

  /// SHA-256 hex hash of the raw SKILL.md bytes on disk, used for compare-and-set
  /// edits (OPS-003). Empty when SKILL.md could not be read.
  @$pb.TagNumber(19)
  $core.String get contentHash => $_getSZ(18);
  @$pb.TagNumber(19)
  set contentHash($core.String value) => $_setString(18, value);
  @$pb.TagNumber(19)
  $core.bool hasContentHash() => $_has(18);
  @$pb.TagNumber(19)
  void clearContentHash() => $_clearField(19);
}

class ListSkillsRequest extends $pb.GeneratedMessage {
  factory ListSkillsRequest() => ListSkillsRequest._();

  ListSkillsRequest._();

  factory ListSkillsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSkillsRequest()..mergeFromBuffer(data, registry);
  factory ListSkillsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSkillsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSkillsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListSkillsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSkillsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSkillsRequest copyWith(void Function(ListSkillsRequest) updates) =>
      super.copyWith((message) => updates(message as ListSkillsRequest))
          as ListSkillsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ListSkillsRequest() / ListSkillsRequest.new instead')
  static ListSkillsRequest create() => ListSkillsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListSkillsRequest._();
  @$core.override
  ListSkillsRequest createEmptyInstance() => ListSkillsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListSkillsRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<ListSkillsRequest>(
          ListSkillsRequest.$_createMessage);
  static ListSkillsRequest? _defaultInstance;
}

class ListSkillsResponse extends $pb.GeneratedMessage {
  factory ListSkillsResponse({
    $core.Iterable<Skill>? skills,
    $core.bool? skillsRootWritable,
  }) {
    final result = ListSkillsResponse._();
    if (skills != null) result.skills.addAll(skills);
    if (skillsRootWritable != null)
      result.skillsRootWritable = skillsRootWritable;
    return result;
  }

  ListSkillsResponse._();

  factory ListSkillsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSkillsResponse()..mergeFromBuffer(data, registry);
  factory ListSkillsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSkillsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSkillsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListSkillsResponse.$_createMessage)
    ..pPM<Skill>(1, _omitFieldNames ? '' : 'skills',
        subBuilder: Skill.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'skillsRootWritable')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSkillsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSkillsResponse copyWith(void Function(ListSkillsResponse) updates) =>
      super.copyWith((message) => updates(message as ListSkillsResponse))
          as ListSkillsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ListSkillsResponse() / ListSkillsResponse.new instead')
  static ListSkillsResponse create() => ListSkillsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListSkillsResponse._();
  @$core.override
  ListSkillsResponse createEmptyInstance() => ListSkillsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListSkillsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListSkillsResponse>(
          ListSkillsResponse.$_createMessage);
  static ListSkillsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<Skill> get skills => $_getList(0);

  /// Whether SKILLS_ROOT is writable for in-app skill import and editing.
  @$pb.TagNumber(2)
  $core.bool get skillsRootWritable => $_getBF(1);
  @$pb.TagNumber(2)
  set skillsRootWritable($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSkillsRootWritable() => $_has(1);
  @$pb.TagNumber(2)
  void clearSkillsRootWritable() => $_clearField(2);
}

class GetSkillRequest extends $pb.GeneratedMessage {
  factory GetSkillRequest({
    $core.String? skillId,
  }) {
    final result = GetSkillRequest._();
    if (skillId != null) result.skillId = skillId;
    return result;
  }

  GetSkillRequest._();

  factory GetSkillRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSkillRequest()..mergeFromBuffer(data, registry);
  factory GetSkillRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSkillRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSkillRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetSkillRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'skillId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSkillRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSkillRequest copyWith(void Function(GetSkillRequest) updates) =>
      super.copyWith((message) => updates(message as GetSkillRequest))
          as GetSkillRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use GetSkillRequest() / GetSkillRequest.new instead')
  static GetSkillRequest create() => GetSkillRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetSkillRequest._();
  @$core.override
  GetSkillRequest createEmptyInstance() => GetSkillRequest._();
  @$core.pragma('dart2js:noInline')
  static GetSkillRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<GetSkillRequest>(
          GetSkillRequest.$_createMessage);
  static GetSkillRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get skillId => $_getSZ(0);
  @$pb.TagNumber(1)
  set skillId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSkillId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSkillId() => $_clearField(1);
}

class SetSkillEnabledRequest extends $pb.GeneratedMessage {
  factory SetSkillEnabledRequest({
    $core.String? skillId,
    $core.bool? enabled,
  }) {
    final result = SetSkillEnabledRequest._();
    if (skillId != null) result.skillId = skillId;
    if (enabled != null) result.enabled = enabled;
    return result;
  }

  SetSkillEnabledRequest._();

  factory SetSkillEnabledRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetSkillEnabledRequest()..mergeFromBuffer(data, registry);
  factory SetSkillEnabledRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetSkillEnabledRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetSkillEnabledRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetSkillEnabledRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'skillId')
    ..aOB(2, _omitFieldNames ? '' : 'enabled')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetSkillEnabledRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetSkillEnabledRequest copyWith(
          void Function(SetSkillEnabledRequest) updates) =>
      super.copyWith((message) => updates(message as SetSkillEnabledRequest))
          as SetSkillEnabledRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetSkillEnabledRequest() / SetSkillEnabledRequest.new instead')
  static SetSkillEnabledRequest create() => SetSkillEnabledRequest._();
  static $pb.GeneratedMessage $_createMessage() => SetSkillEnabledRequest._();
  @$core.override
  SetSkillEnabledRequest createEmptyInstance() => SetSkillEnabledRequest._();
  @$core.pragma('dart2js:noInline')
  static SetSkillEnabledRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetSkillEnabledRequest>(
          SetSkillEnabledRequest.$_createMessage);
  static SetSkillEnabledRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get skillId => $_getSZ(0);
  @$pb.TagNumber(1)
  set skillId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSkillId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSkillId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get enabled => $_getBF(1);
  @$pb.TagNumber(2)
  set enabled($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasEnabled() => $_has(1);
  @$pb.TagNumber(2)
  void clearEnabled() => $_clearField(2);
}

class SetSkillCapabilityGrantRequest extends $pb.GeneratedMessage {
  factory SetSkillCapabilityGrantRequest({
    $core.String? skillId,
    $core.String? capability,
    $core.bool? granted,
  }) {
    final result = SetSkillCapabilityGrantRequest._();
    if (skillId != null) result.skillId = skillId;
    if (capability != null) result.capability = capability;
    if (granted != null) result.granted = granted;
    return result;
  }

  SetSkillCapabilityGrantRequest._();

  factory SetSkillCapabilityGrantRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetSkillCapabilityGrantRequest()..mergeFromBuffer(data, registry);
  factory SetSkillCapabilityGrantRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SetSkillCapabilityGrantRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SetSkillCapabilityGrantRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SetSkillCapabilityGrantRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'skillId')
    ..aOS(2, _omitFieldNames ? '' : 'capability')
    ..aOB(3, _omitFieldNames ? '' : 'granted')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetSkillCapabilityGrantRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SetSkillCapabilityGrantRequest copyWith(
          void Function(SetSkillCapabilityGrantRequest) updates) =>
      super.copyWith(
              (message) => updates(message as SetSkillCapabilityGrantRequest))
          as SetSkillCapabilityGrantRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SetSkillCapabilityGrantRequest() / SetSkillCapabilityGrantRequest.new instead')
  static SetSkillCapabilityGrantRequest create() =>
      SetSkillCapabilityGrantRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      SetSkillCapabilityGrantRequest._();
  @$core.override
  SetSkillCapabilityGrantRequest createEmptyInstance() =>
      SetSkillCapabilityGrantRequest._();
  @$core.pragma('dart2js:noInline')
  static SetSkillCapabilityGrantRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SetSkillCapabilityGrantRequest>(
          SetSkillCapabilityGrantRequest.$_createMessage);
  static SetSkillCapabilityGrantRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get skillId => $_getSZ(0);
  @$pb.TagNumber(1)
  set skillId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSkillId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSkillId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get capability => $_getSZ(1);
  @$pb.TagNumber(2)
  set capability($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCapability() => $_has(1);
  @$pb.TagNumber(2)
  void clearCapability() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get granted => $_getBF(2);
  @$pb.TagNumber(3)
  set granted($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasGranted() => $_has(2);
  @$pb.TagNumber(3)
  void clearGranted() => $_clearField(3);
}

/// One file inside an incoming skill bundle staged for quarantine review
/// (SKL-002). Paths are bundle-relative (e.g. "SKILL.md", "references/guide.md").
class SkillBundleFile extends $pb.GeneratedMessage {
  factory SkillBundleFile({
    $core.String? path,
    $core.List<$core.int>? content,
    $core.bool? executable,
  }) {
    final result = SkillBundleFile._();
    if (path != null) result.path = path;
    if (content != null) result.content = content;
    if (executable != null) result.executable = executable;
    return result;
  }

  SkillBundleFile._();

  factory SkillBundleFile.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillBundleFile()..mergeFromBuffer(data, registry);
  factory SkillBundleFile.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillBundleFile()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SkillBundleFile',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SkillBundleFile.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'path')
    ..a<$core.List<$core.int>>(
        2, _omitFieldNames ? '' : 'content', $pb.PbFieldType.OY)
    ..aOB(3, _omitFieldNames ? '' : 'executable')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillBundleFile clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillBundleFile copyWith(void Function(SkillBundleFile) updates) =>
      super.copyWith((message) => updates(message as SkillBundleFile))
          as SkillBundleFile;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SkillBundleFile() / SkillBundleFile.new instead')
  static SkillBundleFile create() => SkillBundleFile._();
  static $pb.GeneratedMessage $_createMessage() => SkillBundleFile._();
  @$core.override
  SkillBundleFile createEmptyInstance() => SkillBundleFile._();
  @$core.pragma('dart2js:noInline')
  static SkillBundleFile getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SkillBundleFile>(
          SkillBundleFile.$_createMessage);
  static SkillBundleFile? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get path => $_getSZ(0);
  @$pb.TagNumber(1)
  set path($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPath() => $_has(0);
  @$pb.TagNumber(1)
  void clearPath() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.List<$core.int> get content => $_getN(1);
  @$pb.TagNumber(2)
  set content($core.List<$core.int> value) => $_setBytes(1, value);
  @$pb.TagNumber(2)
  $core.bool hasContent() => $_has(1);
  @$pb.TagNumber(2)
  void clearContent() => $_clearField(2);

  /// Informational flag when the incoming source marked this file executable;
  /// Turing always strips execute bits on disk and records a warning finding.
  @$pb.TagNumber(3)
  $core.bool get executable => $_getBF(2);
  @$pb.TagNumber(3)
  set executable($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasExecutable() => $_has(2);
  @$pb.TagNumber(3)
  void clearExecutable() => $_clearField(3);
}

/// A scanner diagnostic attached to a staged skill bundle or edit preview.
class SkillImportFinding extends $pb.GeneratedMessage {
  factory SkillImportFinding({
    SkillImportFindingSeverity? severity,
    $core.String? code,
    $core.String? path,
    $core.String? message,
  }) {
    final result = SkillImportFinding._();
    if (severity != null) result.severity = severity;
    if (code != null) result.code = code;
    if (path != null) result.path = path;
    if (message != null) result.message = message;
    return result;
  }

  SkillImportFinding._();

  factory SkillImportFinding.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillImportFinding()..mergeFromBuffer(data, registry);
  factory SkillImportFinding.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillImportFinding()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SkillImportFinding',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SkillImportFinding.$_createMessage)
    ..aE<SkillImportFindingSeverity>(1, _omitFieldNames ? '' : 'severity',
        enumValues: SkillImportFindingSeverity.values)
    ..aOS(2, _omitFieldNames ? '' : 'code')
    ..aOS(3, _omitFieldNames ? '' : 'path')
    ..aOS(4, _omitFieldNames ? '' : 'message')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillImportFinding clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillImportFinding copyWith(void Function(SkillImportFinding) updates) =>
      super.copyWith((message) => updates(message as SkillImportFinding))
          as SkillImportFinding;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SkillImportFinding() / SkillImportFinding.new instead')
  static SkillImportFinding create() => SkillImportFinding._();
  static $pb.GeneratedMessage $_createMessage() => SkillImportFinding._();
  @$core.override
  SkillImportFinding createEmptyInstance() => SkillImportFinding._();
  @$core.pragma('dart2js:noInline')
  static SkillImportFinding getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SkillImportFinding>(
          SkillImportFinding.$_createMessage);
  static SkillImportFinding? _defaultInstance;

  @$pb.TagNumber(1)
  SkillImportFindingSeverity get severity => $_getN(0);
  @$pb.TagNumber(1)
  set severity(SkillImportFindingSeverity value) => $_setField(1, value);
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
  $core.String get path => $_getSZ(2);
  @$pb.TagNumber(3)
  set path($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPath() => $_has(2);
  @$pb.TagNumber(3)
  void clearPath() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get message => $_getSZ(3);
  @$pb.TagNumber(4)
  set message($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasMessage() => $_has(3);
  @$pb.TagNumber(4)
  void clearMessage() => $_clearField(4);
}

/// Unified diff for one non-SKILL.md UTF-8 text file (such as references/*.md).
class SkillFileDiff extends $pb.GeneratedMessage {
  factory SkillFileDiff({
    $core.String? path,
    $core.String? diff,
  }) {
    final result = SkillFileDiff._();
    if (path != null) result.path = path;
    if (diff != null) result.diff = diff;
    return result;
  }

  SkillFileDiff._();

  factory SkillFileDiff.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillFileDiff()..mergeFromBuffer(data, registry);
  factory SkillFileDiff.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillFileDiff()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SkillFileDiff',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SkillFileDiff.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'path')
    ..aOS(2, _omitFieldNames ? '' : 'diff')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillFileDiff clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillFileDiff copyWith(void Function(SkillFileDiff) updates) =>
      super.copyWith((message) => updates(message as SkillFileDiff))
          as SkillFileDiff;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SkillFileDiff() / SkillFileDiff.new instead')
  static SkillFileDiff create() => SkillFileDiff._();
  static $pb.GeneratedMessage $_createMessage() => SkillFileDiff._();
  @$core.override
  SkillFileDiff createEmptyInstance() => SkillFileDiff._();
  @$core.pragma('dart2js:noInline')
  static SkillFileDiff getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SkillFileDiff>(
          SkillFileDiff.$_createMessage);
  static SkillFileDiff? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get path => $_getSZ(0);
  @$pb.TagNumber(1)
  set path($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasPath() => $_has(0);
  @$pb.TagNumber(1)
  void clearPath() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get diff => $_getSZ(1);
  @$pb.TagNumber(2)
  set diff($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDiff() => $_has(1);
  @$pb.TagNumber(2)
  void clearDiff() => $_clearField(2);
}

/// Reviewable diff between an existing installed skill bundle (if any) and a
/// staged bundle or edited SKILL.md.
class SkillImportDiff extends $pb.GeneratedMessage {
  factory SkillImportDiff({
    $core.bool? isNewSkill,
    $core.String? existingBundleHash,
    $core.String? stagedBundleHash,
    $core.String? skillMdDiff,
    $core.Iterable<$core.String>? addedFiles,
    $core.Iterable<$core.String>? modifiedFiles,
    $core.Iterable<$core.String>? removedFiles,
    $core.Iterable<$core.String>? addedRequires,
    $core.Iterable<$core.String>? removedRequires,
    $core.Iterable<SkillFileDiff>? fileDiffs,
  }) {
    final result = SkillImportDiff._();
    if (isNewSkill != null) result.isNewSkill = isNewSkill;
    if (existingBundleHash != null)
      result.existingBundleHash = existingBundleHash;
    if (stagedBundleHash != null) result.stagedBundleHash = stagedBundleHash;
    if (skillMdDiff != null) result.skillMdDiff = skillMdDiff;
    if (addedFiles != null) result.addedFiles.addAll(addedFiles);
    if (modifiedFiles != null) result.modifiedFiles.addAll(modifiedFiles);
    if (removedFiles != null) result.removedFiles.addAll(removedFiles);
    if (addedRequires != null) result.addedRequires.addAll(addedRequires);
    if (removedRequires != null) result.removedRequires.addAll(removedRequires);
    if (fileDiffs != null) result.fileDiffs.addAll(fileDiffs);
    return result;
  }

  SkillImportDiff._();

  factory SkillImportDiff.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillImportDiff()..mergeFromBuffer(data, registry);
  factory SkillImportDiff.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillImportDiff()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SkillImportDiff',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SkillImportDiff.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'isNewSkill')
    ..aOS(2, _omitFieldNames ? '' : 'existingBundleHash')
    ..aOS(3, _omitFieldNames ? '' : 'stagedBundleHash')
    ..aOS(4, _omitFieldNames ? '' : 'skillMdDiff')
    ..pPS(5, _omitFieldNames ? '' : 'addedFiles')
    ..pPS(6, _omitFieldNames ? '' : 'modifiedFiles')
    ..pPS(7, _omitFieldNames ? '' : 'removedFiles')
    ..pPS(8, _omitFieldNames ? '' : 'addedRequires')
    ..pPS(9, _omitFieldNames ? '' : 'removedRequires')
    ..pPM<SkillFileDiff>(10, _omitFieldNames ? '' : 'fileDiffs',
        subBuilder: SkillFileDiff.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillImportDiff clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillImportDiff copyWith(void Function(SkillImportDiff) updates) =>
      super.copyWith((message) => updates(message as SkillImportDiff))
          as SkillImportDiff;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SkillImportDiff() / SkillImportDiff.new instead')
  static SkillImportDiff create() => SkillImportDiff._();
  static $pb.GeneratedMessage $_createMessage() => SkillImportDiff._();
  @$core.override
  SkillImportDiff createEmptyInstance() => SkillImportDiff._();
  @$core.pragma('dart2js:noInline')
  static SkillImportDiff getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SkillImportDiff>(
          SkillImportDiff.$_createMessage);
  static SkillImportDiff? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get isNewSkill => $_getBF(0);
  @$pb.TagNumber(1)
  set isNewSkill($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasIsNewSkill() => $_has(0);
  @$pb.TagNumber(1)
  void clearIsNewSkill() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get existingBundleHash => $_getSZ(1);
  @$pb.TagNumber(2)
  set existingBundleHash($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasExistingBundleHash() => $_has(1);
  @$pb.TagNumber(2)
  void clearExistingBundleHash() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get stagedBundleHash => $_getSZ(2);
  @$pb.TagNumber(3)
  set stagedBundleHash($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasStagedBundleHash() => $_has(2);
  @$pb.TagNumber(3)
  void clearStagedBundleHash() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get skillMdDiff => $_getSZ(3);
  @$pb.TagNumber(4)
  set skillMdDiff($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasSkillMdDiff() => $_has(3);
  @$pb.TagNumber(4)
  void clearSkillMdDiff() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<$core.String> get addedFiles => $_getList(4);

  @$pb.TagNumber(6)
  $pb.PbList<$core.String> get modifiedFiles => $_getList(5);

  @$pb.TagNumber(7)
  $pb.PbList<$core.String> get removedFiles => $_getList(6);

  @$pb.TagNumber(8)
  $pb.PbList<$core.String> get addedRequires => $_getList(7);

  @$pb.TagNumber(9)
  $pb.PbList<$core.String> get removedRequires => $_getList(8);

  /// Per-file unified diffs for added, modified, or removed reference files.
  @$pb.TagNumber(10)
  $pb.PbList<SkillFileDiff> get fileDiffs => $_getList(9);
}

/// A validated skill bundle held in quarantine until the owner explicitly
/// installs (disabled, zero grants) or discards it (SKL-002). Staged bundles
/// are never discoverable by runs.
class StagedSkillImport extends $pb.GeneratedMessage {
  factory StagedSkillImport({
    $core.String? importId,
    $core.String? skillId,
    $core.String? bundleHash,
    $core.String? sourceUrl,
    $core.String? license,
    $core.String? origin,
    $core.String? stagedAt,
    $core.bool? idempotentNoChange,
    Skill? preview,
    $core.Iterable<SkillImportFinding>? findings,
    SkillImportDiff? diff,
  }) {
    final result = StagedSkillImport._();
    if (importId != null) result.importId = importId;
    if (skillId != null) result.skillId = skillId;
    if (bundleHash != null) result.bundleHash = bundleHash;
    if (sourceUrl != null) result.sourceUrl = sourceUrl;
    if (license != null) result.license = license;
    if (origin != null) result.origin = origin;
    if (stagedAt != null) result.stagedAt = stagedAt;
    if (idempotentNoChange != null)
      result.idempotentNoChange = idempotentNoChange;
    if (preview != null) result.preview = preview;
    if (findings != null) result.findings.addAll(findings);
    if (diff != null) result.diff = diff;
    return result;
  }

  StagedSkillImport._();

  factory StagedSkillImport.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StagedSkillImport()..mergeFromBuffer(data, registry);
  factory StagedSkillImport.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StagedSkillImport()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StagedSkillImport',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: StagedSkillImport.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'importId')
    ..aOS(2, _omitFieldNames ? '' : 'skillId')
    ..aOS(3, _omitFieldNames ? '' : 'bundleHash')
    ..aOS(4, _omitFieldNames ? '' : 'sourceUrl')
    ..aOS(5, _omitFieldNames ? '' : 'license')
    ..aOS(6, _omitFieldNames ? '' : 'origin')
    ..aOS(7, _omitFieldNames ? '' : 'stagedAt')
    ..aOB(8, _omitFieldNames ? '' : 'idempotentNoChange')
    ..aOM<Skill>(9, _omitFieldNames ? '' : 'preview',
        subBuilder: Skill.$_createMessage)
    ..pPM<SkillImportFinding>(10, _omitFieldNames ? '' : 'findings',
        subBuilder: SkillImportFinding.$_createMessage)
    ..aOM<SkillImportDiff>(11, _omitFieldNames ? '' : 'diff',
        subBuilder: SkillImportDiff.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StagedSkillImport clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StagedSkillImport copyWith(void Function(StagedSkillImport) updates) =>
      super.copyWith((message) => updates(message as StagedSkillImport))
          as StagedSkillImport;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use StagedSkillImport() / StagedSkillImport.new instead')
  static StagedSkillImport create() => StagedSkillImport._();
  static $pb.GeneratedMessage $_createMessage() => StagedSkillImport._();
  @$core.override
  StagedSkillImport createEmptyInstance() => StagedSkillImport._();
  @$core.pragma('dart2js:noInline')
  static StagedSkillImport getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<StagedSkillImport>(
          StagedSkillImport.$_createMessage);
  static StagedSkillImport? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get importId => $_getSZ(0);
  @$pb.TagNumber(1)
  set importId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasImportId() => $_has(0);
  @$pb.TagNumber(1)
  void clearImportId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get skillId => $_getSZ(1);
  @$pb.TagNumber(2)
  set skillId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSkillId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSkillId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get bundleHash => $_getSZ(2);
  @$pb.TagNumber(3)
  set bundleHash($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasBundleHash() => $_has(2);
  @$pb.TagNumber(3)
  void clearBundleHash() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get sourceUrl => $_getSZ(3);
  @$pb.TagNumber(4)
  set sourceUrl($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasSourceUrl() => $_has(3);
  @$pb.TagNumber(4)
  void clearSourceUrl() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get license => $_getSZ(4);
  @$pb.TagNumber(5)
  set license($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasLicense() => $_has(4);
  @$pb.TagNumber(5)
  void clearLicense() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get origin => $_getSZ(5);
  @$pb.TagNumber(6)
  set origin($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasOrigin() => $_has(5);
  @$pb.TagNumber(6)
  void clearOrigin() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get stagedAt => $_getSZ(6);
  @$pb.TagNumber(7)
  set stagedAt($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasStagedAt() => $_has(6);
  @$pb.TagNumber(7)
  void clearStagedAt() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.bool get idempotentNoChange => $_getBF(7);
  @$pb.TagNumber(8)
  set idempotentNoChange($core.bool value) => $_setBool(7, value);
  @$pb.TagNumber(8)
  $core.bool hasIdempotentNoChange() => $_has(7);
  @$pb.TagNumber(8)
  void clearIdempotentNoChange() => $_clearField(8);

  @$pb.TagNumber(9)
  Skill get preview => $_getN(8);
  @$pb.TagNumber(9)
  set preview(Skill value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasPreview() => $_has(8);
  @$pb.TagNumber(9)
  void clearPreview() => $_clearField(9);
  @$pb.TagNumber(9)
  Skill ensurePreview() => $_ensure(8);

  @$pb.TagNumber(10)
  $pb.PbList<SkillImportFinding> get findings => $_getList(9);

  @$pb.TagNumber(11)
  SkillImportDiff get diff => $_getN(10);
  @$pb.TagNumber(11)
  set diff(SkillImportDiff value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasDiff() => $_has(10);
  @$pb.TagNumber(11)
  void clearDiff() => $_clearField(11);
  @$pb.TagNumber(11)
  SkillImportDiff ensureDiff() => $_ensure(10);
}

/// Reversible snapshot captured immediately before installing a staged skill
/// bundle or saving a SKILL.md edit.
class SkillRollbackRecord extends $pb.GeneratedMessage {
  factory SkillRollbackRecord({
    $core.String? rollbackId,
    $core.String? skillId,
    $core.String? previousBundleHash,
    $core.String? installedBundleHash,
    $core.bool? hadPrevious,
    $core.String? createdAt,
  }) {
    final result = SkillRollbackRecord._();
    if (rollbackId != null) result.rollbackId = rollbackId;
    if (skillId != null) result.skillId = skillId;
    if (previousBundleHash != null)
      result.previousBundleHash = previousBundleHash;
    if (installedBundleHash != null)
      result.installedBundleHash = installedBundleHash;
    if (hadPrevious != null) result.hadPrevious = hadPrevious;
    if (createdAt != null) result.createdAt = createdAt;
    return result;
  }

  SkillRollbackRecord._();

  factory SkillRollbackRecord.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillRollbackRecord()..mergeFromBuffer(data, registry);
  factory SkillRollbackRecord.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillRollbackRecord()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SkillRollbackRecord',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SkillRollbackRecord.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'rollbackId')
    ..aOS(2, _omitFieldNames ? '' : 'skillId')
    ..aOS(3, _omitFieldNames ? '' : 'previousBundleHash')
    ..aOS(4, _omitFieldNames ? '' : 'installedBundleHash')
    ..aOB(5, _omitFieldNames ? '' : 'hadPrevious')
    ..aOS(6, _omitFieldNames ? '' : 'createdAt')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillRollbackRecord clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillRollbackRecord copyWith(void Function(SkillRollbackRecord) updates) =>
      super.copyWith((message) => updates(message as SkillRollbackRecord))
          as SkillRollbackRecord;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use SkillRollbackRecord() / SkillRollbackRecord.new instead')
  static SkillRollbackRecord create() => SkillRollbackRecord._();
  static $pb.GeneratedMessage $_createMessage() => SkillRollbackRecord._();
  @$core.override
  SkillRollbackRecord createEmptyInstance() => SkillRollbackRecord._();
  @$core.pragma('dart2js:noInline')
  static SkillRollbackRecord getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SkillRollbackRecord>(
          SkillRollbackRecord.$_createMessage);
  static SkillRollbackRecord? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get rollbackId => $_getSZ(0);
  @$pb.TagNumber(1)
  set rollbackId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRollbackId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRollbackId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get skillId => $_getSZ(1);
  @$pb.TagNumber(2)
  set skillId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSkillId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSkillId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get previousBundleHash => $_getSZ(2);
  @$pb.TagNumber(3)
  set previousBundleHash($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPreviousBundleHash() => $_has(2);
  @$pb.TagNumber(3)
  void clearPreviousBundleHash() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get installedBundleHash => $_getSZ(3);
  @$pb.TagNumber(4)
  set installedBundleHash($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasInstalledBundleHash() => $_has(3);
  @$pb.TagNumber(4)
  void clearInstalledBundleHash() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get hadPrevious => $_getBF(4);
  @$pb.TagNumber(5)
  set hadPrevious($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasHadPrevious() => $_has(4);
  @$pb.TagNumber(5)
  void clearHadPrevious() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get createdAt => $_getSZ(5);
  @$pb.TagNumber(6)
  set createdAt($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasCreatedAt() => $_has(5);
  @$pb.TagNumber(6)
  void clearCreatedAt() => $_clearField(6);
}

class StageSkillImportRequest extends $pb.GeneratedMessage {
  factory StageSkillImportRequest({
    $core.String? skillId,
    $core.Iterable<SkillBundleFile>? files,
    $core.String? sourceUrl,
    $core.String? expectedExistingBundleHash,
  }) {
    final result = StageSkillImportRequest._();
    if (skillId != null) result.skillId = skillId;
    if (files != null) result.files.addAll(files);
    if (sourceUrl != null) result.sourceUrl = sourceUrl;
    if (expectedExistingBundleHash != null)
      result.expectedExistingBundleHash = expectedExistingBundleHash;
    return result;
  }

  StageSkillImportRequest._();

  factory StageSkillImportRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StageSkillImportRequest()..mergeFromBuffer(data, registry);
  factory StageSkillImportRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StageSkillImportRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StageSkillImportRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: StageSkillImportRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'skillId')
    ..pPM<SkillBundleFile>(2, _omitFieldNames ? '' : 'files',
        subBuilder: SkillBundleFile.$_createMessage)
    ..aOS(3, _omitFieldNames ? '' : 'sourceUrl')
    ..aOS(4, _omitFieldNames ? '' : 'expectedExistingBundleHash')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StageSkillImportRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StageSkillImportRequest copyWith(
          void Function(StageSkillImportRequest) updates) =>
      super.copyWith((message) => updates(message as StageSkillImportRequest))
          as StageSkillImportRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use StageSkillImportRequest() / StageSkillImportRequest.new instead')
  static StageSkillImportRequest create() => StageSkillImportRequest._();
  static $pb.GeneratedMessage $_createMessage() => StageSkillImportRequest._();
  @$core.override
  StageSkillImportRequest createEmptyInstance() => StageSkillImportRequest._();
  @$core.pragma('dart2js:noInline')
  static StageSkillImportRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StageSkillImportRequest>(
          StageSkillImportRequest.$_createMessage);
  static StageSkillImportRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get skillId => $_getSZ(0);
  @$pb.TagNumber(1)
  set skillId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSkillId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSkillId() => $_clearField(1);

  @$pb.TagNumber(2)
  $pb.PbList<SkillBundleFile> get files => $_getList(1);

  @$pb.TagNumber(3)
  $core.String get sourceUrl => $_getSZ(2);
  @$pb.TagNumber(3)
  set sourceUrl($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSourceUrl() => $_has(2);
  @$pb.TagNumber(3)
  void clearSourceUrl() => $_clearField(3);

  /// Optional compare-and-set preimage hash of the currently installed bundle.
  @$pb.TagNumber(4)
  $core.String get expectedExistingBundleHash => $_getSZ(3);
  @$pb.TagNumber(4)
  set expectedExistingBundleHash($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasExpectedExistingBundleHash() => $_has(3);
  @$pb.TagNumber(4)
  void clearExpectedExistingBundleHash() => $_clearField(4);
}

class ListStagedSkillImportsRequest extends $pb.GeneratedMessage {
  factory ListStagedSkillImportsRequest() => ListStagedSkillImportsRequest._();

  ListStagedSkillImportsRequest._();

  factory ListStagedSkillImportsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListStagedSkillImportsRequest()..mergeFromBuffer(data, registry);
  factory ListStagedSkillImportsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListStagedSkillImportsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListStagedSkillImportsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListStagedSkillImportsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListStagedSkillImportsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListStagedSkillImportsRequest copyWith(
          void Function(ListStagedSkillImportsRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListStagedSkillImportsRequest))
          as ListStagedSkillImportsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListStagedSkillImportsRequest() / ListStagedSkillImportsRequest.new instead')
  static ListStagedSkillImportsRequest create() =>
      ListStagedSkillImportsRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListStagedSkillImportsRequest._();
  @$core.override
  ListStagedSkillImportsRequest createEmptyInstance() =>
      ListStagedSkillImportsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListStagedSkillImportsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListStagedSkillImportsRequest>(
          ListStagedSkillImportsRequest.$_createMessage);
  static ListStagedSkillImportsRequest? _defaultInstance;
}

class ListStagedSkillImportsResponse extends $pb.GeneratedMessage {
  factory ListStagedSkillImportsResponse({
    $core.Iterable<StagedSkillImport>? imports,
    $core.Iterable<SkillRollbackRecord>? rollbacks,
  }) {
    final result = ListStagedSkillImportsResponse._();
    if (imports != null) result.imports.addAll(imports);
    if (rollbacks != null) result.rollbacks.addAll(rollbacks);
    return result;
  }

  ListStagedSkillImportsResponse._();

  factory ListStagedSkillImportsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListStagedSkillImportsResponse()..mergeFromBuffer(data, registry);
  factory ListStagedSkillImportsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListStagedSkillImportsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListStagedSkillImportsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListStagedSkillImportsResponse.$_createMessage)
    ..pPM<StagedSkillImport>(1, _omitFieldNames ? '' : 'imports',
        subBuilder: StagedSkillImport.$_createMessage)
    ..pPM<SkillRollbackRecord>(2, _omitFieldNames ? '' : 'rollbacks',
        subBuilder: SkillRollbackRecord.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListStagedSkillImportsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListStagedSkillImportsResponse copyWith(
          void Function(ListStagedSkillImportsResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListStagedSkillImportsResponse))
          as ListStagedSkillImportsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListStagedSkillImportsResponse() / ListStagedSkillImportsResponse.new instead')
  static ListStagedSkillImportsResponse create() =>
      ListStagedSkillImportsResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListStagedSkillImportsResponse._();
  @$core.override
  ListStagedSkillImportsResponse createEmptyInstance() =>
      ListStagedSkillImportsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListStagedSkillImportsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListStagedSkillImportsResponse>(
          ListStagedSkillImportsResponse.$_createMessage);
  static ListStagedSkillImportsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<StagedSkillImport> get imports => $_getList(0);

  @$pb.TagNumber(2)
  $pb.PbList<SkillRollbackRecord> get rollbacks => $_getList(1);
}

class InstallStagedSkillRequest extends $pb.GeneratedMessage {
  factory InstallStagedSkillRequest({
    $core.String? importId,
    $core.String? expectedBundleHash,
  }) {
    final result = InstallStagedSkillRequest._();
    if (importId != null) result.importId = importId;
    if (expectedBundleHash != null)
      result.expectedBundleHash = expectedBundleHash;
    return result;
  }

  InstallStagedSkillRequest._();

  factory InstallStagedSkillRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InstallStagedSkillRequest()..mergeFromBuffer(data, registry);
  factory InstallStagedSkillRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InstallStagedSkillRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'InstallStagedSkillRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: InstallStagedSkillRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'importId')
    ..aOS(2, _omitFieldNames ? '' : 'expectedBundleHash')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InstallStagedSkillRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InstallStagedSkillRequest copyWith(
          void Function(InstallStagedSkillRequest) updates) =>
      super.copyWith((message) => updates(message as InstallStagedSkillRequest))
          as InstallStagedSkillRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use InstallStagedSkillRequest() / InstallStagedSkillRequest.new instead')
  static InstallStagedSkillRequest create() => InstallStagedSkillRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      InstallStagedSkillRequest._();
  @$core.override
  InstallStagedSkillRequest createEmptyInstance() =>
      InstallStagedSkillRequest._();
  @$core.pragma('dart2js:noInline')
  static InstallStagedSkillRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<InstallStagedSkillRequest>(
          InstallStagedSkillRequest.$_createMessage);
  static InstallStagedSkillRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get importId => $_getSZ(0);
  @$pb.TagNumber(1)
  set importId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasImportId() => $_has(0);
  @$pb.TagNumber(1)
  void clearImportId() => $_clearField(1);

  /// Must match StagedSkillImport.bundle_hash from review.
  @$pb.TagNumber(2)
  $core.String get expectedBundleHash => $_getSZ(1);
  @$pb.TagNumber(2)
  set expectedBundleHash($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasExpectedBundleHash() => $_has(1);
  @$pb.TagNumber(2)
  void clearExpectedBundleHash() => $_clearField(2);
}

class InstallStagedSkillResponse extends $pb.GeneratedMessage {
  factory InstallStagedSkillResponse({
    Skill? skill,
    $core.String? rollbackId,
    $core.bool? idempotentNoChange,
  }) {
    final result = InstallStagedSkillResponse._();
    if (skill != null) result.skill = skill;
    if (rollbackId != null) result.rollbackId = rollbackId;
    if (idempotentNoChange != null)
      result.idempotentNoChange = idempotentNoChange;
    return result;
  }

  InstallStagedSkillResponse._();

  factory InstallStagedSkillResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InstallStagedSkillResponse()..mergeFromBuffer(data, registry);
  factory InstallStagedSkillResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      InstallStagedSkillResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'InstallStagedSkillResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: InstallStagedSkillResponse.$_createMessage)
    ..aOM<Skill>(1, _omitFieldNames ? '' : 'skill',
        subBuilder: Skill.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'rollbackId')
    ..aOB(3, _omitFieldNames ? '' : 'idempotentNoChange')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InstallStagedSkillResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  InstallStagedSkillResponse copyWith(
          void Function(InstallStagedSkillResponse) updates) =>
      super.copyWith(
              (message) => updates(message as InstallStagedSkillResponse))
          as InstallStagedSkillResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use InstallStagedSkillResponse() / InstallStagedSkillResponse.new instead')
  static InstallStagedSkillResponse create() => InstallStagedSkillResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      InstallStagedSkillResponse._();
  @$core.override
  InstallStagedSkillResponse createEmptyInstance() =>
      InstallStagedSkillResponse._();
  @$core.pragma('dart2js:noInline')
  static InstallStagedSkillResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<InstallStagedSkillResponse>(
          InstallStagedSkillResponse.$_createMessage);
  static InstallStagedSkillResponse? _defaultInstance;

  @$pb.TagNumber(1)
  Skill get skill => $_getN(0);
  @$pb.TagNumber(1)
  set skill(Skill value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSkill() => $_has(0);
  @$pb.TagNumber(1)
  void clearSkill() => $_clearField(1);
  @$pb.TagNumber(1)
  Skill ensureSkill() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get rollbackId => $_getSZ(1);
  @$pb.TagNumber(2)
  set rollbackId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRollbackId() => $_has(1);
  @$pb.TagNumber(2)
  void clearRollbackId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get idempotentNoChange => $_getBF(2);
  @$pb.TagNumber(3)
  set idempotentNoChange($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasIdempotentNoChange() => $_has(2);
  @$pb.TagNumber(3)
  void clearIdempotentNoChange() => $_clearField(3);
}

class DiscardStagedSkillImportRequest extends $pb.GeneratedMessage {
  factory DiscardStagedSkillImportRequest({
    $core.String? importId,
  }) {
    final result = DiscardStagedSkillImportRequest._();
    if (importId != null) result.importId = importId;
    return result;
  }

  DiscardStagedSkillImportRequest._();

  factory DiscardStagedSkillImportRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscardStagedSkillImportRequest()..mergeFromBuffer(data, registry);
  factory DiscardStagedSkillImportRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscardStagedSkillImportRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DiscardStagedSkillImportRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DiscardStagedSkillImportRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'importId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscardStagedSkillImportRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscardStagedSkillImportRequest copyWith(
          void Function(DiscardStagedSkillImportRequest) updates) =>
      super.copyWith(
              (message) => updates(message as DiscardStagedSkillImportRequest))
          as DiscardStagedSkillImportRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DiscardStagedSkillImportRequest() / DiscardStagedSkillImportRequest.new instead')
  static DiscardStagedSkillImportRequest create() =>
      DiscardStagedSkillImportRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      DiscardStagedSkillImportRequest._();
  @$core.override
  DiscardStagedSkillImportRequest createEmptyInstance() =>
      DiscardStagedSkillImportRequest._();
  @$core.pragma('dart2js:noInline')
  static DiscardStagedSkillImportRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DiscardStagedSkillImportRequest>(
          DiscardStagedSkillImportRequest.$_createMessage);
  static DiscardStagedSkillImportRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get importId => $_getSZ(0);
  @$pb.TagNumber(1)
  set importId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasImportId() => $_has(0);
  @$pb.TagNumber(1)
  void clearImportId() => $_clearField(1);
}

class DiscardStagedSkillImportResponse extends $pb.GeneratedMessage {
  factory DiscardStagedSkillImportResponse() =>
      DiscardStagedSkillImportResponse._();

  DiscardStagedSkillImportResponse._();

  factory DiscardStagedSkillImportResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscardStagedSkillImportResponse()..mergeFromBuffer(data, registry);
  factory DiscardStagedSkillImportResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DiscardStagedSkillImportResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DiscardStagedSkillImportResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DiscardStagedSkillImportResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscardStagedSkillImportResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DiscardStagedSkillImportResponse copyWith(
          void Function(DiscardStagedSkillImportResponse) updates) =>
      super.copyWith(
              (message) => updates(message as DiscardStagedSkillImportResponse))
          as DiscardStagedSkillImportResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DiscardStagedSkillImportResponse() / DiscardStagedSkillImportResponse.new instead')
  static DiscardStagedSkillImportResponse create() =>
      DiscardStagedSkillImportResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      DiscardStagedSkillImportResponse._();
  @$core.override
  DiscardStagedSkillImportResponse createEmptyInstance() =>
      DiscardStagedSkillImportResponse._();
  @$core.pragma('dart2js:noInline')
  static DiscardStagedSkillImportResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DiscardStagedSkillImportResponse>(
          DiscardStagedSkillImportResponse.$_createMessage);
  static DiscardStagedSkillImportResponse? _defaultInstance;
}

class RollbackSkillInstallRequest extends $pb.GeneratedMessage {
  factory RollbackSkillInstallRequest({
    $core.String? rollbackId,
    $core.String? expectedCurrentBundleHash,
  }) {
    final result = RollbackSkillInstallRequest._();
    if (rollbackId != null) result.rollbackId = rollbackId;
    if (expectedCurrentBundleHash != null)
      result.expectedCurrentBundleHash = expectedCurrentBundleHash;
    return result;
  }

  RollbackSkillInstallRequest._();

  factory RollbackSkillInstallRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RollbackSkillInstallRequest()..mergeFromBuffer(data, registry);
  factory RollbackSkillInstallRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RollbackSkillInstallRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RollbackSkillInstallRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RollbackSkillInstallRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'rollbackId')
    ..aOS(2, _omitFieldNames ? '' : 'expectedCurrentBundleHash')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RollbackSkillInstallRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RollbackSkillInstallRequest copyWith(
          void Function(RollbackSkillInstallRequest) updates) =>
      super.copyWith(
              (message) => updates(message as RollbackSkillInstallRequest))
          as RollbackSkillInstallRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RollbackSkillInstallRequest() / RollbackSkillInstallRequest.new instead')
  static RollbackSkillInstallRequest create() =>
      RollbackSkillInstallRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RollbackSkillInstallRequest._();
  @$core.override
  RollbackSkillInstallRequest createEmptyInstance() =>
      RollbackSkillInstallRequest._();
  @$core.pragma('dart2js:noInline')
  static RollbackSkillInstallRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RollbackSkillInstallRequest>(
          RollbackSkillInstallRequest.$_createMessage);
  static RollbackSkillInstallRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get rollbackId => $_getSZ(0);
  @$pb.TagNumber(1)
  set rollbackId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRollbackId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRollbackId() => $_clearField(1);

  /// Must match the current installed bundle hash (compare-and-set).
  @$pb.TagNumber(2)
  $core.String get expectedCurrentBundleHash => $_getSZ(1);
  @$pb.TagNumber(2)
  set expectedCurrentBundleHash($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasExpectedCurrentBundleHash() => $_has(1);
  @$pb.TagNumber(2)
  void clearExpectedCurrentBundleHash() => $_clearField(2);
}

class RollbackSkillInstallResponse extends $pb.GeneratedMessage {
  factory RollbackSkillInstallResponse({
    Skill? skill,
    $core.bool? removed,
  }) {
    final result = RollbackSkillInstallResponse._();
    if (skill != null) result.skill = skill;
    if (removed != null) result.removed = removed;
    return result;
  }

  RollbackSkillInstallResponse._();

  factory RollbackSkillInstallResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RollbackSkillInstallResponse()..mergeFromBuffer(data, registry);
  factory RollbackSkillInstallResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RollbackSkillInstallResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RollbackSkillInstallResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RollbackSkillInstallResponse.$_createMessage)
    ..aOM<Skill>(1, _omitFieldNames ? '' : 'skill',
        subBuilder: Skill.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'removed')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RollbackSkillInstallResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RollbackSkillInstallResponse copyWith(
          void Function(RollbackSkillInstallResponse) updates) =>
      super.copyWith(
              (message) => updates(message as RollbackSkillInstallResponse))
          as RollbackSkillInstallResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RollbackSkillInstallResponse() / RollbackSkillInstallResponse.new instead')
  static RollbackSkillInstallResponse create() =>
      RollbackSkillInstallResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      RollbackSkillInstallResponse._();
  @$core.override
  RollbackSkillInstallResponse createEmptyInstance() =>
      RollbackSkillInstallResponse._();
  @$core.pragma('dart2js:noInline')
  static RollbackSkillInstallResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RollbackSkillInstallResponse>(
          RollbackSkillInstallResponse.$_createMessage);
  static RollbackSkillInstallResponse? _defaultInstance;

  @$pb.TagNumber(1)
  Skill get skill => $_getN(0);
  @$pb.TagNumber(1)
  set skill(Skill value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSkill() => $_has(0);
  @$pb.TagNumber(1)
  void clearSkill() => $_clearField(1);
  @$pb.TagNumber(1)
  Skill ensureSkill() => $_ensure(0);

  /// True when rolling back a brand-new install removed the skill folder.
  @$pb.TagNumber(2)
  $core.bool get removed => $_getBF(1);
  @$pb.TagNumber(2)
  set removed($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRemoved() => $_has(1);
  @$pb.TagNumber(2)
  void clearRemoved() => $_clearField(2);
}

class GetSkillDocumentRequest extends $pb.GeneratedMessage {
  factory GetSkillDocumentRequest({
    $core.String? skillId,
  }) {
    final result = GetSkillDocumentRequest._();
    if (skillId != null) result.skillId = skillId;
    return result;
  }

  GetSkillDocumentRequest._();

  factory GetSkillDocumentRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSkillDocumentRequest()..mergeFromBuffer(data, registry);
  factory GetSkillDocumentRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSkillDocumentRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSkillDocumentRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetSkillDocumentRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'skillId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSkillDocumentRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSkillDocumentRequest copyWith(
          void Function(GetSkillDocumentRequest) updates) =>
      super.copyWith((message) => updates(message as GetSkillDocumentRequest))
          as GetSkillDocumentRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetSkillDocumentRequest() / GetSkillDocumentRequest.new instead')
  static GetSkillDocumentRequest create() => GetSkillDocumentRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetSkillDocumentRequest._();
  @$core.override
  GetSkillDocumentRequest createEmptyInstance() => GetSkillDocumentRequest._();
  @$core.pragma('dart2js:noInline')
  static GetSkillDocumentRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetSkillDocumentRequest>(
          GetSkillDocumentRequest.$_createMessage);
  static GetSkillDocumentRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get skillId => $_getSZ(0);
  @$pb.TagNumber(1)
  set skillId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSkillId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSkillId() => $_clearField(1);
}

/// Raw SKILL.md document for the in-app editor (OPS-003).
class SkillDocument extends $pb.GeneratedMessage {
  factory SkillDocument({
    Skill? skill,
    $core.String? rawContent,
    $core.String? contentHash,
    $core.bool? writable,
  }) {
    final result = SkillDocument._();
    if (skill != null) result.skill = skill;
    if (rawContent != null) result.rawContent = rawContent;
    if (contentHash != null) result.contentHash = contentHash;
    if (writable != null) result.writable = writable;
    return result;
  }

  SkillDocument._();

  factory SkillDocument.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillDocument()..mergeFromBuffer(data, registry);
  factory SkillDocument.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillDocument()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SkillDocument',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SkillDocument.$_createMessage)
    ..aOM<Skill>(1, _omitFieldNames ? '' : 'skill',
        subBuilder: Skill.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'rawContent')
    ..aOS(3, _omitFieldNames ? '' : 'contentHash')
    ..aOB(4, _omitFieldNames ? '' : 'writable')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillDocument clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillDocument copyWith(void Function(SkillDocument) updates) =>
      super.copyWith((message) => updates(message as SkillDocument))
          as SkillDocument;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SkillDocument() / SkillDocument.new instead')
  static SkillDocument create() => SkillDocument._();
  static $pb.GeneratedMessage $_createMessage() => SkillDocument._();
  @$core.override
  SkillDocument createEmptyInstance() => SkillDocument._();
  @$core.pragma('dart2js:noInline')
  static SkillDocument getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SkillDocument>(
          SkillDocument.$_createMessage);
  static SkillDocument? _defaultInstance;

  @$pb.TagNumber(1)
  Skill get skill => $_getN(0);
  @$pb.TagNumber(1)
  set skill(Skill value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasSkill() => $_has(0);
  @$pb.TagNumber(1)
  void clearSkill() => $_clearField(1);
  @$pb.TagNumber(1)
  Skill ensureSkill() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get rawContent => $_getSZ(1);
  @$pb.TagNumber(2)
  set rawContent($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRawContent() => $_has(1);
  @$pb.TagNumber(2)
  void clearRawContent() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get contentHash => $_getSZ(2);
  @$pb.TagNumber(3)
  set contentHash($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasContentHash() => $_has(2);
  @$pb.TagNumber(3)
  void clearContentHash() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get writable => $_getBF(3);
  @$pb.TagNumber(4)
  set writable($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasWritable() => $_has(3);
  @$pb.TagNumber(4)
  void clearWritable() => $_clearField(4);
}

class PreviewSkillEditRequest extends $pb.GeneratedMessage {
  factory PreviewSkillEditRequest({
    $core.String? skillId,
    $core.String? rawContent,
    $core.String? expectedContentHash,
  }) {
    final result = PreviewSkillEditRequest._();
    if (skillId != null) result.skillId = skillId;
    if (rawContent != null) result.rawContent = rawContent;
    if (expectedContentHash != null)
      result.expectedContentHash = expectedContentHash;
    return result;
  }

  PreviewSkillEditRequest._();

  factory PreviewSkillEditRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PreviewSkillEditRequest()..mergeFromBuffer(data, registry);
  factory PreviewSkillEditRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PreviewSkillEditRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PreviewSkillEditRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: PreviewSkillEditRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'skillId')
    ..aOS(2, _omitFieldNames ? '' : 'rawContent')
    ..aOS(3, _omitFieldNames ? '' : 'expectedContentHash')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PreviewSkillEditRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PreviewSkillEditRequest copyWith(
          void Function(PreviewSkillEditRequest) updates) =>
      super.copyWith((message) => updates(message as PreviewSkillEditRequest))
          as PreviewSkillEditRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PreviewSkillEditRequest() / PreviewSkillEditRequest.new instead')
  static PreviewSkillEditRequest create() => PreviewSkillEditRequest._();
  static $pb.GeneratedMessage $_createMessage() => PreviewSkillEditRequest._();
  @$core.override
  PreviewSkillEditRequest createEmptyInstance() => PreviewSkillEditRequest._();
  @$core.pragma('dart2js:noInline')
  static PreviewSkillEditRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PreviewSkillEditRequest>(
          PreviewSkillEditRequest.$_createMessage);
  static PreviewSkillEditRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get skillId => $_getSZ(0);
  @$pb.TagNumber(1)
  set skillId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSkillId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSkillId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get rawContent => $_getSZ(1);
  @$pb.TagNumber(2)
  set rawContent($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRawContent() => $_has(1);
  @$pb.TagNumber(2)
  void clearRawContent() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get expectedContentHash => $_getSZ(2);
  @$pb.TagNumber(3)
  set expectedContentHash($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasExpectedContentHash() => $_has(2);
  @$pb.TagNumber(3)
  void clearExpectedContentHash() => $_clearField(3);
}

class PreviewSkillEditResponse extends $pb.GeneratedMessage {
  factory PreviewSkillEditResponse({
    Skill? preview,
    $core.Iterable<SkillImportFinding>? findings,
    SkillImportDiff? diff,
    $core.bool? stale,
    $core.String? currentContentHash,
    $core.bool? writable,
  }) {
    final result = PreviewSkillEditResponse._();
    if (preview != null) result.preview = preview;
    if (findings != null) result.findings.addAll(findings);
    if (diff != null) result.diff = diff;
    if (stale != null) result.stale = stale;
    if (currentContentHash != null)
      result.currentContentHash = currentContentHash;
    if (writable != null) result.writable = writable;
    return result;
  }

  PreviewSkillEditResponse._();

  factory PreviewSkillEditResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PreviewSkillEditResponse()..mergeFromBuffer(data, registry);
  factory PreviewSkillEditResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PreviewSkillEditResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PreviewSkillEditResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: PreviewSkillEditResponse.$_createMessage)
    ..aOM<Skill>(1, _omitFieldNames ? '' : 'preview',
        subBuilder: Skill.$_createMessage)
    ..pPM<SkillImportFinding>(2, _omitFieldNames ? '' : 'findings',
        subBuilder: SkillImportFinding.$_createMessage)
    ..aOM<SkillImportDiff>(3, _omitFieldNames ? '' : 'diff',
        subBuilder: SkillImportDiff.$_createMessage)
    ..aOB(4, _omitFieldNames ? '' : 'stale')
    ..aOS(5, _omitFieldNames ? '' : 'currentContentHash')
    ..aOB(6, _omitFieldNames ? '' : 'writable')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PreviewSkillEditResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PreviewSkillEditResponse copyWith(
          void Function(PreviewSkillEditResponse) updates) =>
      super.copyWith((message) => updates(message as PreviewSkillEditResponse))
          as PreviewSkillEditResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PreviewSkillEditResponse() / PreviewSkillEditResponse.new instead')
  static PreviewSkillEditResponse create() => PreviewSkillEditResponse._();
  static $pb.GeneratedMessage $_createMessage() => PreviewSkillEditResponse._();
  @$core.override
  PreviewSkillEditResponse createEmptyInstance() =>
      PreviewSkillEditResponse._();
  @$core.pragma('dart2js:noInline')
  static PreviewSkillEditResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PreviewSkillEditResponse>(
          PreviewSkillEditResponse.$_createMessage);
  static PreviewSkillEditResponse? _defaultInstance;

  @$pb.TagNumber(1)
  Skill get preview => $_getN(0);
  @$pb.TagNumber(1)
  set preview(Skill value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasPreview() => $_has(0);
  @$pb.TagNumber(1)
  void clearPreview() => $_clearField(1);
  @$pb.TagNumber(1)
  Skill ensurePreview() => $_ensure(0);

  @$pb.TagNumber(2)
  $pb.PbList<SkillImportFinding> get findings => $_getList(1);

  @$pb.TagNumber(3)
  SkillImportDiff get diff => $_getN(2);
  @$pb.TagNumber(3)
  set diff(SkillImportDiff value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasDiff() => $_has(2);
  @$pb.TagNumber(3)
  void clearDiff() => $_clearField(3);
  @$pb.TagNumber(3)
  SkillImportDiff ensureDiff() => $_ensure(2);

  @$pb.TagNumber(4)
  $core.bool get stale => $_getBF(3);
  @$pb.TagNumber(4)
  set stale($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasStale() => $_has(3);
  @$pb.TagNumber(4)
  void clearStale() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get currentContentHash => $_getSZ(4);
  @$pb.TagNumber(5)
  set currentContentHash($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasCurrentContentHash() => $_has(4);
  @$pb.TagNumber(5)
  void clearCurrentContentHash() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.bool get writable => $_getBF(5);
  @$pb.TagNumber(6)
  set writable($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasWritable() => $_has(5);
  @$pb.TagNumber(6)
  void clearWritable() => $_clearField(6);
}

class SaveSkillDocumentRequest extends $pb.GeneratedMessage {
  factory SaveSkillDocumentRequest({
    $core.String? skillId,
    $core.String? rawContent,
    $core.String? expectedContentHash,
    $core.bool? createNew,
  }) {
    final result = SaveSkillDocumentRequest._();
    if (skillId != null) result.skillId = skillId;
    if (rawContent != null) result.rawContent = rawContent;
    if (expectedContentHash != null)
      result.expectedContentHash = expectedContentHash;
    if (createNew != null) result.createNew = createNew;
    return result;
  }

  SaveSkillDocumentRequest._();

  factory SaveSkillDocumentRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SaveSkillDocumentRequest()..mergeFromBuffer(data, registry);
  factory SaveSkillDocumentRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SaveSkillDocumentRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SaveSkillDocumentRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SaveSkillDocumentRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'skillId')
    ..aOS(2, _omitFieldNames ? '' : 'rawContent')
    ..aOS(3, _omitFieldNames ? '' : 'expectedContentHash')
    ..aOB(4, _omitFieldNames ? '' : 'createNew')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SaveSkillDocumentRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SaveSkillDocumentRequest copyWith(
          void Function(SaveSkillDocumentRequest) updates) =>
      super.copyWith((message) => updates(message as SaveSkillDocumentRequest))
          as SaveSkillDocumentRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SaveSkillDocumentRequest() / SaveSkillDocumentRequest.new instead')
  static SaveSkillDocumentRequest create() => SaveSkillDocumentRequest._();
  static $pb.GeneratedMessage $_createMessage() => SaveSkillDocumentRequest._();
  @$core.override
  SaveSkillDocumentRequest createEmptyInstance() =>
      SaveSkillDocumentRequest._();
  @$core.pragma('dart2js:noInline')
  static SaveSkillDocumentRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SaveSkillDocumentRequest>(
          SaveSkillDocumentRequest.$_createMessage);
  static SaveSkillDocumentRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get skillId => $_getSZ(0);
  @$pb.TagNumber(1)
  set skillId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSkillId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSkillId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get rawContent => $_getSZ(1);
  @$pb.TagNumber(2)
  set rawContent($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRawContent() => $_has(1);
  @$pb.TagNumber(2)
  void clearRawContent() => $_clearField(2);

  /// Compare-and-set against SkillDocument.content_hash. Empty when create_new=true.
  @$pb.TagNumber(3)
  $core.String get expectedContentHash => $_getSZ(2);
  @$pb.TagNumber(3)
  set expectedContentHash($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasExpectedContentHash() => $_has(2);
  @$pb.TagNumber(3)
  void clearExpectedContentHash() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get createNew => $_getBF(3);
  @$pb.TagNumber(4)
  set createNew($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasCreateNew() => $_has(3);
  @$pb.TagNumber(4)
  void clearCreateNew() => $_clearField(4);
}

class SaveSkillDocumentResponse extends $pb.GeneratedMessage {
  factory SaveSkillDocumentResponse({
    SkillDocument? document,
    $core.bool? stale,
    $core.bool? changed,
    $core.String? rollbackId,
  }) {
    final result = SaveSkillDocumentResponse._();
    if (document != null) result.document = document;
    if (stale != null) result.stale = stale;
    if (changed != null) result.changed = changed;
    if (rollbackId != null) result.rollbackId = rollbackId;
    return result;
  }

  SaveSkillDocumentResponse._();

  factory SaveSkillDocumentResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SaveSkillDocumentResponse()..mergeFromBuffer(data, registry);
  factory SaveSkillDocumentResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SaveSkillDocumentResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SaveSkillDocumentResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SaveSkillDocumentResponse.$_createMessage)
    ..aOM<SkillDocument>(1, _omitFieldNames ? '' : 'document',
        subBuilder: SkillDocument.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'stale')
    ..aOB(3, _omitFieldNames ? '' : 'changed')
    ..aOS(4, _omitFieldNames ? '' : 'rollbackId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SaveSkillDocumentResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SaveSkillDocumentResponse copyWith(
          void Function(SaveSkillDocumentResponse) updates) =>
      super.copyWith((message) => updates(message as SaveSkillDocumentResponse))
          as SaveSkillDocumentResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SaveSkillDocumentResponse() / SaveSkillDocumentResponse.new instead')
  static SaveSkillDocumentResponse create() => SaveSkillDocumentResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      SaveSkillDocumentResponse._();
  @$core.override
  SaveSkillDocumentResponse createEmptyInstance() =>
      SaveSkillDocumentResponse._();
  @$core.pragma('dart2js:noInline')
  static SaveSkillDocumentResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SaveSkillDocumentResponse>(
          SaveSkillDocumentResponse.$_createMessage);
  static SaveSkillDocumentResponse? _defaultInstance;

  @$pb.TagNumber(1)
  SkillDocument get document => $_getN(0);
  @$pb.TagNumber(1)
  set document(SkillDocument value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasDocument() => $_has(0);
  @$pb.TagNumber(1)
  void clearDocument() => $_clearField(1);
  @$pb.TagNumber(1)
  SkillDocument ensureDocument() => $_ensure(0);

  /// True when expected_content_hash did not match disk; nothing was written and
  /// document holds the current bytes and hash (F8b).
  @$pb.TagNumber(2)
  $core.bool get stale => $_getBF(1);
  @$pb.TagNumber(2)
  set stale($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasStale() => $_has(1);
  @$pb.TagNumber(2)
  void clearStale() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get changed => $_getBF(2);
  @$pb.TagNumber(3)
  set changed($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasChanged() => $_has(2);
  @$pb.TagNumber(3)
  void clearChanged() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get rollbackId => $_getSZ(3);
  @$pb.TagNumber(4)
  set rollbackId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRollbackId() => $_has(3);
  @$pb.TagNumber(4)
  void clearRollbackId() => $_clearField(4);
}

/// One read-only curated Agent Skill manifest entry (CON-REG-001).
/// Staging routes strictly through SKL-002 quarantine review (disabled, zero
/// granted capabilities).
class CuratedSkillCatalogEntry extends $pb.GeneratedMessage {
  factory CuratedSkillCatalogEntry({
    $core.String? entryId,
    $core.String? namespace,
    $core.String? skillId,
    $core.String? name,
    $core.String? description,
    $core.String? category,
    $core.String? version,
    $core.String? bundleSha256,
    $core.String? sourceUrl,
    $core.String? license,
    $core.String? author,
    $core.String? compatibility,
    $core.Iterable<$core.String>? requires,
    $core.String? trustNote,
    $core.String? sourceOrigin,
    $core.bool? alreadyInstalled,
    $core.String? installedBundleHash,
  }) {
    final result = CuratedSkillCatalogEntry._();
    if (entryId != null) result.entryId = entryId;
    if (namespace != null) result.namespace = namespace;
    if (skillId != null) result.skillId = skillId;
    if (name != null) result.name = name;
    if (description != null) result.description = description;
    if (category != null) result.category = category;
    if (version != null) result.version = version;
    if (bundleSha256 != null) result.bundleSha256 = bundleSha256;
    if (sourceUrl != null) result.sourceUrl = sourceUrl;
    if (license != null) result.license = license;
    if (author != null) result.author = author;
    if (compatibility != null) result.compatibility = compatibility;
    if (requires != null) result.requires.addAll(requires);
    if (trustNote != null) result.trustNote = trustNote;
    if (sourceOrigin != null) result.sourceOrigin = sourceOrigin;
    if (alreadyInstalled != null) result.alreadyInstalled = alreadyInstalled;
    if (installedBundleHash != null)
      result.installedBundleHash = installedBundleHash;
    return result;
  }

  CuratedSkillCatalogEntry._();

  factory CuratedSkillCatalogEntry.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CuratedSkillCatalogEntry()..mergeFromBuffer(data, registry);
  factory CuratedSkillCatalogEntry.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CuratedSkillCatalogEntry()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CuratedSkillCatalogEntry',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CuratedSkillCatalogEntry.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'entryId')
    ..aOS(2, _omitFieldNames ? '' : 'namespace')
    ..aOS(3, _omitFieldNames ? '' : 'skillId')
    ..aOS(4, _omitFieldNames ? '' : 'name')
    ..aOS(5, _omitFieldNames ? '' : 'description')
    ..aOS(6, _omitFieldNames ? '' : 'category')
    ..aOS(7, _omitFieldNames ? '' : 'version')
    ..aOS(8, _omitFieldNames ? '' : 'bundleSha256')
    ..aOS(9, _omitFieldNames ? '' : 'sourceUrl')
    ..aOS(10, _omitFieldNames ? '' : 'license')
    ..aOS(11, _omitFieldNames ? '' : 'author')
    ..aOS(12, _omitFieldNames ? '' : 'compatibility')
    ..pPS(13, _omitFieldNames ? '' : 'requires')
    ..aOS(14, _omitFieldNames ? '' : 'trustNote')
    ..aOS(15, _omitFieldNames ? '' : 'sourceOrigin')
    ..aOB(16, _omitFieldNames ? '' : 'alreadyInstalled')
    ..aOS(17, _omitFieldNames ? '' : 'installedBundleHash')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CuratedSkillCatalogEntry clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CuratedSkillCatalogEntry copyWith(
          void Function(CuratedSkillCatalogEntry) updates) =>
      super.copyWith((message) => updates(message as CuratedSkillCatalogEntry))
          as CuratedSkillCatalogEntry;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CuratedSkillCatalogEntry() / CuratedSkillCatalogEntry.new instead')
  static CuratedSkillCatalogEntry create() => CuratedSkillCatalogEntry._();
  static $pb.GeneratedMessage $_createMessage() => CuratedSkillCatalogEntry._();
  @$core.override
  CuratedSkillCatalogEntry createEmptyInstance() =>
      CuratedSkillCatalogEntry._();
  @$core.pragma('dart2js:noInline')
  static CuratedSkillCatalogEntry getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CuratedSkillCatalogEntry>(
          CuratedSkillCatalogEntry.$_createMessage);
  static CuratedSkillCatalogEntry? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get entryId => $_getSZ(0);
  @$pb.TagNumber(1)
  set entryId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasEntryId() => $_has(0);
  @$pb.TagNumber(1)
  void clearEntryId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get namespace => $_getSZ(1);
  @$pb.TagNumber(2)
  set namespace($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasNamespace() => $_has(1);
  @$pb.TagNumber(2)
  void clearNamespace() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get skillId => $_getSZ(2);
  @$pb.TagNumber(3)
  set skillId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSkillId() => $_has(2);
  @$pb.TagNumber(3)
  void clearSkillId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get name => $_getSZ(3);
  @$pb.TagNumber(4)
  set name($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasName() => $_has(3);
  @$pb.TagNumber(4)
  void clearName() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get description => $_getSZ(4);
  @$pb.TagNumber(5)
  set description($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasDescription() => $_has(4);
  @$pb.TagNumber(5)
  void clearDescription() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get category => $_getSZ(5);
  @$pb.TagNumber(6)
  set category($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasCategory() => $_has(5);
  @$pb.TagNumber(6)
  void clearCategory() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get version => $_getSZ(6);
  @$pb.TagNumber(7)
  set version($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasVersion() => $_has(6);
  @$pb.TagNumber(7)
  void clearVersion() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get bundleSha256 => $_getSZ(7);
  @$pb.TagNumber(8)
  set bundleSha256($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasBundleSha256() => $_has(7);
  @$pb.TagNumber(8)
  void clearBundleSha256() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get sourceUrl => $_getSZ(8);
  @$pb.TagNumber(9)
  set sourceUrl($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasSourceUrl() => $_has(8);
  @$pb.TagNumber(9)
  void clearSourceUrl() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get license => $_getSZ(9);
  @$pb.TagNumber(10)
  set license($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasLicense() => $_has(9);
  @$pb.TagNumber(10)
  void clearLicense() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.String get author => $_getSZ(10);
  @$pb.TagNumber(11)
  set author($core.String value) => $_setString(10, value);
  @$pb.TagNumber(11)
  $core.bool hasAuthor() => $_has(10);
  @$pb.TagNumber(11)
  void clearAuthor() => $_clearField(11);

  @$pb.TagNumber(12)
  $core.String get compatibility => $_getSZ(11);
  @$pb.TagNumber(12)
  set compatibility($core.String value) => $_setString(11, value);
  @$pb.TagNumber(12)
  $core.bool hasCompatibility() => $_has(11);
  @$pb.TagNumber(12)
  void clearCompatibility() => $_clearField(12);

  @$pb.TagNumber(13)
  $pb.PbList<$core.String> get requires => $_getList(12);

  @$pb.TagNumber(14)
  $core.String get trustNote => $_getSZ(13);
  @$pb.TagNumber(14)
  set trustNote($core.String value) => $_setString(13, value);
  @$pb.TagNumber(14)
  $core.bool hasTrustNote() => $_has(13);
  @$pb.TagNumber(14)
  void clearTrustNote() => $_clearField(14);

  @$pb.TagNumber(15)
  $core.String get sourceOrigin => $_getSZ(14);
  @$pb.TagNumber(15)
  set sourceOrigin($core.String value) => $_setString(14, value);
  @$pb.TagNumber(15)
  $core.bool hasSourceOrigin() => $_has(14);
  @$pb.TagNumber(15)
  void clearSourceOrigin() => $_clearField(15);

  @$pb.TagNumber(16)
  $core.bool get alreadyInstalled => $_getBF(15);
  @$pb.TagNumber(16)
  set alreadyInstalled($core.bool value) => $_setBool(15, value);
  @$pb.TagNumber(16)
  $core.bool hasAlreadyInstalled() => $_has(15);
  @$pb.TagNumber(16)
  void clearAlreadyInstalled() => $_clearField(16);

  @$pb.TagNumber(17)
  $core.String get installedBundleHash => $_getSZ(16);
  @$pb.TagNumber(17)
  set installedBundleHash($core.String value) => $_setString(16, value);
  @$pb.TagNumber(17)
  $core.bool hasInstalledBundleHash() => $_has(16);
  @$pb.TagNumber(17)
  void clearInstalledBundleHash() => $_clearField(17);
}

class ListCuratedSkillCatalogRequest extends $pb.GeneratedMessage {
  factory ListCuratedSkillCatalogRequest({
    $core.String? query,
    $core.String? category,
  }) {
    final result = ListCuratedSkillCatalogRequest._();
    if (query != null) result.query = query;
    if (category != null) result.category = category;
    return result;
  }

  ListCuratedSkillCatalogRequest._();

  factory ListCuratedSkillCatalogRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListCuratedSkillCatalogRequest()..mergeFromBuffer(data, registry);
  factory ListCuratedSkillCatalogRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListCuratedSkillCatalogRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListCuratedSkillCatalogRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListCuratedSkillCatalogRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'query')
    ..aOS(2, _omitFieldNames ? '' : 'category')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListCuratedSkillCatalogRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListCuratedSkillCatalogRequest copyWith(
          void Function(ListCuratedSkillCatalogRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListCuratedSkillCatalogRequest))
          as ListCuratedSkillCatalogRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListCuratedSkillCatalogRequest() / ListCuratedSkillCatalogRequest.new instead')
  static ListCuratedSkillCatalogRequest create() =>
      ListCuratedSkillCatalogRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListCuratedSkillCatalogRequest._();
  @$core.override
  ListCuratedSkillCatalogRequest createEmptyInstance() =>
      ListCuratedSkillCatalogRequest._();
  @$core.pragma('dart2js:noInline')
  static ListCuratedSkillCatalogRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListCuratedSkillCatalogRequest>(
          ListCuratedSkillCatalogRequest.$_createMessage);
  static ListCuratedSkillCatalogRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get query => $_getSZ(0);
  @$pb.TagNumber(1)
  set query($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasQuery() => $_has(0);
  @$pb.TagNumber(1)
  void clearQuery() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get category => $_getSZ(1);
  @$pb.TagNumber(2)
  set category($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCategory() => $_has(1);
  @$pb.TagNumber(2)
  void clearCategory() => $_clearField(2);
}

class ListCuratedSkillCatalogResponse extends $pb.GeneratedMessage {
  factory ListCuratedSkillCatalogResponse({
    $core.Iterable<CuratedSkillCatalogEntry>? entries,
    $core.String? catalogVersion,
    $core.String? manifestSha256,
    $core.String? refreshedAt,
    $core.String? refreshPolicy,
    $core.Iterable<$core.String>? warnings,
  }) {
    final result = ListCuratedSkillCatalogResponse._();
    if (entries != null) result.entries.addAll(entries);
    if (catalogVersion != null) result.catalogVersion = catalogVersion;
    if (manifestSha256 != null) result.manifestSha256 = manifestSha256;
    if (refreshedAt != null) result.refreshedAt = refreshedAt;
    if (refreshPolicy != null) result.refreshPolicy = refreshPolicy;
    if (warnings != null) result.warnings.addAll(warnings);
    return result;
  }

  ListCuratedSkillCatalogResponse._();

  factory ListCuratedSkillCatalogResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListCuratedSkillCatalogResponse()..mergeFromBuffer(data, registry);
  factory ListCuratedSkillCatalogResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListCuratedSkillCatalogResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListCuratedSkillCatalogResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListCuratedSkillCatalogResponse.$_createMessage)
    ..pPM<CuratedSkillCatalogEntry>(1, _omitFieldNames ? '' : 'entries',
        subBuilder: CuratedSkillCatalogEntry.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'catalogVersion')
    ..aOS(3, _omitFieldNames ? '' : 'manifestSha256')
    ..aOS(4, _omitFieldNames ? '' : 'refreshedAt')
    ..aOS(5, _omitFieldNames ? '' : 'refreshPolicy')
    ..pPS(6, _omitFieldNames ? '' : 'warnings')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListCuratedSkillCatalogResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListCuratedSkillCatalogResponse copyWith(
          void Function(ListCuratedSkillCatalogResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListCuratedSkillCatalogResponse))
          as ListCuratedSkillCatalogResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListCuratedSkillCatalogResponse() / ListCuratedSkillCatalogResponse.new instead')
  static ListCuratedSkillCatalogResponse create() =>
      ListCuratedSkillCatalogResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListCuratedSkillCatalogResponse._();
  @$core.override
  ListCuratedSkillCatalogResponse createEmptyInstance() =>
      ListCuratedSkillCatalogResponse._();
  @$core.pragma('dart2js:noInline')
  static ListCuratedSkillCatalogResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListCuratedSkillCatalogResponse>(
          ListCuratedSkillCatalogResponse.$_createMessage);
  static ListCuratedSkillCatalogResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<CuratedSkillCatalogEntry> get entries => $_getList(0);

  @$pb.TagNumber(2)
  $core.String get catalogVersion => $_getSZ(1);
  @$pb.TagNumber(2)
  set catalogVersion($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCatalogVersion() => $_has(1);
  @$pb.TagNumber(2)
  void clearCatalogVersion() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get manifestSha256 => $_getSZ(2);
  @$pb.TagNumber(3)
  set manifestSha256($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasManifestSha256() => $_has(2);
  @$pb.TagNumber(3)
  void clearManifestSha256() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get refreshedAt => $_getSZ(3);
  @$pb.TagNumber(4)
  set refreshedAt($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRefreshedAt() => $_has(3);
  @$pb.TagNumber(4)
  void clearRefreshedAt() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get refreshPolicy => $_getSZ(4);
  @$pb.TagNumber(5)
  set refreshPolicy($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasRefreshPolicy() => $_has(4);
  @$pb.TagNumber(5)
  void clearRefreshPolicy() => $_clearField(5);

  @$pb.TagNumber(6)
  $pb.PbList<$core.String> get warnings => $_getList(5);
}

class StageCuratedSkillRequest extends $pb.GeneratedMessage {
  factory StageCuratedSkillRequest({
    $core.String? entryId,
    $core.String? expectedBundleSha256,
  }) {
    final result = StageCuratedSkillRequest._();
    if (entryId != null) result.entryId = entryId;
    if (expectedBundleSha256 != null)
      result.expectedBundleSha256 = expectedBundleSha256;
    return result;
  }

  StageCuratedSkillRequest._();

  factory StageCuratedSkillRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StageCuratedSkillRequest()..mergeFromBuffer(data, registry);
  factory StageCuratedSkillRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      StageCuratedSkillRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'StageCuratedSkillRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: StageCuratedSkillRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'entryId')
    ..aOS(2, _omitFieldNames ? '' : 'expectedBundleSha256')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StageCuratedSkillRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  StageCuratedSkillRequest copyWith(
          void Function(StageCuratedSkillRequest) updates) =>
      super.copyWith((message) => updates(message as StageCuratedSkillRequest))
          as StageCuratedSkillRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use StageCuratedSkillRequest() / StageCuratedSkillRequest.new instead')
  static StageCuratedSkillRequest create() => StageCuratedSkillRequest._();
  static $pb.GeneratedMessage $_createMessage() => StageCuratedSkillRequest._();
  @$core.override
  StageCuratedSkillRequest createEmptyInstance() =>
      StageCuratedSkillRequest._();
  @$core.pragma('dart2js:noInline')
  static StageCuratedSkillRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<StageCuratedSkillRequest>(
          StageCuratedSkillRequest.$_createMessage);
  static StageCuratedSkillRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get entryId => $_getSZ(0);
  @$pb.TagNumber(1)
  set entryId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasEntryId() => $_has(0);
  @$pb.TagNumber(1)
  void clearEntryId() => $_clearField(1);

  /// Must match CuratedSkillCatalogEntry.bundle_sha256 from discovery review.
  @$pb.TagNumber(2)
  $core.String get expectedBundleSha256 => $_getSZ(1);
  @$pb.TagNumber(2)
  set expectedBundleSha256($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasExpectedBundleSha256() => $_has(1);
  @$pb.TagNumber(2)
  void clearExpectedBundleSha256() => $_clearField(2);
}

class SkillRegressionExample extends $pb.GeneratedMessage {
  factory SkillRegressionExample({
    $core.String? input,
    $core.String? expectedBehavior,
    $core.String? observedIssue,
  }) {
    final result = SkillRegressionExample._();
    if (input != null) result.input = input;
    if (expectedBehavior != null) result.expectedBehavior = expectedBehavior;
    if (observedIssue != null) result.observedIssue = observedIssue;
    return result;
  }

  SkillRegressionExample._();

  factory SkillRegressionExample.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillRegressionExample()..mergeFromBuffer(data, registry);
  factory SkillRegressionExample.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillRegressionExample()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SkillRegressionExample',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SkillRegressionExample.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'input')
    ..aOS(2, _omitFieldNames ? '' : 'expectedBehavior')
    ..aOS(3, _omitFieldNames ? '' : 'observedIssue')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillRegressionExample clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillRegressionExample copyWith(
          void Function(SkillRegressionExample) updates) =>
      super.copyWith((message) => updates(message as SkillRegressionExample))
          as SkillRegressionExample;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SkillRegressionExample() / SkillRegressionExample.new instead')
  static SkillRegressionExample create() => SkillRegressionExample._();
  static $pb.GeneratedMessage $_createMessage() => SkillRegressionExample._();
  @$core.override
  SkillRegressionExample createEmptyInstance() => SkillRegressionExample._();
  @$core.pragma('dart2js:noInline')
  static SkillRegressionExample getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SkillRegressionExample>(
          SkillRegressionExample.$_createMessage);
  static SkillRegressionExample? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get input => $_getSZ(0);
  @$pb.TagNumber(1)
  set input($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasInput() => $_has(0);
  @$pb.TagNumber(1)
  void clearInput() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get expectedBehavior => $_getSZ(1);
  @$pb.TagNumber(2)
  set expectedBehavior($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasExpectedBehavior() => $_has(1);
  @$pb.TagNumber(2)
  void clearExpectedBehavior() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get observedIssue => $_getSZ(2);
  @$pb.TagNumber(3)
  set observedIssue($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasObservedIssue() => $_has(2);
  @$pb.TagNumber(3)
  void clearObservedIssue() => $_clearField(3);
}

/// Durable provenance and review record for a self-authored skill candidate
/// (SKL-003) or skill improvement proposal (SKL-004) staged in SKL-002
/// quarantine. Active SKILL.md bytes never change before owner acceptance.
class SkillProposal extends $pb.GeneratedMessage {
  factory SkillProposal({
    $core.String? proposalId,
    SkillProposalKind? kind,
    SkillProposalStatus? status,
    $core.String? skillId,
    $core.String? importId,
    $core.String? bundleHash,
    $core.String? baseRevisionSha256,
    $core.String? baseBundleHash,
    $core.String? sourceSessionId,
    $core.String? sourceSessionTitle,
    $core.String? sourceRunId,
    $core.Iterable<$core.String>? sourceMessageIds,
    $core.String? rationale,
    $core.String? evidenceSummary,
    $core.int? repeatedWorkflowRuns,
    $core.Iterable<SkillRegressionExample>? regressionExamples,
    $core.bool? capabilityChanged,
    $core.Iterable<$core.String>? addedRequires,
    $core.Iterable<$core.String>? removedRequires,
    $core.String? rollbackId,
    $core.String? createdAt,
    $core.String? updatedAt,
    $core.String? resolvedAt,
    StagedSkillImport? staged,
    $core.String? baseSkillMd,
    $core.String? proposedSkillMd,
  }) {
    final result = SkillProposal._();
    if (proposalId != null) result.proposalId = proposalId;
    if (kind != null) result.kind = kind;
    if (status != null) result.status = status;
    if (skillId != null) result.skillId = skillId;
    if (importId != null) result.importId = importId;
    if (bundleHash != null) result.bundleHash = bundleHash;
    if (baseRevisionSha256 != null)
      result.baseRevisionSha256 = baseRevisionSha256;
    if (baseBundleHash != null) result.baseBundleHash = baseBundleHash;
    if (sourceSessionId != null) result.sourceSessionId = sourceSessionId;
    if (sourceSessionTitle != null)
      result.sourceSessionTitle = sourceSessionTitle;
    if (sourceRunId != null) result.sourceRunId = sourceRunId;
    if (sourceMessageIds != null)
      result.sourceMessageIds.addAll(sourceMessageIds);
    if (rationale != null) result.rationale = rationale;
    if (evidenceSummary != null) result.evidenceSummary = evidenceSummary;
    if (repeatedWorkflowRuns != null)
      result.repeatedWorkflowRuns = repeatedWorkflowRuns;
    if (regressionExamples != null)
      result.regressionExamples.addAll(regressionExamples);
    if (capabilityChanged != null) result.capabilityChanged = capabilityChanged;
    if (addedRequires != null) result.addedRequires.addAll(addedRequires);
    if (removedRequires != null) result.removedRequires.addAll(removedRequires);
    if (rollbackId != null) result.rollbackId = rollbackId;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    if (resolvedAt != null) result.resolvedAt = resolvedAt;
    if (staged != null) result.staged = staged;
    if (baseSkillMd != null) result.baseSkillMd = baseSkillMd;
    if (proposedSkillMd != null) result.proposedSkillMd = proposedSkillMd;
    return result;
  }

  SkillProposal._();

  factory SkillProposal.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillProposal()..mergeFromBuffer(data, registry);
  factory SkillProposal.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillProposal()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SkillProposal',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SkillProposal.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'proposalId')
    ..aE<SkillProposalKind>(2, _omitFieldNames ? '' : 'kind',
        enumValues: SkillProposalKind.values)
    ..aE<SkillProposalStatus>(3, _omitFieldNames ? '' : 'status',
        enumValues: SkillProposalStatus.values)
    ..aOS(4, _omitFieldNames ? '' : 'skillId')
    ..aOS(5, _omitFieldNames ? '' : 'importId')
    ..aOS(6, _omitFieldNames ? '' : 'bundleHash')
    ..aOS(7, _omitFieldNames ? '' : 'baseRevisionSha256')
    ..aOS(8, _omitFieldNames ? '' : 'baseBundleHash')
    ..aOS(9, _omitFieldNames ? '' : 'sourceSessionId')
    ..aOS(10, _omitFieldNames ? '' : 'sourceSessionTitle')
    ..aOS(11, _omitFieldNames ? '' : 'sourceRunId')
    ..pPS(12, _omitFieldNames ? '' : 'sourceMessageIds')
    ..aOS(13, _omitFieldNames ? '' : 'rationale')
    ..aOS(14, _omitFieldNames ? '' : 'evidenceSummary')
    ..aI(15, _omitFieldNames ? '' : 'repeatedWorkflowRuns')
    ..pPM<SkillRegressionExample>(
        16, _omitFieldNames ? '' : 'regressionExamples',
        subBuilder: SkillRegressionExample.$_createMessage)
    ..aOB(17, _omitFieldNames ? '' : 'capabilityChanged')
    ..pPS(18, _omitFieldNames ? '' : 'addedRequires')
    ..pPS(19, _omitFieldNames ? '' : 'removedRequires')
    ..aOS(20, _omitFieldNames ? '' : 'rollbackId')
    ..aOS(21, _omitFieldNames ? '' : 'createdAt')
    ..aOS(22, _omitFieldNames ? '' : 'updatedAt')
    ..aOS(23, _omitFieldNames ? '' : 'resolvedAt')
    ..aOM<StagedSkillImport>(24, _omitFieldNames ? '' : 'staged',
        subBuilder: StagedSkillImport.$_createMessage)
    ..aOS(25, _omitFieldNames ? '' : 'baseSkillMd')
    ..aOS(26, _omitFieldNames ? '' : 'proposedSkillMd')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillProposal clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillProposal copyWith(void Function(SkillProposal) updates) =>
      super.copyWith((message) => updates(message as SkillProposal))
          as SkillProposal;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use SkillProposal() / SkillProposal.new instead')
  static SkillProposal create() => SkillProposal._();
  static $pb.GeneratedMessage $_createMessage() => SkillProposal._();
  @$core.override
  SkillProposal createEmptyInstance() => SkillProposal._();
  @$core.pragma('dart2js:noInline')
  static SkillProposal getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<SkillProposal>(
          SkillProposal.$_createMessage);
  static SkillProposal? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get proposalId => $_getSZ(0);
  @$pb.TagNumber(1)
  set proposalId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasProposalId() => $_has(0);
  @$pb.TagNumber(1)
  void clearProposalId() => $_clearField(1);

  @$pb.TagNumber(2)
  SkillProposalKind get kind => $_getN(1);
  @$pb.TagNumber(2)
  set kind(SkillProposalKind value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasKind() => $_has(1);
  @$pb.TagNumber(2)
  void clearKind() => $_clearField(2);

  @$pb.TagNumber(3)
  SkillProposalStatus get status => $_getN(2);
  @$pb.TagNumber(3)
  set status(SkillProposalStatus value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasStatus() => $_has(2);
  @$pb.TagNumber(3)
  void clearStatus() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get skillId => $_getSZ(3);
  @$pb.TagNumber(4)
  set skillId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasSkillId() => $_has(3);
  @$pb.TagNumber(4)
  void clearSkillId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get importId => $_getSZ(4);
  @$pb.TagNumber(5)
  set importId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasImportId() => $_has(4);
  @$pb.TagNumber(5)
  void clearImportId() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get bundleHash => $_getSZ(5);
  @$pb.TagNumber(6)
  set bundleHash($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasBundleHash() => $_has(5);
  @$pb.TagNumber(6)
  void clearBundleHash() => $_clearField(6);

  /// SHA-256 hex digest of the installed SKILL.md preimage for SKL-004.
  @$pb.TagNumber(7)
  $core.String get baseRevisionSha256 => $_getSZ(6);
  @$pb.TagNumber(7)
  set baseRevisionSha256($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasBaseRevisionSha256() => $_has(6);
  @$pb.TagNumber(7)
  void clearBaseRevisionSha256() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get baseBundleHash => $_getSZ(7);
  @$pb.TagNumber(8)
  set baseBundleHash($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasBaseBundleHash() => $_has(7);
  @$pb.TagNumber(8)
  void clearBaseBundleHash() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get sourceSessionId => $_getSZ(8);
  @$pb.TagNumber(9)
  set sourceSessionId($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasSourceSessionId() => $_has(8);
  @$pb.TagNumber(9)
  void clearSourceSessionId() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get sourceSessionTitle => $_getSZ(9);
  @$pb.TagNumber(10)
  set sourceSessionTitle($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasSourceSessionTitle() => $_has(9);
  @$pb.TagNumber(10)
  void clearSourceSessionTitle() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.String get sourceRunId => $_getSZ(10);
  @$pb.TagNumber(11)
  set sourceRunId($core.String value) => $_setString(10, value);
  @$pb.TagNumber(11)
  $core.bool hasSourceRunId() => $_has(10);
  @$pb.TagNumber(11)
  void clearSourceRunId() => $_clearField(11);

  @$pb.TagNumber(12)
  $pb.PbList<$core.String> get sourceMessageIds => $_getList(11);

  @$pb.TagNumber(13)
  $core.String get rationale => $_getSZ(12);
  @$pb.TagNumber(13)
  set rationale($core.String value) => $_setString(12, value);
  @$pb.TagNumber(13)
  $core.bool hasRationale() => $_has(12);
  @$pb.TagNumber(13)
  void clearRationale() => $_clearField(13);

  @$pb.TagNumber(14)
  $core.String get evidenceSummary => $_getSZ(13);
  @$pb.TagNumber(14)
  set evidenceSummary($core.String value) => $_setString(13, value);
  @$pb.TagNumber(14)
  $core.bool hasEvidenceSummary() => $_has(13);
  @$pb.TagNumber(14)
  void clearEvidenceSummary() => $_clearField(14);

  @$pb.TagNumber(15)
  $core.int get repeatedWorkflowRuns => $_getIZ(14);
  @$pb.TagNumber(15)
  set repeatedWorkflowRuns($core.int value) => $_setSignedInt32(14, value);
  @$pb.TagNumber(15)
  $core.bool hasRepeatedWorkflowRuns() => $_has(14);
  @$pb.TagNumber(15)
  void clearRepeatedWorkflowRuns() => $_clearField(15);

  @$pb.TagNumber(16)
  $pb.PbList<SkillRegressionExample> get regressionExamples => $_getList(15);

  @$pb.TagNumber(17)
  $core.bool get capabilityChanged => $_getBF(16);
  @$pb.TagNumber(17)
  set capabilityChanged($core.bool value) => $_setBool(16, value);
  @$pb.TagNumber(17)
  $core.bool hasCapabilityChanged() => $_has(16);
  @$pb.TagNumber(17)
  void clearCapabilityChanged() => $_clearField(17);

  @$pb.TagNumber(18)
  $pb.PbList<$core.String> get addedRequires => $_getList(17);

  @$pb.TagNumber(19)
  $pb.PbList<$core.String> get removedRequires => $_getList(18);

  @$pb.TagNumber(20)
  $core.String get rollbackId => $_getSZ(19);
  @$pb.TagNumber(20)
  set rollbackId($core.String value) => $_setString(19, value);
  @$pb.TagNumber(20)
  $core.bool hasRollbackId() => $_has(19);
  @$pb.TagNumber(20)
  void clearRollbackId() => $_clearField(20);

  @$pb.TagNumber(21)
  $core.String get createdAt => $_getSZ(20);
  @$pb.TagNumber(21)
  set createdAt($core.String value) => $_setString(20, value);
  @$pb.TagNumber(21)
  $core.bool hasCreatedAt() => $_has(20);
  @$pb.TagNumber(21)
  void clearCreatedAt() => $_clearField(21);

  @$pb.TagNumber(22)
  $core.String get updatedAt => $_getSZ(21);
  @$pb.TagNumber(22)
  set updatedAt($core.String value) => $_setString(21, value);
  @$pb.TagNumber(22)
  $core.bool hasUpdatedAt() => $_has(21);
  @$pb.TagNumber(22)
  void clearUpdatedAt() => $_clearField(22);

  @$pb.TagNumber(23)
  $core.String get resolvedAt => $_getSZ(22);
  @$pb.TagNumber(23)
  set resolvedAt($core.String value) => $_setString(22, value);
  @$pb.TagNumber(23)
  $core.bool hasResolvedAt() => $_has(22);
  @$pb.TagNumber(23)
  void clearResolvedAt() => $_clearField(23);

  /// Live quarantine preview, scanner findings, and unified diff while PENDING.
  @$pb.TagNumber(24)
  StagedSkillImport get staged => $_getN(23);
  @$pb.TagNumber(24)
  set staged(StagedSkillImport value) => $_setField(24, value);
  @$pb.TagNumber(24)
  $core.bool hasStaged() => $_has(23);
  @$pb.TagNumber(24)
  void clearStaged() => $_clearField(24);
  @$pb.TagNumber(24)
  StagedSkillImport ensureStaged() => $_ensure(23);

  /// Current installed SKILL.md raw content for side-by-side diff (SKL-004).
  @$pb.TagNumber(25)
  $core.String get baseSkillMd => $_getSZ(24);
  @$pb.TagNumber(25)
  set baseSkillMd($core.String value) => $_setString(24, value);
  @$pb.TagNumber(25)
  $core.bool hasBaseSkillMd() => $_has(24);
  @$pb.TagNumber(25)
  void clearBaseSkillMd() => $_clearField(25);

  /// Proposed SKILL.md raw content from quarantine for side-by-side diff.
  @$pb.TagNumber(26)
  $core.String get proposedSkillMd => $_getSZ(25);
  @$pb.TagNumber(26)
  set proposedSkillMd($core.String value) => $_setString(25, value);
  @$pb.TagNumber(26)
  $core.bool hasProposedSkillMd() => $_has(25);
  @$pb.TagNumber(26)
  void clearProposedSkillMd() => $_clearField(26);
}

class ListSkillProposalsRequest extends $pb.GeneratedMessage {
  factory ListSkillProposalsRequest({
    SkillProposalStatus? status,
    $core.String? skillId,
  }) {
    final result = ListSkillProposalsRequest._();
    if (status != null) result.status = status;
    if (skillId != null) result.skillId = skillId;
    return result;
  }

  ListSkillProposalsRequest._();

  factory ListSkillProposalsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSkillProposalsRequest()..mergeFromBuffer(data, registry);
  factory ListSkillProposalsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSkillProposalsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSkillProposalsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListSkillProposalsRequest.$_createMessage)
    ..aE<SkillProposalStatus>(1, _omitFieldNames ? '' : 'status',
        enumValues: SkillProposalStatus.values)
    ..aOS(2, _omitFieldNames ? '' : 'skillId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSkillProposalsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSkillProposalsRequest copyWith(
          void Function(ListSkillProposalsRequest) updates) =>
      super.copyWith((message) => updates(message as ListSkillProposalsRequest))
          as ListSkillProposalsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListSkillProposalsRequest() / ListSkillProposalsRequest.new instead')
  static ListSkillProposalsRequest create() => ListSkillProposalsRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListSkillProposalsRequest._();
  @$core.override
  ListSkillProposalsRequest createEmptyInstance() =>
      ListSkillProposalsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListSkillProposalsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListSkillProposalsRequest>(
          ListSkillProposalsRequest.$_createMessage);
  static ListSkillProposalsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  SkillProposalStatus get status => $_getN(0);
  @$pb.TagNumber(1)
  set status(SkillProposalStatus value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasStatus() => $_has(0);
  @$pb.TagNumber(1)
  void clearStatus() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get skillId => $_getSZ(1);
  @$pb.TagNumber(2)
  set skillId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSkillId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSkillId() => $_clearField(2);
}

class ListSkillProposalsResponse extends $pb.GeneratedMessage {
  factory ListSkillProposalsResponse({
    $core.Iterable<SkillProposal>? proposals,
  }) {
    final result = ListSkillProposalsResponse._();
    if (proposals != null) result.proposals.addAll(proposals);
    return result;
  }

  ListSkillProposalsResponse._();

  factory ListSkillProposalsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSkillProposalsResponse()..mergeFromBuffer(data, registry);
  factory ListSkillProposalsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSkillProposalsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSkillProposalsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListSkillProposalsResponse.$_createMessage)
    ..pPM<SkillProposal>(1, _omitFieldNames ? '' : 'proposals',
        subBuilder: SkillProposal.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSkillProposalsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSkillProposalsResponse copyWith(
          void Function(ListSkillProposalsResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListSkillProposalsResponse))
          as ListSkillProposalsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListSkillProposalsResponse() / ListSkillProposalsResponse.new instead')
  static ListSkillProposalsResponse create() => ListSkillProposalsResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListSkillProposalsResponse._();
  @$core.override
  ListSkillProposalsResponse createEmptyInstance() =>
      ListSkillProposalsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListSkillProposalsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListSkillProposalsResponse>(
          ListSkillProposalsResponse.$_createMessage);
  static ListSkillProposalsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<SkillProposal> get proposals => $_getList(0);
}

class GetSkillProposalRequest extends $pb.GeneratedMessage {
  factory GetSkillProposalRequest({
    $core.String? proposalId,
  }) {
    final result = GetSkillProposalRequest._();
    if (proposalId != null) result.proposalId = proposalId;
    return result;
  }

  GetSkillProposalRequest._();

  factory GetSkillProposalRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSkillProposalRequest()..mergeFromBuffer(data, registry);
  factory GetSkillProposalRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetSkillProposalRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetSkillProposalRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetSkillProposalRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'proposalId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSkillProposalRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetSkillProposalRequest copyWith(
          void Function(GetSkillProposalRequest) updates) =>
      super.copyWith((message) => updates(message as GetSkillProposalRequest))
          as GetSkillProposalRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetSkillProposalRequest() / GetSkillProposalRequest.new instead')
  static GetSkillProposalRequest create() => GetSkillProposalRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetSkillProposalRequest._();
  @$core.override
  GetSkillProposalRequest createEmptyInstance() => GetSkillProposalRequest._();
  @$core.pragma('dart2js:noInline')
  static GetSkillProposalRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetSkillProposalRequest>(
          GetSkillProposalRequest.$_createMessage);
  static GetSkillProposalRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get proposalId => $_getSZ(0);
  @$pb.TagNumber(1)
  set proposalId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasProposalId() => $_has(0);
  @$pb.TagNumber(1)
  void clearProposalId() => $_clearField(1);
}

class AcceptSkillProposalRequest extends $pb.GeneratedMessage {
  factory AcceptSkillProposalRequest({
    $core.String? proposalId,
    $core.String? expectedBundleHash,
  }) {
    final result = AcceptSkillProposalRequest._();
    if (proposalId != null) result.proposalId = proposalId;
    if (expectedBundleHash != null)
      result.expectedBundleHash = expectedBundleHash;
    return result;
  }

  AcceptSkillProposalRequest._();

  factory AcceptSkillProposalRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AcceptSkillProposalRequest()..mergeFromBuffer(data, registry);
  factory AcceptSkillProposalRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AcceptSkillProposalRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AcceptSkillProposalRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: AcceptSkillProposalRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'proposalId')
    ..aOS(2, _omitFieldNames ? '' : 'expectedBundleHash')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AcceptSkillProposalRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AcceptSkillProposalRequest copyWith(
          void Function(AcceptSkillProposalRequest) updates) =>
      super.copyWith(
              (message) => updates(message as AcceptSkillProposalRequest))
          as AcceptSkillProposalRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AcceptSkillProposalRequest() / AcceptSkillProposalRequest.new instead')
  static AcceptSkillProposalRequest create() => AcceptSkillProposalRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      AcceptSkillProposalRequest._();
  @$core.override
  AcceptSkillProposalRequest createEmptyInstance() =>
      AcceptSkillProposalRequest._();
  @$core.pragma('dart2js:noInline')
  static AcceptSkillProposalRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AcceptSkillProposalRequest>(
          AcceptSkillProposalRequest.$_createMessage);
  static AcceptSkillProposalRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get proposalId => $_getSZ(0);
  @$pb.TagNumber(1)
  set proposalId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasProposalId() => $_has(0);
  @$pb.TagNumber(1)
  void clearProposalId() => $_clearField(1);

  /// Must match SkillProposal.bundle_hash from review.
  @$pb.TagNumber(2)
  $core.String get expectedBundleHash => $_getSZ(1);
  @$pb.TagNumber(2)
  set expectedBundleHash($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasExpectedBundleHash() => $_has(1);
  @$pb.TagNumber(2)
  void clearExpectedBundleHash() => $_clearField(2);
}

class AcceptSkillProposalResponse extends $pb.GeneratedMessage {
  factory AcceptSkillProposalResponse({
    SkillProposal? proposal,
    Skill? skill,
    $core.String? rollbackId,
    $core.bool? requiresCapabilityRegrant,
  }) {
    final result = AcceptSkillProposalResponse._();
    if (proposal != null) result.proposal = proposal;
    if (skill != null) result.skill = skill;
    if (rollbackId != null) result.rollbackId = rollbackId;
    if (requiresCapabilityRegrant != null)
      result.requiresCapabilityRegrant = requiresCapabilityRegrant;
    return result;
  }

  AcceptSkillProposalResponse._();

  factory AcceptSkillProposalResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AcceptSkillProposalResponse()..mergeFromBuffer(data, registry);
  factory AcceptSkillProposalResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      AcceptSkillProposalResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'AcceptSkillProposalResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: AcceptSkillProposalResponse.$_createMessage)
    ..aOM<SkillProposal>(1, _omitFieldNames ? '' : 'proposal',
        subBuilder: SkillProposal.$_createMessage)
    ..aOM<Skill>(2, _omitFieldNames ? '' : 'skill',
        subBuilder: Skill.$_createMessage)
    ..aOS(3, _omitFieldNames ? '' : 'rollbackId')
    ..aOB(4, _omitFieldNames ? '' : 'requiresCapabilityRegrant')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AcceptSkillProposalResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  AcceptSkillProposalResponse copyWith(
          void Function(AcceptSkillProposalResponse) updates) =>
      super.copyWith(
              (message) => updates(message as AcceptSkillProposalResponse))
          as AcceptSkillProposalResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use AcceptSkillProposalResponse() / AcceptSkillProposalResponse.new instead')
  static AcceptSkillProposalResponse create() =>
      AcceptSkillProposalResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      AcceptSkillProposalResponse._();
  @$core.override
  AcceptSkillProposalResponse createEmptyInstance() =>
      AcceptSkillProposalResponse._();
  @$core.pragma('dart2js:noInline')
  static AcceptSkillProposalResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<AcceptSkillProposalResponse>(
          AcceptSkillProposalResponse.$_createMessage);
  static AcceptSkillProposalResponse? _defaultInstance;

  @$pb.TagNumber(1)
  SkillProposal get proposal => $_getN(0);
  @$pb.TagNumber(1)
  set proposal(SkillProposal value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProposal() => $_has(0);
  @$pb.TagNumber(1)
  void clearProposal() => $_clearField(1);
  @$pb.TagNumber(1)
  SkillProposal ensureProposal() => $_ensure(0);

  @$pb.TagNumber(2)
  Skill get skill => $_getN(1);
  @$pb.TagNumber(2)
  set skill(Skill value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasSkill() => $_has(1);
  @$pb.TagNumber(2)
  void clearSkill() => $_clearField(2);
  @$pb.TagNumber(2)
  Skill ensureSkill() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.String get rollbackId => $_getSZ(2);
  @$pb.TagNumber(3)
  set rollbackId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRollbackId() => $_has(2);
  @$pb.TagNumber(3)
  void clearRollbackId() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get requiresCapabilityRegrant => $_getBF(3);
  @$pb.TagNumber(4)
  set requiresCapabilityRegrant($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasRequiresCapabilityRegrant() => $_has(3);
  @$pb.TagNumber(4)
  void clearRequiresCapabilityRegrant() => $_clearField(4);
}

class RejectSkillProposalRequest extends $pb.GeneratedMessage {
  factory RejectSkillProposalRequest({
    $core.String? proposalId,
  }) {
    final result = RejectSkillProposalRequest._();
    if (proposalId != null) result.proposalId = proposalId;
    return result;
  }

  RejectSkillProposalRequest._();

  factory RejectSkillProposalRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RejectSkillProposalRequest()..mergeFromBuffer(data, registry);
  factory RejectSkillProposalRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RejectSkillProposalRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RejectSkillProposalRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RejectSkillProposalRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'proposalId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RejectSkillProposalRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RejectSkillProposalRequest copyWith(
          void Function(RejectSkillProposalRequest) updates) =>
      super.copyWith(
              (message) => updates(message as RejectSkillProposalRequest))
          as RejectSkillProposalRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RejectSkillProposalRequest() / RejectSkillProposalRequest.new instead')
  static RejectSkillProposalRequest create() => RejectSkillProposalRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RejectSkillProposalRequest._();
  @$core.override
  RejectSkillProposalRequest createEmptyInstance() =>
      RejectSkillProposalRequest._();
  @$core.pragma('dart2js:noInline')
  static RejectSkillProposalRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RejectSkillProposalRequest>(
          RejectSkillProposalRequest.$_createMessage);
  static RejectSkillProposalRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get proposalId => $_getSZ(0);
  @$pb.TagNumber(1)
  set proposalId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasProposalId() => $_has(0);
  @$pb.TagNumber(1)
  void clearProposalId() => $_clearField(1);
}

class RejectSkillProposalResponse extends $pb.GeneratedMessage {
  factory RejectSkillProposalResponse({
    SkillProposal? proposal,
  }) {
    final result = RejectSkillProposalResponse._();
    if (proposal != null) result.proposal = proposal;
    return result;
  }

  RejectSkillProposalResponse._();

  factory RejectSkillProposalResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RejectSkillProposalResponse()..mergeFromBuffer(data, registry);
  factory RejectSkillProposalResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RejectSkillProposalResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RejectSkillProposalResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RejectSkillProposalResponse.$_createMessage)
    ..aOM<SkillProposal>(1, _omitFieldNames ? '' : 'proposal',
        subBuilder: SkillProposal.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RejectSkillProposalResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RejectSkillProposalResponse copyWith(
          void Function(RejectSkillProposalResponse) updates) =>
      super.copyWith(
              (message) => updates(message as RejectSkillProposalResponse))
          as RejectSkillProposalResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RejectSkillProposalResponse() / RejectSkillProposalResponse.new instead')
  static RejectSkillProposalResponse create() =>
      RejectSkillProposalResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      RejectSkillProposalResponse._();
  @$core.override
  RejectSkillProposalResponse createEmptyInstance() =>
      RejectSkillProposalResponse._();
  @$core.pragma('dart2js:noInline')
  static RejectSkillProposalResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RejectSkillProposalResponse>(
          RejectSkillProposalResponse.$_createMessage);
  static RejectSkillProposalResponse? _defaultInstance;

  @$pb.TagNumber(1)
  SkillProposal get proposal => $_getN(0);
  @$pb.TagNumber(1)
  set proposal(SkillProposal value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProposal() => $_has(0);
  @$pb.TagNumber(1)
  void clearProposal() => $_clearField(1);
  @$pb.TagNumber(1)
  SkillProposal ensureProposal() => $_ensure(0);
}

class RollbackSkillProposalRequest extends $pb.GeneratedMessage {
  factory RollbackSkillProposalRequest({
    $core.String? proposalId,
    $core.String? expectedCurrentBundleHash,
  }) {
    final result = RollbackSkillProposalRequest._();
    if (proposalId != null) result.proposalId = proposalId;
    if (expectedCurrentBundleHash != null)
      result.expectedCurrentBundleHash = expectedCurrentBundleHash;
    return result;
  }

  RollbackSkillProposalRequest._();

  factory RollbackSkillProposalRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RollbackSkillProposalRequest()..mergeFromBuffer(data, registry);
  factory RollbackSkillProposalRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RollbackSkillProposalRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RollbackSkillProposalRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RollbackSkillProposalRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'proposalId')
    ..aOS(2, _omitFieldNames ? '' : 'expectedCurrentBundleHash')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RollbackSkillProposalRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RollbackSkillProposalRequest copyWith(
          void Function(RollbackSkillProposalRequest) updates) =>
      super.copyWith(
              (message) => updates(message as RollbackSkillProposalRequest))
          as RollbackSkillProposalRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RollbackSkillProposalRequest() / RollbackSkillProposalRequest.new instead')
  static RollbackSkillProposalRequest create() =>
      RollbackSkillProposalRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RollbackSkillProposalRequest._();
  @$core.override
  RollbackSkillProposalRequest createEmptyInstance() =>
      RollbackSkillProposalRequest._();
  @$core.pragma('dart2js:noInline')
  static RollbackSkillProposalRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RollbackSkillProposalRequest>(
          RollbackSkillProposalRequest.$_createMessage);
  static RollbackSkillProposalRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get proposalId => $_getSZ(0);
  @$pb.TagNumber(1)
  set proposalId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasProposalId() => $_has(0);
  @$pb.TagNumber(1)
  void clearProposalId() => $_clearField(1);

  /// Optional compare-and-set hash of the currently installed bundle.
  @$pb.TagNumber(2)
  $core.String get expectedCurrentBundleHash => $_getSZ(1);
  @$pb.TagNumber(2)
  set expectedCurrentBundleHash($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasExpectedCurrentBundleHash() => $_has(1);
  @$pb.TagNumber(2)
  void clearExpectedCurrentBundleHash() => $_clearField(2);
}

class RollbackSkillProposalResponse extends $pb.GeneratedMessage {
  factory RollbackSkillProposalResponse({
    SkillProposal? proposal,
    Skill? skill,
    $core.bool? removed,
  }) {
    final result = RollbackSkillProposalResponse._();
    if (proposal != null) result.proposal = proposal;
    if (skill != null) result.skill = skill;
    if (removed != null) result.removed = removed;
    return result;
  }

  RollbackSkillProposalResponse._();

  factory RollbackSkillProposalResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RollbackSkillProposalResponse()..mergeFromBuffer(data, registry);
  factory RollbackSkillProposalResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RollbackSkillProposalResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RollbackSkillProposalResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RollbackSkillProposalResponse.$_createMessage)
    ..aOM<SkillProposal>(1, _omitFieldNames ? '' : 'proposal',
        subBuilder: SkillProposal.$_createMessage)
    ..aOM<Skill>(2, _omitFieldNames ? '' : 'skill',
        subBuilder: Skill.$_createMessage)
    ..aOB(3, _omitFieldNames ? '' : 'removed')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RollbackSkillProposalResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RollbackSkillProposalResponse copyWith(
          void Function(RollbackSkillProposalResponse) updates) =>
      super.copyWith(
              (message) => updates(message as RollbackSkillProposalResponse))
          as RollbackSkillProposalResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RollbackSkillProposalResponse() / RollbackSkillProposalResponse.new instead')
  static RollbackSkillProposalResponse create() =>
      RollbackSkillProposalResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      RollbackSkillProposalResponse._();
  @$core.override
  RollbackSkillProposalResponse createEmptyInstance() =>
      RollbackSkillProposalResponse._();
  @$core.pragma('dart2js:noInline')
  static RollbackSkillProposalResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RollbackSkillProposalResponse>(
          RollbackSkillProposalResponse.$_createMessage);
  static RollbackSkillProposalResponse? _defaultInstance;

  @$pb.TagNumber(1)
  SkillProposal get proposal => $_getN(0);
  @$pb.TagNumber(1)
  set proposal(SkillProposal value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProposal() => $_has(0);
  @$pb.TagNumber(1)
  void clearProposal() => $_clearField(1);
  @$pb.TagNumber(1)
  SkillProposal ensureProposal() => $_ensure(0);

  @$pb.TagNumber(2)
  Skill get skill => $_getN(1);
  @$pb.TagNumber(2)
  set skill(Skill value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasSkill() => $_has(1);
  @$pb.TagNumber(2)
  void clearSkill() => $_clearField(2);
  @$pb.TagNumber(2)
  Skill ensureSkill() => $_ensure(1);

  @$pb.TagNumber(3)
  $core.bool get removed => $_getBF(2);
  @$pb.TagNumber(3)
  set removed($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasRemoved() => $_has(2);
  @$pb.TagNumber(3)
  void clearRemoved() => $_clearField(3);
}

class SkillToolDescriptor extends $pb.GeneratedMessage {
  factory SkillToolDescriptor({
    $core.String? toolName,
    $2.ToolPolicy? policy,
    $1.Struct? schema,
    $core.bool? enabled,
    $core.String? description,
  }) {
    final result = SkillToolDescriptor._();
    if (toolName != null) result.toolName = toolName;
    if (policy != null) result.policy = policy;
    if (schema != null) result.schema = schema;
    if (enabled != null) result.enabled = enabled;
    if (description != null) result.description = description;
    return result;
  }

  SkillToolDescriptor._();

  factory SkillToolDescriptor.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillToolDescriptor()..mergeFromBuffer(data, registry);
  factory SkillToolDescriptor.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SkillToolDescriptor()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SkillToolDescriptor',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SkillToolDescriptor.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'toolName')
    ..aE<$2.ToolPolicy>(2, _omitFieldNames ? '' : 'policy',
        enumValues: $2.ToolPolicy.values)
    ..aOM<$1.Struct>(3, _omitFieldNames ? '' : 'schema',
        subBuilder: $1.Struct.$_createMessage)
    ..aOB(4, _omitFieldNames ? '' : 'enabled')
    ..aOS(5, _omitFieldNames ? '' : 'description')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillToolDescriptor clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SkillToolDescriptor copyWith(void Function(SkillToolDescriptor) updates) =>
      super.copyWith((message) => updates(message as SkillToolDescriptor))
          as SkillToolDescriptor;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core
      .Deprecated('Use SkillToolDescriptor() / SkillToolDescriptor.new instead')
  static SkillToolDescriptor create() => SkillToolDescriptor._();
  static $pb.GeneratedMessage $_createMessage() => SkillToolDescriptor._();
  @$core.override
  SkillToolDescriptor createEmptyInstance() => SkillToolDescriptor._();
  @$core.pragma('dart2js:noInline')
  static SkillToolDescriptor getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SkillToolDescriptor>(
          SkillToolDescriptor.$_createMessage);
  static SkillToolDescriptor? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get toolName => $_getSZ(0);
  @$pb.TagNumber(1)
  set toolName($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasToolName() => $_has(0);
  @$pb.TagNumber(1)
  void clearToolName() => $_clearField(1);

  @$pb.TagNumber(2)
  $2.ToolPolicy get policy => $_getN(1);
  @$pb.TagNumber(2)
  set policy($2.ToolPolicy value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasPolicy() => $_has(1);
  @$pb.TagNumber(2)
  void clearPolicy() => $_clearField(2);

  @$pb.TagNumber(3)
  $1.Struct get schema => $_getN(2);
  @$pb.TagNumber(3)
  set schema($1.Struct value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasSchema() => $_has(2);
  @$pb.TagNumber(3)
  void clearSchema() => $_clearField(3);
  @$pb.TagNumber(3)
  $1.Struct ensureSchema() => $_ensure(2);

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

class ListSkillToolsRequest extends $pb.GeneratedMessage {
  factory ListSkillToolsRequest() => ListSkillToolsRequest._();

  ListSkillToolsRequest._();

  factory ListSkillToolsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSkillToolsRequest()..mergeFromBuffer(data, registry);
  factory ListSkillToolsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSkillToolsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSkillToolsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListSkillToolsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSkillToolsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSkillToolsRequest copyWith(
          void Function(ListSkillToolsRequest) updates) =>
      super.copyWith((message) => updates(message as ListSkillToolsRequest))
          as ListSkillToolsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListSkillToolsRequest() / ListSkillToolsRequest.new instead')
  static ListSkillToolsRequest create() => ListSkillToolsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListSkillToolsRequest._();
  @$core.override
  ListSkillToolsRequest createEmptyInstance() => ListSkillToolsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListSkillToolsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListSkillToolsRequest>(
          ListSkillToolsRequest.$_createMessage);
  static ListSkillToolsRequest? _defaultInstance;
}

class ListSkillToolsResponse extends $pb.GeneratedMessage {
  factory ListSkillToolsResponse({
    $core.Iterable<SkillToolDescriptor>? tools,
  }) {
    final result = ListSkillToolsResponse._();
    if (tools != null) result.tools.addAll(tools);
    return result;
  }

  ListSkillToolsResponse._();

  factory ListSkillToolsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSkillToolsResponse()..mergeFromBuffer(data, registry);
  factory ListSkillToolsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListSkillToolsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListSkillToolsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListSkillToolsResponse.$_createMessage)
    ..pPM<SkillToolDescriptor>(1, _omitFieldNames ? '' : 'tools',
        subBuilder: SkillToolDescriptor.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSkillToolsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListSkillToolsResponse copyWith(
          void Function(ListSkillToolsResponse) updates) =>
      super.copyWith((message) => updates(message as ListSkillToolsResponse))
          as ListSkillToolsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListSkillToolsResponse() / ListSkillToolsResponse.new instead')
  static ListSkillToolsResponse create() => ListSkillToolsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListSkillToolsResponse._();
  @$core.override
  ListSkillToolsResponse createEmptyInstance() => ListSkillToolsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListSkillToolsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListSkillToolsResponse>(
          ListSkillToolsResponse.$_createMessage);
  static ListSkillToolsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<SkillToolDescriptor> get tools => $_getList(0);
}

class CallSkillToolRequest extends $pb.GeneratedMessage {
  factory CallSkillToolRequest({
    $core.String? runId,
    $core.String? approvalId,
    $core.String? toolName,
    $1.Struct? args,
    $core.String? assignmentAttemptId,
    $core.String? toolCallId,
  }) {
    final result = CallSkillToolRequest._();
    if (runId != null) result.runId = runId;
    if (approvalId != null) result.approvalId = approvalId;
    if (toolName != null) result.toolName = toolName;
    if (args != null) result.args = args;
    if (assignmentAttemptId != null)
      result.assignmentAttemptId = assignmentAttemptId;
    if (toolCallId != null) result.toolCallId = toolCallId;
    return result;
  }

  CallSkillToolRequest._();

  factory CallSkillToolRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallSkillToolRequest()..mergeFromBuffer(data, registry);
  factory CallSkillToolRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallSkillToolRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CallSkillToolRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CallSkillToolRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..aOS(2, _omitFieldNames ? '' : 'approvalId')
    ..aOS(3, _omitFieldNames ? '' : 'toolName')
    ..aOM<$1.Struct>(4, _omitFieldNames ? '' : 'args',
        subBuilder: $1.Struct.$_createMessage)
    ..aOS(5, _omitFieldNames ? '' : 'assignmentAttemptId')
    ..aOS(6, _omitFieldNames ? '' : 'toolCallId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallSkillToolRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallSkillToolRequest copyWith(void Function(CallSkillToolRequest) updates) =>
      super.copyWith((message) => updates(message as CallSkillToolRequest))
          as CallSkillToolRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CallSkillToolRequest() / CallSkillToolRequest.new instead')
  static CallSkillToolRequest create() => CallSkillToolRequest._();
  static $pb.GeneratedMessage $_createMessage() => CallSkillToolRequest._();
  @$core.override
  CallSkillToolRequest createEmptyInstance() => CallSkillToolRequest._();
  @$core.pragma('dart2js:noInline')
  static CallSkillToolRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CallSkillToolRequest>(
          CallSkillToolRequest.$_createMessage);
  static CallSkillToolRequest? _defaultInstance;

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
  $1.Struct get args => $_getN(3);
  @$pb.TagNumber(4)
  set args($1.Struct value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasArgs() => $_has(3);
  @$pb.TagNumber(4)
  void clearArgs() => $_clearField(4);
  @$pb.TagNumber(4)
  $1.Struct ensureArgs() => $_ensure(3);

  @$pb.TagNumber(5)
  $core.String get assignmentAttemptId => $_getSZ(4);
  @$pb.TagNumber(5)
  set assignmentAttemptId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAssignmentAttemptId() => $_has(4);
  @$pb.TagNumber(5)
  void clearAssignmentAttemptId() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get toolCallId => $_getSZ(5);
  @$pb.TagNumber(6)
  set toolCallId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasToolCallId() => $_has(5);
  @$pb.TagNumber(6)
  void clearToolCallId() => $_clearField(6);
}

class CallSkillToolResponse extends $pb.GeneratedMessage {
  factory CallSkillToolResponse({
    $1.Struct? result,
  }) {
    final result$ = CallSkillToolResponse._();
    if (result != null) result$.result = result;
    return result$;
  }

  CallSkillToolResponse._();

  factory CallSkillToolResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallSkillToolResponse()..mergeFromBuffer(data, registry);
  factory CallSkillToolResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallSkillToolResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CallSkillToolResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CallSkillToolResponse.$_createMessage)
    ..aOM<$1.Struct>(1, _omitFieldNames ? '' : 'result',
        subBuilder: $1.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallSkillToolResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallSkillToolResponse copyWith(
          void Function(CallSkillToolResponse) updates) =>
      super.copyWith((message) => updates(message as CallSkillToolResponse))
          as CallSkillToolResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CallSkillToolResponse() / CallSkillToolResponse.new instead')
  static CallSkillToolResponse create() => CallSkillToolResponse._();
  static $pb.GeneratedMessage $_createMessage() => CallSkillToolResponse._();
  @$core.override
  CallSkillToolResponse createEmptyInstance() => CallSkillToolResponse._();
  @$core.pragma('dart2js:noInline')
  static CallSkillToolResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CallSkillToolResponse>(
          CallSkillToolResponse.$_createMessage);
  static CallSkillToolResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $1.Struct get result => $_getN(0);
  @$pb.TagNumber(1)
  set result($1.Struct value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasResult() => $_has(0);
  @$pb.TagNumber(1)
  void clearResult() => $_clearField(1);
  @$pb.TagNumber(1)
  $1.Struct ensureResult() => $_ensure(0);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
