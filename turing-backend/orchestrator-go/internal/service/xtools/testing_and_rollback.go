package xtools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/auth"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	xtoolrt "github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/xtools"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const testRunAggregateTimeout = 60 * time.Second

type preparedTestCase struct {
	name                   string
	inputJSON              []byte
	expectedExitCode       int
	expectedStdoutContains string
}

// TestXToolCandidate runs bounded owner-supplied fixture inputs against a
// staged tool candidate inside the configured isolated sandbox with no
// approvals consumed and strict stdout/stderr/timeout caps, persisting the
// redacted summary bound to the candidate's exact source_sha256 and updated_at.
func (s *Server) TestXToolCandidate(ctx context.Context, req *turingv1.TestXToolCandidateRequest) (*turingv1.TestXToolCandidateResponse, error) {
	if req == nil || strings.TrimSpace(req.GetCandidateId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "candidate_id is required")
	}
	expectedHash := strings.ToLower(strings.TrimSpace(req.GetSourceSha256()))
	if expectedHash == "" {
		return nil, status.Error(codes.InvalidArgument, "source_sha256 is required to run sandbox tests")
	}
	if !s.enabled {
		return nil, status.Error(codes.FailedPrecondition, "sandboxed executable tools are disabled (set TURING_XTOOLS_ENABLED=true)")
	}
	if s.runner == nil {
		return nil, status.Error(codes.FailedPrecondition, "xtools runner is not configured")
	}
	if !s.networkIsolated() && !req.GetAllowUnisolatedSubprocess() {
		return nil, status.Error(codes.FailedPrecondition, "sandbox tests require isolated container mode (TURING_XTOOLS_SANDBOX_MODE=container) or explicit allow_unisolated_subprocess acknowledgement")
	}

	candidateID := strings.TrimSpace(req.GetCandidateId())
	candidate, err := s.repo.GetXToolCandidate(ctx, candidateID)
	if err != nil {
		return nil, mapCandidateError(err, "read tool candidate failed")
	}
	if !xtoolrt.EqualSHA256(candidate.SourceSHA256, expectedHash) {
		return nil, status.Error(codes.FailedPrecondition, repository.ErrXToolHashMismatch.Error())
	}
	rt := xtoolrt.Runtime(candidate.Runtime)
	if !s.runner.SupportsRuntime(rt) {
		return nil, status.Errorf(codes.FailedPrecondition, "runtime %s is not available in the active sandbox", candidate.Runtime)
	}

	cases, err := prepareTestCases(candidate.InputSchemaJSON, req.GetTestCases())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	timeoutMS, err := xtoolrt.ClampTimeoutMS(candidate.TimeoutMS, s.maxTimeoutMS())
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}
	maxOutputBytes, err := xtoolrt.ClampMaxOutputBytes(candidate.MaxOutputBytes, s.maxOutputBytes())
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}

	runCtx, cancelRun := context.WithTimeout(ctx, testRunAggregateTimeout)
	defer cancelRun()

	results := make([]*turingv1.XToolTestCaseResult, 0, len(cases))
	previewSections := make([]string, 0, len(cases))
	var passedCount, failedCount int
	var totalDurationMS int64
	summaryExitCode := 0
	sawFailureExit := false

	actorType, actorID := auth.ActorFromContext(ctx)
	executedAny := false
	auditStatus := "error"
	defer func() {
		if !executedAny {
			return
		}
		s.record(ctx, "", actorType, actorID, "xtool.candidate.tested", candidate.CandidateID, map[string]any{
			"toolName":        candidate.ToolName(),
			"runtime":         candidate.Runtime,
			"sourceSha256":    candidate.SourceSHA256,
			"status":          auditStatus,
			"durationMs":      totalDurationMS,
			"sandboxMode":     s.sandboxMode(),
			"networkIsolated": s.networkIsolated(),
			"passedCount":     passedCount,
			"failedCount":     failedCount,
		})
	}()

	for _, tc := range cases {
		if runCtx.Err() != nil {
			if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
				auditStatus = "timed_out"
				return nil, status.Error(codes.DeadlineExceeded, "sandbox test suite exceeded aggregate time limit")
			}
			auditStatus = "cancelled"
			return nil, status.Error(codes.Canceled, "sandbox test suite was cancelled")
		}
		executedAny = true
		execRes, execErr := s.runner.Execute(runCtx, xtoolrt.ExecRequest{
			CandidateID:          candidate.CandidateID,
			ToolName:             candidate.ToolName(),
			Runtime:              rt,
			SourceCode:           candidate.SourceCode,
			ExpectedSourceSHA256: candidate.SourceSHA256,
			DeclaredEnv:          candidate.DeclaredEnv,
			InputJSON:            tc.inputJSON,
			TimeoutMS:            timeoutMS,
			MaxOutputBytes:       maxOutputBytes,
		})
		if execErr != nil {
			log.Printf("xtool %s (%s) sandbox test infrastructure error on case %q: %v", candidate.ToolName(), candidate.CandidateID, tc.name, execErr)
			auditStatus = "error"
			return nil, status.Error(codes.FailedPrecondition, "sandbox test execution failed")
		}
		if ctx.Err() != nil || execRes.Outcome == xtoolrt.OutcomeCancelled {
			auditStatus = "cancelled"
			return nil, status.Error(codes.Canceled, "sandbox test suite was cancelled")
		}

		totalDurationMS += max(execRes.DurationMS, 0)
		casePassed, failureReason := evaluateTestCase(execRes, tc.expectedExitCode, tc.expectedStdoutContains)
		if casePassed {
			passedCount++
			if !sawFailureExit {
				summaryExitCode = execRes.ExitCode
			}
		} else {
			failedCount++
			if !sawFailureExit {
				summaryExitCode = execRes.ExitCode
				sawFailureExit = true
			}
		}

		stdoutPreview := xtoolrt.RedactOutputPreview(execRes.Stdout, xtoolrt.MaxTestOutputPreviewBytes)
		stderrPreview := xtoolrt.RedactOutputPreview(execRes.Stderr, xtoolrt.MaxTestOutputPreviewBytes)
		results = append(results, &turingv1.XToolTestCaseResult{
			Name:            tc.name,
			Passed:          casePassed,
			Outcome:         string(execRes.Outcome),
			ExitCode:        int32(execRes.ExitCode),
			DurationMs:      execRes.DurationMS,
			StdoutPreview:   stdoutPreview,
			StderrPreview:   stderrPreview,
			OutputTruncated: execRes.OutputTruncated,
			FailureReason:   failureReason,
		})

		combined := xtoolrt.FormatCombinedTestPreview(execRes.Stdout, execRes.Stderr, 512)
		if casePassed {
			if combined != "" {
				previewSections = append(previewSections, fmt.Sprintf("[%s] PASS: %s", tc.name, combined))
			} else {
				previewSections = append(previewSections, fmt.Sprintf("[%s] PASS (exit %d)", tc.name, execRes.ExitCode))
			}
		} else {
			if combined != "" {
				previewSections = append(previewSections, fmt.Sprintf("[%s] FAIL (%s): %s", tc.name, failureReason, combined))
			} else {
				previewSections = append(previewSections, fmt.Sprintf("[%s] FAIL (%s)", tc.name, failureReason))
			}
		}
	}

	allPassed := failedCount == 0 && passedCount > 0
	outputPreview := xtoolrt.RedactOutputPreview(strings.Join(previewSections, "\n"), xtoolrt.MaxTestOutputPreviewBytes)

	updated, err := s.repo.RecordXToolCandidateTest(ctx, repository.RecordXToolCandidateTestInput{
		CandidateID:       candidate.CandidateID,
		SourceSHA256:      candidate.SourceSHA256,
		ExpectedUpdatedAt: candidate.UpdatedAt,
		Passed:            allPassed,
		PassedCount:       passedCount,
		FailedCount:       failedCount,
		ExitCode:          summaryExitCode,
		DurationMS:        totalDurationMS,
		OutputPreview:     outputPreview,
		SandboxMode:       s.sandboxMode(),
		NetworkIsolated:   s.networkIsolated(),
	})
	if err != nil {
		if errors.Is(err, repository.ErrXToolHashMismatch) {
			auditStatus = "conflict"
		} else {
			auditStatus = "error"
		}
		return nil, mapCandidateError(err, "persist tool candidate test summary failed")
	}

	if allPassed {
		auditStatus = "passed"
	} else {
		auditStatus = "failed"
	}

	candidateProto := candidateToProto(updated)
	return &turingv1.TestXToolCandidateResponse{
		Candidate: candidateProto,
		Summary:   candidateProto.GetLastTestSummary(),
		Results:   results,
	}, nil
}

// ListXToolRevisions returns a bounded page of the immutable revision history
// for a candidate.
func (s *Server) ListXToolRevisions(ctx context.Context, req *turingv1.ListXToolRevisionsRequest) (*turingv1.ListXToolRevisionsResponse, error) {
	if req == nil || strings.TrimSpace(req.GetCandidateId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "candidate_id is required")
	}
	revs, hasMore, err := s.repo.ListXToolRevisions(ctx, strings.TrimSpace(req.GetCandidateId()), int(req.GetLimit()))
	if err != nil {
		return nil, mapCandidateError(err, "list tool candidate revisions failed")
	}
	out := make([]*turingv1.XToolRevision, 0, len(revs))
	for _, rev := range revs {
		out = append(out, revisionToProto(rev))
	}
	return &turingv1.ListXToolRevisionsResponse{
		Revisions: out,
		HasMore:   hasMore,
	}, nil
}

// RollbackXToolCandidate restores a prior immutable revision using
// compare-and-set on expected_current_source_sha256, leaves execution disabled
// by default, clears prior test passes, and appends a rolled_back revision.
func (s *Server) RollbackXToolCandidate(ctx context.Context, req *turingv1.RollbackXToolCandidateRequest) (*turingv1.RollbackXToolCandidateResponse, error) {
	if req == nil ||
		strings.TrimSpace(req.GetCandidateId()) == "" ||
		strings.TrimSpace(req.GetTargetRevisionId()) == "" ||
		strings.TrimSpace(req.GetExpectedCurrentSourceSha256()) == "" {
		return nil, status.Error(codes.InvalidArgument, "candidate_id, target_revision_id, and expected_current_source_sha256 are required")
	}
	actorType, actorID := auth.ActorFromContext(ctx)
	var validateRuntime func(rt xtoolrt.Runtime) error
	if s.runner != nil {
		validateRuntime = func(rt xtoolrt.Runtime) error {
			if !s.runner.SupportsRuntime(rt) {
				return fmt.Errorf("runtime %s is not available in the active sandbox", rt)
			}
			return nil
		}
	}

	restored, appliedRev, err := s.repo.RollbackXToolCandidate(ctx, repository.RollbackXToolCandidateInput{
		CandidateID:                 strings.TrimSpace(req.GetCandidateId()),
		TargetRevisionID:            strings.TrimSpace(req.GetTargetRevisionId()),
		ExpectedCurrentSourceSHA256: strings.ToLower(strings.TrimSpace(req.GetExpectedCurrentSourceSha256())),
		ActorType:                   actorType,
		ActorID:                     actorID,
		MaxTimeoutMS:                s.maxTimeoutMS(),
		MaxOutputBytes:              s.maxOutputBytes(),
		ValidateRuntime:             validateRuntime,
	})
	if err != nil {
		if !errors.Is(err, repository.ErrXToolCandidateNotFound) &&
			!errors.Is(err, repository.ErrXToolRevisionNotFound) &&
			!errors.Is(err, repository.ErrXToolHashMismatch) {
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		}
		return nil, mapCandidateError(err, "rollback tool candidate failed")
	}

	s.record(ctx, "", actorType, actorID, "xtool.candidate.rolled_back", restored.CandidateID, map[string]any{
		"toolName":         restored.ToolName(),
		"runtime":          restored.Runtime,
		"sourceSha256":     restored.SourceSHA256,
		"status":           "rolled_back",
		"revisionNumber":   appliedRev.RevisionNumber,
		"targetRevisionId": req.GetTargetRevisionId(),
	})
	s.notifyRegistryChanged()
	s.publishAttentionChanged()

	return &turingv1.RollbackXToolCandidateResponse{
		Candidate:       candidateToProto(restored),
		AppliedRevision: revisionToProto(appliedRev),
	}, nil
}

func prepareTestCases(schemaJSON string, rawCases []*turingv1.XToolTestCase) ([]preparedTestCase, error) {
	if len(rawCases) > xtoolrt.MaxTestCasesPerRun {
		return nil, fmt.Errorf("at most %d test cases may run per invocation", xtoolrt.MaxTestCasesPerRun)
	}
	if len(rawCases) == 0 {
		rawCases = []*turingv1.XToolTestCase{{
			Name:             "smoke",
			InputJson:        "{}",
			ExpectedExitCode: 0,
		}}
	}
	out := make([]preparedTestCase, 0, len(rawCases))
	for i, tc := range rawCases {
		if tc == nil {
			return nil, fmt.Errorf("test_cases[%d] must not be null", i)
		}
		name := strings.TrimSpace(tc.GetName())
		if name == "" {
			name = fmt.Sprintf("case-%d", i+1)
		}
		if len(name) > xtoolrt.MaxTestCaseNameBytes || !utf8.ValidString(name) {
			return nil, fmt.Errorf("test case name %q is invalid or too long", name)
		}
		expectedExit := int(tc.GetExpectedExitCode())
		if expectedExit < 0 || expectedExit > 255 {
			return nil, fmt.Errorf("test case %q expected_exit_code must be between 0 and 255", name)
		}
		expectedSubstr := tc.GetExpectedStdoutContains()
		if len(expectedSubstr) > xtoolrt.MaxExpectedStdoutBytes || !utf8.ValidString(expectedSubstr) {
			return nil, fmt.Errorf("test case %q expected_stdout_contains is invalid or too long", name)
		}
		rawInput := strings.TrimSpace(tc.GetInputJson())
		if rawInput == "" {
			rawInput = "{}"
		}
		if len(rawInput) > xtoolrt.MaxInputArgsBytes || !utf8.ValidString(rawInput) {
			return nil, fmt.Errorf("test case %q input_json exceeds %d bytes or is invalid UTF-8", name, xtoolrt.MaxInputArgsBytes)
		}
		var argsMap map[string]any
		if err := json.Unmarshal([]byte(rawInput), &argsMap); err != nil || argsMap == nil {
			return nil, fmt.Errorf("test case %q input_json must be a valid JSON object", name)
		}
		encoded, err := xtoolrt.ValidateArgsAgainstSchema(schemaJSON, argsMap)
		if err != nil {
			return nil, fmt.Errorf("test case %q input_json: %w", name, err)
		}
		out = append(out, preparedTestCase{
			name:                   name,
			inputJSON:              encoded,
			expectedExitCode:       expectedExit,
			expectedStdoutContains: expectedSubstr,
		})
	}
	return out, nil
}

func evaluateTestCase(res xtoolrt.ExecResult, expectedExit int, expectedStdoutContains string) (bool, string) {
	switch res.Outcome {
	case xtoolrt.OutcomeTimedOut:
		return false, "timed out"
	case xtoolrt.OutcomeCancelled:
		return false, "cancelled"
	case xtoolrt.OutcomeOutputLimitExceeded:
		return false, "output limit exceeded"
	case xtoolrt.OutcomeSucceeded, xtoolrt.OutcomeNonZeroExit:
		if res.ExitCode != expectedExit {
			return false, fmt.Sprintf("exit code %d != expected %d", res.ExitCode, expectedExit)
		}
		if expectedStdoutContains != "" && !strings.Contains(res.Stdout, expectedStdoutContains) {
			return false, "stdout missing expected substring"
		}
		return true, ""
	default:
		return false, "unexpected outcome " + string(res.Outcome)
	}
}

func revisionToProto(rev repository.XToolRevision) *turingv1.XToolRevision {
	findings := make([]*turingv1.XToolScanFinding, 0, len(rev.ScanFindings))
	for _, f := range rev.ScanFindings {
		findings = append(findings, &turingv1.XToolScanFinding{
			Severity: scanSeverityToProto(f.Severity),
			Code:     f.Code,
			Line:     int32(f.Line),
			Message:  f.Message,
		})
	}
	return &turingv1.XToolRevision{
		RevisionId:               rev.RevisionID,
		CandidateId:              rev.CandidateID,
		RevisionNumber:           int32(rev.RevisionNumber),
		SourceSha256:             rev.SourceSHA256,
		ManifestJson:             rev.ManifestJSON,
		DisplayName:              rev.DisplayName,
		Description:              rev.Description,
		Runtime:                  runtimeToProto(rev.Runtime),
		InputSchemaJson:          rev.InputSchemaJSON,
		SourceCode:               rev.SourceCode,
		DeclaredEnv:              append([]string{}, rev.DeclaredEnv...),
		TimeoutMs:                int32(rev.TimeoutMS),
		MaxOutputBytes:           int32(rev.MaxOutputBytes),
		ScanFindings:             findings,
		Action:                   rev.Action,
		ActorType:                rev.ActorType,
		ActorId:                  rev.ActorID,
		RolledBackFromRevisionId: rev.RolledBackFromRevisionID,
		CreatedAt:                parseProtoTimestamp(rev.CreatedAt),
	}
}
