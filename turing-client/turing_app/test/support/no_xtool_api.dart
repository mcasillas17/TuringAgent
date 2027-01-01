import 'package:turing_flutter_app/models/xtool.dart';

/// Fills in custom executable tool read calls for fakes belonging to tests that
/// are not about XTools: reads answer with an empty disabled catalog / empty
/// revisions list, while mutations keep [TuringApi]'s `xtools_unsupported` body.
mixin NoXToolApi {
  Future<ToolCandidatesCatalog> listToolCandidates() async =>
      const ToolCandidatesCatalog(
        candidates: [],
        runtimeEnabled: false,
        maxTimeoutMs: 10000,
        maxOutputBytes: 16384,
      );

  Future<List<XToolRevision>> listXToolRevisions({
    required String candidateId,
  }) async => const [];
}
