package leetcode

import "testing"

func TestRandomPickIndex(t *testing.T) {
	solution := Constructor398([]int{2, 5, 3, 5, 5})
	if got := solution.Pick(3); got != 2 {
		t.Fatalf("Pick(3) = %d, want the only matching index 2", got)
	}
	for range 12 {
		got := solution.Pick(5)
		if got != 1 && got != 3 && got != 4 {
			t.Fatalf("Pick(5) = %d, want an index containing 5", got)
		}
	}
}
