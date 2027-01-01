import 'package:flutter_test/flutter_test.dart';
import 'package:fixnum/fixnum.dart';
import 'package:grpc/grpc.dart' as grpc;
import 'package:protobuf/protobuf.dart' as pb;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as timestamppb;
import 'package:turing_flutter_app/generated/turing/v1/a2a.pb.dart' as a2apb;
import 'package:turing_flutter_app/generated/turing/v1/a2a.pbgrpc.dart'
    as a2agrpc;
import 'package:turing_flutter_app/generated/turing/v1/agents.pb.dart'
    as agentpb;
import 'package:turing_flutter_app/generated/turing/v1/agents.pbgrpc.dart'
    as agentgrpc;
import 'package:turing_flutter_app/generated/turing/v1/chat.pb.dart' as chatpb;
import 'package:turing_flutter_app/generated/turing/v1/chat.pbgrpc.dart'
    as chatgrpc;
import 'package:turing_flutter_app/generated/turing/v1/common.pb.dart'
    as commonpb;
import 'package:turing_flutter_app/generated/turing/v1/events.pb.dart'
    as eventpb;
import 'package:turing_flutter_app/generated/turing/v1/events.pbgrpc.dart'
    as eventgrpc;
import 'package:turing_flutter_app/generated/turing/v1/harnesses.pb.dart'
    as harnesspb;
import 'package:turing_flutter_app/generated/turing/v1/harnesses.pbgrpc.dart'
    as harnessgrpc;
import 'package:turing_flutter_app/generated/turing/v1/health.pb.dart'
    as healthpb;
import 'package:turing_flutter_app/generated/turing/v1/health.pbgrpc.dart'
    as healthgrpc;
import 'package:turing_flutter_app/generated/turing/v1/mcp.pb.dart' as mcppb;
import 'package:turing_flutter_app/generated/turing/v1/mcp.pbgrpc.dart'
    as mcpgrpc;
import 'package:turing_flutter_app/generated/turing/v1/sessions.pb.dart'
    as sessionpb;
import 'package:turing_flutter_app/generated/turing/v1/sessions.pbgrpc.dart'
    as sessiongrpc;
import 'package:turing_flutter_app/models/a2a_peer.dart';
import 'package:turing_flutter_app/models/agent_harness.dart';
import 'package:turing_flutter_app/models/external_agent.dart';
import 'package:turing_flutter_app/models/mcp_server.dart';
import 'package:turing_flutter_app/models/model_provider.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_page.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/grpc_client.dart';

void main() {
  test('adds bearer token metadata', () {
    final metadata = GrpcAuthMetadata(apiKey: 'client-key').headers();

    expect(metadata['authorization'], 'Bearer client-key');
  });

  group('checkHealth', () {
    Future<TuringGrpcApi> startHealthApi(_FakeHealthService service) async {
      final server = grpc.Server.create(services: [service]);
      await server.serve(address: '127.0.0.1', port: 0);
      final channel = grpc.ClientChannel(
        '127.0.0.1',
        port: server.port!,
        options: const grpc.ChannelOptions(
          credentials: grpc.ChannelCredentials.insecure(),
        ),
      );
      addTearDown(() async {
        await channel.shutdown();
        await server.shutdown();
      });
      return TuringGrpcApi(
        baseUrl: 'http://127.0.0.1:${server.port}',
        apiKey: 'client-key',
        channel: channel,
      );
    }

    test('returns ok, version, and schemaVersion with bearer auth', () async {
      final service = _FakeHealthService(
        ok: true,
        serverVersion: '1.0.0-go',
        schemaVersion: '0033',
      );
      final api = await startHealthApi(service);

      final result = await api.checkHealth();
      expect(result.ok, isTrue);
      expect(result.version, '1.0.0-go');
      expect(result.schemaVersion, '0033');
      expect(service.lastAuthHeader, 'Bearer client-key');
    });

    test('falls back cleanly when Version RPC fails', () async {
      final service = _FakeHealthService(ok: true, failVersion: true);
      final api = await startHealthApi(service);

      final result = await api.checkHealth();
      expect(result.ok, isTrue);
      expect(result.version, isEmpty);
      expect(result.schemaVersion, isEmpty);
    });

    test('maps Check gRPC failures to TuringApiException', () async {
      final service = _FakeHealthService(
        ok: false,
        checkError: const grpc.GrpcError.unauthenticated('bad key'),
      );
      final api = await startHealthApi(service);

      await expectLater(
        api.checkHealth(),
        throwsA(
          isA<TuringApiException>().having(
            (e) => e.message,
            'message',
            'bad key',
          ),
        ),
      );
    });
  });

  test('prepareRemoteEgress maps every disclosed skill field', () async {
    final service = _RemoteEgressChatService();
    final server = grpc.Server.create(services: [service]);
    await server.serve(address: '127.0.0.1', port: 0);
    final channel = grpc.ClientChannel(
      '127.0.0.1',
      port: server.port!,
      options: const grpc.ChannelOptions(
        credentials: grpc.ChannelCredentials.insecure(),
      ),
    );
    addTearDown(() async {
      await channel.shutdown();
      await server.shutdown();
    });
    final api = TuringGrpcApi(
      baseUrl: 'http://127.0.0.1:${server.port}',
      apiKey: 'client-key',
      channel: channel,
    );

    final disclosure = await api.prepareRemoteEgress(
      sessionId: 'session-1',
      content: 'hello',
      idempotencyKey: 'idem-1',
    );

    expect(disclosure, isNotNull);
    expect(disclosure!.skills, hasLength(2));
    expect(disclosure.skills[0].skillId, 'writing/brief');
    expect(disclosure.skills[0].displayName, 'Brief Writer');
    expect(disclosure.skills[0].bodyMayBeSent, isTrue);
    expect(disclosure.skills[1].skillId, 'ops/locked');
    expect(disclosure.skills[1].displayName, 'Locked Skill');
    expect(disclosure.skills[1].bodyMayBeSent, isFalse);
    expect(disclosure.a2aPeers, hasLength(1));
    expect(disclosure.a2aPeers.single.peerId, 'a2a_1');
    expect(disclosure.a2aPeers.single.peerName, 'weather-bot');
    expect(disclosure.a2aPeers.single.displayName, 'Weather Bot');
    expect(disclosure.a2aPeers.single.endpoint, 'https://weather.example/a2a');
    expect(disclosure.a2aPeers.single.endpointHost, 'weather.example');
    expect(disclosure.a2aPeers.single.toolName, 'a2a.weather-bot');
  });

  test(
    'listMessages forwards the before anchor with a bounded deadline',
    () async {
      final service = _CapturingSessionService();
      final server = grpc.Server.create(services: [service]);
      await server.serve(address: '127.0.0.1', port: 0);
      final channel = grpc.ClientChannel(
        '127.0.0.1',
        port: server.port!,
        options: const grpc.ChannelOptions(
          credentials: grpc.ChannelCredentials.insecure(),
        ),
      );
      addTearDown(() async {
        await channel.shutdown();
        await server.shutdown();
      });
      final api = TuringGrpcApi(
        baseUrl: 'http://127.0.0.1:${server.port}',
        apiKey: 'client-key',
        channel: channel,
      );

      final startedAt = DateTime.now();
      await api.listMessages(
        sessionId: 'session-1',
        limit: 25,
        before: 'message-anchor',
      );

      expect(service.listMessagesRequest?.sessionId, 'session-1');
      expect(service.listMessagesRequest?.limit, 25);
      expect(service.listMessagesRequest?.beforeMessageId, 'message-anchor');
      expect(service.listMessagesDeadline, isNotNull);
      expect(service.listMessagesDeadline!.isAfter(startedAt), isTrue);
      expect(
        service.listMessagesDeadline!.difference(startedAt),
        lessThanOrEqualTo(const Duration(seconds: 11)),
      );
    },
  );

  test(
    'getLocalEngine names the engine serving the local default model',
    () async {
      final service = _CapturingSessionService()
        ..configResponse = sessionpb.GetConfigResponse(
          providers: [
            commonpb.ProviderConfig(
              provider: commonpb.ModelProvider.MODEL_PROVIDER_OLLAMA,
              enabled: true,
              defaultModel: 'deepseek-chat',
              models: [
                commonpb.ModelCapability(model: 'qwen3:8b', engine: 'Ollama'),
                commonpb.ModelCapability(model: 'deepseek-chat', engine: 'ds4'),
              ],
            ),
          ],
        );
      final api = await _startSessionApi(service);

      final engine = await api.getLocalEngine();

      expect(engine?.label, 'ds4');
      expect(engine?.model, 'deepseek-chat');
    },
  );

  test('getLocalEngine is null when nothing serves the local route', () async {
    final service = _CapturingSessionService()
      ..configResponse = sessionpb.GetConfigResponse(
        providers: [
          commonpb.ProviderConfig(
            provider: commonpb.ModelProvider.MODEL_PROVIDER_OLLAMA,
          ),
        ],
      );
    final api = await _startSessionApi(service);

    expect(await api.getLocalEngine(), isNull);
  });

  test(
    'getLocalEnginesConfig maps localEngines, capabilities, and defaultLocalEngineId',
    () async {
      final service = _CapturingSessionService()
        ..configResponse = sessionpb.GetConfigResponse(
          defaultLocalEngineId: localEngineIdDs4,
          localEngines: [
            commonpb.LocalEngineDescriptor(
              engineId: localEngineIdDs4,
              kind: commonpb.LocalEngineKind.LOCAL_ENGINE_KIND_DS4,
              displayName: 'DS4',
              model: 'deepseek-r1',
              available: true,
              isDefault: true,
              maxContextTokens: 65536,
              supportsVision: true,
              capabilities: commonpb.ProviderCapabilityRecord(
                version: 1,
                source: commonpb.CapabilitySource.CAPABILITY_SOURCE_DISCOVERED,
                contextWindowTokens: 65536,
                maxOutputTokens: 8192,
                supportedModalities: [
                  commonpb.ModelModality.MODEL_MODALITY_TEXT,
                  commonpb.ModelModality.MODEL_MODALITY_VISION,
                ],
                supportsTools: true,
                supportsNativeUsage: true,
                reasoning: commonpb.ReasoningCapability(supported: true),
              ),
            ),
            commonpb.LocalEngineDescriptor(
              engineId: localEngineIdOllama,
              kind: commonpb.LocalEngineKind.LOCAL_ENGINE_KIND_OLLAMA,
              displayName: 'Ollama',
              model: 'qwen2.5:7b',
              available: true,
              isDefault: false,
              maxContextTokens: 32768,
            ),
            commonpb.LocalEngineDescriptor(
              engineId: localEngineIdOpenAi,
              kind: commonpb.LocalEngineKind.LOCAL_ENGINE_KIND_OPENAI_COMPATIBLE,
              displayName: 'llama.cpp',
              model: 'llama-3.3',
              available: false,
            ),
          ],
        );
      final api = await _startSessionApi(service);

      final config = await api.getLocalEnginesConfig();

      expect(config.defaultEngineId, localEngineIdDs4);
      expect(config.engines, hasLength(3));
      final ds4 = config.engineById(localEngineIdDs4)!;
      expect(ds4.kind, LocalEngineKind.ds4);
      expect(ds4.displayName, 'DS4');
      expect(ds4.model, 'deepseek-r1');
      expect(ds4.available, isTrue);
      expect(ds4.isDefault, isTrue);
      expect(ds4.maxContextTokens, 65536);
      expect(ds4.supportsVision, isTrue);
      expect(ds4.capabilities?.supportsReasoning, isTrue);
      expect(ds4.capabilities?.supportedModalities, ['text', 'vision']);
      final ollama = config.engineById(localEngineIdOllama)!;
      expect(ollama.kind, LocalEngineKind.ollama);
      expect(ollama.available, isTrue);
      final localOpenAi = config.engineById(localEngineIdOpenAi)!;
      expect(localOpenAi.kind, LocalEngineKind.openaiCompatible);
      expect(localOpenAi.available, isFalse);
    },
  );

  test(
    'getSessionLocalEngine, setSessionLocalEngine, and clearSessionLocalEngine map RPCs',
    () async {
      final service = _CapturingSessionService()
        ..sessionLocalEngineResponse = sessionpb.SessionLocalEngineResponse(
          localEngineId: localEngineIdDs4,
          effectiveLocalEngineId: localEngineIdDs4,
          engine: commonpb.LocalEngineDescriptor(
            engineId: localEngineIdDs4,
            kind: commonpb.LocalEngineKind.LOCAL_ENGINE_KIND_DS4,
            displayName: 'DS4',
            model: 'deepseek-r1',
            available: true,
          ),
        );
      final api = await _startSessionApi(service);

      final initial = await api.getSessionLocalEngine(sessionId: 'sess-1');
      expect(service.getSessionLocalEngineRequest?.sessionId, 'sess-1');
      expect(service.getSessionLocalEngineDeadline, isNotNull);
      expect(initial.localEngineId, localEngineIdDs4);
      expect(initial.effectiveLocalEngineId, localEngineIdDs4);
      expect(initial.engine?.displayName, 'DS4');

      final set = await api.setSessionLocalEngine(
        sessionId: 'sess-1',
        localEngineId: localEngineIdOllama,
      );
      expect(service.setSessionLocalEngineRequest?.sessionId, 'sess-1');
      expect(
        service.setSessionLocalEngineRequest?.localEngineId,
        localEngineIdOllama,
      );
      expect(set.localEngineId, localEngineIdOllama);
      expect(set.effectiveDisplayLabel, 'Ollama');

      final cleared = await api.clearSessionLocalEngine(sessionId: 'sess-1');
      expect(service.clearSessionLocalEngineRequest?.sessionId, 'sess-1');
      expect(cleared.localEngineId, isEmpty);
      expect(cleared.effectiveLocalEngineId, localEngineIdDs4);
    },
  );

  test(
    'sendMessage and prepareRemoteEgress forward localEngineId only for local provider',
    () async {
      final chat = _LocalEngineCapturingChatService();
      final server = grpc.Server.create(services: [chat]);
      await server.serve(address: '127.0.0.1', port: 0);
      final channel = grpc.ClientChannel(
        '127.0.0.1',
        port: server.port!,
        options: const grpc.ChannelOptions(
          credentials: grpc.ChannelCredentials.insecure(),
        ),
      );
      addTearDown(() async {
        await channel.shutdown();
        await server.shutdown();
      });
      final api = TuringGrpcApi(
        baseUrl: 'http://127.0.0.1:${server.port}',
        apiKey: 'client-key',
        channel: channel,
      );

      await api.prepareRemoteEgressWithAttachments(
        sessionId: 'sess-1',
        content: 'hello',
        modelProvider: localModelProvider,
        idempotencyKey: 'idem-1',
        localEngineId: localEngineIdDs4,
      );
      expect(chat.lastPrepareRequest?.localEngineId, localEngineIdDs4);

      await api.sendMessageWithAttachments(
        sessionId: 'sess-1',
        content: 'hello',
        modelProvider: localModelProvider,
        idempotencyKey: 'idem-1',
        localEngineId: localEngineIdDs4,
      );
      expect(chat.lastSendRequest?.localEngineId, localEngineIdDs4);

      // Cloud provider must never send localEngineId on either prepare or send.
      await api.prepareRemoteEgressWithAttachments(
        sessionId: 'sess-1',
        content: 'hello cloud',
        modelProvider: cloudOpenAiCompatibleProvider,
        idempotencyKey: 'idem-2',
        localEngineId: localEngineIdDs4,
      );
      expect(chat.lastPrepareRequest?.localEngineId, isEmpty);

      await api.sendMessageWithAttachments(
        sessionId: 'sess-1',
        content: 'hello cloud',
        modelProvider: cloudOpenAiCompatibleProvider,
        idempotencyKey: 'idem-2',
        localEngineId: localEngineIdDs4,
      );
      expect(chat.lastSendRequest?.localEngineId, isEmpty);
    },
  );

  test(
    'getLocalEnginesConfig falls back to legacy providers when localEngines is empty',
    () async {
      final service = _CapturingSessionService()
        ..configResponse = sessionpb.GetConfigResponse(
          providers: [
            commonpb.ProviderConfig(
              provider: commonpb.ModelProvider.MODEL_PROVIDER_OLLAMA,
              enabled: true,
              defaultModel: 'deepseek-r1',
              models: [
                commonpb.ModelCapability(
                  model: 'deepseek-r1',
                  engine: 'DS4',
                  maxContextTokens: 65536,
                  supportsVision: true,
                ),
              ],
            ),
          ],
        );
      final api = await _startSessionApi(service);

      final config = await api.getLocalEnginesConfig();
      expect(config.defaultEngineId, localEngineIdDs4);
      expect(config.engines, hasLength(1));
      expect(config.engines.single.kind, LocalEngineKind.ds4);
      expect(config.engines.single.displayName, 'DS4');
      expect(config.engines.single.model, 'deepseek-r1');
      expect(config.engines.single.maxContextTokens, 65536);
      expect(config.engines.single.supportsVision, isTrue);
    },
  );

  test('getSession forwards the session id with a bounded deadline', () async {
    final service = _CapturingSessionService();
    final server = grpc.Server.create(services: [service]);
    await server.serve(address: '127.0.0.1', port: 0);
    final channel = grpc.ClientChannel(
      '127.0.0.1',
      port: server.port!,
      options: const grpc.ChannelOptions(
        credentials: grpc.ChannelCredentials.insecure(),
      ),
    );
    addTearDown(() async {
      await channel.shutdown();
      await server.shutdown();
    });
    final api = TuringGrpcApi(
      baseUrl: 'http://127.0.0.1:${server.port}',
      apiKey: 'client-key',
      channel: channel,
    );

    final startedAt = DateTime.now();
    final session = await api.getSession(sessionId: 'session-42');

    expect(service.getSessionRequest?.sessionId, 'session-42');
    expect(service.getSessionDeadline, isNotNull);
    expect(service.getSessionDeadline!.isAfter(startedAt), isTrue);
    expect(
      service.getSessionDeadline!.difference(startedAt),
      lessThanOrEqualTo(const Duration(seconds: 11)),
    );
    expect(session.sessionId, 'session-42');
    expect(session.title, 'Search target');
    expect(session.status, SessionStatus.active);
    expect(session.updatedAt, DateTime.utc(2026, 8, 13, 12, 34, 56));
  });

  test(
    'listSessionPage preserves filter, cursor, page, and nanoseconds',
    () async {
      final service = _CapturingSessionService();
      final server = grpc.Server.create(services: [service]);
      await server.serve(address: '127.0.0.1', port: 0);
      final channel = grpc.ClientChannel(
        '127.0.0.1',
        port: server.port!,
        options: const grpc.ChannelOptions(
          credentials: grpc.ChannelCredentials.insecure(),
        ),
      );
      addTearDown(() async {
        await channel.shutdown();
        await server.shutdown();
      });
      final api = TuringGrpcApi(
        baseUrl: 'http://127.0.0.1:${server.port}',
        apiKey: 'client-key',
        channel: channel,
      );

      final page = await api.listSessionPage(
        filter: SessionListFilter.archived,
        limit: 25,
        cursor: 'cursor-before',
      );

      expect(service.listSessionsRequest?.page.limit, 25);
      expect(service.listSessionsRequest?.page.cursor, 'cursor-before');
      expect(
        service.listSessionsRequest?.filter,
        sessionpb.SessionListFilter.SESSION_LIST_FILTER_ARCHIVED,
      );
      expect(page.sessions.single.status, SessionStatus.archived);
      expect(page.sessions.single.updatedAtNanoseconds, 1000000900);
      expect(page.nextCursor, 'cursor-next');
    },
  );

  test('session lifecycle methods return authoritative snapshots', () async {
    final service = _CapturingSessionService();
    final server = grpc.Server.create(services: [service]);
    await server.serve(address: '127.0.0.1', port: 0);
    final channel = grpc.ClientChannel(
      '127.0.0.1',
      port: server.port!,
      options: const grpc.ChannelOptions(
        credentials: grpc.ChannelCredentials.insecure(),
      ),
    );
    addTearDown(() async {
      await channel.shutdown();
      await server.shutdown();
    });
    final api = TuringGrpcApi(
      baseUrl: 'http://127.0.0.1:${server.port}',
      apiKey: 'client-key',
      channel: channel,
    );

    final renamed = await api.renameSession(
      sessionId: 'session-42',
      title: 'Renamed',
    );
    final archived = await api.archiveSession(sessionId: 'session-42');
    final restored = await api.restoreSession(sessionId: 'session-42');

    expect(service.renameSessionRequest?.title, 'Renamed');
    expect(service.archiveSessionRequest?.sessionId, 'session-42');
    expect(service.restoreSessionRequest?.sessionId, 'session-42');
    expect(renamed.title, 'Renamed');
    expect(archived.status, SessionStatus.archived);
    expect(restored.status, SessionStatus.active);
  });

  test('createSession preserves timestamp nanoseconds for ordering', () async {
    final service = _CapturingSessionService();
    final server = grpc.Server.create(services: [service]);
    await server.serve(address: '127.0.0.1', port: 0);
    final channel = grpc.ClientChannel(
      '127.0.0.1',
      port: server.port!,
      options: const grpc.ChannelOptions(
        credentials: grpc.ChannelCredentials.insecure(),
      ),
    );
    addTearDown(() async {
      await channel.shutdown();
      await server.shutdown();
    });
    final api = TuringGrpcApi(
      baseUrl: 'http://127.0.0.1:${server.port}',
      apiKey: 'client-key',
      channel: channel,
    );

    final created = await api.createSession();

    expect(created['sessionId'], 'session-created');
    expect(created['createdAtNanoseconds'], 1000000900);
  });

  test('searchMessages requests hit format and preserves the raw query, empty session filter, limit, and bounded deadline', () async {
    final service = _CapturingSessionService();
    service.searchMessagesResponse = sessionpb.SearchMessagesResponse(
      hits: [
        sessionpb.SearchHit(
          message: commonpb.Message(
            messageId: 'message-42',
            sessionId: 'session-42',
            runId: 'run-42',
            role: commonpb.MessageRole.MESSAGE_ROLE_ASSISTANT,
            content: 'hello  there',
            sequence: Int64(99),
            createdAt: timestamppb.Timestamp.fromDateTime(
              DateTime.utc(2026, 8, 13, 12, 35, 56),
            ),
          ),
          score: 0.5,
          snippet: 'hello  there',
        ),
      ],
    );
    final api = await _startSessionApi(service);

    final startedAt = DateTime.now();
    final hits = await api.searchMessages(query: 'hello  there', limit: 25);

    expect(service.searchMessagesCallCount, 1);
    expect(service.searchMessagesRequest?.query, 'hello  there');
    expect(service.searchMessagesRequest?.sessionId, '');
    expect(service.searchMessagesRequest?.limit, 25);
    expect(
      service.searchMessagesRequest?.responseFormat,
      sessionpb
          .SearchMessagesResponseFormat
          .SEARCH_MESSAGES_RESPONSE_FORMAT_HITS,
    );
    expect(service.searchMessagesDeadline, isNotNull);
    expect(service.searchMessagesDeadline!.isAfter(startedAt), isTrue);
    expect(
      service.searchMessagesDeadline!.difference(startedAt),
      lessThanOrEqualTo(const Duration(seconds: 11)),
    );
    expect(hits, hasLength(1));
    expect(hits.single.sessionId, 'session-42');
    expect(hits.single.score, 0.5);
    expect(hits.single.snippet, 'hello  there');
    expect(hits.single.message.messageId, 'message-42');
    expect(hits.single.message.runId, 'run-42');
    expect(hits.single.message.role, 'assistant');
    expect(hits.single.message.content, 'hello  there');
    expect(hits.single.message.sequence, 99);
    expect(
      hits.single.message.createdAt,
      DateTime.utc(2026, 8, 13, 12, 35, 56),
    );
  });

  // The server ranks hits and the client must render that exact order: it may
  // not drop, reorder, or reverse rows on the way to the search list.
  test(
    'searchMessages preserves server hit order across every canonical hit',
    () async {
      final service = _CapturingSessionService();
      service.searchMessagesResponse = sessionpb.SearchMessagesResponse(
        hits: [
          sessionpb.SearchHit(
            message: commonpb.Message(
              messageId: 'message-top',
              sessionId: 'session-a',
              role: commonpb.MessageRole.MESSAGE_ROLE_USER,
              content: 'top  needle',
              sequence: Int64(1),
              createdAt: timestamppb.Timestamp.fromDateTime(
                DateTime.utc(2026, 8, 13, 12, 35, 56),
              ),
            ),
            score: 0.91,
            snippet: 'top  needle snippet',
          ),
          sessionpb.SearchHit(
            message: commonpb.Message(
              messageId: 'message-middle',
              sessionId: 'session-b',
              role: commonpb.MessageRole.MESSAGE_ROLE_ASSISTANT,
              content: 'middle needle',
              sequence: Int64(2),
              createdAt: timestamppb.Timestamp.fromDateTime(
                DateTime.utc(2026, 8, 13, 12, 36, 56),
              ),
            ),
            score: 0.52,
            snippet: 'middle needle snippet',
          ),
          sessionpb.SearchHit(
            message: commonpb.Message(
              messageId: 'message-bottom',
              sessionId: 'session-c',
              role: commonpb.MessageRole.MESSAGE_ROLE_USER,
              content: 'bottom needle',
              sequence: Int64(3),
              createdAt: timestamppb.Timestamp.fromDateTime(
                DateTime.utc(2026, 8, 13, 12, 37, 56),
              ),
            ),
            score: 0.13,
            snippet: 'bottom needle snippet',
          ),
        ],
      );
      final api = await _startSessionApi(service);

      final hits = await api.searchMessages(query: 'needle');

      expect(service.searchMessagesCallCount, 1);
      expect(hits, hasLength(3));
      expect(hits.map((hit) => hit.message.messageId).toList(), <String>[
        'message-top',
        'message-middle',
        'message-bottom',
      ]);
      expect(hits.map((hit) => hit.sessionId).toList(), <String>[
        'session-a',
        'session-b',
        'session-c',
      ]);
      expect(hits.map((hit) => hit.score).toList(), <double>[0.91, 0.52, 0.13]);
      expect(hits.map((hit) => hit.snippet).toList(), <String>[
        'top  needle snippet',
        'middle needle snippet',
        'bottom needle snippet',
      ]);
      expect(hits.map((hit) => hit.message.content).toList(), <String>[
        'top  needle',
        'middle needle',
        'bottom needle',
      ]);
    },
  );

  // A nonconforming server may echo the same result in both arrays. Hits win
  // outright: concatenating would double every row in the search list.
  test('searchMessages prefers hits and ignores duplicate messages', () async {
    final duplicated = commonpb.Message(
      messageId: 'message-42',
      sessionId: 'session-42',
      role: commonpb.MessageRole.MESSAGE_ROLE_ASSISTANT,
      content: 'hello  there',
      sequence: Int64(99),
      createdAt: timestamppb.Timestamp.fromDateTime(
        DateTime.utc(2026, 8, 13, 12, 35, 56),
      ),
    );
    final service = _CapturingSessionService();
    service.searchMessagesResponse = sessionpb.SearchMessagesResponse(
      hits: [
        sessionpb.SearchHit(
          message: duplicated,
          score: 0.25,
          snippet: 'hello  there',
        ),
      ],
      messages: [
        duplicated,
        commonpb.Message(
          messageId: 'message-43',
          sessionId: 'session-43',
          role: commonpb.MessageRole.MESSAGE_ROLE_USER,
          content: 'stale legacy row',
          sequence: Int64(100),
          createdAt: timestamppb.Timestamp.fromDateTime(
            DateTime.utc(2026, 8, 13, 12, 36, 56),
          ),
        ),
      ],
    );
    final api = await _startSessionApi(service);

    final hits = await api.searchMessages(query: 'hello  there');

    expect(service.searchMessagesCallCount, 1);
    expect(hits, hasLength(1));
    expect(hits.single.message.messageId, 'message-42');
    expect(hits.single.score, 0.25);
    expect(hits.single.snippet, 'hello  there');
  });

  test('searchMessages maps an old-server messages-only response through legacy fallback', () async {
    final service = _CapturingSessionService();
    service.searchMessagesResponse = sessionpb.SearchMessagesResponse(
      messages: [
        commonpb.Message(
          messageId: 'message-1',
          sessionId: 'session-1',
          runId: 'run-1',
          role: commonpb.MessageRole.MESSAGE_ROLE_USER,
          content: 'first  legacy',
          sequence: Int64(1),
          createdAt: timestamppb.Timestamp.fromDateTime(
            DateTime.utc(2026, 8, 13, 12, 30),
          ),
        ),
        commonpb.Message(
          messageId: 'message-2',
          sessionId: 'session-2',
          role: commonpb.MessageRole.MESSAGE_ROLE_ASSISTANT,
          content: 'second legacy',
          sequence: Int64(2),
          createdAt: timestamppb.Timestamp.fromDateTime(
            DateTime.utc(2026, 8, 13, 12, 31),
          ),
        ),
      ],
    );
    final api = await _startSessionApi(service);

    final hits = await api.searchMessages(query: 'legacy');

    expect(service.searchMessagesCallCount, 1);
    expect(hits.map((hit) => hit.message.messageId).toList(), <String>[
      'message-1',
      'message-2',
    ]);
    expect(hits.map((hit) => hit.sessionId).toList(), <String>[
      'session-1',
      'session-2',
    ]);
    expect(hits.every((hit) => hit.score == null), isTrue);
    expect(hits.every((hit) => hit.snippet == null), isTrue);
    expect(hits.first.message.runId, 'run-1');
    expect(hits.first.message.role, 'user');
    expect(hits.first.message.content, 'first  legacy');
    expect(hits.first.message.sequence, 1);
    expect(hits.first.message.createdAt, DateTime.utc(2026, 8, 13, 12, 30));
    expect(hits.last.message.runId, isNull);
    expect(hits.last.message.role, 'assistant');
    expect(hits.last.message.content, 'second legacy');
    expect(hits.last.message.sequence, 2);
    expect(hits.last.message.createdAt, DateTime.utc(2026, 8, 13, 12, 31));
  });

  test('searchMessages returns empty when both arrays are empty', () async {
    final service = _CapturingSessionService();
    service.searchMessagesResponse = sessionpb.SearchMessagesResponse();
    final api = await _startSessionApi(service);

    final hits = await api.searchMessages(query: 'no  results');

    expect(service.searchMessagesCallCount, 1);
    expect(hits, isEmpty);
  });

  // Callers group and sort hits without owning the list, so both branches must
  // hand back a fixed-length result rather than a mutable buffer.
  test(
    'searchMessages returns fixed-length lists from both branches',
    () async {
      final service = _CapturingSessionService();
      final message = commonpb.Message(
        messageId: 'message-42',
        sessionId: 'session-42',
        role: commonpb.MessageRole.MESSAGE_ROLE_USER,
        content: 'needle',
        sequence: Int64(1),
        createdAt: timestamppb.Timestamp.fromDateTime(
          DateTime.utc(2026, 8, 13, 12, 35, 56),
        ),
      );
      service.searchMessagesResponse = sessionpb.SearchMessagesResponse(
        hits: [
          sessionpb.SearchHit(message: message, score: 0.5, snippet: 'needle'),
        ],
      );
      final api = await _startSessionApi(service);

      final canonical = await api.searchMessages(query: 'needle');
      expect(
        () => canonical.add(canonical.single),
        throwsA(isA<UnsupportedError>()),
      );

      service.searchMessagesResponse = sessionpb.SearchMessagesResponse(
        messages: [message],
      );
      final legacy = await api.searchMessages(query: 'needle');
      expect(() => legacy.add(legacy.single), throwsA(isA<UnsupportedError>()));
    },
  );

  // The strict mapper's rejection has to reach the caller through the network
  // path too, instead of being softened into a partial or legacy result.
  test('searchMessages propagates a malformed canonical hit', () async {
    final service = _CapturingSessionService();
    service.searchMessagesResponse = sessionpb.SearchMessagesResponse(
      hits: [
        sessionpb.SearchHit(
          message: commonpb.Message(
            messageId: 'message-42',
            sessionId: 'session-42',
            role: commonpb.MessageRole.MESSAGE_ROLE_USER,
            content: 'needle',
            sequence: Int64(1),
            createdAt: timestamppb.Timestamp.fromDateTime(
              DateTime.utc(2026, 8, 13, 12, 35, 56),
            ),
          ),
          score: 0.5,
          snippet: '',
        ),
      ],
      messages: [
        commonpb.Message(
          messageId: 'message-43',
          sessionId: 'session-43',
          role: commonpb.MessageRole.MESSAGE_ROLE_USER,
          content: 'legacy fallback that must not be used',
          sequence: Int64(2),
          createdAt: timestamppb.Timestamp.fromDateTime(
            DateTime.utc(2026, 8, 13, 12, 36, 56),
          ),
        ),
      ],
    );
    final api = await _startSessionApi(service);

    await expectLater(
      api.searchMessages(query: 'needle'),
      throwsA(isA<FormatException>()),
    );
    expect(service.searchMessagesCallCount, 1);
  });

  // A failed hit-format call must surface as a failure. Retrying in legacy
  // format would double server load on overload and hide the real status.
  group('searchMessages propagates rpc failures without a legacy retry', () {
    final failures = <String, grpc.GrpcError>{
      'internal': const grpc.GrpcError.internal('boom'),
      'resource exhausted': const grpc.GrpcError.resourceExhausted('slow down'),
      'deadline exceeded': const grpc.GrpcError.deadlineExceeded('too late'),
    };

    failures.forEach((name, failure) {
      test(name, () async {
        final service = _CapturingSessionService();
        service.searchMessagesError = failure;
        final api = await _startSessionApi(service);

        await expectLater(
          api.searchMessages(query: 'boom'),
          throwsA(
            isA<grpc.GrpcError>().having(
              (error) => error.code,
              'code',
              failure.code,
            ),
          ),
        );

        expect(service.searchMessagesCallCount, 1);
        expect(
          service.searchMessagesRequest?.responseFormat,
          sessionpb
              .SearchMessagesResponseFormat
              .SEARCH_MESSAGES_RESPONSE_FORMAT_HITS,
        );
      });
    });
  });

  test('searchMessages sends the default limit when omitted', () async {
    final service = _CapturingSessionService();
    service.searchMessagesResponse = sessionpb.SearchMessagesResponse();
    final api = await _startSessionApi(service);

    await api.searchMessages(query: 'default limit');

    expect(service.searchMessagesRequest?.limit, 50);
    expect(service.searchMessagesRequest?.query, 'default limit');
    expect(service.searchMessagesRequest?.sessionId, '');
  });

  test(
    'listEvents preserves latest sequence with a bounded deadline',
    () async {
      final service = _LatestSequenceEventService();
      final server = grpc.Server.create(services: [service]);
      await server.serve(address: '127.0.0.1', port: 0);
      final channel = grpc.ClientChannel(
        '127.0.0.1',
        port: server.port!,
        options: const grpc.ChannelOptions(
          credentials: grpc.ChannelCredentials.insecure(),
        ),
      );
      addTearDown(() async {
        await channel.shutdown();
        await server.shutdown();
      });
      final api = TuringGrpcApi(
        baseUrl: 'http://127.0.0.1:${server.port}',
        apiKey: 'client-key',
        channel: channel,
      );

      final startedAt = DateTime.now();
      final page = await api.listEvents(sessionId: 'session-1');

      expect(page.latestSequence, 700);
      expect(service.deadline, isNotNull);
      expect(service.deadline!.isAfter(startedAt), isTrue);
      expect(
        service.deadline!.difference(startedAt),
        lessThanOrEqualTo(const Duration(seconds: 11)),
      );
    },
  );

  test('registerMcpServer sends the exact name, url, tier, and bearer token, '
      'and the returned model never carries the token', () async {
    const sentinelToken = 'shh-do-not-leak-me';
    final service = _CapturingMcpRegistryService()
      ..registerMcpServerResponse = mcppb.McpServerDescriptor(
        serverId: 'server-remote-1',
        name: 'remote-tool',
        transport: 'http',
        url: 'https://tools.example.com/mcp',
        tier: mcppb.McpServerTier.MCP_SERVER_TIER_REMOTE_URL,
        enabled: true,
        liveness: mcppb.McpServerLiveness.MCP_SERVER_LIVENESS_UNKNOWN,
        statusMessage: '',
        sandboxConfined: false,
      );
    final api = await _startMcpRegistryApi(service);

    final registered = await api.registerMcpServer(
      name: 'remote-tool',
      url: 'https://tools.example.com/mcp',
      tier: McpServerTier.remoteUrl,
      bearerToken: sentinelToken,
    );

    final sent = service.registerMcpServerRequest;
    expect(sent, isNotNull);
    expect(sent!.name, 'remote-tool');
    expect(sent.url, 'https://tools.example.com/mcp');
    expect(sent.tier, mcppb.McpServerTier.MCP_SERVER_TIER_REMOTE_URL);
    expect(sent.bearerToken, sentinelToken);

    expect(registered.serverId, 'server-remote-1');
    expect(registered.name, 'remote-tool');
    expect(registered.url, 'https://tools.example.com/mcp');
    expect(registered.tier, McpServerTier.remoteUrl);
    expect(registered.toString(), isNot(contains(sentinelToken)));
  });

  test('registerMcpServer maps the local-container tier onto the matching '
      'protobuf enum', () async {
    final service = _CapturingMcpRegistryService()
      ..registerMcpServerResponse = mcppb.McpServerDescriptor(
        serverId: 'server-local-1',
        name: 'local-tool',
        transport: 'stdio',
        url: '',
        tier: mcppb.McpServerTier.MCP_SERVER_TIER_LOCAL_CONTAINER,
        enabled: true,
        liveness: mcppb.McpServerLiveness.MCP_SERVER_LIVENESS_UNKNOWN,
        statusMessage: '',
        sandboxConfined: true,
      );
    final api = await _startMcpRegistryApi(service);

    await api.registerMcpServer(
      name: 'local-tool',
      url: '',
      tier: McpServerTier.localContainer,
    );

    expect(
      service.registerMcpServerRequest?.tier,
      mcppb.McpServerTier.MCP_SERVER_TIER_LOCAL_CONTAINER,
    );
    // Defaulted bearer token must still be forwarded as an explicitly-set
    // empty string, not silently dropped from the request.
    expect(service.registerMcpServerRequest?.hasBearerToken(), isTrue);
    expect(service.registerMcpServerRequest?.bearerToken, '');
  });

  test('registerMcpServer refuses bundled and unspecified tiers locally, '
      'without ever contacting the server', () async {
    final service = _CapturingMcpRegistryService();
    final api = await _startMcpRegistryApi(service);

    await expectLater(
      () => api.registerMcpServer(
        name: 'x',
        url: 'http://example.com',
        tier: McpServerTier.bundled,
      ),
      throwsA(isA<TuringApiException>()),
    );
    await expectLater(
      () => api.registerMcpServer(
        name: 'x',
        url: 'http://example.com',
        tier: McpServerTier.unspecified,
      ),
      throwsA(isA<TuringApiException>()),
    );

    expect(service.registerMcpServerCallCount, 0);
  });

  test('reimportMcpJson maps imported, skipped, and refused entries, '
      'including the refusal reason', () async {
    final service = _CapturingMcpRegistryService()
      ..reimportMcpJsonResponse = mcppb.ReimportMcpJsonResponse(
        imported: ['server-a'],
        skipped: ['server-b'],
        unsupported: [
          mcppb.UnsupportedMcpServer(
            name: 'server-c',
            reason: 'unsupported transport: stdio',
          ),
        ],
      );
    final api = await _startMcpRegistryApi(service);

    final report = await api.reimportMcpJson();

    expect(service.reimportMcpJsonCallCount, 1);
    expect(report.imported, ['server-a']);
    expect(report.skipped, ['server-b']);
    expect(report.refused, hasLength(1));
    expect(report.refused.single.name, 'server-c');
    expect(report.refused.single.reason, 'unsupported transport: stdio');
    expect(() => report.imported.add('server-x'), throwsUnsupportedError);
  });

  test('rotateMcpServerToken sends the exact server id and bearer token, and '
      'the returned model never carries the token', () async {
    const sentinelToken = 'shh-rotated-token';
    final service = _CapturingMcpRegistryService()
      ..rotateMcpServerTokenResponse = mcppb.McpServerDescriptor(
        serverId: 'server-remote-1',
        name: 'remote-tool',
        transport: 'http',
        url: 'https://tools.example.com/mcp',
        tier: mcppb.McpServerTier.MCP_SERVER_TIER_REMOTE_URL,
        enabled: true,
        liveness: mcppb.McpServerLiveness.MCP_SERVER_LIVENESS_UP,
        statusMessage: '',
        sandboxConfined: false,
      );
    final api = await _startMcpRegistryApi(service);

    final rotated = await api.rotateMcpServerToken(
      serverId: 'server-remote-1',
      bearerToken: sentinelToken,
    );

    final sent = service.rotateMcpServerTokenRequest;
    expect(sent, isNotNull);
    expect(sent!.serverId, 'server-remote-1');
    expect(sent.bearerToken, sentinelToken);
    expect(rotated.serverId, 'server-remote-1');
    expect(rotated.toString(), isNot(contains(sentinelToken)));
  });

  test('rotateMcpServerToken sends an explicit empty token to clear it, rather '
      'than omitting the field', () async {
    final service = _CapturingMcpRegistryService()
      ..rotateMcpServerTokenResponse = mcppb.McpServerDescriptor(
        serverId: 'server-remote-1',
        name: 'remote-tool',
        transport: 'http',
        url: 'https://tools.example.com/mcp',
        tier: mcppb.McpServerTier.MCP_SERVER_TIER_REMOTE_URL,
        enabled: true,
        liveness: mcppb.McpServerLiveness.MCP_SERVER_LIVENESS_UP,
        statusMessage: '',
        sandboxConfined: false,
      );
    final api = await _startMcpRegistryApi(service);

    await api.rotateMcpServerToken(
      serverId: 'server-remote-1',
      bearerToken: '',
    );

    final sent = service.rotateMcpServerTokenRequest;
    expect(sent, isNotNull);
    expect(sent!.hasBearerToken(), isTrue);
    expect(sent.bearerToken, '');
  });
  test('listMcpServers maps registry_degraded true and its reason onto '
      'McpRegistrySnapshot', () async {
    final service = _CapturingMcpRegistryService()
      ..listMcpServersResponse = mcppb.ListMcpServersResponse(
        servers: const [],
        unsupported: const [],
        registryDegraded: true,
        registryDegradationReason: 'too many servers registered',
      );
    final api = await _startMcpRegistryApi(service);

    final snapshot = await api.listMcpServers();

    expect(service.listMcpServersCallCount, 1);
    expect(snapshot.registryDegraded, isTrue);
    expect(snapshot.registryDegradationReason, 'too many servers registered');
  });

  test('listMcpServers maps an unset registry_degraded onto false and an '
      'empty reason', () async {
    final service = _CapturingMcpRegistryService()
      ..listMcpServersResponse = mcppb.ListMcpServersResponse(
        servers: const [],
        unsupported: const [],
      );
    final api = await _startMcpRegistryApi(service);

    final snapshot = await api.listMcpServers();

    expect(service.listMcpServersCallCount, 1);
    expect(snapshot.registryDegraded, isFalse);
    expect(snapshot.registryDegradationReason, '');
  });

  test(
    'createExternalAgent and updateExternalAgent send wireProtocol and token budgets',
    () async {
      final service = _CapturingExternalAgentService();
      final server = grpc.Server.create(services: [service]);
      await server.serve(address: '127.0.0.1', port: 0);
      final channel = grpc.ClientChannel(
        '127.0.0.1',
        port: server.port!,
        options: const grpc.ChannelOptions(
          credentials: grpc.ChannelCredentials.insecure(),
        ),
      );
      addTearDown(() async {
        await channel.shutdown();
        await server.shutdown();
      });
      final api = TuringGrpcApi(
        baseUrl: 'http://127.0.0.1:${server.port}',
        apiKey: 'client-key',
        channel: channel,
      );

      final created = await api.createExternalAgent(
        displayName: 'Claude',
        provider: ExternalAgentProvider.anthropic,
        baseUrl: 'https://api.anthropic.com/v1',
        model: 'claude-sonnet-4-5',
        credentialRef: 'claude',
        wireProtocol: ExternalAgentWireProtocol.anthropicMessages,
        contextWindowTokens: 200000,
        maxOutputTokens: 8192,
      );

      expect(
        service.createRequest?.wireProtocol,
        agentpb
            .ExternalAgentWireProtocol
            .EXTERNAL_AGENT_WIRE_PROTOCOL_ANTHROPIC_MESSAGES,
      );
      expect(service.createRequest?.contextWindowTokens, 200000);
      expect(service.createRequest?.maxOutputTokens, 8192);
      expect(created.wireProtocol, ExternalAgentWireProtocol.anthropicMessages);
      expect(created.contextWindowTokens, 200000);
      expect(created.maxOutputTokens, 8192);

      final updated = await api.updateExternalAgent(
        agentId: 'agent_1',
        displayName: 'ChatGPT',
        provider: ExternalAgentProvider.openai,
        baseUrl: 'https://api.openai.com/v1',
        model: 'gpt-6',
        credentialRef: 'openai',
        wireProtocol: ExternalAgentWireProtocol.openaiResponses,
        contextWindowTokens: 128000,
        maxOutputTokens: 16384,
      );

      expect(service.updateRequest?.agentId, 'agent_1');
      expect(
        service.updateRequest?.wireProtocol,
        agentpb
            .ExternalAgentWireProtocol
            .EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_RESPONSES,
      );
      expect(service.updateRequest?.contextWindowTokens, 128000);
      expect(service.updateRequest?.maxOutputTokens, 16384);
      expect(updated.wireProtocol, ExternalAgentWireProtocol.openaiResponses);
      expect(updated.contextWindowTokens, 128000);
      expect(updated.maxOutputTokens, 16384);
    },
  );

  test(
    'listMcpServers maps customHeaderNames, configured oauth summary, and '
    'bearerTokenConfigured onto McpServer',
    () async {
      final service = _CapturingMcpRegistryService()
        ..listMcpServersResponse = mcppb.ListMcpServersResponse(
          servers: [
            mcppb.McpServerDescriptor(
              serverId: 'server-oauth',
              name: 'oauth-vendor',
              transport: 'http',
              url: 'https://vendor.example.com/mcp',
              tier: mcppb.McpServerTier.MCP_SERVER_TIER_REMOTE_URL,
              enabled: true,
              liveness: mcppb.McpServerLiveness.MCP_SERVER_LIVENESS_UP,
              sandboxConfined: false,
              customHeaderNames: const ['X-API-Key', 'X-Tenant-ID'],
              oauth: mcppb.McpOAuthConfigSummary(
                configured: true,
                grantType:
                    mcppb.McpOAuthGrantType.MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS,
                tokenUrl: 'https://auth.example.com/oauth/token',
                clientId: 'client-abc',
                scopes: const ['mcp:read', 'mcp:call'],
                resource: 'https://vendor.example.com/mcp',
              ),
              bearerTokenConfigured: false,
            ),
            mcppb.McpServerDescriptor(
              serverId: 'server-bearer',
              name: 'bearer-vendor',
              transport: 'http',
              url: 'https://bearer.example.com/mcp',
              tier: mcppb.McpServerTier.MCP_SERVER_TIER_REMOTE_URL,
              enabled: true,
              liveness: mcppb.McpServerLiveness.MCP_SERVER_LIVENESS_UP,
              sandboxConfined: false,
              oauth: mcppb.McpOAuthConfigSummary(configured: false),
              bearerTokenConfigured: true,
            ),
            mcppb.McpServerDescriptor(
              serverId: 'server-plain',
              name: 'plain-vendor',
              transport: 'http',
              url: 'http://plain.local/mcp',
              tier: mcppb.McpServerTier.MCP_SERVER_TIER_LOCAL_CONTAINER,
              enabled: false,
              liveness: mcppb.McpServerLiveness.MCP_SERVER_LIVENESS_UNKNOWN,
              sandboxConfined: true,
            ),
          ],
        );
      final api = await _startMcpRegistryApi(service);

      final snapshot = await api.listMcpServers();

      expect(snapshot.servers, hasLength(3));

      final oauthServer = snapshot.servers[0];
      expect(oauthServer.customHeaderNames, ['X-API-Key', 'X-Tenant-ID']);
      expect(oauthServer.bearerTokenConfigured, isFalse);
      expect(oauthServer.oauth, isNotNull);
      expect(oauthServer.oauth!.configured, isTrue);
      expect(
        oauthServer.oauth!.grantType,
        McpOAuthGrantType.clientCredentials,
      );
      expect(
        oauthServer.oauth!.tokenUrl,
        'https://auth.example.com/oauth/token',
      );
      expect(oauthServer.oauth!.clientId, 'client-abc');
      expect(oauthServer.oauth!.scopes, ['mcp:read', 'mcp:call']);
      expect(oauthServer.oauth!.resource, 'https://vendor.example.com/mcp');

      // An explicit configured=false summary maps to null so callers can
      // rely on non-null oauth meaning configured.
      final bearerServer = snapshot.servers[1];
      expect(bearerServer.customHeaderNames, isEmpty);
      expect(bearerServer.oauth, isNull);
      expect(bearerServer.bearerTokenConfigured, isTrue);

      final plainServer = snapshot.servers[2];
      expect(plainServer.customHeaderNames, isEmpty);
      expect(plainServer.oauth, isNull);
      expect(plainServer.bearerTokenConfigured, isFalse);
    },
  );

  test(
    'registerMcpServer forwards customHeaders and oauth without retaining '
    'secrets on the returned model',
    () async {
      const sentinelHeaderValue = 'shh-api-key-value';
      const sentinelClientSecret = 'shh-client-secret';
      const sentinelRefreshToken = 'shh-refresh-token';
      final service = _CapturingMcpRegistryService()
        ..registerMcpServerResponse = mcppb.McpServerDescriptor(
          serverId: 'server-remote-2',
          name: 'oauth-tool',
          transport: 'http',
          url: 'https://tools.example.com/mcp',
          tier: mcppb.McpServerTier.MCP_SERVER_TIER_REMOTE_URL,
          enabled: false,
          liveness: mcppb.McpServerLiveness.MCP_SERVER_LIVENESS_UNKNOWN,
          sandboxConfined: false,
          customHeaderNames: const ['X-API-Key'],
          oauth: mcppb.McpOAuthConfigSummary(
            configured: true,
            grantType:
                mcppb.McpOAuthGrantType.MCP_OAUTH_GRANT_TYPE_REFRESH_TOKEN,
            tokenUrl: 'https://auth.example.com/oauth/token',
            clientId: 'client-rt',
            scopes: const ['offline_access', 'mcp:call'],
            resource: 'https://tools.example.com/mcp',
          ),
        );
      final api = await _startMcpRegistryApi(service);

      final registered = await api.registerMcpServer(
        name: 'oauth-tool',
        url: 'https://tools.example.com/mcp',
        tier: McpServerTier.remoteUrl,
        customHeaders: const {'X-API-Key': sentinelHeaderValue},
        oauth: McpOAuthConfigInput(
          grantType: McpOAuthGrantType.refreshToken,
          tokenUrl: 'https://auth.example.com/oauth/token',
          clientId: 'client-rt',
          clientSecret: sentinelClientSecret,
          refreshToken: sentinelRefreshToken,
          scopes: const ['offline_access', 'mcp:call'],
          resource: 'https://tools.example.com/mcp',
        ),
      );

      final sent = service.registerMcpServerRequest;
      expect(sent, isNotNull);
      expect(sent!.customHeaders, {'X-API-Key': sentinelHeaderValue});
      expect(sent.hasOauth(), isTrue);
      expect(
        sent.oauth.grantType,
        mcppb.McpOAuthGrantType.MCP_OAUTH_GRANT_TYPE_REFRESH_TOKEN,
      );
      expect(sent.oauth.tokenUrl, 'https://auth.example.com/oauth/token');
      expect(sent.oauth.clientId, 'client-rt');
      expect(sent.oauth.clientSecret, sentinelClientSecret);
      expect(sent.oauth.refreshToken, sentinelRefreshToken);
      expect(sent.oauth.scopes, ['offline_access', 'mcp:call']);
      expect(sent.oauth.resource, 'https://tools.example.com/mcp');

      expect(registered.customHeaderNames, ['X-API-Key']);
      expect(registered.oauth, isNotNull);
      expect(registered.oauth!.configured, isTrue);
      expect(registered.oauth!.grantType, McpOAuthGrantType.refreshToken);
      expect(registered.oauth!.clientId, 'client-rt');
      expect(registered.toString(), isNot(contains(sentinelHeaderValue)));
      expect(registered.toString(), isNot(contains(sentinelClientSecret)));
      expect(registered.toString(), isNot(contains(sentinelRefreshToken)));
    },
  );

  test(
    'setMcpServerCustomHeaders sends exact headers (and empty map to clear) '
    'and maps the returned descriptor',
    () async {
      const sentinelValue = 'shh-custom-header-secret';
      final service = _CapturingMcpRegistryService()
        ..setMcpServerCustomHeadersResponse = mcppb.McpServerDescriptor(
          serverId: 'server-remote-1',
          name: 'remote-tool',
          transport: 'http',
          url: 'https://tools.example.com/mcp',
          tier: mcppb.McpServerTier.MCP_SERVER_TIER_REMOTE_URL,
          enabled: true,
          liveness: mcppb.McpServerLiveness.MCP_SERVER_LIVENESS_UNKNOWN,
          sandboxConfined: false,
          customHeaderNames: const ['X-API-Key', 'X-Org-ID'],
        );
      final api = await _startMcpRegistryApi(service);

      final updated = await api.setMcpServerCustomHeaders(
        serverId: 'server-remote-1',
        customHeaders: const {
          'X-API-Key': sentinelValue,
          'X-Org-ID': 'org-42',
        },
      );

      expect(service.setMcpServerCustomHeadersCallCount, 1);
      final sent = service.setMcpServerCustomHeadersRequest;
      expect(sent, isNotNull);
      expect(sent!.serverId, 'server-remote-1');
      expect(sent.customHeaders, {
        'X-API-Key': sentinelValue,
        'X-Org-ID': 'org-42',
      });
      expect(updated.customHeaderNames, ['X-API-Key', 'X-Org-ID']);
      expect(updated.toString(), isNot(contains(sentinelValue)));

      service.setMcpServerCustomHeadersResponse = mcppb.McpServerDescriptor(
        serverId: 'server-remote-1',
        name: 'remote-tool',
        transport: 'http',
        url: 'https://tools.example.com/mcp',
        tier: mcppb.McpServerTier.MCP_SERVER_TIER_REMOTE_URL,
        enabled: true,
        liveness: mcppb.McpServerLiveness.MCP_SERVER_LIVENESS_UNKNOWN,
        sandboxConfined: false,
      );

      final cleared = await api.setMcpServerCustomHeaders(
        serverId: 'server-remote-1',
        customHeaders: const {},
      );
      expect(service.setMcpServerCustomHeadersCallCount, 2);
      expect(service.setMcpServerCustomHeadersRequest!.customHeaders, isEmpty);
      expect(cleared.customHeaderNames, isEmpty);
    },
  );

  test(
    'setMcpServerOAuthConfig configures and clears OAuth and maps the '
    'returned summary',
    () async {
      const sentinelSecret = 'shh-oauth-client-secret';
      final service = _CapturingMcpRegistryService()
        ..setMcpServerOAuthConfigResponse = mcppb.McpServerDescriptor(
          serverId: 'server-remote-1',
          name: 'remote-tool',
          transport: 'http',
          url: 'https://tools.example.com/mcp',
          tier: mcppb.McpServerTier.MCP_SERVER_TIER_REMOTE_URL,
          enabled: true,
          liveness: mcppb.McpServerLiveness.MCP_SERVER_LIVENESS_UNKNOWN,
          sandboxConfined: false,
          oauth: mcppb.McpOAuthConfigSummary(
            configured: true,
            grantType:
                mcppb.McpOAuthGrantType.MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS,
            tokenUrl: 'https://auth.example.com/oauth/token',
            clientId: 'client-1',
            scopes: const ['mcp:call'],
            resource: 'https://tools.example.com/mcp',
          ),
        );
      final api = await _startMcpRegistryApi(service);

      final updated = await api.setMcpServerOAuthConfig(
        serverId: 'server-remote-1',
        oauth: McpOAuthConfigInput(
          grantType: McpOAuthGrantType.clientCredentials,
          tokenUrl: 'https://auth.example.com/oauth/token',
          clientId: 'client-1',
          clientSecret: sentinelSecret,
          scopes: const ['mcp:call'],
          resource: 'https://tools.example.com/mcp',
        ),
      );

      expect(service.setMcpServerOAuthConfigCallCount, 1);
      final sent = service.setMcpServerOAuthConfigRequest;
      expect(sent, isNotNull);
      expect(sent!.serverId, 'server-remote-1');
      expect(sent.clear_3, isFalse);
      expect(sent.hasOauth(), isTrue);
      expect(
        sent.oauth.grantType,
        mcppb.McpOAuthGrantType.MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS,
      );
      expect(sent.oauth.tokenUrl, 'https://auth.example.com/oauth/token');
      expect(sent.oauth.clientId, 'client-1');
      expect(sent.oauth.clientSecret, sentinelSecret);
      expect(sent.oauth.scopes, ['mcp:call']);
      expect(sent.oauth.resource, 'https://tools.example.com/mcp');
      expect(updated.oauth, isNotNull);
      expect(updated.oauth!.configured, isTrue);
      expect(updated.oauth!.grantType, McpOAuthGrantType.clientCredentials);
      expect(updated.oauth!.clientId, 'client-1');
      expect(updated.toString(), isNot(contains(sentinelSecret)));

      service.setMcpServerOAuthConfigResponse = mcppb.McpServerDescriptor(
        serverId: 'server-remote-1',
        name: 'remote-tool',
        transport: 'http',
        url: 'https://tools.example.com/mcp',
        tier: mcppb.McpServerTier.MCP_SERVER_TIER_REMOTE_URL,
        enabled: true,
        liveness: mcppb.McpServerLiveness.MCP_SERVER_LIVENESS_UNKNOWN,
        sandboxConfined: false,
      );

      final cleared = await api.setMcpServerOAuthConfig(
        serverId: 'server-remote-1',
        clear: true,
      );

      expect(service.setMcpServerOAuthConfigCallCount, 2);
      final clearSent = service.setMcpServerOAuthConfigRequest;
      expect(clearSent, isNotNull);
      expect(clearSent!.serverId, 'server-remote-1');
      expect(clearSent.hasOauth(), isFalse);
      expect(clearSent.clear_3, isTrue);
      expect(cleared.oauth, isNull);
    },
  );

  test(
    'listMcpServers decodes an unknown OAuth grant type as unspecified',
    () async {
      final unknownSummary = mcppb.McpOAuthConfigSummary(
        configured: true,
        tokenUrl: 'https://auth.example.com/oauth/token',
        clientId: 'client-future',
      );
      unknownSummary.unknownFields.addField(
        2,
        pb.UnknownFieldSetField()..addVarint(Int64(99)),
      );
      final service = _CapturingMcpRegistryService()
        ..listMcpServersResponse = mcppb.ListMcpServersResponse(
          servers: [
            mcppb.McpServerDescriptor(
              serverId: 'server-future-oauth',
              name: 'future-vendor',
              transport: 'http',
              url: 'https://future.example.com/mcp',
              tier: mcppb.McpServerTier.MCP_SERVER_TIER_REMOTE_URL,
              enabled: true,
              liveness: mcppb.McpServerLiveness.MCP_SERVER_LIVENESS_UP,
              oauth: unknownSummary,
            ),
          ],
        );
      final api = await _startMcpRegistryApi(service);

      final snapshot = await api.listMcpServers();

      expect(snapshot.servers, hasLength(1));
      expect(snapshot.servers.single.oauth, isNotNull);
      expect(snapshot.servers.single.oauth!.configured, isTrue);
      expect(
        snapshot.servers.single.oauth!.grantType,
        McpOAuthGrantType.unspecified,
      );
    },
  );

  test(
    'listPseudoServerTools and updateToolPolicyByName map descriptors and gRPC statuses',
    () async {
      final service = _CapturingMcpRegistryService()
        ..listPseudoServerToolsResponse = mcppb.ListPseudoServerToolsResponse(
          tools: [
            mcppb.McpToolDescriptor(
              toolName: 'team.delegate',
              policy: commonpb.ToolPolicy.TOOL_POLICY_SAFE,
              enabled: true,
              present: true,
            ),
          ],
        )
        ..updateToolPolicyByNameResponse = mcppb.McpToolDescriptor(
          toolName: 'team.delegate',
          policy: commonpb.ToolPolicy.TOOL_POLICY_APPROVAL_REQUIRED,
          enabled: true,
          present: true,
        );
      final api = await _startMcpRegistryApi(service);

      final tools = await api.listPseudoServerTools(serverName: 'team');
      expect(service.listPseudoServerToolsRequest?.serverName, 'team');
      expect(tools, hasLength(1));
      expect(tools.single.toolName, 'team.delegate');
      expect(tools.single.policy, ToolPolicy.safe);

      final updated = await api.updateToolPolicyByName(
        serverName: 'team',
        toolName: 'team.delegate',
        policy: ToolPolicy.approvalRequired,
      );
      expect(service.updateToolPolicyByNameRequest?.serverName, 'team');
      expect(
        service.updateToolPolicyByNameRequest?.toolName,
        'team.delegate',
      );
      expect(
        service.updateToolPolicyByNameRequest?.policy,
        commonpb.ToolPolicy.TOOL_POLICY_APPROVAL_REQUIRED,
      );
      expect(updated.policy, ToolPolicy.approvalRequired);

      service.listPseudoServerToolsError = const grpc.GrpcError.unimplemented(
        'not supported on older server',
      );
      await expectLater(
        api.listPseudoServerTools(serverName: 'team'),
        throwsA(
          isA<TuringApiException>()
              .having((e) => e.code, 'code', 'unimplemented')
              .having(
                (e) => e.message,
                'message',
                'not supported on older server',
              ),
        ),
      );

      service.updateToolPolicyByNameError =
          const grpc.GrpcError.failedPrecondition('policy update refused');
      await expectLater(
        api.updateToolPolicyByName(
          serverName: 'team',
          toolName: 'team.delegate',
          policy: ToolPolicy.disabled,
        ),
        throwsA(
          isA<TuringApiException>()
              .having((e) => e.code, 'code', 'failed_precondition')
              .having((e) => e.message, 'message', 'policy update refused'),
        ),
      );
    },
  );

  test(
    'TuringApi defaults for setMcpServerCustomHeaders and '
    'setMcpServerOAuthConfig throw mcp_registry_unsupported',
    () {
      final api = _MinimalTuringApi();
      expect(
        () => api.setMcpServerCustomHeaders(
          serverId: 'server-1',
          customHeaders: const {'X-API-Key': 'val'},
        ),
        throwsA(
          isA<TuringApiException>().having(
            (e) => e.code,
            'code',
            'mcp_registry_unsupported',
          ),
        ),
      );
      expect(
        () => api.setMcpServerOAuthConfig(serverId: 'server-1', clear: true),
        throwsA(
          isA<TuringApiException>().having(
            (e) => e.code,
            'code',
            'mcp_registry_unsupported',
          ),
        ),
      );
    },
  );

  test('A2A peer RPCs forward every request field and map responses', () async {
    final service = _CapturingA2aService();
    final api = await _startA2aApi(service);

    final catalog = await api.listA2aPeers();
    expect(catalog.credentialStorageConfigured, isTrue);
    expect(catalog.peers.single.peerId, 'a2a_1');
    expect(catalog.peers.single.authScheme, A2aAuthScheme.bearer);
    expect(catalog.peers.single.liveness, A2aPeerLiveness.up);

    const sentinelSecret = 'secret-a2a-token';
    final registered = await api.registerA2aPeer(
      name: 'weather-bot',
      baseUrl: 'https://weather.example',
      authScheme: A2aAuthScheme.apiKey,
      authHeader: 'X-Weather-Key',
      credential: sentinelSecret,
      consentAcknowledged: true,
    );
    expect(service.registerRequest?.name, 'weather-bot');
    expect(service.registerRequest?.baseUrl, 'https://weather.example');
    expect(
      service.registerRequest?.authScheme,
      a2apb.A2aAuthScheme.A2A_AUTH_SCHEME_API_KEY,
    );
    expect(service.registerRequest?.authHeader, 'X-Weather-Key');
    expect(service.registerRequest?.credential, sentinelSecret);
    expect(service.registerRequest?.consentAcknowledged, isTrue);
    expect(registered.peerId, 'a2a_1');
    expect(registered.toString(), isNot(contains(sentinelSecret)));

    final enabled = await api.setA2aPeerEnabled(
      peerId: 'a2a_1',
      enabled: false,
    );
    expect(service.setEnabledRequest?.peerId, 'a2a_1');
    expect(service.setEnabledRequest?.enabled, isFalse);
    expect(enabled.enabled, isFalse);

    final refreshed = await api.refreshA2aPeerCard(peerId: 'a2a_1');
    expect(service.refreshRequest?.peerId, 'a2a_1');
    expect(refreshed.peerId, 'a2a_1');

    final rotated = await api.rotateA2aPeerCredential(
      peerId: 'a2a_1',
      authScheme: A2aAuthScheme.bearer,
      credential: 'new-token',
    );
    expect(service.rotateRequest?.peerId, 'a2a_1');
    expect(
      service.rotateRequest?.authScheme,
      a2apb.A2aAuthScheme.A2A_AUTH_SCHEME_BEARER,
    );
    expect(service.rotateRequest?.credential, 'new-token');
    expect(rotated.peerId, 'a2a_1');

    await api.deleteA2aPeer(peerId: 'a2a_1');
    expect(service.deleteRequest?.peerId, 'a2a_1');
  });

  test('A2A peer gRPC failures surface as typed TuringApiException', () async {
    final service = _CapturingA2aService()
      ..listError = const grpc.GrpcError.failedPrecondition(
        'credential key missing',
      );
    final api = await _startA2aApi(service);

    await expectLater(
      api.listA2aPeers,
      throwsA(
        isA<TuringApiException>()
            .having((e) => e.code, 'code', 'failed_precondition')
            .having((e) => e.message, 'message', 'credential key missing'),
      ),
    );
  });

  group('AgentHarnessService', () {
    test('maps all 8 AgentHarnessService RPCs and request/response fields', () async {
      final service = _CapturingAgentHarnessService();
      final server = grpc.Server.create(services: [service]);
      await server.serve(address: '127.0.0.1', port: 0);
      final channel = grpc.ClientChannel(
        '127.0.0.1',
        port: server.port!,
        options: const grpc.ChannelOptions(
          credentials: grpc.ChannelCredentials.insecure(),
        ),
      );
      addTearDown(() async {
        await channel.shutdown();
        await server.shutdown();
      });
      final api = TuringGrpcApi(
        baseUrl: 'http://127.0.0.1:${server.port}',
        apiKey: 'client-key',
        channel: channel,
      );

      final listed = await api.listAgentHarnesses();
      expect(listed.featureEnabled, isTrue);
      expect(listed.harnesses, hasLength(1));
      expect(listed.harnesses.single.harnessId, 'harness_1');
      expect(listed.harnesses.single.vendor, AgentHarnessVendor.antigravity);
      expect(listed.harnesses.single.transport, AgentHarnessTransport.acpStdio);
      expect(
        listed.harnesses.single.governanceMode,
        AgentHarnessGovernanceMode.turingMcpOnly,
      );
      expect(listed.harnesses.single.profileAvailable, isTrue);

      final profiles = await api.listAvailableHarnessProfiles();
      expect(profiles.featureEnabled, isTrue);
      expect(profiles.profiles, hasLength(2));
      expect(profiles.profiles[0].profileId, 'ag-remote');
      expect(profiles.profiles[0].vendor, AgentHarnessVendor.antigravity);
      expect(profiles.profiles[0].transport, AgentHarnessTransport.httpAcp);
      expect(profiles.profiles[0].supportsTuringMcpOnly, isFalse);
      expect(profiles.profiles[0].endpointHost, 'acp.example.com');
      expect(profiles.profiles[0].supportsMcpBridge, isFalse);
      expect(profiles.profiles[1].profileId, 'claude-bridge');
      expect(profiles.profiles[1].vendor, AgentHarnessVendor.claude);
      expect(profiles.profiles[1].transport, AgentHarnessTransport.cliExec);
      expect(profiles.profiles[1].supportsTuringMcpOnly, isTrue);
      expect(profiles.profiles[1].supportsMcpBridge, isTrue);

      final created = await api.createAgentHarness(
        displayName: 'Claude Code',
        vendor: AgentHarnessVendor.claude,
        transport: AgentHarnessTransport.cliExec,
        profileId: 'claude-local',
        modelOverride: 'claude-sonnet-4-5',
        governanceMode: AgentHarnessGovernanceMode.harnessManagedDisclosed,
        turingMcpBridgeEnabled: true,
        ephemeralSessionMode: false,
        enabled: true,
      );
      expect(
        service.createRequest?.vendor,
        harnesspb.AgentHarnessVendor.AGENT_HARNESS_VENDOR_CLAUDE,
      );
      expect(
        service.createRequest?.transport,
        harnesspb.AgentHarnessTransport.AGENT_HARNESS_TRANSPORT_CLI_EXEC,
      );
      expect(
        service.createRequest?.governanceMode,
        harnesspb.AgentHarnessGovernanceMode
            .AGENT_HARNESS_GOVERNANCE_MODE_HARNESS_MANAGED_DISCLOSED,
      );
      expect(service.createRequest?.turingMcpBridgeEnabled, isTrue);
      expect(service.createRequest?.ephemeralSessionMode, isFalse);
      expect(created.harnessId, 'harness_created');

      final updated = await api.updateAgentHarness(
        harnessId: 'harness_created',
        displayName: 'Claude Code Updated',
        vendor: AgentHarnessVendor.copilot,
        transport: AgentHarnessTransport.acpStdio,
        profileId: 'copilot-local',
        modelOverride: '',
        governanceMode: AgentHarnessGovernanceMode.turingMcpOnly,
        turingMcpBridgeEnabled: false,
        ephemeralSessionMode: true,
        enabled: false,
      );
      expect(service.updateRequest?.harnessId, 'harness_created');
      expect(
        service.updateRequest?.vendor,
        harnesspb.AgentHarnessVendor.AGENT_HARNESS_VENDOR_COPILOT,
      );
      expect(service.updateRequest?.enabled, isFalse);
      expect(updated.displayName, 'Claude Code Updated');

      await api.deleteAgentHarness(harnessId: 'harness_created');
      expect(service.deleteRequest?.harnessId, 'harness_created');

      final initialRoute = await api.getSessionAgentHarness(
        sessionId: 'sess-1',
      );
      expect(initialRoute, isNull);
      expect(service.getSessionDeadline, isNotNull);

      final setRoute = await api.setSessionAgentHarness(
        sessionId: 'sess-1',
        harnessId: 'harness_1',
      );
      expect(service.setSessionRequest?.sessionId, 'sess-1');
      expect(service.setSessionRequest?.harnessId, 'harness_1');
      expect(setRoute?.harnessId, 'harness_1');

      final clearedRoute = await api.clearSessionAgentHarness(
        sessionId: 'sess-1',
      );
      expect(service.clearSessionRequest?.sessionId, 'sess-1');
      expect(clearedRoute, isNull);
    });

    test(
      'prepareRemoteEgress maps all 7 RemoteEgressDisclosure agent harness fields (20-26)',
      () async {
        final service = _HarnessRemoteEgressChatService();
        final server = grpc.Server.create(services: [service]);
        await server.serve(address: '127.0.0.1', port: 0);
        final channel = grpc.ClientChannel(
          '127.0.0.1',
          port: server.port!,
          options: const grpc.ChannelOptions(
            credentials: grpc.ChannelCredentials.insecure(),
          ),
        );
        addTearDown(() async {
          await channel.shutdown();
          await server.shutdown();
        });
        final api = TuringGrpcApi(
          baseUrl: 'http://127.0.0.1:${server.port}',
          apiKey: 'client-key',
          channel: channel,
        );

        final disclosure = await api.prepareRemoteEgress(
          sessionId: 'sess-harness',
          content: 'refactor tests',
          idempotencyKey: 'idem-h1',
        );

        expect(disclosure, isNotNull);
        expect(disclosure!.hasAgentHarness, isTrue);
        expect(disclosure.agentHarnessId, 'harness_42');
        expect(disclosure.agentHarnessVendor, 'antigravity');
        expect(disclosure.agentHarnessProfileId, 'ag-remote');
        expect(
          disclosure.agentHarnessGovernanceMode,
          'harness_managed_disclosed',
        );
        expect(disclosure.agentHarnessEphemeralSession, isFalse);
        expect(disclosure.agentHarnessMcpBridgeEnabled, isTrue);
        expect(disclosure.agentHarnessTransport, 'http_acp');
        expect(
          disclosure.parsedAgentHarnessVendor,
          AgentHarnessVendor.antigravity,
        );
        expect(
          disclosure.parsedAgentHarnessTransport,
          AgentHarnessTransport.httpAcp,
        );
        expect(
          disclosure.parsedAgentHarnessGovernanceMode,
          AgentHarnessGovernanceMode.harnessManagedDisclosed,
        );
      },
    );
  });
}

Future<TuringGrpcApi> _startA2aApi(_CapturingA2aService service) async {
  final server = grpc.Server.create(services: [service]);
  await server.serve(address: '127.0.0.1', port: 0);
  final channel = grpc.ClientChannel(
    '127.0.0.1',
    port: server.port!,
    options: const grpc.ChannelOptions(
      credentials: grpc.ChannelCredentials.insecure(),
    ),
  );
  addTearDown(() async {
    await channel.shutdown();
    await server.shutdown();
  });
  return TuringGrpcApi(
    baseUrl: 'http://127.0.0.1:${server.port}',
    apiKey: 'client-key',
    channel: channel,
  );
}

class _CapturingA2aService extends a2agrpc.A2aServiceBase {
  grpc.GrpcError? listError;
  a2apb.RegisterA2aPeerRequest? registerRequest;
  a2apb.SetA2aPeerEnabledRequest? setEnabledRequest;
  a2apb.RefreshA2aPeerCardRequest? refreshRequest;
  a2apb.RotateA2aPeerCredentialRequest? rotateRequest;
  a2apb.DeleteA2aPeerRequest? deleteRequest;

  a2apb.A2aPeer _samplePeer({bool enabled = true}) => a2apb.A2aPeer(
    peerId: 'a2a_1',
    name: 'weather-bot',
    displayName: 'Weather Bot',
    baseUrl: 'https://weather.example',
    interfaceUrl: 'https://weather.example/a2a',
    endpointHost: 'weather.example',
    protocolVersion: '1.0',
    authScheme: a2apb.A2aAuthScheme.A2A_AUTH_SCHEME_BEARER,
    credentialHint: '••••1234',
    enabled: enabled,
    liveness: a2apb.A2aPeerLiveness.A2A_PEER_LIVENESS_UP,
    toolName: 'a2a.weather-bot',
  );

  @override
  Future<a2apb.ListA2aPeersResponse> listA2aPeers(
    grpc.ServiceCall call,
    a2apb.ListA2aPeersRequest request,
  ) async {
    final error = listError;
    if (error != null) throw error;
    return a2apb.ListA2aPeersResponse(
      peers: [_samplePeer()],
      credentialStorageConfigured: true,
    );
  }

  @override
  Future<a2apb.A2aPeer> registerA2aPeer(
    grpc.ServiceCall call,
    a2apb.RegisterA2aPeerRequest request,
  ) async {
    registerRequest = request;
    return _samplePeer(enabled: false);
  }

  @override
  Future<a2apb.A2aPeer> setA2aPeerEnabled(
    grpc.ServiceCall call,
    a2apb.SetA2aPeerEnabledRequest request,
  ) async {
    setEnabledRequest = request;
    return _samplePeer(enabled: request.enabled);
  }

  @override
  Future<a2apb.A2aPeer> refreshA2aPeerCard(
    grpc.ServiceCall call,
    a2apb.RefreshA2aPeerCardRequest request,
  ) async {
    refreshRequest = request;
    return _samplePeer();
  }

  @override
  Future<a2apb.A2aPeer> rotateA2aPeerCredential(
    grpc.ServiceCall call,
    a2apb.RotateA2aPeerCredentialRequest request,
  ) async {
    rotateRequest = request;
    return _samplePeer();
  }

  @override
  Future<a2apb.DeleteA2aPeerResponse> deleteA2aPeer(
    grpc.ServiceCall call,
    a2apb.DeleteA2aPeerRequest request,
  ) async {
    deleteRequest = request;
    return a2apb.DeleteA2aPeerResponse();
  }

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

class _MinimalTuringApi extends TuringApi {
  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

/// Starts an in-process MCP registry server bound to a client for one test
/// and tears both down afterwards.
Future<TuringGrpcApi> _startMcpRegistryApi(
  _CapturingMcpRegistryService service,
) async {
  final server = grpc.Server.create(services: [service]);
  await server.serve(address: '127.0.0.1', port: 0);
  final channel = grpc.ClientChannel(
    '127.0.0.1',
    port: server.port!,
    options: const grpc.ChannelOptions(
      credentials: grpc.ChannelCredentials.insecure(),
    ),
  );
  addTearDown(() async {
    await channel.shutdown();
    await server.shutdown();
  });
  return TuringGrpcApi(
    baseUrl: 'http://127.0.0.1:${server.port}',
    apiKey: 'client-key',
    channel: channel,
  );
}

/// Starts an in-process session server bound to a client for one test and
/// tears both down afterwards.
Future<TuringGrpcApi> _startSessionApi(_CapturingSessionService service) async {
  final server = grpc.Server.create(services: [service]);
  await server.serve(address: '127.0.0.1', port: 0);
  final channel = grpc.ClientChannel(
    '127.0.0.1',
    port: server.port!,
    options: const grpc.ChannelOptions(
      credentials: grpc.ChannelCredentials.insecure(),
    ),
  );
  addTearDown(() async {
    await channel.shutdown();
    await server.shutdown();
  });
  return TuringGrpcApi(
    baseUrl: 'http://127.0.0.1:${server.port}',
    apiKey: 'client-key',
    channel: channel,
  );
}

class _CapturingSessionService extends sessiongrpc.SessionServiceBase {
  sessionpb.GetConfigResponse configResponse = sessionpb.GetConfigResponse();

  @override
  Future<sessionpb.GetConfigResponse> getConfig(
    grpc.ServiceCall call,
    sessionpb.GetConfigRequest request,
  ) async => configResponse;

  sessionpb.GetSessionRequest? getSessionRequest;
  DateTime? getSessionDeadline;
  sessionpb.ListSessionsRequest? listSessionsRequest;
  sessionpb.RenameSessionRequest? renameSessionRequest;
  sessionpb.ArchiveSessionRequest? archiveSessionRequest;
  sessionpb.RestoreSessionRequest? restoreSessionRequest;

  @override
  Future<sessionpb.CreateSessionResponse> createSession(
    grpc.ServiceCall call,
    sessionpb.CreateSessionRequest request,
  ) async {
    return sessionpb.CreateSessionResponse(
      sessionId: 'session-created',
      createdAt: timestamppb.Timestamp(seconds: Int64(1), nanos: 900),
    );
  }

  sessionpb.ListMessagesRequest? listMessagesRequest;
  DateTime? listMessagesDeadline;
  sessionpb.SearchMessagesRequest? searchMessagesRequest;
  DateTime? searchMessagesDeadline;
  int searchMessagesCallCount = 0;
  grpc.GrpcError? searchMessagesError;
  sessionpb.SearchMessagesResponse searchMessagesResponse =
      sessionpb.SearchMessagesResponse();

  @override
  Future<sessionpb.Session> getSession(
    grpc.ServiceCall call,
    sessionpb.GetSessionRequest request,
  ) async {
    getSessionRequest = request;
    getSessionDeadline = call.deadline;
    return sessionpb.Session(
      sessionId: 'session-42',
      title: 'Search target',
      status: 'active',
      updatedAt: timestamppb.Timestamp.fromDateTime(
        DateTime.utc(2026, 8, 13, 12, 34, 56),
      ),
    );
  }

  @override
  Future<sessionpb.ListSessionsResponse> listSessions(
    grpc.ServiceCall call,
    sessionpb.ListSessionsRequest request,
  ) async {
    listSessionsRequest = request;
    return sessionpb.ListSessionsResponse(
      sessions: [
        sessionpb.Session(
          sessionId: 'session-archived',
          title: 'Archived',
          status: 'archived',
          updatedAt: timestamppb.Timestamp(seconds: Int64(1), nanos: 900),
        ),
      ],
      page: commonpb.PageResponse(nextCursor: 'cursor-next'),
    );
  }

  @override
  Future<sessionpb.RenameSessionResponse> renameSession(
    grpc.ServiceCall call,
    sessionpb.RenameSessionRequest request,
  ) async {
    renameSessionRequest = request;
    return sessionpb.RenameSessionResponse(
      session: sessionpb.Session(
        sessionId: request.sessionId,
        title: request.title,
        status: 'active',
        updatedAt: timestamppb.Timestamp(seconds: Int64(2)),
      ),
    );
  }

  @override
  Future<sessionpb.ArchiveSessionResponse> archiveSession(
    grpc.ServiceCall call,
    sessionpb.ArchiveSessionRequest request,
  ) async {
    archiveSessionRequest = request;
    return sessionpb.ArchiveSessionResponse(
      session: sessionpb.Session(
        sessionId: request.sessionId,
        title: 'Renamed',
        status: 'archived',
        updatedAt: timestamppb.Timestamp(seconds: Int64(3)),
      ),
    );
  }

  @override
  Future<sessionpb.RestoreSessionResponse> restoreSession(
    grpc.ServiceCall call,
    sessionpb.RestoreSessionRequest request,
  ) async {
    restoreSessionRequest = request;
    return sessionpb.RestoreSessionResponse(
      session: sessionpb.Session(
        sessionId: request.sessionId,
        title: 'Renamed',
        status: 'active',
        updatedAt: timestamppb.Timestamp(seconds: Int64(4)),
      ),
    );
  }

  @override
  Future<sessionpb.ListMessagesResponse> listMessages(
    grpc.ServiceCall call,
    sessionpb.ListMessagesRequest request,
  ) async {
    listMessagesRequest = request;
    listMessagesDeadline = call.deadline;
    return sessionpb.ListMessagesResponse();
  }

  @override
  Future<sessionpb.SearchMessagesResponse> searchMessages(
    grpc.ServiceCall call,
    sessionpb.SearchMessagesRequest request,
  ) async {
    searchMessagesRequest = request;
    searchMessagesDeadline = call.deadline;
    searchMessagesCallCount++;
    final failure = searchMessagesError;
    if (failure != null) {
      throw failure;
    }
    return searchMessagesResponse;
  }

  sessionpb.GetSessionLocalEngineRequest? getSessionLocalEngineRequest;
  DateTime? getSessionLocalEngineDeadline;
  sessionpb.SetSessionLocalEngineRequest? setSessionLocalEngineRequest;
  sessionpb.ClearSessionLocalEngineRequest? clearSessionLocalEngineRequest;
  sessionpb.SessionLocalEngineResponse sessionLocalEngineResponse =
      sessionpb.SessionLocalEngineResponse();

  @override
  Future<sessionpb.SessionLocalEngineResponse> getSessionLocalEngine(
    grpc.ServiceCall call,
    sessionpb.GetSessionLocalEngineRequest request,
  ) async {
    getSessionLocalEngineRequest = request;
    getSessionLocalEngineDeadline = call.deadline;
    return sessionLocalEngineResponse;
  }

  @override
  Future<sessionpb.SessionLocalEngineResponse> setSessionLocalEngine(
    grpc.ServiceCall call,
    sessionpb.SetSessionLocalEngineRequest request,
  ) async {
    setSessionLocalEngineRequest = request;
    return sessionpb.SessionLocalEngineResponse(
      localEngineId: request.localEngineId,
      effectiveLocalEngineId: request.localEngineId,
      engine: commonpb.LocalEngineDescriptor(
        engineId: request.localEngineId,
        kind: request.localEngineId == localEngineIdOllama
            ? commonpb.LocalEngineKind.LOCAL_ENGINE_KIND_OLLAMA
            : commonpb.LocalEngineKind.LOCAL_ENGINE_KIND_DS4,
        displayName: localEngineDisplayLabel(request.localEngineId),
        available: true,
      ),
    );
  }

  @override
  Future<sessionpb.SessionLocalEngineResponse> clearSessionLocalEngine(
    grpc.ServiceCall call,
    sessionpb.ClearSessionLocalEngineRequest request,
  ) async {
    clearSessionLocalEngineRequest = request;
    return sessionpb.SessionLocalEngineResponse(
      localEngineId: '',
      effectiveLocalEngineId: localEngineIdDs4,
    );
  }

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

class _LocalEngineCapturingChatService extends chatgrpc.ChatServiceBase {
  chatpb.PrepareRemoteEgressRequest? lastPrepareRequest;
  chatpb.SendMessageRequest? lastSendRequest;

  @override
  Future<chatpb.PrepareRemoteEgressResponse> prepareRemoteEgress(
    grpc.ServiceCall call,
    chatpb.PrepareRemoteEgressRequest request,
  ) async {
    lastPrepareRequest = request;
    return chatpb.PrepareRemoteEgressResponse();
  }

  @override
  Stream<chatpb.ChatStreamEvent> sendMessage(
    grpc.ServiceCall call,
    chatpb.SendMessageRequest request,
  ) async* {
    lastSendRequest = request;
    yield chatpb.ChatStreamEvent(
      sessionId: request.sessionId,
      runQueued: chatpb.RunQueued(runId: 'run-local-1', jobId: 'job-1'),
    );
  }

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

class _LatestSequenceEventService extends eventgrpc.EventServiceBase {
  DateTime? deadline;

  @override
  Future<eventpb.ListEventsResponse> listEvents(
    grpc.ServiceCall call,
    eventpb.ListEventsRequest request,
  ) async {
    deadline = call.deadline;
    return eventpb.ListEventsResponse(latestSequence: Int64(700));
  }

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

class _CapturingMcpRegistryService extends mcpgrpc.McpRegistryServiceBase {
  mcppb.RegisterMcpServerRequest? registerMcpServerRequest;
  int registerMcpServerCallCount = 0;
  mcppb.McpServerDescriptor registerMcpServerResponse =
      mcppb.McpServerDescriptor();

  mcppb.ReimportMcpJsonRequest? reimportMcpJsonRequest;
  int reimportMcpJsonCallCount = 0;
  mcppb.ReimportMcpJsonResponse reimportMcpJsonResponse =
      mcppb.ReimportMcpJsonResponse();

  mcppb.RotateMcpServerTokenRequest? rotateMcpServerTokenRequest;
  int rotateMcpServerTokenCallCount = 0;
  mcppb.McpServerDescriptor rotateMcpServerTokenResponse =
      mcppb.McpServerDescriptor();

  mcppb.SetMcpServerCustomHeadersRequest? setMcpServerCustomHeadersRequest;
  int setMcpServerCustomHeadersCallCount = 0;
  mcppb.McpServerDescriptor setMcpServerCustomHeadersResponse =
      mcppb.McpServerDescriptor();

  mcppb.SetMcpServerOAuthConfigRequest? setMcpServerOAuthConfigRequest;
  int setMcpServerOAuthConfigCallCount = 0;
  mcppb.McpServerDescriptor setMcpServerOAuthConfigResponse =
      mcppb.McpServerDescriptor();

  mcppb.ListMcpServersRequest? listMcpServersRequest;
  int listMcpServersCallCount = 0;
  mcppb.ListMcpServersResponse listMcpServersResponse =
      mcppb.ListMcpServersResponse();

  mcppb.ListPseudoServerToolsRequest? listPseudoServerToolsRequest;
  mcppb.ListPseudoServerToolsResponse listPseudoServerToolsResponse =
      mcppb.ListPseudoServerToolsResponse();
  grpc.GrpcError? listPseudoServerToolsError;

  mcppb.UpdateToolPolicyByNameRequest? updateToolPolicyByNameRequest;
  mcppb.McpToolDescriptor updateToolPolicyByNameResponse =
      mcppb.McpToolDescriptor();
  grpc.GrpcError? updateToolPolicyByNameError;

  @override
  Future<mcppb.ListPseudoServerToolsResponse> listPseudoServerTools(
    grpc.ServiceCall call,
    mcppb.ListPseudoServerToolsRequest request,
  ) async {
    listPseudoServerToolsRequest = request;
    final error = listPseudoServerToolsError;
    if (error != null) throw error;
    return listPseudoServerToolsResponse;
  }

  @override
  Future<mcppb.McpToolDescriptor> updateToolPolicyByName(
    grpc.ServiceCall call,
    mcppb.UpdateToolPolicyByNameRequest request,
  ) async {
    updateToolPolicyByNameRequest = request;
    final error = updateToolPolicyByNameError;
    if (error != null) throw error;
    return updateToolPolicyByNameResponse;
  }

  @override
  Future<mcppb.ListMcpServersResponse> listMcpServers(
    grpc.ServiceCall call,
    mcppb.ListMcpServersRequest request,
  ) async {
    listMcpServersRequest = request;
    listMcpServersCallCount++;
    return listMcpServersResponse;
  }

  @override
  Future<mcppb.McpServerDescriptor> registerMcpServer(
    grpc.ServiceCall call,
    mcppb.RegisterMcpServerRequest request,
  ) async {
    registerMcpServerRequest = request;
    registerMcpServerCallCount++;
    return registerMcpServerResponse;
  }

  @override
  Future<mcppb.ReimportMcpJsonResponse> reimportMcpJson(
    grpc.ServiceCall call,
    mcppb.ReimportMcpJsonRequest request,
  ) async {
    reimportMcpJsonRequest = request;
    reimportMcpJsonCallCount++;
    return reimportMcpJsonResponse;
  }

  @override
  Future<mcppb.McpServerDescriptor> rotateMcpServerToken(
    grpc.ServiceCall call,
    mcppb.RotateMcpServerTokenRequest request,
  ) async {
    rotateMcpServerTokenRequest = request;
    rotateMcpServerTokenCallCount++;
    return rotateMcpServerTokenResponse;
  }

  @override
  Future<mcppb.McpServerDescriptor> setMcpServerCustomHeaders(
    grpc.ServiceCall call,
    mcppb.SetMcpServerCustomHeadersRequest request,
  ) async {
    setMcpServerCustomHeadersRequest = request;
    setMcpServerCustomHeadersCallCount++;
    return setMcpServerCustomHeadersResponse;
  }

  @override
  Future<mcppb.McpServerDescriptor> setMcpServerOAuthConfig(
    grpc.ServiceCall call,
    mcppb.SetMcpServerOAuthConfigRequest request,
  ) async {
    setMcpServerOAuthConfigRequest = request;
    setMcpServerOAuthConfigCallCount++;
    return setMcpServerOAuthConfigResponse;
  }

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

class _RemoteEgressChatService extends chatgrpc.ChatServiceBase {
  @override
  Future<chatpb.PrepareRemoteEgressResponse> prepareRemoteEgress(
    grpc.ServiceCall call,
    chatpb.PrepareRemoteEgressRequest request,
  ) async {
    return chatpb.PrepareRemoteEgressResponse(
      disclosure: commonpb.RemoteEgressDisclosure(
        challenge: 'challenge',
        provider: commonpb.ModelProvider.MODEL_PROVIDER_OPENAI_COMPATIBLE,
        model: 'remote-model',
        endpoint: 'https://models.example/v1',
        endpointHost: 'models.example',
        dataCategories: [
          commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_SKILL_CONTENT,
        ],
        expiresAt: timestamppb.Timestamp.fromDateTime(
          DateTime.utc(2026, 8, 22, 12),
        ),
        a2aPeers: [
          commonpb.A2aPeerEgressDestination(
            peerId: 'a2a_1',
            peerName: 'weather-bot',
            displayName: 'Weather Bot',
            endpoint: 'https://weather.example/a2a',
            endpointHost: 'weather.example',
            toolName: 'a2a.weather-bot',
          ),
        ],
        skills: [
          commonpb.SkillEgressDisclosure(
            skillId: 'writing/brief',
            displayName: 'Brief Writer',
            bodyMayBeSent: true,
          ),
          commonpb.SkillEgressDisclosure(
            skillId: 'ops/locked',
            displayName: 'Locked Skill',
            bodyMayBeSent: false,
          ),
        ],
      ),
    );
  }

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

class _FakeHealthService extends healthgrpc.HealthServiceBase {
  _FakeHealthService({
    required this.ok,
    this.serverVersion = '',
    this.schemaVersion = '',
    this.failVersion = false,
    this.checkError,
  });

  final bool ok;
  final String serverVersion;
  final String schemaVersion;
  final bool failVersion;
  final grpc.GrpcError? checkError;
  String? lastAuthHeader;

  @override
  Future<healthpb.HealthCheckResponse> check(
    grpc.ServiceCall call,
    healthpb.HealthCheckRequest request,
  ) async {
    lastAuthHeader = call.clientMetadata?['authorization'];
    if (checkError != null) throw checkError!;
    return healthpb.HealthCheckResponse(ok: ok);
  }

  @override
  Future<healthpb.VersionResponse> version(
    grpc.ServiceCall call,
    healthpb.VersionRequest request,
  ) async {
    if (failVersion) {
      throw const grpc.GrpcError.unimplemented('no version');
    }
    return healthpb.VersionResponse(
      version: serverVersion,
      schemaVersion: schemaVersion,
    );
  }
}

class _CapturingExternalAgentService
    extends agentgrpc.ExternalAgentServiceBase {
  agentpb.CreateExternalAgentRequest? createRequest;
  agentpb.UpdateExternalAgentRequest? updateRequest;

  @override
  Future<agentpb.ExternalAgent> createExternalAgent(
    grpc.ServiceCall call,
    agentpb.CreateExternalAgentRequest request,
  ) async {
    createRequest = request;
    return agentpb.ExternalAgent(
      agentId: 'agent_1',
      displayName: request.displayName,
      provider: request.provider,
      baseUrl: request.baseUrl,
      model: request.model,
      credentialRef: request.credentialRef,
      credentialAvailable: true,
      wireProtocol: request.wireProtocol,
      contextWindowTokens: request.contextWindowTokens,
      maxOutputTokens: request.maxOutputTokens,
    );
  }

  @override
  Future<agentpb.ExternalAgent> updateExternalAgent(
    grpc.ServiceCall call,
    agentpb.UpdateExternalAgentRequest request,
  ) async {
    updateRequest = request;
    return agentpb.ExternalAgent(
      agentId: request.agentId,
      displayName: request.displayName,
      provider: request.provider,
      baseUrl: request.baseUrl,
      model: request.model,
      credentialRef: request.credentialRef,
      credentialAvailable: true,
      wireProtocol: request.wireProtocol,
      contextWindowTokens: request.contextWindowTokens,
      maxOutputTokens: request.maxOutputTokens,
    );
  }

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

class _CapturingAgentHarnessService extends harnessgrpc.AgentHarnessServiceBase {
  harnesspb.CreateAgentHarnessRequest? createRequest;
  harnesspb.UpdateAgentHarnessRequest? updateRequest;
  harnesspb.DeleteAgentHarnessRequest? deleteRequest;
  DateTime? getSessionDeadline;
  harnesspb.SetSessionAgentHarnessRequest? setSessionRequest;
  harnesspb.ClearSessionAgentHarnessRequest? clearSessionRequest;

  harnesspb.AgentHarness _sampleHarness({
    String id = 'harness_1',
    String displayName = 'Antigravity',
    harnesspb.AgentHarnessVendor vendor =
        harnesspb.AgentHarnessVendor.AGENT_HARNESS_VENDOR_ANTIGRAVITY,
    harnesspb.AgentHarnessTransport transport =
        harnesspb.AgentHarnessTransport.AGENT_HARNESS_TRANSPORT_ACP_STDIO,
    String profileId = 'antigravity-local',
    String modelOverride = '',
    harnesspb.AgentHarnessGovernanceMode governanceMode = harnesspb
        .AgentHarnessGovernanceMode
        .AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY,
    bool turingMcpBridgeEnabled = false,
    bool ephemeralSessionMode = true,
    bool enabled = true,
    bool profileAvailable = true,
  }) {
    return harnesspb.AgentHarness(
      harnessId: id,
      displayName: displayName,
      vendor: vendor,
      transport: transport,
      profileId: profileId,
      modelOverride: modelOverride,
      governanceMode: governanceMode,
      turingMcpBridgeEnabled: turingMcpBridgeEnabled,
      ephemeralSessionMode: ephemeralSessionMode,
      enabled: enabled,
      profileAvailable: profileAvailable,
      createdAt: timestamppb.Timestamp.fromDateTime(DateTime.utc(2027, 1, 1)),
      updatedAt: timestamppb.Timestamp.fromDateTime(DateTime.utc(2027, 1, 1)),
    );
  }

  @override
  Future<harnesspb.ListAgentHarnessesResponse> listAgentHarnesses(
    grpc.ServiceCall call,
    harnesspb.ListAgentHarnessesRequest request,
  ) async {
    return harnesspb.ListAgentHarnessesResponse(
      harnesses: [_sampleHarness()],
      featureEnabled: true,
    );
  }

  @override
  Future<harnesspb.ListAvailableHarnessProfilesResponse>
  listAvailableHarnessProfiles(
    grpc.ServiceCall call,
    harnesspb.ListAvailableHarnessProfilesRequest request,
  ) async {
    return harnesspb.ListAvailableHarnessProfilesResponse(
      profiles: [
        harnesspb.AdvertisedHarnessProfile(
          profileId: 'ag-remote',
          vendor: harnesspb.AgentHarnessVendor.AGENT_HARNESS_VENDOR_ANTIGRAVITY,
          transport:
              harnesspb.AgentHarnessTransport.AGENT_HARNESS_TRANSPORT_HTTP_ACP,
          displayName: 'Antigravity Remote',
          defaultModel: 'default',
          supportsTuringMcpOnly: false,
          endpointHost: 'acp.example.com',
          supportsMcpBridge: false,
        ),
        harnesspb.AdvertisedHarnessProfile(
          profileId: 'claude-bridge',
          vendor: harnesspb.AgentHarnessVendor.AGENT_HARNESS_VENDOR_CLAUDE,
          transport:
              harnesspb.AgentHarnessTransport.AGENT_HARNESS_TRANSPORT_CLI_EXEC,
          displayName: 'Claude Bridge',
          defaultModel: 'claude-sonnet-4-5',
          supportsTuringMcpOnly: true,
          supportsMcpBridge: true,
        ),
      ],
      featureEnabled: true,
    );
  }

  @override
  Future<harnesspb.AgentHarness> createAgentHarness(
    grpc.ServiceCall call,
    harnesspb.CreateAgentHarnessRequest request,
  ) async {
    createRequest = request;
    return _sampleHarness(
      id: 'harness_created',
      displayName: request.displayName,
      vendor: request.vendor,
      transport: request.transport,
      profileId: request.profileId,
      modelOverride: request.modelOverride,
      governanceMode: request.governanceMode,
      turingMcpBridgeEnabled: request.turingMcpBridgeEnabled,
      ephemeralSessionMode: request.ephemeralSessionMode,
      enabled: request.enabled,
    );
  }

  @override
  Future<harnesspb.AgentHarness> updateAgentHarness(
    grpc.ServiceCall call,
    harnesspb.UpdateAgentHarnessRequest request,
  ) async {
    updateRequest = request;
    return _sampleHarness(
      id: request.harnessId,
      displayName: request.displayName,
      vendor: request.vendor,
      transport: request.transport,
      profileId: request.profileId,
      modelOverride: request.modelOverride,
      governanceMode: request.governanceMode,
      turingMcpBridgeEnabled: request.turingMcpBridgeEnabled,
      ephemeralSessionMode: request.ephemeralSessionMode,
      enabled: request.enabled,
    );
  }

  @override
  Future<harnesspb.DeleteAgentHarnessResponse> deleteAgentHarness(
    grpc.ServiceCall call,
    harnesspb.DeleteAgentHarnessRequest request,
  ) async {
    deleteRequest = request;
    return harnesspb.DeleteAgentHarnessResponse();
  }

  @override
  Future<harnesspb.SessionAgentHarnessResponse> getSessionAgentHarness(
    grpc.ServiceCall call,
    harnesspb.GetSessionAgentHarnessRequest request,
  ) async {
    getSessionDeadline = call.deadline;
    return harnesspb.SessionAgentHarnessResponse();
  }

  @override
  Future<harnesspb.SessionAgentHarnessResponse> setSessionAgentHarness(
    grpc.ServiceCall call,
    harnesspb.SetSessionAgentHarnessRequest request,
  ) async {
    setSessionRequest = request;
    return harnesspb.SessionAgentHarnessResponse(
      harness: _sampleHarness(id: request.harnessId),
    );
  }

  @override
  Future<harnesspb.SessionAgentHarnessResponse> clearSessionAgentHarness(
    grpc.ServiceCall call,
    harnesspb.ClearSessionAgentHarnessRequest request,
  ) async {
    clearSessionRequest = request;
    return harnesspb.SessionAgentHarnessResponse();
  }
}

class _HarnessRemoteEgressChatService extends chatgrpc.ChatServiceBase {
  @override
  Future<chatpb.PrepareRemoteEgressResponse> prepareRemoteEgress(
    grpc.ServiceCall call,
    chatpb.PrepareRemoteEgressRequest request,
  ) async {
    return chatpb.PrepareRemoteEgressResponse(
      disclosure: commonpb.RemoteEgressDisclosure(
        challenge: 'harness-challenge',
        provider: commonpb.ModelProvider.MODEL_PROVIDER_OPENAI_COMPATIBLE,
        model: 'default',
        endpoint: '',
        endpointHost: 'harness:antigravity/ag-remote@acp.example.com',
        dataCategories: [
          commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_CURRENT_MESSAGE,
          commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_TOOL_SCHEMAS,
          commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
          commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_TOOL_RESULTS,
        ],
        agentHarnessId: 'harness_42',
        agentHarnessVendor: 'antigravity',
        agentHarnessProfileId: 'ag-remote',
        agentHarnessGovernanceMode: 'harness_managed_disclosed',
        agentHarnessEphemeralSession: false,
        agentHarnessMcpBridgeEnabled: true,
        agentHarnessTransport: 'http_acp',
        expiresAt: timestamppb.Timestamp.fromDateTime(
          DateTime.utc(2027, 1, 1, 12),
        ),
      ),
    );
  }

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}
