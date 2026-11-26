// Package billing owns versioned parking tariffs and fee calculation.
package billing

import (
	"errors"
	"time"
)

var ErrInvalidQuote = errors.New("invalid parking duration, tariff or discount")

type Tariff struct {
	FreeMinutes    int32
	StepMinutes    int32
	StepPriceMinor int32
}

type Quote struct {
	ParkedMinutes   int64
	BillableMinutes int64
	AmountMinor     int64
}

// Calculate rounds any started parking minute up, deducts free and discounted
// minutes, then charges for each started tariff step.
func Calculate(tariff Tariff, enteredAt, exitedAt time.Time, discountMinutes int32) (Quote, error) {
	if enteredAt.IsZero() || exitedAt.Before(enteredAt) || tariff.FreeMinutes < 0 ||
		tariff.StepMinutes <= 0 || tariff.StepPriceMinor < 0 || discountMinutes < 0 {
		return Quote{}, ErrInvalidQuote
	}
	elapsed := exitedAt.Sub(enteredAt)
	parked := ceilDiv(int64(elapsed), int64(time.Minute))
	billable := max(0, parked-int64(tariff.FreeMinutes)-int64(discountMinutes))
	steps := ceilDiv(billable, int64(tariff.StepMinutes))
	return Quote{
		ParkedMinutes: parked, BillableMinutes: billable,
		AmountMinor: steps * int64(tariff.StepPriceMinor),
	}, nil
}

func ceilDiv(value, divisor int64) int64 {
	if value == 0 {
		return 0
	}
	return (value-1)/divisor + 1
}
