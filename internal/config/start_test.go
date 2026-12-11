package config

import (
	"errors"
	"net/netip"
	"slices"
	"testing"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func key(t *testing.T) wgtypes.Key {
	t.Helper()
	k, err := wgtypes.GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestPrepareLink(t *testing.T) {
	private := key(t).String()
	a := netip.MustParsePrefix("192.0.2.1/24")
	b := netip.MustParsePrefix("2001:db8::1/64")
	in := Interface{PrivateKey: private, Addresses: []netip.Prefix{a, b}}
	first, err := PrepareLink(in)
	if err != nil {
		t.Fatal(err)
	}
	in.Addresses = []netip.Prefix{b, a}
	second, err := PrepareLink(in)
	if err != nil || !first.Equal(second) || first.Name != "wg0" || first.ListenPort != 51820 {
		t.Fatalf("equivalent normalized defaults are not equal: %v", err)
	}
	zero := uint16(0)
	in.MTU = &zero
	if _, err := PrepareLink(in); !errors.Is(err, ErrInvalid) {
		t.Fatal("explicit zero MTU must differ from absent MTU")
	}
}

func TestPreparePeers(t *testing.T) {
	link, err := PrepareLink(Interface{PrivateKey: key(t).String(),
		Addresses: []netip.Prefix{netip.MustParsePrefix("192.0.2.1/24")}})
	if err != nil {
		t.Fatal(err)
	}
	good, outside, old := key(t).PublicKey(), key(t).PublicKey(), key(t).PublicKey()
	desired := []Peer{
		{ID: "one", PublicKey: old.String(), AllowedIPs: []netip.Prefix{netip.MustParsePrefix("192.0.2.8/32")}},
		{ID: "one", PublicKey: good.String(), AllowedIPs: []netip.Prefix{netip.MustParsePrefix("192.0.2.2/32")}},
		{ID: "outside", PublicKey: outside.String(), AllowedIPs: []netip.Prefix{netip.MustParsePrefix("198.18.0.2/32")}},
		{ID: "bad", PublicKey: "bad", AllowedIPs: []netip.Prefix{netip.MustParsePrefix("192.0.2.3/32")}},
	}
	result, err := PreparePeers(link, desired)
	if err != nil || !slices.Equal(result.Excluded, []string{"outside", "bad"}) ||
		len(result.Peers) != 1 || result.Peers[0].PublicKey != good {
		t.Fatalf("unexpected normalized startup peers: excluded=%v, err=%v", result.Excluded, err)
	}
	desired = append(desired, Peer{ID: "duplicate", PublicKey: old.String(), AllowedIPs: desired[1].AllowedIPs})
	if _, err := PreparePeers(link, desired); !errors.Is(err, ErrInvalid) {
		t.Fatal("accepted duplicate prefix across peers")
	}
}
