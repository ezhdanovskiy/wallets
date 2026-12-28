package dto

import (
	"encoding/json"
	"math"
	"testing"
)

func TestAmount_GetInt(t *testing.T) {
	tests := []struct {
		name   string
		amount Amount
		want   uint64
	}{
		{
			name:   "positive amount",
			amount: Amount(12345),
			want:   12345,
		},
		{
			name:   "zero amount",
			amount: Amount(0),
			want:   0,
		},
		{
			name:   "negative amount returns zero",
			amount: Amount(-5000),
			want:   0,
		},
		{
			name:   "small positive amount",
			amount: Amount(1),
			want:   1,
		},
		{
			name:   "large amount",
			amount: Amount(99999999),
			want:   99999999,
		},
		{
			name:   "1.15 keeps both cents",
			amount: Amount(115),
			want:   115,
		},
		{
			name:   "max int64",
			amount: Amount(math.MaxInt64),
			want:   uint64(math.MaxInt64),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.amount.GetInt(); got != tt.want {
				t.Errorf("Amount.GetInt() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAmount_SetAmount(t *testing.T) {
	tests := []struct {
		name       string
		intAmount  uint64
		wantAmount Amount
	}{
		{
			name:       "normal amount",
			intAmount:  12345,
			wantAmount: Amount(12345),
		},
		{
			name:       "zero amount",
			intAmount:  0,
			wantAmount: Amount(0),
		},
		{
			name:       "small amount",
			intAmount:  1,
			wantAmount: Amount(1),
		},
		{
			name:       "large amount",
			intAmount:  99999999,
			wantAmount: Amount(99999999),
		},
		{
			name:       "round amount",
			intAmount:  100,
			wantAmount: Amount(100),
		},
		{
			name:       "max int64",
			intAmount:  uint64(math.MaxInt64),
			wantAmount: Amount(math.MaxInt64),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var a Amount
			a.SetAmount(tt.intAmount)
			if a != tt.wantAmount {
				t.Errorf("Amount.SetAmount() = %v, want %v", a, tt.wantAmount)
			}
		})
	}
}

func TestAmount_RoundTrip(t *testing.T) {
	tests := []struct {
		name     string
		original uint64
	}{
		{
			name:     "small value",
			original: 1,
		},
		{
			name:     "medium value",
			original: 12345,
		},
		{
			name:     "large value",
			original: 99999999,
		},
		{
			name:     "zero value",
			original: 0,
		},
		{
			name:     "1.15 minor units",
			original: 115,
		},
		{
			name:     "2.30 minor units",
			original: 230,
		},
		{
			name:     "19.99 minor units",
			original: 1999,
		},
		{
			name:     "value above float64 integer precision",
			original: 9007199254740993,
		},
		{
			name:     "max int64",
			original: uint64(math.MaxInt64),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var a Amount
			a.SetAmount(tt.original)
			got := a.GetInt()
			if got != tt.original {
				t.Errorf("Round trip conversion failed: SetAmount(%v) -> GetInt() = %v", tt.original, got)
			}
		})
	}
}

func TestAmount_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		want    uint64
		wantErr bool
	}{
		{
			name: "1.15",
			data: "1.15",
			want: 115,
		},
		{
			name: "0.29",
			data: "0.29",
			want: 29,
		},
		{
			name: "2.3",
			data: "2.3",
			want: 230,
		},
		{
			name: "4.1",
			data: "4.1",
			want: 410,
		},
		{
			name: "19.99",
			data: "19.99",
			want: 1999,
		},
		{
			name: "integer amount",
			data: "100",
			want: 10000,
		},
		{
			name: "large value beyond float64 integer precision",
			data: "90071992547409.93",
			want: 9007199254740993,
		},
		{
			name: "max int64 minor units",
			data: "92233720368547758.07",
			want: uint64(math.MaxInt64),
		},
		{
			name:    "sub-cent 0.001",
			data:    "0.001",
			wantErr: true,
		},
		{
			name:    "sub-cent 0.009",
			data:    "0.009",
			wantErr: true,
		},
		{
			name:    "more than 2 decimal places",
			data:    "10.999",
			wantErr: true,
		},
		{
			name:    "overflow",
			data:    "1e20",
			wantErr: true,
		},
		{
			name:    "above max int64",
			data:    "92233720368547758.08",
			wantErr: true,
		},
		{
			name:    "quoted amount",
			data:    `"1.15"`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var a Amount
			err := json.Unmarshal([]byte(tt.data), &a)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Amount.UnmarshalJSON(%s) expected error", tt.data)
				}
				return
			}
			if err != nil {
				t.Fatalf("Amount.UnmarshalJSON(%s) unexpected error: %v", tt.data, err)
			}
			if got := a.GetInt(); got != tt.want {
				t.Errorf("Amount.UnmarshalJSON(%s).GetInt() = %v, want %v", tt.data, got, tt.want)
			}
		})
	}
}

func TestAmount_MarshalJSON(t *testing.T) {
	tests := []struct {
		name   string
		amount Amount
		want   string
	}{
		{
			name:   "1.15",
			amount: Amount(115),
			want:   "1.15",
		},
		{
			name:   "2.3",
			amount: Amount(230),
			want:   "2.3",
		},
		{
			name:   "integer amount",
			amount: Amount(10000),
			want:   "100",
		},
		{
			name:   "one cent",
			amount: Amount(1),
			want:   "0.01",
		},
		{
			name:   "zero",
			amount: Amount(0),
			want:   "0",
		},
		{
			name:   "large value beyond float64 integer precision",
			amount: Amount(9007199254740993),
			want:   "90071992547409.93",
		},
		{
			name:   "max int64",
			amount: Amount(math.MaxInt64),
			want:   "92233720368547758.07",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.amount)
			if err != nil {
				t.Fatalf("Amount.MarshalJSON() unexpected error: %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("Amount.MarshalJSON() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestDeposit_UnmarshalJSONAmount(t *testing.T) {
	var deposit Deposit
	err := json.Unmarshal([]byte(`{"wallet":"w1","amount":1.15}`), &deposit)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := deposit.Amount.GetInt(); got != 115 {
		t.Errorf("Deposit amount 1.15 converted to %v minor units, want 115", got)
	}
}

func TestDeposit_UnmarshalJSONQuotedAmount(t *testing.T) {
	var deposit Deposit
	err := json.Unmarshal([]byte(`{"wallet":"w1","amount":"1.15"}`), &deposit)
	if err == nil {
		t.Fatal("quoted amount should be rejected")
	}
}
