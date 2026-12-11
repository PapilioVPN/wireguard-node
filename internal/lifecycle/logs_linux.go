package lifecycle

import (
	"context"
	"fmt"
	"time"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/logstream"
)

// OpenLogs follows the requested generation, not whichever link happens to
// be running later. A reader never holds admission while waiting for a line.
func (m *Manager) OpenLogs(ctx context.Context, id string) (*logstream.Cursor, error) {
	if !validID(id) {
		return nil, config.ErrInvalid
	}
	if err := m.admit(ctx); err != nil {
		return nil, err
	}
	defer m.release()
	if m.active == nil {
		return nil, ErrLinkUnavailable
	}
	if m.active.link.ID != id {
		return nil, ErrStale
	}
	m.touch()
	return m.active.logs.Subscribe(), nil
}

func (a *managed) log(level, detail string) { a.logs.Publish(logLine(level, detail)) }

func (a *managed) finishLog(level, detail string) { a.logs.Finish(logLine(level, detail)) }

func (a *managed) logPeerChanges(out SyncResult) {
	if out.Added+out.Updated+out.Removed != 0 {
		a.log("Info", fmt.Sprintf("peer roster changed (added=%d updated=%d removed=%d)", out.Added, out.Updated, out.Removed))
	}
}

// Detail contains only Node event text and explicitly selected safe fields.
// Native error strings and raw configurations are not included.
func logLine(level, detail string) string {
	return time.Now().UTC().Format("2006/01/02 15:04:05") + " [" + level + "] " + detail
}
