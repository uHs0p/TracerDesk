package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"regexp"
	"strings"
	"tracerdesk/backend/internal/domain"
)

var ethAddressPattern = regexp.MustCompile(`^0x[0-9a-f]{40}$`)

type walletProfileService interface {
	GetWalletProfile(ctx context.Context, chain, address string) (domain.WalletProfile, error)
}

type InvestigateHandler struct {
	service walletProfileService
}

func NewInvestigateHandler(service walletProfileService) *InvestigateHandler {
	return &InvestigateHandler{service: service}
}

func (h *InvestigateHandler) HandleInvestigate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req domain.InvestigateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "failed to decode request body", http.StatusBadRequest)
		return
	}

	req.Address = strings.ToLower(strings.TrimSpace(req.Address))
	req.Chain = strings.ToLower(strings.TrimSpace(req.Chain))

	if req.Address == "" {
		http.Error(w, "address is required", http.StatusBadRequest)
		return
	}
	if req.Chain != "eth" {
		http.Error(w, "chain must be eth", http.StatusBadRequest)
		return
	}
	if !ethAddressPattern.MatchString(req.Address) {
		http.Error(w, "invalid address format", http.StatusBadRequest)
		return
	}
	if h == nil || h.service == nil {
		http.Error(w, "blockchain service not configured", http.StatusInternalServerError)
		return
	}

	profile, err := h.service.GetWalletProfile(r.Context(), req.Chain, req.Address)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || isTimeoutError(err) {
			http.Error(w, "investigation timed out", http.StatusGatewayTimeout)
			return
		}
		http.Error(w, "upstream service unavailable", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(profile)
}

func isTimeoutError(err error) bool {
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
}
