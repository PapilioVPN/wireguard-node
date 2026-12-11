package grpcapi

import (
	"testing"

	"github.com/PapilioVPN/wireguard-node/internal/grpcapi/nodev1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestSyncRequiresExplicitRoster(t *testing.T) {
	out, err := (service{}).SyncPeers(t.Context(), &nodev1.SyncPeersRequest{
		ExecutionId: "11111111111111111111111111111111",
	})
	if out != nil || status.Code(err) != codes.InvalidArgument {
		t.Fatalf("omitted roster = %+v, %v; want rejected", out, err)
	}
}
