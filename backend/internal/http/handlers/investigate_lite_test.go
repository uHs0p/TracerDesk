package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestInvestigateLite_NormalizesChainAndReturns200(t *testing.T) {
	mlServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/classify" || r.Method != http.MethodPost {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"risk_score":0.31,"classification":"UNCERTAIN","top_features":{"a":1}}`))
	}))
	defer mlServer.Close()

	payload := map[string]any{
		"address": "0xabc",
		"chain":   "ETH ",
		"features": map[string]any{
			"total_volume_usd":      100000,
			"tx_frequency_per_day":  30,
			"unique_counterparties": 40,
			"sanctions_match":       false,
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/investigate-lite", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	InvestigateLite(rec, req, mlServer.URL, time.Second)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body=%s", rec.Code, rec.Body.String())
	}

	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	wallet, ok := got["wallet"].(map[string]any)
	if !ok {
		t.Fatalf("wallet missing or invalid type")
	}
	if wallet["chain"] != "eth" {
		t.Fatalf("expected normalized chain 'eth', got %v", wallet["chain"])
	}
	if got["investigated_at"] == "" {
		t.Fatalf("investigated_at should not be empty")
	}
}

func TestInvestigateLite_MissingFeaturesReturns400(t *testing.T) {
	payload := map[string]any{
		"address": "0xabc",
		"chain":   "eth",
	}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/investigate-lite", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	InvestigateLite(rec, req, "http://example-ml", time.Second)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d, body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "features are required") {
		t.Fatalf("expected error message to contain 'features are required', got %s", rec.Body.String())
	}
}

func TestClassify_ErrorPaths(t *testing.T) {
	tests := []struct {
		name         string
		mlURL        string
		wantStatus   int
		wantContains string
	}{
		{name: "missing ml url", mlURL: "", wantStatus: http.StatusInternalServerError, wantContains: "ML_SERVICE_URL not set"},
		{name: "upstream failure", mlURL: "http://[::1", wantStatus: http.StatusBadGateway, wantContains: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/classify", bytes.NewBufferString(`{"a":1}`))
			rec := httptest.NewRecorder()

			Classify(rec, req, tt.mlURL, 200*time.Millisecond)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d, body=%s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.wantContains != "" && !strings.Contains(rec.Body.String(), tt.wantContains) {
				t.Fatalf("expected body to contain %q, got %s", tt.wantContains, rec.Body.String())
			}
		})
	}
}

func TestMLHealth_ErrorPaths(t *testing.T) {
	tests := []struct {
		name         string
		mlURL        string
		wantStatus   int
		wantContains string
	}{
		{name: "missing ml url", mlURL: "", wantStatus: http.StatusInternalServerError, wantContains: "ML_SERVICE_URL not set"},
		{name: "upstream failure", mlURL: "http://[::1", wantStatus: http.StatusBadGateway, wantContains: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/ml-health", nil)
			rec := httptest.NewRecorder()

			MLHealth(rec, req, tt.mlURL, 200*time.Millisecond)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d, body=%s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if tt.wantContains != "" && !strings.Contains(rec.Body.String(), tt.wantContains) {
				t.Fatalf("expected body to contain %q, got %s", tt.wantContains, rec.Body.String())
			}
		})
	}
}
