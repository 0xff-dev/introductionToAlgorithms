package backtracking

import "testing"

func TestCountNQueens(t *testing.T) {
	for _, test := range []struct{ n, want int }{{0, 1}, {2, 0}, {4, 2}, {8, 92}} {
		if got := CountNQueens(test.n); got != test.want {
			t.Errorf("CountNQueens(%d) = %d, want %d", test.n, got, test.want)
		}
	}
}
