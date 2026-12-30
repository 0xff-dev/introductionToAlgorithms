package leetcode

import (
	"testing"
)

func TestLC2290Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want int
	}{
		{
			grid: [][]int{{0, 1, 1}, {1, 1, 0}, {1, 1, 0}},
			want: 2,
		},
		{
			grid: [][]int{{0, 1, 0, 0, 0}, {0, 1, 0, 1, 0}, {0, 0, 0, 1, 0}},
			want: 0,
		},
	}
	for i, test := range tests {
		got := minimumObstacles(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
