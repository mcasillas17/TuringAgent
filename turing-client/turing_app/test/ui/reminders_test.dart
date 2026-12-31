import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as timestamppb;

import 'package:turing_flutter_app/features/attention/attention_queue.dart';
import 'package:turing_flutter_app/features/attention/needs_you_page.dart';
import 'package:turing_flutter_app/features/workspace/reminders_section.dart';
import 'package:turing_flutter_app/generated/turing/v1/agents.pb.dart'
    as agentpb;
import 'package:turing_flutter_app/generated/turing/v1/attention.pb.dart'
    as attentionpb;
import 'package:turing_flutter_app/generated/turing/v1/automations.pb.dart'
    as automationpb;
import 'package:turing_flutter_app/generated/turing/v1/common.pb.dart'
    as commonpb;
import 'package:turing_flutter_app/generated/turing/v1/reminders.pb.dart'
    as reminderpb;
import 'package:turing_flutter_app/l10n/app_localizations_delegates.dart';
import 'package:turing_flutter_app/models/attention.dart';
import 'package:turing_flutter_app/models/automation.dart';
import 'package:turing_flutter_app/models/grpc_mappers.dart';
import 'package:turing_flutter_app/models/reminder.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import '../support/no_a2a_api.dart';
import '../support/no_audit_api.dart';
import '../support/no_automations_api.dart';
import '../support/no_external_agents_api.dart';
import '../support/no_inbound_mcp_api.dart';
import '../support/no_integrations_api.dart';
import '../support/no_mcp_registry_api.dart';
import '../support/no_memory_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_team_api.dart';
import '../support/no_telemetry_api.dart';
import '../support/no_webhook_api.dart';

class _FakeRemindersApi extends TuringApi
    with
        NoA2aApi,
        NoAuditApi,
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoInboundMcpApi,
        NoIntegrationsApi,
        NoMcpRegistryApi,
        NoMemoryApi,
        NoSessionLifecycleApi,
        NoSkillsApi,
        NoTeamApi,
        NoTelemetryApi,
        NoWebhookApi {
  _FakeRemindersApi({List<Reminder>? initial, List<AttentionRow>? attention})
    : reminders = [...?initial],
      attentionRows = [...?attention];

  final List<Reminder> reminders;
  final List<AttentionRow> attentionRows;
  final List<String> completedIds = [];
  final List<(String, int)> snoozed = [];
  int _nextId = 1;

  @override
  Future<List<Reminder>> listReminders({
    List<ReminderStatus> statuses = const [],
    bool includeTerminal = false,
    int limit = 100,
  }) async {
    return reminders
        .where((r) => includeTerminal || !r.status.isTerminal)
        .toList(growable: false);
  }

  @override
  Future<Reminder> createReminder({
    required String title,
    String body = '',
    DateTime? dueAt,
    String timezone = 'UTC',
    String localDueWall = '',
    String sessionId = '',
    String automationId = '',
    String channelBindingId = '',
  }) async {
    final created = Reminder(
      reminderId: 'rem_${_nextId++}',
      title: title,
      body: body,
      dueAt: dueAt ?? DateTime.utc(2026, 12, 31, 14),
      timezone: timezone,
      localDueWall: localDueWall,
      status: ReminderStatus.pending,
      stateVersion: 1,
      channelBindingId: channelBindingId,
    );
    reminders.add(created);
    return created;
  }

  @override
  Future<Reminder> completeReminder({required String reminderId}) async {
    completedIds.add(reminderId);
    final idx = reminders.indexWhere((r) => r.reminderId == reminderId);
    if (idx >= 0) {
      final prev = reminders[idx];
      final updated = Reminder(
        reminderId: prev.reminderId,
        title: prev.title,
        body: prev.body,
        dueAt: prev.dueAt,
        timezone: prev.timezone,
        localDueWall: prev.localDueWall,
        status: ReminderStatus.completed,
        stateVersion: prev.stateVersion + 1,
      );
      reminders[idx] = updated;
      attentionRows.removeWhere((row) => row.reminderId == reminderId);
      return updated;
    }
    attentionRows.removeWhere((row) => row.reminderId == reminderId);
    return Reminder(
      reminderId: reminderId,
      title: 'Done',
      dueAt: DateTime.utc(2026, 12, 31),
      timezone: 'UTC',
      status: ReminderStatus.completed,
      stateVersion: 2,
    );
  }

  @override
  Future<Reminder> snoozeReminder({
    required String reminderId,
    DateTime? snoozeUntil,
    int durationMinutes = 0,
  }) async {
    snoozed.add((reminderId, durationMinutes));
    final idx = reminders.indexWhere((r) => r.reminderId == reminderId);
    if (idx >= 0) {
      final prev = reminders[idx];
      final updated = Reminder(
        reminderId: prev.reminderId,
        title: prev.title,
        body: prev.body,
        dueAt: (prev.dueAt ?? DateTime.utc(2026, 12, 31)).add(
          Duration(minutes: durationMinutes > 0 ? durationMinutes : 15),
        ),
        timezone: prev.timezone,
        localDueWall: prev.localDueWall,
        status: ReminderStatus.snoozed,
        stateVersion: prev.stateVersion + 1,
      );
      reminders[idx] = updated;
      attentionRows.removeWhere((row) => row.reminderId == reminderId);
      return updated;
    }
    attentionRows.removeWhere((row) => row.reminderId == reminderId);
    return Reminder(
      reminderId: reminderId,
      title: 'Snoozed',
      dueAt: DateTime.utc(2026, 12, 31),
      timezone: 'UTC',
      status: ReminderStatus.snoozed,
      stateVersion: 2,
    );
  }

  @override
  Future<AttentionPage> listAttention({String? cursor, int limit = 100}) async {
    return AttentionPage(rows: List.unmodifiable(attentionRows));
  }

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError('${invocation.memberName} is not used here');
}

void main() {
  test(
    'GrpcMappers maps Reminder, AttentionRow reminder, Automation push policy, and ExternalAgent capabilities',
    () {
      final remPb = reminderpb.Reminder(
        reminderId: 'rem_1',
        title: 'Ship Wave 3',
        body: 'Verify CI green',
        dueAt: timestamppb.Timestamp.fromDateTime(
          DateTime.utc(2026, 12, 31, 15),
        ),
        timezone: 'America/New_York',
        localDueWall: '2026-12-31T10:00:00',
        status: reminderpb.ReminderStatus.REMINDER_STATUS_DUE,
        stateVersion: Int64(2),
        deliveryStatus:
            reminderpb.ReminderDeliveryStatus.REMINDER_DELIVERY_STATUS_MISSED,
        deliveryReasonCode: 'channel_not_found',
      );
      final rem = GrpcMappers.reminderToModel(remPb);
      expect(rem.reminderId, 'rem_1');
      expect(rem.status, ReminderStatus.due);
      expect(rem.deliveryStatus, ReminderDeliveryStatus.missed);
      expect(rem.deliveryStatus.isMissedOrHeld, isTrue);
      expect(rem.stateVersion, 2);

      final attnPb = attentionpb.AttentionRow(
        stage: attentionpb.AttentionStage.ATTENTION_STAGE_PERSON_REMINDER,
        kind:
            attentionpb.AttentionSourceKind.ATTENTION_SOURCE_KIND_REMINDER,
        since: timestamppb.Timestamp.fromDateTime(
          DateTime.utc(2026, 12, 31, 15),
        ),
        reminderId: 'rem_1',
        reminderTitle: 'Ship Wave 3',
        reminderDueAt: timestamppb.Timestamp.fromDateTime(
          DateTime.utc(2026, 12, 31, 15),
        ),
        reminderDeliveryStatus: 'skipped_quiet',
        cause: 'owner_quiet',
      );
      final attn = GrpcMappers.attentionRowToModel(attnPb);
      expect(attn.stage, AttentionStage.reminder);
      expect(attn.kind, AttentionSourceKind.reminder);
      expect(attn.reminderId, 'rem_1');
      expect(attn.reminderDeliveryStatus, 'skipped_quiet');

      final autoPb = automationpb.Automation(
        automationId: 'auto_1',
        name: 'Daily digest',
        prompt: 'Check logs',
        schedule: automationpb.AutomationSchedule(
          kind: automationpb.AutomationScheduleKind
              .AUTOMATION_SCHEDULE_KIND_INTERVAL,
          intervalMinutes: 60,
        ),
        resultPushPolicy: automationpb.AutomationResultPushPolicy
            .AUTOMATION_RESULT_PUSH_POLICY_ALWAYS,
        resultChannelBindingId: 'chb_1',
      );
      final auto = GrpcMappers.automationToModel(autoPb);
      expect(auto.resultPushPolicy, AutomationResultPushPolicy.always);
      expect(auto.resultChannelBindingId, 'chb_1');

      final extPb = agentpb.ExternalAgent(
        agentId: 'agent_1',
        displayName: 'Claude',
        provider:
            agentpb.ExternalAgentProvider.EXTERNAL_AGENT_PROVIDER_ANTHROPIC,
        baseUrl: 'https://api.anthropic.com',
        model: 'claude-3-5-sonnet',
        credentialRef: 'claude',
        credentialAvailable: true,
        capabilities: commonpb.ProviderCapabilityRecord(
          version: 1,
          source: commonpb.CapabilitySource.CAPABILITY_SOURCE_CONFIG,
          contextWindowTokens: 200000,
          maxOutputTokens: 8192,
          supportedModalities: [
            commonpb.ModelModality.MODEL_MODALITY_TEXT,
            commonpb.ModelModality.MODEL_MODALITY_VISION,
          ],
          supportsTools: true,
          supportsNativeUsage: true,
          reasoning: commonpb.ReasoningCapability(supported: true),
        ),
      );
      final ext = GrpcMappers.externalAgentToModel(extPb);
      expect(ext.capabilities, isNotNull);
      expect(ext.capabilities!.supportedModalities, ['text', 'vision']);
      expect(ext.capabilities!.supportsReasoning, isTrue);
    },
  );

  testWidgets(
    'RemindersSection displays missed deliveries, creates reminders, snoozes, and completes',
    (tester) async {
      final api = _FakeRemindersApi(
        initial: [
          Reminder(
            reminderId: 'rem_missed',
            title: 'Rotate backup token',
            body: 'Verify vault sync',
            dueAt: DateTime.utc(2026, 12, 31, 9),
            timezone: 'America/New_York',
            localDueWall: '2026-12-31T04:00:00',
            status: ReminderStatus.due,
            stateVersion: 1,
            deliveryStatus: ReminderDeliveryStatus.missed,
            deliveryReasonCode: 'channel_not_found',
          ),
        ],
      );

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          home: Scaffold(
            body: SingleChildScrollView(
              child: RemindersSection(apiClient: api),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Rotate backup token'), findsOneWidget);
      expect(find.text('Missed delivery'), findsOneWidget);

      await tester.tap(find.text('Snooze 15m'));
      await tester.pumpAndSettle();
      expect(api.snoozed, [('rem_missed', 15)]);
      expect(find.text('Snoozed'), findsOneWidget);

      await tester.tap(find.byKey(const ValueKey('new-reminder-button')));
      await tester.pumpAndSettle();
      await tester.enterText(
        find.byKey(const ValueKey('reminder-title-field')),
        'Check DNS TTL',
      );
      await tester.tap(find.byKey(const ValueKey('reminder-save-button')));
      await tester.pumpAndSettle();
      expect(find.text('Check DNS TTL'), findsOneWidget);

      await tester.tap(find.text('Complete').first);
      await tester.pumpAndSettle();
      expect(api.completedIds, contains('rem_missed'));
    },
  );

  testWidgets(
    'NeedsYouPage renders due/missed reminder rows with Complete and Snooze actions',
    (tester) async {
      final api = _FakeRemindersApi(
        attention: [
          AttentionRow(
            stage: AttentionStage.reminder,
            kind: AttentionSourceKind.reminder,
            since: DateTime.utc(2026, 12, 31, 10),
            reminderId: 'rem_due_1',
            reminderTitle: 'Submit security audit',
            reminderDueAt: DateTime.utc(2026, 12, 31, 10),
            reminderDeliveryStatus: 'skipped_quiet',
            cause: 'owner_quiet',
          ),
        ],
      );
      final queue = AttentionQueue(api: api);
      addTearDown(queue.dispose);

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          home: NeedsYouPage(
            queue: queue,
            apiClient: api,
            onOpenSession: (_) {},
            onOpenAutomations: () {},
            onRetryDeletion: (_) async {},
          ),
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('Missed reminder delivery'), findsOneWidget);
      expect(find.text('Submit security audit'), findsOneWidget);
      expect(find.textContaining('quiet switch'), findsOneWidget);

      await tester.tap(find.text('Complete'));
      await tester.pumpAndSettle();
      expect(api.completedIds, ['rem_due_1']);
    },
  );
}
