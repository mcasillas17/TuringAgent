package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/agent-runtime-go/internal/llm"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/servicecmd"
)

// How a fake engine answers a chat request. The no-tools request is step 3's
// and the request with a tool is step 4's, so each is set apart.
const (
	modeText      = "text"
	modeReasoning = "reasoning"
	modeError     = "error"
	modeHang      = "hang"
	modeStall     = "stall"
	modeCall      = "call"
	modeWrongName = "wrong-name"
	// Two calls to the probe's tool: the first without arguments, the second
	// with the arguments the probe asked for.
	modeTwoCalls = "two-calls"
	// An engine that echoes the request's Authorization header back, in an
	// error's message or as the name of the tool it calls.
	modeEchoError = "echo-error"
	modeEchoName  = "echo-name"
)

// echoed is where an echoing engine puts the Authorization header it got.
const echoed = "ECHO_AUTHORIZATION"

const (
	ollamaModel = "qwen2.5:7b"
	openAIModel = "deepseek-chat"
)

var stepLines = []string{
	"1/4 reachable: ok\n",
	"2/4 model present: ok\n",
	"3/4 streaming: ok\n",
	"4/4 tool calling: ok\n",
}

var allFourSteps = strings.Join(stepLines, "") + "the engine is usable for Turing\n"

type fakeRequest struct {
	Method        string
	Path          string
	Authorization string
	Body          []byte
}

// fakeEngine speaks the wire format of an Ollama server or an
// OpenAI-compatible one, modelled on the provider tests in internal/llm.
type fakeEngine struct {
	t      *testing.T
	engine string
	model  string

	models     []string
	listBody   string
	listStatus int
	hangList   bool
	requireKey string
	stream     string
	tool       string

	server *httptest.Server
	done   chan struct{}

	mu       sync.Mutex
	requests []fakeRequest
}

func newFakeEngine(t *testing.T, engine string, models ...string) *fakeEngine {
	t.Helper()
	f := &fakeEngine{t: t, engine: engine, model: ollamaModel, stream: modeText, tool: modeCall, done: make(chan struct{})}
	if engine == llm.LocalEngineOpenAI {
		f.model = openAIModel
	}
	f.models = models
	if len(models) == 0 {
		f.models = []string{f.model}
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.server.Close)
	// Runs before server.Close, so a handler blocked on a hang is released.
	t.Cleanup(func() { close(f.done) })
	return f
}

func (f *fakeEngine) url() string {
	if f.engine == llm.LocalEngineOpenAI {
		return f.server.URL + "/v1"
	}
	return f.server.URL
}

func (f *fakeEngine) paths() (version, listing, chat string) {
	if f.engine == llm.LocalEngineOpenAI {
		return "", "/v1/models", "/v1/chat/completions"
	}
	return "/api/version", "/api/tags", "/api/chat"
}

func (f *fakeEngine) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.requests = append(f.requests, fakeRequest{
		Method: r.Method, Path: r.URL.Path, Authorization: r.Header.Get("Authorization"), Body: body,
	})
	f.mu.Unlock()
	if f.requireKey != "" && r.Header.Get("Authorization") != "Bearer "+f.requireKey {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	version, listing, chat := f.paths()
	switch r.URL.Path {
	case version:
		if f.hangList {
			f.block(r)
			return
		}
		_, _ = io.WriteString(w, `{"version":"0.5.7"}`)
	case listing:
		if f.hangList {
			f.block(r)
			return
		}
		f.list(w)
	case chat:
		f.chat(w, r, body)
	default:
		http.NotFound(w, r)
	}
}

func (f *fakeEngine) block(r *http.Request) {
	select {
	case <-r.Context().Done():
	case <-f.done:
	}
}

func (f *fakeEngine) list(w http.ResponseWriter) {
	if f.listStatus != 0 {
		http.Error(w, "list failed", f.listStatus)
		return
	}
	if f.listBody != "" {
		_, _ = io.WriteString(w, f.listBody)
		return
	}
	entries := make([]map[string]string, 0, len(f.models))
	for _, name := range f.models {
		if f.engine == llm.LocalEngineOpenAI {
			entries = append(entries, map[string]string{"id": name, "object": "model"})
		} else {
			entries = append(entries, map[string]string{"name": name})
		}
	}
	key := "models"
	if f.engine == llm.LocalEngineOpenAI {
		key = "data"
	}
	_ = json.NewEncoder(w).Encode(map[string]any{key: entries})
}

func (f *fakeEngine) chat(w http.ResponseWriter, r *http.Request, body []byte) {
	var request map[string]any
	if err := json.Unmarshal(body, &request); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	mode := f.stream
	if request["tools"] != nil {
		mode = f.tool
	}
	if mode == modeHang {
		f.block(r)
		return
	}
	chunks := f.chunks(mode)
	for i := range chunks {
		chunks[i] = strings.ReplaceAll(chunks[i], echoed, r.Header.Get("Authorization"))
	}
	if mode == modeStall {
		chunks = chunks[:1]
	}
	flusher, _ := w.(http.Flusher)
	for _, chunk := range chunks {
		_, _ = io.WriteString(w, chunk)
		if flusher != nil {
			flusher.Flush()
		}
	}
	if mode == modeStall {
		f.block(r)
	}
}

func (f *fakeEngine) chunks(mode string) []string {
	if f.engine == llm.LocalEngineOpenAI {
		return openAIChunks(mode)
	}
	return ollamaChunks(mode)
}

func ollamaChunks(mode string) []string {
	const done = `{"done":true,"done_reason":"stop"}` + "\n"
	switch mode {
	case modeReasoning:
		return []string{`{"message":{"role":"assistant","content":"","thinking":"let me think"},"done":false}` + "\n", done}
	case modeError:
		return []string{`{"error":"the model failed to load"}` + "\n"}
	case modeCall, modeWrongName:
		name := "turing_engine_check"
		if mode == modeWrongName {
			name = "get_weather"
		}
		return []string{fmt.Sprintf(`{"message":{"role":"assistant","content":"","tool_calls":[{"function":{"name":%q,"arguments":{"status":"ok"}}}]},"done":true,"done_reason":"stop"}`+"\n", name)}
	case modeTwoCalls:
		return []string{`{"message":{"role":"assistant","content":"","tool_calls":[{"function":{"name":"turing_engine_check"}},{"function":{"name":"turing_engine_check","arguments":{"status":"ok"}}}]},"done":true,"done_reason":"stop"}` + "\n"}
	default:
		return []string{
			`{"message":{"role":"assistant","content":"rea"},"done":false}` + "\n",
			`{"message":{"role":"assistant","content":"dy"},"done":false}` + "\n",
			done,
		}
	}
}

func openAIChunks(mode string) []string {
	sse := func(data string) string { return "data: " + data + "\n\n" }
	const finish = `{"choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`
	const done = "data: [DONE]\n\n"
	switch mode {
	case modeReasoning:
		return []string{sse(`{"choices":[{"index":0,"delta":{"role":"assistant","reasoning_content":"let me think"}}]}`), sse(finish), done}
	case modeError:
		return []string{sse(`{"error":{"message":"the model failed to load","type":"server_error","code":"engine_failure"}}`)}
	case modeEchoError:
		return []string{sse(`{"error":{"message":"refused the request with ` + echoed + `","type":"server_error","code":"engine_failure"}}`)}
	case modeCall, modeWrongName, modeEchoName:
		name := "turing_engine_check"
		switch mode {
		case modeWrongName:
			name = "get_weather"
		case modeEchoName:
			name = echoed
		}
		return []string{
			sse(fmt.Sprintf(`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_0","type":"function","function":{"name":%q,"arguments":""}}]}}]}`, name)),
			sse(`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"function":{"arguments":"{\"status\":\"ok\"}"}}]}}]}`),
			sse(`{"choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`),
			done,
		}
	case modeTwoCalls:
		return []string{
			sse(`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":0,"id":"call_0","type":"function","function":{"name":"turing_engine_check","arguments":""}}]}}]}`),
			sse(`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":1,"id":"call_1","type":"function","function":{"name":"turing_engine_check","arguments":""}}]}}]}`),
			sse(`{"choices":[{"index":0,"delta":{"tool_calls":[{"index":1,"function":{"arguments":"{\"status\":\"ok\"}"}}]}}]}`),
			sse(`{"choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`),
			done,
		}
	default:
		return []string{
			sse(`{"choices":[{"index":0,"delta":{"role":"assistant","content":"rea"}}]}`),
			sse(`{"choices":[{"index":0,"delta":{"content":"dy"}}]}`),
			sse(finish),
			done,
		}
	}
}

func (f *fakeEngine) recorded() []fakeRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]fakeRequest(nil), f.requests...)
}

// chatBodies are the decoded bodies of the chat requests, in order.
func (f *fakeEngine) chatBodies(t *testing.T) []map[string]any {
	t.Helper()
	_, _, chat := f.paths()
	var bodies []map[string]any
	for _, request := range f.recorded() {
		if request.Path != chat {
			continue
		}
		var body map[string]any
		if err := json.Unmarshal(request.Body, &body); err != nil {
			t.Fatalf("chat request body is not JSON: %v", err)
		}
		bodies = append(bodies, body)
	}
	return bodies
}

func eachEngine(t *testing.T, test func(t *testing.T, engine string)) {
	t.Helper()
	for _, engine := range []string{llm.LocalEngineOllama, llm.LocalEngineOpenAI} {
		t.Run(engine, func(t *testing.T) { test(t, engine) })
	}
}

// newEngineHarness is the offline harness for a runtime whose configured
// engine is the fake: an orchestrator listener nobody may dial, and the
// environment that points the runtime at the fake.
func newEngineHarness(t *testing.T, f *fakeEngine, extra ...string) (*offlineHarness, []string) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	h := &offlineHarness{t: t, orchestrator: listener.(*net.TCPListener), engineURL: f.url()}
	environ := append(h.environ(), "TURING_LOCAL_ENGINE="+f.engine, "TURING_LOCAL_MODEL="+f.model)
	return h, append(environ, extra...)
}

func runCheckEngine(t *testing.T, f *fakeEngine, extra ...string) (int, string, string) {
	t.Helper()
	h, environ := newEngineHarness(t, f, extra...)
	var stdout, stderr bytes.Buffer
	code := servicecmd.Main([]string{"check-engine"}, environ, checks, failServe(t), &stdout, &stderr)
	h.assertNothingDialed()
	return code, stdout.String(), stderr.String()
}

func setStepTimeouts(t *testing.T, listing, completion time.Duration) {
	t.Helper()
	savedListing, savedCompletion := listingTimeout, completionTimeout
	listingTimeout, completionTimeout = listing, completion
	t.Cleanup(func() { listingTimeout, completionTimeout = savedListing, savedCompletion })
}

// requireStepFailure checks that the check passed exactly the steps before
// failedStep, and then said one sentence on stderr in the documented shape.
func requireStepFailure(t *testing.T, code int, stdout, stderr string, failedStep int, name string, wants ...string) {
	t.Helper()
	if code != 1 {
		t.Fatalf("code = %d, stdout = %q, stderr = %q; want 1", code, stdout, stderr)
	}
	if want := strings.Join(stepLines[:failedStep-1], ""); stdout != want {
		t.Fatalf("stdout = %q, want the passed steps %q", stdout, want)
	}
	prefix := fmt.Sprintf("step %d/4 (%s) failed: ", failedStep, name)
	if !strings.HasPrefix(stderr, prefix) || strings.Count(stderr, "\n") != 1 || !strings.HasSuffix(stderr, "\n") {
		t.Fatalf("stderr = %q, want one line starting %q", stderr, prefix)
	}
	if !strings.Contains(strings.TrimPrefix(stderr, prefix), "; ") {
		t.Fatalf("stderr = %q, want the reason and what to change, separated by %q", stderr, "; ")
	}
	for _, want := range wants {
		if !strings.Contains(stderr, want) {
			t.Fatalf("stderr = %q, want it to contain %q", stderr, want)
		}
	}
}

func TestCheckEngineProvesAFakeEngineInFourSteps(t *testing.T) {
	eachEngine(t, func(t *testing.T, engine string) {
		f := newFakeEngine(t, engine)
		code, stdout, stderr := runCheckEngine(t, f)
		if code != 0 || stdout != allFourSteps || stderr != "" {
			t.Fatalf("code = %d, stdout = %q, stderr = %q; want 0 and %q", code, stdout, stderr, allFourSteps)
		}
	})
}

func TestCheckEngineFailsAtStepOneWhenNothingIsListening(t *testing.T) {
	eachEngine(t, func(t *testing.T, engine string) {
		f := newFakeEngine(t, engine)
		f.server.Close()
		code, stdout, stderr := runCheckEngine(t, f)
		requireStepFailure(t, code, stdout, stderr, 1, "reachable", f.url(), "TURING_LOCAL_ENGINE_URL")
	})
}

func TestCheckEngineNamesTheAPIKeyWhenTheEngineAnswers401(t *testing.T) {
	eachEngine(t, func(t *testing.T, engine string) {
		f := newFakeEngine(t, engine)
		f.requireKey = "sk-the-right-key"
		code, stdout, stderr := runCheckEngine(t, f)
		requireStepFailure(t, code, stdout, stderr, 1, "reachable", "401", "TURING_LOCAL_ENGINE_API_KEY")
	})
}

func TestCheckEngineFailsAtStepOneWhenTheServerIsNotTheConfiguredEngine(t *testing.T) {
	// An OpenAI-compatible server has no /api/version.
	f := newFakeEngine(t, llm.LocalEngineOpenAI)
	code, stdout, stderr := runCheckEngine(t, f, "TURING_LOCAL_ENGINE=ollama", "TURING_LOCAL_ENGINE_URL="+f.server.URL)
	requireStepFailure(t, code, stdout, stderr, 1, "reachable", "404", "TURING_LOCAL_ENGINE")
}

func TestCheckEngineFailsAtStepTwoWhenOllamaLacksTheModel(t *testing.T) {
	f := newFakeEngine(t, llm.LocalEngineOllama, "llama3:latest")
	code, stdout, stderr := runCheckEngine(t, f)
	requireStepFailure(t, code, stdout, stderr, 2, "model present", "ollama pull qwen2.5:7b")
}

func TestCheckEngineFailsAtStepTwoWhenOllamaListsNothing(t *testing.T) {
	f := newFakeEngine(t, llm.LocalEngineOllama)
	f.listBody = `{"models":[]}`
	code, stdout, stderr := runCheckEngine(t, f)
	requireStepFailure(t, code, stdout, stderr, 2, "model present", "ollama pull qwen2.5:7b")
}

func TestCheckEngineFailsAtStepTwoWhenAnOpenAIEngineListsNoModels(t *testing.T) {
	f := newFakeEngine(t, llm.LocalEngineOpenAI)
	f.listBody = `{"object":"list","data":[]}`
	code, stdout, stderr := runCheckEngine(t, f)
	requireStepFailure(t, code, stdout, stderr, 2, "model present", "lists no models")
}

func TestCheckEngineFailsAtStepTwoWhenTheListIsNotWhatTheEngineSends(t *testing.T) {
	eachEngine(t, func(t *testing.T, engine string) {
		f := newFakeEngine(t, engine)
		f.listBody = `<html>not a model list</html>`
		code, stdout, stderr := runCheckEngine(t, f)
		requireStepFailure(t, code, stdout, stderr, 2, "model present", "model list", fmt.Sprintf("in the %q format", engine))
	})
}

// An OpenAI-compatible server's one listing serves both steps, so a refusal of
// it is the first step's.
func TestCheckEngineFailsWhenTheModelListingIsRefused(t *testing.T) {
	for _, tc := range []struct {
		engine string
		step   int
		name   string
	}{
		{llm.LocalEngineOllama, 2, "model present"},
		{llm.LocalEngineOpenAI, 1, "reachable"},
	} {
		t.Run(tc.engine, func(t *testing.T) {
			f := newFakeEngine(t, tc.engine)
			f.listStatus = http.StatusInternalServerError
			code, stdout, stderr := runCheckEngine(t, f)
			requireStepFailure(t, code, stdout, stderr, tc.step, tc.name, "500")
		})
	}
}

func TestCheckEngineTreatsAnUnlistedOpenAIModelAsAnAlias(t *testing.T) {
	f := newFakeEngine(t, llm.LocalEngineOpenAI, "some-other-model")
	f.model = openAIModel
	code, stdout, stderr := runCheckEngine(t, f)
	want := "1/4 reachable: ok\n" +
		"2/4 model present: ok (TURING_LOCAL_MODEL is not listed; treating it as an alias)\n" +
		"3/4 streaming: ok\n4/4 tool calling: ok\nthe engine is usable for Turing\n"
	if code != 0 || stdout != want || stderr != "" {
		t.Fatalf("code = %d, stdout = %q, stderr = %q; want 0 and %q", code, stdout, stderr, want)
	}
}

func TestCheckEngineAcceptsAnUntaggedOllamaModelByItsLatestTag(t *testing.T) {
	f := newFakeEngine(t, llm.LocalEngineOllama, "llama3:latest")
	f.model = "llama3"
	code, stdout, stderr := runCheckEngine(t, f)
	if code != 0 || stdout != allFourSteps || stderr != "" {
		t.Fatalf("code = %d, stdout = %q, stderr = %q; want 0 and %q", code, stdout, stderr, allFourSteps)
	}
	for _, body := range f.chatBodies(t) {
		if body["model"] != "llama3" {
			t.Fatalf("chat request model = %v, want the configured llama3", body["model"])
		}
	}
}

func TestCheckEngineFailsAtStepThreeWhenTheStreamHasOnlyReasoning(t *testing.T) {
	eachEngine(t, func(t *testing.T, engine string) {
		f := newFakeEngine(t, engine)
		f.stream = modeReasoning
		code, stdout, stderr := runCheckEngine(t, f)
		requireStepFailure(t, code, stdout, stderr, 3, "streaming", "no text")
	})
}

func TestCheckEngineFailsAtStepThreeWithTheStreamErrorsCode(t *testing.T) {
	eachEngine(t, func(t *testing.T, engine string) {
		f := newFakeEngine(t, engine)
		f.stream = modeError
		code, stdout, stderr := runCheckEngine(t, f)
		requireStepFailure(t, code, stdout, stderr, 3, "streaming", "model_unavailable")
	})
}

func TestCheckEngineFailsAtStepFourWhenTheModelAnswersInText(t *testing.T) {
	eachEngine(t, func(t *testing.T, engine string) {
		f := newFakeEngine(t, engine)
		f.tool = modeText
		code, stdout, stderr := runCheckEngine(t, f)
		requireStepFailure(t, code, stdout, stderr, 4, "tool calling", "does not do tool calling")
	})
}

func TestCheckEngineFailsAtStepFourWhenTheToolHasAnotherName(t *testing.T) {
	eachEngine(t, func(t *testing.T, engine string) {
		f := newFakeEngine(t, engine)
		f.tool = modeWrongName
		code, stdout, stderr := runCheckEngine(t, f)
		requireStepFailure(t, code, stdout, stderr, 4, "tool calling", `"get_weather"`, "turing_engine_check")
	})
}

// A model may call the tool twice; the probe has what it asked for once any
// call carries arguments, whichever order they come in.
func TestCheckEnginePassesWhenALaterToolCallHasTheArguments(t *testing.T) {
	eachEngine(t, func(t *testing.T, engine string) {
		f := newFakeEngine(t, engine)
		f.tool = modeTwoCalls
		code, stdout, stderr := runCheckEngine(t, f)
		if code != 0 || stdout != allFourSteps || stderr != "" {
			t.Fatalf("code = %d, stdout = %q, stderr = %q; want 0 and %q", code, stdout, stderr, allFourSteps)
		}
	})
}

// check-engine probes the provider the worker serves with: an option the
// worker's provider takes reaches the check's own requests.
func TestCheckEngineProbesWithTheWorkersOwnProvider(t *testing.T) {
	f := newFakeEngine(t, llm.LocalEngineOllama)
	if code, stdout, stderr := runCheckEngine(t, f, "OLLAMA_KEEP_ALIVE=7m"); code != 0 {
		t.Fatalf("code = %d, stdout = %q, stderr = %q", code, stdout, stderr)
	}
	bodies := f.chatBodies(t)
	if len(bodies) != 2 {
		t.Fatalf("the engine saw %d chat requests, want the streaming probe and the tool probe", len(bodies))
	}
	for i, body := range bodies {
		if body["keep_alive"] != "7m" {
			t.Errorf("request %d keep_alive = %v, want the configured 7m", i+1, body["keep_alive"])
		}
	}
}

func TestCheckEngineFailsAtStepFourWithTheStreamErrorsCode(t *testing.T) {
	eachEngine(t, func(t *testing.T, engine string) {
		f := newFakeEngine(t, engine)
		f.tool = modeError
		code, stdout, stderr := runCheckEngine(t, f)
		requireStepFailure(t, code, stdout, stderr, 4, "tool calling", "model_unavailable")
	})
}

func TestCheckEngineSendsOnlyTheFixedProbeRequests(t *testing.T) {
	eachEngine(t, func(t *testing.T, engine string) {
		f := newFakeEngine(t, engine)
		if code, stdout, stderr := runCheckEngine(t, f); code != 0 {
			t.Fatalf("code = %d, stdout = %q, stderr = %q", code, stdout, stderr)
		}
		bodies := f.chatBodies(t)
		if len(bodies) != 2 {
			t.Fatalf("the engine saw %d chat requests, want the streaming probe and the tool probe", len(bodies))
		}
		tokenLimit := func(body map[string]any) any {
			if engine == llm.LocalEngineOllama {
				options, _ := body["options"].(map[string]any)
				return options["num_predict"]
			}
			return body["max_tokens"]
		}
		for i, probe := range []struct {
			prompt    string
			maxTokens float64
			withTool  bool
		}{
			{"Reply with the single word: ready", 64, false},
			{"Call the turing_engine_check tool with status \"ok\". Do not answer with text.", 256, true},
		} {
			body := bodies[i]
			if body["model"] != f.model {
				t.Errorf("request %d model = %v, want %q", i+1, body["model"], f.model)
			}
			messages, _ := body["messages"].([]any)
			if len(messages) != 1 {
				t.Fatalf("request %d has %d messages, want only the fixed prompt: %v", i+1, len(messages), messages)
			}
			message, _ := messages[0].(map[string]any)
			if message["role"] != "user" || message["content"] != probe.prompt {
				t.Errorf("request %d message = %v, want the user prompt %q", i+1, message, probe.prompt)
			}
			if tokenLimit(body) != probe.maxTokens {
				t.Errorf("request %d token limit = %v, want %v", i+1, tokenLimit(body), probe.maxTokens)
			}
			tools, _ := body["tools"].([]any)
			if !probe.withTool {
				if len(tools) != 0 {
					t.Errorf("request %d offers tools %v, want none", i+1, tools)
				}
				continue
			}
			if len(tools) != 1 {
				t.Fatalf("request %d offers %d tools, want exactly turing_engine_check", i+1, len(tools))
			}
			function, _ := tools[0].(map[string]any)["function"].(map[string]any)
			if function["name"] != "turing_engine_check" {
				t.Errorf("tool name = %v, want turing_engine_check", function["name"])
			}
			var wantParameters any
			if err := json.Unmarshal([]byte(`{"type":"object","properties":{"status":{"type":"string","enum":["ok"]}},"required":["status"]}`), &wantParameters); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(function["parameters"], wantParameters) {
				t.Errorf("tool parameters = %v, want %v", function["parameters"], wantParameters)
			}
		}
	})
}

func TestCheckEngineSendsTheAPIKeyOnEveryOpenAIRequestAndNeverPrintsIt(t *testing.T) {
	const key = "sk-local-SECRETVALUE"
	f := newFakeEngine(t, llm.LocalEngineOpenAI)
	f.requireKey = key
	code, stdout, stderr := runCheckEngine(t, f, "TURING_LOCAL_ENGINE_API_KEY="+key)
	if code != 0 || stdout != allFourSteps || stderr != "" {
		t.Fatalf("code = %d, stdout = %q, stderr = %q; want 0 and %q", code, stdout, stderr, allFourSteps)
	}
	var listings int
	for _, request := range f.recorded() {
		if request.Authorization != "Bearer "+key {
			t.Errorf("%s %s carried Authorization %q, want the configured key as a bearer", request.Method, request.Path, request.Authorization)
		}
		if request.Method == http.MethodGet && request.Path == "/v1/models" {
			listings++
		}
	}
	if listings < 2 {
		t.Errorf("the engine saw %d model listings, want one for step 1 and one for step 2", listings)
	}

	rejected := newFakeEngine(t, llm.LocalEngineOpenAI)
	rejected.requireKey = "a-different-key"
	code, stdout, stderr = runCheckEngine(t, rejected, "TURING_LOCAL_ENGINE_API_KEY="+key)
	requireStepFailure(t, code, stdout, stderr, 1, "reachable", "401", "TURING_LOCAL_ENGINE_API_KEY")
	if strings.Contains(stdout+stderr, "SECRETVALUE") {
		t.Fatalf("output repeats the key: stdout = %q, stderr = %q", stdout, stderr)
	}
}

// An engine may echo the request back; the key it carried is never printed,
// not even in part.
func TestCheckEngineNeverPrintsAKeyTheEngineEchoesBack(t *testing.T) {
	const key = "sk-local-ECHOED-SECRET"
	for _, tc := range []struct {
		name     string
		arrange  func(f *fakeEngine)
		step     int
		stepName string
	}{
		{"in a streaming error", func(f *fakeEngine) { f.stream = modeEchoError }, 3, "streaming"},
		{"as the name of the tool called", func(f *fakeEngine) { f.tool = modeEchoName }, 4, "tool calling"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newFakeEngine(t, llm.LocalEngineOpenAI)
			f.requireKey = key
			tc.arrange(f)
			code, stdout, stderr := runCheckEngine(t, f, "TURING_LOCAL_ENGINE_API_KEY="+key)
			requireStepFailure(t, code, stdout, stderr, tc.step, tc.stepName, "[redacted]")
			if strings.Contains(stdout+stderr, "ECHOED-SECRET") {
				t.Fatalf("output repeats the key: stdout = %q, stderr = %q", stdout, stderr)
			}
		})
	}
}

func TestServerTextRedactsTheKeyBeforeItIsCutOrFolded(t *testing.T) {
	const key = "SECRET VALUE\tWITH SPACES"
	p := &engineProbe{apiKey: key}
	for name, text := range map[string]string{
		"alone":            key,
		"as a bearer":      "got Authorization: Bearer " + key + ", refused",
		"where a cut ends": strings.Repeat("x", maxDetailRunes-3) + key,
		"twice":            key + " and " + key,
	} {
		got := p.serverText(text)
		if strings.Contains(got, "SEC") || strings.Contains(got, "VALUE") || strings.Contains(got, "SPACES") {
			t.Errorf("%s: serverText = %q, want the key redacted", name, got)
		}
	}
	if got := p.serverText("bad\x1b[31m\nthing"); got != "bad [31m thing" {
		t.Errorf("serverText = %q, want it still made one printable line", got)
	}
	if got := (&engineProbe{}).serverText("no key configured"); got != "no key configured" {
		t.Errorf("serverText without a key = %q", got)
	}
}

func TestAFailureToReachTheEngineNeverPrintsTheKey(t *testing.T) {
	const key = "sk-local-TRANSPORT-SECRET"
	probe := stubbedProbe(nil, errors.New(`malformed HTTP response "Bearer `+key+`"`))
	probe.apiKey = key
	_, err := probe.toolCalling(context.Background())
	if err == nil || strings.Contains(err.Error(), "TRANSPORT-SECRET") || !strings.Contains(err.Error(), "[redacted]") {
		t.Fatalf("toolCalling = %v, want the key redacted", err)
	}
}

func TestCheckEngineSendsNoAuthorizationWithoutAKey(t *testing.T) {
	eachEngine(t, func(t *testing.T, engine string) {
		f := newFakeEngine(t, engine)
		if code, stdout, stderr := runCheckEngine(t, f); code != 0 {
			t.Fatalf("code = %d, stdout = %q, stderr = %q", code, stdout, stderr)
		}
		for _, request := range f.recorded() {
			if request.Authorization != "" {
				t.Errorf("%s %s carried Authorization %q with no key configured", request.Method, request.Path, request.Authorization)
			}
		}
	})
}

func TestCheckEngineRefusesAConfigurationBeforeAnyRequest(t *testing.T) {
	f := newFakeEngine(t, llm.LocalEngineOllama)
	code, stdout, stderr := runCheckEngine(t, f, "TURING_LOCAL_ENGINE=vllm")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "TURING_LOCAL_ENGINE") || strings.Contains(stderr, "step ") {
		t.Fatalf("code = %d, stdout = %q, stderr = %q; want 1 and the refused key", code, stdout, stderr)
	}
	if requests := f.recorded(); len(requests) != 0 {
		t.Fatalf("the engine saw %d requests for a refused configuration, want none", len(requests))
	}
}

func TestCheckEngineWarnsAboutDeprecatedKeys(t *testing.T) {
	f := newFakeEngine(t, llm.LocalEngineOllama)
	code, stdout, stderr := runCheckEngine(t, f, "TURING_LOCAL_MODEL=", "OLLAMA_MODEL="+f.model)
	if code != 0 || stdout != allFourSteps {
		t.Fatalf("code = %d, stdout = %q, stderr = %q; a deprecated name is a warning, not a failure", code, stdout, stderr)
	}
	if !strings.HasPrefix(stderr, "warning: ") || !strings.Contains(stderr, "TURING_LOCAL_MODEL") {
		t.Fatalf("stderr = %q, want a warning naming TURING_LOCAL_MODEL", stderr)
	}
}

func TestCheckEngineGivesUpOnAListingThatNeverAnswers(t *testing.T) {
	setStepTimeouts(t, 150*time.Millisecond, 5*time.Second)
	eachEngine(t, func(t *testing.T, engine string) {
		f := newFakeEngine(t, engine)
		f.hangList = true
		started := time.Now()
		code, stdout, stderr := runCheckEngine(t, f)
		requireStepFailure(t, code, stdout, stderr, 1, "reachable", "within 150ms")
		if elapsed := time.Since(started); elapsed > 3*time.Second {
			t.Fatalf("the check took %s, want it to stop at the step timeout", elapsed)
		}
	})
}

func TestCheckEngineGivesUpOnAStreamThatNeverAnswers(t *testing.T) {
	setStepTimeouts(t, 5*time.Second, 150*time.Millisecond)
	for _, mode := range []string{modeHang, modeStall} {
		t.Run(mode, func(t *testing.T) {
			eachEngine(t, func(t *testing.T, engine string) {
				f := newFakeEngine(t, engine)
				f.stream = mode
				started := time.Now()
				code, stdout, stderr := runCheckEngine(t, f)
				requireStepFailure(t, code, stdout, stderr, 3, "streaming", "within 150ms", "still loading")
				if elapsed := time.Since(started); elapsed > 3*time.Second {
					t.Fatalf("the check took %s, want it to stop at the step timeout", elapsed)
				}
			})
		})
	}
}

func TestCheckEngineGivesUpOnAToolProbeThatNeverAnswers(t *testing.T) {
	setStepTimeouts(t, 5*time.Second, 150*time.Millisecond)
	eachEngine(t, func(t *testing.T, engine string) {
		f := newFakeEngine(t, engine)
		f.tool = modeHang
		code, stdout, stderr := runCheckEngine(t, f)
		requireStepFailure(t, code, stdout, stderr, 4, "tool calling", "within 150ms")
	})
}

func TestModelListed(t *testing.T) {
	for _, tc := range []struct {
		name      string
		engine    string
		model     string
		names     []string
		wantListd bool
		wantAlias bool
	}{
		{"ollama exact", llm.LocalEngineOllama, "qwen2.5:7b", []string{"llama3:latest", "qwen2.5:7b"}, true, false},
		{"ollama untagged matches latest", llm.LocalEngineOllama, "llama3", []string{"llama3:latest"}, true, false},
		{"ollama untagged does not match another tag", llm.LocalEngineOllama, "llama3", []string{"llama3:8b"}, false, false},
		{"ollama untagged does not match a longer name", llm.LocalEngineOllama, "llama3", []string{"llama3.1:latest"}, false, false},
		{"ollama tagged does not match latest", llm.LocalEngineOllama, "qwen2.5:7b", []string{"qwen2.5:latest"}, false, false},
		{"ollama tagged by its registry path matches latest", llm.LocalEngineOllama, "localhost:5000/team/model", []string{"localhost:5000/team/model:latest"}, true, false},
		{"ollama absent", llm.LocalEngineOllama, "qwen2.5:7b", []string{"llama3:latest"}, false, false},
		{"ollama empty", llm.LocalEngineOllama, "qwen2.5:7b", nil, false, false},
		{"ollama never aliases", llm.LocalEngineOllama, "qwen2.5:7b", []string{"anything"}, false, false},
		{"openai exact", llm.LocalEngineOpenAI, "deepseek-chat", []string{"deepseek-chat"}, true, false},
		{"openai not listed is an alias", llm.LocalEngineOpenAI, "deepseek-chat", []string{"other"}, false, true},
		{"openai does not add latest", llm.LocalEngineOpenAI, "llama3", []string{"llama3:latest"}, false, true},
		{"openai empty list is neither", llm.LocalEngineOpenAI, "deepseek-chat", nil, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			listed, alias := modelListed(tc.engine, tc.model, tc.names)
			if listed != tc.wantListd || alias != tc.wantAlias {
				t.Fatalf("modelListed(%q, %q, %q) = %v, %v; want %v, %v",
					tc.engine, tc.model, tc.names, listed, alias, tc.wantListd, tc.wantAlias)
			}
		})
	}
}

func TestTheEngineClientIgnoresProxiesAndHasNoClientWideTimeout(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://proxy.invalid:3128")
	t.Setenv("HTTPS_PROXY", "http://proxy.invalid:3128")
	client := newEngineClient()
	if client.Timeout != 0 {
		t.Fatalf("client timeout = %s, want none: each step's context carries its own", client.Timeout)
	}
	requireNoProxy(t, client)
}

// requireNoProxy fails the test unless client reaches every address directly,
// whatever proxy the environment names, with a transport of its own.
func requireNoProxy(t *testing.T, client *http.Client) {
	t.Helper()
	roundTripper := client.Transport
	if roundTripper == nil {
		roundTripper = http.DefaultTransport
	}
	transport, ok := roundTripper.(*http.Transport)
	if !ok {
		t.Fatalf("client transport is %T, want an *http.Transport", client.Transport)
	}
	if transport.Proxy != nil {
		request, _ := http.NewRequest(http.MethodGet, "http://host.docker.internal:11434/api/version", nil)
		proxy, _ := transport.Proxy(request)
		t.Fatalf("client would use the proxy %v, want none", proxy)
	}
	if transport == http.DefaultTransport {
		t.Fatal("client shares http.DefaultTransport; it must be a clone with its own proxy setting")
	}
}

func TestOneLineMakesAServersTextSafeToPrint(t *testing.T) {
	for _, tc := range []struct {
		name  string
		in    string
		limit int
		want  string
	}{
		{"plain", "boom", 20, "boom"},
		{"newlines and tabs", "a\nb\t\tc", 20, "a b c"},
		{"terminal escapes", "x\x1b[31mred\x1b[0m", 40, "x [31mred [0m"},
		{"cut with a mark", "abcdefghij", 4, "abcd…"},
		{"cut on a rune boundary", "ééééé", 2, "éé…"},
		{"empty", "", 5, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := oneLine(tc.in, tc.limit); got != tc.want {
				t.Fatalf("oneLine(%q, %d) = %q, want %q", tc.in, tc.limit, got, tc.want)
			}
		})
	}
}

// stubProvider replays fixed events, so the steps' handling of event shapes
// the two real providers do not currently produce is still pinned down.
type stubProvider struct {
	events []llm.StreamEvent
	err    error
}

func (stubProvider) ID() string                                         { return "stub" }
func (stubProvider) ContextWindowTokens() int                           { return llm.DefaultContextWindowTokens }
func (stubProvider) MaxOutputTokens() int                               { return llm.DefaultMaxOutputTokens }
func (stubProvider) EstimateRequestTokens(llm.ChatRequest) (int, error) { return 0, nil }

func (s stubProvider) StreamChat(context.Context, llm.ChatRequest) (<-chan llm.StreamEvent, error) {
	if s.err != nil {
		return nil, s.err
	}
	out := make(chan llm.StreamEvent, len(s.events))
	for _, event := range s.events {
		out <- event
	}
	close(out)
	return out, nil
}

func stubbedProbe(events []llm.StreamEvent, err error) *engineProbe {
	return &engineProbe{
		engine:     llm.LocalEngineOpenAI,
		isDefault:  true,
		urlKey:     defaultURLKey,
		modelKey:   defaultModelKey,
		apiKeyEnv:  defaultAPIKeyEnv,
		contextKey: defaultContextKey,
		baseURL:    "http://127.0.0.1:1/v1",
		model:      "m",
		provider:   stubProvider{events: events, err: err},
	}
}

func probeCall(name string, arguments map[string]any) llm.ToolCall {
	return llm.ToolCall{ID: "call_0", Name: name, Arguments: arguments}
}

func TestToolCallingAcceptsACallOnTheToolCallEventOrOnCompleted(t *testing.T) {
	ok := probeCall("turing_engine_check", map[string]any{"status": "ok"})
	for _, tc := range []struct {
		name   string
		events []llm.StreamEvent
	}{
		{"tool_call event", []llm.StreamEvent{{Type: "tool_call", ToolCalls: []llm.ToolCall{ok}}, {Type: "completed"}}},
		{"completed event", []llm.StreamEvent{{Type: "completed", ToolCalls: []llm.ToolCall{ok}}}},
		{"empty arguments object", []llm.StreamEvent{{Type: "tool_call", ToolCalls: []llm.ToolCall{probeCall("turing_engine_check", map[string]any{})}}, {Type: "completed"}}},
		{"the right call among others", []llm.StreamEvent{{Type: "tool_call", ToolCalls: []llm.ToolCall{probeCall("other", map[string]any{}), ok}}, {Type: "completed"}}},
		{"a later call has the arguments the first lacks", []llm.StreamEvent{{Type: "tool_call", ToolCalls: []llm.ToolCall{probeCall("turing_engine_check", nil), ok}}, {Type: "completed"}}},
		{"the arguments come on a later event", []llm.StreamEvent{{Type: "tool_call", ToolCalls: []llm.ToolCall{probeCall("turing_engine_check", nil)}}, {Type: "tool_call", ToolCalls: []llm.ToolCall{ok}}, {Type: "completed"}}},
		{"the arguments come on completed", []llm.StreamEvent{{Type: "tool_call", ToolCalls: []llm.ToolCall{probeCall("turing_engine_check", nil)}}, {Type: "completed", ToolCalls: []llm.ToolCall{ok}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := stubbedProbe(tc.events, nil).toolCalling(context.Background()); err != nil {
				t.Fatalf("toolCalling = %v, want it to pass", err)
			}
		})
	}
}

func TestToolCallingRejectsWhatIsNotAUsableCall(t *testing.T) {
	for _, tc := range []struct {
		name   string
		events []llm.StreamEvent
		want   string
	}{
		{"text only", []llm.StreamEvent{{Type: "delta", Text: "Sure, ok"}, {Type: "completed"}}, "does not do tool calling"},
		{"nothing at all", []llm.StreamEvent{{Type: "completed"}}, "does not do tool calling"},
		{"nil arguments", []llm.StreamEvent{{Type: "tool_call", ToolCalls: []llm.ToolCall{probeCall("turing_engine_check", nil)}}, {Type: "completed"}}, "arguments"},
		{"nil arguments on every call", []llm.StreamEvent{{Type: "tool_call", ToolCalls: []llm.ToolCall{probeCall("turing_engine_check", nil), probeCall("turing_engine_check", nil)}}, {Type: "completed"}}, "did not parse"},
		{"another tool", []llm.StreamEvent{{Type: "tool_call", ToolCalls: []llm.ToolCall{probeCall("other", map[string]any{})}}, {Type: "completed"}}, `"other"`},
		{"an error event", []llm.StreamEvent{{Type: "error", Code: "model_bad_chunk", Message: "arguments are malformed"}}, "model_bad_chunk"},
		{"a stream that just ends", nil, "ended"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := stubbedProbe(tc.events, nil).toolCalling(context.Background())
			var got failure
			if !errors.As(err, &got) || !strings.Contains(got.Error(), tc.want) {
				t.Fatalf("toolCalling = %v, want a failure containing %q", err, tc.want)
			}
		})
	}
}

func TestToolCallingReportsAFailureToStartTheStream(t *testing.T) {
	_, err := stubbedProbe(nil, errors.New("dial tcp 127.0.0.1:1: connect: connection refused")).toolCalling(context.Background())
	var got failure
	if !errors.As(err, &got) || !strings.Contains(got.Error(), "connection refused") {
		t.Fatalf("toolCalling = %v, want a failure naming the cause", err)
	}
}

func TestStreamingNeedsATextDeltaBeforeCompleted(t *testing.T) {
	for _, tc := range []struct {
		name   string
		events []llm.StreamEvent
		want   string // empty means the step passes
	}{
		{"text then completed", []llm.StreamEvent{{Type: "delta", Text: "ready"}, {Type: "completed"}}, ""},
		{"whitespace is not text", []llm.StreamEvent{{Type: "delta", Text: " \n"}, {Type: "completed"}}, "no text"},
		{"completed alone", []llm.StreamEvent{{Type: "completed"}}, "no text"},
		{"text without completed", []llm.StreamEvent{{Type: "delta", Text: "ready"}}, "ended"},
		{"error after text", []llm.StreamEvent{{Type: "delta", Text: "re"}, {Type: "error", Code: "model_stream_error", Message: "cut off"}}, "model_stream_error"},
		{"error with control characters", []llm.StreamEvent{{Type: "error", Code: "model_error", Message: "bad\x1b[31m\nthing"}}, "bad [31m thing"},
		{"authentication refused", []llm.StreamEvent{{Type: "error", Code: "model_auth_failed", Message: "no"}}, "TURING_LOCAL_ENGINE_API_KEY"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := stubbedProbe(tc.events, nil).streaming(context.Background())
			if tc.want == "" {
				if err != nil {
					t.Fatalf("streaming = %v, want it to pass", err)
				}
				return
			}
			var got failure
			if !errors.As(err, &got) || !strings.Contains(got.Error(), tc.want) {
				t.Fatalf("streaming = %v, want a failure containing %q", err, tc.want)
			}
		})
	}
}

func TestToolCallFailureNamesWhatWentWrong(t *testing.T) {
	toolCallFailure := (&engineProbe{}).toolCallFailure
	if err := toolCallFailure([]llm.ToolCall{probeCall("turing_engine_check", map[string]any{"status": "ok"})}); err != nil {
		t.Fatalf("toolCallFailure = %v, want nil", err)
	}
	ok := probeCall("turing_engine_check", map[string]any{"status": "ok"})
	for name, calls := range map[string][]llm.ToolCall{
		"a call without arguments, then one with":          {probeCall("turing_engine_check", nil), ok},
		"another tool, a call without arguments, then one": {probeCall("other", map[string]any{}), probeCall("turing_engine_check", nil), ok},
		"one with arguments, then one without":             {ok, probeCall("turing_engine_check", nil)},
	} {
		if err := toolCallFailure(calls); err != nil {
			t.Errorf("toolCallFailure(%s) = %v, want nil", name, err)
		}
	}
	for name, calls := range map[string][]llm.ToolCall{
		"only calls without arguments":    {probeCall("turing_engine_check", nil), probeCall("turing_engine_check", nil)},
		"another tool beside one without": {probeCall("other", map[string]any{}), probeCall("turing_engine_check", nil)},
	} {
		if err := toolCallFailure(calls); err == nil || !strings.Contains(err.Error(), "did not parse") {
			t.Errorf("toolCallFailure(%s) = %v, want the arguments failure", name, err)
		}
	}
	if err := toolCallFailure(nil); err == nil || !strings.Contains(err.Error(), "does not do tool calling") {
		t.Fatalf("toolCallFailure(nil) = %v, want the no-tool-calling failure", err)
	}
	if err := toolCallFailure([]llm.ToolCall{probeCall("x\ny", map[string]any{})}); err == nil ||
		strings.Contains(err.Error(), "\n") || !strings.Contains(err.Error(), "x y") {
		t.Fatalf("toolCallFailure = %v, want a one-line failure naming the tool", err)
	}
}

func TestCheckEngineNotesServerContextLengthBelowConfiguredWindow(t *testing.T) {
	t.Run("listed model with smaller context_length", func(t *testing.T) {
		f := newFakeEngine(t, llm.LocalEngineOpenAI)
		f.listBody = `{"object":"list","data":[{"id":"deepseek-chat","object":"model","owned_by":"ds4.c","context_length":8192}]}`
		code, stdout, stderr := runCheckEngine(t, f, "TURING_LOCAL_CONTEXT_WINDOW_TOKENS=32768")
		if code != 0 || stderr != "" {
			t.Fatalf("code = %d, stdout = %q, stderr = %q; want 0", code, stdout, stderr)
		}
		wantNote := "2/4 model present: ok (server context_length is 8192, below TURING_LOCAL_CONTEXT_WINDOW_TOKENS=32768; lower TURING_LOCAL_CONTEXT_WINDOW_TOKENS or start the server with a larger context)\n"
		if !strings.Contains(stdout, wantNote) {
			t.Fatalf("stdout = %q, want %q", stdout, wantNote)
		}
	})

	t.Run("unlisted alias combines alias note and unanimous ds4 context_length warning", func(t *testing.T) {
		f := newFakeEngine(t, llm.LocalEngineOpenAI)
		f.model = "deepseek-chat"
		f.listBody = `{"object":"list","data":[` +
			`{"id":"deepseek-v4-flash","object":"model","owned_by":"ds4.c","context_length":8192},` +
			`{"id":"deepseek-v4-pro","object":"model","owned_by":"ds4.c","context_length":8192}]}`
		code, stdout, stderr := runCheckEngine(t, f, "TURING_LOCAL_CONTEXT_WINDOW_TOKENS=32768")
		if code != 0 || stderr != "" {
			t.Fatalf("code = %d, stdout = %q, stderr = %q; want 0", code, stdout, stderr)
		}
		wantLine := "2/4 model present: ok (" + aliasNote + "; server context_length is 8192, below TURING_LOCAL_CONTEXT_WINDOW_TOKENS=32768; lower TURING_LOCAL_CONTEXT_WINDOW_TOKENS or start the server with a larger context)\n"
		if !strings.Contains(stdout, wantLine) {
			t.Fatalf("stdout = %q, want %q", stdout, wantLine)
		}
	})

	t.Run("listed model selects its own context_length among heterogeneous models", func(t *testing.T) {
		f := newFakeEngine(t, llm.LocalEngineOpenAI)
		f.model = "small-model"
		f.listBody = `{"object":"list","data":[` +
			`{"id":"large-model","context_length":65536},` +
			`{"id":"small-model","context_length":8192}]}`
		code, stdout, stderr := runCheckEngine(t, f, "TURING_LOCAL_CONTEXT_WINDOW_TOKENS=32768")
		if code != 0 || stderr != "" {
			t.Fatalf("code = %d, stdout = %q, stderr = %q; want 0", code, stdout, stderr)
		}
		if !strings.Contains(stdout, "server context_length is 8192, below TURING_LOCAL_CONTEXT_WINDOW_TOKENS=32768") {
			t.Fatalf("stdout = %q, want warning for small-model", stdout)
		}
	})

	t.Run("server context_length equal to or exceeding window adds no warning", func(t *testing.T) {
		for _, ctxLen := range []int{32768, 65536} {
			f := newFakeEngine(t, llm.LocalEngineOpenAI)
			f.listBody = fmt.Sprintf(`{"object":"list","data":[{"id":"deepseek-chat","object":"model","context_length":%d}]}`, ctxLen)
			code, stdout, stderr := runCheckEngine(t, f, "TURING_LOCAL_CONTEXT_WINDOW_TOKENS=32768")
			if code != 0 || stdout != allFourSteps || stderr != "" {
				t.Fatalf("ctx=%d: code = %d, stdout = %q, stderr = %q; want clean %q", ctxLen, code, stdout, stderr, allFourSteps)
			}
		}
	})

	t.Run("unlisted alias with all entries below window warns using largest reported length", func(t *testing.T) {
		f := newFakeEngine(t, llm.LocalEngineOpenAI)
		f.model = "deepseek-chat"
		f.listBody = `{"object":"list","data":[{"id":"a","context_length":4096},{"id":"b","context_length":8192}]}`
		code, stdout, stderr := runCheckEngine(t, f, "TURING_LOCAL_CONTEXT_WINDOW_TOKENS=32768")
		if code != 0 || stderr != "" {
			t.Fatalf("code = %d, stdout = %q, stderr = %q; want 0", code, stdout, stderr)
		}
		if !strings.Contains(stdout, "server context_length is 8192, below TURING_LOCAL_CONTEXT_WINDOW_TOKENS=32768") {
			t.Fatalf("stdout = %q, want warning using max context_length 8192", stdout)
		}
	})

	t.Run("unlisted alias stays silent when any entry fits or omits context_length", func(t *testing.T) {
		for name, body := range map[string]string{
			"one entry large enough": `{"object":"list","data":[{"id":"a","context_length":4096},{"id":"b","context_length":65536}]}`,
			"one entry omits length": `{"object":"list","data":[{"id":"a","context_length":4096},{"id":"b"}]}`,
		} {
			t.Run(name, func(t *testing.T) {
				f := newFakeEngine(t, llm.LocalEngineOpenAI)
				f.model = "deepseek-chat"
				f.listBody = body
				code, stdout, stderr := runCheckEngine(t, f, "TURING_LOCAL_CONTEXT_WINDOW_TOKENS=32768")
				if code != 0 || stderr != "" {
					t.Fatalf("code = %d, stdout = %q, stderr = %q; want 0", code, stdout, stderr)
				}
				if strings.Contains(stdout, "server context_length") {
					t.Fatalf("stdout = %q, want no context warning", stdout)
				}
			})
		}
	})

	t.Run("malformed context_length and top_provider metadata are ignored leniently", func(t *testing.T) {
		for name, body := range map[string]string{
			"string length":       `{"object":"list","data":[{"id":"deepseek-chat","context_length":"32k"}]}`,
			"null length":         `{"object":"list","data":[{"id":"deepseek-chat","context_length":null}]}`,
			"zero length":         `{"object":"list","data":[{"id":"deepseek-chat","context_length":0}]}`,
			"negative length":     `{"object":"list","data":[{"id":"deepseek-chat","context_length":-4096}]}`,
			"fractional length":   `{"object":"list","data":[{"id":"deepseek-chat","context_length":8192.5}]}`,
			"string top_provider": `{"object":"list","data":[{"id":"deepseek-chat","top_provider":"openai"}]}`,
			"array top_provider":  `{"object":"list","data":[{"id":"deepseek-chat","top_provider":[]}]}`,
		} {
			t.Run(name, func(t *testing.T) {
				f := newFakeEngine(t, llm.LocalEngineOpenAI)
				f.listBody = body
				code, stdout, stderr := runCheckEngine(t, f, "TURING_LOCAL_CONTEXT_WINDOW_TOKENS=32768")
				if code != 0 || stdout != allFourSteps || stderr != "" {
					t.Fatalf("code = %d, stdout = %q, stderr = %q; want clean %q", code, stdout, stderr, allFourSteps)
				}
			})
		}
	})

	t.Run("top-level context_length wins over top_provider and invalid top-level falls back", func(t *testing.T) {
		f := newFakeEngine(t, llm.LocalEngineOpenAI)
		f.listBody = `{"object":"list","data":[{"id":"deepseek-chat","context_length":8192,"top_provider":{"context_length":65536}}]}`
		code, stdout, stderr := runCheckEngine(t, f, "TURING_LOCAL_CONTEXT_WINDOW_TOKENS=32768")
		if code != 0 || stderr != "" || !strings.Contains(stdout, "server context_length is 8192") {
			t.Fatalf("top-level precedence: code=%d stdout=%q stderr=%q", code, stdout, stderr)
		}

		fallback := newFakeEngine(t, llm.LocalEngineOpenAI)
		fallback.listBody = `{"object":"list","data":[{"id":"deepseek-chat","context_length":"bad","top_provider":{"context_length":4096}}]}`
		code, stdout, stderr = runCheckEngine(t, fallback, "TURING_LOCAL_CONTEXT_WINDOW_TOKENS=32768")
		if code != 0 || stderr != "" || !strings.Contains(stdout, "server context_length is 4096") {
			t.Fatalf("fallback to top_provider: code=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
	})
}

func TestCheckEngineSurfacesOllamaHTTPErrorDetailAtStepFour(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/version":
			_, _ = io.WriteString(w, `{"version":"0.6.0"}`)
		case "/api/tags":
			_, _ = io.WriteString(w, `{"models":[{"name":"qwen2.5:7b"}]}`)
		case "/api/chat":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["tools"] != nil {
				w.WriteHeader(http.StatusBadRequest)
				_, _ = io.WriteString(w, `{"error":"registry.ollama.ai/library/qwen2.5:7b does not support tools"}`)
				return
			}
			_, _ = io.WriteString(w, `{"message":{"role":"assistant","content":"ready"},"done":false}`+"\n"+`{"done":true,"done_reason":"stop"}`+"\n")
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	h := &offlineHarness{t: t, orchestrator: listener.(*net.TCPListener), engineURL: server.URL}
	environ := append(h.environ(), "TURING_LOCAL_ENGINE=ollama", "TURING_LOCAL_MODEL=qwen2.5:7b")
	var stdout, stderr bytes.Buffer
	code := servicecmd.Main([]string{"check-engine"}, environ, checks, failServe(t), &stdout, &stderr)
	h.assertNothingDialed()
	requireStepFailure(t, code, stdout.String(), stderr.String(), 4, "tool calling",
		"model_request_failed", "Ollama returned 400: registry.ollama.ai/library/qwen2.5:7b does not support tools")
}

func TestCheckEngineTargetsSecondaryDS4(t *testing.T) {
	const ds4Key = "sk-ds4-SECONDARY-SECRET"
	primary := newFakeEngine(t, llm.LocalEngineOllama)
	primary.server.Close() // Primary is stopped; targeting ds4 must not touch it.

	ds4 := newFakeEngine(t, llm.LocalEngineOpenAI, "deepseek-v4-flash")
	ds4.model = "deepseek-v4-flash"
	ds4.requireKey = ds4Key

	code, stdout, stderr := runCheckEngine(t, primary,
		"TURING_DS4_URL="+ds4.url(),
		"TURING_DS4_MODEL=deepseek-v4-flash",
		"TURING_DS4_API_KEY="+ds4Key,
		"TURING_CHECK_ENGINE_ID=ds4",
	)
	if code != 0 || stderr != "" {
		t.Fatalf("code = %d, stdout = %q, stderr = %q; want 0", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "==> Checking local engine ds4 (secondary, "+ds4.url()+", model deepseek-v4-flash)\n") {
		t.Fatalf("stdout missing ds4 header:\n%s", stdout)
	}
	for _, step := range stepLines {
		if !strings.Contains(stdout, step) {
			t.Fatalf("stdout missing step %q:\n%s", step, stdout)
		}
	}
	if len(primary.recorded()) != 0 {
		t.Fatalf("primary engine saw %d requests when targeting ds4", len(primary.recorded()))
	}
	if len(ds4.recorded()) == 0 {
		t.Fatal("ds4 engine saw no requests")
	}
	for _, req := range ds4.recorded() {
		if req.Authorization != "Bearer "+ds4Key {
			t.Errorf("ds4 %s %s Authorization = %q, want Bearer key", req.Method, req.Path, req.Authorization)
		}
	}
	if strings.Contains(stdout+stderr, "SECONDARY-SECRET") {
		t.Fatalf("output leaked TURING_DS4_API_KEY: stdout=%q stderr=%q", stdout, stderr)
	}

	// Auth failure on secondary ds4 must name TURING_DS4_API_KEY and never leak the key.
	ds4.requireKey = "different-key"
	code, stdout, stderr = runCheckEngine(t, primary,
		"TURING_DS4_URL="+ds4.url(),
		"TURING_DS4_MODEL=deepseek-v4-flash",
		"TURING_DS4_API_KEY="+ds4Key,
		"TURING_CHECK_ENGINE_ID=ds4",
	)
	if code != 1 || !strings.Contains(stderr, "engine ds4:") || !strings.Contains(stderr, "TURING_DS4_API_KEY") {
		t.Fatalf("code = %d, stdout = %q, stderr = %q; want exit 1 naming engine ds4 and TURING_DS4_API_KEY", code, stdout, stderr)
	}
	if strings.Contains(stdout+stderr, "SECONDARY-SECRET") {
		t.Fatalf("failure output leaked TURING_DS4_API_KEY: stdout=%q stderr=%q", stdout, stderr)
	}
}

func TestCheckEngineTargetsSecondaryOllama(t *testing.T) {
	primary := newFakeEngine(t, llm.LocalEngineOpenAI)
	primary.engine = llm.LocalEngineDS4
	primary.server.Close() // Primary ds4 is stopped; targeting ollama must not touch it.

	ollama := newFakeEngine(t, llm.LocalEngineOllama, "llama3:latest")
	ollama.model = "llama3"

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	h := &offlineHarness{t: t, orchestrator: listener.(*net.TCPListener), engineURL: primary.server.URL + "/v1"}
	environ := append(h.environ(),
		"TURING_LOCAL_ENGINE=ds4",
		"TURING_LOCAL_MODEL=deepseek-chat",
		"TURING_OLLAMA_URL="+ollama.url(),
		"TURING_OLLAMA_MODEL=llama3",
		"TURING_CHECK_ENGINE_ID=ollama",
	)
	var stdout, stderr bytes.Buffer
	code := servicecmd.Main([]string{"check-engine"}, environ, checks, failServe(t), &stdout, &stderr)
	h.assertNothingDialed()
	if code != 0 || stderr.Len() != 0 {
		t.Fatalf("code = %d, stdout = %q, stderr = %q; want 0", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stdout.String(), "==> Checking local engine ollama (secondary, "+ollama.url()+", model llama3)\n") {
		t.Fatalf("stdout missing ollama header:\n%s", stdout.String())
	}
	if len(primary.recorded()) != 0 {
		t.Fatalf("primary ds4 saw %d requests when targeting secondary ollama", len(primary.recorded()))
	}

	// Missing model on secondary ollama must name TURING_OLLAMA_MODEL.
	environ = append(environ, "TURING_OLLAMA_MODEL=missing-model")
	stdout.Reset()
	stderr.Reset()
	code = servicecmd.Main([]string{"check-engine"}, environ, checks, failServe(t), &stdout, &stderr)
	if code != 1 || !strings.Contains(stderr.String(), "TURING_OLLAMA_MODEL") || !strings.Contains(stderr.String(), "ollama pull missing-model") {
		t.Fatalf("code = %d, stderr = %q; want TURING_OLLAMA_MODEL and ollama pull hint", code, stderr.String())
	}
}

func TestCheckEngineAllChecksEveryConfiguredEngineInOrder(t *testing.T) {
	t.Run("all engines healthy in deterministic default-then-secondary order", func(t *testing.T) {
		primary := newFakeEngine(t, llm.LocalEngineOpenAI, "custom-model")
		primary.model = "custom-model"
		ds4 := newFakeEngine(t, llm.LocalEngineOpenAI, "deepseek-chat")
		ollama := newFakeEngine(t, llm.LocalEngineOllama, "qwen2.5:7b")

		code, stdout, stderr := runCheckEngine(t, primary,
			"TURING_DS4_URL="+ds4.url(),
			"TURING_DS4_MODEL=deepseek-chat",
			"TURING_OLLAMA_URL="+ollama.url(),
			"TURING_OLLAMA_MODEL=qwen2.5:7b",
			"TURING_CHECK_ENGINE_ID=all",
		)
		if code != 0 || stderr != "" {
			t.Fatalf("code = %d, stdout = %q, stderr = %q; want 0", code, stdout, stderr)
		}
		hOpenAI := strings.Index(stdout, "==> Checking local engine openai (default,")
		hDS4 := strings.Index(stdout, "==> Checking local engine ds4 (secondary,")
		hOllama := strings.Index(stdout, "==> Checking local engine ollama (secondary,")
		if hOpenAI < 0 || hDS4 <= hOpenAI || hOllama <= hDS4 {
			t.Fatalf("headers out of order (openai=%d, ds4=%d, ollama=%d):\n%s", hOpenAI, hDS4, hOllama, stdout)
		}
		if !strings.HasSuffix(stdout, "the engine is usable for Turing\n") {
			t.Fatalf("stdout missing final success line:\n%s", stdout)
		}
	})

	t.Run("all fails when any engine fails while still checking remaining engines", func(t *testing.T) {
		primary := newFakeEngine(t, llm.LocalEngineOllama)
		primary.server.Close() // Primary fails at step 1.
		ds4 := newFakeEngine(t, llm.LocalEngineOpenAI, "deepseek-chat")

		code, stdout, stderr := runCheckEngine(t, primary,
			"TURING_DS4_URL="+ds4.url(),
			"TURING_DS4_MODEL=deepseek-chat",
			"TURING_CHECK_ENGINE_ID=all",
		)
		if code != 1 {
			t.Fatalf("code = %d, want 1; stdout:\n%s\nstderr:\n%s", code, stdout, stderr)
		}
		if !strings.Contains(stdout, "==> Checking local engine ollama (default,") ||
			!strings.Contains(stdout, "FAILED: step 1/4 (reachable) failed:") ||
			!strings.Contains(stdout, "==> Checking local engine ds4 (secondary,") ||
			!strings.Contains(stdout, "4/4 tool calling: ok\n") {
			t.Fatalf("stdout should show ollama failure and ds4 success:\n%s", stdout)
		}
		if !strings.Contains(stderr, "engine ollama:") {
			t.Fatalf("stderr = %q, want failing engine ollama named", stderr)
		}
		if strings.Contains(stderr, "engine ds4:") {
			t.Fatalf("stderr = %q, ds4 succeeded so must not appear in failures", stderr)
		}
	})

	t.Run("all checks both when primary passes and secondary fails", func(t *testing.T) {
		primary := newFakeEngine(t, llm.LocalEngineOllama)
		ds4 := newFakeEngine(t, llm.LocalEngineOpenAI, "deepseek-chat")
		ds4.server.Close() // Secondary fails at step 1.

		code, stdout, stderr := runCheckEngine(t, primary,
			"TURING_DS4_URL="+ds4.url(),
			"TURING_DS4_MODEL=deepseek-chat",
			"TURING_CHECK_ENGINE_ID=all",
		)
		if code != 1 {
			t.Fatalf("code = %d, want 1; stdout:\n%s\nstderr:\n%s", code, stdout, stderr)
		}
		if !strings.Contains(stdout, "==> Checking local engine ollama (default,") ||
			!strings.Contains(stdout, "4/4 tool calling: ok\n") ||
			!strings.Contains(stdout, "==> Checking local engine ds4 (secondary,") ||
			!strings.Contains(stdout, "FAILED: step 1/4 (reachable) failed:") {
			t.Fatalf("stdout should show ollama success and ds4 failure:\n%s", stdout)
		}
		if !strings.Contains(stderr, "engine ds4:") || !strings.Contains(stderr, "TURING_DS4_URL") {
			t.Fatalf("stderr = %q, want failing secondary ds4 and TURING_DS4_URL", stderr)
		}
		if strings.Contains(stderr, "engine ollama:") {
			t.Fatalf("stderr = %q, primary ollama succeeded so must not appear in failures", stderr)
		}
	})
}

func TestCheckEngineTargetsDefaultExplicitlyAndNormalizesEngineID(t *testing.T) {
	t.Run("explicit default engine prints default header", func(t *testing.T) {
		primary := newFakeEngine(t, llm.LocalEngineOllama)
		code, stdout, stderr := runCheckEngine(t, primary, "TURING_CHECK_ENGINE_ID=ollama")
		if code != 0 || stderr != "" {
			t.Fatalf("code = %d, stdout = %q, stderr = %q; want 0", code, stdout, stderr)
		}
		if !strings.Contains(stdout, "==> Checking local engine ollama (default, "+primary.url()+", model "+primary.model+")\n") {
			t.Fatalf("stdout missing default header:\n%s", stdout)
		}
	})

	t.Run("mixed case and surrounding whitespace are normalized", func(t *testing.T) {
		primary := newFakeEngine(t, llm.LocalEngineOllama)
		ds4 := newFakeEngine(t, llm.LocalEngineOpenAI, "deepseek-chat")
		code, stdout, stderr := runCheckEngine(t, primary,
			"TURING_DS4_URL="+ds4.url(),
			"TURING_CHECK_ENGINE_ID=  DS4 \t",
		)
		if code != 0 || stderr != "" {
			t.Fatalf("code = %d, stdout = %q, stderr = %q; want 0", code, stdout, stderr)
		}
		if !strings.Contains(stdout, "==> Checking local engine ds4 (secondary, "+ds4.url()+", model deepseek-chat)\n") {
			t.Fatalf("stdout missing normalized ds4 header:\n%s", stdout)
		}
	})

	t.Run("secondary ollama model_auth_failed names TURING_OLLAMA_URL, not TURING_LOCAL_ENGINE_API_KEY", func(t *testing.T) {
		probe := &engineProbe{
			engine:     llm.LocalEngineOllama,
			isDefault:  false,
			urlKey:     "TURING_OLLAMA_URL",
			modelKey:   "TURING_OLLAMA_MODEL",
			apiKeyEnv:  "",
			contextKey: "TURING_OLLAMA_CONTEXT_WINDOW_TOKENS",
			baseURL:    "http://127.0.0.1:11434",
			model:      "qwen2.5:7b",
			provider: stubProvider{events: []llm.StreamEvent{
				{Type: "error", Code: "model_auth_failed", Message: "401 unauthorized"},
			}},
		}
		_, err := probe.streaming(context.Background())
		if err == nil || !strings.Contains(err.Error(), "TURING_OLLAMA_URL") || strings.Contains(err.Error(), "TURING_LOCAL_ENGINE_API_KEY") {
			t.Fatalf("streaming err = %v, want TURING_OLLAMA_URL without TURING_LOCAL_ENGINE_API_KEY", err)
		}
	})
}

func TestCheckEngineRejectsUnconfiguredOrUnknownEngineID(t *testing.T) {
	tests := []struct {
		name     string
		target   string
		wantText []string
	}{
		{"unconfigured ds4", "ds4", []string{`local engine "ds4" is not configured`, "configured local engines: ollama", "TURING_DS4_URL"}},
		{"unconfigured openai", "openai", []string{`local engine "openai" is not configured`, "TURING_LOCAL_ENGINE=openai"}},
		{"unknown engine id", "vllm", []string{"unknown TURING_CHECK_ENGINE_ID", "ollama, ds4, openai, or all", "configured local engines: ollama"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeEngine(t, llm.LocalEngineOllama)
			code, stdout, stderr := runCheckEngine(t, f, "TURING_CHECK_ENGINE_ID="+tt.target)
			if code != 1 || stdout != "" {
				t.Fatalf("code = %d, stdout = %q, stderr = %q; want 1 and empty stdout", code, stdout, stderr)
			}
			for _, want := range tt.wantText {
				if !strings.Contains(stderr, want) {
					t.Errorf("stderr = %q, want %q", stderr, want)
				}
			}
			if len(f.recorded()) != 0 {
				t.Fatalf("engine saw %d requests, want 0", len(f.recorded()))
			}
		})
	}
}
