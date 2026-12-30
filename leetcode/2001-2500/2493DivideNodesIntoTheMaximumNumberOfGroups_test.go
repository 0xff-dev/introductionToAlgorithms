package leetcode

import (
	"testing"
)

func TestLC2493Examples(t *testing.T) {
	tests := []struct {
		n     int
		edges [][]int
		want  int
	}{
		{
			n:     6,
			edges: [][]int{{1, 2}, {1, 4}, {1, 5}, {2, 6}, {2, 3}, {4, 6}},
			want:  4,
		},
		{
			n:     3,
			edges: [][]int{{1, 2}, {2, 3}, {3, 1}},
			want:  -1,
		},
	}
	for i, test := range tests {
		got := magnificentSets(test.n, test.edges)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
