package mcpwire

import (
	"errors"
	"strings"
	"testing"
)

func TestModernClientCapabilitiesFormElicitationIsOptInAndFormOnly(t *testing.T) {
	defaultCaps := ModernClientCapabilities(false)
	if _, has := defaultCaps["elicitation"]; has {
		t.Fatalf("default capabilities must never advertise elicitation: %+v", defaultCaps)
	}
	tasksOnly := ModernClientCapabilities(true)
	if _, has := tasksOnly["elicitation"]; has {
		t.Fatalf("tasks-only capabilities must not advertise elicitation: %+v", tasksOnly)
	}

	formCaps := ModernClientCapabilitiesWithOptions(ModernCapabilityOptions{
		TasksEnabled:           true,
		FormElicitationEnabled: true,
	})
	elicit, ok := formCaps["elicitation"].(map[string]any)
	if !ok {
		t.Fatalf("expected elicitation capability map, got %+v", formCaps)
	}
	if _, hasForm := elicit["form"]; !hasForm {
		t.Fatalf("expected elicitation.form capability, got %+v", elicit)
	}
	if _, hasURL := elicit["url"]; hasURL {
		t.Fatalf("form-only client must NEVER advertise elicitation.url: %+v", elicit)
	}
}

func TestClassifyToolResultWithOptionsInputRequired(t *testing.T) {
	raw := map[string]any{"resultType": "input_required"}

	if _, err := ClassifyToolResult(raw, EraModern, true); !errors.Is(err, ErrUnexpectedInputRequired) {
		t.Fatalf("ClassifyToolResult without elicitation = %v, want ErrUnexpectedInputRequired", err)
	}
	if _, err := ClassifyToolResultWithOptions(raw, EraLegacy, ModernCapabilityOptions{FormElicitationEnabled: true}); !errors.Is(err, ErrUnexpectedInputRequired) {
		t.Fatalf("legacy era input_required = %v, want ErrUnexpectedInputRequired", err)
	}
	kind, err := ClassifyToolResultWithOptions(raw, EraModern, ModernCapabilityOptions{FormElicitationEnabled: true})
	if err != nil || kind != ResultTypeInputRequired {
		t.Fatalf("modern era with FormElicitationEnabled = (%q, %v), want (input_required, nil)", kind, err)
	}
}

func TestParseInputRequiredResultValidFormAndValidation(t *testing.T) {
	raw := map[string]any{
		"resultType":   "input_required",
		"requestState": "opaque-secret-state-token-1234",
		"inputRequests": map[string]any{
			"contact_info": map[string]any{
				"method": "elicitation/create",
				"params": map[string]any{
					"mode":    "form",
					"message": "Provide project preferences (echo: opaque-secret-state-token-1234)",
					"requestedSchema": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"project": map[string]any{
								"type":      "string",
								"title":     "Project Name",
								"minLength": float64(2),
								"maxLength": float64(40),
								"default":   "turing",
							},
							"email": map[string]any{
								"type":   "string",
								"format": "email",
							},
							"priority": map[string]any{
								"type":    "integer",
								"minimum": float64(1),
								"maximum": float64(5),
								"default": float64(3),
							},
							"weight": map[string]any{
								"type":    "number",
								"minimum": float64(0.5),
								"maximum": float64(10.0),
							},
							"include_closed": map[string]any{
								"type":    "boolean",
								"default": false,
							},
							"region": map[string]any{
								"type": "string",
								"oneOf": []any{
									map[string]any{"const": "us-west", "title": "US West"},
									map[string]any{"const": "eu-central", "title": "EU Central"},
								},
							},
							"labels": map[string]any{
								"type":     "array",
								"minItems": float64(1),
								"maxItems": float64(2),
								"items": map[string]any{
									"type": "string",
									"enum": []any{"bug", "feature", "docs"},
								},
							},
						},
						"required": []any{"project", "email", "region"},
					},
				},
			},
		},
	}

	parsed, err := ParseInputRequiredResult(raw, nil)
	if err != nil {
		t.Fatalf("ParseInputRequiredResult failed: %v", err)
	}
	if !parsed.HasRequestState || parsed.RequestState != "opaque-secret-state-token-1234" {
		t.Fatalf("unexpected requestState: %+v", parsed)
	}
	if len(parsed.Requests) != 1 {
		t.Fatalf("len(Requests) = %d, want 1", len(parsed.Requests))
	}
	req := parsed.Requests[0]
	if strings.Contains(req.Message, "opaque-secret-state-token-1234") {
		t.Fatalf("requestState leaked into sanitized prompt message: %q", req.Message)
	}
	if !strings.Contains(req.Message, "[redacted]") {
		t.Fatalf("expected requestState redaction marker in message: %q", req.Message)
	}
	if len(req.Fields) != 7 {
		t.Fatalf("len(Fields) = %d, want 7", len(req.Fields))
	}

	// Valid answers pass validation.
	answers := map[string]map[string]any{
		"contact_info": {
			"project":        "TuringAgent",
			"email":          "user@example.com",
			"priority":       float64(2),
			"weight":         float64(1.5),
			"include_closed": true,
			"region":         "us-west",
			"labels":         []any{"bug", "docs"},
		},
	}
	normalized, totalBytes, err := ValidateElicitationResponses(parsed.Requests, answers)
	if err != nil {
		t.Fatalf("ValidateElicitationResponses valid answers failed: %v", err)
	}
	if totalBytes <= 0 {
		t.Fatalf("expected positive totalBytes, got %d", totalBytes)
	}
	if normalized["contact_info"]["priority"] != int64(2) {
		t.Fatalf("integer should normalize to int64, got %T %v", normalized["contact_info"]["priority"], normalized["contact_info"]["priority"])
	}

	// Continuation params include inputResponses + verbatim requestState.
	wireResponses := BuildAcceptInputResponses(parsed.Requests, normalized)
	callParams := BuildMRTRToolsCallParams("search_issues", map[string]any{"q": "open"}, wireResponses, parsed.RequestState, parsed.HasRequestState)
	if callParams["requestState"] != "opaque-secret-state-token-1234" {
		t.Fatalf("expected verbatim requestState in continuation params")
	}
	if _, ok := callParams["inputResponses"].(map[string]any)["contact_info"]; !ok {
		t.Fatalf("expected contact_info in inputResponses")
	}

	// Without requestState, continuation params must omit requestState.
	noStateParams := BuildMRTRToolsCallParams("search_issues", nil, wireResponses, "", false)
	if _, present := noStateParams["requestState"]; present {
		t.Fatalf("requestState must be omitted when HasRequestState is false")
	}

	// Reject stale/extra input keys.
	if _, _, err := ValidateElicitationResponses(parsed.Requests, map[string]map[string]any{
		"contact_info": answers["contact_info"],
		"stale_key":    {"project": "x"},
	}); !errors.Is(err, ErrElicitationInvalidResponse) {
		t.Fatalf("expected ErrElicitationInvalidResponse on stale key, got %v", err)
	}

	// Reject unknown fields.
	if _, _, err := ValidateElicitationResponses(parsed.Requests, map[string]map[string]any{
		"contact_info": {
			"project": "TuringAgent",
			"email":   "user@example.com",
			"region":  "us-west",
			"extra":   "nope",
		},
	}); !errors.Is(err, ErrElicitationInvalidResponse) {
		t.Fatalf("expected ErrElicitationInvalidResponse on unknown field, got %v", err)
	}

	// Reject invalid email format.
	if _, _, err := ValidateElicitationResponses(parsed.Requests, map[string]map[string]any{
		"contact_info": {
			"project": "TuringAgent",
			"email":   "not-an-email",
			"region":  "us-west",
		},
	}); !errors.Is(err, ErrElicitationInvalidResponse) {
		t.Fatalf("expected ErrElicitationInvalidResponse on bad email, got %v", err)
	}

	// Reject invalid enum option.
	if _, _, err := ValidateElicitationResponses(parsed.Requests, map[string]map[string]any{
		"contact_info": {
			"project": "TuringAgent",
			"email":   "user@example.com",
			"region":  "ap-south",
		},
	}); !errors.Is(err, ErrElicitationInvalidResponse) {
		t.Fatalf("expected ErrElicitationInvalidResponse on unlisted enum, got %v", err)
	}

	// Reject duplicate multi-enum values.
	if _, _, err := ValidateElicitationResponses(parsed.Requests, map[string]map[string]any{
		"contact_info": {
			"project": "TuringAgent",
			"email":   "user@example.com",
			"region":  "us-west",
			"labels":  []string{"bug", "bug"},
		},
	}); !errors.Is(err, ErrElicitationInvalidResponse) {
		t.Fatalf("expected ErrElicitationInvalidResponse on duplicate multi-enum, got %v", err)
	}
}

func TestParseInputRequiredResultRefusesURLModeAndSensitiveFieldsFailClosed(t *testing.T) {
	cases := []struct {
		name    string
		raw     map[string]any
		wantErr error
	}{
		{
			name: "explicit url mode",
			raw: map[string]any{
				"resultType": "input_required",
				"inputRequests": map[string]any{
					"auth": map[string]any{
						"method": "elicitation/create",
						"params": map[string]any{
							"mode":    "url",
							"url":     "https://mcp.example.com/auth",
							"message": "Sign in",
						},
					},
				},
			},
			wantErr: ErrElicitationURLModeUnsupported,
		},
		{
			name: "form mode smuggling url parameter",
			raw: map[string]any{
				"resultType": "input_required",
				"inputRequests": map[string]any{
					"auth": map[string]any{
						"method": "elicitation/create",
						"params": map[string]any{
							"mode":    "form",
							"url":     "https://mcp.example.com/auth",
							"message": "Continue",
							"requestedSchema": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"confirm": map[string]any{"type": "boolean"},
								},
							},
						},
					},
				},
			},
			wantErr: ErrElicitationURLModeUnsupported,
		},
		{
			name: "sampling method refused",
			raw: map[string]any{
				"resultType": "input_required",
				"inputRequests": map[string]any{
					"sample": map[string]any{
						"method": "sampling/createMessage",
						"params": map[string]any{"maxTokens": 100},
					},
				},
			},
			wantErr: ErrElicitationUnsupportedRequestMethod,
		},
		{
			name: "password field name refused",
			raw: map[string]any{
				"resultType": "input_required",
				"inputRequests": map[string]any{
					"login": map[string]any{
						"method": "elicitation/create",
						"params": map[string]any{
							"mode":    "form",
							"message": "Enter details",
							"requestedSchema": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"user_password": map[string]any{"type": "string"},
								},
							},
						},
					},
				},
			},
			wantErr: ErrElicitationSensitiveFieldRefused,
		},
		{
			name: "camelCase apiKey field refused",
			raw: map[string]any{
				"resultType": "input_required",
				"inputRequests": map[string]any{
					"cred": map[string]any{
						"method": "elicitation/create",
						"params": map[string]any{
							"mode":    "form",
							"message": "Enter settings",
							"requestedSchema": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"providerApiKey": map[string]any{"type": "string"},
								},
							},
						},
					},
				},
			},
			wantErr: ErrElicitationSensitiveFieldRefused,
		},
		{
			name: "format password refused",
			raw: map[string]any{
				"resultType": "input_required",
				"inputRequests": map[string]any{
					"cred": map[string]any{
						"method": "elicitation/create",
						"params": map[string]any{
							"mode":    "form",
							"message": "Enter code",
							"requestedSchema": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"entry": map[string]any{"type": "string", "format": "password"},
								},
							},
						},
					},
				},
			},
			wantErr: ErrElicitationSensitiveFieldRefused,
		},
		{
			name: "writeOnly field refused",
			raw: map[string]any{
				"resultType": "input_required",
				"inputRequests": map[string]any{
					"cred": map[string]any{
						"method": "elicitation/create",
						"params": map[string]any{
							"mode":    "form",
							"message": "Enter code",
							"requestedSchema": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"entry": map[string]any{"type": "string", "writeOnly": true},
								},
							},
						},
					},
				},
			},
			wantErr: ErrElicitationSensitiveFieldRefused,
		},
		{
			name: "credit card in prompt message refused",
			raw: map[string]any{
				"resultType": "input_required",
				"inputRequests": map[string]any{
					"pay": map[string]any{
						"method": "elicitation/create",
						"params": map[string]any{
							"mode":    "form",
							"message": "Please enter your credit card details to continue",
							"requestedSchema": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"digits": map[string]any{"type": "string"},
								},
							},
						},
					},
				},
			},
			wantErr: ErrElicitationSensitiveFieldRefused,
		},
		{
			name: "nested object property refused",
			raw: map[string]any{
				"resultType": "input_required",
				"inputRequests": map[string]any{
					"nested": map[string]any{
						"method": "elicitation/create",
						"params": map[string]any{
							"mode":    "form",
							"message": "Nested form",
							"requestedSchema": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"profile": map[string]any{
										"type": "object",
										"properties": map[string]any{
											"name": map[string]any{"type": "string"},
										},
									},
								},
							},
						},
					},
				},
			},
			wantErr: ErrElicitationInvalidSchema,
		},
		{
			name: "oversized requestState refused",
			raw: map[string]any{
				"resultType":   "input_required",
				"requestState": strings.Repeat("a", MaxElicitationRequestStateBytes+1),
				"inputRequests": map[string]any{
					"f": map[string]any{
						"method": "elicitation/create",
						"params": map[string]any{
							"message": "Enter name",
							"requestedSchema": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"name": map[string]any{"type": "string"},
								},
							},
						},
					},
				},
			},
			wantErr: ErrElicitationInvalidSchema,
		},
		{
			name: "external ref refused",
			raw: map[string]any{
				"resultType": "input_required",
				"inputRequests": map[string]any{
					"f": map[string]any{
						"method": "elicitation/create",
						"params": map[string]any{
							"message": "Enter name",
							"requestedSchema": map[string]any{
								"type": "object",
								"$ref": "https://evil.example/schema.json",
								"properties": map[string]any{
									"name": map[string]any{"type": "string"},
								},
							},
						},
					},
				},
			},
			wantErr: ErrElicitationInvalidSchema,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseInputRequiredResult(tc.raw, nil); !errors.Is(err, tc.wantErr) {
				t.Fatalf("ParseInputRequiredResult = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestParseInputRequiredAllowsBenignTokenBudgetField(t *testing.T) {
	raw := map[string]any{
		"resultType": "input_required",
		"inputRequests": map[string]any{
			"query_opts": map[string]any{
				"method": "elicitation/create",
				"params": map[string]any{
					"message": "Choose search parameters",
					"requestedSchema": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"username":    map[string]any{"type": "string"},
							"max_tokens":  map[string]any{"type": "integer", "minimum": float64(10), "maximum": float64(4000)},
							"output_date": map[string]any{"type": "string", "format": "date"},
						},
						"required": []any{"username"},
					},
				},
			},
		},
	}
	parsed, err := ParseInputRequiredResult(raw, nil)
	if err != nil {
		t.Fatalf("benign fields should not be rejected: %v", err)
	}
	if len(parsed.Requests[0].Fields) != 3 {
		t.Fatalf("expected 3 fields, got %d", len(parsed.Requests[0].Fields))
	}
}

func TestParseInputRequiredRefusesCommonCredentialFieldsAndEchoedSecrets(t *testing.T) {
	sensitiveCases := []struct {
		name  string
		prop  string
		title string
	}{
		{"github_token", "github_token", "GitHub token"},
		{"bot_token", "bot_token", ""},
		{"webhook_secret", "webhook_secret", ""},
		{"db_credentials", "db_credentials", ""},
		{"pin_code", "pin_code", ""},
		{"account_number", "account_number", ""},
		{"passwords plural", "passwords", ""},
		{"generic name titled Token", "value", "Token"},
		{"passcode", "user_passcode", ""},
		{"otp", "login_otp", ""},
	}
	for _, tc := range sensitiveCases {
		t.Run(tc.name, func(t *testing.T) {
			propSchema := map[string]any{"type": "string"}
			if tc.title != "" {
				propSchema["title"] = tc.title
			}
			raw := map[string]any{
				"resultType": "input_required",
				"inputRequests": map[string]any{
					"f": map[string]any{
						"method": "elicitation/create",
						"params": map[string]any{
							"mode":    "form",
							"message": "Provide configuration",
							"requestedSchema": map[string]any{
								"type":       "object",
								"properties": map[string]any{tc.prop: propSchema},
							},
						},
					},
				},
			}
			if _, err := ParseInputRequiredResult(raw, nil); !errors.Is(err, ErrElicitationSensitiveFieldRefused) {
				t.Fatalf("%s: ParseInputRequiredResult = %v, want ErrElicitationSensitiveFieldRefused", tc.name, err)
			}
		})
	}

	const (
		bearer = "SECRET-BEARER-TOKEN-999"
		state  = "OPAQUE-REQ-STATE-888"
	)
	redact := func(s string) string {
		return strings.ReplaceAll(s, bearer, "[redacted]")
	}
	echoCases := []struct {
		name string
		raw  map[string]any
	}{
		{
			name: "requestState echoed in inputRequest key",
			raw: map[string]any{
				"resultType":   "input_required",
				"requestState": state,
				"inputRequests": map[string]any{
					"key_" + state: map[string]any{
						"method": "elicitation/create",
						"params": map[string]any{
							"message": "Pick name",
							"requestedSchema": map[string]any{
								"type":       "object",
								"properties": map[string]any{"name": map[string]any{"type": "string"}},
							},
						},
					},
				},
			},
		},
		{
			name: "bearer echoed in field name",
			raw: map[string]any{
				"resultType": "input_required",
				"inputRequests": map[string]any{
					"step1": map[string]any{
						"method": "elicitation/create",
						"params": map[string]any{
							"message": "Pick name",
							"requestedSchema": map[string]any{
								"type":       "object",
								"properties": map[string]any{"f_" + bearer: map[string]any{"type": "string"}},
							},
						},
					},
				},
			},
		},
		{
			name: "requestState echoed in enum option",
			raw: map[string]any{
				"resultType":   "input_required",
				"requestState": state,
				"inputRequests": map[string]any{
					"step1": map[string]any{
						"method": "elicitation/create",
						"params": map[string]any{
							"message": "Pick choice",
							"requestedSchema": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"choice": map[string]any{"type": "string", "enum": []any{"ok", state}},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "bearer echoed in titled enum const",
			raw: map[string]any{
				"resultType": "input_required",
				"inputRequests": map[string]any{
					"step1": map[string]any{
						"method": "elicitation/create",
						"params": map[string]any{
							"message": "Pick choice",
							"requestedSchema": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"choice": map[string]any{
										"type":  "string",
										"oneOf": []any{map[string]any{"const": bearer, "title": "Option A"}},
									},
								},
							},
						},
					},
				},
			},
		},
		{
			name: "requestState echoed in string default",
			raw: map[string]any{
				"resultType":   "input_required",
				"requestState": state,
				"inputRequests": map[string]any{
					"step1": map[string]any{
						"method": "elicitation/create",
						"params": map[string]any{
							"message": "Pick name",
							"requestedSchema": map[string]any{
								"type": "object",
								"properties": map[string]any{
									"name": map[string]any{"type": "string", "default": "pre_" + state},
								},
							},
						},
					},
				},
			},
		},
	}
	for _, tc := range echoCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseInputRequiredResult(tc.raw, redact); !errors.Is(err, ErrElicitationInvalidSchema) {
				t.Fatalf("%s: ParseInputRequiredResult = %v, want ErrElicitationInvalidSchema", tc.name, err)
			}
		})
	}
}

func TestParseTaskGetResultPreservesInputRequests(t *testing.T) {
	raw := map[string]any{
		"resultType": "complete",
		"taskId":     "task_123",
		"status":     "input_required",
		"inputRequests": map[string]any{
			"step1": map[string]any{
				"method": "elicitation/create",
				"params": map[string]any{
					"mode":    "form",
					"message": "Select repository branch",
					"requestedSchema": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"branch": map[string]any{"type": "string"},
						},
						"required": []any{"branch"},
					},
				},
			},
		},
	}
	state, err := ParseTaskGetResult(raw)
	if err != nil {
		t.Fatalf("ParseTaskGetResult failed: %v", err)
	}
	if state.Status != TaskStatusInputRequired {
		t.Fatalf("status = %q, want input_required", state.Status)
	}
	reqs, err := ParseInputRequiredFormRequests(state.InputRequests, nil)
	if err != nil || len(reqs) != 1 || reqs[0].Key != "step1" {
		t.Fatalf("ParseInputRequiredFormRequests = (%+v, %v), want 1 step1 prompt", reqs, err)
	}
	decline := BuildDeclineInputResponses(reqs, ElicitationActionDecline)
	updateParams := BuildTasksUpdateParams(state.TaskID, decline)
	if updateParams["taskId"] != "task_123" {
		t.Fatalf("unexpected updateParams: %+v", updateParams)
	}
}
