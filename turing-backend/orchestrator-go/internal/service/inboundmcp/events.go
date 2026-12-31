package inboundmcp

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/mcasillas17/TuringAgent/turing-backend/internal/safejson"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/webhooksign"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

const (
	subscriptionIDDomain     = "turing.mcp-events.sub.v1"
	defaultSubscriptionTTL   = 24 * time.Hour
	minSubscriptionTTL       = 5 * time.Minute
	maxSubscriptionTTL       = 30 * 24 * time.Hour
	secretRotationGrace      = 5 * time.Minute
	maxVerifyResponseBytes   = 16 * 1024
	challengeEntropyBytes    = 24
	unconfiguredSealerReason = "MCP Events secret storage is not configured: set TURING_INTEGRATION_KEY"
)

type mcpEventDef struct {
	name          string
	description   string
	inputSchema   map[string]any
	payloadSchema map[string]any
}

var mcpEventDefinitions = []mcpEventDef{
	{
		name:        repository.MCPEventRunCompleted,
		description: "Emitted when a Turing run completes in a permitted session.",
		inputSchema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"properties": map[string]any{
				"session_id": map[string]any{
					"type":        "string",
					"minLength":   1,
					"maxLength":   maxSessionIDBytes,
					"description": "Optional permitted chat session ID filter.",
				},
			},
		},
		payloadSchema: map[string]any{
			"type":     "object",
			"required": []string{"run_id", "session_id", "status", "outcome_reason", "has_output"},
			"properties": map[string]any{
				"run_id":         map[string]any{"type": "string"},
				"session_id":     map[string]any{"type": "string"},
				"status":         map[string]any{"type": "string"},
				"outcome_reason": map[string]any{"type": "string"},
				"has_output":     map[string]any{"type": "boolean"},
			},
		},
	},
	{
		name:        repository.MCPEventDelegationFinished,
		description: "Emitted when a delegated specialist task finishes in a permitted session.",
		inputSchema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"properties": map[string]any{
				"session_id": map[string]any{
					"type":        "string",
					"minLength":   1,
					"maxLength":   maxSessionIDBytes,
					"description": "Optional permitted parent chat session ID filter.",
				},
			},
		},
		payloadSchema: map[string]any{
			"type":     "object",
			"required": []string{"delegation_id", "parent_run_id", "child_run_id", "session_id", "profile_id", "state"},
			"properties": map[string]any{
				"delegation_id":       map[string]any{"type": "string"},
				"parent_run_id":       map[string]any{"type": "string"},
				"child_run_id":        map[string]any{"type": "string"},
				"session_id":          map[string]any{"type": "string"},
				"profile_id":          map[string]any{"type": "string"},
				"display_name":        map[string]any{"type": "string"},
				"state":               map[string]any{"type": "string"},
				"summary":             map[string]any{"type": "string"},
				"continuation_run_id": map[string]any{"type": "string"},
			},
		},
	},
	{
		name:        repository.MCPEventAutomationCompleted,
		description: "Emitted when an unattended Turing automation run completes.",
		inputSchema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"properties": map[string]any{
				"automation_id": map[string]any{
					"type":        "string",
					"minLength":   1,
					"maxLength":   maxSessionIDBytes,
					"description": "Optional automation ID filter.",
				},
			},
		},
		payloadSchema: map[string]any{
			"type":     "object",
			"required": []string{"run_id", "session_id", "automation_id", "automation_name", "status"},
			"properties": map[string]any{
				"run_id":          map[string]any{"type": "string"},
				"session_id":      map[string]any{"type": "string"},
				"automation_id":   map[string]any{"type": "string"},
				"automation_name": map[string]any{"type": "string"},
				"status":          map[string]any{"type": "string"},
				"outcome_reason":  map[string]any{"type": "string"},
			},
		},
	},
	{
		name:        repository.MCPEventAttentionChanged,
		description: "Content-free hint emitted when Turing's Needs-you attention queue may have changed.",
		inputSchema: map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"properties":           map[string]any{},
		},
		payloadSchema: map[string]any{
			"type":     "object",
			"required": []string{"reason"},
			"properties": map[string]any{
				"reason": map[string]any{"type": "string"},
			},
		},
	},
}

func (s *Server) requireEventsScope(ctx context.Context, client repository.InboundMCPClient, method, protocolVersion string) *rpcError {
	if client.HasScope(repository.InboundMCPScopeEventsSubscribe) {
		return nil
	}
	s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", method, map[string]any{
		"clientId":        client.ClientID,
		"toolName":        method,
		"requiredScope":   repository.InboundMCPScopeEventsSubscribe,
		"reason":          "missing_scope",
		"protocolVersion": protocolVersion,
	})
	return &rpcError{Code: rpcErrForbidden, Message: "client lacks required events:subscribe scope"}
}

func (s *Server) handleEventsList(
	ctx context.Context,
	client repository.InboundMCPClient,
	protocolVersion string,
	params map[string]json.RawMessage,
) (map[string]any, *rpcError) {
	if err := s.requireEventsScope(ctx, client, "events/list", protocolVersion); err != nil {
		return nil, err
	}
	for key := range params {
		if key != "_meta" && key != "cursor" {
			err := &rpcError{Code: rpcErrInvalidParams, Message: "unexpected parameter for events/list"}
			s.recordMethodAudit(ctx, client.ClientID, "events/list", protocolVersion, err)
			return nil, err
		}
	}
	items := make([]map[string]any, 0, len(mcpEventDefinitions))
	for _, def := range mcpEventDefinitions {
		items = append(items, map[string]any{
			"name":          def.name,
			"description":   def.description,
			"delivery":      []string{"webhook"},
			"inputSchema":   def.inputSchema,
			"payloadSchema": def.payloadSchema,
		})
	}
	s.recordMethodAudit(ctx, client.ClientID, "events/list", protocolVersion, nil)
	return map[string]any{"events": items}, nil
}

func (s *Server) handleEventsSubscribe(
	ctx context.Context,
	client repository.InboundMCPClient,
	protocolVersion string,
	params map[string]json.RawMessage,
) (map[string]any, *rpcError) {
	if err := s.requireEventsScope(ctx, client, "events/subscribe", protocolVersion); err != nil {
		return nil, err
	}
	if !client.EgressGranted {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", "events/subscribe", map[string]any{
			"clientId":        client.ClientID,
			"toolName":        "events/subscribe",
			"status":          "denied",
			"reason":          "egress_not_granted",
			"protocolVersion": protocolVersion,
		})
		return nil, &rpcError{Code: rpcErrForbidden, Message: "client lacks explicit egress grant"}
	}
	if err := rejectUnknownKeys(params, "name", "arguments", "delivery", "ttlMs", "_meta"); err != nil {
		rpcErr := &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
		s.recordMethodAudit(ctx, client.ClientID, "events/subscribe", protocolVersion, rpcErr)
		return nil, rpcErr
	}

	eventName, err := parseRequiredStringArg(params, "name", 128)
	if err != nil || !repository.ValidInboundMCPEventName(eventName) {
		rpcErr := &rpcError{Code: rpcErrInvalidParams, Message: "unsupported MCP event name"}
		s.recordMethodAudit(ctx, client.ClientID, "events/subscribe", protocolVersion, rpcErr)
		return nil, rpcErr
	}

	canonicalArgs, argErr := parseAndValidateEventArguments(client, eventName, params["arguments"], true)
	if argErr != nil {
		if argErr.Code == rpcErrForbidden {
			s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", "events/subscribe", map[string]any{
				"clientId":        client.ClientID,
				"toolName":        "events/subscribe",
				"eventName":       eventName,
				"status":          "denied",
				"reason":          "session_not_permitted",
				"protocolVersion": protocolVersion,
			})
		} else {
			s.recordMethodAudit(ctx, client.ClientID, "events/subscribe", protocolVersion, argErr)
		}
		return nil, argErr
	}

	parsedURL, rawSecret, secretKey, delErr := parseSubscribeDelivery(params["delivery"])
	if delErr != nil {
		s.recordMethodAudit(ctx, client.ClientID, "events/subscribe", protocolVersion, delErr)
		return nil, delErr
	}
	defer webhooksign.ZeroBytes(secretKey)

	if s.sealer == nil {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.called", "events/subscribe", map[string]any{
			"clientId":        client.ClientID,
			"toolName":        "events/subscribe",
			"eventName":       eventName,
			"callbackHost":    parsedURL.Host,
			"status":          "error",
			"reason":          "secret_storage_unconfigured",
			"protocolVersion": protocolVersion,
		})
		return nil, &rpcError{Code: rpcErrInternal, Message: unconfiguredSealerReason}
	}

	now := s.now().UTC()
	expiresAt, ttlErr := parseSubscriptionTTL(params, now)
	if ttlErr != nil {
		s.recordMethodAudit(ctx, client.ClientID, "events/subscribe", protocolVersion, ttlErr)
		return nil, ttlErr
	}

	subID := deterministicSubscriptionID(client.ClientID, eventName, canonicalArgs, parsedURL.Canonical)

	secretDigest := sha256Hex(rawSecret)
	cacheKey := verifyCacheKey{
		clientID:     client.ClientID,
		canonicalURL: parsedURL.Canonical,
		secretHash:   secretDigest,
	}
	if !s.isVerificationCached(cacheKey, now) {
		if reason := s.verifyWebhookCallback(ctx, subID, parsedURL.Canonical, rawSecret, secretKey); reason != "" {
			s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.called", "events/subscribe", map[string]any{
				"clientId":        client.ClientID,
				"toolName":        "events/subscribe",
				"subscriptionId":  subID,
				"eventName":       eventName,
				"callbackHost":    parsedURL.Host,
				"status":          "verification_failed",
				"reason":          sanitizeAuditString(reason, 256),
				"protocolVersion": protocolVersion,
			})
			return nil, &rpcError{
				Code:    rpcErrCallbackVerificationFailed,
				Message: "callback verification failed",
				Data:    map[string]any{"reason": reason},
			}
		}
		s.cacheVerification(cacheKey, now)
	}

	prevSecretExpiresAt := ""
	if existing, lookupErr := s.repo.GetInboundMCPEventSubscription(ctx, subID); lookupErr == nil &&
		existing.ClientID == client.ClientID &&
		existing.Status == repository.InboundMCPSubscriptionStatusActive &&
		len(existing.SecretCiphertext) > 0 {
		if opened, openErr := s.sealer.Open(existing.SecretCiphertext, []byte(subID)); openErr == nil {
			existingKey, parseErr := webhooksign.ParseSecret(string(opened))
			webhooksign.ZeroBytes(opened)
			if parseErr == nil {
				if subtle.ConstantTimeCompare(existingKey, secretKey) != 1 {
					prevSecretExpiresAt = repository.FormatTimestamp(now.Add(secretRotationGrace))
				}
				webhooksign.ZeroBytes(existingKey)
			}
		}
	}

	sealedSecret, err := s.sealer.Seal([]byte(rawSecret), []byte(subID))
	if err != nil {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.called", "events/subscribe", map[string]any{
			"clientId":        client.ClientID,
			"toolName":        "events/subscribe",
			"subscriptionId":  subID,
			"eventName":       eventName,
			"callbackHost":    parsedURL.Host,
			"status":          "error",
			"reason":          "seal_secret_failed",
			"protocolVersion": protocolVersion,
		})
		return nil, &rpcError{Code: rpcErrInternal, Message: "could not seal subscription secret"}
	}

	expiresText := ""
	if !expiresAt.IsZero() {
		expiresText = repository.FormatTimestamp(expiresAt)
	}
	sub, err := s.repo.UpsertInboundMCPEventSubscription(ctx, repository.UpsertInboundMCPEventSubscription{
		SubscriptionID:          subID,
		ClientID:                client.ClientID,
		EventName:               eventName,
		ArgumentsJSON:           canonicalArgs,
		CallbackURL:             parsedURL.Canonical,
		SecretCiphertext:        sealedSecret,
		PreviousSecretExpiresAt: prevSecretExpiresAt,
		ExpiresAt:               expiresText,
		VerifiedAt:              repository.FormatTimestamp(now),
	})
	if err != nil {
		if errors.Is(err, repository.ErrInboundMCPSubscriptionCapReached) {
			s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", "events/subscribe", map[string]any{
				"clientId":        client.ClientID,
				"toolName":        "events/subscribe",
				"eventName":       eventName,
				"callbackHost":    parsedURL.Host,
				"status":          "denied",
				"reason":          "subscription_cap_reached",
				"protocolVersion": protocolVersion,
			})
			return nil, &rpcError{Code: rpcErrForbidden, Message: err.Error()}
		}
		if errors.Is(err, repository.ErrInboundMCPClientRevoked) || errors.Is(err, repository.ErrInboundMCPScopeInvalid) {
			s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.denied", "events/subscribe", map[string]any{
				"clientId":        client.ClientID,
				"toolName":        "events/subscribe",
				"eventName":       eventName,
				"callbackHost":    parsedURL.Host,
				"status":          "denied",
				"reason":          "client_revoked_or_unscoped",
				"protocolVersion": protocolVersion,
			})
			return nil, &rpcError{Code: rpcErrForbidden, Message: err.Error()}
		}
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.called", "events/subscribe", map[string]any{
			"clientId":        client.ClientID,
			"toolName":        "events/subscribe",
			"subscriptionId":  subID,
			"eventName":       eventName,
			"callbackHost":    parsedURL.Host,
			"status":          "error",
			"reason":          "persist_failed",
			"protocolVersion": protocolVersion,
		})
		return nil, &rpcError{Code: rpcErrInternal, Message: "persist event subscription failed"}
	}

	s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.subscription.created", sub.SubscriptionID, map[string]any{
		"clientId":        client.ClientID,
		"subscriptionId":  sub.SubscriptionID,
		"eventName":       sub.EventName,
		"callbackHost":    parsedURL.Host,
		"status":          "created",
		"protocolVersion": protocolVersion,
	})

	var refreshBefore any
	if sub.ExpiresAt != "" {
		refreshBefore = sub.ExpiresAt
	}
	return map[string]any{
		"id":            sub.SubscriptionID,
		"refreshBefore": refreshBefore,
		"cursor":        nil,
		"truncated":     false,
	}, nil
}

func (s *Server) handleEventsUnsubscribe(
	ctx context.Context,
	client repository.InboundMCPClient,
	protocolVersion string,
	params map[string]json.RawMessage,
) (map[string]any, *rpcError) {
	if err := s.requireEventsScope(ctx, client, "events/unsubscribe", protocolVersion); err != nil {
		return nil, err
	}

	_, hasID := params["id"]
	_, hasName := params["name"]
	_, hasDelivery := params["delivery"]

	var subID string
	if hasID {
		if err := rejectUnknownKeys(params, "id", "_meta"); err != nil {
			rpcErr := &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
			s.recordMethodAudit(ctx, client.ClientID, "events/unsubscribe", protocolVersion, rpcErr)
			return nil, rpcErr
		}
		parsedID, err := parseRequiredStringArg(params, "id", 128)
		if err != nil {
			rpcErr := &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
			s.recordMethodAudit(ctx, client.ClientID, "events/unsubscribe", protocolVersion, rpcErr)
			return nil, rpcErr
		}
		subID = parsedID
	} else if hasName || hasDelivery {
		if err := rejectUnknownKeys(params, "name", "arguments", "delivery", "_meta"); err != nil {
			rpcErr := &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
			s.recordMethodAudit(ctx, client.ClientID, "events/unsubscribe", protocolVersion, rpcErr)
			return nil, rpcErr
		}
		eventName, err := parseRequiredStringArg(params, "name", 128)
		if err != nil || !repository.ValidInboundMCPEventName(eventName) {
			rpcErr := &rpcError{Code: rpcErrInvalidParams, Message: "unsupported MCP event name"}
			s.recordMethodAudit(ctx, client.ClientID, "events/unsubscribe", protocolVersion, rpcErr)
			return nil, rpcErr
		}
		canonicalArgs, argErr := parseAndValidateEventArguments(client, eventName, params["arguments"], false)
		if argErr != nil {
			s.recordMethodAudit(ctx, client.ClientID, "events/unsubscribe", protocolVersion, argErr)
			return nil, argErr
		}
		parsedURL, delErr := parseUnsubscribeDelivery(params["delivery"])
		if delErr != nil {
			s.recordMethodAudit(ctx, client.ClientID, "events/unsubscribe", protocolVersion, delErr)
			return nil, delErr
		}
		subID = deterministicSubscriptionID(client.ClientID, eventName, canonicalArgs, parsedURL.Canonical)
	} else {
		rpcErr := &rpcError{Code: rpcErrInvalidParams, Message: "events/unsubscribe requires id or (name, delivery)"}
		s.recordMethodAudit(ctx, client.ClientID, "events/unsubscribe", protocolVersion, rpcErr)
		return nil, rpcErr
	}

	revoked, err := s.repo.RevokeInboundMCPEventSubscriptionForClient(ctx, client.ClientID, subID)
	if err != nil {
		s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.tool.called", "events/unsubscribe", map[string]any{
			"clientId":        client.ClientID,
			"toolName":        "events/unsubscribe",
			"subscriptionId":  subID,
			"status":          "error",
			"reason":          "unsubscribe_failed",
			"protocolVersion": protocolVersion,
		})
		return nil, &rpcError{Code: rpcErrInternal, Message: "unsubscribe failed"}
	}
	s.record(ctx, "", "mcp", client.ClientID, "inbound_mcp.subscription.revoked", subID, map[string]any{
		"clientId":        client.ClientID,
		"subscriptionId":  subID,
		"revoked":         revoked,
		"status":          "revoked",
		"protocolVersion": protocolVersion,
	})
	return map[string]any{}, nil
}

func parseAndValidateEventArguments(
	client repository.InboundMCPClient,
	eventName string,
	raw json.RawMessage,
	enforceSessionAllowlist bool,
) (string, *rpcError) {
	rawArgs := map[string]json.RawMessage{}
	if len(bytes.TrimSpace(raw)) > 0 {
		trimmed := bytes.TrimSpace(raw)
		if trimmed[0] != '{' {
			return "", &rpcError{Code: rpcErrInvalidParams, Message: "arguments must be a JSON object"}
		}
		if err := json.Unmarshal(trimmed, &rawArgs); err != nil {
			return "", &rpcError{Code: rpcErrInvalidParams, Message: "arguments must be a JSON object"}
		}
	}

	normalized := map[string]any{}
	switch eventName {
	case repository.MCPEventRunCompleted, repository.MCPEventDelegationFinished:
		if err := rejectUnknownKeys(rawArgs, "session_id"); err != nil {
			return "", &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
		}
		if _, ok := rawArgs["session_id"]; ok {
			sessionID, err := parseRequiredStringArg(rawArgs, "session_id", maxSessionIDBytes)
			if err != nil {
				return "", &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
			}
			if enforceSessionAllowlist && !client.AllowsSession(sessionID) {
				return "", &rpcError{Code: rpcErrForbidden, Message: "session_id is not permitted for this client"}
			}
			normalized["session_id"] = sessionID
		}
	case repository.MCPEventAutomationCompleted:
		if err := rejectUnknownKeys(rawArgs, "automation_id"); err != nil {
			return "", &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
		}
		if _, ok := rawArgs["automation_id"]; ok {
			automationID, err := parseRequiredStringArg(rawArgs, "automation_id", maxSessionIDBytes)
			if err != nil {
				return "", &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
			}
			normalized["automation_id"] = automationID
		}
	case repository.MCPEventAttentionChanged:
		if err := rejectUnknownKeys(rawArgs); err != nil {
			return "", &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
		}
	default:
		return "", &rpcError{Code: rpcErrInvalidParams, Message: "unsupported MCP event name"}
	}

	canonical, err := safejson.MarshalCanonical(normalized)
	if err != nil {
		return "", &rpcError{Code: rpcErrInvalidParams, Message: "could not canonicalize event arguments"}
	}
	return string(canonical), nil
}

func parseSubscribeDelivery(raw json.RawMessage) (webhooksign.ParsedWebhookURL, string, []byte, *rpcError) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return webhooksign.ParsedWebhookURL{}, "", nil, &rpcError{Code: rpcErrInvalidParams, Message: "delivery must be a JSON object"}
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &fields); err != nil {
		return webhooksign.ParsedWebhookURL{}, "", nil, &rpcError{Code: rpcErrInvalidParams, Message: "delivery must be a JSON object"}
	}
	if err := rejectUnknownKeys(fields, "mode", "url", "secret"); err != nil {
		return webhooksign.ParsedWebhookURL{}, "", nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
	}
	mode, err := parseRequiredStringArg(fields, "mode", 32)
	if err != nil || mode != "webhook" {
		return webhooksign.ParsedWebhookURL{}, "", nil, &rpcError{Code: rpcErrInvalidParams, Message: "delivery.mode must be \"webhook\""}
	}
	rawURL, err := parseRequiredStringArg(fields, "url", 2048)
	if err != nil {
		return webhooksign.ParsedWebhookURL{}, "", nil, &rpcError{Code: rpcErrInvalidParams, Message: "delivery.url is required"}
	}
	parsedURL, err := webhooksign.ParseWebhookURL(rawURL, true)
	if err != nil {
		return webhooksign.ParsedWebhookURL{}, "", nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
	}
	rawSecret, err := parseRequiredStringArg(fields, "secret", 512)
	if err != nil {
		return webhooksign.ParsedWebhookURL{}, "", nil, &rpcError{Code: rpcErrInvalidParams, Message: "delivery.secret is required"}
	}
	secretKey, err := webhooksign.ParseSecret(rawSecret)
	if err != nil {
		return webhooksign.ParsedWebhookURL{}, "", nil, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
	}
	return parsedURL, rawSecret, secretKey, nil
}

func parseUnsubscribeDelivery(raw json.RawMessage) (webhooksign.ParsedWebhookURL, *rpcError) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return webhooksign.ParsedWebhookURL{}, &rpcError{Code: rpcErrInvalidParams, Message: "delivery must be a JSON object"}
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &fields); err != nil {
		return webhooksign.ParsedWebhookURL{}, &rpcError{Code: rpcErrInvalidParams, Message: "delivery must be a JSON object"}
	}
	if err := rejectUnknownKeys(fields, "mode", "url"); err != nil {
		return webhooksign.ParsedWebhookURL{}, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
	}
	mode, err := parseRequiredStringArg(fields, "mode", 32)
	if err != nil || mode != "webhook" {
		return webhooksign.ParsedWebhookURL{}, &rpcError{Code: rpcErrInvalidParams, Message: "delivery.mode must be \"webhook\""}
	}
	rawURL, err := parseRequiredStringArg(fields, "url", 2048)
	if err != nil {
		return webhooksign.ParsedWebhookURL{}, &rpcError{Code: rpcErrInvalidParams, Message: "delivery.url is required"}
	}
	parsedURL, err := webhooksign.ParseWebhookURL(rawURL, true)
	if err != nil {
		return webhooksign.ParsedWebhookURL{}, &rpcError{Code: rpcErrInvalidParams, Message: err.Error()}
	}
	return parsedURL, nil
}

func parseSubscriptionTTL(params map[string]json.RawMessage, now time.Time) (time.Time, *rpcError) {
	rawTTL, present := params["ttlMs"]
	if !present {
		return now.Add(defaultSubscriptionTTL), nil
	}
	trimmed := bytes.TrimSpace(rawTTL)
	if bytes.Equal(trimmed, []byte("null")) {
		return time.Time{}, nil
	}
	if len(trimmed) == 0 || bytes.ContainsAny(trimmed, ".eE") || trimmed[0] < '0' || trimmed[0] > '9' {
		return time.Time{}, &rpcError{Code: rpcErrInvalidParams, Message: "ttlMs must be a positive integer or null"}
	}
	ms, err := strconv.ParseInt(string(trimmed), 10, 64)
	if err != nil || ms <= 0 {
		return time.Time{}, &rpcError{Code: rpcErrInvalidParams, Message: "ttlMs must be a positive integer or null"}
	}
	var dur time.Duration
	if ms >= int64(maxSubscriptionTTL/time.Millisecond) {
		dur = maxSubscriptionTTL
	} else {
		dur = time.Duration(ms) * time.Millisecond
		if dur < minSubscriptionTTL {
			dur = minSubscriptionTTL
		}
	}
	return now.Add(dur), nil
}

func deterministicSubscriptionID(clientID, eventName, canonicalArgs, canonicalURL string) string {
	h := sha256.New()
	h.Write([]byte(subscriptionIDDomain))
	h.Write([]byte{0})
	h.Write([]byte(clientID))
	h.Write([]byte{0})
	h.Write([]byte(eventName))
	h.Write([]byte{0})
	h.Write([]byte(canonicalArgs))
	h.Write([]byte{0})
	h.Write([]byte(canonicalURL))
	sum := hex.EncodeToString(h.Sum(nil))
	return "sub_" + sum[:24]
}

func (s *Server) verifyWebhookCallback(ctx context.Context, subID, callbackURL, rawSecret string, secretKey []byte) string {
	challenge, err := mintChallenge()
	if err != nil {
		return "could not generate verification challenge"
	}
	payload, err := json.Marshal(map[string]string{
		"type":      "verification",
		"challenge": challenge,
	})
	if err != nil {
		return "could not encode verification request"
	}
	webhookID := ids.New("whv")
	ts := s.now().UTC().Unix()
	signature := webhooksign.Sign(secretKey, webhookID, ts, payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, callbackURL, bytes.NewReader(payload))
	if err != nil {
		return "invalid callback URL"
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("webhook-id", webhookID)
	req.Header.Set("webhook-timestamp", strconv.FormatInt(ts, 10))
	req.Header.Set("webhook-signature", signature)
	req.Header.Set("X-MCP-Subscription-Id", subID)

	resp, err := s.outboundHTTPClient().Do(req)
	if err != nil {
		return webhooksign.RedactError(err, rawSecret).Error()
	}
	defer func() { _ = resp.Body.Close() }()

	respBytes, readErr := io.ReadAll(io.LimitReader(resp.Body, maxVerifyResponseBytes))
	if readErr != nil {
		return "failed to read verification response"
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Sprintf("callback endpoint returned HTTP %d", resp.StatusCode)
	}
	var verificationResp struct {
		Challenge string `json:"challenge"`
	}
	if err := json.Unmarshal(respBytes, &verificationResp); err != nil {
		return "callback endpoint returned invalid verification JSON"
	}
	if subtle.ConstantTimeCompare([]byte(verificationResp.Challenge), []byte(challenge)) != 1 {
		return "callback endpoint challenge mismatch"
	}
	return ""
}

func mintChallenge() (string, error) {
	raw := make([]byte, challengeEntropyBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return "chal_" + base64.RawURLEncoding.EncodeToString(raw), nil
}

func sha256Hex(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
