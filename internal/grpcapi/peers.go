package grpcapi

import (
	"context"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/grpcapi/nodev1"
)

func (s service) SyncPeers(ctx context.Context, req *nodev1.SyncPeersRequest) (*nodev1.SyncResult, error) {
	if req.GetRoster() == nil {
		return nil, rpcError(config.ErrInvalid)
	}
	input, err := decodePeers(req.GetRoster().GetPeers())
	if err != nil {
		return nil, rpcError(err)
	}
	out, err := s.manager.SyncPeers(ctx, req.GetExecutionId(), input)
	if err != nil {
		return nil, rpcError(err)
	}
	return &nodev1.SyncResult{Added: out.Added, Updated: out.Updated, Removed: out.Removed,
		ExcludedPeers: out.ExcludedPeers}, nil
}
