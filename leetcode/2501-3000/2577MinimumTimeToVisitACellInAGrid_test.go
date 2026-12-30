package leetcode

import (
	"testing"
)

func TestLC2577Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want int
	}{
		{
			grid: [][]int{{0, 1, 3, 2}, {5, 1, 2, 5}, {4, 3, 8, 6}},
			want: 7,
		},
		{
			grid: [][]int{{0, 2, 4}, {3, 2, 1}, {1, 0, 4}},
			want: -1,
		},
	}
	for i, test := range tests {
		got := minimumTime2577(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
