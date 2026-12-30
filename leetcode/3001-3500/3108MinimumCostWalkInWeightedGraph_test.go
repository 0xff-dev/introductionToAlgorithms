package leetcode

import (
	"slices"
	"testing"
)

func TestLC3108Examples(t *testing.T) {
	tests := []struct {
		n     int
		edges [][]int
		query [][]int
		want  []int
	}{
		{
			n:     5,
			edges: [][]int{{0, 1, 7}, {1, 3, 7}, {1, 2, 1}},
			query: [][]int{{0, 3}, {3, 4}},
			want:  []int{1, -1},
		},
		{
			n:     3,
			edges: [][]int{{0, 2, 7}, {0, 1, 15}, {1, 2, 6}, {1, 2, 1}},
			query: [][]int{{1, 2}},
			want:  []int{0},
		},
	}
	for i, test := range tests {
		got := minimumCost3108(test.n, test.edges, test.query)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
