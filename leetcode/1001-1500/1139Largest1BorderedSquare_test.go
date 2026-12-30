package leetcode

import (
	"testing"
)

func TestLC1139Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want int
	}{
		{
			grid: [][]int{{1, 1, 1}, {1, 0, 1}, {1, 1, 1}},
			want: 9,
		},
		{
			grid: [][]int{{1, 1, 0, 0}},
			want: 1,
		},
	}
	for i, test := range tests {
		got := largest1BorderedSquare(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
