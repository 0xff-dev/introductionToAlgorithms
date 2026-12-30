package leetcode

import "testing"

func TestIsValid(t *testing.T) {
	if got := isValid("([]{})"); got != true {
		t.Errorf("isValid(\"([]{})\") = %v, want %v", got, true)
	}
	if got := isValid("([)]"); got != false {
		t.Errorf("isValid(\"([)]\") = %v, want %v", got, false)
	}
	if got := isValid("]"); got != false {
		t.Errorf("isValid(\"]\") = %v, want %v", got, false)
	}
	if got := isValid("(("); got != false {
		t.Errorf("isValid(\"((\") = %v, want %v", got, false)
	}
}
