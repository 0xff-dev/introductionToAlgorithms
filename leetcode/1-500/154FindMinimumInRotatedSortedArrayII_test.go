package leetcode

import "testing"

func TestFindMin154(t *testing.T) {
	if got := findMin154([]int{2, 2, 2, 0, 1}); got != 0 {
		t.Errorf("findMin154([]int{2, 2, 2, 0, 1}) = %v, want %v", got, 0)
	}
	if got := findMin154([]int{1, 1, 1}); got != 1 {
		t.Errorf("findMin154([]int{1, 1, 1}) = %v, want %v", got, 1)
	}
	if got := findMin154([]int{10, 1, 10, 10, 10}); got != 1 {
		t.Errorf("findMin154([]int{10, 1, 10, 10, 10}) = %v, want %v", got, 1)
	}
}
