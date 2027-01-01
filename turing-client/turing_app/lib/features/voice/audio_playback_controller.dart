import 'dart:async';
import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';

import '../../models/attachment.dart';

enum AudioPlaybackPhase {
  idle,
  synthesizing,
  playing,
  unavailable,
  error,
}

enum AudioPlaybackOutcome {
  played,
  stopped,
  playbackUnavailable,
  failed,
}

/// Injectable platform audio player abstraction for synthesized local TTS clips.
abstract interface class PlatformAudioPlayer {
  /// Plays [audioBytes] with [mimeType]. Returns `true` if played cleanly,
  /// `false` if playback was cancelled or unavailable on this platform.
  Future<bool> play(
    Uint8List audioBytes,
    String mimeType, {
    required VoiceCancelToken cancelToken,
  });

  Future<void> stop();

  Future<void> dispose();
}

/// Default system audio player.
///
/// Supports an optional [onPlayOverride] callback (preserving test/caller
/// overrides), invokes a native Flutter [MethodChannel] on mobile when
/// registered, and plays locally via `afplay` (macOS) or `aplay`/`paplay`
/// (Linux) on desktop with immediate process termination on cancellation.
class SystemAudioPlayer implements PlatformAudioPlayer {
  SystemAudioPlayer({
    this.onPlayOverride,
    MethodChannel? channel,
  }) : _channel = channel ?? const MethodChannel(voicePlaybackChannelName);

  static const String voicePlaybackChannelName =
      'dev.turingagent.app/voice_playback';

  final Future<void> Function(Uint8List audioBytes, String mimeType)?
  onPlayOverride;
  final MethodChannel _channel;
  Process? _activeProcess;

  @override
  Future<bool> play(
    Uint8List audioBytes,
    String mimeType, {
    required VoiceCancelToken cancelToken,
  }) async {
    if (audioBytes.isEmpty || cancelToken.isCancelled) return false;
    if (onPlayOverride != null) {
      await onPlayOverride!(audioBytes, mimeType);
      return !cancelToken.isCancelled;
    }

    if (!kIsWeb && (Platform.isAndroid || Platform.isIOS)) {
      return _playViaChannel(audioBytes, mimeType, cancelToken);
    }
    if (!kIsWeb && (Platform.isMacOS || Platform.isLinux)) {
      return _playViaDesktopProcess(audioBytes, mimeType, cancelToken);
    }
    return false;
  }

  Future<bool> _playViaChannel(
    Uint8List audioBytes,
    String mimeType,
    VoiceCancelToken cancelToken,
  ) async {
    cancelToken.onCancel(() {
      unawaited(stop());
    });
    try {
      final played = await _channel.invokeMethod<bool>('playBytes', {
        'bytes': audioBytes,
        'mimeType': mimeType,
      });
      return (played ?? false) && !cancelToken.isCancelled;
    } on MissingPluginException {
      return false;
    } on PlatformException {
      return false;
    }
  }

  Future<bool> _playViaDesktopProcess(
    Uint8List audioBytes,
    String mimeType,
    VoiceCancelToken cancelToken,
  ) async {
    final List<String> player;
    if (Platform.isMacOS) {
      player = const ['afplay'];
    } else if (Platform.isLinux) {
      player = mimeType == 'audio/wav'
          ? const ['aplay', '-q']
          : const ['paplay'];
    } else {
      return false;
    }

    final ext = switch (mimeType) {
      'audio/mpeg' => 'mp3',
      'audio/ogg' => 'ogg',
      'audio/mp4' => 'm4a',
      _ => 'wav',
    };

    Directory? tmpDir;
    try {
      tmpDir = await Directory.systemTemp.createTemp('turing_tts_');
      final tmpFile = File(
        '${tmpDir.path}${Platform.pathSeparator}speech.$ext',
      );
      await tmpFile.writeAsBytes(audioBytes, flush: true);
      if (cancelToken.isCancelled) return false;
      final process = await Process.start(player.first, [
        ...player.skip(1),
        tmpFile.path,
      ]);
      _activeProcess = process;
      cancelToken.onCancel(() {
        try {
          process.kill();
        } on Object {
          // Process may have already exited.
        }
      });
      final exitCode = await process.exitCode;
      if (identical(_activeProcess, process)) {
        _activeProcess = null;
      }
      return exitCode == 0 && !cancelToken.isCancelled;
    } on Object {
      return false;
    } finally {
      if (tmpDir != null) {
        try {
          await tmpDir.delete(recursive: true);
        } on Object {
          // Best-effort temp cleanup.
        }
      }
    }
  }

  @override
  Future<void> stop() async {
    final proc = _activeProcess;
    _activeProcess = null;
    if (proc != null) {
      try {
        proc.kill();
      } on Object {
        // Process may already have exited.
      }
    }
    if (!kIsWeb && (Platform.isAndroid || Platform.isIOS)) {
      try {
        await _channel.invokeMethod<void>('stop');
      } on Object {
        // Best-effort stop on mobile channel.
      }
    }
  }

  @override
  Future<void> dispose() async {
    await stop();
  }
}

/// Manages local `SynthesizeSpeech` synthesis and interruptible in-chat audio
/// playback for assistant replies.
class AudioPlaybackController extends ChangeNotifier {
  AudioPlaybackController({
    PlatformAudioPlayer? player,
    this.tickerInterval = const Duration(milliseconds: 200),
    DateTime Function()? now,
  }) : _player = player ?? SystemAudioPlayer(),
       _now = now ?? DateTime.now;

  final PlatformAudioPlayer _player;
  final Duration tickerInterval;
  final DateTime Function() _now;

  AudioPlaybackPhase _phase = AudioPlaybackPhase.idle;
  String? _activeMessageId;
  Duration _elapsed = Duration.zero;
  int _lastAudioBytes = 0;
  String _errorDetail = '';
  int _generation = 0;
  bool _disposed = false;
  DateTime? _playbackStartedAt;
  Timer? _elapsedTimer;
  VoiceCancelToken? _activeToken;

  AudioPlaybackPhase get phase => _phase;
  String? get activeMessageId => _activeMessageId;
  Duration get elapsed => _elapsed;
  int get lastAudioBytes => _lastAudioBytes;
  String get errorDetail => _errorDetail;

  bool get isSynthesizing => _phase == AudioPlaybackPhase.synthesizing;
  bool get isPlaying => _phase == AudioPlaybackPhase.playing;
  bool get isBusy => isSynthesizing || isPlaying;

  bool isActiveForMessage(String messageId) =>
      isBusy && _activeMessageId == messageId;

  bool isPlayingMessage(String messageId) =>
      isPlaying && _activeMessageId == messageId;

  bool isSynthesizingMessage(String messageId) =>
      isSynthesizing && _activeMessageId == messageId;

  /// Synthesizes and plays an assistant message locally.
  ///
  /// Calling this while already speaking [messageId] stops playback immediately.
  /// Calling it for another message interrupts the previous one first.
  Future<AudioPlaybackOutcome> speakMessage({
    required String messageId,
    required Future<SpeechSynthesisResult> Function(VoiceCancelToken cancelToken)
    synthesize,
  }) async {
    if (_disposed) return AudioPlaybackOutcome.stopped;
    if (isActiveForMessage(messageId)) {
      await stop();
      return AudioPlaybackOutcome.stopped;
    }

    if (isBusy || _activeToken != null) {
      await stop();
      if (_disposed) return AudioPlaybackOutcome.stopped;
    }

    final gen = ++_generation;
    final token = VoiceCancelToken();
    _activeToken = token;
    _activeMessageId = messageId;
    _elapsed = Duration.zero;
    _lastAudioBytes = 0;
    _errorDetail = '';
    _phase = AudioPlaybackPhase.synthesizing;
    _safeNotify();

    try {
      final result = await synthesize(token);
      if (_disposed || gen != _generation || token.isCancelled) {
        return AudioPlaybackOutcome.stopped;
      }

      _lastAudioBytes = result.audioBytes.length;
      _playbackStartedAt = _now();
      _elapsed = Duration.zero;
      _phase = AudioPlaybackPhase.playing;
      _startElapsedTimer(gen);
      _safeNotify();

      final played = await _player.play(
        result.audioBytes,
        result.mimeType,
        cancelToken: token,
      );
      _stopElapsedTimer();
      if (_disposed || gen != _generation || token.isCancelled) {
        return AudioPlaybackOutcome.stopped;
      }

      _activeToken = null;
      _activeMessageId = null;
      _playbackStartedAt = null;
      if (played) {
        _phase = AudioPlaybackPhase.idle;
        _safeNotify();
        return AudioPlaybackOutcome.played;
      }
      _phase = AudioPlaybackPhase.unavailable;
      _safeNotify();
      return AudioPlaybackOutcome.playbackUnavailable;
    } on Object catch (error) {
      _stopElapsedTimer();
      if (_disposed || gen != _generation || token.isCancelled) {
        return AudioPlaybackOutcome.stopped;
      }
      _activeToken = null;
      _activeMessageId = null;
      _playbackStartedAt = null;
      _phase = AudioPlaybackPhase.error;
      _errorDetail = '$error';
      _safeNotify();
      return AudioPlaybackOutcome.failed;
    }
  }

  /// Stops active synthesis or playback immediately.
  Future<void> stop() async {
    if (_disposed) return;
    _generation++;
    _stopElapsedTimer();
    final token = _activeToken;
    _activeToken = null;
    token?.cancel();
    _activeMessageId = null;
    _playbackStartedAt = null;
    _elapsed = Duration.zero;
    if (_phase != AudioPlaybackPhase.idle) {
      _phase = AudioPlaybackPhase.idle;
      _safeNotify();
    }
    try {
      await _player.stop();
    } on Object {
      // Best-effort player stop.
    }
  }

  void clearFeedback() {
    if (_disposed || isBusy) return;
    _phase = AudioPlaybackPhase.idle;
    _errorDetail = '';
    _safeNotify();
  }

  void _startElapsedTimer(int gen) {
    _stopElapsedTimer();
    _elapsedTimer = Timer.periodic(tickerInterval, (_) {
      if (_disposed || gen != _generation || !isPlaying) {
        _stopElapsedTimer();
        return;
      }
      final started = _playbackStartedAt;
      if (started == null) return;
      final current = _now().difference(started);
      _elapsed = current.isNegative ? Duration.zero : current;
      _safeNotify();
    });
  }

  void _stopElapsedTimer() {
    _elapsedTimer?.cancel();
    _elapsedTimer = null;
  }

  void _safeNotify() {
    if (!_disposed) {
      notifyListeners();
    }
  }

  @override
  void dispose() {
    if (_disposed) return;
    _disposed = true;
    _generation++;
    _stopElapsedTimer();
    _activeToken?.cancel();
    _activeToken = null;
    unawaited(_player.dispose());
    super.dispose();
  }
}
