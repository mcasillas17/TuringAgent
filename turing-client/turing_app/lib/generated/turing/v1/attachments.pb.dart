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

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as $1;

import 'attachments.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'attachments.pbenum.dart';

class Attachment extends $pb.GeneratedMessage {
  factory Attachment({
    $core.String? attachmentId,
    $core.String? sessionId,
    $core.String? messageId,
    AttachmentKind? kind,
    $core.String? mimeType,
    $core.String? displayName,
    $fixnum.Int64? sizeBytes,
    $core.String? sha256,
    AttachmentRetention? retention,
    $1.Timestamp? createdAt,
    $1.Timestamp? expiresAt,
    $core.int? width,
    $core.int? height,
    $core.String? transcript,
    $core.bool? metadataStripped,
  }) {
    final result = Attachment._();
    if (attachmentId != null) result.attachmentId = attachmentId;
    if (sessionId != null) result.sessionId = sessionId;
    if (messageId != null) result.messageId = messageId;
    if (kind != null) result.kind = kind;
    if (mimeType != null) result.mimeType = mimeType;
    if (displayName != null) result.displayName = displayName;
    if (sizeBytes != null) result.sizeBytes = sizeBytes;
    if (sha256 != null) result.sha256 = sha256;
    if (retention != null) result.retention = retention;
    if (createdAt != null) result.createdAt = createdAt;
    if (expiresAt != null) result.expiresAt = expiresAt;
    if (width != null) result.width = width;
    if (height != null) result.height = height;
    if (transcript != null) result.transcript = transcript;
    if (metadataStripped != null) result.metadataStripped = metadataStripped;
    return result;
  }

  Attachment._();

  factory Attachment.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Attachment()..mergeFromBuffer(data, registry);
  factory Attachment.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Attachment()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Attachment',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: Attachment.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'attachmentId')
    ..aOS(2, _omitFieldNames ? '' : 'sessionId')
    ..aOS(3, _omitFieldNames ? '' : 'messageId')
    ..aE<AttachmentKind>(4, _omitFieldNames ? '' : 'kind',
        enumValues: AttachmentKind.values)
    ..aOS(5, _omitFieldNames ? '' : 'mimeType')
    ..aOS(6, _omitFieldNames ? '' : 'displayName')
    ..aInt64(7, _omitFieldNames ? '' : 'sizeBytes')
    ..aOS(8, _omitFieldNames ? '' : 'sha256')
    ..aE<AttachmentRetention>(9, _omitFieldNames ? '' : 'retention',
        enumValues: AttachmentRetention.values)
    ..aOM<$1.Timestamp>(10, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(11, _omitFieldNames ? '' : 'expiresAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aI(12, _omitFieldNames ? '' : 'width')
    ..aI(13, _omitFieldNames ? '' : 'height')
    ..aOS(14, _omitFieldNames ? '' : 'transcript')
    ..aOB(15, _omitFieldNames ? '' : 'metadataStripped')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Attachment clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Attachment copyWith(void Function(Attachment) updates) =>
      super.copyWith((message) => updates(message as Attachment)) as Attachment;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Attachment() / Attachment.new instead')
  static Attachment create() => Attachment._();
  static $pb.GeneratedMessage $_createMessage() => Attachment._();
  @$core.override
  Attachment createEmptyInstance() => Attachment._();
  @$core.pragma('dart2js:noInline')
  static Attachment getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Attachment>(Attachment.$_createMessage);
  static Attachment? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get attachmentId => $_getSZ(0);
  @$pb.TagNumber(1)
  set attachmentId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAttachmentId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttachmentId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sessionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set sessionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSessionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearSessionId() => $_clearField(2);

  /// Empty while staged in the composer; set to the user message ID once sent.
  @$pb.TagNumber(3)
  $core.String get messageId => $_getSZ(2);
  @$pb.TagNumber(3)
  set messageId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasMessageId() => $_has(2);
  @$pb.TagNumber(3)
  void clearMessageId() => $_clearField(3);

  @$pb.TagNumber(4)
  AttachmentKind get kind => $_getN(3);
  @$pb.TagNumber(4)
  set kind(AttachmentKind value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasKind() => $_has(3);
  @$pb.TagNumber(4)
  void clearKind() => $_clearField(4);

  /// Canonical MIME type verified from magic bytes and content checks.
  @$pb.TagNumber(5)
  $core.String get mimeType => $_getSZ(4);
  @$pb.TagNumber(5)
  set mimeType($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasMimeType() => $_has(4);
  @$pb.TagNumber(5)
  void clearMimeType() => $_clearField(5);

  /// Sanitized display filename (never a raw host filesystem path).
  @$pb.TagNumber(6)
  $core.String get displayName => $_getSZ(5);
  @$pb.TagNumber(6)
  set displayName($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasDisplayName() => $_has(5);
  @$pb.TagNumber(6)
  void clearDisplayName() => $_clearField(6);

  @$pb.TagNumber(7)
  $fixnum.Int64 get sizeBytes => $_getI64(6);
  @$pb.TagNumber(7)
  set sizeBytes($fixnum.Int64 value) => $_setInt64(6, value);
  @$pb.TagNumber(7)
  $core.bool hasSizeBytes() => $_has(6);
  @$pb.TagNumber(7)
  void clearSizeBytes() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get sha256 => $_getSZ(7);
  @$pb.TagNumber(8)
  set sha256($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasSha256() => $_has(7);
  @$pb.TagNumber(8)
  void clearSha256() => $_clearField(8);

  @$pb.TagNumber(9)
  AttachmentRetention get retention => $_getN(8);
  @$pb.TagNumber(9)
  set retention(AttachmentRetention value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasRetention() => $_has(8);
  @$pb.TagNumber(9)
  void clearRetention() => $_clearField(9);

  @$pb.TagNumber(10)
  $1.Timestamp get createdAt => $_getN(9);
  @$pb.TagNumber(10)
  set createdAt($1.Timestamp value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasCreatedAt() => $_has(9);
  @$pb.TagNumber(10)
  void clearCreatedAt() => $_clearField(10);
  @$pb.TagNumber(10)
  $1.Timestamp ensureCreatedAt() => $_ensure(9);

  @$pb.TagNumber(11)
  $1.Timestamp get expiresAt => $_getN(10);
  @$pb.TagNumber(11)
  set expiresAt($1.Timestamp value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasExpiresAt() => $_has(10);
  @$pb.TagNumber(11)
  void clearExpiresAt() => $_clearField(11);
  @$pb.TagNumber(11)
  $1.Timestamp ensureExpiresAt() => $_ensure(10);

  /// Verified pixel dimensions for image attachments; 0 for non-images.
  @$pb.TagNumber(12)
  $core.int get width => $_getIZ(11);
  @$pb.TagNumber(12)
  set width($core.int value) => $_setSignedInt32(11, value);
  @$pb.TagNumber(12)
  $core.bool hasWidth() => $_has(11);
  @$pb.TagNumber(12)
  void clearWidth() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.int get height => $_getIZ(12);
  @$pb.TagNumber(13)
  set height($core.int value) => $_setSignedInt32(12, value);
  @$pb.TagNumber(13)
  $core.bool hasHeight() => $_has(12);
  @$pb.TagNumber(13)
  void clearHeight() => $_clearField(13);

  /// Optional derived transcript for audio attachments, purged alongside the
  /// attachment on explicit deletion, message/session deletion, or expiry.
  @$pb.TagNumber(14)
  $core.String get transcript => $_getSZ(13);
  @$pb.TagNumber(14)
  set transcript($core.String value) => $_setString(13, value);
  @$pb.TagNumber(14)
  $core.bool hasTranscript() => $_has(13);
  @$pb.TagNumber(14)
  void clearTranscript() => $_clearField(14);

  /// True when EXIF or ancillary image metadata was stripped during staging.
  @$pb.TagNumber(15)
  $core.bool get metadataStripped => $_getBF(14);
  @$pb.TagNumber(15)
  set metadataStripped($core.bool value) => $_setBool(14, value);
  @$pb.TagNumber(15)
  $core.bool hasMetadataStripped() => $_has(14);
  @$pb.TagNumber(15)
  void clearMetadataStripped() => $_clearField(15);
}

class UploadAttachmentRequest extends $pb.GeneratedMessage {
  factory UploadAttachmentRequest({
    $core.String? sessionId,
    $core.String? displayName,
    $core.String? declaredMimeType,
    $core.List<$core.int>? content,
    AttachmentRetention? retention,
  }) {
    final result = UploadAttachmentRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (displayName != null) result.displayName = displayName;
    if (declaredMimeType != null) result.declaredMimeType = declaredMimeType;
    if (content != null) result.content = content;
    if (retention != null) result.retention = retention;
    return result;
  }

  UploadAttachmentRequest._();

  factory UploadAttachmentRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UploadAttachmentRequest()..mergeFromBuffer(data, registry);
  factory UploadAttachmentRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UploadAttachmentRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UploadAttachmentRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: UploadAttachmentRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOS(3, _omitFieldNames ? '' : 'declaredMimeType')
    ..a<$core.List<$core.int>>(
        4, _omitFieldNames ? '' : 'content', $pb.PbFieldType.OY)
    ..aE<AttachmentRetention>(5, _omitFieldNames ? '' : 'retention',
        enumValues: AttachmentRetention.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UploadAttachmentRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UploadAttachmentRequest copyWith(
          void Function(UploadAttachmentRequest) updates) =>
      super.copyWith((message) => updates(message as UploadAttachmentRequest))
          as UploadAttachmentRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UploadAttachmentRequest() / UploadAttachmentRequest.new instead')
  static UploadAttachmentRequest create() => UploadAttachmentRequest._();
  static $pb.GeneratedMessage $_createMessage() => UploadAttachmentRequest._();
  @$core.override
  UploadAttachmentRequest createEmptyInstance() => UploadAttachmentRequest._();
  @$core.pragma('dart2js:noInline')
  static UploadAttachmentRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UploadAttachmentRequest>(
          UploadAttachmentRequest.$_createMessage);
  static UploadAttachmentRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  /// Optional MIME hint; must agree with server-detected magic bytes when set.
  @$pb.TagNumber(3)
  $core.String get declaredMimeType => $_getSZ(2);
  @$pb.TagNumber(3)
  set declaredMimeType($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDeclaredMimeType() => $_has(2);
  @$pb.TagNumber(3)
  void clearDeclaredMimeType() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.List<$core.int> get content => $_getN(3);
  @$pb.TagNumber(4)
  set content($core.List<$core.int> value) => $_setBytes(3, value);
  @$pb.TagNumber(4)
  $core.bool hasContent() => $_has(3);
  @$pb.TagNumber(4)
  void clearContent() => $_clearField(4);

  /// Optional retention override. Audio defaults to EPHEMERAL; images and files
  /// default to SESSION.
  @$pb.TagNumber(5)
  AttachmentRetention get retention => $_getN(4);
  @$pb.TagNumber(5)
  set retention(AttachmentRetention value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasRetention() => $_has(4);
  @$pb.TagNumber(5)
  void clearRetention() => $_clearField(5);
}

class UploadAttachmentResponse extends $pb.GeneratedMessage {
  factory UploadAttachmentResponse({
    Attachment? attachment,
  }) {
    final result = UploadAttachmentResponse._();
    if (attachment != null) result.attachment = attachment;
    return result;
  }

  UploadAttachmentResponse._();

  factory UploadAttachmentResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UploadAttachmentResponse()..mergeFromBuffer(data, registry);
  factory UploadAttachmentResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      UploadAttachmentResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'UploadAttachmentResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: UploadAttachmentResponse.$_createMessage)
    ..aOM<Attachment>(1, _omitFieldNames ? '' : 'attachment',
        subBuilder: Attachment.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UploadAttachmentResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  UploadAttachmentResponse copyWith(
          void Function(UploadAttachmentResponse) updates) =>
      super.copyWith((message) => updates(message as UploadAttachmentResponse))
          as UploadAttachmentResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use UploadAttachmentResponse() / UploadAttachmentResponse.new instead')
  static UploadAttachmentResponse create() => UploadAttachmentResponse._();
  static $pb.GeneratedMessage $_createMessage() => UploadAttachmentResponse._();
  @$core.override
  UploadAttachmentResponse createEmptyInstance() =>
      UploadAttachmentResponse._();
  @$core.pragma('dart2js:noInline')
  static UploadAttachmentResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<UploadAttachmentResponse>(
          UploadAttachmentResponse.$_createMessage);
  static UploadAttachmentResponse? _defaultInstance;

  @$pb.TagNumber(1)
  Attachment get attachment => $_getN(0);
  @$pb.TagNumber(1)
  set attachment(Attachment value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAttachment() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttachment() => $_clearField(1);
  @$pb.TagNumber(1)
  Attachment ensureAttachment() => $_ensure(0);
}

class ListAttachmentsRequest extends $pb.GeneratedMessage {
  factory ListAttachmentsRequest({
    $core.String? sessionId,
    $core.String? messageId,
  }) {
    final result = ListAttachmentsRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (messageId != null) result.messageId = messageId;
    return result;
  }

  ListAttachmentsRequest._();

  factory ListAttachmentsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAttachmentsRequest()..mergeFromBuffer(data, registry);
  factory ListAttachmentsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAttachmentsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListAttachmentsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListAttachmentsRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'messageId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAttachmentsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAttachmentsRequest copyWith(
          void Function(ListAttachmentsRequest) updates) =>
      super.copyWith((message) => updates(message as ListAttachmentsRequest))
          as ListAttachmentsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListAttachmentsRequest() / ListAttachmentsRequest.new instead')
  static ListAttachmentsRequest create() => ListAttachmentsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListAttachmentsRequest._();
  @$core.override
  ListAttachmentsRequest createEmptyInstance() => ListAttachmentsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListAttachmentsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListAttachmentsRequest>(
          ListAttachmentsRequest.$_createMessage);
  static ListAttachmentsRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  /// Optional filter; empty lists all attachments belonging to session_id.
  @$pb.TagNumber(2)
  $core.String get messageId => $_getSZ(1);
  @$pb.TagNumber(2)
  set messageId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasMessageId() => $_has(1);
  @$pb.TagNumber(2)
  void clearMessageId() => $_clearField(2);
}

class ListAttachmentsResponse extends $pb.GeneratedMessage {
  factory ListAttachmentsResponse({
    $core.Iterable<Attachment>? attachments,
  }) {
    final result = ListAttachmentsResponse._();
    if (attachments != null) result.attachments.addAll(attachments);
    return result;
  }

  ListAttachmentsResponse._();

  factory ListAttachmentsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAttachmentsResponse()..mergeFromBuffer(data, registry);
  factory ListAttachmentsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListAttachmentsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListAttachmentsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListAttachmentsResponse.$_createMessage)
    ..pPM<Attachment>(1, _omitFieldNames ? '' : 'attachments',
        subBuilder: Attachment.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAttachmentsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListAttachmentsResponse copyWith(
          void Function(ListAttachmentsResponse) updates) =>
      super.copyWith((message) => updates(message as ListAttachmentsResponse))
          as ListAttachmentsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListAttachmentsResponse() / ListAttachmentsResponse.new instead')
  static ListAttachmentsResponse create() => ListAttachmentsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListAttachmentsResponse._();
  @$core.override
  ListAttachmentsResponse createEmptyInstance() => ListAttachmentsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListAttachmentsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListAttachmentsResponse>(
          ListAttachmentsResponse.$_createMessage);
  static ListAttachmentsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<Attachment> get attachments => $_getList(0);
}

class GetAttachmentRequest extends $pb.GeneratedMessage {
  factory GetAttachmentRequest({
    $core.String? sessionId,
    $core.String? attachmentId,
    $core.bool? includeContent,
  }) {
    final result = GetAttachmentRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (attachmentId != null) result.attachmentId = attachmentId;
    if (includeContent != null) result.includeContent = includeContent;
    return result;
  }

  GetAttachmentRequest._();

  factory GetAttachmentRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetAttachmentRequest()..mergeFromBuffer(data, registry);
  factory GetAttachmentRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetAttachmentRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetAttachmentRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetAttachmentRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'attachmentId')
    ..aOB(3, _omitFieldNames ? '' : 'includeContent')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetAttachmentRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetAttachmentRequest copyWith(void Function(GetAttachmentRequest) updates) =>
      super.copyWith((message) => updates(message as GetAttachmentRequest))
          as GetAttachmentRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetAttachmentRequest() / GetAttachmentRequest.new instead')
  static GetAttachmentRequest create() => GetAttachmentRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetAttachmentRequest._();
  @$core.override
  GetAttachmentRequest createEmptyInstance() => GetAttachmentRequest._();
  @$core.pragma('dart2js:noInline')
  static GetAttachmentRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetAttachmentRequest>(
          GetAttachmentRequest.$_createMessage);
  static GetAttachmentRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get attachmentId => $_getSZ(1);
  @$pb.TagNumber(2)
  set attachmentId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAttachmentId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAttachmentId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.bool get includeContent => $_getBF(2);
  @$pb.TagNumber(3)
  set includeContent($core.bool value) => $_setBool(2, value);
  @$pb.TagNumber(3)
  $core.bool hasIncludeContent() => $_has(2);
  @$pb.TagNumber(3)
  void clearIncludeContent() => $_clearField(3);
}

class GetAttachmentResponse extends $pb.GeneratedMessage {
  factory GetAttachmentResponse({
    Attachment? attachment,
    $core.List<$core.int>? content,
  }) {
    final result = GetAttachmentResponse._();
    if (attachment != null) result.attachment = attachment;
    if (content != null) result.content = content;
    return result;
  }

  GetAttachmentResponse._();

  factory GetAttachmentResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetAttachmentResponse()..mergeFromBuffer(data, registry);
  factory GetAttachmentResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetAttachmentResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetAttachmentResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetAttachmentResponse.$_createMessage)
    ..aOM<Attachment>(1, _omitFieldNames ? '' : 'attachment',
        subBuilder: Attachment.$_createMessage)
    ..a<$core.List<$core.int>>(
        2, _omitFieldNames ? '' : 'content', $pb.PbFieldType.OY)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetAttachmentResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetAttachmentResponse copyWith(
          void Function(GetAttachmentResponse) updates) =>
      super.copyWith((message) => updates(message as GetAttachmentResponse))
          as GetAttachmentResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetAttachmentResponse() / GetAttachmentResponse.new instead')
  static GetAttachmentResponse create() => GetAttachmentResponse._();
  static $pb.GeneratedMessage $_createMessage() => GetAttachmentResponse._();
  @$core.override
  GetAttachmentResponse createEmptyInstance() => GetAttachmentResponse._();
  @$core.pragma('dart2js:noInline')
  static GetAttachmentResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetAttachmentResponse>(
          GetAttachmentResponse.$_createMessage);
  static GetAttachmentResponse? _defaultInstance;

  @$pb.TagNumber(1)
  Attachment get attachment => $_getN(0);
  @$pb.TagNumber(1)
  set attachment(Attachment value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAttachment() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttachment() => $_clearField(1);
  @$pb.TagNumber(1)
  Attachment ensureAttachment() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.List<$core.int> get content => $_getN(1);
  @$pb.TagNumber(2)
  set content($core.List<$core.int> value) => $_setBytes(1, value);
  @$pb.TagNumber(2)
  $core.bool hasContent() => $_has(1);
  @$pb.TagNumber(2)
  void clearContent() => $_clearField(2);
}

class DeleteAttachmentRequest extends $pb.GeneratedMessage {
  factory DeleteAttachmentRequest({
    $core.String? sessionId,
    $core.String? attachmentId,
  }) {
    final result = DeleteAttachmentRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (attachmentId != null) result.attachmentId = attachmentId;
    return result;
  }

  DeleteAttachmentRequest._();

  factory DeleteAttachmentRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteAttachmentRequest()..mergeFromBuffer(data, registry);
  factory DeleteAttachmentRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteAttachmentRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteAttachmentRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteAttachmentRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'attachmentId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteAttachmentRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteAttachmentRequest copyWith(
          void Function(DeleteAttachmentRequest) updates) =>
      super.copyWith((message) => updates(message as DeleteAttachmentRequest))
          as DeleteAttachmentRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteAttachmentRequest() / DeleteAttachmentRequest.new instead')
  static DeleteAttachmentRequest create() => DeleteAttachmentRequest._();
  static $pb.GeneratedMessage $_createMessage() => DeleteAttachmentRequest._();
  @$core.override
  DeleteAttachmentRequest createEmptyInstance() => DeleteAttachmentRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteAttachmentRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteAttachmentRequest>(
          DeleteAttachmentRequest.$_createMessage);
  static DeleteAttachmentRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get attachmentId => $_getSZ(1);
  @$pb.TagNumber(2)
  set attachmentId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAttachmentId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAttachmentId() => $_clearField(2);
}

class DeleteAttachmentResponse extends $pb.GeneratedMessage {
  factory DeleteAttachmentResponse({
    $core.String? attachmentId,
  }) {
    final result = DeleteAttachmentResponse._();
    if (attachmentId != null) result.attachmentId = attachmentId;
    return result;
  }

  DeleteAttachmentResponse._();

  factory DeleteAttachmentResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteAttachmentResponse()..mergeFromBuffer(data, registry);
  factory DeleteAttachmentResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteAttachmentResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteAttachmentResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteAttachmentResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'attachmentId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteAttachmentResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteAttachmentResponse copyWith(
          void Function(DeleteAttachmentResponse) updates) =>
      super.copyWith((message) => updates(message as DeleteAttachmentResponse))
          as DeleteAttachmentResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteAttachmentResponse() / DeleteAttachmentResponse.new instead')
  static DeleteAttachmentResponse create() => DeleteAttachmentResponse._();
  static $pb.GeneratedMessage $_createMessage() => DeleteAttachmentResponse._();
  @$core.override
  DeleteAttachmentResponse createEmptyInstance() =>
      DeleteAttachmentResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteAttachmentResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteAttachmentResponse>(
          DeleteAttachmentResponse.$_createMessage);
  static DeleteAttachmentResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get attachmentId => $_getSZ(0);
  @$pb.TagNumber(1)
  set attachmentId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAttachmentId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttachmentId() => $_clearField(1);
}

/// Local-first voice capability status (MOD-003). Always readable even when no
/// local STT/TTS server is configured.
class VoiceCapabilities extends $pb.GeneratedMessage {
  factory VoiceCapabilities({
    $core.bool? sttAvailable,
    $core.bool? ttsAvailable,
    $core.String? sttEngine,
    $core.String? ttsEngine,
    $core.String? sttModel,
    $core.String? ttsModel,
    $core.String? ttsVoice,
    $core.bool? localOnly,
    $core.int? ephemeralAudioTtlSeconds,
    $core.String? statusDetail,
  }) {
    final result = VoiceCapabilities._();
    if (sttAvailable != null) result.sttAvailable = sttAvailable;
    if (ttsAvailable != null) result.ttsAvailable = ttsAvailable;
    if (sttEngine != null) result.sttEngine = sttEngine;
    if (ttsEngine != null) result.ttsEngine = ttsEngine;
    if (sttModel != null) result.sttModel = sttModel;
    if (ttsModel != null) result.ttsModel = ttsModel;
    if (ttsVoice != null) result.ttsVoice = ttsVoice;
    if (localOnly != null) result.localOnly = localOnly;
    if (ephemeralAudioTtlSeconds != null)
      result.ephemeralAudioTtlSeconds = ephemeralAudioTtlSeconds;
    if (statusDetail != null) result.statusDetail = statusDetail;
    return result;
  }

  VoiceCapabilities._();

  factory VoiceCapabilities.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      VoiceCapabilities()..mergeFromBuffer(data, registry);
  factory VoiceCapabilities.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      VoiceCapabilities()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'VoiceCapabilities',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: VoiceCapabilities.$_createMessage)
    ..aOB(1, _omitFieldNames ? '' : 'sttAvailable')
    ..aOB(2, _omitFieldNames ? '' : 'ttsAvailable')
    ..aOS(3, _omitFieldNames ? '' : 'sttEngine')
    ..aOS(4, _omitFieldNames ? '' : 'ttsEngine')
    ..aOS(5, _omitFieldNames ? '' : 'sttModel')
    ..aOS(6, _omitFieldNames ? '' : 'ttsModel')
    ..aOS(7, _omitFieldNames ? '' : 'ttsVoice')
    ..aOB(8, _omitFieldNames ? '' : 'localOnly')
    ..aI(9, _omitFieldNames ? '' : 'ephemeralAudioTtlSeconds')
    ..aOS(10, _omitFieldNames ? '' : 'statusDetail')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  VoiceCapabilities clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  VoiceCapabilities copyWith(void Function(VoiceCapabilities) updates) =>
      super.copyWith((message) => updates(message as VoiceCapabilities))
          as VoiceCapabilities;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use VoiceCapabilities() / VoiceCapabilities.new instead')
  static VoiceCapabilities create() => VoiceCapabilities._();
  static $pb.GeneratedMessage $_createMessage() => VoiceCapabilities._();
  @$core.override
  VoiceCapabilities createEmptyInstance() => VoiceCapabilities._();
  @$core.pragma('dart2js:noInline')
  static VoiceCapabilities getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<VoiceCapabilities>(
          VoiceCapabilities.$_createMessage);
  static VoiceCapabilities? _defaultInstance;

  @$pb.TagNumber(1)
  $core.bool get sttAvailable => $_getBF(0);
  @$pb.TagNumber(1)
  set sttAvailable($core.bool value) => $_setBool(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSttAvailable() => $_has(0);
  @$pb.TagNumber(1)
  void clearSttAvailable() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.bool get ttsAvailable => $_getBF(1);
  @$pb.TagNumber(2)
  set ttsAvailable($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTtsAvailable() => $_has(1);
  @$pb.TagNumber(2)
  void clearTtsAvailable() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get sttEngine => $_getSZ(2);
  @$pb.TagNumber(3)
  set sttEngine($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasSttEngine() => $_has(2);
  @$pb.TagNumber(3)
  void clearSttEngine() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get ttsEngine => $_getSZ(3);
  @$pb.TagNumber(4)
  set ttsEngine($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasTtsEngine() => $_has(3);
  @$pb.TagNumber(4)
  void clearTtsEngine() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get sttModel => $_getSZ(4);
  @$pb.TagNumber(5)
  set sttModel($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasSttModel() => $_has(4);
  @$pb.TagNumber(5)
  void clearSttModel() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get ttsModel => $_getSZ(5);
  @$pb.TagNumber(6)
  set ttsModel($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasTtsModel() => $_has(5);
  @$pb.TagNumber(6)
  void clearTtsModel() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get ttsVoice => $_getSZ(6);
  @$pb.TagNumber(7)
  set ttsVoice($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasTtsVoice() => $_has(6);
  @$pb.TagNumber(7)
  void clearTtsVoice() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.bool get localOnly => $_getBF(7);
  @$pb.TagNumber(8)
  set localOnly($core.bool value) => $_setBool(7, value);
  @$pb.TagNumber(8)
  $core.bool hasLocalOnly() => $_has(7);
  @$pb.TagNumber(8)
  void clearLocalOnly() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.int get ephemeralAudioTtlSeconds => $_getIZ(8);
  @$pb.TagNumber(9)
  set ephemeralAudioTtlSeconds($core.int value) => $_setSignedInt32(8, value);
  @$pb.TagNumber(9)
  $core.bool hasEphemeralAudioTtlSeconds() => $_has(8);
  @$pb.TagNumber(9)
  void clearEphemeralAudioTtlSeconds() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get statusDetail => $_getSZ(9);
  @$pb.TagNumber(10)
  set statusDetail($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasStatusDetail() => $_has(9);
  @$pb.TagNumber(10)
  void clearStatusDetail() => $_clearField(10);
}

class GetVoiceCapabilitiesRequest extends $pb.GeneratedMessage {
  factory GetVoiceCapabilitiesRequest() => GetVoiceCapabilitiesRequest._();

  GetVoiceCapabilitiesRequest._();

  factory GetVoiceCapabilitiesRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetVoiceCapabilitiesRequest()..mergeFromBuffer(data, registry);
  factory GetVoiceCapabilitiesRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetVoiceCapabilitiesRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetVoiceCapabilitiesRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetVoiceCapabilitiesRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetVoiceCapabilitiesRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetVoiceCapabilitiesRequest copyWith(
          void Function(GetVoiceCapabilitiesRequest) updates) =>
      super.copyWith(
              (message) => updates(message as GetVoiceCapabilitiesRequest))
          as GetVoiceCapabilitiesRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetVoiceCapabilitiesRequest() / GetVoiceCapabilitiesRequest.new instead')
  static GetVoiceCapabilitiesRequest create() =>
      GetVoiceCapabilitiesRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetVoiceCapabilitiesRequest._();
  @$core.override
  GetVoiceCapabilitiesRequest createEmptyInstance() =>
      GetVoiceCapabilitiesRequest._();
  @$core.pragma('dart2js:noInline')
  static GetVoiceCapabilitiesRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetVoiceCapabilitiesRequest>(
          GetVoiceCapabilitiesRequest.$_createMessage);
  static GetVoiceCapabilitiesRequest? _defaultInstance;
}

class TranscribeAudioRequest extends $pb.GeneratedMessage {
  factory TranscribeAudioRequest({
    $core.String? sessionId,
    $core.String? attachmentId,
    $core.String? displayName,
    $core.String? declaredMimeType,
    $core.List<$core.int>? audioContent,
    $core.String? language,
    $core.bool? stageAttachment,
    AttachmentRetention? retention,
  }) {
    final result = TranscribeAudioRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (attachmentId != null) result.attachmentId = attachmentId;
    if (displayName != null) result.displayName = displayName;
    if (declaredMimeType != null) result.declaredMimeType = declaredMimeType;
    if (audioContent != null) result.audioContent = audioContent;
    if (language != null) result.language = language;
    if (stageAttachment != null) result.stageAttachment = stageAttachment;
    if (retention != null) result.retention = retention;
    return result;
  }

  TranscribeAudioRequest._();

  factory TranscribeAudioRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TranscribeAudioRequest()..mergeFromBuffer(data, registry);
  factory TranscribeAudioRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TranscribeAudioRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'TranscribeAudioRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: TranscribeAudioRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'attachmentId')
    ..aOS(3, _omitFieldNames ? '' : 'displayName')
    ..aOS(4, _omitFieldNames ? '' : 'declaredMimeType')
    ..a<$core.List<$core.int>>(
        5, _omitFieldNames ? '' : 'audioContent', $pb.PbFieldType.OY)
    ..aOS(6, _omitFieldNames ? '' : 'language')
    ..aOB(7, _omitFieldNames ? '' : 'stageAttachment')
    ..aE<AttachmentRetention>(8, _omitFieldNames ? '' : 'retention',
        enumValues: AttachmentRetention.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TranscribeAudioRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TranscribeAudioRequest copyWith(
          void Function(TranscribeAudioRequest) updates) =>
      super.copyWith((message) => updates(message as TranscribeAudioRequest))
          as TranscribeAudioRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use TranscribeAudioRequest() / TranscribeAudioRequest.new instead')
  static TranscribeAudioRequest create() => TranscribeAudioRequest._();
  static $pb.GeneratedMessage $_createMessage() => TranscribeAudioRequest._();
  @$core.override
  TranscribeAudioRequest createEmptyInstance() => TranscribeAudioRequest._();
  @$core.pragma('dart2js:noInline')
  static TranscribeAudioRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<TranscribeAudioRequest>(
          TranscribeAudioRequest.$_createMessage);
  static TranscribeAudioRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  /// Reference an existing staged/bound audio attachment in session_id OR supply
  /// inline audio_content directly.
  @$pb.TagNumber(2)
  $core.String get attachmentId => $_getSZ(1);
  @$pb.TagNumber(2)
  set attachmentId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAttachmentId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAttachmentId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get displayName => $_getSZ(2);
  @$pb.TagNumber(3)
  set displayName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDisplayName() => $_has(2);
  @$pb.TagNumber(3)
  void clearDisplayName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get declaredMimeType => $_getSZ(3);
  @$pb.TagNumber(4)
  set declaredMimeType($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasDeclaredMimeType() => $_has(3);
  @$pb.TagNumber(4)
  void clearDeclaredMimeType() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.List<$core.int> get audioContent => $_getN(4);
  @$pb.TagNumber(5)
  set audioContent($core.List<$core.int> value) => $_setBytes(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAudioContent() => $_has(4);
  @$pb.TagNumber(5)
  void clearAudioContent() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get language => $_getSZ(5);
  @$pb.TagNumber(6)
  set language($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasLanguage() => $_has(5);
  @$pb.TagNumber(6)
  void clearLanguage() => $_clearField(6);

  /// When true with inline audio_content, stages an attributable audio
  /// attachment under the chosen (default EPHEMERAL) retention policy.
  @$pb.TagNumber(7)
  $core.bool get stageAttachment => $_getBF(6);
  @$pb.TagNumber(7)
  set stageAttachment($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasStageAttachment() => $_has(6);
  @$pb.TagNumber(7)
  void clearStageAttachment() => $_clearField(7);

  @$pb.TagNumber(8)
  AttachmentRetention get retention => $_getN(7);
  @$pb.TagNumber(8)
  set retention(AttachmentRetention value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasRetention() => $_has(7);
  @$pb.TagNumber(8)
  void clearRetention() => $_clearField(8);
}

class TranscribeAudioResponse extends $pb.GeneratedMessage {
  factory TranscribeAudioResponse({
    $core.String? transcript,
    $core.String? language,
    $fixnum.Int64? durationMs,
    Attachment? attachment,
  }) {
    final result = TranscribeAudioResponse._();
    if (transcript != null) result.transcript = transcript;
    if (language != null) result.language = language;
    if (durationMs != null) result.durationMs = durationMs;
    if (attachment != null) result.attachment = attachment;
    return result;
  }

  TranscribeAudioResponse._();

  factory TranscribeAudioResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TranscribeAudioResponse()..mergeFromBuffer(data, registry);
  factory TranscribeAudioResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      TranscribeAudioResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'TranscribeAudioResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: TranscribeAudioResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'transcript')
    ..aOS(2, _omitFieldNames ? '' : 'language')
    ..aInt64(3, _omitFieldNames ? '' : 'durationMs')
    ..aOM<Attachment>(4, _omitFieldNames ? '' : 'attachment',
        subBuilder: Attachment.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TranscribeAudioResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  TranscribeAudioResponse copyWith(
          void Function(TranscribeAudioResponse) updates) =>
      super.copyWith((message) => updates(message as TranscribeAudioResponse))
          as TranscribeAudioResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use TranscribeAudioResponse() / TranscribeAudioResponse.new instead')
  static TranscribeAudioResponse create() => TranscribeAudioResponse._();
  static $pb.GeneratedMessage $_createMessage() => TranscribeAudioResponse._();
  @$core.override
  TranscribeAudioResponse createEmptyInstance() => TranscribeAudioResponse._();
  @$core.pragma('dart2js:noInline')
  static TranscribeAudioResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<TranscribeAudioResponse>(
          TranscribeAudioResponse.$_createMessage);
  static TranscribeAudioResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get transcript => $_getSZ(0);
  @$pb.TagNumber(1)
  set transcript($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasTranscript() => $_has(0);
  @$pb.TagNumber(1)
  void clearTranscript() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get language => $_getSZ(1);
  @$pb.TagNumber(2)
  set language($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasLanguage() => $_has(1);
  @$pb.TagNumber(2)
  void clearLanguage() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get durationMs => $_getI64(2);
  @$pb.TagNumber(3)
  set durationMs($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDurationMs() => $_has(2);
  @$pb.TagNumber(3)
  void clearDurationMs() => $_clearField(3);

  @$pb.TagNumber(4)
  Attachment get attachment => $_getN(3);
  @$pb.TagNumber(4)
  set attachment(Attachment value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasAttachment() => $_has(3);
  @$pb.TagNumber(4)
  void clearAttachment() => $_clearField(4);
  @$pb.TagNumber(4)
  Attachment ensureAttachment() => $_ensure(3);
}

class SynthesizeSpeechRequest extends $pb.GeneratedMessage {
  factory SynthesizeSpeechRequest({
    $core.String? sessionId,
    $core.String? text,
    $core.String? voice,
    $core.String? format,
  }) {
    final result = SynthesizeSpeechRequest._();
    if (sessionId != null) result.sessionId = sessionId;
    if (text != null) result.text = text;
    if (voice != null) result.voice = voice;
    if (format != null) result.format = format;
    return result;
  }

  SynthesizeSpeechRequest._();

  factory SynthesizeSpeechRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SynthesizeSpeechRequest()..mergeFromBuffer(data, registry);
  factory SynthesizeSpeechRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SynthesizeSpeechRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SynthesizeSpeechRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SynthesizeSpeechRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sessionId')
    ..aOS(2, _omitFieldNames ? '' : 'text')
    ..aOS(3, _omitFieldNames ? '' : 'voice')
    ..aOS(4, _omitFieldNames ? '' : 'format')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SynthesizeSpeechRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SynthesizeSpeechRequest copyWith(
          void Function(SynthesizeSpeechRequest) updates) =>
      super.copyWith((message) => updates(message as SynthesizeSpeechRequest))
          as SynthesizeSpeechRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SynthesizeSpeechRequest() / SynthesizeSpeechRequest.new instead')
  static SynthesizeSpeechRequest create() => SynthesizeSpeechRequest._();
  static $pb.GeneratedMessage $_createMessage() => SynthesizeSpeechRequest._();
  @$core.override
  SynthesizeSpeechRequest createEmptyInstance() => SynthesizeSpeechRequest._();
  @$core.pragma('dart2js:noInline')
  static SynthesizeSpeechRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SynthesizeSpeechRequest>(
          SynthesizeSpeechRequest.$_createMessage);
  static SynthesizeSpeechRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set sessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get text => $_getSZ(1);
  @$pb.TagNumber(2)
  set text($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasText() => $_has(1);
  @$pb.TagNumber(2)
  void clearText() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get voice => $_getSZ(2);
  @$pb.TagNumber(3)
  set voice($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasVoice() => $_has(2);
  @$pb.TagNumber(3)
  void clearVoice() => $_clearField(3);

  /// Optional output format ("wav", "mp3", "ogg"; defaults to "wav").
  @$pb.TagNumber(4)
  $core.String get format => $_getSZ(3);
  @$pb.TagNumber(4)
  set format($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasFormat() => $_has(3);
  @$pb.TagNumber(4)
  void clearFormat() => $_clearField(4);
}

class SynthesizeSpeechResponse extends $pb.GeneratedMessage {
  factory SynthesizeSpeechResponse({
    $core.List<$core.int>? audioContent,
    $core.String? mimeType,
    $fixnum.Int64? durationMs,
  }) {
    final result = SynthesizeSpeechResponse._();
    if (audioContent != null) result.audioContent = audioContent;
    if (mimeType != null) result.mimeType = mimeType;
    if (durationMs != null) result.durationMs = durationMs;
    return result;
  }

  SynthesizeSpeechResponse._();

  factory SynthesizeSpeechResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SynthesizeSpeechResponse()..mergeFromBuffer(data, registry);
  factory SynthesizeSpeechResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      SynthesizeSpeechResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'SynthesizeSpeechResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: SynthesizeSpeechResponse.$_createMessage)
    ..a<$core.List<$core.int>>(
        1, _omitFieldNames ? '' : 'audioContent', $pb.PbFieldType.OY)
    ..aOS(2, _omitFieldNames ? '' : 'mimeType')
    ..aInt64(3, _omitFieldNames ? '' : 'durationMs')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SynthesizeSpeechResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  SynthesizeSpeechResponse copyWith(
          void Function(SynthesizeSpeechResponse) updates) =>
      super.copyWith((message) => updates(message as SynthesizeSpeechResponse))
          as SynthesizeSpeechResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use SynthesizeSpeechResponse() / SynthesizeSpeechResponse.new instead')
  static SynthesizeSpeechResponse create() => SynthesizeSpeechResponse._();
  static $pb.GeneratedMessage $_createMessage() => SynthesizeSpeechResponse._();
  @$core.override
  SynthesizeSpeechResponse createEmptyInstance() =>
      SynthesizeSpeechResponse._();
  @$core.pragma('dart2js:noInline')
  static SynthesizeSpeechResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<SynthesizeSpeechResponse>(
          SynthesizeSpeechResponse.$_createMessage);
  static SynthesizeSpeechResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.List<$core.int> get audioContent => $_getN(0);
  @$pb.TagNumber(1)
  set audioContent($core.List<$core.int> value) => $_setBytes(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAudioContent() => $_has(0);
  @$pb.TagNumber(1)
  void clearAudioContent() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get mimeType => $_getSZ(1);
  @$pb.TagNumber(2)
  set mimeType($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasMimeType() => $_has(1);
  @$pb.TagNumber(2)
  void clearMimeType() => $_clearField(2);

  @$pb.TagNumber(3)
  $fixnum.Int64 get durationMs => $_getI64(2);
  @$pb.TagNumber(3)
  set durationMs($fixnum.Int64 value) => $_setInt64(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDurationMs() => $_has(2);
  @$pb.TagNumber(3)
  void clearDurationMs() => $_clearField(3);
}

/// Internal runtime-only RPC for fetching verified attachment bytes belonging to
/// a run's frozen attachment snapshot, fenced by assignment_attempt_id.
class FetchAttachmentForRuntimeRequest extends $pb.GeneratedMessage {
  factory FetchAttachmentForRuntimeRequest({
    $core.String? runId,
    $core.String? assignmentAttemptId,
    $core.String? attachmentId,
  }) {
    final result = FetchAttachmentForRuntimeRequest._();
    if (runId != null) result.runId = runId;
    if (assignmentAttemptId != null)
      result.assignmentAttemptId = assignmentAttemptId;
    if (attachmentId != null) result.attachmentId = attachmentId;
    return result;
  }

  FetchAttachmentForRuntimeRequest._();

  factory FetchAttachmentForRuntimeRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FetchAttachmentForRuntimeRequest()..mergeFromBuffer(data, registry);
  factory FetchAttachmentForRuntimeRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FetchAttachmentForRuntimeRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FetchAttachmentForRuntimeRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: FetchAttachmentForRuntimeRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..aOS(2, _omitFieldNames ? '' : 'assignmentAttemptId')
    ..aOS(3, _omitFieldNames ? '' : 'attachmentId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FetchAttachmentForRuntimeRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FetchAttachmentForRuntimeRequest copyWith(
          void Function(FetchAttachmentForRuntimeRequest) updates) =>
      super.copyWith(
              (message) => updates(message as FetchAttachmentForRuntimeRequest))
          as FetchAttachmentForRuntimeRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use FetchAttachmentForRuntimeRequest() / FetchAttachmentForRuntimeRequest.new instead')
  static FetchAttachmentForRuntimeRequest create() =>
      FetchAttachmentForRuntimeRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      FetchAttachmentForRuntimeRequest._();
  @$core.override
  FetchAttachmentForRuntimeRequest createEmptyInstance() =>
      FetchAttachmentForRuntimeRequest._();
  @$core.pragma('dart2js:noInline')
  static FetchAttachmentForRuntimeRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<FetchAttachmentForRuntimeRequest>(
          FetchAttachmentForRuntimeRequest.$_createMessage);
  static FetchAttachmentForRuntimeRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get runId => $_getSZ(0);
  @$pb.TagNumber(1)
  set runId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRunId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRunId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get assignmentAttemptId => $_getSZ(1);
  @$pb.TagNumber(2)
  set assignmentAttemptId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAssignmentAttemptId() => $_has(1);
  @$pb.TagNumber(2)
  void clearAssignmentAttemptId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get attachmentId => $_getSZ(2);
  @$pb.TagNumber(3)
  set attachmentId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAttachmentId() => $_has(2);
  @$pb.TagNumber(3)
  void clearAttachmentId() => $_clearField(3);
}

class FetchAttachmentForRuntimeResponse extends $pb.GeneratedMessage {
  factory FetchAttachmentForRuntimeResponse({
    Attachment? attachment,
    $core.List<$core.int>? content,
  }) {
    final result = FetchAttachmentForRuntimeResponse._();
    if (attachment != null) result.attachment = attachment;
    if (content != null) result.content = content;
    return result;
  }

  FetchAttachmentForRuntimeResponse._();

  factory FetchAttachmentForRuntimeResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FetchAttachmentForRuntimeResponse()..mergeFromBuffer(data, registry);
  factory FetchAttachmentForRuntimeResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      FetchAttachmentForRuntimeResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'FetchAttachmentForRuntimeResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: FetchAttachmentForRuntimeResponse.$_createMessage)
    ..aOM<Attachment>(1, _omitFieldNames ? '' : 'attachment',
        subBuilder: Attachment.$_createMessage)
    ..a<$core.List<$core.int>>(
        2, _omitFieldNames ? '' : 'content', $pb.PbFieldType.OY)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FetchAttachmentForRuntimeResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  FetchAttachmentForRuntimeResponse copyWith(
          void Function(FetchAttachmentForRuntimeResponse) updates) =>
      super.copyWith((message) =>
              updates(message as FetchAttachmentForRuntimeResponse))
          as FetchAttachmentForRuntimeResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use FetchAttachmentForRuntimeResponse() / FetchAttachmentForRuntimeResponse.new instead')
  static FetchAttachmentForRuntimeResponse create() =>
      FetchAttachmentForRuntimeResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      FetchAttachmentForRuntimeResponse._();
  @$core.override
  FetchAttachmentForRuntimeResponse createEmptyInstance() =>
      FetchAttachmentForRuntimeResponse._();
  @$core.pragma('dart2js:noInline')
  static FetchAttachmentForRuntimeResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<FetchAttachmentForRuntimeResponse>(
          FetchAttachmentForRuntimeResponse.$_createMessage);
  static FetchAttachmentForRuntimeResponse? _defaultInstance;

  @$pb.TagNumber(1)
  Attachment get attachment => $_getN(0);
  @$pb.TagNumber(1)
  set attachment(Attachment value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasAttachment() => $_has(0);
  @$pb.TagNumber(1)
  void clearAttachment() => $_clearField(1);
  @$pb.TagNumber(1)
  Attachment ensureAttachment() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.List<$core.int> get content => $_getN(1);
  @$pb.TagNumber(2)
  set content($core.List<$core.int> value) => $_setBytes(1, value);
  @$pb.TagNumber(2)
  $core.bool hasContent() => $_has(1);
  @$pb.TagNumber(2)
  void clearContent() => $_clearField(2);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
