package leetcode

import (
	"testing"
)

func TestLC2812Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want int
	}{
		{
			grid: [][]int{{1, 0, 0}, {0, 0, 0}, {0, 0, 1}},
			want: 0,
		},
		{
			grid: [][]int{{0, 0, 1}, {0, 0, 0}, {0, 0, 0}},
			want: 2,
		},
		{
			grid: [][]int{{0, 0, 0, 1}, {0, 0, 0, 0}, {0, 0, 0, 0}, {1, 0, 0, 0}},
			want: 2,
		},
	}
	for i, test := range tests {
		got := maximumSafenessFactor(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
