package blockchain

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestEtherScanClientConstruction(t *testing.T) {
	client := NewEtherscanClient("dummy-key", 5_000_000_000)
	if client == nil {
		t.Fatal("expected client, got nil")
	}
	if client.apiKey != "dummy-key" {
		t.Fatalf("expected apiKey %s, got %s", "dummy-key", client.apiKey)
	}
	if client.httpClient.Timeout != 5_000_000_000 {
		t.Fatalf("expected timeout %d, got %d", 5_000_000_000, client.httpClient.Timeout)
	}
	if client.baseURL != `https://api.etherscan.io/v2/api` {
		t.Fatalf("expected baseURL %s, got %s", `https://api.etherscan.io/v2/api`, client.baseURL)
	}
}

func TestEtherscanClientGetNormalTransactions(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("chainid"); got != "1" {
			t.Fatalf("expected chainid 1, got %s", got)
		}
		if got := r.URL.Query().Get("module"); got != "account" {
			t.Fatalf("expected module account, got %s", got)
		}
		if got := r.URL.Query().Get("action"); got != "txlist" {
			t.Fatalf("expected action txlist, got %s", got)
		}
		if got := r.URL.Query().Get("address"); got != "0xabc" {
			t.Fatalf("expected address 0xabc, got %s", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"1","message":"OK","result":[{"hash":"0x1","from":"0xabc","to":"0xdef","value":"1","timeStamp":"2"}]}`))
	}))
	defer server.Close()

	client := NewEtherscanClient("dummy-key", time.Second)
	client.baseURL = server.URL

	txs, err := client.GetNormalTransactions(context.Background(), "0xabc")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if len(txs) != 1 {
		t.Fatalf("expected 1 transaction, got %d", len(txs))
	}
	if txs[0].Hash != "0x1" {
		t.Fatalf("expected transaction hash 0x1, got %s", txs[0].Hash)
	}
}

func TestEtherscanClientGetETHPrice(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("chainid"); got != "1" {
			t.Fatalf("expected chainid 1, got %s", got)
		}
		if got := r.URL.Query().Get("module"); got != "stats" {
			t.Fatalf("expected module stats, got %s", got)
		}
		if got := r.URL.Query().Get("action"); got != "ethprice" {
			t.Fatalf("expected action ethprice, got %s", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"1","message":"OK","result":{"ethusd":"3200.50"}}`))
	}))
	defer server.Close()

	client := NewEtherscanClient("dummy-key", time.Second)
	client.baseURL = server.URL

	price, err := client.GetETHPrice(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if price != "3200.50" {
		t.Fatalf("expected eth price 3200.50, got %s", price)
	}
}

func TestEtherscanClientGetNormalTransactionsHandlesNoTransactions(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"0","message":"No transactions found","result":[]}`))
	}))
	defer server.Close()

	client := NewEtherscanClient("dummy-key", time.Second)
	client.baseURL = server.URL

	txs, err := client.GetNormalTransactions(context.Background(), "0xabc")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if len(txs) != 0 {
		t.Fatalf("expected 0 transactions, got %d", len(txs))
	}
}

func TestEtherscanClientGetETHPriceReturnsAPIError(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"0","message":"NOTOK","result":"Invalid API Key"}`))
	}))
	defer server.Close()

	client := NewEtherscanClient("dummy-key", time.Second)
	client.baseURL = server.URL

	_, err := client.GetETHPrice(context.Background())
	if err == nil {
		t.Fatal("expected api error, got nil")
	}
	if !strings.Contains(err.Error(), "etherscan API error") {
		t.Fatalf("expected etherscan api error, got %v", err)
	}
}

func TestEtherscanClientGetNormalTransactionsReturnsAPIResultError(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"0","message":"NOTOK","result":"You are using a deprecated V1 endpoint"}`))
	}))
	defer server.Close()

	client := NewEtherscanClient("dummy-key", time.Second)
	client.baseURL = server.URL

	_, err := client.GetNormalTransactions(context.Background(), "0xabc")
	if err == nil {
		t.Fatal("expected api error, got nil")
	}
	if !strings.Contains(err.Error(), "deprecated V1 endpoint") {
		t.Fatalf("expected deprecated endpoint error, got %v", err)
	}
}
