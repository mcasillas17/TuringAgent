import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/l10n/audit_localizations.dart';
import 'package:turing_flutter_app/l10n/bridge_localizations.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/audit.dart';
import 'package:turing_flutter_app/models/channel.dart';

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
      'channel-gateway',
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
      // Wave 2 actions
      'inbound_mcp.client.egress_policy_updated',
      'inbound_mcp.task.read',
      'inbound_mcp.task.denied',
      'inbound_mcp.task.cancelled',
      'inbound_mcp.oauth.dcr_rejected',
      'inbound_mcp.oauth.client_registered',
      'inbound_mcp.oauth.authorize_rate_limited',
      'inbound_mcp.oauth.authorize_requested',
      'inbound_mcp.oauth.authorize_approved',
      'inbound_mcp.oauth.authorize_denied',
      'inbound_mcp.oauth.token_rejected',
      'inbound_mcp.oauth.token_issued',
      'inbound_mcp.oauth.token_refreshed',
      'inbound_mcp.oauth.refresh_reuse_detected',
      'inbound_mcp.oauth.token_revoked',
      'inbound_a2a.peer.created',
      'inbound_a2a.peer.policy_updated',
      'inbound_a2a.peer.token_rotated',
      'inbound_a2a.peer.revoked',
      'inbound_a2a.peer.deleted',
      'inbound_a2a.origin.rejected',
      'inbound_a2a.auth.failed',
      'inbound_a2a.rate_limited',
      'inbound_a2a.denied',
      'inbound_a2a.card.read',
      'inbound_a2a.task.submitted',
      'inbound_a2a.task.read',
      'inbound_a2a.task.cancelled',
      'channel.binding.created',
      'channel.binding.tokens_rotated',
      'channel.binding.revoked',
      'channel.binding.deleted',
      'channel.inbound.accepted',
      'channel.inbound.rejected',
      'channel.delivery.sent',
      'channel.delivery.dropped',
      'channel.delivery.gone',
      'channel.delivery.uncertain',
      'memory.candidate.extracted',
      'memory.candidate.expired',
      'memory.auto_extract.changed',
      'memory.note.superseded',
      'memory.note.reverted',
      'memory.note.deleted',
      'message.deleted',
      'mcp.operation.started',
      'mcp.operation.updated',
      'mcp.operation.cancel_requested',
      'mcp.operation.finished',
      // Wave 3 MCPP-007 elicitation actions
      'mcp.elicitation.requested',
      'mcp.elicitation.submitted',
      'mcp.elicitation.declined',
      'mcp.elicitation.refused',
      // PRO-001 proactive GitHub watch actions
      'watch.created',
      'watch.updated',
      'watch.enabled',
      'watch.disabled',
      'watch.mode.changed',
      'watch.auto.enabled',
      'watch.resumed',
      'watch.deleted',
      'watch.suspended',
      'watch.proposal.accepted',
      'watch.proposal.dismissed',
      'watch.thread.rewatched',
      'watch.thread.detached',
      'watch.thread.session_full',
      'team.ask',
      'team.profile.saved',
      'skill.import.staged',
      'skill.import.installed',
      'skill.import.discarded',
      'skill.import.rolled_back',
      'skill.document.saved',
      'server.settings.updated',
      // Wave 4 MOB-002 blind relay & MEM-014 session summary actions
      'blind_relay.connected',
      'blind_relay.outage',
      'blind_relay.envelope.rejected',
      'blind_relay.peer.revoked',
      'session.summary.saved',
      'session.summary.invalidated',
      // Wave 6 xtool, skill proposal, catalog, retention, database, voice, attachment, reminder, OAuth, and local import actions
      'xtool.candidate.created',
      'xtool.candidate.proposed',
      'xtool.candidate.updated',
      'xtool.candidate.approved',
      'xtool.candidate.rejected',
      'xtool.candidate.enabled',
      'xtool.candidate.disabled',
      'xtool.candidate.deleted',
      'xtool.candidate.tested',
      'xtool.candidate.rolled_back',
      'xtool.executed',
      'skill.catalog.staged',
      'skill.proposal.created',
      'skill.proposal.accepted',
      'skill.proposal.rejected',
      'skill.proposal.rolled_back',
      'mcp.catalog.imported',
      'retention.sweep.completed',
      'database.encryption.migrated',
      'database.encryption.rolled_back',
      'database.key.rotated',
      'database.legacy_skill_recovery.dropped',
      'database.key_loss.recovered',
      'database.retired',
      'database.backup.created',
      'database.predecessor.destroyed',
      'automation.blocked.database_locked',
      'voice.transcribed',
      'voice.synthesized',
      'attachment.uploaded',
      'attachment.deleted',
      'attachment.expired',
      'attachment.cleanup.failed',
      'reminder.created',
      'reminder.updated',
      'reminder.snoozed',
      'reminder.completed',
      'reminder.cancelled',
      'reminder.deleted',
      'integration.oauth_client.registered',
      'integration.oauth_client.revoked',
      'integration.oauth_client.deleted',
      'integration.oauth.auth_started',
      'integration.oauth.authorized',
      'integration.credential.rotated',
      'connector.source_deleted',
      'local_import.committed',
      'local_import.item_promoted',
      'local_import.rolled_back',
      // Provider & external agent harness audit actions
      'agent_harness.created',
      'agent_harness.updated',
      'agent_harness.deleted',
      'session.agent_harness.set',
      'session.agent_harness.cleared',
      'session.local_engine.set',
      'session.local_engine.cleared',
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
    for (final action in const [
      'agent_harness.created',
      'agent_harness.updated',
      'agent_harness.deleted',
      'session.agent_harness.set',
      'session.agent_harness.cleared',
    ]) {
      expect(
        localizedAuditActionFamilyLabel(l10n, action),
        l10n.auditActionFamilyAgentHarness,
        reason: '$action should map to the Agent harness family',
      );
    }
    for (final action in const [
      'session.local_engine.set',
      'session.local_engine.cleared',
    ]) {
      expect(
        localizedAuditActionFamilyLabel(l10n, action),
        l10n.auditActionFamilyLocalEngine,
        reason: '$action should map to the Local engine family',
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
    expect(
      localizedAuditActionFamilyLabel(
        l10n,
        'tool.call.after',
        serverName: 'team',
      ),
      l10n.auditActionFamilyTeam,
    );
    expect(localizedAuditActionFamilyLabel(l10n, 'future.unknown'), isNull);

    final platformLabels = {
      for (final p in ChannelPlatform.values)
        p: localizedChannelPlatformLabel(l10n, p),
    };
    for (final entry in platformLabels.entries) {
      expect(entry.value, isNotEmpty, reason: '${entry.key} label empty');
    }
    expect(platformLabels.values.toSet(), hasLength(ChannelPlatform.values.length));
  });

  test('the audit, channels, inbound MCP, and webhooks views hold no hardcoded English prose', () {
    for (final path in const [
      'lib/features/workspace/audit_page.dart',
      'lib/features/workspace/channels_section.dart',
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
