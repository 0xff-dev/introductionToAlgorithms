package leetcode

import (
	"testing"
)

func TestLC3518Examples(t *testing.T) {
	tests := []struct {
		s    string
		k    int
		want string
	}{
		{
			s:    "abba",
			k:    2,
			want: "baab",
		},
		{
			s:    "aa",
			k:    2,
			want: "",
		},
		{
			s:    "bacab",
			k:    1,
			want: "abcba",
		},
	}
	for i, test := range tests {
		got := smallestPalindrome3518(test.s, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
