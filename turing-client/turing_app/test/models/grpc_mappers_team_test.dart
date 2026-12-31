import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as timestamppb;
import 'package:turing_flutter_app/generated/turing/v1/a2a.pb.dart' as a2apb;
import 'package:turing_flutter_app/generated/turing/v1/common.pb.dart'
    as commonpb;
import 'package:turing_flutter_app/generated/turing/v1/team.pb.dart' as teampb;
import 'package:turing_flutter_app/models/a2a_peer.dart';
import 'package:turing_flutter_app/models/agent_profile.dart';
import 'package:turing_flutter_app/models/grpc_mappers.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';

void main() {
  test('agent profile mapper carries every declared and resolved field', () {
    final model = GrpcMappers.agentProfileToModel(
      teampb.AgentProfile(
        profileId: 'research',
        name: 'Research',
        emoji: '🔬',
        description: 'Researches topics',
        version: '1',
        model: 'qwen2.5:7b',
        resolvedModel: 'qwen2.5:7b',
        tools: ['memory.read', 'files.*'],
        skills: ['research/*'],
        memory:
            teampb.AgentProfileMemoryAccess.AGENT_PROFILE_MEMORY_ACCESS_READ,
        requires: ['memory.read'],
        maxToolCalls: 12,
        effectiveMaxToolCalls: 10,
        workerMaxToolCalls: 10,
        maxToolIterations: 8,
        effectiveMaxToolIterations: 6,
        workerMaxToolIterations: 6,
        revision: 'rev-2',
        enabled: true,
        grantedRevision: 'rev-1',
        state: teampb.AgentProfileState.AGENT_PROFILE_STATE_NEEDS_GRANT,
        resolvedTools: ['memory/read', 'files/read_file'],
        consentTools: ['integrations/github.get_issue'],
        unavailableReasons: ['no live worker serves model qwen2.5:7b'],
        excludedTools: [
          teampb.AgentProfileToolExclusion(
            tool: 'files/write_file',
            reason: 'disabled by policy',
          ),
        ],
        parseError: '',
      ),
    );

    expect(model.profileId, 'research');
    expect(model.name, 'Research');
    expect(model.emoji, '🔬');
    expect(model.description, 'Researches topics');
    expect(model.version, '1');
    expect(model.model, 'qwen2.5:7b');
    expect(model.resolvedModel, 'qwen2.5:7b');
    expect(model.tools, ['memory.read', 'files.*']);
    expect(model.skills, ['research/*']);
    expect(model.memory, AgentProfileMemoryAccess.read);
    expect(model.requires, ['memory.read']);
    expect(model.maxToolCalls, 12);
    expect(model.effectiveMaxToolCalls, 10);
    expect(model.workerMaxToolCalls, 10);
    expect(model.maxToolIterations, 8);
    expect(model.effectiveMaxToolIterations, 6);
    expect(model.workerMaxToolIterations, 6);
    expect(model.isToolCallsClamped, isTrue);
    expect(model.isToolIterationsClamped, isTrue);
    expect(model.revision, 'rev-2');
    expect(model.enabled, isTrue);
    expect(model.grantedRevision, 'rev-1');
    expect(model.grantsCurrentRevision, isFalse);
    expect(model.state, AgentProfileState.needsGrant);
    expect(model.resolvedTools, ['memory/read', 'files/read_file']);
    expect(model.consentTools, ['integrations/github.get_issue']);
    expect(model.unavailableReasons, [
      'no live worker serves model qwen2.5:7b',
    ]);
    expect(model.excludedTools.single.tool, 'files/write_file');
    expect(model.excludedTools.single.reason, 'disabled by policy');
  });

  test('every wire state and memory level has its own model value', () {
    final states = {
      teampb.AgentProfileState.AGENT_PROFILE_STATE_ACTIVE:
          AgentProfileState.active,
      teampb.AgentProfileState.AGENT_PROFILE_STATE_DISABLED:
          AgentProfileState.disabled,
      teampb.AgentProfileState.AGENT_PROFILE_STATE_NEEDS_GRANT:
          AgentProfileState.needsGrant,
      teampb.AgentProfileState.AGENT_PROFILE_STATE_UNAVAILABLE:
          AgentProfileState.unavailable,
      teampb.AgentProfileState.AGENT_PROFILE_STATE_PARSE_ERROR:
          AgentProfileState.parseError,
      teampb.AgentProfileState.AGENT_PROFILE_STATE_UNSPECIFIED:
          AgentProfileState.unknown,
    };
    for (final entry in states.entries) {
      final model = GrpcMappers.agentProfileToModel(
        teampb.AgentProfile(profileId: 'dev', state: entry.key),
      );
      expect(model.state, entry.value, reason: '${entry.key}');
    }
    final levels = {
      teampb.AgentProfileMemoryAccess.AGENT_PROFILE_MEMORY_ACCESS_NONE:
          AgentProfileMemoryAccess.none,
      teampb.AgentProfileMemoryAccess.AGENT_PROFILE_MEMORY_ACCESS_READ:
          AgentProfileMemoryAccess.read,
      teampb.AgentProfileMemoryAccess.AGENT_PROFILE_MEMORY_ACCESS_PROPOSE:
          AgentProfileMemoryAccess.propose,
      teampb.AgentProfileMemoryAccess.AGENT_PROFILE_MEMORY_ACCESS_UNSPECIFIED:
          AgentProfileMemoryAccess.unknown,
    };
    for (final entry in levels.entries) {
      final model = GrpcMappers.agentProfileToModel(
        teampb.AgentProfile(profileId: 'dev', memory: entry.key),
      );
      expect(model.memory, entry.value, reason: '${entry.key}');
    }
  });

  // A newer backend may add a state. This build must never read one it does
  // not know as active, or as any state that would let the user skip a grant.
  test('enum values this build does not know become unknown', () {
    final profile = teampb.AgentProfile(profileId: 'future');
    profile.unknownFields.mergeVarintField(10, Int64(4242));
    profile.unknownFields.mergeVarintField(16, Int64(4242));

    final model = GrpcMappers.agentProfileToModel(profile);

    expect(model.state, AgentProfileState.unknown);
    expect(model.memory, AgentProfileMemoryAccess.unknown);
  });

  test('a profile that never parsed is labelled by its folder', () {
    final model = GrpcMappers.agentProfileToModel(
      teampb.AgentProfile(
        profileId: 'broken',
        state: teampb.AgentProfileState.AGENT_PROFILE_STATE_PARSE_ERROR,
        parseError: 'frontmatter is not valid YAML',
      ),
    );

    expect(model.label, 'broken');
    expect(model.grantsCurrentRevision, isFalse);
    expect(model.usesExternalAgent, isFalse);
  });

  test('agent profile mapper carries remote external_agent fields', () {
    final model = GrpcMappers.agentProfileToModel(
      teampb.AgentProfile(
        profileId: 'architect',
        name: 'Architect',
        externalAgent: 'Claude',
        resolvedExternalAgentId: 'agent_1',
        resolvedExternalAgentName: 'Claude',
        resolvedExternalAgentEndpointHost: 'api.anthropic.com',
        model: 'claude-sonnet-4-5',
        resolvedModel: 'claude-sonnet-4-5',
      ),
    );

    expect(model.usesExternalAgent, isTrue);
    expect(model.externalAgent, 'Claude');
    expect(model.resolvedExternalAgentId, 'agent_1');
    expect(model.resolvedExternalAgentName, 'Claude');
    expect(model.resolvedExternalAgentEndpointHost, 'api.anthropic.com');
  });

  test('maps A2aPeerEgressDestination fields verbatim', () {
    final mapped = GrpcMappers.a2aPeerEgressDestinationToModel(
      commonpb.A2aPeerEgressDestination(
        peerId: 'a2a_1',
        peerName: 'weather-bot',
        displayName: 'Weather Bot',
        endpoint: 'https://weather.example/a2a',
        endpointHost: 'weather.example',
        toolName: 'a2a.weather-bot',
      ),
    );

    expect(mapped.peerId, 'a2a_1');
    expect(mapped.peerName, 'weather-bot');
    expect(mapped.displayName, 'Weather Bot');
    expect(mapped.endpoint, 'https://weather.example/a2a');
    expect(mapped.endpointHost, 'weather.example');
    expect(mapped.toolName, 'a2a.weather-bot');
  });

  test('maps A2aPeer catalog, skills, enums, and timestamps', () {
    final checked = DateTime.utc(2026, 12, 1, 10, 30);
    final created = DateTime.utc(2026, 11, 20, 8, 0);
    final updated = DateTime.utc(2026, 12, 1, 10, 35);
    final catalog = GrpcMappers.a2aPeersCatalogToModel(
      a2apb.ListA2aPeersResponse(
        credentialStorageConfigured: false,
        storageUnconfiguredReason: 'TURING_INTEGRATION_KEY is not set',
        peers: [
          a2apb.A2aPeer(
            peerId: 'a2a_1',
            name: 'weather-bot',
            displayName: 'Weather Bot',
            baseUrl: 'https://weather.example',
            interfaceUrl: 'https://weather.example/a2a/v1',
            endpointHost: 'weather.example',
            description: 'Forecasts and alerts',
            version: '2.1.0',
            protocolVersion: '1.0',
            cardSha256: 'deadbeef',
            skills: [
              a2apb.A2aPeerSkill(
                id: 'forecast',
                name: 'Forecast',
                description: '7-day forecast',
                tags: ['weather', 'daily'],
              ),
            ],
            authScheme: a2apb.A2aAuthScheme.A2A_AUTH_SCHEME_API_KEY,
            authHeader: 'X-Weather-Key',
            credentialHint: '••••9012',
            credentialUnreadable: false,
            enabled: true,
            liveness: a2apb.A2aPeerLiveness.A2A_PEER_LIVENESS_UP,
            statusMessage: 'Healthy',
            toolName: 'a2a.weather-bot',
            toolPolicy: commonpb.ToolPolicy.TOOL_POLICY_APPROVAL_REQUIRED,
            lastCheckedAt: timestamppb.Timestamp.fromDateTime(checked),
            createdAt: timestamppb.Timestamp.fromDateTime(created),
            updatedAt: timestamppb.Timestamp.fromDateTime(updated),
          ),
        ],
      ),
    );

    expect(catalog.credentialStorageConfigured, isFalse);
    expect(
      catalog.storageUnconfiguredReason,
      'TURING_INTEGRATION_KEY is not set',
    );
    final peer = catalog.peers.single;
    expect(peer.peerId, 'a2a_1');
    expect(peer.name, 'weather-bot');
    expect(peer.displayName, 'Weather Bot');
    expect(peer.label, 'Weather Bot');
    expect(peer.baseUrl, 'https://weather.example');
    expect(peer.interfaceUrl, 'https://weather.example/a2a/v1');
    expect(peer.endpointHost, 'weather.example');
    expect(peer.description, 'Forecasts and alerts');
    expect(peer.version, '2.1.0');
    expect(peer.protocolVersion, '1.0');
    expect(peer.cardSha256, 'deadbeef');
    expect(peer.skills.single.id, 'forecast');
    expect(peer.skills.single.name, 'Forecast');
    expect(peer.skills.single.description, '7-day forecast');
    expect(peer.skills.single.tags, ['weather', 'daily']);
    expect(peer.authScheme, A2aAuthScheme.apiKey);
    expect(peer.authHeader, 'X-Weather-Key');
    expect(peer.credentialHint, '••••9012');
    expect(peer.credentialUnreadable, isFalse);
    expect(peer.enabled, isTrue);
    expect(peer.liveness, A2aPeerLiveness.up);
    expect(peer.statusMessage, 'Healthy');
    expect(peer.toolName, 'a2a.weather-bot');
    expect(peer.toolPolicy, ToolPolicy.approvalRequired);
    expect(peer.lastCheckedAt, checked);
    expect(peer.createdAt, created);
    expect(peer.updatedAt, updated);
  });

  test('unknown A2A enum wire values decode safely without guessing', () {
    final peer = a2apb.A2aPeer(peerId: 'a2a_future', name: 'future-peer');
    peer.unknownFields.mergeVarintField(12, Int64(999));
    peer.unknownFields.mergeVarintField(17, Int64(999));
    peer.unknownFields.mergeVarintField(20, Int64(999));

    final mapped = GrpcMappers.a2aPeerToModel(peer);

    expect(mapped.authScheme, A2aAuthScheme.unknown);
    expect(mapped.liveness, A2aPeerLiveness.unknown);
    expect(mapped.toolPolicy, ToolPolicy.unspecified);
    expect(mapped.label, 'future-peer');
    expect(mapped.effectiveToolName, 'a2a.future-peer');
    expect(mapped.lastCheckedAt, isNull);
    expect(
      GrpcMappers.a2aAuthSchemeToProto(A2aAuthScheme.unknown),
      a2apb.A2aAuthScheme.A2A_AUTH_SCHEME_UNSPECIFIED,
    );
    expect(
      GrpcMappers.a2aAuthSchemeToProto(A2aAuthScheme.none),
      a2apb.A2aAuthScheme.A2A_AUTH_SCHEME_NONE,
    );
    expect(
      GrpcMappers.a2aAuthSchemeToProto(A2aAuthScheme.bearer),
      a2apb.A2aAuthScheme.A2A_AUTH_SCHEME_BEARER,
    );
    expect(
      GrpcMappers.a2aAuthSchemeToProto(A2aAuthScheme.apiKey),
      a2apb.A2aAuthScheme.A2A_AUTH_SCHEME_API_KEY,
    );
    expect(
      GrpcMappers.a2aPeerLivenessToModel(
        a2apb.A2aPeerLiveness.A2A_PEER_LIVENESS_DOWN,
      ),
      A2aPeerLiveness.down,
    );
  });

  test('clamping helpers are false unless a live ceiling cuts the request', () {
    final withinCeiling = GrpcMappers.agentProfileToModel(
      teampb.AgentProfile(
        profileId: 'within',
        maxToolCalls: 10,
        effectiveMaxToolCalls: 10,
        workerMaxToolCalls: 16,
        maxToolIterations: 6,
        effectiveMaxToolIterations: 6,
        workerMaxToolIterations: 8,
      ),
    );
    final noLiveWorker = GrpcMappers.agentProfileToModel(
      teampb.AgentProfile(
        profileId: 'offline',
        maxToolCalls: 12,
        maxToolIterations: 8,
      ),
    );
    final workerDefault = GrpcMappers.agentProfileToModel(
      teampb.AgentProfile(
        profileId: 'default',
        effectiveMaxToolCalls: 10,
        workerMaxToolCalls: 10,
        effectiveMaxToolIterations: 6,
        workerMaxToolIterations: 6,
      ),
    );

    expect(withinCeiling.isToolCallsClamped, isFalse);
    expect(withinCeiling.isToolIterationsClamped, isFalse);
    expect(noLiveWorker.isToolCallsClamped, isFalse);
    expect(noLiveWorker.isToolIterationsClamped, isFalse);
    expect(workerDefault.isToolCallsClamped, isFalse);
    expect(workerDefault.isToolIterationsClamped, isFalse);
  });
}
