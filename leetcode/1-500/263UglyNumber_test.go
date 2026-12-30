package leetcode

import "testing"

func TestIsUgly(t *testing.T) {
	if got := isUgly(1); got != true {
		t.Errorf("isUgly(1) = %v, want %v", got, true)
	}
	if got := isUgly(30); got != true {
		t.Errorf("isUgly(30) = %v, want %v", got, true)
	}
	if got := isUgly(14); got != false {
		t.Errorf("isUgly(14) = %v, want %v", got, false)
	}
	if got := isUgly(0); got != false {
		t.Errorf("isUgly(0) = %v, want %v", got, false)
	}
}
