package leetcode

import "testing"

func TestSumZero(t *testing.T) {
	for _, n := range []int{1, 2, 5, 20} {
		got := sumZero(n)
		seen, sum := make(map[int]bool), 0
		for _, number := range got {
			seen[number] = true
			sum += number
		}
		if len(got) != n || len(seen) != n || sum != 0 {
			t.Errorf("sumZero(%d) = %v, want %d distinct integers summing to zero", n, got, n)
		}
	}
}
