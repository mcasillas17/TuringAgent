// This is a generated file - do not edit.
//
// Generated from turing/v1/memory.proto.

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

@$core.Deprecated('Use memoryCandidateKindDescriptor instead')
const MemoryCandidateKind$json = {
  '1': 'MemoryCandidateKind',
  '2': [
    {'1': 'MEMORY_CANDIDATE_KIND_UNSPECIFIED', '2': 0},
    {'1': 'MEMORY_CANDIDATE_KIND_BELIEF', '2': 1},
    {'1': 'MEMORY_CANDIDATE_KIND_PROFILE_EDIT', '2': 2},
  ],
};

/// Descriptor for `MemoryCandidateKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List memoryCandidateKindDescriptor = $convert.base64Decode(
    'ChNNZW1vcnlDYW5kaWRhdGVLaW5kEiUKIU1FTU9SWV9DQU5ESURBVEVfS0lORF9VTlNQRUNJRk'
    'lFRBAAEiAKHE1FTU9SWV9DQU5ESURBVEVfS0lORF9CRUxJRUYQARImCiJNRU1PUllfQ0FORElE'
    'QVRFX0tJTkRfUFJPRklMRV9FRElUEAI=');

@$core.Deprecated('Use memoryCandidateOriginDescriptor instead')
const MemoryCandidateOrigin$json = {
  '1': 'MemoryCandidateOrigin',
  '2': [
    {'1': 'MEMORY_CANDIDATE_ORIGIN_UNSPECIFIED', '2': 0},
    {'1': 'MEMORY_CANDIDATE_ORIGIN_TOOL', '2': 1},
    {'1': 'MEMORY_CANDIDATE_ORIGIN_AUTO_EXTRACT', '2': 2},
    {'1': 'MEMORY_CANDIDATE_ORIGIN_EXTERNAL_MCP', '2': 3},
  ],
};

/// Descriptor for `MemoryCandidateOrigin`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List memoryCandidateOriginDescriptor = $convert.base64Decode(
    'ChVNZW1vcnlDYW5kaWRhdGVPcmlnaW4SJwojTUVNT1JZX0NBTkRJREFURV9PUklHSU5fVU5TUE'
    'VDSUZJRUQQABIgChxNRU1PUllfQ0FORElEQVRFX09SSUdJTl9UT09MEAESKAokTUVNT1JZX0NB'
    'TkRJREFURV9PUklHSU5fQVVUT19FWFRSQUNUEAISKAokTUVNT1JZX0NBTkRJREFURV9PUklHSU'
    '5fRVhURVJOQUxfTUNQEAM=');

@$core.Deprecated('Use memoryNoteRevisionActionDescriptor instead')
const MemoryNoteRevisionAction$json = {
  '1': 'MemoryNoteRevisionAction',
  '2': [
    {'1': 'MEMORY_NOTE_REVISION_ACTION_UNSPECIFIED', '2': 0},
    {'1': 'MEMORY_NOTE_REVISION_ACTION_PROMOTED', '2': 1},
    {'1': 'MEMORY_NOTE_REVISION_ACTION_SUPERSEDED', '2': 2},
    {'1': 'MEMORY_NOTE_REVISION_ACTION_REVERTED', '2': 3},
    {'1': 'MEMORY_NOTE_REVISION_ACTION_RECONCILED', '2': 4},
  ],
};

/// Descriptor for `MemoryNoteRevisionAction`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List memoryNoteRevisionActionDescriptor = $convert.base64Decode(
    'ChhNZW1vcnlOb3RlUmV2aXNpb25BY3Rpb24SKwonTUVNT1JZX05PVEVfUkVWSVNJT05fQUNUSU'
    '9OX1VOU1BFQ0lGSUVEEAASKAokTUVNT1JZX05PVEVfUkVWSVNJT05fQUNUSU9OX1BST01PVEVE'
    'EAESKgomTUVNT1JZX05PVEVfUkVWSVNJT05fQUNUSU9OX1NVUEVSU0VERUQQAhIoCiRNRU1PUl'
    'lfTk9URV9SRVZJU0lPTl9BQ1RJT05fUkVWRVJURUQQAxIqCiZNRU1PUllfTk9URV9SRVZJU0lP'
    'Tl9BQ1RJT05fUkVDT05DSUxFRBAE');

@$core.Deprecated('Use memoryTraceEventKindDescriptor instead')
const MemoryTraceEventKind$json = {
  '1': 'MemoryTraceEventKind',
  '2': [
    {'1': 'MEMORY_TRACE_EVENT_KIND_UNSPECIFIED', '2': 0},
    {'1': 'MEMORY_TRACE_EVENT_KIND_RETRIEVED', '2': 1},
    {'1': 'MEMORY_TRACE_EVENT_KIND_INJECTED', '2': 2},
    {'1': 'MEMORY_TRACE_EVENT_KIND_SUPPRESSED', '2': 3},
    {'1': 'MEMORY_TRACE_EVENT_KIND_EXTRACTED', '2': 4},
    {'1': 'MEMORY_TRACE_EVENT_KIND_PROMOTED', '2': 5},
    {'1': 'MEMORY_TRACE_EVENT_KIND_REJECTED', '2': 6},
    {'1': 'MEMORY_TRACE_EVENT_KIND_SUPERSEDED', '2': 7},
    {'1': 'MEMORY_TRACE_EVENT_KIND_REVERTED', '2': 8},
    {'1': 'MEMORY_TRACE_EVENT_KIND_DELETED', '2': 9},
  ],
};

/// Descriptor for `MemoryTraceEventKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List memoryTraceEventKindDescriptor = $convert.base64Decode(
    'ChRNZW1vcnlUcmFjZUV2ZW50S2luZBInCiNNRU1PUllfVFJBQ0VfRVZFTlRfS0lORF9VTlNQRU'
    'NJRklFRBAAEiUKIU1FTU9SWV9UUkFDRV9FVkVOVF9LSU5EX1JFVFJJRVZFRBABEiQKIE1FTU9S'
    'WV9UUkFDRV9FVkVOVF9LSU5EX0lOSkVDVEVEEAISJgoiTUVNT1JZX1RSQUNFX0VWRU5UX0tJTk'
    'RfU1VQUFJFU1NFRBADEiUKIU1FTU9SWV9UUkFDRV9FVkVOVF9LSU5EX0VYVFJBQ1RFRBAEEiQK'
    'IE1FTU9SWV9UUkFDRV9FVkVOVF9LSU5EX1BST01PVEVEEAUSJAogTUVNT1JZX1RSQUNFX0VWRU'
    '5UX0tJTkRfUkVKRUNURUQQBhImCiJNRU1PUllfVFJBQ0VfRVZFTlRfS0lORF9TVVBFUlNFREVE'
    'EAcSJAogTUVNT1JZX1RSQUNFX0VWRU5UX0tJTkRfUkVWRVJURUQQCBIjCh9NRU1PUllfVFJBQ0'
    'VfRVZFTlRfS0lORF9ERUxFVEVEEAk=');

@$core.Deprecated('Use memoryTraceSourceKindDescriptor instead')
const MemoryTraceSourceKind$json = {
  '1': 'MemoryTraceSourceKind',
  '2': [
    {'1': 'MEMORY_TRACE_SOURCE_KIND_UNSPECIFIED', '2': 0},
    {'1': 'MEMORY_TRACE_SOURCE_KIND_PINNED', '2': 1},
    {'1': 'MEMORY_TRACE_SOURCE_KIND_LEXICAL', '2': 2},
    {'1': 'MEMORY_TRACE_SOURCE_KIND_CJK', '2': 3},
    {'1': 'MEMORY_TRACE_SOURCE_KIND_SEMANTIC', '2': 4},
    {'1': 'MEMORY_TRACE_SOURCE_KIND_TOOL_EVIDENCE', '2': 5},
    {'1': 'MEMORY_TRACE_SOURCE_KIND_VAULT', '2': 6},
  ],
};

/// Descriptor for `MemoryTraceSourceKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List memoryTraceSourceKindDescriptor = $convert.base64Decode(
    'ChVNZW1vcnlUcmFjZVNvdXJjZUtpbmQSKAokTUVNT1JZX1RSQUNFX1NPVVJDRV9LSU5EX1VOU1'
    'BFQ0lGSUVEEAASIwofTUVNT1JZX1RSQUNFX1NPVVJDRV9LSU5EX1BJTk5FRBABEiQKIE1FTU9S'
    'WV9UUkFDRV9TT1VSQ0VfS0lORF9MRVhJQ0FMEAISIAocTUVNT1JZX1RSQUNFX1NPVVJDRV9LSU'
    '5EX0NKSxADEiUKIU1FTU9SWV9UUkFDRV9TT1VSQ0VfS0lORF9TRU1BTlRJQxAEEioKJk1FTU9S'
    'WV9UUkFDRV9TT1VSQ0VfS0lORF9UT09MX0VWSURFTkNFEAUSIgoeTUVNT1JZX1RSQUNFX1NPVV'
    'JDRV9LSU5EX1ZBVUxUEAY=');

@$core.Deprecated('Use memoryTraceScoreBucketDescriptor instead')
const MemoryTraceScoreBucket$json = {
  '1': 'MemoryTraceScoreBucket',
  '2': [
    {'1': 'MEMORY_TRACE_SCORE_BUCKET_UNSPECIFIED', '2': 0},
    {'1': 'MEMORY_TRACE_SCORE_BUCKET_HIGH', '2': 1},
    {'1': 'MEMORY_TRACE_SCORE_BUCKET_MEDIUM', '2': 2},
    {'1': 'MEMORY_TRACE_SCORE_BUCKET_LOW', '2': 3},
    {'1': 'MEMORY_TRACE_SCORE_BUCKET_PINNED', '2': 4},
  ],
};

/// Descriptor for `MemoryTraceScoreBucket`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List memoryTraceScoreBucketDescriptor = $convert.base64Decode(
    'ChZNZW1vcnlUcmFjZVNjb3JlQnVja2V0EikKJU1FTU9SWV9UUkFDRV9TQ09SRV9CVUNLRVRfVU'
    '5TUEVDSUZJRUQQABIiCh5NRU1PUllfVFJBQ0VfU0NPUkVfQlVDS0VUX0hJR0gQARIkCiBNRU1P'
    'UllfVFJBQ0VfU0NPUkVfQlVDS0VUX01FRElVTRACEiEKHU1FTU9SWV9UUkFDRV9TQ09SRV9CVU'
    'NLRVRfTE9XEAMSJAogTUVNT1JZX1RSQUNFX1NDT1JFX0JVQ0tFVF9QSU5ORUQQBA==');

@$core.Deprecated('Use memoryCandidateStateDescriptor instead')
const MemoryCandidateState$json = {
  '1': 'MemoryCandidateState',
  '2': [
    {'1': 'MEMORY_CANDIDATE_STATE_UNSPECIFIED', '2': 0},
    {'1': 'MEMORY_CANDIDATE_STATE_PENDING', '2': 1},
    {'1': 'MEMORY_CANDIDATE_STATE_PROMOTED', '2': 2},
    {'1': 'MEMORY_CANDIDATE_STATE_REJECTED', '2': 3},
    {'1': 'MEMORY_CANDIDATE_STATE_WITHDRAWN', '2': 4},
    {'1': 'MEMORY_CANDIDATE_STATE_PROFILE_APPLYING', '2': 5},
  ],
};

/// Descriptor for `MemoryCandidateState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List memoryCandidateStateDescriptor = $convert.base64Decode(
    'ChRNZW1vcnlDYW5kaWRhdGVTdGF0ZRImCiJNRU1PUllfQ0FORElEQVRFX1NUQVRFX1VOU1BFQ0'
    'lGSUVEEAASIgoeTUVNT1JZX0NBTkRJREFURV9TVEFURV9QRU5ESU5HEAESIwofTUVNT1JZX0NB'
    'TkRJREFURV9TVEFURV9QUk9NT1RFRBACEiMKH01FTU9SWV9DQU5ESURBVEVfU1RBVEVfUkVKRU'
    'NURUQQAxIkCiBNRU1PUllfQ0FORElEQVRFX1NUQVRFX1dJVEhEUkFXThAEEisKJ01FTU9SWV9D'
    'QU5ESURBVEVfU1RBVEVfUFJPRklMRV9BUFBMWUlORxAF');

@$core.Deprecated('Use memoryNoteStatusDescriptor instead')
const MemoryNoteStatus$json = {
  '1': 'MemoryNoteStatus',
  '2': [
    {'1': 'MEMORY_NOTE_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'MEMORY_NOTE_STATUS_MANAGED', '2': 1},
    {'1': 'MEMORY_NOTE_STATUS_UNMANAGED', '2': 2},
    {'1': 'MEMORY_NOTE_STATUS_WITHDRAWN', '2': 3},
  ],
};

/// Descriptor for `MemoryNoteStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List memoryNoteStatusDescriptor = $convert.base64Decode(
    'ChBNZW1vcnlOb3RlU3RhdHVzEiIKHk1FTU9SWV9OT1RFX1NUQVRVU19VTlNQRUNJRklFRBAAEh'
    '4KGk1FTU9SWV9OT1RFX1NUQVRVU19NQU5BR0VEEAESIAocTUVNT1JZX05PVEVfU1RBVFVTX1VO'
    'TUFOQUdFRBACEiAKHE1FTU9SWV9OT1RFX1NUQVRVU19XSVRIRFJBV04QAw==');

@$core.Deprecated('Use memoryProvenanceKindDescriptor instead')
const MemoryProvenanceKind$json = {
  '1': 'MemoryProvenanceKind',
  '2': [
    {'1': 'MEMORY_PROVENANCE_KIND_UNSPECIFIED', '2': 0},
    {'1': 'MEMORY_PROVENANCE_KIND_PROMOTED_FROM_CANDIDATE', '2': 1},
    {'1': 'MEMORY_PROVENANCE_KIND_USER_AUTHORED', '2': 2},
    {'1': 'MEMORY_PROVENANCE_KIND_IMPORTED', '2': 3},
  ],
};

/// Descriptor for `MemoryProvenanceKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List memoryProvenanceKindDescriptor = $convert.base64Decode(
    'ChRNZW1vcnlQcm92ZW5hbmNlS2luZBImCiJNRU1PUllfUFJPVkVOQU5DRV9LSU5EX1VOU1BFQ0'
    'lGSUVEEAASMgouTUVNT1JZX1BST1ZFTkFOQ0VfS0lORF9QUk9NT1RFRF9GUk9NX0NBTkRJREFU'
    'RRABEigKJE1FTU9SWV9QUk9WRU5BTkNFX0tJTkRfVVNFUl9BVVRIT1JFRBACEiMKH01FTU9SWV'
    '9QUk9WRU5BTkNFX0tJTkRfSU1QT1JURUQQAw==');

@$core.Deprecated('Use memorySensitivityTargetKindDescriptor instead')
const MemorySensitivityTargetKind$json = {
  '1': 'MemorySensitivityTargetKind',
  '2': [
    {'1': 'MEMORY_SENSITIVITY_TARGET_KIND_UNSPECIFIED', '2': 0},
    {'1': 'MEMORY_SENSITIVITY_TARGET_KIND_NOTE', '2': 1},
    {'1': 'MEMORY_SENSITIVITY_TARGET_KIND_PERSONA', '2': 2},
    {'1': 'MEMORY_SENSITIVITY_TARGET_KIND_PROFILE', '2': 3},
  ],
};

/// Descriptor for `MemorySensitivityTargetKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List memorySensitivityTargetKindDescriptor = $convert.base64Decode(
    'ChtNZW1vcnlTZW5zaXRpdml0eVRhcmdldEtpbmQSLgoqTUVNT1JZX1NFTlNJVElWSVRZX1RBUk'
    'dFVF9LSU5EX1VOU1BFQ0lGSUVEEAASJwojTUVNT1JZX1NFTlNJVElWSVRZX1RBUkdFVF9LSU5E'
    'X05PVEUQARIqCiZNRU1PUllfU0VOU0lUSVZJVFlfVEFSR0VUX0tJTkRfUEVSU09OQRACEioKJk'
    '1FTU9SWV9TRU5TSVRJVklUWV9UQVJHRVRfS0lORF9QUk9GSUxFEAM=');

@$core.Deprecated('Use memorySensitivityDestinationKindDescriptor instead')
const MemorySensitivityDestinationKind$json = {
  '1': 'MemorySensitivityDestinationKind',
  '2': [
    {'1': 'MEMORY_SENSITIVITY_DESTINATION_KIND_UNSPECIFIED', '2': 0},
    {'1': 'MEMORY_SENSITIVITY_DESTINATION_KIND_REMOTE_MODEL', '2': 1},
    {'1': 'MEMORY_SENSITIVITY_DESTINATION_KIND_CHANNEL', '2': 2},
    {'1': 'MEMORY_SENSITIVITY_DESTINATION_KIND_MCP_EXPORT', '2': 3},
    {'1': 'MEMORY_SENSITIVITY_DESTINATION_KIND_A2A', '2': 4},
  ],
};

/// Descriptor for `MemorySensitivityDestinationKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List memorySensitivityDestinationKindDescriptor = $convert.base64Decode(
    'CiBNZW1vcnlTZW5zaXRpdml0eURlc3RpbmF0aW9uS2luZBIzCi9NRU1PUllfU0VOU0lUSVZJVF'
    'lfREVTVElOQVRJT05fS0lORF9VTlNQRUNJRklFRBAAEjQKME1FTU9SWV9TRU5TSVRJVklUWV9E'
    'RVNUSU5BVElPTl9LSU5EX1JFTU9URV9NT0RFTBABEi8KK01FTU9SWV9TRU5TSVRJVklUWV9ERV'
    'NUSU5BVElPTl9LSU5EX0NIQU5ORUwQAhIyCi5NRU1PUllfU0VOU0lUSVZJVFlfREVTVElOQVRJ'
    'T05fS0lORF9NQ1BfRVhQT1JUEAMSKwonTUVNT1JZX1NFTlNJVElWSVRZX0RFU1RJTkFUSU9OX0'
    'tJTkRfQTJBEAQ=');

@$core.Deprecated('Use memoryUnavailableReasonDescriptor instead')
const MemoryUnavailableReason$json = {
  '1': 'MemoryUnavailableReason',
  '2': [
    {'1': 'MEMORY_UNAVAILABLE_REASON_UNSPECIFIED', '2': 0},
    {'1': 'MEMORY_UNAVAILABLE_REASON_NONE', '2': 1},
    {'1': 'MEMORY_UNAVAILABLE_REASON_DISABLED', '2': 2},
    {'1': 'MEMORY_UNAVAILABLE_REASON_VAULT_MISSING', '2': 3},
    {'1': 'MEMORY_UNAVAILABLE_REASON_VAULT_UNREADABLE', '2': 4},
    {'1': 'MEMORY_UNAVAILABLE_REASON_CONTENT_PARSE_FAILED', '2': 5},
    {'1': 'MEMORY_UNAVAILABLE_REASON_CONTENT_TOO_LARGE', '2': 6},
  ],
};

/// Descriptor for `MemoryUnavailableReason`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List memoryUnavailableReasonDescriptor = $convert.base64Decode(
    'ChdNZW1vcnlVbmF2YWlsYWJsZVJlYXNvbhIpCiVNRU1PUllfVU5BVkFJTEFCTEVfUkVBU09OX1'
    'VOU1BFQ0lGSUVEEAASIgoeTUVNT1JZX1VOQVZBSUxBQkxFX1JFQVNPTl9OT05FEAESJgoiTUVN'
    'T1JZX1VOQVZBSUxBQkxFX1JFQVNPTl9ESVNBQkxFRBACEisKJ01FTU9SWV9VTkFWQUlMQUJMRV'
    '9SRUFTT05fVkFVTFRfTUlTU0lORxADEi4KKk1FTU9SWV9VTkFWQUlMQUJMRV9SRUFTT05fVkFV'
    'TFRfVU5SRUFEQUJMRRAEEjIKLk1FTU9SWV9VTkFWQUlMQUJMRV9SRUFTT05fQ09OVEVOVF9QQV'
    'JTRV9GQUlMRUQQBRIvCitNRU1PUllfVU5BVkFJTEFCTEVfUkVBU09OX0NPTlRFTlRfVE9PX0xB'
    'UkdFEAY=');

@$core.Deprecated('Use memoryProvenanceDescriptor instead')
const MemoryProvenance$json = {
  '1': 'MemoryProvenance',
  '2': [
    {
      '1': 'kind',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryProvenanceKind',
      '10': 'kind'
    },
    {'1': 'source_session_id', '3': 2, '4': 1, '5': 9, '10': 'sourceSessionId'},
    {
      '1': 'source_session_title',
      '3': 3,
      '4': 1,
      '5': 9,
      '10': 'sourceSessionTitle'
    },
    {
      '1': 'observed_at',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'observedAt'
    },
    {'1': 'withdrawn', '3': 5, '4': 1, '5': 8, '10': 'withdrawn'},
    {
      '1': 'withdrawn_at',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'withdrawnAt'
    },
    {'1': 'evidence_count', '3': 7, '4': 1, '5': 5, '10': 'evidenceCount'},
  ],
};

/// Descriptor for `MemoryProvenance`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List memoryProvenanceDescriptor = $convert.base64Decode(
    'ChBNZW1vcnlQcm92ZW5hbmNlEjMKBGtpbmQYASABKA4yHy50dXJpbmcudjEuTWVtb3J5UHJvdm'
    'VuYW5jZUtpbmRSBGtpbmQSKgoRc291cmNlX3Nlc3Npb25faWQYAiABKAlSD3NvdXJjZVNlc3Np'
    'b25JZBIwChRzb3VyY2Vfc2Vzc2lvbl90aXRsZRgDIAEoCVISc291cmNlU2Vzc2lvblRpdGxlEj'
    'sKC29ic2VydmVkX2F0GAQgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIKb2JzZXJ2'
    'ZWRBdBIcCgl3aXRoZHJhd24YBSABKAhSCXdpdGhkcmF3bhI9Cgx3aXRoZHJhd25fYXQYBiABKA'
    'syGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUgt3aXRoZHJhd25BdBIlCg5ldmlkZW5jZV9j'
    'b3VudBgHIAEoBVINZXZpZGVuY2VDb3VudA==');

@$core.Deprecated('Use memoryCandidateDescriptor instead')
const MemoryCandidate$json = {
  '1': 'MemoryCandidate',
  '2': [
    {'1': 'candidate_id', '3': 1, '4': 1, '5': 9, '10': 'candidateId'},
    {
      '1': 'kind',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryCandidateKind',
      '10': 'kind'
    },
    {'1': 'inbox_path', '3': 3, '4': 1, '5': 9, '10': 'inboxPath'},
    {'1': 'content', '3': 4, '4': 1, '5': 9, '10': 'content'},
    {'1': 'content_hash', '3': 5, '4': 1, '5': 9, '10': 'contentHash'},
    {
      '1': 'state',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryCandidateState',
      '10': 'state'
    },
    {
      '1': 'provenance',
      '3': 7,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.MemoryProvenance',
      '10': 'provenance'
    },
    {'1': 'promoted_note_id', '3': 8, '4': 1, '5': 9, '10': 'promotedNoteId'},
    {
      '1': 'created_at',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'updated_at',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
    {
      '1': 'decided_at',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'decidedAt'
    },
    {'1': 'parse_error', '3': 12, '4': 1, '5': 9, '10': 'parseError'},
    {
      '1': 'unavailable_reason',
      '3': 13,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryUnavailableReason',
      '10': 'unavailableReason'
    },
    {'1': 'managed', '3': 14, '4': 1, '5': 8, '10': 'managed'},
    {'1': 'untracked', '3': 15, '4': 1, '5': 8, '10': 'untracked'},
    {
      '1': 'sensitivity',
      '3': 16,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemorySensitivity',
      '10': 'sensitivity'
    },
    {
      '1': 'origin',
      '3': 17,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryCandidateOrigin',
      '10': 'origin'
    },
  ],
};

/// Descriptor for `MemoryCandidate`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List memoryCandidateDescriptor = $convert.base64Decode(
    'Cg9NZW1vcnlDYW5kaWRhdGUSIQoMY2FuZGlkYXRlX2lkGAEgASgJUgtjYW5kaWRhdGVJZBIyCg'
    'RraW5kGAIgASgOMh4udHVyaW5nLnYxLk1lbW9yeUNhbmRpZGF0ZUtpbmRSBGtpbmQSHQoKaW5i'
    'b3hfcGF0aBgDIAEoCVIJaW5ib3hQYXRoEhgKB2NvbnRlbnQYBCABKAlSB2NvbnRlbnQSIQoMY2'
    '9udGVudF9oYXNoGAUgASgJUgtjb250ZW50SGFzaBI1CgVzdGF0ZRgGIAEoDjIfLnR1cmluZy52'
    'MS5NZW1vcnlDYW5kaWRhdGVTdGF0ZVIFc3RhdGUSOwoKcHJvdmVuYW5jZRgHIAMoCzIbLnR1cm'
    'luZy52MS5NZW1vcnlQcm92ZW5hbmNlUgpwcm92ZW5hbmNlEigKEHByb21vdGVkX25vdGVfaWQY'
    'CCABKAlSDnByb21vdGVkTm90ZUlkEjkKCmNyZWF0ZWRfYXQYCSABKAsyGi5nb29nbGUucHJvdG'
    '9idWYuVGltZXN0YW1wUgljcmVhdGVkQXQSOQoKdXBkYXRlZF9hdBgKIAEoCzIaLmdvb2dsZS5w'
    'cm90b2J1Zi5UaW1lc3RhbXBSCXVwZGF0ZWRBdBI5CgpkZWNpZGVkX2F0GAsgASgLMhouZ29vZ2'
    'xlLnByb3RvYnVmLlRpbWVzdGFtcFIJZGVjaWRlZEF0Eh8KC3BhcnNlX2Vycm9yGAwgASgJUgpw'
    'YXJzZUVycm9yElEKEnVuYXZhaWxhYmxlX3JlYXNvbhgNIAEoDjIiLnR1cmluZy52MS5NZW1vcn'
    'lVbmF2YWlsYWJsZVJlYXNvblIRdW5hdmFpbGFibGVSZWFzb24SGAoHbWFuYWdlZBgOIAEoCFIH'
    'bWFuYWdlZBIcCgl1bnRyYWNrZWQYDyABKAhSCXVudHJhY2tlZBI+CgtzZW5zaXRpdml0eRgQIA'
    'EoDjIcLnR1cmluZy52MS5NZW1vcnlTZW5zaXRpdml0eVILc2Vuc2l0aXZpdHkSOAoGb3JpZ2lu'
    'GBEgASgOMiAudHVyaW5nLnYxLk1lbW9yeUNhbmRpZGF0ZU9yaWdpblIGb3JpZ2lu');

@$core.Deprecated('Use memoryNoteDescriptor instead')
const MemoryNote$json = {
  '1': 'MemoryNote',
  '2': [
    {'1': 'note_id', '3': 1, '4': 1, '5': 9, '10': 'noteId'},
    {'1': 'path', '3': 2, '4': 1, '5': 9, '10': 'path'},
    {'1': 'title', '3': 3, '4': 1, '5': 9, '10': 'title'},
    {'1': 'content', '3': 4, '4': 1, '5': 9, '10': 'content'},
    {'1': 'content_hash', '3': 5, '4': 1, '5': 9, '10': 'contentHash'},
    {
      '1': 'status',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryNoteStatus',
      '10': 'status'
    },
    {
      '1': 'tier',
      '3': 7,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryTier',
      '10': 'tier'
    },
    {
      '1': 'provenance',
      '3': 8,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.MemoryProvenance',
      '10': 'provenance'
    },
    {
      '1': 'created_at',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'updated_at',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
    {'1': 'parse_error', '3': 11, '4': 1, '5': 9, '10': 'parseError'},
    {
      '1': 'unavailable_reason',
      '3': 12,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryUnavailableReason',
      '10': 'unavailableReason'
    },
    {
      '1': 'sensitivity',
      '3': 13,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemorySensitivity',
      '10': 'sensitivity'
    },
    {
      '1': 'current_revision_id',
      '3': 14,
      '4': 1,
      '5': 9,
      '10': 'currentRevisionId'
    },
    {'1': 'revision_count', '3': 15, '4': 1, '5': 5, '10': 'revisionCount'},
    {
      '1': 'superseded_by_note_id',
      '3': 16,
      '4': 1,
      '5': 9,
      '10': 'supersededByNoteId'
    },
    {
      '1': 'superseded_at',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'supersededAt'
    },
  ],
};

/// Descriptor for `MemoryNote`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List memoryNoteDescriptor = $convert.base64Decode(
    'CgpNZW1vcnlOb3RlEhcKB25vdGVfaWQYASABKAlSBm5vdGVJZBISCgRwYXRoGAIgASgJUgRwYX'
    'RoEhQKBXRpdGxlGAMgASgJUgV0aXRsZRIYCgdjb250ZW50GAQgASgJUgdjb250ZW50EiEKDGNv'
    'bnRlbnRfaGFzaBgFIAEoCVILY29udGVudEhhc2gSMwoGc3RhdHVzGAYgASgOMhsudHVyaW5nLn'
    'YxLk1lbW9yeU5vdGVTdGF0dXNSBnN0YXR1cxIpCgR0aWVyGAcgASgOMhUudHVyaW5nLnYxLk1l'
    'bW9yeVRpZXJSBHRpZXISOwoKcHJvdmVuYW5jZRgIIAMoCzIbLnR1cmluZy52MS5NZW1vcnlQcm'
    '92ZW5hbmNlUgpwcm92ZW5hbmNlEjkKCmNyZWF0ZWRfYXQYCSABKAsyGi5nb29nbGUucHJvdG9i'
    'dWYuVGltZXN0YW1wUgljcmVhdGVkQXQSOQoKdXBkYXRlZF9hdBgKIAEoCzIaLmdvb2dsZS5wcm'
    '90b2J1Zi5UaW1lc3RhbXBSCXVwZGF0ZWRBdBIfCgtwYXJzZV9lcnJvchgLIAEoCVIKcGFyc2VF'
    'cnJvchJRChJ1bmF2YWlsYWJsZV9yZWFzb24YDCABKA4yIi50dXJpbmcudjEuTWVtb3J5VW5hdm'
    'FpbGFibGVSZWFzb25SEXVuYXZhaWxhYmxlUmVhc29uEj4KC3NlbnNpdGl2aXR5GA0gASgOMhwu'
    'dHVyaW5nLnYxLk1lbW9yeVNlbnNpdGl2aXR5UgtzZW5zaXRpdml0eRIuChNjdXJyZW50X3Jldm'
    'lzaW9uX2lkGA4gASgJUhFjdXJyZW50UmV2aXNpb25JZBIlCg5yZXZpc2lvbl9jb3VudBgPIAEo'
    'BVINcmV2aXNpb25Db3VudBIxChVzdXBlcnNlZGVkX2J5X25vdGVfaWQYECABKAlSEnN1cGVyc2'
    'VkZWRCeU5vdGVJZBI/Cg1zdXBlcnNlZGVkX2F0GBEgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRp'
    'bWVzdGFtcFIMc3VwZXJzZWRlZEF0');

@$core.Deprecated('Use memoryProfileDescriptor instead')
const MemoryProfile$json = {
  '1': 'MemoryProfile',
  '2': [
    {'1': 'content', '3': 1, '4': 1, '5': 9, '10': 'content'},
    {'1': 'content_hash', '3': 2, '4': 1, '5': 9, '10': 'contentHash'},
    {
      '1': 'status',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryNoteStatus',
      '10': 'status'
    },
    {
      '1': 'updated_at',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
    {'1': 'parse_error', '3': 5, '4': 1, '5': 9, '10': 'parseError'},
    {
      '1': 'unavailable_reason',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryUnavailableReason',
      '10': 'unavailableReason'
    },
    {'1': 'pinned_truncated', '3': 7, '4': 1, '5': 8, '10': 'pinnedTruncated'},
    {'1': 'pinned_bytes', '3': 8, '4': 1, '5': 5, '10': 'pinnedBytes'},
    {
      '1': 'sensitivity',
      '3': 9,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemorySensitivity',
      '10': 'sensitivity'
    },
  ],
};

/// Descriptor for `MemoryProfile`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List memoryProfileDescriptor = $convert.base64Decode(
    'Cg1NZW1vcnlQcm9maWxlEhgKB2NvbnRlbnQYASABKAlSB2NvbnRlbnQSIQoMY29udGVudF9oYX'
    'NoGAIgASgJUgtjb250ZW50SGFzaBIzCgZzdGF0dXMYAyABKA4yGy50dXJpbmcudjEuTWVtb3J5'
    'Tm90ZVN0YXR1c1IGc3RhdHVzEjkKCnVwZGF0ZWRfYXQYBCABKAsyGi5nb29nbGUucHJvdG9idW'
    'YuVGltZXN0YW1wUgl1cGRhdGVkQXQSHwoLcGFyc2VfZXJyb3IYBSABKAlSCnBhcnNlRXJyb3IS'
    'UQoSdW5hdmFpbGFibGVfcmVhc29uGAYgASgOMiIudHVyaW5nLnYxLk1lbW9yeVVuYXZhaWxhYm'
    'xlUmVhc29uUhF1bmF2YWlsYWJsZVJlYXNvbhIpChBwaW5uZWRfdHJ1bmNhdGVkGAcgASgIUg9w'
    'aW5uZWRUcnVuY2F0ZWQSIQoMcGlubmVkX2J5dGVzGAggASgFUgtwaW5uZWRCeXRlcxI+CgtzZW'
    '5zaXRpdml0eRgJIAEoDjIcLnR1cmluZy52MS5NZW1vcnlTZW5zaXRpdml0eVILc2Vuc2l0aXZp'
    'dHk=');

@$core.Deprecated('Use memoryPersonaDescriptor instead')
const MemoryPersona$json = {
  '1': 'MemoryPersona',
  '2': [
    {'1': 'content', '3': 1, '4': 1, '5': 9, '10': 'content'},
    {'1': 'content_hash', '3': 2, '4': 1, '5': 9, '10': 'contentHash'},
    {
      '1': 'status',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryNoteStatus',
      '10': 'status'
    },
    {
      '1': 'updated_at',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
    {'1': 'parse_error', '3': 5, '4': 1, '5': 9, '10': 'parseError'},
    {
      '1': 'unavailable_reason',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryUnavailableReason',
      '10': 'unavailableReason'
    },
    {'1': 'pinned_truncated', '3': 7, '4': 1, '5': 8, '10': 'pinnedTruncated'},
    {'1': 'pinned_bytes', '3': 8, '4': 1, '5': 5, '10': 'pinnedBytes'},
    {
      '1': 'sensitivity',
      '3': 9,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemorySensitivity',
      '10': 'sensitivity'
    },
  ],
};

/// Descriptor for `MemoryPersona`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List memoryPersonaDescriptor = $convert.base64Decode(
    'Cg1NZW1vcnlQZXJzb25hEhgKB2NvbnRlbnQYASABKAlSB2NvbnRlbnQSIQoMY29udGVudF9oYX'
    'NoGAIgASgJUgtjb250ZW50SGFzaBIzCgZzdGF0dXMYAyABKA4yGy50dXJpbmcudjEuTWVtb3J5'
    'Tm90ZVN0YXR1c1IGc3RhdHVzEjkKCnVwZGF0ZWRfYXQYBCABKAsyGi5nb29nbGUucHJvdG9idW'
    'YuVGltZXN0YW1wUgl1cGRhdGVkQXQSHwoLcGFyc2VfZXJyb3IYBSABKAlSCnBhcnNlRXJyb3IS'
    'UQoSdW5hdmFpbGFibGVfcmVhc29uGAYgASgOMiIudHVyaW5nLnYxLk1lbW9yeVVuYXZhaWxhYm'
    'xlUmVhc29uUhF1bmF2YWlsYWJsZVJlYXNvbhIpChBwaW5uZWRfdHJ1bmNhdGVkGAcgASgIUg9w'
    'aW5uZWRUcnVuY2F0ZWQSIQoMcGlubmVkX2J5dGVzGAggASgFUgtwaW5uZWRCeXRlcxI+CgtzZW'
    '5zaXRpdml0eRgJIAEoDjIcLnR1cmluZy52MS5NZW1vcnlTZW5zaXRpdml0eVILc2Vuc2l0aXZp'
    'dHk=');

@$core.Deprecated('Use memoryTierStateDescriptor instead')
const MemoryTierState$json = {
  '1': 'MemoryTierState',
  '2': [
    {
      '1': 'tier',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryTier',
      '10': 'tier'
    },
    {'1': 'enabled', '3': 2, '4': 1, '5': 8, '10': 'enabled'},
    {'1': 'note_count', '3': 3, '4': 1, '5': 5, '10': 'noteCount'},
    {
      '1': 'pending_candidate_count',
      '3': 4,
      '4': 1,
      '5': 5,
      '10': 'pendingCandidateCount'
    },
    {
      '1': 'updated_at',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
    {
      '1': 'unavailable_reason',
      '3': 6,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryUnavailableReason',
      '10': 'unavailableReason'
    },
    {'1': 'parse_error', '3': 7, '4': 1, '5': 9, '10': 'parseError'},
  ],
};

/// Descriptor for `MemoryTierState`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List memoryTierStateDescriptor = $convert.base64Decode(
    'Cg9NZW1vcnlUaWVyU3RhdGUSKQoEdGllchgBIAEoDjIVLnR1cmluZy52MS5NZW1vcnlUaWVyUg'
    'R0aWVyEhgKB2VuYWJsZWQYAiABKAhSB2VuYWJsZWQSHQoKbm90ZV9jb3VudBgDIAEoBVIJbm90'
    'ZUNvdW50EjYKF3BlbmRpbmdfY2FuZGlkYXRlX2NvdW50GAQgASgFUhVwZW5kaW5nQ2FuZGlkYX'
    'RlQ291bnQSOQoKdXBkYXRlZF9hdBgFIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3RhbXBS'
    'CXVwZGF0ZWRBdBJRChJ1bmF2YWlsYWJsZV9yZWFzb24YBiABKA4yIi50dXJpbmcudjEuTWVtb3'
    'J5VW5hdmFpbGFibGVSZWFzb25SEXVuYXZhaWxhYmxlUmVhc29uEh8KC3BhcnNlX2Vycm9yGAcg'
    'ASgJUgpwYXJzZUVycm9y');

@$core.Deprecated('Use memoryTierTogglesDescriptor instead')
const MemoryTierToggles$json = {
  '1': 'MemoryTierToggles',
  '2': [
    {'1': 'persona_enabled', '3': 1, '4': 1, '5': 8, '10': 'personaEnabled'},
    {'1': 'profile_enabled', '3': 2, '4': 1, '5': 8, '10': 'profileEnabled'},
    {'1': 'belief_enabled', '3': 3, '4': 1, '5': 8, '10': 'beliefEnabled'},
    {
      '1': 'persona_sensitivity',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemorySensitivity',
      '10': 'personaSensitivity'
    },
    {
      '1': 'profile_sensitivity',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemorySensitivity',
      '10': 'profileSensitivity'
    },
  ],
};

/// Descriptor for `MemoryTierToggles`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List memoryTierTogglesDescriptor = $convert.base64Decode(
    'ChFNZW1vcnlUaWVyVG9nZ2xlcxInCg9wZXJzb25hX2VuYWJsZWQYASABKAhSDnBlcnNvbmFFbm'
    'FibGVkEicKD3Byb2ZpbGVfZW5hYmxlZBgCIAEoCFIOcHJvZmlsZUVuYWJsZWQSJQoOYmVsaWVm'
    'X2VuYWJsZWQYAyABKAhSDWJlbGllZkVuYWJsZWQSTQoTcGVyc29uYV9zZW5zaXRpdml0eRgEIA'
    'EoDjIcLnR1cmluZy52MS5NZW1vcnlTZW5zaXRpdml0eVIScGVyc29uYVNlbnNpdGl2aXR5Ek0K'
    'E3Byb2ZpbGVfc2Vuc2l0aXZpdHkYBSABKA4yHC50dXJpbmcudjEuTWVtb3J5U2Vuc2l0aXZpdH'
    'lSEnByb2ZpbGVTZW5zaXRpdml0eQ==');

@$core.Deprecated('Use memorySettingsDescriptor instead')
const MemorySettings$json = {
  '1': 'MemorySettings',
  '2': [
    {'1': 'enabled', '3': 1, '4': 1, '5': 8, '10': 'enabled'},
    {'1': 'vault_root', '3': 2, '4': 1, '5': 9, '10': 'vaultRoot'},
    {'1': 'vault_writable', '3': 3, '4': 1, '5': 8, '10': 'vaultWritable'},
    {
      '1': 'unavailable_reason',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryUnavailableReason',
      '10': 'unavailableReason'
    },
    {'1': 'parse_error', '3': 5, '4': 1, '5': 9, '10': 'parseError'},
    {
      '1': 'tier_toggles',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.MemoryTierToggles',
      '10': 'tierToggles'
    },
    {
      '1': 'auto_extract_enabled',
      '3': 7,
      '4': 1,
      '5': 8,
      '10': 'autoExtractEnabled'
    },
  ],
};

/// Descriptor for `MemorySettings`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List memorySettingsDescriptor = $convert.base64Decode(
    'Cg5NZW1vcnlTZXR0aW5ncxIYCgdlbmFibGVkGAEgASgIUgdlbmFibGVkEh0KCnZhdWx0X3Jvb3'
    'QYAiABKAlSCXZhdWx0Um9vdBIlCg52YXVsdF93cml0YWJsZRgDIAEoCFINdmF1bHRXcml0YWJs'
    'ZRJRChJ1bmF2YWlsYWJsZV9yZWFzb24YBCABKA4yIi50dXJpbmcudjEuTWVtb3J5VW5hdmFpbG'
    'FibGVSZWFzb25SEXVuYXZhaWxhYmxlUmVhc29uEh8KC3BhcnNlX2Vycm9yGAUgASgJUgpwYXJz'
    'ZUVycm9yEj8KDHRpZXJfdG9nZ2xlcxgGIAEoCzIcLnR1cmluZy52MS5NZW1vcnlUaWVyVG9nZ2'
    'xlc1ILdGllclRvZ2dsZXMSMAoUYXV0b19leHRyYWN0X2VuYWJsZWQYByABKAhSEmF1dG9FeHRy'
    'YWN0RW5hYmxlZA==');

@$core.Deprecated('Use listMemoryStateRequestDescriptor instead')
const ListMemoryStateRequest$json = {
  '1': 'ListMemoryStateRequest',
};

/// Descriptor for `ListMemoryStateRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listMemoryStateRequestDescriptor =
    $convert.base64Decode('ChZMaXN0TWVtb3J5U3RhdGVSZXF1ZXN0');

@$core.Deprecated('Use listMemoryStateResponseDescriptor instead')
const ListMemoryStateResponse$json = {
  '1': 'ListMemoryStateResponse',
  '2': [
    {
      '1': 'settings',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.MemorySettings',
      '10': 'settings'
    },
    {
      '1': 'tiers',
      '3': 2,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.MemoryTierState',
      '10': 'tiers'
    },
    {
      '1': 'notes',
      '3': 3,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.MemoryNote',
      '10': 'notes'
    },
    {
      '1': 'candidates',
      '3': 4,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.MemoryCandidate',
      '10': 'candidates'
    },
    {
      '1': 'profile',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.MemoryProfile',
      '10': 'profile'
    },
    {
      '1': 'persona',
      '3': 6,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.MemoryPersona',
      '10': 'persona'
    },
  ],
};

/// Descriptor for `ListMemoryStateResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listMemoryStateResponseDescriptor = $convert.base64Decode(
    'ChdMaXN0TWVtb3J5U3RhdGVSZXNwb25zZRI1CghzZXR0aW5ncxgBIAEoCzIZLnR1cmluZy52MS'
    '5NZW1vcnlTZXR0aW5nc1IIc2V0dGluZ3MSMAoFdGllcnMYAiADKAsyGi50dXJpbmcudjEuTWVt'
    'b3J5VGllclN0YXRlUgV0aWVycxIrCgVub3RlcxgDIAMoCzIVLnR1cmluZy52MS5NZW1vcnlOb3'
    'RlUgVub3RlcxI6CgpjYW5kaWRhdGVzGAQgAygLMhoudHVyaW5nLnYxLk1lbW9yeUNhbmRpZGF0'
    'ZVIKY2FuZGlkYXRlcxIyCgdwcm9maWxlGAUgASgLMhgudHVyaW5nLnYxLk1lbW9yeVByb2ZpbG'
    'VSB3Byb2ZpbGUSMgoHcGVyc29uYRgGIAEoCzIYLnR1cmluZy52MS5NZW1vcnlQZXJzb25hUgdw'
    'ZXJzb25h');

@$core.Deprecated('Use getMemorySettingsRequestDescriptor instead')
const GetMemorySettingsRequest$json = {
  '1': 'GetMemorySettingsRequest',
};

/// Descriptor for `GetMemorySettingsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getMemorySettingsRequestDescriptor =
    $convert.base64Decode('ChhHZXRNZW1vcnlTZXR0aW5nc1JlcXVlc3Q=');

@$core.Deprecated('Use setMemoryEnabledRequestDescriptor instead')
const SetMemoryEnabledRequest$json = {
  '1': 'SetMemoryEnabledRequest',
  '2': [
    {'1': 'enabled', '3': 1, '4': 1, '5': 8, '10': 'enabled'},
    {
      '1': 'tier',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryTier',
      '10': 'tier'
    },
  ],
};

/// Descriptor for `SetMemoryEnabledRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setMemoryEnabledRequestDescriptor =
    $convert.base64Decode(
        'ChdTZXRNZW1vcnlFbmFibGVkUmVxdWVzdBIYCgdlbmFibGVkGAEgASgIUgdlbmFibGVkEikKBH'
        'RpZXIYAiABKA4yFS50dXJpbmcudjEuTWVtb3J5VGllclIEdGllcg==');

@$core.Deprecated('Use listMemoryCandidatesRequestDescriptor instead')
const ListMemoryCandidatesRequest$json = {
  '1': 'ListMemoryCandidatesRequest',
  '2': [
    {
      '1': 'state',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryCandidateState',
      '10': 'state'
    },
    {
      '1': 'kind',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryCandidateKind',
      '10': 'kind'
    },
  ],
};

/// Descriptor for `ListMemoryCandidatesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listMemoryCandidatesRequestDescriptor =
    $convert.base64Decode(
        'ChtMaXN0TWVtb3J5Q2FuZGlkYXRlc1JlcXVlc3QSNQoFc3RhdGUYASABKA4yHy50dXJpbmcudj'
        'EuTWVtb3J5Q2FuZGlkYXRlU3RhdGVSBXN0YXRlEjIKBGtpbmQYAiABKA4yHi50dXJpbmcudjEu'
        'TWVtb3J5Q2FuZGlkYXRlS2luZFIEa2luZA==');

@$core.Deprecated('Use listMemoryCandidatesResponseDescriptor instead')
const ListMemoryCandidatesResponse$json = {
  '1': 'ListMemoryCandidatesResponse',
  '2': [
    {
      '1': 'candidates',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.MemoryCandidate',
      '10': 'candidates'
    },
    {
      '1': 'unavailable_reason',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryUnavailableReason',
      '10': 'unavailableReason'
    },
  ],
};

/// Descriptor for `ListMemoryCandidatesResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listMemoryCandidatesResponseDescriptor = $convert.base64Decode(
    'ChxMaXN0TWVtb3J5Q2FuZGlkYXRlc1Jlc3BvbnNlEjoKCmNhbmRpZGF0ZXMYASADKAsyGi50dX'
    'JpbmcudjEuTWVtb3J5Q2FuZGlkYXRlUgpjYW5kaWRhdGVzElEKEnVuYXZhaWxhYmxlX3JlYXNv'
    'bhgCIAEoDjIiLnR1cmluZy52MS5NZW1vcnlVbmF2YWlsYWJsZVJlYXNvblIRdW5hdmFpbGFibG'
    'VSZWFzb24=');

@$core.Deprecated('Use getMemoryCandidateRequestDescriptor instead')
const GetMemoryCandidateRequest$json = {
  '1': 'GetMemoryCandidateRequest',
  '2': [
    {'1': 'candidate_id', '3': 1, '4': 1, '5': 9, '10': 'candidateId'},
  ],
};

/// Descriptor for `GetMemoryCandidateRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getMemoryCandidateRequestDescriptor =
    $convert.base64Decode(
        'ChlHZXRNZW1vcnlDYW5kaWRhdGVSZXF1ZXN0EiEKDGNhbmRpZGF0ZV9pZBgBIAEoCVILY2FuZG'
        'lkYXRlSWQ=');

@$core.Deprecated('Use promoteMemoryCandidateRequestDescriptor instead')
const PromoteMemoryCandidateRequest$json = {
  '1': 'PromoteMemoryCandidateRequest',
  '2': [
    {'1': 'candidate_id', '3': 1, '4': 1, '5': 9, '10': 'candidateId'},
    {
      '1': 'expected_content_hash',
      '3': 2,
      '4': 1,
      '5': 9,
      '8': {'3': true},
      '10': 'expectedContentHash',
    },
    {'1': 'edited_content', '3': 3, '4': 1, '5': 9, '10': 'editedContent'},
    {
      '1': 'target_tier',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryTier',
      '10': 'targetTier'
    },
    {
      '1': 'expected_candidate_hash',
      '3': 5,
      '4': 1,
      '5': 9,
      '10': 'expectedCandidateHash'
    },
  ],
};

/// Descriptor for `PromoteMemoryCandidateRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List promoteMemoryCandidateRequestDescriptor = $convert.base64Decode(
    'Ch1Qcm9tb3RlTWVtb3J5Q2FuZGlkYXRlUmVxdWVzdBIhCgxjYW5kaWRhdGVfaWQYASABKAlSC2'
    'NhbmRpZGF0ZUlkEjYKFWV4cGVjdGVkX2NvbnRlbnRfaGFzaBgCIAEoCUICGAFSE2V4cGVjdGVk'
    'Q29udGVudEhhc2gSJQoOZWRpdGVkX2NvbnRlbnQYAyABKAlSDWVkaXRlZENvbnRlbnQSNgoLdG'
    'FyZ2V0X3RpZXIYBCABKA4yFS50dXJpbmcudjEuTWVtb3J5VGllclIKdGFyZ2V0VGllchI2Chdl'
    'eHBlY3RlZF9jYW5kaWRhdGVfaGFzaBgFIAEoCVIVZXhwZWN0ZWRDYW5kaWRhdGVIYXNo');

@$core.Deprecated('Use promoteMemoryCandidateResponseDescriptor instead')
const PromoteMemoryCandidateResponse$json = {
  '1': 'PromoteMemoryCandidateResponse',
  '2': [
    {
      '1': 'candidate',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.MemoryCandidate',
      '10': 'candidate'
    },
    {
      '1': 'note',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.MemoryNote',
      '10': 'note'
    },
  ],
};

/// Descriptor for `PromoteMemoryCandidateResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List promoteMemoryCandidateResponseDescriptor =
    $convert.base64Decode(
        'Ch5Qcm9tb3RlTWVtb3J5Q2FuZGlkYXRlUmVzcG9uc2USOAoJY2FuZGlkYXRlGAEgASgLMhoudH'
        'VyaW5nLnYxLk1lbW9yeUNhbmRpZGF0ZVIJY2FuZGlkYXRlEikKBG5vdGUYAiABKAsyFS50dXJp'
        'bmcudjEuTWVtb3J5Tm90ZVIEbm90ZQ==');

@$core.Deprecated('Use rejectMemoryCandidateRequestDescriptor instead')
const RejectMemoryCandidateRequest$json = {
  '1': 'RejectMemoryCandidateRequest',
  '2': [
    {'1': 'candidate_id', '3': 1, '4': 1, '5': 9, '10': 'candidateId'},
    {
      '1': 'expected_content_hash',
      '3': 2,
      '4': 1,
      '5': 9,
      '8': {'3': true},
      '10': 'expectedContentHash',
    },
    {'1': 'reason', '3': 3, '4': 1, '5': 9, '10': 'reason'},
    {
      '1': 'expected_candidate_hash',
      '3': 4,
      '4': 1,
      '5': 9,
      '10': 'expectedCandidateHash'
    },
  ],
};

/// Descriptor for `RejectMemoryCandidateRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rejectMemoryCandidateRequestDescriptor = $convert.base64Decode(
    'ChxSZWplY3RNZW1vcnlDYW5kaWRhdGVSZXF1ZXN0EiEKDGNhbmRpZGF0ZV9pZBgBIAEoCVILY2'
    'FuZGlkYXRlSWQSNgoVZXhwZWN0ZWRfY29udGVudF9oYXNoGAIgASgJQgIYAVITZXhwZWN0ZWRD'
    'b250ZW50SGFzaBIWCgZyZWFzb24YAyABKAlSBnJlYXNvbhI2ChdleHBlY3RlZF9jYW5kaWRhdG'
    'VfaGFzaBgEIAEoCVIVZXhwZWN0ZWRDYW5kaWRhdGVIYXNo');

@$core.Deprecated('Use rejectMemoryCandidateResponseDescriptor instead')
const RejectMemoryCandidateResponse$json = {
  '1': 'RejectMemoryCandidateResponse',
  '2': [
    {
      '1': 'candidate',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.MemoryCandidate',
      '10': 'candidate'
    },
  ],
};

/// Descriptor for `RejectMemoryCandidateResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List rejectMemoryCandidateResponseDescriptor =
    $convert.base64Decode(
        'Ch1SZWplY3RNZW1vcnlDYW5kaWRhdGVSZXNwb25zZRI4CgljYW5kaWRhdGUYASABKAsyGi50dX'
        'JpbmcudjEuTWVtb3J5Q2FuZGlkYXRlUgljYW5kaWRhdGU=');

@$core.Deprecated('Use getMemoryProfileRequestDescriptor instead')
const GetMemoryProfileRequest$json = {
  '1': 'GetMemoryProfileRequest',
};

/// Descriptor for `GetMemoryProfileRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getMemoryProfileRequestDescriptor =
    $convert.base64Decode('ChdHZXRNZW1vcnlQcm9maWxlUmVxdWVzdA==');

@$core.Deprecated('Use applyMemoryProfileRequestDescriptor instead')
const ApplyMemoryProfileRequest$json = {
  '1': 'ApplyMemoryProfileRequest',
  '2': [
    {'1': 'content', '3': 1, '4': 1, '5': 9, '10': 'content'},
    {
      '1': 'expected_content_hash',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'expectedContentHash'
    },
    {'1': 'candidate_id', '3': 3, '4': 1, '5': 9, '10': 'candidateId'},
    {
      '1': 'expected_candidate_hash',
      '3': 4,
      '4': 1,
      '5': 9,
      '10': 'expectedCandidateHash'
    },
  ],
};

/// Descriptor for `ApplyMemoryProfileRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List applyMemoryProfileRequestDescriptor = $convert.base64Decode(
    'ChlBcHBseU1lbW9yeVByb2ZpbGVSZXF1ZXN0EhgKB2NvbnRlbnQYASABKAlSB2NvbnRlbnQSMg'
    'oVZXhwZWN0ZWRfY29udGVudF9oYXNoGAIgASgJUhNleHBlY3RlZENvbnRlbnRIYXNoEiEKDGNh'
    'bmRpZGF0ZV9pZBgDIAEoCVILY2FuZGlkYXRlSWQSNgoXZXhwZWN0ZWRfY2FuZGlkYXRlX2hhc2'
    'gYBCABKAlSFWV4cGVjdGVkQ2FuZGlkYXRlSGFzaA==');

@$core.Deprecated('Use applyMemoryProfileResponseDescriptor instead')
const ApplyMemoryProfileResponse$json = {
  '1': 'ApplyMemoryProfileResponse',
  '2': [
    {
      '1': 'profile',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.MemoryProfile',
      '10': 'profile'
    },
    {'1': 'cleanup_pending', '3': 2, '4': 1, '5': 8, '10': 'cleanupPending'},
  ],
};

/// Descriptor for `ApplyMemoryProfileResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List applyMemoryProfileResponseDescriptor =
    $convert.base64Decode(
        'ChpBcHBseU1lbW9yeVByb2ZpbGVSZXNwb25zZRIyCgdwcm9maWxlGAEgASgLMhgudHVyaW5nLn'
        'YxLk1lbW9yeVByb2ZpbGVSB3Byb2ZpbGUSJwoPY2xlYW51cF9wZW5kaW5nGAIgASgIUg5jbGVh'
        'bnVwUGVuZGluZw==');

@$core.Deprecated('Use getMemoryPersonaRequestDescriptor instead')
const GetMemoryPersonaRequest$json = {
  '1': 'GetMemoryPersonaRequest',
};

/// Descriptor for `GetMemoryPersonaRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getMemoryPersonaRequestDescriptor =
    $convert.base64Decode('ChdHZXRNZW1vcnlQZXJzb25hUmVxdWVzdA==');

@$core.Deprecated('Use saveMemoryPersonaRequestDescriptor instead')
const SaveMemoryPersonaRequest$json = {
  '1': 'SaveMemoryPersonaRequest',
  '2': [
    {'1': 'content', '3': 1, '4': 1, '5': 9, '10': 'content'},
    {
      '1': 'expected_content_hash',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'expectedContentHash'
    },
  ],
};

/// Descriptor for `SaveMemoryPersonaRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List saveMemoryPersonaRequestDescriptor =
    $convert.base64Decode(
        'ChhTYXZlTWVtb3J5UGVyc29uYVJlcXVlc3QSGAoHY29udGVudBgBIAEoCVIHY29udGVudBIyCh'
        'VleHBlY3RlZF9jb250ZW50X2hhc2gYAiABKAlSE2V4cGVjdGVkQ29udGVudEhhc2g=');

@$core.Deprecated('Use saveMemoryPersonaResponseDescriptor instead')
const SaveMemoryPersonaResponse$json = {
  '1': 'SaveMemoryPersonaResponse',
  '2': [
    {
      '1': 'persona',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.MemoryPersona',
      '10': 'persona'
    },
  ],
};

/// Descriptor for `SaveMemoryPersonaResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List saveMemoryPersonaResponseDescriptor =
    $convert.base64Decode(
        'ChlTYXZlTWVtb3J5UGVyc29uYVJlc3BvbnNlEjIKB3BlcnNvbmEYASABKAsyGC50dXJpbmcudj'
        'EuTWVtb3J5UGVyc29uYVIHcGVyc29uYQ==');

@$core.Deprecated('Use saveMemoryProfileRequestDescriptor instead')
const SaveMemoryProfileRequest$json = {
  '1': 'SaveMemoryProfileRequest',
  '2': [
    {'1': 'content', '3': 1, '4': 1, '5': 9, '10': 'content'},
    {
      '1': 'expected_content_hash',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'expectedContentHash'
    },
  ],
};

/// Descriptor for `SaveMemoryProfileRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List saveMemoryProfileRequestDescriptor =
    $convert.base64Decode(
        'ChhTYXZlTWVtb3J5UHJvZmlsZVJlcXVlc3QSGAoHY29udGVudBgBIAEoCVIHY29udGVudBIyCh'
        'VleHBlY3RlZF9jb250ZW50X2hhc2gYAiABKAlSE2V4cGVjdGVkQ29udGVudEhhc2g=');

@$core.Deprecated('Use saveMemoryProfileResponseDescriptor instead')
const SaveMemoryProfileResponse$json = {
  '1': 'SaveMemoryProfileResponse',
  '2': [
    {
      '1': 'profile',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.MemoryProfile',
      '10': 'profile'
    },
  ],
};

/// Descriptor for `SaveMemoryProfileResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List saveMemoryProfileResponseDescriptor =
    $convert.base64Decode(
        'ChlTYXZlTWVtb3J5UHJvZmlsZVJlc3BvbnNlEjIKB3Byb2ZpbGUYASABKAsyGC50dXJpbmcudj'
        'EuTWVtb3J5UHJvZmlsZVIHcHJvZmlsZQ==');

@$core.Deprecated('Use memoryToolDescriptorDescriptor instead')
const MemoryToolDescriptor$json = {
  '1': 'MemoryToolDescriptor',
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

/// Descriptor for `MemoryToolDescriptor`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List memoryToolDescriptorDescriptor = $convert.base64Decode(
    'ChRNZW1vcnlUb29sRGVzY3JpcHRvchIbCgl0b29sX25hbWUYASABKAlSCHRvb2xOYW1lEi0KBn'
    'BvbGljeRgCIAEoDjIVLnR1cmluZy52MS5Ub29sUG9saWN5UgZwb2xpY3kSLwoGc2NoZW1hGAMg'
    'ASgLMhcuZ29vZ2xlLnByb3RvYnVmLlN0cnVjdFIGc2NoZW1hEhgKB2VuYWJsZWQYBCABKAhSB2'
    'VuYWJsZWQSIAoLZGVzY3JpcHRpb24YBSABKAlSC2Rlc2NyaXB0aW9u');

@$core.Deprecated('Use listMemoryToolsRequestDescriptor instead')
const ListMemoryToolsRequest$json = {
  '1': 'ListMemoryToolsRequest',
};

/// Descriptor for `ListMemoryToolsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listMemoryToolsRequestDescriptor =
    $convert.base64Decode('ChZMaXN0TWVtb3J5VG9vbHNSZXF1ZXN0');

@$core.Deprecated('Use listMemoryToolsResponseDescriptor instead')
const ListMemoryToolsResponse$json = {
  '1': 'ListMemoryToolsResponse',
  '2': [
    {
      '1': 'tools',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.MemoryToolDescriptor',
      '10': 'tools'
    },
  ],
};

/// Descriptor for `ListMemoryToolsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listMemoryToolsResponseDescriptor =
    $convert.base64Decode(
        'ChdMaXN0TWVtb3J5VG9vbHNSZXNwb25zZRI1CgV0b29scxgBIAMoCzIfLnR1cmluZy52MS5NZW'
        '1vcnlUb29sRGVzY3JpcHRvclIFdG9vbHM=');

@$core.Deprecated('Use callMemoryToolRequestDescriptor instead')
const CallMemoryToolRequest$json = {
  '1': 'CallMemoryToolRequest',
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

/// Descriptor for `CallMemoryToolRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List callMemoryToolRequestDescriptor = $convert.base64Decode(
    'ChVDYWxsTWVtb3J5VG9vbFJlcXVlc3QSFQoGcnVuX2lkGAEgASgJUgVydW5JZBIfCgthcHByb3'
    'ZhbF9pZBgCIAEoCVIKYXBwcm92YWxJZBIbCgl0b29sX25hbWUYAyABKAlSCHRvb2xOYW1lEisK'
    'BGFyZ3MYBCABKAsyFy5nb29nbGUucHJvdG9idWYuU3RydWN0UgRhcmdz');

@$core.Deprecated('Use callMemoryToolResponseDescriptor instead')
const CallMemoryToolResponse$json = {
  '1': 'CallMemoryToolResponse',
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

/// Descriptor for `CallMemoryToolResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List callMemoryToolResponseDescriptor =
    $convert.base64Decode(
        'ChZDYWxsTWVtb3J5VG9vbFJlc3BvbnNlEi8KBnJlc3VsdBgBIAEoCzIXLmdvb2dsZS5wcm90b2'
        'J1Zi5TdHJ1Y3RSBnJlc3VsdA==');

@$core.Deprecated('Use sessionMemorySettingsDescriptor instead')
const SessionMemorySettings$json = {
  '1': 'SessionMemorySettings',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {
      '1': 'control',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.MemoryControl',
      '10': 'control'
    },
    {
      '1': 'updated_at',
      '3': 3,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
  ],
};

/// Descriptor for `SessionMemorySettings`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List sessionMemorySettingsDescriptor = $convert.base64Decode(
    'ChVTZXNzaW9uTWVtb3J5U2V0dGluZ3MSHQoKc2Vzc2lvbl9pZBgBIAEoCVIJc2Vzc2lvbklkEj'
    'IKB2NvbnRyb2wYAiABKAsyGC50dXJpbmcudjEuTWVtb3J5Q29udHJvbFIHY29udHJvbBI5Cgp1'
    'cGRhdGVkX2F0GAMgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJdXBkYXRlZEF0');

@$core.Deprecated('Use getSessionMemorySettingsRequestDescriptor instead')
const GetSessionMemorySettingsRequest$json = {
  '1': 'GetSessionMemorySettingsRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
  ],
};

/// Descriptor for `GetSessionMemorySettingsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getSessionMemorySettingsRequestDescriptor =
    $convert.base64Decode(
        'Ch9HZXRTZXNzaW9uTWVtb3J5U2V0dGluZ3NSZXF1ZXN0Eh0KCnNlc3Npb25faWQYASABKAlSCX'
        'Nlc3Npb25JZA==');

@$core.Deprecated('Use setSessionMemorySettingsRequestDescriptor instead')
const SetSessionMemorySettingsRequest$json = {
  '1': 'SetSessionMemorySettingsRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {
      '1': 'control',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.MemoryControl',
      '10': 'control'
    },
  ],
};

/// Descriptor for `SetSessionMemorySettingsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setSessionMemorySettingsRequestDescriptor =
    $convert.base64Decode(
        'Ch9TZXRTZXNzaW9uTWVtb3J5U2V0dGluZ3NSZXF1ZXN0Eh0KCnNlc3Npb25faWQYASABKAlSCX'
        'Nlc3Npb25JZBIyCgdjb250cm9sGAIgASgLMhgudHVyaW5nLnYxLk1lbW9yeUNvbnRyb2xSB2Nv'
        'bnRyb2w=');

@$core.Deprecated('Use setMemoryNoteSensitivityRequestDescriptor instead')
const SetMemoryNoteSensitivityRequest$json = {
  '1': 'SetMemoryNoteSensitivityRequest',
  '2': [
    {'1': 'note_id', '3': 1, '4': 1, '5': 9, '10': 'noteId'},
    {
      '1': 'sensitivity',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemorySensitivity',
      '10': 'sensitivity'
    },
  ],
};

/// Descriptor for `SetMemoryNoteSensitivityRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setMemoryNoteSensitivityRequestDescriptor =
    $convert.base64Decode(
        'Ch9TZXRNZW1vcnlOb3RlU2Vuc2l0aXZpdHlSZXF1ZXN0EhcKB25vdGVfaWQYASABKAlSBm5vdG'
        'VJZBI+CgtzZW5zaXRpdml0eRgCIAEoDjIcLnR1cmluZy52MS5NZW1vcnlTZW5zaXRpdml0eVIL'
        'c2Vuc2l0aXZpdHk=');

@$core.Deprecated('Use setMemoryTierSensitivityRequestDescriptor instead')
const SetMemoryTierSensitivityRequest$json = {
  '1': 'SetMemoryTierSensitivityRequest',
  '2': [
    {
      '1': 'tier',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryTier',
      '10': 'tier'
    },
    {
      '1': 'sensitivity',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemorySensitivity',
      '10': 'sensitivity'
    },
  ],
};

/// Descriptor for `SetMemoryTierSensitivityRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setMemoryTierSensitivityRequestDescriptor =
    $convert.base64Decode(
        'Ch9TZXRNZW1vcnlUaWVyU2Vuc2l0aXZpdHlSZXF1ZXN0EikKBHRpZXIYASABKA4yFS50dXJpbm'
        'cudjEuTWVtb3J5VGllclIEdGllchI+CgtzZW5zaXRpdml0eRgCIAEoDjIcLnR1cmluZy52MS5N'
        'ZW1vcnlTZW5zaXRpdml0eVILc2Vuc2l0aXZpdHk=');

@$core.Deprecated('Use memorySensitivityOverrideDescriptor instead')
const MemorySensitivityOverride$json = {
  '1': 'MemorySensitivityOverride',
  '2': [
    {'1': 'override_id', '3': 1, '4': 1, '5': 9, '10': 'overrideId'},
    {
      '1': 'target_kind',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemorySensitivityTargetKind',
      '10': 'targetKind'
    },
    {'1': 'target_id', '3': 3, '4': 1, '5': 9, '10': 'targetId'},
    {
      '1': 'destination_kind',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemorySensitivityDestinationKind',
      '10': 'destinationKind'
    },
    {'1': 'destination', '3': 5, '4': 1, '5': 9, '10': 'destination'},
    {'1': 'allowed', '3': 6, '4': 1, '5': 8, '10': 'allowed'},
    {
      '1': 'created_at',
      '3': 7,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'updated_at',
      '3': 8,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
  ],
};

/// Descriptor for `MemorySensitivityOverride`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List memorySensitivityOverrideDescriptor = $convert.base64Decode(
    'ChlNZW1vcnlTZW5zaXRpdml0eU92ZXJyaWRlEh8KC292ZXJyaWRlX2lkGAEgASgJUgpvdmVycm'
    'lkZUlkEkcKC3RhcmdldF9raW5kGAIgASgOMiYudHVyaW5nLnYxLk1lbW9yeVNlbnNpdGl2aXR5'
    'VGFyZ2V0S2luZFIKdGFyZ2V0S2luZBIbCgl0YXJnZXRfaWQYAyABKAlSCHRhcmdldElkElYKEG'
    'Rlc3RpbmF0aW9uX2tpbmQYBCABKA4yKy50dXJpbmcudjEuTWVtb3J5U2Vuc2l0aXZpdHlEZXN0'
    'aW5hdGlvbktpbmRSD2Rlc3RpbmF0aW9uS2luZBIgCgtkZXN0aW5hdGlvbhgFIAEoCVILZGVzdG'
    'luYXRpb24SGAoHYWxsb3dlZBgGIAEoCFIHYWxsb3dlZBI5CgpjcmVhdGVkX2F0GAcgASgLMhou'
    'Z29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJY3JlYXRlZEF0EjkKCnVwZGF0ZWRfYXQYCCABKA'
    'syGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUgl1cGRhdGVkQXQ=');

@$core.Deprecated('Use listMemorySensitivityOverridesRequestDescriptor instead')
const ListMemorySensitivityOverridesRequest$json = {
  '1': 'ListMemorySensitivityOverridesRequest',
  '2': [
    {
      '1': 'target_kind',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemorySensitivityTargetKind',
      '10': 'targetKind'
    },
    {'1': 'target_id', '3': 2, '4': 1, '5': 9, '10': 'targetId'},
    {
      '1': 'destination_kind',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemorySensitivityDestinationKind',
      '10': 'destinationKind'
    },
    {'1': 'destination', '3': 4, '4': 1, '5': 9, '10': 'destination'},
  ],
};

/// Descriptor for `ListMemorySensitivityOverridesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listMemorySensitivityOverridesRequestDescriptor =
    $convert.base64Decode(
        'CiVMaXN0TWVtb3J5U2Vuc2l0aXZpdHlPdmVycmlkZXNSZXF1ZXN0EkcKC3RhcmdldF9raW5kGA'
        'EgASgOMiYudHVyaW5nLnYxLk1lbW9yeVNlbnNpdGl2aXR5VGFyZ2V0S2luZFIKdGFyZ2V0S2lu'
        'ZBIbCgl0YXJnZXRfaWQYAiABKAlSCHRhcmdldElkElYKEGRlc3RpbmF0aW9uX2tpbmQYAyABKA'
        '4yKy50dXJpbmcudjEuTWVtb3J5U2Vuc2l0aXZpdHlEZXN0aW5hdGlvbktpbmRSD2Rlc3RpbmF0'
        'aW9uS2luZBIgCgtkZXN0aW5hdGlvbhgEIAEoCVILZGVzdGluYXRpb24=');

@$core
    .Deprecated('Use listMemorySensitivityOverridesResponseDescriptor instead')
const ListMemorySensitivityOverridesResponse$json = {
  '1': 'ListMemorySensitivityOverridesResponse',
  '2': [
    {
      '1': 'overrides',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.MemorySensitivityOverride',
      '10': 'overrides'
    },
  ],
};

/// Descriptor for `ListMemorySensitivityOverridesResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listMemorySensitivityOverridesResponseDescriptor =
    $convert.base64Decode(
        'CiZMaXN0TWVtb3J5U2Vuc2l0aXZpdHlPdmVycmlkZXNSZXNwb25zZRJCCglvdmVycmlkZXMYAS'
        'ADKAsyJC50dXJpbmcudjEuTWVtb3J5U2Vuc2l0aXZpdHlPdmVycmlkZVIJb3ZlcnJpZGVz');

@$core.Deprecated('Use setMemorySensitivityOverrideRequestDescriptor instead')
const SetMemorySensitivityOverrideRequest$json = {
  '1': 'SetMemorySensitivityOverrideRequest',
  '2': [
    {
      '1': 'target_kind',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemorySensitivityTargetKind',
      '10': 'targetKind'
    },
    {'1': 'target_id', '3': 2, '4': 1, '5': 9, '10': 'targetId'},
    {
      '1': 'destination_kind',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemorySensitivityDestinationKind',
      '10': 'destinationKind'
    },
    {'1': 'destination', '3': 4, '4': 1, '5': 9, '10': 'destination'},
    {'1': 'allowed', '3': 5, '4': 1, '5': 8, '10': 'allowed'},
  ],
};

/// Descriptor for `SetMemorySensitivityOverrideRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setMemorySensitivityOverrideRequestDescriptor = $convert.base64Decode(
    'CiNTZXRNZW1vcnlTZW5zaXRpdml0eU92ZXJyaWRlUmVxdWVzdBJHCgt0YXJnZXRfa2luZBgBIA'
    'EoDjImLnR1cmluZy52MS5NZW1vcnlTZW5zaXRpdml0eVRhcmdldEtpbmRSCnRhcmdldEtpbmQS'
    'GwoJdGFyZ2V0X2lkGAIgASgJUgh0YXJnZXRJZBJWChBkZXN0aW5hdGlvbl9raW5kGAMgASgOMi'
    'sudHVyaW5nLnYxLk1lbW9yeVNlbnNpdGl2aXR5RGVzdGluYXRpb25LaW5kUg9kZXN0aW5hdGlv'
    'bktpbmQSIAoLZGVzdGluYXRpb24YBCABKAlSC2Rlc3RpbmF0aW9uEhgKB2FsbG93ZWQYBSABKA'
    'hSB2FsbG93ZWQ=');

@$core
    .Deprecated('Use deleteMemorySensitivityOverrideRequestDescriptor instead')
const DeleteMemorySensitivityOverrideRequest$json = {
  '1': 'DeleteMemorySensitivityOverrideRequest',
  '2': [
    {'1': 'override_id', '3': 1, '4': 1, '5': 9, '10': 'overrideId'},
  ],
};

/// Descriptor for `DeleteMemorySensitivityOverrideRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteMemorySensitivityOverrideRequestDescriptor =
    $convert.base64Decode(
        'CiZEZWxldGVNZW1vcnlTZW5zaXRpdml0eU92ZXJyaWRlUmVxdWVzdBIfCgtvdmVycmlkZV9pZB'
        'gBIAEoCVIKb3ZlcnJpZGVJZA==');

@$core
    .Deprecated('Use deleteMemorySensitivityOverrideResponseDescriptor instead')
const DeleteMemorySensitivityOverrideResponse$json = {
  '1': 'DeleteMemorySensitivityOverrideResponse',
  '2': [
    {'1': 'deleted', '3': 1, '4': 1, '5': 8, '10': 'deleted'},
  ],
};

/// Descriptor for `DeleteMemorySensitivityOverrideResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteMemorySensitivityOverrideResponseDescriptor =
    $convert.base64Decode(
        'CidEZWxldGVNZW1vcnlTZW5zaXRpdml0eU92ZXJyaWRlUmVzcG9uc2USGAoHZGVsZXRlZBgBIA'
        'EoCFIHZGVsZXRlZA==');

@$core.Deprecated('Use setMemoryAutoExtractEnabledRequestDescriptor instead')
const SetMemoryAutoExtractEnabledRequest$json = {
  '1': 'SetMemoryAutoExtractEnabledRequest',
  '2': [
    {'1': 'enabled', '3': 1, '4': 1, '5': 8, '10': 'enabled'},
  ],
};

/// Descriptor for `SetMemoryAutoExtractEnabledRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setMemoryAutoExtractEnabledRequestDescriptor =
    $convert.base64Decode(
        'CiJTZXRNZW1vcnlBdXRvRXh0cmFjdEVuYWJsZWRSZXF1ZXN0EhgKB2VuYWJsZWQYASABKAhSB2'
        'VuYWJsZWQ=');

@$core.Deprecated('Use memoryNoteRevisionDescriptor instead')
const MemoryNoteRevision$json = {
  '1': 'MemoryNoteRevision',
  '2': [
    {'1': 'revision_id', '3': 1, '4': 1, '5': 9, '10': 'revisionId'},
    {'1': 'note_id', '3': 2, '4': 1, '5': 9, '10': 'noteId'},
    {'1': 'revision_number', '3': 3, '4': 1, '5': 5, '10': 'revisionNumber'},
    {
      '1': 'action',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryNoteRevisionAction',
      '10': 'action'
    },
    {'1': 'actor_type', '3': 5, '4': 1, '5': 9, '10': 'actorType'},
    {'1': 'preimage_hash', '3': 6, '4': 1, '5': 9, '10': 'preimageHash'},
    {'1': 'postimage_hash', '3': 7, '4': 1, '5': 9, '10': 'postimageHash'},
    {'1': 'content', '3': 8, '4': 1, '5': 9, '10': 'content'},
    {
      '1': 'parent_revision_id',
      '3': 9,
      '4': 1,
      '5': 9,
      '10': 'parentRevisionId'
    },
    {
      '1': 'supersedes_note_id',
      '3': 10,
      '4': 1,
      '5': 9,
      '10': 'supersedesNoteId'
    },
    {'1': 'reason', '3': 11, '4': 1, '5': 9, '10': 'reason'},
    {
      '1': 'provenance',
      '3': 12,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.MemoryProvenance',
      '10': 'provenance'
    },
    {
      '1': 'created_at',
      '3': 13,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
  ],
};

/// Descriptor for `MemoryNoteRevision`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List memoryNoteRevisionDescriptor = $convert.base64Decode(
    'ChJNZW1vcnlOb3RlUmV2aXNpb24SHwoLcmV2aXNpb25faWQYASABKAlSCnJldmlzaW9uSWQSFw'
    'oHbm90ZV9pZBgCIAEoCVIGbm90ZUlkEicKD3JldmlzaW9uX251bWJlchgDIAEoBVIOcmV2aXNp'
    'b25OdW1iZXISOwoGYWN0aW9uGAQgASgOMiMudHVyaW5nLnYxLk1lbW9yeU5vdGVSZXZpc2lvbk'
    'FjdGlvblIGYWN0aW9uEh0KCmFjdG9yX3R5cGUYBSABKAlSCWFjdG9yVHlwZRIjCg1wcmVpbWFn'
    'ZV9oYXNoGAYgASgJUgxwcmVpbWFnZUhhc2gSJQoOcG9zdGltYWdlX2hhc2gYByABKAlSDXBvc3'
    'RpbWFnZUhhc2gSGAoHY29udGVudBgIIAEoCVIHY29udGVudBIsChJwYXJlbnRfcmV2aXNpb25f'
    'aWQYCSABKAlSEHBhcmVudFJldmlzaW9uSWQSLAoSc3VwZXJzZWRlc19ub3RlX2lkGAogASgJUh'
    'BzdXBlcnNlZGVzTm90ZUlkEhYKBnJlYXNvbhgLIAEoCVIGcmVhc29uEjsKCnByb3ZlbmFuY2UY'
    'DCADKAsyGy50dXJpbmcudjEuTWVtb3J5UHJvdmVuYW5jZVIKcHJvdmVuYW5jZRI5CgpjcmVhdG'
    'VkX2F0GA0gASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJY3JlYXRlZEF0');

@$core.Deprecated('Use listMemoryNoteRevisionsRequestDescriptor instead')
const ListMemoryNoteRevisionsRequest$json = {
  '1': 'ListMemoryNoteRevisionsRequest',
  '2': [
    {'1': 'note_id', '3': 1, '4': 1, '5': 9, '10': 'noteId'},
    {'1': 'limit', '3': 2, '4': 1, '5': 5, '10': 'limit'},
  ],
};

/// Descriptor for `ListMemoryNoteRevisionsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listMemoryNoteRevisionsRequestDescriptor =
    $convert.base64Decode(
        'Ch5MaXN0TWVtb3J5Tm90ZVJldmlzaW9uc1JlcXVlc3QSFwoHbm90ZV9pZBgBIAEoCVIGbm90ZU'
        'lkEhQKBWxpbWl0GAIgASgFUgVsaW1pdA==');

@$core.Deprecated('Use listMemoryNoteRevisionsResponseDescriptor instead')
const ListMemoryNoteRevisionsResponse$json = {
  '1': 'ListMemoryNoteRevisionsResponse',
  '2': [
    {
      '1': 'revisions',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.MemoryNoteRevision',
      '10': 'revisions'
    },
    {
      '1': 'current_revision_id',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'currentRevisionId'
    },
  ],
};

/// Descriptor for `ListMemoryNoteRevisionsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listMemoryNoteRevisionsResponseDescriptor =
    $convert.base64Decode(
        'Ch9MaXN0TWVtb3J5Tm90ZVJldmlzaW9uc1Jlc3BvbnNlEjsKCXJldmlzaW9ucxgBIAMoCzIdLn'
        'R1cmluZy52MS5NZW1vcnlOb3RlUmV2aXNpb25SCXJldmlzaW9ucxIuChNjdXJyZW50X3Jldmlz'
        'aW9uX2lkGAIgASgJUhFjdXJyZW50UmV2aXNpb25JZA==');

@$core.Deprecated('Use supersedeMemoryNoteRequestDescriptor instead')
const SupersedeMemoryNoteRequest$json = {
  '1': 'SupersedeMemoryNoteRequest',
  '2': [
    {'1': 'note_id', '3': 1, '4': 1, '5': 9, '10': 'noteId'},
    {
      '1': 'expected_content_hash',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'expectedContentHash'
    },
    {'1': 'new_content', '3': 3, '4': 1, '5': 9, '10': 'newContent'},
    {'1': 'reason', '3': 4, '4': 1, '5': 9, '10': 'reason'},
    {'1': 'candidate_id', '3': 5, '4': 1, '5': 9, '10': 'candidateId'},
    {
      '1': 'expected_candidate_hash',
      '3': 6,
      '4': 1,
      '5': 9,
      '10': 'expectedCandidateHash'
    },
    {
      '1': 'supersedes_note_id',
      '3': 7,
      '4': 1,
      '5': 9,
      '10': 'supersedesNoteId'
    },
  ],
};

/// Descriptor for `SupersedeMemoryNoteRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List supersedeMemoryNoteRequestDescriptor = $convert.base64Decode(
    'ChpTdXBlcnNlZGVNZW1vcnlOb3RlUmVxdWVzdBIXCgdub3RlX2lkGAEgASgJUgZub3RlSWQSMg'
    'oVZXhwZWN0ZWRfY29udGVudF9oYXNoGAIgASgJUhNleHBlY3RlZENvbnRlbnRIYXNoEh8KC25l'
    'd19jb250ZW50GAMgASgJUgpuZXdDb250ZW50EhYKBnJlYXNvbhgEIAEoCVIGcmVhc29uEiEKDG'
    'NhbmRpZGF0ZV9pZBgFIAEoCVILY2FuZGlkYXRlSWQSNgoXZXhwZWN0ZWRfY2FuZGlkYXRlX2hh'
    'c2gYBiABKAlSFWV4cGVjdGVkQ2FuZGlkYXRlSGFzaBIsChJzdXBlcnNlZGVzX25vdGVfaWQYBy'
    'ABKAlSEHN1cGVyc2VkZXNOb3RlSWQ=');

@$core.Deprecated('Use supersedeMemoryNoteResponseDescriptor instead')
const SupersedeMemoryNoteResponse$json = {
  '1': 'SupersedeMemoryNoteResponse',
  '2': [
    {
      '1': 'note',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.MemoryNote',
      '10': 'note'
    },
    {
      '1': 'revision',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.MemoryNoteRevision',
      '10': 'revision'
    },
  ],
};

/// Descriptor for `SupersedeMemoryNoteResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List supersedeMemoryNoteResponseDescriptor =
    $convert.base64Decode(
        'ChtTdXBlcnNlZGVNZW1vcnlOb3RlUmVzcG9uc2USKQoEbm90ZRgBIAEoCzIVLnR1cmluZy52MS'
        '5NZW1vcnlOb3RlUgRub3RlEjkKCHJldmlzaW9uGAIgASgLMh0udHVyaW5nLnYxLk1lbW9yeU5v'
        'dGVSZXZpc2lvblIIcmV2aXNpb24=');

@$core.Deprecated('Use revertMemoryNoteRevisionRequestDescriptor instead')
const RevertMemoryNoteRevisionRequest$json = {
  '1': 'RevertMemoryNoteRevisionRequest',
  '2': [
    {'1': 'note_id', '3': 1, '4': 1, '5': 9, '10': 'noteId'},
    {
      '1': 'target_revision_id',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'targetRevisionId'
    },
    {
      '1': 'expected_content_hash',
      '3': 3,
      '4': 1,
      '5': 9,
      '10': 'expectedContentHash'
    },
    {'1': 'reason', '3': 4, '4': 1, '5': 9, '10': 'reason'},
  ],
};

/// Descriptor for `RevertMemoryNoteRevisionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List revertMemoryNoteRevisionRequestDescriptor =
    $convert.base64Decode(
        'Ch9SZXZlcnRNZW1vcnlOb3RlUmV2aXNpb25SZXF1ZXN0EhcKB25vdGVfaWQYASABKAlSBm5vdG'
        'VJZBIsChJ0YXJnZXRfcmV2aXNpb25faWQYAiABKAlSEHRhcmdldFJldmlzaW9uSWQSMgoVZXhw'
        'ZWN0ZWRfY29udGVudF9oYXNoGAMgASgJUhNleHBlY3RlZENvbnRlbnRIYXNoEhYKBnJlYXNvbh'
        'gEIAEoCVIGcmVhc29u');

@$core.Deprecated('Use revertMemoryNoteRevisionResponseDescriptor instead')
const RevertMemoryNoteRevisionResponse$json = {
  '1': 'RevertMemoryNoteRevisionResponse',
  '2': [
    {
      '1': 'note',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.MemoryNote',
      '10': 'note'
    },
    {
      '1': 'revision',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.MemoryNoteRevision',
      '10': 'revision'
    },
  ],
};

/// Descriptor for `RevertMemoryNoteRevisionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List revertMemoryNoteRevisionResponseDescriptor =
    $convert.base64Decode(
        'CiBSZXZlcnRNZW1vcnlOb3RlUmV2aXNpb25SZXNwb25zZRIpCgRub3RlGAEgASgLMhUudHVyaW'
        '5nLnYxLk1lbW9yeU5vdGVSBG5vdGUSOQoIcmV2aXNpb24YAiABKAsyHS50dXJpbmcudjEuTWVt'
        'b3J5Tm90ZVJldmlzaW9uUghyZXZpc2lvbg==');

@$core.Deprecated('Use deleteMemoryNoteRequestDescriptor instead')
const DeleteMemoryNoteRequest$json = {
  '1': 'DeleteMemoryNoteRequest',
  '2': [
    {'1': 'note_id', '3': 1, '4': 1, '5': 9, '10': 'noteId'},
    {
      '1': 'expected_content_hash',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'expectedContentHash'
    },
  ],
};

/// Descriptor for `DeleteMemoryNoteRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteMemoryNoteRequestDescriptor =
    $convert.base64Decode(
        'ChdEZWxldGVNZW1vcnlOb3RlUmVxdWVzdBIXCgdub3RlX2lkGAEgASgJUgZub3RlSWQSMgoVZX'
        'hwZWN0ZWRfY29udGVudF9oYXNoGAIgASgJUhNleHBlY3RlZENvbnRlbnRIYXNo');

@$core.Deprecated('Use deleteMemoryNoteResponseDescriptor instead')
const DeleteMemoryNoteResponse$json = {
  '1': 'DeleteMemoryNoteResponse',
  '2': [
    {'1': 'note_id', '3': 1, '4': 1, '5': 9, '10': 'noteId'},
    {'1': 'deleted', '3': 2, '4': 1, '5': 8, '10': 'deleted'},
  ],
};

/// Descriptor for `DeleteMemoryNoteResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteMemoryNoteResponseDescriptor =
    $convert.base64Decode(
        'ChhEZWxldGVNZW1vcnlOb3RlUmVzcG9uc2USFwoHbm90ZV9pZBgBIAEoCVIGbm90ZUlkEhgKB2'
        'RlbGV0ZWQYAiABKAhSB2RlbGV0ZWQ=');

@$core.Deprecated('Use memoryTraceDescriptor instead')
const MemoryTrace$json = {
  '1': 'MemoryTrace',
  '2': [
    {'1': 'trace_id', '3': 1, '4': 1, '5': 9, '10': 'traceId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'run_id', '3': 3, '4': 1, '5': 9, '10': 'runId'},
    {
      '1': 'event_kind',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryTraceEventKind',
      '10': 'eventKind'
    },
    {
      '1': 'source_kind',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryTraceSourceKind',
      '10': 'sourceKind'
    },
    {'1': 'reason', '3': 6, '4': 1, '5': 9, '10': 'reason'},
    {
      '1': 'score_bucket',
      '3': 7,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryTraceScoreBucket',
      '10': 'scoreBucket'
    },
    {'1': 'rank', '3': 8, '4': 1, '5': 5, '10': 'rank'},
    {'1': 'note_id', '3': 9, '4': 1, '5': 9, '10': 'noteId'},
    {'1': 'candidate_id', '3': 10, '4': 1, '5': 9, '10': 'candidateId'},
    {'1': 'revision_id', '3': 11, '4': 1, '5': 9, '10': 'revisionId'},
    {'1': 'message_id', '3': 12, '4': 1, '5': 9, '10': 'messageId'},
    {'1': 'tool_evidence_id', '3': 13, '4': 1, '5': 9, '10': 'toolEvidenceId'},
    {'1': 'target_tier', '3': 14, '4': 1, '5': 9, '10': 'targetTier'},
    {
      '1': 'sensitivity',
      '3': 15,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemorySensitivity',
      '10': 'sensitivity'
    },
    {'1': 'destination_kind', '3': 16, '4': 1, '5': 9, '10': 'destinationKind'},
    {
      '1': 'created_at',
      '3': 17,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
  ],
};

/// Descriptor for `MemoryTrace`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List memoryTraceDescriptor = $convert.base64Decode(
    'CgtNZW1vcnlUcmFjZRIZCgh0cmFjZV9pZBgBIAEoCVIHdHJhY2VJZBIdCgpzZXNzaW9uX2lkGA'
    'IgASgJUglzZXNzaW9uSWQSFQoGcnVuX2lkGAMgASgJUgVydW5JZBI+CgpldmVudF9raW5kGAQg'
    'ASgOMh8udHVyaW5nLnYxLk1lbW9yeVRyYWNlRXZlbnRLaW5kUglldmVudEtpbmQSQQoLc291cm'
    'NlX2tpbmQYBSABKA4yIC50dXJpbmcudjEuTWVtb3J5VHJhY2VTb3VyY2VLaW5kUgpzb3VyY2VL'
    'aW5kEhYKBnJlYXNvbhgGIAEoCVIGcmVhc29uEkQKDHNjb3JlX2J1Y2tldBgHIAEoDjIhLnR1cm'
    'luZy52MS5NZW1vcnlUcmFjZVNjb3JlQnVja2V0UgtzY29yZUJ1Y2tldBISCgRyYW5rGAggASgF'
    'UgRyYW5rEhcKB25vdGVfaWQYCSABKAlSBm5vdGVJZBIhCgxjYW5kaWRhdGVfaWQYCiABKAlSC2'
    'NhbmRpZGF0ZUlkEh8KC3JldmlzaW9uX2lkGAsgASgJUgpyZXZpc2lvbklkEh0KCm1lc3NhZ2Vf'
    'aWQYDCABKAlSCW1lc3NhZ2VJZBIoChB0b29sX2V2aWRlbmNlX2lkGA0gASgJUg50b29sRXZpZG'
    'VuY2VJZBIfCgt0YXJnZXRfdGllchgOIAEoCVIKdGFyZ2V0VGllchI+CgtzZW5zaXRpdml0eRgP'
    'IAEoDjIcLnR1cmluZy52MS5NZW1vcnlTZW5zaXRpdml0eVILc2Vuc2l0aXZpdHkSKQoQZGVzdG'
    'luYXRpb25fa2luZBgQIAEoCVIPZGVzdGluYXRpb25LaW5kEjkKCmNyZWF0ZWRfYXQYESABKAsy'
    'Gi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUgljcmVhdGVkQXQ=');

@$core.Deprecated('Use listMemoryTracesRequestDescriptor instead')
const ListMemoryTracesRequest$json = {
  '1': 'ListMemoryTracesRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'run_id', '3': 2, '4': 1, '5': 9, '10': 'runId'},
    {'1': 'note_id', '3': 3, '4': 1, '5': 9, '10': 'noteId'},
    {
      '1': 'event_kind',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryTraceEventKind',
      '10': 'eventKind'
    },
    {
      '1': 'page',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.PageRequest',
      '10': 'page'
    },
  ],
};

/// Descriptor for `ListMemoryTracesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listMemoryTracesRequestDescriptor = $convert.base64Decode(
    'ChdMaXN0TWVtb3J5VHJhY2VzUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSW'
    'QSFQoGcnVuX2lkGAIgASgJUgVydW5JZBIXCgdub3RlX2lkGAMgASgJUgZub3RlSWQSPgoKZXZl'
    'bnRfa2luZBgEIAEoDjIfLnR1cmluZy52MS5NZW1vcnlUcmFjZUV2ZW50S2luZFIJZXZlbnRLaW'
    '5kEioKBHBhZ2UYBSABKAsyFi50dXJpbmcudjEuUGFnZVJlcXVlc3RSBHBhZ2U=');

@$core.Deprecated('Use listMemoryTracesResponseDescriptor instead')
const ListMemoryTracesResponse$json = {
  '1': 'ListMemoryTracesResponse',
  '2': [
    {
      '1': 'traces',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.MemoryTrace',
      '10': 'traces'
    },
    {
      '1': 'page',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.PageResponse',
      '10': 'page'
    },
  ],
};

/// Descriptor for `ListMemoryTracesResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listMemoryTracesResponseDescriptor = $convert.base64Decode(
    'ChhMaXN0TWVtb3J5VHJhY2VzUmVzcG9uc2USLgoGdHJhY2VzGAEgAygLMhYudHVyaW5nLnYxLk'
    '1lbW9yeVRyYWNlUgZ0cmFjZXMSKwoEcGFnZRgCIAEoCzIXLnR1cmluZy52MS5QYWdlUmVzcG9u'
    'c2VSBHBhZ2U=');

@$core.Deprecated('Use memoryTraceInputDescriptor instead')
const MemoryTraceInput$json = {
  '1': 'MemoryTraceInput',
  '2': [
    {
      '1': 'event_kind',
      '3': 1,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryTraceEventKind',
      '10': 'eventKind'
    },
    {
      '1': 'source_kind',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryTraceSourceKind',
      '10': 'sourceKind'
    },
    {'1': 'reason', '3': 3, '4': 1, '5': 9, '10': 'reason'},
    {
      '1': 'score_bucket',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.MemoryTraceScoreBucket',
      '10': 'scoreBucket'
    },
    {'1': 'rank', '3': 5, '4': 1, '5': 5, '10': 'rank'},
    {'1': 'message_id', '3': 6, '4': 1, '5': 9, '10': 'messageId'},
    {'1': 'tool_evidence_id', '3': 7, '4': 1, '5': 9, '10': 'toolEvidenceId'},
    {'1': 'target_tier', '3': 8, '4': 1, '5': 9, '10': 'targetTier'},
  ],
};

/// Descriptor for `MemoryTraceInput`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List memoryTraceInputDescriptor = $convert.base64Decode(
    'ChBNZW1vcnlUcmFjZUlucHV0Ej4KCmV2ZW50X2tpbmQYASABKA4yHy50dXJpbmcudjEuTWVtb3'
    'J5VHJhY2VFdmVudEtpbmRSCWV2ZW50S2luZBJBCgtzb3VyY2Vfa2luZBgCIAEoDjIgLnR1cmlu'
    'Zy52MS5NZW1vcnlUcmFjZVNvdXJjZUtpbmRSCnNvdXJjZUtpbmQSFgoGcmVhc29uGAMgASgJUg'
    'ZyZWFzb24SRAoMc2NvcmVfYnVja2V0GAQgASgOMiEudHVyaW5nLnYxLk1lbW9yeVRyYWNlU2Nv'
    'cmVCdWNrZXRSC3Njb3JlQnVja2V0EhIKBHJhbmsYBSABKAVSBHJhbmsSHQoKbWVzc2FnZV9pZB'
    'gGIAEoCVIJbWVzc2FnZUlkEigKEHRvb2xfZXZpZGVuY2VfaWQYByABKAlSDnRvb2xFdmlkZW5j'
    'ZUlkEh8KC3RhcmdldF90aWVyGAggASgJUgp0YXJnZXRUaWVy');

@$core.Deprecated('Use recordMemoryTracesRequestDescriptor instead')
const RecordMemoryTracesRequest$json = {
  '1': 'RecordMemoryTracesRequest',
  '2': [
    {'1': 'run_id', '3': 1, '4': 1, '5': 9, '10': 'runId'},
    {
      '1': 'traces',
      '3': 2,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.MemoryTraceInput',
      '10': 'traces'
    },
  ],
};

/// Descriptor for `RecordMemoryTracesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List recordMemoryTracesRequestDescriptor =
    $convert.base64Decode(
        'ChlSZWNvcmRNZW1vcnlUcmFjZXNSZXF1ZXN0EhUKBnJ1bl9pZBgBIAEoCVIFcnVuSWQSMwoGdH'
        'JhY2VzGAIgAygLMhsudHVyaW5nLnYxLk1lbW9yeVRyYWNlSW5wdXRSBnRyYWNlcw==');

@$core.Deprecated('Use recordMemoryTracesResponseDescriptor instead')
const RecordMemoryTracesResponse$json = {
  '1': 'RecordMemoryTracesResponse',
  '2': [
    {'1': 'recorded_count', '3': 1, '4': 1, '5': 5, '10': 'recordedCount'},
  ],
};

/// Descriptor for `RecordMemoryTracesResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List recordMemoryTracesResponseDescriptor =
    $convert.base64Decode(
        'ChpSZWNvcmRNZW1vcnlUcmFjZXNSZXNwb25zZRIlCg5yZWNvcmRlZF9jb3VudBgBIAEoBVINcm'
        'Vjb3JkZWRDb3VudA==');

@$core.Deprecated('Use recordToolEvidenceRequestDescriptor instead')
const RecordToolEvidenceRequest$json = {
  '1': 'RecordToolEvidenceRequest',
  '2': [
    {'1': 'run_id', '3': 1, '4': 1, '5': 9, '10': 'runId'},
    {'1': 'tool_call_id', '3': 2, '4': 1, '5': 9, '10': 'toolCallId'},
    {'1': 'server_name', '3': 3, '4': 1, '5': 9, '10': 'serverName'},
    {'1': 'tool_name', '3': 4, '4': 1, '5': 9, '10': 'toolName'},
    {'1': 'source_label', '3': 5, '4': 1, '5': 9, '10': 'sourceLabel'},
    {'1': 'content', '3': 6, '4': 1, '5': 9, '10': 'content'},
  ],
};

/// Descriptor for `RecordToolEvidenceRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List recordToolEvidenceRequestDescriptor = $convert.base64Decode(
    'ChlSZWNvcmRUb29sRXZpZGVuY2VSZXF1ZXN0EhUKBnJ1bl9pZBgBIAEoCVIFcnVuSWQSIAoMdG'
    '9vbF9jYWxsX2lkGAIgASgJUgp0b29sQ2FsbElkEh8KC3NlcnZlcl9uYW1lGAMgASgJUgpzZXJ2'
    'ZXJOYW1lEhsKCXRvb2xfbmFtZRgEIAEoCVIIdG9vbE5hbWUSIQoMc291cmNlX2xhYmVsGAUgAS'
    'gJUgtzb3VyY2VMYWJlbBIYCgdjb250ZW50GAYgASgJUgdjb250ZW50');

@$core.Deprecated('Use recordToolEvidenceResponseDescriptor instead')
const RecordToolEvidenceResponse$json = {
  '1': 'RecordToolEvidenceResponse',
  '2': [
    {'1': 'evidence_id', '3': 1, '4': 1, '5': 9, '10': 'evidenceId'},
    {'1': 'recorded', '3': 2, '4': 1, '5': 8, '10': 'recorded'},
  ],
};

/// Descriptor for `RecordToolEvidenceResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List recordToolEvidenceResponseDescriptor =
    $convert.base64Decode(
        'ChpSZWNvcmRUb29sRXZpZGVuY2VSZXNwb25zZRIfCgtldmlkZW5jZV9pZBgBIAEoCVIKZXZpZG'
        'VuY2VJZBIaCghyZWNvcmRlZBgCIAEoCFIIcmVjb3JkZWQ=');
