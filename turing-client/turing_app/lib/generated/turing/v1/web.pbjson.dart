// This is a generated file - do not edit.
//
// Generated from turing/v1/web.proto.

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

@$core.Deprecated('Use webToolDescriptorDescriptor instead')
const WebToolDescriptor$json = {
  '1': 'WebToolDescriptor',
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

/// Descriptor for `WebToolDescriptor`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List webToolDescriptorDescriptor = $convert.base64Decode(
    'ChFXZWJUb29sRGVzY3JpcHRvchIbCgl0b29sX25hbWUYASABKAlSCHRvb2xOYW1lEiAKC2Rlc2'
    'NyaXB0aW9uGAIgASgJUgtkZXNjcmlwdGlvbhIvCgZzY2hlbWEYAyABKAsyFy5nb29nbGUucHJv'
    'dG9idWYuU3RydWN0UgZzY2hlbWESGwoJcmVhZF9vbmx5GAQgASgIUghyZWFkT25seRItCgZwb2'
    'xpY3kYBSABKA4yFS50dXJpbmcudjEuVG9vbFBvbGljeVIGcG9saWN5');

@$core.Deprecated('Use listWebToolsRequestDescriptor instead')
const ListWebToolsRequest$json = {
  '1': 'ListWebToolsRequest',
};

/// Descriptor for `ListWebToolsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listWebToolsRequestDescriptor =
    $convert.base64Decode('ChNMaXN0V2ViVG9vbHNSZXF1ZXN0');

@$core.Deprecated('Use listWebToolsResponseDescriptor instead')
const ListWebToolsResponse$json = {
  '1': 'ListWebToolsResponse',
  '2': [
    {
      '1': 'tools',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.WebToolDescriptor',
      '10': 'tools'
    },
  ],
};

/// Descriptor for `ListWebToolsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List listWebToolsResponseDescriptor = $convert.base64Decode(
    'ChRMaXN0V2ViVG9vbHNSZXNwb25zZRIyCgV0b29scxgBIAMoCzIcLnR1cmluZy52MS5XZWJUb2'
    '9sRGVzY3JpcHRvclIFdG9vbHM=');

@$core.Deprecated('Use callWebToolRequestDescriptor instead')
const CallWebToolRequest$json = {
  '1': 'CallWebToolRequest',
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

/// Descriptor for `CallWebToolRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List callWebToolRequestDescriptor = $convert.base64Decode(
    'ChJDYWxsV2ViVG9vbFJlcXVlc3QSFQoGcnVuX2lkGAEgASgJUgVydW5JZBIfCgthcHByb3ZhbF'
    '9pZBgCIAEoCVIKYXBwcm92YWxJZBIbCgl0b29sX25hbWUYAyABKAlSCHRvb2xOYW1lEisKBGFy'
    'Z3MYBCABKAsyFy5nb29nbGUucHJvdG9idWYuU3RydWN0UgRhcmdz');

@$core.Deprecated('Use callWebToolResponseDescriptor instead')
const CallWebToolResponse$json = {
  '1': 'CallWebToolResponse',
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

/// Descriptor for `CallWebToolResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List callWebToolResponseDescriptor = $convert.base64Decode(
    'ChNDYWxsV2ViVG9vbFJlc3BvbnNlEi8KBnJlc3VsdBgBIAEoCzIXLmdvb2dsZS5wcm90b2J1Zi'
    '5TdHJ1Y3RSBnJlc3VsdA==');
