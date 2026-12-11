package execution

import (
	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/routing"
)

func (k *Kernel) PrepareRouting(intent *config.Routing, ingress string, previous Link) (*routing.Plan, error) {
	return routing.Prepare(k.links, intent, ingress, previous.routes)
}

func (l Link) Routing() *config.Routing { return l.routes.Outcome() }

func (l Link) RoutingHealthy() (bool, error) { return l.routes.Healthy() }
