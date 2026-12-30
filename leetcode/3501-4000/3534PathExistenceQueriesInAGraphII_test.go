package leetcode

import (
	"slices"
	"testing"
)

func TestLC3534Examples(t *testing.T) {
	tests := []struct {
		n       int
		nums    []int
		maxDiff int
		queries [][]int
		want    []int
	}{
		{
			n:       5,
			nums:    []int{1, 8, 3, 4, 2},
			maxDiff: 3,
			queries: [][]int{{0, 3}, {2, 4}},
			want:    []int{1, 1},
		},
		{
			n:       5,
			nums:    []int{5, 3, 1, 9, 10},
			maxDiff: 2,
			queries: [][]int{{0, 1}, {0, 2}, {2, 3}, {4, 3}},
			want:    []int{1, 2, -1, 1},
		},
		{
			n:       3,
			nums:    []int{3, 6, 1},
			maxDiff: 1,
			queries: [][]int{{0, 0}, {0, 1}, {1, 2}},
			want:    []int{0, -1, -1},
		},
	}
	for i, test := range tests {
		got := pathExistenceQueries3534(test.n, test.nums, test.maxDiff, test.queries)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
