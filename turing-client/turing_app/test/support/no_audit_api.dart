import 'package:turing_flutter_app/models/audit.dart';

/// Fills in the audit read surface for fakes belonging to tests that are not
/// about the audit log: the read answers with an empty page, matching
/// [NoTelemetryApi] and [NoTeamApi].
mixin NoAuditApi {
  Future<AuditEntryPage> listAuditEntries({
    String? correlationId,
    String? action,
    DateTime? createdAtStart,
    DateTime? createdAtEnd,
    AuditOrder order = AuditOrder.descending,
    String? cursor,
    int limit = 50,
  }) async => AuditEntryPage(entries: const []);
}
