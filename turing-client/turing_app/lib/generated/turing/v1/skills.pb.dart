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

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
