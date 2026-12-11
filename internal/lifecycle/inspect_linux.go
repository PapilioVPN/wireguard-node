package lifecycle

import (
	"context"
	"errors"
	"time"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/execution"
	"github.com/PapilioVPN/wireguard-node/internal/peers"
)

func (m *Manager) InspectInterface(ctx context.Context, id string) (execution.InterfaceConfiguration, error) {
	if !validID(id) {
		return execution.InterfaceConfiguration{}, config.ErrInvalid
	}
	if err := m.admit(ctx); err != nil {
		return execution.InterfaceConfiguration{}, err
	}
	defer m.release()
	m.touch()
	if m.active == nil {
		return execution.InterfaceConfiguration{}, ErrLinkUnavailable
	}
	if m.active.link.ID != id {
		return execution.InterfaceConfiguration{}, ErrStale
	}
	out, err := m.kernel.InspectInterface(m.active.link)
	if errors.Is(err, execution.ErrLinkMissing) {
		err = ErrLinkUnavailable
	}
	return out, err
}

func (m *Manager) ListPeers(ctx context.Context, id, after string, limit uint32) (peers.PeerPage, error) {
	if !validID(id) || len(after) > 320 || limit > peers.MaxPageSize {
		return peers.PeerPage{}, config.ErrInvalid
	}
	if limit == 0 {
		limit = peers.DefaultPageSize
	}
	if err := m.admit(ctx); err != nil {
		return peers.PeerPage{}, err
	}
	defer m.release()
	m.touch()
	active, err := m.requireSampledExecution(id)
	if err != nil {
		return peers.PeerPage{}, err
	}
	view, err := readInventory(m.kernel, active, m.peerSampleInterval)
	if err != nil {
		return peers.PeerPage{}, err
	}
	return view.Page(after, int(limit)), nil
}

func readInventory(kernel peerKernel, active *managed, interval time.Duration) (*peers.Inventory, error) {
	if v := active.inventory; v != nil && time.Since(v.ObservedAt) < interval {
		return v, nil
	}
	if active.peerReadError != nil && time.Now().Before(active.nextPeerRead) {
		return nil, active.peerReadError
	}
	native, at, err := observePeerSample(kernel, active, interval)
	if err != nil {
		return nil, err
	}
	active.inventory = peers.ObserveInventory(at, native, active.roster, &active.peerLedger)
	return active.inventory, nil
}
