package leetcode

import (
	"testing"
)

func TestLC1895Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want int
	}{
		{
			grid: [][]int{{7, 1, 4, 5, 6}, {2, 5, 1, 6, 4}, {1, 5, 4, 3, 2}, {1, 2, 7, 3, 4}},
			want: 3,
		},
		{
			grid: [][]int{{5, 1, 3, 1}, {9, 3, 3, 1}, {1, 3, 3, 8}},
			want: 2,
		},
	}
	for i, test := range tests {
		got := largestMagicSquare(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
