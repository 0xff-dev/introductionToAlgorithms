package leetcode

import (
	"testing"
)

func TestLC3573Examples(t *testing.T) {
	tests := []struct {
		prices []int
		k      int
		want   int64
	}{
		{
			prices: []int{1, 7, 9, 8, 2},
			k:      2,
			want:   14,
		},
		{
			prices: []int{12, 16, 19, 19, 8, 1, 19, 13, 9},
			k:      3,
			want:   36,
		},
	}
	for i, test := range tests {
		got := maximumProfit3573(test.prices, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
