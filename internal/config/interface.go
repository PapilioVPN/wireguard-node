package config

import (
	"fmt"
	"net"
	"net/netip"
	"slices"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

func PrepareLink(in Interface) (Link, error) {
	out := Link{Name: in.Name, ListenPort: int(in.ListenPort)}
	if out.Name == "" {
		out.Name = "wg0"
	}
	if !interfaceName(out.Name) {
		return Link{}, invalid("interface name")
	}
	if out.ListenPort == 0 {
		out.ListenPort = 51820
	}
	if in.MTU != nil {
		out.MTU = int(*in.MTU)
		if out.MTU < 576 || out.MTU > 9000 {
			return Link{}, invalid("MTU")
		}
	}
	key, err := wgtypes.ParseKey(in.PrivateKey)
	if err != nil || key == (wgtypes.Key{}) {
		return Link{}, invalid("private key")
	}
	out.PrivateKey = key
	out.PublicKey = key.PublicKey()
	if in.PresharedKey != "" {
		psk, err := wgtypes.ParseKey(in.PresharedKey)
		if err != nil {
			return Link{}, invalid("preshared key")
		}
		out.PresharedKey = &psk
	}
	if len(in.Addresses) > MaxAddresses {
		return Link{}, invalid("address count")
	}
	seen := make(map[netip.Addr]bool, len(in.Addresses))
	for _, addr := range in.Addresses {
		if !prefixOK(addr) || addr.Addr().IsUnspecified() || seen[addr.Addr()] {
			return Link{}, invalid("interface address")
		}
		seen[addr.Addr()] = true
	}
	out.Addresses = slices.Clone(in.Addresses)
	slices.SortFunc(out.Addresses, comparePrefix)
	return out, nil
}

func (l Link) Equal(other Link) bool {
	return l.Name == other.Name && l.PrivateKey == other.PrivateKey &&
		l.ListenPort == other.ListenPort && l.MTU == other.MTU &&
		equalKeys(l.PresharedKey, other.PresharedKey) && slices.Equal(l.Addresses, other.Addresses)
}

func equalKeys(a, b *wgtypes.Key) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func interfaceName(name string) bool {
	if len(name) == 0 || len(name) > 15 || name == "." || name == ".." {
		return false
	}
	for i := range len(name) {
		c := name[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.') {
			return false
		}
	}
	return true
}

func prefixOK(p netip.Prefix) bool {
	return p.IsValid() && !p.Addr().Is4In6()
}

func comparePrefix(a, b netip.Prefix) int {
	if order := a.Addr().Compare(b.Addr()); order != 0 {
		return order
	}
	return a.Bits() - b.Bits()
}

func IPNet(prefix netip.Prefix) net.IPNet {
	return net.IPNet{IP: prefix.Addr().AsSlice(), Mask: net.CIDRMask(prefix.Bits(), prefix.Addr().BitLen())}
}

func invalid(field string) error { return fmt.Errorf("%w: %s", ErrInvalid, field) }

// NativePrefix converts a kernel address without discarding its host bits.
func NativePrefix(ip net.IPNet) (netip.Prefix, bool) {
	addr, ok := netip.AddrFromSlice(ip.IP)
	if !ok {
		return netip.Prefix{}, false
	}
	addr = addr.Unmap()
	ones, bits := ip.Mask.Size()
	if bits != addr.BitLen() {
		return netip.Prefix{}, false
	}
	return netip.PrefixFrom(addr, ones), true
}
