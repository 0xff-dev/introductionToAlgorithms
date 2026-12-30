package leetcode

import (
	"testing"
)

func TestLC2014Examples(t *testing.T) {
	tests := []struct {
		s    string
		k    int
		want string
	}{
		{
			s:    "letsleetcode",
			k:    2,
			want: "let",
		},
		{
			s:    "bb",
			k:    2,
			want: "b",
		},
		{
			s:    "ab",
			k:    2,
			want: "",
		},
	}
	for i, test := range tests {
		got := longestSubsequenceRepeatedK(test.s, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
