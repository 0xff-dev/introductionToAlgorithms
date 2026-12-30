package leetcode

import (
	"slices"
	"testing"
)

func TestLC2965Examples(t *testing.T) {
	for i, test := range []struct {
		grid [][]int
		want []int
	}{
		{
			grid: [][]int{{1, 3}, {2, 2}},
			want: []int{2, 4},
		},
		{
			grid: [][]int{{9, 1, 7}, {8, 9, 2}, {3, 4, 6}},
			want: []int{9, 5},
		},
	} {
		got := findMissingAndRepeatedValues(test.grid)
		want := test.want
		if !slices.Equal(got, want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
