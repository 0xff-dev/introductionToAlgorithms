package leetcode

import (
	"testing"
)

func TestLC2428Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want int
	}{
		{
			grid: [][]int{{6, 2, 1, 3}, {4, 2, 1, 5}, {9, 2, 8, 7}, {4, 1, 2, 9}},
			want: 30,
		},
		{
			grid: [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}},
			want: 35,
		},
	}
	for i, test := range tests {
		got := maxSum(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
