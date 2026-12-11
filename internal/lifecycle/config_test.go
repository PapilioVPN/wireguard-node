package lifecycle

import (
	"errors"
	"net/netip"
	"testing"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func TestPrepare(t *testing.T) {
	key, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	peer, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	valid := func() StartRequest {
		return StartRequest{
			PrivateKey: key.String(),
			Addresses:  []netip.Prefix{netip.MustParsePrefix("192.0.2.1/24"), netip.MustParsePrefix("2001:db8::1/64")},
			Peers:      []Peer{{PublicKey: peer.PublicKey().String(), AllowedIPs: []netip.Prefix{netip.MustParsePrefix("192.0.2.2/32")}}},
		}
	}
	for name, change := range map[string]func(*StartRequest){
		"path as name":      func(r *StartRequest) { r.Interface = "bad/path" },
		"short key":         func(r *StartRequest) { r.PrivateKey = "short" },
		"own public key":    func(r *StartRequest) { r.Peers[0].PublicKey = key.PublicKey().String() },
		"invalid MTU":       func(r *StartRequest) { r.MTU = 575 },
		"noncanonical":      func(r *StartRequest) { r.Peers[0].AllowedIPs[0] = netip.MustParsePrefix("192.0.2.2/24") },
		"duplicate address": func(r *StartRequest) { r.Addresses = append(r.Addresses, r.Addresses[0]) },
	} {
		t.Run(name, func(t *testing.T) {
			req := valid()
			change(&req)
			if err := Validate(req); !errors.Is(err, ErrInvalidConfig) {
				t.Fatalf("want invalid config, got %v", err)
			}
		})
	}
	req := valid()
	cfg, err := prepare(req)
	if err != nil || cfg.name != "wg0" || cfg.port != 51820 || len(cfg.peers) != 1 {
		t.Fatalf("unexpected defaults or peers, err %v", err)
	}
	req.Addresses[0] = netip.MustParsePrefix("192.0.2.9/24")
	if cfg.addresses[0].Addr() != netip.MustParseAddr("192.0.2.1") {
		t.Fatal("prepared startup address aliases caller input")
	}
}
