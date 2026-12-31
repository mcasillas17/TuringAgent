import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:grpc/grpc.dart' as grpc;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as timestamppb;
import 'package:turing_flutter_app/generated/turing/v1/chat.pb.dart' as chatpb;
import 'package:turing_flutter_app/generated/turing/v1/chat.pbgrpc.dart'
    as chatgrpc;
import 'package:turing_flutter_app/generated/turing/v1/common.pb.dart'
    as commonpb;
import 'package:turing_flutter_app/generated/turing/v1/memory.pb.dart'
    as memorypb;
import 'package:turing_flutter_app/generated/turing/v1/memory.pbgrpc.dart'
    as memorygrpc;
import 'package:turing_flutter_app/models/memory.dart';
import 'package:turing_flutter_app/models/remote_egress.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/grpc_client.dart';

void main() {
  Future<TuringGrpcApi> connect(grpc.Service service) async {
    final server = grpc.Server.create(services: [service]);
    await server.serve(address: '127.0.0.1', port: 0);
    final channel = grpc.ClientChannel(
      '127.0.0.1',
      port: server.port!,
      options: const grpc.ChannelOptions(
        credentials: grpc.ChannelCredentials.insecure(),
      ),
    );
    addTearDown(() async {
      await channel.shutdown();
      await server.shutdown();
    });
    return TuringGrpcApi(
      baseUrl: 'http://127.0.0.1:${server.port}',
      apiKey: 'client-key',
      channel: channel,
    );
  }

  test(
    'listMemoryState maps settings, documents, tiers and proposals',
    () async {
      final api = await connect(_MemoryService());

      final state = await api.listMemoryState();

      expect(state.settings.enabled, isTrue);
      expect(state.settings.vaultRoot, '/memory');
      expect(state.settings.vaultWritable, isTrue);
      expect(state.persona.content, '# Persona\n\nBe direct.\n');
      expect(state.persona.contentHash, 'sha256:persona');
      expect(state.persona.status, MemoryNoteStatus.unmanaged);
      expect(state.profile.contentHash, 'sha256:profile');
      expect(state.profile.unavailableReason, MemoryUnavailableReason.none);
      expect(state.tiers.map((tier) => tier.tier), [
        MemoryTier.persona,
        MemoryTier.profile,
        MemoryTier.belief,
      ]);
      expect(state.notes.single.title, 'Ada');
      expect(state.notes.single.provenance.single.withdrawn, isTrue);
      expect(state.candidates.single.candidateId, 'cand-1');
      expect(state.candidates.single.managed, isTrue);
      expect(state.candidates.single.content, 'They bike to work.');
      expect(state.candidates.single.createdAt, isNotNull);
    },
  );

  test('the pinned documents are saved under compare-and-set', () async {
    final service = _MemoryService();
    final api = await connect(service);

    final persona = await api.saveMemoryPersona(
      content: '# Persona\n\nBe warmer.\n',
      expectedContentHash: 'sha256:persona',
    );
    final profile = await api.saveMemoryProfile(
      content: '# Profile\n\nBikes to work.\n',
      expectedContentHash: 'sha256:profile',
    );

    expect(service.personaSaves.single.content, '# Persona\n\nBe warmer.\n');
    expect(service.personaSaves.single.expectedContentHash, 'sha256:persona');
    expect(
      service.profileSaves.single.content,
      '# Profile\n\nBikes to work.\n',
    );
    expect(service.profileSaves.single.expectedContentHash, 'sha256:profile');
    expect(persona.content, '# Persona\n\nBe warmer.\n');
    expect(profile.content, '# Profile\n\nBikes to work.\n');
  });

  test('decisions forward the hash the user read', () async {
    final service = _MemoryService();
    final api = await connect(service);

    await api.promoteMemoryCandidate(
      candidateId: 'cand-1',
      expectedCandidateHash: 'sha256:file-1',
    );
    await api.rejectMemoryCandidate(
      candidateId: 'cand-2',
      expectedCandidateHash: 'sha256:file-2',
    );
    await api.applyMemoryProfile(
      candidateId: 'cand-3',
      content: '# Profile\n\nApplied.\n',
      expectedContentHash: 'sha256:profile',
      expectedCandidateHash: 'sha256:file-3',
    );

    expect(service.promotions.single.candidateId, 'cand-1');
    expect(service.applies.single.candidateId, 'cand-3');
    // An apply names two documents: the profile it replaces, and the proposal
    // its result was composed from.
    expect(service.applies.single.expectedContentHash, 'sha256:profile');
    expect(service.applies.single.expectedCandidateHash, 'sha256:file-3');
    // A promotion and a rejection name one: the exact inbox bytes the decision
    // was made against. A client that dropped it would have the server accept a
    // decision about a proposal that had since been rewritten in the vault.
    expect(service.promotions.single.expectedCandidateHash, 'sha256:file-1');
    expect(service.rejections.single.expectedCandidateHash, 'sha256:file-2');
    // And nothing sends the deprecated spelling any more, so a server that
    // still honours it as a fallback never has to. Reading the deprecated field
    // is the whole point of these two lines.
    // ignore: deprecated_member_use_from_same_package
    expect(service.promotions.single.expectedContentHash, '');
    // ignore: deprecated_member_use_from_same_package
    expect(service.rejections.single.expectedContentHash, '');
  });

  test('a proposal nobody could read is rejected with no claim', () async {
    final service = _MemoryService();
    final api = await connect(service);

    // The page had nothing to show, so it has nothing to swear to. An empty
    // token is this client saying it makes no claim about the file, which is
    // the one case the server takes a rejection over bytes it cannot parse.
    await api.rejectMemoryCandidate(candidateId: 'cand-unreadable');

    expect(service.rejections.single.candidateId, 'cand-unreadable');
    expect(service.rejections.single.expectedCandidateHash, '');
    // ignore: deprecated_member_use_from_same_package
    expect(service.rejections.single.expectedContentHash, '');
  });

  test('an apply says whether only the tidying is outstanding', () async {
    final service = _MemoryService()..cleanupPending = true;
    final api = await connect(service);

    final applied = await api.applyMemoryProfile(
      candidateId: 'cand-3',
      content: '# Profile\n\nApplied.\n',
      expectedContentHash: 'sha256:profile',
      expectedCandidateHash: 'sha256:file-3',
    );

    expect(applied.profile.content, '# Profile\n\nApplied.\n');
    expect(
      applied.cleanupPending,
      isTrue,
      reason:
          'the write landed; what is unfinished is Turing removing the '
          'proposal, and the page has to be able to say which',
    );
  });

  test('setMemoryEnabled toggles memory as a whole', () async {
    final service = _MemoryService();
    final api = await connect(service);

    final settings = await api.setMemoryEnabled(enabled: false);

    expect(service.toggles.single.enabled, isFalse);
    expect(
      service.toggles.single.tier,
      commonpb.MemoryTier.MEMORY_TIER_UNSPECIFIED,
      reason: 'this client does not ask for a per-tier toggle',
    );
    expect(settings.enabled, isFalse);
    expect(settings.unavailableReason, MemoryUnavailableReason.disabled);
  });

  test(
    'a refused save arrives as a typed exception, not a raw gRPC error',
    () async {
      final api = await connect(_MemoryService()..refuseSaves = true);

      await expectLater(
        api.saveMemoryPersona(content: 'text', expectedContentHash: 'stale'),
        throwsA(
          isA<TuringApiException>()
              .having((error) => error.code, 'code', 'failed_precondition')
              .having((error) => error.message, 'message', contains('re-read')),
        ),
      );
    },
  );

  test('prepareRemoteEgress maps every disclosed memory field', () async {
    final api = await connect(_MemoryDisclosureChatService());

    final disclosure = await api.prepareRemoteEgress(
      sessionId: 'session-1',
      content: 'hello',
      modelProvider: 'openai_compatible',
      idempotencyKey: 'idem-1',
    );

    expect(disclosure, isNotNull);
    expect(disclosure!.memoryProfileMayBeSent, isTrue);
    expect(disclosure.memoryNotes, hasLength(2));
    expect(disclosure.memoryNotes[0].title, 'persona.md');
    expect(disclosure.memoryNotes[0].vaultPath, 'persona.md');
    expect(disclosure.memoryNotes[0].tier, MemoryEgressTier.persona);
    expect(disclosure.memoryNotes[0].bodyMayBeSent, isTrue);
    expect(disclosure.memoryNotes[1].tier, MemoryEgressTier.belief);
    expect(disclosure.memoryNotes[1].bodyMayBeSent, isFalse);
  });

  test(
    'a disclosed tier this build cannot name is not the one beside it',
    () async {
      final api = await connect(_UnknownTierChatService());

      final disclosure = await api.prepareRemoteEgress(
        sessionId: 'session-1',
        content: 'hello',
        modelProvider: 'openai_compatible',
        idempotencyKey: 'idem-1',
      );

      expect(disclosure, isNotNull);
      expect(
        disclosure!.memoryNotes.single.tier,
        MemoryEgressTier.unspecified,
        reason:
            'protobuf keeps the last value it recognised, so a newer tier sent '
            'after a known one leaves the known one in the field — reading it '
            'would put a definite claim on screen the server never made',
      );
      expect(
        disclosure.pinnedMemory,
        isEmpty,
        reason:
            'a tier nobody here can name is not a promise that these exact words '
            'are already in the prompt',
      );
      expect(disclosure.toolReachableMemory, hasLength(1));
    },
  );

  test(
    'per-tier toggles, session memory settings, sensitivity and overrides round-trip over gRPC',
    () async {
      final memory = _MemoryService();
      final client = await connect(memory);

      await client.setMemoryTierEnabled(
        tier: MemoryTier.belief,
        enabled: false,
      );
      expect(memory.toggles.last.tier, commonpb.MemoryTier.MEMORY_TIER_BELIEF);
      expect(memory.toggles.last.enabled, isFalse);

      final sessionRead = await client.getSessionMemorySettings(
        sessionId: 'sess-1',
      );
      expect(sessionRead.control.recallEnabled, isFalse);

      final sessionSaved = await client.setSessionMemorySettings(
        sessionId: 'sess-1',
        control: const MemoryControl(profileEnabled: false),
      );
      expect(sessionSaved.control.profileEnabled, isFalse);

      final noteUpdated = await client.setMemoryNoteSensitivity(
        noteId: 'note-1',
        sensitivity: MemorySensitivity.remoteOk,
      );
      expect(noteUpdated.sensitivity, MemorySensitivity.remoteOk);

      final tierUpdated = await client.setMemoryTierSensitivity(
        tier: MemoryTier.persona,
        sensitivity: MemorySensitivity.localOnly,
      );
      expect(
        tierUpdated.tierToggles?.personaSensitivity,
        MemorySensitivity.localOnly,
      );

      final override = await client.setMemorySensitivityOverride(
        targetKind: MemorySensitivityTargetKind.note,
        targetId: 'note-1',
        destinationKind: MemorySensitivityDestinationKind.remoteModel,
        destination: 'api.openai.com',
        allowed: true,
      );
      expect(override.overrideId, 'memsov-1');
      expect(override.allowed, isTrue);
      expect(
        await client.deleteMemorySensitivityOverride(overrideId: 'memsov-1'),
        isTrue,
      );
      final tracesPage = await client.listMemoryTraces(
        noteId: 'note-1',
        eventKind: MemoryTraceEventKind.retrieved,
        limit: 10,
      );
      expect(tracesPage.nextCursor, 'cursor-next');
      expect(tracesPage.traces, hasLength(1));
      expect(tracesPage.traces.single.traceId, 'memtr-1');
      expect(tracesPage.traces.single.eventKind, MemoryTraceEventKind.retrieved);
      expect(tracesPage.traces.single.sourceKind, MemoryTraceSourceKind.lexical);
      expect(tracesPage.traces.single.scoreBucket, MemoryTraceScoreBucket.high);
    },
  );
}

class _MemoryService extends memorygrpc.MemoryServiceBase {
  final List<memorypb.SaveMemoryPersonaRequest> personaSaves = [];
  final List<memorypb.SaveMemoryProfileRequest> profileSaves = [];
  final List<memorypb.PromoteMemoryCandidateRequest> promotions = [];
  final List<memorypb.RejectMemoryCandidateRequest> rejections = [];
  final List<memorypb.ApplyMemoryProfileRequest> applies = [];
  bool cleanupPending = false;
  final List<memorypb.SetMemoryEnabledRequest> toggles = [];
  bool refuseSaves = false;

  @override
  Future<memorypb.ListMemoryStateResponse> listMemoryState(
    grpc.ServiceCall call,
    memorypb.ListMemoryStateRequest request,
  ) async {
    return memorypb.ListMemoryStateResponse(
      settings: memorypb.MemorySettings(
        enabled: true,
        vaultRoot: '/memory',
        vaultWritable: true,
        unavailableReason:
            memorypb.MemoryUnavailableReason.MEMORY_UNAVAILABLE_REASON_NONE,
      ),
      persona: memorypb.MemoryPersona(
        content: '# Persona\n\nBe direct.\n',
        contentHash: 'sha256:persona',
        status: memorypb.MemoryNoteStatus.MEMORY_NOTE_STATUS_UNMANAGED,
        unavailableReason:
            memorypb.MemoryUnavailableReason.MEMORY_UNAVAILABLE_REASON_NONE,
      ),
      profile: memorypb.MemoryProfile(
        content: '# Profile\n\nBikes to work.\n',
        contentHash: 'sha256:profile',
        status: memorypb.MemoryNoteStatus.MEMORY_NOTE_STATUS_MANAGED,
        unavailableReason:
            memorypb.MemoryUnavailableReason.MEMORY_UNAVAILABLE_REASON_NONE,
      ),
      tiers: [
        memorypb.MemoryTierState(
          tier: commonpb.MemoryTier.MEMORY_TIER_PERSONA,
          enabled: true,
          noteCount: 1,
        ),
        memorypb.MemoryTierState(
          tier: commonpb.MemoryTier.MEMORY_TIER_PROFILE,
          enabled: true,
          noteCount: 1,
        ),
        memorypb.MemoryTierState(
          tier: commonpb.MemoryTier.MEMORY_TIER_BELIEF,
          enabled: true,
          noteCount: 1,
          pendingCandidateCount: 1,
        ),
      ],
      notes: [
        memorypb.MemoryNote(
          noteId: 'note-1',
          path: 'beliefs/people/ada.md',
          title: 'Ada',
          content: 'They take their coffee black.',
          contentHash: 'sha256:note',
          status: memorypb.MemoryNoteStatus.MEMORY_NOTE_STATUS_MANAGED,
          tier: commonpb.MemoryTier.MEMORY_TIER_BELIEF,
          provenance: [
            memorypb.MemoryProvenance(
              kind: memorypb
                  .MemoryProvenanceKind
                  .MEMORY_PROVENANCE_KIND_PROMOTED_FROM_CANDIDATE,
              sourceSessionId: 'sess-1',
              withdrawn: true,
            ),
          ],
        ),
      ],
      candidates: [
        memorypb.MemoryCandidate(
          candidateId: 'cand-1',
          kind: memorypb.MemoryCandidateKind.MEMORY_CANDIDATE_KIND_BELIEF,
          inboxPath: 'inbox/01-bikes.md',
          content: 'They bike to work.',
          contentHash: 'sha256:cand',
          state: memorypb.MemoryCandidateState.MEMORY_CANDIDATE_STATE_PENDING,
          managed: true,
          createdAt: timestamppb.Timestamp(seconds: Int64(1766000000)),
        ),
      ],
    );
  }

  @override
  Future<memorypb.MemorySettings> setMemoryEnabled(
    grpc.ServiceCall call,
    memorypb.SetMemoryEnabledRequest request,
  ) async {
    toggles.add(request);
    return memorypb.MemorySettings(
      enabled: request.enabled,
      vaultRoot: '/memory',
      vaultWritable: true,
      unavailableReason: request.enabled
          ? memorypb.MemoryUnavailableReason.MEMORY_UNAVAILABLE_REASON_NONE
          : memorypb.MemoryUnavailableReason.MEMORY_UNAVAILABLE_REASON_DISABLED,
    );
  }

  @override
  Future<memorypb.SaveMemoryPersonaResponse> saveMemoryPersona(
    grpc.ServiceCall call,
    memorypb.SaveMemoryPersonaRequest request,
  ) async {
    if (refuseSaves) {
      throw grpc.GrpcError.failedPrecondition(
        'the file changed on disk since this editor read it; finish and close '
        'the memory editor, re-read the document, and save again',
      );
    }
    personaSaves.add(request);
    return memorypb.SaveMemoryPersonaResponse(
      persona: memorypb.MemoryPersona(
        content: request.content,
        contentHash: 'sha256:persona-2',
        status: memorypb.MemoryNoteStatus.MEMORY_NOTE_STATUS_UNMANAGED,
        unavailableReason:
            memorypb.MemoryUnavailableReason.MEMORY_UNAVAILABLE_REASON_NONE,
      ),
    );
  }

  @override
  Future<memorypb.SaveMemoryProfileResponse> saveMemoryProfile(
    grpc.ServiceCall call,
    memorypb.SaveMemoryProfileRequest request,
  ) async {
    profileSaves.add(request);
    return memorypb.SaveMemoryProfileResponse(
      profile: memorypb.MemoryProfile(
        content: request.content,
        contentHash: 'sha256:profile-2',
        status: memorypb.MemoryNoteStatus.MEMORY_NOTE_STATUS_MANAGED,
        unavailableReason:
            memorypb.MemoryUnavailableReason.MEMORY_UNAVAILABLE_REASON_NONE,
      ),
    );
  }

  @override
  Future<memorypb.PromoteMemoryCandidateResponse> promoteMemoryCandidate(
    grpc.ServiceCall call,
    memorypb.PromoteMemoryCandidateRequest request,
  ) async {
    promotions.add(request);
    return memorypb.PromoteMemoryCandidateResponse(
      candidate: memorypb.MemoryCandidate(
        candidateId: request.candidateId,
        state: memorypb.MemoryCandidateState.MEMORY_CANDIDATE_STATE_PROMOTED,
        managed: true,
      ),
    );
  }

  @override
  Future<memorypb.RejectMemoryCandidateResponse> rejectMemoryCandidate(
    grpc.ServiceCall call,
    memorypb.RejectMemoryCandidateRequest request,
  ) async {
    rejections.add(request);
    return memorypb.RejectMemoryCandidateResponse(
      candidate: memorypb.MemoryCandidate(
        candidateId: request.candidateId,
        state: memorypb.MemoryCandidateState.MEMORY_CANDIDATE_STATE_REJECTED,
        managed: true,
      ),
    );
  }

  @override
  Future<memorypb.ApplyMemoryProfileResponse> applyMemoryProfile(
    grpc.ServiceCall call,
    memorypb.ApplyMemoryProfileRequest request,
  ) async {
    applies.add(request);
    return memorypb.ApplyMemoryProfileResponse(
      cleanupPending: cleanupPending,
      profile: memorypb.MemoryProfile(
        content: request.content,
        contentHash: 'sha256:profile-3',
        status: memorypb.MemoryNoteStatus.MEMORY_NOTE_STATUS_MANAGED,
        unavailableReason:
            memorypb.MemoryUnavailableReason.MEMORY_UNAVAILABLE_REASON_NONE,
      ),
    );
  }

  @override
  Future<memorypb.MemorySettings> getMemorySettings(
    grpc.ServiceCall call,
    memorypb.GetMemorySettingsRequest request,
  ) async => throw grpc.GrpcError.unimplemented('not exercised by this test');

  @override
  Future<memorypb.ListMemoryCandidatesResponse> listMemoryCandidates(
    grpc.ServiceCall call,
    memorypb.ListMemoryCandidatesRequest request,
  ) async => throw grpc.GrpcError.unimplemented('not exercised by this test');

  @override
  Future<memorypb.MemoryCandidate> getMemoryCandidate(
    grpc.ServiceCall call,
    memorypb.GetMemoryCandidateRequest request,
  ) async => throw grpc.GrpcError.unimplemented('not exercised by this test');

  @override
  Future<memorypb.MemoryProfile> getMemoryProfile(
    grpc.ServiceCall call,
    memorypb.GetMemoryProfileRequest request,
  ) async => throw grpc.GrpcError.unimplemented('not exercised by this test');

  @override
  Future<memorypb.MemoryPersona> getMemoryPersona(
    grpc.ServiceCall call,
    memorypb.GetMemoryPersonaRequest request,
  ) async => throw grpc.GrpcError.unimplemented('not exercised by this test');

  @override
  Future<memorypb.SessionMemorySettings> getSessionMemorySettings(
    grpc.ServiceCall call,
    memorypb.GetSessionMemorySettingsRequest request,
  ) async => memorypb.SessionMemorySettings(
    sessionId: request.sessionId,
    control: commonpb.MemoryControl(recallEnabled: false),
  );

  @override
  Future<memorypb.SessionMemorySettings> setSessionMemorySettings(
    grpc.ServiceCall call,
    memorypb.SetSessionMemorySettingsRequest request,
  ) async => memorypb.SessionMemorySettings(
    sessionId: request.sessionId,
    control: request.control,
  );

  @override
  Future<memorypb.MemoryNote> setMemoryNoteSensitivity(
    grpc.ServiceCall call,
    memorypb.SetMemoryNoteSensitivityRequest request,
  ) async => memorypb.MemoryNote(
    noteId: request.noteId,
    path: 'beliefs/people/ada.md',
    title: 'Ada',
    status: memorypb.MemoryNoteStatus.MEMORY_NOTE_STATUS_MANAGED,
    tier: commonpb.MemoryTier.MEMORY_TIER_BELIEF,
    sensitivity: request.sensitivity,
    unavailableReason:
        memorypb.MemoryUnavailableReason.MEMORY_UNAVAILABLE_REASON_NONE,
  );

  @override
  Future<memorypb.MemorySettings> setMemoryTierSensitivity(
    grpc.ServiceCall call,
    memorypb.SetMemoryTierSensitivityRequest request,
  ) async => memorypb.MemorySettings(
    enabled: true,
    vaultRoot: '/memory',
    vaultWritable: true,
    unavailableReason:
        memorypb.MemoryUnavailableReason.MEMORY_UNAVAILABLE_REASON_NONE,
    tierToggles: memorypb.MemoryTierToggles(
      personaEnabled: true,
      profileEnabled: true,
      beliefEnabled: true,
      personaSensitivity: request.tier == commonpb.MemoryTier.MEMORY_TIER_PERSONA
          ? request.sensitivity
          : commonpb.MemorySensitivity.MEMORY_SENSITIVITY_REMOTE_OK,
      profileSensitivity: request.tier == commonpb.MemoryTier.MEMORY_TIER_PROFILE
          ? request.sensitivity
          : commonpb.MemorySensitivity.MEMORY_SENSITIVITY_REMOTE_OK,
    ),
  );

  @override
  Future<memorypb.ListMemorySensitivityOverridesResponse>
  listMemorySensitivityOverrides(
    grpc.ServiceCall call,
    memorypb.ListMemorySensitivityOverridesRequest request,
  ) async => memorypb.ListMemorySensitivityOverridesResponse();

  @override
  Future<memorypb.MemorySensitivityOverride> setMemorySensitivityOverride(
    grpc.ServiceCall call,
    memorypb.SetMemorySensitivityOverrideRequest request,
  ) async => memorypb.MemorySensitivityOverride(
    overrideId: 'memsov-1',
    targetKind: request.targetKind,
    targetId: request.targetId,
    destinationKind: request.destinationKind,
    destination: request.destination,
    allowed: request.allowed,
  );

  @override
  Future<memorypb.DeleteMemorySensitivityOverrideResponse>
  deleteMemorySensitivityOverride(
    grpc.ServiceCall call,
    memorypb.DeleteMemorySensitivityOverrideRequest request,
  ) async => memorypb.DeleteMemorySensitivityOverrideResponse(deleted: true);

  @override
  Future<memorypb.MemorySettings> setMemoryAutoExtractEnabled(
    grpc.ServiceCall call,
    memorypb.SetMemoryAutoExtractEnabledRequest request,
  ) async => memorypb.MemorySettings(
    enabled: true,
    autoExtractEnabled: request.enabled,
    vaultRoot: '/memory',
    vaultWritable: true,
    unavailableReason:
        memorypb.MemoryUnavailableReason.MEMORY_UNAVAILABLE_REASON_NONE,
  );

  @override
  Future<memorypb.ListMemoryNoteRevisionsResponse> listMemoryNoteRevisions(
    grpc.ServiceCall call,
    memorypb.ListMemoryNoteRevisionsRequest request,
  ) async => memorypb.ListMemoryNoteRevisionsResponse(
    currentRevisionId: 'memrev-1',
    revisions: [
      memorypb.MemoryNoteRevision(
        revisionId: 'memrev-1',
        noteId: request.noteId,
        revisionNumber: 1,
        action: memorypb
            .MemoryNoteRevisionAction
            .MEMORY_NOTE_REVISION_ACTION_PROMOTED,
        actorType: 'client',
        postimageHash: 'sha256:note',
        content: 'They take their coffee black.',
      ),
    ],
  );

  @override
  Future<memorypb.SupersedeMemoryNoteResponse> supersedeMemoryNote(
    grpc.ServiceCall call,
    memorypb.SupersedeMemoryNoteRequest request,
  ) async => memorypb.SupersedeMemoryNoteResponse(
    note: memorypb.MemoryNote(
      noteId: request.noteId,
      path: 'beliefs/people/ada.md',
      title: 'Ada',
      content: request.newContent,
      contentHash: 'sha256:note-v2',
      status: memorypb.MemoryNoteStatus.MEMORY_NOTE_STATUS_MANAGED,
      tier: commonpb.MemoryTier.MEMORY_TIER_BELIEF,
      currentRevisionId: 'memrev-2',
      revisionCount: 2,
      unavailableReason:
          memorypb.MemoryUnavailableReason.MEMORY_UNAVAILABLE_REASON_NONE,
    ),
    revision: memorypb.MemoryNoteRevision(
      revisionId: 'memrev-2',
      noteId: request.noteId,
      revisionNumber: 2,
      action: memorypb
          .MemoryNoteRevisionAction
          .MEMORY_NOTE_REVISION_ACTION_SUPERSEDED,
      actorType: 'client',
      preimageHash: request.expectedContentHash,
      postimageHash: 'sha256:note-v2',
      content: request.newContent,
      supersedesNoteId: request.supersedesNoteId,
      reason: request.reason,
    ),
  );

  @override
  Future<memorypb.RevertMemoryNoteRevisionResponse> revertMemoryNoteRevision(
    grpc.ServiceCall call,
    memorypb.RevertMemoryNoteRevisionRequest request,
  ) async => memorypb.RevertMemoryNoteRevisionResponse(
    note: memorypb.MemoryNote(
      noteId: request.noteId,
      path: 'beliefs/people/ada.md',
      title: 'Ada',
      content: 'They take their coffee black.',
      contentHash: 'sha256:note',
      status: memorypb.MemoryNoteStatus.MEMORY_NOTE_STATUS_MANAGED,
      tier: commonpb.MemoryTier.MEMORY_TIER_BELIEF,
      currentRevisionId: 'memrev-3',
      revisionCount: 3,
      unavailableReason:
          memorypb.MemoryUnavailableReason.MEMORY_UNAVAILABLE_REASON_NONE,
    ),
    revision: memorypb.MemoryNoteRevision(
      revisionId: 'memrev-3',
      noteId: request.noteId,
      revisionNumber: 3,
      action: memorypb
          .MemoryNoteRevisionAction
          .MEMORY_NOTE_REVISION_ACTION_REVERTED,
      actorType: 'client',
      preimageHash: request.expectedContentHash,
      postimageHash: 'sha256:note',
      content: 'They take their coffee black.',
      reason: request.reason,
    ),
  );

  @override
  Future<memorypb.DeleteMemoryNoteResponse> deleteMemoryNote(
    grpc.ServiceCall call,
    memorypb.DeleteMemoryNoteRequest request,
  ) async => memorypb.DeleteMemoryNoteResponse(
    noteId: request.noteId,
    deleted: true,
  );

  @override
  Future<memorypb.ListMemoryTracesResponse> listMemoryTraces(
    grpc.ServiceCall call,
    memorypb.ListMemoryTracesRequest request,
  ) async => memorypb.ListMemoryTracesResponse(
    traces: [
      memorypb.MemoryTrace(
        traceId: 'memtr-1',
        sessionId: request.sessionId.isEmpty ? 'sess-1' : request.sessionId,
        runId: request.runId,
        eventKind: request.eventKind ==
                memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_UNSPECIFIED
            ? memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_RETRIEVED
            : request.eventKind,
        sourceKind:
            memorypb.MemoryTraceSourceKind.MEMORY_TRACE_SOURCE_KIND_LEXICAL,
        reason: 'memory_search',
        scoreBucket:
            memorypb.MemoryTraceScoreBucket.MEMORY_TRACE_SCORE_BUCKET_HIGH,
        rank: 1,
        noteId: request.noteId.isEmpty ? 'note-1' : request.noteId,
        targetTier: 'belief',
        sensitivity: commonpb.MemorySensitivity.MEMORY_SENSITIVITY_LOCAL_ONLY,
        destinationKind: 'local',
      ),
    ],
    page: commonpb.PageResponse(nextCursor: 'cursor-next'),
  );

  // The internal facet. A public client must never reach these, and this fake
  // refuses them the way the real server's public facet does.
  @override
  Future<memorypb.ListMemoryToolsResponse> listMemoryTools(
    grpc.ServiceCall call,
    memorypb.ListMemoryToolsRequest request,
  ) async => throw grpc.GrpcError.permissionDenied(
    'memory tool discovery is internal',
  );

  @override
  Future<memorypb.CallMemoryToolResponse> callMemoryTool(
    grpc.ServiceCall call,
    memorypb.CallMemoryToolRequest request,
  ) async =>
      throw grpc.GrpcError.permissionDenied('memory tool dispatch is internal');

  @override
  Future<memorypb.RecordMemoryTracesResponse> recordMemoryTraces(
    grpc.ServiceCall call,
    memorypb.RecordMemoryTracesRequest request,
  ) async => throw grpc.GrpcError.permissionDenied(
    'memory trace recording is internal',
  );

  @override
  Future<memorypb.RecordToolEvidenceResponse> recordToolEvidence(
    grpc.ServiceCall call,
    memorypb.RecordToolEvidenceRequest request,
  ) async => throw grpc.GrpcError.permissionDenied(
    'tool evidence recording is internal',
  );
}

/// A disclosure whose memory tier is a value no released server sends.
///
/// The recognised PERSONA is on the wire first, so the unknown value is
/// isolated to the one field under test and the decoder is put in exactly the
/// position that matters: the generated field still reads PERSONA, and only the
/// unknown varint beside it says that is not what the server meant.
class _UnknownTierChatService extends chatgrpc.ChatServiceBase {
  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);

  @override
  Future<chatpb.PrepareRemoteEgressResponse> prepareRemoteEgress(
    grpc.ServiceCall call,
    chatpb.PrepareRemoteEgressRequest request,
  ) async {
    return chatpb.PrepareRemoteEgressResponse(
      disclosure: commonpb.RemoteEgressDisclosure(
        challenge: 'challenge',
        provider: commonpb.ModelProvider.MODEL_PROVIDER_OPENAI_COMPATIBLE,
        model: 'remote-model',
        endpoint: 'https://models.example/v1',
        endpointHost: 'models.example',
        dataCategories: [
          commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_MEMORY_PROFILE,
        ],
        expiresAt: timestamppb.Timestamp.fromDateTime(
          DateTime.utc(2026, 8, 24, 12),
        ),
        memoryProfileMayBeSent: true,
        memoryNotes: [
          commonpb.MemoryEgressDisclosure.fromBuffer(const [
            // title field 2, "persona.md"
            0x12, 0x0a, 0x70, 0x65, 0x72, 0x73, 0x6f, 0x6e, 0x61, 0x2e, 0x6d,
            0x64,
            // vault_path field 3, "persona.md"
            0x1a, 0x0a, 0x70, 0x65, 0x72, 0x73, 0x6f, 0x6e, 0x61, 0x2e, 0x6d,
            0x64,
            0x20, 0x01, // tier field 4, recognised PERSONA
            0x20, 0x7f, // tier field 4, unknown value 127
            0x28, 0x01, // body_may_be_sent field 5, true
          ]),
        ],
      ),
    );
  }

  @override
  Stream<chatpb.ChatStreamEvent> sendMessage(
    grpc.ServiceCall call,
    chatpb.SendMessageRequest request,
  ) async* {
    throw grpc.GrpcError.unimplemented('not exercised by this test');
  }
}

class _MemoryDisclosureChatService extends chatgrpc.ChatServiceBase {
  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);

  @override
  Future<chatpb.PrepareRemoteEgressResponse> prepareRemoteEgress(
    grpc.ServiceCall call,
    chatpb.PrepareRemoteEgressRequest request,
  ) async {
    return chatpb.PrepareRemoteEgressResponse(
      disclosure: commonpb.RemoteEgressDisclosure(
        challenge: 'challenge',
        provider: commonpb.ModelProvider.MODEL_PROVIDER_OPENAI_COMPATIBLE,
        model: 'remote-model',
        endpoint: 'https://models.example/v1',
        endpointHost: 'models.example',
        dataCategories: [
          commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_MEMORY_PROFILE,
        ],
        expiresAt: timestamppb.Timestamp.fromDateTime(
          DateTime.utc(2026, 8, 24, 12),
        ),
        memoryProfileMayBeSent: true,
        memoryNotes: [
          commonpb.MemoryEgressDisclosure(
            title: 'persona.md',
            vaultPath: 'persona.md',
            tier: commonpb.MemoryTier.MEMORY_TIER_PERSONA,
            bodyMayBeSent: true,
          ),
          commonpb.MemoryEgressDisclosure(
            noteId: 'note-1',
            title: 'Ada',
            vaultPath: 'beliefs/people/ada.md',
            tier: commonpb.MemoryTier.MEMORY_TIER_BELIEF,
            bodyMayBeSent: false,
          ),
        ],
      ),
    );
  }

  @override
  Stream<chatpb.ChatStreamEvent> sendMessage(
    grpc.ServiceCall call,
    chatpb.SendMessageRequest request,
  ) async* {
    throw grpc.GrpcError.unimplemented('not exercised by this test');
  }
}
