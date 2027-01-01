package cli

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/envfile"
	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/host"
	"github.com/mcasillas17/TuringAgent/turing-backend/cmd/turing/internal/machine"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

// engineTimeout bounds one request for an engine's model list.
const engineTimeout = 3 * time.Second

const (
	engineOllama = "ollama"
	engineDS4    = "ds4"
	engineOpenAI = "openai"

	// These are the values the services fall back to when .env leaves a setting
	// empty.
	defaultEngineURL  = "http://host.docker.internal:11434"
	defaultLocalModel = "qwen2.5:7b"
	defaultDS4Model   = "deepseek-chat"
	defaultRemoteURL  = "https://api.openai.com/v1"

	dockerInternalHost = "host.docker.internal"
	loopback           = "127.0.0.1"
	maxModelListBytes  = 4 << 20

	engineURLKey = "TURING_LOCAL_ENGINE_URL"
)

// engineResult is what asking the local engine for its models found.
type engineResult struct {
	Engine string // "ollama" or "openai"
	// URL is the engine's address as the containers use it, without any
	// credentials in it.
	URL    string
	Model  string   // the model the runtime will ask for
	Models []string // the names the engine listed
	Listed bool     // Model is among Models
	// Alias is true when Model is not listed verbatim but is a known direct
	// compatibility alias for the discovered engine (such as ds4's
	// deepseek-chat against its listed DeepSeek V4/V4.1 IDs).
	Alias bool
	// Warning is set when the engine answers, but not where the containers
	// reach it.
	Warning string
	// Problem is one sentence, ending in the next step, when the engine could
	// not be asked or did not give a model list.
	Problem string
}

func (r engineResult) ok() bool { return r.Problem == "" }

// engineSettings is one local engine as the services resolve it from .env.
type engineSettings struct {
	engine, urlKey, url, modelKey, model, apiKey string
	secondary                                    bool
}

func engineUsesOpenAIProtocol(engine string) bool {
	return engine == engineOpenAI || engine == engineDS4
}

// resolveEngine reads the local engine's settings the way the runtime does:
// an empty engine is Ollama, an empty Ollama URL falls back to TURING_OLLAMA_URL,
// the deprecated OLLAMA_BASE_URL, and then to the usual address; ds4 falls back
// to TURING_DS4_URL and then to ds4's default address; an OpenAI-compatible
// engine has no usual address, so it must name one.
func resolveEngine(file *envfile.File) (engineSettings, error) {
	get := func(name string) string {
		value, _ := file.Get(name)
		return value
	}
	settings := engineSettings{
		engine:   get("TURING_LOCAL_ENGINE"),
		urlKey:   engineURLKey,
		modelKey: "TURING_LOCAL_MODEL",
		apiKey:   get("TURING_LOCAL_ENGINE_API_KEY"),
	}
	if settings.engine == "" {
		settings.engine = engineOllama
	}
	if settings.engine != engineOllama && settings.engine != engineDS4 && settings.engine != engineOpenAI {
		return settings, errors.New("TURING_LOCAL_ENGINE must be ollama, ds4, or openai; correct it in .env")
	}
	if settings.engine == engineDS4 && settings.apiKey == "" {
		settings.apiKey = get("TURING_DS4_API_KEY")
	}

	settings.url = get(settings.urlKey)
	switch settings.engine {
	case engineOllama:
		if settings.url == "" && get("TURING_OLLAMA_URL") != "" {
			settings.urlKey, settings.url = "TURING_OLLAMA_URL", get("TURING_OLLAMA_URL")
		} else if settings.url == "" && get("OLLAMA_BASE_URL") != "" {
			settings.urlKey, settings.url = "OLLAMA_BASE_URL", get("OLLAMA_BASE_URL")
		}
		if settings.url == "" {
			settings.url = defaultEngineURL
		}
	case engineDS4:
		if settings.url == "" && get("TURING_DS4_URL") != "" {
			settings.urlKey, settings.url = "TURING_DS4_URL", get("TURING_DS4_URL")
		}
		if settings.url == "" {
			settings.url = ds4EngineURL
		}
	case engineOpenAI:
		if settings.url == "" {
			return settings, errors.New("TURING_LOCAL_ENGINE_URL is required when TURING_LOCAL_ENGINE is openai; set it in .env")
		}
	}

	settings.model = get("TURING_LOCAL_MODEL")
	switch settings.engine {
	case engineDS4:
		if settings.model == "" {
			settings.model = get("TURING_DS4_MODEL")
		}
		if settings.model == "" {
			settings.model = defaultDS4Model
		}
	case engineOllama:
		if settings.model == "" {
			settings.model = get("TURING_OLLAMA_MODEL")
		}
		if settings.model == "" {
			settings.model = get("OLLAMA_MODEL")
		}
		if settings.model == "" {
			settings.model = defaultLocalModel
		}
	default:
		if settings.model == "" {
			settings.model = get("OLLAMA_MODEL")
		}
		if settings.model == "" {
			settings.model = defaultLocalModel
		}
	}
	return settings, nil
}

// resolveSecondaryEngines returns any side-by-side local engines configured
// alongside primary (TURING_DS4_URL and/or TURING_OLLAMA_URL) in the same
// deterministic order as the runtime (ds4, then ollama).
func resolveSecondaryEngines(file *envfile.File, primary engineSettings) []engineSettings {
	var secondary []engineSettings
	if primary.engine != engineDS4 {
		if ds4URL := envValue(file, "TURING_DS4_URL"); ds4URL != "" {
			secondary = append(secondary, engineSettings{
				engine:    engineDS4,
				urlKey:    "TURING_DS4_URL",
				url:       ds4URL,
				modelKey:  "TURING_DS4_MODEL",
				model:     cmp.Or(envValue(file, "TURING_DS4_MODEL"), defaultDS4Model),
				apiKey:    envValue(file, "TURING_DS4_API_KEY"),
				secondary: true,
			})
		}
	}
	if primary.engine != engineOllama {
		if ollamaURL := envValue(file, "TURING_OLLAMA_URL"); ollamaURL != "" {
			secondary = append(secondary, engineSettings{
				engine:    engineOllama,
				urlKey:    "TURING_OLLAMA_URL",
				url:       ollamaURL,
				modelKey:  "TURING_OLLAMA_MODEL",
				model:     cmp.Or(envValue(file, "TURING_OLLAMA_MODEL"), defaultLocalModel),
				secondary: true,
			})
		}
	}
	return secondary
}

// engineProbe asks the local engine for its models from this machine, at the
// address the containers use: host.docker.internal is this machine's loopback
// under Docker Desktop and Docker's bridge gateway on Linux. A URL the runtime
// refuses, or one naming localhost or a loopback address, is reported without
// asking anything.
func (e Env) engineProbe(ctx context.Context, file *envfile.File) engineResult {
	settings, err := resolveEngine(file)
	if err != nil {
		return engineResult{Engine: settings.engine, Model: settings.model, Problem: err.Error()}
	}
	return e.engineProbeSettings(ctx, settings)
}

func (e Env) engineProbeSettings(ctx context.Context, settings engineSettings) engineResult {
	result := engineResult{Engine: settings.engine, Model: settings.model}
	// The runtime refuses any URL ParseLocalEndpoint refuses, so asking it
	// would test an engine the runtime never uses, and could hand its key to
	// another machine.
	endpoint, err := egress.ParseLocalEndpoint(settings.url)
	var configured *url.URL
	if err == nil {
		configured, err = url.Parse(endpoint.Canonical)
	}
	if err != nil {
		if settings.secondary {
			result.Problem = fmt.Sprintf("the runtime refuses %s: it takes only an http or https URL on this machine, with no user, password, query or fragment, "+
				"and the containers reach this machine at %s; correct %s in .env to http://%s:PORT (with its path, such as /v1), then run ./turing status",
				settings.urlKey, dockerInternalHost, settings.urlKey, dockerInternalHost)
		} else {
			result.Problem = fmt.Sprintf("the runtime refuses %s: it takes only an http or https URL on this machine, with no user, password, query or fragment, "+
				"and the containers reach this machine at %s; run ./turing config set %s http://%s:PORT with the engine's port (and its path, such as /v1), then ./turing status",
				settings.urlKey, dockerInternalHost, engineURLKey, dockerInternalHost)
		}
		return result
	}
	result.URL = settings.url
	if namesTheContainer(configured.Hostname()) {
		instead := *configured
		instead.Host = joinHostPort(dockerInternalHost, configured.Port())
		if settings.secondary {
			result.Problem = fmt.Sprintf("%s names %s, which inside the runtime's container is the container itself, so the engine on this machine cannot be reached there; "+
				"set %s=%s in .env, then run ./turing status",
				settings.urlKey, configured.Hostname(), settings.urlKey, instead.String())
		} else {
			result.Problem = fmt.Sprintf("%s names %s, which inside the runtime's container is the container itself, so the engine on this machine cannot be reached there; "+
				"run ./turing config set %s %s, then ./turing status",
				settings.urlKey, configured.Hostname(), engineURLKey, instead.String())
		}
		return result
	}

	target, onLinuxBridge, err := e.hostTarget(ctx, configured.Hostname())
	var noIPv4 noIPv4GatewayError
	if errors.As(err, &noIPv4) {
		result.Problem = fmt.Sprintf("%v, which %s leads to on Linux; give the default bridge an IPv4 subnet (docker network inspect bridge shows it), then run ./turing status",
			noIPv4, dockerInternalHost)
		return result
	}
	if err != nil {
		result.Problem = fmt.Sprintf("could not find Docker's bridge gateway, which %s leads to on Linux (%s); check that Docker is running, then run ./turing status",
			dockerInternalHost, oneLine(err.Error()))
		return result
	}

	listed, failure := e.listModels(ctx, settings, configured, target)
	if failure == nil {
		result.Models = listed.models
		result.Listed = modelListed(settings.engine, settings.model, listed.models)
		if !result.Listed && engineUsesOpenAIProtocol(settings.engine) && len(listed.models) > 0 {
			label := engineLabel(settings.engine, configured.Port(), listed.owners)
			if (settings.engine == engineDS4 || label == labelDS4) && machine.IsDS4KnownAlias(settings.model) {
				result.Alias = true
			}
		}
		return result
	}

	if onLinuxBridge && failure.noAnswer {
		if _, again := e.listModels(ctx, settings, configured, loopback); again == nil {
			if settings.secondary {
				result.Warning = fmt.Sprintf("the %s engine listens only on %s, which the containers cannot reach: it answered there but not on %s, where they reach this machine; %s",
					settings.engine, loopback, target, bindAdvice(settings.engine, target))
				result.Problem = fmt.Sprintf("the %s engine %s, though it answers on %s (the fix is under Warnings); then run ./turing status", settings.engine, failure.clause, loopback)
			} else {
				result.Warning = fmt.Sprintf("the engine listens only on %s, which the containers cannot reach: it answered there but not on %s, where they reach this machine; %s",
					loopback, target, bindAdvice(settings.engine, target))
				result.Problem = fmt.Sprintf("the engine %s, though it answers on %s (the fix is under Warnings); then run ./turing status", failure.clause, loopback)
			}
			return result
		}
	}
	if settings.secondary {
		result.Problem = fmt.Sprintf("the %s engine %s; start it on this machine, or correct or remove %s in .env, then run ./turing status",
			settings.engine, failure.clause, settings.urlKey)
	} else {
		result.Problem = fmt.Sprintf("the engine %s; start it on this machine, or correct TURING_LOCAL_ENGINE and %s in .env, then run ./turing status",
			failure.clause, settings.urlKey)
	}
	return result
}

// hostTarget is the address this machine asks to reach what a container
// reaches at name. host.docker.internal is this machine's loopback under
// Docker Desktop, and the default bridge's gateway on Linux, which is looked
// up; onLinuxBridge says it was. Any other name is asked as it is.
func (e Env) hostTarget(ctx context.Context, name string) (target string, onLinuxBridge bool, err error) {
	switch {
	case name == dockerInternalHost && e.GOOS == "linux":
		target, err = e.BridgeGateway(ctx)
		return target, true, err
	case name == dockerInternalHost:
		return loopback, false, nil
	default:
		return name, false, nil
	}
}

// containerEngineURL is raw as the containers reach it. A URL naming this
// machine as localhost, 127.0.0.1 or [::1] names the container itself from
// inside one, so it is rewritten to host.docker.internal, keeping the port and
// path. The result is the canonical form of an address the runtime accepts:
// an http or https URL on this machine with no user, password, query or
// fragment. Anything else is refused, and the error never repeats raw, which
// can carry a password.
func containerEngineURL(raw string) (string, error) {
	endpoint, err := egress.ParseLocalEndpoint(raw)
	if err != nil {
		return "", errEngineURLRefused
	}
	parsed, err := url.Parse(endpoint.Canonical)
	if err != nil {
		return "", errEngineURLRefused
	}
	switch strings.ToLower(parsed.Hostname()) {
	case "localhost", "127.0.0.1", "::1":
		parsed.Host = joinHostPort(dockerInternalHost, parsed.Port())
	}
	endpoint, err = egress.ParseLocalEndpoint(parsed.String())
	if err != nil {
		return "", errEngineURLRefused
	}
	rewritten, err := url.Parse(endpoint.Canonical)
	if err != nil {
		return "", errEngineURLRefused
	}
	if namesTheContainer(rewritten.Hostname()) {
		return "", errEngineURLNamesTheContainer
	}
	return endpoint.Canonical, nil
}

var (
	errEngineURLRefused = errors.New("the runtime takes only an http or https URL on this machine, with no user, password, query or fragment, " +
		"such as http://" + dockerInternalHost + ":PORT with the engine's port (and its path, such as /v1); localhost and 127.0.0.1 are rewritten to " + dockerInternalHost)
	errEngineURLNamesTheContainer = errors.New("that address is this machine's loopback, which inside the runtime's container is the container itself; " +
		"use localhost, 127.0.0.1 or " + dockerInternalHost + " instead")
)

// namesTheContainer reports whether host, as ParseLocalEndpoint leaves it, is
// localhost or a loopback address, which inside a container is the container.
func namesTheContainer(host string) bool {
	if host == "localhost" {
		return true
	}
	address, err := netip.ParseAddr(host)
	return err == nil && address.Unmap().IsLoopback()
}

// bindAdvice is how to make the engine listen on address. Ollama has no
// listen flag: it reads OLLAMA_HOST. ds4's server takes --host.
func bindAdvice(engine, address string) string {
	if engine == engineOllama {
		return fmt.Sprintf("set OLLAMA_HOST=%s for the Ollama service (for example with sudo systemctl edit ollama) and restart it", address)
	}
	return fmt.Sprintf("start it with --host %s", address)
}

// engineFailure is why the engine's model list could not be had. clause
// finishes the sentence "the engine ..."; noAnswer is true when nothing
// answered at all, as opposed to an answer that was not a model list.
type engineFailure struct {
	clause   string
	noAnswer bool
}

// modelListing is what an engine's model-list endpoint returned: the model
// names and, for OpenAI-compatible servers, any non-empty owned_by values
// reported alongside them (such as "ds4.c" from ds4-server).
type modelListing struct {
	models []string
	owners []string
}

// listModels asks the engine at address for its models.
func (e Env) listModels(ctx context.Context, settings engineSettings, configured *url.URL, address string) (modelListing, *engineFailure) {
	probe := *configured
	probe.Host = joinHostPort(address, configured.Port())
	base := strings.TrimRight(configured.Path, "/")
	if settings.engine == engineOllama {
		probe.Path = base + "/api/tags"
	} else {
		probe.Path = base + "/models"
	}
	probe.RawPath, probe.RawQuery, probe.Fragment = "", "", ""
	shown := withoutCredentials(&probe)

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, probe.String(), nil)
	if err != nil {
		return modelListing{}, &engineFailure{clause: fmt.Sprintf("could not be asked at %s", shown)}
	}
	request.Header.Set("Accept", "application/json")
	if engineUsesOpenAIProtocol(settings.engine) && settings.apiKey != "" {
		request.Header.Set("Authorization", "Bearer "+settings.apiKey)
	}

	response, err := e.EngineClient.Do(request)
	if err != nil {
		cause, timedOut := requestCause(err)
		if timedOut {
			return modelListing{}, &engineFailure{clause: fmt.Sprintf("did not answer in time at %s", shown), noAnswer: true}
		}
		return modelListing{}, &engineFailure{clause: fmt.Sprintf("did not answer at %s (%s)", shown, cause), noAnswer: true}
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return modelListing{}, &engineFailure{clause: fmt.Sprintf("answered HTTP %d at %s", response.StatusCode, shown)}
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxModelListBytes))
	if err != nil {
		return modelListing{}, &engineFailure{clause: fmt.Sprintf("did not finish answering at %s", shown)}
	}
	listed, ok := parseModelList(settings.engine, body)
	if !ok {
		return modelListing{}, &engineFailure{clause: fmt.Sprintf("did not answer with a model list at %s", shown)}
	}
	return listed, nil
}

// parseModelList reads the names (and optional owned_by metadata) out of
// Ollama's /api/tags or an OpenAI-compatible /models answer. ok is false for
// anything else.
func parseModelList(engine string, body []byte) (listed modelListing, ok bool) {
	if engine == engineOllama {
		var list struct {
			Models *[]struct{ Name, Model string } `json:"models"`
		}
		if json.Unmarshal(body, &list) != nil || list.Models == nil {
			return modelListing{}, false
		}
		for _, entry := range *list.Models {
			listed.models = append(listed.models, cmp.Or(entry.Name, entry.Model))
		}
		return listed, true
	}
	var list struct {
		Data *[]struct {
			ID      string          `json:"id"`
			OwnedBy json.RawMessage `json:"owned_by"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &list) != nil || list.Data == nil {
		return modelListing{}, false
	}
	for _, entry := range *list.Data {
		listed.models = append(listed.models, entry.ID)
		if owner := optionalJSONString(entry.OwnedBy); owner != "" && !slices.Contains(listed.owners, owner) {
			listed.owners = append(listed.owners, owner)
		}
	}
	return listed, true
}

func optionalJSONString(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var value string
	if json.Unmarshal(raw, &value) != nil {
		return ""
	}
	return strings.TrimSpace(value)
}

// modelListed reports whether the engine lists want. Ollama also lists an
// untagged name as its latest tag; registry ports before the last slash are
// not tags.
func modelListed(engine, want string, models []string) bool {
	if slices.Contains(models, want) {
		return true
	}
	if engine == engineOllama {
		untagged := !strings.Contains(want[strings.LastIndex(want, "/")+1:], ":")
		return untagged && slices.Contains(models, want+":latest")
	}
	return false
}

// requestCause is why a request failed, without the client's wrapper around
// the URL, and whether it ran out of time.
func requestCause(err error) (cause string, timedOut bool) {
	var timeout interface{ Timeout() bool }
	if errors.As(err, &timeout) && timeout.Timeout() {
		return "", true
	}
	var wrapped *url.Error
	if errors.As(err, &wrapped) {
		err = wrapped.Err
	}
	return oneLine(err.Error()), false
}

// withoutCredentials is u as text with any user and password left out.
func withoutCredentials(u *url.URL) string {
	plain := *u
	plain.User = nil
	return plain.String()
}

// joinHostPort is host and port as a URL's host, which brackets an IPv6 host
// even when there is no port.
func joinHostPort(address, port string) string {
	if port != "" {
		return net.JoinHostPort(address, port)
	}
	if strings.Contains(address, ":") {
		return "[" + address + "]"
	}
	return address
}

// oneLine folds every run of whitespace, newlines included, into one space.
func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// noIPv4GatewayError is Docker answering, but with no IPv4 gateway for its
// default bridge: host.docker.internal resolves to the IPv4 one.
type noIPv4GatewayError struct {
	reported []string
}

func (e noIPv4GatewayError) Error() string {
	if len(e.reported) == 0 {
		return "docker reports no gateway for its bridge network"
	}
	return fmt.Sprintf("docker reports no IPv4 gateway for its bridge network (only %s)", strings.Join(e.reported, " "))
}

// dockerBridgeGateway returns a lookup of the address of Docker's default
// bridge network, which is where host.docker.internal leads on Linux. A bridge
// with both IPv4 and IPv6 subnets lists both gateways; the IPv4 one is the
// one host-gateway resolves to.
func dockerBridgeGateway(runner host.Runner, backendDir string, environ []string) func(context.Context) (string, error) {
	return func(ctx context.Context) (string, error) {
		var stdout, stderr bytes.Buffer
		code, err := runner.Run(ctx, host.Command{
			Dir:    backendDir,
			Name:   "docker",
			Args:   []string{"network", "inspect", "bridge", "--format", "{{range .IPAM.Config}}{{.Gateway}} {{end}}"},
			Env:    environ,
			Stdout: &stdout,
			Stderr: &stderr,
		})
		switch {
		case err != nil:
			return "", fmt.Errorf("could not run docker: %w", err)
		case code != 0:
			return "", fmt.Errorf("docker network inspect bridge exited %d: %s", code, oneLine(stderr.String()))
		}
		fields := strings.Fields(stdout.String())
		var first netip.Addr
		for _, field := range fields {
			address, err := netip.ParseAddr(field)
			if err != nil {
				return "", fmt.Errorf("docker reports %q as its bridge gateway, which is not an address", field)
			}
			if address.Is4() && !first.IsValid() {
				first = address
			}
		}
		if !first.IsValid() {
			return "", noIPv4GatewayError{reported: fields}
		}
		return first.String(), nil
	}
}
