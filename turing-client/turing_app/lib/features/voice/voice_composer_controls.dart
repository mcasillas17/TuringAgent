import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../l10n/generated/app_localizations.dart';
import '../../models/attachment.dart';
import 'voice_capture_controller.dart';

/// Push-to-talk (hold) and tap-to-record microphone button for the chat
/// composer.
///
/// Preserves `Key('chat-voice-button')` for accessibility and widget tests.
class VoiceRecordButton extends StatelessWidget {
  const VoiceRecordButton({
    super.key,
    required this.sttAvailable,
    required this.isRecording,
    required this.isBusy,
    required this.disabled,
    required this.onTap,
    this.onHoldStart,
    this.onHoldEnd,
    this.onHoldCancel,
  });

  final bool sttAvailable;
  final bool isRecording;
  final bool isBusy;
  final bool disabled;
  final VoidCallback onTap;
  final VoidCallback? onHoldStart;
  final VoidCallback? onHoldEnd;
  final VoidCallback? onHoldCancel;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final l10n = Localizations.of<AppLocalizations>(context, AppLocalizations);
    final active = isRecording || isBusy;
    final label = isRecording
        ? (l10n?.voiceButtonRecordingLabel ?? 'Stop voice recording')
        : isBusy
        ? (l10n?.voiceButtonBusyLabel ?? 'Stop local voice')
        : sttAvailable
        ? (l10n?.voiceButtonLocalInputLabel ??
              'Record voice note (tap or hold to talk)')
        : (l10n?.voiceButtonUnconfiguredLabel ?? 'Local voice not configured');
    final accent = isRecording ? palette.danger : palette.cyan;

    return Semantics(
      button: true,
      label: label,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onLongPressStart:
            (!disabled && sttAvailable && !active && onHoldStart != null)
            ? (_) => onHoldStart!()
            : null,
        onLongPressEnd: (!disabled && sttAvailable && onHoldEnd != null)
            ? (_) => onHoldEnd!()
            : null,
        onLongPressCancel: (!disabled && sttAvailable && onHoldCancel != null)
            ? () => onHoldCancel!()
            : null,
        child: Material(
          color: active ? accent.withValues(alpha: 0.16) : palette.surface,
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(10),
            side: BorderSide(
              color: active ? accent : palette.border,
              width: 1.25,
            ),
          ),
          child: InkWell(
            key: const Key('chat-voice-button'),
            borderRadius: BorderRadius.circular(10),
            onTap: disabled ? null : onTap,
            child: SizedBox(
              width: 40,
              height: 44,
              child: Center(
                child: Icon(
                  active
                      ? Icons.stop_circle_outlined
                      : sttAvailable
                      ? Icons.mic_none_outlined
                      : Icons.mic_off_outlined,
                  size: 18,
                  color: active
                      ? accent
                      : sttAvailable
                      ? palette.text
                      : palette.textMuted,
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}

/// Live recording progress bar and permission/unavailable feedback banner shown
/// above the chat composer while capturing or when microphone capture reports
/// permission denied, unavailable, or validation errors.
class VoiceCaptureBar extends StatelessWidget {
  const VoiceCaptureBar({
    super.key,
    required this.controller,
    required this.onCancel,
    required this.onStopAndTranscribe,
    this.onImportAudioFile,
    this.onDismissFeedback,
  });

  final VoiceCaptureController controller;
  final VoidCallback onCancel;
  final VoidCallback onStopAndTranscribe;
  final VoidCallback? onImportAudioFile;
  final VoidCallback? onDismissFeedback;

  @override
  Widget build(BuildContext context) {
    final phase = controller.phase;
    if (phase == VoiceCapturePhase.idle ||
        phase == VoiceCapturePhase.transcribing) {
      return const SizedBox.shrink();
    }
    final palette = AppColors.of(context);
    final l10n = Localizations.of<AppLocalizations>(context, AppLocalizations);

    if (phase == VoiceCapturePhase.requestingPermission) {
      return Container(
        key: const Key('voice-requesting-permission-bar'),
        margin: const EdgeInsets.only(bottom: 6),
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
        decoration: BoxDecoration(
          color: palette.surface,
          borderRadius: BorderRadius.circular(8),
          border: Border.all(color: palette.cyan),
        ),
        child: Row(
          children: [
            SizedBox(
              width: 14,
              height: 14,
              child: CircularProgressIndicator(
                strokeWidth: 2,
                color: palette.cyan,
              ),
            ),
            const SizedBox(width: 8),
            Expanded(
              child: Text(
                l10n?.voiceRequestingPermission ??
                    'Checking microphone permission…',
                style: TextStyle(fontSize: 12, color: palette.text),
              ),
            ),
          ],
        ),
      );
    }

    if (phase == VoiceCapturePhase.recording) {
      final elapsedStr = formatVoiceDuration(controller.elapsed);
      final maxStr = formatVoiceDuration(controller.maxDuration);
      final timerLabel =
          l10n?.voiceRecordingTimer(elapsedStr, maxStr) ??
          '$elapsedStr / $maxStr';
      final recordedStr = formatAttachmentBytes(controller.recordedBytes);
      final maxBytesStr = formatAttachmentBytes(controller.maxBytes);
      final sizeLabel =
          l10n?.voiceRecordingSize(recordedStr, maxBytesStr) ??
          '$recordedStr / $maxBytesStr';
      return Container(
        key: const Key('voice-recording-bar'),
        margin: const EdgeInsets.only(bottom: 6),
        padding: const EdgeInsets.fromLTRB(10, 8, 10, 8),
        decoration: BoxDecoration(
          color: palette.surface,
          borderRadius: BorderRadius.circular(8),
          border: Border.all(color: palette.danger),
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Wrap(
              spacing: 8,
              runSpacing: 6,
              crossAxisAlignment: WrapCrossAlignment.center,
              alignment: WrapAlignment.spaceBetween,
              children: [
                Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Container(
                      width: 8,
                      height: 8,
                      decoration: BoxDecoration(
                        color: palette.danger,
                        shape: BoxShape.circle,
                      ),
                    ),
                    const SizedBox(width: 8),
                    Text(
                      l10n?.voiceRecordingLabel ?? 'Recording locally',
                      style: TextStyle(
                        fontSize: 12.5,
                        fontWeight: FontWeight.w600,
                        color: palette.text,
                      ),
                    ),
                    const SizedBox(width: 10),
                    Text(
                      timerLabel,
                      key: const Key('voice-recording-timer'),
                      style: TextStyle(
                        fontSize: 12,
                        fontFeatures: const [FontFeature.tabularFigures()],
                        color: palette.text,
                      ),
                    ),
                    if (controller.recordedBytes > 0) ...[
                      const SizedBox(width: 8),
                      Text(
                        sizeLabel,
                        key: const Key('voice-recording-bytes'),
                        style: TextStyle(
                          fontSize: 11,
                          color: palette.textMuted,
                        ),
                      ),
                    ],
                  ],
                ),
                Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    TextButton(
                      key: const Key('voice-recording-cancel'),
                      onPressed: onCancel,
                      child: Text(l10n?.voiceCancelAction ?? 'Cancel'),
                    ),
                    const SizedBox(width: 4),
                    FilledButton.icon(
                      key: const Key('voice-recording-stop-transcribe'),
                      onPressed: onStopAndTranscribe,
                      icon: const Icon(Icons.stop, size: 15),
                      label: Text(
                        l10n?.voiceStopAndTranscribeAction ??
                            'Stop & transcribe',
                      ),
                    ),
                  ],
                ),
              ],
            ),
            const SizedBox(height: 6),
            ClipRRect(
              borderRadius: BorderRadius.circular(4),
              child: LinearProgressIndicator(
                key: const Key('voice-recording-progress'),
                value: controller.progressFraction,
                minHeight: 4,
                backgroundColor: palette.border,
                color: controller.progressFraction > 0.85
                    ? palette.danger
                    : palette.cyan,
              ),
            ),
          ],
        ),
      );
    }

    // Permission denied, unavailable, or capture validation error feedback.
    final isPermissionOrUnavailable =
        phase == VoiceCapturePhase.permissionDenied ||
        phase == VoiceCapturePhase.unavailable;
    final message = _feedbackMessage(l10n, controller);
    return Container(
      key: Key(
        isPermissionOrUnavailable
            ? 'voice-permission-banner'
            : 'voice-capture-error-banner',
      ),
      margin: const EdgeInsets.only(bottom: 6),
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(
          color: phase == VoiceCapturePhase.error
              ? palette.danger
              : palette.border,
        ),
      ),
      child: Row(
        children: [
          Icon(
            isPermissionOrUnavailable
                ? Icons.mic_off_outlined
                : Icons.error_outline,
            size: 16,
            color: phase == VoiceCapturePhase.error
                ? palette.danger
                : palette.textMuted,
          ),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              message,
              style: TextStyle(fontSize: 12, color: palette.text),
            ),
          ),
          if (isPermissionOrUnavailable && onImportAudioFile != null) ...[
            const SizedBox(width: 6),
            TextButton(
              key: const Key('voice-import-audio-fallback'),
              onPressed: onImportAudioFile,
              child: Text(
                l10n?.voiceImportAudioFallbackAction ?? 'Import audio file',
              ),
            ),
          ],
          if (onDismissFeedback != null)
            InkWell(
              key: const Key('voice-feedback-dismiss'),
              onTap: onDismissFeedback,
              child: Padding(
                padding: const EdgeInsets.all(4),
                child: Icon(Icons.close, size: 14, color: palette.textMuted),
              ),
            ),
        ],
      ),
    );
  }

  String _feedbackMessage(
    AppLocalizations? l10n,
    VoiceCaptureController ctrl,
  ) {
    return switch (ctrl.errorKind) {
      VoiceCaptureErrorKind.permissionPermanentlyDenied =>
        l10n?.voicePermissionPermanentlyDeniedMessage ??
            'Microphone access is blocked in system settings. Enable microphone permission for Turing to record live audio, or import an audio file instead.',
      VoiceCaptureErrorKind.permissionDenied =>
        l10n?.voicePermissionDeniedMessage ??
            'Microphone permission was denied. Grant access in system settings to record live audio, or import an audio file instead.',
      VoiceCaptureErrorKind.unavailable =>
        l10n?.voiceCaptureUnavailableMessage ??
            'Live microphone capture is unavailable on this device. You can still import a local audio clip for transcription.',
      VoiceCaptureErrorKind.oversizedClip =>
        l10n?.voiceCaptureOversizedMessage(formatAttachmentBytes(ctrl.maxBytes)) ??
            'Recording exceeded the ${formatAttachmentBytes(ctrl.maxBytes)} attachment limit and was discarded.',
      VoiceCaptureErrorKind.emptyClip =>
        l10n?.voiceCaptureEmptyMessage ??
            'No audio was captured. Try speaking while recording.',
      VoiceCaptureErrorKind.captureFailed || null =>
        l10n?.voiceCaptureFailedMessage(ctrl.errorDetail) ??
            'Could not record audio: ${ctrl.errorDetail}',
    };
  }
}

/// Compact inline playback chip rendered beside an assistant reply's actions
/// when `SynthesizeSpeech` is available.
class AssistantAudioPlaybackButton extends StatelessWidget {
  const AssistantAudioPlaybackButton({
    super.key,
    required this.messageId,
    required this.isSynthesizing,
    required this.isPlaying,
    required this.elapsed,
    required this.onPressed,
  });

  final String messageId;
  final bool isSynthesizing;
  final bool isPlaying;
  final Duration elapsed;
  final VoidCallback onPressed;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final l10n = Localizations.of<AppLocalizations>(context, AppLocalizations);
    final active = isSynthesizing || isPlaying;
    final tooltip = active
        ? (l10n?.voiceStopReadingTooltip ?? 'Stop reading')
        : (l10n?.voiceReadAloudTooltip ?? 'Read aloud');

    return Semantics(
      button: true,
      label: tooltip,
      child: InkWell(
        key: Key('chat-speak-message-$messageId'),
        borderRadius: BorderRadius.circular(6),
        onTap: onPressed,
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 4),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              if (isSynthesizing)
                SizedBox(
                  width: 14,
                  height: 14,
                  child: CircularProgressIndicator(
                    strokeWidth: 1.8,
                    color: palette.cyan,
                  ),
                )
              else
                Icon(
                  isPlaying
                      ? Icons.stop_circle_outlined
                      : Icons.volume_up_outlined,
                  size: 16,
                  color: isPlaying ? palette.cyan : palette.textMuted,
                ),
              if (isPlaying) ...[
                const SizedBox(width: 4),
                Text(
                  formatVoiceDuration(elapsed),
                  key: Key('chat-speak-elapsed-$messageId'),
                  style: TextStyle(
                    fontSize: 11,
                    fontWeight: FontWeight.w600,
                    fontFeatures: const [FontFeature.tabularFigures()],
                    color: palette.cyan,
                  ),
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }
}
