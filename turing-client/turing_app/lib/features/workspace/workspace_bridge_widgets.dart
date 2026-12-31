import 'dart:convert';

import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../l10n/generated/app_localizations.dart';

const TextStyle workspaceMonoStyle = TextStyle(
  fontFamily: 'Menlo',
  fontFamilyFallback: ['monospace'],
  fontSize: 12,
);

const List<FontFeature> workspaceTabularFigures = [
  FontFeature.tabularFigures(),
];

const int maxInboundAllowedSessions = 64;
const int maxInboundAllowedSessionIdBytes = 256;
const int maxInboundAllowedTools = 64;
const int maxInboundToolNameBytes = 256;

/// Remote-egress and recursive pseudo-servers that backend inbound bridges
/// refuse fail-closed in `NormalizeInboundAllowedTools`.
const Set<String> forbiddenInboundToolServers = {
  'integrations',
  'web',
  'webhooks',
  'a2a',
  'team',
};

bool hasForbiddenControlRune(String value) {
  for (final rune in value.runes) {
    if (rune < 0x20 ||
        (rune >= 0x7F && rune <= 0x9F) ||
        rune == 0x2028 ||
        rune == 0x2029) {
      return true;
    }
  }
  return false;
}

bool hasForbiddenControlOrSpace(String value) {
  for (final rune in value.runes) {
    if (rune <= 0x20 ||
        (rune >= 0x7F && rune <= 0x9F) ||
        rune == 0x2028 ||
        rune == 0x2029) {
      return true;
    }
  }
  return false;
}

({List<String>? sessionIds, String? error}) parseInboundAllowedSessionIds(
  String raw, {
  required String tooLongError,
  required String tooManyError,
}) {
  final seen = <String>{};
  final parsed = <String>[];
  for (final token in raw.split(RegExp(r'[\s,]+'))) {
    final trimmed = token.trim();
    if (trimmed.isEmpty) continue;
    if (utf8.encode(trimmed).length > maxInboundAllowedSessionIdBytes) {
      return (sessionIds: null, error: tooLongError);
    }
    if (seen.add(trimmed)) {
      parsed.add(trimmed);
    }
  }
  if (parsed.length > maxInboundAllowedSessions) {
    return (sessionIds: null, error: tooManyError);
  }
  return (sessionIds: parsed, error: null);
}

({int? value, String? error}) parseBoundedIntField(
  String raw, {
  required int min,
  required int max,
  required String invalidError,
}) {
  final trimmed = raw.trim();
  if (trimmed.isEmpty) {
    return (value: 0, error: null);
  }
  final parsed = int.tryParse(trimmed);
  if (parsed == null || parsed < min || parsed > max) {
    return (value: null, error: invalidError);
  }
  return (value: parsed, error: null);
}

String formatWorkspaceInt(int value) {
  final negative = value < 0;
  final digits = value.abs().toString();
  final buffer = StringBuffer();
  for (var index = 0; index < digits.length; index++) {
    if (index > 0 && (digits.length - index) % 3 == 0) {
      buffer.write(',');
    }
    buffer.write(digits[index]);
  }
  return negative ? '-$buffer' : buffer.toString();
}

({List<String>? tools, String? error}) parseInboundAllowedTools(
  String raw,
  AppLocalizations l10n,
) {
  final seen = <String>{};
  final parsed = <String>[];
  for (final token in raw.split(RegExp(r'[\s,]+'))) {
    final trimmed = token.trim();
    if (trimmed.isEmpty) continue;
    if (utf8.encode(trimmed).length > maxInboundToolNameBytes ||
        hasForbiddenControlOrSpace(trimmed)) {
      return (tools: null, error: l10n.inboundMcpAllowedToolInvalidError);
    }
    final slash = trimmed.indexOf('/');
    if (slash <= 0 ||
        slash == trimmed.length - 1 ||
        trimmed.indexOf('/', slash + 1) >= 0) {
      return (tools: null, error: l10n.inboundMcpAllowedToolInvalidError);
    }
    final server = trimmed.substring(0, slash);
    if (forbiddenInboundToolServers.contains(server.toLowerCase())) {
      return (
        tools: null,
        error: l10n.inboundMcpAllowedToolForbiddenServerError(server),
      );
    }
    if (seen.add(trimmed)) {
      parsed.add(trimmed);
    }
  }
  if (parsed.length > maxInboundAllowedTools) {
    return (tools: null, error: l10n.inboundMcpAllowedToolsTooManyError);
  }
  return (tools: parsed, error: null);
}

String formatWorkspaceUtc(AppLocalizations l10n, DateTime timestamp) {
  final utc = timestamp.toUtc();
  final date =
      '${utc.year.toString().padLeft(4, '0')}-'
      '${utc.month.toString().padLeft(2, '0')}-'
      '${utc.day.toString().padLeft(2, '0')}';
  final time =
      '${utc.hour.toString().padLeft(2, '0')}:'
      '${utc.minute.toString().padLeft(2, '0')}:'
      '${utc.second.toString().padLeft(2, '0')}';
  return l10n.auditTimestampUtc(date, time);
}

class WorkspaceTagChip extends StatelessWidget {
  const WorkspaceTagChip({
    super.key,
    required this.label,
    required this.color,
    this.monospace = false,
  });

  final String label;
  final Color color;
  final bool monospace;

  @override
  Widget build(BuildContext context) {
    final resolved = AppColors.of(context).resolveSemantic(color);
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 4),
      decoration: BoxDecoration(
        color: resolved.withValues(alpha: 0.13),
        borderRadius: BorderRadius.circular(20),
      ),
      child: Text(
        label,
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
        style: TextStyle(
          fontSize: 11.5,
          fontWeight: FontWeight.w600,
          fontFamily: monospace ? 'Menlo' : null,
          fontFamilyFallback: monospace ? const ['monospace'] : null,
          color: resolved,
        ),
      ),
    );
  }
}

/// Shared tinted warning callout used inside bridge dialogs (unknown scopes,
/// one-time token warnings, OAuth replacement disclosures).
class WorkspaceWarningCallout extends StatelessWidget {
  const WorkspaceWarningCallout({
    super.key,
    required this.message,
    this.compact = false,
  });

  final String message;
  final bool compact;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return Container(
      padding: EdgeInsets.all(compact ? 10 : 12),
      decoration: BoxDecoration(
        color: Color.alphaBlend(
          palette.warning.withValues(alpha: palette.isDark ? 0.08 : 0.06),
          palette.raised,
        ),
        borderRadius: BorderRadius.circular(compact ? 8 : 10),
        border: Border.all(color: palette.warning.withValues(alpha: 0.36)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(
            Icons.warning_amber_outlined,
            size: compact ? 16 : 18,
            color: palette.warning,
          ),
          SizedBox(width: compact ? 8 : 10),
          Expanded(
            child: Text(
              message,
              style: TextStyle(
                fontSize: compact ? 12 : 12.5,
                height: 1.45,
                color: palette.text,
              ),
            ),
          ),
        ],
      ),
    );
  }
}
