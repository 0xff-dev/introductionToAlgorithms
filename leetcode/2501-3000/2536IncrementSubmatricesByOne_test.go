package leetcode

import (
	"slices"
	"testing"
)

func TestLC2536Examples(t *testing.T) {
	tests := []struct {
		n       int
		queries [][]int
		want    [][]int
	}{
		{
			n:       3,
			queries: [][]int{{1, 1, 2, 2}, {0, 0, 1, 1}},
			want:    [][]int{{1, 1, 0}, {1, 2, 1}, {0, 1, 1}},
		},
		{
			n:       2,
			queries: [][]int{{0, 0, 1, 1}},
			want:    [][]int{{1, 1}, {1, 1}},
		},
	}
	for i, test := range tests {
		got := rangeAddQueries(test.n, test.queries)
		if !slices.EqualFunc(got, test.want, slices.Equal[[]int]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
