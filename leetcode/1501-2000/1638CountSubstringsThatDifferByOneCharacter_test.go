package leetcode

import (
	"testing"
)

func TestLC1638Examples(t *testing.T) {
	tests := []struct {
		s    string
		t    string
		want int
	}{
		{
			s:    "aba",
			t:    "baba",
			want: 6,
		},
		{
			s:    "ab",
			t:    "bb",
			want: 3,
		},
	}
	for i, test := range tests {
		got := countSubstrings1638(test.s, test.t)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
