package repository

import "testing"

func TestEnqueueFingerprintChangesWithRemoteMCPDestination(t *testing.T) {
	input := EnqueueUserMessageInput{
		SessionID: "session", Content: "hello", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "local", IdempotencyKey: "same-key",
		EgressDecision: &PendingEgressDecision{
			Version: RunEgressDecisionVersion, Provider: "ollama", Model: "local",
			RequestDigest: "digest", DataCategories: []string{"EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS"},
			SelectedTools: []string{"vendor/vendor.lookup"},
			RemoteMCPServers: []RemoteMCPServerEgress{{
				ServerName: "vendor", Endpoint: "https://one.example/mcp", EndpointHost: "one.example",
			}},
		},
	}
	first, err := EnqueueRequestFingerprint(input)
	if err != nil {
		t.Fatal(err)
	}
	input.EgressDecision.RemoteMCPServers[0] = RemoteMCPServerEgress{
		ServerName: "vendor", Endpoint: "https://two.example/mcp", EndpointHost: "two.example",
	}
	second, err := EnqueueRequestFingerprint(input)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("remote MCP destination did not affect idempotency fingerprint")
	}
}

func TestEnqueueFingerprintChangesWithIntegrationConnectionSet(t *testing.T) {
	input := EnqueueUserMessageInput{SessionID: "session", Content: "hello", AgentID: "general_assistant", ModelProvider: "ollama", Model: "local", IdempotencyKey: "same-key", EgressDecision: &PendingEgressDecision{Version: RunEgressDecisionVersion, Provider: "ollama", Model: "local", RequestDigest: "digest", DataCategories: []string{"EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS", "EGRESS_DATA_CATEGORY_TOOL_RESULTS"}, SelectedTools: []string{"integrations/github.list_issues"}, IntegrationEndpoints: []IntegrationEndpointEgress{{Endpoint: GitHubIntegrationEndpoint, EndpointHost: GitHubIntegrationEndpointHost, ConnectionID: "conn_a", DisplayName: "A", Tools: []string{"github.list_issues"}}}}}
	first, err := EnqueueRequestFingerprint(input)
	if err != nil {
		t.Fatal(err)
	}
	input.EgressDecision.IntegrationEndpoints[0].ConnectionID = "conn_b"
	second, err := EnqueueRequestFingerprint(input)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("integration connection set did not affect idempotency fingerprint")
	}
}

func TestEnqueueFingerprintChangesWithA2APeerDestination(t *testing.T) {
	input := EnqueueUserMessageInput{
		SessionID: "session", Content: "hello", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "local", IdempotencyKey: "same-key",
		EgressDecision: &PendingEgressDecision{
			Version: RunEgressDecisionVersion, Provider: "ollama", Model: "local",
			RequestDigest:  "digest",
			DataCategories: []string{"EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS", "EGRESS_DATA_CATEGORY_TOOL_RESULTS"},
			SelectedTools:  []string{"a2a/a2a.weather"},
			A2APeers: []A2APeerEgress{{
				PeerID: "a2a_1", PeerName: "weather", DisplayName: "Weather",
				Endpoint: "https://one.example/v1", EndpointHost: "one.example", ToolName: "a2a.weather",
			}},
		},
	}
	first, err := EnqueueRequestFingerprint(input)
	if err != nil {
		t.Fatal(err)
	}
	input.EgressDecision.A2APeers[0].Endpoint = "https://two.example/v1"
	input.EgressDecision.A2APeers[0].EndpointHost = "two.example"
	second, err := EnqueueRequestFingerprint(input)
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("A2A peer destination did not affect idempotency fingerprint")
	}
}

// The local fingerprint version guards idempotency replay: a request accepted
// under the old canonical shape must not silently satisfy a request composed
// under the new one. The literals are real fingerprints this exact input
// produced at versions 5, 6 (memory), and 7 (A2A peers), so the test fails if
// the version is reverted, left behind, or moved past the value this change
// assumes.
func TestEnqueueFingerprintVersionMovedForMemorySnapshot(t *testing.T) {
	const (
		preMemoryBumpFingerprint  = "afbd1ccaad482e75dbc4bbf7bfecfd7319208b16d48581248220368e17ce009d"
		postMemoryBumpFingerprint = "e8afcf90ae33103f26616639cff263dae3948cb6eb9aac1655c669449edc0aa5"
		postA2ABumpFingerprint    = "4f7b9d3cf79b4fe1beced81bdae7ac94b56c78938677e57a0a6c40e472ab1198"
	)
	input := EnqueueUserMessageInput{
		SessionID: "session", Content: "hello", AgentID: "general_assistant",
		ModelProvider: "ollama", Model: "local", IdempotencyKey: "same-key",
		EgressDecision: &PendingEgressDecision{
			Version: 2, Provider: "ollama", Model: "local", RequestDigest: "digest",
			DataCategories: []string{"EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS"},
			SelectedTools:  []string{"vendor/vendor.lookup"},
		},
	}
	got, err := EnqueueRequestFingerprint(input)
	if err != nil {
		t.Fatal(err)
	}
	if got == preMemoryBumpFingerprint || got == postMemoryBumpFingerprint {
		t.Fatalf("enqueue fingerprint %s still matches an earlier canonical shape", got)
	}
	if got != postA2ABumpFingerprint {
		t.Fatalf("enqueue fingerprint = %s, want the post-A2A-bump %s", got, postA2ABumpFingerprint)
	}
}
