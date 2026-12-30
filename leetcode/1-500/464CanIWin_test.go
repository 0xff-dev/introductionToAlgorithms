package leetcode

import "testing"

func TestCanIWin(t *testing.T) {
	if got := canIWin(10, 11); got != false {
		t.Errorf("canIWin(10, 11) = %v, want %v", got, false)
	}
	if got := canIWin(10, 1); got != true {
		t.Errorf("canIWin(10, 1) = %v, want %v", got, true)
	}
	if got := canIWin(3, 7); got != false {
		t.Errorf("canIWin(3, 7) = %v, want %v", got, false)
	}
}
