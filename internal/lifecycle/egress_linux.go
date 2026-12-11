package lifecycle

import (
	"context"
	"errors"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/execution"
	"github.com/PapilioVPN/wireguard-node/internal/probe"
)

func (m *Manager) ProbeEgress(ctx context.Context, id string) (probe.Result, error) {
	if !validID(id) {
		return probe.Result{}, config.ErrInvalid
	}
	active, err := m.probeExecution(ctx, id)
	if err != nil {
		return probe.Result{}, err
	}
	out, err := active.egress.Run(ctx)
	if errors.Is(err, probe.ErrEnded) {
		return probe.Result{}, ErrStale
	}
	if err != nil {
		return probe.Result{}, err
	}
	// Never hold lifecycle admission while waiting for the network. A probe
	// from an earlier generation must not be reported as a current sample.
	if err := m.admit(ctx); err != nil {
		return probe.Result{}, err
	}
	defer m.release()
	if m.active != active {
		return probe.Result{}, ErrStale
	}
	return out, nil
}

func (m *Manager) probeExecution(ctx context.Context, id string) (*managed, error) {
	if err := m.admit(ctx); err != nil {
		return nil, err
	}
	defer m.release()
	active := m.active
	if active == nil {
		return nil, ErrLinkUnavailable
	}
	if active.link.ID != id {
		return nil, ErrStale
	}
	m.touch()
	if active.egress == nil {
		return nil, probe.ErrDisabled
	}
	if err := m.kernel.CheckLink(active.link); err != nil {
		if errors.Is(err, execution.ErrLinkMissing) {
			return nil, ErrLinkUnavailable
		}
		return nil, err
	}
	return active, nil
}
