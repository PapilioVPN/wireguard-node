package execution

import (
	"net/netip"
	"slices"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/vishvananda/netlink"
)

// InterfaceConfiguration contains only public settings observed in the kernel.
type InterfaceConfiguration struct {
	PublicKey    string         `json:"public_key"`
	ListenPort   uint16         `json:"listen_port"`
	MTU          uint32         `json:"mtu"`
	FirewallMark uint32         `json:"firewall_mark"`
	Addresses    []netip.Prefix `json:"addresses"`
}

func (k *Kernel) InspectInterface(id Link) (InterfaceConfiguration, error) {
	link, err := k.owned(id)
	if err != nil {
		return InterfaceConfiguration{}, err
	}
	if link == nil {
		return InterfaceConfiguration{}, ErrLinkMissing
	}
	device, err := k.wg.Device(id.Name)
	if err != nil {
		return InterfaceConfiguration{}, err
	}
	addresses, err := k.links.AddrList(link, netlink.FAMILY_ALL)
	if err != nil {
		return InterfaceConfiguration{}, err
	}
	out := InterfaceConfiguration{PublicKey: device.PublicKey.String(), ListenPort: uint16(device.ListenPort),
		MTU: uint32(link.Attrs().MTU), FirewallMark: uint32(device.FirewallMark), Addresses: make([]netip.Prefix, 0, len(addresses))}
	for _, a := range addresses {
		if a.IPNet != nil {
			if p, ok := config.NativePrefix(*a.IPNet); ok {
				out.Addresses = append(out.Addresses, p)
			}
		}
	}
	slices.SortFunc(out.Addresses, netip.Prefix.Compare)
	return out, nil
}
