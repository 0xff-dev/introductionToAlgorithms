package leetcode

import (
	"testing"
)

func TestLC2770Examples(t *testing.T) {
	tests := []struct {
		nums   []int
		target int
		want   int
	}{
		{
			nums:   []int{1, 3, 6, 4, 1, 2},
			target: 2,
			want:   3,
		},
		{
			nums:   []int{1, 3, 6, 4, 1, 2},
			target: 3,
			want:   5,
		},
		{
			nums:   []int{1, 3, 6, 4, 1, 2},
			target: 0,
			want:   -1,
		},
	}
	for i, test := range tests {
		got := maximumJumps(test.nums, test.target)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
