package leetcode

import (
	"testing"
)

func TestLC764Examples(t *testing.T) {
	tests := []struct {
		n     int
		mines [][]int
		want  int
	}{
		{
			n:     5,
			mines: [][]int{{4, 2}},
			want:  2,
		},
		{
			n:     1,
			mines: [][]int{{0, 0}},
			want:  0,
		},
	}
	for i, test := range tests {
		got := orderOfLargestPlusSign(test.n, test.mines)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
