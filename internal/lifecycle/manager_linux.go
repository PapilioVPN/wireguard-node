package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type Manager struct {
	mu      sync.Mutex
	kernel  *kernel
	version string
	active  execution
	timer   *time.Timer
	expires time.Time
	closed  bool
}

func New(version string) (*Manager, error) {
	kernel, err := openKernel()
	if err != nil {
		return nil, err
	}
	return &Manager{kernel: kernel, version: version}, nil
}

func (m *Manager) Start(ctx context.Context, req StartRequest) (Status, error) {
	cfg, err := prepare(req)
	if err != nil {
		return Status{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.admit(ctx); err != nil {
		return Status{}, err
	}
	previous := m.active
	same := previous.id != "" && previous.cfg.sameInterface(cfg)
	if same {
		up, err := m.kernel.healthy(previous)
		if err != nil {
			return Status{}, err
		}
		if up {
			m.arm(cfg.lease)
			return m.snapshot("ready"), nil
		}
		// A repeated Start is a lease refresh, not an independent peer update.
		cfg.peers = previous.cfg.peers
	} else if previous.id != "" && previous.cfg.name != cfg.name {
		if err := m.kernel.available(cfg.name); err != nil {
			return Status{}, err
		}
	}
	if previous.id != "" {
		if err := m.kernel.remove(previous); err != nil {
			return Status{}, err
		}
	}
	deadline := m.expires
	m.clear()
	active, err := m.kernel.create(cfg)
	if err == nil {
		m.active = active
		m.arm(cfg.lease)
		return m.snapshot("ready"), nil
	}
	if previous.id == "" || same && errors.Is(err, ErrConflict) {
		return Status{}, err
	}
	restored, restoreErr := m.kernel.create(previous.cfg)
	if restoreErr != nil {
		return Status{}, fmt.Errorf("%w: %w", ErrRollback, errors.Join(err, restoreErr))
	}
	m.active = restored
	if !deadline.IsZero() {
		m.arm(max(time.Until(deadline), time.Nanosecond))
	}
	return Status{}, err
}

func (m *Manager) Status(ctx context.Context) (Status, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.admit(ctx); err != nil {
		return Status{}, err
	}
	if m.active.id == "" {
		return m.snapshot("stopped"), nil
	}
	up, err := m.kernel.presentAndUp(m.active)
	if err != nil {
		return Status{}, err
	}
	if !up {
		return m.snapshot("degraded"), nil
	}
	return m.snapshot("ready"), nil
}

func (m *Manager) Stop(ctx context.Context, executionID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.admit(ctx); err != nil {
		return err
	}
	if m.active.id == "" {
		return nil
	}
	if executionID == "" || executionID != m.active.id {
		return ErrStale
	}
	return m.stop()
}

func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil
	}
	m.closed = true
	err := m.stop()
	m.clear()
	return errors.Join(err, m.kernel.close())
}

func (m *Manager) admit(ctx context.Context) error {
	if m.closed {
		return ErrClosed
	}
	return ctx.Err()
}

func (m *Manager) snapshot(state string) Status {
	e := m.active
	return Status{State: state, NodeVersion: m.version, ExecutionID: e.id,
		Interface: e.cfg.name, Index: e.index, ListenPort: uint16(e.cfg.port)}
}

func (m *Manager) stop() error {
	if m.active.id != "" {
		if err := m.kernel.remove(m.active); err != nil {
			return err
		}
	}
	m.clear()
	return nil
}

func (m *Manager) clear() {
	m.arm(0)
	m.active = execution{}
}

func (m *Manager) arm(lease time.Duration) {
	if m.timer != nil {
		m.timer.Stop()
		m.timer = nil
	}
	m.expires = time.Time{}
	if lease <= 0 {
		return
	}
	until := time.Now().Add(lease)
	m.expires = until
	m.timer = time.AfterFunc(lease, func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		if !m.closed && m.expires.Equal(until) {
			_ = m.stop()
		}
	})
}
