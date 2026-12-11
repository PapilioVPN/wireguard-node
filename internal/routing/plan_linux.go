// Package routing manages the IPv4 resources owned by one WireGuard execution.
package routing

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
)

var (
	ErrConflict   = errors.New("routing_conflict")
	ErrApply      = errors.New("routing_failed")
	ErrForwarding = errors.New("ipv4_forwarding_disabled")
)

// Plan resolves egress and verifies native preconditions without writing.
type Plan struct {
	links  *netlink.Handle
	intent config.Routing
	egress int
	nft    string
}

func Prepare(links *netlink.Handle, intent *config.Routing, ingress string, prior *Resources) (*Plan, error) {
	if intent == nil {
		return nil, nil
	}
	if err := requireForwarding(); err != nil {
		return nil, err
	}
	egress, err := egressLink(links, intent.EgressInterface)
	if err != nil {
		return nil, errors.Join(ErrApply, err)
	}
	if egress.Attrs().Name == ingress {
		return nil, fmt.Errorf("%w: routing egress is the WireGuard ingress", config.ErrInvalid)
	}
	p := &Plan{links: links, intent: *intent, egress: egress.Attrs().Index}
	p.intent.EgressInterface = egress.Attrs().Name
	if intent.Policy != nil {
		if err := p.checkPolicy(prior); err != nil {
			return nil, err
		}
	}
	if intent.Masquerade {
		p.nft, err = exec.LookPath("nft")
		if err != nil {
			return nil, fmt.Errorf("%w: masquerade requires nft: %w", ErrApply, err)
		}
	}
	return p, nil
}

func requireForwarding() error {
	data, err := os.ReadFile("/proc/sys/net/ipv4/ip_forward")
	if err != nil {
		return errors.Join(ErrApply, err)
	}
	if strings.TrimSpace(string(data)) != "1" {
		return ErrForwarding
	}
	return nil
}

func egressLink(links *netlink.Handle, name string) (netlink.Link, error) {
	if name != "" {
		return links.LinkByName(name)
	}
	filter := &netlink.Route{Table: unix.RT_TABLE_MAIN}
	routes, err := links.RouteListFiltered(netlink.FAMILY_V4, filter, netlink.RT_FILTER_TABLE)
	if err != nil {
		return nil, err
	}
	var best *netlink.Route
	ambiguous := false
	for _, r := range routes {
		if !defaultRoute(r) || r.Type != unix.RTN_UNICAST {
			continue
		}
		if best == nil || r.Priority < best.Priority {
			best, ambiguous = &r, len(r.MultiPath) != 0
		} else if r.Priority == best.Priority && (r.LinkIndex != best.LinkIndex || len(r.MultiPath) != 0) {
			ambiguous = true
		}
	}
	if best == nil || ambiguous || best.LinkIndex == 0 {
		return nil, errors.New("set an explicit WireGuard egress when the main IPv4 default route is absent or ambiguous")
	}
	return links.LinkByIndex(best.LinkIndex)
}
