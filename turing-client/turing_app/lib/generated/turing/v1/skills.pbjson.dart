// This is a generated file - do not edit.
//
// Generated from turing/v1/skills.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports
// ignore_for_file: unused_import

import 'dart:convert' as $convert;
import 'dart:core' as $core;
import 'dart:typed_data' as $typed_data;

@$core.Deprecated('Use skillImportFindingSeverityDescriptor instead')
const SkillImportFindingSeverity$json = {
  '1': 'SkillImportFindingSeverity',
  '2': [
    {'1': 'SKILL_IMPORT_FINDING_SEVERITY_UNSPECIFIED', '2': 0},
    {'1': 'SKILL_IMPORT_FINDING_SEVERITY_INFO', '2': 1},
    {'1': 'SKILL_IMPORT_FINDING_SEVERITY_WARNING', '2': 2},
  ],
};

/// Descriptor for `SkillImportFindingSeverity`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List skillImportFindingSeverityDescriptor =
    $convert.base64Decode(
        'ChpTa2lsbEltcG9ydEZpbmRpbmdTZXZlcml0eRItCilTS0lMTF9JTVBPUlRfRklORElOR19TRV'
        'ZFUklUWV9VTlNQRUNJRklFRBAAEiYKIlNLSUxMX0lNUE9SVF9GSU5ESU5HX1NFVkVSSVRZX0lO'
        'Rk8QARIpCiVTS0lMTF9JTVBPUlRfRklORElOR19TRVZFUklUWV9XQVJOSU5HEAI=');

@$core.Deprecated('Use skillProposalKindDescriptor instead')
const SkillProposalKind$json = {
  '1': 'SkillProposalKind',
  '2': [
    {'1': 'SKILL_PROPOSAL_KIND_UNSPECIFIED', '2': 0},
    {'1': 'SKILL_PROPOSAL_KIND_CANDIDATE', '2': 1},
    {'1': 'SKILL_PROPOSAL_KIND_IMPROVEMENT', '2': 2},
  ],
};

/// Descriptor for `SkillProposalKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List skillProposalKindDescriptor = $convert.base64Decode(
    'ChFTa2lsbFByb3Bvc2FsS2luZBIjCh9TS0lMTF9QUk9QT1NBTF9LSU5EX1VOU1BFQ0lGSUVEEA'
    'ASIQodU0tJTExfUFJPUE9TQUxfS0lORF9DQU5ESURBVEUQARIjCh9TS0lMTF9QUk9QT1NBTF9L'
    'SU5EX0lNUFJPVkVNRU5UEAI=');

@$core.Deprecated('Use skillProposalStatusDescriptor instead')
const SkillProposalStatus$json = {
  '1': 'SkillProposalStatus',
  '2': [
    {'1': 'SKILL_PROPOSAL_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'SKILL_PROPOSAL_STATUS_PENDING', '2': 1},
    {'1': 'SKILL_PROPOSAL_STATUS_INSTALLED', '2': 2},
    {'1': 'SKILL_PROPOSAL_STATUS_DISCARDED', '2': 3},
    {'1': 'SKILL_PROPOSAL_STATUS_ROLLED_BACK', '2': 4},
    {'1': 'SKILL_PROPOSAL_STATUS_WITHDRAWN', '2': 5},
  ],
};

/// Descriptor for `SkillProposalStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List skillProposalStatusDescriptor = $convert.base64Decode(
    'ChNTa2lsbFByb3Bvc2FsU3RhdHVzEiUKIVNLSUxMX1BST1BPU0FMX1NUQVRVU19VTlNQRUNJRk'
    'lFRBAAEiEKHVNLSUxMX1BST1BPU0FMX1NUQVRVU19QRU5ESU5HEAESIwofU0tJTExfUFJPUE9T'
    'QUxfU1RBVFVTX0lOU1RBTExFRBACEiMKH1NLSUxMX1BST1BPU0FMX1NUQVRVU19ESVNDQVJERU'
    'QQAxIlCiFTS0lMTF9QUk9QT1NBTF9TVEFUVVNfUk9MTEVEX0JBQ0sQBBIjCh9TS0lMTF9QUk9Q'
    'T1NBTF9TVEFUVVNfV0lUSERSQVdOEAU=');

@$core.Deprecated('Use skillUnsupportedContentDescriptor instead')
const SkillUnsupportedContent$json = {
  '1': 'SkillUnsupportedContent',
  '2': [
    {'1': 'path', '3': 1, '4': 1, '5': 9, '10': 'path'},
    {'1': 'reason', '3': 2, '4': 1, '5': 9, '10': 'reason'},
  ],
};

/// Descriptor for `SkillUnsupportedContent`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List skillUnsupportedContentDescriptor =
    $convert.base64Decode(
        'ChdTa2lsbFVuc3VwcG9ydGVkQ29udGVudBISCgRwYXRoGAEgASgJUgRwYXRoEhYKBnJlYXNvbh'
        'gCIAEoCVIGcmVhc29u');

@$core.Deprecated('Use skillDescriptor instead')
const Skill$json = {
  '1': 'Skill',
  '2': [
    {'1': 'skill_id', '3': 1, '4': 1, '5': 9, '10': 'skillId'},
    {'1': 'name', '3': 2, '4': 1, '5': 9, '10': 'name'},
    {'1': 'description', '3': 3, '4': 1, '5': 9, '10': 'description'},
    {'1': 'body', '3': 4, '4': 1, '5': 9, '10': 'body'},
    {'1': 'category', '3': 5, '4': 1, '5': 9, '10': 'category'},
    {'1': 'version', '3': 6, '4': 1, '5': 9, '10': 'version'},
    {'1': 'author', '3': 7, '4': 1, '5': 9, '10': 'author'},
    {'1': 'license', '3': 8, '4': 1, '5': 9, '10': 'license'},
    {'1': 'requires', '3': 9, '4': 3, '5': 9, '10': 'requires'},
    {
      '1': 'granted_capabilities',
      '3': 10,
      '4': 3,
      '5': 9,
      '10': 'grantedCapabilities'
    },
    {
      '1': 'missing_capabilities',
      '3': 11,
      '4': 3,
      '5': 9,
      '10': 'missingCapabilities'
    },
    {'1': 'enabled', '3': 12, '4': 1, '5': 8, '10': 'enabled'},
    {'1': 'parse_error', '3': 13, '4': 1, '5': 9, '10': 'parseError'},
    {'1': 'folder_path', '3': 14, '4': 1, '5': 9, '10': 'folderPath'},
    {'1': 'compatibility', '3': 15, '4': 1, '5': 9, '10': 'compatibility'},
    {
      '1': 'metadata',
      '3': 16,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.Skill.MetadataEntry',
      '10': 'metadata'
    },
    {'1': 'allowed_tools', '3': 17, '4': 3, '5': 9, '10': 'allowedTools'},
    {
      '1': 'unsupported_content',
      '3': 18,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.SkillUnsupportedContent',
      '10': 'unsupportedContent'
    },
    {'1': 'content_hash', '3': 19, '4': 1, '5': 9, '10': 'contentHash'},
  ],
  '3': [Skill_MetadataEntry$json],
};

@$core.Deprecated('Use skillDescriptor instead')
const Skill_MetadataEntry$json = {
  '1': 'MetadataEntry',
  '2': [
    {'1': 'key', '3': 1, '4': 1, '5': 9, '10': 'key'},
    {'1': 'value', '3': 2, '4': 1, '5': 9, '10': 'value'},
  ],
  '7': {'7': true},
};

/// Descriptor for `Skill`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List skillDescriptor = $convert.base64Decode(
    'CgVTa2lsbBIZCghza2lsbF9pZBgBIAEoCVIHc2tpbGxJZBISCgRuYW1lGAIgASgJUgRuYW1lEi'
    'AKC2Rlc2NyaXB0aW9uGAMgASgJUgtkZXNjcmlwdGlvbhISCgRib2R5GAQgASgJUgRib2R5EhoK'
    'CGNhdGVnb3J5GAUgASgJUghjYXRlZ29yeRIYCgd2ZXJzaW9uGAYgASgJUgd2ZXJzaW9uEhYKBm'
    'F1dGhvchgHIAEoCVIGYXV0aG9yEhgKB2xpY2Vuc2UYCCABKAlSB2xpY2Vuc2USGgoIcmVxdWly'
    'ZXMYCSADKAlSCHJlcXVpcmVzEjEKFGdyYW50ZWRfY2FwYWJpbGl0aWVzGAogAygJUhNncmFudG'
    'VkQ2FwYWJpbGl0aWVzEjEKFG1pc3NpbmdfY2FwYWJpbGl0aWVzGAsgAygJUhNtaXNzaW5nQ2Fw'
    'YWJpbGl0aWVzEhgKB2VuYWJsZWQYDCABKAhSB2VuYWJsZWQSHwoLcGFyc2VfZXJyb3IYDSABKA'
    'lSCnBhcnNlRXJyb3ISHwoLZm9sZGVyX3BhdGgYDiABKAlSCmZvbGRlclBhdGgSJAoNY29tcGF0'
    'aWJpbGl0eRgPIAEoCVINY29tcGF0aWJpbGl0eRI6CghtZXRhZGF0YRgQIAMoCzIeLnR1cmluZy'
    '52MS5Ta2lsbC5NZXRhZGF0YUVudHJ5UghtZXRhZGF0YRIjCg1hbGxvd2VkX3Rvb2xzGBEgAygJ'
    'UgxhbGxvd2VkVG9vbHMSUwoTdW5zdXBwb3J0ZWRfY29udGVudBgSIAMoCzIiLnR1cmluZy52MS'
    '5Ta2lsbFVuc3VwcG9ydGVkQ29udGVudFISdW5zdXBwb3J0ZWRDb250ZW50EiEKDGNvbnRlbnRf'
    'aGFzaBgTIAEoCVILY29udGVudEhhc2gaOwoNTWV0YWRhdGFFbnRyeRIQCgNrZXkYASABKAlSA2'
    'tleRIUCgV2YWx1ZRgCIAEoCVIFdmFsdWU6AjgB');

@$core.Deprecated('Use listSkillsRequestDescriptor instead')
const ListSkillsRequest$json = {
  '1': 'ListSkillsRequest',
};

/// Descriptor for `ListSkillsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSkillsRequestDescriptor =
    $convert.base64Decode('ChFMaXN0U2tpbGxzUmVxdWVzdA==');

@$core.Deprecated('Use listSkillsResponseDescriptor instead')
const ListSkillsResponse$json = {
  '1': 'ListSkillsResponse',
  '2': [
    {
      '1': 'skills',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.Skill',
      '10': 'skills'
    },
    {
      '1': 'skills_root_writable',
      '3': 2,
      '4': 1,
      '5': 8,
      '10': 'skillsRootWritable'
    },
  ],
};

/// Descriptor for `ListSkillsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSkillsResponseDescriptor = $convert.base64Decode(
    'ChJMaXN0U2tpbGxzUmVzcG9uc2USKAoGc2tpbGxzGAEgAygLMhAudHVyaW5nLnYxLlNraWxsUg'
    'Zza2lsbHMSMAoUc2tpbGxzX3Jvb3Rfd3JpdGFibGUYAiABKAhSEnNraWxsc1Jvb3RXcml0YWJs'
    'ZQ==');

@$core.Deprecated('Use getSkillRequestDescriptor instead')
const GetSkillRequest$json = {
  '1': 'GetSkillRequest',
  '2': [
    {'1': 'skill_id', '3': 1, '4': 1, '5': 9, '10': 'skillId'},
  ],
};

/// Descriptor for `GetSkillRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getSkillRequestDescriptor = $convert.base64Decode(
    'Cg9HZXRTa2lsbFJlcXVlc3QSGQoIc2tpbGxfaWQYASABKAlSB3NraWxsSWQ=');

@$core.Deprecated('Use setSkillEnabledRequestDescriptor instead')
const SetSkillEnabledRequest$json = {
  '1': 'SetSkillEnabledRequest',
  '2': [
    {'1': 'skill_id', '3': 1, '4': 1, '5': 9, '10': 'skillId'},
    {'1': 'enabled', '3': 2, '4': 1, '5': 8, '10': 'enabled'},
  ],
};

/// Descriptor for `SetSkillEnabledRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setSkillEnabledRequestDescriptor =
    $convert.base64Decode(
        'ChZTZXRTa2lsbEVuYWJsZWRSZXF1ZXN0EhkKCHNraWxsX2lkGAEgASgJUgdza2lsbElkEhgKB2'
        'VuYWJsZWQYAiABKAhSB2VuYWJsZWQ=');

@$core.Deprecated('Use setSkillCapabilityGrantRequestDescriptor instead')
const SetSkillCapabilityGrantRequest$json = {
  '1': 'SetSkillCapabilityGrantRequest',
  '2': [
    {'1': 'skill_id', '3': 1, '4': 1, '5': 9, '10': 'skillId'},
    {'1': 'capability', '3': 2, '4': 1, '5': 9, '10': 'capability'},
    {'1': 'granted', '3': 3, '4': 1, '5': 8, '10': 'granted'},
  ],
};

/// Descriptor for `SetSkillCapabilityGrantRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setSkillCapabilityGrantRequestDescriptor =
    $convert.base64Decode(
        'Ch5TZXRTa2lsbENhcGFiaWxpdHlHcmFudFJlcXVlc3QSGQoIc2tpbGxfaWQYASABKAlSB3NraW'
        'xsSWQSHgoKY2FwYWJpbGl0eRgCIAEoCVIKY2FwYWJpbGl0eRIYCgdncmFudGVkGAMgASgIUgdn'
        'cmFudGVk');

@$core.Deprecated('Use skillBundleFileDescriptor instead')
const SkillBundleFile$json = {
  '1': 'SkillBundleFile',
  '2': [
    {'1': 'path', '3': 1, '4': 1, '5': 9, '10': 'path'},
    {'1': 'content', '3': 2, '4': 1, '5': 12, '10': 'content'},
    {'1': 'executable', '3': 3, '4': 1, '5': 8, '10': 'executable'},
  ],
};

/// Descriptor for `SkillBundleFile`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List skillBundleFileDescriptor = $convert.base64Decode(
    'Cg9Ta2lsbEJ1bmRsZUZpbGUSEgoEcGF0aBgBIAEoCVIEcGF0aBIYCgdjb250ZW50GAIgASgMUg'
    'djb250ZW50Eh4KCmV4ZWN1dGFibGUYAyABKAhSCmV4ZWN1dGFibGU=');

@$core.Deprecated('Use skillImportFindingDescriptor instead')
const SkillImportFinding$json = {
  '1': 'SkillImportFinding',
  '2': [
    {
      '1': 'severity',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.SkillImportFindingSeverity',
      '10': 'severity'
    },
    {'1': 'code', '3': 2, '4': 1, '5': 9, '10': 'code'},
    {'1': 'path', '3': 3, '4': 1, '5': 9, '10': 'path'},
    {'1': 'message', '3': 4, '4': 1, '5': 9, '10': 'message'},
  ],
};

/// Descriptor for `SkillImportFinding`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List skillImportFindingDescriptor = $convert.base64Decode(
    'ChJTa2lsbEltcG9ydEZpbmRpbmcSQQoIc2V2ZXJpdHkYASABKA4yJS50dXJpbmcudjEuU2tpbG'
    'xJbXBvcnRGaW5kaW5nU2V2ZXJpdHlSCHNldmVyaXR5EhIKBGNvZGUYAiABKAlSBGNvZGUSEgoE'
    'cGF0aBgDIAEoCVIEcGF0aBIYCgdtZXNzYWdlGAQgASgJUgdtZXNzYWdl');

@$core.Deprecated('Use skillFileDiffDescriptor instead')
const SkillFileDiff$json = {
  '1': 'SkillFileDiff',
  '2': [
    {'1': 'path', '3': 1, '4': 1, '5': 9, '10': 'path'},
    {'1': 'diff', '3': 2, '4': 1, '5': 9, '10': 'diff'},
  ],
};

/// Descriptor for `SkillFileDiff`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List skillFileDiffDescriptor = $convert.base64Decode(
    'Cg1Ta2lsbEZpbGVEaWZmEhIKBHBhdGgYASABKAlSBHBhdGgSEgoEZGlmZhgCIAEoCVIEZGlmZg'
    '==');

@$core.Deprecated('Use skillImportDiffDescriptor instead')
const SkillImportDiff$json = {
  '1': 'SkillImportDiff',
  '2': [
    {'1': 'is_new_skill', '3': 1, '4': 1, '5': 8, '10': 'isNewSkill'},
    {
      '1': 'existing_bundle_hash',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'existingBundleHash'
    },
    {
      '1': 'staged_bundle_hash',
      '3': 3,
      '4': 1,
      '5': 9,
      '10': 'stagedBundleHash'
    },
    {'1': 'skill_md_diff', '3': 4, '4': 1, '5': 9, '10': 'skillMdDiff'},
    {'1': 'added_files', '3': 5, '4': 3, '5': 9, '10': 'addedFiles'},
    {'1': 'modified_files', '3': 6, '4': 3, '5': 9, '10': 'modifiedFiles'},
    {'1': 'removed_files', '3': 7, '4': 3, '5': 9, '10': 'removedFiles'},
    {'1': 'added_requires', '3': 8, '4': 3, '5': 9, '10': 'addedRequires'},
    {'1': 'removed_requires', '3': 9, '4': 3, '5': 9, '10': 'removedRequires'},
    {
      '1': 'file_diffs',
      '3': 10,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.SkillFileDiff',
      '10': 'fileDiffs'
    },
  ],
};

/// Descriptor for `SkillImportDiff`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List skillImportDiffDescriptor = $convert.base64Decode(
    'Cg9Ta2lsbEltcG9ydERpZmYSIAoMaXNfbmV3X3NraWxsGAEgASgIUgppc05ld1NraWxsEjAKFG'
    'V4aXN0aW5nX2J1bmRsZV9oYXNoGAIgASgJUhJleGlzdGluZ0J1bmRsZUhhc2gSLAoSc3RhZ2Vk'
    'X2J1bmRsZV9oYXNoGAMgASgJUhBzdGFnZWRCdW5kbGVIYXNoEiIKDXNraWxsX21kX2RpZmYYBC'
    'ABKAlSC3NraWxsTWREaWZmEh8KC2FkZGVkX2ZpbGVzGAUgAygJUgphZGRlZEZpbGVzEiUKDm1v'
    'ZGlmaWVkX2ZpbGVzGAYgAygJUg1tb2RpZmllZEZpbGVzEiMKDXJlbW92ZWRfZmlsZXMYByADKA'
    'lSDHJlbW92ZWRGaWxlcxIlCg5hZGRlZF9yZXF1aXJlcxgIIAMoCVINYWRkZWRSZXF1aXJlcxIp'
    'ChByZW1vdmVkX3JlcXVpcmVzGAkgAygJUg9yZW1vdmVkUmVxdWlyZXMSNwoKZmlsZV9kaWZmcx'
    'gKIAMoCzIYLnR1cmluZy52MS5Ta2lsbEZpbGVEaWZmUglmaWxlRGlmZnM=');

@$core.Deprecated('Use stagedSkillImportDescriptor instead')
const StagedSkillImport$json = {
  '1': 'StagedSkillImport',
  '2': [
    {'1': 'import_id', '3': 1, '4': 1, '5': 9, '10': 'importId'},
    {'1': 'skill_id', '3': 2, '4': 1, '5': 9, '10': 'skillId'},
    {'1': 'bundle_hash', '3': 3, '4': 1, '5': 9, '10': 'bundleHash'},
    {'1': 'source_url', '3': 4, '4': 1, '5': 9, '10': 'sourceUrl'},
    {'1': 'license', '3': 5, '4': 1, '5': 9, '10': 'license'},
    {'1': 'origin', '3': 6, '4': 1, '5': 9, '10': 'origin'},
    {'1': 'staged_at', '3': 7, '4': 1, '5': 9, '10': 'stagedAt'},
    {
      '1': 'idempotent_no_change',
      '3': 8,
      '4': 1,
      '5': 8,
      '10': 'idempotentNoChange'
    },
    {
      '1': 'preview',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.Skill',
      '10': 'preview'
    },
    {
      '1': 'findings',
      '3': 10,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.SkillImportFinding',
      '10': 'findings'
    },
    {
      '1': 'diff',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.SkillImportDiff',
      '10': 'diff'
    },
  ],
};

/// Descriptor for `StagedSkillImport`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List stagedSkillImportDescriptor = $convert.base64Decode(
    'ChFTdGFnZWRTa2lsbEltcG9ydBIbCglpbXBvcnRfaWQYASABKAlSCGltcG9ydElkEhkKCHNraW'
    'xsX2lkGAIgASgJUgdza2lsbElkEh8KC2J1bmRsZV9oYXNoGAMgASgJUgpidW5kbGVIYXNoEh0K'
    'CnNvdXJjZV91cmwYBCABKAlSCXNvdXJjZVVybBIYCgdsaWNlbnNlGAUgASgJUgdsaWNlbnNlEh'
    'YKBm9yaWdpbhgGIAEoCVIGb3JpZ2luEhsKCXN0YWdlZF9hdBgHIAEoCVIIc3RhZ2VkQXQSMAoU'
    'aWRlbXBvdGVudF9ub19jaGFuZ2UYCCABKAhSEmlkZW1wb3RlbnROb0NoYW5nZRIqCgdwcmV2aW'
    'V3GAkgASgLMhAudHVyaW5nLnYxLlNraWxsUgdwcmV2aWV3EjkKCGZpbmRpbmdzGAogAygLMh0u'
    'dHVyaW5nLnYxLlNraWxsSW1wb3J0RmluZGluZ1IIZmluZGluZ3MSLgoEZGlmZhgLIAEoCzIaLn'
    'R1cmluZy52MS5Ta2lsbEltcG9ydERpZmZSBGRpZmY=');

@$core.Deprecated('Use skillRollbackRecordDescriptor instead')
const SkillRollbackRecord$json = {
  '1': 'SkillRollbackRecord',
  '2': [
    {'1': 'rollback_id', '3': 1, '4': 1, '5': 9, '10': 'rollbackId'},
    {'1': 'skill_id', '3': 2, '4': 1, '5': 9, '10': 'skillId'},
    {
      '1': 'previous_bundle_hash',
      '3': 3,
      '4': 1,
      '5': 9,
      '10': 'previousBundleHash'
    },
    {
      '1': 'installed_bundle_hash',
      '3': 4,
      '4': 1,
      '5': 9,
      '10': 'installedBundleHash'
    },
    {'1': 'had_previous', '3': 5, '4': 1, '5': 8, '10': 'hadPrevious'},
    {'1': 'created_at', '3': 6, '4': 1, '5': 9, '10': 'createdAt'},
  ],
};

/// Descriptor for `SkillRollbackRecord`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List skillRollbackRecordDescriptor = $convert.base64Decode(
    'ChNTa2lsbFJvbGxiYWNrUmVjb3JkEh8KC3JvbGxiYWNrX2lkGAEgASgJUgpyb2xsYmFja0lkEh'
    'kKCHNraWxsX2lkGAIgASgJUgdza2lsbElkEjAKFHByZXZpb3VzX2J1bmRsZV9oYXNoGAMgASgJ'
    'UhJwcmV2aW91c0J1bmRsZUhhc2gSMgoVaW5zdGFsbGVkX2J1bmRsZV9oYXNoGAQgASgJUhNpbn'
    'N0YWxsZWRCdW5kbGVIYXNoEiEKDGhhZF9wcmV2aW91cxgFIAEoCFILaGFkUHJldmlvdXMSHQoK'
    'Y3JlYXRlZF9hdBgGIAEoCVIJY3JlYXRlZEF0');

@$core.Deprecated('Use stageSkillImportRequestDescriptor instead')
const StageSkillImportRequest$json = {
  '1': 'StageSkillImportRequest',
  '2': [
    {'1': 'skill_id', '3': 1, '4': 1, '5': 9, '10': 'skillId'},
    {
      '1': 'files',
      '3': 2,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.SkillBundleFile',
      '10': 'files'
    },
    {'1': 'source_url', '3': 3, '4': 1, '5': 9, '10': 'sourceUrl'},
    {
      '1': 'expected_existing_bundle_hash',
      '3': 4,
      '4': 1,
      '5': 9,
      '10': 'expectedExistingBundleHash'
    },
  ],
};

/// Descriptor for `StageSkillImportRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List stageSkillImportRequestDescriptor = $convert.base64Decode(
    'ChdTdGFnZVNraWxsSW1wb3J0UmVxdWVzdBIZCghza2lsbF9pZBgBIAEoCVIHc2tpbGxJZBIwCg'
    'VmaWxlcxgCIAMoCzIaLnR1cmluZy52MS5Ta2lsbEJ1bmRsZUZpbGVSBWZpbGVzEh0KCnNvdXJj'
    'ZV91cmwYAyABKAlSCXNvdXJjZVVybBJBCh1leHBlY3RlZF9leGlzdGluZ19idW5kbGVfaGFzaB'
    'gEIAEoCVIaZXhwZWN0ZWRFeGlzdGluZ0J1bmRsZUhhc2g=');

@$core.Deprecated('Use listStagedSkillImportsRequestDescriptor instead')
const ListStagedSkillImportsRequest$json = {
  '1': 'ListStagedSkillImportsRequest',
};

/// Descriptor for `ListStagedSkillImportsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listStagedSkillImportsRequestDescriptor =
    $convert.base64Decode('Ch1MaXN0U3RhZ2VkU2tpbGxJbXBvcnRzUmVxdWVzdA==');

@$core.Deprecated('Use listStagedSkillImportsResponseDescriptor instead')
const ListStagedSkillImportsResponse$json = {
  '1': 'ListStagedSkillImportsResponse',
  '2': [
    {
      '1': 'imports',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.StagedSkillImport',
      '10': 'imports'
    },
    {
      '1': 'rollbacks',
      '3': 2,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.SkillRollbackRecord',
      '10': 'rollbacks'
    },
  ],
};

/// Descriptor for `ListStagedSkillImportsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listStagedSkillImportsResponseDescriptor =
    $convert.base64Decode(
        'Ch5MaXN0U3RhZ2VkU2tpbGxJbXBvcnRzUmVzcG9uc2USNgoHaW1wb3J0cxgBIAMoCzIcLnR1cm'
        'luZy52MS5TdGFnZWRTa2lsbEltcG9ydFIHaW1wb3J0cxI8Cglyb2xsYmFja3MYAiADKAsyHi50'
        'dXJpbmcudjEuU2tpbGxSb2xsYmFja1JlY29yZFIJcm9sbGJhY2tz');

@$core.Deprecated('Use installStagedSkillRequestDescriptor instead')
const InstallStagedSkillRequest$json = {
  '1': 'InstallStagedSkillRequest',
  '2': [
    {'1': 'import_id', '3': 1, '4': 1, '5': 9, '10': 'importId'},
    {
      '1': 'expected_bundle_hash',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'expectedBundleHash'
    },
  ],
};

/// Descriptor for `InstallStagedSkillRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List installStagedSkillRequestDescriptor =
    $convert.base64Decode(
        'ChlJbnN0YWxsU3RhZ2VkU2tpbGxSZXF1ZXN0EhsKCWltcG9ydF9pZBgBIAEoCVIIaW1wb3J0SW'
        'QSMAoUZXhwZWN0ZWRfYnVuZGxlX2hhc2gYAiABKAlSEmV4cGVjdGVkQnVuZGxlSGFzaA==');

@$core.Deprecated('Use installStagedSkillResponseDescriptor instead')
const InstallStagedSkillResponse$json = {
  '1': 'InstallStagedSkillResponse',
  '2': [
    {
      '1': 'skill',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.Skill',
      '10': 'skill'
    },
    {'1': 'rollback_id', '3': 2, '4': 1, '5': 9, '10': 'rollbackId'},
    {
      '1': 'idempotent_no_change',
      '3': 3,
      '4': 1,
      '5': 8,
      '10': 'idempotentNoChange'
    },
  ],
};

/// Descriptor for `InstallStagedSkillResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List installStagedSkillResponseDescriptor =
    $convert.base64Decode(
        'ChpJbnN0YWxsU3RhZ2VkU2tpbGxSZXNwb25zZRImCgVza2lsbBgBIAEoCzIQLnR1cmluZy52MS'
        '5Ta2lsbFIFc2tpbGwSHwoLcm9sbGJhY2tfaWQYAiABKAlSCnJvbGxiYWNrSWQSMAoUaWRlbXBv'
        'dGVudF9ub19jaGFuZ2UYAyABKAhSEmlkZW1wb3RlbnROb0NoYW5nZQ==');

@$core.Deprecated('Use discardStagedSkillImportRequestDescriptor instead')
const DiscardStagedSkillImportRequest$json = {
  '1': 'DiscardStagedSkillImportRequest',
  '2': [
    {'1': 'import_id', '3': 1, '4': 1, '5': 9, '10': 'importId'},
  ],
};

/// Descriptor for `DiscardStagedSkillImportRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List discardStagedSkillImportRequestDescriptor =
    $convert.base64Decode(
        'Ch9EaXNjYXJkU3RhZ2VkU2tpbGxJbXBvcnRSZXF1ZXN0EhsKCWltcG9ydF9pZBgBIAEoCVIIaW'
        '1wb3J0SWQ=');

@$core.Deprecated('Use discardStagedSkillImportResponseDescriptor instead')
const DiscardStagedSkillImportResponse$json = {
  '1': 'DiscardStagedSkillImportResponse',
};

/// Descriptor for `DiscardStagedSkillImportResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List discardStagedSkillImportResponseDescriptor =
    $convert.base64Decode('CiBEaXNjYXJkU3RhZ2VkU2tpbGxJbXBvcnRSZXNwb25zZQ==');

@$core.Deprecated('Use rollbackSkillInstallRequestDescriptor instead')
const RollbackSkillInstallRequest$json = {
  '1': 'RollbackSkillInstallRequest',
  '2': [
    {'1': 'rollback_id', '3': 1, '4': 1, '5': 9, '10': 'rollbackId'},
    {
      '1': 'expected_current_bundle_hash',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'expectedCurrentBundleHash'
    },
  ],
};

/// Descriptor for `RollbackSkillInstallRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rollbackSkillInstallRequestDescriptor =
    $convert.base64Decode(
        'ChtSb2xsYmFja1NraWxsSW5zdGFsbFJlcXVlc3QSHwoLcm9sbGJhY2tfaWQYASABKAlSCnJvbG'
        'xiYWNrSWQSPwocZXhwZWN0ZWRfY3VycmVudF9idW5kbGVfaGFzaBgCIAEoCVIZZXhwZWN0ZWRD'
        'dXJyZW50QnVuZGxlSGFzaA==');

@$core.Deprecated('Use rollbackSkillInstallResponseDescriptor instead')
const RollbackSkillInstallResponse$json = {
  '1': 'RollbackSkillInstallResponse',
  '2': [
    {
      '1': 'skill',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.Skill',
      '10': 'skill'
    },
    {'1': 'removed', '3': 2, '4': 1, '5': 8, '10': 'removed'},
  ],
};

/// Descriptor for `RollbackSkillInstallResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rollbackSkillInstallResponseDescriptor =
    $convert.base64Decode(
        'ChxSb2xsYmFja1NraWxsSW5zdGFsbFJlc3BvbnNlEiYKBXNraWxsGAEgASgLMhAudHVyaW5nLn'
        'YxLlNraWxsUgVza2lsbBIYCgdyZW1vdmVkGAIgASgIUgdyZW1vdmVk');

@$core.Deprecated('Use getSkillDocumentRequestDescriptor instead')
const GetSkillDocumentRequest$json = {
  '1': 'GetSkillDocumentRequest',
  '2': [
    {'1': 'skill_id', '3': 1, '4': 1, '5': 9, '10': 'skillId'},
  ],
};

/// Descriptor for `GetSkillDocumentRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getSkillDocumentRequestDescriptor =
    $convert.base64Decode(
        'ChdHZXRTa2lsbERvY3VtZW50UmVxdWVzdBIZCghza2lsbF9pZBgBIAEoCVIHc2tpbGxJZA==');

@$core.Deprecated('Use skillDocumentDescriptor instead')
const SkillDocument$json = {
  '1': 'SkillDocument',
  '2': [
    {
      '1': 'skill',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.Skill',
      '10': 'skill'
    },
    {'1': 'raw_content', '3': 2, '4': 1, '5': 9, '10': 'rawContent'},
    {'1': 'content_hash', '3': 3, '4': 1, '5': 9, '10': 'contentHash'},
    {'1': 'writable', '3': 4, '4': 1, '5': 8, '10': 'writable'},
  ],
};

/// Descriptor for `SkillDocument`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List skillDocumentDescriptor = $convert.base64Decode(
    'Cg1Ta2lsbERvY3VtZW50EiYKBXNraWxsGAEgASgLMhAudHVyaW5nLnYxLlNraWxsUgVza2lsbB'
    'IfCgtyYXdfY29udGVudBgCIAEoCVIKcmF3Q29udGVudBIhCgxjb250ZW50X2hhc2gYAyABKAlS'
    'C2NvbnRlbnRIYXNoEhoKCHdyaXRhYmxlGAQgASgIUgh3cml0YWJsZQ==');

@$core.Deprecated('Use previewSkillEditRequestDescriptor instead')
const PreviewSkillEditRequest$json = {
  '1': 'PreviewSkillEditRequest',
  '2': [
    {'1': 'skill_id', '3': 1, '4': 1, '5': 9, '10': 'skillId'},
    {'1': 'raw_content', '3': 2, '4': 1, '5': 9, '10': 'rawContent'},
    {
      '1': 'expected_content_hash',
      '3': 3,
      '4': 1,
      '5': 9,
      '10': 'expectedContentHash'
    },
  ],
};

/// Descriptor for `PreviewSkillEditRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List previewSkillEditRequestDescriptor = $convert.base64Decode(
    'ChdQcmV2aWV3U2tpbGxFZGl0UmVxdWVzdBIZCghza2lsbF9pZBgBIAEoCVIHc2tpbGxJZBIfCg'
    'tyYXdfY29udGVudBgCIAEoCVIKcmF3Q29udGVudBIyChVleHBlY3RlZF9jb250ZW50X2hhc2gY'
    'AyABKAlSE2V4cGVjdGVkQ29udGVudEhhc2g=');

@$core.Deprecated('Use previewSkillEditResponseDescriptor instead')
const PreviewSkillEditResponse$json = {
  '1': 'PreviewSkillEditResponse',
  '2': [
    {
      '1': 'preview',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.Skill',
      '10': 'preview'
    },
    {
      '1': 'findings',
      '3': 2,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.SkillImportFinding',
      '10': 'findings'
    },
    {
      '1': 'diff',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.SkillImportDiff',
      '10': 'diff'
    },
    {'1': 'stale', '3': 4, '4': 1, '5': 8, '10': 'stale'},
    {
      '1': 'current_content_hash',
      '3': 5,
      '4': 1,
      '5': 9,
      '10': 'currentContentHash'
    },
    {'1': 'writable', '3': 6, '4': 1, '5': 8, '10': 'writable'},
  ],
};

/// Descriptor for `PreviewSkillEditResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List previewSkillEditResponseDescriptor = $convert.base64Decode(
    'ChhQcmV2aWV3U2tpbGxFZGl0UmVzcG9uc2USKgoHcHJldmlldxgBIAEoCzIQLnR1cmluZy52MS'
    '5Ta2lsbFIHcHJldmlldxI5CghmaW5kaW5ncxgCIAMoCzIdLnR1cmluZy52MS5Ta2lsbEltcG9y'
    'dEZpbmRpbmdSCGZpbmRpbmdzEi4KBGRpZmYYAyABKAsyGi50dXJpbmcudjEuU2tpbGxJbXBvcn'
    'REaWZmUgRkaWZmEhQKBXN0YWxlGAQgASgIUgVzdGFsZRIwChRjdXJyZW50X2NvbnRlbnRfaGFz'
    'aBgFIAEoCVISY3VycmVudENvbnRlbnRIYXNoEhoKCHdyaXRhYmxlGAYgASgIUgh3cml0YWJsZQ'
    '==');

@$core.Deprecated('Use saveSkillDocumentRequestDescriptor instead')
const SaveSkillDocumentRequest$json = {
  '1': 'SaveSkillDocumentRequest',
  '2': [
    {'1': 'skill_id', '3': 1, '4': 1, '5': 9, '10': 'skillId'},
    {'1': 'raw_content', '3': 2, '4': 1, '5': 9, '10': 'rawContent'},
    {
      '1': 'expected_content_hash',
      '3': 3,
      '4': 1,
      '5': 9,
      '10': 'expectedContentHash'
    },
    {'1': 'create_new', '3': 4, '4': 1, '5': 8, '10': 'createNew'},
  ],
};

/// Descriptor for `SaveSkillDocumentRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List saveSkillDocumentRequestDescriptor = $convert.base64Decode(
    'ChhTYXZlU2tpbGxEb2N1bWVudFJlcXVlc3QSGQoIc2tpbGxfaWQYASABKAlSB3NraWxsSWQSHw'
    'oLcmF3X2NvbnRlbnQYAiABKAlSCnJhd0NvbnRlbnQSMgoVZXhwZWN0ZWRfY29udGVudF9oYXNo'
    'GAMgASgJUhNleHBlY3RlZENvbnRlbnRIYXNoEh0KCmNyZWF0ZV9uZXcYBCABKAhSCWNyZWF0ZU'
    '5ldw==');

@$core.Deprecated('Use saveSkillDocumentResponseDescriptor instead')
const SaveSkillDocumentResponse$json = {
  '1': 'SaveSkillDocumentResponse',
  '2': [
    {
      '1': 'document',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.SkillDocument',
      '10': 'document'
    },
    {'1': 'stale', '3': 2, '4': 1, '5': 8, '10': 'stale'},
    {'1': 'changed', '3': 3, '4': 1, '5': 8, '10': 'changed'},
    {'1': 'rollback_id', '3': 4, '4': 1, '5': 9, '10': 'rollbackId'},
  ],
};

/// Descriptor for `SaveSkillDocumentResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List saveSkillDocumentResponseDescriptor = $convert.base64Decode(
    'ChlTYXZlU2tpbGxEb2N1bWVudFJlc3BvbnNlEjQKCGRvY3VtZW50GAEgASgLMhgudHVyaW5nLn'
    'YxLlNraWxsRG9jdW1lbnRSCGRvY3VtZW50EhQKBXN0YWxlGAIgASgIUgVzdGFsZRIYCgdjaGFu'
    'Z2VkGAMgASgIUgdjaGFuZ2VkEh8KC3JvbGxiYWNrX2lkGAQgASgJUgpyb2xsYmFja0lk');

@$core.Deprecated('Use curatedSkillCatalogEntryDescriptor instead')
const CuratedSkillCatalogEntry$json = {
  '1': 'CuratedSkillCatalogEntry',
  '2': [
    {'1': 'entry_id', '3': 1, '4': 1, '5': 9, '10': 'entryId'},
    {'1': 'namespace', '3': 2, '4': 1, '5': 9, '10': 'namespace'},
    {'1': 'skill_id', '3': 3, '4': 1, '5': 9, '10': 'skillId'},
    {'1': 'name', '3': 4, '4': 1, '5': 9, '10': 'name'},
    {'1': 'description', '3': 5, '4': 1, '5': 9, '10': 'description'},
    {'1': 'category', '3': 6, '4': 1, '5': 9, '10': 'category'},
    {'1': 'version', '3': 7, '4': 1, '5': 9, '10': 'version'},
    {'1': 'bundle_sha256', '3': 8, '4': 1, '5': 9, '10': 'bundleSha256'},
    {'1': 'source_url', '3': 9, '4': 1, '5': 9, '10': 'sourceUrl'},
    {'1': 'license', '3': 10, '4': 1, '5': 9, '10': 'license'},
    {'1': 'author', '3': 11, '4': 1, '5': 9, '10': 'author'},
    {'1': 'compatibility', '3': 12, '4': 1, '5': 9, '10': 'compatibility'},
    {'1': 'requires', '3': 13, '4': 3, '5': 9, '10': 'requires'},
    {'1': 'trust_note', '3': 14, '4': 1, '5': 9, '10': 'trustNote'},
    {'1': 'source_origin', '3': 15, '4': 1, '5': 9, '10': 'sourceOrigin'},
    {
      '1': 'already_installed',
      '3': 16,
      '4': 1,
      '5': 8,
      '10': 'alreadyInstalled'
    },
    {
      '1': 'installed_bundle_hash',
      '3': 17,
      '4': 1,
      '5': 9,
      '10': 'installedBundleHash'
    },
  ],
};

/// Descriptor for `CuratedSkillCatalogEntry`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List curatedSkillCatalogEntryDescriptor = $convert.base64Decode(
    'ChhDdXJhdGVkU2tpbGxDYXRhbG9nRW50cnkSGQoIZW50cnlfaWQYASABKAlSB2VudHJ5SWQSHA'
    'oJbmFtZXNwYWNlGAIgASgJUgluYW1lc3BhY2USGQoIc2tpbGxfaWQYAyABKAlSB3NraWxsSWQS'
    'EgoEbmFtZRgEIAEoCVIEbmFtZRIgCgtkZXNjcmlwdGlvbhgFIAEoCVILZGVzY3JpcHRpb24SGg'
    'oIY2F0ZWdvcnkYBiABKAlSCGNhdGVnb3J5EhgKB3ZlcnNpb24YByABKAlSB3ZlcnNpb24SIwoN'
    'YnVuZGxlX3NoYTI1NhgIIAEoCVIMYnVuZGxlU2hhMjU2Eh0KCnNvdXJjZV91cmwYCSABKAlSCX'
    'NvdXJjZVVybBIYCgdsaWNlbnNlGAogASgJUgdsaWNlbnNlEhYKBmF1dGhvchgLIAEoCVIGYXV0'
    'aG9yEiQKDWNvbXBhdGliaWxpdHkYDCABKAlSDWNvbXBhdGliaWxpdHkSGgoIcmVxdWlyZXMYDS'
    'ADKAlSCHJlcXVpcmVzEh0KCnRydXN0X25vdGUYDiABKAlSCXRydXN0Tm90ZRIjCg1zb3VyY2Vf'
    'b3JpZ2luGA8gASgJUgxzb3VyY2VPcmlnaW4SKwoRYWxyZWFkeV9pbnN0YWxsZWQYECABKAhSEG'
    'FscmVhZHlJbnN0YWxsZWQSMgoVaW5zdGFsbGVkX2J1bmRsZV9oYXNoGBEgASgJUhNpbnN0YWxs'
    'ZWRCdW5kbGVIYXNo');

@$core.Deprecated('Use listCuratedSkillCatalogRequestDescriptor instead')
const ListCuratedSkillCatalogRequest$json = {
  '1': 'ListCuratedSkillCatalogRequest',
  '2': [
    {'1': 'query', '3': 1, '4': 1, '5': 9, '10': 'query'},
    {'1': 'category', '3': 2, '4': 1, '5': 9, '10': 'category'},
  ],
};

/// Descriptor for `ListCuratedSkillCatalogRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listCuratedSkillCatalogRequestDescriptor =
    $convert.base64Decode(
        'Ch5MaXN0Q3VyYXRlZFNraWxsQ2F0YWxvZ1JlcXVlc3QSFAoFcXVlcnkYASABKAlSBXF1ZXJ5Eh'
        'oKCGNhdGVnb3J5GAIgASgJUghjYXRlZ29yeQ==');

@$core.Deprecated('Use listCuratedSkillCatalogResponseDescriptor instead')
const ListCuratedSkillCatalogResponse$json = {
  '1': 'ListCuratedSkillCatalogResponse',
  '2': [
    {
      '1': 'entries',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.CuratedSkillCatalogEntry',
      '10': 'entries'
    },
    {'1': 'catalog_version', '3': 2, '4': 1, '5': 9, '10': 'catalogVersion'},
    {'1': 'manifest_sha256', '3': 3, '4': 1, '5': 9, '10': 'manifestSha256'},
    {'1': 'refreshed_at', '3': 4, '4': 1, '5': 9, '10': 'refreshedAt'},
    {'1': 'refresh_policy', '3': 5, '4': 1, '5': 9, '10': 'refreshPolicy'},
    {'1': 'warnings', '3': 6, '4': 3, '5': 9, '10': 'warnings'},
  ],
};

/// Descriptor for `ListCuratedSkillCatalogResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listCuratedSkillCatalogResponseDescriptor = $convert.base64Decode(
    'Ch9MaXN0Q3VyYXRlZFNraWxsQ2F0YWxvZ1Jlc3BvbnNlEj0KB2VudHJpZXMYASADKAsyIy50dX'
    'JpbmcudjEuQ3VyYXRlZFNraWxsQ2F0YWxvZ0VudHJ5UgdlbnRyaWVzEicKD2NhdGFsb2dfdmVy'
    'c2lvbhgCIAEoCVIOY2F0YWxvZ1ZlcnNpb24SJwoPbWFuaWZlc3Rfc2hhMjU2GAMgASgJUg5tYW'
    '5pZmVzdFNoYTI1NhIhCgxyZWZyZXNoZWRfYXQYBCABKAlSC3JlZnJlc2hlZEF0EiUKDnJlZnJl'
    'c2hfcG9saWN5GAUgASgJUg1yZWZyZXNoUG9saWN5EhoKCHdhcm5pbmdzGAYgAygJUgh3YXJuaW'
    '5ncw==');

@$core.Deprecated('Use stageCuratedSkillRequestDescriptor instead')
const StageCuratedSkillRequest$json = {
  '1': 'StageCuratedSkillRequest',
  '2': [
    {'1': 'entry_id', '3': 1, '4': 1, '5': 9, '10': 'entryId'},
    {
      '1': 'expected_bundle_sha256',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'expectedBundleSha256'
    },
  ],
};

/// Descriptor for `StageCuratedSkillRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List stageCuratedSkillRequestDescriptor =
    $convert.base64Decode(
        'ChhTdGFnZUN1cmF0ZWRTa2lsbFJlcXVlc3QSGQoIZW50cnlfaWQYASABKAlSB2VudHJ5SWQSNA'
        'oWZXhwZWN0ZWRfYnVuZGxlX3NoYTI1NhgCIAEoCVIUZXhwZWN0ZWRCdW5kbGVTaGEyNTY=');

@$core.Deprecated('Use skillRegressionExampleDescriptor instead')
const SkillRegressionExample$json = {
  '1': 'SkillRegressionExample',
  '2': [
    {'1': 'input', '3': 1, '4': 1, '5': 9, '10': 'input'},
    {
      '1': 'expected_behavior',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'expectedBehavior'
    },
    {'1': 'observed_issue', '3': 3, '4': 1, '5': 9, '10': 'observedIssue'},
  ],
};

/// Descriptor for `SkillRegressionExample`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List skillRegressionExampleDescriptor = $convert.base64Decode(
    'ChZTa2lsbFJlZ3Jlc3Npb25FeGFtcGxlEhQKBWlucHV0GAEgASgJUgVpbnB1dBIrChFleHBlY3'
    'RlZF9iZWhhdmlvchgCIAEoCVIQZXhwZWN0ZWRCZWhhdmlvchIlCg5vYnNlcnZlZF9pc3N1ZRgD'
    'IAEoCVINb2JzZXJ2ZWRJc3N1ZQ==');

@$core.Deprecated('Use skillProposalDescriptor instead')
const SkillProposal$json = {
  '1': 'SkillProposal',
  '2': [
    {'1': 'proposal_id', '3': 1, '4': 1, '5': 9, '10': 'proposalId'},
    {
      '1': 'kind',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.SkillProposalKind',
      '10': 'kind'
    },
    {
      '1': 'status',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.SkillProposalStatus',
      '10': 'status'
    },
    {'1': 'skill_id', '3': 4, '4': 1, '5': 9, '10': 'skillId'},
    {'1': 'import_id', '3': 5, '4': 1, '5': 9, '10': 'importId'},
    {'1': 'bundle_hash', '3': 6, '4': 1, '5': 9, '10': 'bundleHash'},
    {
      '1': 'base_revision_sha256',
      '3': 7,
      '4': 1,
      '5': 9,
      '10': 'baseRevisionSha256'
    },
    {'1': 'base_bundle_hash', '3': 8, '4': 1, '5': 9, '10': 'baseBundleHash'},
    {'1': 'source_session_id', '3': 9, '4': 1, '5': 9, '10': 'sourceSessionId'},
    {
      '1': 'source_session_title',
      '3': 10,
      '4': 1,
      '5': 9,
      '10': 'sourceSessionTitle'
    },
    {'1': 'source_run_id', '3': 11, '4': 1, '5': 9, '10': 'sourceRunId'},
    {
      '1': 'source_message_ids',
      '3': 12,
      '4': 3,
      '5': 9,
      '10': 'sourceMessageIds'
    },
    {'1': 'rationale', '3': 13, '4': 1, '5': 9, '10': 'rationale'},
    {'1': 'evidence_summary', '3': 14, '4': 1, '5': 9, '10': 'evidenceSummary'},
    {
      '1': 'repeated_workflow_runs',
      '3': 15,
      '4': 1,
      '5': 5,
      '10': 'repeatedWorkflowRuns'
    },
    {
      '1': 'regression_examples',
      '3': 16,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.SkillRegressionExample',
      '10': 'regressionExamples'
    },
    {
      '1': 'capability_changed',
      '3': 17,
      '4': 1,
      '5': 8,
      '10': 'capabilityChanged'
    },
    {'1': 'added_requires', '3': 18, '4': 3, '5': 9, '10': 'addedRequires'},
    {'1': 'removed_requires', '3': 19, '4': 3, '5': 9, '10': 'removedRequires'},
    {'1': 'rollback_id', '3': 20, '4': 1, '5': 9, '10': 'rollbackId'},
    {'1': 'created_at', '3': 21, '4': 1, '5': 9, '10': 'createdAt'},
    {'1': 'updated_at', '3': 22, '4': 1, '5': 9, '10': 'updatedAt'},
    {'1': 'resolved_at', '3': 23, '4': 1, '5': 9, '10': 'resolvedAt'},
    {
      '1': 'staged',
      '3': 24,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.StagedSkillImport',
      '10': 'staged'
    },
    {'1': 'base_skill_md', '3': 25, '4': 1, '5': 9, '10': 'baseSkillMd'},
    {
      '1': 'proposed_skill_md',
      '3': 26,
      '4': 1,
      '5': 9,
      '10': 'proposedSkillMd'
    },
  ],
};

/// Descriptor for `SkillProposal`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List skillProposalDescriptor = $convert.base64Decode(
    'Cg1Ta2lsbFByb3Bvc2FsEh8KC3Byb3Bvc2FsX2lkGAEgASgJUgpwcm9wb3NhbElkEjAKBGtpbm'
    'QYAiABKA4yHC50dXJpbmcudjEuU2tpbGxQcm9wb3NhbEtpbmRSBGtpbmQSNgoGc3RhdHVzGAMg'
    'ASgOMh4udHVyaW5nLnYxLlNraWxsUHJvcG9zYWxTdGF0dXNSBnN0YXR1cxIZCghza2lsbF9pZB'
    'gEIAEoCVIHc2tpbGxJZBIbCglpbXBvcnRfaWQYBSABKAlSCGltcG9ydElkEh8KC2J1bmRsZV9o'
    'YXNoGAYgASgJUgpidW5kbGVIYXNoEjAKFGJhc2VfcmV2aXNpb25fc2hhMjU2GAcgASgJUhJiYX'
    'NlUmV2aXNpb25TaGEyNTYSKAoQYmFzZV9idW5kbGVfaGFzaBgIIAEoCVIOYmFzZUJ1bmRsZUhh'
    'c2gSKgoRc291cmNlX3Nlc3Npb25faWQYCSABKAlSD3NvdXJjZVNlc3Npb25JZBIwChRzb3VyY2'
    'Vfc2Vzc2lvbl90aXRsZRgKIAEoCVISc291cmNlU2Vzc2lvblRpdGxlEiIKDXNvdXJjZV9ydW5f'
    'aWQYCyABKAlSC3NvdXJjZVJ1bklkEiwKEnNvdXJjZV9tZXNzYWdlX2lkcxgMIAMoCVIQc291cm'
    'NlTWVzc2FnZUlkcxIcCglyYXRpb25hbGUYDSABKAlSCXJhdGlvbmFsZRIpChBldmlkZW5jZV9z'
    'dW1tYXJ5GA4gASgJUg9ldmlkZW5jZVN1bW1hcnkSNAoWcmVwZWF0ZWRfd29ya2Zsb3dfcnVucx'
    'gPIAEoBVIUcmVwZWF0ZWRXb3JrZmxvd1J1bnMSUgoTcmVncmVzc2lvbl9leGFtcGxlcxgQIAMo'
    'CzIhLnR1cmluZy52MS5Ta2lsbFJlZ3Jlc3Npb25FeGFtcGxlUhJyZWdyZXNzaW9uRXhhbXBsZX'
    'MSLQoSY2FwYWJpbGl0eV9jaGFuZ2VkGBEgASgIUhFjYXBhYmlsaXR5Q2hhbmdlZBIlCg5hZGRl'
    'ZF9yZXF1aXJlcxgSIAMoCVINYWRkZWRSZXF1aXJlcxIpChByZW1vdmVkX3JlcXVpcmVzGBMgAy'
    'gJUg9yZW1vdmVkUmVxdWlyZXMSHwoLcm9sbGJhY2tfaWQYFCABKAlSCnJvbGxiYWNrSWQSHQoK'
    'Y3JlYXRlZF9hdBgVIAEoCVIJY3JlYXRlZEF0Eh0KCnVwZGF0ZWRfYXQYFiABKAlSCXVwZGF0ZW'
    'RBdBIfCgtyZXNvbHZlZF9hdBgXIAEoCVIKcmVzb2x2ZWRBdBI0CgZzdGFnZWQYGCABKAsyHC50'
    'dXJpbmcudjEuU3RhZ2VkU2tpbGxJbXBvcnRSBnN0YWdlZBIiCg1iYXNlX3NraWxsX21kGBkgAS'
    'gJUgtiYXNlU2tpbGxNZBIqChFwcm9wb3NlZF9za2lsbF9tZBgaIAEoCVIPcHJvcG9zZWRTa2ls'
    'bE1k');

@$core.Deprecated('Use listSkillProposalsRequestDescriptor instead')
const ListSkillProposalsRequest$json = {
  '1': 'ListSkillProposalsRequest',
  '2': [
    {
      '1': 'status',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.SkillProposalStatus',
      '10': 'status'
    },
    {'1': 'skill_id', '3': 2, '4': 1, '5': 9, '10': 'skillId'},
  ],
};

/// Descriptor for `ListSkillProposalsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSkillProposalsRequestDescriptor = $convert.base64Decode(
    'ChlMaXN0U2tpbGxQcm9wb3NhbHNSZXF1ZXN0EjYKBnN0YXR1cxgBIAEoDjIeLnR1cmluZy52MS'
    '5Ta2lsbFByb3Bvc2FsU3RhdHVzUgZzdGF0dXMSGQoIc2tpbGxfaWQYAiABKAlSB3NraWxsSWQ=');

@$core.Deprecated('Use listSkillProposalsResponseDescriptor instead')
const ListSkillProposalsResponse$json = {
  '1': 'ListSkillProposalsResponse',
  '2': [
    {
      '1': 'proposals',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.SkillProposal',
      '10': 'proposals'
    },
  ],
};

/// Descriptor for `ListSkillProposalsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSkillProposalsResponseDescriptor =
    $convert.base64Decode(
        'ChpMaXN0U2tpbGxQcm9wb3NhbHNSZXNwb25zZRI2Cglwcm9wb3NhbHMYASADKAsyGC50dXJpbm'
        'cudjEuU2tpbGxQcm9wb3NhbFIJcHJvcG9zYWxz');

@$core.Deprecated('Use getSkillProposalRequestDescriptor instead')
const GetSkillProposalRequest$json = {
  '1': 'GetSkillProposalRequest',
  '2': [
    {'1': 'proposal_id', '3': 1, '4': 1, '5': 9, '10': 'proposalId'},
  ],
};

/// Descriptor for `GetSkillProposalRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getSkillProposalRequestDescriptor =
    $convert.base64Decode(
        'ChdHZXRTa2lsbFByb3Bvc2FsUmVxdWVzdBIfCgtwcm9wb3NhbF9pZBgBIAEoCVIKcHJvcG9zYW'
        'xJZA==');

@$core.Deprecated('Use acceptSkillProposalRequestDescriptor instead')
const AcceptSkillProposalRequest$json = {
  '1': 'AcceptSkillProposalRequest',
  '2': [
    {'1': 'proposal_id', '3': 1, '4': 1, '5': 9, '10': 'proposalId'},
    {
      '1': 'expected_bundle_hash',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'expectedBundleHash'
    },
  ],
};

/// Descriptor for `AcceptSkillProposalRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List acceptSkillProposalRequestDescriptor =
    $convert.base64Decode(
        'ChpBY2NlcHRTa2lsbFByb3Bvc2FsUmVxdWVzdBIfCgtwcm9wb3NhbF9pZBgBIAEoCVIKcHJvcG'
        '9zYWxJZBIwChRleHBlY3RlZF9idW5kbGVfaGFzaBgCIAEoCVISZXhwZWN0ZWRCdW5kbGVIYXNo');

@$core.Deprecated('Use acceptSkillProposalResponseDescriptor instead')
const AcceptSkillProposalResponse$json = {
  '1': 'AcceptSkillProposalResponse',
  '2': [
    {
      '1': 'proposal',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.SkillProposal',
      '10': 'proposal'
    },
    {
      '1': 'skill',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.Skill',
      '10': 'skill'
    },
    {'1': 'rollback_id', '3': 3, '4': 1, '5': 9, '10': 'rollbackId'},
    {
      '1': 'requires_capability_regrant',
      '3': 4,
      '4': 1,
      '5': 8,
      '10': 'requiresCapabilityRegrant'
    },
  ],
};

/// Descriptor for `AcceptSkillProposalResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List acceptSkillProposalResponseDescriptor = $convert.base64Decode(
    'ChtBY2NlcHRTa2lsbFByb3Bvc2FsUmVzcG9uc2USNAoIcHJvcG9zYWwYASABKAsyGC50dXJpbm'
    'cudjEuU2tpbGxQcm9wb3NhbFIIcHJvcG9zYWwSJgoFc2tpbGwYAiABKAsyEC50dXJpbmcudjEu'
    'U2tpbGxSBXNraWxsEh8KC3JvbGxiYWNrX2lkGAMgASgJUgpyb2xsYmFja0lkEj4KG3JlcXVpcm'
    'VzX2NhcGFiaWxpdHlfcmVncmFudBgEIAEoCFIZcmVxdWlyZXNDYXBhYmlsaXR5UmVncmFudA==');

@$core.Deprecated('Use rejectSkillProposalRequestDescriptor instead')
const RejectSkillProposalRequest$json = {
  '1': 'RejectSkillProposalRequest',
  '2': [
    {'1': 'proposal_id', '3': 1, '4': 1, '5': 9, '10': 'proposalId'},
  ],
};

/// Descriptor for `RejectSkillProposalRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rejectSkillProposalRequestDescriptor =
    $convert.base64Decode(
        'ChpSZWplY3RTa2lsbFByb3Bvc2FsUmVxdWVzdBIfCgtwcm9wb3NhbF9pZBgBIAEoCVIKcHJvcG'
        '9zYWxJZA==');

@$core.Deprecated('Use rejectSkillProposalResponseDescriptor instead')
const RejectSkillProposalResponse$json = {
  '1': 'RejectSkillProposalResponse',
  '2': [
    {
      '1': 'proposal',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.SkillProposal',
      '10': 'proposal'
    },
  ],
};

/// Descriptor for `RejectSkillProposalResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rejectSkillProposalResponseDescriptor =
    $convert.base64Decode(
        'ChtSZWplY3RTa2lsbFByb3Bvc2FsUmVzcG9uc2USNAoIcHJvcG9zYWwYASABKAsyGC50dXJpbm'
        'cudjEuU2tpbGxQcm9wb3NhbFIIcHJvcG9zYWw=');

@$core.Deprecated('Use rollbackSkillProposalRequestDescriptor instead')
const RollbackSkillProposalRequest$json = {
  '1': 'RollbackSkillProposalRequest',
  '2': [
    {'1': 'proposal_id', '3': 1, '4': 1, '5': 9, '10': 'proposalId'},
    {
      '1': 'expected_current_bundle_hash',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'expectedCurrentBundleHash'
    },
  ],
};

/// Descriptor for `RollbackSkillProposalRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rollbackSkillProposalRequestDescriptor =
    $convert.base64Decode(
        'ChxSb2xsYmFja1NraWxsUHJvcG9zYWxSZXF1ZXN0Eh8KC3Byb3Bvc2FsX2lkGAEgASgJUgpwcm'
        '9wb3NhbElkEj8KHGV4cGVjdGVkX2N1cnJlbnRfYnVuZGxlX2hhc2gYAiABKAlSGWV4cGVjdGVk'
        'Q3VycmVudEJ1bmRsZUhhc2g=');

@$core.Deprecated('Use rollbackSkillProposalResponseDescriptor instead')
const RollbackSkillProposalResponse$json = {
  '1': 'RollbackSkillProposalResponse',
  '2': [
    {
      '1': 'proposal',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.SkillProposal',
      '10': 'proposal'
    },
    {
      '1': 'skill',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.Skill',
      '10': 'skill'
    },
    {'1': 'removed', '3': 3, '4': 1, '5': 8, '10': 'removed'},
  ],
};

/// Descriptor for `RollbackSkillProposalResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rollbackSkillProposalResponseDescriptor =
    $convert.base64Decode(
        'Ch1Sb2xsYmFja1NraWxsUHJvcG9zYWxSZXNwb25zZRI0Cghwcm9wb3NhbBgBIAEoCzIYLnR1cm'
        'luZy52MS5Ta2lsbFByb3Bvc2FsUghwcm9wb3NhbBImCgVza2lsbBgCIAEoCzIQLnR1cmluZy52'
        'MS5Ta2lsbFIFc2tpbGwSGAoHcmVtb3ZlZBgDIAEoCFIHcmVtb3ZlZA==');

@$core.Deprecated('Use skillToolDescriptorDescriptor instead')
const SkillToolDescriptor$json = {
  '1': 'SkillToolDescriptor',
  '2': [
    {'1': 'tool_name', '3': 1, '4': 1, '5': 9, '10': 'toolName'},
    {
      '1': 'policy',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ToolPolicy',
      '10': 'policy'
    },
    {
      '1': 'schema',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Struct',
      '10': 'schema'
    },
    {'1': 'enabled', '3': 4, '4': 1, '5': 8, '10': 'enabled'},
    {'1': 'description', '3': 5, '4': 1, '5': 9, '10': 'description'},
  ],
};

/// Descriptor for `SkillToolDescriptor`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List skillToolDescriptorDescriptor = $convert.base64Decode(
    'ChNTa2lsbFRvb2xEZXNjcmlwdG9yEhsKCXRvb2xfbmFtZRgBIAEoCVIIdG9vbE5hbWUSLQoGcG'
    '9saWN5GAIgASgOMhUudHVyaW5nLnYxLlRvb2xQb2xpY3lSBnBvbGljeRIvCgZzY2hlbWEYAyAB'
    'KAsyFy5nb29nbGUucHJvdG9idWYuU3RydWN0UgZzY2hlbWESGAoHZW5hYmxlZBgEIAEoCFIHZW'
    '5hYmxlZBIgCgtkZXNjcmlwdGlvbhgFIAEoCVILZGVzY3JpcHRpb24=');

@$core.Deprecated('Use listSkillToolsRequestDescriptor instead')
const ListSkillToolsRequest$json = {
  '1': 'ListSkillToolsRequest',
};

/// Descriptor for `ListSkillToolsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSkillToolsRequestDescriptor =
    $convert.base64Decode('ChVMaXN0U2tpbGxUb29sc1JlcXVlc3Q=');

@$core.Deprecated('Use listSkillToolsResponseDescriptor instead')
const ListSkillToolsResponse$json = {
  '1': 'ListSkillToolsResponse',
  '2': [
    {
      '1': 'tools',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.SkillToolDescriptor',
      '10': 'tools'
    },
  ],
};

/// Descriptor for `ListSkillToolsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listSkillToolsResponseDescriptor =
    $convert.base64Decode(
        'ChZMaXN0U2tpbGxUb29sc1Jlc3BvbnNlEjQKBXRvb2xzGAEgAygLMh4udHVyaW5nLnYxLlNraW'
        'xsVG9vbERlc2NyaXB0b3JSBXRvb2xz');

@$core.Deprecated('Use callSkillToolRequestDescriptor instead')
const CallSkillToolRequest$json = {
  '1': 'CallSkillToolRequest',
  '2': [
    {'1': 'run_id', '3': 1, '4': 1, '5': 9, '10': 'runId'},
    {'1': 'approval_id', '3': 2, '4': 1, '5': 9, '10': 'approvalId'},
    {'1': 'tool_name', '3': 3, '4': 1, '5': 9, '10': 'toolName'},
    {
      '1': 'args',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Struct',
      '10': 'args'
    },
    {
      '1': 'assignment_attempt_id',
      '3': 5,
      '4': 1,
      '5': 9,
      '10': 'assignmentAttemptId'
    },
    {'1': 'tool_call_id', '3': 6, '4': 1, '5': 9, '10': 'toolCallId'},
  ],
};

/// Descriptor for `CallSkillToolRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List callSkillToolRequestDescriptor = $convert.base64Decode(
    'ChRDYWxsU2tpbGxUb29sUmVxdWVzdBIVCgZydW5faWQYASABKAlSBXJ1bklkEh8KC2FwcHJvdm'
    'FsX2lkGAIgASgJUgphcHByb3ZhbElkEhsKCXRvb2xfbmFtZRgDIAEoCVIIdG9vbE5hbWUSKwoE'
    'YXJncxgEIAEoCzIXLmdvb2dsZS5wcm90b2J1Zi5TdHJ1Y3RSBGFyZ3MSMgoVYXNzaWdubWVudF'
    '9hdHRlbXB0X2lkGAUgASgJUhNhc3NpZ25tZW50QXR0ZW1wdElkEiAKDHRvb2xfY2FsbF9pZBgG'
    'IAEoCVIKdG9vbENhbGxJZA==');

@$core.Deprecated('Use callSkillToolResponseDescriptor instead')
const CallSkillToolResponse$json = {
  '1': 'CallSkillToolResponse',
  '2': [
    {
      '1': 'result',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Struct',
      '10': 'result'
    },
  ],
};

/// Descriptor for `CallSkillToolResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List callSkillToolResponseDescriptor = $convert.base64Decode(
    'ChVDYWxsU2tpbGxUb29sUmVzcG9uc2USLwoGcmVzdWx0GAEgASgLMhcuZ29vZ2xlLnByb3RvYn'
    'VmLlN0cnVjdFIGcmVzdWx0');
