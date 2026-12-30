package leetcode

import (
	"testing"
)

func TestLC3650Examples(t *testing.T) {
	tests := []struct {
		n     int
		edges [][]int
		want  int
	}{
		{
			n:     4,
			edges: [][]int{{0, 1, 3}, {3, 1, 1}, {2, 3, 4}, {0, 2, 2}},
			want:  5,
		},
		{
			n:     4,
			edges: [][]int{{0, 2, 1}, {2, 1, 1}, {1, 3, 1}, {2, 3, 3}},
			want:  3,
		},
	}
	for i, test := range tests {
		got := minCost3650(test.n, test.edges)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
