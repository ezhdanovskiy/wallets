// Package dto contains data transfer objects.
package dto

import (
	"encoding/json"
	"fmt"
	"math"
	"math/big"
)

// Amount represents amount of money and allows to convert it to and from int format.
type Amount float64

func (a Amount) GetInt() uint64 {
	if a < 0 {
		return 0
	}

	// Round to the nearest minor unit. Casting a*100 directly truncates values
	// that cannot be represented exactly in float64 (for example 1.15*100).
	cents := math.Round(float64(a) * 100)
	if math.IsNaN(cents) || cents < 1 {
		return 0
	}
	// Values that do not fit into signed 64-bit minor units cannot be stored
	// in the database. Return a sentinel above math.MaxInt64 so callers can reject them.
	if math.IsInf(cents, 1) || cents >= float64(uint64(1)<<63) {
		return uint64(1) << 63
	}
	return uint64(cents)
}

func (a *Amount) SetAmount(amount uint64) {
	*a = Amount(amount) / 100
}

// UnmarshalJSON parses a JSON number as an exact decimal amount with at most
// two fractional digits and converts it to minor units without float truncation.
func (a *Amount) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*a = 0
		return nil
	}

	var num json.Number
	if err := json.Unmarshal(data, &num); err != nil {
		return fmt.Errorf("amount must be a number")
	}

	rat := new(big.Rat)
	if _, ok := rat.SetString(num.String()); !ok {
		return fmt.Errorf("invalid amount %q", num)
	}

	rat.Mul(rat, big.NewRat(100, 1))
	if !rat.IsInt() {
		return fmt.Errorf("amount must have at most 2 decimal places")
	}

	cents := rat.Num()
	if !cents.IsInt64() {
		return fmt.Errorf("amount is out of range")
	}

	*a = Amount(cents.Int64()) / 100
	return nil
}
