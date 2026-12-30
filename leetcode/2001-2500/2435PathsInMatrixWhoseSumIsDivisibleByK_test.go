package leetcode

import (
	"testing"
)

func TestLC2435Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		k    int
		want int
	}{
		{
			grid: [][]int{{5, 2, 4}, {3, 0, 5}, {0, 7, 2}},
			k:    3,
			want: 2,
		},
		{
			grid: [][]int{{0, 0}},
			k:    5,
			want: 1,
		},
		{
			grid: [][]int{{7, 3, 4, 9}, {2, 3, 6, 2}, {2, 3, 7, 0}},
			k:    1,
			want: 10,
		},
	}
	for i, test := range tests {
		got := numberOfPaths(test.grid, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
