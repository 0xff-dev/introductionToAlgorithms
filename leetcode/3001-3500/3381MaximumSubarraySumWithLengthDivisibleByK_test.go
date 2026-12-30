package leetcode

import (
	"testing"
)

func TestLC3381Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int64
	}{
		{
			nums: []int{1, 2},
			k:    1,
			want: 3,
		},
		{
			nums: []int{-1, -2, -3, -4, -5},
			k:    4,
			want: -10,
		},
		{
			nums: []int{-5, 1, 2, -3, 4},
			k:    2,
			want: 4,
		},
	}
	for i, test := range tests {
		got := maxSubarraySum(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
