package leetcode

import (
	"testing"
)

func TestLC2419Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 3, 3, 2, 2},
			want: 2,
		},
		{
			nums: []int{1, 2, 3, 4},
			want: 1,
		},
	}
	for i, test := range tests {
		got := longestSubarray2419(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
