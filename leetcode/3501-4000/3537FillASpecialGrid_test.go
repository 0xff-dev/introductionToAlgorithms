package leetcode

import (
	"slices"
	"testing"
)

func TestLC3537Examples(t *testing.T) {
	tests := []struct {
		n    int
		want [][]int
	}{
		{
			n:    0,
			want: [][]int{{0}},
		},
		{
			n:    1,
			want: [][]int{{3, 0}, {2, 1}},
		},
		{
			n:    2,
			want: [][]int{{15, 12, 3, 0}, {14, 13, 2, 1}, {11, 8, 7, 4}, {10, 9, 6, 5}},
		},
	}
	for i, test := range tests {
		got := specialGrid(test.n)
		if !slices.EqualFunc(got, test.want, slices.Equal[[]int]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
