package csv

import (
	"strings"
	"testing"
	"time"

	"github.com/ezhdanovskiy/wallets/internal/dto"
)

func TestConvertOperationsAmount(t *testing.T) {
	data, err := ConvertOperations([]dto.Operation{
		{
			Wallet:      "wallet1",
			Amount:      dto.Amount(12345),
			Type:        "deposit",
			OtherWallet: "system",
			Timestamp:   time.Unix(1234567890, 0).UTC(),
		},
		{
			Wallet:      "wallet1",
			Amount:      dto.Amount(10000),
			Type:        "withdrawal",
			OtherWallet: "wallet2",
			Timestamp:   time.Unix(1234567890, 0).UTC(),
		},
	})
	if err != nil {
		t.Fatalf("ConvertOperations() unexpected error: %v", err)
	}

	body := string(data)
	if !strings.Contains(body, "wallet1,123.45,deposit,system,") {
		t.Errorf("CSV amount 123.45 not found in %q", body)
	}
	if !strings.Contains(body, "wallet1,100,withdrawal,wallet2,") {
		t.Errorf("CSV amount 100 not found in %q", body)
	}
}
