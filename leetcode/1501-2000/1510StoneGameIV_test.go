package leetcode

import (
	"testing"
)

func TestLC1510Examples(t *testing.T) {
	tests := []struct {
		n    int
		want bool
	}{
		{
			n:    1,
			want: true,
		},
		{
			n:    2,
			want: false,
		},
		{
			n:    4,
			want: true,
		},
	}
	for i, test := range tests {
		got := winnerSquareGame(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
