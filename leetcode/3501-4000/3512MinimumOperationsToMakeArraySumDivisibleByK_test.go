package leetcode

import "testing"

func TestMinOperations3512(t *testing.T) {
	if got := minOperations3512([]int{3, 9, 7}, 5); got != 4 {
		t.Errorf("minOperations3512([]int{3, 9, 7}, 5) = %v, want %v", got, 4)
	}
	if got := minOperations3512([]int{3, 2}, 5); got != 0 {
		t.Errorf("minOperations3512([]int{3, 2}, 5) = %v, want %v", got, 0)
	}
}
