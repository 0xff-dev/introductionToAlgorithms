package leetcode

import (
	"testing"
)

func TestLC3708Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 1, 1, 1, 2, 3, 5, 1},
			want: 5,
		},
		{
			nums: []int{5, 2, 7, 9, 16},
			want: 5,
		},
		{
			nums: []int{1000000000, 1000000000, 1000000000},
			want: 2,
		},
	}
	for i, test := range tests {
		got := longestSubarray3708(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
