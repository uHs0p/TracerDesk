package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type InvestigateLiteRequest struct {
	Address  string         `json:"address"`
	Chain    string         `json:"chain"`
	Features map[string]any `json:"features"`
}

type InvestigateLiteResponse struct {
	Wallet struct {
		Address string `json:"address"`
		Chain   string `json:"chain"`
	} `json:"wallet"`
	MLResult       map[string]any `json:"ml_result"`
	InvestigatedAt string         `json:"investigated_at"`
}

func main() {

	dbUser := os.Getenv("POSTGRES_USER")
	dbPassword := os.Getenv("POSTGRES_PASSWORD")
	dbHost := os.Getenv("POSTGRES_HOST")
	dbPort := os.Getenv("POSTGRES_PORT")
	dbName := os.Getenv("POSTGRES_DB")

	if dbUser == "" || dbPassword == "" || dbHost == "" || dbPort == "" || dbName == "" {
		panic("database environment variables are not fully configured")
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", dbUser, dbPassword, dbHost, dbPort, dbName)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		panic(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/ml-health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		mlURL := os.Getenv("ML_SERVICE_URL")
		if mlURL == "" {
			http.Error(w, "ML_SERVICE_URL not set", http.StatusInternalServerError)
			return
		}
		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Get(mlURL + "/health")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write([]byte("ml reachable"))
	})

	mux.HandleFunc("/classify", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		mlURL := os.Getenv("ML_SERVICE_URL")
		if mlURL == "" {
			http.Error(w, "ML_SERVICE_URL not set", http.StatusInternalServerError)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "failed to read request body", http.StatusBadRequest)
			return
		}
		client := &http.Client{Timeout: 10 * time.Second}
		mlReq, err := http.NewRequest(http.MethodPost, mlURL+"/classify", bytes.NewBuffer(body))
		if err != nil {
			http.Error(w, "failed to create upstream request", http.StatusInternalServerError)
			return
		}
		mlReq.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(mlReq)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	})
	mux.HandleFunc("/investigate-lite", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		mlURL := os.Getenv("ML_SERVICE_URL")
		if mlURL == "" {
			http.Error(w, "ML_SERVICE_URL not set", http.StatusInternalServerError)
			return
		}
		var req InvestigateLiteRequest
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
		client := &http.Client{Timeout: 10 * time.Second}
		mlReq, err := http.NewRequest(http.MethodPost, mlURL+"/classify", bytes.NewBuffer(body))
		if err != nil {
			http.Error(w, "failed to create upstream request", http.StatusInternalServerError)
			return
		}
		mlReq.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(mlReq)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(resp.StatusCode)
			_, _ = io.Copy(w, resp.Body)
			return
		}

		var mlResult map[string]any
		if err := json.NewDecoder(resp.Body).Decode(&mlResult); err != nil {
			http.Error(w, "failed to decode classify response body", http.StatusInternalServerError)
			return
		}

		output := InvestigateLiteResponse{
			MLResult:       mlResult,
			InvestigatedAt: time.Now().UTC().Format(time.RFC3339),
		}
		output.Wallet.Address = req.Address
		output.Wallet.Chain = req.Chain

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(output)
	})

	if err := http.ListenAndServe(":8080", mux); err != nil {
		panic(err)
	}
}
