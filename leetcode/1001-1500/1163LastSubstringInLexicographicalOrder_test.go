package leetcode

import (
	"testing"
)

func TestLC1163Examples(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{
			s:    "abab",
			want: "bab",
		},
		{
			s:    "leetcode",
			want: "tcode",
		},
	}
	for i, test := range tests {
		got := lastSubstring(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
