package blockchain

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"tracerdesk/backend/internal/domain"
)

func TestServiceGetWalletProfileReturnsCachedProfile(t *testing.T) {
	t.Parallel()

	cached := domain.WalletProfile{
		Address:           "0xabc",
		Chain:             "eth",
		TotalTransactions: 2,
	}

	source := &stubETHDataSource{}
	cache := &stubWalletProfileCache{
		profile: cached,
		found:   true,
	}

	service := NewService(source, cache)

	got, err := service.GetWalletProfile(context.Background(), " ETH ", " 0xABC ")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if got.Address != cached.Address {
		t.Fatalf("expected cached address %s, got %s", cached.Address, got.Address)
	}
	if got.Chain != cached.Chain {
		t.Fatalf("expected cached chain %s, got %s", cached.Chain, got.Chain)
	}
	if got.TotalTransactions != cached.TotalTransactions {
		t.Fatalf("expected cached total transactions %d, got %d", cached.TotalTransactions, got.TotalTransactions)
	}
	if source.getNormalTransactionsCalls != 0 {
		t.Fatalf("expected no transaction fetches, got %d", source.getNormalTransactionsCalls)
	}
	if source.getETHPriceCalls != 0 {
		t.Fatalf("expected no price fetches, got %d", source.getETHPriceCalls)
	}
	if cache.getChain != "eth" {
		t.Fatalf("expected normalized chain eth, got %s", cache.getChain)
	}
	if cache.getAddress != "0xabc" {
		t.Fatalf("expected normalized address 0xabc, got %s", cache.getAddress)
	}
	if cache.setCalls != 0 {
		t.Fatalf("expected no cache writes on hit, got %d", cache.setCalls)
	}
}

func TestServiceGetWalletProfileBuildsAndCachesOnMiss(t *testing.T) {
	t.Parallel()

	source := &stubETHDataSource{
		txs: []etherscanTx{
			{
				Hash:      "0x2",
				From:      "0xdef",
				To:        "0xabc",
				Value:     "1000000000000000000",
				TimeStamp: "1704153600",
			},
			{
				Hash:      "0x1",
				From:      "0xabc",
				To:        "0x123",
				Value:     "2000000000000000000",
				TimeStamp: "1704067200",
			},
		},
		ethPrice: "3000",
	}

	cache := &stubWalletProfileCache{}
	service := NewService(source, cache)

	got, err := service.GetWalletProfile(context.Background(), "eth", "0xABC")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if got.Address != "0xabc" {
		t.Fatalf("expected normalized address 0xabc, got %s", got.Address)
	}
	if got.Chain != "eth" {
		t.Fatalf("expected chain eth, got %s", got.Chain)
	}
	if got.TotalTransactions != 2 {
		t.Fatalf("expected 2 transactions, got %d", got.TotalTransactions)
	}
	if got.TotalVolumeUSD != 9000 {
		t.Fatalf("expected total volume 9000, got %v", got.TotalVolumeUSD)
	}
	if got.UniqueCounterparties != 2 {
		t.Fatalf("expected 2 counterparties, got %d", got.UniqueCounterparties)
	}
	if source.getNormalTransactionsCalls != 1 {
		t.Fatalf("expected one transaction fetch, got %d", source.getNormalTransactionsCalls)
	}
	if source.address != "0xabc" {
		t.Fatalf("expected normalized address passed to source, got %s", source.address)
	}
	if source.getETHPriceCalls != 1 {
		t.Fatalf("expected one price fetch, got %d", source.getETHPriceCalls)
	}
	if cache.setCalls != 1 {
		t.Fatalf("expected one cache write, got %d", cache.setCalls)
	}
	if cache.setChain != "eth" {
		t.Fatalf("expected cache set chain eth, got %s", cache.setChain)
	}
	if cache.setAddress != "0xabc" {
		t.Fatalf("expected cache set address 0xabc, got %s", cache.setAddress)
	}
	if cache.setTTL != time.Hour {
		t.Fatalf("expected cache ttl 1h, got %s", cache.setTTL)
	}
	if cache.savedProfile.Address != got.Address {
		t.Fatalf("expected cached profile address %s, got %s", got.Address, cache.savedProfile.Address)
	}
}

func TestServiceGetWalletProfileRejectsUnsupportedChains(t *testing.T) {
	t.Parallel()

	service := NewService(&stubETHDataSource{}, &stubWalletProfileCache{})

	_, err := service.GetWalletProfile(context.Background(), "btc", "0xabc")
	if err == nil {
		t.Fatal("expected error for unsupported chain, got nil")
	}
	if !strings.Contains(err.Error(), "unsupported chain") {
		t.Fatalf("expected unsupported chain error, got %v", err)
	}
}

func TestServiceGetWalletProfileFallsBackWhenCacheReadFails(t *testing.T) {
	t.Parallel()

	source := &stubETHDataSource{
		txs:      []etherscanTx{},
		ethPrice: "2500",
	}
	cache := &stubWalletProfileCache{
		getErr: errors.New("redis unavailable"),
	}

	service := NewService(source, cache)

	got, err := service.GetWalletProfile(context.Background(), "eth", "0xabc")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if got.Address != "0xabc" {
		t.Fatalf("expected built profile address 0xabc, got %s", got.Address)
	}
	if source.getNormalTransactionsCalls != 1 {
		t.Fatalf("expected source fetch after cache read error, got %d", source.getNormalTransactionsCalls)
	}
}

func TestServiceGetWalletProfileReturnsBuiltProfileWhenCacheWriteFails(t *testing.T) {
	t.Parallel()

	source := &stubETHDataSource{
		txs:      []etherscanTx{},
		ethPrice: "2500",
	}
	cache := &stubWalletProfileCache{
		setErr: errors.New("redis unavailable"),
	}

	service := NewService(source, cache)

	got, err := service.GetWalletProfile(context.Background(), "eth", "0xabc")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if got.Address != "0xabc" {
		t.Fatalf("expected built profile address 0xabc, got %s", got.Address)
	}
	if cache.setCalls != 1 {
		t.Fatalf("expected one cache write attempt, got %d", cache.setCalls)
	}
}

type stubETHDataSource struct {
	txs                        []etherscanTx
	ethPrice                   string
	txErr                      error
	priceErr                   error
	address                    string
	getNormalTransactionsCalls int
	getETHPriceCalls           int
}

func (s *stubETHDataSource) GetNormalTransactions(_ context.Context, address string) ([]etherscanTx, error) {
	s.getNormalTransactionsCalls++
	s.address = address
	if s.txErr != nil {
		return nil, s.txErr
	}
	return s.txs, nil
}

func (s *stubETHDataSource) GetETHPrice(context.Context) (string, error) {
	s.getETHPriceCalls++
	if s.priceErr != nil {
		return "", s.priceErr
	}
	return s.ethPrice, nil
}

type stubWalletProfileCache struct {
	profile      domain.WalletProfile
	found        bool
	getErr       error
	setErr       error
	getChain     string
	getAddress   string
	setChain     string
	setAddress   string
	setTTL       time.Duration
	setCalls     int
	savedProfile domain.WalletProfile
}

func (s *stubWalletProfileCache) GetWalletProfile(_ context.Context, chain, address string) (domain.WalletProfile, bool, error) {
	s.getChain = chain
	s.getAddress = address
	if s.getErr != nil {
		return domain.WalletProfile{}, false, s.getErr
	}
	return s.profile, s.found, nil
}

func (s *stubWalletProfileCache) SetWalletProfile(_ context.Context, chain, address string, profile domain.WalletProfile, ttl time.Duration) error {
	s.setCalls++
	s.setChain = chain
	s.setAddress = address
	s.savedProfile = profile
	s.setTTL = ttl
	if s.setErr != nil {
		return s.setErr
	}
	return nil
}
