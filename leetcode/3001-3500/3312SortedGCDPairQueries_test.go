package leetcode

import (
	"slices"
	"testing"
)

func TestLC3312Examples(t *testing.T) {
	tests := []struct {
		nums    []int
		queries []int64
		want    []int
	}{
		{
			nums:    []int{2, 3, 4},
			queries: []int64{0, 2, 2},
			want:    []int{1, 2, 2},
		},
		{
			nums:    []int{4, 4, 2, 1},
			queries: []int64{5, 3, 1, 0},
			want:    []int{4, 2, 1, 1},
		},
		{
			nums:    []int{2, 2},
			queries: []int64{0, 0},
			want:    []int{2, 2},
		},
	}
	for i, test := range tests {
		got := gcdValues(test.nums, test.queries)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
