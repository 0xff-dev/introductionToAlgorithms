package leetcode

import (
	"slices"
	"testing"
)

func TestLC689Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want []int
	}{
		{
			nums: []int{1, 2, 1, 2, 6, 7, 5, 1},
			k:    2,
			want: []int{0, 3, 5},
		},
		{
			nums: []int{1, 2, 1, 2, 1, 2, 1, 2, 1},
			k:    2,
			want: []int{0, 2, 4},
		},
	}
	for i, test := range tests {
		got := maxSumOfThreeSubarrays(test.nums, test.k)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
