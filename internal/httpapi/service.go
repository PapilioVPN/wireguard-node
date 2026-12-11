package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/PapilioVPN/wireguard-node/internal/lifecycle"
)

const maxBody = 4 << 20

func Handler(manager *lifecycle.Manager) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/start", func(w http.ResponseWriter, r *http.Request) {
		var req lifecycle.StartRequest
		if !decode(w, r, &req) {
			return
		}
		s, err := manager.Start(r.Context(), req)
		write(w, s, err)
	})
	mux.HandleFunc("GET /v1/status", func(w http.ResponseWriter, r *http.Request) {
		s, err := manager.Status(r.Context())
		write(w, s, err)
	})
	mux.HandleFunc("POST /v1/stop", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ExecutionID string `json:"execution_id"`
		}
		if decode(w, r, &req) {
			write(w, nil, manager.Stop(r.Context(), req.ExecutionID))
		}
	})
	mux.HandleFunc("POST /v1/config/validate", func(w http.ResponseWriter, r *http.Request) {
		var req lifecycle.StartRequest
		if decode(w, r, &req) {
			write(w, nil, lifecycle.Validate(req))
		}
	})
	return mux
}

func decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody))
	decoder.DisallowUnknownFields()
	err := decoder.Decode(dst)
	if err == nil {
		err = decoder.Decode(new(any))
		if errors.Is(err, io.EOF) {
			return true
		}
	}
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		fail(w, http.StatusRequestEntityTooLarge, "request_too_large")
	} else {
		fail(w, http.StatusBadRequest, "invalid_config")
	}
	return false
}

func write(w http.ResponseWriter, value any, err error) {
	if err != nil {
		code := lifecycle.ErrorCode(err)
		httpStatus := http.StatusServiceUnavailable
		switch code {
		case "invalid_config":
			httpStatus = http.StatusBadRequest
		case "interface_conflict", "stale_execution":
			httpStatus = http.StatusConflict
		case "canceled", "deadline_exceeded":
			httpStatus = http.StatusRequestTimeout
		}
		fail(w, httpStatus, code)
		return
	}
	if value == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

func fail(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(struct {
		Code string `json:"code"`
	}{Code: code})
}
