package logstream

import (
	"context"
	"errors"
	"io"
	"sync"
	"testing"
	"time"
)

func TestTailIsBoundedAndLagIsExplicit(t *testing.T) {
	var b Buffer
	slow := b.Subscribe()
	fast := b.Subscribe()
	for i := 1; i <= capacity+1; i++ {
		b.Publish("line")
		record, err := fast.Next(t.Context())
		if err != nil || record.Sequence != uint64(i) || record.Detail != "line" {
			t.Fatalf("record %d: %+v, %v", i, record, err)
		}
	}
	if _, err := slow.Next(t.Context()); !errors.Is(err, ErrLag) {
		t.Fatalf("stalled reader must see a gap, got %v", err)
	}
	tail := b.Subscribe()
	if out, err := tail.Next(t.Context()); err != nil || out.Sequence != 2 {
		t.Fatalf("first retained record: %+v, %v", out, err)
	}
	b.Finish("stopped")
	b.Publish("wrong execution")
	b.Finish("finished twice")
	if out, err := fast.Next(t.Context()); err != nil || out != (Record{Sequence: capacity + 2, Detail: "stopped"}) {
		t.Fatalf("terminal record: %+v, %v", out, err)
	}
	if _, err := fast.Next(t.Context()); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}

func TestLiveReadersAndCancellation(t *testing.T) {
	var b Buffer
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	idle := b.Subscribe()
	canceled, stop := context.WithCancel(ctx)
	var readers sync.WaitGroup
	for range 8 {
		cursor := b.Subscribe()
		readers.Go(func() {
			line, err := cursor.Next(ctx)
			if err != nil || line.Detail != "live" {
				t.Errorf("live read: %+v, %v", line, err)
			}
			line, err = cursor.Next(ctx)
			if err != nil || line.Detail != "done" {
				t.Errorf("final read: %+v, %v", line, err)
			}
			if _, err := cursor.Next(ctx); !errors.Is(err, io.EOF) {
				t.Errorf("expected EOF, got %v", err)
			}
		})
	}
	stop()
	if _, err := idle.Next(canceled); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled reader: %v", err)
	}
	b.Publish("live")
	b.Finish("done")
	readers.Wait()
}
