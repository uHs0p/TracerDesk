package app

import (
	"net/http"
	"time"
	"tracerdesk/backend/internal/config"
	"tracerdesk/backend/internal/db"
	"tracerdesk/backend/internal/http/router"
)

func NewServer() (*http.Server, func(), error) {
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, nil, err
	}

	dbConn, err := db.OpenAndPing(cfg, 10*time.Second)
	if err != nil {
		return nil, nil, err
	}

	mux := router.New(cfg.MLServiceURL, 10*time.Second)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	cleanup := func() {
		_ = dbConn.Close()
	}

	return server, cleanup, nil
}
