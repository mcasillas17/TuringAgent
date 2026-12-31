import 'package:turing_flutter_app/models/channel.dart';

/// Fills in the channel binding and delivery read calls for fakes belonging to
/// tests that are not about channels: the reads answer empty lists. Every
/// mutation keeps [TuringApi]'s own body, which throws `channels_unsupported`.
mixin NoChannelsApi {
  Future<ChannelBindingsCatalog> listChannelBindings() async =>
      ChannelBindingsCatalog(
        bindings: const [],
        credentialStorageConfigured: true,
      );

  Future<List<ChannelDelivery>> listChannelDeliveries({
    String bindingId = '',
    int limit = 50,
  }) async => const [];
}
