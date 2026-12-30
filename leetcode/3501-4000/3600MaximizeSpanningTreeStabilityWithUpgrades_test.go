package leetcode

import "testing"

func TestLC3600Examples(t *testing.T) {
	for i, test := range []struct {
		n     int
		edges [][]int
		k     int
		want  int
	}{
		{
			n:     3,
			edges: [][]int{{0, 1, 2, 1}, {1, 2, 3, 0}},
			k:     1,
			want:  2,
		},
		{
			n:     3,
			edges: [][]int{{0, 1, 4, 0}, {1, 2, 3, 0}, {0, 2, 1, 0}},
			k:     2,
			want:  6,
		},
		{
			n:     3,
			edges: [][]int{{0, 1, 1, 1}, {1, 2, 1, 1}, {2, 0, 1, 1}},
			k:     0,
			want:  -1,
		},
	} {
		got := maxStability(test.n, test.edges, test.k)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
