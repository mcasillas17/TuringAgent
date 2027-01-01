import 'dart:async';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:turing_flutter_app/features/voice/audio_playback_controller.dart';
import 'package:turing_flutter_app/models/attachment.dart';

class _FakeAudioPlayer implements PlatformAudioPlayer {
  int playCalls = 0;
  int stopCalls = 0;
  bool returnPlayed = true;
  Completer<bool>? pendingPlay;
  Uint8List? lastBytes;
  String? lastMimeType;

  @override
  Future<bool> play(
    Uint8List audioBytes,
    String mimeType, {
    required VoiceCancelToken cancelToken,
  }) async {
    playCalls++;
    lastBytes = audioBytes;
    lastMimeType = mimeType;
    final pending = pendingPlay;
    if (pending != null) {
      cancelToken.onCancel(() {
        if (!pending.isCompleted) pending.complete(false);
      });
      return pending.future;
    }
    return returnPlayed && !cancelToken.isCancelled;
  }

  @override
  Future<void> stop() async {
    stopCalls++;
    if (pendingPlay != null && !pendingPlay!.isCompleted) {
      pendingPlay!.complete(false);
    }
  }

  @override
  Future<void> dispose() async {
    await stop();
  }
}

void main() {
  group('AudioPlaybackController', () {
    test('synthesizes and plays local audio cleanly', () async {
      final player = _FakeAudioPlayer();
      final controller = AudioPlaybackController(player: player);
      addTearDown(controller.dispose);

      final outcome = await controller.speakMessage(
        messageId: 'msg_1',
        synthesize: (_) async => SpeechSynthesisResult(
          audioBytes: Uint8List.fromList([1, 2, 3, 4]),
          mimeType: 'audio/wav',
          durationMs: 25,
        ),
      );

      expect(outcome, AudioPlaybackOutcome.played);
      expect(player.playCalls, 1);
      expect(player.lastMimeType, 'audio/wav');
      expect(controller.phase, AudioPlaybackPhase.idle);
      expect(controller.lastAudioBytes, 4);
    });

    test('tapping the same active message stops playback immediately', () async {
      final pending = Completer<bool>();
      final player = _FakeAudioPlayer()..pendingPlay = pending;
      final controller = AudioPlaybackController(player: player);
      addTearDown(controller.dispose);

      final first = controller.speakMessage(
        messageId: 'msg_1',
        synthesize: (_) async => SpeechSynthesisResult(
          audioBytes: Uint8List.fromList([9, 8, 7]),
          mimeType: 'audio/wav',
        ),
      );

      // Let synthesis complete and enter playing state.
      await Future<void>.delayed(Duration.zero);
      expect(controller.isPlayingMessage('msg_1'), isTrue);

      final second = await controller.speakMessage(
        messageId: 'msg_1',
        synthesize: (_) async => throw StateError('must not re-synthesize'),
      );
      expect(second, AudioPlaybackOutcome.stopped);
      expect(await first, AudioPlaybackOutcome.stopped);
      expect(controller.isBusy, isFalse);
      expect(player.stopCalls, greaterThanOrEqualTo(1));
    });

    test('reports unavailable local playback backend honestly', () async {
      final player = _FakeAudioPlayer()..returnPlayed = false;
      final controller = AudioPlaybackController(player: player);
      addTearDown(controller.dispose);

      final outcome = await controller.speakMessage(
        messageId: 'msg_2',
        synthesize: (_) async => SpeechSynthesisResult(
          audioBytes: Uint8List.fromList(List.filled(64, 1)),
          mimeType: 'audio/wav',
        ),
      );

      expect(outcome, AudioPlaybackOutcome.playbackUnavailable);
      expect(controller.phase, AudioPlaybackPhase.unavailable);
      expect(controller.lastAudioBytes, 64);
    });

    test('surfaces synthesis errors cleanly without getting stuck busy', () async {
      final player = _FakeAudioPlayer();
      final controller = AudioPlaybackController(player: player);
      addTearDown(controller.dispose);

      final outcome = await controller.speakMessage(
        messageId: 'msg_err',
        synthesize: (_) async => throw Exception('tts daemon offline'),
      );

      expect(outcome, AudioPlaybackOutcome.failed);
      expect(controller.phase, AudioPlaybackPhase.error);
      expect(controller.errorDetail, contains('tts daemon offline'));
      expect(controller.isBusy, isFalse);
    });

    test('speaking a second message interrupts the first cleanly', () async {
      final firstPlay = Completer<bool>();
      final player = _FakeAudioPlayer()..pendingPlay = firstPlay;
      final controller = AudioPlaybackController(player: player);
      addTearDown(controller.dispose);

      final first = controller.speakMessage(
        messageId: 'msg_a',
        synthesize: (_) async => SpeechSynthesisResult(
          audioBytes: Uint8List.fromList([1, 2, 3]),
          mimeType: 'audio/wav',
        ),
      );
      await Future<void>.delayed(Duration.zero);
      expect(controller.isPlayingMessage('msg_a'), isTrue);

      player.pendingPlay = null;
      final secondOutcome = await controller.speakMessage(
        messageId: 'msg_b',
        synthesize: (_) async => SpeechSynthesisResult(
          audioBytes: Uint8List.fromList([4, 5, 6, 7]),
          mimeType: 'audio/wav',
        ),
      );
      expect(secondOutcome, AudioPlaybackOutcome.played);
      expect(await first, AudioPlaybackOutcome.stopped);
      expect(player.playCalls, 2);
      expect(controller.lastAudioBytes, 4);
    });
  });

  group('SystemAudioPlayer', () {
    test('returns false on empty bytes or already-cancelled token and invokes override', () async {
      final played = <Uint8List>[];
      final player = SystemAudioPlayer(
        onPlayOverride: (bytes, _) async => played.add(bytes),
      );
      addTearDown(player.dispose);

      expect(
        await player.play(
          Uint8List(0),
          'audio/wav',
          cancelToken: VoiceCancelToken(),
        ),
        isFalse,
      );
      final cancelled = VoiceCancelToken()..cancel();
      expect(
        await player.play(
          Uint8List.fromList([1, 2, 3]),
          'audio/wav',
          cancelToken: cancelled,
        ),
        isFalse,
      );
      expect(
        await player.play(
          Uint8List.fromList([1, 2, 3]),
          'audio/wav',
          cancelToken: VoiceCancelToken(),
        ),
        isTrue,
      );
      expect(played, hasLength(1));
    });
  });
}
