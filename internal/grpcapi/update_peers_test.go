package grpcapi

import (
	"context"
	"io"
	"testing"

	"github.com/PapilioVPN/wireguard-node/internal/grpcapi/nodev1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// The service intentionally has no manager. Incomplete streams must never
// reach native admission, even after receiving valid changes.
func TestUpdateChunkedDoesNotApplyAnIncompleteStream(t *testing.T) {
	id := "11111111111111111111111111111111"
	part := &nodev1.UpdatePeersChunk{ExecutionId: id, Changes: []*nodev1.PeerChange{
		{Peer: &nodev1.Peer{Id: "a"}, Remove: true},
	}}
	for _, tt := range []struct {
		name     string
		messages []*nodev1.UpdatePeersChunk
		end      error
		want     codes.Code
	}{
		{"missing-final", []*nodev1.UpdatePeersChunk{part}, io.EOF, codes.InvalidArgument},
		{"canceled-after-body", []*nodev1.UpdatePeersChunk{{ExecutionId: id, Last: true, Changes: part.Changes}},
			status.Error(codes.Canceled, "caller disconnected"), codes.Canceled},
	} {
		t.Run(tt.name, func(t *testing.T) {
			fake := &partialStream{ctx: t.Context(), messages: tt.messages, end: tt.end}
			if err := (service{}).UpdatePeersChunked(fake); status.Code(err) != tt.want {
				t.Fatalf("got %v, want %s", err, tt.want)
			}
		})
	}
}

type partialStream struct {
	grpc.ClientStreamingServer[nodev1.UpdatePeersChunk, nodev1.SyncResult]
	ctx      context.Context
	messages []*nodev1.UpdatePeersChunk
	end      error
}

func (s *partialStream) Context() context.Context { return s.ctx }

func (s *partialStream) Recv() (*nodev1.UpdatePeersChunk, error) {
	if len(s.messages) == 0 {
		return nil, s.end
	}
	out := s.messages[0]
	s.messages = s.messages[1:]
	return out, nil
}
