package lifecycle

import (
	"context"
	"errors"
	"time"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/execution"
	"github.com/PapilioVPN/wireguard-node/internal/peers"
	"github.com/PapilioVPN/wireguard-node/internal/stats"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

var ErrPeerStats = errors.New("peer_sample_failed")

func (m *Manager) PeerTraffic(ctx context.Context, id, peerID string, reset bool) ([]stats.PeerUsage, error) {
	if !validID(id) || len(peerID) > 320 {
		return nil, config.ErrInvalid
	}
	if err := m.admit(ctx); err != nil {
		return nil, err
	}
	defer m.release()
	m.touch()
	active, err := m.requireSampledExecution(id)
	if err != nil {
		return nil, err
	}
	key, exists := active.roster.Key(peerID)
	if peerID != "" && !exists {
		return []stats.PeerUsage{}, nil
	}
	if err := refreshPeerSample(m.kernel, active, m.peerSampleInterval); err != nil {
		return nil, err
	}
	if peerID != "" {
		return active.peerLedger.One(peerID, key, reset), nil
	}
	return active.peerLedger.All(active.roster.Owner, reset)
}

func (m *Manager) PeerActivity(ctx context.Context, id, peerID string) (stats.PeerActivity, error) {
	if !validID(id) || peerID == "" || len(peerID) > 320 {
		return stats.PeerActivity{}, config.ErrInvalid
	}
	if err := m.admit(ctx); err != nil {
		return stats.PeerActivity{}, err
	}
	defer m.release()
	m.touch()
	active, err := m.requireSampledExecution(id)
	if err != nil {
		return stats.PeerActivity{}, err
	}
	key, exists := active.roster.Key(peerID)
	if !exists {
		return stats.PeerActivity{ID: peerID}, nil
	}
	if err := refreshPeerSample(m.kernel, active, m.peerSampleInterval); err != nil {
		return stats.PeerActivity{}, err
	}
	return active.peerLedger.Activity(time.Now(), peerID, key), nil
}

func (m *Manager) requireSampledExecution(id string) (*managed, error) {
	active := m.active
	switch {
	case active == nil:
		return nil, ErrLinkUnavailable
	case active.link.ID != id:
		return nil, ErrStale
	case active.peerStateUnknown:
		return nil, ErrSyncRecovery
	default:
		return active, nil
	}
}

func refreshPeerSample(kernel peerKernel, active *managed, interval time.Duration) error {
	if active.roster.Len() == 0 {
		return nil
	}
	if time.Now().Before(active.nextPeerRead) {
		return active.peerReadError
	}
	_, _, err := observePeerSample(kernel, active, interval)
	return err
}

func observePeerSample(kernel peerKernel, active *managed, interval time.Duration) ([]wgtypes.Peer, time.Time, error) {
	observed, err := kernel.ObservePeers(active.link)
	at := time.Now()
	active.inventory = nil
	switch {
	case errors.Is(err, execution.ErrLinkMissing):
		err = ErrLinkUnavailable
	case err != nil:
		err = errors.Join(ErrPeerStats, err)
	default:
		active.peerLedger.Observe(at, observed, active.roster.Owner)
	}
	if err != nil && active.peerReadError == nil {
		active.log("Warning", "WireGuard peer sample skipped ("+ErrorCode(err)+")")
	}
	active.nextPeerRead, active.peerReadError = at.Add(interval), err
	return observed, at, err
}

func (m *Manager) schedulePeerSample(active *managed) {
	delay := m.peerSampleInterval
	if next := time.Until(active.nextPeerRead); next > 0 {
		delay = next
	}
	m.peerTimer = time.AfterFunc(delay, func() {
		<-m.gate
		defer m.release()
		if m.closed || m.active != active {
			return
		}
		if !active.peerStateUnknown {
			_ = refreshPeerSample(m.kernel, active, m.peerSampleInterval)
		}
		m.schedulePeerSample(active)
	})
}

func (m *Manager) stopPeerSample() {
	if m.peerTimer != nil {
		m.peerTimer.Stop()
		m.peerTimer = nil
	}
}

// A final best-effort sample preserves activity after the last scheduled
// read. Non-destructive adds or updates do not need a device dump.
func sampleRetiringPeers(kernel peerKernel, active *managed, changes []peers.Retire) {
	if len(changes) == 0 {
		return
	}
	if observed, err := kernel.ObservePeers(active.link); err == nil {
		active.peerLedger.Observe(time.Now(), observed, active.roster.Owner)
	}
}

func retirePeers(active *managed, changes []peers.Retire, changed bool) {
	for _, change := range changes {
		active.peerLedger.Retire(change.Key, change.NextOwner)
	}
	if changed || len(changes) != 0 {
		active.nextPeerRead = time.Time{}
		active.inventory = nil
	}
}

func (m *Manager) DrainPeerTraffic(ctx context.Context, id string, limit uint32) (stats.DrainResult, error) {
	if !validID(id) || limit > stats.MaxDrainSize {
		return stats.DrainResult{}, config.ErrInvalid
	}
	if limit == 0 {
		limit = stats.DefaultDrainSize
	}
	if err := m.admit(ctx); err != nil {
		return stats.DrainResult{}, err
	}
	defer m.release()
	m.touch()
	active, err := m.requireSampledExecution(id)
	if err != nil {
		return stats.DrainResult{}, err
	}
	if err := refreshPeerSample(m.kernel, active, m.peerSampleInterval); err != nil {
		return stats.DrainResult{}, err
	}
	return active.peerLedger.Drain(active.roster.Owner, int(limit)), nil
}
