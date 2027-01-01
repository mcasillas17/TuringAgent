package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
)

func TestProtoContractsDefineRequiredServices(t *testing.T) {
	root := filepath.Join("..", "..", "proto", "turing", "v1")
	required := map[string][]string{
		"chat.proto":      {"service ChatService", "rpc SendMessage", "returns (stream ChatStreamEvent)", "message TokenDelta"},
		"events.proto":    {"service EventService", "rpc ListEvents", "rpc SubscribeSessionEvents", "message TuringEvent"},
		"runtime.proto":   {"service RuntimeService", "rpc ConnectWorker", "returns (stream RuntimeCommand)", "stream RuntimeUpdate", "tool_policy_decision", "approval_token"},
		"sessions.proto":  {"service SessionService", "rpc CreateSession", "rpc ListMessages", "rpc SearchMessages", "rpc RecallMessages", "message SearchMessagesRequest", "message SearchMessagesResponse", "message RecallMessagesRequest", "message RecallMessagesResponse", "rpc ListTools"},
		"approvals.proto": {"service ApprovalService", "rpc ApproveApproval", "rpc DenyApproval", "rpc GetApprovalForRuntime", "rpc ConsumeApproval"},
		"tools.proto":     {"message ToolCallBeacon", "message ToolPolicyDecision"},
		// The credential_ref/credential_available pair is the whole storage
		// decision in the contract: a client learns the NAME of a key and
		// whether the backend has it, never the key.
		"agents.proto": {
			"service ExternalAgentService", "rpc ListExternalAgents", "rpc SetSessionAgent",
			"rpc ClearSessionAgent", "message ExternalAgent", "string credential_ref",
			"bool credential_available",
		},
		"mcp.proto": {"message McpRequest", "message McpResult"},
		"health.proto": {
			"service HealthService", "rpc Check", "rpc Version",
			"enum ReadinessStatus", "enum ComponentHealthState", "enum HealthRemediation",
			"message ComponentHealth", "message QueuePressure",
		},
		"telemetry.proto": {
			"service TelemetryService", "rpc GetTelemetrySummary",
			"enum UsageProvenance", "cache_read_tokens", "average_provider_duration_ms",
			"average_first_token_ms", "average_queue_wait_ms", "QueuePressure queue_pressure",
		},
		"web.proto": {"service WebService", "rpc ListWebTools", "rpc CallWebTool", "message WebToolDescriptor"},
		// Memory is a vault the user can open. The public surface lists state
		// and tiers, toggles memory, promotes or rejects a candidate, applies a
		// profile edit, and saves the two pinned documents the user authors by
		// hand; ListMemoryTools is the internal-only discovery call the runtime
		// uses to wire memory tools dynamically.
		"memory.proto": {
			"service MemoryService", "rpc ListMemoryState", "rpc GetMemorySettings",
			"rpc SetMemoryEnabled", "rpc PromoteMemoryCandidate", "rpc RejectMemoryCandidate",
			"rpc ApplyMemoryProfile", "rpc ListMemoryTools", "rpc CallMemoryTool",
			"rpc GetMemoryPersona", "rpc SaveMemoryPersona", "rpc SaveMemoryProfile",
			"message MemoryCandidate", "message MemoryNote", "message MemoryProvenance",
			"message MemoryPersona",
		},
		"inbound_mcp.proto": {
			"service InboundMcpService", "rpc CreateInboundMcpClient", "rpc RevokeInboundMcpClient",
			"rpc UpdateInboundMcpClientEgressPolicy", "rpc ListInboundMcpOAuthRequests",
			"rpc ApproveInboundMcpOAuthRequest", "rpc DenyInboundMcpOAuthRequest",
			"rpc ListInboundMcpEventSubscriptions", "message InboundMcpClient",
		},
		"inbound_a2a.proto": {
			"service InboundA2aService", "rpc CreateInboundA2aPeer", "rpc ListInboundA2aPeers",
			"rpc UpdateInboundA2aPeerPolicy", "rpc RotateInboundA2aPeerToken",
			"rpc RevokeInboundA2aPeer", "rpc DeleteInboundA2aPeer", "message InboundA2aPeer",
		},
		"webhooks.proto": {
			"service WebhookService", "rpc CreateWebhook", "rpc RevokeWebhook",
			"rpc ListWebhookTools", "rpc CallWebhookTool", "message OutboundWebhook",
		},
		"reminders.proto": {
			"service ReminderService", "rpc CreateReminder", "rpc GetReminder",
			"rpc ListReminders", "rpc UpdateReminder", "rpc SnoozeReminder",
			"rpc CompleteReminder", "rpc CancelReminder", "rpc DeleteReminder",
			"message Reminder", "enum ReminderStatus", "enum ReminderDeliveryStatus",
		},
		"common.proto": {
			"message ProviderCapabilityRecord", "message SessionSummary",
			"enum ModelModality", "enum ReasoningEffort",
		},
	}
	for file, snippets := range required {
		data, err := os.ReadFile(filepath.Join(root, file))
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		text := string(data)
		for _, snippet := range snippets {
			if !strings.Contains(text, snippet) {
				t.Fatalf("%s missing %q", file, snippet)
			}
		}
	}
}

func TestSearchMessagesProtoContract(t *testing.T) {
	file := turingv1.File_turing_v1_sessions_proto
	request := file.Messages().ByName("SearchMessagesRequest")
	assertProtoField(t, request, "query", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, request, "session_id", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, request, "limit", 3, protoreflect.Int32Kind, false, "")
	assertProtoField(t, request, "exclude_session_id", 4, protoreflect.StringKind, false, "")
	assertProtoField(t, request, "response_format", 5, protoreflect.EnumKind, false, "")

	format := file.Enums().ByName("SearchMessagesResponseFormat")
	if format == nil {
		t.Fatal("SearchMessagesResponseFormat is missing")
	}
	for name, number := range map[protoreflect.Name]protoreflect.EnumNumber{
		"SEARCH_MESSAGES_RESPONSE_FORMAT_UNSPECIFIED":     0,
		"SEARCH_MESSAGES_RESPONSE_FORMAT_LEGACY_MESSAGES": 1,
		"SEARCH_MESSAGES_RESPONSE_FORMAT_HITS":            2,
	} {
		value := format.Values().ByName(name)
		if value == nil || value.Number() != number {
			t.Fatalf("%s = %v, want number %d", name, value, number)
		}
	}

	response := file.Messages().ByName("SearchMessagesResponse")
	assertProtoField(t, response, "messages", 1, protoreflect.MessageKind, true, "turing.v1.Message")

	hit := file.Messages().ByName("SearchHit")
	assertProtoField(t, hit, "message", 1, protoreflect.MessageKind, false, "turing.v1.Message")
	assertProtoField(t, hit, "score", 2, protoreflect.DoubleKind, false, "")
	assertProtoField(t, hit, "snippet", 3, protoreflect.StringKind, false, "")
	assertProtoField(t, response, "hits", 2, protoreflect.MessageKind, true, "turing.v1.SearchHit")

	service := file.Services().ByName("SessionService")
	if service == nil {
		t.Fatal("SessionService descriptor is missing")
	}
	method := service.Methods().ByName("SearchMessages")
	if method == nil {
		t.Fatal("SearchMessages method descriptor is missing")
	}
	if got := string(method.Input().FullName()); got != "turing.v1.SearchMessagesRequest" {
		t.Fatalf("SearchMessages input = %q, want turing.v1.SearchMessagesRequest", got)
	}
	if got := string(method.Output().FullName()); got != "turing.v1.SearchMessagesResponse" {
		t.Fatalf("SearchMessages output = %q, want turing.v1.SearchMessagesResponse", got)
	}
}

// legacyFileDescriptor clones the real turing/v1/sessions.proto descriptor
// and removes one field from one message, simulating a caller that only
// knows about the file as it looked before this change landed.
func legacyFileDescriptor(t *testing.T, messageName protoreflect.Name, fieldNumber protoreflect.FieldNumber) protoreflect.FileDescriptor {
	t.Helper()
	cloned := protodesc.ToFileDescriptorProto(turingv1.File_turing_v1_sessions_proto)
	found := false
	for _, message := range cloned.GetMessageType() {
		if message.GetName() != string(messageName) {
			continue
		}
		kept := make([]*descriptorpb.FieldDescriptorProto, 0, len(message.GetField()))
		for _, field := range message.GetField() {
			if field.GetNumber() == int32(fieldNumber) {
				found = true
				continue
			}
			kept = append(kept, field)
		}
		message.Field = kept
	}
	if !found {
		t.Fatalf("field %d not present on %s in the real descriptor", fieldNumber, messageName)
	}
	legacyFile, err := protodesc.NewFile(cloned, protoregistry.GlobalFiles)
	if err != nil {
		t.Fatalf("build legacy file descriptor: %v", err)
	}
	return legacyFile
}

func TestSearchMessagesNewRequestIsReadableByLegacyDescriptor(t *testing.T) {
	legacyFile := legacyFileDescriptor(t, "SearchMessagesRequest", 5)
	legacyDescriptor := legacyFile.Messages().ByName("SearchMessagesRequest")
	if legacyDescriptor.Fields().ByNumber(5) != nil {
		t.Fatal("legacy SearchMessagesRequest descriptor unexpectedly retains field 5")
	}

	newRequest := &turingv1.SearchMessagesRequest{
		Query:            "budget",
		SessionId:        "session-1",
		Limit:            10,
		ExcludeSessionId: "session-2",
		ResponseFormat:   turingv1.SearchMessagesResponseFormat_SEARCH_MESSAGES_RESPONSE_FORMAT_HITS,
	}
	wire, err := proto.Marshal(newRequest)
	if err != nil {
		t.Fatalf("marshal new request: %v", err)
	}

	legacyMessage := dynamicpb.NewMessage(legacyDescriptor)
	if err := proto.Unmarshal(wire, legacyMessage); err != nil {
		t.Fatalf("unmarshal into legacy request: %v", err)
	}

	if got := legacyMessage.Get(legacyDescriptor.Fields().ByNumber(1)).String(); got != newRequest.GetQuery() {
		t.Fatalf("query = %q, want %q", got, newRequest.GetQuery())
	}
	if got := legacyMessage.Get(legacyDescriptor.Fields().ByNumber(2)).String(); got != newRequest.GetSessionId() {
		t.Fatalf("session_id = %q, want %q", got, newRequest.GetSessionId())
	}
	if got := legacyMessage.Get(legacyDescriptor.Fields().ByNumber(3)).Int(); got != int64(newRequest.GetLimit()) {
		t.Fatalf("limit = %d, want %d", got, newRequest.GetLimit())
	}
	if got := legacyMessage.Get(legacyDescriptor.Fields().ByNumber(4)).String(); got != newRequest.GetExcludeSessionId() {
		t.Fatalf("exclude_session_id = %q, want %q", got, newRequest.GetExcludeSessionId())
	}
}

func TestSearchMessagesNewResponseIsReadableByLegacyDescriptor(t *testing.T) {
	legacyFile := legacyFileDescriptor(t, "SearchMessagesResponse", 2)
	legacyDescriptor := legacyFile.Messages().ByName("SearchMessagesResponse")
	if legacyDescriptor.Fields().ByNumber(2) != nil {
		t.Fatal("legacy SearchMessagesResponse descriptor unexpectedly retains field 2")
	}

	newResponse := &turingv1.SearchMessagesResponse{
		Hits: []*turingv1.SearchHit{{
			Message: &turingv1.Message{MessageId: "hit-1"},
			Score:   0.75,
			Snippet: "the budget was approved",
		}},
	}
	wire, err := proto.Marshal(newResponse)
	if err != nil {
		t.Fatalf("marshal new response: %v", err)
	}

	legacyMessage := dynamicpb.NewMessage(legacyDescriptor)
	if err := proto.Unmarshal(wire, legacyMessage); err != nil {
		t.Fatalf("unmarshal into legacy response: %v", err)
	}
	if len(legacyMessage.GetUnknown()) == 0 {
		t.Fatal("legacy message has no unknown fields, want field 2 (hits) preserved as unknown data")
	}
	if got := legacyMessage.Get(legacyDescriptor.Fields().ByNumber(1)).List().Len(); got != 0 {
		t.Fatalf("legacy messages length = %d, want 0", got)
	}
}

func TestSearchMessagesLegacyResponseIsReadableByNewBindings(t *testing.T) {
	legacyShaped := &turingv1.SearchMessagesResponse{
		Messages: []*turingv1.Message{{MessageId: "legacy"}},
	}
	wire, err := proto.Marshal(legacyShaped)
	if err != nil {
		t.Fatalf("marshal legacy-shaped response: %v", err)
	}

	var newResponse turingv1.SearchMessagesResponse
	if err := proto.Unmarshal(wire, &newResponse); err != nil {
		t.Fatalf("unmarshal into new response bindings: %v", err)
	}
	if len(newResponse.GetMessages()) != 1 || newResponse.GetMessages()[0].GetMessageId() != "legacy" {
		t.Fatalf("messages = %+v, want one message with id 'legacy'", newResponse.GetMessages())
	}
	if len(newResponse.GetHits()) != 0 {
		t.Fatalf("hits = %+v, want empty", newResponse.GetHits())
	}
}

func TestRuntimeWorkerReadyReportsDiscoveredTools(t *testing.T) {
	file := turingv1.File_turing_v1_runtime_proto
	discoveredTool := file.Messages().ByName("DiscoveredTool")
	assertProtoField(t, discoveredTool, "server_name", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, discoveredTool, "tool_name", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, discoveredTool, "schema", 3, protoreflect.MessageKind, false, "google.protobuf.Struct")

	workerReady := file.Messages().ByName("RuntimeWorkerReady")
	assertProtoField(t, workerReady, "tools", 4, protoreflect.MessageKind, true, "turing.v1.DiscoveredTool")
	assertProtoField(t, workerReady, "tool_discovery_status", 5, protoreflect.EnumKind, false, "")
	status := file.Enums().ByName("ToolDiscoveryStatus")
	if status == nil || status.Values().ByName("TOOL_DISCOVERY_STATUS_COMPLETE") == nil || status.Values().ByName("TOOL_DISCOVERY_STATUS_FAILED") == nil {
		t.Fatalf("ToolDiscoveryStatus must define COMPLETE and FAILED: %v", status)
	}
}

func TestWorkerCapabilityRoutingProtoContract(t *testing.T) {
	common := turingv1.File_turing_v1_common_proto
	model := common.Messages().ByName("ModelCapability")
	assertProtoField(t, model, "provider", 1, protoreflect.EnumKind, false, "")
	assertProtoField(t, model, "model", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, model, "max_context_tokens", 3, protoreflect.Int32Kind, false, "")

	unavailable := common.Messages().ByName("RoutingUnavailableDetail")
	assertProtoField(t, unavailable, "kind", 1, protoreflect.EnumKind, false, "")
	assertProtoField(t, unavailable, "requested", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, unavailable, "available", 3, protoreflect.StringKind, true, "")

	kinds := common.Enums().ByName("RoutingRequirementKind")
	for _, name := range []protoreflect.Name{
		"ROUTING_REQUIREMENT_KIND_PROVIDER",
		"ROUTING_REQUIREMENT_KIND_MODEL",
		"ROUTING_REQUIREMENT_KIND_CONTEXT",
		"ROUTING_REQUIREMENT_KIND_TOOL",
		"ROUTING_REQUIREMENT_KIND_AGENT",
		"ROUTING_REQUIREMENT_KIND_CAPACITY",
		"ROUTING_REQUIREMENT_KIND_EXTERNAL_AGENT_CREDENTIAL",
	} {
		if kinds == nil || kinds.Values().ByName(name) == nil {
			t.Fatalf("RoutingRequirementKind is missing %s", name)
		}
	}

	runtimeFile := turingv1.File_turing_v1_runtime_proto
	capabilities := runtimeFile.Messages().ByName("WorkerCapabilities")
	assertProtoField(t, capabilities, "models", 1, protoreflect.MessageKind, true, "turing.v1.ModelCapability")
	assertProtoField(t, capabilities, "agent_ids", 2, protoreflect.EnumKind, true, "")
	assertProtoField(t, capabilities, "tools", 3, protoreflect.MessageKind, true, "turing.v1.DiscoveredTool")
	assertProtoField(t, capabilities, "max_concurrent_runs", 4, protoreflect.Int32Kind, false, "")
	assertProtoField(t, capabilities, "supports_external_agents", 5, protoreflect.BoolKind, false, "")
	assertProtoField(t, capabilities, "external_agent_credential_refs", 6, protoreflect.StringKind, true, "")
	assertProtoField(t, capabilities, "remote_egress_decision_version", 7, protoreflect.Int32Kind, false, "")

	workerReady := runtimeFile.Messages().ByName("RuntimeWorkerReady")
	assertProtoField(t, workerReady, "registration_id", 6, protoreflect.StringKind, false, "")
	assertProtoField(t, workerReady, "capabilities", 7, protoreflect.MessageKind, false, "turing.v1.WorkerCapabilities")

	updated := runtimeFile.Messages().ByName("RuntimeWorkerCapabilitiesUpdated")
	assertProtoField(t, updated, "worker_id", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, updated, "registration_id", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, updated, "capabilities", 3, protoreflect.MessageKind, false, "turing.v1.WorkerCapabilities")

	update := runtimeFile.Messages().ByName("RuntimeUpdate")
	assertProtoField(t, update, "worker_capabilities_updated", 8, protoreflect.MessageKind, false, "turing.v1.RuntimeWorkerCapabilitiesUpdated")

	accepted := runtimeFile.Messages().ByName("RuntimeWorkerAccepted")
	assertProtoField(t, accepted, "registration_id", 2, protoreflect.StringKind, false, "")

	job := runtimeFile.Messages().ByName("AgentJob")
	assertProtoField(t, job, "required_context_tokens", 15, protoreflect.Int32Kind, false, "")
	assertProtoField(t, job, "minimum_worker_max_concurrent_runs", 16, protoreflect.Int32Kind, false, "")

	chat := turingv1.File_turing_v1_chat_proto.Messages().ByName("SendMessageRequest")
	assertProtoField(t, chat, "requested_tools", 8, protoreflect.StringKind, true, "")
	assertProtoField(t, chat, "required_context_tokens", 9, protoreflect.Int32Kind, false, "")
	assertProtoField(t, chat, "minimum_worker_max_concurrent_runs", 10, protoreflect.Int32Kind, false, "")

	provider := common.Messages().ByName("ProviderConfig")
	assertProtoField(t, provider, "models", 4, protoreflect.MessageKind, true, "turing.v1.ModelCapability")
	agent := common.Messages().ByName("AgentDescriptor")
	assertProtoField(t, agent, "available", 3, protoreflect.BoolKind, false, "")
}

func TestRunOutcomeProtoContractUsesApprovedAllocations(t *testing.T) {
	common := turingv1.File_turing_v1_common_proto
	assertProtoEnumValues(t, common.Enums().ByName("RunLifecycle"), map[protoreflect.Name]protoreflect.EnumNumber{
		"RUN_LIFECYCLE_UNSPECIFIED":      0,
		"RUN_LIFECYCLE_UNKNOWN":          1,
		"RUN_LIFECYCLE_QUEUED":           2,
		"RUN_LIFECYCLE_RUNNING":          3,
		"RUN_LIFECYCLE_WAITING_APPROVAL": 4,
		"RUN_LIFECYCLE_RECOVERING":       5,
		"RUN_LIFECYCLE_COMPLETED":        6,
		"RUN_LIFECYCLE_FAILED":           7,
		"RUN_LIFECYCLE_CANCELLED":        8,
	})
	assertProtoEnumValues(t, common.Enums().ByName("RunOutcomeReason"), map[protoreflect.Name]protoreflect.EnumNumber{
		"RUN_OUTCOME_REASON_UNSPECIFIED":              0,
		"RUN_OUTCOME_REASON_UNKNOWN":                  1,
		"RUN_OUTCOME_REASON_NONE":                     2,
		"RUN_OUTCOME_REASON_COMPLETED_NO_CONTENT":     3,
		"RUN_OUTCOME_REASON_USER_CANCELLED":           4,
		"RUN_OUTCOME_REASON_ABANDONED":                5,
		"RUN_OUTCOME_REASON_EXPIRED":                  6,
		"RUN_OUTCOME_REASON_CONTEXT_LIMIT":            7,
		"RUN_OUTCOME_REASON_PROVIDER_FAILURE":         8,
		"RUN_OUTCOME_REASON_TOOL_FAILURE":             9,
		"RUN_OUTCOME_REASON_POLICY_DENIED":            10,
		"RUN_OUTCOME_REASON_RETRIES_EXHAUSTED":        11,
		"RUN_OUTCOME_REASON_RECOVERY_INTERRUPTED":     12,
		"RUN_OUTCOME_REASON_SIDE_EFFECT_UNCERTAIN":    13,
		"RUN_OUTCOME_REASON_APPROVAL_DELIVERY_FAILED": 14,
		"RUN_OUTCOME_REASON_INTERNAL_FAILURE":         15,
		"RUN_OUTCOME_REASON_LEGACY_UNKNOWN":           16,
	})

	runState := common.Messages().ByName("RunState")
	assertProtoField(t, runState, "run_id", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, runState, "user_message_id", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, runState, "assistant_message_id", 3, protoreflect.StringKind, false, "")
	assertProtoField(t, runState, "lifecycle", 4, protoreflect.EnumKind, false, "")
	assertProtoField(t, runState, "outcome_reason", 5, protoreflect.EnumKind, false, "")
	assertProtoField(t, runState, "state_version", 6, protoreflect.Int64Kind, false, "")
	assertProtoField(t, runState, "state_updated_at", 7, protoreflect.MessageKind, false, "google.protobuf.Timestamp")
	assertProtoField(t, runState, "finished_at", 8, protoreflect.MessageKind, false, "google.protobuf.Timestamp")
	assertProtoField(t, runState, "has_displayable_content", 9, protoreflect.BoolKind, false, "")
	assertProtoField(t, runState, "queue_wait_reason", 10, protoreflect.EnumKind, false, "")
	assertProtoFieldMembers(t, runState, map[protoreflect.Name]protoreflect.FieldNumber{
		"run_id": 1, "user_message_id": 2, "assistant_message_id": 3, "lifecycle": 4, "outcome_reason": 5,
		"state_version": 6, "state_updated_at": 7, "finished_at": 8, "has_displayable_content": 9,
		"queue_wait_reason": 10,
	})
	// TUR-010 appends rather than renumbering, and its vocabulary keeps the
	// same unspecified/unknown discipline the outcome enums use: a field absent
	// on the wire and a value a newer server invented are both distinguishable
	// from every real answer.
	assertProtoEnumValues(t, common.Enums().ByName("QueueWaitReason"), map[protoreflect.Name]protoreflect.EnumNumber{
		"QUEUE_WAIT_REASON_UNSPECIFIED":          0,
		"QUEUE_WAIT_REASON_UNKNOWN":              1,
		"QUEUE_WAIT_REASON_NONE":                 2,
		"QUEUE_WAIT_REASON_NO_COMPATIBLE_WORKER": 3,
		"QUEUE_WAIT_REASON_QUEUE_TIMEOUT":        4,
	})
	assertProtoField(t, common.Messages().ByName("Message"), "run_state", 9, protoreflect.MessageKind, false, "turing.v1.RunState")
	assertProtoField(t, common.Messages().ByName("Message"), "event_sequence", 10, protoreflect.Int64Kind, false, "")
	assertProtoField(t, common.Messages().ByName("Message"), "transcript_items", 11, protoreflect.MessageKind, true, "turing.v1.TranscriptItem")
	assertProtoField(t, common.Messages().ByName("Message"), "attachments", 12, protoreflect.MessageKind, true, "turing.v1.AttachmentSummary")
	assertProtoFieldMembers(t, common.Messages().ByName("Message"), map[protoreflect.Name]protoreflect.FieldNumber{
		"message_id": 1, "session_id": 2, "run_id": 3, "role": 4, "content": 5, "content_type": 6,
		"sequence": 7, "created_at": 8, "run_state": 9, "event_sequence": 10, "transcript_items": 11,
		"attachments": 12,
	})
	assertProtoField(t, turingv1.File_turing_v1_sessions_proto.Messages().ByName("ListMessagesResponse"), "latest_event_sequence", 2, protoreflect.Int64Kind, false, "")

	chat := turingv1.File_turing_v1_chat_proto
	for _, messageName := range []protoreflect.Name{"RunQueued", "RunStarted", "ApprovalEvent"} {
		assertProtoField(t, chat.Messages().ByName(messageName), "run_state", 4, protoreflect.MessageKind, false, "turing.v1.RunState")
	}
	assertProtoField(t, chat.Messages().ByName("RunCompleted"), "run_state", 3, protoreflect.MessageKind, false, "turing.v1.RunState")
	assertProtoField(t, chat.Messages().ByName("RunFailed"), "run_state", 5, protoreflect.MessageKind, false, "turing.v1.RunState")
	assertProtoField(t, chat.Messages().ByName("RunCancelled"), "run_state", 3, protoreflect.MessageKind, false, "turing.v1.RunState")
	assertProtoField(t, chat.Messages().ByName("RunStateChanged"), "run_state", 1, protoreflect.MessageKind, false, "turing.v1.RunState")
	assertProtoField(t, chat.Messages().ByName("ChatStreamEvent"), "run_state_changed", 27, protoreflect.MessageKind, false, "turing.v1.RunStateChanged")
	assertProtoOneofMember(t, chat.Messages().ByName("ChatStreamEvent"), "run_state_changed", "event")
	for messageName, fields := range map[protoreflect.Name]map[protoreflect.Name]protoreflect.FieldNumber{
		"RunQueued":       {"run_id": 1, "job_id": 2, "trace_id": 3, "run_state": 4},
		"RunStarted":      {"run_id": 1, "job_id": 2, "attempt": 3, "run_state": 4},
		"ApprovalEvent":   {"approval_id": 1, "tool_name": 2, "args_summary": 3, "run_state": 4},
		"RunCompleted":    {"run_id": 1, "assistant_message_id": 2, "run_state": 3},
		"RunFailed":       {"run_id": 1, "code": 2, "message": 3, "retryable": 4, "run_state": 5},
		"RunCancelled":    {"run_id": 1, "reason": 2, "run_state": 3},
		"RunStateChanged": {"run_state": 1},
		"ChatStreamEvent": {
			"session_id": 1, "run_id": 2, "trace_id": 3, "sequence": 4, "run_queued": 10, "run_started": 11,
			"message_started": 12, "token_delta": 13, "tool_call_started": 14, "tool_call_completed": 15,
			"tool_call_failed": 16, "approval_requested": 17, "approval_approved": 18, "approval_denied": 19,
			"approval_expired": 20, "approval_consumed": 21, "message_completed": 22, "run_completed": 23,
			"run_failed": 24, "run_cancelled": 25, "persisted_event": 26, "run_state_changed": 27,
		},
	} {
		assertProtoFieldMembers(t, chat.Messages().ByName(messageName), fields)
	}

	events := turingv1.File_turing_v1_events_proto
	assertProtoField(t, events.Messages().ByName("TuringEvent"), "run_state", 9, protoreflect.MessageKind, false, "turing.v1.RunState")
	assertProtoFieldMembers(t, events.Messages().ByName("TuringEvent"), map[protoreflect.Name]protoreflect.FieldNumber{
		"event_id": 1, "session_id": 2, "run_id": 3, "trace_id": 4, "sequence": 5, "type": 6,
		"created_at": 7, "payload": 8, "run_state": 9,
	})
	assertProtoField(t, turingv1.File_turing_v1_tools_proto.Messages().ByName("ToolPolicyDecision"), "read_only", 8, protoreflect.BoolKind, false, "")
	assertProtoField(t, turingv1.File_turing_v1_tools_proto.Messages().ByName("ToolPolicyDecision"), "run_state_version", 9, protoreflect.Int64Kind, false, "")
	assertProtoFieldMembers(t, turingv1.File_turing_v1_tools_proto.Messages().ByName("ToolPolicyDecision"), map[protoreflect.Name]protoreflect.FieldNumber{
		"decision": 1, "tool_call_id": 2, "approval_id": 3, "reason": 4, "terminal_run": 5, "phase": 6,
		"provenance_token": 7, "read_only": 8, "run_state_version": 9,
	})
}

func TestRunOutcomeEnumsHaveUnspecifiedAndUnknownValues(t *testing.T) {
	common := turingv1.File_turing_v1_common_proto
	for enumName, values := range map[protoreflect.Name]map[protoreflect.Name]protoreflect.EnumNumber{
		"RunLifecycle": {
			"RUN_LIFECYCLE_UNSPECIFIED": 0,
			"RUN_LIFECYCLE_UNKNOWN":     1,
		},
		"RunOutcomeReason": {
			"RUN_OUTCOME_REASON_UNSPECIFIED": 0,
			"RUN_OUTCOME_REASON_UNKNOWN":     1,
		},
	} {
		enum := common.Enums().ByName(enumName)
		if enum == nil {
			t.Fatalf("%s descriptor is missing", enumName)
		}
		for name, number := range values {
			value := enum.Values().ByName(name)
			if value == nil || value.Number() != number {
				t.Fatalf("%s.%s = %v, want %d", enumName, name, value, number)
			}
		}
	}

	runtime := turingv1.File_turing_v1_runtime_proto
	for enumName, values := range map[protoreflect.Name]map[protoreflect.Name]protoreflect.EnumNumber{
		"FailureOrigin": {
			"FAILURE_ORIGIN_UNSPECIFIED": 0,
			"FAILURE_ORIGIN_UNKNOWN":     1,
		},
		"AutomaticRetryClass": {
			"AUTOMATIC_RETRY_CLASS_UNSPECIFIED": 0,
			"AUTOMATIC_RETRY_CLASS_UNKNOWN":     1,
		},
	} {
		enum := runtime.Enums().ByName(enumName)
		if enum == nil {
			t.Fatalf("%s descriptor is missing", enumName)
		}
		for name, number := range values {
			value := enum.Values().ByName(name)
			if value == nil || value.Number() != number {
				t.Fatalf("%s.%s = %v, want %d", enumName, name, value, number)
			}
		}
	}
}

func TestRuntimeApprovalResumeProtoContractUsesApprovedAllocations(t *testing.T) {
	runtime := turingv1.File_turing_v1_runtime_proto
	assertProtoEnumValues(t, runtime.Enums().ByName("FailureOrigin"), map[protoreflect.Name]protoreflect.EnumNumber{
		"FAILURE_ORIGIN_UNSPECIFIED":            0,
		"FAILURE_ORIGIN_UNKNOWN":                1,
		"FAILURE_ORIGIN_CONTEXT_ASSEMBLY":       2,
		"FAILURE_ORIGIN_EXTERNAL_PROVIDER":      3,
		"FAILURE_ORIGIN_PROVIDER_CONFIGURATION": 4,
		"FAILURE_ORIGIN_PROVIDER_PROTOCOL":      5,
		"FAILURE_ORIGIN_PROVIDER_TRANSPORT":     6,
		"FAILURE_ORIGIN_PROVIDER_OUTPUT_GUARD":  7,
		"FAILURE_ORIGIN_TOOL_INFRASTRUCTURE":    8,
		"FAILURE_ORIGIN_TOOL_EXECUTION":         9,
		"FAILURE_ORIGIN_TOOL_GUARD":             10,
		"FAILURE_ORIGIN_TOOL_POLICY":            11,
		"FAILURE_ORIGIN_APPROVAL_TRANSPORT":     12,
		"FAILURE_ORIGIN_APPROVAL_EXPIRY":        13,
		"FAILURE_ORIGIN_AUTOMATION_POLICY":      14,
		"FAILURE_ORIGIN_WORKER_RUNTIME":         15,
		"FAILURE_ORIGIN_DISPATCH":               16,
		"FAILURE_ORIGIN_RECOVERY":               17,
		"FAILURE_ORIGIN_ORCHESTRATOR_INTERNAL":  18,
		"FAILURE_ORIGIN_CLIENT_LIFECYCLE":       19,
	})
	assertProtoEnumValues(t, runtime.Enums().ByName("AutomaticRetryClass"), map[protoreflect.Name]protoreflect.EnumNumber{
		"AUTOMATIC_RETRY_CLASS_UNSPECIFIED":        0,
		"AUTOMATIC_RETRY_CLASS_UNKNOWN":            1,
		"AUTOMATIC_RETRY_CLASS_NEVER":              2,
		"AUTOMATIC_RETRY_CLASS_SAME_RUN_TRANSIENT": 3,
	})

	assertProtoField(t, runtime.Messages().ByName("AgentJob"), "expected_state_version", 19, protoreflect.Int64Kind, false, "")
	assertProtoField(t, runtime.Messages().ByName("AgentJob"), "assignment_attempt_id", 20, protoreflect.StringKind, false, "")
	assertProtoField(t, runtime.Messages().ByName("RuntimeRunCompleted"), "expected_state_version", 6, protoreflect.Int64Kind, false, "")
	assertProtoField(t, runtime.Messages().ByName("RuntimeRunCompleted"), "provider_timing", 7, protoreflect.MessageKind, false, "turing.v1.RunProviderTiming")
	assertProtoField(t, runtime.Messages().ByName("RuntimeRunFailed"), "failure_origin", 5, protoreflect.EnumKind, false, "")
	assertProtoField(t, runtime.Messages().ByName("RuntimeRunFailed"), "automatic_retry_class", 6, protoreflect.EnumKind, false, "")
	assertProtoField(t, runtime.Messages().ByName("RuntimeRunFailed"), "expected_state_version", 7, protoreflect.Int64Kind, false, "")
	assertProtoField(t, runtime.Messages().ByName("RuntimeCancelledAck"), "observed_state_version", 2, protoreflect.Int64Kind, false, "")
	assertProtoFieldMembers(t, runtime.Messages().ByName("AgentJob"), map[protoreflect.Name]protoreflect.FieldNumber{
		"job_id": 1, "run_id": 2, "session_id": 3, "user_message_id": 4, "assistant_message_id": 5, "agent_id": 6,
		"trace_id": 7, "model_provider": 8, "model": 9, "user_text": 10, "requested_tools": 11, "attempt": 12,
		"skills": 13, "external_agent": 14, "required_context_tokens": 15, "minimum_worker_max_concurrent_runs": 16,
		"egress_decision": 17, "selected_tools": 18, "expected_state_version": 19, "assignment_attempt_id": 20,
		"pinned_persona": 21, "pinned_profile": 22, "memory_snapshot_fingerprint": 23,
		"agent_profile": 24, "enforce_selected_tools": 25, "skip_automatic_recall": 26,
		"memory_policy": 27, "allow_external_agent_recall": 28, "attachments": 29,
		"frozen_capabilities": 30, "reasoning_effort": 31, "local_engine_id": 32, "agent_harness": 33,
	})
	assertProtoFieldMembers(t, runtime.Messages().ByName("RuntimeRunCompleted"), map[protoreflect.Name]protoreflect.FieldNumber{
		"run_id": 1, "assistant_message_id": 2, "content": 3, "usage": 4, "token_usage": 5, "expected_state_version": 6, "provider_timing": 7,
	})
	assertProtoFieldMembers(t, runtime.Messages().ByName("RuntimeRunFailed"), map[protoreflect.Name]protoreflect.FieldNumber{
		"run_id": 1, "code": 2, "message": 3, "retryable": 4, "failure_origin": 5, "automatic_retry_class": 6, "expected_state_version": 7,
	})
	assertProtoFieldMembers(t, runtime.Messages().ByName("RuntimeCancelledAck"), map[protoreflect.Name]protoreflect.FieldNumber{
		"run_id": 1, "observed_state_version": 2,
	})

	resumeReady := runtime.Messages().ByName("RuntimeApprovalResumeReady")
	assertProtoField(t, resumeReady, "run_id", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, resumeReady, "approval_id", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, resumeReady, "expected_state_version", 3, protoreflect.Int64Kind, false, "")
	assertProtoField(t, resumeReady, "assignment_attempt_id", 4, protoreflect.StringKind, false, "")
	assertProtoField(t, runtime.Messages().ByName("RuntimeUpdate"), "approval_resume_ready", 9, protoreflect.MessageKind, false, "turing.v1.RuntimeApprovalResumeReady")
	assertProtoOneofMember(t, runtime.Messages().ByName("RuntimeUpdate"), "approval_resume_ready", "update")
	assertProtoFieldMembers(t, resumeReady, map[protoreflect.Name]protoreflect.FieldNumber{
		"run_id": 1, "approval_id": 2, "expected_state_version": 3, "assignment_attempt_id": 4,
	})
	assertProtoFieldMembers(t, runtime.Messages().ByName("RuntimeUpdate"), map[protoreflect.Name]protoreflect.FieldNumber{
		"worker_ready": 1, "heartbeat": 2, "event": 3, "tool_beacon": 4, "run_completed": 5, "run_failed": 6,
		"run_cancelled_ack": 7, "worker_capabilities_updated": 8, "approval_resume_ready": 9,
	})

	resumeAccepted := runtime.Messages().ByName("RuntimeApprovalResumeAccepted")
	assertProtoField(t, resumeAccepted, "run_id", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, resumeAccepted, "approval_id", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, resumeAccepted, "state_version", 3, protoreflect.Int64Kind, false, "")
	assertProtoField(t, resumeAccepted, "assignment_attempt_id", 4, protoreflect.StringKind, false, "")
	assertProtoField(t, runtime.Messages().ByName("RuntimeCommand"), "approval_resume_accepted", 8, protoreflect.MessageKind, false, "turing.v1.RuntimeApprovalResumeAccepted")
	assertProtoOneofMember(t, runtime.Messages().ByName("RuntimeCommand"), "approval_resume_accepted", "command")
	assertProtoField(t, runtime.Messages().ByName("RuntimeRunCancelled"), "state_version", 3, protoreflect.Int64Kind, false, "")
	approvalUpdated := runtime.Messages().ByName("RuntimeApprovalUpdated")
	assertProtoField(t, approvalUpdated, "state_version", 4, protoreflect.Int64Kind, false, "")
	assertProtoField(t, approvalUpdated, "run_id", 5, protoreflect.StringKind, false, "")
	assertProtoField(t, approvalUpdated, "assignment_attempt_id", 6, protoreflect.StringKind, false, "")
	assertProtoField(t, approvalUpdated, "attempt", 7, protoreflect.Int32Kind, false, "")
	assertProtoFieldMembers(t, resumeAccepted, map[protoreflect.Name]protoreflect.FieldNumber{
		"run_id": 1, "approval_id": 2, "state_version": 3, "assignment_attempt_id": 4,
	})
	assertProtoFieldMembers(t, runtime.Messages().ByName("RuntimeCommand"), map[protoreflect.Name]protoreflect.FieldNumber{
		"worker_accepted": 1, "run_assigned": 2, "run_cancelled": 3, "approval_updated": 4,
		"shutdown_requested": 5, "tool_policy_decision": 6, "mcp_registry_changed": 7, "approval_resume_accepted": 8,
	})
	assertProtoFieldMembers(t, runtime.Messages().ByName("RuntimeRunCancelled"), map[protoreflect.Name]protoreflect.FieldNumber{
		"run_id": 1, "reason": 2, "state_version": 3,
	})
	assertProtoFieldMembers(t, approvalUpdated, map[protoreflect.Name]protoreflect.FieldNumber{
		"approval_id": 1, "approval_token": 2, "status": 3, "state_version": 4,
		"run_id": 5, "assignment_attempt_id": 6, "attempt": 7,
	})
}

func TestRunStateChangedReservesEventTypeTwentyThree(t *testing.T) {
	events := turingv1.File_turing_v1_events_proto
	enum := events.Enums().ByName("TuringEventType")
	if enum == nil {
		t.Fatal("enum descriptor is missing")
	}
	required := map[protoreflect.Name]protoreflect.EnumNumber{
		"TURING_EVENT_TYPE_UNSPECIFIED":               0,
		"TURING_EVENT_TYPE_MESSAGE_STARTED":           1,
		"TURING_EVENT_TYPE_MESSAGE_DELTA":             2,
		"TURING_EVENT_TYPE_MESSAGE_COMPLETED":         3,
		"TURING_EVENT_TYPE_AGENT_RUN_QUEUED":          4,
		"TURING_EVENT_TYPE_AGENT_RUN_STARTED":         5,
		"TURING_EVENT_TYPE_AGENT_RUN_STEP":            6,
		"TURING_EVENT_TYPE_AGENT_RUN_COMPLETED":       7,
		"TURING_EVENT_TYPE_AGENT_RUN_FAILED":          8,
		"TURING_EVENT_TYPE_AGENT_RUN_CANCELLED":       9,
		"TURING_EVENT_TYPE_TOOL_CALL_STARTED":         10,
		"TURING_EVENT_TYPE_TOOL_CALL_COMPLETED":       11,
		"TURING_EVENT_TYPE_TOOL_CALL_FAILED":          12,
		"TURING_EVENT_TYPE_TOOL_CALL_DENIED":          13,
		"TURING_EVENT_TYPE_APPROVAL_REQUESTED":        14,
		"TURING_EVENT_TYPE_APPROVAL_APPROVED":         15,
		"TURING_EVENT_TYPE_APPROVAL_DENIED":           16,
		"TURING_EVENT_TYPE_APPROVAL_EXPIRED":          17,
		"TURING_EVENT_TYPE_APPROVAL_CONSUMED":         18,
		"TURING_EVENT_TYPE_ERROR":                     19,
		"TURING_EVENT_TYPE_SYSTEM":                    20,
		"TURING_EVENT_TYPE_SESSION_UPDATED":           21,
		"TURING_EVENT_TYPE_AGENT_RUN_STATE_CHANGED":   23,
		"TURING_EVENT_TYPE_DELEGATION_STARTED":        24,
		"TURING_EVENT_TYPE_DELEGATION_UPDATED":        25,
		"TURING_EVENT_TYPE_DELEGATION_FINISHED":       26,
		"TURING_EVENT_TYPE_ATTENTION_CHANGED":         27,
		"TURING_EVENT_TYPE_MCP_OPERATION_STARTED":     28,
		"TURING_EVENT_TYPE_MCP_OPERATION_UPDATED":     29,
		"TURING_EVENT_TYPE_MCP_OPERATION_FINISHED":    30,
		"TURING_EVENT_TYPE_MCP_ELICITATION_REQUESTED": 31,
		"TURING_EVENT_TYPE_MCP_ELICITATION_RESOLVED":  32,
	}
	for name, number := range required {
		value := enum.Values().ByName(name)
		if value == nil || value.Number() != number {
			t.Fatalf("TuringEventType.%s = %v, want %d", name, value, number)
		}
	}

	// TUR-009 allocates 23 only. Value 22 belongs to TUR-004 and must stay
	// reserved until that work lands, whichever order the two features merge in.
	// TUR-004 is expected to name it TURING_EVENT_TYPE_SESSION_DELETED; if that
	// allocation changes, update this expected name rather than freeing 22.
	const tur004Value22 = protoreflect.Name("TURING_EVENT_TYPE_SESSION_DELETED")

	value22 := enum.Values().ByNumber(22)
	switch {
	case value22 == nil:
		if !enum.ReservedRanges().Has(22) {
			t.Fatalf("TuringEventType value 22 is neither reserved nor allocated; TUR-009 does not allocate 22, so it must stay reserved until TUR-004 (expected %s) uses it", tur004Value22)
		}
		if enum.Values().Len() != len(required) {
			t.Fatalf("TuringEventType has %d values, want %d while 22 is reserved", enum.Values().Len(), len(required))
		}
	case value22.Name() == tur004Value22:
		if enum.ReservedRanges().Has(22) {
			t.Fatalf("TuringEventType reserves 22 while %s also allocates it; drop the reservation now that TUR-004 has landed", value22.Name())
		}
		if enum.Values().Len() != len(required)+1 {
			t.Fatalf("TuringEventType has %d values, want %d once TUR-004 allocates 22 as %s", enum.Values().Len(), len(required)+1, value22.Name())
		}
	default:
		t.Fatalf("TuringEventType value 22 = %s, which TUR-009 does not allocate; if TUR-004 changed its value 22, update this guard's expected name (currently %s)", value22.Name(), tur004Value22)
	}
}

func TestRunFailedRetryableRemainsDeprecatedAtFieldFour(t *testing.T) {
	runFailed := turingv1.File_turing_v1_chat_proto.Messages().ByName("RunFailed")
	field := runFailed.Fields().ByName("retryable")
	if field == nil || field.Number() != 4 || field.Kind() != protoreflect.BoolKind || !field.Options().(*descriptorpb.FieldOptions).GetDeprecated() {
		t.Fatalf("RunFailed.retryable must remain deprecated bool field 4: %v", field)
	}
}

func TestRemoteEgressProtoContract(t *testing.T) {
	common := turingv1.File_turing_v1_common_proto
	categories := common.Enums().ByName("EgressDataCategory")
	for _, name := range []protoreflect.Name{
		"EGRESS_DATA_CATEGORY_CURRENT_MESSAGE",
		"EGRESS_DATA_CATEGORY_CONVERSATION_HISTORY",
		"EGRESS_DATA_CATEGORY_CROSS_SESSION_RECALL",
		"EGRESS_DATA_CATEGORY_MEMORY_PROFILE",
		"EGRESS_DATA_CATEGORY_SKILL_CONTENT",
		"EGRESS_DATA_CATEGORY_TOOL_SCHEMAS",
		"EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS",
		"EGRESS_DATA_CATEGORY_TOOL_RESULTS",
		"EGRESS_DATA_CATEGORY_ATTACHMENTS",
		"EGRESS_DATA_CATEGORY_IMAGES",
		"EGRESS_DATA_CATEGORY_AUDIO",
		"EGRESS_DATA_CATEGORY_FILES",
	} {
		if categories == nil || categories.Values().ByName(name) == nil {
			t.Fatalf("EgressDataCategory is missing %s", name)
		}

	}

	disclosure := common.Messages().ByName("RemoteEgressDisclosure")
	assertProtoField(t, disclosure, "challenge", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, disclosure, "provider", 2, protoreflect.EnumKind, false, "")
	assertProtoField(t, disclosure, "model", 3, protoreflect.StringKind, false, "")
	assertProtoField(t, disclosure, "endpoint", 4, protoreflect.StringKind, false, "")
	assertProtoField(t, disclosure, "endpoint_host", 5, protoreflect.StringKind, false, "")
	assertProtoField(t, disclosure, "external_agent_id", 6, protoreflect.StringKind, false, "")
	assertProtoField(t, disclosure, "data_categories", 7, protoreflect.EnumKind, true, "")
	assertProtoField(t, disclosure, "expires_at", 8, protoreflect.MessageKind, false, "google.protobuf.Timestamp")
	assertProtoField(t, disclosure, "remote_mcp_servers", 9, protoreflect.MessageKind, true, "turing.v1.RemoteMcpEgressDestination")
	assertProtoField(t, disclosure, "selected_tools", 10, protoreflect.StringKind, true, "")
	assertProtoField(t, disclosure, "integration_endpoints", 11, protoreflect.MessageKind, true, "turing.v1.IntegrationEgressDestination")
	assertProtoField(t, disclosure, "skills", 12, protoreflect.MessageKind, true, "turing.v1.SkillEgressDisclosure")
	assertProtoField(t, disclosure, "memory_notes", 13, protoreflect.MessageKind, true, "turing.v1.MemoryEgressDisclosure")
	assertProtoField(t, disclosure, "memory_profile_may_be_sent", 14, protoreflect.BoolKind, false, "")
	assertProtoField(t, disclosure, "web_destinations", 15, protoreflect.MessageKind, true, "turing.v1.WebEgressDestination")
	assertProtoField(t, disclosure, "webhook_endpoints", 16, protoreflect.MessageKind, true, "turing.v1.WebhookEgressDestination")
	assertProtoField(t, disclosure, "a2a_peers", 17, protoreflect.MessageKind, true, "turing.v1.A2aPeerEgressDestination")
	assertProtoField(t, disclosure, "remote_mcp_deferred_polling", 18, protoreflect.BoolKind, false, "")
	assertProtoField(t, disclosure, "attachments", 19, protoreflect.MessageKind, false, "turing.v1.AttachmentEgressDisclosure")
	// Membership is exact, not merely inclusive: this is the message the user
	// reads before consenting, so a field appended without being pinned here
	// is an undisclosed egress channel, the change class that churned field 15
	// inside the PR that added memory to this message.
	assertProtoFieldMembers(t, disclosure, map[protoreflect.Name]protoreflect.FieldNumber{
		"challenge": 1, "provider": 2, "model": 3, "endpoint": 4,
		"endpoint_host": 5, "external_agent_id": 6, "data_categories": 7,
		"expires_at": 8, "remote_mcp_servers": 9, "selected_tools": 10,
		"integration_endpoints": 11, "skills": 12, "memory_notes": 13,
		"memory_profile_may_be_sent": 14, "web_destinations": 15,
		"webhook_endpoints": 16, "a2a_peers": 17,
		"remote_mcp_deferred_polling": 18, "attachments": 19,
		"agent_harness_id": 20, "agent_harness_vendor": 21,
		"agent_harness_profile_id": 22, "agent_harness_governance_mode": 23,
		"agent_harness_ephemeral_session": 24, "agent_harness_mcp_bridge_enabled": 25,
		"agent_harness_transport": 26,
	})

	webDest := common.Messages().ByName("WebEgressDestination")
	assertProtoField(t, webDest, "kind", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, webDest, "display_name", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, webDest, "endpoint", 3, protoreflect.StringKind, false, "")
	assertProtoField(t, webDest, "endpoint_host", 4, protoreflect.StringKind, false, "")
	assertProtoField(t, webDest, "tools", 5, protoreflect.StringKind, true, "")
	assertProtoField(t, webDest, "allowed_domains", 6, protoreflect.StringKind, true, "")
	assertProtoField(t, webDest, "denied_domains", 7, protoreflect.StringKind, true, "")
	assertProtoFieldMembers(t, webDest, map[protoreflect.Name]protoreflect.FieldNumber{
		"kind": 1, "display_name": 2, "endpoint": 3, "endpoint_host": 4,
		"tools": 5, "allowed_domains": 6, "denied_domains": 7,
	})

	// The disclosure is what the user reads before consenting, so its memory
	// fields name content, never the signed snapshot fingerprint the run-owned
	// decision carries internally.
	memoryDisclosure := common.Messages().ByName("MemoryEgressDisclosure")
	assertProtoField(t, memoryDisclosure, "note_id", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, memoryDisclosure, "title", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, memoryDisclosure, "vault_path", 3, protoreflect.StringKind, false, "")
	assertProtoField(t, memoryDisclosure, "tier", 4, protoreflect.EnumKind, false, "")
	assertProtoField(t, memoryDisclosure, "body_may_be_sent", 5, protoreflect.BoolKind, false, "")
	assertProtoField(t, memoryDisclosure, "sensitivity", 6, protoreflect.EnumKind, false, "")
	if memoryDisclosure.Fields().ByName("memory_snapshot_fingerprint") != nil {
		t.Fatal("MemoryEgressDisclosure must not carry a snapshot fingerprint")
	}
	assertProtoFieldMembers(t, memoryDisclosure, map[protoreflect.Name]protoreflect.FieldNumber{
		"note_id": 1, "title": 2, "vault_path": 3, "tier": 4,
		"body_may_be_sent": 5, "sensitivity": 6,
	})

	assertProtoEnumValues(t, common.Enums().ByName("MemoryTier"), map[protoreflect.Name]protoreflect.EnumNumber{
		"MEMORY_TIER_UNSPECIFIED": 0,
		"MEMORY_TIER_PERSONA":     1,
		"MEMORY_TIER_PROFILE":     2,
		"MEMORY_TIER_BELIEF":      3,
		"MEMORY_TIER_NOTE":        4,
	})

	skill := common.Messages().ByName("SkillEgressDisclosure")
	assertProtoField(t, skill, "skill_id", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, skill, "display_name", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, skill, "body_may_be_sent", 3, protoreflect.BoolKind, false, "")

	remoteMCP := common.Messages().ByName("RemoteMcpEgressDestination")
	assertProtoField(t, remoteMCP, "server_name", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, remoteMCP, "endpoint", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, remoteMCP, "endpoint_host", 3, protoreflect.StringKind, false, "")

	webhookDest := common.Messages().ByName("WebhookEgressDestination")
	assertProtoField(t, webhookDest, "webhook_id", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, webhookDest, "name", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, webhookDest, "display_name", 3, protoreflect.StringKind, false, "")
	assertProtoField(t, webhookDest, "endpoint", 4, protoreflect.StringKind, false, "")
	assertProtoField(t, webhookDest, "endpoint_host", 5, protoreflect.StringKind, false, "")
	assertProtoField(t, webhookDest, "tools", 6, protoreflect.StringKind, true, "")

	consent := common.Messages().ByName("RemoteEgressConsent")
	assertProtoField(t, consent, "challenge", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, consent, "acknowledged_data_categories", 2, protoreflect.EnumKind, true, "")
	assertProtoField(t, consent, "acknowledged", 3, protoreflect.BoolKind, false, "")

	decision := common.Messages().ByName("RunEgressDecision")
	assertProtoField(t, decision, "decision_id", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, decision, "version", 2, protoreflect.Int32Kind, false, "")
	assertProtoField(t, decision, "provider", 3, protoreflect.EnumKind, false, "")
	assertProtoField(t, decision, "model", 4, protoreflect.StringKind, false, "")
	assertProtoField(t, decision, "endpoint", 5, protoreflect.StringKind, false, "")
	assertProtoField(t, decision, "endpoint_host", 6, protoreflect.StringKind, false, "")
	assertProtoField(t, decision, "external_agent_id", 7, protoreflect.StringKind, false, "")
	assertProtoField(t, decision, "data_categories", 8, protoreflect.EnumKind, true, "")
	assertProtoField(t, decision, "consent_granted_at", 9, protoreflect.MessageKind, false, "google.protobuf.Timestamp")
	assertProtoField(t, decision, "challenge_fingerprint", 10, protoreflect.StringKind, false, "")
	assertProtoField(t, decision, "selected_tools", 11, protoreflect.StringKind, true, "")
	assertProtoField(t, decision, "skill_snapshot_fingerprint", 12, protoreflect.StringKind, false, "")
	assertProtoField(t, decision, "recall_applicable", 13, protoreflect.BoolKind, false, "")
	assertProtoField(t, decision, "memory_profile_applicable", 14, protoreflect.BoolKind, false, "")
	assertProtoField(t, decision, "external_credential_ref_hash", 15, protoreflect.StringKind, false, "")
	assertProtoField(t, decision, "request_digest", 16, protoreflect.StringKind, false, "")
	assertProtoField(t, decision, "remote_mcp_servers", 17, protoreflect.MessageKind, true, "turing.v1.RemoteMcpEgressDestination")
	assertProtoField(t, decision, "integration_endpoints", 18, protoreflect.MessageKind, true, "turing.v1.IntegrationEgressDestination")
	assertProtoField(t, decision, "memory_snapshot_fingerprint", 19, protoreflect.StringKind, false, "")
	assertProtoField(t, decision, "web_destinations", 20, protoreflect.MessageKind, true, "turing.v1.WebEgressDestination")
	assertProtoField(t, decision, "webhook_endpoints", 21, protoreflect.MessageKind, true, "turing.v1.WebhookEgressDestination")
	assertProtoField(t, decision, "a2a_peers", 22, protoreflect.MessageKind, true, "turing.v1.A2aPeerEgressDestination")
	assertProtoField(t, decision, "attachment_snapshot_fingerprint", 23, protoreflect.StringKind, false, "")
	assertProtoField(t, decision, "image_attachment_count", 24, protoreflect.Int32Kind, false, "")
	assertProtoField(t, decision, "audio_attachment_count", 25, protoreflect.Int32Kind, false, "")
	assertProtoField(t, decision, "file_attachment_count", 26, protoreflect.Int32Kind, false, "")
	// The decision is the frozen record of what the disclosure's consent
	// covered; the same exactness applies — an unpinned field here is consent
	// scope nobody reviewed.
	assertProtoFieldMembers(t, decision, map[protoreflect.Name]protoreflect.FieldNumber{
		"decision_id": 1, "version": 2, "provider": 3, "model": 4,
		"endpoint": 5, "endpoint_host": 6, "external_agent_id": 7,
		"data_categories": 8, "consent_granted_at": 9,
		"challenge_fingerprint": 10, "selected_tools": 11,
		"skill_snapshot_fingerprint": 12, "recall_applicable": 13,
		"memory_profile_applicable": 14, "external_credential_ref_hash": 15,
		"request_digest": 16, "remote_mcp_servers": 17,
		"integration_endpoints": 18, "memory_snapshot_fingerprint": 19,
		"web_destinations": 20, "webhook_endpoints": 21, "a2a_peers": 22,
		"attachment_snapshot_fingerprint": 23, "image_attachment_count": 24,
		"audio_attachment_count": 25, "file_attachment_count": 26,
		"agent_harness_id": 27, "agent_harness_vendor": 28,
		"agent_harness_profile_id": 29, "agent_harness_governance_mode": 30,
		"agent_harness_ephemeral_session": 31, "agent_harness_mcp_bridge_enabled": 32,
		"agent_harness_transport": 33,
	})

	provider := common.Messages().ByName("ProviderConfig")
	assertProtoField(t, provider, "remote_endpoint", 5, protoreflect.StringKind, false, "")
	assertProtoField(t, provider, "requires_per_run_consent", 6, protoreflect.BoolKind, false, "")

	chatFile := turingv1.File_turing_v1_chat_proto
	send := chatFile.Messages().ByName("SendMessageRequest")
	assertProtoField(t, send, "remote_egress_consent", 11, protoreflect.MessageKind, false, "turing.v1.RemoteEgressConsent")
	prepare := chatFile.Messages().ByName("PrepareRemoteEgressRequest")
	assertProtoField(t, prepare, "session_id", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, prepare, "content", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, prepare, "idempotency_key", 7, protoreflect.StringKind, false, "")
	response := chatFile.Messages().ByName("PrepareRemoteEgressResponse")
	assertProtoField(t, response, "disclosure", 1, protoreflect.MessageKind, false, "turing.v1.RemoteEgressDisclosure")
	service := chatFile.Services().ByName("ChatService")
	method := service.Methods().ByName("PrepareRemoteEgress")
	if method == nil {
		t.Fatal("ChatService.PrepareRemoteEgress is missing")
	}
	if got := string(method.Input().FullName()); got != "turing.v1.PrepareRemoteEgressRequest" {
		t.Fatalf("PrepareRemoteEgress input = %q", got)
	}
	if got := string(method.Output().FullName()); got != "turing.v1.PrepareRemoteEgressResponse" {
		t.Fatalf("PrepareRemoteEgress output = %q", got)
	}

	job := turingv1.File_turing_v1_runtime_proto.Messages().ByName("AgentJob")
	assertProtoField(t, job, "egress_decision", 17, protoreflect.MessageKind, false, "turing.v1.RunEgressDecision")
	assertProtoField(t, job, "selected_tools", 18, protoreflect.StringKind, true, "")
	externalTarget := turingv1.File_turing_v1_runtime_proto.Messages().ByName("ExternalAgentTarget")
	assertProtoField(t, externalTarget, "agent_id", 4, protoreflect.StringKind, false, "")

	auditPayload := turingv1.File_turing_v1_audit_proto.Messages().ByName("AuditPayload")
	assertProtoField(t, auditPayload, "endpoint_host", 22, protoreflect.StringKind, false, "")
	assertProtoField(t, auditPayload, "egress_data_categories", 23, protoreflect.EnumKind, true, "")
	assertProtoField(t, auditPayload, "egress_decision_version", 24, protoreflect.Int32Kind, false, "")
	assertProtoField(t, auditPayload, "egress_consent_granted_at", 25, protoreflect.MessageKind, false, "google.protobuf.Timestamp")
}

func TestMemoryProtoContract(t *testing.T) {
	file := turingv1.File_turing_v1_memory_proto

	assertProtoEnumValues(t, file.Enums().ByName("MemoryCandidateKind"), map[protoreflect.Name]protoreflect.EnumNumber{
		"MEMORY_CANDIDATE_KIND_UNSPECIFIED":  0,
		"MEMORY_CANDIDATE_KIND_BELIEF":       1,
		"MEMORY_CANDIDATE_KIND_PROFILE_EDIT": 2,
	})
	assertProtoEnumValues(t, file.Enums().ByName("MemoryCandidateState"), map[protoreflect.Name]protoreflect.EnumNumber{
		"MEMORY_CANDIDATE_STATE_UNSPECIFIED": 0,
		"MEMORY_CANDIDATE_STATE_PENDING":     1,
		"MEMORY_CANDIDATE_STATE_PROMOTED":    2,
		"MEMORY_CANDIDATE_STATE_REJECTED":    3,
		"MEMORY_CANDIDATE_STATE_WITHDRAWN":   4,
		// The claim an apply takes before it writes profile.md. It is not a
		// decision waiting to be taken and not a decision already recorded: it
		// is the window in which the user's own document may already carry
		// words nothing has finished accounting for, and a client that could
		// not name it would render a proposal with buttons the server refuses.
		"MEMORY_CANDIDATE_STATE_PROFILE_APPLYING": 5,
	})
	// The managed/unmanaged distinction a client renders: whether Turing may
	// rewrite a file the user can also edit by hand in their own vault.
	assertProtoEnumValues(t, file.Enums().ByName("MemoryNoteStatus"), map[protoreflect.Name]protoreflect.EnumNumber{
		"MEMORY_NOTE_STATUS_UNSPECIFIED": 0,
		"MEMORY_NOTE_STATUS_MANAGED":     1,
		"MEMORY_NOTE_STATUS_UNMANAGED":   2,
		"MEMORY_NOTE_STATUS_WITHDRAWN":   3,
	})
	assertProtoEnumValues(t, file.Enums().ByName("MemoryProvenanceKind"), map[protoreflect.Name]protoreflect.EnumNumber{
		"MEMORY_PROVENANCE_KIND_UNSPECIFIED":             0,
		"MEMORY_PROVENANCE_KIND_PROMOTED_FROM_CANDIDATE": 1,
		"MEMORY_PROVENANCE_KIND_USER_AUTHORED":           2,
		"MEMORY_PROVENANCE_KIND_IMPORTED":                3,
	})
	assertProtoEnumValues(t, file.Enums().ByName("MemoryUnavailableReason"), map[protoreflect.Name]protoreflect.EnumNumber{
		"MEMORY_UNAVAILABLE_REASON_UNSPECIFIED":          0,
		"MEMORY_UNAVAILABLE_REASON_NONE":                 1,
		"MEMORY_UNAVAILABLE_REASON_DISABLED":             2,
		"MEMORY_UNAVAILABLE_REASON_VAULT_MISSING":        3,
		"MEMORY_UNAVAILABLE_REASON_VAULT_UNREADABLE":     4,
		"MEMORY_UNAVAILABLE_REASON_CONTENT_PARSE_FAILED": 5,
		"MEMORY_UNAVAILABLE_REASON_CONTENT_TOO_LARGE":    6,
	})

	provenance := file.Messages().ByName("MemoryProvenance")
	assertProtoFieldMembers(t, provenance, map[protoreflect.Name]protoreflect.FieldNumber{
		"kind": 1, "source_session_id": 2, "source_session_title": 3, "observed_at": 4,
		"withdrawn": 5, "withdrawn_at": 6, "evidence_count": 7,
	})
	// Withdrawal is stated, never inferred from an absent session: a client has
	// to be able to say the claim is no longer supported.
	assertProtoField(t, provenance, "withdrawn", 5, protoreflect.BoolKind, false, "")

	candidate := file.Messages().ByName("MemoryCandidate")
	assertProtoFieldMembers(t, candidate, map[protoreflect.Name]protoreflect.FieldNumber{
		"candidate_id": 1, "kind": 2, "inbox_path": 3, "content": 4, "content_hash": 5,
		"state": 6, "provenance": 7, "promoted_note_id": 8, "created_at": 9, "updated_at": 10,
		"decided_at": 11, "parse_error": 12, "unavailable_reason": 13, "managed": 14,
		"untracked": 15, "sensitivity": 16, "origin": 17,
	})
	// An inbox file Turing wrote and lost the record of is unmanaged like a
	// user's own draft and is not the same thing, so it says which it is
	// rather than leaving a client to present a model's claim about the user
	// as something they wrote themselves.
	assertProtoField(t, candidate, "untracked", 15, protoreflect.BoolKind, false, "")
	// A draft the user dropped into the inbox themselves is listed so they know
	// Turing can see it, and marked so no client offers to promote it.
	assertProtoField(t, candidate, "managed", 14, protoreflect.BoolKind, false, "")
	// Full content, never a preview: the user is accepting exactly this text.
	assertProtoField(t, candidate, "content", 4, protoreflect.StringKind, false, "")

	note := file.Messages().ByName("MemoryNote")
	assertProtoFieldMembers(t, note, map[protoreflect.Name]protoreflect.FieldNumber{
		"note_id": 1, "path": 2, "title": 3, "content": 4, "content_hash": 5, "status": 6,
		"tier": 7, "provenance": 8, "created_at": 9, "updated_at": 10, "parse_error": 11,
		"unavailable_reason": 12, "sensitivity": 13, "current_revision_id": 14,
		"revision_count": 15, "superseded_by_note_id": 16, "superseded_at": 17,
	})

	profile := file.Messages().ByName("MemoryProfile")
	assertProtoFieldMembers(t, profile, map[protoreflect.Name]protoreflect.FieldNumber{
		"content": 1, "content_hash": 2, "status": 3, "updated_at": 4, "parse_error": 5,
		"unavailable_reason": 6, "pinned_truncated": 7, "pinned_bytes": 8, "sensitivity": 9,
	})

	// The persona is its own message, not a second MemoryProfile: it is the
	// user's description of Turing, the only unframed instruction channel in
	// memory, and the one document no proposal may ever write.
	persona := file.Messages().ByName("MemoryPersona")
	assertProtoFieldMembers(t, persona, map[protoreflect.Name]protoreflect.FieldNumber{
		"content": 1, "content_hash": 2, "status": 3, "updated_at": 4, "parse_error": 5,
		"unavailable_reason": 6, "pinned_truncated": 7, "pinned_bytes": 8, "sensitivity": 9,
	})

	// content is the document as it stands on disk and content_hash is a hash
	// of exactly those bytes, because it doubles as the compare-and-set token
	// for a save. The two pinned_* fields are the separate statement about the
	// runtime: how much of this reaches a prompt, and whether the rest is cut.
	// Collapsing them — serving the truncated pin and its post-truncation hash
	// as the editor's document — makes a long document unsaveable forever.
	for _, document := range []protoreflect.MessageDescriptor{profile, persona} {
		assertProtoField(t, document, "content", 1, protoreflect.StringKind, false, "")
		assertProtoField(t, document, "content_hash", 2, protoreflect.StringKind, false, "")
		assertProtoField(t, document, "pinned_truncated", 7, protoreflect.BoolKind, false, "")
		assertProtoField(t, document, "pinned_bytes", 8, protoreflect.Int32Kind, false, "")
	}

	state := file.Messages().ByName("ListMemoryStateResponse")
	assertProtoFieldMembers(t, state, map[protoreflect.Name]protoreflect.FieldNumber{
		"settings": 1, "tiers": 2, "notes": 3, "candidates": 4, "profile": 5, "persona": 6,
	})
	assertProtoField(t, state, "persona", 6, protoreflect.MessageKind, false, "turing.v1.MemoryPersona")

	// Both hand-authored saves are compare-and-set, and neither carries a
	// candidate: they are the user writing their own documents, which is a
	// different authority from applying a proposal a model wrote.
	savePersona := file.Messages().ByName("SaveMemoryPersonaRequest")
	assertProtoFieldMembers(t, savePersona, map[protoreflect.Name]protoreflect.FieldNumber{
		"content": 1, "expected_content_hash": 2,
	})
	saveProfile := file.Messages().ByName("SaveMemoryProfileRequest")
	assertProtoFieldMembers(t, saveProfile, map[protoreflect.Name]protoreflect.FieldNumber{
		"content": 1, "expected_content_hash": 2,
	})
	for _, request := range []protoreflect.MessageDescriptor{savePersona, saveProfile} {
		if request.Fields().ByName("candidate_id") != nil {
			t.Fatalf("%s must not take a candidate; that is ApplyMemoryProfile's authority", request.Name())
		}
		if request.Fields().ByName("path") != nil {
			t.Fatalf("%s must not take a path; each save writes exactly one document", request.Name())
		}
	}

	tierState := file.Messages().ByName("MemoryTierState")
	assertProtoField(t, tierState, "tier", 1, protoreflect.EnumKind, false, "")
	assertProtoField(t, tierState, "enabled", 2, protoreflect.BoolKind, false, "")

	apply := file.Messages().ByName("ApplyMemoryProfileRequest")
	assertProtoField(t, apply, "content", 1, protoreflect.StringKind, false, "")
	// Compare-and-set: an edit composed against a stale profile is rejected
	// rather than silently overwriting a concurrent one.
	assertProtoField(t, apply, "expected_content_hash", 2, protoreflect.StringKind, false, "")
	// The profile is written only on the authority of a proposal the user is
	// looking at, so there is a candidate here and never a path.
	assertProtoField(t, apply, "candidate_id", 3, protoreflect.StringKind, false, "")
	// The second compare-and-set, over the proposal's own bytes. It is a
	// separate field from expected_content_hash because the two answer separate
	// questions — "is the profile still the one I read?" and "is the proposal
	// still the one I accepted?" — and a single token could only ever answer
	// one of them.
	assertProtoField(t, apply, "expected_candidate_hash", 4, protoreflect.StringKind, false, "")

	// The response separates the write from the tidying after it. Once
	// profile.md holds the reviewed document the decision has been taken, and
	// an apply that could not afterwards remove the proposal must not report
	// that as a failed edit.
	applied := file.Messages().ByName("ApplyMemoryProfileResponse")
	assertProtoFieldMembers(t, applied, map[protoreflect.Name]protoreflect.FieldNumber{
		"profile": 1, "cleanup_pending": 2,
	})
	assertProtoField(t, applied, "cleanup_pending", 2, protoreflect.BoolKind, false, "")

	// A memory tool call names its run and nothing else. No session id, no
	// path, no scope: the server resolves the conversation from its own tables.
	call := file.Messages().ByName("CallMemoryToolRequest")
	assertProtoFieldMembers(t, call, map[protoreflect.Name]protoreflect.FieldNumber{
		"run_id": 1, "approval_id": 2, "tool_name": 3, "args": 4,
	})

	promote := file.Messages().ByName("PromoteMemoryCandidateRequest")
	assertProtoField(t, promote, "candidate_id", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, promote, "expected_content_hash", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, promote, "expected_candidate_hash", 5, protoreflect.StringKind, false, "")

	// Every decision binds itself to the exact inbox bytes the user was shown,
	// including the refusal: a claim the user did not read is not a claim they
	// refused.
	reject := file.Messages().ByName("RejectMemoryCandidateRequest")
	assertProtoField(t, reject, "candidate_id", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, reject, "expected_content_hash", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, reject, "expected_candidate_hash", 4, protoreflect.StringKind, false, "")

	service := file.Services().ByName("MemoryService")
	if service == nil {
		t.Fatal("MemoryService is missing")
	}
	for method, io := range map[protoreflect.Name][2]string{
		"ListMemoryState":             {"turing.v1.ListMemoryStateRequest", "turing.v1.ListMemoryStateResponse"},
		"GetMemorySettings":           {"turing.v1.GetMemorySettingsRequest", "turing.v1.MemorySettings"},
		"SetMemoryEnabled":            {"turing.v1.SetMemoryEnabledRequest", "turing.v1.MemorySettings"},
		"PromoteMemoryCandidate":      {"turing.v1.PromoteMemoryCandidateRequest", "turing.v1.PromoteMemoryCandidateResponse"},
		"RejectMemoryCandidate":       {"turing.v1.RejectMemoryCandidateRequest", "turing.v1.RejectMemoryCandidateResponse"},
		"GetMemoryProfile":            {"turing.v1.GetMemoryProfileRequest", "turing.v1.MemoryProfile"},
		"ApplyMemoryProfile":          {"turing.v1.ApplyMemoryProfileRequest", "turing.v1.ApplyMemoryProfileResponse"},
		"ListMemoryTools":             {"turing.v1.ListMemoryToolsRequest", "turing.v1.ListMemoryToolsResponse"},
		"CallMemoryTool":              {"turing.v1.CallMemoryToolRequest", "turing.v1.CallMemoryToolResponse"},
		"ListMemoryCandidates":        {"turing.v1.ListMemoryCandidatesRequest", "turing.v1.ListMemoryCandidatesResponse"},
		"GetMemoryCandidate":          {"turing.v1.GetMemoryCandidateRequest", "turing.v1.MemoryCandidate"},
		"GetMemoryPersona":            {"turing.v1.GetMemoryPersonaRequest", "turing.v1.MemoryPersona"},
		"SaveMemoryPersona":           {"turing.v1.SaveMemoryPersonaRequest", "turing.v1.SaveMemoryPersonaResponse"},
		"SaveMemoryProfile":           {"turing.v1.SaveMemoryProfileRequest", "turing.v1.SaveMemoryProfileResponse"},
		"SetMemoryAutoExtractEnabled": {"turing.v1.SetMemoryAutoExtractEnabledRequest", "turing.v1.MemorySettings"},
		"ListMemoryNoteRevisions":     {"turing.v1.ListMemoryNoteRevisionsRequest", "turing.v1.ListMemoryNoteRevisionsResponse"},
		"SupersedeMemoryNote":         {"turing.v1.SupersedeMemoryNoteRequest", "turing.v1.SupersedeMemoryNoteResponse"},
		"RevertMemoryNoteRevision":    {"turing.v1.RevertMemoryNoteRevisionRequest", "turing.v1.RevertMemoryNoteRevisionResponse"},
		"DeleteMemoryNote":            {"turing.v1.DeleteMemoryNoteRequest", "turing.v1.DeleteMemoryNoteResponse"},
	} {
		descriptor := service.Methods().ByName(method)
		if descriptor == nil {
			t.Fatalf("MemoryService.%s is missing", method)
		}
		if got := string(descriptor.Input().FullName()); got != io[0] {
			t.Fatalf("MemoryService.%s input = %q, want %q", method, got, io[0])
		}
		if got := string(descriptor.Output().FullName()); got != io[1] {
			t.Fatalf("MemoryService.%s output = %q, want %q", method, got, io[1])
		}
	}

	// The facet split needs stable method names on both sides, and dynamic
	// memory-tool wiring needs the internal one by name.
	for name, want := range map[string]string{
		turingv1.MemoryService_ListMemoryTools_FullMethodName: "/turing.v1.MemoryService/ListMemoryTools",
		turingv1.MemoryService_CallMemoryTool_FullMethodName:  "/turing.v1.MemoryService/CallMemoryTool",
		turingv1.MemoryService_ListMemoryState_FullMethodName: "/turing.v1.MemoryService/ListMemoryState",
	} {
		if name != want {
			t.Fatalf("full method name = %q, want %q", name, want)
		}
	}

	// Nothing on the public memory surface may carry a signed snapshot
	// fingerprint; that lives only on the run-owned decision and job.
	for index := 0; index < file.Messages().Len(); index++ {
		message := file.Messages().Get(index)
		if message.Fields().ByName("memory_snapshot_fingerprint") != nil {
			t.Fatalf("%s exposes memory_snapshot_fingerprint on the public memory surface", message.FullName())
		}
	}
}

func TestPinnedMemorySnapshotRuntimeContract(t *testing.T) {
	file := turingv1.File_turing_v1_runtime_proto
	job := file.Messages().ByName("AgentJob")
	assertProtoField(t, job, "pinned_persona", 21, protoreflect.MessageKind, false, "turing.v1.PinnedPersonaSnapshot")
	assertProtoField(t, job, "pinned_profile", 22, protoreflect.MessageKind, false, "turing.v1.PinnedProfileSnapshot")
	assertProtoField(t, job, "memory_snapshot_fingerprint", 23, protoreflect.StringKind, false, "")

	persona := file.Messages().ByName("PinnedPersonaSnapshot")
	assertProtoFieldMembers(t, persona, map[protoreflect.Name]protoreflect.FieldNumber{
		"persona_id": 1, "display_name": 2, "body": 3, "content_hash": 4, "withheld": 5,
		"sensitivity": 6, "sensitivity_override": 7,
	})
	profile := file.Messages().ByName("PinnedProfileSnapshot")
	assertProtoFieldMembers(t, profile, map[protoreflect.Name]protoreflect.FieldNumber{
		"profile_id": 1, "body": 2, "content_hash": 3, "withheld": 4,
		"sensitivity": 5, "sensitivity_override": 6,
	})
}

// The specialist-job contract a worker honors at team protocol 1.
func TestSpecialistJobRuntimeContract(t *testing.T) {
	file := turingv1.File_turing_v1_runtime_proto
	job := file.Messages().ByName("AgentJob")
	assertProtoField(t, job, "agent_profile", 24, protoreflect.MessageKind, false, "turing.v1.AgentProfileSnapshot")
	assertProtoField(t, job, "enforce_selected_tools", 25, protoreflect.BoolKind, false, "")
	assertProtoField(t, job, "skip_automatic_recall", 26, protoreflect.BoolKind, false, "")
	assertProtoFieldMembers(t, file.Messages().ByName("AgentProfileSnapshot"), map[protoreflect.Name]protoreflect.FieldNumber{
		"profile_id": 1, "revision": 2, "display_name": 3, "emoji": 4, "instructions": 5, "max_tool_calls": 6, "max_tool_iterations": 7,
	})
	capabilities := file.Messages().ByName("WorkerCapabilities")
	assertProtoField(t, capabilities, "team_protocol_version", 8, protoreflect.Int32Kind, false, "")
	assertProtoField(t, capabilities, "max_tool_calls_per_run", 9, protoreflect.Int32Kind, false, "")
	assertProtoField(t, capabilities, "max_tool_iterations", 10, protoreflect.Int32Kind, false, "")
}

// The team tool a run is offered is read over the internal TeamService
// facet, by a method name the runtime identity grants on its own.
func TestTeamToolsProtoContract(t *testing.T) {
	file := turingv1.File_turing_v1_team_proto
	method := file.Services().ByName("TeamService").Methods().ByName("ListTeamTools")
	if method == nil {
		t.Fatal("TeamService.ListTeamTools is missing")
	}
	if method.Input().FullName() != "turing.v1.ListTeamToolsRequest" || method.Output().FullName() != "turing.v1.ListTeamToolsResponse" {
		t.Fatalf("ListTeamTools = %s -> %s", method.Input().FullName(), method.Output().FullName())
	}
	if turingv1.TeamService_ListTeamTools_FullMethodName != "/turing.v1.TeamService/ListTeamTools" {
		t.Fatalf("full method name = %q", turingv1.TeamService_ListTeamTools_FullMethodName)
	}
	assertProtoFieldMembers(t, file.Messages().ByName("ListTeamToolsRequest"), map[protoreflect.Name]protoreflect.FieldNumber{"run_id": 1})
	assertProtoField(t, file.Messages().ByName("ListTeamToolsResponse"), "tools", 1, protoreflect.MessageKind, true, "turing.v1.TeamToolDescriptor")
	descriptor := file.Messages().ByName("TeamToolDescriptor")
	assertProtoField(t, descriptor, "tool_name", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, descriptor, "policy", 2, protoreflect.EnumKind, false, "")
	assertProtoField(t, descriptor, "schema", 3, protoreflect.MessageKind, false, "google.protobuf.Struct")
	assertProtoField(t, descriptor, "enabled", 4, protoreflect.BoolKind, false, "")
	assertProtoField(t, descriptor, "description", 5, protoreflect.StringKind, false, "")
	assertProtoFieldMembers(t, descriptor, map[protoreflect.Name]protoreflect.FieldNumber{
		"tool_name": 1, "policy": 2, "schema": 3, "enabled": 4, "description": 5,
	})
}

func TestCallTeamToolProtoContract(t *testing.T) {
	file := turingv1.File_turing_v1_team_proto
	method := file.Services().ByName("TeamService").Methods().ByName("CallTeamTool")
	if method == nil {
		t.Fatal("TeamService.CallTeamTool is missing")
	}
	if method.Input().FullName() != "turing.v1.CallTeamToolRequest" || method.Output().FullName() != "turing.v1.CallTeamToolResponse" {
		t.Fatalf("CallTeamTool = %s -> %s", method.Input().FullName(), method.Output().FullName())
	}
	if turingv1.TeamService_CallTeamTool_FullMethodName != "/turing.v1.TeamService/CallTeamTool" {
		t.Fatalf("full method name = %q", turingv1.TeamService_CallTeamTool_FullMethodName)
	}
	request := file.Messages().ByName("CallTeamToolRequest")
	for name, number := range map[protoreflect.Name]protoreflect.FieldNumber{
		"run_id": 1, "assignment_attempt_id": 2, "approval_id": 3, "tool_call_id": 4, "tool_name": 5,
	} {
		assertProtoField(t, request, name, number, protoreflect.StringKind, false, "")
	}
	assertProtoField(t, request, "args", 6, protoreflect.MessageKind, false, "google.protobuf.Struct")
	assertProtoFieldMembers(t, request, map[protoreflect.Name]protoreflect.FieldNumber{
		"run_id": 1, "assignment_attempt_id": 2, "approval_id": 3, "tool_call_id": 4, "tool_name": 5, "args": 6,
	})
	response := file.Messages().ByName("CallTeamToolResponse")
	assertProtoField(t, response, "result", 1, protoreflect.MessageKind, false, "google.protobuf.Struct")
	assertProtoFieldMembers(t, response, map[protoreflect.Name]protoreflect.FieldNumber{"result": 1})
}

// Child egress consent: a profile names the tools that need it, a
// delegation says where its consent stands, and two public methods prepare
// and record the user's decision for one task.
func TestDelegationEgressProtoContract(t *testing.T) {
	file := turingv1.File_turing_v1_team_proto
	profile := file.Messages().ByName("AgentProfile")
	assertProtoField(t, profile, "consent_tools", 21, protoreflect.StringKind, true, "")
	assertProtoField(t, profile, "effective_max_tool_calls", 22, protoreflect.Int32Kind, false, "")
	assertProtoField(t, profile, "worker_max_tool_calls", 23, protoreflect.Int32Kind, false, "")
	assertProtoField(t, profile, "max_tool_iterations", 24, protoreflect.Int32Kind, false, "")
	assertProtoField(t, profile, "effective_max_tool_iterations", 25, protoreflect.Int32Kind, false, "")
	assertProtoField(t, profile, "worker_max_tool_iterations", 26, protoreflect.Int32Kind, false, "")
	delegation := file.Messages().ByName("Delegation")
	assertProtoField(t, delegation, "egress_tools", 18, protoreflect.StringKind, true, "")
	assertProtoField(t, delegation, "egress_consent", 19, protoreflect.StringKind, false, "")
	assertProtoField(t, delegation, "egress_required", 20, protoreflect.BoolKind, false, "")
	assertProtoField(t, delegation, "external_agent_id", 21, protoreflect.StringKind, false, "")
	assertProtoField(t, delegation, "external_agent_name", 22, protoreflect.StringKind, false, "")
	assertProtoField(t, delegation, "external_agent_endpoint_host", 23, protoreflect.StringKind, false, "")
	assertProtoField(t, delegation, "model", 24, protoreflect.StringKind, false, "")
	assertProtoField(t, profile, "external_agent", 27, protoreflect.StringKind, false, "")
	assertProtoField(t, profile, "resolved_external_agent_id", 28, protoreflect.StringKind, false, "")
	assertProtoField(t, profile, "resolved_external_agent_name", 29, protoreflect.StringKind, false, "")
	assertProtoField(t, profile, "resolved_external_agent_endpoint_host", 30, protoreflect.StringKind, false, "")
	for name, want := range map[protoreflect.Name][2]protoreflect.FullName{
		"PrepareDelegationEgress": {"turing.v1.PrepareDelegationEgressRequest", "turing.v1.PrepareDelegationEgressResponse"},
		"DecideDelegationEgress":  {"turing.v1.DecideDelegationEgressRequest", "turing.v1.Delegation"},
	} {
		method := file.Services().ByName("TeamService").Methods().ByName(name)
		if method == nil || method.Input().FullName() != want[0] || method.Output().FullName() != want[1] {
			t.Fatalf("TeamService.%s = %v, want %v", name, method, want)
		}
	}
	assertProtoFieldMembers(t, file.Messages().ByName("PrepareDelegationEgressRequest"), map[protoreflect.Name]protoreflect.FieldNumber{"delegation_id": 1})
	assertProtoField(t, file.Messages().ByName("PrepareDelegationEgressResponse"), "disclosure", 1, protoreflect.MessageKind, false, "turing.v1.RemoteEgressDisclosure")
	decide := file.Messages().ByName("DecideDelegationEgressRequest")
	assertProtoField(t, decide, "delegation_id", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, decide, "consent", 2, protoreflect.MessageKind, false, "turing.v1.RemoteEgressConsent")
	assertProtoFieldMembers(t, decide, map[protoreflect.Name]protoreflect.FieldNumber{"delegation_id": 1, "consent": 2})
}

func TestA2AProtoContract(t *testing.T) {
	common := turingv1.File_turing_v1_common_proto
	a2aDest := common.Messages().ByName("A2aPeerEgressDestination")
	assertProtoField(t, a2aDest, "peer_id", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, a2aDest, "peer_name", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, a2aDest, "display_name", 3, protoreflect.StringKind, false, "")
	assertProtoField(t, a2aDest, "endpoint", 4, protoreflect.StringKind, false, "")
	assertProtoField(t, a2aDest, "endpoint_host", 5, protoreflect.StringKind, false, "")
	assertProtoField(t, a2aDest, "tool_name", 6, protoreflect.StringKind, false, "")
	assertProtoFieldMembers(t, a2aDest, map[protoreflect.Name]protoreflect.FieldNumber{
		"peer_id": 1, "peer_name": 2, "display_name": 3, "endpoint": 4, "endpoint_host": 5, "tool_name": 6,
	})

	file := turingv1.File_turing_v1_a2a_proto
	service := file.Services().ByName("A2aService")
	for name, want := range map[protoreflect.Name][2]protoreflect.FullName{
		"RegisterA2aPeer":         {"turing.v1.RegisterA2aPeerRequest", "turing.v1.A2aPeer"},
		"ListA2aPeers":            {"turing.v1.ListA2aPeersRequest", "turing.v1.ListA2aPeersResponse"},
		"GetA2aPeer":              {"turing.v1.GetA2aPeerRequest", "turing.v1.A2aPeer"},
		"SetA2aPeerEnabled":       {"turing.v1.SetA2aPeerEnabledRequest", "turing.v1.A2aPeer"},
		"RefreshA2aPeerCard":      {"turing.v1.RefreshA2aPeerCardRequest", "turing.v1.A2aPeer"},
		"RotateA2aPeerCredential": {"turing.v1.RotateA2aPeerCredentialRequest", "turing.v1.A2aPeer"},
		"DeleteA2aPeer":           {"turing.v1.DeleteA2aPeerRequest", "turing.v1.DeleteA2aPeerResponse"},
		"ListA2aTools":            {"turing.v1.ListA2aToolsRequest", "turing.v1.ListA2aToolsResponse"},
		"CallA2aTool":             {"turing.v1.CallA2aToolRequest", "turing.v1.CallA2aToolResponse"},
	} {
		method := service.Methods().ByName(name)
		if method == nil || method.Input().FullName() != want[0] || method.Output().FullName() != want[1] {
			t.Fatalf("A2aService.%s = %v, want %v", name, method, want)
		}
	}
	// Credentials must never appear on any A2aPeer response field.
	peer := file.Messages().ByName("A2aPeer")
	if peer.Fields().ByName("credential") != nil || peer.Fields().ByName("credential_ciphertext") != nil {
		t.Fatal("A2aPeer must never carry a raw or sealed credential")
	}

	// Inbound A2A v1.0 management surface (A2A-002): metadata never carries raw tokens.
	inboundFile := turingv1.File_turing_v1_inbound_a2a_proto
	inboundSvc := inboundFile.Services().ByName("InboundA2aService")
	for name, want := range map[protoreflect.Name][2]protoreflect.FullName{
		"CreateInboundA2aPeer":       {"turing.v1.CreateInboundA2aPeerRequest", "turing.v1.CreateInboundA2aPeerResponse"},
		"ListInboundA2aPeers":        {"turing.v1.ListInboundA2aPeersRequest", "turing.v1.ListInboundA2aPeersResponse"},
		"GetInboundA2aPeer":          {"turing.v1.GetInboundA2aPeerRequest", "turing.v1.InboundA2aPeer"},
		"UpdateInboundA2aPeerPolicy": {"turing.v1.UpdateInboundA2aPeerPolicyRequest", "turing.v1.InboundA2aPeer"},
		"RotateInboundA2aPeerToken":  {"turing.v1.RotateInboundA2aPeerTokenRequest", "turing.v1.RotateInboundA2aPeerTokenResponse"},
		"RevokeInboundA2aPeer":       {"turing.v1.RevokeInboundA2aPeerRequest", "turing.v1.InboundA2aPeer"},
		"DeleteInboundA2aPeer":       {"turing.v1.DeleteInboundA2aPeerRequest", "turing.v1.DeleteInboundA2aPeerResponse"},
	} {
		method := inboundSvc.Methods().ByName(name)
		if method == nil || method.Input().FullName() != want[0] || method.Output().FullName() != want[1] {
			t.Fatalf("InboundA2aService.%s = %v, want %v", name, method, want)
		}
	}
	inboundPeer := inboundFile.Messages().ByName("InboundA2aPeer")
	if inboundPeer.Fields().ByName("bearer_token") != nil || inboundPeer.Fields().ByName("token_hash") != nil {
		t.Fatal("InboundA2aPeer must never carry a raw or hashed bearer token")
	}
	mcpClient := turingv1.File_turing_v1_inbound_mcp_proto.Messages().ByName("InboundMcpClient")
	if mcpClient.Fields().ByName("bearer_token") != nil || mcpClient.Fields().ByName("token_hash") != nil || mcpClient.Fields().ByName("client_secret") != nil {
		t.Fatal("InboundMcpClient must never carry a raw token, hash, or OAuth client secret")
	}
}

// The owner's quiet switch (TUR-028a): a value and the revision a write must
// name, read and written by two public methods on the automation service; a
// write answers with the setting as it stands, and whether its revision was
// stale.
func TestUnattendedQuietProtoContract(t *testing.T) {
	file := turingv1.File_turing_v1_automations_proto
	service := file.Services().ByName("AutomationService")
	for name, want := range map[protoreflect.Name][2]protoreflect.FullName{
		"GetUnattendedQuiet": {"turing.v1.GetUnattendedQuietRequest", "turing.v1.UnattendedQuiet"},
		"SetUnattendedQuiet": {"turing.v1.SetUnattendedQuietRequest", "turing.v1.SetUnattendedQuietResponse"},
	} {
		method := service.Methods().ByName(name)
		if method == nil || method.Input().FullName() != want[0] || method.Output().FullName() != want[1] ||
			method.IsStreamingClient() || method.IsStreamingServer() {
			t.Fatalf("AutomationService.%s = %v, want unary %v", name, method, want)
		}
	}
	if turingv1.AutomationService_SetUnattendedQuiet_FullMethodName != "/turing.v1.AutomationService/SetUnattendedQuiet" {
		t.Fatalf("full method name = %q", turingv1.AutomationService_SetUnattendedQuiet_FullMethodName)
	}
	setting := file.Messages().ByName("UnattendedQuiet")
	assertProtoField(t, setting, "quiet", 1, protoreflect.BoolKind, false, "")
	assertProtoField(t, setting, "revision", 2, protoreflect.Int64Kind, false, "")
	assertProtoField(t, setting, "unavailable", 3, protoreflect.BoolKind, false, "")
	assertProtoFieldMembers(t, setting, map[protoreflect.Name]protoreflect.FieldNumber{"quiet": 1, "revision": 2, "unavailable": 3})
	assertProtoFieldMembers(t, file.Messages().ByName("GetUnattendedQuietRequest"), map[protoreflect.Name]protoreflect.FieldNumber{})
	request := file.Messages().ByName("SetUnattendedQuietRequest")
	assertProtoField(t, request, "quiet", 1, protoreflect.BoolKind, false, "")
	assertProtoField(t, request, "revision", 2, protoreflect.Int64Kind, false, "")
	assertProtoFieldMembers(t, request, map[protoreflect.Name]protoreflect.FieldNumber{"quiet": 1, "revision": 2})
	response := file.Messages().ByName("SetUnattendedQuietResponse")
	assertProtoField(t, response, "setting", 1, protoreflect.MessageKind, false, "turing.v1.UnattendedQuiet")
	assertProtoField(t, response, "stale", 2, protoreflect.BoolKind, false, "")
	assertProtoFieldMembers(t, response, map[protoreflect.Name]protoreflect.FieldNumber{"setting": 1, "stale": 2})
}

// The Needs-you queue: a closed stage table, one row shape carrying only ids,
// titles and closed codes, keyset paging through the shared page messages,
// and an occurrence-bound dismissal of one automation failure.
func TestAttentionProtoContract(t *testing.T) {
	file := turingv1.File_turing_v1_attention_proto
	for name, want := range map[protoreflect.Name][2]protoreflect.FullName{
		"ListAttention":    {"turing.v1.ListAttentionRequest", "turing.v1.ListAttentionResponse"},
		"DismissAttention": {"turing.v1.DismissAttentionRequest", "turing.v1.DismissAttentionResponse"},
	} {
		method := file.Services().ByName("AttentionService").Methods().ByName(name)
		if method == nil || method.Input().FullName() != want[0] || method.Output().FullName() != want[1] {
			t.Fatalf("AttentionService.%s = %v, want %v", name, method, want)
		}
	}
	if file.Services().ByName("AttentionService").Methods().Len() != 2 {
		t.Fatal("AttentionService has methods beyond ListAttention and DismissAttention")
	}
	for enumName, values := range map[protoreflect.Name]map[protoreflect.Name]protoreflect.EnumNumber{
		"AttentionStage": {
			"ATTENTION_STAGE_UNSPECIFIED": 0, "ATTENTION_STAGE_PERSON_APPROVAL": 1, "ATTENTION_STAGE_PERSON_CONSENT": 2,
			"ATTENTION_STAGE_PERSON_BLOCKED": 3, "ATTENTION_STAGE_PERSON_DELETION": 4, "ATTENTION_STAGE_PERSON_PROPOSAL": 5,
			"ATTENTION_STAGE_UNAVAILABLE": 6, "ATTENTION_STAGE_PERSON_INPUT": 7, "ATTENTION_STAGE_PERSON_REMINDER": 8,
		},
		"AttentionSourceKind": {
			"ATTENTION_SOURCE_KIND_UNSPECIFIED": 0, "ATTENTION_SOURCE_KIND_APPROVAL": 1, "ATTENTION_SOURCE_KIND_DELEGATION": 2,
			"ATTENTION_SOURCE_KIND_AUTOMATION": 3, "ATTENTION_SOURCE_KIND_DELETION": 4, "ATTENTION_SOURCE_KIND_WATCH": 5,
			"ATTENTION_SOURCE_KIND_PROPOSAL": 6, "ATTENTION_SOURCE_KIND_MCP_ELICITATION": 7, "ATTENTION_SOURCE_KIND_REMINDER": 8,
			"ATTENTION_SOURCE_KIND_TOOL_CANDIDATE": 9, "ATTENTION_SOURCE_KIND_SKILL_PROPOSAL": 10,
		},
	} {
		enum := file.Enums().ByName(enumName)
		if enum == nil || enum.Values().Len() != len(values) {
			t.Fatalf("%s = %v, want exactly %d values", enumName, enum, len(values))
		}
		for name, number := range values {
			if value := enum.Values().ByName(name); value == nil || value.Number() != number {
				t.Fatalf("%s.%s = %v, want %d", enumName, name, value, number)
			}
		}
	}
	row := file.Messages().ByName("AttentionRow")
	assertProtoField(t, row, "stage", 1, protoreflect.EnumKind, false, "")
	assertProtoField(t, row, "kind", 2, protoreflect.EnumKind, false, "")
	assertProtoField(t, row, "since", 3, protoreflect.MessageKind, false, "google.protobuf.Timestamp")
	stringFields := map[protoreflect.Name]protoreflect.FieldNumber{
		"session_id": 4, "session_title": 5, "approval_id": 6, "run_id": 7, "delegation_id": 8,
		"automation_id": 9, "automation_name": 10, "occurrence_key": 11, "cause": 12,
		"watch_id": 13, "watch_name": 14, "watch_thread_id": 15, "repository": 16, "event_kind": 18,
		"elicitation_id": 19, "operation_id": 20, "server_name": 21, "tool_name": 22,
		"reminder_id": 23, "reminder_title": 24, "reminder_delivery_status": 26,
		"tool_candidate_id": 27, "tool_candidate_name": 28, "tool_candidate_sha256": 29, "tool_candidate_runtime": 30,
		"skill_proposal_id": 31, "skill_id": 32, "skill_import_id": 33, "skill_proposal_kind": 34,
	}
	for name, number := range stringFields {
		assertProtoField(t, row, name, number, protoreflect.StringKind, false, "")
	}
	assertProtoField(t, row, "issue_number", 17, protoreflect.Int32Kind, false, "")
	assertProtoField(t, row, "reminder_due_at", 25, protoreflect.MessageKind, false, "google.protobuf.Timestamp")
	members := map[protoreflect.Name]protoreflect.FieldNumber{"stage": 1, "kind": 2, "since": 3, "issue_number": 17, "reminder_due_at": 25}
	for name, number := range stringFields {
		members[name] = number
	}
	assertProtoFieldMembers(t, row, members)
	assertProtoField(t, file.Messages().ByName("ListAttentionRequest"), "page", 1, protoreflect.MessageKind, false, "turing.v1.PageRequest")
	assertProtoFieldMembers(t, file.Messages().ByName("ListAttentionRequest"), map[protoreflect.Name]protoreflect.FieldNumber{"page": 1})
	response := file.Messages().ByName("ListAttentionResponse")
	assertProtoField(t, response, "rows", 1, protoreflect.MessageKind, true, "turing.v1.AttentionRow")
	assertProtoField(t, response, "page", 2, protoreflect.MessageKind, false, "turing.v1.PageResponse")
	assertProtoFieldMembers(t, response, map[protoreflect.Name]protoreflect.FieldNumber{"rows": 1, "page": 2})
	assertProtoFieldMembers(t, file.Messages().ByName("DismissAttentionRequest"), map[protoreflect.Name]protoreflect.FieldNumber{
		"automation_id": 1, "occurrence_key": 2,
	})
	assertProtoFieldMembers(t, file.Messages().ByName("DismissAttentionResponse"), map[protoreflect.Name]protoreflect.FieldNumber{})
}

// A worker names the engine serving each model, plus its canonical local engine
// identity and kind for multi-local-engine routing.
func TestModelCapabilityCarriesTheEngine(t *testing.T) {
	capability := turingv1.File_turing_v1_common_proto.Messages().ByName("ModelCapability")
	assertProtoField(t, capability, "engine", 4, protoreflect.StringKind, false, "")
	assertProtoField(t, capability, "supports_vision", 5, protoreflect.BoolKind, false, "")
	assertProtoField(t, capability, "capabilities", 6, protoreflect.MessageKind, false, "turing.v1.ProviderCapabilityRecord")
	assertProtoField(t, capability, "engine_id", 7, protoreflect.StringKind, false, "")
	assertProtoField(t, capability, "engine_kind", 8, protoreflect.EnumKind, false, "")
	assertProtoFieldMembers(t, capability, map[protoreflect.Name]protoreflect.FieldNumber{
		"provider": 1, "model": 2, "max_context_tokens": 3, "engine": 4, "supports_vision": 5, "capabilities": 6,
		"engine_id": 7, "engine_kind": 8,
	})

	common := turingv1.File_turing_v1_common_proto
	assertProtoEnumValues(t, common.Enums().ByName("LocalEngineKind"), map[protoreflect.Name]protoreflect.EnumNumber{
		"LOCAL_ENGINE_KIND_UNSPECIFIED":       0,
		"LOCAL_ENGINE_KIND_OLLAMA":            1,
		"LOCAL_ENGINE_KIND_DS4":               2,
		"LOCAL_ENGINE_KIND_OPENAI_COMPATIBLE": 3,
	})
	assertProtoFieldMembers(t, common.Messages().ByName("LocalEngineDescriptor"), map[protoreflect.Name]protoreflect.FieldNumber{
		"engine_id": 1, "kind": 2, "display_name": 3, "model": 4, "available": 5,
		"is_default": 6, "max_context_tokens": 7, "supports_vision": 8, "capabilities": 9,
	})
	sessions := turingv1.File_turing_v1_sessions_proto
	assertProtoFieldMembers(t, sessions.Messages().ByName("GetConfigResponse"), map[protoreflect.Name]protoreflect.FieldNumber{
		"providers": 1, "approvals_enabled": 2, "files_mcp_enabled": 3,
		"local_engines": 4, "default_local_engine_id": 5,
	})
	assertProtoFieldMembers(t, sessions.Messages().ByName("SessionLocalEngineResponse"), map[protoreflect.Name]protoreflect.FieldNumber{
		"local_engine_id": 1, "effective_local_engine_id": 2, "engine": 3,
	})
	chat := turingv1.File_turing_v1_chat_proto
	assertProtoField(t, chat.Messages().ByName("SendMessageRequest"), "local_engine_id", 17, protoreflect.StringKind, false, "")
	assertProtoField(t, chat.Messages().ByName("PrepareRemoteEgressRequest"), "local_engine_id", 16, protoreflect.StringKind, false, "")
	runtime := turingv1.File_turing_v1_runtime_proto
	assertProtoField(t, runtime.Messages().ByName("AgentJob"), "local_engine_id", 32, protoreflect.StringKind, false, "")
	assertProtoField(t, runtime.Messages().ByName("WorkerCapabilities"), "default_local_engine_id", 12, protoreflect.StringKind, false, "")
}

func TestMCPRegistryProtoContract(t *testing.T) {
	file := turingv1.File_turing_v1_mcp_proto
	server := file.Messages().ByName("McpServerDescriptor")
	assertProtoField(t, server, "server_id", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, server, "name", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, server, "transport", 3, protoreflect.StringKind, false, "")
	assertProtoField(t, server, "url", 4, protoreflect.StringKind, false, "")
	assertProtoField(t, server, "tier", 5, protoreflect.EnumKind, false, "")
	assertProtoField(t, server, "enabled", 6, protoreflect.BoolKind, false, "")
	assertProtoField(t, server, "liveness", 7, protoreflect.EnumKind, false, "")
	assertProtoField(t, server, "status_message", 8, protoreflect.StringKind, false, "")
	assertProtoField(t, server, "sandbox_confined", 9, protoreflect.BoolKind, false, "")
	assertProtoField(t, server, "tools", 10, protoreflect.MessageKind, true, "turing.v1.McpToolDescriptor")
	tool := file.Messages().ByName("McpToolDescriptor")
	assertProtoField(t, tool, "present", 5, protoreflect.BoolKind, false, "")

	listResp := file.Messages().ByName("ListMcpServersResponse")
	assertProtoField(t, listResp, "servers", 1, protoreflect.MessageKind, true, "turing.v1.McpServerDescriptor")
	assertProtoField(t, listResp, "unsupported", 2, protoreflect.MessageKind, true, "turing.v1.UnsupportedMcpServer")
	// registry_degraded/registry_degradation_reason are additive fields 3
	// and 4: an explicit, structured signal for a bounded/degraded
	// registry read (see repository.MCPRegistrySnapshot), replacing a
	// synthetic "_registry"-named Unsupported entry rather than
	// overloading that list with a non-per-entry systemic status.
	assertProtoField(t, listResp, "registry_degraded", 3, protoreflect.BoolKind, false, "")
	assertProtoField(t, listResp, "registry_degradation_reason", 4, protoreflect.StringKind, false, "")

	service := file.Services().ByName("McpRegistryService")
	for _, name := range []protoreflect.Name{
		"ListMcpServers",
		"SetMcpServerEnabled",
		"UpdateMcpToolPolicy",
		"UpdateToolPolicyByName",
		"ListPseudoServerTools",
		"DeleteMcpServer",
		"CallRegisteredMcpTool",
		"RegisterMcpServer",
		"ReimportMcpJson",
		"RotateMcpServerToken",
	} {
		if service == nil || service.Methods().ByName(name) == nil {
			t.Fatalf("McpRegistryService.%s is missing", name)
		}
	}
	if service.Methods().ByName("RegisterMcpServer").Input().FullName() != "turing.v1.RegisterMcpServerRequest" ||
		service.Methods().ByName("RegisterMcpServer").Output().FullName() != "turing.v1.McpServerDescriptor" {
		t.Fatal("McpRegistryService.RegisterMcpServer must accept RegisterMcpServerRequest and return McpServerDescriptor")
	}
	if service.Methods().ByName("ReimportMcpJson").Input().FullName() != "turing.v1.ReimportMcpJsonRequest" ||
		service.Methods().ByName("ReimportMcpJson").Output().FullName() != "turing.v1.ReimportMcpJsonResponse" {
		t.Fatal("McpRegistryService.ReimportMcpJson must accept ReimportMcpJsonRequest and return ReimportMcpJsonResponse")
	}
	if service.Methods().ByName("RotateMcpServerToken").Input().FullName() != "turing.v1.RotateMcpServerTokenRequest" ||
		service.Methods().ByName("RotateMcpServerToken").Output().FullName() != "turing.v1.McpServerDescriptor" {
		t.Fatal("McpRegistryService.RotateMcpServerToken must accept RotateMcpServerTokenRequest and return McpServerDescriptor")
	}
	command := turingv1.File_turing_v1_runtime_proto.Messages().ByName("RuntimeCommand")
	assertProtoField(t, command, "mcp_registry_changed", 7, protoreflect.MessageKind, false, "turing.v1.RuntimeMcpRegistryChanged")

	registerReq := file.Messages().ByName("RegisterMcpServerRequest")
	assertProtoField(t, registerReq, "name", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, registerReq, "url", 2, protoreflect.StringKind, false, "")
	// bearer_token stays at 3 and tier is appended at 4: the tier-less form
	// of this request shipped on main first, so moving bearer_token would
	// break every client already built against it on the wire.
	assertProtoField(t, registerReq, "bearer_token", 3, protoreflect.StringKind, false, "")
	assertProtoField(t, registerReq, "tier", 4, protoreflect.EnumKind, false, "")

	reimportReq := file.Messages().ByName("ReimportMcpJsonRequest")
	if reimportReq == nil {
		t.Fatal("ReimportMcpJsonRequest is missing")
	}
	if reimportReq.Fields().Len() != 0 {
		t.Fatal("ReimportMcpJsonRequest must remain empty")
	}

	reimportResp := file.Messages().ByName("ReimportMcpJsonResponse")
	assertProtoField(t, reimportResp, "imported", 1, protoreflect.StringKind, true, "")
	// unsupported keeps main's number 2 and skipped is appended at 3, for
	// the same wire-compatibility reason as RegisterMcpServerRequest above.
	assertProtoField(t, reimportResp, "unsupported", 2, protoreflect.MessageKind, true, "turing.v1.UnsupportedMcpServer")
	assertProtoField(t, reimportResp, "skipped", 3, protoreflect.StringKind, true, "")

	rotateReq := file.Messages().ByName("RotateMcpServerTokenRequest")
	assertProtoField(t, rotateReq, "server_id", 1, protoreflect.StringKind, false, "")
	assertProtoField(t, rotateReq, "bearer_token", 2, protoreflect.StringKind, false, "")

	// No MCP management response message may leak the bearer token or any
	// sealed/ciphertext form of it back to the client.
	forbiddenCredentialFields := []protoreflect.Name{"bearer_token", "sealed_token", "ciphertext", "token"}
	for _, respName := range []string{"McpServerDescriptor", "ReimportMcpJsonResponse"} {
		resp := file.Messages().ByName(protoreflect.Name(respName))
		if resp == nil {
			t.Fatalf("%s is missing", respName)
		}
		for _, forbidden := range forbiddenCredentialFields {
			if resp.Fields().ByName(forbidden) != nil {
				t.Fatalf("%s must not expose a %s field", respName, forbidden)
			}
		}
	}
}

// TestMCPRegistryAuditPayloadProtoContract pins the exact field numbers and
// kinds of the AuditPayload fields the MCP registry audit projection reads.
// These are additive fields 26-35 appended after the existing 25 (see
// TestRemoteEgressProtoContract for 22-25): server_name (3) and tool_name (2)
// are deliberately reused rather than duplicated, so only the ten new,
// MCP-specific fields are asserted here. A wrong number/kind here would let
// the wire contract silently drift out from under audit/service.go's
// applyAuditActionPolicy, which reads these fields by exact name.
func TestMCPRegistryAuditPayloadProtoContract(t *testing.T) {
	auditPayload := turingv1.File_turing_v1_audit_proto.Messages().ByName("AuditPayload")
	assertProtoField(t, auditPayload, "mcp_server_tier", 26, protoreflect.StringKind, false, "")
	assertProtoField(t, auditPayload, "mcp_server_url", 27, protoreflect.StringKind, false, "")
	assertProtoField(t, auditPayload, "adopted", 28, protoreflect.BoolKind, false, "")
	assertProtoField(t, auditPayload, "token_configured", 29, protoreflect.BoolKind, false, "")
	assertProtoField(t, auditPayload, "remote_discovery_attempted", 30, protoreflect.BoolKind, false, "")
	assertProtoField(t, auditPayload, "discovery_succeeded", 31, protoreflect.BoolKind, false, "")
	assertProtoField(t, auditPayload, "imported_servers", 32, protoreflect.Int64Kind, false, "")
	assertProtoField(t, auditPayload, "skipped_servers", 33, protoreflect.Int64Kind, false, "")
	assertProtoField(t, auditPayload, "refused_servers", 34, protoreflect.Int64Kind, false, "")
	assertProtoField(t, auditPayload, "tool_policy", 35, protoreflect.StringKind, false, "")

	// None of the ten new fields may collide with (or replace) the reused
	// server_name/tool_name fields at their existing numbers.
	assertProtoField(t, auditPayload, "tool_name", 2, protoreflect.StringKind, false, "")
	assertProtoField(t, auditPayload, "server_name", 3, protoreflect.StringKind, false, "")
}

func TestExternalAgentProvidersAndBudgetsProtoContract(t *testing.T) {
	agents := turingv1.File_turing_v1_agents_proto
	assertProtoEnumValues(t, agents.Enums().ByName("ExternalAgentWireProtocol"), map[protoreflect.Name]protoreflect.EnumNumber{
		"EXTERNAL_AGENT_WIRE_PROTOCOL_UNSPECIFIED":             0,
		"EXTERNAL_AGENT_WIRE_PROTOCOL_AUTO":                    1,
		"EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_CHAT_COMPLETIONS": 2,
		"EXTERNAL_AGENT_WIRE_PROTOCOL_OPENAI_RESPONSES":        3,
		"EXTERNAL_AGENT_WIRE_PROTOCOL_ANTHROPIC_MESSAGES":      4,
		"EXTERNAL_AGENT_WIRE_PROTOCOL_GOOGLE_GEMINI":           5,
	})

	agent := agents.Messages().ByName("ExternalAgent")
	assertProtoField(t, agent, "wire_protocol", 10, protoreflect.EnumKind, false, "")
	assertProtoField(t, agent, "context_window_tokens", 11, protoreflect.Int32Kind, false, "")
	assertProtoField(t, agent, "max_output_tokens", 12, protoreflect.Int32Kind, false, "")

	createReq := agents.Messages().ByName("CreateExternalAgentRequest")
	assertProtoField(t, createReq, "wire_protocol", 6, protoreflect.EnumKind, false, "")
	assertProtoField(t, createReq, "context_window_tokens", 7, protoreflect.Int32Kind, false, "")
	assertProtoField(t, createReq, "max_output_tokens", 8, protoreflect.Int32Kind, false, "")

	updateReq := agents.Messages().ByName("UpdateExternalAgentRequest")
	assertProtoField(t, updateReq, "wire_protocol", 7, protoreflect.EnumKind, false, "")
	assertProtoField(t, updateReq, "context_window_tokens", 8, protoreflect.Int32Kind, false, "")
	assertProtoField(t, updateReq, "max_output_tokens", 9, protoreflect.Int32Kind, false, "")

	externalTarget := turingv1.File_turing_v1_runtime_proto.Messages().ByName("ExternalAgentTarget")
	assertProtoField(t, externalTarget, "provider", 5, protoreflect.EnumKind, false, "")
	assertProtoField(t, externalTarget, "wire_protocol", 6, protoreflect.EnumKind, false, "")
	assertProtoField(t, externalTarget, "context_window_tokens", 7, protoreflect.Int32Kind, false, "")
	assertProtoField(t, externalTarget, "max_output_tokens", 8, protoreflect.Int32Kind, false, "")
	assertProtoField(t, externalTarget, "supports_vision", 9, protoreflect.BoolKind, false, "")
	assertProtoField(t, externalTarget, "capabilities", 10, protoreflect.MessageKind, false, "turing.v1.ProviderCapabilityRecord")
	assertProtoFieldMembers(t, externalTarget, map[protoreflect.Name]protoreflect.FieldNumber{
		"display_name": 1, "base_url": 2, "credential_ref": 3, "agent_id": 4,
		"provider": 5, "wire_protocol": 6, "context_window_tokens": 7, "max_output_tokens": 8,
		"supports_vision": 9, "capabilities": 10,
	})

	tokenUsage := turingv1.File_turing_v1_runtime_proto.Messages().ByName("RunTokenUsage")
	assertProtoField(t, tokenUsage, "cache_read_tokens", 3, protoreflect.Int64Kind, false, "")
	assertProtoField(t, tokenUsage, "cache_creation_tokens", 4, protoreflect.Int64Kind, false, "")
	assertProtoFieldMembers(t, tokenUsage, map[protoreflect.Name]protoreflect.FieldNumber{
		"input_tokens": 1, "output_tokens": 2, "cache_read_tokens": 3, "cache_creation_tokens": 4,
	})
}

func assertProtoField(t *testing.T, message protoreflect.MessageDescriptor, name protoreflect.Name, number protoreflect.FieldNumber, kind protoreflect.Kind, repeated bool, messageType protoreflect.FullName) {
	t.Helper()
	if message == nil {
		t.Fatal("message descriptor is missing")
	}

	field := message.Fields().ByName(name)
	if field == nil {
		t.Fatalf("%s.%s is missing", message.Name(), name)
	}
	if field.Number() != number || field.Kind() != kind || field.Cardinality() == protoreflect.Repeated != repeated {
		t.Fatalf("%s.%s descriptor = number %d kind %s cardinality %s", message.Name(), name, field.Number(), field.Kind(), field.Cardinality())
	}
	if messageType != "" && field.Message().FullName() != messageType {
		t.Fatalf("%s.%s message type = %q, want %q", message.Name(), name, field.Message().FullName(), messageType)
	}
}

func assertProtoOneofMember(t *testing.T, message protoreflect.MessageDescriptor, name protoreflect.Name, oneof protoreflect.Name) {
	t.Helper()
	if message == nil {
		t.Fatal("message descriptor is missing")
	}

	field := message.Fields().ByName(name)
	if field == nil {
		t.Fatalf("%s.%s is missing", message.Name(), name)
	}
	containing := field.ContainingOneof()
	if containing == nil {
		t.Fatalf("%s.%s is not in a oneof, want oneof %s", message.Name(), name, oneof)
	}
	if containing.IsSynthetic() {
		t.Fatalf("%s.%s is in synthetic oneof %s, want declared oneof %s", message.Name(), name, containing.Name(), oneof)
	}
	if containing.Name() != oneof {
		t.Fatalf("%s.%s is in oneof %s, want %s", message.Name(), name, containing.Name(), oneof)
	}
}

func assertProtoEnumValues(t *testing.T, enum protoreflect.EnumDescriptor, want map[protoreflect.Name]protoreflect.EnumNumber) {
	t.Helper()
	if enum == nil {
		t.Fatal("enum descriptor is missing")
	}
	if enum.Values().Len() != len(want) {
		t.Fatalf("%s has %d values, want %d", enum.Name(), enum.Values().Len(), len(want))
	}
	for name, number := range want {
		value := enum.Values().ByName(name)
		if value == nil || value.Number() != number {
			t.Fatalf("%s.%s = %v, want %d", enum.Name(), name, value, number)
		}
	}
}

func assertProtoFieldMembers(t *testing.T, message protoreflect.MessageDescriptor, want map[protoreflect.Name]protoreflect.FieldNumber) {
	t.Helper()
	if message == nil {
		t.Fatal("message descriptor is missing")
	}
	if message.Fields().Len() != len(want) {
		t.Fatalf("%s has %d fields, want %d", message.Name(), message.Fields().Len(), len(want))
	}
	for name, number := range want {
		field := message.Fields().ByName(name)
		if field == nil || field.Number() != number {
			t.Fatalf("%s.%s = %v, want field %d", message.Name(), name, field, number)
		}
	}
}

func TestAgentHarnessesProtoContract(t *testing.T) {
	harnesses := turingv1.File_turing_v1_harnesses_proto
	assertProtoEnumValues(t, harnesses.Enums().ByName("AgentHarnessVendor"), map[protoreflect.Name]protoreflect.EnumNumber{
		"AGENT_HARNESS_VENDOR_UNSPECIFIED": 0,
		"AGENT_HARNESS_VENDOR_CLAUDE":      1,
		"AGENT_HARNESS_VENDOR_CODEX":       2,
		"AGENT_HARNESS_VENDOR_COPILOT":     3,
		"AGENT_HARNESS_VENDOR_ANTIGRAVITY": 4,
		"AGENT_HARNESS_VENDOR_ACP_CUSTOM":  5,
	})
	assertProtoEnumValues(t, harnesses.Enums().ByName("AgentHarnessTransport"), map[protoreflect.Name]protoreflect.EnumNumber{
		"AGENT_HARNESS_TRANSPORT_UNSPECIFIED": 0,
		"AGENT_HARNESS_TRANSPORT_ACP_STDIO":   1,
		"AGENT_HARNESS_TRANSPORT_CLI_EXEC":    2,
		"AGENT_HARNESS_TRANSPORT_HTTP_ACP":    3,
	})
	assertProtoEnumValues(t, harnesses.Enums().ByName("AgentHarnessGovernanceMode"), map[protoreflect.Name]protoreflect.EnumNumber{
		"AGENT_HARNESS_GOVERNANCE_MODE_UNSPECIFIED":               0,
		"AGENT_HARNESS_GOVERNANCE_MODE_TURING_MCP_ONLY":           1,
		"AGENT_HARNESS_GOVERNANCE_MODE_HARNESS_MANAGED_DISCLOSED": 2,
	})

	harnessMsg := harnesses.Messages().ByName("AgentHarness")
	assertProtoFieldMembers(t, harnessMsg, map[protoreflect.Name]protoreflect.FieldNumber{
		"harness_id": 1, "display_name": 2, "vendor": 3, "transport": 4, "profile_id": 5,
		"model_override": 6, "governance_mode": 7, "turing_mcp_bridge_enabled": 8,
		"ephemeral_session_mode": 9, "enabled": 10, "profile_available": 11,
		"created_at": 12, "updated_at": 13,
	})

	profileMsg := harnesses.Messages().ByName("AdvertisedHarnessProfile")
	assertProtoFieldMembers(t, profileMsg, map[protoreflect.Name]protoreflect.FieldNumber{
		"profile_id": 1, "vendor": 2, "transport": 3, "display_name": 4,
		"default_model": 5, "supports_turing_mcp_only": 6, "endpoint_host": 7,
		"supports_mcp_bridge": 8,
	})

	svc := harnesses.Services().ByName("AgentHarnessService")
	if svc == nil {
		t.Fatal("AgentHarnessService is missing")
	}
	for name, want := range map[protoreflect.Name][2]protoreflect.FullName{
		"CreateAgentHarness":           {"turing.v1.CreateAgentHarnessRequest", "turing.v1.AgentHarness"},
		"UpdateAgentHarness":           {"turing.v1.UpdateAgentHarnessRequest", "turing.v1.AgentHarness"},
		"DeleteAgentHarness":           {"turing.v1.DeleteAgentHarnessRequest", "turing.v1.DeleteAgentHarnessResponse"},
		"ListAgentHarnesses":           {"turing.v1.ListAgentHarnessesRequest", "turing.v1.ListAgentHarnessesResponse"},
		"ListAvailableHarnessProfiles": {"turing.v1.ListAvailableHarnessProfilesRequest", "turing.v1.ListAvailableHarnessProfilesResponse"},
		"GetSessionAgentHarness":       {"turing.v1.GetSessionAgentHarnessRequest", "turing.v1.SessionAgentHarnessResponse"},
		"SetSessionAgentHarness":       {"turing.v1.SetSessionAgentHarnessRequest", "turing.v1.SessionAgentHarnessResponse"},
		"ClearSessionAgentHarness":     {"turing.v1.ClearSessionAgentHarnessRequest", "turing.v1.SessionAgentHarnessResponse"},
	} {
		method := svc.Methods().ByName(name)
		if method == nil || method.Input().FullName() != want[0] || method.Output().FullName() != want[1] {
			t.Fatalf("AgentHarnessService.%s = %v, want %v", name, method, want)
		}
	}

	common := turingv1.File_turing_v1_common_proto
	if common.Enums().ByName("RoutingRequirementKind").Values().ByName("ROUTING_REQUIREMENT_KIND_AGENT_HARNESS") == nil {
		t.Fatal("RoutingRequirementKind is missing ROUTING_REQUIREMENT_KIND_AGENT_HARNESS")
	}
	disclosure := common.Messages().ByName("RemoteEgressDisclosure")
	assertProtoField(t, disclosure, "agent_harness_id", 20, protoreflect.StringKind, false, "")
	assertProtoField(t, disclosure, "agent_harness_vendor", 21, protoreflect.StringKind, false, "")
	assertProtoField(t, disclosure, "agent_harness_profile_id", 22, protoreflect.StringKind, false, "")
	assertProtoField(t, disclosure, "agent_harness_governance_mode", 23, protoreflect.StringKind, false, "")
	assertProtoField(t, disclosure, "agent_harness_ephemeral_session", 24, protoreflect.BoolKind, false, "")
	assertProtoField(t, disclosure, "agent_harness_mcp_bridge_enabled", 25, protoreflect.BoolKind, false, "")
	assertProtoField(t, disclosure, "agent_harness_transport", 26, protoreflect.StringKind, false, "")

	decision := common.Messages().ByName("RunEgressDecision")
	assertProtoField(t, decision, "agent_harness_id", 27, protoreflect.StringKind, false, "")
	assertProtoField(t, decision, "agent_harness_vendor", 28, protoreflect.StringKind, false, "")
	assertProtoField(t, decision, "agent_harness_profile_id", 29, protoreflect.StringKind, false, "")
	assertProtoField(t, decision, "agent_harness_governance_mode", 30, protoreflect.StringKind, false, "")
	assertProtoField(t, decision, "agent_harness_ephemeral_session", 31, protoreflect.BoolKind, false, "")
	assertProtoField(t, decision, "agent_harness_mcp_bridge_enabled", 32, protoreflect.BoolKind, false, "")
	assertProtoField(t, decision, "agent_harness_transport", 33, protoreflect.StringKind, false, "")

	runtime := turingv1.File_turing_v1_runtime_proto
	assertProtoField(t, runtime.Messages().ByName("AgentJob"), "agent_harness", 33, protoreflect.MessageKind, false, "turing.v1.AgentHarnessTarget")
	assertProtoFieldMembers(t, runtime.Messages().ByName("AgentHarnessTarget"), map[protoreflect.Name]protoreflect.FieldNumber{
		"harness_id": 1, "display_name": 2, "vendor": 3, "transport": 4, "profile_id": 5,
		"model_override": 6, "governance_mode": 7, "turing_mcp_bridge_enabled": 8, "ephemeral_session_mode": 9,
	})
	caps := runtime.Messages().ByName("WorkerCapabilities")
	assertProtoField(t, caps, "advertised_harness_profiles", 13, protoreflect.MessageKind, true, "turing.v1.AdvertisedHarnessProfile")
	assertProtoField(t, caps, "supports_agent_harnesses", 14, protoreflect.BoolKind, false, "")
}

func TestDynamicFieldsUseStructNotRawJsonStrings(t *testing.T) {
	root := filepath.Join("..", "..", "proto", "turing", "v1")
	files, err := filepath.Glob(filepath.Join(root, "*.proto"))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		if strings.Contains(text, "bytes raw_json") || strings.Contains(text, "string raw_json") {
			t.Fatalf("%s uses raw_json instead of google.protobuf.Struct", filepath.Base(file))
		}
	}
}
