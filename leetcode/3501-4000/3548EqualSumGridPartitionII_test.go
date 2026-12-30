package leetcode

import (
	"testing"
)

func TestLC3548Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want bool
	}{
		{
			grid: [][]int{{1, 4}, {2, 3}},
			want: true,
		},
		{
			grid: [][]int{{1, 2}, {3, 4}},
			want: true,
		},
		{
			grid: [][]int{{1, 2, 4}, {2, 3, 5}},
			want: false,
		},
		{
			grid: [][]int{{4, 1, 8}, {3, 2, 6}},
			want: false,
		},
	}
	for i, test := range tests {
		got := canPartitionGrid3548(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
