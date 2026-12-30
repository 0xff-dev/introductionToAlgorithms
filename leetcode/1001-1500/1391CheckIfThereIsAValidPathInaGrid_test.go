package leetcode

import (
	"testing"
)

func TestLC1391Examples(t *testing.T) {
	tests := []struct {
		grid [][]int
		want bool
	}{
		{
			grid: [][]int{{2, 4, 3}, {6, 5, 2}},
			want: true,
		},
		{
			grid: [][]int{{1, 2, 1}, {1, 2, 1}},
			want: false,
		},
		{
			grid: [][]int{{1, 1, 2}},
			want: false,
		},
	}
	for i, test := range tests {
		got := hasValidPath(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
