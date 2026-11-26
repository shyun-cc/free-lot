package billing

import (
	"testing"
	"time"
)

func TestCalculate(t *testing.T) {
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	tariff := Tariff{FreeMinutes: 10, StepMinutes: 15, StepPriceMinor: 200}
	for _, tc := range []struct {
		name     string
		duration time.Duration
		discount int32
		want     Quote
	}{
		{"zero duration", 0, 0, Quote{}},
		{"free minutes", 10 * time.Minute, 0, Quote{ParkedMinutes: 10}},
		{"started minute", 10*time.Minute + time.Second, 0, Quote{11, 1, 200}},
		{"exact step", 25 * time.Minute, 0, Quote{25, 15, 200}},
		{"next step", 26 * time.Minute, 0, Quote{26, 16, 400}},
		{"charging discount before step rounding", 45 * time.Minute, 20, Quote{45, 15, 200}},
		{"discount larger than stay", 45 * time.Minute, 60, Quote{ParkedMinutes: 45}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Calculate(tariff, start, start.Add(tc.duration), tc.discount)
			if err != nil || got != tc.want {
				t.Fatalf("Calculate = %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
}

func TestCalculateRejectsInvalidInput(t *testing.T) {
	start := time.Now()
	valid := Tariff{StepMinutes: 15}
	for _, tc := range []struct {
		tariff   Tariff
		exit     time.Time
		discount int32
	}{
		{Tariff{}, start, 0},
		{Tariff{StepMinutes: 15, StepPriceMinor: -1}, start, 0},
		{Tariff{StepMinutes: 15, FreeMinutes: -1}, start, 0},
		{valid, start.Add(-time.Second), 0},
		{valid, start, -1},
	} {
		if _, err := Calculate(tc.tariff, start, tc.exit, tc.discount); err != ErrInvalidQuote {
			t.Fatalf("Calculate(%+v, %v, %v, %d) error = %v", tc.tariff, start, tc.exit, tc.discount, err)
		}
	}
}
