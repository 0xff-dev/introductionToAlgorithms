package leetcode

import (
	"slices"
	"testing"
)

func TestLC3501Examples(t *testing.T) {
	tests := []struct {
		s       string
		queries [][]int
		want    []int
	}{
		{
			s:       "01",
			queries: [][]int{{0, 1}},
			want:    []int{1},
		},
		{
			s:       "0100",
			queries: [][]int{{0, 3}, {0, 2}, {1, 3}, {2, 3}},
			want:    []int{4, 3, 1, 1},
		},
		{
			s:       "1000100",
			queries: [][]int{{1, 5}, {0, 6}, {0, 4}},
			want:    []int{6, 7, 2},
		},
		{
			s:       "01010",
			queries: [][]int{{0, 3}, {1, 4}, {1, 3}},
			want:    []int{4, 4, 2},
		},
	}
	for i, test := range tests {
		got := maxActiveSectionsAfterTrade3501(test.s, test.queries)
		if !slices.Equal(got, test.want) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
