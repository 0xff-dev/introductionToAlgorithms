package leetcode

import (
	"testing"
)

func TestLC698Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want bool
	}{
		{
			nums: []int{4, 3, 2, 3, 5, 2, 1},
			k:    4,
			want: true,
		},
		{
			nums: []int{1, 2, 3, 4},
			k:    3,
			want: false,
		},
	}
	for i, test := range tests {
		got := canPartitionKSubsets(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
