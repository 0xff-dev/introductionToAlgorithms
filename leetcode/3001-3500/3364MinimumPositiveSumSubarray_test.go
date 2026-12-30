package leetcode

import (
	"testing"
)

func TestLC3364Examples(t *testing.T) {
	tests := []struct {
		nums []int
		l    int
		r    int
		want int
	}{
		{
			nums: []int{3, -2, 1, 4},
			l:    2,
			r:    3,
			want: 1,
		},
		{
			nums: []int{-2, 2, -3, 1},
			l:    2,
			r:    3,
			want: -1,
		},
		{
			nums: []int{1, 2, 3, 4},
			l:    2,
			r:    4,
			want: 3,
		},
	}
	for i, test := range tests {
		got := minimumSumSubarray(test.nums, test.l, test.r)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
