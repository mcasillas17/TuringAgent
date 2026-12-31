import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:grpc/grpc.dart' as grpc;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';
import 'package:turing_flutter_app/generated/turing/v1/inbound_mcp.pbgrpc.dart'
    as inboundmcpgrpc;
import 'package:turing_flutter_app/generated/turing/v1/webhooks.pbgrpc.dart'
    as webhookgrpc;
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
}

class _FakeInboundMcpService extends inboundmcpgrpc.InboundMcpServiceBase {
  _FakeInboundMcpService({this.failure});

  final int? failure;
  Map<String, String> metadata = const {};
  final created = <inboundmcpgrpc.CreateInboundMcpClientRequest>[];
  final updatedScopes = <inboundmcpgrpc.UpdateInboundMcpClientScopesRequest>[];
  final rotated = <inboundmcpgrpc.RotateInboundMcpClientTokenRequest>[];
  final revoked = <inboundmcpgrpc.RevokeInboundMcpClientRequest>[];
  final deleted = <inboundmcpgrpc.DeleteInboundMcpClientRequest>[];
  final listedSubs = <inboundmcpgrpc.ListInboundMcpEventSubscriptionsRequest>[];
  final revokedSubs =
      <inboundmcpgrpc.RevokeInboundMcpEventSubscriptionRequest>[];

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
    return _sampleClient();
  }

  @override
  Future<inboundmcpgrpc.ListInboundMcpOAuthRequestsResponse>
  listInboundMcpOAuthRequests(
    grpc.ServiceCall call,
    inboundmcpgrpc.ListInboundMcpOAuthRequestsRequest request,
  ) async {
    _check(call);
    return inboundmcpgrpc.ListInboundMcpOAuthRequestsResponse();
  }

  @override
  Future<inboundmcpgrpc.ApproveInboundMcpOAuthRequestResponse>
  approveInboundMcpOAuthRequest(
    grpc.ServiceCall call,
    inboundmcpgrpc.ApproveInboundMcpOAuthRequestRequest request,
  ) async {
    _check(call);
    return inboundmcpgrpc.ApproveInboundMcpOAuthRequestResponse();
  }

  @override
  Future<inboundmcpgrpc.InboundMcpOAuthRequest> denyInboundMcpOAuthRequest(
    grpc.ServiceCall call,
    inboundmcpgrpc.DenyInboundMcpOAuthRequestRequest request,
  ) async {
    _check(call);
    return inboundmcpgrpc.InboundMcpOAuthRequest();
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
