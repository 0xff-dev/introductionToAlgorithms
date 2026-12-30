package leetcode

import (
	"testing"
)

func TestLC3734Examples(t *testing.T) {
	tests := []struct {
		s      string
		target string
		want   string
	}{
		{
			s:      "baba",
			target: "abba",
			want:   "baab",
		},
		{
			s:      "baba",
			target: "bbaa",
			want:   "",
		},
		{
			s:      "abc",
			target: "abb",
			want:   "",
		},
		{
			s:      "aac",
			target: "abb",
			want:   "aca",
		},
	}
	for i, test := range tests {
		got := lexPalindromicPermutation3734(test.s, test.target)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
