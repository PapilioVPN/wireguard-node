// Package peers plans changes to the complete roster of one managed execution.
package peers

import (
	"net"
	"net/netip"
	"slices"
	"time"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

type Retire struct {
	Key       wgtypes.Key
	NextOwner string
}

type Plan struct {
	Retire  []Retire
	Writes  []wgtypes.PeerConfig
	Added   uint32
	Updated uint32
	Removed uint32
}

func Startup(list []config.ManagedPeer, psk *wgtypes.Key) []wgtypes.PeerConfig {
	out := make([]wgtypes.PeerConfig, len(list))
	for i, peer := range list {
		out[i] = native(peer, psk)
	}
	return out
}

func Sync(previous, desired []config.ManagedPeer, psk *wgtypes.Key) Plan {
	oldKeys := byKey(previous)
	newKeys := byKey(desired)
	var plan Plan
	for _, old := range previous {
		next, exists := newKeys[old.Key]
		if old.ID != "" && (!exists || old.ID != next.ID) {
			plan.Retire = append(plan.Retire, Retire{Key: old.Key, NextOwner: next.ID})
		}
		if !exists {
			plan.Writes = append(plan.Writes, wgtypes.PeerConfig{PublicKey: old.Key, Remove: true})
			plan.Removed++
		}
	}
	for _, want := range desired {
		old, exists := oldKeys[want.Key]
		switch {
		case !exists:
			plan.Added++
			plan.Writes = append(plan.Writes, native(want, psk))
		case !slices.Equal(old.Prefixes, want.Prefixes):
			plan.Updated++
			plan.Writes = append(plan.Writes, native(want, psk))
		}
	}
	return plan
}

// FromKernel replans from observed native state after an uncertain write.
// Native counters and endpoint roaming are not configuration attributes.
func FromKernel(observed []wgtypes.Peer, desired []config.ManagedPeer, psk *wgtypes.Key) Plan {
	old := make([]config.ManagedPeer, 0, len(observed))
	metadata := make(map[wgtypes.Key]wgtypes.Peer, len(observed))
	for _, p := range observed {
		metadata[p.PublicKey] = p
		prefixes := make([]netip.Prefix, 0, len(p.AllowedIPs))
		for _, ip := range p.AllowedIPs {
			addr, ok := netip.AddrFromSlice(ip.IP)
			bits, total := ip.Mask.Size()
			if ok && total != 0 {
				prefixes = append(prefixes, netip.PrefixFrom(addr.Unmap(), bits).Masked())
			}
		}
		slices.SortFunc(prefixes, func(a, b netip.Prefix) int {
			if order := a.Addr().Compare(b.Addr()); order != 0 {
				return order
			}
			return a.Bits() - b.Bits()
		})
		old = append(old, config.ManagedPeer{Key: p.PublicKey, Prefixes: prefixes})
	}
	plan := Sync(old, desired, psk)
	var key wgtypes.Key
	if psk != nil {
		key = *psk
	}
	written := make(map[wgtypes.Key]bool, len(plan.Writes))
	for _, p := range plan.Writes {
		written[p.PublicKey] = true
	}
	for _, want := range desired {
		if p, exists := metadata[want.Key]; exists && !written[want.Key] &&
			(p.PresharedKey != key || p.PersistentKeepaliveInterval != 0) {
			plan.Updated++
			plan.Writes = append(plan.Writes, native(want, psk))
		}
	}
	return plan
}

func byKey(list []config.ManagedPeer) map[wgtypes.Key]config.ManagedPeer {
	out := make(map[wgtypes.Key]config.ManagedPeer, len(list))
	for _, p := range list {
		out[p.Key] = p
	}
	return out
}

func native(peer config.ManagedPeer, secret *wgtypes.Key) wgtypes.PeerConfig {
	keep := time.Duration(0)
	var psk wgtypes.Key
	if secret != nil {
		psk = *secret
	}
	out := wgtypes.PeerConfig{PublicKey: peer.Key, PresharedKey: &psk,
		PersistentKeepaliveInterval: &keep, ReplaceAllowedIPs: true, AllowedIPs: make([]net.IPNet, len(peer.Prefixes))}
	for i, prefix := range peer.Prefixes {
		out.AllowedIPs[i] = config.IPNet(prefix)
	}
	return out
}
