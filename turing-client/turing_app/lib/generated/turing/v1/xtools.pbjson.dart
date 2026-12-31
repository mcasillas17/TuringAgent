// This is a generated file - do not edit.
//
// Generated from turing/v1/xtools.proto.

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

@$core.Deprecated('Use xToolRuntimeDescriptor instead')
const XToolRuntime$json = {
  '1': 'XToolRuntime',
  '2': [
    {'1': 'XTOOL_RUNTIME_UNSPECIFIED', '2': 0},
    {'1': 'XTOOL_RUNTIME_POSIX_SH', '2': 1},
    {'1': 'XTOOL_RUNTIME_PYTHON3', '2': 2},
  ],
};

/// Descriptor for `XToolRuntime`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List xToolRuntimeDescriptor = $convert.base64Decode(
    'CgxYVG9vbFJ1bnRpbWUSHQoZWFRPT0xfUlVOVElNRV9VTlNQRUNJRklFRBAAEhoKFlhUT09MX1'
    'JVTlRJTUVfUE9TSVhfU0gQARIZChVYVE9PTF9SVU5USU1FX1BZVEhPTjMQAg==');

@$core.Deprecated('Use xToolCandidateStatusDescriptor instead')
const XToolCandidateStatus$json = {
  '1': 'XToolCandidateStatus',
  '2': [
    {'1': 'XTOOL_CANDIDATE_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'XTOOL_CANDIDATE_STATUS_PENDING_REVIEW', '2': 1},
    {'1': 'XTOOL_CANDIDATE_STATUS_APPROVED', '2': 2},
    {'1': 'XTOOL_CANDIDATE_STATUS_REJECTED', '2': 3},
  ],
};

/// Descriptor for `XToolCandidateStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List xToolCandidateStatusDescriptor = $convert.base64Decode(
    'ChRYVG9vbENhbmRpZGF0ZVN0YXR1cxImCiJYVE9PTF9DQU5ESURBVEVfU1RBVFVTX1VOU1BFQ0'
    'lGSUVEEAASKQolWFRPT0xfQ0FORElEQVRFX1NUQVRVU19QRU5ESU5HX1JFVklFVxABEiMKH1hU'
    'T09MX0NBTkRJREFURV9TVEFUVVNfQVBQUk9WRUQQAhIjCh9YVE9PTF9DQU5ESURBVEVfU1RBVF'
    'VTX1JFSkVDVEVEEAM=');

@$core.Deprecated('Use xToolCandidateOriginDescriptor instead')
const XToolCandidateOrigin$json = {
  '1': 'XToolCandidateOrigin',
  '2': [
    {'1': 'XTOOL_CANDIDATE_ORIGIN_UNSPECIFIED', '2': 0},
    {'1': 'XTOOL_CANDIDATE_ORIGIN_USER', '2': 1},
    {'1': 'XTOOL_CANDIDATE_ORIGIN_MODEL', '2': 2},
  ],
};

/// Descriptor for `XToolCandidateOrigin`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List xToolCandidateOriginDescriptor = $convert.base64Decode(
    'ChRYVG9vbENhbmRpZGF0ZU9yaWdpbhImCiJYVE9PTF9DQU5ESURBVEVfT1JJR0lOX1VOU1BFQ0'
    'lGSUVEEAASHwobWFRPT0xfQ0FORElEQVRFX09SSUdJTl9VU0VSEAESIAocWFRPT0xfQ0FORElE'
    'QVRFX09SSUdJTl9NT0RFTBAC');

@$core.Deprecated('Use xToolScanSeverityDescriptor instead')
const XToolScanSeverity$json = {
  '1': 'XToolScanSeverity',
  '2': [
    {'1': 'XTOOL_SCAN_SEVERITY_UNSPECIFIED', '2': 0},
    {'1': 'XTOOL_SCAN_SEVERITY_INFO', '2': 1},
    {'1': 'XTOOL_SCAN_SEVERITY_WARNING', '2': 2},
    {'1': 'XTOOL_SCAN_SEVERITY_HIGH', '2': 3},
  ],
};

/// Descriptor for `XToolScanSeverity`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List xToolScanSeverityDescriptor = $convert.base64Decode(
    'ChFYVG9vbFNjYW5TZXZlcml0eRIjCh9YVE9PTF9TQ0FOX1NFVkVSSVRZX1VOU1BFQ0lGSUVEEA'
    'ASHAoYWFRPT0xfU0NBTl9TRVZFUklUWV9JTkZPEAESHwobWFRPT0xfU0NBTl9TRVZFUklUWV9X'
    'QVJOSU5HEAISHAoYWFRPT0xfU0NBTl9TRVZFUklUWV9ISUdIEAM=');

@$core.Deprecated('Use xToolScanFindingDescriptor instead')
const XToolScanFinding$json = {
  '1': 'XToolScanFinding',
  '2': [
    {
      '1': 'severity',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.XToolScanSeverity',
      '10': 'severity'
    },
    {'1': 'code', '3': 2, '4': 1, '5': 9, '10': 'code'},
    {'1': 'line', '3': 3, '4': 1, '5': 5, '10': 'line'},
    {'1': 'message', '3': 4, '4': 1, '5': 9, '10': 'message'},
  ],
};

/// Descriptor for `XToolScanFinding`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List xToolScanFindingDescriptor = $convert.base64Decode(
    'ChBYVG9vbFNjYW5GaW5kaW5nEjgKCHNldmVyaXR5GAEgASgOMhwudHVyaW5nLnYxLlhUb29sU2'
    'NhblNldmVyaXR5UghzZXZlcml0eRISCgRjb2RlGAIgASgJUgRjb2RlEhIKBGxpbmUYAyABKAVS'
    'BGxpbmUSGAoHbWVzc2FnZRgEIAEoCVIHbWVzc2FnZQ==');

@$core.Deprecated('Use toolCandidateDescriptor instead')
const ToolCandidate$json = {
  '1': 'ToolCandidate',
  '2': [
    {'1': 'candidate_id', '3': 1, '4': 1, '5': 9, '10': 'candidateId'},
    {'1': 'name', '3': 2, '4': 1, '5': 9, '10': 'name'},
    {'1': 'display_name', '3': 3, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'description', '3': 4, '4': 1, '5': 9, '10': 'description'},
    {
      '1': 'runtime',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.XToolRuntime',
      '10': 'runtime'
    },
    {'1': 'input_schema_json', '3': 6, '4': 1, '5': 9, '10': 'inputSchemaJson'},
    {'1': 'source_code', '3': 7, '4': 1, '5': 9, '10': 'sourceCode'},
    {'1': 'source_sha256', '3': 8, '4': 1, '5': 9, '10': 'sourceSha256'},
    {'1': 'declared_env', '3': 9, '4': 3, '5': 9, '10': 'declaredEnv'},
    {'1': 'timeout_ms', '3': 10, '4': 1, '5': 5, '10': 'timeoutMs'},
    {'1': 'max_output_bytes', '3': 11, '4': 1, '5': 5, '10': 'maxOutputBytes'},
    {
      '1': 'scan_findings',
      '3': 12,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.XToolScanFinding',
      '10': 'scanFindings'
    },
    {
      '1': 'status',
      '3': 13,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.XToolCandidateStatus',
      '10': 'status'
    },
    {'1': 'enabled', '3': 14, '4': 1, '5': 8, '10': 'enabled'},
    {
      '1': 'approved_source_sha256',
      '3': 15,
      '4': 1,
      '5': 9,
      '10': 'approvedSourceSha256'
    },
    {
      '1': 'approved_at',
      '3': 16,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'approvedAt'
    },
    {
      '1': 'rejected_at',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'rejectedAt'
    },
    {'1': 'rejection_reason', '3': 18, '4': 1, '5': 9, '10': 'rejectionReason'},
    {
      '1': 'origin',
      '3': 19,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.XToolCandidateOrigin',
      '10': 'origin'
    },
    {
      '1': 'proposed_by_session_id',
      '3': 20,
      '4': 1,
      '5': 9,
      '10': 'proposedBySessionId'
    },
    {
      '1': 'proposed_by_run_id',
      '3': 21,
      '4': 1,
      '5': 9,
      '10': 'proposedByRunId'
    },
    {
      '1': 'previous_source_code',
      '3': 22,
      '4': 1,
      '5': 9,
      '10': 'previousSourceCode'
    },
    {
      '1': 'previous_source_sha256',
      '3': 23,
      '4': 1,
      '5': 9,
      '10': 'previousSourceSha256'
    },
    {'1': 'source_diff', '3': 24, '4': 1, '5': 9, '10': 'sourceDiff'},
    {
      '1': 'created_at',
      '3': 25,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'updated_at',
      '3': 26,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
  ],
};

/// Descriptor for `ToolCandidate`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List toolCandidateDescriptor = $convert.base64Decode(
    'Cg1Ub29sQ2FuZGlkYXRlEiEKDGNhbmRpZGF0ZV9pZBgBIAEoCVILY2FuZGlkYXRlSWQSEgoEbm'
    'FtZRgCIAEoCVIEbmFtZRIhCgxkaXNwbGF5X25hbWUYAyABKAlSC2Rpc3BsYXlOYW1lEiAKC2Rl'
    'c2NyaXB0aW9uGAQgASgJUgtkZXNjcmlwdGlvbhIxCgdydW50aW1lGAUgASgOMhcudHVyaW5nLn'
    'YxLlhUb29sUnVudGltZVIHcnVudGltZRIqChFpbnB1dF9zY2hlbWFfanNvbhgGIAEoCVIPaW5w'
    'dXRTY2hlbWFKc29uEh8KC3NvdXJjZV9jb2RlGAcgASgJUgpzb3VyY2VDb2RlEiMKDXNvdXJjZV'
    '9zaGEyNTYYCCABKAlSDHNvdXJjZVNoYTI1NhIhCgxkZWNsYXJlZF9lbnYYCSADKAlSC2RlY2xh'
    'cmVkRW52Eh0KCnRpbWVvdXRfbXMYCiABKAVSCXRpbWVvdXRNcxIoChBtYXhfb3V0cHV0X2J5dG'
    'VzGAsgASgFUg5tYXhPdXRwdXRCeXRlcxJACg1zY2FuX2ZpbmRpbmdzGAwgAygLMhsudHVyaW5n'
    'LnYxLlhUb29sU2NhbkZpbmRpbmdSDHNjYW5GaW5kaW5ncxI3CgZzdGF0dXMYDSABKA4yHy50dX'
    'JpbmcudjEuWFRvb2xDYW5kaWRhdGVTdGF0dXNSBnN0YXR1cxIYCgdlbmFibGVkGA4gASgIUgdl'
    'bmFibGVkEjQKFmFwcHJvdmVkX3NvdXJjZV9zaGEyNTYYDyABKAlSFGFwcHJvdmVkU291cmNlU2'
    'hhMjU2EjsKC2FwcHJvdmVkX2F0GBAgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIK'
    'YXBwcm92ZWRBdBI7CgtyZWplY3RlZF9hdBgRIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3'
    'RhbXBSCnJlamVjdGVkQXQSKQoQcmVqZWN0aW9uX3JlYXNvbhgSIAEoCVIPcmVqZWN0aW9uUmVh'
    'c29uEjcKBm9yaWdpbhgTIAEoDjIfLnR1cmluZy52MS5YVG9vbENhbmRpZGF0ZU9yaWdpblIGb3'
    'JpZ2luEjMKFnByb3Bvc2VkX2J5X3Nlc3Npb25faWQYFCABKAlSE3Byb3Bvc2VkQnlTZXNzaW9u'
    'SWQSKwoScHJvcG9zZWRfYnlfcnVuX2lkGBUgASgJUg9wcm9wb3NlZEJ5UnVuSWQSMAoUcHJldm'
    'lvdXNfc291cmNlX2NvZGUYFiABKAlSEnByZXZpb3VzU291cmNlQ29kZRI0ChZwcmV2aW91c19z'
    'b3VyY2Vfc2hhMjU2GBcgASgJUhRwcmV2aW91c1NvdXJjZVNoYTI1NhIfCgtzb3VyY2VfZGlmZh'
    'gYIAEoCVIKc291cmNlRGlmZhI5CgpjcmVhdGVkX2F0GBkgASgLMhouZ29vZ2xlLnByb3RvYnVm'
    'LlRpbWVzdGFtcFIJY3JlYXRlZEF0EjkKCnVwZGF0ZWRfYXQYGiABKAsyGi5nb29nbGUucHJvdG'
    '9idWYuVGltZXN0YW1wUgl1cGRhdGVkQXQ=');

@$core.Deprecated('Use createToolCandidateRequestDescriptor instead')
const CreateToolCandidateRequest$json = {
  '1': 'CreateToolCandidateRequest',
  '2': [
    {'1': 'name', '3': 1, '4': 1, '5': 9, '10': 'name'},
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'description', '3': 3, '4': 1, '5': 9, '10': 'description'},
    {
      '1': 'runtime',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.XToolRuntime',
      '10': 'runtime'
    },
    {'1': 'input_schema_json', '3': 5, '4': 1, '5': 9, '10': 'inputSchemaJson'},
    {'1': 'source_code', '3': 6, '4': 1, '5': 9, '10': 'sourceCode'},
    {'1': 'declared_env', '3': 7, '4': 3, '5': 9, '10': 'declaredEnv'},
    {'1': 'timeout_ms', '3': 8, '4': 1, '5': 5, '10': 'timeoutMs'},
    {'1': 'max_output_bytes', '3': 9, '4': 1, '5': 5, '10': 'maxOutputBytes'},
  ],
};

/// Descriptor for `CreateToolCandidateRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List createToolCandidateRequestDescriptor = $convert.base64Decode(
    'ChpDcmVhdGVUb29sQ2FuZGlkYXRlUmVxdWVzdBISCgRuYW1lGAEgASgJUgRuYW1lEiEKDGRpc3'
    'BsYXlfbmFtZRgCIAEoCVILZGlzcGxheU5hbWUSIAoLZGVzY3JpcHRpb24YAyABKAlSC2Rlc2Ny'
    'aXB0aW9uEjEKB3J1bnRpbWUYBCABKA4yFy50dXJpbmcudjEuWFRvb2xSdW50aW1lUgdydW50aW'
    '1lEioKEWlucHV0X3NjaGVtYV9qc29uGAUgASgJUg9pbnB1dFNjaGVtYUpzb24SHwoLc291cmNl'
    'X2NvZGUYBiABKAlSCnNvdXJjZUNvZGUSIQoMZGVjbGFyZWRfZW52GAcgAygJUgtkZWNsYXJlZE'
    'VudhIdCgp0aW1lb3V0X21zGAggASgFUgl0aW1lb3V0TXMSKAoQbWF4X291dHB1dF9ieXRlcxgJ'
    'IAEoBVIObWF4T3V0cHV0Qnl0ZXM=');

@$core.Deprecated('Use updateToolCandidateRequestDescriptor instead')
const UpdateToolCandidateRequest$json = {
  '1': 'UpdateToolCandidateRequest',
  '2': [
    {'1': 'candidate_id', '3': 1, '4': 1, '5': 9, '10': 'candidateId'},
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'description', '3': 3, '4': 1, '5': 9, '10': 'description'},
    {
      '1': 'runtime',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.XToolRuntime',
      '10': 'runtime'
    },
    {'1': 'input_schema_json', '3': 5, '4': 1, '5': 9, '10': 'inputSchemaJson'},
    {'1': 'source_code', '3': 6, '4': 1, '5': 9, '10': 'sourceCode'},
    {'1': 'declared_env', '3': 7, '4': 3, '5': 9, '10': 'declaredEnv'},
    {'1': 'timeout_ms', '3': 8, '4': 1, '5': 5, '10': 'timeoutMs'},
    {'1': 'max_output_bytes', '3': 9, '4': 1, '5': 5, '10': 'maxOutputBytes'},
  ],
};

/// Descriptor for `UpdateToolCandidateRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateToolCandidateRequestDescriptor = $convert.base64Decode(
    'ChpVcGRhdGVUb29sQ2FuZGlkYXRlUmVxdWVzdBIhCgxjYW5kaWRhdGVfaWQYASABKAlSC2Nhbm'
    'RpZGF0ZUlkEiEKDGRpc3BsYXlfbmFtZRgCIAEoCVILZGlzcGxheU5hbWUSIAoLZGVzY3JpcHRp'
    'b24YAyABKAlSC2Rlc2NyaXB0aW9uEjEKB3J1bnRpbWUYBCABKA4yFy50dXJpbmcudjEuWFRvb2'
    'xSdW50aW1lUgdydW50aW1lEioKEWlucHV0X3NjaGVtYV9qc29uGAUgASgJUg9pbnB1dFNjaGVt'
    'YUpzb24SHwoLc291cmNlX2NvZGUYBiABKAlSCnNvdXJjZUNvZGUSIQoMZGVjbGFyZWRfZW52GA'
    'cgAygJUgtkZWNsYXJlZEVudhIdCgp0aW1lb3V0X21zGAggASgFUgl0aW1lb3V0TXMSKAoQbWF4'
    'X291dHB1dF9ieXRlcxgJIAEoBVIObWF4T3V0cHV0Qnl0ZXM=');

@$core.Deprecated('Use listToolCandidatesRequestDescriptor instead')
const ListToolCandidatesRequest$json = {
  '1': 'ListToolCandidatesRequest',
};

/// Descriptor for `ListToolCandidatesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listToolCandidatesRequestDescriptor =
    $convert.base64Decode('ChlMaXN0VG9vbENhbmRpZGF0ZXNSZXF1ZXN0');

@$core.Deprecated('Use listToolCandidatesResponseDescriptor instead')
const ListToolCandidatesResponse$json = {
  '1': 'ListToolCandidatesResponse',
  '2': [
    {
      '1': 'candidates',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.ToolCandidate',
      '10': 'candidates'
    },
    {'1': 'runtime_enabled', '3': 2, '4': 1, '5': 8, '10': 'runtimeEnabled'},
    {'1': 'max_timeout_ms', '3': 3, '4': 1, '5': 5, '10': 'maxTimeoutMs'},
    {'1': 'max_output_bytes', '3': 4, '4': 1, '5': 5, '10': 'maxOutputBytes'},
  ],
};

/// Descriptor for `ListToolCandidatesResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listToolCandidatesResponseDescriptor = $convert.base64Decode(
    'ChpMaXN0VG9vbENhbmRpZGF0ZXNSZXNwb25zZRI4CgpjYW5kaWRhdGVzGAEgAygLMhgudHVyaW'
    '5nLnYxLlRvb2xDYW5kaWRhdGVSCmNhbmRpZGF0ZXMSJwoPcnVudGltZV9lbmFibGVkGAIgASgI'
    'Ug5ydW50aW1lRW5hYmxlZBIkCg5tYXhfdGltZW91dF9tcxgDIAEoBVIMbWF4VGltZW91dE1zEi'
    'gKEG1heF9vdXRwdXRfYnl0ZXMYBCABKAVSDm1heE91dHB1dEJ5dGVz');

@$core.Deprecated('Use getToolCandidateRequestDescriptor instead')
const GetToolCandidateRequest$json = {
  '1': 'GetToolCandidateRequest',
  '2': [
    {'1': 'candidate_id', '3': 1, '4': 1, '5': 9, '10': 'candidateId'},
  ],
};

/// Descriptor for `GetToolCandidateRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getToolCandidateRequestDescriptor =
    $convert.base64Decode(
        'ChdHZXRUb29sQ2FuZGlkYXRlUmVxdWVzdBIhCgxjYW5kaWRhdGVfaWQYASABKAlSC2NhbmRpZG'
        'F0ZUlk');

@$core.Deprecated('Use approveToolCandidateRequestDescriptor instead')
const ApproveToolCandidateRequest$json = {
  '1': 'ApproveToolCandidateRequest',
  '2': [
    {'1': 'candidate_id', '3': 1, '4': 1, '5': 9, '10': 'candidateId'},
    {'1': 'source_sha256', '3': 2, '4': 1, '5': 9, '10': 'sourceSha256'},
  ],
};

/// Descriptor for `ApproveToolCandidateRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List approveToolCandidateRequestDescriptor =
    $convert.base64Decode(
        'ChtBcHByb3ZlVG9vbENhbmRpZGF0ZVJlcXVlc3QSIQoMY2FuZGlkYXRlX2lkGAEgASgJUgtjYW'
        '5kaWRhdGVJZBIjCg1zb3VyY2Vfc2hhMjU2GAIgASgJUgxzb3VyY2VTaGEyNTY=');

@$core.Deprecated('Use rejectToolCandidateRequestDescriptor instead')
const RejectToolCandidateRequest$json = {
  '1': 'RejectToolCandidateRequest',
  '2': [
    {'1': 'candidate_id', '3': 1, '4': 1, '5': 9, '10': 'candidateId'},
    {'1': 'source_sha256', '3': 2, '4': 1, '5': 9, '10': 'sourceSha256'},
    {'1': 'reason', '3': 3, '4': 1, '5': 9, '10': 'reason'},
  ],
};

/// Descriptor for `RejectToolCandidateRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rejectToolCandidateRequestDescriptor =
    $convert.base64Decode(
        'ChpSZWplY3RUb29sQ2FuZGlkYXRlUmVxdWVzdBIhCgxjYW5kaWRhdGVfaWQYASABKAlSC2Nhbm'
        'RpZGF0ZUlkEiMKDXNvdXJjZV9zaGEyNTYYAiABKAlSDHNvdXJjZVNoYTI1NhIWCgZyZWFzb24Y'
        'AyABKAlSBnJlYXNvbg==');

@$core.Deprecated('Use setToolCandidateEnabledRequestDescriptor instead')
const SetToolCandidateEnabledRequest$json = {
  '1': 'SetToolCandidateEnabledRequest',
  '2': [
    {'1': 'candidate_id', '3': 1, '4': 1, '5': 9, '10': 'candidateId'},
    {'1': 'enabled', '3': 2, '4': 1, '5': 8, '10': 'enabled'},
    {'1': 'source_sha256', '3': 3, '4': 1, '5': 9, '10': 'sourceSha256'},
  ],
};

/// Descriptor for `SetToolCandidateEnabledRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setToolCandidateEnabledRequestDescriptor =
    $convert.base64Decode(
        'Ch5TZXRUb29sQ2FuZGlkYXRlRW5hYmxlZFJlcXVlc3QSIQoMY2FuZGlkYXRlX2lkGAEgASgJUg'
        'tjYW5kaWRhdGVJZBIYCgdlbmFibGVkGAIgASgIUgdlbmFibGVkEiMKDXNvdXJjZV9zaGEyNTYY'
        'AyABKAlSDHNvdXJjZVNoYTI1Ng==');

@$core.Deprecated('Use deleteToolCandidateRequestDescriptor instead')
const DeleteToolCandidateRequest$json = {
  '1': 'DeleteToolCandidateRequest',
  '2': [
    {'1': 'candidate_id', '3': 1, '4': 1, '5': 9, '10': 'candidateId'},
  ],
};

/// Descriptor for `DeleteToolCandidateRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteToolCandidateRequestDescriptor =
    $convert.base64Decode(
        'ChpEZWxldGVUb29sQ2FuZGlkYXRlUmVxdWVzdBIhCgxjYW5kaWRhdGVfaWQYASABKAlSC2Nhbm'
        'RpZGF0ZUlk');

@$core.Deprecated('Use deleteToolCandidateResponseDescriptor instead')
const DeleteToolCandidateResponse$json = {
  '1': 'DeleteToolCandidateResponse',
};

/// Descriptor for `DeleteToolCandidateResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteToolCandidateResponseDescriptor =
    $convert.base64Decode('ChtEZWxldGVUb29sQ2FuZGlkYXRlUmVzcG9uc2U=');

@$core.Deprecated('Use xToolDescriptorDescriptor instead')
const XToolDescriptor$json = {
  '1': 'XToolDescriptor',
  '2': [
    {'1': 'tool_name', '3': 1, '4': 1, '5': 9, '10': 'toolName'},
    {'1': 'description', '3': 2, '4': 1, '5': 9, '10': 'description'},
    {
      '1': 'schema',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Struct',
      '10': 'schema'
    },
    {'1': 'read_only', '3': 4, '4': 1, '5': 8, '10': 'readOnly'},
    {
      '1': 'policy',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ToolPolicy',
      '10': 'policy'
    },
  ],
};

/// Descriptor for `XToolDescriptor`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List xToolDescriptorDescriptor = $convert.base64Decode(
    'Cg9YVG9vbERlc2NyaXB0b3ISGwoJdG9vbF9uYW1lGAEgASgJUgh0b29sTmFtZRIgCgtkZXNjcm'
    'lwdGlvbhgCIAEoCVILZGVzY3JpcHRpb24SLwoGc2NoZW1hGAMgASgLMhcuZ29vZ2xlLnByb3Rv'
    'YnVmLlN0cnVjdFIGc2NoZW1hEhsKCXJlYWRfb25seRgEIAEoCFIIcmVhZE9ubHkSLQoGcG9saW'
    'N5GAUgASgOMhUudHVyaW5nLnYxLlRvb2xQb2xpY3lSBnBvbGljeQ==');

@$core.Deprecated('Use listXToolsRequestDescriptor instead')
const ListXToolsRequest$json = {
  '1': 'ListXToolsRequest',
};

/// Descriptor for `ListXToolsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listXToolsRequestDescriptor =
    $convert.base64Decode('ChFMaXN0WFRvb2xzUmVxdWVzdA==');

@$core.Deprecated('Use listXToolsResponseDescriptor instead')
const ListXToolsResponse$json = {
  '1': 'ListXToolsResponse',
  '2': [
    {
      '1': 'tools',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.XToolDescriptor',
      '10': 'tools'
    },
  ],
};

/// Descriptor for `ListXToolsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listXToolsResponseDescriptor = $convert.base64Decode(
    'ChJMaXN0WFRvb2xzUmVzcG9uc2USMAoFdG9vbHMYASADKAsyGi50dXJpbmcudjEuWFRvb2xEZX'
    'NjcmlwdG9yUgV0b29scw==');

@$core.Deprecated('Use callXToolRequestDescriptor instead')
const CallXToolRequest$json = {
  '1': 'CallXToolRequest',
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
  ],
};

/// Descriptor for `CallXToolRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List callXToolRequestDescriptor = $convert.base64Decode(
    'ChBDYWxsWFRvb2xSZXF1ZXN0EhUKBnJ1bl9pZBgBIAEoCVIFcnVuSWQSHwoLYXBwcm92YWxfaW'
    'QYAiABKAlSCmFwcHJvdmFsSWQSGwoJdG9vbF9uYW1lGAMgASgJUgh0b29sTmFtZRIrCgRhcmdz'
    'GAQgASgLMhcuZ29vZ2xlLnByb3RvYnVmLlN0cnVjdFIEYXJncw==');

@$core.Deprecated('Use callXToolResponseDescriptor instead')
const CallXToolResponse$json = {
  '1': 'CallXToolResponse',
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

/// Descriptor for `CallXToolResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List callXToolResponseDescriptor = $convert.base64Decode(
    'ChFDYWxsWFRvb2xSZXNwb25zZRIvCgZyZXN1bHQYASABKAsyFy5nb29nbGUucHJvdG9idWYuU3'
    'RydWN0UgZyZXN1bHQ=');
