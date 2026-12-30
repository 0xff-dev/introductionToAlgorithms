package leetcode

import "testing"

func TestFindContentChildren(t *testing.T) {
	if got := findContentChildren([]int{1, 2, 3}, []int{1, 1}); got != 1 {
		t.Errorf("findContentChildren([]int{1, 2, 3}, []int{1, 1}) = %v, want %v", got, 1)
	}
	if got := findContentChildren([]int{1, 2}, []int{1, 2, 3}); got != 2 {
		t.Errorf("findContentChildren([]int{1, 2}, []int{1, 2, 3}) = %v, want %v", got, 2)
	}
}
