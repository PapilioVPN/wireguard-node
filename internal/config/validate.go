package config

// Validation describes a configuration accepted for a fresh Start. It reports
// no promise about host privileges, available ports, or runtime connectivity.
type Validation struct {
	InterfaceName string   `json:"interface_name"`
	ListenPort    uint16   `json:"listen_port"`
	PublicKey     string   `json:"public_key"`
	EligiblePeers int      `json:"eligible_peers"`
	ExcludedPeers []string `json:"excluded_peers,omitempty"`
}

func PrepareSettings(req StartRequest) (Link, *Routing, error) {
	link, err := PrepareLink(req.Config)
	if err != nil {
		return Link{}, nil, err
	}
	route, err := PrepareRouting(req.Routing, link.Name)
	return link, route, err
}

func Validate(req StartRequest) (Validation, error) {
	link, _, err := PrepareSettings(req)
	if err != nil {
		return Validation{}, err
	}
	peers, err := PreparePeers(link, req.Peers)
	if err != nil {
		return Validation{}, err
	}
	return Validation{InterfaceName: link.Name, ListenPort: uint16(link.ListenPort), PublicKey: link.PublicKey.String(),
		EligiblePeers: len(peers.Peers), ExcludedPeers: peers.Excluded}, nil
}
