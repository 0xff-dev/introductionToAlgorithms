package leetcode

import "testing"

func TestMySqrt(t *testing.T) {
	if got := mySqrt(0); got != 0 {
		t.Errorf("mySqrt(0) = %v, want %v", got, 0)
	}
	if got := mySqrt(8); got != 2 {
		t.Errorf("mySqrt(8) = %v, want %v", got, 2)
	}
	if got := mySqrt(2147395600); got != 46340 {
		t.Errorf("mySqrt(2147395600) = %v, want %v", got, 46340)
	}
}
