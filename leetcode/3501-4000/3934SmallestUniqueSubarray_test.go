package leetcode

import (
	"testing"
)

func TestLC3934Examples(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{
			nums: []int{3, 3, 3},
			want: 3,
		},
		{
			nums: []int{2, 1, 2, 3, 3},
			want: 1,
		},
		{
			nums: []int{1, 1, 2, 2, 1},
			want: 2,
		},
	}
	for i, test := range tests {
		got := smallestUniqueSubarray(test.nums)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
