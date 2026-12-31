import 'package:turing_flutter_app/models/inbound_mcp.dart';

/// Fills in the inbound MCP read calls for fakes belonging to tests that are
/// not about inbound MCP clients: the reads answer empty lists. Every mutation
/// keeps [TuringApi]'s own body, which throws `inbound_mcp_unsupported`.
mixin NoInboundMcpApi {
  Future<List<InboundMcpClient>> listInboundMcpClients() async => const [];

  Future<List<InboundMcpEventSubscription>> listInboundMcpEventSubscriptions({
    String clientId = '',
  }) async => const [];

  Future<List<InboundMcpOAuthRequest>> listInboundMcpOAuthRequests({
    String clientId = '',
  }) async => const [];
}
