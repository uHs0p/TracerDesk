package router

import (
	"net/http"
	"time"
	"tracerdesk/backend/internal/blockchain"
	handlers "tracerdesk/backend/internal/http/handlers"
)

func New(mlUrl string, timeout time.Duration, blockchainService *blockchain.Service) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", handlers.Health)
	mux.HandleFunc("/ml-health", func(w http.ResponseWriter, r *http.Request) {
		handlers.MLHealth(w, r, mlUrl, timeout)
	})
	mux.HandleFunc("/classify", func(w http.ResponseWriter, r *http.Request) {
		handlers.Classify(w, r, mlUrl, timeout)
	})
	mux.HandleFunc("/investigate-lite", func(w http.ResponseWriter, r *http.Request) {
		handlers.InvestigateLite(w, r, mlUrl, timeout)
	})
	investigateHandler := handlers.NewInvestigateHandler(blockchainService)
	mux.HandleFunc("/api/json/investigate", investigateHandler.HandleInvestigate)

	return mux
}
