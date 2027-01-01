import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/constants/app_colors.dart';
import 'package:turing_flutter_app/features/workspace/audit_page.dart';
import 'package:turing_flutter_app/features/workspace/workspace_pages.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/audit.dart';
import 'package:turing_flutter_app/models/remote_egress.dart';
import 'package:turing_flutter_app/networking/api_client.dart';

void main() {
  Future<void> tapVisible(WidgetTester tester, Finder finder) async {
    await tester.ensureVisible(finder);
    await tester.pumpAndSettle();
    await tester.tap(finder);
    await tester.pumpAndSettle();
  }

  Future<void> pumpAudit(
    WidgetTester tester,
    _FakeAuditApi api, {
    DateTime Function()? clock,
    String? initialCorrelationId,
    Size size = const Size(1000, 900),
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
          body: AuditPage(
            apiClient: api,
            clock: clock,
            initialCorrelationId: initialCorrelationId,
          ),
        ),
      ),
    );
  }

  group('loading, empty, error, and unsupported states', () {
    testWidgets('pre-filters by initialCorrelationId when opened from AGT-003', (
      tester,
    ) async {
      final api = _FakeAuditApi()
        ..pages = [
          AuditEntryPage(
            entries: [
              _entry(
                auditId: 'audit_del_1',
                correlationId: 'run_parent_77',
                action: 'team.delegate',
                actorType: 'runtime',
              ),
            ],
          ),
        ];

      await pumpAudit(tester, api, initialCorrelationId: 'run_parent_77');
      await tester.pumpAndSettle();

      expect(api.calls.single.correlationId, 'run_parent_77');
      expect(find.text('Task delegated to specialist'), findsOneWidget);

      // didUpdateWidget switches filter when initialCorrelationId changes.
      api.pages = [
        AuditEntryPage(
          entries: [
            _entry(
              auditId: 'audit_del_2',
              correlationId: 'run_parent_88',
              action: 'team.handoff.completed',
              actorType: 'runtime',
            ),
          ],
        ),
      ];
      await pumpAudit(tester, api, initialCorrelationId: 'run_parent_88');
      await tester.pumpAndSettle();

      expect(api.calls.last.correlationId, 'run_parent_88');
      expect(find.text('Sandbox handoff ready'), findsOneWidget);
    });
    testWidgets('shows loading indicator while first page is in flight', (
      tester,
    ) async {
      final gate = Completer<AuditEntryPage>();
      final api = _FakeAuditApi()..nextPage = gate;

      await pumpAudit(tester, api);
      await tester.pump();

      expect(find.byType(WorkspaceLoading), findsOneWidget);

      gate.complete(AuditEntryPage(entries: const []));
      await tester.pumpAndSettle();

      expect(find.byType(WorkspaceLoading), findsNothing);
      expect(find.text('No audit entries yet'), findsOneWidget);
    });

    testWidgets('shows error notice and retries when Try again is tapped', (
      tester,
    ) async {
      final api = _FakeAuditApi()
        ..error = const TuringApiException(
          code: 'unavailable',
          message: 'orchestrator offline',
        );

      await pumpAudit(tester, api);
      await tester.pumpAndSettle();

      expect(find.text('Could not load the audit log'), findsOneWidget);
      expect(find.textContaining('orchestrator offline'), findsOneWidget);

      api
        ..error = null
        ..pages = [
          AuditEntryPage(
            entries: [
              _entry(
                auditId: 'audit_recovered',
                action: 'tool.call.after',
                actorType: 'runtime',
              ),
            ],
          ),
        ];

      await tester.tap(find.text('Try again'));
      await tester.pumpAndSettle();

      expect(find.text('tool.call.after'), findsOneWidget);
      expect(api.calls, hasLength(2));
    });

    testWidgets('shows honest unavailable notice when backend lacks AuditService', (
      tester,
    ) async {
      for (final code in const ['unimplemented', 'audit_unsupported']) {
        final api = _FakeAuditApi()
          ..error = TuringApiException(code: code, message: 'not supported');

        await pumpAudit(tester, api);
        await tester.pumpAndSettle();

        expect(
          find.text('Audit log unavailable'),
          findsOneWidget,
          reason: 'code=$code should show unavailable notice',
        );
        expect(find.text('No audit entries yet'), findsNothing);
      }
    });
  });

  group('parseAuditUtcBound', () {
    test('parses valid UTC date, date-time, and zoned ISO bounds', () {
      expect(parseAuditUtcBound(''), isNull);
      expect(parseAuditUtcBound('   '), isNull);
      expect(parseAuditUtcBound('2026-11-05'), DateTime.utc(2026, 11, 5));
      expect(
        parseAuditUtcBound('2026-11-05 14:30'),
        DateTime.utc(2026, 11, 5, 14, 30),
      );
      expect(
        parseAuditUtcBound('2026-11-05 14:30:45'),
        DateTime.utc(2026, 11, 5, 14, 30, 45),
      );
      expect(
        parseAuditUtcBound('2026-11-05T14:30:45Z'),
        DateTime.utc(2026, 11, 5, 14, 30, 45),
      );
      expect(
        parseAuditUtcBound('2026-11-05T16:30:00+02:00'),
        DateTime.utc(2026, 11, 5, 14, 30, 0),
      );
      expect(parseAuditUtcBound('2024-02-29'), DateTime.utc(2024, 2, 29));
    });

    test('rejects impossible calendar dates, bad offsets, and unzoned fractional timestamps', () {
      for (final invalid in const [
        'not-a-date',
        '2026-02-30',
        '2025-02-29',
        '2026-02-30 12:00',
        '2026-02-30T00:00:00Z',
        '2026-02-30T00:00:00+02:00',
        '2026-13-01T00:00:00Z',
        '2026-11-05 24:00',
        '2026-11-05T12:00:00+25:00',
        '2026-11-05T12:00:00.123',
      ]) {
        expect(parseAuditUtcBound(invalid), isNull, reason: invalid);
      }
    });
  });

  group('entry inspection, payload states, and scrubbed tombstones', () {
    testWidgets('renders scrubbed tombstone explicitly in collapsed and expanded views', (
      tester,
    ) async {
      final api = _FakeAuditApi()
        ..pages = [
          AuditEntryPage(
            entries: [
              AuditEntry(
                auditId: 'audit_scrubbed',
                correlationId: 'run_deleted',
                actorType: 'runtime',
                action: 'tool.call.before',
                target: 'call_9',
                createdAt: DateTime.utc(2026, 11, 2, 14, 5, 6),
                payload: const AuditPayload(state: AuditPayloadState.scrubbed),
              ),
            ],
          ),
        ];

      await pumpAudit(tester, api);
      await tester.pumpAndSettle();

      expect(find.text('Scrubbed'), findsOneWidget);
      expect(find.text('tool.call.before'), findsOneWidget);
      expect(find.text('2026-11-02 14:05:06 UTC'), findsOneWidget);

      await tester.tap(find.text('tool.call.before'));
      await tester.pumpAndSettle();

      expect(find.text('Payload scrubbed'), findsOneWidget);
      expect(find.text(auditScrubbedTombstone), findsOneWidget);
      expect(find.text('audit_scrubbed'), findsOneWidget);
      expect(find.text('run_deleted'), findsOneWidget);
    });

    testWidgets('renders absent, metadata-only present, unspecified, and missing-timestamp entries safely', (
      tester,
    ) async {
      final api = _FakeAuditApi()
        ..pages = [
          AuditEntryPage(
            entries: [
              AuditEntry(
                auditId: 'audit_absent',
                actorType: 'client',
                action: 'run.cancel',
                createdAt: DateTime.utc(2026, 11, 2, 12, 0, 0),
                payload: const AuditPayload(state: AuditPayloadState.absent),
              ),
              AuditEntry(
                auditId: 'audit_meta_only',
                actorType: 'client',
                action: 'session.routed',
                target: 'sess_1',
                createdAt: DateTime.utc(2026, 11, 2, 11, 0, 0),
                payload: const AuditPayload(state: AuditPayloadState.present),
              ),
              AuditEntry(
                auditId: '',
                actorType: '[redacted]',
                action: 'future.unknown',
                createdAt: null,
                payload: const AuditPayload(
                  state: AuditPayloadState.unspecified,
                ),
              ),
            ],
          ),
        ];

      await pumpAudit(tester, api);
      await tester.pumpAndSettle();

      expect(find.text('No payload'), findsOneWidget);
      expect(find.text('Metadata only'), findsOneWidget);
      expect(find.text('State unknown'), findsOneWidget);

      await tapVisible(tester, find.text('run.cancel'));
      expect(
        find.text('No payload was ever stored for this entry.'),
        findsOneWidget,
      );

      await tapVisible(tester, find.text('session.routed'));
      expect(
        find.textContaining('no fields are disclosed under the read allowlist'),
        findsOneWidget,
      );

      await tapVisible(tester, find.text('future.unknown'));
      expect(
        find.textContaining('did not report a recognized payload state'),
        findsOneWidget,
      );
      expect(find.text('Unavailable'), findsWidgets);
    });

    testWidgets('expands allowlisted payload details including human rationale and egress categories', (
      tester,
    ) async {
      final api = _FakeAuditApi()
        ..pages = [
          AuditEntryPage(
            entries: [
              AuditEntry(
                auditId: 'audit_denied',
                correlationId: 'run_77',
                actorType: 'client',
                action: 'approval.denied',
                createdAt: DateTime.utc(2026, 11, 2, 15, 0, 0),
                payload: AuditPayload(
                  state: AuditPayloadState.present,
                  toolName: 'files.delete',
                  unattended: false,
                  denialReason: 'Do not touch production files',
                  denialReasonTruncated: true,
                ),
              ),
              AuditEntry(
                auditId: 'audit_approved_empty',
                correlationId: 'run_78',
                actorType: 'client',
                action: 'approval.approved',
                createdAt: DateTime.utc(2026, 11, 2, 14, 0, 0),
                payload: AuditPayload(
                  state: AuditPayloadState.present,
                  toolName: 'files.update',
                  decisionComment: '',
                  decisionCommentTruncated: false,
                ),
              ),
              AuditEntry(
                auditId: 'audit_egress',
                correlationId: 'run_79',
                actorType: 'client',
                action: 'egress.consent.recorded',
                createdAt: DateTime.utc(2026, 11, 2, 13, 0, 0),
                payload: AuditPayload(
                  state: AuditPayloadState.present,
                  provider: 'github',
                  endpointHost: 'api.github.com',
                  egressDataCategories: const [
                    EgressDataCategory.toolArguments,
                  ],
                  hasUnknownEgressDataCategories: true,
                  egressDecisionVersion: 2,
                  egressConsentGrantedAt: DateTime.utc(2026, 11, 2, 13, 0, 0),
                ),
              ),
              AuditEntry(
                auditId: 'audit_mcp_reimport',
                actorType: 'client',
                action: 'mcp.server.reimported',
                createdAt: DateTime.utc(2026, 11, 2, 12, 30, 0),
                payload: AuditPayload(
                  state: AuditPayloadState.present,
                  status: 'partial',
                  importedServers: 2,
                  skippedServers: 1,
                  refusedServers: 3,
                ),
              ),
            ],
          ),
        ];

      await pumpAudit(tester, api);
      await tester.pumpAndSettle();

      await tapVisible(tester, find.text('approval.denied'));
      expect(find.text('files.delete'), findsWidgets);
      expect(find.text('Do not touch production files'), findsOneWidget);
      expect(
        find.text('Truncated to 512 bytes when recorded'),
        findsOneWidget,
      );

      await tapVisible(tester, find.text('approval.approved'));
      expect(find.text('No comment entered'), findsOneWidget);

      await tapVisible(tester, find.text('egress.consent.recorded'));
      expect(find.text('api.github.com'), findsWidgets);
      expect(find.text('Tool arguments'), findsOneWidget);
      expect(find.text('Unrecognized category'), findsOneWidget);

      await tapVisible(tester, find.text('mcp.server.reimported'));
      expect(find.text('partial'), findsOneWidget);
      expect(find.text('Imported servers'), findsOneWidget);
      expect(find.text('Refused servers'), findsOneWidget);
    });

    testWidgets('renders device identity audit payload fields (SEC-001)', (
      tester,
    ) async {
      final api = _FakeAuditApi()
        ..pages = [
          AuditEntryPage(
            entries: [
              AuditEntry(
                auditId: 'audit_device_paired',
                actorType: 'device',
                action: 'device.paired',
                createdAt: DateTime.utc(2026, 11, 2, 16, 0, 0),
                payload: const AuditPayload(
                  state: AuditPayloadState.present,
                  deviceId: 'dev_mobile_1',
                  displayName: 'Pixel 10',
                  publicKeyFingerprint: 'fp_sha256_deadbeef',
                  tokenId: 'dtok_99',
                  scopes: ['chat', 'approvals'],
                ),
              ),
            ],
          ),
        ];

      await pumpAudit(tester, api);
      await tester.pumpAndSettle();

      await tapVisible(tester, find.text('device.paired'));
      expect(find.text('dev_mobile_1'), findsWidgets);
      expect(find.text('fp_sha256_deadbeef'), findsOneWidget);
      expect(find.text('dtok_99'), findsOneWidget);
      expect(find.text('chat'), findsOneWidget);
      expect(find.text('approvals'), findsOneWidget);
    });

    testWidgets(
      'renders Wave 1 action families, actors, picker entries, and redacted payloads',
      (tester) async {
        final api = _FakeAuditApi()
          ..pages = [
            AuditEntryPage(
              entries: [
                AuditEntry(
                  auditId: 'audit_imcp_1',
                  actorType: 'client',
                  action: 'inbound_mcp.client.created',
                  target: 'mcpcli_1',
                  createdAt: DateTime.utc(2026, 12, 30, 10, 0, 0),
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    displayName: 'OpenAI Dots',
                    scopes: ['memory:read', 'events:subscribe'],
                  ),
                ),
                AuditEntry(
                  auditId: 'audit_imcp_2',
                  actorType: 'mcp',
                  actorId: 'mcpcli_1',
                  action: 'inbound_mcp.event.delivery_failed',
                  target: 'sub_1',
                  createdAt: DateTime.utc(2026, 12, 30, 10, 1, 0),
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    method: 'run.completed',
                    endpointHost: 'hooks.dots.example',
                    status: 'failed',
                    reason: 'gone',
                  ),
                ),
                AuditEntry(
                  auditId: 'audit_wh_1',
                  actorType: 'runtime',
                  action: 'webhook.triggered',
                  target: 'wh_1',
                  createdAt: DateTime.utc(2026, 12, 30, 10, 2, 0),
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    serverName: 'grok_daily',
                    endpointHost: 'hooks.grok.example',
                    status: 'succeeded',
                  ),
                ),
                AuditEntry(
                  auditId: 'audit_a2a_1',
                  actorType: 'client',
                  action: 'a2a.peer.registered',
                  target: 'a2a_1',
                  createdAt: DateTime.utc(2026, 12, 30, 10, 3, 0),
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    serverName: 'weather-bot',
                    endpointHost: 'weather.example',
                  ),
                ),
                AuditEntry(
                  auditId: 'audit_mem_1',
                  actorType: 'client',
                  action: 'memory.sensitivity.override_set',
                  target: 'memsov_1',
                  createdAt: DateTime.utc(2026, 12, 30, 10, 4, 0),
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    phase: 'persona',
                    provider: 'remote_model',
                    endpointHost: 'api.anthropic.com',
                    status: 'allowed',
                  ),
                ),
                AuditEntry(
                  auditId: 'audit_mem_used',
                  actorType: 'system',
                  action: 'memory.sensitivity.override_used',
                  target: 'persona.md',
                  createdAt: DateTime.utc(2026, 12, 30, 10, 4, 30),
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    phase: 'persona',
                    provider: 'remote_model',
                    endpointHost: 'api.anthropic.com',
                  ),
                ),
                AuditEntry(
                  auditId: 'audit_web_1',
                  actorType: 'runtime',
                  action: 'tool.call.after',
                  createdAt: DateTime.utc(2026, 12, 30, 10, 5, 0),
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    serverName: 'web',
                    toolName: 'web.search',
                    status: 'completed',
                  ),
                ),
                AuditEntry(
                  auditId: 'audit_oauth_1',
                  actorType: 'client',
                  action: 'mcp.server.oauth_updated',
                  target: 'srv_1',
                  createdAt: DateTime.utc(2026, 12, 30, 10, 6, 0),
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    serverName: 'vendor-mcp',
                  ),
                ),
                AuditEntry(
                  auditId: 'audit_hdr_1',
                  actorType: 'client',
                  action: 'mcp.server.headers_updated',
                  target: 'srv_1',
                  createdAt: DateTime.utc(2026, 12, 30, 10, 7, 0),
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    serverName: 'vendor-mcp',
                  ),
                ),
              ],
            ),
          ];

        await pumpAudit(tester, api, size: const Size(1100, 1200));
        await tester.pumpAndSettle();

        expect(find.text('Inbound MCP client created'), findsOneWidget);
        expect(find.text('MCP Event delivery failed'), findsOneWidget);
        expect(find.text('Outbound webhook triggered'), findsOneWidget);
        expect(find.text('A2A peer registered'), findsOneWidget);
        expect(find.text('Memory sensitivity override saved'), findsOneWidget);
        expect(find.text('Memory sensitivity override used'), findsOneWidget);
        expect(find.text('Web tools'), findsOneWidget);
        expect(find.text('MCP server OAuth updated'), findsOneWidget);
        expect(find.text('MCP server headers updated'), findsOneWidget);

        // Expand inbound_mcp.client.created to confirm scopes are disclosed.
        await tapVisible(tester, find.text('Inbound MCP client created'));
        expect(find.text('memory:read'), findsOneWidget);
        expect(find.text('events:subscribe'), findsOneWidget);

        // Expand inbound_mcp.event.delivery_failed to confirm Event and Reason labels.
        await tapVisible(tester, find.text('MCP Event delivery failed'));
        expect(find.text('Event'), findsOneWidget);
        expect(find.text('Reason'), findsOneWidget);
        expect(find.text('run.completed'), findsOneWidget);

        // Expand memory.sensitivity.override_set to confirm Memory target / Destination type labels.
        await tapVisible(tester, find.text('Memory sensitivity override saved'));
        expect(find.text('Memory target'), findsOneWidget);
        expect(find.text('Destination type'), findsOneWidget);
        expect(find.text('api.anthropic.com'), findsWidgets);
        expect(find.text('allowed'), findsOneWidget);

        // Filter by MCP client actor pill shows only the mcp-actor row.
        await tapVisible(tester, find.byKey(const ValueKey('audit-actor-mcp')));
        expect(find.text('MCP Event delivery failed'), findsOneWidget);
        expect(find.text('Outbound webhook triggered'), findsNothing);

        // Reset actor filter and pick a Wave 1 action from the action picker.
        await tapVisible(tester, find.byKey(const ValueKey('audit-actor-all')));
        await tapVisible(
          tester,
          find.byKey(const ValueKey('audit-action-picker')),
        );
        await tapVisible(tester, find.text('webhook.triggered').last);
        expect(api.calls.last.action, 'webhook.triggered');
      },
    );

    testWidgets(
      'renders all 7 provider & harness audit actions with localized labels, payload field names, accents, and action picker entries',
      (tester) async {
        const expectedActions = <(String, String, String, IconData, bool)>[
          (
            'agent_harness.created',
            'Agent harness created',
            'Agent harness',
            Icons.terminal_outlined,
            true,
          ),
          (
            'agent_harness.updated',
            'Agent harness updated',
            'Agent harness',
            Icons.terminal_outlined,
            false,
          ),
          (
            'agent_harness.deleted',
            'Agent harness deleted',
            'Agent harness',
            Icons.terminal_outlined,
            false,
          ),
          (
            'session.agent_harness.set',
            'Conversation routed to agent harness',
            'Agent harness',
            Icons.terminal_outlined,
            true,
          ),
          (
            'session.agent_harness.cleared',
            'Conversation agent harness cleared',
            'Agent harness',
            Icons.terminal_outlined,
            false,
          ),
          (
            'session.local_engine.set',
            'Conversation local engine set',
            'Local engine',
            Icons.memory_outlined,
            true,
          ),
          (
            'session.local_engine.cleared',
            'Conversation local engine cleared',
            'Local engine',
            Icons.memory_outlined,
            false,
          ),
        ];

        final api = _FakeAuditApi()
          ..pages = [
            AuditEntryPage(
              entries: [
                AuditEntry(
                  auditId: 'audit_ah_0',
                  actorType: 'client',
                  action: 'agent_harness.created',
                  target: 'harness_1',
                  createdAt: DateTime.utc(2027, 1, 1, 10, 0, 0),
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    provider: 'claude',
                    serverName: 'claude-local',
                    status: 'turing_mcp_only',
                  ),
                ),
                AuditEntry(
                  auditId: 'audit_ah_1',
                  actorType: 'client',
                  action: 'agent_harness.updated',
                  target: 'harness_1',
                  createdAt: DateTime.utc(2027, 1, 1, 10, 1, 0),
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    provider: 'claude',
                    serverName: 'claude-local',
                    status: 'harness_managed_disclosed',
                  ),
                ),
                AuditEntry(
                  auditId: 'audit_ah_2',
                  actorType: 'client',
                  action: 'agent_harness.deleted',
                  target: 'harness_1',
                  createdAt: DateTime.utc(2027, 1, 1, 10, 2, 0),
                  payload: const AuditPayload(state: AuditPayloadState.present),
                ),
                AuditEntry(
                  auditId: 'audit_ah_3',
                  actorType: 'client',
                  action: 'session.agent_harness.set',
                  target: 'sess_1',
                  createdAt: DateTime.utc(2027, 1, 1, 10, 3, 0),
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    provider: 'antigravity',
                    serverName: 'ag-remote',
                    status: 'turing_mcp_only',
                  ),
                ),
                AuditEntry(
                  auditId: 'audit_ah_4',
                  actorType: 'client',
                  action: 'session.agent_harness.cleared',
                  target: 'sess_1',
                  createdAt: DateTime.utc(2027, 1, 1, 10, 4, 0),
                  payload: const AuditPayload(state: AuditPayloadState.present),
                ),
                AuditEntry(
                  auditId: 'audit_ah_5',
                  actorType: 'client',
                  action: 'session.local_engine.set',
                  target: 'sess_1',
                  createdAt: DateTime.utc(2027, 1, 1, 10, 5, 0),
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    provider: 'ds4',
                  ),
                ),
                AuditEntry(
                  auditId: 'audit_ah_6',
                  actorType: 'client',
                  action: 'session.local_engine.cleared',
                  target: 'sess_1',
                  createdAt: DateTime.utc(2027, 1, 1, 10, 6, 0),
                  payload: const AuditPayload(state: AuditPayloadState.present),
                ),
              ],
            ),
          ];

        await pumpAudit(tester, api, size: const Size(1100, 1400));
        await tester.pumpAndSettle();

        const palette = AppPalette.dark();
        for (var i = 0; i < expectedActions.length; i++) {
          final (action, title, family, iconData, isSuccess) =
              expectedActions[i];
          final row = find.byKey(ValueKey('audit-row-$i-audit_ah_$i'));
          expect(
            find.descendant(of: row, matching: find.text(title)),
            findsOneWidget,
            reason: '$action title should render',
          );
          expect(
            find.descendant(of: row, matching: find.text(family)),
            findsOneWidget,
            reason: '$action family should render',
          );
          final icon = tester.widget<Icon>(
            find.descendant(of: row, matching: find.byIcon(iconData)),
          );
          expect(
            icon.color,
            isSuccess ? palette.success : palette.warning,
            reason: '$action accent color',
          );
        }

        // Expand agent_harness.created and confirm harness-specific payload labels.
        await tapVisible(tester, find.text('Agent harness created'));
        expect(find.text('Harness vendor'), findsOneWidget);
        expect(find.text('Host profile'), findsOneWidget);
        expect(find.text('Governance mode'), findsOneWidget);
        expect(find.text('claude'), findsOneWidget);
        expect(find.text('claude-local'), findsWidgets);
        expect(find.text('turing_mcp_only'), findsOneWidget);

        // Expand session.local_engine.set and confirm the payload field uses
        // the dedicated "Local engine" label rather than generic "Provider".
        final localEngineRow = find.byKey(const ValueKey('audit-row-5-audit_ah_5'));
        expect(
          find.descendant(of: localEngineRow, matching: find.text('Local engine')),
          findsOneWidget,
        );
        await tapVisible(tester, find.text('Conversation local engine set'));
        expect(
          find.descendant(of: localEngineRow, matching: find.text('Local engine')),
          findsNWidgets(2),
        );
        expect(
          find.descendant(of: localEngineRow, matching: find.text('Provider')),
          findsNothing,
        );
        expect(
          find.descendant(of: localEngineRow, matching: find.text('ds4')),
          findsNWidgets(2),
        );

        // Confirm all 7 actions appear in the action filter picker and select one.
        await tapVisible(
          tester,
          find.byKey(const ValueKey('audit-action-picker')),
        );
        final menuScrollable = find.descendant(
          of: find.byType(SingleChildScrollView).last,
          matching: find.byType(Scrollable),
        );
        for (final (action, title, _, _, _) in expectedActions) {
          await tester.scrollUntilVisible(
            find.text(action).last,
            300,
            scrollable: menuScrollable,
          );
          expect(
            find.text(action),
            findsWidgets,
            reason: '$action should be listed in action filter picker',
          );
          expect(
            find.text(title),
            findsWidgets,
            reason: '$title should be listed in action filter picker',
          );
        }
        await tapVisible(tester, find.text('session.local_engine.set').last);
        expect(api.calls.last.action, 'session.local_engine.set');
      },
    );

    testWidgets(
      'colors inbound_mcp.tool.called success only for ok and danger for every failure status',
      (tester) async {
        const statuses = [
          ('ok', true),
          ('invalid_params', false),
          ('tool_error', false),
          ('invalid_request', false),
          ('verification_failed', false),
        ];
        final api = _FakeAuditApi()
          ..pages = [
            AuditEntryPage(
              entries: [
                for (var i = 0; i < statuses.length; i++)
                  AuditEntry(
                    auditId: 'audit_tool_$i',
                    actorType: 'mcp',
                    action: 'inbound_mcp.tool.called',
                    createdAt: DateTime.utc(2026, 12, 30, 12, i, 0),
                    payload: AuditPayload(
                      state: AuditPayloadState.present,
                      toolName: 'turing.tool.$i',
                      status: statuses[i].$1,
                    ),
                  ),
              ],
            ),
          ];

        await pumpAudit(tester, api, size: const Size(1000, 1000));
        await tester.pumpAndSettle();

        const palette = AppPalette.dark();
        for (var i = 0; i < statuses.length; i++) {
          final row = find.byKey(ValueKey('audit-row-$i-audit_tool_$i'));
          final icon = tester.widget<Icon>(
            find.descendant(
              of: row,
              matching: find.byIcon(Icons.cable_outlined),
            ),
          );
          expect(
            icon.color,
            statuses[i].$2 ? palette.success : palette.danger,
            reason: 'status=${statuses[i].$1}',
          );
        }
      },
    );

    testWidgets('omits decision comment row when approval.approved has no human rationale', (
      tester,
    ) async {
      final api = _FakeAuditApi()
        ..pages = [
          AuditEntryPage(
            entries: [
              AuditEntry(
                auditId: 'audit_unattended_approved',
                actorType: 'automation',
                action: 'approval.approved',
                createdAt: DateTime.utc(2026, 11, 2, 14, 0, 0),
                payload: const AuditPayload(
                  state: AuditPayloadState.present,
                  toolName: 'files.read',
                  unattended: true,
                ),
              ),
            ],
          ),
        ];

      await pumpAudit(tester, api);
      await tester.pumpAndSettle();

      await tapVisible(tester, find.text('approval.approved'));
      expect(find.text('Unattended'), findsOneWidget);
      expect(find.text('Decision comment'), findsNothing);
      expect(find.text('No comment entered'), findsNothing);
    });
  });

  group('filtering, sorting, and cursor pagination', () {
    testWidgets('applies action, correlation ID, sort order, and clears filters', (
      tester,
    ) async {
      final api = _FakeAuditApi()
        ..pages = [
          AuditEntryPage(
            entries: [
              _entry(
                auditId: 'audit_1',
                action: 'tool.call.after',
                correlationId: 'run_1',
                actorType: 'runtime',
              ),
            ],
          ),
        ];

      await pumpAudit(tester, api);
      await tester.pumpAndSettle();

      await tester.enterText(
        find.byKey(const ValueKey('audit-filter-action')),
        '  approval.denied  ',
      );
      await tester.enterText(
        find.byKey(const ValueKey('audit-filter-correlation')),
        ' run_99 ',
      );
      await tester.tap(find.text('Apply'));
      await tester.pumpAndSettle();

      expect(api.calls.last.action, 'approval.denied');
      expect(api.calls.last.correlationId, 'run_99');
      expect(api.calls.last.cursor, isNull);

      await tester.tap(find.text('Oldest first'));
      await tester.pumpAndSettle();
      expect(api.calls.last.order, AuditOrder.ascending);

      // Filtered empty state offers Clear filters.
      api.pages = [AuditEntryPage(entries: const [])];
      await tester.tap(find.text('Refresh'));
      await tester.pumpAndSettle();
      expect(find.text('No matching audit entries'), findsOneWidget);

      await tester.tap(find.text('Clear filters').first);
      await tester.pumpAndSettle();
      expect(api.calls.last.action, isNull);
      expect(api.calls.last.correlationId, isNull);
      expect(api.calls.last.order, AuditOrder.descending);
    });

    testWidgets('clicking Filter by correlation or Filter by action filters immediately, and redacted action omits Filter by action', (
      tester,
    ) async {
      final api = _FakeAuditApi()
        ..pages = [
          AuditEntryPage(
            entries: [
              _entry(
                auditId: 'audit_1',
                action: 'tool.call.before',
                correlationId: 'run_target',
                actorType: 'runtime',
              ),
              _entry(
                auditId: 'audit_redacted',
                action: '[redacted]',
                actorType: 'system',
              ),
            ],
          ),
        ];

      await pumpAudit(tester, api);
      await tester.pumpAndSettle();

      await tapVisible(tester, find.text('[redacted]'));
      expect(find.text('Filter by action'), findsNothing);

      await tapVisible(tester, find.text('tool.call.before'));
      await tapVisible(tester, find.text('Filter by action'));
      expect(api.calls.last.action, 'tool.call.before');

      await tapVisible(
        tester,
        find.descendant(
          of: find.byKey(const ValueKey('audit-row-0-audit_1')),
          matching: find.text('tool.call.before'),
        ),
      );
      await tapVisible(tester, find.text('Filter by correlation'));
      expect(api.calls.last.correlationId, 'run_target');
    });

    testWidgets('date/time picker selects a bound, preserves bound on cancel, and clamps out-of-range dates', (
      tester,
    ) async {
      final api = _FakeAuditApi();
      await pumpAudit(
        tester,
        api,
        clock: () => DateTime.utc(2026, 11, 5, 10, 15),
      );
      await tester.pumpAndSettle();

      await tapVisible(tester, find.text('Custom'));

      // Out-of-range year (before 2020) clamps safely without asserting.
      await tester.enterText(
        find.byKey(const ValueKey('audit-time-start')),
        '2019-12-31 08:30',
      );
      final startCalendar = find.descendant(
        of: find.byKey(const ValueKey('audit-time-start')),
        matching: find.byIcon(Icons.calendar_today_outlined),
      );
      await tapVisible(tester, startCalendar);
      expect(tester.takeException(), isNull);

      // Cancel date picker: text stays untouched.
      await tester.tap(find.text('Cancel'));
      await tester.pumpAndSettle();
      expect(
        tester
            .widget<TextField>(find.byKey(const ValueKey('audit-time-start')))
            .controller!
            .text,
        '2019-12-31 08:30',
      );

      // Choose date then cancel time picker: text still stays untouched.
      await tester.enterText(
        find.byKey(const ValueKey('audit-time-start')),
        '2026-11-05 12:00',
      );
      await tapVisible(tester, startCalendar);
      await tester.tap(find.text('OK'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Cancel'));
      await tester.pumpAndSettle();
      expect(
        tester
            .widget<TextField>(find.byKey(const ValueKey('audit-time-start')))
            .controller!
            .text,
        '2026-11-05 12:00',
      );

      // Confirm both date and time picker: writes formatted UTC bound.
      await tapVisible(tester, startCalendar);
      await tester.tap(find.text('OK'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('OK'));
      await tester.pumpAndSettle();
      expect(
        tester
            .widget<TextField>(find.byKey(const ValueKey('audit-time-start')))
            .controller!
            .text,
        '2026-11-05 12:00',
      );
    });

    testWidgets('invalid custom range refuses order change without desynchronizing controls', (
      tester,
    ) async {
      final api = _FakeAuditApi();
      await pumpAudit(tester, api);
      await tester.pumpAndSettle();
      expect(api.calls, hasLength(1));

      await tapVisible(tester, find.text('Custom'));
      await tester.enterText(
        find.byKey(const ValueKey('audit-time-start')),
        '2026-11-06 00:00',
      );
      await tester.enterText(
        find.byKey(const ValueKey('audit-time-end')),
        '2026-11-05 00:00',
      );
      await tapVisible(tester, find.text('Oldest first'));

      expect(api.calls, hasLength(1));
      expect(
        find.text('Start time must be strictly before end time.'),
        findsOneWidget,
      );
      final newestPill = tester.widget<WorkspaceChoicePill>(
        find.ancestor(
          of: find.text('Newest first'),
          matching: find.byType(WorkspaceChoicePill),
        ),
      );
      final oldestPill = tester.widget<WorkspaceChoicePill>(
        find.ancestor(
          of: find.text('Oldest first'),
          matching: find.byType(WorkspaceChoicePill),
        ),
      );
      expect(newestPill.selected, isTrue);
      expect(oldestPill.selected, isFalse);
    });

    testWidgets('validates custom UTC time range before sending RPC and queries valid bounds', (
      tester,
    ) async {
      final api = _FakeAuditApi();
      await pumpAudit(tester, api);
      await tester.pumpAndSettle();
      expect(api.calls, hasLength(1));

      await tapVisible(tester, find.text('Custom'));
      await tester.enterText(
        find.byKey(const ValueKey('audit-time-start')),
        'not-a-date',
      );
      await tapVisible(tester, find.text('Apply'));
      expect(
        find.text('Use YYYY-MM-DD or YYYY-MM-DD HH:MM (UTC).'),
        findsOneWidget,
      );
      expect(api.calls, hasLength(1));

      await tester.enterText(
        find.byKey(const ValueKey('audit-time-start')),
        '2026-11-05 12:00',
      );
      await tester.enterText(
        find.byKey(const ValueKey('audit-time-end')),
        '2026-11-05 12:00',
      );
      await tapVisible(tester, find.text('Apply'));
      expect(
        find.text('Start time must be strictly before end time.'),
        findsOneWidget,
      );
      expect(api.calls, hasLength(1));

      await tester.enterText(
        find.byKey(const ValueKey('audit-time-end')),
        '2026-11-06 00:00',
      );
      await tapVisible(tester, find.text('Apply'));
      expect(api.calls, hasLength(2));
      expect(api.calls.last.createdAtStart, DateTime.utc(2026, 11, 5, 12, 0));
      expect(api.calls.last.createdAtEnd, DateTime.utc(2026, 11, 6, 0, 0));
    });

    testWidgets('quick-picks a known action from the action dropdown menu', (
      tester,
    ) async {
      final api = _FakeAuditApi();
      await pumpAudit(tester, api);
      await tester.pumpAndSettle();

      await tapVisible(tester, find.byKey(const ValueKey('audit-action-picker')));
      await tapVisible(tester, find.text('auth.failed'));

      expect(api.calls.last.action, 'auth.failed');
    });

    testWidgets('freezes relative time window across Load more pagination and recovers from load-more error', (
      tester,
    ) async {
      var now = DateTime.utc(2026, 11, 10, 12, 0, 0);
      final api = _FakeAuditApi()
        ..pages = [
          AuditEntryPage(
            entries: [
              _entry(
                auditId: 'audit_initial',
                action: 'tool.call.before',
                actorType: 'runtime',
              ),
            ],
          ),
        ];

      await pumpAudit(tester, api, clock: () => now);
      await tester.pumpAndSettle();

      api.pages = [
        AuditEntryPage(
          entries: [
            _entry(
              auditId: 'audit_page1',
              action: 'approval.requested',
              actorType: 'runtime',
            ),
          ],
          nextCursor: 'cursor-page-2',
        ),
      ];
      await tester.tap(find.text('Last 24h'));
      await tester.pumpAndSettle();

      final expectedStart = DateTime.utc(2026, 11, 9, 12, 0, 0);
      expect(api.calls.last.createdAtStart, expectedStart);
      expect(api.calls.last.createdAtEnd, isNull);
      expect(find.text('Load more'), findsOneWidget);

      // Advance clock before Load more: the request must keep the frozen start
      // bound so the server's cursor MAC fingerprint matches.
      now = DateTime.utc(2026, 11, 10, 12, 7, 30);

      // First Load more attempt fails: page 1 stays on screen!
      api.error = const TuringApiException(
        code: 'unavailable',
        message: 'temporary blip',
      );
      await tester.tap(find.text('Load more'));
      await tester.pumpAndSettle();

      expect(find.text('approval.requested'), findsOneWidget);
      expect(find.text('Could not load more entries'), findsOneWidget);
      expect(api.calls.last.cursor, 'cursor-page-2');
      expect(api.calls.last.createdAtStart, expectedStart);

      // Typing an unapplied draft into the action field does NOT alter the
      // frozen query sent by Load more or Refresh.
      await tester.enterText(
        find.byKey(const ValueKey('audit-filter-action')),
        'unapplied.draft',
      );

      // Retry Load more succeeds and appends page 2 under the frozen query.
      api
        ..error = null
        ..pages = [
          AuditEntryPage(
            entries: [
              _entry(
                auditId: 'audit_page2',
                action: 'approval.approved',
                actorType: 'client',
              ),
            ],
            nextCursor: null,
          ),
        ];
      await tapVisible(tester, find.text('Try again'));

      expect(find.text('approval.requested'), findsOneWidget);
      expect(find.text('approval.approved'), findsOneWidget);
      expect(find.text('Load more'), findsNothing);
      expect(api.calls.last.cursor, 'cursor-page-2');
      expect(api.calls.last.createdAtStart, expectedStart);
      expect(api.calls.last.action, isNull);

      // Refresh reruns the applied query (without adopting unapplied draft).
      await tapVisible(tester, find.text('Refresh'));
      expect(api.calls.last.action, isNull);
      expect(api.calls.last.cursor, isNull);
    });

    testWidgets('ignores stale in-flight Load more response after order changes', (
      tester,
    ) async {
      final api = _FakeAuditApi()
        ..pages = [
          AuditEntryPage(
            entries: [
              _entry(
                auditId: 'audit_p1',
                action: 'tool.call.before',
                actorType: 'runtime',
              ),
            ],
            nextCursor: 'cursor-stale',
          ),
        ];

      await pumpAudit(tester, api);
      await tester.pumpAndSettle();

      final loadMoreGate = Completer<AuditEntryPage>();
      api.nextPage = loadMoreGate;
      await tester.tap(find.text('Load more'));
      await tester.pump();

      api.pages = [
        AuditEntryPage(
          entries: [
            _entry(
              auditId: 'audit_asc',
              action: 'session.deleted',
              actorType: 'client',
            ),
          ],
        ),
      ];
      await tester.tap(find.text('Oldest first'));
      await tester.pumpAndSettle();
      expect(find.text('session.deleted'), findsOneWidget);

      loadMoreGate.complete(
        AuditEntryPage(
          entries: [
            _entry(
              auditId: 'audit_stale_more',
              action: 'auth.failed',
              actorType: 'client',
            ),
          ],
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('session.deleted'), findsOneWidget);
      expect(find.text('auth.failed'), findsNothing);
    });

    testWidgets('filters loaded entries by actor type honestly', (
      tester,
    ) async {
      final api = _FakeAuditApi()
        ..pages = [
          AuditEntryPage(
            entries: [
              _entry(
                auditId: 'audit_r',
                action: 'tool.call.before',
                actorType: 'runtime',
              ),
              _entry(
                auditId: 'audit_c',
                action: 'approval.approved',
                actorType: 'client',
              ),
            ],
            nextCursor: 'more-cursor',
          ),
        ];

      await pumpAudit(tester, api);
      await tester.pumpAndSettle();

      expect(find.text('tool.call.before'), findsOneWidget);
      expect(find.text('approval.approved'), findsOneWidget);

      await tester.tap(find.byKey(const ValueKey('audit-actor-runtime')));
      await tester.pumpAndSettle();

      expect(find.text('tool.call.before'), findsOneWidget);
      expect(find.text('approval.approved'), findsNothing);
      expect(
        find.textContaining('Actor filter applies to loaded entries only'),
        findsOneWidget,
      );

      // Selecting an actor absent from loaded entries shows specific notice
      // (mentioning load more only while nextCursor is present).
      await tapVisible(tester, find.byKey(const ValueKey('audit-actor-mcp')));

      expect(
        find.text('No loaded entries match actor "MCP client"'),
        findsOneWidget,
      );
      expect(find.textContaining('load more pages'), findsOneWidget);

      // Verify selected semantics on the active pill.
      expect(
        tester.getSemantics(find.byKey(const ValueKey('audit-actor-mcp'))),
        matchesSemantics(
          isButton: true,
          isSelected: true,
          hasSelectedState: true,
          isFocusable: true,
          hasFocusAction: true,
          hasTapAction: true,
          label: 'MCP client',
        ),
      );

      // On the last page (no nextCursor), the notice does not suggest loading more.
      api.pages = [
        AuditEntryPage(
          entries: [
            _entry(
              auditId: 'audit_last',
              action: 'tool.call.before',
              actorType: 'runtime',
            ),
          ],
          nextCursor: null,
        ),
      ];
      await tapVisible(tester, find.text('Refresh'));
      expect(find.textContaining('load more pages'), findsNothing);
      expect(
        find.text(
          'Clear the actor filter to view the other entries in this result.',
        ),
        findsOneWidget,
      );

      await tapVisible(tester, find.text('Show all actors'));
      expect(find.text('tool.call.before'), findsOneWidget);
    });

    testWidgets('ignores stale in-flight response after filters change', (
      tester,
    ) async {
      final firstGate = Completer<AuditEntryPage>();
      final api = _FakeAuditApi()..nextPage = firstGate;

      await pumpAudit(tester, api);
      await tester.pump();

      api
        ..nextPage = null
        ..pages = [
          AuditEntryPage(
            entries: [
              _entry(
                auditId: 'audit_fresh',
                action: 'session.deleted',
                actorType: 'client',
              ),
            ],
          ),
        ];

      await tester.tap(find.text('Oldest first'));
      await tester.pumpAndSettle();
      expect(find.text('session.deleted'), findsOneWidget);

      // Complete the stale request afterward: fresh results stay on screen.
      firstGate.complete(
        AuditEntryPage(
          entries: [
            _entry(
              auditId: 'audit_stale',
              action: 'auth.failed',
              actorType: 'client',
            ),
          ],
        ),
      );
      await tester.pumpAndSettle();

      expect(find.text('session.deleted'), findsOneWidget);
      expect(find.text('auth.failed'), findsNothing);
    });
  });

  group('responsive layout and themes', () {
    for (final brightness in [Brightness.dark, Brightness.light]) {
      testWidgets('fits narrow 300px viewport cleanly in $brightness mode', (
        tester,
      ) async {
        final api = _FakeAuditApi()
          ..pages = [
            AuditEntryPage(
              entries: [
                AuditEntry(
                  auditId: 'audit_narrow_1',
                  correlationId: 'run_very_long_correlation_id_1234567890',
                  actorType: 'very_long_actor_type_32_bytes_ok',
                  action: 'mcp.server.tool_policy_changed',
                  target: 'server_long_name/tool_long_name',
                  createdAt: DateTime.utc(2026, 11, 2, 14, 5, 6),
                  payload: const AuditPayload(
                    state: AuditPayloadState.scrubbed,
                  ),
                ),
                AuditEntry(
                  auditId: 'audit_narrow_denied',
                  actorType: 'client',
                  action: 'approval.denied',
                  createdAt: DateTime.utc(2026, 11, 2, 14, 0, 0),
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    toolName: 'files.delete',
                    denialReason: 'Not allowed on narrow screen',
                    denialReasonTruncated: true,
                  ),
                ),
                AuditEntry(
                  auditId: 'audit_narrow_egress',
                  actorType: 'client',
                  action: 'egress.consent.recorded',
                  createdAt: DateTime.utc(2026, 11, 2, 13, 0, 0),
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    endpointHost: 'api.github.com',
                    egressDataCategories: [
                      EgressDataCategory.conversationHistory,
                      EgressDataCategory.toolArguments,
                    ],
                  ),
                ),
              ],
              nextCursor: 'next',
            ),
          ];

        await pumpAudit(
          tester,
          api,
          size: const Size(300, 700),
          brightness: brightness,
        );
        await tester.pumpAndSettle();

        expect(tester.takeException(), isNull);
        await tapVisible(tester, find.text('Custom'));
        expect(tester.takeException(), isNull);
        await tapVisible(tester, find.text('mcp.server.tool_policy_changed'));
        expect(find.text('Payload scrubbed'), findsOneWidget);
        expect(tester.takeException(), isNull);
        await tapVisible(tester, find.text('approval.denied'));
        expect(
          find.text('Truncated to 512 bytes when recorded'),
          findsOneWidget,
        );
        expect(tester.takeException(), isNull);
        await tapVisible(tester, find.text('egress.consent.recorded'));
        expect(find.text('Conversation history'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });
    }
  });

  group('Wave 2 actors, actions, and context-accurate payload labels', () {
    testWidgets(
      'filters by channel-gateway actor chip and renders Wave 2 labels',
      (tester) async {
        final api = _FakeAuditApi()
          ..pages = [
            AuditEntryPage(
              entries: [
                _entry(
                  auditId: 'w2_ch',
                  action: 'channel.inbound.accepted',
                  actorType: 'channel-gateway',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    provider: 'slack',
                    status: 'enqueued',
                  ),
                ),
                _entry(
                  auditId: 'w2_oauth',
                  action: 'inbound_mcp.oauth.token_issued',
                  actorType: 'mcp',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    method: 'authorization_code',
                    tokenId: 'fam_1',
                    scopes: ['memory:read'],
                  ),
                ),
                _entry(
                  auditId: 'w2_a2a',
                  action: 'inbound_a2a.task.submitted',
                  actorType: 'system',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    status: 'submitted',
                  ),
                ),
                _entry(
                  auditId: 'w2_mem',
                  action: 'memory.note.superseded',
                  actorType: 'client',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    phase: 'v2',
                    status: 'superseded',
                    requestId: 'note_old',
                  ),
                ),
                _entry(
                  auditId: 'w2_mcpop',
                  action: 'mcp.operation.finished',
                  actorType: 'system',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    serverName: 'vendor',
                    toolName: 'vendor.build',
                    endpointHost: 'mcp.vendor.example',
                    status: 'completed',
                  ),
                ),
                _entry(
                  auditId: 'w2_ask',
                  action: 'team.ask',
                  actorType: 'runtime',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    serverName: 'team',
                    toolName: 'team.ask',
                    displayName: 'research',
                    status: 'queued',
                  ),
                ),
              ],
            ),
          ];

        await pumpAudit(tester, api, size: const Size(1200, 1100));
        await tester.pumpAndSettle();

        expect(find.text('Channel inbound message accepted'), findsOneWidget);
        expect(find.text('MCP OAuth token issued'), findsOneWidget);
        expect(find.text('Inbound A2A task submitted'), findsOneWidget);
        expect(find.text('Memory belief superseded'), findsOneWidget);
        expect(find.text('Remote MCP operation finished'), findsOneWidget);
        expect(find.text('Specialist brokered peer request'), findsOneWidget);

        // Expand entries and verify context-accurate labels.
        await tapVisible(tester, find.text('MCP OAuth token issued'));
        expect(find.text('OAuth grant'), findsOneWidget);
        expect(find.text('Token family'), findsOneWidget);
        expect(find.text('fam_1'), findsOneWidget);

        await tapVisible(tester, find.text('Memory belief superseded'));
        expect(find.text('Revision'), findsOneWidget);
        expect(find.text('Reference ID'), findsOneWidget);

        await tapVisible(tester, find.text('Specialist brokered peer request'));
        expect(find.text('Specialist'), findsOneWidget);
        expect(find.text('research'), findsOneWidget);

        // Filter by the channel-gateway actor chip.
        await tapVisible(
          tester,
          find.byKey(const ValueKey('audit-actor-channel-gateway')),
        );
        expect(find.text('Channel inbound message accepted'), findsOneWidget);
        expect(find.text('MCP OAuth token issued'), findsNothing);
        expect(find.text('Specialist brokered peer request'), findsNothing);

        await tapVisible(tester, find.text('Channel inbound message accepted'));
        expect(find.text('Platform'), findsOneWidget);
        expect(find.text('slack'), findsNWidgets(2));
      },
    );

    testWidgets(
      'renders Wave 2 icons, mcp.operation.finished accents, and inbound_a2a.denied required scope label',
      (tester) async {
        final api = _FakeAuditApi()
          ..pages = [
            AuditEntryPage(
              entries: [
                _entry(
                  auditId: 'ic_oauth',
                  action: 'inbound_mcp.oauth.token_issued',
                  actorType: 'mcp',
                ),
                _entry(
                  auditId: 'ic_a2a_deny',
                  action: 'inbound_a2a.denied',
                  actorType: 'system',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    reason: 'missing_scope',
                    scopes: ['tasks:submit'],
                  ),
                ),
                _entry(
                  auditId: 'ic_ch',
                  action: 'channel.delivery.sent',
                  actorType: 'channel-gateway',
                ),
                _entry(
                  auditId: 'ic_team',
                  action: 'team.ask',
                  actorType: 'runtime',
                ),
                _entry(
                  auditId: 'ic_skill',
                  action: 'skill.import.staged',
                  actorType: 'client',
                ),
                _entry(
                  auditId: 'ic_cfg',
                  action: 'server.settings.updated',
                  actorType: 'client',
                ),
                _entry(
                  auditId: 'op_ok',
                  action: 'mcp.operation.finished',
                  actorType: 'system',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    status: 'completed',
                  ),
                ),
                _entry(
                  auditId: 'op_cxl',
                  action: 'mcp.operation.finished',
                  actorType: 'system',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    status: 'cancelled',
                  ),
                ),
                _entry(
                  auditId: 'op_fail',
                  action: 'mcp.operation.finished',
                  actorType: 'system',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    status: 'failed',
                  ),
                ),
                _entry(
                  auditId: 'op_unk',
                  action: 'mcp.operation.finished',
                  actorType: 'system',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    status: 'unknown_outcome',
                  ),
                ),
              ],
            ),
          ];

        await pumpAudit(tester, api, size: const Size(1200, 1400));
        await tester.pumpAndSettle();

        final palette = AppColors.of(tester.element(find.byType(AuditPage)));

        Icon iconInRow(String rowKey) => tester.widget<Icon>(
          find.descendant(
            of: find.byKey(ValueKey(rowKey)),
            matching: find.byType(Icon),
          ).first,
        );

        expect(iconInRow('audit-row-0-ic_oauth').icon, Icons.vpn_key_outlined);
        expect(iconInRow('audit-row-0-ic_oauth').color, palette.success);
        expect(
          iconInRow('audit-row-1-ic_a2a_deny').icon,
          Icons.swap_horiz_outlined,
        );
        expect(iconInRow('audit-row-1-ic_a2a_deny').color, palette.danger);
        expect(iconInRow('audit-row-2-ic_ch').icon, Icons.chat_bubble_outline);
        expect(iconInRow('audit-row-2-ic_ch').color, palette.success);
        expect(iconInRow('audit-row-3-ic_team').icon, Icons.groups_outlined);
        expect(iconInRow('audit-row-3-ic_team').color, palette.success);
        expect(
          iconInRow('audit-row-4-ic_skill').icon,
          Icons.auto_awesome_outlined,
        );
        expect(iconInRow('audit-row-5-ic_cfg').icon, Icons.tune_outlined);
        expect(iconInRow('audit-row-5-ic_cfg').color, palette.warning);

        expect(iconInRow('audit-row-6-op_ok').icon, Icons.sync_alt_outlined);
        expect(iconInRow('audit-row-6-op_ok').color, palette.success);
        expect(iconInRow('audit-row-7-op_cxl').color, palette.warning);
        expect(iconInRow('audit-row-8-op_fail').color, palette.danger);
        expect(iconInRow('audit-row-9-op_unk').color, palette.danger);

        await tapVisible(tester, find.text('Inbound A2A request denied'));
        expect(find.text('Required scope'), findsOneWidget);
        expect(find.text('tasks:submit'), findsOneWidget);
      },
    );
  });

  group('Wave 3 MCPP-007 elicitation and PRO-001 watch audit entries', () {
    testWidgets(
      'renders mcp.elicitation.* and watch.* labels, icons, accents, and context-accurate payload fields',
      (tester) async {
        final api = _FakeAuditApi()
          ..pages = [
            AuditEntryPage(
              entries: [
                _entry(
                  auditId: 'el_req',
                  action: 'mcp.elicitation.requested',
                  actorType: 'system',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    serverName: 'forms-server',
                    toolName: 'forms.search',
                    endpointHost: 'mcp.forms.example',
                    method: 'deferred_task',
                    phase: 'round 1',
                    requestId: 'mcpop_1',
                    scopes: ['environment', 'region'],
                  ),
                ),
                _entry(
                  auditId: 'el_sub',
                  action: 'mcp.elicitation.submitted',
                  actorType: 'client',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    serverName: 'forms-server',
                    toolName: 'forms.search',
                    endpointHost: 'mcp.forms.example',
                    method: 'deferred_task',
                    phase: 'round 2',
                    status: 'accept',
                    requestId: 'mcpop_1',
                    scopes: ['environment'],
                  ),
                ),
                _entry(
                  auditId: 'el_dec',
                  action: 'mcp.elicitation.declined',
                  actorType: 'client',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    serverName: 'forms-server',
                    toolName: 'forms.search',
                    method: 'inline_mrtr',
                    phase: 'round 1',
                    status: 'decline',
                  ),
                ),
                _entry(
                  auditId: 'el_ref',
                  action: 'mcp.elicitation.refused',
                  actorType: 'system',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    serverName: 'forms-server',
                    toolName: 'forms.search',
                    phase: 'round 3',
                    reason: 'sensitive_field_refused',
                  ),
                ),
                _entry(
                  auditId: 'wt_cr',
                  action: 'watch.created',
                  actorType: 'client',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    phase: 'listed',
                  ),
                ),
                _entry(
                  auditId: 'wt_en',
                  action: 'watch.enabled',
                  actorType: 'client',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    requestId: 'conn_gh_1',
                    endpointHost: 'https://api.github.com',
                    status: 'enabled',
                  ),
                ),
                _entry(
                  auditId: 'wt_auto',
                  action: 'watch.auto.enabled',
                  actorType: 'client',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    status: 'auto',
                    phase: 'acknowledged',
                  ),
                ),
                _entry(
                  auditId: 'wt_susp',
                  action: 'watch.suspended',
                  actorType: 'system',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    reason: 'auth_failed',
                  ),
                ),
                _entry(
                  auditId: 'wt_acc',
                  action: 'watch.proposal.accepted',
                  actorType: 'client',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    displayName: 'wat_1',
                    automationId: 'auto_1',
                    requestId: 'wevt_1',
                  ),
                ),
                _entry(
                  auditId: 'wt_det',
                  action: 'watch.thread.detached',
                  actorType: 'client',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    displayName: 'wat_1',
                    requestId: 'wthr_1',
                  ),
                ),
              ],
            ),
          ];

        await pumpAudit(tester, api, size: const Size(1200, 1500));
        await tester.pumpAndSettle();

        final palette = AppColors.of(tester.element(find.byType(AuditPage)));
        Icon iconInRow(String rowKey) => tester.widget<Icon>(
          find.descendant(
            of: find.byKey(ValueKey(rowKey)),
            matching: find.byType(Icon),
          ).first,
        );

        expect(find.text('MCP form input requested'), findsOneWidget);
        expect(find.text('MCP form input submitted'), findsOneWidget);
        expect(find.text('MCP form input declined'), findsOneWidget);
        expect(find.text('MCP form input refused'), findsOneWidget);
        expect(find.text('MCP elicitation'), findsNWidgets(4));

        expect(find.text('Watch created'), findsOneWidget);
        expect(find.text('Watch enabled'), findsOneWidget);
        expect(find.text('Watch auto mode enabled'), findsOneWidget);
        expect(find.text('Watch suspended'), findsOneWidget);
        expect(find.text('Watch proposal accepted'), findsOneWidget);
        expect(find.text('Watch thread detached'), findsOneWidget);
        expect(find.text('Proactive watch'), findsNWidgets(6));

        expect(
          iconInRow('audit-row-0-el_req').icon,
          Icons.assignment_outlined,
        );
        expect(iconInRow('audit-row-0-el_req').color, palette.warning);
        expect(iconInRow('audit-row-1-el_sub').color, palette.success);
        expect(iconInRow('audit-row-2-el_dec').color, palette.warning);
        expect(iconInRow('audit-row-3-el_ref').color, palette.danger);

        expect(
          iconInRow('audit-row-4-wt_cr').icon,
          Icons.visibility_outlined,
        );
        expect(iconInRow('audit-row-4-wt_cr').color, palette.success);
        expect(iconInRow('audit-row-5-wt_en').color, palette.success);
        expect(iconInRow('audit-row-6-wt_auto').color, palette.warning);
        expect(iconInRow('audit-row-7-wt_susp').color, palette.danger);
        expect(iconInRow('audit-row-8-wt_acc').color, palette.success);
        expect(iconInRow('audit-row-9-wt_det').color, palette.warning);

        // Expand entries and verify context-accurate labels.
        await tapVisible(tester, find.text('MCP form input requested'));
        expect(find.text('Elicitation mode'), findsOneWidget);
        expect(find.text('Round'), findsOneWidget);
        expect(find.text('Operation ID'), findsOneWidget);
        expect(find.text('Requested fields'), findsOneWidget);
        expect(find.text('environment'), findsOneWidget);

        await tapVisible(tester, find.text('MCP form input submitted'));
        expect(find.text('Answered fields'), findsOneWidget);

        await tapVisible(tester, find.text('MCP form input refused'));
        expect(find.text('Reason'), findsOneWidget);
        expect(find.text('sensitive_field_refused'), findsOneWidget);

        await tapVisible(tester, find.text('Watch created'));
        expect(find.text('Actor scope'), findsOneWidget);

        await tapVisible(tester, find.text('Watch enabled'));
        expect(find.text('Connection ID'), findsOneWidget);
        expect(find.text('Destination'), findsOneWidget);

        await tapVisible(tester, find.text('Watch auto mode enabled'));
        expect(find.text('Auto consent'), findsOneWidget);

        await tapVisible(tester, find.text('Watch suspended'));
        expect(find.text('Suspension cause'), findsOneWidget);

        await tapVisible(tester, find.text('Watch proposal accepted'));
        expect(find.text('Watch ID'), findsOneWidget);
        expect(find.text('Watch event ID'), findsOneWidget);
        expect(find.text('Automation ID'), findsOneWidget);

        await tapVisible(tester, find.text('Watch thread detached'));
        expect(find.text('Watch thread ID'), findsOneWidget);
      },
    );

    testWidgets(
      'renders the remaining 8 watch.* actions and quick-picks elicitation and watch actions from the filter menu',
      (tester) async {
        final api = _FakeAuditApi()
          ..pages = [
            AuditEntryPage(
              entries: [
                _entry(
                  auditId: 'wt_upd',
                  action: 'watch.updated',
                  actorType: 'client',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    phase: 'anyone',
                  ),
                ),
                _entry(
                  auditId: 'wt_dis',
                  action: 'watch.disabled',
                  actorType: 'client',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    requestId: 'conn_gh_2',
                    endpointHost: 'https://api.github.com',
                    status: 'disabled',
                  ),
                ),
                _entry(
                  auditId: 'wt_mode',
                  action: 'watch.mode.changed',
                  actorType: 'client',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    status: 'observe',
                  ),
                ),
                _entry(
                  auditId: 'wt_res',
                  action: 'watch.resumed',
                  actorType: 'client',
                  payload: const AuditPayload(state: AuditPayloadState.present),
                ),
                _entry(
                  auditId: 'wt_del',
                  action: 'watch.deleted',
                  actorType: 'client',
                  payload: const AuditPayload(state: AuditPayloadState.present),
                ),
                _entry(
                  auditId: 'wt_pd',
                  action: 'watch.proposal.dismissed',
                  actorType: 'client',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    displayName: 'wat_2',
                  ),
                ),
                _entry(
                  auditId: 'wt_rw',
                  action: 'watch.thread.rewatched',
                  actorType: 'client',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    displayName: 'wat_2',
                  ),
                ),
                _entry(
                  auditId: 'wt_full',
                  action: 'watch.thread.session_full',
                  actorType: 'automation',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    displayName: 'wat_2',
                    reason: 'thread_session_full',
                  ),
                ),
              ],
            ),
          ];

        await pumpAudit(tester, api, size: const Size(1200, 1400));
        await tester.pumpAndSettle();

        final palette = AppColors.of(tester.element(find.byType(AuditPage)));
        Icon iconInRow(String rowKey) => tester.widget<Icon>(
          find.descendant(
            of: find.byKey(ValueKey(rowKey)),
            matching: find.byType(Icon),
          ).first,
        );

        expect(iconInRow('audit-row-0-wt_upd').icon, Icons.visibility_outlined);
        expect(iconInRow('audit-row-0-wt_upd').color, palette.success);
        expect(iconInRow('audit-row-1-wt_dis').color, palette.warning);
        expect(iconInRow('audit-row-2-wt_mode').color, palette.success);
        expect(iconInRow('audit-row-3-wt_res').color, palette.success);
        expect(iconInRow('audit-row-4-wt_del').color, palette.warning);
        expect(iconInRow('audit-row-5-wt_pd').color, palette.warning);
        expect(iconInRow('audit-row-6-wt_rw').color, palette.success);
        expect(iconInRow('audit-row-7-wt_full').color, palette.warning);

        await tapVisible(tester, find.text('Watch updated'));
        expect(find.text('Actor scope'), findsOneWidget);

        await tapVisible(tester, find.text('Watch disabled'));
        expect(find.text('Connection ID'), findsOneWidget);
        expect(find.text('Destination'), findsOneWidget);

        await tapVisible(tester, find.text('Watch mode changed'));
        expect(find.text('Auto consent'), findsNothing);
        expect(find.text('observe'), findsOneWidget);

        await tapVisible(tester, find.text('Watch thread reached run limit'));
        expect(find.text('Watch ID'), findsOneWidget);
        expect(find.text('Reason'), findsOneWidget);

        // Quick-pick mcp.elicitation.requested and watch.suspended from menu.
        await tapVisible(tester, find.byKey(const ValueKey('audit-action-picker')));
        await tapVisible(tester, find.text('mcp.elicitation.requested').last);
        expect(api.calls.last.action, 'mcp.elicitation.requested');

        await tapVisible(tester, find.byKey(const ValueKey('audit-action-picker')));
        await tapVisible(tester, find.text('watch.suspended').last);
        expect(api.calls.last.action, 'watch.suspended');
      },
    );
  });

  group('Wave 4 blind_relay.* and session.summary.* audit entries', () {
    testWidgets(
      'renders blind_relay.* and session.summary.* labels, families, icons, accents, payload labels, and filter quick-picks',
      (tester) async {
        final api = _FakeAuditApi()
          ..pages = [
            AuditEntryPage(
              entries: [
                _entry(
                  auditId: 'br_conn',
                  action: 'blind_relay.connected',
                  actorType: 'system',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    endpointHost: 'relay.example.com',
                    status: 'connected',
                  ),
                ),
                _entry(
                  auditId: 'br_out',
                  action: 'blind_relay.outage',
                  actorType: 'system',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    endpointHost: 'relay.example.com',
                    status: 'outage',
                    reason: 'transport_error',
                  ),
                ),
                _entry(
                  auditId: 'br_rej',
                  action: 'blind_relay.envelope.rejected',
                  actorType: 'system',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    method: 'mcp',
                    status: 'rejected',
                    reason: 'route_not_allowed',
                  ),
                ),
                _entry(
                  auditId: 'br_rej_env',
                  action: 'blind_relay.envelope.rejected',
                  actorType: 'system',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    method: 'envelope',
                    status: 'rejected',
                    reason: 'signature_invalid',
                  ),
                ),
                _entry(
                  auditId: 'br_rev',
                  action: 'blind_relay.peer.revoked',
                  actorType: 'system',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    status: 'revoked',
                    reason: 'owner_revoked',
                  ),
                ),
                _entry(
                  auditId: 'sum_saved',
                  action: 'session.summary.saved',
                  actorType: 'runtime',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    provider: 'ollama',
                    requestId: 'sum_01',
                    status: 'saved',
                  ),
                ),
                _entry(
                  auditId: 'sum_inv',
                  action: 'session.summary.invalidated',
                  actorType: 'client',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    reason: 'message_deleted',
                    status: 'invalidated',
                  ),
                ),
              ],
            ),
          ];

        await pumpAudit(tester, api, size: const Size(1200, 1400));
        await tester.pumpAndSettle();

        final palette = AppColors.of(tester.element(find.byType(AuditPage)));
        Icon iconInRow(String rowKey) => tester.widget<Icon>(
          find
              .descendant(
                of: find.byKey(ValueKey(rowKey)),
                matching: find.byType(Icon),
              )
              .first,
        );

        expect(find.text('Blind relay connected'), findsOneWidget);
        expect(find.text('Blind relay outage'), findsOneWidget);
        expect(find.text('Blind relay envelope rejected'), findsNWidgets(2));
        expect(find.text('Blind relay peer revoked'), findsOneWidget);
        expect(find.text('Blind relay'), findsNWidgets(5));

        expect(find.text('Session summary saved'), findsOneWidget);
        expect(find.text('Session summary invalidated'), findsOneWidget);
        expect(find.text('Session summary'), findsNWidgets(2));

        expect(iconInRow('audit-row-0-br_conn').icon, Icons.vpn_lock_outlined);
        expect(iconInRow('audit-row-0-br_conn').color, palette.success);
        expect(iconInRow('audit-row-1-br_out').icon, Icons.vpn_lock_outlined);
        expect(iconInRow('audit-row-1-br_out').color, palette.danger);
        expect(iconInRow('audit-row-2-br_rej').icon, Icons.vpn_lock_outlined);
        expect(iconInRow('audit-row-2-br_rej').color, palette.danger);
        expect(
          iconInRow('audit-row-3-br_rej_env').icon,
          Icons.vpn_lock_outlined,
        );
        expect(iconInRow('audit-row-3-br_rej_env').color, palette.danger);
        expect(iconInRow('audit-row-4-br_rev').icon, Icons.vpn_lock_outlined);
        expect(iconInRow('audit-row-4-br_rev').color, palette.warning);

        expect(
          iconInRow('audit-row-5-sum_saved').icon,
          Icons.summarize_outlined,
        );
        expect(iconInRow('audit-row-5-sum_saved').color, palette.success);
        expect(iconInRow('audit-row-6-sum_inv').icon, Icons.summarize_outlined);
        expect(iconInRow('audit-row-6-sum_inv').color, palette.warning);

        // Expand entries and verify context-accurate redacted payload field labels.
        await tapVisible(tester, find.text('Blind relay outage'));
        final brOutRow = find.byKey(const ValueKey('audit-row-1-br_out'));
        expect(
          find.descendant(of: brOutRow, matching: find.text('Relay host')),
          findsOneWidget,
        );
        expect(
          find.descendant(of: brOutRow, matching: find.text('Reason')),
          findsOneWidget,
        );
        expect(
          find.descendant(of: brOutRow, matching: find.text('transport_error')),
          findsOneWidget,
        );

        final brRejRow = find.byKey(const ValueKey('audit-row-2-br_rej'));
        await tapVisible(tester, brRejRow);
        expect(
          find.descendant(
            of: brRejRow,
            matching: find.text('Relay stage or target'),
          ),
          findsOneWidget,
        );
        expect(
          find.descendant(
            of: brRejRow,
            matching: find.text('route_not_allowed'),
          ),
          findsOneWidget,
        );

        final brRejEnvRow = find.byKey(
          const ValueKey('audit-row-3-br_rej_env'),
        );
        await tapVisible(tester, brRejEnvRow);
        expect(
          find.descendant(
            of: brRejEnvRow,
            matching: find.text('Relay stage or target'),
          ),
          findsOneWidget,
        );
        expect(
          find.descendant(
            of: brRejEnvRow,
            matching: find.text('signature_invalid'),
          ),
          findsOneWidget,
        );

        await tapVisible(tester, find.text('Blind relay peer revoked'));
        final brRevRow = find.byKey(const ValueKey('audit-row-4-br_rev'));
        expect(
          find.descendant(of: brRevRow, matching: find.text('Reason')),
          findsOneWidget,
        );
        // Appears in both the collapsed summary hint and the expanded detail row.
        expect(
          find.descendant(of: brRevRow, matching: find.text('owner_revoked')),
          findsNWidgets(2),
        );

        await tapVisible(tester, find.text('Session summary saved'));
        final sumSavedRow = find.byKey(const ValueKey('audit-row-5-sum_saved'));
        expect(
          find.descendant(
            of: sumSavedRow,
            matching: find.text('Summary provider'),
          ),
          findsOneWidget,
        );
        expect(
          find.descendant(of: sumSavedRow, matching: find.text('Summary ID')),
          findsOneWidget,
        );
        expect(
          find.descendant(of: sumSavedRow, matching: find.text('sum_01')),
          findsOneWidget,
        );

        await tapVisible(tester, find.text('Session summary invalidated'));
        final sumInvRow = find.byKey(const ValueKey('audit-row-6-sum_inv'));
        expect(
          find.descendant(of: sumInvRow, matching: find.text('Reason')),
          findsOneWidget,
        );
        expect(
          find.descendant(
            of: sumInvRow,
            matching: find.text('message_deleted'),
          ),
          findsNWidgets(2),
        );
        expect(find.text('Policy reason'), findsNothing);

        // Quick-pick blind_relay.outage and session.summary.saved from the filter menu.
        await tapVisible(
          tester,
          find.byKey(const ValueKey('audit-action-picker')),
        );
        await tapVisible(tester, find.text('blind_relay.outage').last);
        expect(api.calls.last.action, 'blind_relay.outage');

        await tapVisible(
          tester,
          find.byKey(const ValueKey('audit-action-picker')),
        );
        await tapVisible(tester, find.text('session.summary.saved').last);
        expect(api.calls.last.action, 'session.summary.saved');
      },
    );
  });

  group(
    'Wave 6 xtool.*, skill.proposal.*, retention.*, database.*, voice.*, attachment.*, reminder.*, oauth, and local_import.* audit entries',
    () {
      testWidgets(
        'renders Wave 6 labels, families, icons, accents, context-accurate payload fields, and filter quick-picks',
        (tester) async {
          final api = _FakeAuditApi()
            ..pages = [
              AuditEntryPage(
                entries: [
                  _entry(
                    auditId: 'xt_prop',
                    action: 'xtool.candidate.proposed',
                    actorType: 'runtime',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      toolName: 'xtools.csv_sum',
                      provider: 'python3',
                      status: 'pending_review',
                    ),
                  ),
                  _entry(
                    auditId: 'xt_ok',
                    action: 'xtool.executed',
                    actorType: 'runtime',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      toolName: 'xtools.csv_sum',
                      provider: 'python3',
                      status: 'succeeded',
                      durationMs: 42,
                    ),
                  ),
                  _entry(
                    auditId: 'xt_cxl',
                    action: 'xtool.executed',
                    actorType: 'runtime',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      toolName: 'xtools.csv_sum',
                      provider: 'python3',
                      status: 'cancelled',
                    ),
                  ),
                  _entry(
                    auditId: 'xt_to',
                    action: 'xtool.executed',
                    actorType: 'runtime',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      toolName: 'xtools.csv_sum',
                      provider: 'python3',
                      status: 'timed_out',
                    ),
                  ),
                  _entry(
                    auditId: 'sk_prop',
                    action: 'skill.proposal.created',
                    actorType: 'runtime',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      displayName: 'engineering/pr-review',
                      phase: 'candidate',
                      requestId: 'sklprop_9',
                    ),
                  ),
                  _entry(
                    auditId: 'mcp_cat',
                    action: 'mcp.catalog.imported',
                    actorType: 'client',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      serverName: 'github-remote',
                      displayName: 'mcp:official/github-remote',
                      mcpServerTier: 'remote_url',
                    ),
                  ),
                  _entry(
                    auditId: 'ret_sw',
                    action: 'retention.sweep.completed',
                    actorType: 'system',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      status: 'completed',
                      reason: 'events=3 audit=1',
                      durationMs: 14,
                    ),
                  ),
                  _entry(
                    auditId: 'db_mig',
                    action: 'database.encryption.migrated',
                    actorType: 'client',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      phase: 'encrypt',
                      status: 'completed',
                      reason: 'tables=10 rows=25',
                    ),
                  ),
                  _entry(
                    auditId: 'db_ret',
                    action: 'database.retired',
                    actorType: 'client',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      phase: 'retire',
                      status: 'retired',
                    ),
                  ),
                  _entry(
                    auditId: 'v_stt',
                    action: 'voice.transcribed',
                    actorType: 'client',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      method: 'audio/wav',
                      status: 'staged',
                      durationMs: 210,
                    ),
                  ),
                  _entry(
                    auditId: 'att_up',
                    action: 'attachment.uploaded',
                    actorType: 'client',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      phase: 'image',
                      method: 'image/png',
                      status: 'session',
                    ),
                  ),
                  _entry(
                    auditId: 'rem_cr',
                    action: 'reminder.created',
                    actorType: 'client',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      phase: 'America/Los_Angeles',
                      status: 'channel_targeted',
                    ),
                  ),
                  _entry(
                    auditId: 'oauth_st',
                    action: 'integration.oauth.auth_started',
                    actorType: 'client',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      provider: 'microsoft_365',
                      requestId: 'oauthcli_7',
                      status: 'initial_consent',
                    ),
                  ),
                  _entry(
                    auditId: 'imp_cm',
                    action: 'local_import.committed',
                    actorType: 'client',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      method: 'chatgpt',
                    ),
                  ),
                ],
              ),
            ];

          await pumpAudit(tester, api, size: const Size(1200, 1800));
          await tester.pumpAndSettle();

          final palette = AppColors.of(tester.element(find.byType(AuditPage)));
          Icon iconInRow(String rowKey) => tester.widget<Icon>(
            find
                .descendant(
                  of: find.byKey(ValueKey(rowKey)),
                  matching: find.byType(Icon),
                )
                .first,
          );

          expect(find.text('Custom tool candidate proposed'), findsOneWidget);
          expect(find.text('Custom tool executed'), findsNWidgets(3));
          expect(find.text('Skill proposal created'), findsOneWidget);
          expect(find.text('Curated MCP server imported'), findsOneWidget);
          expect(find.text('Retention sweep completed'), findsOneWidget);
          expect(find.text('Database encryption migrated'), findsOneWidget);
          expect(
            find.text('Database cryptographically retired'),
            findsOneWidget,
          );
          expect(find.text('Local audio transcribed'), findsOneWidget);
          expect(find.text('Attachment uploaded'), findsOneWidget);
          expect(find.text('Reminder created'), findsOneWidget);
          expect(find.text('Integration OAuth started'), findsOneWidget);
          expect(find.text('Local memory import committed'), findsOneWidget);

          expect(iconInRow('audit-row-0-xt_prop').icon, Icons.terminal_outlined);
          expect(iconInRow('audit-row-0-xt_prop').color, palette.warning);
          expect(iconInRow('audit-row-1-xt_ok').color, palette.success);
          expect(iconInRow('audit-row-2-xt_cxl').color, palette.warning);
          expect(iconInRow('audit-row-3-xt_to').color, palette.danger);
          expect(
            iconInRow('audit-row-6-ret_sw').icon,
            Icons.auto_delete_outlined,
          );
          expect(iconInRow('audit-row-6-ret_sw').color, palette.success);
          expect(
            iconInRow('audit-row-7-db_mig').icon,
            Icons.enhanced_encryption_outlined,
          );
          expect(iconInRow('audit-row-7-db_mig').color, palette.success);
          expect(iconInRow('audit-row-8-db_ret').color, palette.danger);
          expect(
            iconInRow('audit-row-9-v_stt').icon,
            Icons.graphic_eq_outlined,
          );
          expect(iconInRow('audit-row-9-v_stt').color, palette.success);
          expect(
            iconInRow('audit-row-10-att_up').icon,
            Icons.attach_file_outlined,
          );
          expect(
            iconInRow('audit-row-11-rem_cr').icon,
            Icons.notifications_outlined,
          );
          expect(
            iconInRow('audit-row-13-imp_cm').icon,
            Icons.upload_file_outlined,
          );

          // Expand rows to verify context-accurate redacted payload field labels.
          await tapVisible(tester, find.byKey(const ValueKey('audit-row-1-xt_ok')));
          final xtRow = find.byKey(const ValueKey('audit-row-1-xt_ok'));
          expect(
            find.descendant(of: xtRow, matching: find.text('Tool runtime')),
            findsOneWidget,
          );
          expect(
            find.descendant(of: xtRow, matching: find.text('python3')),
            findsOneWidget,
          );

          await tapVisible(tester, find.byKey(const ValueKey('audit-row-4-sk_prop')));
          final skRow = find.byKey(const ValueKey('audit-row-4-sk_prop'));
          expect(
            find.descendant(of: skRow, matching: find.text('Proposal kind')),
            findsOneWidget,
          );
          expect(
            find.descendant(of: skRow, matching: find.text('Proposal ID')),
            findsOneWidget,
          );

          await tapVisible(tester, find.byKey(const ValueKey('audit-row-5-mcp_cat')));
          final catRow = find.byKey(const ValueKey('audit-row-5-mcp_cat'));
          expect(
            find.descendant(of: catRow, matching: find.text('Catalog entry')),
            findsOneWidget,
          );

          await tapVisible(tester, find.byKey(const ValueKey('audit-row-6-ret_sw')));
          final retRow = find.byKey(const ValueKey('audit-row-6-ret_sw'));
          expect(
            find.descendant(of: retRow, matching: find.text('Sweep summary')),
            findsOneWidget,
          );

          await tapVisible(tester, find.byKey(const ValueKey('audit-row-7-db_mig')));
          final dbRow = find.byKey(const ValueKey('audit-row-7-db_mig'));
          expect(
            find.descendant(of: dbRow, matching: find.text('Operation')),
            findsOneWidget,
          );

          await tapVisible(tester, find.byKey(const ValueKey('audit-row-9-v_stt')));
          final voiceRow = find.byKey(const ValueKey('audit-row-9-v_stt'));
          expect(
            find.descendant(of: voiceRow, matching: find.text('MIME type')),
            findsOneWidget,
          );

          await tapVisible(tester, find.byKey(const ValueKey('audit-row-10-att_up')));
          final attRow = find.byKey(const ValueKey('audit-row-10-att_up'));
          expect(
            find.descendant(of: attRow, matching: find.text('Attachment kind')),
            findsOneWidget,
          );
          expect(
            find.descendant(of: attRow, matching: find.text('Retention')),
            findsOneWidget,
          );

          await tapVisible(tester, find.byKey(const ValueKey('audit-row-11-rem_cr')));
          final remRow = find.byKey(const ValueKey('audit-row-11-rem_cr'));
          expect(
            find.descendant(of: remRow, matching: find.text('Timezone')),
            findsOneWidget,
          );

          await tapVisible(tester, find.byKey(const ValueKey('audit-row-12-oauth_st')));
          final oauthRow = find.byKey(const ValueKey('audit-row-12-oauth_st'));
          expect(
            find.descendant(
              of: oauthRow,
              matching: find.text('OAuth registration ID'),
            ),
            findsOneWidget,
          );

          await tapVisible(tester, find.byKey(const ValueKey('audit-row-13-imp_cm')));
          final impRow = find.byKey(const ValueKey('audit-row-13-imp_cm'));
          expect(
            find.descendant(of: impRow, matching: find.text('Import format')),
            findsOneWidget,
          );

          // Quick-pick voice.transcribed and xtool.executed from filter menu.
          await tapVisible(
            tester,
            find.byKey(const ValueKey('audit-action-picker')),
          );
          await tapVisible(tester, find.text('voice.transcribed').last);
          expect(api.calls.last.action, 'voice.transcribed');

          await tapVisible(
            tester,
            find.byKey(const ValueKey('audit-action-picker')),
          );
          await tapVisible(tester, find.text('xtool.executed').last);
          expect(api.calls.last.action, 'xtool.executed');
        },
      );

      testWidgets(
        'renders Wave 6 danger/warning accents, Backup ID, Import ID, and connector icon',
        (tester) async {
          final api = _FakeAuditApi()
            ..pages = [
              AuditEntryPage(
                entries: [
                  _entry(
                    auditId: 'xt_err',
                    action: 'xtool.executed',
                    actorType: 'runtime',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      toolName: 'xtools.csv_sum',
                      provider: 'python3',
                      status: 'error',
                    ),
                  ),
                  _entry(
                    auditId: 'xt_nz',
                    action: 'xtool.executed',
                    actorType: 'runtime',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      toolName: 'xtools.csv_sum',
                      provider: 'python3',
                      status: 'nonzero_exit',
                    ),
                  ),
                  _entry(
                    auditId: 'xt_lim',
                    action: 'xtool.executed',
                    actorType: 'runtime',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      toolName: 'xtools.csv_sum',
                      provider: 'python3',
                      status: 'output_limit_exceeded',
                    ),
                  ),
                  _entry(
                    auditId: 'db_bkp',
                    action: 'database.backup.created',
                    actorType: 'client',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      phase: 'bkp_20270101',
                      status: 'completed',
                      reason: 'encrypted=true',
                    ),
                  ),
                  _entry(
                    auditId: 'auto_lk',
                    action: 'automation.blocked.database_locked',
                    actorType: 'system',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      status: 'blocked',
                      reason: 'automation_blocked_database_locked',
                    ),
                  ),
                  _entry(
                    auditId: 'att_fail',
                    action: 'attachment.cleanup.failed',
                    actorType: 'system',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      status: 'delete_failed',
                      errorCode: 'attachment_artifact_cleanup_failed',
                    ),
                  ),
                  _entry(
                    auditId: 'rem_snz',
                    action: 'reminder.snoozed',
                    actorType: 'client',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      status: 'snoozed',
                    ),
                  ),
                  _entry(
                    auditId: 'rem_cxl',
                    action: 'reminder.cancelled',
                    actorType: 'client',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      status: 'cancelled',
                    ),
                  ),
                  _entry(
                    auditId: 'conn_del',
                    action: 'connector.source_deleted',
                    actorType: 'client',
                  ),
                  _entry(
                    auditId: 'imp_prom',
                    action: 'local_import.item_promoted',
                    actorType: 'client',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      requestId: 'imp_42',
                    ),
                  ),
                  _entry(
                    auditId: 'imp_rb',
                    action: 'local_import.rolled_back',
                    actorType: 'client',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                      status: 'rolled_back',
                    ),
                  ),
                ],
              ),
            ];

          await pumpAudit(tester, api, size: const Size(1200, 1800));
          await tester.pumpAndSettle();

          final palette = AppColors.of(tester.element(find.byType(AuditPage)));
          Icon iconInRow(String rowKey) => tester.widget<Icon>(
            find
                .descendant(
                  of: find.byKey(ValueKey(rowKey)),
                  matching: find.byType(Icon),
                )
                .first,
          );

          expect(iconInRow('audit-row-0-xt_err').color, palette.danger);
          expect(iconInRow('audit-row-1-xt_nz').color, palette.danger);
          expect(iconInRow('audit-row-2-xt_lim').color, palette.danger);
          expect(iconInRow('audit-row-3-db_bkp').color, palette.success);
          expect(iconInRow('audit-row-4-auto_lk').color, palette.danger);
          expect(iconInRow('audit-row-5-att_fail').color, palette.danger);
          expect(iconInRow('audit-row-6-rem_snz').color, palette.warning);
          expect(iconInRow('audit-row-7-rem_cxl').color, palette.warning);
          expect(
            iconInRow('audit-row-8-conn_del').icon,
            Icons.extension_outlined,
          );
          expect(iconInRow('audit-row-8-conn_del').color, palette.warning);
          expect(iconInRow('audit-row-9-imp_prom').color, palette.success);
          expect(iconInRow('audit-row-10-imp_rb').color, palette.warning);

          await tapVisible(tester, find.byKey(const ValueKey('audit-row-3-db_bkp')));
          final bkpRow = find.byKey(const ValueKey('audit-row-3-db_bkp'));
          expect(
            find.descendant(of: bkpRow, matching: find.text('Backup ID')),
            findsOneWidget,
          );
          expect(
            find.descendant(of: bkpRow, matching: find.text('bkp_20270101')),
            findsOneWidget,
          );

          await tapVisible(tester, find.byKey(const ValueKey('audit-row-9-imp_prom')));
          final promRow = find.byKey(const ValueKey('audit-row-9-imp_prom'));
          expect(
            find.descendant(of: promRow, matching: find.text('Import ID')),
            findsOneWidget,
          );
          expect(
            find.descendant(of: promRow, matching: find.text('imp_42')),
            findsOneWidget,
          );
        },
      );
    },
  );
}

AuditEntry _entry({
  required String auditId,
  required String action,
  required String actorType,
  String? correlationId,
  AuditPayload? payload,
}) => AuditEntry(
  auditId: auditId,
  correlationId: correlationId,
  actorType: actorType,
  action: action,
  createdAt: DateTime.utc(2026, 11, 2, 12, 0, 0),
  payload: payload ?? const AuditPayload(state: AuditPayloadState.present),
);

class _AuditCall {
  const _AuditCall({
    this.correlationId,
    this.action,
    this.createdAtStart,
    this.createdAtEnd,
    required this.order,
    this.cursor,
    required this.limit,
  });

  final String? correlationId;
  final String? action;
  final DateTime? createdAtStart;
  final DateTime? createdAtEnd;
  final AuditOrder order;
  final String? cursor;
  final int limit;
}

class _FakeAuditApi extends TuringApi {
  final List<_AuditCall> calls = [];
  List<AuditEntryPage> pages = [AuditEntryPage(entries: const [])];
  Completer<AuditEntryPage>? nextPage;
  Object? error;

  @override
  Future<AuditEntryPage> listAuditEntries({
    String? correlationId,
    String? action,
    DateTime? createdAtStart,
    DateTime? createdAtEnd,
    AuditOrder order = AuditOrder.descending,
    String? cursor,
    int limit = 50,
  }) async {
    calls.add(
      _AuditCall(
        correlationId: correlationId,
        action: action,
        createdAtStart: createdAtStart,
        createdAtEnd: createdAtEnd,
        order: order,
        cursor: cursor,
        limit: limit,
      ),
    );
    final pending = nextPage;
    if (pending != null) {
      nextPage = null;
      return pending.future;
    }
    if (error != null) throw error!;
    return pages.first;
  }

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}
