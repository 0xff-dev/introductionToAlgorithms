package leetcode

import "testing"

func TestHammingWeight(t *testing.T) {
	if got := hammingWeight(1); got != 1 {
		t.Errorf("hammingWeight(1) = %v, want %v", got, 1)
	}
	if got := hammingWeight(11); got != 3 {
		t.Errorf("hammingWeight(11) = %v, want %v", got, 3)
	}
	if got := hammingWeight(0x7fffffff); got != 31 {
		t.Errorf("hammingWeight(0x7fffffff) = %v, want %v", got, 31)
	}
}
