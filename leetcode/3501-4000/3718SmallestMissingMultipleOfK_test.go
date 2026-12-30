package leetcode

import "testing"

func TestMissingMultiple(t *testing.T) {
	if got := missingMultiple([]int{8, 2, 3, 4, 6}, 2); got != 10 {
		t.Errorf("missingMultiple([]int{8, 2, 3, 4, 6}, 2) = %v, want %v", got, 10)
	}
	if got := missingMultiple([]int{1, 4, 7}, 3); got != 3 {
		t.Errorf("missingMultiple([]int{1, 4, 7}, 3) = %v, want %v", got, 3)
	}
	if got := missingMultiple([]int{2, 6}, 2); got != 4 {
		t.Errorf("missingMultiple([]int{2, 6}, 2) = %v, want %v", got, 4)
	}
}
