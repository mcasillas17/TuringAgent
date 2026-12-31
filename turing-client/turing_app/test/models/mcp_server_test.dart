import 'package:flutter_test/flutter_test.dart';
import 'package:turing_flutter_app/models/mcp_server.dart';

void main() {
  test(
    'McpImportReport copies imported/skipped/refused into unmodifiable lists',
    () {
      final sourceImported = ['server-a'];
      final sourceSkipped = ['server-b'];
      final sourceRefused = [
        const UnsupportedMcpServer(
          name: 'server-c',
          reason: 'unsupported transport: stdio',
        ),
      ];

      final report = McpImportReport(
        imported: sourceImported,
        skipped: sourceSkipped,
        refused: sourceRefused,
      );

      // Mutating the caller's lists after construction must not leak into the
      // report: the report owns its own defensive copy.
      sourceImported.add('server-a2');
      sourceSkipped.add('server-b2');
      sourceRefused.add(
        const UnsupportedMcpServer(name: 'server-d', reason: 'later'),
      );

      expect(report.imported, ['server-a']);
      expect(report.skipped, ['server-b']);
      expect(report.refused, hasLength(1));
      expect(report.refused.single.name, 'server-c');
      expect(report.refused.single.reason, 'unsupported transport: stdio');

      expect(() => report.imported.add('server-x'), throwsUnsupportedError);
      expect(() => report.skipped.add('server-x'), throwsUnsupportedError);
      expect(
        () => report.refused.add(
          const UnsupportedMcpServer(name: 'x', reason: 'y'),
        ),
        throwsUnsupportedError,
      );
    },
  );

  test(
    'McpServer defaults customHeaderNames, oauth, and bearerTokenConfigured '
    'safely and copies customHeaderNames defensively',
    () {
      final defaultServer = McpServer(
        serverId: 'mcp_1',
        name: 'vendor',
        transport: 'http',
        url: 'https://vendor.example/mcp',
        tier: McpServerTier.remoteUrl,
        enabled: false,
        liveness: McpServerLiveness.unknown,
        statusMessage: '',
        sandboxConfined: false,
        tools: const [],
      );
      expect(defaultServer.customHeaderNames, isEmpty);
      expect(defaultServer.oauth, isNull);
      expect(defaultServer.bearerTokenConfigured, isFalse);
      expect(
        () => defaultServer.customHeaderNames.add('X-Other'),
        throwsUnsupportedError,
      );

      final sourceHeaders = ['X-API-Key'];
      final sourceScopes = ['mcp:read'];
      final oauthSummary = McpOAuthConfigSummary(
        configured: true,
        grantType: McpOAuthGrantType.clientCredentials,
        tokenUrl: 'https://auth.example/oauth/token',
        clientId: 'client-1',
        scopes: sourceScopes,
        resource: 'https://vendor.example/mcp',
      );
      final server = McpServer(
        serverId: 'mcp_2',
        name: 'vendor',
        transport: 'http',
        url: 'https://vendor.example/mcp',
        tier: McpServerTier.remoteUrl,
        enabled: true,
        liveness: McpServerLiveness.up,
        statusMessage: '',
        sandboxConfined: false,
        tools: const [],
        customHeaderNames: sourceHeaders,
        oauth: oauthSummary,
        bearerTokenConfigured: true,
      );

      sourceHeaders.add('X-Mutated');
      sourceScopes.add('mcp:write');

      expect(server.customHeaderNames, ['X-API-Key']);
      expect(server.oauth?.scopes, ['mcp:read']);
      expect(server.bearerTokenConfigured, isTrue);
      expect(
        () => server.customHeaderNames.add('X-Fail'),
        throwsUnsupportedError,
      );
      expect(() => server.oauth!.scopes.add('mcp:admin'), throwsUnsupportedError);
    },
  );

  test('McpOAuthConfigInput copies scopes into an unmodifiable list', () {
    final sourceScopes = ['read', 'write'];
    final input = McpOAuthConfigInput(
      grantType: McpOAuthGrantType.refreshToken,
      tokenUrl: 'https://auth.example/oauth/token',
      clientId: 'client-2',
      refreshToken: 'rt-secret',
      scopes: sourceScopes,
    );

    sourceScopes.add('admin');

    expect(input.scopes, ['read', 'write']);
    expect(() => input.scopes.add('extra'), throwsUnsupportedError);
  });
}
