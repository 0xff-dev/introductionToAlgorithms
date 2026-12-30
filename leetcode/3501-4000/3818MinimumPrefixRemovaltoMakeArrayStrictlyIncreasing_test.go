package leetcode

import (
	"testing"
)

func TestLC3818Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, -1, 2, 3, 3, 4, 5},
			want: 4,
		},
		{
			nums: []int{4, 3, -2, -5},
			want: 3,
		},
		{
			nums: []int{1, 2, 3, 4},
			want: 0,
		},
	}
	for i, test := range tests {
		got := minimumPrefixLength(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
