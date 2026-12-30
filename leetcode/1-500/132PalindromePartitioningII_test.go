package leetcode

import "testing"

func TestMinCut(t *testing.T) {
	if got := minCut("aab"); got != 1 {
		t.Errorf("minCut(\"aab\") = %v, want %v", got, 1)
	}
	if got := minCut("racecar"); got != 0 {
		t.Errorf("minCut(\"racecar\") = %v, want %v", got, 0)
	}
	if got := minCut("abcd"); got != 3 {
		t.Errorf("minCut(\"abcd\") = %v, want %v", got, 3)
	}
}
