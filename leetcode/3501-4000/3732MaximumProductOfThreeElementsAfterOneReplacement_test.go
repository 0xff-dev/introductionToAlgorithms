package leetcode

import (
	"testing"
)

func TestLC3732Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int64
	}{
		{
			nums: []int{-5, 7, 0},
			want: 3500000,
		},
		{
			nums: []int{-4, -2, -1, -3},
			want: 1200000,
		},
		{
			nums: []int{0, 10, 0},
			want: 0,
		},
	}
	for i, test := range tests {
		got := maxProduct3732(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
