// Package logstream retains one ordered, bounded log for an execution.
package logstream

import (
	"context"
	"errors"
	"io"
	"sync"
)

const capacity = 10_000

var ErrLag = errors.New("log reader fell behind")

type Record struct {
	Sequence uint64 `json:"sequence"`
	Detail   string `json:"detail"`
}

// Buffer's zero value is ready to use. It retains only the recent tail,
// independently of how many clients follow it.
type Buffer struct {
	mu      sync.Mutex
	lines   [capacity]string
	next    uint64
	changed chan struct{}
	closed  bool
}

func (b *Buffer) Publish(detail string) { b.write(detail, false) }

// Finish appends the terminal record and closes the buffer in one step.
func (b *Buffer) Finish(detail string) { b.write(detail, true) }

func (b *Buffer) write(detail string, finish bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	b.lines[b.next%capacity] = detail
	b.next++
	b.closed = finish
	if b.changed != nil {
		close(b.changed)
		b.changed = nil
	}
}

// Cursor reads independently without retaining or copying the log tail.
// A cursor is used by only one reader.
type Cursor struct {
	buffer *Buffer
	next   uint64
}

func (b *Buffer) Subscribe() *Cursor {
	b.mu.Lock()
	defer b.mu.Unlock()
	var first uint64
	if b.next > capacity {
		first = b.next - capacity
	}
	return &Cursor{buffer: b, next: first}
}

func (c *Cursor) Next(ctx context.Context) (Record, error) {
	b := c.buffer
	for {
		if err := ctx.Err(); err != nil {
			return Record{}, err
		}
		b.mu.Lock()
		switch {
		case b.next-c.next > capacity:
			b.mu.Unlock()
			return Record{}, ErrLag
		case c.next < b.next:
			r := Record{Sequence: c.next + 1, Detail: b.lines[c.next%capacity]}
			c.next++
			b.mu.Unlock()
			return r, nil
		case b.closed:
			b.mu.Unlock()
			return Record{}, io.EOF
		}
		if b.changed == nil {
			b.changed = make(chan struct{})
		}
		changed := b.changed
		b.mu.Unlock()
		select {
		case <-ctx.Done():
			return Record{}, ctx.Err()
		case <-changed:
		}
	}
}
