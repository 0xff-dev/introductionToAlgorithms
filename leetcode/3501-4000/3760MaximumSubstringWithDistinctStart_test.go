package leetcode

import (
	"testing"
)

func TestLC3760Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "abab",
			want: 2,
		},
		{
			s:    "abcd",
			want: 4,
		},
		{
			s:    "aaaa",
			want: 1,
		},
	}
	for i, test := range tests {
		got := maxDistinct(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
