package leetcode

import "testing"

func TestReverse7(t *testing.T) {
	if got := reverse7(123); got != 321 {
		t.Errorf("reverse7(123) = %v, want %v", got, 321)
	}
	if got := reverse7(-120); got != -21 {
		t.Errorf("reverse7(-120) = %v, want %v", got, -21)
	}
	if got := reverse7(1534236469); got != 0 {
		t.Errorf("reverse7(1534236469) = %v, want %v", got, 0)
	}
}
