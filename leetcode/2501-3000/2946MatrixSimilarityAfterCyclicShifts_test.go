package leetcode

import (
	"testing"
)

func TestLC2946Examples(t *testing.T) {
	tests := []struct {
		mat  [][]int
		k    int
		want bool
	}{
		{
			mat:  [][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}},
			k:    4,
			want: false,
		},
		{
			mat:  [][]int{{1, 2, 1, 2}, {5, 5, 5, 5}, {6, 3, 6, 3}},
			k:    2,
			want: true,
		},
		{
			mat:  [][]int{{2, 2}, {2, 2}},
			k:    3,
			want: true,
		},
	}
	for i, test := range tests {
		got := areSimilar(test.mat, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
