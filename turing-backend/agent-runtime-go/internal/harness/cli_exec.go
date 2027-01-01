package harness

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

type cliLineParser func(ctx context.Context, line []byte, emitter *eventEmitter, redactor *SecretRedactor) (terminal bool, err error)

type cliExecPlan struct {
	Args          []string
	EnvOverrides  map[string]string
	StdinData     []byte
	ParseLine     cliLineParser
	FallbackError func() string
	CleanupConfig func()
}

func runCLIExec(
	ctx context.Context,
	opts ClientOptions,
	profile Profile,
	req RunRequest,
	prepare func(cfgDir string) (cliExecPlan, error),
) (<-chan RunEvent, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := profile.Validate(); err != nil {
		return nil, err
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	if profile.Transport != TransportCLIExec {
		return nil, fmt.Errorf("CLI executor does not support transport %q", profile.Transport)
	}
	mode, err := NormalizeGovernanceMode(req.GovernanceMode)
	if err != nil {
		return nil, err
	}
	if mode == GovernanceTuringMCPOnly && !profile.SupportsTuringMCPOnly {
		return nil, fmt.Errorf("profile %q does not support %s governance mode", profile.ProfileID, GovernanceTuringMCPOnly)
	}
	req.GovernanceMode = mode

	resolvedCmd, err := profile.ResolveCommand(opts.LookPath)
	if err != nil {
		return nil, err
	}

	var cleanups []func()
	runCleanups := func() {
		for i := len(cleanups) - 1; i >= 0; i-- {
			if cleanups[i] != nil {
				cleanups[i]()
			}
		}
	}

	workDir := profile.WorkDir
	if workDir != "" {
		if err := ValidateWorkDir(workDir); err != nil {
			return nil, err
		}
	} else {
		var cleanupWork func()
		workDir, cleanupWork, err = NewEphemeralDir("turing-cli-work")
		if err != nil {
			return nil, err
		}
		cleanups = append(cleanups, cleanupWork)
	}

	cfgDir, cleanupCfg, err := NewEphemeralDir("turing-cli-cfg")
	if err != nil {
		runCleanups()
		return nil, err
	}
	cleanups = append(cleanups, cleanupCfg)

	plan, err := prepare(cfgDir)
	if err != nil {
		runCleanups()
		return nil, err
	}
	if plan.CleanupConfig != nil {
		cleanups = append(cleanups, plan.CleanupConfig)
	}

	env, envSecrets, err := BuildScrubbedEnv(profile, opts.EnvLookup, plan.EnvOverrides)
	if err != nil {
		runCleanups()
		return nil, err
	}
	redactor := buildRunRedactor(req, envSecrets)

	runTimeout := req.EffectiveTimeout(profile)
	runCtx, cancelRun := context.WithTimeout(ctx, runTimeout)

	proc, err := StartProcess(runCtx, ProcessConfig{
		Command:             resolvedCmd,
		Args:                plan.Args,
		Dir:                 workDir,
		Env:                 env,
		GracePeriod:         opts.GracePeriod,
		PostExitDrain:       opts.PostExitDrain,
		MaxLineBytes:        opts.MaxLineBytes,
		MaxTotalOutputBytes: opts.MaxTotalOutputBytes,
		MaxStderrBytes:      opts.MaxStderrBytes,
	})
	if err != nil {
		cancelRun()
		runCleanups()
		return nil, errors.New(redactor.RedactAndTruncate(err.Error(), MaxErrorMessageBytes))
	}

	out := make(chan RunEvent, 32)
	emitter := newEventEmitter(ctx, out)
	go func() {
		defer close(out)
		defer cancelRun()
		defer runCleanups()

		// Feed prompt via stdin asynchronously so prompts larger than the OS
		// pipe buffer cannot deadlock a child that writes early output lines.
		stdinDone := make(chan struct{})
		go func() {
			defer close(stdinDone)
			defer proc.CloseStdin()
			if len(plan.StdinData) > 0 {
				_ = proc.WriteStdin(plan.StdinData)
			}
		}()

		var readErr error

		for {
			line, err := proc.ReadLine()
			trimmed := bytes.TrimSpace(line)
			if len(trimmed) > 0 {
				terminal, parseErr := plan.ParseLine(runCtx, trimmed, emitter, redactor)
				if parseErr != nil {
					proc.Terminate()
					<-stdinDone
					_ = proc.Wait()
					emitProcessFailure(emitter, runCtx, proc, redactor, ErrCodeProtocolError, parseErr.Error(), false)
					return
				}
				if terminal || emitter.TerminalSent() {
					break
				}
			}
			if err != nil {
				if !errors.Is(err, io.EOF) {
					readErr = err
				}
				break
			}
		}

		proc.CloseStdin()
		<-stdinDone
		if emitter.TerminalSent() {
			// A terminal event was already delivered. Give the child a short
			// window to exit cleanly on its own; if it lingers or blocks
			// writing trailing output, terminate its process group promptly so
			// the channel and temp config dir do not stay open until run timeout.
			select {
			case <-proc.Done():
			case <-time.After(150 * time.Millisecond):
				proc.Terminate()
			}
			_ = proc.Wait()
			return
		}
		exit := proc.Wait()

		if readErr != nil {
			emitReadError(emitter, runCtx, proc, redactor, readErr)
			return
		}
		if exit.TimedOut || errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			emitter.EmitTerminal(RunEvent{
				Type:      EventTypeError,
				Code:      ErrCodeTimeout,
				Message:   "harness execution timed out",
				Retryable: true,
			})
			return
		}
		if exit.Cancelled || runCtx.Err() != nil {
			emitter.EmitTerminal(RunEvent{
				Type:    EventTypeError,
				Code:    ErrCodeCancelled,
				Message: "harness execution cancelled",
			})
			return
		}
		if exit.OutputLimitExceeded {
			emitter.EmitTerminal(RunEvent{
				Type:    EventTypeError,
				Code:    ErrCodeOutputLimitExceeded,
				Message: "harness output exceeded safety limit",
			})
			return
		}
		if exit.ExitCode != 0 {
			msg := fmt.Sprintf("harness exited with status %d", exit.ExitCode)
			if plan.FallbackError != nil {
				if fallback := strings.TrimSpace(plan.FallbackError()); fallback != "" {
					msg += ": " + fallback
				}
			}
			if stderr := strings.TrimSpace(exit.Stderr); stderr != "" {
				msg += ": " + stderr
			}
			emitter.EmitTerminal(RunEvent{
				Type:    EventTypeError,
				Code:    ErrCodeProcessFailed,
				Message: redactor.RedactAndTruncate(msg, MaxErrorMessageBytes),
			})
			return
		}
		msg := "harness exited cleanly without emitting a terminal result event"
		if plan.FallbackError != nil {
			if fallback := strings.TrimSpace(plan.FallbackError()); fallback != "" {
				msg = fallback
			}
		}
		emitter.EmitTerminal(RunEvent{
			Type:    EventTypeError,
			Code:    ErrCodePrematureEOF,
			Message: redactor.RedactAndTruncate(msg, MaxErrorMessageBytes),
		})
	}()

	return out, nil
}

// writeStandardMCPConfigJSON writes Turing's loopback MCP server configuration
// (including its scoped bearer token) into a mode-0600 file inside an ephemeral
// mode-0700 directory so the token never appears in process argv.
func writeStandardMCPConfigJSON(cfgDir string, bridge *MCPBridgeConfig) (string, error) {
	if bridge == nil {
		return "", nil
	}
	serverName := bridge.NormalizedServerName()
	doc := map[string]any{
		"mcpServers": map[string]any{
			serverName: map[string]any{
				"type": "http",
				"url":  bridge.EndpointURL,
				"headers": map[string]string{
					"Authorization": "Bearer " + bridge.BearerToken,
				},
			},
		},
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal mcp config: %w", err)
	}
	return WriteSecretFile(cfgDir, "mcp-config.json", raw)
}
