package lifecycle

import (
	"context"

	"github.com/PapilioVPN/wireguard-node/internal/config"
)

func (m *Manager) UpdatePeers(ctx context.Context, id string, changes []config.PeerChange) (SyncResult, error) {
	if !validID(id) {
		return SyncResult{}, config.ErrInvalid
	}
	if err := m.admit(ctx); err != nil {
		return SyncResult{}, err
	}
	defer m.release()
	m.touch()
	defer m.touch()
	active := m.active
	if active == nil {
		return SyncResult{}, ErrLinkUnavailable
	}
	if active.link.ID != id {
		return SyncResult{}, ErrStale
	}
	if active.peerStateUnknown {
		return SyncResult{}, ErrSyncRecovery
	}
	plan, err := active.roster.PlanPatch(active.config, changes)
	if err != nil {
		return SyncResult{}, err
	}
	sampleRetiringPeers(m.kernel, active, plan.Retire)
	if err := writePeers(m.kernel, active, plan.Plan); err != nil {
		return SyncResult{}, err
	}
	retirePeers(active, plan.Retire, len(plan.Writes) != 0)
	active.roster.Commit(plan)
	out := syncResult(plan.Plan, plan.Excluded)
	active.logPeerChanges(out)
	return out, nil
}
