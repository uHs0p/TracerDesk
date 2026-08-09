package domain

import "time"

type InvestigateRequest struct {
	Address string `json:"address"`
	Chain   string `json:"chain"`
}

type Transaction struct {
	Hash        string    `json:"hash"`
	From        string    `json:"from"`
	To          string    `json:"to"`
	ValueNative float64   `json:"value_native"`
	ValueUSD    float64   `json:"value_usd"`
	Asset       string    `json:"asset"`
	Chain       string    `json:"chain"`
	Timestamp   time.Time `json:"timestamp"`
}

type WalletProfile struct {
	Address              string        `json:"address"`
	Chain                string        `json:"chain"`
	TotalTransactions    int           `json:"total_transactions"`
	TotalVolumeUSD       float64       `json:"total_volume_usd"`
	UniqueCounterparties int           `json:"unique_counterparties"`
	FirstSeen            time.Time     `json:"first_seen"`
	LastSeen             time.Time     `json:"last_seen"`
	AvgTxValueUSD        float64       `json:"avg_tx_value_usd"`
	TxFrequencyPerDay    float64       `json:"tx_frequency_per_day"`
	Transactions         []Transaction `json:"transactions"`
}

type FeatureVector struct {
	TotalVolumeUSD       float64 `json:"total_volume_usd"`
	TxFrequencyPerDay    float64 `json:"tx_frequency_per_day"`
	UniqueCounterparties float64 `json:"unique_counterparties"`
	SanctionsMatch       bool    `json:"sanctions_match"`
}
