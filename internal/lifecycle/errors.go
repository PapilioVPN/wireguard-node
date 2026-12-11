package lifecycle

import (
	"context"
	"errors"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/execution"
	"github.com/PapilioVPN/wireguard-node/internal/probe"
	"github.com/PapilioVPN/wireguard-node/internal/routing"
	"github.com/PapilioVPN/wireguard-node/internal/stats"
)

func ErrorCode(err error) string {
	switch {
	case errors.Is(err, probe.ErrDisabled):
		return "egress_probe_disabled"
	case errors.Is(err, probe.ErrBusy):
		return "egress_probe_busy"
	case errors.Is(err, config.ErrInvalid):
		return "invalid_config"
	case errors.Is(err, ErrRecovery):
		return "recovery_failed"
	case errors.Is(err, routing.ErrConflict):
		return "routing_conflict"
	case errors.Is(err, routing.ErrForwarding):
		return "ipv4_forwarding_disabled"
	case errors.Is(err, routing.ErrApply):
		return "routing_failed"
	case errors.Is(err, execution.ErrOccupied):
		return "interface_occupied"
	case errors.Is(err, ErrSyncRecovery):
		return "peer_state_unknown"
	case errors.Is(err, ErrSync):
		return "peer_sync_failed"
	case errors.Is(err, stats.ErrDrainRequired):
		return "peer_traffic_drain_required"
	case errors.Is(err, ErrPeerStats):
		return "peer_sample_failed"
	case errors.Is(err, ErrLinkUnavailable):
		return "interface_not_started"
	case errors.Is(err, ErrStop):
		return "stop_failed"
	case errors.Is(err, ErrStale):
		return "stale_execution"
	case errors.Is(err, ErrClosed):
		return "node_closed"
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline_exceeded"
	case errors.Is(err, ErrApply):
		return "start_failed"
	default:
		return "native_error"
	}
}
