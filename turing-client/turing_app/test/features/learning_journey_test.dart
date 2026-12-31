import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/workspace/audit_page.dart';
import 'package:turing_flutter_app/features/workspace/learning_journey_model.dart';
import 'package:turing_flutter_app/features/workspace/learning_journey_screen.dart';
import 'package:turing_flutter_app/features/workspace/memory_page.dart';
import 'package:turing_flutter_app/features/workspace/skills_page.dart';
import 'package:turing_flutter_app/l10n/app_localizations_delegates.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/audit.dart';
import 'package:turing_flutter_app/models/memory.dart';
import 'package:turing_flutter_app/models/skill.dart';
import 'package:turing_flutter_app/networking/api_client.dart';

/// Strict read-only spy API: any attempt by LearningJourneyLoader or
/// LearningJourneyScreen to invoke a write/mutation RPC throws [StateError].
class _ReadOnlyLearningSpyApi extends TuringApi {
  MemoryState? memoryState;
  Object? memoryError;
  Map<String, MemoryNoteRevisionsPage> revisionsByNote = {};
  MemoryTracesPage? tracesPage;
  Object? tracesError;
  List<Skill> skills = const [];
  Object? skillsError;
  StagedSkillImportsSnapshot quarantine = const StagedSkillImportsSnapshot();
  Object? quarantineError;
  AuditEntryPage? auditPage;
  Object? auditError;

  final List<String> readCalls = [];

  @override
  Future<MemoryState> listMemoryState() async {
    readCalls.add('listMemoryState');
    if (memoryError != null) throw memoryError!;
    return memoryState ??
        MemoryState(
          settings: const MemorySettings(
            enabled: true,
            vaultRoot: '/tmp/memory',
            vaultWritable: true,
            unavailableReason: MemoryUnavailableReason.none,
          ),
          persona: const MemoryDocument(
            content: '# Persona\nHelpful and concise.',
            contentHash: 'hash_persona_01',
            status: MemoryNoteStatus.unmanaged,
            unavailableReason: MemoryUnavailableReason.none,
            sensitivity: MemorySensitivity.remoteOk,
          ),
          profile: const MemoryDocument(
            content: '# Profile\nPrefers Go and Dart.',
            contentHash: 'hash_profile_01',
            status: MemoryNoteStatus.unmanaged,
            unavailableReason: MemoryUnavailableReason.none,
            sensitivity: MemorySensitivity.localOnly,
          ),
        );
  }

  MemoryNoteRevisionsPage? Function(String noteId)? revisionsOverride;
  List<AuditEntryPage>? auditPages;
  List<MemoryTracesPage>? tracePages;

  @override
  Future<MemoryNoteRevisionsPage> listMemoryNoteRevisions({
    required String noteId,
    int limit = 50,
  }) async {
    readCalls.add('listMemoryNoteRevisions:$noteId');
    final custom = revisionsOverride?.call(noteId);
    if (custom != null) return custom;
    return revisionsByNote[noteId] ??
        MemoryNoteRevisionsPage(revisions: const [], currentRevisionId: '');
  }

  @override
  Future<MemoryTracesPage> listMemoryTraces({
    String? sessionId,
    String? runId,
    String? noteId,
    MemoryTraceEventKind eventKind = MemoryTraceEventKind.unspecified,
    int limit = 50,
    String? cursor,
  }) async {
    final normalizedCursor = (cursor == null || cursor.isEmpty) ? 'p0' : cursor;
    readCalls.add('listMemoryTraces:$normalizedCursor');
    if (tracesError != null) throw tracesError!;
    if (tracePages != null) {
      final idx = normalizedCursor == 'p0'
          ? 0
          : int.tryParse(normalizedCursor) ?? 0;
      if (idx < tracePages!.length) return tracePages![idx];
      return MemoryTracesPage(traces: const []);
    }
    return tracesPage ?? MemoryTracesPage(traces: const []);
  }

  @override
  Future<List<MemorySensitivityOverride>> listMemorySensitivityOverrides({
    MemorySensitivityTargetKind targetKind =
        MemorySensitivityTargetKind.unspecified,
    String targetId = '',
    MemorySensitivityDestinationKind destinationKind =
        MemorySensitivityDestinationKind.unspecified,
    String destination = '',
  }) async {
    readCalls.add('listMemorySensitivityOverrides');
    return const [];
  }

  @override
  bool get skillsRootWritable => true;

  @override
  Future<List<Skill>> listSkills() async {
    readCalls.add('listSkills');
    if (skillsError != null) throw skillsError!;
    return skills;
  }

  @override
  Future<StagedSkillImportsSnapshot> listStagedSkillImports() async {
    readCalls.add('listStagedSkillImports');
    if (quarantineError != null) throw quarantineError!;
    return quarantine;
  }

  @override
  Future<AuditEntryPage> listAuditEntries({
    String? correlationId,
    String? action,
    DateTime? createdAtStart,
    DateTime? createdAtEnd,
    AuditOrder order = AuditOrder.descending,
    int limit = 50,
    String? cursor,
  }) async {
    readCalls.add('listAuditEntries:${cursor ?? "p0"}');
    if (auditError != null) throw auditError!;
    if (auditPages != null) {
      final idx = cursor == null ? 0 : int.tryParse(cursor) ?? 0;
      if (idx < auditPages!.length) return auditPages![idx];
      return AuditEntryPage(entries: const []);
    }
    return auditPage ?? AuditEntryPage(entries: const []);
  }

  @override
  dynamic noSuchMethod(Invocation invocation) {
    throw StateError(
      'UX-001 Learning & provenance attempted unexpected/mutating API call: '
      '${invocation.memberName}',
    );
  }
}

_ReadOnlyLearningSpyApi _richSpyApi() {
  final note = MemoryNote(
    noteId: 'note_seattle',
    path: 'beliefs/location.md',
    title: 'Home city',
    content: 'Lives in Seattle.',
    contentHash: 'hash_note_rev2',
    status: MemoryNoteStatus.managed,
    tier: MemoryTier.belief,
    unavailableReason: MemoryUnavailableReason.none,
    sensitivity: MemorySensitivity.localOnly,
    currentRevisionId: 'rev_2',
    revisionCount: 2,
    createdAt: DateTime.utc(2026, 12, 20, 10, 0),
    updatedAt: DateTime.utc(2026, 12, 30, 12, 0),
    provenance: const [
      MemoryProvenance(
        kind: MemoryProvenanceKind.promotedFromCandidate,
        sourceSessionId: 'sess_trip',
        sourceSessionTitle: 'Relocation checklist',
        evidenceCount: 2,
      ),
    ],
  );
  final withdrawnNote = MemoryNote(
    noteId: 'note_old',
    path: 'beliefs/old.md',
    title: 'Deleted-thread belief',
    content: 'Old preference.',
    contentHash: 'hash_old',
    status: MemoryNoteStatus.withdrawn,
    tier: MemoryTier.belief,
    unavailableReason: MemoryUnavailableReason.none,
    sensitivity: MemorySensitivity.localOnly,
    updatedAt: DateTime.utc(2026, 12, 18, 9, 0),
    provenance: const [
      MemoryProvenance(
        kind: MemoryProvenanceKind.promotedFromCandidate,
        withdrawn: true,
      ),
    ],
  );

  return _ReadOnlyLearningSpyApi()
    ..memoryState = MemoryState(
      settings: const MemorySettings(
        enabled: true,
        vaultRoot: '/Users/owner/turing/memory',
        vaultWritable: true,
        unavailableReason: MemoryUnavailableReason.none,
        autoExtractEnabled: true,
      ),
      persona: MemoryDocument(
        content: '# Persona\nDirect and grounded.',
        contentHash: 'persona_hash_123456',
        status: MemoryNoteStatus.unmanaged,
        unavailableReason: MemoryUnavailableReason.none,
        sensitivity: MemorySensitivity.remoteOk,
        updatedAt: DateTime.utc(2026, 12, 15, 8, 0),
      ),
      profile: MemoryDocument(
        content: '# Profile\nBuilds local-first tools.',
        contentHash: 'profile_hash_abcdef',
        status: MemoryNoteStatus.unmanaged,
        unavailableReason: MemoryUnavailableReason.none,
        sensitivity: MemorySensitivity.localOnly,
        updatedAt: DateTime.utc(2026, 12, 22, 8, 0),
      ),
      notes: [note, withdrawnNote],
      candidates: [
        MemoryCandidate(
          candidateId: 'cand_local_1',
          kind: MemoryCandidateKind.belief,
          inboxPath: 'inbox/cand_local_1.md',
          content: 'Prefers morning standups.',
          contentHash: 'cand_hash_1',
          state: MemoryCandidateState.pending,
          managed: true,
          origin: MemoryCandidateOrigin.autoExtract,
          sensitivity: MemorySensitivity.localOnly,
          unavailableReason: MemoryUnavailableReason.none,
          createdAt: DateTime.utc(2026, 12, 31, 9, 0),
        ),
      ],
    )
    ..revisionsByNote = {
      'note_seattle': MemoryNoteRevisionsPage(
        currentRevisionId: 'rev_2',
        revisions: [
          MemoryNoteRevision(
            revisionId: 'rev_1',
            noteId: 'note_seattle',
            revisionNumber: 1,
            action: MemoryNoteRevisionAction.promoted,
            actorType: 'client',
            preimageHash: '',
            postimageHash: 'hash_note_rev1_123456',
            content: 'Lives in Portland.',
            createdAt: DateTime.utc(2026, 12, 20, 10, 0),
            provenance: const [
              MemoryProvenance(
                kind: MemoryProvenanceKind.promotedFromCandidate,
                sourceSessionTitle: 'Intro chat',
                evidenceCount: 1,
              ),
            ],
          ),
          MemoryNoteRevision(
            revisionId: 'rev_2',
            noteId: 'note_seattle',
            revisionNumber: 2,
            action: MemoryNoteRevisionAction.superseded,
            actorType: 'client',
            preimageHash: 'hash_note_rev1_123456',
            postimageHash: 'hash_note_rev2_789abc',
            content: 'Lives in Seattle.',
            reason: 'Moved north for work',
            createdAt: DateTime.utc(2026, 12, 30, 12, 0),
          ),
        ],
      ),
    }
    ..tracesPage = MemoryTracesPage(
      traces: [
        MemoryTrace(
          traceId: 'tr_injected',
          sessionId: 'sess_local_1',
          runId: 'run_101',
          eventKind: MemoryTraceEventKind.injected,
          sourceKind: MemoryTraceSourceKind.lexical,
          reason: 'memory_search',
          scoreBucket: MemoryTraceScoreBucket.high,
          noteId: 'note_seattle',
          targetTier: 'belief',
          sensitivity: MemorySensitivity.localOnly,
          destinationKind: 'local_model',
          createdAt: DateTime.utc(2026, 12, 31, 10, 0),
        ),
        MemoryTrace(
          traceId: 'tr_suppressed',
          sessionId: 'sess_remote_1',
          runId: 'run_102',
          eventKind: MemoryTraceEventKind.suppressed,
          sourceKind: MemoryTraceSourceKind.lexical,
          reason: 'sensitivity_local_only',
          noteId: 'note_seattle',
          targetTier: 'belief',
          sensitivity: MemorySensitivity.localOnly,
          destinationKind: 'remote_model',
          createdAt: DateTime.utc(2026, 12, 31, 10, 5),
        ),
      ],
    )
    ..skills = const [
      Skill(
        skillId: 'writing/brief',
        name: 'Brief Writer',
        description: 'Writes crisp summaries.',
        body: 'Keep paragraphs short.',
        category: 'writing',
        version: '1.0',
        author: 'owner',
        license: 'MIT',
        requires: ['files.read'],
        grantedCapabilities: ['files.read'],
        missingCapabilities: [],
        enabled: true,
        parseError: '',
        folderPath: 'writing/brief',
      ),
    ]
    ..quarantine = StagedSkillImportsSnapshot(
      imports: [
        StagedSkillImport(
          importId: 'imp_01',
          skillId: 'ops/deploy-notes',
          bundleHash: 'bundle_hash_0123456789',
          sourceUrl: 'https://skills.example/deploy-notes',
          license: 'Apache-2.0',
          origin: 'archive',
          stagedAt: '2026-12-31T11:00:00Z',
          idempotentNoChange: false,
          preview: const Skill(
            skillId: 'ops/deploy-notes',
            name: 'Deploy Notes',
            description: 'Summarizes releases.',
            body: '',
            category: 'ops',
            version: '1.0',
            author: '',
            license: 'Apache-2.0',
            requires: ['files.update'],
            grantedCapabilities: [],
            missingCapabilities: ['files.update'],
            enabled: false,
            parseError: '',
            folderPath: 'ops/deploy-notes',
          ),
          findings: const [
            SkillImportFinding(
              severity: SkillImportFindingSeverity.warning,
              code: 'executable_excluded',
              path: 'scripts/run.sh',
              message: 'Executable script excluded from prompt loading.',
            ),
          ],
          diff: const SkillImportDiff(
            isNewSkill: true,
            existingBundleHash: '',
            stagedBundleHash: 'bundle_hash_0123456789',
            skillMdDiff: '+new',
            addedRequires: ['files.update'],
          ),
        ),
      ],
      rollbacks: const [
        SkillRollbackRecord(
          rollbackId: 'rb_01',
          skillId: 'writing/brief',
          previousBundleHash: 'prev_hash_1234',
          installedBundleHash: 'curr_hash_5678',
          hadPrevious: true,
          createdAt: '2026-12-29T14:00:00Z',
        ),
      ],
    )
    ..auditPage = AuditEntryPage(
      entries: [
        AuditEntry(
          auditId: 'aud_note_super',
          actorType: 'client',
          action: 'memory.note.superseded',
          target: 'note_seattle',
          payload: const AuditPayload(
            state: AuditPayloadState.present,
            status: 'superseded',
          ),
          createdAt: DateTime.utc(2026, 12, 30, 12, 1),
        ),
        AuditEntry(
          auditId: 'aud_scrubbed_1',
          actorType: 'client',
          action: 'session.deleted',
          target: 'sess_deleted_9',
          payload: const AuditPayload(state: AuditPayloadState.scrubbed),
          createdAt: DateTime.utc(2026, 12, 31, 8, 0),
        ),
        // Non-learning audit action should be filtered out of Learning & provenance.
        AuditEntry(
          auditId: 'aud_unrelated',
          actorType: 'runtime',
          action: 'tool.call.before',
          target: 'system.time',
          payload: const AuditPayload(state: AuditPayloadState.present),
          createdAt: DateTime.utc(2026, 12, 31, 11, 30),
        ),
      ],
    );
}

void main() {
  group('LearningJourneyLoader (pure read-only synthesis)', () {
    test(
      'synthesizes MEM-010 revisions, MEM-012 traces, SKL-002 quarantine, and AUD-001 scrubbed tombstones using strictly read-only RPCs',
      () async {
        final api = _richSpyApi();
        final snapshot = await LearningJourneyLoader.load(api);

        // Strictly read-only RPC calls.
        expect(
          api.readCalls,
          containsAll([
            'listMemoryState',
            'listMemoryNoteRevisions:note_seattle',
            'listMemoryTraces:p0',
            'listSkills',
            'listStagedSkillImports',
            'listAuditEntries:p0',
          ]),
        );

        // Summary counts match authoritative fixtures.
        expect(snapshot.summary.activeBeliefCount, 1);
        expect(snapshot.summary.pendingCandidateCount, 1);
        expect(snapshot.summary.revisionCount, 2);
        expect(snapshot.summary.injectedTraceCount, 1);
        expect(snapshot.summary.suppressedTraceCount, 1);
        expect(snapshot.summary.readySkillCount, 1);
        expect(snapshot.summary.quarantinedImportCount, 1);
        expect(snapshot.summary.rollbackCount, 1);
        expect(snapshot.summary.scrubbedAuditCount, 1);

        // Connected lineage links revisions + traces + audit for note_seattle!
        final rev2 = snapshot.events.firstWhere((e) => e.id == 'rev:rev_2');
        final linked = snapshot.relatedEventsFor(rev2);
        expect(
          linked.map((e) => e.id),
          containsAll([
            'rev:rev_1',
            'trace:tr_injected',
            'trace:tr_suppressed',
            'audit:aud_note_super',
          ]),
        );

        // Scrubbed audit tombstone is marked explicitly and leaks/invents nothing.
        final scrubbed = snapshot.events.firstWhere(
          (e) => e.id == 'audit:aud_scrubbed_1',
        );
        expect(scrubbed.isScrubbed, isTrue);
        expect(scrubbed.explanation, contains('Scrubbed audit tombstone'));
        expect(
          snapshot.events.where((e) => e.id == 'audit:aud_unrelated'),
          isEmpty,
        );

        // Withdrawn provenance is stated honestly.
        final withdrawn = snapshot.events.firstWhere(
          (e) => e.id == 'note:note_old',
        );
        expect(
          withdrawn.provenanceLines.join(' '),
          contains('supporting evidence was withdrawn'),
        );
      },
    );

    test('reports unsupported and failed sources honestly without dropping loaded data', () async {
      final api = _richSpyApi()
        ..tracesError = const TuringApiException(
          code: 'unimplemented',
          message: 'traces not implemented',
        )
        ..auditError = const TuringApiException(
          code: 'unavailable',
          message: 'audit store unreachable',
        );

      final snapshot = await LearningJourneyLoader.load(api);
      final byId = {for (final s in snapshot.sources) s.id: s};

      expect(byId['memory']!.state, LearningSourceState.loaded);
      expect(byId['skills']!.state, LearningSourceState.loaded);
      expect(byId['traces']!.state, LearningSourceState.unsupported);
      expect(byId['audit']!.state, LearningSourceState.failed);
      expect(byId['audit']!.detail, contains('audit store unreachable'));
      expect(snapshot.events, isNotEmpty);
    });

    test(
      'renders withdrawn belief with revisions as Withdrawn (never green Promoted), pages >100 audit rows, includes MCP server lifecycle, reports revision failures, and maps real MEM-012 reasons',
      () async {
        final withdrawnWithRev = MemoryNote(
          noteId: 'note_withdrawn_rev',
          path: 'beliefs/withdrawn.md',
          title: 'Withdrawn belief',
          content: 'Old claim',
          contentHash: 'h_w',
          status: MemoryNoteStatus.withdrawn,
          tier: MemoryTier.belief,
          unavailableReason: MemoryUnavailableReason.none,
          sensitivity: MemorySensitivity.localOnly,
          currentRevisionId: 'rev_w1',
          revisionCount: 1,
          updatedAt: DateTime.utc(2026, 12, 31, 9, 0),
        );
        final brokenRevNote = MemoryNote(
          noteId: 'note_rev_fail',
          path: 'beliefs/fail.md',
          title: 'Revision error belief',
          content: 'Still there',
          contentHash: 'h_f',
          status: MemoryNoteStatus.managed,
          tier: MemoryTier.belief,
          unavailableReason: MemoryUnavailableReason.none,
          sensitivity: MemorySensitivity.localOnly,
          revisionCount: 1,
          updatedAt: DateTime.utc(2026, 12, 31, 8, 0),
        );
        final unreadableNote = MemoryNote(
          noteId: 'note_unreadable',
          path: 'beliefs/broken.md',
          title: 'Broken frontmatter belief',
          content: '',
          contentHash: '',
          status: MemoryNoteStatus.managed,
          tier: MemoryTier.belief,
          unavailableReason: MemoryUnavailableReason.contentParseFailed,
          parseError: 'malformed YAML frontmatter',
          sensitivity: MemorySensitivity.localOnly,
          updatedAt: DateTime.utc(2026, 12, 31, 7, 0),
        );

        final api = _ReadOnlyLearningSpyApi()
          ..memoryState = MemoryState(
            settings: const MemorySettings(
              enabled: true,
              vaultWritable: true,
              unavailableReason: MemoryUnavailableReason.none,
            ),
            persona: const MemoryDocument(
              unavailableReason: MemoryUnavailableReason.none,
            ),
            profile: const MemoryDocument(
              unavailableReason: MemoryUnavailableReason.none,
            ),
            notes: [withdrawnWithRev, brokenRevNote, unreadableNote],
          )
          ..revisionsOverride = (noteId) {
            if (noteId == 'note_rev_fail') {
              throw const TuringApiException(
                code: 'unavailable',
                message: 'db busy',
              );
            }
            return MemoryNoteRevisionsPage(
              currentRevisionId: 'rev_w1',
              revisions: [
                MemoryNoteRevision(
                  revisionId: 'rev_w1',
                  noteId: 'note_withdrawn_rev',
                  revisionNumber: 1,
                  action: MemoryNoteRevisionAction.promoted,
                  actorType: 'client',
                  preimageHash: '',
                  postimageHash: 'h_w',
                  content: 'Old claim',
                  createdAt: DateTime.utc(2026, 12, 31, 9, 0),
                ),
              ],
            );
          }
          ..tracePages = [
            MemoryTracesPage(
              traces: [
                MemoryTrace(
                  traceId: 'tr_p0',
                  eventKind: MemoryTraceEventKind.injected,
                  sourceKind: MemoryTraceSourceKind.pinned,
                  reason: 'pinned_persona',
                  createdAt: DateTime.utc(2026, 12, 31, 10, 0),
                ),
              ],
              nextCursor: '1',
            ),
            MemoryTracesPage(
              traces: [
                MemoryTrace(
                  traceId: 'tr_p1',
                  eventKind: MemoryTraceEventKind.suppressed,
                  sourceKind: MemoryTraceSourceKind.lexical,
                  reason: 'context_budget_omitted',
                  createdAt: DateTime.utc(2026, 12, 31, 9, 50),
                ),
              ],
              nextCursor: '2', // Signals more pages exist beyond cap!
            ),
          ]
          ..auditPages = [
            // Page 0: 100 unrelated tool.call.before rows
            AuditEntryPage(
              entries: [
                for (var i = 0; i < 100; i++)
                  AuditEntry(
                    auditId: 'aud_noise_$i',
                    actorType: 'runtime',
                    action: 'tool.call.before',
                    payload: const AuditPayload(
                      state: AuditPayloadState.present,
                    ),
                    createdAt: DateTime.utc(2026, 12, 31, 12, 0),
                  ),
              ],
              nextCursor: '1',
            ),
            // Page 1: real MCP capability registration event!
            AuditEntryPage(
              entries: [
                AuditEntry(
                  auditId: 'aud_mcp_reg',
                  actorType: 'client',
                  action: 'mcp.server.registered',
                  target: 'github-mcp',
                  payload: const AuditPayload(
                    state: AuditPayloadState.present,
                    status: 'disabled',
                  ),
                  createdAt: DateTime.utc(2026, 12, 30, 12, 0),
                ),
              ],
            ),
          ];

        final snapshot = await LearningJourneyLoader.load(api);
        final byId = {for (final s in snapshot.sources) s.id: s};

        // 1. Withdrawn belief with revisions shows Withdrawn badge & warning tone, NOT green Promoted!
        final withdrawnRev = snapshot.events.firstWhere(
          (e) => e.id == 'rev:rev_w1',
        );
        expect(withdrawnRev.tone, LearningEventTone.warning);
        expect(withdrawnRev.title, contains('(Withdrawn)'));
        expect(withdrawnRev.badges, contains('Withdrawn'));
        expect(withdrawnRev.badges, isNot(contains('Current revision')));
        expect(
          withdrawnRev.explanation,
          contains('withdrawn (its source evidence was removed)'),
        );

        // 2. Revision load failure is reported honestly on Memory source status!
        expect(byId['memory']!.state, LearningSourceState.failed);
        expect(byId['memory']!.detail, contains('1 revision load(s) failed'));

        // 3. Traces paginated & flagged as truncated when more exist; real reason codes mapped!
        expect(byId['traces']!.count, 2);
        expect(byId['traces']!.detail, contains('more exist'));
        final personaTrace = snapshot.events.firstWhere(
          (e) => e.id == 'trace:tr_p0',
        );
        expect(personaTrace.explanation, contains('Pinned persona.md'));
        final budgetTrace = snapshot.events.firstWhere(
          (e) => e.id == 'trace:tr_p1',
        );
        expect(budgetTrace.explanation, contains('token budget was full'));

        // 4. Audit paged past 100 noise rows and found mcp.server.registered on page 2!
        expect(
          snapshot.events.where((e) => e.id == 'audit:aud_mcp_reg'),
          hasLength(1),
        );

        // 5. Unreadable / parse-error belief is NOT counted as active and explicitly says Not indexed!
        expect(snapshot.summary.activeBeliefCount, 1); // Only brokenRevNote is indexable!
        final unreadableEvent = snapshot.events.firstWhere(
          (e) => e.id == 'note:note_unreadable',
        );
        expect(unreadableEvent.tone, LearningEventTone.warning);
        expect(unreadableEvent.badges, contains('Not indexed'));
        expect(unreadableEvent.explanation, contains('malformed YAML frontmatter'));
        expect(unreadableEvent.explanation, isNot(contains('Active belief indexed for recall')));
      },
    );
  });

  group('LearningJourneyScreen UI & page entry points', () {
    testWidgets(
      'renders read-only explanation, metrics, filters, linked provenance, and scrubbed tombstones',
      (tester) async {
        tester.view.physicalSize = const Size(1100, 1200);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.resetPhysicalSize);
        addTearDown(tester.view.resetDevicePixelRatio);

        final api = _richSpyApi();
        await tester.pumpWidget(
          MaterialApp(
            theme: ThemeData.dark(),
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: LearningJourneyScreen(apiClient: api),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.byKey(const Key('learning-journey-explainer')), findsOneWidget);
        expect(find.byKey(const Key('learning-journey-readonly-badge')), findsOneWidget);
        expect(find.text('1 active'), findsOneWidget);
        expect(find.text('1 used'), findsOneWidget);
        expect(find.text('1 ready'), findsOneWidget);

        // Filter to "Why used" traces -> explains suppression reason.
        await tester.tap(find.byKey(const Key('learning-filter-traces')));
        await tester.pumpAndSettle();
        expect(
          find.textContaining('sensitivity is local-only for this destination'),
          findsOneWidget,
        );

        // Filter to "Skills & grants" -> shows SKL-002 quarantine finding.
        await tester.tap(find.byKey(const Key('learning-filter-skills')));
        await tester.pumpAndSettle();
        expect(find.textContaining('Quarantined skill review: ops/deploy-notes'), findsOneWidget);
        expect(find.textContaining('Adds capability requirements: files.update'), findsOneWidget);

        // Filter to "Audit & withdrawals" -> shows scrubbed tombstone clearly.
        await tester.tap(find.byKey(const Key('learning-filter-audit')));
        await tester.pumpAndSettle();
        expect(find.textContaining('Audit (scrubbed): session.deleted'), findsOneWidget);
        expect(find.textContaining('Scrubbed audit tombstone'), findsWidgets);

        // Filter to "Beliefs & revisions" and expand connected lineage on rev_2.
        await tester.tap(find.byKey(const Key('learning-filter-beliefs')));
        await tester.pumpAndSettle();
        final expandFinder = find.byKey(
          const Key('learning-event-expand-rev:rev_2'),
        );
        await tester.ensureVisible(expandFinder);
        await tester.tap(expandFinder);
        await tester.pumpAndSettle();
        expect(find.text('Connected lineage'), findsOneWidget);
        expect(find.textContaining('Why used: Suppressed'), findsOneWidget);
      },
    );

    testWidgets('accessible from MemoryPage, SkillsPage, and AuditPage', (
      tester,
    ) async {
      tester.view.physicalSize = const Size(1100, 1000);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);

      for (final entry in <(Widget Function(TuringApi), Key)>[
        ((api) => MemoryPage(apiClient: api), const Key('memory-open-learning-journey')),
        ((api) => SkillsPage(apiClient: api), const Key('skills-open-learning-journey')),
        ((api) => AuditPage(apiClient: api), const Key('audit-open-learning-journey')),
      ]) {
        final api = _richSpyApi();
        await tester.pumpWidget(
          MaterialApp(
            key: ValueKey(entry.$2),
            theme: ThemeData.light(),
            localizationsDelegates: appLocalizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: Scaffold(body: entry.$1(api)),
          ),
        );
        await tester.pumpAndSettle();

        expect(find.byKey(entry.$2), findsOneWidget);
        await tester.tap(find.byKey(entry.$2));
        await tester.pumpAndSettle();

        expect(find.byType(LearningJourneyScreen), findsOneWidget);
        expect(find.byKey(const Key('learning-journey-readonly-badge')), findsOneWidget);
      }
    });
  });
}
