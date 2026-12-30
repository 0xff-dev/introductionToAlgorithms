package leetcode

import (
	"slices"
	"testing"
)

func TestDifferenceOfDistinctValues(t *testing.T) {
	for _, test := range []struct{ grid, want [][]int }{
		{[][]int{{1}}, [][]int{{0}}},
		{[][]int{{1, 2, 3}, {3, 1, 5}, {3, 2, 1}}, [][]int{{1, 1, 0}, {1, 0, 1}, {0, 1, 1}}},
	} {
		if got := differenceOfDistinctValues(test.grid); !slices.EqualFunc(got, test.want, slices.Equal[[]int]) {
			t.Errorf("differenceOfDistinctValues(%v) = %v, want %v", test.grid, got, test.want)
		}
	}
}
