package leetcode

import (
	"testing"
)

func TestLC862Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{1},
			k:    1,
			want: 1,
		},
		{
			nums: []int{1, 2},
			k:    4,
			want: -1,
		},
		{
			nums: []int{2, -1, 2},
			k:    3,
			want: 3,
		},
	}
	for i, test := range tests {
		got := shortestSubarray(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
