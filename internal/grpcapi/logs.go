package grpcapi

import (
	"errors"
	"io"

	"github.com/PapilioVPN/wireguard-node/internal/grpcapi/nodev1"
	"github.com/PapilioVPN/wireguard-node/internal/logstream"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func (s service) OpenLogs(req *nodev1.LogRequest, stream grpc.ServerStreamingServer[nodev1.LogRecord]) error {
	logs, err := s.manager.OpenLogs(stream.Context(), req.GetExecutionId())
	if err != nil {
		return rpcError(err)
	}
	if err := stream.SendHeader(metadata.Pairs("wireguard-node-logs", "1")); err != nil {
		return err
	}
	for {
		line, err := logs.Next(stream.Context())
		switch {
		case errors.Is(err, io.EOF):
			return nil
		case errors.Is(err, logstream.ErrLag):
			return status.Error(codes.ResourceExhausted, "log_lag")
		case err != nil:
			return rpcError(err)
		}
		if err := stream.Send(&nodev1.LogRecord{Sequence: line.Sequence, Detail: line.Detail}); err != nil {
			return err
		}
	}
}
