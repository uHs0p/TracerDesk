package domain

import "testing"

func TestWalletProfileInstantiation(t *testing.T) {
	tx := Transaction{
		Hash:        "0x123",
		From:        "0xabc",
		To:          "0xdef",
		ValueNative: 1.25,
		ValueUSD:    2500.0,
		Asset:       "ETH",
		Chain:       "eth",
	}

	profile := WalletProfile{
		Address:              "0xabc",
		Chain:                "eth",
		TotalTransactions:    1,
		TotalVolumeUSD:       2500.0,
		UniqueCounterparties: 1,
		AvgTxValueUSD:        2500.0,
		TxFrequencyPerDay:    1.0,
		Transactions:         []Transaction{tx},
	}

	if profile.Address != "0xabc" {
		t.Fatalf("unexpected address: %s", profile.Address)
	}
	if profile.TotalTransactions != 1 {
		t.Fatalf("unexpected tx count: %d", profile.TotalTransactions)
	}
	if len(profile.Transactions) != 1 {
		t.Fatalf("unexpected tx length: %d", len(profile.Transactions))
	}
}

func TestFeatureVectorInstantiation(t *testing.T) {
	f := FeatureVector{
		TotalVolumeUSD:       100000,
		TxFrequencyPerDay:    30,
		UniqueCounterparties: 40,
		SanctionsMatch:       false,
	}

	if f.TotalVolumeUSD != 100000 {
		t.Fatalf("unexpected total volume: %f", f.TotalVolumeUSD)
	}
	if f.TxFrequencyPerDay != 30 {
		t.Fatalf("unexpected frequency: %f", f.TxFrequencyPerDay)
	}
}
