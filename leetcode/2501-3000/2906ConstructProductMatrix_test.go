package leetcode

import (
	"slices"
	"testing"
)

func TestLC2906Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want [][]int
	}{
		{
			grid: [][]int{{1, 2}, {3, 4}},
			want: [][]int{{24, 12}, {8, 6}},
		},
		{
			grid: [][]int{{12345}, {2}, {1}},
			want: [][]int{{2}, {0}, {0}},
		},
	}
	for i, test := range tests {
		got := constructProductMatrix(test.grid)
		if !slices.EqualFunc(got, test.want, slices.Equal[[]int]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
