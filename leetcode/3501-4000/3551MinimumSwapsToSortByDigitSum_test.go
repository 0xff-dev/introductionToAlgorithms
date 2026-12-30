package leetcode

import (
	"testing"
)

func TestLC3551Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{37, 100},
			want: 1,
		},
		{
			nums: []int{22, 14, 33, 7},
			want: 0,
		},
		{
			nums: []int{18, 43, 34, 16},
			want: 2,
		},
	}
	for i, test := range tests {
		got := minSwaps3551(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
