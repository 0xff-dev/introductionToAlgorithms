package leetcode

import (
	"testing"
)

func TestLC3742Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		k    int
		want int
	}{
		{
			grid: [][]int{{0, 1}, {2, 0}},
			k:    1,
			want: 2,
		},
		{
			grid: [][]int{{0, 1}, {1, 2}},
			k:    1,
			want: -1,
		},
	}
	for i, test := range tests {
		got := maxPathScore(test.grid, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
