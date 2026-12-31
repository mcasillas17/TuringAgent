import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/l10n/audit_localizations.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/audit.dart';

void main() {
  late AppLocalizations l10n;

  Future<void> loadCopy(WidgetTester tester) async {
    await tester.pumpWidget(
      MaterialApp(
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: Builder(
          builder: (context) {
            l10n = AppLocalizations.of(context);
            return const SizedBox.shrink();
          },
        ),
      ),
    );
  }

  testWidgets('every audit payload state and sort order has non-empty localized copy', (
    tester,
  ) async {
    await loadCopy(tester);

    for (final state in AuditPayloadState.values) {
      expect(
        localizedAuditPayloadStateLabel(
          l10n,
          state,
          hasDisclosedFields: false,
        ),
        isNotEmpty,
        reason: '$state (no fields) label must not be empty',
      );
      expect(
        localizedAuditPayloadStateLabel(l10n, state, hasDisclosedFields: true),
        isNotEmpty,
        reason: '$state (with fields) label must not be empty',
      );
      expect(
        localizedAuditPayloadStateDetail(l10n, state),
        isNotEmpty,
        reason: '$state detail must not be empty',
      );
    }

    for (final order in AuditOrder.values) {
      expect(localizedAuditOrderLabel(l10n, order), isNotEmpty);
    }
  });

  testWidgets('scrubbed, absent, unspecified, and metadata-only states have distinct labels and explanations', (
    tester,
  ) async {
    await loadCopy(tester);

    final labels = {
      for (final state in AuditPayloadState.values)
        state: localizedAuditPayloadStateLabel(
          l10n,
          state,
          hasDisclosedFields: false,
        ),
    };
    expect(labels.values.toSet(), hasLength(AuditPayloadState.values.length));
    expect(
      localizedAuditPayloadStateLabel(
        l10n,
        AuditPayloadState.present,
        hasDisclosedFields: true,
      ),
      isNot(labels[AuditPayloadState.present]),
    );

    final details = {
      for (final state in AuditPayloadState.values)
        state: localizedAuditPayloadStateDetail(l10n, state),
    };
    expect(details.values.toSet(), hasLength(AuditPayloadState.values.length));
  });

  testWidgets('every Wave 1 audit actor and action family has clean localized copy', (
    tester,
  ) async {
    await loadCopy(tester);

    const actors = [
      'client',
      'device',
      'runtime',
      'automation',
      'mcp',
      'system',
      'approval-consumer',
      'internal-unknown',
    ];
    final actorLabels = {
      for (final actor in actors) actor: localizedAuditActorLabel(l10n, actor),
    };
    for (final entry in actorLabels.entries) {
      expect(entry.value, isNotEmpty, reason: '${entry.key} actor label empty');
    }
    expect(actorLabels.values.toSet(), hasLength(actors.length));
    expect(localizedAuditActorLabel(l10n, ''), l10n.auditValueUnavailable);
    expect(localizedAuditActorLabel(l10n, 'future_actor'), 'future_actor');

    const wave1Actions = [
      'inbound_mcp.client.created',
      'inbound_mcp.client.scopes_updated',
      'inbound_mcp.client.token_rotated',
      'inbound_mcp.client.revoked',
      'inbound_mcp.client.deleted',
      'inbound_mcp.auth.failed',
      'inbound_mcp.origin.rejected',
      'inbound_mcp.tool.called',
      'inbound_mcp.tool.denied',
      'inbound_mcp.subscription.created',
      'inbound_mcp.subscription.revoked',
      'inbound_mcp.event.delivered',
      'inbound_mcp.event.delivery_failed',
      'webhook.created',
      'webhook.revoked',
      'webhook.deleted',
      'webhook.triggered',
      'a2a.peer.registered',
      'a2a.peer.enabled',
      'a2a.peer.disabled',
      'a2a.peer.card_refreshed',
      'a2a.peer.credential_rotated',
      'a2a.peer.credential_cleared',
      'a2a.peer.deleted',
      'memory.sensitivity.changed',
      'memory.sensitivity.override_set',
      'memory.sensitivity.override_revoked',
      'memory.sensitivity.override_used',
      'memory.session_settings.changed',
      'mcp.server.headers_updated',
      'mcp.server.headers_cleared',
      'mcp.server.oauth_updated',
      'mcp.server.oauth_cleared',
      'device.paired',
      'device.token.issued',
      'device.revoked',
    ];
    for (final action in wave1Actions) {
      expect(
        localizedAuditActionLabel(l10n, action),
        isNotNull,
        reason: '$action should have a localized display label',
      );
      expect(
        localizedAuditActionFamilyLabel(l10n, action),
        isNotNull,
        reason: '$action should belong to a localized action family',
      );
    }
    expect(
      localizedAuditActionFamilyLabel(
        l10n,
        'tool.call.after',
        serverName: 'web',
      ),
      l10n.auditActionFamilyWeb,
    );
    expect(localizedAuditActionFamilyLabel(l10n, 'future.unknown'), isNull);
  });

  test('the audit, inbound MCP, and webhooks views hold no hardcoded English prose', () {
    for (final path in const [
      'lib/features/workspace/audit_page.dart',
      'lib/features/workspace/inbound_mcp_section.dart',
      'lib/features/workspace/webhooks_section.dart',
      'lib/features/workspace/workspace_bridge_widgets.dart',
    ]) {
      final source = File(path).readAsStringSync();
      final offenders = <String>[];
      for (final match in RegExp(r"'([^'\\\n]{4,})'").allMatches(source)) {
        final literal = match.group(1)!;
        if (!RegExp(r'[A-Za-z] [A-Za-z]').hasMatch(literal)) continue;
        if (literal.startsWith('package:')) continue;
        offenders.add(literal);
      }
      expect(
        offenders,
        isEmpty,
        reason: '$path still spells prose in Dart instead of in the ARB',
      );
    }
  });
}
