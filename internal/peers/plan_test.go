package peers

import (
	"fmt"
	"net/netip"
	"testing"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func TestAuthoritativePlanWritesOnlyChanges(t *testing.T) {
	old := make([]config.ManagedPeer, 129)
	for i := range old {
		old[i] = config.ManagedPeer{ID: fmt.Sprint(i), Key: wgtypes.Key{byte(i + 1)},
			Prefixes: []netip.Prefix{netip.PrefixFrom(netip.AddrFrom4([4]byte{192, 0, 2, byte(i + 1)}), 32)}}
	}
	extra := config.ManagedPeer{ID: "extra", Key: wgtypes.Key{200},
		Prefixes: []netip.Prefix{netip.MustParsePrefix("192.0.2.200/32")}}
	want := append(old, extra)
	plan := Sync(old, want, nil)
	if len(plan.Writes) != 1 || plan.Added != 1 || plan.Writes[0].PublicKey != extra.Key {
		t.Fatalf("one changed peer produced %d writes", len(plan.Writes))
	}
	if plan := Sync(want, want, nil); len(plan.Writes) != 0 {
		t.Fatal("equal roster scheduled native changes")
	}
	cleared := Sync(want, nil, nil)
	if len(cleared.Writes) != len(want) || int(cleared.Removed) != len(want) {
		t.Fatal("explicit clear did not plan removal of every managed peer")
	}
	for _, op := range cleared.Writes {
		if !op.Remove {
			t.Fatal("clear scheduled a non-removal")
		}
	}
}
