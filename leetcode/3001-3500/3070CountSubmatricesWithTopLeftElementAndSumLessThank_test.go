package leetcode

import (
	"testing"
)

func TestLC3070Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		k    int
		want int
	}{
		{
			grid: [][]int{{7, 6, 3}, {6, 6, 1}},
			k:    18,
			want: 4,
		},
		{
			grid: [][]int{{7, 2, 9}, {1, 5, 0}, {2, 6, 6}},
			k:    20,
			want: 6,
		},
	}
	for i, test := range tests {
		got := countSubmatrices(test.grid, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
