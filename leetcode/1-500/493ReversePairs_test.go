package leetcode

import "testing"

func TestReversePairs(t *testing.T) {
	if got := reversePairs([]int{1, 3, 2, 3, 1}); got != 2 {
		t.Errorf("reversePairs([]int{1, 3, 2, 3, 1}) = %v, want %v", got, 2)
	}
	if got := reversePairs([]int{2, 4, 3, 5, 1}); got != 3 {
		t.Errorf("reversePairs([]int{2, 4, 3, 5, 1}) = %v, want %v", got, 3)
	}
	if got := reversePairs([]int{-5, -5}); got != 1 {
		t.Errorf("reversePairs([]int{-5, -5}) = %v, want %v", got, 1)
	}
}
