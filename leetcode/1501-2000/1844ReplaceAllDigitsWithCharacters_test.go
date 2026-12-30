package leetcode

import (
	"testing"
)

func TestLC1844Examples(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{
			s:    "a1c1e1",
			want: "abcdef",
		},
		{
			s:    "a1b2c3d4e",
			want: "abbdcfdhe",
		},
	}
	for i, test := range tests {
		got := replaceDigits(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
