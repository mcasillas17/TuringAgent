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

import 'package:fixnum/fixnum.dart' as $fixnum;
import 'package:protobuf/protobuf.dart' as $pb;
import 'package:protobuf/well_known_types/google/protobuf/struct.pb.dart' as $2;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as $1;

import 'common.pbenum.dart' as $3;
import 'integrations.pbenum.dart';

export 'package:protobuf/protobuf.dart' show GeneratedMessageGenericExtensions;

export 'integrations.pbenum.dart';

/// Whether a provider has implemented tools and accepts new connections, plus
/// credential instructions and grants for connectable providers. Unsupported
/// providers remain named with an explanation; historical grants live on rows.
class ProviderDescriptor extends $pb.GeneratedMessage {
  factory ProviderDescriptor({
    IntegrationProvider? provider,
    $core.String? displayName,
    $core.String? category,
    $core.bool? supported,
    $core.String? unsupportedReason,
    $core.String? secretLabel,
    $core.String? secretHelp,
    $core.String? accountLabel,
    $core.bool? requiresEndpoint,
    $core.String? endpointLabel,
    $core.Iterable<$core.String>? grants,
  }) {
    final result = ProviderDescriptor._();
    if (provider != null) result.provider = provider;
    if (displayName != null) result.displayName = displayName;
    if (category != null) result.category = category;
    if (supported != null) result.supported = supported;
    if (unsupportedReason != null) result.unsupportedReason = unsupportedReason;
    if (secretLabel != null) result.secretLabel = secretLabel;
    if (secretHelp != null) result.secretHelp = secretHelp;
    if (accountLabel != null) result.accountLabel = accountLabel;
    if (requiresEndpoint != null) result.requiresEndpoint = requiresEndpoint;
    if (endpointLabel != null) result.endpointLabel = endpointLabel;
    if (grants != null) result.grants.addAll(grants);
    return result;
  }

  ProviderDescriptor._();

  factory ProviderDescriptor.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ProviderDescriptor()..mergeFromBuffer(data, registry);
  factory ProviderDescriptor.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ProviderDescriptor()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ProviderDescriptor',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ProviderDescriptor.$_createMessage)
    ..aE<IntegrationProvider>(1, _omitFieldNames ? '' : 'provider',
        enumValues: IntegrationProvider.values)
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOS(3, _omitFieldNames ? '' : 'category')
    ..aOB(4, _omitFieldNames ? '' : 'supported')
    ..aOS(5, _omitFieldNames ? '' : 'unsupportedReason')
    ..aOS(6, _omitFieldNames ? '' : 'secretLabel')
    ..aOS(7, _omitFieldNames ? '' : 'secretHelp')
    ..aOS(8, _omitFieldNames ? '' : 'accountLabel')
    ..aOB(9, _omitFieldNames ? '' : 'requiresEndpoint')
    ..aOS(10, _omitFieldNames ? '' : 'endpointLabel')
    ..pPS(11, _omitFieldNames ? '' : 'grants')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ProviderDescriptor clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ProviderDescriptor copyWith(void Function(ProviderDescriptor) updates) =>
      super.copyWith((message) => updates(message as ProviderDescriptor))
          as ProviderDescriptor;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ProviderDescriptor() / ProviderDescriptor.new instead')
  static ProviderDescriptor create() => ProviderDescriptor._();
  static $pb.GeneratedMessage $_createMessage() => ProviderDescriptor._();
  @$core.override
  ProviderDescriptor createEmptyInstance() => ProviderDescriptor._();
  @$core.pragma('dart2js:noInline')
  static ProviderDescriptor getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ProviderDescriptor>(
          ProviderDescriptor.$_createMessage);
  static ProviderDescriptor? _defaultInstance;

  @$pb.TagNumber(1)
  IntegrationProvider get provider => $_getN(0);
  @$pb.TagNumber(1)
  set provider(IntegrationProvider value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProvider() => $_has(0);
  @$pb.TagNumber(1)
  void clearProvider() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  /// "Mail", "Calendar", "Notes", "Code" — how the user thinks about it.
  @$pb.TagNumber(3)
  $core.String get category => $_getSZ(2);
  @$pb.TagNumber(3)
  set category($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasCategory() => $_has(2);
  @$pb.TagNumber(3)
  void clearCategory() => $_clearField(3);

  /// False means no new connections, independently of existing row status.
  @$pb.TagNumber(4)
  $core.bool get supported => $_getBF(3);
  @$pb.TagNumber(4)
  set supported($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasSupported() => $_has(3);
  @$pb.TagNumber(4)
  void clearSupported() => $_clearField(4);

  /// Why it cannot be connected. Set only when supported is false.
  @$pb.TagNumber(5)
  $core.String get unsupportedReason => $_getSZ(4);
  @$pb.TagNumber(5)
  set unsupportedReason($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasUnsupportedReason() => $_has(4);
  @$pb.TagNumber(5)
  void clearUnsupportedReason() => $_clearField(5);

  /// What the user is being asked to paste, and where they get it.
  @$pb.TagNumber(6)
  $core.String get secretLabel => $_getSZ(5);
  @$pb.TagNumber(6)
  set secretLabel($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasSecretLabel() => $_has(5);
  @$pb.TagNumber(6)
  void clearSecretLabel() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get secretHelp => $_getSZ(6);
  @$pb.TagNumber(7)
  set secretHelp($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasSecretHelp() => $_has(6);
  @$pb.TagNumber(7)
  void clearSecretHelp() => $_clearField(7);

  /// Label for the non-secret account identifier (an address, a workspace).
  @$pb.TagNumber(8)
  $core.String get accountLabel => $_getSZ(7);
  @$pb.TagNumber(8)
  set accountLabel($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasAccountLabel() => $_has(7);
  @$pb.TagNumber(8)
  void clearAccountLabel() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.bool get requiresEndpoint => $_getBF(8);
  @$pb.TagNumber(9)
  set requiresEndpoint($core.bool value) => $_setBool(8, value);
  @$pb.TagNumber(9)
  $core.bool hasRequiresEndpoint() => $_has(8);
  @$pb.TagNumber(9)
  void clearRequiresEndpoint() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get endpointLabel => $_getSZ(9);
  @$pb.TagNumber(10)
  set endpointLabel($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasEndpointLabel() => $_has(9);
  @$pb.TagNumber(10)
  void clearEndpointLabel() => $_clearField(10);

  /// Exactly what a credential of this kind lets the holder do, in the user's
  /// terms. These are statements, not options: none of them can be narrowed
  /// from here, because the scope of a pasted credential is decided where it
  /// was minted. A client must show all of them before connecting.
  @$pb.TagNumber(11)
  $pb.PbList<$core.String> get grants => $_getList(10);
}

/// A saved account and its historical consent. This is not a tool-health claim.
///
/// No field here carries the credential, and none ever will. The stored secret
/// is returned by no RPC in this file; a connection is described by its
/// provider, the account it points at, and a redacted hint — enough to tell two
/// connections apart, not enough to use one.
class Connection extends $pb.GeneratedMessage {
  factory Connection({
    $core.String? connectionId,
    IntegrationProvider? provider,
    $core.String? displayName,
    $core.String? accountLabel,
    $core.String? endpoint,
    $core.String? credentialHint,
    ConnectionStatus? status,
    $core.Iterable<$core.String>? grantedScopes,
    $1.Timestamp? consentGrantedAt,
    $1.Timestamp? connectedAt,
    $1.Timestamp? revokedAt,
    $1.Timestamp? updatedAt,
    $core.bool? credentialUnreadable,
    $core.String? oauthRegistrationId,
    ConnectorLifecycle? lifecycle,
  }) {
    final result = Connection._();
    if (connectionId != null) result.connectionId = connectionId;
    if (provider != null) result.provider = provider;
    if (displayName != null) result.displayName = displayName;
    if (accountLabel != null) result.accountLabel = accountLabel;
    if (endpoint != null) result.endpoint = endpoint;
    if (credentialHint != null) result.credentialHint = credentialHint;
    if (status != null) result.status = status;
    if (grantedScopes != null) result.grantedScopes.addAll(grantedScopes);
    if (consentGrantedAt != null) result.consentGrantedAt = consentGrantedAt;
    if (connectedAt != null) result.connectedAt = connectedAt;
    if (revokedAt != null) result.revokedAt = revokedAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    if (credentialUnreadable != null)
      result.credentialUnreadable = credentialUnreadable;
    if (oauthRegistrationId != null)
      result.oauthRegistrationId = oauthRegistrationId;
    if (lifecycle != null) result.lifecycle = lifecycle;
    return result;
  }

  Connection._();

  factory Connection.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Connection()..mergeFromBuffer(data, registry);
  factory Connection.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      Connection()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'Connection',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: Connection.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'connectionId')
    ..aE<IntegrationProvider>(2, _omitFieldNames ? '' : 'provider',
        enumValues: IntegrationProvider.values)
    ..aOS(3, _omitFieldNames ? '' : 'displayName')
    ..aOS(4, _omitFieldNames ? '' : 'accountLabel')
    ..aOS(5, _omitFieldNames ? '' : 'endpoint')
    ..aOS(6, _omitFieldNames ? '' : 'credentialHint')
    ..aE<ConnectionStatus>(7, _omitFieldNames ? '' : 'status',
        enumValues: ConnectionStatus.values)
    ..pPS(8, _omitFieldNames ? '' : 'grantedScopes')
    ..aOM<$1.Timestamp>(9, _omitFieldNames ? '' : 'consentGrantedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(10, _omitFieldNames ? '' : 'connectedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(11, _omitFieldNames ? '' : 'revokedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(12, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOB(13, _omitFieldNames ? '' : 'credentialUnreadable')
    ..aOS(14, _omitFieldNames ? '' : 'oauthRegistrationId')
    ..aOM<ConnectorLifecycle>(15, _omitFieldNames ? '' : 'lifecycle',
        subBuilder: ConnectorLifecycle.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Connection clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  Connection copyWith(void Function(Connection) updates) =>
      super.copyWith((message) => updates(message as Connection)) as Connection;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use Connection() / Connection.new instead')
  static Connection create() => Connection._();
  static $pb.GeneratedMessage $_createMessage() => Connection._();
  @$core.override
  Connection createEmptyInstance() => Connection._();
  @$core.pragma('dart2js:noInline')
  static Connection getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<Connection>(Connection.$_createMessage);
  static Connection? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get connectionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set connectionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasConnectionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearConnectionId() => $_clearField(1);

  @$pb.TagNumber(2)
  IntegrationProvider get provider => $_getN(1);
  @$pb.TagNumber(2)
  set provider(IntegrationProvider value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProvider() => $_has(1);
  @$pb.TagNumber(2)
  void clearProvider() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get displayName => $_getSZ(2);
  @$pb.TagNumber(3)
  set displayName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDisplayName() => $_has(2);
  @$pb.TagNumber(3)
  void clearDisplayName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get accountLabel => $_getSZ(3);
  @$pb.TagNumber(4)
  set accountLabel($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAccountLabel() => $_has(3);
  @$pb.TagNumber(4)
  void clearAccountLabel() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get endpoint => $_getSZ(4);
  @$pb.TagNumber(5)
  set endpoint($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasEndpoint() => $_has(4);
  @$pb.TagNumber(5)
  void clearEndpoint() => $_clearField(5);

  /// A redaction of the stored credential: bullets, plus at most the last four
  /// characters of a secret long enough that four characters do not give it
  /// away. Empty once revoked.
  @$pb.TagNumber(6)
  $core.String get credentialHint => $_getSZ(5);
  @$pb.TagNumber(6)
  set credentialHint($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasCredentialHint() => $_has(5);
  @$pb.TagNumber(6)
  void clearCredentialHint() => $_clearField(6);

  @$pb.TagNumber(7)
  ConnectionStatus get status => $_getN(6);
  @$pb.TagNumber(7)
  set status(ConnectionStatus value) => $_setField(7, value);
  @$pb.TagNumber(7)
  $core.bool hasStatus() => $_has(6);
  @$pb.TagNumber(7)
  void clearStatus() => $_clearField(7);

  /// What the user agreed to when they connected, captured at that moment. If
  /// a later build widens what a provider grants, this still says what was
  /// actually consented to.
  @$pb.TagNumber(8)
  $pb.PbList<$core.String> get grantedScopes => $_getList(7);

  @$pb.TagNumber(9)
  $1.Timestamp get consentGrantedAt => $_getN(8);
  @$pb.TagNumber(9)
  set consentGrantedAt($1.Timestamp value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasConsentGrantedAt() => $_has(8);
  @$pb.TagNumber(9)
  void clearConsentGrantedAt() => $_clearField(9);
  @$pb.TagNumber(9)
  $1.Timestamp ensureConsentGrantedAt() => $_ensure(8);

  @$pb.TagNumber(10)
  $1.Timestamp get connectedAt => $_getN(9);
  @$pb.TagNumber(10)
  set connectedAt($1.Timestamp value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasConnectedAt() => $_has(9);
  @$pb.TagNumber(10)
  void clearConnectedAt() => $_clearField(10);
  @$pb.TagNumber(10)
  $1.Timestamp ensureConnectedAt() => $_ensure(9);

  @$pb.TagNumber(11)
  $1.Timestamp get revokedAt => $_getN(10);
  @$pb.TagNumber(11)
  set revokedAt($1.Timestamp value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasRevokedAt() => $_has(10);
  @$pb.TagNumber(11)
  void clearRevokedAt() => $_clearField(11);
  @$pb.TagNumber(11)
  $1.Timestamp ensureRevokedAt() => $_ensure(10);

  @$pb.TagNumber(12)
  $1.Timestamp get updatedAt => $_getN(11);
  @$pb.TagNumber(12)
  set updatedAt($1.Timestamp value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasUpdatedAt() => $_has(11);
  @$pb.TagNumber(12)
  void clearUpdatedAt() => $_clearField(12);
  @$pb.TagNumber(12)
  $1.Timestamp ensureUpdatedAt() => $_ensure(11);

  /// True when the stored credential's key fingerprint does not match the
  /// backend's key, or no key is configured. Answered from the header without
  /// decryption. Cleanup remains available. Reconnecting is only possible for
  /// supported providers with configured storage; it cannot enable missing tools.
  @$pb.TagNumber(13)
  $core.bool get credentialUnreadable => $_getBF(12);
  @$pb.TagNumber(13)
  set credentialUnreadable($core.bool value) => $_setBool(12, value);
  @$pb.TagNumber(13)
  $core.bool hasCredentialUnreadable() => $_has(12);
  @$pb.TagNumber(13)
  void clearCredentialUnreadable() => $_clearField(13);

  /// User-owned OAuth client registration ID (INT-002), empty for pasted tokens.
  @$pb.TagNumber(14)
  $core.String get oauthRegistrationId => $_getSZ(13);
  @$pb.TagNumber(14)
  set oauthRegistrationId($core.String value) => $_setString(13, value);
  @$pb.TagNumber(14)
  $core.bool hasOauthRegistrationId() => $_has(13);
  @$pb.TagNumber(14)
  void clearOauthRegistrationId() => $_clearField(14);

  /// Unified connector lifecycle metadata (CON-004): trust class, sync cursor,
  /// generation fence, frozen scope snapshot, and provider revoke limits.
  @$pb.TagNumber(15)
  ConnectorLifecycle get lifecycle => $_getN(14);
  @$pb.TagNumber(15)
  set lifecycle(ConnectorLifecycle value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasLifecycle() => $_has(14);
  @$pb.TagNumber(15)
  void clearLifecycle() => $_clearField(15);
  @$pb.TagNumber(15)
  ConnectorLifecycle ensureLifecycle() => $_ensure(14);
}

class OAuthClientRegistration extends $pb.GeneratedMessage {
  factory OAuthClientRegistration({
    $core.String? registrationId,
    IntegrationProvider? provider,
    $core.String? displayName,
    $core.String? clientId,
    $core.bool? hasClientSecret,
    $core.String? clientSecretHint,
    $core.String? authUrl,
    $core.String? tokenUrl,
    $core.String? revokeUrl,
    $core.String? redirectUri,
    $core.Iterable<$core.String>? scopes,
    OAuthClientStatus? status,
    $core.bool? credentialUnreadable,
    $1.Timestamp? createdAt,
    $1.Timestamp? updatedAt,
    $1.Timestamp? revokedAt,
    $core.String? providerRevokeLimit,
  }) {
    final result = OAuthClientRegistration._();
    if (registrationId != null) result.registrationId = registrationId;
    if (provider != null) result.provider = provider;
    if (displayName != null) result.displayName = displayName;
    if (clientId != null) result.clientId = clientId;
    if (hasClientSecret != null) result.hasClientSecret = hasClientSecret;
    if (clientSecretHint != null) result.clientSecretHint = clientSecretHint;
    if (authUrl != null) result.authUrl = authUrl;
    if (tokenUrl != null) result.tokenUrl = tokenUrl;
    if (revokeUrl != null) result.revokeUrl = revokeUrl;
    if (redirectUri != null) result.redirectUri = redirectUri;
    if (scopes != null) result.scopes.addAll(scopes);
    if (status != null) result.status = status;
    if (credentialUnreadable != null)
      result.credentialUnreadable = credentialUnreadable;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    if (revokedAt != null) result.revokedAt = revokedAt;
    if (providerRevokeLimit != null)
      result.providerRevokeLimit = providerRevokeLimit;
    return result;
  }

  OAuthClientRegistration._();

  factory OAuthClientRegistration.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      OAuthClientRegistration()..mergeFromBuffer(data, registry);
  factory OAuthClientRegistration.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      OAuthClientRegistration()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'OAuthClientRegistration',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: OAuthClientRegistration.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'registrationId')
    ..aE<IntegrationProvider>(2, _omitFieldNames ? '' : 'provider',
        enumValues: IntegrationProvider.values)
    ..aOS(3, _omitFieldNames ? '' : 'displayName')
    ..aOS(4, _omitFieldNames ? '' : 'clientId')
    ..aOB(5, _omitFieldNames ? '' : 'hasClientSecret')
    ..aOS(6, _omitFieldNames ? '' : 'clientSecretHint')
    ..aOS(7, _omitFieldNames ? '' : 'authUrl')
    ..aOS(8, _omitFieldNames ? '' : 'tokenUrl')
    ..aOS(9, _omitFieldNames ? '' : 'revokeUrl')
    ..aOS(10, _omitFieldNames ? '' : 'redirectUri')
    ..pPS(11, _omitFieldNames ? '' : 'scopes')
    ..aE<OAuthClientStatus>(12, _omitFieldNames ? '' : 'status',
        enumValues: OAuthClientStatus.values)
    ..aOB(13, _omitFieldNames ? '' : 'credentialUnreadable')
    ..aOM<$1.Timestamp>(14, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(15, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(16, _omitFieldNames ? '' : 'revokedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOS(17, _omitFieldNames ? '' : 'providerRevokeLimit')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  OAuthClientRegistration clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  OAuthClientRegistration copyWith(
          void Function(OAuthClientRegistration) updates) =>
      super.copyWith((message) => updates(message as OAuthClientRegistration))
          as OAuthClientRegistration;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use OAuthClientRegistration() / OAuthClientRegistration.new instead')
  static OAuthClientRegistration create() => OAuthClientRegistration._();
  static $pb.GeneratedMessage $_createMessage() => OAuthClientRegistration._();
  @$core.override
  OAuthClientRegistration createEmptyInstance() => OAuthClientRegistration._();
  @$core.pragma('dart2js:noInline')
  static OAuthClientRegistration getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<OAuthClientRegistration>(
          OAuthClientRegistration.$_createMessage);
  static OAuthClientRegistration? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get registrationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set registrationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRegistrationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRegistrationId() => $_clearField(1);

  @$pb.TagNumber(2)
  IntegrationProvider get provider => $_getN(1);
  @$pb.TagNumber(2)
  set provider(IntegrationProvider value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProvider() => $_has(1);
  @$pb.TagNumber(2)
  void clearProvider() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get displayName => $_getSZ(2);
  @$pb.TagNumber(3)
  set displayName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDisplayName() => $_has(2);
  @$pb.TagNumber(3)
  void clearDisplayName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get clientId => $_getSZ(3);
  @$pb.TagNumber(4)
  set clientId($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasClientId() => $_has(3);
  @$pb.TagNumber(4)
  void clearClientId() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get hasClientSecret => $_getBF(4);
  @$pb.TagNumber(5)
  set hasClientSecret($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasHasClientSecret() => $_has(4);
  @$pb.TagNumber(5)
  void clearHasClientSecret() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get clientSecretHint => $_getSZ(5);
  @$pb.TagNumber(6)
  set clientSecretHint($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasClientSecretHint() => $_has(5);
  @$pb.TagNumber(6)
  void clearClientSecretHint() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get authUrl => $_getSZ(6);
  @$pb.TagNumber(7)
  set authUrl($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasAuthUrl() => $_has(6);
  @$pb.TagNumber(7)
  void clearAuthUrl() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.String get tokenUrl => $_getSZ(7);
  @$pb.TagNumber(8)
  set tokenUrl($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasTokenUrl() => $_has(7);
  @$pb.TagNumber(8)
  void clearTokenUrl() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.String get revokeUrl => $_getSZ(8);
  @$pb.TagNumber(9)
  set revokeUrl($core.String value) => $_setString(8, value);
  @$pb.TagNumber(9)
  $core.bool hasRevokeUrl() => $_has(8);
  @$pb.TagNumber(9)
  void clearRevokeUrl() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.String get redirectUri => $_getSZ(9);
  @$pb.TagNumber(10)
  set redirectUri($core.String value) => $_setString(9, value);
  @$pb.TagNumber(10)
  $core.bool hasRedirectUri() => $_has(9);
  @$pb.TagNumber(10)
  void clearRedirectUri() => $_clearField(10);

  @$pb.TagNumber(11)
  $pb.PbList<$core.String> get scopes => $_getList(10);

  @$pb.TagNumber(12)
  OAuthClientStatus get status => $_getN(11);
  @$pb.TagNumber(12)
  set status(OAuthClientStatus value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasStatus() => $_has(11);
  @$pb.TagNumber(12)
  void clearStatus() => $_clearField(12);

  @$pb.TagNumber(13)
  $core.bool get credentialUnreadable => $_getBF(12);
  @$pb.TagNumber(13)
  set credentialUnreadable($core.bool value) => $_setBool(12, value);
  @$pb.TagNumber(13)
  $core.bool hasCredentialUnreadable() => $_has(12);
  @$pb.TagNumber(13)
  void clearCredentialUnreadable() => $_clearField(13);

  @$pb.TagNumber(14)
  $1.Timestamp get createdAt => $_getN(13);
  @$pb.TagNumber(14)
  set createdAt($1.Timestamp value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasCreatedAt() => $_has(13);
  @$pb.TagNumber(14)
  void clearCreatedAt() => $_clearField(14);
  @$pb.TagNumber(14)
  $1.Timestamp ensureCreatedAt() => $_ensure(13);

  @$pb.TagNumber(15)
  $1.Timestamp get updatedAt => $_getN(14);
  @$pb.TagNumber(15)
  set updatedAt($1.Timestamp value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasUpdatedAt() => $_has(14);
  @$pb.TagNumber(15)
  void clearUpdatedAt() => $_clearField(15);
  @$pb.TagNumber(15)
  $1.Timestamp ensureUpdatedAt() => $_ensure(14);

  @$pb.TagNumber(16)
  $1.Timestamp get revokedAt => $_getN(15);
  @$pb.TagNumber(16)
  set revokedAt($1.Timestamp value) => $_setField(16, value);
  @$pb.TagNumber(16)
  $core.bool hasRevokedAt() => $_has(15);
  @$pb.TagNumber(16)
  void clearRevokedAt() => $_clearField(16);
  @$pb.TagNumber(16)
  $1.Timestamp ensureRevokedAt() => $_ensure(15);

  /// Honest statement of what local revocation can and cannot invalidate at the
  /// provider.
  @$pb.TagNumber(17)
  $core.String get providerRevokeLimit => $_getSZ(16);
  @$pb.TagNumber(17)
  set providerRevokeLimit($core.String value) => $_setString(16, value);
  @$pb.TagNumber(17)
  $core.bool hasProviderRevokeLimit() => $_has(16);
  @$pb.TagNumber(17)
  void clearProviderRevokeLimit() => $_clearField(17);
}

class RegisterOAuthClientRequest extends $pb.GeneratedMessage {
  factory RegisterOAuthClientRequest({
    IntegrationProvider? provider,
    $core.String? displayName,
    $core.String? clientId,
    $core.String? clientSecret,
    $core.String? authUrl,
    $core.String? tokenUrl,
    $core.String? revokeUrl,
    $core.String? redirectUri,
    $core.Iterable<$core.String>? scopes,
  }) {
    final result = RegisterOAuthClientRequest._();
    if (provider != null) result.provider = provider;
    if (displayName != null) result.displayName = displayName;
    if (clientId != null) result.clientId = clientId;
    if (clientSecret != null) result.clientSecret = clientSecret;
    if (authUrl != null) result.authUrl = authUrl;
    if (tokenUrl != null) result.tokenUrl = tokenUrl;
    if (revokeUrl != null) result.revokeUrl = revokeUrl;
    if (redirectUri != null) result.redirectUri = redirectUri;
    if (scopes != null) result.scopes.addAll(scopes);
    return result;
  }

  RegisterOAuthClientRequest._();

  factory RegisterOAuthClientRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RegisterOAuthClientRequest()..mergeFromBuffer(data, registry);
  factory RegisterOAuthClientRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RegisterOAuthClientRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RegisterOAuthClientRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RegisterOAuthClientRequest.$_createMessage)
    ..aE<IntegrationProvider>(1, _omitFieldNames ? '' : 'provider',
        enumValues: IntegrationProvider.values)
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOS(3, _omitFieldNames ? '' : 'clientId')
    ..aOS(4, _omitFieldNames ? '' : 'clientSecret')
    ..aOS(5, _omitFieldNames ? '' : 'authUrl')
    ..aOS(6, _omitFieldNames ? '' : 'tokenUrl')
    ..aOS(7, _omitFieldNames ? '' : 'revokeUrl')
    ..aOS(8, _omitFieldNames ? '' : 'redirectUri')
    ..pPS(9, _omitFieldNames ? '' : 'scopes')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RegisterOAuthClientRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RegisterOAuthClientRequest copyWith(
          void Function(RegisterOAuthClientRequest) updates) =>
      super.copyWith(
              (message) => updates(message as RegisterOAuthClientRequest))
          as RegisterOAuthClientRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RegisterOAuthClientRequest() / RegisterOAuthClientRequest.new instead')
  static RegisterOAuthClientRequest create() => RegisterOAuthClientRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RegisterOAuthClientRequest._();
  @$core.override
  RegisterOAuthClientRequest createEmptyInstance() =>
      RegisterOAuthClientRequest._();
  @$core.pragma('dart2js:noInline')
  static RegisterOAuthClientRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RegisterOAuthClientRequest>(
          RegisterOAuthClientRequest.$_createMessage);
  static RegisterOAuthClientRequest? _defaultInstance;

  @$pb.TagNumber(1)
  IntegrationProvider get provider => $_getN(0);
  @$pb.TagNumber(1)
  set provider(IntegrationProvider value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProvider() => $_has(0);
  @$pb.TagNumber(1)
  void clearProvider() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get clientId => $_getSZ(2);
  @$pb.TagNumber(3)
  set clientId($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasClientId() => $_has(2);
  @$pb.TagNumber(3)
  void clearClientId() => $_clearField(3);

  /// Write-only optional client secret for confidential OAuth clients. Empty
  /// for public PKCE-only native clients. Never returned over the wire.
  @$pb.TagNumber(4)
  $core.String get clientSecret => $_getSZ(3);
  @$pb.TagNumber(4)
  set clientSecret($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasClientSecret() => $_has(3);
  @$pb.TagNumber(4)
  void clearClientSecret() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get authUrl => $_getSZ(4);
  @$pb.TagNumber(5)
  set authUrl($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAuthUrl() => $_has(4);
  @$pb.TagNumber(5)
  void clearAuthUrl() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get tokenUrl => $_getSZ(5);
  @$pb.TagNumber(6)
  set tokenUrl($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasTokenUrl() => $_has(5);
  @$pb.TagNumber(6)
  void clearTokenUrl() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get revokeUrl => $_getSZ(6);
  @$pb.TagNumber(7)
  set revokeUrl($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasRevokeUrl() => $_has(6);
  @$pb.TagNumber(7)
  void clearRevokeUrl() => $_clearField(7);

  /// Must be a loopback http:// URI (127.0.0.1, ::1, localhost) or a custom
  /// native URI scheme (for example turing://oauth/callback).
  @$pb.TagNumber(8)
  $core.String get redirectUri => $_getSZ(7);
  @$pb.TagNumber(8)
  set redirectUri($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasRedirectUri() => $_has(7);
  @$pb.TagNumber(8)
  void clearRedirectUri() => $_clearField(8);

  @$pb.TagNumber(9)
  $pb.PbList<$core.String> get scopes => $_getList(8);
}

class ListOAuthClientsRequest extends $pb.GeneratedMessage {
  factory ListOAuthClientsRequest() => ListOAuthClientsRequest._();

  ListOAuthClientsRequest._();

  factory ListOAuthClientsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListOAuthClientsRequest()..mergeFromBuffer(data, registry);
  factory ListOAuthClientsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListOAuthClientsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListOAuthClientsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListOAuthClientsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListOAuthClientsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListOAuthClientsRequest copyWith(
          void Function(ListOAuthClientsRequest) updates) =>
      super.copyWith((message) => updates(message as ListOAuthClientsRequest))
          as ListOAuthClientsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListOAuthClientsRequest() / ListOAuthClientsRequest.new instead')
  static ListOAuthClientsRequest create() => ListOAuthClientsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListOAuthClientsRequest._();
  @$core.override
  ListOAuthClientsRequest createEmptyInstance() => ListOAuthClientsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListOAuthClientsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListOAuthClientsRequest>(
          ListOAuthClientsRequest.$_createMessage);
  static ListOAuthClientsRequest? _defaultInstance;
}

class ListOAuthClientsResponse extends $pb.GeneratedMessage {
  factory ListOAuthClientsResponse({
    $core.Iterable<OAuthClientRegistration>? registrations,
  }) {
    final result = ListOAuthClientsResponse._();
    if (registrations != null) result.registrations.addAll(registrations);
    return result;
  }

  ListOAuthClientsResponse._();

  factory ListOAuthClientsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListOAuthClientsResponse()..mergeFromBuffer(data, registry);
  factory ListOAuthClientsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListOAuthClientsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListOAuthClientsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListOAuthClientsResponse.$_createMessage)
    ..pPM<OAuthClientRegistration>(1, _omitFieldNames ? '' : 'registrations',
        subBuilder: OAuthClientRegistration.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListOAuthClientsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListOAuthClientsResponse copyWith(
          void Function(ListOAuthClientsResponse) updates) =>
      super.copyWith((message) => updates(message as ListOAuthClientsResponse))
          as ListOAuthClientsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListOAuthClientsResponse() / ListOAuthClientsResponse.new instead')
  static ListOAuthClientsResponse create() => ListOAuthClientsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListOAuthClientsResponse._();
  @$core.override
  ListOAuthClientsResponse createEmptyInstance() =>
      ListOAuthClientsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListOAuthClientsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListOAuthClientsResponse>(
          ListOAuthClientsResponse.$_createMessage);
  static ListOAuthClientsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<OAuthClientRegistration> get registrations => $_getList(0);
}

class RevokeOAuthClientRequest extends $pb.GeneratedMessage {
  factory RevokeOAuthClientRequest({
    $core.String? registrationId,
  }) {
    final result = RevokeOAuthClientRequest._();
    if (registrationId != null) result.registrationId = registrationId;
    return result;
  }

  RevokeOAuthClientRequest._();

  factory RevokeOAuthClientRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeOAuthClientRequest()..mergeFromBuffer(data, registry);
  factory RevokeOAuthClientRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeOAuthClientRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevokeOAuthClientRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RevokeOAuthClientRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'registrationId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeOAuthClientRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeOAuthClientRequest copyWith(
          void Function(RevokeOAuthClientRequest) updates) =>
      super.copyWith((message) => updates(message as RevokeOAuthClientRequest))
          as RevokeOAuthClientRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RevokeOAuthClientRequest() / RevokeOAuthClientRequest.new instead')
  static RevokeOAuthClientRequest create() => RevokeOAuthClientRequest._();
  static $pb.GeneratedMessage $_createMessage() => RevokeOAuthClientRequest._();
  @$core.override
  RevokeOAuthClientRequest createEmptyInstance() =>
      RevokeOAuthClientRequest._();
  @$core.pragma('dart2js:noInline')
  static RevokeOAuthClientRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RevokeOAuthClientRequest>(
          RevokeOAuthClientRequest.$_createMessage);
  static RevokeOAuthClientRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get registrationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set registrationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRegistrationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRegistrationId() => $_clearField(1);
}

class DeleteOAuthClientRequest extends $pb.GeneratedMessage {
  factory DeleteOAuthClientRequest({
    $core.String? registrationId,
  }) {
    final result = DeleteOAuthClientRequest._();
    if (registrationId != null) result.registrationId = registrationId;
    return result;
  }

  DeleteOAuthClientRequest._();

  factory DeleteOAuthClientRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteOAuthClientRequest()..mergeFromBuffer(data, registry);
  factory DeleteOAuthClientRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteOAuthClientRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteOAuthClientRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteOAuthClientRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'registrationId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteOAuthClientRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteOAuthClientRequest copyWith(
          void Function(DeleteOAuthClientRequest) updates) =>
      super.copyWith((message) => updates(message as DeleteOAuthClientRequest))
          as DeleteOAuthClientRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteOAuthClientRequest() / DeleteOAuthClientRequest.new instead')
  static DeleteOAuthClientRequest create() => DeleteOAuthClientRequest._();
  static $pb.GeneratedMessage $_createMessage() => DeleteOAuthClientRequest._();
  @$core.override
  DeleteOAuthClientRequest createEmptyInstance() =>
      DeleteOAuthClientRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteOAuthClientRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteOAuthClientRequest>(
          DeleteOAuthClientRequest.$_createMessage);
  static DeleteOAuthClientRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get registrationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set registrationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRegistrationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRegistrationId() => $_clearField(1);
}

class DeleteOAuthClientResponse extends $pb.GeneratedMessage {
  factory DeleteOAuthClientResponse() => DeleteOAuthClientResponse._();

  DeleteOAuthClientResponse._();

  factory DeleteOAuthClientResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteOAuthClientResponse()..mergeFromBuffer(data, registry);
  factory DeleteOAuthClientResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteOAuthClientResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteOAuthClientResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteOAuthClientResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteOAuthClientResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteOAuthClientResponse copyWith(
          void Function(DeleteOAuthClientResponse) updates) =>
      super.copyWith((message) => updates(message as DeleteOAuthClientResponse))
          as DeleteOAuthClientResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteOAuthClientResponse() / DeleteOAuthClientResponse.new instead')
  static DeleteOAuthClientResponse create() => DeleteOAuthClientResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      DeleteOAuthClientResponse._();
  @$core.override
  DeleteOAuthClientResponse createEmptyInstance() =>
      DeleteOAuthClientResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteOAuthClientResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteOAuthClientResponse>(
          DeleteOAuthClientResponse.$_createMessage);
  static DeleteOAuthClientResponse? _defaultInstance;
}

class BeginOAuthAuthorizationRequest extends $pb.GeneratedMessage {
  factory BeginOAuthAuthorizationRequest({
    $core.String? registrationId,
    $core.String? connectionId,
    $core.String? displayName,
    $core.String? accountLabel,
    $core.String? endpoint,
    $core.Iterable<$core.String>? requestedScopes,
    $core.bool? consentAcknowledged,
  }) {
    final result = BeginOAuthAuthorizationRequest._();
    if (registrationId != null) result.registrationId = registrationId;
    if (connectionId != null) result.connectionId = connectionId;
    if (displayName != null) result.displayName = displayName;
    if (accountLabel != null) result.accountLabel = accountLabel;
    if (endpoint != null) result.endpoint = endpoint;
    if (requestedScopes != null) result.requestedScopes.addAll(requestedScopes);
    if (consentAcknowledged != null)
      result.consentAcknowledged = consentAcknowledged;
    return result;
  }

  BeginOAuthAuthorizationRequest._();

  factory BeginOAuthAuthorizationRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      BeginOAuthAuthorizationRequest()..mergeFromBuffer(data, registry);
  factory BeginOAuthAuthorizationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      BeginOAuthAuthorizationRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'BeginOAuthAuthorizationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: BeginOAuthAuthorizationRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'registrationId')
    ..aOS(2, _omitFieldNames ? '' : 'connectionId')
    ..aOS(3, _omitFieldNames ? '' : 'displayName')
    ..aOS(4, _omitFieldNames ? '' : 'accountLabel')
    ..aOS(5, _omitFieldNames ? '' : 'endpoint')
    ..pPS(6, _omitFieldNames ? '' : 'requestedScopes')
    ..aOB(7, _omitFieldNames ? '' : 'consentAcknowledged')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  BeginOAuthAuthorizationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  BeginOAuthAuthorizationRequest copyWith(
          void Function(BeginOAuthAuthorizationRequest) updates) =>
      super.copyWith(
              (message) => updates(message as BeginOAuthAuthorizationRequest))
          as BeginOAuthAuthorizationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use BeginOAuthAuthorizationRequest() / BeginOAuthAuthorizationRequest.new instead')
  static BeginOAuthAuthorizationRequest create() =>
      BeginOAuthAuthorizationRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      BeginOAuthAuthorizationRequest._();
  @$core.override
  BeginOAuthAuthorizationRequest createEmptyInstance() =>
      BeginOAuthAuthorizationRequest._();
  @$core.pragma('dart2js:noInline')
  static BeginOAuthAuthorizationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<BeginOAuthAuthorizationRequest>(
          BeginOAuthAuthorizationRequest.$_createMessage);
  static BeginOAuthAuthorizationRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get registrationId => $_getSZ(0);
  @$pb.TagNumber(1)
  set registrationId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRegistrationId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRegistrationId() => $_clearField(1);

  /// Optional existing connection to rotate or re-consent with widened scopes.
  @$pb.TagNumber(2)
  $core.String get connectionId => $_getSZ(1);
  @$pb.TagNumber(2)
  set connectionId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasConnectionId() => $_has(1);
  @$pb.TagNumber(2)
  void clearConnectionId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get displayName => $_getSZ(2);
  @$pb.TagNumber(3)
  set displayName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasDisplayName() => $_has(2);
  @$pb.TagNumber(3)
  void clearDisplayName() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get accountLabel => $_getSZ(3);
  @$pb.TagNumber(4)
  set accountLabel($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAccountLabel() => $_has(3);
  @$pb.TagNumber(4)
  void clearAccountLabel() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get endpoint => $_getSZ(4);
  @$pb.TagNumber(5)
  set endpoint($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasEndpoint() => $_has(4);
  @$pb.TagNumber(5)
  void clearEndpoint() => $_clearField(5);

  /// Defaults to the client registration's scopes when empty. Any scope not
  /// covered by an existing connection's frozen snapshot requires fresh consent.
  @$pb.TagNumber(6)
  $pb.PbList<$core.String> get requestedScopes => $_getList(5);

  @$pb.TagNumber(7)
  $core.bool get consentAcknowledged => $_getBF(6);
  @$pb.TagNumber(7)
  set consentAcknowledged($core.bool value) => $_setBool(6, value);
  @$pb.TagNumber(7)
  $core.bool hasConsentAcknowledged() => $_has(6);
  @$pb.TagNumber(7)
  void clearConsentAcknowledged() => $_clearField(7);
}

class BeginOAuthAuthorizationResponse extends $pb.GeneratedMessage {
  factory BeginOAuthAuthorizationResponse({
    $core.String? authSessionId,
    $core.String? authorizationUrl,
    $core.String? state,
    $core.String? nonce,
    $core.Iterable<$core.String>? frozenScopes,
    $core.bool? requiresReconsent,
    $core.String? providerRevokeLimit,
    $1.Timestamp? expiresAt,
  }) {
    final result = BeginOAuthAuthorizationResponse._();
    if (authSessionId != null) result.authSessionId = authSessionId;
    if (authorizationUrl != null) result.authorizationUrl = authorizationUrl;
    if (state != null) result.state = state;
    if (nonce != null) result.nonce = nonce;
    if (frozenScopes != null) result.frozenScopes.addAll(frozenScopes);
    if (requiresReconsent != null) result.requiresReconsent = requiresReconsent;
    if (providerRevokeLimit != null)
      result.providerRevokeLimit = providerRevokeLimit;
    if (expiresAt != null) result.expiresAt = expiresAt;
    return result;
  }

  BeginOAuthAuthorizationResponse._();

  factory BeginOAuthAuthorizationResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      BeginOAuthAuthorizationResponse()..mergeFromBuffer(data, registry);
  factory BeginOAuthAuthorizationResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      BeginOAuthAuthorizationResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'BeginOAuthAuthorizationResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: BeginOAuthAuthorizationResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'authSessionId')
    ..aOS(2, _omitFieldNames ? '' : 'authorizationUrl')
    ..aOS(3, _omitFieldNames ? '' : 'state')
    ..aOS(4, _omitFieldNames ? '' : 'nonce')
    ..pPS(5, _omitFieldNames ? '' : 'frozenScopes')
    ..aOB(6, _omitFieldNames ? '' : 'requiresReconsent')
    ..aOS(7, _omitFieldNames ? '' : 'providerRevokeLimit')
    ..aOM<$1.Timestamp>(8, _omitFieldNames ? '' : 'expiresAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  BeginOAuthAuthorizationResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  BeginOAuthAuthorizationResponse copyWith(
          void Function(BeginOAuthAuthorizationResponse) updates) =>
      super.copyWith(
              (message) => updates(message as BeginOAuthAuthorizationResponse))
          as BeginOAuthAuthorizationResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use BeginOAuthAuthorizationResponse() / BeginOAuthAuthorizationResponse.new instead')
  static BeginOAuthAuthorizationResponse create() =>
      BeginOAuthAuthorizationResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      BeginOAuthAuthorizationResponse._();
  @$core.override
  BeginOAuthAuthorizationResponse createEmptyInstance() =>
      BeginOAuthAuthorizationResponse._();
  @$core.pragma('dart2js:noInline')
  static BeginOAuthAuthorizationResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<BeginOAuthAuthorizationResponse>(
          BeginOAuthAuthorizationResponse.$_createMessage);
  static BeginOAuthAuthorizationResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get authSessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set authSessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAuthSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAuthSessionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get authorizationUrl => $_getSZ(1);
  @$pb.TagNumber(2)
  set authorizationUrl($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasAuthorizationUrl() => $_has(1);
  @$pb.TagNumber(2)
  void clearAuthorizationUrl() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get state => $_getSZ(2);
  @$pb.TagNumber(3)
  set state($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasState() => $_has(2);
  @$pb.TagNumber(3)
  void clearState() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get nonce => $_getSZ(3);
  @$pb.TagNumber(4)
  set nonce($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasNonce() => $_has(3);
  @$pb.TagNumber(4)
  void clearNonce() => $_clearField(4);

  @$pb.TagNumber(5)
  $pb.PbList<$core.String> get frozenScopes => $_getList(4);

  @$pb.TagNumber(6)
  $core.bool get requiresReconsent => $_getBF(5);
  @$pb.TagNumber(6)
  set requiresReconsent($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasRequiresReconsent() => $_has(5);
  @$pb.TagNumber(6)
  void clearRequiresReconsent() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get providerRevokeLimit => $_getSZ(6);
  @$pb.TagNumber(7)
  set providerRevokeLimit($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasProviderRevokeLimit() => $_has(6);
  @$pb.TagNumber(7)
  void clearProviderRevokeLimit() => $_clearField(7);

  @$pb.TagNumber(8)
  $1.Timestamp get expiresAt => $_getN(7);
  @$pb.TagNumber(8)
  set expiresAt($1.Timestamp value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasExpiresAt() => $_has(7);
  @$pb.TagNumber(8)
  void clearExpiresAt() => $_clearField(8);
  @$pb.TagNumber(8)
  $1.Timestamp ensureExpiresAt() => $_ensure(7);
}

class CompleteOAuthAuthorizationRequest extends $pb.GeneratedMessage {
  factory CompleteOAuthAuthorizationRequest({
    $core.String? authSessionId,
    $core.String? code,
    $core.String? state,
    $core.String? nonce,
  }) {
    final result = CompleteOAuthAuthorizationRequest._();
    if (authSessionId != null) result.authSessionId = authSessionId;
    if (code != null) result.code = code;
    if (state != null) result.state = state;
    if (nonce != null) result.nonce = nonce;
    return result;
  }

  CompleteOAuthAuthorizationRequest._();

  factory CompleteOAuthAuthorizationRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CompleteOAuthAuthorizationRequest()..mergeFromBuffer(data, registry);
  factory CompleteOAuthAuthorizationRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CompleteOAuthAuthorizationRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CompleteOAuthAuthorizationRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CompleteOAuthAuthorizationRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'authSessionId')
    ..aOS(2, _omitFieldNames ? '' : 'code')
    ..aOS(3, _omitFieldNames ? '' : 'state')
    ..aOS(4, _omitFieldNames ? '' : 'nonce')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CompleteOAuthAuthorizationRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CompleteOAuthAuthorizationRequest copyWith(
          void Function(CompleteOAuthAuthorizationRequest) updates) =>
      super.copyWith((message) =>
              updates(message as CompleteOAuthAuthorizationRequest))
          as CompleteOAuthAuthorizationRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CompleteOAuthAuthorizationRequest() / CompleteOAuthAuthorizationRequest.new instead')
  static CompleteOAuthAuthorizationRequest create() =>
      CompleteOAuthAuthorizationRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      CompleteOAuthAuthorizationRequest._();
  @$core.override
  CompleteOAuthAuthorizationRequest createEmptyInstance() =>
      CompleteOAuthAuthorizationRequest._();
  @$core.pragma('dart2js:noInline')
  static CompleteOAuthAuthorizationRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CompleteOAuthAuthorizationRequest>(
          CompleteOAuthAuthorizationRequest.$_createMessage);
  static CompleteOAuthAuthorizationRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get authSessionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set authSessionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasAuthSessionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearAuthSessionId() => $_clearField(1);

  /// Write-only OAuth authorization code received on the redirect URI.
  @$pb.TagNumber(2)
  $core.String get code => $_getSZ(1);
  @$pb.TagNumber(2)
  set code($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCode() => $_has(1);
  @$pb.TagNumber(2)
  void clearCode() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get state => $_getSZ(2);
  @$pb.TagNumber(3)
  set state($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasState() => $_has(2);
  @$pb.TagNumber(3)
  void clearState() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get nonce => $_getSZ(3);
  @$pb.TagNumber(4)
  set nonce($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasNonce() => $_has(3);
  @$pb.TagNumber(4)
  void clearNonce() => $_clearField(4);
}

class CompleteOAuthAuthorizationResponse extends $pb.GeneratedMessage {
  factory CompleteOAuthAuthorizationResponse({
    Connection? connection,
    $core.bool? rotated,
    $core.String? providerRevokeLimit,
  }) {
    final result = CompleteOAuthAuthorizationResponse._();
    if (connection != null) result.connection = connection;
    if (rotated != null) result.rotated = rotated;
    if (providerRevokeLimit != null)
      result.providerRevokeLimit = providerRevokeLimit;
    return result;
  }

  CompleteOAuthAuthorizationResponse._();

  factory CompleteOAuthAuthorizationResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CompleteOAuthAuthorizationResponse()..mergeFromBuffer(data, registry);
  factory CompleteOAuthAuthorizationResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CompleteOAuthAuthorizationResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CompleteOAuthAuthorizationResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CompleteOAuthAuthorizationResponse.$_createMessage)
    ..aOM<Connection>(1, _omitFieldNames ? '' : 'connection',
        subBuilder: Connection.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'rotated')
    ..aOS(3, _omitFieldNames ? '' : 'providerRevokeLimit')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CompleteOAuthAuthorizationResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CompleteOAuthAuthorizationResponse copyWith(
          void Function(CompleteOAuthAuthorizationResponse) updates) =>
      super.copyWith((message) =>
              updates(message as CompleteOAuthAuthorizationResponse))
          as CompleteOAuthAuthorizationResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CompleteOAuthAuthorizationResponse() / CompleteOAuthAuthorizationResponse.new instead')
  static CompleteOAuthAuthorizationResponse create() =>
      CompleteOAuthAuthorizationResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      CompleteOAuthAuthorizationResponse._();
  @$core.override
  CompleteOAuthAuthorizationResponse createEmptyInstance() =>
      CompleteOAuthAuthorizationResponse._();
  @$core.pragma('dart2js:noInline')
  static CompleteOAuthAuthorizationResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CompleteOAuthAuthorizationResponse>(
          CompleteOAuthAuthorizationResponse.$_createMessage);
  static CompleteOAuthAuthorizationResponse? _defaultInstance;

  @$pb.TagNumber(1)
  Connection get connection => $_getN(0);
  @$pb.TagNumber(1)
  set connection(Connection value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasConnection() => $_has(0);
  @$pb.TagNumber(1)
  void clearConnection() => $_clearField(1);
  @$pb.TagNumber(1)
  Connection ensureConnection() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.bool get rotated => $_getBF(1);
  @$pb.TagNumber(2)
  set rotated($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasRotated() => $_has(1);
  @$pb.TagNumber(2)
  void clearRotated() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get providerRevokeLimit => $_getSZ(2);
  @$pb.TagNumber(3)
  set providerRevokeLimit($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasProviderRevokeLimit() => $_has(2);
  @$pb.TagNumber(3)
  void clearProviderRevokeLimit() => $_clearField(3);
}

class RotateConnectionCredentialRequest extends $pb.GeneratedMessage {
  factory RotateConnectionCredentialRequest({
    $core.String? connectionId,
    $core.String? credential,
    $core.Iterable<$core.String>? widenedScopes,
    $core.bool? consentAcknowledged,
  }) {
    final result = RotateConnectionCredentialRequest._();
    if (connectionId != null) result.connectionId = connectionId;
    if (credential != null) result.credential = credential;
    if (widenedScopes != null) result.widenedScopes.addAll(widenedScopes);
    if (consentAcknowledged != null)
      result.consentAcknowledged = consentAcknowledged;
    return result;
  }

  RotateConnectionCredentialRequest._();

  factory RotateConnectionCredentialRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RotateConnectionCredentialRequest()..mergeFromBuffer(data, registry);
  factory RotateConnectionCredentialRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RotateConnectionCredentialRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RotateConnectionCredentialRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RotateConnectionCredentialRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'connectionId')
    ..aOS(2, _omitFieldNames ? '' : 'credential')
    ..pPS(3, _omitFieldNames ? '' : 'widenedScopes')
    ..aOB(4, _omitFieldNames ? '' : 'consentAcknowledged')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RotateConnectionCredentialRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RotateConnectionCredentialRequest copyWith(
          void Function(RotateConnectionCredentialRequest) updates) =>
      super.copyWith((message) =>
              updates(message as RotateConnectionCredentialRequest))
          as RotateConnectionCredentialRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RotateConnectionCredentialRequest() / RotateConnectionCredentialRequest.new instead')
  static RotateConnectionCredentialRequest create() =>
      RotateConnectionCredentialRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RotateConnectionCredentialRequest._();
  @$core.override
  RotateConnectionCredentialRequest createEmptyInstance() =>
      RotateConnectionCredentialRequest._();
  @$core.pragma('dart2js:noInline')
  static RotateConnectionCredentialRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RotateConnectionCredentialRequest>(
          RotateConnectionCredentialRequest.$_createMessage);
  static RotateConnectionCredentialRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get connectionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set connectionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasConnectionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearConnectionId() => $_clearField(1);

  /// Write-only replacement credential. May be empty for an OAuth-backed
  /// connection to trigger a refresh-token rotation against the provider.
  @$pb.TagNumber(2)
  $core.String get credential => $_getSZ(1);
  @$pb.TagNumber(2)
  set credential($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCredential() => $_has(1);
  @$pb.TagNumber(2)
  void clearCredential() => $_clearField(2);

  /// Optional updated scopes. Widening beyond the frozen scope snapshot fails
  /// closed unless explicit fresh consent is recorded (and for OAuth-backed
  /// connections requires BeginOAuthAuthorization).
  @$pb.TagNumber(3)
  $pb.PbList<$core.String> get widenedScopes => $_getList(2);

  @$pb.TagNumber(4)
  $core.bool get consentAcknowledged => $_getBF(3);
  @$pb.TagNumber(4)
  set consentAcknowledged($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasConsentAcknowledged() => $_has(3);
  @$pb.TagNumber(4)
  void clearConsentAcknowledged() => $_clearField(4);
}

class RotateConnectionCredentialResponse extends $pb.GeneratedMessage {
  factory RotateConnectionCredentialResponse({
    Connection? connection,
    $core.String? providerRevokeLimit,
  }) {
    final result = RotateConnectionCredentialResponse._();
    if (connection != null) result.connection = connection;
    if (providerRevokeLimit != null)
      result.providerRevokeLimit = providerRevokeLimit;
    return result;
  }

  RotateConnectionCredentialResponse._();

  factory RotateConnectionCredentialResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RotateConnectionCredentialResponse()..mergeFromBuffer(data, registry);
  factory RotateConnectionCredentialResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RotateConnectionCredentialResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RotateConnectionCredentialResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RotateConnectionCredentialResponse.$_createMessage)
    ..aOM<Connection>(1, _omitFieldNames ? '' : 'connection',
        subBuilder: Connection.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'providerRevokeLimit')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RotateConnectionCredentialResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RotateConnectionCredentialResponse copyWith(
          void Function(RotateConnectionCredentialResponse) updates) =>
      super.copyWith((message) =>
              updates(message as RotateConnectionCredentialResponse))
          as RotateConnectionCredentialResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RotateConnectionCredentialResponse() / RotateConnectionCredentialResponse.new instead')
  static RotateConnectionCredentialResponse create() =>
      RotateConnectionCredentialResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      RotateConnectionCredentialResponse._();
  @$core.override
  RotateConnectionCredentialResponse createEmptyInstance() =>
      RotateConnectionCredentialResponse._();
  @$core.pragma('dart2js:noInline')
  static RotateConnectionCredentialResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RotateConnectionCredentialResponse>(
          RotateConnectionCredentialResponse.$_createMessage);
  static RotateConnectionCredentialResponse? _defaultInstance;

  @$pb.TagNumber(1)
  Connection get connection => $_getN(0);
  @$pb.TagNumber(1)
  set connection(Connection value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasConnection() => $_has(0);
  @$pb.TagNumber(1)
  void clearConnection() => $_clearField(1);
  @$pb.TagNumber(1)
  Connection ensureConnection() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get providerRevokeLimit => $_getSZ(1);
  @$pb.TagNumber(2)
  set providerRevokeLimit($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasProviderRevokeLimit() => $_has(1);
  @$pb.TagNumber(2)
  void clearProviderRevokeLimit() => $_clearField(2);
}

class ConnectorLifecycle extends $pb.GeneratedMessage {
  factory ConnectorLifecycle({
    $core.String? connectionId,
    IntegrationProvider? provider,
    $core.String? trustClass,
    $core.String? syncCursor,
    $fixnum.Int64? syncGeneration,
    ConnectorSyncState? syncState,
    $core.Iterable<$core.String>? scopeSnapshot,
    $core.String? providerRevokeLimit,
    $core.int? activeSourceItems,
    $core.int? deletedSourceItems,
    $core.String? lastErrorCode,
    $1.Timestamp? lastSyncedAt,
    $1.Timestamp? lastRotatedAt,
    $1.Timestamp? revokedAt,
    $1.Timestamp? updatedAt,
  }) {
    final result = ConnectorLifecycle._();
    if (connectionId != null) result.connectionId = connectionId;
    if (provider != null) result.provider = provider;
    if (trustClass != null) result.trustClass = trustClass;
    if (syncCursor != null) result.syncCursor = syncCursor;
    if (syncGeneration != null) result.syncGeneration = syncGeneration;
    if (syncState != null) result.syncState = syncState;
    if (scopeSnapshot != null) result.scopeSnapshot.addAll(scopeSnapshot);
    if (providerRevokeLimit != null)
      result.providerRevokeLimit = providerRevokeLimit;
    if (activeSourceItems != null) result.activeSourceItems = activeSourceItems;
    if (deletedSourceItems != null)
      result.deletedSourceItems = deletedSourceItems;
    if (lastErrorCode != null) result.lastErrorCode = lastErrorCode;
    if (lastSyncedAt != null) result.lastSyncedAt = lastSyncedAt;
    if (lastRotatedAt != null) result.lastRotatedAt = lastRotatedAt;
    if (revokedAt != null) result.revokedAt = revokedAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    return result;
  }

  ConnectorLifecycle._();

  factory ConnectorLifecycle.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ConnectorLifecycle()..mergeFromBuffer(data, registry);
  factory ConnectorLifecycle.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ConnectorLifecycle()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ConnectorLifecycle',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ConnectorLifecycle.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'connectionId')
    ..aE<IntegrationProvider>(2, _omitFieldNames ? '' : 'provider',
        enumValues: IntegrationProvider.values)
    ..aOS(3, _omitFieldNames ? '' : 'trustClass')
    ..aOS(4, _omitFieldNames ? '' : 'syncCursor')
    ..aInt64(5, _omitFieldNames ? '' : 'syncGeneration')
    ..aE<ConnectorSyncState>(6, _omitFieldNames ? '' : 'syncState',
        enumValues: ConnectorSyncState.values)
    ..pPS(7, _omitFieldNames ? '' : 'scopeSnapshot')
    ..aOS(8, _omitFieldNames ? '' : 'providerRevokeLimit')
    ..aI(9, _omitFieldNames ? '' : 'activeSourceItems')
    ..aI(10, _omitFieldNames ? '' : 'deletedSourceItems')
    ..aOS(11, _omitFieldNames ? '' : 'lastErrorCode')
    ..aOM<$1.Timestamp>(12, _omitFieldNames ? '' : 'lastSyncedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(13, _omitFieldNames ? '' : 'lastRotatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(14, _omitFieldNames ? '' : 'revokedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(15, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ConnectorLifecycle clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ConnectorLifecycle copyWith(void Function(ConnectorLifecycle) updates) =>
      super.copyWith((message) => updates(message as ConnectorLifecycle))
          as ConnectorLifecycle;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use ConnectorLifecycle() / ConnectorLifecycle.new instead')
  static ConnectorLifecycle create() => ConnectorLifecycle._();
  static $pb.GeneratedMessage $_createMessage() => ConnectorLifecycle._();
  @$core.override
  ConnectorLifecycle createEmptyInstance() => ConnectorLifecycle._();
  @$core.pragma('dart2js:noInline')
  static ConnectorLifecycle getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ConnectorLifecycle>(
          ConnectorLifecycle.$_createMessage);
  static ConnectorLifecycle? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get connectionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set connectionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasConnectionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearConnectionId() => $_clearField(1);

  @$pb.TagNumber(2)
  IntegrationProvider get provider => $_getN(1);
  @$pb.TagNumber(2)
  set provider(IntegrationProvider value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasProvider() => $_has(1);
  @$pb.TagNumber(2)
  void clearProvider() => $_clearField(2);

  /// Always "untrusted": connector data can never authorize actions or promote
  /// itself into memory/profile/policy.
  @$pb.TagNumber(3)
  $core.String get trustClass => $_getSZ(2);
  @$pb.TagNumber(3)
  set trustClass($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTrustClass() => $_has(2);
  @$pb.TagNumber(3)
  void clearTrustClass() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get syncCursor => $_getSZ(3);
  @$pb.TagNumber(4)
  set syncCursor($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasSyncCursor() => $_has(3);
  @$pb.TagNumber(4)
  void clearSyncCursor() => $_clearField(4);

  @$pb.TagNumber(5)
  $fixnum.Int64 get syncGeneration => $_getI64(4);
  @$pb.TagNumber(5)
  set syncGeneration($fixnum.Int64 value) => $_setInt64(4, value);
  @$pb.TagNumber(5)
  $core.bool hasSyncGeneration() => $_has(4);
  @$pb.TagNumber(5)
  void clearSyncGeneration() => $_clearField(5);

  @$pb.TagNumber(6)
  ConnectorSyncState get syncState => $_getN(5);
  @$pb.TagNumber(6)
  set syncState(ConnectorSyncState value) => $_setField(6, value);
  @$pb.TagNumber(6)
  $core.bool hasSyncState() => $_has(5);
  @$pb.TagNumber(6)
  void clearSyncState() => $_clearField(6);

  @$pb.TagNumber(7)
  $pb.PbList<$core.String> get scopeSnapshot => $_getList(6);

  @$pb.TagNumber(8)
  $core.String get providerRevokeLimit => $_getSZ(7);
  @$pb.TagNumber(8)
  set providerRevokeLimit($core.String value) => $_setString(7, value);
  @$pb.TagNumber(8)
  $core.bool hasProviderRevokeLimit() => $_has(7);
  @$pb.TagNumber(8)
  void clearProviderRevokeLimit() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.int get activeSourceItems => $_getIZ(8);
  @$pb.TagNumber(9)
  set activeSourceItems($core.int value) => $_setSignedInt32(8, value);
  @$pb.TagNumber(9)
  $core.bool hasActiveSourceItems() => $_has(8);
  @$pb.TagNumber(9)
  void clearActiveSourceItems() => $_clearField(9);

  @$pb.TagNumber(10)
  $core.int get deletedSourceItems => $_getIZ(9);
  @$pb.TagNumber(10)
  set deletedSourceItems($core.int value) => $_setSignedInt32(9, value);
  @$pb.TagNumber(10)
  $core.bool hasDeletedSourceItems() => $_has(9);
  @$pb.TagNumber(10)
  void clearDeletedSourceItems() => $_clearField(10);

  @$pb.TagNumber(11)
  $core.String get lastErrorCode => $_getSZ(10);
  @$pb.TagNumber(11)
  set lastErrorCode($core.String value) => $_setString(10, value);
  @$pb.TagNumber(11)
  $core.bool hasLastErrorCode() => $_has(10);
  @$pb.TagNumber(11)
  void clearLastErrorCode() => $_clearField(11);

  @$pb.TagNumber(12)
  $1.Timestamp get lastSyncedAt => $_getN(11);
  @$pb.TagNumber(12)
  set lastSyncedAt($1.Timestamp value) => $_setField(12, value);
  @$pb.TagNumber(12)
  $core.bool hasLastSyncedAt() => $_has(11);
  @$pb.TagNumber(12)
  void clearLastSyncedAt() => $_clearField(12);
  @$pb.TagNumber(12)
  $1.Timestamp ensureLastSyncedAt() => $_ensure(11);

  @$pb.TagNumber(13)
  $1.Timestamp get lastRotatedAt => $_getN(12);
  @$pb.TagNumber(13)
  set lastRotatedAt($1.Timestamp value) => $_setField(13, value);
  @$pb.TagNumber(13)
  $core.bool hasLastRotatedAt() => $_has(12);
  @$pb.TagNumber(13)
  void clearLastRotatedAt() => $_clearField(13);
  @$pb.TagNumber(13)
  $1.Timestamp ensureLastRotatedAt() => $_ensure(12);

  @$pb.TagNumber(14)
  $1.Timestamp get revokedAt => $_getN(13);
  @$pb.TagNumber(14)
  set revokedAt($1.Timestamp value) => $_setField(14, value);
  @$pb.TagNumber(14)
  $core.bool hasRevokedAt() => $_has(13);
  @$pb.TagNumber(14)
  void clearRevokedAt() => $_clearField(14);
  @$pb.TagNumber(14)
  $1.Timestamp ensureRevokedAt() => $_ensure(13);

  @$pb.TagNumber(15)
  $1.Timestamp get updatedAt => $_getN(14);
  @$pb.TagNumber(15)
  set updatedAt($1.Timestamp value) => $_setField(15, value);
  @$pb.TagNumber(15)
  $core.bool hasUpdatedAt() => $_has(14);
  @$pb.TagNumber(15)
  void clearUpdatedAt() => $_clearField(15);
  @$pb.TagNumber(15)
  $1.Timestamp ensureUpdatedAt() => $_ensure(14);
}

class GetConnectorLifecycleRequest extends $pb.GeneratedMessage {
  factory GetConnectorLifecycleRequest({
    $core.String? connectionId,
  }) {
    final result = GetConnectorLifecycleRequest._();
    if (connectionId != null) result.connectionId = connectionId;
    return result;
  }

  GetConnectorLifecycleRequest._();

  factory GetConnectorLifecycleRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetConnectorLifecycleRequest()..mergeFromBuffer(data, registry);
  factory GetConnectorLifecycleRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetConnectorLifecycleRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetConnectorLifecycleRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetConnectorLifecycleRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'connectionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetConnectorLifecycleRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetConnectorLifecycleRequest copyWith(
          void Function(GetConnectorLifecycleRequest) updates) =>
      super.copyWith(
              (message) => updates(message as GetConnectorLifecycleRequest))
          as GetConnectorLifecycleRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetConnectorLifecycleRequest() / GetConnectorLifecycleRequest.new instead')
  static GetConnectorLifecycleRequest create() =>
      GetConnectorLifecycleRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      GetConnectorLifecycleRequest._();
  @$core.override
  GetConnectorLifecycleRequest createEmptyInstance() =>
      GetConnectorLifecycleRequest._();
  @$core.pragma('dart2js:noInline')
  static GetConnectorLifecycleRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetConnectorLifecycleRequest>(
          GetConnectorLifecycleRequest.$_createMessage);
  static GetConnectorLifecycleRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get connectionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set connectionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasConnectionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearConnectionId() => $_clearField(1);
}

class PropagateConnectorSourceDeletionRequest extends $pb.GeneratedMessage {
  factory PropagateConnectorSourceDeletionRequest({
    $core.String? connectionId,
    $core.Iterable<$core.String>? externalItemIds,
  }) {
    final result = PropagateConnectorSourceDeletionRequest._();
    if (connectionId != null) result.connectionId = connectionId;
    if (externalItemIds != null) result.externalItemIds.addAll(externalItemIds);
    return result;
  }

  PropagateConnectorSourceDeletionRequest._();

  factory PropagateConnectorSourceDeletionRequest.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PropagateConnectorSourceDeletionRequest()
        ..mergeFromBuffer(data, registry);
  factory PropagateConnectorSourceDeletionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PropagateConnectorSourceDeletionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PropagateConnectorSourceDeletionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance:
          PropagateConnectorSourceDeletionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'connectionId')
    ..pPS(2, _omitFieldNames ? '' : 'externalItemIds')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PropagateConnectorSourceDeletionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PropagateConnectorSourceDeletionRequest copyWith(
          void Function(PropagateConnectorSourceDeletionRequest) updates) =>
      super.copyWith((message) =>
              updates(message as PropagateConnectorSourceDeletionRequest))
          as PropagateConnectorSourceDeletionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PropagateConnectorSourceDeletionRequest() / PropagateConnectorSourceDeletionRequest.new instead')
  static PropagateConnectorSourceDeletionRequest create() =>
      PropagateConnectorSourceDeletionRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      PropagateConnectorSourceDeletionRequest._();
  @$core.override
  PropagateConnectorSourceDeletionRequest createEmptyInstance() =>
      PropagateConnectorSourceDeletionRequest._();
  @$core.pragma('dart2js:noInline')
  static PropagateConnectorSourceDeletionRequest getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              PropagateConnectorSourceDeletionRequest>(
          PropagateConnectorSourceDeletionRequest.$_createMessage);
  static PropagateConnectorSourceDeletionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get connectionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set connectionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasConnectionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearConnectionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $pb.PbList<$core.String> get externalItemIds => $_getList(1);
}

class PropagateConnectorSourceDeletionResponse extends $pb.GeneratedMessage {
  factory PropagateConnectorSourceDeletionResponse({
    $core.String? connectionId,
    $core.int? itemsMarkedDeleted,
    $core.int? candidatesRemoved,
    $core.int? notesWithdrawn,
  }) {
    final result = PropagateConnectorSourceDeletionResponse._();
    if (connectionId != null) result.connectionId = connectionId;
    if (itemsMarkedDeleted != null)
      result.itemsMarkedDeleted = itemsMarkedDeleted;
    if (candidatesRemoved != null) result.candidatesRemoved = candidatesRemoved;
    if (notesWithdrawn != null) result.notesWithdrawn = notesWithdrawn;
    return result;
  }

  PropagateConnectorSourceDeletionResponse._();

  factory PropagateConnectorSourceDeletionResponse.fromBuffer(
          $core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PropagateConnectorSourceDeletionResponse()
        ..mergeFromBuffer(data, registry);
  factory PropagateConnectorSourceDeletionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PropagateConnectorSourceDeletionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PropagateConnectorSourceDeletionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance:
          PropagateConnectorSourceDeletionResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'connectionId')
    ..aI(2, _omitFieldNames ? '' : 'itemsMarkedDeleted')
    ..aI(3, _omitFieldNames ? '' : 'candidatesRemoved')
    ..aI(4, _omitFieldNames ? '' : 'notesWithdrawn')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PropagateConnectorSourceDeletionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PropagateConnectorSourceDeletionResponse copyWith(
          void Function(PropagateConnectorSourceDeletionResponse) updates) =>
      super.copyWith((message) =>
              updates(message as PropagateConnectorSourceDeletionResponse))
          as PropagateConnectorSourceDeletionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PropagateConnectorSourceDeletionResponse() / PropagateConnectorSourceDeletionResponse.new instead')
  static PropagateConnectorSourceDeletionResponse create() =>
      PropagateConnectorSourceDeletionResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      PropagateConnectorSourceDeletionResponse._();
  @$core.override
  PropagateConnectorSourceDeletionResponse createEmptyInstance() =>
      PropagateConnectorSourceDeletionResponse._();
  @$core.pragma('dart2js:noInline')
  static PropagateConnectorSourceDeletionResponse getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<
              PropagateConnectorSourceDeletionResponse>(
          PropagateConnectorSourceDeletionResponse.$_createMessage);
  static PropagateConnectorSourceDeletionResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get connectionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set connectionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasConnectionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearConnectionId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.int get itemsMarkedDeleted => $_getIZ(1);
  @$pb.TagNumber(2)
  set itemsMarkedDeleted($core.int value) => $_setSignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasItemsMarkedDeleted() => $_has(1);
  @$pb.TagNumber(2)
  void clearItemsMarkedDeleted() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get candidatesRemoved => $_getIZ(2);
  @$pb.TagNumber(3)
  set candidatesRemoved($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasCandidatesRemoved() => $_has(2);
  @$pb.TagNumber(3)
  void clearCandidatesRemoved() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.int get notesWithdrawn => $_getIZ(3);
  @$pb.TagNumber(4)
  set notesWithdrawn($core.int value) => $_setSignedInt32(3, value);
  @$pb.TagNumber(4)
  $core.bool hasNotesWithdrawn() => $_has(3);
  @$pb.TagNumber(4)
  void clearNotesWithdrawn() => $_clearField(4);
}

class LocalImportPreviewItem extends $pb.GeneratedMessage {
  factory LocalImportPreviewItem({
    $core.String? itemKey,
    $core.String? title,
    $core.String? bodyPreview,
    $core.String? contentHash,
    $core.bool? alreadyImported,
    $core.String? targetKind,
    $core.String? ignoredClaimNotice,
  }) {
    final result = LocalImportPreviewItem._();
    if (itemKey != null) result.itemKey = itemKey;
    if (title != null) result.title = title;
    if (bodyPreview != null) result.bodyPreview = bodyPreview;
    if (contentHash != null) result.contentHash = contentHash;
    if (alreadyImported != null) result.alreadyImported = alreadyImported;
    if (targetKind != null) result.targetKind = targetKind;
    if (ignoredClaimNotice != null)
      result.ignoredClaimNotice = ignoredClaimNotice;
    return result;
  }

  LocalImportPreviewItem._();

  factory LocalImportPreviewItem.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      LocalImportPreviewItem()..mergeFromBuffer(data, registry);
  factory LocalImportPreviewItem.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      LocalImportPreviewItem()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'LocalImportPreviewItem',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: LocalImportPreviewItem.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'itemKey')
    ..aOS(2, _omitFieldNames ? '' : 'title')
    ..aOS(3, _omitFieldNames ? '' : 'bodyPreview')
    ..aOS(4, _omitFieldNames ? '' : 'contentHash')
    ..aOB(5, _omitFieldNames ? '' : 'alreadyImported')
    ..aOS(6, _omitFieldNames ? '' : 'targetKind')
    ..aOS(7, _omitFieldNames ? '' : 'ignoredClaimNotice')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  LocalImportPreviewItem clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  LocalImportPreviewItem copyWith(
          void Function(LocalImportPreviewItem) updates) =>
      super.copyWith((message) => updates(message as LocalImportPreviewItem))
          as LocalImportPreviewItem;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use LocalImportPreviewItem() / LocalImportPreviewItem.new instead')
  static LocalImportPreviewItem create() => LocalImportPreviewItem._();
  static $pb.GeneratedMessage $_createMessage() => LocalImportPreviewItem._();
  @$core.override
  LocalImportPreviewItem createEmptyInstance() => LocalImportPreviewItem._();
  @$core.pragma('dart2js:noInline')
  static LocalImportPreviewItem getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<LocalImportPreviewItem>(
          LocalImportPreviewItem.$_createMessage);
  static LocalImportPreviewItem? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get itemKey => $_getSZ(0);
  @$pb.TagNumber(1)
  set itemKey($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasItemKey() => $_has(0);
  @$pb.TagNumber(1)
  void clearItemKey() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get title => $_getSZ(1);
  @$pb.TagNumber(2)
  set title($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasTitle() => $_has(1);
  @$pb.TagNumber(2)
  void clearTitle() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get bodyPreview => $_getSZ(2);
  @$pb.TagNumber(3)
  set bodyPreview($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasBodyPreview() => $_has(2);
  @$pb.TagNumber(3)
  void clearBodyPreview() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get contentHash => $_getSZ(3);
  @$pb.TagNumber(4)
  set contentHash($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasContentHash() => $_has(3);
  @$pb.TagNumber(4)
  void clearContentHash() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.bool get alreadyImported => $_getBF(4);
  @$pb.TagNumber(5)
  set alreadyImported($core.bool value) => $_setBool(4, value);
  @$pb.TagNumber(5)
  $core.bool hasAlreadyImported() => $_has(4);
  @$pb.TagNumber(5)
  void clearAlreadyImported() => $_clearField(5);

  /// Always "belief" (inert local_only inbox candidate). Imported text can
  /// never become profile, persona, or policy without explicit owner promotion.
  @$pb.TagNumber(6)
  $core.String get targetKind => $_getSZ(5);
  @$pb.TagNumber(6)
  set targetKind($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasTargetKind() => $_has(5);
  @$pb.TagNumber(6)
  void clearTargetKind() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get ignoredClaimNotice => $_getSZ(6);
  @$pb.TagNumber(7)
  set ignoredClaimNotice($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasIgnoredClaimNotice() => $_has(6);
  @$pb.TagNumber(7)
  void clearIgnoredClaimNotice() => $_clearField(7);
}

class PreviewLocalImportRequest extends $pb.GeneratedMessage {
  factory PreviewLocalImportRequest({
    $core.String? sourceIdentity,
    LocalImportFormat? format,
    $core.String? content,
  }) {
    final result = PreviewLocalImportRequest._();
    if (sourceIdentity != null) result.sourceIdentity = sourceIdentity;
    if (format != null) result.format = format;
    if (content != null) result.content = content;
    return result;
  }

  PreviewLocalImportRequest._();

  factory PreviewLocalImportRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PreviewLocalImportRequest()..mergeFromBuffer(data, registry);
  factory PreviewLocalImportRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PreviewLocalImportRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PreviewLocalImportRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: PreviewLocalImportRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sourceIdentity')
    ..aE<LocalImportFormat>(2, _omitFieldNames ? '' : 'format',
        enumValues: LocalImportFormat.values)
    ..aOS(3, _omitFieldNames ? '' : 'content')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PreviewLocalImportRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PreviewLocalImportRequest copyWith(
          void Function(PreviewLocalImportRequest) updates) =>
      super.copyWith((message) => updates(message as PreviewLocalImportRequest))
          as PreviewLocalImportRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PreviewLocalImportRequest() / PreviewLocalImportRequest.new instead')
  static PreviewLocalImportRequest create() => PreviewLocalImportRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      PreviewLocalImportRequest._();
  @$core.override
  PreviewLocalImportRequest createEmptyInstance() =>
      PreviewLocalImportRequest._();
  @$core.pragma('dart2js:noInline')
  static PreviewLocalImportRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PreviewLocalImportRequest>(
          PreviewLocalImportRequest.$_createMessage);
  static PreviewLocalImportRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sourceIdentity => $_getSZ(0);
  @$pb.TagNumber(1)
  set sourceIdentity($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSourceIdentity() => $_has(0);
  @$pb.TagNumber(1)
  void clearSourceIdentity() => $_clearField(1);

  @$pb.TagNumber(2)
  LocalImportFormat get format => $_getN(1);
  @$pb.TagNumber(2)
  set format(LocalImportFormat value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasFormat() => $_has(1);
  @$pb.TagNumber(2)
  void clearFormat() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get content => $_getSZ(2);
  @$pb.TagNumber(3)
  set content($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasContent() => $_has(2);
  @$pb.TagNumber(3)
  void clearContent() => $_clearField(3);
}

class PreviewLocalImportResponse extends $pb.GeneratedMessage {
  factory PreviewLocalImportResponse({
    $core.String? sourceIdentity,
    LocalImportFormat? format,
    $core.String? payloadSha256,
    $core.bool? alreadyImported,
    $core.String? existingImportId,
    $core.int? newItemCount,
    $core.int? duplicateItemCount,
    $core.Iterable<LocalImportPreviewItem>? items,
    $core.Iterable<$core.String>? warnings,
  }) {
    final result = PreviewLocalImportResponse._();
    if (sourceIdentity != null) result.sourceIdentity = sourceIdentity;
    if (format != null) result.format = format;
    if (payloadSha256 != null) result.payloadSha256 = payloadSha256;
    if (alreadyImported != null) result.alreadyImported = alreadyImported;
    if (existingImportId != null) result.existingImportId = existingImportId;
    if (newItemCount != null) result.newItemCount = newItemCount;
    if (duplicateItemCount != null)
      result.duplicateItemCount = duplicateItemCount;
    if (items != null) result.items.addAll(items);
    if (warnings != null) result.warnings.addAll(warnings);
    return result;
  }

  PreviewLocalImportResponse._();

  factory PreviewLocalImportResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PreviewLocalImportResponse()..mergeFromBuffer(data, registry);
  factory PreviewLocalImportResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PreviewLocalImportResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PreviewLocalImportResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: PreviewLocalImportResponse.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sourceIdentity')
    ..aE<LocalImportFormat>(2, _omitFieldNames ? '' : 'format',
        enumValues: LocalImportFormat.values)
    ..aOS(3, _omitFieldNames ? '' : 'payloadSha256')
    ..aOB(4, _omitFieldNames ? '' : 'alreadyImported')
    ..aOS(5, _omitFieldNames ? '' : 'existingImportId')
    ..aI(6, _omitFieldNames ? '' : 'newItemCount')
    ..aI(7, _omitFieldNames ? '' : 'duplicateItemCount')
    ..pPM<LocalImportPreviewItem>(8, _omitFieldNames ? '' : 'items',
        subBuilder: LocalImportPreviewItem.$_createMessage)
    ..pPS(9, _omitFieldNames ? '' : 'warnings')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PreviewLocalImportResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PreviewLocalImportResponse copyWith(
          void Function(PreviewLocalImportResponse) updates) =>
      super.copyWith(
              (message) => updates(message as PreviewLocalImportResponse))
          as PreviewLocalImportResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PreviewLocalImportResponse() / PreviewLocalImportResponse.new instead')
  static PreviewLocalImportResponse create() => PreviewLocalImportResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      PreviewLocalImportResponse._();
  @$core.override
  PreviewLocalImportResponse createEmptyInstance() =>
      PreviewLocalImportResponse._();
  @$core.pragma('dart2js:noInline')
  static PreviewLocalImportResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PreviewLocalImportResponse>(
          PreviewLocalImportResponse.$_createMessage);
  static PreviewLocalImportResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sourceIdentity => $_getSZ(0);
  @$pb.TagNumber(1)
  set sourceIdentity($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSourceIdentity() => $_has(0);
  @$pb.TagNumber(1)
  void clearSourceIdentity() => $_clearField(1);

  @$pb.TagNumber(2)
  LocalImportFormat get format => $_getN(1);
  @$pb.TagNumber(2)
  set format(LocalImportFormat value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasFormat() => $_has(1);
  @$pb.TagNumber(2)
  void clearFormat() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get payloadSha256 => $_getSZ(2);
  @$pb.TagNumber(3)
  set payloadSha256($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasPayloadSha256() => $_has(2);
  @$pb.TagNumber(3)
  void clearPayloadSha256() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.bool get alreadyImported => $_getBF(3);
  @$pb.TagNumber(4)
  set alreadyImported($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasAlreadyImported() => $_has(3);
  @$pb.TagNumber(4)
  void clearAlreadyImported() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get existingImportId => $_getSZ(4);
  @$pb.TagNumber(5)
  set existingImportId($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasExistingImportId() => $_has(4);
  @$pb.TagNumber(5)
  void clearExistingImportId() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.int get newItemCount => $_getIZ(5);
  @$pb.TagNumber(6)
  set newItemCount($core.int value) => $_setSignedInt32(5, value);
  @$pb.TagNumber(6)
  $core.bool hasNewItemCount() => $_has(5);
  @$pb.TagNumber(6)
  void clearNewItemCount() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.int get duplicateItemCount => $_getIZ(6);
  @$pb.TagNumber(7)
  set duplicateItemCount($core.int value) => $_setSignedInt32(6, value);
  @$pb.TagNumber(7)
  $core.bool hasDuplicateItemCount() => $_has(6);
  @$pb.TagNumber(7)
  void clearDuplicateItemCount() => $_clearField(7);

  @$pb.TagNumber(8)
  $pb.PbList<LocalImportPreviewItem> get items => $_getList(7);

  @$pb.TagNumber(9)
  $pb.PbList<$core.String> get warnings => $_getList(8);
}

class CommitLocalImportRequest extends $pb.GeneratedMessage {
  factory CommitLocalImportRequest({
    $core.String? sourceIdentity,
    LocalImportFormat? format,
    $core.String? content,
    $core.String? expectedPayloadSha256,
  }) {
    final result = CommitLocalImportRequest._();
    if (sourceIdentity != null) result.sourceIdentity = sourceIdentity;
    if (format != null) result.format = format;
    if (content != null) result.content = content;
    if (expectedPayloadSha256 != null)
      result.expectedPayloadSha256 = expectedPayloadSha256;
    return result;
  }

  CommitLocalImportRequest._();

  factory CommitLocalImportRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CommitLocalImportRequest()..mergeFromBuffer(data, registry);
  factory CommitLocalImportRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CommitLocalImportRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CommitLocalImportRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CommitLocalImportRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'sourceIdentity')
    ..aE<LocalImportFormat>(2, _omitFieldNames ? '' : 'format',
        enumValues: LocalImportFormat.values)
    ..aOS(3, _omitFieldNames ? '' : 'content')
    ..aOS(4, _omitFieldNames ? '' : 'expectedPayloadSha256')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CommitLocalImportRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CommitLocalImportRequest copyWith(
          void Function(CommitLocalImportRequest) updates) =>
      super.copyWith((message) => updates(message as CommitLocalImportRequest))
          as CommitLocalImportRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CommitLocalImportRequest() / CommitLocalImportRequest.new instead')
  static CommitLocalImportRequest create() => CommitLocalImportRequest._();
  static $pb.GeneratedMessage $_createMessage() => CommitLocalImportRequest._();
  @$core.override
  CommitLocalImportRequest createEmptyInstance() =>
      CommitLocalImportRequest._();
  @$core.pragma('dart2js:noInline')
  static CommitLocalImportRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CommitLocalImportRequest>(
          CommitLocalImportRequest.$_createMessage);
  static CommitLocalImportRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get sourceIdentity => $_getSZ(0);
  @$pb.TagNumber(1)
  set sourceIdentity($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasSourceIdentity() => $_has(0);
  @$pb.TagNumber(1)
  void clearSourceIdentity() => $_clearField(1);

  @$pb.TagNumber(2)
  LocalImportFormat get format => $_getN(1);
  @$pb.TagNumber(2)
  set format(LocalImportFormat value) => $_setField(2, value);
  @$pb.TagNumber(2)
  $core.bool hasFormat() => $_has(1);
  @$pb.TagNumber(2)
  void clearFormat() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get content => $_getSZ(2);
  @$pb.TagNumber(3)
  set content($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasContent() => $_has(2);
  @$pb.TagNumber(3)
  void clearContent() => $_clearField(3);

  /// Must match PreviewLocalImportResponse.payload_sha256 to bind commit to a
  /// reviewed preview.
  @$pb.TagNumber(4)
  $core.String get expectedPayloadSha256 => $_getSZ(3);
  @$pb.TagNumber(4)
  set expectedPayloadSha256($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasExpectedPayloadSha256() => $_has(3);
  @$pb.TagNumber(4)
  void clearExpectedPayloadSha256() => $_clearField(4);
}

class LocalImportItem extends $pb.GeneratedMessage {
  factory LocalImportItem({
    $core.String? itemId,
    $core.String? itemKey,
    $core.String? title,
    $core.String? contentHash,
    $core.String? inboxPath,
    $core.String? noteId,
    $core.String? promotedNoteId,
    LocalImportItemStatus? status,
    $1.Timestamp? createdAt,
    $1.Timestamp? updatedAt,
  }) {
    final result = LocalImportItem._();
    if (itemId != null) result.itemId = itemId;
    if (itemKey != null) result.itemKey = itemKey;
    if (title != null) result.title = title;
    if (contentHash != null) result.contentHash = contentHash;
    if (inboxPath != null) result.inboxPath = inboxPath;
    if (noteId != null) result.noteId = noteId;
    if (promotedNoteId != null) result.promotedNoteId = promotedNoteId;
    if (status != null) result.status = status;
    if (createdAt != null) result.createdAt = createdAt;
    if (updatedAt != null) result.updatedAt = updatedAt;
    return result;
  }

  LocalImportItem._();

  factory LocalImportItem.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      LocalImportItem()..mergeFromBuffer(data, registry);
  factory LocalImportItem.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      LocalImportItem()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'LocalImportItem',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: LocalImportItem.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'itemId')
    ..aOS(2, _omitFieldNames ? '' : 'itemKey')
    ..aOS(3, _omitFieldNames ? '' : 'title')
    ..aOS(4, _omitFieldNames ? '' : 'contentHash')
    ..aOS(5, _omitFieldNames ? '' : 'inboxPath')
    ..aOS(6, _omitFieldNames ? '' : 'noteId')
    ..aOS(7, _omitFieldNames ? '' : 'promotedNoteId')
    ..aE<LocalImportItemStatus>(8, _omitFieldNames ? '' : 'status',
        enumValues: LocalImportItemStatus.values)
    ..aOM<$1.Timestamp>(9, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(10, _omitFieldNames ? '' : 'updatedAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  LocalImportItem clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  LocalImportItem copyWith(void Function(LocalImportItem) updates) =>
      super.copyWith((message) => updates(message as LocalImportItem))
          as LocalImportItem;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use LocalImportItem() / LocalImportItem.new instead')
  static LocalImportItem create() => LocalImportItem._();
  static $pb.GeneratedMessage $_createMessage() => LocalImportItem._();
  @$core.override
  LocalImportItem createEmptyInstance() => LocalImportItem._();
  @$core.pragma('dart2js:noInline')
  static LocalImportItem getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<LocalImportItem>(
          LocalImportItem.$_createMessage);
  static LocalImportItem? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get itemId => $_getSZ(0);
  @$pb.TagNumber(1)
  set itemId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasItemId() => $_has(0);
  @$pb.TagNumber(1)
  void clearItemId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get itemKey => $_getSZ(1);
  @$pb.TagNumber(2)
  set itemKey($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasItemKey() => $_has(1);
  @$pb.TagNumber(2)
  void clearItemKey() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get title => $_getSZ(2);
  @$pb.TagNumber(3)
  set title($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasTitle() => $_has(2);
  @$pb.TagNumber(3)
  void clearTitle() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get contentHash => $_getSZ(3);
  @$pb.TagNumber(4)
  set contentHash($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasContentHash() => $_has(3);
  @$pb.TagNumber(4)
  void clearContentHash() => $_clearField(4);

  @$pb.TagNumber(5)
  $core.String get inboxPath => $_getSZ(4);
  @$pb.TagNumber(5)
  set inboxPath($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasInboxPath() => $_has(4);
  @$pb.TagNumber(5)
  void clearInboxPath() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.String get noteId => $_getSZ(5);
  @$pb.TagNumber(6)
  set noteId($core.String value) => $_setString(5, value);
  @$pb.TagNumber(6)
  $core.bool hasNoteId() => $_has(5);
  @$pb.TagNumber(6)
  void clearNoteId() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.String get promotedNoteId => $_getSZ(6);
  @$pb.TagNumber(7)
  set promotedNoteId($core.String value) => $_setString(6, value);
  @$pb.TagNumber(7)
  $core.bool hasPromotedNoteId() => $_has(6);
  @$pb.TagNumber(7)
  void clearPromotedNoteId() => $_clearField(7);

  @$pb.TagNumber(8)
  LocalImportItemStatus get status => $_getN(7);
  @$pb.TagNumber(8)
  set status(LocalImportItemStatus value) => $_setField(8, value);
  @$pb.TagNumber(8)
  $core.bool hasStatus() => $_has(7);
  @$pb.TagNumber(8)
  void clearStatus() => $_clearField(8);

  @$pb.TagNumber(9)
  $1.Timestamp get createdAt => $_getN(8);
  @$pb.TagNumber(9)
  set createdAt($1.Timestamp value) => $_setField(9, value);
  @$pb.TagNumber(9)
  $core.bool hasCreatedAt() => $_has(8);
  @$pb.TagNumber(9)
  void clearCreatedAt() => $_clearField(9);
  @$pb.TagNumber(9)
  $1.Timestamp ensureCreatedAt() => $_ensure(8);

  @$pb.TagNumber(10)
  $1.Timestamp get updatedAt => $_getN(9);
  @$pb.TagNumber(10)
  set updatedAt($1.Timestamp value) => $_setField(10, value);
  @$pb.TagNumber(10)
  $core.bool hasUpdatedAt() => $_has(9);
  @$pb.TagNumber(10)
  void clearUpdatedAt() => $_clearField(10);
  @$pb.TagNumber(10)
  $1.Timestamp ensureUpdatedAt() => $_ensure(9);
}

class LocalImportRecord extends $pb.GeneratedMessage {
  factory LocalImportRecord({
    $core.String? importId,
    $core.String? sourceIdentity,
    LocalImportFormat? format,
    $core.String? payloadSha256,
    LocalImportStatus? status,
    $core.int? itemCount,
    $core.int? pendingCount,
    $core.int? promotedCount,
    $core.bool? idempotentReplay,
    $1.Timestamp? createdAt,
    $1.Timestamp? rolledBackAt,
    $core.Iterable<LocalImportItem>? items,
  }) {
    final result = LocalImportRecord._();
    if (importId != null) result.importId = importId;
    if (sourceIdentity != null) result.sourceIdentity = sourceIdentity;
    if (format != null) result.format = format;
    if (payloadSha256 != null) result.payloadSha256 = payloadSha256;
    if (status != null) result.status = status;
    if (itemCount != null) result.itemCount = itemCount;
    if (pendingCount != null) result.pendingCount = pendingCount;
    if (promotedCount != null) result.promotedCount = promotedCount;
    if (idempotentReplay != null) result.idempotentReplay = idempotentReplay;
    if (createdAt != null) result.createdAt = createdAt;
    if (rolledBackAt != null) result.rolledBackAt = rolledBackAt;
    if (items != null) result.items.addAll(items);
    return result;
  }

  LocalImportRecord._();

  factory LocalImportRecord.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      LocalImportRecord()..mergeFromBuffer(data, registry);
  factory LocalImportRecord.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      LocalImportRecord()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'LocalImportRecord',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: LocalImportRecord.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'importId')
    ..aOS(2, _omitFieldNames ? '' : 'sourceIdentity')
    ..aE<LocalImportFormat>(3, _omitFieldNames ? '' : 'format',
        enumValues: LocalImportFormat.values)
    ..aOS(4, _omitFieldNames ? '' : 'payloadSha256')
    ..aE<LocalImportStatus>(5, _omitFieldNames ? '' : 'status',
        enumValues: LocalImportStatus.values)
    ..aI(6, _omitFieldNames ? '' : 'itemCount')
    ..aI(7, _omitFieldNames ? '' : 'pendingCount')
    ..aI(8, _omitFieldNames ? '' : 'promotedCount')
    ..aOB(9, _omitFieldNames ? '' : 'idempotentReplay')
    ..aOM<$1.Timestamp>(10, _omitFieldNames ? '' : 'createdAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..aOM<$1.Timestamp>(11, _omitFieldNames ? '' : 'rolledBackAt',
        subBuilder: $1.Timestamp.$_createMessage)
    ..pPM<LocalImportItem>(12, _omitFieldNames ? '' : 'items',
        subBuilder: LocalImportItem.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  LocalImportRecord clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  LocalImportRecord copyWith(void Function(LocalImportRecord) updates) =>
      super.copyWith((message) => updates(message as LocalImportRecord))
          as LocalImportRecord;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated('Use LocalImportRecord() / LocalImportRecord.new instead')
  static LocalImportRecord create() => LocalImportRecord._();
  static $pb.GeneratedMessage $_createMessage() => LocalImportRecord._();
  @$core.override
  LocalImportRecord createEmptyInstance() => LocalImportRecord._();
  @$core.pragma('dart2js:noInline')
  static LocalImportRecord getDefault() =>
      _defaultInstance ??= $pb.GeneratedMessage.$_defaultFor<LocalImportRecord>(
          LocalImportRecord.$_createMessage);
  static LocalImportRecord? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get importId => $_getSZ(0);
  @$pb.TagNumber(1)
  set importId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasImportId() => $_has(0);
  @$pb.TagNumber(1)
  void clearImportId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get sourceIdentity => $_getSZ(1);
  @$pb.TagNumber(2)
  set sourceIdentity($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasSourceIdentity() => $_has(1);
  @$pb.TagNumber(2)
  void clearSourceIdentity() => $_clearField(2);

  @$pb.TagNumber(3)
  LocalImportFormat get format => $_getN(2);
  @$pb.TagNumber(3)
  set format(LocalImportFormat value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasFormat() => $_has(2);
  @$pb.TagNumber(3)
  void clearFormat() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get payloadSha256 => $_getSZ(3);
  @$pb.TagNumber(4)
  set payloadSha256($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasPayloadSha256() => $_has(3);
  @$pb.TagNumber(4)
  void clearPayloadSha256() => $_clearField(4);

  @$pb.TagNumber(5)
  LocalImportStatus get status => $_getN(4);
  @$pb.TagNumber(5)
  set status(LocalImportStatus value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasStatus() => $_has(4);
  @$pb.TagNumber(5)
  void clearStatus() => $_clearField(5);

  @$pb.TagNumber(6)
  $core.int get itemCount => $_getIZ(5);
  @$pb.TagNumber(6)
  set itemCount($core.int value) => $_setSignedInt32(5, value);
  @$pb.TagNumber(6)
  $core.bool hasItemCount() => $_has(5);
  @$pb.TagNumber(6)
  void clearItemCount() => $_clearField(6);

  @$pb.TagNumber(7)
  $core.int get pendingCount => $_getIZ(6);
  @$pb.TagNumber(7)
  set pendingCount($core.int value) => $_setSignedInt32(6, value);
  @$pb.TagNumber(7)
  $core.bool hasPendingCount() => $_has(6);
  @$pb.TagNumber(7)
  void clearPendingCount() => $_clearField(7);

  @$pb.TagNumber(8)
  $core.int get promotedCount => $_getIZ(7);
  @$pb.TagNumber(8)
  set promotedCount($core.int value) => $_setSignedInt32(7, value);
  @$pb.TagNumber(8)
  $core.bool hasPromotedCount() => $_has(7);
  @$pb.TagNumber(8)
  void clearPromotedCount() => $_clearField(8);

  @$pb.TagNumber(9)
  $core.bool get idempotentReplay => $_getBF(8);
  @$pb.TagNumber(9)
  set idempotentReplay($core.bool value) => $_setBool(8, value);
  @$pb.TagNumber(9)
  $core.bool hasIdempotentReplay() => $_has(8);
  @$pb.TagNumber(9)
  void clearIdempotentReplay() => $_clearField(9);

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
  $1.Timestamp get rolledBackAt => $_getN(10);
  @$pb.TagNumber(11)
  set rolledBackAt($1.Timestamp value) => $_setField(11, value);
  @$pb.TagNumber(11)
  $core.bool hasRolledBackAt() => $_has(10);
  @$pb.TagNumber(11)
  void clearRolledBackAt() => $_clearField(11);
  @$pb.TagNumber(11)
  $1.Timestamp ensureRolledBackAt() => $_ensure(10);

  @$pb.TagNumber(12)
  $pb.PbList<LocalImportItem> get items => $_getList(11);
}

class ListLocalImportsRequest extends $pb.GeneratedMessage {
  factory ListLocalImportsRequest() => ListLocalImportsRequest._();

  ListLocalImportsRequest._();

  factory ListLocalImportsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListLocalImportsRequest()..mergeFromBuffer(data, registry);
  factory ListLocalImportsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListLocalImportsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListLocalImportsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListLocalImportsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListLocalImportsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListLocalImportsRequest copyWith(
          void Function(ListLocalImportsRequest) updates) =>
      super.copyWith((message) => updates(message as ListLocalImportsRequest))
          as ListLocalImportsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListLocalImportsRequest() / ListLocalImportsRequest.new instead')
  static ListLocalImportsRequest create() => ListLocalImportsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListLocalImportsRequest._();
  @$core.override
  ListLocalImportsRequest createEmptyInstance() => ListLocalImportsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListLocalImportsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListLocalImportsRequest>(
          ListLocalImportsRequest.$_createMessage);
  static ListLocalImportsRequest? _defaultInstance;
}

class ListLocalImportsResponse extends $pb.GeneratedMessage {
  factory ListLocalImportsResponse({
    $core.Iterable<LocalImportRecord>? imports,
  }) {
    final result = ListLocalImportsResponse._();
    if (imports != null) result.imports.addAll(imports);
    return result;
  }

  ListLocalImportsResponse._();

  factory ListLocalImportsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListLocalImportsResponse()..mergeFromBuffer(data, registry);
  factory ListLocalImportsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListLocalImportsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListLocalImportsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListLocalImportsResponse.$_createMessage)
    ..pPM<LocalImportRecord>(1, _omitFieldNames ? '' : 'imports',
        subBuilder: LocalImportRecord.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListLocalImportsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListLocalImportsResponse copyWith(
          void Function(ListLocalImportsResponse) updates) =>
      super.copyWith((message) => updates(message as ListLocalImportsResponse))
          as ListLocalImportsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListLocalImportsResponse() / ListLocalImportsResponse.new instead')
  static ListLocalImportsResponse create() => ListLocalImportsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListLocalImportsResponse._();
  @$core.override
  ListLocalImportsResponse createEmptyInstance() =>
      ListLocalImportsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListLocalImportsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListLocalImportsResponse>(
          ListLocalImportsResponse.$_createMessage);
  static ListLocalImportsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<LocalImportRecord> get imports => $_getList(0);
}

class PromoteLocalImportItemRequest extends $pb.GeneratedMessage {
  factory PromoteLocalImportItemRequest({
    $core.String? importId,
    $core.String? itemId,
    $core.String? expectedContentHash,
  }) {
    final result = PromoteLocalImportItemRequest._();
    if (importId != null) result.importId = importId;
    if (itemId != null) result.itemId = itemId;
    if (expectedContentHash != null)
      result.expectedContentHash = expectedContentHash;
    return result;
  }

  PromoteLocalImportItemRequest._();

  factory PromoteLocalImportItemRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PromoteLocalImportItemRequest()..mergeFromBuffer(data, registry);
  factory PromoteLocalImportItemRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PromoteLocalImportItemRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PromoteLocalImportItemRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: PromoteLocalImportItemRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'importId')
    ..aOS(2, _omitFieldNames ? '' : 'itemId')
    ..aOS(3, _omitFieldNames ? '' : 'expectedContentHash')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PromoteLocalImportItemRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PromoteLocalImportItemRequest copyWith(
          void Function(PromoteLocalImportItemRequest) updates) =>
      super.copyWith(
              (message) => updates(message as PromoteLocalImportItemRequest))
          as PromoteLocalImportItemRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PromoteLocalImportItemRequest() / PromoteLocalImportItemRequest.new instead')
  static PromoteLocalImportItemRequest create() =>
      PromoteLocalImportItemRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      PromoteLocalImportItemRequest._();
  @$core.override
  PromoteLocalImportItemRequest createEmptyInstance() =>
      PromoteLocalImportItemRequest._();
  @$core.pragma('dart2js:noInline')
  static PromoteLocalImportItemRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PromoteLocalImportItemRequest>(
          PromoteLocalImportItemRequest.$_createMessage);
  static PromoteLocalImportItemRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get importId => $_getSZ(0);
  @$pb.TagNumber(1)
  set importId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasImportId() => $_has(0);
  @$pb.TagNumber(1)
  void clearImportId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get itemId => $_getSZ(1);
  @$pb.TagNumber(2)
  set itemId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasItemId() => $_has(1);
  @$pb.TagNumber(2)
  void clearItemId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get expectedContentHash => $_getSZ(2);
  @$pb.TagNumber(3)
  set expectedContentHash($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasExpectedContentHash() => $_has(2);
  @$pb.TagNumber(3)
  void clearExpectedContentHash() => $_clearField(3);
}

class PromoteLocalImportItemResponse extends $pb.GeneratedMessage {
  factory PromoteLocalImportItemResponse({
    LocalImportItem? item,
    $core.String? promotedNoteId,
  }) {
    final result = PromoteLocalImportItemResponse._();
    if (item != null) result.item = item;
    if (promotedNoteId != null) result.promotedNoteId = promotedNoteId;
    return result;
  }

  PromoteLocalImportItemResponse._();

  factory PromoteLocalImportItemResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PromoteLocalImportItemResponse()..mergeFromBuffer(data, registry);
  factory PromoteLocalImportItemResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      PromoteLocalImportItemResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'PromoteLocalImportItemResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: PromoteLocalImportItemResponse.$_createMessage)
    ..aOM<LocalImportItem>(1, _omitFieldNames ? '' : 'item',
        subBuilder: LocalImportItem.$_createMessage)
    ..aOS(2, _omitFieldNames ? '' : 'promotedNoteId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PromoteLocalImportItemResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  PromoteLocalImportItemResponse copyWith(
          void Function(PromoteLocalImportItemResponse) updates) =>
      super.copyWith(
              (message) => updates(message as PromoteLocalImportItemResponse))
          as PromoteLocalImportItemResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use PromoteLocalImportItemResponse() / PromoteLocalImportItemResponse.new instead')
  static PromoteLocalImportItemResponse create() =>
      PromoteLocalImportItemResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      PromoteLocalImportItemResponse._();
  @$core.override
  PromoteLocalImportItemResponse createEmptyInstance() =>
      PromoteLocalImportItemResponse._();
  @$core.pragma('dart2js:noInline')
  static PromoteLocalImportItemResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<PromoteLocalImportItemResponse>(
          PromoteLocalImportItemResponse.$_createMessage);
  static PromoteLocalImportItemResponse? _defaultInstance;

  @$pb.TagNumber(1)
  LocalImportItem get item => $_getN(0);
  @$pb.TagNumber(1)
  set item(LocalImportItem value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasItem() => $_has(0);
  @$pb.TagNumber(1)
  void clearItem() => $_clearField(1);
  @$pb.TagNumber(1)
  LocalImportItem ensureItem() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.String get promotedNoteId => $_getSZ(1);
  @$pb.TagNumber(2)
  set promotedNoteId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasPromotedNoteId() => $_has(1);
  @$pb.TagNumber(2)
  void clearPromotedNoteId() => $_clearField(2);
}

class RollbackLocalImportRequest extends $pb.GeneratedMessage {
  factory RollbackLocalImportRequest({
    $core.String? importId,
  }) {
    final result = RollbackLocalImportRequest._();
    if (importId != null) result.importId = importId;
    return result;
  }

  RollbackLocalImportRequest._();

  factory RollbackLocalImportRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RollbackLocalImportRequest()..mergeFromBuffer(data, registry);
  factory RollbackLocalImportRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RollbackLocalImportRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RollbackLocalImportRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RollbackLocalImportRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'importId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RollbackLocalImportRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RollbackLocalImportRequest copyWith(
          void Function(RollbackLocalImportRequest) updates) =>
      super.copyWith(
              (message) => updates(message as RollbackLocalImportRequest))
          as RollbackLocalImportRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RollbackLocalImportRequest() / RollbackLocalImportRequest.new instead')
  static RollbackLocalImportRequest create() => RollbackLocalImportRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      RollbackLocalImportRequest._();
  @$core.override
  RollbackLocalImportRequest createEmptyInstance() =>
      RollbackLocalImportRequest._();
  @$core.pragma('dart2js:noInline')
  static RollbackLocalImportRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RollbackLocalImportRequest>(
          RollbackLocalImportRequest.$_createMessage);
  static RollbackLocalImportRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get importId => $_getSZ(0);
  @$pb.TagNumber(1)
  set importId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasImportId() => $_has(0);
  @$pb.TagNumber(1)
  void clearImportId() => $_clearField(1);
}

class RollbackLocalImportResponse extends $pb.GeneratedMessage {
  factory RollbackLocalImportResponse({
    LocalImportRecord? record,
    $core.int? inboxFilesRemoved,
    $core.int? beliefsRemoved,
  }) {
    final result = RollbackLocalImportResponse._();
    if (record != null) result.record = record;
    if (inboxFilesRemoved != null) result.inboxFilesRemoved = inboxFilesRemoved;
    if (beliefsRemoved != null) result.beliefsRemoved = beliefsRemoved;
    return result;
  }

  RollbackLocalImportResponse._();

  factory RollbackLocalImportResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RollbackLocalImportResponse()..mergeFromBuffer(data, registry);
  factory RollbackLocalImportResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RollbackLocalImportResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RollbackLocalImportResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RollbackLocalImportResponse.$_createMessage)
    ..aOM<LocalImportRecord>(1, _omitFieldNames ? '' : 'record',
        subBuilder: LocalImportRecord.$_createMessage)
    ..aI(2, _omitFieldNames ? '' : 'inboxFilesRemoved')
    ..aI(3, _omitFieldNames ? '' : 'beliefsRemoved')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RollbackLocalImportResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RollbackLocalImportResponse copyWith(
          void Function(RollbackLocalImportResponse) updates) =>
      super.copyWith(
              (message) => updates(message as RollbackLocalImportResponse))
          as RollbackLocalImportResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RollbackLocalImportResponse() / RollbackLocalImportResponse.new instead')
  static RollbackLocalImportResponse create() =>
      RollbackLocalImportResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      RollbackLocalImportResponse._();
  @$core.override
  RollbackLocalImportResponse createEmptyInstance() =>
      RollbackLocalImportResponse._();
  @$core.pragma('dart2js:noInline')
  static RollbackLocalImportResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RollbackLocalImportResponse>(
          RollbackLocalImportResponse.$_createMessage);
  static RollbackLocalImportResponse? _defaultInstance;

  @$pb.TagNumber(1)
  LocalImportRecord get record => $_getN(0);
  @$pb.TagNumber(1)
  set record(LocalImportRecord value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasRecord() => $_has(0);
  @$pb.TagNumber(1)
  void clearRecord() => $_clearField(1);
  @$pb.TagNumber(1)
  LocalImportRecord ensureRecord() => $_ensure(0);

  @$pb.TagNumber(2)
  $core.int get inboxFilesRemoved => $_getIZ(1);
  @$pb.TagNumber(2)
  set inboxFilesRemoved($core.int value) => $_setSignedInt32(1, value);
  @$pb.TagNumber(2)
  $core.bool hasInboxFilesRemoved() => $_has(1);
  @$pb.TagNumber(2)
  void clearInboxFilesRemoved() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.int get beliefsRemoved => $_getIZ(2);
  @$pb.TagNumber(3)
  set beliefsRemoved($core.int value) => $_setSignedInt32(2, value);
  @$pb.TagNumber(3)
  $core.bool hasBeliefsRemoved() => $_has(2);
  @$pb.TagNumber(3)
  void clearBeliefsRemoved() => $_clearField(3);
}

class ListProvidersRequest extends $pb.GeneratedMessage {
  factory ListProvidersRequest() => ListProvidersRequest._();

  ListProvidersRequest._();

  factory ListProvidersRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListProvidersRequest()..mergeFromBuffer(data, registry);
  factory ListProvidersRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListProvidersRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListProvidersRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListProvidersRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListProvidersRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListProvidersRequest copyWith(void Function(ListProvidersRequest) updates) =>
      super.copyWith((message) => updates(message as ListProvidersRequest))
          as ListProvidersRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListProvidersRequest() / ListProvidersRequest.new instead')
  static ListProvidersRequest create() => ListProvidersRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListProvidersRequest._();
  @$core.override
  ListProvidersRequest createEmptyInstance() => ListProvidersRequest._();
  @$core.pragma('dart2js:noInline')
  static ListProvidersRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListProvidersRequest>(
          ListProvidersRequest.$_createMessage);
  static ListProvidersRequest? _defaultInstance;
}

class ListProvidersResponse extends $pb.GeneratedMessage {
  factory ListProvidersResponse({
    $core.Iterable<ProviderDescriptor>? providers,
    $core.bool? credentialStorageConfigured,
    $core.String? storageUnconfiguredReason,
  }) {
    final result = ListProvidersResponse._();
    if (providers != null) result.providers.addAll(providers);
    if (credentialStorageConfigured != null)
      result.credentialStorageConfigured = credentialStorageConfigured;
    if (storageUnconfiguredReason != null)
      result.storageUnconfiguredReason = storageUnconfiguredReason;
    return result;
  }

  ListProvidersResponse._();

  factory ListProvidersResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListProvidersResponse()..mergeFromBuffer(data, registry);
  factory ListProvidersResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListProvidersResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListProvidersResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListProvidersResponse.$_createMessage)
    ..pPM<ProviderDescriptor>(1, _omitFieldNames ? '' : 'providers',
        subBuilder: ProviderDescriptor.$_createMessage)
    ..aOB(2, _omitFieldNames ? '' : 'credentialStorageConfigured')
    ..aOS(3, _omitFieldNames ? '' : 'storageUnconfiguredReason')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListProvidersResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListProvidersResponse copyWith(
          void Function(ListProvidersResponse) updates) =>
      super.copyWith((message) => updates(message as ListProvidersResponse))
          as ListProvidersResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListProvidersResponse() / ListProvidersResponse.new instead')
  static ListProvidersResponse create() => ListProvidersResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListProvidersResponse._();
  @$core.override
  ListProvidersResponse createEmptyInstance() => ListProvidersResponse._();
  @$core.pragma('dart2js:noInline')
  static ListProvidersResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListProvidersResponse>(
          ListProvidersResponse.$_createMessage);
  static ListProvidersResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<ProviderDescriptor> get providers => $_getList(0);

  /// False when no TURING_INTEGRATION_KEY is configured, in which case nothing
  /// can be connected because there is nothing to seal a credential with. Sent
  /// with the catalogue so a client can say so before asking anyone to paste a
  /// live app password into a form that cannot work.
  @$pb.TagNumber(2)
  $core.bool get credentialStorageConfigured => $_getBF(1);
  @$pb.TagNumber(2)
  set credentialStorageConfigured($core.bool value) => $_setBool(1, value);
  @$pb.TagNumber(2)
  $core.bool hasCredentialStorageConfigured() => $_has(1);
  @$pb.TagNumber(2)
  void clearCredentialStorageConfigured() => $_clearField(2);

  /// Why it is not configured, and what to do about it. Empty when it is.
  @$pb.TagNumber(3)
  $core.String get storageUnconfiguredReason => $_getSZ(2);
  @$pb.TagNumber(3)
  set storageUnconfiguredReason($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasStorageUnconfiguredReason() => $_has(2);
  @$pb.TagNumber(3)
  void clearStorageUnconfiguredReason() => $_clearField(3);
}

class ConnectAccountRequest extends $pb.GeneratedMessage {
  factory ConnectAccountRequest({
    IntegrationProvider? provider,
    $core.String? displayName,
    $core.String? accountLabel,
    $core.String? endpoint,
    $core.String? credential,
    $core.bool? consentAcknowledged,
  }) {
    final result = ConnectAccountRequest._();
    if (provider != null) result.provider = provider;
    if (displayName != null) result.displayName = displayName;
    if (accountLabel != null) result.accountLabel = accountLabel;
    if (endpoint != null) result.endpoint = endpoint;
    if (credential != null) result.credential = credential;
    if (consentAcknowledged != null)
      result.consentAcknowledged = consentAcknowledged;
    return result;
  }

  ConnectAccountRequest._();

  factory ConnectAccountRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ConnectAccountRequest()..mergeFromBuffer(data, registry);
  factory ConnectAccountRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ConnectAccountRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ConnectAccountRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ConnectAccountRequest.$_createMessage)
    ..aE<IntegrationProvider>(1, _omitFieldNames ? '' : 'provider',
        enumValues: IntegrationProvider.values)
    ..aOS(2, _omitFieldNames ? '' : 'displayName')
    ..aOS(3, _omitFieldNames ? '' : 'accountLabel')
    ..aOS(4, _omitFieldNames ? '' : 'endpoint')
    ..aOS(5, _omitFieldNames ? '' : 'credential')
    ..aOB(6, _omitFieldNames ? '' : 'consentAcknowledged')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ConnectAccountRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ConnectAccountRequest copyWith(
          void Function(ConnectAccountRequest) updates) =>
      super.copyWith((message) => updates(message as ConnectAccountRequest))
          as ConnectAccountRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ConnectAccountRequest() / ConnectAccountRequest.new instead')
  static ConnectAccountRequest create() => ConnectAccountRequest._();
  static $pb.GeneratedMessage $_createMessage() => ConnectAccountRequest._();
  @$core.override
  ConnectAccountRequest createEmptyInstance() => ConnectAccountRequest._();
  @$core.pragma('dart2js:noInline')
  static ConnectAccountRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ConnectAccountRequest>(
          ConnectAccountRequest.$_createMessage);
  static ConnectAccountRequest? _defaultInstance;

  @$pb.TagNumber(1)
  IntegrationProvider get provider => $_getN(0);
  @$pb.TagNumber(1)
  set provider(IntegrationProvider value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasProvider() => $_has(0);
  @$pb.TagNumber(1)
  void clearProvider() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get displayName => $_getSZ(1);
  @$pb.TagNumber(2)
  set displayName($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDisplayName() => $_has(1);
  @$pb.TagNumber(2)
  void clearDisplayName() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get accountLabel => $_getSZ(2);
  @$pb.TagNumber(3)
  set accountLabel($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasAccountLabel() => $_has(2);
  @$pb.TagNumber(3)
  void clearAccountLabel() => $_clearField(3);

  @$pb.TagNumber(4)
  $core.String get endpoint => $_getSZ(3);
  @$pb.TagNumber(4)
  set endpoint($core.String value) => $_setString(3, value);
  @$pb.TagNumber(4)
  $core.bool hasEndpoint() => $_has(3);
  @$pb.TagNumber(4)
  void clearEndpoint() => $_clearField(4);

  /// Write-only. This is the only message in the API that carries a secret,
  /// and it only travels client to server. It is sealed before it reaches
  /// storage, is never written to an event or an audit record, and is never
  /// read back out over the wire.
  @$pb.TagNumber(5)
  $core.String get credential => $_getSZ(4);
  @$pb.TagNumber(5)
  set credential($core.String value) => $_setString(4, value);
  @$pb.TagNumber(5)
  $core.bool hasCredential() => $_has(4);
  @$pb.TagNumber(5)
  void clearCredential() => $_clearField(5);

  /// The user's consent to the provider's grants, taken at connect time. The
  /// server refuses the request when this is false rather than treating a
  /// missing field as agreement, so a client cannot connect an account by
  /// omission.
  @$pb.TagNumber(6)
  $core.bool get consentAcknowledged => $_getBF(5);
  @$pb.TagNumber(6)
  set consentAcknowledged($core.bool value) => $_setBool(5, value);
  @$pb.TagNumber(6)
  $core.bool hasConsentAcknowledged() => $_has(5);
  @$pb.TagNumber(6)
  void clearConsentAcknowledged() => $_clearField(6);
}

class ListConnectionsRequest extends $pb.GeneratedMessage {
  factory ListConnectionsRequest() => ListConnectionsRequest._();

  ListConnectionsRequest._();

  factory ListConnectionsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListConnectionsRequest()..mergeFromBuffer(data, registry);
  factory ListConnectionsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListConnectionsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListConnectionsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListConnectionsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListConnectionsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListConnectionsRequest copyWith(
          void Function(ListConnectionsRequest) updates) =>
      super.copyWith((message) => updates(message as ListConnectionsRequest))
          as ListConnectionsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListConnectionsRequest() / ListConnectionsRequest.new instead')
  static ListConnectionsRequest create() => ListConnectionsRequest._();
  static $pb.GeneratedMessage $_createMessage() => ListConnectionsRequest._();
  @$core.override
  ListConnectionsRequest createEmptyInstance() => ListConnectionsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListConnectionsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListConnectionsRequest>(
          ListConnectionsRequest.$_createMessage);
  static ListConnectionsRequest? _defaultInstance;
}

class ListConnectionsResponse extends $pb.GeneratedMessage {
  factory ListConnectionsResponse({
    $core.Iterable<Connection>? connections,
  }) {
    final result = ListConnectionsResponse._();
    if (connections != null) result.connections.addAll(connections);
    return result;
  }

  ListConnectionsResponse._();

  factory ListConnectionsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListConnectionsResponse()..mergeFromBuffer(data, registry);
  factory ListConnectionsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListConnectionsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListConnectionsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListConnectionsResponse.$_createMessage)
    ..pPM<Connection>(1, _omitFieldNames ? '' : 'connections',
        subBuilder: Connection.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListConnectionsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListConnectionsResponse copyWith(
          void Function(ListConnectionsResponse) updates) =>
      super.copyWith((message) => updates(message as ListConnectionsResponse))
          as ListConnectionsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListConnectionsResponse() / ListConnectionsResponse.new instead')
  static ListConnectionsResponse create() => ListConnectionsResponse._();
  static $pb.GeneratedMessage $_createMessage() => ListConnectionsResponse._();
  @$core.override
  ListConnectionsResponse createEmptyInstance() => ListConnectionsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListConnectionsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListConnectionsResponse>(
          ListConnectionsResponse.$_createMessage);
  static ListConnectionsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<Connection> get connections => $_getList(0);
}

class GetConnectionRequest extends $pb.GeneratedMessage {
  factory GetConnectionRequest({
    $core.String? connectionId,
  }) {
    final result = GetConnectionRequest._();
    if (connectionId != null) result.connectionId = connectionId;
    return result;
  }

  GetConnectionRequest._();

  factory GetConnectionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetConnectionRequest()..mergeFromBuffer(data, registry);
  factory GetConnectionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      GetConnectionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'GetConnectionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: GetConnectionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'connectionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetConnectionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  GetConnectionRequest copyWith(void Function(GetConnectionRequest) updates) =>
      super.copyWith((message) => updates(message as GetConnectionRequest))
          as GetConnectionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use GetConnectionRequest() / GetConnectionRequest.new instead')
  static GetConnectionRequest create() => GetConnectionRequest._();
  static $pb.GeneratedMessage $_createMessage() => GetConnectionRequest._();
  @$core.override
  GetConnectionRequest createEmptyInstance() => GetConnectionRequest._();
  @$core.pragma('dart2js:noInline')
  static GetConnectionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<GetConnectionRequest>(
          GetConnectionRequest.$_createMessage);
  static GetConnectionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get connectionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set connectionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasConnectionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearConnectionId() => $_clearField(1);
}

class RevokeConnectionRequest extends $pb.GeneratedMessage {
  factory RevokeConnectionRequest({
    $core.String? connectionId,
  }) {
    final result = RevokeConnectionRequest._();
    if (connectionId != null) result.connectionId = connectionId;
    return result;
  }

  RevokeConnectionRequest._();

  factory RevokeConnectionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeConnectionRequest()..mergeFromBuffer(data, registry);
  factory RevokeConnectionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      RevokeConnectionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'RevokeConnectionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: RevokeConnectionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'connectionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeConnectionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  RevokeConnectionRequest copyWith(
          void Function(RevokeConnectionRequest) updates) =>
      super.copyWith((message) => updates(message as RevokeConnectionRequest))
          as RevokeConnectionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use RevokeConnectionRequest() / RevokeConnectionRequest.new instead')
  static RevokeConnectionRequest create() => RevokeConnectionRequest._();
  static $pb.GeneratedMessage $_createMessage() => RevokeConnectionRequest._();
  @$core.override
  RevokeConnectionRequest createEmptyInstance() => RevokeConnectionRequest._();
  @$core.pragma('dart2js:noInline')
  static RevokeConnectionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<RevokeConnectionRequest>(
          RevokeConnectionRequest.$_createMessage);
  static RevokeConnectionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get connectionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set connectionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasConnectionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearConnectionId() => $_clearField(1);
}

class DeleteConnectionRequest extends $pb.GeneratedMessage {
  factory DeleteConnectionRequest({
    $core.String? connectionId,
  }) {
    final result = DeleteConnectionRequest._();
    if (connectionId != null) result.connectionId = connectionId;
    return result;
  }

  DeleteConnectionRequest._();

  factory DeleteConnectionRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteConnectionRequest()..mergeFromBuffer(data, registry);
  factory DeleteConnectionRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteConnectionRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteConnectionRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteConnectionRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'connectionId')
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteConnectionRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteConnectionRequest copyWith(
          void Function(DeleteConnectionRequest) updates) =>
      super.copyWith((message) => updates(message as DeleteConnectionRequest))
          as DeleteConnectionRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteConnectionRequest() / DeleteConnectionRequest.new instead')
  static DeleteConnectionRequest create() => DeleteConnectionRequest._();
  static $pb.GeneratedMessage $_createMessage() => DeleteConnectionRequest._();
  @$core.override
  DeleteConnectionRequest createEmptyInstance() => DeleteConnectionRequest._();
  @$core.pragma('dart2js:noInline')
  static DeleteConnectionRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteConnectionRequest>(
          DeleteConnectionRequest.$_createMessage);
  static DeleteConnectionRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get connectionId => $_getSZ(0);
  @$pb.TagNumber(1)
  set connectionId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasConnectionId() => $_has(0);
  @$pb.TagNumber(1)
  void clearConnectionId() => $_clearField(1);
}

class DeleteConnectionResponse extends $pb.GeneratedMessage {
  factory DeleteConnectionResponse() => DeleteConnectionResponse._();

  DeleteConnectionResponse._();

  factory DeleteConnectionResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteConnectionResponse()..mergeFromBuffer(data, registry);
  factory DeleteConnectionResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      DeleteConnectionResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'DeleteConnectionResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: DeleteConnectionResponse.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteConnectionResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  DeleteConnectionResponse copyWith(
          void Function(DeleteConnectionResponse) updates) =>
      super.copyWith((message) => updates(message as DeleteConnectionResponse))
          as DeleteConnectionResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use DeleteConnectionResponse() / DeleteConnectionResponse.new instead')
  static DeleteConnectionResponse create() => DeleteConnectionResponse._();
  static $pb.GeneratedMessage $_createMessage() => DeleteConnectionResponse._();
  @$core.override
  DeleteConnectionResponse createEmptyInstance() =>
      DeleteConnectionResponse._();
  @$core.pragma('dart2js:noInline')
  static DeleteConnectionResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<DeleteConnectionResponse>(
          DeleteConnectionResponse.$_createMessage);
  static DeleteConnectionResponse? _defaultInstance;
}

class IntegrationToolDescriptor extends $pb.GeneratedMessage {
  factory IntegrationToolDescriptor({
    $core.String? toolName,
    $core.String? description,
    $2.Struct? schema,
    $core.bool? readOnly,
    $3.ToolPolicy? policy,
  }) {
    final result = IntegrationToolDescriptor._();
    if (toolName != null) result.toolName = toolName;
    if (description != null) result.description = description;
    if (schema != null) result.schema = schema;
    if (readOnly != null) result.readOnly = readOnly;
    if (policy != null) result.policy = policy;
    return result;
  }

  IntegrationToolDescriptor._();

  factory IntegrationToolDescriptor.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      IntegrationToolDescriptor()..mergeFromBuffer(data, registry);
  factory IntegrationToolDescriptor.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      IntegrationToolDescriptor()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'IntegrationToolDescriptor',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: IntegrationToolDescriptor.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'toolName')
    ..aOS(2, _omitFieldNames ? '' : 'description')
    ..aOM<$2.Struct>(3, _omitFieldNames ? '' : 'schema',
        subBuilder: $2.Struct.$_createMessage)
    ..aOB(4, _omitFieldNames ? '' : 'readOnly')
    ..aE<$3.ToolPolicy>(5, _omitFieldNames ? '' : 'policy',
        enumValues: $3.ToolPolicy.values)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  IntegrationToolDescriptor clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  IntegrationToolDescriptor copyWith(
          void Function(IntegrationToolDescriptor) updates) =>
      super.copyWith((message) => updates(message as IntegrationToolDescriptor))
          as IntegrationToolDescriptor;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use IntegrationToolDescriptor() / IntegrationToolDescriptor.new instead')
  static IntegrationToolDescriptor create() => IntegrationToolDescriptor._();
  static $pb.GeneratedMessage $_createMessage() =>
      IntegrationToolDescriptor._();
  @$core.override
  IntegrationToolDescriptor createEmptyInstance() =>
      IntegrationToolDescriptor._();
  @$core.pragma('dart2js:noInline')
  static IntegrationToolDescriptor getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<IntegrationToolDescriptor>(
          IntegrationToolDescriptor.$_createMessage);
  static IntegrationToolDescriptor? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get toolName => $_getSZ(0);
  @$pb.TagNumber(1)
  set toolName($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasToolName() => $_has(0);
  @$pb.TagNumber(1)
  void clearToolName() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get description => $_getSZ(1);
  @$pb.TagNumber(2)
  set description($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasDescription() => $_has(1);
  @$pb.TagNumber(2)
  void clearDescription() => $_clearField(2);

  @$pb.TagNumber(3)
  $2.Struct get schema => $_getN(2);
  @$pb.TagNumber(3)
  set schema($2.Struct value) => $_setField(3, value);
  @$pb.TagNumber(3)
  $core.bool hasSchema() => $_has(2);
  @$pb.TagNumber(3)
  void clearSchema() => $_clearField(3);
  @$pb.TagNumber(3)
  $2.Struct ensureSchema() => $_ensure(2);

  @$pb.TagNumber(4)
  $core.bool get readOnly => $_getBF(3);
  @$pb.TagNumber(4)
  set readOnly($core.bool value) => $_setBool(3, value);
  @$pb.TagNumber(4)
  $core.bool hasReadOnly() => $_has(3);
  @$pb.TagNumber(4)
  void clearReadOnly() => $_clearField(4);

  @$pb.TagNumber(5)
  $3.ToolPolicy get policy => $_getN(4);
  @$pb.TagNumber(5)
  set policy($3.ToolPolicy value) => $_setField(5, value);
  @$pb.TagNumber(5)
  $core.bool hasPolicy() => $_has(4);
  @$pb.TagNumber(5)
  void clearPolicy() => $_clearField(5);
}

class ListIntegrationToolsRequest extends $pb.GeneratedMessage {
  factory ListIntegrationToolsRequest() => ListIntegrationToolsRequest._();

  ListIntegrationToolsRequest._();

  factory ListIntegrationToolsRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListIntegrationToolsRequest()..mergeFromBuffer(data, registry);
  factory ListIntegrationToolsRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListIntegrationToolsRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListIntegrationToolsRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListIntegrationToolsRequest.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListIntegrationToolsRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListIntegrationToolsRequest copyWith(
          void Function(ListIntegrationToolsRequest) updates) =>
      super.copyWith(
              (message) => updates(message as ListIntegrationToolsRequest))
          as ListIntegrationToolsRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListIntegrationToolsRequest() / ListIntegrationToolsRequest.new instead')
  static ListIntegrationToolsRequest create() =>
      ListIntegrationToolsRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListIntegrationToolsRequest._();
  @$core.override
  ListIntegrationToolsRequest createEmptyInstance() =>
      ListIntegrationToolsRequest._();
  @$core.pragma('dart2js:noInline')
  static ListIntegrationToolsRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListIntegrationToolsRequest>(
          ListIntegrationToolsRequest.$_createMessage);
  static ListIntegrationToolsRequest? _defaultInstance;
}

class ListIntegrationToolsResponse extends $pb.GeneratedMessage {
  factory ListIntegrationToolsResponse({
    $core.Iterable<IntegrationToolDescriptor>? tools,
  }) {
    final result = ListIntegrationToolsResponse._();
    if (tools != null) result.tools.addAll(tools);
    return result;
  }

  ListIntegrationToolsResponse._();

  factory ListIntegrationToolsResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListIntegrationToolsResponse()..mergeFromBuffer(data, registry);
  factory ListIntegrationToolsResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      ListIntegrationToolsResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'ListIntegrationToolsResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: ListIntegrationToolsResponse.$_createMessage)
    ..pPM<IntegrationToolDescriptor>(1, _omitFieldNames ? '' : 'tools',
        subBuilder: IntegrationToolDescriptor.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListIntegrationToolsResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  ListIntegrationToolsResponse copyWith(
          void Function(ListIntegrationToolsResponse) updates) =>
      super.copyWith(
              (message) => updates(message as ListIntegrationToolsResponse))
          as ListIntegrationToolsResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use ListIntegrationToolsResponse() / ListIntegrationToolsResponse.new instead')
  static ListIntegrationToolsResponse create() =>
      ListIntegrationToolsResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      ListIntegrationToolsResponse._();
  @$core.override
  ListIntegrationToolsResponse createEmptyInstance() =>
      ListIntegrationToolsResponse._();
  @$core.pragma('dart2js:noInline')
  static ListIntegrationToolsResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<ListIntegrationToolsResponse>(
          ListIntegrationToolsResponse.$_createMessage);
  static ListIntegrationToolsResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $pb.PbList<IntegrationToolDescriptor> get tools => $_getList(0);
}

class CallIntegrationToolRequest extends $pb.GeneratedMessage {
  factory CallIntegrationToolRequest({
    $core.String? runId,
    $core.String? approvalId,
    $core.String? toolName,
    $2.Struct? args,
  }) {
    final result = CallIntegrationToolRequest._();
    if (runId != null) result.runId = runId;
    if (approvalId != null) result.approvalId = approvalId;
    if (toolName != null) result.toolName = toolName;
    if (args != null) result.args = args;
    return result;
  }

  CallIntegrationToolRequest._();

  factory CallIntegrationToolRequest.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallIntegrationToolRequest()..mergeFromBuffer(data, registry);
  factory CallIntegrationToolRequest.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallIntegrationToolRequest()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CallIntegrationToolRequest',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CallIntegrationToolRequest.$_createMessage)
    ..aOS(1, _omitFieldNames ? '' : 'runId')
    ..aOS(2, _omitFieldNames ? '' : 'approvalId')
    ..aOS(3, _omitFieldNames ? '' : 'toolName')
    ..aOM<$2.Struct>(4, _omitFieldNames ? '' : 'args',
        subBuilder: $2.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallIntegrationToolRequest clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallIntegrationToolRequest copyWith(
          void Function(CallIntegrationToolRequest) updates) =>
      super.copyWith(
              (message) => updates(message as CallIntegrationToolRequest))
          as CallIntegrationToolRequest;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CallIntegrationToolRequest() / CallIntegrationToolRequest.new instead')
  static CallIntegrationToolRequest create() => CallIntegrationToolRequest._();
  static $pb.GeneratedMessage $_createMessage() =>
      CallIntegrationToolRequest._();
  @$core.override
  CallIntegrationToolRequest createEmptyInstance() =>
      CallIntegrationToolRequest._();
  @$core.pragma('dart2js:noInline')
  static CallIntegrationToolRequest getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CallIntegrationToolRequest>(
          CallIntegrationToolRequest.$_createMessage);
  static CallIntegrationToolRequest? _defaultInstance;

  @$pb.TagNumber(1)
  $core.String get runId => $_getSZ(0);
  @$pb.TagNumber(1)
  set runId($core.String value) => $_setString(0, value);
  @$pb.TagNumber(1)
  $core.bool hasRunId() => $_has(0);
  @$pb.TagNumber(1)
  void clearRunId() => $_clearField(1);

  @$pb.TagNumber(2)
  $core.String get approvalId => $_getSZ(1);
  @$pb.TagNumber(2)
  set approvalId($core.String value) => $_setString(1, value);
  @$pb.TagNumber(2)
  $core.bool hasApprovalId() => $_has(1);
  @$pb.TagNumber(2)
  void clearApprovalId() => $_clearField(2);

  @$pb.TagNumber(3)
  $core.String get toolName => $_getSZ(2);
  @$pb.TagNumber(3)
  set toolName($core.String value) => $_setString(2, value);
  @$pb.TagNumber(3)
  $core.bool hasToolName() => $_has(2);
  @$pb.TagNumber(3)
  void clearToolName() => $_clearField(3);

  @$pb.TagNumber(4)
  $2.Struct get args => $_getN(3);
  @$pb.TagNumber(4)
  set args($2.Struct value) => $_setField(4, value);
  @$pb.TagNumber(4)
  $core.bool hasArgs() => $_has(3);
  @$pb.TagNumber(4)
  void clearArgs() => $_clearField(4);
  @$pb.TagNumber(4)
  $2.Struct ensureArgs() => $_ensure(3);
}

class CallIntegrationToolResponse extends $pb.GeneratedMessage {
  factory CallIntegrationToolResponse({
    $2.Struct? result,
  }) {
    final result$ = CallIntegrationToolResponse._();
    if (result != null) result$.result = result;
    return result$;
  }

  CallIntegrationToolResponse._();

  factory CallIntegrationToolResponse.fromBuffer($core.List<$core.int> data,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallIntegrationToolResponse()..mergeFromBuffer(data, registry);
  factory CallIntegrationToolResponse.fromJson($core.String json,
          [$pb.ExtensionRegistry registry = $pb.ExtensionRegistry.EMPTY]) =>
      CallIntegrationToolResponse()..mergeFromJson(json, registry);

  static final $pb.BuilderInfo _i = $pb.BuilderInfo(
      _omitMessageNames ? '' : 'CallIntegrationToolResponse',
      package: const $pb.PackageName(_omitMessageNames ? '' : 'turing.v1'),
      createEmptyInstance: CallIntegrationToolResponse.$_createMessage)
    ..aOM<$2.Struct>(1, _omitFieldNames ? '' : 'result',
        subBuilder: $2.Struct.$_createMessage)
    ..hasRequiredFields = false;

  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallIntegrationToolResponse clone() => deepCopy();
  @$core.Deprecated('See https://github.com/google/protobuf.dart/issues/998.')
  CallIntegrationToolResponse copyWith(
          void Function(CallIntegrationToolResponse) updates) =>
      super.copyWith(
              (message) => updates(message as CallIntegrationToolResponse))
          as CallIntegrationToolResponse;

  @$core.override
  $pb.BuilderInfo get info_ => _i;

  @$core.pragma('dart2js:noInline')
  @$core.Deprecated(
      'Use CallIntegrationToolResponse() / CallIntegrationToolResponse.new instead')
  static CallIntegrationToolResponse create() =>
      CallIntegrationToolResponse._();
  static $pb.GeneratedMessage $_createMessage() =>
      CallIntegrationToolResponse._();
  @$core.override
  CallIntegrationToolResponse createEmptyInstance() =>
      CallIntegrationToolResponse._();
  @$core.pragma('dart2js:noInline')
  static CallIntegrationToolResponse getDefault() => _defaultInstance ??=
      $pb.GeneratedMessage.$_defaultFor<CallIntegrationToolResponse>(
          CallIntegrationToolResponse.$_createMessage);
  static CallIntegrationToolResponse? _defaultInstance;

  @$pb.TagNumber(1)
  $2.Struct get result => $_getN(0);
  @$pb.TagNumber(1)
  set result($2.Struct value) => $_setField(1, value);
  @$pb.TagNumber(1)
  $core.bool hasResult() => $_has(0);
  @$pb.TagNumber(1)
  void clearResult() => $_clearField(1);
  @$pb.TagNumber(1)
  $2.Struct ensureResult() => $_ensure(0);
}

const $core.bool _omitFieldNames =
    $core.bool.fromEnvironment('protobuf.omit_field_names');
const $core.bool _omitMessageNames =
    $core.bool.fromEnvironment('protobuf.omit_message_names');
