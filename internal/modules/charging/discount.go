// Package charging evaluates optional parking discounts from settled charging orders.
package charging

import (
	"strings"
	"time"
)

type Policy struct {
	Enabled         bool  `json:"enabled"`
	MinimumWh       int32 `json:"minimumWh"`
	DiscountMinutes int32 `json:"discountMinutes"`
}

type Session struct {
	LotID     string `json:"lotId"`
	Plate     string `json:"plate"`
	EnteredAt time.Time
	ExitedAt  time.Time
}

// SettledOrder is the normalized input supplied by the trusted charging adapter.
// LotID identifies the lot mapped to the charging station.
type SettledOrder struct {
	ID         string    `json:"sourceOrderId"`
	LotID      string    `json:"lotId"`
	Plate      string    `json:"plate"`
	EnergyWh   int32     `json:"energyWh"`
	StartedAt  time.Time `json:"startedAt"`
	FinishedAt time.Time `json:"finishedAt"`
}

// Discount returns the fixed parking minutes granted by one qualifying order.
func Discount(policy Policy, session Session, order SettledOrder) int32 {
	if !policy.Enabled || policy.MinimumWh <= 0 || policy.DiscountMinutes <= 0 ||
		strings.TrimSpace(order.ID) == "" || order.EnergyWh < policy.MinimumWh ||
		session.LotID == "" || session.LotID != order.LotID ||
		session.Plate == "" || session.Plate != order.Plate ||
		session.EnteredAt.IsZero() || !session.ExitedAt.After(session.EnteredAt) ||
		!order.FinishedAt.After(order.StartedAt) || !order.StartedAt.Before(session.ExitedAt) ||
		!order.FinishedAt.After(session.EnteredAt) {
		return 0
	}
	return policy.DiscountMinutes
}
