package leetcode

import (
	"testing"
)

func TestLC3195Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want int
	}{
		{
			grid: [][]int{{0, 1, 0}, {1, 0, 1}},
			want: 6,
		},
		{
			grid: [][]int{{1, 0}, {0, 0}},
			want: 1,
		},
	}
	for i, test := range tests {
		got := minimumArea(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
