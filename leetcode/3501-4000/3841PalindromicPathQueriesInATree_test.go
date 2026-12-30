package leetcode

import (
	"slices"
	"testing"
)

func TestLC3841Examples(t *testing.T) {
	tests := []struct {
		n       int
		edges   [][]int
		s       string
		queries []string
		want    []bool
	}{
		{
			n:       3,
			edges:   [][]int{{0, 1}, {1, 2}},
			s:       "aac",
			queries: []string{"query 0 2", "update 1 b", "query 0 2"},
			want:    []bool{true, false},
		},
		{
			n:       4,
			edges:   [][]int{{0, 1}, {0, 2}, {0, 3}},
			s:       "abca",
			queries: []string{"query 1 2", "update 0 b", "query 2 3", "update 3 a", "query 1 3"},
			want:    []bool{false, false, true},
		},
	}
	for i, test := range tests {
		got := palindromePath(test.n, test.edges, test.s, test.queries)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
