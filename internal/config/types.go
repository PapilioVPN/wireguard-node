package config

import (
	"errors"
	"net/netip"

	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

var ErrInvalid = errors.New("invalid_config")

const (
	MaxAddresses = 64
	MaxPeers     = 4096
	MaxPeerIPs   = 64
)

type StartRequest struct {
	Config           Interface `json:"config"`
	Peers            []Peer    `json:"peers,omitempty"`
	KeepAliveSeconds uint32    `json:"keep_alive_seconds,omitempty"`
	Routing          *Routing  `json:"routing,omitempty"`
}

type Interface struct {
	Name         string         `json:"interface_name,omitempty"`
	PrivateKey   string         `json:"private_key"`
	PresharedKey string         `json:"preshared_key,omitempty"`
	ListenPort   uint16         `json:"listen_port,omitempty"`
	MTU          *uint16        `json:"mtu,omitempty"`
	Addresses    []netip.Prefix `json:"addresses,omitempty"`
}

type Peer struct {
	ID         string         `json:"id"`
	PublicKey  string         `json:"public_key"`
	AllowedIPs []netip.Prefix `json:"allowed_ips"`
}

type Link struct {
	Name         string
	PrivateKey   wgtypes.Key
	PublicKey    wgtypes.Key
	PresharedKey *wgtypes.Key
	ListenPort   int
	MTU          int
	Addresses    []netip.Prefix
}

type PeerSet struct {
	Peers    []ManagedPeer
	Excluded []string
}

// ManagedPeer is the normalized identity and native public routing config.
type ManagedPeer struct {
	ID       string
	Key      wgtypes.Key
	Prefixes []netip.Prefix
}

// PeerChange explicitly replaces or removes one peer in a partial request.
type PeerChange struct {
	Peer
	Remove bool `json:"remove,omitempty"`
}
