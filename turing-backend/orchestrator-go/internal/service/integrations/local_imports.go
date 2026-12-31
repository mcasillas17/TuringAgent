package integrations

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/memoryfiles"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	maxLocalImportSourceIdentityRunes = 160
	maxLocalImportPayloadBytes        = 256 * 1024
	maxLocalImportItems               = 64
	maxLocalImportPreviewRunes        = 240
)

type parsedLocalImportItem struct {
	ItemKey            string
	Title              string
	Body               string
	ContentHash        string
	IgnoredClaimNotice string
}

type parsedLocalImport struct {
	SourceIdentity string
	Format         string
	PayloadSHA256  string
	Items          []parsedLocalImportItem
	Warnings       []string
}

func (s *Server) PreviewLocalImport(ctx context.Context, req *turingv1.PreviewLocalImportRequest) (*turingv1.PreviewLocalImportResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	parsed, err := parseLocalImportPayload(req.GetSourceIdentity(), req.GetFormat(), req.GetContent())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	existing, alreadyImported, err := s.repo.FindActiveLocalImportByHash(ctx, parsed.SourceIdentity, parsed.PayloadSHA256)
	if err != nil {
		return nil, status.Error(codes.Internal, "check local import history failed")
	}
	activeHashes, err := s.repo.ActiveLocalImportContentHashes(ctx, parsed.SourceIdentity)
	if err != nil {
		return nil, status.Error(codes.Internal, "check local import item hashes failed")
	}

	seen := map[string]struct{}{}
	previewItems := make([]*turingv1.LocalImportPreviewItem, 0, len(parsed.Items))
	newCount := int32(0)
	dupCount := int32(0)
	for _, item := range parsed.Items {
		_, existsInDB := activeHashes[item.ContentHash]
		_, dupInBatch := seen[item.ContentHash]
		seen[item.ContentHash] = struct{}{}
		dup := alreadyImported || existsInDB || dupInBatch
		if dup {
			dupCount++
		} else {
			newCount++
		}
		previewItems = append(previewItems, &turingv1.LocalImportPreviewItem{
			ItemKey:            item.ItemKey,
			Title:              item.Title,
			BodyPreview:        truncateRunes(item.Body, maxLocalImportPreviewRunes),
			ContentHash:        item.ContentHash,
			AlreadyImported:    dup,
			TargetKind:         repository.MemoryCandidateKindBelief,
			IgnoredClaimNotice: item.IgnoredClaimNotice,
		})
	}
	return &turingv1.PreviewLocalImportResponse{
		SourceIdentity:     parsed.SourceIdentity,
		Format:             req.GetFormat(),
		PayloadSha256:      parsed.PayloadSHA256,
		AlreadyImported:    alreadyImported,
		ExistingImportId:   existing.ImportID,
		NewItemCount:       newCount,
		DuplicateItemCount: dupCount,
		Items:              previewItems,
		Warnings:           parsed.Warnings,
	}, nil
}

func (s *Server) CommitLocalImport(ctx context.Context, req *turingv1.CommitLocalImportRequest) (*turingv1.LocalImportRecord, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	parsed, err := parseLocalImportPayload(req.GetSourceIdentity(), req.GetFormat(), req.GetContent())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	expectedHash := strings.ToLower(strings.TrimSpace(req.GetExpectedPayloadSha256()))
	if expectedHash == "" {
		return nil, status.Error(codes.FailedPrecondition, "preview the import first and supply expected_payload_sha256 before committing")
	}
	if expectedHash != parsed.PayloadSHA256 {
		return nil, status.Error(codes.FailedPrecondition, "import content changed since preview; preview again before committing")
	}

	items := make([]repository.CommitLocalImportItemInput, 0, len(parsed.Items))
	for _, item := range parsed.Items {
		items = append(items, repository.CommitLocalImportItemInput{
			ItemKey:     item.ItemKey,
			Title:       item.Title,
			Body:        item.Body,
			ContentHash: item.ContentHash,
		})
	}
	rec, err := s.repo.CommitLocalImport(ctx, repository.CommitLocalImportInput{
		SourceIdentity: parsed.SourceIdentity,
		Format:         parsed.Format,
		PayloadSHA256:  parsed.PayloadSHA256,
		Items:          items,
	})
	if err != nil {
		return nil, localImportError(err, "commit local import failed")
	}
	return localImportToProto(rec), nil
}

func (s *Server) ListLocalImports(ctx context.Context, _ *turingv1.ListLocalImportsRequest) (*turingv1.ListLocalImportsResponse, error) {
	imports, err := s.repo.ListLocalImports(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "list local imports failed")
	}
	out := make([]*turingv1.LocalImportRecord, 0, len(imports))
	for _, rec := range imports {
		out = append(out, localImportToProto(rec))
	}
	return &turingv1.ListLocalImportsResponse{Imports: out}, nil
}

func (s *Server) PromoteLocalImportItem(ctx context.Context, req *turingv1.PromoteLocalImportItemRequest) (*turingv1.PromoteLocalImportItemResponse, error) {
	if req == nil || strings.TrimSpace(req.GetImportId()) == "" || strings.TrimSpace(req.GetItemId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "import_id and item_id are required")
	}
	item, note, err := s.repo.PromoteLocalImportItem(ctx, req.GetImportId(), req.GetItemId(), strings.TrimSpace(req.GetExpectedContentHash()))
	if err != nil {
		return nil, localImportError(err, "promote local import item failed")
	}
	return &turingv1.PromoteLocalImportItemResponse{
		Item:           localImportItemToProto(item),
		PromotedNoteId: note.NoteID,
	}, nil
}

func (s *Server) RollbackLocalImport(ctx context.Context, req *turingv1.RollbackLocalImportRequest) (*turingv1.RollbackLocalImportResponse, error) {
	if req == nil || strings.TrimSpace(req.GetImportId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "import_id is required")
	}
	res, err := s.repo.RollbackLocalImport(ctx, req.GetImportId())
	if err != nil {
		return nil, localImportError(err, "rollback local import failed")
	}
	return &turingv1.RollbackLocalImportResponse{
		Record:            localImportToProto(res.Record),
		InboxFilesRemoved: int32(res.InboxFilesRemoved),
		BeliefsRemoved:    int32(res.BeliefsRemoved),
	}, nil
}

func parseLocalImportPayload(rawSource string, format turingv1.LocalImportFormat, rawContent string) (parsedLocalImport, error) {
	source := strings.TrimSpace(rawSource)
	if source == "" {
		return parsedLocalImport{}, errors.New("source_identity is required")
	}
	if utf8.RuneCountInString(source) > maxLocalImportSourceIdentityRunes || strings.IndexFunc(source, isForbiddenInCredential) >= 0 {
		return parsedLocalImport{}, errors.New("source_identity is invalid or too long")
	}
	if !utf8.ValidString(rawContent) {
		return parsedLocalImport{}, errors.New("import content must be valid UTF-8 text")
	}
	normalized := strings.ReplaceAll(rawContent, "\r\n", "\n")
	if strings.TrimSpace(normalized) == "" {
		return parsedLocalImport{}, errors.New("import content is empty")
	}
	if len([]byte(normalized)) > maxLocalImportPayloadBytes {
		return parsedLocalImport{}, fmt.Errorf("import content exceeds %d bytes", maxLocalImportPayloadBytes)
	}
	sum := sha256.Sum256([]byte(normalized))
	payloadHash := hex.EncodeToString(sum[:])

	var formatStr string
	var items []parsedLocalImportItem
	var warnings []string
	var err error
	switch format {
	case turingv1.LocalImportFormat_LOCAL_IMPORT_FORMAT_MARKDOWN:
		formatStr = repository.LocalImportFormatMarkdown
		items, warnings, err = parseMarkdownImport(source, normalized)
	case turingv1.LocalImportFormat_LOCAL_IMPORT_FORMAT_JSON:
		formatStr = repository.LocalImportFormatJSON
		items, warnings, err = parseJSONImport(source, normalized)
	default:
		return parsedLocalImport{}, errors.New("format must be MARKDOWN or JSON")
	}
	if err != nil {
		return parsedLocalImport{}, err
	}
	if len(items) == 0 {
		return parsedLocalImport{}, errors.New("import produced no candidate items")
	}
	if len(items) > maxLocalImportItems {
		return parsedLocalImport{}, fmt.Errorf("import contains %d items, over the %d-item ceiling", len(items), maxLocalImportItems)
	}
	return parsedLocalImport{
		SourceIdentity: source,
		Format:         formatStr,
		PayloadSHA256:  payloadHash,
		Items:          items,
		Warnings:       warnings,
	}, nil
}

func parseMarkdownImport(sourceIdentity, text string) ([]parsedLocalImportItem, []string, error) {
	var warnings []string
	ignoredNotice := ""

	body := text
	// Strip optional leading YAML frontmatter and reject any attempt to claim
	// profile/persona/policy promotion.
	if strings.HasPrefix(body, "---\n") {
		if end := strings.Index(body[4:], "\n---\n"); end >= 0 {
			fm := body[4 : 4+end]
			body = body[4+end+5:]
			for _, line := range strings.Split(fm, "\n") {
				lower := strings.ToLower(strings.TrimSpace(line))
				if strings.HasPrefix(lower, "kind:") || strings.HasPrefix(lower, "tier:") || strings.HasPrefix(lower, "target:") {
					if strings.Contains(lower, "profile") || strings.Contains(lower, "persona") || strings.Contains(lower, "policy") {
						ignoredNotice = "Frontmatter target (profile/persona/policy) ignored: imported text enters only as an inert local_only belief candidate until explicitly promoted."
						warnings = append(warnings, ignoredNotice)
					}
				}
			}
		}
	}

	type mdSection struct {
		title string
		lines []string
	}
	var sections []mdSection
	var current *mdSection
	inFence := false

	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
		}
		if !inFence && (strings.HasPrefix(trimmed, "# ") || strings.HasPrefix(trimmed, "## ")) {
			heading := strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
			if heading != "" {
				sections = append(sections, mdSection{title: heading})
				current = &sections[len(sections)-1]
				continue
			}
		}
		if current == nil {
			sections = append(sections, mdSection{title: sourceIdentity})
			current = &sections[len(sections)-1]
		}
		current.lines = append(current.lines, line)
	}

	items := make([]parsedLocalImportItem, 0, len(sections))
	for i, sec := range sections {
		content := strings.TrimSpace(strings.Join(sec.lines, "\n"))
		if content == "" {
			continue
		}
		if len([]byte(content)) > memoryfiles.MaxCandidateBodyBytes {
			return nil, nil, fmt.Errorf("markdown section %q exceeds %d bytes", sec.title, memoryfiles.MaxCandidateBodyBytes)
		}
		title := truncateRunes(strings.TrimSpace(sec.title), 120)
		if title == "" {
			title = fmt.Sprintf("%s #%d", sourceIdentity, i+1)
		}
		items = append(items, parsedLocalImportItem{
			ItemKey:            fmt.Sprintf("md:%d", len(items)+1),
			Title:              title,
			Body:               content,
			ContentHash:        localImportItemHash(title, content),
			IgnoredClaimNotice: ignoredNotice,
		})
	}
	return items, warnings, nil
}

type rawJSONImportItem struct {
	ID      string `json:"id"`
	Key     string `json:"key"`
	Title   string `json:"title"`
	Body    string `json:"body"`
	Content string `json:"content"`
	Text    string `json:"text"`
	Kind    string `json:"kind"`
	Tier    string `json:"tier"`
	Target  string `json:"target"`
}

func parseJSONImport(sourceIdentity, text string) ([]parsedLocalImportItem, []string, error) {
	trimmed := strings.TrimSpace(text)
	var rawItems []rawJSONImportItem
	switch {
	case strings.HasPrefix(trimmed, "["):
		if err := json.Unmarshal([]byte(trimmed), &rawItems); err != nil {
			return nil, nil, errors.New("JSON import array is malformed")
		}
	case strings.HasPrefix(trimmed, "{"):
		var wrapper struct {
			Items    []rawJSONImportItem `json:"items"`
			Notes    []rawJSONImportItem `json:"notes"`
			Memories []rawJSONImportItem `json:"memories"`
			rawJSONImportItem
		}
		if err := json.Unmarshal([]byte(trimmed), &wrapper); err != nil {
			return nil, nil, errors.New("JSON import object is malformed")
		}
		switch {
		case len(wrapper.Items) > 0:
			rawItems = wrapper.Items
		case len(wrapper.Notes) > 0:
			rawItems = wrapper.Notes
		case len(wrapper.Memories) > 0:
			rawItems = wrapper.Memories
		default:
			rawItems = []rawJSONImportItem{wrapper.rawJSONImportItem}
		}
	default:
		return nil, nil, errors.New("JSON import must be a JSON object or array")
	}

	var warnings []string
	items := make([]parsedLocalImportItem, 0, len(rawItems))
	for i, raw := range rawItems {
		body := strings.TrimSpace(raw.Body)
		if body == "" {
			body = strings.TrimSpace(raw.Content)
		}
		if body == "" {
			body = strings.TrimSpace(raw.Text)
		}
		if body == "" {
			continue
		}
		if len([]byte(body)) > memoryfiles.MaxCandidateBodyBytes {
			return nil, nil, fmt.Errorf("JSON item %d exceeds %d bytes", i+1, memoryfiles.MaxCandidateBodyBytes)
		}
		title := truncateRunes(strings.TrimSpace(raw.Title), 120)
		if title == "" {
			title = fmt.Sprintf("%s #%d", sourceIdentity, len(items)+1)
		}
		key := strings.TrimSpace(raw.Key)
		if key == "" {
			key = strings.TrimSpace(raw.ID)
		}
		if key == "" {
			key = fmt.Sprintf("json:%d", len(items)+1)
		}
		key = truncateRunes(key, 120)

		notice := ""
		claimed := strings.ToLower(strings.TrimSpace(raw.Kind + " " + raw.Tier + " " + raw.Target))
		if strings.Contains(claimed, "profile") || strings.Contains(claimed, "persona") || strings.Contains(claimed, "policy") {
			notice = "Declared kind/tier (profile/persona/policy) ignored: imported text enters only as an inert local_only belief candidate until explicitly promoted."
			warnings = append(warnings, fmt.Sprintf("%s: %s", title, notice))
		}
		items = append(items, parsedLocalImportItem{
			ItemKey:            key,
			Title:              title,
			Body:               body,
			ContentHash:        localImportItemHash(title, body),
			IgnoredClaimNotice: notice,
		})
	}
	return items, warnings, nil
}

func localImportItemHash(title, body string) string {
	sum := sha256.Sum256([]byte("con003-v1\x00" + title + "\x00" + body))
	return hex.EncodeToString(sum[:])
}

func truncateRunes(s string, maxRunes int) string {
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	return string(runes[:maxRunes])
}

func localImportError(err error, fallback string) error {
	switch {
	case errors.Is(err, repository.ErrLocalImportNotFound),
		errors.Is(err, repository.ErrLocalImportItemNotFound),
		errors.Is(err, repository.ErrMemoryCandidateNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, repository.ErrMemoryVaultUnavailable):
		return status.Error(codes.FailedPrecondition, "memory vault is not configured; local imports require a mounted memory vault")
	case errors.Is(err, repository.ErrLocalImportAlreadyRolled),
		errors.Is(err, repository.ErrLocalImportItemNotPending),
		errors.Is(err, repository.ErrMemoryCandidateChanged):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, repository.ErrLocalImportInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, fallback)
	}
}

func localImportToProto(rec repository.LocalMemoryImport) *turingv1.LocalImportRecord {
	format := turingv1.LocalImportFormat_LOCAL_IMPORT_FORMAT_UNSPECIFIED
	switch rec.Format {
	case repository.LocalImportFormatMarkdown:
		format = turingv1.LocalImportFormat_LOCAL_IMPORT_FORMAT_MARKDOWN
	case repository.LocalImportFormatJSON:
		format = turingv1.LocalImportFormat_LOCAL_IMPORT_FORMAT_JSON
	}
	st := turingv1.LocalImportStatus_LOCAL_IMPORT_STATUS_UNSPECIFIED
	switch rec.Status {
	case repository.LocalImportStatusCommitted:
		st = turingv1.LocalImportStatus_LOCAL_IMPORT_STATUS_COMMITTED
	case repository.LocalImportStatusRolledBack:
		st = turingv1.LocalImportStatus_LOCAL_IMPORT_STATUS_ROLLED_BACK
	}
	items := make([]*turingv1.LocalImportItem, 0, len(rec.Items))
	pendingCount := int32(0)
	promotedCount := int32(0)
	for _, item := range rec.Items {
		switch item.Status {
		case repository.LocalImportItemStatusPending:
			pendingCount++
		case repository.LocalImportItemStatusPromoted:
			promotedCount++
		}
		items = append(items, localImportItemToProto(item))
	}
	return &turingv1.LocalImportRecord{
		ImportId:         rec.ImportID,
		SourceIdentity:   rec.SourceIdentity,
		Format:           format,
		PayloadSha256:    rec.PayloadSHA256,
		Status:           st,
		ItemCount:        int32(len(rec.Items)),
		PendingCount:     pendingCount,
		PromotedCount:    promotedCount,
		IdempotentReplay: rec.IdempotentReplay,
		CreatedAt:        parseTimestamp(rec.CreatedAt),
		RolledBackAt:     parseTimestamp(rec.RolledBackAt),
		Items:            items,
	}
}

func localImportItemToProto(item repository.LocalMemoryImportItem) *turingv1.LocalImportItem {
	st := turingv1.LocalImportItemStatus_LOCAL_IMPORT_ITEM_STATUS_UNSPECIFIED
	switch item.Status {
	case repository.LocalImportItemStatusPending:
		st = turingv1.LocalImportItemStatus_LOCAL_IMPORT_ITEM_STATUS_PENDING
	case repository.LocalImportItemStatusPromoted:
		st = turingv1.LocalImportItemStatus_LOCAL_IMPORT_ITEM_STATUS_PROMOTED
	case repository.LocalImportItemStatusRejected:
		st = turingv1.LocalImportItemStatus_LOCAL_IMPORT_ITEM_STATUS_REJECTED
	case repository.LocalImportItemStatusRolledBack:
		st = turingv1.LocalImportItemStatus_LOCAL_IMPORT_ITEM_STATUS_ROLLED_BACK
	}
	return &turingv1.LocalImportItem{
		ItemId:         item.ItemID,
		ItemKey:        item.ItemKey,
		Title:          item.Title,
		ContentHash:    item.ContentHash,
		InboxPath:      item.InboxPath,
		NoteId:         item.NoteID,
		PromotedNoteId: item.PromotedNoteID,
		Status:         st,
		CreatedAt:      parseTimestamp(item.CreatedAt),
		UpdatedAt:      parseTimestamp(item.UpdatedAt),
	}
}
