import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:grpc/grpc.dart' as grpc;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';
import 'package:turing_flutter_app/generated/turing/v1/channels.pbgrpc.dart'
    as channelgrpc;
import 'package:turing_flutter_app/generated/turing/v1/inbound_a2a.pbgrpc.dart'
    as inbounda2agrpc;
import 'package:turing_flutter_app/generated/turing/v1/inbound_mcp.pbgrpc.dart'
    as inboundmcpgrpc;
import 'package:turing_flutter_app/generated/turing/v1/webhooks.pbgrpc.dart'
    as webhookgrpc;
import 'package:turing_flutter_app/models/channel.dart';
import 'package:turing_flutter_app/models/inbound_a2a.dart';
import 'package:turing_flutter_app/models/inbound_mcp.dart';
import 'package:turing_flutter_app/models/webhook.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/grpc_client.dart';

void main() {
  Future<TuringGrpcApi> connect(List<grpc.Service> services) async {
    final server = grpc.Server.create(services: services);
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
      apiKey: 'bridge-key',
      channel: channel,
    );
  }

  group('TuringGrpcApi InboundMcpService', () {
    test('round-trips client CRUD, scope update, token rotate, and subscriptions', () async {
      final service = _FakeInboundMcpService();
      final api = await connect([service]);

      final created = await api.createInboundMcpClient(
        name: 'OpenAI Dots',
        scopes: const [
          InboundMcpScope.memoryRead,
          InboundMcpScope.eventsSubscribe,
        ],
        allowedSessionIds: const ['sess_1'],
      );
      expect(service.metadata['authorization'], 'Bearer bridge-key');
      expect(service.created.single.name, 'OpenAI Dots');
      expect(service.created.single.scopes, [
        inboundmcpgrpc.InboundMcpScope.INBOUND_MCP_SCOPE_MEMORY_READ,
        inboundmcpgrpc.InboundMcpScope.INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
      ]);
      expect(service.created.single.allowedSessionIds, ['sess_1']);
      expect(created.bearerToken, 'tmcp_created_once');
      expect(created.client.clientId, 'mcpcli_1');

      final listed = await api.listInboundMcpClients();
      expect(listed, hasLength(1));
      expect(listed.single.name, 'OpenAI Dots');

      final updated = await api.updateInboundMcpClientScopes(
        clientId: 'mcpcli_1',
        scopes: const [InboundMcpScope.tasksSubmit, InboundMcpScope.tasksRead],
        allowedSessionIds: const ['sess_1', 'sess_2'],
      );
      expect(service.updatedScopes.single.clientId, 'mcpcli_1');
      expect(updated.scopes, [
        InboundMcpScope.tasksSubmit,
        InboundMcpScope.tasksRead,
      ]);
      expect(updated.allowedSessionIds, ['sess_1', 'sess_2']);

      final rotated = await api.rotateInboundMcpClientToken(
        clientId: 'mcpcli_1',
      );
      expect(service.rotated.single.clientId, 'mcpcli_1');
      expect(rotated.bearerToken, 'tmcp_rotated_once');
      expect(rotated.client.tokenHint, '••••••••9876');

      final subs = await api.listInboundMcpEventSubscriptions(
        clientId: 'mcpcli_1',
      );
      expect(service.listedSubs.single.clientId, 'mcpcli_1');
      expect(subs, hasLength(1));
      expect(subs.single.eventName, 'run.completed');

      await api.revokeInboundMcpEventSubscription(subscriptionId: 'sub_1');
      expect(service.revokedSubs.single.subscriptionId, 'sub_1');

      final revoked = await api.revokeInboundMcpClient(clientId: 'mcpcli_1');
      expect(revoked.isRevoked, isTrue);

      await api.deleteInboundMcpClient(clientId: 'mcpcli_1');
      expect(service.deleted.single.clientId, 'mcpcli_1');
    });

    test('round-trips OAuth 2.1 requests, approval, denial, and egress policy updates', () async {
      final service = _FakeInboundMcpService();
      final api = await connect([service]);

      final created = await api.createInboundMcpClient(
        name: 'Claude Duet',
        scopes: const [InboundMcpScope.memoryRead],
        allowedSessionIds: const ['sess_duet'],
        redirectUris: const ['https://duet.claude.example/oauth/callback'],
        egressGranted: false,
        maxResponseBytes: 4096,
        allowedTools: const ['files/files.read'],
        hostProfile: 'claude_duet',
      );
      expect(service.created.single.name, 'Claude Duet');
      expect(service.created.single.scopes, [
        inboundmcpgrpc.InboundMcpScope.INBOUND_MCP_SCOPE_MEMORY_READ,
      ]);
      expect(service.created.single.allowedSessionIds, ['sess_duet']);
      expect(service.created.single.redirectUris, [
        'https://duet.claude.example/oauth/callback',
      ]);
      expect(service.created.single.hasEgressGranted(), isTrue);
      expect(service.created.single.egressGranted, isFalse);
      expect(service.created.single.maxResponseBytes, 4096);
      expect(service.created.single.allowedTools, ['files/files.read']);
      expect(service.created.single.hostProfile, 'claude_duet');
      expect(created.client.clientId, 'mcpcli_1');

      final updatedPolicy = await api.updateInboundMcpClientEgressPolicy(
        clientId: 'mcpcli_1',
        egressGranted: true,
        maxResponseBytes: 8192,
        allowedTools: const ['files/files.read', 'memory/memory.search'],
        redirectUris: const ['https://duet.claude.example/oauth/callback'],
        replaceAllowedTools: true,
        replaceRedirectUris: true,
      );
      expect(service.updatedPolicies.single.clientId, 'mcpcli_1');
      expect(service.updatedPolicies.single.egressGranted, isTrue);
      expect(service.updatedPolicies.single.maxResponseBytes, 8192);
      expect(service.updatedPolicies.single.allowedTools, [
        'files/files.read',
        'memory/memory.search',
      ]);
      expect(service.updatedPolicies.single.redirectUris, [
        'https://duet.claude.example/oauth/callback',
      ]);
      expect(service.updatedPolicies.single.replaceAllowedTools, isTrue);
      expect(service.updatedPolicies.single.replaceRedirectUris, isTrue);
      expect(updatedPolicy.egressGranted, isTrue);
      expect(updatedPolicy.maxResponseBytes, 8192);

      final oauthRequests = await api.listInboundMcpOAuthRequests(
        clientId: 'mcpcli_1',
      );
      expect(service.listedOAuthRequests.single.clientId, 'mcpcli_1');
      expect(oauthRequests, hasLength(1));
      expect(oauthRequests.single.requestId, 'req_1');
      expect(oauthRequests.single.isPending, isTrue);

      final approved = await api.approveInboundMcpOAuthRequest(
        requestId: 'req_1',
        approvedScopes: const [
          InboundMcpScope.memoryRead,
          InboundMcpScope.tasksSubmit,
        ],
        allowedSessionIds: const ['sess_1'],
        egressGranted: true,
        maxResponseBytes: 8192,
        allowedTools: const ['files/files.read'],
        replaceAllowedTools: true,
      );
      expect(service.approvedOAuthRequests.single.requestId, 'req_1');
      expect(service.approvedOAuthRequests.single.approvedScopes, [
        inboundmcpgrpc.InboundMcpScope.INBOUND_MCP_SCOPE_MEMORY_READ,
        inboundmcpgrpc.InboundMcpScope.INBOUND_MCP_SCOPE_TASKS_SUBMIT,
      ]);
      expect(service.approvedOAuthRequests.single.allowedSessionIds, [
        'sess_1',
      ]);
      expect(service.approvedOAuthRequests.single.egressGranted, isTrue);
      expect(service.approvedOAuthRequests.single.maxResponseBytes, 8192);
      expect(service.approvedOAuthRequests.single.allowedTools, [
        'files/files.read',
      ]);
      expect(service.approvedOAuthRequests.single.replaceAllowedTools, isTrue);
      expect(approved.authorizationCode, 'mcpcode_once_abc');
      expect(
        approved.callbackUrl,
        'https://dots.openai.example/cb?code=mcpcode_once_abc',
      );
      expect(approved.request.isApproved, isTrue);

      final denied = await api.denyInboundMcpOAuthRequest(requestId: 'req_2');
      expect(service.deniedOAuthRequests.single.requestId, 'req_2');
      expect(denied.isDenied, isTrue);
    });

    test('maps gRPC errors to TuringApiException codes', () async {
      final cases = {
        grpc.StatusCode.unimplemented: 'unimplemented',
        grpc.StatusCode.invalidArgument: 'invalid_argument',
        grpc.StatusCode.failedPrecondition: 'failed_precondition',
        grpc.StatusCode.internal: 'inbound_mcp_error',
      };
      for (final entry in cases.entries) {
        final api = await connect([_FakeInboundMcpService(failure: entry.key)]);
        await expectLater(
          api.listInboundMcpClients(),
          throwsA(
            isA<TuringApiException>().having(
              (error) => error.code,
              'code',
              entry.value,
            ),
          ),
        );
      }
    });
  });

  group('TuringGrpcApi WebhookService', () {
    test('round-trips list, create, revoke, and delete', () async {
      final service = _FakeWebhookService();
      final api = await connect([service]);

      final created = await api.createWebhook(
        name: 'grok_daily',
        displayName: 'Grok Daily',
        endpoint: 'https://hooks.grok.example/daily',
        authMode: WebhookAuthMode.standardWebhooksHmac,
        credential: 'whsec_testsecretvalue',
        consentAcknowledged: true,
      );
      expect(service.metadata['authorization'], 'Bearer bridge-key');
      expect(service.created.single.name, 'grok_daily');
      expect(service.created.single.displayName, 'Grok Daily');
      expect(service.created.single.endpoint, 'https://hooks.grok.example/daily');
      expect(
        service.created.single.authMode,
        webhookgrpc.WebhookAuthMode.WEBHOOK_AUTH_MODE_STANDARD_WEBHOOKS_HMAC,
      );
      expect(service.created.single.credential, 'whsec_testsecretvalue');
      expect(service.created.single.consentAcknowledged, isTrue);
      expect(created.webhookId, 'wh_1');

      final catalog = await api.listWebhooks();
      expect(catalog.credentialStorageConfigured, isTrue);
      expect(catalog.webhooks, hasLength(1));
      expect(catalog.webhooks.single.endpointHost, 'hooks.grok.example');

      final revoked = await api.revokeWebhook(webhookId: 'wh_1');
      expect(service.revoked.single.webhookId, 'wh_1');
      expect(revoked.isRevoked, isTrue);

      await api.deleteWebhook(webhookId: 'wh_1');
      expect(service.deleted.single.webhookId, 'wh_1');
    });

    test('maps gRPC errors to TuringApiException codes', () async {
      final cases = {
        grpc.StatusCode.unimplemented: 'unimplemented',
        grpc.StatusCode.permissionDenied: 'permission_denied',
        grpc.StatusCode.failedPrecondition: 'failed_precondition',
        grpc.StatusCode.internal: 'webhooks_error',
      };
      for (final entry in cases.entries) {
        final api = await connect([_FakeWebhookService(failure: entry.key)]);
        await expectLater(
          api.listWebhooks(),
          throwsA(
            isA<TuringApiException>().having(
              (error) => error.code,
              'code',
              entry.value,
            ),
          ),
        );
      }
    });
  });

  group('TuringGrpcApi InboundA2aService', () {
    test('round-trips peer CRUD, policy update, token rotate, and revoke', () async {
      final service = _FakeInboundA2aService();
      final api = await connect([service]);

      final created = await api.createInboundA2aPeer(
        name: 'Planner Peer',
        scopes: const [
          InboundA2aScope.cardRead,
          InboundA2aScope.tasksSubmit,
        ],
        allowedSessionIds: const ['sess_1'],
        allowedTools: const ['files/files.read'],
        allowedSkills: const ['dev/review'],
        maxRequestsPerMinute: 45,
        maxResponseBytes: 8192,
      );
      expect(service.metadata['authorization'], 'Bearer bridge-key');
      expect(service.created.single.name, 'Planner Peer');
      expect(service.created.single.allowedTools, ['files/files.read']);
      expect(service.created.single.allowedSkills, ['dev/review']);
      expect(service.created.single.maxRequestsPerMinute, 45);
      expect(service.created.single.maxResponseBytes, 8192);
      expect(created.bearerToken, 'ta2a_created_once');
      expect(created.peer.peerId, 'a2apeer_1');

      final listed = await api.listInboundA2aPeers();
      expect(listed, hasLength(1));
      expect(listed.single.name, 'Planner Peer');

      final updated = await api.updateInboundA2aPeerPolicy(
        peerId: 'a2apeer_1',
        scopes: const [InboundA2aScope.tasksRead, InboundA2aScope.tasksCancel],
        allowedSessionIds: const ['sess_1', 'sess_2'],
        allowedTools: const ['memory/memory.search'],
        allowedSkills: const ['ops/triage'],
        maxRequestsPerMinute: 60,
        maxResponseBytes: 12288,
      );
      expect(service.updatedPolicies.single.peerId, 'a2apeer_1');
      expect(updated.scopes, [
        InboundA2aScope.tasksRead,
        InboundA2aScope.tasksCancel,
      ]);
      expect(updated.maxRequestsPerMinute, 60);
      expect(updated.maxResponseBytes, 12288);

      final rotated = await api.rotateInboundA2aPeerToken(peerId: 'a2apeer_1');
      expect(service.rotated.single.peerId, 'a2apeer_1');
      expect(rotated.bearerToken, 'ta2a_rotated_once');

      final revoked = await api.revokeInboundA2aPeer(peerId: 'a2apeer_1');
      expect(revoked.isRevoked, isTrue);

      await api.deleteInboundA2aPeer(peerId: 'a2apeer_1');
      expect(service.deleted.single.peerId, 'a2apeer_1');
    });

    test('maps gRPC errors to TuringApiException codes', () async {
      final cases = {
        grpc.StatusCode.unimplemented: 'unimplemented',
        grpc.StatusCode.invalidArgument: 'invalid_argument',
        grpc.StatusCode.failedPrecondition: 'failed_precondition',
        grpc.StatusCode.internal: 'inbound_a2a_error',
      };
      for (final entry in cases.entries) {
        final api = await connect([_FakeInboundA2aService(failure: entry.key)]);
        await expectLater(
          api.listInboundA2aPeers(),
          throwsA(
            isA<TuringApiException>().having(
              (error) => error.code,
              'code',
              entry.value,
            ),
          ),
        );
      }
    });
  });

  group('TuringGrpcApi ChannelService', () {
    test('round-trips binding CRUD, token rotation, and delivery listing', () async {
      final service = _FakeChannelService();
      final api = await connect([service]);

      final created = await api.createChannelBinding(
        platform: ChannelPlatform.slack,
        displayName: 'Personal Slack DM',
        workspaceId: 'T01234567',
        ownerUserId: 'U01234567',
        dmChannelId: 'D01234567',
        sessionId: 'sess_dm',
        appToken: 'xapp-1-app-secret',
        botToken: 'xoxb-1-bot-secret',
        signingSecret: 'signing-secret-1',
        consentAcknowledged: true,
        disablePointerFallback: true,
      );
      expect(service.metadata['authorization'], 'Bearer bridge-key');
      expect(
        service.created.single.platform,
        channelgrpc.ChannelPlatform.CHANNEL_PLATFORM_SLACK,
      );
      expect(service.created.single.displayName, 'Personal Slack DM');
      expect(service.created.single.workspaceId, 'T01234567');
      expect(service.created.single.ownerUserId, 'U01234567');
      expect(service.created.single.dmChannelId, 'D01234567');
      expect(service.created.single.sessionId, 'sess_dm');
      expect(service.created.single.appToken, 'xapp-1-app-secret');
      expect(service.created.single.botToken, 'xoxb-1-bot-secret');
      expect(service.created.single.signingSecret, 'signing-secret-1');
      expect(service.created.single.consentAcknowledged, isTrue);
      expect(service.created.single.disablePointerFallback, isTrue);
      expect(created.bindingId, 'chb_1');

      final catalog = await api.listChannelBindings();
      expect(catalog.credentialStorageConfigured, isTrue);
      expect(catalog.bindings, hasLength(1));

      final rotated = await api.rotateChannelBindingTokens(
        bindingId: 'chb_1',
        appToken: 'xapp-2-new-secret',
      );
      expect(service.rotated.single.bindingId, 'chb_1');
      expect(service.rotated.single.appToken, 'xapp-2-new-secret');
      expect(rotated.appTokenHint, '••••••••cret');

      final deliveries = await api.listChannelDeliveries(
        bindingId: 'chb_1',
        limit: 25,
      );
      expect(service.listedDeliveries.single.bindingId, 'chb_1');
      expect(service.listedDeliveries.single.limit, 25);
      expect(deliveries, hasLength(1));
      expect(deliveries.single.status, ChannelDeliveryStatus.sent);

      final revoked = await api.revokeChannelBinding(bindingId: 'chb_1');
      expect(revoked.isRevoked, isTrue);

      await api.deleteChannelBinding(bindingId: 'chb_1');
      expect(service.deleted.single.bindingId, 'chb_1');
    });

    test('round-trips Telegram DM binding creation and bot-token-only rotation', () async {
      final service = _FakeChannelService();
      final api = await connect([service]);

      const tgBotToken = '123456789:AABBccDDeeFFggHHiiJJkkLLmmNN';
      final created = await api.createChannelBinding(
        platform: ChannelPlatform.telegram,
        displayName: 'Personal Telegram DM',
        workspaceId: 'telegram',
        ownerUserId: '123456789',
        dmChannelId: '123456789',
        appToken: '',
        botToken: tgBotToken,
        consentAcknowledged: true,
      );
      expect(
        service.created.single.platform,
        channelgrpc.ChannelPlatform.CHANNEL_PLATFORM_TELEGRAM,
      );
      expect(service.created.single.workspaceId, 'telegram');
      expect(service.created.single.ownerUserId, '123456789');
      expect(service.created.single.dmChannelId, '123456789');
      expect(service.created.single.appToken, isEmpty);
      expect(service.created.single.botToken, tgBotToken);
      expect(service.created.single.signingSecret, isEmpty);
      expect(created.platform, ChannelPlatform.telegram);

      final rotated = await api.rotateChannelBindingTokens(
        bindingId: created.bindingId,
        botToken: '123456789:ZZYYxxWWvvUUttSSrrQQppOOnn99',
      );
      expect(service.rotated.single.appToken, isEmpty);
      expect(service.rotated.single.signingSecret, isEmpty);
      expect(
        service.rotated.single.botToken,
        '123456789:ZZYYxxWWvvUUttSSrrQQppOOnn99',
      );
      expect(rotated.botTokenHint, '••••••••nn99');
    });

    test('maps gRPC errors to TuringApiException codes', () async {
      final cases = {
        grpc.StatusCode.unimplemented: 'unimplemented',
        grpc.StatusCode.permissionDenied: 'permission_denied',
        grpc.StatusCode.failedPrecondition: 'failed_precondition',
        grpc.StatusCode.internal: 'channels_error',
      };
      for (final entry in cases.entries) {
        final api = await connect([_FakeChannelService(failure: entry.key)]);
        await expectLater(
          api.listChannelBindings(),
          throwsA(
            isA<TuringApiException>().having(
              (error) => error.code,
              'code',
              entry.value,
            ),
          ),
        );
      }
    });
  });
}

class _FakeInboundMcpService extends inboundmcpgrpc.InboundMcpServiceBase {
  _FakeInboundMcpService({this.failure});

  final int? failure;
  Map<String, String> metadata = const {};
  final created = <inboundmcpgrpc.CreateInboundMcpClientRequest>[];
  final updatedScopes = <inboundmcpgrpc.UpdateInboundMcpClientScopesRequest>[];
  final updatedPolicies =
      <inboundmcpgrpc.UpdateInboundMcpClientEgressPolicyRequest>[];
  final rotated = <inboundmcpgrpc.RotateInboundMcpClientTokenRequest>[];
  final revoked = <inboundmcpgrpc.RevokeInboundMcpClientRequest>[];
  final deleted = <inboundmcpgrpc.DeleteInboundMcpClientRequest>[];
  final listedSubs = <inboundmcpgrpc.ListInboundMcpEventSubscriptionsRequest>[];
  final revokedSubs =
      <inboundmcpgrpc.RevokeInboundMcpEventSubscriptionRequest>[];
  final listedOAuthRequests =
      <inboundmcpgrpc.ListInboundMcpOAuthRequestsRequest>[];
  final approvedOAuthRequests =
      <inboundmcpgrpc.ApproveInboundMcpOAuthRequestRequest>[];
  final deniedOAuthRequests =
      <inboundmcpgrpc.DenyInboundMcpOAuthRequestRequest>[];

  void _check(grpc.ServiceCall call) {
    metadata = Map<String, String>.from(call.clientMetadata ?? const {});
    if (failure != null) {
      throw grpc.GrpcError.custom(failure!, 'simulated inbound_mcp failure');
    }
  }

  inboundmcpgrpc.InboundMcpClient _sampleClient({
    List<inboundmcpgrpc.InboundMcpScope>? scopes,
    List<String>? allowedSessions,
    String tokenHint = '••••••••1234',
    inboundmcpgrpc.InboundMcpClientStatus status =
        inboundmcpgrpc.InboundMcpClientStatus.INBOUND_MCP_CLIENT_STATUS_ACTIVE,
  }) => inboundmcpgrpc.InboundMcpClient(
    clientId: 'mcpcli_1',
    name: 'OpenAI Dots',
    tokenHint: tokenHint,
    scopes:
        scopes ??
        [inboundmcpgrpc.InboundMcpScope.INBOUND_MCP_SCOPE_MEMORY_READ],
    allowedSessionIds: allowedSessions ?? const ['sess_1'],
    status: status,
    createdAt: Timestamp(seconds: Int64(1795000000)),
  );

  @override
  Future<inboundmcpgrpc.CreateInboundMcpClientResponse> createInboundMcpClient(
    grpc.ServiceCall call,
    inboundmcpgrpc.CreateInboundMcpClientRequest request,
  ) async {
    _check(call);
    created.add(request);
    return inboundmcpgrpc.CreateInboundMcpClientResponse(
      client: _sampleClient(
        scopes: request.scopes,
        allowedSessions: request.allowedSessionIds,
      ),
      bearerToken: 'tmcp_created_once',
    );
  }

  @override
  Future<inboundmcpgrpc.ListInboundMcpClientsResponse> listInboundMcpClients(
    grpc.ServiceCall call,
    inboundmcpgrpc.ListInboundMcpClientsRequest request,
  ) async {
    _check(call);
    return inboundmcpgrpc.ListInboundMcpClientsResponse(
      clients: [_sampleClient()],
    );
  }

  @override
  Future<inboundmcpgrpc.InboundMcpClient> getInboundMcpClient(
    grpc.ServiceCall call,
    inboundmcpgrpc.GetInboundMcpClientRequest request,
  ) async {
    _check(call);
    return _sampleClient();
  }

  @override
  Future<inboundmcpgrpc.InboundMcpClient> updateInboundMcpClientScopes(
    grpc.ServiceCall call,
    inboundmcpgrpc.UpdateInboundMcpClientScopesRequest request,
  ) async {
    _check(call);
    updatedScopes.add(request);
    return _sampleClient(
      scopes: request.scopes,
      allowedSessions: request.allowedSessionIds,
    );
  }

  @override
  Future<inboundmcpgrpc.InboundMcpClient> updateInboundMcpClientEgressPolicy(
    grpc.ServiceCall call,
    inboundmcpgrpc.UpdateInboundMcpClientEgressPolicyRequest request,
  ) async {
    _check(call);
    updatedPolicies.add(request);
    return inboundmcpgrpc.InboundMcpClient(
      clientId: request.clientId,
      name: 'Claude Duet',
      status: inboundmcpgrpc
          .InboundMcpClientStatus
          .INBOUND_MCP_CLIENT_STATUS_ACTIVE,
      egressGranted: request.egressGranted,
      maxResponseBytes: request.maxResponseBytes,
      allowedTools: request.allowedTools,
      redirectUris: request.redirectUris,
    );
  }

  @override
  Future<inboundmcpgrpc.ListInboundMcpOAuthRequestsResponse>
  listInboundMcpOAuthRequests(
    grpc.ServiceCall call,
    inboundmcpgrpc.ListInboundMcpOAuthRequestsRequest request,
  ) async {
    _check(call);
    listedOAuthRequests.add(request);
    return inboundmcpgrpc.ListInboundMcpOAuthRequestsResponse(
      requests: [
        inboundmcpgrpc.InboundMcpOAuthRequest(
          requestId: 'req_1',
          clientId: 'mcpcli_1',
          clientName: 'OpenAI Dots',
          redirectUri: 'https://dots.openai.example/cb',
          requestedScopes: [
            inboundmcpgrpc.InboundMcpScope.INBOUND_MCP_SCOPE_MEMORY_READ,
          ],
          status: inboundmcpgrpc
              .InboundMcpOAuthRequestStatus
              .INBOUND_MCP_OAUTH_REQUEST_STATUS_PENDING,
          expiresAt: Timestamp(seconds: Int64(1795000600)),
        ),
      ],
    );
  }

  @override
  Future<inboundmcpgrpc.ApproveInboundMcpOAuthRequestResponse>
  approveInboundMcpOAuthRequest(
    grpc.ServiceCall call,
    inboundmcpgrpc.ApproveInboundMcpOAuthRequestRequest request,
  ) async {
    _check(call);
    approvedOAuthRequests.add(request);
    return inboundmcpgrpc.ApproveInboundMcpOAuthRequestResponse(
      request: inboundmcpgrpc.InboundMcpOAuthRequest(
        requestId: request.requestId,
        clientId: 'mcpcli_1',
        clientName: 'OpenAI Dots',
        redirectUri: 'https://dots.openai.example/cb',
        approvedScopes: request.approvedScopes,
        status: inboundmcpgrpc
            .InboundMcpOAuthRequestStatus
            .INBOUND_MCP_OAUTH_REQUEST_STATUS_APPROVED,
        decidedAt: Timestamp(seconds: Int64(1795000100)),
      ),
      authorizationCode: 'mcpcode_once_abc',
      callbackUrl: 'https://dots.openai.example/cb?code=mcpcode_once_abc',
    );
  }

  @override
  Future<inboundmcpgrpc.InboundMcpOAuthRequest> denyInboundMcpOAuthRequest(
    grpc.ServiceCall call,
    inboundmcpgrpc.DenyInboundMcpOAuthRequestRequest request,
  ) async {
    _check(call);
    deniedOAuthRequests.add(request);
    return inboundmcpgrpc.InboundMcpOAuthRequest(
      requestId: request.requestId,
      clientId: 'mcpcli_1',
      clientName: 'OpenAI Dots',
      redirectUri: 'https://dots.openai.example/cb',
      status: inboundmcpgrpc
          .InboundMcpOAuthRequestStatus
          .INBOUND_MCP_OAUTH_REQUEST_STATUS_DENIED,
    );
  }

  @override
  Future<inboundmcpgrpc.RotateInboundMcpClientTokenResponse>
  rotateInboundMcpClientToken(
    grpc.ServiceCall call,
    inboundmcpgrpc.RotateInboundMcpClientTokenRequest request,
  ) async {
    _check(call);
    rotated.add(request);
    return inboundmcpgrpc.RotateInboundMcpClientTokenResponse(
      client: _sampleClient(tokenHint: '••••••••9876'),
      bearerToken: 'tmcp_rotated_once',
    );
  }

  @override
  Future<inboundmcpgrpc.InboundMcpClient> revokeInboundMcpClient(
    grpc.ServiceCall call,
    inboundmcpgrpc.RevokeInboundMcpClientRequest request,
  ) async {
    _check(call);
    revoked.add(request);
    return _sampleClient(
      status: inboundmcpgrpc
          .InboundMcpClientStatus
          .INBOUND_MCP_CLIENT_STATUS_REVOKED,
    );
  }

  @override
  Future<inboundmcpgrpc.DeleteInboundMcpClientResponse> deleteInboundMcpClient(
    grpc.ServiceCall call,
    inboundmcpgrpc.DeleteInboundMcpClientRequest request,
  ) async {
    _check(call);
    deleted.add(request);
    return inboundmcpgrpc.DeleteInboundMcpClientResponse();
  }

  @override
  Future<inboundmcpgrpc.ListInboundMcpEventSubscriptionsResponse>
  listInboundMcpEventSubscriptions(
    grpc.ServiceCall call,
    inboundmcpgrpc.ListInboundMcpEventSubscriptionsRequest request,
  ) async {
    _check(call);
    listedSubs.add(request);
    return inboundmcpgrpc.ListInboundMcpEventSubscriptionsResponse(
      subscriptions: [
        inboundmcpgrpc.InboundMcpEventSubscription(
          subscriptionId: 'sub_1',
          clientId: 'mcpcli_1',
          eventName: 'run.completed',
          callbackUrl: 'https://hooks.dots.example/events',
          status: inboundmcpgrpc
              .InboundMcpSubscriptionStatus
              .INBOUND_MCP_SUBSCRIPTION_STATUS_ACTIVE,
          createdAt: Timestamp(seconds: Int64(1795000000)),
        ),
      ],
    );
  }

  @override
  Future<inboundmcpgrpc.RevokeInboundMcpEventSubscriptionResponse>
  revokeInboundMcpEventSubscription(
    grpc.ServiceCall call,
    inboundmcpgrpc.RevokeInboundMcpEventSubscriptionRequest request,
  ) async {
    _check(call);
    revokedSubs.add(request);
    return inboundmcpgrpc.RevokeInboundMcpEventSubscriptionResponse();
  }
}

class _FakeWebhookService extends webhookgrpc.WebhookServiceBase {
  _FakeWebhookService({this.failure});

  final int? failure;
  Map<String, String> metadata = const {};
  final created = <webhookgrpc.CreateWebhookRequest>[];
  final revoked = <webhookgrpc.RevokeWebhookRequest>[];
  final deleted = <webhookgrpc.DeleteWebhookRequest>[];

  void _check(grpc.ServiceCall call) {
    metadata = Map<String, String>.from(call.clientMetadata ?? const {});
    if (failure != null) {
      throw grpc.GrpcError.custom(failure!, 'simulated webhook failure');
    }
  }

  webhookgrpc.OutboundWebhook _sampleWebhook({
    webhookgrpc.WebhookStatus status =
        webhookgrpc.WebhookStatus.WEBHOOK_STATUS_ACTIVE,
  }) => webhookgrpc.OutboundWebhook(
    webhookId: 'wh_1',
    name: 'grok_daily',
    displayName: 'Grok Daily',
    endpoint: 'https://hooks.grok.example/daily',
    endpointHost: 'hooks.grok.example',
    authMode:
        webhookgrpc.WebhookAuthMode.WEBHOOK_AUTH_MODE_STANDARD_WEBHOOKS_HMAC,
    credentialHint: '••••••••value',
    status: status,
    createdAt: Timestamp(seconds: Int64(1795000000)),
  );

  @override
  Future<webhookgrpc.OutboundWebhook> createWebhook(
    grpc.ServiceCall call,
    webhookgrpc.CreateWebhookRequest request,
  ) async {
    _check(call);
    created.add(request);
    return _sampleWebhook();
  }

  @override
  Future<webhookgrpc.ListWebhooksResponse> listWebhooks(
    grpc.ServiceCall call,
    webhookgrpc.ListWebhooksRequest request,
  ) async {
    _check(call);
    return webhookgrpc.ListWebhooksResponse(
      webhooks: [_sampleWebhook()],
      credentialStorageConfigured: true,
    );
  }

  @override
  Future<webhookgrpc.OutboundWebhook> getWebhook(
    grpc.ServiceCall call,
    webhookgrpc.GetWebhookRequest request,
  ) async {
    _check(call);
    return _sampleWebhook();
  }

  @override
  Future<webhookgrpc.OutboundWebhook> revokeWebhook(
    grpc.ServiceCall call,
    webhookgrpc.RevokeWebhookRequest request,
  ) async {
    _check(call);
    revoked.add(request);
    return _sampleWebhook(
      status: webhookgrpc.WebhookStatus.WEBHOOK_STATUS_REVOKED,
    );
  }

  @override
  Future<webhookgrpc.DeleteWebhookResponse> deleteWebhook(
    grpc.ServiceCall call,
    webhookgrpc.DeleteWebhookRequest request,
  ) async {
    _check(call);
    deleted.add(request);
    return webhookgrpc.DeleteWebhookResponse();
  }

  @override
  Future<webhookgrpc.ListWebhookToolsResponse> listWebhookTools(
    grpc.ServiceCall call,
    webhookgrpc.ListWebhookToolsRequest request,
  ) async {
    throw grpc.GrpcError.unimplemented();
  }

  @override
  Future<webhookgrpc.CallWebhookToolResponse> callWebhookTool(
    grpc.ServiceCall call,
    webhookgrpc.CallWebhookToolRequest request,
  ) async {
    throw grpc.GrpcError.unimplemented();
  }
}

class _FakeInboundA2aService extends inbounda2agrpc.InboundA2aServiceBase {
  _FakeInboundA2aService({this.failure});

  final int? failure;
  Map<String, String> metadata = const {};
  final created = <inbounda2agrpc.CreateInboundA2aPeerRequest>[];
  final updatedPolicies = <inbounda2agrpc.UpdateInboundA2aPeerPolicyRequest>[];
  final rotated = <inbounda2agrpc.RotateInboundA2aPeerTokenRequest>[];
  final revoked = <inbounda2agrpc.RevokeInboundA2aPeerRequest>[];
  final deleted = <inbounda2agrpc.DeleteInboundA2aPeerRequest>[];

  void _check(grpc.ServiceCall call) {
    metadata = Map<String, String>.from(call.clientMetadata ?? const {});
    if (failure != null) {
      throw grpc.GrpcError.custom(failure!, 'simulated inbound_a2a failure');
    }
  }

  inbounda2agrpc.InboundA2aPeer _samplePeer({
    List<inbounda2agrpc.InboundA2aScope>? scopes,
    List<String>? allowedSessions,
    List<String>? allowedTools,
    List<String>? allowedSkills,
    int maxRequestsPerMinute = 45,
    int maxResponseBytes = 8192,
    inbounda2agrpc.InboundA2aPeerStatus status =
        inbounda2agrpc.InboundA2aPeerStatus.INBOUND_A2A_PEER_STATUS_ACTIVE,
  }) => inbounda2agrpc.InboundA2aPeer(
    peerId: 'a2apeer_1',
    name: 'Planner Peer',
    tokenHint: '••••••••7777',
    scopes:
        scopes ?? [inbounda2agrpc.InboundA2aScope.INBOUND_A2A_SCOPE_CARD_READ],
    allowedSessionIds: allowedSessions ?? const ['sess_1'],
    allowedTools: allowedTools ?? const ['files/files.read'],
    allowedSkills: allowedSkills ?? const ['dev/review'],
    maxRequestsPerMinute: maxRequestsPerMinute,
    maxResponseBytes: maxResponseBytes,
    status: status,
    createdAt: Timestamp(seconds: Int64(1795000000)),
  );

  @override
  Future<inbounda2agrpc.CreateInboundA2aPeerResponse> createInboundA2aPeer(
    grpc.ServiceCall call,
    inbounda2agrpc.CreateInboundA2aPeerRequest request,
  ) async {
    _check(call);
    created.add(request);
    return inbounda2agrpc.CreateInboundA2aPeerResponse(
      peer: _samplePeer(
        scopes: request.scopes,
        allowedSessions: request.allowedSessionIds,
        allowedTools: request.allowedTools,
        allowedSkills: request.allowedSkills,
        maxRequestsPerMinute: request.maxRequestsPerMinute,
        maxResponseBytes: request.maxResponseBytes,
      ),
      bearerToken: 'ta2a_created_once',
    );
  }

  @override
  Future<inbounda2agrpc.ListInboundA2aPeersResponse> listInboundA2aPeers(
    grpc.ServiceCall call,
    inbounda2agrpc.ListInboundA2aPeersRequest request,
  ) async {
    _check(call);
    return inbounda2agrpc.ListInboundA2aPeersResponse(peers: [_samplePeer()]);
  }

  @override
  Future<inbounda2agrpc.InboundA2aPeer> getInboundA2aPeer(
    grpc.ServiceCall call,
    inbounda2agrpc.GetInboundA2aPeerRequest request,
  ) async {
    _check(call);
    return _samplePeer();
  }

  @override
  Future<inbounda2agrpc.InboundA2aPeer> updateInboundA2aPeerPolicy(
    grpc.ServiceCall call,
    inbounda2agrpc.UpdateInboundA2aPeerPolicyRequest request,
  ) async {
    _check(call);
    updatedPolicies.add(request);
    return _samplePeer(
      scopes: request.scopes,
      allowedSessions: request.allowedSessionIds,
      allowedTools: request.allowedTools,
      allowedSkills: request.allowedSkills,
      maxRequestsPerMinute: request.maxRequestsPerMinute,
      maxResponseBytes: request.maxResponseBytes,
    );
  }

  @override
  Future<inbounda2agrpc.RotateInboundA2aPeerTokenResponse>
  rotateInboundA2aPeerToken(
    grpc.ServiceCall call,
    inbounda2agrpc.RotateInboundA2aPeerTokenRequest request,
  ) async {
    _check(call);
    rotated.add(request);
    return inbounda2agrpc.RotateInboundA2aPeerTokenResponse(
      peer: _samplePeer(),
      bearerToken: 'ta2a_rotated_once',
    );
  }

  @override
  Future<inbounda2agrpc.InboundA2aPeer> revokeInboundA2aPeer(
    grpc.ServiceCall call,
    inbounda2agrpc.RevokeInboundA2aPeerRequest request,
  ) async {
    _check(call);
    revoked.add(request);
    return _samplePeer(
      status:
          inbounda2agrpc.InboundA2aPeerStatus.INBOUND_A2A_PEER_STATUS_REVOKED,
    );
  }

  @override
  Future<inbounda2agrpc.DeleteInboundA2aPeerResponse> deleteInboundA2aPeer(
    grpc.ServiceCall call,
    inbounda2agrpc.DeleteInboundA2aPeerRequest request,
  ) async {
    _check(call);
    deleted.add(request);
    return inbounda2agrpc.DeleteInboundA2aPeerResponse();
  }
}

class _FakeChannelService extends channelgrpc.ChannelServiceBase {
  _FakeChannelService({this.failure});

  final int? failure;
  Map<String, String> metadata = const {};
  final created = <channelgrpc.CreateChannelBindingRequest>[];
  final rotated = <channelgrpc.RotateChannelBindingTokensRequest>[];
  final revoked = <channelgrpc.RevokeChannelBindingRequest>[];
  final deleted = <channelgrpc.DeleteChannelBindingRequest>[];
  final listedDeliveries = <channelgrpc.ListChannelDeliveriesRequest>[];

  void _check(grpc.ServiceCall call) {
    metadata = Map<String, String>.from(call.clientMetadata ?? const {});
    if (failure != null) {
      throw grpc.GrpcError.custom(failure!, 'simulated channel failure');
    }
  }

  channelgrpc.ChannelBinding _sampleBinding({
    channelgrpc.ChannelPlatform platform =
        channelgrpc.ChannelPlatform.CHANNEL_PLATFORM_SLACK,
    channelgrpc.ChannelBindingStatus status =
        channelgrpc.ChannelBindingStatus.CHANNEL_BINDING_STATUS_ACTIVE,
    String appTokenHint = '••••••••app1',
    String botTokenHint = '••••••••bot1',
  }) => channelgrpc.ChannelBinding(
    bindingId: 'chb_1',
    platform: platform,
    displayName: platform == channelgrpc.ChannelPlatform.CHANNEL_PLATFORM_TELEGRAM
        ? 'Personal Telegram DM'
        : 'Personal Slack DM',
    workspaceId: platform == channelgrpc.ChannelPlatform.CHANNEL_PLATFORM_TELEGRAM
        ? 'telegram'
        : 'T01234567',
    ownerUserId: platform == channelgrpc.ChannelPlatform.CHANNEL_PLATFORM_TELEGRAM
        ? '123456789'
        : 'U01234567',
    dmChannelId: platform == channelgrpc.ChannelPlatform.CHANNEL_PLATFORM_TELEGRAM
        ? '123456789'
        : 'D01234567',
    sessionId: 'sess_dm',
    appTokenHint: platform == channelgrpc.ChannelPlatform.CHANNEL_PLATFORM_TELEGRAM
        ? ''
        : appTokenHint,
    botTokenHint: botTokenHint,
    status: status,
    allowPointerFallback: false,
    createdAt: Timestamp(seconds: Int64(1795000000)),
  );

  @override
  Future<channelgrpc.ListChannelBindingsResponse> listChannelBindings(
    grpc.ServiceCall call,
    channelgrpc.ListChannelBindingsRequest request,
  ) async {
    _check(call);
    return channelgrpc.ListChannelBindingsResponse(
      bindings: [_sampleBinding()],
      credentialStorageConfigured: true,
    );
  }

  @override
  Future<channelgrpc.ChannelBinding> getChannelBinding(
    grpc.ServiceCall call,
    channelgrpc.GetChannelBindingRequest request,
  ) async {
    _check(call);
    return _sampleBinding();
  }

  @override
  Future<channelgrpc.ChannelBinding> createChannelBinding(
    grpc.ServiceCall call,
    channelgrpc.CreateChannelBindingRequest request,
  ) async {
    _check(call);
    created.add(request);
    return _sampleBinding(platform: request.platform);
  }

  @override
  Future<channelgrpc.ChannelBinding> rotateChannelBindingTokens(
    grpc.ServiceCall call,
    channelgrpc.RotateChannelBindingTokensRequest request,
  ) async {
    _check(call);
    rotated.add(request);
    final lastPlatform = created.isNotEmpty
        ? created.last.platform
        : channelgrpc.ChannelPlatform.CHANNEL_PLATFORM_SLACK;
    final botHint = request.botToken.length >= 4
        ? '••••••••${request.botToken.substring(request.botToken.length - 4)}'
        : '••••••••bot1';
    return _sampleBinding(
      platform: lastPlatform,
      appTokenHint: '••••••••cret',
      botTokenHint: botHint,
    );
  }

  @override
  Future<channelgrpc.ChannelBinding> revokeChannelBinding(
    grpc.ServiceCall call,
    channelgrpc.RevokeChannelBindingRequest request,
  ) async {
    _check(call);
    revoked.add(request);
    return _sampleBinding(
      status: channelgrpc.ChannelBindingStatus.CHANNEL_BINDING_STATUS_REVOKED,
    );
  }

  @override
  Future<channelgrpc.DeleteChannelBindingResponse> deleteChannelBinding(
    grpc.ServiceCall call,
    channelgrpc.DeleteChannelBindingRequest request,
  ) async {
    _check(call);
    deleted.add(request);
    return channelgrpc.DeleteChannelBindingResponse();
  }

  @override
  Future<channelgrpc.ListChannelDeliveriesResponse> listChannelDeliveries(
    grpc.ServiceCall call,
    channelgrpc.ListChannelDeliveriesRequest request,
  ) async {
    _check(call);
    listedDeliveries.add(request);
    return channelgrpc.ListChannelDeliveriesResponse(
      deliveries: [
        channelgrpc.ChannelDelivery(
          deliveryId: 'chd_1',
          bindingId: 'chb_1',
          sessionId: 'sess_dm',
          reason: channelgrpc
              .ChannelDeliveryReason
              .CHANNEL_DELIVERY_REASON_TURN_REPLY,
          status:
              channelgrpc.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_SENT,
          sequence: Int64(1),
          generation: Int64(1),
          attemptCount: 1,
          maxAttempts: 3,
        ),
      ],
    );
  }

  @override
  Future<channelgrpc.IngestChannelEventResponse> ingestChannelEvent(
    grpc.ServiceCall call,
    channelgrpc.IngestChannelEventRequest request,
  ) async => throw grpc.GrpcError.unimplemented();

  @override
  Future<channelgrpc.PollOutboundDeliveriesResponse> pollOutboundDeliveries(
    grpc.ServiceCall call,
    channelgrpc.PollOutboundDeliveriesRequest request,
  ) async => throw grpc.GrpcError.unimplemented();

  @override
  Future<channelgrpc.ReportDeliveryOutcomeResponse> reportDeliveryOutcome(
    grpc.ServiceCall call,
    channelgrpc.ReportDeliveryOutcomeRequest request,
  ) async => throw grpc.GrpcError.unimplemented();
}
