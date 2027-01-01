package docs

// These witnesses describe the bounded capability named by each table row.
// A status alone proves nothing: every witness must still hold, including the
// positive contracts that justify a pending limitation. See README.md here for
// assurance levels and the reconciliation procedure when implementations move.
func featureStatusClaims() []statusClaim {
	const app = "turing-client/turing_app/"
	const backend = "turing-backend/"
	const orchestrator = backend + "orchestrator-go/internal/"
	const runtime = backend + "agent-runtime-go/internal/"
	const shell = app + "lib/ui/shell/responsive_shell.dart"
	const api = app + "lib/networking/grpc_client.dart"
	const integrations = orchestrator + "service/integrations/"
	const registry = orchestrator + "service/mcpregistry/"
	has := func(file, snippet string) statusEvidence {
		return statusEvidence{path: file, require: snippet}
	}
	function := func(file, name, snippet string) statusEvidence {
		return statusEvidence{path: file, symbol: name, require: snippet}
	}
	remote := []statusEvidence{
		function(runtime+"agent/external_agent.go", "NewExternalAgentProviderFunc", "llm.NewOpenAICompatibleWithLimits("),
		function(runtime+"agent/external_agent.go", "NewExternalAgentProviderFunc", "llm.NewAnthropicWithLimits("),
		function(runtime+"agent/external_agent.go", "NewExternalAgentProviderFunc", "llm.NewGeminiWithLimits("),
		function(runtime+"agent/external_agent.go", "NewExternalAgentProviderFunc", "llm.NewOpenAIResponsesWithLimits("),
		function(runtime+"agent/external_agent.go", "NewExternalAgentProviderFunc", "target.GetContextWindowTokens()"),
		function(runtime+"agent/external_agent.go", "NewExternalAgentProviderFunc", "target.GetMaxOutputTokens()"),
		function(runtime+"agent/general_assistant.go", "providerFor", "a.externalAgents(target)"),
		has("proto/turing/v1/agents.proto", "rpc SetSessionAgent("),
		function(runtime+"agent/external_agent_test.go", "TestExternalAgentProviderResolvesTheNamedKey", `provider.ID() != "openai_compatible"`),
		has(backend+"agent-runtime-go/cmd/runtime/main.go", "executor.SetExternalAgentProvider(agent.NewExternalAgentProviderFunc("),
		has(app+"lib/features/workspace/providers_page.dart", "CloudModelProvidersSection("),
		has(app+"lib/features/workspace/providers_page.dart", "widget.apiClient.getLocalEnginesConfig()"),
		has(app+"lib/features/workspace/cloud_model_providers_section.dart", "widget.apiClient.createExternalAgent("),
		has(app+"lib/features/workspace/cloud_model_providers_section.dart", "widget.apiClient.updateExternalAgent("),
		has(api, "_externalAgents.createExternalAgent("),
		has(api, "_externalAgents.updateExternalAgent("),
		has(orchestrator+"repository/jobs.go", `"externalAgent": resolvedRoute.externalTarget`),
		function(orchestrator+"service/chat/egress.go", "applyRemoteEgress", "req.GetRemoteEgressConsent()"),
		function(orchestrator+"service/chat/egress_test.go", "TestPrepareExternalAgentDisclosureOmitsCrossSessionRecall", "h.chatClient.PrepareRemoteEgress("),
		function(orchestrator+"service/chat/egress_test.go", "TestSendMessageRejectsRemoteRunWithoutConsentBeforePersistence", "codes.FailedPrecondition"),
		has(shell, "SessionAgentBar("),
		has(orchestrator+"app/app.go", "turingv1.RegisterExternalAgentServiceServer(publicServer, agentService)"),
		function(orchestrator+"service/agents/service_test.go", "TestSessionAgentRoundTripThroughTheService", "SetSessionAgent("),
	}
	claims := []statusClaim{
		{"proto-breaking", false, []statusEvidence{
			{path: ".github/workflows/ci.yml", workflowJob: "proto-and-scripts", require: `tools/proto/breaking.sh "origin/${GITHUB_BASE_REF:-main}"`},
			{path: ".github/workflows/ci.yml", workflowJob: "proto-and-scripts", require: `TURING_REQUIRE_BUF=1 go test ./tools/proto -run '^TestBreaking' -count=1`},
			{path: "tools/proto/breaking.sh", pattern: `(?m)^buf breaking "\$ROOT/proto" --against "\$baseline/proto"$`},
			function("tools/proto/breaking_test.go", "TestBreakingCompatibility", `fixture: "removed"`),
			{path: "buf.yaml", yamlPath: "breaking/use", pattern: `^\s*-\s+FILE\s*$`},
		}},
		{"proto-codegen", false, []statusEvidence{
			{path: ".github/workflows/ci.yml", workflowJob: "proto-and-scripts", require: "tools/proto/check.sh"},
			{path: "tools/proto/check.sh", pattern: `(?m)^"\$ROOT/tools/proto/generate\.sh"$`},
			function("tools/docs/status_codegen_test.go", "TestProtoCheckRejectsGeneratedDrift", `protoCheckBehaviorProblem(t, script, changed)`),
		}},
		{"flutter-search", true, []statusEvidence{
			has(shell, "builder: (_) => SearchScreen(apiClient: widget.apiClient,"),
			has(shell, "onSearch: _openSearch"),
			has(app+"lib/features/search/search_screen.dart", "widget.apiClient.searchMessages(query: query, limit: 50)"),
			has(app+"lib/networking/api_client.dart", "Future<List<SearchHit>> searchMessages({required String query, int limit = 50,});"),
			has(api, "await _sessions.searchMessages("),
			has("proto/turing/v1/sessions.proto", "rpc SearchMessages("),
			has(orchestrator+"app/app.go", "turingv1.RegisterSessionServiceServer(publicServer, sessionService)"),
			function(orchestrator+"service/sessions/service.go", "SearchMessages", "s.search.SearchMessages("),
			function(orchestrator+"service/sessions/service.go", "SearchMessages", "s.search.SearchMessageHits("),
			function(orchestrator+"service/sessions/service_test.go", "TestSessionServiceSearchMessagesReturnsGlobalAndScopedResults", "client.SearchMessages("),
			function(orchestrator+"repository/sessions.go", "searchMessagesPredicate", "fts5Phrase(query)"),
			function(orchestrator+"repository/sessions_test.go", "TestSearchMessagesTreatsInputAsLiteralPhrase", "repo.SearchMessages("),
			function(orchestrator+"repository/search_hits.go", "SearchMessageHits", "r.searchMessageHits("),
			function(orchestrator+"repository/search_hits.go", "searchMessageHits", "searchMessagesPredicate("),
			function(orchestrator+"repository/search_hits_test.go", "TestSearchMessageHitsKeepLiteralPhraseInjectionResistance", "repo.SearchMessageHits("),
			has(app+"test/features/search/search_screen_test.dart", "testWidgets('sends a limit of 50 to searchMessages',"),
			has(app+"test/networking/grpc_client_test.dart", "test('searchMessages prefers hits and ignores duplicate messages',"),
			{path: app + "lib/features/search/search_screen.dart", require: "widget.onOpenSession(", absent: "Navigator."},
			has(shell, "onOpenSession: (sessionId) async"),
			has(app+"test/features/search/search_screen_test.dart", "testWidgets('tapping a result opens the exact session ID',"),
			has(app+"test/ui/responsive_shell_backend_test.dart", "testWidgets('search selection stays open until dismissed',"),
		}},
		{"flutter-workspace", true, []statusEvidence{
			has(shell, "case ShellDestination.chats: return _conversation(palette);"),
			has(shell, "child: ChatScreen("),
			{path: app + "lib/ui/shell/shell_destination.dart", require: "implemented: true", absent: "implemented: false"},
			has(app+"test/ui/shell_navigation_test.dart", "testWidgets('every destination opens something real',"),
			has(shell, "widget.apiClient.listSessionPage("),
			has(app+"lib/features/chat/chat_screen.dart", "widget.apiClient.listMessagePage("),
			has(app+"test/ui/responsive_shell_backend_test.dart", "testWidgets('the shell is one surface: conversations beside a chat',"),
		}},
		{"explicit-cancel", true, []statusEvidence{
			has("proto/turing/v1/chat.proto", "rpc CancelRun("),
			has("proto/turing/v1/chat.proto", "rpc GetRunCancellation("),
			has(orchestrator+"app/app.go", "turingv1.RegisterChatServiceServer(publicServer, chatService)"),
			function(orchestrator+"service/chat/explicit_cancel.go", "CancelRun", "s.repo.CancelUserRun("),
			function(orchestrator+"repository/explicit_cancel.go", "CancelUserRun", "cancelRunTx("),
			function(orchestrator+"repository/explicit_cancel.go", "CancelUserRun", "runoutcome.UserCancellation()"),
			function(orchestrator+"repository/explicit_cancel.go", "CancelUserRun", "recordAuditTx("),
			function(orchestrator+"service/chat/explicit_cancel_test.go", "TestExplicitCancelPublicQueuedReplay", "h.chatClient.CancelRun("),
			function(orchestrator+"app/explicit_cancel_test.go", "TestExplicitCancelPublicAuthenticationAndInternalIsolation", "codes.Unauthenticated"),
			function(orchestrator+"app/explicit_cancel_test.go", "TestExplicitCancelAuthenticatedEndToEndLateOutputCannotRevive", "public.CancelRun("),
			function(orchestrator+"service/runtime/cancelled_terminal_exit_test.go", "TestCancelledNewerAttemptRejectsPredecessorTerminalExit", "after.ExecutionActive"),
			has(api, "await _chat.cancelRun("),
			has(api, "await _chat.getRunCancellation("),
			has(app+"lib/features/chat/chat_screen.dart", "RunStopControl("),
			has(app+"lib/features/chat/run_cancellation_controller.dart", "await api.cancelRun("),
			has(app+"test/features/chat_screen_test.dart", "testWidgets('pending Stop survives a tool-separated assistant bubble',"),
		}},
		{"mcp-registry", true, []statusEvidence{
			has(registry+"service.go", "s.repo.RegisterMCPServer(ctx, repository.ImportedMCPServer{"),
			has("proto/turing/v1/mcp.proto", "rpc RegisterMcpServer("),
			has(orchestrator+"app/app.go", "turingv1.RegisterMcpRegistryServiceServer(publicServer, mcpregistrysvc.NewPublicServer(mcpRegistryService))"),
			has(app+"lib/features/workspace/workspace_pages.dart", "await widget.apiClient.registerMcpServer("),
			has(api, "await _mcpRegistry.registerMcpServer("),
			function(registry+"register_test.go", "TestRegisterMcpServerArrivesDisabledWithDerivedTierAndSealedToken", "RegisterMcpServer("),
		}},
		{"mcp-lifecycle", true, []statusEvidence{
			// The dual-era lifecycle itself: both pinned revisions, the
			// handshake/discovery paths on both clients, opt-in inline Tasks,
			// and the transport header rules on both bundled servers.
			has(backend+"mcpwire/mcpwire.go", `ProtocolVersion = "2025-11-25"`),
			has(backend+"mcpwire/mcpwire.go", `ModernProtocolVersion = "2026-07-28"`),
			has(backend+"mcpwire/mcpwire.go", `MethodServerDiscover = "server/discover"`),
			has(backend+"mcpwire/mcpwire.go", `TasksExtensionKey = "io.modelcontextprotocol/tasks"`),
			has(backend+"mcpwire/mcpwire.go", `AcceptHeader = "application/json, text/event-stream"`),
			function(registry+"tasks.go", "executeInlineTask", "s.repo.CreateMCPInlineTask("),
			function(registry+"deferred.go", "StartDeferredPoller", "s.runDeferredPollerLoop(ctx, kick)"),
			has("proto/turing/v1/mcp.proto", "rpc ListRemoteOperations("),
			has(app+"lib/features/chat/remote_operation_card.dart", "class RemoteOperationCard"),
			function(orchestrator+"service/inboundmcp/tasks.go", "handleTasksGet", "client.HasScope(repository.InboundMCPScopeTasksRead)"),
			has(registry+"modern_protocol_test.go", "TestRegistryClientDualEraMatrixAgainstStockSDKPeers"),
			has(registry+"inline_tasks_test.go", "TestInlineTasksFullLifecyclePollingSealingAndRedaction"),
			function(backend+"mcpwire/mcpwire.go", "NegotiatedVersion", "ErrUnsupportedProtocolVersion"),
			function(backend+"mcpwire/mcpwire.go", "ReadResponseMessage", "readSSEResponse(limited, maxBytes)"),
			function(runtime+"mcp/client.go", "ListTools", `c.request(ctx, "tools/list", params)`),
			function(runtime+"mcp/client.go", "CallTool", `c.request(ctx, "tools/call", params)`),
			function(runtime+"mcp/client.go", "ensureInitialized", "mcpwire.MethodInitialize"),
			function(runtime+"mcp/client.go", "ensureInitialized", "mcpwire.NotificationInitialized"),
			function(runtime+"mcp/client.go", "Ping", "mcpwire.MethodPing"),
			function(runtime+"mcp/client.go", "notifyCancelled", "mcpwire.NotificationCancelled"),
			function(registry+"client.go", "ensureInitialized", "mcpwire.MethodInitialize"),
			function(registry+"client.go", "ensureInitialized", "mcpwire.NotificationInitialized"),
			// The status row and the guide both claim cancellation on *both*
			// client paths, so the registry half needs its own witness: without
			// one that half could be deleted without failing this guard.
			function(registry+"client.go", "notifyCancelled", "mcpwire.NotificationCancelled"),
			function(backend+"mcpwire/connection.go", "CancelledMidRequest", "method != MethodInitialize"),
			has(registry+"lifecycle_test.go", "TestCancellingADispatchNotifiesThePeerWithTheSameRequestID"),
			has(registry+"lifecycle_test.go", "TestCancellingADispatchMidStreamStillNotifiesThePeer"),
			has(runtime+"mcp/lifecycle_test.go", "TestCancellingACallMidStreamStillNotifiesTheServer"),
			// Behavioural evidence in both directions, against the pinned
			// official SDK rather than against Turing's own fixtures.
			function(runtime+"mcp/client_test.go", "TestListToolsPaginatesInOrder", "client.ListTools("),
			function(runtime+"mcp/conformance_test.go", "TestRuntimeClientInitializesDiscoversAndCallsAStockServer", "client.ListTools("),
			function(registry+"conformance_test.go", "TestRegistryClientInitializesAndDiscoversAgainstAStockServer", "listTools(context.Background())"),
			function(backend+"mcp-files/cmd/server/conformance_test.go", "TestAStockClientInitializesDiscoversAndCallsASafeTool", "session.ListTools("),
			function(backend+"mcp-system/cmd/server/conformance_test.go", "TestAStockClientInitializesDiscoversAndCallsASafeTool", "session.ListTools("),
			function(backend+"mcp-files/cmd/server/conformance_test.go", "TestAStockClientCannotMutateWithoutAnApproval", "session.CallTool("),
			// A stock client must be able to READ a completed call's answer,
			// not merely have the call succeed.
			has(backend+"mcp-system/cmd/server/conformance_test.go", "len(result.Content) == 0 && result.StructuredContent == nil"),
			has(backend+"mcp-files/cmd/server/conformance_test.go", "TestAStockClientReadsTheResultOfACompletedToolCall"),
			// The unwrap moved into a helper both client paths call, so the
			// witness follows it there and a second one pins that the
			// third-party path applies the same rule.
			function(runtime+"mcp/client.go", "unwrapCallToolResult", `result["structuredContent"].(map[string]any)`),
			function(runtime+"mcp/registry_client.go", "CallToolWithCallerApproval", "unwrapCallToolResult(result)"),
			// Redirect refusal is a documented security control; witnessing the
			// symbol means moving it fails a guard rather than silently making
			// the guide stale, which is how it drifted once already.
			function(runtime+"mcp/client.go", "NewClient", "egress.NoRedirectClient"),
			function(registry+"client.go", "newMCPClient", "egress.NoRedirectClient"),
			// Both per-operation call sites release the session they opened. The
			// conformance suite proves the discovery path behaviourally against
			// the real SDK server; these back-stop deletion of either line.
			function(registry+"service.go", "discover", "go peer.releaseSession()"),
			function(registry+"call.go", "CallTool", "go peer.releaseSession()"),
		}},
		{"remote-model-routing", true, remote},
		{"agent-harnesses", false, []statusEvidence{
			has("proto/turing/v1/harnesses.proto", "rpc SetSessionAgentHarness("),
			has(orchestrator+"app/app.go", "turingv1.RegisterAgentHarnessServiceServer(publicServer, agentHarnessService)"),
			function(orchestrator+"service/harnesses/service.go", "SetSessionAgentHarness", "s.repo.SetSessionAgentHarness("),
			function(runtime+"agent/harness.go", "SetHarnessRegistry", "a.harnesses = registry"),
			has(app+"lib/features/workspace/providers_page.dart", "CloudAgentHarnessesSection("),
			has(app+"lib/features/workspace/session_agent_bar.dart", "widget.apiClient.setSessionAgentHarness("),
			function(backend+"tests/providers_and_harnesses_e2e_test.go", "TestProvidersAndHarnessesACPLifecycleSecurityCancelAndDeletion", "SetSessionAgentHarness("),
		}},
		{"agent-delegation", true, []statusEvidence{
			has("proto/turing/v1/a2a.proto", "rpc CallA2aTool("),
			has(orchestrator+"app/app.go", "turingv1.RegisterA2AServiceServer(publicServer, a2asvc.NewPublicServer(a2aService))"),
			has(orchestrator+"app/app.go", "turingv1.RegisterA2AServiceServer(internalServer, a2asvc.NewInternalServer(a2aService))"),
			function(orchestrator+"service/a2a/call.go", "CallA2ATool", "s.validateA2ADecision("),
			function(orchestrator+"service/a2a/call.go", "CallA2ATool", "s.approvals.ConsumeApprovalForThirdParty("),
			function(orchestrator+"service/a2a/call.go", "CallA2ATool", "backendegress.FrameRetrievedContent("),
			function(orchestrator+"service/a2a/transport.go", "clientFor", "backendegress.ResolvePublicAddress("),
			function(orchestrator+"service/a2a/transport.go", "clientFor", "backendegress.NoRedirectClient("),
			function(orchestrator+"service/a2a/service_test.go", "TestCallA2AToolPollingFramingRedactionCancelAndGates", "f.server.CallA2ATool("),
			function(orchestrator+"service/a2a/service_test.go", "TestAgentCardSecurityRejectsCrossOriginRedirectsAndOversizedBodies", "f.server.RegisterA2APeer("),
			function(runtime+"agent/general_assistant.go", "discoverTools", "a.tools.A2ATools"),
			has(app+"lib/features/workspace/a2a_peers_section.dart", "class A2aPeersSection"),
			has(orchestrator+"app/app.go", "turingv1.RegisterInboundA2AServiceServer(publicServer, inboundA2AService)"),
			function(orchestrator+"service/inbounda2a/http.go", "Handler", `mux.HandleFunc("/message:send", s.handleMessageSend)`),
			function(orchestrator+"service/team/call.go", "CallTeamTool", "if toolName == askToolName"),
		}},
		{"github-tools", true, []statusEvidence{
			{path: integrations + "providers.go", pattern: `(?s)kind:\s+turingv1\.IntegrationProvider_INTEGRATION_PROVIDER_GITHUB,\s+storageKey:[^}]+?supported:\s+true,`},
			function(integrations+"tools.go", "ListIntegrationTools", `liveByProvider[set.provider]`),
			function(integrations+"call.go", "CallIntegrationTool", "s.callGitHubGuarded("),
			has("proto/turing/v1/integrations.proto", "rpc CallIntegrationTool("),
			has(orchestrator+"app/app.go", "turingv1.RegisterIntegrationServiceServer(internalServer, integrationsvc.NewInternalServer(integrationService))"),
			function(integrations+"consumer_test.go", "TestGitHubCredentialTravelsOnlyInAuthorizationHeader", "server.callGitHub("),
			function(integrations+"consumer_test.go", "TestZeroConnectionsZeroToolsThenConnectRevokeReconnect", "server.ListIntegrationTools("),
			function(integrations+"call.go", "CallIntegrationTool", "s.approvals.ConsumeApprovalForThirdParty("),
			function(integrations+"call.go", "CallIntegrationTool", "s.validateIntegrationDecisionForEndpoint("),
			function(integrations+"call.go", "validateIntegrationDecisionForEndpoint", "s.repo.RunAllowsIntegration("),
			function(integrations+"consumer_test.go", "TestIntegrationDispatchRequiresAllFourDecisionLegsBeforeNetwork", "server.CallIntegrationTool("),
			function(integrations+"consumer_test.go", "TestIntegrationWriteRequiresOneArgumentBoundApprovalIncludingConnectionID", "CallIntegrationTool("),
			has(registry+"service.go", `if req.GetServerName() == "integrations" && policy == "safe" && !toolpolicy.ToolReadOnly(req.GetServerName(), req.GetToolName())`),
			function(registry+"pseudo_policy_test.go", "TestUpdateToolPolicyByNameGuardsRoundTripsAndNotifies", "UpdateToolPolicyByName("),
		}},
		{"other-integration-tools", true, []statusEvidence{
			{path: integrations + "tools.go", symbol: "lookupIntegrationTool", require: "range providerToolSets"},
			function(integrations+"call.go", "CallIntegrationTool", "s.repo.GetSealedIntegrationCredential("),
			{path: orchestrator + "repository/integrations.go", symbol: "GetSealedIntegrationCredential", pattern: `\bprovider\s*=\s*\?`},
			function(integrations+"service.go", "ConnectAccount", "if !entry.supported { return nil, status.Errorf(codes.FailedPrecondition,"),
			function(integrations+"powerless_test.go", "TestPowerlessConnectionsRefusedBeforeSideEffectsIncludingDirectRPC", "client.ConnectAccount("),
			function(integrations+"powerless_test.go", "TestLegacyPowerlessConnectionsSurviveReopenAndExplicitCleanup", "server.RevokeConnection("),
			function(integrations+"powerless_test.go", "TestLegacyPowerlessRowsCannotDispatchTools", "server.CallIntegrationTool("),
			function(integrations+"oauth_clients.go", "BeginOAuthAuthorization", "GeneratePKCE("),
			function(integrations+"local_imports.go", "RollbackLocalImport", "s.repo.RollbackLocalImport("),
			function(integrations+"lifecycle.go", "PropagateConnectorSourceDeletion", "s.repo.PropagateConnectorSourceDeletion("),
			function(integrations+"google_workspace_test.go", "TestGoogleWorkspaceProductSeparatedScopesAndIndependentRevocation", "server.RevokeConnection("),
			function(integrations+"google_workspace_test.go", "TestGoogleCalendarToolsCRUDPrivateSensitivityAndApprovalPreview", "repo.IntegrationApprovalRender("),
			function(integrations+"google_workspace_test.go", "TestGoogleDriveToolsMetadataDocsExportTextSliceAndRestrictions", "server.CallIntegrationTool("),
			function(integrations+"m365_test.go", "TestMicrosoft365EntraOAuthTenantValidationScopeSnapshotsAndRetention", "server.CompleteOAuthAuthorization("),
			function(integrations+"m365_test.go", "TestMicrosoft365ToolsMailCalendarOneDriveSensitivityAndApproval", "repo.IntegrationApprovalRender("),
			function(integrations+"slack_account_test.go", "TestSlackAccountConnectorStrictIsolationFromChannelGateway", "server.repo.CreateChannelBinding("),
			function(integrations+"slack_account_test.go", "TestSlackAccountOAuthToolsApprovalPreviewPrivateSensitivityAndSourceDeletion", "server.PropagateConnectorSourceDeletion("),
		}},
		{"mobile-client", true, []statusEvidence{
			has(app+"android/app/src/main/AndroidManifest.xml", "android.permission.INTERNET"),
			has(app+"lib/networking/tls_config.dart", "class TuringTlsConfig"),
			has(app+"lib/networking/tls_config.dart", "buildChannelCredentials("),
			has(app+"lib/networking/ed25519.dart", "devicePairingSignPayload("),
			has(app+"lib/networking/ed25519.dart", "deviceRefreshSignPayload("),
			has(app+"lib/networking/auth_storage.dart", "abstract interface class TlsTrustStorage"),
			has(app+"lib/networking/auth_storage.dart", "abstract interface class PairedDeviceStorage"),
			has(app+"lib/networking/device_auth_controller.dart", "pairThisDevice("),
			has(app+"lib/networking/device_auth_controller.dart", "refreshIfNeeded("),
			has(api, "_devices.completePairing("),
			has(api, "_devices.requestTokenRefreshChallenge("),
			has(api, "_devices.refreshDeviceToken("),
			has(app+"lib/features/settings/device_pairing_sheet.dart", "class DevicePairingDialog"),
			has(shell, "constraints.maxWidth < compactBreakpoint"),
			has(shell, "didChangeAppLifecycleState("),
			has(app+"lib/features/chat/chat_screen.dart", "didChangeAppLifecycleState("),
			has(app+"test/platform/mobile_packaging_test.dart", "test("),
			has(app+"test/networking/tls_config_test.dart", "test("),
			has(app+"test/networking/ed25519_test.dart", "test("),
			has(app+"test/features/mobile_pairing_ux_test.dart", "testWidgets("),
			has(app+"test/features/mobile_lifecycle_parity_test.dart", "testWidgets("),
		}},
		{"mobile-reachability", true, []statusEvidence{
			{path: backend + "infra/docker-compose.yml", yamlPath: "services/turing-orchestrator/ports", pattern: `^\s*-\s+127\.0\.0\.1:\$\{ORCHESTRATOR_PUBLIC_PORT:-3000\}:\$\{ORCHESTRATOR_PUBLIC_PORT:-3000\}\s*$`},
			has(orchestrator+"app/app.go", "auth.UnaryInterceptor(cfg.ClientAPIKey, publicAuth)"),
			has(orchestrator+"app/app.go", "turingv1.RegisterDeviceServiceServer(publicServer, deviceService)"),
			has(orchestrator+"app/app.go", "RestrictClientKeyToLoopback: publicTLSConfig != nil"),
			has(orchestrator+"app/app.go", "relaybridgesvc.New("),
			function(orchestrator+"config/tls.go", "PublicTLSConfig", "BuildPublicTLSConfig("),
			function(orchestrator+"auth/interceptor.go", "UnaryInterceptor", "TokenMatches(token, requiredToken)"),
			has(backend+"orchestrator-go/cmd/server/main.go", `net.Listen("tcp", fmt.Sprintf(":%d", cfg.PublicPort))`),
			function(backend+"internal/blindrelay/crypto.go", "SealEnvelope", "gcm.Seal("),
			function(backend+"internal/blindrelay/crypto.go", "OpenEnvelope", "gcm.Open("),
			function(backend+"internal/blindrelay/tunnel.go", "EncodeTunnelRequest", "ValidateTunnelRequest("),
			function(orchestrator+"service/relaybridge/grpc_dispatch.go", "InvokeUnary", "d.conn.Invoke("),
			function(backend+"internal/blindrelay/interop_vectors_test.go", "TestCrossLanguageInteropVectors", "OpenEnvelope("),
			has(app+"lib/networking/blind_relay_crypto.dart", "sealEnvelope("),
			has(app+"lib/networking/blind_relay_crypto.dart", "openEnvelope("),
			has(app+"lib/networking/blind_relay_client.dart", "class BlindRelayClient"),
			has(app+"lib/networking/blind_relay_grpc_channel.dart", "class BlindRelayGrpcChannel"),
			has(app+"lib/networking/auth_storage.dart", "abstract interface class BlindRelayStorage"),
			has(app+"lib/features/settings/private_relay_section.dart", "class PrivateRelaySection"),
			has(app+"lib/ui/shell/responsive_shell.dart", "Key('shell-relay-status-banner')"),
			has(app+"test/networking/blind_relay_crypto_test.dart", "test("),
			has(app+"test/networking/blind_relay_transport_test.dart", "test("),
			has(app+"test/features/private_relay_ux_test.dart", "testWidgets("),
		}},
	}
	addEvidence := func(id string, evidence ...statusEvidence) {
		for i := range claims {
			if claims[i].id == id {
				claims[i].evidence = append(claims[i].evidence, evidence...)
				return
			}
		}
		panic("unknown status claim: " + id)
	}
	for _, method := range []struct{ dart, goName string }{
		{"getSessionAgent", "GetSessionAgent"},
		{"setSessionAgent", "SetSessionAgent"},
		{"clearSessionAgent", "ClearSessionAgent"},
	} {
		addEvidence("remote-model-routing",
			has(app+"lib/features/workspace/session_agent_bar.dart", "widget.apiClient."+method.dart+"("),
			has(api, "_externalAgents."+method.dart+"("),
			function(orchestrator+"service/agents/service.go", method.goName, "s.repo."+method.goName+"("),
		)
	}
	// Read-side wiring for every current workspace surface, not the enum's
	// implemented flag. Page tests exercise these calls through fake APIs; the
	// normal Flutter/Go suites remain the behavioral gates.
	for _, page := range []struct{ destination, class, file, method, client, service, testFile string }{
		{"skills", "SkillsPage", "skills_page.dart", "listSkills", "_skills", "Skill", "skills_test.dart"},
		{"memory", "MemoryPage", "memory_page.dart", "listMemoryState", "_memory", "Memory", "memory_test.dart"},
		{"integrations", "IntegrationsPage", "integrations_page.dart", "listConnections", "_integrations", "Integration", "integrations_test.dart"},
		{"mcps", "McpsPage", "workspace_pages.dart", "listMcpServers", "_mcpRegistry", "McpRegistry", "mcps_test.dart"},
		{"automations", "AutomationsPage", "automations_page.dart", "listAutomations", "_automations", "Automation", "automations_test.dart"},
		{"providers", "ProvidersPage", "providers_page.dart", "getLocalEnginesConfig", "_sessions", "Session", "providers_page_test.dart"},
		{"agents", "AgentsPage", "agents_page.dart", "listAgents", "_sessions", "Session", "agents_test.dart"},
		{"telemetry", "TelemetryPage", "telemetry_page.dart", "getTelemetrySummary", "_telemetry", "Telemetry", "telemetry_test.dart"},
		{"audit", "AuditPage", "audit_page.dart", "listAuditEntries", "_audit", "Audit", "audit_test.dart"},
	} {
		addEvidence("flutter-workspace",
			has(shell, "case ShellDestination."+page.destination+": return "+page.class+"(apiClient: widget.apiClient"),
			has(app+"lib/features/workspace/"+page.file, "widget.apiClient."+page.method+"("),
			has(orchestrator+"app/app.go", "turingv1.Register"+page.service+"ServiceServer(publicServer,"),
			has(app+"test/ui/"+page.testFile, "testWidgets("),
			has(app+"test/ui/"+page.testFile, page.class+"("),
		)
		if page.method != "getLocalEnginesConfig" {
			addEvidence("flutter-workspace", has(api, page.client+"."+page.method+"("))
		} else {
			addEvidence("flutter-workspace", has(api, "_sessions.getConfig("))
		}
	}
	for _, operation := range []struct{ method, rpc, implementation, testFile, testName string }{
		{"reimportMcpJson", "ReimportMcpJson", "s.ReimportConfiguredJSON(", "reimport_rpc_test.go", "TestReimportMcpJsonRPCMapsReportFieldsAndSortsRefused"},
		{"setMcpServerEnabled", "SetMcpServerEnabled", "s.repo.SetMCPServerEnabled(", "blank_url_enable_test.go", "TestSetMcpServerEnabledStillWorksForBundledServer"},
		{"rotateMcpServerToken", "RotateMcpServerToken", "s.repo.ReplaceMCPServerToken(", "rotate_test.go", "TestRotateMcpServerTokenSealsWithServerNameAsAAD"},
		{"updateMcpToolPolicy", "UpdateMcpToolPolicy", "s.repo.SetMCPToolPolicy(", "policy_notify_order_test.go", "TestUpdateMcpToolPolicyNotifiesRegistryChangeOnSuccess"},
	} {
		addEvidence("mcp-registry",
			has(app+"lib/features/workspace/workspace_pages.dart", "widget.apiClient."+operation.method+"("),
			has(api, "_mcpRegistry."+operation.method+"("),
			has("proto/turing/v1/mcp.proto", "rpc "+operation.rpc+"("),
			has(registry+"service.go", operation.implementation),
			function(registry+operation.testFile, operation.testName, operation.rpc+"("),
		)
	}
	// Every one of the four transports now carries the lifecycle rather than
	// lacking it. The previous rows asserted the *absence* of "initialize" here
	// and forced this claim to pending; they are replaced by the positive
	// contract, not deleted to make room for a nicer status.
	for _, file := range []string{runtime + "mcp/client.go", registry + "client.go", backend + "mcp-files/cmd/server/main.go", backend + "mcp-system/cmd/server/main.go"} {
		addEvidence("mcp-lifecycle",
			has(file, `"tools/list"`),
			has(file, `"tools/call"`),
		)
	}
	// mcp-files takes the revision from the shared mcpwire constant, so the
	// compiler keeps it in step; mcp-system is a standalone module and keeps its
	// own literal. Each is witnessed as it actually is.
	addEvidence("mcp-lifecycle",
		has(backend+"mcp-files/cmd/server/lifecycle.go", "supportedProtocolVersion = mcpwire.ProtocolVersion"),
		has(backend+"mcp-files/cmd/server/lifecycle.go", "modernProtocolVersion = mcpwire.ModernProtocolVersion"),
		has(backend+"mcp-system/cmd/server/lifecycle.go", `supportedProtocolVersion = "2025-11-25"`),
		has(backend+"mcp-system/cmd/server/lifecycle.go", `modernProtocolVersion = "2026-07-28"`),
	)
	for _, server := range []string{backend + "mcp-files/cmd/server/", backend + "mcp-system/cmd/server/"} {
		addEvidence("mcp-lifecycle",
			function(server+"lifecycle.go", "checkTransportHeaders", "http.StatusBadRequest"),
			function(server+"lifecycle.go", "checkTransportHeaders", "http.StatusForbidden"),
			// The Accept rule is documented in the behaviour table, so it is
			// witnessed like the sibling header rules beside it.
			function(server+"lifecycle.go", "checkTransportHeaders", `strings.ToLower(r.Header.Get("Accept"))`),
			function(server+"lifecycle.go", "initializeResult", `"capabilities":    map[string]any{"tools": map[string]any{}}`),
			function(server+"lifecycle.go", "validateInitializeParams", `jsonrpc.InvalidParams(req.ID, "protocolVersion must be a string")`),
			has(server+"main.go", `case "initialize":`),
			has(server+"main.go", `case "notifications/initialized":`),
			has(server+"main.go", `case "notifications/cancelled":`),
			has(server+"main.go", `case "ping":`),
			has(server+"lifecycle_test.go", "TestInitializeNegotiatesTheSupportedRevisionAndAdvertisesOnlyTools"),
			function(server+"lifecycle.go", "callToolResult", `"structuredContent": result`),
			function(server+"main.go", "handleMCP", "callToolResult(result)"),
		)
	}
	// mcp-files is the server whose calls can block, so it is the one that
	// keeps a real, identity-scoped cancellation registry.
	addEvidence("mcp-lifecycle",
		function(backend+"mcp-files/cmd/server/main.go", "handleMCP", "inflight.cancel(agentID, id)"),
		function(backend+"mcp-files/cmd/server/inflight.go", "inflightKey", "agentID"),
		has(backend+"mcp-files/cmd/server/lifecycle_test.go", "TestCancellationStopsAMatchingInFlightRequest"),
	)
	for _, tool := range []string{"github.list_issues", "github.get_issue", "github.get_file", "github.create_comment"} {
		addEvidence("github-tools",
			has(integrations+"tools.go", `name: "`+tool+`"`),
			function(integrations+"github.go", "githubRequest", `case "`+tool+`":`),
		)
	}
	for _, tool := range []string{"gmail.list_messages", "gmail.get_message", "gmail.create_draft"} {
		addEvidence("other-integration-tools",
			has(integrations+"tools.go", `name: "`+tool+`"`),
			function(integrations+"gmail.go", "callGmailGuarded", `case "`+tool+`":`),
		)
	}
	for _, tool := range []string{"imap.list_messages", "imap.get_message"} {
		addEvidence("other-integration-tools",
			has(integrations+"tools.go", `name: "`+tool+`"`),
			function(integrations+"imap.go", "callIMAPGuarded", `case "`+tool+`":`),
		)
	}
	for _, tool := range []string{
		"caldav.list_calendars", "caldav.list_events", "caldav.get_event",
		"caldav.create_event", "caldav.update_event", "caldav.delete_event",
	} {
		addEvidence("other-integration-tools",
			has(integrations+"tools.go", `name: "`+tool+`"`),
			function(integrations+"caldav.go", "callCalDAVGuarded", `case "`+tool+`":`),
		)
	}
	for _, tool := range []string{
		"notion.search", "notion.get_page", "notion.create_page",
		"notion.update_page", "notion.append_blocks",
	} {
		addEvidence("other-integration-tools",
			has(integrations+"tools.go", `name: "`+tool+`"`),
			function(integrations+"notion.go", "callNotionGuarded", `case "`+tool+`":`),
		)
	}
	for _, tool := range []string{
		"gcal.list_calendars", "gcal.list_events", "gcal.get_event", "gcal.create_event",
	} {
		addEvidence("other-integration-tools",
			has(integrations+"tools.go", `name: "`+tool+`"`),
			function(integrations+"google_workspace.go", "callGCalGuarded", `case "`+tool+`":`),
		)
	}
	for _, tool := range []string{
		"gdrive.list_files", "gdrive.get_file_metadata", "gdrive.read_file_text",
	} {
		addEvidence("other-integration-tools",
			has(integrations+"tools.go", `name: "`+tool+`"`),
			function(integrations+"google_workspace.go", "callGDriveGuarded", `case "`+tool+`":`),
		)
	}
	for _, tool := range []string{
		"m365.list_messages", "m365.get_message", "m365.create_draft",
		"m365.list_events", "m365.get_event",
		"m365.list_files", "m365.read_file_text",
	} {
		addEvidence("other-integration-tools",
			has(integrations+"tools.go", `name: "`+tool+`"`),
			function(integrations+"m365.go", "callM365Guarded", `case "`+tool+`":`),
		)
	}
	for _, tool := range []string{
		"slack.list_channels", "slack.search_messages", "slack.read_thread", "slack.post_message",
	} {
		addEvidence("other-integration-tools",
			has(integrations+"tools.go", `name: "`+tool+`"`),
			function(integrations+"slack_account.go", "callSlackGuarded", `case "`+tool+`":`),
		)
	}
	for _, provider := range []string{"GOOGLE_WORKSPACE", "MICROSOFT_365", "SLACK"} {
		addEvidence("other-integration-tools", statusEvidence{
			path:    integrations + "providers.go",
			pattern: `(?s)kind:\s+turingv1\.IntegrationProvider_INTEGRATION_PROVIDER_` + provider + `,\s+storageKey:[^}]+?supported:\s+true,`,
		})
	}
	return claims
}
