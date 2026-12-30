package leetcode

import "testing"

func TestIsTrionic(t *testing.T) {
	if got := isTrionic([]int{1, 3, 5, 4, 2, 6}); got != true {
		t.Errorf("isTrionic([]int{1, 3, 5, 4, 2, 6}) = %v, want %v", got, true)
	}
	if got := isTrionic([]int{1, 2, 3, 4}); got != false {
		t.Errorf("isTrionic([]int{1, 2, 3, 4}) = %v, want %v", got, false)
	}
	if got := isTrionic([]int{1, 3, 3, 2, 4}); got != false {
		t.Errorf("isTrionic([]int{1, 3, 3, 2, 4}) = %v, want %v", got, false)
	}
}
