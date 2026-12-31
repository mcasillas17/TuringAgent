import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../networking/api_client.dart';
import 'learning_journey_model.dart';
import 'workspace_pages.dart';

/// Read-only Learning & provenance explanation surface (`UX-001`).
///
/// Synthesizes authoritative `MEM-010` belief revisions, `MEM-012` content-free
/// recall/suppression traces, `SKL-002`/`SKL-004` skill quarantine reviews and
/// capability grants, and `AUD-001` redacted audit entries (explicitly honoring
/// scrubbed tombstones). It performs zero mutations on its own; edits,
/// retractions, grants, and rollbacks stay on the Memory and Skills pages.
class LearningJourneyScreen extends StatefulWidget {
  const LearningJourneyScreen({
    super.key,
    required this.apiClient,
    this.initialFilter = LearningJourneyFilter.all,
  });

  final TuringApi apiClient;
  final LearningJourneyFilter initialFilter;

  @override
  State<LearningJourneyScreen> createState() => _LearningJourneyScreenState();
}

class _LearningJourneyScreenState extends State<LearningJourneyScreen> {
  static const List<FontFeature> _tabularFigures = [
    FontFeature.tabularFigures(),
  ];

  late LearningJourneyFilter _filter;
  late Future<LearningJourneySnapshot> _snapshotFuture;

  @override
  void initState() {
    super.initState();
    _filter = widget.initialFilter;
    _snapshotFuture = LearningJourneyLoader.load(widget.apiClient);
  }

  void _reload() {
    setState(() {
      _snapshotFuture = LearningJourneyLoader.load(widget.apiClient);
    });
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return Scaffold(
      appBar: AppBar(
        title: const Text('Learning & provenance'),
        actions: [
          IconButton(
            key: const Key('learning-journey-refresh'),
            tooltip: 'Refresh learning timeline',
            icon: const Icon(Icons.refresh, size: 18),
            onPressed: _reload,
          ),
        ],
      ),
      body: FutureBuilder<LearningJourneySnapshot>(
        future: _snapshotFuture,
        builder: (context, snapshot) {
          if (snapshot.connectionState != ConnectionState.done) {
            return const Center(child: WorkspaceLoading());
          }
          if (snapshot.hasError || !snapshot.hasData) {
            return Padding(
              padding: const EdgeInsets.all(24),
              child: Center(
                child: ConstrainedBox(
                  constraints: const BoxConstraints(maxWidth: 760),
                  child: WorkspaceNotice(
                    icon: Icons.error_outline,
                    title: 'Could not load learning timeline',
                    body: '${snapshot.error}',
                    onRetry: _reload,
                    tone: AppColors.danger,
                  ),
                ),
              ),
            );
          }

          final data = snapshot.data!;
          final visible = data.filtered(_filter);

          return SingleChildScrollView(
            padding: const EdgeInsets.fromLTRB(24, 20, 24, 40),
            child: Center(
              child: ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 820),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    _HowTuringLearnsCard(palette: palette),
                    const SizedBox(height: 14),
                    _SourceCoverageCard(
                      sources: data.sources,
                      palette: palette,
                      onRetry: _reload,
                    ),
                    const SizedBox(height: 14),
                    _SummaryMetricsRow(
                      summary: data.summary,
                      palette: palette,
                      tabularFigures: _tabularFigures,
                    ),
                    const SizedBox(height: 18),
                    _FilterBar(
                      selected: _filter,
                      snapshot: data,
                      palette: palette,
                      onSelected: (next) => setState(() => _filter = next),
                    ),
                    const SizedBox(height: 14),
                    if (visible.isEmpty)
                      WorkspaceNotice(
                        icon: Icons.timeline_outlined,
                        title: 'No learning events in this view yet',
                        body:
                            'Promoted beliefs, MEM-012 recall traces, '
                            'quarantined skill reviews, and learning audit '
                            'records appear here as Turing operates.',
                      )
                    else
                      for (final event in visible)
                        Padding(
                          padding: const EdgeInsets.only(bottom: 10),
                          child: _TimelineEventCard(
                            event: event,
                            related: data.relatedEventsFor(event),
                            palette: palette,
                            tabularFigures: _tabularFigures,
                          ),
                        ),
                  ],
                ),
              ),
            ),
          );
        },
      ),
    );
  }
}

class _HowTuringLearnsCard extends StatelessWidget {
  const _HowTuringLearnsCard({required this.palette});

  final AppPalette palette;

  @override
  Widget build(BuildContext context) {
    return Container(
      key: const Key('learning-journey-explainer'),
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border, width: 1.25),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(Icons.auto_stories_outlined, size: 17, color: palette.violet),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  'How Turing learns and explains what it used',
                  style: TextStyle(
                    fontSize: 15,
                    fontWeight: FontWeight.w700,
                    color: palette.text,
                  ),
                ),
              ),
              Container(
                key: const Key('learning-journey-readonly-badge'),
                padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
                decoration: BoxDecoration(
                  color: palette.raised,
                  borderRadius: BorderRadius.circular(20),
                  border: Border.all(color: palette.border),
                ),
                child: Text(
                  'Read-only',
                  style: TextStyle(
                    fontSize: 11.5,
                    fontWeight: FontWeight.w600,
                    color: palette.textMuted,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 10),
          Wrap(
            spacing: 12,
            runSpacing: 10,
            children: [
              _StageTile(
                step: '1. Propose & quarantine',
                body:
                    'Memory proposals land inert in inbox/; imported or edited '
                    'skills stay disabled in SKL-002 quarantine with zero grants.',
                accent: palette.violet,
                palette: palette,
              ),
              _StageTile(
                step: '2. Owner review & consent',
                body:
                    'You promote or supersede beliefs (MEM-010), apply profile '
                    'edits, review skill diffs, and grant capabilities explicitly.',
                accent: palette.brand,
                palette: palette,
              ),
              _StageTile(
                step: '3. Audited recall & withdrawal',
                body:
                    'Every recall or suppression is traced content-free '
                    '(MEM-012); deletions scrub tombstones without silent edits.',
                accent: palette.cyan,
                palette: palette,
              ),
            ],
          ),
          const SizedBox(height: 10),
          Text(
            'Derived strictly from authoritative Memory, Skills, and Audit '
            'state. This view never creates or modifies memory, skills, or '
            'grants — make changes on the Memory or Skills pages.',
            style: TextStyle(
              fontSize: 12.5,
              height: 1.45,
              color: palette.textMuted,
            ),
          ),
        ],
      ),
    );
  }
}

class _StageTile extends StatelessWidget {
  const _StageTile({
    required this.step,
    required this.body,
    required this.accent,
    required this.palette,
  });

  final String step;
  final String body;
  final Color accent;
  final AppPalette palette;

  @override
  Widget build(BuildContext context) {
    return ConstrainedBox(
      constraints: const BoxConstraints(minWidth: 210, maxWidth: 245),
      child: Container(
        padding: const EdgeInsets.all(10),
        decoration: BoxDecoration(
          color: palette.raised,
          borderRadius: BorderRadius.circular(8),
          border: Border.all(color: palette.border),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              step,
              style: TextStyle(
                fontSize: 12.5,
                fontWeight: FontWeight.w700,
                color: accent,
              ),
            ),
            const SizedBox(height: 4),
            Text(
              body,
              style: TextStyle(
                fontSize: 12,
                height: 1.4,
                color: palette.textMuted,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _SourceCoverageCard extends StatelessWidget {
  const _SourceCoverageCard({
    required this.sources,
    required this.palette,
    required this.onRetry,
  });

  final List<LearningSourceStatus> sources;
  final AppPalette palette;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) {
    final hasFailure = sources.any((s) => s.state == LearningSourceState.failed);
    return Container(
      key: const Key('learning-journey-sources'),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border, width: 1.25),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  'Authoritative sources',
                  style: TextStyle(
                    fontSize: 13.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
              ),
              if (hasFailure)
                TextButton.icon(
                  onPressed: onRetry,
                  icon: const Icon(Icons.refresh, size: 15),
                  label: const Text('Retry'),
                ),
            ],
          ),
          const SizedBox(height: 8),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              for (final source in sources)
                _SourcePill(source: source, palette: palette),
            ],
          ),
        ],
      ),
    );
  }
}

class _SourcePill extends StatelessWidget {
  const _SourcePill({required this.source, required this.palette});

  final LearningSourceStatus source;
  final AppPalette palette;

  @override
  Widget build(BuildContext context) {
    final color = switch (source.state) {
      LearningSourceState.loaded => palette.success,
      LearningSourceState.unsupported => palette.textMuted,
      LearningSourceState.failed => palette.danger,
    };
    final icon = switch (source.state) {
      LearningSourceState.loaded => Icons.check_circle_outline,
      LearningSourceState.unsupported => Icons.info_outline,
      LearningSourceState.failed => Icons.error_outline,
    };
    final suffix = switch (source.state) {
      LearningSourceState.loaded => source.detail,
      LearningSourceState.unsupported => 'Unsupported',
      LearningSourceState.failed => 'Unavailable: ${source.detail}',
    };
    return Container(
      key: Key('learning-source-${source.id}'),
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.12),
        borderRadius: BorderRadius.circular(20),
        border: Border.all(color: color.withValues(alpha: 0.35)),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(icon, size: 14, color: color),
          const SizedBox(width: 6),
          Flexible(
            child: Text(
              '${source.label} · $suffix',
              style: TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: color,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _SummaryMetricsRow extends StatelessWidget {
  const _SummaryMetricsRow({
    required this.summary,
    required this.palette,
    required this.tabularFigures,
  });

  final LearningJourneySummary summary;
  final AppPalette palette;
  final List<FontFeature> tabularFigures;

  @override
  Widget build(BuildContext context) {
    return Wrap(
      spacing: 10,
      runSpacing: 10,
      children: [
        _MetricCard(
          label: 'Beliefs & revisions',
          value: '${summary.activeBeliefCount} active',
          sublabel:
              '${summary.revisionCount} rev · '
              '${summary.supersededBeliefCount} superseded · '
              '${summary.pendingCandidateCount} inbox',
          accent: palette.violet,
          palette: palette,
          tabularFigures: tabularFigures,
        ),
        _MetricCard(
          label: 'Recall & suppression',
          value: '${summary.injectedTraceCount} used',
          sublabel:
              '${summary.suppressedTraceCount} suppressed by policy/budget',
          accent: palette.cyan,
          palette: palette,
          tabularFigures: tabularFigures,
        ),
        _MetricCard(
          label: 'Skills & quarantine',
          value: '${summary.readySkillCount} ready',
          sublabel:
              '${summary.awaitingGrantSkillCount} awaiting grant · '
              '${summary.quarantinedImportCount} quarantined',
          accent: palette.brand,
          palette: palette,
          tabularFigures: tabularFigures,
        ),
      ],
    );
  }
}

class _MetricCard extends StatelessWidget {
  const _MetricCard({
    required this.label,
    required this.value,
    required this.sublabel,
    required this.accent,
    required this.palette,
    required this.tabularFigures,
  });

  final String label;
  final String value;
  final String sublabel;
  final Color accent;
  final AppPalette palette;
  final List<FontFeature> tabularFigures;

  @override
  Widget build(BuildContext context) {
    return ConstrainedBox(
      constraints: const BoxConstraints(minWidth: 220, maxWidth: 264),
      child: Container(
        padding: const EdgeInsets.all(14),
        decoration: BoxDecoration(
          color: palette.surface,
          borderRadius: BorderRadius.circular(10),
          border: Border.all(color: palette.border, width: 1.25),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              label,
              style: TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: palette.textMuted,
              ),
            ),
            const SizedBox(height: 4),
            Text(
              value,
              style: TextStyle(
                fontSize: 18,
                fontWeight: FontWeight.w700,
                color: accent,
                fontFeatures: tabularFigures,
              ),
            ),
            const SizedBox(height: 4),
            Text(
              sublabel,
              style: TextStyle(
                fontSize: 12,
                color: palette.textMuted,
                fontFeatures: tabularFigures,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _FilterBar extends StatelessWidget {
  const _FilterBar({
    required this.selected,
    required this.snapshot,
    required this.palette,
    required this.onSelected,
  });

  final LearningJourneyFilter selected;
  final LearningJourneySnapshot snapshot;
  final AppPalette palette;
  final ValueChanged<LearningJourneyFilter> onSelected;

  @override
  Widget build(BuildContext context) {
    final options = <(LearningJourneyFilter, String)>[
      (LearningJourneyFilter.all, 'All (${snapshot.events.length})'),
      (
        LearningJourneyFilter.beliefs,
        'Beliefs & revisions (${snapshot.filtered(LearningJourneyFilter.beliefs).length})',
      ),
      (
        LearningJourneyFilter.traces,
        'Why used (${snapshot.filtered(LearningJourneyFilter.traces).length})',
      ),
      (
        LearningJourneyFilter.skills,
        'Skills & grants (${snapshot.filtered(LearningJourneyFilter.skills).length})',
      ),
      (
        LearningJourneyFilter.audit,
        'Audit & withdrawals (${snapshot.filtered(LearningJourneyFilter.audit).length})',
      ),
    ];
    return Wrap(
      spacing: 8,
      runSpacing: 8,
      children: [
        for (final (filter, label) in options)
          ChoiceChip(
            key: Key('learning-filter-${filter.name}'),
            label: Text(label),
            selected: selected == filter,
            onSelected: (_) => onSelected(filter),
          ),
      ],
    );
  }
}

class _TimelineEventCard extends StatelessWidget {
  const _TimelineEventCard({
    required this.event,
    required this.related,
    required this.palette,
    required this.tabularFigures,
  });

  final LearningJourneyEvent event;
  final List<LearningJourneyEvent> related;
  final AppPalette palette;
  final List<FontFeature> tabularFigures;

  Color _toneColor() {
    return switch (event.tone) {
      LearningEventTone.violet => palette.violet,
      LearningEventTone.cyan => palette.cyan,
      LearningEventTone.brand => palette.brand,
      LearningEventTone.success => palette.success,
      LearningEventTone.warning => palette.warning,
      LearningEventTone.danger => palette.danger,
      LearningEventTone.neutral => palette.textMuted,
    };
  }

  String _formatUtc(DateTime? ts) {
    if (ts == null) return 'Timestamp unavailable';
    final u = ts.toUtc();
    final date =
        '${u.year.toString().padLeft(4, '0')}-'
        '${u.month.toString().padLeft(2, '0')}-'
        '${u.day.toString().padLeft(2, '0')}';
    final time =
        '${u.hour.toString().padLeft(2, '0')}:'
        '${u.minute.toString().padLeft(2, '0')}:'
        '${u.second.toString().padLeft(2, '0')}';
    return '$date $time UTC';
  }

  @override
  Widget build(BuildContext context) {
    final accent = _toneColor();
    final hasDetails = event.provenanceLines.isNotEmpty || related.isNotEmpty;

    return Container(
      key: Key('learning-event-${event.id}'),
      padding: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(
          color: event.isScrubbed
              ? palette.danger.withValues(alpha: 0.45)
              : palette.border,
          width: 1.25,
        ),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Container(
                width: 8,
                height: 8,
                margin: const EdgeInsets.only(top: 6, right: 10),
                decoration: BoxDecoration(
                  color: accent,
                  shape: BoxShape.circle,
                ),
              ),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      event.title,
                      style: TextStyle(
                        fontSize: 14,
                        fontWeight: FontWeight.w600,
                        color: palette.text,
                      ),
                    ),
                    const SizedBox(height: 2),
                    Text(
                      _formatUtc(event.timestamp),
                      style: TextStyle(
                        fontSize: 11.5,
                        color: palette.textMuted,
                        fontFeatures: tabularFigures,
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
          if (event.badges.isNotEmpty) ...[
            const SizedBox(height: 8),
            Wrap(
              spacing: 6,
              runSpacing: 6,
              children: [
                for (final badge in event.badges)
                  Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 8,
                      vertical: 3,
                    ),
                    decoration: BoxDecoration(
                      color: palette.raised,
                      borderRadius: BorderRadius.circular(14),
                      border: Border.all(color: palette.border),
                    ),
                    child: Text(
                      badge,
                      style: TextStyle(
                        fontSize: 11.5,
                        fontWeight: FontWeight.w600,
                        color: badge == 'Scrubbed tombstone'
                            ? palette.danger
                            : palette.textMuted,
                      ),
                    ),
                  ),
              ],
            ),
          ],
          const SizedBox(height: 8),
          Text(
            event.explanation,
            style: TextStyle(
              fontSize: 13.5,
              height: 1.5,
              color: palette.text,
            ),
          ),
          if (hasDetails) ...[
            const SizedBox(height: 6),
            Material(
              type: MaterialType.transparency,
              child: ExpansionTile(
                key: Key('learning-event-expand-${event.id}'),
                tilePadding: EdgeInsets.zero,
                childrenPadding: const EdgeInsets.only(top: 6),
                title: Text(
                  related.isNotEmpty
                      ? 'Provenance & ${related.length} linked event(s)'
                      : 'Provenance details',
                  style: TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                    color: palette.cyan,
                  ),
                ),
                children: [
                  for (final line in event.provenanceLines)
                    Padding(
                      padding: const EdgeInsets.only(bottom: 4),
                      child: Align(
                        alignment: Alignment.centerLeft,
                        child: Text(
                          line,
                          style: TextStyle(
                            fontSize: 12,
                            height: 1.4,
                            color: palette.textMuted,
                          ),
                        ),
                      ),
                    ),
                  if (related.isNotEmpty) ...[
                    const SizedBox(height: 6),
                    Align(
                      alignment: Alignment.centerLeft,
                      child: Text(
                        'Connected lineage',
                        style: TextStyle(
                          fontSize: 12,
                          fontWeight: FontWeight.w700,
                          color: palette.text,
                        ),
                      ),
                    ),
                    const SizedBox(height: 4),
                    for (final linked in related.take(8))
                      Padding(
                        padding: const EdgeInsets.only(bottom: 4),
                        child: Align(
                          alignment: Alignment.centerLeft,
                          child: Text(
                            '• ${linked.title} (${_formatUtc(linked.timestamp)})',
                            style: TextStyle(
                              fontSize: 12,
                              color: palette.textMuted,
                              fontFeatures: tabularFigures,
                            ),
                          ),
                        ),
                      ),
                  ],
                ],
              ),
            ),
          ],
        ],
      ),
    );
  }
}

/// Opens the read-only UX-001 Learning & provenance surface without altering
/// top-level shell navigation destinations.
Future<void> openLearningJourneyScreen(
  BuildContext context, {
  required TuringApi apiClient,
  LearningJourneyFilter initialFilter = LearningJourneyFilter.all,
}) {
  return Navigator.of(context).push(
    MaterialPageRoute<void>(
      builder: (_) => LearningJourneyScreen(
        apiClient: apiClient,
        initialFilter: initialFilter,
      ),
    ),
  );
}
