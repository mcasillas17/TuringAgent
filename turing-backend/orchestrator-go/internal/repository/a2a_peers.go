package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/ids"
)

const (
	A2AServerName                = "a2a"
	MaxA2APeers                  = 64
	MaxA2APeerEndpoints          = 16
	MaxA2APeerEndpointEntryBytes = 768
	maxA2ADisplayNameRunes       = 64
	DefaultA2AAPIKeyHeader       = "X-API-Key"
)

var (
	a2aPeerNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,31}$`)

	ErrA2APeerNotFound      = errors.New("A2A peer not found")
	ErrA2APeerNameTaken     = errors.New("an A2A peer with that name already exists")
	ErrA2APeerNameInvalid   = errors.New("A2A peer name must match ^[a-z][a-z0-9_-]{1,31}$")
	ErrA2APeerLimitExceeded = errors.New("maximum number of A2A peers reached")
)

type A2APeerSkill struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Tags        []string `json:"tags,omitempty"`
}

type A2APeerRecord struct {
	PeerID               string
	Name                 string
	DisplayName          string
	BaseURL              string
	InterfaceURL         string
	EndpointHost         string
	Description          string
	Version              string
	ProtocolVersion      string
	CardSHA256           string
	Skills               []A2APeerSkill
	AuthScheme           string
	AuthHeader           string
	CredentialCiphertext []byte
	CredentialHint       string
	Enabled              bool
	Liveness             string
	StatusMessage        string
	LastCheckedAt        string
	CreatedAt            string
	UpdatedAt            string
}

type A2APeerCardUpdate struct {
	DisplayName     string
	InterfaceURL    string
	EndpointHost    string
	Description     string
	Version         string
	ProtocolVersion string
	CardSHA256      string
	Skills          []A2APeerSkill
	Liveness        string
	StatusMessage   string
	CheckedAt       string
}

type A2APeerEgress struct {
	PeerID       string `json:"peer_id"`
	PeerName     string `json:"peer_name"`
	DisplayName  string `json:"display_name"`
	Endpoint     string `json:"endpoint"`
	EndpointHost string `json:"endpoint_host"`
	ToolName     string `json:"tool_name"`
}

func A2APeerEndpointEntrySize(entry A2APeerEgress) (int, error) {
	encoded, err := json.Marshal(entry)
	return len(encoded), err
}

func ValidateA2APeerName(name string) (string, error) {
	normalized := strings.TrimSpace(strings.ToLower(name))
	if !a2aPeerNamePattern.MatchString(normalized) {
		return "", ErrA2APeerNameInvalid
	}
	return normalized, nil
}

func A2AToolName(peerName string) string {
	return "a2a." + strings.ToLower(strings.TrimSpace(peerName))
}

func A2APeerNameFromTool(toolName string) (string, bool) {
	peerName, ok := strings.CutPrefix(toolName, "a2a.")
	if !ok || !a2aPeerNamePattern.MatchString(peerName) {
		return "", false
	}
	return peerName, true
}

const a2aPeerColumns = `
	id, name, display_name, base_url, interface_url, endpoint_host,
	description, version, protocol_version, card_sha256, skills_json,
	auth_scheme, auth_header, credential_ciphertext, credential_hint,
	enabled, liveness, status_message, COALESCE(last_checked_at, ''),
	created_at, updated_at`

func scanA2APeer(row scanRow) (A2APeerRecord, error) {
	var record A2APeerRecord
	var skillsJSON string
	var enabled int
	if err := row.Scan(
		&record.PeerID, &record.Name, &record.DisplayName, &record.BaseURL, &record.InterfaceURL, &record.EndpointHost,
		&record.Description, &record.Version, &record.ProtocolVersion, &record.CardSHA256, &skillsJSON,
		&record.AuthScheme, &record.AuthHeader, &record.CredentialCiphertext, &record.CredentialHint,
		&enabled, &record.Liveness, &record.StatusMessage, &record.LastCheckedAt,
		&record.CreatedAt, &record.UpdatedAt,
	); err != nil {
		return A2APeerRecord{}, err
	}
	record.Enabled = enabled == 1
	if err := json.Unmarshal([]byte(skillsJSON), &record.Skills); err != nil {
		return A2APeerRecord{}, err
	}
	return record, nil
}

func (r *Repository) CreateA2APeer(ctx context.Context, record A2APeerRecord) (A2APeerRecord, error) {
	name, err := ValidateA2APeerName(record.Name)
	if err != nil {
		return A2APeerRecord{}, err
	}
	record.Name = name
	if record.PeerID == "" {
		record.PeerID = ids.New("a2a")
	}
	if record.ProtocolVersion == "" {
		record.ProtocolVersion = "1.0"
	}
	if record.AuthScheme == "" {
		record.AuthScheme = "none"
	}
	if record.Liveness == "" {
		record.Liveness = "unknown"
	}
	skillsJSON, err := json.Marshal(append([]A2APeerSkill{}, record.Skills...))
	if err != nil {
		return A2APeerRecord{}, err
	}
	timestamp := now()
	record.CreatedAt = timestamp
	record.UpdatedAt = timestamp

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return A2APeerRecord{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var count int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM a2a_peers`).Scan(&count); err != nil {
		return A2APeerRecord{}, err
	}
	if count >= MaxA2APeers {
		return A2APeerRecord{}, ErrA2APeerLimitExceeded
	}
	var ciphertext any
	if len(record.CredentialCiphertext) > 0 {
		ciphertext = record.CredentialCiphertext
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO a2a_peers (
			id, name, display_name, base_url, interface_url, endpoint_host,
			description, version, protocol_version, card_sha256, skills_json,
			auth_scheme, auth_header, credential_ciphertext, credential_hint,
			enabled, liveness, status_message, last_checked_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		record.PeerID, record.Name, record.DisplayName, record.BaseURL, record.InterfaceURL, record.EndpointHost,
		record.Description, record.Version, record.ProtocolVersion, record.CardSHA256, string(skillsJSON),
		record.AuthScheme, record.AuthHeader, ciphertext, record.CredentialHint,
		boolToInt(record.Enabled), record.Liveness, record.StatusMessage, nullableText(record.LastCheckedAt),
		record.CreatedAt, record.UpdatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return A2APeerRecord{}, ErrA2APeerNameTaken
		}
		return A2APeerRecord{}, err
	}
	// Seed the peer's pseudo-server tool row at approval_required so policy
	// management works immediately and a re-registered slug never inherits a
	// prior peer's policy.
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO tools (
			id, server_name, tool_name, policy, schema_json, enabled, discovered_at, mcp_server_id, present
		) VALUES (?, ?, ?, 'approval_required', '{}', ?, ?, NULL, 1)
		ON CONFLICT(server_name, tool_name) DO UPDATE SET
			policy = 'approval_required',
			enabled = excluded.enabled,
			discovered_at = excluded.discovered_at,
			mcp_server_id = NULL,
			present = 1
	`, ids.New("tool"), A2AServerName, A2AToolName(record.Name), boolToInt(record.Enabled), timestamp); err != nil {
		return A2APeerRecord{}, err
	}
	if err := tx.Commit(); err != nil {
		return A2APeerRecord{}, err
	}
	return r.GetA2APeer(ctx, record.PeerID)
}

func (r *Repository) GetA2APeer(ctx context.Context, peerID string) (A2APeerRecord, error) {
	record, err := scanA2APeer(r.db.QueryRowContext(ctx, `SELECT `+a2aPeerColumns+` FROM a2a_peers WHERE id = ?`, peerID))
	if errors.Is(err, sql.ErrNoRows) {
		return A2APeerRecord{}, ErrA2APeerNotFound
	}
	return record, err
}

func (r *Repository) GetA2APeerByName(ctx context.Context, name string) (A2APeerRecord, error) {
	record, err := scanA2APeer(r.db.QueryRowContext(ctx,
		`SELECT `+a2aPeerColumns+` FROM a2a_peers WHERE name = ? COLLATE NOCASE`, strings.TrimSpace(name)))
	if errors.Is(err, sql.ErrNoRows) {
		return A2APeerRecord{}, ErrA2APeerNotFound
	}
	return record, err
}

func (r *Repository) ListA2APeers(ctx context.Context) ([]A2APeerRecord, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT `+a2aPeerColumns+` FROM a2a_peers ORDER BY name COLLATE NOCASE, id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	peers := make([]A2APeerRecord, 0)
	for rows.Next() {
		record, err := scanA2APeer(rows)
		if err != nil {
			return nil, err
		}
		peers = append(peers, record)
	}
	return peers, rows.Err()
}

func (r *Repository) SetA2APeerEnabled(ctx context.Context, peerID string, enabled bool) (A2APeerRecord, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return A2APeerRecord{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var name string
	if err := tx.QueryRowContext(ctx, `SELECT name FROM a2a_peers WHERE id = ?`, peerID).Scan(&name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return A2APeerRecord{}, ErrA2APeerNotFound
		}
		return A2APeerRecord{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE a2a_peers SET enabled = ?, updated_at = ? WHERE id = ?`,
		boolToInt(enabled), now(), peerID); err != nil {
		return A2APeerRecord{}, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tools
		SET enabled = CASE WHEN ? = 1 AND policy <> 'disabled' THEN 1 ELSE 0 END,
			present = CASE WHEN ? = 1 THEN 1 ELSE 0 END
		WHERE server_name = ? AND tool_name = ? AND mcp_server_id IS NULL
	`, boolToInt(enabled), boolToInt(enabled), A2AServerName, A2AToolName(name)); err != nil {
		return A2APeerRecord{}, err
	}
	if err := tx.Commit(); err != nil {
		return A2APeerRecord{}, err
	}
	return r.GetA2APeer(ctx, peerID)
}

func (r *Repository) UpdateA2APeerCard(ctx context.Context, peerID string, update A2APeerCardUpdate) (A2APeerRecord, error) {
	skillsJSON, err := json.Marshal(append([]A2APeerSkill{}, update.Skills...))
	if err != nil {
		return A2APeerRecord{}, err
	}
	checkedAt := update.CheckedAt
	if checkedAt == "" {
		checkedAt = now()
	}
	result, err := r.db.ExecContext(ctx, `
		UPDATE a2a_peers
		SET display_name = ?, interface_url = ?, endpoint_host = ?, description = ?,
			version = ?, protocol_version = ?, card_sha256 = ?, skills_json = ?,
			liveness = ?, status_message = ?, last_checked_at = ?, updated_at = ?
		WHERE id = ?
	`,
		update.DisplayName, update.InterfaceURL, update.EndpointHost, update.Description,
		update.Version, update.ProtocolVersion, update.CardSHA256, string(skillsJSON),
		update.Liveness, update.StatusMessage, checkedAt, now(), peerID,
	)
	if err != nil {
		return A2APeerRecord{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return A2APeerRecord{}, err
	}
	if affected == 0 {
		return A2APeerRecord{}, ErrA2APeerNotFound
	}
	return r.GetA2APeer(ctx, peerID)
}

func (r *Repository) UpdateA2APeerLiveness(ctx context.Context, peerID, liveness, statusMessage string) (A2APeerRecord, error) {
	checkedAt := now()
	result, err := r.db.ExecContext(ctx, `
		UPDATE a2a_peers
		SET liveness = ?, status_message = ?, last_checked_at = ?, updated_at = ?
		WHERE id = ?
	`, liveness, statusMessage, checkedAt, checkedAt, peerID)
	if err != nil {
		return A2APeerRecord{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return A2APeerRecord{}, err
	}
	if affected == 0 {
		return A2APeerRecord{}, ErrA2APeerNotFound
	}
	return r.GetA2APeer(ctx, peerID)
}

func (r *Repository) UpdateA2APeerCredential(
	ctx context.Context,
	peerID string,
	authScheme string,
	authHeader string,
	ciphertext []byte,
	hint string,
) (A2APeerRecord, error) {
	var storedCiphertext any
	if len(ciphertext) > 0 {
		storedCiphertext = ciphertext
	}
	result, err := r.db.ExecContext(ctx, `
		UPDATE a2a_peers
		SET auth_scheme = ?, auth_header = ?, credential_ciphertext = ?, credential_hint = ?, updated_at = ?
		WHERE id = ?
	`, authScheme, authHeader, storedCiphertext, hint, now(), peerID)
	if err != nil {
		return A2APeerRecord{}, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return A2APeerRecord{}, err
	}
	if affected == 0 {
		return A2APeerRecord{}, ErrA2APeerNotFound
	}
	return r.GetA2APeer(ctx, peerID)
}

func (r *Repository) DeleteA2APeer(ctx context.Context, peerID string) (string, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()

	var name string
	if err := tx.QueryRowContext(ctx, `SELECT name FROM a2a_peers WHERE id = ?`, peerID).Scan(&name); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrA2APeerNotFound
		}
		return "", err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM a2a_peers WHERE id = ?`, peerID); err != nil {
		return "", err
	}
	// Remove the peer's tool row so a later peer registered under the same slug
	// starts fresh at approval_required rather than inheriting an earlier policy.
	if _, err := tx.ExecContext(ctx, `
		DELETE FROM tools WHERE server_name = ? AND tool_name = ? AND mcp_server_id IS NULL
	`, A2AServerName, A2AToolName(name)); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return name, nil
}

// A2APeersForTools resolves the enabled, policy-available A2A peer egress
// destinations referenced by selectedTools.
func (r *Repository) A2APeersForTools(ctx context.Context, selectedTools []string) ([]A2APeerEgress, error) {
	peerNames := make([]string, 0)
	for _, selected := range selectedTools {
		serverName, toolName, ok := strings.Cut(selected, "/")
		if !ok || serverName != A2AServerName {
			continue
		}
		peerName, ok := A2APeerNameFromTool(toolName)
		if !ok {
			continue
		}
		available, err := r.PseudoServerToolAvailable(ctx, A2AServerName, toolName)
		if err != nil {
			return nil, err
		}
		if available {
			peerNames = append(peerNames, peerName)
		}
	}
	slices.Sort(peerNames)
	peerNames = slices.Compact(peerNames)
	if len(peerNames) == 0 {
		return []A2APeerEgress{}, nil
	}
	peers, err := r.ListA2APeers(ctx)
	if err != nil {
		return nil, err
	}
	byName := make(map[string]A2APeerRecord, len(peers))
	for _, peer := range peers {
		if peer.Enabled {
			byName[strings.ToLower(peer.Name)] = peer
		}
	}
	result := make([]A2APeerEgress, 0, len(peerNames))
	for _, name := range peerNames {
		peer, ok := byName[name]
		if !ok {
			continue
		}
		result = append(result, A2APeerEgress{
			PeerID:       peer.PeerID,
			PeerName:     peer.Name,
			DisplayName:  A2AEgressDisplayName(peer.DisplayName, peer.PeerID),
			Endpoint:     peer.InterfaceURL,
			EndpointHost: peer.EndpointHost,
			ToolName:     A2AToolName(peer.Name),
		})
	}
	sortA2APeerEgress(result)
	return result, nil
}

func (r *Repository) RunAllowsA2APeer(ctx context.Context, runID, peerID, endpoint, toolName string) (bool, error) {
	decision, err := r.GetRunEgressDecision(ctx, runID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !slices.Contains(decision.SelectedTools, A2AServerName+"/"+toolName) ||
		!slices.Contains(decision.DataCategories, "EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS") ||
		!slices.Contains(decision.DataCategories, "EGRESS_DATA_CATEGORY_TOOL_RESULTS") {
		return false, nil
	}
	for _, destination := range decision.A2APeers {
		if destination.PeerID == peerID && destination.Endpoint == endpoint && destination.ToolName == toolName {
			return true, nil
		}
	}
	return false, nil
}

func (r *Repository) A2ADispatchActive(ctx context.Context, runID, toolName, expectedPolicy string) (bool, error) {
	return pseudoServerDispatchActive(ctx, r.db, A2AServerName, runID, toolName, expectedPolicy)
}

func A2APeersProto(destinations []A2APeerEgress) []*turingv1.A2APeerEgressDestination {
	result := make([]*turingv1.A2APeerEgressDestination, len(destinations))
	for index, destination := range destinations {
		result[index] = &turingv1.A2APeerEgressDestination{
			PeerId:       destination.PeerID,
			PeerName:     destination.PeerName,
			DisplayName:  destination.DisplayName,
			Endpoint:     destination.Endpoint,
			EndpointHost: destination.EndpointHost,
			ToolName:     destination.ToolName,
		}
	}
	return result
}

func cloneA2APeerEgress(input []A2APeerEgress) []A2APeerEgress {
	if len(input) == 0 {
		return []A2APeerEgress{}
	}
	cloned := make([]A2APeerEgress, len(input))
	copy(cloned, input)
	return cloned
}

func sortA2APeerEgress(input []A2APeerEgress) {
	slices.SortFunc(input, compareA2APeerEgress)
}

func compareA2APeerEgress(left, right A2APeerEgress) int {
	if compared := strings.Compare(left.PeerID, right.PeerID); compared != 0 {
		return compared
	}
	return strings.Compare(left.ToolName, right.ToolName)
}

// ValidateA2APeerEgress is the single authoritative validator for an A2A peer
// egress destination across registration, card refresh, challenge signing, and
// decision normalization.
func ValidateA2APeerEgress(destination A2APeerEgress) error {
	if destination.PeerID == "" || destination.PeerName == "" || destination.DisplayName == "" ||
		destination.ToolName == "" || destination.Endpoint == "" || destination.EndpointHost == "" {
		return errors.New("A2A peer egress entry is missing required fields")
	}
	if utf8.RuneCountInString(destination.DisplayName) > maxA2ADisplayNameRunes {
		return errors.New("A2A peer display name exceeds egress limit")
	}
	if destination.ToolName != A2AToolName(destination.PeerName) {
		return errors.New("A2A peer egress tool name does not match peer name")
	}
	endpoint, err := backendegress.ParseKeyedEndpoint(destination.Endpoint)
	if err != nil || endpoint.Class != backendegress.EndpointHTTPS ||
		endpoint.Canonical != destination.Endpoint || endpoint.Host != destination.EndpointHost {
		return errors.New("A2A peer egress endpoint must be a canonical HTTPS URL")
	}
	size, err := A2APeerEndpointEntrySize(destination)
	if err != nil || size > MaxA2APeerEndpointEntryBytes {
		return errors.New("A2A peer egress entry exceeds the consent size budget; use a shorter URL or peer name")
	}
	return nil
}

func A2AEgressDisplayName(displayName, peerID string) string {
	trimmed := strings.TrimSpace(displayName)
	if trimmed == "" {
		trimmed = peerID
	}
	runes := []rune(trimmed)
	if len(runes) <= maxA2ADisplayNameRunes {
		return trimmed
	}
	discriminator := peerID
	if len(discriminator) > 8 {
		discriminator = discriminator[len(discriminator)-8:]
	}
	suffix := []rune("… (" + discriminator + ")")
	keep := maxA2ADisplayNameRunes - len(suffix)
	if keep < 0 {
		keep = 0
	}
	return string(runes[:keep]) + string(suffix)
}
