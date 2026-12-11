package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSyncRequiresExplicitRoster(t *testing.T) {
	h := Handler(nil)
	for _, body := range []string{
		`{"execution_id":"11111111111111111111111111111111"}`,
		`{"execution_id":"11111111111111111111111111111111","roster":null}`,
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/v1/peers/sync", strings.NewReader(body)))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("omitted roster = %d, want rejected; body=%q", w.Code, w.Body.String())
		}
	}
}
