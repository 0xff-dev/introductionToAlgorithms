package leetcode

import "testing"

func TestGetSum371(t *testing.T) {
	if got := getSum371(1, 2); got != 3 {
		t.Errorf("getSum371(1, 2) = %v, want %v", got, 3)
	}
	if got := getSum371(-2, 3); got != 1 {
		t.Errorf("getSum371(-2, 3) = %v, want %v", got, 1)
	}
	if got := getSum371(-5, -1); got != -6 {
		t.Errorf("getSum371(-5, -1) = %v, want %v", got, -6)
	}
}
