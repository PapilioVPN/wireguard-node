package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/lifecycle"
	"github.com/PapilioVPN/wireguard-node/internal/peers"
)

func updatePeers(manager *lifecycle.Manager, w http.ResponseWriter, r *http.Request) {
	var req *struct {
		ExecutionID string              `json:"execution_id"`
		Changes     []config.PeerChange `json:"changes"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req == nil {
		write(w, http.StatusBadRequest, failure{Code: "invalid_config"})
		return
	}
	result, err := manager.UpdatePeers(r.Context(), req.ExecutionID, req.Changes)
	respond(w, result, err)
}

func updatePeersChunked(manager *lifecycle.Manager, w http.ResponseWriter, r *http.Request) {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, peers.MaxChunkedSize))
	decoder.DisallowUnknownFields()
	var chunks peers.Chunks
	for {
		var frame peers.Chunk
		err := decoder.Decode(&frame)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			invalidBody(w, err)
			return
		}
		if err := chunks.Add(frame); err != nil {
			respond(w, nil, err)
			return
		}
	}
	id, changes, err := chunks.Finish()
	if err != nil {
		respond(w, nil, err)
		return
	}
	result, err := manager.UpdatePeers(r.Context(), id, changes)
	respond(w, result, err)
}
