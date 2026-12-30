package leetcode

import (
	"testing"
)

func TestLC1221Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "RLRRLLRLRL",
			want: 4,
		},
		{
			s:    "RLRRRLLRLL",
			want: 2,
		},
		{
			s:    "LLLLRRRR",
			want: 1,
		},
	}
	for i, test := range tests {
		got := balancedStringSplit(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
