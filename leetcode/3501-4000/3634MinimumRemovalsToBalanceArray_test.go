package leetcode

import "testing"

func TestMinRemoval(t *testing.T) {
	if got := minRemoval([]int{2, 1, 5}, 2); got != 1 {
		t.Errorf("minRemoval([]int{2, 1, 5}, 2) = %v, want %v", got, 1)
	}
	if got := minRemoval([]int{1, 6, 2, 9}, 3); got != 2 {
		t.Errorf("minRemoval([]int{1, 6, 2, 9}, 3) = %v, want %v", got, 2)
	}
	if got := minRemoval([]int{4}, 1); got != 0 {
		t.Errorf("minRemoval([]int{4}, 1) = %v, want %v", got, 0)
	}
}
