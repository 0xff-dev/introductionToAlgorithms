package leetcode

import "testing"

func TestFindClosest(t *testing.T) {
	if got := findClosest(2, 7, 4); got != 1 {
		t.Errorf("findClosest(2, 7, 4) = %v, want %v", got, 1)
	}
	if got := findClosest(2, 7, 5); got != 2 {
		t.Errorf("findClosest(2, 7, 5) = %v, want %v", got, 2)
	}
	if got := findClosest(1, 5, 3); got != 0 {
		t.Errorf("findClosest(1, 5, 3) = %v, want %v", got, 0)
	}
}
