package leetcode

import (
	"testing"
)

func TestLC1760Examples(t *testing.T) {
	tests := []struct {
		nums          []int
		maxOperations int
		want          int
	}{
		{
			nums:          []int{9},
			maxOperations: 2,
			want:          3,
		},
		{
			nums:          []int{2, 4, 8, 2},
			maxOperations: 4,
			want:          2,
		},
	}
	for i, test := range tests {
		got := minimumSize(test.nums, test.maxOperations)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
