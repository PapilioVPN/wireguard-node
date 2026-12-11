package grpcapi

import (
	"context"
	"math"
	"net/netip"

	"github.com/PapilioVPN/wireguard-node/internal/config"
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

func (s service) Start(ctx context.Context, wire *nodev1.StartRequest) (*nodev1.StartResult, error) {
	req, err := decode(wire)
	if err != nil {
		return nil, rpcError(err)
	}
	out, err := s.manager.Start(ctx, req)
	if err != nil {
		return nil, rpcError(err)
	}
	return &nodev1.StartResult{Info: info(out.Info), Attached: out.Attached, ExcludedPeers: out.ExcludedPeers}, nil
}

func (s service) GetInfo(ctx context.Context, _ *nodev1.Empty) (*nodev1.Info, error) {
	out, err := s.manager.Info(ctx)
	if err != nil {
		return nil, rpcError(err)
	}
	return info(out), nil
}

func decode(req *nodev1.StartRequest) (config.StartRequest, error) {
	base := req.GetConfig()
	if base == nil || base.GetListenPort() > math.MaxUint16 || base.GetMtu() > math.MaxUint16 ||
		len(base.GetAddresses()) > config.MaxAddresses || len(req.GetPeers()) > config.MaxPeers {
		return config.StartRequest{}, config.ErrInvalid
	}
	addresses, err := prefixes(base.GetAddresses())
	if err != nil {
		return config.StartRequest{}, err
	}
	var mtu *uint16
	if base.Mtu != nil {
		value := uint16(base.GetMtu())
		mtu = &value
	}
	peers, err := decodePeers(req.GetPeers())
	if err != nil {
		return config.StartRequest{}, err
	}
	routing, err := decodeRouting(req.GetRouting())
	if err != nil {
		return config.StartRequest{}, err
	}
	return config.StartRequest{Routing: routing, KeepAliveSeconds: req.GetKeepAliveSeconds(), Peers: peers, Config: config.Interface{
		Name: base.GetInterfaceName(), PrivateKey: base.GetPrivateKey(), PresharedKey: base.GetPresharedKey(),
		ListenPort: uint16(base.GetListenPort()), MTU: mtu, Addresses: addresses,
	}}, nil
}

func decodePeers(input []*nodev1.Peer) ([]config.Peer, error) {
	if len(input) > config.MaxPeers {
		return nil, config.ErrInvalid
	}
	out := make([]config.Peer, 0, len(input))
	for _, p := range input {
		peer, err := decodePeer(p)
		if err != nil {
			return nil, err
		}
		out = append(out, peer)
	}
	return out, nil
}

func decodePeer(p *nodev1.Peer) (config.Peer, error) {
	if p == nil || len(p.GetAllowedIps()) > config.MaxPeerIPs {
		return config.Peer{}, config.ErrInvalid
	}
	allowed, err := prefixes(p.GetAllowedIps())
	if err != nil {
		return config.Peer{}, err
	}
	return config.Peer{ID: p.GetId(), PublicKey: p.GetPublicKey(), AllowedIPs: allowed}, nil
}

func prefixes(values []string) ([]netip.Prefix, error) {
	out := make([]netip.Prefix, 0, len(values))
	for _, v := range values {
		prefix, err := netip.ParsePrefix(v)
		if err != nil {
			return nil, config.ErrInvalid
		}
		out = append(out, prefix)
	}
	return out, nil
}

func info(item lifecycle.Info) *nodev1.Info {
	return &nodev1.Info{Started: item.Started, NodeVersion: item.NodeVersion, ExecutionId: item.ExecutionID,
		InterfaceName: item.Interface, InterfaceIndex: int32(item.Index), WireguardToolsVersion: item.WireGuardToolsVersion, Routing: encodeRouting(item.Routing)}
}

func rpcError(err error) error {
	reason := lifecycle.ErrorCode(err)
	code := codes.Unavailable
	switch reason {
	case "invalid_config":
		code = codes.InvalidArgument
	case "stale_execution", "interface_not_started", "egress_probe_disabled", "ipv4_forwarding_disabled", "peer_traffic_drain_required":
		code = codes.FailedPrecondition
	case "interface_occupied", "routing_conflict":
		code = codes.AlreadyExists
	case "egress_probe_busy":
		code = codes.ResourceExhausted
	case "canceled":
		code = codes.Canceled
	case "deadline_exceeded":
		code = codes.DeadlineExceeded
	}
	return status.Error(code, reason)
}
