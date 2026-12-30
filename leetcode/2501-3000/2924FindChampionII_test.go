package leetcode

import (
	"testing"
)

func TestLC2924Examples(t *testing.T) {
	tests := []struct {
		n     int
		edges [][]int
		want  int
	}{
		{
			n:     3,
			edges: [][]int{{0, 1}, {1, 2}},
			want:  0,
		},
		{
			n:     4,
			edges: [][]int{{0, 2}, {1, 3}, {1, 2}},
			want:  -1,
		},
	}
	for i, test := range tests {
		got := findChampion(test.n, test.edges)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
