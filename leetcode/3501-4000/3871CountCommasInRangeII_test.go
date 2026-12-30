package leetcode

import "testing"

func TestCountCommas3871(t *testing.T) {
	if got := countCommas3871(999); got != 0 {
		t.Errorf("countCommas3871(999) = %v, want %v", got, 0)
	}
	if got := countCommas3871(999999); got != 999000 {
		t.Errorf("countCommas3871(999999) = %v, want %v", got, 999000)
	}
	if got := countCommas3871(1000000); got != 999002 {
		t.Errorf("countCommas3871(1000000) = %v, want %v", got, 999002)
	}
}
