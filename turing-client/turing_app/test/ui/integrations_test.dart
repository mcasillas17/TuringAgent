import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:turing_flutter_app/features/workspace/integrations_page.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/integration.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_deletion.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/networking/api_client.dart';

import '../support/no_mcp_registry_api.dart';
import '../support/no_memory_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_external_agents_api.dart';
import '../support/no_automations_api.dart';
import '../support/no_remote_egress_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_telemetry_api.dart';
import '../support/no_webhook_api.dart';

/// What the user types into the credential field. Nothing on screen may ever
/// contain it after the form is submitted.
const _secret = 'shibboleth-app-password-8f31c2';

const _desktop = Size(1400, 900);
const _phone = Size(390, 780);

void main() {
  group('what the page says before anything is connected', () {
    testWidgets('an empty list says so and explains the new egress gate', (
      tester,
    ) async {
      await _pumpPage(tester, _IntegrationsApi());

      expect(find.text('No accounts connected'), findsOneWidget);
      expect(
        find.text('Integration tools use approval and egress policies'),
        findsOneWidget,
      );
      expect(
        find.textContaining('per-run consent'),
        findsOneWidget,
        reason: 'the page names the egress consent consequence up front',
      );
    });

    testWidgets('Gmail and IMAP cards display only their own provider tools', (
      tester,
    ) async {
      final api = _IntegrationsApi()
        ..additionalProviders.addAll([
          const IntegrationProviderInfo(
            kind: IntegrationProviderKind.googleWorkspace,
            displayName: 'Google (Gmail)',
            category: 'Mail',
            supported: true,
            secretLabel: 'OAuth token',
            accountLabel: 'Google email',
            grants: ['Read and draft Gmail messages.'],
          ),
        ])
        ..connections.addAll([
          const IntegrationConnection(
            connectionId: 'conn_gmail',
            provider: IntegrationProviderKind.googleWorkspace,
            displayName: 'Work Gmail',
            state: IntegrationConnectionState.connected,
            grantedScopes: ['Read and draft Gmail messages.'],
          ),
        ])
        ..tools.addAll(const [
          ToolDescriptor(
            serverName: 'integrations',
            toolName: 'github.list_issues',
            policy: ToolPolicy.approvalRequired,
          ),
          ToolDescriptor(
            serverName: 'integrations',
            toolName: 'gmail.list_messages',
            policy: ToolPolicy.approvalRequired,
          ),
          ToolDescriptor(
            serverName: 'integrations',
            toolName: 'gmail.create_draft',
            policy: ToolPolicy.approvalRequired,
          ),
        ]);
      await _pumpPage(tester, api);

      expect(find.text('gmail.list_messages'), findsOneWidget);
      expect(find.text('gmail.create_draft'), findsOneWidget);
      expect(find.text('github.list_issues'), findsNothing);
    });

    testWidgets('a provider that cannot be connected says why, in place', (
      tester,
    ) async {
      await _pumpPage(tester, _IntegrationsApi());

      expect(find.text('Not supported'), findsOneWidget);
      expect(find.text('Google (Gmail, Calendar, Drive)'), findsOneWidget);
      expect(
        find.textContaining(
          'account connections and tools are not implemented',
        ),
        findsOneWidget,
      );
    });

    testWidgets('a backend failure offers a retry rather than an empty page', (
      tester,
    ) async {
      final api = _IntegrationsApi()..listError = StateError('backend down');
      await _pumpPage(tester, api);

      expect(find.text('Could not reach the backend'), findsOneWidget);
      // "No accounts connected" here would be a confident statement about
      // state we just failed to read.
      expect(find.text('No accounts connected'), findsNothing);

      api.listError = null;
      await tester.tap(find.text('Try again'));
      await tester.pumpAndSettle();

      expect(find.text('No accounts connected'), findsOneWidget);
    });
  });

  group('powerless credential transition', () {
    testWidgets('all descriptor-only providers stay visible without forms', (
      tester,
    ) async {
      final api = _IntegrationsApi();
      await _pumpPage(tester, api);
      for (final name in ['Mail (IMAP)', 'Calendar (CalDAV)', 'Notion']) {
        expect(find.text(name), findsOneWidget);
      }
      for (final name in ['IMAP', 'CalDAV', 'Notion']) {
        expect(
          find.textContaining('$name tools are not implemented'),
          findsOneWidget,
        );
      }
      await tester.tap(find.text('Connect an account'));
      await tester.pumpAndSettle();
      expect(find.byType(ChoiceChip), findsOneWidget);
      expect(find.widgetWithText(ChoiceChip, 'GitHub'), findsOneWidget);
      expect(find.text('App password'), findsNothing);
      expect(find.text('Internal integration token'), findsNothing);
    });

    for (final provider in [
      IntegrationProviderKind.imap,
      IntegrationProviderKind.caldav,
      IntegrationProviderKind.notion,
    ]) {
      testWidgets(
        '$provider legacy rows explain missing tools and retain cleanup',
        (tester) async {
          final api = _IntegrationsApi()
            ..connections.add(
              IntegrationConnection(
                connectionId: 'legacy',
                provider: provider,
                displayName: 'Earlier release account',
                state: IntegrationConnectionState.connected,
                grantedScopes: const ['Historical grant.'],
              ),
            );
          await _pumpPage(tester, api);
          expect(find.text('Stored: connected'), findsOneWidget);
          expect(find.text('Recorded consent'), findsOneWidget);
          expect(
            find.textContaining('Saved by an earlier release'),
            findsOneWidget,
          );
          expect(find.text('Revoke access'), findsOneWidget);
          expect(find.text('Remove'), findsOneWidget);
          expect(find.text('What this allows'), findsNothing);
          expect(api.revoked, isEmpty);
          expect(api.deleted, isEmpty);
        },
      );
    }

    for (final failure in ['catalogue', 'tools', 'key']) {
      testWidgets('$failure failure keeps legacy cleanup available', (
        tester,
      ) async {
        final api = _IntegrationsApi()..connections.add(_connected());
        if (failure == 'catalogue') {
          api.catalogueError = StateError('catalogue unavailable');
        }
        if (failure == 'tools') {
          api.toolsError = StateError('tools unavailable');
        }
        if (failure == 'key') api.storageConfigured = false;
        await _pumpPage(tester, api);
        expect(find.text('Personal mail'), findsOneWidget);
        if (failure != 'tools') {
          expect(_connectAccountButton(tester).onPressed, isNull);
        }
        if (failure == 'catalogue') {
          expect(find.text('Provider catalog unavailable'), findsOneWidget);
        }
        if (failure == 'tools') {
          expect(find.text('Tool policies unavailable'), findsOneWidget);
        }
        await tester.ensureVisible(find.text('Revoke access'));
        await tester.tap(find.text('Revoke access'));
        await tester.pumpAndSettle();
        await tester.tap(find.widgetWithText(TextButton, 'Revoke'));
        await tester.pumpAndSettle();
        expect(api.revoked, ['conn_1']);
        expect(find.text('Revoked'), findsOneWidget);
        await tester.ensureVisible(find.text('Remove'));
        await tester.tap(find.text('Remove'));
        await tester.pumpAndSettle();
        await tester.tap(
          find.descendant(
            of: find.byType(AlertDialog),
            matching: find.widgetWithText(TextButton, 'Remove'),
          ),
        );
        await tester.pumpAndSettle();
        expect(api.deleted, ['conn_1']);
      });
    }

    testWidgets('other unsupported rows use neutral retention wording', (
      tester,
    ) async {
      final api = _IntegrationsApi()
        ..connections.add(
          const IntegrationConnection(
            connectionId: 'other',
            provider: IntegrationProviderKind.googleWorkspace,
            displayName: 'Stored Google row',
            state: IntegrationConnectionState.connected,
          ),
        );
      await _pumpPage(tester, api);
      expect(find.textContaining('Saved by an earlier release'), findsNothing);
      expect(
        find.textContaining('The saved credential is retained'),
        findsOneWidget,
      );
      expect(find.text('Revoke access'), findsOneWidget);
      expect(find.text('Remove'), findsOneWidget);
    });

    testWidgets('unreadable GitHub does not advertise tools on its card', (
      tester,
    ) async {
      final api = _IntegrationsApi()
        ..connections.add(
          const IntegrationConnection(
            connectionId: 'old_github',
            provider: IntegrationProviderKind.github,
            displayName: 'Old GitHub key',
            state: IntegrationConnectionState.connected,
            credentialUnreadable: true,
          ),
        )
        ..tools.add(
          const ToolDescriptor(
            serverName: 'integrations',
            toolName: 'github.list_issues',
            policy: ToolPolicy.approvalRequired,
          ),
        );
      await _pumpPage(tester, api);
      expect(find.text('Agent tools'), findsNothing);
      expect(find.text('github.list_issues'), findsNothing);
      expect(find.textContaining('connect the account again'), findsOneWidget);
      expect(find.text('Revoke access'), findsOneWidget);
    });

    testWidgets('failed legacy removal preserves row and reports failure', (
      tester,
    ) async {
      final api = _IntegrationsApi()
        ..connections.add(_connected())
        ..deleteError = StateError('delete refused');
      await _pumpPage(tester, api);
      await tester.ensureVisible(find.text('Remove'));
      await tester.tap(find.text('Remove'));
      await tester.pumpAndSettle();
      expect(find.textContaining('does not revoke'), findsOneWidget);
      await tester.tap(
        find.descendant(
          of: find.byType(AlertDialog),
          matching: find.widgetWithText(TextButton, 'Remove'),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.textContaining('Could not remove it'), findsOneWidget);
      expect(find.text('Stored: connected'), findsOneWidget);
      expect(api.deleted, isEmpty);
    });
  });

  group('connecting an account', () {
    testWidgets(
      'GitHub connect explains tool approval and egress before consent',
      (tester) async {
        await _pumpPage(tester, _IntegrationsApi());
        await tester.tap(find.text('Connect an account'));
        await tester.pumpAndSettle();
        await tester.tap(find.widgetWithText(ChoiceChip, 'GitHub'));
        await tester.pumpAndSettle();

        expect(
          find.textContaining('GitHub tools become available'),
          findsOneWidget,
        );
        expect(find.textContaining('local chat sends'), findsOneWidget);
      },
    );

    testWidgets('the grants are shown before the button can be pressed', (
      tester,
    ) async {
      final api = _IntegrationsApi();
      await _pumpPage(tester, api);

      await tester.tap(find.text('Connect an account'));
      await tester.pumpAndSettle();

      expect(find.text('What this will allow'), findsOneWidget);
      expect(find.textContaining('Read repository data'), findsOneWidget);
      // Unticked to begin with. A pre-ticked consent box is consent nobody
      // gave.
      final checkbox = tester.widget<Checkbox>(find.byType(Checkbox));
      expect(checkbox.value, isFalse);
      expect(_connectButton(tester).onPressed, isNull);
    });

    testWidgets('without consent the credential is never sent', (tester) async {
      final api = _IntegrationsApi();
      await _pumpPage(tester, api);
      await tester.tap(find.text('Connect an account'));
      await tester.pumpAndSettle();

      await _fillForm(tester);
      // Consent left untouched.
      await tester.tap(find.widgetWithText(FilledButton, 'Connect'));
      await tester.pumpAndSettle();

      expect(api.connectCalls, isEmpty);
      expect(find.text('Connect an account'), findsWidgets);
    });

    testWidgets('consenting then connecting stores it and shows the account', (
      tester,
    ) async {
      final api = _IntegrationsApi();
      await _pumpPage(tester, api);
      await tester.tap(find.text('Connect an account'));
      await tester.pumpAndSettle();

      await _fillForm(tester);
      await tester.tap(find.byType(Checkbox));
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(FilledButton, 'Connect'));
      await tester.pumpAndSettle();

      expect(api.connectCalls, hasLength(1));
      final call = api.connectCalls.single;
      expect(call.provider, IntegrationProviderKind.github);
      expect(call.displayName, 'Personal GitHub');
      expect(call.endpoint, isEmpty);
      expect(call.credential, _secret);
      expect(
        call.consentAcknowledged,
        isTrue,
        reason: 'the backend refuses without it, so the client must send it',
      );
      expect(find.text('Personal GitHub'), findsOneWidget);
    });

    testWidgets('the credential never appears on screen afterwards', (
      tester,
    ) async {
      final api = _IntegrationsApi();
      await _pumpPage(tester, api);
      await tester.tap(find.text('Connect an account'));
      await tester.pumpAndSettle();
      await _fillForm(tester);
      await tester.tap(find.byType(Checkbox));
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(FilledButton, 'Connect'));
      await tester.pumpAndSettle();

      expect(find.textContaining(_secret), findsNothing);
      expect(
        find.textContaining('8f31c2'),
        findsNothing,
        reason: 'not even the tail the backend redacts to',
      );
      // What is shown is the backend's redaction.
      expect(find.textContaining('••••'), findsOneWidget);
    });

    testWidgets('switching provider drops a consent given for the other one', (
      tester,
    ) async {
      await _pumpPage(
        tester,
        _IntegrationsApi()..additionalProviders.add(_hypotheticalProvider),
      );
      await tester.tap(find.text('Connect an account'));
      await tester.pumpAndSettle();
      await tester.tap(find.byType(Checkbox));
      await tester.pumpAndSettle();
      expect(_connectButton(tester).onPressed, isNotNull);

      await tester.tap(find.widgetWithText(ChoiceChip, 'GitHub'));
      await tester.pumpAndSettle();

      // The grants on screen are GitHub's now; a tick carried over would
      // record agreement to something never shown.
      expect(_connectButton(tester).onPressed, isNull);
      expect(find.textContaining('Read repository data'), findsOneWidget);
    });

    testWidgets('switching provider does not carry the old fields over', (
      tester,
    ) async {
      final api = _IntegrationsApi()
        ..additionalProviders.add(_hypotheticalProvider);
      await _pumpPage(tester, api);
      await tester.tap(find.text('Connect an account'));
      await tester.pumpAndSettle();
      await _fillHypotheticalForm(tester);

      await tester.tap(find.widgetWithText(ChoiceChip, 'GitHub'));
      await tester.pumpAndSettle();
      // The name is the user's label for the connection, not the provider's,
      // so it stays. Everything provider-specific goes.
      await tester.enterText(
        _fieldFor(tester, 'Personal access token'),
        'github-token-abcdef',
      );
      await tester.tap(find.byType(Checkbox));
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(FilledButton, 'Connect'));
      await tester.pumpAndSettle();

      final call = api.connectCalls.single;
      expect(call.provider, IntegrationProviderKind.github);
      expect(
        call.endpoint,
        isEmpty,
        reason: "a hidden field's value must not be submitted",
      );
      expect(
        call.credential,
        'github-token-abcdef',
        reason: 'the token typed for the other provider must not be sent here',
      );
      expect(call.accountLabel, isEmpty);
    });

    testWidgets('a server field appears only where one is needed', (
      tester,
    ) async {
      await _pumpPage(
        tester,
        _IntegrationsApi()..additionalProviders.add(_hypotheticalProvider),
      );
      await tester.tap(find.text('Connect an account'));
      await tester.pumpAndSettle();

      expect(find.text('Test server'), findsOneWidget);

      await tester.tap(find.widgetWithText(ChoiceChip, 'GitHub'));
      await tester.pumpAndSettle();

      expect(find.text('Test server'), findsNothing);
    });

    testWidgets('a refused connect keeps the form and shows the reason', (
      tester,
    ) async {
      final api = _IntegrationsApi()..connectError = StateError('key missing');
      await _pumpPage(tester, api);
      await tester.tap(find.text('Connect an account'));
      await tester.pumpAndSettle();
      await _fillForm(tester);
      await tester.tap(find.byType(Checkbox));
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(FilledButton, 'Connect'));
      await tester.pumpAndSettle();

      // Still open, with what was typed intact and the failure beside it.
      expect(find.textContaining('key missing'), findsOneWidget);
      expect(find.widgetWithText(FilledButton, 'Connect'), findsOneWidget);
    });

    testWidgets('a missing name is caught before a round trip', (tester) async {
      final api = _IntegrationsApi();
      await _pumpPage(tester, api);
      await tester.tap(find.text('Connect an account'));
      await tester.pumpAndSettle();
      await tester.enterText(
        _fieldFor(tester, 'Personal access token'),
        _secret,
      );
      await tester.tap(find.byType(Checkbox));
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(FilledButton, 'Connect'));
      await tester.pumpAndSettle();

      expect(api.connectCalls, isEmpty);
      expect(find.textContaining('name you will recognise'), findsOneWidget);
    });
  });

  group('a connected account', () {
    testWidgets('GitHub tools expose a live policy editor', (tester) async {
      final api = _IntegrationsApi()
        ..connections.add(_connectedGitHub())
        ..tools.add(
          const ToolDescriptor(
            serverName: 'integrations',
            toolName: 'github.list_issues',
            policy: ToolPolicy.approvalRequired,
          ),
        );
      await _pumpPage(tester, api);

      expect(find.text('Agent tools'), findsOneWidget);
      expect(find.text('github.list_issues'), findsOneWidget);
      expect(find.text('Asks first'), findsOneWidget);

      await tester.tap(find.byType(DropdownButton<ToolPolicy>));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Disabled').last);
      await tester.pumpAndSettle();

      expect(api.policyUpdates, ['integrations/github.list_issues:disabled']);
      expect(find.text('Disabled'), findsOneWidget);
    });

    testWidgets('shows what it allows and how it is identified', (
      tester,
    ) async {
      final api = _IntegrationsApi()..connections.add(_connected());
      await _pumpPage(tester, api);

      expect(find.text('Personal mail'), findsOneWidget);
      expect(find.text('Stored: connected'), findsOneWidget);
      expect(find.text('me@example.com'), findsOneWidget);
      expect(find.text('••••••••c2f1'), findsOneWidget);
      expect(find.text('Recorded consent'), findsOneWidget);
      expect(find.textContaining('Read every message'), findsOneWidget);
      expect(find.text('2026-05-10'), findsOneWidget);
    });

    testWidgets('revoking says what it does and what it cannot do', (
      tester,
    ) async {
      final api = _IntegrationsApi()..connections.add(_connected());
      await _pumpPage(tester, api);

      await tester.ensureVisible(find.text('Revoke access'));
      await tester.tap(find.text('Revoke access'));
      await tester.pumpAndSettle();

      expect(find.textContaining('destroys the credential'), findsOneWidget);
      // The limit of what revoking here can achieve, stated rather than
      // implied.
      expect(
        find.textContaining('only the provider can do that'),
        findsOneWidget,
      );

      await tester.tap(find.widgetWithText(TextButton, 'Revoke'));
      await tester.pumpAndSettle();

      expect(api.revoked, ['conn_1']);
      expect(find.text('Revoked'), findsOneWidget);
      expect(find.text('Destroyed when you revoked it'), findsOneWidget);
      // Nothing left to revoke.
      expect(find.text('Revoke access'), findsNothing);
    });

    testWidgets('cancelling the revoke dialog changes nothing', (tester) async {
      final api = _IntegrationsApi()..connections.add(_connected());
      await _pumpPage(tester, api);

      await tester.ensureVisible(find.text('Revoke access'));
      await tester.tap(find.text('Revoke access'));
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(TextButton, 'Cancel'));
      await tester.pumpAndSettle();

      expect(api.revoked, isEmpty);
      expect(find.text('Stored: connected'), findsOneWidget);
    });

    testWidgets('a failed revoke says so instead of appearing to work', (
      tester,
    ) async {
      final api = _IntegrationsApi()
        ..connections.add(_connected())
        ..revokeError = StateError('backend down');
      await _pumpPage(tester, api);

      await tester.ensureVisible(find.text('Revoke access'));
      await tester.tap(find.text('Revoke access'));
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(TextButton, 'Revoke'));
      await tester.pumpAndSettle();

      expect(find.textContaining('Could not revoke it'), findsOneWidget);
      // The card still says connected, because it still is.
      expect(find.text('Stored: connected'), findsOneWidget);
    });

    testWidgets('removing deletes the record after confirming', (tester) async {
      final api = _IntegrationsApi()..connections.add(_connected());
      await _pumpPage(tester, api);

      await tester.ensureVisible(find.text('Remove'));
      await tester.tap(find.text('Remove'));
      await tester.pumpAndSettle();
      expect(
        find.textContaining('deletes the saved connection record'),
        findsOneWidget,
      );
      // Scoped to the dialog: the card's own "Remove" is still mounted
      // behind it, so an unscoped finder matches two buttons and which one
      // wins is a matter of timing. It passed locally and failed in CI.
      await tester.tap(
        find.descendant(
          of: find.byType(AlertDialog),
          matching: find.widgetWithText(TextButton, 'Remove'),
        ),
      );
      await tester.pumpAndSettle();

      expect(api.deleted, ['conn_1']);
      expect(find.text('No accounts connected'), findsOneWidget);
    });

    testWidgets('a revoked account keeps its history, not its credential', (
      tester,
    ) async {
      final api = _IntegrationsApi()..connections.add(_revoked());
      await _pumpPage(tester, api);

      expect(find.text('Revoked'), findsOneWidget);
      expect(find.text('Destroyed when you revoked it'), findsOneWidget);
      expect(find.text('Recorded consent'), findsOneWidget);
      expect(find.text('2026-05-11'), findsOneWidget);
    });

    testWidgets('a state this build does not know is not called connected', (
      tester,
    ) async {
      final api = _IntegrationsApi()
        ..connections.add(
          const IntegrationConnection(
            connectionId: 'conn_x',
            provider: IntegrationProviderKind.unknown,
            displayName: 'From the future',
            state: IntegrationConnectionState.unknown,
          ),
        );
      await _pumpPage(tester, api);

      expect(find.text('Unknown state'), findsOneWidget);
      expect(find.text('Stored: connected'), findsNothing);
      // "Destroyed when you revoked it" would be a definite claim about a
      // state we have just admitted we cannot read.
      expect(find.text('Unknown'), findsOneWidget);
      expect(find.text('Destroyed when you revoked it'), findsNothing);
      expect(
        find.text('Revoke access'),
        findsNothing,
        reason: 'offering to revoke what we cannot describe would be a guess',
      );
    });
  });

  group('when the backend cannot store a credential', () {
    testWidgets('the page says so before offering the form', (tester) async {
      final api = _IntegrationsApi()..storageConfigured = false;
      await _pumpPage(tester, api);

      expect(find.text('Nothing can be connected yet'), findsOneWidget);
      expect(
        find.textContaining('TURING_INTEGRATION_KEY'),
        findsOneWidget,
        reason: 'the reason names what to fix',
      );
      // Disabled, not failing on submit: nobody should paste a live app
      // password into a form that cannot store it.
      expect(_connectAccountButton(tester).onPressed, isNull);
    });

    testWidgets('the catalogue is still shown, refusals included', (
      tester,
    ) async {
      final api = _IntegrationsApi()..storageConfigured = false;
      await _pumpPage(tester, api);

      // What could be connected in principle does not depend on whether this
      // machine is set up yet.
      expect(find.text('Not supported'), findsOneWidget);
      expect(find.text('Google (Gmail, Calendar, Drive)'), findsOneWidget);
    });
  });

  group('a credential whose key is gone', () {
    testWidgets('says it cannot be used instead of showing a hint', (
      tester,
    ) async {
      final api = _IntegrationsApi()
        ..connections.add(
          IntegrationConnection(
            connectionId: 'conn_9',
            provider: IntegrationProviderKind.imap,
            displayName: 'Personal mail',
            state: IntegrationConnectionState.connected,
            credentialHint: '••••••••c2f1',
            credentialUnreadable: true,
            grantedScopes: const ['Read every message.'],
            connectedAt: DateTime.utc(2026, 5, 10, 12),
          ),
        );
      await _pumpPage(tester, api);

      expect(
        find.text('Sealed with a key this machine no longer has'),
        findsOneWidget,
      );
      expect(
        find.text('••••••••c2f1'),
        findsNothing,
        reason: 'a hint beside a dead credential reads as a working one',
      );
      expect(
        find.textContaining('connect the account again'),
        findsNothing,
        reason: 'reconnecting cannot make unimplemented tools work',
      );
      // Still revocable: the record and the row are still there.
      expect(find.text('Revoke access'), findsOneWidget);
    });
  });

  group('the page fits a phone', () {
    for (final size in const [_phone, Size(320, 640), Size(300, 400)]) {
      testWidgets('no overflow at ${size.width}x${size.height}', (
        tester,
      ) async {
        final api = _IntegrationsApi()..connections.add(_connected());
        await _pumpPage(tester, api, size: size);

        expect(tester.takeException(), isNull);
      });
    }

    testWidgets('the GitHub policy editor wraps without overflow', (
      tester,
    ) async {
      final api = _IntegrationsApi()
        ..connections.add(_connectedGitHub())
        ..tools.add(
          const ToolDescriptor(
            serverName: 'integrations',
            toolName: 'github.create_comment',
            policy: ToolPolicy.approvalRequired,
          ),
        );
      await _pumpPage(tester, api, size: const Size(320, 640));

      expect(tester.takeException(), isNull);
      expect(find.text('github.create_comment'), findsOneWidget);
    });

    testWidgets('the connect dialog opens on a phone without overflowing', (
      tester,
    ) async {
      await _pumpPage(tester, _IntegrationsApi(), size: _phone);

      await tester.tap(find.text('Connect an account'));
      await tester.pumpAndSettle();

      expect(tester.takeException(), isNull);
      expect(find.text('What this will allow'), findsOneWidget);
      expect(_connectButton(tester).onPressed, isNull);
    });
  });

  group('Wave 3: CalDAV, Notion, OAuth clients, and reversible local imports', () {
    testWidgets('CalDAV and Notion cards render only their own provider tools', (
      tester,
    ) async {
      final api = _IntegrationsApi()
        ..additionalProviders.addAll(const [
          IntegrationProviderInfo(
            kind: IntegrationProviderKind.caldav,
            displayName: 'Calendar (CalDAV)',
            category: 'Calendar',
            supported: true,
            requiresEndpoint: true,
            endpointLabel: 'CalDAV URL',
            secretLabel: 'App password',
            accountLabel: 'Username',
            grants: ['CalDAV tools.'],
          ),
          IntegrationProviderInfo(
            kind: IntegrationProviderKind.notion,
            displayName: 'Notion',
            category: 'Notes',
            supported: true,
            secretLabel: 'Integration token',
            accountLabel: 'Workspace',
            grants: ['Notion tools.'],
          ),
        ])
        ..connections.addAll(const [
          IntegrationConnection(
            connectionId: 'conn_cal',
            provider: IntegrationProviderKind.caldav,
            displayName: 'Fastmail Calendar',
            state: IntegrationConnectionState.connected,
            endpoint: 'https://caldav.example.com/dav',
            grantedScopes: ['CalDAV tools.'],
            lifecycle: ConnectorLifecycleInfo(
              connectionId: 'conn_cal',
              provider: IntegrationProviderKind.caldav,
              trustClass: 'untrusted',
              syncCursor: '',
              syncGeneration: 2,
              syncState: ConnectorSyncStateKind.idle,
            ),
          ),
          IntegrationConnection(
            connectionId: 'conn_notion',
            provider: IntegrationProviderKind.notion,
            displayName: 'Team Notion',
            state: IntegrationConnectionState.connected,
            grantedScopes: ['Notion tools.'],
          ),
        ])
        ..tools.addAll(const [
          ToolDescriptor(
            serverName: 'integrations',
            toolName: 'caldav.list_events',
            policy: ToolPolicy.approvalRequired,
          ),
          ToolDescriptor(
            serverName: 'integrations',
            toolName: 'notion.get_page',
            policy: ToolPolicy.approvalRequired,
          ),
          ToolDescriptor(
            serverName: 'integrations',
            toolName: 'github.list_issues',
            policy: ToolPolicy.approvalRequired,
          ),
        ]);
      await _pumpPage(tester, api);

      expect(find.text('caldav.list_events'), findsOneWidget);
      expect(find.text('notion.get_page'), findsOneWidget);
      expect(find.text('github.list_issues'), findsNothing);
      expect(find.textContaining('untrusted • sync idle (gen 2)'), findsOneWidget);
    });

    testWidgets('user-owned OAuth client registration hides secret and revokes', (
      tester,
    ) async {
      final api = _IntegrationsApi()..enableWave3Sections = true;
      await _pumpPage(tester, api);

      expect(find.text('User-owned OAuth clients'), findsOneWidget);
      await tester.ensureVisible(
        find.byKey(const Key('registerOAuthClientButton')),
      );
      await tester.tap(find.byKey(const Key('registerOAuthClientButton')));
      await tester.pumpAndSettle();

      await tester.enterText(
        _fieldFor(tester, 'Registration name'),
        'My Google App',
      );
      await tester.enterText(
        _fieldFor(tester, 'OAuth client ID'),
        'my-client-id.apps.googleusercontent.com',
      );
      await tester.enterText(
        _fieldFor(tester, 'OAuth client secret (optional for PKCE public)'),
        'GOCSPX-ultra-secret-value',
      );
      await tester.tap(find.widgetWithText(FilledButton, 'Register client'));
      await tester.pumpAndSettle();

      expect(find.text('My Google App'), findsOneWidget);
      expect(
        find.textContaining('my-client-id.apps.googleusercontent.com'),
        findsOneWidget,
      );
      expect(find.textContaining('GOCSPX-ultra-secret-value'), findsNothing);

      await tester.ensureVisible(find.widgetWithText(TextButton, 'Revoke'));
      await tester.tap(find.widgetWithText(TextButton, 'Revoke'));
      await tester.pumpAndSettle();
      await tester.tap(
        find.descendant(
          of: find.byType(AlertDialog),
          matching: find.widgetWithText(TextButton, 'Revoke'),
        ),
      );
      await tester.pumpAndSettle();
      expect(api.revokedOAuthClients, ['oauthcli_1']);
    });

    testWidgets('local Markdown/JSON import supports preview, commit, promote, and rollback', (
      tester,
    ) async {
      final api = _IntegrationsApi()..enableWave3Sections = true;
      await _pumpPage(tester, api);

      expect(find.text('Local Markdown & JSON imports'), findsOneWidget);
      await tester.ensureVisible(
        find.byKey(const Key('openLocalImportButton')),
      );
      await tester.tap(find.byKey(const Key('openLocalImportButton')));
      await tester.pumpAndSettle();

      await tester.enterText(
        _fieldFor(tester, 'Source identity'),
        'notes/prefs.md',
      );
      await tester.enterText(
        _fieldFor(tester, 'Markdown content'),
        '# Editor\nI prefer vim.',
      );
      await tester.tap(find.widgetWithText(TextButton, 'Preview'));
      await tester.pumpAndSettle();

      expect(find.textContaining('Preview (1 new, 0 duplicate)'), findsOneWidget);
      expect(find.textContaining('SHA-256: deadbeef'), findsOneWidget);

      await tester.tap(find.widgetWithText(FilledButton, 'Commit to inbox'));
      await tester.pumpAndSettle();

      expect(find.text('notes/prefs.md'), findsOneWidget);
      expect(find.text('Promote to beliefs'), findsOneWidget);

      await tester.ensureVisible(find.text('Promote to beliefs'));
      await tester.tap(find.text('Promote to beliefs'));
      await tester.pumpAndSettle();
      expect(api.promotedImportItems, ['imp_1:item_1']);

      await tester.ensureVisible(find.text('Roll back import'));
      await tester.tap(find.text('Roll back import'));
      await tester.pumpAndSettle();
      await tester.tap(
        find.descendant(
          of: find.byType(AlertDialog),
          matching: find.widgetWithText(TextButton, 'Roll back'),
        ),
      );
      await tester.pumpAndSettle();
      expect(api.rolledBackImports, ['imp_1']);
      expect(find.text('Rolled back'), findsOneWidget);
    });

    testWidgets('OAuth PKCE authorize dialog validates CalDAV endpoint and parses code + state from redirect URL', (
      tester,
    ) async {
      final api = _IntegrationsApi()
        ..enableWave3Sections = true
        ..oauthClients.add(
          const OAuthClientInfo(
            registrationId: 'oauthcli_cal',
            provider: IntegrationProviderKind.caldav,
            displayName: 'CalDAV OAuth Client',
            clientId: 'cal-client-id',
            redirectUri: 'http://127.0.0.1:41234/cb',
            status: OAuthClientStatusKind.active,
            scopes: ['calendar'],
            providerRevokeLimit: 'Revoke at calendar provider too.',
          ),
        );
      await _pumpPage(tester, api);

      await tester.ensureVisible(find.text('Authorize with PKCE'));
      await tester.tap(find.text('Authorize with PKCE'));
      await tester.pumpAndSettle();

      expect(find.text('CalDAV HTTPS server URL or host'), findsOneWidget);
      await tester.enterText(
        _fieldFor(tester, 'Connection name'),
        'OAuth CalDAV',
      );
      await tester.enterText(
        _fieldFor(tester, 'CalDAV HTTPS server URL or host'),
        'https://caldav.example.com/dav',
      );
      await tester.tap(find.byType(Checkbox));
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(FilledButton, 'Generate PKCE URL'));
      await tester.pumpAndSettle();

      expect(api.lastBeginOAuthEndpoint, 'https://caldav.example.com/dav');
      // Missing state parameter in callback URL must be rejected before RPC.
      await tester.enterText(
        _fieldFor(tester, 'Full redirect callback URL (with code & state)'),
        'http://127.0.0.1:41234/cb?code=only_code',
      );
      await tester.tap(
        find.widgetWithText(FilledButton, 'Complete authorization'),
      );
      await tester.pumpAndSettle();
      expect(
        find.textContaining('must include both code and state query parameters'),
        findsOneWidget,
      );
      expect(api.lastCompleteOAuthState, isNull);

      // Pasting full redirect URL sends the redirect's exact code & state!
      await tester.enterText(
        _fieldFor(tester, 'Full redirect callback URL (with code & state)'),
        'http://127.0.0.1:41234/cb?code=auth_code_99&state=returned_state_xyz',
      );
      await tester.tap(
        find.widgetWithText(FilledButton, 'Complete authorization'),
      );
      await tester.pumpAndSettle();
      expect(api.lastCompleteOAuthCode, 'auth_code_99');
      expect(api.lastCompleteOAuthState, 'returned_state_xyz');
    });
  });

  group('Wave 4: Google Calendar/Drive, Microsoft 365, and Slack account', () {
    testWidgets(
      'Google Workspace, Microsoft 365, and Slack cards display only their own tools and frozen OAuth scopes',
      (tester) async {
        final api = _IntegrationsApi()
          ..additionalProviders.addAll(const [
            IntegrationProviderInfo(
              kind: IntegrationProviderKind.googleWorkspace,
              displayName: 'Google Workspace',
              category: 'Workspace',
              supported: true,
              secretLabel: 'OAuth JSON',
              accountLabel: 'Google email',
              grants: ['Gmail, Calendar, and Drive tools.'],
            ),
            IntegrationProviderInfo(
              kind: IntegrationProviderKind.microsoft365,
              displayName: 'Microsoft 365',
              category: 'Workspace',
              supported: true,
              secretLabel: 'Entra OAuth JSON',
              accountLabel: 'UPN',
              grants: ['Outlook, Calendar, and OneDrive tools.'],
            ),
            IntegrationProviderInfo(
              kind: IntegrationProviderKind.slack,
              displayName: 'Slack',
              category: 'Chat',
              supported: true,
              secretLabel: 'Slack workspace OAuth token',
              accountLabel: 'Workspace',
              grants: ['Slack account tools (separate from Channel Gateway).'],
            ),
          ])
          ..connections.addAll(const [
            IntegrationConnection(
              connectionId: 'conn_gw',
              provider: IntegrationProviderKind.googleWorkspace,
              displayName: 'Work Google',
              accountLabel: 'owner@example.com',
              state: IntegrationConnectionState.connected,
              grantedScopes: ['Gmail, Calendar, and Drive tools.'],
              lifecycle: ConnectorLifecycleInfo(
                connectionId: 'conn_gw',
                provider: IntegrationProviderKind.googleWorkspace,
                trustClass: 'untrusted',
                syncCursor: '',
                syncGeneration: 1,
                syncState: ConnectorSyncStateKind.idle,
                scopeSnapshot: [
                  'https://www.googleapis.com/auth/calendar.readonly',
                  'https://www.googleapis.com/auth/drive.readonly',
                ],
              ),
            ),
            IntegrationConnection(
              connectionId: 'conn_m365',
              provider: IntegrationProviderKind.microsoft365,
              displayName: 'Contoso 365',
              accountLabel: 'owner@contoso.com',
              state: IntegrationConnectionState.connected,
              grantedScopes: ['Entra tenant: contoso.onmicrosoft.com'],
              lifecycle: ConnectorLifecycleInfo(
                connectionId: 'conn_m365',
                provider: IntegrationProviderKind.microsoft365,
                trustClass: 'untrusted',
                syncCursor: '',
                syncGeneration: 1,
                syncState: ConnectorSyncStateKind.idle,
                scopeSnapshot: ['Mail.Read', 'Calendars.Read'],
              ),
            ),
            IntegrationConnection(
              connectionId: 'conn_slack',
              provider: IntegrationProviderKind.slack,
              displayName: 'Acme Slack',
              accountLabel: 'acme.slack.com',
              state: IntegrationConnectionState.connected,
              grantedScopes: ['Slack account tools.'],
              lifecycle: ConnectorLifecycleInfo(
                connectionId: 'conn_slack',
                provider: IntegrationProviderKind.slack,
                trustClass: 'untrusted',
                syncCursor: '',
                syncGeneration: 1,
                syncState: ConnectorSyncStateKind.idle,
                scopeSnapshot: ['channels:read', 'search:read'],
              ),
            ),
          ])
          ..tools.addAll(const [
            ToolDescriptor(
              serverName: 'integrations',
              toolName: 'gcal.list_events',
              policy: ToolPolicy.approvalRequired,
            ),
            ToolDescriptor(
              serverName: 'integrations',
              toolName: 'gdrive.read_file_text',
              policy: ToolPolicy.approvalRequired,
            ),
            ToolDescriptor(
              serverName: 'integrations',
              toolName: 'm365.create_draft',
              policy: ToolPolicy.approvalRequired,
            ),
            ToolDescriptor(
              serverName: 'integrations',
              toolName: 'slack.post_message',
              policy: ToolPolicy.approvalRequired,
            ),
          ]);
        await _pumpPage(tester, api);

        expect(find.text('gcal.list_events'), findsOneWidget);
        expect(find.text('gdrive.read_file_text'), findsOneWidget);
        expect(find.text('m365.create_draft'), findsOneWidget);
        expect(find.text('slack.post_message'), findsOneWidget);
        expect(find.textContaining('Mail.Read, Calendars.Read'), findsOneWidget);
        expect(
          find.textContaining('channels:read, search:read'),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'OAuth registration supports Entra tenant URL derivation, Google presets, and Slack account isolation notice',
      (tester) async {
        final api = _IntegrationsApi()..enableWave3Sections = true;
        await _pumpPage(tester, api);

        await tester.ensureVisible(
          find.byKey(const Key('registerOAuthClientButton')),
        );
        await tester.tap(find.byKey(const Key('registerOAuthClientButton')));
        await tester.pumpAndSettle();

        // Slack chip shows strict isolation warning from Channel Gateway.
        await tester.tap(find.widgetWithText(ChoiceChip, 'Slack (account)'));
        await tester.pumpAndSettle();
        expect(
          find.textContaining('never reuse xapp- Socket Mode credentials'),
          findsOneWidget,
        );

        // Microsoft 365 chip derives tenant-bound Entra auth/token URLs.
        await tester.tap(find.widgetWithText(ChoiceChip, 'Microsoft 365'));
        await tester.pumpAndSettle();
        await tester.enterText(
          _fieldFor(tester, 'Registration name'),
          'Contoso Entra',
        );
        await tester.enterText(
          _fieldFor(tester, 'OAuth client ID'),
          'entra-cid-123',
        );
        await tester.enterText(
          _fieldFor(tester, 'Entra tenant ID or domain'),
          'contoso.onmicrosoft.com',
        );
        await tester.tap(find.widgetWithText(FilterChip, 'OneDrive read'));
        await tester.pumpAndSettle();
        await tester.tap(find.widgetWithText(FilledButton, 'Register client'));
        await tester.pumpAndSettle();

        expect(api.oauthClients, hasLength(1));
        final reg = api.oauthClients.single;
        expect(reg.provider, IntegrationProviderKind.microsoft365);
        expect(
          reg.authUrl,
          'https://login.microsoftonline.com/contoso.onmicrosoft.com/oauth2/v2.0/authorize',
        );
        expect(
          reg.tokenUrl,
          'https://login.microsoftonline.com/contoso.onmicrosoft.com/oauth2/v2.0/token',
        );
        expect(reg.scopes, contains('Files.Read'));
      },
    );
  });
}

Future<void> _pumpPage(
  WidgetTester tester,
  _IntegrationsApi api, {
  Size size = _desktop,
}) async {
  tester.view.physicalSize = size;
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

/// Fills the connect form. Fields are addressed by their label so the test
/// breaks if a field is renamed out from under the user.
Future<void> _fillForm(WidgetTester tester) async {
  await tester.enterText(_fieldFor(tester, 'Name'), 'Personal GitHub');
  await tester.enterText(_fieldFor(tester, 'GitHub account'), 'octocat');
  await tester.enterText(_fieldFor(tester, 'Personal access token'), _secret);
  await tester.pumpAndSettle();
}

Future<void> _fillHypotheticalForm(WidgetTester tester) async {
  await tester.enterText(_fieldFor(tester, 'Name'), 'Synthetic account');
  await tester.enterText(_fieldFor(tester, 'Test account'), 'synthetic');
  await tester.enterText(_fieldFor(tester, 'Test server'), 'example.com');
  await tester.enterText(_fieldFor(tester, 'Test credential'), _secret);
  await tester.pumpAndSettle();
}

// Exercises the existing generic catalog-driven form without claiming that
// IMAP, CalDAV, or Notion is connectable in the shipping catalog.
const _hypotheticalProvider = IntegrationProviderInfo(
  kind: IntegrationProviderKind.unknown,
  displayName: 'Synthetic future provider',
  category: 'Test',
  supported: true,
  secretLabel: 'Test credential',
  accountLabel: 'Test account',
  requiresEndpoint: true,
  endpointLabel: 'Test server',
  grants: ['Test grant.'],
);

Finder _fieldFor(WidgetTester tester, String label) =>
    find.ancestor(of: find.text(label), matching: find.byType(TextField)).first;

FilledButton _connectButton(WidgetTester tester) =>
    tester.widget<FilledButton>(find.widgetWithText(FilledButton, 'Connect'));

/// The page's button is a `FilledButton.icon`, which is a private subclass —
/// `find.byType` matches the exact runtime type and would miss it.
FilledButton _connectAccountButton(WidgetTester tester) =>
    tester.widget<FilledButton>(
      find.ancestor(
        of: find.text('Connect an account'),
        matching: find.byWidgetPredicate((widget) => widget is FilledButton),
      ),
    );

IntegrationConnection _connected() => IntegrationConnection(
  connectionId: 'conn_1',
  provider: IntegrationProviderKind.imap,
  displayName: 'Personal mail',
  state: IntegrationConnectionState.connected,
  accountLabel: 'me@example.com',
  endpoint: 'imap.example.com',
  credentialHint: '••••••••c2f1',
  grantedScopes: const ['Read every message in every mailbox.'],
  connectedAt: DateTime.utc(2026, 5, 10, 12),
);

IntegrationConnection _revoked() => IntegrationConnection(
  connectionId: 'conn_2',
  provider: IntegrationProviderKind.notion,
  displayName: 'Work notes',
  state: IntegrationConnectionState.revoked,
  accountLabel: 'Acme',
  grantedScopes: const ['Read every page shared with the integration.'],
  connectedAt: DateTime.utc(2026, 5, 10, 12),
  revokedAt: DateTime.utc(2026, 5, 11, 12),
);

IntegrationConnection _connectedGitHub() => IntegrationConnection(
  connectionId: 'conn_github',
  provider: IntegrationProviderKind.github,
  displayName: 'Personal GitHub',
  state: IntegrationConnectionState.connected,
  accountLabel: 'octocat',
  credentialHint: '••••••••c2f1',
  grantedScopes: const ['Read repository data.', 'Create issue comments.'],
  connectedAt: DateTime.utc(2026, 5, 10, 12),
);

class _ConnectCall {
  const _ConnectCall({
    required this.provider,
    required this.displayName,
    required this.accountLabel,
    required this.endpoint,
    required this.credential,
    required this.consentAcknowledged,
  });

  final IntegrationProviderKind provider;
  final String displayName;
  final String accountLabel;
  final String endpoint;
  final String credential;
  final bool consentAcknowledged;
}

/// A working in-memory backend, so the UI is tested against something that
/// behaves like the real one rather than a stub that always says yes.
class _IntegrationsApi extends TuringApi
    with
        NoMcpRegistryApi,
        NoMemoryApi,
        NoSkillsApi,
        NoExternalAgentsApi,
        NoAutomationsApi,
        NoRemoteEgressApi,
        NoSessionLifecycleApi,
        NoTelemetryApi,
        NoWebhookApi
    implements PseudoServerPolicyApi {
  final List<IntegrationConnection> connections = [];
  final List<ToolDescriptor> tools = [];
  final List<_ConnectCall> connectCalls = [];
  final List<String> revoked = [];
  final List<String> deleted = [];
  final List<String> policyUpdates = [];
  final List<IntegrationProviderInfo> additionalProviders = [];
  final List<OAuthClientInfo> oauthClients = [];
  final List<String> revokedOAuthClients = [];
  final List<LocalImportBatch> localImports = [];
  final List<String> promotedImportItems = [];
  final List<String> rolledBackImports = [];
  String? lastBeginOAuthEndpoint;
  String? lastCompleteOAuthCode;
  String? lastCompleteOAuthState;
  bool enableWave3Sections = false;
  Object? listError;
  Object? catalogueError;
  Object? toolsError;
  Object? deleteError;
  Object? connectError;
  Object? revokeError;
  int nextId = 10;

  /// Mirrors the backend: with no TURING_INTEGRATION_KEY there is nothing to
  /// seal a credential with, and the catalogue says so.
  bool storageConfigured = true;

  @override
  Future<IntegrationCatalogue> listIntegrationProviders() async {
    final error = catalogueError ?? listError;
    if (error != null) throw error;
    return IntegrationCatalogue(
      storageConfigured: storageConfigured,
      storageUnconfiguredReason: storageConfigured
          ? ''
          : 'integrations are not configured: set TURING_INTEGRATION_KEY in '
                'turing-backend/.env',
      providers: [
        ...additionalProviders,
        const IntegrationProviderInfo(
          kind: IntegrationProviderKind.imap,
          displayName: 'Mail (IMAP)',
          category: 'Mail',
          supported: false,
          unsupportedReason:
              'IMAP tools are not implemented. New connections are unavailable.',
        ),
        const IntegrationProviderInfo(
          kind: IntegrationProviderKind.caldav,
          displayName: 'Calendar (CalDAV)',
          category: 'Calendar',
          supported: false,
          unsupportedReason:
              'CalDAV tools are not implemented. New connections are unavailable.',
        ),
        const IntegrationProviderInfo(
          kind: IntegrationProviderKind.notion,
          displayName: 'Notion',
          category: 'Notes',
          supported: false,
          unsupportedReason:
              'Notion tools are not implemented. New connections are unavailable.',
        ),
        IntegrationProviderInfo(
          kind: IntegrationProviderKind.github,
          displayName: 'GitHub',
          category: 'Code',
          supported: true,
          secretLabel: 'Personal access token',
          accountLabel: 'GitHub account',
          grants: ['Read repository data.', 'Create issue comments.'],
        ),
        IntegrationProviderInfo(
          kind: IntegrationProviderKind.googleWorkspace,
          displayName: 'Google (Gmail, Calendar, Drive)',
          category: 'Mail',
          supported: false,
          unsupportedReason:
              'Google account connections and tools are not implemented in TuringAgent.',
        ),
      ],
    );
  }

  @override
  Future<List<IntegrationConnection>> listConnections() async {
    final error = listError;
    if (error != null) throw error;
    return List.unmodifiable(connections);
  }

  @override
  Future<IntegrationConnection> connectAccount({
    required IntegrationProviderKind provider,
    required String displayName,
    required String credential,
    required bool consentAcknowledged,
    String accountLabel = '',
    String endpoint = '',
  }) async {
    final error = connectError;
    if (error != null) throw error;
    // The real backend refuses this outright; the fake refuses it too so a
    // client that stopped sending consent could not pass these tests.
    if (!consentAcknowledged) {
      throw StateError(
        'connecting an account requires agreeing to what it '
        'grants',
      );
    }
    connectCalls.add(
      _ConnectCall(
        provider: provider,
        displayName: displayName,
        accountLabel: accountLabel,
        endpoint: endpoint,
        credential: credential,
        consentAcknowledged: consentAcknowledged,
      ),
    );
    final connection = IntegrationConnection(
      connectionId: 'conn_${nextId++}',
      provider: provider,
      displayName: displayName,
      state: IntegrationConnectionState.connected,
      accountLabel: accountLabel,
      endpoint: endpoint,
      // Redacted by the backend, exactly as the real one does.
      credentialHint: '••••••••wxyz',
      grantedScopes: const ['Read repository data.'],
      connectedAt: DateTime.utc(2026, 5, 12, 9),
    );
    connections.add(connection);
    return connection;
  }

  @override
  Future<IntegrationConnection> revokeConnection({
    required String connectionId,
  }) async {
    final error = revokeError;
    if (error != null) throw error;
    revoked.add(connectionId);
    final index = connections.indexWhere(
      (connection) => connection.connectionId == connectionId,
    );
    final existing = connections[index];
    final replacement = IntegrationConnection(
      connectionId: existing.connectionId,
      provider: existing.provider,
      displayName: existing.displayName,
      state: IntegrationConnectionState.revoked,
      accountLabel: existing.accountLabel,
      endpoint: existing.endpoint,
      grantedScopes: existing.grantedScopes,
      connectedAt: existing.connectedAt,
      revokedAt: DateTime.utc(2026, 5, 13, 9),
    );
    connections[index] = replacement;
    return replacement;
  }

  @override
  Future<void> deleteConnection({required String connectionId}) async {
    if (deleteError != null) throw deleteError!;
    deleted.add(connectionId);
    connections.removeWhere(
      (connection) => connection.connectionId == connectionId,
    );
  }

  @override
  Future<List<OAuthClientInfo>> listOAuthClients() async {
    if (!enableWave3Sections) return super.listOAuthClients();
    return List.unmodifiable(oauthClients);
  }

  @override
  Future<OAuthClientInfo> registerOAuthClient({
    required IntegrationProviderKind provider,
    required String displayName,
    required String clientId,
    required String redirectUri,
    required List<String> scopes,
    String clientSecret = '',
    String authUrl = '',
    String tokenUrl = '',
    String revokeUrl = '',
  }) async {
    final created = OAuthClientInfo(
      registrationId: 'oauthcli_${oauthClients.length + 1}',
      provider: provider,
      displayName: displayName,
      clientId: clientId,
      redirectUri: redirectUri,
      status: OAuthClientStatusKind.active,
      hasClientSecret: clientSecret.isNotEmpty,
      clientSecretHint: clientSecret.isNotEmpty ? '••••••••alue' : '',
      authUrl: authUrl,
      tokenUrl: tokenUrl,
      revokeUrl: revokeUrl,
      scopes: scopes,
      providerRevokeLimit: 'Also revoke access at the external provider.',
    );
    oauthClients.add(created);
    return created;
  }

  @override
  Future<OAuthClientInfo> revokeOAuthClient({
    required String registrationId,
  }) async {
    revokedOAuthClients.add(registrationId);
    final idx = oauthClients.indexWhere(
      (c) => c.registrationId == registrationId,
    );
    final old = oauthClients[idx];
    final updated = OAuthClientInfo(
      registrationId: old.registrationId,
      provider: old.provider,
      displayName: old.displayName,
      clientId: old.clientId,
      redirectUri: old.redirectUri,
      status: OAuthClientStatusKind.revoked,
      scopes: old.scopes,
      providerRevokeLimit: old.providerRevokeLimit,
    );
    oauthClients[idx] = updated;
    return updated;
  }

  @override
  Future<OAuthAuthorizationStart> beginOAuthAuthorization({
    required String registrationId,
    required bool consentAcknowledged,
    String connectionId = '',
    String displayName = '',
    String accountLabel = '',
    String endpoint = '',
    List<String> requestedScopes = const [],
  }) async {
    lastBeginOAuthEndpoint = endpoint;
    return OAuthAuthorizationStart(
      authSessionId: 'oauthsess_1',
      authorizationUrl:
          'https://auth.example.com/authorize?code_challenge_method=S256&state=server_state_1',
      state: 'server_state_1',
      nonce: 'server_nonce_1',
      frozenScopes: requestedScopes,
    );
  }

  @override
  Future<OAuthAuthorizationResult> completeOAuthAuthorization({
    required String authSessionId,
    required String code,
    required String state,
    required String nonce,
  }) async {
    lastCompleteOAuthCode = code;
    lastCompleteOAuthState = state;
    final conn = IntegrationConnection(
      connectionId: 'conn_oauth_1',
      provider: IntegrationProviderKind.caldav,
      displayName: 'OAuth CalDAV',
      state: IntegrationConnectionState.connected,
      endpoint: lastBeginOAuthEndpoint ?? '',
      oauthRegistrationId: 'oauthcli_cal',
    );
    connections.add(conn);
    return OAuthAuthorizationResult(connection: conn);
  }

  @override
  Future<List<LocalImportBatch>> listLocalImports() async {
    if (!enableWave3Sections) return super.listLocalImports();
    return List.unmodifiable(localImports);
  }

  @override
  Future<LocalImportPreview> previewLocalImport({
    required String sourceIdentity,
    required LocalImportFormatKind format,
    required String content,
  }) async {
    return LocalImportPreview(
      sourceIdentity: sourceIdentity,
      format: format,
      payloadSha256: 'deadbeef0123456789abcdef',
      newItemCount: 1,
      items: const [
        LocalImportPreviewItemInfo(
          itemKey: 'md:1',
          title: 'Editor',
          bodyPreview: 'I prefer vim.',
          contentHash: 'hash_item_1',
        ),
      ],
    );
  }

  @override
  Future<LocalImportBatch> commitLocalImport({
    required String sourceIdentity,
    required LocalImportFormatKind format,
    required String content,
    required String expectedPayloadSha256,
  }) async {
    final batch = LocalImportBatch(
      importId: 'imp_${localImports.length + 1}',
      sourceIdentity: sourceIdentity,
      format: format,
      payloadSha256: expectedPayloadSha256,
      status: LocalImportStatusKind.committed,
      itemCount: 1,
      pendingCount: 1,
      items: const [
        LocalImportItemInfo(
          itemId: 'item_1',
          itemKey: 'md:1',
          title: 'Editor',
          contentHash: 'hash_item_1',
          status: LocalImportItemStatusKind.pending,
        ),
      ],
    );
    localImports.add(batch);
    return batch;
  }

  @override
  Future<LocalImportItemInfo> promoteLocalImportItem({
    required String importId,
    required String itemId,
    required String expectedContentHash,
  }) async {
    promotedImportItems.add('$importId:$itemId');
    final idx = localImports.indexWhere((b) => b.importId == importId);
    final b = localImports[idx];
    const promoted = LocalImportItemInfo(
      itemId: 'item_1',
      itemKey: 'md:1',
      title: 'Editor',
      contentHash: 'hash_item_1',
      status: LocalImportItemStatusKind.promoted,
      promotedNoteId: 'note_1',
    );
    localImports[idx] = LocalImportBatch(
      importId: b.importId,
      sourceIdentity: b.sourceIdentity,
      format: b.format,
      payloadSha256: b.payloadSha256,
      status: LocalImportStatusKind.committed,
      itemCount: 1,
      pendingCount: 0,
      promotedCount: 1,
      items: const [promoted],
    );
    return promoted;
  }

  @override
  Future<LocalImportRollbackResult> rollbackLocalImport({
    required String importId,
  }) async {
    rolledBackImports.add(importId);
    final idx = localImports.indexWhere((b) => b.importId == importId);
    final b = localImports[idx];
    final rolled = LocalImportBatch(
      importId: b.importId,
      sourceIdentity: b.sourceIdentity,
      format: b.format,
      payloadSha256: b.payloadSha256,
      status: LocalImportStatusKind.rolledBack,
      itemCount: 1,
    );
    localImports[idx] = rolled;
    return LocalImportRollbackResult(
      record: rolled,
      inboxFilesRemoved: 0,
      beliefsRemoved: 1,
    );
  }

  @override
  Future<List<ToolDescriptor>> listPseudoServerTools({
    required String serverName,
  }) async {
    expect(serverName, 'integrations');
    if (toolsError != null) throw toolsError!;
    return List.unmodifiable(tools);
  }

  @override
  Future<ToolDescriptor> updateToolPolicyByName({
    required String serverName,
    required String toolName,
    required ToolPolicy policy,
  }) async {
    final index = tools.indexWhere((tool) => tool.toolName == toolName);
    final updated = ToolDescriptor(
      serverName: serverName,
      toolName: toolName,
      policy: policy,
      enabled: policy != ToolPolicy.disabled,
    );
    tools[index] = updated;
    policyUpdates.add('$serverName/$toolName:${policy.name}');
    return updated;
  }

  // Nothing below is exercised by these tests.
  @override
  Future<List<ToolDescriptor>> listTools() async => const [];

  @override
  Future<List<AgentDescriptor>> listAgents() async => const [];

  @override
  Future<Map<String, dynamic>> createSession({String? title}) async => const {};

  @override
  Future<List<Session>> listSessions({int limit = 50, String? after}) async =>
      const [];

  @override
  Future<Session> getSession({required String sessionId}) async =>
      throw UnimplementedError();

  @override
  Future<SessionDeletionReceipt> deleteSession({
    required String sessionId,
  }) async => const SessionDeletionReceipt.completed();

  @override
  Future<List<SessionDeletionReceipt>> listSessionDeletionReceipts() async =>
      const [];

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
  }) async => const {};

  @override
  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  }) async => const {};
}
