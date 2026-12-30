package leetcode

import (
	"slices"
	"testing"
)

func TestLC2373Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want [][]int
	}{
		{
			grid: [][]int{{9, 9, 8, 1}, {5, 6, 2, 6}, {8, 2, 6, 4}, {6, 2, 2, 2}},
			want: [][]int{{9, 9}, {8, 6}},
		},
		{
			grid: [][]int{{1, 1, 1, 1, 1}, {1, 1, 1, 1, 1}, {1, 1, 2, 1, 1}, {1, 1, 1, 1, 1}, {1, 1, 1, 1, 1}},
			want: [][]int{{2, 2, 2}, {2, 2, 2}, {2, 2, 2}},
		},
	}
	for i, test := range tests {
		got := largestLocal(test.grid)
		if !slices.EqualFunc(got, test.want, slices.Equal[[]int]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
