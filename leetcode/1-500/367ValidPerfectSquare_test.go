package leetcode

import "testing"

func TestIsPerfectSquare367(t *testing.T) {
	if got := isPerfectSquare367(1); got != true {
		t.Errorf("isPerfectSquare367(1) = %v, want %v", got, true)
	}
	if got := isPerfectSquare367(14); got != false {
		t.Errorf("isPerfectSquare367(14) = %v, want %v", got, false)
	}
	if got := isPerfectSquare367(2147395600); got != true {
		t.Errorf("isPerfectSquare367(2147395600) = %v, want %v", got, true)
	}
}
