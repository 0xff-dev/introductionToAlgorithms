package leetcode

import (
	"slices"
	"testing"
)

func TestLC3525Examples(t *testing.T) {
	tests := []struct {
		nums    []int
		k       int
		queries [][]int
		want    []int
	}{
		{
			nums:    []int{1, 2, 3, 4, 5},
			k:       3,
			queries: [][]int{{2, 2, 0, 2}, {3, 3, 3, 0}, {0, 1, 0, 1}},
			want:    []int{2, 2, 2},
		},
		{
			nums:    []int{1, 2, 4, 8, 16, 32},
			k:       4,
			queries: [][]int{{0, 2, 0, 2}, {0, 2, 0, 1}},
			want:    []int{1, 0},
		},
		{
			nums:    []int{1, 1, 2, 1, 1},
			k:       2,
			queries: [][]int{{2, 1, 0, 1}},
			want:    []int{5},
		},
	}
	for i, test := range tests {
		got := resultArray3525(test.nums, test.k, test.queries)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
