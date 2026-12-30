package leetcode

import (
	"slices"
	"testing"
)

func TestLC3243Examples(t *testing.T) {
	tests := []struct {
		n       int
		queries [][]int
		want    []int
	}{
		{
			n:       5,
			queries: [][]int{{2, 4}, {0, 2}, {0, 4}},
			want:    []int{3, 2, 1},
		},
		{
			n:       4,
			queries: [][]int{{0, 3}, {0, 2}},
			want:    []int{1, 1},
		},
	}
	for i, test := range tests {
		got := shortestDistanceAfterQueries(test.n, test.queries)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
