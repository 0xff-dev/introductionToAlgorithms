package leetcode

import (
	"slices"
	"testing"
)

func TestLC3532Examples(t *testing.T) {
	tests := []struct {
		n       int
		nums    []int
		maxDiff int
		queries [][]int
		want    []bool
	}{
		{
			n:       2,
			nums:    []int{1, 3},
			maxDiff: 1,
			queries: [][]int{{0, 0}, {0, 1}},
			want:    []bool{true, false},
		},
		{
			n:       4,
			nums:    []int{2, 5, 6, 8},
			maxDiff: 2,
			queries: [][]int{{0, 1}, {0, 2}, {1, 3}, {2, 3}},
			want:    []bool{false, false, true, true},
		},
	}
	for i, test := range tests {
		got := pathExistenceQueries(test.n, test.nums, test.maxDiff, test.queries)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
