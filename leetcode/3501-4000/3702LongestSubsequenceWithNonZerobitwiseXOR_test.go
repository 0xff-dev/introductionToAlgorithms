package leetcode

import (
	"testing"
)

func TestLC3702Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 3},
			want: 2,
		},
		{
			nums: []int{2, 3, 4},
			want: 3,
		},
	}
	for i, test := range tests {
		got := longestSubsequence3702(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
