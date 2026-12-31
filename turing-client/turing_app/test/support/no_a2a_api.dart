import 'package:turing_flutter_app/models/a2a_peer.dart';

/// Fills in the A2A peer read for fakes belonging to tests that are not about
/// A2A peers: the read answers "no peers". Every mutation keeps [TuringApi]'s
/// own body, which throws `a2a_unsupported`.
mixin NoA2aApi {
  Future<A2aPeersCatalog> listA2aPeers() async =>
      const A2aPeersCatalog(peers: [], credentialStorageConfigured: true);
}
