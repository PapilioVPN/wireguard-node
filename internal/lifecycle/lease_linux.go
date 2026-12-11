package lifecycle

import "time"

const (
	leaseCadence = 5 * time.Second
	leaseGrace   = 5 * time.Second
)

func (m *Manager) touch() {
	m.lastSeen = time.Now()
}

func (m *Manager) setLease(d time.Duration) {
	if m.tick != nil {
		m.tick.Stop()
		m.tick = nil
	}
	m.epoch++
	m.lease = d
	m.touch()
	if d > 0 {
		m.schedule(m.epoch)
	}
}

func (m *Manager) schedule(epoch uint64) {
	m.tick = time.AfterFunc(leaseCadence, func() {
		<-m.gate
		defer m.release()
		if m.closed || epoch != m.epoch || m.active == nil {
			return
		}
		if time.Since(m.lastSeen) >= m.lease+leaseGrace {
			if err := m.kernel.Remove(m.active.link); err == nil {
				m.active = nil
				m.setLease(0)
				return
			}
		}
		m.schedule(epoch)
	})
}
