import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';
import 'package:turing_flutter_app/generated/turing/v1/inbound_mcp.pb.dart'
    as inboundmcppb;
import 'package:turing_flutter_app/generated/turing/v1/webhooks.pb.dart'
    as webhookpb;
import 'package:turing_flutter_app/models/grpc_mappers.dart';
import 'package:turing_flutter_app/models/inbound_mcp.dart';
import 'package:turing_flutter_app/models/webhook.dart';

void main() {
  group('Inbound MCP mappers', () {
    test('maps every InboundMcpScope round-trip and handles unknown', () {
      for (final scope in InboundMcpScope.selectable) {
        final proto = GrpcMappers.inboundMcpScopeToProto(scope);
        expect(
          proto,
          isNot(inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_UNSPECIFIED),
        );
        expect(GrpcMappers.inboundMcpScopeToModel(proto), scope);
      }
      expect(
        GrpcMappers.inboundMcpScopeToProto(InboundMcpScope.unknown),
        inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_UNSPECIFIED,
      );
      expect(
        GrpcMappers.inboundMcpScopeToModel(
          inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_UNSPECIFIED,
        ),
        InboundMcpScope.unknown,
      );
    });

    test('maps InboundMcpClient metadata, scopes, timestamps, and unknown wire enums', () {
      final proto = inboundmcppb.InboundMcpClient(
        clientId: 'mcpcli_1',
        name: 'OpenAI Dots',
        tokenHint: '••••••••abcd',
        scopes: [
          inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_MEMORY_READ,
          inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE,
        ],
        allowedSessionIds: ['sess_a', 'sess_b'],
        status:
            inboundmcppb.InboundMcpClientStatus.INBOUND_MCP_CLIENT_STATUS_ACTIVE,
        createdAt: Timestamp(seconds: Int64(1795000000)),
        updatedAt: Timestamp(seconds: Int64(1795000100)),
        lastUsedAt: Timestamp(seconds: Int64(1795000200)),
        activeSubscriptionCount: 3,
      );

      final model = GrpcMappers.inboundMcpClientToModel(proto);
      expect(model.clientId, 'mcpcli_1');
      expect(model.name, 'OpenAI Dots');
      expect(model.tokenHint, '••••••••abcd');
      expect(model.scopes, [
        InboundMcpScope.memoryRead,
        InboundMcpScope.eventsSubscribe,
      ]);
      expect(model.allowedSessionIds, ['sess_a', 'sess_b']);
      expect(model.status, InboundMcpClientStatus.active);
      expect(model.isActive, isTrue);
      expect(model.isRevoked, isFalse);
      expect(model.createdAt, isNotNull);
      expect(model.updatedAt, isNotNull);
      expect(model.lastUsedAt, isNotNull);
      expect(model.revokedAt, isNull);
      expect(model.activeSubscriptionCount, 3);

      // Unknown wire status & unknown repeated scope field map safely to unknown.
      final futureProto = inboundmcppb.InboundMcpClient(
        clientId: 'mcpcli_future',
        name: 'Future Client',
        createdAt: Timestamp(seconds: Int64(9999999999999), nanos: 0),
      )
        ..unknownFields.mergeVarintField(4, Int64(99))
        ..unknownFields.mergeVarintField(6, Int64(77));

      final futureModel = GrpcMappers.inboundMcpClientToModel(futureProto);
      expect(futureModel.status, InboundMcpClientStatus.unknown);
      expect(futureModel.scopes, [InboundMcpScope.unknown]);
      expect(futureModel.createdAt, isNull);
    });

    test('maps one-time bearer token secrets from create and rotate responses', () {
      final created = GrpcMappers.inboundMcpClientSecretFromCreate(
        inboundmcppb.CreateInboundMcpClientResponse(
          client: inboundmcppb.InboundMcpClient(
            clientId: 'mcpcli_1',
            name: 'Claude Duet',
            tokenHint: '••••••••9999',
            status: inboundmcppb
                .InboundMcpClientStatus
                .INBOUND_MCP_CLIENT_STATUS_ACTIVE,
          ),
          bearerToken: 'tmcp_once_created',
        ),
      );
      expect(created.client.clientId, 'mcpcli_1');
      expect(created.bearerToken, 'tmcp_once_created');

      final rotated = GrpcMappers.inboundMcpClientSecretFromRotate(
        inboundmcppb.RotateInboundMcpClientTokenResponse(
          client: inboundmcppb.InboundMcpClient(
            clientId: 'mcpcli_1',
            name: 'Claude Duet',
            tokenHint: '••••••••8888',
            status: inboundmcppb
                .InboundMcpClientStatus
                .INBOUND_MCP_CLIENT_STATUS_ACTIVE,
          ),
          bearerToken: 'tmcp_once_rotated',
        ),
      );
      expect(rotated.client.tokenHint, '••••••••8888');
      expect(rotated.bearerToken, 'tmcp_once_rotated');
    });

    test('maps InboundMcpEventSubscription including unknown wire status', () {
      final active = GrpcMappers.inboundMcpEventSubscriptionToModel(
        inboundmcppb.InboundMcpEventSubscription(
          subscriptionId: 'sub_1',
          clientId: 'mcpcli_1',
          eventName: 'run.completed',
          callbackUrl: 'https://hooks.dots.example/events',
          status: inboundmcppb
              .InboundMcpSubscriptionStatus
              .INBOUND_MCP_SUBSCRIPTION_STATUS_ACTIVE,
          expiresAt: Timestamp(seconds: Int64(1795086400)),
          createdAt: Timestamp(seconds: Int64(1795000000)),
        ),
      );
      expect(active.subscriptionId, 'sub_1');
      expect(active.clientId, 'mcpcli_1');
      expect(active.eventName, 'run.completed');
      expect(active.callbackUrl, 'https://hooks.dots.example/events');
      expect(active.isActive, isTrue);
      expect(active.expiresAt, isNotNull);

      final unknown = GrpcMappers.inboundMcpEventSubscriptionToModel(
        inboundmcppb.InboundMcpEventSubscription(
          subscriptionId: 'sub_2',
        )..unknownFields.mergeVarintField(5, Int64(55)),
      );
      expect(unknown.status, InboundMcpSubscriptionStatus.unknown);
    });
  });

  group('Outbound Webhook mappers', () {
    test('maps WebhookAuthMode round-trip and handles unknown', () {
      for (final mode in WebhookAuthMode.selectable) {
        final proto = GrpcMappers.webhookAuthModeToProto(mode);
        expect(
          proto,
          isNot(webhookpb.WebhookAuthMode.WEBHOOK_AUTH_MODE_UNSPECIFIED),
        );
        expect(GrpcMappers.webhookAuthModeToModel(proto), mode);
      }
      expect(
        GrpcMappers.webhookAuthModeToProto(WebhookAuthMode.unknown),
        webhookpb.WebhookAuthMode.WEBHOOK_AUTH_MODE_UNSPECIFIED,
      );
      expect(
        GrpcMappers.webhookAuthModeToModel(
          webhookpb.WebhookAuthMode.WEBHOOK_AUTH_MODE_UNSPECIFIED,
        ),
        WebhookAuthMode.unknown,
      );
    });

    test('maps OutboundWebhooksCatalog, webhook fields, and unknown wire enums', () {
      final catalog = GrpcMappers.outboundWebhooksCatalogToModel(
        webhookpb.ListWebhooksResponse(
          credentialStorageConfigured: false,
          storageUnconfiguredReason: 'set TURING_INTEGRATION_KEY',
          webhooks: [
            webhookpb.OutboundWebhook(
              webhookId: 'wh_1',
              name: 'grok_daily',
              displayName: 'Grok Daily Routine',
              endpoint: 'https://hooks.grok.example/routines/daily',
              endpointHost: 'hooks.grok.example',
              authMode: webhookpb.WebhookAuthMode.WEBHOOK_AUTH_MODE_BEARER,
              credentialHint: '••••••••4321',
              status: webhookpb.WebhookStatus.WEBHOOK_STATUS_ACTIVE,
              grantedScopes: ['Send HTTPS POST requests.'],
              consentGrantedAt: Timestamp(seconds: Int64(1795000000)),
              createdAt: Timestamp(seconds: Int64(1795000000)),
              credentialUnreadable: true,
            ),
            webhookpb.OutboundWebhook(
              webhookId: 'wh_future',
              name: 'future_hook',
              endpoint: 'https://hooks.future.example/v2',
              createdAt: Timestamp(seconds: Int64(100), nanos: -5),
            )
              ..unknownFields.mergeVarintField(6, Int64(99))
              ..unknownFields.mergeVarintField(8, Int64(88)),
          ],
        ),
      );

      expect(catalog.credentialStorageConfigured, isFalse);
      expect(catalog.storageUnconfiguredReason, 'set TURING_INTEGRATION_KEY');
      expect(catalog.webhooks, hasLength(2));

      final first = catalog.webhooks.first;
      expect(first.webhookId, 'wh_1');
      expect(first.name, 'grok_daily');
      expect(first.label, 'Grok Daily Routine');
      expect(first.endpointHost, 'hooks.grok.example');
      expect(first.authMode, WebhookAuthMode.bearer);
      expect(first.credentialHint, '••••••••4321');
      expect(first.isActive, isTrue);
      expect(first.credentialUnreadable, isTrue);
      expect(first.grantedScopes, ['Send HTTPS POST requests.']);
      expect(first.consentGrantedAt, isNotNull);

      final second = catalog.webhooks.last;
      expect(second.label, 'future_hook');
      expect(second.authMode, WebhookAuthMode.unknown);
      expect(second.status, WebhookStatus.unknown);
      expect(second.createdAt, isNull);
    });
  });
}
