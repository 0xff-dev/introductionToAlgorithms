package leetcode

import (
	"slices"
	"testing"
)

func TestLC3373Examples(t *testing.T) {
	tests := []struct {
		edges1 [][]int
		edges2 [][]int
		want   []int
	}{
		{
			edges1: [][]int{{0, 1}, {0, 2}, {2, 3}, {2, 4}},
			edges2: [][]int{{0, 1}, {0, 2}, {0, 3}, {2, 7}, {1, 4}, {4, 5}, {4, 6}},
			want:   []int{8, 7, 7, 8, 8},
		},
		{
			edges1: [][]int{{0, 1}, {0, 2}, {0, 3}, {0, 4}},
			edges2: [][]int{{0, 1}, {1, 2}, {2, 3}},
			want:   []int{3, 6, 6, 6, 6},
		},
	}
	for i, test := range tests {
		got := maxTargetNodes3373(test.edges1, test.edges2)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
