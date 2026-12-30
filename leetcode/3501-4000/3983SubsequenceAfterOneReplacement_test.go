package leetcode

import (
	"testing"
)

func TestLC3983Examples(t *testing.T) {
	tests := []struct {
		s    string
		t    string
		want bool
	}{
		{
			s:    "cat",
			t:    "chat",
			want: true,
		},
		{
			s:    "plane",
			t:    "apple",
			want: false,
		},
	}
	for i, test := range tests {
		got := canMakeSubsequence3983(test.s, test.t)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
