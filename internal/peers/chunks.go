package peers

import (
	"fmt"

	"github.com/PapilioVPN/wireguard-node/internal/config"
)

const (
	MaxChunks      = 1024
	MaxChunkedSize = 32 << 20
)

type Chunk struct {
	ExecutionID string              `json:"execution_id"`
	Index       uint32              `json:"index"`
	Last        bool                `json:"last"`
	Changes     []config.PeerChange `json:"changes"`
}

// Chunks assembles one bounded request. It cannot change a managed execution.
type Chunks struct {
	id      string
	parts   map[uint32][]config.PeerChange
	count   int
	last    uint32
	hasLast bool
}

func (c *Chunks) Add(frame Chunk) error {
	if c.hasLast || frame.Index >= MaxChunks || frame.ExecutionID == "" ||
		(c.id != "" && c.id != frame.ExecutionID) {
		return invalidChunk("sequence or execution")
	}
	if len(frame.Changes) > config.MaxPeers-c.count {
		return invalidChunk("change count")
	}
	if c.parts == nil {
		c.parts = make(map[uint32][]config.PeerChange)
		c.id = frame.ExecutionID
	}
	if _, exists := c.parts[frame.Index]; exists {
		return invalidChunk("duplicate index")
	}
	c.parts[frame.Index] = frame.Changes
	c.count += len(frame.Changes)
	if frame.Last {
		c.last, c.hasLast = frame.Index, true
	}
	return nil
}

func (c *Chunks) Finish() (string, []config.PeerChange, error) {
	if !c.hasLast || c.count == 0 || uint32(len(c.parts)) != c.last+1 {
		return "", nil, invalidChunk("incomplete or empty sequence")
	}
	var out []config.PeerChange
	if c.last > 0 {
		out = make([]config.PeerChange, 0, c.count)
	}
	for i := uint32(0); i <= c.last; i++ {
		part, exists := c.parts[i]
		if !exists {
			return "", nil, invalidChunk("missing index")
		}
		if c.last == 0 {
			return c.id, part, nil
		}
		out = append(out, part...)
	}
	return c.id, out, nil
}

func invalidChunk(reason string) error {
	return fmt.Errorf("%w: peer chunk %s", config.ErrInvalid, reason)
}
