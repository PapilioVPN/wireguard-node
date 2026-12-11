package lifecycle

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/PapilioVPN/wireguard-node/internal/config"
)

func TestWaitingStartCanBeCanceledBeforeAdmission(t *testing.T) {
	// An empty gate represents earlier work holding admission. With no
	// kernel handle, touching native state would fail the test.
	manager := &Manager{gate: make(chan struct{}, 1)}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Millisecond)
	defer cancel()
	if _, err := manager.Start(ctx, config.StartRequest{}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("queued Start returned %v", err)
	}
	if len(manager.gate) != 0 || manager.active != nil {
		t.Fatal("canceled caller changed admission or execution state")
	}
}
