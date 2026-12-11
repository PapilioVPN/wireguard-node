package config

import (
	"net"
	"net/netip"
	"slices"
	"time"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func PreparePeers(link Link, input []Peer) (InitialPeers, error) {
	if len(input) > MaxPeers {
		return InitialPeers{}, invalid("initial peer count")
	}
	var out InitialPeers
	byID := make(map[string]bool, len(input))
	keys := make(map[wgtypes.Key]bool, len(input))
	occupied := make(map[netip.Prefix]bool)
	server := link.PrivateKey.PublicKey()
	keepAlive := time.Duration(0)
	for i := len(input) - 1; i >= 0; i-- {
		p := input[i]
		if p.ID == "" || byID[p.ID] {
			continue
		}
		if len(p.ID) > 320 || len(p.AllowedIPs) > MaxPeerIPs {
			return InitialPeers{}, invalid("initial peer limits")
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
			return InitialPeers{}, invalid("duplicate peer key")
		}
		keys[key] = true
		peer := wgtypes.PeerConfig{PublicKey: key, PresharedKey: link.PresharedKey,
			AllowedIPs: make([]net.IPNet, 0, len(allowed)), PersistentKeepaliveInterval: &keepAlive}
		for _, prefix := range allowed {
			if occupied[prefix] {
				return InitialPeers{}, invalid("duplicate allowed prefix")
			}
			occupied[prefix] = true
			peer.AllowedIPs = append(peer.AllowedIPs, IPNet(prefix))
		}
		out.Peers = append(out.Peers, peer)
	}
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
