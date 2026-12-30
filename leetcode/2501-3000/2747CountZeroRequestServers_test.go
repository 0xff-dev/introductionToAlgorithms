package leetcode

import (
	"slices"
	"testing"
)

func TestLC2747Examples(t *testing.T) {
	tests := []struct {
		n       int
		logs    [][]int
		x       int
		queries []int
		want    []int
	}{
		{
			n:       3,
			logs:    [][]int{{1, 3}, {2, 6}, {1, 5}},
			x:       5,
			queries: []int{10, 11},
			want:    []int{1, 2},
		},
		{
			n:       3,
			logs:    [][]int{{2, 4}, {2, 1}, {1, 2}, {3, 1}},
			x:       2,
			queries: []int{3, 4},
			want:    []int{0, 1},
		},
	}
	for i, test := range tests {
		got := countServers2747(test.n, test.logs, test.x, test.queries)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
