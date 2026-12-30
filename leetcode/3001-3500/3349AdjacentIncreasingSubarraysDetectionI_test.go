package leetcode

import (
	"testing"
)

func TestLC3349Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want bool
	}{
		{
			nums: []int{2, 5, 7, 8, 9, 2, 3, 4, 3, 1},
			k:    3,
			want: true,
		},
		{
			nums: []int{1, 2, 3, 4, 4, 4, 4, 5, 6, 7},
			k:    5,
			want: false,
		},
	}
	for i, test := range tests {
		got := hasIncreasingSubarrays(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
