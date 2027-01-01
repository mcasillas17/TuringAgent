import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/workspace/channels_section.dart';
import 'package:turing_flutter_app/features/workspace/integrations_page.dart';
import 'package:turing_flutter_app/features/workspace/workspace_pages.dart';
import 'package:turing_flutter_app/constants/app_colors.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/channel.dart';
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
import '../support/no_mcp_registry_api.dart';
import '../support/no_memory_api.dart';
import '../support/no_remote_egress_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_telemetry_api.dart';
import '../support/no_webhook_api.dart';

void main() {
  group('ChannelsSection', () {
    testWidgets(
      'displays honest platform-custody disclosure, bindings, unreadable warning, and filterable delivery ledger',
      (tester) async {
        final api = _ChannelsApi(
          bindings: [
            ChannelBinding(
              bindingId: 'chb_1',
              platform: ChannelPlatform.slack,
              displayName: 'Personal Slack DM',
              workspaceId: 'T01234567',
              ownerUserId: 'U01234567',
              dmChannelId: 'D01234567',
              sessionId: 'sess_dm_1',
              appTokenHint: '••••••••app1',
              botTokenHint: '••••••••bot1',
              signingSecretHint: '••••••••sig1',
              status: ChannelBindingStatus.active,
              allowPointerFallback: true,
              consentGrantedAt: DateTime.utc(2026, 12, 30, 10, 0, 0),
            ),
            ChannelBinding(
              bindingId: 'chb_2',
              platform: ChannelPlatform.slack,
              displayName: 'Old Key Slack DM',
              workspaceId: 'T99999999',
              ownerUserId: 'U99999999',
              dmChannelId: 'D99999999',
              sessionId: 'sess_dm_2',
              appTokenHint: '••••••••old1',
              botTokenHint: '••••••••old2',
              status: ChannelBindingStatus.active,
              allowPointerFallback: false,
              credentialsUnreadable: true,
            ),
            ChannelBinding(
              bindingId: 'chb_3',
              platform: ChannelPlatform.slack,
              displayName: 'Revoked DM',
              workspaceId: 'T55555555',
              ownerUserId: 'U55555555',
              dmChannelId: 'D55555555',
              sessionId: 'sess_dm_3',
              status: ChannelBindingStatus.revoked,
              revokedAt: DateTime.utc(2026, 12, 29, 8, 0, 0),
            ),
          ],
          deliveries: [
            ChannelDelivery(
              deliveryId: 'chd_1',
              bindingId: 'chb_1',
              sessionId: 'sess_dm_1',
              reason: ChannelDeliveryReason.turnReply,
              status: ChannelDeliveryStatus.sent,
              sequence: 1,
              generation: 1,
              attemptCount: 1,
              maxAttempts: 3,
              payloadText: 'Summary posted cleanly.',
              platformMessageId: '1795000001.000100',
              lastAttemptAt: DateTime.utc(2026, 12, 30, 11, 0, 0),
            ),
            ChannelDelivery(
              deliveryId: 'chd_2',
              bindingId: 'chb_1',
              sessionId: 'sess_dm_1',
              reason: ChannelDeliveryReason.usableResult,
              status: ChannelDeliveryStatus.uncertain,
              sequence: 2,
              generation: 2,
              attemptCount: 1,
              maxAttempts: 3,
              isPointerOnly: true,
              payloadText: 'Open Turing to inspect the result.',
              terminalReasonCode: 'lease_expired',
            ),
            ChannelDelivery(
              deliveryId: 'chd_3',
              bindingId: 'chb_2',
              sessionId: 'sess_dm_2',
              reason: ChannelDeliveryReason.actionableObligation,
              status: ChannelDeliveryStatus.gone,
              sequence: 3,
              generation: 1,
              attemptCount: 1,
              maxAttempts: 3,
              terminalReasonCode: 'channel_not_found',
            ),
            ChannelDelivery(
              deliveryId: 'chd_4',
              bindingId: 'chb_2',
              sessionId: 'sess_dm_2',
              reason: ChannelDeliveryReason.dueReminder,
              status: ChannelDeliveryStatus.dropped,
              sequence: 4,
              generation: 1,
              attemptCount: 0,
              maxAttempts: 3,
              terminalReasonCode: 'oversize_refused',
            ),
            ChannelDelivery(
              deliveryId: 'chd_5',
              bindingId: 'chb_1',
              sessionId: 'sess_dm_1',
              reason: ChannelDeliveryReason.requestedStatus,
              status: ChannelDeliveryStatus.queued,
              sequence: 5,
              generation: 1,
              attemptCount: 0,
              maxAttempts: 3,
              payloadText: 'Queued status update',
              nextAttemptAt: DateTime.utc(2026, 12, 30, 12, 0, 0),
            ),
            ChannelDelivery(
              deliveryId: 'chd_6',
              bindingId: 'chb_1',
              sessionId: 'sess_dm_1',
              reason: ChannelDeliveryReason.turnReply,
              status: ChannelDeliveryStatus.inFlight,
              sequence: 6,
              generation: 1,
              attemptCount: 1,
              maxAttempts: 3,
              payloadText: 'Sending reply now.',
            ),
            ChannelDelivery(
              deliveryId: 'chd_7',
              bindingId: 'chb_1',
              sessionId: 'sess_dm_1',
              reason: ChannelDeliveryReason.dueReminder,
              status: ChannelDeliveryStatus.deferred,
              sequence: 7,
              generation: 1,
              attemptCount: 1,
              maxAttempts: 3,
              payloadText: 'Rate-limited reminder.',
              terminalReasonCode: 'rate_limited',
            ),
            ChannelDelivery(
              deliveryId: 'chd_8',
              bindingId: 'chb_2',
              sessionId: 'sess_dm_2',
              reason: ChannelDeliveryReason.requestedStatus,
              status: ChannelDeliveryStatus.expired,
              sequence: 8,
              generation: 1,
              attemptCount: 0,
              maxAttempts: 3,
            ),
          ],
        );

        await _pumpSection(tester, api);

        // Honest third-party custody notice (never claims E2E encryption).
        expect(find.byKey(const Key('channelsCustodyNotice')), findsOneWidget);
        expect(
          find.textContaining(
            'never claims consumer end-to-end encryption over any third-party messaging platform',
          ),
          findsOneWidget,
        );

        // Active binding metadata & hints.
        expect(find.text('Personal Slack DM'), findsWidgets);
        expect(find.text('Workspace: T01234567'), findsOneWidget);
        expect(find.text('Owner: U01234567'), findsOneWidget);
        expect(find.text('DM channel: D01234567'), findsOneWidget);
        expect(find.text('Session: sess_dm_1'), findsOneWidget);
        expect(find.text('App token: ••••••••app1'), findsOneWidget);
        expect(find.text('Bot token: ••••••••bot1'), findsOneWidget);
        expect(find.text('Signing secret: ••••••••sig1'), findsOneWidget);
        expect(
          find.descendant(
            of: find.byKey(const ValueKey('channel-binding-chb_1')),
            matching: find.text('Oversize: app pointer'),
          ),
          findsOneWidget,
        );

        // Unreadable credential warning hides stale hints.
        expect(
          find.textContaining('cannot be decrypted with the backend'),
          findsOneWidget,
        );
        expect(find.text('App token: ••••••••old1'), findsNothing);
        expect(find.text('Oversize: drop content-free'), findsOneWidget);

        // Revoked binding hides rotate/revoke actions.
        expect(find.text('Revoked 2026-12-29 08:00:00 UTC'), findsOneWidget);
        expect(
          find.byKey(const Key('channelsRotateTokens-chb_3')),
          findsNothing,
        );
        expect(
          find.byKey(const Key('channelsRevokeBinding-chb_3')),
          findsNothing,
        );
        expect(
          find.byKey(const Key('channelsDeleteBinding-chb_3')),
          findsOneWidget,
        );

        // Durable delivery ledger renders all 8 distinct statuses & warnings.
        expect(find.text('Outbound delivery ledger'), findsOneWidget);
        expect(find.byKey(const ValueKey('channel-delivery-chd_1')), findsOneWidget);
        expect(find.byKey(const ValueKey('channel-delivery-chd_2')), findsOneWidget);
        expect(find.byKey(const ValueKey('channel-delivery-chd_3')), findsOneWidget);
        expect(find.byKey(const ValueKey('channel-delivery-chd_4')), findsOneWidget);
        expect(find.byKey(const ValueKey('channel-delivery-chd_5')), findsOneWidget);
        expect(find.byKey(const ValueKey('channel-delivery-chd_6')), findsOneWidget);
        expect(find.byKey(const ValueKey('channel-delivery-chd_7')), findsOneWidget);
        expect(find.byKey(const ValueKey('channel-delivery-chd_8')), findsOneWidget);
        expect(
          find.descendant(
            of: find.byKey(const ValueKey('channel-delivery-chd_6')),
            matching: find.text('In flight'),
          ),
          findsOneWidget,
        );
        expect(
          find.descendant(
            of: find.byKey(const ValueKey('channel-delivery-chd_7')),
            matching: find.text('Deferred'),
          ),
          findsOneWidget,
        );
        expect(
          find.descendant(
            of: find.byKey(const ValueKey('channel-delivery-chd_8')),
            matching: find.text('Expired'),
          ),
          findsOneWidget,
        );
        expect(find.text('App pointer'), findsOneWidget);
        expect(
          find.textContaining('never silently replays uncertain deliveries'),
          findsOneWidget,
        );
        expect(
          find.text('Content-free ledger entry (no message text retained).'),
          findsNWidgets(3),
        );
        expect(find.text('Reason: channel_not_found'), findsOneWidget);
        expect(find.text('Reason: oversize_refused'), findsOneWidget);
        expect(
          find.text('Slack message ID: 1795000001.000100'),
          findsOneWidget,
        );

        // Filter deliveries by status pill.
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsDeliveriesStatusFilter-uncertain')),
        );
        expect(
          find.byKey(const ValueKey('channel-delivery-chd_2')),
          findsOneWidget,
        );
        expect(
          find.byKey(const ValueKey('channel-delivery-chd_1')),
          findsNothing,
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsDeliveriesStatusFilter-all')),
        );

        // Filter deliveries by specific binding.
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsDeliveriesFilter-chb_2')),
        );
        expect(api.deliveryFilterHistory.last, 'chb_2');
        expect(find.text('Reason: channel_not_found'), findsOneWidget);
        expect(find.text('Summary posted cleanly.'), findsNothing);
      },
    );

    testWidgets(
      'displays truncation note when delivery ledger reaches the 200-row limit',
      (tester) async {
        final api = _ChannelsApi(
          deliveries: [
            for (var i = 0; i < 200; i++)
              ChannelDelivery(
                deliveryId: 'chd_$i',
                bindingId: 'chb_1',
                sessionId: 'sess_1',
                reason: ChannelDeliveryReason.turnReply,
                status: ChannelDeliveryStatus.sent,
                sequence: i + 1,
                generation: 1,
                attemptCount: 1,
                maxAttempts: 3,
              ),
          ],
        );
        await _pumpSection(tester, api);
        expect(api.lastDeliveryLimit, 200);
        expect(
          find.byKey(const Key('channelsDeliveriesTruncatedNote')),
          findsOneWidget,
        );
        expect(
          find.text('Showing the most recent 200 deliveries.'),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'disables binding creation when credential storage is unconfigured and hides cleanly when unsupported on IntegrationsPage',
      (tester) async {
        final api = _ChannelsApi(
          credentialStorageConfigured: false,
          storageUnconfiguredReason: 'TURING_INTEGRATION_KEY is unset',
        );
        await _pumpSection(tester, api);
        expect(
          find.byKey(const Key('channelsStorageUnconfiguredNotice')),
          findsOneWidget,
        );
        expect(find.text('TURING_INTEGRATION_KEY is unset'), findsOneWidget);
        expect(
          tester
              .widget<FilledButton>(
                find.byKey(const Key('channelsAddBindingButton')),
              )
              .onPressed,
          isNull,
        );

        await _pumpOnIntegrationsPage(tester, _UnsupportedChannelsApi());
        expect(
          find.text('Channels (Slack, Telegram, WhatsApp & Teams)'),
          findsNothing,
        );
        expect(find.text('Could not load channel bindings'), findsNothing);
      },
    );

    testWidgets(
      'surfaces load errors with retry and keeps bindings usable when deliveries fail',
      (tester) async {
        final api = _ChannelsApi()
          ..listError = const TuringApiException(
            code: 'unavailable',
            message: 'channels offline',
          );
        await _pumpSection(tester, api);
        expect(find.text('Could not load channel bindings'), findsOneWidget);
        expect(find.text('channels offline'), findsOneWidget);

        api
          ..listError = null
          ..deliveriesError = const TuringApiException(
            code: 'unavailable',
            message: 'ledger read failed',
          )
          ..bindings.add(
            ChannelBinding(
              bindingId: 'chb_1',
              platform: ChannelPlatform.slack,
              displayName: 'Work Slack DM',
              workspaceId: 'T11111111',
              ownerUserId: 'U11111111',
              dmChannelId: 'D11111111',
              sessionId: 'sess_1',
              status: ChannelBindingStatus.active,
            ),
          );
        await _tapVisible(tester, find.text('Try again'));
        expect(find.text('Work Slack DM'), findsWidgets);
        expect(find.text('Could not load channel deliveries'), findsOneWidget);
        expect(find.text('ledger read failed'), findsOneWidget);
      },
    );

    testWidgets(
      'validates Slack DM IDs and tokens, enforces explicit custody consent, and clears write-only secrets',
      (tester) async {
        const secretApp = 'xapp-1-A0123456789-secret-app-token';
        const secretBot = 'xoxb-0123456789-secret-bot-token';
        const secretSign = 'signing-secret-xyz-987654';

        final api = _ChannelsApi();
        await _pumpSection(tester, api);

        await _tapVisible(
          tester,
          find.byKey(const Key('channelsAddBindingButton')),
        );

        // Submit disabled until explicit custody consent is ticked.
        expect(
          tester
              .widget<FilledButton>(
                find.byKey(const Key('channelsCreateSubmit')),
              )
              .onPressed,
          isNull,
        );
        await _tapVisible(tester, find.byKey(const Key('channelsCreateConsent')));
        expect(
          tester
              .widget<FilledButton>(
                find.byKey(const Key('channelsCreateSubmit')),
              )
              .onPressed,
          isNotNull,
        );

        // Reject group channel ID (C...) before any RPC.
        await tester.enterText(
          find.byKey(const Key('channelsCreateDisplayName')),
          'Owner Slack DM',
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateWorkspaceId')),
          'T01234567',
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateOwnerUserId')),
          'U01234567',
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateDmChannelId')),
          'C01234567',
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateAppToken')),
          secretApp,
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateBotToken')),
          secretBot,
        );
        await _tapVisible(tester, find.byKey(const Key('channelsCreateSubmit')));
        expect(
          find.textContaining('direct-message channel IDs starting with D'),
          findsOneWidget,
        );
        expect(api.createCalls, isEmpty);

        // Reject bad app token prefix.
        await tester.enterText(
          find.byKey(const Key('channelsCreateDmChannelId')),
          'D01234567',
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateAppToken')),
          'not-xapp-token',
        );
        await _tapVisible(tester, find.byKey(const Key('channelsCreateSubmit')));
        expect(
          find.textContaining('App token must start with xapp-'),
          findsOneWidget,
        );
        expect(api.createCalls, isEmpty);

        // Backend error clears all write-only token controllers.
        api.createError = const TuringApiException(
          code: 'failed_precondition',
          message: 'binding conflict',
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateAppToken')),
          secretApp,
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateSigningSecret')),
          secretSign,
        );
        await _tapVisible(tester, find.byKey(const Key('channelsCreateSubmit')));
        expect(find.text('binding conflict'), findsOneWidget);
        expect(
          tester
              .widget<TextField>(find.byKey(const Key('channelsCreateAppToken')))
              .controller!
              .text,
          isEmpty,
        );
        expect(
          tester
              .widget<TextField>(find.byKey(const Key('channelsCreateBotToken')))
              .controller!
              .text,
          isEmpty,
        );
        expect(
          tester
              .widget<TextField>(
                find.byKey(const Key('channelsCreateSigningSecret')),
              )
              .controller!
              .text,
          isEmpty,
        );

        // Valid submission succeeds and never echoes raw secrets.
        api.createError = null;
        await tester.enterText(
          find.byKey(const Key('channelsCreateAppToken')),
          secretApp,
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateBotToken')),
          secretBot,
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateSigningSecret')),
          secretSign,
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsCreatePointerFallback')),
        );
        await _tapVisible(tester, find.byKey(const Key('channelsCreateSubmit')));

        expect(api.createCalls, hasLength(1));
        final call = api.createCalls.single;
        expect(call.displayName, 'Owner Slack DM');
        expect(call.workspaceId, 'T01234567');
        expect(call.ownerUserId, 'U01234567');
        expect(call.dmChannelId, 'D01234567');
        expect(call.appToken, secretApp);
        expect(call.botToken, secretBot);
        expect(call.signingSecret, secretSign);
        expect(call.consentAcknowledged, isTrue);
        expect(call.disablePointerFallback, isTrue);

        expect(find.text('Owner Slack DM'), findsWidgets);
        expect(find.text(secretApp), findsNothing);
        expect(find.text(secretBot), findsNothing);
        expect(find.text(secretSign), findsNothing);
      },
    );

    testWidgets(
      'rotates write-only tokens, revokes, and deletes bindings cleanly',
      (tester) async {
        final api = _ChannelsApi(
          bindings: [
            ChannelBinding(
              bindingId: 'chb_1',
              platform: ChannelPlatform.slack,
              displayName: 'Primary DM',
              workspaceId: 'T01234567',
              ownerUserId: 'U01234567',
              dmChannelId: 'D01234567',
              sessionId: 'sess_1',
              appTokenHint: '••••••••old1',
              botTokenHint: '••••••••old2',
              status: ChannelBindingStatus.active,
            ),
          ],
        );
        await _pumpSection(tester, api);

        // Rotate tokens validation (at least one required).
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsRotateTokens-chb_1')),
        );
        await _tapVisible(tester, find.byKey(const Key('channelsRotateSubmit')));
        expect(
          find.text('Enter at least one token or signing secret to rotate.'),
          findsOneWidget,
        );
        expect(api.rotateCalls, isEmpty);

        // Failed rotation clears all three write-only secret fields and shows error.
        api.rotateError = const TuringApiException(
          code: 'unavailable',
          message: 'rotation failed',
        );
        await tester.enterText(
          find.byKey(const Key('channelsRotateAppToken')),
          'xapp-failed-secret-1111',
        );
        await tester.enterText(
          find.byKey(const Key('channelsRotateBotToken')),
          'xoxb-failed-secret-2222',
        );
        await tester.enterText(
          find.byKey(const Key('channelsRotateSigningSecret')),
          'signing-failed-3333',
        );
        await _tapVisible(tester, find.byKey(const Key('channelsRotateSubmit')));
        expect(find.text('rotation failed'), findsOneWidget);
        expect(
          tester
              .widget<TextField>(find.byKey(const Key('channelsRotateAppToken')))
              .controller!
              .text,
          isEmpty,
        );
        expect(
          tester
              .widget<TextField>(find.byKey(const Key('channelsRotateBotToken')))
              .controller!
              .text,
          isEmpty,
        );
        expect(
          tester
              .widget<TextField>(
                find.byKey(const Key('channelsRotateSigningSecret')),
              )
              .controller!
              .text,
          isEmpty,
        );

        // Valid rotation sends write-only secret and never echoes it.
        api.rotateError = null;
        const rotatedBot = 'xoxb-rotated-secret-value-9999';
        await tester.enterText(
          find.byKey(const Key('channelsRotateBotToken')),
          rotatedBot,
        );
        await _tapVisible(tester, find.byKey(const Key('channelsRotateSubmit')));
        expect(api.rotateCalls, hasLength(1));
        expect(api.rotateCalls.single.bindingId, 'chb_1');
        expect(api.rotateCalls.single.botToken, rotatedBot);
        expect(find.text(rotatedBot), findsNothing);
        expect(find.text('Bot token: ••••••••9999'), findsOneWidget);

        // Revoke error shows SnackBar; retry succeeds.
        api.revokeError = const TuringApiException(
          code: 'unavailable',
          message: 'channel revoke failed',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsRevokeBinding-chb_1')),
        );
        await tester.tap(find.byKey(const Key('channelsConfirmRevoke')));
        await tester.pumpAndSettle();
        expect(find.textContaining('channel revoke failed'), findsOneWidget);

        api.revokeError = null;
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsRevokeBinding-chb_1')),
        );
        await tester.tap(find.byKey(const Key('channelsConfirmRevoke')));
        await tester.pumpAndSettle();
        expect(api.revokedBindingIds, ['chb_1']);

        // Delete error shows SnackBar; retry succeeds.
        api.deleteError = const TuringApiException(
          code: 'unavailable',
          message: 'channel delete failed',
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsDeleteBinding-chb_1')),
        );
        await tester.tap(find.byKey(const Key('channelsConfirmDelete')));
        await tester.pumpAndSettle();
        expect(find.textContaining('channel delete failed'), findsOneWidget);

        api.deleteError = null;
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsDeleteBinding-chb_1')),
        );
        await tester.tap(find.byKey(const Key('channelsConfirmDelete')));
        await tester.pumpAndSettle();
        expect(api.deletedBindingIds, ['chb_1']);
        expect(find.text('No channel bindings configured'), findsOneWidget);
      },
    );

    testWidgets(
      'creates Telegram DM binding with honest custody consent, strict numeric ID and token validation, and secret clearing',
      (tester) async {
        const tgBotSecret = '123456789:AABBccDDeeFFggHHiiJJkkLLmmNN';
        final api = _ChannelsApi();
        await _pumpSection(tester, api);

        await _tapVisible(
          tester,
          find.byKey(const Key('channelsAddBindingButton')),
        );

        // Enter a Slack bot token and tick Slack consent, then switch to
        // Telegram — both the shared bot-token controller and consent must reset!
        await tester.enterText(
          find.byKey(const Key('channelsCreateBotToken')),
          'xoxb-stale-slack-secret-1234',
        );
        await _tapVisible(tester, find.byKey(const Key('channelsCreateConsent')));
        expect(
          tester
              .widget<FilledButton>(
                find.byKey(const Key('channelsCreateSubmit')),
              )
              .onPressed,
          isNotNull,
        );

        await _tapVisible(
          tester,
          find.byKey(const Key('channelsCreatePlatform-telegram')),
        );
        expect(
          tester
              .widget<TextField>(find.byKey(const Key('channelsCreateBotToken')))
              .controller!
              .text,
          isEmpty,
        );
        expect(
          tester
              .widget<FilledButton>(
                find.byKey(const Key('channelsCreateSubmit')),
              )
              .onPressed,
          isNull,
        );

        // Slack-only fields disappear; Telegram-specific fields and custody text show.
        expect(
          find.byKey(const Key('channelsCreateWorkspaceId')),
          findsNothing,
        );
        expect(find.byKey(const Key('channelsCreateAppToken')), findsNothing);
        expect(
          find.byKey(const Key('channelsCreateSigningSecret')),
          findsNothing,
        );
        expect(
          find.textContaining('Bot API DMs are not end-to-end encrypted'),
          findsOneWidget,
        );

        await _tapVisible(tester, find.byKey(const Key('channelsCreateConsent')));

        // Reject negative Telegram group chat ID before any RPC.
        await tester.enterText(
          find.byKey(const Key('channelsCreateDisplayName')),
          'Owner Telegram DM',
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateOwnerUserId')),
          '123456789',
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateDmChannelId')),
          '-1001234567890',
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateBotToken')),
          tgBotSecret,
        );
        await _tapVisible(tester, find.byKey(const Key('channelsCreateSubmit')));
        expect(
          find.text(
            'Only positive numeric Telegram private chat IDs are supported; group chats and channels are refused.',
          ),
          findsOneWidget,
        );
        expect(api.createCalls, isEmpty);

        // Reject mismatched owner user ID and private DM chat ID.
        await tester.enterText(
          find.byKey(const Key('channelsCreateDmChannelId')),
          '987654321',
        );
        await _tapVisible(tester, find.byKey(const Key('channelsCreateSubmit')));
        expect(
          find.text(
            'For Telegram private direct messages, owner user ID and private DM chat ID must match.',
          ),
          findsOneWidget,
        );
        expect(api.createCalls, isEmpty);

        // Reject int64 overflow ID.
        await tester.enterText(
          find.byKey(const Key('channelsCreateOwnerUserId')),
          '9223372036854775808',
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateDmChannelId')),
          '9223372036854775808',
        );
        await _tapVisible(tester, find.byKey(const Key('channelsCreateSubmit')));
        expect(
          find.text('Owner user ID must be a positive numeric Telegram user ID.'),
          findsOneWidget,
        );
        expect(api.createCalls, isEmpty);

        // Reject malformed Telegram Bot API token.
        await tester.enterText(
          find.byKey(const Key('channelsCreateOwnerUserId')),
          '123456789',
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateDmChannelId')),
          '123456789',
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateBotToken')),
          '12345:short',
        );
        await _tapVisible(tester, find.byKey(const Key('channelsCreateSubmit')));
        expect(
          find.textContaining('Telegram Bot API format'),
          findsOneWidget,
        );
        expect(api.createCalls, isEmpty);

        // Backend error clears the write-only bot token field.
        api.createError = const TuringApiException(
          code: 'already_exists',
          message: 'another active Telegram binding already uses this bot token',
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateBotToken')),
          tgBotSecret,
        );
        await _tapVisible(tester, find.byKey(const Key('channelsCreateSubmit')));
        expect(
          find.textContaining('already uses this bot token'),
          findsOneWidget,
        );
        expect(
          tester
              .widget<TextField>(find.byKey(const Key('channelsCreateBotToken')))
              .controller!
              .text,
          isEmpty,
        );

        // Valid Telegram creation succeeds with empty appToken & signingSecret.
        api.createError = null;
        await tester.enterText(
          find.byKey(const Key('channelsCreateBotToken')),
          tgBotSecret,
        );
        await _tapVisible(tester, find.byKey(const Key('channelsCreateSubmit')));

        expect(api.createCalls, hasLength(1));
        final call = api.createCalls.single;
        expect(call.platform, ChannelPlatform.telegram);
        expect(call.displayName, 'Owner Telegram DM');
        expect(call.workspaceId, 'telegram');
        expect(call.ownerUserId, '123456789');
        expect(call.dmChannelId, '123456789');
        expect(call.appToken, isEmpty);
        expect(call.botToken, tgBotSecret);
        expect(call.signingSecret, isEmpty);
        expect(call.consentAcknowledged, isTrue);

        // Rendered Telegram card shows Telegram chip, Owner & Private chat IDs,
        // bot token hint only, and never echoes raw token or Workspace: telegram.
        expect(find.text('Owner Telegram DM'), findsWidgets);
        expect(find.text('Telegram long-polling DM'), findsOneWidget);
        expect(find.text('Owner: 123456789'), findsOneWidget);
        expect(find.text('Private chat: 123456789'), findsOneWidget);
        expect(find.text('Workspace: telegram'), findsNothing);
        expect(find.textContaining('App token:'), findsNothing);
        expect(find.textContaining('Signing secret:'), findsNothing);
        expect(find.text(tgBotSecret), findsNothing);
      },
    );

    testWidgets(
      'rotates Telegram bot token only, revokes with Telegram copy, and displays Telegram delivery ledger entries',
      (tester) async {
        final api = _ChannelsApi(
          bindings: [
            ChannelBinding(
              bindingId: 'chb_tg',
              platform: ChannelPlatform.telegram,
              displayName: 'Personal Telegram DM',
              workspaceId: 'telegram',
              ownerUserId: '555123456',
              dmChannelId: '555123456',
              sessionId: 'sess_tg_1',
              botTokenHint: '••••••••tg01',
              status: ChannelBindingStatus.active,
              allowPointerFallback: true,
              consentGrantedAt: DateTime.utc(2026, 12, 30, 10, 0, 0),
            ),
          ],
          deliveries: [
            ChannelDelivery(
              deliveryId: 'chd_tg_1',
              bindingId: 'chb_tg',
              sessionId: 'sess_tg_1',
              reason: ChannelDeliveryReason.turnReply,
              status: ChannelDeliveryStatus.sent,
              sequence: 1,
              generation: 1,
              attemptCount: 1,
              maxAttempts: 3,
              payloadText: 'Telegram reply delivered cleanly.',
              platformMessageId: '4242',
              lastAttemptAt: DateTime.utc(2026, 12, 30, 11, 0, 0),
            ),
            ChannelDelivery(
              deliveryId: 'chd_orphan',
              bindingId: 'chb_removed',
              sessionId: 'sess_old',
              reason: ChannelDeliveryReason.usableResult,
              status: ChannelDeliveryStatus.sent,
              sequence: 2,
              generation: 1,
              attemptCount: 1,
              maxAttempts: 3,
              payloadText: 'Historical reply.',
              platformMessageId: '9999',
            ),
          ],
        );
        await _pumpSection(tester, api);

        // Delivery ledger renders platform-accurate message ID labels.
        expect(find.text('Telegram message ID: 4242'), findsOneWidget);
        expect(find.text('Platform message ID: 9999'), findsOneWidget);

        // Open rotate dialog: Slack app token & signing secret must be hidden.
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsRotateTokens-chb_tg')),
        );
        expect(
          find.text('Rotate bot token for "Personal Telegram DM"'),
          findsOneWidget,
        );
        expect(find.byKey(const Key('channelsRotateAppToken')), findsNothing);
        expect(
          find.byKey(const Key('channelsRotateSigningSecret')),
          findsNothing,
        );
        expect(find.byKey(const Key('channelsRotateBotToken')), findsOneWidget);

        // Empty submission rejected cleanly.
        await _tapVisible(tester, find.byKey(const Key('channelsRotateSubmit')));
        expect(
          find.text('Enter a replacement Telegram bot token to rotate.'),
          findsOneWidget,
        );
        expect(api.rotateCalls, isEmpty);

        // Bad format rejected before RPC.
        await tester.enterText(
          find.byKey(const Key('channelsRotateBotToken')),
          'xoxb-wrong-platform-token',
        );
        await _tapVisible(tester, find.byKey(const Key('channelsRotateSubmit')));
        expect(
          find.textContaining('Telegram Bot API format'),
          findsOneWidget,
        );
        expect(api.rotateCalls, isEmpty);

        // Valid Telegram bot token rotation succeeds without app token.
        const rotatedTgToken = '555123456:ZZYYxxWWvvUUttSSrrQQppOO7777';
        await tester.enterText(
          find.byKey(const Key('channelsRotateBotToken')),
          rotatedTgToken,
        );
        await _tapVisible(tester, find.byKey(const Key('channelsRotateSubmit')));
        expect(api.rotateCalls, hasLength(1));
        expect(api.rotateCalls.single.bindingId, 'chb_tg');
        expect(api.rotateCalls.single.appToken, isEmpty);
        expect(api.rotateCalls.single.botToken, rotatedTgToken);
        expect(api.rotateCalls.single.signingSecret, isEmpty);
        expect(find.text(rotatedTgToken), findsNothing);
        expect(find.text('Bot token: ••••••••7777'), findsOneWidget);

        // Revoke dialog shows Telegram-specific BotFather copy and revokes cleanly.
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsRevokeBinding-chb_tg')),
        );
        expect(find.textContaining('BotFather'), findsOneWidget);
        await tester.tap(find.byKey(const Key('channelsConfirmRevoke')));
        await tester.pumpAndSettle();
        expect(api.revokedBindingIds, ['chb_tg']);
      },
    );

    testWidgets(
      'creates, rotates, revokes WhatsApp Cloud DM binding with honest Meta custody disclaimer and delivery ledger',
      (tester) async {
        const waAccessToken = 'EAAGm0PX4ZCpsBA_WHATSAPP_ACCESS_1234';
        const waAppSecret = 'meta-whatsapp-app-secret-5678';
        final api = _ChannelsApi(
          deliveries: [
            ChannelDelivery(
              deliveryId: 'chd_wa_1',
              bindingId: 'chb_1',
              sessionId: 'sess_auto_1',
              reason: ChannelDeliveryReason.turnReply,
              status: ChannelDeliveryStatus.sent,
              sequence: 1,
              generation: 1,
              attemptCount: 1,
              maxAttempts: 3,
              payloadText: 'WhatsApp reply sent.',
              platformMessageId: 'wamid.out.101',
            ),
          ],
        );
        await _pumpSection(tester, api);

        await _tapVisible(
          tester,
          find.byKey(const Key('channelsAddBindingButton')),
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsCreatePlatform-whatsapp')),
        );

        // Honest Meta custody notice explicitly disclaims consumer E2E encryption.
        expect(
          find.textContaining('Turing does NOT claim consumer end-to-end encryption'),
          findsOneWidget,
        );
        expect(find.byKey(const Key('channelsCreateAppToken')), findsNothing);
        expect(find.byKey(const Key('channelsCreateDmChannelId')), findsNothing);

        await _tapVisible(tester, find.byKey(const Key('channelsCreateConsent')));
        await tester.enterText(
          find.byKey(const Key('channelsCreateDisplayName')),
          'Owner WhatsApp DM',
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateWorkspaceId')),
          '106540352242922',
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateOwnerUserId')),
          '15551234567',
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateBotToken')),
          waAccessToken,
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateSigningSecret')),
          waAppSecret,
        );
        await _tapVisible(tester, find.byKey(const Key('channelsCreateSubmit')));

        expect(api.createCalls, hasLength(1));
        final call = api.createCalls.single;
        expect(call.platform, ChannelPlatform.whatsapp);
        expect(call.workspaceId, '106540352242922');
        expect(call.ownerUserId, '15551234567');
        expect(call.dmChannelId, '15551234567');
        expect(call.appToken, isEmpty);
        expect(call.botToken, waAccessToken);
        expect(call.signingSecret, waAppSecret);
        expect(call.consentAcknowledged, isTrue);

        expect(find.text('WhatsApp Cloud DM'), findsOneWidget);
        expect(find.text('Phone Number ID: 106540352242922'), findsOneWidget);
        expect(find.text('Owner WhatsApp ID: 15551234567'), findsOneWidget);
        expect(find.text('WhatsApp message ID: wamid.out.101'), findsOneWidget);
        expect(find.text(waAccessToken), findsNothing);
        expect(find.text(waAppSecret), findsNothing);

        // Rotate WhatsApp access token & app secret.
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsRotateTokens-chb_1')),
        );
        expect(find.byKey(const Key('channelsRotateAppToken')), findsNothing);
        await tester.enterText(
          find.byKey(const Key('channelsRotateBotToken')),
          'EAAGm0PX4ZCpsBA_ROTATED_TOKEN_9999',
        );
        await _tapVisible(tester, find.byKey(const Key('channelsRotateSubmit')));
        expect(api.rotateCalls, hasLength(1));
        expect(api.rotateCalls.single.appToken, isEmpty);

        // Revoke dialog shows honest Meta Business Manager disclaimer.
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsRevokeBinding-chb_1')),
        );
        expect(find.textContaining('Meta Business Manager'), findsOneWidget);
        await tester.tap(find.byKey(const Key('channelsConfirmRevoke')));
        await tester.pumpAndSettle();
        expect(api.revokedBindingIds, ['chb_1']);
      },
    );

    testWidgets(
      'creates, validates, rotates, and revokes Microsoft Teams 1:1 DM binding with honest Entra disclaimer',
      (tester) async {
        const tenantId = '11111111-1111-1111-1111-111111111111';
        const ownerAad = '22222222-2222-2222-2222-222222222222';
        const appId = 'aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee';
        const clientSecret = 'entra-client-secret-topsecret-1234';
        final api = _ChannelsApi(
          deliveries: [
            ChannelDelivery(
              deliveryId: 'chd_teams_1',
              bindingId: 'chb_1',
              sessionId: 'sess_auto_1',
              reason: ChannelDeliveryReason.turnReply,
              status: ChannelDeliveryStatus.sent,
              sequence: 1,
              generation: 1,
              attemptCount: 1,
              maxAttempts: 3,
              payloadText: 'Teams reply sent.',
              platformMessageId: 'teams-act-77',
            ),
          ],
        );
        await _pumpSection(tester, api);

        await _tapVisible(
          tester,
          find.byKey(const Key('channelsAddBindingButton')),
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsCreatePlatform-teams')),
        );

        expect(
          find.textContaining('tenant installation alone grants no access'),
          findsOneWidget,
        );
        expect(
          find.byKey(const Key('channelsCreateSigningSecret')),
          findsNothing,
        );

        await _tapVisible(tester, find.byKey(const Key('channelsCreateConsent')));
        await tester.enterText(
          find.byKey(const Key('channelsCreateDisplayName')),
          'Owner Teams DM',
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateWorkspaceId')),
          tenantId,
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateOwnerUserId')),
          ownerAad,
        );
        // Reject Teams channel thread ID before RPC.
        await tester.enterText(
          find.byKey(const Key('channelsCreateDmChannelId')),
          '19:abc@thread.tacv2',
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateAppToken')),
          appId,
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateBotToken')),
          clientSecret,
        );
        await _tapVisible(tester, find.byKey(const Key('channelsCreateSubmit')));
        expect(
          find.textContaining('team channels (@thread.tacv2)'),
          findsOneWidget,
        );
        expect(api.createCalls, isEmpty);

        // Submit valid 1:1 personal conversation ID.
        await tester.enterText(
          find.byKey(const Key('channelsCreateDmChannelId')),
          'a:1personal-dm-id',
        );
        await _tapVisible(tester, find.byKey(const Key('channelsCreateSubmit')));

        expect(api.createCalls, hasLength(1));
        final call = api.createCalls.single;
        expect(call.platform, ChannelPlatform.teams);
        expect(call.workspaceId, tenantId);
        expect(call.ownerUserId, ownerAad);
        expect(call.dmChannelId, 'a:1personal-dm-id');
        expect(call.appToken, appId);
        expect(call.botToken, clientSecret);
        expect(call.signingSecret, isEmpty);
        expect(call.consentAcknowledged, isTrue);

        expect(find.text('Microsoft Teams 1:1 DM'), findsOneWidget);
        expect(find.text('Entra tenant: $tenantId'), findsOneWidget);
        expect(find.text('Owner AAD ID: $ownerAad'), findsOneWidget);
        expect(
          find.text('1:1 conversation: a:1personal-dm-id'),
          findsOneWidget,
        );
        expect(find.text('Teams activity ID: teams-act-77'), findsOneWidget);
        expect(find.text(clientSecret), findsNothing);

        // Rotate Teams Entra client secret.
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsRotateTokens-chb_1')),
        );
        expect(
          find.byKey(const Key('channelsRotateSigningSecret')),
          findsNothing,
        );
        await tester.enterText(
          find.byKey(const Key('channelsRotateBotToken')),
          'entra-rotated-secret-8888',
        );
        await _tapVisible(tester, find.byKey(const Key('channelsRotateSubmit')));
        expect(api.rotateCalls, hasLength(1));
        expect(api.rotateCalls.single.signingSecret, isEmpty);

        // Revoke dialog shows honest Microsoft Entra / Teams admin disclaimer.
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsRevokeBinding-chb_1')),
        );
        expect(find.textContaining('Microsoft Entra / Teams admin'), findsOneWidget);
        await tester.tap(find.byKey(const Key('channelsConfirmRevoke')));
        await tester.pumpAndSettle();
        expect(api.revokedBindingIds, ['chb_1']);
      },
    );

    testWidgets(
      'disables rotate button and uses generic revoke copy for unknown platform bindings',
      (tester) async {
        final api = _ChannelsApi(
          bindings: [
            ChannelBinding(
              bindingId: 'chb_unk',
              platform: ChannelPlatform.unknown,
              displayName: 'Future Platform DM',
              workspaceId: 'future',
              ownerUserId: 'owner_1',
              dmChannelId: 'dm_1',
              sessionId: 'sess_unk',
              status: ChannelBindingStatus.active,
            ),
          ],
        );
        await _pumpSection(tester, api);

        expect(
          tester
              .widget<TextButton>(
                find.byKey(const Key('channelsRotateTokens-chb_unk')),
              )
              .onPressed,
          isNull,
        );

        await _tapVisible(
          tester,
          find.byKey(const Key('channelsRevokeBinding-chb_unk')),
        );
        expect(
          find.text(
            'Revoking immediately destroys the sealed tokens and stops channel ingestion and delivery for this binding.',
          ),
          findsOneWidget,
        );
        expect(
          find.descendant(
            of: find.byType(AlertDialog),
            matching: find.textContaining('Slack'),
          ),
          findsNothing,
        );
        expect(
          find.descendant(
            of: find.byType(AlertDialog),
            matching: find.textContaining('BotFather'),
          ),
          findsNothing,
        );
        await tester.tap(find.byKey(const Key('channelsConfirmRevoke')));
        await tester.pumpAndSettle();
        expect(api.revokedBindingIds, ['chb_unk']);
      },
    );

    testWidgets(
      'enforces exact Telegram numeric ID and Bot API token boundary conditions',
      (tester) async {
        final api = _ChannelsApi();
        await _pumpSection(tester, api);
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsAddBindingButton')),
        );
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsCreatePlatform-telegram')),
        );
        await _tapVisible(tester, find.byKey(const Key('channelsCreateConsent')));
        await tester.enterText(
          find.byKey(const Key('channelsCreateDisplayName')),
          'Boundary Telegram DM',
        );

        // Invalid owner IDs: 0 and leading zero.
        for (final badId in const ['0', '012345']) {
          await tester.enterText(
            find.byKey(const Key('channelsCreateOwnerUserId')),
            badId,
          );
          await tester.enterText(
            find.byKey(const Key('channelsCreateDmChannelId')),
            badId,
          );
          await tester.enterText(
            find.byKey(const Key('channelsCreateBotToken')),
            '12345:${'A' * 20}',
          );
          await _tapVisible(
            tester,
            find.byKey(const Key('channelsCreateSubmit')),
          );
          expect(
            find.text(
              'Owner user ID must be a positive numeric Telegram user ID.',
            ),
            findsOneWidget,
            reason: 'badId=$badId must be rejected',
          );
          expect(api.createCalls, isEmpty);
        }

        // Exact max int64 ID (9223372036854775807) is valid, so invalid tokens
        // hit token validation rather than ID validation.
        const maxInt64 = '9223372036854775807';
        await tester.enterText(
          find.byKey(const Key('channelsCreateOwnerUserId')),
          maxInt64,
        );
        await tester.enterText(
          find.byKey(const Key('channelsCreateDmChannelId')),
          maxInt64,
        );
        for (final badToken in [
          'nocolontoken12345678901234567890',
          '0:${'A' * 20}',
          '12345:${'A' * 19}!',
          '12345:${'A' * 19}',
          '12345:${'A' * 257}',
        ]) {
          await tester.enterText(
            find.byKey(const Key('channelsCreateBotToken')),
            badToken,
          );
          await _tapVisible(
            tester,
            find.byKey(const Key('channelsCreateSubmit')),
          );
          expect(
            find.text(
              'Bot token must match Telegram Bot API format (<bot_id>:<secret>) with a 20–256 character secret.',
            ),
            findsOneWidget,
            reason: 'badToken=$badToken must be rejected',
          );
          expect(api.createCalls, isEmpty);
        }

        // Exact 20-char and 256-char secrets with maxInt64 ID both succeed.
        final minSecretToken = '12345:${'A' * 20}';
        await tester.enterText(
          find.byKey(const Key('channelsCreateBotToken')),
          minSecretToken,
        );
        await _tapVisible(tester, find.byKey(const Key('channelsCreateSubmit')));
        expect(api.createCalls, hasLength(1));
        expect(api.createCalls.single.ownerUserId, maxInt64);
        expect(api.createCalls.single.botToken, minSecretToken);

        // Rotate with exact 256-char secret succeeds too.
        final maxSecretToken = '12345:${'Z' * 256}';
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsRotateTokens-chb_1')),
        );
        await tester.enterText(
          find.byKey(const Key('channelsRotateBotToken')),
          maxSecretToken,
        );
        await _tapVisible(tester, find.byKey(const Key('channelsRotateSubmit')));
        expect(api.rotateCalls, hasLength(1));
        expect(api.rotateCalls.single.botToken, maxSecretToken);
      },
    );

    for (final brightness in [Brightness.dark, Brightness.light]) {
      testWidgets('fits narrow 320px viewport cleanly (list + dialog) in $brightness mode', (
        tester,
      ) async {
        final api = _ChannelsApi(
          bindings: [
            ChannelBinding(
              bindingId: 'chb_long',
              platform: ChannelPlatform.slack,
              displayName: 'Very Long Slack Socket Mode Direct Message Binding',
              workspaceId: 'T0123456789ABCDEF',
              ownerUserId: 'U0123456789ABCDEF',
              dmChannelId: 'D0123456789ABCDEF',
              sessionId: 'sess_very_long_identifier_1234567890',
              appTokenHint: '••••••••abcd',
              botTokenHint: '••••••••efgh',
              status: ChannelBindingStatus.active,
            ),
          ],
          deliveries: [
            ChannelDelivery(
              deliveryId: 'chd_long',
              bindingId: 'chb_long',
              sessionId: 'sess_very_long_identifier_1234567890',
              reason: ChannelDeliveryReason.actionableObligation,
              status: ChannelDeliveryStatus.uncertain,
              sequence: 12,
              generation: 3,
              attemptCount: 2,
              maxAttempts: 3,
              isPointerOnly: true,
              payloadText:
                  'An action item requires review inside the Turing desktop app.',
              terminalReasonCode: 'in_flight_lease_expired',
              lastAttemptAt: DateTime.utc(2026, 12, 31, 0, 0, 0),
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

        await _tapVisible(
          tester,
          find.byKey(const Key('channelsAddBindingButton')),
        );
        expect(find.byKey(const Key('channelsCreateSubmit')), findsOneWidget);
        expect(tester.takeException(), isNull);
        await _tapVisible(
          tester,
          find.byKey(const Key('channelsCreatePlatform-telegram')),
        );
        expect(
          find.byKey(const Key('channelsCreateWorkspaceId')),
          findsNothing,
        );
        expect(tester.takeException(), isNull);
        await tester.tap(find.text('Cancel'));
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);
      });
    }

    testWidgets(
      'WorkspaceChoicePill exposes disabled semantics when onTap is null',
      (tester) async {
        await tester.pumpWidget(
          const MaterialApp(
            home: Scaffold(
              body: WorkspaceChoicePill(
                key: Key('disabledPill'),
                label: 'Disabled filter',
                selected: false,
                palette: AppPalette.dark(),
                onTap: null,
              ),
            ),
          ),
        );
        final semanticsWidget = tester.widget<Semantics>(
          find
              .descendant(
                of: find.byKey(const Key('disabledPill')),
                matching: find.byType(Semantics),
              )
              .first,
        );
        expect(semanticsWidget.properties.enabled, isFalse);
      },
    );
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
          child: ChannelsSection(apiClient: api),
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

class _CreateBindingCall {
  const _CreateBindingCall({
    required this.platform,
    required this.displayName,
    required this.workspaceId,
    required this.ownerUserId,
    required this.dmChannelId,
    required this.sessionId,
    required this.appToken,
    required this.botToken,
    required this.signingSecret,
    required this.consentAcknowledged,
    required this.disablePointerFallback,
  });

  final ChannelPlatform platform;
  final String displayName;
  final String workspaceId;
  final String ownerUserId;
  final String dmChannelId;
  final String sessionId;
  final String appToken;
  final String botToken;
  final String signingSecret;
  final bool consentAcknowledged;
  final bool disablePointerFallback;
}

class _RotateBindingCall {
  const _RotateBindingCall({
    required this.bindingId,
    required this.appToken,
    required this.botToken,
    required this.signingSecret,
  });

  final String bindingId;
  final String appToken;
  final String botToken;
  final String signingSecret;
}

class _UnsupportedChannelsApi extends TuringApi
    with
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoIntegrationsApi,
        NoMcpRegistryApi,
        NoMemoryApi,
        NoRemoteEgressApi,
        NoSessionLifecycleApi,
        NoSkillsApi,
        NoTelemetryApi,
        NoWebhookApi {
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

class _ChannelsApi extends _UnsupportedChannelsApi {
  _ChannelsApi({
    List<ChannelBinding>? bindings,
    List<ChannelDelivery>? deliveries,
    this.credentialStorageConfigured = true,
    this.storageUnconfiguredReason = '',
  }) : bindings = List.of(bindings ?? const []),
       deliveries = List.of(deliveries ?? const []);

  final List<ChannelBinding> bindings;
  final List<ChannelDelivery> deliveries;
  bool credentialStorageConfigured;
  String storageUnconfiguredReason;
  Object? listError;
  Object? deliveriesError;
  Object? createError;
  Object? rotateError;
  Object? revokeError;
  Object? deleteError;
  final List<_CreateBindingCall> createCalls = [];
  final List<_RotateBindingCall> rotateCalls = [];
  final List<String> revokedBindingIds = [];
  final List<String> deletedBindingIds = [];
  final List<String> deliveryFilterHistory = [];
  int? lastDeliveryLimit;

  @override
  Future<ChannelBindingsCatalog> listChannelBindings() async {
    if (listError != null) throw listError!;
    return ChannelBindingsCatalog(
      bindings: List.of(bindings),
      credentialStorageConfigured: credentialStorageConfigured,
      storageUnconfiguredReason: storageUnconfiguredReason,
    );
  }

  @override
  Future<ChannelBinding> createChannelBinding({
    required ChannelPlatform platform,
    required String displayName,
    required String workspaceId,
    required String ownerUserId,
    required String dmChannelId,
    String sessionId = '',
    required String appToken,
    required String botToken,
    String signingSecret = '',
    required bool consentAcknowledged,
    bool disablePointerFallback = false,
  }) async {
    if (createError != null) throw createError!;
    createCalls.add(
      _CreateBindingCall(
        platform: platform,
        displayName: displayName,
        workspaceId: workspaceId,
        ownerUserId: ownerUserId,
        dmChannelId: dmChannelId,
        sessionId: sessionId,
        appToken: appToken,
        botToken: botToken,
        signingSecret: signingSecret,
        consentAcknowledged: consentAcknowledged,
        disablePointerFallback: disablePointerFallback,
      ),
    );
    final created = ChannelBinding(
      bindingId: 'chb_${bindings.length + 1}',
      platform: platform,
      displayName: displayName,
      workspaceId: workspaceId,
      ownerUserId: ownerUserId,
      dmChannelId: dmChannelId,
      sessionId: sessionId.isEmpty ? 'sess_auto_${bindings.length + 1}' : sessionId,
      appTokenHint: appToken.isEmpty ? '' : '••••••••appn',
      botTokenHint: '••••••••botn',
      signingSecretHint: signingSecret.isEmpty ? '' : '••••••••sign',
      status: ChannelBindingStatus.active,
      allowPointerFallback: !disablePointerFallback,
      consentGrantedAt: DateTime.utc(2026, 12, 31, 0, 0, 0),
    );
    bindings.add(created);
    return created;
  }

  @override
  Future<ChannelBinding> rotateChannelBindingTokens({
    required String bindingId,
    String appToken = '',
    String botToken = '',
    String signingSecret = '',
  }) async {
    if (rotateError != null) throw rotateError!;
    rotateCalls.add(
      _RotateBindingCall(
        bindingId: bindingId,
        appToken: appToken,
        botToken: botToken,
        signingSecret: signingSecret,
      ),
    );
    final idx = bindings.indexWhere((b) => b.bindingId == bindingId);
    final existing = bindings[idx];
    String hint(String raw, String fallback) =>
        raw.isEmpty ? fallback : '••••••••${raw.substring(raw.length - 4)}';
    final updated = ChannelBinding(
      bindingId: existing.bindingId,
      platform: existing.platform,
      displayName: existing.displayName,
      workspaceId: existing.workspaceId,
      ownerUserId: existing.ownerUserId,
      dmChannelId: existing.dmChannelId,
      sessionId: existing.sessionId,
      appTokenHint: hint(appToken, existing.appTokenHint),
      botTokenHint: hint(botToken, existing.botTokenHint),
      signingSecretHint: hint(signingSecret, existing.signingSecretHint),
      status: existing.status,
      allowPointerFallback: existing.allowPointerFallback,
      credentialsUnreadable: false,
      consentGrantedAt: existing.consentGrantedAt,
    );
    bindings[idx] = updated;
    return updated;
  }

  @override
  Future<ChannelBinding> revokeChannelBinding({
    required String bindingId,
  }) async {
    if (revokeError != null) throw revokeError!;
    revokedBindingIds.add(bindingId);
    final idx = bindings.indexWhere((b) => b.bindingId == bindingId);
    final existing = bindings[idx];
    final updated = ChannelBinding(
      bindingId: existing.bindingId,
      platform: existing.platform,
      displayName: existing.displayName,
      workspaceId: existing.workspaceId,
      ownerUserId: existing.ownerUserId,
      dmChannelId: existing.dmChannelId,
      sessionId: existing.sessionId,
      status: ChannelBindingStatus.revoked,
      revokedAt: DateTime.utc(2026, 12, 31, 0, 5, 0),
    );
    bindings[idx] = updated;
    return updated;
  }

  @override
  Future<void> deleteChannelBinding({required String bindingId}) async {
    if (deleteError != null) throw deleteError!;
    deletedBindingIds.add(bindingId);
    bindings.removeWhere((b) => b.bindingId == bindingId);
    deliveries.removeWhere((d) => d.bindingId == bindingId);
  }

  @override
  Future<List<ChannelDelivery>> listChannelDeliveries({
    String bindingId = '',
    int limit = 50,
  }) async {
    deliveryFilterHistory.add(bindingId);
    lastDeliveryLimit = limit;
    if (deliveriesError != null) throw deliveriesError!;
    return bindingId.isEmpty
        ? List.of(deliveries)
        : deliveries.where((d) => d.bindingId == bindingId).toList();
  }
}
