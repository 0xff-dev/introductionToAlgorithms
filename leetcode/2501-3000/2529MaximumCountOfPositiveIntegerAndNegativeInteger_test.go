package leetcode

import (
	"testing"
)

func TestLC2529Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{-2, -1, -1, 1, 2, 3},
			want: 3,
		},
		{
			nums: []int{-3, -2, -1, 0, 0, 1, 2},
			want: 3,
		},
		{
			nums: []int{5, 20, 66, 1314},
			want: 4,
		},
	}
	for i, test := range tests {
		got := maximumCount(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
