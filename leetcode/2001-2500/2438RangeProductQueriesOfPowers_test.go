package leetcode

import (
	"slices"
	"testing"
)

func TestLC2438Examples(t *testing.T) {
	tests := []struct {
		n       int
		queries [][]int
		want    []int
	}{
		{
			n:       15,
			queries: [][]int{{0, 1}, {2, 2}, {0, 3}},
			want:    []int{2, 4, 64},
		},
		{
			n:       2,
			queries: [][]int{{0, 0}},
			want:    []int{2},
		},
	}
	for i, test := range tests {
		got := productQueries(test.n, test.queries)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
