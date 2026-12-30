package leetcode

import (
	"testing"
)

func TestLC3420Examples(t *testing.T) {
	tests := []struct {
		nums []int
		k    int
		want int64
	}{
		{
			nums: []int{6, 3, 1, 2, 4, 4},
			k:    7,
			want: 17,
		},
		{
			nums: []int{6, 3, 1, 3, 6},
			k:    4,
			want: 12,
		},
	}
	for i, test := range tests {
		got := countNonDecreasingSubarrays(test.nums, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
