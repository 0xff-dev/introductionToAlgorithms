package leetcode

import (
	"testing"
)

func TestLC1625Examples(t *testing.T) {
	tests := []struct {
		s    string
		a    int
		b    int
		want string
	}{
		{
			s:    "5525",
			a:    9,
			b:    2,
			want: "2050",
		},
		{
			s:    "74",
			a:    5,
			b:    1,
			want: "24",
		},
		{
			s:    "0011",
			a:    4,
			b:    2,
			want: "0011",
		},
	}
	for i, test := range tests {
		got := findLexSmallestString(test.s, test.a, test.b)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
