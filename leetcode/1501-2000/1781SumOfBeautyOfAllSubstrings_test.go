package leetcode

import (
	"testing"
)

func TestLC1781Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "aabcb",
			want: 5,
		},
		{
			s:    "aabcbaa",
			want: 17,
		},
	}
	for i, test := range tests {
		got := beautySum(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
