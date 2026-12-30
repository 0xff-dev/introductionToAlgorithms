package leetcode

import (
	"slices"
	"testing"
)

func TestRemoveInvalidParentheses(t *testing.T) {
	got := removeInvalidParentheses("()())()")
	want := []string{"(())()", "()()()"}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("removeInvalidParentheses(\"()())()\") = %v, want %v", got, want)
	}

	got = removeInvalidParentheses("(a)())()")
	want = []string{"(a())()", "(a)()()"}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("removeInvalidParentheses(\"(a)())()\") = %v, want %v", got, want)
	}

	got = removeInvalidParentheses(")(")
	want = []string{""}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("removeInvalidParentheses(\")(\") = %v, want %v", got, want)
	}

}
