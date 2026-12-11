package routing

import (
	"errors"
	"fmt"
	"net"
	"reflect"

	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
)

// Deliberately different from the protocols normally used by host managers.
const routeProtocol = 242

func (p *Plan) checkPolicy(prior *Resources) error {
	table, priority := int(p.intent.Policy.Table), int(p.intent.Policy.Priority)
	routes, err := policyRoutes(p.links, table)
	if err != nil {
		return errors.Join(ErrApply, err)
	}
	matchedRoute := false
	for _, r := range routes {
		if matchedRoute || prior == nil || prior.route == nil || !sameRoute(r, *prior.route) {
			return fmt.Errorf("%w: IPv4 table %d is already in use", ErrConflict, table)
		}
		matchedRoute = true
	}
	rules, err := p.links.RuleList(netlink.FAMILY_V4)
	if err != nil {
		return errors.Join(ErrApply, err)
	}
	matched := false
	for _, r := range rules {
		if r.Priority != priority && r.Table != table {
			continue
		}
		if matched || prior == nil || prior.rule == nil || !sameRule(r, *prior.rule) {
			return fmt.Errorf("%w: IPv4 policy priority %d or table %d is already in use", ErrConflict, priority, table)
		}
		matched = true
	}
	return nil
}

func (p *Plan) policy(ingress string) (netlink.Route, *netlink.Rule) {
	v := p.intent.Policy
	route := netlink.Route{Family: netlink.FAMILY_V4, LinkIndex: p.egress, Table: int(v.Table), Protocol: routeProtocol,
		Dst: &net.IPNet{IP: net.IPv4zero.To4(), Mask: net.CIDRMask(0, 32)}, Type: unix.RTN_UNICAST, Scope: netlink.SCOPE_LINK}
	if v.Gateway.IsValid() {
		route.Gw, route.Scope = net.IP(v.Gateway.AsSlice()), netlink.SCOPE_UNIVERSE
	}
	rule := netlink.NewRule()
	rule.Family, rule.Table, rule.Priority = netlink.FAMILY_V4, int(v.Table), int(v.Priority)
	rule.IifName, rule.Protocol = ingress, routeProtocol
	return route, rule
}

func policyRoutes(h *netlink.Handle, table int) ([]netlink.Route, error) {
	return h.RouteListFiltered(netlink.FAMILY_V4, &netlink.Route{Table: table}, netlink.RT_FILTER_TABLE)
}

func defaultRoute(r netlink.Route) bool {
	return r.Dst == nil || r.Dst.String() == "0.0.0.0/0"
}

func sameRoute(a, b netlink.Route) bool {
	if !defaultRoute(a) || !defaultRoute(b) {
		return false
	}
	a.Dst, b.Dst = nil, nil
	return a.Equal(b)
}

func sameRule(a, b netlink.Rule) bool { return reflect.DeepEqual(a, b) }

func sameRoutePresent(h *netlink.Handle, want *netlink.Route) (bool, error) {
	routes, err := policyRoutes(h, want.Table)
	for _, r := range routes {
		if sameRoute(r, *want) {
			return true, err
		}
	}
	return false, err
}

func sameRulePresent(h *netlink.Handle, want *netlink.Rule) (bool, error) {
	rules, err := h.RuleListFiltered(netlink.FAMILY_V4, &netlink.Rule{Priority: want.Priority}, netlink.RT_FILTER_PRIORITY)
	for _, r := range rules {
		if sameRule(r, *want) {
			return true, err
		}
	}
	return false, err
}
