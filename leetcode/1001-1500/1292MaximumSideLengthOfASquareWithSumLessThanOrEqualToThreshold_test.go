package leetcode

import (
	"testing"
)

func TestLC1292Examples(t *testing.T) {
	tests := []struct {
		mat       [][]int
		threshold int
		want      int
	}{
		{
			mat:       [][]int{{1, 1, 3, 2, 4, 3, 2}, {1, 1, 3, 2, 4, 3, 2}, {1, 1, 3, 2, 4, 3, 2}},
			threshold: 4,
			want:      2,
		},
		{
			mat:       [][]int{{2, 2, 2, 2, 2}, {2, 2, 2, 2, 2}, {2, 2, 2, 2, 2}, {2, 2, 2, 2, 2}, {2, 2, 2, 2, 2}},
			threshold: 1,
			want:      0,
		},
	}
	for i, test := range tests {
		got := maxSideLength(test.mat, test.threshold)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
