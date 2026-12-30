package leetcode

import (
	"testing"
)

func TestLC3558Examples(t *testing.T) {
	tests := []struct {
		edges [][]int
		want  int
	}{
		{
			edges: [][]int{{1, 2}},
			want:  1,
		},
		{
			edges: [][]int{{1, 2}, {1, 3}, {3, 4}, {3, 5}},
			want:  2,
		},
	}
	for i, test := range tests {
		got := assignEdgeWeights(test.edges)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
