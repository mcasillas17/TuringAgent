import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/skill.dart';
import '../../networking/api_client.dart';
import '../../ui/widgets/unified_diff_view.dart';

/// Shared review widget for SKL-003 self-authored skill candidates and SKL-004
/// skill improvement proposals, used inside both [SkillsPage] and
/// [NeedsYouPage].
class SkillProposalReviewPanel extends StatefulWidget {
  const SkillProposalReviewPanel({
    super.key,
    required this.proposal,
    required this.apiClient,
    required this.onAccepted,
    required this.onRejected,
    this.onProblem,
  });

  final SkillProposal proposal;
  final TuringApi apiClient;
  final ValueChanged<AcceptSkillProposalResult> onAccepted;
  final VoidCallback onRejected;
  final ValueChanged<String>? onProblem;

  @override
  State<SkillProposalReviewPanel> createState() =>
      _SkillProposalReviewPanelState();
}

class _SkillProposalReviewPanelState extends State<SkillProposalReviewPanel> {
  bool _busy = false;
  bool _sideBySide = false;
  String? _error;

  bool get _hasSideBySide =>
      widget.proposal.kind == SkillProposalKind.improvement &&
      widget.proposal.baseSkillMd.isNotEmpty &&
      widget.proposal.proposedSkillMd.isNotEmpty;

  Future<void> _accept() async {
    if (_busy) return;
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final result = await widget.apiClient.acceptSkillProposal(
        proposalId: widget.proposal.proposalId,
        expectedBundleHash: widget.proposal.bundleHash,
      );
      if (!mounted) return;
      widget.onAccepted(result);
    } catch (error) {
      if (!mounted) return;
      final message = '$error';
      setState(() {
        _error = message;
        _busy = false;
      });
      widget.onProblem?.call('Could not install skill proposal: $message');
    }
  }

  Future<void> _reject() async {
    if (_busy) return;
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await widget.apiClient.rejectSkillProposal(
        proposalId: widget.proposal.proposalId,
      );
      if (!mounted) return;
      widget.onRejected();
    } catch (error) {
      if (!mounted) return;
      final message = '$error';
      setState(() {
        _error = message;
        _busy = false;
      });
      widget.onProblem?.call('Could not discard skill proposal: $message');
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final prop = widget.proposal;
    final isImprovement = prop.kind == SkillProposalKind.improvement;
    final shortHash = prop.bundleHash.length >= 12
        ? prop.bundleHash.substring(0, 12)
        : prop.bundleHash;
    final staged = prop.staged;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      mainAxisSize: MainAxisSize.min,
      children: [
        if (_error != null) ...[
          Container(
            padding: const EdgeInsets.all(10),
            decoration: BoxDecoration(
              color: palette.danger.withValues(alpha: 0.12),
              borderRadius: BorderRadius.circular(8),
              border: Border.all(color: palette.danger.withValues(alpha: 0.45)),
            ),
            child: Text(
              _error!,
              style: TextStyle(fontSize: 12, color: palette.danger),
            ),
          ),
          const SizedBox(height: 10),
        ],
        Wrap(
          spacing: 6,
          runSpacing: 6,
          children: [
            _TagChip(
              palette: palette,
              label: isImprovement ? 'Improvement (SKL-004)' : 'Candidate (SKL-003)',
              color: isImprovement ? palette.violet : palette.cyan,
            ),
            if (shortHash.isNotEmpty)
              _TagChip(
                palette: palette,
                label: 'SHA $shortHash',
                color: palette.textMuted,
              ),
            if (prop.capabilityChanged)
              _TagChip(
                palette: palette,
                label: 'Capabilities changed — re-grant required',
                color: palette.warning,
              ),
            if (prop.repeatedWorkflowRuns > 0)
              _TagChip(
                palette: palette,
                label: 'Repeated workflow (${prop.repeatedWorkflowRuns}x)',
                color: palette.success,
              ),
          ],
        ),
        if (prop.sourceSessionTitle.isNotEmpty) ...[
          const SizedBox(height: 6),
          Text(
            'Proposed from chat: ${prop.sourceSessionTitle}',
            style: TextStyle(fontSize: 12, color: palette.textMuted),
          ),
        ],
        if (prop.rationale.isNotEmpty) ...[
          const SizedBox(height: 10),
          Text(
            'Rationale',
            style: TextStyle(
              fontSize: 12,
              fontWeight: FontWeight.w600,
              color: palette.text,
            ),
          ),
          const SizedBox(height: 3),
          Text(
            prop.rationale,
            style: TextStyle(fontSize: 12.5, height: 1.45, color: palette.text),
          ),
        ],
        if (prop.evidenceSummary.isNotEmpty) ...[
          const SizedBox(height: 8),
          Text(
            isImprovement ? 'Usage evidence' : 'Evidence',
            style: TextStyle(
              fontSize: 12,
              fontWeight: FontWeight.w600,
              color: palette.text,
            ),
          ),
          const SizedBox(height: 3),
          Text(
            prop.evidenceSummary,
            style: TextStyle(
              fontSize: 12.5,
              height: 1.45,
              color: palette.textMuted,
            ),
          ),
        ],
        if (prop.addedRequires.isNotEmpty ||
            prop.removedRequires.isNotEmpty) ...[
          const SizedBox(height: 10),
          Container(
            padding: const EdgeInsets.all(10),
            decoration: BoxDecoration(
              color: palette.warning.withValues(alpha: 0.10),
              borderRadius: BorderRadius.circular(8),
              border: Border.all(
                color: palette.warning.withValues(alpha: 0.45),
              ),
            ),
            child: Text(
              'Capability delta: '
              '${prop.addedRequires.isNotEmpty ? "+[${prop.addedRequires.join(', ')}] " : ""}'
              '${prop.removedRequires.isNotEmpty ? "-[${prop.removedRequires.join(', ')}] " : ""}'
              '— installing keeps the skill disabled with zero granted '
              'capabilities until you explicitly grant and enable it.',
              style: TextStyle(
                fontSize: 12,
                height: 1.4,
                fontWeight: FontWeight.w600,
                color: palette.warning,
              ),
            ),
          ),
        ],
        if (prop.regressionExamples.isNotEmpty) ...[
          const SizedBox(height: 10),
          Text(
            'Regression examples (${prop.regressionExamples.length})',
            style: TextStyle(
              fontSize: 12,
              fontWeight: FontWeight.w600,
              color: palette.text,
            ),
          ),
          const SizedBox(height: 4),
          for (final ex in prop.regressionExamples)
            Padding(
              padding: const EdgeInsets.only(bottom: 6),
              child: Container(
                padding: const EdgeInsets.all(9),
                decoration: BoxDecoration(
                  color: palette.raised,
                  borderRadius: BorderRadius.circular(8),
                  border: Border.all(color: palette.border),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      'Input: ${ex.input}',
                      style: TextStyle(fontSize: 12, color: palette.text),
                    ),
                    Text(
                      'Expected: ${ex.expectedBehavior}',
                      style: TextStyle(fontSize: 12, color: palette.success),
                    ),
                    if (ex.observedIssue.isNotEmpty)
                      Text(
                        'Observed issue: ${ex.observedIssue}',
                        style: TextStyle(
                          fontSize: 12,
                          color: palette.textMuted,
                        ),
                      ),
                  ],
                ),
              ),
            ),
        ],
        if (staged != null && staged.findings.isNotEmpty) ...[
          const SizedBox(height: 10),
          Text(
            'Scanner findings (${staged.findings.length})',
            style: TextStyle(
              fontSize: 12,
              fontWeight: FontWeight.w600,
              color: palette.text,
            ),
          ),
          const SizedBox(height: 4),
          for (final finding in staged.findings)
            Padding(
              padding: const EdgeInsets.only(bottom: 4),
              child: Text(
                '• ${finding.path}: ${finding.message}',
                style: TextStyle(
                  fontSize: 12,
                  color: finding.severity == SkillImportFindingSeverity.warning
                      ? palette.warning
                      : palette.textMuted,
                ),
              ),
            ),
        ],
        const SizedBox(height: 10),
        Row(
          children: [
            Expanded(
              child: Text(
                'SKILL.md diff',
                style: TextStyle(
                  fontSize: 12,
                  fontWeight: FontWeight.w600,
                  color: palette.text,
                ),
              ),
            ),
            if (_hasSideBySide)
              TextButton(
                key: ValueKey('proposal-diff-toggle-${prop.proposalId}'),
                onPressed: () => setState(() => _sideBySide = !_sideBySide),
                child: Text(_sideBySide ? 'Unified diff' : 'Side-by-side'),
              ),
          ],
        ),
        const SizedBox(height: 4),
        if (_sideBySide && _hasSideBySide)
          _SideBySideDiffView(
            palette: palette,
            baseContent: prop.baseSkillMd,
            proposedContent: prop.proposedSkillMd,
          )
        else
          UnifiedDiffView(
            diff: staged?.diff.skillMdDiff ?? prop.proposedSkillMd,
            emptyLabel: 'No diff preview available.',
            maxHeight: 220,
          ),
        if (staged != null &&
            (staged.diff.addedFiles.isNotEmpty ||
                staged.diff.modifiedFiles.isNotEmpty ||
                staged.diff.removedFiles.isNotEmpty)) ...[
          const SizedBox(height: 10),
          Text(
            'Bundle file changes',
            style: TextStyle(
              fontSize: 12,
              fontWeight: FontWeight.w600,
              color: palette.text,
            ),
          ),
          const SizedBox(height: 6),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              for (final f in staged.diff.addedFiles)
                _TagChip(palette: palette, label: '+ $f', color: palette.success),
              for (final f in staged.diff.modifiedFiles)
                _TagChip(palette: palette, label: '~ $f', color: palette.warning),
              for (final f in staged.diff.removedFiles)
                _TagChip(palette: palette, label: '- $f', color: palette.danger),
            ],
          ),
          for (final fileDiff in staged.diff.fileDiffs) ...[
            const SizedBox(height: 8),
            Text(
              '${fileDiff.path} diff',
              style: TextStyle(
                fontSize: 11.5,
                fontWeight: FontWeight.w600,
                color: palette.textMuted,
              ),
            ),
            const SizedBox(height: 4),
            UnifiedDiffView(diff: fileDiff.diff, maxHeight: 160),
          ],
        ],
        if (prop.status == SkillProposalStatus.pending) ...[
          const SizedBox(height: 12),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              FilledButton.icon(
                key: ValueKey('proposal-accept-${prop.proposalId}'),
                onPressed: _busy ? null : _accept,
                icon: const Icon(Icons.download_done_outlined, size: 16),
                label: Text(
                  _busy ? 'Installing…' : 'Accept (install disabled)',
                ),
              ),
              OutlinedButton(
                key: ValueKey('proposal-reject-${prop.proposalId}'),
                onPressed: _busy ? null : _reject,
                child: const Text('Reject / Discard'),
              ),
            ],
          ),
        ],
      ],
    );
  }
}

class SkillProposalReviewDialog extends StatelessWidget {
  const SkillProposalReviewDialog({
    super.key,
    required this.proposal,
    required this.apiClient,
  });

  final SkillProposal proposal;
  final TuringApi apiClient;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return AlertDialog(
      backgroundColor: palette.surface,
      title: Row(
        children: [
          Icon(
            proposal.kind == SkillProposalKind.improvement
                ? Icons.auto_fix_high_outlined
                : Icons.note_add_outlined,
            size: 18,
            color: palette.violet,
          ),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              'Review skill proposal: ${proposal.skillId}',
              style: TextStyle(fontSize: 16, color: palette.text),
            ),
          ),
        ],
      ),
      content: SizedBox(
        width: 680,
        child: SingleChildScrollView(
          child: SkillProposalReviewPanel(
            proposal: proposal,
            apiClient: apiClient,
            onAccepted: (_) => Navigator.of(context).pop(true),
            onRejected: () => Navigator.of(context).pop(true),
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(false),
          child: const Text('Close'),
        ),
      ],
    );
  }
}

class _SideBySideDiffView extends StatelessWidget {
  const _SideBySideDiffView({
    required this.palette,
    required this.baseContent,
    required this.proposedContent,
  });

  final AppPalette palette;
  final String baseContent;
  final String proposedContent;

  @override
  Widget build(BuildContext context) {
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Expanded(
          child: _CodePane(
            palette: palette,
            title: 'Current installed',
            content: baseContent,
            accent: palette.danger,
          ),
        ),
        const SizedBox(width: 8),
        Expanded(
          child: _CodePane(
            palette: palette,
            title: 'Proposed revision',
            content: proposedContent,
            accent: palette.success,
          ),
        ),
      ],
    );
  }
}

class _CodePane extends StatelessWidget {
  const _CodePane({
    required this.palette,
    required this.title,
    required this.content,
    required this.accent,
  });

  final AppPalette palette;
  final String title;
  final String content;
  final Color accent;

  @override
  Widget build(BuildContext context) {
    return Container(
      constraints: const BoxConstraints(maxHeight: 220),
      decoration: BoxDecoration(
        color: palette.background,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: accent.withValues(alpha: 0.4)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        mainAxisSize: MainAxisSize.min,
        children: [
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
            color: accent.withValues(alpha: 0.12),
            child: Text(
              title,
              style: TextStyle(
                fontSize: 11,
                fontWeight: FontWeight.w600,
                color: accent,
              ),
            ),
          ),
          Flexible(
            child: SingleChildScrollView(
              padding: const EdgeInsets.all(8),
              child: SelectableText(
                content,
                style: TextStyle(
                  fontSize: 11.5,
                  height: 1.4,
                  fontFamily: 'Menlo',
                  fontFamilyFallback: const ['monospace'],
                  color: palette.text,
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _TagChip extends StatelessWidget {
  const _TagChip({
    required this.palette,
    required this.label,
    required this.color,
  });

  final AppPalette palette;
  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.12),
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: color.withValues(alpha: 0.35)),
      ),
      child: Text(
        label,
        style: TextStyle(
          fontSize: 11,
          fontWeight: FontWeight.w600,
          color: color,
        ),
      ),
    );
  }
}
