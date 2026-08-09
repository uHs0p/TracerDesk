package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"tracerdesk/backend/internal/domain"
)

func TestInvestigateHandlerReturnsWalletProfile(t *testing.T) {
	t.Parallel()

	svc := &stubWalletProfileService{
		profile: domain.WalletProfile{
			Address:           "0xabc0000000000000000000000000000000000000",
			Chain:             "eth",
			TotalTransactions: 2,
		},
	}

	handler := NewInvestigateHandler(svc)
	req := httptest.NewRequest(http.MethodPost, "/api/json/investigate", bytes.NewBufferString(`{"address":" 0xAbC0000000000000000000000000000000000000 ","chain":" ETH "}`))
	rec := httptest.NewRecorder()

	handler.HandleInvestigate(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body=%s", rec.Code, rec.Body.String())
	}
	if contentType := rec.Header().Get("Content-Type"); !strings.Contains(contentType, "application/json") {
		t.Fatalf("expected application/json content type, got %s", contentType)
	}
	if svc.chain != "eth" {
		t.Fatalf("expected normalized chain eth, got %s", svc.chain)
	}
	if svc.address != "0xabc0000000000000000000000000000000000000" {
		t.Fatalf("expected normalized address 0xabc0000000000000000000000000000000000000, got %s", svc.address)
	}

	var got domain.WalletProfile
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("expected valid json response, got error %v", err)
	}
	if got.Address != "0xabc0000000000000000000000000000000000000" {
		t.Fatalf("expected address 0xabc0000000000000000000000000000000000000, got %s", got.Address)
	}
}

func TestInvestigateHandlerRejectsInvalidRequests(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		method       string
		body         string
		wantStatus   int
		wantContains string
	}{
		{name: "method not allowed", method: http.MethodGet, body: "", wantStatus: http.StatusMethodNotAllowed, wantContains: "method not allowed"},
		{name: "invalid json", method: http.MethodPost, body: "{", wantStatus: http.StatusBadRequest, wantContains: "failed to decode request body"},
		{name: "missing address", method: http.MethodPost, body: `{"chain":"eth"}`, wantStatus: http.StatusBadRequest, wantContains: "address is required"},
		{name: "invalid address format", method: http.MethodPost, body: `{"address":"abc","chain":"eth"}`, wantStatus: http.StatusBadRequest, wantContains: "invalid address format"},
		{name: "unsupported chain", method: http.MethodPost, body: `{"address":"0xabc0000000000000000000000000000000000000","chain":"btc"}`, wantStatus: http.StatusBadRequest, wantContains: "chain must be eth"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handler := NewInvestigateHandler(&stubWalletProfileService{})
			req := httptest.NewRequest(tt.method, "/api/json/investigate", bytes.NewBufferString(tt.body))
			rec := httptest.NewRecorder()

			handler.HandleInvestigate(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d, body=%s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tt.wantContains) {
				t.Fatalf("expected body to contain %q, got %s", tt.wantContains, rec.Body.String())
			}
		})
	}
}

func TestInvestigateHandlerMapsServiceErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		err          error
		wantStatus   int
		wantContains string
	}{
		{name: "timeout", err: context.DeadlineExceeded, wantStatus: http.StatusGatewayTimeout, wantContains: "investigation timed out"},
		{name: "upstream unavailable", err: errors.New("fetch normal transactions: upstream unavailable"), wantStatus: http.StatusServiceUnavailable, wantContains: "upstream service unavailable"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handler := NewInvestigateHandler(&stubWalletProfileService{err: tt.err})
			req := httptest.NewRequest(http.MethodPost, "/api/json/investigate", bytes.NewBufferString(`{"address":"0xabc0000000000000000000000000000000000000","chain":"eth"}`))
			rec := httptest.NewRecorder()

			handler.HandleInvestigate(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d, body=%s", tt.wantStatus, rec.Code, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tt.wantContains) {
				t.Fatalf("expected body to contain %q, got %s", tt.wantContains, rec.Body.String())
			}
		})
	}
}

type stubWalletProfileService struct {
	profile domain.WalletProfile
	err     error
	chain   string
	address string
}

func (s *stubWalletProfileService) GetWalletProfile(_ context.Context, chain, address string) (domain.WalletProfile, error) {
	s.chain = chain
	s.address = address
	if s.err != nil {
		return domain.WalletProfile{}, s.err
	}
	return s.profile, nil
}

func TestInvestigateHandlerNilServiceReturnsInternalServerError(t *testing.T) {
	t.Parallel()

	handler := NewInvestigateHandler(nil)
	req := httptest.NewRequest(http.MethodPost, "/api/json/investigate", bytes.NewBufferString(`{"address":"0xabc0000000000000000000000000000000000000","chain":"eth"}`))
	rec := httptest.NewRecorder()

	handler.HandleInvestigate(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d, body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "blockchain service not configured") {
		t.Fatalf("expected blockchain service configuration error, got %s", rec.Body.String())
	}
}

func TestInvestigateHandlerTimeoutNetErrorReturnsGatewayTimeout(t *testing.T) {
	t.Parallel()

	handler := NewInvestigateHandler(&stubWalletProfileService{err: timeoutError{}})
	req := httptest.NewRequest(http.MethodPost, "/api/json/investigate", bytes.NewBufferString(`{"address":"0xabc0000000000000000000000000000000000000","chain":"eth"}`))
	rec := httptest.NewRecorder()

	handler.HandleInvestigate(rec, req)

	if rec.Code != http.StatusGatewayTimeout {
		t.Fatalf("expected status 504, got %d, body=%s", rec.Code, rec.Body.String())
	}
}

type timeoutError struct{}

func (timeoutError) Error() string   { return "timeout" }
func (timeoutError) Timeout() bool   { return true }
func (timeoutError) Temporary() bool { return true }

var _ interface{ Timeout() bool } = timeoutError{}
