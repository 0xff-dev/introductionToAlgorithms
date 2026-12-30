package leetcode

import (
	"testing"
)

func TestLC3286Examples(t *testing.T) {
	tests := []struct {
		grid   [][]int
		health int
		want   bool
	}{
		{
			grid:   [][]int{{0, 1, 0, 0, 0}, {0, 1, 0, 1, 0}, {0, 0, 0, 1, 0}},
			health: 1,
			want:   true,
		},
		{
			grid:   [][]int{{0, 1, 1, 0, 0, 0}, {1, 0, 1, 0, 0, 0}, {0, 1, 1, 1, 0, 1}, {0, 0, 1, 0, 1, 0}},
			health: 3,
			want:   false,
		},
		{
			grid:   [][]int{{1, 1, 1}, {1, 0, 1}, {1, 1, 1}},
			health: 5,
			want:   true,
		},
	}
	for i, test := range tests {
		got := findSafeWalk(test.grid, test.health)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
