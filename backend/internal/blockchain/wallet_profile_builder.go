package blockchain

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
	"tracerdesk/backend/internal/domain"
)

// BuildETHWalletProfile builds a WalletProfile for the given wallet address on the ETH chain.
func BuildETHWalletProfile(walletAddress string, txs []etherscanTx, ethUSDPrice string) (domain.WalletProfile, error) {
	target := strings.ToLower(strings.TrimSpace(walletAddress))
	price, err := strconv.ParseFloat(ethUSDPrice, 64)
	if err != nil {
		return domain.WalletProfile{}, fmt.Errorf("invalid eth usd price: %w", err)
	}

	transactions := make([]domain.Transaction, 0, len(txs))
	counterparties := make(map[string]struct{})
	var totalVolumeUSD float64

	for _, tx := range txs {
		tsInt, err := strconv.ParseInt(tx.TimeStamp, 10, 64)
		if err != nil {
			return domain.WalletProfile{}, fmt.Errorf("invalid timestamp in tx %s:%w", tx.Hash, err)
		}
		timestamp := time.Unix(tsInt, 0).UTC()

		wei, err := strconv.ParseFloat(tx.Value, 64)
		if err != nil {
			return domain.WalletProfile{}, fmt.Errorf("invalid wei value in tx %s: %w", tx.Hash, err)
		}

		valueETH := wei / 1e18
		valueUSD := valueETH * price

		from := strings.ToLower(strings.TrimSpace(tx.From))
		to := strings.ToLower(strings.TrimSpace(tx.To))

		if from != "" && from != target {
			counterparties[from] = struct{}{}
		}
		if to != "" && to != target {
			counterparties[to] = struct{}{}
		}
		totalVolumeUSD += math.Abs(valueUSD)

		transactions = append(transactions, domain.Transaction{
			Hash:        tx.Hash,
			From:        from,
			To:          to,
			ValueNative: valueETH,
			ValueUSD:    valueUSD,
			Asset:       "ETH",
			Chain:       "eth",
			Timestamp:   timestamp,
		})
	}
	sort.Slice(transactions, func(i, j int) bool {
		return transactions[i].Timestamp.After(transactions[j].Timestamp)
	})

	totalTx := len(transactions)

	var firstSeen time.Time
	var lastSeen time.Time
	var avgTxValueUSD float64
	var txFrequencyPerDay float64

	if totalTx > 0 {
		lastSeen = transactions[0].Timestamp
		firstSeen = transactions[totalTx-1].Timestamp
		avgTxValueUSD = totalVolumeUSD / float64(totalTx)

		daysActive := int(lastSeen.Sub(firstSeen).Hours()/24) + 1
		if daysActive < 1 {
			daysActive = 1
		}
		txFrequencyPerDay = float64(totalTx) / float64(daysActive)
	}

	return domain.WalletProfile{
		Address:              target,
		Chain:                "eth",
		TotalTransactions:    totalTx,
		TotalVolumeUSD:       round(totalVolumeUSD, 4),
		UniqueCounterparties: len(counterparties),
		FirstSeen:            firstSeen,
		LastSeen:             lastSeen,
		AvgTxValueUSD:        round(avgTxValueUSD, 4),
		TxFrequencyPerDay:    round(txFrequencyPerDay, 6),
		Transactions:         transactions,
	}, nil
}
func round(v float64, decimals int) float64 {
	pow := math.Pow(10, float64(decimals))
	return math.Round(v*pow) / pow
}
