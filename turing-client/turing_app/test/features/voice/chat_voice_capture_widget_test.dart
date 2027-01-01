import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/chat/chat_screen.dart';
import 'package:turing_flutter_app/features/voice/audio_playback_controller.dart';
import 'package:turing_flutter_app/features/voice/voice_capture_controller.dart';
import 'package:turing_flutter_app/l10n/app_localizations_delegates.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/attachment.dart';
import 'package:turing_flutter_app/models/memory.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/model_provider.dart';
import 'package:turing_flutter_app/models/remote_egress.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_deletion.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/event_source.dart';

import '../../support/no_automations_api.dart';
import '../../support/no_external_agents_api.dart';
import '../../support/no_integrations_api.dart';
import '../../support/no_session_lifecycle_api.dart';
import '../../support/no_skills_api.dart';
import '../../support/no_telemetry_api.dart';

final Uint8List _validWav = Uint8List.fromList(<int>[
  ...utf8.encode('RIFF'),
  40, 0, 0, 0,
  ...utf8.encode('WAVEfmt '),
  16, 0, 0, 0, 1, 0, 1, 0, 0x80, 0x3e, 0, 0, 0, 0x7d, 0, 0, 2, 0, 16, 0,
  ...utf8.encode('data'),
  4, 0, 0, 0, 0, 0, 0, 0,
]);

void main() {
  testWidgets(
    'shows honest permission-denied feedback with audio-file fallback and makes zero backend calls',
    (tester) async {
      final events = StreamController<TuringEvent>(sync: true);
      final api = _VoiceFakeApi();
      final recorder = _WidgetFakeRecorder()
        ..checkStatus = MicrophonePermissionStatus.denied
        ..requestStatus = MicrophonePermissionStatus.denied;
      final capture = VoiceCaptureController(recorder: recorder);
      addTearDown(() {
        capture.dispose();
        unawaited(events.close());
      });

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: ChatScreen(
            sessionId: 'sess_perm',
            apiClient: api,
            eventSource: _FakeEventSource(events.stream),
            voiceCaptureController: capture,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('chat-voice-button')));
      await tester.pumpAndSettle();

      expect(find.byKey(const Key('voice-permission-banner')), findsOneWidget);
      expect(
        find.textContaining('Microphone permission was denied'),
        findsOneWidget,
      );
      expect(
        find.byKey(const Key('voice-import-audio-fallback')),
        findsOneWidget,
      );
      expect(api.transcribeCalls, 0);
      expect(api.sendCalls, 0);

      await tester.pumpWidget(const SizedBox.shrink());
    },
  );

  testWidgets(
    'records live audio, updates elapsed timer, cancels cleanly without calling backend',
    (tester) async {
      final events = StreamController<TuringEvent>(sync: true);
      final api = _VoiceFakeApi();
      var now = DateTime.utc(2027, 1, 1, 12, 0, 0);
      final recorder = _WidgetFakeRecorder();
      final capture = VoiceCaptureController(
        recorder: recorder,
        maxDuration: const Duration(seconds: 60),
        tickerInterval: const Duration(milliseconds: 50),
        now: () => now,
      );
      addTearDown(() {
        capture.dispose();
        unawaited(events.close());
      });

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: ChatScreen(
            sessionId: 'sess_cancel',
            apiClient: api,
            eventSource: _FakeEventSource(events.stream),
            voiceCaptureController: capture,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('chat-voice-button')));
      await tester.pump();
      expect(find.byKey(const Key('voice-recording-bar')), findsOneWidget);
      expect(find.byKey(const Key('voice-recording-timer')), findsOneWidget);

      now = now.add(const Duration(seconds: 5));
      await tester.pump(const Duration(milliseconds: 100));
      expect(find.text('00:05 / 01:00'), findsOneWidget);

      await tester.tap(find.byKey(const Key('voice-recording-cancel')));
      await tester.pumpAndSettle();

      expect(find.byKey(const Key('voice-recording-bar')), findsNothing);
      expect(recorder.cancelCalls, 1);
      expect(api.transcribeCalls, 0);
      expect(api.sendCalls, 0);

      await tester.pumpWidget(const SizedBox.shrink());
    },
  );

  testWidgets(
    'stop-and-transcribe populates composer for review without auto-sending',
    (tester) async {
      final events = StreamController<TuringEvent>(sync: true);
      final api = _VoiceFakeApi()..nextTranscript = 'Check tomorrow morning calendar';
      final recorder = _WidgetFakeRecorder();
      final capture = VoiceCaptureController(recorder: recorder);
      addTearDown(() {
        capture.dispose();
        unawaited(events.close());
      });

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: ChatScreen(
            sessionId: 'sess_transcribe',
            apiClient: api,
            eventSource: _FakeEventSource(events.stream),
            voiceCaptureController: capture,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('chat-voice-button')));
      await tester.pump();
      expect(find.byKey(const Key('voice-recording-bar')), findsOneWidget);

      await tester.tap(
        find.byKey(const Key('voice-recording-stop-transcribe')),
      );
      await tester.pumpAndSettle();

      expect(api.transcribeCalls, 1);
      expect(api.lastTranscribeRetention, AttachmentRetention.ephemeral);
      expect(api.lastStageAttachment, isTrue);
      // Transcript lands in the composer for review and NEVER auto-sends.
      expect(api.sendCalls, 0);
      final composer = tester.widget<TextField>(find.byType(TextField));
      expect(composer.controller?.text, 'Check tomorrow morning calendar');
      expect(find.textContaining('review before sending'), findsOneWidget);
      expect(find.byKey(const Key('chat-staged-attachments')), findsOneWidget);

      await tester.pumpWidget(const SizedBox.shrink());
    },
  );

  testWidgets(
    'hitting maxDuration auto-caps recording and transcribes to composer without auto-sending',
    (tester) async {
      final events = StreamController<TuringEvent>(sync: true);
      final api = _VoiceFakeApi()..nextTranscript = 'Bounded voice memo';
      var now = DateTime.utc(2027, 1, 1, 12, 0, 0);
      final recorder = _WidgetFakeRecorder();
      final capture = VoiceCaptureController(
        recorder: recorder,
        maxDuration: const Duration(seconds: 2),
        tickerInterval: const Duration(milliseconds: 50),
        now: () => now,
      );
      addTearDown(() {
        capture.dispose();
        unawaited(events.close());
      });

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: ChatScreen(
            sessionId: 'sess_cap',
            apiClient: api,
            eventSource: _FakeEventSource(events.stream),
            voiceCaptureController: capture,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('chat-voice-button')));
      await tester.pump();
      expect(find.byKey(const Key('voice-recording-bar')), findsOneWidget);

      now = now.add(const Duration(seconds: 3));
      await tester.pump(const Duration(milliseconds: 100));
      await tester.pumpAndSettle();

      expect(api.transcribeCalls, 1);
      expect(api.sendCalls, 0);
      final composer = tester.widget<TextField>(find.byType(TextField));
      expect(composer.controller?.text, 'Bounded voice memo');
      expect(find.textContaining('maximum duration'), findsOneWidget);
      expect(find.textContaining('review before sending'), findsOneWidget);

      await tester.pumpWidget(const SizedBox.shrink());
    },
  );

  testWidgets(
    'hold-to-talk long press starts recording and release stops and transcribes for review',
    (tester) async {
      final events = StreamController<TuringEvent>(sync: true);
      final api = _VoiceFakeApi()..nextTranscript = 'Push to talk note';
      final recorder = _WidgetFakeRecorder();
      final capture = VoiceCaptureController(recorder: recorder);
      addTearDown(() {
        capture.dispose();
        unawaited(events.close());
      });

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: ChatScreen(
            sessionId: 'sess_ptt',
            apiClient: api,
            eventSource: _FakeEventSource(events.stream),
            voiceCaptureController: capture,
          ),
        ),
      );
      await tester.pumpAndSettle();

      final buttonCenter = tester.getCenter(
        find.byKey(const Key('chat-voice-button')),
      );
      final gesture = await tester.startGesture(buttonCenter);
      await tester.pump(const Duration(milliseconds: 600));
      expect(find.byKey(const Key('voice-recording-bar')), findsOneWidget);

      await gesture.up();
      await tester.pumpAndSettle();

      expect(api.transcribeCalls, 1);
      expect(api.sendCalls, 0);
      final composer = tester.widget<TextField>(find.byType(TextField));
      expect(composer.controller?.text, 'Push to talk note');

      await tester.pumpWidget(const SizedBox.shrink());
    },
  );

  testWidgets(
    'in-chat TTS playback displays live playing timer and stops cleanly on interrupt',
    (tester) async {
      final events = StreamController<TuringEvent>(sync: true);
      final api = _VoiceFakeApi()
        ..initialMessages = [
          Message(
            messageId: 'msg_tts',
            role: 'assistant',
            content: 'Here is your daily summary.',
            sequence: 1,
            createdAt: DateTime.utc(2027, 1, 1),
          ),
        ];
      final playCompleter = Completer<bool>();
      final player = _WidgetFakePlayer(pendingPlay: playCompleter);
      final playback = AudioPlaybackController(
        player: player,
        tickerInterval: const Duration(milliseconds: 50),
      );
      addTearDown(() {
        playback.dispose();
        unawaited(events.close());
      });

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: ChatScreen(
            sessionId: 'sess_tts',
            apiClient: api,
            eventSource: _FakeEventSource(events.stream),
            audioPlaybackController: playback,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('chat-speak-message-msg_tts')));
      await tester.pump();
      await tester.pump();

      expect(
        find.byKey(const Key('chat-speak-elapsed-msg_tts')),
        findsOneWidget,
      );
      expect(find.byKey(const Key('chat-voice-cancel')), findsOneWidget);

      // Interrupt playback via the inline assistant message button.
      await tester.tap(find.byKey(const Key('chat-speak-message-msg_tts')));
      await tester.pumpAndSettle();

      expect(find.byKey(const Key('chat-speak-elapsed-msg_tts')), findsNothing);
      expect(player.stopCalls, greaterThanOrEqualTo(1));

      await tester.pumpWidget(const SizedBox.shrink());
    },
  );

  testWidgets(
    'releasing hold-to-talk during async permission check cancels immediately and never leaves mic open',
    (tester) async {
      final events = StreamController<TuringEvent>(sync: true);
      final api = _VoiceFakeApi();
      final permissionGate = Completer<MicrophonePermissionStatus>();
      final recorder = _WidgetFakeRecorder()..pendingCheck = permissionGate;
      final capture = VoiceCaptureController(recorder: recorder);
      addTearDown(() {
        capture.dispose();
        unawaited(events.close());
      });

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: ChatScreen(
            sessionId: 'sess_early_release',
            apiClient: api,
            eventSource: _FakeEventSource(events.stream),
            voiceCaptureController: capture,
          ),
        ),
      );
      await tester.pumpAndSettle();

      final buttonCenter = tester.getCenter(
        find.byKey(const Key('chat-voice-button')),
      );
      final gesture = await tester.startGesture(buttonCenter);
      await tester.pump(const Duration(milliseconds: 600));
      expect(capture.isRequestingPermission, isTrue);

      // User releases hold BEFORE OS permission dialog finishes.
      await gesture.up();
      await tester.pump();
      permissionGate.complete(MicrophonePermissionStatus.granted);
      await tester.pumpAndSettle();

      expect(capture.isRecording, isFalse);
      expect(find.byKey(const Key('voice-recording-bar')), findsNothing);
      expect(api.transcribeCalls, 0);

      await tester.pumpWidget(const SizedBox.shrink());
    },
  );

  testWidgets(
    'backgrounding app while recording cancels mic immediately',
    (tester) async {
      final events = StreamController<TuringEvent>(sync: true);
      final api = _VoiceFakeApi();
      final recorder = _WidgetFakeRecorder();
      final capture = VoiceCaptureController(recorder: recorder);
      addTearDown(() {
        capture.dispose();
        unawaited(events.close());
      });

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: ChatScreen(
            sessionId: 'sess_bg',
            apiClient: api,
            eventSource: _FakeEventSource(events.stream),
            voiceCaptureController: capture,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('chat-voice-button')));
      await tester.pump();
      expect(capture.isRecording, isTrue);

      tester.binding.handleAppLifecycleStateChanged(AppLifecycleState.paused);
      await tester.pumpAndSettle();

      expect(capture.isRecording, isFalse);
      expect(recorder.cancelCalls, 1);

      await tester.pumpWidget(const SizedBox.shrink());
    },
  );

  testWidgets(
    'Read aloud during in-flight transcription cancels STT cleanly without stranding busy spinner',
    (tester) async {
      final events = StreamController<TuringEvent>(sync: true);
      final sttCompleter = Completer<TranscribeAudioResult>();
      final api = _VoiceFakeApi()
        ..pendingTranscribe = sttCompleter
        ..initialMessages = [
          Message(
            messageId: 'msg_read_over_stt',
            role: 'assistant',
            content: 'Interrupting transcription safely.',
            sequence: 1,
            createdAt: DateTime.utc(2027, 1, 1),
          ),
        ];
      final recorder = _WidgetFakeRecorder();
      final capture = VoiceCaptureController(recorder: recorder);
      final player = _WidgetFakePlayer();
      final playback = AudioPlaybackController(player: player);
      addTearDown(() {
        capture.dispose();
        playback.dispose();
        unawaited(events.close());
      });

      await tester.pumpWidget(
        MaterialApp(
          localizationsDelegates: appLocalizationsDelegates,
          supportedLocales: AppLocalizations.supportedLocales,
          home: ChatScreen(
            sessionId: 'sess_tts_over_stt',
            apiClient: api,
            eventSource: _FakeEventSource(events.stream),
            voiceCaptureController: capture,
            audioPlaybackController: playback,
          ),
        ),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('chat-voice-button')));
      await tester.pump();
      await tester.tap(
        find.byKey(const Key('voice-recording-stop-transcribe')),
      );
      await tester.pump();
      expect(capture.isTranscribing, isTrue);

      // Tap Read aloud while STT is still in flight.
      await tester.tap(
        find.byKey(const Key('chat-speak-message-msg_read_over_stt')),
      );
      await tester.pumpAndSettle();

      expect(api.transcribeCancelCount, 1);
      expect(capture.isTranscribing, isFalse);
      expect(find.byKey(const Key('chat-voice-cancel')), findsNothing);
      expect(find.textContaining('Speech played locally'), findsOneWidget);

      // Late STT result after TTS interruption is ignored.
      sttCompleter.complete(
        const TranscribeAudioResult(transcript: 'stale interrupted speech'),
      );
      await tester.pumpAndSettle();
      final composer = tester.widget<TextField>(find.byType(TextField));
      expect(composer.controller?.text, isEmpty);

      await tester.pumpWidget(const SizedBox.shrink());
    },
  );
}

class _WidgetFakeRecorder implements MicrophoneRecorder {
  MicrophonePermissionStatus checkStatus = MicrophonePermissionStatus.granted;
  MicrophonePermissionStatus requestStatus = MicrophonePermissionStatus.granted;
  Completer<MicrophonePermissionStatus>? pendingCheck;
  int cancelCalls = 0;

  @override
  Future<MicrophonePermissionStatus> checkPermission() async {
    if (pendingCheck != null) return pendingCheck!.future;
    return checkStatus;
  }

  @override
  Future<MicrophonePermissionStatus> requestPermission() async => requestStatus;

  @override
  Future<void> start({
    required int maxBytes,
    required Duration maxDuration,
    required void Function(int estimatedBytes) onBytesUpdated,
    required void Function(VoiceCaptureCapReason reason) onCapReached,
  }) async {
    onBytesUpdated(_validWav.length);
  }

  @override
  Future<RecordedAudioClip> stop() async => RecordedAudioClip(
    bytes: _validWav,
    mimeType: 'audio/wav',
    displayName: 'voice-note.wav',
    duration: const Duration(seconds: 2),
  );

  @override
  Future<void> cancel() async {
    cancelCalls++;
  }

  @override
  Future<void> dispose() async {}
}

class _WidgetFakePlayer implements PlatformAudioPlayer {
  _WidgetFakePlayer({this.pendingPlay});

  final Completer<bool>? pendingPlay;
  int stopCalls = 0;

  @override
  Future<bool> play(
    Uint8List audioBytes,
    String mimeType, {
    required VoiceCancelToken cancelToken,
  }) async {
    if (pendingPlay != null) {
      cancelToken.onCancel(() {
        if (!pendingPlay!.isCompleted) pendingPlay!.complete(false);
      });
      return pendingPlay!.future;
    }
    return !cancelToken.isCancelled;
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

class _FakeEventSource implements TuringEventSource {
  _FakeEventSource(this._stream);
  final Stream<TuringEvent> _stream;

  @override
  Stream<TuringEvent> connect({required String sessionId, int? lastSequence}) =>
      _stream;

  @override
  Future<void> close() async {}
}

class _VoiceFakeApi extends TuringApi
    with
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoIntegrationsApi,
        NoSessionLifecycleApi,
        NoSkillsApi,
        NoTelemetryApi {
  List<Message> initialMessages = const [];
  String nextTranscript = 'hello local voice';
  Completer<TranscribeAudioResult>? pendingTranscribe;
  int transcribeCalls = 0;
  int transcribeCancelCount = 0;
  int sendCalls = 0;
  AttachmentRetention? lastTranscribeRetention;
  bool? lastStageAttachment;

  @override
  Future<Map<String, dynamic>> createSession({String? title}) async => {};
  @override
  Future<List<Message>> listMessages({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async => initialMessages;
  @override
  Future<TuringEventPage> listEvents({
    required String sessionId,
    int? after,
    int limit = 500,
  }) async => const TuringEventPage(events: [], latestSequence: 0);
  @override
  Future<List<SearchHit>> searchMessages({
    required String query,
    int limit = 50,
  }) async => const [];
  @override
  Future<Map<String, dynamic>> sendMessage({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    String? idempotencyKey,
  }) async {
    sendCalls++;
    return {'runId': 'run_1'};
  }

  @override
  Future<Map<String, dynamic>> sendMessageWithAttachments({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
    RemoteEgressConsent? consent,
    MemoryControl? memoryControl,
    List<String> attachmentIds = const [],
    String? localEngineId,
  }) async {
    sendCalls++;
    return {'runId': 'run_att_1'};
  }

  @override
  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  }) async => {};
  @override
  Future<List<ToolDescriptor>> listTools() async => const [];
  @override
  Future<List<AgentDescriptor>> listAgents() async => const [];
  @override
  Future<List<Session>> listSessions({int limit = 50, String? after}) async =>
      const [];
  @override
  Future<Session> getSession({required String sessionId}) async => Session(
    sessionId: sessionId,
    title: 'Voice Test',
    status: SessionStatus.active,
    updatedAt: DateTime.utc(2027, 1, 1),
  );
  @override
  Future<SessionDeletionReceipt> deleteSession({
    required String sessionId,
  }) async => SessionDeletionReceipt(
    sessionId: sessionId,
    state: SessionDeletionState.completed,
    lifecycleVersion: 1,
    retryable: false,
    errorCode: '',
    terminalSequence: 1,
    runCount: 0,
    messageCount: 0,
    retainedLegacyArtifactCount: 0,
  );

  @override
  Future<VoiceCapabilities> getVoiceCapabilities() async =>
      const VoiceCapabilities(
        sttAvailable: true,
        ttsAvailable: true,
        sttModel: 'whisper-local',
        ttsModel: 'kokoro',
        localOnly: true,
        ephemeralAudioTtlSeconds: 300,
      );

  @override
  Future<TranscribeAudioResult> transcribeAudio({
    required String sessionId,
    String? attachmentId,
    String displayName = '',
    String declaredMimeType = '',
    Uint8List? audioContent,
    String language = '',
    bool stageAttachment = false,
    AttachmentRetention retention = AttachmentRetention.ephemeral,
    VoiceCancelToken? cancelToken,
  }) async {
    transcribeCalls++;
    lastTranscribeRetention = retention;
    lastStageAttachment = stageAttachment;
    cancelToken?.onCancel(() => transcribeCancelCount++);
    if (pendingTranscribe != null) {
      return pendingTranscribe!.future;
    }
    return TranscribeAudioResult(
      transcript: nextTranscript,
      durationMs: 42,
      attachment: stageAttachment
          ? Attachment(
              attachmentId: 'att_voice_$transcribeCalls',
              sessionId: sessionId,
              kind: AttachmentKind.audio,
              mimeType: declaredMimeType.isEmpty
                  ? 'audio/wav'
                  : declaredMimeType,
              displayName: displayName.isEmpty ? 'voice-note.wav' : displayName,
              sizeBytes: audioContent?.length ?? 0,
              sha256: 'deadbeef',
              retention: retention,
              transcript: nextTranscript,
            )
          : null,
    );
  }

  @override
  Future<SpeechSynthesisResult> synthesizeSpeech({
    required String sessionId,
    required String text,
    String voice = '',
    String format = 'wav',
    VoiceCancelToken? cancelToken,
  }) async => SpeechSynthesisResult(
    audioBytes: _validWav,
    mimeType: 'audio/wav',
    durationMs: 18,
  );
}
