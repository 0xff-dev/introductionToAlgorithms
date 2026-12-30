package leetcode

import "testing"

func TestLongestCommonPrefix(t *testing.T) {
	if got := longestCommonPrefix([]string{"flower", "flow", "flight"}); got != "fl" {
		t.Errorf("longestCommonPrefix([]string{\"flower\", \"flow\", \"flight\"}) = %v, want %v", got, "fl")
	}
	if got := longestCommonPrefix([]string{"dog", "racecar", "car"}); got != "" {
		t.Errorf("longestCommonPrefix([]string{\"dog\", \"racecar\", \"car\"}) = %v, want %v", got, "")
	}
	if got := longestCommonPrefix([]string{"", "abc"}); got != "" {
		t.Errorf("longestCommonPrefix([]string{\"\", \"abc\"}) = %v, want %v", got, "")
	}
}
