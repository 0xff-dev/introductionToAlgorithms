package leetcode

import (
	"slices"
	"testing"
)

func TestLC3160Examples(t *testing.T) {
	tests := []struct {
		limit   int
		queries [][]int
		want    []int
	}{
		{
			limit:   4,
			queries: [][]int{{1, 4}, {2, 5}, {1, 3}, {3, 4}},
			want:    []int{1, 2, 2, 3},
		},
		{
			limit:   4,
			queries: [][]int{{0, 1}, {1, 2}, {2, 2}, {3, 4}, {4, 5}},
			want:    []int{1, 2, 2, 3, 4},
		},
	}
	for i, test := range tests {
		got := queryResults(test.limit, test.queries)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
