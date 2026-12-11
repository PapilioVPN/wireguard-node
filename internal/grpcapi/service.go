package grpcapi

import (
	"context"
	"math"
	"net/netip"

	"github.com/PapilioVPN/wireguard-node/internal/grpcapi/nodev1"
	"github.com/PapilioVPN/wireguard-node/internal/lifecycle"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type service struct {
	nodev1.UnimplementedNodeServer
	manager *lifecycle.Manager
}

func New(manager *lifecycle.Manager) *grpc.Server {
	server := grpc.NewServer(grpc.MaxRecvMsgSize(4 << 20))
	nodev1.RegisterNodeServer(server, service{manager: manager})
	return server
}

func (s service) Start(ctx context.Context, input *nodev1.StartRequest) (*nodev1.Status, error) {
	req, err := request(input)
	if err != nil {
		return nil, rpcError(err)
	}
	state, err := s.manager.Start(ctx, req)
	return response(state, err)
}

func (s service) GetStatus(ctx context.Context, _ *nodev1.Empty) (*nodev1.Status, error) {
	state, err := s.manager.Status(ctx)
	return response(state, err)
}

func (s service) Stop(ctx context.Context, req *nodev1.StopRequest) (*nodev1.Empty, error) {
	if err := s.manager.Stop(ctx, req.GetExecutionId()); err != nil {
		return nil, rpcError(err)
	}
	return &nodev1.Empty{}, nil
}

func (s service) ValidateConfig(_ context.Context, input *nodev1.StartRequest) (*nodev1.Empty, error) {
	req, err := request(input)
	if err == nil {
		err = lifecycle.Validate(req)
	}
	if err != nil {
		return nil, rpcError(err)
	}
	return &nodev1.Empty{}, nil
}

func request(in *nodev1.StartRequest) (lifecycle.StartRequest, error) {
	if in.GetListenPort() > math.MaxUint16 || in.GetMtu() > math.MaxUint16 || len(in.GetPeers()) > 4096 {
		return lifecycle.StartRequest{}, lifecycle.ErrInvalidConfig
	}
	addrs, err := prefixes(in.GetAddresses())
	if err != nil {
		return lifecycle.StartRequest{}, err
	}
	out := lifecycle.StartRequest{
		Interface: in.GetInterface(), PrivateKey: in.GetPrivateKey(), ListenPort: uint16(in.GetListenPort()),
		Addresses: addrs, MTU: uint16(in.GetMtu()), KeepAliveSeconds: in.GetKeepAliveSeconds(),
		Peers: make([]lifecycle.Peer, 0, len(in.GetPeers())),
	}
	for _, peer := range in.GetPeers() {
		ips, err := prefixes(peer.GetAllowedIps())
		if err != nil {
			return lifecycle.StartRequest{}, err
		}
		out.Peers = append(out.Peers, lifecycle.Peer{PublicKey: peer.GetPublicKey(), PresharedKey: peer.GetPresharedKey(), AllowedIPs: ips})
	}
	return out, nil
}

func prefixes(raw []string) ([]netip.Prefix, error) {
	if len(raw) > 64 {
		return nil, lifecycle.ErrInvalidConfig
	}
	out := make([]netip.Prefix, 0, len(raw))
	for _, v := range raw {
		prefix, err := netip.ParsePrefix(v)
		if err != nil {
			return nil, lifecycle.ErrInvalidConfig
		}
		out = append(out, prefix)
	}
	return out, nil
}

func response(s lifecycle.Status, err error) (*nodev1.Status, error) {
	if err != nil {
		return nil, rpcError(err)
	}
	return &nodev1.Status{State: s.State, NodeVersion: s.NodeVersion, Interface: s.Interface,
		Index: int32(s.Index), ExecutionId: s.ExecutionID, ListenPort: uint32(s.ListenPort)}, nil
}

func rpcError(err error) error {
	reason := lifecycle.ErrorCode(err)
	code := codes.Unavailable
	switch reason {
	case "invalid_config":
		code = codes.InvalidArgument
	case "interface_conflict":
		code = codes.AlreadyExists
	case "stale_execution":
		code = codes.FailedPrecondition
	case "canceled":
		code = codes.Canceled
	case "deadline_exceeded":
		code = codes.DeadlineExceeded
	}
	return status.Error(code, reason)
}
