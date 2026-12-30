package leetcode

import (
	"testing"
)

func TestLC2706Examples(t *testing.T) {
	tests := []struct {
		prices []int
		money  int
		want   int
	}{
		{
			prices: []int{1, 2, 2},
			money:  3,
			want:   0,
		},
		{
			prices: []int{3, 2, 3},
			money:  3,
			want:   3,
		},
	}
	for i, test := range tests {
		got := buyChoco(test.prices, test.money)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
