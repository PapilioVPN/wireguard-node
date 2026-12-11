package grpcapi

import (
	"context"
	"errors"
	"io"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/grpcapi/nodev1"
	"github.com/PapilioVPN/wireguard-node/internal/peers"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func (s service) UpdatePeers(ctx context.Context, req *nodev1.UpdatePeersRequest) (*nodev1.SyncResult, error) {
	input, err := decodeChanges(req.GetChanges())
	if err != nil {
		return nil, rpcError(err)
	}
	out, err := s.manager.UpdatePeers(ctx, req.GetExecutionId(), input)
	if err != nil {
		return nil, rpcError(err)
	}
	return syncResult(out), nil
}

func (s service) UpdatePeersChunked(stream grpc.ClientStreamingServer[nodev1.UpdatePeersChunk, nodev1.SyncResult]) error {
	var using peers.Chunks
	var bytes int
	for {
		req, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		bytes += proto.Size(req)
		if bytes > peers.MaxChunkedSize {
			return status.Error(codes.ResourceExhausted, "request_too_large")
		}
		changes, err := decodeChanges(req.GetChanges())
		if err != nil {
			return rpcError(err)
		}
		if err := using.Add(peers.Chunk{
			ExecutionID: req.GetExecutionId(), Index: req.GetIndex(), Last: req.GetLast(), Changes: changes,
		}); err != nil {
			return rpcError(err)
		}
	}
	id, changes, err := using.Finish()
	if err != nil {
		return rpcError(err)
	}
	out, err := s.manager.UpdatePeers(stream.Context(), id, changes)
	if err != nil {
		return rpcError(err)
	}
	return stream.SendAndClose(syncResult(out))
}

func decodeChanges(input []*nodev1.PeerChange) ([]config.PeerChange, error) {
	if len(input) > config.MaxPeers {
		return nil, config.ErrInvalid
	}
	out := make([]config.PeerChange, 0, len(input))
	for _, change := range input {
		p, err := decodePeer(change.GetPeer())
		if err != nil {
			return nil, err
		}
		out = append(out, config.PeerChange{Peer: p, Remove: change.GetRemove()})
	}
	return out, nil
}
