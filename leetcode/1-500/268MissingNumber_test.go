package leetcode

import "testing"

func TestMissingNumber(t *testing.T) {
	if got := missingNumber([]int{3, 0, 1}); got != 2 {
		t.Errorf("missingNumber([]int{3, 0, 1}) = %v, want %v", got, 2)
	}
	if got := missingNumber([]int{0, 1}); got != 2 {
		t.Errorf("missingNumber([]int{0, 1}) = %v, want %v", got, 2)
	}
	if got := missingNumber([]int{1}); got != 0 {
		t.Errorf("missingNumber([]int{1}) = %v, want %v", got, 0)
	}
}
