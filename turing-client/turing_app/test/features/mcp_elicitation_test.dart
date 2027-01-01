import 'dart:async';

import 'package:fixnum/fixnum.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:protobuf/well_known_types/google/protobuf/struct.pb.dart'
    as structpb;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';
import 'package:turing_flutter_app/features/attention/attention_queue.dart';
import 'package:turing_flutter_app/features/attention/needs_you_page.dart';
import 'package:turing_flutter_app/features/chat/chat_screen.dart';
import 'package:turing_flutter_app/features/chat/elicitation_form_card.dart';
import 'package:turing_flutter_app/features/chat/remote_operation_card.dart';
import 'package:turing_flutter_app/generated/turing/v1/attention.pb.dart'
    as attentionpb;
import 'package:turing_flutter_app/generated/turing/v1/events.pb.dart'
    as eventpb;
import 'package:turing_flutter_app/generated/turing/v1/mcp.pb.dart' as mcppb;
import 'package:turing_flutter_app/l10n/app_localizations_delegates.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/approval.dart';
import 'package:turing_flutter_app/models/attention.dart';
import 'package:turing_flutter_app/models/grpc_mappers.dart';
import 'package:turing_flutter_app/models/mcp_elicitation.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/remote_operation.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_deletion.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/event_source.dart';

import '../support/no_automations_api.dart';
import '../support/no_external_agents_api.dart';
import '../support/no_integrations_api.dart';
import '../support/no_mcp_registry_api.dart';
import '../support/no_memory_api.dart';
import '../support/no_remote_egress_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_team_api.dart';
import '../support/no_telemetry_api.dart';

Widget _wrap(Widget child) => MaterialApp(
  localizationsDelegates: appLocalizationsDelegates,
  supportedLocales: AppLocalizations.supportedLocales,
  home: Scaffold(body: SingleChildScrollView(child: child)),
);

McpElicitationRequest _sampleRequest() => const McpElicitationRequest(
  elicitationId: 'mcpelicit_1',
  sessionId: 'sess_1',
  runId: 'run_1',
  operationId: 'mcpop_1',
  serverId: 'srv_1',
  serverName: 'analytics',
  toolName: 'search_reports',
  endpoint: 'https://mcp.analytics.example/rpc',
  endpointHost: 'mcp.analytics.example',
  mode: 'deferred_task',
  roundNumber: 1,
  maxRounds: 3,
  status: 'pending',
  disclosureSummary:
      'Submitting sends your form answers (5 fields) to MCP server "analytics" at mcp.analytics.example for safe tool search_reports.',
  prompts: [
    McpElicitationFormPrompt(
      requestKey: 'filter_step',
      message: 'Choose report filters before running search',
      fields: [
        McpElicitationField(
          name: 'project',
          type: McpElicitationFieldType.string,
          title: 'Project',
          required: true,
          minLength: 2,
          defaultValue: 'Turing',
        ),
        McpElicitationField(
          name: 'limit',
          type: McpElicitationFieldType.integer,
          title: 'Limit',
          minimum: 1,
          maximum: 50,
          defaultValue: 10,
        ),
        McpElicitationField(
          name: 'threshold',
          type: McpElicitationFieldType.number,
          title: 'Score threshold',
          minimum: 0.0,
          maximum: 1.0,
          defaultValue: 0.5,
        ),
        McpElicitationField(
          name: 'include_archived',
          type: McpElicitationFieldType.boolean,
          title: 'Include archived',
          defaultValue: false,
        ),
        McpElicitationField(
          name: 'region',
          type: McpElicitationFieldType.singleEnum,
          title: 'Region',
          required: true,
          enumOptions: [
            McpElicitationEnumOption(value: 'us-west', title: 'US West'),
            McpElicitationEnumOption(value: 'eu-west', title: 'EU West'),
          ],
          defaultValue: 'us-west',
        ),
        McpElicitationField(
          name: 'tags',
          type: McpElicitationFieldType.multiEnum,
          title: 'Tags',
          minItems: 1,
          maxItems: 2,
          enumOptions: [
            McpElicitationEnumOption(value: 'bug', title: 'Bug'),
            McpElicitationEnumOption(value: 'docs', title: 'Docs'),
            McpElicitationEnumOption(value: 'perf', title: 'Performance'),
          ],
          defaultValue: ['bug'],
        ),
      ],
    ),
  ],
);

void main() {
  group('GrpcMappers elicitation and waiting_input', () {
    test('maps McpElicitationRequest proto cleanly including defaults', () {
      final pb = mcppb.McpElicitationRequest(
        elicitationId: 'mcpelicit_9',
        sessionId: 'sess_9',
        runId: 'run_9',
        operationId: 'mcpop_9',
        serverId: 'srv_9',
        serverName: 'vendor',
        toolName: 'lookup',
        endpoint: 'https://vendor.example/mcp',
        endpointHost: 'vendor.example',
        mode: 'inline_mrtr',
        roundNumber: 2,
        maxRounds: 3,
        status: mcppb.McpElicitationStatus.MCP_ELICITATION_STATUS_PENDING,
        disclosureSummary: 'Sending to vendor.example',
        prompts: [
          mcppb.McpElicitationFormPrompt(
            requestKey: 'k1',
            message: 'Select scope',
            fields: [
              mcppb.McpElicitationField(
                name: 'scope',
                type: mcppb
                    .McpElicitationFieldType
                    .MCP_ELICITATION_FIELD_TYPE_ENUM,
                title: 'Scope',
                required: true,
                enumOptions: [
                  mcppb.McpElicitationEnumOption(value: 'open', title: 'Open'),
                ],
                defaultValue: structpb.Value(stringValue: 'open'),
              ),
              mcppb.McpElicitationField(
                name: 'count',
                type: mcppb
                    .McpElicitationFieldType
                    .MCP_ELICITATION_FIELD_TYPE_INTEGER,
                minLength: Int64(0),
                minimum: 1,
                maximum: 20,
                defaultValue: structpb.Value(numberValue: 5),
              ),
            ],
          ),
        ],
      );

      final model = GrpcMappers.mcpElicitationToModel(pb);
      expect(model.elicitationId, 'mcpelicit_9');
      expect(model.status, 'pending');
      expect(model.roundNumber, 2);
      expect(model.prompts, hasLength(1));
      expect(
        model.prompts.first.fields.first.type,
        McpElicitationFieldType.singleEnum,
      );
      expect(model.prompts.first.fields.first.defaultValue, 'open');
      expect(model.prompts.first.fields.last.defaultValue, 5.0);

      final encoded = GrpcMappers.mapToStruct({
        'scope': 'open',
        'count': 5,
        'flag': true,
        'tags': ['a', 'b'],
      });
      final decoded = GrpcMappers.structToMap(encoded);
      expect(decoded['scope'], 'open');
      expect(decoded['count'], 5.0);
      expect(decoded['flag'], true);
      expect(decoded['tags'], ['a', 'b']);
    });

    test('maps waiting_input RemoteOperation and elicitation events', () {
      final op = GrpcMappers.remoteOperationToModel(
        mcppb.McpRemoteOperation(
          operationId: 'op_1',
          parentRunId: 'run_1',
          serverName: 'vendor',
          toolName: 'lookup',
          state: mcppb
              .McpRemoteOperationState
              .MCP_REMOTE_OPERATION_STATE_WAITING_INPUT,
          pendingElicitationId: 'mcpelicit_1',
        ),
      );
      expect(op.state, 'waiting_input');
      expect(op.pendingElicitationId, 'mcpelicit_1');
      expect(op.isWaitingInput, isTrue);

      // Merging cancel_requested never regresses back to waiting_input.
      final cancelling = RemoteOperation.merge(
        op,
        const RemoteOperation(
          operationId: 'op_1',
          parentRunId: 'run_1',
          state: 'cancel_requested',
          cancelState: 'requested',
        ),
      );
      expect(cancelling.state, 'cancel_requested');
      expect(cancelling.pendingElicitationId, isEmpty);
      final stale = RemoteOperation.merge(cancelling, op);
      expect(stale.state, 'cancel_requested');

      expect(
        GrpcMappers.eventTypeToString(
          eventpb.TuringEventType.TURING_EVENT_TYPE_MCP_ELICITATION_REQUESTED,
        ),
        'mcp.elicitation.requested',
      );
      expect(
        GrpcMappers.eventTypeToString(
          eventpb.TuringEventType.TURING_EVENT_TYPE_MCP_ELICITATION_RESOLVED,
        ),
        'mcp.elicitation.resolved',
      );
    });

    test('maps AttentionRow for MCP elicitation and rejects missing id', () {
      final valid = GrpcMappers.attentionRowToModel(
        attentionpb.AttentionRow(
          stage: attentionpb.AttentionStage.ATTENTION_STAGE_PERSON_INPUT,
          kind: attentionpb
              .AttentionSourceKind
              .ATTENTION_SOURCE_KIND_MCP_ELICITATION,
          since: Timestamp(seconds: Int64(1795000000)),
          sessionId: 'sess_1',
          sessionTitle: 'Research',
          runId: 'run_1',
          elicitationId: 'mcpelicit_1',
          operationId: 'mcpop_1',
          serverName: 'analytics',
          toolName: 'search_reports',
        ),
      );
      expect(valid.stage, AttentionStage.input);
      expect(valid.kind, AttentionSourceKind.mcpElicitation);
      expect(valid.elicitationId, 'mcpelicit_1');
      expect(valid.key, 'elicitation:mcpelicit_1');

      final missingId = GrpcMappers.attentionRowToModel(
        attentionpb.AttentionRow(
          stage: attentionpb.AttentionStage.ATTENTION_STAGE_PERSON_INPUT,
          kind: attentionpb
              .AttentionSourceKind
              .ATTENTION_SOURCE_KIND_MCP_ELICITATION,
          sessionId: 'sess_1',
        ),
      );
      expect(missingId.stage, AttentionStage.unavailable);
    });
  });

  group('ElicitationFormCard widget', () {
    testWidgets(
      'displays destination disclosure, gates Submit on acknowledgment, and submits typed values',
      (tester) async {
        Map<String, Map<String, dynamic>>? submittedAnswers;
        bool? submittedAck;
        var declined = false;

        await tester.pumpWidget(
          _wrap(
            ElicitationFormCard(
              request: _sampleRequest(),
              onSubmit: (answers, ack) async {
                submittedAnswers = answers;
                submittedAck = ack;
              },
              onDecline: () async {
                declined = true;
              },
            ),
          ),
        );

        // Destination disclosure banner is clearly rendered.
        expect(
          find.byKey(const ValueKey('elicitation-disclosure-banner')),
          findsOneWidget,
        );
        expect(find.textContaining('mcp.analytics.example'), findsWidgets);
        expect(find.text('Round 1 of 3'), findsOneWidget);

        // Submit button is disabled until acknowledgment is checked.
        final submitFinder = find.byKey(
          const ValueKey('elicitation-submit-button'),
        );
        expect(
          tester.widget<FilledButton>(submitFinder).onPressed,
          isNull,
        );

        // Toggle boolean field, acknowledge destination disclosure, and submit.
        final boolFinder = find.byKey(
          const ValueKey('elicitation-field-filter_step-include_archived'),
        );
        await tester.ensureVisible(boolFinder);
        await tester.tap(boolFinder);
        final ackFinder = find.byKey(
          const ValueKey('elicitation-egress-ack-checkbox'),
        );
        await tester.ensureVisible(ackFinder);
        await tester.tap(ackFinder);
        await tester.pump();

        expect(
          tester.widget<FilledButton>(submitFinder).onPressed,
          isNotNull,
        );
        await tester.ensureVisible(submitFinder);
        await tester.tap(submitFinder);
        await tester.pumpAndSettle();

        expect(submittedAck, isTrue);
        expect(submittedAnswers, isNotNull);
        expect(submittedAnswers!['filter_step']!['project'], 'Turing');
        expect(submittedAnswers!['filter_step']!['limit'], 10);
        expect(submittedAnswers!['filter_step']!['threshold'], 0.5);
        expect(submittedAnswers!['filter_step']!['include_archived'], isTrue);
        expect(submittedAnswers!['filter_step']!['region'], 'us-west');
        expect(submittedAnswers!['filter_step']!['tags'], ['bug']);
        expect(declined, isFalse);
      },
    );

    testWidgets('Decline works without checking egress acknowledgment', (
      tester,
    ) async {
      var declined = false;
      await tester.pumpWidget(
        _wrap(
          ElicitationFormCard(
            request: _sampleRequest(),
            onSubmit: (_, _) async {},
            onDecline: () async {
              declined = true;
            },
          ),
        ),
      );

      final declineFinder = find.byKey(
        const ValueKey('elicitation-decline-button'),
      );
      await tester.ensureVisible(declineFinder);
      await tester.tap(declineFinder);
      await tester.pumpAndSettle();
      expect(declined, isTrue);
    });

    testWidgets('RemoteOperationCard renders waiting_input and embedded form', (
      tester,
    ) async {
      await tester.pumpWidget(
        _wrap(
          RemoteOperationCard(
            operation: const RemoteOperation(
              operationId: 'mcpop_1',
              parentRunId: 'run_1',
              serverName: 'analytics',
              toolName: 'search_reports',
              endpointHost: 'mcp.analytics.example',
              state: 'waiting_input',
              summary: 'analytics/search_reports is waiting for your form input',
              pendingElicitationId: 'mcpelicit_1',
            ),
            elicitation: ElicitationFormCard(
              request: _sampleRequest(),
              embedded: true,
              onSubmit: (_, _) async {},
              onDecline: () async {},
            ),
          ),
        ),
      );

      expect(find.text('Waiting for input'), findsOneWidget);
      expect(
        find.byKey(const ValueKey('elicitation-disclosure-banner')),
        findsOneWidget,
      );
    });

    testWidgets(
      'optional multi-select with minItems can be left empty and validates string email format',
      (tester) async {
        Map<String, Map<String, dynamic>>? submitted;
        const req = McpElicitationRequest(
          elicitationId: 'mcpelicit_opt',
          sessionId: 'sess_1',
          runId: 'run_1',
          serverName: 'analytics',
          toolName: 'lookup',
          endpointHost: 'mcp.analytics.example',
          prompts: [
            McpElicitationFormPrompt(
              requestKey: 'p1',
              message: 'Optional filters and contact',
              fields: [
                McpElicitationField(
                  name: 'email',
                  type: McpElicitationFieldType.string,
                  title: 'Contact email',
                  format: 'email',
                  required: true,
                ),
                McpElicitationField(
                  name: 'optional_tags',
                  type: McpElicitationFieldType.multiEnum,
                  title: 'Optional tags',
                  required: false,
                  minItems: 1,
                  enumOptions: [
                    McpElicitationEnumOption(value: 'a', title: 'Alpha'),
                    McpElicitationEnumOption(value: 'b', title: 'Beta'),
                  ],
                ),
              ],
            ),
          ],
        );

        await tester.pumpWidget(
          _wrap(
            ElicitationFormCard(
              request: req,
              onSubmit: (answers, _) async => submitted = answers,
              onDecline: () async {},
            ),
          ),
        );

        final emailField = find.byKey(
          const ValueKey('elicitation-field-p1-email'),
        );
        await tester.enterText(emailField, 'not-an-email');
        final ack = find.byKey(
          const ValueKey('elicitation-egress-ack-checkbox'),
        );
        await tester.ensureVisible(ack);
        await tester.tap(ack);
        await tester.pump();
        final submit = find.byKey(const ValueKey('elicitation-submit-button'));
        await tester.ensureVisible(submit);
        await tester.tap(submit);
        await tester.pump();

        expect(find.text('Enter a valid email address.'), findsOneWidget);
        expect(submitted, isNull);

        await tester.enterText(emailField, 'owner@example.com');
        await tester.tap(submit);
        await tester.pumpAndSettle();

        expect(submitted, isNotNull);
        expect(submitted!['p1']!['email'], 'owner@example.com');
        expect(submitted!['p1']!.containsKey('optional_tags'), isFalse);
      },
    );
  });

  group('NeedsYouPage MCP elicitation integration', () {
    testWidgets(
      'lists MCP elicitation row without fetching details until Review is tapped, then submits',
      (tester) async {
        final api = _ElicitationQueueApi();
        final queue = AttentionQueue(api: api);

        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: Scaffold(
              body: NeedsYouPage(
                queue: queue,
                apiClient: api,
                onOpenSession: (_) {},
                onOpenAutomations: () {},
                onRetryDeletion: (_) async {},
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.textContaining('analytics/search_reports'), findsOneWidget);
        expect(api.getElicitationCalls, 0);

        await tester.tap(find.text('Review'));
        await tester.pumpAndSettle();

        expect(api.getElicitationCalls, 1);
        expect(
          find.byKey(const ValueKey('elicitation-disclosure-banner')),
          findsOneWidget,
        );

        final ackFinder = find.byKey(
          const ValueKey('elicitation-egress-ack-checkbox'),
        );
        await tester.ensureVisible(ackFinder);
        await tester.tap(ackFinder);
        await tester.pump();
        final submitFinder = find.byKey(
          const ValueKey('elicitation-submit-button'),
        );
        await tester.ensureVisible(submitFinder);
        await tester.tap(submitFinder);
        await tester.pumpAndSettle();

        expect(api.submitCalls, 1);
        expect(api.lastSubmittedAck, isTrue);
        expect(find.text('Nothing needs you right now.'), findsOneWidget);
        queue.dispose();
      },
    );

    testWidgets(
      'preserves user typed values when submit fails with invalid_argument',
      (tester) async {
        final api = _ElicitationQueueApi()..failSubmitWithInvalidArg = true;
        final queue = AttentionQueue(api: api);

        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: Scaffold(
              body: NeedsYouPage(
                queue: queue,
                apiClient: api,
                onOpenSession: (_) {},
                onOpenAutomations: () {},
                onRetryDeletion: (_) async {},
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        await tester.tap(find.text('Review'));
        await tester.pumpAndSettle();

        final projFinder = find.byKey(
          const ValueKey('elicitation-field-filter_step-project'),
        );
        await tester.enterText(projFinder, 'CustomTypedProject');
        final ackFinder = find.byKey(
          const ValueKey('elicitation-egress-ack-checkbox'),
        );
        await tester.ensureVisible(ackFinder);
        await tester.tap(ackFinder);
        await tester.pump();
        final submitFinder = find.byKey(
          const ValueKey('elicitation-submit-button'),
        );
        await tester.ensureVisible(submitFinder);
        await tester.tap(submitFinder);
        await tester.pumpAndSettle();

        // Typed value MUST still be preserved in the mounted form!
        expect(find.text('CustomTypedProject'), findsOneWidget);
        expect(find.textContaining('server rejected format'), findsOneWidget);
        queue.dispose();
      },
    );
  });

  group('ChatScreen elicitation integration', () {
    testWidgets(
      'submits embedded deferred form on silent stream without looping GetElicitation and ignores resolved-before-fetch',
      (tester) async {
        final api = _ElicitationQueueApi()
          ..remoteOps = [
            const RemoteOperation(
              operationId: 'mcpop_1',
              parentRunId: 'run_1',
              serverName: 'analytics',
              toolName: 'search_reports',
              endpointHost: 'mcp.analytics.example',
              state: 'waiting_input',
              summary: 'analytics/search_reports is waiting for your form input',
              pendingElicitationId: 'mcpelicit_1',
            ),
          ];
        final events = _FakeElicitEventSource();

        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: Scaffold(
              body: ChatScreen(
                sessionId: 'sess_1',
                apiClient: api,
                eventSource: events,
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.text('Waiting for input'), findsOneWidget);
        expect(
          find.byKey(const ValueKey('elicitation-disclosure-banner')),
          findsOneWidget,
        );

        final ackFinder = find.byKey(
          const ValueKey('elicitation-egress-ack-checkbox'),
        );
        await tester.ensureVisible(ackFinder);
        await tester.tap(ackFinder);
        await tester.pump();
        final submitFinder = find.byKey(
          const ValueKey('elicitation-submit-button'),
        );
        await tester.ensureVisible(submitFinder);
        await tester.tap(submitFinder);
        await tester.pumpAndSettle();

        expect(api.submitCalls, 1);
        // Even with NO stream events arriving, GetElicitation must NOT loop.
        expect(api.getElicitationCalls, lessThanOrEqualTo(1));

        // Simulate a late in-flight fetch racing with mcp.elicitation.resolved:
        // resolved arrives before getElicitation completes -> form stays hidden!
        final lateCompleter = Completer<McpElicitationRequest>();
        api.pendingFetchCompleter = lateCompleter;
        events.emit(
          TuringEvent(
            eventId: 'ev_req',
            sessionId: 'sess_1',
            runId: 'run_1',
            traceId: 'trace_1',
            sequence: 10,
            type: 'mcp.elicitation.requested',
            createdAt: DateTime.utc(2026, 12, 31, 10, 1),
            payload: const {'elicitationId': 'mcpelicit_race'},
          ),
        );
        await tester.pump();
        events.emit(
          TuringEvent(
            eventId: 'ev_res',
            sessionId: 'sess_1',
            runId: 'run_1',
            traceId: 'trace_1',
            sequence: 11,
            type: 'mcp.elicitation.resolved',
            createdAt: DateTime.utc(2026, 12, 31, 10, 2),
            payload: const {'elicitationId': 'mcpelicit_race'},
          ),
        );
        await tester.pump();
        lateCompleter.complete(
          const McpElicitationRequest(
            elicitationId: 'mcpelicit_race',
            sessionId: 'sess_1',
            runId: 'run_1',
            serverName: 'analytics',
            toolName: 'search_reports',
            endpointHost: 'mcp.analytics.example',
            status: 'pending',
            prompts: [
              McpElicitationFormPrompt(
                requestKey: 'rk',
                message: 'Late raced prompt',
                fields: [
                  McpElicitationField(
                    name: 'q',
                    type: McpElicitationFieldType.string,
                  ),
                ],
              ),
            ],
          ),
        );
        await tester.pumpAndSettle();
        expect(find.text('Late raced prompt'), findsNothing);
      },
    );
  });

  group('URL-mode MCP elicitation', () {
    McpElicitationRequest sampleUrlRequest() => const McpElicitationRequest(
      elicitationId: 'mcpelicit_url_1',
      sessionId: 'sess_1',
      runId: 'run_1',
      operationId: 'mcpop_url_1',
      serverId: 'srv_oauth',
      serverName: 'oauth-peer',
      toolName: 'connect_account',
      endpoint: 'https://mcp.oauth-peer.example/rpc',
      endpointHost: 'mcp.oauth-peer.example',
      mode: 'deferred_task',
      elicitationMode: 'url',
      targetUrl:
          'https://auth.vendor.example/oauth/authorize?state=opaque-nonce',
      targetHost: 'auth.vendor.example',
      externalElicitationId: 'ext-url-1',
      roundNumber: 1,
      maxRounds: 3,
      status: 'pending',
      disclosureSummary:
          'MCP server "oauth-peer" (mcp.oauth-peer.example) asks you to open an external HTTPS page on auth.vendor.example in your browser.',
      prompts: [
        McpElicitationFormPrompt(
          requestKey: 'oauth_step',
          message: 'Sign in on auth.vendor.example to authorize access.',
          fields: [],
        ),
      ],
    );

    test('GrpcMappers maps additive URL-mode fields cleanly', () {
      final pb = mcppb.McpElicitationRequest(
        elicitationId: 'mcpelicit_url_9',
        sessionId: 'sess_9',
        runId: 'run_9',
        serverName: 'oauth-peer',
        toolName: 'connect',
        endpointHost: 'mcp.oauth-peer.example',
        mode: 'inline_mrtr',
        elicitationMode: 'url',
        targetUrl: 'https://auth.vendor.example/oauth?state=abc',
        targetHost: 'auth.vendor.example',
        externalElicitationId: 'ext-9',
        status: mcppb.McpElicitationStatus.MCP_ELICITATION_STATUS_PENDING,
      );
      final model = GrpcMappers.mcpElicitationToModel(pb);
      expect(model.isUrlMode, isTrue);
      expect(model.elicitationMode, 'url');
      expect(model.targetHost, 'auth.vendor.example');
      expect(model.targetUrl, 'https://auth.vendor.example/oauth?state=abc');
      expect(model.externalElicitationId, 'ext-9');

      // Empty elicitationMode from older servers defaults cleanly to form.
      final formModel = GrpcMappers.mcpElicitationToModel(
        mcppb.McpElicitationRequest(elicitationId: 'mcpelicit_legacy'),
      );
      expect(formModel.isUrlMode, isFalse);
      expect(formModel.elicitationMode, 'form');
    });

    testWidgets(
      'ElicitationFormCard URL mode shows warning, verified host, copyable URL, NEVER auto-opens, gates continue on ack, and opens only on tap',
      (tester) async {
        final openedUrls = <String>[];
        Map<String, Map<String, dynamic>>? submittedAnswers;
        bool? submittedAck;
        var declined = false;
        String? copiedClipboard;

        tester.binding.defaultBinaryMessenger.setMockMethodCallHandler(
          SystemChannels.platform,
          (call) async {
            if (call.method == 'Clipboard.setData') {
              copiedClipboard =
                  (call.arguments as Map<dynamic, dynamic>)['text'] as String?;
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

        await tester.pumpWidget(
          _wrap(
            ElicitationFormCard(
              request: sampleUrlRequest(),
              onOpenUrl: (url) async {
                openedUrls.add(url);
                return true;
              },
              onSubmit: (answers, ack) async {
                submittedAnswers = answers;
                submittedAck = ack;
              },
              onDecline: () async {
                declined = true;
              },
            ),
          ),
        );
        await tester.pumpAndSettle();

        // Security warning, verified host, and selectable full HTTPS URL visible.
        expect(
          find.byKey(const ValueKey('elicitation-url-warning-banner')),
          findsOneWidget,
        );
        expect(
          find.byKey(const ValueKey('elicitation-url-target-host')),
          findsOneWidget,
        );
        expect(find.text('auth.vendor.example'), findsOneWidget);
        expect(
          find.text(
            'https://auth.vendor.example/oauth/authorize?state=opaque-nonce',
          ),
          findsOneWidget,
        );

        // CRITICAL: URL MUST NEVER be auto-opened on render/pump!
        expect(openedUrls, isEmpty);

        // Copy URL copies exact HTTPS URL.
        await tester.tap(
          find.byKey(const ValueKey('elicitation-copy-url-button')),
        );
        await tester.pumpAndSettle();
        expect(
          copiedClipboard,
          'https://auth.vendor.example/oauth/authorize?state=opaque-nonce',
        );
        expect(find.text('URL copied to clipboard.'), findsOneWidget);

        // Explicit user click opens the verified URL once.
        await tester.tap(
          find.byKey(const ValueKey('elicitation-open-url-button')),
        );
        await tester.pumpAndSettle();
        expect(openedUrls, [
          'https://auth.vendor.example/oauth/authorize?state=opaque-nonce',
        ]);

        // "I completed this — continue" stays disabled until acknowledgment checkbox is checked.
        final submitFinder = find.byKey(
          const ValueKey('elicitation-submit-button'),
        );
        expect(find.text('I completed this — continue'), findsOneWidget);
        expect(tester.widget<FilledButton>(submitFinder).onPressed, isNull);

        await tester.tap(
          find.byKey(const ValueKey('elicitation-egress-ack-checkbox')),
        );
        await tester.pump();
        expect(tester.widget<FilledButton>(submitFinder).onPressed, isNotNull);

        await tester.tap(submitFinder);
        await tester.pumpAndSettle();

        expect(submittedAck, isTrue);
        expect(submittedAnswers, isEmpty);
        expect(declined, isFalse);
      },
    );

    testWidgets(
      'RemoteOperationCard waitingForUrl shows browser-step badge and embeds URL card',
      (tester) async {
        await tester.pumpWidget(
          _wrap(
            RemoteOperationCard(
              operation: const RemoteOperation(
                operationId: 'mcpop_url_1',
                parentRunId: 'run_1',
                serverName: 'oauth-peer',
                toolName: 'connect_account',
                endpointHost: 'mcp.oauth-peer.example',
                state: 'waiting_input',
                summary:
                    'oauth-peer/connect_account is waiting for an external browser step',
                pendingElicitationId: 'mcpelicit_url_1',
              ),
              waitingForUrl: true,
              elicitation: ElicitationFormCard(
                request: sampleUrlRequest(),
                embedded: true,
                onSubmit: (_, _) async {},
                onDecline: () async {},
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.text('Waiting for browser step'), findsOneWidget);
        expect(find.text('auth.vendor.example'), findsOneWidget);
        expect(find.text('Open in browser'), findsOneWidget);
      },
    );

    testWidgets(
      'NeedsYouPage submits URL-mode elicitation with urlCompleted=true and empty answers',
      (tester) async {
        final api = _ElicitationQueueApi()..customRequest = sampleUrlRequest();
        final queue = AttentionQueue(api: api);

        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: Scaffold(
              body: NeedsYouPage(
                apiClient: api,
                queue: queue,
                onOpenSession: (_) {},
                onOpenAutomations: () {},
                onRetryDeletion: (_) async {},
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        await tester.tap(find.text('Review'));
        await tester.pumpAndSettle();

        expect(find.text('auth.vendor.example'), findsOneWidget);
        expect(find.text('Open in browser'), findsOneWidget);

        final ackFinder = find.byKey(
          const ValueKey('elicitation-egress-ack-checkbox'),
        );
        await tester.ensureVisible(ackFinder);
        await tester.tap(ackFinder);
        await tester.pump();
        final submitFinder = find.byKey(
          const ValueKey('elicitation-submit-button'),
        );
        await tester.ensureVisible(submitFinder);
        await tester.tap(submitFinder);
        await tester.pumpAndSettle();

        expect(api.submitCalls, 1);
        expect(api.lastSubmittedAck, isTrue);
        expect(api.lastSubmittedUrlCompleted, isTrue);
        expect(api.lastSubmittedAnswers, isEmpty);
        queue.dispose();
      },
    );

    testWidgets(
      'ChatScreen renders embedded URL-mode elicitation on RemoteOperationCard and submits urlCompleted=true',
      (tester) async {
        final urlReq = sampleUrlRequest();
        final api = _ElicitationQueueApi()
          ..customRequest = urlReq
          ..remoteOps = [
            const RemoteOperation(
              operationId: 'mcpop_url_1',
              parentRunId: 'run_1',
              serverName: 'oauth-peer',
              toolName: 'connect_account',
              endpointHost: 'mcp.oauth-peer.example',
              state: 'waiting_input',
              summary:
                  'oauth-peer/connect_account is waiting for an external browser step',
              pendingElicitationId: 'mcpelicit_url_1',
            ),
          ];
        final events = _FakeElicitEventSource();
        addTearDown(events.close);

        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: ChatScreen(
              sessionId: 'sess_1',
              apiClient: api,
              eventSource: events,
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.text('Waiting for browser step'), findsOneWidget);
        expect(find.text('auth.vendor.example'), findsOneWidget);
        expect(find.text('Open in browser'), findsOneWidget);

        final ackFinder = find.byKey(
          const ValueKey('elicitation-egress-ack-checkbox'),
        );
        await tester.ensureVisible(ackFinder);
        await tester.tap(ackFinder);
        await tester.pump();
        final submitFinder = find.byKey(
          const ValueKey('elicitation-submit-button'),
        );
        await tester.ensureVisible(submitFinder);
        await tester.tap(submitFinder);
        await tester.pumpAndSettle();

        expect(api.submitCalls, 1);
        expect(api.lastSubmittedAck, isTrue);
        expect(api.lastSubmittedUrlCompleted, isTrue);
        expect(api.lastSubmittedAnswers, isEmpty);
      },
    );

    testWidgets(
      'ElicitationFormCard URL mode Decline works without ack or opening URL and disables Open for non-HTTPS URLs',
      (tester) async {
        var opened = false;
        var declined = false;
        final badUrlReq = const McpElicitationRequest(
          elicitationId: 'mcpelicit_bad_url',
          sessionId: 'sess_1',
          runId: 'run_1',
          serverName: 'oauth-peer',
          toolName: 'connect',
          endpointHost: 'mcp.oauth-peer.example',
          elicitationMode: 'url',
          targetUrl: 'http://insecure.example/oauth',
          targetHost: 'insecure.example',
          prompts: [
            McpElicitationFormPrompt(
              requestKey: 'k1',
              message: 'External link',
              fields: [],
            ),
          ],
        );

        await tester.pumpWidget(
          _wrap(
            ElicitationFormCard(
              request: badUrlReq,
              onOpenUrl: (_) async {
                opened = true;
                return true;
              },
              onSubmit: (_, _) async {},
              onDecline: () async {
                declined = true;
              },
            ),
          ),
        );
        await tester.pumpAndSettle();

        // Non-HTTPS URL keeps the Open in browser button disabled!
        final openFinder = find.byKey(
          const ValueKey('elicitation-open-url-button'),
        );
        expect(tester.widget<ButtonStyleButton>(openFinder).onPressed, isNull);

        // Decline works without checking destination acknowledgment or opening URL.
        await tester.tap(
          find.byKey(const ValueKey('elicitation-decline-button')),
        );
        await tester.pumpAndSettle();

        expect(declined, isTrue);
        expect(opened, isFalse);
      },
    );
  });
}

class _FakeElicitEventSource implements TuringEventSource {
  final _controller = StreamController<TuringEvent>.broadcast();

  void emit(TuringEvent event) => _controller.add(event);

  @override
  Stream<TuringEvent> connect({
    required String sessionId,
    int? lastSequence,
  }) => _controller.stream;

  @override
  void close() {
    unawaited(_controller.close());
  }
}

class _ElicitationQueueApi extends TuringApi
    with
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoIntegrationsApi,
        NoMcpRegistryApi,
        NoMemoryApi,
        NoRemoteEgressApi,
        NoSessionLifecycleApi,
        NoSkillsApi,
        NoTeamApi,
        NoTelemetryApi {
  int getElicitationCalls = 0;
  int submitCalls = 0;
  bool lastSubmittedAck = false;
  bool lastSubmittedUrlCompleted = false;
  Map<String, Map<String, dynamic>>? lastSubmittedAnswers;
  bool resolved = false;
  bool failSubmitWithInvalidArg = false;
  McpElicitationRequest? customRequest;
  List<RemoteOperation> remoteOps = const [];
  Completer<McpElicitationRequest>? pendingFetchCompleter;

  @override
  Future<AttentionPage> listAttention({int limit = 100, String? cursor}) async {
    if (resolved) return const AttentionPage(rows: []);
    final req = customRequest ?? _sampleRequest();
    return AttentionPage(
      rows: [
        AttentionRow(
          stage: AttentionStage.input,
          kind: AttentionSourceKind.mcpElicitation,
          since: DateTime.utc(2026, 12, 31, 10, 0),
          sessionId: req.sessionId,
          sessionTitle: 'Analytics chat',
          runId: req.runId,
          elicitationId: req.elicitationId,
          operationId: req.operationId,
          serverName: req.serverName,
          toolName: req.toolName,
        ),
      ],
    );
  }

  @override
  Future<List<RemoteOperation>> listRemoteOperations({
    required String sessionId,
  }) async => remoteOps;

  @override
  Future<RemoteOperation> getRemoteOperation({
    required String operationId,
  }) async {
    return RemoteOperation(
      operationId: operationId,
      parentRunId: 'run_1',
      serverName: 'analytics',
      toolName: 'search_reports',
      endpointHost: 'mcp.analytics.example',
      state: resolved ? 'working' : 'waiting_input',
      pendingElicitationId: resolved ? '' : 'mcpelicit_1',
    );
  }

  @override
  Future<List<McpElicitationRequest>> listPendingElicitations({
    String sessionId = '',
  }) async => resolved ? const [] : [customRequest ?? _sampleRequest()];

  @override
  Future<McpElicitationRequest> getElicitation({
    required String elicitationId,
  }) async {
    getElicitationCalls++;
    final completer = pendingFetchCompleter;
    if (completer != null) {
      pendingFetchCompleter = null;
      return completer.future;
    }
    return customRequest ?? _sampleRequest();
  }

  @override
  Future<McpElicitationRequest> submitElicitationResponse({
    required String elicitationId,
    required Map<String, Map<String, dynamic>> answers,
    required bool egressAcknowledged,
    bool urlCompleted = false,
  }) async {
    submitCalls++;
    lastSubmittedAck = egressAcknowledged;
    lastSubmittedUrlCompleted = urlCompleted;
    lastSubmittedAnswers = answers;
    if (failSubmitWithInvalidArg) {
      throw const TuringApiException(
        code: 'invalid_argument',
        message: 'server rejected format',
      );
    }
    resolved = true;
    return const McpElicitationRequest(
      elicitationId: 'mcpelicit_1',
      sessionId: 'sess_1',
      runId: 'run_1',
      status: 'submitted',
    );
  }

  @override
  Future<Map<String, dynamic>> createSession({String? title}) =>
      throw UnimplementedError();

  @override
  Future<List<Session>> listSessions({String? after, int limit = 50}) async =>
      const [];

  @override
  Future<Session> getSession({required String sessionId}) async => Session(
    sessionId: sessionId,
    title: 'Analytics chat',
    updatedAt: DateTime.utc(2026, 12, 31),
  );

  @override
  Future<SessionDeletionReceipt> deleteSession({required String sessionId}) =>
      throw UnimplementedError();

  @override
  Future<List<Message>> listMessages({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async => [
    Message(
      messageId: 'm_u1',
      role: 'user',
      content: 'Search analytics',
      sequence: 1,
      createdAt: DateTime.utc(2026, 12, 31, 10, 0),
    ),
    Message(
      messageId: 'm_a1',
      runId: 'run_1',
      role: 'assistant',
      content: 'Started remote search.',
      sequence: 2,
      createdAt: DateTime.utc(2026, 12, 31, 10, 0, 1),
    ),
  ];

  @override
  Future<List<SearchHit>> searchMessages({
    required String query,
    int limit = 20,
  }) async => const [];

  @override
  Future<TuringEventPage> listEvents({
    required String sessionId,
    int? after,
    int limit = 200,
  }) async => const TuringEventPage(events: [], latestSequence: 2);

  @override
  Future<Map<String, dynamic>> sendMessage({
    required String sessionId,
    required String content,
    String? idempotencyKey,
    String? agentId,
    String? modelProvider,
    String? model,
    List<String>? selectedTools,
    dynamic memoryControl,
    dynamic remoteEgressConsent,
  }) => throw UnimplementedError();

  @override
  Future<List<AgentDescriptor>> listAgents() async => const [];

  @override
  Future<List<ToolDescriptor>> listTools() async => const [];

  @override
  Future<ApprovalDetails> getApprovalDetails(
    String approvalId, {
    bool refreshPreview = false,
  }) => throw UnimplementedError();

  @override
  Future<Map<String, dynamic>> approveReviewedApproval(
    ApprovalDetails details, {
    String? comment,
  }) => throw UnimplementedError();

  @override
  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  }) => throw UnimplementedError();
}
