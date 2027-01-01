import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:turing_flutter_app/features/workspace/providers_page.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/external_agent.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/model_provider.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_deletion.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/networking/api_client.dart';

import '../support/no_automations_api.dart';
import '../support/no_integrations_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_team_api.dart';
import '../support/no_telemetry_api.dart';

void main() {
  group('ProvidersPage', () {
    testWidgets(
      'displays Local (DS4, Ollama, local OpenAI-compatible) separately from Cloud Model Providers',
      (tester) async {
        final api = _ProvidersApi(
          localConfig: const LocalEnginesConfig(
            defaultEngineId: localEngineIdDs4,
            engines: [
              LocalEngineDescriptor(
                engineId: localEngineIdDs4,
                kind: LocalEngineKind.ds4,
                displayName: 'DS4',
                model: 'deepseek-r1',
                available: true,
                isDefault: true,
                maxContextTokens: 65536,
                supportsVision: true,
                capabilities: ProviderCapabilitySummary(
                  contextWindowTokens: 65536,
                  maxOutputTokens: 8192,
                  supportedModalities: ['text', 'vision'],
                  supportsTools: true,
                  supportsReasoning: true,
                ),
              ),
              LocalEngineDescriptor(
                engineId: localEngineIdOllama,
                kind: LocalEngineKind.ollama,
                displayName: 'Ollama',
                model: 'qwen2.5:7b',
                available: true,
                maxContextTokens: 32768,
              ),
              LocalEngineDescriptor(
                engineId: localEngineIdOpenAi,
                kind: LocalEngineKind.openaiCompatible,
                displayName: 'LM Studio',
                model: 'llama-3.3-70b',
                available: true,
                maxContextTokens: 131072,
              ),
            ],
          ),
          cloudProviders: const [
            ExternalAgent(
              agentId: 'cloud_1',
              displayName: 'Claude',
              provider: ExternalAgentProvider.anthropic,
              baseUrl: 'https://api.anthropic.com/v1',
              model: 'claude-sonnet-4-5',
              credentialRef: 'anthropic',
              credentialAvailable: true,
            ),
          ],
        );

        await _pumpProviders(tester, api);

        expect(find.text('Providers'), findsOneWidget);
        expect(find.text('Local Model Providers'), findsOneWidget);
        expect(find.text('Stays on your machine'), findsOneWidget);
        expect(find.text('DS4'), findsOneWidget);
        expect(find.text('Ollama'), findsOneWidget);
        expect(find.text('LM Studio'), findsOneWidget);
        expect(find.text('Default'), findsOneWidget);
        expect(find.text('Vision'), findsOneWidget);
        expect(find.text('Reasoning'), findsOneWidget);
        expect(
          find.textContaining('deepseek-r1 · 65,536 ctx · 8,192 out'),
          findsOneWidget,
        );

        expect(find.text('Cloud Model Providers'), findsOneWidget);
        expect(find.text('Messages leave your machine'), findsOneWidget);
        expect(find.text('Claude'), findsOneWidget);
        expect(find.textContaining('api.anthropic.com'), findsOneWidget);

        // Local section appears strictly above Cloud section.
        final localY = tester
            .getTopLeft(find.byKey(const Key('providers-local-section')))
            .dy;
        final cloudY = tester
            .getTopLeft(find.byKey(const Key('providers-cloud-section')))
            .dy;
        expect(localY, lessThan(cloudY));
      },
    );

    testWidgets(
      'surfaces DS4 and Ollama with switch and side-by-side .env hints when unavailable',
      (tester) async {
        final api = _ProvidersApi(
          localConfig: const LocalEnginesConfig(
            defaultEngineId: localEngineIdOllama,
            engines: [
              LocalEngineDescriptor(
                engineId: localEngineIdOllama,
                kind: LocalEngineKind.ollama,
                displayName: 'Ollama',
                model: 'qwen2.5:7b',
                available: true,
                isDefault: true,
              ),
            ],
          ),
        );

        await _pumpProviders(tester, api);

        expect(find.text('Ollama'), findsOneWidget);
        expect(find.text('Available'), findsOneWidget);
        expect(find.text('DS4'), findsOneWidget);
        expect(find.text('Not available'), findsOneWidget);
        expect(
          find.textContaining('./turing engine use ds4 --model <model>'),
          findsOneWidget,
        );
        expect(
          find.textContaining('TURING_DS4_URL / TURING_DS4_MODEL'),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'local engines section handles load error with retry and refreshes cleanly',
      (tester) async {
        final api = _ProvidersApi(
          localConfig: const LocalEnginesConfig(
            defaultEngineId: localEngineIdDs4,
            engines: [
              LocalEngineDescriptor(
                engineId: localEngineIdDs4,
                kind: LocalEngineKind.ds4,
                displayName: 'DS4',
                model: 'deepseek-r1',
                available: true,
                isDefault: true,
              ),
            ],
          ),
        )..localConfigError = StateError('runtime offline');

        await _pumpProviders(tester, api);

        expect(find.text('Could not load local engines'), findsOneWidget);
        expect(api.getLocalEnginesConfigCalls, 1);

        api.localConfigError = null;
        await tester.tap(find.text('Try again'));
        await tester.pumpAndSettle();

        expect(api.getLocalEnginesConfigCalls, 2);
        expect(find.text('DS4'), findsOneWidget);
        expect(find.text('Available'), findsOneWidget);

        await tester.tap(find.byTooltip('Refresh local engines'));
        await tester.pumpAndSettle();
        expect(api.getLocalEnginesConfigCalls, 3);
      },
    );

    testWidgets(
      'renders additionalSections below CloudModelProvidersSection for Wave 3A extension',
      (tester) async {
        final api = _ProvidersApi();
        await _pumpProviders(
          tester,
          api,
          additionalSections: const [
            ProvidersSectionHeader(
              key: Key('wave3a-harnesses-slot'),
              icon: Icons.terminal_outlined,
              iconColor: Colors.purple,
              title: 'Cloud Agent Providers',
              badgeLabel: 'Harnesses',
              badgeColor: Colors.purple,
              subtitle: 'Extension slot test.',
            ),
          ],
        );

        expect(find.byKey(const Key('wave3a-harnesses-slot')), findsOneWidget);
        final cloudBottom = tester
            .getBottomLeft(find.byKey(const Key('providers-cloud-section')))
            .dy;
        final extTop = tester
            .getTopLeft(find.byKey(const Key('wave3a-harnesses-slot')))
            .dy;
        expect(extTop, greaterThanOrEqualTo(cloudBottom));
      },
    );

    for (final size in const [
      Size(360, 780),
      Size(390, 844),
      Size(740, 360),
    ]) {
      testWidgets(
        'fits compact mobile viewport ${size.width}x${size.height} without overflow',
        (tester) async {
          final api = _ProvidersApi(
            localConfig: LocalEnginesConfig(
              defaultEngineId: localEngineIdDs4,
              engines: [
                LocalEngineDescriptor(
                  engineId: localEngineIdDs4,
                  kind: LocalEngineKind.ds4,
                  displayName: 'W' * 64,
                  model: 'deepseek-r1-distill-qwen-32b',
                  available: true,
                  isDefault: true,
                  maxContextTokens: 65536,
                  supportsVision: true,
                ),
              ],
            ),
            cloudProviders: const [
              ExternalAgent(
                agentId: 'cloud_long',
                displayName:
                    'A very long cloud model provider name that must ellipsize',
                provider: ExternalAgentProvider.anthropic,
                baseUrl: 'https://api.anthropic.com/v1',
                model: 'claude-sonnet-4-5',
                credentialRef: 'anthropic_prod_key',
                credentialAvailable: false,
              ),
            ],
          );

          await _pumpProviders(tester, api, size: size);
          expect(tester.takeException(), isNull);
        },
      );
    }
  });
}

Future<void> _pumpProviders(
  WidgetTester tester,
  _ProvidersApi api, {
  Size size = const Size(1200, 900),
  List<Widget> additionalSections = const [],
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(
        body: ProvidersPage(
          apiClient: api,
          additionalSections: additionalSections,
        ),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

class _ProvidersApi extends TuringApi
    with
        NoSkillsApi,
        NoIntegrationsApi,
        NoSessionLifecycleApi,
        NoAutomationsApi,
        NoTeamApi,
        NoTelemetryApi {
  _ProvidersApi({
    this.localConfig = const LocalEnginesConfig(),
    List<ExternalAgent> cloudProviders = const [],
  }) : _cloudProviders = List<ExternalAgent>.of(cloudProviders);

  final LocalEnginesConfig localConfig;
  final List<ExternalAgent> _cloudProviders;
  Object? localConfigError;
  int getLocalEnginesConfigCalls = 0;

  @override
  Future<LocalEnginesConfig> getLocalEnginesConfig() async {
    getLocalEnginesConfigCalls++;
    final error = localConfigError;
    if (error != null) throw error;
    return localConfig;
  }

  @override
  Future<List<ExternalAgent>> listExternalAgents() async =>
      List.unmodifiable(_cloudProviders);

  @override
  Future<ExternalAgent> createExternalAgent({
    required String displayName,
    required ExternalAgentProvider provider,
    required String baseUrl,
    required String model,
    required String credentialRef,
    ExternalAgentWireProtocol wireProtocol = ExternalAgentWireProtocol.auto,
    int contextWindowTokens = 0,
    int maxOutputTokens = 0,
    bool supportsVision = false,
  }) async {
    final created = ExternalAgent(
      agentId: 'cloud_${_cloudProviders.length + 1}',
      displayName: displayName,
      provider: provider,
      baseUrl: baseUrl,
      model: model,
      credentialRef: credentialRef,
      credentialAvailable: true,
      wireProtocol: wireProtocol,
      contextWindowTokens: contextWindowTokens,
      maxOutputTokens: maxOutputTokens,
      supportsVision: supportsVision,
    );
    _cloudProviders.add(created);
    return created;
  }

  @override
  Future<ExternalAgent> updateExternalAgent({
    required String agentId,
    required String displayName,
    required ExternalAgentProvider provider,
    required String baseUrl,
    required String model,
    required String credentialRef,
    ExternalAgentWireProtocol wireProtocol = ExternalAgentWireProtocol.auto,
    int contextWindowTokens = 0,
    int maxOutputTokens = 0,
    bool supportsVision = false,
  }) async {
    final updated = ExternalAgent(
      agentId: agentId,
      displayName: displayName,
      provider: provider,
      baseUrl: baseUrl,
      model: model,
      credentialRef: credentialRef,
      credentialAvailable: true,
      wireProtocol: wireProtocol,
      contextWindowTokens: contextWindowTokens,
      maxOutputTokens: maxOutputTokens,
      supportsVision: supportsVision,
    );
    final idx = _cloudProviders.indexWhere((a) => a.agentId == agentId);
    if (idx >= 0) _cloudProviders[idx] = updated;
    return updated;
  }

  @override
  Future<void> deleteExternalAgent({required String agentId}) async {
    _cloudProviders.removeWhere((a) => a.agentId == agentId);
  }

  @override
  Future<ExternalAgent?> getSessionAgent({required String sessionId}) async =>
      null;

  @override
  Future<ExternalAgent?> setSessionAgent({
    required String sessionId,
    required String agentId,
  }) async => null;

  @override
  Future<ExternalAgent?> clearSessionAgent({required String sessionId}) async =>
      null;

  @override
  Future<List<AgentDescriptor>> listAgents() async => const [];

  @override
  Future<List<ToolDescriptor>> listTools() async => const [];

  @override
  Future<Map<String, dynamic>> createSession({String? title}) async => {
    'sessionId': 's1',
    'createdAt': '2026-01-01T00:00:00Z',
  };

  @override
  Future<List<Session>> listSessions({int limit = 50, String? after}) async =>
      const [];

  @override
  Future<Session> getSession({required String sessionId}) async => Session(
    sessionId: sessionId,
    title: 'Test',
    updatedAt: DateTime.utc(2026),
  );

  @override
  Future<SessionDeletionReceipt> deleteSession({
    required String sessionId,
  }) async => SessionDeletionReceipt(
    sessionId: sessionId,
    state: SessionDeletionState.completed,
    retryable: false,
    lifecycleVersion: 1,
  );

  @override
  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  }) async => const {};

  @override
  Future<TuringEventPage> listEvents({
    required String sessionId,
    int? after,
    int limit = 500,
  }) async => const TuringEventPage(events: [], latestSequence: 0);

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
  Future<Map<String, dynamic>> sendMessage({
    required String sessionId,
    required String content,
    String modelProvider = 'ollama',
    String? idempotencyKey,
  }) async => const {};
}
