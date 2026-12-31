// This is a generated file - do not edit.
//
// Generated from turing/v1/attachments.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// Typed media class verified from content inspection (never trusted blindly
/// from caller filename or extension).
class AttachmentKind extends $pb.ProtobufEnum {
  static const AttachmentKind ATTACHMENT_KIND_UNSPECIFIED =
      AttachmentKind._(0, _omitEnumNames ? '' : 'ATTACHMENT_KIND_UNSPECIFIED');
  static const AttachmentKind ATTACHMENT_KIND_IMAGE =
      AttachmentKind._(1, _omitEnumNames ? '' : 'ATTACHMENT_KIND_IMAGE');
  static const AttachmentKind ATTACHMENT_KIND_AUDIO =
      AttachmentKind._(2, _omitEnumNames ? '' : 'ATTACHMENT_KIND_AUDIO');
  static const AttachmentKind ATTACHMENT_KIND_FILE =
      AttachmentKind._(3, _omitEnumNames ? '' : 'ATTACHMENT_KIND_FILE');

  static const $core.List<AttachmentKind> values = <AttachmentKind>[
    ATTACHMENT_KIND_UNSPECIFIED,
    ATTACHMENT_KIND_IMAGE,
    ATTACHMENT_KIND_AUDIO,
    ATTACHMENT_KIND_FILE,
  ];

  static final $core.List<AttachmentKind?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 3);
  static AttachmentKind? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const AttachmentKind._(super.value, super.name);
}

/// Explicit retention policy for staged and bound attachments.
class AttachmentRetention extends $pb.ProtobufEnum {
  static const AttachmentRetention ATTACHMENT_RETENTION_UNSPECIFIED =
      AttachmentRetention._(
          0, _omitEnumNames ? '' : 'ATTACHMENT_RETENTION_UNSPECIFIED');

  /// Retained for the lifetime of its conversation or message.
  static const AttachmentRetention ATTACHMENT_RETENTION_SESSION =
      AttachmentRetention._(
          1, _omitEnumNames ? '' : 'ATTACHMENT_RETENTION_SESSION');

  /// Automatically purged by the maintenance loop after expires_at elapses (the
  /// default for voice recordings so audio never lingers invisibly on disk).
  static const AttachmentRetention ATTACHMENT_RETENTION_EPHEMERAL =
      AttachmentRetention._(
          2, _omitEnumNames ? '' : 'ATTACHMENT_RETENTION_EPHEMERAL');

  static const $core.List<AttachmentRetention> values = <AttachmentRetention>[
    ATTACHMENT_RETENTION_UNSPECIFIED,
    ATTACHMENT_RETENTION_SESSION,
    ATTACHMENT_RETENTION_EPHEMERAL,
  ];

  static final $core.List<AttachmentRetention?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static AttachmentRetention? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const AttachmentRetention._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
