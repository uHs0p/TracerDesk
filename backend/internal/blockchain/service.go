package blockchain

import (
	"context"
	"fmt"
	"strings"
	"time"
	"tracerdesk/backend/internal/domain"
)

const defaultWalletProfileTTL = time.Hour

type ethWalletDataSource interface {
	GetNormalTransactions(ctx context.Context, address string) ([]etherscanTx, error)
	GetETHPrice(ctx context.Context) (string, error)
}

type walletProfileStore interface {
	GetWalletProfile(ctx context.Context, chain, address string) (domain.WalletProfile, bool, error)
	SetWalletProfile(ctx context.Context, chain, address string, profile domain.WalletProfile, ttl time.Duration) error
}

type Service struct {
	dataSource ethWalletDataSource
	cache      walletProfileStore
	cacheTTL   time.Duration
}

func NewService(dataSource ethWalletDataSource, cache walletProfileStore) *Service {
	return &Service{
		dataSource: dataSource,
		cache:      cache,
		cacheTTL:   defaultWalletProfileTTL,
	}
}

func (s *Service) GetWalletProfile(ctx context.Context, chain, address string) (domain.WalletProfile, error) {
	if s == nil || s.dataSource == nil || s.cache == nil {
		return domain.WalletProfile{}, fmt.Errorf("blockchain service dependencies are not configured")
	}

	normalizedChain := strings.ToLower(strings.TrimSpace(chain))
	normalizedAddress := strings.ToLower(strings.TrimSpace(address))

	if normalizedChain != "eth" {
		return domain.WalletProfile{}, fmt.Errorf("unsupported chain: %s", chain)
	}

	profile, found, err := s.cache.GetWalletProfile(ctx, normalizedChain, normalizedAddress)
	if err == nil && found {
		return profile, nil
	}

	txs, err := s.dataSource.GetNormalTransactions(ctx, normalizedAddress)
	if err != nil {
		return domain.WalletProfile{}, fmt.Errorf("fetch normal transactions: %w", err)
	}

	ethPrice, err := s.dataSource.GetETHPrice(ctx)
	if err != nil {
		return domain.WalletProfile{}, fmt.Errorf("fetch eth price: %w", err)
	}

	profile, err = BuildETHWalletProfile(normalizedAddress, txs, ethPrice)
	if err != nil {
		return domain.WalletProfile{}, fmt.Errorf("build wallet profile: %w", err)
	}

	_ = s.cache.SetWalletProfile(ctx, normalizedChain, normalizedAddress, profile, s.cacheTTL)

	return profile, nil
}
