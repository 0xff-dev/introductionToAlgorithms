package leetcode

import (
	"testing"
)

func TestLC908Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{1},
			k:    0,
			want: 0,
		},
		{
			nums: []int{0, 10},
			k:    2,
			want: 6,
		},
		{
			nums: []int{1, 3, 6},
			k:    3,
			want: 0,
		},
	}
	for i, test := range tests {
		got := smallestRangeI(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
