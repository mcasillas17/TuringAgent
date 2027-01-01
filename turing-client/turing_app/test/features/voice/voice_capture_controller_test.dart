import 'dart:async';
import 'dart:convert';

import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:turing_flutter_app/features/voice/voice_capture_controller.dart';
import 'package:turing_flutter_app/models/attachment.dart';

Uint8List _sampleWav([int payloadBytes = 32]) {
  final out = Uint8List(44 + payloadBytes);
  out.setRange(0, 4, utf8.encode('RIFF'));
  out.setRange(8, 12, utf8.encode('WAVE'));
  out.setRange(12, 16, utf8.encode('fmt '));
  out.setRange(36, 40, utf8.encode('data'));
  return out;
}

class _FakeMicrophoneRecorder implements MicrophoneRecorder {
  MicrophonePermissionStatus checkStatus = MicrophonePermissionStatus.granted;
  MicrophonePermissionStatus requestStatus = MicrophonePermissionStatus.granted;
  int startCalls = 0;
  int stopCalls = 0;
  int cancelCalls = 0;
  int disposeCalls = 0;
  Uint8List nextBytes = _sampleWav();
  Duration nextDuration = const Duration(seconds: 2);
  Completer<RecordedAudioClip>? pendingStop;
  void Function(int estimatedBytes)? onBytesUpdated;
  void Function(VoiceCaptureCapReason reason)? onCapReached;

  @override
  Future<MicrophonePermissionStatus> checkPermission() async => checkStatus;

  @override
  Future<MicrophonePermissionStatus> requestPermission() async => requestStatus;

  @override
  Future<void> start({
    required int maxBytes,
    required Duration maxDuration,
    required void Function(int estimatedBytes) onBytesUpdated,
    required void Function(VoiceCaptureCapReason reason) onCapReached,
  }) async {
    startCalls++;
    this.onBytesUpdated = onBytesUpdated;
    this.onCapReached = onCapReached;
  }

  @override
  Future<RecordedAudioClip> stop() async {
    stopCalls++;
    if (pendingStop != null) {
      final c = pendingStop!;
      pendingStop = null;
      return c.future;
    }
    return RecordedAudioClip(
      bytes: nextBytes,
      mimeType: 'audio/wav',
      displayName: 'voice-note.wav',
      duration: nextDuration,
    );
  }

  @override
  Future<void> cancel() async {
    cancelCalls++;
  }

  @override
  Future<void> dispose() async {
    disposeCalls++;
  }
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  group('VoiceCaptureController', () {
    test('reports permission denied cleanly without starting capture', () async {
      final recorder = _FakeMicrophoneRecorder()
        ..checkStatus = MicrophonePermissionStatus.denied
        ..requestStatus = MicrophonePermissionStatus.denied;
      final controller = VoiceCaptureController(recorder: recorder);
      addTearDown(controller.dispose);

      final started = await controller.startRecording();
      expect(started, isFalse);
      expect(controller.phase, VoiceCapturePhase.permissionDenied);
      expect(controller.errorKind, VoiceCaptureErrorKind.permissionDenied);
      expect(recorder.startCalls, 0);
    });

    test('distinguishes permanently denied microphone permission', () async {
      final recorder = _FakeMicrophoneRecorder()
        ..checkStatus = MicrophonePermissionStatus.denied
        ..requestStatus = MicrophonePermissionStatus.permanentlyDenied;
      final controller = VoiceCaptureController(recorder: recorder);
      addTearDown(controller.dispose);

      final started = await controller.startRecording();
      expect(started, isFalse);
      expect(controller.phase, VoiceCapturePhase.permissionDenied);
      expect(
        controller.errorKind,
        VoiceCaptureErrorKind.permissionPermanentlyDenied,
      );
      expect(recorder.startCalls, 0);
    });

    test('reports unavailable microphone hardware honestly', () async {
      final recorder = _FakeMicrophoneRecorder()
        ..checkStatus = MicrophonePermissionStatus.unavailable;
      final controller = VoiceCaptureController(recorder: recorder);
      addTearDown(controller.dispose);

      final started = await controller.startRecording();
      expect(started, isFalse);
      expect(controller.phase, VoiceCapturePhase.unavailable);
      expect(controller.errorKind, VoiceCaptureErrorKind.unavailable);
      expect(recorder.startCalls, 0);
    });

    test('enforces maxDuration cap automatically and notifies callback', () async {
      var currentTime = DateTime.utc(2027, 1, 1, 12, 0, 0);
      final recorder = _FakeMicrophoneRecorder();
      final capped = Completer<RecordedAudioClip>();
      final controller = VoiceCaptureController(
        recorder: recorder,
        maxDuration: const Duration(seconds: 3),
        tickerInterval: const Duration(milliseconds: 10),
        now: () => currentTime,
        onAutoCapReached: (clip) {
          if (!capped.isCompleted) capped.complete(clip);
        },
      );
      addTearDown(controller.dispose);

      expect(await controller.startRecording(), isTrue);
      expect(controller.isRecording, isTrue);

      currentTime = currentTime.add(const Duration(seconds: 4));
      final clip = await capped.future.timeout(const Duration(seconds: 2));
      expect(clip.capReason, VoiceCaptureCapReason.maxDuration);
      expect(clip.reachedCap, isTrue);
      expect(controller.isRecording, isFalse);
      expect(recorder.stopCalls, 1);
    });

    test('enforces maxBytes cap with headroom so flushed WAV stays within limit', () async {
      // With maxBytes=1024, autoCapByteThreshold leaves 10% headroom (~922 B)
      // so a final flushed clip of 960 B still fits under 1024 B without being discarded.
      final recorder = _FakeMicrophoneRecorder()..nextBytes = _sampleWav(916);
      final capped = Completer<RecordedAudioClip>();
      final controller = VoiceCaptureController(
        recorder: recorder,
        maxBytes: 1024,
        onAutoCapReached: (clip) {
          if (!capped.isCompleted) capped.complete(clip);
        },
      );
      addTearDown(controller.dispose);

      expect(controller.autoCapByteThreshold, lessThan(1024));
      expect(await controller.startRecording(), isTrue);
      recorder.onBytesUpdated?.call(controller.autoCapByteThreshold);
      final clip = await capped.future.timeout(const Duration(seconds: 2));
      expect(clip.capReason, VoiceCaptureCapReason.maxBytes);
      expect(clip.bytes.length, lessThanOrEqualTo(1024));
      expect(recorder.stopCalls, 1);
    });

    test('late stop() completion after cancel+restart does not disable next maxDuration cap', () async {
      var currentTime = DateTime.utc(2027, 1, 1, 12, 0, 0);
      final slowStop = Completer<RecordedAudioClip>();
      final recorder = _FakeMicrophoneRecorder()..pendingStop = slowStop;
      final capped = Completer<RecordedAudioClip>();
      final controller = VoiceCaptureController(
        recorder: recorder,
        maxDuration: const Duration(seconds: 3),
        tickerInterval: const Duration(milliseconds: 10),
        now: () => currentTime,
        onAutoCapReached: (clip) {
          if (!capped.isCompleted) capped.complete(clip);
        },
      );
      addTearDown(controller.dispose);

      expect(await controller.startRecording(), isTrue);
      final firstStop = controller.stopRecording();
      await controller.cancel();
      expect(await controller.startRecording(), isTrue);

      // Late resolution of the superseded stop() must not clear the new session's timer state.
      slowStop.complete(
        RecordedAudioClip(
          bytes: _sampleWav(),
          mimeType: 'audio/wav',
          displayName: 'stale.wav',
          duration: const Duration(seconds: 1),
        ),
      );
      expect(await firstStop, isNull);

      currentTime = currentTime.add(const Duration(seconds: 4));
      final clip = await capped.future.timeout(const Duration(seconds: 2));
      expect(clip.capReason, VoiceCaptureCapReason.maxDuration);
    });

    test('discards oversized clip exceeding AttachmentService byte cap', () async {
      final recorder = _FakeMicrophoneRecorder()
        ..nextBytes = Uint8List(2048);
      final controller = VoiceCaptureController(
        recorder: recorder,
        maxBytes: 1024,
      );
      addTearDown(controller.dispose);

      expect(await controller.startRecording(), isTrue);
      final clip = await controller.stopRecording();
      expect(clip, isNull);
      expect(controller.phase, VoiceCapturePhase.error);
      expect(controller.errorKind, VoiceCaptureErrorKind.oversizedClip);
    });

    test('discards empty clip cleanly', () async {
      final recorder = _FakeMicrophoneRecorder()..nextBytes = Uint8List(0);
      final controller = VoiceCaptureController(recorder: recorder);
      addTearDown(controller.dispose);

      expect(await controller.startRecording(), isTrue);
      final clip = await controller.stopRecording();
      expect(clip, isNull);
      expect(controller.phase, VoiceCapturePhase.error);
      expect(controller.errorKind, VoiceCaptureErrorKind.emptyClip);
    });

    test('cancel stops active recording and ignores late STT results', () async {
      final recorder = _FakeMicrophoneRecorder();
      final controller = VoiceCaptureController(recorder: recorder);
      addTearDown(controller.dispose);

      expect(await controller.startRecording(), isTrue);
      await controller.cancel();
      expect(controller.isRecording, isFalse);
      expect(recorder.cancelCalls, 1);

      // Now verify cancelling in-flight transcription cancels its token.
      final sttCompleter = Completer<TranscribeAudioResult>();
      var cancelledToken = false;
      final clip = RecordedAudioClip(
        bytes: _sampleWav(),
        mimeType: 'audio/wav',
        displayName: 'voice-note.wav',
        duration: const Duration(seconds: 1),
      );

      final future = controller.transcribeClip(
        clip: clip,
        transcribe: (_, token) {
          token.onCancel(() => cancelledToken = true);
          return sttCompleter.future;
        },
      );
      expect(controller.isTranscribing, isTrue);

      await controller.cancel();
      expect(cancelledToken, isTrue);
      sttCompleter.complete(
        const TranscribeAudioResult(transcript: 'late transcript'),
      );
      expect(await future, isNull);
      expect(controller.phase, VoiceCapturePhase.idle);
    });
  });

  group('PlatformMicrophoneRecorder', () {
    test(
      'degrades cleanly to unavailable when MethodChannel has no native handler',
      () async {
        const channel = MethodChannel('dev.turingagent.app/test_missing_mic');
        final recorder = PlatformMicrophoneRecorder(
          channel: channel,
          useDesktopCliFallback: false,
        );
        expect(
          await recorder.checkPermission(),
          MicrophonePermissionStatus.unavailable,
        );
        expect(
          await recorder.requestPermission(),
          MicrophonePermissionStatus.unavailable,
        );
      },
    );

    test('maps native MethodChannel permission exceptions cleanly', () async {
      const channel = MethodChannel('dev.turingagent.app/test_denied_mic');
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(channel, (call) async {
            if (call.method == 'checkPermission') return 'denied';
            if (call.method == 'requestPermission') {
              throw PlatformException(code: 'PERMISSION_PERMANENTLY_DENIED');
            }
            return null;
          });
      addTearDown(() {
        TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
            .setMockMethodCallHandler(channel, null);
      });

      final recorder = PlatformMicrophoneRecorder(
        channel: channel,
        useDesktopCliFallback: false,
      );
      expect(
        await recorder.checkPermission(),
        MicrophonePermissionStatus.denied,
      );
      expect(
        await recorder.requestPermission(),
        MicrophonePermissionStatus.permanentlyDenied,
      );
    });
  });
}
