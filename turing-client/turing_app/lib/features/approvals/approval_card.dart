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
    this.busy = false,
    this.requester,
  });

  final String approvalId;
  final String toolName;
  final Future<ApprovalDetails> Function(bool refresh)? loadDetails;
  final ValueChanged<ApprovalDetails> onApprove;
  final VoidCallback onDeny;
  final bool busy;

  /// The specialist asking, such as "📨 Inbox", when the request comes from a
  /// task Turing delegated rather than from Turing itself.
  final String? requester;

  @override
  State<ApprovalCard> createState() => _ApprovalCardState();
}

class _ApprovalCardState extends State<ApprovalCard> {
  ApprovalDetails? _details;
  bool _loading = false;
  bool _failed = false;
  bool _expired = false;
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
        margin: const EdgeInsets.fromLTRB(12, 8, 12, 4),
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
                                child: SelectableText(
                                  file.unifiedDiff,
                                  style: monoStyle,
                                ),
                              ),
                              ExpansionTile(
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
