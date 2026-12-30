package leetcode

import (
	"testing"
)

func TestLC1722Examples(t *testing.T) {
	tests := []struct {
		source       []int
		target       []int
		allowedSwaps [][]int
		want         int
	}{
		{
			source:       []int{1, 2, 3, 4},
			target:       []int{2, 1, 4, 5},
			allowedSwaps: [][]int{{0, 1}, {2, 3}},
			want:         1,
		},
		{
			source:       []int{1, 2, 3, 4},
			target:       []int{1, 3, 2, 4},
			allowedSwaps: [][]int{},
			want:         2,
		},
		{
			source:       []int{5, 1, 2, 4, 3},
			target:       []int{1, 5, 4, 2, 3},
			allowedSwaps: [][]int{{0, 4}, {4, 2}, {1, 3}, {1, 4}},
			want:         0,
		},
	}
	for i, test := range tests {
		got := minimumHammingDistance(test.source, test.target, test.allowedSwaps)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
