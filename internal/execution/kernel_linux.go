package execution

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"syscall"
	"time"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/peers"
	"github.com/PapilioVPN/wireguard-node/internal/routing"
	"github.com/vishvananda/netlink"
	"golang.zx2c4.com/wireguard/wgctrl"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

var ErrOccupied = errors.New("interface_occupied")

type Kernel struct {
	links *netlink.Handle
	wg    *wgctrl.Client
}

type Link struct {
	ID     string
	Name   string
	Index  int
	routes *routing.Resources
}

func Open() (*Kernel, error) {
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
	return &Kernel{links: links, wg: wg}, nil
}

func (k *Kernel) Close() error {
	k.links.Close()
	return k.wg.Close()
}

func (l Link) alias() string { return "papiliovpn.wg." + l.ID }

func (k *Kernel) Create(cfg config.Link, initial config.PeerSet, plan *routing.Plan) (Link, error) {
	var token [16]byte
	rand.Read(token[:])
	link := &netlink.Wireguard{LinkAttrs: netlink.LinkAttrs{Name: cfg.Name, MTU: cfg.MTU}}
	if err := k.links.LinkAdd(link); err != nil {
		if errors.Is(err, syscall.EEXIST) {
			return Link{}, ErrOccupied
		}
		return Link{}, fmt.Errorf("create WireGuard link: %w", err)
	}
	identity := Link{ID: hex.EncodeToString(token[:]), Name: cfg.Name, Index: link.Attrs().Index}
	if identity.Index == 0 {
		return Link{}, errors.New("created link has no index")
	}
	// The kernel does not apply IFLA_IFALIAS on the initial WireGuard create.
	if err := k.links.LinkSetAlias(link, identity.alias()); err != nil {
		return Link{}, errors.Join(fmt.Errorf("mark link ownership: %w", err), k.links.LinkDel(link))
	}
	port := cfg.ListenPort
	native := wgtypes.Config{PrivateKey: &cfg.PrivateKey, ListenPort: &port, Peers: peers.Startup(initial.Peers, cfg.PresharedKey)}
	if err := k.wg.ConfigureDevice(cfg.Name, native); err != nil {
		return k.failed(identity, "configure WireGuard", err)
	}
	for _, prefix := range cfg.Addresses {
		addr := config.IPNet(prefix)
		if err := k.links.AddrAdd(link, &netlink.Addr{IPNet: &addr}); err != nil {
			return k.failed(identity, "assign interface address", err)
		}
	}
	resources, err := plan.Apply(identity.Name, identity.Index, identity.ID)
	identity.routes = resources
	if err != nil {
		return k.failed(identity, "install WireGuard routing", err)
	}
	if err := k.links.LinkSetUp(link); err != nil {
		return k.failed(identity, "bring interface up", err)
	}
	return identity, nil
}

func (k *Kernel) failed(link Link, action string, err error) (Link, error) {
	err = fmt.Errorf("%s: %w", action, err)
	if cleanup := k.Remove(link); cleanup != nil {
		return link, errors.Join(err, fmt.Errorf("clean up failed start: %w", cleanup))
	}
	return Link{}, err
}

func (k *Kernel) Healthy(id Link) (bool, error) {
	native, err := k.owned(id)
	if err != nil || native == nil {
		return false, err
	}
	return native.Attrs().Flags&net.FlagUp != 0, nil
}

func (k *Kernel) Available(name string) error {
	_, err := k.links.LinkByName(name)
	switch {
	case err == nil:
		return ErrOccupied
	case missing(err):
		return nil
	default:
		return err
	}
}

func (k *Kernel) Remove(id Link) error {
	if err := id.routes.Remove(); err != nil {
		return fmt.Errorf("remove WireGuard routing: %w", err)
	}
	native, err := k.owned(id)
	if err != nil || native == nil {
		return err
	}
	if err := k.links.LinkDel(native); err != nil && !missing(err) {
		return err
	}
	return nil
}

// CheckLink verifies native ownership without requiring the link to be up.
func (k *Kernel) CheckLink(id Link) error {
	link, err := k.owned(id)
	if err != nil {
		return err
	}
	if link == nil {
		return ErrLinkMissing
	}
	return nil
}

func (k *Kernel) owned(id Link) (netlink.Link, error) {
	link, err := k.links.LinkByIndex(id.Index)
	if missing(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if link.Type() != "wireguard" || link.Attrs().Name != id.Name || link.Attrs().Alias != id.alias() {
		return nil, nil
	}
	return link, nil
}

func missing(err error) bool {
	var notFound netlink.LinkNotFoundError
	return errors.Is(err, syscall.ENODEV) || errors.As(err, &notFound)
}
