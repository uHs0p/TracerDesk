package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"
	"tracerdesk/backend/internal/domain"
	"tracerdesk/backend/internal/ml"
)

func InvestigateLite(w http.ResponseWriter, r *http.Request, mlURL string, timeout time.Duration) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if mlURL == "" {
		http.Error(w, "ML_SERVICE_URL not set", http.StatusInternalServerError)
		return
	}

	var req domain.InvestigateLiteRequest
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
	if req.Chain != "eth" && req.Chain != "btc" {
		http.Error(w, "chain must be one of: eth, btc", http.StatusBadRequest)
		return
	}
	if req.Features == nil {
		http.Error(w, "features are required", http.StatusBadRequest)
		return
	}

	classifyPayload := map[string]any{
		"address":  req.Address,
		"chain":    req.Chain,
		"features": req.Features,
	}
	body, err := json.Marshal(classifyPayload)
	if err != nil {
		http.Error(w, "failed to marshal classify payload", http.StatusInternalServerError)
		return
	}

	statusCode, respBody, err := ml.Classify(mlURL, timeout, body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	if statusCode != http.StatusOK {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		_, _ = w.Write(respBody)
		return
	}

	var mlResult map[string]any
	if err := json.Unmarshal(respBody, &mlResult); err != nil {
		http.Error(w, "failed to decode classify body", http.StatusInternalServerError)
		return
	}

	output := domain.InvestigateLiteResponse{
		MLResult:       mlResult,
		InvestigatedAt: time.Now().UTC().Format(time.RFC3339),
	}

	output.Wallet.Address = req.Address
	output.Wallet.Chain = req.Chain

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(output)
}
