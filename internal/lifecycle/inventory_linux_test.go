package lifecycle

import (
	"testing"
	"time"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/peers"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func TestInventorySharesOneDeviceReadWithPagesAndCounters(t *testing.T) {
	kernel := new(samplingKernel)
	list := []config.ManagedPeer{{ID: "a", Key: wgtypes.Key{1}}, {ID: "b", Key: wgtypes.Key{2}}}
	for _, member := range list {
		kernel.current = append(kernel.current, wgtypes.Peer{PublicKey: member.Key, TransmitBytes: 123, LastHandshakeTime: time.Now()})
	}
	active := &managed{roster: peers.NewRoster(list)}
	for range 3 {
		view, err := readInventory(kernel, active, time.Minute)
		if err != nil || view.Page("", 1).NextAfter != "a" || view.Page("a", 1).Peers[0].ID != "b" {
			t.Fatalf("invalid inventory: %+v %v", view, err)
		}
		if err := refreshPeerSample(kernel, active, time.Minute); err != nil {
			t.Fatal(err)
		}
	}
	if kernel.reads != 1 {
		t.Fatalf("one inventory sample should serve pages and traffic, got %d device reads", kernel.reads)
	}
	retirePeers(active, nil, true)
	if _, err := readInventory(kernel, active, time.Minute); err != nil || kernel.reads != 2 {
		t.Fatalf("peer update did not invalidate inventory: reads=%d %v", kernel.reads, err)
	}
}
