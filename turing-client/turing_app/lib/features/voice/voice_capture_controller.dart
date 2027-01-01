import 'dart:async';
import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';

import '../../models/attachment.dart';

/// Maximum audio attachment size accepted by backend `AttachmentService`
/// (`attachmentstore.MaxAudioBytes` = 2 MiB).
const int kMaxVoiceRecordingBytes = 2 * 1024 * 1024;

/// Default maximum live recording duration. At 16 kHz mono 16-bit PCM WAV
/// (32,000 B/s), 60 seconds is ~1.92 MB — safely below [kMaxVoiceRecordingBytes].
const Duration kDefaultMaxVoiceRecordingDuration = Duration(seconds: 60);

/// Formats a recording or playback duration as `MM:SS`.
String formatVoiceDuration(Duration duration) {
  final totalSeconds = duration.isNegative ? 0 : duration.inSeconds;
  final minutes = totalSeconds ~/ 60;
  final seconds = totalSeconds % 60;
  return '${minutes.toString().padLeft(2, '0')}:${seconds.toString().padLeft(2, '0')}';
}

enum MicrophonePermissionStatus {
  granted,
  denied,
  permanentlyDenied,
  unavailable,
}

enum VoiceCapturePhase {
  idle,
  requestingPermission,
  recording,
  transcribing,
  permissionDenied,
  unavailable,
  error,
}

enum VoiceCaptureCapReason {
  maxDuration,
  maxBytes,
}

enum VoiceCaptureErrorKind {
  permissionDenied,
  permissionPermanentlyDenied,
  unavailable,
  emptyClip,
  oversizedClip,
  captureFailed,
}

class VoiceCaptureException implements Exception {
  const VoiceCaptureException(this.kind, [this.detail = '']);

  final VoiceCaptureErrorKind kind;
  final String detail;

  @override
  String toString() => detail.isEmpty ? kind.name : '${kind.name}: $detail';
}

class RecordedAudioClip {
  const RecordedAudioClip({
    required this.bytes,
    required this.mimeType,
    required this.displayName,
    required this.duration,
    this.capReason,
  });

  final Uint8List bytes;
  final String mimeType;
  final String displayName;
  final Duration duration;
  final VoiceCaptureCapReason? capReason;

  bool get reachedCap => capReason != null;
}

/// Injectable microphone capture interface so desktop, mobile, and headless CI
/// tests never require real audio hardware.
abstract interface class MicrophoneRecorder {
  Future<MicrophonePermissionStatus> checkPermission();

  Future<MicrophonePermissionStatus> requestPermission();

  Future<void> start({
    required int maxBytes,
    required Duration maxDuration,
    required void Function(int estimatedBytes) onBytesUpdated,
    required void Function(VoiceCaptureCapReason reason) onCapReached,
  });

  Future<RecordedAudioClip> stop();

  Future<void> cancel();

  Future<void> dispose();
}

/// Default platform-backed microphone recorder.
///
/// Uses a Flutter [MethodChannel] (`dev.turingagent.app/voice_capture`) when
/// registered by a native mobile/desktop host, and falls back on macOS/Linux
/// desktop to bounded local CLI audio capture (`rec`/`sox`/`arecord`/`pw-record`)
/// writing strictly into an ephemeral temp directory that is removed on stop or
/// cancel. When neither backend is present, it reports
/// [MicrophonePermissionStatus.unavailable] honestly rather than crashing.
class PlatformMicrophoneRecorder implements MicrophoneRecorder {
  PlatformMicrophoneRecorder({
    MethodChannel? channel,
    bool? useDesktopCliFallback,
    Future<String?> Function(String executable)? resolveExecutable,
  }) : _channel = channel ?? const MethodChannel(voiceCaptureChannelName),
       _useDesktopCliFallback =
           useDesktopCliFallback ??
           (!kIsWeb && (Platform.isMacOS || Platform.isLinux)),
       _resolveExecutable = resolveExecutable ?? _defaultResolveExecutable;

  static const String voiceCaptureChannelName =
      'dev.turingagent.app/voice_capture';

  final MethodChannel _channel;
  final bool _useDesktopCliFallback;
  final Future<String?> Function(String executable) _resolveExecutable;

  bool _usingChannel = false;
  Process? _desktopProcess;
  Directory? _tempDir;
  File? _tempFile;
  Timer? _filePollTimer;
  DateTime? _startedAt;
  VoiceCaptureCapReason? _capReason;

  static Future<String?> _defaultResolveExecutable(String executable) async {
    try {
      final result = await Process.run('which', [executable]);
      if (result.exitCode == 0) {
        final resolved = (result.stdout as String? ?? '').trim();
        if (resolved.isNotEmpty) return resolved;
      }
    } on Object {
      // Fall through to standard Homebrew paths on macOS.
    }
    if (Platform.isMacOS) {
      for (final prefix in const ['/opt/homebrew/bin', '/usr/local/bin']) {
        final candidate = '$prefix/$executable';
        if (await File(candidate).exists()) {
          return candidate;
        }
      }
    }
    return null;
  }

  Future<List<String>?> _resolveDesktopCommand(
    String outPath,
    Duration maxDuration,
  ) async {
    if (!_useDesktopCliFallback) return null;
    final seconds = maxDuration.inSeconds.clamp(1, 600).toString();
    if (Platform.isMacOS) {
      final recBin = await _resolveExecutable('rec');
      if (recBin != null) {
        return [
          recBin,
          '-q',
          '-c',
          '1',
          '-r',
          '16000',
          '-b',
          '16',
          outPath,
          'trim',
          '0',
          seconds,
        ];
      }
      final soxBin = await _resolveExecutable('sox');
      if (soxBin != null) {
        return [
          soxBin,
          '-q',
          '-d',
          '-c',
          '1',
          '-r',
          '16000',
          '-b',
          '16',
          outPath,
          'trim',
          '0',
          seconds,
        ];
      }
      return null;
    }
    if (Platform.isLinux) {
      final arecordBin = await _resolveExecutable('arecord');
      if (arecordBin != null) {
        return [
          arecordBin,
          '-q',
          '-f',
          'S16_LE',
          '-r',
          '16000',
          '-c',
          '1',
          '-d',
          seconds,
          '-t',
          'wav',
          outPath,
        ];
      }
      final recBin = await _resolveExecutable('rec');
      if (recBin != null) {
        return [
          recBin,
          '-q',
          '-c',
          '1',
          '-r',
          '16000',
          '-b',
          '16',
          outPath,
          'trim',
          '0',
          seconds,
        ];
      }
    }
    return null;
  }

  MicrophonePermissionStatus _parsePermissionStatus(Object? raw) {
    return switch (raw) {
      'granted' => MicrophonePermissionStatus.granted,
      'denied' => MicrophonePermissionStatus.denied,
      'permanentlyDenied' ||
      'permanently_denied' => MicrophonePermissionStatus.permanentlyDenied,
      _ => MicrophonePermissionStatus.unavailable,
    };
  }

  @override
  Future<MicrophonePermissionStatus> checkPermission() async {
    try {
      final raw = await _channel.invokeMethod<Object?>('checkPermission');
      _usingChannel = true;
      return _parsePermissionStatus(raw);
    } on MissingPluginException {
      _usingChannel = false;
    } on PlatformException catch (error) {
      return _statusFromPlatformException(error);
    }
    if (_useDesktopCliFallback) {
      final cmd = await _resolveDesktopCommand(
        '/tmp/probe.wav',
        kDefaultMaxVoiceRecordingDuration,
      );
      if (cmd != null) {
        return MicrophonePermissionStatus.granted;
      }
    }
    return MicrophonePermissionStatus.unavailable;
  }

  @override
  Future<MicrophonePermissionStatus> requestPermission() async {
    try {
      final raw = await _channel.invokeMethod<Object?>('requestPermission');
      _usingChannel = true;
      return _parsePermissionStatus(raw);
    } on MissingPluginException {
      _usingChannel = false;
    } on PlatformException catch (error) {
      return _statusFromPlatformException(error);
    }
    return checkPermission();
  }

  MicrophonePermissionStatus _statusFromPlatformException(
    PlatformException error,
  ) {
    return switch (error.code) {
      'PERMISSION_DENIED' => MicrophonePermissionStatus.denied,
      'PERMISSION_PERMANENTLY_DENIED' =>
        MicrophonePermissionStatus.permanentlyDenied,
      _ => MicrophonePermissionStatus.unavailable,
    };
  }

  @override
  Future<void> start({
    required int maxBytes,
    required Duration maxDuration,
    required void Function(int estimatedBytes) onBytesUpdated,
    required void Function(VoiceCaptureCapReason reason) onCapReached,
  }) async {
    _startedAt = DateTime.now();
    _capReason = null;
    try {
      await _channel.invokeMethod<void>('start', {
        'maxBytes': maxBytes,
        'maxDurationMs': maxDuration.inMilliseconds,
        'sampleRateHz': 16000,
        'channels': 1,
        'mimeType': 'audio/wav',
      });
      _usingChannel = true;
      return;
    } on MissingPluginException {
      _usingChannel = false;
    } on PlatformException catch (error) {
      throw _exceptionFromPlatform(error);
    }

    if (!_useDesktopCliFallback) {
      throw const VoiceCaptureException(VoiceCaptureErrorKind.unavailable);
    }

    final dir = await Directory.systemTemp.createTemp('turing_mic_');
    final outFile = File('${dir.path}${Platform.pathSeparator}voice.wav');
    final command = await _resolveDesktopCommand(outFile.path, maxDuration);
    if (command == null) {
      await _cleanupDesktopFiles(dir);
      throw const VoiceCaptureException(VoiceCaptureErrorKind.unavailable);
    }

    _tempDir = dir;
    _tempFile = outFile;
    try {
      final proc = await Process.start(command.first, command.sublist(1));
      _desktopProcess = proc;
      _filePollTimer?.cancel();
      _filePollTimer = Timer.periodic(const Duration(milliseconds: 120), (
        _,
      ) async {
        try {
          if (await outFile.exists()) {
            final size = await outFile.length();
            onBytesUpdated(size);
            if (size >= maxBytes && _capReason == null) {
              _capReason = VoiceCaptureCapReason.maxBytes;
              onCapReached(VoiceCaptureCapReason.maxBytes);
            }
          }
        } on Object {
          // File may have been cleaned up concurrently on cancel/stop.
        }
      });
    } on Object catch (error) {
      await _cleanupDesktopFiles(dir);
      _tempDir = null;
      _tempFile = null;
      throw VoiceCaptureException(VoiceCaptureErrorKind.captureFailed, '$error');
    }
  }

  @override
  Future<RecordedAudioClip> stop() async {
    final elapsed = _startedAt == null
        ? Duration.zero
        : DateTime.now().difference(_startedAt!);
    _startedAt = null;
    if (_usingChannel) {
      try {
        final raw = await _channel.invokeMapMethod<String, Object?>('stop');
        final bytes = raw?['bytes'];
        if (bytes is! Uint8List || bytes.isEmpty) {
          throw const VoiceCaptureException(VoiceCaptureErrorKind.emptyClip);
        }
        final mimeType = (raw?['mimeType'] as String?)?.trim();
        final displayName = (raw?['displayName'] as String?)?.trim();
        final durationMs = (raw?['durationMs'] as int?) ?? elapsed.inMilliseconds;
        return RecordedAudioClip(
          bytes: bytes,
          mimeType: (mimeType == null || mimeType.isEmpty)
              ? 'audio/wav'
              : mimeType,
          displayName: (displayName == null || displayName.isEmpty)
              ? 'voice-note.wav'
              : displayName,
          duration: Duration(milliseconds: durationMs < 0 ? 0 : durationMs),
          capReason: _capReason,
        );
      } on PlatformException catch (error) {
        throw _exceptionFromPlatform(error);
      }
    }

    _filePollTimer?.cancel();
    _filePollTimer = null;
    final proc = _desktopProcess;
    _desktopProcess = null;
    final file = _tempFile;
    final dir = _tempDir;
    _tempFile = null;
    _tempDir = null;

    try {
      if (proc != null) {
        // Send SIGINT first so WAV headers flush cleanly before force-killing.
        proc.kill(ProcessSignal.sigint);
        try {
          await proc.exitCode.timeout(const Duration(seconds: 2));
        } on TimeoutException {
          proc.kill(ProcessSignal.sigkill);
          await proc.exitCode.timeout(
            const Duration(seconds: 1),
            onTimeout: () => -1,
          );
        }
      }
      if (file == null || !await file.exists()) {
        throw const VoiceCaptureException(VoiceCaptureErrorKind.emptyClip);
      }
      final bytes = await file.readAsBytes();
      if (bytes.isEmpty) {
        throw const VoiceCaptureException(VoiceCaptureErrorKind.emptyClip);
      }
      return RecordedAudioClip(
        bytes: Uint8List.fromList(bytes),
        mimeType: 'audio/wav',
        displayName: 'voice-note.wav',
        duration: elapsed,
        capReason: _capReason,
      );
    } finally {
      await _cleanupDesktopFiles(dir);
    }
  }

  @override
  Future<void> cancel() async {
    _startedAt = null;
    _capReason = null;
    _filePollTimer?.cancel();
    _filePollTimer = null;
    if (_usingChannel) {
      try {
        await _channel.invokeMethod<void>('cancel');
      } on Object {
        // Best-effort channel cancel.
      }
      return;
    }
    final proc = _desktopProcess;
    _desktopProcess = null;
    final dir = _tempDir;
    _tempFile = null;
    _tempDir = null;
    if (proc != null) {
      try {
        proc.kill(ProcessSignal.sigkill);
      } on Object {
        // Already exited.
      }
    }
    await _cleanupDesktopFiles(dir);
  }

  @override
  Future<void> dispose() async {
    await cancel();
  }

  VoiceCaptureException _exceptionFromPlatform(PlatformException error) {
    return switch (error.code) {
      'PERMISSION_DENIED' => VoiceCaptureException(
        VoiceCaptureErrorKind.permissionDenied,
        error.message ?? '',
      ),
      'PERMISSION_PERMANENTLY_DENIED' => VoiceCaptureException(
        VoiceCaptureErrorKind.permissionPermanentlyDenied,
        error.message ?? '',
      ),
      'UNAVAILABLE' => VoiceCaptureException(
        VoiceCaptureErrorKind.unavailable,
        error.message ?? '',
      ),
      _ => VoiceCaptureException(
        VoiceCaptureErrorKind.captureFailed,
        error.message ?? error.code,
      ),
    };
  }

  Future<void> _cleanupDesktopFiles(Directory? dir) async {
    if (dir == null) return;
    try {
      if (await dir.exists()) {
        await dir.delete(recursive: true);
      }
    } on Object {
      // Best-effort temp cleanup.
    }
  }
}

/// Manages push-to-talk and tap-to-record live microphone capture with bounded
/// duration and byte caps matching `AttachmentService`'s limits.
///
/// Transcriptions produced from captured clips are handed back to the composer
/// for review — this controller never auto-sends a message.
class VoiceCaptureController extends ChangeNotifier {
  VoiceCaptureController({
    MicrophoneRecorder? recorder,
    this.maxDuration = kDefaultMaxVoiceRecordingDuration,
    this.maxBytes = kMaxVoiceRecordingBytes,
    this.tickerInterval = const Duration(milliseconds: 100),
    DateTime Function()? now,
    this.onAutoCapReached,
  }) : _recorder = recorder ?? PlatformMicrophoneRecorder(),
       _now = now ?? DateTime.now;

  final MicrophoneRecorder _recorder;
  final Duration maxDuration;
  final int maxBytes;
  final Duration tickerInterval;
  final DateTime Function() _now;

  /// Optional callback invoked when a recording stops automatically because
  /// [maxDuration] or [maxBytes] was reached.
  void Function(RecordedAudioClip clip)? onAutoCapReached;

  VoiceCapturePhase _phase = VoiceCapturePhase.idle;
  MicrophonePermissionStatus _permissionStatus =
      MicrophonePermissionStatus.denied;
  Duration _elapsed = Duration.zero;
  int _recordedBytes = 0;
  VoiceCaptureCapReason? _capReason;
  VoiceCaptureErrorKind? _errorKind;
  String _errorDetail = '';
  bool _disposed = false;
  int _generation = 0;
  DateTime? _recordingStartedAt;
  Timer? _elapsedTimer;
  VoiceCancelToken? _activeTranscribeToken;
  bool _stopping = false;

  VoiceCapturePhase get phase => _phase;
  MicrophonePermissionStatus get permissionStatus => _permissionStatus;
  Duration get elapsed => _elapsed;
  int get recordedBytes => _recordedBytes;
  VoiceCaptureCapReason? get capReason => _capReason;
  VoiceCaptureErrorKind? get errorKind => _errorKind;
  String get errorDetail => _errorDetail;

  bool get isRecording => _phase == VoiceCapturePhase.recording;
  bool get isTranscribing => _phase == VoiceCapturePhase.transcribing;
  bool get isRequestingPermission =>
      _phase == VoiceCapturePhase.requestingPermission;
  bool get isBusy => isRecording || isTranscribing || isRequestingPermission;

  /// Auto-stop byte threshold leaving headroom for WAV header/tail flushing so
  /// capped recordings remain strictly within [maxBytes] rather than being
  /// discarded on stop.
  int get autoCapByteThreshold {
    if (maxBytes <= 0) return 0;
    final headroom = maxBytes ~/ 10;
    const maxHeadroom = 64 * 1024;
    final margin = headroom < maxHeadroom ? headroom : maxHeadroom;
    final threshold = maxBytes - margin;
    return threshold > 0 ? threshold : maxBytes;
  }

  double get progressFraction {
    final durationRatio = maxDuration.inMilliseconds <= 0
        ? 0.0
        : (_elapsed.inMilliseconds / maxDuration.inMilliseconds).clamp(0.0, 1.0);
    final bytesRatio = maxBytes <= 0
        ? 0.0
        : (_recordedBytes / maxBytes).clamp(0.0, 1.0);
    return durationRatio > bytesRatio ? durationRatio : bytesRatio;
  }

  /// Requests microphone permission explicitly and begins bounded live capture.
  /// Returns `true` when recording started successfully.
  Future<bool> startRecording() async {
    if (_disposed || isBusy) return false;
    final gen = ++_generation;
    _capReason = null;
    _errorKind = null;
    _errorDetail = '';
    _elapsed = Duration.zero;
    _recordedBytes = 0;
    _phase = VoiceCapturePhase.requestingPermission;
    _safeNotify();

    MicrophonePermissionStatus status;
    try {
      status = await _recorder.checkPermission();
      if (_disposed || gen != _generation) return false;
      if (status == MicrophonePermissionStatus.denied) {
        status = await _recorder.requestPermission();
        if (_disposed || gen != _generation) return false;
      }
    } on VoiceCaptureException catch (error) {
      if (_disposed || gen != _generation) return false;
      _applyCaptureError(error);
      return false;
    } on Object catch (error) {
      if (_disposed || gen != _generation) return false;
      _setError(VoiceCaptureErrorKind.captureFailed, '$error');
      return false;
    }

    _permissionStatus = status;
    switch (status) {
      case MicrophonePermissionStatus.granted:
        break;
      case MicrophonePermissionStatus.denied:
        _phase = VoiceCapturePhase.permissionDenied;
        _errorKind = VoiceCaptureErrorKind.permissionDenied;
        _safeNotify();
        return false;
      case MicrophonePermissionStatus.permanentlyDenied:
        _phase = VoiceCapturePhase.permissionDenied;
        _errorKind = VoiceCaptureErrorKind.permissionPermanentlyDenied;
        _safeNotify();
        return false;
      case MicrophonePermissionStatus.unavailable:
        _phase = VoiceCapturePhase.unavailable;
        _errorKind = VoiceCaptureErrorKind.unavailable;
        _safeNotify();
        return false;
    }

    try {
      await _recorder.start(
        maxBytes: autoCapByteThreshold,
        maxDuration: maxDuration,
        onBytesUpdated: (bytes) {
          if (_disposed || gen != _generation || !isRecording) return;
          _recordedBytes = bytes < 0 ? 0 : bytes;
          if (_recordedBytes >= autoCapByteThreshold) {
            unawaited(_handleAutoCap(gen, VoiceCaptureCapReason.maxBytes));
            return;
          }
          _safeNotify();
        },
        onCapReached: (reason) {
          if (_disposed || gen != _generation || !isRecording) return;
          unawaited(_handleAutoCap(gen, reason));
        },
      );
    } on VoiceCaptureException catch (error) {
      if (_disposed || gen != _generation) return false;
      _applyCaptureError(error);
      return false;
    } on Object catch (error) {
      if (_disposed || gen != _generation) return false;
      _setError(VoiceCaptureErrorKind.captureFailed, '$error');
      return false;
    }

    if (_disposed || gen != _generation) {
      unawaited(_recorder.cancel());
      return false;
    }

    _recordingStartedAt = _now();
    _elapsed = Duration.zero;
    _phase = VoiceCapturePhase.recording;
    _startElapsedTimer(gen);
    _safeNotify();
    return true;
  }

  void _startElapsedTimer(int gen) {
    _elapsedTimer?.cancel();
    _elapsedTimer = Timer.periodic(tickerInterval, (_) {
      if (_disposed || gen != _generation || !isRecording) {
        _elapsedTimer?.cancel();
        return;
      }
      final started = _recordingStartedAt;
      if (started == null) return;
      final current = _now().difference(started);
      _elapsed = current.isNegative ? Duration.zero : current;
      if (_elapsed >= maxDuration) {
        _elapsed = maxDuration;
        _elapsedTimer?.cancel();
        unawaited(_handleAutoCap(gen, VoiceCaptureCapReason.maxDuration));
        return;
      }
      _safeNotify();
    });
  }

  Future<void> _handleAutoCap(int gen, VoiceCaptureCapReason reason) async {
    if (_disposed || gen != _generation || !isRecording || _stopping) return;
    _capReason = reason;
    final clip = await stopRecording(forcedCapReason: reason);
    if (clip != null && !_disposed && onAutoCapReached != null) {
      onAutoCapReached!(clip);
    }
  }

  /// Stops the active recording and returns the bounded audio clip, or `null`
  /// if no recording was active or the clip failed size/empty validation.
  Future<RecordedAudioClip?> stopRecording({
    VoiceCaptureCapReason? forcedCapReason,
  }) async {
    if (_disposed || !isRecording || _stopping) return null;
    _stopping = true;
    final gen = _generation;
    _elapsedTimer?.cancel();
    _elapsedTimer = null;
    final effectiveCap = forcedCapReason ?? _capReason;

    try {
      final rawClip = await _recorder.stop();
      if (_disposed || gen != _generation) return null;
      if (rawClip.bytes.isEmpty) {
        _setError(VoiceCaptureErrorKind.emptyClip, '');
        return null;
      }
      if (rawClip.bytes.length > maxBytes) {
        _setError(
          VoiceCaptureErrorKind.oversizedClip,
          '${rawClip.bytes.length} > $maxBytes',
        );
        return null;
      }
      final clip = RecordedAudioClip(
        bytes: rawClip.bytes,
        mimeType: rawClip.mimeType,
        displayName: rawClip.displayName,
        duration: rawClip.duration > Duration.zero ? rawClip.duration : _elapsed,
        capReason: effectiveCap ?? rawClip.capReason,
      );
      _recordedBytes = clip.bytes.length;
      _capReason = clip.capReason;
      _phase = VoiceCapturePhase.idle;
      _safeNotify();
      return clip;
    } on VoiceCaptureException catch (error) {
      if (_disposed || gen != _generation) return null;
      _applyCaptureError(error);
      return null;
    } on Object catch (error) {
      if (_disposed || gen != _generation) return null;
      _setError(VoiceCaptureErrorKind.captureFailed, '$error');
      return null;
    } finally {
      if (gen == _generation) {
        _stopping = false;
        _recordingStartedAt = null;
      }
    }
  }

  /// Cancels any active recording or transcription immediately and discards
  /// unsent audio bytes.
  Future<void> cancel() async {
    if (_disposed) return;
    _generation++;
    _elapsedTimer?.cancel();
    _elapsedTimer = null;
    _recordingStartedAt = null;
    _stopping = false;

    final token = _activeTranscribeToken;
    _activeTranscribeToken = null;
    token?.cancel();

    final wasRecording = _phase == VoiceCapturePhase.recording;
    _phase = VoiceCapturePhase.idle;
    _elapsed = Duration.zero;
    _recordedBytes = 0;
    _capReason = null;
    _errorKind = null;
    _errorDetail = '';
    _safeNotify();

    if (wasRecording) {
      try {
        await _recorder.cancel();
      } on Object {
        // Best-effort recorder cleanup on cancel.
      }
    }
  }

  /// Routes a captured clip to local STT transcription under a cancellable
  /// [VoiceCancelToken]. Returns `null` if cancelled or superseded.
  Future<TranscribeAudioResult?> transcribeClip({
    required RecordedAudioClip clip,
    required Future<TranscribeAudioResult> Function(
      RecordedAudioClip clip,
      VoiceCancelToken cancelToken,
    )
    transcribe,
  }) async {
    if (_disposed) return null;
    if (clip.bytes.isEmpty) {
      _setError(VoiceCaptureErrorKind.emptyClip, '');
      return null;
    }
    if (clip.bytes.length > maxBytes) {
      _setError(
        VoiceCaptureErrorKind.oversizedClip,
        '${clip.bytes.length} > $maxBytes',
      );
      return null;
    }

    final gen = ++_generation;
    _activeTranscribeToken?.cancel();
    final token = VoiceCancelToken();
    _activeTranscribeToken = token;
    _phase = VoiceCapturePhase.transcribing;
    _errorKind = null;
    _errorDetail = '';
    _safeNotify();

    try {
      final result = await transcribe(clip, token);
      if (_disposed || gen != _generation || token.isCancelled) return null;
      _activeTranscribeToken = null;
      _phase = VoiceCapturePhase.idle;
      _safeNotify();
      return result;
    } on Object {
      if (_disposed || gen != _generation || token.isCancelled) return null;
      _activeTranscribeToken = null;
      _phase = VoiceCapturePhase.idle;
      _safeNotify();
      rethrow;
    }
  }

  /// Dismisses a non-busy permission, unavailable, or error banner.
  void clearFeedback() {
    if (_disposed || isBusy) return;
    _phase = VoiceCapturePhase.idle;
    _errorKind = null;
    _errorDetail = '';
    _capReason = null;
    _safeNotify();
  }

  void _applyCaptureError(VoiceCaptureException error) {
    switch (error.kind) {
      case VoiceCaptureErrorKind.permissionDenied:
        _permissionStatus = MicrophonePermissionStatus.denied;
        _phase = VoiceCapturePhase.permissionDenied;
        _errorKind = error.kind;
        _errorDetail = error.detail;
      case VoiceCaptureErrorKind.permissionPermanentlyDenied:
        _permissionStatus = MicrophonePermissionStatus.permanentlyDenied;
        _phase = VoiceCapturePhase.permissionDenied;
        _errorKind = error.kind;
        _errorDetail = error.detail;
      case VoiceCaptureErrorKind.unavailable:
        _permissionStatus = MicrophonePermissionStatus.unavailable;
        _phase = VoiceCapturePhase.unavailable;
        _errorKind = error.kind;
        _errorDetail = error.detail;
      case VoiceCaptureErrorKind.emptyClip:
      case VoiceCaptureErrorKind.oversizedClip:
      case VoiceCaptureErrorKind.captureFailed:
        _phase = VoiceCapturePhase.error;
        _errorKind = error.kind;
        _errorDetail = error.detail;
    }
    _safeNotify();
  }

  void _setError(VoiceCaptureErrorKind kind, String detail) {
    _phase = VoiceCapturePhase.error;
    _errorKind = kind;
    _errorDetail = detail;
    _safeNotify();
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
    _elapsedTimer?.cancel();
    _elapsedTimer = null;
    _activeTranscribeToken?.cancel();
    _activeTranscribeToken = null;
    unawaited(_recorder.dispose());
    super.dispose();
  }
}
