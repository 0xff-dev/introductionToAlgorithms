package leetcode

import (
	"testing"
)

func TestLC3090Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "bcbbbcba",
			want: 4,
		},
		{
			s:    "aaaa",
			want: 2,
		},
	}
	for i, test := range tests {
		got := maximumLengthSubstring(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
