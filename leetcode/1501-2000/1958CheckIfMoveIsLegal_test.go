package leetcode

import "testing"

func TestCheckMove(t *testing.T) {
	board := [][]byte{
		[]byte("........"), []byte("........"), []byte("..B....."), []byte("...W...."),
		[]byte(".....WB."), []byte("........"), []byte("........"), []byte("........"),
	}
	for _, test := range []struct {
		row, col int
		color    byte
		want     bool
	}{
		{4, 4, 'B', true},
		{5, 0, 'B', false},
		{0, 0, 'B', false},
		{4, 7, 'W', true},
	} {
		if got := checkMove(board, test.row, test.col, test.color); got != test.want {
			t.Errorf("checkMove(%d, %d, %c) = %t, want %t", test.row, test.col, test.color, got, test.want)
		}
	}
}
