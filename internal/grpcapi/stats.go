package grpcapi

import (
	"context"

	"github.com/PapilioVPN/wireguard-node/internal/grpcapi/nodev1"
)

func (s service) GetInterfaceTraffic(ctx context.Context, req *nodev1.InterfaceTrafficRequest) (*nodev1.Traffic, error) {
	out, err := s.manager.InterfaceTraffic(ctx, req.GetExecutionId(), req.GetResetBaseline())
	if err != nil {
		return nil, rpcError(err)
	}
	return &nodev1.Traffic{UplinkBytes: out.UplinkBytes, DownlinkBytes: out.DownlinkBytes}, nil
}
