package leetcode

import (
	"slices"
	"testing"
)

func TestLC1878Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want []int
	}{
		{
			grid: [][]int{{3, 4, 5, 1, 3}, {3, 3, 4, 2, 3}, {20, 30, 200, 40, 10}, {1, 5, 5, 4, 1}, {4, 3, 2, 2, 5}},
			want: []int{228, 216, 211},
		},
		{
			grid: [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}},
			want: []int{20, 9, 8},
		},
		{
			grid: [][]int{{7, 7, 7}},
			want: []int{7},
		},
	}
	for i, test := range tests {
		got := getBiggestThree(test.grid)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
