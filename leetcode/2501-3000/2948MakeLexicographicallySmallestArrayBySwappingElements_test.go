package leetcode

import (
	"slices"
	"testing"
)

func TestLC2948Examples(t *testing.T) {
	tests := []struct {
		nums  []int
		limit int
		want  []int
	}{
		{
			nums:  []int{1, 5, 3, 9, 8},
			limit: 2,
			want:  []int{1, 3, 5, 8, 9},
		},
		{
			nums:  []int{1, 7, 6, 18, 2, 1},
			limit: 3,
			want:  []int{1, 6, 7, 18, 1, 2},
		},
		{
			nums:  []int{1, 7, 28, 19, 10},
			limit: 3,
			want:  []int{1, 7, 28, 19, 10},
		},
	}
	for i, test := range tests {
		got := lexicographicallySmallestArray(test.nums, test.limit)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
