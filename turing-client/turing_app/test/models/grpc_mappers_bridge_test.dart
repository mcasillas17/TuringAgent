import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';
import 'package:turing_flutter_app/generated/turing/v1/channels.pb.dart'
    as channelpb;
import 'package:turing_flutter_app/generated/turing/v1/inbound_a2a.pb.dart'
    as inbounda2apb;
import 'package:turing_flutter_app/generated/turing/v1/inbound_mcp.pb.dart'
    as inboundmcppb;
import 'package:turing_flutter_app/generated/turing/v1/webhooks.pb.dart'
    as webhookpb;
import 'package:turing_flutter_app/models/channel.dart';
import 'package:turing_flutter_app/models/grpc_mappers.dart';
import 'package:turing_flutter_app/models/inbound_a2a.dart';
import 'package:turing_flutter_app/models/inbound_mcp.dart';
import 'package:turing_flutter_app/models/webhook.dart';

void main() {
  group('Inbound MCP mappers', () {
    test('maps every InboundMcpScope round-trip and handles unknown', () {
      expect(
        InboundMcpScope.selectable,
        containsAll([
          InboundMcpScope.memoryRead,
          InboundMcpScope.memoryPropose,
          InboundMcpScope.tasksSubmit,
          InboundMcpScope.tasksRead,
          InboundMcpScope.eventsSubscribe,
          InboundMcpScope.teamRead,
          InboundMcpScope.teamDelegate,
          InboundMcpScope.memoryTracesRead,
        ]),
      );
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

    test('maps InboundMcpClient OAuth 2.1, host profile, egress, tools, and unknown auth mode', () {
      final proto = inboundmcppb.InboundMcpClient(
        clientId: 'mcpcli_oauth',
        name: 'OpenAI Dots',
        status:
            inboundmcppb.InboundMcpClientStatus.INBOUND_MCP_CLIENT_STATUS_ACTIVE,
        authMode:
            inboundmcppb.InboundMcpAuthMode.INBOUND_MCP_AUTH_MODE_OAUTH_PUBLIC,
        redirectUris: ['https://dots.openai.example/callback'],
        egressGranted: true,
        maxResponseBytes: 8192,
        allowedTools: ['files/files.read', 'memory/memory.search'],
        hostProfile: 'openai-dots',
      );
      final model = GrpcMappers.inboundMcpClientToModel(proto);
      expect(model.authMode, InboundMcpAuthMode.oauthPublic);
      expect(model.isOAuth, isTrue);
      expect(model.redirectUris, ['https://dots.openai.example/callback']);
      expect(model.egressGranted, isTrue);
      expect(model.maxResponseBytes, 8192);
      expect(model.allowedTools, ['files/files.read', 'memory/memory.search']);
      expect(model.hostProfile, 'openai-dots');

      final confidential = GrpcMappers.inboundMcpClientToModel(
        inboundmcppb.InboundMcpClient(
          clientId: 'mcpcli_conf',
          name: 'Confidential Host',
          authMode: inboundmcppb
              .InboundMcpAuthMode
              .INBOUND_MCP_AUTH_MODE_OAUTH_CONFIDENTIAL,
        ),
      );
      expect(confidential.authMode, InboundMcpAuthMode.oauthConfidential);
      expect(confidential.isOAuth, isTrue);

      final unknownAuth = GrpcMappers.inboundMcpClientToModel(
        inboundmcppb.InboundMcpClient(clientId: 'mcpcli_unk', name: 'Future')
          ..unknownFields.mergeVarintField(12, Int64(42)),
      );
      expect(unknownAuth.authMode, InboundMcpAuthMode.unknown);
      expect(unknownAuth.isOAuth, isFalse);
    });

    test('maps InboundMcpOAuthRequest and approval result including unknown wire enums', () {
      final proto = inboundmcppb.InboundMcpOAuthRequest(
        requestId: 'req_1',
        clientId: 'mcpcli_dots',
        clientName: 'OpenAI Dots',
        redirectUri: 'https://dots.openai.example/oauth/cb',
        requestedScopes: [
          inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_MEMORY_READ,
          inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_TASKS_SUBMIT,
        ],
        approvedScopes: [
          inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_MEMORY_READ,
        ],
        resource: 'https://turing.example/mcp',
        status: inboundmcppb
            .InboundMcpOAuthRequestStatus
            .INBOUND_MCP_OAUTH_REQUEST_STATUS_PENDING,
        expiresAt: Timestamp(seconds: Int64(1795000600)),
        createdAt: Timestamp(seconds: Int64(1795000000)),
      );
      final model = GrpcMappers.inboundMcpOAuthRequestToModel(proto);
      expect(model.requestId, 'req_1');
      expect(model.clientId, 'mcpcli_dots');
      expect(model.displayClientName, 'OpenAI Dots');
      expect(model.redirectUri, 'https://dots.openai.example/oauth/cb');
      expect(model.requestedScopes, [
        InboundMcpScope.memoryRead,
        InboundMcpScope.tasksSubmit,
      ]);
      expect(model.approvedScopes, [InboundMcpScope.memoryRead]);
      expect(model.resource, 'https://turing.example/mcp');
      expect(model.isPending, isTrue);
      expect(model.expiresAt, isNotNull);
      expect(model.decidedAt, isNull);

      final approvalResult = GrpcMappers.inboundMcpOAuthApprovalResultToModel(
        inboundmcppb.ApproveInboundMcpOAuthRequestResponse(
          request: inboundmcppb.InboundMcpOAuthRequest(
            requestId: 'req_1',
            clientId: 'mcpcli_dots',
            clientName: '',
            redirectUri: 'https://dots.openai.example/oauth/cb',
            status: inboundmcppb
                .InboundMcpOAuthRequestStatus
                .INBOUND_MCP_OAUTH_REQUEST_STATUS_APPROVED,
            decidedAt: Timestamp(seconds: Int64(1795000100)),
          ),
          authorizationCode: 'mcpcode_once_123',
          callbackUrl:
              'https://dots.openai.example/oauth/cb?code=mcpcode_once_123&state=s1',
        ),
      );
      expect(approvalResult.request.isApproved, isTrue);
      expect(approvalResult.request.displayClientName, 'mcpcli_dots');
      expect(approvalResult.authorizationCode, 'mcpcode_once_123');
      expect(
        approvalResult.callbackUrl,
        'https://dots.openai.example/oauth/cb?code=mcpcode_once_123&state=s1',
      );

      final futureReq = GrpcMappers.inboundMcpOAuthRequestToModel(
        inboundmcppb.InboundMcpOAuthRequest(
          requestId: 'req_future',
          clientId: 'c1',
          expiresAt: Timestamp(seconds: Int64(9999999999999)),
        )
          ..unknownFields.mergeVarintField(5, Int64(99))
          ..unknownFields.mergeVarintField(6, Int64(98))
          ..unknownFields.mergeVarintField(8, Int64(77)),
      );
      expect(futureReq.status, InboundMcpOAuthRequestStatus.unknown);
      expect(futureReq.requestedScopes, [InboundMcpScope.unknown]);
      expect(futureReq.approvedScopes, [InboundMcpScope.unknown]);
      expect(futureReq.expiresAt, isNull);

      final deniedReq = GrpcMappers.inboundMcpOAuthRequestToModel(
        inboundmcppb.InboundMcpOAuthRequest(
          requestId: 'req_denied',
          clientId: 'c1',
          status: inboundmcppb
              .InboundMcpOAuthRequestStatus
              .INBOUND_MCP_OAUTH_REQUEST_STATUS_DENIED,
        ),
      );
      expect(deniedReq.isDenied, isTrue);

      final expiredReq = GrpcMappers.inboundMcpOAuthRequestToModel(
        inboundmcppb.InboundMcpOAuthRequest(
          requestId: 'req_expired',
          clientId: 'c1',
          status: inboundmcppb
              .InboundMcpOAuthRequestStatus
              .INBOUND_MCP_OAUTH_REQUEST_STATUS_EXPIRED,
        ),
      );
      expect(expiredReq.isExpired, isTrue);
    });
  });

  group('Inbound A2A mappers', () {
    test('maps every InboundA2aScope round-trip and handles unknown', () {
      for (final scope in InboundA2aScope.selectable) {
        final proto = GrpcMappers.inboundA2aScopeToProto(scope);
        expect(
          proto,
          isNot(inbounda2apb.InboundA2aScope.INBOUND_A2A_SCOPE_UNSPECIFIED),
        );
        expect(GrpcMappers.inboundA2aScopeToModel(proto), scope);
      }
      expect(
        GrpcMappers.inboundA2aScopeToProto(InboundA2aScope.unknown),
        inbounda2apb.InboundA2aScope.INBOUND_A2A_SCOPE_UNSPECIFIED,
      );
      expect(
        GrpcMappers.inboundA2aScopeToModel(
          inbounda2apb.InboundA2aScope.INBOUND_A2A_SCOPE_UNSPECIFIED,
        ),
        InboundA2aScope.unknown,
      );
    });

    test('maps InboundA2aPeer, secrets, and unknown wire enums', () {
      final proto = inbounda2apb.InboundA2aPeer(
        peerId: 'a2apeer_1',
        name: 'Planner Agent',
        tokenHint: '••••••••7777',
        scopes: [
          inbounda2apb.InboundA2aScope.INBOUND_A2A_SCOPE_CARD_READ,
          inbounda2apb.InboundA2aScope.INBOUND_A2A_SCOPE_TASKS_SUBMIT,
        ],
        allowedSessionIds: ['sess_1'],
        allowedTools: ['files/files.read'],
        allowedSkills: ['dev/review'],
        maxRequestsPerMinute: 45,
        maxResponseBytes: 8192,
        status:
            inbounda2apb.InboundA2aPeerStatus.INBOUND_A2A_PEER_STATUS_ACTIVE,
        createdAt: Timestamp(seconds: Int64(1795000000)),
        lastUsedAt: Timestamp(seconds: Int64(1795000200)),
      );
      final model = GrpcMappers.inboundA2aPeerToModel(proto);
      expect(model.peerId, 'a2apeer_1');
      expect(model.name, 'Planner Agent');
      expect(model.tokenHint, '••••••••7777');
      expect(model.scopes, [
        InboundA2aScope.cardRead,
        InboundA2aScope.tasksSubmit,
      ]);
      expect(model.allowedSessionIds, ['sess_1']);
      expect(model.allowedTools, ['files/files.read']);
      expect(model.allowedSkills, ['dev/review']);
      expect(model.maxRequestsPerMinute, 45);
      expect(model.maxResponseBytes, 8192);
      expect(model.isActive, isTrue);
      expect(model.lastUsedAt, isNotNull);

      final created = GrpcMappers.inboundA2aPeerSecretFromCreate(
        inbounda2apb.CreateInboundA2aPeerResponse(
          peer: proto,
          bearerToken: 'ta2a_created_once',
        ),
      );
      expect(created.bearerToken, 'ta2a_created_once');
      expect(created.peer.peerId, 'a2apeer_1');

      final rotated = GrpcMappers.inboundA2aPeerSecretFromRotate(
        inbounda2apb.RotateInboundA2aPeerTokenResponse(
          peer: proto,
          bearerToken: 'ta2a_rotated_once',
        ),
      );
      expect(rotated.bearerToken, 'ta2a_rotated_once');

      final futurePeer = GrpcMappers.inboundA2aPeerToModel(
        inbounda2apb.InboundA2aPeer(
          peerId: 'a2apeer_future',
          name: 'Future Peer',
          createdAt: Timestamp(seconds: Int64(100), nanos: -1),
        )
          ..unknownFields.mergeVarintField(4, Int64(99))
          ..unknownFields.mergeVarintField(10, Int64(88)),
      );
      expect(futurePeer.scopes, [InboundA2aScope.unknown]);
      expect(futurePeer.status, InboundA2aPeerStatus.unknown);
      expect(futurePeer.createdAt, isNull);
    });
  });

  group('Channel Gateway mappers', () {
    test('maps ChannelPlatform round-trip and handles unknown', () {
      expect(
        GrpcMappers.channelPlatformToProto(ChannelPlatform.slack),
        channelpb.ChannelPlatform.CHANNEL_PLATFORM_SLACK,
      );
      expect(
        GrpcMappers.channelPlatformToModel(
          channelpb.ChannelPlatform.CHANNEL_PLATFORM_SLACK,
        ),
        ChannelPlatform.slack,
      );
      expect(
        GrpcMappers.channelPlatformToProto(ChannelPlatform.telegram),
        channelpb.ChannelPlatform.CHANNEL_PLATFORM_TELEGRAM,
      );
      expect(
        GrpcMappers.channelPlatformToModel(
          channelpb.ChannelPlatform.CHANNEL_PLATFORM_TELEGRAM,
        ),
        ChannelPlatform.telegram,
      );
      expect(
        GrpcMappers.channelPlatformToProto(ChannelPlatform.whatsapp),
        channelpb.ChannelPlatform.CHANNEL_PLATFORM_WHATSAPP,
      );
      expect(
        GrpcMappers.channelPlatformToModel(
          channelpb.ChannelPlatform.CHANNEL_PLATFORM_WHATSAPP,
        ),
        ChannelPlatform.whatsapp,
      );
      expect(
        GrpcMappers.channelPlatformToProto(ChannelPlatform.teams),
        channelpb.ChannelPlatform.CHANNEL_PLATFORM_TEAMS,
      );
      expect(
        GrpcMappers.channelPlatformToModel(
          channelpb.ChannelPlatform.CHANNEL_PLATFORM_TEAMS,
        ),
        ChannelPlatform.teams,
      );
      expect(
        GrpcMappers.channelPlatformToProto(ChannelPlatform.unknown),
        channelpb.ChannelPlatform.CHANNEL_PLATFORM_UNSPECIFIED,
      );
      expect(
        GrpcMappers.channelPlatformToModel(
          channelpb.ChannelPlatform.CHANNEL_PLATFORM_UNSPECIFIED,
        ),
        ChannelPlatform.unknown,
      );
    });

    test('maps ChannelBindingsCatalog, ChannelBinding, and unknown wire enums', () {
      final catalog = GrpcMappers.channelBindingsCatalogToModel(
        channelpb.ListChannelBindingsResponse(
          credentialStorageConfigured: false,
          storageUnconfiguredReason: 'set TURING_INTEGRATION_KEY',
          bindings: [
            channelpb.ChannelBinding(
              bindingId: 'chb_1',
              platform: channelpb.ChannelPlatform.CHANNEL_PLATFORM_SLACK,
              displayName: 'Owner Slack DM',
              workspaceId: 'T01234567',
              ownerUserId: 'U01234567',
              dmChannelId: 'D01234567',
              sessionId: 'sess_dm',
              appTokenHint: '••••••••app1',
              botTokenHint: '••••••••bot1',
              signingSecretHint: '••••••••sig1',
              status:
                  channelpb.ChannelBindingStatus.CHANNEL_BINDING_STATUS_ACTIVE,
              allowPointerFallback: true,
              credentialsUnreadable: true,
              consentGrantedAt: Timestamp(seconds: Int64(1795000000)),
              createdAt: Timestamp(seconds: Int64(1795000000)),
            ),
            channelpb.ChannelBinding(
              bindingId: 'chb_tg',
              platform: channelpb.ChannelPlatform.CHANNEL_PLATFORM_TELEGRAM,
              displayName: 'Owner Telegram DM',
              workspaceId: 'telegram',
              ownerUserId: '123456789',
              dmChannelId: '123456789',
              sessionId: 'sess_tg',
              botTokenHint: '••••••••tg01',
              status:
                  channelpb.ChannelBindingStatus.CHANNEL_BINDING_STATUS_ACTIVE,
              allowPointerFallback: true,
              consentGrantedAt: Timestamp(seconds: Int64(1795000000)),
              createdAt: Timestamp(seconds: Int64(1795000000)),
            ),
            channelpb.ChannelBinding(
              bindingId: 'chb_future',
              createdAt: Timestamp(seconds: Int64(9999999999999)),
            )
              ..unknownFields.mergeVarintField(2, Int64(99))
              ..unknownFields.mergeVarintField(11, Int64(88)),
          ],
        ),
      );
      expect(catalog.credentialStorageConfigured, isFalse);
      expect(catalog.storageUnconfiguredReason, 'set TURING_INTEGRATION_KEY');
      expect(catalog.bindings, hasLength(3));

      final first = catalog.bindings.first;
      expect(first.bindingId, 'chb_1');
      expect(first.platform, ChannelPlatform.slack);
      expect(first.label, 'Owner Slack DM');
      expect(first.workspaceId, 'T01234567');
      expect(first.ownerUserId, 'U01234567');
      expect(first.dmChannelId, 'D01234567');
      expect(first.sessionId, 'sess_dm');
      expect(first.appTokenHint, '••••••••app1');
      expect(first.botTokenHint, '••••••••bot1');
      expect(first.signingSecretHint, '••••••••sig1');
      expect(first.isActive, isTrue);
      expect(first.allowPointerFallback, isTrue);
      expect(first.credentialsUnreadable, isTrue);
      expect(first.consentGrantedAt, isNotNull);

      final tg = catalog.bindings[1];
      expect(tg.bindingId, 'chb_tg');
      expect(tg.platform, ChannelPlatform.telegram);
      expect(tg.label, 'Owner Telegram DM');
      expect(tg.workspaceId, 'telegram');
      expect(tg.ownerUserId, '123456789');
      expect(tg.dmChannelId, '123456789');
      expect(tg.appTokenHint, isEmpty);
      expect(tg.botTokenHint, '••••••••tg01');
      expect(tg.signingSecretHint, isEmpty);
      expect(tg.isActive, isTrue);

      final future = catalog.bindings.last;
      expect(future.label, 'chb_future');
      expect(future.platform, ChannelPlatform.unknown);
      expect(future.status, ChannelBindingStatus.unknown);
      expect(future.createdAt, isNull);
    });

    test('maps every ChannelDelivery status, reason, Int64 fields, and unknown wire enums', () {
      const statusCases = <(channelpb.ChannelDeliveryStatus, ChannelDeliveryStatus, bool)>[
        (
          channelpb.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_QUEUED,
          ChannelDeliveryStatus.queued,
          false,
        ),
        (
          channelpb.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_IN_FLIGHT,
          ChannelDeliveryStatus.inFlight,
          false,
        ),
        (
          channelpb.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_SENT,
          ChannelDeliveryStatus.sent,
          false,
        ),
        (
          channelpb.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_DEFERRED,
          ChannelDeliveryStatus.deferred,
          false,
        ),
        (
          channelpb.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_DROPPED,
          ChannelDeliveryStatus.dropped,
          true,
        ),
        (
          channelpb.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_GONE,
          ChannelDeliveryStatus.gone,
          true,
        ),
        (
          channelpb.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_UNCERTAIN,
          ChannelDeliveryStatus.uncertain,
          false,
        ),
        (
          channelpb.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_EXPIRED,
          ChannelDeliveryStatus.expired,
          true,
        ),
        (
          channelpb.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_UNSPECIFIED,
          ChannelDeliveryStatus.unknown,
          false,
        ),
      ];
      for (final (protoStatus, expectedStatus, expectedContentFree)
          in statusCases) {
        final mapped = GrpcMappers.channelDeliveryToModel(
          channelpb.ChannelDelivery(
            deliveryId: 'chd_${expectedStatus.name}',
            status: protoStatus,
          ),
        );
        expect(mapped.status, expectedStatus);
        expect(mapped.isContentFreeStatus, expectedContentFree);
      }

      const reasonCases = <(channelpb.ChannelDeliveryReason, ChannelDeliveryReason)>[
        (
          channelpb.ChannelDeliveryReason.CHANNEL_DELIVERY_REASON_TURN_REPLY,
          ChannelDeliveryReason.turnReply,
        ),
        (
          channelpb.ChannelDeliveryReason.CHANNEL_DELIVERY_REASON_USABLE_RESULT,
          ChannelDeliveryReason.usableResult,
        ),
        (
          channelpb
              .ChannelDeliveryReason
              .CHANNEL_DELIVERY_REASON_ACTIONABLE_OBLIGATION,
          ChannelDeliveryReason.actionableObligation,
        ),
        (
          channelpb.ChannelDeliveryReason.CHANNEL_DELIVERY_REASON_DUE_REMINDER,
          ChannelDeliveryReason.dueReminder,
        ),
        (
          channelpb
              .ChannelDeliveryReason
              .CHANNEL_DELIVERY_REASON_REQUESTED_STATUS,
          ChannelDeliveryReason.requestedStatus,
        ),
        (
          channelpb.ChannelDeliveryReason.CHANNEL_DELIVERY_REASON_UNSPECIFIED,
          ChannelDeliveryReason.unknown,
        ),
      ];
      for (final (protoReason, expectedReason) in reasonCases) {
        final mapped = GrpcMappers.channelDeliveryToModel(
          channelpb.ChannelDelivery(
            deliveryId: 'chd_${expectedReason.name}',
            reason: protoReason,
          ),
        );
        expect(mapped.reason, expectedReason);
      }

      final delivery = GrpcMappers.channelDeliveryToModel(
        channelpb.ChannelDelivery(
          deliveryId: 'chd_1',
          bindingId: 'chb_1',
          sessionId: 'sess_dm',
          runId: 'run_1',
          deliveryKey: 'turn:run_1',
          subjectId: 'run_1',
          reason:
              channelpb.ChannelDeliveryReason.CHANNEL_DELIVERY_REASON_TURN_REPLY,
          stateVersion: Int64(2),
          generation: Int64(3),
          sequence: Int64(7),
          status: channelpb
              .ChannelDeliveryStatus
              .CHANNEL_DELIVERY_STATUS_UNCERTAIN,
          payloadText: 'Summary ready in Turing.',
          isPointerOnly: true,
          attemptCount: 2,
          maxAttempts: 3,
          platformMessageId: '1795000000.000100',
          terminalReasonCode: 'lease_expired',
          lastAttemptAt: Timestamp(seconds: Int64(1795000200)),
          createdAt: Timestamp(seconds: Int64(1795000100)),
          expiresAt: Timestamp(seconds: Int64(1795604900)),
        ),
      );
      expect(delivery.deliveryId, 'chd_1');
      expect(delivery.reason, ChannelDeliveryReason.turnReply);
      expect(delivery.stateVersion, 2);
      expect(delivery.generation, 3);
      expect(delivery.sequence, 7);
      expect(delivery.status, ChannelDeliveryStatus.uncertain);
      expect(delivery.isPointerOnly, isTrue);
      expect(delivery.attemptCount, 2);
      expect(delivery.maxAttempts, 3);
      expect(delivery.platformMessageId, '1795000000.000100');
      expect(delivery.terminalReasonCode, 'lease_expired');
      expect(delivery.lastAttemptAt, isNotNull);

      final future = GrpcMappers.channelDeliveryToModel(
        channelpb.ChannelDelivery(deliveryId: 'chd_future')
          ..unknownFields.mergeVarintField(7, Int64(99))
          ..unknownFields.mergeVarintField(11, Int64(88)),
      );
      expect(future.reason, ChannelDeliveryReason.unknown);
      expect(future.status, ChannelDeliveryStatus.unknown);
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
