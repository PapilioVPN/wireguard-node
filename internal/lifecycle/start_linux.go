package lifecycle

import (
	"context"
	"errors"
	"time"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/execution"
	"github.com/PapilioVPN/wireguard-node/internal/logstream"
	"github.com/PapilioVPN/wireguard-node/internal/peers"
	"github.com/PapilioVPN/wireguard-node/internal/probe"
	"github.com/PapilioVPN/wireguard-node/internal/stats"
)

var (
	ErrClosed   = errors.New("node_closed")
	ErrApply    = errors.New("start_failed")
	ErrRecovery = errors.New("recovery_failed")
)

type Manager struct {
	gate         chan struct{}
	kernel       *execution.Kernel
	active       *managed
	pending      execution.Link
	version      string
	toolsVersion string
	closed       bool

	lease              time.Duration
	lastSeen           time.Time
	tick               *time.Timer
	epoch              uint64
	peerSampleInterval time.Duration
	peerTimer          *time.Timer
	runtimeStats       stats.RuntimeSampler
	prober             *probe.Prober
}

type managed struct {
	link             execution.Link
	config           config.Link
	roster           *peers.Roster
	peerStateUnknown bool
	traffic          stats.InterfaceWindow
	peerLedger       stats.PeerLedger
	nextPeerRead     time.Time
	peerReadError    error
	startedAt        time.Time
	logs             logstream.Buffer
	egress           *probe.Target
	routing          *config.Routing
}

type Info struct {
	Started               bool            `json:"started"`
	NodeVersion           string          `json:"node_version"`
	WireGuardToolsVersion string          `json:"wireguard_tools_version,omitempty"`
	ExecutionID           string          `json:"execution_id,omitempty"`
	Interface             string          `json:"interface_name,omitempty"`
	Index                 int             `json:"interface_index,omitempty"`
	Routing               *config.Routing `json:"routing,omitempty"`
}

type StartResult struct {
	Info
	Attached      bool     `json:"attached"`
	ExcludedPeers []string `json:"excluded_peers,omitempty"`
}

func New(version string, peerSampleInterval time.Duration, prober *probe.Prober) (*Manager, error) {
	if peerSampleInterval <= 0 {
		return nil, errors.New("peer sample interval must be positive")
	}
	kernel, err := execution.Open()
	if err != nil {
		return nil, err
	}
	gate := make(chan struct{}, 1)
	gate <- struct{}{}
	return &Manager{gate: gate, kernel: kernel, version: version, toolsVersion: execution.ToolsVersion(), peerSampleInterval: peerSampleInterval, prober: prober}, nil
}

func (m *Manager) Start(ctx context.Context, req config.StartRequest) (StartResult, error) {
	if err := m.admit(ctx); err != nil {
		return StartResult{}, err
	}
	defer m.release()
	// After admission, individual native changes are not canceled by a
	// disconnected caller. The operation must finish or clean up.
	m.touch()
	defer m.touch()
	prepared, err := config.PrepareLink(req.Config)
	if err != nil {
		return StartResult{}, err
	}
	routeConfig, err := config.PrepareRouting(req.Routing, prepared.Name)
	if err != nil {
		return StartResult{}, err
	}
	if err := m.clearPending(); err != nil {
		return StartResult{}, errors.Join(ErrRecovery, err)
	}
	newLease := time.Duration(req.KeepAliveSeconds) * time.Second
	prior := m.active
	if prior != nil && prior.config.Equal(prepared) && prior.routing.Equal(routeConfig) {
		healthy, err := m.kernel.Healthy(prior.link)
		if err == nil && healthy {
			healthy, err = prior.link.RoutingHealthy()
		}
		if err != nil {
			return StartResult{}, errors.Join(ErrApply, err)
		}
		if healthy {
			m.setLease(newLease)
			return StartResult{Info: m.describe(true), Attached: true}, nil
		}
	}
	initial, err := config.PreparePeers(prepared, req.Peers)
	if err != nil {
		return StartResult{}, err
	}
	var previous execution.Link
	if prior != nil {
		previous = prior.link
	}
	plan, err := m.kernel.PrepareRouting(routeConfig, prepared.Name, previous)
	if err != nil {
		return StartResult{}, errors.Join(ErrApply, err)
	}
	if prior != nil {
		if prior.link.Name != prepared.Name {
			if err := m.kernel.Available(prepared.Name); err != nil {
				return StartResult{}, errors.Join(ErrApply, err)
			}
		}
		if err := m.kernel.Remove(prior.link); err != nil {
			prior.log("Error", "could not remove WireGuard interface for replacement")
			return StartResult{}, errors.Join(ErrApply, err)
		}
		prior.egress.Close()
		prior.finishLog("Info", "wireguard shutdown complete for replacement")
	}
	previousLease := m.lease
	m.stopPeerSample()
	m.setLease(0)
	m.active = nil
	link, err := m.kernel.Create(prepared, initial, plan)
	if err == nil {
		m.activate(link, prepared, routeConfig, peers.NewRoster(initial.Peers), newLease)
		m.active.log("Info", "WireGuard interface "+link.Name+" initialized successfully")
		return StartResult{Info: m.describe(true), ExcludedPeers: initial.Excluded}, nil
	}
	if link.ID != "" {
		m.pending = link
		return StartResult{}, errors.Join(ErrRecovery, err)
	}
	if prior == nil || prior.link.Name == prepared.Name && errors.Is(err, execution.ErrOccupied) {
		return StartResult{}, errors.Join(ErrApply, err)
	}
	restorePlan, restoreErr := m.kernel.PrepareRouting(prior.routing, prior.link.Name, execution.Link{})
	if restoreErr != nil {
		return StartResult{}, errors.Join(ErrRecovery, err, restoreErr)
	}
	restored, restoreErr := m.kernel.Create(prior.config, config.PeerSet{Peers: prior.roster.Snapshot()}, restorePlan)
	if restoreErr != nil {
		m.pending = restored
		return StartResult{}, errors.Join(ErrRecovery, err, restoreErr)
	}
	m.activate(restored, prior.config, prior.routing, prior.roster, previousLease)
	m.active.log("Warning", "WireGuard interface "+restored.Name+" restored after a failed replacement")
	return StartResult{}, errors.Join(ErrApply, err)
}

func (m *Manager) activate(link execution.Link, cfg config.Link, routeConfig *config.Routing, roster *peers.Roster, lease time.Duration) {
	m.active = &managed{
		link: link, config: cfg, routing: routeConfig, roster: roster, startedAt: time.Now(), egress: m.prober.ForLink(link.Name, link.Index),
	}
	m.setLease(lease)
	m.schedulePeerSample(m.active)
}

func (m *Manager) Info(ctx context.Context) (Info, error) {
	if err := m.admit(ctx); err != nil {
		return Info{}, err
	}
	defer m.release()
	m.touch()
	if m.active == nil {
		return m.describe(false), nil
	}
	healthy, err := m.kernel.Healthy(m.active.link)
	if err != nil {
		return Info{}, err
	}
	return m.describe(healthy), nil
}

func (m *Manager) describe(started bool) Info {
	out := Info{Started: started, NodeVersion: m.version}
	if m.active != nil {
		l := m.active.link
		out.ExecutionID, out.Interface, out.Index = l.ID, l.Name, l.Index
		out.WireGuardToolsVersion = m.toolsVersion
		out.Routing = l.Routing()
	}
	return out
}

func (m *Manager) admit(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-m.gate:
	}
	if err := ctx.Err(); err != nil {
		m.release()
		return err
	}
	if m.closed {
		m.release()
		return ErrClosed
	}
	return nil
}

func (m *Manager) release() { m.gate <- struct{}{} }
