package leetcode

import (
	"testing"
)

func TestLC2124Examples(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{
			s:    "aaabbb",
			want: true,
		},
		{
			s:    "abab",
			want: false,
		},
		{
			s:    "bbb",
			want: true,
		},
	}
	for i, test := range tests {
		got := checkString(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
