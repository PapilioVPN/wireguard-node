package lifecycle

import (
	"context"
	"encoding/hex"
	"errors"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/execution"
)

var (
	ErrStale = errors.New("stale_execution")
	ErrStop  = errors.New("stop_failed")
)

func (m *Manager) Stop(ctx context.Context, id string) error {
	if !validID(id) {
		return config.ErrInvalid
	}
	if err := m.admit(ctx); err != nil {
		return err
	}
	defer m.release()
	if m.active != nil && m.active.link.ID != id {
		return ErrStale
	}
	if err := m.stopActive(); err != nil {
		return errors.Join(ErrStop, err)
	}
	return nil
}

// stopActive is called while holding admission. Only a successful native
// removal clears the execution and cancels its lease.
func (m *Manager) stopActive() error {
	if m.active == nil {
		return m.clearPending()
	}
	if err := m.kernel.Remove(m.active.link); err != nil {
		m.active.log("Error", "wireguard shutdown failed")
		return err
	}
	m.active.egress.Close()
	m.active.finishLog("Info", "wireguard shutdown complete")
	m.active = nil
	m.stopPeerSample()
	m.setLease(0)
	return nil
}

func (m *Manager) Close() error {
	<-m.gate
	defer m.release()
	if m.closed {
		return nil
	}
	m.closed = true
	err := m.stopActive()
	if err != nil && m.active != nil {
		m.active.egress.Close()
		m.active.finishLog("Error", "WireGuard Node closed with an interface cleanup failure")
	}
	m.stopPeerSample()
	m.setLease(0)
	return errors.Join(err, m.kernel.Close())
}

func (m *Manager) clearPending() error {
	if m.pending.ID == "" {
		return nil
	}
	if err := m.kernel.Remove(m.pending); err != nil {
		return err
	}
	m.pending = execution.Link{}
	return nil
}

func validID(id string) bool {
	if len(id) != 32 {
		return false
	}
	var token [16]byte
	_, err := hex.Decode(token[:], []byte(id))
	return err == nil
}
