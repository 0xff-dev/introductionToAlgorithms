package leetcode

import (
	"testing"
)

func TestLC697Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 2, 2, 3, 1},
			want: 2,
		},
		{
			nums: []int{1, 2, 2, 3, 1, 4, 2},
			want: 6,
		},
	}
	for i, test := range tests {
		got := findShortestSubArray(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
