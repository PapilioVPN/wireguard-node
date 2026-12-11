package lifecycle

import (
	"context"
	"errors"
	"time"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/execution"
	"github.com/PapilioVPN/wireguard-node/internal/peers"
	"golang.zx2c4.com/wireguard/wgctrl/wgtypes"
)

var (
	ErrLinkUnavailable = errors.New("interface_not_started")
	ErrSync            = errors.New("peer_sync_failed")
	ErrSyncRecovery    = errors.New("peer_state_unknown")
)

type SyncResult struct {
	Added         uint32   `json:"added"`
	Updated       uint32   `json:"updated"`
	Removed       uint32   `json:"removed"`
	ExcludedPeers []string `json:"excluded_peers,omitempty"`
}

func (m *Manager) SyncPeers(ctx context.Context, id string, input []config.Peer) (SyncResult, error) {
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
	desired, err := config.PreparePeers(active.config, input)
	if err != nil {
		return SyncResult{}, err
	}
	return applyRoster(m.kernel, active, desired)
}

// A returned apply error can follow a partly acknowledged multipart write.
// Isolate the native boundary so recovery can be checked with a faulting fixture.
type peerKernel interface {
	ApplyPeers(execution.Link, []wgtypes.PeerConfig) error
	ObservePeers(execution.Link) ([]wgtypes.Peer, error)
}

func applyRoster(kernel peerKernel, active *managed, desired config.PeerSet) (SyncResult, error) {
	plan := peers.Sync(active.roster.Snapshot(), desired.Peers, active.config.PresharedKey)
	retire := plan.Retire
	if active.peerStateUnknown {
		observed, err := kernel.ObservePeers(active.link)
		if err != nil {
			return SyncResult{}, errors.Join(ErrSyncRecovery, err)
		}
		active.peerLedger.Observe(time.Now(), observed, active.roster.Owner)
		active.peerLedger.MarkAbsent(observed)
		plan = peers.FromKernel(observed, desired.Peers, active.config.PresharedKey)
	} else {
		sampleRetiringPeers(kernel, active, retire)
	}
	if err := writePeers(kernel, active, plan); err != nil {
		return SyncResult{}, err
	}
	retirePeers(active, retire, len(plan.Writes) != 0)
	active.roster = peers.NewRoster(desired.Peers)
	active.peerStateUnknown = false
	out := syncResult(plan, desired.Excluded)
	active.logPeerChanges(out)
	return out, nil
}

func writePeers(kernel peerKernel, active *managed, plan peers.Plan) error {
	if err := kernel.ApplyPeers(active.link, plan.Writes); err != nil {
		if errors.Is(err, execution.ErrLinkMissing) {
			active.log("Warning", "WireGuard interface unavailable for peer update")
			return ErrLinkUnavailable
		}
		if restoreErr := restorePeers(kernel, active); restoreErr != nil {
			active.peerStateUnknown = true
			active.log("Error", "peer update failed and the native roster could not be restored")
			return errors.Join(ErrSyncRecovery, err, restoreErr)
		}
		active.log("Warning", "peer update failed; the prior roster was restored")
		return errors.Join(ErrSync, err)
	}
	return nil
}

func syncResult(plan peers.Plan, excluded []string) SyncResult {
	return SyncResult{Added: plan.Added, Updated: plan.Updated, Removed: plan.Removed, ExcludedPeers: excluded}
}

func restorePeers(kernel peerKernel, active *managed) error {
	observed, err := kernel.ObservePeers(active.link)
	if err != nil {
		return err
	}
	active.peerLedger.Observe(time.Now(), observed, active.roster.Owner)
	active.peerLedger.MarkAbsent(observed)
	plan := peers.FromKernel(observed, active.roster.Snapshot(), active.config.PresharedKey)
	if err := kernel.ApplyPeers(active.link, plan.Writes); err != nil {
		return err
	}
	active.peerStateUnknown = false
	active.nextPeerRead = time.Time{}
	active.inventory = nil
	return nil
}
