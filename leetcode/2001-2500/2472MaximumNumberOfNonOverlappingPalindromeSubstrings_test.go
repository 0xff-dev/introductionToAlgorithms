package leetcode

import (
	"testing"
)

func TestLC2472Examples(t *testing.T) {
	tests := []struct {
		s    string
		k    int
		want int
	}{
		{
			s:    "abaccdbbd",
			k:    3,
			want: 2,
		},
		{
			s:    "adbcda",
			k:    2,
			want: 0,
		},
	}
	for i, test := range tests {
		got := maxPalindromes(test.s, test.k)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
