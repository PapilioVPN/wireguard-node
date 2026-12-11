package peers

import (
	"fmt"
	"net/netip"
	"testing"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func TestPatchPreservesUntouchedOwnership(t *testing.T) {
	a := config.ManagedPeer{ID: "a", Key: wgtypes.Key{1}, Prefixes: []netip.Prefix{netip.MustParsePrefix("192.0.2.1/32")}}
	b := config.ManagedPeer{ID: "b", Key: wgtypes.Key{2}, Prefixes: []netip.Prefix{netip.MustParsePrefix("192.0.2.2/32")}}
	r := NewRoster([]config.ManagedPeer{a, b})
	change := func(id string, key wgtypes.Key, prefixes []netip.Prefix) config.PeerChange {
		return config.PeerChange{Peer: config.Peer{ID: id, PublicKey: key.String(), AllowedIPs: prefixes}}
	}
	for _, attempt := range []config.PeerChange{change("b", a.Key, b.Prefixes), change("b", b.Key, a.Prefixes)} {
		if _, err := r.PlanPatch(config.Link{}, []config.PeerChange{attempt}); err == nil {
			t.Fatal("patch stole an untouched key or prefix")
		}
	}
	invalid := change("a", a.Key, a.Prefixes)
	invalid.PublicKey = "garbled"
	plan, err := r.PlanPatch(config.Link{}, []config.PeerChange{invalid})
	if err != nil || len(plan.Writes) != 0 || len(plan.Excluded) != 1 {
		t.Fatalf("malformed update was not excluded: %+v %v", plan, err)
	}
	r.Commit(plan)
	if _, remains := r.byID["a"]; !remains {
		t.Fatal("excluded update revoked the existing peer")
	}
	remove := config.PeerChange{Peer: config.Peer{ID: "a"}, Remove: true}
	plan, err = r.PlanPatch(config.Link{}, []config.PeerChange{remove, change("c", a.Key, a.Prefixes)})
	if err != nil || len(plan.Writes) != 0 {
		t.Fatalf("an explicit identity transfer should not recreate the native key: %+v %v", plan, err)
	}
	r.Commit(plan)
	if r.byPrefix[a.Prefixes[0]] != "c" || r.byKey[a.Key] != "c" || len(r.byID) != 2 {
		t.Fatal("indexes did not move together")
	}
}

func BenchmarkPatchOwnership(b *testing.B) {
	for _, size := range []int{32, 4096} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			list := make([]config.ManagedPeer, size)
			refMap := make(map[string]string, size)
			for i := range list {
				key := wgtypes.Key{byte(i), byte(i >> 8), 1}
				list[i] = config.ManagedPeer{ID: fmt.Sprint(i), Key: key}
				refMap[key.String()] = list[i].ID
			}
			r := NewRoster(list)
			target := list[size/2]
			keyText := target.Key.String()
			b.Run("reference-owner-copy", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					snapshot := make(map[string]string, len(refMap))
					for key, id := range refMap {
						snapshot[key] = id
					}
					if snapshot[keyText] != target.ID {
						b.Fatal("reference owner mismatch")
					}
				}
			})
			b.Run("indexed-owner", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if r.byKey[target.Key] != target.ID {
						b.Fatal("indexed owner mismatch")
					}
				}
			})
		})
	}
}
