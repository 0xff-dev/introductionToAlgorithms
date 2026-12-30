package leetcode

import (
	"testing"
)

func TestLC3170Examples(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{
			s:    "aaba*",
			want: "aab",
		},
		{
			s:    "abc",
			want: "abc",
		},
	}
	for i, test := range tests {
		got := clearStars(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
