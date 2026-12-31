import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/workspace/integrations_page.dart';
import 'package:turing_flutter_app/features/workspace/webhooks_section.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/integration.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_deletion.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/models/webhook.dart';
import 'package:turing_flutter_app/networking/api_client.dart';

import '../support/no_automations_api.dart';
import '../support/no_external_agents_api.dart';
import '../support/no_mcp_registry_api.dart';
import '../support/no_memory_api.dart';
import '../support/no_remote_egress_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_telemetry_api.dart';

void main() {
  group('WebhooksSection', () {
    testWidgets(
      'lists webhooks with auth modes, masked secrets, unreadable warning, and tool policy',
      (tester) async {
        final api = _WebhooksApi(
          webhooks: [
            OutboundWebhook(
              webhookId: 'wh_1',
              name: 'grok_daily',
              displayName: 'Grok Daily Routine',
              endpoint: 'https://hooks.grok.example/routines/daily',
              endpointHost: 'hooks.grok.example',
              authMode: WebhookAuthMode.bearer,
              credentialHint: '••••••••4321',
              status: WebhookStatus.active,
              grantedScopes: const [
                'Send HTTPS POST requests with JSON payloads.',
              ],
            ),
            OutboundWebhook(
              webhookId: 'wh_2',
              name: 'alerts_hmac',
              displayName: 'Alerts Receiver',
              endpoint: 'https://events.alerts.example/hook',
              endpointHost: 'events.alerts.example',
              authMode: WebhookAuthMode.standardWebhooksHmac,
              credentialHint: '••••••••9999',
              status: WebhookStatus.active,
              credentialUnreadable: true,
            ),
            OutboundWebhook(
              webhookId: 'wh_3',
              name: 'retired_hook',
              displayName: 'Retired Hook',
              endpoint: 'https://retired.example/hook',
              endpointHost: 'retired.example',
              authMode: WebhookAuthMode.bearer,
              status: WebhookStatus.revoked,
              revokedAt: DateTime.utc(2026, 12, 28, 12, 0, 0),
            ),
          ],
          webhookTools: const [
            ToolDescriptor(
              serverName: 'webhooks',
              toolName: 'webhooks.trigger',
              policy: ToolPolicy.approvalRequired,
            ),
          ],
        );

        await _pumpSection(tester, api);

        expect(find.text('Outbound webhooks'), findsOneWidget);
        expect(find.text('Grok Daily Routine'), findsOneWidget);
        expect(find.text('grok_daily'), findsOneWidget);
        expect(find.text('Bearer token'), findsWidgets);
        expect(find.text('Secret: ••••••••4321'), findsOneWidget);
        expect(
          find.text('Send HTTPS POST requests with JSON payloads.'),
          findsOneWidget,
        );

        expect(find.text('Alerts Receiver'), findsOneWidget);
        expect(find.text('Standard Webhooks HMAC-SHA256'), findsOneWidget);
        expect(
          find.textContaining('cannot be decrypted with the backend\'s current key'),
          findsOneWidget,
        );
        expect(find.text('Secret: ••••••••9999'), findsNothing);

        expect(find.text('Retired Hook'), findsOneWidget);
        expect(find.text('Revoked 2026-12-28 12:00:00 UTC'), findsOneWidget);
        expect(find.byKey(const Key('webhookRevoke-wh_3')), findsNothing);
        expect(find.byKey(const Key('webhookDelete-wh_3')), findsOneWidget);

        expect(find.text('Webhook tool policy'), findsOneWidget);
        expect(find.text('webhooks.trigger'), findsOneWidget);
      },
    );

    testWidgets(
      'disables Add webhook when credential storage is unconfigured and hides when unsupported on IntegrationsPage',
      (tester) async {
        final api = _WebhooksApi(
          storageConfigured: false,
          storageReason: 'TURING_INTEGRATION_KEY is missing',
        );
        await _pumpSection(tester, api);

        expect(
          find.byKey(const Key('webhooksStorageUnconfiguredNotice')),
          findsOneWidget,
        );
        expect(find.text('TURING_INTEGRATION_KEY is missing'), findsOneWidget);
        final addButton = tester.widget<FilledButton>(
          find.byKey(const Key('webhooksAddButton')),
        );
        expect(addButton.onPressed, isNull);

        await _pumpOnIntegrationsPage(tester, _UnsupportedWebhooksApi());
        expect(find.text('Outbound webhooks'), findsNothing);
        expect(find.text('No accounts connected'), findsOneWidget);
      },
    );

    testWidgets(
      'validates registration form, enforces consent, submits write-only Bearer and HMAC secrets without echoing',
      (tester) async {
        const bearerSecret = 'bearer-write-only-secret-0001';
        const hmacSecret = 'whsec_dGVzdF9zZWNyZXRfMTIzNDU2Nzg5MA==';

        final api = _WebhooksApi();
        await _pumpSection(tester, api);

        await _tapVisible(tester, find.byKey(const Key('webhooksAddButton')));

        // Secret field is obscured with autocorrect/suggestions disabled.
        final secretField = tester.widget<TextField>(
          find.byKey(const Key('webhookCreateCredential')),
        );
        expect(secretField.obscureText, isTrue);
        expect(secretField.autocorrect, isFalse);
        expect(secretField.enableSuggestions, isFalse);

        // Submit disabled until consent is checked.
        FilledButton submit() => tester.widget<FilledButton>(
          find.byKey(const Key('webhookCreateSubmit')),
        );
        expect(submit().onPressed, isNull);

        await _tapVisible(
          tester,
          find.byKey(const Key('webhookCreateConsent')),
        );
        expect(submit().onPressed, isNotNull);

        // Invalid slug refused before RPC.
        await tester.enterText(
          find.byKey(const Key('webhookCreateName')),
          '-bad-slug',
        );
        await tester.enterText(
          find.byKey(const Key('webhookCreateDisplayName')),
          'Grok Routine',
        );
        await tester.enterText(
          find.byKey(const Key('webhookCreateEndpoint')),
          'https://hooks.grok.example/daily',
        );
        await tester.enterText(
          find.byKey(const Key('webhookCreateCredential')),
          bearerSecret,
        );
        await _tapVisible(tester, find.byKey(const Key('webhookCreateSubmit')));
        expect(find.textContaining('Webhook slug must be'), findsOneWidget);
        expect(api.createdCalls, isEmpty);

        // Query string in endpoint refused before RPC.
        await tester.enterText(
          find.byKey(const Key('webhookCreateName')),
          'grok_daily',
        );
        await tester.enterText(
          find.byKey(const Key('webhookCreateEndpoint')),
          'https://hooks.grok.example/daily?token=leak',
        );
        await _tapVisible(tester, find.byKey(const Key('webhookCreateSubmit')));
        expect(
          find.textContaining('without query parameters'),
          findsOneWidget,
        );
        expect(api.createdCalls, isEmpty);

        // Valid Bearer submission succeeds and never echoes the raw secret.
        await tester.enterText(
          find.byKey(const Key('webhookCreateEndpoint')),
          'https://hooks.grok.example/daily',
        );
        await _tapVisible(tester, find.byKey(const Key('webhookCreateSubmit')));

        expect(api.createdCalls, hasLength(1));
        expect(api.createdCalls.single.name, 'grok_daily');
        expect(api.createdCalls.single.authMode, WebhookAuthMode.bearer);
        expect(api.createdCalls.single.credential, bearerSecret);
        expect(api.createdCalls.single.consentAcknowledged, isTrue);
        expect(find.text(bearerSecret), findsNothing);
        expect(find.text('Grok Routine'), findsOneWidget);

        // Standard Webhooks HMAC requires whsec_ prefix.
        await _tapVisible(tester, find.byKey(const Key('webhooksAddButton')));
        await tester.enterText(
          find.byKey(const Key('webhookCreateName')),
          'std_hook',
        );
        await tester.enterText(
          find.byKey(const Key('webhookCreateDisplayName')),
          'Std Hook',
        );
        await tester.enterText(
          find.byKey(const Key('webhookCreateEndpoint')),
          'https://hooks.std.example/ingest',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('webhookCreateAuthMode')),
        );
        await _tapVisible(
          tester,
          find.text('Standard Webhooks HMAC-SHA256').last,
        );
        await tester.enterText(
          find.byKey(const Key('webhookCreateCredential')),
          'not-a-whsec-key',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('webhookCreateConsent')),
        );
        await _tapVisible(tester, find.byKey(const Key('webhookCreateSubmit')));
        expect(find.textContaining('must start with whsec_'), findsOneWidget);
        expect(api.createdCalls, hasLength(1));

        await tester.enterText(
          find.byKey(const Key('webhookCreateCredential')),
          hmacSecret,
        );
        await _tapVisible(tester, find.byKey(const Key('webhookCreateSubmit')));

        expect(api.createdCalls, hasLength(2));
        expect(
          api.createdCalls.last.authMode,
          WebhookAuthMode.standardWebhooksHmac,
        );
        expect(api.createdCalls.last.credential, hmacSecret);
        expect(find.text(hmacSecret), findsNothing);
        expect(find.text('Std Hook'), findsOneWidget);
      },
    );

    testWidgets('revokes and deletes webhooks after confirmation', (
      tester,
    ) async {
      final api = _WebhooksApi(
        webhooks: [
          OutboundWebhook(
            webhookId: 'wh_1',
            name: 'grok_daily',
            displayName: 'Grok Routine',
            endpoint: 'https://hooks.grok.example/daily',
            endpointHost: 'hooks.grok.example',
            authMode: WebhookAuthMode.bearer,
            credentialHint: '••••••••4321',
            status: WebhookStatus.active,
          ),
        ],
      );
      await _pumpSection(tester, api);

      // Cancel revoke does nothing.
      await _tapVisible(tester, find.byKey(const Key('webhookRevoke-wh_1')));
      await tester.tap(find.text('Cancel'));
      await tester.pumpAndSettle();
      expect(api.revokedIds, isEmpty);

      // Confirm revoke.
      await _tapVisible(tester, find.byKey(const Key('webhookRevoke-wh_1')));
      await tester.tap(find.byKey(const Key('webhookConfirmRevoke')));
      await tester.pumpAndSettle();
      expect(api.revokedIds, ['wh_1']);
      expect(find.byKey(const Key('webhookRevoke-wh_1')), findsNothing);

      // Confirm delete.
      await _tapVisible(tester, find.byKey(const Key('webhookDelete-wh_1')));
      await tester.tap(find.byKey(const Key('webhookConfirmDelete')));
      await tester.pumpAndSettle();
      expect(api.deletedIds, ['wh_1']);
      expect(find.text('No outbound webhooks registered'), findsOneWidget);
    });

    testWidgets(
      'updates webhooks.trigger tool policy and surfaces load, create, policy, revoke, and delete failures while clearing secrets',
      (tester) async {
        final api = _WebhooksApi(
          webhooks: [
            OutboundWebhook(
              webhookId: 'wh_1',
              name: 'grok_daily',
              displayName: 'Grok Routine',
              endpoint: 'https://hooks.grok.example/daily',
              endpointHost: 'hooks.grok.example',
              authMode: WebhookAuthMode.bearer,
              credentialHint: '••••••••4321',
              status: WebhookStatus.active,
            ),
          ],
          webhookTools: const [
            ToolDescriptor(
              serverName: 'webhooks',
              toolName: 'webhooks.trigger',
              policy: ToolPolicy.approvalRequired,
            ),
          ],
        )..listError = const TuringApiException(
          code: 'unavailable',
          message: 'webhook store offline',
        );

        await _pumpSection(tester, api);
        expect(find.text('Could not load outbound webhooks'), findsOneWidget);
        expect(find.text('webhook store offline'), findsOneWidget);

        // Retry recovers cleanly.
        api.listError = null;
        await _tapVisible(tester, find.text('Try again'));
        expect(find.text('Grok Routine'), findsOneWidget);

        // Tool policy update sends serverName='webhooks' + chosen policy.
        await _tapVisible(
          tester,
          find.byKey(const Key('webhookToolPolicy-webhooks.trigger')),
        );
        await _tapVisible(tester, find.text('Disabled').last);
        expect(api.policyUpdates.single.serverName, 'webhooks');
        expect(api.policyUpdates.single.toolName, 'webhooks.trigger');
        expect(api.policyUpdates.single.policy, ToolPolicy.disabled);

        // Tool policy failure shows snackbar and unlocks controls.
        api.policyError = const TuringApiException(
          code: 'permission_denied',
          message: 'policy locked',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('webhookToolPolicy-webhooks.trigger')),
        );
        await _tapVisible(tester, find.text('Runs freely').last);
        expect(find.textContaining('policy locked'), findsOneWidget);

        // Auth-mode switch clears secret; post-commit create failure clears
        // secret AND refreshes the list.
        api
          ..createError = const TuringApiException(
            code: 'unavailable',
            message: 'create response timed out',
          )
          ..commitBeforeCreateError = true;
        await _tapVisible(tester, find.byKey(const Key('webhooksAddButton')));
        await tester.enterText(
          find.byKey(const Key('webhookCreateCredential')),
          'ephemeral-before-switch',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('webhookCreateAuthMode')),
        );
        await _tapVisible(
          tester,
          find.text('Standard Webhooks HMAC-SHA256').last,
        );
        expect(
          tester
              .widget<TextField>(
                find.byKey(const Key('webhookCreateCredential')),
              )
              .controller!
              .text,
          isEmpty,
          reason: 'switching auth mode clears secret input',
        );

        await tester.enterText(
          find.byKey(const Key('webhookCreateName')),
          'committed_hook',
        );
        await tester.enterText(
          find.byKey(const Key('webhookCreateDisplayName')),
          'Committed Hook',
        );
        await tester.enterText(
          find.byKey(const Key('webhookCreateEndpoint')),
          'https://hooks.committed.example/run',
        );
        await tester.enterText(
          find.byKey(const Key('webhookCreateCredential')),
          'whsec_failed_once_secret',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('webhookCreateConsent')),
        );
        await _tapVisible(tester, find.byKey(const Key('webhookCreateSubmit')));
        expect(find.text('create response timed out'), findsOneWidget);
        expect(
          tester
              .widget<TextField>(
                find.byKey(const Key('webhookCreateCredential')),
              )
              .controller!
              .text,
          isEmpty,
          reason: 'failed create clears secret input',
        );
        await tester.tap(find.text('Cancel'));
        await tester.pumpAndSettle();
        expect(find.text('Committed Hook'), findsOneWidget);

        // Revoke and delete failures show snackbar and unlock controls.
        api.revokeError = const TuringApiException(
          code: 'unavailable',
          message: 'revoke failed',
        );
        await _tapVisible(tester, find.byKey(const Key('webhookRevoke-wh_1')));
        await tester.tap(find.byKey(const Key('webhookConfirmRevoke')));
        await tester.pumpAndSettle();
        expect(find.textContaining('revoke failed'), findsOneWidget);

        api.deleteError = const TuringApiException(
          code: 'unavailable',
          message: 'delete failed',
        );
        await _tapVisible(tester, find.byKey(const Key('webhookDelete-wh_1')));
        await tester.tap(find.byKey(const Key('webhookConfirmDelete')));
        await tester.pumpAndSettle();
        expect(find.textContaining('delete failed'), findsOneWidget);
        expect(
          tester
              .widget<TextButton>(find.byKey(const Key('webhookDelete-wh_1')))
              .onPressed,
          isNotNull,
        );
      },
    );

    for (final brightness in [Brightness.dark, Brightness.light]) {
      testWidgets('fits narrow 320px viewport cleanly in $brightness mode', (
        tester,
      ) async {
        final api = _WebhooksApi(
          webhooks: [
            OutboundWebhook(
              webhookId: 'wh_narrow',
              name: 'long_grok_bot_routine_trigger_name',
              displayName: 'Very Long Outbound Webhook Target Name',
              endpoint:
                  'https://hooks.very-long-subdomain.example.com/v1/routines/trigger',
              endpointHost: 'hooks.very-long-subdomain.example.com',
              authMode: WebhookAuthMode.standardWebhooksHmac,
              credentialHint: '••••••••1234',
              status: WebhookStatus.active,
            ),
          ],
        );
        await _pumpSection(
          tester,
          api,
          size: const Size(320, 800),
          brightness: brightness,
        );
        expect(tester.takeException(), isNull);
      });
    }
  });
}

Future<void> _tapVisible(WidgetTester tester, Finder finder) async {
  await tester.ensureVisible(finder);
  await tester.pumpAndSettle();
  await tester.tap(finder);
  await tester.pumpAndSettle();
}

Future<void> _pumpSection(
  WidgetTester tester,
  TuringApi api, {
  Size size = const Size(900, 900),
  Brightness brightness = Brightness.dark,
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(
    MaterialApp(
      theme: brightness == Brightness.dark
          ? ThemeData.dark()
          : ThemeData.light(),
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: Scaffold(
        body: SingleChildScrollView(
          padding: const EdgeInsets.all(16),
          child: WebhooksSection(apiClient: api),
        ),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

Future<void> _pumpOnIntegrationsPage(WidgetTester tester, TuringApi api) async {
  tester.view.physicalSize = const Size(1000, 900);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(
    MaterialApp(
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: Scaffold(body: IntegrationsPage(apiClient: api)),
    ),
  );
  await tester.pumpAndSettle();
}

class _CreateWebhookCall {
  const _CreateWebhookCall({
    required this.name,
    required this.displayName,
    required this.endpoint,
    required this.authMode,
    required this.credential,
    required this.consentAcknowledged,
  });

  final String name;
  final String displayName;
  final String endpoint;
  final WebhookAuthMode authMode;
  final String credential;
  final bool consentAcknowledged;
}

class _UnsupportedWebhooksApi extends TuringApi
    with
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoMcpRegistryApi,
        NoMemoryApi,
        NoRemoteEgressApi,
        NoSessionLifecycleApi,
        NoSkillsApi,
        NoTelemetryApi {
  @override
  Future<IntegrationCatalogue> listIntegrationProviders() async =>
      const IntegrationCatalogue(providers: [], storageConfigured: true);

  @override
  Future<List<IntegrationConnection>> listConnections() async => const [];

  @override
  Future<IntegrationConnection> connectAccount({
    required IntegrationProviderKind provider,
    required String displayName,
    required String credential,
    required bool consentAcknowledged,
    String accountLabel = '',
    String endpoint = '',
  }) async => throw UnimplementedError();

  @override
  Future<IntegrationConnection> revokeConnection({
    required String connectionId,
  }) async => throw UnimplementedError();

  @override
  Future<void> deleteConnection({required String connectionId}) async =>
      throw UnimplementedError();

  @override
  Future<List<Session>> listSessions({int limit = 50, String? after}) async =>
      const [];
  @override
  Future<List<AgentDescriptor>> listAgents() async => const [];
  @override
  Future<List<ToolDescriptor>> listTools() async => const [];
  @override
  Future<Map<String, dynamic>> createSession({String? title}) async => {};
  @override
  Future<List<Message>> listMessages({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async => const [];
  @override
  Future<List<SearchHit>> searchMessages({
    required String query,
    int limit = 50,
  }) async => const [];
  @override
  Future<TuringEventPage> listEvents({
    required String sessionId,
    int? after,
    int limit = 500,
  }) async => const TuringEventPage(events: [], latestSequence: 0);
  @override
  Future<Map<String, dynamic>> sendMessage({
    required String sessionId,
    required String content,
    String modelProvider = 'ollama',
    String? idempotencyKey,
  }) async => {};
  @override
  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  }) async => {};
  @override
  Future<SessionDeletionReceipt> deleteSession({
    required String sessionId,
  }) async => const SessionDeletionReceipt.completed();
  @override
  Future<Session> getSession({required String sessionId}) async =>
      throw UnimplementedError();
}

class _WebhooksApi extends _UnsupportedWebhooksApi
    implements PseudoServerPolicyApi {
  _WebhooksApi({
    List<OutboundWebhook>? webhooks,
    this.storageConfigured = true,
    this.storageReason = '',
    List<ToolDescriptor>? webhookTools,
  }) : webhooks = List.of(webhooks ?? const []),
       webhookTools = List.of(webhookTools ?? const []);

  final List<OutboundWebhook> webhooks;
  final List<ToolDescriptor> webhookTools;
  bool storageConfigured;
  String storageReason;
  Object? listError;
  Object? createError;
  bool commitBeforeCreateError = false;
  Object? revokeError;
  Object? deleteError;
  Object? policyError;
  final List<_CreateWebhookCall> createdCalls = [];
  final List<String> revokedIds = [];
  final List<String> deletedIds = [];
  final List<({String serverName, String toolName, ToolPolicy policy})>
  policyUpdates = [];

  @override
  Future<OutboundWebhooksCatalog> listWebhooks() async {
    if (listError != null) throw listError!;
    return OutboundWebhooksCatalog(
      webhooks: List.of(webhooks),
      credentialStorageConfigured: storageConfigured,
      storageUnconfiguredReason: storageReason,
    );
  }

  @override
  Future<OutboundWebhook> createWebhook({
    required String name,
    required String displayName,
    required String endpoint,
    required WebhookAuthMode authMode,
    required String credential,
    required bool consentAcknowledged,
  }) async {
    createdCalls.add(
      _CreateWebhookCall(
        name: name,
        displayName: displayName,
        endpoint: endpoint,
        authMode: authMode,
        credential: credential,
        consentAcknowledged: consentAcknowledged,
      ),
    );
    final uri = Uri.parse(endpoint);
    final hook = OutboundWebhook(
      webhookId: 'wh_${webhooks.length + 1}',
      name: name,
      displayName: displayName,
      endpoint: endpoint,
      endpointHost: uri.host,
      authMode: authMode,
      credentialHint: '••••••••hint',
      status: WebhookStatus.active,
    );
    if (createError != null) {
      if (commitBeforeCreateError) webhooks.add(hook);
      throw createError!;
    }
    webhooks.add(hook);
    return hook;
  }

  @override
  Future<OutboundWebhook> revokeWebhook({required String webhookId}) async {
    if (revokeError != null) throw revokeError!;
    revokedIds.add(webhookId);
    final idx = webhooks.indexWhere((h) => h.webhookId == webhookId);
    final existing = webhooks[idx];
    final updated = OutboundWebhook(
      webhookId: existing.webhookId,
      name: existing.name,
      displayName: existing.displayName,
      endpoint: existing.endpoint,
      endpointHost: existing.endpointHost,
      authMode: existing.authMode,
      status: WebhookStatus.revoked,
      revokedAt: DateTime.utc(2026, 12, 31, 0, 0, 0),
    );
    webhooks[idx] = updated;
    return updated;
  }

  @override
  Future<void> deleteWebhook({required String webhookId}) async {
    if (deleteError != null) throw deleteError!;
    deletedIds.add(webhookId);
    webhooks.removeWhere((h) => h.webhookId == webhookId);
  }

  @override
  Future<List<ToolDescriptor>> listPseudoServerTools({
    required String serverName,
  }) async => serverName == 'webhooks' ? List.of(webhookTools) : const [];

  @override
  Future<ToolDescriptor> updateToolPolicyByName({
    required String serverName,
    required String toolName,
    required ToolPolicy policy,
  }) async {
    if (policyError != null) throw policyError!;
    policyUpdates.add((
      serverName: serverName,
      toolName: toolName,
      policy: policy,
    ));
    final idx = webhookTools.indexWhere((t) => t.toolName == toolName);
    final updated = ToolDescriptor(
      serverName: serverName,
      toolName: toolName,
      policy: policy,
    );
    if (idx >= 0) webhookTools[idx] = updated;
    return updated;
  }
}
