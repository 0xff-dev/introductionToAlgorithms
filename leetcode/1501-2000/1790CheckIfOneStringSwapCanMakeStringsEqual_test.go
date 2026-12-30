package leetcode

import (
	"testing"
)

func TestLC1790Examples(t *testing.T) {
	tests := []struct {
		s1   string
		s2   string
		want bool
	}{
		{
			s1:   "bank",
			s2:   "kanb",
			want: true,
		},
		{
			s1:   "attack",
			s2:   "defend",
			want: false,
		},
		{
			s1:   "kelb",
			s2:   "kelb",
			want: true,
		},
	}
	for i, test := range tests {
		got := areAlmostEqual(test.s1, test.s2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
