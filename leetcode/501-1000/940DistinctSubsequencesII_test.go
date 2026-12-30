package leetcode

import (
	"testing"
)

func TestLC940Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "abc",
			want: 7,
		},
		{
			s:    "aba",
			want: 6,
		},
		{
			s:    "aaa",
			want: 3,
		},
	}
	for i, test := range tests {
		got := distinctSubseqII(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
