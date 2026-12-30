package leetcode

import "testing"

func TestLongestValidParentheses(t *testing.T) {
	if got := longestValidParentheses("(()"); got != 2 {
		t.Errorf("longestValidParentheses(\"(()\") = %v, want %v", got, 2)
	}
	if got := longestValidParentheses(")()())"); got != 4 {
		t.Errorf("longestValidParentheses(\")()())\") = %v, want %v", got, 4)
	}
	if got := longestValidParentheses(""); got != 0 {
		t.Errorf("longestValidParentheses(\"\") = %v, want %v", got, 0)
	}
	if got := longestValidParentheses("()(())"); got != 6 {
		t.Errorf("longestValidParentheses(\"()(())\") = %v, want %v", got, 6)
	}
}
