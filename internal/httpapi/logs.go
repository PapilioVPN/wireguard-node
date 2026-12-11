package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/PapilioVPN/wireguard-node/internal/lifecycle"
	"github.com/PapilioVPN/wireguard-node/internal/logstream"
)

func streamLogs(manager *lifecycle.Manager, w http.ResponseWriter, r *http.Request) {
	logs, err := manager.OpenLogs(r.Context(), r.URL.Query().Get("execution_id"))
	if err != nil {
		respond(w, nil, err)
		return
	}
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Cache-Control", "no-cache")
	controller := http.NewResponseController(w)
	encoder := json.NewEncoder(w)
	flush := func(frame any) bool {
		if controller.SetWriteDeadline(time.Now().Add(5*time.Second)) != nil {
			return false
		}
		return (frame == nil || encoder.Encode(frame) == nil) && controller.Flush() == nil &&
			controller.SetWriteDeadline(time.Time{}) == nil
	}
	if !flush(nil) {
		return
	}
	for {
		record, err := logs.Next(r.Context())
		switch {
		case errors.Is(err, io.EOF):
			flush(struct {
				End bool `json:"end"`
			}{End: true})
			return
		case errors.Is(err, logstream.ErrLag):
			flush(failure{Code: "log_lag"})
			return
		case err != nil || !flush(record):
			return
		}
	}
}
