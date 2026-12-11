package httpapi

import (
	"net/http"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/lifecycle"
)

type roster struct {
	Peers []config.Peer `json:"peers"`
}

func syncPeers(manager *lifecycle.Manager, w http.ResponseWriter, r *http.Request) {
	var req *struct {
		ExecutionID string  `json:"execution_id"`
		Roster      *roster `json:"roster"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req == nil || req.Roster == nil {
		write(w, http.StatusBadRequest, failure{Code: "invalid_config"})
		return
	}
	result, err := manager.SyncPeers(r.Context(), req.ExecutionID, req.Roster.Peers)
	respond(w, result, err)
}
