package leetcode

import "testing"

func TestBulbSwitch(t *testing.T) {
	if got := bulbSwitch(0); got != 0 {
		t.Errorf("bulbSwitch(0) = %v, want %v", got, 0)
	}
	if got := bulbSwitch(8); got != 2 {
		t.Errorf("bulbSwitch(8) = %v, want %v", got, 2)
	}
	if got := bulbSwitch(9); got != 3 {
		t.Errorf("bulbSwitch(9) = %v, want %v", got, 3)
	}
}
