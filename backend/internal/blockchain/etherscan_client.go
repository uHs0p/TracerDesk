package blockchain

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type EtherscanClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewEtherscanClient(apiKey string, timeout time.Duration) *EtherscanClient {
	return &EtherscanClient{
		baseURL: `https://api.etherscan.io/v2/api`,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *EtherscanClient) GetNormalTransactions(ctx context.Context, address string) ([]etherscanTx, error) {
	endpoint, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse etherscan base url: %w", err)
	}

	query := endpoint.Query()
	query.Set("chainid", "1")
	query.Set("module", "account")
	query.Set("action", "txlist")
	query.Set("address", address)
	query.Set("startblock", "0")
	query.Set("endblock", "99999999")
	query.Set("sort", "desc")
	query.Set("apikey", c.apiKey)
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("build etherscan transactions request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request etherscan transactions: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("etherscan transactions returned status %d", resp.StatusCode)
	}

	var payload etherscanTxResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode etherscan transactions response: %w", err)
	}

	if payload.Status != "1" {
		resultMessage := strings.TrimSpace(string(payload.Result))
		if resultMessage == `[]` && payload.Message == "No transactions found" {
			return []etherscanTx{}, nil
		}
		return nil, fmt.Errorf("etherscan API error: %s", trimJSONString(resultMessage))
	}

	var txs []etherscanTx
	if err := json.Unmarshal(payload.Result, &txs); err != nil {
		return nil, fmt.Errorf("decode etherscan transactions result: %w", err)
	}

	return txs, nil
}

func (c *EtherscanClient) GetETHPrice(ctx context.Context) (string, error) {
	endpoint, err := url.Parse(c.baseURL)
	if err != nil {
		return "", fmt.Errorf("parse etherscan base url: %w", err)
	}

	query := endpoint.Query()
	query.Set("chainid", "1")
	query.Set("module", "stats")
	query.Set("action", "ethprice")
	query.Set("apikey", c.apiKey)
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return "", fmt.Errorf("build etherscan price request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request etherscan price: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("etherscan price returned status %d", resp.StatusCode)
	}

	var payload etherscanEthPriceResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", fmt.Errorf("decode etherscan price response: %w", err)
	}
	if payload.Status != "1" {
		return "", fmt.Errorf("etherscan API error: %s", trimJSONString(strings.TrimSpace(string(payload.Result))))
	}

	var result etherscanEthPriceResult
	if err := json.Unmarshal(payload.Result, &result); err != nil {
		return "", fmt.Errorf("decode etherscan price result: %w", err)
	}

	return result.ETHUSD, nil
}

func trimJSONString(v string) string {
	return strings.Trim(v, `"`)
}
