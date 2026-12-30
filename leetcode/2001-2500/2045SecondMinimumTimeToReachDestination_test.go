package leetcode

import "testing"

func TestLC2045Examples(t *testing.T) {
	for i, test := range []struct {
		n      int
		edges  [][]int
		time   int
		change int
		want   int
	}{
		{
			n:      5,
			edges:  [][]int{{1, 2}, {1, 3}, {1, 4}, {3, 4}, {4, 5}},
			time:   3,
			change: 5,
			want:   13,
		},
		{
			n:      2,
			edges:  [][]int{{1, 2}},
			time:   3,
			change: 2,
			want:   11,
		},
	} {
		got := secondMinimum(test.n, test.edges, test.time, test.change)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
