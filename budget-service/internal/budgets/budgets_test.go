package budgets

import "testing"

func TestThresholdAndPercent(t *testing.T) {
	tests := []struct {
		spent, limit int64
		threshold    int
		percent      int64
	}{
		{0, 1000, 0, 0}, {799, 1000, 0, 79}, {800, 1000, 80, 80}, {999, 1000, 80, 99}, {1000, 1000, 100, 100}, {2500, 1000, 100, 250},
		{1, 1, 100, 100}, {2, 3, 0, 66}, // small numbers must not be rounded up
		{MaxLimit - 1, MaxLimit, 80, 99}, {9_000_000_000_000_000_000, MaxLimit, 100, 9_000_000},
	}
	for _, tt := range tests {
		if got := Threshold(tt.spent, tt.limit); got != tt.threshold {
			t.Errorf("Threshold(%d, %d) = %d, want %d", tt.spent, tt.limit, got, tt.threshold)
		}
		if got := (Budget{Spent: tt.spent, Limit: tt.limit}).Percent(); got != tt.percent {
			t.Errorf("Percent of %d in %d = %d, want %d", tt.spent, tt.limit, got, tt.percent)
		}
	}
}
