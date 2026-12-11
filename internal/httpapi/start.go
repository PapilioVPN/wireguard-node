package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/PapilioVPN/wireguard-node/internal/config"
	"github.com/PapilioVPN/wireguard-node/internal/lifecycle"
)

func Handler(manager *lifecycle.Manager) http.Handler {
	h := http.NewServeMux()
	h.HandleFunc("POST /v1/start", func(w http.ResponseWriter, r *http.Request) {
		var req *config.StartRequest
		if !decode(w, r, &req) {
			return
		}
		if req == nil {
			write(w, http.StatusBadRequest, failure{Code: "invalid_config"})
			return
		}
		out, err := manager.Start(r.Context(), *req)
		respond(w, out, err)
	})
	h.HandleFunc("GET /v1/info", func(w http.ResponseWriter, r *http.Request) {
		out, err := manager.Info(r.Context())
		respond(w, out, err)
	})
	h.HandleFunc("POST /v1/stop", func(w http.ResponseWriter, r *http.Request) { stop(manager, w, r) })
	h.HandleFunc("POST /v1/peers/sync", func(w http.ResponseWriter, r *http.Request) { syncPeers(manager, w, r) })
	h.HandleFunc("POST /v1/peers/update", func(w http.ResponseWriter, r *http.Request) { updatePeers(manager, w, r) })
	h.HandleFunc("POST /v1/peers/update/chunks", func(w http.ResponseWriter, r *http.Request) { updatePeersChunked(manager, w, r) })
	h.HandleFunc("POST /v1/stats/interface", func(w http.ResponseWriter, r *http.Request) { interfaceTraffic(manager, w, r) })
	h.HandleFunc("POST /v1/stats/peers", func(w http.ResponseWriter, r *http.Request) { peerTraffic(manager, w, r) })
	h.HandleFunc("POST /v1/stats/peers/drain", func(w http.ResponseWriter, r *http.Request) { drainPeerTraffic(manager, w, r) })
	h.HandleFunc("POST /v1/stats/peers/activity", func(w http.ResponseWriter, r *http.Request) { peerActivity(manager, w, r) })
	h.HandleFunc("POST /v1/stats/runtime", func(w http.ResponseWriter, r *http.Request) { runtimeStats(manager, w, r) })
	h.HandleFunc("GET /v1/logs", func(w http.ResponseWriter, r *http.Request) { streamLogs(manager, w, r) })
	h.HandleFunc("POST /v1/egress/probe", func(w http.ResponseWriter, r *http.Request) { probeEgress(manager, w, r) })
	h.HandleFunc("POST /v1/validate", validateConfig)
	h.HandleFunc("POST /v1/interface/inspect", func(w http.ResponseWriter, r *http.Request) { inspectInterface(manager, w, r) })
	h.HandleFunc("POST /v1/peers/list", func(w http.ResponseWriter, r *http.Request) { listPeers(manager, w, r) })
	return h
}

type failure struct {
	Code string `json:"code"`
}

func respond(w http.ResponseWriter, result any, err error) {
	if err == nil {
		write(w, http.StatusOK, result)
		return
	}
	code := lifecycle.ErrorCode(err)
	status := http.StatusServiceUnavailable
	switch code {
	case "invalid_config":
		status = http.StatusBadRequest
	case "interface_occupied", "stale_execution", "routing_conflict", "ipv4_forwarding_disabled", "peer_traffic_drain_required":
		status = http.StatusConflict
	case "egress_probe_busy":
		status = http.StatusTooManyRequests
	case "canceled", "deadline_exceeded":
		status = http.StatusRequestTimeout
	}
	write(w, status, failure{Code: code})
}

func decode(w http.ResponseWriter, r *http.Request, target any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20))
	d.DisallowUnknownFields()
	err := d.Decode(target)
	if err == nil {
		err = d.Decode(new(json.RawMessage))
		if errors.Is(err, io.EOF) {
			return true
		}
	}
	invalidBody(w, err)
	return false
}

func invalidBody(w http.ResponseWriter, err error) {
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		write(w, http.StatusRequestEntityTooLarge, failure{Code: "request_too_large"})
	} else {
		write(w, http.StatusBadRequest, failure{Code: "invalid_config"})
	}
}

func write(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
