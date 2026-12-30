package leetcode

import (
	"testing"
)

func TestLC3546Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want bool
	}{
		{
			grid: [][]int{{1, 4}, {2, 3}},
			want: true,
		},
		{
			grid: [][]int{{1, 3}, {2, 4}},
			want: false,
		},
	}
	for i, test := range tests {
		got := canPartitionGrid(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
