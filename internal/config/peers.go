package config

import (
	"net/netip"
	"slices"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func PreparePeers(link Link, input []Peer) (PeerSet, error) {
	if len(input) > MaxPeers {
		return PeerSet{}, invalid("initial peer count")
	}
	var out PeerSet
	byID := make(map[string]bool, len(input))
	keys := make(map[wgtypes.Key]bool, len(input))
	occupied := make(map[netip.Prefix]bool)
	server := link.PrivateKey.PublicKey()
	for i := len(input) - 1; i >= 0; i-- {
		p := input[i]
		if p.ID == "" || byID[p.ID] {
			continue
		}
		if len(p.ID) > 320 || len(p.AllowedIPs) > MaxPeerIPs {
			return PeerSet{}, invalid("initial peer limits")
		}
		byID[p.ID] = true
		key, err := wgtypes.ParseKey(p.PublicKey)
		if err != nil || key == (wgtypes.Key{}) || key == server {
			out.Excluded = append(out.Excluded, p.ID)
			continue
		}
		allowed := allowedPrefixes(link.Addresses, p.AllowedIPs)
		if len(allowed) == 0 {
			out.Excluded = append(out.Excluded, p.ID)
			continue
		}
		if keys[key] {
			return PeerSet{}, invalid("duplicate peer key")
		}
		keys[key] = true
		for _, prefix := range allowed {
			if occupied[prefix] {
				return PeerSet{}, invalid("duplicate allowed prefix")
			}
			occupied[prefix] = true
		}
		out.Peers = append(out.Peers, ManagedPeer{ID: p.ID, Key: key, Prefixes: allowed})
	}
	slices.Reverse(out.Peers)
	slices.Reverse(out.Excluded)
	return out, nil
}

func allowedPrefixes(addresses, input []netip.Prefix) []netip.Prefix {
	out := make([]netip.Prefix, 0, len(input))
	for _, raw := range input {
		if !prefixOK(raw) {
			return nil
		}
		p := raw.Masked()
		if len(addresses) == 0 || slices.ContainsFunc(addresses, func(a netip.Prefix) bool {
			return p.Bits() >= a.Bits() && a.Contains(p.Addr())
		}) {
			out = append(out, p)
		}
	}
	slices.SortFunc(out, comparePrefix)
	return slices.Compact(out)
}
