import 'dart:async';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/workspace/inbound_mcp_section.dart';
import 'package:turing_flutter_app/features/workspace/workspace_pages.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/inbound_mcp.dart';
import 'package:turing_flutter_app/models/mcp_server.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_deletion.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/networking/api_client.dart';

import '../support/no_automations_api.dart';
import '../support/no_external_agents_api.dart';
import '../support/no_integrations_api.dart';
import '../support/no_remote_egress_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_telemetry_api.dart';

void main() {
  group('InboundMcpSection', () {
    testWidgets(
      'lists clients with scopes, token hints, sessions, and active event subscriptions',
      (tester) async {
        final api = _InboundMcpApi(
          clients: [
            InboundMcpClient(
              clientId: 'mcpcli_1',
              name: 'OpenAI Dots',
              tokenHint: '••••••••abcd',
              scopes: const [
                InboundMcpScope.memoryRead,
                InboundMcpScope.eventsSubscribe,
              ],
              allowedSessionIds: const ['sess_alpha', 'sess_beta'],
              status: InboundMcpClientStatus.active,
              lastUsedAt: DateTime.utc(2026, 12, 30, 14, 15, 0),
              activeSubscriptionCount: 1,
            ),
            InboundMcpClient(
              clientId: 'mcpcli_2',
              name: 'Old Client',
              tokenHint: '••••••••0000',
              scopes: const [],
              status: InboundMcpClientStatus.revoked,
              revokedAt: DateTime.utc(2026, 12, 29, 9, 0, 0),
            ),
          ],
          subscriptions: [
            InboundMcpEventSubscription(
              subscriptionId: 'sub_1',
              clientId: 'mcpcli_1',
              eventName: 'run.completed',
              callbackUrl: 'https://hooks.dots.example/events',
              status: InboundMcpSubscriptionStatus.active,
              expiresAt: DateTime.utc(2027, 1, 5, 0, 0, 0),
            ),
          ],
        );

        await _pumpSection(tester, api);

        expect(find.text('Inbound MCP clients & events'), findsOneWidget);
        expect(find.text('OpenAI Dots'), findsOneWidget);
        expect(find.text('Token: ••••••••abcd'), findsOneWidget);
        expect(find.text('1 active subscription'), findsOneWidget);
        expect(find.text('Read memory'), findsOneWidget);
        expect(find.text('Subscribe to MCP Events'), findsOneWidget);
        expect(
          find.text('Allowed sessions: sess_alpha, sess_beta'),
          findsOneWidget,
        );
        expect(find.text('Last used 2026-12-30 14:15:00 UTC'), findsOneWidget);

        expect(find.text('Old Client'), findsOneWidget);
        expect(find.text('No scopes granted'), findsOneWidget);
        expect(find.text('Revoked 2026-12-29 09:00:00 UTC'), findsOneWidget);
        expect(
          find.byKey(const Key('inboundMcpEditScopes-mcpcli_2')),
          findsNothing,
        );
        expect(
          find.byKey(const Key('inboundMcpRotateToken-mcpcli_2')),
          findsNothing,
        );
        expect(
          find.byKey(const Key('inboundMcpRevokeClient-mcpcli_2')),
          findsNothing,
        );
        expect(
          find.byKey(const Key('inboundMcpDeleteClient-mcpcli_2')),
          findsOneWidget,
        );

        expect(find.text('MCP Events subscriptions'), findsOneWidget);
        expect(find.text('run.completed'), findsOneWidget);
        expect(find.text('Client: OpenAI Dots'), findsOneWidget);
        expect(find.text('https://hooks.dots.example/events'), findsOneWidget);
        expect(find.text('Expires 2027-01-05 00:00:00 UTC'), findsOneWidget);
      },
    );

    testWidgets('shows empty state and hides cleanly when unsupported on McpsPage', (
      tester,
    ) async {
      await _pumpSection(tester, _InboundMcpApi());
      expect(find.text('No inbound MCP clients'), findsOneWidget);
      expect(
        find.text('No persisted MCP Events webhook subscriptions.'),
        findsOneWidget,
      );

      await _pumpOnMcpsPage(tester, _UnsupportedInboundMcpApi());
      expect(find.text('Inbound MCP clients & events'), findsNothing);
      expect(find.text('Could not load inbound MCP clients'), findsNothing);
    });

    testWidgets('surfaces load errors with retry and keeps clients usable when subscriptions fail', (
      tester,
    ) async {
      final api = _InboundMcpApi()
        ..listError = const TuringApiException(
          code: 'unavailable',
          message: 'orchestrator offline',
        );
      await _pumpSection(tester, api);
      expect(find.text('Could not load inbound MCP clients'), findsOneWidget);
      expect(find.text('orchestrator offline'), findsOneWidget);

      api
        ..listError = null
        ..subscriptionsError = const TuringApiException(
          code: 'unavailable',
          message: 'subscription read failed',
        )
        ..clients.add(
          InboundMcpClient(
            clientId: 'mcpcli_1',
            name: 'Claude Duet',
            status: InboundMcpClientStatus.active,
          ),
        );

      await _tapVisible(tester, find.text('Try again'));
      expect(find.text('Claude Duet'), findsOneWidget);
      expect(
        find.text('Could not load MCP Events subscriptions'),
        findsOneWidget,
      );
      expect(find.text('subscription read failed'), findsOneWidget);
    });

    testWidgets(
      'creates client with zero-default scopes, copies one-time bearer token, and never re-shows it',
      (tester) async {
        String? copiedClipboard;
        tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
          SystemChannels.platform,
          (call) async {
            if (call.method == 'Clipboard.setData') {
              copiedClipboard = (call.arguments as Map)['text'] as String?;
            }
            return null;
          },
        );
        addTearDown(
          () => tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
            SystemChannels.platform,
            null,
          ),
        );

        final api = _InboundMcpApi()
          ..nextCreatedToken = 'tmcp_secret_one_time_only_xyz';
        await _pumpSection(tester, api);

        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpAddClientButton')),
        );

        // Every scope checkbox starts unchecked (zero scopes by default).
        for (final scope in InboundMcpScope.selectable) {
          final tile = tester.widget<CheckboxListTile>(
            find.byKey(Key('inboundMcpScope-${scope.wireName}')),
          );
          expect(tile.value, isFalse, reason: '${scope.wireName} starts off');
        }

        // Empty name is refused before any RPC.
        await tester.tap(find.byKey(const Key('inboundMcpCreateSubmit')));
        await tester.pumpAndSettle();
        expect(find.text('Enter a client name.'), findsOneWidget);
        expect(api.createCalls, isEmpty);

        // Select explicit scopes and allowed sessions.
        await tester.enterText(
          find.byKey(const Key('inboundMcpCreateName')),
          'Gemini Spark',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpScope-memory:read')),
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpScope-tasks:submit')),
        );
        await tester.enterText(
          find.byKey(const Key('inboundMcpCreateAllowedSessions')),
          'sess_1, sess_2\nsess_1',
        );

        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpCreateSubmit')),
        );

        expect(api.createCalls, hasLength(1));
        expect(api.createCalls.single.name, 'Gemini Spark');
        expect(api.createCalls.single.scopes, [
          InboundMcpScope.memoryRead,
          InboundMcpScope.tasksSubmit,
        ]);
        expect(api.createCalls.single.allowedSessionIds, ['sess_1', 'sess_2']);

        // One-time bearer token dialog opens with copy action.
        expect(find.text('tmcp_secret_one_time_only_xyz'), findsOneWidget);
        await tester.tap(find.byKey(const Key('inboundMcpCopyTokenButton')));
        await tester.pumpAndSettle();
        expect(copiedClipboard, 'tmcp_secret_one_time_only_xyz');
        expect(find.text('Bearer token copied to clipboard.'), findsOneWidget);

        // Once dismissed, the raw token never appears anywhere on screen.
        await tester.tap(find.byKey(const Key('inboundMcpOneTimeTokenDone')));
        await tester.pumpAndSettle();
        expect(find.text('tmcp_secret_one_time_only_xyz'), findsNothing);
        expect(find.text('Gemini Spark'), findsOneWidget);
      },
    );

    testWidgets(
      'updates scopes, rotates token once, revokes subscription, and revokes/deletes client',
      (tester) async {
        final api = _InboundMcpApi(
          clients: [
            InboundMcpClient(
              clientId: 'mcpcli_1',
              name: 'Grok Bot',
              tokenHint: '••••••••1111',
              scopes: const [InboundMcpScope.memoryRead],
              allowedSessionIds: const ['sess_1'],
              status: InboundMcpClientStatus.active,
            ),
          ],
          subscriptions: [
            InboundMcpEventSubscription(
              subscriptionId: 'sub_1',
              clientId: 'mcpcli_1',
              eventName: 'attention.changed',
              callbackUrl: 'https://hooks.grok.example/events',
              status: InboundMcpSubscriptionStatus.active,
            ),
          ],
        )..nextRotatedToken = 'tmcp_rotated_once_only_999';

        await _pumpSection(tester, api);

        // Edit scopes.
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpEditScopes-mcpcli_1')),
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpEditScope-memory:propose')),
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpEditScopesSubmit')),
        );
        expect(api.updatedScopeCalls.single.scopes, [
          InboundMcpScope.memoryRead,
          InboundMcpScope.memoryPropose,
        ]);

        // Rotate token -> confirm -> one-time token shown -> dismissed -> gone.
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpRotateToken-mcpcli_1')),
        );
        await tester.tap(find.byKey(const Key('inboundMcpConfirmRotate')));
        await tester.pumpAndSettle();
        expect(find.text('tmcp_rotated_once_only_999'), findsOneWidget);
        await tester.tap(find.byKey(const Key('inboundMcpOneTimeTokenDone')));
        await tester.pumpAndSettle();
        expect(find.text('tmcp_rotated_once_only_999'), findsNothing);

        // Revoke subscription.
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpRevokeSub-sub_1')),
        );
        await tester.tap(find.byKey(const Key('inboundMcpConfirmRevokeSub')));
        await tester.pumpAndSettle();
        expect(api.revokedSubscriptionIds, ['sub_1']);

        // Revoke client.
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpRevokeClient-mcpcli_1')),
        );
        await tester.tap(find.byKey(const Key('inboundMcpConfirmRevoke')));
        await tester.pumpAndSettle();
        expect(api.revokedClientIds, ['mcpcli_1']);

        // Delete client.
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpDeleteClient-mcpcli_1')),
        );
        await tester.tap(find.byKey(const Key('inboundMcpConfirmDelete')));
        await tester.pumpAndSettle();
        expect(api.deletedClientIds, ['mcpcli_1']);
        expect(find.text('No inbound MCP clients'), findsOneWidget);
      },
    );

    testWidgets(
      'displays one-time bearer token immediately before reload completes on create and rotate',
      (tester) async {
        final api = _InboundMcpApi()
          ..nextCreatedToken = 'tmcp_immediate_create'
          ..nextRotatedToken = 'tmcp_immediate_rotate';
        await _pumpSection(tester, api);

        // Gate the post-create reload with a Completer: the token dialog MUST
        // appear immediately without waiting on listInboundMcpClients.
        final createReloadGate = Completer<List<InboundMcpClient>>();
        api.listGate = createReloadGate;

        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpAddClientButton')),
        );
        await tester.enterText(
          find.byKey(const Key('inboundMcpCreateName')),
          'Immediate Client',
        );
        await tester.tap(find.byKey(const Key('inboundMcpCreateSubmit')));
        await tester.pumpAndSettle();

        expect(find.text('tmcp_immediate_create'), findsOneWidget);
        expect(createReloadGate.isCompleted, isFalse);

        await tester.tap(find.byKey(const Key('inboundMcpOneTimeTokenDone')));
        await tester.pump();
        createReloadGate.complete(List.of(api.clients));
        await tester.pumpAndSettle();
        expect(find.text('Immediate Client'), findsOneWidget);

        // Same guarantee for token rotation.
        final rotateReloadGate = Completer<List<InboundMcpClient>>();
        api.listGate = rotateReloadGate;

        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpRotateToken-mcpcli_1')),
        );
        await tester.tap(find.byKey(const Key('inboundMcpConfirmRotate')));
        await tester.pumpAndSettle();

        expect(find.text('tmcp_immediate_rotate'), findsOneWidget);
        expect(rotateReloadGate.isCompleted, isFalse);

        await tester.tap(find.byKey(const Key('inboundMcpOneTimeTokenDone')));
        await tester.pump();
        rotateReloadGate.complete(List.of(api.clients));
        await tester.pumpAndSettle();
        expect(find.text('tmcp_immediate_rotate'), findsNothing);
      },
    );

    testWidgets(
      'enforces client-side name, session-count, and session-byte bounds before any RPC',
      (tester) async {
        final api = _InboundMcpApi();
        await _pumpSection(tester, api);
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpAddClientButton')),
        );

        // Name > 120 characters.
        await tester.enterText(
          find.byKey(const Key('inboundMcpCreateName')),
          'a' * 121,
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpCreateSubmit')),
        );
        expect(
          find.text('Client name must be 120 characters or fewer.'),
          findsOneWidget,
        );
        expect(api.createCalls, isEmpty);

        // > 64 allowed session IDs.
        await tester.enterText(
          find.byKey(const Key('inboundMcpCreateName')),
          'Valid Client',
        );
        await tester.enterText(
          find.byKey(const Key('inboundMcpCreateAllowedSessions')),
          List.generate(65, (i) => 'sess_$i').join(', '),
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpCreateSubmit')),
        );
        expect(
          find.text('At most 64 allowed session IDs may be listed.'),
          findsOneWidget,
        );
        expect(api.createCalls, isEmpty);

        // Single session ID > 256 UTF-8 bytes.
        await tester.enterText(
          find.byKey(const Key('inboundMcpCreateAllowedSessions')),
          's' * 257,
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpCreateSubmit')),
        );
        expect(
          find.text('Each session ID must be 256 characters or fewer.'),
          findsOneWidget,
        );
        expect(api.createCalls, isEmpty);
      },
    );

    testWidgets(
      'warns when editing a client with unrecognized scopes and reloads after dialog or mutation failures',
      (tester) async {
        final api = _InboundMcpApi(
          clients: [
            InboundMcpClient(
              clientId: 'mcpcli_1',
              name: 'Future Host',
              tokenHint: '••••••••abcd',
              scopes: const [
                InboundMcpScope.memoryRead,
                InboundMcpScope.unknown,
              ],
              status: InboundMcpClientStatus.active,
            ),
          ],
          subscriptions: [
            InboundMcpEventSubscription(
              subscriptionId: 'sub_1',
              clientId: 'mcpcli_1',
              eventName: 'run.completed',
              callbackUrl: 'https://hooks.future.example/cb',
              status: InboundMcpSubscriptionStatus.active,
            ),
          ],
        );
        await _pumpSection(tester, api);

        // Unknown-scope warning banner appears in edit dialog; post-commit
        // failure still reloads list so stale state is never shown.
        api
          ..updateScopesError = const TuringApiException(
            code: 'unavailable',
            message: 'audit write failed after commit',
          )
          ..commitBeforeUpdateScopesError = true;
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpEditScopes-mcpcli_1')),
        );
        expect(
          find.byKey(const Key('inboundMcpEditUnknownScopesNotice')),
          findsOneWidget,
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpEditScope-memory:propose')),
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpEditScopesSubmit')),
        );
        expect(find.text('audit write failed after commit'), findsOneWidget);
        await tester.tap(find.text('Cancel'));
        await tester.pumpAndSettle();
        // Reload triggered by error path shows the newly committed scope.
        expect(find.text('Propose memory'), findsOneWidget);

        // Post-commit create failure reloads the list too.
        api
          ..createError = const TuringApiException(
            code: 'unavailable',
            message: 'create response dropped',
          )
          ..commitBeforeCreateError = true;
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpAddClientButton')),
        );
        await tester.enterText(
          find.byKey(const Key('inboundMcpCreateName')),
          'Committed Client',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpCreateSubmit')),
        );
        expect(find.text('create response dropped'), findsOneWidget);
        await tester.tap(find.text('Cancel'));
        await tester.pumpAndSettle();
        expect(find.text('Committed Client'), findsOneWidget);

        // Rotate failure shows error inside modal and unlocks controls.
        api.rotateError = const TuringApiException(
          code: 'failed_precondition',
          message: 'client already rotated',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpRotateToken-mcpcli_1')),
        );
        await tester.tap(find.byKey(const Key('inboundMcpConfirmRotate')));
        await tester.pumpAndSettle();
        expect(find.text('client already rotated'), findsOneWidget);
        await tester.tap(find.text('Cancel'));
        await tester.pumpAndSettle();

        // Subscription revoke, client revoke, and client delete failures
        // surface snackbars and leave controls unlocked.
        api.revokeSubError = const TuringApiException(
          code: 'unavailable',
          message: 'sub revoke failed',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpRevokeSub-sub_1')),
        );
        await tester.tap(find.byKey(const Key('inboundMcpConfirmRevokeSub')));
        await tester.pumpAndSettle();
        expect(find.textContaining('sub revoke failed'), findsOneWidget);

        api.revokeClientError = const TuringApiException(
          code: 'unavailable',
          message: 'client revoke failed',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpRevokeClient-mcpcli_1')),
        );
        await tester.tap(find.byKey(const Key('inboundMcpConfirmRevoke')));
        await tester.pumpAndSettle();
        expect(find.textContaining('client revoke failed'), findsOneWidget);

        api.deleteClientError = const TuringApiException(
          code: 'unavailable',
          message: 'client delete failed',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('inboundMcpDeleteClient-mcpcli_1')),
        );
        await tester.tap(find.byKey(const Key('inboundMcpConfirmDelete')));
        await tester.pumpAndSettle();
        expect(find.textContaining('client delete failed'), findsOneWidget);
        // Controls remain unlocked after error.
        expect(
          tester
              .widget<TextButton>(
                find.byKey(const Key('inboundMcpDeleteClient-mcpcli_1')),
              )
              .onPressed,
          isNotNull,
        );
      },
    );

    for (final brightness in [Brightness.dark, Brightness.light]) {
      testWidgets('fits narrow 320px viewport cleanly in $brightness mode', (
        tester,
      ) async {
        final api = _InboundMcpApi(
          clients: [
            InboundMcpClient(
              clientId: 'mcpcli_long',
              name: 'Very Long External MCP Host Client Name Example',
              tokenHint: '••••••••wxyz',
              scopes: InboundMcpScope.selectable,
              allowedSessionIds: const ['sess_very_long_identifier_1234567890'],
              status: InboundMcpClientStatus.active,
              activeSubscriptionCount: 2,
            ),
          ],
          subscriptions: [
            InboundMcpEventSubscription(
              subscriptionId: 'sub_long',
              clientId: 'mcpcli_long',
              eventName: 'delegation.finished',
              callbackUrl:
                  'https://hooks.very-long-subdomain.example.com/v1/mcp/events/callback',
              status: InboundMcpSubscriptionStatus.active,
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
          child: InboundMcpSection(apiClient: api),
        ),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

Future<void> _pumpOnMcpsPage(WidgetTester tester, TuringApi api) async {
  tester.view.physicalSize = const Size(1000, 900);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(
    MaterialApp(
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: Scaffold(body: McpsPage(apiClient: api)),
    ),
  );
  await tester.pumpAndSettle();
}

class _CreateCall {
  const _CreateCall({
    required this.name,
    required this.scopes,
    required this.allowedSessionIds,
  });

  final String name;
  final List<InboundMcpScope> scopes;
  final List<String> allowedSessionIds;
}

class _UpdateScopesCall {
  const _UpdateScopesCall({
    required this.clientId,
    required this.scopes,
    required this.allowedSessionIds,
  });

  final String clientId;
  final List<InboundMcpScope> scopes;
  final List<String> allowedSessionIds;
}

class _UnsupportedInboundMcpApi extends TuringApi
    with
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoIntegrationsApi,
        NoRemoteEgressApi,
        NoSessionLifecycleApi,
        NoSkillsApi,
        NoTelemetryApi {
  @override
  Future<McpRegistrySnapshot> listMcpServers() async =>
      McpRegistrySnapshot(servers: const [], unsupported: const []);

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

class _InboundMcpApi extends _UnsupportedInboundMcpApi {
  _InboundMcpApi({
    List<InboundMcpClient>? clients,
    List<InboundMcpEventSubscription>? subscriptions,
  }) : clients = List.of(clients ?? const []),
       subscriptions = List.of(subscriptions ?? const []);

  final List<InboundMcpClient> clients;
  final List<InboundMcpEventSubscription> subscriptions;
  Object? listError;
  Object? subscriptionsError;
  Object? createError;
  bool commitBeforeCreateError = false;
  Object? updateScopesError;
  bool commitBeforeUpdateScopesError = false;
  Object? rotateError;
  Object? revokeClientError;
  Object? deleteClientError;
  Object? revokeSubError;
  Completer<List<InboundMcpClient>>? listGate;
  String nextCreatedToken = 'tmcp_default_created';
  String nextRotatedToken = 'tmcp_default_rotated';
  final List<_CreateCall> createCalls = [];
  final List<_UpdateScopesCall> updatedScopeCalls = [];
  final List<String> revokedClientIds = [];
  final List<String> deletedClientIds = [];
  final List<String> revokedSubscriptionIds = [];

  @override
  Future<List<InboundMcpClient>> listInboundMcpClients() async {
    if (listError != null) throw listError!;
    final gate = listGate;
    if (gate != null) {
      listGate = null;
      return gate.future;
    }
    return List.of(clients);
  }

  @override
  Future<InboundMcpClientSecret> createInboundMcpClient({
    required String name,
    List<InboundMcpScope> scopes = const [],
    List<String> allowedSessionIds = const [],
  }) async {
    createCalls.add(
      _CreateCall(
        name: name,
        scopes: List.of(scopes),
        allowedSessionIds: List.of(allowedSessionIds),
      ),
    );
    final client = InboundMcpClient(
      clientId: 'mcpcli_${clients.length + 1}',
      name: name,
      tokenHint: '••••••••new1',
      scopes: scopes,
      allowedSessionIds: allowedSessionIds,
      status: InboundMcpClientStatus.active,
    );
    if (createError != null) {
      if (commitBeforeCreateError) clients.add(client);
      throw createError!;
    }
    clients.add(client);
    return InboundMcpClientSecret(client: client, bearerToken: nextCreatedToken);
  }

  @override
  Future<InboundMcpClient> updateInboundMcpClientScopes({
    required String clientId,
    required List<InboundMcpScope> scopes,
    List<String> allowedSessionIds = const [],
  }) async {
    updatedScopeCalls.add(
      _UpdateScopesCall(
        clientId: clientId,
        scopes: List.of(scopes),
        allowedSessionIds: List.of(allowedSessionIds),
      ),
    );
    final idx = clients.indexWhere((c) => c.clientId == clientId);
    final existing = clients[idx];
    final updated = InboundMcpClient(
      clientId: existing.clientId,
      name: existing.name,
      tokenHint: existing.tokenHint,
      scopes: scopes,
      allowedSessionIds: allowedSessionIds,
      status: existing.status,
    );
    if (updateScopesError != null) {
      if (commitBeforeUpdateScopesError) clients[idx] = updated;
      throw updateScopesError!;
    }
    clients[idx] = updated;
    return updated;
  }

  @override
  Future<InboundMcpClientSecret> rotateInboundMcpClientToken({
    required String clientId,
  }) async {
    if (rotateError != null) throw rotateError!;
    final idx = clients.indexWhere((c) => c.clientId == clientId);
    final existing = clients[idx];
    final updated = InboundMcpClient(
      clientId: existing.clientId,
      name: existing.name,
      tokenHint: '••••••••rot2',
      scopes: existing.scopes,
      allowedSessionIds: existing.allowedSessionIds,
      status: existing.status,
    );
    clients[idx] = updated;
    return InboundMcpClientSecret(
      client: updated,
      bearerToken: nextRotatedToken,
    );
  }

  @override
  Future<InboundMcpClient> revokeInboundMcpClient({
    required String clientId,
  }) async {
    if (revokeClientError != null) throw revokeClientError!;
    revokedClientIds.add(clientId);
    final idx = clients.indexWhere((c) => c.clientId == clientId);
    final existing = clients[idx];
    final updated = InboundMcpClient(
      clientId: existing.clientId,
      name: existing.name,
      tokenHint: existing.tokenHint,
      scopes: existing.scopes,
      allowedSessionIds: existing.allowedSessionIds,
      status: InboundMcpClientStatus.revoked,
      revokedAt: DateTime.utc(2026, 12, 31, 0, 0, 0),
    );
    clients[idx] = updated;
    return updated;
  }

  @override
  Future<void> deleteInboundMcpClient({required String clientId}) async {
    if (deleteClientError != null) throw deleteClientError!;
    deletedClientIds.add(clientId);
    clients.removeWhere((c) => c.clientId == clientId);
    subscriptions.removeWhere((s) => s.clientId == clientId);
  }

  @override
  Future<List<InboundMcpEventSubscription>> listInboundMcpEventSubscriptions({
    String clientId = '',
  }) async {
    if (subscriptionsError != null) throw subscriptionsError!;
    return clientId.isEmpty
        ? List.of(subscriptions)
        : subscriptions.where((s) => s.clientId == clientId).toList();
  }

  @override
  Future<void> revokeInboundMcpEventSubscription({
    required String subscriptionId,
  }) async {
    if (revokeSubError != null) throw revokeSubError!;
    revokedSubscriptionIds.add(subscriptionId);
    final idx = subscriptions.indexWhere(
      (s) => s.subscriptionId == subscriptionId,
    );
    final existing = subscriptions[idx];
    subscriptions[idx] = InboundMcpEventSubscription(
      subscriptionId: existing.subscriptionId,
      clientId: existing.clientId,
      eventName: existing.eventName,
      callbackUrl: existing.callbackUrl,
      status: InboundMcpSubscriptionStatus.revoked,
    );
  }
}
