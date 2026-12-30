package leetcode

import "testing"

func TestIsPalindrome125(t *testing.T) {
	if got := isPalindrome125("A man, a plan, a canal: Panama"); got != true {
		t.Errorf("isPalindrome125(\"A man, a plan, a canal: Panama\") = %v, want %v", got, true)
	}
	if got := isPalindrome125("race a car"); got != false {
		t.Errorf("isPalindrome125(\"race a car\") = %v, want %v", got, false)
	}
	if got := isPalindrome125("0P"); got != false {
		t.Errorf("isPalindrome125(\"0P\") = %v, want %v", got, false)
	}
}
