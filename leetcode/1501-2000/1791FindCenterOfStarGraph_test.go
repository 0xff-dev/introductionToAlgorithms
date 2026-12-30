package leetcode

import (
	"testing"
)

func TestLC1791Examples(t *testing.T) {
	tests := []struct {
		edges [][]int
		want  int
	}{
		{
			edges: [][]int{{1, 2}, {2, 3}, {4, 2}},
			want:  2,
		},
		{
			edges: [][]int{{1, 2}, {5, 1}, {1, 3}, {1, 4}},
			want:  1,
		},
	}
	for i, test := range tests {
		got := findCenter(test.edges)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
