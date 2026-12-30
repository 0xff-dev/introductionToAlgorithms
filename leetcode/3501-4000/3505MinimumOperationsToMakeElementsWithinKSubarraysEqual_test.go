package leetcode

import (
	"testing"
)

func TestLC3505Examples(t *testing.T) {
	tests := []struct {
		nums []int
		x    int
		k    int
		want int64
	}{
		{
			nums: []int{5, -2, 1, 3, 7, 3, 6, 4, -1},
			x:    3,
			k:    2,
			want: 8,
		},
		{
			nums: []int{9, -2, -2, -2, 1, 5},
			x:    2,
			k:    2,
			want: 3,
		},
	}
	for i, test := range tests {
		got := minOperations3505(test.nums, test.x, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
