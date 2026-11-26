// Package charging evaluates optional parking discounts from settled charging orders.
package charging

import (
	"strings"
	"time"
)

type Policy struct {
	Enabled         bool
	MinimumWh       int32
	DiscountMinutes int32
}

type Session struct {
	LotID     string
	Plate     string
	EnteredAt time.Time
	ExitedAt  time.Time
}

// SettledOrder is the normalized input supplied by the trusted charging adapter.
// LotID identifies the lot mapped to the charging station.
type SettledOrder struct {
	ID         string
	LotID      string
	Plate      string
	EnergyWh   int32
	StartedAt  time.Time
	FinishedAt time.Time
}

// Discount returns the fixed parking minutes granted by one qualifying order.
func Discount(policy Policy, session Session, order SettledOrder) int32 {
	if !policy.Enabled || policy.MinimumWh <= 0 || policy.DiscountMinutes <= 0 ||
		strings.TrimSpace(order.ID) == "" || order.EnergyWh < policy.MinimumWh ||
		session.LotID == "" || session.LotID != order.LotID ||
		session.Plate == "" || session.Plate != order.Plate ||
		session.EnteredAt.IsZero() || order.StartedAt.Before(session.EnteredAt) ||
		!order.FinishedAt.After(order.StartedAt) || order.FinishedAt.After(session.ExitedAt) {
		return 0
	}
	return policy.DiscountMinutes
}
