package agent

import (
	"context"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

type stubNamedLocalProvider struct {
	reply string
	calls int
}

func (p *stubNamedLocalProvider) ID() string                                         { return backendegress.LocalProvider }
func (p *stubNamedLocalProvider) ContextWindowTokens() int                           { return 8192 }
func (p *stubNamedLocalProvider) MaxOutputTokens() int                               { return 512 }
func (p *stubNamedLocalProvider) EstimateRequestTokens(llm.ChatRequest) (int, error) { return 32, nil }
func (p *stubNamedLocalProvider) StreamChat(_ context.Context, _ llm.ChatRequest) (<-chan llm.StreamEvent, error) {
	p.calls++
	ch := make(chan llm.StreamEvent, 2)
	ch <- llm.StreamEvent{Type: "delta", Text: p.reply}
	ch <- llm.StreamEvent{Type: "completed"}
	close(ch)
	return ch, nil
}

type emptyMessagesClient struct{}

func (emptyMessagesClient) FetchMessages(context.Context, string, string) ([]llm.ChatMessage, error) {
	return nil, nil
}

func TestGeneralAssistantRoutesLocalJobsByLocalEngineID(t *testing.T) {
	ollamaProv := &stubNamedLocalProvider{reply: "from-ollama"}
	ds4Prov := &stubNamedLocalProvider{reply: "from-ds4"}

	assistant := NewGeneralAssistant(
		map[turingv1.ModelProvider]llm.Provider{turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA: ollamaProv},
		emptyMessagesClient{},
		nil,
	)
	assistant.SetLocalProviders("ollama", map[string]llm.Provider{
		"ollama": ollamaProv,
		"ds4":    ds4Prov,
	})

	runJob := func(engineID, model string) (completed string, failedCode string, origin turingv1.FailureOrigin) {
		t.Helper()
		err := assistant.Execute(context.Background(), &turingv1.AgentJob{
			JobId:              "job-1",
			RunId:              "run-1",
			SessionId:          "sess-1",
			UserMessageId:      "u-1",
			AssistantMessageId: "a-1",
			AgentId:            turingv1.AgentId_AGENT_ID_GENERAL_ASSISTANT,
			ModelProvider:      turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
			LocalEngineId:      engineID,
			Model:              model,
			UserText:           "hello",
		}, func(update *turingv1.RuntimeUpdate) error {
			if c := update.GetRunCompleted(); c != nil {
				completed = c.GetContent()
			}
			if f := update.GetRunFailed(); f != nil {
				failedCode = f.GetCode()
				origin = f.GetFailureOrigin()
			}
			return nil
		})
		if err != nil {
			t.Fatalf("Execute(%q) returned error: %v", engineID, err)
		}
		return completed, failedCode, origin
	}

	// Empty local_engine_id uses default ("ollama").
	if got, failCode, _ := runJob("", "qwen2.5:7b"); got != "from-ollama" || failCode != "" {
		t.Fatalf("default engine: completed=%q fail=%q, want from-ollama", got, failCode)
	}
	// Explicit "ds4" routes to ds4Prov with zero egress consent required.
	if got, failCode, _ := runJob("ds4", "deepseek-chat"); got != "from-ds4" || failCode != "" {
		t.Fatalf("ds4 engine: completed=%q fail=%q, want from-ds4", got, failCode)
	}
	// Unknown local_engine_id fails closed without falling back to default.
	beforeOllama, beforeDS4 := ollamaProv.calls, ds4Prov.calls
	if got, failCode, origin := runJob("unknown-local", "model-x"); got != "" ||
		failCode != "model_provider_unavailable" ||
		origin != turingv1.FailureOrigin_FAILURE_ORIGIN_PROVIDER_CONFIGURATION {
		t.Fatalf("unknown engine: completed=%q fail=%q origin=%v", got, failCode, origin)
	}
	if ollamaProv.calls != beforeOllama || ds4Prov.calls != beforeDS4 {
		t.Fatalf("unknown local_engine_id unexpectedly invoked a local provider")
	}

	// MEM-014 local summary provider resolves to the job's local_engine_id and model.
	sumProv, sumModel := assistant.resolveLocalSummaryProvider(&turingv1.AgentJob{
		ModelProvider: turingv1.ModelProvider_MODEL_PROVIDER_OLLAMA,
		LocalEngineId: "ds4",
		Model:         "deepseek-chat",
	})
	if sumProv != ds4Prov || sumModel != "deepseek-chat" {
		t.Fatalf("resolveLocalSummaryProvider(ds4) = (%v, %q), want (ds4Prov, deepseek-chat)", sumProv, sumModel)
	}
}
