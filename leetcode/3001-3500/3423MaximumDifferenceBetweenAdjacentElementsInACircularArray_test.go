package leetcode

import (
	"testing"
)

func TestLC3423Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 4},
			want: 3,
		},
		{
			nums: []int{-5, -10, -5},
			want: 5,
		},
	}
	for i, test := range tests {
		got := maxAdjacentDistance(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
