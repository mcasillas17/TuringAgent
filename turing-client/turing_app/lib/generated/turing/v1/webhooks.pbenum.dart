// This is a generated file - do not edit.
//
// Generated from turing/v1/webhooks.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

class WebhookAuthMode extends $pb.ProtobufEnum {
  static const WebhookAuthMode WEBHOOK_AUTH_MODE_UNSPECIFIED =
      WebhookAuthMode._(
          0, _omitEnumNames ? '' : 'WEBHOOK_AUTH_MODE_UNSPECIFIED');

  /// Sends `Authorization: Bearer <credential>` (for example Grok Bot routine triggers).
  static const WebhookAuthMode WEBHOOK_AUTH_MODE_BEARER =
      WebhookAuthMode._(1, _omitEnumNames ? '' : 'WEBHOOK_AUTH_MODE_BEARER');

  /// Signs body with Standard Webhooks HMAC-SHA256 using a whsec_ secret
  /// (`webhook-id`, `webhook-timestamp`, `webhook-signature: v1,<base64>`).
  static const WebhookAuthMode WEBHOOK_AUTH_MODE_STANDARD_WEBHOOKS_HMAC =
      WebhookAuthMode._(
          2, _omitEnumNames ? '' : 'WEBHOOK_AUTH_MODE_STANDARD_WEBHOOKS_HMAC');

  static const $core.List<WebhookAuthMode> values = <WebhookAuthMode>[
    WEBHOOK_AUTH_MODE_UNSPECIFIED,
    WEBHOOK_AUTH_MODE_BEARER,
    WEBHOOK_AUTH_MODE_STANDARD_WEBHOOKS_HMAC,
  ];

  static final $core.List<WebhookAuthMode?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static WebhookAuthMode? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const WebhookAuthMode._(super.value, super.name);
}

class WebhookStatus extends $pb.ProtobufEnum {
  static const WebhookStatus WEBHOOK_STATUS_UNSPECIFIED =
      WebhookStatus._(0, _omitEnumNames ? '' : 'WEBHOOK_STATUS_UNSPECIFIED');
  static const WebhookStatus WEBHOOK_STATUS_ACTIVE =
      WebhookStatus._(1, _omitEnumNames ? '' : 'WEBHOOK_STATUS_ACTIVE');
  static const WebhookStatus WEBHOOK_STATUS_REVOKED =
      WebhookStatus._(2, _omitEnumNames ? '' : 'WEBHOOK_STATUS_REVOKED');

  static const $core.List<WebhookStatus> values = <WebhookStatus>[
    WEBHOOK_STATUS_UNSPECIFIED,
    WEBHOOK_STATUS_ACTIVE,
    WEBHOOK_STATUS_REVOKED,
  ];

  static final $core.List<WebhookStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static WebhookStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const WebhookStatus._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
