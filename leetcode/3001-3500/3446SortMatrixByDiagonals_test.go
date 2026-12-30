package leetcode

import (
	"slices"
	"testing"
)

func TestLC3446Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want [][]int
	}{
		{
			grid: [][]int{{1, 7, 3}, {9, 8, 2}, {4, 5, 6}},
			want: [][]int{{8, 2, 3}, {9, 6, 7}, {4, 5, 1}},
		},
		{
			grid: [][]int{{0, 1}, {1, 2}},
			want: [][]int{{2, 1}, {1, 0}},
		},
		{
			grid: [][]int{{1}},
			want: [][]int{{1}},
		},
	}
	for i, test := range tests {
		got := sortMatrix(test.grid)
		if !slices.EqualFunc(got, test.want, slices.Equal[[]int]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
