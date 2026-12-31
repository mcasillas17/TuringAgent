// This is a generated file - do not edit.
//
// Generated from turing/v1/integrations.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

/// Stable identities for saved third-party accounts. Enum presence does not
/// imply support: consult ProviderDescriptor.supported before offering a form.
/// All seven built-in providers (GitHub, Google Workspace, Microsoft 365, Slack
/// workspace account, Mail IMAP, Calendar CalDAV, and Notion) have implemented
/// tools under per-run egress, approval, user-owned OAuth (INT-002), and shared
/// connector lifecycle policy (CON-004).
/// Earlier-release rows saved before tools existed remain inert until
/// reconnected and stay available for explicit local revoke/delete without
/// decrypting or using their credentials.
class IntegrationProvider extends $pb.ProtobufEnum {
  static const IntegrationProvider INTEGRATION_PROVIDER_UNSPECIFIED =
      IntegrationProvider._(
          0, _omitEnumNames ? '' : 'INTEGRATION_PROVIDER_UNSPECIFIED');

  /// Functional tools under egress, approval, and shared connector lifecycle.
  static const IntegrationProvider INTEGRATION_PROVIDER_IMAP =
      IntegrationProvider._(
          1, _omitEnumNames ? '' : 'INTEGRATION_PROVIDER_IMAP');
  static const IntegrationProvider INTEGRATION_PROVIDER_CALDAV =
      IntegrationProvider._(
          2, _omitEnumNames ? '' : 'INTEGRATION_PROVIDER_CALDAV');
  static const IntegrationProvider INTEGRATION_PROVIDER_NOTION =
      IntegrationProvider._(
          3, _omitEnumNames ? '' : 'INTEGRATION_PROVIDER_NOTION');

  /// Functional tools; the user pastes a personal access token.
  static const IntegrationProvider INTEGRATION_PROVIDER_GITHUB =
      IntegrationProvider._(
          4, _omitEnumNames ? '' : 'INTEGRATION_PROVIDER_GITHUB');

  /// Functional via user-owned OAuth clients (INT-002) or pasted OAuth tokens:
  /// Google Workspace (Gmail, Calendar, Drive), Microsoft 365 (Outlook,
  /// Calendar, OneDrive), and Slack workspace account (strictly isolated from
  /// the CHN-SL-001 Slack DM Channel Gateway).
  static const IntegrationProvider INTEGRATION_PROVIDER_GOOGLE_WORKSPACE =
      IntegrationProvider._(
          5, _omitEnumNames ? '' : 'INTEGRATION_PROVIDER_GOOGLE_WORKSPACE');
  static const IntegrationProvider INTEGRATION_PROVIDER_MICROSOFT_365 =
      IntegrationProvider._(
          6, _omitEnumNames ? '' : 'INTEGRATION_PROVIDER_MICROSOFT_365');
  static const IntegrationProvider INTEGRATION_PROVIDER_SLACK =
      IntegrationProvider._(
          7, _omitEnumNames ? '' : 'INTEGRATION_PROVIDER_SLACK');

  static const $core.List<IntegrationProvider> values = <IntegrationProvider>[
    INTEGRATION_PROVIDER_UNSPECIFIED,
    INTEGRATION_PROVIDER_IMAP,
    INTEGRATION_PROVIDER_CALDAV,
    INTEGRATION_PROVIDER_NOTION,
    INTEGRATION_PROVIDER_GITHUB,
    INTEGRATION_PROVIDER_GOOGLE_WORKSPACE,
    INTEGRATION_PROVIDER_MICROSOFT_365,
    INTEGRATION_PROVIDER_SLACK,
  ];

  static final $core.List<IntegrationProvider?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 7);
  static IntegrationProvider? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const IntegrationProvider._(super.value, super.name);
}

class ConnectionStatus extends $pb.ProtobufEnum {
  static const ConnectionStatus CONNECTION_STATUS_UNSPECIFIED =
      ConnectionStatus._(
          0, _omitEnumNames ? '' : 'CONNECTION_STATUS_UNSPECIFIED');

  /// Stored lifecycle status, independent of provider support/tool availability.
  static const ConnectionStatus CONNECTION_STATUS_CONNECTED =
      ConnectionStatus._(
          1, _omitEnumNames ? '' : 'CONNECTION_STATUS_CONNECTED');

  /// The credential has been destroyed. The row survives so the user can still
  /// see that the account was once connected and when access ended.
  static const ConnectionStatus CONNECTION_STATUS_REVOKED =
      ConnectionStatus._(2, _omitEnumNames ? '' : 'CONNECTION_STATUS_REVOKED');

  static const $core.List<ConnectionStatus> values = <ConnectionStatus>[
    CONNECTION_STATUS_UNSPECIFIED,
    CONNECTION_STATUS_CONNECTED,
    CONNECTION_STATUS_REVOKED,
  ];

  static final $core.List<ConnectionStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static ConnectionStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ConnectionStatus._(super.value, super.name);
}

class OAuthClientStatus extends $pb.ProtobufEnum {
  static const OAuthClientStatus OAUTH_CLIENT_STATUS_UNSPECIFIED =
      OAuthClientStatus._(
          0, _omitEnumNames ? '' : 'OAUTH_CLIENT_STATUS_UNSPECIFIED');
  static const OAuthClientStatus OAUTH_CLIENT_STATUS_ACTIVE =
      OAuthClientStatus._(
          1, _omitEnumNames ? '' : 'OAUTH_CLIENT_STATUS_ACTIVE');
  static const OAuthClientStatus OAUTH_CLIENT_STATUS_REVOKED =
      OAuthClientStatus._(
          2, _omitEnumNames ? '' : 'OAUTH_CLIENT_STATUS_REVOKED');

  static const $core.List<OAuthClientStatus> values = <OAuthClientStatus>[
    OAUTH_CLIENT_STATUS_UNSPECIFIED,
    OAUTH_CLIENT_STATUS_ACTIVE,
    OAUTH_CLIENT_STATUS_REVOKED,
  ];

  static final $core.List<OAuthClientStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static OAuthClientStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const OAuthClientStatus._(super.value, super.name);
}

class ConnectorSyncState extends $pb.ProtobufEnum {
  static const ConnectorSyncState CONNECTOR_SYNC_STATE_UNSPECIFIED =
      ConnectorSyncState._(
          0, _omitEnumNames ? '' : 'CONNECTOR_SYNC_STATE_UNSPECIFIED');
  static const ConnectorSyncState CONNECTOR_SYNC_STATE_IDLE =
      ConnectorSyncState._(
          1, _omitEnumNames ? '' : 'CONNECTOR_SYNC_STATE_IDLE');
  static const ConnectorSyncState CONNECTOR_SYNC_STATE_SYNCING =
      ConnectorSyncState._(
          2, _omitEnumNames ? '' : 'CONNECTOR_SYNC_STATE_SYNCING');
  static const ConnectorSyncState CONNECTOR_SYNC_STATE_PAUSED =
      ConnectorSyncState._(
          3, _omitEnumNames ? '' : 'CONNECTOR_SYNC_STATE_PAUSED');
  static const ConnectorSyncState CONNECTOR_SYNC_STATE_REVOKED =
      ConnectorSyncState._(
          4, _omitEnumNames ? '' : 'CONNECTOR_SYNC_STATE_REVOKED');
  static const ConnectorSyncState CONNECTOR_SYNC_STATE_ERROR =
      ConnectorSyncState._(
          5, _omitEnumNames ? '' : 'CONNECTOR_SYNC_STATE_ERROR');

  static const $core.List<ConnectorSyncState> values = <ConnectorSyncState>[
    CONNECTOR_SYNC_STATE_UNSPECIFIED,
    CONNECTOR_SYNC_STATE_IDLE,
    CONNECTOR_SYNC_STATE_SYNCING,
    CONNECTOR_SYNC_STATE_PAUSED,
    CONNECTOR_SYNC_STATE_REVOKED,
    CONNECTOR_SYNC_STATE_ERROR,
  ];

  static final $core.List<ConnectorSyncState?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 5);
  static ConnectorSyncState? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const ConnectorSyncState._(super.value, super.name);
}

class LocalImportFormat extends $pb.ProtobufEnum {
  static const LocalImportFormat LOCAL_IMPORT_FORMAT_UNSPECIFIED =
      LocalImportFormat._(
          0, _omitEnumNames ? '' : 'LOCAL_IMPORT_FORMAT_UNSPECIFIED');
  static const LocalImportFormat LOCAL_IMPORT_FORMAT_MARKDOWN =
      LocalImportFormat._(
          1, _omitEnumNames ? '' : 'LOCAL_IMPORT_FORMAT_MARKDOWN');
  static const LocalImportFormat LOCAL_IMPORT_FORMAT_JSON =
      LocalImportFormat._(2, _omitEnumNames ? '' : 'LOCAL_IMPORT_FORMAT_JSON');

  static const $core.List<LocalImportFormat> values = <LocalImportFormat>[
    LOCAL_IMPORT_FORMAT_UNSPECIFIED,
    LOCAL_IMPORT_FORMAT_MARKDOWN,
    LOCAL_IMPORT_FORMAT_JSON,
  ];

  static final $core.List<LocalImportFormat?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static LocalImportFormat? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const LocalImportFormat._(super.value, super.name);
}

class LocalImportStatus extends $pb.ProtobufEnum {
  static const LocalImportStatus LOCAL_IMPORT_STATUS_UNSPECIFIED =
      LocalImportStatus._(
          0, _omitEnumNames ? '' : 'LOCAL_IMPORT_STATUS_UNSPECIFIED');
  static const LocalImportStatus LOCAL_IMPORT_STATUS_COMMITTED =
      LocalImportStatus._(
          1, _omitEnumNames ? '' : 'LOCAL_IMPORT_STATUS_COMMITTED');
  static const LocalImportStatus LOCAL_IMPORT_STATUS_ROLLED_BACK =
      LocalImportStatus._(
          2, _omitEnumNames ? '' : 'LOCAL_IMPORT_STATUS_ROLLED_BACK');

  static const $core.List<LocalImportStatus> values = <LocalImportStatus>[
    LOCAL_IMPORT_STATUS_UNSPECIFIED,
    LOCAL_IMPORT_STATUS_COMMITTED,
    LOCAL_IMPORT_STATUS_ROLLED_BACK,
  ];

  static final $core.List<LocalImportStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 2);
  static LocalImportStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const LocalImportStatus._(super.value, super.name);
}

class LocalImportItemStatus extends $pb.ProtobufEnum {
  static const LocalImportItemStatus LOCAL_IMPORT_ITEM_STATUS_UNSPECIFIED =
      LocalImportItemStatus._(
          0, _omitEnumNames ? '' : 'LOCAL_IMPORT_ITEM_STATUS_UNSPECIFIED');
  static const LocalImportItemStatus LOCAL_IMPORT_ITEM_STATUS_PENDING =
      LocalImportItemStatus._(
          1, _omitEnumNames ? '' : 'LOCAL_IMPORT_ITEM_STATUS_PENDING');
  static const LocalImportItemStatus LOCAL_IMPORT_ITEM_STATUS_PROMOTED =
      LocalImportItemStatus._(
          2, _omitEnumNames ? '' : 'LOCAL_IMPORT_ITEM_STATUS_PROMOTED');
  static const LocalImportItemStatus LOCAL_IMPORT_ITEM_STATUS_REJECTED =
      LocalImportItemStatus._(
          3, _omitEnumNames ? '' : 'LOCAL_IMPORT_ITEM_STATUS_REJECTED');
  static const LocalImportItemStatus LOCAL_IMPORT_ITEM_STATUS_ROLLED_BACK =
      LocalImportItemStatus._(
          4, _omitEnumNames ? '' : 'LOCAL_IMPORT_ITEM_STATUS_ROLLED_BACK');

  static const $core.List<LocalImportItemStatus> values =
      <LocalImportItemStatus>[
    LOCAL_IMPORT_ITEM_STATUS_UNSPECIFIED,
    LOCAL_IMPORT_ITEM_STATUS_PENDING,
    LOCAL_IMPORT_ITEM_STATUS_PROMOTED,
    LOCAL_IMPORT_ITEM_STATUS_REJECTED,
    LOCAL_IMPORT_ITEM_STATUS_ROLLED_BACK,
  ];

  static final $core.List<LocalImportItemStatus?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 4);
  static LocalImportItemStatus? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const LocalImportItemStatus._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
