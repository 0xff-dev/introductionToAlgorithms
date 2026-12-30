package leetcode

import (
	"testing"
)

func TestLC680Examples(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{
			s:    "aba",
			want: true,
		},
		{
			s:    "abca",
			want: true,
		},
		{
			s:    "abc",
			want: false,
		},
	}
	for i, test := range tests {
		got := validPalindrome(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
