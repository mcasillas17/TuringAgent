import 'package:turing_flutter_app/models/inbound_a2a.dart';

/// Fills in the inbound A2A read call for fakes belonging to tests that are
/// not about inbound A2A peers: the read answers an empty list. Every mutation
/// keeps [TuringApi]'s own body, which throws `inbound_a2a_unsupported`.
mixin NoInboundA2aApi {
  Future<List<InboundA2aPeer>> listInboundA2aPeers() async => const [];
}
