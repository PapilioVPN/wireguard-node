package lifecycle

import (
	"context"
	"errors"
)

func ErrorCode(err error) string {
	switch {
	case errors.Is(err, ErrRollback):
		return "rollback_failed"
	case errors.Is(err, ErrConflict):
		return "interface_conflict"
	case errors.Is(err, ErrInvalidConfig):
		return "invalid_config"
	case errors.Is(err, ErrStale):
		return "stale_execution"
	case errors.Is(err, ErrClosed):
		return "node_closed"
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline_exceeded"
	default:
		return "native_error"
	}
}
