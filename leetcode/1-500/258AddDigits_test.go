package leetcode

import "testing"

func TestAddDigits(t *testing.T) {
	if got := addDigits(38); got != 2 {
		t.Errorf("addDigits(38) = %v, want %v", got, 2)
	}
	if got := addDigits(0); got != 0 {
		t.Errorf("addDigits(0) = %v, want %v", got, 0)
	}
	if got := addDigits(999); got != 9 {
		t.Errorf("addDigits(999) = %v, want %v", got, 9)
	}
}
