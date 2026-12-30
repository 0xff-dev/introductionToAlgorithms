package leetcode

import (
	"testing"
)

func TestLC2414Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "abacaba",
			want: 2,
		},
		{
			s:    "abcde",
			want: 5,
		},
	}
	for i, test := range tests {
		got := longestContinuousSubstring(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
