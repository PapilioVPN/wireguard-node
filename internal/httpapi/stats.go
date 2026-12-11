package httpapi

import (
	"net/http"

	"github.com/PapilioVPN/wireguard-node/internal/lifecycle"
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
