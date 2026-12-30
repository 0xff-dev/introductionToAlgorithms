package leetcode

import (
	"testing"
)

func TestLC3225Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want int64
	}{
		{
			grid: [][]int{{0, 0, 0, 0, 0}, {0, 0, 3, 0, 0}, {0, 1, 0, 0, 0}, {5, 0, 0, 3, 0}, {0, 0, 0, 0, 2}},
			want: 11,
		},
		{
			grid: [][]int{{10, 9, 0, 0, 15}, {7, 1, 0, 8, 0}, {5, 20, 0, 11, 0}, {0, 0, 0, 1, 2}, {8, 12, 1, 10, 3}},
			want: 94,
		},
	}
	for i, test := range tests {
		got := maximumScore3225(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
