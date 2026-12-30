package leetcode

import "testing"

func TestSearch81(t *testing.T) {
	if got := search81([]int{2, 5, 6, 0, 0, 1, 2}, 0); got != true {
		t.Errorf("search81([]int{2, 5, 6, 0, 0, 1, 2}, 0) = %v, want %v", got, true)
	}
	if got := search81([]int{2, 5, 6, 0, 0, 1, 2}, 3); got != false {
		t.Errorf("search81([]int{2, 5, 6, 0, 0, 1, 2}, 3) = %v, want %v", got, false)
	}
	if got := search81([]int{1, 0, 1, 1, 1}, 0); got != true {
		t.Errorf("search81([]int{1, 0, 1, 1, 1}, 0) = %v, want %v", got, true)
	}
}
