package leetcode

import (
	"testing"
)

func TestLC3013Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		dist int
		want int64
	}{
		{
			nums: []int{1, 3, 2, 6, 4, 2},
			k:    3,
			dist: 3,
			want: 5,
		},
		{
			nums: []int{10, 1, 2, 2, 2, 1},
			k:    4,
			dist: 3,
			want: 15,
		},
		{
			nums: []int{10, 8, 18, 9},
			k:    3,
			dist: 1,
			want: 36,
		},
	}
	for i, test := range tests {
		got := minimumCost3013(test.nums, test.k, test.dist)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
