package leetcode

import (
	"testing"
)

func TestLC2840Examples(t *testing.T) {
	tests := []struct {
		s1   string
		s2   string
		want bool
	}{
		{
			s1:   "abcdba",
			s2:   "cabdab",
			want: true,
		},
		{
			s1:   "abe",
			s2:   "bea",
			want: false,
		},
	}
	for i, test := range tests {
		got := checkStrings(test.s1, test.s2)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
