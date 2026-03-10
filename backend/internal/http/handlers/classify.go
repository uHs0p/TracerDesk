package handlers

import (
	"io"
	"net/http"
	"time"
	"tracerdesk/backend/internal/ml"
)

func Classify(w http.ResponseWriter, r *http.Request, mlURL string, timeout time.Duration) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if mlURL == "" {
		http.Error(w, "ML_SERVICE_URL not set", http.StatusInternalServerError)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read request body", http.StatusBadRequest)
		return
	}
	statusCode, respBody, err := ml.Classify(mlURL, timeout, body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_, _ = w.Write(respBody)
}
