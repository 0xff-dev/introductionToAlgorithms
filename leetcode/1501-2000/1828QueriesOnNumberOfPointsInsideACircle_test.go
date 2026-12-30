package leetcode

import (
	"slices"
	"testing"
)

func TestLC1828Examples(t *testing.T) {
	tests := []struct {
		points  [][]int
		queries [][]int
		want    []int
	}{
		{
			points:  [][]int{{1, 3}, {3, 3}, {5, 3}, {2, 2}},
			queries: [][]int{{2, 3, 1}, {4, 3, 1}, {1, 1, 2}},
			want:    []int{3, 2, 2},
		},
		{
			points:  [][]int{{1, 1}, {2, 2}, {3, 3}, {4, 4}, {5, 5}},
			queries: [][]int{{1, 2, 2}, {2, 2, 2}, {4, 3, 2}, {4, 3, 3}},
			want:    []int{2, 3, 2, 4},
		},
	}
	for i, test := range tests {
		got := countPoints(test.points, test.queries)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
