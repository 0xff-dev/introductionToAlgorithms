package leetcode

import (
	"slices"
	"testing"
)

func TestLC3643Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		x    int
		y    int
		k    int
		want [][]int
	}{
		{
			grid: [][]int{{1, 2, 3, 4}, {5, 6, 7, 8}, {9, 10, 11, 12}, {13, 14, 15, 16}},
			x:    1,
			y:    0,
			k:    3,
			want: [][]int{{1, 2, 3, 4}, {13, 14, 15, 8}, {9, 10, 11, 12}, {5, 6, 7, 16}},
		},
		{
			grid: [][]int{{3, 4, 2, 3}, {2, 3, 4, 2}},
			x:    0,
			y:    2,
			k:    2,
			want: [][]int{{3, 4, 4, 2}, {2, 3, 2, 3}},
		},
	}
	for i, test := range tests {
		got := reverseSubmatrix(test.grid, test.x, test.y, test.k)
		if !slices.EqualFunc(got, test.want, slices.Equal[[]int]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
