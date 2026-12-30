package leetcode

import "testing"

func TestSmallestPalindrome(t *testing.T) {
	if got := smallestPalindrome("babab"); got != "abbba" {
		t.Errorf("smallestPalindrome(\"babab\") = %v, want %v", got, "abbba")
	}
	if got := smallestPalindrome("daccad"); got != "acddca" {
		t.Errorf("smallestPalindrome(\"daccad\") = %v, want %v", got, "acddca")
	}
	if got := smallestPalindrome("z"); got != "z" {
		t.Errorf("smallestPalindrome(\"z\") = %v, want %v", got, "z")
	}
}
