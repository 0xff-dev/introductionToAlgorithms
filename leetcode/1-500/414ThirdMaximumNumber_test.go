package leetcode

import "testing"

func TestThirdMax(t *testing.T) {
	if got := thirdMax([]int{3, 2, 1}); got != 1 {
		t.Errorf("thirdMax([]int{3, 2, 1}) = %v, want %v", got, 1)
	}
	if got := thirdMax([]int{1, 2}); got != 2 {
		t.Errorf("thirdMax([]int{1, 2}) = %v, want %v", got, 2)
	}
	if got := thirdMax([]int{2, 2, 3, 1}); got != 1 {
		t.Errorf("thirdMax([]int{2, 2, 3, 1}) = %v, want %v", got, 1)
	}
}
