import '../../models/audit.dart';
import '../../models/memory.dart';
import '../../models/skill.dart';
import '../../networking/api_client.dart';

/// Filter category for the UX-001 read-only Learning & provenance timeline.
enum LearningJourneyFilter { all, beliefs, traces, skills, audit }

/// Loading outcome for one authoritative backend source.
enum LearningSourceState { loaded, unsupported, failed }

/// Authoritative data-source health reported honestly at the top of the view.
class LearningSourceStatus {
  const LearningSourceStatus({
    required this.id,
    required this.label,
    required this.state,
    this.count = 0,
    this.detail = '',
  });

  final String id;
  final String label;
  final LearningSourceState state;
  final int count;
  final String detail;
}

/// Chromatic voice matching DESIGN.md semantics.
enum LearningEventTone { violet, cyan, brand, success, warning, danger, neutral }

/// One read-only timeline/provenance item synthesized strictly from
/// authoritative Memory, Skills, or Audit state.
class LearningJourneyEvent {
  const LearningJourneyEvent({
    required this.id,
    required this.category,
    required this.tone,
    required this.title,
    required this.explanation,
    this.timestamp,
    this.badges = const [],
    this.provenanceLines = const [],
    this.entityKey,
    this.isScrubbed = false,
  });

  final String id;
  final LearningJourneyFilter category;
  final LearningEventTone tone;
  final DateTime? timestamp;
  final String title;
  final String explanation;
  final List<String> badges;
  final List<String> provenanceLines;

  /// Shared correlation key (e.g. `note:<id>`, `skill:<id>`, `corr:<id>`)
  /// linking belief revisions, MEM-012 recall traces, SKL-002 quarantine
  /// reviews, and AUD-001 audit entries into one traceable lineage.
  final String? entityKey;

  /// True strictly when backed by a scrubbed `AUD-001` tombstone.
  final bool isScrubbed;
}

/// Aggregate read-only counts derived strictly from loaded sources.
class LearningJourneySummary {
  const LearningJourneySummary({
    this.activeBeliefCount = 0,
    this.supersededBeliefCount = 0,
    this.pendingCandidateCount = 0,
    this.revisionCount = 0,
    this.injectedTraceCount = 0,
    this.suppressedTraceCount = 0,
    this.readySkillCount = 0,
    this.awaitingGrantSkillCount = 0,
    this.quarantinedImportCount = 0,
    this.rollbackCount = 0,
    this.scrubbedAuditCount = 0,
    this.personaSensitivity = MemorySensitivity.unspecified,
    this.profileSensitivity = MemorySensitivity.unspecified,
    this.memoryEnabled,
    this.autoExtractEnabled,
  });

  final int activeBeliefCount;
  final int supersededBeliefCount;
  final int pendingCandidateCount;
  final int revisionCount;
  final int injectedTraceCount;
  final int suppressedTraceCount;
  final int readySkillCount;
  final int awaitingGrantSkillCount;
  final int quarantinedImportCount;
  final int rollbackCount;
  final int scrubbedAuditCount;
  final MemorySensitivity personaSensitivity;
  final MemorySensitivity profileSensitivity;
  final bool? memoryEnabled;
  final bool? autoExtractEnabled;
}

/// Complete read-only snapshot rendered by [LearningJourneyScreen].
class LearningJourneySnapshot {
  LearningJourneySnapshot({
    required List<LearningSourceStatus> sources,
    required List<LearningJourneyEvent> events,
    required this.summary,
  }) : sources = List.unmodifiable(sources),
       events = List.unmodifiable(events),
       relatedByEntity = _indexByEntity(events);

  final List<LearningSourceStatus> sources;
  final List<LearningJourneyEvent> events;
  final LearningJourneySummary summary;
  final Map<String, List<LearningJourneyEvent>> relatedByEntity;

  List<LearningJourneyEvent> filtered(LearningJourneyFilter filter) {
    if (filter == LearningJourneyFilter.all) return events;
    return events
        .where((e) => e.category == filter)
        .toList(growable: false);
  }

  List<LearningJourneyEvent> relatedEventsFor(LearningJourneyEvent event) {
    final key = event.entityKey;
    if (key == null || key.isEmpty) return const [];
    final group = relatedByEntity[key];
    if (group == null || group.length <= 1) return const [];
    return group.where((other) => other.id != event.id).toList(growable: false);
  }

  static Map<String, List<LearningJourneyEvent>> _indexByEntity(
    List<LearningJourneyEvent> events,
  ) {
    final map = <String, List<LearningJourneyEvent>>{};
    for (final event in events) {
      final key = event.entityKey;
      if (key == null || key.isEmpty) continue;
      map.putIfAbsent(key, () => []).add(event);
    }
    return Map.unmodifiable({
      for (final entry in map.entries)
        entry.key: List<LearningJourneyEvent>.unmodifiable(entry.value),
    });
  }
}

/// Strictly read-only loader that synthesizes authoritative Memory (`MEM-010`,
/// `MEM-012`), Skills (`SKL-002` / `SKL-004`), and Audit (`AUD-001`) state into
/// a truthful [LearningJourneySnapshot].
///
/// It invokes ZERO mutation RPCs and never fabricates timestamps, claims, or
/// scrubbed payload content.
final class LearningJourneyLoader {
  LearningJourneyLoader._();

  static const int maxNotesForRevisionFetch = 15;
  static const int defaultTraceLimit = 100;
  static const int maxTracePages = 2;
  static const int defaultAuditLimit = 100;
  static const int maxAuditPages = 5;

  static bool isLearningAuditAction(String action) {
    return action.startsWith('memory.') ||
        action.startsWith('skill.') ||
        action.startsWith('team.profile.') ||
        action == 'mcp.server.registered' ||
        action == 'mcp.server.enabled' ||
        action == 'mcp.server.disabled' ||
        action == 'mcp.server.deleted' ||
        action == 'mcp.server.tool_policy_changed' ||
        action == 'integration.connected' ||
        action == 'integration.revoked' ||
        action == 'integration.deleted' ||
        action == 'message.deleted' ||
        action == 'session.deleted';
  }

  static Future<LearningJourneySnapshot> load(TuringApi apiClient) async {
    final events = <LearningJourneyEvent>[];
    final sources = <LearningSourceStatus>[];

    // 1. Memory vault + MEM-010 belief revisions.
    MemoryState? memoryState;
    var activeBeliefs = 0;
    var supersededBeliefs = 0;
    var pendingCandidates = 0;
    var totalRevisions = 0;
    try {
      memoryState = await apiClient.listMemoryState();
      final notesById = {
        for (final note in memoryState.notes) note.noteId: note,
      };
      for (final note in memoryState.notes) {
        if (note.isSuperseded) {
          supersededBeliefs++;
        } else if (note.isIndexable) {
          activeBeliefs++;
        }
      }
      for (final cand in memoryState.candidates) {
        if (cand.state == MemoryCandidateState.pending) {
          pendingCandidates++;
        }
        events.add(_candidateEvent(cand));
      }

      if (memoryState.persona.updatedAt != null ||
          memoryState.persona.content.trim().isNotEmpty) {
        events.add(_documentEvent('persona.md', memoryState.persona));
      }
      if (memoryState.profile.updatedAt != null ||
          memoryState.profile.content.trim().isNotEmpty) {
        events.add(_documentEvent('profile.md', memoryState.profile));
      }

      // Fetch MEM-010 revision history for recently updated notes (bounded).
      final notesWithRevisions = memoryState.notes
          .where((n) => n.revisionCount > 0 && n.noteId.isNotEmpty)
          .toList()
        ..sort((a, b) {
          final at = a.updatedAt ?? a.createdAt;
          final bt = b.updatedAt ?? b.createdAt;
          if (at == null && bt == null) return a.noteId.compareTo(b.noteId);
          if (at == null) return 1;
          if (bt == null) return -1;
          return bt.compareTo(at);
        });

      final fetchedNoteIds = <String>{};
      var revisionFetchFailures = 0;
      for (final note in notesWithRevisions.take(maxNotesForRevisionFetch)) {
        try {
          final page = await apiClient.listMemoryNoteRevisions(
            noteId: note.noteId,
          );
          fetchedNoteIds.add(note.noteId);
          totalRevisions += page.revisions.length;
          for (final rev in page.revisions) {
            events.add(
              _revisionEvent(
                note: note,
                revision: rev,
                isCurrent: rev.revisionId == page.currentRevisionId,
              ),
            );
          }
        } catch (err) {
          if (!_isUnsupported(err)) {
            revisionFetchFailures++;
          }
          // Fall back to the note's summary row if revision RPC failed.
        }
      }

      // Emit summary entries for notes whose revision history wasn't fetched.
      for (final note in memoryState.notes) {
        if (fetchedNoteIds.contains(note.noteId)) continue;
        events.add(_noteSummaryEvent(note, notesById));
      }

      final memParts = <String>[
        '${memoryState.notes.length} belief(s)',
        '${memoryState.candidates.length} inbox item(s)',
        if (notesWithRevisions.length > maxNotesForRevisionFetch)
          'revisions shown for latest $maxNotesForRevisionFetch',
        if (revisionFetchFailures > 0)
          '$revisionFetchFailures revision load(s) failed',
      ];
      sources.add(
        LearningSourceStatus(
          id: 'memory',
          label: 'Memory & revisions',
          state: revisionFetchFailures > 0
              ? LearningSourceState.failed
              : LearningSourceState.loaded,
          count: memoryState.notes.length + memoryState.candidates.length,
          detail: memParts.join(', '),
        ),
      );
    } catch (error) {
      sources.add(_errorSource('memory', 'Memory & revisions', error));
    }

    // 2. MEM-012 content-free memory observability traces ("Why used?").
    var injectedTraces = 0;
    var suppressedTraces = 0;
    try {
      final loadedTraces = <MemoryTrace>[];
      var traceCursor = '';
      var tracesTruncated = false;
      for (var pageIndex = 0; pageIndex < maxTracePages; pageIndex++) {
        final tracesPage = await apiClient.listMemoryTraces(
          limit: defaultTraceLimit,
          cursor: traceCursor,
        );
        loadedTraces.addAll(tracesPage.traces);
        final next = tracesPage.nextCursor;
        if (next.isEmpty || tracesPage.traces.isEmpty) {
          tracesTruncated = false;
          break;
        }
        traceCursor = next;
        tracesTruncated = pageIndex == maxTracePages - 1;
      }
      for (final trace in loadedTraces) {
        if (trace.eventKind == MemoryTraceEventKind.injected) {
          injectedTraces++;
        } else if (trace.eventKind == MemoryTraceEventKind.suppressed) {
          suppressedTraces++;
        }
        events.add(_traceEvent(trace));
      }
      sources.add(
        LearningSourceStatus(
          id: 'traces',
          label: 'Memory traces',
          state: LearningSourceState.loaded,
          count: loadedTraces.length,
          detail: tracesTruncated
              ? 'latest ${loadedTraces.length} trace(s) (more exist)'
              : '${loadedTraces.length} trace(s)',
        ),
      );
    } catch (error) {
      sources.add(_errorSource('traces', 'Memory traces', error));
    }

    // 3. Skills library + SKL-002 quarantined skill imports & rollbacks.
    var readySkills = 0;
    var awaitingGrantSkills = 0;
    var quarantinedImports = 0;
    var rollbackCount = 0;
    try {
      final skills = await apiClient.listSkills();
      for (final skill in skills) {
        if (skill.enabled &&
            skill.parseError.isEmpty &&
            skill.missingCapabilities.isEmpty) {
          readySkills++;
        } else if (skill.missingCapabilities.isNotEmpty) {
          awaitingGrantSkills++;
        }
        events.add(_skillEvent(skill));
      }

      StagedSkillImportsSnapshot quarantine =
          const StagedSkillImportsSnapshot();
      try {
        quarantine = await apiClient.listStagedSkillImports();
      } catch (err) {
        if (!_isUnsupported(err)) rethrow;
      }
      quarantinedImports = quarantine.imports.length;
      rollbackCount = quarantine.rollbacks.length;
      for (final staged in quarantine.imports) {
        events.add(_stagedSkillEvent(staged));
      }
      for (final rb in quarantine.rollbacks) {
        events.add(_rollbackEvent(rb));
      }

      sources.add(
        LearningSourceStatus(
          id: 'skills',
          label: 'Skills & quarantine',
          state: LearningSourceState.loaded,
          count: skills.length + quarantinedImports + rollbackCount,
          detail:
              '${skills.length} skill(s), $quarantinedImports quarantined',
        ),
      );
    } catch (error) {
      sources.add(_errorSource('skills', 'Skills & quarantine', error));
    }

    // 4. AUD-001 redacted audit entries (preserving scrubbed tombstones).
    var scrubbedAuditCount = 0;
    try {
      final relevant = <AuditEntry>[];
      var scannedAuditRows = 0;
      String? auditCursor;
      var auditTruncated = false;
      for (var pageIndex = 0; pageIndex < maxAuditPages; pageIndex++) {
        final auditPage = await apiClient.listAuditEntries(
          order: AuditOrder.descending,
          limit: defaultAuditLimit,
          cursor: auditCursor,
        );
        scannedAuditRows += auditPage.entries.length;
        for (final entry in auditPage.entries) {
          if (isLearningAuditAction(entry.action)) {
            relevant.add(entry);
          }
        }
        final next = auditPage.nextCursor;
        if (next == null || next.isEmpty || auditPage.entries.isEmpty) {
          auditTruncated = false;
          break;
        }
        auditCursor = next;
        auditTruncated = pageIndex == maxAuditPages - 1;
      }
      for (final entry in relevant) {
        if (entry.payload.state == AuditPayloadState.scrubbed) {
          scrubbedAuditCount++;
        }
        events.add(_auditEvent(entry));
      }
      sources.add(
        LearningSourceStatus(
          id: 'audit',
          label: 'Audit log',
          state: LearningSourceState.loaded,
          count: relevant.length,
          detail: auditTruncated
              ? '${relevant.length} event(s) in latest $scannedAuditRows scanned (more exist)'
              : '${relevant.length} learning/capability event(s)',
        ),
      );
    } catch (error) {
      sources.add(_errorSource('audit', 'Audit log', error));
    }

    // Sort newest first; items without authoritative timestamps stay at the end
    // in deterministic ID order (never fabricating a clock value).
    events.sort((a, b) {
      final at = a.timestamp;
      final bt = b.timestamp;
      if (at == null && bt == null) return a.id.compareTo(b.id);
      if (at == null) return 1;
      if (bt == null) return -1;
      final cmp = bt.compareTo(at);
      return cmp != 0 ? cmp : a.id.compareTo(b.id);
    });

    return LearningJourneySnapshot(
      sources: sources,
      events: events,
      summary: LearningJourneySummary(
        activeBeliefCount: activeBeliefs,
        supersededBeliefCount: supersededBeliefs,
        pendingCandidateCount: pendingCandidates,
        revisionCount: totalRevisions,
        injectedTraceCount: injectedTraces,
        suppressedTraceCount: suppressedTraces,
        readySkillCount: readySkills,
        awaitingGrantSkillCount: awaitingGrantSkills,
        quarantinedImportCount: quarantinedImports,
        rollbackCount: rollbackCount,
        scrubbedAuditCount: scrubbedAuditCount,
        personaSensitivity:
            memoryState?.persona.sensitivity ?? MemorySensitivity.unspecified,
        profileSensitivity:
            memoryState?.profile.sensitivity ?? MemorySensitivity.unspecified,
        memoryEnabled: memoryState?.settings.enabled,
        autoExtractEnabled: memoryState?.settings.autoExtractEnabled,
      ),
    );
  }

  static bool _isUnsupported(Object error) {
    if (error is TuringApiException) {
      return error.code == 'unimplemented' ||
          error.code.endsWith('_unsupported');
    }
    return false;
  }

  static LearningSourceStatus _errorSource(
    String id,
    String label,
    Object error,
  ) {
    if (_isUnsupported(error)) {
      return LearningSourceStatus(
        id: id,
        label: label,
        state: LearningSourceState.unsupported,
        detail: 'Not supported by this backend',
      );
    }
    final detail = error is TuringApiException ? error.message : '$error';
    return LearningSourceStatus(
      id: id,
      label: label,
      state: LearningSourceState.failed,
      detail: detail,
    );
  }

  static LearningJourneyEvent _documentEvent(
    String filename,
    MemoryDocument doc,
  ) {
    final badges = <String>[
      'Pinned document',
      _sensitivityLabel(doc.sensitivity),
      if (doc.pinnedTruncated) 'Truncated in prompt (${doc.pinnedBytes} B)',
    ];
    final explanation = doc.unavailableReason != MemoryUnavailableReason.none &&
            doc.unavailableReason != MemoryUnavailableReason.unspecified
        ? '$filename is currently unavailable (${doc.unavailableReason.name})'
              '${doc.parseError.isNotEmpty ? ": ${doc.parseError}" : "."}'
        : '$filename is an owner-authored document pinned into eligible '
              'conversations under ${_sensitivityLabel(doc.sensitivity)} '
              'sensitivity rules.';
    return LearningJourneyEvent(
      id: 'doc:$filename',
      category: LearningJourneyFilter.beliefs,
      tone: LearningEventTone.violet,
      timestamp: doc.updatedAt,
      title: 'Authored document: $filename',
      explanation: explanation,
      badges: badges,
      provenanceLines: [
        if (doc.contentHash.isNotEmpty) 'Content hash: ${_shortHash(doc.contentHash)}',
        'Status: ${doc.status.name}',
      ],
      entityKey: 'doc:$filename',
    );
  }

  static LearningJourneyEvent _candidateEvent(MemoryCandidate cand) {
    final originText = switch (cand.origin) {
      MemoryCandidateOrigin.autoExtract => 'Local post-run extraction (MEM-009)',
      MemoryCandidateOrigin.externalMcp => 'External MCP proposal',
      MemoryCandidateOrigin.tool => 'Assistant memory.remember proposal',
      MemoryCandidateOrigin.unspecified =>
        cand.managed ? 'Managed inbox proposal' : 'Vault inbox file',
    };
    final stateLabel = switch (cand.state) {
      MemoryCandidateState.pending => 'Awaiting review',
      MemoryCandidateState.promoted => 'Promoted',
      MemoryCandidateState.rejected => 'Rejected',
      MemoryCandidateState.withdrawn => 'Withdrawn',
      MemoryCandidateState.profileApplying => 'Applying to profile.md',
      MemoryCandidateState.unspecified => 'Unknown state',
    };
    final tone = switch (cand.state) {
      MemoryCandidateState.promoted => LearningEventTone.success,
      MemoryCandidateState.rejected ||
      MemoryCandidateState.withdrawn => LearningEventTone.warning,
      _ => LearningEventTone.violet,
    };
    final kindLabel = cand.kind == MemoryCandidateKind.profileEdit
        ? 'Profile edit proposal'
        : 'Belief proposal';
    final explanation = switch (cand.state) {
      MemoryCandidateState.pending =>
        '$originText placed an inert proposal in the inbox. It is never '
            'recalled until you review and promote or apply it in Memory.',
      MemoryCandidateState.promoted =>
        '$originText was reviewed and promoted'
            '${cand.promotedNoteId.isNotEmpty ? " to belief ${cand.promotedNoteId}" : ""}.',
      MemoryCandidateState.rejected =>
        '$originText was rejected by the owner and never entered active memory.',
      MemoryCandidateState.withdrawn =>
        'The originating conversation was deleted, so this proposal was '
            'withdrawn and can no longer be decided.',
      MemoryCandidateState.profileApplying =>
        'Profile edit accepted and claimed for writing to profile.md.',
      MemoryCandidateState.unspecified =>
        'Inbox proposal is in a state not recognized by this build.',
    };
    return LearningJourneyEvent(
      id: 'cand:${cand.candidateId.isEmpty ? cand.inboxPath : cand.candidateId}',
      category: LearningJourneyFilter.beliefs,
      tone: tone,
      timestamp: cand.decidedAt ?? cand.updatedAt ?? cand.createdAt,
      title: '$kindLabel ($stateLabel)',
      explanation: explanation,
      badges: [
        stateLabel,
        _sensitivityLabel(cand.sensitivity),
        if (cand.origin == MemoryCandidateOrigin.autoExtract) 'MEM-009 local',
      ],
      provenanceLines: [
        'Inbox path: ${cand.inboxPath}',
        ..._formatProvenance(cand.provenance),
      ],
      entityKey: cand.promotedNoteId.isNotEmpty
          ? 'note:${cand.promotedNoteId}'
          : (cand.candidateId.isNotEmpty ? 'cand:${cand.candidateId}' : null),
    );
  }

  static LearningJourneyEvent _revisionEvent({
    required MemoryNote note,
    required MemoryNoteRevision revision,
    required bool isCurrent,
  }) {
    final isWithdrawn = note.status == MemoryNoteStatus.withdrawn;
    final isUnreadable = !note.isIndexable && !isWithdrawn && !note.isSuperseded;
    final actionLabel = switch (revision.action) {
      MemoryNoteRevisionAction.promoted => 'Promoted',
      MemoryNoteRevisionAction.superseded => 'Superseded',
      MemoryNoteRevisionAction.reverted => 'Reverted',
      MemoryNoteRevisionAction.reconciled => 'Reconciled',
      MemoryNoteRevisionAction.unspecified => 'Updated',
    };
    final tone = (isWithdrawn || isUnreadable) && isCurrent
        ? LearningEventTone.warning
        : switch (revision.action) {
            MemoryNoteRevisionAction.promoted => LearningEventTone.success,
            MemoryNoteRevisionAction.reverted => LearningEventTone.warning,
            MemoryNoteRevisionAction.superseded => LearningEventTone.violet,
            _ => LearningEventTone.violet,
          };
    final label = note.title.isNotEmpty ? note.title : note.path;
    final parts = <String>[
      'Revision #${revision.revisionNumber} ($actionLabel) recorded by '
          '${revision.actorType.isEmpty ? "owner" : revision.actorType}.',
      if (revision.reason.isNotEmpty) 'Reason: "${revision.reason}".',
      if (revision.supersedesNoteId.isNotEmpty)
        'Explicitly supersedes belief ${revision.supersedesNoteId}.',
      if (isWithdrawn && isCurrent)
        'This belief was withdrawn (its source evidence was removed) and is '
            'excluded from active recall.',
      if (isUnreadable && isCurrent) _unindexedReasonText(note),
      if (note.isSuperseded && isCurrent)
        'This belief has since been superseded'
            '${note.supersededByNoteId.isNotEmpty ? " by ${note.supersededByNoteId}" : ""} '
            'and is excluded from active recall.',
    ];
    return LearningJourneyEvent(
      id: 'rev:${revision.revisionId}',
      category: LearningJourneyFilter.beliefs,
      tone: tone,
      timestamp: revision.createdAt ?? note.updatedAt ?? note.createdAt,
      title: isWithdrawn && isCurrent
          ? '$label · Rev #${revision.revisionNumber} (Withdrawn)'
          : isUnreadable && isCurrent
          ? '$label · Rev #${revision.revisionNumber} (Not indexed)'
          : '$label · Rev #${revision.revisionNumber} ($actionLabel)',
      explanation: parts.join(' '),
      badges: [
        if (isWithdrawn && isCurrent)
          'Withdrawn'
        else if (isUnreadable && isCurrent)
          'Not indexed'
        else
          actionLabel,
        if (isCurrent && note.isIndexable) 'Current revision',
        if (isCurrent && note.isSuperseded) 'Superseded',
        _sensitivityLabel(note.sensitivity),
      ],
      provenanceLines: [
        'Belief ID: ${note.noteId} (${note.path})',
        if (revision.preimageHash.isNotEmpty)
          'Pre-image hash: ${_shortHash(revision.preimageHash)}',
        if (revision.postimageHash.isNotEmpty)
          'Post-image hash: ${_shortHash(revision.postimageHash)}',
        ..._formatProvenance(
          revision.provenance.isNotEmpty ? revision.provenance : note.provenance,
        ),
      ],
      entityKey: 'note:${note.noteId}',
    );
  }

  static LearningJourneyEvent _noteSummaryEvent(
    MemoryNote note,
    Map<String, MemoryNote> notesById,
  ) {
    final label = note.title.isNotEmpty ? note.title : note.path;
    final replacement = notesById[note.supersededByNoteId];
    final bool isUnreadable =
        !note.isIndexable &&
        !note.isSuperseded &&
        note.status != MemoryNoteStatus.withdrawn;
    final explanation = note.isSuperseded
        ? 'Superseded belief excluded from active recall'
              '${replacement != null ? " (replaced by \"${replacement.title}\")" : note.supersededByNoteId.isNotEmpty ? " (replaced by ${note.supersededByNoteId})" : ""}.'
        : note.status == MemoryNoteStatus.withdrawn
        ? 'Withdrawn belief retained in vault history but excluded from recall.'
        : isUnreadable
        ? _unindexedReasonText(note)
        : 'Active belief indexed for recall under '
              '${_sensitivityLabel(note.sensitivity)} rules.';
    return LearningJourneyEvent(
      id: 'note:${note.noteId}',
      category: LearningJourneyFilter.beliefs,
      tone: note.isSuperseded ||
              note.status == MemoryNoteStatus.withdrawn ||
              isUnreadable
          ? LearningEventTone.warning
          : LearningEventTone.violet,
      timestamp: note.supersededAt ?? note.updatedAt ?? note.createdAt,
      title: 'Belief: $label',
      explanation: explanation,
      badges: [
        if (note.isSuperseded)
          'Superseded'
        else if (isUnreadable)
          'Not indexed'
        else
          note.status.name,
        _sensitivityLabel(note.sensitivity),
        if (note.revisionCount > 0) '${note.revisionCount} revision(s)',
      ],
      provenanceLines: [
        'Path: ${note.path}',
        ..._formatProvenance(note.provenance),
      ],
      entityKey: 'note:${note.noteId}',
    );
  }

  static String _unindexedReasonText(MemoryNote note) {
    if (note.parseError.isNotEmpty) {
      return 'Not indexed for recall because the belief file could not be '
          'read or parsed: ${note.parseError}.';
    }
    if (note.unavailableReason != MemoryUnavailableReason.none) {
      return 'Not indexed for recall (status: ${note.unavailableReason.name}).';
    }
    return 'Not indexed for recall (status: ${note.status.name}).';
  }

  static LearningJourneyEvent _traceEvent(MemoryTrace trace) {
    final kindLabel = switch (trace.eventKind) {
      MemoryTraceEventKind.retrieved => 'Retrieved',
      MemoryTraceEventKind.injected => 'Injected into context',
      MemoryTraceEventKind.suppressed => 'Suppressed',
      MemoryTraceEventKind.extracted => 'Extracted locally',
      MemoryTraceEventKind.promoted => 'Promoted',
      MemoryTraceEventKind.rejected => 'Rejected',
      MemoryTraceEventKind.superseded => 'Superseded',
      MemoryTraceEventKind.reverted => 'Reverted',
      MemoryTraceEventKind.deleted => 'Deleted',
      MemoryTraceEventKind.unspecified => 'Memory trace',
    };
    final tone = switch (trace.eventKind) {
      MemoryTraceEventKind.suppressed => LearningEventTone.warning,
      MemoryTraceEventKind.deleted ||
      MemoryTraceEventKind.rejected => LearningEventTone.danger,
      MemoryTraceEventKind.injected ||
      MemoryTraceEventKind.promoted => LearningEventTone.success,
      _ => LearningEventTone.cyan,
    };
    final sourceLabel = switch (trace.sourceKind) {
      MemoryTraceSourceKind.pinned => 'Pinned document',
      MemoryTraceSourceKind.lexical => 'Lexical FTS5 match',
      MemoryTraceSourceKind.cjk => 'CJK bigram match',
      MemoryTraceSourceKind.semantic => 'Local semantic embedding',
      MemoryTraceSourceKind.toolEvidence => 'External tool evidence',
      MemoryTraceSourceKind.vault => 'Vault lifecycle',
      MemoryTraceSourceKind.unspecified => '',
    };
    final reasonText = trace.reason.isEmpty
        ? 'Recorded content-free lifecycle trace.'
        : _humanizeTraceReason(trace.reason);
    final destText = trace.destinationKind.isEmpty
        ? ''
        : ' Destination: ${trace.destinationKind}.';
    final tierText = trace.targetTier.isEmpty
        ? ''
        : ' Tier: ${trace.targetTier}.';
    return LearningJourneyEvent(
      id: 'trace:${trace.traceId}',
      category: LearningJourneyFilter.traces,
      tone: tone,
      timestamp: trace.createdAt,
      title: 'Why used: $kindLabel',
      explanation: '$reasonText$tierText$destText',
      badges: [
        kindLabel,
        if (sourceLabel.isNotEmpty) sourceLabel,
        if (trace.scoreBucket != MemoryTraceScoreBucket.unspecified)
          'Relevance: ${trace.scoreBucket.name}',
        if (trace.sensitivity != MemorySensitivity.unspecified)
          _sensitivityLabel(trace.sensitivity),
      ],
      provenanceLines: [
        if (trace.noteId.isNotEmpty) 'Belief ID: ${trace.noteId}',
        if (trace.candidateId.isNotEmpty) 'Candidate ID: ${trace.candidateId}',
        if (trace.revisionId.isNotEmpty) 'Revision ID: ${trace.revisionId}',
        if (trace.toolEvidenceId.isNotEmpty)
          'Tool evidence ID: ${trace.toolEvidenceId}',
        if (trace.sessionId.isNotEmpty) 'Session ID: ${trace.sessionId}',
        if (trace.runId.isNotEmpty) 'Run ID: ${trace.runId}',
      ],
      entityKey: trace.noteId.isNotEmpty
          ? 'note:${trace.noteId}'
          : (trace.candidateId.isNotEmpty ? 'cand:${trace.candidateId}' : null),
    );
  }

  static LearningJourneyEvent _skillEvent(Skill skill) {
    final hasParseErr = skill.parseError.isNotEmpty;
    final hasMissing = skill.missingCapabilities.isNotEmpty;
    final tone = hasParseErr
        ? LearningEventTone.danger
        : hasMissing
        ? LearningEventTone.warning
        : skill.enabled
        ? LearningEventTone.success
        : LearningEventTone.neutral;
    final statusBadge = hasParseErr
        ? 'Parse error'
        : !skill.enabled
        ? 'Disabled'
        : hasMissing
        ? 'Awaiting capability grant'
        : 'Ready to load';
    final explanation = hasParseErr
        ? 'Skill cannot load because SKILL.md failed parsing: ${skill.parseError}'
        : !skill.enabled
        ? 'Skill is installed disabled. Enable it and grant declared '
              'capabilities on the Skills page before Turing can load its body.'
        : hasMissing
        ? 'Skill body is withheld until every declared capability is granted '
              '(missing: ${skill.missingCapabilities.join(", ")}). Grants '
              'control loading only and never authorize tool calls.'
        : 'Skill is enabled with all declared capabilities granted. Metadata '
              'is advertised; the body loads only when selected or named.';
    return LearningJourneyEvent(
      id: 'skill:${skill.skillId}',
      category: LearningJourneyFilter.skills,
      tone: tone,
      title: 'Skill: ${skill.name.isEmpty ? skill.skillId : skill.name}',
      explanation: explanation,
      badges: [
        statusBadge,
        if (skill.grantedCapabilities.isNotEmpty)
          '${skill.grantedCapabilities.length} granted',
        if (skill.unsupportedContent.isNotEmpty)
          '${skill.unsupportedContent.length} inert file(s) excluded',
      ],
      provenanceLines: [
        'Skill path: ${skill.skillId}',
        if (skill.version.isNotEmpty) 'Version: ${skill.version}',
        if (skill.author.isNotEmpty) 'Author: ${skill.author}',
        if (skill.requires.isNotEmpty)
          'Declared capabilities: ${skill.requires.join(", ")}',
        if (skill.grantedCapabilities.isNotEmpty)
          'Granted capabilities: ${skill.grantedCapabilities.join(", ")}',
        if (skill.contentHash.isNotEmpty)
          'Content hash: ${_shortHash(skill.contentHash)}',
      ],
      entityKey: 'skill:${skill.skillId}',
    );
  }

  static LearningJourneyEvent _stagedSkillEvent(StagedSkillImport staged) {
    final warnings = staged.findings
        .where((f) => f.severity == SkillImportFindingSeverity.warning)
        .length;
    final parsedTime = DateTime.tryParse(staged.stagedAt)?.toUtc();
    final parts = <String>[
      'Staged in SKL-002 quarantine (installed disabled with zero capability '
          'grants until reviewed on the Skills page).',
      if (staged.findings.isNotEmpty)
        '${staged.findings.length} static review finding(s) ($warnings warning(s)).',
      if (staged.diff.addedRequires.isNotEmpty)
        'Adds capability requirements: ${staged.diff.addedRequires.join(", ")}.',
    ];
    return LearningJourneyEvent(
      id: 'staged:${staged.importId}',
      category: LearningJourneyFilter.skills,
      tone: warnings > 0 ? LearningEventTone.warning : LearningEventTone.brand,
      timestamp: parsedTime,
      title: 'Quarantined skill review: ${staged.skillId}',
      explanation: parts.join(' '),
      badges: [
        'Quarantined',
        if (warnings > 0) '$warnings warning(s)',
        if (staged.diff.isNewSkill) 'New skill' else 'Update diff',
      ],
      provenanceLines: [
        'Import ID: ${staged.importId}',
        if (staged.origin.isNotEmpty) 'Origin: ${staged.origin}',
        if (staged.sourceUrl.isNotEmpty) 'Source URL: ${staged.sourceUrl}',
        if (staged.bundleHash.isNotEmpty)
          'Bundle hash: ${_shortHash(staged.bundleHash)}',
        for (final finding in staged.findings.take(5))
          'Finding [${finding.severity.name}] ${finding.code}: ${finding.message}',
      ],
      entityKey: 'skill:${staged.skillId}',
    );
  }

  static LearningJourneyEvent _rollbackEvent(SkillRollbackRecord rb) {
    final parsedTime = DateTime.tryParse(rb.createdAt)?.toUtc();
    return LearningJourneyEvent(
      id: 'rollback:${rb.rollbackId}',
      category: LearningJourneyFilter.skills,
      tone: LearningEventTone.neutral,
      timestamp: parsedTime,
      title: 'Skill install rollback point: ${rb.skillId}',
      explanation: rb.hadPrevious
          ? 'A verified snapshot of the prior skill bundle is retained so you '
                'can restore it (disabled) from the Skills page.'
          : 'A rollback receipt is retained so you can cleanly remove this '
                'newly installed skill from the Skills page.',
      badges: [
        'Rollback available',
        if (rb.hadPrevious) 'Restore previous' else 'Remove install',
      ],
      provenanceLines: [
        'Rollback ID: ${rb.rollbackId}',
        if (rb.installedBundleHash.isNotEmpty)
          'Installed hash: ${_shortHash(rb.installedBundleHash)}',
        if (rb.previousBundleHash.isNotEmpty)
          'Previous hash: ${_shortHash(rb.previousBundleHash)}',
      ],
      entityKey: 'skill:${rb.skillId}',
    );
  }

  static LearningJourneyEvent _auditEvent(AuditEntry entry) {
    final isScrubbed = entry.payload.state == AuditPayloadState.scrubbed;
    final tone = isScrubbed ||
            entry.action.contains('deleted') ||
            entry.action.contains('revoked') ||
            entry.action.contains('rejected') ||
            entry.action.contains('withdrawn')
        ? LearningEventTone.danger
        : entry.action.contains('superseded') ||
              entry.action.contains('reverted') ||
              entry.action.contains('rolled_back') ||
              entry.action.contains('discarded')
        ? LearningEventTone.warning
        : LearningEventTone.neutral;

    final String explanation;
    final List<String> provenance;
    if (isScrubbed) {
      // Never invent or infer content from a scrubbed audit tombstone.
      explanation =
          'Scrubbed audit tombstone — original payload details were removed '
          'after deletion or withdrawal and are no longer retained.';
      provenance = [
        'Audit ID: ${entry.auditId}',
        'Actor: ${entry.actorType}',
        'Payload state: scrubbed tombstone',
      ];
    } else {
      final p = entry.payload;
      final bits = <String>[
        'Recorded by ${entry.actorType}',
        if (entry.target != null && entry.target!.isNotEmpty)
          'on ${entry.target}',
      ];
      if (p.reason != null && p.reason!.isNotEmpty) {
        bits.add('(${p.reason})');
      }
      if (p.toolPolicy != null && p.toolPolicy!.isNotEmpty) {
        bits.add('policy → ${p.toolPolicy}');
      }
      if (p.status != null && p.status!.isNotEmpty) {
        bits.add('status: ${p.status}');
      }
      explanation = '${bits.join(" ")}.';
      provenance = [
        'Audit ID: ${entry.auditId}',
        'Action: ${entry.action}',
        if (entry.correlationId != null && entry.correlationId!.isNotEmpty)
          'Correlation ID: ${entry.correlationId}',
        if (entry.target != null && entry.target!.isNotEmpty)
          'Target: ${entry.target}',
        if (p.toolName != null && p.toolName!.isNotEmpty)
          'Tool: ${p.serverName ?? ""}/${p.toolName}',
        if (p.deletedMessages != null)
          'Deleted messages: ${p.deletedMessages}',
        if (p.deletedRuns != null) 'Deleted runs: ${p.deletedRuns}',
      ];
    }

    String? entityKey;
    final target = entry.target ?? '';
    if (entry.action.startsWith('memory.note.') && target.isNotEmpty) {
      entityKey = 'note:$target';
    } else if (entry.action.startsWith('skill.') && target.isNotEmpty) {
      entityKey = 'skill:$target';
    } else if (entry.correlationId != null && entry.correlationId!.isNotEmpty) {
      entityKey = 'corr:${entry.correlationId}';
    }

    return LearningJourneyEvent(
      id: 'audit:${entry.auditId}',
      category: LearningJourneyFilter.audit,
      tone: tone,
      timestamp: entry.createdAt,
      title: isScrubbed
          ? 'Audit (scrubbed): ${entry.action}'
          : 'Audit: ${entry.action}',
      explanation: explanation,
      badges: [
        entry.actorType,
        if (isScrubbed) 'Scrubbed tombstone',
        if (!isScrubbed && entry.payload.status != null) entry.payload.status!,
      ],
      provenanceLines: provenance,
      entityKey: entityKey,
      isScrubbed: isScrubbed,
    );
  }

  static List<String> _formatProvenance(List<MemoryProvenance> items) {
    if (items.isEmpty) return const [];
    final out = <String>[];
    for (final p in items) {
      if (p.withdrawn) {
        out.add(
          'Provenance (${p.kind.name}): originating conversation was deleted; '
          'supporting evidence was withdrawn.',
        );
      } else {
        final sessionLabel = p.sourceSessionTitle.isNotEmpty
            ? '"${p.sourceSessionTitle}"'
            : (p.sourceSessionId.isNotEmpty ? p.sourceSessionId : 'local vault');
        final evidence = p.evidenceCount > 0
            ? ' · ${p.evidenceCount} evidence item(s)'
            : '';
        out.add('Provenance (${p.kind.name}): $sessionLabel$evidence');
      }
    }
    return out;
  }

  static String _sensitivityLabel(MemorySensitivity sensitivity) {
    return switch (sensitivity) {
      MemorySensitivity.localOnly => 'Local only',
      MemorySensitivity.remoteOk => 'Remote OK',
      MemorySensitivity.agentShareable => 'Agent shareable',
      MemorySensitivity.unspecified => 'Default (fail-closed local)',
    };
  }

  /// Maps every authoritative `MemoryTraceReason*` constant emitted by
  /// `orchestrator-go/internal/repository/memory_traces.go`.
  static String _humanizeTraceReason(String reason) {
    return switch (reason) {
      'pinned_persona' =>
        'Pinned persona.md was included for this conversation turn.',
      'pinned_profile' =>
        'Pinned profile.md was included for this conversation turn.',
      'memory_search' =>
        'Selected by local memory.search recall for this turn.',
      'memory_read' => 'Opened explicitly via memory.read during this turn.',
      'conversation_recall' =>
        'Retrieved from prior conversation recall for this turn.',
      'tool_evidence_recall' =>
        'Retrieved from attributed external tool evidence (MEM-015).',
      'memory_disabled' =>
        'Held back because global memory is switched off.',
      'tier_disabled' =>
        'Held back because this memory tier is switched off.',
      'session_control_off' =>
        'Held back by this conversation\'s per-session memory settings.',
      'turn_control_off' =>
        'Held back by this turn\'s per-message memory control.',
      'sensitivity_local_only' =>
        'Held back because item sensitivity is local-only for this destination.',
      'sensitivity_remote_ok' =>
        'Held back because item is marked remote-OK but not agent-shareable for this destination.',
      'sensitivity_blocked' =>
        'Held back by an explicit destination sensitivity override or policy.',
      'remote_egress_excluded' =>
        'Excluded from remote model or external egress under local-only boundary.',
      'context_budget_omitted' =>
        'Omitted because the per-turn memory context token budget was full.',
      'withdrawn' =>
        'Excluded because the belief was withdrawn after source deletion.',
      'superseded' =>
        'Excluded because a newer revision or belief superseded this item.',
      'content_unreadable' =>
        'Excluded because the vault file could not be read or parsed.',
      'auto_extract' =>
        'Proposed locally by opt-in post-run extraction (MEM-009).',
      'memory_remember' =>
        'Proposed into inbox/ by an assistant memory.remember call.',
      'user_promoted' => 'Promoted into active beliefs by the owner.',
      'profile_applied' => 'Applied to profile.md by the owner.',
      'user_rejected' => 'Rejected from the inbox by the owner.',
      'user_superseded' => 'Superseded with a new revision by the owner.',
      'superseded_by_newer' => 'Marked superseded when a newer belief replaced it.',
      'user_reverted' => 'Reverted to a prior immutable revision by the owner.',
      'user_deleted' => 'Deleted from the vault by the owner.',
      'expired_auto_extract' =>
        'Expired unreviewed local auto-extract candidate was cleaned up.',
      _ => 'Reason: ${reason.replaceAll("_", " ")}.',
    };
  }

  static String _shortHash(String raw) =>
      raw.length <= 12 ? raw : '${raw.substring(0, 12)}…';
}
