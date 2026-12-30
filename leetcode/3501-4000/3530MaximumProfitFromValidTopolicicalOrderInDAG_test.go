package leetcode

import "testing"

func TestLC3530Examples(t *testing.T) {
	for i, test := range []struct {
		n     int
		edges [][]int
		score []int
		want  int
	}{
		{
			n:     2,
			edges: [][]int{{0, 1}},
			score: []int{2, 3},
			want:  8,
		},
		{
			n:     3,
			edges: [][]int{{0, 1}, {0, 2}},
			score: []int{1, 6, 3},
			want:  25,
		},
	} {
		got := maxProfit3530(test.n, test.edges, test.score)
		want := test.want
		if got != want {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
