import 'package:turing_flutter_app/models/webhook.dart';

/// Fills in the outbound webhooks read call for fakes belonging to tests that
/// are not about webhooks: the read answers "no webhooks". Every mutation
/// keeps [TuringApi]'s own body, which throws `webhooks_unsupported`.
mixin NoWebhookApi {
  Future<OutboundWebhooksCatalog> listWebhooks() async =>
      OutboundWebhooksCatalog(
        webhooks: const [],
        credentialStorageConfigured: true,
      );
}
