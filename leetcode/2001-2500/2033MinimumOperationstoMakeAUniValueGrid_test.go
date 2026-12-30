package leetcode

import (
	"testing"
)

func TestLC2033Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		x    int
		want int
	}{
		{
			grid: [][]int{{2, 4}, {6, 8}},
			x:    2,
			want: 4,
		},
		{
			grid: [][]int{{1, 5}, {2, 3}},
			x:    1,
			want: 5,
		},
		{
			grid: [][]int{{1, 2}, {3, 4}},
			x:    2,
			want: -1,
		},
	}
	for i, test := range tests {
		got := minOperations2033(test.grid, test.x)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
