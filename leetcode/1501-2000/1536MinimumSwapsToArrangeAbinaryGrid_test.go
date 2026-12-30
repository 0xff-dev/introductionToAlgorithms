package leetcode

import (
	"testing"
)

func TestLC1536Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want int
	}{
		{
			grid: [][]int{{0, 0, 1}, {1, 1, 0}, {1, 0, 0}},
			want: 3,
		},
		{
			grid: [][]int{{0, 1, 1, 0}, {0, 1, 1, 0}, {0, 1, 1, 0}, {0, 1, 1, 0}},
			want: -1,
		},
		{
			grid: [][]int{{1, 0, 0}, {1, 1, 0}, {1, 1, 1}},
			want: 0,
		},
	}
	for i, test := range tests {
		got := minSwaps1536(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
