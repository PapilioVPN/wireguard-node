package grpcapi

import (
	"context"

	"github.com/PapilioVPN/wireguard-node/internal/grpcapi/nodev1"
)

func (s service) ProbeEgress(ctx context.Context, req *nodev1.EgressRequest) (*nodev1.EgressResult, error) {
	out, err := s.manager.ProbeEgress(ctx, req.GetExecutionId())
	if err != nil {
		return nil, rpcError(err)
	}
	return &nodev1.EgressResult{Device: out.Device, Reachable: out.Reachable, HttpStatus: uint32(out.HTTPStatus),
		ElapsedNanoseconds: out.ElapsedNanoseconds, ObservedUnix: out.ObservedUnix}, nil
}
