package grpcapi

import (
	"context"

	"github.com/PapilioVPN/wireguard-node/internal/grpcapi/nodev1"
)

func (s service) Stop(ctx context.Context, request *nodev1.StopRequest) (*nodev1.Empty, error) {
	if err := s.manager.Stop(ctx, request.GetExecutionId()); err != nil {
		return nil, rpcError(err)
	}
	return &nodev1.Empty{}, nil
}
