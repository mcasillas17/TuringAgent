import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../l10n/generated/app_localizations.dart';
import '../../models/approval.dart';

class ApprovalCard extends StatefulWidget {
  const ApprovalCard({
    super.key,
    required this.approvalId,
    required this.toolName,
    required this.onApprove,
    required this.onDeny,
    this.loadDetails,
    this.onDetailsLoaded,
    this.busy = false,
    this.requester,
  });

  final String approvalId;
  final String toolName;
  final Future<ApprovalDetails> Function(bool refresh)? loadDetails;
  final VoidCallback? onDetailsLoaded;
  final ValueChanged<ApprovalDetails> onApprove;
  final VoidCallback onDeny;
  final bool busy;

  /// The specialist asking, such as "📨 Inbox", when the request comes from a
  /// task Turing delegated rather than from Turing itself.
  final String? requester;

  @override
  State<ApprovalCard> createState() => _ApprovalCardState();

  /// Styles unified diff lines with Portal Emerald for additions, Spider-Crimson
  /// for removals, and Rift Cyan for hunk headers while preserving exact text
  /// characters for selection and clipboard copy. `---`/`+++` lines are treated
  /// as muted file headers only before the first `@@` hunk so removed/added
  /// lines starting with `--` or `++` keep their semantic colour.
  static TextSpan styledDiffSpan(
    String unifiedDiff,
    TextStyle baseStyle,
    AppPalette palette,
  ) {
    final lines = unifiedDiff.split('\n');
    final spans = <TextSpan>[];
    var seenHunk = false;
    for (var i = 0; i < lines.length; i++) {
      final line = lines[i];
      final suffix = i < lines.length - 1 ? '\n' : '';
      TextStyle style = baseStyle;
      if (line.startsWith('@@')) {
        seenHunk = true;
        style = baseStyle.copyWith(color: palette.cyan);
      } else if (!seenHunk &&
          (line.startsWith('---') || line.startsWith('+++'))) {
        style = baseStyle.copyWith(color: palette.textMuted);
      } else if (line.startsWith('+')) {
        style = baseStyle.copyWith(color: palette.success);
      } else if (line.startsWith('-')) {
        style = baseStyle.copyWith(color: palette.danger);
      }
      spans.add(TextSpan(text: '$line$suffix', style: style));
    }
    return TextSpan(style: baseStyle, children: spans);
  }
}

class _ApprovalCardState extends State<ApprovalCard> {
  ApprovalDetails? _details;
  bool _loading = false;
  bool _failed = false;
  bool _expired = false;
  bool _hasReportedLoaded = false;
  int _readVersion = 0;
  Timer? _expiryTimer;

  @override
  void initState() {
    super.initState();
    unawaited(_load(false));
  }

  @override
  void didUpdateWidget(ApprovalCard oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.approvalId != widget.approvalId) {
      _readVersion++;
      _loading = false;
      _hasReportedLoaded = false;
      unawaited(_load(false));
    }
  }

  Future<void> _load(bool refresh) async {
    if (widget.busy || _loading) return;
    _expiryTimer?.cancel();
    final loader = widget.loadDetails;
    if (loader == null) {
      setState(() {
        _details = null;
        _failed = true;
      });
      return;
    }
    final version = ++_readVersion;
    setState(() {
      _loading = true;
      _details = null;
      _failed = false;
      _expired = false;
    });
    try {
      final details = await loader(refresh);
      if (!mounted || version != _readVersion) return;
      if (details.approvalId != widget.approvalId ||
          details.toolName != widget.toolName) {
        throw const FormatException('Approval detail identity mismatch');
      }
      setState(() {
        _details = details;
        _loading = false;
      });
      if (!refresh && !_hasReportedLoaded) {
        _hasReportedLoaded = true;
        widget.onDetailsLoaded?.call();
      }
      final expiry = details.expiresAt;
      if (expiry != null && expiry.isAfter(DateTime.now())) {
        _expiryTimer = Timer(expiry.difference(DateTime.now()), () {
          if (mounted) setState(() => _expired = true);
        });
      }
    } on Exception {
      if (!mounted || version != _readVersion) return;
      setState(() {
        _loading = false;
        _failed = true;
      });
    }
  }

  String _stateCopy(AppLocalizations l10n, ApprovalDetails details) {
    if (_expired ||
        (details.status == 'pending' &&
            details.expiresAt != null &&
            !DateTime.now().isBefore(details.expiresAt!))) {
      return l10n.approvalExpired;
    }
    return switch (details.previewState) {
      ApprovalPreviewState.ready => l10n.approvalReviewInstructions,
      ApprovalPreviewState.unsupported => l10n.approvalUnsupported,
      ApprovalPreviewState.redacted => l10n.approvalRedacted,
      ApprovalPreviewState.oversized => l10n.approvalOversized,
      ApprovalPreviewState.binary => l10n.approvalBinary,
      ApprovalPreviewState.expired => l10n.approvalExpired,
      ApprovalPreviewState.stale => l10n.approvalStale,
      ApprovalPreviewState.terminal => l10n.approvalTerminal,
      ApprovalPreviewState.unknown ||
      ApprovalPreviewState.unavailable => l10n.approvalUnavailable,
    };
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    final palette = AppColors.of(context);
    final details = _details;
    final file = details?.filePreview;
    final xtool = details?.xtoolPreview;
    final canApprove =
        !widget.busy &&
        !_loading &&
        !_failed &&
        !_expired &&
        details != null &&
        details.canApproveAt(DateTime.now());
    final monoStyle = TextStyle(
      fontFamily: 'Menlo',
      fontFamilyFallback: const ['monospace'],
      fontSize: 12.5,
      height: 1.45,
      color: palette.text,
    );
    return ConstrainedBox(
      constraints: BoxConstraints(
        maxHeight: MediaQuery.sizeOf(context).height * 0.55,
      ),
      child: Card(
        color: palette.surface,
        margin: const EdgeInsets.fromLTRB(0, 8, 0, 4),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(10),
          side: BorderSide(
            color: palette.warning.withValues(
              alpha: palette.isDark ? 0.55 : 0.48,
            ),
            width: 1.5,
          ),
        ),
        child: Padding(
          padding: const EdgeInsets.all(14),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: [
              Flexible(
                fit: FlexFit.loose,
                child: Scrollbar(
                  child: SingleChildScrollView(
                    primary: false,
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Row(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Padding(
                              padding: const EdgeInsets.only(top: 1),
                              child: Icon(
                                Icons.pending_actions_outlined,
                                size: 18,
                                color: palette.warning,
                              ),
                            ),
                            const SizedBox(width: 8),
                            Expanded(
                              child: Text(
                                switch (widget.requester) {
                                  final requester? => l10n.approvalRequestedBy(
                                    requester,
                                    widget.toolName,
                                  ),
                                  null => l10n.approvalRequested(
                                    widget.toolName,
                                  ),
                                },
                                style: Theme.of(context).textTheme.titleMedium,
                              ),
                            ),
                          ],
                        ),
                        const SizedBox(height: 6),
                        if (_loading)
                          Semantics(
                            liveRegion: true,
                            label: l10n.approvalLoading,
                            child: const SizedBox.square(
                              dimension: 20,
                              child: CircularProgressIndicator(strokeWidth: 2),
                            ),
                          )
                        else if (_failed || details == null)
                          Text(l10n.approvalUnavailable)
                        else ...[
                          Semantics(
                            liveRegion: true,
                            child: Text(
                              _stateCopy(l10n, details),
                              style: Theme.of(context).textTheme.bodySmall,
                            ),
                          ),
                          if (details.previewState ==
                                  ApprovalPreviewState.ready ||
                              details.previewState ==
                                  ApprovalPreviewState.unsupported) ...[
                            const SizedBox(height: 6),
                            if (file != null) ...[
                              SelectableText(
                                l10n.approvalTarget(file.physicalPath),
                                style: monoStyle.copyWith(fontSize: 12),
                              ),
                              Text(
                                file.beforeExists
                                    ? l10n.approvalExistingFile
                                    : l10n.approvalAbsentFile,
                                style: Theme.of(context).textTheme.bodySmall,
                              ),
                              const SizedBox(height: 6),
                              Container(
                                width: double.infinity,
                                padding: const EdgeInsets.all(10),
                                decoration: BoxDecoration(
                                  color: palette.background,
                                  borderRadius: BorderRadius.circular(8),
                                  border: Border.all(color: palette.border),
                                ),
                                child: SelectableText.rich(
                                  ApprovalCard.styledDiffSpan(
                                    file.unifiedDiff,
                                    monoStyle,
                                    palette,
                                  ),
                                ),
                              ),
                              ExpansionTile(
                                dense: true,
                                visualDensity: VisualDensity.compact,
                                tilePadding: EdgeInsets.zero,
                                childrenPadding: const EdgeInsets.only(
                                  bottom: 8,
                                ),
                                expandedCrossAxisAlignment:
                                    CrossAxisAlignment.start,
                                title: Text(l10n.approvalBeforeAfter),
                                children: [
                                  SelectableText(
                                    l10n.approvalBefore(file.beforeText),
                                    style: monoStyle,
                                  ),
                                  const SizedBox(height: 8),
                                  SelectableText(
                                    l10n.approvalAfter(file.afterText),
                                    style: monoStyle,
                                  ),
                                ],
                              ),
                            ] else if (xtool != null) ...[
                              Container(
                                key: const Key('xtoolApprovalPreview'),
                                width: double.infinity,
                                padding: const EdgeInsets.all(12),
                                decoration: BoxDecoration(
                                  color: palette.background,
                                  borderRadius: BorderRadius.circular(8),
                                  border: Border.all(color: palette.border),
                                ),
                                child: Column(
                                  crossAxisAlignment: CrossAxisAlignment.start,
                                  children: [
                                    Wrap(
                                      spacing: 8,
                                      runSpacing: 6,
                                      children: [
                                        _PreviewChip(
                                          label: 'Runtime: ${xtool.runtime}',
                                          color: palette.cyan,
                                        ),
                                        _PreviewChip(
                                          label: 'Timeout: ${xtool.timeoutMs} ms',
                                          color: palette.violet,
                                        ),
                                        _PreviewChip(
                                          label:
                                              'Output cap: ${xtool.maxOutputBytes} B',
                                          color: palette.violet,
                                        ),
                                        if (xtool.networkDisabled)
                                          _PreviewChip(
                                            label: 'No network',
                                            color: palette.success,
                                          )
                                        else
                                          _PreviewChip(
                                            label: 'Shared container network',
                                            color: palette.warning,
                                          ),
                                        if (xtool.ephemeralWorkspace)
                                          _PreviewChip(
                                            label:
                                                (xtool.sandboxMode ==
                                                        'container' ||
                                                    xtool.networkDisabled)
                                                ? l10n.xtoolSandboxContainerChip
                                                : l10n
                                                      .xtoolSandboxSubprocessChip,
                                            color:
                                                (xtool.sandboxMode ==
                                                        'container' ||
                                                    xtool.networkDisabled)
                                                ? palette.success
                                                : palette.warning,
                                          ),
                                        _PreviewChip(
                                          label: xtool.declaredEnv.isEmpty
                                              ? 'Scrubbed env (F7)'
                                              : 'Env: ${xtool.declaredEnv.join(", ")}',
                                          color: palette.textMuted,
                                        ),
                                      ],
                                    ),
                                    const SizedBox(height: 8),
                                    SelectableText(
                                      'Source SHA-256: ${xtool.sourceSha256}',
                                      style: monoStyle.copyWith(
                                        fontSize: 11.5,
                                        color: palette.textMuted,
                                      ),
                                    ),
                                    if (xtool.declaredInputsJson.isNotEmpty) ...[
                                      const SizedBox(height: 8),
                                      Text(
                                        'Declared inputs',
                                        style: Theme.of(
                                          context,
                                        ).textTheme.labelSmall,
                                      ),
                                      const SizedBox(height: 4),
                                      SelectableText(
                                        xtool.declaredInputsJson,
                                        style: monoStyle,
                                      ),
                                    ],
                                  ],
                                ),
                              ),
                            ] else if (details.argumentsJson.isNotEmpty)
                              Container(
                                width: double.infinity,
                                padding: const EdgeInsets.all(12),
                                decoration: BoxDecoration(
                                  color: palette.background,
                                  borderRadius: BorderRadius.circular(8),
                                  border: Border.all(color: palette.border),
                                ),
                                child: SelectableText(
                                  details.argumentsJson,
                                  style: monoStyle,
                                ),
                              ),
                            ExpansionTile(
                              dense: true,
                              visualDensity: VisualDensity.compact,
                              tilePadding: EdgeInsets.zero,
                              childrenPadding: const EdgeInsets.only(bottom: 8),
                              expandedCrossAxisAlignment:
                                  CrossAxisAlignment.start,
                              title: Text(l10n.approvalBinding),
                              children: [
                                SelectableText(
                                  l10n.approvalArgumentsHash(details.argsHash),
                                  style: monoStyle.copyWith(
                                    fontSize: 11.5,
                                    color: palette.textMuted,
                                  ),
                                ),
                                SelectableText(
                                  l10n.approvalPreviewHash(details.previewHash),
                                  style: monoStyle.copyWith(
                                    fontSize: 11.5,
                                    color: palette.textMuted,
                                  ),
                                ),
                                if (file != null) ...[
                                  SelectableText(
                                    l10n.approvalBeforeHash(file.beforeHash),
                                    style: monoStyle.copyWith(
                                      fontSize: 11.5,
                                      color: palette.textMuted,
                                    ),
                                  ),
                                  SelectableText(
                                    l10n.approvalAfterHash(file.afterHash),
                                    style: monoStyle.copyWith(
                                      fontSize: 11.5,
                                      color: palette.textMuted,
                                    ),
                                  ),
                                ],
                              ],
                            ),
                          ],
                        ],
                      ],
                    ),
                  ),
                ),
              ),
              const SizedBox(height: 12),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: [
                  FilledButton.icon(
                    onPressed: canApprove
                        ? () {
                            if (!_expired &&
                                details.canApproveAt(DateTime.now())) {
                              widget.onApprove(details);
                            }
                          }
                        : null,
                    icon: const Icon(Icons.check, size: 18),
                    label: Text(l10n.approvalApprove),
                  ),
                  OutlinedButton.icon(
                    onPressed:
                        widget.busy || (details != null && !details.canDeny)
                        ? null
                        : widget.onDeny,
                    icon: const Icon(Icons.close, size: 18),
                    label: Text(l10n.approvalDeny),
                  ),
                  if (!_loading &&
                      widget.loadDetails != null &&
                      (details == null || details.status == 'pending'))
                    TextButton(
                      onPressed: widget.busy ? null : () => _load(true),
                      child: Text(
                        details?.previewState == ApprovalPreviewState.stale
                            ? l10n.approvalRefresh
                            : l10n.approvalRetry,
                      ),
                    ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }

  @override
  void dispose() {
    _readVersion++;
    _expiryTimer?.cancel();
    super.dispose();
  }
}

class _PreviewChip extends StatelessWidget {
  const _PreviewChip({required this.label, required this.color});

  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(999),
        border: Border.all(color: color.withValues(alpha: 0.45)),
      ),
      child: Text(
        label,
        style: TextStyle(
          fontSize: 11.5,
          fontWeight: FontWeight.w600,
          color: color,
        ),
      ),
    );
  }
}
