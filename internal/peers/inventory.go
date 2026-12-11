package peers

import (
	"cmp"
	"net/netip"
	"slices"
	"time"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/stats"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

const (
	DefaultPageSize = 128
	MaxPageSize     = 256
)

type PeerObservation struct {
	stats.PeerActivity
	PublicKey           string         `json:"public_key"`
	AllowedIPs          []netip.Prefix `json:"allowed_ips"`
	AllowedIPsTruncated bool           `json:"allowed_ips_truncated,omitempty"`
	EndpointPort        uint16         `json:"endpoint_port,omitempty"`
	NativeTraffic       stats.Traffic  `json:"native_traffic"`
}

type PeerPage struct {
	Peers            []PeerObservation `json:"peers"`
	NextAfter        string            `json:"next_after,omitempty"`
	ObservedUnixNano int64             `json:"observed_unix_nano"`
}

// Inventory is an immutable projection of a single device read. It never
// retains native structs holding preshared secrets or unmanaged peer metadata.
type Inventory struct {
	ObservedAt time.Time
	rows       []PeerObservation
}

func ObserveInventory(now time.Time, native []wgtypes.Peer, roster *Roster, ledger *stats.PeerLedger) *Inventory {
	view := &Inventory{ObservedAt: now, rows: make([]PeerObservation, 0, min(len(native), roster.Len()))}
	for _, p := range native {
		id := roster.Owner(p.PublicKey)
		if id == "" {
			continue
		}
		activity := stats.PeerActivity{ID: id}
		if !p.LastHandshakeTime.IsZero() {
			activity = ledger.Activity(now, id, p.PublicKey)
			activity.LastHandshakeUnix = p.LastHandshakeTime.Unix()
		}
		activity.EndpointIP = ""
		row := PeerObservation{PeerActivity: activity, PublicKey: p.PublicKey.String(),
			NativeTraffic:       stats.Traffic{UplinkBytes: uint64(p.TransmitBytes), DownlinkBytes: uint64(p.ReceiveBytes)},
			AllowedIPs:          make([]netip.Prefix, 0, min(len(p.AllowedIPs), config.MaxPeerIPs)),
			AllowedIPsTruncated: len(p.AllowedIPs) > config.MaxPeerIPs}
		if p.Endpoint != nil {
			// The native endpoint can be configured before any handshake.
			if a, ok := netip.AddrFromSlice(p.Endpoint.IP); ok {
				row.EndpointIP = a.Unmap().String()
				row.EndpointPort = uint16(p.Endpoint.Port)
			}
		}
		for _, ip := range p.AllowedIPs[:min(len(p.AllowedIPs), config.MaxPeerIPs)] {
			if prefix, ok := config.NativePrefix(ip); ok {
				row.AllowedIPs = append(row.AllowedIPs, prefix.Masked())
			}
		}
		slices.SortFunc(row.AllowedIPs, netip.Prefix.Compare)
		view.rows = append(view.rows, row)
	}
	slices.SortFunc(view.rows, func(a, b PeerObservation) int { return cmp.Compare(a.ID, b.ID) })
	return view
}

func (v *Inventory) Page(after string, limit int) PeerPage {
	start, found := slices.BinarySearchFunc(v.rows, after, func(p PeerObservation, id string) int { return cmp.Compare(p.ID, id) })
	if found {
		start++
	}
	end := min(start+limit, len(v.rows))
	out := PeerPage{Peers: v.rows[start:end:end], ObservedUnixNano: v.ObservedAt.UnixNano()}
	if end < len(v.rows) {
		out.NextAfter = v.rows[end-1].ID
	}
	return out
}
