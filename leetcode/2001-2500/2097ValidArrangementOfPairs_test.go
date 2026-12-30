package leetcode

import (
	"slices"
	"testing"
)

func TestLC2097Examples(t *testing.T) {
	tests := []struct {
		pairs [][]int
		want  [][]int
	}{
		{
			pairs: [][]int{{5, 1}, {4, 5}, {11, 9}, {9, 4}},
			want:  [][]int{{11, 9}, {9, 4}, {4, 5}, {5, 1}},
		},
		{
			pairs: [][]int{{1, 3}, {3, 2}, {2, 1}},
			want:  [][]int{{1, 3}, {3, 2}, {2, 1}},
		},
		{
			pairs: [][]int{{1, 2}, {1, 3}, {2, 1}},
			want:  [][]int{{1, 2}, {2, 1}, {1, 3}},
		},
	}
	for i, test := range tests {
		got := validArrangement(test.pairs)
		if !slices.EqualFunc(got, test.want, slices.Equal[[]int]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
