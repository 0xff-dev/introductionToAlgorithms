package leetcode

import (
	"testing"
)

func TestLC1546Examples(t *testing.T) {
	tests := []struct {
		nums   []int
		target int
		want   int
	}{
		{
			nums:   []int{1, 1, 1, 1, 1},
			target: 2,
			want:   2,
		},
		{
			nums:   []int{-1, 3, 5, 1, 4, 2, -9},
			target: 6,
			want:   2,
		},
	}
	for i, test := range tests {
		got := maxNonOverlapping(test.nums, test.target)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
