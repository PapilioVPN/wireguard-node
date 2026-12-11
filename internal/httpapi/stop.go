package httpapi

import (
	"net/http"

	"github.com/PapilioVPN/wireguard-node/internal/lifecycle"
)

func stop(manager *lifecycle.Manager, w http.ResponseWriter, r *http.Request) {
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
	if err := manager.Stop(r.Context(), req.ExecutionID); err != nil {
		respond(w, nil, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
