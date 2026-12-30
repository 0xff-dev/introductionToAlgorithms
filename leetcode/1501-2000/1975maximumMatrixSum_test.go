package leetcode

import (
	"testing"
)

func TestLC1975Examples(t *testing.T) {
	tests := []struct {
		matrix [][]int
		want   int64
	}{
		{
			matrix: [][]int{{1, -1}, {-1, 1}},
			want:   4,
		},
		{
			matrix: [][]int{{1, 2, 3}, {-1, -2, -3}, {1, 2, 3}},
			want:   16,
		},
	}
	for i, test := range tests {
		got := maxMatrixSum(test.matrix)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
