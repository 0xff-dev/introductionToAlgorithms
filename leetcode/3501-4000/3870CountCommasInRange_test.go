package leetcode

import "testing"

func TestCountCommas(t *testing.T) {
	if got := countCommas(999); got != 0 {
		t.Errorf("countCommas(999) = %v, want %v", got, 0)
	}
	if got := countCommas(1000); got != 1 {
		t.Errorf("countCommas(1000) = %v, want %v", got, 1)
	}
	if got := countCommas(1550); got != 551 {
		t.Errorf("countCommas(1550) = %v, want %v", got, 551)
	}
}
