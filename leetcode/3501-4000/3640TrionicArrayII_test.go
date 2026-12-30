package leetcode

import (
	"testing"
)

func TestLC3640Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int64
	}{
		{
			nums: []int{0, -2, -1, -3, 0, 2, -1},
			want: -4,
		},
		{
			nums: []int{1, 4, 2, 7},
			want: 14,
		},
	}
	for i, test := range tests {
		got := maxSumTrionic(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
