package peers

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/stats"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func TestInventoryBoundsAndStableCursorAtCapacity(t *testing.T) {
	const n = config.MaxPeers
	list := make([]config.ManagedPeer, n)
	native := make([]wgtypes.Peer, n)
	ips := make([]net.IPNet, config.MaxPeerIPs+1)
	for i := range ips {
		ips[i] = config.IPNet(netip.MustParsePrefix(fmt.Sprintf("2001:db8:abcd:abcd:abcd:abcd:abcd:%04x/128", i)))
	}
	for i := range list {
		var k wgtypes.Key
		binary.BigEndian.PutUint32(k[:4], uint32(i)+1)
		list[i] = config.ManagedPeer{ID: fmt.Sprintf("peer-%04d", i), Key: k}
		native[n-1-i] = wgtypes.Peer{PublicKey: k, AllowedIPs: ips, PresharedKey: wgtypes.Key{0xaa}}
	}
	view := ObserveInventory(time.Now(), native, NewRoster(list), new(stats.PeerLedger))
	last, total := "", 0
	for {
		page := view.Page(last, MaxPageSize)
		for _, p := range page.Peers {
			if p.ID != list[total].ID || !p.AllowedIPsTruncated || len(p.AllowedIPs) != config.MaxPeerIPs {
				t.Fatalf("row %d not bounded or sorted: %+v", total, p)
			}
			total++
		}
		if page.NextAfter == "" {
			break
		}
		if page.NextAfter <= last || len(page.Peers) != MaxPageSize {
			t.Fatal("pagination did not advance at full size")
		}
		last = page.NextAfter
	}
	if total != n {
		t.Fatalf("visited %d of %d managed peers", total, n)
	}
	if b, err := json.Marshal(view.Page("", MaxPageSize)); err != nil || len(b) >= 4<<20 {
		t.Fatalf("peer page cannot fit the transport cap: %d bytes %v", len(b), err)
	}
}
