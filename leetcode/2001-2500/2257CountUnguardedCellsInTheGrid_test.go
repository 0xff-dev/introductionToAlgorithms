package leetcode

import (
	"testing"
)

func TestLC2257Examples(t *testing.T) {
	tests := []struct {
		m      int
		n      int
		guards [][]int
		walls  [][]int
		want   int
	}{
		{
			m:      4,
			n:      6,
			guards: [][]int{{0, 0}, {1, 1}, {2, 3}},
			walls:  [][]int{{0, 1}, {2, 2}, {1, 4}},
			want:   7,
		},
		{
			m:      3,
			n:      3,
			guards: [][]int{{1, 1}},
			walls:  [][]int{{0, 1}, {1, 0}, {2, 1}, {1, 2}},
			want:   4,
		},
	}
	for i, test := range tests {
		got := countUnguarded(test.m, test.n, test.guards, test.walls)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
