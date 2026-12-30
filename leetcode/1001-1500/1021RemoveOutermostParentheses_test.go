package leetcode

import (
	"testing"
)

func TestLC1021Examples(t *testing.T) {
	tests := []struct {
		s    string
		want string
	}{
		{
			s:    "(()())(())",
			want: "()()()",
		},
		{
			s:    "(()())(())(()(()))",
			want: "()()()()(())",
		},
		{
			s:    "()()",
			want: "",
		},
	}
	for i, test := range tests {
		got := removeOuterParentheses(test.s)
		if got != test.want {
			t.Errorf("example %d: got %v, want %v", i+1, got, test.want)
		}
	}
}
