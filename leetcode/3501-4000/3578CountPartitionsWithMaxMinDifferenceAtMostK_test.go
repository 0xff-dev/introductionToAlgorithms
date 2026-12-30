package leetcode

import (
	"testing"
)

func TestLC3578Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int
	}{
		{
			nums: []int{9, 4, 1, 3, 7},
			k:    4,
			want: 6,
		},
		{
			nums: []int{3, 3, 4},
			k:    0,
			want: 2,
		},
	}
	for i, test := range tests {
		got := countPartitions3578(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
