package execution

import (
	"fmt"
	"net/netip"
	"os"
	"runtime"
	"testing"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func BenchmarkAttachHealth(b *testing.B) {
	if os.Getenv("WG_NODE_NATIVE") != "1" {
		b.Skip("run in a disposable network namespace")
	}
	for i, count := range []int{0, 256, 1024} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			k, err := Open()
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(func() { _ = k.Close() })
			key, err := wgtypes.GeneratePrivateKey()
			if err != nil {
				b.Fatal(err)
			}
			link := config.Link{Name: fmt.Sprintf("wgbench%d", i), PrivateKey: key, ListenPort: 0}
			initial := config.PeerSet{Peers: make([]config.ManagedPeer, count)}
			for i := range initial.Peers {
				p, err := wgtypes.GeneratePrivateKey()
				if err != nil {
					b.Fatal(err)
				}
				addr := netip.PrefixFrom(netip.AddrFrom4([4]byte{10, 4, byte(i >> 8), byte(i)}), 32)
				initial.Peers[i] = config.ManagedPeer{Key: p.PublicKey(), Prefixes: []netip.Prefix{addr}}
			}
			id, err := k.Create(link, initial, nil)
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(func() { _ = k.Remove(id) })
			device, err := k.wg.Device(id.Name)
			if err != nil || len(device.Peers) != count {
				b.Fatalf("wrong fixture peers: %d, %v", count, err)
			}
			b.Run("reference-health", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					link, err := k.links.LinkByName(id.Name)
					if err != nil || link.Attrs().Statistics == nil {
						b.Fatalf("reference link lookup: %v", err)
					}
					var memory runtime.MemStats
					runtime.ReadMemStats(&memory)
					_ = runtime.NumGoroutine()
				}
			})
			b.Run("owned-link-health", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					if ok, err := k.Healthy(id); err != nil || !ok {
						b.Fatalf("owned link lookup: %v", err)
					}
				}
			})
		})
	}
}
