package leetcode

import (
	"testing"
)

func TestLC2467Examples(t *testing.T) {
	tests := []struct {
		edges  [][]int
		bob    int
		amount []int
		want   int
	}{
		{
			edges:  [][]int{{0, 1}, {1, 2}, {1, 3}, {3, 4}},
			bob:    3,
			amount: []int{-2, 4, 2, -4, 6},
			want:   6,
		},
		{
			edges:  [][]int{{0, 1}},
			bob:    1,
			amount: []int{-7280, 2350},
			want:   -7280,
		},
	}
	for i, test := range tests {
		got := mostProfitablePath(test.edges, test.bob, test.amount)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
