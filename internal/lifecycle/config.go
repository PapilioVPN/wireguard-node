package lifecycle

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"time"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

var (
	ErrInvalidConfig = errors.New("invalid_config")
	ErrConflict      = errors.New("interface_conflict")
	ErrStale         = errors.New("stale_execution")
	ErrClosed        = errors.New("node_closed")
	ErrRollback      = errors.New("rollback_failed")
)

type StartRequest struct {
	Interface        string         `json:"interface"`
	PrivateKey       string         `json:"private_key"`
	ListenPort       uint16         `json:"listen_port"`
	Addresses        []netip.Prefix `json:"addresses"`
	MTU              uint16         `json:"mtu,omitempty"`
	Peers            []Peer         `json:"peers,omitempty"`
	KeepAliveSeconds uint32         `json:"keep_alive_seconds,omitempty"`
}

type Peer struct {
	PublicKey    string         `json:"public_key"`
	PresharedKey string         `json:"preshared_key,omitempty"`
	AllowedIPs   []netip.Prefix `json:"allowed_ips"`
}

type Status struct {
	State       string `json:"state"`
	NodeVersion string `json:"node_version"`
	Interface   string `json:"interface,omitempty"`
	Index       int    `json:"index,omitempty"`
	ExecutionID string `json:"execution_id,omitempty"`
	ListenPort  uint16 `json:"listen_port,omitempty"`
}

type prepared struct {
	name      string
	private   wgtypes.Key
	public    wgtypes.Key
	port      int
	addresses []netip.Prefix
	mtu       int
	peers     []wgtypes.PeerConfig
	lease     time.Duration
}

func Validate(req StartRequest) error {
	_, err := prepare(req)
	return err
}

func prepare(req StartRequest) (prepared, error) {
	name := req.Interface
	if name == "" {
		name = "wg0"
	}
	if !validName(name) {
		return prepared{}, invalid("interface name")
	}
	if req.MTU != 0 && (req.MTU < 576 || req.MTU > 9000) {
		return prepared{}, invalid("MTU")
	}
	private, err := wgtypes.ParseKey(req.PrivateKey)
	if err != nil || private == (wgtypes.Key{}) {
		return prepared{}, invalid("private key")
	}
	port := int(req.ListenPort)
	if port == 0 {
		port = 51820
	}
	if len(req.Addresses) > 64 || len(req.Peers) > 4096 {
		return prepared{}, invalid("address or peer limit")
	}
	addresses := make(map[netip.Addr]bool, len(req.Addresses))
	for _, address := range req.Addresses {
		if !validIP(address) || address.Addr().IsUnspecified() || addresses[address.Addr()] {
			return prepared{}, invalid("interface address")
		}
		addresses[address.Addr()] = true
	}

	peers := make([]wgtypes.PeerConfig, 0, len(req.Peers))
	keys := make(map[wgtypes.Key]bool, len(req.Peers))
	public := private.PublicKey()
	prefixes := make(map[netip.Prefix]bool)
	for _, peer := range req.Peers {
		key, err := wgtypes.ParseKey(peer.PublicKey)
		if err != nil || key == (wgtypes.Key{}) || key == public || keys[key] {
			return prepared{}, invalid("peer public key")
		}
		keys[key] = true
		cfg := wgtypes.PeerConfig{PublicKey: key, ReplaceAllowedIPs: true}
		if peer.PresharedKey != "" {
			psk, err := wgtypes.ParseKey(peer.PresharedKey)
			if err != nil {
				return prepared{}, invalid("preshared key")
			}
			cfg.PresharedKey = &psk
		}
		if len(peer.AllowedIPs) == 0 || len(peer.AllowedIPs) > 64 {
			return prepared{}, invalid("peer prefix count")
		}
		cfg.AllowedIPs = make([]net.IPNet, 0, len(peer.AllowedIPs))
		for _, prefix := range peer.AllowedIPs {
			if !validIP(prefix) || prefix != prefix.Masked() || prefixes[prefix] {
				return prepared{}, invalid("peer prefix")
			}
			prefixes[prefix] = true
			cfg.AllowedIPs = append(cfg.AllowedIPs, ipnet(prefix))
		}
		peers = append(peers, cfg)
	}
	return prepared{
		name: name, private: private, public: public, port: port, addresses: slices.Clone(req.Addresses),
		mtu: int(req.MTU), peers: peers, lease: time.Duration(req.KeepAliveSeconds) * time.Second,
	}, nil
}

func (cfg prepared) sameInterface(other prepared) bool {
	return cfg.name == other.name && cfg.private == other.private && cfg.port == other.port &&
		cfg.mtu == other.mtu && slices.Equal(cfg.addresses, other.addresses)
}

func validName(s string) bool {
	if len(s) == 0 || len(s) > 15 || s == "." || s == ".." {
		return false
	}
	for i := range len(s) {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.') {
			return false
		}
	}
	return true
}

func validIP(prefix netip.Prefix) bool {
	return prefix.IsValid() && !prefix.Addr().Is4In6()
}

func ipnet(prefix netip.Prefix) net.IPNet {
	return net.IPNet{IP: prefix.Addr().AsSlice(), Mask: net.CIDRMask(prefix.Bits(), prefix.Addr().BitLen())}
}

func invalid(field string) error { return fmt.Errorf("%w: %s", ErrInvalidConfig, field) }
