package leetcode

import (
	"slices"
	"testing"
)

func TestLC3607Examples(t *testing.T) {
	for i, test := range []struct {
		c           int
		connections [][]int
		queries     [][]int
		want        []int
	}{
		{
			c:           5,
			connections: [][]int{{1, 2}, {2, 3}, {3, 4}, {4, 5}},
			queries:     [][]int{{1, 3}, {2, 1}, {1, 1}, {2, 2}, {1, 2}},
			want:        []int{3, 2, 3},
		},
		{
			c:           3,
			connections: [][]int{},
			queries:     [][]int{{1, 1}, {2, 1}, {1, 1}},
			want:        []int{1, -1},
		},
	} {
		got := processQueries3607(test.c, test.connections, test.queries)
		want := test.want
		if !slices.Equal(got, want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, want)
		}
	}
}
