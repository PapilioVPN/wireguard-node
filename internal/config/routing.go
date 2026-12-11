package config

import (
	"net/netip"
	"strings"
)

// Routing opts one execution into IPv4 routing using the host's forwarding
// and firewall policy. An empty egress selects the main IPv4 default route.
type Routing struct {
	EgressInterface string       `json:"egress_interface,omitempty"`
	Masquerade      bool         `json:"masquerade,omitempty"`
	Policy          *PolicyRoute `json:"policy,omitempty"`
}

type PolicyRoute struct {
	Table    uint32     `json:"table"`
	Priority uint32     `json:"priority"`
	Gateway  netip.Addr `json:"gateway,omitzero"`
}

func PrepareRouting(in *Routing, ingress string) (*Routing, error) {
	if in == nil {
		return nil, nil
	}
	out := *in
	if out.EgressInterface != "" && (!interfaceName(out.EgressInterface) || out.EgressInterface == ingress) {
		return nil, invalid("routing egress interface")
	}
	if in.Policy != nil {
		p := *in.Policy
		if p.Table == 0 || p.Table >= 253 && p.Table <= 255 || p.Table > 1<<31-1 || p.Priority == 0 || p.Priority >= 32766 {
			return nil, invalid("routing policy table or priority")
		}
		if p.Gateway.IsValid() && (!p.Gateway.Is4() || p.Gateway.IsMulticast() || p.Gateway.IsUnspecified() || p.Gateway.IsLoopback()) {
			return nil, invalid("routing gateway")
		}
		out.Policy = &p
	}
	return &out, nil
}

func (r *Routing) Equal(other *Routing) bool {
	if r == nil || other == nil {
		return r == other
	}
	if r.EgressInterface != other.EgressInterface || r.Masquerade != other.Masquerade {
		return false
	}
	if r.Policy == nil || other.Policy == nil {
		return r.Policy == other.Policy
	}
	return *r.Policy == *other.Policy
}

// ParseGateway treats the absent wire string as an on-link default route.
func ParseGateway(s string) (netip.Addr, error) {
	if s == "" {
		return netip.Addr{}, nil
	}
	gateway, err := netip.ParseAddr(s)
	if err != nil || strings.Contains(s, "%") {
		return netip.Addr{}, invalid("routing gateway")
	}
	return gateway, nil
}
