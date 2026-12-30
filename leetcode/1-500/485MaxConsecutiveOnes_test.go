package leetcode

import "testing"

func TestFindMaxConsecutiveOnes(t *testing.T) {
	if got := findMaxConsecutiveOnes([]int{1, 1, 0, 1, 1, 1}); got != 3 {
		t.Errorf("findMaxConsecutiveOnes([]int{1, 1, 0, 1, 1, 1}) = %v, want %v", got, 3)
	}
	if got := findMaxConsecutiveOnes([]int{0, 0}); got != 0 {
		t.Errorf("findMaxConsecutiveOnes([]int{0, 0}) = %v, want %v", got, 0)
	}
}
