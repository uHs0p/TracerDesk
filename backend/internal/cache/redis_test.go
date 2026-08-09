package cache

import "testing"

func TestWalletProfile_NormalizeValues(t *testing.T) {
	got := walletProfileKey(" ETH ", " 0xAbC123 ")
	want := "wallet:eth:0xabc123"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}
