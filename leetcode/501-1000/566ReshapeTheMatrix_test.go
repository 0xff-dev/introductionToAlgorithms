package leetcode

import (
	"slices"
	"testing"
)

func TestLC566Examples(t *testing.T) {
	tests := []struct {
		mat  [][]int
		r    int
		c    int
		want [][]int
	}{
		{
			mat:  [][]int{{1, 2}, {3, 4}},
			r:    1,
			c:    4,
			want: [][]int{{1, 2, 3, 4}},
		},
		{
			mat:  [][]int{{1, 2}, {3, 4}},
			r:    2,
			c:    4,
			want: [][]int{{1, 2}, {3, 4}},
		},
	}
	for i, test := range tests {
		got := matrixReshape(test.mat, test.r, test.c)
		if !slices.EqualFunc(got, test.want, slices.Equal[[]int]) {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
