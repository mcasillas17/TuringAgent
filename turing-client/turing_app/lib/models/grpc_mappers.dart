import 'dart:typed_data';

import 'package:fixnum/fixnum.dart';
import 'package:protobuf/protobuf.dart' as pb;

import 'package:protobuf/well_known_types/google/protobuf/struct.pb.dart'
    as structpb;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as timestamppb;

import '../generated/turing/v1/a2a.pb.dart' as a2apb;
import '../generated/turing/v1/agents.pb.dart' as agentpb;
import '../generated/turing/v1/approvals.pb.dart' as approvalpb;
import '../generated/turing/v1/attachments.pb.dart' as attachmentpb;
import '../generated/turing/v1/attention.pb.dart' as attentionpb;
import '../generated/turing/v1/audit.pb.dart' as auditpb;
import '../generated/turing/v1/automations.pb.dart' as automationpb;
import '../generated/turing/v1/channels.pb.dart' as channelpb;
import '../generated/turing/v1/chat.pb.dart' as chatpb;
import '../generated/turing/v1/common.pb.dart' as commonpb;
import '../generated/turing/v1/database_security.pb.dart' as dbsecpb;
import '../generated/turing/v1/devices.pb.dart' as devicepb;
import '../generated/turing/v1/events.pb.dart' as eventpb;
import '../generated/turing/v1/harnesses.pb.dart' as harnesspb;
import '../generated/turing/v1/health.pb.dart' as healthpb;
import '../generated/turing/v1/inbound_a2a.pb.dart' as inbounda2apb;
import '../generated/turing/v1/inbound_mcp.pb.dart' as inboundmcppb;
import '../generated/turing/v1/integrations.pb.dart' as integrationpb;
import '../generated/turing/v1/mcp.pb.dart' as mcppb;
import '../generated/turing/v1/memory.pb.dart' as memorypb;
import '../generated/turing/v1/reminders.pb.dart' as reminderpb;
import '../generated/turing/v1/sessions.pb.dart' as sessionpb;
import '../generated/turing/v1/settings.pb.dart' as settingspb;
import '../generated/turing/v1/skills.pb.dart' as skillpb;
import '../generated/turing/v1/team.pb.dart' as teampb;
import '../generated/turing/v1/telemetry.pb.dart' as telemetrypb;
import '../generated/turing/v1/watches.pb.dart' as watchpb;
import '../generated/turing/v1/webhooks.pb.dart' as webhookpb;
import '../generated/turing/v1/xtools.pb.dart' as xtoolpb;
import '../utils/protobuf_enum.dart';
import 'model_provider.dart';
import 'a2a_peer.dart' as model_a2a;
import 'agent_descriptor.dart' as model_agent;
import 'agent_harness.dart' as model_agent_harness;
import 'agent_profile.dart' as model_agent_profile;
import 'approval.dart' as model_approval;
import 'attachment.dart' as model_attachment;
import 'attention.dart' as model_attention;
import 'audit.dart' as model_audit;
import 'backend_health.dart' as model_health;
import 'channel.dart' as model_channel;
import 'database_security.dart' as model_dbsec;
import 'delegation.dart' as model_delegation;
import 'device.dart' as model_device;
import 'external_agent.dart' as model_external_agent;
import 'inbound_a2a.dart' as model_inbound_a2a;
import 'inbound_mcp.dart' as model_inbound_mcp;
import 'integration.dart' as model_integration;
import 'automation.dart' as model_automation;
import 'mcp_elicitation.dart' as model_mcp_elicitation;
import 'memory.dart' as model_memory;
import 'message.dart' as model_message;
import 'reminder.dart' as model_reminder;
import 'remote_egress.dart' as model_egress;
import 'remote_operation.dart' as model_remote_op;
import 'run_lifecycle.dart' as model_run_lifecycle;
import 'run_state.dart' as model_run_state;
import 'search_hit.dart' as model_search_hit;
import 'server_settings.dart' as model_server_settings;
import 'session.dart' as model_session;
import 'session_page.dart' as model_session_page;
import 'skill.dart' as model_skill;
import 'telemetry.dart' as model_telemetry;
import 'tool_descriptor.dart' as model_tool;
import 'turing_event.dart' as model_event;
import 'watch.dart' as model_watch;
import 'webhook.dart' as model_webhook;
import 'xtool.dart' as model_xtool;

class GrpcMappers {
  static model_approval.ApprovalDetails approvalDetailsToModel(
    approvalpb.ApprovalDetails details,
  ) {
    final state = decodeClosedEnum(
      message: details,
      fieldNumber: 11,
      unknownValue: model_approval.ApprovalPreviewState.unknown,
      readValue: () => switch (details.previewState) {
        approvalpb.ApprovalPreviewState.APPROVAL_PREVIEW_STATE_READY =>
          model_approval.ApprovalPreviewState.ready,
        approvalpb.ApprovalPreviewState.APPROVAL_PREVIEW_STATE_UNAVAILABLE =>
          model_approval.ApprovalPreviewState.unavailable,
        approvalpb.ApprovalPreviewState.APPROVAL_PREVIEW_STATE_UNSUPPORTED =>
          model_approval.ApprovalPreviewState.unsupported,
        approvalpb.ApprovalPreviewState.APPROVAL_PREVIEW_STATE_REDACTED =>
          model_approval.ApprovalPreviewState.redacted,
        approvalpb.ApprovalPreviewState.APPROVAL_PREVIEW_STATE_OVERSIZED =>
          model_approval.ApprovalPreviewState.oversized,
        approvalpb.ApprovalPreviewState.APPROVAL_PREVIEW_STATE_BINARY =>
          model_approval.ApprovalPreviewState.binary,
        approvalpb.ApprovalPreviewState.APPROVAL_PREVIEW_STATE_EXPIRED =>
          model_approval.ApprovalPreviewState.expired,
        approvalpb.ApprovalPreviewState.APPROVAL_PREVIEW_STATE_STALE =>
          model_approval.ApprovalPreviewState.stale,
        approvalpb.ApprovalPreviewState.APPROVAL_PREVIEW_STATE_TERMINAL =>
          model_approval.ApprovalPreviewState.terminal,
        _ => model_approval.ApprovalPreviewState.unknown,
      },
    );
    final file =
        details.hasFilePreview() &&
            state == model_approval.ApprovalPreviewState.ready
        ? details.filePreview
        : null;
    final xtool =
        details.hasXtoolPreview() &&
            state == model_approval.ApprovalPreviewState.ready
        ? details.xtoolPreview
        : null;
    return model_approval.ApprovalDetails(
      approvalId: details.approvalId,
      sessionId: details.sessionId,
      runId: details.runId,
      toolCallId: details.toolCallId,
      toolName: details.toolName,
      serverName: details.serverName,
      argsHash: details.argsHash,
      previewHash: details.previewHash,
      expiresAt: DateTime.tryParse(details.expiresAt),
      status: decodeClosedEnum(
        message: details,
        fieldNumber: 10,
        unknownValue: 'unknown',
        readValue: () => approvalStatusToString(details.status),
      ),
      previewState: state,
      argumentsJson: details.argumentsJson,
      canApprove: details.canApprove,
      canDeny: details.canDeny,
      filePreview: file == null
          ? null
          : model_approval.FileMutationPreview(
              logicalPath: file.logicalPath,
              physicalPath: file.physicalPath,
              operation: file.operation,
              beforeExists: file.beforeExists,
              beforeHash: file.beforeHash,
              afterHash: file.afterHash,
              beforeText: file.beforeText,
              afterText: file.afterText,
              unifiedDiff: file.unifiedDiff,
            ),
      xtoolPreview: xtool == null
          ? null
          : model_approval.XToolExecutionPreview(
              candidateId: xtool.candidateId,
              toolName: xtool.toolName,
              runtime: xtool.runtime,
              sourceSha256: xtool.sourceSha256,
              declaredInputsJson: xtool.declaredInputsJson,
              timeoutMs: xtool.timeoutMs,
              maxOutputBytes: xtool.maxOutputBytes,
              declaredEnv: List.unmodifiable(xtool.declaredEnv),
              networkDisabled: xtool.networkDisabled,
              ephemeralWorkspace: xtool.ephemeralWorkspace,
              sandboxMode: xtool.sandboxMode.isNotEmpty
                  ? xtool.sandboxMode
                  : (xtool.networkDisabled ? 'container' : 'subprocess'),
            ),
    );
  }

  static LocalEngineKind localEngineKindToModel(commonpb.LocalEngineKind kind) {
    switch (kind) {
      case commonpb.LocalEngineKind.LOCAL_ENGINE_KIND_OLLAMA:
        return LocalEngineKind.ollama;
      case commonpb.LocalEngineKind.LOCAL_ENGINE_KIND_DS4:
        return LocalEngineKind.ds4;
      case commonpb.LocalEngineKind.LOCAL_ENGINE_KIND_OPENAI_COMPATIBLE:
        return LocalEngineKind.openaiCompatible;
      case commonpb.LocalEngineKind.LOCAL_ENGINE_KIND_UNSPECIFIED:
      default:
        return LocalEngineKind.unknown;
    }
  }

  static LocalEngineDescriptor localEngineDescriptorToModel(
    commonpb.LocalEngineDescriptor descriptor,
  ) {
    final kind = decodeClosedEnum(
      message: descriptor,
      fieldNumber: 2,
      unknownValue: LocalEngineKind.unknown,
      readValue: () => localEngineKindToModel(descriptor.kind),
    );
    return LocalEngineDescriptor(
      engineId: descriptor.engineId,
      kind: kind == LocalEngineKind.unknown
          ? inferLocalEngineKind(
              descriptor.engineId.isNotEmpty
                  ? descriptor.engineId
                  : descriptor.displayName,
            )
          : kind,
      displayName: descriptor.displayName,
      model: descriptor.model,
      available: descriptor.available,
      isDefault: descriptor.isDefault,
      maxContextTokens: descriptor.maxContextTokens,
      supportsVision: descriptor.supportsVision,
      capabilities: descriptor.hasCapabilities()
          ? providerCapabilitiesToModel(descriptor.capabilities)
          : null,
    );
  }

  static LocalEnginesConfig localEnginesConfigToModel(
    sessionpb.GetConfigResponse response,
  ) {
    if (response.localEngines.isNotEmpty) {
      return LocalEnginesConfig(
        engines: response.localEngines
            .map(localEngineDescriptorToModel)
            .toList(growable: false),
        defaultEngineId: response.defaultLocalEngineId,
      );
    }
    for (final provider in response.providers) {
      if (provider.provider != commonpb.ModelProvider.MODEL_PROVIDER_OLLAMA ||
          provider.models.isEmpty) {
        continue;
      }
      final model = provider.models.firstWhere(
        (candidate) => candidate.model == provider.defaultModel,
        orElse: () => provider.models.first,
      );
      final kind = model.engineKind !=
              commonpb.LocalEngineKind.LOCAL_ENGINE_KIND_UNSPECIFIED
          ? decodeClosedEnum(
              message: model,
              fieldNumber: 8,
              unknownValue: LocalEngineKind.unknown,
              readValue: () => localEngineKindToModel(model.engineKind),
            )
          : inferLocalEngineKind(
              model.engineId.isNotEmpty ? model.engineId : model.engine,
            );
      final engineId = model.engineId.isNotEmpty
          ? model.engineId
          : (kind.canonicalEngineId.isNotEmpty
                ? kind.canonicalEngineId
                : localEngineIdOllama);
      final displayName = model.engine.isNotEmpty
          ? model.engine
          : localEngineDisplayLabel(engineId);
      return LocalEnginesConfig(
        engines: [
          LocalEngineDescriptor(
            engineId: engineId,
            kind: kind,
            displayName: displayName,
            model: model.model,
            available: true,
            isDefault: true,
            maxContextTokens: model.maxContextTokens,
            supportsVision: model.supportsVision,
            capabilities: model.hasCapabilities()
                ? providerCapabilitiesToModel(model.capabilities)
                : null,
          ),
        ],
        defaultEngineId: engineId,
      );
    }
    return const LocalEnginesConfig();
  }

  static SessionLocalEngine sessionLocalEngineToModel(
    sessionpb.SessionLocalEngineResponse response,
  ) {
    return SessionLocalEngine(
      localEngineId: response.localEngineId,
      effectiveLocalEngineId: response.effectiveLocalEngineId,
      engine: response.hasEngine()
          ? localEngineDescriptorToModel(response.engine)
          : null,
    );
  }

  static model_external_agent.ExternalAgent externalAgentToModel(
    agentpb.ExternalAgent agent,
  ) {
    return model_external_agent.ExternalAgent(
      agentId: agent.agentId,
      displayName: agent.displayName,
      provider: decodeClosedEnum(
        message: agent,
        fieldNumber: 3,
        unknownValue: model_external_agent.ExternalAgentProvider.unknown,
        readValue: () => externalAgentProviderToModel(agent.provider),
      ),
      baseUrl: agent.baseUrl,
      model: agent.model,
      credentialRef: agent.credentialRef,
      credentialAvailable: agent.credentialAvailable,
      wireProtocol: decodeClosedEnum(
        message: agent,
        fieldNumber: 10,
        unknownValue: model_external_agent.ExternalAgentWireProtocol.unknown,
        readValue: () => externalAgentWireProtocolToModel(agent.wireProtocol),
      ),
      contextWindowTokens: agent.contextWindowTokens,
      maxOutputTokens: agent.maxOutputTokens,
      supportsVision: agent.supportsVision,
      capabilities: agent.hasCapabilities()
          ? providerCapabilitiesToModel(agent.capabilities)
          : null,
    );
  }

  static model_external_agent.ProviderCapabilitySummary
  providerCapabilitiesToModel(commonpb.ProviderCapabilityRecord rec) {
    final source = switch (rec.source) {
      commonpb.CapabilitySource.CAPABILITY_SOURCE_CONFIG => 'config',
      commonpb.CapabilitySource.CAPABILITY_SOURCE_DISCOVERED => 'discovered',
      _ => 'fallback',
    };
    final modalities = rec.supportedModalities
        .map(
          (m) => switch (m) {
            commonpb.ModelModality.MODEL_MODALITY_VISION => 'vision',
            commonpb.ModelModality.MODEL_MODALITY_AUDIO => 'audio',
            _ => 'text',
          },
        )
        .toList(growable: false);
    return model_external_agent.ProviderCapabilitySummary(
      version: rec.version,
      source: source,
      contextWindowTokens: rec.contextWindowTokens,
      maxOutputTokens: rec.maxOutputTokens,
      supportedModalities: modalities.isEmpty ? const ['text'] : modalities,
      supportsTools: rec.supportsTools,
      supportsNativeUsage: rec.supportsNativeUsage,
      supportsReasoning: rec.hasReasoning() && rec.reasoning.supported,
    );
  }

  static model_external_agent.ExternalAgentWireProtocol
  externalAgentWireProtocolToModel(agentpb.ExternalAgentWireProtocol protocol) {
    switch (protocol) {
      case agentpb
          .ExternalAgentWireProtocol
          .EXTERNAL_AGENT_WIRE_PROTOCOL_UNSPECIFIED:
      case agentpb.ExternalAgentWireProtocol.EXTERNAL_AGENT_WIRE_PROTOCOL_AUTO:
        return model_external_agent.ExternalAgentWireProtocol.auto;
      case agentpb
          .ExternalAgentWireProtocol
          .EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_CHAT_COMPLETIONS:
        return model_external_agent
            .ExternalAgentWireProtocol
            .openaiChatCompletions;
      case agentpb
          .ExternalAgentWireProtocol
          .EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_RESPONSES:
        return model_external_agent.ExternalAgentWireProtocol.openaiResponses;
      case agentpb
          .ExternalAgentWireProtocol
          .EXTERNAL_AGENT_WIRE_PROTOCOL_ANTHROPIC_MESSAGES:
        return model_external_agent.ExternalAgentWireProtocol.anthropicMessages;
      case agentpb
          .ExternalAgentWireProtocol
          .EXTERNAL_AGENT_WIRE_PROTOCOL_GOOGLE_GEMINI:
        return model_external_agent.ExternalAgentWireProtocol.googleGemini;
      default:
        return model_external_agent.ExternalAgentWireProtocol.unknown;
    }
  }

  static agentpb.ExternalAgentWireProtocol externalAgentWireProtocolToProto(
    model_external_agent.ExternalAgentWireProtocol protocol,
  ) {
    switch (protocol) {
      case model_external_agent.ExternalAgentWireProtocol.auto:
        return agentpb
            .ExternalAgentWireProtocol
            .EXTERNAL_AGENT_WIRE_PROTOCOL_AUTO;
      case model_external_agent.ExternalAgentWireProtocol.openaiChatCompletions:
        return agentpb
            .ExternalAgentWireProtocol
            .EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_CHAT_COMPLETIONS;
      case model_external_agent.ExternalAgentWireProtocol.openaiResponses:
        return agentpb
            .ExternalAgentWireProtocol
            .EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_RESPONSES;
      case model_external_agent.ExternalAgentWireProtocol.anthropicMessages:
        return agentpb
            .ExternalAgentWireProtocol
            .EXTERNAL_AGENT_WIRE_PROTOCOL_ANTHROPIC_MESSAGES;
      case model_external_agent.ExternalAgentWireProtocol.googleGemini:
        return agentpb
            .ExternalAgentWireProtocol
            .EXTERNAL_AGENT_WIRE_PROTOCOL_GOOGLE_GEMINI;
      case model_external_agent.ExternalAgentWireProtocol.unknown:
        return agentpb
            .ExternalAgentWireProtocol
            .EXTERNAL_AGENT_WIRE_PROTOCOL_UNSPECIFIED;
    }
  }

  static model_external_agent.ExternalAgentProvider
  externalAgentProviderToModel(agentpb.ExternalAgentProvider provider) {
    switch (provider) {
      case agentpb.ExternalAgentProvider.EXTERNAL_AGENT_PROVIDER_ANTHROPIC:
        return model_external_agent.ExternalAgentProvider.anthropic;
      case agentpb.ExternalAgentProvider.EXTERNAL_AGENT_PROVIDER_OPENAI:
        return model_external_agent.ExternalAgentProvider.openai;
      case agentpb.ExternalAgentProvider.EXTERNAL_AGENT_PROVIDER_GOOGLE:
        return model_external_agent.ExternalAgentProvider.google;
      case agentpb.ExternalAgentProvider.EXTERNAL_AGENT_PROVIDER_XAI:
        return model_external_agent.ExternalAgentProvider.xai;
      case agentpb.ExternalAgentProvider.EXTERNAL_AGENT_PROVIDER_OTHER:
        return model_external_agent.ExternalAgentProvider.other;
      default:
        // Includes UNSPECIFIED and anything added to the proto after this
        // build. Reported as unknown rather than guessed at: this label names
        // the company that receives the conversation.
        return model_external_agent.ExternalAgentProvider.unknown;
    }
  }

  static agentpb.ExternalAgentProvider externalAgentProviderToProto(
    model_external_agent.ExternalAgentProvider provider,
  ) {
    switch (provider) {
      case model_external_agent.ExternalAgentProvider.anthropic:
        return agentpb.ExternalAgentProvider.EXTERNAL_AGENT_PROVIDER_ANTHROPIC;
      case model_external_agent.ExternalAgentProvider.openai:
        return agentpb.ExternalAgentProvider.EXTERNAL_AGENT_PROVIDER_OPENAI;
      case model_external_agent.ExternalAgentProvider.google:
        return agentpb.ExternalAgentProvider.EXTERNAL_AGENT_PROVIDER_GOOGLE;
      case model_external_agent.ExternalAgentProvider.xai:
        return agentpb.ExternalAgentProvider.EXTERNAL_AGENT_PROVIDER_XAI;
      case model_external_agent.ExternalAgentProvider.other:
        return agentpb.ExternalAgentProvider.EXTERNAL_AGENT_PROVIDER_OTHER;
      case model_external_agent.ExternalAgentProvider.unknown:
        // Sent back as unspecified, which the backend rejects. Silently
        // rewriting it to a real vendor would save an unrelated edit by
        // changing where the conversation goes.
        return agentpb
            .ExternalAgentProvider
            .EXTERNAL_AGENT_PROVIDER_UNSPECIFIED;
    }
  }

  static model_agent_harness.AgentHarness agentHarnessToModel(
    harnesspb.AgentHarness harness,
  ) {
    return model_agent_harness.AgentHarness(
      harnessId: harness.harnessId,
      displayName: harness.displayName,
      vendor: decodeClosedEnum(
        message: harness,
        fieldNumber: 3,
        unknownValue: model_agent_harness.AgentHarnessVendor.unknown,
        readValue: () => agentHarnessVendorToModel(harness.vendor),
      ),
      transport: decodeClosedEnum(
        message: harness,
        fieldNumber: 4,
        unknownValue: model_agent_harness.AgentHarnessTransport.unknown,
        readValue: () => agentHarnessTransportToModel(harness.transport),
      ),
      profileId: harness.profileId,
      modelOverride: harness.modelOverride,
      governanceMode: decodeClosedEnum(
        message: harness,
        fieldNumber: 7,
        unknownValue: model_agent_harness.AgentHarnessGovernanceMode.unknown,
        readValue: () =>
            agentHarnessGovernanceModeToModel(harness.governanceMode),
      ),
      turingMcpBridgeEnabled: harness.turingMcpBridgeEnabled,
      ephemeralSessionMode: harness.ephemeralSessionMode,
      enabled: harness.enabled,
      profileAvailable: harness.profileAvailable,
      createdAt: harness.hasCreatedAt()
          ? harness.createdAt.toDateTime().toUtc()
          : null,
      updatedAt: harness.hasUpdatedAt()
          ? harness.updatedAt.toDateTime().toUtc()
          : null,
    );
  }

  static model_agent_harness.AdvertisedHarnessProfile
  advertisedHarnessProfileToModel(harnesspb.AdvertisedHarnessProfile profile) {
    return model_agent_harness.AdvertisedHarnessProfile(
      profileId: profile.profileId,
      vendor: decodeClosedEnum(
        message: profile,
        fieldNumber: 2,
        unknownValue: model_agent_harness.AgentHarnessVendor.unknown,
        readValue: () => agentHarnessVendorToModel(profile.vendor),
      ),
      transport: decodeClosedEnum(
        message: profile,
        fieldNumber: 3,
        unknownValue: model_agent_harness.AgentHarnessTransport.unknown,
        readValue: () => agentHarnessTransportToModel(profile.transport),
      ),
      displayName: profile.displayName,
      defaultModel: profile.defaultModel,
      supportsTuringMcpOnly: profile.supportsTuringMcpOnly,
      endpointHost: profile.endpointHost,
      supportsMcpBridge: profile.supportsMcpBridge,
    );
  }

  static model_agent_harness.AgentHarnessListResult
  agentHarnessListResultToModel(harnesspb.ListAgentHarnessesResponse response) {
    return model_agent_harness.AgentHarnessListResult(
      harnesses: List.unmodifiable(
        response.harnesses.map(agentHarnessToModel),
      ),
      featureEnabled: response.featureEnabled,
    );
  }

  static model_agent_harness.AvailableHarnessProfilesResult
  availableHarnessProfilesResultToModel(
    harnesspb.ListAvailableHarnessProfilesResponse response,
  ) {
    return model_agent_harness.AvailableHarnessProfilesResult(
      profiles: List.unmodifiable(
        response.profiles.map(advertisedHarnessProfileToModel),
      ),
      featureEnabled: response.featureEnabled,
    );
  }

  static model_agent_harness.AgentHarnessVendor agentHarnessVendorToModel(
    harnesspb.AgentHarnessVendor vendor,
  ) {
    switch (vendor) {
      case harnesspb.AgentHarnessVendor.AGENT_HARNESS_VENDOR_CLAUDE:
        return model_agent_harness.AgentHarnessVendor.claude;
      case harnesspb.AgentHarnessVendor.AGENT_HARNESS_VENDOR_CODEX:
        return model_agent_harness.AgentHarnessVendor.codex;
      case harnesspb.AgentHarnessVendor.AGENT_HARNESS_VENDOR_COPILOT:
        return model_agent_harness.AgentHarnessVendor.copilot;
      case harnesspb.AgentHarnessVendor.AGENT_HARNESS_VENDOR_ANTIGRAVITY:
        return model_agent_harness.AgentHarnessVendor.antigravity;
      case harnesspb.AgentHarnessVendor.AGENT_HARNESS_VENDOR_ACP_CUSTOM:
        return model_agent_harness.AgentHarnessVendor.acpCustom;
      default:
        return model_agent_harness.AgentHarnessVendor.unknown;
    }
  }

  static harnesspb.AgentHarnessVendor agentHarnessVendorToProto(
    model_agent_harness.AgentHarnessVendor vendor,
  ) {
    switch (vendor) {
      case model_agent_harness.AgentHarnessVendor.claude:
        return harnesspb.AgentHarnessVendor.AGENT_HARNESS_VENDOR_CLAUDE;
      case model_agent_harness.AgentHarnessVendor.codex:
        return harnesspb.AgentHarnessVendor.AGENT_HARNESS_VENDOR_CODEX;
      case model_agent_harness.AgentHarnessVendor.copilot:
        return harnesspb.AgentHarnessVendor.AGENT_HARNESS_VENDOR_COPILOT;
      case model_agent_harness.AgentHarnessVendor.antigravity:
        return harnesspb.AgentHarnessVendor.AGENT_HARNESS_VENDOR_ANTIGRAVITY;
      case model_agent_harness.AgentHarnessVendor.acpCustom:
        return harnesspb.AgentHarnessVendor.AGENT_HARNESS_VENDOR_ACP_CUSTOM;
      case model_agent_harness.AgentHarnessVendor.unknown:
        return harnesspb.AgentHarnessVendor.AGENT_HARNESS_VENDOR_UNSPECIFIED;
    }
  }

  static model_agent_harness.AgentHarnessTransport agentHarnessTransportToModel(
    harnesspb.AgentHarnessTransport transport,
  ) {
    switch (transport) {
      case harnesspb.AgentHarnessTransport.AGENT_HARNESS_TRANSPORT_ACP_STDIO:
        return model_agent_harness.AgentHarnessTransport.acpStdio;
      case harnesspb.AgentHarnessTransport.AGENT_HARNESS_TRANSPORT_CLI_EXEC:
        return model_agent_harness.AgentHarnessTransport.cliExec;
      case harnesspb.AgentHarnessTransport.AGENT_HARNESS_TRANSPORT_HTTP_ACP:
        return model_agent_harness.AgentHarnessTransport.httpAcp;
      default:
        return model_agent_harness.AgentHarnessTransport.unknown;
    }
  }

  static harnesspb.AgentHarnessTransport agentHarnessTransportToProto(
    model_agent_harness.AgentHarnessTransport transport,
  ) {
    switch (transport) {
      case model_agent_harness.AgentHarnessTransport.acpStdio:
        return harnesspb.AgentHarnessTransport.AGENT_HARNESS_TRANSPORT_ACP_STDIO;
      case model_agent_harness.AgentHarnessTransport.cliExec:
        return harnesspb.AgentHarnessTransport.AGENT_HARNESS_TRANSPORT_CLI_EXEC;
      case model_agent_harness.AgentHarnessTransport.httpAcp:
        return harnesspb.AgentHarnessTransport.AGENT_HARNESS_TRANSPORT_HTTP_ACP;
      case model_agent_harness.AgentHarnessTransport.unknown:
        return harnesspb
            .AgentHarnessTransport
            .AGENT_HARNESS_TRANSPORT_UNSPECIFIED;
    }
  }

  static model_agent_harness.AgentHarnessGovernanceMode
  agentHarnessGovernanceModeToModel(harnesspb.AgentHarnessGovernanceMode mode) {
    switch (mode) {
      case harnesspb
          .AgentHarnessGovernanceMode
          .AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY:
        return model_agent_harness.AgentHarnessGovernanceMode.turingMcpOnly;
      case harnesspb
          .AgentHarnessGovernanceMode
          .AGENT_HARNESS_GOVERNANCE_MODE_HARNESS_MANAGED_DISCLOSED:
        return model_agent_harness
            .AgentHarnessGovernanceMode
            .harnessManagedDisclosed;
      default:
        return model_agent_harness.AgentHarnessGovernanceMode.unknown;
    }
  }

  static harnesspb.AgentHarnessGovernanceMode agentHarnessGovernanceModeToProto(
    model_agent_harness.AgentHarnessGovernanceMode mode,
  ) {
    switch (mode) {
      case model_agent_harness.AgentHarnessGovernanceMode.turingMcpOnly:
        return harnesspb
            .AgentHarnessGovernanceMode
            .AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY;
      case model_agent_harness
          .AgentHarnessGovernanceMode
          .harnessManagedDisclosed:
        return harnesspb
            .AgentHarnessGovernanceMode
            .AGENT_HARNESS_GOVERNANCE_MODE_HARNESS_MANAGED_DISCLOSED;
      case model_agent_harness.AgentHarnessGovernanceMode.unknown:
        return harnesspb
            .AgentHarnessGovernanceMode
            .AGENT_HARNESS_GOVERNANCE_MODE_UNSPECIFIED;
    }
  }

  static model_automation.Automation automationToModel(
    automationpb.Automation automation,
  ) {
    return model_automation.Automation(
      automationId: automation.automationId,
      name: automation.name,
      prompt: automation.prompt,
      schedule: automationScheduleToModel(automation.schedule),
      enabled: automation.enabled,
      allowedTools: automation.allowedTools
          .map(
            (tool) => model_automation.AutomationTool(
              serverName: tool.serverName,
              toolName: tool.toolName,
            ),
          )
          .toList(growable: false),
      lastRunAt: automation.hasLastRunAt()
          ? automation.lastRunAt.toDateTime().toLocal()
          : null,
      // Absent rather than epoch-zero: a disabled automation has no next run,
      // and 1970 would render as a date that means something.
      nextRunAt: automation.hasNextRunAt()
          ? automation.nextRunAt.toDateTime().toLocal()
          : null,
      sessionId: automation.sessionId,
      lastRunId: automation.lastRunId,
      lastRunStatus: automation.lastRunStatus,
      lastRunError: automation.lastRunError,
      lastOccurrenceFailureCode: automation.lastOccurrenceFailureCode,
      lastOccurrenceFailedAt: automation.hasLastOccurrenceFailedAt()
          ? automation.lastOccurrenceFailedAt.toDateTime().toLocal()
          : null,
      watchId: automation.watchId,
      resultPushPolicy: automationResultPushPolicyToModel(
        automation.resultPushPolicy,
      ),
      resultChannelBindingId: automation.resultChannelBindingId,
    );
  }

  static model_automation.AutomationResultPushPolicy
  automationResultPushPolicyToModel(
    automationpb.AutomationResultPushPolicy policy,
  ) {
    switch (policy) {
      case automationpb
          .AutomationResultPushPolicy
          .AUTOMATION_RESULT_PUSH_POLICY_ALWAYS:
        return model_automation.AutomationResultPushPolicy.always;
      case automationpb
          .AutomationResultPushPolicy
          .AUTOMATION_RESULT_PUSH_POLICY_NEVER:
        return model_automation.AutomationResultPushPolicy.never;
      default:
        return model_automation.AutomationResultPushPolicy.failuresOnly;
    }
  }

  static automationpb.AutomationResultPushPolicy
  automationResultPushPolicyToProto(
    model_automation.AutomationResultPushPolicy policy,
  ) {
    switch (policy) {
      case model_automation.AutomationResultPushPolicy.always:
        return automationpb
            .AutomationResultPushPolicy
            .AUTOMATION_RESULT_PUSH_POLICY_ALWAYS;
      case model_automation.AutomationResultPushPolicy.never:
        return automationpb
            .AutomationResultPushPolicy
            .AUTOMATION_RESULT_PUSH_POLICY_NEVER;
      case model_automation.AutomationResultPushPolicy.failuresOnly:
        return automationpb
            .AutomationResultPushPolicy
            .AUTOMATION_RESULT_PUSH_POLICY_FAILURES_ONLY;
    }
  }

  static model_automation.AutomationSchedule automationScheduleToModel(
    automationpb.AutomationSchedule schedule,
  ) {
    switch (schedule.kind) {
      case automationpb.AutomationScheduleKind.AUTOMATION_SCHEDULE_KIND_DAILY:
        return model_automation.AutomationSchedule.daily(
          schedule.dailyMinuteUtc,
        );
      case automationpb.AutomationScheduleKind.AUTOMATION_SCHEDULE_KIND_EVENT:
        return const model_automation.AutomationSchedule.event();
      default:
        // Includes INTERVAL, UNSPECIFIED, and anything added to the proto
        // after this build. An unknown kind reads as an interval of the
        // minutes it carries, which is inert rather than wrong: the editor
        // shows what the server sent and the user can correct it.
        return model_automation.AutomationSchedule.interval(
          schedule.intervalMinutes,
        );
    }
  }

  static automationpb.AutomationSchedule automationScheduleToProto(
    model_automation.AutomationSchedule schedule,
  ) {
    switch (schedule.kind) {
      case model_automation.AutomationScheduleKind.daily:
        return automationpb.AutomationSchedule(
          kind: automationpb
              .AutomationScheduleKind
              .AUTOMATION_SCHEDULE_KIND_DAILY,
          dailyMinuteUtc: schedule.dailyMinuteUtc,
        );
      case model_automation.AutomationScheduleKind.interval:
        return automationpb.AutomationSchedule(
          kind: automationpb
              .AutomationScheduleKind
              .AUTOMATION_SCHEDULE_KIND_INTERVAL,
          intervalMinutes: schedule.intervalMinutes,
        );
      case model_automation.AutomationScheduleKind.event:
        return automationpb.AutomationSchedule(
          kind: automationpb
              .AutomationScheduleKind
              .AUTOMATION_SCHEDULE_KIND_EVENT,
        );
    }
  }

  static automationpb.AutomationTool automationToolToProto(
    model_automation.AutomationTool tool,
  ) {
    return automationpb.AutomationTool(
      serverName: tool.serverName,
      toolName: tool.toolName,
    );
  }

  static model_automation.UnattendedQuiet unattendedQuietToModel(
    automationpb.UnattendedQuiet quiet,
  ) {
    return model_automation.UnattendedQuiet(
      quiet: quiet.quiet,
      revision: quiet.revision.toInt(),
      unavailable: quiet.unavailable,
    );
  }

  static model_automation.UnattendedQuietWrite unattendedQuietWriteToModel(
    automationpb.SetUnattendedQuietResponse response,
  ) {
    return model_automation.UnattendedQuietWrite(
      setting: unattendedQuietToModel(response.setting),
      stale: response.stale,
    );
  }

  static model_skill.Skill skillToModel(skillpb.Skill skill) {
    return model_skill.Skill(
      skillId: skill.skillId,
      name: skill.name,
      description: skill.description,
      body: skill.body,
      category: skill.category,
      version: skill.version,
      author: skill.author,
      license: skill.license,
      requires: List.unmodifiable(skill.requires),
      grantedCapabilities: List.unmodifiable(skill.grantedCapabilities),
      missingCapabilities: List.unmodifiable(skill.missingCapabilities),
      enabled: skill.enabled,
      parseError: skill.parseError,
      folderPath: skill.folderPath,
      compatibility: skill.compatibility,
      metadata: Map.unmodifiable(skill.metadata),
      allowedTools: List.unmodifiable(skill.allowedTools),
      unsupportedContent: List.unmodifiable([
        for (final item in skill.unsupportedContent)
          model_skill.SkillUnsupportedContent(
            path: item.path,
            reason: item.reason,
          ),
      ]),
      contentHash: skill.contentHash,
    );
  }

  static model_skill.SkillImportFinding skillImportFindingToModel(
    skillpb.SkillImportFinding finding,
  ) {
    final severity = switch (decodeClosedEnum(
      message: finding,
      fieldNumber: 1,
      readValue: () => finding.severity,
      unknownValue: skillpb
          .SkillImportFindingSeverity
          .SKILL_IMPORT_FINDING_SEVERITY_UNSPECIFIED,
    )) {
      skillpb.SkillImportFindingSeverity.SKILL_IMPORT_FINDING_SEVERITY_INFO =>
        model_skill.SkillImportFindingSeverity.info,
      skillpb
          .SkillImportFindingSeverity
          .SKILL_IMPORT_FINDING_SEVERITY_WARNING =>
        model_skill.SkillImportFindingSeverity.warning,
      _ => model_skill.SkillImportFindingSeverity.unknown,
    };
    return model_skill.SkillImportFinding(
      severity: severity,
      code: finding.code,
      path: finding.path,
      message: finding.message,
    );
  }

  static model_skill.SkillImportDiff skillImportDiffToModel(
    skillpb.SkillImportDiff diff,
  ) {
    return model_skill.SkillImportDiff(
      isNewSkill: diff.isNewSkill,
      existingBundleHash: diff.existingBundleHash,
      stagedBundleHash: diff.stagedBundleHash,
      skillMdDiff: diff.skillMdDiff,
      addedFiles: List.unmodifiable(diff.addedFiles),
      modifiedFiles: List.unmodifiable(diff.modifiedFiles),
      removedFiles: List.unmodifiable(diff.removedFiles),
      addedRequires: List.unmodifiable(diff.addedRequires),
      removedRequires: List.unmodifiable(diff.removedRequires),
      fileDiffs: List.unmodifiable([
        for (final fd in diff.fileDiffs)
          model_skill.SkillFileDiff(path: fd.path, diff: fd.diff),
      ]),
    );
  }

  static model_skill.StagedSkillImport stagedSkillImportToModel(
    skillpb.StagedSkillImport staged,
  ) {
    return model_skill.StagedSkillImport(
      importId: staged.importId,
      skillId: staged.skillId,
      bundleHash: staged.bundleHash,
      sourceUrl: staged.sourceUrl,
      license: staged.license,
      origin: staged.origin,
      stagedAt: staged.stagedAt,
      idempotentNoChange: staged.idempotentNoChange,
      preview: skillToModel(staged.preview),
      findings: List.unmodifiable(
        staged.findings.map(skillImportFindingToModel),
      ),
      diff: skillImportDiffToModel(staged.diff),
    );
  }

  static model_skill.SkillRollbackRecord skillRollbackRecordToModel(
    skillpb.SkillRollbackRecord record,
  ) {
    return model_skill.SkillRollbackRecord(
      rollbackId: record.rollbackId,
      skillId: record.skillId,
      previousBundleHash: record.previousBundleHash,
      installedBundleHash: record.installedBundleHash,
      hadPrevious: record.hadPrevious,
      createdAt: record.createdAt,
    );
  }

  static model_skill.SkillDocument skillDocumentToModel(
    skillpb.SkillDocument doc,
  ) {
    return model_skill.SkillDocument(
      skill: doc.hasSkill() ? skillToModel(doc.skill) : null,
      rawContent: doc.rawContent,
      contentHash: doc.contentHash,
      writable: doc.writable,
    );
  }

  static model_skill.CuratedSkillCatalogEntry curatedSkillCatalogEntryToModel(
    skillpb.CuratedSkillCatalogEntry entry,
  ) {
    return model_skill.CuratedSkillCatalogEntry(
      entryId: entry.entryId,
      namespace: entry.namespace,
      skillId: entry.skillId,
      name: entry.name,
      description: entry.description,
      category: entry.category,
      version: entry.version,
      bundleSha256: entry.bundleSha256,
      sourceUrl: entry.sourceUrl,
      license: entry.license,
      author: entry.author,
      compatibility: entry.compatibility,
      requires: List.unmodifiable(entry.requires),
      trustNote: entry.trustNote,
      sourceOrigin: entry.sourceOrigin,
      alreadyInstalled: entry.alreadyInstalled,
      installedBundleHash: entry.installedBundleHash,
    );
  }

  static model_skill.CuratedSkillCatalogSnapshot
  curatedSkillCatalogSnapshotToModel(
    skillpb.ListCuratedSkillCatalogResponse resp,
  ) {
    return model_skill.CuratedSkillCatalogSnapshot(
      entries: List.unmodifiable(
        resp.entries.map(curatedSkillCatalogEntryToModel),
      ),
      catalogVersion: resp.catalogVersion,
      manifestSha256: resp.manifestSha256,
      refreshedAt: resp.refreshedAt,
      refreshPolicy: resp.refreshPolicy,
      warnings: List.unmodifiable(resp.warnings),
    );
  }

  static model_skill.SkillProposalKind skillProposalKindToModel(
    skillpb.SkillProposalKind kind,
  ) {
    return switch (kind) {
      skillpb.SkillProposalKind.SKILL_PROPOSAL_KIND_CANDIDATE =>
        model_skill.SkillProposalKind.candidate,
      skillpb.SkillProposalKind.SKILL_PROPOSAL_KIND_IMPROVEMENT =>
        model_skill.SkillProposalKind.improvement,
      _ => model_skill.SkillProposalKind.unknown,
    };
  }

  static model_skill.SkillProposalStatus skillProposalStatusToModel(
    skillpb.SkillProposalStatus st,
  ) {
    return switch (st) {
      skillpb.SkillProposalStatus.SKILL_PROPOSAL_STATUS_PENDING =>
        model_skill.SkillProposalStatus.pending,
      skillpb.SkillProposalStatus.SKILL_PROPOSAL_STATUS_INSTALLED =>
        model_skill.SkillProposalStatus.installed,
      skillpb.SkillProposalStatus.SKILL_PROPOSAL_STATUS_DISCARDED =>
        model_skill.SkillProposalStatus.discarded,
      skillpb.SkillProposalStatus.SKILL_PROPOSAL_STATUS_ROLLED_BACK =>
        model_skill.SkillProposalStatus.rolledBack,
      skillpb.SkillProposalStatus.SKILL_PROPOSAL_STATUS_WITHDRAWN =>
        model_skill.SkillProposalStatus.withdrawn,
      _ => model_skill.SkillProposalStatus.unknown,
    };
  }

  static skillpb.SkillProposalStatus skillProposalStatusToProto(
    model_skill.SkillProposalStatus? st,
  ) {
    return switch (st) {
      model_skill.SkillProposalStatus.pending =>
        skillpb.SkillProposalStatus.SKILL_PROPOSAL_STATUS_PENDING,
      model_skill.SkillProposalStatus.installed =>
        skillpb.SkillProposalStatus.SKILL_PROPOSAL_STATUS_INSTALLED,
      model_skill.SkillProposalStatus.discarded =>
        skillpb.SkillProposalStatus.SKILL_PROPOSAL_STATUS_DISCARDED,
      model_skill.SkillProposalStatus.rolledBack =>
        skillpb.SkillProposalStatus.SKILL_PROPOSAL_STATUS_ROLLED_BACK,
      model_skill.SkillProposalStatus.withdrawn =>
        skillpb.SkillProposalStatus.SKILL_PROPOSAL_STATUS_WITHDRAWN,
      _ => skillpb.SkillProposalStatus.SKILL_PROPOSAL_STATUS_UNSPECIFIED,
    };
  }

  static model_skill.SkillProposal skillProposalToModel(
    skillpb.SkillProposal prop,
  ) {
    return model_skill.SkillProposal(
      proposalId: prop.proposalId,
      kind: skillProposalKindToModel(prop.kind),
      status: skillProposalStatusToModel(prop.status),
      skillId: prop.skillId,
      importId: prop.importId,
      bundleHash: prop.bundleHash,
      baseRevisionSha256: prop.baseRevisionSha256,
      baseBundleHash: prop.baseBundleHash,
      sourceSessionId: prop.sourceSessionId,
      sourceSessionTitle: prop.sourceSessionTitle,
      sourceRunId: prop.sourceRunId,
      sourceMessageIds: List.unmodifiable(prop.sourceMessageIds),
      rationale: prop.rationale,
      evidenceSummary: prop.evidenceSummary,
      repeatedWorkflowRuns: prop.repeatedWorkflowRuns,
      regressionExamples: List.unmodifiable(
        prop.regressionExamples.map(
          (ex) => model_skill.SkillRegressionExample(
            input: ex.input,
            expectedBehavior: ex.expectedBehavior,
            observedIssue: ex.observedIssue,
          ),
        ),
      ),
      capabilityChanged: prop.capabilityChanged,
      addedRequires: List.unmodifiable(prop.addedRequires),
      removedRequires: List.unmodifiable(prop.removedRequires),
      rollbackId: prop.rollbackId,
      createdAt: prop.createdAt,
      updatedAt: prop.updatedAt,
      resolvedAt: prop.resolvedAt,
      staged: prop.hasStaged() ? stagedSkillImportToModel(prop.staged) : null,
      baseSkillMd: prop.baseSkillMd,
      proposedSkillMd: prop.proposedSkillMd,
    );
  }

  static model_server_settings.ServerSettingsSnapshot
  serverSettingsSnapshotToModel(settingspb.ServerSettingsSnapshot snap) {
    return model_server_settings.ServerSettingsSnapshot(
      delegation: model_server_settings.DelegationServerSettings(
        agentTeamEnabled: snap.delegation.agentTeamEnabled,
        maxDelegationsPerRun: snap.delegation.maxDelegationsPerRun,
        delegationResultMaxBytes: snap.delegation.delegationResultMaxBytes,
        revision: snap.delegation.revision.toInt(),
        unavailable: snap.delegation.unavailable,
      ),
      approvals: model_server_settings.ApprovalsServerSettings(
        approvalTimeoutMs: snap.approvals.approvalTimeoutMs,
        revision: snap.approvals.revision.toInt(),
        unavailable: snap.approvals.unavailable,
      ),
      streaming: model_server_settings.StreamingServerSettings(
        deltaFlushIntervalMs: snap.streaming.deltaFlushIntervalMs,
        deltaFlushMaxBytes: snap.streaming.deltaFlushMaxBytes,
        revision: snap.streaming.revision.toInt(),
        unavailable: snap.streaming.unavailable,
      ),
      queue: model_server_settings.QueueServerSettings(
        queueMaxWaitMs: snap.queue.queueMaxWaitMs.toInt(),
        queueNoWorkerTimeoutMs: snap.queue.queueNoWorkerTimeoutMs.toInt(),
        queueTimeoutPolicy: snap.queue.queueTimeoutPolicy,
        jobMaxAttempts: snap.queue.jobMaxAttempts,
        revision: snap.queue.revision.toInt(),
        unavailable: snap.queue.unavailable,
      ),
      retention: snap.hasRetention()
          ? model_server_settings.RetentionServerSettings(
              eventsDays: snap.retention.eventsDays,
              auditDays: snap.retention.auditDays,
              toolResultsDays: snap.retention.toolResultsDays,
              rejectedCandidatesDays: snap.retention.rejectedCandidatesDays,
              channelEnvelopesDays: snap.retention.channelEnvelopesDays,
              trashDays: snap.retention.trashDays,
              batchLimit: snap.retention.batchLimit > 0
                  ? snap.retention.batchLimit
                  : 200,
              revision: snap.retention.revision.toInt(),
              unavailable: snap.retention.unavailable,
            )
          : const model_server_settings.RetentionServerSettings(),
      retentionSummary: snap.hasRetentionSummary()
          ? model_server_settings.RetentionSweepSummary(
              totalSweeps: snap.retentionSummary.totalSweeps.toInt(),
              eventsPruned: snap.retentionSummary.eventsPruned.toInt(),
              auditPruned: snap.retentionSummary.auditPruned.toInt(),
              toolResultsCompacted:
                  snap.retentionSummary.toolResultsCompacted.toInt(),
              rejectedCandidatesPruned:
                  snap.retentionSummary.rejectedCandidatesPruned.toInt(),
              channelEnvelopesPruned:
                  snap.retentionSummary.channelEnvelopesPruned.toInt(),
              trashPruned: snap.retentionSummary.trashPruned.toInt(),
              lastSweepAt: snap.retentionSummary.lastSweepAt,
              lastSweepDurationMs:
                  snap.retentionSummary.lastSweepDurationMs.toInt(),
            )
          : const model_server_settings.RetentionSweepSummary(),
      hostOwnedCategories: List.unmodifiable(snap.hostOwnedCategories),
      jobReaperEnabled: snap.jobReaperEnabled,
    );
  }

  static model_dbsec.DatabaseSecurityStatus databaseSecurityStatusToModel(
    dbsecpb.DatabaseSecurityStatus s,
  ) {
    return model_dbsec.DatabaseSecurityStatus(
      lifecycleState: _lifecycleStateToModel(s.lifecycleState),
      encryptionMode: s.encryptionMode,
      lockedReason: _lockedReasonToModel(s.lockedReason),
      custodyClass: _custodyClassToModel(s.custodyClass),
      externalWrapperState: _externalWrapperStateToModel(
        s.externalWrapperState,
      ),
      retirementEligible: s.retirementEligible,
      retirementBlockers: List.unmodifiable(s.retirementBlockers),
      hasPlaintextPredecessor: s.hasPlaintextPredecessor,
      predecessorDisplayName: s.predecessorDisplayName,
      cipherVersion: s.cipherVersion,
      migrationProgress: s.hasMigrationProgress()
          ? model_dbsec.EncryptionMigrationProgress(
              active: s.migrationProgress.active,
              direction: _migrationDirectionToModel(
                s.migrationProgress.direction,
              ),
              currentTable: s.migrationProgress.currentTable,
              tablesCompleted: s.migrationProgress.tablesCompleted,
              tablesTotal: s.migrationProgress.tablesTotal,
              rowsCopied: s.migrationProgress.rowsCopied.toInt(),
              batchesCompleted: s.migrationProgress.batchesCompleted.toInt(),
              adaptiveHalvings: s.migrationProgress.adaptiveHalvings.toInt(),
              lastError: s.migrationProgress.lastError,
            )
          : null,
      legacySkillRecoveryRowCount: s.legacySkillRecoveryRowCount,
      lockedAutomationFailures: s.lockedAutomationFailures.toInt(),
      honestyNotice: s.honestyNotice.isNotEmpty
          ? s.honestyNotice
          : model_dbsec.DatabaseSecurityStatus.defaultHonestyNotice,
    );
  }

  static model_dbsec.WrappedKeyEnvelope wrappedKeyEnvelopeToModel(
    dbsecpb.WrappedKeyEnvelope e,
  ) {
    return model_dbsec.WrappedKeyEnvelope(
      formatVersion: e.formatVersion,
      kekId: e.kekId,
      custodyClass: _custodyClassToModel(e.custodyClass),
      externalWrapperState: _externalWrapperStateToModel(
        e.externalWrapperState,
      ),
      algorithm: e.algorithm,
      wrappedDekB64: e.wrappedDekB64,
      dekFingerprint: e.dekFingerprint,
      createdAt: e.createdAt,
      rotatedAt: e.rotatedAt,
    );
  }

  static dbsecpb.WrappedKeyEnvelope wrappedKeyEnvelopeToProto(
    model_dbsec.WrappedKeyEnvelope e,
  ) {
    return dbsecpb.WrappedKeyEnvelope(
      formatVersion: e.formatVersion,
      kekId: e.kekId,
      custodyClass: e.custodyClass == model_dbsec.KeyCustodyClass.retirementEligible
          ? dbsecpb.KeyCustodyClass.KEY_CUSTODY_CLASS_RETIREMENT_ELIGIBLE
          : dbsecpb.KeyCustodyClass.KEY_CUSTODY_CLASS_ENCRYPTION_ONLY,
      externalWrapperState: switch (e.externalWrapperState) {
        model_dbsec.ExternalWrapperState.noneConfirmed =>
          dbsecpb.ExternalWrapperState.EXTERNAL_WRAPPER_STATE_NONE_CONFIRMED,
        model_dbsec.ExternalWrapperState.recoverableExternalExists =>
          dbsecpb.ExternalWrapperState
              .EXTERNAL_WRAPPER_STATE_RECOVERABLE_EXTERNAL_EXISTS,
        model_dbsec.ExternalWrapperState.unknown =>
          dbsecpb.ExternalWrapperState.EXTERNAL_WRAPPER_STATE_UNKNOWN,
      },
      algorithm: e.algorithm,
      wrappedDekB64: e.wrappedDekB64,
      dekFingerprint: e.dekFingerprint,
      createdAt: e.createdAt,
      rotatedAt: e.rotatedAt,
    );
  }

  static model_dbsec.ArtifactInventorySnapshot artifactInventoryToModel(
    dbsecpb.GetArtifactInventoryResponse r,
  ) {
    return model_dbsec.ArtifactInventorySnapshot(
      entries: r.entries
          .map(
            (e) => model_dbsec.ManagedArtifactEntry(
              artifactClass: switch (e.artifactClass) {
                dbsecpb.ArtifactInventoryClass
                    .ARTIFACT_INVENTORY_CLASS_MANAGED_WRAPPER =>
                  model_dbsec.ArtifactInventoryClass.managedWrapper,
                dbsecpb.ArtifactInventoryClass
                    .ARTIFACT_INVENTORY_CLASS_DISCLOSED_EXTERNAL =>
                  model_dbsec.ArtifactInventoryClass.disclosedExternal,
                _ => model_dbsec.ArtifactInventoryClass.managedDatabase,
              },
              category: e.category,
              displayPath: e.displayPath,
              sizeBytes: e.sizeBytes.toInt(),
              encrypted: e.encrypted,
              plaintextReadable: e.plaintextReadable,
              retiresWithDek: e.retiresWithDek,
              note: e.note,
            ),
          )
          .toList(growable: false),
      disclosures: List.unmodifiable(r.disclosures),
      legacySkillRecoveryRows: r.legacySkillRecoveryRows,
      hasReadablePlaintextPredecessor: r.hasReadablePlaintextPredecessor,
    );
  }

  static model_dbsec.DatabaseRetirementReceipt databaseRetirementReceiptToModel(
    dbsecpb.DatabaseRetirementReceipt r,
  ) {
    return model_dbsec.DatabaseRetirementReceipt(
      retiredAt: r.retiredAt,
      custodyClass: _custodyClassToModel(r.custodyClass),
      zeroLiveKeyHolders: r.zeroLiveKeyHolders,
      clientKeyHolderQuiesced: r.clientKeyHolderQuiesced,
      destroyedWrappers: List.unmodifiable(r.destroyedWrappers),
      retiredManagedArtifacts: List.unmodifiable(r.retiredManagedArtifacts),
      disclosedExternalArtifacts: List.unmodifiable(
        r.disclosedExternalArtifacts,
      ),
      residualStorageBytes: r.residualStorageBytes.toInt(),
      honestyNotice: r.honestyNotice.isNotEmpty
          ? r.honestyNotice
          : model_dbsec.DatabaseSecurityStatus.defaultHonestyNotice,
    );
  }

  static model_dbsec.DatabaseLifecycleState _lifecycleStateToModel(
    dbsecpb.DatabaseLifecycleState state,
  ) {
    return switch (state) {
      dbsecpb.DatabaseLifecycleState.DATABASE_LIFECYCLE_STATE_LOCKED =>
        model_dbsec.DatabaseLifecycleState.locked,
      dbsecpb.DatabaseLifecycleState.DATABASE_LIFECYCLE_STATE_MIGRATING =>
        model_dbsec.DatabaseLifecycleState.migrating,
      dbsecpb.DatabaseLifecycleState.DATABASE_LIFECYCLE_STATE_RETIRING =>
        model_dbsec.DatabaseLifecycleState.retiring,
      dbsecpb.DatabaseLifecycleState.DATABASE_LIFECYCLE_STATE_RETIRED =>
        model_dbsec.DatabaseLifecycleState.retired,
      _ => model_dbsec.DatabaseLifecycleState.open,
    };
  }

  static model_dbsec.DatabaseLockedReason _lockedReasonToModel(
    dbsecpb.DatabaseLockedReason reason,
  ) {
    return switch (reason) {
      dbsecpb.DatabaseLockedReason.DATABASE_LOCKED_REASON_AWAITING_UNLOCK =>
        model_dbsec.DatabaseLockedReason.awaitingUnlock,
      dbsecpb.DatabaseLockedReason.DATABASE_LOCKED_REASON_KEYSTORE_UNAVAILABLE =>
        model_dbsec.DatabaseLockedReason.keystoreUnavailable,
      dbsecpb.DatabaseLockedReason.DATABASE_LOCKED_REASON_KEY_LOSS =>
        model_dbsec.DatabaseLockedReason.keyLoss,
      dbsecpb.DatabaseLockedReason.DATABASE_LOCKED_REASON_WRONG_KEY =>
        model_dbsec.DatabaseLockedReason.wrongKey,
      dbsecpb.DatabaseLockedReason.DATABASE_LOCKED_REASON_WRAPPER_CORRUPT =>
        model_dbsec.DatabaseLockedReason.wrapperCorrupt,
      _ => model_dbsec.DatabaseLockedReason.none,
    };
  }

  static model_dbsec.KeyCustodyClass _custodyClassToModel(
    dbsecpb.KeyCustodyClass custody,
  ) {
    return custody ==
            dbsecpb.KeyCustodyClass.KEY_CUSTODY_CLASS_RETIREMENT_ELIGIBLE
        ? model_dbsec.KeyCustodyClass.retirementEligible
        : model_dbsec.KeyCustodyClass.encryptionOnly;
  }

  static model_dbsec.ExternalWrapperState _externalWrapperStateToModel(
    dbsecpb.ExternalWrapperState state,
  ) {
    return switch (state) {
      dbsecpb.ExternalWrapperState.EXTERNAL_WRAPPER_STATE_NONE_CONFIRMED =>
        model_dbsec.ExternalWrapperState.noneConfirmed,
      dbsecpb.ExternalWrapperState
          .EXTERNAL_WRAPPER_STATE_RECOVERABLE_EXTERNAL_EXISTS =>
        model_dbsec.ExternalWrapperState.recoverableExternalExists,
      _ => model_dbsec.ExternalWrapperState.unknown,
    };
  }

  static model_dbsec.EncryptionMigrationDirection _migrationDirectionToModel(
    dbsecpb.EncryptionMigrationDirection dir,
  ) {
    return switch (dir) {
      dbsecpb.EncryptionMigrationDirection
          .ENCRYPTION_MIGRATION_DIRECTION_ROTATE_DEK =>
        model_dbsec.EncryptionMigrationDirection.rotateDek,
      dbsecpb.EncryptionMigrationDirection
          .ENCRYPTION_MIGRATION_DIRECTION_ROLLBACK =>
        model_dbsec.EncryptionMigrationDirection.rollback,
      _ => model_dbsec.EncryptionMigrationDirection.encrypt,
    };
  }

  static model_server_settings.ServerSettingsUpdateResult
  serverSettingsUpdateResultToModel(
    settingspb.UpdateServerSettingsGroupResponse response,
  ) {
    return model_server_settings.ServerSettingsUpdateResult(
      snapshot: serverSettingsSnapshotToModel(response.snapshot),
      stale: response.stale,
      changed: response.changed,
      appliedLive: response.appliedLive,
      applyMessage: response.applyMessage,
    );
  }

  static model_agent_profile.AgentProfileDocument agentProfileDocumentToModel(
    teampb.AgentProfileDocument doc,
  ) {
    return model_agent_profile.AgentProfileDocument(
      profile: doc.hasProfile() ? agentProfileToModel(doc.profile) : null,
      rawContent: doc.rawContent,
      contentHash: doc.contentHash,
      writable: doc.writable,
      defaultStatus: _agentProfileDefaultStatusToModel(
        decodeClosedEnum(
          message: doc,
          fieldNumber: 5,
          readValue: () => doc.defaultStatus,
          unknownValue: teampb
              .AgentProfileDefaultStatus
              .AGENT_PROFILE_DEFAULT_STATUS_UNSPECIFIED,
        ),
      ),
      shippedDefaultContent: doc.shippedDefaultContent,
    );
  }

  static model_remote_op.RemoteOperation remoteOperationToModel(
    mcppb.McpRemoteOperation operation,
  ) {
    return model_remote_op.RemoteOperation(
      operationId: operation.operationId,
      sessionId: operation.sessionId,
      parentRunId: operation.parentRunId,
      serverId: operation.serverId,
      serverName: operation.serverName,
      toolName: operation.toolName,
      endpointHost: operation.endpointHost,
      state: decodeClosedEnum(
        message: operation,
        fieldNumber: 8,
        unknownValue: 'unknown_outcome',
        readValue: () => remoteOperationStateToString(operation.state),
      ),
      cancelState: decodeClosedEnum(
        message: operation,
        fieldNumber: 9,
        unknownValue: 'uncertain',
        readValue: () =>
            remoteOperationCancelStateToString(operation.cancelState),
      ),
      cancelReceiptSummary: operation.cancelReceiptSummary,
      summary: operation.summary,
      statusMessage: operation.statusMessage,
      resultIsError: operation.resultIsError,
      errorCode: operation.errorCode,
      joined: operation.joined,
      continuationRunId: operation.continuationRunId,
      createdAt: operation.createdAt,
      updatedAt: operation.updatedAt,
      deadlineAt: operation.deadlineAt,
      finishedAt: operation.finishedAt,
      pendingElicitationId: operation.pendingElicitationId,
    );
  }

  static String remoteOperationStateToString(
    mcppb.McpRemoteOperationState state,
  ) {
    switch (state) {
      case mcppb.McpRemoteOperationState.MCP_REMOTE_OPERATION_STATE_PENDING:
        return 'pending';
      case mcppb.McpRemoteOperationState.MCP_REMOTE_OPERATION_STATE_WORKING:
        return 'working';
      case mcppb
          .McpRemoteOperationState
          .MCP_REMOTE_OPERATION_STATE_WAITING_INPUT:
        return 'waiting_input';
      case mcppb
          .McpRemoteOperationState
          .MCP_REMOTE_OPERATION_STATE_CANCEL_REQUESTED:
        return 'cancel_requested';
      case mcppb.McpRemoteOperationState.MCP_REMOTE_OPERATION_STATE_COMPLETED:
        return 'completed';
      case mcppb.McpRemoteOperationState.MCP_REMOTE_OPERATION_STATE_FAILED:
        return 'failed';
      case mcppb.McpRemoteOperationState.MCP_REMOTE_OPERATION_STATE_CANCELLED:
        return 'cancelled';
      case mcppb
          .McpRemoteOperationState
          .MCP_REMOTE_OPERATION_STATE_UNKNOWN_OUTCOME:
      case mcppb.McpRemoteOperationState.MCP_REMOTE_OPERATION_STATE_UNSPECIFIED:
      default:
        return 'unknown_outcome';
    }
  }

  static String remoteOperationCancelStateToString(
    mcppb.McpRemoteOperationCancelState state,
  ) {
    switch (state) {
      case mcppb
          .McpRemoteOperationCancelState
          .MCP_REMOTE_OPERATION_CANCEL_STATE_NONE:
      case mcppb
          .McpRemoteOperationCancelState
          .MCP_REMOTE_OPERATION_CANCEL_STATE_UNSPECIFIED:
        return 'none';
      case mcppb
          .McpRemoteOperationCancelState
          .MCP_REMOTE_OPERATION_CANCEL_STATE_REQUESTED:
        return 'requested';
      case mcppb
          .McpRemoteOperationCancelState
          .MCP_REMOTE_OPERATION_CANCEL_STATE_ACKNOWLEDGED:
        return 'acknowledged';
      case mcppb
          .McpRemoteOperationCancelState
          .MCP_REMOTE_OPERATION_CANCEL_STATE_CONFIRMED:
        return 'confirmed';
      case mcppb
          .McpRemoteOperationCancelState
          .MCP_REMOTE_OPERATION_CANCEL_STATE_REVOKED:
        return 'revoked';
      case mcppb
          .McpRemoteOperationCancelState
          .MCP_REMOTE_OPERATION_CANCEL_STATE_UNCERTAIN:
      default:
        return 'uncertain';
    }
  }

  static model_delegation.Delegation delegationToModel(
    teampb.Delegation delegation,
  ) {
    return model_delegation.Delegation(
      delegationId: delegation.delegationId,
      parentRunId: delegation.parentRunId,
      rootRunId: delegation.rootRunId,
      childSessionId: delegation.childSessionId,
      childRunId: delegation.childRunId,
      activeRunId: delegation.activeRunId,
      displayName: delegation.displayName,
      emoji: delegation.emoji,
      askedByDelegationId: delegation.askedByDelegationId,
      askedByProfileId: delegation.askedByProfileId,
      askedByDisplayName: delegation.askedByDisplayName,
      askedByEmoji: delegation.askedByEmoji,
      depth: delegation.depth > 0 ? delegation.depth : 1,
      task: delegation.task,
      state: delegation.state,
      approvalId: delegation.approvalId,
      errorCode: delegation.errorCode,
      summary: delegation.summary,
      continuationRunId: delegation.continuationRunId,
      egressTools: List.unmodifiable(delegation.egressTools),
      egressConsent: delegation.egressConsent,
      egressRequired: delegation.egressRequired,
      externalAgentId: delegation.externalAgentId,
      externalAgentName: delegation.externalAgentName,
      externalAgentEndpointHost: delegation.externalAgentEndpointHost,
      model: delegation.model,
      selectedTools: List.unmodifiable(delegation.selectedTools),
      handoffFiles: List.unmodifiable(delegation.handoffFiles),
      handoffState: delegation.handoffState,
      returnArtifacts: List.unmodifiable(delegation.returnArtifacts),
      traceId: delegation.traceId,
      stepSummary: delegation.stepSummary,
      toolCallCount: delegation.toolCallCount,
    );
  }

  static model_agent_profile.AgentProfile agentProfileToModel(
    teampb.AgentProfile profile,
  ) {
    return model_agent_profile.AgentProfile(
      profileId: profile.profileId,
      name: profile.name,
      emoji: profile.emoji,
      description: profile.description,
      version: profile.version,
      model: profile.model,
      resolvedModel: profile.resolvedModel,
      tools: List.unmodifiable(profile.tools),
      skills: List.unmodifiable(profile.skills),
      memory: _agentProfileMemoryToModel(
        decodeClosedEnum(
          message: profile,
          fieldNumber: 10,
          readValue: () => profile.memory,
          unknownValue: teampb
              .AgentProfileMemoryAccess
              .AGENT_PROFILE_MEMORY_ACCESS_UNSPECIFIED,
        ),
      ),
      requires: List.unmodifiable(profile.requires),
      maxToolCalls: profile.maxToolCalls,
      effectiveMaxToolCalls: profile.effectiveMaxToolCalls,
      workerMaxToolCalls: profile.workerMaxToolCalls,
      maxToolIterations: profile.maxToolIterations,
      effectiveMaxToolIterations: profile.effectiveMaxToolIterations,
      workerMaxToolIterations: profile.workerMaxToolIterations,
      revision: profile.revision,
      enabled: profile.enabled,
      grantedRevision: profile.grantedRevision,
      state: _agentProfileStateToModel(
        decodeClosedEnum(
          message: profile,
          fieldNumber: 16,
          readValue: () => profile.state,
          unknownValue:
              teampb.AgentProfileState.AGENT_PROFILE_STATE_UNSPECIFIED,
        ),
      ),
      resolvedTools: List.unmodifiable(profile.resolvedTools),
      consentTools: List.unmodifiable(profile.consentTools),
      unavailableReasons: List.unmodifiable(profile.unavailableReasons),
      excludedTools: List.unmodifiable(
        profile.excludedTools.map(
          (exclusion) => model_agent_profile.AgentProfileToolExclusion(
            tool: exclusion.tool,
            reason: exclusion.reason,
          ),
        ),
      ),
      parseError: profile.parseError,
      externalAgent: profile.externalAgent,
      resolvedExternalAgentId: profile.resolvedExternalAgentId,
      resolvedExternalAgentName: profile.resolvedExternalAgentName,
      resolvedExternalAgentEndpointHost:
          profile.resolvedExternalAgentEndpointHost,
      contentHash: profile.contentHash,
      defaultStatus: _agentProfileDefaultStatusToModel(
        decodeClosedEnum(
          message: profile,
          fieldNumber: 32,
          readValue: () => profile.defaultStatus,
          unknownValue: teampb
              .AgentProfileDefaultStatus
              .AGENT_PROFILE_DEFAULT_STATUS_UNSPECIFIED,
        ),
      ),
    );
  }

  static model_egress.A2aPeerEgressDestination a2aPeerEgressDestinationToModel(
    commonpb.A2aPeerEgressDestination destination,
  ) {
    return model_egress.A2aPeerEgressDestination(
      peerId: destination.peerId,
      peerName: destination.peerName,
      displayName: destination.displayName,
      endpoint: destination.endpoint,
      endpointHost: destination.endpointHost,
      toolName: destination.toolName,
    );
  }

  static model_a2a.A2aAuthScheme a2aAuthSchemeToModel(
    a2apb.A2aAuthScheme scheme,
  ) {
    switch (scheme) {
      case a2apb.A2aAuthScheme.A2A_AUTH_SCHEME_NONE:
        return model_a2a.A2aAuthScheme.none;
      case a2apb.A2aAuthScheme.A2A_AUTH_SCHEME_BEARER:
        return model_a2a.A2aAuthScheme.bearer;
      case a2apb.A2aAuthScheme.A2A_AUTH_SCHEME_API_KEY:
        return model_a2a.A2aAuthScheme.apiKey;
      default:
        return model_a2a.A2aAuthScheme.unknown;
    }
  }

  static a2apb.A2aAuthScheme a2aAuthSchemeToProto(
    model_a2a.A2aAuthScheme scheme,
  ) {
    switch (scheme) {
      case model_a2a.A2aAuthScheme.none:
        return a2apb.A2aAuthScheme.A2A_AUTH_SCHEME_NONE;
      case model_a2a.A2aAuthScheme.bearer:
        return a2apb.A2aAuthScheme.A2A_AUTH_SCHEME_BEARER;
      case model_a2a.A2aAuthScheme.apiKey:
        return a2apb.A2aAuthScheme.A2A_AUTH_SCHEME_API_KEY;
      case model_a2a.A2aAuthScheme.unknown:
        return a2apb.A2aAuthScheme.A2A_AUTH_SCHEME_UNSPECIFIED;
    }
  }

  static model_a2a.A2aPeerLiveness a2aPeerLivenessToModel(
    a2apb.A2aPeerLiveness liveness,
  ) {
    switch (liveness) {
      case a2apb.A2aPeerLiveness.A2A_PEER_LIVENESS_UP:
        return model_a2a.A2aPeerLiveness.up;
      case a2apb.A2aPeerLiveness.A2A_PEER_LIVENESS_DOWN:
        return model_a2a.A2aPeerLiveness.down;
      case a2apb.A2aPeerLiveness.A2A_PEER_LIVENESS_UNKNOWN:
      default:
        return model_a2a.A2aPeerLiveness.unknown;
    }
  }

  static model_a2a.A2aPeerSkill a2aPeerSkillToModel(a2apb.A2aPeerSkill skill) {
    return model_a2a.A2aPeerSkill(
      id: skill.id,
      name: skill.name,
      description: skill.description,
      tags: List.unmodifiable(skill.tags),
    );
  }

  static model_a2a.A2aPeer a2aPeerToModel(a2apb.A2aPeer peer) {
    return model_a2a.A2aPeer(
      peerId: peer.peerId,
      name: peer.name,
      displayName: peer.displayName,
      baseUrl: peer.baseUrl,
      interfaceUrl: peer.interfaceUrl,
      endpointHost: peer.endpointHost,
      description: peer.description,
      version: peer.version,
      protocolVersion: peer.protocolVersion,
      cardSha256: peer.cardSha256,
      skills: List.unmodifiable(peer.skills.map(a2aPeerSkillToModel)),
      authScheme: a2aAuthSchemeToModel(
        decodeClosedEnum(
          message: peer,
          fieldNumber: 12,
          readValue: () => peer.authScheme,
          unknownValue: a2apb.A2aAuthScheme.A2A_AUTH_SCHEME_UNSPECIFIED,
        ),
      ),
      authHeader: peer.authHeader,
      credentialHint: peer.credentialHint,
      credentialUnreadable: peer.credentialUnreadable,
      enabled: peer.enabled,
      liveness: a2aPeerLivenessToModel(
        decodeClosedEnum(
          message: peer,
          fieldNumber: 17,
          readValue: () => peer.liveness,
          unknownValue: a2apb.A2aPeerLiveness.A2A_PEER_LIVENESS_UNSPECIFIED,
        ),
      ),
      statusMessage: peer.statusMessage,
      toolName: peer.toolName,
      toolPolicy: toolPolicyToModel(
        decodeClosedEnum(
          message: peer,
          fieldNumber: 20,
          readValue: () => peer.toolPolicy,
          unknownValue: commonpb.ToolPolicy.TOOL_POLICY_UNSPECIFIED,
        ),
      ),
      lastCheckedAt: peer.hasLastCheckedAt()
          ? _timestampToDateTime(peer.lastCheckedAt)
          : null,
      createdAt: peer.hasCreatedAt()
          ? _timestampToDateTime(peer.createdAt)
          : null,
      updatedAt: peer.hasUpdatedAt()
          ? _timestampToDateTime(peer.updatedAt)
          : null,
    );
  }

  static model_a2a.A2aPeersCatalog a2aPeersCatalogToModel(
    a2apb.ListA2aPeersResponse response,
  ) {
    return model_a2a.A2aPeersCatalog(
      peers: List.unmodifiable(response.peers.map(a2aPeerToModel)),
      credentialStorageConfigured: response.credentialStorageConfigured,
      storageUnconfiguredReason: response.storageUnconfiguredReason,
    );
  }

  // ---------------------------------------------------------------------
  // Inbound MCP clients & MCP Events subscriptions (MCPX-001)
  // ---------------------------------------------------------------------

  static model_inbound_mcp.InboundMcpScope inboundMcpScopeToModel(
    inboundmcppb.InboundMcpScope scope,
  ) {
    switch (scope) {
      case inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_MEMORY_READ:
        return model_inbound_mcp.InboundMcpScope.memoryRead;
      case inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_MEMORY_PROPOSE:
        return model_inbound_mcp.InboundMcpScope.memoryPropose;
      case inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_TASKS_SUBMIT:
        return model_inbound_mcp.InboundMcpScope.tasksSubmit;
      case inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_TASKS_READ:
        return model_inbound_mcp.InboundMcpScope.tasksRead;
      case inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE:
        return model_inbound_mcp.InboundMcpScope.eventsSubscribe;
      case inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_TEAM_READ:
        return model_inbound_mcp.InboundMcpScope.teamRead;
      case inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_TEAM_DELEGATE:
        return model_inbound_mcp.InboundMcpScope.teamDelegate;
      case inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_MEMORY_TRACES_READ:
        return model_inbound_mcp.InboundMcpScope.memoryTracesRead;
      case inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_UNSPECIFIED:
      default:
        return model_inbound_mcp.InboundMcpScope.unknown;
    }
  }

  static inboundmcppb.InboundMcpScope inboundMcpScopeToProto(
    model_inbound_mcp.InboundMcpScope scope,
  ) {
    switch (scope) {
      case model_inbound_mcp.InboundMcpScope.memoryRead:
        return inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_MEMORY_READ;
      case model_inbound_mcp.InboundMcpScope.memoryPropose:
        return inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_MEMORY_PROPOSE;
      case model_inbound_mcp.InboundMcpScope.tasksSubmit:
        return inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_TASKS_SUBMIT;
      case model_inbound_mcp.InboundMcpScope.tasksRead:
        return inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_TASKS_READ;
      case model_inbound_mcp.InboundMcpScope.eventsSubscribe:
        return inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_EVENTS_SUBSCRIBE;
      case model_inbound_mcp.InboundMcpScope.teamRead:
        return inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_TEAM_READ;
      case model_inbound_mcp.InboundMcpScope.teamDelegate:
        return inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_TEAM_DELEGATE;
      case model_inbound_mcp.InboundMcpScope.memoryTracesRead:
        return inboundmcppb
            .InboundMcpScope
            .INBOUND_MCP_SCOPE_MEMORY_TRACES_READ;
      case model_inbound_mcp.InboundMcpScope.unknown:
        return inboundmcppb.InboundMcpScope.INBOUND_MCP_SCOPE_UNSPECIFIED;
    }
  }

  static model_inbound_mcp.InboundMcpClientStatus
  inboundMcpClientStatusToModel(inboundmcppb.InboundMcpClientStatus status) {
    switch (status) {
      case inboundmcppb.InboundMcpClientStatus.INBOUND_MCP_CLIENT_STATUS_ACTIVE:
        return model_inbound_mcp.InboundMcpClientStatus.active;
      case inboundmcppb
          .InboundMcpClientStatus
          .INBOUND_MCP_CLIENT_STATUS_REVOKED:
        return model_inbound_mcp.InboundMcpClientStatus.revoked;
      case inboundmcppb
          .InboundMcpClientStatus
          .INBOUND_MCP_CLIENT_STATUS_UNSPECIFIED:
      default:
        return model_inbound_mcp.InboundMcpClientStatus.unknown;
    }
  }

  static model_inbound_mcp.InboundMcpSubscriptionStatus
  inboundMcpSubscriptionStatusToModel(
    inboundmcppb.InboundMcpSubscriptionStatus status,
  ) {
    switch (status) {
      case inboundmcppb
          .InboundMcpSubscriptionStatus
          .INBOUND_MCP_SUBSCRIPTION_STATUS_ACTIVE:
        return model_inbound_mcp.InboundMcpSubscriptionStatus.active;
      case inboundmcppb
          .InboundMcpSubscriptionStatus
          .INBOUND_MCP_SUBSCRIPTION_STATUS_REVOKED:
        return model_inbound_mcp.InboundMcpSubscriptionStatus.revoked;
      case inboundmcppb
          .InboundMcpSubscriptionStatus
          .INBOUND_MCP_SUBSCRIPTION_STATUS_UNSPECIFIED:
      default:
        return model_inbound_mcp.InboundMcpSubscriptionStatus.unknown;
    }
  }

  static model_inbound_mcp.InboundMcpAuthMode inboundMcpAuthModeToModel(
    inboundmcppb.InboundMcpAuthMode mode,
  ) {
    switch (mode) {
      case inboundmcppb.InboundMcpAuthMode.INBOUND_MCP_AUTH_MODE_BEARER:
        return model_inbound_mcp.InboundMcpAuthMode.bearer;
      case inboundmcppb.InboundMcpAuthMode.INBOUND_MCP_AUTH_MODE_OAUTH_PUBLIC:
        return model_inbound_mcp.InboundMcpAuthMode.oauthPublic;
      case inboundmcppb
          .InboundMcpAuthMode
          .INBOUND_MCP_AUTH_MODE_OAUTH_CONFIDENTIAL:
        return model_inbound_mcp.InboundMcpAuthMode.oauthConfidential;
      case inboundmcppb.InboundMcpAuthMode.INBOUND_MCP_AUTH_MODE_UNSPECIFIED:
      default:
        return model_inbound_mcp.InboundMcpAuthMode.unknown;
    }
  }

  static model_inbound_mcp.InboundMcpOAuthRequestStatus
  inboundMcpOAuthRequestStatusToModel(
    inboundmcppb.InboundMcpOAuthRequestStatus status,
  ) {
    switch (status) {
      case inboundmcppb
          .InboundMcpOAuthRequestStatus
          .INBOUND_MCP_OAUTH_REQUEST_STATUS_PENDING:
        return model_inbound_mcp.InboundMcpOAuthRequestStatus.pending;
      case inboundmcppb
          .InboundMcpOAuthRequestStatus
          .INBOUND_MCP_OAUTH_REQUEST_STATUS_APPROVED:
        return model_inbound_mcp.InboundMcpOAuthRequestStatus.approved;
      case inboundmcppb
          .InboundMcpOAuthRequestStatus
          .INBOUND_MCP_OAUTH_REQUEST_STATUS_DENIED:
        return model_inbound_mcp.InboundMcpOAuthRequestStatus.denied;
      case inboundmcppb
          .InboundMcpOAuthRequestStatus
          .INBOUND_MCP_OAUTH_REQUEST_STATUS_EXPIRED:
        return model_inbound_mcp.InboundMcpOAuthRequestStatus.expired;
      case inboundmcppb
          .InboundMcpOAuthRequestStatus
          .INBOUND_MCP_OAUTH_REQUEST_STATUS_UNSPECIFIED:
      default:
        return model_inbound_mcp.InboundMcpOAuthRequestStatus.unknown;
    }
  }

  static List<model_inbound_mcp.InboundMcpScope> _decodeInboundMcpScopes(
    List<inboundmcppb.InboundMcpScope> rawScopes,
    pb.GeneratedMessage message,
    int fieldNumber,
  ) {
    final scopes = <model_inbound_mcp.InboundMcpScope>[
      for (final raw in rawScopes) inboundMcpScopeToModel(raw),
    ];
    final unknownScopes = message.unknownFields.getField(fieldNumber);
    if (unknownScopes != null &&
        (unknownScopes.varints.isNotEmpty ||
            unknownScopes.lengthDelimited.isNotEmpty) &&
        !scopes.contains(model_inbound_mcp.InboundMcpScope.unknown)) {
      scopes.add(model_inbound_mcp.InboundMcpScope.unknown);
    }
    return scopes;
  }

  static model_inbound_mcp.InboundMcpClient inboundMcpClientToModel(
    inboundmcppb.InboundMcpClient client,
  ) {
    final scopes = _decodeInboundMcpScopes(client.scopes, client, 4);
    return model_inbound_mcp.InboundMcpClient(
      clientId: client.clientId,
      name: client.name,
      tokenHint: client.tokenHint,
      scopes: scopes,
      allowedSessionIds: client.allowedSessionIds,
      status: inboundMcpClientStatusToModel(
        decodeClosedEnum(
          message: client,
          fieldNumber: 6,
          readValue: () => client.status,
          unknownValue: inboundmcppb
              .InboundMcpClientStatus
              .INBOUND_MCP_CLIENT_STATUS_UNSPECIFIED,
        ),
      ),
      createdAt: client.hasCreatedAt()
          ? _validatedTimestamp(client.createdAt)
          : null,
      updatedAt: client.hasUpdatedAt()
          ? _validatedTimestamp(client.updatedAt)
          : null,
      revokedAt: client.hasRevokedAt()
          ? _validatedTimestamp(client.revokedAt)
          : null,
      lastUsedAt: client.hasLastUsedAt()
          ? _validatedTimestamp(client.lastUsedAt)
          : null,
      activeSubscriptionCount: client.activeSubscriptionCount,
      authMode: inboundMcpAuthModeToModel(
        decodeClosedEnum(
          message: client,
          fieldNumber: 12,
          readValue: () => client.authMode,
          unknownValue:
              inboundmcppb.InboundMcpAuthMode.INBOUND_MCP_AUTH_MODE_UNSPECIFIED,
        ),
      ),
      redirectUris: client.redirectUris,
      egressGranted: client.egressGranted,
      maxResponseBytes: client.maxResponseBytes,
      allowedTools: client.allowedTools,
      hostProfile: client.hostProfile,
    );
  }

  static model_inbound_mcp.InboundMcpOAuthRequest inboundMcpOAuthRequestToModel(
    inboundmcppb.InboundMcpOAuthRequest request,
  ) {
    return model_inbound_mcp.InboundMcpOAuthRequest(
      requestId: request.requestId,
      clientId: request.clientId,
      clientName: request.clientName,
      redirectUri: request.redirectUri,
      requestedScopes: _decodeInboundMcpScopes(
        request.requestedScopes,
        request,
        5,
      ),
      approvedScopes: _decodeInboundMcpScopes(
        request.approvedScopes,
        request,
        6,
      ),
      resource: request.resource,
      status: inboundMcpOAuthRequestStatusToModel(
        decodeClosedEnum(
          message: request,
          fieldNumber: 8,
          readValue: () => request.status,
          unknownValue: inboundmcppb
              .InboundMcpOAuthRequestStatus
              .INBOUND_MCP_OAUTH_REQUEST_STATUS_UNSPECIFIED,
        ),
      ),
      expiresAt: request.hasExpiresAt()
          ? _validatedTimestamp(request.expiresAt)
          : null,
      decidedAt: request.hasDecidedAt()
          ? _validatedTimestamp(request.decidedAt)
          : null,
      createdAt: request.hasCreatedAt()
          ? _validatedTimestamp(request.createdAt)
          : null,
    );
  }

  static model_inbound_mcp.InboundMcpOAuthApprovalResult
  inboundMcpOAuthApprovalResultToModel(
    inboundmcppb.ApproveInboundMcpOAuthRequestResponse response,
  ) {
    return model_inbound_mcp.InboundMcpOAuthApprovalResult(
      request: inboundMcpOAuthRequestToModel(response.request),
      authorizationCode: response.authorizationCode,
      callbackUrl: response.callbackUrl,
    );
  }

  static model_inbound_mcp.InboundMcpClientSecret
  inboundMcpClientSecretFromCreate(
    inboundmcppb.CreateInboundMcpClientResponse response,
  ) {
    return model_inbound_mcp.InboundMcpClientSecret(
      client: inboundMcpClientToModel(response.client),
      bearerToken: response.bearerToken,
    );
  }

  static model_inbound_mcp.InboundMcpClientSecret
  inboundMcpClientSecretFromRotate(
    inboundmcppb.RotateInboundMcpClientTokenResponse response,
  ) {
    return model_inbound_mcp.InboundMcpClientSecret(
      client: inboundMcpClientToModel(response.client),
      bearerToken: response.bearerToken,
    );
  }

  static model_inbound_mcp.InboundMcpEventSubscription
  inboundMcpEventSubscriptionToModel(
    inboundmcppb.InboundMcpEventSubscription sub,
  ) {
    return model_inbound_mcp.InboundMcpEventSubscription(
      subscriptionId: sub.subscriptionId,
      clientId: sub.clientId,
      eventName: sub.eventName,
      callbackUrl: sub.callbackUrl,
      status: inboundMcpSubscriptionStatusToModel(
        decodeClosedEnum(
          message: sub,
          fieldNumber: 5,
          readValue: () => sub.status,
          unknownValue: inboundmcppb
              .InboundMcpSubscriptionStatus
              .INBOUND_MCP_SUBSCRIPTION_STATUS_UNSPECIFIED,
        ),
      ),
      expiresAt: sub.hasExpiresAt() ? _validatedTimestamp(sub.expiresAt) : null,
      createdAt: sub.hasCreatedAt() ? _validatedTimestamp(sub.createdAt) : null,
      updatedAt: sub.hasUpdatedAt() ? _validatedTimestamp(sub.updatedAt) : null,
    );
  }

  // ---------------------------------------------------------------------
  // Inbound A2A v1.0 peers (A2A-002)
  // ---------------------------------------------------------------------

  static model_inbound_a2a.InboundA2aScope inboundA2aScopeToModel(
    inbounda2apb.InboundA2aScope scope,
  ) {
    switch (scope) {
      case inbounda2apb.InboundA2aScope.INBOUND_A2A_SCOPE_CARD_READ:
        return model_inbound_a2a.InboundA2aScope.cardRead;
      case inbounda2apb.InboundA2aScope.INBOUND_A2A_SCOPE_TASKS_SUBMIT:
        return model_inbound_a2a.InboundA2aScope.tasksSubmit;
      case inbounda2apb.InboundA2aScope.INBOUND_A2A_SCOPE_TASKS_READ:
        return model_inbound_a2a.InboundA2aScope.tasksRead;
      case inbounda2apb.InboundA2aScope.INBOUND_A2A_SCOPE_TASKS_CANCEL:
        return model_inbound_a2a.InboundA2aScope.tasksCancel;
      case inbounda2apb.InboundA2aScope.INBOUND_A2A_SCOPE_UNSPECIFIED:
      default:
        return model_inbound_a2a.InboundA2aScope.unknown;
    }
  }

  static inbounda2apb.InboundA2aScope inboundA2aScopeToProto(
    model_inbound_a2a.InboundA2aScope scope,
  ) {
    switch (scope) {
      case model_inbound_a2a.InboundA2aScope.cardRead:
        return inbounda2apb.InboundA2aScope.INBOUND_A2A_SCOPE_CARD_READ;
      case model_inbound_a2a.InboundA2aScope.tasksSubmit:
        return inbounda2apb.InboundA2aScope.INBOUND_A2A_SCOPE_TASKS_SUBMIT;
      case model_inbound_a2a.InboundA2aScope.tasksRead:
        return inbounda2apb.InboundA2aScope.INBOUND_A2A_SCOPE_TASKS_READ;
      case model_inbound_a2a.InboundA2aScope.tasksCancel:
        return inbounda2apb.InboundA2aScope.INBOUND_A2A_SCOPE_TASKS_CANCEL;
      case model_inbound_a2a.InboundA2aScope.unknown:
        return inbounda2apb.InboundA2aScope.INBOUND_A2A_SCOPE_UNSPECIFIED;
    }
  }

  static model_inbound_a2a.InboundA2aPeerStatus inboundA2aPeerStatusToModel(
    inbounda2apb.InboundA2aPeerStatus status,
  ) {
    switch (status) {
      case inbounda2apb.InboundA2aPeerStatus.INBOUND_A2A_PEER_STATUS_ACTIVE:
        return model_inbound_a2a.InboundA2aPeerStatus.active;
      case inbounda2apb.InboundA2aPeerStatus.INBOUND_A2A_PEER_STATUS_REVOKED:
        return model_inbound_a2a.InboundA2aPeerStatus.revoked;
      case inbounda2apb.InboundA2aPeerStatus.INBOUND_A2A_PEER_STATUS_UNSPECIFIED:
      default:
        return model_inbound_a2a.InboundA2aPeerStatus.unknown;
    }
  }

  static model_inbound_a2a.InboundA2aPeer inboundA2aPeerToModel(
    inbounda2apb.InboundA2aPeer peer,
  ) {
    final scopes = <model_inbound_a2a.InboundA2aScope>[
      for (final raw in peer.scopes) inboundA2aScopeToModel(raw),
    ];
    final unknownScopes = peer.unknownFields.getField(4);
    if (unknownScopes != null &&
        (unknownScopes.varints.isNotEmpty ||
            unknownScopes.lengthDelimited.isNotEmpty) &&
        !scopes.contains(model_inbound_a2a.InboundA2aScope.unknown)) {
      scopes.add(model_inbound_a2a.InboundA2aScope.unknown);
    }
    return model_inbound_a2a.InboundA2aPeer(
      peerId: peer.peerId,
      name: peer.name,
      tokenHint: peer.tokenHint,
      scopes: scopes,
      allowedSessionIds: peer.allowedSessionIds,
      allowedTools: peer.allowedTools,
      allowedSkills: peer.allowedSkills,
      maxRequestsPerMinute: peer.maxRequestsPerMinute,
      maxResponseBytes: peer.maxResponseBytes,
      status: inboundA2aPeerStatusToModel(
        decodeClosedEnum(
          message: peer,
          fieldNumber: 10,
          readValue: () => peer.status,
          unknownValue: inbounda2apb
              .InboundA2aPeerStatus
              .INBOUND_A2A_PEER_STATUS_UNSPECIFIED,
        ),
      ),
      createdAt: peer.hasCreatedAt()
          ? _validatedTimestamp(peer.createdAt)
          : null,
      updatedAt: peer.hasUpdatedAt()
          ? _validatedTimestamp(peer.updatedAt)
          : null,
      revokedAt: peer.hasRevokedAt()
          ? _validatedTimestamp(peer.revokedAt)
          : null,
      lastUsedAt: peer.hasLastUsedAt()
          ? _validatedTimestamp(peer.lastUsedAt)
          : null,
    );
  }

  static model_inbound_a2a.InboundA2aPeerSecret
  inboundA2aPeerSecretFromCreate(
    inbounda2apb.CreateInboundA2aPeerResponse response,
  ) {
    return model_inbound_a2a.InboundA2aPeerSecret(
      peer: inboundA2aPeerToModel(response.peer),
      bearerToken: response.bearerToken,
    );
  }

  static model_inbound_a2a.InboundA2aPeerSecret
  inboundA2aPeerSecretFromRotate(
    inbounda2apb.RotateInboundA2aPeerTokenResponse response,
  ) {
    return model_inbound_a2a.InboundA2aPeerSecret(
      peer: inboundA2aPeerToModel(response.peer),
      bearerToken: response.bearerToken,
    );
  }

  // ---------------------------------------------------------------------
  // Channel Gateway bindings & durable delivery ledger (CHN-000..CHN-002)
  // ---------------------------------------------------------------------

  static model_channel.ChannelPlatform channelPlatformToModel(
    channelpb.ChannelPlatform platform,
  ) {
    switch (platform) {
      case channelpb.ChannelPlatform.CHANNEL_PLATFORM_SLACK:
        return model_channel.ChannelPlatform.slack;
      case channelpb.ChannelPlatform.CHANNEL_PLATFORM_TELEGRAM:
        return model_channel.ChannelPlatform.telegram;
      case channelpb.ChannelPlatform.CHANNEL_PLATFORM_WHATSAPP:
        return model_channel.ChannelPlatform.whatsapp;
      case channelpb.ChannelPlatform.CHANNEL_PLATFORM_TEAMS:
        return model_channel.ChannelPlatform.teams;
      case channelpb.ChannelPlatform.CHANNEL_PLATFORM_UNSPECIFIED:
      default:
        return model_channel.ChannelPlatform.unknown;
    }
  }

  static channelpb.ChannelPlatform channelPlatformToProto(
    model_channel.ChannelPlatform platform,
  ) {
    switch (platform) {
      case model_channel.ChannelPlatform.slack:
        return channelpb.ChannelPlatform.CHANNEL_PLATFORM_SLACK;
      case model_channel.ChannelPlatform.telegram:
        return channelpb.ChannelPlatform.CHANNEL_PLATFORM_TELEGRAM;
      case model_channel.ChannelPlatform.whatsapp:
        return channelpb.ChannelPlatform.CHANNEL_PLATFORM_WHATSAPP;
      case model_channel.ChannelPlatform.teams:
        return channelpb.ChannelPlatform.CHANNEL_PLATFORM_TEAMS;
      case model_channel.ChannelPlatform.unknown:
        return channelpb.ChannelPlatform.CHANNEL_PLATFORM_UNSPECIFIED;
    }
  }

  static model_channel.ChannelBindingStatus channelBindingStatusToModel(
    channelpb.ChannelBindingStatus status,
  ) {
    switch (status) {
      case channelpb.ChannelBindingStatus.CHANNEL_BINDING_STATUS_ACTIVE:
        return model_channel.ChannelBindingStatus.active;
      case channelpb.ChannelBindingStatus.CHANNEL_BINDING_STATUS_REVOKED:
        return model_channel.ChannelBindingStatus.revoked;
      case channelpb.ChannelBindingStatus.CHANNEL_BINDING_STATUS_UNSPECIFIED:
      default:
        return model_channel.ChannelBindingStatus.unknown;
    }
  }

  static model_channel.ChannelDeliveryReason channelDeliveryReasonToModel(
    channelpb.ChannelDeliveryReason reason,
  ) {
    switch (reason) {
      case channelpb.ChannelDeliveryReason.CHANNEL_DELIVERY_REASON_TURN_REPLY:
        return model_channel.ChannelDeliveryReason.turnReply;
      case channelpb
          .ChannelDeliveryReason
          .CHANNEL_DELIVERY_REASON_USABLE_RESULT:
        return model_channel.ChannelDeliveryReason.usableResult;
      case channelpb
          .ChannelDeliveryReason
          .CHANNEL_DELIVERY_REASON_ACTIONABLE_OBLIGATION:
        return model_channel.ChannelDeliveryReason.actionableObligation;
      case channelpb
          .ChannelDeliveryReason
          .CHANNEL_DELIVERY_REASON_DUE_REMINDER:
        return model_channel.ChannelDeliveryReason.dueReminder;
      case channelpb
          .ChannelDeliveryReason
          .CHANNEL_DELIVERY_REASON_REQUESTED_STATUS:
        return model_channel.ChannelDeliveryReason.requestedStatus;
      case channelpb.ChannelDeliveryReason.CHANNEL_DELIVERY_REASON_UNSPECIFIED:
      default:
        return model_channel.ChannelDeliveryReason.unknown;
    }
  }

  static model_channel.ChannelDeliveryStatus channelDeliveryStatusToModel(
    channelpb.ChannelDeliveryStatus status,
  ) {
    switch (status) {
      case channelpb.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_QUEUED:
        return model_channel.ChannelDeliveryStatus.queued;
      case channelpb.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_IN_FLIGHT:
        return model_channel.ChannelDeliveryStatus.inFlight;
      case channelpb.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_SENT:
        return model_channel.ChannelDeliveryStatus.sent;
      case channelpb.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_DEFERRED:
        return model_channel.ChannelDeliveryStatus.deferred;
      case channelpb.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_DROPPED:
        return model_channel.ChannelDeliveryStatus.dropped;
      case channelpb.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_GONE:
        return model_channel.ChannelDeliveryStatus.gone;
      case channelpb.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_UNCERTAIN:
        return model_channel.ChannelDeliveryStatus.uncertain;
      case channelpb.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_EXPIRED:
        return model_channel.ChannelDeliveryStatus.expired;
      case channelpb.ChannelDeliveryStatus.CHANNEL_DELIVERY_STATUS_UNSPECIFIED:
      default:
        return model_channel.ChannelDeliveryStatus.unknown;
    }
  }

  static model_channel.ChannelBinding channelBindingToModel(
    channelpb.ChannelBinding binding,
  ) {
    return model_channel.ChannelBinding(
      bindingId: binding.bindingId,
      platform: channelPlatformToModel(
        decodeClosedEnum(
          message: binding,
          fieldNumber: 2,
          readValue: () => binding.platform,
          unknownValue: channelpb.ChannelPlatform.CHANNEL_PLATFORM_UNSPECIFIED,
        ),
      ),
      displayName: binding.displayName,
      workspaceId: binding.workspaceId,
      ownerUserId: binding.ownerUserId,
      dmChannelId: binding.dmChannelId,
      sessionId: binding.sessionId,
      appTokenHint: binding.appTokenHint,
      botTokenHint: binding.botTokenHint,
      signingSecretHint: binding.signingSecretHint,
      status: channelBindingStatusToModel(
        decodeClosedEnum(
          message: binding,
          fieldNumber: 11,
          readValue: () => binding.status,
          unknownValue: channelpb
              .ChannelBindingStatus
              .CHANNEL_BINDING_STATUS_UNSPECIFIED,
        ),
      ),
      allowPointerFallback: binding.allowPointerFallback,
      credentialsUnreadable: binding.credentialsUnreadable,
      consentGrantedAt: binding.hasConsentGrantedAt()
          ? _validatedTimestamp(binding.consentGrantedAt)
          : null,
      revokedAt: binding.hasRevokedAt()
          ? _validatedTimestamp(binding.revokedAt)
          : null,
      createdAt: binding.hasCreatedAt()
          ? _validatedTimestamp(binding.createdAt)
          : null,
      updatedAt: binding.hasUpdatedAt()
          ? _validatedTimestamp(binding.updatedAt)
          : null,
    );
  }

  static model_channel.ChannelBindingsCatalog channelBindingsCatalogToModel(
    channelpb.ListChannelBindingsResponse response,
  ) {
    return model_channel.ChannelBindingsCatalog(
      bindings: response.bindings
          .map(channelBindingToModel)
          .toList(growable: false),
      credentialStorageConfigured: response.credentialStorageConfigured,
      storageUnconfiguredReason: response.storageUnconfiguredReason,
    );
  }

  static model_channel.ChannelDelivery channelDeliveryToModel(
    channelpb.ChannelDelivery delivery,
  ) {
    return model_channel.ChannelDelivery(
      deliveryId: delivery.deliveryId,
      bindingId: delivery.bindingId,
      sessionId: delivery.sessionId,
      runId: delivery.runId,
      deliveryKey: delivery.deliveryKey,
      subjectId: delivery.subjectId,
      reason: channelDeliveryReasonToModel(
        decodeClosedEnum(
          message: delivery,
          fieldNumber: 7,
          readValue: () => delivery.reason,
          unknownValue: channelpb
              .ChannelDeliveryReason
              .CHANNEL_DELIVERY_REASON_UNSPECIFIED,
        ),
      ),
      stateVersion: delivery.stateVersion.toInt(),
      generation: delivery.generation.toInt(),
      sequence: delivery.sequence.toInt(),
      status: channelDeliveryStatusToModel(
        decodeClosedEnum(
          message: delivery,
          fieldNumber: 11,
          readValue: () => delivery.status,
          unknownValue: channelpb
              .ChannelDeliveryStatus
              .CHANNEL_DELIVERY_STATUS_UNSPECIFIED,
        ),
      ),
      payloadText: delivery.payloadText,
      isPointerOnly: delivery.isPointerOnly,
      attemptCount: delivery.attemptCount,
      maxAttempts: delivery.maxAttempts,
      platformMessageId: delivery.platformMessageId,
      terminalReasonCode: delivery.terminalReasonCode,
      nextAttemptAt: delivery.hasNextAttemptAt()
          ? _validatedTimestamp(delivery.nextAttemptAt)
          : null,
      lastAttemptAt: delivery.hasLastAttemptAt()
          ? _validatedTimestamp(delivery.lastAttemptAt)
          : null,
      createdAt: delivery.hasCreatedAt()
          ? _validatedTimestamp(delivery.createdAt)
          : null,
      updatedAt: delivery.hasUpdatedAt()
          ? _validatedTimestamp(delivery.updatedAt)
          : null,
      expiresAt: delivery.hasExpiresAt()
          ? _validatedTimestamp(delivery.expiresAt)
          : null,
    );
  }

  // ---------------------------------------------------------------------
  // Outbound Webhooks
  // ---------------------------------------------------------------------

  static model_webhook.WebhookAuthMode webhookAuthModeToModel(
    webhookpb.WebhookAuthMode mode,
  ) {
    switch (mode) {
      case webhookpb.WebhookAuthMode.WEBHOOK_AUTH_MODE_BEARER:
        return model_webhook.WebhookAuthMode.bearer;
      case webhookpb.WebhookAuthMode.WEBHOOK_AUTH_MODE_STANDARD_WEBHOOKS_HMAC:
        return model_webhook.WebhookAuthMode.standardWebhooksHmac;
      case webhookpb.WebhookAuthMode.WEBHOOK_AUTH_MODE_UNSPECIFIED:
      default:
        return model_webhook.WebhookAuthMode.unknown;
    }
  }

  static webhookpb.WebhookAuthMode webhookAuthModeToProto(
    model_webhook.WebhookAuthMode mode,
  ) {
    switch (mode) {
      case model_webhook.WebhookAuthMode.bearer:
        return webhookpb.WebhookAuthMode.WEBHOOK_AUTH_MODE_BEARER;
      case model_webhook.WebhookAuthMode.standardWebhooksHmac:
        return webhookpb
            .WebhookAuthMode
            .WEBHOOK_AUTH_MODE_STANDARD_WEBHOOKS_HMAC;
      case model_webhook.WebhookAuthMode.unknown:
        return webhookpb.WebhookAuthMode.WEBHOOK_AUTH_MODE_UNSPECIFIED;
    }
  }

  static model_webhook.WebhookStatus webhookStatusToModel(
    webhookpb.WebhookStatus status,
  ) {
    switch (status) {
      case webhookpb.WebhookStatus.WEBHOOK_STATUS_ACTIVE:
        return model_webhook.WebhookStatus.active;
      case webhookpb.WebhookStatus.WEBHOOK_STATUS_REVOKED:
        return model_webhook.WebhookStatus.revoked;
      case webhookpb.WebhookStatus.WEBHOOK_STATUS_UNSPECIFIED:
      default:
        return model_webhook.WebhookStatus.unknown;
    }
  }

  static model_webhook.OutboundWebhook outboundWebhookToModel(
    webhookpb.OutboundWebhook hook,
  ) {
    return model_webhook.OutboundWebhook(
      webhookId: hook.webhookId,
      name: hook.name,
      displayName: hook.displayName,
      endpoint: hook.endpoint,
      endpointHost: hook.endpointHost,
      authMode: webhookAuthModeToModel(
        decodeClosedEnum(
          message: hook,
          fieldNumber: 6,
          readValue: () => hook.authMode,
          unknownValue:
              webhookpb.WebhookAuthMode.WEBHOOK_AUTH_MODE_UNSPECIFIED,
        ),
      ),
      credentialHint: hook.credentialHint,
      status: webhookStatusToModel(
        decodeClosedEnum(
          message: hook,
          fieldNumber: 8,
          readValue: () => hook.status,
          unknownValue: webhookpb.WebhookStatus.WEBHOOK_STATUS_UNSPECIFIED,
        ),
      ),
      grantedScopes: hook.grantedScopes,
      consentGrantedAt: hook.hasConsentGrantedAt()
          ? _validatedTimestamp(hook.consentGrantedAt)
          : null,
      revokedAt: hook.hasRevokedAt()
          ? _validatedTimestamp(hook.revokedAt)
          : null,
      createdAt: hook.hasCreatedAt()
          ? _validatedTimestamp(hook.createdAt)
          : null,
      updatedAt: hook.hasUpdatedAt()
          ? _validatedTimestamp(hook.updatedAt)
          : null,
      credentialUnreadable: hook.credentialUnreadable,
    );
  }

  static model_webhook.OutboundWebhooksCatalog outboundWebhooksCatalogToModel(
    webhookpb.ListWebhooksResponse response,
  ) {
    return model_webhook.OutboundWebhooksCatalog(
      webhooks: response.webhooks.map(outboundWebhookToModel).toList(),
      credentialStorageConfigured: response.credentialStorageConfigured,
      storageUnconfiguredReason: response.storageUnconfiguredReason,
    );
  }

  static model_agent_profile.AgentProfileState _agentProfileStateToModel(
    teampb.AgentProfileState state,
  ) {
    switch (state) {
      case teampb.AgentProfileState.AGENT_PROFILE_STATE_ACTIVE:
        return model_agent_profile.AgentProfileState.active;
      case teampb.AgentProfileState.AGENT_PROFILE_STATE_DISABLED:
        return model_agent_profile.AgentProfileState.disabled;
      case teampb.AgentProfileState.AGENT_PROFILE_STATE_NEEDS_GRANT:
        return model_agent_profile.AgentProfileState.needsGrant;
      case teampb.AgentProfileState.AGENT_PROFILE_STATE_UNAVAILABLE:
        return model_agent_profile.AgentProfileState.unavailable;
      case teampb.AgentProfileState.AGENT_PROFILE_STATE_PARSE_ERROR:
        return model_agent_profile.AgentProfileState.parseError;
      default:
        return model_agent_profile.AgentProfileState.unknown;
    }
  }

  static model_agent_profile.AgentProfileMemoryAccess
  _agentProfileMemoryToModel(teampb.AgentProfileMemoryAccess memory) {
    switch (memory) {
      case teampb.AgentProfileMemoryAccess.AGENT_PROFILE_MEMORY_ACCESS_NONE:
        return model_agent_profile.AgentProfileMemoryAccess.none;
      case teampb.AgentProfileMemoryAccess.AGENT_PROFILE_MEMORY_ACCESS_READ:
        return model_agent_profile.AgentProfileMemoryAccess.read;
      case teampb.AgentProfileMemoryAccess.AGENT_PROFILE_MEMORY_ACCESS_PROPOSE:
        return model_agent_profile.AgentProfileMemoryAccess.propose;
      default:
        return model_agent_profile.AgentProfileMemoryAccess.unknown;
    }
  }

  static model_agent_profile.AgentProfileDefaultStatus
  _agentProfileDefaultStatusToModel(teampb.AgentProfileDefaultStatus status) {
    switch (status) {
      case teampb
          .AgentProfileDefaultStatus
          .AGENT_PROFILE_DEFAULT_STATUS_CUSTOM:
        return model_agent_profile.AgentProfileDefaultStatus.custom;
      case teampb
          .AgentProfileDefaultStatus
          .AGENT_PROFILE_DEFAULT_STATUS_CURRENT:
        return model_agent_profile.AgentProfileDefaultStatus.current;
      case teampb
          .AgentProfileDefaultStatus
          .AGENT_PROFILE_DEFAULT_STATUS_UNCHANGED_OLD_DEFAULT:
        return model_agent_profile
            .AgentProfileDefaultStatus
            .unchangedOldDefault;
      case teampb
          .AgentProfileDefaultStatus
          .AGENT_PROFILE_DEFAULT_STATUS_EDITED:
        return model_agent_profile.AgentProfileDefaultStatus.edited;
      default:
        return model_agent_profile.AgentProfileDefaultStatus.unknown;
    }
  }

  static model_integration.IntegrationConnection connectionToModel(
    integrationpb.Connection connection,
  ) {
    return model_integration.IntegrationConnection(
      connectionId: connection.connectionId,
      provider: integrationProviderToModel(connection.provider),
      displayName: connection.displayName,
      accountLabel: connection.accountLabel,
      endpoint: connection.endpoint,
      credentialHint: connection.credentialHint,
      state: connectionStateToModel(connection.status),
      grantedScopes: List.unmodifiable(connection.grantedScopes),
      credentialUnreadable: connection.credentialUnreadable,
      connectedAt: connection.hasConnectedAt()
          ? _timestampToDateTime(connection.connectedAt)
          : null,
      revokedAt: connection.hasRevokedAt()
          ? _timestampToDateTime(connection.revokedAt)
          : null,
      oauthRegistrationId: connection.oauthRegistrationId,
      lifecycle: connection.hasLifecycle()
          ? connectorLifecycleToModel(connection.lifecycle)
          : null,
    );
  }

  static model_integration.ConnectorLifecycleInfo connectorLifecycleToModel(
    integrationpb.ConnectorLifecycle lc,
  ) {
    return model_integration.ConnectorLifecycleInfo(
      connectionId: lc.connectionId,
      provider: integrationProviderToModel(lc.provider),
      trustClass: lc.trustClass,
      syncCursor: lc.syncCursor,
      syncGeneration: lc.syncGeneration.toInt(),
      syncState: switch (lc.syncState) {
        integrationpb.ConnectorSyncState.CONNECTOR_SYNC_STATE_IDLE =>
          model_integration.ConnectorSyncStateKind.idle,
        integrationpb.ConnectorSyncState.CONNECTOR_SYNC_STATE_SYNCING =>
          model_integration.ConnectorSyncStateKind.syncing,
        integrationpb.ConnectorSyncState.CONNECTOR_SYNC_STATE_PAUSED =>
          model_integration.ConnectorSyncStateKind.paused,
        integrationpb.ConnectorSyncState.CONNECTOR_SYNC_STATE_REVOKED =>
          model_integration.ConnectorSyncStateKind.revoked,
        integrationpb.ConnectorSyncState.CONNECTOR_SYNC_STATE_ERROR =>
          model_integration.ConnectorSyncStateKind.error,
        _ => model_integration.ConnectorSyncStateKind.unknown,
      },
      scopeSnapshot: List.unmodifiable(lc.scopeSnapshot),
      providerRevokeLimit: lc.providerRevokeLimit,
      activeSourceItems: lc.activeSourceItems,
      deletedSourceItems: lc.deletedSourceItems,
      lastErrorCode: lc.lastErrorCode,
      lastSyncedAt: lc.hasLastSyncedAt()
          ? _timestampToDateTime(lc.lastSyncedAt)
          : null,
      lastRotatedAt: lc.hasLastRotatedAt()
          ? _timestampToDateTime(lc.lastRotatedAt)
          : null,
      revokedAt: lc.hasRevokedAt() ? _timestampToDateTime(lc.revokedAt) : null,
    );
  }

  static model_integration.OAuthClientInfo oauthClientToModel(
    integrationpb.OAuthClientRegistration reg,
  ) {
    return model_integration.OAuthClientInfo(
      registrationId: reg.registrationId,
      provider: integrationProviderToModel(reg.provider),
      displayName: reg.displayName,
      clientId: reg.clientId,
      redirectUri: reg.redirectUri,
      status: switch (reg.status) {
        integrationpb.OAuthClientStatus.OAUTH_CLIENT_STATUS_ACTIVE =>
          model_integration.OAuthClientStatusKind.active,
        integrationpb.OAuthClientStatus.OAUTH_CLIENT_STATUS_REVOKED =>
          model_integration.OAuthClientStatusKind.revoked,
        _ => model_integration.OAuthClientStatusKind.unknown,
      },
      hasClientSecret: reg.hasClientSecret,
      clientSecretHint: reg.clientSecretHint,
      authUrl: reg.authUrl,
      tokenUrl: reg.tokenUrl,
      revokeUrl: reg.revokeUrl,
      scopes: List.unmodifiable(reg.scopes),
      credentialUnreadable: reg.credentialUnreadable,
      providerRevokeLimit: reg.providerRevokeLimit,
      createdAt: reg.hasCreatedAt()
          ? _timestampToDateTime(reg.createdAt)
          : null,
      revokedAt: reg.hasRevokedAt()
          ? _timestampToDateTime(reg.revokedAt)
          : null,
    );
  }

  static model_integration.OAuthAuthorizationStart oauthAuthStartToModel(
    integrationpb.BeginOAuthAuthorizationResponse res,
  ) {
    return model_integration.OAuthAuthorizationStart(
      authSessionId: res.authSessionId,
      authorizationUrl: res.authorizationUrl,
      state: res.state,
      nonce: res.nonce,
      frozenScopes: List.unmodifiable(res.frozenScopes),
      requiresReconsent: res.requiresReconsent,
      providerRevokeLimit: res.providerRevokeLimit,
      expiresAt: res.hasExpiresAt()
          ? _timestampToDateTime(res.expiresAt)
          : null,
    );
  }

  static integrationpb.LocalImportFormat localImportFormatToProto(
    model_integration.LocalImportFormatKind format,
  ) {
    return switch (format) {
      model_integration.LocalImportFormatKind.markdown =>
        integrationpb.LocalImportFormat.LOCAL_IMPORT_FORMAT_MARKDOWN,
      model_integration.LocalImportFormatKind.json =>
        integrationpb.LocalImportFormat.LOCAL_IMPORT_FORMAT_JSON,
    };
  }

  static model_integration.LocalImportFormatKind localImportFormatToModel(
    integrationpb.LocalImportFormat format,
  ) {
    return switch (format) {
      integrationpb.LocalImportFormat.LOCAL_IMPORT_FORMAT_JSON =>
        model_integration.LocalImportFormatKind.json,
      _ => model_integration.LocalImportFormatKind.markdown,
    };
  }

  static model_integration.LocalImportPreview localImportPreviewToModel(
    integrationpb.PreviewLocalImportResponse res,
  ) {
    return model_integration.LocalImportPreview(
      sourceIdentity: res.sourceIdentity,
      format: localImportFormatToModel(res.format),
      payloadSha256: res.payloadSha256,
      alreadyImported: res.alreadyImported,
      existingImportId: res.existingImportId,
      newItemCount: res.newItemCount,
      duplicateItemCount: res.duplicateItemCount,
      items: List.unmodifiable(
        res.items.map(
          (item) => model_integration.LocalImportPreviewItemInfo(
            itemKey: item.itemKey,
            title: item.title,
            bodyPreview: item.bodyPreview,
            contentHash: item.contentHash,
            alreadyImported: item.alreadyImported,
            targetKind: item.targetKind,
            ignoredClaimNotice: item.ignoredClaimNotice,
          ),
        ),
      ),
      warnings: List.unmodifiable(res.warnings),
    );
  }

  static model_integration.LocalImportItemInfo localImportItemToModel(
    integrationpb.LocalImportItem item,
  ) {
    return model_integration.LocalImportItemInfo(
      itemId: item.itemId,
      itemKey: item.itemKey,
      title: item.title,
      contentHash: item.contentHash,
      inboxPath: item.inboxPath,
      noteId: item.noteId,
      promotedNoteId: item.promotedNoteId,
      status: switch (item.status) {
        integrationpb.LocalImportItemStatus.LOCAL_IMPORT_ITEM_STATUS_PENDING =>
          model_integration.LocalImportItemStatusKind.pending,
        integrationpb.LocalImportItemStatus.LOCAL_IMPORT_ITEM_STATUS_PROMOTED =>
          model_integration.LocalImportItemStatusKind.promoted,
        integrationpb.LocalImportItemStatus.LOCAL_IMPORT_ITEM_STATUS_REJECTED =>
          model_integration.LocalImportItemStatusKind.rejected,
        integrationpb
            .LocalImportItemStatus
            .LOCAL_IMPORT_ITEM_STATUS_ROLLED_BACK =>
          model_integration.LocalImportItemStatusKind.rolledBack,
        _ => model_integration.LocalImportItemStatusKind.unknown,
      },
    );
  }

  static model_integration.LocalImportBatch localImportBatchToModel(
    integrationpb.LocalImportRecord rec,
  ) {
    return model_integration.LocalImportBatch(
      importId: rec.importId,
      sourceIdentity: rec.sourceIdentity,
      format: localImportFormatToModel(rec.format),
      payloadSha256: rec.payloadSha256,
      status: switch (rec.status) {
        integrationpb.LocalImportStatus.LOCAL_IMPORT_STATUS_COMMITTED =>
          model_integration.LocalImportStatusKind.committed,
        integrationpb.LocalImportStatus.LOCAL_IMPORT_STATUS_ROLLED_BACK =>
          model_integration.LocalImportStatusKind.rolledBack,
        _ => model_integration.LocalImportStatusKind.unknown,
      },
      itemCount: rec.itemCount,
      pendingCount: rec.pendingCount,
      promotedCount: rec.promotedCount,
      idempotentReplay: rec.idempotentReplay,
      createdAt: rec.hasCreatedAt()
          ? _timestampToDateTime(rec.createdAt)
          : null,
      rolledBackAt: rec.hasRolledBackAt()
          ? _timestampToDateTime(rec.rolledBackAt)
          : null,
      items: List.unmodifiable(rec.items.map(localImportItemToModel)),
    );
  }

  static model_integration.IntegrationCatalogue catalogueToModel(
    integrationpb.ListProvidersResponse response,
  ) {
    return model_integration.IntegrationCatalogue(
      providers: response.providers.map(providerToModel).toList(),
      storageConfigured: response.credentialStorageConfigured,
      storageUnconfiguredReason: response.storageUnconfiguredReason,
    );
  }

  static model_integration.IntegrationProviderInfo providerToModel(
    integrationpb.ProviderDescriptor descriptor,
  ) {
    return model_integration.IntegrationProviderInfo(
      kind: integrationProviderToModel(descriptor.provider),
      displayName: descriptor.displayName,
      category: descriptor.category,
      supported: descriptor.supported,
      unsupportedReason: descriptor.unsupportedReason,
      secretLabel: descriptor.secretLabel,
      secretHelp: descriptor.secretHelp,
      accountLabel: descriptor.accountLabel,
      requiresEndpoint: descriptor.requiresEndpoint,
      endpointLabel: descriptor.endpointLabel,
      grants: List.unmodifiable(descriptor.grants),
    );
  }

  static model_integration.IntegrationProviderKind integrationProviderToModel(
    integrationpb.IntegrationProvider provider,
  ) {
    switch (provider) {
      case integrationpb.IntegrationProvider.INTEGRATION_PROVIDER_IMAP:
        return model_integration.IntegrationProviderKind.imap;
      case integrationpb.IntegrationProvider.INTEGRATION_PROVIDER_CALDAV:
        return model_integration.IntegrationProviderKind.caldav;
      case integrationpb.IntegrationProvider.INTEGRATION_PROVIDER_NOTION:
        return model_integration.IntegrationProviderKind.notion;
      case integrationpb.IntegrationProvider.INTEGRATION_PROVIDER_GITHUB:
        return model_integration.IntegrationProviderKind.github;
      case integrationpb
          .IntegrationProvider
          .INTEGRATION_PROVIDER_GOOGLE_WORKSPACE:
        return model_integration.IntegrationProviderKind.googleWorkspace;
      case integrationpb.IntegrationProvider.INTEGRATION_PROVIDER_MICROSOFT_365:
        return model_integration.IntegrationProviderKind.microsoft365;
      case integrationpb.IntegrationProvider.INTEGRATION_PROVIDER_SLACK:
        return model_integration.IntegrationProviderKind.slack;
      default:
        // Includes UNSPECIFIED and anything added to the proto after this
        // build.
        return model_integration.IntegrationProviderKind.unknown;
    }
  }

  static integrationpb.IntegrationProvider integrationProviderFromModel(
    model_integration.IntegrationProviderKind kind,
  ) {
    switch (kind) {
      case model_integration.IntegrationProviderKind.imap:
        return integrationpb.IntegrationProvider.INTEGRATION_PROVIDER_IMAP;
      case model_integration.IntegrationProviderKind.caldav:
        return integrationpb.IntegrationProvider.INTEGRATION_PROVIDER_CALDAV;
      case model_integration.IntegrationProviderKind.notion:
        return integrationpb.IntegrationProvider.INTEGRATION_PROVIDER_NOTION;
      case model_integration.IntegrationProviderKind.github:
        return integrationpb.IntegrationProvider.INTEGRATION_PROVIDER_GITHUB;
      case model_integration.IntegrationProviderKind.googleWorkspace:
        return integrationpb
            .IntegrationProvider
            .INTEGRATION_PROVIDER_GOOGLE_WORKSPACE;
      case model_integration.IntegrationProviderKind.microsoft365:
        return integrationpb
            .IntegrationProvider
            .INTEGRATION_PROVIDER_MICROSOFT_365;
      case model_integration.IntegrationProviderKind.slack:
        return integrationpb.IntegrationProvider.INTEGRATION_PROVIDER_SLACK;
      case model_integration.IntegrationProviderKind.unknown:
        return integrationpb
            .IntegrationProvider
            .INTEGRATION_PROVIDER_UNSPECIFIED;
    }
  }

  static model_integration.IntegrationConnectionState connectionStateToModel(
    integrationpb.ConnectionStatus status,
  ) {
    switch (status) {
      case integrationpb.ConnectionStatus.CONNECTION_STATUS_CONNECTED:
        return model_integration.IntegrationConnectionState.connected;
      case integrationpb.ConnectionStatus.CONNECTION_STATUS_REVOKED:
        return model_integration.IntegrationConnectionState.revoked;
      default:
        // Never "connected": saying an account still has access when this
        // build cannot tell would misstate what someone has given away.
        return model_integration.IntegrationConnectionState.unknown;
    }
  }

  static model_tool.ToolDescriptor toolToModel(sessionpb.ToolDescriptor tool) {
    return model_tool.ToolDescriptor(
      serverName: tool.serverName,
      toolName: tool.toolName,
      policy: toolPolicyToModel(tool.policy),
    );
  }

  static model_tool.ToolPolicy toolPolicyToModel(commonpb.ToolPolicy policy) {
    switch (policy) {
      case commonpb.ToolPolicy.TOOL_POLICY_SAFE:
        return model_tool.ToolPolicy.safe;
      case commonpb.ToolPolicy.TOOL_POLICY_APPROVAL_REQUIRED:
        return model_tool.ToolPolicy.approvalRequired;
      case commonpb.ToolPolicy.TOOL_POLICY_DISABLED:
        return model_tool.ToolPolicy.disabled;
      default:
        // Includes UNSPECIFIED and any value added to the proto after this
        // build. Reported as unknown rather than defaulted to safe, because
        // guessing "safe" for something the backend gates would misdescribe
        // what the agent can do without asking.
        return model_tool.ToolPolicy.unspecified;
    }
  }

  static model_agent.AgentDescriptor agentToModel(
    commonpb.AgentDescriptor agent,
  ) {
    return model_agent.AgentDescriptor(
      id: agent.id.name,
      displayName: agent.displayName,
    );
  }

  static model_session.Session sessionToModel(sessionpb.Session session) {
    return model_session.Session(
      sessionId: session.sessionId,
      title: session.title.isEmpty ? null : session.title,
      updatedAt: _timestampToDateTime(session.updatedAt),
      updatedAtNanoseconds:
          session.updatedAt.seconds.toInt() * 1000000000 +
          session.updatedAt.nanos,
      status: switch (session.status) {
        'active' => model_session.SessionStatus.active,
        'archived' => model_session.SessionStatus.archived,
        _ => throw const FormatException('invalid session status'),
      },
    );
  }

  static model_session_page.SessionPage sessionPageToModel(
    sessionpb.ListSessionsResponse response,
  ) {
    return model_session_page.SessionPage(
      sessions: response.sessions.map(sessionToModel).toList(growable: false),
      nextCursor: response.page.nextCursor.isEmpty
          ? null
          : response.page.nextCursor,
    );
  }

  static model_message.MessagePage messagePageToModel(
    sessionpb.ListMessagesResponse response,
  ) {
    return model_message.MessagePage(
      messages: response.messages.map(messageToModel).toList(),
      latestEventSequence: response.latestEventSequence.toInt(),
    );
  }

  static model_message.TranscriptItem transcriptItemToModel(
    commonpb.TranscriptItem item,
  ) {
    final kind = decodeClosedEnum(
      message: item,
      fieldNumber: 1,
      unknownValue: model_message.TranscriptItemKind.unknown,
      readValue: () => switch (item.kind) {
        commonpb.TranscriptItemKind.TRANSCRIPT_ITEM_KIND_TEXT =>
          model_message.TranscriptItemKind.text,
        commonpb.TranscriptItemKind.TRANSCRIPT_ITEM_KIND_TOOL_CALL =>
          model_message.TranscriptItemKind.toolCall,
        commonpb.TranscriptItemKind.TRANSCRIPT_ITEM_KIND_RUN_NOTICE =>
          model_message.TranscriptItemKind.runNotice,
        commonpb.TranscriptItemKind.TRANSCRIPT_ITEM_KIND_APPROVAL =>
          model_message.TranscriptItemKind.approval,
        _ => model_message.TranscriptItemKind.unknown,
      },
    );
    final toolStatus = decodeClosedEnum(
      message: item,
      fieldNumber: 9,
      unknownValue: model_message.TranscriptToolStatus.unknown,
      readValue: () => switch (item.toolStatus) {
        commonpb.TranscriptToolStatus.TRANSCRIPT_TOOL_STATUS_RUNNING =>
          model_message.TranscriptToolStatus.running,
        commonpb.TranscriptToolStatus.TRANSCRIPT_TOOL_STATUS_COMPLETED =>
          model_message.TranscriptToolStatus.completed,
        commonpb.TranscriptToolStatus.TRANSCRIPT_TOOL_STATUS_FAILED =>
          model_message.TranscriptToolStatus.failed,
        commonpb.TranscriptToolStatus.TRANSCRIPT_TOOL_STATUS_DENIED =>
          model_message.TranscriptToolStatus.denied,
        _ => model_message.TranscriptToolStatus.unknown,
      },
    );
    final approvalStatus = decodeClosedEnum(
      message: item,
      fieldNumber: 19,
      unknownValue: model_message.TranscriptApprovalStatus.unknown,
      readValue: () => switch (item.approvalStatus) {
        commonpb.TranscriptApprovalStatus.TRANSCRIPT_APPROVAL_STATUS_PENDING =>
          model_message.TranscriptApprovalStatus.pending,
        commonpb.TranscriptApprovalStatus.TRANSCRIPT_APPROVAL_STATUS_APPROVED =>
          model_message.TranscriptApprovalStatus.approved,
        commonpb.TranscriptApprovalStatus.TRANSCRIPT_APPROVAL_STATUS_DENIED =>
          model_message.TranscriptApprovalStatus.denied,
        commonpb.TranscriptApprovalStatus.TRANSCRIPT_APPROVAL_STATUS_EXPIRED =>
          model_message.TranscriptApprovalStatus.expired,
        commonpb.TranscriptApprovalStatus.TRANSCRIPT_APPROVAL_STATUS_CONSUMED =>
          model_message.TranscriptApprovalStatus.consumed,
        _ => model_message.TranscriptApprovalStatus.unknown,
      },
    );
    return model_message.TranscriptItem(
      kind: kind,
      eventSequence: item.eventSequence.toInt(),
      lastEventSequence: item.lastEventSequence.toInt(),
      createdAt: item.hasCreatedAt()
          ? _timestampToDateTime(item.createdAt)
          : null,
      text: item.text,
      toolCallId: item.toolCallId,
      toolName: item.toolName,
      serverName: item.serverName,
      toolStatus: toolStatus,
      toolCategory: item.toolCategory,
      noticeNote: item.noticeNote,
      noticeCategory: item.noticeCategory,
      noticeAttempt: item.noticeAttempt,
      noticeMaxAttempts: item.noticeMaxAttempts,
      noticeStateVersion: item.noticeStateVersion.toInt(),
      approvalId: item.approvalId,
      approvalToolCallId: item.approvalToolCallId,
      approvalToolName: item.approvalToolName,
      approvalStatus: approvalStatus,
    );
  }

  static model_message.Message messageToModel(commonpb.Message message) {
    return model_message.Message(
      messageId: message.messageId,
      runId: message.runId.isEmpty ? null : message.runId,
      runState: message.hasRunState()
          ? runStateToModel(message.runState)
          : null,
      role: messageRoleToString(message.role),
      content: message.content,
      contentType: message.contentType.isEmpty ? 'text' : message.contentType,
      sequence: message.sequence.toInt(),
      eventSequence: message.eventSequence.toInt(),
      transcriptItems: message.transcriptItems
          .map(transcriptItemToModel)
          .toList(growable: false),
      attachments: message.attachments
          .map(attachmentSummaryToModel)
          .toList(growable: false),
      createdAt: _timestampToDateTime(message.createdAt),
    );
  }

  static model_attachment.AttachmentKind attachmentKindFromString(String kind) {
    switch (kind) {
      case 'image':
        return model_attachment.AttachmentKind.image;
      case 'audio':
        return model_attachment.AttachmentKind.audio;
      case 'file':
        return model_attachment.AttachmentKind.file;
      default:
        return model_attachment.AttachmentKind.unspecified;
    }
  }

  static model_attachment.AttachmentKind attachmentKindToModel(
    attachmentpb.AttachmentKind kind,
  ) {
    switch (kind) {
      case attachmentpb.AttachmentKind.ATTACHMENT_KIND_IMAGE:
        return model_attachment.AttachmentKind.image;
      case attachmentpb.AttachmentKind.ATTACHMENT_KIND_AUDIO:
        return model_attachment.AttachmentKind.audio;
      case attachmentpb.AttachmentKind.ATTACHMENT_KIND_FILE:
        return model_attachment.AttachmentKind.file;
      default:
        return model_attachment.AttachmentKind.unspecified;
    }
  }

  static model_attachment.AttachmentRetention attachmentRetentionToModel(
    attachmentpb.AttachmentRetention retention,
  ) {
    switch (retention) {
      case attachmentpb.AttachmentRetention.ATTACHMENT_RETENTION_SESSION:
        return model_attachment.AttachmentRetention.session;
      case attachmentpb.AttachmentRetention.ATTACHMENT_RETENTION_EPHEMERAL:
        return model_attachment.AttachmentRetention.ephemeral;
      default:
        return model_attachment.AttachmentRetention.unspecified;
    }
  }

  static attachmentpb.AttachmentRetention attachmentRetentionToProto(
    model_attachment.AttachmentRetention retention,
  ) {
    switch (retention) {
      case model_attachment.AttachmentRetention.session:
        return attachmentpb.AttachmentRetention.ATTACHMENT_RETENTION_SESSION;
      case model_attachment.AttachmentRetention.ephemeral:
        return attachmentpb.AttachmentRetention.ATTACHMENT_RETENTION_EPHEMERAL;
      case model_attachment.AttachmentRetention.unspecified:
        return attachmentpb
            .AttachmentRetention
            .ATTACHMENT_RETENTION_UNSPECIFIED;
    }
  }

  static model_attachment.AttachmentSummary attachmentSummaryToModel(
    commonpb.AttachmentSummary summary,
  ) {
    return model_attachment.AttachmentSummary(
      attachmentId: summary.attachmentId,
      kind: attachmentKindFromString(summary.kind),
      mimeType: summary.mimeType,
      displayName: summary.displayName,
      sizeBytes: summary.sizeBytes.toInt(),
      sha256: summary.sha256,
      width: summary.width,
      height: summary.height,
      transcript: summary.transcript,
      metadataStripped: summary.metadataStripped,
    );
  }

  static model_attachment.Attachment attachmentToModel(
    attachmentpb.Attachment att,
  ) {
    return model_attachment.Attachment(
      attachmentId: att.attachmentId,
      sessionId: att.sessionId,
      messageId: att.messageId,
      kind: attachmentKindToModel(
        decodeClosedEnum(
          message: att,
          fieldNumber: 4,
          readValue: () => att.kind,
          unknownValue:
              attachmentpb.AttachmentKind.ATTACHMENT_KIND_UNSPECIFIED,
        ),
      ),
      mimeType: att.mimeType,
      displayName: att.displayName,
      sizeBytes: att.sizeBytes.toInt(),
      sha256: att.sha256,
      retention: attachmentRetentionToModel(
        decodeClosedEnum(
          message: att,
          fieldNumber: 9,
          readValue: () => att.retention,
          unknownValue:
              attachmentpb.AttachmentRetention.ATTACHMENT_RETENTION_UNSPECIFIED,
        ),
      ),
      createdAt: att.hasCreatedAt()
          ? _timestampToDateTime(att.createdAt)
          : null,
      expiresAt: att.hasExpiresAt()
          ? _timestampToDateTime(att.expiresAt)
          : null,
      width: att.width,
      height: att.height,
      transcript: att.transcript,
      metadataStripped: att.metadataStripped,
    );
  }

  static model_attachment.VoiceCapabilities voiceCapabilitiesToModel(
    attachmentpb.VoiceCapabilities caps,
  ) {
    return model_attachment.VoiceCapabilities(
      sttAvailable: caps.sttAvailable,
      ttsAvailable: caps.ttsAvailable,
      sttEngine: caps.sttEngine,
      ttsEngine: caps.ttsEngine,
      sttModel: caps.sttModel,
      ttsModel: caps.ttsModel,
      ttsVoice: caps.ttsVoice,
      localOnly: caps.localOnly,
      ephemeralAudioTtlSeconds: caps.ephemeralAudioTtlSeconds,
      statusDetail: caps.statusDetail,
    );
  }

  static model_attachment.AttachmentEgressDisclosure
  attachmentEgressDisclosureToModel(commonpb.AttachmentEgressDisclosure d) {
    return model_attachment.AttachmentEgressDisclosure(
      imageCount: d.imageCount,
      audioCount: d.audioCount,
      fileCount: d.fileCount,
      totalBytes: d.totalBytes.toInt(),
      items: d.items
          .map(
            (item) => model_attachment.AttachmentEgressItem(
              attachmentId: item.attachmentId,
              kind: item.kind,
              mimeType: item.mimeType,
              displayName: item.displayName,
              sizeBytes: item.sizeBytes.toInt(),
              sha256: item.sha256,
              metadataStripped: item.metadataStripped,
              hasTranscript: item.hasTranscript,
            ),
          )
          .toList(growable: false),
    );
  }

  /// Maps a canonical scored hit. Malformed hits fail loudly with constant,
  /// value-free errors: the search screen renders and announces caught mapping
  /// failures, so no message, snippet, score, session, or query bytes may
  /// appear in the exception.
  static model_search_hit.SearchHit searchHitToModel(sessionpb.SearchHit hit) {
    if (!hit.hasMessage()) {
      throw const FormatException('search hit message is missing');
    }
    final score = hit.score;
    if (!score.isFinite || score < 0) {
      throw const FormatException('search hit score is invalid');
    }
    if (hit.snippet.isEmpty) {
      throw const FormatException('search hit snippet is invalid');
    }
    return model_search_hit.SearchHit(
      sessionId: hit.message.sessionId,
      message: messageToModel(hit.message),
      score: score,
      snippet: hit.snippet,
    );
  }

  /// Maps an old-server message-shaped result, which carries no hit metadata.
  static model_search_hit.SearchHit legacySearchHitToModel(
    commonpb.Message message,
  ) {
    return model_search_hit.SearchHit(
      sessionId: message.sessionId,
      message: messageToModel(message),
    );
  }

  static model_attention.AttentionPage attentionPageToModel(
    attentionpb.ListAttentionResponse response,
  ) {
    final cursor = response.page.nextCursor;
    return model_attention.AttentionPage(
      rows: List.unmodifiable(response.rows.map(attentionRowToModel)),
      nextCursor: cursor.isEmpty ? null : cursor,
    );
  }

  /// A row whose stage or kind this build does not know, or that lacks an id
  /// its stage's action needs, maps to `unavailable`: still listed, so the
  /// queue never reads emptier than it is, but offering no action that would
  /// send an empty or mismatched id.
  static model_attention.AttentionRow attentionRowToModel(
    attentionpb.AttentionRow row,
  ) {
    final kind = switch (decodeClosedEnum(
      message: row,
      fieldNumber: 2,
      readValue: () => row.kind,
      unknownValue:
          attentionpb.AttentionSourceKind.ATTENTION_SOURCE_KIND_UNSPECIFIED,
    )) {
      attentionpb.AttentionSourceKind.ATTENTION_SOURCE_KIND_APPROVAL =>
        model_attention.AttentionSourceKind.approval,
      attentionpb.AttentionSourceKind.ATTENTION_SOURCE_KIND_DELEGATION =>
        model_attention.AttentionSourceKind.delegation,
      attentionpb.AttentionSourceKind.ATTENTION_SOURCE_KIND_AUTOMATION =>
        model_attention.AttentionSourceKind.automation,
      attentionpb.AttentionSourceKind.ATTENTION_SOURCE_KIND_DELETION =>
        model_attention.AttentionSourceKind.deletion,
      attentionpb.AttentionSourceKind.ATTENTION_SOURCE_KIND_WATCH =>
        model_attention.AttentionSourceKind.watch,
      attentionpb.AttentionSourceKind.ATTENTION_SOURCE_KIND_PROPOSAL =>
        model_attention.AttentionSourceKind.proposal,
      attentionpb.AttentionSourceKind.ATTENTION_SOURCE_KIND_MCP_ELICITATION =>
        model_attention.AttentionSourceKind.mcpElicitation,
      attentionpb.AttentionSourceKind.ATTENTION_SOURCE_KIND_REMINDER =>
        model_attention.AttentionSourceKind.reminder,
      attentionpb.AttentionSourceKind.ATTENTION_SOURCE_KIND_TOOL_CANDIDATE =>
        model_attention.AttentionSourceKind.toolCandidate,
      attentionpb.AttentionSourceKind.ATTENTION_SOURCE_KIND_SKILL_PROPOSAL =>
        model_attention.AttentionSourceKind.skillProposal,
      _ => model_attention.AttentionSourceKind.unknown,
    };
    final stage = switch (decodeClosedEnum(
      message: row,
      fieldNumber: 1,
      readValue: () => row.stage,
      unknownValue: attentionpb.AttentionStage.ATTENTION_STAGE_UNSPECIFIED,
    )) {
      attentionpb.AttentionStage.ATTENTION_STAGE_PERSON_APPROVAL =>
        model_attention.AttentionStage.approval,
      attentionpb.AttentionStage.ATTENTION_STAGE_PERSON_CONSENT =>
        model_attention.AttentionStage.consent,
      attentionpb.AttentionStage.ATTENTION_STAGE_PERSON_INPUT =>
        model_attention.AttentionStage.input,
      attentionpb.AttentionStage.ATTENTION_STAGE_PERSON_BLOCKED =>
        model_attention.AttentionStage.blocked,
      attentionpb.AttentionStage.ATTENTION_STAGE_PERSON_DELETION =>
        model_attention.AttentionStage.deletion,
      attentionpb.AttentionStage.ATTENTION_STAGE_PERSON_PROPOSAL =>
        model_attention.AttentionStage.proposal,
      attentionpb.AttentionStage.ATTENTION_STAGE_PERSON_REMINDER =>
        model_attention.AttentionStage.reminder,
      _ => model_attention.AttentionStage.unavailable,
    };
    return model_attention.AttentionRow(
      stage: _attentionStageHolds(stage, kind, row)
          ? stage
          : model_attention.AttentionStage.unavailable,
      kind: kind,
      since: row.hasSince() ? _validatedTimestamp(row.since) : null,
      sessionId: row.sessionId,
      sessionTitle: row.sessionTitle,
      approvalId: row.approvalId,
      runId: row.runId,
      delegationId: row.delegationId,
      automationId: row.automationId,
      automationName: row.automationName,
      occurrenceKey: row.occurrenceKey,
      cause: row.cause,
      watchId: row.watchId,
      watchName: row.watchName,
      watchThreadId: row.watchThreadId,
      repository: row.repository,
      issueNumber: row.issueNumber,
      eventKind: row.eventKind,
      elicitationId: row.elicitationId,
      operationId: row.operationId,
      serverName: row.serverName,
      toolName: row.toolName,
      reminderId: row.reminderId,
      reminderTitle: row.reminderTitle,
      reminderDueAt: row.hasReminderDueAt()
          ? _validatedTimestamp(row.reminderDueAt)
          : null,
      reminderDeliveryStatus: row.reminderDeliveryStatus,
      skillProposalId: row.skillProposalId,
      skillId: row.skillId,
      skillImportId: row.skillImportId,
      skillProposalKind: row.skillProposalKind,
      toolCandidateId: row.toolCandidateId,
      toolCandidateName: row.toolCandidateName,
      toolCandidateSha256: row.toolCandidateSha256,
      toolCandidateRuntime: row.toolCandidateRuntime,
    );
  }

  static xtoolpb.XToolRuntime xtoolRuntimeToProto(
    model_xtool.XToolRuntime runtime,
  ) => switch (runtime) {
    model_xtool.XToolRuntime.posixSh =>
      xtoolpb.XToolRuntime.XTOOL_RUNTIME_POSIX_SH,
    model_xtool.XToolRuntime.python3 =>
      xtoolpb.XToolRuntime.XTOOL_RUNTIME_PYTHON3,
  };

  static model_xtool.XToolRuntime xtoolRuntimeToModel(
    xtoolpb.XToolRuntime runtime,
  ) => switch (runtime) {
    xtoolpb.XToolRuntime.XTOOL_RUNTIME_PYTHON3 =>
      model_xtool.XToolRuntime.python3,
    _ => model_xtool.XToolRuntime.posixSh,
  };

  static model_xtool.ToolCandidate toolCandidateToModel(
    xtoolpb.ToolCandidate c,
  ) {
    final status = switch (c.status) {
      xtoolpb.XToolCandidateStatus.XTOOL_CANDIDATE_STATUS_PENDING_REVIEW =>
        model_xtool.XToolCandidateStatus.pendingReview,
      xtoolpb.XToolCandidateStatus.XTOOL_CANDIDATE_STATUS_APPROVED =>
        model_xtool.XToolCandidateStatus.approved,
      xtoolpb.XToolCandidateStatus.XTOOL_CANDIDATE_STATUS_REJECTED =>
        model_xtool.XToolCandidateStatus.rejected,
      _ => model_xtool.XToolCandidateStatus.unknown,
    };
    final origin = switch (c.origin) {
      xtoolpb.XToolCandidateOrigin.XTOOL_CANDIDATE_ORIGIN_USER =>
        model_xtool.XToolCandidateOrigin.user,
      xtoolpb.XToolCandidateOrigin.XTOOL_CANDIDATE_ORIGIN_MODEL =>
        model_xtool.XToolCandidateOrigin.model,
      _ => model_xtool.XToolCandidateOrigin.unknown,
    };
    return model_xtool.ToolCandidate(
      candidateId: c.candidateId,
      name: c.name,
      displayName: c.displayName,
      description: c.description,
      runtime: xtoolRuntimeToModel(c.runtime),
      inputSchemaJson: c.inputSchemaJson,
      sourceCode: c.sourceCode,
      sourceSha256: c.sourceSha256,
      declaredEnv: List.unmodifiable(c.declaredEnv),
      timeoutMs: c.timeoutMs,
      maxOutputBytes: c.maxOutputBytes,
      scanFindings: List.unmodifiable(
        c.scanFindings.map(
          (f) => model_xtool.XToolScanFinding(
            severity: switch (f.severity) {
              xtoolpb.XToolScanSeverity.XTOOL_SCAN_SEVERITY_HIGH =>
                model_xtool.XToolScanSeverity.high,
              xtoolpb.XToolScanSeverity.XTOOL_SCAN_SEVERITY_WARNING =>
                model_xtool.XToolScanSeverity.warning,
              xtoolpb.XToolScanSeverity.XTOOL_SCAN_SEVERITY_INFO =>
                model_xtool.XToolScanSeverity.info,
              _ => model_xtool.XToolScanSeverity.unknown,
            },
            code: f.code,
            line: f.line,
            message: f.message,
          ),
        ),
      ),
      status: status,
      enabled: c.enabled,
      approvedSourceSha256: c.approvedSourceSha256,
      approvedAt: c.hasApprovedAt() ? _validatedTimestamp(c.approvedAt) : null,
      rejectedAt: c.hasRejectedAt() ? _validatedTimestamp(c.rejectedAt) : null,
      rejectionReason: c.rejectionReason,
      origin: origin,
      proposedBySessionId: c.proposedBySessionId,
      proposedByRunId: c.proposedByRunId,
      previousSourceCode: c.previousSourceCode,
      previousSourceSha256: c.previousSourceSha256,
      sourceDiff: c.sourceDiff,
      createdAt: c.hasCreatedAt() ? _validatedTimestamp(c.createdAt) : null,
      updatedAt: c.hasUpdatedAt() ? _validatedTimestamp(c.updatedAt) : null,
      lastTestSummary: c.hasLastTestSummary()
          ? xtoolTestSummaryToModel(c.lastTestSummary)
          : null,
      revisionCount: c.revisionCount,
    );
  }

  static model_xtool.XToolTestSummary xtoolTestSummaryToModel(
    xtoolpb.XToolTestSummary s,
  ) {
    return model_xtool.XToolTestSummary(
      sourceSha256: s.sourceSha256,
      passed: s.passed,
      passedCount: s.passedCount,
      failedCount: s.failedCount,
      exitCode: s.exitCode,
      durationMs: s.durationMs.toInt(),
      outputPreview: s.outputPreview,
      sandboxMode: s.sandboxMode.isNotEmpty ? s.sandboxMode : 'subprocess',
      networkIsolated: s.networkIsolated,
      testedAt: s.hasTestedAt() ? _validatedTimestamp(s.testedAt) : null,
    );
  }

  static model_xtool.XToolTestRunResult xtoolTestRunResultToModel(
    xtoolpb.TestXToolCandidateResponse response,
  ) {
    return model_xtool.XToolTestRunResult(
      candidate: toolCandidateToModel(response.candidate),
      summary: response.hasSummary()
          ? xtoolTestSummaryToModel(response.summary)
          : null,
      results: List.unmodifiable(
        response.results.map(
          (r) => model_xtool.XToolTestCaseResult(
            name: r.name,
            passed: r.passed,
            outcome: r.outcome,
            exitCode: r.exitCode,
            durationMs: r.durationMs.toInt(),
            stdoutPreview: r.stdoutPreview,
            stderrPreview: r.stderrPreview,
            outputTruncated: r.outputTruncated,
            failureReason: r.failureReason,
          ),
        ),
      ),
    );
  }

  static model_xtool.XToolRevision xtoolRevisionToModel(
    xtoolpb.XToolRevision r,
  ) {
    return model_xtool.XToolRevision(
      revisionId: r.revisionId,
      candidateId: r.candidateId,
      revisionNumber: r.revisionNumber,
      sourceSha256: r.sourceSha256,
      manifestJson: r.manifestJson,
      displayName: r.displayName,
      description: r.description,
      runtime: xtoolRuntimeToModel(r.runtime),
      inputSchemaJson: r.inputSchemaJson,
      sourceCode: r.sourceCode,
      declaredEnv: List.unmodifiable(r.declaredEnv),
      timeoutMs: r.timeoutMs,
      maxOutputBytes: r.maxOutputBytes,
      scanFindings: List.unmodifiable(
        r.scanFindings.map(
          (f) => model_xtool.XToolScanFinding(
            severity: switch (f.severity) {
              xtoolpb.XToolScanSeverity.XTOOL_SCAN_SEVERITY_HIGH =>
                model_xtool.XToolScanSeverity.high,
              xtoolpb.XToolScanSeverity.XTOOL_SCAN_SEVERITY_WARNING =>
                model_xtool.XToolScanSeverity.warning,
              xtoolpb.XToolScanSeverity.XTOOL_SCAN_SEVERITY_INFO =>
                model_xtool.XToolScanSeverity.info,
              _ => model_xtool.XToolScanSeverity.unknown,
            },
            code: f.code,
            line: f.line,
            message: f.message,
          ),
        ),
      ),
      action: r.action,
      actorType: r.actorType,
      actorId: r.actorId,
      rolledBackFromRevisionId: r.rolledBackFromRevisionId,
      createdAt: r.hasCreatedAt() ? _validatedTimestamp(r.createdAt) : null,
    );
  }

  static model_xtool.XToolRollbackResult xtoolRollbackResultToModel(
    xtoolpb.RollbackXToolCandidateResponse response,
  ) {
    return model_xtool.XToolRollbackResult(
      candidate: toolCandidateToModel(response.candidate),
      appliedRevision: xtoolRevisionToModel(response.appliedRevision),
    );
  }

  static model_xtool.ToolCandidatesCatalog toolCandidatesCatalogToModel(
    xtoolpb.ListToolCandidatesResponse response,
  ) {
    return model_xtool.ToolCandidatesCatalog(
      candidates: List.unmodifiable(
        response.candidates.map(toolCandidateToModel),
      ),
      runtimeEnabled: response.runtimeEnabled,
      maxTimeoutMs: response.maxTimeoutMs,
      maxOutputBytes: response.maxOutputBytes,
      sandboxMode: response.sandboxMode.isNotEmpty
          ? response.sandboxMode
          : 'subprocess',
      networkIsolated: response.networkIsolated,
    );
  }

  static model_reminder.Reminder reminderToModel(reminderpb.Reminder rem) {
    final status = switch (decodeClosedEnum(
      message: rem,
      fieldNumber: 7,
      readValue: () => rem.status,
      unknownValue: reminderpb.ReminderStatus.REMINDER_STATUS_UNSPECIFIED,
    )) {
      reminderpb.ReminderStatus.REMINDER_STATUS_PENDING =>
        model_reminder.ReminderStatus.pending,
      reminderpb.ReminderStatus.REMINDER_STATUS_DUE =>
        model_reminder.ReminderStatus.due,
      reminderpb.ReminderStatus.REMINDER_STATUS_DELIVERED =>
        model_reminder.ReminderStatus.delivered,
      reminderpb.ReminderStatus.REMINDER_STATUS_SNOOZED =>
        model_reminder.ReminderStatus.snoozed,
      reminderpb.ReminderStatus.REMINDER_STATUS_COMPLETED =>
        model_reminder.ReminderStatus.completed,
      reminderpb.ReminderStatus.REMINDER_STATUS_CANCELLED =>
        model_reminder.ReminderStatus.cancelled,
      _ => model_reminder.ReminderStatus.unknown,
    };
    final deliveryStatus = switch (decodeClosedEnum(
      message: rem,
      fieldNumber: 11,
      readValue: () => rem.deliveryStatus,
      unknownValue:
          reminderpb.ReminderDeliveryStatus.REMINDER_DELIVERY_STATUS_UNSPECIFIED,
    )) {
      reminderpb.ReminderDeliveryStatus.REMINDER_DELIVERY_STATUS_NONE =>
        model_reminder.ReminderDeliveryStatus.none,
      reminderpb.ReminderDeliveryStatus.REMINDER_DELIVERY_STATUS_IN_APP_ONLY =>
        model_reminder.ReminderDeliveryStatus.inAppOnly,
      reminderpb.ReminderDeliveryStatus.REMINDER_DELIVERY_STATUS_QUEUED =>
        model_reminder.ReminderDeliveryStatus.queued,
      reminderpb.ReminderDeliveryStatus.REMINDER_DELIVERY_STATUS_SENT =>
        model_reminder.ReminderDeliveryStatus.sent,
      reminderpb.ReminderDeliveryStatus.REMINDER_DELIVERY_STATUS_MISSED =>
        model_reminder.ReminderDeliveryStatus.missed,
      reminderpb.ReminderDeliveryStatus.REMINDER_DELIVERY_STATUS_REFUSED =>
        model_reminder.ReminderDeliveryStatus.refused,
      reminderpb.ReminderDeliveryStatus.REMINDER_DELIVERY_STATUS_SKIPPED_QUIET =>
        model_reminder.ReminderDeliveryStatus.skippedQuiet,
      _ => model_reminder.ReminderDeliveryStatus.unknown,
    };
    return model_reminder.Reminder(
      reminderId: rem.reminderId,
      title: rem.title,
      body: rem.body,
      dueAt: rem.hasDueAt() ? _validatedTimestamp(rem.dueAt) : null,
      timezone: rem.timezone,
      localDueWall: rem.localDueWall,
      status: status,
      stateVersion: rem.stateVersion.toInt(),
      lastDeliveredVersion: rem.lastDeliveredVersion.toInt(),
      lastDeliveredAt: rem.hasLastDeliveredAt()
          ? _validatedTimestamp(rem.lastDeliveredAt)
          : null,
      deliveryStatus: deliveryStatus,
      deliveryReasonCode: rem.deliveryReasonCode,
      snoozedUntil: rem.hasSnoozedUntil()
          ? _validatedTimestamp(rem.snoozedUntil)
          : null,
      completedAt: rem.hasCompletedAt()
          ? _validatedTimestamp(rem.completedAt)
          : null,
      cancelledAt: rem.hasCancelledAt()
          ? _validatedTimestamp(rem.cancelledAt)
          : null,
      sessionId: rem.sessionId,
      automationId: rem.automationId,
      channelBindingId: rem.channelBindingId,
      createdAt: rem.hasCreatedAt() ? _validatedTimestamp(rem.createdAt) : null,
      updatedAt: rem.hasUpdatedAt() ? _validatedTimestamp(rem.updatedAt) : null,
    );
  }

  static reminderpb.ReminderStatus reminderStatusToProto(
    model_reminder.ReminderStatus status,
  ) => switch (status) {
    model_reminder.ReminderStatus.pending =>
      reminderpb.ReminderStatus.REMINDER_STATUS_PENDING,
    model_reminder.ReminderStatus.due =>
      reminderpb.ReminderStatus.REMINDER_STATUS_DUE,
    model_reminder.ReminderStatus.delivered =>
      reminderpb.ReminderStatus.REMINDER_STATUS_DELIVERED,
    model_reminder.ReminderStatus.snoozed =>
      reminderpb.ReminderStatus.REMINDER_STATUS_SNOOZED,
    model_reminder.ReminderStatus.completed =>
      reminderpb.ReminderStatus.REMINDER_STATUS_COMPLETED,
    model_reminder.ReminderStatus.cancelled =>
      reminderpb.ReminderStatus.REMINDER_STATUS_CANCELLED,
    model_reminder.ReminderStatus.unknown =>
      reminderpb.ReminderStatus.REMINDER_STATUS_UNSPECIFIED,
  };

  static model_watch.WatchMode watchModeToModel(watchpb.WatchMode mode) =>
      mode == watchpb.WatchMode.WATCH_MODE_AUTO
      ? model_watch.WatchMode.auto
      : model_watch.WatchMode.observe;

  static watchpb.WatchMode watchModeToProto(model_watch.WatchMode mode) =>
      mode == model_watch.WatchMode.auto
      ? watchpb.WatchMode.WATCH_MODE_AUTO
      : watchpb.WatchMode.WATCH_MODE_OBSERVE;

  static model_watch.WatchActorScope watchActorScopeToModel(
    watchpb.WatchActorScope scope,
  ) => scope == watchpb.WatchActorScope.WATCH_ACTOR_SCOPE_ANYONE
      ? model_watch.WatchActorScope.anyone
      : model_watch.WatchActorScope.listed;

  static watchpb.WatchActorScope watchActorScopeToProto(
    model_watch.WatchActorScope scope,
  ) => scope == model_watch.WatchActorScope.anyone
      ? watchpb.WatchActorScope.WATCH_ACTOR_SCOPE_ANYONE
      : watchpb.WatchActorScope.WATCH_ACTOR_SCOPE_LISTED;

  static model_watch.WatchStatus watchStatusToModel(watchpb.WatchStatus s) =>
      switch (s) {
        watchpb.WatchStatus.WATCH_STATUS_PAUSED =>
          model_watch.WatchStatus.paused,
        watchpb.WatchStatus.WATCH_STATUS_HEALTHY =>
          model_watch.WatchStatus.healthy,
        watchpb.WatchStatus.WATCH_STATUS_ERROR => model_watch.WatchStatus.error,
        watchpb.WatchStatus.WATCH_STATUS_BACKLOG =>
          model_watch.WatchStatus.backlog,
        watchpb.WatchStatus.WATCH_STATUS_SUSPENDED =>
          model_watch.WatchStatus.suspended,
        _ => model_watch.WatchStatus.unknown,
      };

  static model_watch.GitHubWatch watchToModel(watchpb.Watch w) {
    return model_watch.GitHubWatch(
      watchId: w.watchId,
      name: w.name,
      connectionId: w.connectionId,
      enabled: w.enabled,
      mode: watchModeToModel(w.mode),
      effectiveMode: watchModeToModel(w.effectiveMode),
      actorScope: watchActorScopeToModel(w.actorScope),
      eventKinds: List<String>.unmodifiable(w.eventKinds),
      repositories: List.unmodifiable(
        w.repositories.map(
          (r) => model_watch.WatchRepository(
            repoId: r.repoId.toInt(),
            displayName: r.displayName,
            addedAt: r.hasAddedAt() ? _validatedTimestamp(r.addedAt) : null,
          ),
        ),
      ),
      listedActors: List.unmodifiable(
        w.listedActors.map(
          (a) => model_watch.WatchActor(
            userId: a.userId.toInt(),
            login: a.login,
            isBot: a.isBot,
          ),
        ),
      ),
      pollIntervalSeconds: w.pollIntervalSeconds,
      maxAdmittedPerHour: w.maxAdmittedPerHour,
      excerptBytes: w.excerptBytes.toInt(),
      status: watchStatusToModel(w.status),
      suspended: w.suspended,
      suspendedCause: w.suspendedCause,
      suspendedAt: w.hasSuspendedAt()
          ? _validatedTimestamp(w.suspendedAt)
          : null,
      quietHeld: w.quietHeld,
      staleSkippedCount: w.staleSkippedCount.toInt(),
      malformedSkippedCount: w.malformedSkippedCount.toInt(),
      streams: List.unmodifiable(
        w.streams.map(
          (st) => model_watch.WatchStreamStatus(
            repoId: st.repoId.toInt(),
            stream: st.stream,
            since: st.hasSince() ? _validatedTimestamp(st.since) : null,
            failedPolls: st.failedPolls,
            accessFailures: st.accessFailures,
            consecutiveBehind: st.consecutiveBehind,
            inBacklog: st.inBacklog,
            lastStatusCode: st.lastStatusCode,
            lastSkippedFrom: st.lastSkippedFrom,
            lastSkippedTo: st.lastSkippedTo,
            behindPollsTotal: st.behindPollsTotal.toInt(),
          ),
        ),
      ),
      enabledAt: w.hasEnabledAt() ? _validatedTimestamp(w.enabledAt) : null,
      createdAt: w.hasCreatedAt() ? _validatedTimestamp(w.createdAt) : null,
      updatedAt: w.hasUpdatedAt() ? _validatedTimestamp(w.updatedAt) : null,
    );
  }

  static model_watch.WatchListSnapshot watchListToModel(
    watchpb.ListWatchesResponse response,
  ) {
    return model_watch.WatchListSnapshot(
      watches: List.unmodifiable(response.watches.map(watchToModel)),
      autoModeAvailable: response.autoModeAvailable,
      quietActive: response.quietActive,
    );
  }

  static model_watch.WatchProposal watchProposalToModel(
    watchpb.WatchProposal p,
  ) {
    return model_watch.WatchProposal(
      threadId: p.threadId,
      watchId: p.watchId,
      watchName: p.watchName,
      repoId: p.repoId.toInt(),
      repository: p.repository,
      issueNumber: p.issueNumber,
      eventId: p.eventId,
      eventKind: p.eventKind,
      authorLogin: p.authorLogin,
      authorIsBot: p.authorIsBot,
      labels: List<String>.unmodifiable(p.labels),
      excerpt: p.excerpt,
      excerptRevision: p.excerptRevision,
      observeOnly: p.observeOnly,
      status: p.status,
      reason: p.reason,
      sessionId: p.sessionId,
      matches: List.unmodifiable(
        p.matches.map(
          (m) => model_watch.WatchProposalMatch(
            automationId: m.automationId,
            automationName: m.automationName,
            allowedTools: List.unmodifiable(
              m.allowedTools.map(
                (t) => model_automation.AutomationTool(
                  serverName: t.serverName,
                  toolName: t.toolName,
                ),
              ),
            ),
            startable: m.startable,
            unstartableReason: m.unstartableReason,
          ),
        ),
      ),
      openedAt: p.hasOpenedAt() ? _validatedTimestamp(p.openedAt) : null,
      dismissedAt: p.hasDismissedAt()
          ? _validatedTimestamp(p.dismissedAt)
          : null,
    );
  }

  static model_watch.WatchThread watchThreadToModel(watchpb.WatchThread t) {
    return model_watch.WatchThread(
      threadId: t.threadId,
      watchId: t.watchId,
      repoId: t.repoId.toInt(),
      repository: t.repository,
      issueNumber: t.issueNumber,
      sessionId: t.sessionId,
      proposalStatus: t.proposalStatus,
      dismissedAt: t.hasDismissedAt()
          ? _validatedTimestamp(t.dismissedAt)
          : null,
      dismissGeneration: t.dismissGeneration.toInt(),
      updatedAt: t.hasUpdatedAt() ? _validatedTimestamp(t.updatedAt) : null,
    );
  }

  static bool _attentionStageHolds(
    model_attention.AttentionStage stage,
    model_attention.AttentionSourceKind kind,
    attentionpb.AttentionRow row,
  ) => switch (stage) {
    model_attention.AttentionStage.approval =>
      kind == model_attention.AttentionSourceKind.approval &&
          row.approvalId.isNotEmpty &&
          row.runId.isNotEmpty,
    model_attention.AttentionStage.consent =>
      kind == model_attention.AttentionSourceKind.delegation &&
          row.delegationId.isNotEmpty,
    model_attention.AttentionStage.input =>
      kind == model_attention.AttentionSourceKind.mcpElicitation &&
          row.elicitationId.isNotEmpty,
    model_attention.AttentionStage.blocked =>
      kind == model_attention.AttentionSourceKind.watch ||
          kind == model_attention.AttentionSourceKind.automation &&
              row.automationId.isNotEmpty &&
              row.occurrenceKey.isNotEmpty,
    model_attention.AttentionStage.deletion =>
      kind == model_attention.AttentionSourceKind.deletion &&
          row.sessionId.isNotEmpty,
    model_attention.AttentionStage.proposal =>
      kind == model_attention.AttentionSourceKind.proposal ||
          (kind == model_attention.AttentionSourceKind.skillProposal &&
              row.skillProposalId.isNotEmpty) ||
          (kind == model_attention.AttentionSourceKind.toolCandidate &&
              row.toolCandidateId.isNotEmpty),
    model_attention.AttentionStage.reminder =>
      kind == model_attention.AttentionSourceKind.reminder &&
          row.reminderId.isNotEmpty,
    model_attention.AttentionStage.unavailable => true,
  };

  static model_event.TuringEvent turingEventToTuringEvent(
    eventpb.TuringEvent event,
  ) {
    return model_event.TuringEvent(
      eventId: event.eventId,
      sessionId: event.sessionId,
      runId: event.runId.isEmpty ? null : event.runId,
      traceId: event.traceId,
      sequence: event.sequence.toInt(),
      type: eventTypeToString(event.type),
      createdAt: _timestampToDateTime(event.createdAt),
      payload: structToMap(event.payload),
      runState: event.hasRunState() ? runStateToModel(event.runState) : null,
    );
  }

  static model_event.TuringEvent chatStreamEventToTuringEvent(
    chatpb.ChatStreamEvent event,
  ) {
    if (event.hasPersistedEvent()) {
      return turingEventToTuringEvent(event.persistedEvent);
    }

    final type = _chatStreamEventType(event);
    return model_event.TuringEvent(
      eventId: 'stream:${event.runId}:${event.sequence}',
      sessionId: event.sessionId,
      runId: event.runId.isEmpty ? null : event.runId,
      traceId: event.traceId,
      sequence: event.sequence.toInt(),
      type: type,
      createdAt: DateTime.now().toUtc(),
      payload: _chatStreamPayload(event),
      runState: _chatStreamRunState(event),
    );
  }

  static model_run_state.RunState? runStateToModel(commonpb.RunState runState) {
    final version = runState.stateVersion.toInt();
    if (runState.runId.isEmpty ||
        version < 1 ||
        Int64(version) != runState.stateVersion) {
      return null;
    }
    // state_updated_at absence is fail-closed (see the constant block
    // below), so it is checked before conversion is even attempted.
    if (!runState.hasStateUpdatedAt()) {
      return null;
    }
    final stateUpdatedAt = _validatedTimestamp(runState.stateUpdatedAt);
    if (stateUpdatedAt == null) {
      return null;
    }
    // finished_at is optional (a still-running run has none), so absence
    // stays null. But a *present* value that fails the same range check as
    // state_updated_at is corrupt data, not "not yet finished" — silently
    // dropping just this field would let a terminal run render as if it
    // were still in flight. Reject the whole snapshot instead, matching the
    // fail-closed handling already applied to run id, state version, and
    // state_updated_at above.
    DateTime? finishedAt;
    if (runState.hasFinishedAt()) {
      finishedAt = _validatedTimestamp(runState.finishedAt);
      if (finishedAt == null) {
        return null;
      }
    }
    return model_run_state.RunState(
      runId: runState.runId,
      userMessageId: runState.userMessageId,
      assistantMessageId: runState.assistantMessageId,
      lifecycle: runLifecycleToModel(
        decodeClosedEnum(
          message: runState,
          fieldNumber: 4,
          readValue: () => runState.lifecycle,
          unknownValue: commonpb.RunLifecycle.RUN_LIFECYCLE_UNKNOWN,
        ),
      ),
      outcomeReason: runOutcomeReasonToModel(
        decodeClosedEnum(
          message: runState,
          fieldNumber: 5,
          readValue: () => runState.outcomeReason,
          unknownValue: commonpb.RunOutcomeReason.RUN_OUTCOME_REASON_UNKNOWN,
        ),
      ),
      stateVersion: version,
      stateUpdatedAt: stateUpdatedAt,
      finishedAt: finishedAt,
      hasDisplayableContent: runState.hasDisplayableContent,
      queueWaitReason: queueWaitReasonToModel(
        decodeClosedEnum(
          message: runState,
          fieldNumber: 10,
          readValue: () => runState.queueWaitReason,
          unknownValue: commonpb.QueueWaitReason.QUEUE_WAIT_REASON_UNKNOWN,
        ),
      ),
    );
  }

  /// Maps the queue-wait vocabulary, treating an absent field as [none].
  ///
  /// Absence is what every snapshot written before TUR-010 carries, and it is
  /// also what a normally-queued run carries, because the backend omits the key
  /// when there is nothing to say. Reading it as [unknown] would put "status
  /// unavailable" on the entire history of every conversation. A value this
  /// build cannot name is different and does become [unknown]: a newer backend
  /// saying something is not the same as one saying nothing.
  static model_run_state.QueueWaitReason queueWaitReasonToModel(
    commonpb.QueueWaitReason reason,
  ) {
    switch (reason) {
      case commonpb.QueueWaitReason.QUEUE_WAIT_REASON_UNSPECIFIED:
      case commonpb.QueueWaitReason.QUEUE_WAIT_REASON_NONE:
        return model_run_state.QueueWaitReason.none;
      case commonpb.QueueWaitReason.QUEUE_WAIT_REASON_NO_COMPATIBLE_WORKER:
        return model_run_state.QueueWaitReason.noCompatibleWorker;
      case commonpb.QueueWaitReason.QUEUE_WAIT_REASON_QUEUE_TIMEOUT:
        return model_run_state.QueueWaitReason.queueTimeout;
      case commonpb.QueueWaitReason.QUEUE_WAIT_REASON_UNKNOWN:
      default:
        return model_run_state.QueueWaitReason.unknown;
    }
  }

  // state_version is the sole reconciliation ordering authority: callers
  // order snapshots by state_version, never by wall clock, and
  // RunStateReconciler is what rejects a snapshot that is not newer.
  // runStateToModel and _validatedTimestamp only validate that
  // state_updated_at is present and within the protobuf Timestamp range, then
  // convert it to DateTime at microsecond precision (Dart's DateTime
  // resolution, coarser than the nanosecond a Timestamp can hold) — they do
  // not decide ordering. state_updated_at instead carries the required
  // durable, public evidence of *when* that version was recorded: it is
  // exposed to clients and persisted, so an absent field must not silently
  // become epoch — which is exactly the instant _timestampToDateTime returns
  // for a genuinely-set all-zero Timestamp. hasStateUpdatedAt() distinguishes
  // a submessage this build never populated from one that was populated with
  // all-default values, and a populated one whose seconds or nanos escape the
  // documented protobuf Timestamp range (seconds must be from
  // 0001-01-01T00:00:00Z to 9999-12-31T23:59:59Z inclusive, i.e.
  // -62135596800..253402300799, and nanos from 0 to 999999999) is rejected
  // before conversion. Either failure omits the whole snapshot instead of
  // fabricating a fallback field value.
  static const int _timestampMinSeconds = -62135596800;
  static const int _timestampMaxSeconds = 253402300799;
  static const int _timestampMaxNanos = 999999999;

  static bool _isValidTimestamp(timestamppb.Timestamp timestamp) {
    final seconds = timestamp.seconds;
    if (seconds < Int64(_timestampMinSeconds) ||
        seconds > Int64(_timestampMaxSeconds)) {
      return false;
    }
    final nanos = timestamp.nanos;
    return nanos >= 0 && nanos <= _timestampMaxNanos;
  }

  // _validatedTimestamp converts one *present* Timestamp submessage to
  // DateTime, or returns null if its seconds/nanos escape the ranges
  // google.protobuf.Timestamp documents. It is field-agnostic: whether an
  // absent submessage means "not yet finished" or "reject the whole
  // snapshot" is a caller decision (see the hasStateUpdatedAt()/
  // hasFinishedAt() presence checks above), so this helper only judges the
  // validity of a value that is already known to be present.
  static DateTime? _validatedTimestamp(timestamppb.Timestamp timestamp) {
    if (!_isValidTimestamp(timestamp)) {
      return null;
    }
    return _timestampToDateTime(timestamp);
  }

  static model_run_lifecycle.RunLifecycle runLifecycleToModel(
    commonpb.RunLifecycle lifecycle,
  ) {
    switch (lifecycle) {
      case commonpb.RunLifecycle.RUN_LIFECYCLE_QUEUED:
        return model_run_lifecycle.RunLifecycle.queued;
      case commonpb.RunLifecycle.RUN_LIFECYCLE_RUNNING:
        return model_run_lifecycle.RunLifecycle.running;
      case commonpb.RunLifecycle.RUN_LIFECYCLE_WAITING_APPROVAL:
        return model_run_lifecycle.RunLifecycle.waitingApproval;
      case commonpb.RunLifecycle.RUN_LIFECYCLE_RECOVERING:
        return model_run_lifecycle.RunLifecycle.recovering;
      case commonpb.RunLifecycle.RUN_LIFECYCLE_COMPLETED:
        return model_run_lifecycle.RunLifecycle.completed;
      case commonpb.RunLifecycle.RUN_LIFECYCLE_FAILED:
        return model_run_lifecycle.RunLifecycle.failed;
      case commonpb.RunLifecycle.RUN_LIFECYCLE_CANCELLED:
        return model_run_lifecycle.RunLifecycle.cancelled;
      case commonpb.RunLifecycle.RUN_LIFECYCLE_UNSPECIFIED:
      case commonpb.RunLifecycle.RUN_LIFECYCLE_UNKNOWN:
      default:
        return model_run_lifecycle.RunLifecycle.unknown;
    }
  }

  static model_run_state.RunOutcomeReason runOutcomeReasonToModel(
    commonpb.RunOutcomeReason reason,
  ) {
    switch (reason) {
      case commonpb.RunOutcomeReason.RUN_OUTCOME_REASON_NONE:
        return model_run_state.RunOutcomeReason.none;
      case commonpb.RunOutcomeReason.RUN_OUTCOME_REASON_COMPLETED_NO_CONTENT:
        return model_run_state.RunOutcomeReason.completedNoContent;
      case commonpb.RunOutcomeReason.RUN_OUTCOME_REASON_USER_CANCELLED:
        return model_run_state.RunOutcomeReason.userCancelled;
      case commonpb.RunOutcomeReason.RUN_OUTCOME_REASON_ABANDONED:
        return model_run_state.RunOutcomeReason.abandoned;
      case commonpb.RunOutcomeReason.RUN_OUTCOME_REASON_EXPIRED:
        return model_run_state.RunOutcomeReason.expired;
      case commonpb.RunOutcomeReason.RUN_OUTCOME_REASON_CONTEXT_LIMIT:
        return model_run_state.RunOutcomeReason.contextLimit;
      case commonpb.RunOutcomeReason.RUN_OUTCOME_REASON_PROVIDER_FAILURE:
        return model_run_state.RunOutcomeReason.providerFailure;
      case commonpb.RunOutcomeReason.RUN_OUTCOME_REASON_TOOL_FAILURE:
        return model_run_state.RunOutcomeReason.toolFailure;
      case commonpb.RunOutcomeReason.RUN_OUTCOME_REASON_POLICY_DENIED:
        return model_run_state.RunOutcomeReason.policyDenied;
      case commonpb.RunOutcomeReason.RUN_OUTCOME_REASON_RETRIES_EXHAUSTED:
        return model_run_state.RunOutcomeReason.retriesExhausted;
      case commonpb.RunOutcomeReason.RUN_OUTCOME_REASON_RECOVERY_INTERRUPTED:
        return model_run_state.RunOutcomeReason.recoveryInterrupted;
      case commonpb.RunOutcomeReason.RUN_OUTCOME_REASON_SIDE_EFFECT_UNCERTAIN:
        return model_run_state.RunOutcomeReason.sideEffectUncertain;
      case commonpb
          .RunOutcomeReason
          .RUN_OUTCOME_REASON_APPROVAL_DELIVERY_FAILED:
        return model_run_state.RunOutcomeReason.approvalDeliveryFailed;
      case commonpb.RunOutcomeReason.RUN_OUTCOME_REASON_INTERNAL_FAILURE:
        return model_run_state.RunOutcomeReason.internalFailure;
      case commonpb.RunOutcomeReason.RUN_OUTCOME_REASON_LEGACY_UNKNOWN:
        return model_run_state.RunOutcomeReason.legacyUnknown;
      case commonpb.RunOutcomeReason.RUN_OUTCOME_REASON_UNSPECIFIED:
      case commonpb.RunOutcomeReason.RUN_OUTCOME_REASON_UNKNOWN:
      default:
        return model_run_state.RunOutcomeReason.unknown;
    }
  }

  static String modelProviderToString(commonpb.ModelProvider provider) {
    switch (provider) {
      case commonpb.ModelProvider.MODEL_PROVIDER_OPENAI_COMPATIBLE:
        return 'openai_compatible';
      case commonpb.ModelProvider.MODEL_PROVIDER_OLLAMA:
      case commonpb.ModelProvider.MODEL_PROVIDER_UNSPECIFIED:
      default:
        return localModelProvider;
    }
  }

  static commonpb.ModelProvider modelProviderFromString(String provider) {
    switch (provider) {
      case 'openai_compatible':
        return commonpb.ModelProvider.MODEL_PROVIDER_OPENAI_COMPATIBLE;
      case localModelProvider:
      default:
        return commonpb.ModelProvider.MODEL_PROVIDER_OLLAMA;
    }
  }

  static String messageRoleToString(commonpb.MessageRole role) {
    switch (role) {
      case commonpb.MessageRole.MESSAGE_ROLE_SYSTEM:
        return 'system';
      case commonpb.MessageRole.MESSAGE_ROLE_USER:
        return 'user';
      case commonpb.MessageRole.MESSAGE_ROLE_ASSISTANT:
        return 'assistant';
      case commonpb.MessageRole.MESSAGE_ROLE_TOOL:
        return 'tool';
      case commonpb.MessageRole.MESSAGE_ROLE_UNSPECIFIED:
      default:
        return 'assistant';
    }
  }

  static String eventTypeToString(eventpb.TuringEventType type) {
    switch (type) {
      case eventpb.TuringEventType.TURING_EVENT_TYPE_MESSAGE_STARTED:
        return 'message.started';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_MESSAGE_DELTA:
        return 'message.delta';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_MESSAGE_COMPLETED:
        return 'message.completed';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_AGENT_RUN_QUEUED:
        return 'agent.run.queued';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_AGENT_RUN_STARTED:
        return 'agent.run.started';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_AGENT_RUN_STEP:
        return 'agent.run.step';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_AGENT_RUN_COMPLETED:
        return 'agent.run.completed';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_AGENT_RUN_FAILED:
        return 'agent.run.failed';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_AGENT_RUN_CANCELLED:
        return 'agent.run.cancelled';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_TOOL_CALL_STARTED:
        return 'tool.call.started';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_TOOL_CALL_COMPLETED:
        return 'tool.call.completed';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_TOOL_CALL_FAILED:
        return 'tool.call.failed';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_TOOL_CALL_DENIED:
        return 'tool.call.denied';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_APPROVAL_REQUESTED:
        return 'approval.requested';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_APPROVAL_APPROVED:
        return 'approval.approved';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_APPROVAL_DENIED:
        return 'approval.denied';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_APPROVAL_EXPIRED:
        return 'approval.expired';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_APPROVAL_CONSUMED:
        return 'approval.consumed';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_ERROR:
        return 'error';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_SYSTEM:
        return 'system';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_SESSION_UPDATED:
        return 'session.updated';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_AGENT_RUN_STATE_CHANGED:
        return 'agent.run.state_changed';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_SESSION_DELETED:
        return 'session.deleted';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_DELEGATION_STARTED:
        return 'delegation.started';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_DELEGATION_UPDATED:
        return 'delegation.updated';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_DELEGATION_FINISHED:
        return 'delegation.finished';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_ATTENTION_CHANGED:
        return 'attention.changed';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_MCP_OPERATION_STARTED:
        return 'mcp.operation.started';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_MCP_OPERATION_UPDATED:
        return 'mcp.operation.updated';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_MCP_OPERATION_FINISHED:
        return 'mcp.operation.finished';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_MCP_ELICITATION_REQUESTED:
        return 'mcp.elicitation.requested';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_MCP_ELICITATION_RESOLVED:
        return 'mcp.elicitation.resolved';
      case eventpb.TuringEventType.TURING_EVENT_TYPE_UNSPECIFIED:
      default:
        return 'system';
    }
  }

  static String approvalStatusToString(approvalpb.ApprovalStatus status) {
    switch (status) {
      case approvalpb.ApprovalStatus.APPROVAL_STATUS_PENDING:
        return 'pending';
      case approvalpb.ApprovalStatus.APPROVAL_STATUS_APPROVED:
        return 'approved';
      case approvalpb.ApprovalStatus.APPROVAL_STATUS_DENIED:
        return 'denied';
      case approvalpb.ApprovalStatus.APPROVAL_STATUS_EXPIRED:
        return 'expired';
      case approvalpb.ApprovalStatus.APPROVAL_STATUS_CONSUMED:
        return 'consumed';
      case approvalpb.ApprovalStatus.APPROVAL_STATUS_UNSPECIFIED:
      default:
        return 'unspecified';
    }
  }

  static Map<String, dynamic> structToMap(structpb.Struct struct) {
    return struct.fields.map(
      (key, value) => MapEntry(key, _valueToDart(value)),
    );
  }

  static structpb.Struct mapToStruct(Map<String, dynamic> map) {
    final struct = structpb.Struct();
    for (final entry in map.entries) {
      struct.fields[entry.key] = _dartToValue(entry.value);
    }
    return struct;
  }

  static structpb.Value _dartToValue(dynamic value) {
    if (value == null) {
      return structpb.Value(nullValue: structpb.NullValue.NULL_VALUE);
    }
    if (value is bool) {
      return structpb.Value(boolValue: value);
    }
    if (value is num) {
      return structpb.Value(numberValue: value.toDouble());
    }
    if (value is String) {
      return structpb.Value(stringValue: value);
    }
    if (value is List) {
      return structpb.Value(
        listValue: structpb.ListValue(
          values: value.map(_dartToValue),
        ),
      );
    }
    if (value is Map<String, dynamic>) {
      return structpb.Value(structValue: mapToStruct(value));
    }
    return structpb.Value(stringValue: value.toString());
  }

  static model_mcp_elicitation.McpElicitationRequest mcpElicitationToModel(
    mcppb.McpElicitationRequest req,
  ) {
    return model_mcp_elicitation.McpElicitationRequest(
      elicitationId: req.elicitationId,
      sessionId: req.sessionId,
      runId: req.runId,
      operationId: req.operationId,
      serverId: req.serverId,
      serverName: req.serverName,
      toolName: req.toolName,
      endpoint: req.endpoint,
      endpointHost: req.endpointHost,
      mode: req.mode,
      roundNumber: req.roundNumber,
      maxRounds: req.maxRounds,
      status: decodeClosedEnum(
        message: req,
        fieldNumber: 13,
        unknownValue: 'failed',
        readValue: () => _mcpElicitationStatusToString(req.status),
      ),
      resolutionAction: req.resolutionAction,
      resolutionNote: req.resolutionNote,
      disclosureSummary: req.disclosureSummary,
      prompts: List.unmodifiable(
        req.prompts.map(
          (p) => model_mcp_elicitation.McpElicitationFormPrompt(
            requestKey: p.requestKey,
            message: p.message,
            fields: List.unmodifiable(
              p.fields.map(
                (f) => model_mcp_elicitation.McpElicitationField(
                  name: f.name,
                  type: _mcpElicitationFieldTypeToModel(
                    decodeClosedEnum(
                      message: f,
                      fieldNumber: 2,
                      unknownValue: mcppb
                          .McpElicitationFieldType
                          .MCP_ELICITATION_FIELD_TYPE_UNSPECIFIED,
                      readValue: () => f.type,
                    ),
                  ),
                  title: f.title,
                  description: f.description,
                  required: f.required,
                  format: f.format,
                  minLength: f.hasMinLength() ? f.minLength.toInt() : null,
                  maxLength: f.hasMaxLength() ? f.maxLength.toInt() : null,
                  minimum: f.hasMinimum() ? f.minimum : null,
                  maximum: f.hasMaximum() ? f.maximum : null,
                  minItems: f.hasMinItems() ? f.minItems.toInt() : null,
                  maxItems: f.hasMaxItems() ? f.maxItems.toInt() : null,
                  enumOptions: List.unmodifiable(
                    f.enumOptions.map(
                      (o) => model_mcp_elicitation.McpElicitationEnumOption(
                        value: o.value,
                        title: o.title,
                      ),
                    ),
                  ),
                  defaultValue: f.hasDefaultValue()
                      ? _valueToDart(f.defaultValue)
                      : null,
                ),
              ),
            ),
          ),
        ),
      ),
      createdAt: req.createdAt,
      updatedAt: req.updatedAt,
      expiresAt: req.expiresAt,
      resolvedAt: req.resolvedAt,
      elicitationMode: req.elicitationMode.isEmpty
          ? 'form'
          : req.elicitationMode,
      targetUrl: req.targetUrl,
      targetHost: req.targetHost,
      externalElicitationId: req.externalElicitationId,
    );
  }

  static String _mcpElicitationStatusToString(mcppb.McpElicitationStatus s) =>
      switch (s) {
        mcppb.McpElicitationStatus.MCP_ELICITATION_STATUS_PENDING => 'pending',
        mcppb.McpElicitationStatus.MCP_ELICITATION_STATUS_SUBMITTED =>
          'submitted',
        mcppb.McpElicitationStatus.MCP_ELICITATION_STATUS_DECLINED =>
          'declined',
        mcppb.McpElicitationStatus.MCP_ELICITATION_STATUS_CANCELLED =>
          'cancelled',
        mcppb.McpElicitationStatus.MCP_ELICITATION_STATUS_EXPIRED => 'expired',
        mcppb.McpElicitationStatus.MCP_ELICITATION_STATUS_FAILED => 'failed',
        _ => 'unspecified',
      };

  static model_mcp_elicitation.McpElicitationFieldType
  _mcpElicitationFieldTypeToModel(mcppb.McpElicitationFieldType t) =>
      switch (t) {
        mcppb.McpElicitationFieldType.MCP_ELICITATION_FIELD_TYPE_STRING =>
          model_mcp_elicitation.McpElicitationFieldType.string,
        mcppb.McpElicitationFieldType.MCP_ELICITATION_FIELD_TYPE_NUMBER =>
          model_mcp_elicitation.McpElicitationFieldType.number,
        mcppb.McpElicitationFieldType.MCP_ELICITATION_FIELD_TYPE_INTEGER =>
          model_mcp_elicitation.McpElicitationFieldType.integer,
        mcppb.McpElicitationFieldType.MCP_ELICITATION_FIELD_TYPE_BOOLEAN =>
          model_mcp_elicitation.McpElicitationFieldType.boolean,
        mcppb.McpElicitationFieldType.MCP_ELICITATION_FIELD_TYPE_ENUM =>
          model_mcp_elicitation.McpElicitationFieldType.singleEnum,
        mcppb.McpElicitationFieldType.MCP_ELICITATION_FIELD_TYPE_MULTI_ENUM =>
          model_mcp_elicitation.McpElicitationFieldType.multiEnum,
        _ => model_mcp_elicitation.McpElicitationFieldType.unknown,
      };

  static DateTime _timestampToDateTime(timestamppb.Timestamp timestamp) {
    if (timestamp.seconds.toInt() == 0 && timestamp.nanos == 0) {
      return DateTime.fromMillisecondsSinceEpoch(0, isUtc: true);
    }
    return timestamp.toDateTime().toUtc();
  }

  static String _chatStreamEventType(chatpb.ChatStreamEvent event) {
    switch (event.whichEvent()) {
      case chatpb.ChatStreamEvent_Event.runQueued:
        return 'agent.run.queued';
      case chatpb.ChatStreamEvent_Event.runStarted:
        return 'agent.run.started';
      case chatpb.ChatStreamEvent_Event.messageStarted:
        return 'message.started';
      case chatpb.ChatStreamEvent_Event.tokenDelta:
        return 'message.delta';
      case chatpb.ChatStreamEvent_Event.toolCallStarted:
        return 'tool.call.started';
      case chatpb.ChatStreamEvent_Event.toolCallCompleted:
        return 'tool.call.completed';
      case chatpb.ChatStreamEvent_Event.toolCallFailed:
        return 'tool.call.failed';
      case chatpb.ChatStreamEvent_Event.approvalRequested:
        return 'approval.requested';
      case chatpb.ChatStreamEvent_Event.approvalApproved:
        return 'approval.approved';
      case chatpb.ChatStreamEvent_Event.approvalDenied:
        return 'approval.denied';
      case chatpb.ChatStreamEvent_Event.approvalExpired:
        return 'approval.expired';
      case chatpb.ChatStreamEvent_Event.approvalConsumed:
        return 'approval.consumed';
      case chatpb.ChatStreamEvent_Event.messageCompleted:
        return 'message.completed';
      case chatpb.ChatStreamEvent_Event.runCompleted:
        return 'agent.run.completed';
      case chatpb.ChatStreamEvent_Event.runFailed:
        return 'agent.run.failed';
      case chatpb.ChatStreamEvent_Event.runCancelled:
        return 'agent.run.cancelled';
      case chatpb.ChatStreamEvent_Event.persistedEvent:
        return eventTypeToString(event.persistedEvent.type);
      case chatpb.ChatStreamEvent_Event.runStateChanged:
        return 'agent.run.state_changed';
      case chatpb.ChatStreamEvent_Event.notSet:
        return 'system';
    }
  }

  static Map<String, dynamic> _chatStreamPayload(chatpb.ChatStreamEvent event) {
    switch (event.whichEvent()) {
      case chatpb.ChatStreamEvent_Event.runQueued:
        return {
          'runId': event.runQueued.runId,
          'jobId': event.runQueued.jobId,
          'traceId': event.runQueued.traceId,
          'status': 'queued',
        };
      case chatpb.ChatStreamEvent_Event.runStarted:
        return {
          'runId': event.runStarted.runId,
          'jobId': event.runStarted.jobId,
          'attempt': event.runStarted.attempt,
        };
      case chatpb.ChatStreamEvent_Event.messageStarted:
        return {
          'messageId': event.messageStarted.messageId,
          'role': messageRoleToString(event.messageStarted.role),
        };
      case chatpb.ChatStreamEvent_Event.tokenDelta:
        return {
          'messageId': event.tokenDelta.messageId,
          'delta': event.tokenDelta.delta,
        };
      case chatpb.ChatStreamEvent_Event.toolCallStarted:
        return _toolPayload(event.toolCallStarted);
      case chatpb.ChatStreamEvent_Event.toolCallCompleted:
        return _toolPayload(event.toolCallCompleted);
      case chatpb.ChatStreamEvent_Event.toolCallFailed:
        return _toolPayload(event.toolCallFailed);
      case chatpb.ChatStreamEvent_Event.approvalRequested:
        return _approvalPayload(event.approvalRequested);
      case chatpb.ChatStreamEvent_Event.approvalApproved:
        return _approvalPayload(event.approvalApproved);
      case chatpb.ChatStreamEvent_Event.approvalDenied:
        return _approvalPayload(event.approvalDenied);
      case chatpb.ChatStreamEvent_Event.approvalExpired:
        return _approvalPayload(event.approvalExpired);
      case chatpb.ChatStreamEvent_Event.approvalConsumed:
        return _approvalPayload(event.approvalConsumed);
      case chatpb.ChatStreamEvent_Event.messageCompleted:
        return {
          'messageId': event.messageCompleted.messageId,
          'content': event.messageCompleted.content,
        };
      case chatpb.ChatStreamEvent_Event.runCompleted:
        return {
          'runId': event.runCompleted.runId,
          'assistantMessageId': event.runCompleted.assistantMessageId,
        };
      case chatpb.ChatStreamEvent_Event.runFailed:
        return {
          'runId': event.runFailed.runId,
          'code': event.runFailed.code,
          'message': event.runFailed.message,
          // Deprecated on the wire but retained while older servers emit it.
          // ignore: deprecated_member_use_from_same_package
          'retryable': event.runFailed.retryable,
        };
      case chatpb.ChatStreamEvent_Event.runCancelled:
        return {
          'runId': event.runCancelled.runId,
          'reason': event.runCancelled.reason,
        };
      case chatpb.ChatStreamEvent_Event.persistedEvent:
        return structToMap(event.persistedEvent.payload);
      case chatpb.ChatStreamEvent_Event.runStateChanged:
        return const {};
      case chatpb.ChatStreamEvent_Event.notSet:
        return const {};
    }
  }

  static Map<String, dynamic> _toolPayload(chatpb.ToolEvent event) {
    return {
      'toolCallId': event.toolCallId,
      'serverName': event.serverName,
      'toolName': event.toolName,
      ...structToMap(event.payload),
    };
  }

  static Map<String, dynamic> _approvalPayload(chatpb.ApprovalEvent event) {
    return {
      'approvalId': event.approvalId,
      'toolName': event.toolName,
      'argsSummary': event.argsSummary,
    };
  }

  static model_run_state.RunState? _chatStreamRunState(
    chatpb.ChatStreamEvent event,
  ) {
    commonpb.RunState? state;
    switch (event.whichEvent()) {
      case chatpb.ChatStreamEvent_Event.runQueued:
        state = event.runQueued.hasRunState() ? event.runQueued.runState : null;
      case chatpb.ChatStreamEvent_Event.runStarted:
        state = event.runStarted.hasRunState()
            ? event.runStarted.runState
            : null;
      case chatpb.ChatStreamEvent_Event.approvalRequested:
        state = event.approvalRequested.hasRunState()
            ? event.approvalRequested.runState
            : null;
      case chatpb.ChatStreamEvent_Event.approvalApproved:
        state = event.approvalApproved.hasRunState()
            ? event.approvalApproved.runState
            : null;
      case chatpb.ChatStreamEvent_Event.approvalDenied:
        state = event.approvalDenied.hasRunState()
            ? event.approvalDenied.runState
            : null;
      case chatpb.ChatStreamEvent_Event.approvalExpired:
        state = event.approvalExpired.hasRunState()
            ? event.approvalExpired.runState
            : null;
      case chatpb.ChatStreamEvent_Event.approvalConsumed:
        state = event.approvalConsumed.hasRunState()
            ? event.approvalConsumed.runState
            : null;
      case chatpb.ChatStreamEvent_Event.runCompleted:
        state = event.runCompleted.hasRunState()
            ? event.runCompleted.runState
            : null;
      case chatpb.ChatStreamEvent_Event.runFailed:
        state = event.runFailed.hasRunState() ? event.runFailed.runState : null;
      case chatpb.ChatStreamEvent_Event.runCancelled:
        state = event.runCancelled.hasRunState()
            ? event.runCancelled.runState
            : null;
      case chatpb.ChatStreamEvent_Event.runStateChanged:
        state = event.runStateChanged.hasRunState()
            ? event.runStateChanged.runState
            : null;
      case chatpb.ChatStreamEvent_Event.messageStarted:
      case chatpb.ChatStreamEvent_Event.tokenDelta:
      case chatpb.ChatStreamEvent_Event.toolCallStarted:
      case chatpb.ChatStreamEvent_Event.toolCallCompleted:
      case chatpb.ChatStreamEvent_Event.toolCallFailed:
      case chatpb.ChatStreamEvent_Event.messageCompleted:
      case chatpb.ChatStreamEvent_Event.persistedEvent:
      case chatpb.ChatStreamEvent_Event.notSet:
        state = null;
    }
    return state == null ? null : runStateToModel(state);
  }

  static model_health.QueuePressure queuePressureToModel(
    healthpb.QueuePressure qp,
  ) {
    return model_health.QueuePressure(
      queuedTotal: qp.queuedTotal.toInt(),
      queuedAttended: qp.queuedAttended.toInt(),
      queuedUnattended: qp.queuedUnattended.toInt(),
      inFlightRuns: qp.inFlightRuns.toInt(),
      waitingApprovalRuns: qp.waitingApprovalRuns.toInt(),
      unroutableQueued: qp.unroutableQueued.toInt(),
      oldestQueuedAgeMs: qp.hasOldestQueuedAgeMs()
          ? qp.oldestQueuedAgeMs.toInt()
          : null,
      maxConcurrentRuns: qp.maxConcurrentRuns,
      attendedReserveSlots: qp.attendedReserveSlots,
      connectedWorkers: qp.connectedWorkers,
    );
  }

  static model_health.BackendHealth backendHealthToModel(
    healthpb.HealthCheckResponse response, {
    String version = '',
    String schemaVersion = '',
  }) {
    final readiness = decodeClosedEnum(
      message: response,
      fieldNumber: 2,
      unknownValue: model_health.BackendReadinessStatus.unspecified,
      readValue: () => switch (response.readiness) {
        healthpb.ReadinessStatus.READINESS_STATUS_READY =>
          model_health.BackendReadinessStatus.ready,
        healthpb.ReadinessStatus.READINESS_STATUS_STARTING =>
          model_health.BackendReadinessStatus.starting,
        healthpb.ReadinessStatus.READINESS_STATUS_DEGRADED =>
          model_health.BackendReadinessStatus.degraded,
        healthpb.ReadinessStatus.READINESS_STATUS_UNHEALTHY =>
          model_health.BackendReadinessStatus.unhealthy,
        _ => model_health.BackendReadinessStatus.unspecified,
      },
    );
    final components = response.components
        .map((comp) {
          final state = decodeClosedEnum(
            message: comp,
            fieldNumber: 3,
            unknownValue: model_health.ComponentHealthState.unspecified,
            readValue: () => switch (comp.state) {
              healthpb.ComponentHealthState.COMPONENT_HEALTH_STATE_STARTING =>
                model_health.ComponentHealthState.starting,
              healthpb.ComponentHealthState.COMPONENT_HEALTH_STATE_READY =>
                model_health.ComponentHealthState.ready,
              healthpb.ComponentHealthState.COMPONENT_HEALTH_STATE_PAUSED =>
                model_health.ComponentHealthState.paused,
              healthpb.ComponentHealthState.COMPONENT_HEALTH_STATE_DEGRADED =>
                model_health.ComponentHealthState.degraded,
              healthpb.ComponentHealthState.COMPONENT_HEALTH_STATE_ERROR =>
                model_health.ComponentHealthState.error,
              _ => model_health.ComponentHealthState.unspecified,
            },
          );
          final remediation = decodeClosedEnum(
            message: comp,
            fieldNumber: 4,
            unknownValue: model_health.HealthRemediation.unspecified,
            readValue: () => switch (comp.remediation) {
              healthpb.HealthRemediation.HEALTH_REMEDIATION_NONE =>
                model_health.HealthRemediation.none,
              healthpb.HealthRemediation.HEALTH_REMEDIATION_RESTART_MAY_FIX =>
                model_health.HealthRemediation.restartMayFix,
              healthpb.HealthRemediation.HEALTH_REMEDIATION_NEEDS_PERSON =>
                model_health.HealthRemediation.needsPerson,
              _ => model_health.HealthRemediation.unspecified,
            },
          );
          final metrics = <String, int>{
            for (final metric in comp.metrics) metric.key: metric.value.toInt(),
          };
          return model_health.ComponentHealth(
            id: comp.id,
            required: comp.required,
            state: state,
            remediation: remediation,
            reasonCode: comp.reasonCode,
            summary: comp.summary,
            consecutiveFailures: comp.consecutiveFailures,
            metrics: metrics,
            updatedAt: comp.hasUpdatedAt()
                ? comp.updatedAt.toDateTime().toUtc()
                : null,
          );
        })
        .toList(growable: false);

    return model_health.BackendHealth(
      ok: response.ok,
      version: version,
      schemaVersion: schemaVersion,
      readiness: readiness,
      components: components,
      queuePressure: response.hasQueuePressure()
          ? queuePressureToModel(response.queuePressure)
          : null,
      checkedAt: response.hasCheckedAt()
          ? response.checkedAt.toDateTime().toUtc()
          : null,
    );
  }

  /// Telemetry, where the interesting part of the mapping is what does NOT
  /// happen: an unset int64 stays null all the way to the widget instead of
  /// collapsing to protobuf's zero default. `hasX()` is the whole difference
  /// between "no provider reported this" and "this was zero", and the page
  /// draws them differently on purpose.
  static model_telemetry.TelemetrySummary telemetrySummaryToModel(
    telemetrypb.GetTelemetrySummaryResponse response,
  ) {
    final provenance = decodeClosedEnum(
      message: response.tokens,
      fieldNumber: 7,
      unknownValue: model_telemetry.UsageProvenance.unspecified,
      readValue: () => switch (response.tokens.provenance) {
        telemetrypb.UsageProvenance.USAGE_PROVENANCE_PROVIDER_REPORTED =>
          model_telemetry.UsageProvenance.providerReported,
        _ => model_telemetry.UsageProvenance.unspecified,
      },
    );
    return model_telemetry.TelemetrySummary(
      window: model_telemetry.TelemetryWindow(
        days: response.window.days,
        start: response.window.start.toDateTime().toUtc(),
        end: response.window.end.toDateTime().toUtc(),
      ),
      runs: model_telemetry.TelemetryRunTotals(
        total: response.runs.total.toInt(),
        completed: response.runs.completed.toInt(),
        failed: response.runs.failed.toInt(),
        cancelled: response.runs.cancelled.toInt(),
        inFlight: response.runs.inFlight.toInt(),
        averageDurationMs: response.runs.hasAverageDurationMs()
            ? response.runs.averageDurationMs.toInt()
            : null,
        averageQueueWaitMs: response.runs.hasAverageQueueWaitMs()
            ? response.runs.averageQueueWaitMs.toInt()
            : null,
        averageProviderDurationMs: response.runs.hasAverageProviderDurationMs()
            ? response.runs.averageProviderDurationMs.toInt()
            : null,
        averageFirstTokenMs: response.runs.hasAverageFirstTokenMs()
            ? response.runs.averageFirstTokenMs.toInt()
            : null,
      ),
      tokens: model_telemetry.TelemetryTokenTotals(
        inputTokens: response.tokens.hasInputTokens()
            ? response.tokens.inputTokens.toInt()
            : null,
        outputTokens: response.tokens.hasOutputTokens()
            ? response.tokens.outputTokens.toInt()
            : null,
        cacheReadTokens: response.tokens.hasCacheReadTokens()
            ? response.tokens.cacheReadTokens.toInt()
            : null,
        cacheCreationTokens: response.tokens.hasCacheCreationTokens()
            ? response.tokens.cacheCreationTokens.toInt()
            : null,
        runsWithUsage: response.tokens.runsWithUsage.toInt(),
        runsWithoutUsage: response.tokens.runsWithoutUsage.toInt(),
        provenance: provenance,
      ),
      tools: response.tools
          .map(
            (tool) => model_telemetry.TelemetryToolUsage(
              serverName: tool.serverName,
              toolName: tool.toolName,
              calls: tool.calls.toInt(),
              failed: tool.failed.toInt(),
              denied: tool.denied.toInt(),
              averageDurationMs: tool.hasAverageDurationMs()
                  ? tool.averageDurationMs.toInt()
                  : null,
            ),
          )
          .toList(growable: false),
      models: response.models
          .map(
            (model) => model_telemetry.TelemetryModelUsage(
              provider: model.provider,
              model: model.model,
              runs: model.runs.toInt(),
              inputTokens: model.hasInputTokens()
                  ? model.inputTokens.toInt()
                  : null,
              outputTokens: model.hasOutputTokens()
                  ? model.outputTokens.toInt()
                  : null,
              cacheReadTokens: model.hasCacheReadTokens()
                  ? model.cacheReadTokens.toInt()
                  : null,
              cacheCreationTokens: model.hasCacheCreationTokens()
                  ? model.cacheCreationTokens.toInt()
                  : null,
              averageProviderDurationMs: model.hasAverageProviderDurationMs()
                  ? model.averageProviderDurationMs.toInt()
                  : null,
              averageFirstTokenMs: model.hasAverageFirstTokenMs()
                  ? model.averageFirstTokenMs.toInt()
                  : null,
              runsWithoutUsage: model.runsWithoutUsage.toInt(),
            ),
          )
          .toList(growable: false),
      externalAgents: response.externalAgents
          .map(
            (agent) => model_telemetry.TelemetryExternalAgentUsage(
              displayName: agent.displayName,
              endpointHost: agent.endpointHost,
              runs: agent.runs.toInt(),
              inputTokens: agent.hasInputTokens()
                  ? agent.inputTokens.toInt()
                  : null,
              outputTokens: agent.hasOutputTokens()
                  ? agent.outputTokens.toInt()
                  : null,
              cacheReadTokens: agent.hasCacheReadTokens()
                  ? agent.cacheReadTokens.toInt()
                  : null,
              cacheCreationTokens: agent.hasCacheCreationTokens()
                  ? agent.cacheCreationTokens.toInt()
                  : null,
              averageProviderDurationMs: agent.hasAverageProviderDurationMs()
                  ? agent.averageProviderDurationMs.toInt()
                  : null,
              averageFirstTokenMs: agent.hasAverageFirstTokenMs()
                  ? agent.averageFirstTokenMs.toInt()
                  : null,
              runsWithoutUsage: agent.runsWithoutUsage.toInt(),
            ),
          )
          .toList(growable: false),
      automations: model_telemetry.TelemetryAutomationTotals(
        runs: response.automations.runs.toInt(),
        completed: response.automations.completed.toInt(),
        failed: response.automations.failed.toInt(),
        unattendedApprovals: response.automations.unattendedApprovals.toInt(),
      ),
      integrations: model_telemetry.TelemetryIntegrationTotals(
        connected: response.integrations.connected.toInt(),
        revoked: response.integrations.revoked.toInt(),
      ),
      daily: response.daily
          .map(
            (day) => model_telemetry.TelemetryDailyActivity(
              date: day.date,
              runs: day.runs.toInt(),
              toolCalls: day.toolCalls.toInt(),
              inputTokens: day.hasInputTokens()
                  ? day.inputTokens.toInt()
                  : null,
              outputTokens: day.hasOutputTokens()
                  ? day.outputTokens.toInt()
                  : null,
            ),
          )
          .toList(growable: false),
      queuePressure: response.hasQueuePressure()
          ? queuePressureToModel(response.queuePressure)
          : null,
    );
  }

  static model_device.DeviceStatus deviceStatusFromProto(
    devicepb.DeviceRecord record,
  ) {
    return decodeClosedEnum(
      message: record,
      fieldNumber: 6,
      unknownValue: model_device.DeviceStatus.unknown,
      readValue: () => switch (record.status) {
        devicepb.DeviceStatus.DEVICE_STATUS_ACTIVE =>
          model_device.DeviceStatus.active,
        devicepb.DeviceStatus.DEVICE_STATUS_REVOKED =>
          model_device.DeviceStatus.revoked,
        _ => model_device.DeviceStatus.unknown,
      },
    );
  }

  static model_device.DeviceScope deviceScopeFromProto(
    devicepb.DeviceScope scope,
  ) {
    return switch (scope) {
      devicepb.DeviceScope.DEVICE_SCOPE_READ => model_device.DeviceScope.read,
      devicepb.DeviceScope.DEVICE_SCOPE_CHAT => model_device.DeviceScope.chat,
      devicepb.DeviceScope.DEVICE_SCOPE_APPROVALS =>
        model_device.DeviceScope.approvals,
      devicepb.DeviceScope.DEVICE_SCOPE_WORKSPACE =>
        model_device.DeviceScope.workspace,
      devicepb.DeviceScope.DEVICE_SCOPE_DEVICES_MANAGE =>
        model_device.DeviceScope.devicesManage,
      _ => model_device.DeviceScope.unknown,
    };
  }

  static devicepb.DeviceScope deviceScopeToProto(
    model_device.DeviceScope scope,
  ) {
    return switch (scope) {
      model_device.DeviceScope.read => devicepb.DeviceScope.DEVICE_SCOPE_READ,
      model_device.DeviceScope.chat => devicepb.DeviceScope.DEVICE_SCOPE_CHAT,
      model_device.DeviceScope.approvals =>
        devicepb.DeviceScope.DEVICE_SCOPE_APPROVALS,
      model_device.DeviceScope.workspace =>
        devicepb.DeviceScope.DEVICE_SCOPE_WORKSPACE,
      model_device.DeviceScope.devicesManage =>
        devicepb.DeviceScope.DEVICE_SCOPE_DEVICES_MANAGE,
      model_device.DeviceScope.unknown =>
        devicepb.DeviceScope.DEVICE_SCOPE_UNSPECIFIED,
    };
  }

  static model_device.PairedDevice deviceToModel(devicepb.DeviceRecord record) {
    return model_device.PairedDevice(
      deviceId: record.deviceId,
      displayName: record.displayName,
      publicKeyFingerprint: record.publicKeyFingerprint,
      scopes: record.scopes
          .map(deviceScopeFromProto)
          .toList(growable: false),
      status: deviceStatusFromProto(record),
      createdAt: record.hasCreatedAt()
          ? record.createdAt.toDateTime(toLocal: false)
          : DateTime.fromMillisecondsSinceEpoch(0, isUtc: true),
      lastSeenAt: record.hasLastSeenAt()
          ? record.lastSeenAt.toDateTime(toLocal: false)
          : null,
      revokedAt: record.hasRevokedAt()
          ? record.revokedAt.toDateTime(toLocal: false)
          : null,
      revokedReason: record.revokedReason,
    );
  }

  static model_device.DevicePairingChallenge pairingChallengeToModel(
    devicepb.CreatePairingChallengeResponse response,
  ) {
    return model_device.DevicePairingChallenge(
      challengeId: response.challengeId,
      pairingCode: response.pairingCode,
      challengeNonce: Uint8List.fromList(response.challengeNonce),
      displayName: response.displayName,
      scopes: response.scopes
          .map(deviceScopeFromProto)
          .toList(growable: false),
      expiresAt: response.hasExpiresAt()
          ? response.expiresAt.toDateTime(toLocal: false)
          : DateTime.fromMillisecondsSinceEpoch(0, isUtc: true),
    );
  }

  static model_device.PairedDeviceCredential completePairingToModel(
    devicepb.CompletePairingResponse response,
  ) {
    return model_device.PairedDeviceCredential(
      device: deviceToModel(response.device),
      accessToken: response.accessToken,
      tokenExpiresAt: response.hasTokenExpiresAt()
          ? response.tokenExpiresAt.toDateTime(toLocal: false)
          : DateTime.fromMillisecondsSinceEpoch(0, isUtc: true),
      tokenId: response.tokenId,
    );
  }

  static model_device.DeviceTokenRefreshChallenge refreshChallengeToModel(
    devicepb.RequestTokenRefreshChallengeResponse response,
  ) {
    return model_device.DeviceTokenRefreshChallenge(
      challengeId: response.challengeId,
      challengeNonce: Uint8List.fromList(response.challengeNonce),
      expiresAt: response.hasExpiresAt()
          ? response.expiresAt.toDateTime(toLocal: false)
          : DateTime.fromMillisecondsSinceEpoch(0, isUtc: true),
    );
  }

  static model_device.RefreshedDeviceToken refreshedTokenToModel(
    devicepb.RefreshDeviceTokenResponse response,
  ) {
    return model_device.RefreshedDeviceToken(
      accessToken: response.accessToken,
      tokenExpiresAt: response.hasTokenExpiresAt()
          ? response.tokenExpiresAt.toDateTime(toLocal: false)
          : DateTime.fromMillisecondsSinceEpoch(0, isUtc: true),
      tokenId: response.tokenId,
      scopes: response.scopes
          .map(deviceScopeFromProto)
          .toList(growable: false),
    );
  }

  static dynamic _valueToDart(structpb.Value value) {
    switch (value.whichKind()) {
      case structpb.Value_Kind.nullValue:
        return null;
      case structpb.Value_Kind.numberValue:
        return value.numberValue;
      case structpb.Value_Kind.stringValue:
        return value.stringValue;
      case structpb.Value_Kind.boolValue:
        return value.boolValue;
      case structpb.Value_Kind.structValue:
        return structToMap(value.structValue);
      case structpb.Value_Kind.listValue:
        return value.listValue.values.map(_valueToDart).toList();
      case structpb.Value_Kind.notSet:
        return null;
    }
  }

  static String egressDataCategoryToString(
    commonpb.EgressDataCategory category,
  ) {
    switch (category) {
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_CURRENT_MESSAGE:
        return 'current_message';
      case commonpb
          .EgressDataCategory
          .EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY:
        return 'conversation_history';
      case commonpb
          .EgressDataCategory
          .EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL:
        return 'cross_session_recall';
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_MEMORY_PROFILE:
        return 'memory_profile';
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_SKILL_CONTENT:
        return 'skill_content';
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_TOOL_SCHEMAS:
        return 'tool_schemas';
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS:
        return 'tool_arguments';
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_TOOL_RESULTS:
        return 'tool_results';
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_ATTACHMENTS:
        return 'attachments';
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_IMAGES:
        return 'images';
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_AUDIO:
        return 'audio';
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_FILES:
        return 'files';
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_UNSPECIFIED:
        throw StateError('Unspecified egress category cannot be displayed');
    }
    throw StateError('Unknown egress category: $category');
  }

  // ---------------------------------------------------------------------
  // Memory
  //
  // Every enum below is decoded through decodeClosedEnum: a value this build
  // has never heard of arrives as `unspecified` rather than as whichever
  // member happens to sit at that number, so a newer backend can add a state
  // without this client inventing a meaning for it. Timestamps stay null when
  // absent, because "the server did not say when" is not the epoch.
  // ---------------------------------------------------------------------

  static model_memory.MemoryState memoryStateToModel(
    memorypb.ListMemoryStateResponse response,
  ) {
    return model_memory.MemoryState(
      settings: memorySettingsToModel(response.settings),
      persona: memoryPersonaToModel(response.persona),
      profile: memoryProfileToModel(response.profile),
      tiers: response.tiers.map(memoryTierStateToModel).toList(),
      notes: response.notes.map(memoryNoteToModel).toList(),
      candidates: response.candidates.map(memoryCandidateToModel).toList(),
    );
  }

  static model_memory.MemorySettings memorySettingsToModel(
    memorypb.MemorySettings settings,
  ) {
    return model_memory.MemorySettings(
      enabled: settings.enabled,
      autoExtractEnabled: settings.autoExtractEnabled,
      vaultRoot: settings.vaultRoot,
      vaultWritable: settings.vaultWritable,
      unavailableReason: _memoryUnavailableReasonToModel(
        decodeClosedEnum(
          message: settings,
          fieldNumber: 4,
          readValue: () => settings.unavailableReason,
          unknownValue: memorypb
              .MemoryUnavailableReason
              .MEMORY_UNAVAILABLE_REASON_UNSPECIFIED,
        ),
      ),
      parseError: settings.parseError,
      tierToggles: settings.hasTierToggles()
          ? model_memory.MemoryTierToggles(
              personaEnabled: settings.tierToggles.personaEnabled,
              profileEnabled: settings.tierToggles.profileEnabled,
              beliefEnabled: settings.tierToggles.beliefEnabled,
              personaSensitivity: memorySensitivityToModel(
                decodeClosedEnum(
                  message: settings.tierToggles,
                  fieldNumber: 4,
                  readValue: () => settings.tierToggles.personaSensitivity,
                  unknownValue: commonpb
                      .MemorySensitivity
                      .MEMORY_SENSITIVITY_UNSPECIFIED,
                ),
              ),
              profileSensitivity: memorySensitivityToModel(
                decodeClosedEnum(
                  message: settings.tierToggles,
                  fieldNumber: 5,
                  readValue: () => settings.tierToggles.profileSensitivity,
                  unknownValue: commonpb
                      .MemorySensitivity
                      .MEMORY_SENSITIVITY_UNSPECIFIED,
                ),
              ),
            )
          : null,
    );
  }

  static model_memory.MemoryDocument memoryPersonaToModel(
    memorypb.MemoryPersona persona,
  ) {
    return model_memory.MemoryDocument(
      content: persona.content,
      contentHash: persona.contentHash,
      status: _memoryNoteStatusToModel(
        decodeClosedEnum(
          message: persona,
          fieldNumber: 3,
          readValue: () => persona.status,
          unknownValue:
              memorypb.MemoryNoteStatus.MEMORY_NOTE_STATUS_UNSPECIFIED,
        ),
      ),
      updatedAt: persona.hasUpdatedAt()
          ? _timestampToDateTime(persona.updatedAt)
          : null,
      parseError: persona.parseError,
      unavailableReason: _memoryUnavailableReasonToModel(
        decodeClosedEnum(
          message: persona,
          fieldNumber: 6,
          readValue: () => persona.unavailableReason,
          unknownValue: memorypb
              .MemoryUnavailableReason
              .MEMORY_UNAVAILABLE_REASON_UNSPECIFIED,
        ),
      ),
      pinnedTruncated: persona.pinnedTruncated,
      pinnedBytes: persona.pinnedBytes,
      sensitivity: memorySensitivityToModel(
        decodeClosedEnum(
          message: persona,
          fieldNumber: 9,
          readValue: () => persona.sensitivity,
          unknownValue:
              commonpb.MemorySensitivity.MEMORY_SENSITIVITY_UNSPECIFIED,
        ),
      ),
    );
  }

  static model_memory.MemoryDocument memoryProfileToModel(
    memorypb.MemoryProfile profile,
  ) {
    return model_memory.MemoryDocument(
      content: profile.content,
      contentHash: profile.contentHash,
      status: _memoryNoteStatusToModel(
        decodeClosedEnum(
          message: profile,
          fieldNumber: 3,
          readValue: () => profile.status,
          unknownValue:
              memorypb.MemoryNoteStatus.MEMORY_NOTE_STATUS_UNSPECIFIED,
        ),
      ),
      updatedAt: profile.hasUpdatedAt()
          ? _timestampToDateTime(profile.updatedAt)
          : null,
      parseError: profile.parseError,
      unavailableReason: _memoryUnavailableReasonToModel(
        decodeClosedEnum(
          message: profile,
          fieldNumber: 6,
          readValue: () => profile.unavailableReason,
          unknownValue: memorypb
              .MemoryUnavailableReason
              .MEMORY_UNAVAILABLE_REASON_UNSPECIFIED,
        ),
      ),
      pinnedTruncated: profile.pinnedTruncated,
      pinnedBytes: profile.pinnedBytes,
      sensitivity: memorySensitivityToModel(
        decodeClosedEnum(
          message: profile,
          fieldNumber: 9,
          readValue: () => profile.sensitivity,
          unknownValue:
              commonpb.MemorySensitivity.MEMORY_SENSITIVITY_UNSPECIFIED,
        ),
      ),
    );
  }

  static model_memory.MemoryTierState memoryTierStateToModel(
    memorypb.MemoryTierState tier,
  ) {
    return model_memory.MemoryTierState(
      tier: memoryTierToModel(
        decodeClosedEnum(
          message: tier,
          fieldNumber: 1,
          readValue: () => tier.tier,
          unknownValue: commonpb.MemoryTier.MEMORY_TIER_UNSPECIFIED,
        ),
      ),
      enabled: tier.enabled,
      noteCount: tier.noteCount,
      pendingCandidateCount: tier.pendingCandidateCount,
      updatedAt: tier.hasUpdatedAt()
          ? _timestampToDateTime(tier.updatedAt)
          : null,
      unavailableReason: _memoryUnavailableReasonToModel(
        decodeClosedEnum(
          message: tier,
          fieldNumber: 6,
          readValue: () => tier.unavailableReason,
          unknownValue: memorypb
              .MemoryUnavailableReason
              .MEMORY_UNAVAILABLE_REASON_UNSPECIFIED,
        ),
      ),
      parseError: tier.parseError,
    );
  }

  static model_memory.MemoryNote memoryNoteToModel(memorypb.MemoryNote note) {
    return model_memory.MemoryNote(
      noteId: note.noteId,
      path: note.path,
      title: note.title,
      content: note.content,
      contentHash: note.contentHash,
      status: _memoryNoteStatusToModel(
        decodeClosedEnum(
          message: note,
          fieldNumber: 6,
          readValue: () => note.status,
          unknownValue:
              memorypb.MemoryNoteStatus.MEMORY_NOTE_STATUS_UNSPECIFIED,
        ),
      ),
      tier: memoryTierToModel(
        decodeClosedEnum(
          message: note,
          fieldNumber: 7,
          readValue: () => note.tier,
          unknownValue: commonpb.MemoryTier.MEMORY_TIER_UNSPECIFIED,
        ),
      ),
      provenance: note.provenance.map(memoryProvenanceToModel).toList(),
      createdAt: note.hasCreatedAt()
          ? _timestampToDateTime(note.createdAt)
          : null,
      updatedAt: note.hasUpdatedAt()
          ? _timestampToDateTime(note.updatedAt)
          : null,
      parseError: note.parseError,
      unavailableReason: _memoryUnavailableReasonToModel(
        decodeClosedEnum(
          message: note,
          fieldNumber: 12,
          readValue: () => note.unavailableReason,
          unknownValue: memorypb
              .MemoryUnavailableReason
              .MEMORY_UNAVAILABLE_REASON_UNSPECIFIED,
        ),
      ),
      sensitivity: memorySensitivityToModel(
        decodeClosedEnum(
          message: note,
          fieldNumber: 13,
          readValue: () => note.sensitivity,
          unknownValue:
              commonpb.MemorySensitivity.MEMORY_SENSITIVITY_UNSPECIFIED,
        ),
      ),
      currentRevisionId: note.currentRevisionId,
      revisionCount: note.revisionCount,
      supersededByNoteId: note.supersededByNoteId,
      supersededAt: note.hasSupersededAt()
          ? _timestampToDateTime(note.supersededAt)
          : null,
    );
  }

  static model_memory.MemoryCandidate memoryCandidateToModel(
    memorypb.MemoryCandidate candidate,
  ) {
    return model_memory.MemoryCandidate(
      candidateId: candidate.candidateId,
      kind: _memoryCandidateKindToModel(
        decodeClosedEnum(
          message: candidate,
          fieldNumber: 2,
          readValue: () => candidate.kind,
          unknownValue:
              memorypb.MemoryCandidateKind.MEMORY_CANDIDATE_KIND_UNSPECIFIED,
        ),
      ),
      inboxPath: candidate.inboxPath,
      content: candidate.content,
      contentHash: candidate.contentHash,
      state: _memoryCandidateStateToModel(
        decodeClosedEnum(
          message: candidate,
          fieldNumber: 6,
          readValue: () => candidate.state,
          unknownValue:
              memorypb.MemoryCandidateState.MEMORY_CANDIDATE_STATE_UNSPECIFIED,
        ),
      ),
      managed: candidate.managed,
      untracked: candidate.untracked,
      provenance: candidate.provenance.map(memoryProvenanceToModel).toList(),
      promotedNoteId: candidate.promotedNoteId,
      createdAt: candidate.hasCreatedAt()
          ? _timestampToDateTime(candidate.createdAt)
          : null,
      updatedAt: candidate.hasUpdatedAt()
          ? _timestampToDateTime(candidate.updatedAt)
          : null,
      decidedAt: candidate.hasDecidedAt()
          ? _timestampToDateTime(candidate.decidedAt)
          : null,
      parseError: candidate.parseError,
      unavailableReason: _memoryUnavailableReasonToModel(
        decodeClosedEnum(
          message: candidate,
          fieldNumber: 13,
          readValue: () => candidate.unavailableReason,
          unknownValue: memorypb
              .MemoryUnavailableReason
              .MEMORY_UNAVAILABLE_REASON_UNSPECIFIED,
        ),
      ),
      sensitivity: memorySensitivityToModel(
        decodeClosedEnum(
          message: candidate,
          fieldNumber: 16,
          readValue: () => candidate.sensitivity,
          unknownValue:
              commonpb.MemorySensitivity.MEMORY_SENSITIVITY_UNSPECIFIED,
        ),
      ),
      origin: _memoryCandidateOriginToModel(
        decodeClosedEnum(
          message: candidate,
          fieldNumber: 17,
          readValue: () => candidate.origin,
          unknownValue: memorypb
              .MemoryCandidateOrigin
              .MEMORY_CANDIDATE_ORIGIN_UNSPECIFIED,
        ),
      ),
    );
  }

  static model_memory.MemoryNoteRevision memoryNoteRevisionToModel(
    memorypb.MemoryNoteRevision rev,
  ) {
    return model_memory.MemoryNoteRevision(
      revisionId: rev.revisionId,
      noteId: rev.noteId,
      revisionNumber: rev.revisionNumber,
      action: _memoryNoteRevisionActionToModel(
        decodeClosedEnum(
          message: rev,
          fieldNumber: 4,
          readValue: () => rev.action,
          unknownValue: memorypb
              .MemoryNoteRevisionAction
              .MEMORY_NOTE_REVISION_ACTION_UNSPECIFIED,
        ),
      ),
      actorType: rev.actorType,
      preimageHash: rev.preimageHash,
      postimageHash: rev.postimageHash,
      content: rev.content,
      parentRevisionId: rev.parentRevisionId,
      supersedesNoteId: rev.supersedesNoteId,
      reason: rev.reason,
      provenance: rev.provenance.map(memoryProvenanceToModel).toList(),
      createdAt: rev.hasCreatedAt()
          ? _timestampToDateTime(rev.createdAt)
          : null,
    );
  }

  static model_memory.MemoryNoteRevisionsPage memoryNoteRevisionsToModel(
    memorypb.ListMemoryNoteRevisionsResponse response,
  ) {
    return model_memory.MemoryNoteRevisionsPage(
      revisions: response.revisions.map(memoryNoteRevisionToModel).toList(),
      currentRevisionId: response.currentRevisionId,
    );
  }

  static model_memory.MemoryTrace memoryTraceToModel(
    memorypb.MemoryTrace trace,
  ) {
    return model_memory.MemoryTrace(
      traceId: trace.traceId,
      sessionId: trace.sessionId,
      runId: trace.runId,
      eventKind: _memoryTraceEventKindToModel(trace.eventKind),
      sourceKind: _memoryTraceSourceKindToModel(trace.sourceKind),
      reason: trace.reason,
      scoreBucket: _memoryTraceScoreBucketToModel(trace.scoreBucket),
      rank: trace.rank,
      noteId: trace.noteId,
      candidateId: trace.candidateId,
      revisionId: trace.revisionId,
      messageId: trace.messageId,
      toolEvidenceId: trace.toolEvidenceId,
      targetTier: trace.targetTier,
      sensitivity: memorySensitivityToModel(trace.sensitivity),
      destinationKind: trace.destinationKind,
      createdAt: trace.hasCreatedAt()
          ? _timestampToDateTime(trace.createdAt)
          : null,
    );
  }

  static model_memory.MemoryTracesPage memoryTracesPageToModel(
    memorypb.ListMemoryTracesResponse response,
  ) {
    return model_memory.MemoryTracesPage(
      traces: response.traces.map(memoryTraceToModel).toList(),
      nextCursor: response.hasPage() ? response.page.nextCursor : '',
    );
  }

  static memorypb.MemoryTraceEventKind memoryTraceEventKindToProto(
    model_memory.MemoryTraceEventKind kind,
  ) {
    switch (kind) {
      case model_memory.MemoryTraceEventKind.unspecified:
        return memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_UNSPECIFIED;
      case model_memory.MemoryTraceEventKind.retrieved:
        return memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_RETRIEVED;
      case model_memory.MemoryTraceEventKind.injected:
        return memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_INJECTED;
      case model_memory.MemoryTraceEventKind.suppressed:
        return memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_SUPPRESSED;
      case model_memory.MemoryTraceEventKind.extracted:
        return memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_EXTRACTED;
      case model_memory.MemoryTraceEventKind.promoted:
        return memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_PROMOTED;
      case model_memory.MemoryTraceEventKind.rejected:
        return memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_REJECTED;
      case model_memory.MemoryTraceEventKind.superseded:
        return memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_SUPERSEDED;
      case model_memory.MemoryTraceEventKind.reverted:
        return memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_REVERTED;
      case model_memory.MemoryTraceEventKind.deleted:
        return memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_DELETED;
    }
  }

  static model_memory.MemoryTraceEventKind _memoryTraceEventKindToModel(
    memorypb.MemoryTraceEventKind kind,
  ) {
    switch (kind) {
      case memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_RETRIEVED:
        return model_memory.MemoryTraceEventKind.retrieved;
      case memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_INJECTED:
        return model_memory.MemoryTraceEventKind.injected;
      case memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_SUPPRESSED:
        return model_memory.MemoryTraceEventKind.suppressed;
      case memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_EXTRACTED:
        return model_memory.MemoryTraceEventKind.extracted;
      case memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_PROMOTED:
        return model_memory.MemoryTraceEventKind.promoted;
      case memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_REJECTED:
        return model_memory.MemoryTraceEventKind.rejected;
      case memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_SUPERSEDED:
        return model_memory.MemoryTraceEventKind.superseded;
      case memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_REVERTED:
        return model_memory.MemoryTraceEventKind.reverted;
      case memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_DELETED:
        return model_memory.MemoryTraceEventKind.deleted;
      case memorypb.MemoryTraceEventKind.MEMORY_TRACE_EVENT_KIND_UNSPECIFIED:
        return model_memory.MemoryTraceEventKind.unspecified;
    }
    return model_memory.MemoryTraceEventKind.unspecified;
  }

  static model_memory.MemoryTraceSourceKind _memoryTraceSourceKindToModel(
    memorypb.MemoryTraceSourceKind source,
  ) {
    switch (source) {
      case memorypb.MemoryTraceSourceKind.MEMORY_TRACE_SOURCE_KIND_PINNED:
        return model_memory.MemoryTraceSourceKind.pinned;
      case memorypb.MemoryTraceSourceKind.MEMORY_TRACE_SOURCE_KIND_LEXICAL:
        return model_memory.MemoryTraceSourceKind.lexical;
      case memorypb.MemoryTraceSourceKind.MEMORY_TRACE_SOURCE_KIND_CJK:
        return model_memory.MemoryTraceSourceKind.cjk;
      case memorypb.MemoryTraceSourceKind.MEMORY_TRACE_SOURCE_KIND_SEMANTIC:
        return model_memory.MemoryTraceSourceKind.semantic;
      case memorypb.MemoryTraceSourceKind.MEMORY_TRACE_SOURCE_KIND_TOOL_EVIDENCE:
        return model_memory.MemoryTraceSourceKind.toolEvidence;
      case memorypb.MemoryTraceSourceKind.MEMORY_TRACE_SOURCE_KIND_VAULT:
        return model_memory.MemoryTraceSourceKind.vault;
      case memorypb.MemoryTraceSourceKind.MEMORY_TRACE_SOURCE_KIND_UNSPECIFIED:
        return model_memory.MemoryTraceSourceKind.unspecified;
    }
    return model_memory.MemoryTraceSourceKind.unspecified;
  }

  static model_memory.MemoryTraceScoreBucket _memoryTraceScoreBucketToModel(
    memorypb.MemoryTraceScoreBucket bucket,
  ) {
    switch (bucket) {
      case memorypb.MemoryTraceScoreBucket.MEMORY_TRACE_SCORE_BUCKET_HIGH:
        return model_memory.MemoryTraceScoreBucket.high;
      case memorypb.MemoryTraceScoreBucket.MEMORY_TRACE_SCORE_BUCKET_MEDIUM:
        return model_memory.MemoryTraceScoreBucket.medium;
      case memorypb.MemoryTraceScoreBucket.MEMORY_TRACE_SCORE_BUCKET_LOW:
        return model_memory.MemoryTraceScoreBucket.low;
      case memorypb.MemoryTraceScoreBucket.MEMORY_TRACE_SCORE_BUCKET_PINNED:
        return model_memory.MemoryTraceScoreBucket.pinned;
      case memorypb.MemoryTraceScoreBucket.MEMORY_TRACE_SCORE_BUCKET_UNSPECIFIED:
        return model_memory.MemoryTraceScoreBucket.unspecified;
    }
    return model_memory.MemoryTraceScoreBucket.unspecified;
  }

  static model_memory.MessageDeletionResult messageDeletionResultToModel(
    sessionpb.DeleteMessageResponse response,
  ) {
    return model_memory.MessageDeletionResult(
      sessionId: response.sessionId,
      messageId: response.messageId,
      deletedMessageIds: response.deletedMessageIds,
      deletedCandidateCount: response.deletedCandidateCount,
      withdrawnNoteCount: response.withdrawnNoteCount,
    );
  }

  static model_memory.MemoryCandidateOrigin _memoryCandidateOriginToModel(
    memorypb.MemoryCandidateOrigin origin,
  ) {
    switch (origin) {
      case memorypb.MemoryCandidateOrigin.MEMORY_CANDIDATE_ORIGIN_TOOL:
        return model_memory.MemoryCandidateOrigin.tool;
      case memorypb.MemoryCandidateOrigin.MEMORY_CANDIDATE_ORIGIN_AUTO_EXTRACT:
        return model_memory.MemoryCandidateOrigin.autoExtract;
      case memorypb.MemoryCandidateOrigin.MEMORY_CANDIDATE_ORIGIN_EXTERNAL_MCP:
        return model_memory.MemoryCandidateOrigin.externalMcp;
      case memorypb.MemoryCandidateOrigin.MEMORY_CANDIDATE_ORIGIN_UNSPECIFIED:
        return model_memory.MemoryCandidateOrigin.unspecified;
    }
    return model_memory.MemoryCandidateOrigin.unspecified;
  }

  static model_memory.MemoryNoteRevisionAction _memoryNoteRevisionActionToModel(
    memorypb.MemoryNoteRevisionAction action,
  ) {
    switch (action) {
      case memorypb
          .MemoryNoteRevisionAction
          .MEMORY_NOTE_REVISION_ACTION_PROMOTED:
        return model_memory.MemoryNoteRevisionAction.promoted;
      case memorypb
          .MemoryNoteRevisionAction
          .MEMORY_NOTE_REVISION_ACTION_SUPERSEDED:
        return model_memory.MemoryNoteRevisionAction.superseded;
      case memorypb
          .MemoryNoteRevisionAction
          .MEMORY_NOTE_REVISION_ACTION_REVERTED:
        return model_memory.MemoryNoteRevisionAction.reverted;
      case memorypb
          .MemoryNoteRevisionAction
          .MEMORY_NOTE_REVISION_ACTION_RECONCILED:
        return model_memory.MemoryNoteRevisionAction.reconciled;
      case memorypb
          .MemoryNoteRevisionAction
          .MEMORY_NOTE_REVISION_ACTION_UNSPECIFIED:
        return model_memory.MemoryNoteRevisionAction.unspecified;
    }
    return model_memory.MemoryNoteRevisionAction.unspecified;
  }

  static model_memory.MemoryProvenance memoryProvenanceToModel(
    memorypb.MemoryProvenance provenance,
  ) {
    return model_memory.MemoryProvenance(
      kind: _memoryProvenanceKindToModel(
        decodeClosedEnum(
          message: provenance,
          fieldNumber: 1,
          readValue: () => provenance.kind,
          unknownValue:
              memorypb.MemoryProvenanceKind.MEMORY_PROVENANCE_KIND_UNSPECIFIED,
        ),
      ),
      sourceSessionId: provenance.sourceSessionId,
      sourceSessionTitle: provenance.sourceSessionTitle,
      observedAt: provenance.hasObservedAt()
          ? _timestampToDateTime(provenance.observedAt)
          : null,
      withdrawn: provenance.withdrawn,
      withdrawnAt: provenance.hasWithdrawnAt()
          ? _timestampToDateTime(provenance.withdrawnAt)
          : null,
      evidenceCount: provenance.evidenceCount,
    );
  }

  static model_memory.MemoryTier memoryTierToModel(commonpb.MemoryTier tier) {
    switch (tier) {
      case commonpb.MemoryTier.MEMORY_TIER_PERSONA:
        return model_memory.MemoryTier.persona;
      case commonpb.MemoryTier.MEMORY_TIER_PROFILE:
        return model_memory.MemoryTier.profile;
      case commonpb.MemoryTier.MEMORY_TIER_BELIEF:
        return model_memory.MemoryTier.belief;
      case commonpb.MemoryTier.MEMORY_TIER_NOTE:
        return model_memory.MemoryTier.note;
      case commonpb.MemoryTier.MEMORY_TIER_UNSPECIFIED:
        return model_memory.MemoryTier.unspecified;
    }
    return model_memory.MemoryTier.unspecified;
  }

  static commonpb.MemoryTier memoryTierFromModel(model_memory.MemoryTier tier) {
    switch (tier) {
      case model_memory.MemoryTier.persona:
        return commonpb.MemoryTier.MEMORY_TIER_PERSONA;
      case model_memory.MemoryTier.profile:
        return commonpb.MemoryTier.MEMORY_TIER_PROFILE;
      case model_memory.MemoryTier.belief:
        return commonpb.MemoryTier.MEMORY_TIER_BELIEF;
      case model_memory.MemoryTier.note:
        return commonpb.MemoryTier.MEMORY_TIER_NOTE;
      case model_memory.MemoryTier.unspecified:
        return commonpb.MemoryTier.MEMORY_TIER_UNSPECIFIED;
    }
  }

  static model_memory.MemorySensitivity memorySensitivityToModel(
    commonpb.MemorySensitivity sensitivity,
  ) {
    switch (sensitivity) {
      case commonpb.MemorySensitivity.MEMORY_SENSITIVITY_LOCAL_ONLY:
        return model_memory.MemorySensitivity.localOnly;
      case commonpb.MemorySensitivity.MEMORY_SENSITIVITY_REMOTE_OK:
        return model_memory.MemorySensitivity.remoteOk;
      case commonpb.MemorySensitivity.MEMORY_SENSITIVITY_AGENT_SHAREABLE:
        return model_memory.MemorySensitivity.agentShareable;
      case commonpb.MemorySensitivity.MEMORY_SENSITIVITY_UNSPECIFIED:
        return model_memory.MemorySensitivity.unspecified;
    }
    return model_memory.MemorySensitivity.unspecified;
  }

  static commonpb.MemorySensitivity memorySensitivityFromModel(
    model_memory.MemorySensitivity sensitivity,
  ) {
    switch (sensitivity) {
      case model_memory.MemorySensitivity.localOnly:
        return commonpb.MemorySensitivity.MEMORY_SENSITIVITY_LOCAL_ONLY;
      case model_memory.MemorySensitivity.remoteOk:
        return commonpb.MemorySensitivity.MEMORY_SENSITIVITY_REMOTE_OK;
      case model_memory.MemorySensitivity.agentShareable:
        return commonpb.MemorySensitivity.MEMORY_SENSITIVITY_AGENT_SHAREABLE;
      case model_memory.MemorySensitivity.unspecified:
        return commonpb.MemorySensitivity.MEMORY_SENSITIVITY_UNSPECIFIED;
    }
  }

  static commonpb.MemoryControl? memoryControlToProto(
    model_memory.MemoryControl? control,
  ) {
    if (control == null || control.isEmpty) return null;
    final proto = commonpb.MemoryControl();
    if (control.enabled != null) proto.enabled = control.enabled!;
    if (control.personaEnabled != null) {
      proto.personaEnabled = control.personaEnabled!;
    }
    if (control.profileEnabled != null) {
      proto.profileEnabled = control.profileEnabled!;
    }
    if (control.beliefEnabled != null) {
      proto.beliefEnabled = control.beliefEnabled!;
    }
    if (control.recallEnabled != null) {
      proto.recallEnabled = control.recallEnabled!;
    }
    if (control.externalRecallEnabled != null) {
      proto.externalRecallEnabled = control.externalRecallEnabled!;
    }
    if (control.externalDelegationEnabled != null) {
      proto.externalDelegationEnabled = control.externalDelegationEnabled!;
    }
    return proto;
  }

  static model_memory.MemoryControl memoryControlToModel(
    commonpb.MemoryControl control,
  ) {
    return model_memory.MemoryControl(
      enabled: control.hasEnabled() ? control.enabled : null,
      personaEnabled: control.hasPersonaEnabled()
          ? control.personaEnabled
          : null,
      profileEnabled: control.hasProfileEnabled()
          ? control.profileEnabled
          : null,
      beliefEnabled: control.hasBeliefEnabled() ? control.beliefEnabled : null,
      recallEnabled: control.hasRecallEnabled() ? control.recallEnabled : null,
      externalRecallEnabled: control.hasExternalRecallEnabled()
          ? control.externalRecallEnabled
          : null,
      externalDelegationEnabled: control.hasExternalDelegationEnabled()
          ? control.externalDelegationEnabled
          : null,
    );
  }

  static model_memory.SessionMemorySettings sessionMemorySettingsToModel(
    memorypb.SessionMemorySettings settings,
  ) {
    return model_memory.SessionMemorySettings(
      sessionId: settings.sessionId,
      control: settings.hasControl()
          ? memoryControlToModel(settings.control)
          : const model_memory.MemoryControl(),
      updatedAt: settings.hasUpdatedAt()
          ? _timestampToDateTime(settings.updatedAt)
          : null,
    );
  }

  static memorypb.MemorySensitivityTargetKind
  memorySensitivityTargetKindFromModel(
    model_memory.MemorySensitivityTargetKind kind,
  ) {
    switch (kind) {
      case model_memory.MemorySensitivityTargetKind.note:
        return memorypb
            .MemorySensitivityTargetKind
            .MEMORY_SENSITIVITY_TARGET_KIND_NOTE;
      case model_memory.MemorySensitivityTargetKind.persona:
        return memorypb
            .MemorySensitivityTargetKind
            .MEMORY_SENSITIVITY_TARGET_KIND_PERSONA;
      case model_memory.MemorySensitivityTargetKind.profile:
        return memorypb
            .MemorySensitivityTargetKind
            .MEMORY_SENSITIVITY_TARGET_KIND_PROFILE;
      case model_memory.MemorySensitivityTargetKind.unspecified:
        return memorypb
            .MemorySensitivityTargetKind
            .MEMORY_SENSITIVITY_TARGET_KIND_UNSPECIFIED;
    }
  }

  static model_memory.MemorySensitivityTargetKind
  _memorySensitivityTargetKindToModel(
    memorypb.MemorySensitivityTargetKind kind,
  ) {
    switch (kind) {
      case memorypb
          .MemorySensitivityTargetKind
          .MEMORY_SENSITIVITY_TARGET_KIND_NOTE:
        return model_memory.MemorySensitivityTargetKind.note;
      case memorypb
          .MemorySensitivityTargetKind
          .MEMORY_SENSITIVITY_TARGET_KIND_PERSONA:
        return model_memory.MemorySensitivityTargetKind.persona;
      case memorypb
          .MemorySensitivityTargetKind
          .MEMORY_SENSITIVITY_TARGET_KIND_PROFILE:
        return model_memory.MemorySensitivityTargetKind.profile;
      case memorypb
          .MemorySensitivityTargetKind
          .MEMORY_SENSITIVITY_TARGET_KIND_UNSPECIFIED:
        return model_memory.MemorySensitivityTargetKind.unspecified;
    }
    return model_memory.MemorySensitivityTargetKind.unspecified;
  }

  static memorypb.MemorySensitivityDestinationKind
  memorySensitivityDestinationKindFromModel(
    model_memory.MemorySensitivityDestinationKind kind,
  ) {
    switch (kind) {
      case model_memory.MemorySensitivityDestinationKind.remoteModel:
        return memorypb
            .MemorySensitivityDestinationKind
            .MEMORY_SENSITIVITY_DESTINATION_KIND_REMOTE_MODEL;
      case model_memory.MemorySensitivityDestinationKind.channel:
        return memorypb
            .MemorySensitivityDestinationKind
            .MEMORY_SENSITIVITY_DESTINATION_KIND_CHANNEL;
      case model_memory.MemorySensitivityDestinationKind.mcpExport:
        return memorypb
            .MemorySensitivityDestinationKind
            .MEMORY_SENSITIVITY_DESTINATION_KIND_MCP_EXPORT;
      case model_memory.MemorySensitivityDestinationKind.a2a:
        return memorypb
            .MemorySensitivityDestinationKind
            .MEMORY_SENSITIVITY_DESTINATION_KIND_A2A;
      case model_memory.MemorySensitivityDestinationKind.unspecified:
        return memorypb
            .MemorySensitivityDestinationKind
            .MEMORY_SENSITIVITY_DESTINATION_KIND_UNSPECIFIED;
    }
  }

  static model_memory.MemorySensitivityDestinationKind
  _memorySensitivityDestinationKindToModel(
    memorypb.MemorySensitivityDestinationKind kind,
  ) {
    switch (kind) {
      case memorypb
          .MemorySensitivityDestinationKind
          .MEMORY_SENSITIVITY_DESTINATION_KIND_REMOTE_MODEL:
        return model_memory.MemorySensitivityDestinationKind.remoteModel;
      case memorypb
          .MemorySensitivityDestinationKind
          .MEMORY_SENSITIVITY_DESTINATION_KIND_CHANNEL:
        return model_memory.MemorySensitivityDestinationKind.channel;
      case memorypb
          .MemorySensitivityDestinationKind
          .MEMORY_SENSITIVITY_DESTINATION_KIND_MCP_EXPORT:
        return model_memory.MemorySensitivityDestinationKind.mcpExport;
      case memorypb
          .MemorySensitivityDestinationKind
          .MEMORY_SENSITIVITY_DESTINATION_KIND_A2A:
        return model_memory.MemorySensitivityDestinationKind.a2a;
      case memorypb
          .MemorySensitivityDestinationKind
          .MEMORY_SENSITIVITY_DESTINATION_KIND_UNSPECIFIED:
        return model_memory.MemorySensitivityDestinationKind.unspecified;
    }
    return model_memory.MemorySensitivityDestinationKind.unspecified;
  }

  static model_memory.MemorySensitivityOverride
  memorySensitivityOverrideToModel(memorypb.MemorySensitivityOverride row) {
    return model_memory.MemorySensitivityOverride(
      overrideId: row.overrideId,
      targetKind: _memorySensitivityTargetKindToModel(
        decodeClosedEnum(
          message: row,
          fieldNumber: 2,
          readValue: () => row.targetKind,
          unknownValue: memorypb
              .MemorySensitivityTargetKind
              .MEMORY_SENSITIVITY_TARGET_KIND_UNSPECIFIED,
        ),
      ),
      targetId: row.targetId,
      destinationKind: _memorySensitivityDestinationKindToModel(
        decodeClosedEnum(
          message: row,
          fieldNumber: 4,
          readValue: () => row.destinationKind,
          unknownValue: memorypb
              .MemorySensitivityDestinationKind
              .MEMORY_SENSITIVITY_DESTINATION_KIND_UNSPECIFIED,
        ),
      ),
      destination: row.destination,
      allowed: row.allowed,
      createdAt: row.hasCreatedAt()
          ? _timestampToDateTime(row.createdAt)
          : null,
      updatedAt: row.hasUpdatedAt()
          ? _timestampToDateTime(row.updatedAt)
          : null,
    );
  }

  static model_memory.MemoryUnavailableReason _memoryUnavailableReasonToModel(
    memorypb.MemoryUnavailableReason reason,
  ) {
    switch (reason) {
      case memorypb.MemoryUnavailableReason.MEMORY_UNAVAILABLE_REASON_NONE:
        return model_memory.MemoryUnavailableReason.none;
      case memorypb.MemoryUnavailableReason.MEMORY_UNAVAILABLE_REASON_DISABLED:
        return model_memory.MemoryUnavailableReason.disabled;
      case memorypb
          .MemoryUnavailableReason
          .MEMORY_UNAVAILABLE_REASON_VAULT_MISSING:
        return model_memory.MemoryUnavailableReason.vaultMissing;
      case memorypb
          .MemoryUnavailableReason
          .MEMORY_UNAVAILABLE_REASON_VAULT_UNREADABLE:
        return model_memory.MemoryUnavailableReason.vaultUnreadable;
      case memorypb
          .MemoryUnavailableReason
          .MEMORY_UNAVAILABLE_REASON_CONTENT_PARSE_FAILED:
        return model_memory.MemoryUnavailableReason.contentParseFailed;
      case memorypb
          .MemoryUnavailableReason
          .MEMORY_UNAVAILABLE_REASON_CONTENT_TOO_LARGE:
        return model_memory.MemoryUnavailableReason.contentTooLarge;
      case memorypb
          .MemoryUnavailableReason
          .MEMORY_UNAVAILABLE_REASON_UNSPECIFIED:
        return model_memory.MemoryUnavailableReason.unspecified;
    }
    return model_memory.MemoryUnavailableReason.unspecified;
  }

  static model_memory.MemoryNoteStatus _memoryNoteStatusToModel(
    memorypb.MemoryNoteStatus status,
  ) {
    switch (status) {
      case memorypb.MemoryNoteStatus.MEMORY_NOTE_STATUS_MANAGED:
        return model_memory.MemoryNoteStatus.managed;
      case memorypb.MemoryNoteStatus.MEMORY_NOTE_STATUS_UNMANAGED:
        return model_memory.MemoryNoteStatus.unmanaged;
      case memorypb.MemoryNoteStatus.MEMORY_NOTE_STATUS_WITHDRAWN:
        return model_memory.MemoryNoteStatus.withdrawn;
      case memorypb.MemoryNoteStatus.MEMORY_NOTE_STATUS_UNSPECIFIED:
        return model_memory.MemoryNoteStatus.unspecified;
    }
    return model_memory.MemoryNoteStatus.unspecified;
  }

  static model_memory.MemoryCandidateKind _memoryCandidateKindToModel(
    memorypb.MemoryCandidateKind kind,
  ) {
    switch (kind) {
      case memorypb.MemoryCandidateKind.MEMORY_CANDIDATE_KIND_BELIEF:
        return model_memory.MemoryCandidateKind.belief;
      case memorypb.MemoryCandidateKind.MEMORY_CANDIDATE_KIND_PROFILE_EDIT:
        return model_memory.MemoryCandidateKind.profileEdit;
      case memorypb.MemoryCandidateKind.MEMORY_CANDIDATE_KIND_UNSPECIFIED:
        return model_memory.MemoryCandidateKind.unspecified;
    }
    return model_memory.MemoryCandidateKind.unspecified;
  }

  static model_memory.MemoryCandidateState _memoryCandidateStateToModel(
    memorypb.MemoryCandidateState state,
  ) {
    switch (state) {
      case memorypb.MemoryCandidateState.MEMORY_CANDIDATE_STATE_PENDING:
        return model_memory.MemoryCandidateState.pending;
      case memorypb.MemoryCandidateState.MEMORY_CANDIDATE_STATE_PROMOTED:
        return model_memory.MemoryCandidateState.promoted;
      case memorypb.MemoryCandidateState.MEMORY_CANDIDATE_STATE_REJECTED:
        return model_memory.MemoryCandidateState.rejected;
      case memorypb.MemoryCandidateState.MEMORY_CANDIDATE_STATE_WITHDRAWN:
        return model_memory.MemoryCandidateState.withdrawn;
      case memorypb
          .MemoryCandidateState
          .MEMORY_CANDIDATE_STATE_PROFILE_APPLYING:
        return model_memory.MemoryCandidateState.profileApplying;
      case memorypb.MemoryCandidateState.MEMORY_CANDIDATE_STATE_UNSPECIFIED:
        return model_memory.MemoryCandidateState.unspecified;
    }
    return model_memory.MemoryCandidateState.unspecified;
  }

  static model_memory.MemoryProvenanceKind _memoryProvenanceKindToModel(
    memorypb.MemoryProvenanceKind kind,
  ) {
    switch (kind) {
      case memorypb
          .MemoryProvenanceKind
          .MEMORY_PROVENANCE_KIND_PROMOTED_FROM_CANDIDATE:
        return model_memory.MemoryProvenanceKind.promotedFromCandidate;
      case memorypb.MemoryProvenanceKind.MEMORY_PROVENANCE_KIND_USER_AUTHORED:
        return model_memory.MemoryProvenanceKind.userAuthored;
      case memorypb.MemoryProvenanceKind.MEMORY_PROVENANCE_KIND_IMPORTED:
        return model_memory.MemoryProvenanceKind.imported;
      case memorypb.MemoryProvenanceKind.MEMORY_PROVENANCE_KIND_UNSPECIFIED:
        return model_memory.MemoryProvenanceKind.unspecified;
    }
    return model_memory.MemoryProvenanceKind.unspecified;
  }

  // ---------------------------------------------------------------------
  // Audit
  //
  // Every optional field preserves presence strictly (`hasX()`), because an
  // absent human rationale is not the same fact as an empty one, and a zero
  // duration or count is not the same fact as an omitted one. Any state other
  // than PRESENT fails closed and discloses no payload fields.
  // ---------------------------------------------------------------------

  static auditpb.AuditOrder auditOrderToProto(model_audit.AuditOrder order) {
    switch (order) {
      case model_audit.AuditOrder.descending:
        return auditpb.AuditOrder.AUDIT_ORDER_DESCENDING;
      case model_audit.AuditOrder.ascending:
        return auditpb.AuditOrder.AUDIT_ORDER_ASCENDING;
    }
  }

  static model_audit.AuditEntryPage auditPageToModel(
    auditpb.ListAuditEntriesResponse response,
  ) {
    final cursor = response.hasPage() ? response.page.nextCursor : '';
    return model_audit.AuditEntryPage(
      entries: response.entries
          .map(auditEntryToModel)
          .toList(growable: false),
      nextCursor: cursor.isEmpty ? null : cursor,
    );
  }

  static model_audit.AuditEntry auditEntryToModel(auditpb.AuditEntry entry) {
    return model_audit.AuditEntry(
      auditId: entry.auditId,
      correlationId: entry.hasCorrelationId() ? entry.correlationId : null,
      actorType: entry.actorType,
      actorId: entry.hasActorId() ? entry.actorId : null,
      action: entry.action,
      target: entry.hasTarget() ? entry.target : null,
      payload: entry.hasPayload()
          ? auditPayloadToModel(entry.payload)
          : const model_audit.AuditPayload(
              state: model_audit.AuditPayloadState.unspecified,
            ),
      createdAt: entry.hasCreatedAt()
          ? _validatedTimestamp(entry.createdAt)
          : null,
    );
  }

  static model_audit.AuditPayload auditPayloadToModel(
    auditpb.AuditPayload payload,
  ) {
    final state = _auditPayloadStateToModel(
      decodeClosedEnum(
        message: payload,
        fieldNumber: 1,
        readValue: () => payload.state,
        unknownValue:
            auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_UNSPECIFIED,
      ),
    );
    if (state != model_audit.AuditPayloadState.present) {
      return model_audit.AuditPayload(state: state);
    }

    final categories = <model_egress.EgressDataCategory>[];
    var hasUnknownCategory = false;
    for (final rawCategory in payload.egressDataCategories) {
      final mapped = _auditEgressCategoryToModel(rawCategory);
      if (mapped == null) {
        hasUnknownCategory = true;
      } else {
        categories.add(mapped);
      }
    }
    final unknownCategories = payload.unknownFields.getField(23);
    if (unknownCategories != null &&
        (unknownCategories.varints.isNotEmpty ||
            unknownCategories.lengthDelimited.isNotEmpty)) {
      hasUnknownCategory = true;
    }

    return model_audit.AuditPayload(
      state: state,
      toolName: payload.hasToolName() ? payload.toolName : null,
      serverName: payload.hasServerName() ? payload.serverName : null,
      phase: payload.hasPhase() ? payload.phase : null,
      status: payload.hasStatus() ? payload.status : null,
      reason: payload.hasReason() ? payload.reason : null,
      durationMs: payload.hasDurationMs() ? payload.durationMs.toInt() : null,
      errorCode: payload.hasErrorCode() ? payload.errorCode : null,
      provider: payload.hasProvider() ? payload.provider : null,
      displayName: payload.hasDisplayName() ? payload.displayName : null,
      unattended: payload.hasUnattended() ? payload.unattended : null,
      automationId: payload.hasAutomationId() ? payload.automationId : null,
      automationName: payload.hasAutomationName()
          ? payload.automationName
          : null,
      method: payload.hasMethod() ? payload.method : null,
      requestId: payload.hasRequestId() ? payload.requestId : null,
      deletedRuns: payload.hasDeletedRuns()
          ? payload.deletedRuns.toInt()
          : null,
      deletedMessages: payload.hasDeletedMessages()
          ? payload.deletedMessages.toInt()
          : null,
      decisionComment: payload.hasDecisionComment()
          ? payload.decisionComment
          : null,
      decisionCommentTruncated: payload.hasDecisionCommentTruncated()
          ? payload.decisionCommentTruncated
          : null,
      denialReason: payload.hasDenialReason() ? payload.denialReason : null,
      denialReasonTruncated: payload.hasDenialReasonTruncated()
          ? payload.denialReasonTruncated
          : null,
      endpointHost: payload.hasEndpointHost() ? payload.endpointHost : null,
      egressDataCategories: List.unmodifiable(categories),
      hasUnknownEgressDataCategories: hasUnknownCategory,
      egressDecisionVersion: payload.hasEgressDecisionVersion()
          ? payload.egressDecisionVersion
          : null,
      egressConsentGrantedAt: payload.hasEgressConsentGrantedAt()
          ? _validatedTimestamp(payload.egressConsentGrantedAt)
          : null,
      mcpServerTier: payload.hasMcpServerTier() ? payload.mcpServerTier : null,
      mcpServerUrl: payload.hasMcpServerUrl() ? payload.mcpServerUrl : null,
      adopted: payload.hasAdopted() ? payload.adopted : null,
      tokenConfigured: payload.hasTokenConfigured()
          ? payload.tokenConfigured
          : null,
      remoteDiscoveryAttempted: payload.hasRemoteDiscoveryAttempted()
          ? payload.remoteDiscoveryAttempted
          : null,
      discoverySucceeded: payload.hasDiscoverySucceeded()
          ? payload.discoverySucceeded
          : null,
      importedServers: payload.hasImportedServers()
          ? payload.importedServers.toInt()
          : null,
      skippedServers: payload.hasSkippedServers()
          ? payload.skippedServers.toInt()
          : null,
      refusedServers: payload.hasRefusedServers()
          ? payload.refusedServers.toInt()
          : null,
      toolPolicy: payload.hasToolPolicy() ? payload.toolPolicy : null,
      deviceId: payload.hasDeviceId() ? payload.deviceId : null,
      publicKeyFingerprint: payload.hasPublicKeyFingerprint()
          ? payload.publicKeyFingerprint
          : null,
      tokenId: payload.hasTokenId() ? payload.tokenId : null,
      scopes: List.unmodifiable(payload.scopes),
    );
  }

  static model_audit.AuditPayloadState _auditPayloadStateToModel(
    auditpb.AuditPayloadState state,
  ) {
    switch (state) {
      case auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_ABSENT:
        return model_audit.AuditPayloadState.absent;
      case auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_PRESENT:
        return model_audit.AuditPayloadState.present;
      case auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_SCRUBBED:
        return model_audit.AuditPayloadState.scrubbed;
      case auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_UNSPECIFIED:
        return model_audit.AuditPayloadState.unspecified;
    }
    return model_audit.AuditPayloadState.unspecified;
  }

  static model_egress.EgressDataCategory? _auditEgressCategoryToModel(
    commonpb.EgressDataCategory category,
  ) {
    switch (category) {
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_CURRENT_MESSAGE:
        return model_egress.EgressDataCategory.currentMessage;
      case commonpb
          .EgressDataCategory
          .EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY:
        return model_egress.EgressDataCategory.conversationHistory;
      case commonpb
          .EgressDataCategory
          .EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL:
        return model_egress.EgressDataCategory.crossSessionRecall;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_MEMORY_PROFILE:
        return model_egress.EgressDataCategory.memoryProfile;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_SKILL_CONTENT:
        return model_egress.EgressDataCategory.skillContent;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_TOOL_SCHEMAS:
        return model_egress.EgressDataCategory.toolSchemas;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS:
        return model_egress.EgressDataCategory.toolArguments;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_TOOL_RESULTS:
        return model_egress.EgressDataCategory.toolResults;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_ATTACHMENTS:
        return model_egress.EgressDataCategory.attachments;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_IMAGES:
        return model_egress.EgressDataCategory.images;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_AUDIO:
        return model_egress.EgressDataCategory.audio;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_FILES:
        return model_egress.EgressDataCategory.files;
      case commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_UNSPECIFIED:
        return null;
    }
    return null;
  }
}
