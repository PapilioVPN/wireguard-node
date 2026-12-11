package grpcapi

import (
	"context"

	"github.com/PapilioVPN/wireguard-node/internal/grpcapi/nodev1"
	"github.com/PapilioVPN/wireguard-node/internal/stats"
)

func (s service) GetInterfaceTraffic(ctx context.Context, req *nodev1.InterfaceTrafficRequest) (*nodev1.Traffic, error) {
	out, err := s.manager.InterfaceTraffic(ctx, req.GetExecutionId(), req.GetResetBaseline())
	if err != nil {
		return nil, rpcError(err)
	}
	return &nodev1.Traffic{UplinkBytes: out.UplinkBytes, DownlinkBytes: out.DownlinkBytes}, nil
}

func (s service) GetPeerTraffic(ctx context.Context, req *nodev1.PeerTrafficRequest) (*nodev1.PeerTrafficResult, error) {
	usage, err := s.manager.PeerTraffic(ctx, req.GetExecutionId(), req.GetPeerId(), req.GetResetBaseline())
	if err != nil {
		return nil, rpcError(err)
	}
	return &nodev1.PeerTrafficResult{Rows: encodeUsage(usage)}, nil
}

func (s service) DrainPeerTraffic(ctx context.Context, req *nodev1.PeerTrafficDrainRequest) (*nodev1.PeerTrafficDrainResult, error) {
	out, err := s.manager.DrainPeerTraffic(ctx, req.GetExecutionId(), req.GetLimit())
	if err != nil {
		return nil, rpcError(err)
	}
	return &nodev1.PeerTrafficDrainResult{Rows: encodeUsage(out.Rows), More: out.More}, nil
}

func encodeUsage(usage []stats.PeerUsage) []*nodev1.PeerUsage {
	rows := make([]*nodev1.PeerUsage, 0, len(usage))
	for _, u := range usage {
		rows = append(rows, &nodev1.PeerUsage{Id: u.ID, PublicKey: u.PublicKey, Retired: u.Retired,
			Traffic: &nodev1.Traffic{UplinkBytes: u.Traffic.UplinkBytes, DownlinkBytes: u.Traffic.DownlinkBytes}})
	}
	return rows
}

func (s service) GetPeerActivity(ctx context.Context, req *nodev1.PeerActivityRequest) (*nodev1.PeerActivityResult, error) {
	out, err := s.manager.PeerActivity(ctx, req.GetExecutionId(), req.GetPeerId())
	if err != nil {
		return nil, rpcError(err)
	}
	return encodeActivity(out), nil
}

func encodeActivity(out stats.PeerActivity) *nodev1.PeerActivityResult {
	return &nodev1.PeerActivityResult{Id: out.ID, Online: out.Online, EndpointIp: out.EndpointIP,
		LastActiveUnix: out.LastActiveUnix, LastHandshakeUnix: out.LastHandshakeUnix}
}

func (s service) GetRuntimeStats(ctx context.Context, req *nodev1.RuntimeStatsRequest) (*nodev1.RuntimeStatsResult, error) {
	out, err := s.manager.RuntimeStats(ctx, req.GetExecutionId())
	if err != nil {
		return nil, rpcError(err)
	}
	return &nodev1.RuntimeStatsResult{
		Goroutines: out.Goroutines, GcCycles: out.GCCycles, AllocBytes: out.AllocBytes, TotalAllocBytes: out.TotalAllocBytes,
		SysBytes: out.SysBytes, Mallocs: out.Mallocs, Frees: out.Frees, LiveObjects: out.LiveObjects,
		PauseTotalNs: out.PauseTotalNS, UptimeSeconds: out.UptimeSeconds,
	}, nil
}
