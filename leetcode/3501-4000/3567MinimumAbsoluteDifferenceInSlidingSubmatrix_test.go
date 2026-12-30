package leetcode

import (
	"slices"
	"testing"
)

func TestLC3567Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		k    int
		want [][]int
	}{
		{
			grid: [][]int{{1, 8}, {3, -2}},
			k:    2,
			want: [][]int{{2}},
		},
		{
			grid: [][]int{{3, -1}},
			k:    1,
			want: [][]int{{0, 0}},
		},
		{
			grid: [][]int{{1, -2, 3}, {2, 3, 5}},
			k:    2,
			want: [][]int{{1, 2}},
		},
	}
	for i, test := range tests {
		got := minAbsDiff(test.grid, test.k)
		if !slices.EqualFunc(got, test.want, slices.Equal[[]int]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
