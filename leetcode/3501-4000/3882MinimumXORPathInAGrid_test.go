package leetcode

import (
	"testing"
)

func TestLC3882Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want int
	}{
		{
			grid: [][]int{{1, 2}, {3, 4}},
			want: 6,
		},
		{
			grid: [][]int{{6, 7}, {5, 8}},
			want: 9,
		},
		{
			grid: [][]int{{2, 7, 5}},
			want: 0,
		},
	}
	for i, test := range tests {
		got := minCost3882(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
