package leetcode

import (
	"testing"
)

func TestLC1749Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, -3, 2, 3, -4},
			want: 5,
		},
		{
			nums: []int{2, -5, 1, -4, 3, -2},
			want: 8,
		},
	}
	for i, test := range tests {
		got := maxAbsoluteSum(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
