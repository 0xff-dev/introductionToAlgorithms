package leetcode

import (
	"testing"
)

func TestLC3970Examples(t *testing.T) {
	tests := []struct {
		n      int
		edges  [][]int
		labels string
		k      int
		want   int
	}{
		{
			n:      3,
			edges:  [][]int{{0, 1, 1}, {1, 2, 1}, {0, 2, 3}},
			labels: "aab",
			k:      1,
			want:   3,
		},
		{
			n:      3,
			edges:  [][]int{{0, 1, 1}, {1, 2, 1}, {0, 2, 3}},
			labels: "aab",
			k:      2,
			want:   2,
		},
		{
			n:      3,
			edges:  [][]int{{0, 1, 1}, {1, 2, 1}},
			labels: "aaa",
			k:      2,
			want:   -1,
		},
	}
	for i, test := range tests {
		got := shortestPath(test.n, test.edges, test.labels, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
