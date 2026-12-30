package leetcode

import (
	"testing"
)

func TestLC3713Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "abbac",
			want: 4,
		},
		{
			s:    "zzabccy",
			want: 4,
		},
		{
			s:    "aba",
			want: 2,
		},
	}
	for i, test := range tests {
		got := longestBalanced3713(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
