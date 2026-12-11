package peers

import (
	"slices"
	"testing"

	"github.com/PapilioVPN/wireguard-node/internal/config"
)

func TestChunksValidation(t *testing.T) {
	frame := func(i uint32, last bool, id string) Chunk {
		return Chunk{ExecutionID: "generation", Index: i, Last: last,
			Changes: []config.PeerChange{{Peer: config.Peer{ID: id}, Remove: true}}}
	}
	var good Chunks
	for _, part := range []Chunk{frame(1, false, "b"), frame(0, false, "a"), frame(2, true, "c")} {
		if err := good.Add(part); err != nil {
			t.Fatal(err)
		}
	}
	id, assembled, err := good.Finish()
	var ids []string
	for _, p := range assembled {
		ids = append(ids, p.ID)
	}
	if err != nil || id != "generation" || !slices.Equal(ids, []string{"a", "b", "c"}) {
		t.Fatalf("reordered parts: %q %+v %v", id, ids, err)
	}
	foreign := frame(1, true, "b")
	foreign.ExecutionID = "another"
	for name, frames := range map[string][]Chunk{
		"gap":             {frame(0, false, "a"), frame(2, true, "c")},
		"missing final":   {frame(0, false, "a")},
		"duplicate index": {frame(0, false, "a"), frame(0, true, "a")},
		"trailing frame":  {frame(0, true, "a"), frame(1, false, "b")},
		"mixed execution": {frame(0, false, "a"), foreign},
		"out-of-range":    {frame(MaxChunks, true, "a")},
		"empty":           {{ExecutionID: "generation", Last: true}},
	} {
		t.Run(name, func(t *testing.T) {
			var bad Chunks
			for _, part := range frames {
				if err := bad.Add(part); err != nil {
					return
				}
			}
			if _, _, err := bad.Finish(); err == nil {
				t.Fatal("accepted invalid sequence")
			}
		})
	}
}
