package router

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewRegistersInvestigateJSONRoute(t *testing.T) {
	t.Parallel()

	mux := New("http://ml-service", time.Second, nil)
	req := httptest.NewRequest(http.MethodPost, "/api/json/investigate", strings.NewReader("{"))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 from investigate handler, got %d, body=%s", rec.Code, rec.Body.String())
	}
}
