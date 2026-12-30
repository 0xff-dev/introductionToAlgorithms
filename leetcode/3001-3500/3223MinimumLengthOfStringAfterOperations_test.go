package leetcode

import (
	"testing"
)

func TestLC3223Examples(t *testing.T) {
	tests := []struct {
		s    string
		want int
	}{
		{
			s:    "abaacbcbb",
			want: 5,
		},
		{
			s:    "aa",
			want: 2,
		},
	}
	for i, test := range tests {
		got := minimumLength3223(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
