// Package dto contains data transfer objects.
package dto

import (
	"bytes"
	"fmt"
	"math"
	"math/big"
	"strconv"
)

// Amount represents a monetary amount in minor units (cents).
type Amount int64

func (a Amount) GetInt() uint64 {
	if a < 0 {
		return 0
	}
	return uint64(a)
}

func (a *Amount) SetAmount(amount uint64) {
	*a = Amount(amount)
}

// String formats the amount as a decimal major-unit value.
func (a Amount) String() string {
	return formatAmount(int64(a))
}

// MarshalJSON encodes the amount as a plain JSON decimal number.
func (a Amount) MarshalJSON() ([]byte, error) {
	return []byte(a.String()), nil
}

// UnmarshalJSON parses a JSON number as an exact decimal amount with at most
// two fractional digits and stores it in minor units.
func (a *Amount) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if bytes.Equal(data, []byte("null")) {
		*a = 0
		return nil
	}
	if len(data) == 0 || data[0] == '"' {
		return fmt.Errorf("amount must be a number")
	}

	rat := new(big.Rat)
	if _, ok := rat.SetString(string(data)); !ok {
		return fmt.Errorf("invalid amount %q", data)
	}

	rat.Mul(rat, big.NewRat(100, 1))
	if !rat.IsInt() {
		return fmt.Errorf("amount must have at most 2 decimal places")
	}

	cents := rat.Num()
	if !cents.IsInt64() {
		return fmt.Errorf("amount is out of range")
	}

	*a = Amount(cents.Int64())
	return nil
}

func formatAmount(cents int64) string {
	sign := ""
	var u uint64
	if cents < 0 {
		sign = "-"
		if cents == math.MinInt64 {
			u = uint64(math.MaxInt64) + 1
		} else {
			u = uint64(-cents)
		}
	} else {
		u = uint64(cents)
	}

	major := u / 100
	minor := u % 100
	if minor == 0 {
		return sign + strconv.FormatUint(major, 10)
	}
	if minor%10 == 0 {
		return sign + strconv.FormatUint(major, 10) + "." + strconv.FormatUint(minor/10, 10)
	}
	return sign + strconv.FormatUint(major, 10) + "." + fmt.Sprintf("%02d", minor)
}
