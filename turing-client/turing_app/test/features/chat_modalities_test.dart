import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:turing_flutter_app/features/chat/chat_screen.dart';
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

import '../support/no_automations_api.dart';
import '../support/no_external_agents_api.dart';
import '../support/no_integrations_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_telemetry_api.dart';

// Valid 1x1 transparent PNG.
final Uint8List _validPng = base64Decode(
  'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=',
);
final Uint8List _validWav = Uint8List.fromList(<int>[
  ...utf8.encode('RIFF'),
  40, 0, 0, 0,
  ...utf8.encode('WAVEfmt '),
  16, 0, 0, 0, 1, 0, 1, 0, 0x80, 0x3e, 0, 0, 0, 0x7d, 0, 0, 2, 0, 16, 0,
  ...utf8.encode('data'),
  4, 0, 0, 0, 0, 0, 0, 0,
]);

void main() {
  testWidgets('stages image attachment, discloses counts on remote send, and renders inline thumbnail', (
    tester,
  ) async {
    final events = StreamController<TuringEvent>(sync: true);
    final api = _ModalityFakeApi()
      ..initialMessages = [
        Message(
          messageId: 'msg_hist',
          role: 'user',
          content: 'Earlier diagram',
          sequence: 1,
          createdAt: DateTime.utc(2026, 12, 31),
          attachments: const [
            AttachmentSummary(
              attachmentId: 'att_hist',
              kind: AttachmentKind.image,
              mimeType: 'image/png',
              displayName: 'arch.png',
              sizeBytes: 68,
              width: 1,
              height: 1,
              metadataStripped: true,
            ),
          ],
        ),
      ]
      ..nextDisclosure = RemoteEgressDisclosure(
        challenge: 'chal-att-1',
        provider: 'openai_compatible',
        model: 'gpt-4o',
        endpoint: 'https://api.openai.com/v1',
        endpointHost: 'api.openai.com',
        dataCategories: const [
          EgressDataCategory.currentMessage,
          EgressDataCategory.conversationHistory,
          EgressDataCategory.attachments,
          EgressDataCategory.images,
        ],
        attachments: AttachmentEgressDisclosure(
          imageCount: 1,
          audioCount: 1,
          fileCount: 0,
          totalBytes: _validPng.length + _validWav.length,
          items: [
            AttachmentEgressItem(
              attachmentId: 'att_1',
              kind: 'image',
              mimeType: 'image/png',
              displayName: 'chart.png',
              sizeBytes: _validPng.length,
              metadataStripped: true,
            ),
            AttachmentEgressItem(
              attachmentId: 'att_2',
              kind: 'audio',
              mimeType: 'audio/wav',
              displayName: 'note.wav',
              sizeBytes: _validWav.length,
              hasTranscript: true,
            ),
          ],
        ),
        expiresAt: DateTime.utc(2026, 12, 31, 12),
      );

    await tester.pumpWidget(
      MaterialApp(
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: ChatScreen(
          sessionId: 'sess_mod',
          apiClient: api,
          eventSource: _FakeEvents(events.stream),
          modelProvider: 'openai_compatible',
          onPickAttachment: () async => PendingAttachmentInput(
            displayName: 'chart.png',
            declaredMimeType: 'image/png',
            bytes: _validPng,
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    // Historical image attachment chip and safe Image.memory render inline.
    expect(find.byKey(const ValueKey('message-attachment-att_hist')), findsOneWidget);
    expect(find.byType(Image), findsOneWidget);

    // Stage a new image attachment in the composer.
    await tester.tap(find.byKey(const Key('chat-attach-button')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('chat-staged-attachments')), findsOneWidget);
    expect(find.text('chart.png'), findsOneWidget);
    expect(find.text('EXIF stripped'), findsAtLeastNWidgets(1));

    // Tap Send (even with empty text, staged attachment enables sending).
    await tester.tap(find.byTooltip('Send'));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 250));

    // Remote egress dialog explicitly discloses image category + count + transcript presence.
    expect(find.byKey(const Key('egress-attachments-summary')), findsOneWidget);
    expect(find.textContaining('1 image'), findsOneWidget);
    expect(find.textContaining('includes transcript'), findsOneWidget);
    expect(find.text('Image attachments (vision)'), findsOneWidget);

    // Confirm Send inside the dialog.
    await tester.tap(find.widgetWithText(FilledButton, 'Send'));
    await tester.pumpAndSettle();

    expect(api.lastSentAttachmentIds, ['att_1']);
    expect(find.byKey(const Key('chat-staged-attachments')), findsNothing);

    await tester.pumpWidget(const SizedBox.shrink());
    unawaited(events.close());
  });

  testWidgets('local-first voice degrades cleanly when unconfigured, transcribes, speaks, and cancels', (
    tester,
  ) async {
    final events = StreamController<TuringEvent>(sync: true);
    // 1. Unconfigured fallback.
    final unconfiguredApi = _ModalityFakeApi()
      ..voiceCaps = const VoiceCapabilities(
        sttAvailable: false,
        ttsAvailable: false,
        statusDetail: 'Local voice is not configured.',
      );
    await tester.pumpWidget(
      MaterialApp(
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: ChatScreen(
          sessionId: 'sess_v1',
          apiClient: unconfiguredApi,
          eventSource: _FakeEvents(events.stream),
        ),
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('chat-voice-button')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('chat-voice-banner')), findsOneWidget);
    expect(find.text('Local voice is not configured.'), findsOneWidget);

    // 2. Configured local STT + TTS + cancellation.
    final events2 = StreamController<TuringEvent>(sync: true);
    final sttCompleter = Completer<TranscribeAudioResult>();
    final played = <Uint8List>[];
    final voiceApi = _ModalityFakeApi()
      ..voiceCaps = const VoiceCapabilities(
        sttAvailable: true,
        ttsAvailable: true,
        sttModel: 'whisper-local',
        ttsModel: 'kokoro',
      )
      ..initialMessages = [
        Message(
          messageId: 'msg_reply',
          role: 'assistant',
          content: 'Hello from local Turing.',
          sequence: 1,
          createdAt: DateTime.utc(2026, 12, 31),
        ),
      ]
      ..pendingTranscribe = sttCompleter;

    await tester.pumpWidget(
      MaterialApp(
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: ChatScreen(
          key: const ValueKey('sess_v2'),
          sessionId: 'sess_v2',
          apiClient: voiceApi,
          eventSource: _FakeEvents(events2.stream),
          onCaptureAudio: () async => PendingAttachmentInput(
            displayName: 'clip.wav',
            declaredMimeType: 'audio/wav',
            bytes: _validWav,
          ),
          onPlayAudio: (bytes, _) async => played.add(bytes),
        ),
      ),
    );
    await tester.pumpAndSettle();

    // Start local transcription and interrupt/cancel it mid-flight.
    await tester.tap(find.byKey(const Key('chat-voice-button')));
    await tester.pump();
    await tester.pump();
    expect(find.byKey(const Key('chat-voice-cancel')), findsOneWidget);
    await tester.tap(find.byKey(const Key('chat-voice-cancel')));
    await tester.pump();
    expect(voiceApi.voiceCancelCount, 1);
    expect(find.text('Voice operation stopped.'), findsOneWidget);
    // Late completion after cancellation must be ignored.
    sttCompleter.complete(
      const TranscribeAudioResult(transcript: 'stale transcript'),
    );
    await tester.pumpAndSettle();
    expect(find.text('stale transcript'), findsNothing);

    // Now test TTS Read aloud on the assistant reply.
    await tester.tap(find.byKey(const Key('chat-speak-message-msg_reply')));
    await tester.pumpAndSettle();
    expect(played, hasLength(1));

    await tester.pumpWidget(const SizedBox.shrink());
    unawaited(events.close());
    unawaited(events2.close());
  });
}

class _FakeEvents implements TuringEventSource {
  _FakeEvents(this._stream);
  final Stream<TuringEvent> _stream;
  @override
  Stream<TuringEvent> connect({required String sessionId, int? lastSequence}) =>
      _stream;
  @override
  Future<void> close() async {}
}

class _ModalityFakeApi extends TuringApi
    with
        NoAutomationsApi,
        NoExternalAgentsApi,
        NoIntegrationsApi,
        NoSessionLifecycleApi,
        NoSkillsApi,
        NoTelemetryApi {
  List<Message> initialMessages = const [];
  VoiceCapabilities voiceCaps = const VoiceCapabilities();
  RemoteEgressDisclosure? nextDisclosure;
  Completer<TranscribeAudioResult>? pendingTranscribe;
  List<String> lastSentAttachmentIds = const [];
  int voiceCancelCount = 0;
  int _attCounter = 0;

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
  }) async => {'runId': 'run_1'};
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
    title: 'Modalities',
    status: SessionStatus.active,
    updatedAt: DateTime.utc(2026, 12, 31),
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
  Future<Attachment> uploadAttachment({
    required String sessionId,
    required String displayName,
    required Uint8List content,
    String declaredMimeType = '',
    AttachmentRetention retention = AttachmentRetention.unspecified,
  }) async {
    _attCounter++;
    return Attachment(
      attachmentId: 'att_$_attCounter',
      sessionId: sessionId,
      kind: declaredMimeType.startsWith('audio/')
          ? AttachmentKind.audio
          : AttachmentKind.image,
      mimeType: declaredMimeType.isEmpty ? 'image/png' : declaredMimeType,
      displayName: displayName,
      sizeBytes: content.length,
      sha256: 'deadbeef',
      metadataStripped: declaredMimeType == 'image/png',
    );
  }

  @override
  Future<AttachmentContent> getAttachment({
    required String sessionId,
    required String attachmentId,
    bool includeContent = true,
  }) async {
    return AttachmentContent(
      attachment: Attachment(
        attachmentId: attachmentId,
        sessionId: sessionId,
        kind: AttachmentKind.image,
        mimeType: 'image/png',
        displayName: 'arch.png',
        sizeBytes: _validPng.length,
        sha256: 'deadbeef',
      ),
      bytes: _validPng,
    );
  }

  @override
  Future<void> deleteAttachment({
    required String sessionId,
    required String attachmentId,
  }) async {}

  @override
  Future<RemoteEgressDisclosure?> prepareRemoteEgressWithAttachments({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
    MemoryControl? memoryControl,
    List<String> attachmentIds = const [],
    String? localEngineId,
  }) async => nextDisclosure;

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
    lastSentAttachmentIds = List<String>.from(attachmentIds);
    return {'runId': 'run_att_1'};
  }

  @override
  Future<VoiceCapabilities> getVoiceCapabilities() async => voiceCaps;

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
    cancelToken?.onCancel(() => voiceCancelCount++);
    if (pendingTranscribe != null) {
      return pendingTranscribe!.future;
    }
    return const TranscribeAudioResult(transcript: 'hello local voice', durationMs: 42);
  }

  @override
  Future<SpeechSynthesisResult> synthesizeSpeech({
    required String sessionId,
    required String text,
    String voice = '',
    String format = 'wav',
    VoiceCancelToken? cancelToken,
  }) async {
    cancelToken?.onCancel(() => voiceCancelCount++);
    return SpeechSynthesisResult(audioBytes: _validWav, mimeType: 'audio/wav', durationMs: 12);
  }
}
