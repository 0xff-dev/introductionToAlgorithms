package leetcode

import (
	"testing"
)

func TestLC3651Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		k    int
		want int
	}{
		{
			grid: [][]int{{1, 3, 3}, {2, 5, 4}, {4, 3, 5}},
			k:    2,
			want: 7,
		},
		{
			grid: [][]int{{1, 2}, {2, 3}, {3, 4}},
			k:    1,
			want: 9,
		},
	}
	for i, test := range tests {
		got := minCost3651(test.grid, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
