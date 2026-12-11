package peers

import (
	"fmt"
	"net/netip"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

// Roster is scoped to one admitted execution. Its owner serializes access.
type Roster struct {
	byID     map[string]config.ManagedPeer
	byKey    map[wgtypes.Key]string
	byPrefix map[netip.Prefix]string
}

func NewRoster(list []config.ManagedPeer) *Roster {
	r := &Roster{
		byID:     make(map[string]config.ManagedPeer, len(list)),
		byKey:    make(map[wgtypes.Key]string, len(list)),
		byPrefix: make(map[netip.Prefix]string, len(list)),
	}
	for _, p := range list {
		r.add(p)
	}
	return r
}

func (r *Roster) Snapshot() []config.ManagedPeer {
	out := make([]config.ManagedPeer, 0, len(r.byID))
	for _, p := range r.byID {
		out = append(out, p)
	}
	return out
}

type Patch struct {
	Plan
	touched  []config.ManagedPeer
	wanted   []config.ManagedPeer
	Excluded []string
}

// PlanPatch uses only the touched identities and their ownership entries.
func (r *Roster) PlanPatch(link config.Link, changes []config.PeerChange) (Patch, error) {
	if len(changes) == 0 || len(changes) > config.MaxPeers {
		return Patch{}, fmt.Errorf("%w: change count", config.ErrInvalid)
	}
	touched := make(map[string]bool, len(changes))
	upserts := make([]config.Peer, 0, len(changes))
	for i := len(changes) - 1; i >= 0; i-- {
		change := changes[i]
		if change.ID == "" || len(change.ID) > 320 ||
			(change.Remove && (change.PublicKey != "" || len(change.AllowedIPs) != 0)) {
			return Patch{}, fmt.Errorf("%w: malformed peer change", config.ErrInvalid)
		}
		if touched[change.ID] {
			continue
		}
		touched[change.ID] = true
		if !change.Remove {
			upserts = append(upserts, change.Peer)
		}
	}
	desired, err := config.PreparePeers(link, upserts)
	if err != nil {
		return Patch{}, err
	}
	for _, id := range desired.Excluded {
		delete(touched, id)
	}
	for _, p := range desired.Peers {
		if owner := r.byKey[p.Key]; owner != "" && !touched[owner] {
			return Patch{}, fmt.Errorf("%w: key belongs to an untouched peer", config.ErrInvalid)
		}
		for _, prefix := range p.Prefixes {
			if owner := r.byPrefix[prefix]; owner != "" && !touched[owner] {
				return Patch{}, fmt.Errorf("%w: prefix belongs to an untouched peer", config.ErrInvalid)
			}
		}
	}
	previous := make([]config.ManagedPeer, 0, len(touched))
	for id := range touched {
		if p, exists := r.byID[id]; exists {
			previous = append(previous, p)
		}
	}
	if len(r.byID)-len(previous)+len(desired.Peers) > config.MaxPeers {
		return Patch{}, fmt.Errorf("%w: resulting peer count", config.ErrInvalid)
	}
	return Patch{Plan: Sync(previous, desired.Peers, link.PresharedKey),
		touched: previous, wanted: desired.Peers, Excluded: desired.Excluded}, nil
}

// Commit runs only after the native operation succeeds.
func (r *Roster) Commit(p Patch) {
	for _, old := range p.touched {
		delete(r.byID, old.ID)
		delete(r.byKey, old.Key)
		for _, prefix := range old.Prefixes {
			delete(r.byPrefix, prefix)
		}
	}
	for _, peer := range p.wanted {
		r.add(peer)
	}
}

func (r *Roster) add(p config.ManagedPeer) {
	r.byID[p.ID] = p
	r.byKey[p.Key] = p.ID
	for _, prefix := range p.Prefixes {
		r.byPrefix[prefix] = p.ID
	}
}

func (r *Roster) Len() int { return len(r.byID) }

func (r *Roster) Owner(key wgtypes.Key) string { return r.byKey[key] }

func (r *Roster) Key(id string) (wgtypes.Key, bool) {
	p, exists := r.byID[id]
	return p.Key, exists
}
