package lifecycle

import (
	"context"
	"errors"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/execution"
	"github.com/PapilioVPN/wireguard-node/internal/stats"
)

func (m *Manager) InterfaceTraffic(ctx context.Context, id string, reset bool) (stats.Traffic, error) {
	if !validID(id) {
		return stats.Traffic{}, config.ErrInvalid
	}
	if err := m.admit(ctx); err != nil {
		return stats.Traffic{}, err
	}
	defer m.release()
	m.touch()
	active := m.active
	if active == nil {
		return stats.Traffic{}, ErrLinkUnavailable
	}
	if active.link.ID != id {
		return stats.Traffic{}, ErrStale
	}
	rx, tx, err := m.kernel.InterfaceBytes(active.link)
	if errors.Is(err, execution.ErrLinkMissing) {
		return stats.Traffic{}, ErrLinkUnavailable
	}
	if err != nil {
		return stats.Traffic{}, err
	}
	return active.traffic.Read(stats.Traffic{UplinkBytes: tx, DownlinkBytes: rx}, reset), nil
}

func (m *Manager) RuntimeStats(ctx context.Context, id string) (stats.Runtime, error) {
	if !validID(id) {
		return stats.Runtime{}, config.ErrInvalid
	}
	if err := m.admit(ctx); err != nil {
		return stats.Runtime{}, err
	}
	defer m.release()
	m.touch()
	active := m.active
	if active == nil {
		return stats.Runtime{}, ErrLinkUnavailable
	}
	if active.link.ID != id {
		return stats.Runtime{}, ErrStale
	}
	if err := m.kernel.CheckLink(active.link); err != nil {
		if errors.Is(err, execution.ErrLinkMissing) {
			return stats.Runtime{}, ErrLinkUnavailable
		}
		return stats.Runtime{}, err
	}
	return m.runtimeStats.Read(active.startedAt), nil
}
