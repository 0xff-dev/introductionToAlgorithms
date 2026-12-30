package leetcode

import "testing"

func TestMinPatches(t *testing.T) {
	if got := minPatches([]int{1, 3}, 6); got != 1 {
		t.Errorf("minPatches([]int{1, 3}, 6) = %v, want %v", got, 1)
	}
	if got := minPatches([]int{1, 5, 10}, 20); got != 2 {
		t.Errorf("minPatches([]int{1, 5, 10}, 20) = %v, want %v", got, 2)
	}
	if got := minPatches([]int{8}, 7); got != 3 {
		t.Errorf("minPatches([]int{8}, 7) = %v, want %v", got, 3)
	}
}
