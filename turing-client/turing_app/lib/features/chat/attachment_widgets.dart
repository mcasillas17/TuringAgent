import 'dart:typed_data';

import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../l10n/generated/app_localizations.dart';
import '../../models/attachment.dart';

/// Strip of staged attachments shown above the composer before sending.
class StagedAttachmentsBar extends StatelessWidget {
  const StagedAttachmentsBar({
    super.key,
    required this.attachments,
    required this.onRemove,
    this.onTranscribe,
    this.transcribingAttachmentId,
    this.sttAvailable = false,
  });

  final List<Attachment> attachments;
  final ValueChanged<Attachment> onRemove;
  final ValueChanged<Attachment>? onTranscribe;
  final String? transcribingAttachmentId;
  final bool sttAvailable;

  @override
  Widget build(BuildContext context) {
    if (attachments.isEmpty) return const SizedBox.shrink();
    final palette = AppColors.of(context);
    return Padding(
      key: const Key('chat-staged-attachments'),
      padding: const EdgeInsets.only(bottom: 6),
      child: Wrap(
        spacing: 6,
        runSpacing: 6,
        children: [
          for (final att in attachments)
            Container(
              key: ValueKey('staged-attachment-${att.attachmentId}'),
              padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
              decoration: BoxDecoration(
                color: palette.surface,
                borderRadius: BorderRadius.circular(8),
                border: Border.all(color: palette.border),
              ),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Icon(_kindIcon(att.kind), size: 15, color: palette.cyan),
                  const SizedBox(width: 6),
                  ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: 180),
                    child: Text(
                      att.displayName,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        fontSize: 12,
                        fontWeight: FontWeight.w600,
                        color: palette.text,
                      ),
                    ),
                  ),
                  const SizedBox(width: 6),
                  Text(
                    formatAttachmentBytes(att.sizeBytes),
                    style: TextStyle(fontSize: 11, color: palette.textMuted),
                  ),
                  if (att.metadataStripped) ...[
                    const SizedBox(width: 6),
                    Text(
                      'EXIF stripped',
                      style: TextStyle(fontSize: 10.5, color: palette.cyan),
                    ),
                  ],
                  if (att.kind == AttachmentKind.audio &&
                      sttAvailable &&
                      onTranscribe != null) ...[
                    const SizedBox(width: 6),
                    if (transcribingAttachmentId == att.attachmentId)
                      SizedBox(
                        width: 12,
                        height: 12,
                        child: CircularProgressIndicator(
                          strokeWidth: 1.5,
                          color: palette.cyan,
                        ),
                      )
                    else
                      InkWell(
                        key: ValueKey(
                          'transcribe-attachment-${att.attachmentId}',
                        ),
                        borderRadius: BorderRadius.circular(4),
                        onTap: () => onTranscribe!(att),
                        child: Padding(
                          padding: const EdgeInsets.symmetric(horizontal: 4),
                          child: Text(
                            att.transcript.isEmpty
                                ? 'Transcribe'
                                : 'Re-transcribe',
                            style: TextStyle(
                              fontSize: 11,
                              fontWeight: FontWeight.w600,
                              color: palette.cyan,
                            ),
                          ),
                        ),
                      ),
                  ],
                  const SizedBox(width: 4),
                  InkWell(
                    key: ValueKey('remove-attachment-${att.attachmentId}'),
                    borderRadius: BorderRadius.circular(4),
                    onTap: () => onRemove(att),
                    child: Icon(
                      Icons.close,
                      size: 14,
                      color: palette.textMuted,
                    ),
                  ),
                ],
              ),
            ),
        ],
      ),
    );
  }
}

/// Safe inline renderer for attachments bound to a persisted user message.
/// Image bytes are loaded on demand via [loadImageBytes] and rendered strictly
/// with [Image.memory] (never executing SVG/HTML or touching host paths).
class MessageAttachmentsView extends StatelessWidget {
  const MessageAttachmentsView({
    super.key,
    required this.attachments,
    this.loadImageBytes,
  });

  final List<AttachmentSummary> attachments;
  final Future<Uint8List?> Function(String attachmentId)? loadImageBytes;

  @override
  Widget build(BuildContext context) {
    if (attachments.isEmpty) return const SizedBox.shrink();
    final palette = AppColors.of(context);
    return Padding(
      padding: const EdgeInsets.only(bottom: 6),
      child: Wrap(
        spacing: 8,
        runSpacing: 6,
        children: [
          for (final att in attachments)
            _MessageAttachmentChip(
              attachment: att,
              palette: palette,
              loadImageBytes: loadImageBytes,
            ),
        ],
      ),
    );
  }
}

class _MessageAttachmentChip extends StatefulWidget {
  const _MessageAttachmentChip({
    required this.attachment,
    required this.palette,
    this.loadImageBytes,
  });

  final AttachmentSummary attachment;
  final AppPalette palette;
  final Future<Uint8List?> Function(String attachmentId)? loadImageBytes;

  @override
  State<_MessageAttachmentChip> createState() => _MessageAttachmentChipState();
}

class _MessageAttachmentChipState extends State<_MessageAttachmentChip> {
  Future<Uint8List?>? _imageFuture;

  @override
  void initState() {
    super.initState();
    _maybeLoadImage();
  }

  @override
  void didUpdateWidget(covariant _MessageAttachmentChip oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.attachment.attachmentId != widget.attachment.attachmentId) {
      _maybeLoadImage();
    }
  }

  void _maybeLoadImage() {
    if (widget.attachment.isImage && widget.loadImageBytes != null) {
      _imageFuture = widget.loadImageBytes!(widget.attachment.attachmentId);
    } else {
      _imageFuture = null;
    }
  }

  @override
  Widget build(BuildContext context) {
    final att = widget.attachment;
    final palette = widget.palette;
    return Container(
      key: ValueKey('message-attachment-${att.attachmentId}'),
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 6),
      decoration: BoxDecoration(
        color: palette.surface.withValues(alpha: 0.85),
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: palette.border),
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (_imageFuture != null)
            FutureBuilder<Uint8List?>(
              future: _imageFuture,
              builder: (context, snapshot) {
                final bytes = snapshot.data;
                if (bytes == null || bytes.isEmpty) {
                  return const SizedBox.shrink();
                }
                return Padding(
                  padding: const EdgeInsets.only(bottom: 6),
                  child: ClipRRect(
                    borderRadius: BorderRadius.circular(6),
                    child: Image.memory(
                      bytes,
                      width: 160,
                      height: 110,
                      fit: BoxFit.cover,
                      errorBuilder: (_, _, _) => const SizedBox.shrink(),
                    ),
                  ),
                );
              },
            ),
          Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Icon(_kindIcon(att.kind), size: 14, color: palette.cyan),
              const SizedBox(width: 5),
              ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 180),
                child: Text(
                  att.displayName,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    fontSize: 12,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
              ),
              const SizedBox(width: 5),
              Text(
                formatAttachmentBytes(att.sizeBytes),
                style: TextStyle(fontSize: 11, color: palette.textMuted),
              ),
              if (att.metadataStripped) ...[
                const SizedBox(width: 5),
                Text(
                  'EXIF stripped',
                  style: TextStyle(fontSize: 10.5, color: palette.cyan),
                ),
              ],
            ],
          ),
          if (att.isAudio && att.transcript.trim().isNotEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 4),
              child: ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 260),
                child: Text(
                  att.transcript,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    fontSize: 11.5,
                    fontStyle: FontStyle.italic,
                    color: palette.textMuted,
                  ),
                ),
              ),
            ),
        ],
      ),
    );
  }
}

/// Compact voice status & cancellation banner shown only while transcribing,
/// speaking, or reporting a local voice status message.
class VoiceActivityBanner extends StatelessWidget {
  const VoiceActivityBanner({
    super.key,
    required this.label,
    required this.busy,
    this.onCancel,
    this.onDismiss,
  });

  final String label;
  final bool busy;
  final VoidCallback? onCancel;
  final VoidCallback? onDismiss;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final l10n = Localizations.of<AppLocalizations>(context, AppLocalizations);
    return Container(
      key: const Key('chat-voice-banner'),
      margin: const EdgeInsets.only(bottom: 6),
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(
          color: busy ? palette.cyan : palette.border,
        ),
      ),
      child: Row(
        children: [
          if (busy) ...[
            SizedBox(
              width: 14,
              height: 14,
              child: CircularProgressIndicator(
                strokeWidth: 2,
                color: palette.cyan,
              ),
            ),
            const SizedBox(width: 8),
          ] else ...[
            Icon(Icons.mic_none_outlined, size: 15, color: palette.textMuted),
            const SizedBox(width: 6),
          ],
          Expanded(
            child: Text(
              label,
              style: TextStyle(fontSize: 12, color: palette.text),
            ),
          ),
          if (busy && onCancel != null)
            TextButton(
              key: const Key('chat-voice-cancel'),
              onPressed: onCancel,
              child: Text(l10n?.voiceStopAction ?? 'Stop voice'),
            )
          else if (!busy && onDismiss != null)
            InkWell(
              key: const Key('chat-voice-dismiss'),
              onTap: onDismiss,
              child: Icon(Icons.close, size: 14, color: palette.textMuted),
            ),
        ],
      ),
    );
  }
}

IconData _kindIcon(AttachmentKind kind) {
  switch (kind) {
    case AttachmentKind.image:
      return Icons.image_outlined;
    case AttachmentKind.audio:
      return Icons.graphic_eq_outlined;
    case AttachmentKind.file:
    case AttachmentKind.unspecified:
      return Icons.description_outlined;
  }
}
