package leetcode

import (
	"testing"
)

func TestLC3720Examples(t *testing.T) {
	tests := []struct {
		s      string
		target string
		want   string
	}{
		{
			s:      "abc",
			target: "bba",
			want:   "bca",
		},
		{
			s:      "leet",
			target: "code",
			want:   "eelt",
		},
		{
			s:      "baba",
			target: "bbaa",
			want:   "",
		},
	}
	for i, test := range tests {
		got := lexGreaterPermutation(test.s, test.target)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
