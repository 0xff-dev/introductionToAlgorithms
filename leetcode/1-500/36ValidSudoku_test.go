package leetcode

import "testing"

func TestIsValidSudoku(t *testing.T) {
	for _, test := range []struct {
		name     string
		row, col int
		value    byte
		want     bool
	}{
		{"empty", 0, 0, '.', true},
		{"row conflict", 0, 4, '5', false},
		{"column conflict", 4, 0, '5', false},
		{"box conflict", 1, 1, '5', false},
		{"different row, column and box", 4, 4, '5', true},
	} {
		t.Run(test.name, func(t *testing.T) {
			board := sudokuBoard("5........", ".........", ".........", ".........", ".........", ".........", ".........", ".........", ".........")
			board[test.row][test.col] = test.value
			if got := isValidSudoku(board); got != test.want {
				t.Fatalf("isValidSudoku = %t, want %t", got, test.want)
			}
		})
	}
}

func sudokuBoard(rows ...string) [][]byte {
	board := make([][]byte, len(rows))
	for i, row := range rows {
		board[i] = []byte(row)
	}
	return board
}
