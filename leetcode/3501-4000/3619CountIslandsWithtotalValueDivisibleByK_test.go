package leetcode

import (
	"testing"
)

func TestLC3619Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		k    int
		want int
	}{
		{
			grid: [][]int{{0, 2, 1, 0, 0}, {0, 5, 0, 0, 5}, {0, 0, 1, 0, 0}, {0, 1, 4, 7, 0}, {0, 2, 0, 0, 8}},
			k:    5,
			want: 2,
		},
		{
			grid: [][]int{{3, 0, 3, 0}, {0, 3, 0, 3}, {3, 0, 3, 0}},
			k:    3,
			want: 6,
		},
	}
	for i, test := range tests {
		got := countIslands(test.grid, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
