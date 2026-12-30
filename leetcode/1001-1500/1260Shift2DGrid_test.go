package leetcode

import (
	"slices"
	"testing"
)

func TestLC1260Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		k    int
		want [][]int
	}{
		{
			grid: [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}},
			k:    1,
			want: [][]int{{9, 1, 2}, {3, 4, 5}, {6, 7, 8}},
		},
		{
			grid: [][]int{{3, 8, 1, 9}, {19, 7, 2, 5}, {4, 6, 11, 10}, {12, 0, 21, 13}},
			k:    4,
			want: [][]int{{12, 0, 21, 13}, {3, 8, 1, 9}, {19, 7, 2, 5}, {4, 6, 11, 10}},
		},
		{
			grid: [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}},
			k:    9,
			want: [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}},
		},
	}
	for i, test := range tests {
		got := shiftGrid(test.grid, test.k)
		if !slices.EqualFunc(got, test.want, slices.Equal[[]int]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
