// This is a generated file - do not edit.
//
// Generated from turing/v1/attachments.proto.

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

@$core.Deprecated('Use attachmentKindDescriptor instead')
const AttachmentKind$json = {
  '1': 'AttachmentKind',
  '2': [
    {'1': 'ATTACHMENT_KIND_UNSPECIFIED', '2': 0},
    {'1': 'ATTACHMENT_KIND_IMAGE', '2': 1},
    {'1': 'ATTACHMENT_KIND_AUDIO', '2': 2},
    {'1': 'ATTACHMENT_KIND_FILE', '2': 3},
  ],
};

/// Descriptor for `AttachmentKind`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List attachmentKindDescriptor = $convert.base64Decode(
    'Cg5BdHRhY2htZW50S2luZBIfChtBVFRBQ0hNRU5UX0tJTkRfVU5TUEVDSUZJRUQQABIZChVBVF'
    'RBQ0hNRU5UX0tJTkRfSU1BR0UQARIZChVBVFRBQ0hNRU5UX0tJTkRfQVVESU8QAhIYChRBVFRB'
    'Q0hNRU5UX0tJTkRfRklMRRAD');

@$core.Deprecated('Use attachmentRetentionDescriptor instead')
const AttachmentRetention$json = {
  '1': 'AttachmentRetention',
  '2': [
    {'1': 'ATTACHMENT_RETENTION_UNSPECIFIED', '2': 0},
    {'1': 'ATTACHMENT_RETENTION_SESSION', '2': 1},
    {'1': 'ATTACHMENT_RETENTION_EPHEMERAL', '2': 2},
  ],
};

/// Descriptor for `AttachmentRetention`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List attachmentRetentionDescriptor = $convert.base64Decode(
    'ChNBdHRhY2htZW50UmV0ZW50aW9uEiQKIEFUVEFDSE1FTlRfUkVURU5USU9OX1VOU1BFQ0lGSU'
    'VEEAASIAocQVRUQUNITUVOVF9SRVRFTlRJT05fU0VTU0lPThABEiIKHkFUVEFDSE1FTlRfUkVU'
    'RU5USU9OX0VQSEVNRVJBTBAC');

@$core.Deprecated('Use attachmentDescriptor instead')
const Attachment$json = {
  '1': 'Attachment',
  '2': [
    {'1': 'attachment_id', '3': 1, '4': 1, '5': 9, '10': 'attachmentId'},
    {'1': 'session_id', '3': 2, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'message_id', '3': 3, '4': 1, '5': 9, '10': 'messageId'},
    {
      '1': 'kind',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AttachmentKind',
      '10': 'kind'
    },
    {'1': 'mime_type', '3': 5, '4': 1, '5': 9, '10': 'mimeType'},
    {'1': 'display_name', '3': 6, '4': 1, '5': 9, '10': 'displayName'},
    {'1': 'size_bytes', '3': 7, '4': 1, '5': 3, '10': 'sizeBytes'},
    {'1': 'sha256', '3': 8, '4': 1, '5': 9, '10': 'sha256'},
    {
      '1': 'retention',
      '3': 9,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AttachmentRetention',
      '10': 'retention'
    },
    {
      '1': 'created_at',
      '3': 10,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'createdAt'
    },
    {
      '1': 'expires_at',
      '3': 11,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'expiresAt'
    },
    {'1': 'width', '3': 12, '4': 1, '5': 5, '10': 'width'},
    {'1': 'height', '3': 13, '4': 1, '5': 5, '10': 'height'},
    {'1': 'transcript', '3': 14, '4': 1, '5': 9, '10': 'transcript'},
    {
      '1': 'metadata_stripped',
      '3': 15,
      '4': 1,
      '5': 8,
      '10': 'metadataStripped'
    },
  ],
};

/// Descriptor for `Attachment`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List attachmentDescriptor = $convert.base64Decode(
    'CgpBdHRhY2htZW50EiMKDWF0dGFjaG1lbnRfaWQYASABKAlSDGF0dGFjaG1lbnRJZBIdCgpzZX'
    'NzaW9uX2lkGAIgASgJUglzZXNzaW9uSWQSHQoKbWVzc2FnZV9pZBgDIAEoCVIJbWVzc2FnZUlk'
    'Ei0KBGtpbmQYBCABKA4yGS50dXJpbmcudjEuQXR0YWNobWVudEtpbmRSBGtpbmQSGwoJbWltZV'
    '90eXBlGAUgASgJUghtaW1lVHlwZRIhCgxkaXNwbGF5X25hbWUYBiABKAlSC2Rpc3BsYXlOYW1l'
    'Eh0KCnNpemVfYnl0ZXMYByABKANSCXNpemVCeXRlcxIWCgZzaGEyNTYYCCABKAlSBnNoYTI1Nh'
    'I8CglyZXRlbnRpb24YCSABKA4yHi50dXJpbmcudjEuQXR0YWNobWVudFJldGVudGlvblIJcmV0'
    'ZW50aW9uEjkKCmNyZWF0ZWRfYXQYCiABKAsyGi5nb29nbGUucHJvdG9idWYuVGltZXN0YW1wUg'
    'ljcmVhdGVkQXQSOQoKZXhwaXJlc19hdBgLIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3Rh'
    'bXBSCWV4cGlyZXNBdBIUCgV3aWR0aBgMIAEoBVIFd2lkdGgSFgoGaGVpZ2h0GA0gASgFUgZoZW'
    'lnaHQSHgoKdHJhbnNjcmlwdBgOIAEoCVIKdHJhbnNjcmlwdBIrChFtZXRhZGF0YV9zdHJpcHBl'
    'ZBgPIAEoCFIQbWV0YWRhdGFTdHJpcHBlZA==');

@$core.Deprecated('Use uploadAttachmentRequestDescriptor instead')
const UploadAttachmentRequest$json = {
  '1': 'UploadAttachmentRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'display_name', '3': 2, '4': 1, '5': 9, '10': 'displayName'},
    {
      '1': 'declared_mime_type',
      '3': 3,
      '4': 1,
      '5': 9,
      '10': 'declaredMimeType'
    },
    {'1': 'content', '3': 4, '4': 1, '5': 12, '10': 'content'},
    {
      '1': 'retention',
      '3': 5,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AttachmentRetention',
      '10': 'retention'
    },
  ],
};

/// Descriptor for `UploadAttachmentRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List uploadAttachmentRequestDescriptor = $convert.base64Decode(
    'ChdVcGxvYWRBdHRhY2htZW50UmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSW'
    'QSIQoMZGlzcGxheV9uYW1lGAIgASgJUgtkaXNwbGF5TmFtZRIsChJkZWNsYXJlZF9taW1lX3R5'
    'cGUYAyABKAlSEGRlY2xhcmVkTWltZVR5cGUSGAoHY29udGVudBgEIAEoDFIHY29udGVudBI8Cg'
    'lyZXRlbnRpb24YBSABKA4yHi50dXJpbmcudjEuQXR0YWNobWVudFJldGVudGlvblIJcmV0ZW50'
    'aW9u');

@$core.Deprecated('Use uploadAttachmentResponseDescriptor instead')
const UploadAttachmentResponse$json = {
  '1': 'UploadAttachmentResponse',
  '2': [
    {
      '1': 'attachment',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.Attachment',
      '10': 'attachment'
    },
  ],
};

/// Descriptor for `UploadAttachmentResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List uploadAttachmentResponseDescriptor =
    $convert.base64Decode(
        'ChhVcGxvYWRBdHRhY2htZW50UmVzcG9uc2USNQoKYXR0YWNobWVudBgBIAEoCzIVLnR1cmluZy'
        '52MS5BdHRhY2htZW50UgphdHRhY2htZW50');

@$core.Deprecated('Use listAttachmentsRequestDescriptor instead')
const ListAttachmentsRequest$json = {
  '1': 'ListAttachmentsRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'message_id', '3': 2, '4': 1, '5': 9, '10': 'messageId'},
  ],
};

/// Descriptor for `ListAttachmentsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listAttachmentsRequestDescriptor =
    $convert.base64Decode(
        'ChZMaXN0QXR0YWNobWVudHNSZXF1ZXN0Eh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZB'
        'IdCgptZXNzYWdlX2lkGAIgASgJUgltZXNzYWdlSWQ=');

@$core.Deprecated('Use listAttachmentsResponseDescriptor instead')
const ListAttachmentsResponse$json = {
  '1': 'ListAttachmentsResponse',
  '2': [
    {
      '1': 'attachments',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.Attachment',
      '10': 'attachments'
    },
  ],
};

/// Descriptor for `ListAttachmentsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listAttachmentsResponseDescriptor =
    $convert.base64Decode(
        'ChdMaXN0QXR0YWNobWVudHNSZXNwb25zZRI3CgthdHRhY2htZW50cxgBIAMoCzIVLnR1cmluZy'
        '52MS5BdHRhY2htZW50UgthdHRhY2htZW50cw==');

@$core.Deprecated('Use getAttachmentRequestDescriptor instead')
const GetAttachmentRequest$json = {
  '1': 'GetAttachmentRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'attachment_id', '3': 2, '4': 1, '5': 9, '10': 'attachmentId'},
    {'1': 'include_content', '3': 3, '4': 1, '5': 8, '10': 'includeContent'},
  ],
};

/// Descriptor for `GetAttachmentRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getAttachmentRequestDescriptor = $convert.base64Decode(
    'ChRHZXRBdHRhY2htZW50UmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSWQSIw'
    'oNYXR0YWNobWVudF9pZBgCIAEoCVIMYXR0YWNobWVudElkEicKD2luY2x1ZGVfY29udGVudBgD'
    'IAEoCFIOaW5jbHVkZUNvbnRlbnQ=');

@$core.Deprecated('Use getAttachmentResponseDescriptor instead')
const GetAttachmentResponse$json = {
  '1': 'GetAttachmentResponse',
  '2': [
    {
      '1': 'attachment',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.Attachment',
      '10': 'attachment'
    },
    {'1': 'content', '3': 2, '4': 1, '5': 12, '10': 'content'},
  ],
};

/// Descriptor for `GetAttachmentResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getAttachmentResponseDescriptor = $convert.base64Decode(
    'ChVHZXRBdHRhY2htZW50UmVzcG9uc2USNQoKYXR0YWNobWVudBgBIAEoCzIVLnR1cmluZy52MS'
    '5BdHRhY2htZW50UgphdHRhY2htZW50EhgKB2NvbnRlbnQYAiABKAxSB2NvbnRlbnQ=');

@$core.Deprecated('Use deleteAttachmentRequestDescriptor instead')
const DeleteAttachmentRequest$json = {
  '1': 'DeleteAttachmentRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'attachment_id', '3': 2, '4': 1, '5': 9, '10': 'attachmentId'},
  ],
};

/// Descriptor for `DeleteAttachmentRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteAttachmentRequestDescriptor =
    $convert.base64Decode(
        'ChdEZWxldGVBdHRhY2htZW50UmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSW'
        'QSIwoNYXR0YWNobWVudF9pZBgCIAEoCVIMYXR0YWNobWVudElk');

@$core.Deprecated('Use deleteAttachmentResponseDescriptor instead')
const DeleteAttachmentResponse$json = {
  '1': 'DeleteAttachmentResponse',
  '2': [
    {'1': 'attachment_id', '3': 1, '4': 1, '5': 9, '10': 'attachmentId'},
  ],
};

/// Descriptor for `DeleteAttachmentResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteAttachmentResponseDescriptor =
    $convert.base64Decode(
        'ChhEZWxldGVBdHRhY2htZW50UmVzcG9uc2USIwoNYXR0YWNobWVudF9pZBgBIAEoCVIMYXR0YW'
        'NobWVudElk');

@$core.Deprecated('Use voiceCapabilitiesDescriptor instead')
const VoiceCapabilities$json = {
  '1': 'VoiceCapabilities',
  '2': [
    {'1': 'stt_available', '3': 1, '4': 1, '5': 8, '10': 'sttAvailable'},
    {'1': 'tts_available', '3': 2, '4': 1, '5': 8, '10': 'ttsAvailable'},
    {'1': 'stt_engine', '3': 3, '4': 1, '5': 9, '10': 'sttEngine'},
    {'1': 'tts_engine', '3': 4, '4': 1, '5': 9, '10': 'ttsEngine'},
    {'1': 'stt_model', '3': 5, '4': 1, '5': 9, '10': 'sttModel'},
    {'1': 'tts_model', '3': 6, '4': 1, '5': 9, '10': 'ttsModel'},
    {'1': 'tts_voice', '3': 7, '4': 1, '5': 9, '10': 'ttsVoice'},
    {'1': 'local_only', '3': 8, '4': 1, '5': 8, '10': 'localOnly'},
    {
      '1': 'ephemeral_audio_ttl_seconds',
      '3': 9,
      '4': 1,
      '5': 5,
      '10': 'ephemeralAudioTtlSeconds'
    },
    {'1': 'status_detail', '3': 10, '4': 1, '5': 9, '10': 'statusDetail'},
  ],
};

/// Descriptor for `VoiceCapabilities`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List voiceCapabilitiesDescriptor = $convert.base64Decode(
    'ChFWb2ljZUNhcGFiaWxpdGllcxIjCg1zdHRfYXZhaWxhYmxlGAEgASgIUgxzdHRBdmFpbGFibG'
    'USIwoNdHRzX2F2YWlsYWJsZRgCIAEoCFIMdHRzQXZhaWxhYmxlEh0KCnN0dF9lbmdpbmUYAyAB'
    'KAlSCXN0dEVuZ2luZRIdCgp0dHNfZW5naW5lGAQgASgJUgl0dHNFbmdpbmUSGwoJc3R0X21vZG'
    'VsGAUgASgJUghzdHRNb2RlbBIbCgl0dHNfbW9kZWwYBiABKAlSCHR0c01vZGVsEhsKCXR0c192'
    'b2ljZRgHIAEoCVIIdHRzVm9pY2USHQoKbG9jYWxfb25seRgIIAEoCFIJbG9jYWxPbmx5Ej0KG2'
    'VwaGVtZXJhbF9hdWRpb190dGxfc2Vjb25kcxgJIAEoBVIYZXBoZW1lcmFsQXVkaW9UdGxTZWNv'
    'bmRzEiMKDXN0YXR1c19kZXRhaWwYCiABKAlSDHN0YXR1c0RldGFpbA==');

@$core.Deprecated('Use getVoiceCapabilitiesRequestDescriptor instead')
const GetVoiceCapabilitiesRequest$json = {
  '1': 'GetVoiceCapabilitiesRequest',
};

/// Descriptor for `GetVoiceCapabilitiesRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getVoiceCapabilitiesRequestDescriptor =
    $convert.base64Decode('ChtHZXRWb2ljZUNhcGFiaWxpdGllc1JlcXVlc3Q=');

@$core.Deprecated('Use transcribeAudioRequestDescriptor instead')
const TranscribeAudioRequest$json = {
  '1': 'TranscribeAudioRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'attachment_id', '3': 2, '4': 1, '5': 9, '10': 'attachmentId'},
    {'1': 'display_name', '3': 3, '4': 1, '5': 9, '10': 'displayName'},
    {
      '1': 'declared_mime_type',
      '3': 4,
      '4': 1,
      '5': 9,
      '10': 'declaredMimeType'
    },
    {'1': 'audio_content', '3': 5, '4': 1, '5': 12, '10': 'audioContent'},
    {'1': 'language', '3': 6, '4': 1, '5': 9, '10': 'language'},
    {'1': 'stage_attachment', '3': 7, '4': 1, '5': 8, '10': 'stageAttachment'},
    {
      '1': 'retention',
      '3': 8,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.AttachmentRetention',
      '10': 'retention'
    },
  ],
};

/// Descriptor for `TranscribeAudioRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List transcribeAudioRequestDescriptor = $convert.base64Decode(
    'ChZUcmFuc2NyaWJlQXVkaW9SZXF1ZXN0Eh0KCnNlc3Npb25faWQYASABKAlSCXNlc3Npb25JZB'
    'IjCg1hdHRhY2htZW50X2lkGAIgASgJUgxhdHRhY2htZW50SWQSIQoMZGlzcGxheV9uYW1lGAMg'
    'ASgJUgtkaXNwbGF5TmFtZRIsChJkZWNsYXJlZF9taW1lX3R5cGUYBCABKAlSEGRlY2xhcmVkTW'
    'ltZVR5cGUSIwoNYXVkaW9fY29udGVudBgFIAEoDFIMYXVkaW9Db250ZW50EhoKCGxhbmd1YWdl'
    'GAYgASgJUghsYW5ndWFnZRIpChBzdGFnZV9hdHRhY2htZW50GAcgASgIUg9zdGFnZUF0dGFjaG'
    '1lbnQSPAoJcmV0ZW50aW9uGAggASgOMh4udHVyaW5nLnYxLkF0dGFjaG1lbnRSZXRlbnRpb25S'
    'CXJldGVudGlvbg==');

@$core.Deprecated('Use transcribeAudioResponseDescriptor instead')
const TranscribeAudioResponse$json = {
  '1': 'TranscribeAudioResponse',
  '2': [
    {'1': 'transcript', '3': 1, '4': 1, '5': 9, '10': 'transcript'},
    {'1': 'language', '3': 2, '4': 1, '5': 9, '10': 'language'},
    {'1': 'duration_ms', '3': 3, '4': 1, '5': 3, '10': 'durationMs'},
    {
      '1': 'attachment',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.Attachment',
      '10': 'attachment'
    },
  ],
};

/// Descriptor for `TranscribeAudioResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List transcribeAudioResponseDescriptor = $convert.base64Decode(
    'ChdUcmFuc2NyaWJlQXVkaW9SZXNwb25zZRIeCgp0cmFuc2NyaXB0GAEgASgJUgp0cmFuc2NyaX'
    'B0EhoKCGxhbmd1YWdlGAIgASgJUghsYW5ndWFnZRIfCgtkdXJhdGlvbl9tcxgDIAEoA1IKZHVy'
    'YXRpb25NcxI1CgphdHRhY2htZW50GAQgASgLMhUudHVyaW5nLnYxLkF0dGFjaG1lbnRSCmF0dG'
    'FjaG1lbnQ=');

@$core.Deprecated('Use synthesizeSpeechRequestDescriptor instead')
const SynthesizeSpeechRequest$json = {
  '1': 'SynthesizeSpeechRequest',
  '2': [
    {'1': 'session_id', '3': 1, '4': 1, '5': 9, '10': 'sessionId'},
    {'1': 'text', '3': 2, '4': 1, '5': 9, '10': 'text'},
    {'1': 'voice', '3': 3, '4': 1, '5': 9, '10': 'voice'},
    {'1': 'format', '3': 4, '4': 1, '5': 9, '10': 'format'},
  ],
};

/// Descriptor for `SynthesizeSpeechRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List synthesizeSpeechRequestDescriptor = $convert.base64Decode(
    'ChdTeW50aGVzaXplU3BlZWNoUmVxdWVzdBIdCgpzZXNzaW9uX2lkGAEgASgJUglzZXNzaW9uSW'
    'QSEgoEdGV4dBgCIAEoCVIEdGV4dBIUCgV2b2ljZRgDIAEoCVIFdm9pY2USFgoGZm9ybWF0GAQg'
    'ASgJUgZmb3JtYXQ=');

@$core.Deprecated('Use synthesizeSpeechResponseDescriptor instead')
const SynthesizeSpeechResponse$json = {
  '1': 'SynthesizeSpeechResponse',
  '2': [
    {'1': 'audio_content', '3': 1, '4': 1, '5': 12, '10': 'audioContent'},
    {'1': 'mime_type', '3': 2, '4': 1, '5': 9, '10': 'mimeType'},
    {'1': 'duration_ms', '3': 3, '4': 1, '5': 3, '10': 'durationMs'},
  ],
};

/// Descriptor for `SynthesizeSpeechResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List synthesizeSpeechResponseDescriptor = $convert.base64Decode(
    'ChhTeW50aGVzaXplU3BlZWNoUmVzcG9uc2USIwoNYXVkaW9fY29udGVudBgBIAEoDFIMYXVkaW'
    '9Db250ZW50EhsKCW1pbWVfdHlwZRgCIAEoCVIIbWltZVR5cGUSHwoLZHVyYXRpb25fbXMYAyAB'
    'KANSCmR1cmF0aW9uTXM=');

@$core.Deprecated('Use fetchAttachmentForRuntimeRequestDescriptor instead')
const FetchAttachmentForRuntimeRequest$json = {
  '1': 'FetchAttachmentForRuntimeRequest',
  '2': [
    {'1': 'run_id', '3': 1, '4': 1, '5': 9, '10': 'runId'},
    {
      '1': 'assignment_attempt_id',
      '3': 2,
      '4': 1,
      '5': 9,
      '10': 'assignmentAttemptId'
    },
    {'1': 'attachment_id', '3': 3, '4': 1, '5': 9, '10': 'attachmentId'},
  ],
};

/// Descriptor for `FetchAttachmentForRuntimeRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List fetchAttachmentForRuntimeRequestDescriptor =
    $convert.base64Decode(
        'CiBGZXRjaEF0dGFjaG1lbnRGb3JSdW50aW1lUmVxdWVzdBIVCgZydW5faWQYASABKAlSBXJ1bk'
        'lkEjIKFWFzc2lnbm1lbnRfYXR0ZW1wdF9pZBgCIAEoCVITYXNzaWdubWVudEF0dGVtcHRJZBIj'
        'Cg1hdHRhY2htZW50X2lkGAMgASgJUgxhdHRhY2htZW50SWQ=');

@$core.Deprecated('Use fetchAttachmentForRuntimeResponseDescriptor instead')
const FetchAttachmentForRuntimeResponse$json = {
  '1': 'FetchAttachmentForRuntimeResponse',
  '2': [
    {
      '1': 'attachment',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.Attachment',
      '10': 'attachment'
    },
    {'1': 'content', '3': 2, '4': 1, '5': 12, '10': 'content'},
  ],
};

/// Descriptor for `FetchAttachmentForRuntimeResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List fetchAttachmentForRuntimeResponseDescriptor =
    $convert.base64Decode(
        'CiFGZXRjaEF0dGFjaG1lbnRGb3JSdW50aW1lUmVzcG9uc2USNQoKYXR0YWNobWVudBgBIAEoCz'
        'IVLnR1cmluZy52MS5BdHRhY2htZW50UgphdHRhY2htZW50EhgKB2NvbnRlbnQYAiABKAxSB2Nv'
        'bnRlbnQ=');
