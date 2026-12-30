package leetcode

import (
	"testing"
)

func TestLC794Examples(t *testing.T) {
	tests := []struct {
		board []string
		want  bool
	}{
		{
			board: []string{"O  ", "   ", "   "},
			want:  false,
		},
		{
			board: []string{"XOX", " X ", "   "},
			want:  false,
		},
		{
			board: []string{"XOX", "O O", "XOX"},
			want:  true,
		},
	}
	for i, test := range tests {
		got := validTicTacToe(test.board)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
