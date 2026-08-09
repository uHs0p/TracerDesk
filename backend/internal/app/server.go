package app

import (
	"net/http"
	"time"
	"tracerdesk/backend/internal/blockchain"
	"tracerdesk/backend/internal/cache"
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

	walletProfileCache := cache.NewWalletProfileCache(cfg.RedisHost, cfg.RedisPort)
	etherscanClient := blockchain.NewEtherscanClient(cfg.EtherscanAPIKey, 10*time.Second)
	blockchainService := blockchain.NewService(etherscanClient, walletProfileCache)

	mux := router.New(cfg.MLServiceURL, 10*time.Second, blockchainService)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	cleanup := func() {
		_ = walletProfileCache.Close()
		_ = dbConn.Close()
	}

	return server, cleanup, nil
}
