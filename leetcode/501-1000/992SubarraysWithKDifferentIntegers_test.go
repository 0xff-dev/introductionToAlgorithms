package leetcode

import (
	"testing"
)

func TestLC992Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{1, 2, 1, 2, 3},
			k:    2,
			want: 7,
		},
		{
			nums: []int{1, 2, 1, 3, 4},
			k:    3,
			want: 3,
		},
	}
	for i, test := range tests {
		got := subarraysWithKDistinct(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
