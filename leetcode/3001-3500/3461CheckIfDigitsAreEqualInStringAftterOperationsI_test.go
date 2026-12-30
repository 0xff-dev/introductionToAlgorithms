package leetcode

import (
	"testing"
)

func TestLC3461Examples(t *testing.T) {
	tests := []struct {
		s    string
		want bool
	}{
		{
			s:    "3902",
			want: true,
		},
		{
			s:    "34789",
			want: false,
		},
	}
	for i, test := range tests {
		got := hasSameDigits(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
