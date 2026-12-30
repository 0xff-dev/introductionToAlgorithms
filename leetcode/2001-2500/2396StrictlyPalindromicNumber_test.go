package leetcode

import (
	"testing"
)

func TestLC2396Examples(t *testing.T) {
	tests := []struct {
		n    int
		want bool
	}{
		{
			n:    9,
			want: false,
		},
		{
			n:    4,
			want: false,
		},
	}
	for i, test := range tests {
		got := isStrictlyPalindromic(test.n)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
