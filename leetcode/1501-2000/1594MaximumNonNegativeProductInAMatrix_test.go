package leetcode

import (
	"testing"
)

func TestLC1594Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want int
	}{
		{
			grid: [][]int{{-1, -2, -3}, {-2, -3, -3}, {-3, -3, -2}},
			want: -1,
		},
		{
			grid: [][]int{{1, -2, 1}, {1, -2, 1}, {3, -4, 1}},
			want: 8,
		},
		{
			grid: [][]int{{1, 3}, {0, -4}},
			want: 0,
		},
	}
	for i, test := range tests {
		got := maxProductPath(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
