package routing

import (
	"errors"
	"fmt"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/vishvananda/netlink"
	"golang.org/x/sys/unix"
)

// Resources records only changes acknowledged by the kernel for this run.
// All methods run under the lifecycle owner.
type Resources struct {
	links  *netlink.Handle
	intent config.Routing
	route  *netlink.Route
	rule   *netlink.Rule
	nat    *natTable
}

// Apply returns any partially applied resources even on error so the caller
// can roll them back before publishing a ready link.
func (p *Plan) Apply(name string, index int, id string) (*Resources, error) {
	if p == nil {
		return nil, nil
	}
	r := &Resources{links: p.links, intent: p.intent}
	var rule *netlink.Rule
	if p.intent.Policy != nil {
		var route netlink.Route
		route, rule = p.policy(name)
		if err := p.links.RouteAdd(&route); err != nil {
			return r, addError("create policy route", err)
		}
		r.route = &route
	}
	if p.intent.Masquerade {
		r.nat = &natTable{nft: p.nft, name: "pvn_wg_" + id}
		if err := r.nat.install(index, p.egress); err != nil {
			return r, errors.Join(ErrApply, err)
		}
	}
	if rule != nil {
		if err := p.links.RuleAdd(rule); err != nil {
			return r, addError("create ingress policy rule", err)
		}
		r.rule = rule
	}
	return r, nil
}

func addError(action string, err error) error {
	if errors.Is(err, unix.EEXIST) {
		return fmt.Errorf("%w: %s: %w", ErrConflict, action, err)
	}
	return fmt.Errorf("%w: %s: %w", ErrApply, action, err)
}

func (r *Resources) Outcome() *config.Routing {
	if r == nil {
		return nil
	}
	out := r.intent
	return &out
}

func (r *Resources) Healthy() (bool, error) {
	if r == nil {
		return true, nil
	}
	if err := requireForwarding(); err != nil {
		return false, err
	}
	if r.intent.Policy != nil {
		if r.route == nil || r.rule == nil {
			return false, nil
		}
		if found, err := sameRulePresent(r.links, r.rule); err != nil || !found {
			return false, err
		}
		if found, err := sameRoutePresent(r.links, r.route); err != nil || !found {
			return false, err
		}
	}
	if r.intent.Masquerade {
		if r.nat == nil {
			return false, nil
		}
		handle, rulePresent, err := r.nat.observed()
		return handle != 0 && handle == r.nat.handle && rulePresent, err
	}
	return true, nil
}

func (r *Resources) Remove() error {
	if r == nil {
		return nil
	}
	if r.rule != nil {
		present, err := sameRulePresent(r.links, r.rule)
		if err != nil {
			return err
		}
		if present {
			if err := r.links.RuleDel(r.rule); err != nil && !missingObject(err) {
				return err
			}
		}
		r.rule = nil
	}
	if r.route != nil {
		present, err := sameRoutePresent(r.links, r.route)
		if err != nil {
			return err
		}
		if present {
			if err := r.links.RouteDel(r.route); err != nil && !missingObject(err) {
				return err
			}
		}
		r.route = nil
	}
	if r.nat != nil {
		if err := r.nat.remove(); err != nil {
			return err
		}
		r.nat = nil
	}
	return nil
}

func missingObject(err error) bool {
	return errors.Is(err, unix.ENOENT) || errors.Is(err, unix.ESRCH) || errors.Is(err, unix.ENODEV)
}
