package handlers

import (
	"encoding/json"
	"net/http"
	"time"
	"tracerdesk/backend/internal/ml"
)

func Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func MLHealth(w http.ResponseWriter, r *http.Request, mlURL string, timeout time.Duration) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if mlURL == "" {
		http.Error(w, "ML_SERVICE_URL not set", http.StatusInternalServerError)
		return
	}

	statusCode, err := ml.Health(mlURL, timeout)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}

	w.WriteHeader(statusCode)
	_, _ = w.Write([]byte("ml reachable"))
}
