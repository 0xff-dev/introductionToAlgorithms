package leetcode

import (
	"testing"
)

func TestLC3652Examples(t *testing.T) {
	tests := []struct {
		prices   []int
		strategy []int
		k        int
		want     int64
	}{
		{
			prices:   []int{4, 2, 8},
			strategy: []int{-1, 0, 1},
			k:        2,
			want:     10,
		},
		{
			prices:   []int{5, 4, 3},
			strategy: []int{1, 1, 0},
			k:        2,
			want:     9,
		},
	}
	for i, test := range tests {
		got := maxProfit3652(test.prices, test.strategy, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
