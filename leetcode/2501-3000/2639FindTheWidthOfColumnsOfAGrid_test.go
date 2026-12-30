package leetcode

import (
	"slices"
	"testing"
)

func TestLC2639Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want []int
	}{
		{
			grid: [][]int{{1}, {22}, {333}},
			want: []int{3},
		},
		{
			grid: [][]int{{-15, 1, 3}, {15, 7, 12}, {5, 6, -2}},
			want: []int{3, 1, 2},
		},
	}
	for i, test := range tests {
		got := findColumnWidth(test.grid)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
