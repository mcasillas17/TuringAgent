package xtools

import (
	"regexp"
	"strings"
)

type ScanSeverity string

const (
	ScanSeverityInfo    ScanSeverity = "info"
	ScanSeverityWarning ScanSeverity = "warning"
	ScanSeverityHigh    ScanSeverity = "high"
)

// ScanFinding is one static diagnostic surfaced to the owner during XTOOL-002
// candidate review. Per F7 #3, static scanning is strictly a review aid and is
// never counted as a substitute for OS/process/env/approval confinement.
type ScanFinding struct {
	Severity ScanSeverity `json:"severity"`
	Code     string       `json:"code"`
	Line     int          `json:"line"`
	Message  string       `json:"message"`
}

type scanRule struct {
	severity ScanSeverity
	code     string
	match    func(string) bool
	message  string
}

var (
	dockerSocketPattern  = regexp.MustCompile(`(?i)(docker\.sock|\bdocker\s+(run|exec|build|ps|inspect|compose)\b)`)
	sensitiveHostPattern = regexp.MustCompile(`(?i)(/etc/(passwd|shadow|sudoers)|~/\.(ssh|aws|kube|gnupg)|\.(ssh|aws|kube|netrc)/|/app/data\b|/memory\b|/team\b|/skills\b|/proc/)`)
	credEnvTokenPattern  = regexp.MustCompile(`\b(TURING_[A-Z0-9_]*|GH_TOKEN|GITHUB_TOKEN|OPENAI_API_KEY|AWS_SECRET_ACCESS_KEY|GIT_ASKPASS|SSH_ASKPASS)\b`)
	gitCredPattern       = regexp.MustCompile(`(?i)(credential\.helper|credential\.useconfigonly|http\.[^\s]*extraheader)`)
	networkPattern       = regexp.MustCompile(`(?i)(\b(curl|wget|nc|ncat|netcat|ssh|scp|sftp|telnet|ftp)\b|\bimport\s+(socket|urllib|http\.client|requests)\b|\bfrom\s+(urllib|http|requests)\b)`)
	privDaemonPattern    = regexp.MustCompile(`\b(sudo|su|nohup|setsid|chroot|mount)\b|chmod\s+[u+]*s`)
)

// officialSandboxEnvVars are the documented non-secret confinement variables
// provided to every XTOOL-001 execution and must not trigger credential probes.
var officialSandboxEnvVars = map[string]struct{}{
	"TURING_XTOOL_WORKSPACE":  {},
	"TURING_XTOOL_INPUT_FILE": {},
}

func matchesCredentialEnvProbe(line string) bool {
	for _, token := range credEnvTokenPattern.FindAllString(line, -1) {
		if _, official := officialSandboxEnvVars[token]; !official {
			return true
		}
	}
	return false
}

var staticScanRules = []scanRule{
	{
		severity: ScanSeverityHigh,
		code:     "docker_socket_reference",
		match:    dockerSocketPattern.MatchString,
		message:  "References Docker CLI or Docker socket; host Docker access is never exposed to tools.",
	},
	{
		severity: ScanSeverityHigh,
		code:     "sensitive_host_path",
		match:    sensitiveHostPattern.MatchString,
		message:  "References sensitive host, /proc, or orchestrator paths outside the ephemeral tool workspace.",
	},
	{
		severity: ScanSeverityHigh,
		code:     "credential_env_probe",
		match:    matchesCredentialEnvProbe,
		message:  "References credential environment variables that are scrubbed from the sandbox.",
	},
	{
		severity: ScanSeverityHigh,
		code:     "git_credential_config",
		match:    gitCredPattern.MatchString,
		message:  "References git credential helper or HTTP extraheader configuration.",
	},
	{
		severity: ScanSeverityWarning,
		code:     "network_invocation",
		match:    networkPattern.MatchString,
		message:  "Attempts outbound network tooling or socket imports; tools should operate locally without undeclared egress.",
	},
	{
		severity: ScanSeverityWarning,
		code:     "privilege_or_daemon",
		match:    privDaemonPattern.MatchString,
		message:  "References privilege escalation or background process detachment.",
	},
}

const maxScanFindings = 32

// ScanSource performs a deterministic line-by-line diagnostic scan over
// candidate source code for owner review.
func ScanSource(_ Runtime, source string) []ScanFinding {
	findings := make([]ScanFinding, 0)
	lines := strings.Split(source, "\n")
	for idx, line := range lines {
		if len(findings) >= maxScanFindings {
			break
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		for _, rule := range staticScanRules {
			if len(findings) >= maxScanFindings {
				break
			}
			if rule.match(line) {
				findings = append(findings, ScanFinding{
					Severity: rule.severity,
					Code:     rule.code,
					Line:     idx + 1,
					Message:  rule.message,
				})
			}
		}
	}
	return findings
}
