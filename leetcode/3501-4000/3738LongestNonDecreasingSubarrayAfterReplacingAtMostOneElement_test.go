package leetcode

import (
	"testing"
)

func TestLC3738Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 3, 1, 2},
			want: 4,
		},
		{
			nums: []int{2, 2, 2, 2, 2},
			want: 5,
		},
	}
	for i, test := range tests {
		got := longestSubarray3738(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
