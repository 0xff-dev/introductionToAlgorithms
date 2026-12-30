package leetcode

import (
	"testing"
)

func TestLC3719Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{2, 5, 4, 3},
			want: 4,
		},
		{
			nums: []int{3, 2, 2, 5, 4},
			want: 5,
		},
		{
			nums: []int{1, 2, 3, 2},
			want: 3,
		},
	}
	for i, test := range tests {
		got := longestBalanced(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
