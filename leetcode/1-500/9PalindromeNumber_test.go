package leetcode

import "testing"

func TestIsPalindrome9(t *testing.T) {
	if got := isPalindrome9(121); got != true {
		t.Errorf("isPalindrome9(121) = %v, want %v", got, true)
	}
	if got := isPalindrome9(-121); got != false {
		t.Errorf("isPalindrome9(-121) = %v, want %v", got, false)
	}
	if got := isPalindrome9(10); got != false {
		t.Errorf("isPalindrome9(10) = %v, want %v", got, false)
	}
}
