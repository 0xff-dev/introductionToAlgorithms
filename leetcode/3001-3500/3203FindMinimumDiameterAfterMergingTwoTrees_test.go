package leetcode

import (
	"testing"
)

func TestLC3203Examples(t *testing.T) {
	tests := []struct {
		edges1 [][]int
		edges2 [][]int
		want   int
	}{
		{
			edges1: [][]int{{0, 1}, {0, 2}, {0, 3}},
			edges2: [][]int{{0, 1}},
			want:   3,
		},
		{
			edges1: [][]int{{0, 1}, {0, 2}, {0, 3}, {2, 4}, {2, 5}, {3, 6}, {2, 7}},
			edges2: [][]int{{0, 1}, {0, 2}, {0, 3}, {2, 4}, {2, 5}, {3, 6}, {2, 7}},
			want:   5,
		},
	}
	for i, test := range tests {
		got := minimumDiameterAfterMerge(test.edges1, test.edges2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
