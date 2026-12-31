package integrations

import (
	"context"
	"errors"
	"strings"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Server) GetConnectorLifecycle(ctx context.Context, req *turingv1.GetConnectorLifecycleRequest) (*turingv1.ConnectorLifecycle, error) {
	if req == nil || strings.TrimSpace(req.GetConnectionId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "connection_id is required")
	}
	lc, err := s.repo.GetConnectorLifecycle(ctx, req.GetConnectionId())
	if err != nil {
		return nil, connectionError(err, "get connector lifecycle failed")
	}
	return lifecycleToProto(lc), nil
}

func (s *Server) PropagateConnectorSourceDeletion(ctx context.Context, req *turingv1.PropagateConnectorSourceDeletionRequest) (*turingv1.PropagateConnectorSourceDeletionResponse, error) {
	if req == nil || strings.TrimSpace(req.GetConnectionId()) == "" {
		return nil, status.Error(codes.InvalidArgument, "connection_id is required")
	}
	if len(req.GetExternalItemIds()) == 0 {
		return nil, status.Error(codes.InvalidArgument, "at least one external_item_id is required")
	}
	res, err := s.repo.PropagateConnectorSourceDeletion(ctx, req.GetConnectionId(), req.GetExternalItemIds())
	if err != nil {
		if errors.Is(err, repository.ErrConnectorSourceItemInvalid) {
			return nil, status.Error(codes.InvalidArgument, err.Error())
		}
		return nil, connectionError(err, "propagate connector source deletion failed")
	}
	return &turingv1.PropagateConnectorSourceDeletionResponse{
		ConnectionId:       res.ConnectionID,
		ItemsMarkedDeleted: int32(res.ItemsMarkedDeleted),
		CandidatesRemoved:  int32(res.CandidatesRemoved),
		NotesWithdrawn:     int32(res.NotesWithdrawn),
	}, nil
}

func lifecycleToProto(lc repository.ConnectorLifecycle) *turingv1.ConnectorLifecycle {
	kind := turingv1.IntegrationProvider_INTEGRATION_PROVIDER_UNSPECIFIED
	if entry, known := providerByStorageKey(lc.Provider); known {
		kind = entry.kind
	}
	syncState := turingv1.ConnectorSyncState_CONNECTOR_SYNC_STATE_UNSPECIFIED
	switch lc.SyncState {
	case repository.ConnectorSyncStateIdle:
		syncState = turingv1.ConnectorSyncState_CONNECTOR_SYNC_STATE_IDLE
	case repository.ConnectorSyncStateSyncing:
		syncState = turingv1.ConnectorSyncState_CONNECTOR_SYNC_STATE_SYNCING
	case repository.ConnectorSyncStatePaused:
		syncState = turingv1.ConnectorSyncState_CONNECTOR_SYNC_STATE_PAUSED
	case repository.ConnectorSyncStateRevoked:
		syncState = turingv1.ConnectorSyncState_CONNECTOR_SYNC_STATE_REVOKED
	case repository.ConnectorSyncStateError:
		syncState = turingv1.ConnectorSyncState_CONNECTOR_SYNC_STATE_ERROR
	}
	trustClass := lc.TrustClass
	if trustClass == "" {
		trustClass = repository.ConnectorTrustClassUntrusted
	}
	revokeLimit := lc.ProviderRevokeLimit
	if revokeLimit == "" {
		revokeLimit = providerRevokeLimit(lc.Provider)
	}
	return &turingv1.ConnectorLifecycle{
		ConnectionId:        lc.ConnectionID,
		Provider:            kind,
		TrustClass:          trustClass,
		SyncCursor:          lc.SyncCursor,
		SyncGeneration:      lc.SyncGeneration,
		SyncState:           syncState,
		ScopeSnapshot:       append([]string(nil), lc.ScopeSnapshot...),
		ProviderRevokeLimit: revokeLimit,
		ActiveSourceItems:   int32(lc.ActiveSourceItems),
		DeletedSourceItems:  int32(lc.DeletedSourceItems),
		LastErrorCode:       lc.LastErrorCode,
		LastSyncedAt:        parseTimestamp(lc.LastSyncedAt),
		LastRotatedAt:       parseTimestamp(lc.LastRotatedAt),
		RevokedAt:           parseTimestamp(lc.RevokedAt),
		UpdatedAt:           parseTimestamp(lc.UpdatedAt),
	}
}
