package leetcode

import (
	"testing"
)

func TestLC3105Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{1, 4, 3, 3, 2},
			want: 2,
		},
		{
			nums: []int{3, 3, 3, 3},
			want: 1,
		},
		{
			nums: []int{3, 2, 1},
			want: 3,
		},
	}
	for i, test := range tests {
		got := longestMonotonicSubarray(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
