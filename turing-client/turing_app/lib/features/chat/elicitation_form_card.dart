import 'dart:io' show Platform, Process, ProcessException;

import 'package:flutter/services.dart';
import 'package:grpc/grpc.dart' show GrpcError, StatusCode;
import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../l10n/generated/app_localizations.dart';
import '../../models/mcp_elicitation.dart';
import '../../networking/api_client.dart';

/// User-answered form or opt-in URL-mode widget for an MCP 2026-07-28
/// `input_required` elicitation request (MCPP-007).
///
/// Safety and UX boundaries:
/// - Renders untrusted server prompt messages, titles, and descriptions strictly
///   as plain [Text].
/// - Always presents an explicit destination disclosure naming the MCP server
///   and endpoint host (and verified `targetHost` for URL mode), and requires
///   explicit owner acknowledgment before enabling submission/continuation.
/// - For URL-mode requests, displays a prominent external-link security warning,
///   exact verified destination host, selectable/copyable HTTPS URL, and an
///   explicit "Open in browser" button — NEVER opening any URL automatically.
/// - Validates all bounded primitive field types (string, integer, number,
///   boolean, single-select enum, multi-select enum) before invoking [onSubmit].
class ElicitationFormCard extends StatefulWidget {
  const ElicitationFormCard({
    super.key,
    required this.request,
    required this.onSubmit,
    required this.onDecline,
    this.onOpenUrl,
    this.busy = false,
    this.embedded = false,
  });

  final McpElicitationRequest request;
  final Future<void> Function(
    Map<String, Map<String, dynamic>> answers,
    bool egressAcknowledged,
  )
  onSubmit;
  final Future<void> Function() onDecline;

  /// Optional external browser launcher override (used by tests; production
  /// defaults to launching verified HTTPS URLs via the desktop OS handler
  /// strictly inside the explicit "Open in browser" button tap handler).
  final Future<bool> Function(String url)? onOpenUrl;
  final bool busy;
  final bool embedded;

  @override
  State<ElicitationFormCard> createState() => _ElicitationFormCardState();
}

class _ElicitationFormCardState extends State<ElicitationFormCard>
    with AutomaticKeepAliveClientMixin {
  final _formKey = GlobalKey<FormState>();
  final Map<String, TextEditingController> _textControllers = {};
  final Map<String, bool> _boolValues = {};
  final Map<String, String?> _enumValues = {};
  final Map<String, Set<String>> _multiEnumValues = {};
  final Map<String, String?> _multiEnumErrors = {};

  bool _egressAcknowledged = false;
  bool _submitting = false;
  bool _declining = false;
  bool _openingUrl = false;
  bool _urlCopied = false;
  String? _urlActionError;
  String? _submitError;

  @override
  bool get wantKeepAlive => widget.request.isPending;

  @override
  void initState() {
    super.initState();
    _initFields();
  }

  @override
  void didUpdateWidget(covariant ElicitationFormCard oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.request.elicitationId != widget.request.elicitationId) {
      _disposeControllers();
      _boolValues.clear();
      _enumValues.clear();
      _multiEnumValues.clear();
      _multiEnumErrors.clear();
      _egressAcknowledged = false;
      _urlCopied = false;
      _urlActionError = null;
      _submitError = null;
      _initFields();
    }
  }

  @override
  void dispose() {
    _disposeControllers();
    super.dispose();
  }

  void _disposeControllers() {
    for (final controller in _textControllers.values) {
      controller.dispose();
    }
    _textControllers.clear();
  }

  String _fieldKey(String requestKey, String fieldName) =>
      '$requestKey\u0000$fieldName';

  void _initFields() {
    for (final prompt in widget.request.prompts) {
      for (final field in prompt.fields) {
        final key = _fieldKey(prompt.requestKey, field.name);
        switch (field.type) {
          case McpElicitationFieldType.string:
          case McpElicitationFieldType.integer:
          case McpElicitationFieldType.number:
            final def = field.defaultValue;
            final initial = switch (def) {
              null => '',
              final num n when field.type == McpElicitationFieldType.integer =>
                n.toInt().toString(),
              _ => def.toString(),
            };
            _textControllers[key] = TextEditingController(text: initial);
          case McpElicitationFieldType.boolean:
            _boolValues[key] = field.defaultValue is bool
                ? field.defaultValue as bool
                : false;
          case McpElicitationFieldType.singleEnum:
            final def = field.defaultValue;
            final valid =
                def is String &&
                field.enumOptions.any((opt) => opt.value == def);
            _enumValues[key] = valid ? def : null;
          case McpElicitationFieldType.multiEnum:
            final selected = <String>{};
            if (field.defaultValue is List) {
              for (final item in field.defaultValue as List) {
                if (item is String &&
                    field.enumOptions.any((opt) => opt.value == item)) {
                  selected.add(item);
                }
              }
            }
            _multiEnumValues[key] = selected;
          case McpElicitationFieldType.unknown:
            break;
        }
      }
    }
  }

  bool _validateMultiEnums(AppLocalizations l10n) {
    var ok = true;
    for (final prompt in widget.request.prompts) {
      for (final field in prompt.fields) {
        if (field.type != McpElicitationFieldType.multiEnum) continue;
        final key = _fieldKey(prompt.requestKey, field.name);
        final selected = _multiEnumValues[key] ?? const <String>{};
        String? error;
        if (field.required && selected.isEmpty && field.minItems == null) {
          error = l10n.elicitationFieldRequired;
        } else if ((field.required || selected.isNotEmpty) &&
            field.minItems != null &&
            selected.length < field.minItems!) {
          error = l10n.elicitationFieldMinItems(field.minItems!);
        } else if (field.maxItems != null &&
            selected.length > field.maxItems!) {
          error = l10n.elicitationFieldMaxItems(field.maxItems!);
        }
        _multiEnumErrors[key] = error;
        if (error != null) ok = false;
      }
    }
    return ok;
  }

  Map<String, Map<String, dynamic>> _collectAnswers() {
    final answers = <String, Map<String, dynamic>>{};
    for (final prompt in widget.request.prompts) {
      final content = <String, dynamic>{};
      for (final field in prompt.fields) {
        final key = _fieldKey(prompt.requestKey, field.name);
        switch (field.type) {
          case McpElicitationFieldType.string:
            final text = _textControllers[key]?.text ?? '';
            if (text.isNotEmpty || field.required) {
              content[field.name] = text;
            }
          case McpElicitationFieldType.integer:
            final text = (_textControllers[key]?.text ?? '').trim();
            if (text.isNotEmpty) {
              content[field.name] = int.parse(text);
            }
          case McpElicitationFieldType.number:
            final text = (_textControllers[key]?.text ?? '').trim();
            if (text.isNotEmpty) {
              content[field.name] = double.parse(text);
            }
          case McpElicitationFieldType.boolean:
            content[field.name] = _boolValues[key] ?? false;
          case McpElicitationFieldType.singleEnum:
            final val = _enumValues[key];
            if (val != null && val.isNotEmpty) {
              content[field.name] = val;
            }
          case McpElicitationFieldType.multiEnum:
            final selected = _multiEnumValues[key] ?? const <String>{};
            if (selected.isNotEmpty || field.required) {
              // Preserve schema option ordering deterministically.
              content[field.name] = [
                for (final opt in field.enumOptions)
                  if (selected.contains(opt.value)) opt.value,
              ];
            }
          case McpElicitationFieldType.unknown:
            break;
        }
      }
      answers[prompt.requestKey] = content;
    }
    return answers;
  }

  String _formatActionError(Exception error, String genericFallback) {
    final explained = switch (error) {
      TuringApiException(:final code, :final message)
          when code == 'failed_precondition' ||
              code == 'not_found' ||
              code == 'invalid_argument' =>
        message,
      GrpcError(:final code, :final message)
          when code == StatusCode.failedPrecondition ||
              code == StatusCode.notFound ||
              code == StatusCode.invalidArgument =>
        message,
      _ => null,
    };
    return explained == null || explained.isEmpty
        ? genericFallback
        : explained;
  }

  static bool get supportsBrowserLaunch =>
      Platform.isMacOS || Platform.isLinux || Platform.isWindows;

  static bool _isVerifiedHttpsUrl(String rawUrl) {
    if (rawUrl.isEmpty || rawUrl.length > 2048 || rawUrl.contains('#')) {
      return false;
    }
    final parsed = Uri.tryParse(rawUrl);
    if (parsed == null) return false;
    return parsed.scheme == 'https' &&
        parsed.host.isNotEmpty &&
        parsed.userInfo.isEmpty &&
        !parsed.hasFragment;
  }

  static Future<bool> _launchExternalHttpsUrl(String rawUrl) async {
    if (!_isVerifiedHttpsUrl(rawUrl)) return false;
    try {
      final result = switch (true) {
        _ when Platform.isMacOS => await Process.run('open', [rawUrl]),
        _ when Platform.isLinux => await Process.run('xdg-open', [rawUrl]),
        _ when Platform.isWindows => await Process.run('rundll32.exe', [
          'url.dll,FileProtocolHandler',
          rawUrl,
        ]),
        _ => null,
      };
      return result != null && result.exitCode == 0;
    } on ProcessException {
      return false;
    } on UnsupportedError {
      return false;
    }
  }

  Future<void> _handleOpenUrl(AppLocalizations l10n) async {
    final url = widget.request.targetUrl;
    if (_openingUrl || !_isVerifiedHttpsUrl(url)) return;
    setState(() {
      _openingUrl = true;
      _urlActionError = null;
    });
    try {
      final opener = widget.onOpenUrl ?? _launchExternalHttpsUrl;
      final launched = await opener(url);
      if (mounted && !launched) {
        setState(() => _urlActionError = l10n.elicitationUrlOpenFailedError);
      }
    } finally {
      if (mounted) {
        setState(() => _openingUrl = false);
      }
    }
  }

  Future<void> _handleCopyUrl() async {
    final url = widget.request.targetUrl;
    if (url.isEmpty) return;
    await Clipboard.setData(ClipboardData(text: url));
    if (mounted) {
      setState(() {
        _urlCopied = true;
        _urlActionError = null;
      });
    }
  }

  Future<void> _handleSubmit(AppLocalizations l10n) async {
    if (_submitting || _declining || widget.busy || !_egressAcknowledged) {
      return;
    }
    final isUrlMode = widget.request.isUrlMode;
    if (!isUrlMode) {
      final formValid = _formKey.currentState?.validate() ?? false;
      final multiValid = _validateMultiEnums(l10n);
      setState(() => _submitError = null);
      if (!formValid || !multiValid) return;
    } else {
      setState(() => _submitError = null);
    }

    setState(() => _submitting = true);
    try {
      await widget.onSubmit(
        isUrlMode ? const {} : _collectAnswers(),
        _egressAcknowledged,
      );
    } on Exception catch (error) {
      if (mounted) {
        setState(
          () => _submitError = _formatActionError(
            error,
            isUrlMode
                ? l10n.elicitationUrlSubmitGenericError
                : l10n.elicitationSubmitGenericError,
          ),
        );
      }
    } finally {
      if (mounted) {
        setState(() => _submitting = false);
      }
    }
  }

  Future<void> _handleDecline(AppLocalizations l10n) async {
    if (_submitting || _declining || widget.busy) return;
    setState(() {
      _declining = true;
      _submitError = null;
    });
    try {
      await widget.onDecline();
    } on Exception catch (error) {
      if (mounted) {
        setState(
          () => _submitError = _formatActionError(
            error,
            l10n.elicitationDeclineGenericError,
          ),
        );
      }
    } finally {
      if (mounted) {
        setState(() => _declining = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    super.build(context);
    final l10n = AppLocalizations.of(context);
    final theme = Theme.of(context);
    final palette = AppColors.of(context);
    final req = widget.request;
    final host = req.endpointHost.isNotEmpty
        ? req.endpointHost
        : (req.endpoint.isNotEmpty ? req.endpoint : 'configured endpoint');
    final isBusy = widget.busy || _submitting || _declining;

    final Widget cardContent = req.isUrlMode
        ? _buildUrlModeBody(context, l10n, theme, palette, req, host, isBusy)
        : _buildFormModeBody(context, l10n, theme, palette, req, host, isBusy);

    if (widget.embedded) {
      return Material(
        color: palette.background,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(10),
          side: BorderSide(color: palette.warning.withValues(alpha: 0.40)),
        ),
        child: Padding(padding: const EdgeInsets.all(12), child: cardContent),
      );
    }

    return Card(
      color: palette.surface,
      margin: const EdgeInsets.fromLTRB(12, 8, 12, 4),
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(12),
        side: BorderSide(color: palette.warning.withValues(alpha: 0.50)),
      ),
      child: Padding(padding: const EdgeInsets.all(14), child: cardContent),
    );
  }

  Widget _buildUrlModeBody(
    BuildContext context,
    AppLocalizations l10n,
    ThemeData theme,
    AppPalette palette,
    McpElicitationRequest req,
    String mcpHost,
    bool isBusy,
  ) {
    final targetHost = req.targetHost.isNotEmpty ? req.targetHost : 'unknown';
    final showOpenButton =
        widget.onOpenUrl != null || _ElicitationFormCardState.supportsBrowserLaunch;
    final canOpenUrl =
        !isBusy && !_openingUrl && _isVerifiedHttpsUrl(req.targetUrl);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Icon(Icons.open_in_new, size: 18, color: palette.warning),
            const SizedBox(width: 8),
            Expanded(
              child: Text(
                l10n.elicitationUrlCardTitle(req.toolLabel),
                style: theme.textTheme.titleSmall?.copyWith(
                  color: palette.text,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ),
            const SizedBox(width: 8),
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
              decoration: BoxDecoration(
                color: palette.warning.withValues(alpha: 0.14),
                borderRadius: BorderRadius.circular(12),
              ),
              child: Text(
                l10n.elicitationRoundBadge(req.roundNumber, req.maxRounds),
                style: TextStyle(
                  fontSize: 11,
                  fontWeight: FontWeight.w600,
                  color: palette.warning,
                ),
              ),
            ),
          ],
        ),
        const SizedBox(height: 10),
        // Prominent external-browser security warning naming exact verified host.
        Container(
          key: const ValueKey('elicitation-url-warning-banner'),
          width: double.infinity,
          padding: const EdgeInsets.all(10),
          decoration: BoxDecoration(
            color: palette.warning.withValues(alpha: 0.12),
            borderRadius: BorderRadius.circular(8),
            border: Border.all(
              color: palette.warning.withValues(alpha: 0.50),
            ),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Icon(
                    Icons.security_outlined,
                    size: 16,
                    color: palette.warning,
                  ),
                  const SizedBox(width: 6),
                  Expanded(
                    child: Text(
                      l10n.elicitationUrlWarningHeading,
                      style: theme.textTheme.labelMedium?.copyWith(
                        color: palette.warning,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 4),
              Text(
                l10n.elicitationUrlWarningDetail(req.serverName, mcpHost),
                style: theme.textTheme.bodySmall?.copyWith(
                  color: palette.text,
                ),
              ),
              const SizedBox(height: 8),
              Wrap(
                spacing: 6,
                runSpacing: 4,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  Text(
                    '${l10n.elicitationUrlVerifiedHostLabel}:',
                    style: theme.textTheme.labelSmall?.copyWith(
                      color: palette.textMuted,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  Container(
                    key: const ValueKey('elicitation-url-target-host'),
                    padding: const EdgeInsets.symmetric(
                      horizontal: 8,
                      vertical: 3,
                    ),
                    decoration: BoxDecoration(
                      color: palette.background,
                      borderRadius: BorderRadius.circular(6),
                      border: Border.all(
                        color: palette.warning.withValues(alpha: 0.55),
                      ),
                    ),
                    child: SelectableText(
                      targetHost,
                      style: theme.textTheme.labelMedium?.copyWith(
                        color: palette.text,
                        fontFamily: 'monospace',
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                  ),
                ],
              ),
              if (req.disclosureSummary.isNotEmpty) ...[
                const SizedBox(height: 6),
                Text(
                  req.disclosureSummary,
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: palette.textMuted,
                  ),
                ),
              ],
              if (req.expiresAt.isNotEmpty) ...[
                const SizedBox(height: 3),
                Text(
                  l10n.elicitationExpiresAt(req.expiresAt),
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: palette.textMuted,
                  ),
                ),
              ],
            ],
          ),
        ),
        const SizedBox(height: 12),
        for (final prompt in req.prompts) ...[
          Text(
            prompt.message,
            style: theme.textTheme.bodyMedium?.copyWith(
              color: palette.text,
              fontWeight: FontWeight.w500,
            ),
          ),
          const SizedBox(height: 8),
        ],
        if (req.targetUrl.isNotEmpty) ...[
          Container(
            key: const ValueKey('elicitation-url-box'),
            width: double.infinity,
            padding: const EdgeInsets.all(10),
            decoration: BoxDecoration(
              color: palette.background,
              borderRadius: BorderRadius.circular(8),
              border: Border.all(color: palette.border),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  l10n.elicitationUrlAddressLabel,
                  style: theme.textTheme.labelSmall?.copyWith(
                    color: palette.textMuted,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                const SizedBox(height: 4),
                SelectableText(
                  req.targetUrl,
                  key: const ValueKey('elicitation-target-url-text'),
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: palette.text,
                    fontFamily: 'monospace',
                  ),
                ),
                const SizedBox(height: 8),
                Wrap(
                  spacing: 8,
                  runSpacing: 8,
                  children: [
                    if (showOpenButton)
                      FilledButton.tonalIcon(
                        key: const ValueKey('elicitation-open-url-button'),
                        onPressed: canOpenUrl
                            ? () => _handleOpenUrl(l10n)
                            : null,
                        icon: const Icon(Icons.open_in_browser, size: 16),
                        label: Text(l10n.elicitationUrlOpenInBrowserAction),
                      ),
                    OutlinedButton.icon(
                      key: const ValueKey('elicitation-copy-url-button'),
                      onPressed: isBusy ? null : _handleCopyUrl,
                      icon: const Icon(Icons.copy_outlined, size: 16),
                      label: Text(l10n.elicitationUrlCopyAction),
                    ),
                  ],
                ),
                if (_urlCopied) ...[
                  const SizedBox(height: 6),
                  Text(
                    l10n.elicitationUrlCopiedNotice,
                    style: theme.textTheme.bodySmall?.copyWith(
                      color: palette.success,
                    ),
                  ),
                ],
                if (_urlActionError != null) ...[
                  const SizedBox(height: 6),
                  Text(
                    _urlActionError!,
                    style: theme.textTheme.bodySmall?.copyWith(
                      color: palette.danger,
                    ),
                  ),
                ],
              ],
            ),
          ),
          const SizedBox(height: 10),
        ],
        CheckboxListTile(
          key: const ValueKey('elicitation-egress-ack-checkbox'),
          contentPadding: EdgeInsets.zero,
          controlAffinity: ListTileControlAffinity.leading,
          dense: true,
          value: _egressAcknowledged,
          onChanged: isBusy
              ? null
              : (checked) => setState(() {
                  _egressAcknowledged = checked ?? false;
                }),
          title: Text(
            l10n.elicitationUrlAcknowledge(targetHost, req.serverName),
            style: theme.textTheme.bodySmall?.copyWith(color: palette.text),
          ),
        ),
        if (_submitError != null) ...[
          const SizedBox(height: 6),
          Text(
            _submitError!,
            style: theme.textTheme.bodySmall?.copyWith(color: palette.danger),
          ),
        ],
        const SizedBox(height: 8),
        Wrap(
          spacing: 8,
          runSpacing: 8,
          children: [
            FilledButton(
              key: const ValueKey('elicitation-submit-button'),
              onPressed: isBusy || !_egressAcknowledged
                  ? null
                  : () => _handleSubmit(l10n),
              child: Text(
                _submitting
                    ? l10n.elicitationUrlConfirmingAction
                    : l10n.elicitationUrlConfirmAction,
              ),
            ),
            OutlinedButton(
              key: const ValueKey('elicitation-decline-button'),
              onPressed: isBusy ? null : () => _handleDecline(l10n),
              child: Text(
                _declining
                    ? l10n.elicitationDecliningAction
                    : l10n.elicitationDeclineAction,
              ),
            ),
          ],
        ),
      ],
    );
  }

  Widget _buildFormModeBody(
    BuildContext context,
    AppLocalizations l10n,
    ThemeData theme,
    AppPalette palette,
    McpElicitationRequest req,
    String host,
    bool isBusy,
  ) {
    return Form(
      key: _formKey,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Icon(Icons.edit_note_outlined, size: 18, color: palette.warning),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  l10n.elicitationCardTitle(req.toolLabel),
                  style: theme.textTheme.titleSmall?.copyWith(
                    color: palette.text,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
              const SizedBox(width: 8),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
                decoration: BoxDecoration(
                  color: palette.warning.withValues(alpha: 0.14),
                  borderRadius: BorderRadius.circular(12),
                ),
                child: Text(
                  l10n.elicitationRoundBadge(req.roundNumber, req.maxRounds),
                  style: TextStyle(
                    fontSize: 11,
                    fontWeight: FontWeight.w600,
                    color: palette.warning,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 10),
          // Explicit destination egress disclosure banner.
          Container(
            key: const ValueKey('elicitation-disclosure-banner'),
            width: double.infinity,
            padding: const EdgeInsets.all(10),
            decoration: BoxDecoration(
              color: palette.warning.withValues(alpha: 0.10),
              borderRadius: BorderRadius.circular(8),
              border: Border.all(
                color: palette.warning.withValues(alpha: 0.40),
              ),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    Icon(
                      Icons.cloud_upload_outlined,
                      size: 15,
                      color: palette.warning,
                    ),
                    const SizedBox(width: 6),
                    Text(
                      l10n.elicitationDisclosureHeading,
                      style: theme.textTheme.labelMedium?.copyWith(
                        color: palette.warning,
                        fontWeight: FontWeight.w700,
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 4),
                Text(
                  l10n.elicitationDisclosureDestination(req.serverName, host),
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: palette.text,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                if (req.disclosureSummary.isNotEmpty) ...[
                  const SizedBox(height: 3),
                  Text(
                    req.disclosureSummary,
                    style: theme.textTheme.bodySmall?.copyWith(
                      color: palette.textMuted,
                    ),
                  ),
                ],
                if (req.expiresAt.isNotEmpty) ...[
                  const SizedBox(height: 3),
                  Text(
                    l10n.elicitationExpiresAt(req.expiresAt),
                    style: theme.textTheme.bodySmall?.copyWith(
                      color: palette.textMuted,
                    ),
                  ),
                ],
              ],
            ),
          ),
          const SizedBox(height: 12),
          for (final prompt in req.prompts) ...[
            Text(
              prompt.message,
              style: theme.textTheme.bodyMedium?.copyWith(
                color: palette.text,
                fontWeight: FontWeight.w500,
              ),
            ),
            const SizedBox(height: 8),
            for (final field in prompt.fields) ...[
              _buildField(context, l10n, palette, prompt.requestKey, field, isBusy),
              const SizedBox(height: 10),
            ],
          ],
          CheckboxListTile(
            key: const ValueKey('elicitation-egress-ack-checkbox'),
            contentPadding: EdgeInsets.zero,
            controlAffinity: ListTileControlAffinity.leading,
            dense: true,
            value: _egressAcknowledged,
            onChanged: isBusy
                ? null
                : (checked) => setState(() {
                    _egressAcknowledged = checked ?? false;
                  }),
            title: Text(
              l10n.elicitationDisclosureAcknowledge(req.serverName, host),
              style: theme.textTheme.bodySmall?.copyWith(color: palette.text),
            ),
          ),
          if (_submitError != null) ...[
            const SizedBox(height: 6),
            Text(
              _submitError!,
              style: theme.textTheme.bodySmall?.copyWith(color: palette.danger),
            ),
          ],
          const SizedBox(height: 8),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              FilledButton(
                key: const ValueKey('elicitation-submit-button'),
                onPressed: isBusy || !_egressAcknowledged
                    ? null
                    : () => _handleSubmit(l10n),
                child: Text(
                  _submitting
                      ? l10n.elicitationSubmittingAction
                      : l10n.elicitationSubmitAction,
                ),
              ),
              OutlinedButton(
                key: const ValueKey('elicitation-decline-button'),
                onPressed: isBusy ? null : () => _handleDecline(l10n),
                child: Text(
                  _declining
                      ? l10n.elicitationDecliningAction
                      : l10n.elicitationDeclineAction,
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }

  Widget _buildField(
    BuildContext context,
    AppLocalizations l10n,
    AppPalette palette,
    String requestKey,
    McpElicitationField field,
    bool disabled,
  ) {
    final key = _fieldKey(requestKey, field.name);
    final label = field.required
        ? '${field.displayLabel} *'
        : field.displayLabel;
    final fieldWidgetKey = ValueKey('elicitation-field-$requestKey-${field.name}');

    switch (field.type) {
      case McpElicitationFieldType.string:
        return TextFormField(
          key: fieldWidgetKey,
          controller: _textControllers[key],
          enabled: !disabled,
          keyboardType: switch (field.format) {
            'email' => TextInputType.emailAddress,
            'uri' => TextInputType.url,
            _ => TextInputType.text,
          },
          decoration: InputDecoration(
            labelText: label,
            helperText: field.description.isNotEmpty ? field.description : null,
            hintText: field.format.isNotEmpty ? field.format : null,
            border: const OutlineInputBorder(),
            isDense: true,
          ),
          validator: (value) {
            final text = value ?? '';
            if (text.isEmpty) {
              return field.required ? l10n.elicitationFieldRequired : null;
            }
            if (field.minLength != null &&
                text.runes.length < field.minLength!) {
              return l10n.elicitationFieldTooShort(field.minLength!);
            }
            if (field.maxLength != null &&
                text.runes.length > field.maxLength!) {
              return l10n.elicitationFieldTooLong(field.maxLength!);
            }
            return _validateStringFormat(l10n, field.format, text);
          },
        );

      case McpElicitationFieldType.integer:
        return TextFormField(
          key: fieldWidgetKey,
          controller: _textControllers[key],
          enabled: !disabled,
          keyboardType: TextInputType.number,
          decoration: InputDecoration(
            labelText: label,
            helperText: field.description.isNotEmpty ? field.description : null,
            border: const OutlineInputBorder(),
            isDense: true,
          ),
          validator: (value) {
            final text = (value ?? '').trim();
            if (text.isEmpty) {
              return field.required ? l10n.elicitationFieldRequired : null;
            }
            final parsed = int.tryParse(text);
            if (parsed == null) return l10n.elicitationFieldInvalidInteger;
            if (field.minimum != null && parsed < field.minimum!) {
              return l10n.elicitationFieldBelowMinimum(
                field.minimum!.toString(),
              );
            }
            if (field.maximum != null && parsed > field.maximum!) {
              return l10n.elicitationFieldAboveMaximum(
                field.maximum!.toString(),
              );
            }
            return null;
          },
        );

      case McpElicitationFieldType.number:
        return TextFormField(
          key: fieldWidgetKey,
          controller: _textControllers[key],
          enabled: !disabled,
          keyboardType: const TextInputType.numberWithOptions(decimal: true),
          decoration: InputDecoration(
            labelText: label,
            helperText: field.description.isNotEmpty ? field.description : null,
            border: const OutlineInputBorder(),
            isDense: true,
          ),
          validator: (value) {
            final text = (value ?? '').trim();
            if (text.isEmpty) {
              return field.required ? l10n.elicitationFieldRequired : null;
            }
            final parsed = double.tryParse(text);
            if (parsed == null || parsed.isNaN || parsed.isInfinite) {
              return l10n.elicitationFieldInvalidNumber;
            }
            if (field.minimum != null && parsed < field.minimum!) {
              return l10n.elicitationFieldBelowMinimum(
                field.minimum!.toString(),
              );
            }
            if (field.maximum != null && parsed > field.maximum!) {
              return l10n.elicitationFieldAboveMaximum(
                field.maximum!.toString(),
              );
            }
            return null;
          },
        );

      case McpElicitationFieldType.boolean:
        return SwitchListTile(
          key: fieldWidgetKey,
          contentPadding: EdgeInsets.zero,
          dense: true,
          title: Text(label),
          subtitle: field.description.isNotEmpty
              ? Text(field.description)
              : null,
          value: _boolValues[key] ?? false,
          onChanged: disabled
              ? null
              : (val) => setState(() => _boolValues[key] = val),
        );

      case McpElicitationFieldType.singleEnum:
        return DropdownButtonFormField<String>(
          key: fieldWidgetKey,
          initialValue: _enumValues[key],
          isExpanded: true,
          decoration: InputDecoration(
            labelText: label,
            helperText: field.description.isNotEmpty ? field.description : null,
            border: const OutlineInputBorder(),
            isDense: true,
          ),
          items: [
            for (final opt in field.enumOptions)
              DropdownMenuItem<String>(
                value: opt.value,
                child: Text(opt.displayLabel),
              ),
          ],
          onChanged: disabled
              ? null
              : (val) => setState(() => _enumValues[key] = val),
          validator: (val) {
            if ((val == null || val.isEmpty) && field.required) {
              return l10n.elicitationFieldRequired;
            }
            return null;
          },
        );

      case McpElicitationFieldType.multiEnum:
        final selected = _multiEnumValues[key] ?? <String>{};
        final errText = _multiEnumErrors[key];
        return Column(
          key: fieldWidgetKey,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              label,
              style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                color: palette.text,
                fontWeight: FontWeight.w500,
              ),
            ),
            if (field.description.isNotEmpty) ...[
              const SizedBox(height: 2),
              Text(
                field.description,
                style: Theme.of(
                  context,
                ).textTheme.bodySmall?.copyWith(color: palette.textMuted),
              ),
            ],
            const SizedBox(height: 6),
            Wrap(
              spacing: 6,
              runSpacing: 6,
              children: [
                for (final opt in field.enumOptions)
                  FilterChip(
                    label: Text(opt.displayLabel),
                    selected: selected.contains(opt.value),
                    onSelected: disabled
                        ? null
                        : (isSelected) => setState(() {
                            if (isSelected) {
                              selected.add(opt.value);
                            } else {
                              selected.remove(opt.value);
                            }
                            _multiEnumErrors[key] = null;
                          }),
                  ),
              ],
            ),
            if (errText != null) ...[
              const SizedBox(height: 4),
              Text(
                errText,
                style: Theme.of(
                  context,
                ).textTheme.bodySmall?.copyWith(color: palette.danger),
              ),
            ],
          ],
        );

      case McpElicitationFieldType.unknown:
        return Text(
          label,
          style: Theme.of(
            context,
          ).textTheme.bodySmall?.copyWith(color: palette.textMuted),
        );
    }
  }

  static final RegExp _emailPattern = RegExp(r'^[^\s@<>]+@[^\s@<>]+\.[^\s@<>]+$');
  static final RegExp _isoDatePattern = RegExp(r'^\d{4}-\d{2}-\d{2}$');

  static String? _validateStringFormat(
    AppLocalizations l10n,
    String format,
    String value,
  ) {
    switch (format) {
      case '':
        return null;
      case 'email':
        return _emailPattern.hasMatch(value)
            ? null
            : l10n.elicitationFieldInvalidEmail;
      case 'uri':
        final parsed = Uri.tryParse(value);
        return parsed != null && parsed.hasScheme
            ? null
            : l10n.elicitationFieldInvalidUri;
      case 'date':
        if (!_isoDatePattern.hasMatch(value)) {
          return l10n.elicitationFieldInvalidDate;
        }
        final parts = value.split('-').map(int.parse).toList();
        final dt = DateTime.utc(parts[0], parts[1], parts[2]);
        final exact =
            dt.year == parts[0] && dt.month == parts[1] && dt.day == parts[2];
        return exact ? null : l10n.elicitationFieldInvalidDate;
      case 'date-time':
        final hasTz =
            value.endsWith('Z') ||
            value.endsWith('z') ||
            RegExp(r'[+-]\d{2}:\d{2}$').hasMatch(value);
        return hasTz && DateTime.tryParse(value) != null
            ? null
            : l10n.elicitationFieldInvalidDateTime;
      default:
        return null;
    }
  }
}
