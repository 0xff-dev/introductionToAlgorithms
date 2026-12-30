package leetcode

import (
	"slices"
	"testing"
)

func TestLC2200Examples(t *testing.T) {
	tests := []struct {
		nums []int
		key  int
		k    int
		want []int
	}{
		{
			nums: []int{3, 4, 9, 1, 3, 9, 5},
			key:  9,
			k:    1,
			want: []int{1, 2, 3, 4, 5, 6},
		},
		{
			nums: []int{2, 2, 2, 2, 2},
			key:  2,
			k:    2,
			want: []int{0, 1, 2, 3, 4},
		},
	}
	for i, test := range tests {
		got := findKDistantIndices(test.nums, test.key, test.k)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
