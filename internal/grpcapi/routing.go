package grpcapi

import (
	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/grpcapi/nodev1"
)

func decodeRouting(w *nodev1.Routing) (*config.Routing, error) {
	if w == nil {
		return nil, nil
	}
	out := &config.Routing{EgressInterface: w.GetEgressInterface(), Masquerade: w.GetMasquerade()}
	if p := w.GetPolicy(); p != nil {
		gateway, err := config.ParseGateway(p.GetGateway())
		if err != nil {
			return nil, err
		}
		out.Policy = &config.PolicyRoute{Table: p.GetTable(), Priority: p.GetPriority(), Gateway: gateway}
	}
	return out, nil
}

func encodeRouting(in *config.Routing) *nodev1.Routing {
	if in == nil {
		return nil
	}
	out := &nodev1.Routing{EgressInterface: in.EgressInterface, Masquerade: in.Masquerade}
	if p := in.Policy; p != nil {
		out.Policy = &nodev1.PolicyRoute{Table: p.Table, Priority: p.Priority}
		if p.Gateway.IsValid() {
			out.Policy.Gateway = p.Gateway.String()
		}
	}
	return out
}
