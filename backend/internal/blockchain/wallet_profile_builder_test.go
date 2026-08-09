package blockchain

import "testing"

func TestBuildETHWalletProfile_BasicStats(t *testing.T) {
	txs := []etherscanTx{
		{
			Hash:      "0x1",
			From:      "0xaaa",
			To:        "0xabc",
			Value:     "1000000000000000000",
			TimeStamp: "1700000000",
		},
		{
			Hash:      "0x2",
			From:      "0xabc",
			To:        "0xbbb",
			Value:     "2000000000000000000",
			TimeStamp: "1700086400",
		},
	}

	profile, err := BuildETHWalletProfile("0xAbC", txs, "2000")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if profile.Address != "0xabc" {
		t.Fatalf("expected normalized address 0xabc, got %s", profile.Address)
	}
	if profile.Chain != "eth" {
		t.Fatalf("expected chain eth, got %s", profile.Chain)
	}
	if profile.TotalTransactions != 2 {
		t.Fatalf("expected 2 txs, got %d", profile.TotalTransactions)
	}
	if profile.UniqueCounterparties != 2 {
		t.Fatalf("expected 2 counterparties, got %d", profile.UniqueCounterparties)
	}
	if profile.TotalVolumeUSD != 6000 {
		t.Fatalf("expected total volume 6000, got %f", profile.TotalVolumeUSD)
	}
	if profile.AvgTxValueUSD != 3000 {
		t.Fatalf("expected avg tx value 3000, got %f", profile.AvgTxValueUSD)
	}
	if profile.TxFrequencyPerDay <= 0 {
		t.Fatalf("expected positive tx frequency, got %f", profile.TxFrequencyPerDay)
	}
	if len(profile.Transactions) != 2 {
		t.Fatalf("expected 2 transactions, got %d", len(profile.Transactions))
	}
}
