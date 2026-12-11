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
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20))
		d.DisallowUnknownFields()
		err := d.Decode(&req)
		if err == nil {
			if more := d.Decode(new(json.RawMessage)); more != io.EOF || req == nil {
				err = config.ErrInvalid
				var limit *http.MaxBytesError
				if errors.As(more, &limit) {
					err = more
				}
			}
		}
		if err != nil {
			var limit *http.MaxBytesError
			if errors.As(err, &limit) {
				write(w, http.StatusRequestEntityTooLarge, failure{Code: "request_too_large"})
			} else {
				write(w, http.StatusBadRequest, failure{Code: "invalid_config"})
			}
			return
		}
		out, err := manager.Start(r.Context(), *req)
		respond(w, out, err)
	})
	h.HandleFunc("GET /v1/info", func(w http.ResponseWriter, r *http.Request) {
		out, err := manager.Info(r.Context())
		respond(w, out, err)
	})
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
	case "interface_occupied":
		status = http.StatusConflict
	case "canceled", "deadline_exceeded":
		status = http.StatusRequestTimeout
	}
	write(w, status, failure{Code: code})
}

func write(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
