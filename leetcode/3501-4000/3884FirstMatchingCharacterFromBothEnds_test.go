package leetcode

import (
	"testing"
)

func TestLC3884Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "abcacbd",
			want: 1,
		},
		{
			s:    "abc",
			want: 1,
		},
		{
			s:    "abcdab",
			want: -1,
		},
	}
	for i, test := range tests {
		got := firstMatchingIndex(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
