package leetcode

import (
	"testing"
)

func TestLC3212Examples(t *testing.T) {
	tests := []struct {
		grid [][]byte
		want int
	}{
		{
			grid: [][]byte{{'X', 'Y', '.'}, {'Y', '.', '.'}},
			want: 3,
		},
		{
			grid: [][]byte{{'X', 'X'}, {'X', 'Y'}},
			want: 0,
		},
		{
			grid: [][]byte{{'.', '.'}, {'.', '.'}},
			want: 0,
		},
	}
	for i, test := range tests {
		got := numberOfSubmatrices(test.grid)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
