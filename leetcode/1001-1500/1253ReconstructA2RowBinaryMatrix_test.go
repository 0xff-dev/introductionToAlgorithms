package leetcode

import (
	"slices"
	"testing"
)

func TestLC1253Examples(t *testing.T) {
	tests := []struct {
		upper  int
		lower  int
		colsum []int
		want   [][]int
	}{
		{
			upper:  2,
			lower:  1,
			colsum: []int{1, 1, 1},
			want:   [][]int{{1, 1, 0}, {0, 0, 1}},
		},
		{
			upper:  2,
			lower:  3,
			colsum: []int{2, 2, 1, 1},
			want:   [][]int{},
		},
		{
			upper:  5,
			lower:  5,
			colsum: []int{2, 1, 2, 0, 1, 0, 1, 2, 0, 1},
			want:   [][]int{{1, 1, 1, 0, 1, 0, 0, 1, 0, 0}, {1, 0, 1, 0, 0, 0, 1, 1, 0, 1}},
		},
	}
	for i, test := range tests {
		got := reconstructMatrix(test.upper, test.lower, test.colsum)
		if !slices.EqualFunc(got, test.want, slices.Equal[[]int]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
