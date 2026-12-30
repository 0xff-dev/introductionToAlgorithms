package leetcode

import (
	"slices"
	"testing"
)

func TestLC1914Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		k    int
		want [][]int
	}{
		{
			grid: [][]int{{40, 10}, {30, 20}},
			k:    1,
			want: [][]int{{10, 20}, {40, 30}},
		},
		{
			grid: [][]int{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}, {13, 14, 15, 16}},
			k:    2,
			want: [][]int{{3, 4, 8, 12}, {2, 11, 10, 16}, {1, 7, 6, 15}, {5, 9, 13, 14}},
		},
	}
	for i, test := range tests {
		got := rotateGrid(test.grid, test.k)
		if !slices.EqualFunc(got, test.want, slices.Equal[[]int]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
