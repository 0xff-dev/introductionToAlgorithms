package leetcode

import "testing"

func TestHammingDistance(t *testing.T) {
	if got := hammingDistance(1, 4); got != 2 {
		t.Errorf("hammingDistance(1, 4) = %v, want %v", got, 2)
	}
	if got := hammingDistance(0, 0); got != 0 {
		t.Errorf("hammingDistance(0, 0) = %v, want %v", got, 0)
	}
}
