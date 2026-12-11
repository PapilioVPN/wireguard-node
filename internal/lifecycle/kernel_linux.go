package lifecycle

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"syscall"
	"time"

	"github.com/vishvananda/netlink"
	"golang.zx2c4.com/wireguard/wgctrl"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

type kernel struct {
	links *netlink.Handle
	wg    *wgctrl.Client
}

type execution struct {
	id    string
	index int
	cfg   prepared
}

func openKernel() (*kernel, error) {
	links, err := netlink.NewHandle(syscall.NETLINK_ROUTE)
	if err != nil {
		return nil, err
	}
	if err := links.SetSocketTimeout(3 * time.Second); err != nil {
		links.Close()
		return nil, err
	}
	wg, err := wgctrl.New()
	if err != nil {
		links.Close()
		return nil, err
	}
	return &kernel{links: links, wg: wg}, nil
}

func (k *kernel) close() error {
	k.links.Close()
	return k.wg.Close()
}

func (e execution) alias() string { return "papiliovpn-wireguard:" + e.id }

func (k *kernel) create(cfg prepared) (execution, error) {
	var token [16]byte
	rand.Read(token[:])
	next := execution{cfg: cfg, id: hex.EncodeToString(token[:])}
	link := &netlink.Wireguard{LinkAttrs: netlink.LinkAttrs{Name: cfg.name, MTU: cfg.mtu}}
	if err := k.links.LinkAdd(link); err != nil {
		if errors.Is(err, syscall.EEXIST) {
			return execution{}, ErrConflict
		}
		return execution{}, fmt.Errorf("create interface: %w", err)
	}
	next.index = link.Attrs().Index
	if next.index == 0 {
		return execution{}, errors.New("created interface index unavailable")
	}
	// The kernel does not apply IFLA_IFALIAS during WireGuard link creation.
	// Mark the index from the successful exclusive create before configuring it.
	if err := k.links.LinkSetAlias(link, next.alias()); err != nil {
		return execution{}, errors.Join(fmt.Errorf("mark interface ownership: %w", err), k.links.LinkDel(link))
	}
	linkState, err := k.ownedLink(next)
	if err != nil {
		return execution{}, errors.Join(err, k.remove(next))
	}
	port, private := cfg.port, cfg.private
	if err := k.wg.ConfigureDevice(cfg.name, wgtypes.Config{
		PrivateKey: &private, ListenPort: &port, ReplacePeers: len(cfg.peers) > 0, Peers: cfg.peers,
	}); err != nil {
		return execution{}, errors.Join(fmt.Errorf("configure WireGuard: %w", err), k.remove(next))
	}
	for _, prefix := range cfg.addresses {
		ip := ipnet(prefix)
		if err := k.links.AddrAdd(linkState, &netlink.Addr{IPNet: &ip}); err != nil {
			return execution{}, errors.Join(fmt.Errorf("assign address: %w", err), k.remove(next))
		}
	}
	if err := k.links.LinkSetUp(linkState); err != nil {
		return execution{}, errors.Join(fmt.Errorf("bring interface up: %w", err), k.remove(next))
	}
	return next, nil
}

func (k *kernel) ownedLink(e execution) (netlink.Link, error) {
	var link netlink.Link
	var err error
	if e.index != 0 {
		link, err = k.links.LinkByIndex(e.index)
	} else {
		link, err = k.links.LinkByName(e.cfg.name)
	}
	if err != nil {
		return nil, err
	}
	a := link.Attrs()
	if a.Name != e.cfg.name || a.Alias != e.alias() || link.Type() != "wireguard" {
		return nil, ErrConflict
	}
	return link, nil
}

func (k *kernel) presentAndUp(e execution) (bool, error) {
	link, err := k.ownedLink(e)
	if linkMissing(err) || errors.Is(err, ErrConflict) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return link.Attrs().Flags&net.FlagUp != 0, nil
}

func (k *kernel) healthy(e execution) (bool, error) {
	up, err := k.presentAndUp(e)
	if err != nil || !up {
		return up, err
	}
	device, err := k.wg.Device(e.cfg.name)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return device.Type == wgtypes.LinuxKernel && device.ListenPort == e.cfg.port &&
		device.PublicKey == e.cfg.public, nil
}

func (k *kernel) remove(e execution) error {
	link, err := k.ownedLink(e)
	if linkMissing(err) || errors.Is(err, ErrConflict) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := k.links.LinkDel(link); err != nil && !linkMissing(err) && !errors.Is(err, syscall.ENODEV) {
		return err
	}
	return nil
}

func (k *kernel) available(name string) error {
	_, err := k.links.LinkByName(name)
	if linkMissing(err) {
		return nil
	}
	if err != nil {
		return err
	}
	return ErrConflict
}

func linkMissing(err error) bool {
	var missing netlink.LinkNotFoundError
	return errors.As(err, &missing) || errors.Is(err, syscall.ENODEV)
}
