package stats

import (
	"cmp"
	"math"
	"net/netip"
	"slices"
	"time"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

const peerOnlineWindow = 45 * time.Second

type PeerUsage struct {
	ID        string  `json:"id"`
	PublicKey string  `json:"public_key"`
	Traffic   Traffic `json:"traffic"`
	Retired   bool    `json:"retired,omitempty"`
}

type PeerActivity struct {
	ID                string `json:"id"`
	Online            bool   `json:"online"`
	EndpointIP        string `json:"endpoint_ip,omitempty"`
	LastActiveUnix    int64  `json:"last_active_unix,omitempty"`
	LastHandshakeUnix int64  `json:"last_handshake_unix,omitempty"`
}

type peerIdentity struct {
	id  string
	key wgtypes.Key
}

type peerSample struct {
	owner     string
	raw       Traffic
	pending   Traffic
	growth    time.Time
	handshake time.Time
	endpoint  netip.Addr
}

// PeerLedger is scoped to one admitted execution. Its owner serializes
// observations, resets and changes to the execution's roster.
type PeerLedger struct {
	live    map[wgtypes.Key]peerSample
	retired map[peerIdentity]Traffic
}

func (l *PeerLedger) Observe(now time.Time, observed []wgtypes.Peer, owner func(wgtypes.Key) string) {
	for _, p := range observed {
		id := owner(p.PublicKey)
		if id == "" || p.LastHandshakeTime.IsZero() {
			continue
		}
		old, exists := l.live[p.PublicKey]
		current := Traffic{UplinkBytes: uint64(p.TransmitBytes), DownlinkBytes: uint64(p.ReceiveBytes)}
		if exists && old.owner != id {
			// Ownership can change without a native peer recreation.
			l.Retire(p.PublicKey, id)
			old = l.live[p.PublicKey]
		}
		delta := current
		if current.UplinkBytes >= old.raw.UplinkBytes && current.DownlinkBytes >= old.raw.DownlinkBytes {
			delta.UplinkBytes -= old.raw.UplinkBytes
			delta.DownlinkBytes -= old.raw.DownlinkBytes
		}
		if delta != (Traffic{}) {
			old.growth = now
		}
		old.owner, old.raw, old.handshake = id, current, p.LastHandshakeTime
		old.endpoint = netip.Addr{}
		if p.Endpoint != nil {
			if addr, ok := netip.AddrFromSlice(p.Endpoint.IP); ok {
				old.endpoint = addr.Unmap()
			}
		}
		old.pending = sum(old.pending, delta)
		if l.live == nil {
			l.live = make(map[wgtypes.Key]peerSample)
		}
		l.live[p.PublicKey] = old
	}
}

// Retire preserves unreported bytes and discards activity for the old owner.
// If the same kernel peer transfers to another ID, its raw counter baseline
// stays in place. Otherwise a re-add of its key starts at native zero.
func (l *PeerLedger) Retire(key wgtypes.Key, nextOwner string) {
	old, exists := l.live[key]
	if !exists {
		return
	}
	if old.pending != (Traffic{}) {
		if l.retired == nil {
			l.retired = make(map[peerIdentity]Traffic)
		}
		archive := peerIdentity{id: old.owner, key: key}
		l.retired[archive] = sum(l.retired[archive], old.pending)
	}
	if nextOwner == "" {
		delete(l.live, key)
		return
	}
	l.live[key] = peerSample{owner: nextOwner, raw: old.raw}
}

// MarkAbsent identifies native peers that a failed multipart write removed.
// Restoring one of those keys creates fresh kernel counters.
func (l *PeerLedger) MarkAbsent(observed []wgtypes.Peer) {
	present := make(map[wgtypes.Key]bool, len(observed))
	for _, p := range observed {
		present[p.PublicKey] = true
	}
	for key, old := range l.live {
		if !present[key] {
			old.raw, old.growth, old.handshake, old.endpoint = Traffic{}, time.Time{}, time.Time{}, netip.Addr{}
			l.live[key] = old
		}
	}
}

// One reads just the active peer and any pending previous instance of that
// exact identity. Removed identities can otherwise be read only in All.
func (l *PeerLedger) One(id string, key wgtypes.Key, reset bool) []PeerUsage {
	rows := make([]PeerUsage, 0, 1)
	entry := l.live[key]
	arch := peerIdentity{id: id, key: key}
	total := l.retired[arch]
	if entry.owner == id {
		total = sum(total, entry.pending)
	}
	if total != (Traffic{}) {
		rows = append(rows, row(arch, total, false))
	}
	if reset {
		delete(l.retired, arch)
		if entry.owner == id {
			entry.pending = Traffic{}
			l.live[key] = entry
		}
	}
	return rows
}

func (l *PeerLedger) All(owner func(wgtypes.Key) string, reset bool) []PeerUsage {
	rows := []PeerUsage{}
	for key, entry := range l.live {
		if owner(key) != entry.owner {
			continue
		}
		arch := peerIdentity{id: entry.owner, key: key}
		total := sum(entry.pending, l.retired[arch])
		if total != (Traffic{}) {
			rows = append(rows, row(arch, total, false))
			if reset {
				entry.pending = Traffic{}
				l.live[key] = entry
				delete(l.retired, arch)
			}
		}
	}
	for arch, traffic := range l.retired {
		owned := owner(arch.key) == arch.id
		if owned && l.live[arch.key].owner == arch.id {
			continue // included in the live row
		}
		rows = append(rows, row(arch, traffic, !owned))
		if reset {
			delete(l.retired, arch)
		}
	}
	slices.SortFunc(rows, func(a, b PeerUsage) int {
		if x := cmp.Compare(a.ID, b.ID); x != 0 {
			return x
		}
		return cmp.Compare(a.PublicKey, b.PublicKey)
	})
	return rows
}

func (l *PeerLedger) Activity(now time.Time, id string, key wgtypes.Key) PeerActivity {
	out := PeerActivity{ID: id}
	p, ok := l.live[key]
	if !ok || p.owner != id {
		return out
	}
	if !p.handshake.IsZero() {
		out.LastHandshakeUnix = p.handshake.Unix()
	}
	if p.growth.IsZero() {
		return out
	}
	out.Online = p.growth.After(now.Add(-peerOnlineWindow))
	out.LastActiveUnix = p.growth.Unix()
	if p.endpoint.IsValid() {
		out.EndpointIP = p.endpoint.String()
	}
	return out
}

func row(id peerIdentity, usage Traffic, retired bool) PeerUsage {
	return PeerUsage{ID: id.id, PublicKey: id.key.String(), Traffic: usage, Retired: retired}
}

func sum(a, b Traffic) Traffic {
	add := func(x, y uint64) uint64 {
		if math.MaxUint64-x < y {
			return math.MaxUint64
		}
		return x + y
	}
	return Traffic{
		UplinkBytes: add(a.UplinkBytes, b.UplinkBytes), DownlinkBytes: add(a.DownlinkBytes, b.DownlinkBytes),
	}
}
