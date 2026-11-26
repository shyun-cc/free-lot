package charging

import (
	"testing"
	"time"
)

func TestDiscount(t *testing.T) {
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name   string
		change func(*Policy, *Session, *SettledOrder)
		want   int32
	}{
		{"exact threshold", nil, 30},
		{"disabled", func(p *Policy, _ *Session, _ *SettledOrder) { p.Enabled = false }, 0},
		{"no threshold", func(p *Policy, _ *Session, _ *SettledOrder) { p.MinimumWh = 0 }, 0},
		{"under threshold", func(_ *Policy, _ *Session, o *SettledOrder) { o.EnergyWh-- }, 0},
		{"over threshold", func(_ *Policy, _ *Session, o *SettledOrder) { o.EnergyWh++ }, 30},
		{"different lot", func(_ *Policy, _ *Session, o *SettledOrder) { o.LotID = "LOT-B" }, 0},
		{"different plate", func(_ *Policy, _ *Session, o *SettledOrder) { o.Plate = "OTHER" }, 0},
		{"missing order ID", func(_ *Policy, _ *Session, o *SettledOrder) { o.ID = " " }, 0},
		{"order started before entry", func(_ *Policy, _ *Session, o *SettledOrder) { o.StartedAt = start.Add(-time.Second) }, 30},
		{"order ended after exit", func(_ *Policy, _ *Session, o *SettledOrder) { o.FinishedAt = start.Add(61 * time.Minute) }, 30},
		{"ends at entry", func(_ *Policy, _ *Session, o *SettledOrder) {
			o.StartedAt, o.FinishedAt = start.Add(-time.Minute), start
		}, 0},
		{"starts at exit", func(_ *Policy, s *Session, o *SettledOrder) {
			o.StartedAt, o.FinishedAt = s.ExitedAt, s.ExitedAt.Add(time.Minute)
		}, 0},
		{"empty order duration", func(_ *Policy, _ *Session, o *SettledOrder) { o.FinishedAt = o.StartedAt }, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			policy := Policy{true, 5000, 30}
			session := Session{"LOT-A", "TEST-1", start, start.Add(time.Hour)}
			order := SettledOrder{"order-1", "LOT-A", "TEST-1", 5000, start, start.Add(time.Hour)}
			if tc.change != nil {
				tc.change(&policy, &session, &order)
			}
			if got := Discount(policy, session, order); got != tc.want {
				t.Fatalf("Discount = %d; want %d", got, tc.want)
			}
		})
	}
}
