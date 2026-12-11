package httpapi

import (
	"net/http"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/lifecycle"
)

func validateConfig(w http.ResponseWriter, r *http.Request) {
	var req *config.StartRequest
	if !decode(w, r, &req) {
		return
	}
	if req == nil {
		respond(w, nil, config.ErrInvalid)
		return
	}
	out, err := config.Validate(*req)
	respond(w, out, err)
}

func inspectInterface(manager *lifecycle.Manager, w http.ResponseWriter, r *http.Request) {
	var req *struct {
		ExecutionID string `json:"execution_id"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req == nil {
		respond(w, nil, config.ErrInvalid)
		return
	}
	out, err := manager.InspectInterface(r.Context(), req.ExecutionID)
	respond(w, out, err)
}

func listPeers(manager *lifecycle.Manager, w http.ResponseWriter, r *http.Request) {
	var req *struct {
		ExecutionID string `json:"execution_id"`
		After       string `json:"after"`
		Limit       uint32 `json:"limit"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req == nil {
		respond(w, nil, config.ErrInvalid)
		return
	}
	out, err := manager.ListPeers(r.Context(), req.ExecutionID, req.After, req.Limit)
	respond(w, out, err)
}
