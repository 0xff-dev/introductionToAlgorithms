package leetcode

import (
	"testing"
)

func TestLC1823Examples(t *testing.T) {
	tests := []struct {
		n    int
		k    int
		want int
	}{
		{
			n:    5,
			k:    2,
			want: 3,
		},
		{
			n:    6,
			k:    5,
			want: 1,
		},
	}
	for i, test := range tests {
		got := findTheWinner(test.n, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
