package leetcode

import (
	"slices"
	"testing"
)

func TestLC3488Examples(t *testing.T) {
	tests := []struct {
		nums    []int
		queries []int
		want    []int
	}{
		{
			nums:    []int{1, 3, 1, 4, 1, 3, 2},
			queries: []int{0, 3, 5},
			want:    []int{2, -1, 3},
		},
		{
			nums:    []int{1, 2, 3, 4},
			queries: []int{0, 1, 2, 3},
			want:    []int{-1, -1, -1, -1},
		},
	}
	for i, test := range tests {
		got := solveQueries(test.nums, test.queries)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
