package grpcapi

import (
	"context"
	"net/netip"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/grpcapi/nodev1"
)

func (s service) ValidateConfig(_ context.Context, req *nodev1.StartRequest) (*nodev1.Validation, error) {
	in, err := decode(req)
	if err != nil {
		return nil, rpcError(err)
	}
	out, err := config.Validate(in)
	if err != nil {
		return nil, rpcError(err)
	}
	return &nodev1.Validation{InterfaceName: out.InterfaceName, ListenPort: uint32(out.ListenPort), PublicKey: out.PublicKey,
		EligiblePeers: uint32(out.EligiblePeers), ExcludedPeers: out.ExcludedPeers}, nil
}

func (s service) InspectInterface(ctx context.Context, req *nodev1.InspectRequest) (*nodev1.InterfaceConfiguration, error) {
	out, err := s.manager.InspectInterface(ctx, req.GetExecutionId())
	if err != nil {
		return nil, rpcError(err)
	}
	return &nodev1.InterfaceConfiguration{PublicKey: out.PublicKey, ListenPort: uint32(out.ListenPort), Mtu: out.MTU,
		FirewallMark: out.FirewallMark, Addresses: encodePrefixes(out.Addresses)}, nil
}

func (s service) ListPeers(ctx context.Context, req *nodev1.PeerPageRequest) (*nodev1.PeerPage, error) {
	out, err := s.manager.ListPeers(ctx, req.GetExecutionId(), req.GetAfter(), req.GetLimit())
	if err != nil {
		return nil, rpcError(err)
	}
	result := &nodev1.PeerPage{Peers: make([]*nodev1.PeerObservation, 0, len(out.Peers)),
		NextAfter: out.NextAfter, ObservedUnixNano: out.ObservedUnixNano}
	for _, row := range out.Peers {
		result.Peers = append(result.Peers, &nodev1.PeerObservation{PublicKey: row.PublicKey, AllowedIps: encodePrefixes(row.AllowedIPs),
			AllowedIpsTruncated: row.AllowedIPsTruncated, EndpointPort: uint32(row.EndpointPort), Activity: encodeActivity(row.PeerActivity),
			NativeTraffic: &nodev1.Traffic{UplinkBytes: row.NativeTraffic.UplinkBytes, DownlinkBytes: row.NativeTraffic.DownlinkBytes}})
	}
	return result, nil
}

func encodePrefixes(prefixes []netip.Prefix) []string {
	out := make([]string, len(prefixes))
	for i, p := range prefixes {
		out[i] = p.String()
	}
	return out
}
