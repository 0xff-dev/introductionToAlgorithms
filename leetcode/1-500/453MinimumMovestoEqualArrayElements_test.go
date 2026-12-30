package leetcode

import "testing"

func TestMinMoves453(t *testing.T) {
	if got := minMoves453([]int{1, 2, 3}); got != 3 {
		t.Errorf("minMoves453([]int{1, 2, 3}) = %v, want %v", got, 3)
	}
	if got := minMoves453([]int{-1, 0, -1}); got != 1 {
		t.Errorf("minMoves453([]int{-1, 0, -1}) = %v, want %v", got, 1)
	}
}
