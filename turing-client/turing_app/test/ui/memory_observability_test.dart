import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as timestamppb;
import 'package:turing_flutter_app/features/workspace/memory_page.dart';
import 'package:turing_flutter_app/generated/turing/v1/common.pb.dart'
    as commonpb;
import 'package:turing_flutter_app/generated/turing/v1/memory.pb.dart'
    as memorypb;
import 'package:turing_flutter_app/l10n/app_localizations_delegates.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations_en.dart';
import 'package:turing_flutter_app/l10n/memory_localizations.dart';
import 'package:turing_flutter_app/models/grpc_mappers.dart';
import 'package:turing_flutter_app/models/memory.dart';
import 'package:turing_flutter_app/networking/api_client.dart';

Widget _wrap(Widget child) => MaterialApp(
  localizationsDelegates: appLocalizationsDelegates,
  supportedLocales: AppLocalizations.supportedLocales,
  home: Scaffold(body: child),
);

class _FakeTraceCall {
  const _FakeTraceCall({
    required this.noteId,
    required this.eventKind,
    required this.cursor,
  });

  final String noteId;
  final MemoryTraceEventKind eventKind;
  final String cursor;
}

class _ObservabilityFakeApi extends TuringApi {
  _ObservabilityFakeApi({required this.memoryState});

  @override
  dynamic noSuchMethod(Invocation invocation) =>
      throw UnimplementedError('${invocation.memberName}');

  final MemoryState memoryState;
  final List<_FakeTraceCall> traceCalls = [];
  bool failNextFilter = false;

  final List<MemoryTrace> pageOne = [
    MemoryTrace(
      traceId: 'memtr-1',
      sessionId: 'sess-1',
      runId: 'run-1',
      eventKind: MemoryTraceEventKind.retrieved,
      sourceKind: MemoryTraceSourceKind.lexical,
      reason: 'memory_search',
      scoreBucket: MemoryTraceScoreBucket.high,
      rank: 1,
      noteId: 'note-1',
      targetTier: 'belief',
      sensitivity: MemorySensitivity.localOnly,
      destinationKind: 'local',
      createdAt: DateTime.utc(2026, 12, 31, 10, 0, 0),
    ),
    MemoryTrace(
      traceId: 'memtr-2',
      sessionId: 'sess-1',
      runId: 'run-2',
      eventKind: MemoryTraceEventKind.suppressed,
      sourceKind: MemoryTraceSourceKind.toolEvidence,
      reason: 'remote_egress_excluded',
      toolEvidenceId: 'toolev-9',
      targetTier: 'tool_evidence',
      destinationKind: 'remote_model',
      createdAt: DateTime.utc(2026, 12, 31, 9, 55, 0),
    ),
  ];

  final List<MemoryTrace> pageTwo = [
    MemoryTrace(
      traceId: 'memtr-3',
      sessionId: 'sess-1',
      eventKind: MemoryTraceEventKind.promoted,
      sourceKind: MemoryTraceSourceKind.vault,
      reason: 'user_promoted',
      noteId: 'note-1',
      candidateId: 'cand-1',
      revisionId: 'rev-1',
      targetTier: 'belief',
      sensitivity: MemorySensitivity.localOnly,
      createdAt: DateTime.utc(2026, 12, 31, 9, 50, 0),
    ),
  ];

  @override
  Future<MemoryState> listMemoryState() async => memoryState;

  @override
  Future<List<MemorySensitivityOverride>> listMemorySensitivityOverrides({
    MemorySensitivityTargetKind targetKind =
        MemorySensitivityTargetKind.unspecified,
    String targetId = '',
    MemorySensitivityDestinationKind destinationKind =
        MemorySensitivityDestinationKind.unspecified,
    String destination = '',
  }) async => const [];

  @override
  Future<MemoryTracesPage> listMemoryTraces({
    String sessionId = '',
    String runId = '',
    String noteId = '',
    MemoryTraceEventKind eventKind = MemoryTraceEventKind.unspecified,
    int limit = 25,
    String cursor = '',
  }) async {
    traceCalls.add(
      _FakeTraceCall(noteId: noteId, eventKind: eventKind, cursor: cursor),
    );
    if (failNextFilter && eventKind != MemoryTraceEventKind.unspecified) {
      failNextFilter = false;
      throw const TuringApiException(
        code: 'unavailable',
        message: 'trace backend temporarily unavailable',
      );
    }
    if (noteId == 'note-1') {
      if (cursor == 'note-cursor-2') {
        return MemoryTracesPage(traces: [pageTwo.first], nextCursor: '');
      }
      return MemoryTracesPage(
        traces: [pageOne.first],
        nextCursor: 'note-cursor-2',
      );
    }
    if (eventKind == MemoryTraceEventKind.suppressed) {
      return MemoryTracesPage(traces: [pageOne[1]]);
    }
    if (cursor == 'cursor-page-2') {
      return MemoryTracesPage(traces: pageTwo, nextCursor: '');
    }
    return MemoryTracesPage(traces: pageOne, nextCursor: 'cursor-page-2');
  }
}

MemoryState _sampleMemoryState() => MemoryState(
  settings: const MemorySettings(
    enabled: true,
    vaultRoot: '/Users/example/turing/memory',
    vaultWritable: true,
    unavailableReason: MemoryUnavailableReason.none,
  ),
  persona: const MemoryDocument(
    content: 'Speak clearly.',
    contentHash: 'sha256:persona',
    status: MemoryNoteStatus.unmanaged,
    unavailableReason: MemoryUnavailableReason.none,
    sensitivity: MemorySensitivity.remoteOk,
  ),
  profile: const MemoryDocument(
    content: 'Based in Seattle.',
    contentHash: 'sha256:profile',
    status: MemoryNoteStatus.unmanaged,
    unavailableReason: MemoryUnavailableReason.none,
    sensitivity: MemorySensitivity.remoteOk,
  ),
  tiers: const [
    MemoryTierState(
      tier: MemoryTier.belief,
      enabled: true,
      noteCount: 1,
      unavailableReason: MemoryUnavailableReason.none,
    ),
  ],
  notes: [
    MemoryNote(
      noteId: 'note-1',
      path: 'beliefs/editor.md',
      title: 'Editor preference',
      content: 'User prefers Neovim.',
      contentHash: 'sha256:note-1',
      status: MemoryNoteStatus.managed,
      tier: MemoryTier.belief,
      unavailableReason: MemoryUnavailableReason.none,
      sensitivity: MemorySensitivity.localOnly,
    ),
  ],
);

void main() {
  test('GrpcMappers maps MemoryTracesPage and enums round-trip cleanly', () {
    final response = memorypb.ListMemoryTracesResponse(
      traces: [
        memorypb.MemoryTrace(
          traceId: 'memtr-wire-1',
          sessionId: 'sess-wire',
          runId: 'run-wire',
          eventKind:
              memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_SUPPRESSED,
          sourceKind: memorypb
              .MemoryTraceSourceKind
              .MEMORY_TRACE_SOURCE_KIND_TOOL_EVIDENCE,
          reason: 'remote_egress_excluded',
          scoreBucket:
              memorypb.MemoryTraceScoreBucket.MEMORY_TRACE_SCORE_BUCKET_MEDIUM,
          rank: 2,
          noteId: 'note-wire',
          candidateId: 'cand-wire',
          revisionId: 'rev-wire',
          messageId: 'msg-wire',
          toolEvidenceId: 'toolev-wire',
          targetTier: 'tool_evidence',
          sensitivity: commonpb.MemorySensitivity.MEMORY_SENSITIVITY_LOCAL_ONLY,
          destinationKind: 'remote_model',
          createdAt: timestamppb.Timestamp.fromDateTime(
            DateTime.utc(2026, 12, 31, 12, 0, 0),
          ),
        ),
      ],
      page: commonpb.PageResponse(nextCursor: 'next-tok'),
    );

    final page = GrpcMappers.memoryTracesPageToModel(response);
    expect(page.nextCursor, 'next-tok');
    expect(page.traces, hasLength(1));
    final tr = page.traces.single;
    expect(tr.traceId, 'memtr-wire-1');
    expect(tr.eventKind, MemoryTraceEventKind.suppressed);
    expect(tr.sourceKind, MemoryTraceSourceKind.toolEvidence);
    expect(tr.scoreBucket, MemoryTraceScoreBucket.medium);
    expect(tr.rank, 2);
    expect(tr.toolEvidenceId, 'toolev-wire');
    expect(tr.sensitivity, MemorySensitivity.localOnly);
    expect(tr.destinationKind, 'remote_model');
    expect(tr.createdAt, DateTime.utc(2026, 12, 31, 12, 0, 0));

    for (final kind in MemoryTraceEventKind.values) {
      expect(GrpcMappers.memoryTraceEventKindToProto(kind), isNotNull);
    }
  });

  test('memory trace localizations cover every enum and closed reason', () {
    final l10n = AppLocalizationsEn();
    for (final kind in MemoryTraceEventKind.values) {
      expect(localizedMemoryTraceEventKindCopy(l10n, kind), isNotEmpty);
    }
    for (final source in MemoryTraceSourceKind.values) {
      expect(localizedMemoryTraceSourceKindCopy(l10n, source), isNotEmpty);
    }
    for (final bucket in const [
      MemoryTraceScoreBucket.high,
      MemoryTraceScoreBucket.medium,
      MemoryTraceScoreBucket.low,
      MemoryTraceScoreBucket.pinned,
    ]) {
      expect(localizedMemoryTraceScoreBucketCopy(l10n, bucket), isNotEmpty);
    }
    for (final reason in const [
      'pinned_persona',
      'pinned_profile',
      'memory_search',
      'memory_read',
      'conversation_recall',
      'tool_evidence_recall',
      'session_summary',
      'session_summary_omitted',
      'memory_disabled',
      'tier_disabled',
      'session_control_off',
      'turn_control_off',
      'sensitivity_local_only',
      'sensitivity_remote_ok',
      'sensitivity_blocked',
      'remote_egress_excluded',
      'context_budget_omitted',
      'withdrawn',
      'superseded',
      'content_unreadable',
      'auto_extract',
      'memory_remember',
      'user_promoted',
      'profile_applied',
      'user_rejected',
      'user_superseded',
      'superseded_by_newer',
      'user_reverted',
      'user_deleted',
      'expired_auto_extract',
    ]) {
      final copy = localizedMemoryTraceReasonCopy(l10n, reason);
      expect(copy, isNotEmpty);
      expect(copy, isNot(equals(l10n.memoryTraceReasonUnknown)));
    }
    for (final tier in const [
      'persona',
      'profile',
      'belief',
      'recall',
      'tool_evidence',
    ]) {
      expect(localizedMemoryTraceTierCopy(l10n, tier), isNot(equals(tier)));
    }
    for (final dest in const [
      'local',
      'remote_model',
      'channel',
      'mcp_export',
      'a2a',
    ]) {
      expect(
        localizedMemoryTraceDestinationCopy(l10n, dest),
        isNot(equals(dest)),
      );
    }
  });

  testWidgets(
    'MemoryPage renders Memory Activity, supports filter, cursor pagination, and Why used dialog',
    (tester) async {
      final api = _ObservabilityFakeApi(memoryState: _sampleMemoryState());
      await tester.pumpWidget(_wrap(MemoryPage(apiClient: api)));
      await tester.pumpAndSettle();

      // Scroll to Memory Activity section and verify initial trace rows.
      final activityCard = find.byKey(const Key('memory-activity-card'));
      await tester.ensureVisible(activityCard);
      await tester.pumpAndSettle();
      expect(activityCard, findsOneWidget);
      expect(find.byKey(const Key('memory-trace-row-memtr-1')), findsOneWidget);
      expect(find.byKey(const Key('memory-trace-row-memtr-2')), findsOneWidget);
      expect(
        find.text('Matched belief during memory.search'),
        findsOneWidget,
      );
      expect(
        find.text(
          'Suppressed because external tool evidence is excluded from remote egress',
        ),
        findsOneWidget,
      );

      // Cursor pagination via Load more.
      final loadMore = find.byKey(const Key('memory-traces-load-more'));
      await tester.ensureVisible(loadMore);
      await tester.pumpAndSettle();
      await tester.tap(loadMore);
      await tester.pumpAndSettle();
      expect(find.byKey(const Key('memory-trace-row-memtr-3')), findsOneWidget);
      expect(find.byKey(const Key('memory-traces-load-more')), findsNothing);
      expect(api.traceCalls.last.cursor, 'cursor-page-2');

      // Failed filter change preserves existing rows & filter instead of
      // stranding a mismatched cursor.
      api.failNextFilter = true;
      final filterDropdown = find.byKey(const Key('memory-traces-kind-filter'));
      await tester.ensureVisible(filterDropdown);
      await tester.pumpAndSettle();
      await tester.tap(filterDropdown);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Suppressed').last);
      await tester.pumpAndSettle();
      expect(
        find.text('trace backend temporarily unavailable'),
        findsOneWidget,
      );
      expect(find.byKey(const Key('memory-trace-row-memtr-1')), findsOneWidget);

      // Successful filter by event kind (Suppressed).
      await tester.tap(filterDropdown);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Suppressed').last);
      await tester.pumpAndSettle();
      expect(api.traceCalls.last.eventKind, MemoryTraceEventKind.suppressed);
      expect(find.byKey(const Key('memory-trace-row-memtr-2')), findsOneWidget);
      expect(find.byKey(const Key('memory-trace-row-memtr-1')), findsNothing);

      // Scroll back up to the belief card and open "Why used?" dialog, then
      // paginate with Load more to reach the older promotion trace.
      final whyButton = find.byKey(const Key('memory-note-why-used-note-1'));
      await tester.ensureVisible(whyButton);
      await tester.pumpAndSettle();
      await tester.tap(whyButton);
      await tester.pumpAndSettle();
      expect(
        find.byKey(const Key('memory-why-used-dialog-note-1')),
        findsOneWidget,
      );
      expect(api.traceCalls.last.noteId, 'note-1');
      final dialogLoadMore = find.byKey(const Key('memory-why-used-load-more'));
      expect(dialogLoadMore, findsOneWidget);
      await tester.tap(dialogLoadMore);
      await tester.pumpAndSettle();
      expect(api.traceCalls.last.cursor, 'note-cursor-2');
      expect(
        find.text('Promoted to an active belief by you'),
        findsOneWidget,
      );
      expect(dialogLoadMore, findsNothing);
    },
  );
}
