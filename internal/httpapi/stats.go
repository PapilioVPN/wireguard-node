package httpapi

import (
	"net/http"

	"github.com/PapilioVPN/wireguard-node/internal/lifecycle"
	"github.com/PapilioVPN/wireguard-node/internal/stats"
)

func interfaceTraffic(manager *lifecycle.Manager, w http.ResponseWriter, r *http.Request) {
	var req *struct {
		ExecutionID string `json:"execution_id"`
		Reset       bool   `json:"reset"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req == nil {
		write(w, http.StatusBadRequest, failure{Code: "invalid_config"})
		return
	}
	result, err := manager.InterfaceTraffic(r.Context(), req.ExecutionID, req.Reset)
	respond(w, result, err)
}

func peerTraffic(manager *lifecycle.Manager, w http.ResponseWriter, r *http.Request) {
	var req *struct {
		ExecutionID string `json:"execution_id"`
		PeerID      string `json:"peer_id"`
		Reset       bool   `json:"reset"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req == nil {
		write(w, http.StatusBadRequest, failure{Code: "invalid_config"})
		return
	}
	rows, err := manager.PeerTraffic(r.Context(), req.ExecutionID, req.PeerID, req.Reset)
	respond(w, struct {
		Rows []stats.PeerUsage `json:"rows"`
	}{Rows: rows}, err)
}

func peerActivity(manager *lifecycle.Manager, w http.ResponseWriter, r *http.Request) {
	var req *struct {
		ExecutionID string `json:"execution_id"`
		PeerID      string `json:"peer_id"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req == nil {
		write(w, http.StatusBadRequest, failure{Code: "invalid_config"})
		return
	}
	result, err := manager.PeerActivity(r.Context(), req.ExecutionID, req.PeerID)
	respond(w, result, err)
}

func runtimeStats(manager *lifecycle.Manager, w http.ResponseWriter, r *http.Request) {
	var req *struct {
		ExecutionID string `json:"execution_id"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req == nil {
		write(w, http.StatusBadRequest, failure{Code: "invalid_config"})
		return
	}
	result, err := manager.RuntimeStats(r.Context(), req.ExecutionID)
	respond(w, result, err)
}

func drainPeerTraffic(manager *lifecycle.Manager, w http.ResponseWriter, r *http.Request) {
	var req *struct {
		ExecutionID string `json:"execution_id"`
		Limit       uint32 `json:"limit"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req == nil {
		write(w, http.StatusBadRequest, failure{Code: "invalid_config"})
		return
	}
	out, err := manager.DrainPeerTraffic(r.Context(), req.ExecutionID, req.Limit)
	respond(w, out, err)
}
