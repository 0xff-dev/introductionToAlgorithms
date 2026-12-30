package leetcode

import "testing"

func TestThreeSumClosest(t *testing.T) {
	if got := threeSumClosest([]int{-1, 2, 1, -4}, 1); got != 2 {
		t.Errorf("threeSumClosest([]int{-1, 2, 1, -4}, 1) = %v, want %v", got, 2)
	}
	if got := threeSumClosest([]int{0, 0, 0}, 1); got != 0 {
		t.Errorf("threeSumClosest([]int{0, 0, 0}, 1) = %v, want %v", got, 0)
	}
}
