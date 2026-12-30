package leetcode

import (
	"testing"
)

func TestLC3197Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want int
	}{
		{
			grid: [][]int{{1, 0, 1}, {1, 1, 1}},
			want: 5,
		},
		{
			grid: [][]int{{1, 0, 1, 0}, {0, 1, 0, 1}},
			want: 5,
		},
	}
	for i, test := range tests {
		got := minimumSum(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
