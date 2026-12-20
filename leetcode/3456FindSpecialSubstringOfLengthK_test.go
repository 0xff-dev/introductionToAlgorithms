package leetcode

import "testing"

func TestHasSpecialSubstring(t *testing.T) {
	input, k, exp := "aaabaaa", 3, true
	if ret := hasSpecialSubstring(input, k); ret != exp {
		t.Fatalf("expect %v got %v. input: %s", exp, ret, input)
	}
	input, k, exp = "abc", 2, false
	if ret := hasSpecialSubstring(input, k); ret != exp {
		t.Fatalf("expect %v got %v. input: %s", exp, ret, input)
	}
}
