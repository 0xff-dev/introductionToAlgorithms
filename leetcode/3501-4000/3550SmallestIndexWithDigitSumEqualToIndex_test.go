package leetcode

import "testing"

func TestSmallestIndex(t *testing.T) {
	if got := smallestIndex([]int{1, 3, 2}); got != 2 {
		t.Errorf("smallestIndex([]int{1, 3, 2}) = %v, want %v", got, 2)
	}
	if got := smallestIndex([]int{1, 10, 11}); got != 1 {
		t.Errorf("smallestIndex([]int{1, 10, 11}) = %v, want %v", got, 1)
	}
	if got := smallestIndex([]int{2, 5}); got != -1 {
		t.Errorf("smallestIndex([]int{2, 5}) = %v, want %v", got, -1)
	}
}
