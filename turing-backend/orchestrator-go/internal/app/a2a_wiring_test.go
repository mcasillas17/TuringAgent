package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestA2AServiceFacetAndIdentityWiring(t *testing.T) {
	app := newTeamTestApp(t, true)
	var ts *httptest.Server
	ts = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"name": "Peer One",
			"supportedInterfaces": []map[string]any{{
				"url": ts.URL, "protocolBinding": "HTTP+JSON", "protocolVersion": "1.0",
			}},
		})
	}))
	defer ts.Close()
	app.A2AService.SetHTTPClient(ts.Client())

	public := turingv1.NewA2AServiceClient(newBufconnClient(t, app.PublicServer))
	internal := turingv1.NewA2AServiceClient(newBufconnClient(t, app.InternalServer))
	publicCtx := metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer client")
	runtimeCtx := metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer internal")
	approvalConsumerCtx := metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer internal-approval-consumer")

	// Public client can manage peers, but cannot access internal tool RPCs.
	registered, err := public.RegisterA2APeer(publicCtx, &turingv1.RegisterA2APeerRequest{
		Name: "peer-one", BaseUrl: ts.URL, ConsentAcknowledged: true,
	})
	if err != nil {
		t.Fatalf("public RegisterA2APeer: %v", err)
	}
	if registered.GetToolName() != "a2a.peer-one" || registered.GetEnabled() {
		t.Fatalf("registered peer = %+v, want a2a.peer-one disabled until enabled", registered)
	}
	// Newly registered peer stays disabled until explicitly enabled.
	tools, err := internal.ListA2ATools(runtimeCtx, &turingv1.ListA2AToolsRequest{})
	if err != nil || len(tools.GetTools()) != 0 {
		t.Fatalf("runtime ListA2ATools before enable = %+v, %v; want 0 tools", tools, err)
	}
	if _, err := public.SetA2APeerEnabled(publicCtx, &turingv1.SetA2APeerEnabledRequest{
		PeerId: registered.GetPeerId(), Enabled: true,
	}); err != nil {
		t.Fatalf("public SetA2APeerEnabled: %v", err)
	}
	if _, err := public.ListA2ATools(publicCtx, &turingv1.ListA2AToolsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("public ListA2ATools = %v, want PermissionDenied", err)
	}
	if _, err := public.CallA2ATool(publicCtx, &turingv1.CallA2AToolRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("public CallA2ATool = %v, want PermissionDenied", err)
	}

	// Runtime identity can list/call tools once enabled, but cannot manage peers.
	tools, err = internal.ListA2ATools(runtimeCtx, &turingv1.ListA2AToolsRequest{})
	if err != nil || len(tools.GetTools()) != 1 || tools.GetTools()[0].GetToolName() != "a2a.peer-one" {
		t.Fatalf("runtime ListA2ATools = %+v, %v", tools, err)
	}
	if _, err := internal.CallA2ATool(runtimeCtx, &turingv1.CallA2AToolRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Fatalf("runtime CallA2ATool = %v, want InvalidArgument from handler", err)
	}
	if _, err := internal.ListA2APeers(runtimeCtx, &turingv1.ListA2APeersRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("runtime ListA2APeers = %v, want PermissionDenied", err)
	}
	if _, err := internal.DeleteA2APeer(runtimeCtx, &turingv1.DeleteA2APeerRequest{PeerId: registered.GetPeerId()}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("runtime DeleteA2APeer = %v, want PermissionDenied", err)
	}

	// Approval-consumer identity cannot access any A2A RPC.
	if _, err := internal.ListA2ATools(approvalConsumerCtx, &turingv1.ListA2AToolsRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("approval-consumer ListA2ATools = %v, want PermissionDenied", err)
	}
	if _, err := internal.CallA2ATool(approvalConsumerCtx, &turingv1.CallA2AToolRequest{}); status.Code(err) != codes.PermissionDenied {
		t.Fatalf("approval-consumer CallA2ATool = %v, want PermissionDenied", err)
	}
}
