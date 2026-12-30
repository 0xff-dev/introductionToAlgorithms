package leetcode

import (
	"testing"
)

func TestLC3872Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{9, 7, 5, 10, 1},
			want: 5,
		},
		{
			nums: []int{1, 2, 6, 7},
			want: 3,
		},
	}
	for i, test := range tests {
		got := longestArithmetic(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
