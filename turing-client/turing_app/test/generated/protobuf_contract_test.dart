import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:turing_flutter_app/generated/turing/v1/common.pb.dart';
import 'package:turing_flutter_app/generated/turing/v1/mcp.pb.dart';
import 'package:turing_flutter_app/generated/turing/v1/sessions.pb.dart';
import 'package:turing_flutter_app/generated/turing/v1/tools.pb.dart';

void main() {
  test('ToolCallBeacon preserves model tool call ID', () {
    final beacon = ToolCallBeacon(modelToolCallId: 'model-call-1');

    final decoded = ToolCallBeacon.fromBuffer(beacon.writeToBuffer());

    expect(decoded.modelToolCallId, 'model-call-1');
    expect(decoded.hasModelToolCallId(), isTrue);
  });

  test('ListMessagesRequest preserves causal history anchor', () {
    final request = ListMessagesRequest(beforeMessageId: 'msg-current');

    final decoded = ListMessagesRequest.fromBuffer(request.writeToBuffer());

    expect(decoded.beforeMessageId, 'msg-current');
    expect(decoded.hasBeforeMessageId(), isTrue);
  });

  test('ListMessagesResponse preserves latest_event_sequence and transcript_items', () {
    final response = ListMessagesResponse(
      latestEventSequence: Int64(42),
      messages: [
        Message(
          messageId: 'msg-a1',
          sessionId: 'sess-1',
          runId: 'run-1',
          role: MessageRole.MESSAGE_ROLE_ASSISTANT,
          content: '',
          sequence: Int64(2),
          eventSequence: Int64(5),
          transcriptItems: [
            TranscriptItem(
              kind: TranscriptItemKind.TRANSCRIPT_ITEM_KIND_TEXT,
              eventSequence: Int64(6),
              lastEventSequence: Int64(7),
              text: 'Checking...',
            ),
            TranscriptItem(
              kind: TranscriptItemKind.TRANSCRIPT_ITEM_KIND_TOOL_CALL,
              eventSequence: Int64(8),
              lastEventSequence: Int64(9),
              toolCallId: 'call-1',
              toolName: 'system.time',
              serverName: 'system',
              toolStatus: TranscriptToolStatus.TRANSCRIPT_TOOL_STATUS_COMPLETED,
            ),
            TranscriptItem(
              kind: TranscriptItemKind.TRANSCRIPT_ITEM_KIND_APPROVAL,
              eventSequence: Int64(10),
              lastEventSequence: Int64(11),
              approvalId: 'appr-1',
              approvalToolCallId: 'call-2',
              approvalToolName: 'files.update',
              approvalStatus:
                  TranscriptApprovalStatus.TRANSCRIPT_APPROVAL_STATUS_CONSUMED,
            ),
          ],
        ),
      ],
    );

    final decoded = ListMessagesResponse.fromBuffer(response.writeToBuffer());

    expect(decoded.latestEventSequence, Int64(42));
    expect(decoded.messages, hasLength(1));
    final msg = decoded.messages.single;
    expect(msg.eventSequence, Int64(5));
    expect(msg.transcriptItems, hasLength(3));
    expect(msg.transcriptItems[0].text, 'Checking...');
    expect(msg.transcriptItems[1].toolName, 'system.time');
    expect(msg.transcriptItems[2].approvalId, 'appr-1');
  });

  test('RegisterMcpServerRequest preserves registration fields', () {
    final request = RegisterMcpServerRequest(
      name: 'vendor',
      url: 'https://vendor.example.com/mcp',
      tier: McpServerTier.MCP_SERVER_TIER_REMOTE_URL,
      bearerToken: 'secret-token',
    );

    final decoded = RegisterMcpServerRequest.fromBuffer(request.writeToBuffer());

    expect(decoded.name, 'vendor');
    expect(decoded.url, 'https://vendor.example.com/mcp');
    expect(decoded.tier, McpServerTier.MCP_SERVER_TIER_REMOTE_URL);
    expect(decoded.bearerToken, 'secret-token');
  });

  test('RegisterMcpServer response is an McpServerDescriptor without a token', () {
    final descriptor = McpServerDescriptor(serverId: 'server-1', name: 'vendor');

    final decoded = McpServerDescriptor.fromBuffer(descriptor.writeToBuffer());

    expect(decoded.serverId, 'server-1');
    expect(decoded.name, 'vendor');
  });

  test('ReimportMcpJsonResponse preserves imported, skipped, and refused lists', () {
    final response = ReimportMcpJsonResponse(
      imported: ['vendor-a'],
      skipped: ['vendor-b'],
      unsupported: [UnsupportedMcpServer(name: 'vendor-c', reason: 'unsupported transport')],
    );

    final decoded = ReimportMcpJsonResponse.fromBuffer(response.writeToBuffer());

    expect(decoded.imported, ['vendor-a']);
    expect(decoded.skipped, ['vendor-b']);
    expect(decoded.unsupported, hasLength(1));
    expect(decoded.unsupported.single.name, 'vendor-c');
    expect(decoded.unsupported.single.reason, 'unsupported transport');
  });

  test('ReimportMcpJsonRequest is empty', () {
    final request = ReimportMcpJsonRequest();

    final decoded = ReimportMcpJsonRequest.fromBuffer(request.writeToBuffer());

    expect(decoded, isNotNull);
  });

  test('RotateMcpServerTokenRequest preserves server id and bearer token', () {
    final request = RotateMcpServerTokenRequest(
      serverId: 'server-1',
      bearerToken: 'new-secret-token',
    );

    final decoded = RotateMcpServerTokenRequest.fromBuffer(request.writeToBuffer());

    expect(decoded.serverId, 'server-1');
    expect(decoded.bearerToken, 'new-secret-token');
  });

  test('RegisterMcpServerRequest preserves custom headers and OAuth config', () {
    final request = RegisterMcpServerRequest(
      name: 'vendor',
      url: 'https://vendor.example.com/mcp',
      tier: McpServerTier.MCP_SERVER_TIER_REMOTE_URL,
      customHeaders: const {'X-API-Key': 'key-secret'}.entries,
      oauth: McpOAuthConfigInput(
        grantType: McpOAuthGrantType.MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS,
        tokenUrl: 'https://auth.example.com/oauth/token',
        clientId: 'client-123',
        clientSecret: 'client-secret',
        scopes: const ['tools:read', 'tools:call'],
        resource: 'https://vendor.example.com/mcp',
      ),
    );

    final decoded = RegisterMcpServerRequest.fromBuffer(request.writeToBuffer());

    expect(decoded.customHeaders, {'X-API-Key': 'key-secret'});
    expect(decoded.hasOauth(), isTrue);
    expect(
      decoded.oauth.grantType,
      McpOAuthGrantType.MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS,
    );
    expect(decoded.oauth.tokenUrl, 'https://auth.example.com/oauth/token');
    expect(decoded.oauth.clientId, 'client-123');
    expect(decoded.oauth.clientSecret, 'client-secret');
    expect(decoded.oauth.scopes, ['tools:read', 'tools:call']);
    expect(decoded.oauth.resource, 'https://vendor.example.com/mcp');
  });

  test(
    'McpServerDescriptor preserves customHeaderNames, oauth summary, and '
    'bearerTokenConfigured',
    () {
      final descriptor = McpServerDescriptor(
        serverId: 'server-1',
        name: 'vendor',
        customHeaderNames: const ['X-API-Key', 'X-Org-ID'],
        oauth: McpOAuthConfigSummary(
          configured: true,
          grantType: McpOAuthGrantType.MCP_OAUTH_GRANT_TYPE_REFRESH_TOKEN,
          tokenUrl: 'https://auth.example.com/oauth/token',
          clientId: 'client-456',
          scopes: const ['offline_access'],
          resource: 'https://vendor.example.com/mcp',
        ),
        bearerTokenConfigured: true,
      );

      final decoded = McpServerDescriptor.fromBuffer(descriptor.writeToBuffer());

      expect(decoded.customHeaderNames, ['X-API-Key', 'X-Org-ID']);
      expect(decoded.hasOauth(), isTrue);
      expect(decoded.oauth.configured, isTrue);
      expect(
        decoded.oauth.grantType,
        McpOAuthGrantType.MCP_OAUTH_GRANT_TYPE_REFRESH_TOKEN,
      );
      expect(decoded.oauth.tokenUrl, 'https://auth.example.com/oauth/token');
      expect(decoded.oauth.clientId, 'client-456');
      expect(decoded.oauth.scopes, ['offline_access']);
      expect(decoded.oauth.resource, 'https://vendor.example.com/mcp');
      expect(decoded.bearerTokenConfigured, isTrue);
    },
  );

  test(
    'SetMcpServerCustomHeadersRequest and SetMcpServerOAuthConfigRequest '
    'preserve fields',
    () {
      final headersRequest = SetMcpServerCustomHeadersRequest(
        serverId: 'server-1',
        customHeaders: const {'X-API-Key': 'val-1'}.entries,
      );
      final decodedHeaders = SetMcpServerCustomHeadersRequest.fromBuffer(
        headersRequest.writeToBuffer(),
      );
      expect(decodedHeaders.serverId, 'server-1');
      expect(decodedHeaders.customHeaders, {'X-API-Key': 'val-1'});

      final oauthRequest = SetMcpServerOAuthConfigRequest(
        serverId: 'server-1',
        oauth: McpOAuthConfigInput(
          grantType: McpOAuthGrantType.MCP_OAUTH_GRANT_TYPE_REFRESH_TOKEN,
          tokenUrl: 'https://auth.example.com/oauth/token',
          clientId: 'client-1',
          refreshToken: 'refresh-secret',
        ),
        clear_3: false,
      );
      final decodedOAuth = SetMcpServerOAuthConfigRequest.fromBuffer(
        oauthRequest.writeToBuffer(),
      );
      expect(decodedOAuth.serverId, 'server-1');
      expect(decodedOAuth.hasOauth(), isTrue);
      expect(decodedOAuth.oauth.refreshToken, 'refresh-secret');
      expect(decodedOAuth.clear_3, isFalse);

      final clearRequest = SetMcpServerOAuthConfigRequest(
        serverId: 'server-1',
        clear_3: true,
      );
      final decodedClear = SetMcpServerOAuthConfigRequest.fromBuffer(
        clearRequest.writeToBuffer(),
      );
      expect(decodedClear.serverId, 'server-1');
      expect(decodedClear.hasOauth(), isFalse);
      expect(decodedClear.clear_3, isTrue);
    },
  );
}
