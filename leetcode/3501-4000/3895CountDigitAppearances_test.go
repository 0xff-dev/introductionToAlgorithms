package leetcode

import "testing"

func TestCountDigitOccurrences(t *testing.T) {
	if got := countDigitOccurrences([]int{12, 11, 200}, 1); got != 3 {
		t.Errorf("countDigitOccurrences([]int{12, 11, 200}, 1) = %v, want %v", got, 3)
	}
	if got := countDigitOccurrences([]int{100, 205}, 0); got != 3 {
		t.Errorf("countDigitOccurrences([]int{100, 205}, 0) = %v, want %v", got, 3)
	}
	if got := countDigitOccurrences([]int{11}, 9); got != 0 {
		t.Errorf("countDigitOccurrences([]int{11}, 9) = %v, want %v", got, 0)
	}
}
