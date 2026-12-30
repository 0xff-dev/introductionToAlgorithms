package leetcode

import "testing"

func TestMinDeletion(t *testing.T) {
	if got := minDeletion("abc", 2); got != 1 {
		t.Errorf("minDeletion(\"abc\", 2) = %v, want %v", got, 1)
	}
	if got := minDeletion("aabb", 2); got != 0 {
		t.Errorf("minDeletion(\"aabb\", 2) = %v, want %v", got, 0)
	}
	if got := minDeletion("aaabbbc", 1); got != 4 {
		t.Errorf("minDeletion(\"aaabbbc\", 1) = %v, want %v", got, 4)
	}
}
