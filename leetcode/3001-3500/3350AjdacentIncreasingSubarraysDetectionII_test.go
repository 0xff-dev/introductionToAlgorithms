package leetcode

import (
	"testing"
)

func TestLC3350Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{2, 5, 7, 8, 9, 2, 3, 4, 3, 1},
			want: 3,
		},
		{
			nums: []int{1, 2, 3, 4, 4, 4, 4, 5, 6, 7},
			want: 2,
		},
	}
	for i, test := range tests {
		got := maxIncreasingSubarrays(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
