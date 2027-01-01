import 'dart:async';
import 'dart:typed_data';

import 'package:fixnum/fixnum.dart';
import 'package:grpc/grpc.dart' as grpc;
import 'package:grpc/service_api.dart' as grpc_api;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as timestamppb;

import '../generated/turing/v1/a2a.pb.dart' as a2apb;
import '../generated/turing/v1/a2a.pbgrpc.dart' as a2agrpc;
import '../generated/turing/v1/agents.pb.dart' as agentpb;
import '../generated/turing/v1/agents.pbgrpc.dart' as agentgrpc;
import '../generated/turing/v1/approvals.pb.dart' as approvalpb;
import '../generated/turing/v1/approvals.pbgrpc.dart' as approvalgrpc;
import '../generated/turing/v1/attachments.pb.dart' as attachmentpb;
import '../generated/turing/v1/attachments.pbgrpc.dart' as attachmentgrpc;
import '../generated/turing/v1/attention.pbgrpc.dart' as attentiongrpc;
import '../generated/turing/v1/audit.pb.dart' as auditpb;
import '../generated/turing/v1/audit.pbgrpc.dart' as auditgrpc;
import '../generated/turing/v1/automations.pb.dart' as automationpb;
import '../generated/turing/v1/automations.pbgrpc.dart' as automationgrpc;
import '../generated/turing/v1/channels.pb.dart' as channelpb;
import '../generated/turing/v1/channels.pbgrpc.dart' as channelgrpc;
import '../generated/turing/v1/chat.pb.dart' as chatpb;
import '../generated/turing/v1/chat.pbgrpc.dart' as chatgrpc;
import '../generated/turing/v1/common.pb.dart' as commonpb;
import '../generated/turing/v1/database_security.pb.dart' as dbsecpb;
import '../generated/turing/v1/database_security.pbgrpc.dart' as dbsecgrpc;
import '../generated/turing/v1/devices.pb.dart' as devicepb;
import '../generated/turing/v1/devices.pbgrpc.dart' as devicegrpc;
import '../generated/turing/v1/events.pb.dart' as eventpb;
import '../generated/turing/v1/events.pbgrpc.dart' as eventgrpc;
import '../generated/turing/v1/harnesses.pb.dart' as harnesspb;
import '../generated/turing/v1/harnesses.pbgrpc.dart' as harnessgrpc;
import '../generated/turing/v1/health.pb.dart' as healthpb;
import '../generated/turing/v1/health.pbgrpc.dart' as healthgrpc;
import '../generated/turing/v1/inbound_a2a.pb.dart' as inbounda2apb;
import '../generated/turing/v1/inbound_a2a.pbgrpc.dart' as inbounda2agrpc;
import '../generated/turing/v1/inbound_mcp.pb.dart' as inboundmcppb;
import '../generated/turing/v1/inbound_mcp.pbgrpc.dart' as inboundmcpgrpc;
import '../generated/turing/v1/integrations.pb.dart' as integrationpb;
import '../generated/turing/v1/integrations.pbgrpc.dart' as integrationgrpc;
import '../generated/turing/v1/mcp.pb.dart' as mcppb;
import '../generated/turing/v1/mcp.pbgrpc.dart' as mcpgrpc;
import '../generated/turing/v1/memory.pb.dart' as memorypb;
import '../generated/turing/v1/memory.pbgrpc.dart' as memorygrpc;
import '../generated/turing/v1/reminders.pb.dart' as reminderpb;
import '../generated/turing/v1/reminders.pbgrpc.dart' as remindergrpc;
import '../generated/turing/v1/sessions.pb.dart' as sessionpb;
import '../generated/turing/v1/sessions.pbgrpc.dart' as sessiongrpc;
import '../generated/turing/v1/settings.pb.dart' as settingspb;
import '../generated/turing/v1/settings.pbgrpc.dart' as settingsgrpc;
import '../generated/turing/v1/skills.pb.dart' as skillpb;
import '../generated/turing/v1/skills.pbgrpc.dart' as skillgrpc;
import '../generated/turing/v1/team.pb.dart' as teampb;
import '../generated/turing/v1/team.pbgrpc.dart' as teamgrpc;
import '../generated/turing/v1/telemetry.pb.dart' as telemetrypb;
import '../generated/turing/v1/telemetry.pbgrpc.dart' as telemetrygrpc;
import '../generated/turing/v1/watches.pb.dart' as watchpb;
import '../generated/turing/v1/watches.pbgrpc.dart' as watchgrpc;
import '../generated/turing/v1/webhooks.pb.dart' as webhookpb;
import '../generated/turing/v1/webhooks.pbgrpc.dart' as webhookgrpc;
import '../generated/turing/v1/xtools.pb.dart' as xtoolpb;
import '../generated/turing/v1/xtools.pbgrpc.dart' as xtoolgrpc;
import '../models/a2a_peer.dart';
import '../models/agent_descriptor.dart';
import '../models/agent_harness.dart';
import '../models/agent_profile.dart';
import '../models/channel.dart';
import '../models/database_security.dart';
import '../models/delegation.dart';
import '../models/device.dart';
import '../models/mcp_elicitation.dart';
import '../models/remote_operation.dart';
import '../models/approval.dart';
import '../models/attachment.dart';
import '../models/attention.dart';
import '../models/audit.dart';
import '../models/automation.dart';
import '../models/external_agent.dart';
import '../models/grpc_mappers.dart';
import '../models/inbound_a2a.dart';
import '../models/inbound_mcp.dart';
import '../models/integration.dart';
import '../models/memory.dart';
import '../models/message.dart';
import '../models/reminder.dart';
import '../models/mcp_server.dart';
import '../models/model_provider.dart';
import '../models/remote_egress.dart';
import '../models/run_cancellation.dart';
import '../models/run_lifecycle.dart';
import '../models/run_state.dart';
import '../models/search_hit.dart';
import '../models/server_settings.dart';
import '../models/session.dart';
import '../models/session_page.dart';
import '../models/session_deletion.dart';
import '../models/skill.dart';
import '../models/telemetry.dart';
import '../models/tool_descriptor.dart';
import '../models/turing_event.dart';
import '../models/watch.dart';
import '../models/webhook.dart';
import '../models/xtool.dart';
import '../utils/protobuf_enum.dart';
import 'api_client.dart';
import 'blind_relay_crypto.dart';
import 'blind_relay_grpc_channel.dart';
import 'tls_config.dart';

const _startupUnaryTimeout = Duration(seconds: 10);
const _approvalUnaryTimeout = Duration(seconds: 10);

class GrpcAuthMetadata {
  const GrpcAuthMetadata({required this.apiKey});

  final String apiKey;

  Map<String, String> headers() =>
      apiKey.isEmpty ? const {} : {'authorization': 'Bearer $apiKey'};
}

class GrpcMetadataInterceptor extends grpc.ClientInterceptor {
  GrpcMetadataInterceptor(this.authMetadata);

  final GrpcAuthMetadata authMetadata;

  @override
  grpc_api.ResponseFuture<R> interceptUnary<Q, R>(
    grpc.ClientMethod<Q, R> method,
    Q request,
    grpc.CallOptions options,
    grpc_api.ClientUnaryInvoker<Q, R> invoker,
  ) {
    return invoker(method, request, _withAuth(options));
  }

  @override
  grpc_api.ResponseStream<R> interceptStreaming<Q, R>(
    grpc.ClientMethod<Q, R> method,
    Stream<Q> requests,
    grpc.CallOptions options,
    grpc_api.ClientStreamingInvoker<Q, R> invoker,
  ) {
    return invoker(method, requests, _withAuth(options));
  }

  grpc.CallOptions _withAuth(grpc.CallOptions options) {
    return options.mergedWith(
      grpc.CallOptions(metadata: authMetadata.headers()),
    );
  }
}

abstract class ClosableTuringApi extends TuringApi {
  Future<void> close();
}

class TuringGrpcApi
    implements
        ClosableTuringApi,
        RemoteEgressApi,
        PseudoServerPolicyApi,
        BackendHealthApi {
  TuringGrpcApi({
    required this.baseUrl,
    required this.apiKey,
    this.tlsConfig,
    grpc_api.ClientChannel? channel,
    bool? ownsChannel,
  }) : _channel =
           channel ?? createTuringGrpcChannel(baseUrl, tlsConfig: tlsConfig),
       _ownsChannel = ownsChannel ?? (channel == null) {
    final options = grpc.CallOptions(metadata: _metadata.headers());
    _health = healthgrpc.HealthServiceClient(_channel, options: options);
    _sessions = sessiongrpc.SessionServiceClient(_channel, options: options);
    _events = eventgrpc.EventServiceClient(_channel, options: options);
    _chat = chatgrpc.ChatServiceClient(_channel, options: options);
    _approvals = approvalgrpc.ApprovalServiceClient(
      _channel,
      options: options.mergedWith(
        grpc.CallOptions(timeout: _approvalUnaryTimeout),
      ),
    );
    _skills = skillgrpc.SkillServiceClient(_channel, options: options);
    _team = teamgrpc.TeamServiceClient(_channel, options: options);
    _attention = attentiongrpc.AttentionServiceClient(
      _channel,
      options: options,
    );
    _externalAgents = agentgrpc.ExternalAgentServiceClient(
      _channel,
      options: options,
    );
    _agentHarnesses = harnessgrpc.AgentHarnessServiceClient(
      _channel,
      options: options,
    );
    _integrations = integrationgrpc.IntegrationServiceClient(
      _channel,
      options: options,
    );
    _automations = automationgrpc.AutomationServiceClient(
      _channel,
      options: options,
    );
    _telemetry = telemetrygrpc.TelemetryServiceClient(
      _channel,
      options: options,
    );
    _audit = auditgrpc.AuditServiceClient(_channel, options: options);
    _mcpRegistry = mcpgrpc.McpRegistryServiceClient(_channel, options: options);
    _memory = memorygrpc.MemoryServiceClient(_channel, options: options);
    _devices = devicegrpc.DeviceServiceClient(_channel, options: options);
    _a2a = a2agrpc.A2aServiceClient(_channel, options: options);
    _inboundA2a = inbounda2agrpc.InboundA2aServiceClient(
      _channel,
      options: options,
    );
    _inboundMcp = inboundmcpgrpc.InboundMcpServiceClient(
      _channel,
      options: options,
    );
    _channels = channelgrpc.ChannelServiceClient(_channel, options: options);
    _webhooks = webhookgrpc.WebhookServiceClient(_channel, options: options);
    _xtools = xtoolgrpc.XToolServiceClient(_channel, options: options);
    _settings = settingsgrpc.SettingsServiceClient(_channel, options: options);
    _dbSecurity = dbsecgrpc.DatabaseSecurityServiceClient(
      _channel,
      options: options,
    );
    _watches = watchgrpc.WatchServiceClient(_channel, options: options);
    _attachments = attachmentgrpc.AttachmentServiceClient(
      _channel,
      options: options,
    );
    _reminders = remindergrpc.ReminderServiceClient(_channel, options: options);
  }

  final String baseUrl;
  final String apiKey;
  final TuringTlsConfig? tlsConfig;
  final grpc_api.ClientChannel _channel;
  final bool _ownsChannel;
  late final healthgrpc.HealthServiceClient _health;
  late final sessiongrpc.SessionServiceClient _sessions;
  late final eventgrpc.EventServiceClient _events;
  late final chatgrpc.ChatServiceClient _chat;
  late final approvalgrpc.ApprovalServiceClient _approvals;
  late final skillgrpc.SkillServiceClient _skills;
  late final teamgrpc.TeamServiceClient _team;
  late final attentiongrpc.AttentionServiceClient _attention;
  late final agentgrpc.ExternalAgentServiceClient _externalAgents;
  late final harnessgrpc.AgentHarnessServiceClient _agentHarnesses;
  late final integrationgrpc.IntegrationServiceClient _integrations;
  late final automationgrpc.AutomationServiceClient _automations;
  late final telemetrygrpc.TelemetryServiceClient _telemetry;
  late final auditgrpc.AuditServiceClient _audit;
  late final mcpgrpc.McpRegistryServiceClient _mcpRegistry;
  late final memorygrpc.MemoryServiceClient _memory;
  late final devicegrpc.DeviceServiceClient _devices;
  late final a2agrpc.A2aServiceClient _a2a;
  late final inbounda2agrpc.InboundA2aServiceClient _inboundA2a;
  late final inboundmcpgrpc.InboundMcpServiceClient _inboundMcp;
  late final channelgrpc.ChannelServiceClient _channels;
  late final webhookgrpc.WebhookServiceClient _webhooks;
  late final xtoolgrpc.XToolServiceClient _xtools;
  late final settingsgrpc.SettingsServiceClient _settings;
  late final dbsecgrpc.DatabaseSecurityServiceClient _dbSecurity;
  late final watchgrpc.WatchServiceClient _watches;
  late final attachmentgrpc.AttachmentServiceClient _attachments;
  late final remindergrpc.ReminderServiceClient _reminders;
  bool _skillsRootWritable = true;

  @override
  bool get skillsRootWritable => _skillsRootWritable;

  GrpcAuthMetadata get _metadata => GrpcAuthMetadata(apiKey: apiKey);

  @override
  Future<CancelRunReceipt> cancelRun({
    required String sessionId,
    required String runId,
    required String idempotencyKey,
  }) async {
    final response = await _chat.cancelRun(
      chatpb.CancelRunRequest(
        sessionId: sessionId,
        runId: runId,
        idempotencyKey: idempotencyKey,
      ),
      options: grpc.CallOptions(timeout: _startupUnaryTimeout),
    );
    final result = switch (decodeClosedEnum(
      message: response,
      fieldNumber: 1,
      readValue: () => response.result,
      unknownValue: chatpb.CancelRunResult.CANCEL_RUN_RESULT_UNSPECIFIED,
    )) {
      chatpb.CancelRunResult.CANCEL_RUN_RESULT_ACCEPTED =>
        CancelRunResult.accepted,
      chatpb.CancelRunResult.CANCEL_RUN_RESULT_ALREADY_TERMINAL =>
        CancelRunResult.alreadyTerminal,
      chatpb.CancelRunResult.CANCEL_RUN_RESULT_UNAVAILABLE =>
        CancelRunResult.unavailable,
      _ => CancelRunResult.unknown,
    };
    if (result == CancelRunResult.unavailable) {
      return const CancelRunReceipt(result: CancelRunResult.unavailable);
    }
    final state = _cancellationRunState(response.runState, runId);
    if (result == CancelRunResult.unknown ||
        !state.isTerminal ||
        result == CancelRunResult.accepted &&
            (state.lifecycle != RunLifecycle.cancelled ||
                state.outcomeReason != RunOutcomeReason.userCancelled)) {
      throw const TuringApiException(
        code: 'run_cancel_unconfirmed',
        message: 'The cancellation response could not be confirmed',
      );
    }
    return CancelRunReceipt(
      result: result,
      runState: state,
      progress: _cancellationProgress(
        decodeClosedEnum(
          message: response,
          fieldNumber: 3,
          readValue: () => response.progress,
          unknownValue:
              chatpb.CancellationProgress.CANCELLATION_PROGRESS_UNSPECIFIED,
        ),
      ),
    );
  }

  @override
  Future<RunCancellationStatus> getRunCancellation({
    required String sessionId,
    required String runId,
  }) async {
    final response = await _chat.getRunCancellation(
      chatpb.GetRunCancellationRequest(sessionId: sessionId, runId: runId),
      options: grpc.CallOptions(timeout: _startupUnaryTimeout),
    );
    if (!response.available) {
      return const RunCancellationStatus(available: false);
    }
    return RunCancellationStatus(
      available: true,
      runState: _cancellationRunState(response.runState, runId),
      progress: _cancellationProgress(
        decodeClosedEnum(
          message: response,
          fieldNumber: 3,
          readValue: () => response.progress,
          unknownValue:
              chatpb.CancellationProgress.CANCELLATION_PROGRESS_UNSPECIFIED,
        ),
      ),
    );
  }

  RunState _cancellationRunState(commonpb.RunState value, String runId) {
    final state = GrpcMappers.runStateToModel(value);
    if (state == null ||
        state.runId != runId ||
        state.userMessageId.isEmpty ||
        state.assistantMessageId.isEmpty) {
      throw const TuringApiException(
        code: 'run_cancel_unconfirmed',
        message: 'The cancellation response could not be confirmed',
      );
    }
    return state;
  }

  CancellationProgress _cancellationProgress(
    chatpb.CancellationProgress value,
  ) => switch (value) {
    chatpb.CancellationProgress.CANCELLATION_PROGRESS_NOT_CANCELLED =>
      CancellationProgress.notCancelled,
    chatpb.CancellationProgress.CANCELLATION_PROGRESS_STOPPING =>
      CancellationProgress.stopping,
    chatpb.CancellationProgress.CANCELLATION_PROGRESS_RECONCILED =>
      CancellationProgress.reconciled,
    _ => CancellationProgress.unknown,
  };

  @override
  Future<Map<String, dynamic>> createSession({String? title}) async {
    final response = await _sessions.createSession(
      sessionpb.CreateSessionRequest(title: title ?? ''),
    );
    return {
      'sessionId': response.sessionId,
      'createdAt': response.createdAt.toDateTime().toUtc().toIso8601String(),
      'createdAtNanoseconds':
          response.createdAt.seconds.toInt() * 1000000000 +
          response.createdAt.nanos,
    };
  }

  @override
  Future<SessionPage> listSessionPage({
    int limit = 50,
    String? cursor,
    SessionListFilter filter = SessionListFilter.active,
  }) async {
    final response = await _sessions.listSessions(
      sessionpb.ListSessionsRequest(
        page: commonpb.PageRequest(limit: limit, cursor: cursor ?? ''),
        filter: switch (filter) {
          SessionListFilter.active =>
            sessionpb.SessionListFilter.SESSION_LIST_FILTER_ACTIVE,
          SessionListFilter.archived =>
            sessionpb.SessionListFilter.SESSION_LIST_FILTER_ARCHIVED,
          SessionListFilter.all =>
            sessionpb.SessionListFilter.SESSION_LIST_FILTER_ALL,
        },
      ),
      options: grpc.CallOptions(timeout: _startupUnaryTimeout),
    );
    return GrpcMappers.sessionPageToModel(response);
  }

  @override
  Future<Session> getSession({required String sessionId}) async {
    final response = await _sessions.getSession(
      sessionpb.GetSessionRequest(sessionId: sessionId),
      options: grpc.CallOptions(timeout: _startupUnaryTimeout),
    );
    return GrpcMappers.sessionToModel(response);
  }

  @override
  Future<Session> renameSession({
    required String sessionId,
    required String title,
  }) async {
    final response = await _sessions.renameSession(
      sessionpb.RenameSessionRequest(sessionId: sessionId, title: title),
      options: grpc.CallOptions(timeout: _startupUnaryTimeout),
    );
    return GrpcMappers.sessionToModel(response.session);
  }

  @override
  Future<Session> archiveSession({required String sessionId}) async {
    final response = await _sessions.archiveSession(
      sessionpb.ArchiveSessionRequest(sessionId: sessionId),
      options: grpc.CallOptions(timeout: _startupUnaryTimeout),
    );
    return GrpcMappers.sessionToModel(response.session);
  }

  @override
  Future<Session> restoreSession({required String sessionId}) async {
    final response = await _sessions.restoreSession(
      sessionpb.RestoreSessionRequest(sessionId: sessionId),
      options: grpc.CallOptions(timeout: _startupUnaryTimeout),
    );
    return GrpcMappers.sessionToModel(response.session);
  }

  @override
  Future<SessionDeletionReceipt> deleteSession({
    required String sessionId,
  }) async {
    final response = await _sessions.deleteSession(
      sessionpb.DeleteSessionRequest(sessionId: sessionId),
      options: grpc.CallOptions(timeout: _startupUnaryTimeout),
    );
    switch (response.deletion.state) {
      case sessionpb.SessionDeletionState.SESSION_DELETION_STATE_COMPLETED:
        return _sessionDeletionReceiptToModel(response.deletion);
      case sessionpb
          .SessionDeletionState
          .SESSION_DELETION_STATE_FAILED_EXTERNAL:
        return _sessionDeletionReceiptToModel(response.deletion);
      case sessionpb.SessionDeletionState.SESSION_DELETION_STATE_IN_PROGRESS:
      case sessionpb.SessionDeletionState.SESSION_DELETION_STATE_UNSPECIFIED:
      default:
        return _sessionDeletionReceiptToModel(response.deletion);
    }
  }

  @override
  Future<List<SessionDeletionReceipt>> listSessionDeletionReceipts() async {
    final response = await _sessions.listSessionDeletionReceipts(
      sessionpb.ListSessionDeletionReceiptsRequest(),
      options: grpc.CallOptions(timeout: _startupUnaryTimeout),
    );
    return response.deletions
        .map(_sessionDeletionReceiptToModel)
        .toList(growable: false);
  }

  SessionDeletionReceipt _sessionDeletionReceiptToModel(
    sessionpb.SessionDeletionReceipt receipt,
  ) {
    final state = switch (receipt.state) {
      sessionpb.SessionDeletionState.SESSION_DELETION_STATE_COMPLETED =>
        SessionDeletionState.completed,
      sessionpb.SessionDeletionState.SESSION_DELETION_STATE_FAILED_EXTERNAL =>
        SessionDeletionState.failedExternal,
      _ => SessionDeletionState.inProgress,
    };
    return SessionDeletionReceipt(
      sessionId: receipt.sessionId,
      state: state,
      retryable: receipt.retryable,
      errorCode: receipt.errorCode.isEmpty ? null : receipt.errorCode,
      lifecycleVersion: receipt.lifecycleVersion.toInt(),
      terminalSequence: receipt.terminalSequence.toInt(),
      runCount: receipt.runCount,
      messageCount: receipt.messageCount,
      retainedLegacyArtifactCount: receipt.retainedLegacyArtifactCount,
    );
  }

  static bool _isRelayPayloadTooLarge(grpc.GrpcError err) {
    if (err.code != grpc.StatusCode.resourceExhausted) return false;
    final msg = (err.message ?? '').toLowerCase();
    // Never mistake transient backpressure (`hub_busy` / `queue_full`) for an
    // oversized response frame.
    if (msg.contains('hub_busy') || msg.contains('queue_full')) return false;
    return true;
  }

  @override
  Future<MessagePage> listMessagePage({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async {
    final targetLimit = limit < 1 ? 1 : limit;
    if (_channel is! BlindRelayGrpcChannel) {
      final response = await _sessions.listMessages(
        sessionpb.ListMessagesRequest(
          sessionId: sessionId,
          limit: targetLimit,
          beforeMessageId: before ?? '',
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.messagePageToModel(response);
    }

    // Over the blind relay, a full page may exceed the envelope byte cap.
    // Adaptively halve chunk size on payload-size rejections and stitch
    // older chunks via `beforeMessageId` until `targetLimit` messages are
    // assembled (or the start of history is reached) so callers never mistake
    // a shortened chunk for the beginning of the conversation.
    var chunkLimit = targetLimit;
    var cursorBefore = before ?? '';
    final chunksNewestFirst = <List<Message>>[];
    var collectedCount = 0;
    var latestEventSequence = 0;
    var capturedSnapshotSeq = false;

    while (collectedCount < targetLimit) {
      final remaining = targetLimit - collectedCount;
      final requestLimit = chunkLimit < remaining ? chunkLimit : remaining;
      try {
        final response = await _sessions.listMessages(
          sessionpb.ListMessagesRequest(
            sessionId: sessionId,
            limit: requestLimit,
            beforeMessageId: cursorBefore,
          ),
          options: grpc.CallOptions(timeout: _startupUnaryTimeout),
        );
        final page = GrpcMappers.messagePageToModel(response);
        if (!capturedSnapshotSeq) {
          latestEventSequence = page.latestEventSequence;
          capturedSnapshotSeq = true;
        }
        if (page.messages.isEmpty) {
          break;
        }
        chunksNewestFirst.add(page.messages);
        collectedCount += page.messages.length;
        if (page.messages.length < requestLimit) {
          // Reached the actual start of the conversation.
          break;
        }
        final oldestId = page.messages.first.messageId;
        if (oldestId.isEmpty || oldestId == cursorBefore) {
          break;
        }
        cursorBefore = oldestId;
      } on grpc.GrpcError catch (err) {
        if (_isRelayPayloadTooLarge(err) && requestLimit > 1) {
          chunkLimit = (requestLimit ~/ 2).clamp(1, requestLimit - 1);
          continue;
        }
        rethrow;
      }
    }

    final merged = <Message>[];
    for (var i = chunksNewestFirst.length - 1; i >= 0; i--) {
      merged.addAll(chunksNewestFirst[i]);
    }
    return MessagePage(
      messages: merged,
      latestEventSequence: latestEventSequence,
    );
  }

  @override
  Future<List<Message>> listMessages({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async {
    final page = await listMessagePage(
      sessionId: sessionId,
      limit: limit,
      before: before,
    );
    return page.messages;
  }

  @override
  Future<MessageDeletionResult> deleteMessage({
    required String sessionId,
    required String messageId,
  }) {
    return _statusCall('session', () async {
      final response = await _sessions.deleteMessage(
        sessionpb.DeleteMessageRequest(
          sessionId: sessionId,
          messageId: messageId,
        ),
      );
      return GrpcMappers.messageDeletionResultToModel(response);
    });
  }

  @override
  Future<List<SearchHit>> searchMessages({
    required String query,
    int limit = 50,
  }) async {
    final response = await _sessions.searchMessages(
      sessionpb.SearchMessagesRequest(
        query: query,
        sessionId: '',
        limit: limit,
        responseFormat: sessionpb
            .SearchMessagesResponseFormat
            .SEARCH_MESSAGES_RESPONSE_FORMAT_HITS,
      ),
      options: grpc.CallOptions(timeout: _startupUnaryTimeout),
    );
    if (response.hits.isNotEmpty) {
      return response.hits
          .map(GrpcMappers.searchHitToModel)
          .toList(growable: false);
    }
    return response.messages
        .map(GrpcMappers.legacySearchHitToModel)
        .toList(growable: false);
  }

  @override
  Future<TuringEventPage> listEvents({
    required String sessionId,
    int? after,
    int limit = 500,
  }) async {
    final isRelay = _channel is BlindRelayGrpcChannel;
    var effectiveLimit = limit < 1 ? 1 : limit;
    if (isRelay && effectiveLimit > 150) {
      effectiveLimit = 150;
    }
    while (true) {
      try {
        final response = await _events.listEvents(
          eventpb.ListEventsRequest(
            sessionId: sessionId,
            afterSequence: Int64(after ?? 0),
            limit: effectiveLimit,
          ),
          options: grpc.CallOptions(timeout: _startupUnaryTimeout),
        );
        return TuringEventPage(
          events: response.events
              .map(GrpcMappers.turingEventToTuringEvent)
              .toList(),
          latestSequence: response.latestSequence.toInt(),
          resyncRequired: response.resyncRequired,
          prunedThroughSequence: response.prunedThroughSequence.toInt(),
        );
      } on grpc.GrpcError catch (err) {
        if (isRelay && _isRelayPayloadTooLarge(err) && effectiveLimit > 1) {
          effectiveLimit = (effectiveLimit ~/ 2).clamp(1, effectiveLimit - 1);
          continue;
        }
        rethrow;
      }
    }
  }

  @override
  Future<Map<String, dynamic>> sendMessage({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    String? idempotencyKey,
    String? localEngineId,
  }) {
    return _sendMessage(
      sessionId: sessionId,
      content: content,
      modelProvider: modelProvider,
      idempotencyKey: idempotencyKey,
      localEngineId: localEngineId,
    );
  }

  @override
  Future<RemoteEgressDisclosure?> prepareRemoteEgress({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
    String? localEngineId,
  }) {
    return prepareRemoteEgressWithMemoryControl(
      sessionId: sessionId,
      content: content,
      modelProvider: modelProvider,
      idempotencyKey: idempotencyKey,
      localEngineId: localEngineId,
    );
  }

  @override
  Future<RemoteEgressDisclosure?> prepareRemoteEgressWithMemoryControl({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
    MemoryControl? memoryControl,
    String? localEngineId,
  }) {
    return prepareRemoteEgressWithAttachments(
      sessionId: sessionId,
      content: content,
      modelProvider: modelProvider,
      idempotencyKey: idempotencyKey,
      memoryControl: memoryControl,
      localEngineId: localEngineId,
    );
  }

  @override
  Future<RemoteEgressDisclosure?> prepareRemoteEgressWithAttachments({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
    MemoryControl? memoryControl,
    List<String> attachmentIds = const [],
    String? localEngineId,
  }) async {
    final trimmedLocalEngine = localEngineId?.trim() ?? '';
    final request = chatpb.PrepareRemoteEgressRequest(
      sessionId: sessionId,
      content: content,
      contentType: 'text',
      agentId: commonpb.AgentId.AGENT_ID_GENERAL_ASSISTANT,
      modelProvider: GrpcMappers.modelProviderFromString(modelProvider),
      idempotencyKey: idempotencyKey,
      attachmentIds: attachmentIds,
      localEngineId: modelProvider == localModelProvider &&
              trimmedLocalEngine.isNotEmpty
          ? trimmedLocalEngine
          : '',
    );
    final protoControl = GrpcMappers.memoryControlToProto(memoryControl);
    if (protoControl != null) {
      request.memoryControl = protoControl;
    }
    final response = await _chat.prepareRemoteEgress(
      request,
      options: grpc.CallOptions(timeout: _startupUnaryTimeout),
    );
    if (!response.hasDisclosure()) return null;
    return _disclosureFromProto(response.disclosure);
  }

  RemoteEgressDisclosure _disclosureFromProto(
    commonpb.RemoteEgressDisclosure disclosure,
  ) {
    return RemoteEgressDisclosure(
      challenge: disclosure.challenge,
      provider: GrpcMappers.modelProviderToString(disclosure.provider),
      model: disclosure.model,
      endpoint: disclosure.endpoint,
      endpointHost: disclosure.endpointHost,
      externalAgentId: disclosure.externalAgentId,
      dataCategories: disclosure.dataCategories
          .map(_egressCategoryFromProto)
          .toList(growable: false),
      remoteMcpServers: disclosure.remoteMcpServers
          .map(
            (server) => RemoteMcpDestination(
              serverName: server.serverName,
              endpoint: server.endpoint,
              endpointHost: server.endpointHost,
            ),
          )
          .toList(growable: false),
      remoteMcpDeferredPolling: disclosure.remoteMcpDeferredPolling,
      integrationEndpoints: disclosure.integrationEndpoints
          .map(
            (entry) => IntegrationEgressDestination(
              endpoint: entry.endpoint,
              endpointHost: entry.endpointHost,
              connectionId: entry.connectionId,
              displayName: entry.displayName,
              tools: List.unmodifiable(entry.tools),
            ),
          )
          .toList(growable: false),
      webDestinations: disclosure.webDestinations
          .map(
            (entry) => WebEgressDestination(
              kind: entry.kind,
              displayName: entry.displayName,
              endpoint: entry.endpoint,
              endpointHost: entry.endpointHost,
              tools: List.unmodifiable(entry.tools),
              allowedDomains: List.unmodifiable(entry.allowedDomains),
              deniedDomains: List.unmodifiable(entry.deniedDomains),
            ),
          )
          .toList(growable: false),
      webhookEndpoints: disclosure.webhookEndpoints
          .map(
            (entry) => WebhookEgressDestination(
              webhookId: entry.webhookId,
              name: entry.name,
              displayName: entry.displayName,
              endpoint: entry.endpoint,
              endpointHost: entry.endpointHost,
              tools: List.unmodifiable(entry.tools),
            ),
          )
          .toList(growable: false),
      a2aPeers: disclosure.a2aPeers
          .map(GrpcMappers.a2aPeerEgressDestinationToModel)
          .toList(growable: false),
      skills: disclosure.skills
          .map(
            (skill) => SkillEgressDisclosure(
              skillId: skill.skillId,
              displayName: skill.displayName,
              bodyMayBeSent: skill.bodyMayBeSent,
            ),
          )
          .toList(growable: false),
      selectedTools: List.unmodifiable(disclosure.selectedTools),
      memoryNotes: disclosure.memoryNotes
          .map(
            (note) => MemoryEgressDisclosure(
              noteId: note.noteId,
              title: note.title,
              vaultPath: note.vaultPath,
              tier: _memoryEgressTierFromProto(note),
              bodyMayBeSent: note.bodyMayBeSent,
              sensitivity: GrpcMappers.memorySensitivityToModel(
                decodeClosedEnum(
                  message: note,
                  fieldNumber: 6,
                  readValue: () => note.sensitivity,
                  unknownValue: commonpb
                      .MemorySensitivity
                      .MEMORY_SENSITIVITY_UNSPECIFIED,
                ),
              ),
            ),
          )
          .toList(growable: false),
      memoryProfileMayBeSent: disclosure.memoryProfileMayBeSent,
      attachments: disclosure.hasAttachments()
          ? GrpcMappers.attachmentEgressDisclosureToModel(
              disclosure.attachments,
            )
          : null,
      agentHarnessId: disclosure.agentHarnessId,
      agentHarnessVendor: disclosure.agentHarnessVendor,
      agentHarnessProfileId: disclosure.agentHarnessProfileId,
      agentHarnessGovernanceMode: disclosure.agentHarnessGovernanceMode,
      agentHarnessEphemeralSession: disclosure.agentHarnessEphemeralSession,
      agentHarnessMcpBridgeEnabled: disclosure.agentHarnessMcpBridgeEnabled,
      agentHarnessTransport: disclosure.agentHarnessTransport,
      expiresAt: disclosure.expiresAt.toDateTime().toUtc(),
    );
  }

  /// A tier this build does not recognise is reported as unspecified rather
  /// than guessed at. The dialog says "memory" for it, which is true, instead
  /// of naming a tier the server never claimed.
  ///
  /// Decoded from the whole message, not from the field alone. A closed enum
  /// keeps the last value the parser *recognised*, so a newer tier arriving
  /// after a known one leaves the known one sitting in the field while the
  /// value the server actually meant is filed away as unknown. Reading the
  /// field would put "Persona — already in this prompt" on a consent dialog
  /// over a row the server never described that way, which is the one sentence
  /// this screen must never invent.
  static MemoryEgressTier _memoryEgressTierFromProto(
    commonpb.MemoryEgressDisclosure note,
  ) {
    final tier = decodeClosedEnum(
      message: note,
      fieldNumber: 4,
      readValue: () => note.tier,
      unknownValue: commonpb.MemoryTier.MEMORY_TIER_UNSPECIFIED,
    );
    switch (GrpcMappers.memoryTierToModel(tier)) {
      case MemoryTier.persona:
        return MemoryEgressTier.persona;
      case MemoryTier.profile:
        return MemoryEgressTier.profile;
      case MemoryTier.belief:
        return MemoryEgressTier.belief;
      case MemoryTier.note:
        return MemoryEgressTier.note;
      case MemoryTier.unspecified:
        return MemoryEgressTier.unspecified;
    }
  }

  @override
  Future<Map<String, dynamic>> sendMessageWithRemoteEgressConsent({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
    required RemoteEgressConsent consent,
    String? localEngineId,
  }) {
    return _sendMessage(
      sessionId: sessionId,
      content: content,
      modelProvider: modelProvider,
      idempotencyKey: idempotencyKey,
      localEngineId: localEngineId,
      remoteEgressConsent: commonpb.RemoteEgressConsent(
        challenge: consent.challenge,
        acknowledged: true,
        acknowledgedDataCategories: consent.acknowledgedDataCategories.map(
          _egressCategoryToProto,
        ),
      ),
    );
  }

  @override
  Future<Map<String, dynamic>> sendMessageWithMemoryControl({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
    RemoteEgressConsent? consent,
    MemoryControl? memoryControl,
    String? localEngineId,
  }) {
    return sendMessageWithAttachments(
      sessionId: sessionId,
      content: content,
      modelProvider: modelProvider,
      idempotencyKey: idempotencyKey,
      consent: consent,
      memoryControl: memoryControl,
      localEngineId: localEngineId,
    );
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
  }) {
    return _sendMessage(
      sessionId: sessionId,
      content: content,
      modelProvider: modelProvider,
      idempotencyKey: idempotencyKey,
      localEngineId: localEngineId,
      remoteEgressConsent: consent == null
          ? null
          : commonpb.RemoteEgressConsent(
              challenge: consent.challenge,
              acknowledged: true,
              acknowledgedDataCategories: consent.acknowledgedDataCategories
                  .map(_egressCategoryToProto),
            ),
      memoryControl: GrpcMappers.memoryControlToProto(memoryControl),
      attachmentIds: attachmentIds,
    );
  }

  Future<Map<String, dynamic>> _sendMessage({
    required String sessionId,
    required String content,
    required String modelProvider,
    String? idempotencyKey,
    String? localEngineId,
    commonpb.RemoteEgressConsent? remoteEgressConsent,
    commonpb.MemoryControl? memoryControl,
    List<String> attachmentIds = const [],
  }) {
    final effectiveIdemKey =
        (idempotencyKey != null && idempotencyKey.isNotEmpty)
            ? idempotencyKey
            : (_channel is BlindRelayGrpcChannel
                  ? BlindRelayTunnel.generateRequestId()
                  : '');
    final trimmedLocalEngine = localEngineId?.trim() ?? '';
    final request = chatpb.SendMessageRequest(
      sessionId: sessionId,
      content: content,
      contentType: 'text',
      agentId: commonpb.AgentId.AGENT_ID_GENERAL_ASSISTANT,
      modelProvider: GrpcMappers.modelProviderFromString(modelProvider),
      idempotencyKey: effectiveIdemKey,
      remoteEgressConsent: remoteEgressConsent,
      attachmentIds: attachmentIds,
      localEngineId: modelProvider == localModelProvider &&
              trimmedLocalEngine.isNotEmpty
          ? trimmedLocalEngine
          : '',
    );
    if (memoryControl != null) {
      request.memoryControl = memoryControl;
    }
    final stream = _chat.sendMessage(request);
    final queued = Completer<Map<String, dynamic>>();
    late final StreamSubscription<chatpb.ChatStreamEvent> subscription;
    subscription = stream.listen(
      (event) {
        if (event.hasRunQueued() && !queued.isCompleted) {
          queued.complete({
            'sessionId': event.sessionId,
            'runId': event.runQueued.runId,
            'jobId': event.runQueued.jobId,
            'traceId': event.runQueued.traceId,
            'status': 'queued',
          });
        }
        if (_isTerminalChatEvent(event)) {
          unawaited(subscription.cancel());
        }
      },
      onError: (Object error, StackTrace stackTrace) {
        if (!queued.isCompleted) {
          queued.completeError(error, stackTrace);
        }
      },
      onDone: () {
        if (!queued.isCompleted) {
          queued.completeError(
            const TuringApiException(
              code: 'empty_stream',
              message: 'SendMessage stream ended before run queued',
            ),
          );
        }
      },
      cancelOnError: false,
    );
    return queued.future;
  }

  static EgressDataCategory _egressCategoryFromProto(
    commonpb.EgressDataCategory category,
  ) {
    switch (category) {
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_CURRENT_MESSAGE:
        return EgressDataCategory.currentMessage;
      case commonpb
          .EgressDataCategory
          .EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY:
        return EgressDataCategory.conversationHistory;
      case commonpb
          .EgressDataCategory
          .EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL:
        return EgressDataCategory.crossSessionRecall;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_MEMORY_PROFILE:
        return EgressDataCategory.memoryProfile;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_SKILL_CONTENT:
        return EgressDataCategory.skillContent;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_TOOL_SCHEMAS:
        return EgressDataCategory.toolSchemas;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS:
        return EgressDataCategory.toolArguments;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_TOOL_RESULTS:
        return EgressDataCategory.toolResults;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_ATTACHMENTS:
        return EgressDataCategory.attachments;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_IMAGES:
        return EgressDataCategory.images;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_AUDIO:
        return EgressDataCategory.audio;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_FILES:
        return EgressDataCategory.files;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_UNSPECIFIED:
        throw const TuringApiException(
          code: 'invalid_egress_category',
          message: 'The server returned an unspecified egress category',
        );
    }
    throw TuringApiException(
      code: 'invalid_egress_category',
      message: 'The server returned an unknown egress category: $category',
    );
  }

  static commonpb.EgressDataCategory _egressCategoryToProto(
    EgressDataCategory category,
  ) {
    switch (category) {
      case EgressDataCategory.currentMessage:
        return commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_CURRENT_MESSAGE;
      case EgressDataCategory.conversationHistory:
        return commonpb
            .EgressDataCategory
            .EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY;
      case EgressDataCategory.crossSessionRecall:
        return commonpb
            .EgressDataCategory
            .EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL;
      case EgressDataCategory.memoryProfile:
        return commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_MEMORY_PROFILE;
      case EgressDataCategory.skillContent:
        return commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_SKILL_CONTENT;
      case EgressDataCategory.toolSchemas:
        return commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_TOOL_SCHEMAS;
      case EgressDataCategory.toolArguments:
        return commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS;
      case EgressDataCategory.toolResults:
        return commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_TOOL_RESULTS;
      case EgressDataCategory.attachments:
        return commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_ATTACHMENTS;
      case EgressDataCategory.images:
        return commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_IMAGES;
      case EgressDataCategory.audio:
        return commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_AUDIO;
      case EgressDataCategory.files:
        return commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_FILES;
    }
  }

  @override
  Future<Attachment> uploadAttachment({
    required String sessionId,
    required String displayName,
    required Uint8List content,
    String declaredMimeType = '',
    AttachmentRetention retention = AttachmentRetention.unspecified,
  }) async {
    final response = await _attachments.uploadAttachment(
      attachmentpb.UploadAttachmentRequest(
        sessionId: sessionId,
        displayName: displayName,
        declaredMimeType: declaredMimeType,
        content: content,
        retention: GrpcMappers.attachmentRetentionToProto(retention),
      ),
    );
    return GrpcMappers.attachmentToModel(response.attachment);
  }

  @override
  Future<List<Attachment>> listAttachments({
    required String sessionId,
    String? messageId,
  }) async {
    final response = await _attachments.listAttachments(
      attachmentpb.ListAttachmentsRequest(
        sessionId: sessionId,
        messageId: messageId ?? '',
      ),
      options: grpc.CallOptions(timeout: _startupUnaryTimeout),
    );
    return response.attachments
        .map(GrpcMappers.attachmentToModel)
        .toList(growable: false);
  }

  @override
  Future<AttachmentContent> getAttachment({
    required String sessionId,
    required String attachmentId,
    bool includeContent = true,
  }) async {
    final response = await _attachments.getAttachment(
      attachmentpb.GetAttachmentRequest(
        sessionId: sessionId,
        attachmentId: attachmentId,
        includeContent: includeContent,
      ),
    );
    return AttachmentContent(
      attachment: GrpcMappers.attachmentToModel(response.attachment),
      bytes: Uint8List.fromList(response.content),
    );
  }

  @override
  Future<void> deleteAttachment({
    required String sessionId,
    required String attachmentId,
  }) async {
    await _attachments.deleteAttachment(
      attachmentpb.DeleteAttachmentRequest(
        sessionId: sessionId,
        attachmentId: attachmentId,
      ),
    );
  }

  @override
  Future<VoiceCapabilities> getVoiceCapabilities() async {
    final response = await _attachments.getVoiceCapabilities(
      attachmentpb.GetVoiceCapabilitiesRequest(),
      options: grpc.CallOptions(timeout: _startupUnaryTimeout),
    );
    return GrpcMappers.voiceCapabilitiesToModel(response);
  }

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
    final call = _attachments.transcribeAudio(
      attachmentpb.TranscribeAudioRequest(
        sessionId: sessionId,
        attachmentId: attachmentId ?? '',
        displayName: displayName,
        declaredMimeType: declaredMimeType,
        audioContent: audioContent ?? const <int>[],
        language: language,
        stageAttachment: stageAttachment,
        retention: GrpcMappers.attachmentRetentionToProto(retention),
      ),
    );
    cancelToken?.onCancel(() => unawaited(call.cancel()));
    final response = await call;
    return TranscribeAudioResult(
      transcript: response.transcript,
      language: response.language,
      durationMs: response.durationMs.toInt(),
      attachment: response.hasAttachment()
          ? GrpcMappers.attachmentToModel(response.attachment)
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
  }) async {
    final call = _attachments.synthesizeSpeech(
      attachmentpb.SynthesizeSpeechRequest(
        sessionId: sessionId,
        text: text,
        voice: voice,
        format: format,
      ),
    );
    cancelToken?.onCancel(() => unawaited(call.cancel()));
    final response = await call;
    return SpeechSynthesisResult(
      audioBytes: Uint8List.fromList(response.audioContent),
      mimeType: response.mimeType,
      durationMs: response.durationMs.toInt(),
    );
  }

  @override
  Future<ApprovalDetails> getApprovalDetails(
    String approvalId, {
    bool refreshPreview = false,
  }) async {
    final response = await _approvals.getApprovalDetails(
      approvalpb.GetApprovalDetailsRequest(
        approvalId: approvalId,
        refreshPreview: refreshPreview,
      ),
    );
    return GrpcMappers.approvalDetailsToModel(response);
  }

  @override
  Future<Map<String, dynamic>> approveReviewedApproval(
    ApprovalDetails details, {
    String? comment,
  }) async {
    if (!details.canApproveAt(DateTime.now())) {
      throw const TuringApiException(
        code: 'approval_review_required',
        message: 'A current approval preview is required',
      );
    }
    final response = await _approvals.approveApproval(
      approvalpb.ApproveApprovalRequest(
        approvalId: details.approvalId,
        previewHash: details.previewHash,
        argsHash: details.argsHash,
        comment: comment ?? '',
      ),
    );
    return {
      'approvalId': response.approvalId,
      'status': GrpcMappers.approvalStatusToString(response.status),
    };
  }

  @override
  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  }) async {
    final response = await _approvals.denyApproval(
      approvalpb.DenyApprovalRequest(
        approvalId: approvalId,
        reason: reason ?? '',
      ),
    );
    return {
      'approvalId': response.approvalId,
      'status': GrpcMappers.approvalStatusToString(response.status),
    };
  }

  @override
  Future<List<ToolDescriptor>> listTools() async {
    final response = await _sessions.listTools(sessionpb.ListToolsRequest());
    return response.tools.map(GrpcMappers.toolToModel).toList();
  }

  @override
  Future<McpRegistrySnapshot> listMcpServers() async {
    final response = await _mcpRegistry.listMcpServers(
      mcppb.ListMcpServersRequest(),
    );
    return McpRegistrySnapshot(
      servers: response.servers.map(_mcpServerToModel).toList(),
      unsupported: response.unsupported
          .map(
            (entry) =>
                UnsupportedMcpServer(name: entry.name, reason: entry.reason),
          )
          .toList(),
      registryDegraded: response.registryDegraded,
      registryDegradationReason: response.registryDegradationReason,
    );
  }

  @override
  Future<McpServer> setMcpServerEnabled({
    required String serverId,
    required bool enabled,
  }) async {
    final response = await _mcpRegistry.setMcpServerEnabled(
      mcppb.SetMcpServerEnabledRequest(serverId: serverId, enabled: enabled),
    );
    return _mcpServerToModel(response);
  }

  @override
  Future<ToolDescriptor> updateMcpToolPolicy({
    required String serverId,
    required String toolName,
    required ToolPolicy policy,
  }) async {
    final response = await _mcpRegistry.updateMcpToolPolicy(
      mcppb.UpdateMcpToolPolicyRequest(
        serverId: serverId,
        toolName: toolName,
        policy: switch (policy) {
          ToolPolicy.safe => commonpb.ToolPolicy.TOOL_POLICY_SAFE,
          ToolPolicy.approvalRequired =>
            commonpb.ToolPolicy.TOOL_POLICY_APPROVAL_REQUIRED,
          ToolPolicy.disabled => commonpb.ToolPolicy.TOOL_POLICY_DISABLED,
          ToolPolicy.unspecified => commonpb.ToolPolicy.TOOL_POLICY_UNSPECIFIED,
        },
      ),
    );
    return ToolDescriptor(
      serverName: '',
      toolName: response.toolName,
      policy: GrpcMappers.toolPolicyToModel(response.policy),
    );
  }

  @override
  Future<List<ToolDescriptor>> listPseudoServerTools({
    required String serverName,
  }) => _statusCall('mcp', () async {
    final response = await _mcpRegistry.listPseudoServerTools(
      mcppb.ListPseudoServerToolsRequest(serverName: serverName),
    );
    return response.tools
        .map(
          (tool) => ToolDescriptor(
            serverName: serverName,
            toolName: tool.toolName,
            policy: GrpcMappers.toolPolicyToModel(tool.policy),
            enabled: tool.enabled,
            present: tool.present,
          ),
        )
        .toList(growable: false);
  });

  @override
  Future<ToolDescriptor> updateToolPolicyByName({
    required String serverName,
    required String toolName,
    required ToolPolicy policy,
  }) => _statusCall('mcp', () async {
    final response = await _mcpRegistry.updateToolPolicyByName(
      mcppb.UpdateToolPolicyByNameRequest(
        serverName: serverName,
        toolName: toolName,
        policy: switch (policy) {
          ToolPolicy.safe => commonpb.ToolPolicy.TOOL_POLICY_SAFE,
          ToolPolicy.approvalRequired =>
            commonpb.ToolPolicy.TOOL_POLICY_APPROVAL_REQUIRED,
          ToolPolicy.disabled => commonpb.ToolPolicy.TOOL_POLICY_DISABLED,
          ToolPolicy.unspecified => commonpb.ToolPolicy.TOOL_POLICY_UNSPECIFIED,
        },
      ),
    );
    return ToolDescriptor(
      serverName: serverName,
      toolName: response.toolName,
      policy: GrpcMappers.toolPolicyToModel(response.policy),
      enabled: response.enabled,
      present: response.present,
    );
  });

  @override
  Future<void> deleteMcpServer({required String serverId}) async {
    await _mcpRegistry.deleteMcpServer(
      mcppb.DeleteMcpServerRequest(serverId: serverId),
    );
  }

  @override
  Future<McpServer> registerMcpServer({
    required String name,
    required String url,
    required McpServerTier tier,
    String bearerToken = '',
    Map<String, String> customHeaders = const {},
    McpOAuthConfigInput? oauth,
  }) async {
    final protoTier = switch (tier) {
      McpServerTier.localContainer =>
        mcppb.McpServerTier.MCP_SERVER_TIER_LOCAL_CONTAINER,
      McpServerTier.remoteUrl => mcppb.McpServerTier.MCP_SERVER_TIER_REMOTE_URL,
      McpServerTier.bundled => throw const TuringApiException(
        code: 'mcp_server_tier_unsupported',
        message:
            'Only local-container and remote-url servers can be registered '
            'from this client',
      ),
      McpServerTier.unspecified => throw const TuringApiException(
        code: 'mcp_server_tier_unspecified',
        message: 'A tier must be chosen to register an MCP server',
      ),
    };
    final response = await _mcpRegistry.registerMcpServer(
      mcppb.RegisterMcpServerRequest(
        name: name,
        url: url,
        tier: protoTier,
        bearerToken: bearerToken,
        customHeaders: customHeaders.isEmpty ? null : customHeaders.entries,
        oauth: oauth == null ? null : _oauthConfigToProto(oauth),
      ),
    );
    return _mcpServerToModel(response);
  }

  @override
  Future<McpImportReport> reimportMcpJson() async {
    final response = await _mcpRegistry.reimportMcpJson(
      mcppb.ReimportMcpJsonRequest(),
    );
    return McpImportReport(
      imported: response.imported,
      skipped: response.skipped,
      refused: response.unsupported
          .map(
            (entry) =>
                UnsupportedMcpServer(name: entry.name, reason: entry.reason),
          )
          .toList(),
    );
  }

  @override
  Future<McpServer> rotateMcpServerToken({
    required String serverId,
    required String bearerToken,
  }) async {
    final response = await _mcpRegistry.rotateMcpServerToken(
      mcppb.RotateMcpServerTokenRequest(
        serverId: serverId,
        bearerToken: bearerToken,
      ),
    );
    return _mcpServerToModel(response);
  }

  @override
  Future<McpServer> setMcpServerCustomHeaders({
    required String serverId,
    required Map<String, String> customHeaders,
  }) async {
    final response = await _mcpRegistry.setMcpServerCustomHeaders(
      mcppb.SetMcpServerCustomHeadersRequest(
        serverId: serverId,
        customHeaders: customHeaders.entries,
      ),
    );
    return _mcpServerToModel(response);
  }

  @override
  Future<McpServer> setMcpServerOAuthConfig({
    required String serverId,
    McpOAuthConfigInput? oauth,
    bool clear = false,
  }) async {
    final response = await _mcpRegistry.setMcpServerOAuthConfig(
      mcppb.SetMcpServerOAuthConfigRequest(
        serverId: serverId,
        oauth: oauth == null ? null : _oauthConfigToProto(oauth),
        clear_3: clear,
      ),
    );
    return _mcpServerToModel(response);
  }

  @override
  Future<CuratedMcpCatalogSnapshot> listCuratedMcpCatalog({
    String query = '',
    String namespace = '',
  }) {
    return _statusCall('mcp_catalog', () async {
      final response = await _mcpRegistry.listCuratedMcpCatalog(
        mcppb.ListCuratedMcpCatalogRequest(query: query, namespace: namespace),
      );
      return CuratedMcpCatalogSnapshot(
        entries: response.entries
            .map(
              (entry) => CuratedMcpCatalogEntry(
                entryId: entry.entryId,
                namespace: entry.namespace,
                name: entry.name,
                displayName: entry.displayName,
                description: entry.description,
                category: entry.category,
                version: entry.version,
                sha256: entry.sha256,
                sourceUrl: entry.sourceUrl,
                homepageUrl: entry.homepageUrl,
                license: entry.license,
                tier: _mcpTierToModel(entry.tier),
                endpointUrl: entry.endpointUrl,
                authHint: entry.authHint,
                capabilities: entry.capabilities,
                trustNote: entry.trustNote,
                sourceOrigin: entry.sourceOrigin,
                alreadyRegistered: entry.alreadyRegistered,
              ),
            )
            .toList(growable: false),
        catalogVersion: response.catalogVersion,
        manifestSha256: response.manifestSha256,
        refreshedAt: response.refreshedAt,
        refreshPolicy: response.refreshPolicy,
        warnings: response.warnings,
      );
    });
  }

  @override
  Future<McpServer> importCuratedMcpServer({
    required String entryId,
    required String expectedSha256,
    String overrideName = '',
    String overrideUrl = '',
  }) {
    return _statusCall('mcp_catalog', () async {
      final response = await _mcpRegistry.importCuratedMcpServer(
        mcppb.ImportCuratedMcpServerRequest(
          entryId: entryId,
          expectedSha256: expectedSha256,
          overrideName: overrideName,
          overrideUrl: overrideUrl,
        ),
      );
      return _mcpServerToModel(response);
    });
  }

  McpServerTier _mcpTierToModel(mcppb.McpServerTier tier) {
    return switch (tier) {
      mcppb.McpServerTier.MCP_SERVER_TIER_BUNDLED => McpServerTier.bundled,
      mcppb.McpServerTier.MCP_SERVER_TIER_LOCAL_CONTAINER =>
        McpServerTier.localContainer,
      mcppb.McpServerTier.MCP_SERVER_TIER_REMOTE_URL => McpServerTier.remoteUrl,
      _ => McpServerTier.unspecified,
    };
  }

  mcppb.McpOAuthGrantType _oauthGrantTypeToProto(McpOAuthGrantType grantType) {
    return switch (grantType) {
      McpOAuthGrantType.clientCredentials =>
        mcppb.McpOAuthGrantType.MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS,
      McpOAuthGrantType.refreshToken =>
        mcppb.McpOAuthGrantType.MCP_OAUTH_GRANT_TYPE_REFRESH_TOKEN,
      McpOAuthGrantType.unspecified =>
        mcppb.McpOAuthGrantType.MCP_OAUTH_GRANT_TYPE_UNSPECIFIED,
    };
  }

  McpOAuthGrantType _oauthGrantTypeToModel(mcppb.McpOAuthConfigSummary oauth) {
    final wire = decodeClosedEnum(
      message: oauth,
      fieldNumber: 2,
      readValue: () => oauth.grantType,
      unknownValue: mcppb.McpOAuthGrantType.MCP_OAUTH_GRANT_TYPE_UNSPECIFIED,
    );
    return switch (wire) {
      mcppb.McpOAuthGrantType.MCP_OAUTH_GRANT_TYPE_CLIENT_CREDENTIALS =>
        McpOAuthGrantType.clientCredentials,
      mcppb.McpOAuthGrantType.MCP_OAUTH_GRANT_TYPE_REFRESH_TOKEN =>
        McpOAuthGrantType.refreshToken,
      _ => McpOAuthGrantType.unspecified,
    };
  }

  mcppb.McpOAuthConfigInput _oauthConfigToProto(McpOAuthConfigInput oauth) {
    return mcppb.McpOAuthConfigInput(
      grantType: _oauthGrantTypeToProto(oauth.grantType),
      tokenUrl: oauth.tokenUrl,
      clientId: oauth.clientId,
      clientSecret: oauth.clientSecret,
      refreshToken: oauth.refreshToken,
      scopes: oauth.scopes,
      resource: oauth.resource,
    );
  }

  McpServer _mcpServerToModel(mcppb.McpServerDescriptor server) {
    return McpServer(
      serverId: server.serverId,
      name: server.name,
      transport: server.transport,
      url: server.url,
      tier: switch (server.tier) {
        mcppb.McpServerTier.MCP_SERVER_TIER_BUNDLED => McpServerTier.bundled,
        mcppb.McpServerTier.MCP_SERVER_TIER_LOCAL_CONTAINER =>
          McpServerTier.localContainer,
        mcppb.McpServerTier.MCP_SERVER_TIER_REMOTE_URL =>
          McpServerTier.remoteUrl,
        _ => McpServerTier.unspecified,
      },
      enabled: server.enabled,
      liveness: switch (server.liveness) {
        mcppb.McpServerLiveness.MCP_SERVER_LIVENESS_UNKNOWN =>
          McpServerLiveness.unknown,
        mcppb.McpServerLiveness.MCP_SERVER_LIVENESS_UP => McpServerLiveness.up,
        mcppb.McpServerLiveness.MCP_SERVER_LIVENESS_DOWN =>
          McpServerLiveness.down,
        _ => McpServerLiveness.unspecified,
      },
      statusMessage: server.statusMessage,
      sandboxConfined: server.sandboxConfined,
      tools: server.tools
          .map(
            (tool) => ToolDescriptor(
              serverName: server.name,
              toolName: tool.toolName,
              policy: GrpcMappers.toolPolicyToModel(tool.policy),
              enabled: tool.enabled,
              present: tool.present,
            ),
          )
          .toList(),
      customHeaderNames: server.customHeaderNames,
      oauth: server.hasOauth() && server.oauth.configured
          ? McpOAuthConfigSummary(
              configured: server.oauth.configured,
              grantType: _oauthGrantTypeToModel(server.oauth),
              tokenUrl: server.oauth.tokenUrl,
              clientId: server.oauth.clientId,
              scopes: server.oauth.scopes,
              resource: server.oauth.resource,
            )
          : null,
      bearerTokenConfigured: server.bearerTokenConfigured,
    );
  }

  @override
  Future<List<AgentDescriptor>> listAgents() async {
    final response = await _sessions.listAgents(sessionpb.ListAgentsRequest());
    return response.agents.map(GrpcMappers.agentToModel).toList();
  }

  @override
  Future<List<Skill>> listSkills() {
    return _statusCall('skills', () async {
      final response = await _skills.listSkills(skillpb.ListSkillsRequest());
      _skillsRootWritable = response.skillsRootWritable;
      return response.skills.map(GrpcMappers.skillToModel).toList();
    });
  }

  @override
  Future<SkillLibrarySnapshot> listSkillLibrary() async {
    final skills = await listSkills();
    return SkillLibrarySnapshot(
      skills: skills,
      skillsRootWritable: _skillsRootWritable,
    );
  }

  // -------------------------------------------------------------------
  // Memory
  //
  // This client is a reader and a messenger: it holds no vault state, decides
  // nothing locally, and re-reads the whole state after every write. Failures
  // arrive as [TuringApiException] so the page can show the server's own
  // sentence — the compare-and-set refusals in particular are written for the
  // person holding the file open, and are not this client's to paraphrase.
  // -------------------------------------------------------------------

  @override
  Future<MemoryState> listMemoryState() {
    return _statusCall('memory', () async {
      final response = await _memory.listMemoryState(
        memorypb.ListMemoryStateRequest(),
      );
      return GrpcMappers.memoryStateToModel(response);
    });
  }

  @override
  Future<MemorySettings> setMemoryEnabled({required bool enabled}) {
    return setMemoryTierEnabled(tier: MemoryTier.unspecified, enabled: enabled);
  }

  @override
  Future<MemorySettings> setMemoryTierEnabled({
    required MemoryTier tier,
    required bool enabled,
  }) {
    return _statusCall('memory', () async {
      final response = await _memory.setMemoryEnabled(
        memorypb.SetMemoryEnabledRequest(
          enabled: enabled,
          tier: GrpcMappers.memoryTierFromModel(tier),
        ),
      );
      return GrpcMappers.memorySettingsToModel(response);
    });
  }

  @override
  Future<SessionMemorySettings> getSessionMemorySettings({
    required String sessionId,
  }) {
    return _statusCall('memory', () async {
      final response = await _memory.getSessionMemorySettings(
        memorypb.GetSessionMemorySettingsRequest(sessionId: sessionId),
      );
      return GrpcMappers.sessionMemorySettingsToModel(response);
    });
  }

  @override
  Future<SessionMemorySettings> setSessionMemorySettings({
    required String sessionId,
    required MemoryControl control,
  }) {
    return _statusCall('memory', () async {
      final request = memorypb.SetSessionMemorySettingsRequest(
        sessionId: sessionId,
      );
      final protoControl = GrpcMappers.memoryControlToProto(control);
      if (protoControl != null) {
        request.control = protoControl;
      }
      final response = await _memory.setSessionMemorySettings(request);
      return GrpcMappers.sessionMemorySettingsToModel(response);
    });
  }

  @override
  Future<MemoryNote> setMemoryNoteSensitivity({
    required String noteId,
    required MemorySensitivity sensitivity,
  }) {
    return _statusCall('memory', () async {
      final response = await _memory.setMemoryNoteSensitivity(
        memorypb.SetMemoryNoteSensitivityRequest(
          noteId: noteId,
          sensitivity: GrpcMappers.memorySensitivityFromModel(sensitivity),
        ),
      );
      return GrpcMappers.memoryNoteToModel(response);
    });
  }

  @override
  Future<MemorySettings> setMemoryTierSensitivity({
    required MemoryTier tier,
    required MemorySensitivity sensitivity,
  }) {
    return _statusCall('memory', () async {
      final response = await _memory.setMemoryTierSensitivity(
        memorypb.SetMemoryTierSensitivityRequest(
          tier: GrpcMappers.memoryTierFromModel(tier),
          sensitivity: GrpcMappers.memorySensitivityFromModel(sensitivity),
        ),
      );
      return GrpcMappers.memorySettingsToModel(response);
    });
  }

  @override
  Future<List<MemorySensitivityOverride>> listMemorySensitivityOverrides({
    MemorySensitivityTargetKind targetKind =
        MemorySensitivityTargetKind.unspecified,
    String targetId = '',
    MemorySensitivityDestinationKind destinationKind =
        MemorySensitivityDestinationKind.unspecified,
    String destination = '',
  }) {
    return _statusCall('memory', () async {
      final response = await _memory.listMemorySensitivityOverrides(
        memorypb.ListMemorySensitivityOverridesRequest(
          targetKind: GrpcMappers.memorySensitivityTargetKindFromModel(
            targetKind,
          ),
          targetId: targetId,
          destinationKind:
              GrpcMappers.memorySensitivityDestinationKindFromModel(
                destinationKind,
              ),
          destination: destination,
        ),
      );
      return response.overrides
          .map(GrpcMappers.memorySensitivityOverrideToModel)
          .toList(growable: false);
    });
  }

  @override
  Future<MemorySensitivityOverride> setMemorySensitivityOverride({
    required MemorySensitivityTargetKind targetKind,
    required String targetId,
    required MemorySensitivityDestinationKind destinationKind,
    required String destination,
    required bool allowed,
  }) {
    return _statusCall('memory', () async {
      final response = await _memory.setMemorySensitivityOverride(
        memorypb.SetMemorySensitivityOverrideRequest(
          targetKind: GrpcMappers.memorySensitivityTargetKindFromModel(
            targetKind,
          ),
          targetId: targetId,
          destinationKind:
              GrpcMappers.memorySensitivityDestinationKindFromModel(
                destinationKind,
              ),
          destination: destination,
          allowed: allowed,
        ),
      );
      return GrpcMappers.memorySensitivityOverrideToModel(response);
    });
  }

  @override
  Future<bool> deleteMemorySensitivityOverride({required String overrideId}) {
    return _statusCall('memory', () async {
      final response = await _memory.deleteMemorySensitivityOverride(
        memorypb.DeleteMemorySensitivityOverrideRequest(overrideId: overrideId),
      );
      return response.deleted;
    });
  }

  @override
  Future<MemorySettings> setMemoryAutoExtractEnabled({required bool enabled}) {
    return _statusCall('memory', () async {
      final response = await _memory.setMemoryAutoExtractEnabled(
        memorypb.SetMemoryAutoExtractEnabledRequest(enabled: enabled),
      );
      return GrpcMappers.memorySettingsToModel(response);
    });
  }

  @override
  Future<MemoryNoteRevisionsPage> listMemoryNoteRevisions({
    required String noteId,
    int limit = 50,
  }) {
    return _statusCall('memory', () async {
      final response = await _memory.listMemoryNoteRevisions(
        memorypb.ListMemoryNoteRevisionsRequest(noteId: noteId, limit: limit),
      );
      return GrpcMappers.memoryNoteRevisionsToModel(response);
    });
  }

  @override
  Future<MemoryTracesPage> listMemoryTraces({
    String sessionId = '',
    String runId = '',
    String noteId = '',
    MemoryTraceEventKind eventKind = MemoryTraceEventKind.unspecified,
    int limit = 25,
    String cursor = '',
  }) {
    return _statusCall('memory', () async {
      final response = await _memory.listMemoryTraces(
        memorypb.ListMemoryTracesRequest(
          sessionId: sessionId,
          runId: runId,
          noteId: noteId,
          eventKind: GrpcMappers.memoryTraceEventKindToProto(eventKind),
          page: commonpb.PageRequest(limit: limit, cursor: cursor),
        ),
      );
      return GrpcMappers.memoryTracesPageToModel(response);
    });
  }

  @override
  Future<MemoryNoteMutationResult> supersedeMemoryNote({
    required String noteId,
    required String expectedContentHash,
    required String newContent,
    String reason = '',
    String candidateId = '',
    String expectedCandidateHash = '',
    String supersedesNoteId = '',
  }) {
    return _statusCall('memory', () async {
      final response = await _memory.supersedeMemoryNote(
        memorypb.SupersedeMemoryNoteRequest(
          noteId: noteId,
          expectedContentHash: expectedContentHash,
          newContent: newContent,
          reason: reason,
          candidateId: candidateId,
          expectedCandidateHash: expectedCandidateHash,
          supersedesNoteId: supersedesNoteId,
        ),
      );
      return MemoryNoteMutationResult(
        note: GrpcMappers.memoryNoteToModel(response.note),
        revision: GrpcMappers.memoryNoteRevisionToModel(response.revision),
      );
    });
  }

  @override
  Future<MemoryNoteMutationResult> revertMemoryNoteRevision({
    required String noteId,
    required String targetRevisionId,
    required String expectedContentHash,
    String reason = '',
  }) {
    return _statusCall('memory', () async {
      final response = await _memory.revertMemoryNoteRevision(
        memorypb.RevertMemoryNoteRevisionRequest(
          noteId: noteId,
          targetRevisionId: targetRevisionId,
          expectedContentHash: expectedContentHash,
          reason: reason,
        ),
      );
      return MemoryNoteMutationResult(
        note: GrpcMappers.memoryNoteToModel(response.note),
        revision: GrpcMappers.memoryNoteRevisionToModel(response.revision),
      );
    });
  }

  @override
  Future<bool> deleteMemoryNote({
    required String noteId,
    required String expectedContentHash,
  }) {
    return _statusCall('memory', () async {
      final response = await _memory.deleteMemoryNote(
        memorypb.DeleteMemoryNoteRequest(
          noteId: noteId,
          expectedContentHash: expectedContentHash,
        ),
      );
      return response.deleted;
    });
  }

  @override
  Future<MemoryCandidate> promoteMemoryCandidate({
    required String candidateId,
    required String expectedCandidateHash,
    String editedContent = '',
  }) {
    return _statusCall('memory', () async {
      final response = await _memory.promoteMemoryCandidate(
        memorypb.PromoteMemoryCandidateRequest(
          candidateId: candidateId,
          expectedCandidateHash: expectedCandidateHash,
          editedContent: editedContent,
        ),
      );
      return GrpcMappers.memoryCandidateToModel(response.candidate);
    });
  }

  @override
  Future<MemoryCandidate> rejectMemoryCandidate({
    required String candidateId,
    String expectedCandidateHash = '',
    String reason = '',
  }) {
    return _statusCall('memory', () async {
      final response = await _memory.rejectMemoryCandidate(
        memorypb.RejectMemoryCandidateRequest(
          candidateId: candidateId,
          reason: reason,
          expectedCandidateHash: expectedCandidateHash,
        ),
      );
      return GrpcMappers.memoryCandidateToModel(response.candidate);
    });
  }

  @override
  Future<MemoryApplyResult> applyMemoryProfile({
    required String candidateId,
    required String content,
    required String expectedContentHash,
    String expectedCandidateHash = '',
  }) {
    return _statusCall('memory', () async {
      final response = await _memory.applyMemoryProfile(
        memorypb.ApplyMemoryProfileRequest(
          candidateId: candidateId,
          content: content,
          expectedContentHash: expectedContentHash,
          expectedCandidateHash: expectedCandidateHash,
        ),
      );
      return MemoryApplyResult(
        profile: GrpcMappers.memoryProfileToModel(response.profile),
        cleanupPending: response.cleanupPending,
      );
    });
  }

  @override
  Future<MemoryDocument> saveMemoryPersona({
    required String content,
    required String expectedContentHash,
  }) {
    return _statusCall('memory', () async {
      final response = await _memory.saveMemoryPersona(
        memorypb.SaveMemoryPersonaRequest(
          content: content,
          expectedContentHash: expectedContentHash,
        ),
      );
      return GrpcMappers.memoryPersonaToModel(response.persona);
    });
  }

  @override
  Future<MemoryDocument> saveMemoryProfile({
    required String content,
    required String expectedContentHash,
  }) {
    return _statusCall('memory', () async {
      final response = await _memory.saveMemoryProfile(
        memorypb.SaveMemoryProfileRequest(
          content: content,
          expectedContentHash: expectedContentHash,
        ),
      );
      return GrpcMappers.memoryProfileToModel(response.profile);
    });
  }

  /// Turns a transport failure into something the page can render without
  /// knowing what gRPC is, keeping the server's message verbatim. [area]
  /// names the fallback code and message, such as `memory_error`.
  static Future<T> _statusCall<T>(
    String area,
    Future<T> Function() request,
  ) async {
    try {
      return await request();
    } on grpc.GrpcError catch (error) {
      throw TuringApiException(
        code: _statusCode(error.code, fallback: '${area}_error'),
        message: error.message ?? 'the $area request failed',
      );
    }
  }

  /// The status names the memory, team and Needs-you pages branch on; anything
  /// else is reported as [fallback].
  static String _statusCode(int code, {required String fallback}) {
    switch (code) {
      case grpc.StatusCode.invalidArgument:
        return 'invalid_argument';
      case grpc.StatusCode.unauthenticated:
        return 'unauthenticated';
      case grpc.StatusCode.notFound:
        return 'not_found';
      case grpc.StatusCode.alreadyExists:
        return 'already_exists';
      case grpc.StatusCode.permissionDenied:
        return 'permission_denied';
      case grpc.StatusCode.resourceExhausted:
        return 'resource_exhausted';
      case grpc.StatusCode.failedPrecondition:
        return 'failed_precondition';
      case grpc.StatusCode.aborted:
        return 'aborted';
      case grpc.StatusCode.unimplemented:
        return 'unimplemented';
      case grpc.StatusCode.unavailable:
        return 'unavailable';
      case grpc.StatusCode.deadlineExceeded:
        return 'deadline_exceeded';
      default:
        return fallback;
    }
  }

  @override
  Future<Skill> setSkillEnabled({
    required String skillId,
    required bool enabled,
  }) async {
    final response = await _skills.setSkillEnabled(
      skillpb.SetSkillEnabledRequest(skillId: skillId, enabled: enabled),
    );
    return GrpcMappers.skillToModel(response);
  }

  @override
  Future<Skill> setSkillCapabilityGrant({
    required String skillId,
    required String capability,
    required bool granted,
  }) async {
    final response = await _skills.setSkillCapabilityGrant(
      skillpb.SetSkillCapabilityGrantRequest(
        skillId: skillId,
        capability: capability,
        granted: granted,
      ),
    );
    return GrpcMappers.skillToModel(response);
  }

  @override
  Future<StagedSkillImport> stageSkillImport({
    required String skillId,
    required List<SkillBundleFile> files,
    String sourceUrl = '',
    String expectedExistingBundleHash = '',
  }) {
    return _statusCall('skills', () async {
      final response = await _skills.stageSkillImport(
        skillpb.StageSkillImportRequest(
          skillId: skillId,
          sourceUrl: sourceUrl,
          expectedExistingBundleHash: expectedExistingBundleHash,
          files: [
            for (final file in files)
              skillpb.SkillBundleFile(
                path: file.path,
                content: file.content,
                executable: file.executable,
              ),
          ],
        ),
      );
      return GrpcMappers.stagedSkillImportToModel(response);
    });
  }

  @override
  Future<StagedSkillImportsSnapshot> listStagedSkillImports() {
    return _statusCall('skills', () async {
      final response = await _skills.listStagedSkillImports(
        skillpb.ListStagedSkillImportsRequest(),
      );
      return StagedSkillImportsSnapshot(
        imports: response.imports
            .map(GrpcMappers.stagedSkillImportToModel)
            .toList(growable: false),
        rollbacks: response.rollbacks
            .map(GrpcMappers.skillRollbackRecordToModel)
            .toList(growable: false),
      );
    });
  }

  @override
  Future<InstallStagedSkillResult> installStagedSkill({
    required String importId,
    required String expectedBundleHash,
  }) {
    return _statusCall('skills', () async {
      final response = await _skills.installStagedSkill(
        skillpb.InstallStagedSkillRequest(
          importId: importId,
          expectedBundleHash: expectedBundleHash,
        ),
      );
      return InstallStagedSkillResult(
        skill: GrpcMappers.skillToModel(response.skill),
        rollbackId: response.rollbackId,
        idempotentNoChange: response.idempotentNoChange,
      );
    });
  }

  @override
  Future<void> discardStagedSkillImport({required String importId}) {
    return _statusCall('skills', () async {
      await _skills.discardStagedSkillImport(
        skillpb.DiscardStagedSkillImportRequest(importId: importId),
      );
    });
  }

  @override
  Future<RollbackSkillInstallResult> rollbackSkillInstall({
    required String rollbackId,
    String expectedCurrentBundleHash = '',
  }) {
    return _statusCall('skills', () async {
      final response = await _skills.rollbackSkillInstall(
        skillpb.RollbackSkillInstallRequest(
          rollbackId: rollbackId,
          expectedCurrentBundleHash: expectedCurrentBundleHash,
        ),
      );
      return RollbackSkillInstallResult(
        skill: response.hasSkill()
            ? GrpcMappers.skillToModel(response.skill)
            : null,
        removed: response.removed,
      );
    });
  }

  @override
  Future<SkillDocument> getSkillDocument({required String skillId}) {
    return _statusCall('skills', () async {
      final response = await _skills.getSkillDocument(
        skillpb.GetSkillDocumentRequest(skillId: skillId),
      );
      return GrpcMappers.skillDocumentToModel(response);
    });
  }

  @override
  Future<PreviewSkillEditResult> previewSkillEdit({
    required String skillId,
    required String rawContent,
    required String expectedContentHash,
  }) {
    return _statusCall('skills', () async {
      final response = await _skills.previewSkillEdit(
        skillpb.PreviewSkillEditRequest(
          skillId: skillId,
          rawContent: rawContent,
          expectedContentHash: expectedContentHash,
        ),
      );
      return PreviewSkillEditResult(
        preview: GrpcMappers.skillToModel(response.preview),
        findings: response.findings
            .map(GrpcMappers.skillImportFindingToModel)
            .toList(growable: false),
        diff: GrpcMappers.skillImportDiffToModel(response.diff),
        stale: response.stale,
        currentContentHash: response.currentContentHash,
        writable: response.writable,
      );
    });
  }

  @override
  Future<SaveSkillDocumentResult> saveSkillDocument({
    required String skillId,
    required String rawContent,
    required String expectedContentHash,
    bool createNew = false,
  }) {
    return _statusCall('skills', () async {
      final response = await _skills.saveSkillDocument(
        skillpb.SaveSkillDocumentRequest(
          skillId: skillId,
          rawContent: rawContent,
          expectedContentHash: expectedContentHash,
          createNew: createNew,
        ),
      );
      return SaveSkillDocumentResult(
        document: GrpcMappers.skillDocumentToModel(response.document),
        stale: response.stale,
        changed: response.changed,
        rollbackId: response.rollbackId,
      );
    });
  }

  @override
  Future<CuratedSkillCatalogSnapshot> listCuratedSkillCatalog({
    String query = '',
    String category = '',
  }) {
    return _statusCall('skills', () async {
      final response = await _skills.listCuratedSkillCatalog(
        skillpb.ListCuratedSkillCatalogRequest(
          query: query,
          category: category,
        ),
      );
      return GrpcMappers.curatedSkillCatalogSnapshotToModel(response);
    });
  }

  @override
  Future<StagedSkillImport> stageCuratedSkill({
    required String entryId,
    required String expectedBundleSha256,
  }) {
    return _statusCall('skills', () async {
      final response = await _skills.stageCuratedSkill(
        skillpb.StageCuratedSkillRequest(
          entryId: entryId,
          expectedBundleSha256: expectedBundleSha256,
        ),
      );
      return GrpcMappers.stagedSkillImportToModel(response);
    });
  }

  @override
  Future<List<SkillProposal>> listSkillProposals({
    SkillProposalStatus? status,
    String skillId = '',
  }) {
    return _statusCall('skills', () async {
      final response = await _skills.listSkillProposals(
        skillpb.ListSkillProposalsRequest(
          status: GrpcMappers.skillProposalStatusToProto(status),
          skillId: skillId,
        ),
      );
      return response.proposals
          .map(GrpcMappers.skillProposalToModel)
          .toList(growable: false);
    });
  }

  @override
  Future<SkillProposal> getSkillProposal({required String proposalId}) {
    return _statusCall('skills', () async {
      final response = await _skills.getSkillProposal(
        skillpb.GetSkillProposalRequest(proposalId: proposalId),
      );
      return GrpcMappers.skillProposalToModel(response);
    });
  }

  @override
  Future<AcceptSkillProposalResult> acceptSkillProposal({
    required String proposalId,
    required String expectedBundleHash,
  }) {
    return _statusCall('skills', () async {
      final response = await _skills.acceptSkillProposal(
        skillpb.AcceptSkillProposalRequest(
          proposalId: proposalId,
          expectedBundleHash: expectedBundleHash,
        ),
      );
      return AcceptSkillProposalResult(
        proposal: GrpcMappers.skillProposalToModel(response.proposal),
        skill: GrpcMappers.skillToModel(response.skill),
        rollbackId: response.rollbackId,
        requiresCapabilityRegrant: response.requiresCapabilityRegrant,
      );
    });
  }

  @override
  Future<SkillProposal> rejectSkillProposal({required String proposalId}) {
    return _statusCall('skills', () async {
      final response = await _skills.rejectSkillProposal(
        skillpb.RejectSkillProposalRequest(proposalId: proposalId),
      );
      return GrpcMappers.skillProposalToModel(response.proposal);
    });
  }

  @override
  Future<RollbackSkillProposalResult> rollbackSkillProposal({
    required String proposalId,
    String expectedCurrentBundleHash = '',
  }) {
    return _statusCall('skills', () async {
      final response = await _skills.rollbackSkillProposal(
        skillpb.RollbackSkillProposalRequest(
          proposalId: proposalId,
          expectedCurrentBundleHash: expectedCurrentBundleHash,
        ),
      );
      return RollbackSkillProposalResult(
        proposal: GrpcMappers.skillProposalToModel(response.proposal),
        skill: response.hasSkill()
            ? GrpcMappers.skillToModel(response.skill)
            : null,
        removed: response.removed,
      );
    });
  }

  @override
  Future<List<AgentProfile>> listAgentProfiles() async {
    final snapshot = await listAgentProfileLibrary();
    return snapshot.profiles;
  }

  @override
  Future<AgentProfileLibrarySnapshot> listAgentProfileLibrary() {
    return _statusCall('team', () async {
      final response = await _team.listAgentProfiles(
        teampb.ListAgentProfilesRequest(),
      );
      return AgentProfileLibrarySnapshot(
        profiles: response.profiles
            .map(GrpcMappers.agentProfileToModel)
            .toList(),
        teamRootWritable: response.teamRootWritable,
      );
    });
  }

  @override
  Future<AgentProfileDocument> getAgentProfileDocument({
    required String profileId,
  }) {
    return _statusCall('team', () async {
      final response = await _team.getAgentProfileDocument(
        teampb.GetAgentProfileDocumentRequest(profileId: profileId),
      );
      return GrpcMappers.agentProfileDocumentToModel(response);
    });
  }

  @override
  Future<PreviewAgentProfileEditResult> previewAgentProfileEdit({
    required String profileId,
    required String rawContent,
    required String expectedContentHash,
  }) {
    return _statusCall('team', () async {
      final response = await _team.previewAgentProfileEdit(
        teampb.PreviewAgentProfileEditRequest(
          profileId: profileId,
          rawContent: rawContent,
          expectedContentHash: expectedContentHash,
        ),
      );
      return PreviewAgentProfileEditResult(
        preview: GrpcMappers.agentProfileToModel(response.preview),
        diff: response.diff,
        authorityChanged: response.authorityChanged,
        stale: response.stale,
        currentContentHash: response.currentContentHash,
        writable: response.writable,
      );
    });
  }

  @override
  Future<SaveAgentProfileDocumentResult> saveAgentProfileDocument({
    required String profileId,
    required String rawContent,
    required String expectedContentHash,
    bool createNew = false,
  }) {
    return _statusCall('team', () async {
      final response = await _team.saveAgentProfileDocument(
        teampb.SaveAgentProfileDocumentRequest(
          profileId: profileId,
          rawContent: rawContent,
          expectedContentHash: expectedContentHash,
          createNew: createNew,
        ),
      );
      return SaveAgentProfileDocumentResult(
        document: GrpcMappers.agentProfileDocumentToModel(response.document),
        stale: response.stale,
        changed: response.changed,
        authorityChanged: response.authorityChanged,
      );
    });
  }

  @override
  Future<ServerSettingsSnapshot> getServerSettings() {
    return _statusCall('settings', () async {
      final response = await _settings.getServerSettings(
        settingspb.GetServerSettingsRequest(),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.serverSettingsSnapshotToModel(response);
    });
  }

  @override
  Future<ServerSettingsUpdateResult> updateServerSettingsGroup({
    required ServerSettingsGroup group,
    required int expectedRevision,
    Map<String, int> dependencyRevisions = const {},
    DelegationServerSettings? delegation,
    ApprovalsServerSettings? approvals,
    StreamingServerSettings? streaming,
    QueueServerSettings? queue,
    RetentionServerSettings? retention,
  }) {
    return _statusCall('settings', () async {
      final request = settingspb.UpdateServerSettingsGroupRequest(
        expectedRevision: Int64(expectedRevision),
      );
      for (final entry in dependencyRevisions.entries) {
        request.dependencyRevisions[entry.key] = Int64(entry.value);
      }
      switch (group) {
        case ServerSettingsGroup.delegation:
          request.group =
              settingspb.ServerSettingsGroup.SERVER_SETTINGS_GROUP_DELEGATION;
          if (delegation != null) {
            request.delegation = settingspb.DelegationServerSettings(
              agentTeamEnabled: delegation.agentTeamEnabled,
              maxDelegationsPerRun: delegation.maxDelegationsPerRun,
              delegationResultMaxBytes: delegation.delegationResultMaxBytes,
            );
          }
        case ServerSettingsGroup.approvals:
          request.group =
              settingspb.ServerSettingsGroup.SERVER_SETTINGS_GROUP_APPROVALS;
          if (approvals != null) {
            request.approvals = settingspb.ApprovalsServerSettings(
              approvalTimeoutMs: approvals.approvalTimeoutMs,
            );
          }
        case ServerSettingsGroup.streaming:
          request.group =
              settingspb.ServerSettingsGroup.SERVER_SETTINGS_GROUP_STREAMING;
          if (streaming != null) {
            request.streaming = settingspb.StreamingServerSettings(
              deltaFlushIntervalMs: streaming.deltaFlushIntervalMs,
              deltaFlushMaxBytes: streaming.deltaFlushMaxBytes,
            );
          }
        case ServerSettingsGroup.queue:
          request.group =
              settingspb.ServerSettingsGroup.SERVER_SETTINGS_GROUP_QUEUE;
          if (queue != null) {
            request.queue = settingspb.QueueServerSettings(
              queueMaxWaitMs: Int64(queue.queueMaxWaitMs),
              queueNoWorkerTimeoutMs: Int64(queue.queueNoWorkerTimeoutMs),
              queueTimeoutPolicy: queue.queueTimeoutPolicy,
              jobMaxAttempts: queue.jobMaxAttempts,
            );
          }
        case ServerSettingsGroup.retention:
          request.group =
              settingspb.ServerSettingsGroup.SERVER_SETTINGS_GROUP_RETENTION;
          if (retention != null) {
            request.retention = settingspb.RetentionServerSettings(
              eventsDays: retention.eventsDays,
              auditDays: retention.auditDays,
              toolResultsDays: retention.toolResultsDays,
              rejectedCandidatesDays: retention.rejectedCandidatesDays,
              channelEnvelopesDays: retention.channelEnvelopesDays,
              trashDays: retention.trashDays,
              batchLimit: retention.batchLimit,
            );
          }
      }
      final response = await _settings.updateServerSettingsGroup(request);
      return GrpcMappers.serverSettingsUpdateResultToModel(response);
    });
  }

  @override
  Future<DatabaseSecurityStatus> getDatabaseSecurityStatus() {
    return _statusCall('database_security', () async {
      final response = await _dbSecurity.getDatabaseSecurityStatus(
        dbsecpb.GetDatabaseSecurityStatusRequest(),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.databaseSecurityStatusToModel(response);
    });
  }

  @override
  Future<WrappedKeyEnvelope?> fetchDatabaseKeyWrapper() {
    return _statusCall('database_security', () async {
      final response = await _dbSecurity.fetchWrapper(
        dbsecpb.FetchWrapperRequest(),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      if (!response.present || !response.hasEnvelope()) return null;
      return GrpcMappers.wrappedKeyEnvelopeToModel(response.envelope);
    });
  }

  @override
  Future<void> storeDatabaseKeyWrapper({
    WrappedKeyEnvelope? envelope,
    bool stagingRotation = false,
    bool commitRotation = false,
  }) {
    return _statusCall('database_security', () async {
      final req = dbsecpb.StoreWrapperRequest(
        stagingRotation: stagingRotation,
        commitRotation: commitRotation,
      );
      if (envelope != null) {
        req.envelope = GrpcMappers.wrappedKeyEnvelopeToProto(envelope);
      }
      await _dbSecurity.storeWrapper(req);
    });
  }

  @override
  Future<DatabaseSecurityStatus> unlockDatabase({required List<int> dek}) {
    return _statusCall('database_security', () async {
      final response = await _dbSecurity.unlockDatabase(
        dbsecpb.UnlockDatabaseRequest(dek: dek),
      );
      return GrpcMappers.databaseSecurityStatusToModel(response.status);
    });
  }

  @override
  Future<DatabaseSecurityStatus> startEncryptionMigration({
    required EncryptionMigrationDirection direction,
    List<int>? newDek,
    WrappedKeyEnvelope? newWrapper,
    bool acknowledgeExistingEncryptedBackups = false,
  }) {
    return _statusCall('database_security', () async {
      final req = dbsecpb.StartEncryptionMigrationRequest(
        direction: switch (direction) {
          EncryptionMigrationDirection.encrypt =>
            dbsecpb.EncryptionMigrationDirection
                .ENCRYPTION_MIGRATION_DIRECTION_ENCRYPT,
          EncryptionMigrationDirection.rotateDek =>
            dbsecpb.EncryptionMigrationDirection
                .ENCRYPTION_MIGRATION_DIRECTION_ROTATE_DEK,
          EncryptionMigrationDirection.rollback =>
            dbsecpb.EncryptionMigrationDirection
                .ENCRYPTION_MIGRATION_DIRECTION_ROLLBACK,
        },
        newDek: newDek ?? const [],
        acknowledgeExistingEncryptedBackups:
            acknowledgeExistingEncryptedBackups,
      );
      if (newWrapper != null) {
        req.newWrapper = GrpcMappers.wrappedKeyEnvelopeToProto(newWrapper);
      }
      final response = await _dbSecurity.startEncryptionMigration(req);
      return GrpcMappers.databaseSecurityStatusToModel(response.status);
    });
  }

  @override
  Future<DatabaseSecurityStatus> cancelEncryptionMigration() {
    return _statusCall('database_security', () async {
      final response = await _dbSecurity.cancelEncryptionMigration(
        dbsecpb.CancelEncryptionMigrationRequest(),
      );
      return GrpcMappers.databaseSecurityStatusToModel(response.status);
    });
  }

  @override
  Future<ArtifactInventorySnapshot> getArtifactInventory() {
    return _statusCall('database_security', () async {
      final response = await _dbSecurity.getArtifactInventory(
        dbsecpb.GetArtifactInventoryRequest(),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.artifactInventoryToModel(response);
    });
  }

  @override
  Future<LegacySkillRecoveryDropResult> dropLegacySkillRecovery({
    required int expectedRowCount,
    required bool confirmed,
  }) {
    return _statusCall('database_security', () async {
      final response = await _dbSecurity.dropLegacySkillRecovery(
        dbsecpb.DropLegacySkillRecoveryRequest(
          expectedRowCount: expectedRowCount,
          confirmed: confirmed,
        ),
      );
      return LegacySkillRecoveryDropResult(
        droppedRows: response.droppedRows,
        verifiedBackupId: response.verifiedBackupId,
      );
    });
  }

  @override
  Future<KeyLossRecoveryResult> recoverFromKeyLoss({
    required KeyLossRecoveryAction action,
    required bool confirmed,
    bool acknowledgedDataLossWindow = false,
  }) {
    return _statusCall('database_security', () async {
      final response = await _dbSecurity.recoverFromKeyLoss(
        dbsecpb.RecoverFromKeyLossRequest(
          action: switch (action) {
            KeyLossRecoveryAction.promotePredecessor =>
              dbsecpb.KeyLossRecoveryAction
                  .KEY_LOSS_RECOVERY_ACTION_PROMOTE_PREDECESSOR,
            KeyLossRecoveryAction.createFreshDatabase =>
              dbsecpb.KeyLossRecoveryAction
                  .KEY_LOSS_RECOVERY_ACTION_CREATE_FRESH_DATABASE,
          },
          confirmed: confirmed,
          acknowledgedDataLossWindow: acknowledgedDataLossWindow,
        ),
      );
      return KeyLossRecoveryResult(
        archivedUnreadablePath: response.archivedUnreadablePath,
        status: GrpcMappers.databaseSecurityStatusToModel(response.status),
      );
    });
  }

  @override
  Future<RetireDatabaseResult> retireDatabase({
    required bool confirmed,
    required bool clientKeyHolderQuiesced,
    required bool kekDestroyedInKeystore,
    bool removeEncryptedFiles = false,
    bool prepareOnly = false,
  }) {
    return _statusCall('database_security', () async {
      final response = await _dbSecurity.retireDatabase(
        dbsecpb.RetireDatabaseRequest(
          confirmed: confirmed,
          clientKeyHolderQuiesced: clientKeyHolderQuiesced,
          kekDestroyedInKeystore: kekDestroyedInKeystore,
          removeEncryptedFiles: removeEncryptedFiles,
          prepareOnly: prepareOnly,
        ),
      );
      return RetireDatabaseResult(
        receipt: GrpcMappers.databaseRetirementReceiptToModel(response.receipt),
        status: GrpcMappers.databaseSecurityStatusToModel(response.status),
      );
    });
  }

  @override
  Future<ManagedBackupResult> createManagedBackup() {
    return _statusCall('database_security', () async {
      final response = await _dbSecurity.createManagedBackup(
        dbsecpb.CreateManagedBackupRequest(),
      );
      return ManagedBackupResult(
        backupId: response.backupId,
        encrypted: response.encrypted,
        databaseSizeBytes: response.databaseSizeBytes.toInt(),
        databaseSha256: response.databaseSha256,
        schemaVersion: response.schemaVersion,
      );
    });
  }

  @override
  Future<DestroyPredecessorsResult> destroyPlaintextPredecessors({
    required bool confirmed,
  }) {
    return _statusCall('database_security', () async {
      final response = await _dbSecurity.destroyPlaintextPredecessors(
        dbsecpb.DestroyPlaintextPredecessorsRequest(confirmed: confirmed),
      );
      return DestroyPredecessorsResult(
        removedPaths: List<String>.from(response.removedPaths),
        status: GrpcMappers.databaseSecurityStatusToModel(response.status),
      );
    });
  }

  @override
  Future<List<RemoteOperation>> listRemoteOperations({
    required String sessionId,
  }) {
    return _statusCall('mcp_operations', () async {
      final response = await _mcpRegistry.listRemoteOperations(
        mcppb.ListRemoteOperationsRequest(sessionId: sessionId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return response.operations
          .map(GrpcMappers.remoteOperationToModel)
          .toList();
    });
  }

  @override
  Future<RemoteOperation> getRemoteOperation({required String operationId}) {
    return _statusCall('mcp_operations', () async {
      final response = await _mcpRegistry.getRemoteOperation(
        mcppb.GetRemoteOperationRequest(operationId: operationId),
      );
      return GrpcMappers.remoteOperationToModel(response);
    });
  }

  @override
  Future<CancelRemoteOperationReceipt> cancelRemoteOperation({
    required String operationId,
  }) {
    return _statusCall('mcp_operations', () async {
      final response = await _mcpRegistry.cancelRemoteOperation(
        mcppb.CancelRemoteOperationRequest(operationId: operationId),
      );
      return CancelRemoteOperationReceipt(
        operation: GrpcMappers.remoteOperationToModel(response.operation),
        receiptSummary: response.receiptSummary,
      );
    });
  }

  @override
  Future<List<McpElicitationRequest>> listPendingElicitations({
    String sessionId = '',
  }) {
    return _statusCall('mcp_elicitation', () async {
      final response = await _mcpRegistry.listPendingElicitations(
        mcppb.ListPendingElicitationsRequest(sessionId: sessionId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return response.elicitations
          .map(GrpcMappers.mcpElicitationToModel)
          .toList();
    });
  }

  @override
  Future<McpElicitationRequest> getElicitation({
    required String elicitationId,
  }) {
    return _statusCall('mcp_elicitation', () async {
      final response = await _mcpRegistry.getElicitation(
        mcppb.GetElicitationRequest(elicitationId: elicitationId),
      );
      return GrpcMappers.mcpElicitationToModel(response);
    });
  }

  @override
  Future<McpElicitationRequest> submitElicitationResponse({
    required String elicitationId,
    required Map<String, Map<String, dynamic>> answers,
    required bool egressAcknowledged,
    bool urlCompleted = false,
  }) {
    return _statusCall('mcp_elicitation', () async {
      final wireAnswers = answers.entries
          .map(
            (e) => mcppb.McpElicitationPromptAnswer(
              requestKey: e.key,
              content: GrpcMappers.mapToStruct(e.value),
            ),
          )
          .toList();
      final response = await _mcpRegistry.submitElicitationResponse(
        mcppb.SubmitElicitationResponseRequest(
          elicitationId: elicitationId,
          answers: wireAnswers,
          egressAcknowledged: egressAcknowledged,
          urlCompleted: urlCompleted,
        ),
      );
      return GrpcMappers.mcpElicitationToModel(response.elicitation);
    });
  }

  @override
  Future<McpElicitationRequest> declineElicitation({
    required String elicitationId,
    String action = 'decline',
  }) {
    return _statusCall('mcp_elicitation', () async {
      final response = await _mcpRegistry.declineElicitation(
        mcppb.DeclineElicitationRequest(
          elicitationId: elicitationId,
          action: action,
        ),
      );
      return GrpcMappers.mcpElicitationToModel(response.elicitation);
    });
  }

  @override
  Future<List<Delegation>> listDelegations({required String parentSessionId}) {
    return _statusCall('team', () async {
      // Chat startup waits on this read, like history.
      final response = await _team.listDelegations(
        teampb.ListDelegationsRequest(parentSessionId: parentSessionId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return response.delegations.map(GrpcMappers.delegationToModel).toList();
    });
  }

  @override
  Future<Delegation> getDelegation({required String delegationId}) {
    return _statusCall('team', () async {
      final response = await _team.getDelegation(
        teampb.GetDelegationRequest(delegationId: delegationId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.delegationToModel(response);
    });
  }

  @override
  Future<AttentionPage> listAttention({String? cursor, int limit = 100}) {
    return _statusCall('attention', () async {
      final response = await _attention.listAttention(
        attentiongrpc.ListAttentionRequest(
          page: commonpb.PageRequest(limit: limit, cursor: cursor ?? ''),
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.attentionPageToModel(response);
    });
  }

  @override
  Future<void> dismissAttention({
    required String automationId,
    required String occurrenceKey,
  }) {
    return _statusCall('attention', () async {
      await _attention.dismissAttention(
        attentiongrpc.DismissAttentionRequest(
          automationId: automationId,
          occurrenceKey: occurrenceKey,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
    });
  }

  @override
  Future<LocalEngine?> getLocalEngine() async {
    final response = await _sessions.getConfig(
      sessionpb.GetConfigRequest(),
      options: grpc.CallOptions(timeout: _startupUnaryTimeout),
    );
    for (final provider in response.providers) {
      // The backend reports a provider enabled exactly when it lists models.
      if (provider.provider != commonpb.ModelProvider.MODEL_PROVIDER_OLLAMA ||
          provider.models.isEmpty) {
        continue;
      }
      final model = provider.models.firstWhere(
        (candidate) => candidate.model == provider.defaultModel,
        orElse: () => provider.models.first,
      );
      return LocalEngine(label: model.engine, model: model.model);
    }
    final config = GrpcMappers.localEnginesConfigToModel(response);
    final preferred = config.defaultEngine;
    if (preferred != null && preferred.available) {
      return LocalEngine(label: preferred.effectiveLabel, model: preferred.model);
    }
    return null;
  }

  @override
  Future<LocalEnginesConfig> getLocalEnginesConfig() async {
    final response = await _sessions.getConfig(
      sessionpb.GetConfigRequest(),
      options: grpc.CallOptions(timeout: _startupUnaryTimeout),
    );
    return GrpcMappers.localEnginesConfigToModel(response);
  }

  @override
  Future<SessionLocalEngine> getSessionLocalEngine({
    required String sessionId,
  }) async {
    final response = await _sessions.getSessionLocalEngine(
      sessionpb.GetSessionLocalEngineRequest(sessionId: sessionId),
      options: grpc.CallOptions(timeout: _startupUnaryTimeout),
    );
    return GrpcMappers.sessionLocalEngineToModel(response);
  }

  @override
  Future<SessionLocalEngine> setSessionLocalEngine({
    required String sessionId,
    required String localEngineId,
  }) async {
    final response = await _sessions.setSessionLocalEngine(
      sessionpb.SetSessionLocalEngineRequest(
        sessionId: sessionId,
        localEngineId: localEngineId,
      ),
    );
    return GrpcMappers.sessionLocalEngineToModel(response);
  }

  @override
  Future<SessionLocalEngine> clearSessionLocalEngine({
    required String sessionId,
  }) async {
    final response = await _sessions.clearSessionLocalEngine(
      sessionpb.ClearSessionLocalEngineRequest(sessionId: sessionId),
    );
    return GrpcMappers.sessionLocalEngineToModel(response);
  }

  @override
  Future<RemoteEgressDisclosure> prepareDelegationEgress({
    required String delegationId,
  }) {
    return _statusCall('team', () async {
      final response = await _team.prepareDelegationEgress(
        teampb.PrepareDelegationEgressRequest(delegationId: delegationId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return _disclosureFromProto(response.disclosure);
    });
  }

  @override
  Future<Delegation> decideDelegationEgress({
    required String delegationId,
    RemoteEgressConsent? consent,
  }) {
    return _statusCall('team', () async {
      final response = await _team.decideDelegationEgress(
        teampb.DecideDelegationEgressRequest(
          delegationId: delegationId,
          consent: consent == null
              ? null
              : commonpb.RemoteEgressConsent(
                  challenge: consent.challenge,
                  acknowledged: true,
                  acknowledgedDataCategories: consent.acknowledgedDataCategories
                      .map(_egressCategoryToProto),
                ),
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.delegationToModel(response);
    });
  }

  @override
  Future<AgentProfile> setAgentProfileEnabled({
    required String profileId,
    required bool enabled,
  }) {
    return _statusCall('team', () async {
      final response = await _team.setAgentProfileEnabled(
        teampb.SetAgentProfileEnabledRequest(
          profileId: profileId,
          enabled: enabled,
        ),
      );
      return GrpcMappers.agentProfileToModel(response);
    });
  }

  @override
  Future<AgentProfile> grantAgentProfile({
    required String profileId,
    required String revision,
  }) {
    return _statusCall('team', () async {
      final response = await _team.grantAgentProfile(
        teampb.GrantAgentProfileRequest(
          profileId: profileId,
          revision: revision,
        ),
      );
      return GrpcMappers.agentProfileToModel(response);
    });
  }

  @override
  Future<A2aPeersCatalog> listA2aPeers() {
    return _statusCall('a2a', () async {
      final response = await _a2a.listA2aPeers(
        a2apb.ListA2aPeersRequest(),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.a2aPeersCatalogToModel(response);
    });
  }

  @override
  Future<A2aPeer> registerA2aPeer({
    required String name,
    required String baseUrl,
    A2aAuthScheme authScheme = A2aAuthScheme.none,
    String authHeader = '',
    String credential = '',
    required bool consentAcknowledged,
  }) {
    return _statusCall('a2a', () async {
      final response = await _a2a.registerA2aPeer(
        a2apb.RegisterA2aPeerRequest(
          name: name,
          baseUrl: baseUrl,
          authScheme: GrpcMappers.a2aAuthSchemeToProto(authScheme),
          authHeader: authHeader,
          credential: credential,
          consentAcknowledged: consentAcknowledged,
        ),
      );
      return GrpcMappers.a2aPeerToModel(response);
    });
  }

  @override
  Future<A2aPeer> setA2aPeerEnabled({
    required String peerId,
    required bool enabled,
  }) {
    return _statusCall('a2a', () async {
      final response = await _a2a.setA2aPeerEnabled(
        a2apb.SetA2aPeerEnabledRequest(peerId: peerId, enabled: enabled),
      );
      return GrpcMappers.a2aPeerToModel(response);
    });
  }

  @override
  Future<A2aPeer> refreshA2aPeerCard({required String peerId}) {
    return _statusCall('a2a', () async {
      final response = await _a2a.refreshA2aPeerCard(
        a2apb.RefreshA2aPeerCardRequest(peerId: peerId),
      );
      return GrpcMappers.a2aPeerToModel(response);
    });
  }

  @override
  Future<A2aPeer> rotateA2aPeerCredential({
    required String peerId,
    required A2aAuthScheme authScheme,
    String authHeader = '',
    String credential = '',
  }) {
    return _statusCall('a2a', () async {
      final response = await _a2a.rotateA2aPeerCredential(
        a2apb.RotateA2aPeerCredentialRequest(
          peerId: peerId,
          authScheme: GrpcMappers.a2aAuthSchemeToProto(authScheme),
          authHeader: authHeader,
          credential: credential,
        ),
      );
      return GrpcMappers.a2aPeerToModel(response);
    });
  }

  @override
  Future<void> deleteA2aPeer({required String peerId}) {
    return _statusCall('a2a', () async {
      await _a2a.deleteA2aPeer(a2apb.DeleteA2aPeerRequest(peerId: peerId));
    });
  }

  @override
  Future<List<ExternalAgent>> listExternalAgents() async {
    final response = await _externalAgents.listExternalAgents(
      agentpb.ListExternalAgentsRequest(),
    );
    return response.agents.map(GrpcMappers.externalAgentToModel).toList();
  }

  @override
  Future<ExternalAgent> createExternalAgent({
    required String displayName,
    required ExternalAgentProvider provider,
    required String baseUrl,
    required String model,
    required String credentialRef,
    ExternalAgentWireProtocol wireProtocol = ExternalAgentWireProtocol.auto,
    int contextWindowTokens = 0,
    int maxOutputTokens = 0,
    bool supportsVision = false,
  }) async {
    final response = await _externalAgents.createExternalAgent(
      agentpb.CreateExternalAgentRequest(
        displayName: displayName,
        provider: GrpcMappers.externalAgentProviderToProto(provider),
        baseUrl: baseUrl,
        model: model,
        credentialRef: credentialRef,
        wireProtocol: GrpcMappers.externalAgentWireProtocolToProto(
          wireProtocol,
        ),
        contextWindowTokens: contextWindowTokens,
        maxOutputTokens: maxOutputTokens,
        supportsVision: supportsVision,
      ),
    );
    return GrpcMappers.externalAgentToModel(response);
  }

  @override
  Future<ExternalAgent> updateExternalAgent({
    required String agentId,
    required String displayName,
    required ExternalAgentProvider provider,
    required String baseUrl,
    required String model,
    required String credentialRef,
    ExternalAgentWireProtocol wireProtocol = ExternalAgentWireProtocol.auto,
    int contextWindowTokens = 0,
    int maxOutputTokens = 0,
    bool supportsVision = false,
  }) async {
    final response = await _externalAgents.updateExternalAgent(
      agentpb.UpdateExternalAgentRequest(
        agentId: agentId,
        displayName: displayName,
        provider: GrpcMappers.externalAgentProviderToProto(provider),
        baseUrl: baseUrl,
        model: model,
        credentialRef: credentialRef,
        wireProtocol: GrpcMappers.externalAgentWireProtocolToProto(
          wireProtocol,
        ),
        contextWindowTokens: contextWindowTokens,
        maxOutputTokens: maxOutputTokens,
        supportsVision: supportsVision,
      ),
    );
    return GrpcMappers.externalAgentToModel(response);
  }

  @override
  Future<void> deleteExternalAgent({required String agentId}) async {
    await _externalAgents.deleteExternalAgent(
      agentpb.DeleteExternalAgentRequest(agentId: agentId),
    );
  }

  @override
  Future<ExternalAgent?> getSessionAgent({required String sessionId}) async {
    final response = await _externalAgents.getSessionAgent(
      agentpb.GetSessionAgentRequest(sessionId: sessionId),
      options: grpc.CallOptions(timeout: _startupUnaryTimeout),
    );
    return _sessionAgentOrLocal(response);
  }

  @override
  Future<ExternalAgent?> setSessionAgent({
    required String sessionId,
    required String agentId,
  }) async {
    final response = await _externalAgents.setSessionAgent(
      agentpb.SetSessionAgentRequest(sessionId: sessionId, agentId: agentId),
    );
    return _sessionAgentOrLocal(response);
  }

  @override
  Future<ExternalAgent?> clearSessionAgent({required String sessionId}) async {
    final response = await _externalAgents.clearSessionAgent(
      agentpb.ClearSessionAgentRequest(sessionId: sessionId),
    );
    return _sessionAgentOrLocal(response);
  }

  /// An absent agent is not a missing field: it is the local assistant, which
  /// is what every conversation does unless someone routed it elsewhere.
  ExternalAgent? _sessionAgentOrLocal(agentpb.SessionAgentResponse response) {
    if (!response.hasAgent()) return null;
    return GrpcMappers.externalAgentToModel(response.agent);
  }

  @override
  Future<AgentHarnessListResult> listAgentHarnesses() async {
    final response = await _agentHarnesses.listAgentHarnesses(
      harnesspb.ListAgentHarnessesRequest(),
    );
    return GrpcMappers.agentHarnessListResultToModel(response);
  }

  @override
  Future<AvailableHarnessProfilesResult> listAvailableHarnessProfiles() async {
    final response = await _agentHarnesses.listAvailableHarnessProfiles(
      harnesspb.ListAvailableHarnessProfilesRequest(),
    );
    return GrpcMappers.availableHarnessProfilesResultToModel(response);
  }

  @override
  Future<AgentHarness> createAgentHarness({
    required String displayName,
    required AgentHarnessVendor vendor,
    required AgentHarnessTransport transport,
    required String profileId,
    String modelOverride = '',
    AgentHarnessGovernanceMode governanceMode =
        AgentHarnessGovernanceMode.turingMcpOnly,
    bool turingMcpBridgeEnabled = false,
    bool ephemeralSessionMode = true,
    bool enabled = true,
  }) async {
    final response = await _agentHarnesses.createAgentHarness(
      harnesspb.CreateAgentHarnessRequest(
        displayName: displayName,
        vendor: GrpcMappers.agentHarnessVendorToProto(vendor),
        transport: GrpcMappers.agentHarnessTransportToProto(transport),
        profileId: profileId,
        modelOverride: modelOverride,
        governanceMode: GrpcMappers.agentHarnessGovernanceModeToProto(
          governanceMode,
        ),
        turingMcpBridgeEnabled: turingMcpBridgeEnabled,
        ephemeralSessionMode: ephemeralSessionMode,
        enabled: enabled,
      ),
    );
    return GrpcMappers.agentHarnessToModel(response);
  }

  @override
  Future<AgentHarness> updateAgentHarness({
    required String harnessId,
    required String displayName,
    required AgentHarnessVendor vendor,
    required AgentHarnessTransport transport,
    required String profileId,
    String modelOverride = '',
    AgentHarnessGovernanceMode governanceMode =
        AgentHarnessGovernanceMode.turingMcpOnly,
    bool turingMcpBridgeEnabled = false,
    bool ephemeralSessionMode = true,
    bool enabled = true,
  }) async {
    final response = await _agentHarnesses.updateAgentHarness(
      harnesspb.UpdateAgentHarnessRequest(
        harnessId: harnessId,
        displayName: displayName,
        vendor: GrpcMappers.agentHarnessVendorToProto(vendor),
        transport: GrpcMappers.agentHarnessTransportToProto(transport),
        profileId: profileId,
        modelOverride: modelOverride,
        governanceMode: GrpcMappers.agentHarnessGovernanceModeToProto(
          governanceMode,
        ),
        turingMcpBridgeEnabled: turingMcpBridgeEnabled,
        ephemeralSessionMode: ephemeralSessionMode,
        enabled: enabled,
      ),
    );
    return GrpcMappers.agentHarnessToModel(response);
  }

  @override
  Future<void> deleteAgentHarness({required String harnessId}) async {
    await _agentHarnesses.deleteAgentHarness(
      harnesspb.DeleteAgentHarnessRequest(harnessId: harnessId),
    );
  }

  @override
  Future<AgentHarness?> getSessionAgentHarness({
    required String sessionId,
  }) async {
    final response = await _agentHarnesses.getSessionAgentHarness(
      harnesspb.GetSessionAgentHarnessRequest(sessionId: sessionId),
      options: grpc.CallOptions(timeout: _startupUnaryTimeout),
    );
    return _sessionAgentHarnessOrNull(response);
  }

  @override
  Future<AgentHarness?> setSessionAgentHarness({
    required String sessionId,
    required String harnessId,
  }) async {
    final response = await _agentHarnesses.setSessionAgentHarness(
      harnesspb.SetSessionAgentHarnessRequest(
        sessionId: sessionId,
        harnessId: harnessId,
      ),
    );
    return _sessionAgentHarnessOrNull(response);
  }

  @override
  Future<AgentHarness?> clearSessionAgentHarness({
    required String sessionId,
  }) async {
    final response = await _agentHarnesses.clearSessionAgentHarness(
      harnesspb.ClearSessionAgentHarnessRequest(sessionId: sessionId),
    );
    return _sessionAgentHarnessOrNull(response);
  }

  AgentHarness? _sessionAgentHarnessOrNull(
    harnesspb.SessionAgentHarnessResponse response,
  ) {
    if (!response.hasHarness()) return null;
    return GrpcMappers.agentHarnessToModel(response.harness);
  }

  @override
  Future<IntegrationCatalogue> listIntegrationProviders() async {
    final response = await _integrations.listProviders(
      integrationpb.ListProvidersRequest(),
    );
    return GrpcMappers.catalogueToModel(response);
  }

  @override
  Future<List<IntegrationConnection>> listConnections() async {
    final response = await _integrations.listConnections(
      integrationpb.ListConnectionsRequest(),
    );
    return response.connections.map(GrpcMappers.connectionToModel).toList();
  }

  @override
  Future<IntegrationConnection> connectAccount({
    required IntegrationProviderKind provider,
    required String displayName,
    required String credential,
    required bool consentAcknowledged,
    String accountLabel = '',
    String endpoint = '',
  }) async {
    // The only request in this client that carries a secret, and it only goes
    // one way. Nothing here logs the request.
    final response = await _integrations.connectAccount(
      integrationpb.ConnectAccountRequest(
        provider: GrpcMappers.integrationProviderFromModel(provider),
        displayName: displayName,
        accountLabel: accountLabel,
        endpoint: endpoint,
        credential: credential,
        consentAcknowledged: consentAcknowledged,
      ),
    );
    return GrpcMappers.connectionToModel(response);
  }

  @override
  Future<IntegrationConnection> revokeConnection({
    required String connectionId,
  }) async {
    final response = await _integrations.revokeConnection(
      integrationpb.RevokeConnectionRequest(connectionId: connectionId),
    );
    return GrpcMappers.connectionToModel(response);
  }

  @override
  Future<void> deleteConnection({required String connectionId}) async {
    await _integrations.deleteConnection(
      integrationpb.DeleteConnectionRequest(connectionId: connectionId),
    );
  }

  @override
  Future<List<OAuthClientInfo>> listOAuthClients() =>
      _statusCall('integrations', () async {
        final response = await _integrations.listOAuthClients(
          integrationpb.ListOAuthClientsRequest(),
        );
        return response.registrations
            .map(GrpcMappers.oauthClientToModel)
            .toList(growable: false);
      });

  @override
  Future<OAuthClientInfo> registerOAuthClient({
    required IntegrationProviderKind provider,
    required String displayName,
    required String clientId,
    required String redirectUri,
    required List<String> scopes,
    String clientSecret = '',
    String authUrl = '',
    String tokenUrl = '',
    String revokeUrl = '',
  }) => _statusCall('integrations', () async {
    final response = await _integrations.registerOAuthClient(
      integrationpb.RegisterOAuthClientRequest(
        provider: GrpcMappers.integrationProviderFromModel(provider),
        displayName: displayName,
        clientId: clientId,
        clientSecret: clientSecret,
        authUrl: authUrl,
        tokenUrl: tokenUrl,
        revokeUrl: revokeUrl,
        redirectUri: redirectUri,
        scopes: scopes,
      ),
    );
    return GrpcMappers.oauthClientToModel(response);
  });

  @override
  Future<OAuthClientInfo> revokeOAuthClient({
    required String registrationId,
  }) => _statusCall('integrations', () async {
    final response = await _integrations.revokeOAuthClient(
      integrationpb.RevokeOAuthClientRequest(registrationId: registrationId),
    );
    return GrpcMappers.oauthClientToModel(response);
  });

  @override
  Future<void> deleteOAuthClient({required String registrationId}) =>
      _statusCall('integrations', () async {
        await _integrations.deleteOAuthClient(
          integrationpb.DeleteOAuthClientRequest(
            registrationId: registrationId,
          ),
        );
      });

  @override
  Future<OAuthAuthorizationStart> beginOAuthAuthorization({
    required String registrationId,
    required bool consentAcknowledged,
    String connectionId = '',
    String displayName = '',
    String accountLabel = '',
    String endpoint = '',
    List<String> requestedScopes = const [],
  }) => _statusCall('integrations', () async {
    final response = await _integrations.beginOAuthAuthorization(
      integrationpb.BeginOAuthAuthorizationRequest(
        registrationId: registrationId,
        connectionId: connectionId,
        displayName: displayName,
        accountLabel: accountLabel,
        endpoint: endpoint,
        requestedScopes: requestedScopes,
        consentAcknowledged: consentAcknowledged,
      ),
    );
    return GrpcMappers.oauthAuthStartToModel(response);
  });

  @override
  Future<OAuthAuthorizationResult> completeOAuthAuthorization({
    required String authSessionId,
    required String code,
    required String state,
    required String nonce,
  }) => _statusCall('integrations', () async {
    final response = await _integrations.completeOAuthAuthorization(
      integrationpb.CompleteOAuthAuthorizationRequest(
        authSessionId: authSessionId,
        code: code,
        state: state,
        nonce: nonce,
      ),
    );
    return OAuthAuthorizationResult(
      connection: GrpcMappers.connectionToModel(response.connection),
      rotated: response.rotated,
      providerRevokeLimit: response.providerRevokeLimit,
    );
  });

  @override
  Future<IntegrationConnection> rotateConnectionCredential({
    required String connectionId,
    String credential = '',
    List<String> widenedScopes = const [],
    bool consentAcknowledged = false,
  }) => _statusCall('integrations', () async {
    final response = await _integrations.rotateConnectionCredential(
      integrationpb.RotateConnectionCredentialRequest(
        connectionId: connectionId,
        credential: credential,
        widenedScopes: widenedScopes,
        consentAcknowledged: consentAcknowledged,
      ),
    );
    return GrpcMappers.connectionToModel(response.connection);
  });

  @override
  Future<LocalImportPreview> previewLocalImport({
    required String sourceIdentity,
    required LocalImportFormatKind format,
    required String content,
  }) => _statusCall('integrations', () async {
    final response = await _integrations.previewLocalImport(
      integrationpb.PreviewLocalImportRequest(
        sourceIdentity: sourceIdentity,
        format: GrpcMappers.localImportFormatToProto(format),
        content: content,
      ),
    );
    return GrpcMappers.localImportPreviewToModel(response);
  });

  @override
  Future<LocalImportBatch> commitLocalImport({
    required String sourceIdentity,
    required LocalImportFormatKind format,
    required String content,
    required String expectedPayloadSha256,
  }) => _statusCall('integrations', () async {
    final response = await _integrations.commitLocalImport(
      integrationpb.CommitLocalImportRequest(
        sourceIdentity: sourceIdentity,
        format: GrpcMappers.localImportFormatToProto(format),
        content: content,
        expectedPayloadSha256: expectedPayloadSha256,
      ),
    );
    return GrpcMappers.localImportBatchToModel(response);
  });

  @override
  Future<List<LocalImportBatch>> listLocalImports() =>
      _statusCall('integrations', () async {
        final response = await _integrations.listLocalImports(
          integrationpb.ListLocalImportsRequest(),
        );
        return response.imports
            .map(GrpcMappers.localImportBatchToModel)
            .toList(growable: false);
      });

  @override
  Future<LocalImportItemInfo> promoteLocalImportItem({
    required String importId,
    required String itemId,
    required String expectedContentHash,
  }) => _statusCall('integrations', () async {
    final response = await _integrations.promoteLocalImportItem(
      integrationpb.PromoteLocalImportItemRequest(
        importId: importId,
        itemId: itemId,
        expectedContentHash: expectedContentHash,
      ),
    );
    return GrpcMappers.localImportItemToModel(response.item);
  });

  @override
  Future<LocalImportRollbackResult> rollbackLocalImport({
    required String importId,
  }) => _statusCall('integrations', () async {
    final response = await _integrations.rollbackLocalImport(
      integrationpb.RollbackLocalImportRequest(importId: importId),
    );
    return LocalImportRollbackResult(
      record: GrpcMappers.localImportBatchToModel(response.record),
      inboxFilesRemoved: response.inboxFilesRemoved,
      beliefsRemoved: response.beliefsRemoved,
    );
  });

  @override
  Future<List<Automation>> listAutomations() =>
      _statusCall('automations', () async {
        final response = await _automations.listAutomations(
          automationpb.ListAutomationsRequest(),
        );
        return response.automations
            .map(GrpcMappers.automationToModel)
            .toList();
      });

  @override
  Future<Automation> createAutomation({
    required String name,
    required String prompt,
    required AutomationSchedule schedule,
    required bool enabled,
    required List<AutomationTool> allowedTools,
    AutomationResultPushPolicy resultPushPolicy =
        AutomationResultPushPolicy.failuresOnly,
    String resultChannelBindingId = '',
  }) => _statusCall('automations', () async {
    final response = await _automations.createAutomation(
      automationpb.CreateAutomationRequest(
        name: name,
        prompt: prompt,
        schedule: GrpcMappers.automationScheduleToProto(schedule),
        enabled: enabled,
        allowedTools: allowedTools.map(GrpcMappers.automationToolToProto),
        resultPushPolicy: GrpcMappers.automationResultPushPolicyToProto(
          resultPushPolicy,
        ),
        resultChannelBindingId: resultChannelBindingId,
      ),
    );
    return GrpcMappers.automationToModel(response);
  });

  @override
  Future<Automation> updateAutomation({
    required String automationId,
    required String name,
    required String prompt,
    required AutomationSchedule schedule,
    required List<AutomationTool> allowedTools,
    AutomationResultPushPolicy resultPushPolicy =
        AutomationResultPushPolicy.failuresOnly,
    String resultChannelBindingId = '',
  }) => _statusCall('automations', () async {
    final response = await _automations.updateAutomation(
      automationpb.UpdateAutomationRequest(
        automationId: automationId,
        name: name,
        prompt: prompt,
        schedule: GrpcMappers.automationScheduleToProto(schedule),
        allowedTools: allowedTools.map(GrpcMappers.automationToolToProto),
        resultPushPolicy: GrpcMappers.automationResultPushPolicyToProto(
          resultPushPolicy,
        ),
        resultChannelBindingId: resultChannelBindingId,
      ),
    );
    return GrpcMappers.automationToModel(response);
  });

  @override
  Future<Automation> setAutomationEnabled({
    required String automationId,
    required bool enabled,
  }) => _statusCall('automations', () async {
    final response = await _automations.setAutomationEnabled(
      automationpb.SetAutomationEnabledRequest(
        automationId: automationId,
        enabled: enabled,
      ),
    );
    return GrpcMappers.automationToModel(response);
  });

  @override
  Future<void> deleteAutomation({required String automationId}) =>
      _statusCall('automations', () async {
        await _automations.deleteAutomation(
          automationpb.DeleteAutomationRequest(automationId: automationId),
        );
      });

  @override
  Future<UnattendedQuiet> getUnattendedQuiet() async {
    final response = await _automations.getUnattendedQuiet(
      automationpb.GetUnattendedQuietRequest(),
    );
    return GrpcMappers.unattendedQuietToModel(response);
  }

  @override
  Future<UnattendedQuietWrite> setUnattendedQuiet({
    required bool quiet,
    required int revision,
  }) async {
    final response = await _automations.setUnattendedQuiet(
      automationpb.SetUnattendedQuietRequest(
        quiet: quiet,
        revision: Int64(revision),
      ),
    );
    return GrpcMappers.unattendedQuietWriteToModel(response);
  }

  @override
  Future<TelemetrySummary> getTelemetrySummary({
    required int windowDays,
  }) async {
    final response = await _telemetry.getTelemetrySummary(
      telemetrypb.GetTelemetrySummaryRequest(windowDays: windowDays),
    );
    return GrpcMappers.telemetrySummaryToModel(response);
  }

  @override
  Future<BackendHealth> checkHealth() {
    return _statusCall('health', () async {
      final opts = grpc.CallOptions(timeout: _startupUnaryTimeout);
      final check = await _health.check(
        healthpb.HealthCheckRequest(),
        options: opts,
      );
      var version = '';
      var schemaVersion = '';
      try {
        final ver = await _health.version(
          healthpb.VersionRequest(),
          options: opts,
        );
        version = ver.version;
        schemaVersion = ver.schemaVersion;
      } on grpc.GrpcError {
        // Older backends or partial proxies may expose Check without Version.
      }
      return GrpcMappers.backendHealthToModel(
        check,
        version: version,
        schemaVersion: schemaVersion,
      );
    });
  }

  @override
  Future<List<PairedDevice>> listDevices({bool includeRevoked = true}) {
    return _statusCall('devices', () async {
      final response = await _devices.listDevices(
        devicepb.ListDevicesRequest(includeRevoked: includeRevoked),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return response.devices
          .map(GrpcMappers.deviceToModel)
          .toList(growable: false);
    });
  }

  @override
  Future<DevicePairingChallenge> createPairingChallenge({
    String displayName = '',
    List<DeviceScope> scopes = DeviceScope.defaults,
    int ttlSeconds = 300,
  }) {
    return _statusCall('devices', () async {
      final response = await _devices.createPairingChallenge(
        devicepb.CreatePairingChallengeRequest(
          displayName: displayName,
          scopes: scopes.map(GrpcMappers.deviceScopeToProto),
          ttlSeconds: ttlSeconds,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.pairingChallengeToModel(response);
    });
  }

  @override
  Future<PairedDevice> revokeDevice({
    required String deviceId,
    String reason = '',
  }) {
    return _statusCall('devices', () async {
      final response = await _devices.revokeDevice(
        devicepb.RevokeDeviceRequest(deviceId: deviceId, reason: reason),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.deviceToModel(response.device);
    });
  }

  @override
  Future<PairedDeviceCredential> completePairing({
    required String challengeId,
    required String pairingCode,
    String displayName = '',
    required Uint8List publicKey,
    required Uint8List signature,
  }) {
    return _statusCall('devices', () async {
      final response = await _devices.completePairing(
        devicepb.CompletePairingRequest(
          challengeId: challengeId,
          pairingCode: pairingCode,
          displayName: displayName,
          publicKey: publicKey,
          signature: signature,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.completePairingToModel(response);
    });
  }

  @override
  Future<DeviceTokenRefreshChallenge> requestTokenRefreshChallenge({
    required String deviceId,
  }) {
    return _statusCall('devices', () async {
      final response = await _devices.requestTokenRefreshChallenge(
        devicepb.RequestTokenRefreshChallengeRequest(deviceId: deviceId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.refreshChallengeToModel(response);
    });
  }

  @override
  Future<RefreshedDeviceToken> refreshDeviceToken({
    required String deviceId,
    required String challengeId,
    required Uint8List signature,
    bool revokePreviousTokens = true,
  }) {
    return _statusCall('devices', () async {
      final response = await _devices.refreshDeviceToken(
        devicepb.RefreshDeviceTokenRequest(
          deviceId: deviceId,
          challengeId: challengeId,
          signature: signature,
          revokePreviousTokens: revokePreviousTokens,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.refreshedTokenToModel(response);
    });
  }

  @override
  Future<AuditEntryPage> listAuditEntries({
    String? correlationId,
    String? action,
    DateTime? createdAtStart,
    DateTime? createdAtEnd,
    AuditOrder order = AuditOrder.descending,
    String? cursor,
    int limit = 50,
  }) {
    return _statusCall('audit', () async {
      final request = auditpb.ListAuditEntriesRequest(
        order: GrpcMappers.auditOrderToProto(order),
        page: commonpb.PageRequest(limit: limit, cursor: cursor ?? ''),
      );
      if (correlationId != null) {
        request.correlationId = correlationId;
      }
      if (action != null) {
        request.action = action;
      }
      if (createdAtStart != null) {
        request.createdAtStart = timestamppb.Timestamp.fromDateTime(
          createdAtStart.toUtc(),
        );
      }
      if (createdAtEnd != null) {
        request.createdAtEnd = timestamppb.Timestamp.fromDateTime(
          createdAtEnd.toUtc(),
        );
      }
      final response = await _audit.listAuditEntries(
        request,
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.auditPageToModel(response);
    });
  }

  @override
  Future<List<InboundMcpClient>> listInboundMcpClients() {
    return _statusCall('inbound_mcp', () async {
      final response = await _inboundMcp.listInboundMcpClients(
        inboundmcppb.ListInboundMcpClientsRequest(),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return response.clients
          .map(GrpcMappers.inboundMcpClientToModel)
          .toList(growable: false);
    });
  }

  @override
  Future<InboundMcpClientSecret> createInboundMcpClient({
    required String name,
    List<InboundMcpScope> scopes = const [],
    List<String> allowedSessionIds = const [],
    List<String> redirectUris = const [],
    bool? egressGranted,
    int maxResponseBytes = 0,
    List<String> allowedTools = const [],
    String hostProfile = '',
  }) {
    return _statusCall('inbound_mcp', () async {
      final request = inboundmcppb.CreateInboundMcpClientRequest(
        name: name,
        scopes: scopes.map(GrpcMappers.inboundMcpScopeToProto),
        allowedSessionIds: allowedSessionIds,
        redirectUris: redirectUris,
        maxResponseBytes: maxResponseBytes,
        allowedTools: allowedTools,
        hostProfile: hostProfile,
      );
      if (egressGranted != null) {
        request.egressGranted = egressGranted;
      }
      final response = await _inboundMcp.createInboundMcpClient(
        request,
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.inboundMcpClientSecretFromCreate(response);
    });
  }

  @override
  Future<InboundMcpClient> updateInboundMcpClientScopes({
    required String clientId,
    required List<InboundMcpScope> scopes,
    List<String> allowedSessionIds = const [],
  }) {
    return _statusCall('inbound_mcp', () async {
      final response = await _inboundMcp.updateInboundMcpClientScopes(
        inboundmcppb.UpdateInboundMcpClientScopesRequest(
          clientId: clientId,
          scopes: scopes.map(GrpcMappers.inboundMcpScopeToProto),
          allowedSessionIds: allowedSessionIds,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.inboundMcpClientToModel(response);
    });
  }

  @override
  Future<InboundMcpClient> updateInboundMcpClientEgressPolicy({
    required String clientId,
    required bool egressGranted,
    int maxResponseBytes = 0,
    List<String> allowedTools = const [],
    List<String> redirectUris = const [],
    bool replaceAllowedTools = false,
    bool replaceRedirectUris = false,
  }) {
    return _statusCall('inbound_mcp', () async {
      final response = await _inboundMcp.updateInboundMcpClientEgressPolicy(
        inboundmcppb.UpdateInboundMcpClientEgressPolicyRequest(
          clientId: clientId,
          egressGranted: egressGranted,
          maxResponseBytes: maxResponseBytes,
          allowedTools: allowedTools,
          redirectUris: redirectUris,
          replaceAllowedTools: replaceAllowedTools,
          replaceRedirectUris: replaceRedirectUris,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.inboundMcpClientToModel(response);
    });
  }

  @override
  Future<InboundMcpClientSecret> rotateInboundMcpClientToken({
    required String clientId,
  }) {
    return _statusCall('inbound_mcp', () async {
      final response = await _inboundMcp.rotateInboundMcpClientToken(
        inboundmcppb.RotateInboundMcpClientTokenRequest(clientId: clientId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.inboundMcpClientSecretFromRotate(response);
    });
  }

  @override
  Future<InboundMcpClient> revokeInboundMcpClient({required String clientId}) {
    return _statusCall('inbound_mcp', () async {
      final response = await _inboundMcp.revokeInboundMcpClient(
        inboundmcppb.RevokeInboundMcpClientRequest(clientId: clientId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.inboundMcpClientToModel(response);
    });
  }

  @override
  Future<void> deleteInboundMcpClient({required String clientId}) {
    return _statusCall('inbound_mcp', () async {
      await _inboundMcp.deleteInboundMcpClient(
        inboundmcppb.DeleteInboundMcpClientRequest(clientId: clientId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
    });
  }

  @override
  Future<List<InboundMcpEventSubscription>> listInboundMcpEventSubscriptions({
    String clientId = '',
  }) {
    return _statusCall('inbound_mcp', () async {
      final response = await _inboundMcp.listInboundMcpEventSubscriptions(
        inboundmcppb.ListInboundMcpEventSubscriptionsRequest(
          clientId: clientId,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return response.subscriptions
          .map(GrpcMappers.inboundMcpEventSubscriptionToModel)
          .toList(growable: false);
    });
  }

  @override
  Future<void> revokeInboundMcpEventSubscription({
    required String subscriptionId,
  }) {
    return _statusCall('inbound_mcp', () async {
      await _inboundMcp.revokeInboundMcpEventSubscription(
        inboundmcppb.RevokeInboundMcpEventSubscriptionRequest(
          subscriptionId: subscriptionId,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
    });
  }

  @override
  Future<List<InboundMcpOAuthRequest>> listInboundMcpOAuthRequests({
    String clientId = '',
  }) {
    return _statusCall('inbound_mcp', () async {
      final response = await _inboundMcp.listInboundMcpOAuthRequests(
        inboundmcppb.ListInboundMcpOAuthRequestsRequest(clientId: clientId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return response.requests
          .map(GrpcMappers.inboundMcpOAuthRequestToModel)
          .toList(growable: false);
    });
  }

  @override
  Future<InboundMcpOAuthApprovalResult> approveInboundMcpOAuthRequest({
    required String requestId,
    required List<InboundMcpScope> approvedScopes,
    List<String> allowedSessionIds = const [],
    required bool egressGranted,
    int maxResponseBytes = 0,
    List<String> allowedTools = const [],
    bool replaceAllowedTools = false,
  }) {
    return _statusCall('inbound_mcp', () async {
      final response = await _inboundMcp.approveInboundMcpOAuthRequest(
        inboundmcppb.ApproveInboundMcpOAuthRequestRequest(
          requestId: requestId,
          approvedScopes: approvedScopes.map(GrpcMappers.inboundMcpScopeToProto),
          allowedSessionIds: allowedSessionIds,
          egressGranted: egressGranted,
          maxResponseBytes: maxResponseBytes,
          allowedTools: allowedTools,
          replaceAllowedTools: replaceAllowedTools,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.inboundMcpOAuthApprovalResultToModel(response);
    });
  }

  @override
  Future<InboundMcpOAuthRequest> denyInboundMcpOAuthRequest({
    required String requestId,
  }) {
    return _statusCall('inbound_mcp', () async {
      final response = await _inboundMcp.denyInboundMcpOAuthRequest(
        inboundmcppb.DenyInboundMcpOAuthRequestRequest(requestId: requestId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.inboundMcpOAuthRequestToModel(response);
    });
  }

  @override
  Future<List<InboundA2aPeer>> listInboundA2aPeers() {
    return _statusCall('inbound_a2a', () async {
      final response = await _inboundA2a.listInboundA2aPeers(
        inbounda2apb.ListInboundA2aPeersRequest(),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return response.peers
          .map(GrpcMappers.inboundA2aPeerToModel)
          .toList(growable: false);
    });
  }

  @override
  Future<InboundA2aPeerSecret> createInboundA2aPeer({
    required String name,
    List<InboundA2aScope> scopes = const [],
    List<String> allowedSessionIds = const [],
    List<String> allowedTools = const [],
    List<String> allowedSkills = const [],
    int maxRequestsPerMinute = 0,
    int maxResponseBytes = 0,
  }) {
    return _statusCall('inbound_a2a', () async {
      final response = await _inboundA2a.createInboundA2aPeer(
        inbounda2apb.CreateInboundA2aPeerRequest(
          name: name,
          scopes: scopes.map(GrpcMappers.inboundA2aScopeToProto),
          allowedSessionIds: allowedSessionIds,
          allowedTools: allowedTools,
          allowedSkills: allowedSkills,
          maxRequestsPerMinute: maxRequestsPerMinute,
          maxResponseBytes: maxResponseBytes,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.inboundA2aPeerSecretFromCreate(response);
    });
  }

  @override
  Future<InboundA2aPeer> updateInboundA2aPeerPolicy({
    required String peerId,
    required List<InboundA2aScope> scopes,
    List<String> allowedSessionIds = const [],
    List<String> allowedTools = const [],
    List<String> allowedSkills = const [],
    int maxRequestsPerMinute = 0,
    int maxResponseBytes = 0,
  }) {
    return _statusCall('inbound_a2a', () async {
      final response = await _inboundA2a.updateInboundA2aPeerPolicy(
        inbounda2apb.UpdateInboundA2aPeerPolicyRequest(
          peerId: peerId,
          scopes: scopes.map(GrpcMappers.inboundA2aScopeToProto),
          allowedSessionIds: allowedSessionIds,
          allowedTools: allowedTools,
          allowedSkills: allowedSkills,
          maxRequestsPerMinute: maxRequestsPerMinute,
          maxResponseBytes: maxResponseBytes,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.inboundA2aPeerToModel(response);
    });
  }

  @override
  Future<InboundA2aPeerSecret> rotateInboundA2aPeerToken({
    required String peerId,
  }) {
    return _statusCall('inbound_a2a', () async {
      final response = await _inboundA2a.rotateInboundA2aPeerToken(
        inbounda2apb.RotateInboundA2aPeerTokenRequest(peerId: peerId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.inboundA2aPeerSecretFromRotate(response);
    });
  }

  @override
  Future<InboundA2aPeer> revokeInboundA2aPeer({required String peerId}) {
    return _statusCall('inbound_a2a', () async {
      final response = await _inboundA2a.revokeInboundA2aPeer(
        inbounda2apb.RevokeInboundA2aPeerRequest(peerId: peerId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.inboundA2aPeerToModel(response);
    });
  }

  @override
  Future<void> deleteInboundA2aPeer({required String peerId}) {
    return _statusCall('inbound_a2a', () async {
      await _inboundA2a.deleteInboundA2aPeer(
        inbounda2apb.DeleteInboundA2aPeerRequest(peerId: peerId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
    });
  }

  @override
  Future<ChannelBindingsCatalog> listChannelBindings() {
    return _statusCall('channels', () async {
      final response = await _channels.listChannelBindings(
        channelpb.ListChannelBindingsRequest(),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.channelBindingsCatalogToModel(response);
    });
  }

  @override
  Future<ChannelBinding> createChannelBinding({
    required ChannelPlatform platform,
    required String displayName,
    required String workspaceId,
    required String ownerUserId,
    required String dmChannelId,
    String sessionId = '',
    required String appToken,
    required String botToken,
    String signingSecret = '',
    required bool consentAcknowledged,
    bool disablePointerFallback = false,
  }) {
    return _statusCall('channels', () async {
      final response = await _channels.createChannelBinding(
        channelpb.CreateChannelBindingRequest(
          platform: GrpcMappers.channelPlatformToProto(platform),
          displayName: displayName,
          workspaceId: workspaceId,
          ownerUserId: ownerUserId,
          dmChannelId: dmChannelId,
          sessionId: sessionId,
          appToken: appToken,
          botToken: botToken,
          signingSecret: signingSecret,
          consentAcknowledged: consentAcknowledged,
          disablePointerFallback: disablePointerFallback,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.channelBindingToModel(response);
    });
  }

  @override
  Future<ChannelBinding> rotateChannelBindingTokens({
    required String bindingId,
    String appToken = '',
    String botToken = '',
    String signingSecret = '',
  }) {
    return _statusCall('channels', () async {
      final response = await _channels.rotateChannelBindingTokens(
        channelpb.RotateChannelBindingTokensRequest(
          bindingId: bindingId,
          appToken: appToken,
          botToken: botToken,
          signingSecret: signingSecret,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.channelBindingToModel(response);
    });
  }

  @override
  Future<ChannelBinding> revokeChannelBinding({required String bindingId}) {
    return _statusCall('channels', () async {
      final response = await _channels.revokeChannelBinding(
        channelpb.RevokeChannelBindingRequest(bindingId: bindingId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.channelBindingToModel(response);
    });
  }

  @override
  Future<void> deleteChannelBinding({required String bindingId}) {
    return _statusCall('channels', () async {
      await _channels.deleteChannelBinding(
        channelpb.DeleteChannelBindingRequest(bindingId: bindingId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
    });
  }

  @override
  Future<List<ChannelDelivery>> listChannelDeliveries({
    String bindingId = '',
    int limit = 50,
  }) {
    return _statusCall('channels', () async {
      final response = await _channels.listChannelDeliveries(
        channelpb.ListChannelDeliveriesRequest(
          bindingId: bindingId,
          limit: limit,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return response.deliveries
          .map(GrpcMappers.channelDeliveryToModel)
          .toList(growable: false);
    });
  }

  @override
  Future<OutboundWebhooksCatalog> listWebhooks() {
    return _statusCall('webhooks', () async {
      final response = await _webhooks.listWebhooks(
        webhookpb.ListWebhooksRequest(),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.outboundWebhooksCatalogToModel(response);
    });
  }

  @override
  Future<OutboundWebhook> createWebhook({
    required String name,
    required String displayName,
    required String endpoint,
    required WebhookAuthMode authMode,
    required String credential,
    required bool consentAcknowledged,
  }) {
    return _statusCall('webhooks', () async {
      final response = await _webhooks.createWebhook(
        webhookpb.CreateWebhookRequest(
          name: name,
          displayName: displayName,
          endpoint: endpoint,
          authMode: GrpcMappers.webhookAuthModeToProto(authMode),
          credential: credential,
          consentAcknowledged: consentAcknowledged,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.outboundWebhookToModel(response);
    });
  }

  @override
  Future<OutboundWebhook> revokeWebhook({required String webhookId}) {
    return _statusCall('webhooks', () async {
      final response = await _webhooks.revokeWebhook(
        webhookpb.RevokeWebhookRequest(webhookId: webhookId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.outboundWebhookToModel(response);
    });
  }

  @override
  Future<void> deleteWebhook({required String webhookId}) {
    return _statusCall('webhooks', () async {
      await _webhooks.deleteWebhook(
        webhookpb.DeleteWebhookRequest(webhookId: webhookId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
    });
  }

  @override
  Future<ToolCandidatesCatalog> listToolCandidates() {
    return _statusCall('xtools', () async {
      final response = await _xtools.listToolCandidates(
        xtoolpb.ListToolCandidatesRequest(),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.toolCandidatesCatalogToModel(response);
    });
  }

  @override
  Future<ToolCandidate> getToolCandidate({required String candidateId}) {
    return _statusCall('xtools', () async {
      final response = await _xtools.getToolCandidate(
        xtoolpb.GetToolCandidateRequest(candidateId: candidateId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.toolCandidateToModel(response);
    });
  }

  @override
  Future<ToolCandidate> createToolCandidate({
    required String name,
    required String displayName,
    required String description,
    required XToolRuntime runtime,
    required String inputSchemaJson,
    required String sourceCode,
    List<String> declaredEnv = const [],
    int timeoutMs = 10000,
    int maxOutputBytes = 16384,
  }) {
    return _statusCall('xtools', () async {
      final response = await _xtools.createToolCandidate(
        xtoolpb.CreateToolCandidateRequest(
          name: name,
          displayName: displayName,
          description: description,
          runtime: GrpcMappers.xtoolRuntimeToProto(runtime),
          inputSchemaJson: inputSchemaJson,
          sourceCode: sourceCode,
          declaredEnv: declaredEnv,
          timeoutMs: timeoutMs,
          maxOutputBytes: maxOutputBytes,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.toolCandidateToModel(response);
    });
  }

  @override
  Future<ToolCandidate> updateToolCandidate({
    required String candidateId,
    required String displayName,
    required String description,
    required XToolRuntime runtime,
    required String inputSchemaJson,
    required String sourceCode,
    List<String> declaredEnv = const [],
    int timeoutMs = 10000,
    int maxOutputBytes = 16384,
  }) {
    return _statusCall('xtools', () async {
      final response = await _xtools.updateToolCandidate(
        xtoolpb.UpdateToolCandidateRequest(
          candidateId: candidateId,
          displayName: displayName,
          description: description,
          runtime: GrpcMappers.xtoolRuntimeToProto(runtime),
          inputSchemaJson: inputSchemaJson,
          sourceCode: sourceCode,
          declaredEnv: declaredEnv,
          timeoutMs: timeoutMs,
          maxOutputBytes: maxOutputBytes,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.toolCandidateToModel(response);
    });
  }

  @override
  Future<ToolCandidate> approveToolCandidate({
    required String candidateId,
    required String sourceSha256,
  }) {
    return _statusCall('xtools', () async {
      final response = await _xtools.approveToolCandidate(
        xtoolpb.ApproveToolCandidateRequest(
          candidateId: candidateId,
          sourceSha256: sourceSha256,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.toolCandidateToModel(response);
    });
  }

  @override
  Future<ToolCandidate> rejectToolCandidate({
    required String candidateId,
    String sourceSha256 = '',
    String reason = '',
  }) {
    return _statusCall('xtools', () async {
      final response = await _xtools.rejectToolCandidate(
        xtoolpb.RejectToolCandidateRequest(
          candidateId: candidateId,
          sourceSha256: sourceSha256,
          reason: reason,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.toolCandidateToModel(response);
    });
  }

  @override
  Future<ToolCandidate> setToolCandidateEnabled({
    required String candidateId,
    required bool enabled,
    String sourceSha256 = '',
  }) {
    return _statusCall('xtools', () async {
      final response = await _xtools.setToolCandidateEnabled(
        xtoolpb.SetToolCandidateEnabledRequest(
          candidateId: candidateId,
          enabled: enabled,
          sourceSha256: sourceSha256,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.toolCandidateToModel(response);
    });
  }

  @override
  Future<void> deleteToolCandidate({required String candidateId}) {
    return _statusCall('xtools', () async {
      await _xtools.deleteToolCandidate(
        xtoolpb.DeleteToolCandidateRequest(candidateId: candidateId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
    });
  }

  @override
  Future<XToolTestRunResult> testXToolCandidate({
    required String candidateId,
    required String sourceSha256,
    List<XToolTestCaseInput> testCases = const [],
    bool allowUnisolatedSubprocess = false,
  }) {
    return _statusCall('xtools', () async {
      final response = await _xtools.testXToolCandidate(
        xtoolpb.TestXToolCandidateRequest(
          candidateId: candidateId,
          sourceSha256: sourceSha256,
          allowUnisolatedSubprocess: allowUnisolatedSubprocess,
          testCases: testCases.map(
            (tc) => xtoolpb.XToolTestCase(
              name: tc.name,
              inputJson: tc.inputJson,
              expectedExitCode: tc.expectedExitCode,
              expectedStdoutContains: tc.expectedStdoutContains,
            ),
          ),
        ),
        options: grpc.CallOptions(timeout: const Duration(seconds: 75)),
      );
      return GrpcMappers.xtoolTestRunResultToModel(response);
    });
  }

  @override
  Future<List<XToolRevision>> listXToolRevisions({
    required String candidateId,
  }) {
    return _statusCall('xtools', () async {
      final response = await _xtools.listXToolRevisions(
        xtoolpb.ListXToolRevisionsRequest(candidateId: candidateId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return List.unmodifiable(
        response.revisions.map(GrpcMappers.xtoolRevisionToModel),
      );
    });
  }

  @override
  Future<XToolRollbackResult> rollbackXToolCandidate({
    required String candidateId,
    required String targetRevisionId,
    required String expectedCurrentSourceSha256,
  }) {
    return _statusCall('xtools', () async {
      final response = await _xtools.rollbackXToolCandidate(
        xtoolpb.RollbackXToolCandidateRequest(
          candidateId: candidateId,
          targetRevisionId: targetRevisionId,
          expectedCurrentSourceSha256: expectedCurrentSourceSha256,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.xtoolRollbackResultToModel(response);
    });
  }

  @override
  Future<WatchListSnapshot> listWatches() {
    return _statusCall('watches', () async {
      final response = await _watches.listWatches(
        watchpb.ListWatchesRequest(),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.watchListToModel(response);
    });
  }

  @override
  Future<GitHubWatch> createWatch({
    required String name,
    required String connectionId,
    required List<String> repositories,
    required List<String> eventKinds,
    WatchActorScope actorScope = WatchActorScope.listed,
    List<String> listedActorLogins = const [],
    List<String> listedBotLogins = const [],
    int pollIntervalSeconds = 300,
    int maxAdmittedPerHour = 60,
  }) {
    return _statusCall('watches', () async {
      final response = await _watches.createWatch(
        watchpb.CreateWatchRequest(
          name: name,
          connectionId: connectionId,
          repositories: repositories,
          eventKinds: eventKinds,
          actorScope: GrpcMappers.watchActorScopeToProto(actorScope),
          listedActorLogins: listedActorLogins,
          listedBotLogins: listedBotLogins,
          pollIntervalSeconds: pollIntervalSeconds,
          maxAdmittedPerHour: maxAdmittedPerHour,
        ),
        options: grpc.CallOptions(timeout: const Duration(seconds: 30)),
      );
      return GrpcMappers.watchToModel(response);
    });
  }

  @override
  Future<GitHubWatch> updateWatch({
    required String watchId,
    required String name,
    required List<String> repositories,
    required List<String> eventKinds,
    WatchActorScope actorScope = WatchActorScope.listed,
    List<String> listedActorLogins = const [],
    List<String> listedBotLogins = const [],
    int pollIntervalSeconds = 300,
    int maxAdmittedPerHour = 60,
  }) {
    return _statusCall('watches', () async {
      final response = await _watches.updateWatch(
        watchpb.UpdateWatchRequest(
          watchId: watchId,
          name: name,
          repositories: repositories,
          eventKinds: eventKinds,
          actorScope: GrpcMappers.watchActorScopeToProto(actorScope),
          listedActorLogins: listedActorLogins,
          listedBotLogins: listedBotLogins,
          pollIntervalSeconds: pollIntervalSeconds,
          maxAdmittedPerHour: maxAdmittedPerHour,
        ),
        options: grpc.CallOptions(timeout: const Duration(seconds: 30)),
      );
      return GrpcMappers.watchToModel(response);
    });
  }

  @override
  Future<GitHubWatch> setWatchEnabled({
    required String watchId,
    required bool enabled,
  }) {
    return _statusCall('watches', () async {
      final response = await _watches.setWatchEnabled(
        watchpb.SetWatchEnabledRequest(watchId: watchId, enabled: enabled),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.watchToModel(response);
    });
  }

  @override
  Future<GitHubWatch> setWatchMode({
    required String watchId,
    required WatchMode mode,
    bool autoAcknowledged = false,
  }) {
    return _statusCall('watches', () async {
      final response = await _watches.setWatchMode(
        watchpb.SetWatchModeRequest(
          watchId: watchId,
          mode: GrpcMappers.watchModeToProto(mode),
          autoAcknowledged: autoAcknowledged,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.watchToModel(response);
    });
  }

  @override
  Future<GitHubWatch> resumeWatch({required String watchId}) {
    return _statusCall('watches', () async {
      final response = await _watches.resumeWatch(
        watchpb.ResumeWatchRequest(watchId: watchId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.watchToModel(response);
    });
  }

  @override
  Future<void> deleteWatch({required String watchId}) {
    return _statusCall('watches', () async {
      await _watches.deleteWatch(
        watchpb.DeleteWatchRequest(watchId: watchId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
    });
  }

  @override
  Future<WatchProposal> getWatchProposal({required String threadId}) {
    return _statusCall('watches', () async {
      final response = await _watches.getWatchProposal(
        watchpb.GetWatchProposalRequest(threadId: threadId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.watchProposalToModel(response);
    });
  }

  @override
  Future<WatchProposalAcceptResult> acceptWatchProposal({
    required String threadId,
    required String excerptRevision,
    String automationId = '',
  }) {
    return _statusCall('watches', () async {
      final response = await _watches.acceptWatchProposal(
        watchpb.AcceptWatchProposalRequest(
          threadId: threadId,
          excerptRevision: excerptRevision,
          automationId: automationId,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return WatchProposalAcceptResult(
        sessionId: response.sessionId,
        runId: response.runId,
        jobId: response.jobId,
      );
    });
  }

  @override
  Future<void> dismissWatchProposal({required String threadId}) {
    return _statusCall('watches', () async {
      await _watches.dismissWatchProposal(
        watchpb.DismissWatchProposalRequest(threadId: threadId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
    });
  }

  @override
  Future<List<WatchThread>> listWatchThreads({required String watchId}) {
    return _statusCall('watches', () async {
      final response = await _watches.listWatchThreads(
        watchpb.ListWatchThreadsRequest(watchId: watchId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return response.threads
          .map(GrpcMappers.watchThreadToModel)
          .toList(growable: false);
    });
  }

  @override
  Future<WatchThread> rewatchThread({required String threadId}) {
    return _statusCall('watches', () async {
      final response = await _watches.rewatchThread(
        watchpb.RewatchThreadRequest(threadId: threadId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.watchThreadToModel(response);
    });
  }

  @override
  Future<void> detachWatchThreadSession({required String sessionId}) {
    return _statusCall('watches', () async {
      await _watches.detachWatchThreadSession(
        watchpb.DetachWatchThreadSessionRequest(sessionId: sessionId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
    });
  }

  @override
  Future<List<Reminder>> listReminders({
    List<ReminderStatus> statuses = const [],
    bool includeTerminal = false,
    int limit = 100,
  }) {
    return _statusCall('reminders', () async {
      final response = await _reminders.listReminders(
        reminderpb.ListRemindersRequest(
          statuses: statuses.map(GrpcMappers.reminderStatusToProto),
          includeTerminal: includeTerminal,
          limit: limit,
        ),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return response.reminders
          .map(GrpcMappers.reminderToModel)
          .toList(growable: false);
    });
  }

  @override
  Future<Reminder> getReminder({required String reminderId}) {
    return _statusCall('reminders', () async {
      final response = await _reminders.getReminder(
        reminderpb.GetReminderRequest(reminderId: reminderId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.reminderToModel(response);
    });
  }

  @override
  Future<Reminder> createReminder({
    required String title,
    String body = '',
    DateTime? dueAt,
    String timezone = 'UTC',
    String localDueWall = '',
    String sessionId = '',
    String automationId = '',
    String channelBindingId = '',
  }) {
    return _statusCall('reminders', () async {
      final request = reminderpb.CreateReminderRequest(
        title: title,
        body: body,
        timezone: timezone,
        localDueWall: localDueWall,
        sessionId: sessionId,
        automationId: automationId,
        channelBindingId: channelBindingId,
      );
      if (dueAt != null) {
        request.dueAt = timestamppb.Timestamp.fromDateTime(dueAt.toUtc());
      }
      final response = await _reminders.createReminder(
        request,
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.reminderToModel(response);
    });
  }

  @override
  Future<Reminder> updateReminder({
    required String reminderId,
    String title = '',
    String body = '',
    DateTime? dueAt,
    String timezone = '',
    String localDueWall = '',
    bool preserveWallTime = false,
    String sessionId = '',
    String automationId = '',
    String channelBindingId = '',
    bool clearSessionId = false,
    bool clearAutomationId = false,
    bool clearChannelBindingId = false,
  }) {
    return _statusCall('reminders', () async {
      final request = reminderpb.UpdateReminderRequest(
        reminderId: reminderId,
        title: title,
        body: body,
        timezone: timezone,
        localDueWall: localDueWall,
        preserveWallTime: preserveWallTime,
        sessionId: sessionId,
        automationId: automationId,
        channelBindingId: channelBindingId,
        clearSessionId_11: clearSessionId,
        clearAutomationId_12: clearAutomationId,
        clearChannelBindingId_13: clearChannelBindingId,
      );
      if (dueAt != null) {
        request.dueAt = timestamppb.Timestamp.fromDateTime(dueAt.toUtc());
      }
      final response = await _reminders.updateReminder(
        request,
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.reminderToModel(response);
    });
  }

  @override
  Future<Reminder> snoozeReminder({
    required String reminderId,
    DateTime? snoozeUntil,
    int durationMinutes = 0,
  }) {
    return _statusCall('reminders', () async {
      final request = reminderpb.SnoozeReminderRequest(
        reminderId: reminderId,
        durationMinutes: durationMinutes,
      );
      if (snoozeUntil != null) {
        request.snoozeUntil = timestamppb.Timestamp.fromDateTime(
          snoozeUntil.toUtc(),
        );
      }
      final response = await _reminders.snoozeReminder(
        request,
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.reminderToModel(response);
    });
  }

  @override
  Future<Reminder> completeReminder({required String reminderId}) {
    return _statusCall('reminders', () async {
      final response = await _reminders.completeReminder(
        reminderpb.CompleteReminderRequest(reminderId: reminderId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.reminderToModel(response);
    });
  }

  @override
  Future<Reminder> cancelReminder({required String reminderId}) {
    return _statusCall('reminders', () async {
      final response = await _reminders.cancelReminder(
        reminderpb.CancelReminderRequest(reminderId: reminderId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
      return GrpcMappers.reminderToModel(response);
    });
  }

  @override
  Future<void> deleteReminder({required String reminderId}) {
    return _statusCall('reminders', () async {
      await _reminders.deleteReminder(
        reminderpb.DeleteReminderRequest(reminderId: reminderId),
        options: grpc.CallOptions(timeout: _startupUnaryTimeout),
      );
    });
  }

  @override
  Future<void> close() async {
    if (_ownsChannel) {
      await _channel.shutdown();
    }
  }

  static grpc.ClientChannel createChannel(
    String baseUrl, {
    TuringTlsConfig? tlsConfig,
  }) {
    final uri = parseBaseUrl(baseUrl);
    final secure = uri.scheme == 'https';
    return grpc.ClientChannel(
      uri.host,
      port: uri.hasPort ? uri.port : (secure ? 443 : 80),
      options: grpc.ChannelOptions(
        credentials: TuringTlsConfig.buildChannelCredentials(
          uri,
          tlsConfig: tlsConfig,
        ),
      ),
    );
  }

  static Uri parseBaseUrl(String baseUrl) {
    final trimmed = baseUrl.trim().replaceFirst(RegExp(r'/+$'), '');
    if (trimmed.contains('://')) {
      return Uri.parse(trimmed);
    }
    // Default bare loopback hosts to http:// for local dev, and every
    // non-loopback host to https:// so credentials never default to cleartext.
    final probe = Uri.parse('https://$trimmed');
    final scheme = TuringTlsConfig.isLoopbackHost(probe.host)
        ? 'http'
        : 'https';
    return Uri.parse('$scheme://$trimmed');
  }

  static bool _isTerminalChatEvent(chatpb.ChatStreamEvent event) {
    return event.hasRunCompleted() ||
        event.hasRunFailed() ||
        event.hasRunCancelled();
  }
}

grpc.ClientChannel createTuringGrpcChannel(
  String baseUrl, {
  TuringTlsConfig? tlsConfig,
}) {
  return TuringGrpcApi.createChannel(baseUrl, tlsConfig: tlsConfig);
}
