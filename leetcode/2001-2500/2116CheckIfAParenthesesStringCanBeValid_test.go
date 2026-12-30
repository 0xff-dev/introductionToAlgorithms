package leetcode

import (
	"testing"
)

func TestLC2116Examples(t *testing.T) {
	tests := []struct {
		s      string
		locked string
		want   bool
	}{
		{
			s:      "))()))",
			locked: "010100",
			want:   true,
		},
		{
			s:      "()()",
			locked: "0000",
			want:   true,
		},
		{
			s:      ")",
			locked: "0",
			want:   false,
		},
		{
			s:      "(((())(((())",
			locked: "111111010111",
			want:   true,
		},
	}
	for i, test := range tests {
		got := canBeValid(test.s, test.locked)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
