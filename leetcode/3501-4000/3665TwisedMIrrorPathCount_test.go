package leetcode

import (
	"testing"
)

func TestLC3665Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want int
	}{
		{
			grid: [][]int{{0, 1, 0}, {0, 0, 1}, {1, 0, 0}},
			want: 5,
		},
		{
			grid: [][]int{{0, 0}, {0, 0}},
			want: 2,
		},
	}
	for i, test := range tests {
		got := uniquePaths3665(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
