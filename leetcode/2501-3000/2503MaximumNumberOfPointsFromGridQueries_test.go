package leetcode

import (
	"slices"
	"testing"
)

func TestLC2503Examples(t *testing.T) {
	tests := []struct {
		grid    [][]int
		queries []int
		want    []int
	}{
		{
			grid:    [][]int{{1, 2, 3}, {2, 5, 7}, {3, 5, 1}},
			queries: []int{5, 6, 2},
			want:    []int{5, 8, 1},
		},
		{
			grid:    [][]int{{5, 2, 1}, {1, 1, 2}},
			queries: []int{3},
			want:    []int{0},
		},
	}
	for i, test := range tests {
		got := maxPoints2503(test.grid, test.queries)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
