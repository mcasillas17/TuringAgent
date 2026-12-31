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

class SkillImportFindingSeverity extends $pb.ProtobufEnum {
  static const SkillImportFindingSeverity
      SKILL_IMPORT_FINDING_SEVERITY_UNSPECIFIED = SkillImportFindingSeverity._(
          0, _omitEnumNames ? '' : 'SKILL_IMPORT_FINDING_SEVERITY_UNSPECIFIED');
  static const SkillImportFindingSeverity SKILL_IMPORT_FINDING_SEVERITY_INFO =
      SkillImportFindingSeverity._(
          1, _omitEnumNames ? '' : 'SKILL_IMPORT_FINDING_SEVERITY_INFO');
  static const SkillImportFindingSeverity
      SKILL_IMPORT_FINDING_SEVERITY_WARNING = SkillImportFindingSeverity._(
          2, _omitEnumNames ? '' : 'SKILL_IMPORT_FINDING_SEVERITY_WARNING');

  static const $core.List<SkillImportFindingSeverity> values =
      <SkillImportFindingSeverity>[
    SKILL_IMPORT_FINDING_SEVERITY_UNSPECIFIED,
    SKILL_IMPORT_FINDING_SEVERITY_INFO,
    SKILL_IMPORT_FINDING_SEVERITY_WARNING,
  ];

  static final $core.List<SkillImportFindingSeverity?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static SkillImportFindingSeverity? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SkillImportFindingSeverity._(super.value, super.name);
}

class SkillProposalKind extends $pb.ProtobufEnum {
  static const SkillProposalKind SKILL_PROPOSAL_KIND_UNSPECIFIED =
      SkillProposalKind._(
          0, _omitEnumNames ? '' : 'SKILL_PROPOSAL_KIND_UNSPECIFIED');
  static const SkillProposalKind SKILL_PROPOSAL_KIND_CANDIDATE =
      SkillProposalKind._(
          1, _omitEnumNames ? '' : 'SKILL_PROPOSAL_KIND_CANDIDATE');
  static const SkillProposalKind SKILL_PROPOSAL_KIND_IMPROVEMENT =
      SkillProposalKind._(
          2, _omitEnumNames ? '' : 'SKILL_PROPOSAL_KIND_IMPROVEMENT');

  static const $core.List<SkillProposalKind> values = <SkillProposalKind>[
    SKILL_PROPOSAL_KIND_UNSPECIFIED,
    SKILL_PROPOSAL_KIND_CANDIDATE,
    SKILL_PROPOSAL_KIND_IMPROVEMENT,
  ];

  static final $core.List<SkillProposalKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static SkillProposalKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SkillProposalKind._(super.value, super.name);
}

class SkillProposalStatus extends $pb.ProtobufEnum {
  static const SkillProposalStatus SKILL_PROPOSAL_STATUS_UNSPECIFIED =
      SkillProposalStatus._(
          0, _omitEnumNames ? '' : 'SKILL_PROPOSAL_STATUS_UNSPECIFIED');
  static const SkillProposalStatus SKILL_PROPOSAL_STATUS_PENDING =
      SkillProposalStatus._(
          1, _omitEnumNames ? '' : 'SKILL_PROPOSAL_STATUS_PENDING');
  static const SkillProposalStatus SKILL_PROPOSAL_STATUS_INSTALLED =
      SkillProposalStatus._(
          2, _omitEnumNames ? '' : 'SKILL_PROPOSAL_STATUS_INSTALLED');
  static const SkillProposalStatus SKILL_PROPOSAL_STATUS_DISCARDED =
      SkillProposalStatus._(
          3, _omitEnumNames ? '' : 'SKILL_PROPOSAL_STATUS_DISCARDED');
  static const SkillProposalStatus SKILL_PROPOSAL_STATUS_ROLLED_BACK =
      SkillProposalStatus._(
          4, _omitEnumNames ? '' : 'SKILL_PROPOSAL_STATUS_ROLLED_BACK');
  static const SkillProposalStatus SKILL_PROPOSAL_STATUS_WITHDRAWN =
      SkillProposalStatus._(
          5, _omitEnumNames ? '' : 'SKILL_PROPOSAL_STATUS_WITHDRAWN');

  static const $core.List<SkillProposalStatus> values = <SkillProposalStatus>[
    SKILL_PROPOSAL_STATUS_UNSPECIFIED,
    SKILL_PROPOSAL_STATUS_PENDING,
    SKILL_PROPOSAL_STATUS_INSTALLED,
    SKILL_PROPOSAL_STATUS_DISCARDED,
    SKILL_PROPOSAL_STATUS_ROLLED_BACK,
    SKILL_PROPOSAL_STATUS_WITHDRAWN,
  ];

  static final $core.List<SkillProposalStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static SkillProposalStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const SkillProposalStatus._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
