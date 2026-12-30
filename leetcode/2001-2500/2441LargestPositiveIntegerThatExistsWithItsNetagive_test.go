package leetcode

import (
	"testing"
)

func TestLC2441Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{-1, 2, -3, 3},
			want: 3,
		},
		{
			nums: []int{-1, 10, 6, 7, -7, 1},
			want: 7,
		},
		{
			nums: []int{-10, 8, 6, 7, -2, -3},
			want: -1,
		},
	}
	for i, test := range tests {
		got := findMaxK(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
