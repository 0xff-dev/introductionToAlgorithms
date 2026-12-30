package leetcode

import (
	"slices"
	"testing"
)

func TestLC3559Examples(t *testing.T) {
	tests := []struct {
		edges   [][]int
		queries [][]int
		want    []int
	}{
		{
			edges:   [][]int{{1, 2}},
			queries: [][]int{{1, 1}, {1, 2}},
			want:    []int{0, 1},
		},
		{
			edges:   [][]int{{1, 2}, {1, 3}, {3, 4}, {3, 5}},
			queries: [][]int{{1, 4}, {3, 4}, {2, 5}},
			want:    []int{2, 1, 4},
		},
	}
	for i, test := range tests {
		got := assignEdgeWeights3559(test.edges, test.queries)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
