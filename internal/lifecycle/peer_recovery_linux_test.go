package lifecycle

import (
	"errors"
	"net/netip"
	"slices"
	"testing"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/execution"
	"github.com/PapilioVPN/wireguard-node/internal/peers"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

type faultingKernel struct {
	current []wgtypes.Peer
	faults  int
	calls   [][]wgtypes.PeerConfig
}

func (k *faultingKernel) ApplyPeers(_ execution.Link, ops []wgtypes.PeerConfig) error {
	k.calls = append(k.calls, ops)
	for _, op := range ops {
		k.current = slices.DeleteFunc(k.current, func(p wgtypes.Peer) bool { return p.PublicKey == op.PublicKey })
		if !op.Remove {
			k.current = append(k.current, wgtypes.Peer{PublicKey: op.PublicKey, AllowedIPs: op.AllowedIPs})
		}
		if k.faults > 0 {
			k.faults--
			return errors.New("injected partial native write")
		}
	}
	return nil
}

func (k *faultingKernel) ObservePeers(execution.Link) ([]wgtypes.Peer, error) {
	return k.current, nil
}

func TestRosterFailureRecovery(t *testing.T) {
	one := config.ManagedPeer{ID: "one", Key: wgtypes.Key{1}, Prefixes: []netip.Prefix{netip.MustParsePrefix("192.0.2.1/32")}}
	two := config.ManagedPeer{ID: "two", Key: wgtypes.Key{2}, Prefixes: []netip.Prefix{netip.MustParsePrefix("192.0.2.2/32")}}
	three := config.ManagedPeer{ID: "three", Key: wgtypes.Key{3}, Prefixes: []netip.Prefix{netip.MustParsePrefix("192.0.2.3/32")}}
	before := config.PeerSet{Peers: []config.ManagedPeer{one, two}}
	request := config.PeerSet{Peers: []config.ManagedPeer{one, three}}

	for _, faults := range []int{1, 2} {
		start := peers.Startup(before.Peers, nil)
		k := &faultingKernel{current: []wgtypes.Peer{
			{PublicKey: start[0].PublicKey, AllowedIPs: start[0].AllowedIPs},
			{PublicKey: start[1].PublicKey, AllowedIPs: start[1].AllowedIPs},
		}, faults: faults}
		active := &managed{roster: peers.NewRoster(before.Peers)}
		_, err := applyRoster(k, active, request)
		if faults == 1 && (!errors.Is(err, ErrSync) || active.peerStateUnknown) {
			t.Fatalf("known rollback mislabeled: %v", err)
		}
		if faults == 2 && (!errors.Is(err, ErrSyncRecovery) || !active.peerStateUnknown) {
			t.Fatalf("uncertain rollback mislabeled: %v", err)
		}
		if !slices.ContainsFunc(active.roster.Snapshot(), func(p config.ManagedPeer) bool { return p.Key == two.Key }) || len(k.calls) != 2 {
			t.Fatal("failed write committed a speculative roster or skipped compensation")
		}
		for _, call := range k.calls {
			for _, change := range call {
				if change.PublicKey == one.Key {
					t.Fatal("touched unchanged peer while applying or recovering")
				}
			}
		}
		if _, err := applyRoster(k, active, request); err != nil || active.peerStateUnknown {
			t.Fatalf("subsequent full sync did not recover: %v", err)
		}
		if plan := peers.FromKernel(k.current, request.Peers, nil); len(plan.Writes) != 0 {
			t.Fatalf("wrong kernel after successful sync: %v", plan)
		}
	}
}
