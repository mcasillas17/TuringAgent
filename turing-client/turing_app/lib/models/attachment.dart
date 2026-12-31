import 'dart:typed_data';

enum AttachmentKind { unspecified, image, audio, file }

enum AttachmentRetention { unspecified, session, ephemeral }

/// Sanitized attachment metadata carried inline on messages (never raw host
/// paths or inline binary bytes).
class AttachmentSummary {
  const AttachmentSummary({
    required this.attachmentId,
    required this.kind,
    required this.mimeType,
    required this.displayName,
    required this.sizeBytes,
    this.sha256 = '',
    this.width = 0,
    this.height = 0,
    this.transcript = '',
    this.metadataStripped = false,
  });

  final String attachmentId;
  final AttachmentKind kind;
  final String mimeType;
  final String displayName;
  final int sizeBytes;
  final String sha256;
  final int width;
  final int height;
  final String transcript;
  final bool metadataStripped;

  bool get isImage => kind == AttachmentKind.image;
  bool get isAudio => kind == AttachmentKind.audio;
  bool get isFile => kind == AttachmentKind.file;
}

class Attachment {
  const Attachment({
    required this.attachmentId,
    required this.sessionId,
    this.messageId = '',
    required this.kind,
    required this.mimeType,
    required this.displayName,
    required this.sizeBytes,
    required this.sha256,
    this.retention = AttachmentRetention.session,
    this.createdAt,
    this.expiresAt,
    this.width = 0,
    this.height = 0,
    this.transcript = '',
    this.metadataStripped = false,
  });

  final String attachmentId;
  final String sessionId;
  final String messageId;
  final AttachmentKind kind;
  final String mimeType;
  final String displayName;
  final int sizeBytes;
  final String sha256;
  final AttachmentRetention retention;
  final DateTime? createdAt;
  final DateTime? expiresAt;
  final int width;
  final int height;
  final String transcript;
  final bool metadataStripped;

  AttachmentSummary toSummary() => AttachmentSummary(
    attachmentId: attachmentId,
    kind: kind,
    mimeType: mimeType,
    displayName: displayName,
    sizeBytes: sizeBytes,
    sha256: sha256,
    width: width,
    height: height,
    transcript: transcript,
    metadataStripped: metadataStripped,
  );
}

class AttachmentContent {
  const AttachmentContent({
    required this.attachment,
    required this.bytes,
  });

  final Attachment attachment;
  final Uint8List bytes;
}

/// Caller-picked local file bytes handed to [ChatScreen] for staging via
/// `AttachmentService.UploadAttachment`.
class PendingAttachmentInput {
  const PendingAttachmentInput({
    required this.displayName,
    required this.bytes,
    this.declaredMimeType = '',
    this.retention = AttachmentRetention.unspecified,
  });

  final String displayName;
  final Uint8List bytes;
  final String declaredMimeType;
  final AttachmentRetention retention;
}

class VoiceCapabilities {
  const VoiceCapabilities({
    this.sttAvailable = false,
    this.ttsAvailable = false,
    this.sttEngine = '',
    this.ttsEngine = '',
    this.sttModel = '',
    this.ttsModel = '',
    this.ttsVoice = '',
    this.localOnly = true,
    this.ephemeralAudioTtlSeconds = 300,
    this.statusDetail = '',
  });

  final bool sttAvailable;
  final bool ttsAvailable;
  final String sttEngine;
  final String ttsEngine;
  final String sttModel;
  final String ttsModel;
  final String ttsVoice;
  final bool localOnly;
  final int ephemeralAudioTtlSeconds;
  final String statusDetail;

  bool get anyAvailable => sttAvailable || ttsAvailable;
}

class TranscribeAudioResult {
  const TranscribeAudioResult({
    required this.transcript,
    this.language = '',
    this.durationMs = 0,
    this.attachment,
  });

  final String transcript;
  final String language;
  final int durationMs;
  final Attachment? attachment;
}

class SpeechSynthesisResult {
  const SpeechSynthesisResult({
    required this.audioBytes,
    required this.mimeType,
    this.durationMs = 0,
  });

  final Uint8List audioBytes;
  final String mimeType;
  final int durationMs;
}

/// Cancellation token for an active local-first voice RPC or playback session.
/// Calling [cancel] notifies registered listeners immediately (e.g., calling
/// `grpc.ResponseFuture.cancel()` and terminating any local audio player).
class VoiceCancelToken {
  bool _cancelled = false;
  final List<void Function()> _listeners = [];

  bool get isCancelled => _cancelled;

  void onCancel(void Function() listener) {
    if (_cancelled) {
      listener();
      return;
    }
    _listeners.add(listener);
  }

  void cancel() {
    if (_cancelled) return;
    _cancelled = true;
    final copy = List<void Function()>.of(_listeners);
    _listeners.clear();
    for (final cb in copy) {
      cb();
    }
  }
}

class AttachmentEgressItem {
  const AttachmentEgressItem({
    required this.attachmentId,
    required this.kind,
    required this.mimeType,
    required this.displayName,
    required this.sizeBytes,
    this.sha256 = '',
    this.metadataStripped = false,
    this.hasTranscript = false,
  });

  final String attachmentId;
  final String kind;
  final String mimeType;
  final String displayName;
  final int sizeBytes;
  final String sha256;
  final bool metadataStripped;
  final bool hasTranscript;
}

class AttachmentEgressDisclosure {
  AttachmentEgressDisclosure({
    required this.imageCount,
    required this.audioCount,
    required this.fileCount,
    required this.totalBytes,
    List<AttachmentEgressItem> items = const [],
  }) : items = List.unmodifiable(items);

  final int imageCount;
  final int audioCount;
  final int fileCount;
  final int totalBytes;
  final List<AttachmentEgressItem> items;

  int get totalCount => imageCount + audioCount + fileCount;
}

String formatAttachmentBytes(int bytes) {
  if (bytes < 1024) return '$bytes B';
  if (bytes < 1024 * 1024) {
    return '${(bytes / 1024).toStringAsFixed(1)} KB';
  }
  return '${(bytes / (1024 * 1024)).toStringAsFixed(2)} MB';
}
