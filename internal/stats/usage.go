package stats

import (
	"cmp"
	"errors"
	"slices"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

const (
	DefaultDrainSize = 128
	MaxDrainSize     = 256
	// Leave room for the result envelope and HTTP newline. For each row,
	// allow six JSON escape bytes for every byte in the ID, plus space for
	// fixed field names, the public key and maximal uint64 values. The same
	// bound is conservative for protobuf.
	usageBudget      = (4 << 20) - 64
	usageRowOverhead = 256
)

var ErrDrainRequired = errors.New("peer_traffic_drain_required")

type DrainResult struct {
	Rows []PeerUsage `json:"rows"`
	More bool        `json:"more"`
}

type usageEntry struct {
	identity peerIdentity
	traffic  Traffic
	retired  bool
}

// All preserves the whole-result reset. If the upper bound exceeds the wire
// budget, no row is consumed and the caller can use Drain instead.
func (l *PeerLedger) All(owner func(wgtypes.Key) string, reset bool) ([]PeerUsage, error) {
	selected, more := l.selectUsage(owner, 0)
	if more {
		return nil, ErrDrainRequired
	}
	return l.finishUsage(selected, reset), nil
}

// Drain consumes only a bounded set of rows, prioritizing identities whose
// previous peer instance has pending usage. It is not a snapshot of future
// traffic or an acknowledgement/replay protocol.
func (l *PeerLedger) Drain(owner func(wgtypes.Key) string, limit int) DrainResult {
	selected, more := l.selectUsage(owner, limit)
	return DrainResult{Rows: l.finishUsage(selected, true), More: more}
}

func (l *PeerLedger) selectUsage(owner func(wgtypes.Key) string, limit int) ([]usageEntry, bool) {
	var selected []usageEntry
	budget := usageBudget
	appendRow := func(arch peerIdentity, usage Traffic, retired bool) bool {
		budget -= usageRowOverhead + 6*len(arch.id)
		if budget < 0 || limit > 0 && len(selected) == limit {
			return false
		}
		selected = append(selected, usageEntry{identity: arch, traffic: usage, retired: retired})
		return true
	}
	for arch, usage := range l.retired {
		owned := owner(arch.key) == arch.id
		if live := l.live[arch.key]; owned && live.owner == arch.id {
			usage = sum(usage, live.pending)
		}
		if !appendRow(arch, usage, !owned) {
			return selected, true
		}
	}
	for key, entry := range l.live {
		if entry.pending == (Traffic{}) || owner(key) != entry.owner {
			continue
		}
		arch := peerIdentity{id: entry.owner, key: key}
		if _, present := l.retired[arch]; present {
			continue // already selected or left for the next drain
		}
		if !appendRow(arch, entry.pending, false) {
			return selected, true
		}
	}
	return selected, false
}

func (l *PeerLedger) finishUsage(selected []usageEntry, reset bool) []PeerUsage {
	rows := make([]PeerUsage, 0, len(selected))
	for _, v := range selected {
		arch := v.identity
		if reset {
			delete(l.retired, arch)
			if live := l.live[arch.key]; !v.retired && live.owner == arch.id {
				live.pending = Traffic{}
				l.live[arch.key] = live
			}
		}
		rows = append(rows, row(arch, v.traffic, v.retired))
	}
	slices.SortFunc(rows, func(a, b PeerUsage) int {
		if x := cmp.Compare(a.ID, b.ID); x != 0 {
			return x
		}
		return cmp.Compare(a.PublicKey, b.PublicKey)
	})
	return rows
}
