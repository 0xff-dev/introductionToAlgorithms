package leetcode

import (
	"slices"
	"testing"
)

func TestShuffleAnArray(t *testing.T) {
	original := []int{3, -1, 1, 2}
	solution := Constructor384(original)
	wantSorted := []int{-1, 1, 2, 3}
	for range 10 {
		shuffled := solution.Shuffle()
		slices.Sort(shuffled)
		if !slices.Equal(shuffled, wantSorted) {
			t.Fatalf("shuffled elements = %v, want %v", shuffled, wantSorted)
		}
		if got := solution.Reset(); !slices.Equal(got, original) {
			t.Fatalf("Reset = %v, want %v", got, original)
		}
	}
}
